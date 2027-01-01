package models

import (
	"fmt"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
)

type Conversation struct {
	ID            int64  `json:"id"`
	Code          string `json:"-"`
	LastMessageID int64  `json:"last_message_id"`
	admin.Timestamps
}

func (Conversation) TableName() string { return "bbs_conversations" }

// 私聊配对键含双方主键，仅在创建会话时使用。
func DirectCode(id int64) string { return fmt.Sprintf("dm:%d", id) }

func ConversationID(code string) *db.Query {
	q := db.Table("bbs_conversations").Select("id")
	if code == "lobby" {
		return q.WhereEq("code", code)
	}
	var id int64
	if _, err := fmt.Sscanf(code, "dm:%d", &id); err != nil || code != DirectCode(id) {
		return q.WhereRaw("1 = 0")
	}
	return q.WhereEq("id", id).WhereNe("code", "lobby")
}
