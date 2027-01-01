package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsMessagesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "bbs_messages", func(table *schema.Blueprint) {
		table.Comment("论坛:聊天消息")
		table.ID()
		table.ForeignID("conversation_id").Comment("会话")
		table.BigInteger("sender_id").Comment("发送人")
		table.String("request_id").Length(64).Comment("请求号")
		table.Text("content").Comment("消息")
		table.JSON("attachment_ids").Comment("附件")
		table.BigInteger("reply_to_id").Nullable().Comment("引用目标")
		table.Boolean("is_quote").Comment("是否引用")
		table.BigInteger("created_at").Comment("发送时间")
		table.BigInteger("recalled_at").Nullable().Comment("撤回时间")
		table.BigInteger("hidden_at").Nullable().Comment("隐藏时间")
		table.Index("conversation_id", "id")
		table.Index("conversation_id", "sender_id", "request_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "bbs_message_reactions", func(table *schema.Blueprint) {
		table.Comment("论坛:消息回应")
		table.ID()
		table.ForeignID("message_id").Comment("消息")
		table.BigInteger("user_id").Comment("用户")
		table.TinyInteger("emoji").Comment("表情编号")
		table.Unique("message_id", "user_id")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "bbs_message_plays", func(table *schema.Blueprint) {
		table.Comment("论坛:语音已听")
		table.ID()
		table.ForeignID("attachment_id").Comment("消息附件")
		table.BigInteger("user_id").Comment("收听用户")
		table.Unique("attachment_id", "user_id")
	})
}
