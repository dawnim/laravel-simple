package community

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Boards(r *web.Request) *web.Response {
	f, err := r.Query[handlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Result(handlers.ListOptions(r, model.Query[models.Board]().OrderBy("sort").OrderBy("id"), f, "name"))
}

func Board(r *web.Request) *web.Response { return handlers.Show[models.Board](r) }

type BoardInput struct {
	Name        *string `json:"name"`
	Icon        *string `json:"icon"`
	Description *string `json:"description"`
	Status      *int64  `json:"status"`
	Sort        *int64  `json:"sort"`
}

func SaveBoard(r *web.Request) *web.Response {
	f, err := r.Bind[BoardInput]()
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Save(r, "app.bbs.boards", func(ctx context.Context, b *models.Board) error {
		if b.ID == 0 {
			b.Status = 1
		}
		if f.Name != nil {
			b.Name = strings.TrimSpace(*f.Name)
		}
		if f.Icon != nil {
			b.Icon = *f.Icon
		}
		if f.Description != nil {
			b.Description = *f.Description
		}
		if f.Sort != nil {
			b.Sort = *f.Sort
		}
		if f.Status != nil {
			b.Status = *f.Status
		}
		if b.Name == "" || utf8.RuneCountInString(b.Name) > 80 || utf8.RuneCountInString(b.Icon) > 80 || utf8.RuneCountInString(b.Description) > 255 || b.Status != 1 && b.Status != 2 {
			return web.Errorf(422, "请检查版块名称、简介和状态")
		}
		return actions.Changed(ctx, "bbs.boards.changed", b.ID)
	}, func(b models.Board) int64 { return b.ID })
}

func DeleteBoard(r *web.Request) *web.Response {
	return handlers.Destroy(r, "app.bbs.boards", func(ctx context.Context, b models.Board) error {
		if err := handlers.InUse(model.Query[models.Topic]().WhereEq("board_id", b.ID).WhereNull("deleted_at").Exists(ctx)); err != nil {
			return err
		}
		return actions.Changed(ctx, "bbs.boards.changed", b.ID)
	})
}
