package forumusers

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))
	q := models.Profiles().WhereEq("status", 1)
	if keyword != "" {
		username := strings.ToLower(keyword)
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("unique_id", keyword).OrWhere("username", "like", username+"%").OrWhere("name", "like", "%"+keyword+"%")
		}).OrderByRaw("case when username = ? then 0 when username like ? then 1 else 2 end", username, username+"%")
	}
	users, err := models.LoadProfiles(r, q.OrderBy("id").Limit(8))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"items": users})
}

func Show(r *web.Request) *web.Response {
	user, err := Profile(r, r.PathValue("id"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(user)
}

func Profile(ctx context.Context, id string) (models.Profile, error) {
	q := models.Profiles().WhereEq("status", 1)
	if name, ok := strings.CutPrefix(id, "@"); ok {
		q = q.WhereEq("username", strings.ToLower(name))
	} else {
		q = q.WhereEq("unique_id", id)
	}
	user, err := q.Select("login_region").First[models.Profile](ctx)
	user.Avatar = models.AvatarURL(user.UniqueID, user.AvatarID)
	return user, err
}

type Input struct {
	LobbyMute        *int64                        `json:"lobby_mute"`
	LobbyMentionMute *int64                        `json:"lobby_mention_mute"`
	Name             *string                       `json:"name"`
	Avatar           validation.Sometimes[*string] `json:"avatar"`
	AvatarID         int64                         `json:"avatar_id"`
}

func Update(r *web.Request) *web.Response {
	f, err := r.Bind[Input]()
	if err != nil {
		return web.Fail(err)
	}
	var user models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		user, err = model.Query[models.User]().LockForUpdate().Find(ctx, models.CurrentUser(r).ID)
		if err != nil {
			return err
		}
		if f.LobbyMute != nil {
			user.LobbyMute = *f.LobbyMute
		}
		if f.LobbyMentionMute != nil {
			user.LobbyMentionMute = *f.LobbyMentionMute
		}
		if user.LobbyMute < 0 || user.LobbyMute > 1 || user.LobbyMentionMute < 0 || user.LobbyMentionMute > 1 {
			return web.Errorf(422, "无效的提醒设置")
		}
		if f.Name != nil {
			user.Name = strings.TrimSpace(*f.Name)
			if user.Name == "" || utf8.RuneCountInString(user.Name) > 40 {
				return web.Errorf(422, "昵称应为 1～40 个字符")
			}
		}
		user.Avatar = models.AvatarURL(user.UniqueID, user.AvatarID)
		if f.AvatarID > 0 || f.Avatar.Present && handlers.Text(f.Avatar) != user.Avatar {
			if f.AvatarID <= 0 && handlers.Text(f.Avatar) != "" {
				return web.Errorf(422, "请先导入头像")
			}
			if err := actions.SetAvatar(ctx, &user, f.AvatarID); err != nil {
				return err
			}
		}
		return model.Save(ctx, &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(user)
}
