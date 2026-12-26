package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsConversationUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_conversation_users", func(table *schema.Blueprint) {
		table.Comment("论坛:私聊成员")
		table.ID()
		table.ForeignID("conversation_id").Comment("会话")
		table.BigInteger("user_id").Comment("成员")
		table.BigInteger("last_read_id").Comment("已读消息")
		table.BigInteger("blocked_at").Nullable().Comment("屏蔽时间")
		table.Unique("conversation_id", "user_id")
		table.Index("user_id", "conversation_id")
	})
}
