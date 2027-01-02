package feature_test

import (
	"slices"
	"strings"
	"testing"

	admin "github.com/dawnim/laravel-go-server/models"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/tests"
)

func TestApplicationTables(t *testing.T) {
	client := tests.New(t)
	client.Command("admin:schema check --strict").AssertSuccessful()
	ctx := client.Context()
	tables, err := schema.Tables(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		name := table.Name
		if name != "users" && name != "user_tokens" && name != "bills" && name != "score_bills" && !strings.HasPrefix(name, "bbs_") {
			continue
		}
		columns, err := schema.Columns(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(columns, func(c db.ColumnInfo) bool { return c.Name == "id" && c.AutoIncrement }) {
			t.Errorf("%s 缺少自增 id", name)
		}
		indexes, err := schema.Indexes(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(indexes, func(i db.IndexInfo) bool { return i.Primary && slices.Equal(i.Columns, []string{"id"}) }) {
			t.Errorf("%s 应以 id 为主键", name)
		}
		for _, column := range columns {
			if strings.HasSuffix(column.Name, "_at") && !strings.Contains(strings.ToLower(column.Type), "int") {
				t.Errorf("%s.%s 应使用整数时间戳", name, column.Name)
			}
		}
		keys, err := schema.ForeignKeys(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(keys) > 0 {
			t.Errorf("%s 不应创建物理外键", name)
		}
	}
}

func TestInstallationDefaults(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local", "ADMIN_PASSWORD": "testing-admin", "DEMO_USER_PASSWORD": ""}))
	c.Command("db:seed").AssertSuccessful()
	c.AssertDatabaseCount("users", 0).AssertDatabaseCount("admin_users", 1)
	c.AssertDatabaseHas("admin_departments", db.Values{"name": "技术部"})
	c.AssertDatabaseHas("admin_positions", db.Values{"name": "工程师"})
	c.AssertDatabaseCount("admin_attachment_categories", 6)
	c.AssertDatabaseHas("bbs_boards", db.Values{"name": "综合讨论", "icon": "ri:discuss-line"})
	c.AssertDatabaseHas("bbs_conversations", db.Values{"code": "lobby"})

	role, err := model.Query[admin.AdminRole]().WhereEq("code", "test").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if role.Name != "测试" || role.Scope != "all" {
		t.Fatalf("默认角色 %s，数据范围 %s", role.Name, role.Scope)
	}
	for _, action := range []string{"admin.roles.permissions", "admin.users.status", "admin.files.index", "admin.files.destroy", "bbs.boards.index", "bbs.topics.pin", "bbs.messages.manage"} {
		if !slices.Contains(role.Permissions.V, action) {
			t.Errorf("默认角色缺少 %s", action)
		}
	}
}
