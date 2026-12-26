package notifications

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
)

type Interaction struct{ Row *models.Notification }

func (n Interaction) Messages(context.Context, *models.User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n}}, nil
}

var Inbox = notification.NewChannel("bbs-inbox", func(u *models.User) int64 { return u.ID }, func(ctx context.Context, recipient int64, n Interaction) error {
	n.Row.UserID = recipient
	return model.Create(ctx, n.Row)
})
