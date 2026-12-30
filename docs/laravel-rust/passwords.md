# 密码重置

- [简介](#introduction)
- [准备应用](#preparing-your-application)
- [路由](#routing)
- [发送重置链接](#sending-reset-links)
- [重置密码](#resetting-the-password)
    - [重置后让用户登录](#logging-in-after-a-reset)
    - [显示表单之前检查链接](#checking-a-link)
- [自定义重置电子邮件](#customizing-the-reset-email)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 可以处理生成和验证密码重置令牌、发送重置电子邮件以及通过`Passwords<User>`提取器更新用户密码，同时让您的应用程序负责路由和表单。

开始之前，请配置[认证](authentication.md)以便用户可以登录。

<a name="preparing-your-application"></a>
## 准备应用

Laravel 使用[邮件](mail.md)系统发送密码重置电子邮件，将您的用户传递给`mail::to(&user)`。要使`User`可用作接收者，请在`src/models/user.rs`中实现`From<&User> for Address`（参见[收件人](mail.md#recipients)）：

```rust
use laravel::mail::Address;

impl From<&User> for Address {
    fn from(user: &User) -> Self {
        Address::new(&user.email).with_name(&user.name)
    }
}
```

重置电子邮件为[排队](mail.md#queueing-mail)，因此响应不会等待您的邮件提供商，这意味着[队列工作进程](queues.md#running-the-worker)必须运行才能发送它们。

Laravel 将重置令牌保留在您的默认[缓存](cache.md)存储中。当您运行多台服务器时，请使用每台服务器共享的存储后端，例如`database`或`redis`，而不是`memory`。

重置链接从请求的主机开始。在生产中，Laravel 仅响应您的`APP_URL`及其子域中的主机的请求，因此伪造的`Host`标头无法指向其他站点的链接。如果您还提供其他域名，请将它们添加到您的[可信主机](middleware.md#trusting-hosts)中。

<a name="routing"></a>
## 路由

重置需要四个路由：两个用于显示忘记密码表单并发送链接，两个用于显示重置表单并保存新密码。将它们添加到您的`web`路由中，位于`RedirectIfAuthenticated`后面，这会将已登录的用户发送到其主页：

```rust
use laravel::auth::RedirectIfAuthenticated;

route.middleware(RedirectIfAuthenticated).group(|route| {
    route.get("/forgot-password", passwords::show_forgot_password);
    route.post("/forgot-password", passwords::send_reset_link);
    route.get("/reset-password/{token}", passwords::show_reset_password);
    route.post("/reset-password", passwords::reset_password);
});
```

<a name="sending-reset-links"></a>
## 发送重置链接

您的忘记密码页面应该显示一个带有`email`字段的表单。当用户提交时，验证电子邮件并将其传递给`send_reset_link`，该电子邮件将指向您的重置页面的链接发送给用户：

```rust
use laravel::auth::Passwords;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct ForgotPassword {
    #[validate(required, email)]
    email: String,
}

pub async fn show_forgot_password() -> Page {
    inertia::render("auth/ForgotPassword", props! {})
}

pub async fn send_reset_link(
    passwords: Passwords<User>,
    Valid(form): Valid<ForgotPassword>,
) -> laravel::Result<Redirect> {
    passwords.send_reset_link(&form.email).await?;

    Ok(
        Redirect::back()
            .with("status", "If that email has an account, we've sent it a reset link."),
    )
}
```

当没有用户与电子邮件匹配时，`send_reset_link`不发送任何内容并返回相同的结果，因此响应永远不会显示帐户是否存在。在这两种情况下保持状态消息相同。如果用户在60秒内请求另一个链接，`send_reset_link`跳过发送；否则，新链接将取代前一个链接。

<a name="resetting-the-password"></a>
## 重置密码

电子邮件中的链接将使用`#[laravel::auth::page(reset_password)]`打开您[标记的](authentication.md#marking-pages)的处理函数。重置令牌到达`{token}`路由参数，电子邮件地址到达查询字符串，如`https://acme.test/reset-password/4Fq…?email=taylor%40laravel.com`。

您的重置页面应显示一个表单，其中包含电子邮件、新密码及其确认信息，以及隐藏字段中的令牌。当用户提交时，将表单的值传递给`reset`：

```rust
use laravel::auth::Passwords;
use laravel::hash::Password;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct ResetPassword {
    #[validate(required)]
    token: String,
    #[validate(required, email)]
    email: String,
    #[validate(required, password, confirmed)]
    password: Password,
}

#[laravel::query]
pub struct ResetLink {
    #[default]
    email: String,
}

#[laravel::auth::page(reset_password)]
pub async fn show_reset_password(
    Params(token): Params<String>,
    Query(ResetLink { email }): Query<ResetLink>,
) -> Page {
    inertia::render(
        "auth/ResetPassword",
        props! { "token" => token, "email" => email },
    )
}

pub async fn reset_password(
    passwords: Passwords<User>,
    Valid(form): Valid<ResetPassword>,
) -> laravel::Result<Redirect> {
    passwords.reset(&form.email, &form.token, &form.password).await?;

    Ok(redirect!(auth::show_login).with("status", "Your password has been reset."))
}
```

将电子邮件字段设置为只读，并带有`autocomplete="username"`，以便密码管理器保存该帐户的新密码。

`reset`验证重置令牌，存储新密码，并返回用户。每个重置令牌都是一次性的，有效期为 60 分钟。如果重置令牌无效或过期，`reset`会在`email`字段返回验证错误，并显示消息`"This password reset token is invalid."`，因此显示该字段的错误。与[更改密码](authentication.md#changing-a-password)一样，重置会导致用户在每台设备上注销。

<a name="logging-in-after-a-reset"></a>
### 重置后让用户登录

`reset`不让用户登录。要让他们登录而不是将他们发送到登录页面，请将`reset`返回的用户传递给`login`：

```rust
use laravel::auth::{Auth, Passwords};
use laravel::prelude::*;

pub async fn reset_password(
    passwords: Passwords<User>,
    auth: Auth<User>,
    Valid(form): Valid<ResetPassword>,
) -> laravel::Result<Redirect> {
    let user = passwords.reset(&form.email, &form.token, &form.password).await?;

    auth.login(&user).await?;

    Ok(redirect!(dashboard::show))
}
```

<a name="checking-a-link"></a>
### 显示表单之前检查链接

用户可以打开过期或已使用的链接。如需在输入新密码前通知他们，请在重置页面调用`validate`。它返回匹配的用户，或`None`，而不消耗重置令牌：

```rust
use laravel::auth::Passwords;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

#[laravel::auth::page(reset_password)]
pub async fn show_reset_password(
    passwords: Passwords<User>,
    Params(token): Params<String>,
    Query(ResetLink { email }): Query<ResetLink>,
) -> laravel::Result<Page> {
    if passwords.validate(&email, &token).await?.is_none() {
        return Ok(inertia::render("auth/ResetLinkExpired", props! {}));
    }

    Ok(inertia::render(
        "auth/ResetPassword",
        props! { "token" => token, "email" => email },
    ))
}
```

<a name="customizing-the-reset-email"></a>
## 自定义重置电子邮件

默认情况下，Laravel 使用内置的`laravel::auth::ResetPasswordEmail`邮件发送密码重置链接，该邮件使用主题“重置您的密码”并使用 Laravel 的[邮件组件](mail.md#mail-components)进行渲染。

要自定义电子邮件的措辞或布局而不编写自定义邮件，请在应用程序中将`resources/views/auth/reset-password.html`复制到`resources/views/vendor/laravel/auth/reset-password.html`并对其进行编辑以适合您的品牌。模板收到`url`表示重置链接，收到`minutes`表示过期窗口。

要发送自定义[可邮寄的](mail.md#writing-mailables)，例如以姓名问候用户的`ResetYourPassword`电子邮件，请调用`send_reset_link_with`。它会生成一个重置令牌，并将用户和重置令牌传递给您的闭包，以便您可以构建链接并对电子邮件进行排队。由于每个重置令牌都绑定到传入的电子邮件地址，因此请在链接中包含相同的电子邮件地址：

```rust
use laravel::auth::Passwords;
use laravel::mail;
use laravel::prelude::*;

pub async fn send_reset_link(
    passwords: Passwords<User>,
    Valid(form): Valid<ForgotPassword>,
) -> laravel::Result<Redirect> {
    passwords
        .send_reset_link_with(&form.email, async |user, token| {
            let url = route!(show_reset_password, token = &token, email = &form.email)?;

            mail::to(&user).queue(ResetYourPassword { name: user.name.clone(), url }).await
        })
        .await?;

    Ok(
        Redirect::back()
            .with("status", "If that email has an account, we've sent it a reset link."),
    )
}
```

由于重置令牌允许更改用户密码，因此请将其保留在未加密的存储中。通过`mail::to(..).queue(..)`对电子邮件进行排队，这会加密排队的邮件，而不是将重置令牌放在普通的[队列任务](queues.md)中。

<a name="testing"></a>
## 测试

要测试密码重置[假邮件](mail.md#testing)，请从排队的`ResetPasswordEmail`中读取`token`，然后提交重置表单：

```rust
use app::models::User;
use laravel::auth::ResetPasswordEmail;
use laravel::mail;
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_can_reset_their_password(app: Application) -> laravel::Result<()> {
    let mail = mail::fake();
    let user = User::factory().create().await?;

    app.post("/forgot-password")
        .form([("email", user.email.as_str())])
        .await
        .assert_redirect();

    let emails = mail.queued::<ResetPasswordEmail>();
    let token = &emails[0].mailable().token;

    app.post("/reset-password")
        .form([
            ("token", token.as_str()),
            ("email", user.email.as_str()),
            ("password", "new-password"),
            ("password_confirmation", "new-password"),
        ])
        .await
        .assert_redirect_to(route!(auth::show_login)?);

    Ok(())
}
```
