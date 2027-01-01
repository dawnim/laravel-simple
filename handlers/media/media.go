package media

import (
	"context"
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
	fileID, err := r.PathInt("attachment")
	if err != nil || fileID <= 0 {
		return web.Abort(404)
	}
	resource := r.PathValue("resource")
	var id int64
	if resource != "users" {
		id, err = handlers.ID(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	var visible bool
	switch resource {
	case "users":
		visible, err = model.Query[models.User]().WhereEq("unique_id", r.PathValue("id")).WhereEq("status", 1).
			WhereEq("avatar_id", fileID).Exists(r)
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
		visible, err = messageFile(r, user.ID, id, fileID).Exists(r)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !visible {
		return web.Abort(404)
	}
	return Serve(r, fileID, resource != "messages")
}

func messageFile(ctx context.Context, uid, id, fileID int64) *db.Query {
	return db.Table("bbs_messages").WhereEq("id", id).WhereNull("recalled_at").WhereNull("hidden_at").
		WhereIn("conversation_id", actions.VisibleConversations(ctx, uid).Select("id")).WhereJSONContains("attachment_ids", fileID)
}

func Played(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	fileID, err := r.PathInt("attachment")
	if err != nil || fileID <= 0 {
		return web.Abort(404)
	}
	uid := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		sender, err := messageFile(ctx, uid, id, fileID).SharedLock().Value[int64](ctx, "sender_id")
		if err != nil {
			return err
		}
		files, err := actions.ChatAttachments(ctx, []int64{fileID}, 0)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(files[fileID].Mime, "audio/") {
			return web.Errorf(404, "语音消息不存在")
		}
		if sender == uid {
			return nil
		}
		created, err := db.Table("bbs_message_plays").InsertOrIgnore(ctx, db.Values{"user_id": uid, "attachment_id": fileID})
		if err != nil || created == 0 {
			return err
		}
		return actions.Changed(ctx, "bbs.message.changed", id, uid)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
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
		res := web.DiskDownload(disk, f.Path, f.Name).WithHeader("Cache-Control", "private, no-store")
		if mime := actions.ChatMime(f.Mime, f.Name); strings.HasPrefix(mime, "audio/") {
			res.WithHeader("Content-Type", mime)
		}
		return res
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
	if preview || avatar && !query.Has("thumb") {
		policy = "private, max-age=300, must-revalidate"
	}
	return res.WithHeader("Cache-Control", policy).WithHeader("ETag", fmt.Sprintf(`"%s-%t"`, f.SHA256, thumb))
}
