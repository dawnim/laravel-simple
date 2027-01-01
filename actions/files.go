package actions

import (
	"context"
	"slices"
	"strings"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func SyncPostFiles(ctx context.Context, editor services.Owner, uid int64, kind string, old, ids []int64) ([]int64, error) {
	// 代为编辑时只允许保留或移除原帖里的图片，不能读取作者图库。
	if editor.Type == "admin" {
		if !admin.CurrentUser(ctx).Can("admin.attachments.download") {
			for _, id := range ids {
				if !slices.Contains(old, id) {
					return nil, web.Errorf(403, "需要附件下载权限")
				}
			}
		}
		return editor.SyncReferencesFor(ctx, services.Owner{Type: "user", ID: uid}, "bbs_"+kind, old, ids, true)
	}
	if editor.ID != uid {
		for _, id := range ids {
			if !slices.Contains(old, id) {
				return nil, web.Errorf(403, "代为编辑时不能新增图片")
			}
		}
	}
	return SyncFiles(ctx, uid, kind, old, ids)
}

func SyncFiles(ctx context.Context, uid int64, kind string, old, ids []int64) ([]int64, error) {
	owner := services.Owner{Type: "user", ID: uid}
	return owner.SyncReferences(ctx, "bbs_"+kind, old, ids, kind != "message")
}

func ChatAttachments(ctx context.Context, ids []int64, uid int64) (map[int64]ChatAttachment, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	q := db.Table("admin_attachments as a").Join("admin_files as f", "f.id", "=", "a.file_id").
		WhereEq("a.owner_type", "user").WhereEq("a.scope", "bbs_message").WhereIn("a.id", ids).
		Select("a.id", "a.name", "f.size", "f.mime")
	if uid != 0 {
		plays := db.Table("bbs_message_plays").WhereColumn("attachment_id", "=", "a.id").WhereEq("user_id", uid)
		q = q.SelectExists(plays, "played")
	}
	rows, err := q.Get[ChatAttachment](ctx)
	files := make(map[int64]ChatAttachment, len(rows))
	for _, row := range rows {
		row.Mime = ChatMime(row.Mime, row.Name)
		files[row.ID] = row
	}
	return files, err
}

// Android 的 M4A 录音使用通用 MPEG-4 容器，iOS 则带有 M4A 标记。
func ChatMime(mime, name string) string {
	if mime == "audio/x-m4a" || mime == "video/mp4" && strings.HasSuffix(strings.ToLower(name), ".m4a") {
		return "audio/mp4"
	}
	return mime
}

func SetAvatar(ctx context.Context, user *models.User, fileID int64) error {
	var old, next []int64
	if user.AvatarID > 0 {
		old = []int64{user.AvatarID}
	}
	if fileID > 0 {
		next = []int64{fileID}
	}
	ids, err := SyncFiles(ctx, user.ID, "avatar", old, next)
	if err != nil {
		return err
	}
	user.AvatarID = 0
	if len(ids) > 0 {
		user.AvatarID = ids[0]
	}
	user.Avatar = models.AvatarURL(user.UniqueID, user.AvatarID)
	return services.BindAttachments(ctx, "users", user.ID, ids)
}

// 同一个文件可以来自图库或已有引用，按首次出现的顺序去重。
func AttachmentIDs(ids []int64) db.JSON[[]int64] {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return db.NewJSON(unique)
}
