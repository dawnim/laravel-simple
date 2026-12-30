package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	admin "github.com/dawnim/laravel-go-server/models"

	"app/tests"
)

func TestAdminAttachments(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_PASSWORD":  "testing-admin",
		"FILESYSTEM_DISK": "local",
	}), laraveltest.FakeDisk("local"))
	c.Seed("admin:defaults")
	login := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	client := c.WithToken(login.Data["token"])
	attachment := client.Upload("/admin/attachments", nil, webtest.File{Field: "file", Name: "说明.txt", Content: []byte("private attachment")}).AssertOK().JSON[struct {
		Data admin.AdminAttachment `json:"data"`
	}]().Data
	c.Get(attachment.URL).AssertStatus(401)
	client.Get(attachment.URL).AssertOK().AssertSee("private attachment")
}
