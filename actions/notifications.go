package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/notifications"
)

func Changed(ctx context.Context, name string, id int64, users ...int64) error {
	change := events.ForumChanged{Name: name, ID: id}
	if name == "bbs.user.changed" {
		change.ID = 0
	}
	if len(users) > 0 {
		var err error
		change.Users, err = db.Table("users").WhereIn("id", users).Pluck[string](ctx, "unique_id")
		if err != nil {
			return err
		}
	}
	return event.Dispatch(ctx, change)
}

// The caller holds the source row lock. Each recipient gets one inbox entry,
// even when a reply quotes and mentions the same person.
func Notify(ctx context.Context, actorID int64, kind string, sourceID, targetID int64, quote bool, mentions []string) error {
	recipients := map[int64][]string{}
	if len(mentions) > 0 || targetID != 0 && targetID != actorID {
		users, err := db.Table("users").Select("id", "username").WhereEq("status", 1).WhereNe("id", actorID).
			WhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("username", mentions).OrWhereEq("id", targetID) }).
			Limit(12).Get[struct {
			ID       int64
			Username string
		}](ctx)
		if err != nil {
			return err
		}
		count := 0
		for _, user := range users {
			if user.ID == targetID {
				recipients[user.ID] = []string{"reply"}
				if quote {
					recipients[user.ID] = append(recipients[user.ID], "quote")
				}
			}
			if slices.Contains(mentions, user.Username) {
				recipients[user.ID] = append(recipients[user.ID], "mention")
				count++
			}
		}
		if count > 10 {
			return web.Errorf(422, "每次最多提及 10 人")
		}
	}
	old, err := model.Query[models.Notification]().WhereEq("source_type", kind).WhereEq("source_id", sourceID).Get(ctx)
	if err != nil {
		return err
	}
	for _, row := range old {
		reasons := recipients[row.UserID]
		delete(recipients, row.UserID)
		if slices.Equal(reasons, row.Reasons.V) {
			continue
		}
		if err := model.Update(ctx, &row, db.Values{"reasons": db.NewJSON(reasons)}); err != nil {
			return err
		}
		if err := Changed(ctx, "bbs.notification.changed", row.ID, row.UserID); err != nil {
			return err
		}
	}
	for uid, reasons := range recipients {
		row := models.Notification{ActorID: actorID, SourceID: sourceID, SourceType: kind, Reasons: db.NewJSON(reasons), CreatedAt: date.Now(ctx).Unix()}
		if err := notification.Send(ctx, notifications.Interaction{Row: &row}, &models.User{ID: uid}); err != nil {
			return err
		}
		if err := Changed(ctx, "bbs.notification.changed", row.ID, uid); err != nil {
			return err
		}
	}
	return nil
}

func Inbox(uid int64, lobby bool) *model.Builder[models.Notification] {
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
