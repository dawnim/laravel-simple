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

为了帮助您了解出现问题时应用程序内部发生的情况，Laravel 提供了开箱即用的结构化日志记录。您可以将日志消息写入标准错误、每日日志文件或两者，格式为纯文本或 JSON。 Laravel 自动用写入日志的请求、命令或任务标记每个日志行，因此您可以通过繁忙的生产日志跟踪单个操作。

您可以使用 Go 的结构化记录器`log/slog`来写入日志消息。当您的应用程序启动时，Laravel 会将其记录器设置为默认的`slog`记录器，因此您使用的每个使用`slog`记录的包都会以相同的格式写入相同的通道。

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
| `LOG_LEVEL` | 要写入的消息的[水平](#log-levels)，以及可选的每个包覆盖，例如`info,sms=debug` | `info` |
| `LOG_FORMAT` | [格式](#formats)：`text`或`json` | `text` |
| `LOG_CHANNEL` | 写入的[渠道](#channels)，如`stderr,daily` | `stderr` |
| `LOG_DAILY_LEVEL`, `LOG_STDERR_LEVEL`, `LOG_STDOUT_LEVEL` | 一个[渠道自身水平](#channel-levels-and-formats) | `LOG_LEVEL` |
| `LOG_DAILY_FORMAT`, `LOG_STDERR_FORMAT`, `LOG_STDOUT_FORMAT` | 一个[频道自己的格式](#channel-levels-and-formats) | `LOG_FORMAT` |
| `LOG_DAILY_DAYS` | `daily`通道保留多少天的文件，或`0`保留全部文件 | `14` |

<a name="log-levels"></a>
### 日志级别

日志级别控制 Laravel 记录哪些消息：`debug`、`info`、`warning`或`error`。 Laravel 在配置级别及以上级别写入消息，因此`info`记录`info`、`warning`、`error`条消息，并丢弃`debug`条消息。

该级别适用于您自己的消息和 Laravel 的类似消息。例如，设置`LOG_LEVEL=debug`还会显示您的应用程序运行的每个数据库查询，以及 Laravel 在`debug`级别编写的其他[框架日志行](#framework-log-lines)。

您还可以通过将逗号分隔的`package=level`条目附加到`LOG_LEVEL`来为特定包设置不同的级别。每个包名称与完整导入路径或其尾随路径段匹配。例如，此设置将大多数日志保留在`info`，为`app/orders`启用`debug`条日志，并将`sms`提升到`warning`：

```ini
LOG_LEVEL=info,app/orders=debug,sms=warning
```

<a name="formats"></a>
### 格式

`text`格式将每条消息写成一行`key=value`对，以便在本地开发期间在终端中轻松读取。 `json` 格式每行写入一个 JSON 对象，当日志服务收集并索引您的字段时，这种格式在生产中效果很好：

```ini
LOG_FORMAT=json
```

每个 JSON 行都以 UTC 格式的消息的`time`、小写的`level`（`debug`、`info`、`warning`或`error`）及其`message`开头，后面是记录的结构化字段以及任何活动请求、命令、任务或任务标签。您[添加到上下文](#adding-context)和`log.With`的值出现在`context`下。例如，在请求期间记录订单的处理函数将此 JSON 对象写入一行（为了便于阅读，此处格式化为多行）：

```json
{
    "time": "2026-11-10T03:53:15.478213Z",
    "level": "info",
    "message": "Order placed.",
    "order": 1042,
    "total": 4999,
    "request_id": "ab42b08da41e7b2ddd21a1bf552b06d7",
    "context": {
        "tenant": "acme"
    }
}
```

在[Laravel Cloud](https://laravel.com/cloud)上，`laravel-cloud-socket`通道将这些相同的 JSON 行发送到 Cloud 的日志页面。当启用[链路追踪](tracing.md)并且跨度处于活动状态时，JSON 行还包括`trace_id`和`span_id`，因此您可以在日志和跟踪之间跳转。

<a name="channels"></a>
### 渠道

通道控制 Laravel 写入日志的位置：

| 频道 | 目的地 |
| --- | --- |
| `stderr` | 标准错误，进程管理器和容器收集日志。默认。 |
| `stdout` | 标准输出。 |
| `daily` | `storage/logs`中每一天的一个文件，如`laravel-2026-11-12.log`。 |

如需一次写入多个通道，请在`LOG_CHANNEL`中用逗号分隔通道名称。

<a name="channel-levels-and-formats"></a>
### 频道级别和格式

默认情况下，`LOG_LEVEL`和`LOG_FORMAT`适用于每个通道。要为特定通道指定不同的最低电平，请设置`LOG_DAILY_LEVEL`、`LOG_STDERR_LEVEL`或`LOG_STDOUT_LEVEL`。

如果您想保留警告和错误的本地副本，请在`.env`文件中将`daily`添加到`LOG_CHANNEL`。此配置将`info`条及以上消息保留在标准错误上，但仅将警告和错误保存到磁盘：

```ini
LOG_CHANNEL=stderr,daily
LOG_LEVEL=info
LOG_DAILY_LEVEL=warning
```

要赋予通道自己的格式，请设置`LOG_DAILY_FORMAT`、`LOG_STDERR_FORMAT`或`LOG_STDOUT_FORMAT`。例如，此配置将`stderr`保留为文本，同时将日常文件写入为 JSON：

```ini
LOG_CHANNEL=stderr,daily
LOG_FORMAT=text
LOG_DAILY_FORMAT=json
```

<a name="writing-log-messages"></a>
## 写入日志消息

您可以使用`log/slog`中的功能从应用程序中的任何位置写入日志消息。每个日志级别都有一个函数：

```go
slog.DebugContext(ctx, "Looking up the user.")
slog.InfoContext(ctx, "Order placed.")
slog.WarnContext(ctx, "The mail provider is slow.")
slog.ErrorContext(ctx, "The welcome email couldn't be sent.")
```

将请求`r`作为处理函数中的上下文传递，并且您的代码在其他地方接收`ctx`。然后，每条消息都会自动包含活动请求、命令或任务的[上下文](#request-context)，因此您无需手动记录请求 ID。没有上下文记录的消息（例如使用`slog.Info`）不会携带它，因此请始终使用名称以`Context`结尾的函数。

<a name="structured-fields"></a>
### 结构化字段

当日志消息引用特定记录（例如订单或用户）时，请将其详细信息作为结构化字段传递，而不是将其格式化为消息文本。文本永不改变的消息是您可以搜索和计数的消息。每个字段都是一个键及其值。例如，此处理函数记录客户下的每个订单：

```go
package orders

import (
	"log/slog"

	"go.laravel.com/web"

	"app/store"
)

func Store(r *web.Request) *web.Response {
	var form struct {
		Product int `json:"product"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	order, err := store.PlaceOrder(r, form.Product)
	if err != nil {
		return web.Fail(err)
	}

	slog.InfoContext(r, "Order placed.", "order", order.ID, "total", order.Total)

	return web.Created(order)
}
```

在`text`格式中，字段出现在消息之后。在`json`格式中，每个字段都成为一个 JSON 键，因此您的日志服务可以搜索与订单`1042`相关的每一行：

```text
time=2026-11-10T03:53:15.478Z level=INFO msg="Order placed." order=1042 total=4999 request_id=ab42b08da41e7b2ddd21a1bf552b06d7
```

要将多个字段嵌套在一个键下，例如客户 ID 和电子邮件地址，请使用`slog.Group`。在`text`格式中，组的名称作为其每个键的前缀，如`customer.id=7`所示：

```go
slog.InfoContext(r, "Order placed.",
	"order", order.ID,
	slog.Group("customer", "id", order.UserID, "email", order.Email),
)
```

<a name="request-context"></a>
## 请求上下文

由于您的应用程序同时处理许多请求，因此来自不同请求的日志行是交错的。为了帮助您跟踪单个请求，Laravel 为每个请求提供一个 ID，并将其作为`request_id`添加到使用请求上下文记录的每条消息中，无论该消息来自您的应用程序还是包：

```text
time=2026-11-10T03:53:15.478Z level=INFO msg="Looking up the user." request_id=4bf92f3577b34da6a3ce929d0e0e4736
```

当请求完成时，Laravel 还会写入一行记录其[状态和持续时间](#framework-log-lines)。

<a name="request-ids"></a>
### 请求 ID

每个响应都在`X-Request-Id`标头中包含其请求 ID，因此当用户报告错误时，您可以在日志中搜索该 ID。如果请求已经带着`X-Request-Id`标头到达（例如，来自负载均衡器），Laravel 会保留它。要读取处理函数内的请求ID，请调用`r.ID()`：

```go
func Show(r *web.Request) *web.Response {
	return web.Text("Your request was " + r.ID())
}
```

在仅接收上下文的代码中，例如您的处理函数调用的服务，请改用`web.RequestID(ctx)`。

<a name="command-context"></a>
### 命令、任务和计划任务

在 HTTP 请求之外运行的工作也会被标记。使用[控制台命令的](console.md)上下文记录的每一行都会记录命令的名称：

```text
time=2026-11-10T04:00:00.112Z level=INFO msg="Generating the monthly report." command=reports:generate
```

[长时间运行的命令](console.md#long-running-commands)如`serve`、`schedule:work`、`queue:work`不要用自己的名字标记它们的行。相反，它们运行的每个单独请求[计划任务](scheduling.md)、[勾选](tasks.md#ticks)、[队列任务](queues.md)或[工作流程](workflows.md)都会标记自己的行：计划任务将其名称记录为`task`，勾选将其名称记录为`tick`，任务将其名称和ID记录为`job`和`job_id`，工作流程将其名称和运行ID记录为`workflow`和`workflow_run`（运行步骤时加上`step`和`attempt`）。

<a name="adding-context"></a>
### 添加上下文

有时，请求期间写入的每个日志行都应包含共享信息，例如多租户应用程序中的当前租户。您使用 Laravel 的`log`包中的`log.With`添加到请求上下文的任何值都会自动附加到使用该上下文记录的每个后续行。 [中间件](middleware.md)是添加它的好地方：

```go
package middleware

import (
	"strings"

	"go.laravel.com/log"
	"go.laravel.com/web"
)

func IdentifyTenant(r *web.Request, next web.Next) *web.Response {
	tenant, _, _ := strings.Cut(r.Host, ".")

	return next(r.WithContext(log.With(r, "tenant", tenant)))
}
```

该值到达请求调用的代码行、请求报告的错误以及请求调度的[队列任务](queues.md)。在`text`格式中，该值出现在消息自己的字段之后，而在`json`格式中，该值出现在`context`下：

```text
time=2026-11-10T03:53:15.478Z level=INFO msg="Order placed." order=1042 total=4999 request_id=ab42b08da41e7b2ddd21a1bf552b06d7 tenant=acme
```

Laravel 为每个已完成的请求写入该行以及该请求开始时的上下文，因此该行包含请求的 ID，但不包含中间件添加的值。要存储值而不将其写入日志，请改用[`log.WithHidden`](context.md#hidden-values)。要了解更多信息，请查看上下文指南的[日志行和任务的值](context.md#adding-to-the-context)部分。

<a name="errors-and-panics"></a>
## 错误和panic

[错误处理函数](errors.md)在`error`级别记录每一次`5xx`服务器故障，记录错误消息、请求的方法和路径以及请求上下文。由于 Go 错误不包含堆栈跟踪，因此该行还包含一个`location`字段，其中包含处理函数或中间件称为`web.Fail`的文件和行，以及一个包含错误 Go 类型的`type`字段。当处理函数发生panic时，`location`是发生panic的行，该行包括panic的`stack`，从该行开始：

```text
time=2026-11-10T03:53:15.478Z level=ERROR msg="charge declined" method=POST path=/orders location=/srv/app/handlers/orders/orders.go:42 type=*errors.errorString request_id=6f1c0a9d2b3e4f5a8c7d9e0f1a2b3c4d
time=2026-11-10T03:54:02.031Z level=ERROR msg="panic: runtime error: index out of range [3] with length 3" method=GET path=/reports location=/srv/app/handlers/reports/reports.go:27 type=*web.PanicError stack="goroutine 34 [running]:\n…" request_id=0b7e2d4c9a1f4e6b8d3c5a7f9e1b2d4c
```

错误处理函数仅记录`5xx`次失败。诸如`404`或验证失败之类的客户端错误是预期结果，不会产生`error`行。要从日志中排除特定服务器错误，[忽略它](errors.md#ignoring-errors)。

当您处理错误并继续操作时，报告它而不是自己记录它。在处理函数中调用[`r.Report`](errors.md#reporting-and-carrying-on)，或在其他代码中调用`laravel.Report(ctx, err)`，Laravel 会记录错误并将其传递给错误跟踪器。

<a name="framework-log-lines"></a>
## 框架日志行

Laravel 也记录它自己的活动。这些行大多写在`debug`电平，因此它们在默认的`info`电平下保持安静。要检查它们，请将`LOG_LEVEL`设置为`debug`：

```ini
LOG_LEVEL=debug
```

| 留言 | 等级 | 它记录什么 |
| --- | --- | --- |
| 方法、路径、状态，如`GET /users/7 200` | `info`本地，`debug`否则 | 每个已完成的请求，包括`status`和`duration_ms`。对[健康路由](routing.md#the-health-route)的请求始终记录在`debug`。 |
| `command finished` | `debug` | 每项完成[控制台命令](console.md)，其中`exit_code`和`duration_ms` |
| 任务或任务的错误 | `error` | 每次尝试失败的[队列任务](queues.md)，包括`attempt`，以及每次失败的[计划任务](scheduling.md) |
| `a workflow step failed and will be tried again` | `warning` | 每次失败的[工作流程](workflows.md)步尝试将重试，包括`workflow`、`workflow_run`、`step`、`attempt`和`error` |
| 方法、URL、状态，如`GET https://api.example.com/rates 200` | `debug` | 每个完成[传出请求](http-client.md#logging)，包括`status`或`error`和`duration_ms` |
| `cache hit`, `cache missed`, `cache written`, `cache forgotten` | `debug` | [缓存](cache.md#logging)读取、写入或删除的每个键 |
| `mail sent` | `debug` | [邮寄者](mail.md#tracing-and-logging)发送的每封邮件，包括`mailer`、`id`、`mailable` |
| `SMS sent` | `debug` | 每条短信由[短信](sms.md)个发件人发送，包括`sender`和`id` |
| `Slack message posted` | `debug` | 每发布[Slack](slack.md)条消息，其中`route`条 |
| `process finished` | `debug` | 您的应用程序运行的每个[过程](processes.md)，包括`program`、`exit_code`和`duration_ms` |
| `query` | `debug` | 每条[数据库](database.md#logging-queries)语句，包括`sql`和`duration_ms` |

当您开发时，使用`APP_ENV=local`和`text`格式，Laravel 会将标准错误和标准输出上的请求行缩短为方法、状态、路径和持续时间。每日文件保留每个字段：

```text
GET     200  /users/7  1.5ms
```

如果您想隐藏请求行，请将`LOG_LEVEL`调至`warning`。您仍然会看到每个报告的错误。

仅当`APP_ENV`为`local`时，请求行才记录在`info`处。在生产中，您的托管平台的访问日志通常已经记录了每个请求，因此 Laravel 将这些行记录在`debug`处，以避免将每个请求写入两次。如果您的应用程序前面没有任何内容保留访问日志，您可以重新打开这些行：

```ini
LOG_LEVEL=info,web=debug
```

<a name="sending-logs-elsewhere"></a>
## 将日志发送到其他地方

当通道写入标准输出或本地文件时，您可能还希望将错误转发到外部跟踪器以提醒您的团队。任何提供`slog.Handler`的服务都可以通过`bootstrap/app.go`中的`LogHandler`选项接收您的日志。您的函数接收应用程序自己的处理函数作为`next`，并返回一个处理函数，将每条记录传递给`next`以及服务，如[Sentry](#sentry)示例所示。

如果您想完全替换通道，请为您的应用程序提供一个带有`Logger`选项的自己的记录器。用`web.LogHandler`包裹其处理函数，这会将请求 ID、命令、任务或任务以及[您添加的值](#adding-context)添加到每一行。您提供的记录器忽略`LOG_`变量：

```go
Logger: slog.New(web.LogHandler(slog.NewJSONHandler(os.Stdout, nil))),
```

[包](packages.md)还可以在其`Register`方法中添加带有`app.LogHandler`的处理函数。要了解有关从包添加处理函数的更多信息，请查看包开发指南的[日志](packages.md#logging)部分。如果您想导出分布式跟踪而不是日志消息，请查看[追踪指南](tracing.md)。

<a name="sentry"></a>
### Sentry

要将错误和日志发送到 [Sentry](https://sentry.io)，请安装 Sentry Go SDK、`slog` 处理器及 OpenTelemetry 模块。

```shell
go get github.com/getsentry/sentry-go \
    github.com/getsentry/sentry-go/slog \
    github.com/getsentry/sentry-go/otel
```

在 `bootstrap/app.go` 的 `LogHandler` 中初始化 Sentry 并注册 `slog` 处理器。

```go
package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/getsentry/sentry-go"
	sentryotel "github.com/getsentry/sentry-go/otel"
	sentryslog "github.com/getsentry/sentry-go/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/log"
	"go.laravel.com/web"
)

func Options() laravel.Options {
	return laravel.Options{
		LogHandler: errorTracking,
		Errors:     web.Errors{Report: reportError},

		// ...
	}
}

func errorTracking(next slog.Handler, env *config.Env) (slog.Handler, error) {
	transport := sentry.NewHTTPSyncTransport()
	transport.Timeout = 3 * time.Second

	err := sentry.Init(sentry.ClientOptions{
		Dsn:         env.String("SENTRY_DSN"),
		Environment: env.String("APP_ENV", "production"),
		Transport:   transport,
		Integrations: func(integrations []sentry.Integration) []sentry.Integration {
			return append(integrations, sentryotel.NewOtelIntegration())
		},
	})
	if err != nil {
		return nil, err
	}

	logs := sentryslog.Option{
		LogLevel: []slog.Level{slog.LevelInfo, slog.LevelWarn, slog.LevelError},
	}.NewSentryHandler(context.Background())

	return slog.NewMultiHandler(next, web.LogHandler(logs)), nil
}
```

Laravel 先创建日志记录器，再构建应用服务，因此请在 `LogHandler` 中初始化 Sentry，避免放在 `services.New` 中。开发和测试时可将 `SENTRY_DSN` 留空，Sentry 将停止发送。使用 `web.LogHandler` 包装 Sentry 的 `slog` 处理器后，每条日志会附带请求 ID、命令、队列任务或定时任务，以及[上下文信息](#adding-context)。

Sentry 的 `slog` 处理器只记录日志。若要在每次上报错误时创建问题，可通过上面注册的[错误上报钩子](errors.md#reporting-errors)转发异常。

```go
func reportError(ctx context.Context, err error) {
	hub := sentry.CurrentHub()

	hub.WithScope(func(scope *sentry.Scope) {
		if id := web.RequestID(ctx); id != "" {
			scope.SetTag("request_id", id)
		}
		for _, attr := range log.Attrs(ctx) {
			scope.SetTag(attr.Key, attr.Value.String())
		}

		hub.Client().CaptureException(err, &sentry.EventHint{Context: ctx}, scope)
	})
}
```

将 `ctx` 传给 `EventHint` 后，[向 Sentry 导出追踪](tracing.md#sentry)时，OpenTelemetry 可以把问题关联到对应请求、命令或队列任务的追踪记录。`NewHTTPSyncTransport` 会在钩子返回前完成发送，避免关机或部署时遗漏错误。
