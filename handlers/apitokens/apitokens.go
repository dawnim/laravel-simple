package apitokens

import (
	"crypto/rand"
	"strings"
	"time"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Store(r *web.Request) *web.Response {
	f, err := r.Bind[Login]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(strings.TrimSpace(f.Email))).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err != nil || user.Status != 1 || !hash.Check(f.Password, user.Password) {
		return web.Abortf(401, "邮箱或密码错误")
	}
	return issue(r, user.ID)
}

func issue(r *web.Request, userID int64) *web.Response {
	secret := rand.Text() + rand.Text()
	token := models.UserToken{UserID: userID, SHA256: services.TokenHash(secret), ExpiresAt: date.Now(r).Add(24 * time.Hour).Unix()}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"token": secret, "expires_at": token.ExpiresAt}).WithHeader("Cache-Control", "no-store")
}

func User(r *web.Request) (*models.User, error) {
	secret := r.BearerToken()
	if secret == "" {
		return nil, nil
	}
	token, err := models.ActiveTokens(r).WhereEq("sha256", services.TokenHash(secret)).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user, err := model.Query[models.User]().WhereEq("status", 1).Find(r, token.UserID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user.SessionID = token.ID
	return &user, nil
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := model.Query[models.UserToken]().WhereEq("id", user.SessionID).Delete(r); err != nil {
		return web.Fail(err)
	}
	services.Disconnect(r, user.MemberID())
	return web.NoContent()
}
