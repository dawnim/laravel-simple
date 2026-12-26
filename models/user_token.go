package models

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

type UserToken struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	SHA256    string `db:"sha256" json:"-"`
	ExpiresAt int64  `json:"expires_at"`
}

func ActiveTokens(ctx context.Context) *model.Builder[UserToken] {
	return model.Query[UserToken]().WhereGt("expires_at", date.Now(ctx).Unix())
}

func (u User) MemberID() string { return fmt.Sprintf("user-%d-%d", u.ID, u.SessionID) }

func ValidSession(ctx context.Context, channel, member string) bool {
	var user User
	if _, err := fmt.Sscanf(member, "user-%d-%d", &user.ID, &user.SessionID); err != nil || user.MemberID() != member || channel != "user."+user.AuthIdentifier() {
		return false
	}
	ok, err := ActiveTokens(ctx).WhereEq("user_id", user.ID).WhereEq("id", user.SessionID).Exists(ctx)
	return err == nil && ok
}
