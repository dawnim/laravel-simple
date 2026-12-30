package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/services"
)

// 每个订阅单独重试。队列只保存记录 ID，不保存订阅密钥或消息正文。
type SendWebPush struct {
	Source    SendPush
	SessionID int64
}

func (SendWebPush) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j SendWebPush) Handle(ctx context.Context) error {
	options := services.From(ctx).WebPush
	if options == nil {
		return nil
	}
	targets, path, err := j.Source.destination(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil || targets == nil {
		return err
	}
	sub, err := targets.WhereEq("user_tokens.id", j.SessionID).WhereNotNull("web_push").
		Value[db.JSON[webpush.Subscription]](ctx, "web_push")
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	body, tag := "你有一条新消息", fmt.Sprintf("message-%d", j.Source.MessageID)
	if j.Source.NotificationID != 0 {
		body, tag = "你有一条新的互动提醒", fmt.Sprintf("notice-%d", j.Source.NotificationID)
	}
	payload, err := json.Marshal(map[string]string{"title": "青屿社区", "body": body, "tag": tag, "path": path})
	if err != nil {
		return err
	}
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &sub.V, options)
	if err != nil {
		return errors.New("Web Push 投递失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		_, err := db.Table("user_tokens").WhereEq("id", j.SessionID).WhereEq("web_push->endpoint", sub.V.Endpoint).
			Update(ctx, db.Values{"web_push": nil, "push_token": nil})
		return err
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	err = fmt.Errorf("Web Push 返回 HTTP %d", resp.StatusCode)
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return err
	}
	return queue.Fail(err)
}
