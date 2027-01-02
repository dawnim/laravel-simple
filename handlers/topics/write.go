package topics

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/dawnim/laravel-go-server/services"
	"github.com/dawnim/laravel-go-server/support/telegram"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Input struct {
	BoardID   int64  `json:"board_id"`
	RequestID string `json:"request_id"`
	actions.TopicInput
}

func Store(r *web.Request) *web.Response  { return save(r) }
func Update(r *web.Request) *web.Response { return save(r) }

func save(r *web.Request) *web.Response {
	f, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err = actions.CanPost(r); err != nil {
		return web.Fail(err)
	}

	me := models.CurrentUser(r)
	uid := me.ID
	editor := services.Owner{Type: "user", ID: uid}
	post, err := actions.PreparePost(r, editor, f.Content, false)
	if err != nil {
		return web.Fail(err)
	}
	topic := models.Topic{UserID: uid, Status: 1, RequestID: f.RequestID}
	id := r.PathValue("id")
	if id == "" {
		topic.Region = actions.RequestRegion(r)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if id == "" {
			previous, err := actions.PreviousSubmission(ctx, "bbs_topics", uid, f.RequestID)
			if err != nil {
				return err
			}
			if previous != 0 {
				topic, err = models.VisibleTopics().Find(ctx, previous)
				return err
			}
		} else {
			existing, err := models.VisibleTopics().WhereEqIf(me.Moderator != 1, "user_id", uid).LockForUpdate().Find(ctx, id)
			if err != nil {
				return err
			}
			if existing.LockedAt != nil && me.Moderator != 1 {
				return web.Errorf(409, "主题已锁定")
			}
			topic = existing
		}
		if f.BoardID != 0 {
			topic.BoardID = f.BoardID
		}
		board, err := db.Table("bbs_boards").WhereEq("status", 1).WhereEq("id", topic.BoardID).SharedLock().Value[string](ctx, "name")
		if err != nil {
			return err
		}
		if err = f.Save(ctx, editor, &topic, &post); err != nil {
			return err
		}
		if id == "" {
			bill := models.ScoreBill{Kind: "moment", UserID: uid, ResourceID: topic.ID, Value: 2}
			if topic.Title != nil {
				bill.Kind, bill.Value = "topic", 5
			}
			if _, err = actions.RecordScore(ctx, &bill); err != nil {
				return err
			}
		}
		if topic.UserID != uid {
			slog.InfoContext(ctx, "社区编辑主题", "moderator", uid, "topic", topic.ID)
			return actions.Changed(ctx, "bbs.topic.changed", topic.ID)
		}
		if topic.Title != nil && !f.Content.Present {
			return nil
		}
		if err := actions.Notify(ctx, uid, "topic", topic.ID, 0, false, post.Mentions); err != nil || id != "" || topic.Title == nil {
			return err
		}
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			chats, err := services.TelegramTargets(ctx, "bbs", "topic")
			if err != nil || len(chats) == 0 {
				return err
			}
			link := fmt.Sprintf("%s/t/%d", strings.TrimRight(config.From(ctx).App.URL, "/"), topic.ID)
			_, err = telegram.Send(ctx, chats[0], telegram.Message{
				Text:     "青屿社区 · " + str.Squish(board) + "\n" + str.Squish(*topic.Title),
				Keyboard: [][]telegram.Button{{{Text: "阅读原文 ↗", URL: link}}},
			})
			return err
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, topic, false)
}

func Destroy(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	uid := me.ID
	if me.Moderator == 1 && actions.CanPost(r) != nil {
		return web.Abort(403)
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		topic, err := models.VisibleTopics().WhereEqIf(me.Moderator != 1, "user_id", uid).LockForUpdate().Find(ctx, r.PathValue("id"))
		if err != nil {
			return err
		}
		if _, err := actions.SyncFiles(ctx, topic.UserID, "topic", topic.ImageIDs.V, nil); err != nil {
			return err
		}
		if topic.UserID != uid {
			slog.InfoContext(ctx, "社区删除主题", "moderator", uid, "topic", topic.ID)
		}
		if err := model.Update(ctx, &topic, db.Values{"deleted_at": date.Now(ctx).Unix(), "image_ids": db.NewJSON([]int64{})}); err != nil {
			return err
		}
		return actions.Changed(ctx, "bbs.topic.changed", topic.ID)
	}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
