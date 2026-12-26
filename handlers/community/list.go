package community

import (
	"slices"
	"strconv"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/media"
	"app/models"
)

type TopicRow struct {
	models.Topic
	Author    models.Profile `json:"author"`
	BoardName string         `json:"board_name"`
	Visible   bool           `json:"visible"`
	Content   string         `json:"content,omitempty"`
}

type ReplyRow struct {
	models.Reply
	Author  models.Profile `json:"author"`
	Visible bool           `json:"visible"`
}

type MessageRow struct {
	models.Message
	Author      models.Profile           `json:"author"`
	Attachments []actions.ChatAttachment `json:"attachments"`
}

func Index(resource string) web.Handler {
	return func(r *web.Request) *web.Response {
		f, err := r.Query[handlers.Filters]()
		if err != nil {
			return web.Fail(err)
		}
		switch resource {
		case "topics":
			q := model.Query[models.Topic]().WhereNull("deleted_at").OrderByDesc("id")
			page, err := handlers.List(r, q, f, "title", "text")
			if err != nil {
				return web.Fail(err)
			}
			var people []int64
			for _, t := range page.Items {
				people = append(people, t.UserID)
			}
			profiles, err := actions.Users(r, people)
			if err != nil {
				return web.Fail(err)
			}
			boards, err := model.Query[models.Board]().Get(r)
			if err != nil {
				return web.Fail(err)
			}
			byID := make(map[int64]models.Board, len(boards))
			for _, b := range boards {
				byID[b.ID] = b
			}
			items := make([]TopicRow, len(page.Items))
			for i, t := range page.Items {
				board := byID[t.BoardID]
				items[i] = TopicRow{Topic: t, Author: profiles[t.UserID], BoardName: board.Name, Visible: t.Status == 1 && board.Status == 1}
			}
			return handlers.OK(handlers.Page[TopicRow]{Items: items, Total: page.Total, Page: page.Page, PerPage: page.PerPage})
		case "replies":
			page, err := handlers.List(r, model.Query[models.Reply]().WhereNull("deleted_at").OrderByDesc("id"), f, "content")
			if err != nil {
				return web.Fail(err)
			}
			var people, topics []int64
			for _, row := range page.Items {
				people = append(people, row.UserID)
				topics = append(topics, row.TopicID)
			}
			profiles, err := actions.Users(r, people)
			if err != nil {
				return web.Fail(err)
			}
			visible, err := models.VisibleTopics().WhereIn("id", topics).Pluck[int64](r, "id")
			if err != nil {
				return web.Fail(err)
			}
			items := make([]ReplyRow, len(page.Items))
			for i, row := range page.Items {
				items[i] = ReplyRow{Reply: row, Author: profiles[row.UserID], Visible: row.Status == 1 && slices.Contains(visible, row.TopicID)}
			}
			return handlers.OK(handlers.Page[ReplyRow]{Items: items, Total: page.Total, Page: page.Page, PerPage: page.PerPage})
		case "users":
			return handlers.Result(handlers.List(r, model.Query[models.User]().OrderByDesc("id"), f, "name", "username", "unique_id", "email"))
		case "messages":
			q := model.Query[models.Message]().WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at").OrderByDesc("id")
			switch f.Status {
			case 1:
				q = q.WhereNull("hidden_at")
			case 2:
				q = q.WhereNotNull("hidden_at")
			}
			f.Status = 0
			page, err := handlers.List(r, q, f, "content")
			if err != nil {
				return web.Fail(err)
			}
			var people, files []int64
			for _, m := range page.Items {
				people = append(people, m.SenderID)
				files = append(files, m.AttachmentIDs.V...)
			}
			profiles, err := actions.Users(r, people)
			if err != nil {
				return web.Fail(err)
			}
			refs, err := actions.Attachments(r, files)
			if err != nil {
				return web.Fail(err)
			}
			items := make([]MessageRow, len(page.Items))
			for i, m := range page.Items {
				m.ConversationCode = "lobby"
				items[i] = MessageRow{Message: m, Author: profiles[m.SenderID]}
				for _, id := range m.AttachmentIDs.V {
					a := refs[id]
					items[i].Attachments = append(items[i].Attachments, actions.ChatAttachment{ID: id, Name: a.Name, Size: a.Size, Mime: a.Mime})
				}
			}
			return handlers.OK(map[string]any{"items": items, "total": page.Total, "page": page.Page, "per_page": page.PerPage, "lobby_enabled": actions.LobbyEnabled(r)})
		}
		return web.Abort(404)
	}
}

func Topic(r *web.Request) *web.Response {
	t, err := model.Query[models.Topic]().WhereNull("deleted_at").FromRoute(r, "id")
	if err != nil {
		return web.Fail(err)
	}
	item := TopicRow{Topic: t}
	if t.Title != nil {
		item.Content, err = db.Table("bbs_posts").WhereEq("topic_id", t.ID).Value[string](r, "content")
		if err != nil {
			return web.Fail(err)
		}
	}
	return handlers.OK(item)
}

func Attachment(resource string) web.Handler {
	return func(r *web.Request) *web.Response {
		id, err := handlers.ID(r)
		if err != nil {
			return web.Fail(err)
		}
		ref, err := strconv.ParseInt(r.PathValue("attachment"), 10, 64)
		if err != nil {
			return web.Abort(404)
		}
		q := db.Table("bbs_"+resource).WhereEq("id", id)
		if resource == "messages" {
			q = q.WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at").WhereJSONContains("attachment_ids", ref)
		} else {
			q = q.WhereNull("deleted_at").WhereJSONContains("image_ids", ref)
		}
		ok, err := q.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !ok {
			return web.Abort(404)
		}
		return media.Serve(r, ref)
	}
}
