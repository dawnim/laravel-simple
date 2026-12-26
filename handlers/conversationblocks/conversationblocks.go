package conversationblocks

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	uid, code := models.CurrentUser(r).ID, r.PathValue("id")
	member, err := db.Table("bbs_conversation_users").WhereEq("conversation_id", models.ConversationID(code)).
		WhereEq("user_id", uid).Value[int64](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	var blocked *int64
	if r.Method == "PUT" {
		blocked = new(date.Now(r).Unix())
	}
	if _, err := db.Table("bbs_conversation_users").WhereEq("id", member).Update(r, db.Values{"blocked_at": blocked}); err != nil {
		return web.Fail(err)
	}
	if err := actions.Changed(r, "bbs.message.changed", 0, uid); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
