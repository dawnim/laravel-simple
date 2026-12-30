package services

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	admin "github.com/dawnim/laravel-go-server/services"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	DemoUserPassword string
	Downloads        Downloads
	GoRushURL        string
	GoRushToken      string
	WebPush          *webpush.Options
}

type Downloads struct {
	IOS, Android string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		DemoUserPassword: env.String("DEMO_USER_PASSWORD"),
		Downloads: Downloads{
			IOS:     downloadURL(env.String("BBS_IOS_URL")),
			Android: downloadURL(env.String("BBS_ANDROID_URL")),
		},
		GoRushURL:   env.String("GORUSH_URL"),
		GoRushToken: env.String("GORUSH_TOKEN"),
		WebPush:     webPushOptions(env),
	}
}

func webPushOptions(env *config.Env) *webpush.Options {
	private, public := env.String("WEB_PUSH_PRIVATE_KEY"), env.String("WEB_PUSH_PUBLIC_KEY")
	subject := strings.TrimPrefix(env.String("WEB_PUSH_SUBJECT"), "mailto:")
	if private == "" || public == "" || subject == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(private)
	if err != nil {
		return nil
	}
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil || base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()) != public {
		return nil
	}
	return &webpush.Options{
		HTTPClient: admin.PublicClient(5 * time.Second), TTL: 300, Subscriber: subject,
		VAPIDPrivateKey: private, VAPIDPublicKey: public,
	}
}

func downloadURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || strings.Contains(u.Path, "\\") {
		return ""
	}
	if u.Scheme == "https" && u.Hostname() != "" {
		return raw
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") && !strings.HasPrefix(u.Path, "//") {
		return raw
	}
	return ""
}

func (s *Services) PushEnabled() bool {
	return s.WebPush != nil || s.GoRushURL != "" && s.GoRushToken != ""
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
