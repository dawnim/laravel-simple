package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_notifications", func(table *schema.Blueprint) {
		table.Comment("论坛:互动通知")
		table.ID()
		table.BigInteger("user_id").Comment("收件人")
		table.BigInteger("actor_id").Comment("发起人")
		table.String("source_type").Length(12).Comment("来源类型")
		table.BigInteger("source_id").Comment("来源记录")
		table.JSON("reasons").Comment("提醒原因")
		table.BigInteger("created_at").Comment("提醒时间")
		table.BigInteger("read_at").Nullable().Comment("已读时间")
		table.Index("user_id", "read_at", "id")
		table.Index("user_id", "id")
		table.Index("source_type", "source_id", "user_id")
	})
}
