# 邮箱验证

- [简介](#introduction)
- [设置验证](#setting-up-verification)
- [发送验证链接](#sending-verification-links)
- [验证电子邮件](#verifying-the-email)
- [需要经过验证的电子邮件](#requiring-a-verified-email)
- [更改用户的电子邮件](#changing-the-email)
- [自定义验证电子邮件](#customizing-the-verification-email)
- [测试](#testing)

<a name="introduction"></a>
## 简介

许多 Web 应用要求用户先验证邮箱，才允许使用敏感功能或接收事务通知邮件。例如，网店可以允许新用户立即浏览商品，但只有验证邮箱后才能付款。Laravel 可以通过邮件发送签名验证链接，在用户打开链接时进行校验，并限制未验证用户访问指定路由。路由和页面仍由应用自行定义。

开始之前，请设置[身份认证](authentication.md)，以便用户可以登录。

<a name="setting-up-verification"></a>
## 设置验证

要启用邮箱验证，请在 `User` 模型上实现 [`auth.Authenticatable`](authentication.md#your-user-type) 和 `auth.MustVerifyEmail`。`HasVerifiedEmail` 判断邮箱是否已验证，`EmailForVerification` 返回待验证的地址。

新应用的 `models/user.go` 已包含 `Email` 和 `EmailVerifiedAt` 字段，`users` 表迁移也会创建允许为空的 `email_verified_at` 列。若模型缺少这两个方法，请补充以下实现。

```go
package models

import "time"

type User struct {
	ID              int64      `json:"id"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	// ...
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}
```

Laravel 使用[邮件](mail.md)系统将验证链接发送到您的`User`模型的`MailAddress`方法返回的地址。将此方法添加到`models/user.go`中的`User`模型中，如邮件指南的[收件人](mail.md#recipients)部分所述：

```go
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
```

电子邮件验证需要`routes/web.go`中`Authenticate`后面的三个路由：要求用户检查收件箱的通知页面、发送新验证电子邮件的路由以及处理用户点击的链接的路由。限制重新发送并验证路由，这样一个用户就无法淹没他们的收件箱，也没有人可以猜测链接。给每个节流阀一个自己的[桶](rate-limiting.md#throttling-routes)，这样请求六个新链接的用户仍然可以打开最新的一个：

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/verification"
)

route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/email/verify", verification.Notice).Name("verification.notice")

	route.Post("/email/verification-notification", verification.Resend).
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))

	route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
})
```

Laravel 通过[名字](authentication.md#naming-pages)找到通知页面和验证路径，所以将它们命名为`verification.notice`和`verification.verify`。每个验证链接在`{id}`和`{hash}`参数中携带用户的ID和电子邮件地址的哈希值，因此`verification.verify`路由需要两者。如果缺少其中之一，应用程序将拒绝启动并报告缺少的参数。

<a name="sending-verification-links"></a>
## 发送验证链接

用户注册后立即发送第一个链接，将新用户传递给`auth.SendVerificationLink`。此注册处理函数创建用户、登录并发送链接：

```go
package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
```

`SendVerificationLink`[队列](mail.md#queueing-mail)和`auth.VerificationEmail`带有签名链接，有效期为 60 分钟，因此请求不会等待您的邮件提供商，工作人员会发送它。如果用户的电子邮件已通过验证，则不会执行任何操作。

电子邮件丢失且链接过期，因此通知页面有一个表单要求提供新链接，该链接会发布到`Resend`处理函数。两个处理函数都会将已验证电子邮件（例如在另一个选项卡中）的用户发送到他们想要的页面：

```go
package verification

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return auth.RedirectIntended("/dashboard")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return auth.RedirectIntended("/dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}
```

Inertia页面在其`flash`字段中接收闪烁消息，因此`Resend`在重定向之前将其状态闪烁为[`inertia.Flash`](inertia.md#flash-data)。

<a name="verifying-the-email"></a>
## 验证电子邮件

当用户打开链接时，它会运行您的`verification.verify`路由的处理函数。致电`auth.VerifyEmail`：

```go
func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your email is verified.")

	return auth.RedirectIntended("/dashboard")
}
```

`VerifyEmail` 检查链接是否已更改或过期，并且 Laravel 是否将其发送给登录用户当前地址。然后将用户的`email_verified_at`设置为现在，并返回该用户。用户打开同一链接两次会得到相同的结果。

`VerifyEmail`在三种情况下拒绝无效请求：

- 访客首先进入登录页面，登录后[`RedirectIntended`](authentication.md#attempting-a-login)将其带回链接。
- 已过期或有人更改的链接会得到包裹[`urls.ErrExpired`或`urls.ErrInvalidSignature`](urls.md#responding-to-invalid-signed-routes)的`403`。
- Laravel 发送给其他用户或用户不再拥有的地址的链接会得到`auth.ErrInvalidVerificationLink`，`403`表示“此验证链接无效”。

您可以在处理函数内部使用`errors.Is`检查错误，并将用户发送回带有状态消息的通知页面，而不是显示过期或无效链接的`403`错误页面：

```go
import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(
			r,
			"status",
			"That verification link has expired or is invalid. Please request a new one.",
		)

		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your email is verified.")

	return auth.RedirectIntended("/dashboard")
}
```

您也可以通过[自己渲染错误](errors.md#rendering-errors)来处理每条路由的这些错误。

<a name="requiring-a-verified-email"></a>
## 需要经过验证的电子邮件

某些页面（例如计费）应等到用户验证其电子邮件后才进行。 `auth.RequireVerifiedEmail`中间件只允许这些用户通过。放在`Authenticate`后面，因为需要登录用户：

```go
route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
	route.Get("/billing", billing.Show)
})
```

`RequireVerifiedEmail`将未经验证的用户重定向到您的`verification.notice`页面。一旦他们打开链接，`Verify`处理函数中的`RedirectIntended`会将他们发送回他们最初请求的页面。需要 JSON 的请求会得到`403`。

在代码中调用 `HasVerifiedEmail` 即可判断用户是否已验证邮箱。

```go
if !user.HasVerifiedEmail() {
	// ...
}
```

<a name="changing-the-email"></a>
## 更改用户的电子邮件

每当用户更改电子邮件地址时，请在同一更新中清除`email_verified_at`，并向新地址发送新的验证链接：

```go
package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateEmail struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateEmail) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.User]().Ignore(r.User[models.User]()),
		),
	), nil
}

func UpdateEmailAddress(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateEmail]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{
		"email":             form.Email,
		"email_verified_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

`model.Update`还设置用户的`Email`和`EmailVerifiedAt`字段，因此`SendVerificationLink`看到未经验证的用户并将链接发送到新地址。发送到先前地址的任何链接都会立即停止工作，因为每个链接都会根据用户当前的电子邮件地址进行哈希处理。

<a name="customizing-the-verification-email"></a>
## 自定义验证电子邮件

默认情况下，Laravel 会发送带有`auth.VerificationEmail`邮件的验证链接，该链接使用主题“验证您的电子邮件地址”并使用 Laravel 的[邮件组件](mail.md#mail-components)进行渲染。

要更改电子邮件的措辞而不编写您自己的可邮寄内容（例如有关验证解锁内容的行），请使用`vendor:publish`将 Laravel 的`auth::verify-email`视图复制到您的应用程序中：

```shell
laravel vendor:publish auth verify-email
```

该命令写入`resources/views/vendor/auth/verify-email.html`。编辑该文件以适合您的品牌，Laravel 每当发送验证电子邮件时都会呈现您的副本。视图收到的签名链接为`.URL`，该链接工作了多少分钟为`.Minutes`：

```html
{{template "mail::layout" .}}

{{define "content"}}
<h1>Welcome to {{config.App.Name}}!</h1>
<p>Confirm your email address to start your free trial.</p>
{{template "mail::button" (dict "Label" "Confirm my email" "URL" .URL)}}
<p>This link expires in {{.Minutes}} minutes.</p>
{{end}}
```

若要发送自定义[可邮寄的](mail.md#writing-mailables)（例如更换主题），请在原本调用`SendVerificationLink`的地方调用`auth.SendVerificationLinkWith`。传入的函数会收到用户及其签名链接。以下`VerifyYourEmail`邮件按姓名称呼用户，并渲染`resources/views/mails/verify-your-email.html`：

```go
import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/models"
)

type VerifyYourEmail struct {
	Name string
	URL  string
}

func (m VerifyYourEmail) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "Confirm your email address",
		View:    "mails.verify-your-email",
		Data:    m,
	}
}

func Resend(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasVerifiedEmail() {
		return auth.RedirectIntended("/dashboard")
	}

	err := auth.SendVerificationLinkWith(
		r,
		user,
		func(ctx context.Context, user *models.User, link string) error {
			return mail.To(user).Queue(ctx, VerifyYourEmail{Name: user.Name, URL: link})
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}
```

与`SendVerificationLink`一样，`SendVerificationLinkWith`仅为尚未验证电子邮件的用户调用您的函数。无论如何，要将链接放入另一封电子邮件中，例如欢迎电子邮件，请调用`auth.VerificationLink(r, user)`，这将返回链接。

<a name="testing"></a>
## 测试

要测试电子邮件验证，请为您的应用程序指定[邮件测试替身](mail.md#testing)，从排队的`auth.VerificationEmail`中读取签名的`URL`，然后以用户身份访问它：

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil)

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")
}
```

新应用程序中的`User`[工厂](factories.md)会创建已验证电子邮件的用户，因此请使用`client.Create(factories.User)`表示已验证的用户，并在测试未验证的帐户时使用`factories.Unverified`状态。
