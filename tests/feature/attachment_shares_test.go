package feature_test

import (
	"fmt"
	"strings"
	"testing"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
)

type attachmentResult struct {
	Data admin.AdminAttachment `json:"data"`
}

func TestForumSharedImage(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	original := manager.Upload("/admin/attachments", nil, webtest.FakeImage("file", "island.png", 960, 540)).
		AssertOK().JSON[attachmentResult]().Data
	attachment := fmt.Sprintf("/admin/attachments/%d", original.ID)
	share := attachment + "/share"
	alice.PostJSON(share, nil).AssertStatus(401)
	url := manager.PostJSON(share, nil).AssertOK().JSON[attachmentResult]().Data.URL
	if !strings.HasPrefix(url, "/media/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("unexpected shared image URL %q", url)
	}
	manager.PostJSON(share, nil).AssertOK().AssertJSONPath("data.url", url)
	c.Get(url).AssertOK().AssertHeader("Content-Type", "image/png").AssertHeaderContains("Content-Disposition", "inline")

	const resolve = "/api/attachments/resolve"
	link := map[string]string{"path": url}
	c.PostJSON(resolve, link).AssertStatus(401)
	alice.PostJSON("/api/attachments/preflight", map[string]any{"files": []map[string]any{{
		"name": original.Name, "size": original.Size, "sha256": original.SHA256, "sharedFileID": original.FileID,
	}}}).AssertOK().AssertJSONPath("data.items.0", nil)
	manager.PostJSON("/admin/attachments/resolve", link).AssertOK().AssertJSONPath("data.id", original.ID)
	image := alice.PostJSON(resolve, link).AssertOK().AssertJSONPath("data.owner_type", "user").
		AssertJSONMissingPath("data.user_id").AssertJSONPath("data.scope", "library").
		AssertJSONPath("data.file_id", original.FileID).JSON[attachmentResult]().Data
	alice.PostJSON(resolve, link).AssertOK().AssertJSONPath("data.id", image.ID)
	bob.Get(image.URL).AssertStatus(404)
	bob.Get(image.URL + "?thumb=1").AssertStatus(404)
	alice.Get(image.URL+"?thumb=1").AssertOK().AssertHeader("Content-Type", "image/jpeg")
	alice.Get(image.URL).AssertOK().AssertHeader("Content-Type", "image/png")
	c.AssertDatabaseCount("admin_attachments", 2)

	post := alice.PostJSON(feed, map[string]any{
		"request_id": "post", "board_id": 1, "title": "青屿", "content": fmt.Sprintf("![海岛](attachment:%d)", image.ID),
	}).AssertOK().AssertJSONCount("image_ids", 1).JSON[models.Topic]()
	ids := []int64{image.ID}
	moment := alice.PostJSON(feed, map[string]any{"request_id": "moment", "board_id": 1, "image_ids": ids}).
		AssertOK().AssertJSONCount("image_ids", 1).JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, post.ID)
	reply := alice.PostJSON(path+"/replies", map[string]any{"request_id": "reply", "image_ids": ids}).
		AssertOK().AssertJSONCount("image_ids", 1).JSON[*models.Reply]()
	message := alice.PostJSON(conversations, map[string]any{"request_id": "chat", "user_id": publicUID(c, bid), "attachment_ids": ids}).
		AssertOK().AssertJSONCount("attachments", 1).JSON[actions.ChatMessage]()
	c.AssertDatabaseCount("admin_files", 1)

	manager.DeleteJSON(share).AssertStatus(204)
	c.Get(url).AssertStatus(404)
	alice.PostJSON(resolve, link).AssertStatus(404)
	manager.PostJSON("/admin/attachments/resolve", link).AssertStatus(404)
	c.GetJSON(path).AssertOK().AssertJSONPath("content", fmt.Sprintf("![海岛](attachment:%d)", post.ImageIDs.V[0]))
	for _, topic := range []models.Topic{post, moment} {
		c.Get(fmt.Sprintf("%s/%d/attachments/%d", feed, topic.ID, topic.ImageIDs.V[0])).AssertOK().AssertHeader("Content-Type", "image/png")
	}
	c.Get(fmt.Sprintf("/api/bbs/replies/%d/attachments/%d", reply.ID, reply.ImageIDs.V[0])).AssertOK().AssertHeader("Content-Type", "image/png")
	chatImage := fmt.Sprintf("/api/bbs/messages/%d/attachments/%d", message.ID, message.Attachments[0].ID)
	c.Get(chatImage).AssertStatus(401)
	bob.Get(chatImage).AssertOK().AssertHeader("Content-Type", "image/png")

	newURL := manager.PostJSON(share, nil).AssertOK().JSON[attachmentResult]().Data.URL
	c.Get(newURL).AssertOK()
	c.Get(url).AssertStatus(404)
	manager.DeleteJSON(attachment).AssertOK()
	c.Get(newURL).AssertStatus(404)
	bob.Get(chatImage).AssertOK()
}

func TestAdminSharesMemberUpload(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	file := alice.Upload("/api/attachments", nil, webtest.FakeImage("file", "coast.png", 32, 32)).
		AssertOK().JSON[attachmentResult]().Data
	share := fmt.Sprintf("/admin/attachments/%d/share", file.ID)
	url := manager.PostJSON(share, nil).AssertOK().JSON[attachmentResult]().Data.URL
	manager.PostJSON(share, nil).AssertOK().AssertJSONPath("data.url", url)
	manager.GetJSON("/admin/attachments?all=true").AssertOK().AssertJSONPath("data.items.0.shared", true).
		AssertJSONPath("data.items.0.user_id", uid).AssertJSONPath("data.items.0.owner_type", "user")
	c.Get(url).AssertOK().AssertHeader("Content-Type", "image/png")
	bob.Get(file.URL).AssertStatus(404)
	link := map[string]string{"path": url}
	bob.PostJSON("/api/attachments/resolve", link).AssertOK().AssertJSONMissingPath("data.user_id").
		AssertJSONPath("data.file_id", file.FileID)
	ref := manager.PostJSON("/admin/attachments/resolve", link).AssertOK().AssertJSONPath("data.owner_type", "admin").
		AssertJSONPath("data.scope", "personal").JSON[attachmentResult]().Data
	manager.PostJSON("/admin/attachments/resolve", link).AssertOK().AssertJSONPath("data.id", ref.ID)
	manager.PutJSON("/admin/profile", map[string]int64{"avatar_id": ref.ID}).AssertOK()
	manager.PutJSON("/admin/settings", map[string]any{"title": "青屿", "logo_id": ref.ID}).AssertOK()
	manager.GetJSON("/admin/attachments").AssertOK().AssertJSONPath("data.total", 0)
	c.AssertDatabaseCount("admin_files", 1)
	manager.DeleteJSON(share).AssertStatus(204)
	c.Get(url).AssertStatus(404)
	alice.Get(file.URL).AssertOK()
	other := manager.PostJSON(share, nil).AssertOK().JSON[attachmentResult]().Data.URL
	alice.DeleteJSON(fmt.Sprintf("/api/attachments/%d", file.ID)).AssertOK()
	c.Get(other).AssertStatus(404)
	c.AssertDatabaseCount("admin_attachment_shares", 0)
	c.Get("/admin/site/logo").AssertOK().AssertHeader("Content-Type", "image/png")
	avatar := manager.GetJSON("/admin/me").AssertOK().JSON[struct {
		Data admin.AdminUser `json:"data"`
	}]().Data.Avatar
	manager.Get(avatar).AssertOK().AssertHeader("Content-Type", "image/png")
}

func TestSharedDocumentDownload(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	doc := manager.Upload("/admin/attachments", nil, webtest.File{Field: "file", Name: "note.txt", Content: []byte("hello")}).
		AssertOK().JSON[attachmentResult]().Data
	url := manager.PostJSON(fmt.Sprintf("/admin/attachments/%d/share", doc.ID), nil).AssertOK().JSON[attachmentResult]().Data.URL
	c.Get(url).AssertOK().AssertDownload("note.txt").AssertSee("hello")
	alice.PostJSON("/api/attachments/resolve", map[string]string{"path": url}).AssertStatus(404)
	c.AssertDatabaseCount("admin_attachments", 1)
}
