package feature_test

import (
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"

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
