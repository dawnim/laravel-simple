package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func forumUser(c *laraveltest.Client, username string) (*laraveltest.Client, int64) {
	result := c.PostJSON("/api/register", map[string]string{"username": username, "name": username, "email": username + "@example.com", "password": "pass1234"}).AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	user := c.WithToken(result.Token)
	return user, user.GetJSON("/api/profile").AssertOK().JSON[struct {
		ID int64 `json:"id"`
	}]().ID
}

func TestForumProfiles(t *testing.T) {
	c := tests.New(t)
	u, id := forumUser(c, "linye")
	u.PatchJSON("/api/bbs/me", map[string]string{"name": "林也"}).AssertOK()
	c.GetJSON("/api/bbs/users/@linye").AssertOK().AssertJSONPath("name", "林也").AssertJSONMissingPath("email")
	c.GetJSON("/api/bbs/users?keyword=lin").AssertStatus(401)
	u.GetJSON("/api/bbs/users?keyword=lin").AssertOK().AssertJSONPath("items.0.id", id)
	u.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0).AssertJSONPath("lobby_enabled", true)
}
