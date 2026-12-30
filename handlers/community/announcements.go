package community

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Announcements(r *web.Request) *web.Response {
	f, err := r.Query[handlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Result(handlers.List(r, model.Query[models.Announcement]().OrderByDesc("id"), f, "title"))
}

func Announcement(r *web.Request) *web.Response { return handlers.Show[models.Announcement](r) }

type AnnouncementInput struct {
	Title    *string                      `json:"title"`
	Content  *string                      `json:"content"`
	Status   *int64                       `json:"status"`
	StartsAt validation.Sometimes[*int64] `json:"starts_at"`
	EndsAt   validation.Sometimes[*int64] `json:"ends_at"`
}

func SaveAnnouncement(r *web.Request) *web.Response {
	f, err := r.Bind[AnnouncementInput]()
	if err != nil {
		return web.Fail(err)
	}
	me := admin.CurrentUser(r)
	owner := services.Owner{Type: "admin", ID: me.ID}
	var body actions.PostText
	if f.Content != nil {
		body = actions.ParsePost(strings.TrimSpace(*f.Content))
		if err = body.ImportImages(r, owner); err != nil {
			return web.Fail(err)
		}
	}
	bind := func(ctx context.Context, a *models.Announcement) error {
		return services.BindAttachments(ctx, a.TableName(), a.ID, a.ImageIDs.V)
	}
	return handlers.Save(r, "app.bbs.announcements", func(ctx context.Context, a *models.Announcement) error {
		if a.ID == 0 {
			a.Status, a.AdminID = 2, me.ID
		}
		if (a.Status == 1 || f.Status != nil && *f.Status == 1) && !me.CanAll("bbs.announcements.publish") {
			return web.Errorf(403, "需要公告发布权限")
		}
		if f.Status != nil {
			a.Status = *f.Status
		}
		if f.Title != nil {
			a.Title = strings.TrimSpace(*f.Title)
		}
		if f.StartsAt.Present {
			a.StartsAt = f.StartsAt.Value
		}
		if f.EndsAt.Present {
			a.EndsAt = f.EndsAt.Value
		}
		if a.Status != 1 && a.Status != 2 || a.Title == "" || utf8.RuneCountInString(a.Title) > 128 {
			return web.Errorf(422, "请检查公告标题和状态")
		}
		if a.StartsAt != nil && a.EndsAt != nil && *a.StartsAt >= *a.EndsAt {
			return web.Errorf(422, "下线时间须晚于上线时间")
		}
		if f.Content != nil {
			if !me.Can("admin.attachments.download") {
				for _, id := range body.ImageIDs {
					if !slices.Contains(a.ImageIDs.V, id) {
						return web.Errorf(403, "需要附件下载权限")
					}
				}
			}
			ids, err := owner.SyncReferences(ctx, "bbs_announcement", a.ImageIDs.V, body.ImageIDs, true)
			if err != nil {
				return err
			}
			a.Content, a.ImageIDs = body.WithImages(ids), actions.AttachmentIDs(ids)
		}
		if a.Content == "" {
			return web.Errorf(422, "请填写公告正文")
		}
		if a.ID != 0 {
			return bind(ctx, a)
		}
		return nil
	}, func(a models.Announcement) int64 { return a.ID }, bind)
}

func PublishAnnouncement(r *web.Request) *web.Response {
	f, err := r.Bind[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Value == nil || *f.Value != 1 && *f.Value != 2 {
		return web.Abort(422)
	}
	return handlers.Save(r, "app.bbs.announcements", func(ctx context.Context, a *models.Announcement) error {
		a.Status = *f.Value
		return nil
	}, func(a models.Announcement) int64 { return a.ID })
}

func DeleteAnnouncement(r *web.Request) *web.Response {
	me := admin.CurrentUser(r)
	owner := services.Owner{Type: "admin", ID: me.ID}
	return handlers.Destroy(r, "app.bbs.announcements", func(ctx context.Context, a models.Announcement) error {
		if a.Status == 1 && !me.CanAll("bbs.announcements.publish") {
			return web.Errorf(403, "需要公告发布权限")
		}
		_, err := owner.SyncReferences(ctx, "bbs_announcement", a.ImageIDs.V, nil, true)
		return err
	})
}
