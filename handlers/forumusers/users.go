package forumusers

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))
	q := models.Profiles().WhereEq("status", 1)
	if keyword != "" {
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("unique_id", keyword).OrWhere("username", "like", strings.ToLower(keyword)+"%").OrWhere("name", "like", "%"+keyword+"%")
		}).OrderByRaw("case when username = ? then 0 when username like ? then 1 else 2 end", strings.ToLower(keyword), strings.ToLower(keyword)+"%")
	}
	users, err := q.OrderBy("id").Limit(8).Get[models.Profile](r)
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
		q = q.WhereEq("id", id)
	}
	return q.First[models.Profile](ctx)
}

type Input struct {
	Name     *string `json:"name"`
	Avatar   *string `json:"avatar"`
	AvatarID int64   `json:"avatar_id"`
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
		if f.Name != nil {
			user.Name = strings.TrimSpace(*f.Name)
			if user.Name == "" || utf8.RuneCountInString(user.Name) > 40 {
				return web.Errorf(422, "昵称应为 1～40 个字符")
			}
		}
		if f.AvatarID > 0 || f.Avatar != nil && *f.Avatar != user.Avatar {
			var old, next []int64
			if user.AvatarID > 0 {
				old = []int64{user.AvatarID}
			}
			if f.AvatarID > 0 {
				next = []int64{f.AvatarID}
			}
			ids, err := actions.SyncFiles(ctx, user.ID, "avatar", old, next)
			if err != nil {
				return err
			}
			if len(ids) > 0 {
				user.AvatarID = ids[0]
				user.Avatar = fmt.Sprintf("/api/bbs/users/%d/avatar?v=%d", user.ID, user.AvatarID)
			} else {
				raw := strings.TrimSpace(*f.Avatar)
				if len(raw) > 1024 || raw != "" && (!strings.HasPrefix(raw, "https://") || !services.ValidImageURL(raw)) {
					return web.Errorf(422, "请使用 HTTPS 图片地址")
				}
				user.AvatarID, user.Avatar = 0, raw
			}
		}
		return model.Save(ctx, &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(user)
}
