package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct{ DemoUserPassword string }

func New(env *config.Env, app *laravel.App) Services {
	return Services{DemoUserPassword: env.String("DEMO_USER_PASSWORD")}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
