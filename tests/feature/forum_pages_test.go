package feature_test

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skip2/go-qrcode"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestForumDownload(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":         "https://forum.example.com/",
		"BBS_IOS_URL":     "https://apps.apple.com/app/id1234",
		"BBS_ANDROID_URL": "/releases/forum.apk",
	}))
	const links = `<meta name="bbs-download" data-ios="https://apps.apple.com/app/id1234" data-android="/releases/forum.apk">`
	c.Get("/").AssertOK().AssertSeeHTML(links).AssertSeeHTML(`href="/download"`)
	c.Get("/settings").AssertOK().AssertSeeHTML(links)
	c.Get("/download?ref=qr&board_id=3&page=2").AssertOK().AssertSeeHTML(links).
		AssertTitle("App · 青屿社区").AssertLink("canonical", "http://example.com/download").
		AssertMeta("description", "记录生活里的小事，和有趣的人聊聊。").AssertMetaMissing("robots").
		AssertSeeHTML("<h1>把青屿装进口袋</h1>").AssertSeeHTML(`src="/download/qr"`).AssertSeeHTML(`class="phones"`).
		AssertSeeHTML(`href="https://apps.apple.com/app/id1234"`).AssertSeeHTML(`href="/releases/forum.apk"`).
		AssertDontSeeHTML(`id="forum-data"`)

	qr := c.Get("/download/qr?url=https://other.example").AssertOK().AssertHeader("Content-Type", "image/png")
	img, err := png.Decode(strings.NewReader(qr.Body))
	if err != nil {
		t.Fatal(err)
	}
	code, err := qrcode.New("https://forum.example.com/download", qrcode.Highest)
	if err != nil {
		t.Fatal(err)
	}
	bits := code.Bitmap()
	size, mid := img.Bounds().Dx()/len(bits), len(bits)/2
	branded := false
	for y, row := range bits {
		for x, black := range row {
			r, g, b, _ := img.At(x*size+size/2, y*size+size/2).RGBA()
			if x >= mid-3 && x <= mid+3 && y >= mid-3 && y <= mid+3 {
				branded = branded || r != g || g != b
			} else if (r == 0) != black {
				t.Fatalf("unexpected QR module at (%d, %d)", x, y)
			}
		}
	}
	if !branded {
		t.Fatal("missing island icon")
	}
}

func TestForumDownloadRejectsUnsafeLinks(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"BBS_IOS_URL": "javascript:alert(1)", "BBS_ANDROID_URL": "//other.example/app.apk",
	}))
	c.Get("/download").AssertOK().AssertDontSeeHTML(`name="bbs-download"`).
		AssertDontSee("other.example").AssertDontSee("javascript:alert")
}

func TestAppUpdate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APP_BASE_PATH", root)
	t.Setenv("BBS_ANDROID_URL", "/downloads/forum.apk")
	t.Setenv("BBS_IOS_URL", "https://apps.apple.com/app/id1234")
	c, admin := communityAdmin(t)
	const path, settings = "/api/bbs/app-update", "/admin/settings/options"
	c.GetJSON(path).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("enabled", true).AssertJSONMissingPath("force").AssertJSONMissingPath("bundle").
		AssertJSONPath("android_url", "/downloads/forum.apk").AssertJSONPath("ios_url", "https://apps.apple.com/app/id1234")
	dir := filepath.Join(root, "public", "updates")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"manifest.json": `{"version":"1.0.8"}`, "1.0.8.zip": "bundle"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	c.Get("/updates/1.0.8.zip").AssertOK().AssertSee("bundle")
	c.GetJSON(path).AssertOK().AssertJSONPath("bundle.version", "1.0.8")

	update := map[string]any{"values": map[string]any{
		"app_update.enabled":        false,
		"app_update.android_latest": "1.1.0", "app_update.ios_latest": "1.0.9",
		"app_update.android_min": "1.0.7", "app_update.ios_min": "1.0.6",
	}}
	c.PutJSON(settings, update).AssertStatus(401)
	admin.PutJSON(settings, update).AssertOK()
	c.GetJSON(path).AssertOK().AssertJSONPath("enabled", false).
		AssertJSONPath("android_latest", "1.1.0").AssertJSONPath("ios_latest", "1.0.9").
		AssertJSONPath("android_min", "1.0.7").AssertJSONPath("ios_min", "1.0.6").AssertJSONMissingPath("bundle")
	admin.PutJSON(settings, map[string]any{"values": map[string]bool{"app_update.enabled": true}}).AssertOK()
	c.GetJSON(path).AssertOK().AssertJSONPath("bundle.version", "1.0.8").AssertJSONPath("android_latest", "1.1.0")
}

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
	reply := writer.PostJSON(path+"/replies", map[string]string{"content": "这是**回复**", "request_id": "r"}).AssertOK().JSON[*models.Reply]()

	c.Get("/").AssertOK().AssertLink("manifest", "/pwa/manifest.json").
		AssertMeta("og:locale", "zh_CN").
		AssertLink("icon", "/pwa/island.svg").AssertLink("icon", "/favicon.ico").
		AssertSeeHTML(`href="` + link + `"`).AssertSeeHTML("<h2>潮汐笔记</h2>").
		AssertSeeHTML(`<div class="excerpt"><p class="plain">看海`).
		AssertSeeHTML(`<div class="excerpt"><p class="plain">清晨的风`).AssertDontSeeHTML("<script>bad()").AssertDontSee("正文的最后一段")
	boardPath := fmt.Sprintf("/?board_id=%d", board.ID)
	c.Get(boardPath+"&page=1&utm_source=qr").AssertOK().AssertTitle(board.Name+" · 青屿社区").
		AssertLink("canonical", "http://example.com"+boardPath).AssertSee("潮汐笔记").
		AssertSeeHTML(`class="page-bar source-bar"`).AssertDontSeeHTML(`class="bottom-nav skeleton"`)
	c.Get("/?tab=boards").AssertOK().AssertSeeHTML(`class="stack browse"`).AssertSeeHTML(`class="panel intro"`).AssertSeeHTML(`viewBox="0 0 320 106"`)
	c.Get(fmt.Sprintf("/u/%s", publicUID(c, uid))).AssertOK().AssertSee("清晨的风").AssertDontSee("@example.com").
		AssertSeeHTML(`class="panel row profile"`).AssertSeeHTML(`id="bay-air"`).
		AssertDontSeeHTML(`class="panel row invite"`).AssertDontSeeHTML(`class="row strips"`)
	c.Get(fmt.Sprintf("/t/%d", moment.ID)).AssertOK().AssertDontSeeHTML(`class="excerpt"`).AssertSeeHTML("清晨的风 &lt;script&gt;bad()&lt;/script&gt;")
	c.Get(link+"?notice=7&keyword=test&board_id=2&page=1").AssertOK().AssertTitle("潮汐笔记 · 青屿社区").
		AssertSeeHTML(`class="round page-back" href="`+boardPath+`"`).AssertSeeHTML(`<h3>`+board.Name+`</h3>`).
		AssertMetaMissing("robots").AssertMeta("og:type", "article").
		AssertMeta("article:section", board.Name).AssertMeta("twitter:card", "summary").
		AssertSeeHTML(`itemtype="https://schema.org/DiscussionForumPosting"`).AssertSeeHTML(`itemprop="datePublished"`).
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
	writer.PostJSON(path+"/views", nil).AssertOK().AssertJSONPath("liked", true).AssertJSONPath("favorited", true).AssertJSONPath("view_count", 2)
	c.PostJSON(path+"/views", nil).AssertOK().AssertJSONPath("liked", false).AssertJSONPath("view_count", 3)
	c.GetJSON(path+"?preview=1").AssertJSONPath("view_count", 3)
	c.GetJSON(feed+"?keyword=潮汐").AssertJSONPath("items.0.view_count", 3)
	c.Get(link).AssertOK().AssertSee("阅读量 3")
	admin.GetJSON(community+"/topics?keyword=潮汐").AssertOK().AssertJSONPath("data.items.0.view_count", 3)
	for private, skeleton := range map[string]string{
		"/messages/chat":          "panel inbox",
		"/messages/chat?to=2":     "panel inbox selected",
		"/messages/lobby":         "panel inbox selected",
		"/messages/announcements": "panel inbox selected",
		"/settings":               "panel stack settings skeleton",
		"/settings/bills":         "panel stack settings skeleton",
		"/compose":                "panel write stack skeleton",
		"/compose?mode=article":   "panel write stack skeleton article",
		fmt.Sprintf("/u/%s?tab=saved", publicUID(c, uid)):   "panel row profile skeleton",
		fmt.Sprintf("/u/%s?tab=replies", publicUID(c, uid)): "panel row profile skeleton",
	} {
		writer.Get(private).AssertOK().AssertMeta("robots", "noindex, nofollow").
			AssertSeeHTML(`class="`+skeleton+`"`).AssertSeeHTML(`role="status"`).
			AssertHeader("Cache-Control", "private, no-store").AssertDontSeeHTML(`id="forum-data"`).
			AssertDontSee("潮汐笔记").AssertDontSee("清晨的风")
	}
	c.Get("/?keyword=潮汐").AssertOK().AssertMeta("robots", "noindex, follow").AssertSee("潮汐笔记").AssertDontSee("清晨的风").
		AssertDontSeeHTML(`class="panel row invite"`)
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

func TestForumPaginationLinks(t *testing.T) {
	c, _ := communityAdmin(t)
	_, uid := forumUser(c, "alice")
	var topicID int64
	for n := range 21 {
		text := fmt.Sprint(n)
		topic := models.Topic{BoardID: 1, UserID: uid, RequestID: text, Text: text, Status: 1}
		if err := model.Create(c.Context(), &topic); err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			topicID = topic.ID
		}
		reply := models.Reply{TopicID: topicID, UserID: uid, RequestID: text, Content: text, Status: 1}
		if err := model.Create(c.Context(), &reply); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"/?board_id=1&", fmt.Sprintf("/t/%d?", topicID)} {
		c.Get(path+"page=1").AssertOK().AssertLink("next", "http://example.com"+path+"page=2")
		c.Get(path+"page=2&ref=nav").AssertOK().AssertLink("canonical", "http://example.com"+path+"page=2").
			AssertLink("prev", "http://example.com"+path+"page=1")
		c.Get(path + "page=3").AssertNotFound()
	}
}

func TestForumRenderedAttachments(t *testing.T) {
	html, err := actions.RenderPost("![海边](attachment:42)\n\n`attachment:42`\n\n[危险](javascript:alert(1))", "topics", 123)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), `src="/api/bbs/topics/123/attachments/42"`) || !strings.Contains(string(html), "<code>attachment:42</code>") || strings.Contains(string(html), "javascript:") {
		t.Fatalf("unexpected Markdown %s", html)
	}
}

func TestForumLocale(t *testing.T) {
	c, admin := communityAdmin(t)
	writer, uid := forumUser(c, "alice")
	board := admin.PostJSON(community+"/boards", map[string]string{"name": "消息"}).AssertOK().JSON[struct {
		Data models.Board `json:"data"`
	}]().Data
	post := writer.PostJSON(feed, map[string]any{
		"board_id": board.ID, "request_id": "locale", "title": "个人设置", "content": "## 青屿社区",
	}).AssertOK().JSON[models.Topic]()

	c.WithHeader("Accept-Language", "en").Get("/").AssertOK().AssertSeeHTML(`<html lang="zh-CN">`).AssertTitle("全部主题 · 青屿社区")
	c.SetCookie("bbs_locale", "en-US")
	c.Get("/").AssertOK().AssertSeeHTML(`<html lang="en-US">`).AssertTitle("All topics · TealIsle Community").
		AssertMeta("og:site_name", "TealIsle Community").AssertSeeHTML(">General discussion</a>").AssertSeeHTML(">消息</a>").
		AssertSeeHTML("<h2>个人设置</h2>").AssertSeeHTML(`aria-label="Pagination"`)
	c.Get("/?board_id=1").AssertOK().AssertTitle("General discussion · TealIsle Community").AssertMeta("description", "Share ideas and experiences")
	c.Get(fmt.Sprintf("/?board_id=%d", board.ID)).AssertOK().AssertTitle("消息 · TealIsle Community")
	c.Get(fmt.Sprintf("/u/%s", publicUID(c, uid))).AssertOK().AssertTitle("Topics by alice · TealIsle Community")
	c.Get("/?keyword=个人设置").AssertOK().AssertTitle("Search results for “个人设置” · TealIsle Community")
	c.Get(fmt.Sprintf("/t/%d", post.ID)).AssertOK().AssertTitle("个人设置 · TealIsle Community").
		AssertSeeHTML("<h1>个人设置</h1>").AssertSeeHTML("<h2>青屿社区</h2>").AssertSeeHTML(">Replies · 0</h2>")
	c.Get("/messages/chat").AssertOK().AssertTitle("Messages · TealIsle Community").AssertMeta("robots", "noindex, nofollow")
	c.Get(fmt.Sprintf("/u/%s?tab=saved", publicUID(c, uid))).AssertOK().AssertTitle("Profile · TealIsle Community").AssertMeta("robots", "noindex, nofollow")
	c.Get("/admin/").AssertOK().AssertTitle("青屿Admin")
	for i, summary := range []string{"1 photo", "2 photos"} {
		images := models.Topic{BoardID: board.ID, UserID: uid, Status: 1, RequestID: summary, ImageIDs: db.NewJSON([]int64{1, 2}[:i+1])}
		if err := model.Create(c.Context(), &images); err != nil {
			t.Fatal(err)
		}
		c.Get("/").AssertOK().AssertSeeHTML("<p>Shared " + summary + "</p>")
		c.Get(fmt.Sprintf("/t/%d", images.ID)).AssertOK().AssertTitle("alice shared " + summary + " · TealIsle Community").
			AssertSeeHTML("<h1>Post by alice</h1>").AssertSeeHTML(`alt="Post image"`)
	}
	c.SetCookie("bbs_locale", "invalid")
	c.Get("/").AssertOK().AssertTitle("全部主题 · 青屿社区")
}

func TestForumGallerySource(t *testing.T) {
	c, _ := communityAdmin(t)
	_, uid := forumUser(c, "anna")
	ids := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9}
	for n := 1; n <= len(ids); n++ {
		post := models.Topic{BoardID: 1, UserID: uid, Status: 1, RequestID: fmt.Sprint(n), ImageIDs: db.NewJSON(ids[:n])}
		if err := model.Create(c.Context(), &post); err != nil {
			t.Fatal(err)
		}
		url := fmt.Sprintf("/api/bbs/topics/%d/attachments/", post.ID)
		c.Get(fmt.Sprintf("/t/%d", post.ID)).AssertOK().AssertMeta("og:image", "http://example.com"+url+"1").
			AssertMeta("twitter:card", "summary_large_image").AssertSeeHTML(fmt.Sprintf("tiles-%d", n)).
			AssertSeeHTML(fmt.Sprintf(`src="%s%d?thumb=1"`, url, n))
	}
	feed, _, _ := strings.Cut(c.Get("/").AssertOK().Body, `id="forum-data"`)
	if n := strings.Count(feed, `?thumb=1"`); n != 45 {
		t.Fatalf("expected 45 thumbnails in server-rendered feed, got %d", n)
	}
}

func TestForumMethodOverride(t *testing.T) {
	c, _ := communityAdmin(t)
	writer, _ := forumUser(c, "alice")
	topic := writer.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "post", "title": "海", "content": "潮起"}).AssertOK().JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	reply := writer.PostJSON(path+"/replies", map[string]string{"request_id": "reply", "content": "风起"}).AssertOK().JSON[*models.Reply]()

	client := writer.WithHeader("X-HTTP-Method-Override", "PATCH")
	client.PostJSON(path, map[string]string{"title": "海边"}).AssertOK().AssertJSONPath("title", "海边")
	client.PostJSON(fmt.Sprintf("/api/bbs/replies/%d", reply.ID), map[string]string{"content": "风停"}).AssertOK().AssertJSONPath("content", "风停")
	client.PostJSON("/api/bbs/me", map[string]string{"name": "林也"}).AssertOK().AssertJSONPath("name", "林也")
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

func TestForumFooter(t *testing.T) {
	c, admin := communityAdmin(t)
	const path = "/api/bbs/footer"
	c.Get("/").AssertOK().
		AssertSeeHTML(`href="https://github.com/dawnim/laravel-simple"`).AssertSeeHTML(`aria-label="项目源码"`).
		AssertSeeHTML(`href="https://docs.tealisle.com/"`).AssertSeeHTML(`aria-label="使用文档"`)
	c.GetJSON(path).AssertOK().AssertJSONCount("links", 2).AssertJSONMissingPath("records")
	settings := map[string]any{
		"title": "管理中心", "captcha": true, "copyright": "青屿工作室", "icp": "京ICP备12345678号",
		"police": "京公网安备 12345678901234 号", "docs_url": "https://example.org/docs",
	}
	admin.PutJSON("/admin/settings", settings).AssertOK()
	c.GetJSON(path).AssertOK().AssertJSONPath("links.1.url", settings["docs_url"]).
		AssertJSONPath("records.0.label", settings["icp"]).AssertJSONMissingPath("captcha").AssertJSONMissingPath("title")
	c.Get("/").AssertOK().AssertSee("青屿工作室").AssertSeeHTML(`href="https://beian.miit.gov.cn/"`).
		AssertSeeHTML(`href="https://beian.mps.gov.cn/#/query/webSearch?code=12345678901234"`)
	settings["hide_project_links"] = true
	admin.PutJSON("/admin/settings", settings).AssertOK()
	c.Get("/").AssertOK().AssertDontSee("https://example.org/docs").AssertSee("京ICP备12345678号")
	c.GetJSON(path).AssertOK().AssertJSONMissingPath("links")
}
