package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"

	"app/handlers/forum"
)

func Web(route *routing.Router, cfg *config.Config) {
	site := route.WithHead(head.Head{TitleTemplate: "%s · 青屿社区", SiteName: "青屿社区"})
	site.Get("/", forum.Index)
	site.Get("/u/{user}", forum.Index)
	site.Get("/t/{id}", forum.Show)
	private := site.WithHead(head.Head{Robots: "noindex, nofollow"})
	private.View("/compose", "forum", nil).WithHead(head.Head{Title: "发布主题"})
	private.View("/settings", "forum", nil).WithHead(head.Head{Title: "个人设置"})
	private.View("/messages", "forum", nil).WithHead(head.Head{Title: "消息"})
	private.View("/messages/{chat}", "forum", nil).WithHead(head.Head{Title: "消息"})
	route.View("/admin/", "app", nil)
}
