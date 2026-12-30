package listeners

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
	"app/services"
)

var All = []laravel.Listener{
	laravel.Listen(func(ctx context.Context, e model.Created[models.Notification]) error {
		n := e.Model
		if n.UserID == n.ActorID || !services.From(ctx).PushEnabled() {
			return nil
		}
		_, err := queue.Dispatch(ctx, jobs.SendPush{UserID: n.UserID, NotificationID: n.ID})
		return err
	}),
	laravel.Listen(func(ctx context.Context, e model.Created[models.Message]) error {
		m := e.Model
		if !services.From(ctx).PushEnabled() {
			return nil
		}
		_, err := queue.Dispatch(ctx, jobs.SendPush{MessageID: m.ID, Lobby: m.ConversationCode == "lobby"})
		return err
	}),
}
