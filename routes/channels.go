package routes

import (
	"context"
	"strings"

	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Channels(route *routing.Router) {
	var channels routing.Channels
	channels.Presence("user.{id}", func(r *web.Request, u *models.User) (*broadcast.Member, error) {
		if r.PathValue("id") != u.AuthIdentifier() {
			return nil, nil
		}
		return &broadcast.Member{ID: u.MemberID(), Info: struct{}{}}, nil
	})
	channels.Private("bbs.lobby", func(r *web.Request, _ *models.User) (bool, error) {
		return actions.LobbyEnabled(r), nil
	})
	channels.Private("bbs.community", func(*web.Request, *models.User) (bool, error) {
		return true, nil
	})
	route.Post("/broadcasting/auth", channels.Authorize)
}

func PrivateChannel(ctx context.Context, channel, personal, memberID string) bool {
	return strings.HasPrefix(personal, "user.") && (channel == "bbs.community" || channel == "bbs.lobby" && actions.LobbyEnabled(ctx))
}
