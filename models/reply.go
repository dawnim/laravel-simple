package models

import (
	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
)

type Reply struct {
	ID        int64            `json:"id"`
	TopicID   int64            `json:"topic_id"`
	UserID    int64            `json:"user_id"`
	RequestID string           `json:"-"`
	ReplyToID *int64           `json:"reply_to_id"`
	IsQuote   bool             `json:"is_quote"`
	Content   string           `json:"content"`
	ImageIDs  db.JSON[[]int64] `db:"image_ids" json:"image_ids"`
	Status    int64            `json:"status"`
	DeletedAt *int64           `json:"deleted_at"`
	admin.Timestamps
}

func (Reply) TableName() string { return "bbs_replies" }
