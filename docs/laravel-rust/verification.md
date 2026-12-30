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

许多网络应用程序要求用户在访问敏感功能或接收交易邮件之前确认其电子邮件地址。 Laravel 可以将签名的验证链接发送到用户的收件箱，在打开时对其进行验证，并使用中间件保护路由，同时让您的应用程序负责呈现验证通知页面。

开始之前，请配置[认证](authentication.md)以便用户可以登录。

<a name="setting-up-verification"></a>
## 设置验证

要启用电子邮件验证，请在您的`User`模型上派生`MustVerifyEmail`。导出从`email`读取用户地址，从`email_verified_at`读取验证时间戳。新应用程序包括`User`及其迁移中的两列：

```rust
use laravel::auth::{Authenticatable, MustVerifyEmail};
use laravel::model::model;
use laravel::time::Timestamp;

#[model]
#[derive(Authenticatable, MustVerifyEmail)]
pub struct User {
    pub id: i64,
    pub email: String,
    pub email_verified_at: Option<Timestamp>,
    // ...
}
```

Laravel 使用[邮件](mail.md)系统发送验证链接，将您的用户传递给`mail::to(&user)`。要使`User`可用作接收者，请在`src/models/user.rs`中实现`From<&User> for Address`（参见[收件人](mail.md#recipients)）：

```rust
use laravel::mail::Address;

impl From<&User> for Address {
    fn from(user: &User) -> Self {
        Address::new(&user.email).with_name(&user.name)
    }
}
```

邮件验证需要`Authenticate`后面的三个路由：提示用户检查收件箱的通知页面、重新发送验证邮件的路由、以及处理点击验证链接的路由。使用单独的[水桶](rate-limiting.md#throttling-routes)限制重新发送和验证路由，以防止收件箱泛滥和暴力尝试，同时允许请求新链接的用户立即打开它：

```rust
use laravel::auth::Authenticate;
use laravel::http::middleware::Throttle;

route.middleware(Authenticate).group(|route| {
    route.get("/verify-email", verification::notice);

    route
        .post("/verify-email", verification::resend)
        .middleware(Throttle::per_minute(6).bucket("verification-resend"));

    route
        .get("/verify-email/{id}/{hash}", verification::verify)
        .middleware(Throttle::per_minute(6).bucket("verification-verify"));
});
```

每个验证链接在`{id}`和`{hash}`参数中携带用户的 ID 和电子邮件地址的哈希值，因此验证路由需要两者。为了让 Laravel 定位通知页面和验证路径，[标记](authentication.md#marking-pages)这两个处理函数与`#[laravel::auth::page(..)]`：

```rust
#[laravel::auth::page(verification_notice)]
pub async fn notice(user: Authenticated<User>) -> laravel::Result<Response> {
    // ...
}

#[laravel::auth::page(verify_email)]
pub async fn verify(verification: EmailVerification<User>) -> laravel::Result<Redirect> {
    // ...
}
```

<a name="sending-verification-links"></a>
## 发送验证链接

用户注册后立即发送第一个链接。将`EmailVerification<User>`作为处理函数参数，并将新用户传递给`send_link`。此注册处理函数创建用户、登录并发送链接：

```rust
use laravel::auth::{Auth, EmailVerification};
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
    verification: EmailVerification<User>,
    Valid(form): Valid<SignUp>,
) -> laravel::Result<Redirect> {
    let user = create!(User {
        name: &form.name,
        email: &form.email,
        password: &form.password,
    })
    .await?;

    auth.login(&user).await?;

    verification.send_link(&user).await?;

    Ok(redirect!(dashboard::show))
}
```

`send_link` [队列](mail.md#queueing-mail) `VerificationEmail` 包含签名链接，有效期为 60 分钟。如果用户的电子邮件已通过验证，则不会执行任何操作。

电子邮件丢失且链接过期，因此通知页面有一个表单要求提供新链接，该链接会发布到`resend`处理函数。两个处理函数都会将已验证电子邮件（例如在另一个选项卡中）的用户发送到他们想要的页面：

```rust
use laravel::auth::{EmailVerification, MustVerifyEmail};
use laravel::inertia::{self, props};
use laravel::prelude::*;

#[laravel::auth::page(verification_notice)]
pub async fn notice(user: Authenticated<User>) -> Response {
    if user.has_verified_email() {
        return Redirect::intended(dashboard::show, ()).into_response();
    }

    inertia::render("auth/VerifyEmail", props! { "email" => &user.email }).into_response()
}

pub async fn resend(
    user: Authenticated<User>,
    verification: EmailVerification<User>,
) -> laravel::Result<Redirect> {
    if user.has_verified_email() {
        return Ok(Redirect::intended(dashboard::show, ()));
    }

    verification.send_link(&user).await?;

    Ok(Redirect::back().with("status", "We've sent you a new verification link."))
}
```

该通知返回`Response`，这样一个分支可以重定向，另一个分支可以渲染页面。

<a name="verifying-the-email"></a>
## 验证电子邮件

当用户打开链接时，它会运行标记为`#[laravel::auth::page(verify_email)]`的处理函数。调用`verify`：

```rust
use laravel::auth::EmailVerification;
use laravel::prelude::*;

#[laravel::auth::page(verify_email)]
pub async fn verify(verification: EmailVerification<User>) -> laravel::Result<Redirect> {
    verification.verify().await?;

    Ok(Redirect::intended(dashboard::show, ()).with("status", "Your email is verified."))
}
```

`verify`检查链接是否已更改或过期，并且已发送至登录用户当前地址。然后将用户的`email_verified_at`设置为现在，并返回该用户。用户打开同一链接两次会得到相同的结果。

`verify`拒绝三种情况下的无效请求：

- 访客被重定向到登录页面；登录后，`Redirect::intended`返回验证链接。
- 过期或被篡改的链接将返回`403`和[`InvalidSignature`](urls.md#responding-to-invalid-signed-routes)。
- 属于其他用户或过时电子邮件地址的链接将返回`403`和`InvalidVerificationLink`。

您可以在处理函数中捕获`InvalidSignature`和`InvalidVerificationLink`，并将用户重定向回带有状态消息的验证通知页面，而不是显示过期或无效链接的`403`错误页面：

```rust
use laravel::auth::{EmailVerification, InvalidVerificationLink};
use laravel::prelude::*;
use laravel::url::InvalidSignature;

#[laravel::auth::page(verify_email)]
pub async fn verify(verification: EmailVerification<User>) -> laravel::Result<Redirect> {
    if let Err(error) = verification.verify().await {
        if error.is::<InvalidSignature>() || error.is::<InvalidVerificationLink>() {
            return Ok(redirect!(notice).with(
                "status",
                "That verification link has expired or is invalid. Please request a new one.",
            ));
        }

        return Err(error);
    }

    Ok(Redirect::intended(dashboard::show, ()).with("status", "Your email is verified."))
}
```

您还可以通过注册自定义[错误渲染器](errors.md#rendering-errors)来全局处理任一错误。

<a name="requiring-a-verified-email"></a>
## 需要经过验证的电子邮件

某些页面（例如计费）应等到用户验证其电子邮件后才进行。 `RequireVerifiedEmail`中间件只允许这些用户通过。放在`Authenticate`之后：

```rust
use laravel::auth::{Authenticate, RequireVerifiedEmail};

route.middleware(Authenticate).middleware(RequireVerifiedEmail).group(|route| {
    route.get("/billing", billing::show);
});
```

`RequireVerifiedEmail`将未经验证的用户重定向到您的通知页面。一旦他们打开链接，`verify`处理函数中的`Redirect::intended`会将他们发送回他们最初请求的页面。期望 JSON 的请求会收到`403`。

如果`User`没有派生出`MustVerifyEmail`，则`RequireVerifiedEmail`允许所有已登录的用户通过。如需直接在自己的代码中查看验证状态，请调用`user.has_verified_email()`：

```rust
use laravel::auth::MustVerifyEmail;

if !user.has_verified_email() {
    // ...
}
```

<a name="changing-the-email"></a>
## 更改用户的电子邮件

每当用户更新其电子邮件地址时，请在同一更新中清除`email_verified_at`并向更新后的地址发送新的验证链接：

```rust
use laravel::auth::EmailVerification;
use laravel::model::update;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct UpdateEmail {
    #[transform(lowercase)]
    #[validate(required, email)]
    email: String,
}

pub async fn update_email(
    Authenticated(mut user): Authenticated<User>,
    verification: EmailVerification<User>,
    Valid(form): Valid<UpdateEmail>,
) -> laravel::Result<Redirect> {
    update!(user { email: &form.email, email_verified_at: None }).await?;

    verification.send_link(&user).await?;

    Ok(Redirect::back())
}
```

发送到先前地址的任何验证链接都会立即无效，因为每个链接都会根据用户当前的电子邮件地址进行哈希处理。

<a name="customizing-the-verification-email"></a>
## 自定义验证电子邮件

默认情况下，Laravel 使用内置的`laravel::auth::VerificationEmail`邮件发送验证链接，该邮件使用主题“验证您的电子邮件地址”并使用 Laravel 的[邮件组件](mail.md#mail-components)进行渲染。

要自定义电子邮件的措辞或布局而不编写自定义邮件，请在应用程序中将`resources/views/auth/verify-email.html`复制到`resources/views/vendor/laravel/auth/verify-email.html`并对其进行编辑以适合您的品牌。模板收到`url`表示已签名的验证链接，收到`minutes`表示到期窗口。

要发送您自己的[可邮寄的](mail.md#writing-mailables)，请与`url`建立链接，然后将您的邮件排队到您要调用`send_link`的任何地方。这个`VerifyYourEmail`邮件通过名字向用户打招呼，并呈现`resources/views/mail/verify-your-email.html`：

```rust
use laravel::auth::{EmailVerification, MustVerifyEmail};
use laravel::mail::{self, Mailable};
use laravel::prelude::*;

#[derive(Mailable)]
#[mail(subject = "Verify your email address")]
pub struct VerifyYourEmail {
    pub name: String,
    pub url: String,
}

pub async fn resend(
    user: Authenticated<User>,
    verification: EmailVerification<User>,
) -> laravel::Result<Redirect> {
    if user.has_verified_email() {
        return Ok(Redirect::intended(dashboard::show, ()));
    }

    let url = verification.url(&user)?;

    mail::to(&user).queue(VerifyYourEmail { name: user.name.clone(), url }).await?;

    Ok(Redirect::back().with("status", "We've sent you a new verification link."))
}
```

与`send_link`不同，您自己的电子邮件甚至会发送给已经验证了电子邮件的用户，因此请先检查，就像此处理函数一样。

<a name="testing"></a>
## 测试

要测试电子邮件验证，[假邮件](mail.md#testing)，从排队的`VerificationEmail`中读取签名的`url`，并以用户身份访问它：

```rust
use app::models::User;
use laravel::auth::VerificationEmail;
use laravel::mail;
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_can_verify_their_email(app: Application) -> laravel::Result<()> {
    let mail = mail::fake();
    let user = User::factory().unverified().create().await?;

    app.post("/verify-email").acting_as(&user).await.assert_redirect();

    let emails = mail.queued::<VerificationEmail>();
    let link = &emails[0].mailable().url;

    app.get(link)
        .acting_as(&user)
        .await
        .assert_redirect_to(route!(dashboard::show)?);

    Ok(())
}
```

默认`User`[工厂](factories.md)创建开箱即用的已验证用户，因此对于已验证用户使用`User::factory().create().await?`，在测试未验证帐户时使用`.unverified()`。
