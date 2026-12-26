package feature_test

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/dawnim/laravel-go-server/support/geoip"
	"github.com/dawnim/laravel-go-server/support/identity"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func TestForumUserNumber(t *testing.T) {
	c := tests.New(t)
	user, id := forumUser(c, "river")
	codec, err := identity.Load(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	number, err := codec.ID2Big(id)
	if err != nil || len(number) < 7 || strings.Contains(number, "4") {
		t.Fatal(number, err)
	}
	user.GetJSON("/api/profile").AssertOK().AssertJSONPath("unique_id", number)
	user.GetJSON("/api/bbs/users?keyword="+number).AssertOK().AssertJSONPath("items.0.unique_id", number)
	user.PatchJSON("/api/bbs/me", map[string]string{"name": "溪流"}).AssertOK()
	c.GetJSON("/api/bbs/users/@river").AssertOK().AssertJSONPath("unique_id", number)
	row, err := db.Table("admin_settings").WhereEq("key", identity.SettingKey).Value[string](c.Context(), "val")
	if err != nil || strings.Contains(row, codec.Key) {
		t.Fatal("用户编号配置应加密保存", err)
	}
}

func TestPublishedRegion(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "127.0.0.1", "GEOIP_DIRECTORY": t.TempDir()}))
	laravel.ServicesOf[*geoip.Manager](c.Context()).Extend(func(_ context.Context, ip netip.Addr, result *geoip.Result) error {
		switch ip.String() {
		case "223.5.5.5":
			result.CountryCode, result.Country, result.Province, result.City = "CN", "中国", "浙江省", "杭州市"
		case "2001:4860:4860::8888":
			result.CountryCode, result.Country = "US", "美国"
		}
		return nil
	})
	user, _ := forumUser(c, "june")
	proxy := user.WithIP("127.0.0.1").WithHeader("X-Forwarded-For", "223.5.5.5")
	dynamic := proxy.PostJSON(feed, map[string]any{"board_id": 1, "text": "短动态", "request_id": "a"}).AssertOK().AssertJSONPath("region", "浙江省").AssertDontSee("杭州市").AssertDontSee("223.5.5.5").JSON[models.Topic]()
	other := user.WithIP("2001:4860:4860::8888").WithHeader("X-Forwarded-For", "223.5.5.5")
	other.PostJSON(feed, map[string]any{"board_id": 1, "title": "长帖", "content": "正文", "request_id": "b"}).AssertOK().AssertJSONPath("region", "美国")
	path := fmt.Sprintf("%s/%d", feed, dynamic.ID)
	other.PatchJSON(path, map[string]string{"text": "修改动态"}).AssertOK().AssertJSONPath("region", "浙江省")
	c.GetJSON(path).AssertOK().AssertJSONPath("region", "浙江省")
	c.GetJSON(feed).AssertOK().AssertJSONPath("items.0.region", "美国")
	user.WithIP("10.0.0.8").PostJSON(feed, map[string]any{"board_id": 1, "text": "内网", "request_id": "c"}).AssertOK().AssertJSONPath("region", "")
}
