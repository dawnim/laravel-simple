package feature_test

import (
	"fmt"
	"slices"
	"testing"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func TestPointsRecordedOnceWithPublication(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	broadcasts := broadcasttest.New(c)
	const ledger = "/api/bbs/me/score-bills"
	moment := map[string]any{"board_id": 1, "request_id": "m", "text": "夕阳"}
	alice.PostJSON(feed, moment).AssertOK()
	alice.PostJSON(feed, moment).AssertOK()
	channel := broadcast.Presence("user." + publicUID(c, uid))
	broadcasts.AssertBroadcasted(func(e events.ForumChanged, b broadcasttest.Broadcast) bool {
		return e.Name == "bbs.user.changed" && e.ID == 0 && len(b.Channels) == 1 && b.Channels[0] == channel
	})
	topic := alice.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "t", "title": "岛上的生活", "content": "今日晴。"}).AssertOK().JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	alice.PatchJSON(path, map[string]string{"title": "岛上"}).AssertOK()
	reply := map[string]string{"request_id": "r", "content": "明天也晴。"}
	alice.PostJSON(path+"/replies", reply).AssertOK()
	alice.PostJSON(path+"/replies", reply).AssertOK()
	alice.GetJSON(ledger).AssertOK().AssertJSONPath("score", 8).AssertJSONPath("balance", 0).AssertJSONPath("total", 3).AssertJSONPath("items.0.before", 7).AssertJSONPath("items.0.value", 1).AssertJSONPath("items.0.after", 8).AssertJSONPath("items.1.kind", "topic").AssertJSONPath("items.2.kind", "moment")
	bob.GetJSON(ledger).AssertOK().AssertJSONPath("total", 0)
	c.GetJSON(ledger).AssertStatus(401)
	c.GetJSON(path).AssertOK().AssertJSONMissingPath("author.balance").AssertJSONMissingPath("author.score")
	adjust := fmt.Sprintf("%s/users/%d/score-bills", community, uid)
	input := map[string]any{"request_id": "x", "value": -3, "remark": "复核扣减"}
	alice.PostJSON(adjust, input).AssertStatus(401)
	for range 2 {
		manager.PostJSON(adjust, input).AssertOK().AssertJSONPath("data.before", 8).AssertJSONPath("data.after", 5)
	}
	input["value"] = 3
	manager.PostJSON(adjust, input).AssertStatus(409)
	input["request_id"] = "y"
	manager.PostJSON(adjust, input).AssertOK().AssertJSONPath("data.after", 8)
	input["request_id"], input["value"] = "z", -9
	manager.PostJSON(adjust, input).AssertStatus(422)
	manager.GetJSON(adjust).AssertOK().AssertJSONPath("data.total", 5).AssertJSONPath("data.items.1.value", -3)
	alice.GetJSON(ledger).AssertOK().AssertJSONPath("score", 8).AssertJSONPath("balance", 0).AssertJSONMissingPath("items.0.admin_id").AssertJSONMissingPath("items.0.remark")
	c.AssertDatabaseCount("score_bills", 5)
	c.AssertDatabaseCount("bills", 0)
	alice.GetJSON("/api/bbs/me/bills").AssertOK().AssertJSONPath("total", 0)
}

func TestBalanceIsSeparateFromScore(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	if err := model.Create(c.Context(), &models.Bill{UserID: uid, RequestID: "deposit:1", Kind: "deposit", Value: 17, After: 17, Remark: "internal", CreatedAt: c.Now().Unix()}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("users").WhereEq("id", uid).Update(c.Context(), db.Values{"balance": 17}); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("%s/users/%d", community, uid)
	manager.PostJSON(path+"/score-bills", map[string]any{"request_id": "a", "value": 3, "remark": "奖励"}).AssertOK().AssertJSONPath("data.after", 3)
	manager.GetJSON(path+"/bills").AssertOK().AssertJSONPath("data.total", 1).AssertJSONPath("data.items.0.value", 17)
	manager.GetJSON(community+"/users?keyword=alice").AssertOK().AssertJSONPath("data.items.0.balance", 17)
	const ledger = "/api/bbs/me/bills"
	c.GetJSON(ledger).AssertStatus(401)
	bob.GetJSON(ledger).AssertOK().AssertJSONPath("total", 0).AssertJSONPath("balance", 0)
	alice.GetJSON(ledger).AssertOK().AssertJSONPath("balance", 17).AssertJSONPath("score", 3).AssertJSONPath("total", 1).AssertJSONPath("items.0.value", 17).AssertJSONMissingPath("items.0.remark")
	alice.GetJSON("/api/bbs/me/score-bills").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("items.0.value", 3)
}

func TestCommunityUserFieldPermissions(t *testing.T) {
	c, manager := communityAdmin(t)
	_, uid := forumUser(c, "alice")
	forumUser(c, "bobby")
	base := []string{"bbs.users.index", "bbs.users.update", "bbs.announcements.store"}
	role := manager.PostJSON("/admin/roles", map[string]any{
		"code": "profiles", "name": "资料", "scope": "all", "permissions": base,
	}).AssertOK().JSON[struct {
		Data admin.AdminRole `json:"data"`
	}]().Data
	manager.PostJSON("/admin/users", map[string]any{
		"username": "profiles", "name": "资料编辑", "password": "test-profiles", "role_ids": []int64{role.ID},
	}).AssertOK()
	login := c.PostJSON("/admin/login", map[string]string{"username": "profiles", "password": "test-profiles"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	limited := c.WithToken(login.Data["token"])
	grant := func(actions ...string) {
		t.Helper()
		keys := base
		for _, action := range actions {
			keys = append(keys, "bbs.users.email."+action)
		}
		manager.PatchJSON(fmt.Sprintf("/admin/roles/%d", role.ID), map[string]any{"permissions": keys}).AssertOK()
		limited.GetJSON("/admin/me").AssertOK().AssertJSONPathWhere("data.field_access", func(access map[string][]string) bool {
			email := access["bbs.users.email"]
			return email != nil && slices.Equal(email, actions)
		})
	}

	path := fmt.Sprintf("%s/users/%d", community, uid)
	limited.GetJSON(community + "/users").AssertOK().AssertJSONMissingPath("data.items.0.email").AssertJSONMissingPath("data.items.0.balance")
	limited.GetJSON(path + "/score-bills").AssertStatus(403)
	limited.GetJSON(path + "/bills").AssertStatus(403)
	limited.PatchJSON(path, map[string]string{"name": "小岛"}).AssertOK()
	limited.PatchJSON(path+"/moderate", map[string]int{"value": 1}).AssertStatus(403)
	limited.PostJSON(path+"/score-bills", nil).AssertStatus(403)
	limited.PostJSON(community+"/announcements", map[string]any{"title": "越权发布", "content": "hello", "status": 1}).AssertStatus(403)

	grant("read")
	limited.GetJSON(community+"/users?keyword=alice").AssertOK().AssertJSONPath("data.items.0.email", "alice@example.com")
	limited.PatchJSON(path, map[string]string{"name": "小岛", "email": "other@example.com"}).AssertStatus(403)
	limited.GetJSON(community+"/users?keyword=example.com").AssertOK().AssertJSONPath("data.total", 0)
	limited.GetJSON(community + "/users?sort_by=email").AssertStatus(403)

	grant("read", "filter")
	limited.GetJSON(community+"/users?keyword=example.com").AssertOK().AssertJSONPath("data.total", 2)
	limited.GetJSON(community + "/users?sort_by=email").AssertStatus(403)

	grant("read", "sort")
	limited.GetJSON(community+"/users?sort_by=email").AssertOK().AssertJSONPath("data.items.0.email", "alice@example.com")
	limited.GetJSON(community+"/users?sort_by=email&sort_order=desc").AssertOK().AssertJSONPath("data.items.0.email", "bobby@example.com")
	limited.GetJSON(community+"/users?keyword=example.com").AssertOK().AssertJSONPath("data.total", 0)

	base = append(base, "bbs.users.bills")
	grant("write")
	limited.GetJSON(community + "/users?keyword=alice").AssertOK().AssertJSONMissingPath("data.items.0.email").AssertJSONMissingPath("data.items.0.balance")
	limited.GetJSON(path + "/score-bills").AssertOK()
	limited.GetJSON(path + "/bills").AssertStatus(403)
	limited.PatchJSON(path, map[string]string{"name": "小岛", "email": "bobby@example.com"}).AssertStatus(409)
	limited.PatchJSON(path, map[string]string{"name": "小岛", "email": "new@example.com"}).AssertOK().AssertDontSee("new@example.com")

	grant()
	limited.PatchJSON(path, map[string]string{"name": "小岛", "email": "other@example.com"}).AssertStatus(403)
	c.AssertDatabaseHas("users", db.Values{"id": uid, "email": "new@example.com", "name": "小岛"})
	manager.GetJSON(community+"/users?keyword=new@example.com").AssertOK().AssertJSONPath("data.items.0.email", "new@example.com")
}

func TestFrontEndModerator(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	moderator, mid := forumUser(c, "bobby")
	topic := alice.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "t", "text": "原主题"}).AssertOK().JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	reply := alice.PostJSON(path+"/replies", map[string]string{"content": "原回复", "request_id": "reply"}).AssertOK().JSON[*models.Reply]()
	replyPath := fmt.Sprintf("/api/bbs/replies/%d", reply.ID)
	ban := fmt.Sprintf("/api/bbs/users/%s/ban", publicUID(c, uid))
	moderator.PostJSON(ban, nil).AssertStatus(403)
	moderator.PatchJSON(path, map[string]string{"text": "越权"}).AssertStatus(404)
	role := fmt.Sprintf("%s/users/%d/moderate", community, mid)
	manager.PatchJSON(role, map[string]int{"value": 1}).AssertOK()
	moderator.GetJSON("/api/profile").AssertOK().AssertJSONPath("moderator", 1)
	moderator.PostJSON(fmt.Sprintf("/api/bbs/users/%s/ban", publicUID(c, mid)), nil).AssertStatus(403)
	moderator.PatchJSON(path, map[string]any{"image_ids": []int{123}}).AssertStatus(403)
	moderator.PatchJSON(path, map[string]string{"text": "已修订"}).AssertOK().AssertJSONPath("author.unique_id", publicUID(c, uid))
	moderator.PatchJSON(replyPath, map[string]string{"content": "已校正"}).AssertOK().AssertJSONPath("author.unique_id", publicUID(c, uid))
	c.GetJSON(path).AssertOK().AssertJSONPath("text", "已修订")
	c.GetJSON(path+"/replies").AssertOK().AssertJSONPath("items.0.content", "已校正")
	moderator.PostJSON(ban, nil).AssertStatus(204)
	alice.GetJSON("/api/profile").AssertStatus(401)
	moderator.DeleteJSON(replyPath).AssertStatus(204)
	moderator.DeleteJSON(path).AssertStatus(204)
	c.GetJSON(path).AssertStatus(404)
	c.AssertDatabaseCount("score_bills", 2)
	manager.PatchJSON(role, map[string]int{"value": 0}).AssertOK()
	moderator.PostJSON(ban, nil).AssertStatus(403)
}
