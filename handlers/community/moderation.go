package community

import (
	"context"
	"strings"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/dawnim/laravel-go-server/handlers"
	"github.com/dawnim/laravel-go-server/services"

	"app/actions"
	"app/models"
)

type Change struct {
	Value  *int64 `json:"value"`
	Reason string `json:"reason"`
}

func Lobby(r *web.Request) *web.Response {
	f, err := r.Bind[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Value == nil || *f.Value < 0 || *f.Value > 1 {
		return web.Abort(422)
	}
	enabled := *f.Value == 1
	err = db.Transaction(r, func(ctx context.Context) error {
		before := actions.LobbyEnabled(ctx)
		if err := services.SaveGroup(ctx, "bbs", db.NewJSON(map[string]bool{"lobby": enabled})); err != nil {
			return err
		}
		if !enabled {
			if err := broadcast.Send(ctx, broadcast.Private("bbs.lobby"), "realtime.closed", struct{}{}); err != nil {
				return err
			}
		}
		if err := actions.Changed(ctx, "bbs.lobby.toggled", 0); err != nil {
			return err
		}
		return services.Audit(ctx, r, "bbs.messages", "manage", 0, db.Values{"enabled": before}, db.Values{"enabled": enabled, "reason": f.Reason})
	})
	return handlers.Result(nil, err)
}

// resource and action are bound from the registered menu, never from request data.
func Update(resource, action string) web.Handler {
	return func(r *web.Request) *web.Response {
		id, err := handlers.ID(r)
		if err != nil {
			return web.Fail(err)
		}
		f, err := r.Bind[Change]()
		if err != nil {
			return web.Fail(err)
		}
		if f.Value == nil {
			return web.Abort(422)
		}
		val, now := *f.Value, date.Now(r).Unix()
		var sessions []int64
		err = db.Transaction(r, func(ctx context.Context) error {
			table := "bbs_" + resource
			if resource == "users" {
				table = "users"
			}
			q := db.Table(table).WhereEq("id", id)
			switch resource {
			case "messages":
				q = q.WhereEq("conversation_id", models.ConversationID("lobby")).WhereNull("recalled_at")
			case "topics", "replies":
				q = q.WhereNull("deleted_at")
			}
			var col string
			var next any
			switch action {
			case "status":
				if val != 1 && val != 2 {
					return web.Errorf(422, "状态无效")
				}
				col, next = "status", val
			case "pin", "lock", "hide":
				if val != 0 && val != 1 {
					return web.Errorf(422, "开关值无效")
				}
				col = map[string]string{"pin": "pinned_at", "lock": "locked_at", "hide": "hidden_at"}[action]
				if val == 1 {
					next = now
				}
			case "move":
				if _, err := db.Table("bbs_boards").WhereEq("status", 1).WhereEq("id", val).SharedLock().Value[int64](ctx, "id"); err != nil {
					return err
				}
				col, next = "board_id", val
			case "destroy":
				col, next = "deleted_at", now
			case "mute":
				col = "muted_until"
				if val != 0 {
					if val <= now {
						return web.Errorf(422, "禁言时间必须晚于当前时间")
					}
					next = val
				}
			default:
				return web.Errorf(404, "操作不存在")
			}
			// 与前台回复保持同一锁顺序，串行更新主题回复数。
			topicID := id
			if resource == "replies" {
				topicID, err = db.Table("bbs_topics").WhereIn("id", q.Select("topic_id")).LockForUpdate().Value[int64](ctx, "id")
				if err != nil {
					return err
				}
			}
			prev, err := q.LockForUpdate().Value[*int64](ctx, col)
			if err != nil {
				return err
			}
			values := db.Values{col: next}
			if action == "destroy" {
				item, err := q.Select("user_id", "image_ids").First[struct {
					UserID   int64
					ImageIDs db.JSON[[]int64] `db:"image_ids"`
				}](ctx)
				if err != nil {
					return err
				}
				kind := map[string]string{"topics": "topic", "replies": "reply"}[resource]
				if _, err = actions.SyncFiles(ctx, item.UserID, kind, item.ImageIDs.V, nil); err != nil {
					return err
				}
				values["image_ids"] = db.NewJSON([]int64{})
			}
			if resource != "messages" {
				values["updated_at"] = now
			}
			if _, err := q.Update(ctx, values); err != nil {
				return err
			}
			switch resource {
			case "users":
				if action == "mute" {
					err = actions.Changed(ctx, "bbs.user.changed", id, id)
				}
				if action == "status" && val == 2 {
					tokens := db.Table("user_tokens").WhereEq("user_id", id)
					sessions, err = tokens.Pluck[int64](ctx, "id")
					if err != nil {
						return err
					}
					if _, err = tokens.Delete(ctx); err != nil {
						return err
					}
				}
			case "replies":
				if err = actions.Recount(ctx, topicID); err != nil {
					return err
				}
				fallthrough
			case "topics":
				err = actions.Changed(ctx, "bbs.topic.changed", topicID)
			case "messages":
				err = actions.Changed(ctx, "bbs.lobby.changed", id)
			}
			if err != nil {
				return err
			}
			return services.Audit(ctx, r, "bbs."+resource, action, id, db.Values{col: prev}, db.Values{col: next, "reason": strings.TrimSpace(f.Reason)})
		})
		if err != nil {
			return web.Fail(err)
		}
		for _, sid := range sessions {
			services.Disconnect(r, models.User{ID: id, SessionID: sid}.MemberID())
		}
		return handlers.OK(nil)
	}
}
