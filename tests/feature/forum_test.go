package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func forumUser(c *laraveltest.Client, username string) (*laraveltest.Client, int64) {
	result := c.PostJSON("/api/register", map[string]string{"username": username, "name": username, "email": username + "@example.com", "password": "pass1234"}).AssertOK().JSON[struct {
		Token string `json:"token"`
	}]()
	id, err := db.Table("users").WhereEq("username", username).Value[int64](db.Writer(c.Context()), "id")
	if err != nil {
		panic(err)
	}
	return c.WithToken(result.Token), id
}

func publicUID(c *laraveltest.Client, id int64) string {
	number, err := db.Table("users").WhereEq("id", id).Value[string](db.Writer(c.Context()), "unique_id")
	if err != nil {
		panic(err)
	}
	return number
}

func TestForumProfiles(t *testing.T) {
	c := tests.New(t)
	u, id := forumUser(c, "linye")
	u.PatchJSON("/api/bbs/me", map[string]string{"name": "林也"}).AssertOK()
	c.GetJSON("/api/bbs/users/@linye").AssertOK().AssertJSONPath("name", "林也").AssertJSONMissingPath("email")
	c.GetJSON("/api/bbs/users?keyword=lin").AssertStatus(401)
	u.GetJSON("/api/bbs/users?keyword=lin").AssertOK().AssertJSONPath("items.0.unique_id", publicUID(c, id)).AssertJSONMissingPath("items.0.id")
	u.GetJSON("/api/bbs/unread").AssertOK().AssertJSONPath("notifications", 0).AssertJSONPath("lobby_enabled", true)
}

func TestLobbySettings(t *testing.T) {
	c := tests.New(t)
	a, _ := forumUser(c, "linye")
	b, _ := forumUser(c, "xiaoman")
	const path = "/api/bbs/lobby/online"
	c.GetJSON(path).AssertStatus(401)
	a.GetJSON(path).AssertOK().AssertJSONPath("total", 0).AssertJSONPath("page", 1)
	a.GetJSON("/api/profile").AssertOK().AssertJSONPath("lobby_mute", 1).AssertJSONPath("lobby_mention_mute", 0)
	a.PatchJSON("/api/bbs/me", map[string]int{"lobby_mute": 0}).AssertOK().AssertJSONPath("lobby_mute", 0)
	a.PatchJSON("/api/bbs/me", map[string]int{"lobby_mention_mute": 1}).AssertOK()
	a.PatchJSON("/api/bbs/me", map[string]int{"lobby_mute": 2}).AssertStatus(422)
	a.GetJSON("/api/profile").AssertOK().AssertJSONPath("lobby_mute", 0).AssertJSONPath("lobby_mention_mute", 1)
	b.GetJSON("/api/profile").AssertOK().AssertJSONPath("lobby_mute", 1).AssertJSONPath("lobby_mention_mute", 0)
	b.GetJSON("/api/bbs/users/@linye").AssertOK().AssertJSONMissingPath("lobby_mute").AssertJSONMissingPath("lobby_mention_mute")
}
