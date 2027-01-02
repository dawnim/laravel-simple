package models

import (
	"context"
	"strconv"

	"github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type User struct {
	ID               int64  `json:"-"`
	UniqueID         string `json:"unique_id"`
	Username         string `json:"username"`
	LoginRegion      string `json:"login_region,omitempty"`
	Avatar           string `db:"-" json:"avatar"`
	AvatarID         int64  `json:"avatar_id"`
	Status           int64  `db:",default" json:"status"`
	Balance          int64  `json:"balance"`
	Score            int64  `json:"score"`
	Moderator        int64  `json:"moderator"`
	LobbyMute        int64  `db:",default" json:"lobby_mute"`
	LobbyMentionMute int64  `json:"lobby_mention_mute"`
	MutedUntil       *int64 `json:"muted_until"`
	Name             string `json:"name"`
	Email            string `json:"email,omitempty"`
	EmailVerifiedAt  *int64 `json:"email_verified_at"`
	Password         string `json:"-"`
	SessionID        int64  `db:"-" json:"-"`
	models.Timestamps
}

func (u User) AuthIdentifier() string    { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string      { return u.Password }
func (u User) AuthRememberToken() string { return "" }

func CurrentUser(ctx context.Context) *User { return auth.User[User](ctx) }

func AvatarURL(uniqueID string, fileID int64) string {
	if fileID == 0 || uniqueID == "" {
		return ""
	}
	return "/api/bbs/users/" + uniqueID + "/attachments/" + strconv.FormatInt(fileID, 10)
}

type Profile struct {
	Moderator   int64  `json:"moderator"`
	ID          int64  `json:"-"`
	UniqueID    string `json:"unique_id"`
	Username    string `json:"username"`
	Name        string `json:"name"`
	LoginRegion string `json:"login_region,omitempty"`
	AvatarID    int64  `json:"-"`
	Avatar      string `db:"-" json:"avatar"`
}

func Profiles() *db.Query {
	return db.Table("users").Select("id", "unique_id", "username", "name", "avatar_id", "moderator")
}

func LoadProfiles(ctx context.Context, q *db.Query) ([]Profile, error) {
	users, err := q.Get[Profile](ctx)
	for i, user := range users {
		users[i].Avatar = AvatarURL(user.UniqueID, user.AvatarID)
	}
	return users, err
}
