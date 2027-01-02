package forumusers

import (
	"context"
	"log/slog"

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
	var target models.User
	err := db.Transaction(r, func(ctx context.Context) error {
		q := db.Table("users").WhereEq("unique_id", r.PathValue("id"))
		var err error
		target, err = q.LockForUpdate().Select("id", "moderator").First[models.User](ctx)
		if err != nil {
			return err
		}
		if target.Moderator == 1 {
			return web.Errorf(403, "无法封禁社区管理员")
		}
		if _, err = q.Update(ctx, db.Values{"status": 2, "updated_at": date.Now(ctx).Unix()}); err != nil {
			return err
		}
		return actions.RevokeSessions(ctx, target.ID)
	})
	if err != nil {
		return web.Fail(err)
	}
	slog.InfoContext(r, "社区封禁", "moderator", me.ID, "user", target.ID)
	return web.NoContent()
}

func Bills[T models.Bill | models.ScoreBill](r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	page, err := model.Query[T]().Select("id", "kind", "before", "value", "after", "created_at").WhereEq("user_id", me.ID).OrderByDesc("id").Paginate[T](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": page.Items(), "page": page.CurrentPage(), "per_page": page.PerPage(), "total": page.Total(), "balance": me.Balance, "score": me.Score}).WithHeader("Cache-Control", "private, no-store")
}
