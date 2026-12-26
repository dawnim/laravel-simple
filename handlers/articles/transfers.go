package articles

import (
	"context"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"

	"app/models"
)

var Transfers = services.Sheet[models.Article]{
	Name: "articles", Label: "文章", Columns: []string{"标题", "正文", "状态"},
	Allow: services.AllowTransfer("app.articles"),
	Query: func(_ context.Context, filters admin.TransferFilters) *model.Builder[models.Article] {
		return handlers.Filter(model.Query[models.Article](), handlers.Filters{Keyword: filters.Keyword, Status: filters.Status}, "title")
	},
	Scope: func(ctx context.Context, q *model.Builder[models.Article]) (*model.Builder[models.Article], error) {
		return visible(ctx, q, "export")
	},
	Values: func(item models.Article) []string {
		return []string{item.Title, item.Content, strconv.FormatInt(item.Status, 10)}
	},
	Parse: func(ctx context.Context, line int, cols []string) (models.Article, error) {
		item := models.Article{Title: cols[0], Content: cols[1]}
		status, err := strconv.ParseInt(cols[2], 10, 64)
		if err != nil {
			return item, web.Errorf(422, "第 %d 行「状态」应为 1 或 2", line)
		}
		item.Status = status
		if err := validate(item); err != nil {
			return item, web.Errorf(422, "第 %d 行「%s」", line, err)
		}
		err = item.Creating(ctx)
		return item, err
	},
	Audit: func(item models.Article) any {
		return map[string]any{"title": item.Title, "status": item.Status}
	},
}.Resource()
