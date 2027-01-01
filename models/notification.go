package models

import "go.laravel.com/db"

type Notification struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"-"`
	ActorID    int64             `json:"-"`
	SourceType string            `json:"source_type"`
	SourceID   int64             `json:"source_id"`
	Reasons    db.JSON[[]string] `json:"reasons"`
	CreatedAt  int64             `json:"created_at"`
	ReadAt     *int64            `json:"read_at"`
}

func (Notification) TableName() string { return "bbs_notifications" }
