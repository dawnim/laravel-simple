package community

import (
	"slices"
	"strconv"
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/media"
	"app/models"
)

// 内部主键只供后台管理操作使用。
type author struct {
	models.Profile
	ID int64 `json:"id"`
}

type userRow struct {
	models.User
	Balance *int64 `json:"balance,omitempty"`
	ID      int64  `json:"id"`
}

type TopicRow struct {
	models.Topic
	Author    author `json:"author"`
	BoardName string `json:"board_name"`
	Visible   bool   `json:"visible"`
	Content   string `json:"content,omitempty"`
}

type ReplyRow struct {
	models.Reply
	Author  author `json:"author"`
	Visible bool   `json:"visible"`
}

type MessageRow struct {
	models.Message
	Author      author                   `json:"author"`
	Attachments []actions.ChatAttachment `json:"attachments"`
}

func Index(resource string) web.Handler {
	return func(r *web.Request) *web.Response {
		f, err := r.Query[handlers.Filters]()
		if err != nil {
			return web.Fail(err)
		}
		var record int64
		if digits, ok := strings.CutPrefix(f.Keyword, "#"); ok {
			record, _ = strconv.ParseInt(digits, 10, 64)
			if record > 0 {
				f.Keyword = ""
			}
		}
		switch resource {
		case "topics":
			q := model.Query[models.Topic]().WhereEqIf(record > 0, "id", record).WhereNull("deleted_at").OrderByDesc("id")
			page, err := handlers.List(r, q, f, "title", "text")
			if err != nil {
				return web.Fail(err)
			}
			var people, boardIDs []int64
			for _, t := range page.Items {
				people = append(people, t.UserID)
				boardIDs = append(boardIDs, t.BoardID)
			}
			profiles, err := actions.Users(r, people)
			if err != nil {
				return web.Fail(err)
			}
			boards, err := model.Query[models.Board]().WhereIn("id", boardIDs).Select("id", "name", "status").Get[models.Board](r)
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
				items[i] = TopicRow{Topic: t, Author: author{profiles[t.UserID], t.UserID}, BoardName: board.Name, Visible: t.Status == 1 && board.Status == 1}
			}
			return handlers.OK(handlers.Page[TopicRow]{Items: items, Total: page.Total, Page: page.Page, PerPage: page.PerPage})
		case "replies":
			page, err := handlers.List(r, model.Query[models.Reply]().WhereEqIf(record > 0, "id", record).WhereNull("deleted_at").OrderByDesc("id"), f, "content")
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
				items[i] = ReplyRow{Reply: row, Author: author{profiles[row.UserID], row.UserID}, Visible: row.Status == 1 && slices.Contains(visible, row.TopicID)}
			}
			return handlers.OK(handlers.Page[ReplyRow]{Items: items, Total: page.Total, Page: page.Page, PerPage: page.PerPage})
		case "users":
			q := model.Query[models.User]().WhereEqIf(record > 0, "id", record)
			fields := []string{"name", "username", "unique_id"}
			me := admin.CurrentUser(r)
			if f.SortBy == "email" {
				if !admin.AllowField(UserFields, "email", "sort", "bbs.users", me.CanAll) {
					return web.Abort(403)
				}
				q = handlers.Sort(q, f, "email")
			}
			if admin.AllowField(UserFields, "email", "filter", "bbs.users", me.CanAll) {
				fields = append(fields, "email")
			}
			page, err := handlers.List(r, q.OrderByDesc("id"), f, fields...)
			if err != nil {
				return web.Fail(err)
			}
			readEmail := admin.AllowField(UserFields, "email", "read", "bbs.users", me.CanAll)
			readBalance := me.CanAll("bbs.users.balance")
			items := make([]userRow, len(page.Items))
			for i, u := range page.Items {
				u.Avatar = models.AvatarURL(u.UniqueID, u.AvatarID)
				if !readEmail {
					u.Email, u.EmailVerifiedAt = "", nil
				}
				items[i] = userRow{User: u, ID: u.ID}
				if readBalance {
					items[i].Balance = &u.Balance
				}
			}
			return handlers.OK(map[string]any{
				"items": items, "total": page.Total, "page": page.Page, "per_page": page.PerPage,
				"can_view_devices": me.CanAll("admin.devices.index") && me.CanAll("admin.devices.detail"),
			})
		case "messages":
			q := model.Query[models.Message]().WhereEqIf(record > 0, "id", record).WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at").OrderByDesc("id")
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
			refs, err := actions.ChatAttachments(r, files, 0)
			if err != nil {
				return web.Fail(err)
			}
			items := make([]MessageRow, len(page.Items))
			for i, m := range page.Items {
				m.ConversationCode = "lobby"
				items[i] = MessageRow{Message: m, Author: author{profiles[m.SenderID], m.SenderID}}
				for _, id := range m.AttachmentIDs.V {
					items[i].Attachments = append(items[i].Attachments, refs[id])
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
			if resource != "announcements" {
				q = q.WhereNull("deleted_at")
			}
			q = q.WhereJSONContains("image_ids", ref)
		}
		ok, err := q.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !ok {
			return web.Abort(404)
		}
		return media.Serve(r, ref, false)
	}
}
