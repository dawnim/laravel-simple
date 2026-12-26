package topics

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/date"
	"go.laravel.com/db"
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
	UserID  int64  `json:"user_id"`
	Sort    string `json:"sort"`
	Keyword string `json:"keyword"`
	PerPage int    `json:"per_page"`
}

type Item struct {
	models.Topic
	Author    models.Profile `json:"author"`
	BoardName string         `json:"board_name"`
	BoardIcon string         `json:"board_icon"`
	Content   string         `json:"content,omitempty"`
	PageTitle string         `json:"page_title,omitempty"`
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
		WhereEqIf(f.BoardID != 0, "board_id", f.BoardID).WhereEqIf(f.UserID != 0, "user_id", f.UserID)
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
	topic, err := models.VisibleTopics().FromRoute(r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if !r.URL.Query().Has("preview") {
		if _, err := model.Query[models.Topic]().WhereEq("id", topic.ID).Increment(r, "view_count", 1); err != nil {
			return web.Fail(err)
		}
		topic.ViewCount++
	}
	return respond(r, topic)
}

func respond(r *web.Request, topic models.Topic) *web.Response {
	item, err := Detail(r, topic)
	if err != nil {
		return web.Fail(err)
	}
	states, err := interactions(r, []int64{topic.ID})
	if err != nil {
		return web.Fail(err)
	}
	item.Interaction = states[topic.ID]
	return web.JSON(item)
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
	default:
		item.PageTitle = fmt.Sprintf("%s分享了 %d 张照片", item.Author.Name, len(topic.ImageIDs.V))
	}
	return item, nil
}

func present(ctx context.Context, rows []models.Topic, sections []models.Board, content string) ([]Item, error) {
	items := make([]Item, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	authors := make([]int64, len(rows))
	texts := make([]string, len(rows))
	for i, row := range rows {
		authors[i] = row.UserID
		texts[i] = cmp.Or(content, row.Text)
	}
	mentions, err := actions.MentionProfiles(ctx, texts)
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

func View(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	n, err := models.VisibleTopics().WhereEq("id", id).Increment(r, "view_count", 1)
	if err != nil {
		return web.Fail(err)
	}
	if n == 0 {
		return web.Abort(404)
	}
	states, err := interactions(r, []int64{id})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(states[id])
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
