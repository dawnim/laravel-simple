package feature_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

const feed = "/api/bbs/topics"

func TestForumMarkdown(t *testing.T) {
	post := actions.ParsePost("![例](attachment:3) `![例](attachment:3)` ![其他](attachment:53) ![例](attachment:3)\n\n![四][d]\n\n[d]: attachment:45")
	if !slices.Equal(post.ImageIDs, []int64{3, 53, 45}) {
		t.Fatal(post.ImageIDs)
	}
	if got := post.WithImages([]int64{16, 17, 18}); got != "![例](attachment:16) `![例](attachment:3)` ![其他](attachment:17) ![例](attachment:16)\n\n![四][d]\n\n[d]: attachment:18" {
		t.Fatal(got)
	}
	names := actions.Mentions("联系 a@site.com，问 @linye，**@linye**，@liu_12。 `@demo` \\@escape @all https://site.com/@no [@bob](url) ![@img](attachment:3)\n\n> @quote\n\n```\n@hi\n```")
	if !slices.Equal(names, []string{"linye", "liu_12"}) {
		t.Fatal(names)
	}
}

func TestForumTopics(t *testing.T) {
	c := tests.New(t)
	alice, uid := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	board := c.GetJSON("/api/bbs/boards").AssertOK().JSON[struct {
		Items []models.Board `json:"items"`
	}]().Items[0]
	body := map[string]any{"board_id": board.ID, "request_id": "first", "text": " "}
	c.PostJSON(feed, body).AssertStatus(401)
	alice.PostJSON(feed, body).AssertStatus(422)
	text := strings.Repeat("😀", 512)
	body["text"] = text + "中"
	alice.PostJSON(feed, body).AssertStatus(422)
	body["text"] = text
	topic := alice.PostJSON(feed, body).AssertOK().AssertJSONPath("text", text).AssertJSONPath("author.username", "alice").AssertDontSee("@example.com").JSON[models.Topic]()
	alice.PostJSON(feed, body).AssertOK().AssertJSONPath("id", topic.ID)
	c.AssertDatabaseCount("bbs_topics", 1).AssertDatabaseCount("bbs_posts", 0)
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	c.GetJSON(path).AssertOK().AssertJSONPath("view_count", 1)
	bob.PatchJSON(path, body).AssertStatus(404)
	bob.DeleteJSON(path).AssertStatus(404)

	long := text + "正文关键词 @bobby"
	alice.PatchJSON(path, map[string]string{"title": "新标题", "content": long}).AssertOK().AssertJSONPath("text", text).AssertJSONPath("content", long).AssertJSONPath("mentions.bobby.unique_id", publicUID(c, bid))
	c.AssertDatabaseCount("bbs_topics", 1).AssertDatabaseCount("bbs_posts", 1)
	c.GetJSON(fmt.Sprintf("%s?sort=hot&keyword=正文关键词&user_id=%s", feed, publicUID(c, uid))).AssertOK().AssertJSONPath("total", 1).AssertJSONMissingPath("items.0.content")
	alice.PatchJSON(path, map[string]string{"title": "改标题"}).AssertOK().AssertJSONPath("content", long)
	alice.PatchJSON(path, map[string]string{"title": ""}).AssertStatus(422)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 1)
	bob.GetJSON("/api/bbs/notifications").AssertOK().AssertJSONPath("items.0.topic_id", topic.ID).AssertJSONPath("items.0.actor.unique_id", publicUID(c, uid))
	alice.PatchJSON(path, map[string]string{"content": "修改后"}).AssertOK()
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0)
	alice.PatchJSON(path, map[string]string{"content": long}).AssertOK()
	c.AssertDatabaseCount("bbs_notifications", 1)

	for range 2 {
		bob.PutJSON(path+"/like", nil).AssertOK().AssertJSONPath("like_count", 1)
	}
	bob.PutJSON(path+"/favorite", nil).AssertOK().AssertJSONPath("liked", true)
	bob.GetJSON("/api/bbs/me/favorites").AssertOK().AssertJSONPath("items.0.favorited", true)
	alice.GetJSON(path).AssertOK().AssertJSONPath("liked", false).AssertJSONPath("like_count", 1)
	c.AssertDatabaseCount("bbs_topic_users", 1)
	bob.DeleteJSON(path+"/like").AssertOK().AssertJSONPath("like_count", 0).AssertJSONPath("favorited", true)
	bob.DeleteJSON(path + "/favorite").AssertOK()
	c.AssertDatabaseCount("bbs_topic_users", 0)
	alice.DeleteJSON(path).AssertStatus(204)
	c.GetJSON(path).AssertStatus(404)
	c.GetJSON(feed).AssertOK().AssertJSONPath("total", 0)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0)
}

func TestForumReplies(t *testing.T) {
	c := tests.New(t)
	alice, _ := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	chris, _ := forumUser(c, "chris")
	makeTopic := func(request string) string {
		topic := alice.PostJSON(feed, map[string]any{"board_id": 1, "text": "主题", "request_id": request}).AssertOK().JSON[models.Topic]()
		return fmt.Sprintf("%s/%d", feed, topic.ID)
	}
	path := makeTopic("first")
	replies := path + "/replies"
	first := bob.PostJSON(replies, map[string]string{"content": "一级回复", "request_id": "first"}).AssertOK().JSON[*models.Reply]()
	original := fmt.Sprintf("/api/bbs/replies/%d", first.ID)
	quoted := map[string]any{"reply_to_id": first.ID, "is_quote": true, "content": "@bobby @bobby @chris", "request_id": "second"}
	chris.PostJSON(makeTopic("other")+"/replies", quoted).AssertStatus(404)
	second := chris.PostJSON(replies, quoted).AssertOK().AssertJSONPath("quote.content", "一级回复").JSON[*models.Reply]()
	chris.PostJSON(replies, quoted).AssertOK().AssertJSONPath("id", second.ID)
	c.AssertDatabaseCount("bbs_replies", 2).AssertDatabaseCount("bbs_notifications", 2)
	for _, reason := range []string{"mention", "quote", "reply"} {
		bob.GetJSON("/api/bbs/notifications?reason="+reason).AssertOK().AssertJSONPath("total", 1).
			AssertJSONPath("items.0.source_id", second.ID).AssertJSONPath("items.0.topic_id", first.TopicID)
	}
	c.GetJSON(path).AssertOK().AssertJSONPath("reply_count", 2)
	c.GetJSON(replies+"?author_only=1").AssertOK().AssertJSONPath("total", 0)
	c.GetJSON(fmt.Sprintf("%s?per_page=1&around_id=%d", replies, second.ID)).AssertOK().AssertJSONPath("page", 2).AssertJSONPath("items.0.id", second.ID)
	c.GetJSON(fmt.Sprintf("%s?order=desc&per_page=1&around_id=%d", replies, first.ID)).AssertOK().AssertJSONPath("page", 2).AssertJSONPath("items.0.id", first.ID)
	bob.GetJSON("/api/bbs/me/replies").AssertOK().AssertJSONPath("items.0.topic_title", "主题")
	alice.PatchJSON(original, map[string]string{"content": "篡改"}).AssertStatus(404)
	bob.PatchJSON(original, map[string]string{"content": "已修改"}).AssertOK()
	c.GetJSON(replies).AssertOK().AssertJSONPath("items.1.quote.content", "已修改")
	bob.DeleteJSON(original).AssertStatus(204)
	c.GetJSON(path).AssertOK().AssertJSONPath("reply_count", 1)
	c.GetJSON(replies).AssertOK().AssertDontSee("已修改").AssertJSONPath("items.1.quote.content", "").AssertJSONPath("items.1.quote.name", "")
	c.GetJSON(fmt.Sprintf("%s?around_id=%d", replies, first.ID)).AssertStatus(404)
	chris.DeleteJSON(fmt.Sprintf("/api/bbs/replies/%d", second.ID)).AssertStatus(204)
	c.GetJSON(path).AssertOK().AssertJSONPath("reply_count", 0).AssertJSONPath("last_reply_at", nil)
}

func TestMomentGalleryIDs(t *testing.T) {
	c, manager := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	bob, uid := forumUser(c, "bobby")
	photo := webtest.FakeImage("file", "island.png", 32, 32)
	first := alice.Upload("/api/attachments", nil, photo).AssertOK().JSON[attachmentResult]().Data.ID
	second := alice.Upload("/api/attachments", nil, webtest.FakeImage("file", "sea.png", 64, 32)).AssertOK().JSON[attachmentResult]().Data.ID
	bob.Upload("/api/attachments", nil, photo).AssertOK()
	topic := alice.PostJSON(feed, map[string]any{"request_id": "moment", "board_id": 1, "image_ids": []int64{second, first}}).
		AssertOK().AssertJSONMissingPath("gallery_ids").JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	preview := path + "?preview=1"
	a, b := topic.ImageIDs.V[0], topic.ImageIDs.V[1]
	alice.GetJSON(preview).AssertOK().AssertHeader("Cache-Control", "private, no-store").
		AssertJSONPath(fmt.Sprintf("gallery_ids.%d", a), second).AssertJSONPath(fmt.Sprintf("gallery_ids.%d", b), first)
	alice.GetJSON(path).AssertOK().AssertJSONMissingPath("gallery_ids")
	c.GetJSON(preview).AssertOK().AssertJSONMissingPath("gallery_ids")
	bob.GetJSON(preview).AssertOK().AssertJSONMissingPath("gallery_ids")
	manager.PatchJSON(fmt.Sprintf("%s/users/%d/moderate", community, uid), map[string]int{"value": 1}).AssertOK()
	bob.GetJSON(preview).AssertOK().AssertJSONMissingPath("gallery_ids")

	alice.DeleteJSON(fmt.Sprintf("/api/attachments/%d", first)).AssertOK()
	alice.PatchJSON(path, map[string]any{"image_ids": []int64{b, a}}).AssertOK().AssertJSONMissingPath("gallery_ids")
	alice.GetJSON(preview).AssertOK().AssertJSONPath("image_ids.0", b).AssertJSONPath("image_ids.1", a).
		AssertJSONCount("gallery_ids", 1).AssertJSONPath(fmt.Sprintf("gallery_ids.%d", a), second)
	alice.DeleteJSON(fmt.Sprintf("/api/attachments/%d", second)).AssertOK()
	alice.GetJSON(preview).AssertOK().AssertJSONCount("image_ids", 2).AssertJSONMissingPath("gallery_ids")
}

func TestForumTopicImages(t *testing.T) {
	c, admin := communityAdmin(t)
	alice, _ := forumUser(c, "alice")
	bob, _ := forumUser(c, "bobby")
	var imageData bytes.Buffer
	if err := png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	file := alice.Upload("/api/attachments", nil, webtest.File{Field: "file", Name: "photo.png", Content: imageData.Bytes()}).AssertOK().JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data
	body := map[string]any{"request_id": "a", "board_id": 1, "image_ids": []int64{file.ID}}
	bob.PostJSON(feed, body).AssertStatus(422)
	topic := alice.PostJSON(feed, body).AssertOK().JSON[models.Topic]()
	ref := topic.ImageIDs.V[0]
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	photo := fmt.Sprintf("%s/attachments/%d", path, ref)
	c.Get(photo).AssertOK().AssertHeader("Cache-Control", "private, no-cache")
	thumb := photo + "?thumb=1"
	tag := c.Get(thumb).AssertOK().AssertHeader("Cache-Control", "private, max-age=300, must-revalidate").AssertHeaderPresent("ETag").Header.Get("ETag")
	reload := c.WithHeader("If-None-Match", tag)
	reload.Get(thumb).AssertStatus(304)
	alice.PatchJSON(path, map[string]string{"title": "海边", "content": fmt.Sprintf("![图](attachment:%d)\n![图](attachment:%d)", ref, file.ID)}).AssertOK().
		AssertJSONPath("content", fmt.Sprintf("![图](attachment:%d)\n![图](attachment:%d)", ref, ref)).AssertJSONCount("image_ids", 1)
	alice.GetJSON(path + "?preview=1").AssertOK().AssertJSONMissingPath("gallery_ids")
	c.AssertDatabaseCount("admin_files", 1)
	alice.PatchJSON(path, map[string]string{"content": "无图"}).AssertOK().AssertJSONCount("image_ids", 0)
	reload.Get(thumb).AssertStatus(404)
	body["request_id"] = "b"
	other := alice.PostJSON(feed, body).AssertOK().JSON[models.Topic]()
	reply := alice.PostJSON(path+"/replies", map[string]any{"request_id": "reply", "image_ids": []int64{file.ID}}).AssertOK().JSON[*models.Reply]()
	destroy := map[string]int{"value": 1}
	admin.PatchJSON(fmt.Sprintf("%s/replies/%d/destroy", community, reply.ID), destroy).AssertOK()
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": reply.ImageIDs.V[0]})
	c.AssertDatabaseHas("admin_attachments", db.Values{"id": other.ImageIDs.V[0]})
	admin.PatchJSON(fmt.Sprintf("%s/topics/%d/destroy", community, other.ID), destroy).AssertOK()
	c.AssertDatabaseMissing("admin_attachments", db.Values{"id": other.ImageIDs.V[0]})
	c.AssertDatabaseHas("admin_attachments", db.Values{"id": file.ID, "scope": "library"})
}

func TestForumTopicVisibility(t *testing.T) {
	c := tests.New(t)
	alice, uid := forumUser(c, "alice")
	bob, bid := forumUser(c, "bobby")
	board := c.GetJSON("/api/bbs/boards").AssertOK().JSON[struct {
		Items []models.Board `json:"items"`
	}]().Items[0]
	post := map[string]any{"board_id": board.ID, "text": "@bobby 来看看。", "request_id": "notice"}
	topic := alice.PostJSON(feed, post).AssertOK().JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	bob.PutJSON(path+"/favorite", nil).AssertOK()
	update := func(table string, id int64, values db.Values) {
		t.Helper()
		if _, err := db.Table(table).WhereEq("id", id).Update(c.Context(), values); err != nil {
			t.Fatal(err)
		}
	}
	update("users", bid, db.Values{"muted_until": topic.CreatedAt + 600})
	bob.PostJSON(path+"/replies", map[string]string{"request_id": "muted", "content": "已禁言"}).AssertStatus(403)
	update("users", bid, db.Values{"muted_until": nil})
	update("bbs_topics", topic.ID, db.Values{"locked_at": topic.CreatedAt})
	bob.PostJSON(path+"/replies", map[string]string{"request_id": "locked", "content": "已锁帖"}).AssertStatus(409)
	c.AssertDatabaseCount("bbs_replies", 0)
	update("bbs_boards", board.ID, db.Values{"status": 2})
	c.GetJSON(path).AssertStatus(404)
	c.GetJSON(path + "/replies").AssertStatus(404)
	c.GetJSON(fmt.Sprintf("%s?user_id=%s", feed, publicUID(c, uid))).AssertOK().AssertJSONPath("total", 0)
	bob.GetJSON("/api/bbs/me/favorites").AssertOK().AssertJSONPath("total", 0)
	bob.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0)
	bob.PutJSON(path+"/like", nil).AssertStatus(404)
}
