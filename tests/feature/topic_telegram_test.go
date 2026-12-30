package feature_test

import (
	"fmt"
	"reflect"
	"testing"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"github.com/dawnim/laravel-go-server/support/telegram"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestForumTopicTelegram(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://forum.example.com/", "CACHE_STORE": "database", "QUEUE_CONNECTION": "database",
	}))
	ctx := c.Context()
	alice, _ := forumUser(c, "alice")
	bot := map[string]any{"enabled": true, "token": "123:test", "chats": "-99"}
	setGroup := func(chat, events string) {
		t.Helper()
		bot["bbs"], bot["bbs_events"] = chat, events
		if err := services.SaveGroup(ctx, "telegram", db.NewJSON(bot)); err != nil {
			t.Fatal(err)
		}
	}
	setGroup("", "topic")
	post := map[string]any{"board_id": 1, "request_id": "disabled", "title": "山海\n& <风>", "content": "仅在站内展示的正文"}
	alice.PostJSON(feed, post).AssertOK()
	for i, chat := range []string{"123", "0", "-1,-2"} {
		setGroup(chat, "topic")
		post["request_id"] = fmt.Sprintf("invalid-%d", i)
		alice.PostJSON(feed, post).AssertOK()
	}
	setGroup("-1000123456789", "")
	post["request_id"] = "unchecked"
	alice.PostJSON(feed, post).AssertOK()
	setGroup("-1000123456789", "topic")
	alice.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "moment", "text": "动态"}).AssertOK()
	alice.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "invalid", "title": "缺少正文"}).AssertStatus(422)
	c.AssertDatabaseCount("admin_telegram_messages", 0)

	post["request_id"] = "published"
	topic := alice.PostJSON(feed, post).AssertOK().JSON[models.Topic]()
	alice.PostJSON(feed, post).AssertOK().AssertJSONPath("id", topic.ID)
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	alice.PatchJSON(path, map[string]string{"title": "编辑", "content": "更新正文"}).AssertOK()
	alice.PostJSON(path+"/replies", map[string]string{"content": "回复", "request_id": "reply"}).AssertOK()
	c.AssertDatabaseCount("admin_telegram_messages", 1).AssertDatabaseHas("jobs", db.Values{"queue": "telegram"})
	row, err := model.Find[admin.AdminTelegramMessage](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := telegram.Message{
		Text:     "青屿社区 · 综合讨论\n山海 & <风>",
		Keyboard: [][]telegram.Button{{{Text: "阅读原文 ↗", URL: fmt.Sprintf("https://forum.example.com/t/%d", topic.ID)}}},
	}
	if row.ChatID != "-1000123456789" || row.Status != "pending" || !reflect.DeepEqual(row.Payload.V, want) {
		t.Fatalf("unexpected Telegram announcement: %+v", row)
	}

	bot["enabled"] = false
	if err := services.SaveGroup(ctx, "telegram", db.NewJSON(bot)); err != nil {
		t.Fatal(err)
	}
	post["request_id"] = "bot-offline"
	alice.PostJSON(feed, post).AssertOK()
	c.AssertDatabaseCount("admin_telegram_messages", 1)
}
