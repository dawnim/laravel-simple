package conversations

import (
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Conversation struct {
	ID             int64                `json:"-"`
	Code           string               `json:"id"`
	PeerID         int64                `json:"-"`
	LastMessageID  int64                `json:"-"`
	LastReadID     int64                `json:"last_read_id"`
	PeerLastReadID int64                `json:"peer_last_read_id"`
	UnreadCount    int64                `json:"unread_count"`
	FirstUnreadID  int64                `json:"first_unread_id"`
	Blocked        bool                 `json:"blocked"`
	Peer           *models.Profile      `db:"-" json:"peer,omitempty"`
	LastMessage    *actions.ChatMessage `db:"-" json:"last_message,omitempty"`
}

func Index(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	unread := actions.UnreadMessages(uid).GroupBy("msg.conversation_id").Select("msg.conversation_id").
		SelectRaw("count(*) as unread_count, min(msg.id) as first_unread_id")
	list, err := db.Table("bbs_conversations as c").
		Join("bbs_conversation_users as me", "me.conversation_id", "=", "c.id").
		Join("bbs_conversation_users as peer", "peer.conversation_id", "=", "c.id").
		LeftJoinSub(unread, "u", "u.conversation_id", "=", "c.id").
		WhereEq("me.user_id", uid).WhereNe("peer.user_id", uid).
		Select("c.id", "c.last_message_id", "me.last_read_id", "peer.user_id as peer_id", "peer.last_read_id as peer_last_read_id").
		SelectRaw("me.blocked_at is not null as blocked, coalesce(u.unread_count, 0) as unread_count, coalesce(u.first_unread_id, 0) as first_unread_id").
		OrderByDesc("c.last_message_id").Get[Conversation](r)
	if err != nil {
		return web.Fail(err)
	}
	if actions.LobbyEnabled(r) {
		lobby, err := model.Query[models.Conversation]().WhereEq("code", "lobby").First(r)
		if err != nil {
			return web.Fail(err)
		}
		list = append([]Conversation{{ID: lobby.ID, Code: lobby.Code, LastMessageID: lobby.LastMessageID}}, list...)
	}
	var peers, ids []int64
	for i, c := range list {
		if c.PeerID > 0 {
			list[i].Code = models.DirectCode(c.ID)
			peers = append(peers, c.PeerID)
		}
		if c.LastMessageID > 0 {
			ids = append(ids, c.LastMessageID)
		}
	}
	users, err := actions.Users(r, peers)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := model.Query[models.Message]().WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := actions.ChatMessages(r, rows)
	if err != nil {
		return web.Fail(err)
	}
	last := make(map[int64]*actions.ChatMessage, len(messages))
	for i, msg := range messages {
		last[msg.ConversationID] = &messages[i]
	}
	for i, c := range list {
		if user, ok := users[c.PeerID]; ok {
			list[i].Peer = &user
		}
		if msg := last[c.ID]; msg != nil {
			msg.ConversationCode = c.Code
			list[i].LastMessage = msg
		}
	}
	return web.JSON(map[string]any{"items": list})
}

// Online lists signed-in community accounts, not individual sockets or admin sessions.
func Online(r *web.Request) *web.Response {
	if !actions.LobbyEnabled(r) {
		return web.Abort(404)
	}
	f, err := r.Query[struct {
		Page int `json:"page"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	ids, err := services.OnlineUsers(r, "user.")
	if err != nil {
		return web.Fail(err)
	}
	const size = 30
	page := min(max(f.Page, 1), max(1, (len(ids)+size-1)/size))
	start := (page - 1) * size
	users, err := models.LoadProfiles(r, models.Profiles().WhereEq("status", 1).WhereIn("unique_id", ids[start:min(start+size, len(ids))]).OrderBy("unique_id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": users, "page": page, "per_page": size, "total": len(ids)})
}
