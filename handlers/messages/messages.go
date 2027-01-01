package messages

import (
	"net/http"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	code := r.PathValue("id")
	conversation, err := actions.VisibleConversations(r, models.CurrentUser(r).ID).WhereEq("id", models.ConversationID(code)).First(r)
	if err != nil {
		return web.Fail(err)
	}
	cursor, err := r.Query[struct {
		Before int64  `json:"before_id"`
		After  *int64 `json:"after_id"`
		Around int64  `json:"around_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.Message]().WhereEq("conversation_id", conversation.ID)
	var rows []models.Message
	var before bool
	const page = 30
	switch {
	case cursor.Around > 0:
		earlier, err := q.WhereLt("id", cursor.Around).OrderByDesc("id").Limit(page/2 + 1).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		before = len(earlier) > page/2
		if before {
			earlier = earlier[:page/2]
		}
		slices.Reverse(earlier)
		later, err := q.WhereGe("id", cursor.Around).OrderBy("id").Limit(page - len(earlier)).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(later) == 0 || later[0].ID != cursor.Around {
			return web.Abort(404)
		}
		rows = append(earlier, later...)
	case cursor.After != nil:
		rows, err = q.WhereGt("id", *cursor.After).OrderBy("id").Limit(page).Get(r)
		if err == nil && len(rows) > 0 && *cursor.After > 0 {
			before, err = q.WhereLe("id", *cursor.After).Exists(r)
		}
	default:
		if cursor.Before > 0 {
			q = q.WhereLt("id", cursor.Before)
		}
		rows, err = q.OrderByDesc("id").Limit(page + 1).Get(r)
		before = len(rows) > page
		if before {
			rows = rows[:page]
		}
		slices.Reverse(rows)
	}
	if err != nil {
		return web.Fail(err)
	}
	after := len(rows) > 0 && rows[len(rows)-1].ID < conversation.LastMessageID
	for i := range rows {
		rows[i].ConversationCode = code
	}
	items, err := actions.ChatMessages(r, rows)
	if err != nil {
		return web.Fail(err)
	}
	pageData := map[string]any{"items": items, "has_more_before": before, "has_more_after": after}
	if conversation.Code == "lobby" {
		var names []string
		for _, item := range items {
			names = append(names, actions.Mentions(item.Content)...)
		}
		users, err := actions.MentionedUsers(r, names)
		if err != nil {
			return web.Fail(err)
		}
		if len(users) > 0 {
			pageData["mentions"] = users
		}
	}
	return web.JSON(pageData)
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[actions.NewMessage]()
	if err != nil {
		return web.Fail(err)
	}
	msg, err := actions.SendMessage(r, r.PathValue("id"), in)
	if err != nil {
		return web.Fail(err)
	}
	items, err := actions.ChatMessages(r, []models.Message{msg})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items[0])
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RecallMessage(r, id); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Reaction(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	var emoji *string
	if r.Method == http.MethodPut {
		input, err := r.Bind[struct {
			Emoji string `json:"emoji"`
		}]()
		if err != nil {
			return web.Fail(err)
		}
		emoji = &input.Emoji
	}
	items, err := actions.ReactToMessage(r, id, emoji)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"reactions": items})
}

func Moderate(r *web.Request) *web.Response {
	if models.CurrentUser(r).Moderator != 1 || actions.CanPost(r) != nil {
		return web.Abort(403)
	}
	if !actions.LobbyEnabled(r) {
		return web.Abort(404)
	}
	if err := actions.ModerateMessage(r, false); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
