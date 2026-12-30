package models

import (
	"context"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Announcement struct {
	ID       int64            `json:"id"`
	Title    string           `json:"title"`
	Content  string           `json:"content,omitempty"`
	ImageIDs db.JSON[[]int64] `db:"image_ids" json:"image_ids"`
	AdminID  int64            `json:"-"`
	Status   int64            `json:"status"`
	StartsAt *int64           `json:"starts_at"`
	EndsAt   *int64           `json:"ends_at"`
	admin.Timestamps
}

func (Announcement) TableName() string { return "bbs_announcements" }

func VisibleAnnouncements(ctx context.Context) *model.Builder[Announcement] {
	now := date.Now(ctx).Unix()
	return model.Query[Announcement]().WhereEq("status", 1).WhereRaw("(starts_at IS NULL OR starts_at <= ?)", now).WhereRaw("(ends_at IS NULL OR ends_at > ?)", now)
}
