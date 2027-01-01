package feature_test

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/jobs"
	"app/services"
	"app/tests"
)

const webPushAPI = "/api/web-push"

type pushEndpoint struct {
	t      *testing.T
	status int
	sent   []string
}

func (p *pushEndpoint) Do(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodPost || r.Header.Get("Content-Encoding") != "aes128gcm" ||
		!strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") || r.Header.Get("TTL") == "" {
		p.t.Fatal("missing encrypted Web Push request or VAPID authorization")
	}
	p.sent = append(p.sent, r.URL.Path)
	return &http.Response{StatusCode: p.status, Body: http.NoBody}, nil
}

func webPushSite(t *testing.T) (*laraveltest.Client, *pushEndpoint, webpush.Subscription) {
	t.Helper()
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	c := tests.New(t, laraveltest.Env(map[string]string{
		"WEB_PUSH_PUBLIC_KEY": public, "WEB_PUSH_PRIVATE_KEY": private, "WEB_PUSH_SUBJECT": "mailto:dev@example.org",
	})).FreezeSecond()
	p := &pushEndpoint{t: t, status: http.StatusCreated}
	options := services.From(c.Context()).WebPush
	if options == nil || options.Subscriber != "dev@example.org" {
		t.Fatal("invalid VAPID config")
	}
	options.HTTPClient = p
	_, deviceKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	return c, p, webpush.Subscription{
		Endpoint: "https://fcm.googleapis.com/fcm/send/one",
		Keys:     webpush.Keys{P256dh: deviceKey, Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16))},
	}
}

func TestWebPushBinding(t *testing.T) {
	c, push, sub := webPushSite(t)
	alice, _ := forumUser(c, "alice")
	_, bobID := forumUser(c, "bobby")
	bob := mobileLogin(c, "bobby", "pwa")
	c.PutJSON(webPushAPI, sub).AssertStatus(401)
	bob.GetJSON(webPushAPI).AssertOK().AssertJSONPath("public_key", services.From(c.Context()).WebPush.VAPIDPublicKey).AssertJSONPath("endpoint", "")
	mobileLogin(c, "bobby", "ios").PutJSON(webPushAPI, sub).AssertStatus(403)
	for _, url := range []string{"http://fcm.googleapis.com/push", "https://fcm.googleapis.com:8080/push", "https://user@web.push.apple.com/id", "https://127.0.0.1/internal", "https://fcm.googleapis.com.example.org/send"} {
		invalid := sub
		invalid.Endpoint = url
		bob.PutJSON(webPushAPI, invalid).AssertStatus(422)
	}
	invalid := sub
	invalid.Keys.P256dh = "bad"
	bob.PutJSON(webPushAPI, invalid).AssertStatus(422)
	alice.PutJSON(webPushAPI, sub).AssertStatus(204)
	bob.PutJSON(webPushAPI, sub).AssertStatus(204)
	bob.PutJSON(webPushAPI, sub).AssertStatus(204)
	alice.GetJSON(webPushAPI).AssertOK().AssertJSONPath("endpoint", "")
	bob.GetJSON(webPushAPI).AssertOK().AssertJSONPath("endpoint", sub.Endpoint).AssertDontSee(sub.Keys.Auth)
	dm := map[string]any{"user_id": publicUID(c, bobID), "content": "private", "request_id": "first"}
	msg := alice.PostJSON(conversations, dm).AssertOK().JSON[actions.ChatMessage]()
	alice.PostJSON(conversations, dm).AssertOK()
	bob.PutJSON(conversations+"/"+msg.ConversationCode+"/read", map[string]int64{"last_read_id": msg.ID}).AssertOK()
	if err := (jobs.SendPush{MessageID: msg.ID}).Handle(c.Context()); err != nil {
		t.Fatal(err)
	}
	if len(push.sent) != 1 {
		t.Fatalf("duplicate delivery: %v", push.sent)
	}
	bob.DeleteJSON(webPushAPI).AssertStatus(204)
	bob.GetJSON(webPushAPI).AssertJSONPath("endpoint", "")
	for _, status := range []int{http.StatusGone, http.StatusNotFound} {
		bob.PutJSON(webPushAPI, sub).AssertStatus(204)
		push.status = status
		dm["request_id"] = fmt.Sprint(status)
		alice.PostJSON(conversations, dm).AssertOK()
		bob.GetJSON(webPushAPI).AssertJSONPath("endpoint", "")
	}
	bob.PutJSON(webPushAPI, sub).AssertStatus(204)
	bob.PostJSON("/api/logout", nil).AssertStatus(204)
	dm["request_id"] = "logged-out"
	alice.PostJSON(conversations, dm).AssertOK()
	if len(push.sent) != 3 {
		t.Fatalf("inactive device: %v", push.sent)
	}
}

func TestWebPushLobby(t *testing.T) {
	c, push, sub := webPushSite(t)
	alice, _ := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	bob.PutJSON(webPushAPI, sub).AssertStatus(204)
	sub.Endpoint = "https://web.push.apple.com/two"
	alice.PutJSON(webPushAPI, sub).AssertStatus(204)
	send := func(text string, expected ...string) {
		t.Helper()
		c.Travel(2 * time.Second)
		push.sent = nil
		alice.PostJSON(conversations+"/lobby/messages", map[string]string{"content": text, "request_id": text}).AssertOK()
		if !slices.Equal(push.sent, expected) {
			t.Fatalf("%s: got %v, want %v", text, push.sent, expected)
		}
	}
	alice.PatchJSON("/api/bbs/me", db.Values{"lobby_mute": 0}).AssertOK()
	send("no default broadcast")
	send("hello @bobby", "/fcm/send/one")
	bob.PatchJSON("/api/bbs/me", db.Values{"lobby_mute": 0}).AssertOK()
	send("ordinary", "/fcm/send/one")
	send("only one @bobby @bobby", "/fcm/send/one")
	bob.PatchJSON("/api/bbs/me", db.Values{"lobby_mention_mute": 1}).AssertOK()
	send("muted mention @bobby")
	send("ordinary remains", "/fcm/send/one")
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 3)
}
