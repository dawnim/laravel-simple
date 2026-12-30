# 测试

- [简介](#introduction)
- [编写测试](#unit-and-application-tests)
    - [运行测试](#running-tests)
- [配置您的测试](#configuring-your-tests)
- [发送请求](#making-requests)
    - [自定义请求标头](#customizing-request-headers)
    - [发送输入](#sending-input)
    - [上传文件](#uploading-files)
    - [Cookie 和会话](#cookies-and-sessions)
    - [充当用户](#acting-as-a-user)
    - [跟随重定向](#following-redirects)
    - [重定向回来](#redirecting-back)
- [可用的断言](#available-assertions)
    - [状态断言](#status-assertions)
    - [重定向断言](#redirect-assertions)
    - [标头和下载断言](#header-and-download-assertions)
    - [内容断言](#content-assertions)
    - [验证断言](#validation-assertions)
    - [直接检查响应](#inspecting-responses-directly)
- [测试 JSON API](#testing-json-apis)
    - [链式 JSON 断言](#fluent-json-assertions)
- [测试Inertia页面](#testing-inertia-pages)
- [测试视图](#testing-views)
- [测试页面元数据](#testing-head-metadata)
- [测试错误](#testing-errors)
- [测试数据库](#testing-the-database)
    - [刷新数据库](#refreshing-the-database)
    - [为数据库数据填充](#seeding-the-database)
    - [数据库断言](#database-assertions)
- [测试替身](#fakes)
- [交换服务](#swapping-services)
- [时间旅行](#time-travel)
- [无请求的测试](#testing-without-requests)
- [测试控制台命令](#testing-console-commands)

<a name="introduction"></a>
## 简介

Laravel 在构建时就考虑到了测试。您可以直接通过应用程序的完整中间件、路由和处理函数堆栈发送 HTTP 请求，而无需绑定网络端口，然后用几行代码对结果响应进行断言：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_application_returns_a_successful_response(app: Application) {
    app.get("/").await.assert_ok();
}
```

在此测试中，`app.get("/")`通过完整的中间件、路由和错误处理管道调度`GET`请求，`assert_ok()`验证`200`状态代码。当真实的浏览器请求到达它们时，编写这样的功能测试可以一起测试您的路由、中间件和处理函数。

`laravel::testing::prelude`导入[预导入模块](prelude.md)中的所有内容以及`Application`和`json!`宏上的测试客户端trait，用于构建 JSON 有效负载和断言。

<a name="unit-and-application-tests"></a>
## 编写测试

将集成测试放在`tests/`目录下，并用`#[laravel::test]`注释每个测试函数。测试的参数声明了它需要什么，因此没有参数的测试作为轻量级单元测试运行，而无需启动应用程序：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
fn titles_become_slugs() {
    assert_eq!("Laravel Is Here!".slug(), "laravel-is-here");
}
```

对于一般的值断言，使用Rust的内置`assert!`、`assert_eq!`和`assert_ne!`宏：

```rust
assert!(user.is_admin);
assert!(!user.is_suspended);
assert_eq!(invoice.total, 12_000);
assert_ne!(user.email, "other@example.com");
```

`Application`论证为测试提供了自己的新应用，如[配置您的测试](#configuring-your-tests)所描述的。整个测试运行在应用程序内部，因此您可以直接调用`crypt::encrypt_string`或`laravel::config()`等函数。当您只需要这些函数时，将参数命名为`_app`：

```rust
use laravel::crypt;
use laravel::testing::prelude::*;

#[laravel::test]
fn secrets_can_be_decrypted(_app: Application) -> laravel::Result<()> {
    let payload = crypt::encrypt_string("secret")?;

    assert_eq!(crypt::decrypt_string(&payload)?, "secret");

    Ok(())
}
```

测试可能是`async`并返回`Result`，因此您可以使用`?`。每个测试都使用独立的服务、时钟和记忆值运行，因此并发测试永远不会干扰。

<a name="running-tests"></a>
### 运行测试

使用Cargo运行您的测试。要仅运行其中一些，请传递它们的部分名称：

```shell
cargo test

cargo test invitations
```

Cargo并行运行测试，`cargo nextest run`也可以。每个测试都使用一个独立的应用程序运行，当您启用[`refresh_database`](#refreshing-the-database)时，还会使用一个独立的数据库，因此测试永远不会相互等待。

<a name="configuring-your-tests"></a>
## 配置您的测试

应用测试调用`app::testing::create`，在`src/testing.rs`中定义。它使用`for_testing`构建您的应用程序，加载您的`.env`文件（优先考虑 shell 中设置的变量），将`APP_ENV`设置为`testing`，并应用`src/testing.rs`中列出的测试覆盖：

```rust
use laravel::Application;
use laravel::foundation::ApplicationBuilder;

pub fn create() -> Application {
    configure().create()
}

pub fn configure() -> ApplicationBuilder {
    crate::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_envs([
            ("APP_ENV", "testing"),
            ("APP_DEBUG", "true"),
            ("BCRYPT_ROUNDS", "4"),
            ("BROADCAST_CONNECTION", "discard"),
            ("CACHE_STORE", "memory"),
            ("FEATURE_STORE", "memory"),
            ("INERTIA_SSR", "false"),
            ("MAIL_MAILER", "log"),
            ("OTEL_SDK_DISABLED", "true"),
            ("QUEUE_CONNECTION", "sync"),
            ("SESSION_DRIVER", "memory"),
            ("SMS_SENDER", "log"),
            ("WORKFLOW_STORE", "memory"),
        ])
        .refresh_database()
}
```

`.env`中未在`src/testing.rs`中覆盖的任何变量，例如`DATABASE_URL`或您应用程序自己的API密钥，将照常生效。如果`.env`中的变量丢失或为空，例如 CI 中的`APP_KEY`没有`.env`文件，`for_testing`将填充新的`APP_KEY`以及上面相同的快速内存回退，以便测试仍然运行。

要更改每个测试的变量，请在`src/testing.rs`内的`with_envs`中添加或编辑条目。要让`.env`值生效而不是上面的覆盖，例如针对`.env`中配置的Redis缓存进行测试，请从`with_envs`中删除该行。

在`testing`环境中，每个任务都会进入默认的队列连接，即使是命名自己的连接的任务，因此在测试期间会运行队列任务。

您也可以在项目根目录中创建一个`.env.testing`文件。当`.env.testing`存在时，`for_testing`读取它而不是`.env`，并且`src/testing.rs`中的覆盖仍然适用于它。

要仅为某些测试覆盖变量，请编写一个从`app::testing::configure()`开始，链接`with_env`或`with_envs`并返回`Application`的函数，然后在测试的属性中命名它：

```rust
use laravel::testing::prelude::*;

fn app_in_euros() -> Application {
    app::testing::configure().with_env("BILLING_CURRENCY", "eur").create()
}

#[laravel::test(app = app_in_euros)]
async fn prices_are_shown_in_euros(app: Application) {
    app.get("/pricing").await.assert_see("€");
}
```

当不带参数时，命名工厂的测试仍然在其应用程序内部运行，因此当它只调用`laravel::config()`等函数时，它可能会忽略参数。

<a name="making-requests"></a>
## 发送请求

通过在`app`上调用`get`、`post`、`put`、`patch`或`delete`来测试发送HTTP请求并等待请求，这将返回`TestResponse`用于链接[断言](#available-assertions)：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn posts_are_listed(app: Application) {
    app.get("/posts").await.assert_ok().assert_see("Posts");
}
```

请求从`127.0.0.1`到`APP_URL`中配置的主机，测试客户端自动将它们标记为同源请求，因此[CSRF保护](csrf.md)允许它们通过。

<a name="customizing-request-headers"></a>
### 自定义请求标头

使用`header`将自定义标头附加到测试请求：

```rust
app.get("/users")
    .header("accept", "application/json")
    .header("accept-language", "fr")
    .await
    .assert_ok();
```

要使用不记名令牌验证 API 请求，请调用`token`，这会设置`Authorization`标头：

```rust
app.get("/api/me").token("my-api-token").await.assert_ok();
```

要模拟来自特定IP地址的请求，例如测试[可信代理](middleware.md#trusting-proxies)或[速率限制](rate-limiting.md#testing)时，调用`with_ip`：

```rust
app.post("/login").with_ip([203, 0, 113, 7]).await.assert_redirect();
```

<a name="sending-input"></a>
### 发送输入

使用`form`将表单字段提交到网络，并像浏览器一样使用[Inertia](inertia.md)路由（因此验证失败会重定向回错误），或者使用`json`将 JSON 有效负载发送到带有`Accept: application/json`标头的 API 端点：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_can_sign_up(app: Application) {
    app.post("/sign-up")
        .form([
            ("name", "Taylor"),
            ("email", "taylor@laravel.com"),
            ("password", "secret123"),
            ("password_confirmation", "secret123"),
        ])
        .await
        .assert_redirect_to("/dashboard");

    app.post("/api/users")
        .json(json!({ "name": "Abigail", "email": "abigail@laravel.com" }))
        .await
        .assert_created();
}
```

要逐字发送原始请求正文（例如签名的 Webhook 负载），请使用`body`和`header`作为内容类型：

```rust
app.post("/webhooks/stripe")
    .header("content-type", "application/json")
    .body(r#"{"type": "invoice.paid"}"#)
    .await
    .assert_ok();
```

<a name="uploading-files"></a>
### 上传文件

要测试文件上传，请将[`Attachment`](http-client.md#attaching-files)传递给`attach`，这会将请求编码为与任何`form`字段一起的多部分表单。 `Attachment::from_path`读取相对于应用程序基本路径的固定文件：

```rust
use laravel::http::client::Attachment;

app.post("/avatar")
    .attach("avatar", Attachment::from_path("tests/fixtures/taylor.png"))
    .form([("name", "Taylor")])
    .await
    .assert_ok();
```

对于测试期间内联创建的文件，请使用`Attachment::from_data(bytes, "taylor.png")`。

要测试文件大小限制或图像上传而不将固定文件检查到存储库中，请使用`Attachment::fake(name, kilobytes)`或`Attachment::fake_image(name, width, height)`（生成有效的PNG）：

```rust
app.post("/avatar")
    .attach("avatar", Attachment::fake_image("taylor.png", 640, 480))
    .await
    .assert_ok();

app.post("/documents")
    .attach("document", Attachment::fake("report.pdf", 6_000))
    .await
    .assert_invalid(&["document"]);
```

由于`Attachment::fake`用零字节填充文件，因此检查文件内容（例如`image`或`mimes`）的验证规则将拒绝它。

<a name="cookies-and-sessions"></a>
### Cookie 和会话

每个测试请求都以一个空的 cookie 罐开始。要将 cookie（包括会话 cookie）从一个响应携带到后续请求中，请将第一个响应传递给`with_cookies_from`：

```rust
let first = app.post("/settings/theme").form([("theme", "dark")]).await;

app.get("/settings")
    .with_cookies_from(&first)
    .await
    .assert_see("Dark theme");
```

在请求运行之前使用`with_session`来数据填充会话数据，并使用`assert_session_has`或`assert_session_missing`来验证处理函数存储或刷新的内容：

```rust
app.post("/checkout")
    .with_session(json!({ "coupon": "WELCOME10" }))
    .await
    .assert_redirect_to("/orders")
    .assert_session_has("status", "Order placed!")
    .assert_session_missing("coupon");
```

会话键支持点符号，例如`settings.theme`。使用`assert_session_present`仅检查密钥是否存在，或使用`assert_session_where`检查带有闭包的反序列化会话值：

```rust
app.post("/cart")
    .form([("product", "7")])
    .await
    .assert_session_present("cart")
    .assert_session_where("cart", |cart: Vec<u64>| cart.contains(&7));
```

会话助手仅适用于运行会话中间件的路由（例如`web`组中的路由）。

要通过请求发送 cookie，请将其纯文本值传递给`cookie(name, value)`。 Laravel 会自动处理 cookie 加密，因此无论[`EncryptCookies`](cookies.md)是否在该路由上运行，您的处理函数都会收到该值。在响应中，用`assert_cookie`断言解密的cookie值，用`assert_cookie_expired`断言删除cookie，或者用`assert_cookie_present`和`assert_cookie_missing`断言存在：

```rust
app.get("/").cookie("theme", "dark").await.assert_see("dark");

app.post("/theme")
    .form([("theme", "dark")])
    .await
    .assert_cookie("theme", "dark");

app.post("/tour/dismiss").await.assert_cookie_expired("tour");
```

<a name="acting-as-a-user"></a>
### 充当用户

要以登录用户身份发送请求，请使用`acting_as`：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_see_their_dashboard(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    app.get("/dashboard").acting_as(&user).await.assert_ok();

    Ok(())
}
```

要在登录、注册或注销请求后验证身份验证状态，请使用`assert_authenticated`、`assert_authenticated_as(&user)`或`assert_guest`：

```rust
app.post("/login")
    .form([("email", "taylor@laravel.com"), ("password", "password")])
    .await
    .assert_redirect_to("/dashboard")
    .assert_authenticated_as(&user);

app.post("/login")
    .form([("email", "taylor@laravel.com"), ("password", "wrong")])
    .await
    .assert_guest();
```

<a name="following-redirects"></a>
### 跟随重定向

要测试表单重定向到的页面，请调用`follow_redirects`：

```rust
app.post("/posts")
    .form([("title", "Hello")])
    .follow_redirects()
    .await
    .assert_ok()
    .assert_see("Post created!");
```

测试客户端跟随每个重定向`GET`并携带cookie，因此会话及其闪现数据到达最终页面。它会在重定向到另一个网站（例如支付提供商）时停止，并返回该重定向供您检查`assert_redirect_to`。

<a name="redirecting-back"></a>
### 重定向回来

验证失败的表单将重定向回带有验证错误和闪烁输入的上一页。使用`from`告诉测试客户端请求源自哪个页面，然后使用`assert_redirect_back_with_errors`验证重定向：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn sign_ups_need_a_valid_email(app: Application) {
    app.post("/sign-up")
        .from("/sign-up")
        .form([("name", "Taylor"), ("email", "taylor"), ("password", "secret123")])
        .await
        .assert_redirect_back_with_errors(&["email"])
        .assert_session_has_input("email", "taylor")
        .assert_session_missing_input("password");
}
```

`from`设置请求的`Referer`标头。 `assert_redirect_back`仅检查重定向，`assert_redirect_back_without_errors`检查会话是否也没有验证错误。 `assert_session_has_input`检查下一页用`request.old`读取的旧输入，并且密码字段永远不会闪烁。

<a name="available-assertions"></a>
## 可用的断言

`TestResponse`上的每个断言都会借用并返回响应，以便您可以将多个检查链接在一起。除以下断言外，专门章节还包括[cookie 和会话](#cookies-and-sessions)、[认证](#acting-as-a-user)、[JSON](#testing-json-apis)、[Inertia](#testing-inertia-pages)、[视图](#testing-views)、[页面元数据](#testing-head-metadata)和[错误](#testing-errors)。

<a name="status-assertions"></a>
### 状态断言

使用`assert_status`和状态代码数字或`StatusCode`，或者调用指定的帮助程序之一来获取常见的 HTTP 状态：

```rust
app.get("/posts").await.assert_ok();
app.post("/api/posts").json(json!({ "title": "Hello" })).await.assert_created();
app.delete("/api/posts/1").await.assert_no_content();
app.get("/missing").await.assert_not_found();
app.get("/custom").await.assert_status(418);
```

| 方法 | 断言 |
| --- | --- |
| `assert_status(code)` | 确切的状态码，为数字或`StatusCode` |
| `assert_ok()`, `assert_created()`, `assert_accepted()`, `assert_no_content()` | 主体为空的`200`、`201`、`202`或`204` |
| `assert_successful()`, `assert_client_error()`, `assert_server_error()` | 任意`2xx`、`4xx`、`5xx`状态 |
| `assert_bad_request()`, `assert_unauthorized()`, `assert_forbidden()`, `assert_not_found()` | A`400`、`401`、`403`或`404` |
| `assert_unprocessable()`, `assert_too_many_requests()`, `assert_internal_server_error()` | A`422`、`429`或`500` |

<a name="redirect-assertions"></a>
### 重定向断言

验证重定向响应及其目标 URL 或路由：

```rust
app.post("/posts")
    .form([("title", "Hello")])
    .await
    .assert_redirect_to(route!(posts::index)?);

app.post("/orders")
    .form([("plan", "pro")])
    .await
    .assert_redirect_to(route!(orders::show, &order)?);

app.post("/invitations")
    .form([("email", "abigail@laravel.com")])
    .await
    .assert_redirect_to_signed_route(invitations::accept, &invitation);
```

| 方法 | 断言 |
| --- | --- |
| `assert_redirect()`, `assert_found()`, `assert_moved_permanently()` | 任何重定向，`302`或`301` |
| `assert_redirect_to(path)`, `assert_redirect_contains(text)` | 重定向到路径或 URL，或包含文本的 URL |
| `assert_redirect_to_route(handler, params)` | 重定向到处理函数的路由 |
| `assert_redirect_to_signed_route(handler, params)` | 重定向到有效的路由[签名网址](urls.md#signed-urls) |
| `assert_redirect_back()`, `assert_redirect_back_with_errors(&[..])`, `assert_redirect_back_without_errors()` | 重定向回请求来源的页面[来自](#redirecting-back) |

<a name="header-and-download-assertions"></a>
### 标头和下载断言

检查响应标头或验证响应是否启动文件下载：

```rust
app.get("/api/posts")
    .await
    .assert_header("x-request-id", "req_123")
    .assert_header_contains("cache-control", "no-store")
    .assert_header_present("etag")
    .assert_header_missing("x-powered-by");

app.get("/invoices/1/download")
    .await
    .assert_ok()
    .assert_download("invoice-1.pdf");
```

| 方法 | 断言 |
| --- | --- |
| `assert_header(name, value)`, `assert_header_contains(name, text)` | 标头的确切值或其子字符串 |
| `assert_header_present(name)`, `assert_header_missing(name)` | 标头存在或不存在 |
| `assert_download(name)` | 响应下载具有给定文件名的文件 |

<a name="content-assertions"></a>
### 内容断言

对响应正文中呈现的文本或原始 HTML 进行断言：

```rust
app.get("/posts")
    .await
    .assert_ok()
    .assert_see("Taylor's Post")
    .assert_dont_see("Draft Post")
    .assert_see_in_order(&["First Post", "Second Post"])
    .assert_see_html("<h1>Posts</h1>");
```

| 方法 | 断言 |
| --- | --- |
| `assert_see(text)`, `assert_dont_see(text)` | 正文包含（或不包含）文本，匹配纯文本和 HTML 转义文本 |
| `assert_see_in_order(&[..])` | 正文按顺序包含每个字符串 |
| `assert_see_html(markup)`, `assert_dont_see_html(markup)` | 正文逐字包含原始 HTML 标记（或不包含） |

<a name="validation-assertions"></a>
### 验证断言

检查哪些字段未通过或通过验证。这些断言适用于 JSON `422` 响应和会话闪现的 Web 错误：

```rust
app.post("/sign-up")
    .form([("name", "Taylor"), ("email", "not-an-email")])
    .await
    .assert_invalid(&["email", "password"])
    .assert_valid(&["name"])
    .assert_invalid_messages(&[("email", "valid email")]);

app.post("/settings/password")
    .form([("password", "short")])
    .await
    .assert_invalid_in("password", &["password"]);
```

| 方法 | 断言 |
| --- | --- |
| `assert_invalid(&[..])`, `assert_valid(&[..])` | 列出的字段有验证错误，或没有 |
| `assert_invalid_messages(&[(field, text)])` | 每个字段都有一条包含给定文本的错误消息 |
| `assert_invalid_in(form, &[..])` | 列出的字段在[命名形式](validation.md#pages-with-several-forms)中有错误 |

<a name="inspecting-responses-directly"></a>
### 直接检查响应

对于这些帮助器之外的自定义断言，请直接使用`status()`、`header(name)`、`cookie(name)`、`text()`和`json()`检查响应。因为每个断言都会借用响应，所以如果您还想在调试时重用其 cookie 或打印其正文，请将其绑定到变量：

```rust
let response = app.get("/posts").await;

response.assert_ok().assert_see("Posts");

println!("{}", response.text());
```

Cargo抑制通过测试的输出，除非您通过`-- --nocapture`到`cargo test`。

<a name="testing-json-apis"></a>
## 测试 JSON API

`assert_json`从响应 JSON 的根开始执行部分匹配。将结构镜像到您关心的字段，Laravel 会忽略对象上的任何额外键（例如`id`、`email`或`meta`）以及数组中的额外尾随项。数组元素从索引`0`开始按顺序进行比较。

例如，如果`/api/users`返回：

```json
{
    "data": [
        { "id": 1, "name": "Taylor", "email": "taylor@laravel.com" },
        { "id": 2, "name": "Abigail", "email": "abigail@laravel.com" }
    ],
    "meta": { "total": 2 }
}
```

您只需指定要验证的密钥：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_are_listed(app: Application) {
    app.get("/api/users")
        .await
        .assert_ok()
        .assert_json(json!({
            "data": [
                { "name": "Taylor" },
                { "name": "Abigail" },
            ],
        }));
}
```

当断言失败时，失败消息直接指向第一个不匹配的路径，如`data.1.name`。

要使用点表示法断言单个值，请调用`assert_json_path`；要检查数组的长度，请使用`assert_json_count`或`assert_json_count_at`：

```rust
app.get("/api/users")
    .await
    .assert_json_path("data.0.name", "Taylor")
    .assert_json_count_at("data", 2);
```

要使用自定义逻辑检查反序列化值，请将类型化闭包传递给`assert_json_path_where`，或使用`assert_json_missing_path`验证键是否不存在：

```rust
app.get("/api/users")
    .await
    .assert_json_path_where("meta.total", |total: u64| total >= 2)
    .assert_json_missing_path("data.0.password");
```

当您想要匹配整个 JSON 负载而不需要额外的键或元素时，请使用`assert_exact_json`或`assert_similar_json`来忽略数组排序。

`assert_json`从响应的根匹配，`assert_json_fragment`验证 JSON 对象是否出现在有效负载中的任何位置（例如数组中的一项），`assert_json_missing`验证它没有出现在任何位置：

```rust
app.get("/api/users")
    .await
    .assert_json_fragment(json!({ "name": "Taylor", "role": "admin" }))
    .assert_json_missing(json!({ "name": "Jess" }));
```

要验证 JSON 负载的键和嵌套而不固定确切值，请使用`assert_json_structure`。数组列出所需的键，对象将键映射到嵌套结构，并且`"*"`验证数组中的每个项目：

```rust
app.get("/api/users")
    .await
    .assert_json_structure(json!({
        "data": { "*": ["id", "name", { "team": ["id", "name"] }] },
        "meta": ["total"],
    }));
```

如果意外的额外按键也无法通过测试，请使用`assert_exact_json_structure`。

<a name="fluent-json-assertions"></a>
### 链式 JSON 断言

API 响应可能会意外地开始暴露非预期字段，例如添加到模型中的敏感属性。 `assert_json_matches`将流畅的断言构建器传递给您的闭包，如果响应中的任何键未被选中，则会失败，除非您使用`etc()`明确选择退出：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn users_are_shown_without_their_password(app: Application) {
    app.get("/api/users/1").await.assert_json_matches(|json| {
        json.equals("id", 1)
            .equals("name", "Taylor")
            .missing("password")
            .scope("team", |team| team.has("id").etc())
    });
}
```

使用`scope`放大嵌套对象或数组（闭包内的路径相对于该路径），`first`检查数组的第一个元素，`each`对每个元素进行断言，`etc()`允许剩余的未检查键：

```rust
app.get("/api/users").await.assert_json_matches(|json| {
    json.has_count("data", 2)
        .first("data", |user| user.equals("name", "Taylor").etc())
        .each("data", |user| user.satisfies("id", |id: u64| id > 0).missing("password").etc())
        .etc()
});
```

| 方法 | 断言 |
| --- | --- |
| `has(path)`, `has_any(&[..])`, `missing(path)` | 一条路径有值，其中一条路径有值，或者没有值 |
| `equals(path, value)` | 路径上的值 |
| `satisfies(path, check)` | 路径上的值通过了您的检查，读取为闭包的参数类型 |
| `contains(path, item)` | 列表项或对象值完全等于`item` |
| `has_count(path, n)`, `has_count_in(path, range)` | 列表或对象有多少个项目 |
| `scope(path, ..)`, `first(path, ..)`, `each(path, ..)` | 路径中的值、列表的第一项或闭包中的每个项目 |
| `etc()` | Nothing：它允许闭包未断言的键 |

<a name="testing-inertia-pages"></a>
## 测试Inertia页面

要测试[Inertia](inertia.md)页面，请调用`assert_inertia`，然后在页面的组件和属性上断言：

```rust
app.get("/users/1")
    .await
    .assert_inertia()
    .component("Users/Show")
    .has("user")
    .equals("user.name", "Taylor")
    .missing("user.password");
```

有关Inertia页面断言和部分重新加载测试的完整列表，请查看Inertia指南中的[测试页面](inertia.md#testing-pages)。

<a name="testing-views"></a>
## 测试视图

呈现[视图](views.md)的响应记录视图的名称和传递给它的模板数据：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_user_list_shows_each_user(app: Application) -> laravel::Result<()> {
    create!(User { name: "Taylor", email: "taylor@laravel.com", password: "password" }).await?;

    app.get("/users")
        .await
        .assert_view_is("users.index")
        .assert_view_has("users.0.name", "Taylor");

    Ok(())
}
```

<a name="testing-head-metadata"></a>
## 测试页面元数据

`assert_head`读取响应的[页面元数据](head.md)，无论是 HTML 页面还是Inertia页面：

```rust
app.get("/posts/1")
    .await
    .assert_head()
    .title("Hello World · Laravel")
    .meta("og:title", "Hello World · Laravel")
    .missing("robots");
```

有关`<head>`断言的完整列表，请查看头部元数据指南中的[测试头部](head.md#testing-the-head)。

<a name="testing-errors"></a>
## 测试错误

针对[错误](errors.md)呈现的响应保留原始错误，因此您可以直接针对错误类型进行断言，而不是匹配 HTML 输出。例如，假设您的结账处理函数因自定义`PaymentFailed`错误而失败。 `assert_error`检查错误类型，`assert_error_where`也检查其字段：

```rust
app.post("/checkout").await.assert_payment_required().assert_error::<PaymentFailed>();

app.post("/checkout")
    .await
    .assert_error_where(|error: &PaymentFailed| error.reason == "insufficient funds");
```

`assert_reported::<E>()`验证[报道](errors.md#failures-and-expected-outcomes)类型的`E`错误（要么因为请求失败，要么因为它被传递给[`laravel::report`](errors.md#reporting-and-carrying-on)）。使用`assert_not_reported::<E>()`验证没有报告类型`E`的错误，并使用`assert_nothing_reported()`断言根本没有报告错误。

<a name="testing-the-database"></a>
## 测试数据库

创建用户或下订单的测试需要与其他测试隔离的迁移数据库。 Laravel 为每个测试提供自己的数据库副本，并在测试完成时自动回滚所有写入。

<a name="refreshing-the-database"></a>
### 刷新数据库

要为每个测试提供一个从[迁移](migrations.md)构建的干净数据库，请在`src/testing.rs`中调用`refresh_database`（新应用程序默认包含它）。它从您的`.env`或`.env.testing`文件中读取`DATABASE_URL`，或者您可以将其指向`src/testing.rs`中的单独测试数据库：

```rust
use laravel::foundation::ApplicationBuilder;

pub fn configure() -> ApplicationBuilder {
    crate::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_env("DATABASE_URL", "postgres://postgres@127.0.0.1/laravel_test")
        .refresh_database()
}
```

每个测试都会借用该数据库的一个编号副本，例如`laravel_test_1`，其他正在运行的测试不会使用该副本，因此测试是并行运行的。 Laravel 在 PostgreSQL 和 MySQL 上创建副本，因此数据库用户需要创建数据库的权限。

副本会在测试运行之间保留，因此您的测试不必每次都等待迁移。当您更改应用程序的代码（包括迁移或架构文件）时，Laravel 会重建副本。仅更改您的测试不会。无论如何，要重建副本，例如在编辑迁移读取的文件后，请在运行测试之前触摸源文件：

```shell
touch src/app.rs && cargo test
```

每个测试都在一个从未提交的事务中运行，因此当测试结束时其更改就会消失。请记住这些差异：

- 自动增量 ID 从一个测试一直计数到下一个测试，因为回滚不会重置它们。断言您的应用程序返回的 ID，而不是固定的 ID，例如`1`。
- 在迁移中而不是在测试中创建表。在 MySQL 上，诸如`CREATE TABLE`之类的语句会提交事务。
- 测试写入的行对其他进程不可见，例如您自己启动的队列工作进程。

如果您的应用程序有数百个迁移，则重建副本可能需要一段时间。为了更快地构建它们，将[压制你的迁移](migrations.md#squashing-migrations)放入模式文件中。 Laravel 将文件加载到每个副本中，然后仅运行您此后添加的迁移。

要为测试提供所需的行，请使用[`create!`](models.md#creating-models)（如[充当用户](#acting-as-a-user)）或[模型工厂](factories.md)创建它们。

<a name="seeding-the-database"></a>
### 为数据库数据填充

如果测试只需要一两个记录，则优先选择[模型工厂](factories.md)而不是数据填充器，以便每个测试清楚地显示它所依赖的数据：

```rust
let user = User::factory().create().await?;

let posts = Post::factory()
    .for_(Post::user, &user)
    .count(3)
    .create()
    .await?;
```

当测试需要一组较大的夹具数据时，请用[数据填充器](seeding.md)之一调用`seed`。它在测试的事务中运行，因此当测试结束时它的行会消失：

```rust
use app::seeders;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_archive_lists_every_post(app: Application) -> laravel::Result<()> {
    app.seed(seeders::posts).await;

    app.get("/archive").await.assert_ok().assert_see("Archive");

    Ok(())
}
```

当大多数测试需要相同的行（例如您的角色）时，请为每个测试数据库数据填充一次。在`src/testing.rs`中调用`seed_once`：

```rust
pub fn configure() -> ApplicationBuilder {
    crate::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .refresh_database()
        .seed_once(crate::seeders::roles)
}
```

数据填充程序在迁移之后立即为测试数据库的每个副本运行一次。每个测试仅回滚自己的更改，因此每个测试都从种子行开始，包括对行进行计数或列出的测试。与迁移一样，当您更改应用程序的代码时，数据填充器会再次运行。

测试仍可能对其添加到顶部的行调用`seed`。已经为副本运行的数据填充器不会再次运行，因此数据填充`users`并调用`roles`的测试不会创建角色两次。

要在测试应用程序的每次测试之前运行数据填充器，而不在测试之间保留其行，请在构建器上调用`seed`：

```rust
fn app_with_posts() -> Application {
    app::testing::configure().seed(app::seeders::posts).create()
}

#[laravel::test(app = app_with_posts)]
async fn the_archive_paginates(app: Application) {
    app.get("/archive?page=2").await.assert_ok();
}
```

`seed`和`seed_once`都需要在您的测试应用程序上启用[`refresh_database`](#refreshing-the-database)。因为`refresh_database`针对独立的数据库副本运行每个测试并自动回滚更改，所以要求它可以防止测试数据填充器意外地将夹具数据写入共享或本地开发数据库。

<a name="database-assertions"></a>
### 数据库断言

要检查您的应用程序写入的内容，请使用`assert_database_has`和其他数据库断言。当你等待时，每个人都会读表：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn cancelling_an_import_fails_it(app: Application) {
    app.post("/imports/7/cancel").await.assert_redirect();

    app.assert_database_has("imports", json!({ "id": 7, "status": "failed" })).await;
    app.assert_database_missing("imports", json!({ "id": 7, "failed_at": null })).await;
    app.assert_database_empty("import_chunks").await;
}
```

| 断言 | 断言 |
| --- | --- |
| `assert_database_has(table, columns)` | 一行具有所有给定的列值 |
| `assert_database_missing(table, columns)` | 没有行具有所有给定的列值 |
| `assert_database_count(table, count)` | 该表恰好有`count`行 |
| `assert_database_empty(table)` | 该表没有行 |
| `assert_model_exists(&model)` | 模型的表中有一行包含模型的键 |
| `assert_model_missing(&model)` | 模型的表没有包含模型键的行 |

`null`匹配SQL NULL，数字和布尔值匹配数据库存储的方式。以数据库自带的文本格式写入日期和时间：PostgreSQL 将`timestamptz`写为`2026-10-23 12:00:00+00`，MySQL 将`DATETIME`写为`2026-10-23 12:00:00`。当`assert_database_has`失败时，它会以该格式显示最接近的行。

要读取默认连接以外的连接，请用`connection`命名，如`app.assert_database_count("audits", 1).connection("reporting").await`。

您还可以直接在测试中查询模型，并使用`assert_eq!`和`assert!`等标准断言检查其字段，这在验证枚举、日期或计算值时通常更清晰：

```rust
let import = Import::find_or_fail(import.id).await?;

assert_eq!(import.status, "failed");
assert!(import.failed_at.is_some());
```

<a name="fakes"></a>
## 测试替身

Laravel 提供了内置的模拟品来拦截调用并记录它们以进行断言，而不是访问外部 API、发送真实的电子邮件或在测试中运行外部进程。每个`fake()`函数返回一个保护句柄，该句柄在被删除之前一直保持活动状态，因此将其绑定到一个变量（例如`let mail = mail::fake();`），而不是用`let _ = ...`丢弃它。

查看每个子系统的模拟和断言 API 测试指南：

- [事件广播](broadcasting.md#testing) (`broadcast::fake`)
- [事件](events.md#testing-events) (`event::fake`)
- [功能标志](feature-flags.md#testing) (`feature::fake`)
- [文件存储](filesystem.md#testing) (`storage::fake`)
- [HTTP客户端](http-client.md#testing) (`client::fake`)
- [邮件](mail.md#testing) (`mail::fake`)
- [通知](notifications.md#testing) (`notification::fake`)
- [进程](processes.md#testing) (`process::fake`)
- [队列](queues.md#testing) (`queue::fake`)
- [SMS](sms.md#testing) (`sms::fake`)

<a name="swapping-services"></a>
## 交换服务

要测试与外部系统（例如支付网关）交互的代码，请将容器中的真实[服务](container.md)替换为假的。例如，假设您的结帐处理函数注入`Stripe`服务：

```rust
use app::services::Stripe;
use laravel::prelude::*;

pub async fn store(stripe: Inject<Stripe>) -> laravel::Result<Redirect> {
    stripe.charge(2_000).await?;

    Ok(Redirect::to("/orders"))
}
```

您可以给`Stripe`一个`fake`构造函数，在内存中记录费用，而不是调用 Stripe API：

```rust
// src/services/stripe.rs
use std::sync::Mutex;

pub struct Stripe {
    mode: Mode,
}

enum Mode {
    Live { api_key: String },
    Fake(Mutex<Vec<u64>>),
}

impl Stripe {
    pub fn fake() -> Self {
        Self { mode: Mode::Fake(Mutex::default()) }
    }

    pub async fn charge(&self, cents: u64) -> laravel::Result<()> {
        match &self.mode {
            Mode::Live { api_key } => {
                // Send the charge request to Stripe...
                Ok(())
            }
            Mode::Fake(charges) => {
                charges.lock().unwrap().push(cents);
                Ok(())
            }
        }
    }

    pub fn assert_charged(&self, cents: u64) {
        let Mode::Fake(charges) = &self.mode else {
            panic!("Stripe is not faked");
        };

        assert!(charges.lock().unwrap().contains(&cents));
    }
}
```

在您的测试中，`app.swap`替换容器中的服务并返回`Arc<Stripe>`断言句柄：

```rust
use app::services::Stripe;
use laravel::testing::prelude::*;

#[laravel::test]
async fn checkout_charges_the_customer(app: Application) {
    let stripe = app.swap(Stripe::fake());

    app.post("/checkout").await.assert_redirect();

    stripe.assert_charged(2_000);
}
```

请务必在发送任何解决该服务的请求之前交换该服务。

当你的处理函数采用[trait 契约](container.md#trait-contracts)时，例如`Inject<dyn Geocoder>`，你的测试替身可以是一个实现该trait的自己的小结构。保留你自己的`Arc`作为你的断言，并用`swap_as`替换它。这个假地理编码器返回固定坐标并记录它所询问的每个地址，因此测试永远不会调用真正的地理编码服务：

```rust
use std::sync::{Arc, Mutex};

use app::services::geocoder::{Coordinates, Geocoder};
use async_trait::async_trait;
use laravel::testing::prelude::*;

#[derive(Default)]
struct FakeGeocoder {
    addresses: Mutex<Vec<String>>,
}

#[async_trait]
impl Geocoder for FakeGeocoder {
    async fn locate(&self, address: &str) -> laravel::Result<Coordinates> {
        self.addresses.lock().unwrap().push(address.to_owned());

        Ok(Coordinates { latitude: 41.8781, longitude: -87.6298 })
    }
}

#[laravel::test]
async fn stores_are_found_near_the_address(app: Application) {
    let geocoder = Arc::new(FakeGeocoder::default());

    app.swap_as(Arc::clone(&geocoder) as Arc<dyn Geocoder>);

    app.get("/stores?address=Chicago").await.assert_ok();

    assert_eq!(*geocoder.addresses.lock().unwrap(), ["Chicago"]);
}
```

<a name="time-travel"></a>
## 时间旅行

要测试与时间相关的行为（例如邀请到期），请提前应用程序的时钟而不是休眠。例如，假设邀请链接在 24 小时后过期：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn invitations_expire_after_a_day(app: Application) {
    let invitation = app.post("/invitations").await;

    let link = invitation.json()["link"].as_str().unwrap().to_owned();

    app.travel(25.hours());

    app.get(&link).await.assert_forbidden();
}
```

`travel`取任意单位的跨度，如`25.hours()`或`1.month()`。在它运行之后，应用程序的时间保持静止，直到您调用`travel_back`。您还可以调用这些方法：

- `travel_to(time)`旅行到某个时间，例如`ZonedDateTime`或`Timestamp`。
- `freeze_time()`时间停止在原处。
- `freeze_second()`在当前秒开始时停止时间，因此您的测试的时间与数据库存储到第二秒的时间进行比较完全匹配。
- `travel_back()`回到现在。

每个测试应用程序都维护一个独立的时钟，因此并发测试永远不会改变彼此的时间。用[`laravel::now()`](time.md#the-current-time)而不是`ZonedDateTime::now()`或`SystemTime::now()`读取当前时间，以便测试可以控制它。

<a name="testing-without-requests"></a>
## 无请求的测试

有些代码通过直接调用比通过 HTTP 请求更容易测试。因为接受`Application`的测试在应用程序上下文中运行，所以您可以调用自己的函数并用`app.resolve::<T>()`解析[服务](container.md)，返回处理函数收到的相同实例。例如，假设您的应用程序使用`count`方法注册了`Cart`服务：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_cart_starts_empty(app: Application) {
    let cart = app.resolve::<Cart>().await;

    assert_eq!(cart.count(), 0);
}
```

<a name="testing-console-commands"></a>
## 测试控制台命令

调用`app.command(...)`执行[控制台命令](console.md)，捕获其输出，并对退出状态和输出流进行断言：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn newsletters_can_be_sent(app: Application) {
    app.command("newsletter:send --queue=high")
        .await
        .assert_successful()
        .assert_error_output_contains("Sent.");
}
```

状态消息如`console.success`写入stderr，因此用`assert_error_output_contains`验证它们。使用`assert_output_contains`验证标准输出输出（来自`line`和表格）。您也可以用`assert_output_missing`、`assert_error_output_missing`和`assert_no_output`断言缺席。

要模拟交互式用户输入，请在等待命令之前链接`expects_question`、`expects_confirmation`或其他`expects_`帮助程序。要了解更多信息，请查看控制台指南中的[测试命令](console.md#testing-commands)。
