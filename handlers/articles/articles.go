package articles

import (
	"cmp"
	"context"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"

	"app/models"
)

type Input struct {
	Title   validation.Sometimes[*string] `json:"title"`
	Content validation.Sometimes[*string] `json:"content"`
	Status  validation.Sometimes[int64]   `json:"status"`
}

func visible(ctx context.Context, q *model.Builder[models.Article], action string) (*model.Builder[models.Article], error) {
	return admin.VisibleRecords(ctx, q, "app.articles."+action, "created_by", "department_id")
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[handlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q, err := visible(r, model.Query[models.Article](), "index")
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Result(handlers.List(r, q.OrderByDesc("id"), f, "title"))
}

func Show(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	q, err := visible(r, model.Query[models.Article](), "index")
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Result(q.Find(r, id))
}

func Store(r *web.Request) *web.Response  { return save(r) }
func Update(r *web.Request) *web.Response { return save(r) }

func save(r *web.Request) *web.Response {
	f, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Save(r, "app.articles", func(ctx context.Context, item *models.Article) error {
		if item.ID != 0 {
			scope, err := admin.CurrentUser(ctx).Scope(ctx, "app.articles.update")
			if err != nil {
				return err
			}
			if err := scope.CheckRecord(item.CreatedBy, item.DepartmentID); err != nil {
				return err
			}
		}
		if r.Method == "PATCH" {
			handlers.Default(&f.Title, &item.Title)
			handlers.Default(&f.Content, &item.Content)
			handlers.Default(&f.Status, item.Status)
		}
		item.Title, item.Content, item.Status = handlers.Text(f.Title), handlers.Text(f.Content), f.Status.Value
		return validate(*item)
	}, func(item models.Article) int64 { return item.ID })
}

func Destroy(r *web.Request) *web.Response {
	scope, err := admin.CurrentUser(r).Scope(r, "app.articles.destroy")
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Destroy(r, "app.articles", func(_ context.Context, item models.Article) error {
		return scope.CheckRecord(item.CreatedBy, item.DepartmentID)
	})
}

func validate(item models.Article) error {
	if item.Title == "" || utf8.RuneCountInString(item.Title) > 255 {
		return web.Errorf(422, "标题长度应为 1 至 255 个字符")
	}
	if item.Content == "" || len(item.Content) > 65535 {
		return web.Errorf(422, "请填写正文，最多 65535 字节")
	}
	if item.Status != 1 && item.Status != 2 {
		return web.Errorf(422, "请选择有效的状态")
	}
	return nil
}

func Published(r *web.Request) *web.Response {
	// 已关闭的旧文章接口在移除设置入口后仍保持关闭。
	legacy, err := db.Table("admin_settings").WhereEq("key", "articles").Value[db.JSON[map[string]any]](r, "val")
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if enabled, ok := legacy.V["enabled"]; ok && enabled != true && enabled != "true" {
		return web.Abort(404)
	}
	channel, _ := legacy.V["channel"].(string)
	f, err := r.Query[handlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	f.Status = 1
	if f.PerPage != nil && *f.PerPage == 0 {
		f.PerPage = nil
	}
	page, err := handlers.List(r, model.Query[models.Article]().OrderByDesc("id"), f, "title")
	return handlers.Result(struct {
		handlers.Page[models.Article]
		Channel string `json:"channel"`
	}{page, cmp.Or(channel, "文章")}, err)
}
