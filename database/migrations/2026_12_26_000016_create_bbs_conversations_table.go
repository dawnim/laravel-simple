package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"

	"go.laravel.com/schema"
)

func createBbsConversationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "bbs_conversations", func(table *schema.Blueprint) {
		table.Comment("论坛:会话")
		table.ID()
		table.String("code").Length(48).Unique().Comment("会话标识")
		table.BigInteger("last_message_id").Comment("最后消息")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
	}); err != nil {
		return err
	}
	now := time.Now().Unix()
	return db.Table("bbs_conversations").Insert(ctx, db.Values{"code": "lobby", "last_message_id": 0, "created_at": now, "updated_at": now})
}
