package forum

import (
	"cmp"
	"fmt"
	"html/template"
	"net/url"
	"slices"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/head"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/boards"
	"app/handlers/forumusers"
	"app/handlers/replies"
	"app/handlers/topics"
	"app/models"
)

type Page struct {
	Title       string                       `json:"-"`
	Boards      []models.Board               `json:"boards,omitempty"`
	Profile     *models.Profile              `json:"profile,omitempty"`
	Topics      *handlers.Page[topics.Item]  `json:"topics,omitempty"`
	Topic       *topics.Item                 `json:"topic,omitempty"`
	Replies     *handlers.Page[replies.Item] `json:"replies,omitempty"`
	Body        template.HTML                `json:"-"`
	ReplyBodies []template.HTML              `json:"-"`
	Pages       head.Paginator               `json:"-"`
}

func Index(r *web.Request) *web.Response {
	params := r.URL.Query()
	if tab := params.Get("tab"); r.PathValue("user") != "" && (tab == "saved" || tab == "replies") {
		head.Merge(r, head.Head{Title: "个人主页", Robots: "noindex, nofollow"})
		return web.View("forum", nil)
	}
	f, err := r.Query[topics.Filters]()
	if err != nil {
		return web.Abort(404)
	}
	sections, err := boards.Active(r)
	if err != nil {
		return web.Fail(err)
	}
	page := Page{Title: "全部主题", Boards: sections}
	meta := head.Head{Type: "website", Description: "记录生活里的小事，和有趣的人聊聊。"}
	if params.Has("board_id") {
		i := slices.IndexFunc(sections, func(b models.Board) bool { return b.ID == f.BoardID })
		if i < 0 {
			return web.Abort(404)
		}
		page.Title = sections[i].Name
		meta.Description = cmp.Or(sections[i].Description, page.Title)
	}
	f.UserID = 0
	if id := r.PathValue("user"); id != "" {
		user, err := forumusers.Profile(r, id)
		if err != nil {
			return web.Fail(err)
		}
		page.Profile = &user
		f.UserID = user.ID
		page.Title = user.Name + "发布的主题"
		meta.Description = page.Title
	}
	if f.Keyword != "" {
		page.Title = "搜索「" + f.Keyword + "」"
		meta.Robots = "noindex, follow"
	}
	rows, err := topics.Feed(r, f, sections).Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if rows.CurrentPage() > rows.LastPage() {
		return web.Abort(404)
	}
	page.Pages = rows.Appends(url.Values{"board_id": {params.Get("board_id")}, "keyword": {f.Keyword}, "sort": {f.Sort}})
	page.Topics, err = topics.Page(r, rows, sections)
	if err != nil {
		return web.Fail(err)
	}
	meta.Title = page.Title
	meta.Canonical = head.CurrentURL("board_id", "page")
	head.Merge(r, head.Paginated(page.Pages))
	head.Merge(r, meta)
	return web.View("forum", page)
}

func Show(r *web.Request) *web.Response {
	topic, err := models.VisibleTopics().FromRoute(r, "id")
	if err != nil {
		return web.Fail(err)
	}
	item, err := topics.Detail(r, topic)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := replies.Thread(topic.ID).OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if rows.CurrentPage() > rows.LastPage() {
		return web.Abort(404)
	}
	page := Page{Title: item.BoardName, Topic: item, Pages: rows}
	page.Replies, err = replies.Page(r, rows, topic)
	if err != nil {
		return web.Fail(err)
	}
	page.ReplyBodies = make([]template.HTML, len(page.Replies.Items))
	for i, reply := range page.Replies.Items {
		if reply.DeletedAt != nil {
			continue
		}
		page.ReplyBodies[i], err = actions.RenderPost(reply.Content, 0)
		if err != nil {
			return web.Fail(err)
		}
	}
	if topic.Title != nil {
		page.Body, err = actions.RenderPost(item.Content, topic.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	title := item.PageTitle
	meta := head.Head{Title: title, Description: str.Limit(cmp.Or(str.Squish(topic.Text), title), 150), Type: "article"}
	if len(topic.ImageIDs.V) > 0 {
		meta.Images = []head.Image{{URL: fmt.Sprintf("/api/bbs/topics/%d/attachments/%d", topic.ID, topic.ImageIDs.V[0]), Alt: title}}
	}
	head.Merge(r, head.Paginated(rows))
	head.Merge(r, meta)
	return web.View("forum", page)
}
