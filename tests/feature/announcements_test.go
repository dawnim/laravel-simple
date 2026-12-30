package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/models"
)

func TestAnnouncementVisibility(t *testing.T) {
	c, manager := communityAdmin(t)
	const base = community + "/announcements"
	const list = "/api/bbs/announcements"
	c.PostJSON(base, nil).AssertStatus(401)
	image := manager.Upload("/admin/attachments", nil, webtest.FakeImage("file", "sky.png", 180, 100)).AssertOK().JSON[attachmentResult]().Data
	now := date.Now(c.Context()).Unix()
	input := map[string]any{"title": "每周简报", "content": fmt.Sprintf("**岛上来信** ![海](/admin/attachments/%d/download)", image.ID), "starts_at": now + 3600}
	a := manager.PostJSON(base, input).AssertOK().AssertJSONPath("data.status", 2).AssertJSONCount("data.image_ids", 1).JSON[struct {
		Data models.Announcement `json:"data"`
	}]().Data
	id := fmt.Sprintf("/%d", a.ID)
	path := base + id
	page := "/announcements" + id
	photo := fmt.Sprintf("/attachments/%d", a.ImageIDs.V[0])
	c.AssertDatabaseHas("admin_attachments", db.Values{"id": a.ImageIDs.V[0], "scope": "bbs_announcement", "resource_table": "bbs_announcements", "resource_id": a.ID})
	c.GetJSON(list + id).AssertStatus(404)
	manager.Get(path + photo).AssertOK()
	c.Get(list + id + photo).AssertStatus(404)
	manager.PatchJSON(path+"/publish", map[string]int{"value": 1}).AssertOK()
	c.GetJSON(list).AssertOK().AssertJSONPath("total", 0)
	manager.PatchJSON(path, map[string]any{"starts_at": nil}).AssertOK()
	c.GetJSON(list).AssertOK().AssertJSONPath("total", 1)
	c.GetJSON(list+id).AssertOK().AssertJSONPath("title", "每周简报")
	c.Get(page).AssertOK().AssertSee("<strong>岛上来信</strong>").AssertSee(list + id + photo)
	c.Get(list + id + photo).AssertOK()
	manager.PatchJSON(path, map[string]any{"ends_at": now - 5}).AssertOK()
	c.Get(page).AssertStatus(404)
	c.Get(list + id + photo).AssertStatus(404)
	manager.DeleteJSON(path).AssertOK()
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": a.ImageIDs.V[0]})
	c.AssertDatabaseCount("bbs_announcements", 0)
}
