package models

import (
	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
)

type Topic struct {
	ID            int64            `json:"id"`
	BoardID       int64            `json:"board_id"`
	UserID        int64            `json:"-"`
	Region        string           `json:"region"`
	Place         string           `json:"place,omitempty"`
	RequestID     string           `json:"-"`
	Title         *string          `json:"title"`
	Text          string           `json:"text"`
	ImageIDs      db.JSON[[]int64] `db:"image_ids" json:"image_ids"`
	PinnedAt      *int64           `json:"pinned_at"`
	LockedAt      *int64           `json:"locked_at"`
	Status        int64            `json:"status"`
	ViewCount     int64            `json:"view_count"`
	ReplyCount    int64            `json:"reply_count"`
	LikeCount     int64            `json:"like_count"`
	FavoriteCount int64            `json:"favorite_count"`
	LastReplyAt   *int64           `json:"last_reply_at"`
	DeletedAt     *int64           `json:"deleted_at"`
	admin.Timestamps
}

func (Topic) TableName() string { return "bbs_topics" }
