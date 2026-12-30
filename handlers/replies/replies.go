package replies

import (
	"context"
	"slices"
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	AuthorOnly bool   `json:"author_only"`
	Order      string `json:"order"`
	AroundID   int64  `json:"around_id"`
	PerPage    int    `json:"per_page"`
}

type Item struct {
	models.Reply
	Author     models.Profile            `json:"author"`
	InlineIDs  []int64                   `json:"inline_ids,omitempty"`
	TopicTitle string                    `json:"topic_title"`
	Quote      *actions.ChatQuote        `json:"quote,omitempty"`
	Mentions   map[string]models.Profile `json:"mentions"`
}

func (r Item) Gallery() []int64 {
	if len(r.InlineIDs) == 0 {
		return r.ImageIDs.V
	}
	return slices.DeleteFunc(slices.Clone(r.ImageIDs.V), func(id int64) bool {
		return slices.Contains(r.InlineIDs, id)
	})
}

func Thread(topicID int64) *model.Builder[models.Reply] {
	return model.Query[models.Reply]().WhereEq("topic_id", topicID).WhereEq("status", 1)
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.PerPage <= 0 {
		f.PerPage = 20
	}
	page := r.Page(min(f.PerPage, 100))
	var q *model.Builder[models.Reply]
	var topic models.Topic
	desc := f.Order == "desc"
	if r.PathValue("id") == "" {
		q = models.VisibleReplies().WhereEq("user_id", models.CurrentUser(r).ID)
		desc = true
	} else {
		topic, err = models.VisibleTopics().FromRoute(r, "id")
		if err != nil {
			return web.Fail(err)
		}
		q = Thread(topic.ID).WhereEqIf(f.AuthorOnly, "user_id", topic.UserID)
	}
	if f.AroundID != 0 {
		if _, err := q.WhereNull("deleted_at").Find(r, f.AroundID); err != nil {
			return web.Fail(err)
		}
		before := q.WhereLt("id", f.AroundID)
		if desc {
			before = q.WhereGt("id", f.AroundID)
		}
		count, err := before.Count(r)
		if err != nil {
			return web.Fail(err)
		}
		page.Number = count/page.Size + 1
	}
	if desc {
		q = q.OrderByDesc("id")
	} else {
		q = q.OrderBy("id")
	}
	rows, err := q.Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}
	result, err := Page(r, rows, topic)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}

func Page(ctx context.Context, rows *pagination.Paginator[models.Reply], topic models.Topic) (*handlers.Page[Item], error) {
	items, err := present(ctx, rows.Items(), topic)
	return &handlers.Page[Item]{Items: items, Page: rows.CurrentPage(), PerPage: rows.PerPage(), Total: rows.Total()}, err
}

func present(ctx context.Context, rows []models.Reply, topic models.Topic) ([]Item, error) {
	items := make([]Item, len(rows))
	if len(rows) == 0 {
		return items, nil
	}
	var authors, topics, targets []int64
	names := make([][]string, len(rows))
	for i := range rows {
		row := &rows[i]
		if row.DeletedAt != nil {
			*row = models.Reply{ID: row.ID, TopicID: row.TopicID, DeletedAt: row.DeletedAt}
			continue
		}
		topics = append(topics, row.TopicID)
		authors = append(authors, row.UserID)
		if strings.Contains(row.Content, "attachment:") || strings.Contains(row.Content, "@") {
			post := actions.ParsePost(row.Content)
			names[i], items[i].InlineIDs = post.Mentions, post.ImageIDs
		}
		if row.ReplyToID != nil {
			targets = append(targets, *row.ReplyToID)
		}
	}
	posts := []models.Topic{topic}
	if topic.ID == 0 {
		var err error
		posts, err = models.VisibleTopics().FindMany(ctx, topics)
		if err != nil {
			return nil, err
		}
	}
	byTopic := map[int64]models.Topic{}
	for _, t := range posts {
		byTopic[t.ID] = t
		authors = append(authors, t.UserID)
	}
	sources := map[int64]models.Reply{}
	if len(targets) > 0 {
		originals, err := models.VisibleReplies().FindMany(ctx, targets)
		if err != nil {
			return nil, err
		}
		for _, v := range originals {
			sources[v.ID] = v
			authors = append(authors, v.UserID)
		}
	}
	users, err := actions.Users(ctx, authors)
	if err != nil {
		return nil, err
	}
	mentions, err := actions.MentionProfiles(ctx, names)
	if err != nil {
		return nil, err
	}
	for i, row := range rows {
		item := &items[i]
		item.Reply, item.Author, item.Mentions = row, users[row.UserID], mentions[i]
		topic := byTopic[row.TopicID]
		item.TopicTitle = str.Limit(topic.Text, 60)
		if topic.Title != nil {
			item.TopicTitle = *topic.Title
		}
		if row.ReplyToID != nil {
			quote := &actions.ChatQuote{ID: *row.ReplyToID}
			if source, ok := sources[quote.ID]; ok && source.TopicID == row.TopicID {
				quote.Name = users[source.UserID].Name
				quote.Content = str.Limit(source.Content, 80)
			}
			item.Quote = quote
		} else if row.IsQuote {
			item.Quote = &actions.ChatQuote{Name: users[topic.UserID].Name, Content: item.TopicTitle}
		}
	}
	return items, nil
}
