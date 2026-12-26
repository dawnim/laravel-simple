package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"github.com/dawnim/laravel-go-server/jobs"
	admin "github.com/dawnim/laravel-go-server/models"
	"github.com/dawnim/laravel-go-server/services"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestArticlesRequireAdmin(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_PASSWORD": "testing-admin"})).Seed("admin:defaults")
	c.GetJSON("/admin/articles").AssertStatus(401)
	c.PostJSON("/admin/articles", map[string]any{}).AssertStatus(401)
	c.GetJSON("/api/articles").AssertStatus(401)
	session := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	admin := c.WithToken(session.Data["token"])
	article := admin.PostJSON("/admin/articles", map[string]any{"title": "新闻", "content": "第一版", "status": 1}).AssertOK().JSON[struct {
		Data models.Article `json:"data"`
	}]().Data
	if article.CreatedAt == 0 || article.ID == 0 {
		t.Fatal("article ID and timestamp are required")
	}
	admin.PostJSON("/admin/articles", map[string]any{"title": "草稿", "content": "第二版", "status": 2}).AssertOK()
	path := fmt.Sprintf("/admin/articles/%d", article.ID)
	admin.PatchJSON(path, map[string]any{"title": "公开新闻"}).AssertOK().AssertJSONPath("data.content", "第一版")
	admin.GetJSON("/admin/articles?keyword=公开").AssertOK().AssertJSONPath("data.total", 1)
	password, err := hash.Make(c.Context(), "testing-reader")
	if err != nil {
		t.Fatal(err)
	}
	reader := c.Create(factories.User, func(u *models.User) { u.Password = password })
	api := c.PostJSON("/api/login", map[string]string{"email": reader.Email, "password": "testing-reader"}).AssertOK().JSON[map[string]any]()
	viewer := c.WithToken(api["token"].(string))
	viewer.GetJSON("/api/articles?status=2").AssertOK().AssertDontSee("created_by").AssertDontSee("department_id").
		AssertJSONPath("data.channel", "文章").AssertJSONPath("data.total", 1).AssertJSONPath("data.items.0.title", "公开新闻")
	viewer.GetJSON(path).AssertStatus(401)
	admin.GetJSON("/admin/settings/options").AssertOK().AssertDontSee("articles.")
	admin.PutJSON("/admin/settings/options", map[string]any{"values": map[string]any{"articles.enabled": false}}).AssertUnprocessable()
	if err := services.SaveGroup(c.Context(), "articles", db.NewJSON(map[string]string{"enabled": "true", "channel": "资讯"})); err != nil {
		t.Fatal(err)
	}
	viewer.GetJSON("/api/articles").AssertOK().AssertJSONPath("data.channel", "资讯")
	if err := services.SaveGroup(c.Context(), "articles", db.NewJSON(map[string]bool{"enabled": false})); err != nil {
		t.Fatal(err)
	}
	admin.GetJSON("/admin/settings/options").AssertOK().AssertDontSee("articles.")
	viewer.GetJSON("/api/articles").AssertStatus(404)
	admin.DeleteJSON(path).AssertOK()
	admin.GetJSON(path).AssertStatus(404)
}

func TestArticleScopesArePerActionAndApplyInWorkers(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"FILESYSTEM_DISK": "local"}), laraveltest.FakeDisk("local"))
	ctx := c.Context()
	department := func(code string, parent int64) int64 {
		t.Helper()
		dep := admin.AdminDepartment{Name: code, Code: code, Status: 1, ParentID: parent}
		if err := model.Create(ctx, &dep); err != nil {
			t.Fatal(err)
		}
		return dep.ID
	}
	parent := department("parent", 0)
	child := department("child", parent)
	other := department("other", 0)
	role := func(scope string, permissions ...string) int64 {
		t.Helper()
		r := admin.AdminRole{Name: scope, Code: scope, Scope: scope, DepartmentIDs: db.NewJSON([]int64{child}), Status: 1, Permissions: db.NewJSON(permissions)}
		if err := model.Create(ctx, &r); err != nil {
			t.Fatal(err)
		}
		return r.ID
	}
	exporter := role("department", "app.articles.export")
	ids := []int64{
		role("all", "admin.users.index"),
		role("tree", "app.articles.index"),
		role("self", "app.articles.store", "app.articles.update", "app.articles.import"),
		role("custom", "app.articles.destroy"),
		exporter,
	}
	editor := admin.AdminUser{Username: "editor", Name: "editor", Status: 1, DepartmentID: parent, RoleIDs: db.NewJSON(ids)}
	if err := model.Create(ctx, &editor); err != nil {
		t.Fatal(err)
	}
	token, err := services.StartSession(ctx, editor.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	client := c.WithToken(token)
	const base = "/admin/articles"
	create := func(title string, departmentID int64) int64 {
		t.Helper()
		item := models.Article{Title: title, Content: "正文", Status: 1}
		if err := model.Create(auth.WithUser(ctx, &admin.AdminUser{ID: editor.ID + 1, DepartmentID: departmentID}), &item); err != nil {
			t.Fatal(err)
		}
		return item.ID
	}
	peer := create("同部门", parent)
	sub := create("下级部门", child)
	outside := create("其他部门", other)
	mine := client.PostJSON(base, map[string]any{"title": "我创建的", "content": "正文", "status": 1}).AssertOK().JSON[struct {
		Data models.Article `json:"data"`
	}]().Data
	c.AssertDatabaseHas("articles", db.Values{"id": mine.ID, "created_by": editor.ID, "department_id": parent})
	path := func(id int64) string { return fmt.Sprintf("%s/%d", base, id) }
	client.GetJSON(base).AssertOK().AssertJSONPath("data.total", 3).AssertDontSee("其他部门")
	client.GetJSON(path(sub)).AssertOK()
	client.GetJSON(path(outside)).AssertStatus(404)
	client.PatchJSON(path(peer), map[string]string{"title": "越权"}).AssertStatus(404)
	client.PutJSON(path(outside), map[string]any{"title": "越权", "content": "正文", "status": 1}).AssertStatus(404)
	client.PatchJSON(path(mine.ID), map[string]string{"content": "本人修改"}).AssertOK()
	c.AssertDatabaseMissing("articles", db.Values{"title": "越权"})
	client.DeleteJSON(fmt.Sprintf("%s?ids=%d,%d", base, sub, peer)).AssertStatus(404)
	c.AssertDatabaseHas("articles", db.Values{"id": sub})
	client.PostJSON(base+"/exports", map[string]any{"format": "csv"}).AssertOK().AssertSee("我创建的").AssertSee("同部门").AssertDontSee("下级部门").AssertDontSee("其他部门")

	queuetest.New(c)
	type queued struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	task := client.PostJSON(base+"/exports", map[string]any{"format": "csv", "async": true}).AssertStatus(202).JSON[queued]().Data
	c.AssertDatabaseHas("admin_transfers", db.Values{"id": task.ID, "count": 2})
	if _, err := model.Query[admin.AdminRole]().WhereEq("id", exporter).Update(ctx, db.Values{"scope": "self"}); err != nil {
		t.Fatal(err)
	}
	if err := (jobs.ProcessTransfer{ID: task.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	client.Get(fmt.Sprintf("/admin/exports/%d/download", task.ID)).AssertOK().AssertSee("我创建的").AssertDontSee("同部门").AssertDontSee("下级部门").AssertDontSee("其他部门")
	c.AssertDatabaseHas("admin_transfers", db.Values{"id": task.ID, "count": 1})
	// The union of self and custom departments is still constrained by search filters.
	custom := model.Query[admin.AdminRole]().WhereEq("scope", "custom")
	if _, err := custom.Update(ctx, db.Values{"permissions": db.NewJSON([]string{"app.articles.destroy", "app.articles.export"})}); err != nil {
		t.Fatal(err)
	}
	client.PostJSON(base+"/exports", map[string]any{"format": "csv"}).AssertOK().AssertSee("我创建的").AssertSee("下级部门").AssertDontSee("同部门").AssertDontSee("其他部门")
	client.PostJSON(base+"/exports", map[string]any{"format": "csv", "keyword": "下级"}).AssertOK().AssertSee("下级部门").AssertDontSee("我创建的")
	client.DeleteJSON(path(sub)).AssertOK()
	client.DeleteJSON(path(mine.ID)).AssertStatus(404)

	header := client.Get(base + "/import-template?format=csv").AssertOK().Body
	file := webtest.File{Field: "file", Name: "文章.csv", Content: []byte(header + "队列导入,正文,1\n")}
	task = client.Upload(base+"/imports", url.Values{"confirm": {"1"}, "async": {"1"}}, file).AssertStatus(202).JSON[queued]().Data
	if err := (jobs.ProcessTransfer{ID: task.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("articles", db.Values{"title": "队列导入", "created_by": editor.ID, "department_id": parent})
}
