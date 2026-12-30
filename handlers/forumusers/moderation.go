package forumusers

import (
	"context"
	"log/slog"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Ban(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	if me.Moderator != 1 || actions.CanPost(r) != nil {
		return web.Abort(403)
	}
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		q := db.Table("users").WhereEq("id", id)
		moderator, err := q.LockForUpdate().Value[int64](ctx, "moderator")
		if err != nil {
			return err
		}
		if moderator == 1 || id == me.ID {
			return web.Errorf(403, "无法封禁社区管理员")
		}
		if _, err = q.Update(ctx, db.Values{"status": 2, "updated_at": date.Now(ctx).Unix()}); err != nil {
			return err
		}
		return actions.RevokeSessions(ctx, id)
	})
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "社区封禁", "moderator", me.ID, "user", id)
	return web.NoContent()
}

func Bills(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	page, err := model.Query[models.Bill]().Select("id", "kind", "before", "value", "after", "created_at").WhereEq("user_id", me.ID).OrderByDesc("id").Paginate[models.Bill](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": page.Items(), "page": page.CurrentPage(), "per_page": page.PerPage(), "total": page.Total(), "balance": me.Balance})
}
