package migrations

import (
	"context"

	"github.com/dawnim/laravel-go-server/support/identity"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.Comment("业务用户表")
		table.ID()
		identity.UserColumn(table)
		table.String("username").Length(30).Default("").Index().Comment("公开用户名")
		table.String("login_region").Length(80).Default("").Comment("最近登录地区")
		table.String("avatar").Length(1024).Default("").Comment("头像链接")
		table.BigInteger("avatar_id").Default(0).Comment("头像附件")
		table.TinyInteger("status").Default(1).Comment("状态 1正常 2停用")
		table.BigInteger("balance").Default(0).Comment("可用积分")
		table.TinyInteger("moderator").Default(0).Comment("社区管理员")
		table.BigInteger("muted_until").Nullable().Comment("禁言截止时间")
		table.TinyInteger("lobby_mute").Default(1).Comment("聊天广场普通消息免打扰")
		table.TinyInteger("lobby_mention_mute").Default(0).Comment("聊天广场提及、回复和引用免打扰")
		table.String("name").Comment("姓名")
		table.String("email").Comment("登录邮箱").Index()
		table.BigInteger("email_verified_at").Nullable().Comment("邮箱验证时间")
		table.String("password").Comment("密码哈希")
		table.BigInteger("created_at").Comment("创建时间")
		table.BigInteger("updated_at").Comment("修改时间")
	})
}
