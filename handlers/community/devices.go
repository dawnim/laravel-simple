package community

import (
	"context"

	"github.com/dawnim/laravel-go-server/services"
	"go.laravel.com/db"

	"app/models"
)

var DeviceUsers = services.DeviceUsers{
	Bind: func(ctx context.Context, deviceID int64, platform string) (int64, error) {
		user := models.CurrentUser(ctx)
		if user == nil {
			return 0, nil
		}
		// 每个登录会话只绑定一次。并发恢复和重复上报不会增加登录次数。
		sessions := db.Table("user_tokens").WhereEq("id", user.SessionID).WhereEq("device_id", 0)
		switch platform {
		case "web", "weapp", "pwa":
			sessions = sessions.WhereIn("platform", []string{"", "pwa"})
		default:
			sessions = sessions.WhereEq("platform", platform)
		}
		n, err := sessions.Update(ctx, db.Values{"device_id": deviceID})
		if err != nil || n == 0 {
			return 0, err
		}
		return user.ID, nil
	},
	Resolve: func(ctx context.Context, number string) (int64, error) {
		return db.Table("users").WhereEq("unique_id", number).Value[int64](ctx, "id")
	},
	Lookup: func(ctx context.Context, deviceID int64, ids []int64) (map[int64]services.DeviceAccount, error) {
		users, err := db.Table("users").WhereIn("id", ids).Select("id", "unique_id", "name").Get[models.Profile](ctx)
		if err != nil {
			return nil, err
		}
		active, err := models.ActiveTokens(ctx).WhereEq("user_tokens.device_id", deviceID).Distinct().Pluck[int64](ctx, "user_tokens.user_id")
		if err != nil {
			return nil, err
		}
		out := make(map[int64]services.DeviceAccount, len(users))
		for _, user := range users {
			out[user.ID] = services.DeviceAccount{UniqueID: user.UniqueID, Name: user.Name}
		}
		for _, id := range active {
			u := out[id]
			u.Active = true
			out[id] = u
		}
		return out, nil
	},
}
