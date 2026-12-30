package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBbsAnnouncementsTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_announcements", func(table *schema.Blueprint) {
		table.Comment("论坛:公告")
		table.ID()
		table.String("title").Length(128).Comment("公告标题")
		table.LongText("content").Comment("公告正文")
		table.JSON("image_ids").Comment("图片")
		table.BigInteger("admin_id").Comment("发布管理员")
		table.TinyInteger("status").Default(2).Comment("状态 1发布 2草稿")
		table.BigInteger("starts_at").Nullable().Comment("上线时间")
		table.BigInteger("ends_at").Nullable().Comment("下线时间")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
		table.Index("status", "id")
	})
}
