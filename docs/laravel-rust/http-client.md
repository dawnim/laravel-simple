# HTTP客户端

- [简介](#introduction)
- [发送请求](#making-requests)
    - [响应](#responses)
    - [请求数据](#request-data)
    - [附加文件](#attaching-files)
    - [标头](#headers)
    - [身份认证](#authentication)
    - [基础 URL 和可重用请求](#base-urls-and-reusable-requests)
    - [网址参数](#url-parameters)
    - [超时](#timeouts)
    - [重试](#retries)
    - [错误处理](#error-handling)
- [并发请求](#concurrent-requests)
- [流式响应](#streaming-responses)
    - [服务器发送的事件](#server-sent-events)
- [配置客户端](#configuring-the-client)
    - [交通选择](#transport-options)
    - [专用客户端](#dedicated-clients)
- [日志](#logging)
- [测试](#testing)
    - [模拟响应](#faking-responses)
    - [响应序列](#response-sequences)
    - [模拟回调](#fake-callbacks)
    - [模拟流式响应](#faking-streamed-responses)
    - [检查请求](#inspecting-requests)
    - [杂散请求](#stray-requests)

<a name="introduction"></a>
## 简介

Laravel 提供了一个基于[reqwest](https://docs.rs/reqwest)构建的富有表现力的 HTTP 客户端，用于向外部 API 和 Web 服务发出传出请求。它具有合理的超时、可配置的重试和一流的错误处理功能，并允许您在测试中模拟传出响应，以便您的套件永远不会接触网络。

所有客户端功能和类型都位于`laravel::http::client`模块中。

<a name="making-requests"></a>
## 发送请求

使用`get`、`post`、`put`、`patch`、`delete`或`head`开始请求，链接任何选项，然后等待：

```rust
use laravel::http::client;

let response = client::get("https://example.com/users").await?;
```

等待发送请求并读取整个响应正文。 HTTP错误状态如`404`或`500`仍然返回`Ok(response)`； `?`仅当请求无法发送或超时时失败。要自动将非2xx状态转为错误，请参见[错误处理](#error-handling)。

您可以从处理函数、控制台命令、队列任务和监听器发送请求。在您自己生成的任务中，使用[`laravel::task::spawn`](tasks.md#spawned-tasks)而不是`tokio::spawn`，以便任务继承您应用程序的 HTTP 客户端上下文。

<a name="responses"></a>
### 响应

`Response`提供了以下方法来检查服务器的回复：

| 方法 | 退货 |
| --- | --- |
| `status()` | `StatusCode`，直接与整数（`response.status() == 404`）进行比较。 |
| `successful()` | `true`表示2xx状态码。 |
| `redirect()` | `true`表示3xx状态码。 |
| `failed()` | `true`表示4xx或5xx状态码。 |
| `client_error()`, `server_error()` | `true`分别表示4xx或5xx状态码。 |
| `header("x-name")` | 标头值为`Option<&str>`。 |
| `headers()` | 所有响应头为`&HeaderMap`。 |
| `url()` | 重定向后的最终 URL。 |
| `bytes()`, `text()` | 响应正文为`&Bytes`或`&str`。 |
| `json::<T>()` | 正文从 JSON 反序列化为`Result<T, Error>`。 |

由于请求解析时正文已被缓冲，因此`json()`和`text()`是同步的。当您只需要几个字段时，将 JSON 解码为您自己的结构或`serde_json::Value`：

```rust
use laravel::http::client;
use serde::Deserialize;

#[derive(Deserialize)]
pub struct GitHubUser {
    pub login: String,
    pub name: String,
}

let user: GitHubUser = client::get("https://api.github.com/users/taylorotwell")
    .await?
    .json()?;

let raw: serde_json::Value = client::get("https://api.github.com/users/taylorotwell")
    .await?
    .json()?;

let name = &raw["name"];
```

<a name="request-data"></a>
### 请求数据

使用`json`将任意`Serialize`值作为JSON请求体发送：

```rust
use laravel::http::client;
use serde_json::json;

client::post("https://example.com/users")
    .json(json!({ "name": "Steve", "role": "Network Administrator" }))
    .await?;
```

使用`query`附加来自键值对、`json!`对象或`Serialize`结构体的查询字符串参数（自动省略`None`字段）：

```rust
use laravel::http::client;
use serde::Serialize;
use serde_json::json;

client::get("https://example.com/users")
    .query([("name", "Taylor"), ("role", "admin")])
    .await?;

client::get("https://example.com/users")
    .query(json!({ "name": "Taylor", "page": 2 }))
    .await?;

#[derive(Serialize)]
struct Search {
    q: String,
    page: u32,
    sort: Option<String>,
}

client::get("https://example.com/search")
    .query(Search {
        q: "laravel".into(),
        page: 2,
        sort: None,
    })
    .await?;
```

由于Rust数组需要统一的元素类型，因此在混合值类型时使用`json!`或`Serialize`结构体，或者链接多个`.query(..)`调用。

使用`form`发送 URL 编码的表单主体，`body`发送具有显式内容类型的原始主体，或`body_file`直接从磁盘传输文件而不在内存中缓冲：

```rust
client::post("https://example.com/users")
    .form([("name", "Sara"), ("role", "Privacy Consultant")])
    .await?;

client::put("https://example.com/notes/1")
    .body("Remember the milk.", "text/plain")
    .await?;

client::put("https://example.com/backups/latest")
    .body_file("storage/app/backup.zip", "application/zip")
    .await?;
```

<a name="attaching-files"></a>
### 附加文件

使用`attach`发送分段文件上传，传递表单字段名称和`Attachment`。任何`form`字段都包含在附件中：

```rust
use laravel::http::client::{self, Attachment};

client::post("https://example.com/reports")
    .attach("report", Attachment::from_path("storage/app/reports/q3.pdf"))
    .form([("quarter", "Q3")])
    .await?;
```

`Attachment::from_path`从磁盘流式传输文件，根据应用程序的基本路径解析相对路径。 `Attachment::from_data(bytes, "avatar.png")`发送给定文件名下的内存字节。内容类型是根据文件名推断的，除非您使用`named`和`mime`覆盖文件名或 MIME 类型：

```rust
Attachment::from_path("storage/app/exports/1234.tmp")
    .named("export.csv")
    .mime("text/csv")
```

您还可以直接从处理函数转发传入的`UploadedFile`：

```rust
use laravel::http::{UploadedFile, client};
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct StorePhoto {
    #[validate(required, image)]
    photo: UploadedFile,
}

pub async fn store(Valid(form): Valid<StorePhoto>) -> laravel::Result<Redirect> {
    client::post("https://storage.example.com/photos")
        .attach("photo", &form.photo)
        .await?;

    Ok(Redirect::back())
}
```

在请求处理函数本身内转发上传的文件，而不是在队列任务或后台任务中，因为一旦请求完成，Laravel [清理临时上传](requests.md#keeping-uploaded-files)。

<a name="headers"></a>
### 标头

使用`header`添加单个标题或使用`headers`一次添加多个标题。设置标头会替换任何较早的同名标头：

```rust
use laravel::http::client;
use serde_json::json;

client::post("https://example.com/users")
    .headers([("x-tenant", "acme"), ("x-locale", "en")])
    .header("idempotency-key", "user-1234")
    .json(json!({ "name": "Taylor" }))
    .await?;
```

使用`accept`或`accept_json`简写设置`Accept`标题：

```rust
client::get("https://example.com/users").accept_json().await?;

client::get("https://example.com/reports/monthly")
    .accept("text/csv")
    .await?;
```

<a name="authentication"></a>
### 身份认证

您可以使用不记名令牌或 HTTP 基本身份验证来验证传出请求。要将不记名令牌附加到请求的`Authorization`标头（`Authorization: Bearer <token>`），请使用`token`方法：

```rust
use laravel::http::client;

let response = client::get("https://api.github.com/user")
    .token("your-token")
    .await?;
```

您可以使用`basic_auth`方法指定HTTP基本身份验证凭据，该方法将用户名和密码Base64编码到`Authorization: Basic`标头中：

```rust
use laravel::http::client;

let response = client::get("https://example.com/user")
    .basic_auth("taylor@laravel.com", "secret")
    .await?;
```

对于需要自定义身份验证方案或 API 密钥标头的 API，请直接使用`header`传递标头：

```rust
use laravel::http::client;

let response = client::get("https://api.example.com/events")
    .header("x-api-key", "your-api-key")
    .await?;
```

在生产应用程序中，将 API 密钥和令牌存储在[自定义配置部分](configuration.md#your-own-config-sections)中并将该部分注入到您的处理函数或服务中，从而使 API 密钥和令牌远离您的源代码：

```rust
// src/config/services.rs
use laravel::config::Section;

#[derive(Clone, Section)]
pub struct GitHub {
    #[env("GITHUB_TOKEN", required)]
    pub token: String,
}
```

```rust
use laravel::config::Section;
use laravel::http::client;

use crate::config::services::GitHub;

pub async fn show(github: Section<GitHub>) -> laravel::Result<String> {
    let response = client::get("https://api.github.com/user")
        .token(&github.token)
        .await?;

    Ok(response.text().into_owned())
}
```

Laravel 自动将`Authorization`、`Proxy-Authorization`和`Cookie`标头值标记为敏感，以便从调试输出中对它们进行编辑。

<a name="base-urls-and-reusable-requests"></a>
### 基础 URL 和可重用请求

当多处调用同一个API时，用`client::base_url`构建一个可复用的`PendingRequest`模板。配置共享标头、令牌和错误处理一次，然后使用相对路径调用`get`、`post`和其他动词方法：

```rust
use laravel::config::Section;
use laravel::http::client::{self, PendingRequest};
use laravel::prelude::*;
use serde_json::json;

use crate::config::services::GitHub;

fn github(config: &GitHub) -> PendingRequest {
    client::base_url("https://api.github.com")
        .token(&config.token)
        .accept_json()
        .ensure_successful()
}

pub async fn show(config: Section<GitHub>) -> laravel::Result<Json<serde_json::Value>> {
    let github = github(&config);

    let user: serde_json::Value = github.get("/user").await?.json()?;

    let repositories: serde_json::Value = github
        .get("/user/repos")
        .query([("per_page", 100)])
        .await?
        .json()?;

    Ok(Json(json!({ "user": user, "repositories": repositories })))
}
```

<a name="url-parameters"></a>
### 网址参数

避免将用户输入插入带有`format!`的 URL，因为像`../admin`这样的值可以改变目标路径。相反，使用`{name}`占位符并通过`url_parameters`传递值，这将每个参数百分比编码为单个路径段：

```rust
use laravel::http::client;

client::get("https://api.github.com/repos/{owner}/{repo}")
    .url_parameters([("owner", "laravel"), ("repo", "framework")])
    .await?;
```

`url_parameters`接受对或像`query`这样的`Serialize`结构。使用`{+name}`来扩展不带路径段编码的参数，例如完整的基础 URL。

<a name="timeouts"></a>
### 超时

默认情况下，请求最多等待 30 秒才能获得完整响应，并等待 10 秒才能建立连接。用`timeout`覆盖单个请求的限制：

```rust
use laravel::http::client;
use laravel::prelude::*;

client::get("https://example.com").timeout(3.seconds()).await?;
```

超时请求返回`Error::Connection`，其中`error.is_timeout()`为`true`。要更改应用程序范围内的默认设置，[配置客户端](#configuring-the-client)。

<a name="retries"></a>
### 重试

如果您希望 HTTP 客户端在发生连接错误或非 2xx 错误时自动重试请求，请使用`retry`方法。传递最大尝试次数以及尝试之间的固定延迟或`Backoff::exponential`延迟：

```rust
use laravel::http::client::{self, Backoff};
use laravel::prelude::*;
use serde_json::json;

client::post("https://example.com/webhooks")
    .json(json!({ "event": "order.shipped" }))
    .retry(3, 100.milliseconds())
    .await?;

client::get("https://example.com")
    .retry(5, Backoff::exponential(100.milliseconds())) // 100ms, 200ms, 400ms, 800ms
    .await?;
```

如果每次尝试都失败，客户端将返回最后一次尝试的错误。

当`429`或`503`响应包含`Retry-After`标头（秒或 HTTP 日期）时，Laravel 在重试之前至少等待那么长时间，前提是等待时间适合请求的[超时](#timeouts)或`total_timeout`。如果请求的延迟超出剩余预算，客户端会立即停止重试并返回错误，以便您可以处理它或重新排队工作。

由于每次尝试都使用自己的[超时](#timeouts)，因此多次重试可能会超出处理函数的延迟预算。使用`total_timeout`来限制所有尝试和退避延迟的总持续时间：

```rust
use laravel::http::client::{self, Backoff};
use laravel::prelude::*;

client::get("https://api.github.com/users/taylorotwell")
    .timeout(2.seconds())
    .retry(5, Backoff::exponential(200.milliseconds()))
    .total_timeout(5.seconds())
    .await?;
```

对于`total_timeout(5.seconds())`，即使每次尝试的时间上限为 2 秒，当还剩 3 秒时，也会获得 3 秒的`Retry-After`，而 24 小时的`Retry-After`会立即失败。

要仅重试特定错误，请将谓词传递给`retry_when`（尝试以 1 为索引）：

```rust
use laravel::http::client::{self, Error};
use laravel::prelude::*;

client::get("https://example.com")
    .retry(3, 100.milliseconds())
    .retry_when(|error, _attempt| matches!(error, Error::Connection(_)))
    .await?;
```

> [!WARNING]
> 重试会重新发送相同的 HTTP 请求。仅重试幂等操作或受幂等密钥保护的请求。

<a name="error-handling"></a>
### 错误处理

默认情况下，4xx 和 5xx 响应返回`Ok(response)`。调用`ensure_successful`将任意非2xx状态转换为`Error::Status`：

```rust
use laravel::http::client;

let user: serde_json::Value = client::get("https://api.github.com/users/taylorotwell")
    .ensure_successful()
    .await?
    .json()?;
```

您也可以在查看回复后调用`response.ensure_successful()?`。

`client::Error`将故障分为四种类型：

| 变体 | 原因 |
| --- | --- |
| `Error::Connection` | 未收到响应（无法访问主机、TLS 失败或超时）。 |
| `Error::Status` | 非 2xx 状态返回`ensure_successful`或`retry`。调用`error.response()`进行检查。 |
| `Error::Decode` | `json()`无法将主体反序列化为目标类型。 |
| `Error::Invalid` | 无法构造请求（URL 或标头无效）。 |

匹配`client::Error`来处理具体的故障情况：

```rust
use laravel::http::client::{self, Error};

let request = client::get("https://api.github.com/users/taylorotwell")
    .ensure_successful();

match request.await {
    Ok(response) => {
        // ...
    }
    Err(Error::Connection(error)) if error.is_timeout() => {
        // ...
    }
    Err(Error::Status(response)) if response.status() == 404 => {
        // ...
    }
    Err(error) => return Err(error.into()),
}
```

当通过`?`转换为`laravel::Error`并从处理函数返回时，Laravel[报告](errors.md)失败并以`500`响应，记录 URL 和响应正文的开头：

```text
the HTTP request to https://api.example.com/users returned 404 Not Found: {"message":"Not found"}
```

<a name="concurrent-requests"></a>
## 并发请求

当需要多个独立端点的响应时，通过调用`.send()`与[`task::try_join!`](tasks.md#concurrent-operations)同时发送，以获得每个请求的未来：

```rust
use laravel::http::client;
use laravel::task;

let (repository, release) = task::try_join!(
    client::get("https://api.github.com/repos/laravel/framework").send(),
    client::get("https://api.github.com/repos/laravel/framework/releases/latest").send(),
)?;
```

要绑定多个请求之间的并发，请将它们包装在带有`.buffered(limit)`的流中，这会保留输入顺序：

```rust
use laravel::http::client;
use laravel::stream::{self, StreamExt};

let responses: Vec<_> = stream::iter(["laravel", "symfony", "rust-lang"])
    .map(|org| {
        client::get("https://api.github.com/orgs/{org}")
            .url_parameters([("org", org)])
            .send()
    })
    .buffered(5)
    .collect()
    .await;
```

<a name="streaming-responses"></a>
## 流式响应

对于大量下载或流式 API（例如 AI 聊天完成），请调用`stream()`而不是等待完整正文进入内存。一旦响应标头到达，`stream()`就会解析为`StreamedResponse`。

调用`chunks()`一次遍历响应正文一大块字节：

```rust
use laravel::http::client;
use laravel::stream::TryStreamExt;

let mut chunks = client::get("https://example.com/exports/orders.csv")
    .ensure_successful()
    .stream()
    .await?
    .chunks();

while let Some(chunk) = chunks.try_next().await? {
    // Process each chunk of bytes...
}
```

您还可以将`chunks()`直接通过管道传输到[文件存储](filesystem.md#streaming-large-files)，而不在内存中缓冲下载：

```rust
use laravel::http::client;
use laravel::storage;

let response = client::get("https://example.com/exports/orders.csv")
    .ensure_successful()
    .stream()
    .await?;

storage::disk("local")?
    .write_stream("exports/orders.csv", response.chunks())
    .await?;
```

`StreamedResponse`公开与`Response`相同的`status()`、`header()`和状态助手。使用`chunks()`代表原始字节，使用`events()`代表[服务器发送的事件](#server-sent-events)，或`into_response()`将剩余部分缓冲到常规`Response`中，消耗其主体一次。

在流式传输时，请求[超时](#timeouts)适用于每个块读取而不是整个流，因此活动的长寿命流不会超时。

<a name="server-sent-events"></a>
### 服务器发送的事件

许多人工智能和实时 API 将响应流式传输为[服务器发送的事件](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)。调用`events()`会产生每个已完成的事件，暴露`data()`和`json()`。

例如，此处理函数将流式 OpenAI 完成代理为浏览器作为[`EventStream`](responses.md#event-streams)响应：

```rust
use laravel::config::Section;
use laravel::http::client;
use laravel::http::sse::EventStream;
use laravel::stream::TryStreamExt;
use serde_json::json;

use crate::config::services::OpenAi;

pub async fn chat(openai: Section<OpenAi>) -> laravel::Result<EventStream> {
    let mut events = client::post("https://api.openai.com/v1/chat/completions")
        .token(&openai.key)
        .json(json!({
            "model": "gpt-6.2-sol",
            "stream": true,
            "messages": [{ "role": "user", "content": "Write a haiku about Rust." }],
        }))
        .ensure_successful()
        .stream()
        .await?
        .events();

    Ok(EventStream::channel(async move |sender| {
        while let Some(event) = events.try_next().await? {
            if event.data() == "[DONE]" {
                break;
            }

            let delta: serde_json::Value = event.json()?;

            if let Some(content) = delta["choices"][0]["delta"]["content"].as_str() {
                sender.send(content).await?;
            }
        }

        Ok(())
    }))
}
```

<a name="configuring-the-client"></a>
## 配置客户端

`laravel::http::client`（`client::get`、`client::post`、`client::base_url`等）中的所有顶级助手都通过由您的应用程序管理的单个共享`Client`来调度请求。共享一个`Client`可以让应用程序中的请求重用池化的 TCP 和 TLS 连接、默认超时和请求钩子。

开箱即用的共享客户端使用以下默认值：

| 设置 | 默认 |
| --- | --- |
| `timeout` | 30秒 |
| `connect_timeout` | 10秒 |
| `user_agent` | `Laravel-Rust/<version>` |

要在整个应用程序中自定义这些默认值，请构造一个`Client`并将其注册到`src/app.rs`中的`.with_services`内的`app.instance`：

```rust
use laravel::http::client::Client;
use laravel::prelude::*;

Application::configure()
    .with_services(|app| {
        app.instance(
            Client::new()
                .timeout(10.seconds())
                .connect_timeout(5.seconds())
                .user_agent("Acme/1.0")
                .before_sending(|request| request.header("x-tenant", "acme"))
                .after_response(|response| {
                    tracing::debug!(status = %response.status(), "API response");
                }),
        );
    })
```

使用`app.instance`（而不是懒惰的`singleton`）注册客户端可确保在您的应用程序启动时其他服务发送 HTTP 请求时该客户端已经可用。

生命周期钩子允许您检查或转换通过客户端传递的每个传出请求和响应。 `before_sending`钩子按照在发送每个请求之前注册的顺序运行，`after_response`钩子观察每个返回的响应，包括每次重试尝试和测试中的模拟响应。

如果`before_sending`钩子只适用于特定API，请在修改请求之前检查`request.url()`：

```rust
use laravel::http::client::Client;

let client = Client::new().before_sending(|request| {
    if request
        .url()
        .is_ok_and(|url| url.host_str() == Some("api.example.com"))
    {
        request.token("secret")
    } else {
        request
    }
});
```

<a name="transport-options"></a>
### 交通选择

当您需要直接配置底层`reqwest`传输时（例如添加自定义 CA 证书、配置双向 TLS 或 HTTP 代理，或者更改重定向策略），请将闭包传递给`configure_transport`。闭包接收reqwest的`ClientBuilder`并返回配置的构建器。

从`laravel::http::client::reqwest`导入 reqwest 类型，以便您的代码始终与 Laravel 捆绑的 reqwest 版本匹配：

```rust
use laravel::http::client::{Client, reqwest};

let client = Client::new().configure_transport(|transport| {
    transport.redirect(reqwest::redirect::Policy::none())
});
```

您也可以根据个人请求调用`configure_transport`，而不是共享`Client`。这样做会为该请求创建一个隔离的连接池，而不会影响应用程序中的任何其他请求。

<a name="dedicated-clients"></a>
### 专用客户端

有时，单个第三方集成需要自己的`User-Agent`、更严格的超时、自定义 TLS 证书或您不希望应用于每个传出请求的不同重定向策略。这种情况下，你可以构造一个专用的`Client`，直接在其上调用`get`、`post`、`base_url`等请求方法。

因为每个`Client`维护自己的连接池，所以避免在每个请求处理函数中构造一个新的连接池。而是将专用的`Client`包裹在[服务](container.md)中，在`src/app.rs`中注册一次，然后在需要的地方注入：

```rust
// src/services/reports.rs
use laravel::http::client::Client;
use laravel::prelude::*;

pub struct ReportsClient {
    http: Client,
}

impl ReportsClient {
    pub fn new() -> Self {
        Self {
            http: Client::new()
                .timeout(60.seconds())
                .user_agent("Acme Reports/1.0"),
        }
    }

    pub async fn monthly(&self) -> laravel::Result<String> {
        let response = self
            .http
            .get("https://reports.example.com/monthly")
            .ensure_successful()
            .await?;

        Ok(response.text().into_owned())
    }
}
```

在`src/app.rs`中注册服务，然后在`Inject`的处理函数中解析它：

```rust
// src/app.rs
use laravel::prelude::*;

use crate::services::reports::ReportsClient;

Application::configure()
    .with_services(|app| {
        app.instance(ReportsClient::new());
    })
```

```rust
use laravel::prelude::*;

use crate::services::reports::ReportsClient;

pub async fn show(reports: Inject<ReportsClient>) -> laravel::Result<String> {
    reports.monthly().await
}
```

即使通过专用的`Client`发送请求，`client::fake()`仍然会在您的[测试](#testing)中自动拦截它们。

<a name="logging"></a>
## 日志

HTTP 客户端对于每个发出的请求都会在`laravel::http::client`目标上发出`debug`日志条目，记录方法、URL、状态和`duration_ms`（或失败原因）。按`LOG_LEVEL=info,laravel::http::client=debug`启用。凭证和查询字符串会自动从记录的 URL 和错误消息中删除，因此 API 密钥永远不会泄露。

当启用[分布式追踪](tracing.md#traces-across-services)时，每次请求尝试都会创建自己的一个范围并发送自己的 W3C`traceparent`标头，因此重试的请求每次尝试都会显示一个范围。

<a name="testing"></a>
## 测试

<a name="faking-responses"></a>
### 模拟响应

在测试中调用`client::fake()`来拦截传出请求并返回虚假响应，而无需接触网络。默认情况下，每个请求都会收到一个空的`200`响应：

```rust
use laravel::http::client;
use laravel::testing::prelude::*;

#[laravel::test]
async fn shows_a_github_profile(app: Application) {
    let http = client::fake();

    app.get("/profile").await.assert_ok();

    http.assert_sent_count(1);
}
```

在执行您的应用程序时，保持返回的假句柄处于活动状态；删除它会恢复实时网络请求。每个测试的假测试都与其应用程序隔离，因此并发测试永远不会干扰。

将 URL 模式传递给`.with(..)`以返回自定义响应。模式匹配URL中的任意位置，并支持`*`通配符，按注册顺序匹配。响应可以是状态代码、字符串、JSON 值或`client::response()`构建器：

```rust
use serde_json::json;

let http = client::fake()
    .with(
        "api.github.com/users/*",
        json!({ "login": "taylorotwell", "name": "Taylor Otwell" }),
    )
    .with(
        "api.stripe.com/*",
        client::response()
            .status(402)
            .json(json!({ "error": "card_declined" })),
    )
    .with("example.com/health", 503)
    .with("*", "Hello World");
```

用`client::failed_connection()`模拟网络故障，返回`Error::Connection`：

```rust
let http = client::fake().with("api.github.com/*", client::failed_connection());
```

模拟的请求仍然执行客户端钩子和重试逻辑，而不会在重试之间休眠。

> [!NOTE]
> `client::fake()`拦截通过`laravel::http::client`发送的请求。创建自己的内部 HTTP 客户端的第三方 SDK 会绕过此模拟。

<a name="response-sequences"></a>
### 响应序列

使用`client::sequence()`返回相同 URL 模式的不同响应序列，这对于测试重试很有用：

```rust
use laravel::http::client;
use serde_json::json;

let http = client::fake().with(
    "api.github.com/*",
    client::sequence()
        .push(client::failed_connection())
        .push(503)
        .push(json!({ "login": "taylorotwell" })),
);
```

一旦序列耗尽，进一步的请求将失败并显示`Error::Invalid`，除非您使用`when_empty`配置后备。与`push`一样，`when_empty`接受任何虚假响应值：状态代码、字符串、JSON 值、`client::response()`构建器、`client::failed_connection()`或[回调闭包](#fake-callbacks)：

```rust
let http = client::fake().with(
    "api.github.com/*",
    client::sequence().push("Hello World").when_empty(
        client::response()
            .status(404)
            .json(json!({ "error": "not_found" })),
    ),
);
```

<a name="fake-callbacks"></a>
### 模拟回调

当虚假响应取决于传入请求时，将闭包传递给`with`。闭包接收`&Request`并可能返回任何虚假响应值（状态代码、字符串、JSON 值或`client::response()`构建器）：

```rust
use laravel::http::client::{self, Request};

let http = client::fake().with("api.example.com/*", |request: &Request| {
    if request.has_header("authorization", "Bearer secret") {
        200
    } else {
        401
    }
});
```

您可以使用断言中可用的相同[`Request`方法](#inspecting-requests)来检查回调内传出请求的任何部分。

<a name="faking-streamed-responses"></a>
### 模拟流式响应

当代码调用`stream()`时，假响应体逐行到达。例如，此测试模拟了 OpenAI 服务器发送的[聊天处理函数](#server-sent-events)事件流：

```rust
use laravel::http::client;
use laravel::testing::prelude::*;

#[laravel::test]
async fn chat_replies_stream(app: Application) {
    let http = client::fake().with(
        "api.openai.com/*",
        client::response()
            .header("content-type", "text/event-stream")
            .body(concat!(
                "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n",
                "data: {\"choices\":[{\"delta\":{\"content\":\"lo!\"}}]}\n\n",
                "data: [DONE]\n\n",
            )),
    );

    app.get("/chat")
        .await
        .assert_ok()
        .assert_see("data: Hel")
        .assert_see("data: lo!");
}
```

<a name="inspecting-requests"></a>
### 检查请求

假冒记录活动期间的每个传出请求，包括重试。使用`assert_sent`来验证至少一个记录的请求与谓词匹配：

```rust
use laravel::http::Method;

http.assert_sent(|request| {
    request.method() == Method::POST
        && request.url() == "https://example.com/users"
        && request.has_header("x-tenant", "acme")
        && request.data()["name"] == "Taylor"
});

http.assert_not_sent(|request| request.url().contains("/posts"));
http.assert_sent_count(5);
http.assert_nothing_sent();
```

`Request`在`assert_sent`谓词和[模拟回调](#fake-callbacks)中公开完整的传出请求：

| 方法 | 描述 |
| --- | --- |
| `method()` | HTTP`Method`（`GET`、`POST`等） |
| `url()` | 完整解析的 URL，包括基础 URL 和查询字符串 |
| `header(name)` | 标题的文本值为`Option<&str>` |
| `has_header(name, value)` | 标头是否以给定值发送 |
| `headers()` | 所有传出标头均为`HeaderMap` |
| `body()` | 原始主体字节（`&[u8]`） |
| `data()` | 将 JSON、表单或多部分文本字段解析为`serde_json::Value` |
| `json::<T>()` | 将 JSON 正文反序列化为类型化结构 |
| `files()` | 附加多部分文件（`&[SentFile]`） |
| `has_file(name, file_name)` | 是否附加了给定字段和文件名的多部分文件 |

例如，用`has_file`检查分片上传：

```rust
http.assert_sent(|request| request.has_file("report", "q3.pdf"));
```

对于自定义断言，`sent()`返回所有记录的请求，`recorded()`返回`(Request, Response)`对：

```rust
let [(request, response)] = http.recorded().try_into().unwrap();

assert_eq!(response.status(), 500);
```

<a name="stray-requests"></a>
### 杂散请求

不匹配的请求默认收到空`200`。调用`prevent_stray_requests`可以通过`Error::Invalid`来失败任何意外请求：

```rust
use serde_json::json;

let http = client::fake()
    .with("api.github.com/*", json!({ "login": "taylorotwell" }))
    .prevent_stray_requests();
```

要允许特定的活动主机（例如本地测试服务器），同时仍然阻止所有其他杂散请求，请使用`allow_stray_requests`：

```rust
use serde_json::json;

let http = client::fake()
    .with("api.github.com/*", json!({ "login": "taylorotwell" }))
    .allow_stray_requests(["http://127.0.0.1:5000/*"]);
```
