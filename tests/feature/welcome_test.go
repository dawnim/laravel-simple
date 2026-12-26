package feature_test

import (
	"testing"

	"app/tests"
)

func TestAdminEntry(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().AssertSee("青屿社区")
	client.Get("/admin/").AssertOK().AssertSee("管理后台")
	client.GetJSON("/admin/me").AssertStatus(401)
}
