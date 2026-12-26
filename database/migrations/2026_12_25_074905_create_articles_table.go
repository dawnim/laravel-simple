package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArticlesTable(ctx context.Context) error {
	return schema.Create(ctx, "articles", func(table *schema.Blueprint) {
		table.Comment("文章管理")
		table.ID()
		table.String("title").Comment("标题")
		table.Text("content").Comment("正文")
		table.TinyInteger("status").Comment("状态")
		table.BigInteger("created_by").Default(0).Comment("创建人").Index()
		table.BigInteger("department_id").Default(0).Comment("所属部门").Index()
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
	})
}
