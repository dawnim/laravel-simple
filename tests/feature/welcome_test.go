package feature_test

import (
	"testing"

	"app/tests"
)

func TestAdminEntry(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().AssertSee("青屿社区").AssertDontSeeHTML(`class="forum-start"`)
	client.Get("/messages/chat").AssertOK().AssertSeeHTML(`class="channels"`).AssertSeeHTML(`class="skeleton"`).AssertDontSeeHTML(`class="forum-start"`)
	client.Get("/admin/").AssertOK().AssertTitle("青屿Admin").AssertSeeHTML(`id="admin-launch"`)
	client.GetJSON("/admin/me").AssertStatus(401)
}
