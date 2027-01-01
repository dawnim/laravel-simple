package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBbsTopicsTable(ctx context.Context) error {
	return schema.Create(ctx, "bbs_topics", func(table *schema.Blueprint) {
		table.Comment("论坛:主题")
		table.ID()
		table.BigInteger("board_id").Comment("版块")
		table.BigInteger("user_id").Comment("作者")
		table.String("region").Length(80).Default("").Comment("发布属地")
		table.String("place").Length(80).Default("").Comment("动态标记地点")
		table.String("request_id").Length(64).Comment("请求号")
		table.String("title").Length(200).Nullable().Comment("长帖标题")
		table.String("text").Length(512).Default("").Comment("动态或摘要")
		table.JSON("image_ids").Comment("图片")
		table.BigInteger("pinned_at").Nullable().Comment("置顶时间")
		table.BigInteger("locked_at").Nullable().Comment("锁定时间")
		table.TinyInteger("status").Comment("状态 1正常 2隐藏或停用")
		table.BigInteger("view_count").Comment("浏览数")
		table.Integer("reply_count").Comment("回复数")
		table.Integer("like_count").Comment("点赞数")
		table.Integer("favorite_count").Comment("收藏数")
		table.BigInteger("last_reply_at").Nullable().Comment("最后回复时间")
		table.BigInteger("deleted_at").Nullable().Comment("删除时间")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
		active := table.BigInteger("active_at").Comment("最后活跃时间")
		const expression = "COALESCE(last_reply_at, created_at)"
		if db.From(ctx).Dialect() == db.Postgres {
			active.StoredAs(expression)
		} else {
			active.VirtualAs(expression)
		}
		table.Index("status", "deleted_at", "pinned_at", "active_at", "id").Name("bbs_topics_active")
		table.Index("status", "deleted_at", "board_id", "pinned_at", "active_at", "id").Name("bbs_topics_board_active")
		table.Index("status", "created_at", "id")
		table.Index("user_id", "id")
		table.Index("user_id", "request_id")
	})
}
