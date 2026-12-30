# 错误处理

- [简介](#introduction)
- [调试模式](#debug-mode)
- [返回错误](#returning-errors)
    - [定义自己的错误](#defining-your-own-errors)
    - [自身状态错误](#errors-with-their-own-status)
    - [添加上下文](#adding-context)
- [HTTP 错误](#http-errors)
    - [当条件成立时中止](#aborting-when-a-condition-holds)
    - [标头](#headers)
- [输入无效](#invalid-input)
- [失败和预期结果](#failures-and-expected-outcomes)
    - [报告和继续](#reporting-and-carrying-on)
    - [panic](#panics)
- [错误页面](#error-pages)
- [自定义错误处理函数](#customizing-the-error-handler)
    - [报告错误](#reporting-errors)
    - [按类型忽略错误](#ignoring-errors-by-type)
    - [渲染错误](#rendering-errors)
    - [调整每个错误响应](#adjusting-every-error-response)
    - [保留旧输入中的输入](#keeping-input-out-of-old-input)
    - [包中的错误](#errors-from-packages)
    - [检查错误](#inspecting-errors)
- [测试错误](#testing-errors)

<a name="introduction"></a>
## 简介

当您创建新的 Laravel 项目时，已经为您配置了错误处理。每当处理函数返回错误时，例如当请求的帖子不存在或数据库查询失败时，Laravel 会将其转换为 HTTP 响应：API 客户端的 JSON 和浏览器的错误页面。当服务器[失败](#failures-and-expected-outcomes)出现错误时，Laravel 也会记录它，以便您可以调查出了什么问题。

每当您需要自定义应用程序报告或呈现错误的方式时，请在`src/app.rs`中使用`with_errors`配置错误处理函数。

<a name="debug-mode"></a>
## 调试模式

`APP_DEBUG`环境变量控制当服务器发生故障时 Laravel 公开多少详细信息。当`APP_DEBUG=true`时，浏览器会收到一个详细的调试页面，显示错误、发生的位置、原因链和传入的请求，而 JSON 响应包括错误的类型、文件和行。

当`APP_DEBUG=false`时，Laravel 会将失败消息替换为`"Server Error"`，因此为日志写入的内部消息永远不会泄露给用户。唯一的例外是故意为具有`abort_with`的客户端引发故障，例如`laravel::abort_with(503, "We're upgrading. Back in a minute.")`，其中在 JSON 响应中包含该消息。

新应用程序在`.env`中启用调试模式以进行本地开发：

```ini
APP_DEBUG=true
```

> [!WARNING]
> 生产时请务必将`APP_DEBUG`设为`false`。调试页面向用户公开堆栈跟踪、请求数据和内部错误消息。

<a name="returning-errors"></a>
## 返回错误

可能失败的处理函数和中间件返回`laravel::Result`。使用`?`，任何实现`std::error::Error`的类型都会自动转换为`laravel::Error`，就像库中的`anyhow::Error`一样。除非错误指定了状态码，否则 Laravel 会响应`500 Internal Server Error`：

```rust
use laravel::prelude::*;

use crate::models::User;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<Json<User>> {
    let user = User::find_or_fail(id).await?;

    Ok(Json(user))
}
```

如果数据库查询失败，`find_or_fail`返回`500`错误。如果没有用户匹配给定的 ID，则返回`404`，因为`ModelNotFound`带有[`404`状态](#errors-with-their-own-status)。

当您想要返回一次性错误而不定义自定义错误类型时，请从带有`laravel::Error::msg`的消息中创建一个错误：

```rust
pub fn header_row(contents: &str) -> laravel::Result<&str> {
    let Some(header) = contents.lines().next() else {
        return Err(laravel::Error::msg("the import file has no header row"));
    };

    Ok(header)
}
```

Laravel 将此错误视为`500`[失败](#failures-and-expected-outcomes)，记录消息，同时向调试模式之外的用户显示`"Server Error"`。如果您希望将消息返回给客户端，请使用`laravel::abort_with(500, message)`。

<a name="defining-your-own-errors"></a>
### 定义自己的错误

错误类型是任何实现`std::error::Error`的结构体或枚举。新应用程序包括[这个错误](https://docs.rs/thiserror)crate，它可以为您派生实现。 `#[error("...")]`属性定义错误的消息，并可以按名称或位置插入字段：

```rust
#[derive(Debug, thiserror::Error)]
pub enum PaymentError {
    #[error("The card was declined: {reason}")]
    Declined { reason: String },

    #[error("The amount {0} is below the minimum")]
    BelowMinimum(u64),

    #[error("The receipt couldn't be saved")]
    Receipt(#[from] std::io::Error),
}
```

添加`#[from]`可以让`?`自动将内部错误转换为您的变体，因此`std::io::Error`变成`PaymentError::Receipt`并保留原来的`io::Error`作为其原因：

```rust
pub fn save_receipt(path: &str, contents: &str) -> Result<(), PaymentError> {
    std::fs::write(path, contents)?;

    Ok(())
}
```

<a name="errors-with-their-own-status"></a>
### 自身状态错误

要将 HTTP 状态代码与错误类型相关联，例如重复预订的`409 Conflict`，请派生`Status`并添加`#[status(..)]`。使用`?`从处理函数返回该错误，然后以该状态进行响应：

```rust
use laravel::errors::Status;

#[derive(Debug, thiserror::Error, Status)]
#[error("This time slot is already booked")]
#[status(409)]
pub struct BookingConflict;
```

在枚举上，您可以为每个变体赋予其自己的状态。任何没有`#[status(..)]`属性的变体默认为`500`：

```rust
use laravel::errors::Status;

#[derive(Debug, thiserror::Error, Status)]
pub enum PaymentError {
    #[error("The card was declined: {reason}")]
    #[status(402)]
    Declined { reason: String },

    #[error("The amount {0} is below the minimum")]
    #[status(422)]
    BelowMinimum(u64),

    #[error("The receipt couldn't be saved")]
    Receipt(#[from] std::io::Error),
}
```

状态可以是数字代码，例如`402`或`StatusCode`常量，例如`StatusCode::PAYMENT_REQUIRED`。

您无法根据另一个crate中定义的错误类型派生`Status`。相反，将其状态映射到`src/app.rs`中的`with_errors`内。在那里映射类型也会覆盖派生状态，例如来自包的状态：

```rust
use laravel::prelude::*;

Application::configure()
    .with_errors(|errors, _| {
        errors.status::<laravel::db::sqlx::Error>(503);
    })
```

要在返回单个错误时为其分配状态，请用`laravel::Error::new`将其包裹起来：

```rust
return Err(laravel::Error::new(409, BookingConflict));
```

<a name="adding-context"></a>
### 添加上下文

诸如`"No such file or directory"`之类的低级错误很少能解释您的应用程序在发生时正在做什么。要为日志附加上下文，请调用任意`Result`上的`context`或`with_context`。 `ErrorContext`trait包含在[预导入模块](prelude.md)中：

```rust
use laravel::prelude::*;

let license = tokio::fs::read_to_string("license.txt")
    .await
    .context("the license can't be read")?;

let post = Post::find_or_fail(id)
    .await
    .with_context(|| format!("the post `{id}` can't be loaded"))?;
```

上下文成为外部消息，原始错误成为其原因，因此您的日志显示为``the post `42` can't be loaded: no such table: posts``。该错误保留其原始类型、调用者位置和状态代码，因此带有上下文的`404`仍然是`404`，并且 JSON 日志仍然报告底层错误类型而不是`anyhow::Error`。

上下文适用于开发人员，而不是最终用户。 Laravel 记录并报告它并将其显示在[调试页面](#debug-mode)上，但在正常响应中忽略它，以便您可以安全地包含 ID 或租户名称。带有上下文的`404`仍然会响应`"Not Found"`。要自定义用户看到的消息，请自定义您的[错误页面](#error-pages)。

<a name="http-errors"></a>
## HTTP 错误

有时处理函数需要停止并直接返回HTTP状态，例如`404 Not Found`或`403 Forbidden`。 `abort!`宏使用您提供的状态代码和可选消息立即从处理函数返回。例如，如果您的`User`模型有`banned`字段，则此处理函数会隐藏被禁止用户的个人资料：

```rust
use laravel::prelude::*;

use crate::models::User;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<Json<User>> {
    let user = User::find_or_fail(id).await?;

    if user.banned {
        laravel::abort!(404);
    }

    Ok(Json(user))
}
```

状态可以是数字或`StatusCode`，可选消息接受`format!`参数：

```rust
laravel::abort!(StatusCode::FORBIDDEN);

laravel::abort!(409, "The name `{}` is taken.", user.name);
```

要将`Option::None`变成HTTP错误，请调用`or_abort`。其`OrAbort`性状包含在[预导入模块](prelude.md)中：

```rust
let user = User::find(id).await?.or_abort(404)?;
```

<a name="aborting-when-a-condition-holds"></a>
### 当条件成立时中止

您可以使用`abort_if`（条件为`true`时失败）和`abort_unless`（条件为`false`时失败）来有条件中止。例如，如果您的`Post`模型有`user_id`字段，则此处理函数仅允许帖子作者对其进行编辑：

```rust
use laravel::prelude::*;
use laravel::view::View;

use crate::models::{Post, User};

pub async fn edit(
    user: Authenticated<User>,
    Params(id): Params<i64>,
) -> laravel::Result<View> {
    let post = Post::find_or_fail(id).await?;

    laravel::abort_if(post.user_id != user.id, 403)?;

    Ok(view("posts.edit", data! { post }))
}
```

对于跨多个处理函数的可重用权限检查，[策略](authorization.md)通常比每个处理函数中的重复条件更清晰。

<a name="headers"></a>
### 标头

任何错误都可能携带响应标头，例如`429 Too Many Requests`响应中的`Retry-After`，无论错误呈现为 JSON 还是 HTML，Laravel 都会包含它们。 `abort`和`abort_with`函数构建`Error`而不立即返回它，因此您可以在返回之前附加标头：

```rust
return Err(laravel::abort(429).with_header("retry-after", "60"));
```

<a name="invalid-input"></a>
## 输入无效

验证规则在处理函数运行之前捕获大多数无效输入。当您的处理函数发现规则无法表达的问题（例如已被邀请的电子邮件地址）时，请使用`invalid!`宏返回`InvalidInput`错误，并为每个无效字段显示一条消息：

```rust
use laravel::validation::invalid;

invalid!(email => "That email is already invited.");
```

Laravel 将`InvalidInput`视为失败的[验证](validation.md#adding-errors-after-validation)。对于浏览器表单提交，Laravel 会重定向回包含错误和旧输入的表单。对于 API 请求，Laravel 响应`422 Unprocessable Content`和一个列出每个字段错误的 JSON 负载：

```json
{
    "message": "That email is already invited.",
    "errors": {
        "email": ["That email is already invited."]
    }
}
```

要了解更多关于定义验证规则和返回验证错误的信息，请查看[验证指南](validation.md)。

<a name="failures-and-expected-outcomes"></a>
## 失败和预期结果

Laravel 根据 HTTP 状态代码不同地处理错误：

- **失败**有`5xx`个服务器状态，例如`500`或`503`。 Laravel 通过记录错误并将其传递给您的[记者](#reporting-errors)来报告它们，并对用户隐藏其内部消息，除非您用`abort_with`提出错误。
- **预期结果**具有任何非`5xx`状态，通常是`4xx`客户状态，例如`404`、`403`或`422`。 Laravel 不会报告它们。 JSON 响应包含错误消息，而 HTML 错误页面显示其状态。

<a name="reporting-and-carrying-on"></a>
### 报告和继续

有时失败不应该破坏整个请求。例如，即使您想知道推荐服务已关闭，产品页面仍然可以在没有推荐的情况下呈现。当处理函数继续时，调用`laravel::report`记录并报告错误。

该处理函数获取带有[HTTP客户端](http-client.md)的推荐。如果请求失败，它会报告错误并呈现带有空列表的页面：

```rust
use laravel::http::client;
use laravel::prelude::*;
use laravel::view::View;

use crate::models::Product;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<View> {
    let product = Product::find_or_fail(id).await?;

    let recommendations = client::get(format!(
        "https://recommendations.example.com/products/{id}",
    ))
        .ensure_successful()
        .await
        .and_then(|response| response.json::<Vec<serde_json::Value>>())
        .unwrap_or_else(|error| {
            laravel::report(error);

            Vec::new()
        });

    Ok(view("products.show", data! { product, recommendations }))
}
```

`laravel::report`用请求的[上下文](logging.md#adding-context)记录错误并将其传递给您的记者。它跳过了预期的结果，因此`laravel::report(laravel::abort(404))`什么也不做。

<a name="panics"></a>
### panic

如果处理函数发生panic，Laravel 会捕获panic，[日志](logging.md#errors-and-panics)发生该事件的文件和行，并在您的应用程序继续服务其他请求时呈现`500`响应。即便如此，对于您预期的失败，请返回`Result`个错误，并为错误保留panic。

<a name="error-pages"></a>
## 错误页面

请求[想要 JSON](requests.md#content-negotiation)以及对`api`组中的路由的每个请求都会收到 JSON 格式的错误，例如`{ "message": "Not Found" }`。所有其他请求都会收到 HTML 错误页面。

在 JSON 响应中，`"message"`来自设置状态码的错误，无论是传递给`abort!`还是`abort_with`，还是在[得出`Status`](#errors-with-their-own-status)的错误类型上用`#[error("...")]`定义：

```rust
laravel::abort!(404, "That post doesn't exist.");
```

例如，返回`BookingConflict`（`409`）会产生`"This time slot is already booked"`，即使您附加了内部上下文。丢失的模型会产生`ModelNotFound`的消息，命名模型和密钥，而服务器故障会返回`"Server Error"`，除非启用了调试模式或您使用了`abort_with`。

HTML 错误页面显示状态代码和原因短语，例如`"404 Not Found"`或`"419 Page Expired"`，无论调试模式打开还是关闭。 `403`页面显示错误消息，因此[策略的否定](authorization.md#denying-with-a-message)页面可以解释访问被拒绝的原因。当调试模式打开时，服务器故障会改为呈现调试页面。

要自定义错误页面，请创建以状态代码命名的[视图](views.md)，例如`resources/views/errors/404.html`。您还可以在`errors/4xx.html`和`errors/5xx.html`处为没有专用视图的任何状态创建后备视图。每个视图接收`status`和`message`：

```html
{% extends "layouts.app" %}

{% block content %}
    <h1>{{ status }}</h1>
    <p>{{ message }}</p>
{% endblock %}
```

如果您的应用程序使用[Inertia](inertia.md)，您可能会使用前端页面组件来呈现错误。从`HandleInertiaRequests`中间件的`error_page`方法返回组件的名称。该组件收到一个持有`status`和`message`的`error`属性，以及您共享的属性。新应用程序包括您可以自定义的`Error`页面组件：

```rust
use laravel::inertia;

impl inertia::Middleware for HandleInertiaRequests {
    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }
}
```

要了解有关在错误页面上设置标题和其他元数据的更多信息，请查看标题元数据指南的[错误页面](head.md#error-pages)部分。

<a name="customizing-the-error-handler"></a>
## 自定义错误处理函数

要自定义应用程序报告和呈现错误的方式，请在`src/app.rs`中调用`with_errors`。它的闭包接收`Errors`构建器和应用程序的配置，因此您可以在配置错误跟踪器的密钥时有条件地注册报告器：

```rust
use laravel::prelude::*;

Application::configure()
    .with_errors(|errors, config| {
        // ...
    })
```

<a name="reporting-errors"></a>
### 报告错误

Laravel 自动记录每个服务器故障。要将特定类型的故障发送到外部服务，请在`with_errors`内注册该类型的报告器：

```rust
errors.report(|error: &PaymentError| {
    // Send the error to your error tracker...
});
```

要报告所有故障（无论其类型如何），请使用`report_all`。它的关闭会收到`laravel::Error`，您可以[检查](#inspecting-errors)：

```rust
errors.report_all(|error| {
    // Send every failure to your error tracker...
});
```

如果您的错误跟踪器与`tracing`集成，例如 Sentry，则不需要自定义报告器。 Laravel 在`error`级别记录每个故障，因此[添加跟踪器的跟踪层](logging.md#sentry)会自动捕获它们。

<a name="ignoring-errors-by-type"></a>
### 按类型忽略错误

为了防止日志和报告器出现预期的故障，请使用`dont_report`忽略它们的类型。例如，已经重试失败的合作伙伴 API 调用的应用程序可能会忽略[HTTP客户端](http-client.md)错误：

```rust
use laravel::http::client;

errors.dont_report::<client::Error>();
```

忽略的错误仍然照常呈现响应。

<a name="rendering-errors"></a>
### 渲染错误

要以自己的方式渲染特定错误类型，请使用`render`注册渲染器。你的闭包接收错误、请求和错误的状态代码，并返回`Option<Response>`。返回`None`会退回到 Laravel 的默认渲染。

Laravel 会发送渲染器返回的任何响应，因此请包含状态代码，否则响应将为`200 OK`。当您的渲染器同时为 API 客户端和浏览器提供服务时，请检查`request.wants_json()`。例如，此渲染器为 API 客户端返回 JSON 格式的拒绝原因，并为浏览器渲染[Inertia页](inertia.md#rendering-an-error-as-a-page)：

```rust
use laravel::inertia::props;
use serde_json::json;

errors.render(|error: &PaymentError, request, status| {
    let PaymentError::Declined { reason } = error else {
        return None;
    };

    if request.wants_json() {
        let body = json!({
            "message": error.to_string(),
            "reason": reason,
        });

        return Some((status, Json(body)).into_response());
    }

    let page = request
        .inertia()?
        .render("Billing/CardDeclined", props! { reason => reason });

    Some((status, page).into_response())
});
```

<a name="adjusting-every-error-response"></a>
### 调整每个错误响应

要修改每个渲染的错误响应，请使用`respond`注册回调。它接收渲染的`Response`、错误和请求，并返回要发送的响应。例如，此响应程序可防止浏览器和代理缓存错误页面：

```rust
errors.respond(|response, _error, _request| {
    response.with_header("cache-control", "no-store")
});
```

如果您的应用程序使用Inertia，您还可以使用`respond`在发生`419`页面过期错误时将用户重定向回其表单并显示一条消息。要了解更多信息，请查看[页面过期](inertia.md#expired-pages)中的Inertia指南部分。

<a name="keeping-input-out-of-old-input"></a>
### 保留旧输入中的输入

当无效表单重定向回来时，Laravel 将提交的字段闪现到会话中为[旧输入](validation.md#errors-and-old-input)。 Laravel 从不闪烁`password`、`password_confirmation`或`current_password`。要排除其他敏感字段，请用`dont_flash`列出它们，对嵌套字段使用“点”表示法：

```rust
errors.dont_flash(["ssn", "card.number", "card.cvc"]);
```

<a name="errors-from-packages"></a>
### 包中的错误

包通过其服务提供商的`register`方法中的`app.errors()`配置自己的错误，使用与`with_errors`相同的`Errors`构建器。您的应用程序的`with_errors`在每个服务提供者之后运行，因此您的状态映射会覆盖相同错误类型的包的映射，并且您的渲染器首先运行（返回`None`回退到包的渲染器）。要了解有关在包中注册错误的更多信息，请查看包开发指南的[错误](packages.md#errors)部分。

<a name="inspecting-errors"></a>
### 检查错误

在记者、响应者和测试中，您可以使用以下方法检查`laravel::Error`：

| 方法 | 退货 |
| --- | --- |
| `status()` | 其状态码，如`StatusCode::PAYMENT_REQUIRED`。 |
| `is::<PaymentError>()` | 是否是`PaymentError`。 |
| `downcast_ref::<PaymentError>()` | 如果底层错误属于`PaymentError`类型，这里就是该错误。 |
| `chain()` | 它的上下文消息，后面是错误及其原因。 |
| `location()` | 创建的位置，如`src/http/handlers/orders.rs:42:31`。 |

<a name="testing-errors"></a>
## 测试错误

在[HTTP 测试](testing.md)中，每个响应都会保留其呈现的错误，因此您可以直接对错误类型进行断言，而不是匹配 HTML 文本。使用`assert_error`检查渲染的错误类型，`assert_reported`和`assert_not_reported`检查是否报告了特定的错误类型（包括通过`laravel::report`），使用`assert_nothing_reported`验证根本没有报告任何故障：

```rust
use laravel::http::client;
use laravel::model::create;
use laravel::testing::prelude::*;

use crate::models::Product;

#[laravel::test]
async fn a_declined_card_is_a_payment_error(app: Application) {
    app.post("/checkout")
        .await
        .assert_payment_required()
        .assert_error::<PaymentError>()
        .assert_nothing_reported();
}

#[laravel::test]
async fn products_show_without_recommendations(app: Application) -> laravel::Result<()> {
    let product = create!(Product { name: "Desk lamp" }).await?;

    let _http = client::fake()
        .with("recommendations.example.com/*", client::failed_connection());

    app.get(format!("/products/{}", product.id))
        .await
        .assert_ok()
        .assert_reported::<client::Error>();

    Ok(())
}
```
