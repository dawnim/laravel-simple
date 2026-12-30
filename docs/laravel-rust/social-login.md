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
- [检索用户详细信息](#retrieving-user-details)
    - [限制登录您的组织](#restricting-logins-to-your-organization)
- [添加提供商](#adding-providers)
    - [从提供商的 API 读取配置文件](#reading-profiles-from-the-providers-api)
- [测试](#testing)

<a name="introduction"></a>
## 简介

让用户使用现有的 Google、GitHub 或 Microsoft 帐户登录可以消除创建另一个密码的麻烦。您也可以[添加其他提供商](#adding-providers)，例如GitLab、Discord，或者您公司自己的OAuth服务器。 `laravel::auth::social`模块处理 OAuth 重定向、状态验证和配置文件查找，返回用户的提供商 ID、名称和电子邮件地址，以便您的应用程序可以存储所需的任何内容并使用[`Auth`](authentication.md#logging-in-a-user-you-already-have)登录用户。

由于社交登录将OAuth状态存储在[会话](session.md)中，因此将其路由注册在`web`中间件组中。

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

创建应用程序时，控制台还会要求提供回调 URL。这是提供商批准您的申请后将用户发送到的地方。 Laravel 期望应用程序的 URL 包含`/auth/{provider}/callback`，例如`https://example.com/auth/google/callback`。为了本地发展，也请注册`http://localhost:8000/auth/google/callback`。

要使用其他回调 URL，请将`GOOGLE_REDIRECT_URI`、`GITHUB_REDIRECT_URI`或`MICROSOFT_REDIRECT_URI`设置为您在提供商处注册的 URL，并将[回拨路由](#routing)设置为相同的路径。路径本身与应用程序的 URL 相关：

```ini
GOOGLE_REDIRECT_URI=/login/google/callback
```

<a name="google"></a>
### Google

在[谷歌云控制台](https://console.cloud.google.com/apis/credentials)中，创建**Web应用程序** 类型的**OAuth客户端ID** ，并在**授权重定向URI** 下添加您的回调URL。

<a name="github"></a>
### GitHub

在 GitHub 设置中，打开 **开发人员设置** ，然后打开 **OAuth 应用程序** ，然后创建一个新应用程序。它的**授权回调URL** 是您的回调URL。

如果您的公司运行 GitHub Enterprise Server，请在该服务器上创建 OAuth 应用程序，并将`GITHUB_URL`设置为您的服务器地址。 Laravel 将引导用户登录并从其`/api/v3` API 读取他们的个人资料：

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

在**令牌配置**下，将`xms_edov`可选声明添加到ID令牌。此声明确认工作或学校帐户的电子邮件地址已通过 Microsoft 验证；如果没有它，Laravel 会将这些地址视为未经验证，并且不会[链接帐户](#linking-existing-accounts)给现有用户。个人 Microsoft 帐户不需要此声明。

<a name="preparing-your-users-table"></a>
## 准备您的用户表

您的`users`表需要`provider`和`provider_id`列来存储每个用户链接的社交帐户，以及一个可以为空的`password`列用于存储没有密码注册的用户。本次迁移更新了默认的`users`表：

```rust
// database/migrations/2026_11_06_120000_add_social_login_to_users_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .alter("users", |table| {
            table.string("password").nullable().change();
            table.string("provider").nullable();
            table.string("provider_id").nullable();

            table.unique(["provider", "provider_id"]);
        })
        .await
}
```

然后将字段添加到您的`User`模型中，并将其密码设置为`Option`。 `Provider`字段存储提供者的名称，例如`google`或`github`：

```rust
// src/models/user.rs
use laravel::auth::social::Provider;
use laravel::auth::{Authenticatable, RememberToken};
use laravel::hash::PasswordHash;
use laravel::model::model;
use laravel::time::Timestamp;

#[model]
#[derive(Authenticatable)]
pub struct User {
    pub id: i64,
    pub name: String,
    pub email: String,
    pub email_verified_at: Option<Timestamp>,
    #[serde(skip)]
    pub password: Option<PasswordHash>,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    pub provider: Option<Provider>,
    pub provider_id: Option<String>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
```

您的登录表单对于拥有密码的用户仍然有效。通过提供商注册的用户无法通过表单登录，除非他们设置了带有[密码重置](passwords.md)的密码。

<a name="authentication"></a>
## 身份认证

<a name="routing"></a>
### 路由

要让用户通过提供商登录，您需要两种路由：一种将用户发送到提供商，另一种在用户返回时接收用户。 `{provider}`参数让一对路由为每个提供商提供服务。将它们添加到[`RedirectIfAuthenticated`](authentication.md#pages-for-guests-only)组中的`src/routes/web.rs`，以及其他访客专用页面：

```rust
use laravel::auth::RedirectIfAuthenticated;
use laravel::prelude::*;

use crate::http::handlers::social;

pub fn routes(route: &mut Router) {
    route.middleware(RedirectIfAuthenticated).group(|route| {
        route.get("/auth/{provider}/redirect", social::redirect);
        route.get("/auth/{provider}/callback", social::callback);
    });
}
```

重定向处理函数将提供程序传递给`social::redirect`，这会将用户发送到提供程序的登录页面：

```rust
// src/http/handlers/social.rs
use laravel::auth::social::{self, Provider};
use laravel::prelude::*;

pub async fn redirect(Params(provider): Params<Provider>) -> laravel::Result<Redirect> {
    social::redirect(provider)
}
```

`social::redirect`接受`google`、`github`、`microsoft`和[您添加的提供商](#adding-providers)的名称。 URL 中的任何其他名称都会返回`404`。未配置客户端 ID 和密钥的提供者也会返回`404`并记录一条警告，指出缺少的环境变量。

从您的登录页面链接到重定向路由。 Inertia的`<Link>`与普通的`<a>`标签一样有效。对于`<Link>`访问，`social::redirect`告诉Inertia让您的应用程序保持完整页面加载，因为后台请求无法遵循到提供者的重定向：

```tsx
import { Link } from "@inertiajs/react";

<Link href="/auth/google/redirect">Continue with Google</Link>
<Link href="/auth/microsoft/redirect">Continue with Microsoft</Link>
```

<a name="logging-the-user-in"></a>
### 正在登录用户

当用户批准您的申请时，提供商会将他们重定向回您的回调路由。 `social::user`验证回调状态是否与当前会话的登录尝试匹配，并从提供商处获取用户的个人资料。此回调处理函数在首次登录时创建帐户并使用户登录：

```rust
use laravel::auth::Auth;
use laravel::auth::social::{self, Provider};
use laravel::model::{create, update};
use laravel::prelude::*;

use crate::http::handlers::{dashboard, login};
use crate::models::User;

pub async fn callback(
    Params(provider): Params<Provider>,
    auth: Auth<User>,
) -> laravel::Result<Redirect> {
    let profile = social::user(provider).await?;

    let Some(user) = find_or_create_user(&profile).await? else {
        return Ok(
            redirect!(login::show)
                .with("status", "We couldn't confirm your email address."),
        );
    };

    auth.login(&user).remember(true).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}

async fn find_or_create_user(profile: &social::User) -> laravel::Result<Option<User>> {
    let linked = User::first_where(
        User::provider.eq(&profile.provider) & User::provider_id.eq(&profile.id),
    )
    .await?;

    if linked.is_some() {
        return Ok(linked);
    }

    let Some(email) = profile.verified_email() else {
        return Ok(None);
    };

    if let Some(mut user) = User::first_where(User::email.eq(email)).await? {
        if user.email_verified_at.is_none() {
            update!(user { password: None, email_verified_at: laravel::now() }).await?;
        }

        if user.provider.is_none() {
            update!(user { provider: &profile.provider, provider_id: &profile.id }).await?;
        }

        return Ok(Some(user));
    }

    let user = create!(User {
        name: profile.name.as_deref().unwrap_or(email),
        email,
        email_verified_at: laravel::now(),
        provider: &profile.provider,
        provider_id: &profile.id,
    })
    .await?;

    Ok(Some(user))
}
```

处理函数通过提供商的 ID 找到回访用户，当他们在提供商处更改电子邮件地址时，该 ID 保持不变。始终首先通过`profile.provider`和`profile.id`查找用户，而不要仅通过电子邮件查找用户。

提供商确认了新用户的电子邮件地址，因此处理函数将其标记为已验证，并且用户不会获得[验证邮件](verification.md)。当提供商未发送经过验证的地址时，处理函数会将用户发送回登录页面并显示一条消息。

<a name="linking-existing-accounts"></a>
### 关联现有帐户

使用密码注册的用户稍后可以点击“**继续使用 Google** ”。上面的处理函数通过电子邮件地址找到他们的帐户，将其链接到他们的 Google 帐户，然后登录。

在链接从未验证过电子邮件地址的帐户之前，处理函数会清除该帐户的密码。如果没有这一步，攻击者就可以使用其他人的电子邮件地址和选定的密码进行注册，等待真正的所有者使用 Google 登录，然后使用该密码登录。清除密码还会使所有现有会话失效并记住 cookie。由于提供商已验证电子邮件地址的所有权，处理函数会将其标记为已验证；如果用户以后想要密码，可以通过[密码重置](passwords.md)设置。

仅通过返回`verified_email`的电子邮件地址链接帐户。仅当提供商确认用户控制该地址时，它才会返回该地址。未经验证的地址可能是任何人的。例如，任何 Microsoft 组织的管理员都可以向其帐户之一提供您的用户的电子邮件地址。通过该地址链接将使他们能够以您的用户身份登录。

当您需要电子邮件用于显示或联系目的而不是帐户链接时，请阅读`profile.email`。即使未经验证，它也会提供地址，`verified`表示提供者是否确认所有权。

<a name="when-the-user-cancels"></a>
### 当用户取消时

当用户在提供商的同意屏幕上拒绝时，`social::user`返回`social::Error::Denied`，如果用`?`传播，则返回`403`。要将用户重定向回登录页面，请匹配回调处理函数中的结果：

```rust
let profile = match social::user(provider).await {
    Ok(profile) => profile,
    Err(social::Error::Denied) => return Ok(redirect!(login::show)),
    Err(error) => return Err(error.into()),
};
```

用`?`传播剩余的错误。当回调状态与此会话中启动的登录不匹配时，例如重新打开旧的回调 URL，`Error::InvalidState`返回`403`。当提供者返回错误或不受信任的响应时，`Error::Provider`返回`502`，Laravel 会自动记录详细信息。

<a name="access-scopes-and-optional-parameters"></a>
### 访问范围和可选参数

默认情况下，每个提供商都会要求用户提供个人资料和电子邮件地址。要请求更多信息，例如访问用户的 GitHub 存储库，请以`social::provider`开头并在重定向之前添加范围。范围添加到默认值：

```rust
use laravel::auth::social::{self, Provider};
use laravel::prelude::*;

pub async fn connect_github() -> laravel::Result<Redirect> {
    social::provider(Provider::GITHUB).scopes(["repo"]).redirect()
}
```

一些提供商接受重定向上的其他参数。例如，`prompt=select_account`使 Google 和 Microsoft 显示他们的帐户选择器，即使用户仅登录一个帐户：

```rust
social::provider(Provider::GOOGLE).with([("prompt", "select_account")]).redirect()
```

社交登录本身会设置`state`、`scope`、`redirect_uri`和其他一些参数，如果您传递其中之一，`with`就会出现panic。使用`scopes`询问范围。

<a name="retrieving-user-details"></a>
## 检索用户详细信息

`social::user`返回包含提供商返回的配置文件字段的`social::User`：

| 领域 | 类型 | 描述 |
| --- | --- | --- |
| `provider` | `Provider` | 用户登录时使用的提供商 |
| `id` | `String` | 用户的稳定提供商ID |
| `name` | `Option<String>` | 用户的全名 |
| `nickname` | `Option<String>` | 用户的用户名，例如 GitHub 用户名（`None`代表 Google 和 Microsoft） |
| `email` | `Option<Email>` | 电子邮件地址（`email.address`）以及提供商是否验证（`email.verified`） |
| `avatar` | `Option<String>` | 用户头像URL（微软为`None`） |
| `token` | `Token` | 用于代表用户调用提供商的 API 的 OAuth 访问令牌 |
| `raw` | `serde_json::Value` | 提供商返回的原始声明或配置文件有效负载 |

`Token`持有 OAuth 凭据：`access`（`String`）、`refresh`（`Option<String>`）、`expires_at`（`Option<Timestamp>`）和`scopes`（`Vec<String>`）。如果稍后需要调用提供商的API，请将`Token`存储在[加密列](encryption.md#encrypted-lists-and-structs)中：

```rust
// src/models/user.rs
use laravel::auth::social::Token;
use laravel::crypt::Encrypted;
use laravel::model::model;

#[model]
pub struct User {
    pub id: i64,
    // ...
    #[serde(skip)]
    pub github_token: Option<Encrypted<Token>>,
}
```

回调时保存`profile.token`，然后在需要调用提供商的API时读取`token.access`：

```rust
use laravel::http::client;
use laravel::model::update;

// Store the encrypted token in your callback...
update!(user { github_token: profile.token }).await?;

// Later, read the decrypted token to call the provider's API...
if let Some(token) = &user.github_token {
    let repos = client::get("https://api.github.com/user/repos")
        .token(&token.access)
        .await?;
}
```

对于提供商发送的其他任何内容，请在回调中读取`raw`。对于谷歌和微软来说，`raw`持有用户ID令牌的声明。对于GitHub来说，它保存着GitHub的`/user`API的响应，其中包括用户的公司：

```rust
let company = profile.raw["company"].as_str();
```

<a name="restricting-logins-to-your-organization"></a>
### 限制登录您的组织

如果只允许您自己组织的 Microsoft 帐户登录，请将[`MICROSOFT_TENANT`](#microsoft)设置为您的租户 ID。然后微软拒绝了其他所有人。

Google 需要在`social::user`返回配置文件后立即检查您的回调处理函数。 Google Workspace 帐号在`hd`声明中包含其域名，而个人帐号则没有：

```rust
laravel::abort_if(profile.provider == Provider::GOOGLE && profile.raw["hd"] != "example.com", 403)?;
```

您还可以将`("hd", "example.com")`传递给[`with`](#access-scopes-and-optional-parameters)，这样 Google 的帐户选择器就只提供您组织的帐户。无论如何都要保留该检查，因为任何人都可以从 URL 中删除该参数。

<a name="adding-providers"></a>
## 添加提供商

如果您的用户通过 Laravel 不包含的开箱即用服务（例如 GitLab、Okta 或 Keycloak）登录，您可以使用您选择的任何名称注册自己的 OAuth 2.0 提供商。注册后，`social::redirect`、`social::user`和`social::fake`接受该名称以及`google`，因此该页面上的路由、回调处理函数和测试无需更改即可工作。将`/auth/gitlab/callback`注册为提供商的回调 URL，就像在 Google 中一样。

Laravel 自动处理自定义提供程序的 OAuth 状态、PKCE、会话验证和令牌交换。

要添加提供者，请实现`social::Driver`trait。您的驱动程序提供提供商的授权 URL、令牌 URL 和默认范围，并且其`user`方法从颁发的令牌加载用户的配置文件。例如，此 GitLab 驱动程序从字段读取其服务器地址，因此它可以与`gitlab.com`和自托管的 GitLab 实例一起使用：

```rust
// src/social.rs
use laravel::auth::social::{self, Driver, Profile, Tokens};

pub struct GitLab {
    pub url: String,
}

impl Driver for GitLab {
    fn authorize_url(&self) -> String {
        format!("{}/oauth/authorize", self.url)
    }

    fn token_url(&self) -> String {
        format!("{}/oauth/token", self.url)
    }

    fn scopes(&self) -> &[&str] {
        &["openid", "profile", "email"]
    }

    async fn user(&self, tokens: &Tokens<'_>) -> Result<Profile, social::Error> {
        tokens.user_info(format!("{}/oauth/userinfo", self.url)).await
    }
}
```

`tokens.user_info`从 OpenID Connect 用户信息端点获取配置文件，GitLab、Okta、Keycloak 和 Auth0 都提供该端点。它将`sub`到`id`、`preferred_username`到`nickname`、`picture`到`avatar`、`name`、`email`和`email_verified`映射到同名字段，同时保留`raw`中的每个声明，以便您可以阅读额外内容，例如 GitLab 的`groups`。将`openid`范围包含在`scopes`中，以便提供者返回这些标准声明。

给服务器地址一个自己的[配置部分](configuration.md#your-own-config-sections)，放在你的其他服务旁边，这样每个环境都可以将其设置为`.env`：

```rust
// src/config/services.rs
use laravel::config::Section;

#[derive(Debug, Clone, Section)]
pub struct GitLabConfig {
    #[env("GITLAB_URL", default = "https://gitlab.com")]
    pub url: String,
}
```

然后将驱动程序注册到`src/app.rs`名下。您传递给`social().extend`的闭包接收您的应用程序的配置，因此它可能会读取以下部分：

```rust
// src/app.rs
use crate::config::services::GitLabConfig;
use crate::social::GitLab;

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_services(|app| {
            app.social().extend("gitlab", |config| GitLab {
                url: config.section::<GitLabConfig>().url.clone(),
            });
        })
        // ...
}
```

Laravel 从以提供者命名的环境变量中读取提供者的客户端 ID 和密钥（将`-`替换为`_`，因此`gitlab-work`读取为`GITLAB_WORK_CLIENT_ID`）：

```ini
GITLAB_URL=https://gitlab.example.com
GITLAB_CLIENT_ID=
GITLAB_CLIENT_SECRET=
```

在设置两个凭据之前，提供程序的路由将返回`404`并记录一条警告，指出缺少的变量。要请求单次登录的其他范围，请将它们传递给[`scopes`](#access-scopes-and-optional-parameters)。

在`google`、`github`或`microsoft`下注册提供商会替换 Laravel 的内置驱动程序。如果您通过[包](packages.md)运送提供商，请通过您的服务提供商的`register`方法调用`app.social().extend(..)`。应用程序注册在包之后运行，因此应用程序始终可以通过以相同名称注册自己的包来覆盖包的提供者。

> [!WARNING]
> `verified_email`相信提供者的`email_verified`声明。在其他人管理的提供商（例如客户的 Okta 组织）上，该管理员决定哪些地址算作已验证。 [链接现有帐户](#linking-existing-accounts) 仅通过您信任的管理员的提供商提供电子邮件地址。

<a name="reading-profiles-from-the-providers-api"></a>
### 从提供商的 API 读取配置文件

一些提供商返回自己的 JSON 格式，而不是 OpenID Connect 的标准声明。例如，Discord 将句柄存储在`username`中，并在`verified`中报告电子邮件验证。对于像 Discord 这样的提供商，请使用`user`内的[HTTP客户端](http-client.md)来获取用户的个人资料，并将字段映射到`social::Profile`上：

```rust
// src/social.rs
use laravel::auth::social::{self, Driver, Email, Profile, Tokens};
use laravel::http::client;
use serde_json::Value;

pub struct Discord;

impl Driver for Discord {
    fn authorize_url(&self) -> String {
        "https://discord.com/oauth2/authorize".to_owned()
    }

    fn token_url(&self) -> String {
        "https://discord.com/api/oauth2/token".to_owned()
    }

    fn scopes(&self) -> &[&str] {
        &["identify", "email"]
    }

    async fn user(&self, tokens: &Tokens<'_>) -> Result<Profile, social::Error> {
        let user: Value = client::get("https://discord.com/api/users/@me")
            .token(tokens.access_token())
            .ensure_successful()
            .await
            .and_then(|response| response.json())
            .map_err(|error| social::Error::Provider(error.to_string()))?;

        Ok(Profile {
            id: user["id"].as_str().unwrap_or_default().to_owned(),
            name: user["global_name"].as_str().map(str::to_owned),
            nickname: user["username"].as_str().map(str::to_owned),
            email: user["email"].as_str().map(|address| Email {
                address: address.to_owned(),
                verified: user["verified"] == true,
            }),
            avatar: None,
            raw: user,
        })
    }
}
```

Laravel 将提供者名称和访问令牌附加到您的`Profile`以构建`social::user`返回的`social::User`。如果`user`返回错误或空`id`，Laravel 登录失败并返回`502`响应并报告错误。仅当提供商明确报告其验证了电子邮件地址时才设置`verified: true`，因为[帐户关联](#linking-existing-accounts)依赖于它。

如果提供商像 Google 那样返回 OpenID Connect ID 令牌以及访问令牌，您可以使用`tokens.id_token()`解码其声明，而不是调用 API。 Laravel 验证 ID 令牌是否已颁发给您的客户端 ID，并且您的`user`方法应该验证其`iss`（颁发者）声明。

<a name="testing"></a>
## 测试

您的测试不应登录 Google。 `social::fake()`只要您持有它返回的句柄，就会替换每个提供者。当它这样做时，`social::redirect`将用户发送到一个虚假的 URL，并且`social::user`返回您提供的用户，而不询问提供商或检查会话。

使用`social::User::fake`构建该用户，它采用该用户的提供商 ID：

```rust
use laravel::auth::social::{self, Provider};
use laravel::testing::prelude::*;

#[laravel::test]
async fn people_can_sign_up_with_google(app: Application) {
    let social = social::fake().with(
        Provider::GOOGLE,
        social::User::fake("google-123")
            .name("Taylor Otwell")
            .verified_email("taylor@laravel.com"),
    );

    app.get("/auth/google/redirect").await.assert_redirect();

    social.assert_redirected(Provider::GOOGLE);

    let response = app.get("/auth/google/callback").await;

    response.assert_redirect_to("/dashboard");

    app.get("/dashboard").with_cookies_from(&response).await.assert_ok();

    app.assert_database_has(
        "users",
        json!({ "email": "taylor@laravel.com", "provider_id": "google-123" }),
    ).await;
}
```

假用户的`raw`是`null`，因此读取它的代码（例如[`hd`检查](#restricting-logins-to-your-organization)）不会发现任何声明并拒绝该用户。向虚假用户提供提供商将通过`raw`发送的声明：

```rust
let _social = social::fake().with(
    Provider::GOOGLE,
    social::User::fake("google-123")
        .verified_email("taylor@example.com")
        .raw(json!({ "hd": "example.com" })),
);
```

要测试使用未经验证的电子邮件地址到达的用户，请使用`unverified_email`而不是`verified_email`。要测试取消的用户，请使用`denied`。该测试期望来自[当用户取消时](#when-the-user-cancels)的回调，该回调将它们发送回登录页面：

```rust
let _social = social::fake().denied(Provider::MICROSOFT);

app.get("/auth/microsoft/callback").await.assert_redirect_to("/login");
```

`social::fake()`也接受任何[您添加的提供商](#adding-providers)的名称，例如`.with("gitlab", social::User::fake("1234"))`。
