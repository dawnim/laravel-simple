package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

func TestForumSource(t *testing.T) {
	c, admin := communityAdmin(t)
	writer, uid := forumUser(c, "alice")
	board := c.GetJSON("/api/bbs/boards").AssertOK().JSON[struct {
		Items []models.Board `json:"items"`
	}]().Items[0]
	moment := writer.PostJSON(feed, map[string]any{"board_id": board.ID, "request_id": "m", "text": "清晨的风 <script>bad()</script>"}).AssertOK().JSON[models.Topic]()
	post := writer.PostJSON(feed, map[string]any{"board_id": board.ID, "request_id": "t", "title": "潮汐笔记", "content": "## 看海\n\n" + strings.Repeat("海", 520) + "\n\n**正文的最后一段**\n\n<script>alert(1)</script>"}).AssertOK().JSON[models.Topic]()
	link := fmt.Sprintf("/t/%d", post.ID)
	path := fmt.Sprintf("%s/%d", feed, post.ID)
	reply := writer.PostJSON(path+"/replies", map[string]string{"content": "这是**回复**", "request_id": "r"}).AssertOK().JSON[models.Reply]()

	c.Get("/").AssertOK().AssertSeeHTML(`href="` + link + `"`).AssertSeeHTML("<h2>潮汐笔记</h2>").AssertSee("清晨的风").AssertDontSeeHTML("<script>bad()").AssertDontSee("正文的最后一段")
	boardPath := fmt.Sprintf("/?board_id=%d", board.ID)
	c.Get(boardPath+"&utm_source=qr").AssertOK().AssertTitle(board.Name+" · 青屿社区").
		AssertLink("canonical", "http://example.com"+boardPath).AssertSee("潮汐笔记")
	c.Get(fmt.Sprintf("/u/%d", uid)).AssertOK().AssertSee("清晨的风").AssertDontSee("@example.com")
	c.Get(fmt.Sprintf("/t/%d", moment.ID)).AssertOK().AssertSeeHTML("清晨的风 &lt;script&gt;bad()&lt;/script&gt;")
	c.Get(link+"?notice=7").AssertOK().AssertTitle("潮汐笔记 · 青屿社区").AssertMeta("og:type", "article").
		AssertLink("canonical", "http://example.com"+link).
		AssertSeeHTML("<strong>正文的最后一段</strong>").AssertSeeHTML("这是<strong>回复</strong>").AssertDontSeeHTML("<script>alert(1)").AssertDontSee("@example.com")
	c.GetJSON(path+"?preview=1").AssertJSONPath("view_count", 0).AssertJSONPath("page_title", "潮汐笔记")
	c.GetJSON(path).AssertJSONPath("view_count", 1)
	writer.PutJSON(path+"/like", nil).AssertOK()
	writer.PutJSON(path+"/favorite", nil).AssertOK()
	stateURL := fmt.Sprintf("/api/bbs/me/reactions?ids[]=%d&ids[]=%d", post.ID, moment.ID)
	c.GetJSON(stateURL).AssertStatus(401)
	writer.GetJSON(stateURL).AssertOK().AssertJSONPath(fmt.Sprintf("%d.liked", post.ID), true)
	writer.Get("/").AssertOK().AssertSeeHTML(`id="forum-data"`).AssertDontSeeHTML(`"liked":true`)
	writer.PostJSON(path+"/views", nil).AssertOK().AssertJSONPath("liked", true).AssertJSONPath("favorited", true)
	c.PostJSON(path+"/views", nil).AssertOK().AssertJSONPath("liked", false)
	c.GetJSON(path+"?preview=1").AssertJSONPath("view_count", 3)
	c.Get("/messages/chat").AssertOK().AssertMeta("robots", "noindex, nofollow").AssertDontSee("潮汐笔记")
	c.Get(fmt.Sprintf("/u/%d?tab=saved", uid)).AssertOK().AssertMeta("robots", "noindex, nofollow").AssertDontSee("清晨的风")
	c.Get("/?keyword=潮汐").AssertOK().AssertMeta("robots", "noindex, follow").AssertSee("潮汐笔记").AssertDontSee("清晨的风")
	hide := map[string]int{"value": 2}
	admin.PatchJSON(fmt.Sprintf("%s/replies/%d/status", community, reply.ID), hide).AssertOK()
	c.Get(link).AssertOK().AssertDontSee("这是")
	admin.PatchJSON(fmt.Sprintf("%s/topics/%d/status", community, post.ID), hide).AssertOK()
	c.Get(link).AssertNotFound().AssertDontSee("潮汐笔记")
	writer.GetJSON(stateURL).AssertOK().AssertJSONMissingPath(fmt.Sprintf("%d.liked", post.ID))
	writer.PostJSON(path+"/views", nil).AssertNotFound()
	c.Get("/").AssertDontSee("潮汐笔记")
	admin.PatchJSON(fmt.Sprintf("%s/boards/%d", community, board.ID), map[string]int{"status": 2}).AssertOK()
	c.Get(boardPath).AssertNotFound()
	c.GetJSON(feed).AssertOK().AssertJSONPath("total", 0)
	c.GetJSON(feed+fmt.Sprintf("?board_id=%d", board.ID)).AssertOK().AssertJSONPath("total", 0)
	c.Get("/").AssertOK().AssertDontSee("清晨的风")
	c.Get(fmt.Sprintf("/t/%d", moment.ID)).AssertNotFound().AssertDontSee("清晨的风")
}

func TestForumRenderedAttachments(t *testing.T) {
	html, err := actions.RenderPost("![海边](attachment:42)\n\n`attachment:42`\n\n[危险](javascript:alert(1))", 123)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `src="/api/bbs/topics/123/attachments/42"`) || !strings.Contains(string(html), "<code>attachment:42</code>") || strings.Contains(string(html), "javascript:") {
		t.Fatalf("unexpected Markdown %s", html)
	}
}

func TestForumActivityOrder(t *testing.T) {
	c, _ := communityAdmin(t)
	writer, _ := forumUser(c, "writer")
	for i, text := range []string{"置顶", "刚回复", "刚发布"} {
		post := writer.PostJSON(feed, map[string]any{"board_id": 1, "request_id": text, "text": text}).AssertOK().JSON[models.Topic]()
		attrs := db.Values{"created_at": 100 + i}
		switch i {
		case 0:
			attrs["pinned_at"] = 111
		case 1:
			attrs["last_reply_at"] = 110
		}
		if _, err := db.Table("bbs_topics").WhereEq("id", post.ID).Update(c.Context(), attrs); err != nil {
			t.Fatal(err)
		}
	}
	c.GetJSON(feed).AssertOK().AssertJSONPath("items.0.text", "置顶").AssertJSONPath("items.1.text", "刚回复").AssertJSONPath("items.2.text", "刚发布")
	c.GetJSON(feed+"?sort=latest").AssertOK().AssertJSONPath("items.0.text", "置顶").AssertJSONPath("items.1.text", "刚发布")
	c.Get("/").AssertOK().AssertSeeInOrder("置顶", "刚回复", "刚发布")
}
