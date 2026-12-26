package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"github.com/dawnim/laravel-go-server/jobs"
	admin "github.com/dawnim/laravel-go-server/models"

	"app/tests"
)

func TestAdminAttachmentsAndArticleTransfers(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_PASSWORD":  "testing-admin",
		"FILESYSTEM_DISK": "local",
	}), laraveltest.FakeDisk("local"))
	c.Seed("admin:defaults")
	c.GetJSON("/admin/articles/import-template").AssertStatus(401)
	login := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	client := c.WithToken(login.Data["token"])
	attachment := client.Upload("/admin/attachments", nil, webtest.File{Field: "file", Name: "说明.txt", Content: []byte("article attachment")}).AssertOK().JSON[struct {
		Data admin.AdminAttachment `json:"data"`
	}]().Data
	c.Get(attachment.URL).AssertStatus(401)
	client.Get(attachment.URL).AssertOK().AssertSee("article attachment")

	const base = "/admin/articles"
	header := client.Get(base + "/import-template?format=csv").AssertOK().Body
	input := webtest.File{Field: "file", Name: "文章.csv", Content: []byte(header + "公开文章,正文,1\n草稿,草稿正文,2\n")}
	client.Upload(base+"/imports", nil, input).AssertOK().AssertJSONPath("data.rows.0.0", "公开文章")
	c.AssertDatabaseCount("articles", 0)
	confirm := url.Values{"confirm": {"1"}}
	invalid := webtest.File{Field: "file", Name: "失败.csv", Content: []byte(header + "合法,内容,1\n错误,,2\n")}
	client.Upload(base+"/imports", confirm, invalid).AssertStatus(422).AssertSee("第 3 行")
	c.AssertDatabaseCount("articles", 0)
	client.Upload(base+"/imports", confirm, input).AssertOK().AssertJSONPath("data.count", 2)
	client.GetJSON(base+"?status=1").AssertOK().AssertJSONPath("data.total", 1)
	client.PostJSON(base+"/exports", map[string]any{"format": "csv", "status": 1}).AssertOK().AssertSee("公开文章").AssertDontSee("草稿")

	queue := queuetest.New(c)
	task := client.PostJSON(base+"/exports", map[string]any{"format": "csv", "async": true, "keyword": "草稿"}).AssertStatus(202).JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data
	queue.AssertPushed(func(job queuetest.Job[jobs.ProcessTransfer]) bool {
		return job.Job.ID == task.ID && job.Queue == "parallel"
	})
	link := fmt.Sprintf("/admin/exports/%d/download", task.ID)
	client.Get(link).AssertStatus(409)
	if err := (jobs.ProcessTransfer{ID: task.ID}).Handle(c.Context()); err != nil {
		t.Fatal(err)
	}
	client.Get(link).AssertOK().AssertSee("草稿正文").AssertDontSee("公开文章")
	client.GetJSON("/admin/exports").AssertOK().AssertJSONPath("data.items.0.resource", "articles")
	client.GetJSON("/admin/notifications").AssertOK().AssertJSONPath("data.items.0.path", "/exports")
}
