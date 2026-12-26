package models

import "go.laravel.com/db"

type Message struct {
	ID               int64            `json:"id"`
	ConversationID   int64            `json:"-"`
	ConversationCode string           `db:"-" json:"conversation_id"`
	SenderID         int64            `json:"sender_id"`
	RequestID        string           `json:"request_id"`
	Content          string           `json:"content"`
	AttachmentIDs    db.JSON[[]int64] `db:"attachment_ids" json:"attachment_ids"`
	ReplyToID        *int64           `json:"reply_to_id"`
	IsQuote          bool             `json:"is_quote"`
	CreatedAt        int64            `json:"created_at"`
	RecalledAt       *int64           `json:"recalled_at"`
	HiddenAt         *int64           `json:"hidden_at"`
}

func (Message) TableName() string { return "bbs_messages" }
