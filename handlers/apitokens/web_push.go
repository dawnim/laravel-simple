package apitokens

import (
	"crypto/ecdh"
	"encoding/base64"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"
	admin "github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func WebPush(r *web.Request) *web.Response {
	saved, err := db.Table("user_tokens").WhereEq("id", models.CurrentUser(r).SessionID).Value[*string](db.Writer(r), "web_push->endpoint")
	if err != nil {
		return web.Fail(err)
	}
	var key, endpoint string
	if saved != nil {
		endpoint = *saved
	}
	if options := services.From(r).WebPush; options != nil {
		key = options.VAPIDPublicKey
	}
	return web.JSON(map[string]string{"public_key": key, "endpoint": endpoint}).WithHeader("Cache-Control", "no-store")
}

func BindWebPush(r *web.Request) *web.Response {
	if services.From(r).WebPush == nil {
		return web.Abortf(503, "网页推送未配置")
	}
	sub, err := r.Bind[webpush.Subscription]()
	if err != nil {
		return web.Fail(err)
	}
	if !validSubscription(sub) {
		return web.Abortf(422, "网页推送订阅无效")
	}
	return bind(r, "pwa", "web:"+admin.TokenHash(sub.Endpoint), db.NewJSON(sub))
}

func UnbindWebPush(r *web.Request) *web.Response {
	_, err := db.Table("user_tokens").WhereEq("id", models.CurrentUser(r).SessionID).WhereNotNull("web_push").
		Update(r, db.Values{"web_push": nil, "push_token": nil})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func validSubscription(sub webpush.Subscription) bool {
	u, err := admin.PublicURL(sub.Endpoint)
	if err != nil || u.Scheme != "https" || len(sub.Endpoint) > 2048 || len(u.Path) < 2 {
		return false
	}
	// 浏览器推送服务限定域名，实际建连时 PublicClient 还会检查解析后的地址。
	switch u.Host {
	case "fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com":
	default:
		if !strings.HasSuffix(u.Host, ".notify.windows.com") {
			return false
		}
	}
	auth, err := base64.RawURLEncoding.DecodeString(sub.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	key, err := base64.RawURLEncoding.DecodeString(sub.Keys.P256dh)
	if err != nil {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(key)
	return err == nil
}
