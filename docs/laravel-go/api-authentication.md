# API 认证

- [简介](#introduction)
- [快速开始](#getting-started)
    - [令牌表](#the-tokens-table)
- [签发令牌](#issuing-tokens)
    - [令牌权限范围](#token-scopes)
    - [令牌有效期](#token-expiration)
- [保护路由](#protecting-routes)
    - [检查权限范围](#checking-scopes)
- [撤销令牌](#revoking-tokens)
    - [清理过期令牌](#pruning-expired-tokens)
- [移动应用认证](#mobile-apps)
    - [退出登录](#logging-out)
- [单页应用认证](#single-page-apps)
    - [登录与 CSRF 防护](#spa-logging-in)
    - [跨子域名共享会话](#sharing-the-session)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 为 `routes/api.go` 中的路由提供两种认证方式，分别是个人访问令牌和基于 Cookie 的会话认证。移动应用、脚本、第三方集成和自己的单页应用都可以使用现有的用户提供者和 `auth.Authenticate` 中间件。

借鉴 GitHub 的个人访问令牌，Laravel 允许用户在账号设置页为同一账号生成多个 API 令牌，无需配置 OAuth。每个令牌可以有独立的权限范围，也可以随时单独撤销。令牌以哈希值保存在同一张数据表中。客户端通过 `Authorization: Bearer` 请求头提交令牌。

> [!NOTE]
> 你也可以自行约定 API 令牌格式、密钥请求头或凭据签名方式。注册自定义[请求守卫](authentication.md#stateless-authentication)，即可按应用需要验证 API 请求。

<a name="getting-started"></a>
## 快速开始

在 `bootstrap/app.go` 的 `Middleware` 函数中，配置[会话中间件](authentication.md#the-session-middleware)时将 `m.Tokens` 设为 `true`，即可启用个人访问令牌。Laravel 会复用现有的[数据库连接](database.md#configuration)和用户提供者。

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Tokens = true
	m.TokenPrefix = "acme_"
},
```

`TokenPrefix` 可选。设置易于识别的前缀后，可配置密钥扫描工具，发现意外提交到代码仓库的令牌。更改前缀只影响新令牌。

<a name="the-tokens-table"></a>
### 令牌表

接下来，为 `personal_access_tokens` 表创建[迁移](migrations.md)。

```shell
laravel make:migration create_personal_access_tokens_table
```

将 `database/migrations` 中生成的文件替换为以下内容，然后执行 `laravel migrate`。

```go
package migrations

import (
	"context"

	"go.laravel.com/auth"
)

func createPersonalAccessTokensTable(ctx context.Context) error {
	return auth.CreateTokensTable(ctx)
}
```

上面的迁移假设用户 ID 是整数。如果使用 UUID 或自定义用户表名，可以自行编写迁移，调整 `user_id` 列及其外键，使之与用户表匹配。

```go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "personal_access_tokens", func(table *schema.Blueprint) {
		table.ID()

		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()

		table.String("name")
		table.Char("token").Length(64)
		table.Text("scopes")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable().Index()
		table.Timestamp("created_at")
	})
}
```

<a name="issuing-tokens"></a>
## 签发令牌

要让用户在账号设置页创建 API 令牌，请在 `routes/web.go` 中注册 `POST` 路由，让创建操作需要浏览器会话。在处理器中将当前登录用户和令牌名称传给 `auth.CreateToken`。

```go
type CreateToken struct {
	Name string `json:"name"`
}

func (CreateToken) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *CreateToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateToken]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := auth.CreateToken(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "plain_text_token", token.PlainText())

	return web.Back()
}
```

`auth.CreateToken` 返回指向 `auth.NewAccessToken` 的指针。调用 `PlainText()` 可取出令牌字符串，`Token` 字段则保存已写入数据库的 `auth.PersonalAccessToken`。通过 [`inertia.Flash`](inertia.md#flash-data) 暂存明文令牌，设置页就能在弹窗或横幅中只显示一次，浏览器历史记录中也不会留下明文。

Laravel 仅存储凭据的 SHA-256 哈希值。只有 `auth.NewAccessToken` 提供明文，请提示用户在离开页面前复制并妥善保管。

<a name="token-scopes"></a>
### 令牌权限范围

个人访问令牌默认拥有全部权限范围。要限制令牌的用途，在创建时传入 `auth.WithScopes(...)`。

```go
token, err := auth.CreateToken(r, models.CurrentUser(r), form.Name,
	auth.WithScopes("orders:read"),
)
if err != nil {
	return web.Fail(err)
}
```

权限范围由应用自行命名，并在相应的路由、处理器或策略中[检查](#checking-scopes)。

账号设置页通常将可用的权限范围列为复选框，由用户选择授予新令牌的权限。调用 `auth.WithScopes` 之前，先检查用户提交的每一项是否都在应用允许的范围内。

```go
type CreateToken struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

func (CreateToken) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *CreateToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Scopes, rule.Required, rule.Min(1),
			rule.Each(rule.Required, rule.Distinct,
				rule.In("orders:read", "orders:create", "orders:delete"))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateToken]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := auth.CreateToken(r, models.CurrentUser(r), form.Name,
		auth.WithScopes(form.Scopes...),
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "plain_text_token", token.PlainText())

	return web.Back()
}
```

<a name="token-expiration"></a>
### 令牌有效期

默认情况下，令牌在撤销前一直有效，即使用户修改或重置密码也不例外。临时集成可以在签发时设置有效期。下面的令牌允许用户在 30 天内导入订单。

```go
token, err := auth.CreateToken(r, models.CurrentUser(r), "Trial import",
	auth.WithScopes("orders:create"),
	auth.ExpiresIn(30*24*time.Hour),
)
if err != nil {
	return web.Fail(err)
}
```

<a name="protecting-routes"></a>
## 保护路由

在 `routes/api.go` 中使用与 Web 路由相同的 `auth.Authenticate` 中间件即可保护路由。

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/user", me).Middleware(auth.Authenticate{})
}

func me(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}
```

客户端通过 HTTPS 发送请求，每次都将令牌放入 `Authorization` 请求头。

```shell
curl https://example.com/api/user -H "Authorization: Bearer $TOKEN"
```

Laravel 查找令牌，并通过用户提供者加载令牌所属用户。令牌有效时，无需创建会话，就可以通过 `models.CurrentUser(r)`、`auth.User[models.User](ctx)` 和 `r.User[models.User]()` 获取用户。Bearer 令牌不会让用户登录到 `web` 路由。

收到 `401` 响应时，客户端可检查 `WWW-Authenticate` 响应头。值为 `Bearer` 表示需要提交令牌。令牌无效、过期或已撤销时，响应头为 `Bearer error="invalid_token"`。请提示用户提供新令牌，再重试请求。

<a name="checking-scopes"></a>
### 检查权限范围

给令牌分配[权限范围](#token-scopes)后，可在路由上使用 `auth.RequireScopes` 中间件进行检查。例如，允许只读集成查看订单列表，同时禁止创建订单。`auth.RequireScopes` 要求具备列表中的全部权限，`auth.RequireAnyScope` 则只需满足其中一项。

```go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/orders", orders.Index).
		Middleware(auth.RequireScopes("orders:read"))

	route.Post("/orders", orders.Store).
		Middleware(auth.RequireAnyScope("orders:create", "orders:admin"))
})
```

如果令牌缺少必要权限，Laravel 返回 `403`，并在 `WWW-Authenticate` 中列出路由所需的权限范围，例如 `Bearer error="insufficient_scope", scope="orders:read"`。未认证的访客访问这类路由时收到 `401`，响应头 `WWW-Authenticate` 同样会列出所需权限。

也可以使用 `auth.TokenCan(r, ...)` 检查当前用户的某项令牌权限，或使用 `auth.TokenCanFor(ctx, user, ...)` 为指定用户检查权限。调用 `auth.CurrentToken(r)` 可查看当前令牌。

```go
if auth.TokenCan(r, "orders:create") {
	// ...
}
```

令牌权限范围限制了令牌能代表用户执行的操作。应用仍应使用[授权策略](authorization.md)检查用户本人的权限。通过浏览器会话认证的请求中，`auth.TokenCanFor(ctx, user, ...)` 总是返回 `true`，因此同一策略可以同时保护 Web 界面和 API 路由。

```go
func UpdateOrder(order *models.Order) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		return auth.Allow(user.ID == order.UserID && auth.TokenCanFor(ctx, user, "orders:update"))
	}
}
```

<a name="revoking-tokens"></a>
## 撤销令牌

在账号设置页调用 `auth.Tokens`，可以列出用户的全部令牌。

```go
tokens, err := auth.Tokens(r, models.CurrentUser(r))
if err != nil {
	return web.Fail(err)
}
```

这些记录可以直接传给 Inertia 页面或通过 JSON 返回，不会暴露凭据或其哈希值。每条记录包含令牌 ID、名称、权限范围和时间戳 `created_at`、`last_used_at`、`expires_at`。Laravel 最多每分钟更新一次 `last_used_at`，便于用户查看哪些设备仍在使用令牌。

撤销单个令牌时，通过当前登录用户查找它。例如，在 `web` 路由中为 `DELETE /tokens/{id}` 编写以下处理器。

```go
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authenticated(r); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	token, err := auth.FindToken(r, models.CurrentUser(r), id)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return web.Abort(404)
	}

	if err := token.Revoke(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

如果指定 ID 的令牌属于其他用户，`auth.FindToken` 返回 `nil, nil`，处理器返回 `404`。要一次撤销某个用户的所有令牌，调用 `auth.RevokeAllTokens`。

```go
if _, err := auth.RevokeAllTokens(r, models.CurrentUser(r)); err != nil {
	return web.Fail(err)
}
```

<a name="pruning-expired-tokens"></a>
### 清理过期令牌

令牌一旦过期即不可用，记录仍会保留在数据库中。`auth:prune-tokens` 命令默认删除过期超过 24 小时的令牌。可用 `--hours` 修改保留时间，也可在 `commands/schedule.go` 中配置[定时任务](scheduling.md)，每天执行一次清理。

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("auth:prune-tokens").Daily()
}
```

<a name="mobile-apps"></a>
## 移动应用认证

移动应用可以让用户直接用邮箱和密码登录，省去手动将令牌复制到手机的步骤。在 `routes/api.go` 中注册登录路由，将它放在 `auth.Authenticate` 保护的路由组之外。Laravel 会自动[限制密码尝试次数](authentication.md#throttling-login-attempts)。

```go
route.Post("/tokens", tokens.Store)
```

应用还应提交一个方便用户在设置页识别的设备名称，例如“Taylor 的 iPhone”。

`auth.Validate` 只校验邮箱和密码。如果应用支持[双因素认证](two-factor-authentication.md)，请在表单中增加可选的 `Code` 字段。用户已启用双因素认证且本次请求没有验证码时，返回 `{"two_factor": true}`。客户端据此提示用户输入验证器中的验证码或恢复码，带上 `code` 重新提交请求。服务端通过 `auth.VerifyTwoFactor(r, user, form.Code)` 验证。

```go
type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
	Code       string `json:"code"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(255)),
	)
}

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
		return web.Invalid("email", "These credentials do not match our records.")
	}

	if auth.HasTwoFactor(user) {
		if form.Code == "" {
			return web.JSON(map[string]bool{"two_factor": true})
		}

		if _, err := auth.VerifyTwoFactor(r, user, form.Code); err != nil {
			return web.Fail(err)
		}
	}

	token, err := auth.CreateToken(r, user, form.DeviceName)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"token": token.PlainText()})
}
```

`auth.VerifyTwoFactor` 同时支持动态验证码和恢复码，会将通过验证的码标为已使用。与网页登录相同，每分钟最多尝试五次。凭据或验证码无效时返回 `422` 验证错误，尝试过多时返回 `429`。应用收到令牌后，应将其保存到设备的安全存储区，并在后续请求中作为 [Bearer 令牌](#protecting-routes)发送。

<a name="logging-out"></a>
### 退出登录

用户在手机上退出登录时，只需撤销该手机提交的令牌。在受保护的 `DELETE /tokens/current` API 路由处理器中，调用 `auth.CurrentToken(r)` 获取当前令牌。

```go
func Destroy(r *web.Request) *web.Response {
	token := auth.CurrentToken(r)
	if token == nil {
		return web.Abort(401)
	}

	if err := token.Revoke(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

随后，应用即可删除本地令牌。`auth.Logout(r)` 需要现有会话，用于结束浏览器会话，请仅在 Web 退出登录路由中调用它。

<a name="single-page-apps"></a>
## 单页应用认证

使用 Next.js、Nuxt.js、React 或 Vue 等构建单页应用并访问 Laravel API 时，可以直接使用 Laravel 内置的 Cookie 会话认证，无需个人访问令牌。该方式提供 [CSRF 防护](csrf.md)，也无需将认证凭据写入浏览器存储。

要让前端的会话 Cookie 能够认证 `routes/api.go` 中的请求，在 `bootstrap/app.go` 的 `Middleware` 函数中将 `m.StatefulAPI` 设为 `true`。如果 API 仅供自己的前端调用，无需设置 `m.Tokens`，也无需创建 `personal_access_tokens` 表。

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.StatefulAPI = true
},
```

使用常规的[登录路由](authentication.md#attempting-a-login)让用户登录，并通过 `auth.Authenticate` 保护 API 路由。会话过期时，受保护的 API 路由返回 `401`，前端可据此将用户引导至登录页。

<a name="spa-logging-in"></a>
### 登录与 CSRF 防护

如果前端独立部署，页面并非由 Laravel 的 `web` 路由渲染，浏览器在提交登录请求前还没有 CSRF Cookie。可在 `routes/web.go` 中添加一个 `GET` 路由，让前端先请求它以获取 `XSRF-TOKEN` Cookie。

```go
route.Get("/csrf-cookie", func(*web.Request) *web.Response {
	return web.NoContent()
})
```

配置 HTTP 客户端，使请求携带 Cookie。对于会改变数据的请求，先对 `XSRF-TOKEN` Cookie 的值进行 URL 解码，再将其放入 `X-XSRF-TOKEN` 请求头。使用 `fetch` 时，在提交登录凭据前先请求 CSRF Cookie，并在后续 API 请求中设置 `credentials: 'include'`。

```js
await fetch('https://api.example.com/csrf-cookie', {
	credentials: 'include',
});

const xsrfToken = decodeURIComponent(
	document.cookie
		.split('; ')
		.find((row) => row.startsWith('XSRF-TOKEN='))
		?.split('=')[1] ?? '',
);

await fetch('https://api.example.com/login', {
	method: 'POST',
	credentials: 'include',
	headers: {
		'Content-Type': 'application/json',
		'X-XSRF-TOKEN': xsrfToken,
	},
	body: JSON.stringify({ email, password }),
});

const orders = await fetch('https://api.example.com/api/orders', {
	credentials: 'include',
}).then((response) => response.json());
```

<a name="sharing-the-session"></a>
### 跨子域名共享会话

前端和 API 同源时，可以不设置会话 Cookie 的域名。如果前端与 API 位于不同的子域名，例如 `app.example.com` 调用 `api.example.com`，在 `.env` 中设置 `SESSION_DOMAIN=.example.com` 即可跨子域名共享 Cookie。

在 `bootstrap/app.go` 中明确指定允许的前端来源，将 `AllowCredentials` 设为 `true`，并把登录、退出登录和 `/csrf-cookie` 路由与 `api/*` 一同加入 [CORS 路径](routing.md#cors)。

```go
m.Replace(middleware.HandleCORS{
	Paths:            []string{"api/*", "csrf-cookie", "login", "logout"},
	AllowedOrigins:   []string{"https://app.example.com"},
	AllowCredentials: true,
})
```

> [!WARNING]
> 只在自己控制的子域名间共享 Cookie。所有匹配的子域名都会收到会话 Cookie。使用共享主机时，请使用自己拥有的域名，或将前端和 API 放在同一主机上。

<a name="testing"></a>
## 测试

在[功能测试](testing.md)中将 `ActingAs` 与 `WithScopes` 配合使用，可检查具有指定权限范围的令牌能访问哪些路由。该测试无需实际创建令牌。

```go
func TestTheExportCannotCreateOrders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		WithScopes("orders:read").
		PostJSON("/api/orders", nil).
		AssertForbidden()
}
```

不传入 `WithScopes` 时，用户拥有全部权限范围。
