package apitokens

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Registration struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Platform string `json:"platform"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(40)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Platform, rule.In("ios", "android", "pwa")),
		rule.Field(&f.Password, rule.Required, rule.Min(6), rule.Max(72)))
}

var handle = regexp.MustCompile("^[a-z][a-z0-9_]{2,29}$")
var reserved = regexp.MustCompile("^(u[0-9]+|all|everyone|here)$")

func Register(r *web.Request) *web.Response {
	f, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: strings.TrimSpace(f.Name), Username: strings.ToLower(strings.TrimSpace(f.Username)), Email: strings.ToLower(strings.TrimSpace(f.Email))}
	if !handle.MatchString(user.Username) || reserved.MatchString(user.Username) {
		return web.Abortf(422, "用户名须以字母开头，使用 3～30 位字母、数字或下划线，不能使用系统保留名")
	}
	if len(f.Password) > 72 {
		return web.Abortf(422, "密码不能超过 72 字节")
	}
	user.Password, err = hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	// 邮箱与用户名都不可重复，只串行化最后的查重和创建。
	err = cache.Lock("bbs:register", 15*time.Second).BlockRun(r, 5*time.Second, func(ctx context.Context) error {
		ctx = db.Writer(ctx)
		exists, err := model.Query[models.User]().WhereEq("email", user.Email).OrWhereEq("username", user.Username).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return web.Errorf(409, "邮箱或用户名已被使用")
		}
		return model.Create(ctx, &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	return issue(r, user.ID, f.Platform)
}
