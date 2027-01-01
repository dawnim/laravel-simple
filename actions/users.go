package actions

import (
	"cmp"
	"context"

	"github.com/dawnim/laravel-go-server/support/clientip"
	"github.com/dawnim/laravel-go-server/support/geoip"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

func Users(ctx context.Context, ids []int64) (map[int64]models.Profile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	users, err := models.LoadProfiles(ctx, models.Profiles().WhereIn("id", ids))
	out := make(map[int64]models.Profile, len(users))
	for _, u := range users {
		out[u.ID] = u
	}
	return out, err
}

func RequestRegion(r *web.Request) string {
	location, err := geoip.Lookup(r, clientip.IP(r))
	if err != nil {
		return ""
	}
	return cmp.Or(location.City, location.Province, location.Country)
}

func CanPost(ctx context.Context) error {
	if until := models.CurrentUser(ctx).MutedUntil; until != nil && *until > date.Now(ctx).Unix() {
		return web.Errorf(403, "账号禁言中")
	}
	return nil
}

func LobbyEnabled(ctx context.Context) bool {
	row, err := db.Table("admin_settings").WhereEq("key", "bbs").Value[db.JSON[struct {
		Lobby bool `json:"lobby"`
	}]](ctx, "val")
	return db.IsNotFound(err) || err == nil && row.V.Lobby
}
