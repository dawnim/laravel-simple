package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBillsTable(ctx context.Context) error {
	if err := ledger(ctx, "bills", "余额"); err != nil {
		return err
	}
	return ledger(ctx, "score_bills", "积分")
}

func ledger(ctx context.Context, name, label string) error {
	return schema.Create(ctx, name, func(table *schema.Blueprint) {
		table.Comment("用户" + label + "流水")
		table.ID()
		table.BigInteger("user_id").Comment("用户")
		table.BigInteger("admin_id").Default(0).Comment("操作管理员")
		table.String("kind").Length(24).Comment("变动原因")
		table.BigInteger("resource_id").Default(0).Comment("来源记录")
		table.String("request_id").Length(96).Unique().Comment("业务请求号")
		table.BigInteger("before").Comment("变动前" + label)
		table.BigInteger("value").Comment("变动" + label)
		table.BigInteger("after").Comment("变动后" + label)
		table.String("remark").Default("").Comment("调整说明")
		table.BigInteger("created_at").Comment("发生时间")
		table.Index("user_id", "id")
	})
}
