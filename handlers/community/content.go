package community

import (
	"context"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func EditTopic(r *web.Request) *web.Response {
	f, err := r.Bind[actions.TopicInput]()
	if err != nil {
		return web.Fail(err)
	}
	editor := services.Owner{Type: "admin", ID: admin.CurrentUser(r).ID}
	post, err := actions.PreparePost(r, editor, f.Content, false)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		row, err := model.Query[models.Topic]().WhereNull("deleted_at").LockForUpdate().Find(ctx, r.PathValue("id"))
		if err != nil {
			return err
		}
		before := TopicRow{Topic: row}
		if row.Title != nil && f.Content.Present {
			before.Content, err = db.Table("bbs_posts").WhereEq("topic_id", row.ID).Value[string](ctx, "content")
			if err != nil {
				return err
			}
		}
		if err = f.Save(ctx, editor, &row, &post); err != nil {
			return err
		}
		after := TopicRow{Topic: row}
		if row.Title != nil && f.Content.Present {
			after.Content, err = db.Table("bbs_posts").WhereEq("topic_id", row.ID).Value[string](ctx, "content")
			if err != nil {
				return err
			}
		}
		if err = actions.Changed(ctx, "bbs.topic.changed", row.ID); err != nil {
			return err
		}
		return services.Audit(ctx, r, "bbs.topics", "update", row.ID, before, after)
	})
	return handlers.Result(nil, err)
}

func EditReply(r *web.Request) *web.Response {
	f, err := r.Bind[actions.ReplyInput]()
	if err != nil {
		return web.Fail(err)
	}
	editor := services.Owner{Type: "admin", ID: admin.CurrentUser(r).ID}
	post, err := actions.PreparePost(r, editor, f.Content, true)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		q := model.Query[models.Reply]().WhereEq("id", r.PathValue("id")).WhereNull("deleted_at")
		_, err := model.Query[models.Topic]().WhereIn("id", q.Select("topic_id")).WhereNull("deleted_at").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		row, err := q.LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		before := row
		if err = f.Save(ctx, editor, &row, &post); err != nil {
			return err
		}
		if err = actions.Changed(ctx, "bbs.topic.changed", row.TopicID); err != nil {
			return err
		}
		return services.Audit(ctx, r, "bbs.replies", "update", row.ID, before, row)
	})
	return handlers.Result(nil, err)
}
