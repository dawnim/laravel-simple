package seeders

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var All = []laravel.Seeder{{Name: "database", Run: database}}

func database(ctx context.Context) error {
	password := services.From(ctx).DemoUserPassword
	if config.From(ctx).App.Env != config.Local || password == "" {
		return nil
	}
	const email = "reader@example.com"
	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil || exists {
		return err
	}
	if len(password) < 8 || len(password) > 72 {
		return errors.New("请设置 8 至 72 字节的 DEMO_USER_PASSWORD")
	}
	digest, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	return model.Create(ctx, &models.User{Name: "读者", Username: "reader", Email: email, Password: digest})
}
