package replies

import (
	"context"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Input struct {
	RequestID string                        `json:"request_id"`
	Content   validation.Sometimes[*string] `json:"content"`
	ImageIDs  []int64                       `json:"image_ids"`
	ReplyToID *int64                        `json:"reply_to_id"`
	IsQuote   bool                          `json:"is_quote"`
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

	uid := models.CurrentUser(r).ID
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
			topic, row, err = lockReply(ctx, uid, id)
		}
		if err != nil {
			return err
		}
		if topic.LockedAt != nil {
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

		if f.Content.Present {
			row.Content = handlers.Text(f.Content)
		}
		if f.ImageIDs == nil {
			f.ImageIDs = row.ImageIDs.V
		}
		if row.Content == "" && len(f.ImageIDs) == 0 {
			return web.Errorf(422, "请填写回复或选择图片")
		}
		if len(row.Content) > 65535 || len(f.ImageIDs) > 9 {
			return web.Errorf(422, "回复最多 65535 字节和 9 张图片")
		}
		ids, err := actions.SyncFiles(ctx, uid, "reply", row.ImageIDs.V, f.ImageIDs)
		if err != nil {
			return err
		}
		row.ImageIDs = actions.ImageIDs(ids)
		if creating {
			if err = model.Create(ctx, &row); err != nil {
				return err
			}
			_, err = model.Query[models.Topic]().WhereEq("id", topic.ID).Update(ctx, db.Values{"reply_count": topic.ReplyCount + 1, "last_reply_at": row.CreatedAt})
		} else {
			err = model.Save(ctx, &row)
		}
		if err != nil {
			return err
		}
		return actions.Notify(ctx, uid, "reply", row.ID, target, row.IsQuote, actions.Mentions(row.Content))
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
	uid := models.CurrentUser(r).ID
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, row, err := lockReply(ctx, uid, id)
		if err != nil {
			return err
		}
		if _, err = actions.SyncFiles(ctx, uid, "reply", row.ImageIDs.V, nil); err != nil {
			return err
		}
		if err = model.Update(ctx, &row, db.Values{"deleted_at": date.Now(ctx).Unix(), "image_ids": db.NewJSON([]int64{})}); err != nil {
			return err
		}
		return actions.Recount(ctx, row.TopicID)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// 发帖、删改回复和后台审核均先锁主题，再锁回复。
func lockReply(ctx context.Context, uid, id int64) (models.Topic, models.Reply, error) {
	own := model.Query[models.Reply]().WhereEq("id", id).WhereEq("user_id", uid).WhereEq("status", 1).WhereNull("deleted_at")
	topic, err := models.VisibleTopics().WhereIn("id", own.Select("topic_id")).LockForUpdate().First(ctx)
	if err != nil {
		return topic, models.Reply{}, err
	}
	row, err := own.LockForUpdate().First(ctx)
	return topic, row, err
}
