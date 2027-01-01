package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
)

func TestForumAvatarURL(t *testing.T) {
	c, admin := communityAdmin(t)
	user, uid := forumUser(c, "alice")
	other, _ := forumUser(c, "bobby")
	file := user.Upload("/api/attachments", nil, webtest.FakeImage("file", "portrait.png", 32, 32)).
		AssertOK().JSON[attachmentResult]().Data
	me := user.PatchJSON("/api/bbs/me", map[string]int64{"avatar_id": file.ID}).AssertOK().JSON[models.User]()
	url := fmt.Sprintf("/api/bbs/users/%s/attachments/%d", me.UniqueID, me.AvatarID)
	if me.Avatar != url {
		t.Fatalf("头像地址 %q，期望 %q", me.Avatar, url)
	}
	user.GetJSON("/api/profile").AssertOK().AssertJSONPath("avatar", url)
	user.PatchJSON("/api/bbs/me", map[string]string{"name": "清溪", "avatar": url}).AssertOK().AssertJSONPath("avatar", url)
	other.GetJSON("/api/bbs/users?keyword=alice").AssertOK().AssertJSONPath("items.0.avatar", url)
	c.GetJSON("/api/bbs/users/@alice").AssertOK().AssertJSONPath("avatar", url)
	admin.GetJSON(community+"/users?keyword=alice").AssertOK().AssertJSONPath("data.items.0.avatar", url)
	c.Get(url+"?thumb=0").AssertOK().AssertHeader("Content-Type", "image/png").AssertHeader("Cache-Control", "private, no-cache")
	c.Get(fmt.Sprintf("/api/bbs/users/%d/avatar", uid)).AssertStatus(404)
	c.Get(fmt.Sprintf("/api/bbs/users/%d/attachments/%d", uid, me.AvatarID)).AssertStatus(404)
	c.Get(models.AvatarURL(me.UniqueID, file.ID)).AssertStatus(404)
	c.Get(models.AvatarURL(other.GetJSON("/api/profile").AssertOK().JSON[models.User]().UniqueID, me.AvatarID)).AssertStatus(404)
	admin.PatchJSON(fmt.Sprintf("%s/users/%d/status", community, uid), map[string]int{"value": 2}).AssertOK()
	c.Get(url).AssertStatus(404)
}

func TestForumResourceUsage(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	original := alice.Upload("/api/attachments", nil, webtest.FakeImage("file", "island.png", 32, 32)).
		AssertOK().JSON[attachmentResult]().Data
	shared := manager.PostJSON(fmt.Sprintf("/admin/attachments/%d/share", original.ID), nil).
		AssertOK().JSON[attachmentResult]().Data.URL
	markdown := "![海岛](" + shared + ")\n\n![重复][island]\n\n[island]: " + shared + "\n\n[链接](https://example.com/path)\n\n`![示例](https://example.com/example.jpg)`"
	topic := bob.PostJSON(feed, map[string]any{"request_id": "article", "title": "多处复用", "board_id": 1, "content": markdown}).
		AssertOK().AssertJSONCount("image_ids", 1).AssertDontSee(shared).AssertSee("example.jpg").AssertSee("example.com/path").JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	reply := bob.PostJSON(path+"/replies", map[string]any{"request_id": "reply", "content": "![海岛](" + shared + ")"}).
		AssertOK().AssertJSONCount("image_ids", 1).AssertJSONCount("inline_ids", 1).AssertDontSee(shared).JSON[*models.Reply]()
	file := bob.PostJSON("/api/attachments/resolve", map[string]any{"path": shared}).AssertOK().JSON[attachmentResult]().Data
	avatar := bob.PatchJSON("/api/bbs/me", map[string]any{"avatar_id": file.ID}).AssertOK().JSON[models.User]()
	bob.PatchJSON("/api/bbs/me", map[string]any{"avatar": "https://example.com/broken.png"}).AssertStatus(422)
	msg := bob.PostJSON(conversations, map[string]any{"user_id": publicUID(c, uid), "request_id": "message", "content": "私信正文不可见", "attachment_ids": []int64{file.ID}}).
		AssertOK().JSON[actions.ChatMessage]()
	bob.PostJSON(conversations+"/lobby/messages", map[string]any{"request_id": "lobby", "content": "公共消息", "attachment_ids": []int64{file.ID}}).AssertOK()
	for table, pair := range map[string][2]int64{
		"bbs_topics": {topic.ID, topic.ImageIDs.V[0]}, "bbs_replies": {reply.ID, reply.ImageIDs.V[0]},
		"users": {bid, avatar.AvatarID}, "bbs_messages": {msg.ID, msg.Attachments[0].ID},
	} {
		c.AssertDatabaseHas("admin_attachments", db.Values{"file_id": original.FileID, "id": pair[1], "resource_table": table, "resource_id": pair[0]})
	}
	c.AssertDatabaseCount("admin_files", 1)
	alice.DeleteJSON(fmt.Sprintf("/api/attachments/%d", original.ID)).AssertOK()
	bob.DeleteJSON(fmt.Sprintf("/api/attachments/%d", file.ID)).AssertOK()
	c.Get(shared).AssertStatus(404)
	const cached = "private, max-age=300, must-revalidate"
	photo := c.Get(avatar.Avatar).AssertOK().AssertHeader("Content-Type", "image/png").AssertHeader("Cache-Control", cached).AssertHeaderPresent("ETag")
	reload := c.WithHeader("If-None-Match", photo.Header.Get("ETag"))
	reload.Get(avatar.Avatar).AssertStatus(304)
	c.Get("/").AssertOK().AssertSeeHTML(`src="` + avatar.Avatar + `"`)
	c.Get(fmt.Sprintf("%s/attachments/%d", path, topic.ImageIDs.V[0])).AssertOK()
	replyURL := fmt.Sprintf("/api/bbs/replies/%d/attachments/%d", reply.ID, reply.ImageIDs.V[0])
	c.Get(replyURL).AssertOK()
	page := c.Get(fmt.Sprintf("/t/%d", topic.ID)).AssertOK()
	if strings.Count(page.Body, `src="`+replyURL+`"`) != 1 {
		t.Fatal("回复正文插图应在初次渲染时显示一次")
	}
	alice.Get(fmt.Sprintf("/api/bbs/messages/%d/attachments/%d", msg.ID, msg.Attachments[0].ID)).AssertOK().AssertHeader("Cache-Control", "private, no-store").AssertHeaderMissing("ETag")
	resource := fmt.Sprintf("/admin/files/%d", original.FileID)
	manager.Get(resource+"/preview").AssertOK().AssertHeader("Content-Type", "image/png")
	manager.GetJSON(resource).AssertOK().AssertJSONPath("data.library_count", 0).AssertJSONPath("data.reference_count", 5).
		AssertSee("多处复用").AssertSee("论坛长帖").AssertSee("公共消息").AssertSee("bobby").AssertDontSee("私信正文不可见")
	manager.GetJSON(fmt.Sprintf("/admin/bbs/topics?keyword=%%23%d", topic.ID)).AssertOK().AssertJSONPath("data.total", 1)
	bob.PatchJSON(fmt.Sprintf("/api/bbs/replies/%d", reply.ID), map[string]string{"content": "图已移除"}).AssertOK()
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": reply.ImageIDs.V[0]})
	bob.PatchJSON("/api/bbs/me", map[string]string{"avatar": ""}).AssertOK().AssertJSONPath("avatar_id", 0)
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": avatar.AvatarID})
	reload.Get(avatar.Avatar).AssertStatus(404)
	bob.DeleteJSON(fmt.Sprintf("/api/bbs/messages/%d", msg.ID)).AssertStatus(204)
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": msg.Attachments[0].ID})
	manager.GetJSON(resource).AssertOK().AssertJSONPath("data.reference_count", 2)
}
