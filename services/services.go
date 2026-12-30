package services

import (
	"context"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	DemoUserPassword string
	Downloads        Downloads
	GoRushURL        string
	GoRushToken      string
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
	return s.GoRushURL != "" && s.GoRushToken != ""
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
