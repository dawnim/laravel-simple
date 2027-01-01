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
	user.GetJSON("/api/profile").AssertOK().AssertJSONPath("unique_id", number).AssertJSONMissingPath("id")
	c.GetJSON("/api/bbs/users/"+number).AssertOK().AssertJSONPath("username", "river").AssertJSONMissingPath("id")
	c.GetJSON(fmt.Sprintf("/api/bbs/users/%d", id)).AssertStatus(404)
	c.Get(fmt.Sprintf("/u/%d", id)).AssertStatus(404)
	topic := user.PostJSON(feed, map[string]any{"board_id": 1, "request_id": "demo", "text": "海边"}).AssertOK().
		AssertJSONMissingPath("user_id").AssertJSONMissingPath("author.id").AssertJSONPath("author.unique_id", number).JSON[models.Topic]()
	path := fmt.Sprintf("/t/%d", topic.ID)
	user.PostJSON(fmt.Sprintf("%s/%d/replies", feed, topic.ID), map[string]string{"request_id": "reply", "content": "听风"}).AssertOK().
		AssertJSONMissingPath("user_id").AssertJSONMissingPath("author.id").AssertJSONPath("author.unique_id", number)
	c.Get(path).AssertOK().AssertSeeHTML(`href="/u/` + number + `"`).AssertDontSeeHTML(fmt.Sprintf(`href="/u/%d"`, id)).AssertDontSeeHTML(`"user_id":`)
	c.GetJSON(fmt.Sprintf("%s?user_id=%d", feed, id)).AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON(community+"/users").AssertOK().AssertJSONPath("data.items.0.id", id)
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
	c.Get(fmt.Sprintf("/u/%s", publicUID(c, id))).AssertOK().AssertSee("纽约").AssertDontSee("2001:4860:4860::8888")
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

func TestMomentPlace(t *testing.T) {
	c := regionClient(t)
	user, _ := forumUser(c, "june")
	topic := user.WithIP("223.5.5.5").PostJSON(feed, map[string]any{
		"board_id": 1, "request_id": "walk", "text": "春日散步",
		"place": " 西湖\n 断桥 ", "region": "伪造", "latitude": 30.234, "longitude": 120.123,
	}).AssertOK().AssertJSONPath("region", "杭州市").AssertJSONPath("place", "西湖 断桥").
		AssertJSONMissingPath("latitude").AssertJSONMissingPath("longitude").JSON[models.Topic]()
	path := fmt.Sprintf("%s/%d", feed, topic.ID)
	c.GetJSON(feed).AssertOK().AssertJSONPath("items.0.place", "西湖 断桥")
	c.Get(fmt.Sprintf("/t/%d", topic.ID)).AssertOK().AssertSeeHTML("西湖 断桥")
	user.PatchJSON(path, map[string]string{"text": "晚风"}).AssertOK().AssertJSONPath("place", "西湖 断桥")
	user.PatchJSON(path, map[string]string{"place": strings.Repeat("岛", 81)}).AssertStatus(422)
	user.PatchJSON(path, map[string]string{"place": "湖滨"}).AssertOK().AssertJSONPath("place", "湖滨")
	user.PatchJSON(path, map[string]string{"place": ""}).AssertOK().AssertJSONMissingPath("place").AssertJSONPath("region", "杭州市")
	user.PatchJSON(path, map[string]string{"place": "西湖"}).AssertOK()
	user.PatchJSON(path, map[string]string{"title": "游记", "content": "长文"}).AssertOK().AssertJSONMissingPath("place")
}
