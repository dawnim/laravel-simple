package routes

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"

	"app/handlers/community"
)

var CommunityMenus = []admin.AdminMenu{
	{Key: "bbs", Title: "社区管理", Path: "/bbs", Icon: "ri:discuss-line", Type: "directory", Sort: 400},
	{Key: "bbs.boards", Title: "版块管理", Path: "/bbs/boards", Icon: "ri:layout-grid-line", ParentKey: "bbs", Type: "page", Sort: 410,
		Actions: []admin.MenuAction{{Key: "store", Title: "新增"}, {Key: "update", Title: "修改"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.topics", Title: "主题管理", Path: "/bbs/topics", Icon: "ri:article-line", ParentKey: "bbs", Type: "page", Sort: 420,
		Actions: []admin.MenuAction{{Key: "pin", Title: "置顶"}, {Key: "lock", Title: "锁定"}, {Key: "move", Title: "移版"}, {Key: "status", Title: "更改状态"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.replies", Title: "回复管理", Path: "/bbs/replies", Icon: "ri:chat-3-line", ParentKey: "bbs", Type: "page", Sort: 430,
		Actions: []admin.MenuAction{{Key: "status", Title: "更改状态"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.users", Title: "社区用户", Path: "/bbs/users", Icon: "ri:group-line", ParentKey: "bbs", Type: "page", Sort: 440,
		Actions: []admin.MenuAction{{Key: "mute", Title: "禁言"}, {Key: "status", Title: "更改状态"}}},
	{Key: "bbs.messages", Title: "聊天大厅", Path: "/bbs/messages", Icon: "ri:chat-smile-3-line", ParentKey: "bbs", Type: "page", Sort: 450,
		Actions: []admin.MenuAction{{Key: "hide", Title: "隐藏消息"}, {Key: "manage", Title: "开关大厅"}}},
}

// Forum records belong to front-end users. An administrator's own user ID
// or department can never establish ownership of these site-wide records.
func communityAccess(keys ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		me := admin.CurrentUser(r)
		for _, key := range keys {
			if me.CanAll(key) {
				return next(r)
			}
		}
		return web.Abortf(403, "需要相应社区权限和全站数据范围")
	})
}

func Community(route *routing.Router, _ *config.Config) {
	bbs := route.Prefix("/admin/bbs").Middleware(auth.Via(services.Authenticate))
	bbs.Get("/boards", community.Boards).Middleware(communityAccess("bbs.boards.index", "bbs.topics.move"))
	bbs.Get("/boards/{id}", community.Board).Middleware(communityAccess("bbs.boards.index"))
	bbs.Post("/boards", community.SaveBoard).Middleware(communityAccess("bbs.boards.store"))
	bbs.Patch("/boards/{id}", community.SaveBoard).Middleware(communityAccess("bbs.boards.update"))
	bbs.Put("/boards/{id}", community.SaveBoard).Middleware(communityAccess("bbs.boards.update"))
	bbs.Delete("/boards/{id}", community.DeleteBoard).Middleware(communityAccess("bbs.boards.destroy"))
	bbs.Delete("/boards", community.DeleteBoard).Middleware(communityAccess("bbs.boards.destroy"))
	bbs.Get("/topics/{id}", community.Topic).Middleware(communityAccess("bbs.topics.index"))
	bbs.Patch("/lobby", community.Lobby).Middleware(communityAccess("bbs.messages.manage"))
	for _, m := range CommunityMenus {
		if m.Type != "page" || m.Key == "bbs.boards" {
			continue
		}
		name := strings.TrimPrefix(m.Key, "bbs.")
		read := communityAccess(m.Key + ".index")
		bbs.Get("/"+name, community.Index(name)).Middleware(read)
		if name != "users" {
			bbs.Get("/"+name+"/{id}/attachments/{attachment}", community.Attachment(name)).Middleware(read)
		}
		for _, a := range m.Actions {
			if a.Key != "manage" {
				bbs.Patch("/"+name+"/{id}/"+a.Key, community.Update(name, a.Key)).Middleware(communityAccess(m.Key + "." + a.Key))
			}
		}
	}
}
