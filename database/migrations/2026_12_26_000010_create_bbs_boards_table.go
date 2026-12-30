package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createBbsBoardsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "bbs_boards", func(table *schema.Blueprint) {
		table.Comment("论坛:版块")
		table.ID()
		table.String("name").Length(80).Comment("名称")
		table.String("icon").Length(80).Comment("图标")
		table.String("description").Length(255).Comment("简介")
		table.Integer("sort").Comment("排序")
		table.TinyInteger("status").Comment("状态 1正常 2隐藏或停用")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
		table.Index("status", "sort", "id")
	}); err != nil {
		return err
	}
	now := time.Now().Unix()
	return db.Table("bbs_boards").Insert(ctx, db.Values{"name": "综合讨论", "icon": "ri:discuss-line", "description": "分享想法，交流见闻", "status": 1, "sort": 1, "created_at": now, "updated_at": now})
}
