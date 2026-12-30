# 链路追踪

- [简介](#introduction)
- [导出链路追踪数据](#exporting-traces)
    - [Sentry](#sentry)
    - [采样](#sampling)
- [追踪到的内容](#whats-traced)
    - [Span 导出的数据](#what-spans-export)
- [自定义 Span](#your-own-spans)
- [跨服务的跟踪](#traces-across-services)
- [另一种方式导出](#exporting-another-way)

<a name="introduction"></a>
## 简介

页面或 API 响应缓慢时，链路追踪可以显示每一步的耗时。每个请求都有一条时间线，其中的 Span 分别记录数据库查询、缓存操作和对外 HTTP 请求的持续时间，方便找出最慢的一步。Laravel 通过[OpenTelemetry](https://opentelemetry.io)导出追踪数据，可发送至 Sentry、Grafana 等支持 OTLP 的工具。

您无需手动检测应用程序即可开始使用。请求、控制台命令、队列任务、数据库查询以及[追踪到的内容](#whats-traced)中列出的所有其他内容都已经记录跨度，因此一旦您设置了导出器的端点，您的跟踪就开始到达您的跟踪工具。

<a name="exporting-traces"></a>
## 导出链路追踪数据

要导出跟踪，请在`.env`文件中配置 OpenTelemetry 的标准环境变量。配置端点后，Laravel 立即开始导出跟踪：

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

Laravel 在后台批处理和导出跨度，因此传入请求永远不会等待您的跟踪工具。如果该工具无法访问，您的应用程序将继续运行并记录警告。在控制台命令退出或服务器关闭之前，Laravel 会导出所有仍在等待的 Span。在配置端点之前，Laravel 根本不会记录跨度，因此跟踪不会给您的应用程序带来任何成本。

<a name="sentry"></a>
### Sentry

[Sentry](https://sentry.io)接受 OTLP 上的跟踪。在项目设置中的**客户端密钥 (DSN)**  下找到项目的 OTLP 跟踪端点和公钥，然后将它们添加到您的`.env`文件中：

```ini
OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=https://o123456.ingest.us.sentry.io/api/7891011/integration/otlp/v1/traces
OTEL_EXPORTER_OTLP_TRACES_HEADERS="x-sentry-auth=sentry sentry_key=your-public-key"
```

要将错误转发给 Sentry，请查看日志记录指南的[Sentry](logging.md#sentry)部分。

<a name="sampling"></a>
### 采样

默认情况下，Laravel 会导出每个跟踪。在繁忙的生产应用程序中，导出每个跟踪的成本可能会很高，因此您可以配置采样器以保留其中的一部分：

```ini
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=0.1
```

通过这些设置，Laravel 会保留源自您服务的 10% 的痕迹。当请求继续来自另一个服务的现有跟踪时，Laravel 会遵循该服务的采样决策，因此跟踪永远不会分成两半。

<a name="whats-traced"></a>
## 追踪到的内容

Laravel 按照 OpenTelemetry 的语义约定命名每个范围并附加属性：

| 跨度 | 名称 |
| --- | --- |
| 每个HTTP请求，除了[健康路由](routing.md#the-health-route) | 方法和路由，例如`GET /users/{user}`或`HTTP`以及标准方法之外的方法的路由 |
| 每个[控制台命令](console.md)，除了[长时间运行的命令](console.md#long-running-commands) | 命令名称，如`reports:generate` |
| 每次尝试[队列任务](queues.md) | 任务名称 |
| 每个[计划任务](scheduling.md) | 任务名称 |
| 每个[勾选](tasks.md#ticks) | 周期性任务的名字 |
| 每个[后台任务](tasks.md#background-work)以`r.Background`或`laravel.Background`开头 | `background` |
| 每前进一个[工作流程运行](workflows.md#how-a-run-advances) | `workflow`和工作流程名称，如`workflow orders.checkout` |
| 每次尝试[工作流程步骤](workflows.md#steps) | `step`和步骤名称，如`step charge card` |
| 每次尝试[传出 HTTP 请求](http-client.md) | HTTP 方法，例如`GET`或`HTTP` |
| 每[数据库](database.md)条查询 | SQL操作和表，如`SELECT orders`，或者无表适用时单独操作 |
| 每个[数据库事务](database.md#transactions)开始、提交或回滚 | `BEGIN`、`COMMIT`或`ROLLBACK` |
| 每[缓存](cache.md)次操作 | 操作名称，如`cache.get` |
| 每个[Redis](redis.md)命令、管道或事务 | 命令名称，如`GET`、`PIPELINE`、`MULTI` |
| 每[电子邮件](mail.md#tracing-and-logging)个渲染并发送 | `mail.render`或`mail.send` |
| 每[短信](sms.md)个已发送 | `sms.send` |

当请求返回`5xx`状态，命令因错误退出，任务尝试，计划任务，勾选，后台任务，工作流运行或工作流步骤失败，数据库查询，缓存操作，Redis命令，电子邮件发送或短信发送失败，或者传出请求获得`4xx`或`5xx`响应或根本没有响应时，Laravel将跨度标记为失败。其值未解码为您要求的类型的缓存读取也会失败。

当重试发出请求时，每次尝试都是一个自己的跨度，并且每次都发送自己的`traceparent`。例如，重试时获得`503`和`200`的请求显示为失败的`GET`跨度，然后是成功的跨度，第二个将`http.request.resend_count`记录为`1`。

<a name="what-spans-export"></a>
### Span 导出的数据

痕迹通常会离开您的基础设施以供托管工具使用，因此 Laravel 不会让您的用户数据接触到这些痕迹。 Span 永远不会包含绑定的查询参数、Redis 命令参数、缓存值、电子邮件地址、主题和正文、电话号码和 SMS 消息文本或传出请求响应的正文：

- 查询的`db.query.text`是其 SQL，每个文字都替换为`?`，因此`where email = 'taylor@laravel.com'`导出为`where email = ?`。诸如`$1`之类的占位符将保留您所写的内容。
- 出站请求的 `url.full` 会省略用户名和密码，并将每个查询参数的值替换为 `REDACTED`，例如 `?token=abc` 导出为 `?token=REDACTED`。使用 [`httpclient.RedactURL`](http-client.md#authentication) 的请求只保留协议和主机，包括 Slack Webhook 和交互回复。
- 当 Laravel 自己的操作之一失败时，跨度会将失败类型记录为`error.type`和一个不包含任何数据的简短描述，例如`database error 22P02`表示 PostgreSQL 无法转换的值，`redis error WRONGTYPE`，`HTTP 404`，`timeout`，`cache decode failed`或`Resend rejected the email with HTTP 422`。相同的描述会替换请求、命令或任务跨度上的错误消息，这些请求、命令或任务跨度的错误包含这些故障之一，例如您返回为`fmt.Errorf("charge: %w", err)`的错误。
- JSON错误，可以引用它无法处理的值，记录为`JSON error`，将`error.type`设置为`json`。其中包括有效负载不再解码的队列任务、无法编码的 JSON 响应以及您自己的代码包装的任何`encoding/json`错误。
- 您自己的代码中的任何其他错误都会保留其消息，例如`the payment gateway timed out`，并将`error.type`设置为`_OTHER`，因为您编写了该消息。

完整的错误仍然会到达您的日志和[错误报告](errors.md#reporting-errors)，因此您可以准确地看到那里出了什么问题。

Laravel 自己的日志行仅导出 ID、计数、持续时间、状态、名称和错误作为跨事件的简短描述，并且日志邮件和 SMS 传输的每条消息的预览单独保留在您的日志中。第三方包通过`slog`记录的行也会保留在您的日志中，因为 Laravel 无法分辨它们引用的内容。您自己记录的行会在编写时导出，URL 路径、路由参数和缓存键也是如此，因此请保密。

当查询返回行（例如使用`QueryContext`）时，其跨度保持打开状态，直到行关闭，因此跨度涵盖了读取它们所花费的时间。 Redis Spans 还记录服务器的地址、端口和数据库编号，以便您可以判断哪台服务器运行的命令速度较慢。

当启用 OpenTelemetry 跟踪时，JSON 日志行还包括活动范围的`trace_id`和`span_id`，因此日志工具可以直接链接到跟踪。

Laravel 通过您传递的`context.Context`找到当前范围，因此只有当您使用请求、命令、任务或[你自己的跨度](#your-own-spans)的上下文调用查询、缓存操作或传出请求时，才会在跟踪中出现。将您的命令或任务收到的`r`或`ctx`传递给执行该任务的代码。新的`context.Background()`既不携带跨度也不携带您的应用程序，因此它的查询不存在任何痕迹。

<a name="your-own-spans"></a>
## 自定义 Span

Laravel 的内置 span 会显示哪个查询速度较慢，但不会显示您自己代码的哪一部分触发了它。要在跟踪中查看您自己的函数，请使用`tracing.Start`将它们包装在自定义跨度中。您的跨度将成为活动请求或命令跨度的子级，并且您使用上下文`tracing.Start`返回运行的任何查询或传出请求将成为您的跨度的子级。

例如，此函数查找用户每周摘要电子邮件中最受欢迎的帖子：

```go
package digest

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/models"
)

func PopularPosts(ctx context.Context, user models.User) ([]models.Post, error) {
	ctx, span := tracing.Start(ctx, "PopularPosts", "user.id", user.ID)
	defer span.End()

	return model.Query[models.Post]().
		WhereEq("user_id", user.ID).
		WhereGt("votes", 100).
		OrderByDesc("votes").
		Limit(5).
		Get(ctx)
}
```

一个span只记录你传递给`tracing.Start`的属性。您可以传递键值对，如`slog`（`"user.id", user.ID`）、`slog.Attr`值或OpenTelemetry`attribute.KeyValue`值。此跨度记录用户的 ID，而用户的电子邮件地址等敏感字段不会被您跟踪。返回的`tracing.Span`是OpenTelemetry的`trace.Span`的别名，因此您可以使用`span.SetAttributes`在工作进行时添加属性，或者使用`span.SetStatus(codes.Error, err.Error())`将跨度标记为失败。

您在某个范围的上下文中[日志](logging.md)处于或高于您配置的日志级别的任何消息都会作为事件附加到该范围。您以[`task`套餐](tasks.md)运行的工作，以及以`r.Background`或`laravel.Background`开始的[背景工作](context.md#background-work)，将保留在开始它的范围内。

[长时间运行的命令](console.md#long-running-commands) 没有自己的跨度，因此 Laravel 不会跟踪它的查询。在长时间运行的命令中，`tracing.Start`开始一个新的跟踪而不是子跨度，因此您可以为每次工作开始一个跨度。例如，如果您的`feeds:watch`命令每五分钟刷新一次提要，则它在每次传递时调用的函数可能会启动一个跨度，然后每次刷新都会显示为自己的跟踪：

```go
func refresh(ctx context.Context) error {
	ctx, span := tracing.Start(ctx, "feeds:refresh")
	defer span.End()

	return refreshFeeds(ctx)
}
```

在此示例中，`refreshFeeds`代表您的应用程序自己的代码，用于获取每个提要并存储其新帖子。

<a name="traces-across-services"></a>
## 跨服务的跟踪

当一项服务调用另一项服务时，Laravel 使用 W3C 跟踪上下文标头自动传播跟踪。携带`traceparent`标头的传入请求会继续上游跟踪，每个[传出 HTTP 请求](http-client.md)发送一个`traceparent`标头，以便下游服务可以加入您的跟踪。

应用直接接收公网流量时，客户端可以指定追踪 ID 并影响 Laravel 的采样。要忽略传入的 `traceparent` 和 `tracestate` 请求头，可在 `bootstrap/app.go` 的 `Configure` 回调中设置 `IgnoreIncomingTraces`。

```go
Configure: func(cfg *config.Config, _ *config.Env) {
	cfg.Tracing.IgnoreIncomingTraces = true
},
```

如果请求上下文已有跨度，Laravel 会继续使用它，否则会开始一次新的追踪。出站请求会延续该追踪。

[队列任务](queues.md)还会继续跟踪调度它的请求或命令，即使另一台服务器上的工作人员正在处理该任务。 [链条](queues.md#job-chains)中的每个任务都会延续之前任务的踪迹。同样，当[调度程序](scheduling.md)运行计划的控制台命令时，Laravel 会将该命令的跨度链接到计划任务下方，以便整个`schedule:run`出现在单个跟踪中。因为`schedule:work`是一个长时间运行的命令，没有自己的跨度，所以它执行的每个任务都会启动自己的跟踪，并在其下方链接该任务的命令。 Laravel 通过`TRACEPARENT`和`TRACESTATE`环境变量传递跟踪上下文，因此读取这些变量的外部程序或 shell 命令会自动加入相同的跟踪。

<a name="exporting-another-way"></a>
## 另一种方式导出

`OTEL_*`环境变量配置 OTLP-over-HTTP 导出器。如果您需要不同的导出器，例如来自跟踪供应商的 Go 模块的导出器或用于本地调试的 stdout 导出器，请构建您自己的 OpenTelemetry 跟踪器提供程序。首先，将 OpenTelemetry 的 SDK 和导出器添加到您的模块中：

```shell
go get go.opentelemetry.io/otel/sdk go.opentelemetry.io/otel/exporters/stdout/stdouttrace
```

然后将您的提供商设置为`main.go`中的`TracerProvider`选项。例如，当您在本地检查跨度属性时，该提供程序将每个跨度打印到您的终端：

```go
package main

import (
	"log"

	laravel "go.laravel.com"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"app/bootstrap"
)

func main() {
	options := bootstrap.Options()

	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		log.Fatal(err)
	}
	options.TracerProvider = sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter))

	laravel.Run(options)
}
```

当你设置一个提供者时，Laravel 使用它而不是`OTEL_*`导出器，并在你的应用程序退出时干净地关闭它。将提供程序设置为`main.go`而不是`bootstrap/app.go`可以防止您的测试打印跨度。

因为`main`在 Laravel 读取`.env`之前构建您的提供程序，所以 OpenTelemetry 的 SDK 仅从进程的环境中读取`OTEL_SERVICE_NAME`和`OTEL_TRACES_SAMPLER`等变量，而不是从`.env`文件中读取变量。要在代码中命名您的服务，请通过`sdktrace.WithResource`向提供者传递资源。
