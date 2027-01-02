package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/models"
)

func TestAdminEditsCommunityContent(t *testing.T) {
	c, manager := communityAdmin(t)
	author, uid := forumUser(c, "alice")
	reader, rid := forumUser(c, "bobby")
	private := author.Upload("/api/attachments", nil, webtest.FakeImage("file", "private.png", 100, 100)).AssertOK().JSON[attachmentResult]().Data
	image := manager.Upload("/admin/attachments", nil, webtest.FakeImage("file", "sky.png", 160, 100)).AssertOK().JSON[attachmentResult]().Data
	topic := author.PostJSON(feed, map[string]any{"board_id": 1, "text": "原动态", "request_id": "post"}).AssertOK().JSON[models.Topic]()
	post := fmt.Sprintf("%s/%d", feed, topic.ID)
	path := fmt.Sprintf("%s/topics/%d", community, topic.ID)
	reply := reader.PostJSON(post+"/replies", map[string]string{"content": "原回复", "request_id": "reply"}).AssertOK().JSON[*models.Reply]()
	target := fmt.Sprintf("%s/replies/%d", community, reply.ID)
	author.PatchJSON(path, map[string]string{"text": "无权"}).AssertStatus(401)
	reader.PatchJSON(target, map[string]string{"content": "无权"}).AssertStatus(401)
	manager.PatchJSON(path, map[string]any{"text": "拒绝私有图库", "image_ids": []int64{private.ID}}).AssertStatus(422)
	manager.PatchJSON(path, map[string]string{"text": strings.Repeat("字", 513)}).AssertStatus(422)
	c.GetJSON(post).AssertOK().AssertJSONPath("text", "原动态")
	manager.PatchJSON(path, map[string]any{"text": "新动态", "place": "海湾", "image_ids": []int64{image.ID}}).AssertOK()
	edited := c.GetJSON(post).AssertOK().AssertJSONPath("text", "新动态").AssertJSONPath("place", "海湾").
		AssertJSONPath("author.unique_id", publicUID(c, uid)).AssertJSONCount("image_ids", 1).JSON[models.Topic]()
	ref := edited.ImageIDs.V[0]
	c.Get(fmt.Sprintf("%s/attachments/%d", post, ref)).AssertOK()
	c.AssertDatabaseHas("admin_attachments", db.Values{"id": ref, "owner_type": "user", "user_id": uid, "scope": "bbs_topic", "resource_id": topic.ID})
	manager.PatchJSON(path+"/lock", map[string]int{"value": 1}).AssertOK()
	body := fmt.Sprintf("**长文** ![图](/admin/attachments/%d/download)", image.ID)
	manager.PatchJSON(path, map[string]string{"title": "新标题", "content": body}).AssertOK()
	c.GetJSON(post).AssertOK().AssertJSONPath("title", "新标题").AssertJSONPath("content", fmt.Sprintf("**长文** ![图](attachment:%d)", ref)).AssertJSONPath("reply_count", 1)
	manager.PatchJSON(target, map[string]string{"content": ""}).AssertStatus(422)
	manager.PatchJSON(target, map[string]string{"content": body}).AssertOK()
	c.GetJSON(post+"/replies").AssertOK().AssertJSONPath("items.0.author.unique_id", publicUID(c, rid)).AssertJSONCount("items.0.image_ids", 1).AssertSee("长文")
	manager.PatchJSON(target, map[string]string{"content": "新回复"}).AssertOK()
	c.GetJSON(post+"/replies").AssertOK().AssertJSONPath("items.0.content", "新回复").AssertJSONCount("items.0.image_ids", 0)
	c.AssertDatabaseHas("admin_operation_logs", db.Values{"resource": "bbs.topics", "resource_id": topic.ID, "action": "update"})
	c.AssertDatabaseHas("admin_operation_logs", db.Values{"resource": "bbs.replies", "resource_id": reply.ID, "action": "update"})
	c.AssertDatabaseCount("score_bills", 2)
	manager.PatchJSON(path+"/destroy", map[string]int{"value": 1}).AssertOK()
	manager.PatchJSON(path, map[string]string{"content": "已删除"}).AssertStatus(404)
	manager.PatchJSON(target, map[string]string{"content": "已删除"}).AssertStatus(404)
}
