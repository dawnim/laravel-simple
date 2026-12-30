package boards

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	boards, err := Active(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": boards})
}

func Active(ctx context.Context) ([]models.Board, error) {
	return model.Query[models.Board]().WhereEq("status", 1).OrderBy("sort").OrderBy("id").Get(ctx)
}
