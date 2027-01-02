package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/forum"
)

func Web(route *routing.Router, cfg *config.Config) {
	site := route.Middleware(web.MiddlewareFunc(forum.Localize))
	site.Get("/", forum.Index)
	site.Get("/download", forum.Download)
	route.Get("/download/qr", forum.DownloadQR)
	site.Get("/u/{user}", forum.Index)
	site.Get("/t/{id}", forum.Show)
	site.Get("/announcements/{id}", forum.ShowAnnouncement)
	site.Get("/compose", forum.Private("发布主题", "compose"))
	site.Get("/settings", forum.Private("个人设置", "settings"))
	site.Get("/settings/bills", forum.Private("账户明细", "bills"))
	site.Get("/messages", forum.Private("消息", "messages"))
	site.Get("/messages/{chat}", forum.Private("消息", "messages"))
	route.View("/admin/", "app", nil)
}
