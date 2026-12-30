package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsRepliesTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_replies", func(table *schema.Blueprint) {
		table.Comment("论坛:回复")
		table.ID()
		table.BigInteger("topic_id").Comment("主题")
		table.BigInteger("user_id").Comment("作者")
		table.String("request_id").Length(64).Comment("请求号")
		table.BigInteger("reply_to_id").Nullable().Comment("回复目标")
		table.Boolean("is_quote").Comment("是否引用")
		table.Text("content").Comment("正文")
		table.JSON("image_ids").Comment("图片")
		table.TinyInteger("status").Comment("状态 1正常 2隐藏或停用")
		table.BigInteger("deleted_at").Nullable().Comment("删除时间")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
		table.Index("topic_id", "id")
		table.Index("user_id", "id")
		table.Index("user_id", "request_id")
	})
}
