# 身份认证

- [简介](#introduction)
- [配置](#setting-up)
    - [用户类型](#your-user-type)
    - [会话中间件](#the-session-middleware)
    - [自定义用户查询](#finding-users-yourself)
    - [页面命名](#naming-pages)
- [用户登录](#logging-users-in)
    - [尝试登录](#attempting-a-login)
    - [限制登录尝试](#throttling-login-attempts)
    - [记住用户](#remembering-users)
    - [使用已有用户对象登录](#logging-in-a-user-you-already-have)
    - [自行处理登录失败](#handling-a-failed-login-yourself)
- [获取当前登录用户](#retrieving-the-logged-in-user)
- [保护路由](#protecting-routes)
    - [重定向访客](#redirecting-guests)
    - [仅限访客访问的页面](#pages-for-guests-only)
- [退出登录](#logging-out)
    - [仅退出当前设备](#logging-out-the-current-device)
    - [退出其他设备](#logging-out-other-devices)
- [确认密码](#password-confirmation)
- [修改密码](#changing-a-password)
- [无状态认证](#stateless-authentication)
    - [备用守卫](#fallback-guards)
    - [可选认证](#optional-authentication)
- [事件](#events)
    - [派发 `Registered` 事件](#dispatching-the-registered-event)
    - [事件数据与监听器行为](#event-payloads-and-listener-behavior)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 的会话认证支持校验密码、通过[会话](session.md)和“记住我”Cookie 保持登录状态、[重置忘记的密码](passwords.md)和[验证邮箱地址](verification.md)。页面和表单由应用提供。要支持 Google、GitHub 或 Microsoft 账号登录，请参阅[社交登录指南](social-login.md)。

认证由守卫和用户提供者共同完成。守卫识别每个请求的用户，用户提供者从存储中加载用户，通常查询 `users` 表。`web` 路由上的 `auth.Session` 中间件使用 Cookie。对于 `api` 路由，可以[签发个人访问令牌或共享前端会话](api-authentication.md)。

认证确定用户身份后，由[授权](authorization.md)决定用户可以执行哪些操作。

<a name="setting-up"></a>
## 配置

新应用提供 `User` 模型、`users` 表迁移以及 `bootstrap/app.go` 中的会话中间件。登录、注册和退出路由由应用自行定义。下面逐项介绍如何调整默认配置，例如改用用户名登录。

<a name="your-user-type"></a>
### 用户类型

用户是实现了 `auth.Authenticatable` 接口的[模型](models.md)。接口方法分别返回用户 ID、密码[哈希](hashing.md)和用于记住登录状态的令牌。新应用中的 `models/user.go` 如下。

```go
package models

import (
	"strconv"
	"time"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}
```

`json:"-"` 标签防止密码哈希和记住登录状态的令牌出现在包含用户信息的页面和 JSON 响应中。添加字段时请保留这些标签。

`users` 表需要 `password` 列和可为空的 `remember_token` 列。新应用的[迁移](migrations.md)会创建这两列。

```go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}
```

<a name="the-session-middleware"></a>
### 会话中间件

`auth.Session` 中间件在会话中记录当前用户 ID，每次请求时加载该用户。它依赖会话，因此应放在 `web` 中间件组的 `StartSession` 之后。新应用已在 `bootstrap/app.go` 中完成配置。

```go
import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"app/models"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
},
```

类型参数指定应用的用户类型。默认情况下，`auth.Session` 查询模型对应的表，用户通过邮箱登录。要改用其他列登录，例如用户名，可设置 `Username`。

```go
m.Web.Append(auth.Session[models.User]{Username: "username"})
```

要阻止特定账号访问应用，例如已停用的账号，可以[自定义用户查询](#finding-users-yourself)，也可以在[登录时](#handling-a-failed-login-yourself)检查账号状态。

一个应用使用一个 `auth.Session` 中间件，对应一种用户类型。对于管理员等角色，可将角色保存在 `User` 模型中，并在[授权能力](authorization.md)中检查。

<a name="finding-users-yourself"></a>
### 自定义用户查询

Laravel 用 `auth.ModelUsers` 读写用户表，在登录时查找用户，在每次请求时加载当前用户，并保存新密码。要调整查询逻辑，可以定义一个嵌入 `auth.ModelUsers` 的类型，重写需要修改的方法。例如，若 `users` 表有可为空的 `suspended_at` 列，可在 `models/users.go` 中排除已停用的账号。

```go
package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereNull("suspended_at").Find(ctx, id)

	return &user, err
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereNull("suspended_at").WhereEq("email", email).First(ctx)

	return &user, err
}

func (u Users) FindByEmail(ctx context.Context, email string) (*User, error) {
	return u.FindForLogin(ctx, email)
}
```

然后在 `bootstrap/app.go` 注册该类型，并以用户类型作为类型参数。

```go
Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
```

此后，Laravel 在所有用户查询中使用这个类型，包括通过 `auth.Session` 登录、由[请求守卫](#stateless-authentication)认证的路由、[密码重置](passwords.md)和[邮箱验证](verification.md)。已登录的用户一旦被停用，下次请求时就会退出登录。

查询未匹配到记录时，原样返回查询错误，Laravel 会将用户视为不存在。若查询找到了用户，但你仍需拒绝访问，可返回 `auth.ErrUserNotFound`。下面的 `Find` 方法调用模型的 `Suspended` 方法检查账号状态。

```go
func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Find[User](ctx, id)
	if err != nil {
		return nil, err
	}
	if user.Suspended() {
		return nil, auth.ErrUserNotFound
	}

	return &user, nil
}
```

<a name="naming-pages"></a>
### 页面命名

Laravel 通过[路由名称](routing.md#named-routes)定位核心认证页面，用于引导访客登录、构建密码重置链接和邮箱验证链接。请按下表为应用中已有的页面命名。

| 路由名称 | 页面 | 入口 |
| --- | --- | --- |
| `login` | 登录页 | [`Authenticate`](#redirecting-guests) 引导访客登录 |
| `dashboard`，未定义时使用 `home` | 登录后的首页 | [`RedirectIfAuthenticated`](#pages-for-guests-only) 重定向已登录用户 |
| `password.confirm` | 确认当前密码的表单 | [`RequirePassword`](#password-confirmation) |
| `password.reset` | 设置新密码的表单 | [密码重置邮件](passwords.md#sending-reset-links)中的链接 |
| `two-factor.challenge` | 双因素验证码表单 | [`Attempt`](#attempting-a-login) 和 [`LoginWithTwoFactor`](two-factor-authentication.md#challenging-users-at-login) |
| `verification.notice` | 提示验证邮箱的页面 | [`RequireVerifiedEmail`](verification.md#requiring-a-verified-email) |
| `verification.verify` | 验证邮箱的处理器 | [验证邮件](verification.md#sending-verification-links)中的链接 |

例如，在 `routes/web.go` 中为登录页命名。

```go
route.Get("/login", sessions.Create).Name("login")
```

只需命名实际使用的页面。若无需验证邮箱，可省略 `verification.notice` 和 `verification.verify`。Laravel 构建邮件链接时会填入路由参数，因此 `password.reset` 必须包含 `{token}`，`verification.verify` 必须包含 `{id}` 和 `{hash}`。

<a name="logging-users-in"></a>
## 用户登录

用户在登录页提交表单。处理器检查邮箱和密码，将用户写入会话，后续请求就可以读取该用户。

<a name="attempting-a-login"></a>
### 尝试登录

在处理器中验证表单，再将邮箱和密码传给 `auth.Attempt`。它会查找用户、校验密码并完成登录。

```go
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
```

邮箱或密码错误时，`Attempt` 返回[验证](validation.md)错误。浏览器返回表单页，在 `email` 字段显示“These credentials do not match our records.”，JSON 客户端收到 `422`。如果为 `auth.Session` 设置了 `Username`，错误将关联到该字段，请将表单字段设为同名。

如果登录页还包含注册表单，可使用 `r.ValidateIn[Login]("login")` 验证登录表单。凭据错误会和其他登录表单错误一起放入 `login` 错误包，视图可以用 `{{error "email" "login"}}` 读取。详见验证指南的[一个页面包含多个表单](validation.md#pages-with-several-forms)。

登录成功后，`Attempt` 会重新生成会话 ID 并将用户写入会话。`auth.RedirectIntendedRoute` 优先返回用户被 [`Authenticate`](#redirecting-guests) 引导去登录前尝试访问的页面，否则跳转到指定的命名路由。`auth.RedirectIntended` 则接受备用路径字符串。

Laravel 使用 bcrypt 计算密码哈希。提高 `BCRYPT_ROUNDS` 后，`Attempt` 会在用户下次登录时按新的轮数重新计算密码哈希。详见[哈希](hashing.md#determining-if-a-password-needs-to-be-rehashed)。

<a name="throttling-login-attempts"></a>
### 限制登录尝试

为降低密码猜测风险，`auth.Attempt` 和 `auth.Validate` 对来自同一[客户端网络](middleware.md#trusting-proxies)的同一账号每分钟最多允许尝试五次。Laravel 按 IPv4 地址或 IPv6 `/64` 网段计数。可用 `auth.AttemptThrottled` 自定义限制。

```go
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.AttemptThrottled(
		r,
		form.Email,
		form.Password,
		form.Remember,
		rate.PerMinute(3),
	)
	if err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
```

Laravel 在检查密码前计数，密码匹配时清零。超过限制后，浏览器返回表单页，在登录字段显示需要等待的秒数。JSON 客户端收到相同消息和 `429` 状态码。本例中，每 20 秒恢复一次尝试机会。

计数时会忽略邮箱或用户名的大小写、重音符号及首尾空白。部署多台服务器时，请使用[共享缓存](rate-limiting.md#cache-configuration)，确保各节点执行同一限制。

对已启用[双因素认证](two-factor-authentication.md)的用户，沿用同一个登录处理器即可。Laravel 会在登录完成前引导用户打开验证页。双因素验证码独立限流，重新发起登录不会增加验证次数。

<a name="remembering-users"></a>
### 记住用户

很多应用在登录表单中提供“记住我”复选框。将其值作为 `Attempt` 的最后一个参数。

```go
if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
	return web.Fail(err)
}
```

勾选后，浏览器会收到名为 `remember_web` 的加密 Cookie，有效期为 400 天。会话过期后，下次访问时该 Cookie 会让用户重新登录。

可用 `auth.ViaRemember` 判断本次请求是否通过该 Cookie 登录。浏览器开始使用新会话后，即使仍携带该 Cookie，`auth.ViaRemember` 也会返回 `false`。

```go
if auth.ViaRemember(r) {
	// The remember cookie signed the user in...
}
```

要缩短记住登录状态的时间，请在 `bootstrap/app.go` 的 `auth.Session` 上设置 `RememberFor`。

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{RememberFor: 30 * 24 * time.Hour})
},
```

<a name="logging-in-a-user-you-already-have"></a>
### 使用已有用户对象登录

新用户刚完成注册时，可以将用户对象传给 `auth.Login`，直接登录，无需再次输入密码或双因素验证码。最后一个参数指定是否记住登录状态。例如，在注册处理器中创建账号、派发 [`Registered` 事件](#events)，然后让新用户登录。

```go
package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/event"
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

	if err := event.Dispatch(r, auth.Registered[models.User]{User: user}); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
```

保存密码前先计算[哈希](hashing.md)，避免明文进入数据库。密码过长而无法计算哈希时，`hash.Password` 规则会让密码字段验证失败，用户可以直接在表单上看到提示。

PostgreSQL 和 SQLite 默认区分文本大小写，因此注册或登录时 `Taylor@example.com` 和 `taylor@example.com` 不匹配。添加 `transform:"lowercase"` 可在执行 `model.Unique` 和 `auth.Attempt` 前统一转为小写。详见验证指南的[转换输入字段](validation.md#transforming-input-fields)。

<a name="handling-a-failed-login-yourself"></a>
### 自行处理登录失败

如需自行处理登录失败，可在登录前调用 `auth.Validate`。邮箱和密码匹配时它返回用户，否则返回 `nil`，不会让用户登录。只有 `auth.Attempt` 和 `auth.AttemptThrottled` 会派发 `LoginFailed` 事件。

`auth.Login` 会直接完成登录。若用户启用了[双因素认证](two-factor-authentication.md)，请调用 `auth.LoginWithTwoFactor`，要求用户输入验证码。

假设 `users` 表有可为空的 `suspended_at` 列，对应 `User` 模型的 `SuspendedAt *time.Time` 字段。下面的处理器使用[上文](#attempting-a-login)的 `Login` 表单，记录失败尝试，并向已停用的用户说明账号被锁定的原因。

```go
import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		slog.InfoContext(r, "failed login", "email", form.Email)

		return web.Invalid("email", "These credentials do not match our records.")
	}
	if user.SuspendedAt != nil {
		return web.Invalid("email", "This account has been suspended.")
	}

	if err := auth.LoginWithTwoFactor(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}
```

<a name="retrieving-the-logged-in-user"></a>
## 获取当前登录用户

在处理器中调用 `r.User` 并指定用户类型，即可获取当前登录用户。访客请求返回 `nil`。

```go
package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	return inertia.Render("Dashboard", inertia.Props{"name": user.Name})
}
```

在 [`Authenticate`](#protecting-routes) 保护的路由上，用户一定存在。会话中间件在处理器运行前加载用户，`r.User` 不返回错误，同一请求中的多次调用共用一次查询结果。

处理器调用的下层代码可通过 `auth.User` 从 `ctx` 读取用户，无需额外传参。允许访客访问时，请检查返回值是否为 `nil`。

```go
package dashboard

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func greeting(ctx context.Context) string {
	if user := auth.User[models.User](ctx); user != nil {
		return "Welcome back, " + user.Name
	}

	return "Welcome"
}
```

处理器可以调用 `greeting(r)`。[监听器](events.md)也可以这样调用，此时 `auth.User` 返回派发事件的用户。新应用在 `models/user.go` 中使用 `models.CurrentUser` 封装 `auth.User`，调用时无需重复指定类型参数。

```go
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
```

仅需判断用户是否已登录时，调用 `auth.Check`。`auth.ID` 返回字符串形式的用户 ID，访客返回 `""`。

```go
if auth.Check(r) {
	// The user is logged in...
}

if id := auth.ID(r); id != "" {
	// ...
}
```

两个方法都接收上下文，适用于[中间件](middleware.md)以及处理器调用的代码。

导航栏等公共布局通常也要显示用户。可以在 `bootstrap/app.go` 的 `share` 函数中将当前用户作为 `auth.user` 属性共享给所有 Inertia 页面，省去逐个处理器传递的步骤。详见 Inertia 指南的[共享数据](inertia.md#shared-data)。在[视图](templates.md)中，`user` 函数返回当前登录用户，详见模板指南的[用户与授权能力](templates.md#users-and-abilities)。

[队列任务](queues.md)、命令和定时任务没有当前登录用户，直接调用 `auth.User` 会引发 panic。请通过[模型字段](queues.md#models-in-jobs)将用户传给任务。如果任务中的代码需要从上下文读取当前用户，例如监听器需要记录帖子发布人，可以使用 `auth.WithUser`。它返回带有该用户的上下文副本，其中 `auth.User`、`auth.Check` 和 `auth.Authorize` 与请求中的行为一致。

```go
package jobs

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/posts"
)

type PublishPost struct {
	Author models.User `queue:"model"`
	Post   models.Post `queue:"model"`
}

func (j PublishPost) Handle(ctx context.Context) error {
	ctx = auth.WithUser(ctx, &j.Author)

	return posts.Publish(ctx, &j.Author, &j.Post)
}
```

这里的 `app/posts` 代表接收作者参数的[自定义包](structure.md#adding-your-own-packages)。

<a name="protecting-routes"></a>
## 保护路由

`auth.Authenticate` 中间件仅允许已登录用户通过。可以在路由文件中将它应用到一组路由。

```go
package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/dashboard"
	"app/handlers/settings"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/settings", settings.Show)
	})
}
```

<a name="redirecting-guests"></a>
### 重定向访客

`Authenticate` 会将访客引导至名为 [`login`](#naming-pages) 的路由。如果访客通过 `GET` 访问页面，该中间件会把页面 URL 存入会话，以便用户登录后由 `auth.RedirectIntended` 带回原页。如果请求期望 JSON 响应，或应用没有 `login` 路由，则返回 `401`。

处理器或表单也可以通过返回 `auth.ErrUnauthenticated` 引导访客登录。

<a name="pages-for-guests-only"></a>
### 仅限访客访问的页面

`auth.RedirectIfAuthenticated` 会将已登录用户重定向到 `dashboard`，未定义时依次尝试 `home` 和 `/`。登录页等仅限访客访问的页面可使用该中间件。

```go
route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store)
})
```

<a name="logging-out"></a>
## 退出登录

调用 `auth.Logout` 可让用户退出登录。它会清除会话数据，生成新的会话 ID 和 CSRF 令牌，并使用户所有设备上的“记住我”Cookie 失效。

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
```

退出登录后，浏览器后退按钮仍可能显示用户登录期间打开的页面。使用 [Inertia](inertia.md#history-encryption) 时，在 `bootstrap/app.go` 的 `inertia.Middleware` 中启用历史记录加密，并按上例在退出时调用 `inertia.ClearHistory`，即可防止后退时恢复这些页面。

```go
m.Web.Append(inertia.Middleware{
	Share:          share,
	ErrorPage:      "Error",
	EncryptHistory: true,
})
```

<a name="logging-out-the-current-device"></a>
### 仅退出当前设备

仅退出当前设备时调用 `auth.LogoutCurrentDevice`。它和 `auth.Logout` 一样会清空会话、生成新的会话 ID 和 CSRF 令牌并移除当前浏览器的“记住我”Cookie。其他设备的“记住我”Cookie 继续有效。

```go
if err := auth.LogoutCurrentDevice(r); err != nil {
	return web.Fail(err)
}
```

<a name="logging-out-other-devices"></a>
### 退出其他设备

如果用户忘记退出共用电脑上的账号，可以在当前设备上退出其他会话。请用户输入当前密码，然后传给 `auth.LogoutOtherDevices`。

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type LogoutOtherDevices struct {
	Password string `json:"password"`
}

func (LogoutOtherDevices) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *LogoutOtherDevices) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func LogoutOthers(r *web.Request) *web.Response {
	form, err := r.Validate[LogoutOtherDevices]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.LogoutOtherDevices(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You're logged out on your other devices.")

	return web.Back()
}
```

密码错误时，Laravel 返回 `password` 字段的验证错误。密码正确时，其他会话和“记住我”Cookie 失效，[个人访问令牌](api-authentication.md)继续有效。

<a name="password-confirmation"></a>
## 确认密码

查看恢复码、更新账单设置、删除账号等敏感操作可以要求用户先确认密码。在 `routes/web.go` 中为相关路由添加 `auth.RequirePassword`。确认密码的表单本身要放在受保护的路由组之外。

```go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/confirm-password", password.Show).Name("password.confirm")
	route.Post("/confirm-password", password.Confirm).Middleware(middleware.ThrottlePerMinute(5))
})

route.Get("/settings/security", security.Show).Middleware(auth.RequirePassword{})
```

`auth.RequirePassword` 将访客引导至登录页。已登录用户若在过去三小时内未确认密码，Laravel 会将其重定向到 `password.confirm` 路由。要求 JSON 响应的请求收到 `423`。

在 `http/handlers/password/password.go` 中显示包含 `password` 字段的表单。用户提交后调用 `auth.ConfirmPassword`，再重定向至原先请求的页面。

```go
package password

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword", inertia.Props{})
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (ConfirmPassword) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func Confirm(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}
```

密码错误时，Laravel 返回 `password` 字段的验证错误。验证通过时，Laravel 在会话中记录确认状态。默认有效期为三小时，可用 `auth.RequirePassword{Within: 15 * time.Minute}` 将其缩短至 15 分钟。

用户填写表单时，密码确认可能已过期。如果浏览器携带本站的 `Referer`，`auth.RedirectIntended` 会在确认密码后返回表单页，否则跳转到指定的备用路由。Laravel 不会重放原始请求，用户需要重新提交表单。

测试时，可在 `ActingAs` 后链式调用 `PasswordConfirmed`，直接访问受保护路由，无需先提交密码确认表单。

```go
client.ActingAs(&user).PasswordConfirmed().Get("/settings/security").AssertOK()
```

<a name="changing-a-password"></a>
## 修改密码

调用 `auth.UpdatePassword` 可修改当前用户的密码。它会计算并存储密码哈希，同时让当前设备保持登录。请同时要求用户提供原密码，避免他人借未锁屏的设备接管账号。

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (UpdatePassword) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Password updated.")

	return web.Back()
}
```

表单的 [`Authorize`](validation.md#authorizing-the-request) 方法会在验证表单前将访客引导至登录页。`hash.Password` 限制密码长度，确保不超过 bcrypt [可读取的范围](hashing.md#password-length)。

修改密码后，其他会话和“记住我”Cookie 都会失效，包括攻击者使用的会话。只要数据库中的密码哈希发生变化就会生效，即使是通过命令等其他方式更新。

<a name="stateless-authentication"></a>
## 无状态认证

对大多数移动应用和第三方集成，[个人访问令牌](api-authentication.md)已经足够。如果应用已有自己的凭据，可以编写请求守卫。请求守卫是一个检查 `*web.Request` 的函数，认证成功时返回对应用户，无法认证时返回 `auth.ErrUserNotFound`。

数据库仅保存 API 令牌的哈希值，避免数据库泄露时暴露可直接使用的令牌。对于足够长的随机令牌，可以使用 SHA-256 哈希，便于数据库按哈希值直接查询。假设 `users` 表的 `api_token` 列保存 SHA-256 哈希，下面在 `handlers/apitokens/apitokens.go` 中编写守卫，从 `Authorization: Bearer` 请求头读取令牌。

```go
package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, auth.ErrUserNotFound
	}
	sum := sha256.Sum256([]byte(token))

	user, err := model.Query[models.User]().WhereEq("api_token", hex.EncodeToString(sum[:])).First(r)

	return &user, err
}
```

使用 `auth.Via` 保护路由。Laravel 会对每个请求执行该守卫。

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.Via(apitokens.User)).Get("/me", users.Me)
}
```

如果守卫没有找到用户，请求会得到与访客访问 `Authenticate` 保护的 API 路由相同的 `401` 响应。找到用户时，处理器中的 `r.User`、`auth.Can` 等函数会使用守卫返回的用户。

```go
func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
```

请求守卫可以在没有会话的情况下工作。自定义守卫完成无状态认证后，调用 `Login`、`Attempt`、`Logout`、`LogoutCurrentDevice` 和 `UpdatePassword` 都会返回错误。Laravel 内置的[个人访问令牌](api-authentication.md)也支持用户在无会话时修改密码。

<a name="fallback-guards"></a>
### 备用守卫

同一路由可以通过 `.Or` 串联多个请求守卫。Laravel 依次尝试，采用首个找到的用户。

```go
route.Middleware(auth.Via(apitokens.User).Or(devicetokens.User)).
	Get("/items", items.Index)
```

要在所有请求守卫均未匹配时尝试会话守卫，链式调用 `.OrSession()`。它需要读取会话，适用于 `web` 路由组或启用了 `m.StatefulAPI` 的 `api` 路由。在 API 路由上，只要请求携带 `Authorization` 请求头，Laravel 就会忽略会话 Cookie。`web` 路由上的 `ValidateCSRFToken` 在路由中间件之前执行，所以非浏览器的令牌客户端发送 `POST`、`PUT`、`PATCH`、`DELETE` 等写请求时，需要处理 CSRF，或使用单独的无状态 `api` 路由。

```go
route.Middleware(auth.Via(apitokens.User).OrSession()).
	Get("/me", users.Me)
```

<a name="optional-authentication"></a>
### 可选认证

公开路由若允许访客访问，又希望按用户身份定制响应，可链式调用 `.Optional()`。此时，无状态路由上的 `r.User` 和 `auth.User` 对访客返回 `nil`，不会因缺少认证中间件引发 panic。未调用 `.OrSession()` 时，即使是 `web` 路由，`.Optional()` 也会忽略会话 Cookie。将 `.OrSession().Optional()` 组合使用，Laravel 会先尝试请求守卫，再尝试会话守卫，最后允许访客通过。这两个方法的调用顺序可以互换。

```go
// Bearer token or guest (stateless API route)...
route.Middleware(auth.Via(apitokens.User).Optional()).
	Get("/posts", posts.Index)

// Bearer token, browser session, or guest (web route)...
route.Middleware(auth.Via(apitokens.User).OrSession().Optional()).
	Get("/feed", feed.Index)
```

<a name="events"></a>
## 事件

可通过事件记录用户登录时间，或在密码重置时通知用户。例如，要记录每次登录而不记录后续每个请求，可在 `listeners/listeners.go` 中为 `auth.LoggedIn[models.User]` [注册监听器](events.md#registering-listeners)。

```go
package listeners

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	"app/models"
)

var All = []laravel.Listener{
	laravel.Listen(func(ctx context.Context, e auth.LoggedIn[models.User]) error {
		slog.InfoContext(ctx, "User logged in", "user_id", e.User.ID)

		return nil
	}),
}
```

`auth` 包提供下表中的事件。对于携带用户的事件，请将 `U` 替换为应用的用户类型。

| 事件 | 触发时机 |
| --- | --- |
| `AttemptingLogin` | `Attempt` 或 `AttemptThrottled` 即将检查凭据。 |
| `CredentialsValidated[U]` | `Attempt`、`AttemptThrottled` 或 `Validate` 确认凭据有效，尚未登录。 |
| `CurrentDeviceLoggedOut[U]` | `LogoutCurrentDevice` 让用户退出当前设备。 |
| `EmailVerified[U]` | `VerifyEmail` 验证先前未通过验证的邮箱。 |
| `LoggedIn[U]` | `Login`、`LoginWithTwoFactor`、`Attempt`、`AttemptThrottled` 完成登录，或“记住我”Cookie 让用户重新登录。 |
| `LoggedOut[U]` | `Logout` 让用户退出登录。 |
| `LoginFailed[U]` | `Attempt` 或 `AttemptThrottled` 因凭据错误而失败。 |
| `LoginThrottled` | 密码校验超过登录尝试次数限制。 |
| `OtherDevicesLoggedOut[U]` | `LogoutOtherDevices` 或 `UpdatePassword` 使用户退出其他设备。 |
| `PasswordReset[U]` | `ResetPassword` 使用有效令牌重置密码。 |
| `PasswordResetLinkSent[U]` | Laravel 已将重置邮件加入队列，或自定义发送器成功发送邮件。 |
| `PasswordUpdated[U]` | `UpdatePassword` 修改密码。 |
| `RecoveryCodesGenerated[U]` | Laravel 在启用双因素认证时生成恢复码，或替换整组恢复码。 |
| `RecoveryCodeUsed[U]` | 用户使用恢复码完成登录。`Remaining` 表示剩余数量。 |
| `Registered[U]` | 注册处理器创建账号后主动派发。 |
| `TwoFactorChallenged[U]` | 登录需要第二个认证因素。 |
| `TwoFactorDisabled[U]` | 用户移除验证器。 |
| `TwoFactorEnabled[U]` | 用户确认启用双因素认证。 |
| `TwoFactorFailed[U]` | 登录时，Laravel 拒绝无效或已使用的验证码。 |
| `TwoFactorThrottled[U]` | 登录或设置验证器时，用户超过验证码尝试次数限制。 |
| `UserAuthenticated[U]` | 请求从会话或个人访问令牌加载用户，或 `Login`、`Attempt`、`AttemptThrottled` 完成登录。 |

<a name="dispatching-the-registered-event"></a>
### 派发 `Registered` 事件

应用自行决定用户何时完成注册。在[注册处理器](#logging-in-a-user-you-already-have)中，创建用户后、调用 `auth.Login` 前派发 `Registered`。应用[自行派发](events.md)事件时，监听器的错误会返回给处理器。Laravel 在认证过程中自动派发的事件有不同的错误处理方式。

```go
if err := event.Dispatch(r, auth.Registered[models.User]{User: user}); err != nil {
	return web.Fail(err)
}
```

<a name="event-payloads-and-listener-behavior"></a>
### 事件数据与监听器行为

供登录和安全审计监听器使用的部分事件还包含以下字段。

- `LoggedIn` 包含 `e.Remember`。用户勾选“记住我”或通过该 Cookie 重新登录时，其值都为 `true`。可用请求中的 [`auth.ViaRemember`](#remembering-users) 区分两种情况。用户启用[双因素认证](two-factor-authentication.md)后，密码匹配时就会触发 `CredentialsValidated`，请等到 `LoggedIn` 再记录登录成功。
- `AttemptingLogin`、`LoginFailed` 和 `LoginThrottled` 包含 `e.Login`，即提交的邮箱或用户名，不含密码。`LoginFailed` 还包含 `e.User`，未找到用户时为 `nil`。触发限流时，Laravel 派发带有 `e.IP` 和 `e.RetryAfter` 的 `LoginThrottled`，跳过 `AttemptingLogin` 和 `LoginFailed`。
- `TwoFactorThrottled` 包含 `e.User` 和 `e.RetryAfter`，后者说明用户再次尝试前需要等待多久。触发限流时，Laravel 不会校验验证码，也不会派发 `TwoFactorFailed`。

Laravel 会[报告](errors.md#reporting-errors)监听器错误，认证流程继续执行。[事务提交后](events.md#database-transactions)运行的监听器也遵循这一规则。事务回滚时，待派发事件会被丢弃。通过[请求守卫](#stateless-authentication)认证，或在测试中使用 `ActingAs` 时，不会派发登录事件。

<a name="testing"></a>
## 测试

要以已登录用户的身份发送测试请求，在测试客户端上调用 `ActingAs`。

```go
package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardGreetsTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertSee("Hello, " + user.Name)
}
```

对由[请求守卫](#stateless-authentication)保护的路由，`ActingAs` 同样有效，且不会执行守卫。

新应用的 [`User` 工厂](factories.md) 默认创建密码为 `password` 的用户。要测试登录流程，可使用工厂创建用户，再向登录路由提交凭据。客户端会为下次请求保留响应中的 Cookie 和会话。

```go
import "net/url"

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK()
}
```

`AssertAuthenticated` 检查请求结束后会话中是否有已登录用户，`AssertAuthenticatedAs(&user)` 检查具体是哪位用户，`AssertGuest` 则检查会话中没有登录用户，例如登录失败后。要确认本次登录记住了用户，可使用 `AssertCookiePresent("remember_web")`。

> [!NOTE]
> 认证断言读取会话，而 `ActingAs` 无需会话即可模拟登录。使用 `ActingAs` 发送的请求在这些断言中会被视为访客，除非处理器实际让用户登录。

测试受 [`auth.RequirePassword`](#password-confirmation) 保护的路由时，在 `ActingAs` 后链式调用 `PasswordConfirmed`，即可跳过确认表单。

```go
func TestUsersCanViewSecuritySettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PasswordConfirmed().Get("/settings/security").AssertOK()
}
```
