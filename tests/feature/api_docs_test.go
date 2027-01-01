package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/dawnim/laravel-go-server/routes"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestAPICategories(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "ADMIN_PASSWORD": "testing-admin"})).Seed("admin:defaults")
	const path = "/admin/api-docs"
	c.GetJSON(path).AssertStatus(401)
	login := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	admin := c.WithToken(login.Data["token"])
	catalog := admin.GetJSON(path).AssertOK().JSON[struct {
		Data []routes.Endpoint `json:"data"`
	}]()
	want := map[string]string{
		"GET /admin/permissions":               "后台管理 / 系统管理 / 角色管理",
		"POST /admin/positions/exports":        "后台管理 / 系统管理 / 岗位管理",
		"GET /admin/bbs/boards":                "后台管理 / 社区管理 / 版块管理",
		"PATCH /admin/bbs/lobby":               "后台管理 / 社区管理 / 聊天广场",
		"PATCH /admin/bbs/topics/{id}":         "后台管理 / 社区管理 / 主题管理",
		"PATCH /admin/bbs/replies/{id}":        "后台管理 / 社区管理 / 回复管理",
		"PATCH /admin/bbs/users/{id}/password": "后台管理 / 社区管理 / 社区用户",
		"PATCH /admin/bbs/messages/{id}":       "后台管理 / 社区管理 / 聊天广场",
		"DELETE /admin/bbs/messages/{id}":      "后台管理 / 社区管理 / 聊天广场",
		"PATCH /api/bbs/lobby/messages/{id}":   "前台应用 / 消息中心 / 聊天广场",
		"DELETE /api/bbs/lobby/messages/{id}":  "前台应用 / 消息中心 / 聊天广场",
		"GET /api/bbs/app-update":              "前台应用 / 通用服务 / 应用更新",
		"GET /api/bbs/topics/{id}":             "前台应用 / 社区内容 / 主题与动态",
		"GET /api/bbs/topics/{id}/replies":     "前台应用 / 社区内容 / 帖子回复",
		"POST /api/attachments":                "前台应用 / 通用服务 / 附件管理",
	}
	permissions := map[string][]string{
		"GET /admin/bbs/boards":                {"bbs.boards.index", "bbs.topics.move"},
		"PATCH /admin/bbs/topics/{id}":         {"bbs.topics.update"},
		"PATCH /admin/bbs/replies/{id}":        {"bbs.replies.update"},
		"PATCH /admin/bbs/users/{id}/password": {"bbs.users.password"},
		"PATCH /admin/bbs/messages/{id}":       {"bbs.messages.update"},
		"DELETE /admin/bbs/messages/{id}":      {"bbs.messages.destroy"},
	}
	for _, e := range catalog.Data {
		if e.Path == "/admin/" || strings.Contains(e.Path, "fallback") || len(e.Category) < 2 {
			t.Errorf("unexpected endpoint: %s %v", e.Path, e.Category)
		}
		key := e.Method + " " + e.Path
		if name, ok := want[key]; ok {
			if strings.Join(e.Category, " / ") != name {
				t.Errorf("%s: %v, want %s", key, e.Category, name)
			}
			delete(want, key)
		}
		if allowed, ok := permissions[key]; ok && !slices.Equal(e.Permissions, allowed) {
			t.Errorf("%s: permissions %v, want %v", key, e.Permissions, allowed)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing endpoints: %v", want)
	}
	params := url.Values{"format": {"openapi"}, "category": {"前台应用", "社区内容", "帖子回复"}}
	admin.GetJSON(path + "?" + params.Encode()).AssertOK().AssertSee("前台应用 / 社区内容 / 帖子回复").AssertSee("/api/bbs/topics/{id}/replies").AssertDontSee("/admin/").AssertDontSee("/api/bbs/boards")
}
