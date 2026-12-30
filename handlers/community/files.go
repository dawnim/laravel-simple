package community

import (
	"fmt"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

var FileResources = services.FileResources{
	Scopes: map[string]string{
		"bbs_announcement": "社区公告", "bbs_topic": "论坛主题", "bbs_reply": "论坛回复", "bbs_avatar": "用户头像", "bbs_message": "论坛聊天",
	},
	PreviewPermissions: map[string]string{
		"bbs_announcement": "bbs.announcements.index", "bbs_topic": "bbs.topics.index", "bbs_reply": "bbs.replies.index", "bbs_avatar": "bbs.users.index",
	},
	Describe: describeFiles,
}

// 查询沿用社区管理的数据权限。私信不返回文件名、发件人或正文。
func describeFiles(r *web.Request, rows []services.FileUsage) error {
	me := admin.CurrentUser(r)
	for _, src := range []struct{ scope, table, page, label string }{
		{"bbs_announcement", "bbs_announcements", "announcements", "title"},
		{"bbs_topic", "bbs_topics", "topics", "COALESCE(title, text)"},
		{"bbs_reply", "bbs_replies", "replies", "content"},
		{"bbs_message", "bbs_messages", "messages", "content"},
		{"bbs_avatar", "users", "users", "name"},
	} {
		refs := make(map[int64]*services.FileUsage)
		var ids []int64
		allowed := me.CanAll("bbs." + src.page + ".index")
		for i := range rows {
			ref := &rows[i]
			if ref.Scope != src.scope {
				continue
			}
			if !allowed || src.page == "messages" {
				ref.Name, ref.UploaderName, ref.UserID = "", "", 0
			}
			if allowed && ref.ResourceTable == src.table {
				ids = append(ids, ref.ResourceID)
				refs[ref.ResourceID] = ref
			}
		}
		if len(ids) == 0 {
			continue
		}
		q := db.Table(src.table).WhereIn("id", ids).Select("id").SelectRaw(src.label + " AS label")
		switch src.page {
		case "topics":
			q = q.SelectRaw("title IS NOT NULL AS article").WhereNull("deleted_at")
		case "replies":
			q = q.WhereNull("deleted_at")
		case "messages":
			for _, ref := range refs {
				ref.ScopeTitle = "论坛私信"
			}
			q = q.WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at")
		}
		items, err := q.Get[struct {
			ID      int64
			Label   string
			Article bool
		}](r)
		if err != nil {
			return err
		}
		for _, item := range items {
			ref := refs[item.ID]
			if src.page == "topics" {
				ref.ScopeTitle = "论坛动态"
				if item.Article {
					ref.ScopeTitle = "论坛长帖"
				}
			}
			if src.page == "messages" {
				ref.ScopeTitle = "公共聊天"
			}
			ref.Title = str.LimitWith(item.Label, 60, "…")
			ref.Link = fmt.Sprintf("/bbs/%s?record=%d", src.page, item.ID)
		}
	}
	return nil
}
