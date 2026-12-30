# 日志

- [简介](#introduction)
- [配置](#configuration)
    - [日志级别](#log-levels)
    - [格式](#formats)
    - [渠道](#channels)
    - [频道级别和格式](#channel-levels-and-formats)
- [写入日志消息](#writing-log-messages)
    - [结构化字段](#structured-fields)
- [请求上下文](#request-context)
    - [请求 ID](#request-ids)
    - [命令、任务和计划任务](#command-context)
    - [添加上下文](#adding-context)
- [错误和panic](#errors-and-panics)
- [框架日志行](#framework-log-lines)
- [将日志发送到其他地方](#sending-logs-elsewhere)
    - [Sentry](#sentry)

<a name="introduction"></a>
## 简介

为了帮助您了解出现问题时应用程序内部发生的情况，Laravel 提供了开箱即用的结构化日志记录。您可以将日志消息写入标准错误、每日日志文件或两者，格式为纯文本或 JSON。 Laravel 自动使用生成日志条目的请求、命令或任务来标记每个日志条目，以便您可以通过繁忙的生产日志跟踪单个操作。

您可以使用[`tracing`](https://docs.rs/tracing)crate的宏来编写日志消息。因为 Laravel 构建于`tracing`之上，所以依赖树中使用`tracing`（包括包和 SQLx）的每个 crate 都会以相同的格式写入相同的通道。

<a name="configuration"></a>
## 配置

新应用程序的`.env`文件配置 Laravel 将`info`及以上消息写入标准错误。除非您启用`daily`通道，否则 Laravel 不会写入日志文件。

```ini
LOG_CHANNEL=stderr
LOG_LEVEL=info
```

Laravel 在配置日志记录时读取这些环境变量：

| 变量 | 它设置了什么 | 默认 |
| --- | --- | --- |
| `LOG_LEVEL`或`RUST_LOG` | 待写信息的[水平](#log-levels)条 | `info` |
| `LOG_FORMAT` | [格式](#formats)：`text`或`json` | `text` |
| `LOG_CHANNEL` | 写入的[渠道](#channels)，如`stderr,daily` | `stderr` |
| `LOG_DAILY_LEVEL`, `LOG_STDERR_LEVEL`, `LOG_STDOUT_LEVEL` | 一个[渠道自身水平](#channel-levels-and-formats) | `LOG_LEVEL` |
| `LOG_DAILY_DAYS` | `daily`通道保留多少天的文件，或`0`保留全部文件 | `14` |

<a name="log-levels"></a>
### 日志级别

日志级别控制 Laravel 记录哪些消息：`trace`、`debug`、`info`、`warn`或`error`。 Laravel 在配置级别及以上级别写入消息，因此`info`记录`info`、`warn`、`error`条消息。要完全禁用日志记录，请将级别设置为`off`。

您还可以使用`tracing`的过滤语法为每个模块设置不同的级别。例如，此过滤器为您的应用程序启用`debug`日志，同时将 SQLx 保持在`warn`：

```ini
LOG_LEVEL=info,app=debug,sqlx=warn
```

`RUST_LOG`接受相同的过滤语法。如果两个变量都设置了，则`RUST_LOG`优先，因此 shell 中导出的`RUST_LOG`会覆盖`.env`中的`LOG_LEVEL`。

<a name="formats"></a>
### 格式

`text`格式为每条消息写入一行人类可读的行，以便在本地开发期间在终端中轻松阅读。 `json` 格式每行写入一个 JSON 对象，当日志聚合器收集并索引您的字段时，该格式在生产中效果很好：

```ini
LOG_FORMAT=json
```

每个 JSON 日志条目都写在一行上。它以 UTC 中条目的`time`、其`level`（`trace`、`debug`、`info`、`warning`或`error`）、其`message`和其`target`（记录该条目的模块）开始。写入条目的请求、命令、计划任务、勾选、任务或工作流作为其自己的对象，例如`request`或`job`，因此日志聚合器可以查询诸如`request.path`、`job.queue`或`workflow.step`之类的路径。条目自己的字段位于`fields`下，您添加的[上下文值](#adding-context)位于`context`下。为了便于阅读，此示例采用多行格式：

```json
{
    "time": "2026-11-25T15:02:58.476885Z",
    "level": "info",
    "message": "Order shipped",
    "target": "app::orders",
    "request": {
        "id": "4bf92f…",
        "method": "POST",
        "path": "/orders/42/ship",
        "route": "/orders/{order}/ship"
    },
    "fields": {
        "order.id": 42
    }
}
```

命令、计划任务、勾选、任务或工作流程以`name`命名，例如`"job": {"name": "podcasts.process", "queue": "podcasts", …}`或`"workflow": {"name": "orders.fulfil", "run": "…", "step": "charge", "attempt": 1}`。在[Laravel Cloud](https://laravel.com/cloud)，`laravel-cloud-socket`通道将这些相同的行发送到 Cloud 的日志页面，并且请求的对象也携带 Cloud 的请求 ID 作为`cloud_request_id`。当[OpenTelemetry 跟踪](tracing.md)启用时，JSON 行还包括`trace_id`和`span_id`。

<a name="channels"></a>
### 渠道

通道控制 Laravel 写入日志的位置：

| 频道 | 目的地 |
| --- | --- |
| `stderr` | 标准错误，进程管理器和容器收集日志。默认。 |
| `stdout` | 标准输出。 |
| `daily` | 每日轮换文件在`storage/logs`，如`laravel.2026-10-04.log`。 |

如需一次写入多个通道，请在`LOG_CHANNEL`中用逗号分隔通道名称。

<a name="channel-levels-and-formats"></a>
### 频道级别和格式

默认情况下，`LOG_LEVEL`和`LOG_FORMAT`适用于每个通道。要为特定通道指定不同的最低电平，请设置`LOG_DAILY_LEVEL`、`LOG_STDERR_LEVEL`或`LOG_STDOUT_LEVEL`。

如果您想保留警告和错误的本地副本，请在`.env`文件中将`daily`添加到`LOG_CHANNEL`。此配置将`info`条及以上消息保留在标准错误上，但仅将警告和错误保存到磁盘：

```ini
LOG_CHANNEL=stderr,daily
LOG_LEVEL=info
LOG_DAILY_LEVEL=warn
```

要为频道提供自己的格式，请在`src/config/logging.rs`[配置文件](configuration.md#config-files)中配置您的频道。例如，此配置将`stderr`保留为文本，同时将日常文件写入为 JSON：

```rust
// src/config/logging.rs
use laravel::config::logging::{LogChannel, LogFormat, Logging};
use laravel::config::{self, Env};

#[config::section]
fn logging(env: &Env) -> Logging {
    Logging {
        channels: vec![
            LogChannel::stderr(),
            LogChannel::daily().level("warn").format(LogFormat::Json),
        ],
        ..Logging::from_env(env)
    }
}
```

用`mod logging;`声明`src/config/mod.rs`中的模块。代码中配置的通道替换`LOG_CHANNEL`并忽略`LOG_<CHANNEL>_LEVEL`变量，因此用`.level(...)`指定每个通道的级别，如上所示。

<a name="writing-log-messages"></a>
## 写入日志消息

您可以使用`tracing`的宏从应用程序中的任何位置写入日志消息。每个日志级别都有一个宏：

```rust
tracing::trace!("Checking the post's tags");
tracing::debug!("Looking up the user");
tracing::info!("Post published");
tracing::warn!("The mail provider is slow");
tracing::error!("The welcome email couldn't be sent");
```

每条消息都会自动包含活动请求、命令或任务的[上下文](#request-context)，因此您无需手动记录请求 ID 或路径。

<a name="structured-fields"></a>
### 结构化字段

当日志消息引用特定记录（例如帖子或用户）时，请将其 ID 作为结构化字段传递，而不是将它们插入到消息字符串中。例如，此处理函数记录用户发布的每个帖子：

```rust
use laravel::model::update;
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn publish(
    Authenticated(user): Authenticated<User>,
    mut post: Post,
) -> laravel::Result<Redirect> {
    update!(post { published_at: laravel::now() }).await?;

    tracing::info!(post.id = post.id, user.id = user.id, "Post published");

    Ok(Redirect::back())
}
```

在`text`格式中，字段出现在消息之后。在`json`格式中，每个字段都成为条目`fields`对象的键，因此您的日志聚合器可以搜索与帖子`42`相关的每个事件：

```text
INFO request{id=4bf92f… method=POST path=/posts/42/publish route=/posts/{post}/publish}: app::http::handlers::posts: Post published post.id=42 user.id=7
```

结构化字段直接接受数字、字符串和布尔值。要使用其`Display`或`Debug`实现记录其他类型，请在字段前加上`%`（代表`Display`）或`?`（代表`Debug`）。如果没有前缀，诸如`Timestamp`之类的类型将无法编译：

```rust
tracing::warn!(%user.email, ?user.email_verified_at, "The welcome email bounced");
```

<a name="request-context"></a>
## 请求上下文

由于您的应用程序同时处理许多请求，因此来自不同请求的日志行是交错的。为了帮助您跟踪单个请求，Laravel 在包含请求的`id`、`method`、`path`和`route`的`request`范围内运行每个请求。在该请求期间写入的每个日志行都会继承这些字段，无论它来自您的应用程序还是包：

```text
INFO request{id=4bf92f3577b34da6a3ce929d0e0e4736 method=GET path=/users/1 route=/users/{user}}: app::users: Looking up the user
```

当请求完成时，Laravel 还会写一个摘要行记录其[状态和持续时间](#framework-log-lines)。对于[流式响应](responses.md#streamed-responses)、下载或[事件流](responses.md#event-streams)，Laravel 在发送最后一个块后写入该行，以便持续时间涵盖整个响应。如果客户端在响应完成之前断开连接，Laravel 会将状态记录为`499`。

<a name="request-ids"></a>
### 请求 ID

每个响应都在`X-Request-Id`标头中包含其请求 ID，因此当用户报告错误时，您可以在日志中搜索该 ID。如果请求已经带着`X-Request-Id`标头到达（例如，来自负载均衡器），Laravel 会保留它。要读取处理函数内的请求 ID，请采用`RequestId`参数：

```rust
use laravel::http::RequestId;

pub async fn show(id: RequestId) -> String {
    format!("Your request was {id}")
}
```

<a name="command-context"></a>
### 命令、任务和计划任务

在 HTTP 请求之外运行的工作也会收到一个跨度。每个控制台命令都在记录命令名称的`command`范围内运行：

```text
INFO command{command=reports:generate}: app::reports: Generating the monthly report
```

[长时间运行的命令](console.md#long-running-commands)，例如`serve`、`schedule:work`和`queue:work`，不会将它们的整个生命周期包含在一个`command`跨度中。相反，它们执行的每个单独请求[计划任务](scheduling.md)或[队列任务](queues.md)都在自己的范围内运行：`scheduled_task`范围记录任务的描述，`job`范围记录任务的ID、名称、连接、队列和尝试。

<a name="adding-context"></a>
### 添加上下文

有时，请求期间写入的每个日志条目都应包含共享信息，例如多租户应用程序中的当前租户。您使用[`laravel::context::add`](context.md#adding-to-the-context)添加的任何上下文值都会自动附加到该请求中的每个后续日志条目，包括报告的错误。在`text`格式中，上下文字段出现在消息字段之后；以`json`格式，它们出现在条目的`context`对象下：

```text
INFO request{id=4bf92f… method=POST path=/posts/42/publish route=/posts/{post}/publish}: app::http::handlers::posts: Post published post.id=42 user.id=7 tenant="acme"
```

要存储上下文值而不将其写入日志，请改用[`add_hidden`](context.md#hidden-values)。

<a name="errors-and-panics"></a>
## 错误和panic

[错误处理函数](errors.md)在`error`级别记录每个`5xx`服务器故障。该条目的消息是错误自己的消息，其字段记录错误的类型、源位置和请求上下文，以及出现错误时的原因链。当处理函数发生紧急情况时，日志条目包括发生紧急情况的文件和行：

```text
ERROR request{id=… method=GET path=/reports}: laravel::errors: No such file or directory (os error 2) type="core::io::error::Error" location=src/http/handlers/reports.rs:42:31
ERROR request{id=… method=GET path=/reports}: laravel::errors: panic at src/http/handlers/reports.rs:42:9: the disk is full type="laravel::errors::panic::Panic" location=src/http/handlers/reports.rs:42:9
```

在`json`格式中，错误的类型、位置和原因位于条目的`error`对象下，而不是其`fields`下：

```json
{"time": "2026-11-25T15:02:58.476885Z", "level": "error", "message": "the report couldn't be read", "target": "laravel::errors", "error": {"type": "core::io::error::Error", "location": "src/http/handlers/reports.rs:42:31", "causes": ["No such file or directory (os error 2)"]}, "request": {"id": "4bf92f…", "method": "GET", "path": "/reports", "route": "/reports"}}
```

错误处理函数仅记录`5xx`次失败。客户端错误（例如`404`）或验证失败是预期结果，不会产生`error`日志条目。要从日志中排除特定服务器错误，[忽略它的类型](errors.md#ignoring-errors-by-type)。

<a name="framework-log-lines"></a>
## 框架日志行

Laravel 在`laravel::`目标下记录其内部活动。这些条目大多数在`debug`级别发出，因此它们在默认的`info`级别下保持安静。要检查它们，请在`LOG_LEVEL`中提高目标的等级。例如，此过滤器记录每个数据库查询和缓存操作：

```ini
LOG_LEVEL=info,laravel::cache=debug,sqlx::query=debug
```

| 目标 | 等级 | 它记录什么 |
| --- | --- | --- |
| `laravel::request` | `info`本地，`debug`否则 | 每个已完成的请求，包括`status`和`duration_ms` |
| `laravel::console` | `debug` | 每项完成[控制台命令](console.md)，其中`exit_code`和`duration_ms` |
| `laravel::queue` | `debug` | 每个处理[任务](queues.md)，包括`outcome`和`duration_ms` |
| `laravel::workflow` | `warn` | 每次失败的[工作流程](workflows.md)步尝试将重试，包括`run`、`step`和`error` |
| `laravel::http::client` | `debug` | 每个完成[传出请求](http-client.md)，包括`status`或`error`和`duration_ms` |
| `laravel::cache` | `debug` | [缓存](cache.md#logging)读取、写入或删除的每个键 |
| `laravel::redis` | `debug` | 每个[Redis](redis.md)命令，不带参数 |
| `laravel::mail` | `debug` | 由[邮寄者](mail.md#tracing-and-logging)发送的每封电子邮件 |
| `laravel::view` | `debug` | 每条渲染[视图](views.md)，其中`duration_ms` |
| `sqlx::query` | `debug` | 每个[数据库](database.md)语句（慢于一秒的语句记录在`warn`处） |

仅当`APP_ENV`为`local`时，请求行才会记录在`info`处，因此您可以在开发时在终端中观察请求。在生产中，您的托管平台的访问日志通常已经记录了每个请求，因此 Laravel 将这些行记录在`debug`处，以避免将每个请求写入两次。如果您的应用程序前面没有任何内容保留访问日志，您可以重新打开这些行：

```ini
LOG_LEVEL=info,laravel::request=debug
```

<a name="sending-logs-elsewhere"></a>
## 将日志发送到其他地方

当通道写入标准输出或本地文件时，您可能还希望将错误转发到外部跟踪器以提醒您的团队。任何与`tracing`集成的服务都可以通过`src/app.rs`中用`with_logging`注册的`tracing`层接收您的日志。自定义图层默认接收各个级别的事件，因此请附加`tracing_subscriber`至`with_filter`的过滤器。

[服务提供商](packages.md#service-providers)也可以在其`register`方法中通过`app.logging()`注册图层。要了解有关从包注册层的更多信息，请查看包开发指南的[记录](packages.md#logging)部分。如果您想导出分布式跟踪而不是日志消息，请查看[追踪指南](tracing.md)。

<a name="sentry"></a>
### Sentry

要将错误发送到[Sentry](https://sentry.io)，请将`sentry`crate（及其`tracing`功能）和`tracing-subscriber`添加到您的`Cargo.toml`。然后注册Sentry的`tracing`层错误，并在`src/app.rs`中的boot hook中初始化Sentry：

```rust
// src/app.rs
use laravel::prelude::*;
use tracing_subscriber::Layer;
use tracing_subscriber::filter::LevelFilter;

Application::configure()
    .with_logging(|logging, _| {
        logging.layer(
            sentry::integrations::tracing::layer().with_filter(LevelFilter::ERROR),
        );
    })
    .with_services(|app| {
        app.singleton(|_| async { Ok(sentry::init(sentry::ClientOptions::new())) });
    })
    .booted(|app| async move { app.resolve::<sentry::ClientInitGuard>().await.map(drop) })
```

在 boot hook 中初始化 Sentry，而不是在`main`中。 Laravel 在启动前将`.env`加载到进程环境中，因此`sentry::init`会选择那里定义的`SENTRY_DSN`。将`ClientInitGuard`存储在容器中可确保 Sentry 在应用程序退出时刷新所有待处理事件，从而防止丢弃来自短期控制台命令的错误。

由于错误处理函数会在`error`级别记录每个服务器故障，因此故障会与您自己记录的错误一起到达 Sentry。请注意，Sentry 的跟踪层不会自动包含您[添加到请求上下文](#adding-context)的值。要包含这些上下文值（或将故障转发到没有跟踪层的服务），请注册错误[记者](errors.md#reporting-errors)并使用`context::all()`读取它们。
