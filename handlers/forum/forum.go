package forum

import (
	"cmp"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/head"
	"go.laravel.com/lang"
	"go.laravel.com/str"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/boards"
	"app/handlers/forumusers"
	"app/handlers/replies"
	"app/handlers/topics"
	translations "app/lang"
	"app/models"
	"app/resources"
	"app/services"
)

type Page struct {
	Loading      string                       `json:"-"`
	Browse       bool                         `json:"-"`
	Search       bool                         `json:"-"`
	BoardID      int64                        `json:"-"`
	Download     bool                         `json:"-"`
	Announcement *models.Announcement         `json:"announcement,omitempty"`
	Title        string                       `json:"-"`
	Boards       []models.Board               `json:"boards,omitempty"`
	Profile      *models.Profile              `json:"profile,omitempty"`
	Topics       *handlers.Page[topics.Item]  `json:"topics,omitempty"`
	Topic        *topics.Item                 `json:"topic,omitempty"`
	PublishedAt  string                       `json:"-"`
	Replies      *handlers.Page[replies.Item] `json:"replies,omitempty"`
	Body         template.HTML                `json:"-"`
	ReplyBodies  []template.HTML              `json:"-"`
	Pages        head.Paginator               `json:"-"`
}

func Localize(r *web.Request, next web.Next) *web.Response {
	locale := "zh_CN"
	if cookie, err := r.Cookie("bbs_locale"); err == nil {
		code := strings.ReplaceAll(cookie.Value, "-", "_")
		if _, err := fs.Stat(translations.Files, code+".json"); err == nil {
			locale = code
		}
	}
	r = r.WithContext(lang.WithLocale(r, locale))
	info, err := siteFooter(r)
	if err != nil {
		return web.Fail(err)
	}
	r = view.Share(r, "footer", info)
	r = view.Share(r, "palettes", resources.Palettes)
	r = view.Share(r, "intro", resources.Intro)
	r = view.Share(r, "bay", resources.Bay)
	if links := services.From(r).Downloads; links.IOS != "" || links.Android != "" {
		r = view.Share(r, "downloads", links)
	}
	site := lang.Get(r, "青屿社区")
	head.Merge(r, head.Head{TitleTemplate: "%s · " + site, SiteName: site, Meta: map[string]string{"og:locale": locale}})
	return next(r).WithHeader("Vary", "Cookie")
}

func Private(title, layout string) web.Handler {
	return func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Title: lang.Get(r, title), Robots: "noindex, nofollow"})
		page := Page{Loading: layout}
		if layout == "messages" && r.PathValue("chat") == "chat" && r.URL.Query().Get("to") == "" {
			page.Loading = "channels"
		}
		if layout == "compose" && r.URL.Query().Get("mode") == "article" {
			page.Loading = "article"
		}
		return web.View("forum", page).WithHeader("Cache-Control", "private, no-store")
	}
}

func boardName(r *web.Request, name string) string {
	if name == "综合讨论" {
		return lang.Get(r, name)
	}
	return name
}

func Index(r *web.Request) *web.Response {
	params := r.URL.Query()
	if tab := params.Get("tab"); r.PathValue("user") != "" && (tab == "saved" || tab == "replies") {
		return Private("个人主页", "profile")(r)
	}
	f, err := r.Query[topics.Filters]()
	if err != nil {
		return web.Abort(404)
	}
	sections, err := boards.Active(r)
	if err != nil {
		return web.Fail(err)
	}
	page := Page{
		Title: lang.Get(r, "全部主题"), Boards: sections,
		Browse: params.Get("tab") == "boards" && r.PathValue("user") == "",
		Search: f.Keyword != "", BoardID: f.BoardID,
	}
	meta := head.Head{Type: "website", Description: lang.Get(r, "记录生活里的小事，和有趣的人聊聊。")}
	if params.Has("board_id") {
		i := slices.IndexFunc(sections, func(b models.Board) bool { return b.ID == f.BoardID })
		if i < 0 {
			return web.Abort(404)
		}
		page.Title = boardName(r, sections[i].Name)
		meta.Description = cmp.Or(sections[i].Description, page.Title)
		if meta.Description == "分享想法，交流见闻" {
			meta.Description = lang.Get(r, meta.Description)
		}
	}
	f.UserID = ""
	if id := r.PathValue("user"); id != "" {
		user, err := forumusers.Profile(r, id)
		if err != nil {
			return web.Fail(err)
		}
		page.Profile = &user
		f.UserID = user.UniqueID
		page.Title = lang.Get(r, ":name发布的主题", "name", user.Name)
		meta.Description = page.Title
	}
	if page.Search {
		page.Title = lang.Get(r, "搜索「:keyword」", "keyword", f.Keyword)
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
	meta.Canonical = head.CurrentURL("board_id")
	if rows.CurrentPage() > 1 {
		meta.Canonical = head.CurrentURL("board_id", "page")
	}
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
	page := Page{
		Title: boardName(r, item.BoardName), Topic: item, Pages: rows,
		PublishedAt: time.Unix(topic.CreatedAt, 0).UTC().Format(time.RFC3339),
	}
	page.Replies, err = replies.Page(r, rows, topic)
	if err != nil {
		return web.Fail(err)
	}
	page.ReplyBodies = make([]template.HTML, len(page.Replies.Items))
	for i, reply := range page.Replies.Items {
		if reply.DeletedAt != nil {
			continue
		}
		page.ReplyBodies[i], err = actions.RenderPost(reply.Content, "replies", reply.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	if topic.Title != nil {
		page.Body, err = actions.RenderPost(item.Content, "topics", topic.ID)
		if err != nil {
			return web.Fail(err)
		}
	}
	title := item.PageTitle
	meta := head.Head{
		Title: title, Description: str.Limit(cmp.Or(str.Squish(topic.Text), title), 150),
		Type: "article", TwitterCard: "summary",
		Meta: map[string]string{
			"article:section":        page.Title,
			"article:published_time": page.PublishedAt,
			"article:modified_time":  time.Unix(topic.UpdatedAt, 0).UTC().Format(time.RFC3339),
		},
	}
	if len(topic.ImageIDs.V) > 0 {
		meta.TwitterCard = "summary_large_image"
		meta.Images = []head.Image{{URL: fmt.Sprintf("/api/bbs/topics/%d/attachments/%d", topic.ID, topic.ImageIDs.V[0]), Alt: title}}
	}
	if rows.CurrentPage() == 1 {
		meta.Canonical = head.CurrentURL()
	}
	head.Merge(r, head.Paginated(rows))
	head.Merge(r, meta)
	return web.View("forum", page)
}
