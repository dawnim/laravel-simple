package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/tests"
)

func mobileLogin(c *laraveltest.Client, name, platform string) *laraveltest.Client {
	session := c.PostJSON("/api/login", map[string]string{
		"email": name + "@example.com", "password": "pass1234", "platform": platform,
	}).AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	return c.WithToken(session.Token)
}

func TestMobileSessions(t *testing.T) {
	c := tests.New(t).FreezeSecond()
	push := httpclienttest.New(c)
	web, aliceID := forumUser(c, "alice")
	web.GetJSON(webPushAPI).AssertOK().AssertJSONPath("public_key", "")
	web.PutJSON(webPushAPI, nil).AssertStatus(503)
	body := map[string]string{"name": "Bob", "username": "bobby", "email": "bobby@example.com", "password": "pass1234", "platform": "bad"}
	c.PostJSON("/api/register", body).AssertStatus(422)
	body["platform"] = "ios"
	bob := c.WithToken(c.PostJSON("/api/register", body).AssertOK().AssertJSONPath("expires_at", c.Now().Add(90*24*time.Hour).Unix()).JSON[struct {
		Token string `json:"token"`
	}]().Token)
	body["platform"] = "bad"
	c.PostJSON("/api/login", body).AssertStatus(422)
	device := map[string]string{"platform": "ios", "token": "ios1"}
	c.PostJSON("/api/devices", device).AssertStatus(401)
	web.PostJSON("/api/devices", device).AssertStatus(403)
	bob.PostJSON("/api/devices", device).AssertStatus(204)
	bob.PostJSON("/api/devices", device).AssertStatus(204)
	ios := mobileLogin(c, "alice", "ios")
	android := mobileLogin(c, "alice", "android")
	pwa := mobileLogin(c, "alice", "pwa")
	android.PostJSON("/api/devices", device).AssertStatus(403)
	pwa.PostJSON("/api/devices", device).AssertStatus(403)
	ios.PostJSON("/api/devices", device).AssertStatus(204)
	c.AssertDatabaseHas("user_tokens", db.Values{"user_id": aliceID, "push_token": "ios1"})
	ios.PostJSON("/api/devices", map[string]string{"platform": "ios", "token": "ios2"}).AssertStatus(204)
	c.AssertDatabaseMissing("user_tokens", db.Values{"push_token": "ios1"})
	bob.PostJSON(conversations, map[string]any{"user_id": publicUID(c, aliceID), "request_id": "hello", "content": "hello"}).AssertOK()
	push.AssertNothingSent()
	ios.PostJSON("/api/logout", nil).AssertStatus(204)
	c.AssertDatabaseMissing("user_tokens", db.Values{"push_token": "ios2"})
	ios.GetJSON("/api/profile").AssertStatus(401)
	c.Travel(24 * time.Hour)
	web.GetJSON("/api/profile").AssertOK()
	pwa.GetJSON("/api/profile").AssertOK()
	c.AssertDatabaseHas("user_tokens", db.Values{"platform": "pwa", "expires_at": c.Now().Add(90 * 24 * time.Hour).Unix()})
	c.Travel(83 * 24 * time.Hour)
	android.GetJSON("/api/profile").AssertOK()
	c.AssertDatabaseHas("user_tokens", db.Values{"platform": "android", "expires_at": c.Now().Add(90 * 24 * time.Hour).Unix()})
	c.Travel(7 * 24 * time.Hour)
	bob.GetJSON("/api/profile").AssertStatus(401)
	pwa.GetJSON("/api/profile").AssertStatus(401)
	web.GetJSON("/api/profile").AssertStatus(401)
	android.GetJSON("/api/profile").AssertOK()
}

func TestMobilePush(t *testing.T) {
	const url = "https://push.example.com/api/push"
	c := tests.New(t, laraveltest.Env(map[string]string{"GORUSH_URL": url, "GORUSH_TOKEN": "test-secret"}))
	push := httpclienttest.New(c).Respond(url, httpclienttest.Status(200))
	alice, _ := forumUser(c, "alice")
	bob, bobID := forumUser(c, "bobby")
	for _, platform := range []string{"android", "ios"} {
		mobileLogin(c, "bobby", platform).PostJSON("/api/devices", map[string]string{"platform": platform, "token": platform}).AssertStatus(204)
	}
	mobileLogin(c, "alice", "ios").PostJSON("/api/devices", map[string]string{"platform": "ios", "token": "sender"}).AssertStatus(204)
	check := func(path string) {
		t.Helper()
		push.AssertSent(func(req *httpclienttest.Request) bool {
			if req.URL != url || !req.HasHeader("Authorization", "Bearer test-secret") || strings.Contains(string(req.Body), "private") {
				return false
			}
			out, err := req.JSON[struct {
				Notifications []struct {
					Platform int               `json:"platform"`
					Tokens   []string          `json:"tokens"`
					Data     map[string]string `json:"data"`
				} `json:"notifications"`
			}]()
			if err != nil || len(out.Notifications) != 2 {
				return false
			}
			for i, name := range []string{"ios", "android"} {
				row := out.Notifications[i]
				if row.Platform != i+1 || len(row.Tokens) != 1 || row.Tokens[0] != name || len(row.Data) != 1 || row.Data["path"] != path {
					return false
				}
			}
			return true
		})
	}
	body := map[string]any{"user_id": publicUID(c, bobID), "request_id": "first", "content": "private"}
	msg := alice.PostJSON(conversations, body).AssertOK().JSON[actions.ChatMessage]()
	alice.PostJSON(conversations, body).AssertOK()
	check(fmt.Sprintf("/messages/%s#m-%d", msg.ConversationCode, msg.ID))
	push.AssertSentCount(1)
	bob.PutJSON(conversations+"/"+msg.ConversationCode+"/read", map[string]int64{"last_read_id": msg.ID}).AssertOK()
	if err := (jobs.SendPush{MessageID: msg.ID}).Handle(c.Context()); err != nil {
		t.Fatal(err)
	}
	push.AssertSentCount(1)
	noticeID := func(kind string, sourceID int64) int64 {
		t.Helper()
		id, err := db.Table("bbs_notifications").WhereEq("user_id", bobID).WhereEq("source_type", kind).WhereEq("source_id", sourceID).Value[int64](c.Context(), "id")
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	lobby := alice.PostJSON(conversations+"/lobby/messages", map[string]string{"request_id": "lobby", "content": "@bobby @alice private"}).AssertOK().JSON[actions.ChatMessage]()
	check(fmt.Sprintf("/messages/lobby?notice=%d#m-%d", noticeID("message", lobby.ID), lobby.ID))
	topic := alice.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "first", "text": "private @bobby @alice"}).AssertOK().JSON[models.Topic]()
	check(fmt.Sprintf("/t/%d?notice=%d", topic.ID, noticeID("topic", topic.ID)))
	reply := alice.PostJSON(fmt.Sprintf("%s/%d/replies", feed, topic.ID), map[string]string{"content": "private @bobby @bobby", "request_id": "first"}).AssertOK().JSON[*models.Reply]()
	check(fmt.Sprintf("/t/%d?notice=%d#r-%d", topic.ID, noticeID("reply", reply.ID), reply.ID))
	push.AssertSentCount(4)
	bob.PatchJSON("/api/bbs/me", db.Values{"lobby_mute": 0, "lobby_mention_mute": 1}).AssertOK()
	c.Travel(2 * time.Second)
	plain := alice.PostJSON(conversations+"/lobby/messages", map[string]string{"request_id": "plain", "content": "hello"}).AssertOK().JSON[actions.ChatMessage]()
	check(fmt.Sprintf("/messages/lobby#m-%d", plain.ID))
	c.Travel(2 * time.Second)
	alice.PostJSON(conversations+"/lobby/messages", map[string]string{"request_id": "quiet", "content": "hello @bobby"}).AssertOK()
	push.AssertSentCount(5)
}
