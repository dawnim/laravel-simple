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
	route.Get("/download/qr.png", forum.DownloadQR)
	site.Get("/u/{user}", forum.Index)
	site.Get("/t/{id}", forum.Show)
	site.Get("/announcements/{id}", forum.ShowAnnouncement)
	site.Get("/compose", forum.Private("发布主题"))
	site.Get("/settings", forum.Private("个人设置"))
	site.Get("/messages", forum.Private("消息"))
	site.Get("/messages/{chat}", forum.Private("消息"))
	route.View("/admin/", "app", nil)
}
