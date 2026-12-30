package feature_test

import (
	"fmt"
	"testing"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/webtest"
)

func TestAdminAttachmentLibrary(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, uid := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	upload := webtest.File{Field: "file", Name: "notes.txt", Content: []byte("only one physical file")}
	manager.Upload("/admin/attachments", nil, upload).AssertOK()
	file := alice.Upload("/api/attachments", nil, upload).AssertOK().JSON[struct {
		Data admin.AdminAttachment `json:"data"`
	}]().Data
	alice.Upload("/api/attachments", nil, upload).AssertOK().AssertJSONPath("data.id", file.ID)
	bob.Upload("/api/attachments", nil, upload).AssertOK()
	c.AssertDatabaseCount("admin_files", 1).AssertDatabaseCount("admin_attachments", 3)
	const library = "/admin/attachments"
	adminURL := fmt.Sprintf("%s/%d/download", library, file.ID)
	manager.GetJSON(library).AssertOK().AssertJSONPath("data.total", 1)
	manager.GetJSON(library+"?all=true&disk=local&keyword=notes").AssertOK().AssertJSONPath("data.total", 3).
		AssertJSONPath("data.items.0.uploader_name", "bobby").
		AssertJSONPath("data.items.1.uploader_name", "alice").AssertJSONPath("data.items.1.owner_type", "user").
		AssertJSONPath("data.items.1.user_id", uid).AssertJSONPath("data.items.1.url", adminURL).
		AssertJSONPath("data.items.2.uploader_name", "系统管理员").AssertJSONPath("data.items.2.owner_type", "admin")
	manager.GetJSON(library+"?all=true&summary=true&per_page=1&page=2").AssertOK().AssertJSONPath("data.total", 3).
		AssertJSONPath("data.items.0.id", file.ID).AssertJSONPath("data.page", 2).AssertJSONPath("data.summary.uncategorized", 0)
	manager.GetJSON(library+"?all=true&summary=true&per_page=-1").AssertOK().AssertJSONPath("data.per_page", 20)
	alice.GetJSON("/api/attachments?all=true").AssertOK().AssertJSONPath("data.total", 1)
	bob.Get(file.URL).AssertStatus(404)
	alice.Get(adminURL).AssertStatus(401)
	manager.Get(adminURL).AssertOK().AssertSee("only one physical file")
	manager.PutJSON(fmt.Sprintf("%s/%d", library, file.ID), map[string]string{"name": "renamed.txt"}).AssertStatus(404)
	manager.DeleteJSON(fmt.Sprintf("%s/%d", library, file.ID)).AssertStatus(404)
	alice.Get(file.URL).AssertOK()

	alice.Upload("/api/attachments", nil, webtest.FakeImage("file", "island.png", 32, 32)).AssertOK()
	categories := manager.GetJSON("/admin/attachment-categories?all=true").AssertOK().
		AssertJSONPath("data.total", 4).AssertJSONPath("data.uncategorized", 0).JSON[struct {
		Data struct {
			Items []admin.AdminAttachmentCategory `json:"items"`
		} `json:"data"`
	}]().Data.Items
	byCode := make(map[string]admin.AdminAttachmentCategory)
	for _, category := range categories {
		byCode[category.Code] = category
	}
	for code, count := range map[string]int{"image": 1, "document": 3} {
		category := byCode[code]
		if category.Count != count {
			t.Fatalf("%s: got %d attachments, want %d", code, category.Count, count)
		}
		manager.GetJSON(fmt.Sprintf("%s?all=true&category_id=%d", library, category.ID)).AssertOK().
			AssertJSONPath("data.total", count).AssertJSONPath("data.items.0.category_id", category.ID)
	}
	manager.GetJSON(library+"?all=true&summary=true&category_id=0").AssertOK().AssertJSONPath("data.total", 0).
		AssertJSONPath("data.summary.total", 4)
	manager.PatchJSON(library+"?all=true", map[string]any{"ids": []int64{file.ID}, "category_id": byCode["image"].ID}).AssertStatus(404)
}
