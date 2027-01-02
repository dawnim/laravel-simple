package feature_test

import (
	"fmt"
	"testing"
	"time"

	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/tests"
)

const community = "/admin/bbs"

func communityAdmin(t *testing.T) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()
	c := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_PASSWORD": "testing-admin", "FILESYSTEM_DISK": "local"}), laraveltest.FakeDisk("local")).Seed("admin:defaults")
	return c, loginTestAdmin(c)
}

func loginTestAdmin(c *laraveltest.Client) *laraveltest.Client {
	login := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	return c.WithToken(login.Data["token"])
}

func TestCommunityRequiresGlobalScopeForEachAction(t *testing.T) {
	c := tests.New(t)
	ctx := c.Context()
	roles := []admin.AdminRole{
		{Code: "reader", Name: "reader", Status: 1, Scope: "all", Permissions: db.NewJSON([]string{"bbs.boards.index"})},
		{Code: "self", Name: "self", Status: 1, Scope: "self", Permissions: db.NewJSON([]string{"bbs.users.index"})},
	}
	for i := range roles {
		if err := model.Create(ctx, &roles[i]); err != nil {
			t.Fatal(err)
		}
	}
	editor := admin.AdminUser{Username: "reader", Status: 1, RoleIDs: db.NewJSON([]int64{roles[0].ID, roles[1].ID})}
	if err := model.Create(ctx, &editor); err != nil {
		t.Fatal(err)
	}
	token, err := services.StartSession(ctx, editor.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	reader := c.WithToken(token)
	reader.GetJSON(community + "/boards").AssertOK()
	reader.PostJSON(community+"/boards", map[string]string{"name": "Test"}).AssertStatus(403)
	reader.GetJSON(community + "/users").AssertStatus(403)
	reader.PatchJSON(community+"/topics/1", map[string]string{"text": "无权"}).AssertStatus(403)
	reader.PatchJSON(community+"/replies/1", map[string]string{"content": "无权"}).AssertStatus(403)
	reader.PatchJSON(community+"/messages/1", map[string]string{"content": "无权"}).AssertStatus(403)
	reader.DeleteJSON(community + "/messages/1").AssertStatus(403)
	reader.PatchJSON(community+"/users/1/password", map[string]string{"password": "new-password"}).AssertStatus(403)
}

func TestCommunityPasswordReset(t *testing.T) {
	c, admin := communityAdmin(t)
	web, id := forumUser(c, "alice")
	app := mobileLogin(c, "alice", "android")
	peer, _ := forumUser(c, "bobby")
	app.PostJSON("/api/devices", map[string]string{"platform": "android", "token": "test-device"}).AssertStatus(204)
	path := fmt.Sprintf("%s/users/%d/password", community, id)
	data := map[string]string{"password": "new-password"}
	web.PatchJSON(path, data).AssertStatus(401)
	admin.PatchJSON(path, map[string]string{"password": "short"}).AssertStatus(422)
	web.GetJSON("/api/profile").AssertOK()
	admin.PatchJSON(path, data).AssertOK().AssertDontSee(data["password"])
	c.AssertDatabaseMissing("user_tokens", db.Values{"user_id": id})
	c.AssertDatabaseHas("admin_operation_logs", db.Values{"resource": "bbs.users", "resource_id": id, "action": "password"})
	web.GetJSON("/api/profile").AssertStatus(401)
	app.GetJSON("/api/profile").AssertStatus(401)
	peer.GetJSON("/api/profile").AssertOK()
	c.PostJSON("/api/login", map[string]string{"email": "alice", "password": "pass1234"}).AssertStatus(401)
	data["email"] = "alice"
	c.PostJSON("/api/login", data).AssertOK()
}

func TestCommunityModeration(t *testing.T) {
	c, admin := communityAdmin(t)
	author, uid := forumUser(c, "alice")
	reader, _ := forumUser(c, "bobby")
	const boards = community + "/boards"
	author.GetJSON(boards).AssertStatus(401)
	author.PostJSON(boards, map[string]string{"name": "New board"}).AssertStatus(401)
	board := admin.PostJSON(boards, map[string]string{"name": "New board", "icon": "ri:message-ai-3-fill"}).AssertOK().JSON[struct {
		Data models.Board `json:"data"`
	}]().Data
	entry := fmt.Sprintf("%s/%d", boards, board.ID)
	admin.PatchJSON(entry, map[string]int{"status": 2}).AssertOK()
	c.GetJSON("/api/bbs/boards").AssertOK().AssertDontSee("New board")
	admin.PatchJSON(entry, map[string]int{"status": 1}).AssertOK()
	c.GetJSON("/api/bbs/boards").AssertOK().AssertSee("New board")

	topic := author.PostJSON(feed, map[string]any{"board_id": 1, "text": "测试主题", "request_id": "post"}).AssertOK().JSON[models.Topic]()
	post := fmt.Sprintf("%s/%d", feed, topic.ID)
	path := fmt.Sprintf("%s/topics/%d", community, topic.ID)
	show, hide := map[string]int{"value": 1}, map[string]int{"value": 2}
	author.PatchJSON(path+"/status", hide).AssertStatus(401)
	admin.PatchJSON(path+"/move", map[string]int64{"value": board.ID}).AssertOK()
	c.GetJSON(post+"?preview=1").AssertOK().AssertJSONPath("view_count", 0).AssertJSONPath("board_icon", "ri:message-ai-3-fill")
	admin.DeleteJSON(entry).AssertStatus(409)
	admin.GetJSON(community+"/topics").AssertOK().AssertJSONPath("data.items.0.board_name", board.Name).AssertJSONPath("data.items.0.author.id", uid)
	admin.PatchJSON(path+"/status", hide).AssertOK()
	admin.GetJSON(community+"/topics").AssertOK().AssertJSONPath("data.items.0.visible", false)
	c.GetJSON(post).AssertStatus(404)
	admin.PatchJSON(path+"/status", show).AssertOK()
	c.GetJSON(post).AssertOK().AssertJSONPath("board_id", board.ID)
	newer := author.PostJSON(feed, map[string]any{"board_id": 1, "text": "新动态", "request_id": "new"}).AssertOK().JSON[models.Topic]()
	admin.PatchJSON(path+"/pin", show).AssertOK()
	c.GetJSON(feed+"?sort=latest").AssertOK().AssertJSONPath("items.0.id", topic.ID).AssertJSONPath("items.0.board_icon", board.Icon)
	admin.PatchJSON(path+"/pin", map[string]int{"value": 0}).AssertOK()
	c.GetJSON(feed+"?sort=latest").AssertOK().AssertJSONPath("items.0.id", newer.ID)
	admin.PatchJSON(path+"/lock", show).AssertOK()
	body := map[string]string{"content": "回复内容", "request_id": "reply"}
	reader.PostJSON(post+"/replies", body).AssertStatus(409)
	admin.PatchJSON(path+"/lock", map[string]int{"value": 0}).AssertOK()
	reply := reader.PostJSON(post+"/replies", body).AssertOK().JSON[*models.Reply]()
	target := fmt.Sprintf("%s/replies/%d", community, reply.ID)
	admin.GetJSON(community+"/replies").AssertOK().AssertJSONPath("data.items.0.visible", true)
	admin.PatchJSON(entry, map[string]int{"status": 2}).AssertOK()
	admin.GetJSON(community+"/replies").AssertOK().AssertJSONPath("data.items.0.visible", false)
	c.GetJSON(post).AssertStatus(404)
	admin.PatchJSON(entry, map[string]int{"status": 1}).AssertOK()
	admin.PatchJSON(target+"/status", hide).AssertOK()
	admin.GetJSON(community+"/replies").AssertOK().AssertJSONPath("data.items.0.visible", false)
	c.GetJSON(post).AssertOK().AssertJSONPath("reply_count", 0)
	c.GetJSON(post + "/replies").AssertOK().AssertDontSee(body["content"])
	admin.PatchJSON(target+"/status", show).AssertOK()
	c.GetJSON(post).AssertOK().AssertJSONPath("reply_count", 1)
	admin.PatchJSON(target+"/destroy", show).AssertOK()
	c.GetJSON(post).AssertOK().AssertJSONPath("reply_count", 0)
	admin.PatchJSON(path+"/destroy", show).AssertOK()
	c.GetJSON(post).AssertStatus(404)
	admin.DeleteJSON(entry).AssertOK()
}

func TestCommunityAccountsAndChat(t *testing.T) {
	c, admin := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, peer := forumUser(c, "bobby")
	path := fmt.Sprintf("%s/users/%d", community, uid)
	const lobby = conversations + "/lobby/messages"
	const messages = community + "/messages"
	const toggle = community + "/lobby"
	on, off := map[string]int{"value": 1}, map[string]int{"value": 0}
	alice.GetJSON(messages).AssertStatus(401)
	alice.PatchJSON(toggle, off).AssertStatus(401)
	until := date.Now(c.Context()).Add(time.Hour).Unix()
	broadcasts := broadcasttest.New(c)
	channel := broadcast.Presence("user." + publicUID(c, uid))
	admin.PatchJSON(path+"/mute", map[string]int64{"value": until}).AssertOK()
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.user.changed" && e.ID == 0 && len(b.Channels) == 1 && b.Channels[0] == channel
	})
	alice.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("muted_until", until)
	body := map[string]string{"content": "hello lobby", "request_id": "public"}
	alice.PostJSON(lobby, body).AssertStatus(403)
	alice.PostJSON(feed, map[string]any{"board_id": 1, "text": "主题", "request_id": "topic"}).AssertStatus(403)
	admin.PatchJSON(path+"/mute", off).AssertOK()
	alice.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("muted_until", nil)
	public := alice.PostJSON(lobby, body).AssertOK().JSON[models.Message]()
	private := alice.PostJSON(conversations, map[string]any{"user_id": publicUID(c, peer), "request_id": "dm", "content": "private words"}).AssertOK().JSON[models.Message]()
	admin.GetJSON(messages).AssertOK().AssertJSONPath("data.total", 1).AssertSee(body["content"]).AssertDontSee("private words")
	admin.PatchJSON(fmt.Sprintf("%s/%d/hide", messages, private.ID), on).AssertStatus(404)
	hide := fmt.Sprintf("%s/%d/hide", messages, public.ID)
	admin.PatchJSON(hide, on).AssertOK()
	bob.GetJSON(lobby).AssertOK().AssertDontSee(body["content"])
	admin.PatchJSON(hide, off).AssertOK()
	bob.GetJSON(lobby).AssertOK().AssertSee(body["content"])
	admin.PatchJSON(toggle, off).AssertOK()
	alice.GetJSON(lobby).AssertStatus(404)
	alice.GetJSON("/api/bbs/lobby/online").AssertStatus(404)
	bob.GetJSON(conversations + "/" + private.ConversationCode + "/messages").AssertOK().AssertSee("private words")
	admin.PatchJSON(toggle, on).AssertOK()
	alice.GetJSON(lobby).AssertOK().AssertSee(body["content"])

	admin.PatchJSON(path+"/status", map[string]int{"value": 2}).AssertOK()
	alice.GetJSON("/api/profile").AssertStatus(401)
	login := map[string]string{"email": "alice@example.com", "password": "pass1234"}
	c.PostJSON("/api/login", login).AssertStatus(401)
	admin.PatchJSON(path+"/status", on).AssertOK()
	alice.GetJSON("/api/profile").AssertStatus(401)
	c.PostJSON("/api/login", login).AssertOK()
}
