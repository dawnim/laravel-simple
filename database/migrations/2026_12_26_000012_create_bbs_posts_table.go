package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_posts", func(table *schema.Blueprint) {
		table.Comment("论坛:长帖正文")
		table.ID()
		table.BigInteger("topic_id").Unique().Comment("主题")
		table.LongText("content").Comment("正文")
	})
}
