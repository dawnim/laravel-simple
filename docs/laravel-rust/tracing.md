# Tracing

- [简介](#introduction)
- [导出链路追踪数据](#exporting-traces)
    - [Sentry](#sentry)
    - [采样](#sampling)
- [追踪到的内容](#whats-traced)
- [自定义 Span](#your-own-spans)
- [跨服务的跟踪](#traces-across-services)
- [另一种方式导出](#exporting-another-way)

<a name="introduction"></a>
## 简介

当页面或 API 端点速度缓慢时，跟踪会准确显示时间的去向。每个请求都会生成一个由每个数据库查询、缓存查找和传出 HTTP 请求的定时跨度组成的时间线，从而可以轻松发现瓶颈。 Laravel 使用[OpenTelemetry](https://opentelemetry.io)将跟踪导出到任何接受 OTLP 的工具，例如 Sentry 或 Grafana。

您无需手动检测应用程序即可开始使用。请求、控制台命令、队列任务、数据库查询以及[追踪到的内容](#whats-traced)中列出的所有其他内容都已经发出跨度，因此一旦启用导出器，跟踪就会立即开始流动。

<a name="exporting-traces"></a>
## 导出链路追踪数据

要导出痕迹，请将 Laravel 的`opentelemetry`功能添加到`Cargo.toml`中的`laravel-rust`：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["database-postgres", "opentelemetry"] }
```

然后在`.env`文件中配置OpenTelemetry的标准环境变量。配置端点后，Laravel 立即开始导出跟踪：

```ini
OTEL_SERVICE_NAME=storefront
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
```

要尝试本地跟踪，您可以在 Docker 中运行[Jaeger](https://www.jaegertracing.io)。它在上面的端点接受跟踪并在`http://localhost:16686`处提供其 UI：

```shell
docker run --rm -p 4318:4318 -p 16686:16686 jaegertracing/jaeger
```

这些是大多数应用程序配置的环境变量：

| 变量 | 它的作用 |
| --- | --- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | 将跟踪发送到的基础 URL。 Laravel 追加`/v1/traces`。 |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | 要将跟踪发送到的完整 URL，而不是将`/v1/traces`附加到基础 URL。 |
| `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_TRACES_HEADERS` | 要包含的请求标头，例如 API 密钥：`x-api-key=secret`。 |
| `OTEL_SERVICE_NAME` | 您的跟踪工具将跟踪分组到的服务名称。默认为`APP_NAME`。 |
| `OTEL_RESOURCE_ATTRIBUTES` | 附加服务属性，如`deployment.environment.name=production`。 |
| `OTEL_SDK_DISABLED` | 设置为`true`可禁用导出而不删除端点配置。 |

Laravel 在后台批量和导出跨度，因此传入请求永远不会等待您的跟踪工具。如果收集器无法访问，您的应用程序将继续运行并记录错误。在控制台命令退出或服务器关闭之前，Laravel 会刷新所有缓冲的范围。

<a name="sentry"></a>
### Sentry

[Sentry](https://sentry.io)接受 OTLP 上的跟踪。在项目设置中的**客户端密钥（DSN）**下找到您项目的OTLP跟踪端点和公钥，然后将它们添加到`.env`：

```ini
OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=https://o123456.ingest.us.sentry.io/api/7891011/integration/otlp/v1/traces
OTEL_EXPORTER_OTLP_TRACES_HEADERS="x-sentry-auth=sentry sentry_key=your-public-key"
```

要将错误转发给 Sentry，请查看日志记录指南的[Sentry](logging.md#sentry)部分。

<a name="sampling"></a>
### 采样

默认情况下，Laravel 会导出每个跟踪。在繁忙的生产应用程序中，导出 100% 的跟踪可能会非常昂贵，因此您可以配置采样器来保留其中的一部分：

```ini
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=0.1
```

通过这些设置，Laravel 会保留源自您服务的 10% 的痕迹。当请求继续来自另一个服务的现有跟踪时，Laravel 会遵循上游采样决策，因此跟踪永远不会分成两半。

`OTEL_TRACES_SAMPLER`接受`always_on`、`always_off`、`traceidratio`、`parentbased_always_on`（默认）、`parentbased_always_off`和`parentbased_traceidratio`。

<a name="whats-traced"></a>
## 追踪到的内容

Laravel 按照 OpenTelemetry 的语义约定命名每个范围并附加属性：

| 跨度 | 名称 |
| --- | --- |
| 每个HTTP请求，除了[健康路由](routing.md#the-health-route) | 方法和路由，如`GET /users/{user}`，用`HTTP`代替非标准方法，如`PURGE` |
| 每个[控制台命令](console.md)，除了[长时间运行的命令](console.md#long-running-commands) | 命令名称，如`reports:generate` |
| 每次尝试[队列任务](queues.md) | 任务名称 |
| 每个[计划任务](scheduling.md) | 任务的描述 |
| 每个[勾选](tasks.md#ticks) | 周期性任务的名字 |
| 每个[后台任务](tasks.md#managed-background-work)以`task::background`开头 | `background` |
| 每前进一个[工作流程运行](workflows.md#events) | `workflow`和工作流程名称，如`workflow users.onboard` |
| 每次尝试[工作流程步骤](workflows.md#steps) | `step`和步骤名称，如`step charge card` |
| 每次尝试[传出 HTTP 请求](http-client.md) | HTTP 方法，例如`GET`或`HTTP`为非标准方法 |
| 每[数据库](database.md)条查询 | SQL操作和表，如`SELECT orders`，或者无表适用时单独操作 |
| 每个[数据库事务](database.md#transactions)开始、提交或回滚 | 嵌套事务的`BEGIN`、`COMMIT`或`ROLLBACK`以及`SAVEPOINT`或`RELEASE` |
| 每[缓存](cache.md)次操作 | 操作名称，如`cache.get` |
| 每个[Redis](redis.md)命令或管道 | 命令名称，如`GET`、`PIPELINE` |
| 每[电子邮件](mail.md#tracing-and-logging)个渲染并发送 | `mail.render`或`mail.send` |
| 每[SMS](sms.md)个已发送 | `sms.send` |

当请求返回`5xx`状态、命令因错误退出、任务尝试、计划任务、勾选、后台任务、工作流运行或工作流步骤失败，或者数据库查询、缓存操作、Redis 命令、传出请求、邮件发送或 SMS 发送失败时，Laravel 将 Span 标记为失败。

当您自己的代码在某个范围内失败时，例如处理函数返回`laravel::Error::msg("the payment gateway timed out")`，该范围会显示您的错误消息，因此您的跟踪工具会告诉您失败的原因。当错误来自 Laravel 时，跨度会显示简短的摘要，因为错误消息可以引用用户的数据。例如，引用无法转换的值的 PostgreSQL 错误显示`database error 22P02`，拒绝的传出请求显示`HTTP 404`，但没有响应正文，重新发送拒绝显示`Resend rejected the email with HTTP 422`，没有重新发送消息，Laravel 无法解码或编码为 JSON 的值显示`JSON error`而不引用该值。即使您的代码为 Laravel 错误添加了上下文，摘要也会获胜。每个失败的跨度还记录`error.type`，例如`22P02`、`404`或`timeout`，因此您可以在跟踪工具中对失败进行分组。您的日志和错误报告仍然会收到完整的错误。

Span 绝不包含绑定的查询参数、Redis 命令参数、电话号码或电子邮件地址、主题和正文。 Laravel 将查询 SQL 中的每个文字替换为`?`，因此`where email = 'taylor@laravel.com'`导出为`where email = ?`。传出请求的 URL 保留其查询字符串的参数名称，但将其值替换为`REDACTED`。

当HTTP客户端重试请求时，每次尝试都是一个自己的跨度，每次重试记录`http.request.resend_count`。获得`503`然后成功的请求显示为一个失败的跨度，随后一个成功的跨度。

> [!WARNING]
> Laravel 导出请求的路径，例如`/reset-password/8f2c...`，以及写入的每个缓存键，并按原样导出您在跨度内记录的消息。不要将机密放入路径、缓存键或您自己的日志消息中。

当启用 OpenTelemetry 跟踪时，JSON 日志行还包括活动范围的`trace_id`和`span_id`，因此日志工具可以直接链接到跟踪。

<a name="your-own-spans"></a>
## 自定义 Span

Laravel 的内置 span 会显示哪个查询速度较慢，但不会显示您自己代码的哪一部分触发了它。要在跟踪中查看您自己的函数，请使用您的应用程序已经依赖的[`tracing`](https://docs.rs/tracing)包将它们包装在自定义跨度中。您的跨度将成为活动请求或命令跨度的子级，并且其中的任何查询或传出请求都将成为您的跨度的子级。

`#[tracing::instrument]`属性将整个函数包装在以其命名的跨度中。例如，此函数查找用户每周摘要电子邮件中最受欢迎的帖子：

```rust
use laravel::prelude::*;

use crate::models::{Post, User};

#[tracing::instrument(skip_all, fields(user.id = user.id))]
pub async fn popular_posts(user: &User) -> laravel::Result<Vec<Post>> {
    let posts = Post::query()
        .filter(Post::user_id.eq(user.id) & Post::votes.gt(100))
        .order_by(Post::votes.desc())
        .limit(5)
        .get()
        .await?;

    Ok(posts)
}
```

默认情况下，`#[tracing::instrument]`将每个函数参数记录为 span 属性。传递`skip_all`可以让用户的电子邮件地址等敏感字段远离您的踪迹，而`fields(user.id = user.id)`则仅记录用户的 ID。

要将单个 future 包装在跨度而不是整个函数中，请导入`tracing::Instrument`并调用`.instrument(...)`：

```rust
use tracing::Instrument;

let posts = load_posts(&user)
    .instrument(tracing::info_span!("popular_posts", user.id = user.id))
    .await?;
```

Laravel 导出跨越`debug`级及以上，因此`trace_span!`不在导出的痕迹中。您[日志](logging.md)在某个范围内处于或高于您配置的日志级别的任何消息都会作为事件附加到该范围。 Laravel 自己的日志行仅附加其 ID、计数、持续时间和名称，并且有关错误的行显示错误的摘要，就像失败的跨度一样。 `log`邮件程序和 SMS 发送程序的消息预览保留在您的本地日志中，其他库记录的行（例如 SQLx 的语句行）也会保留在您的本地日志中，这些行引用您的 SQL 及其值。

用[`task::spawn`](tasks.md#spawned-tasks)生成的后台任务会自动继承活动范围。用`tokio::spawn`生成的任务则不然，因此它的查询出现在单独的跟踪中。

<a name="traces-across-services"></a>
## 跨服务的跟踪

当一项服务调用另一项服务时，Laravel 使用 W3C 跟踪上下文标头自动传播跟踪。携带`traceparent`标头的传入请求会继续上游跟踪，每个[传出 HTTP 请求](http-client.md)发送一个`traceparent`标头，以便下游服务可以加入您的跟踪。

[队列任务](queues.md)还会继续跟踪调度它的请求或命令，即使另一台服务器上的工作进程正在处理该任务。同样，当[调度程序](scheduling.md)运行计划的控制台命令时，Laravel 会将该命令的跨度链接到计划任务下方，以便整个`schedule:run`出现在单个跟踪中。由于 Laravel 通过`TRACEPARENT`和`TRACESTATE`环境变量传递跟踪上下文，因此通过`exec`或`shell`运行的外部程序读取这些变量会自动加入相同的跟踪。

<a name="exporting-another-way"></a>
## 另一种方式导出

`OTEL_*`环境变量配置 OTLP-over-HTTP 导出器。如果您需要不同的导出器（例如来自供应商包的导出器或用于本地调试的标准输出导出器），请构建您自己的 OpenTelemetry 跟踪器提供程序。首先，使用 Laravel 使用的相同版本将 OpenTelemetry 包添加到`Cargo.toml`，以便您的提供商的类型与`tracer_provider`期望的匹配：

```toml
opentelemetry_sdk = "0.33"
opentelemetry-stdout = "0.33"
```

然后在`src/app.rs`中的`with_logging`内注册`tracer_provider`的提供商。例如，当您在本地检查跨度属性时，该提供程序将每个跨度打印到您的终端：

```rust
use laravel::prelude::*;
use opentelemetry_sdk::trace::SdkTracerProvider;

Application::configure()
    .with_logging(|logging, _| {
        let provider = SdkTracerProvider::builder()
            .with_batch_exporter(opentelemetry_stdout::SpanExporter::default())
            .build();

        logging.tracer_provider(provider);
    })
```

当注册自定义提供程序时，Laravel 使用它而不是`OTEL_*`导出程序，并在应用程序退出时干净地关闭它。由于 Laravel 在Tokio运行时启动之前安装提供程序，因此在初始化期间需要活动Tokio运行时的导出器（例如 gRPC 上的 OTLP）将会出现panic。
