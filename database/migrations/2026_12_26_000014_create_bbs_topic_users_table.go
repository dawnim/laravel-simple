package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsTopicUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_topic_users", func(table *schema.Blueprint) {
		table.Comment("论坛:主题互动")
		table.ID()
		table.BigInteger("topic_id").Comment("主题")
		table.BigInteger("user_id").Comment("用户")
		table.BigInteger("liked_at").Nullable().Comment("点赞时间")
		table.BigInteger("favorited_at").Nullable().Comment("收藏时间")
		table.Unique("topic_id", "user_id")
		table.Index("user_id", "favorited_at", "topic_id")
	})
}
