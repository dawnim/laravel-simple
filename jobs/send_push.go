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

	"app/actions"
	"app/models"
	"app/services"
)

type SendPush struct {
	UserID         int64
	NotificationID int64
	MessageID      int64
}

func (j SendPush) Handle(ctx context.Context) error {
	gateway := services.From(ctx)
	if !gateway.PushEnabled() {
		return nil
	}
	if !strings.HasPrefix(gateway.GoRushURL, "https://") {
		return errors.New("GORUSH_URL 必须使用 HTTPS")
	}
	uid, path, err := j.destination(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	devices, err := models.ActiveTokens(ctx).WhereEq("user_tokens.user_id", uid).WhereNotNull("user_tokens.push_token").
		Select("platform", "push_token").Get[struct{ Platform, PushToken string }](ctx)
	if err != nil || len(devices) == 0 {
		return err
	}
	tokens := map[string][]string{}
	for _, device := range devices {
		tokens[device.Platform] = append(tokens[device.Platform], device.PushToken)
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
	return err
}

// 队列可能滞后，投递时按收件箱的可见性和已读状态重新查询。
func (j SendPush) destination(ctx context.Context) (int64, string, error) {
	if j.MessageID != 0 {
		dm, err := actions.PendingMessages().WhereEq("msg.id", j.MessageID).WhereNull("reader.blocked_at").
			Select("reader.user_id", "c.code").First[struct {
			UserID int64
			Code   string
		}](ctx)
		return dm.UserID, fmt.Sprintf("/messages/%s#m-%d", dm.Code, j.MessageID), err
	}
	n, err := actions.Inbox(j.UserID, actions.LobbyEnabled(ctx)).WhereNull("read_at").Find(ctx, j.NotificationID)
	if err != nil {
		return 0, "", err
	}
	switch n.SourceType {
	case "message":
		return j.UserID, fmt.Sprintf("/messages/lobby#m-%d", n.SourceID), nil
	case "reply":
		topic, err := db.Table("bbs_replies").WhereEq("id", n.SourceID).Value[int64](ctx, "topic_id")
		return j.UserID, fmt.Sprintf("/t/%d#r-%d", topic, n.SourceID), err
	default:
		return j.UserID, fmt.Sprintf("/t/%d", n.SourceID), nil
	}
}
