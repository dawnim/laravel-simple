package models

import (
	"context"
	"fmt"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type UserToken struct {
	ID        int64                          `json:"id"`
	UserID    int64                          `json:"user_id"`
	SHA256    string                         `db:"sha256" json:"-"`
	ExpiresAt int64                          `json:"expires_at"`
	Platform  string                         `json:"-"`
	PushToken *string                        `json:"-"`
	WebPush   *db.JSON[webpush.Subscription] `json:"-"`
}

func ActiveTokens(ctx context.Context) *db.Query {
	// HTTP、WebSocket 和推送共用主库中的会话状态，退出和封禁立即生效。
	return db.Table("user_tokens").On(db.From(ctx).Writer()).Join("users", "users.id", "=", "user_tokens.user_id").
		WhereEq("users.status", 1).WhereGt("user_tokens.expires_at", date.Now(ctx).Unix())
}

func (u User) MemberID() string { return fmt.Sprintf("user-%d-%d", u.ID, u.SessionID) }

func ValidSession(ctx context.Context, channel, member string) bool {
	var user User
	if _, err := fmt.Sscanf(member, "user-%d-%d", &user.ID, &user.SessionID); err != nil || user.MemberID() != member || channel != "user."+user.AuthIdentifier() {
		return false
	}
	ok, err := ActiveTokens(ctx).WhereEq("user_tokens.user_id", user.ID).WhereEq("user_tokens.id", user.SessionID).Exists(ctx)
	return err == nil && ok
}
