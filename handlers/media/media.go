package media

import (
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.PathValue("resource") == "" {
		fileID, err := model.Query[models.User]().WhereEq("id", id).WhereEq("status", 1).Value[int64](r, "avatar_id")
		if err != nil {
			return web.Fail(err)
		}
		return Serve(r, fileID)
	}
	fileID, err := r.PathInt("attachment")
	if err != nil || fileID <= 0 {
		return web.Abort(404)
	}
	var visible bool
	switch r.PathValue("resource") {
	case "announcements":
		visible, err = models.VisibleAnnouncements(r).WhereEq("id", id).WhereJSONContains("image_ids", fileID).Exists(r)
	case "topics":
		visible, err = models.VisibleTopics().WhereEq("id", id).WhereJSONContains("image_ids", fileID).Exists(r)
	case "replies":
		visible, err = models.VisibleReplies().WhereEq("id", id).WhereJSONContains("image_ids", fileID).Exists(r)
	case "messages":
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(401)
		}
		visible, err = model.Query[models.Message]().WhereEq("id", id).WhereNull("recalled_at").WhereNull("hidden_at").
			WhereIn("conversation_id", actions.VisibleConversations(r, user.ID).Select("id")).WhereJSONContains("attachment_ids", fileID).Exists(r)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !visible {
		return web.Abort(404)
	}
	return Serve(r, fileID)
}

// Serve streams an attachment after the caller verifies its business record.
func Serve(r *web.Request, fileID int64) *web.Response {
	f, err := db.Table("admin_attachments as a").Join("admin_files as f", "f.id", "=", "a.file_id").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("a.owner_type", "user").OrWhereEq("a.scope", "bbs_announcement")
		}).WhereEq("a.id", fileID).
		Select("a.name", "f.disk", "f.path", "f.thumbnail", "f.mime").First[struct {
		Name, Disk, Path, Thumbnail, Mime string
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	disk, err := services.PrivateDisk(r, f.Disk)
	if err != nil {
		return web.Fail(err)
	}
	var res *web.Response
	if r.URL.Query().Get("thumb") == "1" && f.Thumbnail != "" {
		res = web.DiskFile(disk, f.Thumbnail).WithHeader("Content-Type", "image/jpeg")
	} else if strings.HasPrefix(f.Mime, "image/") && f.Mime != "image/svg+xml" {
		res = web.DiskFile(disk, f.Path).WithHeader("Content-Type", f.Mime)
	} else {
		res = web.DiskDownload(disk, f.Path, f.Name)
	}
	return res.WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff")
}
