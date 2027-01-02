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
	DeviceID  int64                          `db:",default" json:"-"`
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

func (u User) MemberID() string { return fmt.Sprintf("user-%d", u.SessionID) }

func ValidSession(ctx context.Context, channel, member string) bool {
	var user User
	if _, err := fmt.Sscanf(member, "user-%d", &user.SessionID); err != nil || user.MemberID() != member {
		return false
	}
	number, err := ActiveTokens(ctx).WhereEq("user_tokens.id", user.SessionID).Value[string](ctx, "users.unique_id")
	return err == nil && channel == "user."+number
}
