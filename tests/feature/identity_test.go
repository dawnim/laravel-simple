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
	c, manager := communityAdmin(t)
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
	user.PatchJSON("/api/bbs/me", map[string]string{"name": "溪流", "unique_id": "1234567"}).
		AssertOK().AssertJSONPath("name", "溪流").AssertJSONPath("unique_id", number)
	manager.PatchJSON(fmt.Sprintf("%s/users/%d", community, id), map[string]string{"name": "清溪", "unique_id": "7654321"}).AssertOK()
	c.GetJSON("/api/bbs/users/@river").AssertOK().AssertJSONPath("name", "清溪").AssertJSONPath("unique_id", number)
	row, err := db.Table("admin_settings").WhereEq("key", identity.SettingKey).Value[string](c.Context(), "val")
	if err != nil || strings.Contains(row, codec.Key) {
		t.Fatal("用户编号配置应加密保存", err)
	}
}

func regionClient(t *testing.T) *laraveltest.Client {
	c := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "127.0.0.1", "GEOIP_DIRECTORY": t.TempDir()}))
	laravel.ServicesOf[*geoip.Manager](c.Context()).Extend(func(_ context.Context, ip netip.Addr, result *geoip.Result) error {
		switch ip.String() {
		case "223.5.5.5":
			result.CountryCode, result.Country, result.Province, result.City = "CN", "中国", "浙江省", "杭州市"
		case "2001:4860:4860::8888":
			result.CountryCode, result.Country, result.City = "US", "美国", "纽约"
		case "8.8.8.8":
			result.CountryCode, result.Country = "US", "美国"
		case "1.1.1.1":
			result.CountryCode, result.Country, result.Province = "AU", "澳大利亚", "昆士兰"
		}
		return nil
	})
	return c
}

func TestProfileLoginRegion(t *testing.T) {
	c := regionClient(t)
	user, id := forumUser(c.WithIP("127.0.0.1").WithHeader("X-Forwarded-For", "223.5.5.5"), "june")
	const path = "/api/bbs/users/@june"
	user.GetJSON("/api/profile").AssertOK().AssertJSONPath("login_region", "杭州市")
	c.GetJSON(path).AssertOK().AssertJSONPath("login_region", "杭州市").AssertDontSee("223.5.5.5")
	user.GetJSON("/api/bbs/users?keyword=june").AssertOK().AssertJSONMissingPath("items.0.login_region")
	user.PatchJSON("/api/bbs/me", map[string]string{"login_region": "北京"}).AssertOK().AssertJSONPath("login_region", "杭州市")

	login := map[string]string{"email": "june", "password": "bad"}
	c.WithIP("1.1.1.1").PostJSON("/api/login", login).AssertStatus(401)
	c.GetJSON(path).AssertOK().AssertJSONPath("login_region", "杭州市")
	login["password"] = "pass1234"
	c.WithIP("2001:4860:4860::8888").PostJSON("/api/login", login).AssertOK()
	c.Get(fmt.Sprintf("/u/%d", id)).AssertOK().AssertSee("纽约").AssertDontSee("2001:4860:4860::8888")
	user.WithIP("8.8.8.8").PostJSON(feed, map[string]any{"board_id": 1, "text": "旅途", "request_id": "trip"}).AssertOK().AssertJSONPath("region", "美国")
	c.GetJSON(path).AssertOK().AssertJSONPath("login_region", "纽约")
	c.WithIP("10.0.0.8").PostJSON("/api/login", login).AssertOK()
	c.GetJSON(path).AssertOK().AssertJSONMissingPath("login_region")
}

func TestPublishedRegion(t *testing.T) {
	c := regionClient(t)
	user, _ := forumUser(c, "june")
	proxy := user.WithIP("127.0.0.1").WithHeader("X-Forwarded-For", "223.5.5.5")
	dynamic := proxy.PostJSON(feed, map[string]any{"board_id": 1, "text": "短动态", "request_id": "a"}).AssertOK().AssertJSONPath("region", "杭州市").AssertDontSee("浙江省").AssertDontSee("223.5.5.5").JSON[models.Topic]()
	other := user.WithIP("2001:4860:4860::8888").WithHeader("X-Forwarded-For", "223.5.5.5")
	other.PostJSON(feed, map[string]any{"board_id": 1, "title": "长帖", "content": "正文", "request_id": "b"}).AssertOK().AssertJSONPath("region", "纽约").AssertDontSee("美国")
	path := fmt.Sprintf("%s/%d", feed, dynamic.ID)
	other.PatchJSON(path, map[string]string{"text": "修改动态"}).AssertOK().AssertJSONPath("region", "杭州市")
	c.GetJSON(path).AssertOK().AssertJSONPath("region", "杭州市")
	c.GetJSON(feed).AssertOK().AssertJSONPath("items.0.region", "纽约")
	user.WithIP("1.1.1.1").PostJSON(feed, map[string]any{"board_id": 1, "text": "无城市", "request_id": "d"}).AssertOK().AssertJSONPath("region", "昆士兰")
	user.WithIP("8.8.8.8").PostJSON(feed, map[string]any{"board_id": 1, "text": "仅国家", "request_id": "e"}).AssertOK().AssertJSONPath("region", "美国")
	user.WithIP("10.0.0.8").PostJSON(feed, map[string]any{"board_id": 1, "text": "内网", "request_id": "c"}).AssertOK().AssertJSONPath("region", "")
}
