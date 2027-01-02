package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/dawnim/laravel-go-server/handlers/deviceactivity"
	adminroutes "github.com/dawnim/laravel-go-server/routes"
	"github.com/dawnim/laravel-go-server/services"

	"app/handlers/apitokens"
	"app/handlers/boards"
	"app/handlers/conversationblocks"
	"app/handlers/conversationreads"
	"app/handlers/conversations"
	"app/handlers/forum"
	"app/handlers/forumusers"
	"app/handlers/media"
	"app/handlers/messages"
	"app/handlers/notices"
	"app/handlers/reactions"
	"app/handlers/replies"
	"app/handlers/topics"
	"app/models"
)

var apiCategories = map[string][]string{
	"/api/bbs/footer":                      {"通用服务", "站点信息"},
	"/api/bbs/app-update":                  {"通用服务", "应用更新"},
	"/api/bbs/announcements":               {"社区内容", "社区公告"},
	"/api/bbs/boards":                      {"社区内容", "社区版块"},
	"/api/bbs/topics":                      {"社区内容", "主题与动态"},
	"/api/bbs/topics/{id}/replies":         {"社区内容", "帖子回复"},
	"/api/bbs/replies":                     {"社区内容", "帖子回复"},
	"/api/bbs/topics/{id}/like":            {"社区内容", "点赞收藏"},
	"/api/bbs/topics/{id}/favorite":        {"社区内容", "点赞收藏"},
	"/api/bbs/{resource}/{id}/attachments": {"通用服务", "附件管理"},
	"/api/bbs/users":                       {"社区成员", "社区用户"},
	"/api/bbs/me":                          {"社区成员", "个人中心"},
	"/api/bbs/me/bills":                    {"社区成员", "余额流水"},
	"/api/bbs/me/score-bills":              {"社区成员", "积分流水"},
	"/api/bbs/me/replies":                  {"社区内容", "帖子回复"},
	"/api/bbs/me/favorites":                {"社区内容", "点赞收藏"},
	"/api/bbs/me/reactions":                {"社区内容", "点赞收藏"},
	"/api/bbs/notifications":               {"消息中心", "站内通知"},
	"/api/bbs/unread":                      {"消息中心", "站内通知"},
	"/api/bbs/conversations":               {"消息中心", "即时聊天"},
	"/api/device-activity":                 {"通用服务", "设备活跃"},
	"/api/web-push":                        {"消息中心", "系统推送"},
	"/api/bbs/lobby/online":                {"消息中心", "聊天广场"},
	"/api/bbs/lobby/messages":              {"消息中心", "聊天广场"},
	"/api/bbs/messages":                    {"消息中心", "即时聊天"},
}

func API(route *routing.Router, _ *config.Config) {
	route.Get("/version", version)
	route.Post("/register", apitokens.Register).Middleware(middleware.ThrottlePerMinute(10))
	route.Post("/login", apitokens.Store).Middleware(middleware.ThrottlePerMinute(10))

	guard := auth.Via(apitokens.User)
	route.Post("/device-activity", deviceactivity.Store).Middleware(guard.Optional(), middleware.ThrottlePerMinute(60).WithBucket("device-activity"))
	account := route.Middleware(guard)
	account.Get("/profile", func(r *web.Request) *web.Response { return web.JSON(models.CurrentUser(r)) })
	account.Post("/logout", apitokens.Destroy)
	account.Post("/devices", apitokens.BindDevice)
	account.Get("/web-push", apitokens.WebPush)
	account.Put("/web-push", apitokens.BindWebPush)
	account.Delete("/web-push", apitokens.UnbindWebPush)
	Channels(account)
	adminroutes.UserAttachments(account, func(r *web.Request) services.Owner {
		return services.Owner{Type: "user", ID: models.CurrentUser(r).ID}
	})

	bbs := route.Prefix("/bbs")
	public := bbs.Middleware(guard.Optional())
	signed := bbs.Middleware(guard)

	public.Get("/announcements", forum.Announcements)
	public.Get("/announcements/{id}", forum.Announcement)
	bbs.Get("/footer", forum.Footer)
	bbs.Get("/app-update", forum.AppUpdate)
	public.Get("/boards", boards.Index)
	public.Get("/{resource}/{id}/attachments/{attachment}", media.Show)

	public.Get("/topics", topics.Index)
	public.Get("/topics/{id}", topics.Show)
	public.Post("/topics/{id}/views", topics.View)
	signed.Post("/topics", topics.Store)
	signed.Patch("/topics/{id}", topics.Update)
	signed.Delete("/topics/{id}", topics.Destroy)

	public.Get("/topics/{id}/replies", replies.Index)
	signed.Post("/topics/{id}/replies", replies.Store)
	signed.Patch("/replies/{id}", replies.Update)
	signed.Delete("/replies/{id}", replies.Destroy)

	signed.Put("/topics/{id}/like", reactions.Like)
	signed.Delete("/topics/{id}/like", reactions.Like)
	signed.Put("/topics/{id}/favorite", reactions.Favorite)
	signed.Delete("/topics/{id}/favorite", reactions.Favorite)

	public.Get("/users/{id}", forumusers.Show)
	signed.Get("/users", forumusers.Index)
	signed.Post("/users/{id}/ban", forumusers.Ban)
	signed.Patch("/me", forumusers.Update)
	signed.Get("/me/bills", forumusers.Bills[models.Bill])
	signed.Get("/me/score-bills", forumusers.Bills[models.ScoreBill])
	signed.Get("/me/reactions", topics.Interactions)
	signed.Get("/me/replies", replies.Index)
	signed.Get("/me/favorites", topics.Favorites)

	signed.Get("/unread", notices.Unread)
	signed.Get("/notifications", notices.Index)
	signed.Put("/notifications/{id}/read", notices.Read)
	signed.Put("/notifications/read", notices.Read)

	signed.Get("/lobby/online", conversations.Online)
	signed.Patch("/lobby/messages/{id}", messages.Moderate)
	signed.Delete("/lobby/messages/{id}", messages.Moderate)
	signed.Get("/conversations", conversations.Index)
	signed.Post("/conversations", messages.Store)
	signed.Get("/conversations/{id}/messages", messages.Index)
	signed.Post("/conversations/{id}/messages", messages.Store)
	signed.Put("/conversations/{id}/read", conversationreads.Update)
	signed.Put("/conversations/{id}/block", conversationblocks.Update)
	signed.Delete("/conversations/{id}/block", conversationblocks.Update)
	signed.Delete("/messages/{id}", messages.Destroy)
	signed.Put("/messages/{id}/attachments/{attachment}/played", media.Played)
	signed.Put("/messages/{id}/reaction", messages.Reaction)
	signed.Delete("/messages/{id}/reaction", messages.Reaction)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
