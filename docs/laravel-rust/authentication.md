# 身份认证

- [简介](#introduction)
- [设置](#setting-up)
    - [您的用户类型](#your-user-type)
    - [注册会话防护](#registering-a-guard)
    - [标记页面](#marking-pages)
- [用户登录](#logging-users-in)
    - [尝试登录](#attempting-a-login)
    - [限制登录尝试](#throttling-login-attempts)
    - [记住用户](#remembering-users)
    - [使用已有用户对象登录](#logging-in-a-user-you-already-have)
    - [自行处理登录失败](#handling-a-failed-login-yourself)
- [检索登录用户](#retrieving-the-logged-in-user)
- [保护路由](#protecting-routes)
    - [重定向未登录用户](#redirecting-guests)
    - [仅供访客使用的页面](#pages-for-guests-only)
- [注销](#logging-out)
    - [注销其他设备](#logging-out-other-devices)
- [更改密码](#changing-a-password)
- [无状态认证](#request-guards)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 提供由[会话](session.md)和“记住我”cookie 以及[密码重置](passwords.md)和[电子邮件验证](verification.md)支持的内置身份验证，同时让您的应用程序控制自己的登录页面和表单。如果您希望用户使用 Google、GitHub 或 Microsoft 登录，请查看[社交登录](social-login.md)指南。

身份验证通过“守卫”和“用户提供者”进行。守卫识别每个传入请求的用户，而提供者从存储（通常是您的`users`表）加载该用户。内置会话防护在`web`条路由上使用会话cookie；对于基于token的API，可以定义[请求认证守卫](#request-guards)。

一旦身份验证确定了用户是谁，[授权](authorization.md)将决定允许他们执行哪些操作。

<a name="setting-up"></a>
## 设置

新应用程序包括`User`模型、`users`迁移以及在`src/app.rs`中注册的会话防护，同时将登录、注册和注销路由留给您的应用程序。下面的部分将介绍每个部分，以便您可以自定义它们，例如通过用户名而不是电子邮件登录用户。

<a name="your-user-type"></a>
### 您的用户类型

您的用户是派生出`Authenticatable`的[模型](models.md)。派生程序从`id`、`password`和`remember_token`字段中读取用户的 ID、密码哈希和记住令牌。 `src/models/user.rs`中默认的`User`模型是这样的：

```rust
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
    pub password: PasswordHash,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
```

`PasswordHash`和`RememberToken`都不实现`Serialize`，因此`User`只有在跳过这两个字段后才会编译。这样，密码哈希值和记住令牌都不会泄漏到页面或 JSON 响应中。

用户使用他们的电子邮件地址登录。如需通过其他栏目（例如用户名）登录，请将其字段标记为`#[auth(username)]`。

`users`表需要一个`password`列和一个可为空的`remember_token`列。默认迁移会同时创建：

```rust
tx.schema()
    .create("users", |table| {
        table.id();
        table.string("name");
        table.string("email").unique();
        table.timestamp("email_verified_at").nullable();
        table.string("password");
        table.remember_token();
        table.timestamps();
    })
    .await
```

<a name="registering-a-guard"></a>
### 注册会话防护

会话防护将登录用户的 ID 保留在会话中，并在每次请求时向提供者询问该用户。当你的用户是模型时，提供者是`model::Users`，它通过模型的查询找到他们。在`src/app.rs`中用它注册守卫：

```rust
use laravel::model;

use crate::models::User;

Application::configure()
    .with_auth(|auth, _| {
        auth.session::<model::Users<User>>();
    })
```

`model::Users`通过电子邮件地址（或标有`#[auth(username)]`的列）查找用户。如果您需要阻止特定帐户访问您的应用程序，例如已暂停的用户，您可以在[中间件](middleware.md)中拒绝他们的请求或在[登录](#handling-a-failed-login-yourself)中检查他们的帐户状态。

应用程序为一种用户类型注册单个会话防护。对于管理员等角色，将角色存储在`User`模型中，并在[策略](authorization.md)中进行检查。

<a name="marking-pages"></a>
### 标记页面

Laravel 需要知道哪些路由服务于一些核心身份验证页面，以便它可以将访客重定向到您的登录表单并生成密码重置或电子邮件验证链接。将每个对应的handler注释为`#[laravel::auth::page(..)]`：

```rust
use laravel::inertia::{self, Page, props};

#[laravel::auth::page(login)]
pub async fn show_login() -> Page {
    inertia::render("auth/Login", props! {})
}
```

该属性不会更改处理函数，因此您可以照常路由它并链接到它。您不需要标记每一页；仅注释您的应用程序实际使用的（例如，如果您的应用程序不需要电子邮件验证，则省略`verification_notice`和`verify_email`）：

| 属性 | 页面 | 谁将用户发送到那里 |
| --- | --- | --- |
| `#[laravel::auth::page(login)]` | 登录页面 | [`Authenticate`](#redirecting-guests)，给客人 |
| `#[laravel::auth::page(home)]` | 登录用户的主页，例如仪表板 | [`RedirectIfAuthenticated`](#pages-for-guests-only)，针对已登录用户 |
| `#[laravel::auth::page(reset_password)]` | 设置新密码的表单 | 链接在[密码重置电子邮件](passwords.md#sending-reset-links) |
| `#[laravel::auth::page(verification_notice)]` | 要求用户验证电子邮件的页面 | [`RequireVerifiedEmail`](verification.md#requiring-a-verified-email)，对于还没有的用户 |
| `#[laravel::auth::page(verify_email)]` | 验证电子邮件的处理函数 | 链接在[验证邮件](verification.md#sending-verification-links) |

<a name="logging-users-in"></a>
## 用户登录

用户通过登录页面上的表单登录。表单发布到的处理函数检查用户的电子邮件和密码，然后将用户存储在会话中，以便您的处理函数可以在以后的请求中检索它们。

<a name="attempting-a-login"></a>
### 尝试登录

在该处理函数中，以`Auth<User>`作为参数，并使用表单中的电子邮件和密码调用`attempt`。它找到用户，检查密码，然后登录：

```rust
use laravel::auth::Auth;
use laravel::hash::Password;
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[transform(lowercase)]
    #[validate(required, email)]
    email: String,
    #[validate(required)]
    password: Password,
    #[serde(default)]
    remember: bool,
}

pub async fn login(auth: Auth<User>, form: Valid<Login>) -> laravel::Result<Redirect> {
    auth.attempt(&form.email, &form.password).remember(form.remember).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}
```

该表单将其`password`字段声明为`laravel::hash::Password`而不是`String`。 `Password`将纯文本密码保留在日志之外，并且当密码太长而无法哈希时，字段验证将失败。要了解更多信息，请查看哈希指南的[密码字段](hashing.md#password-fields)部分。

当电子邮件或密码错误时，`attempt`返回[验证](validation.md)错误。浏览器返回到带有“这些凭据与我们的记录不匹配”的表单。在`email`字段上，JSON客户端得到`422`。如果`User`标记了字段`#[auth(username)]`，则错误会出现在该字段上，因此请为表单字段指定相同的名称。

成功后，`attempt`重新生成会话ID，将用户存储在会话中，并返回用户。 `Redirect::intended`将用户发送回他们最初尝试访问的URL，然后[`Authenticate`](#redirecting-guests)将他们重定向到登录，回退到您指定的路由。

Laravel 使用 Bcrypt 对密码进行哈希处理。当您提出`BCRYPT_ROUNDS`时，`attempt`会在下次登录时自动使用新的工作因素重新哈希用户的密码，如[哈希](hashing.md#determining-if-a-password-needs-to-be-rehashed)所述。

<a name="throttling-login-attempts"></a>
### 限制登录尝试

限制您的登录处理函数，使攻击者无法每分钟尝试数千个密码。要仅计算失败的尝试并在用户登录后清除计数器，请提取`ValidRequest<Login>`以便获得客户端的 IP 地址，在调用`attempt`之前检查[速率限制](rate-limiting.md#counting-only-some-attempts)，仅在失败时调用`hit`：

```rust
use laravel::auth::Auth;
use laravel::prelude::*;
use laravel::rate_limit::{self, Limit};
use laravel::validation::ValidRequest;

pub async fn login(auth: Auth<User>, login: ValidRequest<Login>) -> laravel::Result<Redirect> {
    let limit = Limit::per_minute(5);

    let key = format!("login:{}|{}", login.email.to_lowercase(), login.request().ip());

    rate_limit::check(&key, limit).await??;

    if let Err(error) = auth.attempt(&login.email, &login.password).remember(login.remember).await {
        rate_limit::hit(&key, limit).await?;
        return Err(error);
    }

    rate_limit::clear(&key).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}
```

<a name="remembering-users"></a>
### 记住用户

许多应用程序在其登录表单上显示“记住我”复选框。调用`attempt`时将其布尔值传递给`remember`：

```rust
auth.attempt(&form.email, &form.password)
    .remember(form.remember)
    .await?;
```

被记住的用户会收到一个持续 400 天的加密 cookie。他们的会话过期后，cookie 会在他们下次访问时自动让他们重新登录。

<a name="logging-in-a-user-you-already-have"></a>
### 使用已有用户对象登录

要登录用户而不检查密码，例如注册后立即登录，请将其传递给`login`：

```rust
use laravel::auth::Auth;
use laravel::hash::Password;
use laravel::model::create;
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct SignUp {
    #[validate(required, max_length(255))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, email, unique(User::email))]
    email: String,
    #[validate(required, password, confirmed)]
    password: Password,
}

pub async fn sign_up(
    auth: Auth<User>,
    Valid(form): Valid<SignUp>,
) -> laravel::Result<Redirect> {
    let user = create!(User {
        name: &form.name,
        email: &form.email,
        password: &form.password,
    })
    .await?;

    auth.login(&user).await?;

    Ok(redirect!(dashboard::show))
}
```

`create!`为您对密码进行哈希处理，因此纯文本永远不会到达您的数据库。 `login`也取`.remember(true)`。

在 PostgreSQL 和 SQLite 上，文本比较区分大小写，因此在注册或登录期间`Taylor@example.com`和`taylor@example.com`不匹配。添加`#[transform(lowercase)]`可以在`unique(User::email)`和`attempt`运行之前标准化电子邮件地址。要了解更多信息，请查看验证指南的[转换输入字段](validation.md#transforming-input-fields)部分。

<a name="handling-a-failed-login-yourself"></a>
### 自行处理登录失败

在内部，`attempt`调用`validate`，然后调用`login`。当您想要在失败时自定义行为时，请自行调用这两种方法：`validate`检查电子邮件和密码并返回`Option<User>`而不登录用户。

例如，假设您的`users`表有一个可为空的`suspended_at`列。 `Login`表单[上面](#attempting-a-login)的处理函数会记录失败的尝试，并通知暂停的用户其帐户被锁定的原因：

```rust
use laravel::auth::Auth;
use laravel::prelude::*;
use laravel::validation::invalid;

pub async fn login(auth: Auth<User>, form: Valid<Login>) -> laravel::Result<Redirect> {
    let Some(user) = auth.validate(&form.email, &form.password).await? else {
        tracing::info!(email = form.email, "failed login");

        invalid!(email => "These credentials do not match our records.");
    };

    if user.suspended_at.is_some() {
        invalid!(email => "This account has been suspended.");
    }

    auth.login(&user).remember(form.remember).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}
```

<a name="retrieving-the-logged-in-user"></a>
## 检索登录用户

对于需要经过身份验证的用户的处理函数，请提取`Authenticated<User>`，它直接取消引用您的`User`模型：

```rust
use laravel::auth::Authenticated;
use laravel::inertia::{self, Page, props};

pub async fn show(user: Authenticated<User>) -> Page {
    inertia::render("Dashboard", props! { "name" => &user.name })
}
```

如果访客点击了路由，Laravel 会在处理函数运行之前将其重定向到登录页面（或对 JSON 请求响应`401`），匹配[`Authenticate`](#redirecting-guests)中间件。

对于访客和登录用户均可访问的路由，提取`Auth<User>`并调用`auth.user().await?`，返回`Option<User>`：

```rust
use laravel::auth::Auth;
use laravel::inertia::{self, Page, props};

pub async fn home(auth: Auth<User>) -> laravel::Result<Page> {
    let name = auth.user().await?.map(|user| user.name);

    Ok(inertia::render("Home", props! { "name" => name }))
}
```

`Auth<User>`还提供`check()`（返回`bool`）和`id()`（返回`Option<Id>`），并且可以在任何支持提取器的地方工作，包括[中间件](middleware.md)：

```rust
if auth.check().await? {
    // The user is logged in...
}

if let Some(user_id) = auth.id().await? {
    // ...
}
```

当您的`&Request`没有提取器时，例如在Inertia中间件的[`share`](inertia.md#shared-data)方法中，请使用显式类型注释调用`request.user()`：

```rust
async fn share(&self, request: &Request) -> laravel::Result<Props> {
    let user: Option<User> = request.user().await?;

    Ok(props! { user => user })
}
```

如果只需要检查是否有人登录而不加载模型，则调用`request.authenticated()`，它返回`bool`，不需要类型参数：

```rust
if request.authenticated().await? {
    // ...
}
```

Laravel 在请求期间缓存已解析的用户，因此`Auth`、`Authenticated`、`request.user()`和`request.authenticated()`都共享相同的查找。

<a name="protecting-routes"></a>
## 保护路由

`Authenticate`中间件只允许登录用户通过。将其附加到路由文件中的一组路由：

```rust
use laravel::auth::Authenticate;
use laravel::prelude::*;

pub fn routes(route: &mut Router) {
    route.middleware(Authenticate).group(|route| {
        route.get("/dashboard", dashboard::show);
        route.get("/settings", settings::show);
    });
}
```

<a name="redirecting-guests"></a>
### 重定向未登录用户

`Authenticate`发送一位客人到[登录页面](#marking-pages)。如果访客访问带有`GET`的页面，会话会存储该 URL，以便`Redirect::intended`可以在登录后将其重定向回来。需要 JSON 的请求或没有登录页面的应用程序会收到`401`。

<a name="pages-for-guests-only"></a>
### 仅供访客使用的页面

`RedirectIfAuthenticated`中间件将登录用户发送至[主页](#marking-pages)，否则发送至`/`。将其用于只有访客需要的页面，例如登录页面：

```rust
use laravel::auth::RedirectIfAuthenticated;

route.middleware(RedirectIfAuthenticated).group(|route| {
    route.get("/login", auth::show_login);
    route.post("/login", auth::login);
});
```

<a name="logging-out"></a>
## 注销

如需注销用户，请调用`logout`。它清除会话，重新生成会话 ID 和CSRF令牌，并使用户在所有设备上的“记住我”cookie 无效：

```rust
use laravel::auth::Auth;
use laravel::inertia::Inertia;
use laravel::prelude::*;

pub async fn logout(auth: Auth<User>, inertia: Inertia) -> laravel::Result<Redirect> {
    auth.logout().await?;

    inertia.clear_history();

    Ok(Redirect::to("/"))
}
```

注销后，浏览器的后退按钮仍然可以显示用户登录时看到的页面。使用[Inertia](inertia.md#history-encryption)，在Inertia中间件中打开历史记录加密，并在用户注销时调用`clear_history`，如上所述。然后后退按钮无法恢复这些页面：

```rust
impl inertia::Middleware for HandleInertiaRequests {
    // ...

    fn configure(&self, config: inertia::Config) -> inertia::Config {
        config.encrypt_history(true)
    }
}
```

<a name="logging-out-other-devices"></a>
### 注销其他设备

要使用户退出其他活动会话而不注销当前设备，请确认其当前密码并将其传递给`update_password`：

```rust
use laravel::auth::Auth;
use laravel::hash::Password;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct LogoutOtherDevices {
    #[validate(required, current_password)]
    password: Password,
}

pub async fn logout_other_devices(
    auth: Auth<User>,
    Valid(form): Valid<LogoutOtherDevices>,
) -> laravel::Result<Redirect> {
    auth.update_password(&form.password).await?;

    Ok(Redirect::back().with("status", "You're logged out on your other devices."))
}
```

在幕后，Laravel 在每个会话中存储用户密码哈希的签名指纹和“记住我”cookie，并在每个请求时验证它。由于 Bcrypt 每次对密码进行哈希处理时都会生成一个新的随机盐，因此即使对于相同的密码，调用`update_password`也会产生不同的存储哈希值。 Laravel 刷新当前设备上的指纹（保持登录状态），而其他所有设备的会话和“记住我”cookie 在下一个请求时无法通过指纹检查并自动注销。

<a name="changing-a-password"></a>
## 更改密码

如需更改已登录用户的密码，请调用`update_password`。它对密码进行哈希处理，存储哈希值，并使当前设备保持登录状态。还要求提供当前密码，因此发现用户笔记本电脑未锁定的人无法接管该帐户：

```rust
use laravel::auth::Auth;
use laravel::hash::Password;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct UpdatePassword {
    #[validate(required, current_password)]
    current_password: Password,
    #[validate(required, password, confirmed)]
    password: Password,
}

pub async fn update(
    auth: Auth<User>,
    Valid(form): Valid<UpdatePassword>,
) -> laravel::Result<Redirect> {
    auth.update_password(&form.password).await?;

    Ok(Redirect::back().with("status", "Password updated."))
}
```

更改密码会使用户退出所有其他会话和“记住我”cookie，包括攻击者正在使用的任何cookie。每当存储的哈希发生更改时，即使您以其他方式存储它（例如通过控制台命令），也会发生这种情况。

<a name="request-guards"></a>
## 无状态认证

API 客户端（例如移动应用程序或其他服务器）通常使用不记名令牌、API 密钥标头或签名凭据（而不是会话 cookie）对每个请求进行身份验证。要验证无状态请求，请在[服务](container.md)上实现`RequestGuard`。它的`user`方法检查传入的`Request`并返回匹配的用户，如果请求无法通过身份验证则返回`None`。

存储每个 API 令牌的哈希值而不是纯文本令牌，这样数据库泄漏就不会暴露实时凭证。假设您的`users`表有一个`api_token`列，其中包含用[`sha2`](https://docs.rs/sha2)和[`hex`](https://docs.rs/hex)包计算的 SHA-256 哈希值，并使用`cargo add sha2 hex`安装。该守卫在`src/http/guards.rs`中从`Authorization: Bearer`标头读取不记名令牌：

```rust
use laravel::auth::RequestGuard;
use laravel::container::singleton;
use laravel::prelude::*;
use sha2::{Digest, Sha256};

use crate::models::User;

#[singleton]
pub struct ApiTokens;

impl RequestGuard for ApiTokens {
    type User = User;

    async fn user(&self, request: &Request) -> laravel::Result<Option<User>> {
        let Some(token) = request.bearer_token() else {
            return Ok(None);
        };

        let hash = hex::encode(Sha256::digest(token));

        User::first_where(User::api_token.eq(hash)).await
    }
}
```

要使用守卫保护路由，请使用`Authenticate::via`，它会为每个请求运行守卫：

```rust
use laravel::auth::Authenticate;

route.middleware(Authenticate::via::<ApiTokens>()).group(|route| {
    route.get("/me", users::me);
});
```

如果守卫返回`None`，Laravel 将返回与 JSON 请求的`Authenticate`：`401`相同的未经身份验证的响应，或者针对浏览器请求重定向到登录页面。否则，`Authenticated<User>`、`Auth<User>`、`request.user()`解析为经过身份验证的用户：

```rust
use laravel::prelude::*;

pub async fn me(Authenticated(user): Authenticated<User>) -> Json<User> {
    Json(user)
}
```

请求防护不需要会话，因此它在`api`组中的路由上工作。由于那里没有会话，`login`、`attempt`、`logout`和`update_password`在这些路由上返回服务器错误。

<a name="testing"></a>
## 测试

要以登录用户身份发送测试请求，请使用`acting_as`：

```rust
use app::models::User;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_dashboard_greets_the_user(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;

    app.get("/dashboard")
        .acting_as(&user)
        .await
        .assert_ok()
        .assert_see(&format!("Hello, {}", user.name));

    Ok(())
}
```

`acting_as`也适用于[请求认证守卫](#request-guards)保护的路由，无需运行守卫。

要测试日志记录本身，请创建一个带有工厂的用户并将其凭据发布到您的登录路径：

```rust
use app::models::User;
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_can_log_in(app: Application) -> laravel::Result<()> {
    let user = create!(User::factory() { password: "password" }).await?;

    let response = app
        .post("/login")
        .form([("email", user.email.as_str()), ("password", "password")])
        .await;

    response
        .assert_redirect_to("/dashboard")
        .assert_authenticated_as(&user);

    app.get("/dashboard")
        .with_cookies_from(&response)
        .await
        .assert_ok();

    Ok(())
}
```

`assert_authenticated`验证用户是否登录到会话，`assert_authenticated_as(&user)`验证哪个用户登录，`assert_guest`确认没有用户经过身份验证（例如提交无效密码后）。传递`with_cookies_from(&response)`将响应的会话cookie带入下一个请求。
