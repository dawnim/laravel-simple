package actions

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

type NewMessage struct {
	UserID        string  `json:"user_id"`
	RequestID     string  `json:"request_id"`
	Content       string  `json:"content"`
	AttachmentIDs []int64 `json:"attachment_ids"`
	ReplyToID     *int64  `json:"reply_to_id"`
	IsQuote       bool    `json:"is_quote"`
}

func SendMessage(ctx context.Context, code string, in NewMessage) (models.Message, error) {
	uid := models.CurrentUser(ctx).ID
	var message models.Message
	if err := CanPost(ctx); err != nil {
		return message, err
	}
	limit := 2000
	if code == "lobby" {
		if !LobbyEnabled(ctx) {
			return message, web.Errorf(404, "聊天广场已关闭")
		}
		limit = 1000
	}
	in.Content = strings.TrimSpace(in.Content)
	if in.RequestID == "" || len(in.RequestID) > 64 || in.IsQuote && in.ReplyToID == nil {
		return message, web.Errorf(422, "消息标识或引用无效")
	}
	if (in.Content == "" && len(in.AttachmentIDs) == 0) || utf8.RuneCountInString(in.Content) > limit || len(in.AttachmentIDs) > 9 {
		return message, web.Errorf(422, "请填写消息或添加附件，最多 %d 字和 9 个附件", limit)
	}
	var mentions []string
	previous := model.Query[models.Message]().WhereEq("sender_id", uid).WhereEq("request_id", in.RequestID)
	if code == "lobby" {
		// Slow rate stores and Markdown parsing must not hold the shared lobby lock.
		if _, err := rate.Attempt(ctx, fmt.Sprintf("bbs:lobby:%d", uid), rate.PerSecond(1)); err != nil {
			if retried, lookup := previous.WhereEq("conversation_id", models.ConversationID(code)).First(ctx); lookup == nil {
				retried.ConversationCode = code
				return retried, nil
			}
			return message, err
		}
		mentions = Mentions(in.Content)
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx).Unix()
		var added, recipient int64
		var conversation *db.Query
		if code == "" {
			var err error
			recipient, err = db.Table("users").WhereEq("unique_id", in.UserID).WhereEq("status", 1).Value[int64](ctx, "id")
			if err != nil {
				return err
			}
			if recipient == uid {
				return web.Errorf(422, "请选择其他用户")
			}
			key := fmt.Sprintf("dm:%d:%d", min(uid, recipient), max(uid, recipient))
			added, err = db.Table("bbs_conversations").InsertOrIgnore(ctx, db.Values{"code": key, "last_message_id": 0, "created_at": now, "updated_at": now})
			if err != nil {
				return err
			}
			conversation = db.Table("bbs_conversations").WhereEq("code", key)
		} else {
			conversation = models.ConversationID(code)
		}
		// Lock only this conversation so committed IDs stay in cursor order across workers.
		conversationID, err := conversation.LockForUpdate().Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		if added > 0 {
			if err := db.Table("bbs_conversation_users").Insert(ctx,
				db.Values{"conversation_id": conversationID, "user_id": uid, "last_read_id": 0},
				db.Values{"conversation_id": conversationID, "user_id": recipient, "last_read_id": 0},
			); err != nil {
				return err
			}
		}
		var peer int64
		if code != "lobby" {
			peer, err = privatePeer(ctx, conversationID, uid)
			if err != nil {
				return err
			}
		}

		if added == 0 {
			message, err = previous.WhereEq("conversation_id", conversationID).First(ctx)
			if err == nil {
				return nil
			}
			if !db.IsNotFound(err) {
				return err
			}
		}
		var target int64
		if in.ReplyToID != nil {
			original, err := model.Query[models.Message]().WhereEq("conversation_id", conversationID).WhereNull("hidden_at").WhereNull("recalled_at").Find(ctx, *in.ReplyToID)
			if err != nil {
				return err
			}
			target = original.SenderID
		}
		files, err := SyncFiles(ctx, uid, "message", nil, in.AttachmentIDs)
		if err != nil {
			return err
		}
		message = models.Message{
			ConversationID: conversationID, ConversationCode: code, SenderID: uid, RequestID: in.RequestID, Content: in.Content, AttachmentIDs: AttachmentIDs(files),
			ReplyToID: in.ReplyToID, IsQuote: in.IsQuote, CreatedAt: now,
		}
		if err := model.Create(ctx, &message); err != nil {
			return err
		}
		if err := services.BindAttachments(ctx, message.TableName(), message.ID, message.AttachmentIDs.V); err != nil {
			return err
		}
		if _, err := db.Table("bbs_conversations").WhereEq("id", conversationID).Update(ctx, db.Values{"last_message_id": message.ID, "updated_at": now}); err != nil {
			return err
		}
		if code == "lobby" {
			if target != 0 || len(mentions) > 0 {
				if err := Notify(ctx, uid, "message", message.ID, target, in.IsQuote, mentions); err != nil {
					return err
				}
			}
			return Changed(ctx, "bbs.lobby.changed", message.ID)
		}
		return Changed(ctx, "bbs.message.changed", message.ID, uid, peer)
	})
	if code == "" {
		code = models.DirectCode(message.ConversationID)
	}
	message.ConversationCode = code
	return message, err
}

func privatePeer(ctx context.Context, conversationID, uid int64) (int64, error) {
	members, err := model.Query[models.ConversationUser]().WhereEq("conversation_id", conversationID).LockForUpdate().Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(members) != 2 || members[0].UserID != uid && members[1].UserID != uid {
		return 0, web.Errorf(404, "会话不存在")
	}
	if members[0].BlockedAt != nil || members[1].BlockedAt != nil {
		return 0, web.Errorf(403, "当前无法发送私信")
	}
	peer := members[0].UserID
	if peer == uid {
		peer = members[1].UserID
	}
	return model.Query[models.User]().WhereEq("status", 1).WhereEq("id", peer).Value[int64](ctx, "id")
}

func RecallMessage(ctx context.Context, id int64) error {
	uid := models.CurrentUser(ctx).ID
	return db.Transaction(ctx, func(ctx context.Context) error {
		message, err := model.Query[models.Message]().WhereEq("sender_id", uid).WhereNull("hidden_at").LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		conversation, err := VisibleConversations(ctx, uid).Find(ctx, message.ConversationID)
		if err != nil {
			return err
		}
		if message.RecalledAt != nil {
			return nil
		}
		now := date.Now(ctx).Unix()
		if now-message.CreatedAt > 120 {
			return web.Errorf(409, "仅可撤回两分钟内发送的消息")
		}
		if err := clearMessage(ctx, &message); err != nil {
			return err
		}
		if conversation.Code == "lobby" {
			if err := Notify(ctx, uid, "message", id, 0, false, nil); err != nil {
				return err
			}
			return Changed(ctx, "bbs.lobby.changed", id)
		}
		ids, err := db.Table("bbs_conversation_users").WhereEq("conversation_id", message.ConversationID).Pluck[int64](ctx, "user_id")
		if err != nil {
			return err
		}
		return Changed(ctx, "bbs.message.changed", id, ids...)
	})
}

// 保留消息 ID 用于分页和引用，移除正文及附件引用。
func clearMessage(ctx context.Context, message *models.Message) error {
	if _, err := db.Table("bbs_message_reactions").WhereEq("message_id", message.ID).Delete(ctx); err != nil {
		return err
	}
	if len(message.AttachmentIDs.V) > 0 {
		if _, err := db.Table("bbs_message_plays").WhereIn("attachment_id", message.AttachmentIDs.V).Delete(ctx); err != nil {
			return err
		}
	}
	if _, err := SyncFiles(ctx, message.SenderID, "message", message.AttachmentIDs.V, nil); err != nil {
		return err
	}
	return model.Update(ctx, message, db.Values{"content": "", "attachment_ids": db.NewJSON([]int64{}), "recalled_at": date.Now(ctx).Unix()})
}

type MessageInput struct {
	Content *string `json:"content"`
	Reason  string  `json:"reason"`
}

func ModerateMessage(r *web.Request, admin bool) error {
	id, err := r.PathInt("id")
	if err != nil {
		return err
	}
	input, err := r.Bind[MessageInput]()
	if err != nil {
		return err
	}
	q := model.Query[models.Message]().WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at")
	if !admin {
		q = q.WhereNull("hidden_at")
	}
	return db.Transaction(r, func(ctx context.Context) error {
		message, err := q.LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		before := db.Values{"content": message.Content}
		action := "update"
		if r.Method == http.MethodDelete {
			action = "destroy"
			if err := clearMessage(ctx, &message); err != nil {
				return err
			}
			if err := Notify(ctx, message.SenderID, "message", id, 0, false, nil); err != nil {
				return err
			}
		} else {
			if input.Content == nil {
				return web.Errorf(422, "请输入消息内容")
			}
			content := strings.TrimSpace(*input.Content)
			if content == "" && len(message.AttachmentIDs.V) == 0 || utf8.RuneCountInString(content) > 1000 {
				return web.Errorf(422, "请填写消息或添加附件，最多 1000 字和 9 个附件")
			}
			// 代为编辑只改正文，不能以原作者的名义向他人发送通知。
			if err := model.Update(ctx, &message, db.Values{"content": content}); err != nil {
				return err
			}
		}
		if err := Changed(ctx, "bbs.lobby.changed", id); err != nil {
			return err
		}
		if admin {
			return services.Audit(ctx, r, "bbs.messages", action, id, before, db.Values{"content": message.Content, "reason": input.Reason})
		}
		slog.InfoContext(ctx, "社区管理聊天广场", "moderator", models.CurrentUser(r).ID, "action", action, "message", id)
		return nil
	})
}

func VisibleConversations(ctx context.Context, uid int64) *model.Builder[models.Conversation] {
	return model.Query[models.Conversation]().WhereGroup(func(q *model.Builder[models.Conversation]) *model.Builder[models.Conversation] {
		q = q.WhereIn("id", db.Table("bbs_conversation_users").WhereEq("user_id", uid).Select("conversation_id"))
		if LobbyEnabled(ctx) {
			return q.OrWhereEq("code", "lobby")
		}
		return q
	})
}

func UnreadMessages(uid int64) *db.Query {
	return PendingMessages().WhereEq("reader.user_id", uid)
}

func PendingMessages() *db.Query {
	return db.Table("bbs_conversation_users as reader").
		Join("bbs_conversations as c", "reader.conversation_id", "=", "c.id").
		Join("bbs_messages as msg", "reader.conversation_id", "=", "msg.conversation_id").
		WhereColumn("c.last_message_id", ">", "reader.last_read_id").
		WhereColumn("msg.sender_id", "!=", "reader.user_id").WhereColumn("msg.id", ">", "reader.last_read_id").
		WhereNull("msg.recalled_at").WhereNull("msg.hidden_at")
}
