package topics

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"
	"github.com/dawnim/laravel-go-server/support/clientip"
	"github.com/dawnim/laravel-go-server/support/geoip"
	"github.com/dawnim/laravel-go-server/support/telegram"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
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

	me := models.CurrentUser(r)
	uid := me.ID
	var post actions.PostText
	if f.Content.Present {
		post = actions.ParsePost(handlers.Text(f.Content))
		if err := post.ImportImages(r, services.Owner{Type: "user", ID: uid}); err != nil {
			return web.Fail(err)
		}
	}
	topic := models.Topic{UserID: uid, Status: 1, RequestID: f.RequestID}
	id := r.PathValue("id")
	if id == "" {
		if location, err := geoip.Lookup(r, clientip.IP(r)); err == nil {
			topic.Region = cmp.Or(location.City, location.Province, location.Country)
		}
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
		hasBody := topic.Title != nil
		if f.Title.Present {
			topic.Title = new(handlers.Text(f.Title))
		}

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
		files, err := actions.SyncPostFiles(ctx, uid, topic.UserID, "topic", topic.ImageIDs.V, f.ImageIDs)
		if err != nil {
			return err
		}
		topic.ImageIDs = actions.AttachmentIDs(files)
		if topic.ID == 0 {
			if err = model.Create(ctx, &topic); err != nil {
				return err
			}
			bill := models.Bill{Kind: "moment", UserID: uid, ResourceID: topic.ID, Value: 2}
			if topic.Title != nil {
				bill.Kind, bill.Value = "topic", 5
			}
			_, err = actions.RecordBill(ctx, &bill)
		} else {
			err = model.Save(ctx, &topic)
		}
		if err != nil {
			return err
		}
		if err := services.BindAttachments(ctx, topic.TableName(), topic.ID, topic.ImageIDs.V); err != nil {
			return err
		}
		if topic.Title != nil {
			body := db.Values{"topic_id": topic.ID, "content": post.WithImages(files)}
			if _, err := db.Table("bbs_posts").Upsert(ctx, []db.Values{body}, []string{"topic_id"}, []string{"content"}); err != nil {
				return err
			}
		}
		if topic.UserID != uid {
			slog.InfoContext(ctx, "社区编辑主题", "moderator", uid, "topic", topic.ID)
			return actions.Changed(ctx, "bbs.topic.changed", topic.ID)
		}
		if err := actions.Notify(ctx, uid, "topic", topic.ID, 0, false, mentions); err != nil || id != "" || topic.Title == nil {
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
	return respond(r, topic)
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
		return model.Update(ctx, &topic, db.Values{"deleted_at": date.Now(ctx).Unix(), "image_ids": db.NewJSON([]int64{})})
	}); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
