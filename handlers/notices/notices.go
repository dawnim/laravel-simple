package notices

import (
	"strings"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func inbox(uid int64, lobby bool) *model.Builder[models.Notification] {
	return model.Query[models.Notification]().WhereEq("user_id", uid).WhereJSONLength("reasons", ">", 0).
		WhereGroup(func(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
			q = q.WhereEq("source_type", "topic").WhereIn("source_id", models.VisibleTopics().Select("id")).
				OrWhereGroup(func(r *model.Builder[models.Notification]) *model.Builder[models.Notification] {
					return r.WhereEq("source_type", "reply").WhereIn("source_id", models.VisibleReplies().Select("id"))
				})
			if lobby {
				q = q.OrWhereGroup(func(m *model.Builder[models.Notification]) *model.Builder[models.Notification] {
					return m.WhereEq("source_type", "message").WhereIn("source_id", db.Table("bbs_messages").WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("hidden_at").WhereNull("recalled_at").Select("id"))
				})
			}
			return q
		})
}

func Unread(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	uid := user.ID
	lobby := actions.LobbyEnabled(r)
	n, err := inbox(uid, lobby).WhereNull("read_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.UnreadMessages(uid).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"notifications": n, "messages": m, "lobby_enabled": lobby, "muted_until": user.MutedUntil})
}

type Item struct {
	models.Notification
	Actor   models.Profile `json:"actor"`
	TopicID int64          `json:"topic_id"`
	Excerpt string         `json:"excerpt"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[struct {
		Page   int    `json:"page"`
		Reason string `json:"reason"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	q := inbox(models.CurrentUser(r).ID, actions.LobbyEnabled(r)).OrderByDesc("id")
	boundary, err := q.Value[int64](r, "id")
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if f.Reason != "" {
		q = q.WhereJSONContains("reasons", f.Reason)
	}
	page, err := handlers.List(r, q.WhereLe("id", boundary), handlers.Filters{Page: f.Page})
	if err != nil {
		return web.Fail(err)
	}
	ids := map[string][]int64{}
	for _, n := range page.Items {
		ids[n.SourceType] = append(ids[n.SourceType], n.SourceID)
		ids["actor"] = append(ids["actor"], n.ActorID)
	}
	actors, err := actions.Users(r, ids["actor"])
	if err != nil {
		return web.Fail(err)
	}
	topicIDs := map[int64]int64{}
	previews := map[string]map[int64]string{}
	for kind, keys := range ids {
		if kind == "actor" {
			continue
		}
		var source *db.Query
		switch kind {
		case "topic":
			source = db.Table("bbs_topics").Select("id", "text as content")
		case "reply":
			source = db.Table("bbs_replies").Select("id", "content", "topic_id")
		case "message":
			source = db.Table("bbs_messages").Select("id", "content")
		}
		rows, err := source.WhereIn("id", keys).Get[struct {
			ID, TopicID int64
			Content     string
		}](r)
		if err != nil {
			return web.Fail(err)
		}
		previews[kind] = map[int64]string{}
		for _, row := range rows {
			previews[kind][row.ID] = str.LimitWith(strings.Join(strings.Fields(row.Content), " "), 96, "…")
			if kind == "reply" {
				topicIDs[row.ID] = row.TopicID
			}
		}
	}
	items := make([]Item, 0, len(page.Items))
	for _, n := range page.Items {
		item := Item{Notification: n, Actor: actors[n.ActorID], Excerpt: previews[n.SourceType][n.SourceID]}
		switch n.SourceType {
		case "topic":
			item.TopicID = n.SourceID
		case "reply":
			item.TopicID = topicIDs[n.SourceID]
		}
		items = append(items, item)
	}
	return web.JSON(map[string]any{"items": items, "through_id": boundary, "page": page.Page, "per_page": page.PerPage, "total": page.Total})
}

func Read(r *web.Request) *web.Response {
	uid := models.CurrentUser(r).ID
	q := inbox(uid, actions.LobbyEnabled(r))
	var id int64
	if r.PathValue("id") != "" {
		var err error
		id, err = handlers.ID(r)
		if err != nil {
			return web.Fail(err)
		}
		q = q.WhereEq("id", id)
	} else {
		f, err := r.Bind[struct {
			ThroughID int64 `json:"through_id"`
		}]()
		if err != nil {
			return web.Fail(err)
		}
		q = q.WhereLe("id", f.ThroughID)
	}
	n, err := q.WhereNull("read_at").Update(r, db.Values{"read_at": date.Now(r).Unix()})
	if err != nil {
		return web.Fail(err)
	}
	if n > 0 {
		if err := actions.Changed(r, "bbs.read.changed", id, uid); err != nil {
			return web.Fail(err)
		}
	}
	return web.NoContent()
}
