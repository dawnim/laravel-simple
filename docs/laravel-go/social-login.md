# 第三方登录

- [简介](#introduction)
- [配置](#configuration)
    - [Google](#google)
    - [GitHub](#github)
    - [Microsoft](#microsoft)
- [准备您的用户表](#preparing-your-users-table)
- [身份认证](#authentication)
    - [路由](#routing)
    - [正在登录用户](#logging-the-user-in)
    - [关联现有帐户](#linking-existing-accounts)
    - [当用户取消时](#when-the-user-cancels)
    - [访问范围和可选参数](#access-scopes-and-optional-parameters)
    - [动态客户端凭证](#dynamic-client-credentials)
- [检索用户详细信息](#retrieving-user-details)
    - [限制登录您的组织](#restricting-logins-to-your-organization)
- [添加提供商](#adding-providers)
    - [从提供商的 API 读取配置文件](#reading-profiles-from-the-providers-api)
- [测试](#testing)

<a name="introduction"></a>
## 简介

第一次尝试您的应用程序的人可能不想再设置一个密码。例如，**继续使用 Google**  按钮可让他们使用已有的帐户进行注册，然后一键重新登录。 `auth/social`包允许您的用户使用他们的 Google、GitHub 或 Microsoft 帐户登录，您也可以[添加其他提供商](#adding-providers)，例如 GitLab、Okta 或 Keycloak。它将用户发送给提供商，检查返回的响应，并为您提供用户的 ID、姓名和电子邮件地址。您决定要存储的内容，然后使用[`auth.Login`](authentication.md#logging-in-a-user-you-already-have)登录用户，就像在任何其他登录后一样。

由于社交登录将每个登录的状态保留在[会话](session.md)中，因此将其路由添加到`routes/web.go`中，其路由运行在`web`中间件组中。

<a name="configuration"></a>
## 配置

在您的用户可以通过提供商登录之前，请在该提供商的开发人员控制台中创建 OAuth 应用程序。控制台为您提供一个客户端 ID 和一个客户端密钥，您可以将其添加到您的`.env`文件中。仅添加您的应用程序提供的提供商：

```ini
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=

GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=

MICROSOFT_CLIENT_ID=
MICROSOFT_CLIENT_SECRET=
```

创建应用程序时，控制台还会要求提供回调 URL。这是提供商批准您的申请后将用户发送到的地方。 Laravel 期望应用程序主机上有`/auth/{provider}/callback`，例如`https://example.com/auth/google/callback`。为了本地发展，也请注册`http://localhost:8000/auth/google/callback`。

要使用其他回调 URL，请将`GOOGLE_REDIRECT_URI`、`GITHUB_REDIRECT_URI`或`MICROSOFT_REDIRECT_URI`设置为您在提供商处注册的 URL，并将[回拨路由](#routing)设置为相同的路径。路径本身是相对于请求的主机的：

```ini
GOOGLE_REDIRECT_URI=/login/google/callback
```

<a name="google"></a>
### Google

在[谷歌云控制台](https://console.cloud.google.com/apis/credentials)中，创建**Web应用程序** 类型的**OAuth客户端ID** ，并在**授权重定向URI** 下添加您的回调URL。

<a name="github"></a>
### GitHub

在 GitHub 设置中，打开 **开发人员设置** ，然后打开 **OAuth 应用程序** ，然后创建一个新应用程序。它的**授权回调URL** 是您的回调URL。

如果您的组织使用 GitHub Enterprise Server，请在您的企业实例上创建 OAuth 应用程序并将`GITHUB_URL`设置为其基础 URL。 Laravel 将登录重定向到该服务器并从`/api/v3`读取用户配置文件：

```ini
GITHUB_URL=https://github.example.com
```

<a name="microsoft"></a>
### Microsoft

在 Microsoft Entra 管理中心中，打开 **应用程序注册**  并注册一个新应用程序。将回调 URL 添加为 **Web**  重定向 URI，然后在 **证书和机密**  下创建客户端机密。

您选择的**支持的账户类型** 必须匹配`MICROSOFT_TENANT`：

| `MICROSOFT_TENANT` | 谁可以登录 |
| --- | --- |
| `common` | 拥有工作、学校或个人 Microsoft 帐户的任何人。默认 |
| `organizations` | 拥有工作或学校帐户的任何人 |
| `consumers` | 拥有个人 Microsoft 帐户的任何人 |
| 租户 ID | 只有该组织中的人员 |

在**令牌配置** 下，将`xms_edov`可选声明添加到ID令牌。该声明告诉 Laravel 工作或学校帐户的电子邮件地址是否属于登录者。如果没有它，Laravel 会将这些地址报告为未经验证，并且您的应用程序无法向现有用户[链接帐户](#linking-existing-accounts)。个人 Microsoft 帐户不需要声明。

<a name="preparing-your-users-table"></a>
## 准备您的用户表

您的users表需要记录每个用户属于哪个提供商帐户，因此添加`provider`和`provider_id`列。通过提供商注册的用户没有密码，因此将`password`列也设置为空。此迁移更改了新应用程序创建的`users`表：

```go
// database/migrations/2026_11_12_000000_add_social_login_to_users_table.go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSocialLoginToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()

		table.Unique("provider", "provider_id")
	})
}
```

建表迁移后，在`All`中列出，在`database/migrations/migrations.go`中：

```go
{Name: "2026_11_12_000000_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
```

然后将字段添加到您的`User`模型中，并将其密码设置为指针，对于没有指针的用户，则将其设置为`nil`。 `social.Provider`字段存储提供者的名称，例如`google`或`github`。保留您添加到模型中的任何方法，例如`MailAddress`，[密码重置](passwords.md)电子邮件需要：

```go
// models/user.go
package models

import (
	"time"

	"go.laravel.com/auth/social"
)

type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	Provider        *social.Provider `json:"provider"`
	ProviderID      *string          `json:"-"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}
```

现在 `Password` 的类型为 `*string`，因此没有密码的用户调用 `AuthPassword` 会返回 `""`。

```go
func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}
```

您的登录表单对于拥有密码的用户仍然有效。通过提供商注册的用户无法通过表单登录，除非他们设置了带有[密码重置](passwords.md)的密码。

<a name="authentication"></a>
## 身份认证

<a name="routing"></a>
### 路由

要让用户通过提供商登录，您需要两种路由：一种将用户发送到提供商，另一种在用户返回时接收用户。 `{provider}`参数让一对路由为每个提供商提供服务。将它们添加到[`RedirectIfAuthenticated`](authentication.md#pages-for-guests-only)组中的`routes/web.go`，以及其他访客专用页面：

```go
// routes/web.go
package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/sociallogin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})
}
```

重定向处理函数位于您自己的`sociallogin`包中，将提供程序传递给`social.Redirect`，后者将用户发送到提供程序的登录页面：

```go
// handlers/sociallogin/sociallogin.go
package sociallogin

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/web"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}
```

`social.Redirect`接受`google`、`github`、`microsoft`和[您添加的提供商](#adding-providers)的名称，因此对 URL 中任何其他提供商名称的请求都会得到`404`。您尚未设置其客户端 ID 和秘密的提供商也会获得`404`，并且日志中的警告会指定要设置的变量。

使用 Inertia 的`<Link>`或普通的`<a>`标签从您的登录页面链接到重定向路由。 `social.Redirect`告诉 Inertia 让您的应用程序保持完整页面加载：

```tsx
import { Link } from "@inertiajs/react";

<Link href="/auth/google/redirect">Continue with Google</Link>
<Link href="/auth/microsoft/redirect">Continue with Microsoft</Link>
```

<a name="logging-the-user-in"></a>
### 正在登录用户

当用户批准您的申请时，提供商会将其发送回您的回调路由。在那里，`social.User`检查回调是否属于该用户会话启动的登录，然后询问提供者该用户是谁。此回调处理函数在同一文件中，在用户第一次访问时创建用户帐户并登录：

```go
package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "status", "We couldn't confirm your email address.")

		return web.Redirect("/login")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}

func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		values := db.Values{"password": nil, "email_verified_at": date.Now(ctx)}
		if err := model.Update(ctx, &user, values); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
		if err := model.Update(ctx, &user, values); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
```

处理函数通过提供商的 ID 找到回访用户，当他们在提供商处更改电子邮件地址时，该 ID 保持不变。始终首先通过`profile.Provider`和`profile.ID`查找用户，而不要仅通过电子邮件查找用户。

提供商确认了新用户的电子邮件地址，因此处理函数将其标记为已验证，并且用户不会获得[验证邮件](verification.md)。当提供商发送未验证的地址时，`findOrCreateUser`不返回用户，并且处理函数将用户发送回登录页面并显示一条消息。处理函数会闪烁显示[`inertia.Flash`](inertia.md#flash-data)消息，因此登录页面会收到该消息。

<a name="linking-existing-accounts"></a>
### 关联现有帐户

使用密码注册的用户稍后可以点击“**继续使用 Google** ”。上面的处理函数通过电子邮件地址找到他们的帐户，将其链接到他们的 Google 帐户，然后登录。

在链接您的应用程序从未验证过其电子邮件地址的帐户之前，处理函数会删除该帐户的密码并将该地址标记为已验证。否则，某人可以使用他人的地址和自己的密码进行注册，并在地址所有者链接其 Google 帐户后继续使用该密码。删除密码还会注销每个会话并记住用它创建的 cookie。如果主人想要密码，可以设置一个带[密码重置](passwords.md)的密码。

仅通过返回`VerifiedEmail`的电子邮件地址链接帐户。仅当提供商确认用户控制该地址时，它才会返回该地址。未经验证的地址可能是任何人的。例如，任何 Microsoft 组织的管理员都可以向其帐户之一提供您的用户的电子邮件地址。通过该地址链接将使他们能够以您的用户身份登录。

当您需要其他地址（例如联系地址）时，请阅读`profile.Email`。即使提供商没有验证它，它也会保留该地址，并且`profile.EmailVerified`说明提供商是否验证了该地址。

<a name="when-the-user-cancels"></a>
### 当用户取消时

当用户在提供商的同意屏幕上拒绝时，`social.User`返回`social.ErrDenied`。传递给`web.Fail`，它响应`403`。大多数应用程序通过首先在回调处理函数中检查它来将用户发送回登录页面：

```go
profile, err := social.User(r, social.Provider(r.PathValue("provider")))
if errors.Is(err, social.ErrDenied) {
	return web.Redirect("/login")
}
if err != nil {
	return web.Fail(err)
}
```

将其他错误传递至`web.Fail`。 `social.ErrInvalidState`是`403`，用于不属于此会话登录的回调，例如再次打开的旧回调 URL。对于失败的提供程序，`*social.ProviderError` 是`502`，Laravel 会报告它，因此您可以在日志中找到原因。

<a name="access-scopes-and-optional-parameters"></a>
### 访问范围和可选参数

默认情况下，每个提供商都会要求用户提供个人资料和电子邮件地址。要请求更多信息，例如访问用户的 GitHub 存储库，请使用范围调用`social.RedirectWith`。他们添加到默认值：

```go
func ConnectGitHub(r *web.Request) *web.Response {
	return social.RedirectWith(r, social.GitHub, social.Options{Scopes: []string{"repo"}})
}
```

一些提供商接受重定向上的其他参数。例如，`prompt=select_account`使 Google 和 Microsoft 显示他们的帐户选择器，即使用户仅登录一个帐户：

```go
return social.RedirectWith(r, social.Google, social.Options{
	Params: url.Values{"prompt": {"select_account"}},
})
```

不要将`state`、`scope`或`redirect_uri`放入`Params`中。社交登录会自行设置它们，并且`RedirectWith`会对它们产生panic。使用`Scopes`询问范围。

<a name="dynamic-client-credentials"></a>
### 动态客户端凭证

Laravel 默认从 `.env` 读取各服务商的 OAuth 凭证。如果每个团队都将自己的 OAuth 客户端配置存放在数据库中，可以在运行时加载凭证，并将团队对应的 `config.OAuthClient` 同时传给 `social.RedirectWith` 和 `social.UserWith`。

```go
options := social.Options{Client: &config.OAuthClient{
	ClientID:     team.GoogleClientID,
	ClientSecret: team.GoogleClientSecret,
	RedirectURI:  fmt.Sprintf("/auth/google/callback?team=%d", team.ID),
}}

// Redirect...
return social.RedirectWith(r, social.Google, options)

// Callback...
profile, err := social.UserWith(r, social.Google, options)
if err != nil {
	return web.Fail(err)
}
```

传入 `Client` 后，可以省略 `.env` 中对应服务商的客户端 ID、密钥和重定向 URI。请在 OAuth 服务商处注册每个回调 URL，包括查询字符串。

<a name="retrieving-user-details"></a>
## 检索用户详细信息

`social.User`返回`*social.Profile`。这些是它的字段：

| 领域 | 类型 | 它包含什么 |
| --- | --- | --- |
| `Provider` | `social.Provider` | 用户登录时使用的提供商 |
| `ID` | `string` | 用户在提供商处的 ID。它永远不会改变 |
| `Name` | `string` | 用户的全名 |
| `Nickname` | `string` | 用户的用户名，例如 GitHub 用户名。谷歌和微软都没有 |
| `Email` | `string` | 电子邮件地址，无论提供商是否验证 |
| `EmailVerified` | `bool` | 提供商是否验证用户拥有`Email` |
| `Avatar` | `string` | 用户图片的 URL。微软没有发送一个 |
| `Token` | `social.Token` | 访问令牌，用于代表用户调用提供商的 API |
| `Raw` | `map[string]any` | 提供商所说的有关用户的所有内容 |

服务提供方未提供的字段为空。`Token`字段中的`social.Token`将访问令牌本身存放在`Access`中。提供方返回相应值时，才会设置`Refresh`和`ExpiresAt`；`Scopes`列出用户授予的权限范围。打印`social.Token`时会隐藏访问令牌，将它编码为 JSON 时则会暴露令牌。如果稍后还要调用提供方的 API，请用[加密列](encryption.md#encrypted-lists-and-structs)存储`social.Token`，并在迁移中使用`text`类型的列，例如`table.Text("github_token").Nullable()`：

```go
// models/user.go
package models

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
)

type User struct {
	ID int64 `json:"id"`
	// ...
	GitHubToken *crypt.Encrypted[social.Token] `json:"-" db:"github_token"`
}
```

`db`标签命名该列，因为下划线命名法的字段名称将是`git_hub_token`。将`profile.Token`保存在回调中，然后当需要通过[HTTP客户端](http-client.md)调用提供商的API时，读取token的`Access`：

```go
// Store the encrypted token in your callback...
err := model.Update(r, user, db.Values{"github_token": profile.Token})

// Later, read the decrypted token to call the provider's API...
if user.GitHubToken != nil {
	repos, err := httpclient.Token(user.GitHubToken.Value.Access).
		Get(r, "https://api.github.com/user/repos")
}
```

对于提供商发送的其他任何内容，请在回调中读取`Raw`。对于谷歌和微软来说，`Raw`持有用户ID令牌的声明。对于GitHub来说，它保存着GitHub的`/user`API的响应，其中包括用户的公司：

```go
company, _ := profile.Raw["company"].(string)
```

<a name="restricting-logins-to-your-organization"></a>
### 限制登录您的组织

如果只允许您自己组织的 Microsoft 帐户登录，请将[`MICROSOFT_TENANT`](#microsoft)设置为您的租户 ID。然后微软拒绝了其他所有人。

Google 需要在`social.User`返回配置文件后立即检查您的回调处理函数。 Google Workspace 帐号在`hd`声明中包含其域名，而个人帐号则没有：

```go
if profile.Provider == social.Google && profile.Raw["hd"] != "example.com" {
	return web.Abort(http.StatusForbidden)
}
```

您还可以在[`Params`](#access-scopes-and-optional-parameters)中传递`"hd": {"example.com"}`，这样 Google 的帐户选择器仅提供您组织的帐户。无论如何都要保留该检查，因为任何人都可以从 URL 中删除该参数。

<a name="adding-providers"></a>
## 添加提供商

除了 Google、GitHub 和 Microsoft 之外，您还可以使用您选择的名称注册任何 OAuth 2.0 提供商，例如 GitLab、Okta 或 Keycloak。注册后，`social.Redirect`、`social.User`和`FakeSocial`接受与内置提供者具有相同状态和 PKCE 验证的提供者名称，因此您的路由、回调处理函数和测试无需更改即可工作。在提供商的开发者设置中注册`/auth/{provider}/callback`作为回调URL，例如`/auth/gitlab/callback`。

要添加提供商，请在`bootstrap/app.go`内的选项的`Register`函数中注册一个`social.OAuth2`条目，其中包含提供商的授权 URL、令牌 URL 和用户信息 URL。在测试中，从`app.Env()`开始的读取设置尊重`.env.testing`和`laraveltest.Env`。例如，这会注册 GitLab 并让您使用`GITLAB_URL`将其指向自托管的 GitLab 实例：

```go
// bootstrap/app.go
func Options() laravel.Options {
	return laravel.Options{
		Register: func(app *laravel.Registrar) error {
			gitlab := app.Env().String("GITLAB_URL", "https://gitlab.com")

			app.SocialProvider("gitlab", social.OAuth2{
				AuthorizeURL: gitlab + "/oauth/authorize",
				TokenURL:     gitlab + "/oauth/token",
				Scopes:       []string{"openid", "profile", "email"},
				ClientID:     app.Env().String("GITLAB_CLIENT_ID"),
				ClientSecret: app.Env().String("GITLAB_CLIENT_SECRET"),
				User:         social.UserInfo(gitlab + "/oauth/userinfo"),
			})

			return nil
		},
		// ...
	}
}
```

```ini
GITLAB_URL=https://gitlab.example.com
GITLAB_CLIENT_ID=
GITLAB_CLIENT_SECRET=
```

`social.UserInfo`读取标准 OpenID Connect 用户信息端点，GitLab、Okta、Keycloak 和 Auth0 等提供商都支持这些端点。它将`sub`到`ID`、`preferred_username`到`Nickname`、`picture`到`Avatar`、`name`、`email`和`email_verified`映射到`social.Profile`上的匹配字段。端点返回的每个字段在`Raw`中也可用，例如GitLab的`groups`。在`Scopes`中包含`"openid"`，以便提供商返回标准 OpenID Connect 声明。

如果提供者的`ClientID`为空，则其路由返回`404`响应。要请求单次登录的其他范围，请将它们传递给[`social.RedirectWith`](#access-scopes-and-optional-parameters)。

如果您在[包](packages.md)中分发提供程序，请使用`app.SocialProvider("gitlab", provider)`在包的`Register`方法中注册它。在应用程序的`Register`函数中注册的提供程序优先于包提供程序和 Laravel 内置的`google`、`github`和`microsoft`提供程序。

> [!WARNING]
> `VerifiedEmail`信任提供方返回的`email_verified`字段。如果提供方由第三方管理（例如客户的 Okta 组织），哪些邮箱算作已验证由其管理员决定。仅在信任该管理员时，才可根据提供方返回的邮箱地址[链接现有帐户](#linking-existing-accounts)。

<a name="reading-profiles-from-the-providers-api"></a>
### 从提供商的 API 读取配置文件

某些 OAuth 2.0 提供商不返回标准 OpenID Connect 字段。例如，Discord 在`username`中返回用户的句柄，在`verified`中返回用户的电子邮件验证状态。对于这些提供商，提供`User`函数，使用访问令牌获取用户的个人资料：

```go
// bootstrap/app.go
Register: func(app *laravel.Registrar) error {
	app.SocialProvider("discord", social.OAuth2{
		AuthorizeURL: "https://discord.com/oauth2/authorize",
		TokenURL:     "https://discord.com/api/oauth2/token",
		Scopes:       []string{"identify", "email"},
		ClientID:     app.Env().String("DISCORD_CLIENT_ID"),
		ClientSecret: app.Env().String("DISCORD_CLIENT_SECRET"),
		User:         sociallogin.DiscordUser,
	})

	return nil
},
```

`User`函数用[HTTP客户端](http-client.md)调用Discord的API，并将响应映射到`social.Profile`：

```go
// handlers/sociallogin/discord.go
package sociallogin

import (
	"context"

	"go.laravel.com/auth/social"
	"go.laravel.com/httpclient"
)

func DiscordUser(ctx context.Context, token social.Token) (*social.Profile, error) {
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Get(ctx, "https://discord.com/api/users/@me")
	if err != nil {
		return nil, err
	}

	type discordUser struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Name     string `json:"global_name"`
		Email    string `json:"email"`
		Verified bool   `json:"verified"`
	}
	user, err := res.JSON[discordUser]()
	if err != nil {
		return nil, err
	}

	return &social.Profile{
		ID:            user.ID,
		Name:          user.Name,
		Nickname:      user.Username,
		Email:         user.Email,
		EmailVerified: user.Verified,
	}, nil
}
```

Laravel 会自动在返回的配置文件中填充`Provider`和`Token`。如果您的`User`函数返回错误或空`ID`，则登录失败并返回`*social.ProviderError`并返回`502`响应。仅当提供商明确确认用户拥有电子邮件地址时才设置`EmailVerified`，因为[链接现有帐户](#linking-existing-accounts)依赖于它。

<a name="testing"></a>
## 测试

您的测试不应登录 Google。测试客户端的`FakeSocial`方法返回一个客户端，其登录提供者会跳过它。使用该客户端，`social.Redirect`将用户发送到一个虚假 URL，并且`social.User`返回您提供的配置文件，而无需询问提供商或检查会话：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"

	"app/tests"
)

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Taylor Otwell",
		Email:         "taylor@laravel.com",
		EmailVerified: true,
	})

	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK()
	client.AssertDatabaseHas("users", db.Values{
		"email":       "taylor@laravel.com",
		"provider_id": "google-123",
	})
}
```

假客户端与`client`共享其cookie，因此其登录的用户在`client`的请求中保持登录状态。

虚假个人资料的`Raw`是`nil`，因此读取它的代码（例如[`hd`检查](#restricting-logins-to-your-organization)）不会发现任何声明并拒绝用户。向虚假个人资料提供提供商将在`Raw`中发送的声明：

```go
google := client.FakeSocial(social.Google, &social.Profile{
	ID:            "google-123",
	Email:         "taylor@example.com",
	EmailVerified: true,
	Raw:           map[string]any{"hd": "example.com"},
})
```

要测试使用未经验证的电子邮件地址到达的用户，请将`EmailVerified`保留为 false。要测试取消的用户，请使用`FakeSocialDenied`。该测试期望来自[当用户取消时](#when-the-user-cancels)的回调，该回调将它们发送回登录页面：

```go
client.FakeSocialDenied(social.Microsoft).Get("/auth/microsoft/callback").AssertRedirect("/login")
```
