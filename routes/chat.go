package routes

import (
	"go.laravel.com/routing"

	"app/handlers/conversationblocks"
	"app/handlers/conversationreads"
	"app/handlers/conversations"
	"app/handlers/messages"
)

func Chat(route *routing.Router) {
	route.Get("/conversations", conversations.Index)
	route.Post("/conversations", messages.Store)
	route.Get("/conversations/{id}/messages", messages.Index)
	route.Post("/conversations/{id}/messages", messages.Store)
	route.Put("/conversations/{id}/read", conversationreads.Update)
	route.Put("/conversations/{id}/block", conversationblocks.Update)
	route.Delete("/conversations/{id}/block", conversationblocks.Update)
	route.Delete("/messages/{id}", messages.Destroy)
}
