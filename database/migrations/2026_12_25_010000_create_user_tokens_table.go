package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUserTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "user_tokens", func(table *schema.Blueprint) {
		table.Comment("业务用户登录凭证")
		table.ID()
		table.BigInteger("user_id").Comment("业务用户").Index()
		table.BigInteger("device_id").Default(0).Comment("登录设备").Index()
		table.String("sha256").Length(64).Comment("令牌摘要").Index()
		table.BigInteger("expires_at").Comment("过期时间").Index()
		table.String("platform").Length(7).Default("").Comment("移动平台")
		table.String("push_token").Length(512).Nullable().Unique().Comment("设备推送令牌或 Web Push 地址摘要")
		table.JSON("web_push").Nullable().Comment("Web Push 订阅")
	})
}
