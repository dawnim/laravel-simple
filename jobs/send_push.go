package jobs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
	"app/services"
)

type SendPush struct {
	UserID         int64
	NotificationID int64
	MessageID      int64
	Lobby          bool
}

func (j SendPush) Handle(ctx context.Context) error {
	gateway := services.From(ctx)
	if !gateway.PushEnabled() {
		return nil
	}
	targets, path, err := j.destination(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || targets == nil {
		return err
	}

	type device struct {
		ID                  int64
		Platform, PushToken string
	}
	targets = targets.Select("user_tokens.id", "platform", "push_token")
	for devices, err := range targets.ChunkByID[device](ctx, 200, "user_tokens.id") {
		if err != nil {
			return err
		}
		tokens := map[string][]string{}
		var web []SendWebPush
		for _, d := range devices {
			if d.Platform == "ios" || d.Platform == "android" {
				tokens[d.Platform] = append(tokens[d.Platform], d.PushToken)
			} else if gateway.WebPush != nil {
				web = append(web, SendWebPush{Source: j, SessionID: d.ID})
			}
		}
		if len(web) > 0 {
			if _, err := queue.Bulk(ctx, web); err != nil {
				return err
			}
		}
		if len(tokens) == 0 || gateway.GoRushURL == "" || gateway.GoRushToken == "" {
			continue
		}
		if !strings.HasPrefix(gateway.GoRushURL, "https://") {
			return errors.New("GORUSH_URL 必须使用 HTTPS")
		}
		var notifications []map[string]any
		for i, platform := range []string{"ios", "android"} {
			if len(tokens[platform]) > 0 {
				notifications = append(notifications, map[string]any{
					"platform": i + 1, "tokens": tokens[platform], "message": "你有一条新消息",
					"data": map[string]string{"path": path},
				})
			}
		}
		_, err = httpclient.Token(gateway.GoRushToken).Timeout(5*time.Second).
			CheckRedirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).
			JSON(map[string]any{"notifications": notifications}).EnsureSuccessful().Post(ctx, gateway.GoRushURL)
		if err != nil {
			return err
		}
	}
	return nil
}

// 队列可能滞后，投递时按收件箱的可见性、已读状态和账号偏好重新筛选设备。
func (j SendPush) destination(ctx context.Context) (*db.Query, string, error) {
	ctx = db.Writer(ctx)
	devices := models.ActiveTokens(ctx).WhereNotNull("user_tokens.push_token")
	if j.Lobby {
		if !actions.LobbyEnabled(ctx) {
			return nil, "", nil
		}
		sender, err := db.Table("bbs_messages").WhereEq("id", j.MessageID).WhereEq("conversation_id", models.ConversationID("lobby")).
			WhereNull("hidden_at").WhereNull("recalled_at").Value[int64](ctx, "sender_id")
		// 提及、回复和引用由互动通知处理，静音或已读也不能降级成普通推送。
		directed := db.Table("bbs_notifications").WhereEq("source_type", "message").WhereEq("source_id", j.MessageID).Select("user_id")
		return devices.WhereEq("users.lobby_mute", 0).WhereNe("users.id", sender).WhereNotIn("users.id", directed),
			fmt.Sprintf("/messages/lobby#m-%d", j.MessageID), err
	}
	if j.MessageID != 0 {
		dm, err := actions.PendingMessages().WhereEq("msg.id", j.MessageID).WhereNull("reader.blocked_at").
			Select("reader.user_id", "reader.conversation_id").First[struct {
			UserID, ConversationID int64
		}](ctx)
		return devices.WhereEq("users.id", dm.UserID), fmt.Sprintf("/messages/%s#m-%d", models.DirectCode(dm.ConversationID), j.MessageID), err
	}
	n, err := actions.Inbox(j.UserID, actions.LobbyEnabled(ctx)).WhereNull("read_at").Find(ctx, j.NotificationID)
	if err != nil {
		return nil, "", err
	}
	devices = devices.WhereEq("users.id", j.UserID)
	switch n.SourceType {
	case "message":
		return devices.WhereEq("users.lobby_mention_mute", 0), fmt.Sprintf("/messages/lobby?notice=%d#m-%d", n.ID, n.SourceID), nil
	case "reply":
		topic, err := db.Table("bbs_replies").WhereEq("id", n.SourceID).Value[int64](ctx, "topic_id")
		return devices, fmt.Sprintf("/t/%d?notice=%d#r-%d", topic, n.ID, n.SourceID), err
	default:
		return devices, fmt.Sprintf("/t/%d?notice=%d", n.SourceID, n.ID), nil
	}
}
