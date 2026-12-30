# 双因素认证

- [简介](#introduction)
- [配置](#setting-up)
- [登录时验证](#challenging-users-at-login)
- [管理双因素认证](#managing-two-factor-authentication)
    - [显示二维码](#displaying-the-qr-code)
    - [确认启用](#confirming-setup)
    - [重新生成恢复码](#regenerating-recovery-codes)
    - [停用双因素认证](#disabling-two-factor-authentication)
- [测试](#testing)

<a name="introduction"></a>
## 简介

启用双因素认证后，用户登录时除了输入密码，还要提供手机验证器生成的六位验证码。即使密码泄露，别人也无法仅凭密码登录。用户无法使用验证器时，可以改用一枚恢复码。

Laravel 生成绑定验证器的二维码，并校验动态验证码和恢复码。应用需要提供两个页面。用户在设置页管理验证器，在登录验证页输入验证码完成登录。

<a name="setting-up"></a>
## 配置

配置好[会话认证](authentication.md)后，通过[迁移](migrations.md)在 `users` 表中添加可为空的文本列。

```go
db.From(ctx).Schema().Alter(ctx, "users", func(table *db.Blueprint) {
	table.Text("two_factor").Nullable()
})
```

在 `models/user.go` 的 `User` 模型中添加对应字段，并用值接收者实现 `auth.TwoFactorAuthenticatable` 接口。这个[加密字段](encryption.md)保存验证器密钥和尚未使用的恢复码。用户确认启用前，字段值为 `nil`。

```go
package models

import (
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

type User struct {
	ID            int64                                       `json:"id"`
	Name          string                                      `json:"name"`
	Email         string                                      `json:"email"`
	Password      string                                      `json:"-"`
	RememberToken *string                                     `json:"-"`
	TwoFactor     *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	// ...
}

func (u User) TwoFactorAccount() string {
	return u.Email
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}
```

`TwoFactorAccount` 返回用户扫码后在验证器中看到的账号名称，通常是邮箱地址。调用 `auth.HasTwoFactor(user)` 可检查用户是否启用双因素认证。确认启用前，该方法返回 `false`。

<a name="challenging-users-at-login"></a>
## 登录时验证

可以沿用原来的[登录处理器](authentication.md#attempting-a-login)。用户已启用双因素认证时，`auth.Attempt` 发起验证并返回 `auth.ErrTwoFactorRequired`。在验证码通过前，用户仍是访客。返回 `web.Fail(err)` 时，浏览器请求会重定向到 `two-factor.challenge` 路由，JSON 请求则收到 `{"two_factor": true}`。如果处理器会记录或统计登录失败次数，请用 `errors.Is(err, auth.ErrTwoFactorRequired)` 排除等待验证的请求。

直接调用 `auth.Login` 会立即让用户登录。在[重置密码后](passwords.md#logging-the-user-in-after-a-reset)等需要手动登录的场景，使用 `auth.LoginWithTwoFactor(r, user, false)`，让已启用双因素认证的用户继续输入验证码。

在 `routes/web.go` 中将验证路由和登录路由放在一起。把 GET 路由命名为 `two-factor.challenge`，用户提交密码后 Laravel 会将其重定向到这里。

```go
route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
	route.Get("/two-factor-challenge", twofactor.ShowChallenge).Name("two-factor.challenge")
	route.Post("/two-factor-challenge", twofactor.Challenge)
})
```

在 `http/handlers/twofactor/twofactor.go` 中，先用 `auth.ChallengedUser[models.User](r)` 检查是否有待验证的用户，再显示表单。将用户提交的验证码传给 `auth.CompleteTwoFactorChallenge`。

```go
package twofactor

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func ShowChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge", inertia.Props{})
}

type ChallengeForm struct {
	Code string `json:"code"`
}

func (f *ChallengeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required))
}

func Challenge(r *web.Request) *web.Response {
	form, err := r.Validate[ChallengeForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.CompleteTwoFactorChallenge(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
```

验证表单使用文本输入框，方便用户输入以零开头的验证码或粘贴恢复码。每个码只能使用一次。验证失败时，Laravel 不会将 `code` 暂存到上次输入的数据中。验证通过后，Laravel 会让用户登录，并沿用登录表单中的“记住我”选项。

在 `code` 字段旁显示验证错误。每个账号每分钟最多尝试五次，重新发起登录也不会重置次数。验证请求十分钟后过期，此时 `auth.ChallengedUser` 返回 `nil`。请在登录页显示会话中的 `status` 消息，解释为什么需要重新登录。

登录请求要求返回 JSON 时，Laravel 返回 `{"two_factor": true}`。客户端应使用同一会话将验证码提交到验证路由。验证码无效时返回 `422`，尝试过多时返回 `429`。验证成功后的响应由处理器决定，例如可以将上面的重定向改为 JSON 响应。

<a name="managing-two-factor-authentication"></a>
## 管理双因素认证

在 `routes/web.go` 中注册安全设置路由，供用户启用、确认或停用双因素认证，以及查看恢复码。这些操作涉及敏感的账号设置，可使用 `auth.RequirePassword` 中间件要求用户[确认密码](authentication.md#password-confirmation)。

```go
route.Middleware(auth.RequirePassword{}).Group(func(route *routing.Router) {
	route.Get("/settings/two-factor", twofactor.Show)
	route.Post("/settings/two-factor", twofactor.Enable)
	route.Post("/settings/two-factor/confirm", twofactor.Confirm)
	route.Post("/settings/two-factor/recovery-codes", twofactor.RegenerateRecoveryCodes)
	route.Delete("/settings/two-factor", twofactor.Disable)
})
```

下面依次实现这些处理器。

<a name="displaying-the-qr-code"></a>
### 显示二维码

用户选择启用双因素认证时，调用 `auth.EnableTwoFactor` 开始设置。Laravel 将待确认的设置保存在会话中，刷新页面仍会显示同一个二维码。在 `http/handlers/twofactor/twofactor.go` 中把二维码和手动设置密钥传给页面。

```go
func Enable(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	var setup any
	if pending != nil {
		svg, err := pending.QRCodeSVG()
		if err != nil {
			return web.Fail(err)
		}

		setup = map[string]string{
			"qrCode": svg,
			"key":    pending.Secret(),
		}
	}

	var recoveryCodes any
	if credentials := user.TwoFactorCredentials(); credentials != nil {
		recoveryCodes = credentials.RecoveryCodes()
	}

	return inertia.Render("Settings/TwoFactor", inertia.Props{
		"setup":         setup,
		"recoveryCodes": recoveryCodes,
	})
}
```

如果有 `setup`，显示 SVG 二维码，提示用户用验证器扫码。无法扫码时可手动输入设置密钥。`recoveryCodes` 为 `null` 表示尚未启用双因素认证，空列表则表示恢复码已全部用完。

使用 Inertia 时，启用[历史记录加密](inertia.md#history-encryption)，并在退出登录时清除历史记录，防止通过浏览器后退按钮再次看到这些信息。

<a name="confirming-setup"></a>
### 确认启用

在要求用户登录时输入验证码之前，先确认验证器能正常生成验证码。让用户输入验证器显示的第一个验证码，再将其传给 `auth.ConfirmTwoFactor`。

```go
type ConfirmTwoFactor struct {
	Code string `json:"code"`
}

func (ConfirmTwoFactor) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *ConfirmTwoFactor) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required))
}

func Confirm(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmTwoFactor]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

验证通过后，Laravel 启用双因素认证并生成八枚恢复码。`Confirm` 会重定向回设置页。此时，可通过 `user.TwoFactorCredentials()` 的 `RecoveryCodes()` 方法获取恢复码。

```go
if credentials := user.TwoFactorCredentials(); credentials != nil {
	codes := credentials.RecoveryCodes()
	// ...
}
```

建议仅在用户刚确认启用，或主动选择查看、重新生成恢复码时显示恢复码。请提醒用户将恢复码保存在没有手机也能取用的安全位置。

<a name="regenerating-recovery-codes"></a>
### 重新生成恢复码

用户遗失恢复码或用完最后一枚时，调用 `auth.RegenerateRecoveryCodes`。新恢复码生成后，原有恢复码立即失效。

```go
func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

<a name="disabling-two-factor-authentication"></a>
### 停用双因素认证

调用 `auth.DisableTwoFactor` 可以取消尚未确认的设置或停用双因素认证。如果用户已确认启用，Laravel 会删除验证器密钥和剩余恢复码，并让用户退出其他浏览器会话。

```go
func Disable(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

绑定新手机前需要先停用双因素认证。已启用时调用 `auth.EnableTwoFactor` 不会生成新二维码。用户[重新启用](#displaying-the-qr-code)时，请提示他们用新手机扫码并[确认启用](#confirming-setup)。确认之前，仅凭密码即可登录。

<a name="testing"></a>
## 测试

无需扫码也能测试绑定流程。对发起设置时的响应调用 `TwoFactorCode`，即可取到验证器此刻应显示的六位验证码。测试客户端会在请求之间保留 Cookie，Laravel 因而能在同一会话中找到待确认的设置。

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanEnableTwoFactor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	setup := client.ActingAs(&user).
		PasswordConfirmed().
		Post("/settings/two-factor", nil)

	client.ActingAs(&user).
		From("/settings/two-factor").
		Post("/settings/two-factor/confirm", url.Values{
			"code": {setup.TwoFactorCode()},
		}).
		AssertRedirectBack().
		AssertValid()

	client.Refresh(&user)

	if !auth.HasTwoFactor(&user) {
		t.Fatal("expected two-factor authentication to be enabled")
	}
}
```

测试登录时，可以直接跳过绑定流程。用 `auth.GenerateTwoFactorCredentials(client.Context())` 创建已启用双因素认证的用户，再提交 `CurrentCode(client.Context())` 返回的验证码。

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestALoginRequiresBothFactors(t *testing.T) {
	client := tests.New(t)

	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.TwoFactor = new(crypt.NewEncrypted(credentials))
	})

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/two-factor-challenge").
		AssertGuest()

	client.Post("/two-factor-challenge", url.Values{
		"code": {credentials.CurrentCode(client.Context())},
	}).
		AssertAuthenticatedAs(&user)
}
```
