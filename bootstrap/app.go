package bootstrap

import (
	admin "github.com/dawnim/laravel-go-server"
	"github.com/dawnim/laravel-go-server/support/identity"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/notification"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/notifications"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			admin.New(func(a *admin.Admin) {
				a.Application = Options
				a.Resources = routes.Admin
				a.Menus = routes.CommunityMenus
				a.UserSession = models.ValidSession
				a.PrivateChannel = routes.PrivateChannel
			}),
			identity.Users[models.User]{ID: func(u models.User) int64 { return u.ID }},
		},
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
			Bare:   routes.Community,
		},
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
