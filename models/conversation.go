package models

import (
	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
)

type Conversation struct {
	ID            int64  `json:"id"`
	Code          string `json:"code"`
	LastMessageID int64  `json:"last_message_id"`
	admin.Timestamps
}

func (Conversation) TableName() string { return "bbs_conversations" }

func ConversationID(code string) *db.Query {
	return db.Table("bbs_conversations").WhereEq("code", code).Select("id")
}
