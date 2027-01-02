package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	admin "github.com/dawnim/laravel-go-server/models"
	adminroutes "github.com/dawnim/laravel-go-server/routes"
	"github.com/dawnim/laravel-go-server/services"

	"app/actions"
	"app/handlers/community"
	"app/models"
)

var Resources = []adminroutes.Resource{}

var Menus = []admin.AdminMenu{
	{Key: "bbs", Title: "社区管理", Path: "/bbs", Icon: "ri:discuss-line", Type: "directory", Sort: 400},
	{Key: "bbs.announcements", Title: "社区公告", Path: "/bbs/announcements", Icon: "ri:megaphone-line", ParentKey: "bbs", Type: "page", Sort: 415,
		Actions: []admin.MenuAction{{Key: "store", Title: "新增"}, {Key: "update", Title: "修改"}, {Key: "publish", Title: "发布"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.boards", Title: "版块管理", Path: "/bbs/boards", Icon: "ri:layout-grid-line", ParentKey: "bbs", Type: "page", Sort: 410,
		Actions: []admin.MenuAction{{Key: "store", Title: "新增"}, {Key: "update", Title: "修改"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.topics", Title: "主题管理", Path: "/bbs/topics", Icon: "ri:article-line", ParentKey: "bbs", Type: "page", Sort: 420,
		Actions: []admin.MenuAction{{Key: "update", Title: "修改"}, {Key: "pin", Title: "置顶"}, {Key: "lock", Title: "锁定"}, {Key: "move", Title: "移版"}, {Key: "status", Title: "更改状态"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.replies", Title: "回复管理", Path: "/bbs/replies", Icon: "ri:chat-3-line", ParentKey: "bbs", Type: "page", Sort: 430,
		Actions: []admin.MenuAction{{Key: "update", Title: "修改"}, {Key: "status", Title: "更改状态"}, {Key: "destroy", Title: "删除"}}},
	{Key: "bbs.users", Title: "社区用户", Path: "/bbs/users", Icon: "ri:group-line", ParentKey: "bbs", Type: "page", Sort: 440,
		Fields:  community.UserFields,
		Actions: []admin.MenuAction{{Key: "update", Title: "修改资料"}, {Key: "password", Title: "重置密码"}, {Key: "moderate", Title: "社区管理授权"}, {Key: "bills", Title: "积分流水"}, {Key: "balance", Title: "余额流水"}, {Key: "adjust", Title: "调整积分"}, {Key: "mute", Title: "禁言"}, {Key: "status", Title: "更改状态"}}},
	{Key: "bbs.messages", Title: "聊天广场", Path: "/bbs/messages", Icon: "ri:chat-smile-3-line", ParentKey: "bbs", Type: "page", Sort: 450,
		Actions: []admin.MenuAction{{Key: "update", Title: "修改"}, {Key: "hide", Title: "隐藏消息"}, {Key: "destroy", Title: "删除"}, {Key: "manage", Title: "开关广场"}}},
}

func Catalog() *adminroutes.Catalog {
	return &adminroutes.Catalog{
		Categories: apiCategories,
		Resources: map[string]adminroutes.Resource{
			"/admin/bbs/announcements":          {Model: models.Announcement{}, Input: community.AnnouncementInput{}},
			"/admin/bbs/boards":                 {Model: models.Board{}, Input: community.BoardInput{}},
			"/admin/bbs/topics":                 {Model: models.Topic{}, Input: actions.TopicInput{}, NoUpdateBody: true},
			"/admin/bbs/replies":                {Model: models.Reply{}, Input: actions.ReplyInput{}, NoUpdateBody: true},
			"/admin/bbs/messages":               {Model: models.Message{}, Input: actions.MessageInput{}, NoUpdateBody: true},
			"/admin/bbs/users/{id}/password":    {Model: models.User{}, Input: community.PasswordInput{}, NoUpdateBody: true},
			"/admin/bbs/users":                  {Model: models.User{}, Input: community.ProfileInput{}, NoUpdateBody: true},
			"/admin/bbs/users/{id}/bills":       {Model: models.Bill{}},
			"/admin/bbs/users/{id}/score-bills": {Model: models.ScoreBill{}, Input: community.BillInput{}},
		},
	}
}

func Admin(catalog *adminroutes.Catalog) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		allow := func(r *routing.Route, keys ...string) {
			catalog.Record(r, keys...).Middleware(communityAccess(keys...))
		}

		bbs := route.Prefix("/admin/bbs").Middleware(auth.Via(services.Authenticate))
		allow(bbs.Get("/announcements", community.Announcements), "bbs.announcements.index")
		allow(bbs.Get("/announcements/{id}", community.Announcement), "bbs.announcements.index")
		allow(bbs.Get("/announcements/{id}/attachments/{attachment}", community.Attachment("announcements")), "bbs.announcements.index")
		allow(bbs.Post("/announcements", community.SaveAnnouncement), "bbs.announcements.store")
		allow(bbs.Patch("/announcements/{id}", community.SaveAnnouncement), "bbs.announcements.update")
		allow(bbs.Patch("/announcements/{id}/publish", community.PublishAnnouncement), "bbs.announcements.publish")
		allow(bbs.Delete("/announcements/{id}", community.DeleteAnnouncement), "bbs.announcements.destroy")
		allow(bbs.Delete("/announcements", community.DeleteAnnouncement), "bbs.announcements.destroy")

		allow(bbs.Get("/boards", community.Boards), "bbs.boards.index", "bbs.topics.move")
		allow(bbs.Get("/boards/{id}", community.Board), "bbs.boards.index")
		allow(bbs.Post("/boards", community.SaveBoard), "bbs.boards.store")
		allow(bbs.Patch("/boards/{id}", community.SaveBoard), "bbs.boards.update")
		allow(bbs.Put("/boards/{id}", community.SaveBoard), "bbs.boards.update")
		allow(bbs.Delete("/boards/{id}", community.DeleteBoard), "bbs.boards.destroy")
		allow(bbs.Delete("/boards", community.DeleteBoard), "bbs.boards.destroy")

		allow(bbs.Get("/topics", community.Index("topics")), "bbs.topics.index")
		allow(bbs.Get("/topics/{id}", community.Topic), "bbs.topics.index")
		allow(bbs.Get("/topics/{id}/attachments/{attachment}", community.Attachment("topics")), "bbs.topics.index")
		allow(bbs.Patch("/topics/{id}", community.EditTopic), "bbs.topics.update")
		allow(bbs.Patch("/topics/{id}/pin", community.Update("topics", "pin")), "bbs.topics.pin")
		allow(bbs.Patch("/topics/{id}/lock", community.Update("topics", "lock")), "bbs.topics.lock")
		allow(bbs.Patch("/topics/{id}/move", community.Update("topics", "move")), "bbs.topics.move")
		allow(bbs.Patch("/topics/{id}/status", community.Update("topics", "status")), "bbs.topics.status")
		allow(bbs.Patch("/topics/{id}/destroy", community.Update("topics", "destroy")), "bbs.topics.destroy")

		allow(bbs.Get("/replies", community.Index("replies")), "bbs.replies.index")
		allow(bbs.Get("/replies/{id}/attachments/{attachment}", community.Attachment("replies")), "bbs.replies.index")
		allow(bbs.Patch("/replies/{id}", community.EditReply), "bbs.replies.update")
		allow(bbs.Patch("/replies/{id}/status", community.Update("replies", "status")), "bbs.replies.status")
		allow(bbs.Patch("/replies/{id}/destroy", community.Update("replies", "destroy")), "bbs.replies.destroy")

		allow(bbs.Get("/users", community.Index("users")), "bbs.users.index")
		allow(bbs.Patch("/users/{id}", community.EditUser), "bbs.users.update")
		allow(bbs.Patch("/users/{id}/password", community.ResetPassword), "bbs.users.password")
		allow(bbs.Patch("/users/{id}/moderate", community.Update("users", "moderate")), "bbs.users.moderate")
		allow(bbs.Patch("/users/{id}/mute", community.Update("users", "mute")), "bbs.users.mute")
		allow(bbs.Patch("/users/{id}/status", community.Update("users", "status")), "bbs.users.status")
		allow(bbs.Get("/users/{id}/bills", community.Bills[models.Bill]), "bbs.users.balance")
		allow(bbs.Get("/users/{id}/score-bills", community.Bills[models.ScoreBill]), "bbs.users.bills")
		allow(bbs.Post("/users/{id}/score-bills", community.Adjust), "bbs.users.adjust")

		allow(bbs.Get("/messages", community.Index("messages")), "bbs.messages.index")
		allow(bbs.Get("/messages/{id}/attachments/{attachment}", community.Attachment("messages")), "bbs.messages.index")
		allow(bbs.Patch("/messages/{id}", community.ModerateMessage), "bbs.messages.update")
		allow(bbs.Delete("/messages/{id}", community.ModerateMessage), "bbs.messages.destroy")
		allow(bbs.Patch("/messages/{id}/hide", community.Update("messages", "hide")), "bbs.messages.hide")
		allow(bbs.Patch("/lobby", community.Lobby), "bbs.messages.manage")
	}
}

// 社区数据属于前台用户，后台账号的部门和个人范围不适用。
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
