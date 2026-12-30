# 队列

- [简介](#introduction)
    - [连接和队列](#connections-and-queues)
- [配置](#configuration)
    - [驱动](#drivers)
    - [任务表](#the-jobs-table)
    - [Redis](#redis)
    - [Amazon SQS](#amazon-sqs)
    - [Laravel Cloud](#laravel-cloud)
    - [定义您自己的连接](#defining-your-own-connections)
- [创建任务](#creating-jobs)
    - [任务中的模型](#models-in-jobs)
    - [任务中使用服务](#services-in-jobs)
    - [任务名称](#job-names)
- [派发任务](#dispatching-jobs)
    - [连接、队列和延迟](#connections-queues-and-delays)
    - [数据库事务](#jobs-and-database-transactions)
    - [同步派发](#synchronous-dispatching)
    - [批量派发任务](#dispatching-jobs-in-bulk)
    - [唯一任务](#unique-jobs)
    - [去抖任务](#debounced-jobs)
- [重试和超时](#job-options)
    - [限制错误](#limiting-errors)
- [任务内部](#inside-a-job)
    - [发布、删除和失败](#releasing-deleting-and-failing)
    - [处理故障](#handling-failures)
- [任务中间件](#job-middleware)
    - [定义中间件](#defining-middleware)
    - [将中间件分配给任务](#assigning-middleware-to-jobs)
- [任务链](#job-chains)
    - [将任务添加到链中](#adding-jobs-to-the-chain)
    - [任务链失败](#chain-failures)
- [任务批次](#job-batches)
    - [批次表](#the-batches-tables)
    - [批量回调](#batch-callbacks)
    - [任务链和批次](#chains-and-batches)
    - [添加任务和取消批次](#adding-jobs-and-cancelling-batches)
    - [检验批次](#inspecting-batches)
    - [批量失败](#batch-failures)
    - [修剪批次](#pruning-batches)
- [运行工作进程](#running-the-worker)
    - [工作进程选项](#worker-options)
    - [工作线程并发](#worker-concurrency)
    - [生产中运行工作进程](#running-workers-in-production)
    - [在 Laravel Cloud 上运行工作进程](#laravel-cloud-workers)
    - [重启工作进程](#restarting-workers)
    - [暂停队列](#pausing-queues)
    - [统计任务数](#counting-jobs)
- [失败的任务](#failed-jobs)
- [事件](#events)
- [编写驱动程序](#writing-a-driver)
- [测试](#testing)
    - [使用队列测试替身](#faking-the-queue)
    - [测试队列任务](#testing-a-job)
    - [测试链](#testing-chains)
    - [测试任务批次](#testing-batches)
    - [测试工作进程](#testing-the-worker)

<a name="introduction"></a>
## 简介

上传播客后转码、批量发送邮件等操作都不适合让用户等待。队列允许你将这些操作作为任务延后执行：应用可以立即响应，由独立的队列工作进程在后台处理任务。

Laravel 提供了一个跨数据库、Redis、Amazon SQS 和 Laravel Cloud 托管队列的排队 API，因此当您从一个数据库移动到另一个数据库时，您的任务不需要更改。每个任务都是一个具有`Handle`方法的结构，当以`laravel queue:work`开头的工作人员拾取它时，该方法就会运行。

为了快速完成工作，避免因崩溃而丢失，[`r.Background`](context.md#background-work)在当前进程中运行，无需排队。有些功能还会为您排队工作：当您调用`Queue`代替`Send`时，[邮件](mail.md#queueing-mail)和[通知](notifications.md#queueing-notifications)从工作人员发送，并且[队列监听器](events.md#queued-listeners)在队列上运行事件的监听器。

<a name="connections-and-queues"></a>
### 连接和队列

在分派任务之前，了解连接和队列之间的区别非常重要。连接是保存任务的后端，例如数据库或 Redis 服务器。队列是连接上任务的命名列表，并且一个连接可以有任意数量的任务。

当您在未指定队列的情况下分派任务时，它将被推送到连接的`default`队列中。使用单独的队列可以让您确定工作的优先级。例如，您可以将紧急任务推送到`high`队列并指示您的工作人员首先处理它们：

```shell
laravel queue:work --queue=high,default
```

<a name="configuration"></a>
## 配置

默认情况下，Laravel 使用`database`队列连接并将队列任务存储在默认数据库连接上的`jobs`表中。没有`DATABASE_URL`的应用程序使用`sync`连接，该连接在调度每个任务后立即运行。您可以选择不同的连接或通过环境变量自定义默认设置：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `QUEUE_CONNECTION` | 默认连接 | `database`或`sync`无数据库 |
| `DB_QUEUE_CONNECTION`, `DB_QUEUE_TABLE`, `DB_QUEUE` | `database`连接的[数据库连接](database.md#using-more-than-one-database)、表和默认队列 | 默认数据库`jobs`、`default` |
| `REDIS_QUEUE_CONNECTION`, `REDIS_QUEUE` | `redis`连接的Redis连接和默认队列 | `default`和`default` |
| `DB_QUEUE_FAILED_CONNECTION`, `DB_QUEUE_FAILED_TABLE` | [失败的任务](#failed-jobs)存放的地方 | 默认数据库和`failed_jobs` |

[Amazon SQS](#amazon-sqs)和[Laravel Cloud](#laravel-cloud)连接有自己的环境变量。

<a name="drivers"></a>
### 驱动

Laravel 包含几个内置队列驱动程序：

| 驱动 | 行为 |
| --- | --- |
| `database` | 将任务存储在您的[数据库连接](database.md)之一的[表](#the-jobs-table)中 |
| `redis` | 将任务存储在[Redis](#redis) |
| `sqs` | 将任务推送到[Amazon SQS](#amazon-sqs)个队列 |
| `cloud` | 将任务推送至[Laravel Cloud 的托管队列](#laravel-cloud) |
| `sync` | 在当前进程中调度每个任务后立即运行它，并从调度中返回其错误 |
| `discard` | 丢弃已分派的任务而不运行它们 |

当您不想运行单独的工作程序时，`sync`驱动程序在本地开发期间非常有用，Laravel 在测试中默认使用它。要完全关闭排队工作，请设置`QUEUE_CONNECTION=discard`。

<a name="the-jobs-table"></a>
### 任务表

`database`驱动程序将队列任务存储在`jobs`表中，并将[失败的任务](#failed-jobs)永久移动到`failed_jobs`表，以便您可以稍后检查并重试它们。您的应用程序的`create_jobs_table`迁移使用`queue.CreateTables(ctx)`创建这些表和[批处理表](#the-batches-tables)，因此在分派任务之前运行您的迁移：

```shell
laravel migrate
```

如果您需要将队列表添加到现有应用程序中，请在[迁移](migrations.md)内调用`queue.CreateTables(ctx)`。它使用您配置的表名称（`DB_QUEUE_TABLE`和`DB_QUEUE_FAILED_TABLE`）创建`jobs`，`failed_jobs`，`job_batches`和`job_batch_jobs`。永久失败的任务将写入`failed_jobs`，无论您使用哪个队列驱动程序，但[Laravel Cloud](#laravel-cloud)除外，托管队列将失败的任务保留在 Laravel Cloud 仪表板中，以便您可以在那里检查、重试或删除它们。如果您宁愿放弃失败的任务而不是存储它们，请在选项的[`configure`功能](configuration.md#changing-laravels-configuration)中设置`cfg.Queue.Failed.Discard`：

```go
// bootstrap/app.go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Queue.Failed.Discard = true
}
```

<a name="redis"></a>
### Redis

要将队列任务存储在Redis中，请配置[Redis连接](redis.md#configuration)并设置`QUEUE_CONNECTION=redis`。 `redis`队列连接使用`REDIS_URL`和`REDIS_DB`设置的`default`Redis连接，默认为`redis://127.0.0.1:6379`的数据库0。

将队列任务存储在与[缓存](cache.md)不同的 Redis 数据库中，因为刷新缓存会清除该数据库中的每个键。默认情况下，`default`Redis 连接使用数据库 0，`cache`连接使用数据库 1。如果您的`REDIS_URL`命名了数据库编号，则两个连接共享该数据库编号，因此您应该为队列添加专用的 Redis 连接，并将`REDIS_QUEUE_CONNECTION`设置为其名称：

```go
// bootstrap/app.go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Redis.Connections["queues"] = config.RedisConnection{
		URL: env.String("REDIS_QUEUES_URL", "redis://queues.internal:6379"),
	}
}
```

由于 Laravel 不为队列键添加前缀，因此单独的应用程序应使用自己的 Redis 服务器或数据库。失败的任务和[批次](#job-batches)仍然会进入您的数据库，因此如果您使用它们，请保留[任务表迁移](#the-jobs-table)。

<a name="blocking"></a>
#### 阻塞

默认情况下，空闲工作线程在轮询新任务之前会休眠`--sleep`秒。对于`BlockFor`，worker 会在 Redis 上等待那么长的时间，并在被推送时立即申请一份工作。在`configure`功能中的`redis`连接上设置`BlockFor`：

```go
redisQueue := cfg.Queue.Connections["redis"]
redisQueue.BlockFor = 5 * time.Second
cfg.Queue.Connections["redis"] = redisQueue
```

<a name="amazon-sqs"></a>
### Amazon SQS

要将[Amazon SQS](https://aws.amazon.com/sqs/)用于队列，请设置`QUEUE_CONNECTION=sqs`。您可以使用以下环境变量配置`sqs`连接：

| 变量 | 描述 | 默认 |
| --- | --- | --- |
| `SQS_REGION` | 队列所在的 AWS 区域 | 优先使用 `AWS_DEFAULT_REGION`，其次使用 [AWS 自动查找的区域](filesystem.md#aws-credentials)（如 `AWS_REGION`） |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` | AWS 凭证 | [默认凭证链](filesystem.md#aws-credentials)，如容器的IAM角色 |
| `SQS_PREFIX` | 您的队列的基础 URL，例如`https://sqs.us-east-1.amazonaws.com/123456789012` | 按名称查找每个队列的 URL |
| `SQS_SUFFIX` | 每个队列名称后添加后缀，如`-production` | 无 |
| `SQS_QUEUE` | 连接的默认队列 | `default` |
| `AWS_ENDPOINT_URL_SQS` | 自定义 SQS 端点，例如本地模拟器 | 该区域的 AWS 终端节点 |
| `SQS_OVERFLOW_ENABLED`, `SQS_OVERFLOW_STORE` | 将超出 SQS 限制的有效负载存储在缓存存储中 | 关闭，使用默认缓存存储 |

每个队列名称直接映射到一个 SQS 队列。通过上面的前缀和后缀，`emails`队列解析为`https://sqs.us-east-1.amazonaws.com/123456789012/emails-production`。由于 Laravel 不创建 SQS 队列，因此请先在 AWS 中创建它们。要启用长轮询以便空闲工作人员高效等待新任务，请在 AWS 中将每个队列的接收消息等待时间设置为最多 20 秒。

您可以调度延迟超过 SQS 15 分钟限制的任务，Laravel 会保留它们直到它们到期。由于 SQS 中失败的任务会写入[`failed_jobs`表](#the-jobs-table)，因此请保留该迁移，除非您放弃失败的任务。

<a name="fifo-queues"></a>
#### 先进先出队列

任何以`.fifo`结尾的队列名称都被视为 SQS FIFO 队列，它按调度顺序一次处理每个消息组中的任务。当设置`SQS_SUFFIX`时，Laravel 将其插入到`.fifo`之前，因此`orders.fifo`变成`orders-production.fifo`。使用`OnGroup`指定消息组；分配的任务没有共享一个组。例如，此处理函数为每个客户提供了自己的一组，因此一个客户的订单按照放置的顺序发货，而其他客户的订单则与他们一起发货：

```go
func Ship(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = queue.OnQueue("orders.fifo").
		OnGroup(fmt.Sprintf("customer-%d", order.CustomerID)).
		Dispatch(r, jobs.ShipOrder{OrderID: order.ID})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

与`OnGroup`一起调度的[链条](#job-chains)或[批次](#job-batches)将其每一项任务都放入该组中。

SQS FIFO 队列会删除重复数据删除 ID 与过去五分钟内调度的另一个任务匹配的任何任务。默认情况下，Laravel 为每个调度生成一个唯一的 ID，因此重复的调度会单独运行。要对任务进行重复数据删除，例如当客户单击发货按钮两次时，请传递您自己的`DeduplicationID`：

```go
_, err := queue.OnQueue("orders.fifo").
	DeduplicationID(fmt.Sprintf("ship-order-%d", order.ID)).
	Dispatch(r, jobs.ShipOrder{OrderID: order.ID})
```

重复数据删除 ID 命名一项任务。用`DeduplicationID`调度的链将其分配给第一个任务，而`Bulk`或一批多个任务则无法调度，因为队列只会保留其中的第一个任务。

SQS FIFO 队列不支持每条消息的延迟，因此将延迟的任务分派到标准队列。其他驱动忽略`OnGroup`和`DeduplicationID`。

<a name="large-payloads"></a>
#### 大有效载荷

SQS 消息限制为 1 MiB，分派更大的任务会返回错误。如需支持更大负载，请设置`SQS_OVERFLOW_ENABLED=true`。然后，超大的有效负载将存储在您的[缓存](cache.md)中，而 SQS 消息仅携带缓存密钥。设置`SQS_OVERFLOW_STORE`选择具体存储后端，或者省略它使用默认存储后端。确保使用每个进程共享的缓存存储，例如`database`或`redis`，以便所有工作人员都可以读取有效负载。

<a name="laravel-cloud"></a>
### Laravel Cloud

在[Laravel Cloud](https://laravel.com/cloud)上，托管队列提供完全托管、自动扩展的队列基础设施，无需 AWS 设置。由于托管队列会自动扩展以吸收突然爆发的任务，因此您无需自行配置 SQS 队列、管理 IAM 凭证或调整队列服务器的大小。具有托管队列的应用程序会自动接收预配置的`cloud`连接；设置`QUEUE_CONNECTION=cloud`作为默认连接。

托管队列由 SQS 支持，因此它们支持每个[`sqs` 驱动](#amazon-sqs)功能，包括[先进先出队列](#fifo-queues)和[大有效载荷](#large-payloads)。您可以从 Laravel Cloud 的队列设置中打开负载溢出，或者使用`CLOUD_QUEUE_OVERFLOW_ENABLED`和`CLOUD_QUEUE_OVERFLOW_STORE`。 Laravel Cloud 仪表板跟踪每个任务的进度并存储永久失败的任务，而不是将它们写入您的`failed_jobs`表，因此您可以直接从仪表板检查、重试或删除失败的任务。

<a name="defining-your-own-connections"></a>
### 定义您自己的连接

当您需要额外的连接时，例如将任务存储在`reporting`[数据库连接](database.md#using-more-than-one-database)上的`report_jobs`表中的`reports`连接，请将其添加到选项[`configure`功能](configuration.md#changing-laravels-configuration)中的`cfg.Queue.Connections`中。 Laravel 调用`configure`，默认连接已就位，用于您的应用程序及其测试，并且多个连接可能共享具有不同设置的相同驱动程序：

```go
// bootstrap/app.go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Queue.Connections["reports"] = config.QueueConnection{
		Driver:     "database",
		Connection: "reporting",
		Table:      "report_jobs",
		Queue:      "reports",
	}
}
```

然后您可以按名称将任务分派到连接，如[连接、队列和延迟](#connections-queues-and-delays)所示。

<a name="creating-jobs"></a>
## 创建任务

任务是一个具有`Handle(ctx context.Context) error`方法的结构。新的应用程序将其任务保存在`jobs`包中，并在`jobs.All`中列出每个任务类型的值，以便工作人员在运行时可以找到任务的类型。 `make:job`命令写入一个新任务并将其添加到该列表中：

```shell
laravel make:job ProcessPodcast
```

例如，考虑一个播客发布应用程序，该应用程序在发布每个上传的剧集之前对其进行处理。该任务接收播客的ID并在运行时读取`models.Podcast`：

```go
// jobs/process_podcast.go
package jobs

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/store"
)

type ProcessPodcast struct {
	PodcastID int64
}

func (j ProcessPodcast) Handle(ctx context.Context) error {
	podcast, err := model.Find[models.Podcast](ctx, j.PodcastID)
	if err != nil {
		return err
	}

	return store.ProcessPodcast(ctx, podcast)
}
```

当你手写任务时，自己添加到`jobs.All`：

```go
// jobs/jobs.go
package jobs

var All = []any{
	ProcessPodcast{},
}
```

任务也可能位于您自己的包中，除了调度它的代码之外。例如，`FulfillOrder`任务可能位于`store`中，位于对其进行排队的`store.PlaceOrder`函数旁边。如果`FulfillOrder`位于`jobs`中，它将导入`store`来完成其工作，而`store`导入`jobs`来调度它，而Go不允许该导入周期。要编写这样的任务，请在类型之前命名其包：

```shell
laravel make:job store.FulfillOrder
```

该命令写入`store/fulfill_order.go`并在`jobs.All`中列出`store.FulfillOrder{}`。要了解有关组织应用程序包的更多信息，请查看结构指南的[添加您自己的包](structure.md#adding-your-own-packages)部分。

因为队列将任务的导出字段存储为 JSON，直到工作人员运行它，所以任务应该携带纯数据或[模型](#models-in-jobs)，而不是数据库连接或打开的文件。 `json`标签重命名字段，`json:"-"`则省略一个。

`Handle`执行成功时返回`nil`，返回错误则表示任务失败。`ctx`携带应用实例，因此即使没有 HTTP 请求、会话或登录用户，任务也能像命令一样通过`ctx`访问数据库、缓存、队列和配置。Laravel 会将派发任务时上下文中的[记录值](context.md#adding-to-the-context)（例如当前租户）传入任务的`ctx`。

<a name="models-in-jobs"></a>
### 任务中的模型

任务可以直接将[模型](models.md)存储为字段，而不是存储 ID 并自己读取记录。标记一个模型字段`queue:"model"`，队列中只存储模型的ID。在`Handle`运行之前，工作人员会再次读取该行，因此您的工作始终使用新数据：

```go
// jobs/send_welcome_email.go
package jobs

import (
	"context"

	"app/models"
)

type SendWelcomeEmail struct {
	User models.User `queue:"model"`
}

func (j SendWelcomeEmail) Handle(ctx context.Context) error {
	// Send the welcome email to j.User.Email...

	return nil
}
```

传递一个你在调度时保存的模型，如`jobs.SendWelcomeEmail{User: user}`，因为没有ID的模型调度失败。 `*models.User`字段也只存储用户的ID，并且可以为零，而`[]models.User`字段存储每个用户的ID。关系不会被存储，因此加载`Handle`需要的任何关系，例如`model.Load(ctx, &j.User, "posts")`。

如果模型位于[另一个数据库](database.md#using-more-than-one-database)中，例如报告数据库，则在标签中命名其连接：

```go
type SummarizeRegion struct {
	Region models.Region `queue:"model,connection=reporting"`
}
```

如果任务运行时模型的行不再存在，工作人员将删除该任务而不运行它。例如，没有理由向已删除帐户的用户发送欢迎电子邮件，并且重试该任务无论如何也无法恢复该行。工作人员在`INFO`级别记录以这种方式删除的每个任务，命名丢失的模型及其 ID，并且该任务的[`JobProcessed`](#events)事件报告`queue.MissingModels`结果。对于切片字段，工作人员会忽略行已消失的模型，任务将与其余模型一起运行。

当删除的任务是[链条](#job-chains)的一部分时，链的其余部分不会运行，并且不会调用[链`Catch`回调](#chain-failures)，因为没有任务失败。在[批次](#job-batches)中，任务及其链的其余部分被视为已跳过，因此该批处理仍然可以完成并运行其`Then`回调。

如果删除的行意味着出现问题，例如发票永远不会消失的付款任务，或者必须撤消`Catch`中先前步骤的链，请设置`FailWhenMissingModels`选项以使任务永久失败，并显示`*queue.MissingModelsError`：

```go
func (ChargeInvoice) JobOptions() queue.Options {
	return queue.Options{FailWhenMissingModels: true}
}
```

即使使用`FailWhenMissingModels`，失败任务的`Failed`方法也不会运行，因为工作线程无法读取任务的模型来传递给它。

[队列监听器](events.md#queued-listeners)的工作也可能在`queue:"model"`领域拥有模型。例如，`model.Created[models.User]`的队列监听器可以将`e.Model`放入其任务的`queue:"model"`字段中。

<a name="services-in-jobs"></a>
### 任务中使用服务

任务的字段保存数据和模型，因此需要您自己的服务的任务（例如支付提供商的客户）无法承载它。它从`ctx`到达您的应用程序的[服务](services.md)，用`services.From`：

```go
// jobs/charge_invoice.go
package jobs

import (
	"context"

	"app/services"
)

type ChargeInvoice struct {
	InvoiceID int64
}

func (j ChargeInvoice) Handle(ctx context.Context) error {
	return services.From(ctx).Billing.Charge(ctx, j.InvoiceID)
}
```

任务的`Failed`方法、其中间件和批处理的回调也从其`ctx`到达服务。在测试中，任务与测试的应用程序一起运行，因此[替换服务](#testing-a-job)的测试为其任务提供了替代。

任务在没有调度它的用户的情况下运行，因此在需要时将任务提供给模型字段中的用户。要运行读取登录用户或检查能力的代码，请使用[`auth.WithUser`](authentication.md#retrieving-the-logged-in-user)登录用户。

<a name="job-names"></a>
### 任务名称

Laravel 将每个任务的名称记录在队列有效负载中，并在工作线程运行任务时通过该名称查找任务的类型。默认情况下，名称是类型的包路径和名称，例如`app/jobs.ProcessPodcast`。如果重命名或移动类型，队列中已有的任务将没有类型可运行。为了在重构过程中保持任务名称的稳定性，请为其提供`JobName`方法：

```go
func (ProcessPodcast) JobName() string { return "podcasts.process" }
```

已经在队列中的任务保留它们存储的字段。您添加的字段在这些任务中读取为零值，因此请选择一个零值来表示旧任务的含义。重命名字段时，将其旧名称保留在`json`标签中，以便先前队列任务仍然可以解码。例如，该任务将`PodcastID`重命名为`EpisodeID`，并添加了`IncludeTimestamps`，这对于在其之前队列任务来说是 false：

```go
type TranscribeEpisode struct {
	EpisodeID         int64 `json:"PodcastID"`
	IncludeTimestamps bool
}
```

如果向任务添加新的模型字段，请将其设为指针或切片，从队列中已有的任务中读取为 nil 或空。

<a name="dispatching-jobs"></a>
## 派发任务

编写完任务后，将其传递给`queue.Dispatch`来分派它，这会将任务推送到默认队列连接上。此处理函数创建一个播客并将其排队以进行后台处理：

```go
package podcasts

import (
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	var form struct {
		Title string `json:"title"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	podcast := models.Podcast{Title: form.Title}
	if err := model.Create(r, &podcast); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ProcessPodcast{PodcastID: podcast.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/podcasts")
}
```

`Dispatch` 返回任务的 `queue.JobID`。如果[唯一任务](#unique-jobs)已持有锁，则返回空的 `queue.JobID`。可以从处理器、命令、定时任务、监听器或其他任务中分派任务。处理器传入 `r`，其他地方传入收到的 `ctx`。

<a name="connections-queues-and-delays"></a>
### 连接、队列和延迟

有时，任务属于另一个连接或队列，或者稍后才运行。从`queue.OnConnection`、`queue.OnQueue`或`queue.Delay`开始调度，并将其他链接在`Dispatch`之前：

```go
_, err := queue.OnConnection("reports").
	OnQueue("podcasts").
	Delay(10*time.Minute).
	Dispatch(r, jobs.ProcessPodcast{PodcastID: podcast.ID})
```

若任务应在指定时间运行（例如事件开始前一小时发送提醒），可使用`queue.DelayUntil`，免去手动计算延迟的步骤。延迟基于应用时钟计算，因此执行[时间旅行](testing.md#time-travel)的测试也能得到预期的延迟：

```go
_, err := queue.DelayUntil(event.StartsAt.Add(-time.Hour)).
	Dispatch(r, jobs.SendReminder{EventID: event.ID})
```

已经过去的时间会立即运行该任务，而无需等待。 `sync`连接忽略延迟并立即运行任务。

如果要将任务的每次调度默认路由到特定队列，请在任务本身上设置[`Queue`选项](#job-options)，例如`queue.Options{Queue: "podcasts"}`。在调度时调用`OnQueue`会覆盖该默认值。

<a name="jobs-and-database-transactions"></a>
### 数据库事务

在[数据库事务](database.md#transactions)中使用事务的`ctx`派发任务时，Laravel 会等到最外层事务提交后才将任务加入队列；若事务回滚，则丢弃该任务。这样，工作进程不会在相应的数据库记录可见之前处理任务：

```go
err := db.Transaction(r, func(ctx context.Context) error {
	podcast := models.Podcast{Title: form.Title}
	if err := model.Create(ctx, &podcast); err != nil {
		return err
	}

	_, err := queue.Dispatch(ctx, jobs.ProcessPodcast{PodcastID: podcast.ID})

	return err
})
```

在事务内部，`Dispatch`立即返回`JobID`，并在事务提交后推送任务。 `Bulk`、[链条](#job-chains)、[批次](#job-batches)也等待提交。如果提交后推送到队列失败，您的数据将保持提交状态，并且`db.Transaction`报告错误而不是返回错误，如[提交后工作](database.md#after-commit-work)中所述。

[事件](events.md#database-transactions)在事务内部调度也是等到事务提交后才运行。

<a name="synchronous-dispatching"></a>
### 同步派发

如果您想在当前进程中立即执行任务而不是将其推送到队列中，例如在手动运行的命令中并希望观察完成情况，请调用`queue.DispatchSync`：

```go
err := queue.DispatchSync(r, jobs.ProcessPodcast{PodcastID: podcast.ID})
```

任务运行其正常生命周期，包括其[中间件](#job-middleware)，并且`DispatchSync`返回`Handle`中的任何错误。与`Dispatch`不同，它甚至在打开的数据库事务内也会立即运行，因此任务会看到该事务中未提交的写入。

<a name="dispatching-jobs-in-bulk"></a>
### 批量派发任务

要一次将多个任务排队，例如为每个播客订阅者分配一个任务，请将它们或其中的一部分传递给`queue.Bulk`。 Laravel 向它们发送尽可能少的后端请求，而不是单独推送每个任务：

```go
subscriberIDs, err := db.Table("subscribers").
	WhereEq("podcast_id", podcast.ID).
	Pluck[int64](r, "id")
if err != nil {
	return web.Fail(err)
}

notify := make([]jobs.NotifySubscriber, len(subscriberIDs))
for i, id := range subscriberIDs {
	notify[i] = jobs.NotifySubscriber{PodcastID: podcast.ID, SubscriberID: id}
}

if _, err := queue.OnQueue("notifications").Bulk(r, notify); err != nil {
	return web.Fail(err)
}
```

`Bulk`按顺序返回任务ID。如果推送中途失败，则较早的任务可能已经排队。当您需要一起跟踪一组任务或在它们完成后运行回调时，请改用[任务批次](#job-batches)。

<a name="unique-jobs"></a>
### 唯一任务

如果队列中同一时间只应存在一个任务实例，可以在 `JobOptions` 中设置 `Unique: true`。只要现有任务还在等待或运行，后续重复派发就会被忽略。

```go
type UpdateSearchIndex struct{}

func (UpdateSearchIndex) JobOptions() queue.Options {
	return queue.Options{Unique: true}
}

func (UpdateSearchIndex) Handle(ctx context.Context) error {
	// Update the search index...

	return nil
}
```

`UpdateSearchIndex` 在排队或运行时，Laravel 会忽略所有连接和队列上对该任务的重复派发。任务完成或最终失败时，锁会自动释放。

> [!WARNING]
> 唯一任务依赖[缓存原子锁](cache.md#atomic-locks)。所有派发端和工作进程都必须共用同一个默认缓存存储，例如 `database` 或 `redis`。

<a name="unique-id-and-lock-duration"></a>
#### 唯一标识与锁的有效期

默认情况下，唯一性适用于整个任务类型。如果要让不同记录的任务并发执行，例如同时更新多个商品的搜索索引，可以定义 `UniqueID() string` 方法。还可以用 `UniqueFor` 代替 `Unique`，限制锁的最长持有时间。

```go
type UpdateSearchIndex struct {
	ProductID int64
}

func (UpdateSearchIndex) JobOptions() queue.Options {
	return queue.Options{UniqueFor: time.Hour}
}

func (j UpdateSearchIndex) UniqueID() string {
	return strconv.FormatInt(j.ProductID, 10)
}

func (j UpdateSearchIndex) Handle(ctx context.Context) error {
	// Update the product's search index...

	return nil
}
```

设置 `UniqueFor: time.Hour` 后，Laravel 会忽略同一商品的重复派发，直到任务完成、最终失败或经过一小时。延迟和重试也计入这一小时。设置有效期可以避免任务丢失或被清空后一直占用锁。

[任务链](#job-chains)中的任务会在下一项派发前释放锁。若下一项的锁已被占用，后续任务将全部跳过。[批量任务](#job-batches)和直接调用 `DispatchSync` 会跳过唯一性检查。如需只保留**最近一次**派发，请使用[防抖任务](#debounced-jobs)。

<a name="debounced-jobs"></a>
### 去抖任务

当一个任务可能会快速连续地重复调度时，您可能只想执行最新的调度。例如，如果一篇文章在几秒钟内被编辑了 3 次，那么它的搜索索引只需要更新一次。设置`DebounceFor`选项并添加`DebounceID`方法来对应该相互取代的调度进行分组：

```go
type UpdateSearchIndex struct {
	PostID int64
}

func (UpdateSearchIndex) JobOptions() queue.Options {
	return queue.Options{DebounceFor: 30 * time.Second}
}

func (j UpdateSearchIndex) DebounceID() string {
	return strconv.FormatInt(j.PostID, 10)
}

func (j UpdateSearchIndex) Handle(ctx context.Context) error {
	// Update the post's search index...

	return nil
}
```

每个调度都会等待 30 秒，然后才有资格运行。当轮到它时，如果同一任务的新调度仍在等待中，则工作人员会丢弃它。如果没有`DebounceID`方法，该任务类型的每次调度都会取代之前的调度。

如果编辑连续到达，则每次调度都会无限期地重置窗口。要限制总延迟，请设置`MaxWait`。一旦最早的待处理调度达到该年龄，下一个调度将立即运行：

```go
return queue.Options{DebounceFor: 30 * time.Second, MaxWait: 2 * time.Minute}
```

Laravel 在默认的[缓存](cache.md)存储中跟踪去抖状态，因此请确保使用共享存储，例如`database`或`redis`。因为`sync`连接立即执行任务，所以它不会取消调度。

<a name="job-options"></a>
## 重试和超时

默认情况下，返回错误或紧急情况的任务只会尝试一次，不会重试。调用另一个服务的任务可能会在第二次尝试时成功，因此您可以在`JobOptions`方法中配置重试、退避延迟和执行超时：

```go
func (ProcessPodcast) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "podcasts",
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 2 * time.Minute,
	}
}
```

使用这些选项，失败的任务在第二次尝试之前等待 10 秒，在第三次尝试之前等待一分钟，然后才会永久失败。 `Backoff`中的每个条目设置相应重试之前的等待时间，并且对于以后的任何重试都会重复最终持续时间。

| 选项 | 描述 | 默认 |
| --- | --- | --- |
| `Queue` | 调度未调用时的默认队列`OnQueue` | 连接的默认队列 |
| `Tries` | 最大尝试次数，包括释放 | `1` |
| `Backoff` | 每次重试之前等待 | 无延迟 |
| `Timeout` | 单次尝试的最长持续时间 | 60秒 |
| `RetryFor` | 调度后的时间窗口，在此期间可以重试任务，替换`Tries` | 无限制 |
| `MaxErrors` | [停止重试](#limiting-errors)之前的最大失败尝试次数 | 受`Tries`管辖 |
| `Unique`、`UniqueFor` | 忽略[唯一任务](#unique-jobs)的重复派发 | 允许重复 |
| `DebounceFor`, `MaxWait` | [防抖任务](#debounced-jobs)的重复数据删除窗口 | 未去抖 |
| `FailWhenMissingModels` | 当[缺少模型行](#models-in-jobs)时任务失败 | 删除任务 |

工作线程在从队列中读取的任务上调用`JobOptions`，因此在部署新代码后，更新该方法适用于队列中已经存在的任务。因为该方法接收任务，所以它还可能从任务字段返回选项，例如调度代码选择的`Tries`。

当任务超过其`Timeout`时，工作人员结束尝试的`ctx`并以`*queue.TimeoutError`失败尝试。 Go 无法从外部停止 Goroutine，因此将`ctx`传递给您的任务发出的查询和请求，它们会在上下文结束时停止。

当尝试失败并且将重试任务时，工作人员会将错误记录为警告。一旦任务永久失败，工作人员会将其记录在[失败任务表](#failed-jobs)中，调用其[`Failed`方法](#handling-failures)并报告错误，错误将其记录并传递给您的[错误报告](errors.md#reporting-errors)。具有`RetryFor`的任务一旦其窗口在下一次尝试之前结束，就会永久失败，并且失败的任务将保留该尝试的错误。

<a name="limiting-errors"></a>
### 限制错误

重复[释放自己](#releasing-deleting-and-failing)的任务（例如等待外部速率限制的任务）可能需要多次尝试，但如果发生意外错误，仍然会很快失败。将`RetryFor`与`MaxErrors`配对，这样任务就可以在时间窗口内持续发布，但在出现一定数量的错误后永久失败：

```go
func (SyncContacts) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour, MaxErrors: 3}
}
```

工作人员在默认的[缓存](cache.md)存储中跟踪错误计数，因此请使用共享存储，例如`database`或`redis`。

<a name="inside-a-job"></a>
## 任务内部

任务可以调用`queue.AttemptOf(ctx)`来检查当前的执行情况。 `Number()`返回尝试次数，从1开始，`ID()`返回任务的`JobID`：

```go
func (j ProcessPodcast) Handle(ctx context.Context) error {
	attempt := queue.AttemptOf(ctx)
	slog.InfoContext(ctx, "processing podcast", "id", attempt.ID(), "run", attempt.Number())

	// ...

	return nil
}
```

您还可以通过`Name()`、`Connection()`、`Queue()`查看当前任务的名称、连接和队列。

<a name="releasing-deleting-and-failing"></a>
### 发布、删除和失败

任务还可以通过从`Handle`返回队列的错误之一来控制自己的生命周期。例如，如果该任务的播客被删除，则该任务将自行删除；如果音频上传仍在进行中，则将其自身释放回队列：

```go
func (ProcessPodcast) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour}
}

func (j ProcessPodcast) Handle(ctx context.Context) error {
	podcast, err := model.Find[models.Podcast](ctx, j.PodcastID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	case !podcast.Uploaded:
		return queue.Release(30 * time.Second)
	}

	// Process the uploaded podcast...

	return nil
}
```

- `queue.Release(delay)`将任务推回到队列中，以便在给定的延迟后再次运行。发布次数计入`Tries`，所以发布频繁的任务应该用`RetryFor`代替，如[限制错误](#limiting-errors)所示。
- `queue.Delete()`从队列中删除任务而不重试。
- `queue.Fail(err)`使任务永久失败，并返回`err`，无需进一步重试。

任何其他错误都会使尝试失败，并且工作人员会在其选项允许的情况下重试该任务。一个例外是[速率限制](rate-limiting.md#outside-a-request)的`*rate.TooManyAttemptsError`：返回它会将任务释放回队列中，直到速率限制允许其运行，并且如果该等待运行超过其`RetryFor`，则任务将永久失败。

<a name="handling-failures"></a>
### 处理故障

当任务永久失败时，您可能需要通知用户或清理部分工作。在`Handle`旁边添加一个`Failed`方法，工作人员调用它并返回导致任务失败的错误。例如，此方法记录播客上的错误，因此您的应用程序可以向播客所有者显示出了什么问题：

```go
func (j ProcessPodcast) Failed(ctx context.Context, err error) error {
	_, updateErr := db.Table("podcasts").
		WhereEq("id", j.PodcastID).
		Update(ctx, db.Values{"failure": err.Error()})

	return updateErr
}
```

`Failed`收到的任务副本由已存储的载荷重新解码而来，其中的模型字段也会重新读取，因此不会保留`Handle`对自身副本所做的修改。工作进程会记录`Failed`返回的任何错误。

<a name="job-middleware"></a>
## 任务中间件

当多个任务共享相同的防护或速率限制逻辑时，例如保持在邮件提供商的发送限制内或跳过未经验证的用户，请将其提取到任务中间件中，而不是在每个`Handle`方法中重复它。要阻止任务与其自身重叠，请围绕[缓存锁](cache.md#atomic-locks)构建一个中间件。

<a name="defining-middleware"></a>
### 定义中间件

任务中间件是一个`queue.Middleware`：一个接收尝试的`ctx`的函数和一个代表任务其余部分的`next`函数。例如，这个中间件[速率限制](rate-limiting.md#outside-a-request)每秒向所有工作人员发送 14 个任务。当任务超出限制时，`rate.Attempt`返回`*rate.TooManyAttemptsError`，worker 将任务释放回队列，直到有可用容量：

```go
// jobs/middleware.go
package jobs

import (
	"context"

	"go.laravel.com/rate"
)

func MailRateLimit(ctx context.Context, next func(ctx context.Context) error) error {
	if _, err := rate.Attempt(ctx, "mail", rate.PerSecond(14)); err != nil {
		return err
	}

	return next(ctx)
}
```

`next(ctx)`运行任务的其余部分并返回其错误，允许中间件在`Handle`之前和之后运行代码，或者完全跳过它。中间件的`ctx`是任务的，因此它可能调用`queue.AttemptOf(ctx)`并像`Handle`一样返回`queue.Release`、`queue.Delete`或`queue.Fail`。

要将数据从任务传递到中间件（例如用户 ID），请编写一个函数来获取数据并返回`queue.Middleware`。然后，当[将中间件分配给任务](#assigning-middleware-to-jobs)时，您可以使用任务的字段来调用它，例如`SkipUnverifiedUsers(j.UserID)`。例如，当用户尚未验证其电子邮件地址时，此中间件会删除任务：

```go
func SkipUnverifiedUsers(userID int64) queue.Middleware {
	return func(ctx context.Context, next func(ctx context.Context) error) error {
		user, err := model.Find[models.User](ctx, userID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return queue.Delete()
		case err != nil:
			return err
		case user.EmailVerifiedAt == nil:
			return queue.Delete()
		}

		return next(ctx)
	}
}
```

中间件还可以拦截任务返回的错误。例如，当`Handle`失败而不是尝试失败时，该中间件将任务释放回队列：

```go
func ReleaseOnError(ctx context.Context, next func(ctx context.Context) error) error {
	if err := next(ctx); err != nil {
		slog.WarnContext(ctx, "releasing the job after an error", "error", err)

		return queue.Release(time.Minute)
	}

	return nil
}
```

<a name="assigning-middleware-to-jobs"></a>
### 将中间件分配给任务

要将中间件附加到任务，请添加返回它们的`Middleware`方法。工作线程在从队列中读取的任务上调用该方法，因此该方法可以将任务的字段传递给中间件：

```go
type SendNewsletter struct {
	UserID      int64
	RetryErrors bool
}

func (j SendNewsletter) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour}
}

func (j SendNewsletter) Middleware() []queue.Middleware {
	return []queue.Middleware{SkipUnverifiedUsers(j.UserID), MailRateLimit}
}

func (j SendNewsletter) Handle(ctx context.Context) error {
	// Send the newsletter...

	return nil
}
```

任务中间件按照列出的顺序运行，因此这里首先运行`SkipUnverifiedUsers`，包裹`MailRateLimit`，后者包裹`Handle`。

因为`Middleware`返回一个切片，所以您可以像构建任何其他切片一样构建列表。要仅在满足条件时应用中间件，请将其附加到`if`中：

```go
func (j SendNewsletter) Middleware() []queue.Middleware {
	middleware := []queue.Middleware{SkipUnverifiedUsers(j.UserID)}
	if j.RetryErrors {
		middleware = append(middleware, ReleaseOnError)
	}

	return middleware
}
```

要在多个任务之间共享一组中间件，请从您自己的函数返回它，并从每个任务的`Middleware`方法调用该函数：

```go
func Mail() []queue.Middleware {
	return []queue.Middleware{MailRateLimit, ReleaseOnError}
}

func (j SendNewsletter) Middleware() []queue.Middleware {
	return Mail()
}
```

任务的[`Timeout`](#job-options)适用于其中间件，`Handle`一起适用。中间件在任务执行的任何地方运行，包括在`sync`连接、`DispatchSync`和[测试尝试](#testing-a-job)连接上。

<a name="job-chains"></a>
## 任务链

任务链允许您指定一系列依次运行的任务序列。例如，在播客上线之前，您的应用程序会处理其音频，然后对其进行优化，然后发布播客。每个任务只有在前一个任务成功后才会被调度；如果任何任务失败，链中的其余任务将不会运行。将任务按顺序传递到`queue.NewChain`并调度链：

```go
func Publish(r *web.Request) *web.Response {
	podcast, err := model.FromRoute[models.Podcast](r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = queue.NewChain(
		jobs.ProcessPodcast{PodcastID: podcast.ID},
		jobs.OptimizePodcast{PodcastID: podcast.ID},
		jobs.ReleasePodcast{PodcastID: podcast.ID},
	).Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

当您只知道运行时链的任务时，您可以使用链的`Then`方法附加更多任务，该方法返回链的副本，并在其末尾添加任务。例如，此处理函数仅在播客尚未转录时添加转录步骤：

```go
chain := queue.NewChain(jobs.ProcessPodcast{PodcastID: podcast.ID})
if !podcast.Transcribed {
	chain = chain.Then(jobs.TranscribePodcast{PodcastID: podcast.ID})
}

_, err := chain.Then(jobs.ReleasePodcast{PodcastID: podcast.ID}).Dispatch(r)
```

每个任务都会保留其配置的[选项](#job-options)，因此在链继续之前会自行重试。 [释放自己](#releasing-deleting-and-failing)暂停链直到成功的任务，而删除自身的任务则让链继续。任务被删除，因为[模型的行消失了](#models-in-jobs)结束了链而没有运行其后的任务。

默认情况下，链中的每个任务都使用自己的连接和队列。要将链中的每个任务发送到同一连接或队列，请在`Dispatch`之前链`OnConnection`、`OnQueue`、`Delay`或`DelayUntil`。 `Delay`延迟了链中的第一个任务：

```go
_, err := queue.NewChain(
	jobs.ProcessPodcast{PodcastID: podcast.ID},
	jobs.OptimizePodcast{PodcastID: podcast.ID},
).
	OnConnection("redis").
	OnQueue("podcasts").
	Dispatch(r)
```

> [!NOTE]
> 将任务链中的每个任务都设计为幂等操作。如果当前任务已成功执行，但工作进程未能将下一项任务加入队列，当前任务仍会被重试。

<a name="adding-jobs-to-the-chain"></a>
### 将任务添加到链中

正在运行的任务可以通过其[尝试](#inside-a-job)向其活跃链添加更多任务。 `PrependToChain`插入一个或多个任务以立即运行，而`AppendToChain`将它们添加到链的末尾：

```go
func (j ProcessPodcast) Handle(ctx context.Context) error {
	// ...

	attempt := queue.AttemptOf(ctx)

	// Run next...
	attempt.PrependToChain(TranscribePodcast{PodcastID: j.PodcastID})

	// Run at the end of the chain...
	attempt.AppendToChain(
		NotifyHosts{PodcastID: j.PodcastID},
		UpdatePodcastFeed{PodcastID: j.PodcastID},
	)

	return nil
}
```

当您将多个任务传递给`PrependToChain`时，它们将按照链中任何剩余任务之前列出的顺序运行。仅当当前任务成功或自行删除时，添加的任务才会排队。如果当前任务不是链的一部分，则添加任务将启动一个新链。

<a name="chain-failures"></a>
### 任务链失败

当链中的任务永久失败时，其余任务将不会运行。要对链故障做出反应，请将回调传递给链的`Catch`：

```go
_, err := queue.NewChain(
	jobs.ProcessPodcast{PodcastID: podcast.ID},
	jobs.OptimizePodcast{PodcastID: podcast.ID},
).
	Catch(jobs.PodcastFailed{PodcastID: podcast.ID}).
	Dispatch(r)
```

就像工作一样，回调是 Laravel 沿着链存储的一个结构，直到工作人员需要它为止，因此将每个回调与您的工作一起列在`jobs.All`中。给它一个接收失败错误的`Catch`方法：

```go
// jobs/podcast_failed.go
package jobs

import (
	"context"

	"go.laravel.com/db"
)

type PodcastFailed struct {
	PodcastID int64
}

func (c PodcastFailed) Catch(ctx context.Context, err error) error {
	_, updateErr := db.Table("podcasts").
		WhereEq("id", c.PodcastID).
		Update(ctx, db.Values{"failure": err.Error()})

	return updateErr
}
```

工作人员在运行失败任务的[`Failed`方法](#handling-failures)之前立即调用`Catch`。由于回调是内联运行而不是作为队列任务运行，因此不会重试它们，并且工作线程会记录它们返回的任何错误。如果回调的模型行之一已被删除，工作器将跳过回调，除非其`JobOptions`方法设置`FailWhenMissingModels`来记录`*queue.MissingModelsError`。对于长时间运行或可重试的清理，请改为从回调中分派任务。

如果您稍后[重试失败的任务](#failed-jobs)并且成功，则链将恢复剩余的任务。

<a name="job-batches"></a>
## 任务批次

Laravel 的任务批处理允许您并行执行一组任务，然后在整个批处理完成后运行回调。例如，如果用户上传包含 300 个联系人的 CSV 文件，您可以将导入分为三个任务，每个任务 100 行，在工作人员中同时处理它们，并在所有三个任务完成后将导入标记为完成。

将任务传递至`queue.NewBatch`并分派该批次。这里，`ImportCsv`是导入一系列行的任务：

```go
func Start(r *web.Request) *web.Response {
	importID, err := r.PathInt("import")
	if err != nil {
		return web.Fail(err)
	}

	batchID, err := queue.NewBatch(
		jobs.ImportCsv{ImportID: importID, From: 1, To: 100},
		jobs.ImportCsv{ImportID: importID, From: 101, To: 200},
		jobs.ImportCsv{ImportID: importID, From: 201, To: 300},
	).
		Name("Import CSV").
		Then(jobs.ImportFinished{ImportID: importID}).
		Catch(jobs.ImportFinished{ImportID: importID}).
		Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/imports/%d/batches/%s", importID, batchID))
}
```

`Dispatch`存储批次，调度每个任务，并返回批次的`queue.BatchID`，您可以将其用于[检查其进展](#inspecting-batches)。批量任务可以按任意顺序完成。要路由或延迟批次中的每个任务，请将`OnConnection`、`OnQueue`、`Delay`或`DelayUntil`链接到`Dispatch`之前，如`queue.NewBatch(...).OnQueue("imports").Dispatch(r)`中所示。

<a name="the-batches-tables"></a>
### 批次表

Laravel 在两个数据库表`job_batches`和`job_batch_jobs`中跟踪批处理进度。您的应用程序的`create_jobs_table`迁移会在[任务表](#the-jobs-table)旁边创建`queue.CreateTables(ctx)`，因此请在分派第一批之前运行您的迁移。

无论哪个队列驱动程序运行任务，批处理记录都存储在默认数据库连接上。

<a name="batch-callbacks"></a>
### 批量回调

您可以为批次生命周期中的三个点注册[回调](#chain-failures)。就像链的回调一样，它们是`jobs.All`中列出的结构体，worker 调用与点同名的方法：

| 方法 | 调用时间 |
| --- | --- |
| `Then(ctx context.Context) error` | 批次中的每个任务均成功 |
| `Catch(ctx context.Context, err error) error` | 批次中的第一个任务永久失败 |
| `Finally(ctx context.Context) error` | 每个任务都已完成，无论是成功、失败还是被跳过 |

例如，此回调标记导入完成或记录失败原因：

```go
// jobs/import_finished.go
package jobs

import (
	"context"

	"go.laravel.com/db"
)

type ImportFinished struct {
	ImportID int64
}

func (c ImportFinished) Then(ctx context.Context) error {
	_, err := db.Table("imports").
		WhereEq("id", c.ImportID).
		Update(ctx, db.Values{"completed": true})

	return err
}

func (c ImportFinished) Catch(ctx context.Context, err error) error {
	_, updateErr := db.Table("imports").
		WhereEq("id", c.ImportID).
		Update(ctx, db.Values{"failure": err.Error()})

	return updateErr
}
```

当回调需要批次的任务计数时，例如记录失败的任务数量，其方法也可能在`ctx`后加上`*queue.Batch`。该批次反映了回调运行时的状态：

```go
func (c ImportFinished) Finally(ctx context.Context, batch *queue.Batch) error {
	slog.InfoContext(ctx, "import finished",
		"import", c.ImportID,
		"jobs", batch.TotalJobs,
		"failed", batch.FailedJobs,
	)

	return nil
}
```

链的回调没有批次，因此采用`*queue.Batch`的`Catch`方法会在那里收到 nil。您可以多次拨打`Then`、`Catch`、`Finally`来注册额外的回调。

<a name="chains-and-batches"></a>
### 任务链和批次

一个批次可能包含[任务链](#job-chains)。每个链依次运行其任务，同时与批次中的其他项目并行运行：

```go
_, err := queue.NewBatch(
	queue.NewChain(jobs.ReleasePodcast{PodcastID: 1}, jobs.SendReleaseNotification{PodcastID: 1}),
	queue.NewChain(jobs.ReleasePodcast{PodcastID: 2}, jobs.SendReleaseNotification{PodcastID: 2}),
).Then(jobs.ReleaseFinished{}).Dispatch(r)
```

批次也可能是链内的一个步骤。一旦批次中的每个任务完成，链就会前进：

```go
_, err := queue.NewChain(
	jobs.FlushPodcastCache{},
	queue.NewBatch(jobs.ReleasePodcast{PodcastID: 1}, jobs.ReleasePodcast{PodcastID: 2}),
	queue.NewBatch(
		jobs.SendReleaseNotification{PodcastID: 1},
		jobs.SendReleaseNotification{PodcastID: 2},
	),
).Dispatch(r)
```

如果批次被取消，例如当其中一项任务失败时，外链也会停止。

<a name="adding-jobs-and-cancelling-batches"></a>
### 添加任务和取消批次

批次内的任务可以通过其[尝试](#inside-a-job)向其批次添加更多任务。对于大型导入，您的处理函数可能会使用单个启动任务来分派批处理，该任务会在后台拆分文件，而不是在 HTTP 请求期间构建数千个任务：

```go
// jobs/split_import.go
package jobs

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/queue"
)

type SplitImport struct {
	ImportID int64
}

func (j SplitImport) Handle(ctx context.Context) error {
	total, err := db.Table("imports").WhereEq("id", j.ImportID).Value[int64](ctx, "total_rows")
	if err != nil {
		return err
	}

	attempt := queue.AttemptOf(ctx)
	for from := int64(1); from <= total; from += 100 {
		attempt.AddToBatch(ImportCsv{ImportID: j.ImportID, From: from, To: from + 99})
	}

	return nil
}
```

该批次保持打开状态，直到所有添加的任务也完成。如需取消任务内的批次，请拨打`attempt.CancelBatch()`；工作人员会跳过任何剩余的待处理任务，并且该批次的`Then`回调将不会运行。在任务之外，用`queue.CancelBatch(ctx, batchID)`取消一个批次。

<a name="inspecting-batches"></a>
### 检验批次

使用`queue.FindBatch`按 ID 查找批次并报告其进度，例如在导入页面上。如果不存在匹配批次，则报告 false：

```go
func Show(r *web.Request) *web.Response {
	batch, ok, err := queue.FindBatch(r, queue.BatchID(r.PathValue("batch")))
	switch {
	case err != nil:
		return web.Fail(err)
	case !ok:
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(batch)
}
```

`*queue.Batch`编码为 JSON，其字段旁边带有`processed_jobs`和`progress`，因此您可以将其直接返回到轮询进度条的页面。它保存`TotalJobs`、`PendingJobs`和`FailedJobs`，并提供`Progress()`作为从0到100的百分比，以及`Finished()`和`Cancelled()`。

<a name="batch-failures"></a>
### 批量失败

默认情况下，当批次中的任何任务永久失败时，Laravel 会取消该批次，调用其`Catch`回调，并跳过剩余的任务。要继续处理剩余任务，即使某些任务失败，例如应保持导入的每一行干净的导入，请调用`AllowFailures`：

```go
_, err := queue.NewBatch(importJobs).
	AllowFailures().
	Catch(jobs.ImportFinished{ImportID: importID}).
	Dispatch(r)
```

对于`AllowFailures`、`Catch`回调在第一次失败时运行，而`Then`回调仅在每个失败任务重试并成功后运行。您可以通过`queue:retry-batch`批量重试所有失败的任务。没有`AllowFailures`的批次在第一次失败时会被取消，并且不能以这种方式重试：

```shell
laravel queue:retry-batch 01a1cd68-56b9-78a0-97cb-35ffb6a41b05
```

重试的任务可能会向已完成的批次添加新任务或恢复其链。在这种情况下，批处理将保持打开状态，直到这些任务完成，然后再次运行其`Finally`回调，因此编写`Finally`回调以实现幂等。

<a name="pruning-batches"></a>
### 修剪批次

已完成的批次记录将保留在数据库中，直到您对其进行修剪。 `queue:prune-batches`删除超过24小时前完成的批次。通过`--hours`让它们保持更长的时间，以及[时间表](scheduling.md)每天在`commands/schedule.go`中的命令：

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("queue:prune-batches --hours=48").Daily()
}
```

通过`--unfinished=N`也可以删除早于`N`小时的未完成批次，或者通过`--cancelled=N`来删除已取消的批次。仅修剪您不再计划重试的未完成批次，因为它们的回调一旦删除就永远不会运行。

<a name="running-the-worker"></a>
## 运行工作进程

使用`queue:work`命令启动一个队列worker来开始处理队列任务：

```shell
laravel queue:work
```

工作进程会持续运行，直到您停止它为止，打印每个任务的名称（不带前导`app/`）、其结果和持续时间：

```text
◆ jobs.ProcessPodcast  412.4ms
▲ jobs.SendInvoice retrying  18.2ms
  the payment service timed out
```

由于工作进程是长期存在的进程，因此它们会继续运行开始时的代码，直到重新启动为止。在本地开发时，您可以使用`npm run dev`来代替管理单独的工作终端。它会一起启动您的 Web 服务器、队列工作器、调度程序和 Vite 开发服务器，并在您的 Go 代码或`.env`文件发生更改时重新启动服务器和工作器：

```shell
npm run dev
```

<a name="worker-options"></a>
### 工作进程选项

默认情况下，工作线程处理默认连接上的默认队列。您可以传递特定的连接名称或按优先级顺序列出多个队列。当列出多个队列时，工作线程会先耗尽优先级较高的队列，然后再从优先级较低的队列中提取数据：

```shell
laravel queue:work redis
laravel queue:work --queue=high,default
```

| 选项 | 描述 | 默认 |
| --- | --- | --- |
| `CONNECTION` | 要处理的队列连接 | 默认连接 |
| `--queue=high,default` | 要处理的队列，按优先级顺序 | 连接的默认队列 |
| `--concurrency=4` | 同时处理的任务数 | `1` |
| `--sleep=3` | 当没有可用的任务时再次轮询之前等待的秒数 | `3` |
| `--max-jobs=1000` | 处理这么多任务后退出 | 无限制 |
| `--max-time=3600` | 运行这么多秒后退出 | 无限制 |
| `--stop-when-empty` | 一旦所有监控队列为空就退出 | 关闭 |

在退出之前，工作进程完成当前正在进行的所有工作。

<a name="worker-concurrency"></a>
### 工作线程并发

要在单个工作进程中同时处理多个任务，请传递`--concurrency`：

```shell
laravel queue:work --concurrency=8
```

每个任务都在自己的 goroutine 中运行，因此并发最适合那些花时间等待网络或数据库的任务。您还可以在一台或多台服务器上运行多个工作进程；每份工作仅由一名工作进程担任。

<a name="running-workers-in-production"></a>
### 生产中运行工作进程

在生产中，在进程管理程序（例如 systemd 或 Supervisor）下运行队列工作程序，以便它们在退出时自动重新启动：

```ini
# /etc/systemd/system/app-worker.service
[Unit]
Description=Queue worker
After=network.target

[Service]
WorkingDirectory=/srv/app
ExecStart=/srv/app/app queue:work --concurrency=4
Restart=always
KillSignal=SIGTERM
TimeoutStopSec=150

[Install]
WantedBy=multi-user.target
```

当工作进程收到`SIGTERM`时，它停止申请新工作并等待正在进行的工作完成。将主管的停止超时设置为最长任务的`Timeout`的两倍以上，这样在最后一次尝试中超时的任务仍然有时间运行其`Failed`方法。

如果一个工作人员突然被杀死或其服务器崩溃，另一个工作人员大约一分钟后就会收回其正在进行的工作。中断的运行算作一次尝试。

<a name="laravel-cloud-workers"></a>
### 在 Laravel Cloud 上运行工作进程

当用[管理队列](#laravel-cloud)部署到[Laravel Cloud](https://laravel.com/cloud)时，不需要配置systemd或Supervisor，也不需要手动调整worker集群的大小。 Laravel Cloud 持续监控您的队列，并根据队列深度、任务延迟和吞吐量自动扩展工作线程并发度。

在流量高峰期间，Laravel Cloud 会启动额外的工作人员来在等待时间增加之前排出积压的工作。当您的队列空闲时，工作线程可能会缩小到零，因此您无需为突发之间的空闲计算付费。 Workers 还会在每次部署时自动滚动，Laravel Cloud 仪表板会实时显示队列深度、吞吐量和失败的任务。

<a name="restarting-workers"></a>
### 重启工作进程

由于工作人员不断运行他们开始使用的代码，因此在每次部署时重新启动它们。运行`queue:restart`会通知所有正在运行的工作人员完成当前工作并正常退出，以便您的流程主管可以使用新版本启动它们：

```shell
laravel queue:restart
```

重启信号通过默认的[缓存](cache.md)存储进行协调，因此请使用共享存储，例如`database`或`redis`。

<a name="pausing-queues"></a>
### 暂停队列

要阻止工作人员从特定队列中获取任务而不关闭工作人员（例如在维护期间），请暂停队列。指定`connection:queue`，或者仅传递队列名称来定位默认连接：

```shell
laravel queue:pause database:emails
laravel queue:pause emails
```

工作人员完成所有已在运行的任务，并将新任务保留在暂停队列中不变，直到您使用`queue:continue`恢复它：

```shell
laravel queue:continue database:emails
```

将`--all`传递给`queue:pause`或`queue:continue`以暂停或恢复所有连接上的每个队列。与`queue:restart`一样，暂停状态通过您的默认缓存存储共享。

<a name="counting-jobs"></a>
### 统计任务数

要监控队列深度，请在应用程序的队列上调用`Sizes`，例如从计划的运行状况检查中调用，该检查会在队列备份时提醒您：

```go
sizes, ok, err := queue.From(ctx).Sizes(ctx, "database", "emails")
if err != nil {
	return err
}

if ok {
	slog.InfoContext(ctx, "emails",
		"pending", sizes.Pending,
		"running", sizes.Reserved,
		"total", sizes.Total(),
	)
}
```

`Pending`报告任务已准备好运行，`Delayed`报告任务等待延迟，`Reserved`报告当前正在处理的任务。对于无法计算自己的工作的驱动来说，`ok`是错误的。

<a name="failed-jobs"></a>
## 失败的任务

事情并不总是按计划进行。当任务永久失败时，Laravel 会将其记录在`failed_jobs`表中。运行`queue:failed`来检查失败的任务，按最新的排在前面：

```shell
laravel queue:failed
```

要重试失败的任务，请将其 ID 传递给`queue:retry`，或传递`all`以重试每个失败的任务。重试的任务将被推回其原始连接和队列，并具有新的尝试计数：

```shell
laravel queue:retry 01a1cd68-56b9-7d71-b378-e1ee2d238aa1
laravel queue:retry all
```

重试[唯一任务](#unique-jobs)时，Laravel 会重新获取锁。如果另一次派发已持有该锁，`queue:retry` 会保留失败任务，方便稍后重试。

要删除单个失败的任务，请将其 ID 传递给`queue:forget`。要清除整个表，请运行`queue:flush`，或通过`--hours=48`仅删除超过 48 小时前失败的任务。您可以[时间表](scheduling.md)`queue:flush`保持表易于管理：

```shell
laravel queue:forget 01a1cd68-56b9-7d71-b378-e1ee2d238aa1
laravel queue:flush --hours=48
```

要从队列中删除所有待处理的任务，例如错误排队的电子邮件，请运行`queue:clear`：

```shell
laravel queue:clear database --queue=emails
```

> [!NOTE]
> 当使用[Laravel Cloud 管理的队列](#laravel-cloud)时，永久失败的任务将在 Laravel Cloud 仪表板而不是数据库的`failed_jobs`表中进行跟踪。您可以检查错误详细信息和有效负载，重试单个或批量失败的任务，以及直接从仪表板删除失败的记录，而无需对服务器运行命令。

<a name="events"></a>
## 事件

工作进程在处理任务时调度[事件](events.md)，因此您可以记录任务需要多长时间或向您自己的服务报告失败的任务。 `queue.JobProcessed`和`queue.JobFailed`都有一个描述任务的`queue.JobInfo`类型的`Job`字段：其`ID`、`Name`、`Connection`、`Queue`和`Attempt`号，从1开始。

每次尝试使用`Duration`和`Outcome`后都会触发`JobProcessed`，这是`queue.Succeeded`、`queue.Released`、`queue.Deleted`、`queue.Debounced`、`queue.MissingModels`、`queue.Retrying`或`queue.Failed`之一。由于[模型的行被删除](#models-in-jobs)报告`queue.MissingModels`而被工作人员删除的任务，因此您可以对这些任务进行计数或发出警报，而不会导致它们失败。例如，只要任务时间超过 30 秒，此监听器就会记录警告：

```go
// listeners/warn_about_slow_jobs.go
package listeners

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/queue"
)

func WarnAboutSlowJobs(ctx context.Context, e queue.JobProcessed) error {
	if e.Duration > 30*time.Second {
		slog.WarnContext(ctx, "slow job",
			"job", e.Job.Name,
			"queue", e.Job.Queue,
			"duration", e.Duration,
		)
	}

	return nil
}
```

将`listeners.All`中的监听器注册到`laravel.Listen(WarnAboutSlowJobs)`中。没有什么等待这些监听器，因此工作线程会记录它们返回的任何错误。

一旦任务永久失败，在其`Failed`方法运行后，`JobFailed`就会触发。因为工作人员已经记录了失败的任务，所以当您需要自定义警报或指标时，请监听`JobFailed`。除`Job`外，还提供`Err`，您可以用`errors.AsType`或`errors.Is`查看：

```go
func NotifyOnJobFailure(ctx context.Context, e queue.JobFailed) error {
	reason := "failed"
	if _, ok := errors.AsType[*queue.TimeoutError](e.Err); ok {
		reason = "timed out"
	} else if _, ok := errors.AsType[*queue.MissingModelsError](e.Err); ok {
		reason = "lost its models"
	}

	slog.ErrorContext(ctx, "job "+reason,
		"id", e.Job.ID,
		"job", e.Job.Name,
		"queue", e.Job.Queue,
		"attempt", e.Job.Attempt,
		"error", e.Err,
	)

	return nil
}
```

您可能在`Err`上匹配到的常见错误类型包括：

| 错误类型 | 原因 |
| --- | --- |
| `*queue.TimeoutError` | 尝试超出了任务的配置`Timeout` |
| `*queue.MissingModelsError` | 在运行`FailWhenMissingModels`的任务之前，[模型场](#models-in-jobs)的数据库行被删除 |
| `*queue.PanicError` | 任务触发 panic |
| `*rate.TooManyAttemptsError` | 限速任务在其`RetryFor`窗口到期之前无法运行 |
| 应用程序错误 | 任何从`Handle`返回或传递到`queue.Fail(err)`的错误 |

`sync`连接和`DispatchSync`不调度这些事件。

<a name="writing-a-driver"></a>
## 编写驱动程序

软件包可以通过添加自定义驱动程序来支持其他队列后端，例如 Cloudflare 队列。实现`queue.Driver`来推送、预留、清理任务，`queue.Reserved`管理每个预留任务的租用和完成。 Laravel 的工作线程处理重试、超时和失败的任务记录，每`queue.Heartbeat`次更新活动预留，持续时间`queue.Lease`，因此驱动程序仅管理任务存储和预留。

以下是 Cloudflare Queues 的 HTTP Pull API 的示例驱动程序，使用 Laravel 的[HTTP客户端](http-client.md)：

```go
// cloudflare/driver.go
package cloudflare

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/queue"
)

type Driver struct {
	accountID string
	token     string
	http      *httpclient.Client
}

func New(accountID, token string) *Driver {
	return &Driver{accountID: accountID, token: token, http: httpclient.New(httpclient.Options{})}
}

func (d *Driver) queueAPI(queue string) *httpclient.Client {
	endpoint := fmt.Sprintf(
		"https://api.cloudflare.com/client/v4/accounts/%s/queues/%s",
		d.accountID,
		queue,
	)

	return d.http.
		BaseURL(endpoint).
		Token(d.token).
		AcceptJSON().
		EnsureSuccessful()
}

type pullResult struct {
	Result struct {
		Messages []struct {
			Body     string `json:"body"`
			Attempts int    `json:"attempts"`
			LeaseID  string `json:"lease_id"`
		} `json:"messages"`
	} `json:"result"`
}

type ackResult struct {
	Result struct {
		AckCount   int `json:"ackCount"`
		RetryCount int `json:"retryCount"`
	} `json:"result"`
}

func (d *Driver) Push(ctx context.Context, queue string, payload []byte, delay time.Duration) error {
	_, err := d.queueAPI(queue).
		JSON(map[string]any{
			"body":          string(payload),
			"content_type":  "text",
			"delay_seconds": int(delay.Seconds()),
		}).
		Post(ctx, "/messages")

	return err
}

func (d *Driver) Reserve(ctx context.Context, queues []string) (queue.Reserved, error) {
	for _, name := range queues {
		res, err := d.queueAPI(name).
			JSON(map[string]any{
				"batch_size":            1,
				"visibility_timeout_ms": queue.Lease.Milliseconds(),
			}).
			Post(ctx, "/messages/pull")
		if err != nil {
			return nil, err
		}

		pulled, err := res.JSON[pullResult]()
		if err != nil {
			return nil, err
		}

		if len(pulled.Result.Messages) > 0 {
			message := pulled.Result.Messages[0]

			return &Job{
				driver:   d,
				queue:    name,
				payload:  []byte(message.Body),
				attempts: message.Attempts,
				leaseID:  message.LeaseID,
			}, nil
		}
	}

	return nil, nil
}

func (d *Driver) Clear(ctx context.Context, queue string) (int64, error) {
	_, err := d.queueAPI(queue).
		JSON(map[string]any{"delete_messages_permanently": true}).
		Post(ctx, "/purge")

	return 0, err
}

type Job struct {
	driver   *Driver
	queue    string
	payload  []byte
	attempts int
	leaseID  string
}

func (j *Job) Queue() string   { return j.queue }
func (j *Job) Payload() []byte { return j.payload }
func (j *Job) Attempts() int   { return j.attempts }

func (j *Job) Renew(ctx context.Context) (bool, error) {
	// Cloudflare Queues sets the visibility window on pull rather than renewing per lease...
	return true, nil
}

func (j *Job) Delete(ctx context.Context) (bool, error) {
	acked, err := j.ack(ctx, map[string]any{
		"acks": []map[string]any{{"lease_id": j.leaseID}},
	})

	return acked.Result.AckCount > 0, err
}

func (j *Job) Release(ctx context.Context, delay time.Duration) (bool, error) {
	acked, err := j.ack(ctx, map[string]any{
		"retries": []map[string]any{{
			"lease_id":      j.leaseID,
			"delay_seconds": int(delay.Seconds()),
		}},
	})

	return acked.Result.RetryCount > 0, err
}

func (j *Job) ack(ctx context.Context, body map[string]any) (ackResult, error) {
	res, err := j.driver.queueAPI(j.queue).JSON(body).Post(ctx, "/messages/ack")
	if err != nil {
		return ackResult{}, err
	}

	return res.JSON[ackResult]()
}
```

如果预约失效并且另一位工作进程认领了该任务，则从`Renew`、`Delete`或`Release`返回 false，这会告诉当前工作进程停止接触该任务。如果您的后端记录任务本身失败，您还可以对批量推送实施`queue.BulkPusher`，对报告`queue.Sizes`实施`queue.Sizer`，对预留任务实施`queue.Failer`。

在`bootstrap/app.go`中的选项的`Register`函数（或包的`Register`方法）中添加使用您的驱动程序的连接，读取您的驱动程序期望从`app.Env()`中获得的任何设置：

```go
// bootstrap/app.go
Register: func(app *laravel.Registrar) error {
	app.QueueConnection("cloudflare", queue.Connection{
		Driver: cloudflare.New(
			app.Env().String("CLOUDFLARE_ACCOUNT_ID"),
			app.Env().String("CLOUDFLARE_API_TOKEN"),
		),
		Queue: "emails-queue-id",
	})

	return nil
},
```

设置`QUEUE_CONNECTION=cloudflare`为默认连接。一个包用`Registrar.Jobs`列出了它自己的工作类型，旁边是应用程序的`Options.Jobs`。

要检查您的驱动程序是否遵守工作人员所依赖的合同，请在驱动程序测试中针对真实后端运行`queuetest.TestDriver`：

```go
func TestTheDriverKeepsTheContract(t *testing.T) {
	driver := cloudflare.New(
		os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		os.Getenv("CLOUDFLARE_API_TOKEN"),
	)

	queuetest.TestDriver(t, driver)
}
```

> [!NOTE]
> Laravel 在应用程序的生命周期内在每个调度和每个工作协程中共享每个连接的驱动程序值，因此它的方法对于并发使用必须是安全的。基于 TCP 协议构建的驱动程序应该保存一个连接池或一个重新连接的客户端，而基于 HTTP 客户端构建的驱动程序应该保存一个来自`httpclient.New`的客户端，如示例所示，它在请求之间重用其连接。

<a name="testing"></a>
## 测试

在测试分派任务的代码时，您通常希望验证正确的任务是否已排队但不执行它，然后独立测试任务的逻辑。

在测试中，Laravel 默认将所有任务路由到`sync`连接，即使任务、链、批处理或排队通知指定另一个连接也是如此。除非您模拟队列，否则调度的任务会立即执行。对于[针对真实队列进行测试](#testing-the-worker)，给测试一个与`laraveltest.Queue`的队列连接。

<a name="faking-the-queue"></a>
### 使用队列测试替身

使用测试的客户端调用`queuetest.New`来拦截分派的任务，而不推送或执行它们，然后对返回的假进行断言：

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/jobs"
	"app/models"
	"app/tests"
)

func TestUploadingAPodcastQueuesItForProcessing(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/podcasts", url.Values{"title": {"Episode 1"}}).AssertRedirect("/podcasts")

	podcast, err := model.Query[models.Podcast]().WhereEq("title", "Episode 1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	queued.AssertPushed[jobs.ProcessPodcast]()
	queued.AssertPushedTimes[jobs.ProcessPodcast](1)

	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessPodcast]) bool {
		return job.Job.PodcastID == podcast.ID && job.Delay == 0
	})
}
```

匹配函数接收`queuetest.Job`，它将任务及其`ID`、`Connection`、`Queue`和`Delay`保存在`Job`中。 `Connection`反映了调度时请求的连接，`Delay`是`time.Duration`，所以可以直接比较，如`job.Delay == 10*time.Minute`。您还可以使用`AssertNotPushed[T]()`进行断言，它采用相同的可选匹配函数，并且`AssertNothingPushed()`和`Pushed[T]()`返回某种类型的记录任务。

测试替身会等到数据库事务提交后再记录任务，也会跟踪[唯一任务](#unique-jobs)，无需在应用缓存中加锁。它会像真实队列一样存储并读取每个任务，因此无法入队的任务会立即导致测试失败。

要仅模拟特定的工作类型，或模拟除某些工作之外的所有内容，请传递`queuetest.Only`或`queuetest.Except`以及每种类型的值。不模拟的工作正常调度：

```go
queued := queuetest.New(client, queuetest.Only(jobs.ProcessPodcast{}))
queued := queuetest.New(client, queuetest.Except(jobs.SendInvoice{}))
```

<a name="testing-a-job"></a>
### 测试队列任务

要直接测试任务的`Handle`方法，请使用`client.Attempt`执行一次尝试并对结果进行断言。例如，此测试验证[`ProcessPodcast` 工作](#releasing-deleting-and-failing)在上传未完成时是否自行释放：

```go
func TestUploadingPodcastsAreReleased(t *testing.T) {
	client := tests.New(t)

	podcast := models.Podcast{Title: "Episode 1"}
	if err := model.Create(client.Context(), &podcast); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.ProcessPodcast{PodcastID: podcast.ID}).
		AssertReleasedAfter(30 * time.Second)
}
```

该任务将像在工作进程上一样运行到其[中间件](#job-middleware)，并到达测试应用程序的[服务](#services-in-jobs)。要测试一项收取发票而不向任何人收费的任务，请将计费客户端替换为与虚假提供商对话的客户端，如[替换依赖项](testing.md#replacing-dependencies)所示：

```go
client := tests.New(t)
services.From(client.Context()).Billing = fakeBilling

client.Attempt(jobs.ChargeInvoice{InvoiceID: 42}).AssertSucceeded()
```

通过`queuetest.Number(3)`来模拟`Number()`的特定重试次数。可用的结果断言包括`AssertSucceeded`、`AssertReleased`、`AssertReleasedAfter`、`AssertDeleted`、`AssertFailed`和`AssertFailedWith(target)`，用`errors.Is`检查错误。测试尝试运行一次，无需重试或调用`Failed`。

<a name="testing-chains"></a>
### 测试链

[队列测试替身](#faking-the-queue)记录每个链及其第一个任务。使用`AssertChained`与第一个任务的类型和每个链接任务类型的值来验证链的顺序：

```go
queued := queuetest.New(client)

client.Post("/orders/42/ship", nil).AssertRedirect("/orders/42")

queued.AssertChained[jobs.ShipOrder](jobs.RecordShipment{}, jobs.UpdateInventory{})
```

要检查链中后续任务的有效负载，请读取记录任务的`AssertPushed`内的`Chain`：

```go
queued.AssertPushed(func(job queuetest.Job[jobs.ShipOrder]) bool {
	if len(job.Chain) == 0 {
		return false
	}

	next, ok := job.Chain[0].(jobs.RecordShipment)

	return ok && next.OrderID == 42
})
```

`AssertPushedWithoutChain[T]()`检查任务是否是单独分派的，后面没有链。

要测试[动态修改其链](#adding-jobs-to-the-chain)的任务，请使用[`client.Attempt`](#testing-a-job)运行它，然后使用每个添加的任务类型的值（按照它们运行的顺序）调用`AssertChained`。结果的`Chained`字段保存的是添加的任务本身，因此您可以检查它们的字段：

```go
client.Attempt(jobs.ProcessPodcast{PodcastID: podcast.ID}).
	AssertSucceeded().
	AssertChained(jobs.TranscribePodcast{}, jobs.NotifyHosts{}, jobs.UpdatePodcastFeed{})
```

<a name="testing-batches"></a>
### 测试任务批次

[队列测试替身](#faking-the-queue)拦截已分派的批次，而不写入批次表或执行其任务。用`AssertBatched`对已发送批次进行断言：

```go
queued := queuetest.New(client)

client.Post("/imports/7/start", nil)

queued.AssertBatched(func(batch queue.Batched) bool {
	if batch.Name != "Import CSV" || len(batch.Jobs) != 3 {
		return false
	}

	first, ok := batch.Jobs[0].(jobs.ImportCsv)

	return ok && first.From == 1 && first.To == 100
})
```

在 match 函数中，您还可以检查批次的`Then`、`Catch`、`Finally`回调和`AllowFailures`。致电`queued.AssertBatchCount(n)`查看已发送了多少批次，或致电`queued.AssertNothingBatched()`确认没有发送任何批次。

要直接检查批次中的任务，可以用 `AssertBatchedJob` 或 `AssertBatchedJobTimes`。它们会遍历所有已派发的批次并展开其中的任务链，无需自行访问 `batch.Jobs` 或拆解任务链。

```go
queued.AssertBatchedJob[jobs.ImportCsv]()
queued.AssertBatchedJobTimes[jobs.ImportCsv](3)

queued.AssertBatchedJob(func(job jobs.ImportCsv) bool {
	return job.From == 1 && job.To == 100
})
```

也可以使用 `BatchedJobs[T]()` 按派发顺序获取所有批次中指定类型的任务。

测试替身不会执行批次回调。测试回调时，可使用`client.Context()`直接调用对应方法；如果该方法需要`*queue.Batch`，则自己构造一个：

```go
batch := &queue.Batch{TotalJobs: 3}

if err := (jobs.ImportFinished{ImportID: 7}).Finally(client.Context(), batch); err != nil {
	t.Fatal(err)
}
```

要测试向其批次添加任务或取消任务的任务，请将`queuetest.InBatch()`传递给`client.Attempt`，然后读取结果的`AddedToBatch`或调用`AssertBatchCancelled()`。例如，此测试检查[`SplitImport`](#adding-jobs-and-cancelling-batches)是否为导入 300 行添加了三个任务，并且`ImportCsv`在导入被删除后取消其批次：

```go
// Import 7 has 300 rows...

result := client.Attempt(jobs.SplitImport{ImportID: 7}, queuetest.InBatch()).AssertSucceeded()

if len(result.AddedToBatch) != 3 {
	t.Fatalf("SplitImport added %d jobs, want 3", len(result.AddedToBatch))
}

client.Attempt(jobs.ImportCsv{ImportID: 404, From: 1, To: 100}, queuetest.InBatch()).
	AssertBatchCancelled()
```

<a name="testing-the-worker"></a>
### 测试工作进程

要端到端测试任务，请在测试数据库中运行迁移，并将任务发送到带有`laraveltest.Queue`的`database`连接。然后任务在`jobs`表中等待，而不是在调度时运行，直到测试运行工作线程：

```go
func TestQueuedPodcastsAreProcessed(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"))

	if _, err := queue.Dispatch(client.Context(), jobs.ProcessPodcast{PodcastID: 42}); err != nil {
		t.Fatal(err)
	}

	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 0)
}
```
