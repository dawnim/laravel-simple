package topics

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/support/clientip"
	"github.com/dawnim/laravel-go-server/support/geoip"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Input struct {
	BoardID   int64                         `json:"board_id"`
	RequestID string                        `json:"request_id"`
	Title     validation.Sometimes[*string] `json:"title"`
	Text      validation.Sometimes[*string] `json:"text"`
	Content   validation.Sometimes[*string] `json:"content"`
	ImageIDs  []int64                       `json:"image_ids"`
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

	uid := models.CurrentUser(r).ID
	topic := models.Topic{UserID: uid, Status: 1, RequestID: f.RequestID}
	id := r.PathValue("id")
	if id == "" {
		topic.Region = geoip.Region(r, clientip.IP(r))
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
			existing, err := models.VisibleTopics().WhereEq("user_id", uid).LockForUpdate().Find(ctx, id)
			if err != nil {
				return err
			}
			if existing.LockedAt != nil {
				return web.Errorf(409, "主题已锁定")
			}
			topic = existing
		}
		if f.BoardID != 0 {
			topic.BoardID = f.BoardID
		}
		if _, err := db.Table("bbs_boards").WhereEq("status", 1).WhereEq("id", topic.BoardID).SharedLock().Value[int64](ctx, "id"); err != nil {
			return err
		}
		hasBody := topic.Title != nil
		if f.Title.Present {
			topic.Title = new(handlers.Text(f.Title))
		}

		var post actions.PostText
		var mentions []string
		if topic.Title != nil || f.Content.Present {
			if topic.Title == nil || *topic.Title == "" || utf8.RuneCountInString(*topic.Title) > 200 {
				return web.Errorf(422, "长帖标题需为 1 至 200 个字符")
			}
			if f.Text.Present || len(f.ImageIDs) > 0 {
				return web.Errorf(422, "长帖的摘要与图片由正文生成")
			}
			if hasBody && !f.Content.Present {
				return model.Save(ctx, &topic)
			}
			if handlers.Text(f.Content) == "" {
				return web.Errorf(422, "请输入长帖正文")
			}
			post = actions.ParsePost(handlers.Text(f.Content))
			topic.Text, f.ImageIDs, mentions = post.Summary, post.ImageIDs, post.Mentions
		} else {
			if f.Text.Present {
				topic.Text = strings.ReplaceAll(handlers.Text(f.Text), "\r\n", "\n")
			}
			if f.ImageIDs == nil {
				f.ImageIDs = topic.ImageIDs.V
			}
			if topic.Text == "" && len(f.ImageIDs) == 0 {
				return web.Errorf(422, "请填写动态或选择图片")
			}
			if utf8.RuneCountInString(topic.Text) > 512 || len(f.ImageIDs) > 9 {
				return web.Errorf(422, "动态最多 512 个字符和 9 张图片")
			}
			mentions = actions.Mentions(topic.Text)
		}
		files, err := actions.SyncFiles(ctx, uid, "topic", topic.ImageIDs.V, f.ImageIDs)
		if err != nil {
			return err
		}
		topic.ImageIDs = actions.ImageIDs(files)
		if topic.ID == 0 {
			err = model.Create(ctx, &topic)
		} else {
			err = model.Save(ctx, &topic)
		}
		if err != nil {
			return err
		}
		if topic.Title != nil {
			body := db.Values{"topic_id": topic.ID, "content": post.WithImages(files)}
			if _, err := db.Table("bbs_posts").Upsert(ctx, []db.Values{body}, []string{"topic_id"}, []string{"content"}); err != nil {
				return err
			}
		}
		return actions.Notify(ctx, uid, "topic", topic.ID, 0, false, mentions)
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, topic)
}

func Destroy(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	if err := db.Transaction(r, func(ctx context.Context) error {
		topic, err := models.VisibleTopics().WhereEq("user_id", uid).LockForUpdate().Find(ctx, r.PathValue("id"))
		if err != nil {
			return err
		}
		if _, err := actions.SyncFiles(ctx, uid, "topic", topic.ImageIDs.V, nil); err != nil {
			return err
		}
		return model.Update(ctx, &topic, db.Values{"deleted_at": date.Now(ctx).Unix(), "image_ids": db.NewJSON([]int64{})})
	}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
