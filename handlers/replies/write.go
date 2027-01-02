package replies

import (
	"context"
	"log/slog"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Input struct {
	RequestID string `json:"request_id"`
	actions.ReplyInput
	ReplyToID *int64 `json:"reply_to_id"`
	IsQuote   bool   `json:"is_quote"`
}

func Store(r *web.Request) *web.Response  { return save(r, true) }
func Update(r *web.Request) *web.Response { return save(r, false) }

func save(r *web.Request, creating bool) *web.Response {
	f, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CanPost(r); err != nil {
		return web.Fail(err)
	}
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}

	me := models.CurrentUser(r)
	uid := me.ID
	editor := services.Owner{Type: "user", ID: uid}
	post, err := actions.PreparePost(r, editor, f.Content, true)
	if err != nil {
		return web.Fail(err)
	}
	row := models.Reply{TopicID: id, UserID: uid, Status: 1, RequestID: f.RequestID, ReplyToID: f.ReplyToID, IsQuote: f.IsQuote}
	if row.ReplyToID != nil && *row.ReplyToID == 0 {
		row.ReplyToID = nil
	}
	var topic models.Topic
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		if creating {
			previous, e := actions.PreviousSubmission(ctx, "bbs_replies", uid, f.RequestID)
			if e != nil {
				return e
			}
			if previous != 0 {
				row, err = models.VisibleReplies().WhereEq("topic_id", id).Find(ctx, previous)
				return err
			}
			topic, err = models.VisibleTopics().LockForUpdate().Find(ctx, id)
		} else {
			topic, row, err = lockReply(ctx, me, id)
		}
		if err != nil {
			return err
		}
		if topic.LockedAt != nil && (creating || me.Moderator != 1) {
			return web.Errorf(409, "主题已锁定")
		}
		target := topic.UserID
		if row.ReplyToID != nil {
			original, err := models.VisibleReplies().WhereEq("topic_id", topic.ID).Find(ctx, *row.ReplyToID)
			if err != nil && (creating || !db.IsNotFound(err)) {
				return err
			}
			target = original.UserID
		}

		if err = f.Save(ctx, editor, &row, &post); err != nil {
			return err
		}
		if creating {
			if _, err = actions.RecordScore(ctx, &models.ScoreBill{Kind: "reply", UserID: uid, ResourceID: row.ID, Value: 1}); err != nil {
				return err
			}
			_, err = model.Query[models.Topic]().WhereEq("id", topic.ID).Update(ctx, db.Values{"reply_count": topic.ReplyCount + 1, "last_reply_at": row.CreatedAt})
			if err != nil {
				return err
			}
		}
		if row.UserID != uid {
			slog.InfoContext(ctx, "社区编辑回复", "moderator", uid, "reply", row.ID)
			return actions.Changed(ctx, "bbs.topic.changed", row.TopicID)
		}
		return actions.Notify(ctx, uid, "reply", row.ID, target, row.IsQuote, post.Mentions)
	})
	if err != nil {
		return web.Fail(err)
	}
	items, err := present(r, []models.Reply{row}, topic)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items[0])
}

func Destroy(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	uid := me.ID
	if me.Moderator == 1 && actions.CanPost(r) != nil {
		return web.Abort(403)
	}
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, row, err := lockReply(ctx, me, id)
		if err != nil {
			return err
		}
		if _, err = actions.SyncFiles(ctx, row.UserID, "reply", row.ImageIDs.V, nil); err != nil {
			return err
		}
		if err = model.Update(ctx, &row, db.Values{"deleted_at": date.Now(ctx).Unix(), "image_ids": db.NewJSON([]int64{})}); err != nil {
			return err
		}
		if row.UserID != uid {
			slog.InfoContext(ctx, "社区删除回复", "moderator", uid, "reply", row.ID)
		}
		if err := actions.Recount(ctx, row.TopicID); err != nil {
			return err
		}
		return actions.Changed(ctx, "bbs.topic.changed", row.TopicID)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// 发帖、删改回复和后台审核均先锁主题，再锁回复。
func lockReply(ctx context.Context, me *models.User, id int64) (models.Topic, models.Reply, error) {
	own := model.Query[models.Reply]().WhereEq("id", id).WhereEqIf(me.Moderator != 1, "user_id", me.ID).WhereEq("status", 1).WhereNull("deleted_at")
	topic, err := models.VisibleTopics().WhereIn("id", own.Select("topic_id")).LockForUpdate().First(ctx)
	if err != nil {
		return topic, models.Reply{}, err
	}
	row, err := own.LockForUpdate().First(ctx)
	return topic, row, err
}
