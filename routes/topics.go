package routes

import (
	"go.laravel.com/routing"

	"app/handlers/boards"
	"app/handlers/reactions"
	"app/handlers/replies"
	"app/handlers/topics"
)

func Forum(public, signed *routing.Router) {
	public.Get("/boards", boards.Index)
	public.Get("/topics", topics.Index)
	public.Get("/topics/{id}", topics.Show)
	public.Post("/topics/{id}/views", topics.View)
	public.Get("/topics/{id}/replies", replies.Index)
	signed.Post("/topics", topics.Store)
	signed.Patch("/topics/{id}", topics.Update)
	signed.Delete("/topics/{id}", topics.Destroy)
	signed.Post("/topics/{id}/replies", replies.Store)
	signed.Patch("/replies/{id}", replies.Update)
	signed.Delete("/replies/{id}", replies.Destroy)
	signed.Get("/me/reactions", topics.Interactions)
	signed.Get("/me/replies", replies.Index)
	signed.Get("/me/favorites", topics.Favorites)
	signed.Put("/topics/{id}/like", reactions.Like)
	signed.Delete("/topics/{id}/like", reactions.Like)
	signed.Put("/topics/{id}/favorite", reactions.Favorite)
	signed.Delete("/topics/{id}/favorite", reactions.Favorite)
}
