package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestIdentityIsolation(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_PASSWORD": "testing-admin"}))
	c.Seed("admin:defaults")
	password, err := hash.Make(c.Context(), "testing-user")
	if err != nil {
		t.Fatal(err)
	}
	user := c.Create(factories.User, func(u *models.User) { u.Password = password })
	api := c.PostJSON("/api/login", map[string]string{"email": user.Email, "password": "testing-user"}).AssertOK().JSON[map[string]any]()
	adminLogin := c.PostJSON("/admin/login", map[string]string{"username": "admin", "password": "testing-admin"}).AssertOK().JSON[struct {
		Data map[string]string `json:"data"`
	}]()
	client := c.WithToken(api["token"].(string))
	client.GetJSON("/api/profile").AssertOK().AssertJSONPath("email", user.Email).AssertJSONMissingPath("password")
	client.GetJSON("/admin/me").AssertStatus(401)
	c.WithToken(adminLogin.Data["token"]).GetJSON("/api/profile").AssertStatus(401)
	client.PostJSON("/api/logout", nil).AssertStatus(204)
	client.GetJSON("/api/profile").AssertStatus(401)
}

func TestForumLoginByUsernameOrEmail(t *testing.T) {
	c := tests.New(t)
	_, id := forumUser(c, "linye")
	for _, account := range []string{" LinYe ", "LINYE@Example.com"} {
		body := map[string]string{"email": account, "password": "pass1234"}
		session := c.PostJSON("/api/login", body).AssertOK().JSON[struct {
			Token string `json:"token"`
		}]()
		c.WithToken(session.Token).GetJSON("/api/profile").AssertOK().AssertJSONPath("unique_id", publicUID(c, id)).AssertJSONMissingPath("id")
		body["password"] = "incorrect"
		c.PostJSON("/api/login", body).AssertStatus(401)
	}
	c.PostJSON("/api/login", map[string]string{"email": " ", "password": "pass1234"}).AssertStatus(422)
}

func TestForumIdentityReadsPrimary(t *testing.T) {
	// 两个独立的内存库模拟读库尚未同步。RefreshDatabase 会把整个测试放在主库事务中。
	c := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:", "DB_WRITE_URL": "", "DB_READ_HOSTS": "sqlite://:memory:",
		"CACHE_STORE": "memory", "SESSION_DRIVER": "memory", "BCRYPT_ROUNDS": "4",
		"QUEUE_CONNECTION": "sync", "BROADCAST_CONNECTION": "discard",
	}))
	c.Command("migrate --force").AssertSuccessful()
	alice, uid := forumUser(c, "alice")
	alice.GetJSON(webPushAPI).AssertOK().AssertJSONPath("endpoint", "")
	c.PostJSON("/api/register", map[string]string{"username": "alice", "name": "alice", "email": "other@example.com", "password": "pass1234"}).AssertStatus(409)
	mobileLogin(c, "alice", "pwa").GetJSON("/api/profile").AssertOK().AssertJSONPath("unique_id", publicUID(c, uid)).AssertJSONMissingPath("id")
	alice.PostJSON("/api/logout", nil).AssertStatus(204)
	alice.GetJSON("/api/profile").AssertStatus(401)
}

func TestForumSessionRenewal(t *testing.T) {
	c := tests.New(t).FreezeSecond()
	client, uid := forumUser(c, "alice")
	expires := c.Now().Add(90 * 24 * time.Hour)
	c.Travel(24*time.Hour - time.Second)
	client.GetJSON("/api/profile").AssertOK()
	c.AssertDatabaseHas("user_tokens", db.Values{"user_id": uid, "expires_at": expires.Unix()})
	c.Travel(time.Second)
	client.GetJSON("/api/profile").AssertOK()
	c.AssertDatabaseHas("user_tokens", db.Values{"user_id": uid, "expires_at": c.Now().Add(90 * 24 * time.Hour).Unix()})

	// 模拟升级前签发的网页令牌，在原有效期内访问即可续期。
	if _, err := db.Table("user_tokens").WhereEq("user_id", uid).Update(c.Context(), db.Values{"expires_at": c.Now().Add(time.Hour).Unix()}); err != nil {
		t.Fatal(err)
	}
	c.Travel(time.Hour - time.Second)
	client.GetJSON("/api/profile").AssertOK()
	c.AssertDatabaseHas("user_tokens", db.Values{"user_id": uid, "expires_at": c.Now().Add(90 * 24 * time.Hour).Unix()})
}

func TestInactiveForumSession(t *testing.T) {
	c := tests.New(t).FreezeSecond()
	client, uid := forumUser(c, "alice")
	ctx := c.Context()
	sid, err := db.Table("user_tokens").WhereEq("user_id", uid).Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	channel, member := "user."+publicUID(c, uid), (models.User{SessionID: sid}).MemberID()
	if !models.ValidSession(ctx, channel, member) {
		t.Fatal("有效会话应可加入本人频道")
	}
	if models.ValidSession(ctx, fmt.Sprintf("user.%d", uid), member) || models.ValidSession(ctx, channel, fmt.Sprintf("user-%d-%d", uid, sid)) {
		t.Fatal("不能用内部用户主键订阅频道")
	}
	q := db.Table("users").WhereEq("id", uid)
	if _, err = q.Update(ctx, db.Values{"status": 2}); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/profile").AssertStatus(401)
	c.PostJSON("/api/login", map[string]string{"email": "alice", "password": "pass1234"}).AssertStatus(401)
	if models.ValidSession(ctx, channel, member) {
		t.Fatal("账号停用后会话应失效")
	}
	if _, err = q.Update(ctx, db.Values{"status": 1}); err != nil {
		t.Fatal(err)
	}
	c.Travel(90 * 24 * time.Hour)
	client.GetJSON("/api/profile").AssertStatus(401)
	if models.ValidSession(c.Context(), channel, member) {
		t.Fatal("过期会话不能加入频道")
	}
}
