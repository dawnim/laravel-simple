package commands

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("users:prune-tokens", func(ctx context.Context) error {
		_, err := model.Query[models.UserToken]().Where("expires_at", "<=", date.Now(ctx).Unix()).Delete(ctx)
		return err
	}).Hourly().OnOneRunner()
}
