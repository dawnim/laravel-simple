package media

import (
	"fmt"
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
	resource := r.PathValue("resource")
	if resource == "" {
		fileID, err := model.Query[models.User]().WhereEq("id", id).WhereEq("status", 1).Value[int64](r, "avatar_id")
		if err != nil {
			return web.Fail(err)
		}
		return Serve(r, fileID, true)
	}
	fileID, err := r.PathInt("attachment")
	if err != nil || fileID <= 0 {
		return web.Abort(404)
	}
	var visible bool
	switch resource {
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
	return Serve(r, fileID, resource != "messages")
}

// Serve streams an attachment after the caller verifies its business record.
func Serve(r *web.Request, fileID int64, public bool) *web.Response {
	f, err := db.Table("admin_attachments as a").Join("admin_files as f", "f.id", "=", "a.file_id").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("a.owner_type", "user").OrWhereEq("a.scope", "bbs_announcement")
		}).WhereEq("a.id", fileID).
		Select("a.name", "a.scope", "f.sha256", "f.disk", "f.path", "f.thumbnail", "f.mime").First[struct {
		Name, Scope, Disk, Path, Thumbnail, Mime string
		SHA256                                   string `db:"sha256"`
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	disk, err := services.PrivateDisk(r, f.Disk)
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(f.Mime, "image/") || f.Mime == "image/svg+xml" {
		return web.DiskDownload(disk, f.Path, f.Name).WithHeader("Cache-Control", "private, no-store")
	}
	// 头像保留透明背景和动图，JPEG 照片优先使用预览。
	query := r.URL.Query()
	avatar := f.Scope == "bbs_avatar"
	preview := query.Get("thumb") == "1" || avatar && f.Mime == "image/jpeg" && !query.Has("thumb")
	thumb := preview && f.Thumbnail != ""
	if thumb {
		f.Path, f.Mime = f.Thumbnail, "image/jpeg"
	}
	res := web.DiskFile(disk, f.Path).WithHeader("Content-Type", f.Mime)
	if !public {
		return res.WithHeader("Cache-Control", "private, no-store")
	}
	// 列表图和带版本的头像可短暂复用，原图每次校验可见性。DiskFile 处理条件请求。
	policy := "private, no-cache"
	if !avatar && preview || avatar && query.Get("v") == fmt.Sprint(fileID) {
		policy = "private, max-age=300, must-revalidate"
	}
	return res.WithHeader("Cache-Control", policy).WithHeader("ETag", fmt.Sprintf(`"%s-%t"`, f.SHA256, thumb))
}
