package reactions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Like(r *web.Request) *web.Response     { return set(r, "liked_at", "like_count") }
func Favorite(r *web.Request) *web.Response { return set(r, "favorited_at", "favorite_count") }

func set(r *web.Request, field, counter string) *web.Response {
	uid := models.CurrentUser(r).ID
	var topic models.Topic
	var state models.TopicUser
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		topic, err = models.VisibleTopics().LockForUpdate().Find(ctx, r.PathValue("id"))
		if err != nil {
			return err
		}
		rows := db.Table("bbs_topic_users").WhereEq("topic_id", topic.ID).WhereEq("user_id", uid)
		state, err = rows.First[models.TopicUser](ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}

		current, count := &state.LikedAt, &topic.LikeCount
		if field == "favorited_at" {
			current, count = &state.FavoritedAt, &topic.FavoriteCount
		}
		if (r.Method == http.MethodPut) == (*current != nil) {
			return nil
		}
		if r.Method == http.MethodPut {
			*current = new(date.Now(ctx).Unix())
			*count++
		} else {
			*current = nil
			*count--
		}
		switch {
		case state.ID == 0:
			err = db.Table("bbs_topic_users").Insert(ctx, db.Values{"topic_id": topic.ID, "user_id": uid, field: *current})
		case state.LikedAt == nil && state.FavoritedAt == nil:
			_, err = rows.Delete(ctx)
		default:
			_, err = rows.Update(ctx, db.Values{field: *current})
		}
		if err != nil {
			return err
		}
		_, err = model.Query[models.Topic]().WhereEq("id", topic.ID).Update(ctx, db.Values{counter: *count})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"liked": state.LikedAt != nil, "favorited": state.FavoritedAt != nil, "like_count": topic.LikeCount, "favorite_count": topic.FavoriteCount})
}
