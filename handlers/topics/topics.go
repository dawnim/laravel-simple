package topics

import (
	"cmp"
	"context"
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/boards"
	"app/models"
)

type Filters struct {
	BoardID int64  `json:"board_id"`
	UserID  string `json:"user_id"`
	Sort    string `json:"sort"`
	Keyword string `json:"keyword"`
	PerPage int    `json:"per_page"`
}

type Item struct {
	models.Topic
	Author     models.Profile  `json:"author"`
	BoardName  string          `json:"board_name"`
	BoardIcon  string          `json:"board_icon"`
	Content    string          `json:"content,omitempty"`
	PageTitle  string          `json:"page_title,omitempty"`
	GalleryIDs map[int64]int64 `json:"gallery_ids,omitempty"`
	Interaction
	Mentions map[string]models.Profile `json:"mentions"`
}

type Interaction struct {
	Liked     bool `json:"liked"`
	Favorited bool `json:"favorited"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	sections, err := boards.Active(r)
	if err != nil {
		return web.Fail(err)
	}
	return list(r, Feed(r, f, sections), f.PerPage, sections)
}

func Feed(ctx context.Context, f Filters, sections []models.Board) *model.Builder[models.Topic] {
	q := models.PublishedTopics().WhereIn("board_id", model.Keys(sections)).
		WhereEqIf(f.BoardID != 0, "board_id", f.BoardID)
	if f.UserID != "" {
		q = q.WhereIn("user_id", db.Table("users").Select("id").WhereEq("unique_id", f.UserID))
	}
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		posts := db.Table("bbs_posts").Select("topic_id").WhereLike("content", pattern, false)
		q = q.WhereGroup(func(q *model.Builder[models.Topic]) *model.Builder[models.Topic] {
			return q.WhereIn("id", posts).OrWhereLike("title", pattern, false).OrWhereLike("text", pattern, false)
		})
	}
	if db.From(ctx).Dialect() == db.Postgres {
		q = q.OrderByRaw("pinned_at desc nulls last")
	} else {
		q = q.OrderByDesc("pinned_at")
	}
	switch f.Sort {
	case "latest":
		q = q.OrderByDesc("created_at")
	case "hot":
		q = q.WhereGe("created_at", date.Now(ctx).AddDate(0, 0, -7).Unix()).OrderByDesc("reply_count").OrderByDesc("like_count")
	default:
		q = q.OrderByRaw("active_at desc")
	}
	return q.OrderByDesc("id")
}

func Favorites(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := models.VisibleTopics().
		Join("bbs_topic_users", "bbs_topic_users.topic_id", "=", "bbs_topics.id").
		WhereEq("bbs_topic_users.user_id", models.CurrentUser(r).ID).WhereNotNull("bbs_topic_users.favorited_at").
		OrderByDesc("bbs_topic_users.favorited_at").OrderByDesc("bbs_topics.id")
	return list(r, q, f.PerPage, nil)
}

func list(r *web.Request, q *model.Builder[models.Topic], size int, sections []models.Board) *web.Response {
	if size <= 0 {
		size = 20
	}
	rows, err := q.Paginate(r, r.Page(min(size, 100)))
	if err != nil {
		return web.Fail(err)
	}
	page, err := Page(r, rows, sections)
	if err != nil {
		return web.Fail(err)
	}
	states, err := interactions(r, model.Keys(rows.Items()))
	if err != nil {
		return web.Fail(err)
	}
	for i, item := range page.Items {
		page.Items[i].Interaction = states[item.ID]
	}
	return web.JSON(page)
}

func Page(ctx context.Context, rows *pagination.Paginator[models.Topic], sections []models.Board) (*handlers.Page[Item], error) {
	items, err := present(ctx, rows.Items(), sections, "")
	return &handlers.Page[Item]{Items: items, Page: rows.CurrentPage(), PerPage: rows.PerPage(), Total: rows.Total()}, err
}

func Show(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	var ctx context.Context = r
	query := r.URL.Query()
	if !query.Has("preview") {
		if err := recordView(r, id); err != nil {
			return web.Fail(err)
		}
		ctx = db.Writer(r)
	}
	topic, err := models.VisibleTopics().Find(ctx, id)
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, topic, query.Get("preview") == "1")
}

func respond(r *web.Request, topic models.Topic, preview bool) *web.Response {
	item, err := Detail(r, topic)
	if err != nil {
		return web.Fail(err)
	}
	states, err := interactions(r, []int64{topic.ID})
	if err != nil {
		return web.Fail(err)
	}
	item.Interaction = states[topic.ID]
	user := models.CurrentUser(r)
	if !preview || topic.Title != nil || len(topic.ImageIDs.V) == 0 || user == nil || user.ID != topic.UserID {
		return web.JSON(item)
	}

	// 发布时图片生成独立引用，只有作者编辑动态时才关联回自己的图库。
	gallery := services.Library("user", user.ID).Select("id", "file_id")
	rows, err := db.Table("admin_attachments as a").
		JoinSub(gallery, "g", "g.file_id", "=", "a.file_id").
		WhereIn("a.id", topic.ImageIDs.V).Select("a.id", "g.id as gallery_id").
		Get[struct{ ID, GalleryID int64 }](r)
	if err != nil {
		return web.Fail(err)
	}
	item.GalleryIDs = make(map[int64]int64, len(rows))
	for _, row := range rows {
		item.GalleryIDs[row.ID] = row.GalleryID
	}
	return web.JSON(item).WithHeader("Cache-Control", "private, no-store")
}

func Detail(ctx context.Context, topic models.Topic) (*Item, error) {
	var content string
	if topic.Title != nil {
		var err error
		content, err = db.Table("bbs_posts").WhereEq("topic_id", topic.ID).Value[string](ctx, "content")
		if err != nil {
			return nil, err
		}
	}
	items, err := present(ctx, []models.Topic{topic}, nil, content)
	if err != nil {
		return nil, err
	}
	item := &items[0]
	switch {
	case topic.Title != nil:
		item.PageTitle = *topic.Title
	case topic.Text != "":
		item.PageTitle = str.Limit(str.Squish(topic.Text), 48)
	case len(topic.ImageIDs.V) == 1:
		item.PageTitle = lang.Get(ctx, ":name分享了 1 张照片", "name", item.Author.Name)
	default:
		item.PageTitle = lang.Get(ctx, ":name分享了 :n 张照片", "name", item.Author.Name, "n", len(topic.ImageIDs.V))
	}
	return item, nil
}

func present(ctx context.Context, rows []models.Topic, sections []models.Board, content string) ([]Item, error) {
	items := make([]Item, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	authors := make([]int64, len(rows))
	names := make([][]string, len(rows))
	for i, row := range rows {
		authors[i] = row.UserID
		names[i] = actions.Mentions(cmp.Or(content, row.Text))
	}
	mentions, err := actions.MentionProfiles(ctx, names)
	if err != nil {
		return nil, err
	}
	users, err := actions.Users(ctx, authors)
	if err != nil {
		return nil, err
	}
	if sections == nil {
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.BoardID
		}
		sections, err = model.Query[models.Board]().FindMany(ctx, ids)
		if err != nil {
			return nil, err
		}
	}
	byID := make(map[int64]models.Board, len(sections))
	for _, board := range sections {
		byID[board.ID] = board
	}
	for i, row := range rows {
		board := byID[row.BoardID]
		items[i] = Item{Topic: row, Author: users[row.UserID], BoardName: board.Name, BoardIcon: board.Icon, Content: content, Mentions: mentions[i]}
	}
	return items, nil
}

// SSR 只提供公开内容。登录后批量补齐当前用户的点赞与收藏。
func Interactions(r *web.Request) *web.Response {
	f, err := r.Query[struct {
		IDs []int64 `json:"ids"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if len(f.IDs) > 100 {
		return web.Abort(422)
	}
	states, err := interactions(r, models.VisibleTopics().WhereIn("id", f.IDs).Select("id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(states)
}

func recordView(ctx context.Context, id int64) error {
	// 用查询构造器单独更新计数，保留帖子的编辑时间。
	n, err := models.VisibleTopics().WhereEq("id", id).Select("view_count").Increment(ctx, "view_count", 1)
	if err == nil && n == 0 {
		return web.Errorf(404, "内容不可见")
	}
	return err
}

func View(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := recordView(r, id); err != nil {
		return web.Fail(err)
	}
	count, err := db.Table("bbs_topics").WhereEq("id", id).Value[int64](db.Writer(r), "view_count")
	if err != nil {
		return web.Fail(err)
	}
	states, err := interactions(r, []int64{id})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(struct {
		Interaction
		ViewCount int64 `json:"view_count"`
	}{states[id], count})
}

func interactions(ctx context.Context, ids any) (map[int64]Interaction, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}
	links, err := db.Table("bbs_topic_users").WhereEq("user_id", user.ID).WhereIn("topic_id", ids).
		Select("topic_id", "liked_at", "favorited_at").Get[models.TopicUser](ctx)
	if err != nil {
		return nil, err
	}
	states := make(map[int64]Interaction, len(links))
	for _, link := range links {
		states[link.TopicID] = Interaction{Liked: link.LikedAt != nil, Favorited: link.FavoritedAt != nil}
	}
	return states, nil
}
