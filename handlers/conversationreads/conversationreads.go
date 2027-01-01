package conversationreads

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[struct {
		LastReadID int64 `json:"last_read_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	uid, code := models.CurrentUser(r).ID, r.PathValue("id")
	var read int64
	err = db.Transaction(r, func(ctx context.Context) error {
		member, err := model.Query[models.ConversationUser]().WhereEq("conversation_id", models.ConversationID(code)).
			WhereEq("user_id", uid).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		read = member.LastReadID
		if input.LastReadID <= read {
			return nil
		}
		peer, err := db.Table("bbs_messages as msg").
			Join("bbs_conversation_users as peer", "peer.conversation_id", "=", "msg.conversation_id").
			WhereEq("msg.conversation_id", member.ConversationID).WhereEq("msg.id", input.LastReadID).
			WhereNe("peer.user_id", uid).Value[int64](ctx, "peer.user_id")
		if err != nil {
			return err
		}
		read = input.LastReadID
		if _, err := db.Table("bbs_conversation_users").WhereEq("id", member.ID).Update(ctx, db.Values{"last_read_id": read}); err != nil {
			return err
		}
		return actions.Changed(ctx, "bbs.read.changed", read, uid, peer)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]int64{"last_read_id": read})
}
