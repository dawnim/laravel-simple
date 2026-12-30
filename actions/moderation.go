package actions

import (
	"context"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"

	"app/models"
)

func RevokeSessions(ctx context.Context, id int64) error {
	tokens := db.Table("user_tokens").WhereEq("user_id", id)
	sessions, err := tokens.Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if _, err = tokens.Delete(ctx); err != nil {
		return err
	}
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		for _, sid := range sessions {
			services.Disconnect(ctx, models.User{ID: id, SessionID: sid}.MemberID())
		}
		return nil
	})
}
