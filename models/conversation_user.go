package models

type ConversationUser struct {
	ID             int64  `json:"id"`
	ConversationID int64  `json:"-"`
	UserID         int64  `json:"user_id"`
	LastReadID     int64  `json:"last_read_id"`
	BlockedAt      *int64 `json:"blocked_at"`
}

func (ConversationUser) TableName() string { return "bbs_conversation_users" }
