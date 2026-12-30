# 中间件

- [简介](#introduction)
- [定义中间件](#defining-middleware)
    - [中间件参数](#middleware-arguments)
    - [中间件和响应](#middleware-and-responses)
- [注册中间件](#registering-middleware)
    - [全局中间件](#global-middleware)
    - [将中间件分配给路由](#assigning-middleware-to-routes)
    - [中间件组](#middleware-groups)
    - [排除中间件](#excluding-middleware)
    - [排序](#ordering)
- [中间件参数](#middleware-parameters)
- [Laravel 的默认中间件](#laravels-default-middleware)
    - [自定义默认值](#customizing-the-defaults)
    - [信任代理](#trusting-proxies)
    - [信任主机](#trusting-hosts)
    - [安全标头](#security-headers)
- [限制](#limits)
    - [机身尺寸](#body-size)
    - [超时](#timeouts)
- [速率限制](#rate-limiting)
- [缓存标头](#cache-headers)
- [塔层数](#tower-layers)

<a name="introduction"></a>
## 简介

中间件允许您检查和过滤进入应用程序的 HTTP 请求。例如，Laravel 包含一个中间件，用于检查用户是否已登录。如果未登录，中间件会将其重定向到应用程序的登录页面。如果是，中间件会让请求继续发送到您的处理函数。

您可以为除身份验证之外的各种任务编写自己的中间件。例如，日志中间件可能会记录应用程序收到的每个请求，而另一个日志中间件可能会为每个响应添加标头。 Laravel 包含几个自己的中间件，例如启动会话并保护表单免受跨站点请求伪造的中间件。您自己的中间件通常位于应用程序的`src/http/middleware`目录中。

<a name="defining-middleware"></a>
## 定义中间件

中间件是一个标有`#[middleware]`的异步函数。它接收请求和`next`，将请求传递给应用程序的其余部分，并返回响应。您可以将中间件保留在`src/http/middleware`中。例如，此中间件仅在携带正确的 API 令牌时才允许请求通过：

```rust
use laravel::http::{Next, Request, Response, middleware};

#[middleware]
pub async fn ensure_token_is_valid(request: Request, next: Next) -> laravel::Result<Response> {
    if request.header("x-api-token") != Some("my-secret-token") {
        laravel::abort!(403);
    }

    Ok(next.run(request).await)
}
```

如果令牌不匹配，中间件会以`403`[错误页面](errors.md)停止请求。否则，`next.run(request)`将请求更深入地传递到您的应用程序中，并且中间件返回返回的响应。永不失败的中间件可能会返回`Response`而不是`laravel::Result<Response>`。

> [!NOTE]
> 此示例仅读取标头。 Laravel 在有请求之前不会读取请求的主体，因此需要表单或 JSON 输入的中间件必须首先加载主体。要了解更多信息，请查看[中间件输入](requests.md#input-in-middleware)上的请求指南部分。

<a name="middleware-arguments"></a>
### 中间件参数

中间件可能会要求提供与处理函数相同的参数，例如[服务](container.md)、[配置部分](configuration.md#your-own-config-sections)、[路由参数](routing.md#route-parameters)或登录用户。将这些论点放在`request`之前。例如，此中间件记录哪个用户发出每个请求：

```rust
use laravel::auth::Auth;
use laravel::http::{Next, Request, Response, middleware};

#[middleware]
pub async fn log_user(
    auth: Auth<User>,
    request: Request,
    next: Next,
) -> laravel::Result<Response> {
    if let Some(user) = auth.user().await? {
        tracing::info!(user.id = user.id, path = request.path(), "Handling request");
    }

    Ok(next.run(request).await)
}
```

请记住，`log_user`只能在会话开始后找到登录用户，并且全局中间件在此之前运行。因此，不要在全局范围内注册这样的中间件，而是将其附加到您的路由或将其添加到`web`中间件组中。

<a name="middleware-and-responses"></a>
### 中间件和响应

一些中间件在处理函数之后完成工作，例如为每个响应添加标头。 `next.run`之前的代码在处理函数之前运行，一旦响应准备好，它之后的代码就会运行。例如，该中间件测量请求花费了多长时间，并向响应添加`Server-Timing`标头：

```rust
use std::time::Instant;

use laravel::http::{Next, Request, Response, middleware};

#[middleware]
pub async fn add_server_timing(request: Request, next: Next) -> Response {
    let started = Instant::now();

    let response = next.run(request).await;

    response.with_header("server-timing", format!("app;dur={}", started.elapsed().as_millis()))
}
```

<a name="registering-middleware"></a>
## 注册中间件

<a name="global-middleware"></a>
### 全局中间件

要在应用程序的每个 HTTP 请求上运行中间件，例如上面的`add_server_timing`中间件，请将其附加到`src/app.rs`中的全局中间件：

```rust
use crate::http::middleware::add_server_timing;

Application::configure()
    .with_middleware(|middleware, _| {
        middleware.append(add_server_timing);
    })
```

`append`将中间件添加到全局中间件的末尾，`prepend`将其添加到开头。闭包的第二个参数是应用程序的配置，因此您只能在某些环境中添加中间件。例如，这仅在调试模式打开时添加计时标头：

```rust
.with_middleware(|middleware, config| {
    if config.app.debug {
        middleware.append(add_server_timing);
    }
})
```

<a name="assigning-middleware-to-routes"></a>
### 将中间件分配给路由

大多数中间件属于某些路由而不是所有路由。要将中间件分配给路由或[路由组](routing.md#route-groups)，请在路由文件中调用`middleware`：

```rust
use laravel::auth::Authenticate;

route.get("/profile", profile::show).middleware(Authenticate);

route.middleware(Authenticate).group(|route| {
    route.get("/settings", settings::show);
});
```

要一次分配多个中间件，请传递一个元组。 Laravel 按照您列出的顺序运行它们，因此在本例中，`Authenticate` 确保用户在`RequireVerifiedEmail` 检查他们的电子邮件地址之前登录：

```rust
use laravel::auth::{Authenticate, RequireVerifiedEmail};

route.get("/billing", billing::show).middleware((Authenticate, RequireVerifiedEmail));
```

<a name="middleware-groups"></a>
### 中间件组

当多个路由共享同一套中间件时，例如计费页面需要已验证电子邮件地址的登录用户，您可以将中间件捆绑到`MiddlewareGroup`中。在函数中构建组，然后将其附加到您的路由，就像单个中间件一样：

```rust
use laravel::auth::{Authenticate, RequireVerifiedEmail};
use laravel::http::MiddlewareGroup;

pub fn verified() -> MiddlewareGroup {
    MiddlewareGroup::new().with(Authenticate).with(RequireVerifiedEmail)
}

pub fn routes(route: &mut Router) {
    route.prefix("/billing").middleware(verified()).group(|route| {
        // ...
    });
}
```

Laravel 也有自己的两个组。 `src/routes/web.rs`内的路由在`web`组内运行，`src/routes/api.rs`内的路由在`api`组内运行。要将中间件添加到任一组中，请在`src/app.rs`中调用`web`或`api`。在这里，每个网页都会获取计时标头，并且每个 API 请求都必须携带有效的令牌：

```rust
.with_middleware(|middleware, _| {
    middleware.web(|web| {
        web.append(add_server_timing);
    });

    middleware.api(|api| {
        api.prepend(ensure_token_is_valid);
    });
})
```

<a name="excluding-middleware"></a>
### 排除中间件

有时，路由不应该运行其组的中间件之一。例如，Stripe 无法通过其 webhook 请求发送CSRF令牌，因此您的 webhook 路由需要跳过`web`组的CSRF保护。调用`without_middleware`，中间件类型：

```rust
use laravel::http::middleware::PreventRequestForgery;

route
    .post("/webhooks/stripe", webhooks::stripe)
    .without_middleware::<PreventRequestForgery>();
```

如果多个路由需要相同的例外，例如您的所有 webhook，请在`group`之前调用`without_middleware`。嵌套组中的路由也跳过中间件：

```rust
route.prefix("/webhooks").without_middleware::<PreventRequestForgery>().group(|route| {
    route.post("/stripe", webhooks::stripe);
    route.post("/github", webhooks::github);
});
```

要排除用`#[middleware]`编写的中间件，请为其函数命名，如`without_middleware::<ensure_token_is_valid>()`。

`without_middleware`不能排除全局中间件，因为全局中间件在 Laravel 知道匹配哪条路由之前运行。要更改全局中间件，[更换或移除](#customizing-the-defaults)它。

<a name="ordering"></a>
### 排序

当请求到达路由时，其中间件按以下顺序运行：

1. 全局中间件，根据每个请求运行。
2. `web`或`api`中间件组，取决于路由是在`src/routes/web.rs`还是`src/routes/api.rs`中定义。
3. 您分配给包含该路由的[路由组](routing.md#route-groups)的任何中间件。当组嵌套时，外部组的中间件先于内部组的中间件运行。
4. 任何直接附加到路由定义的中间件，例如`route.get(..).middleware(Authenticate)`。

在每个步骤中，中间件按照您添加它们的顺序运行。在出去时，他们会看到相反顺序的响应。

全局中间件在 Laravel 匹配路由之前运行，因此它们也会针对不匹配路由的请求运行。它们还在`web`组启动会话之前运行，因此它们看不到会话或登录的用户。需要其中之一的中间件属于您的路由，或者属于`web`组，它在`StartSession`之后运行。

<a name="middleware-parameters"></a>
## 中间件参数

某些中间件需要来自使用它们的路由的值，例如用户必须具有的角色才能查看页面。这些参数放在`next`后面。例如，假设每个`User`有一个`role`，并且某些路由仅适用于编辑者或管理员：

```rust
use laravel::auth::Auth;
use laravel::http::{Next, Request, Response, middleware};

#[derive(Clone, Copy, PartialEq)]
pub enum Role {
    Editor,
    Admin,
}

#[middleware]
pub async fn ensure_role(
    auth: Auth<User>,
    request: Request,
    next: Next,
    role: Role,
) -> laravel::Result<Response> {
    let user = auth.user().await?;

    laravel::abort_unless(user.is_some_and(|user| user.role == role), 403)?;

    Ok(next.run(request).await)
}
```

要在路由上使用`ensure_role`，请使用路由所需的角色来调用它，例如`ensure_role(Role::Admin)`。你自己不需要传递`auth`、`request`或`next`，因为 Laravel 在请求到来时提供了这些。在这个例子中，编辑者可以更新帖子，但只有管理员可以删除它们：

```rust
route.put("/posts/{post}", posts::update).middleware(ensure_role(Role::Editor));
route.delete("/posts/{post}", posts::destroy).middleware(ensure_role(Role::Admin));
```

Laravel 会克隆每个请求的参数，因此它们的类型必须实现`Clone`。

<a name="laravels-default-middleware"></a>
## Laravel 的默认中间件

新的 Laravel 应用程序附带了多个已注册的中间件。有些会在每个请求上运行，例如从表单输入中删除空格并回答 API 的跨源请求。其他的仅运行`web`组中的路由，它们在其中启动会话、加密您的 cookie，并保护您的表单免遭跨站点请求伪造。您不需要自己设置其中任何一个，但了解每个的作用会有所帮助。它们按照列出的顺序运行：

| 中间件 | 位置 | 它的作用 |
| --- | --- | --- |
| 可信代理 | 在所有其他人之前 | 除非请求来自[可信代理](#trusting-proxies)，否则删除`X-Forwarded-*`标头。 |
| `SecurityHeaders` | 全球 | 在每个回复中添加[安全标头](#security-headers)。 |
| `TrustHosts` | 全球 | 拒绝[托管您的应用程序不服务](#trusting-hosts)的请求。 |
| `HandleCors` | 全球 | 对您的 API 回答[跨域请求](routing.md#cors)。 |
| `SpoofMethods` | 全球 | 让[HTML 表单](routing.md#form-method-spoofing)发送`PUT`、`PATCH`和`DELETE`请求。 |
| `TrimStrings` | 全球 | 删除字符串输入中的空格（密码除外）。 |
| `ConvertEmptyStringsToNull` | 全球 | 将输入的空字符串变成`null`。 |
| `EncryptCookies` | `web` | 加密你设置的[Cookie](cookies.md)，回来后解密。 |
| `StartSession` | `web` | 请求前加载[会话](session.md)，请求后保存。 |
| `PreventRequestForgery` | `web` | 拒绝改变状态的跨站点请求，如[CSRF保护](csrf.md)所解释的。 |

<a name="customizing-the-defaults"></a>
### 自定义默认值

有时需要调整默认中间件的设置，或完全移除某个中间件。例如，让 webhook 豁免CSRF防护、保留`secret`字段两端的空白，或让空字符串保持原样。`replace`在原位置替换中间件配置，`remove`则移除中间件。两者都检查全局中间件以及`web`和`api`组。若某个中间件同时出现在`web`和`api`等多个组中，每处都会被替换或移除：

```rust
use laravel::http::middleware::{ConvertEmptyStringsToNull, PreventRequestForgery, TrimStrings};

.with_middleware(|middleware, _| {
    middleware.replace(PreventRequestForgery::new().except(["webhooks/*"]));
    middleware.replace(TrimStrings::except(["secret"]));
    middleware.remove::<ConvertEmptyStringsToNull>();
})
```

您的`with_middleware`闭包在每个[包](packages.md#service-providers)添加其中间件之后运行，因此您也可以在包的中间件上使用`replace`和`remove`。

<a name="trusting-proxies"></a>
### 信任代理

当您的应用程序在终止 TLS 的负载均衡器后面运行时，负载均衡器会在`X-Forwarded-*`标头中描述原始请求：客户端的 IP 地址以及是否使用 HTTPS。任何客户端都可以发送这些标头，因此 Laravel 会忽略它们，除非请求来自您信任的代理。如果没有可信代理，`request.ip()`是您的负载均衡器的地址，URL 以`http://`开头。

在`src/app.rs`中列出您的负载均衡器的 IP 地址或网络：

```rust
.with_middleware(|middleware, _| {
    middleware.trust_proxies(["10.0.0.0/8"]);
})
```

如果您不知道负载均衡器的地址，您可以信任每个带有`"*"`的代理。那么客户端的IP地址就是`X-Forwarded-For`中的第一个IP地址。

在[Laravel Cloud](https://laravel.com/cloud)上，您无需配置任何内容。除非您自己列出代理，否则 Laravel 信任那里的每个代理。

> [!WARNING]
> 仅当您的负载均衡器替换客户端发送的任何`X-Forwarded-For`标头时才信任`"*"`。否则，第一个地址就是客户声称的地址。

<a name="trusting-hosts"></a>
### 信任主机

Laravel 根据请求主机构造密码重置链接等绝对 URL，伪造的`Host`头可能让链接指向其他网站。在生产环境中，Laravel 只响应发往`APP_URL`中的主机及其子域的请求，其他主机会收到`400 Bad Request`。在`local`和`testing`环境中不会检查主机。

如果您的应用程序还为其他主机提供服务，请列出它们。该列表取代了默认列表，因此也包括您的`APP_URL`的主机。 `*.example.com`表示`example.com`的每个子域，但不表示`example.com`本身：

```rust
.with_middleware(|middleware, _| {
    middleware.trust_hosts(["example.com", "*.example.com", "example.org"]);
})
```

<a name="security-headers"></a>
### 安全标头

Laravel 自动为每个响应添加两个安全标头，包括错误页面和`public/`中的静态文件，以保护您的用户免受点击劫持和 MIME 类型嗅探：

| 标头 | 它的作用 |
| --- | --- |
| `X-Frame-Options: SAMEORIGIN` | 防止其他网站将您的页面嵌入`<iframe>`，同时仍然允许来自您自己的来源的框架。 |
| `X-Content-Type-Options: nosniff` | 告诉浏览器尊重您发送的`Content-Type`标头，而不是从其内容猜测响应的类型。 |

如果响应已经设置了任一标头，Laravel 会保留您提供的值。如果您的反向代理或 CDN 已经为您管理安全标头，您可以使用`middleware.remove::<SecurityHeaders>()`全局禁用`SecurityHeaders`。

有时需要将特定页面嵌入其他站点，例如公共小部件。由于`SecurityHeaders`是全局中间件，单个路由不能用`without_middleware`跳过它。相反，将`SecurityHeaders`从全局堆栈移至`src/app.rs`中的`web`组（如果您希望 API 响应保留标头，则将`api`移至组中）：

```rust
// src/app.rs
use laravel::http::middleware::SecurityHeaders;

.with_middleware(|middleware, _| {
    middleware
        .remove::<SecurityHeaders>()
        .web(|web| {
            web.prepend(SecurityHeaders);
        })
        .api(|api| {
            api.prepend(SecurityHeaders);
        });
})
```

然后将`SecurityHeaders`从`src/routes/web.rs`中的可嵌入路由中排除：

```rust
// src/routes/web.rs
route.get("/widget", widget::show).without_middleware::<SecurityHeaders>();
```

请记住，将`SecurityHeaders`移出全局中间件意味着来自`public/`和`404`响应的不匹配路由的静态文件将不再包含这些标头。

<a name="limits"></a>
## 限制

每个路由都会限制请求正文的大小以及处理请求可能需要的时间。默认值适合大多数路由，但有些可能需要更多空间，例如视频上传或大型导出。每个限制都是一个中间件，因此您可以在全局、组或单个路由上设置它。当您在多个地方设置相同的限制时，Laravel 会使用最接近路由的设置。

<a name="body-size"></a>
### 机身尺寸

读入内存的正文（例如 JSON 或表单）最多可能为 2 MB。其文件流式传输到磁盘的多部分表单可能最大为 16 MB。在路由的中间件和处理函数运行之前，较大的主体会收到`413 Content Too Large`响应，即使没有任何内容读取它。一个表单最多可以有 1,000 个字段，最多上传 20 个文件，您可以使用`SERVER_MAX_INPUT_VARS`和`SERVER_MAX_FILE_UPLOADS`环境变量来提出这些文件。

`LimitBody`设置读入内存的body的限制，`LimitUploads`设置多部分形式的限制：

```rust
use laravel::http::middleware::{LimitBody, LimitUploads};

route.post("/videos", videos::store).middleware(LimitUploads::megabytes(500));
route.post("/imports", imports::store).middleware(LimitBody::megabytes(10));
```

两者都有`bytes(..)`表示精确大小，而`none()`则消除限制，例如流其主体本身的路由。要更改每个路由的限制，请将它们附加到`src/app.rs`中的全局中间件中：

```rust
.with_middleware(|middleware, _| {
    middleware
        .append(LimitBody::megabytes(8))
        .append(LimitUploads::megabytes(64));
})
```

<a name="timeouts"></a>
### 超时

处理请求最多可能需要 30 秒。较慢的请求会得到`503 Service Unavailable`响应。要给路由更多的时间，请设置`Timeout`：

```rust
use laravel::http::middleware::Timeout;

route.get("/reports/export", reports::export).middleware(Timeout::after(2.minutes()));
```

`Timeout::none()`取消限制，例如长轮询。一旦你的处理函数返回，超时就会停止，因此[流式响应](responses.md#streamed-responses)可能会继续流过它。

<a name="rate-limiting"></a>
## 速率限制

有些路由很容易被滥用，例如向您发送电子邮件的联系表单或执行昂贵工作的 API 端点。为了保护它们，您可以通过在路由中添加`Throttle`中间件来限制每个客户端可以发出的请求数量。一旦客户端超过限制，Laravel 就会响应`429 Too Many Requests`，直到经过足够的时间。例如，此路由每分钟最多接受来自每个客户端的 60 条消息：

```rust
use laravel::http::middleware::Throttle;

route.post("/messages", messages::store).middleware(Throttle::per_minute(60));
```

要了解更多信息，包括如何单独限制每个用户以及如何为每个请求选择限制，请查看[速率限制文档](rate-limiting.md)。

<a name="cache-headers"></a>
## 缓存标头

有些页面对于每个访问者来说看起来都是一样的，例如定价页面。要让浏览器和 CDN 缓存路由的响应，请将`CacheHeaders`添加到路由或组中。其方法为`Cache-Control`指令：`public`、`private`、`no_cache`、`no_store`、`must_revalidate`、`immutable`、`max_age`、`s_maxage`。对于`etag`，已经有响应内容的浏览器会得到一个没有正文的`304 Not Modified`：

```rust
use laravel::http::middleware::CacheHeaders;

route
    .get("/pricing", pages::pricing)
    .middleware(CacheHeaders::new().public().max_age(5.minutes()).etag());
```

`CacheHeaders`仅更改对`GET`和`HEAD`请求的成功响应，因此错误页面永远不会被缓存。

> [!WARNING]
> `web`组在其响应上设置cookie，例如会话cookie，并且共享缓存不应保留设置cookie的响应。仅在`web`组之外的路由上使用`public`，例如您的 API。

<a name="tower-layers"></a>
## 塔层数

Laravel 构建于Axum之上，因此任何 Tower 层都可能是中间件。将图层的crate添加到您的`Cargo.toml`中，例如`tower-http`及其`compression-gzip`功能，并用`layer`包裹图层：

```rust
use laravel::http::layer;
use tower_http::compression::CompressionLayer;

.with_middleware(|middleware, _| {
    middleware.append(layer(CompressionLayer::new()));
})
```

要删除以这种方式添加的图层，请命名该图层的类型，如`middleware.remove::<CompressionLayer>()`。
