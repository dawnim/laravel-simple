# URL生成

- [简介](#introduction)
- [配置](#configuration)
- [路由的 URL](#urls-for-routes)
    - [路由参数](#route-parameters)
    - [域参数](#domain-parameters)
    - [模型和您自己的类型](#models-and-your-own-types)
- [路径的 URL](#urls-for-paths)
    - [打包资源](#package-assets)
- [当前网址](#the-current-url)
- [签名 URL](#signed-urls)
    - [验证签名的路由请求](#validating-signed-route-requests)
    - [响应无效的签名路由](#responding-to-invalid-signed-routes)

<a name="introduction"></a>
## 简介

`laravel::url`模块提供了帮助程序，用于生成应用程序的路由、路径和包资源的绝对 URL。例如，当您构建链接到帖子评论的 API 响应，或向客户发送包含取消订阅链接的电子邮件时，`laravel::url`会使用正确的方案和主机构建完整的 URL。

您还可以生成签名 URL，以保护路由和查询参数免遭篡改，或在一段时间后自动过期。

<a name="configuration"></a>
## 配置

在 HTTP 请求期间，生成的 URL 使用请求到达时所附带的方案和主机。在请求之外，例如在[队列任务](queues.md)或[控制台命令](console.md)中，Laravel 使用`APP_URL`环境变量来代替。确保将`APP_URL`设置为生产中应用程序的公共 URL，以便从后台任务发送的链接不会指向`http://localhost`：

```ini
APP_URL=https://example.com
```

<a name="urls-for-routes"></a>
## 路由的 URL

您可以通过将应用程序的处理函数传递给`route!`（在[预导入模块](prelude.md)中可用）来生成指向任何应用程序路由的 URL。由于链接直接引用处理函数，因此如果更改路由的 URI，每个生成的 URL 都会自动更新，并且重命名或删除处理函数会产生编译时错误，而不是损坏的链接。

例如，给定注册为`route.get("/users/{user}", users::show)`的路由，您可以为用户`1`生成 URL，如下所示：

```rust
use laravel::prelude::*;

let url = route!(users::show, 1)?; // "http://example.com/users/1"
```

`route!`返回`laravel::Result`，因为处理函数可能未在路由上注册，或者可能缺少必需的参数。在处理函数中，`?`将该故障转换为[错误](errors.md)响应。当您需要函数而不是宏时，例如在通用代码内部，直接调用`url::route(handler, params)`。

在模板中，将处理函数的路径作为字符串传递，例如`{{ route("users::show", user) }}`。要了解有关在视图中生成链接的更多信息，请查看模板指南的[网址](templates.md#urls)部分。如果您想将用户重定向到处理函数的路由，请返回[`redirect!`](responses.md#redirecting-to-routes)，它接受相同的参数。

<a name="route-parameters"></a>
### 路由参数

当路由没有参数时，单独传递其处理函数。对于带有`{placeholders}`的路由，按顺序传递位置参数：

```rust
route!(home::show)?;           // "http://example.com"
route!(users::show, 1)?;       // "http://example.com/users/1"
route!(comments::show, 1, 2)?; // "http://example.com/posts/1/comments/2"
```

也可以用`key = value`按名称传递参数。命名参数可以在同一调用中混合模型、数字和字符串，并且任何与路由占位符不匹配的命名参数都会附加到 URL 的查询字符串中：

```rust
// "http://example.com/users?page=2"
route!(users::index, page = 2)?;

// "http://example.com/users/1?tab=posts"
route!(users::show, user = 1, tab = "posts")?;
```

对于不是Rust标识符的查询参数名称，请用引号引起来，例如`route!(users::index, "utm-source" = "newsletter")?`。

要省略尾随的[可选参数](routing.md#optional-parameters)，请将其省略或传递`None`。通过传递`None`，您可以将处理函数收到的`Option`个值直接转发到`route!`。对于`/archive/{year?}/{month?}`的路由：

```rust
route!(archive::show)?;                 // "http://example.com/archive"
route!(archive::show, 2026, 10)?;       // "http://example.com/archive/2026/10"
route!(archive::show, 2026, None::<u8>)?; // "http://example.com/archive/2026"
```

<a name="domain-parameters"></a>
### 域参数

当在[域组](routing.md#domain-routing)内定义路由时，`route!`从该域构建 URL 的主机。您必须始终显式传递域的参数，因为 Laravel 永远不会从当前请求中推断出它们。位置参数首先填充域占位符，然后填充路径占位符。

例如，给定`{account}.example.com`组内`/users/{user}`处的路由：

```rust
// "http://acme.example.com/users/42"
route!(users::show, "acme", 42)?;

// "http://acme.example.com/users/42"
route!(users::show, account = "acme", user = 42)?;
```

<a name="models-and-your-own-types"></a>
### 模型和您自己的类型

由于您经常会生成[模型](models.md)的链接，因此您可以将模型本身的引用作为路由参数传递。 Laravel 自动提取模型的主键、其自定义的`route_key`或路由占位符中指定的特定列（例如`{post:slug}`对应的`slug`）。

例如，此 API 处理函数返回一条帖子及其评论的 URL：

```rust
use laravel::prelude::*;
use serde_json::{Value, json};

use crate::models::Post;

pub async fn show(post: Post) -> laravel::Result<Json<Value>> {
    Ok(Json(json!({
        "title": post.title,
        // "http://example.com/posts/42/comments"
        "comments_url": route!(comments::index, &post)?,
    })))
}
```

字符串、整数、UUID 和 ULID 都可用作开箱即用的路由参数。如果您想传递自己的自定义类型（例如枚举），请实现`RouteParam`trait：

```rust
use laravel::prelude::*;
use laravel::url::RouteParam;

pub enum Category {
    Engineering,
    Design,
    Product,
}

impl RouteParam for Category {
    fn to_route_param(&self) -> String {
        match self {
            Self::Engineering => "engineering",
            Self::Design => "design",
            Self::Product => "product",
        }
        .to_owned()
    }
}

// "http://example.com/articles/engineering"
let url = route!(articles::by_category, Category::Engineering)?;
```

<a name="urls-for-paths"></a>
## 路径的 URL

有时，您需要一个不受路由处理函数支持的路径的绝对 URL，例如`public`目录中的静态文件。将路径传递给`url::to`，Laravel 会在前面添加您的应用程序的方案和主机。如果您传递完整的 URL，例如`https://laravel.com`，`url::to`将原样返回：

```rust
use laravel::url;

let url = url::to("/about"); // "http://example.com/about"
```

<a name="package-assets"></a>
### 打包资源

[包](packages.md#assets)可以提供自己的 CSS、JavaScript 和图像。要生成这些文件之一的 URL，请使用包的资源命名空间和文件的路径调用`url::vendor_asset`。 Laravel 将文件的哈希附加到查询字符串中，以便浏览器在文件发生更改时自动获取新副本：

```rust
// "http://example.com/vendor/inspire/inspire.css?id=34b6aba934cd2bfe"
let url = url::vendor_asset("inspire", "inspire.css");
```

<a name="the-current-url"></a>
## 当前网址

要在处理函数中读取传入请求的 URL，请在`Request`上调用`url`或`full_url`。要读取用户访问的最后一页，请在[会话](session.md)上调用`previous_url`：

```rust
use laravel::prelude::*;

pub async fn show(request: Request) -> laravel::Result<String> {
    let current = request.url();                       // "http://example.com/users"
    let with_query = request.full_url();               // "http://example.com/users?page=2"
    let previous = request.session()?.previous_url();  // Some("http://example.com/dashboard")

    // ...
}
```

要了解有关添加或删除查询参数构建当前页面链接的更多信息，请查看请求指南的[请求路径、主机和方法](requests.md#request-path-host-and-method)部分。

<a name="signed-urls"></a>
## 签名 URL

有些链接代表用户行事，而不要求他们登录，例如时事通讯中的取消订阅链接。由于该路由是公开访问的，因此您需要验证没有人篡改 URL 中的用户 ID 或其他参数。签名的 URL 会将加密的`signature`哈希值附加到查询字符串中，以便 Laravel 可以检测 URL 的任何部分是否已被修改。

要创建路由的签名 URL，请调用`url::signed_route`，它接受与`url::route`相同的参数：

```rust
use laravel::url;

// "http://example.com/unsubscribe/1?signature=…"
let url = url::signed_route(newsletter::unsubscribe, 1)?;
```

如果链接在一段时间后过期，例如临时发票下载，请使用`url::temporary_signed_route`。从现在开始传递一个持续时间（例如`30.minutes()`）或链接应停止工作的特定[时刻](time.md)：

```rust
use laravel::prelude::*;
use laravel::url;

let url = url::temporary_signed_route(invoices::download, 30.minutes(), 42)?;
```

Laravel 使用应用程序的`APP_KEY`对 URL 进行签名，因此如果未设置`APP_KEY`，签名将失败。签名 URL 还保留`signature`和`expires`查询参数，因此请避免将这些名称用于您自己的路由或查询参数。

<a name="validating-signed-route-requests"></a>
### 验证签名的路由请求

要拒绝没有有效签名的请求，请将`ValidateSignature`[中间件](middleware.md#assigning-middleware-to-routes)分配给您的路由文件中的路由。当签名丢失、无效或过期时，它会响应`403`：

```rust
use laravel::http::middleware::ValidateSignature;

route
    .get("/unsubscribe/{user}", newsletter::unsubscribe)
    .middleware(ValidateSignature);
```

如果您想在处理函数中手动验证签名，请在`Request`上调用`has_valid_signature`：

```rust
use laravel::prelude::*;

pub async fn unsubscribe(request: Request) -> laravel::Result<Redirect> {
    laravel::abort_unless(request.has_valid_signature(), 403)?;

    // Unsubscribe the user...

    Ok(Redirect::to("/"))
}
```

> [!WARNING]
> 签名涵盖 URL，而不是请求正文。从路由参数中读取带符号的值，或者从带有[`Query<T>`](requests.md#query-string-input)或`request.query()`的查询字符串中读取带符号的值，而不是从`Valid<T>`或`request.parse()`中读取。

一些电子邮件提供商会自动将跟踪参数（例如`utm_source`）附加到外发电子邮件中的链接，这会使签名无效。要在单个路由上允许特定查询参数，请将它们传递给`ValidateSignature::ignore(...)`：

```rust
route
    .get("/unsubscribe/{user}", newsletter::unsubscribe)
    .middleware(ValidateSignature::ignore(["utm_source", "utm_campaign"]));
```

要忽略应用程序中每个签名 URL 上的跟踪参数，请将它们列在`APP_SIGNED_URL_IGNORE`环境变量中。 `request.has_valid_signature()`也忽略这些参数：

```ini
APP_SIGNED_URL_IGNORE=utm_source,utm_campaign,fbclid
```

由于签名不包含被忽略的参数，因此任何人都可以修改它们，因此永远不要相信它们的值。

如果您的应用程序在终止 TLS 的负载均衡器后面运行，则[信任负载均衡器](middleware.md#trusting-proxies)。否则，每个请求似乎都是通过`http`到达的，并且为`https`签名的 URL 未通过签名检查。

<a name="responding-to-invalid-signed-routes"></a>
### 响应无效的签名路由

当有人打开已过期或已修改的签名链接时，Laravel 会返回通用的`403`错误页面。潜在错误是`InvalidSignature`，它区分`InvalidSignature::Expired`（已用完的临时链接）和`InvalidSignature::Incorrect`（缺少或无效签名）。

要呈现自定义响应，例如在链接过期时提供发送新链接，请在`src/app.rs`中注册错误[渲染器](errors.md#rendering-errors)：

```rust
use laravel::url::InvalidSignature;

.with_errors(|errors, _| {
    errors.render(|invalid: &InvalidSignature, _request, status| {
        if *invalid == InvalidSignature::Expired {
            return Some((status, "This link has expired. Please request a new one."));
        }

        None
    });
})
```
