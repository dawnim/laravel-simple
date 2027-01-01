package community

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dawnim/laravel-go-server/handlers"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

var UserFields = []admin.FieldPermission{{Name: "email", Title: "邮箱", Read: true, Write: true, Filter: true, Sort: true}}

type ProfileInput struct {
	Name  string  `json:"name"`
	Email *string `json:"email"`
}

func (f *ProfileInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(40)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)))
}

func EditUser(r *web.Request) *web.Response {
	f, err := r.Validate[ProfileInput]()
	if err != nil {
		return web.Fail(err)
	}
	me := admin.CurrentUser(r)
	if f.Email != nil && !admin.AllowField(UserFields, "email", "write", "bbs.users", me.CanAll) {
		return web.Abort(403)
	}
	f.Name = strings.TrimSpace(f.Name)
	if f.Name == "" {
		return web.Abortf(422, "请输入昵称")
	}
	save := func(ctx context.Context) error {
		return db.Transaction(ctx, func(ctx context.Context) error {
			item, err := model.Query[models.User]().LockForUpdate().Find(ctx, r.PathValue("id"))
			if err != nil {
				return err
			}
			before, after := db.Values{"name": item.Name}, db.Values{"name": f.Name}
			if f.Email != nil {
				email := strings.ToLower(strings.TrimSpace(*f.Email))
				if email != item.Email {
					exists, err := db.Table("users").WhereEq("email", email).Exists(ctx)
					if err != nil {
						return err
					}
					if exists {
						return web.Errorf(409, "邮箱已被使用")
					}
					before["email"], after["email"], after["email_verified_at"] = item.Email, email, nil
				}
			}
			if err = model.Update(ctx, &item, after); err != nil {
				return err
			}
			if err = actions.Changed(ctx, "bbs.user.changed", item.ID, item.ID); err != nil {
				return err
			}
			return services.Audit(ctx, r, "bbs.users", "update", item.ID, before, after)
		})
	}
	if f.Email != nil {
		err = cache.Lock("bbs:register", 15*time.Second).BlockRun(r, 5*time.Second, save)
	} else {
		err = save(r)
	}
	return handlers.Result(nil, err)
}

type PasswordInput struct {
	Password string `json:"password"`
}

func (f *PasswordInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, rule.Min(6), hash.Password))
}

func ResetPassword(r *web.Request) *web.Response {
	f, err := r.Validate[PasswordInput]()
	if err != nil {
		return web.Fail(err)
	}
	password, err := hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, r.PathValue("id"))
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &user, db.Values{"password": password}); err != nil {
			return err
		}
		if err := actions.RevokeSessions(ctx, user.ID); err != nil {
			return err
		}
		return services.Audit(ctx, r, "bbs.users", "password", user.ID, nil, nil)
	})
	return handlers.Result(nil, err)
}

func Bills(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Query[handlers.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	return handlers.Result(handlers.List(r, model.Query[models.Bill]().WhereEq("user_id", id).OrderByDesc("id"), handlers.Filters{Page: f.Page, PerPage: f.PerPage}))
}

type BillInput struct {
	RequestID string `json:"request_id"`
	Value     int64  `json:"value"`
	Remark    string `json:"remark"`
}

func Adjust(r *web.Request) *web.Response {
	id, err := handlers.ID(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Bind[BillInput]()
	if err != nil {
		return web.Fail(err)
	}
	f.Remark = strings.TrimSpace(f.Remark)
	if f.Value == 0 || f.Remark == "" || utf8.RuneCountInString(f.Remark) > 255 || strings.TrimSpace(f.RequestID) == "" || len(f.RequestID) > 64 {
		return web.Abortf(422, "请提供有效的积分数、调整说明和请求号")
	}
	bill := models.Bill{UserID: id, AdminID: admin.CurrentUser(r).ID, Kind: "adjust", RequestID: f.RequestID, Value: f.Value, Remark: f.Remark}
	err = db.Transaction(r, func(ctx context.Context) error {
		created, err := actions.RecordBill(ctx, &bill)
		if err != nil || !created {
			return err
		}
		if err = actions.Changed(ctx, "bbs.user.changed", id, id); err != nil {
			return err
		}
		return services.Audit(ctx, r, "bbs.users", "adjust", id, db.Values{"balance": bill.Before}, db.Values{"balance": bill.After, "value": bill.Value, "remark": bill.Remark, "bill_id": bill.ID})
	})
	return handlers.Result(bill, err)
}
