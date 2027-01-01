package apitokens

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const tokenLifetime = 90 * 24 * time.Hour

type Login struct {
	Account  string `json:"email"` // 已发布的客户端使用 email 传递登录账号。
	Password string `json:"password"`
	Platform string `json:"platform"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Account, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.Platform, rule.In("ios", "android", "pwa")))
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	account := strings.ToLower(strings.TrimSpace(f.Account))
	column := "username"
	if strings.Contains(account, "@") {
		column = "email"
	}
	user, err := db.Table("users").Select("id", "password").WhereEq(column, account).WhereEq("status", 1).First[models.User](db.Writer(r))
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err != nil || !hash.Check(f.Password, user.Password) {
		return web.Abortf(401, "账号或密码错误")
	}
	return issue(r, user, f.Platform)
}

func issue(r *web.Request, user models.User, platform string) *web.Response {
	secret := rand.Text() + rand.Text()
	token := models.UserToken{UserID: user.ID, SHA256: services.TokenHash(secret), ExpiresAt: date.Now(r).Add(tokenLifetime).Unix(), Platform: platform}
	region := actions.RequestRegion(r)
	err := db.Transaction(r, func(ctx context.Context) error {
		// 验证密码期间可能发生重置或封禁，签发前与这两项操作锁定同一行。
		current, err := db.Table("users").WhereEq("id", user.ID).Select("password", "status").LockForUpdate().First[models.User](ctx)
		if err != nil {
			return err
		}
		if current.Status != 1 || current.Password != user.Password {
			return web.Errorf(401, "账号或密码错误")
		}
		if _, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"login_region": region}); err != nil {
			return err
		}
		return model.Create(ctx, &token)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"token": secret, "expires_at": token.ExpiresAt}).WithHeader("Cache-Control", "no-store")
}

func User(r *web.Request) (*models.User, error) {
	secret := r.BearerToken()
	if secret == "" {
		return nil, nil
	}
	session, err := models.ActiveTokens(r).WhereEq("user_tokens.sha256", services.TokenHash(secret)).
		Select("users.*", "user_tokens.id as token_id", "user_tokens.expires_at").First[struct {
		models.User
		TokenID   int64
		ExpiresAt int64
	}](r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// 同一会话每天最多续期一次，避免每个请求都写库。
	if now := date.Now(r); session.ExpiresAt <= now.Add(tokenLifetime-24*time.Hour).Unix() {
		_, err = db.Table("user_tokens").WhereEq("id", session.TokenID).WhereEq("expires_at", session.ExpiresAt).
			Update(r, db.Values{"expires_at": now.Add(tokenLifetime).Unix()})
		if err != nil {
			return nil, err
		}
	}
	session.SessionID = session.TokenID
	session.Avatar = models.AvatarURL(session.UniqueID, session.AvatarID)
	return &session.User, nil
}

type Device struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
}

func (f *Device) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Platform, rule.Required, rule.In("ios", "android")),
		rule.Field(&f.Token, rule.Required, rule.Max(512)))
}

func BindDevice(r *web.Request) *web.Response {
	f, err := r.Validate[Device]()
	if err != nil {
		return web.Fail(err)
	}
	if strings.HasPrefix(strings.ToLower(f.Token), "web:") {
		return web.Abortf(422, "设备推送令牌无效")
	}
	return bind(r, f.Platform, f.Token, nil)
}

func bind(r *web.Request, platform, token string, subscription any) *web.Response {
	id := models.CurrentUser(r).SessionID
	err := db.Transaction(r, func(ctx context.Context) error {
		current := db.Table("user_tokens").WhereEq("id", id)
		session, err := current.LockForUpdate().Value[string](ctx, "platform")
		if err != nil {
			return err
		}
		if session != platform && !(session == "" && platform == "pwa") {
			return web.Errorf(403, "设备平台与登录会话不一致")
		}
		if _, err := db.Table("user_tokens").WhereEq("push_token", token).WhereNe("id", id).Update(ctx, db.Values{"push_token": nil, "web_push": nil}); err != nil {
			return err
		}
		_, err = current.Update(ctx, db.Values{"push_token": token, "web_push": subscription})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := model.Query[models.UserToken]().WhereEq("id", user.SessionID).Delete(r); err != nil {
		return web.Fail(err)
	}
	services.Disconnect(r, user.MemberID())
	return web.NoContent()
}
