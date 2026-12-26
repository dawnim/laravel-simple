package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminroutes "github.com/dawnim/laravel-go-server/routes"
	"github.com/dawnim/laravel-go-server/services"

	"app/handlers/apitokens"
	"app/handlers/articles"
	"app/handlers/forumusers"
	"app/handlers/media"
	"app/handlers/notices"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/register", apitokens.Register).Middleware(middleware.ThrottlePerMinute(10))
	bbs := route.Prefix("/bbs")
	public := bbs.Middleware(auth.Via(apitokens.User).Optional())
	signed := bbs.Middleware(auth.Via(apitokens.User))
	Forum(public, signed)
	Chat(signed)
	public.Get("/users/{id}", forumusers.Show)
	public.Get("/users/{id}/avatar", media.Show)
	public.Get("/{resource}/{id}/attachments/{attachment}", media.Show)
	signed.Get("/users", forumusers.Index)
	signed.Patch("/me", forumusers.Update)
	signed.Get("/unread", notices.Unread)
	signed.Get("/notifications", notices.Index)
	signed.Put("/notifications/{id}/read", notices.Read)
	signed.Put("/notifications/read", notices.Read)
	route.Post("/login", apitokens.Store).Middleware(middleware.ThrottlePerMinute(10))
	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Get("/articles", articles.Published)
		route.Get("/profile", func(r *web.Request) *web.Response { return web.JSON(models.CurrentUser(r)) })
		route.Post("/logout", apitokens.Destroy)
		Channels(route)
		adminroutes.UserAttachments(route, func(r *web.Request) services.Owner { return services.Owner{Type: "user", ID: models.CurrentUser(r).ID} })
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
