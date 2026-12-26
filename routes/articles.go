package routes

import (
	admin "github.com/dawnim/laravel-go-server/routes"

	"app/handlers/articles"
)

var Articles = admin.Resource{
	NoMenu:   true,
	Transfer: &articles.Transfers,
	Name:     "articles", Title: "文章管理", Icon: "ri:article-line",
	Index: articles.Index, Show: articles.Show, Store: articles.Store, Update: articles.Update, Destroy: articles.Destroy,
}
