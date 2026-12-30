# 密码重置

- [简介](#introduction)
- [准备应用](#preparing-your-application)
- [路由](#routing)
- [发送重置链接](#sending-reset-links)
- [重置密码](#resetting-the-password)
    - [重置后让用户登录](#logging-the-user-in-after-a-reset)
    - [显示表单之前检查链接](#checking-a-link-before-showing-the-form)
- [自定义重置电子邮件](#customizing-the-reset-email)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 支持创建和校验密码重置令牌、发送重置链接邮件，以及更新密码哈希。重置流程的路由和表单由应用自行定义。

开始之前，请设置[身份认证](authentication.md)以便用户可以登录。

<a name="preparing-your-application"></a>
## 准备应用

Laravel 通过您的[邮寄者](mail.md)发送密码重置电子邮件到您的`User`模型的`MailAddress`方法返回的地址。将此方法添加到`models/user.go`中的`User`模型中，如邮件指南的[收件人](mail.md#recipients)部分所述：

```go
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
```

重置电子邮件为[排队](mail.md#queueing-mail)，因此响应不会等待您的邮件提供商，这意味着[队列工作进程](queues.md#running-the-worker)必须运行才能发送它们。

Laravel 将重置令牌保留在您的默认[缓存](cache.md)存储中。当您运行多台服务器时，请使用每台服务器共享的存储后端，例如`database`或`redis`，而不是`memory`。

重置链接从请求的主机开始。在生产中，Laravel 仅响应您的`APP_URL`及其子域中的主机的请求，因此伪造的`Host`标头无法指向其他站点的链接。如果您还提供其他域名，请将它们添加到您的[可信主机](middleware.md#trusting-hosts)中。

<a name="routing"></a>
## 路由

重置需要四个路由：两个用于显示忘记密码表单并发送链接，两个用于显示重置表单并保存新密码。将它们添加到`routes/web.go`，指向您自己的`passwords`包中的处理函数，位于`RedirectIfAuthenticated`后面，这会将已登录的用户发送到其主页。

将重置表单的路径命名为`password.reset`，因为重置电子邮件中的链接为[指向它](authentication.md#naming-pages)。每个链接都在路由的`{token}`参数中携带其重置令牌，因此如果`password.reset`路由缺少该参数，应用程序将拒绝启动：

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/passwords"
)

route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
	route.Get("/forgot-password", passwords.ShowForgotPassword)
	route.Post("/forgot-password", passwords.SendResetLink)
	route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
	route.Post("/reset-password", passwords.ResetPassword)
})
```

<a name="sending-reset-links"></a>
## 发送重置链接

您的忘记密码页面应该显示一个带有`email`字段的表单。当用户提交时，验证电子邮件并将其传递给`auth.SendResetLink`，该电子邮件将指向您的重置页面的链接发送给用户：

```go
package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword")
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	return web.Back()
}
```

处理函数在重定向之前将其状态闪烁为`inertia.Flash`，因此忘记密码页面会在其`flash`字段中收到消息。要了解更多信息，请查看Inertia指南的[一次性会话数据](inertia.md#flash-data)部分。

当没有用户与电子邮件匹配时，`SendResetLink`不发送任何内容并返回`nil`，因此响应永远不会显示帐户是否存在。在这两种情况下保持状态消息相同。如果用户在60秒内请求另一个链接，`SendResetLink`跳过发送；否则，新链接将取代前一个链接。

<a name="resetting-the-password"></a>
## 重置密码

电子邮件中的链接将打开您的`password.reset`路由。重置令牌到达`{token}`路由参数，电子邮件地址到达查询字符串，如`https://acme.test/reset-password/4Fq…?email=taylor%40laravel.com`。

您的重置页面应显示一个表单，其中包含电子邮件、新密码及其确认信息，以及隐藏字段中的令牌。当用户提交时，将表单的值传递给`auth.ResetPassword`：

```go
package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your password has been reset.")

	return web.RedirectRoute("login")
}
```

将电子邮件字段设置为只读，并带有`autocomplete="username"`，以便密码管理器保存该帐户的新密码。

`ResetPassword`验证重置令牌，存储新密码，并返回用户。每个重置令牌都是一次性的，有效期为 60 分钟。如果重置令牌无效或过期，`ResetPassword`会在`email`字段返回验证错误，并显示消息“此密码重置令牌无效。”，因此显示该字段的错误。与[更改密码](authentication.md#changing-a-password)一样，重置会导致用户在每台设备上注销。

<a name="logging-the-user-in-after-a-reset"></a>
### 重置后让用户登录

`ResetPassword` 不会自动登录用户。要在重置密码后直接登录，可以将 `ResetPassword` 返回的用户传给 `auth.LoginWithTwoFactor`。这样，已启用[双因素认证](two-factor-authentication.md)的用户仍需输入验证码。

```go
func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.LoginWithTwoFactor(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
```

<a name="checking-a-link-before-showing-the-form"></a>
### 显示表单之前检查链接

用户可以打开过期或已使用的链接。要在输入新密码之前通知他们，请在重置页面的处理函数中调用`auth.ValidateResetToken`。它返回匹配的用户，或`nil`，而不消耗重置令牌：

```go
func ShowResetPassword(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return inertia.Render("auth/ResetLinkExpired")
	}

	return inertia.Render("auth/ResetPassword", inertia.Props{"token": token, "email": email})
}
```

<a name="customizing-the-reset-email"></a>
## 自定义重置电子邮件

默认情况下，Laravel 会使用内置的`auth.ResetPasswordEmail`邮件发送密码重置链接，该链接使用主题“重置您的密码”并使用 Laravel 的[邮件布局](mail.md#customizing-the-layout)进行渲染。

要自定义电子邮件的措辞而不编写您自己的邮件，请使用`auth`命名空间和视图名称运行`vendor:publish`：

```shell
laravel vendor:publish auth reset-password
```

该命令将 Laravel 的视图复制到`resources/views/vendor/auth/reset-password.html`。编辑该文件以适合您的品牌，Laravel 每当发送重置电子邮件时都会呈现您的副本。该视图接收`.URL`表示重置链接，接收`.Minutes`表示过期窗口。

要更改主题，或发送您自己的[可邮寄的](mail.md#writing-mailables)，例如通过姓名问候用户的`mails.ResetPassword`电子邮件，请拨打`auth.SendResetLinkWith`代替`SendResetLink`。它会生成一个重置令牌，并将用户及其重置链接传递给您的函数，以便您可以对电子邮件进行排队。与`SendResetLink`一样，仅当电子邮件属于在最后一分钟内未请求链接的用户时，它才会调用您的函数：

```go
err := auth.SendResetLinkWith(
	r,
	form.Email,
	func(ctx context.Context, user *models.User, link string) error {
		return mail.To(user).Queue(ctx, mails.ResetPassword{Name: user.Name, Link: link})
	},
)
```

由于重置链接允许更改用户密码，因此请将其保留在日志和未加密存储中。用`mail.To(..).Queue(..)`对电子邮件进行排队，这会加密排队的邮件，而不是将链接放在普通的[队列任务](queues.md)中。

<a name="testing"></a>
## 测试

要测试密码重置，请为您的应用程序指定[邮件测试替身](mail.md#testing)，从排队的`auth.ResetPasswordEmail`中的链接读取重置令牌，然后使用它提交重置表单：

```go
package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")
}
```
