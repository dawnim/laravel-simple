package bootstrap

import (
	admin "github.com/dawnim/laravel-go-server"
	adminservices "github.com/dawnim/laravel-go-server/services"
	"github.com/dawnim/laravel-go-server/support/identity"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/notification"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/community"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/models"
	"app/notifications"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	catalog := routes.Catalog()
	return laravel.Options{
		Packages: []laravel.Package{
			admin.New(func(a *admin.Admin) {
				a.Catalog = catalog
				a.Application = Options
				a.Resources = routes.Resources
				a.Menus = routes.Menus
				a.Options = []adminservices.OptionGroup{{
					Name: "应用更新",
					Options: []adminservices.Option{
						{Key: "app_update.enabled", Label: "开启热更新", Type: "boolean", Default: true},
						{Key: "app_update.android_latest", Label: "Android 最新版本", Type: "text"},
						{Key: "app_update.android_min", Label: "Android 最低版本", Type: "text"},
						{Key: "app_update.ios_latest", Label: "iOS 最新版本", Type: "text"},
						{Key: "app_update.ios_min", Label: "iOS 最低版本", Type: "text"},
					},
				}}
				a.TelegramGroups = []adminservices.TelegramGroup{{
					Key: "bbs", Label: "社区通知群",
					Events: []adminservices.Choice{{Value: "topic", Label: "新增长帖"}},
				}}
				a.FileResources = community.FileResources
				a.DeviceUsers = community.DeviceUsers
				a.UserSession = models.ValidSession
				a.PrivateChannel = routes.PrivateChannel
			}),
			identity.Users[models.User]{ID: func(u models.User) int64 { return u.ID }},
		},
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Bare:   routes.Admin(catalog),
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.EncryptCookies{Except: []string{"bbs_locale"}})
		},
		Translations:         lang.Files,
		Views:                resources.Views,
		NotificationChannels: []notification.Channel{notifications.Inbox},
		Drivers:              []db.Driver{mysql.Driver, postgres.Driver, sqlite.Driver},
		Migrations:           migrations.All,
		Schema:               schema.Dumps,
		Seeders:              seeders.All,
		Commands:             commands.All,
		Schedule:             commands.Schedule,
		Listeners:            listeners.All,
		Jobs:                 jobs.All,
		Services:             laravel.BuildServices(services.New),
	}
}
