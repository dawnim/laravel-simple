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
    - [任务名称](#job-names)
- [派发任务](#dispatching-jobs)
    - [连接、队列和延迟](#connections-queues-and-delays)
    - [数据库事务](#database-transactions)
    - [同步派发](#synchronous-dispatching)
    - [批量派发任务](#dispatching-jobs-in-bulk)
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

<a name="introduction"></a>
## 简介

上传播客后转码、批量发送邮件等操作都不适合让用户等待。队列允许你将这些操作作为任务延后执行：应用可以立即响应，由独立的队列工作进程在后台处理任务。

Laravel 提供跨数据库、Redis、Amazon SQS 和 Laravel Cloud 托管队列的统一排队 API。每个任务都是一个具有异步`handle`方法的结构，该方法在工作进程通过`laravel queue:work`拾取它时运行。

对于不需要重新启动后仍然存在的轻量级工作，[`task::background`](tasks.md#managed-background-work)在当前进程中运行，无需队列。要对事件监听器进行排队，请使用[队列监听器](events.md#queued-listeners)。

<a name="connections-and-queues"></a>
### 连接和队列

在分派任务之前，了解连接和队列之间的区别非常重要。连接是保存任务的后端，例如数据库或 Redis 服务器。队列是连接上任务的命名列表，并且一个连接可以有任意数量的任务。

当您在未指定队列的情况下分派任务时，它将被推送到连接的`default`队列中。使用单独的队列可以让您确定工作的优先级。例如，您可以将紧急任务推送到`high`队列并指示您的工作进程首先处理它们：

```shell
laravel queue:work --queue=high,default
```

<a name="configuration"></a>
## 配置

默认情况下，Laravel 使用`database`队列连接并将队列任务存储在默认数据库连接上的`jobs`表中。您可以选择不同的连接或通过环境变量自定义默认设置：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `QUEUE_CONNECTION` | 默认连接 | `database` |
| `DB_QUEUE_CONNECTION`, `DB_QUEUE_TABLE`, `DB_QUEUE` | `database`连接的数据库连接、表、默认队列 | 默认数据库连接`jobs`、`default` |
| `REDIS_QUEUE_CONNECTION`, `REDIS_QUEUE` | `redis`连接的Redis连接和默认队列 | `default`和`default` |
| `DB_QUEUE_FAILED_CONNECTION`, `DB_QUEUE_FAILED_TABLE` | [失败的任务](#failed-jobs)存放的地方 | 默认数据库连接和`failed_jobs` |

[Amazon SQS](#amazon-sqs)和[Laravel Cloud](#laravel-cloud)连接有自己的环境变量。

<a name="drivers"></a>
### 驱动

Laravel 包含几个内置队列驱动程序：

| 驱动 | 行为 |
| --- | --- |
| `database` | 将任务存储在您的[数据库连接](database.md)之一的[表](#the-jobs-table)中 |
| `redis` | 将任务存储在[Redis](#redis)中。需要`redis`功能 |
| `sqs` | 将任务推送到[Amazon SQS](#amazon-sqs)个队列。需要`sqs`功能 |
| `cloud` | 将任务推至[Laravel Cloud 的托管队列](#laravel-cloud)。需要`sqs`功能 |
| `sync` | 立即在当前进程中运行每个任务并从调度返回任何错误 |
| `discard` | 丢弃已分派的任务而不运行它们 |

当您不想运行单独的工作程序时，`sync`驱动程序在本地开发期间非常有用，Laravel 在测试中默认使用它。要完全禁用排队工作，请设置`QUEUE_CONNECTION=discard`。

<a name="the-jobs-table"></a>
### 任务表

`database`驱动程序将队列任务存储在`jobs`表中，并将[失败的任务](#failed-jobs)永久移动到`failed_jobs`表，以便您可以稍后检查并重试它们。新应用程序在其`create_jobs_table`迁移中创建两个表以及[任务批次](#job-batches)表，其中仅包含`queue::tables!`宏：

```rust
// database/migrations/0001_01_01_000002_create_jobs_table.rs
laravel::queue::tables!();
```

在分派任务之前运行迁移：

```shell
laravel migrate
```

如果自定义`DB_QUEUE_TABLE`或`DB_QUEUE_FAILED_TABLE`，请将宏替换为它所代表的迁移，并更改表名称以匹配：

```rust
// database/migrations/0001_01_01_000002_create_jobs_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("jobs", |table| {
            table.id();
            table.string("queue").index();
            table.long_text("payload");
            table.integer("attempts").default(0);
            table.timestamp("reserved_at").nullable();
            table.timestamp("available_at");
            table.timestamp("created_at");
        })
        .await?;

    tx.schema()
        .create("failed_jobs", |table| {
            table.id();
            table.string("job_id").length(36).unique();
            table.string("connection");
            table.string("queue");
            table.long_text("payload");
            table.long_text("error");
            table.timestamp("failed_at");

            table.index(["connection", "queue", "failed_at"]);
        })
        .await?;

    tx.schema()
        .create("job_batches", |table| {
            table.string("id").length(36).primary();
            table.string("name").nullable();
            table.integer("total_jobs");
            table.integer("pending_jobs");
            table.integer("failed_jobs");
            table.long_text("options");
            table.timestamp("created_at");
            table.timestamp("cancelled_at").nullable();
            table.timestamp("finished_at").nullable();
        })
        .await?;

    tx.schema()
        .create("job_batch_jobs", |table| {
            table.string("batch_id").length(36);
            table.string("job_id").length(36);
            table.string("status").length(16);

            table.primary(["batch_id", "job_id"]);
        })
        .await
}
```

无论您使用哪个队列驱动程序，永久失败的任务都会写入`failed_jobs`，除了[Laravel Cloud](#laravel-cloud)，托管队列将失败的任务存储在 Laravel Cloud 仪表板中，以便您可以在那里检查、重试或删除它们。如果您希望放弃失败的任务而不是存储它们，请在[你的队列配置](#defining-your-own-connections)中将`queue.failed`设置为`FailedJobs::Discard`：

```rust
use laravel::config::queue::FailedJobs;

queue.failed = FailedJobs::Discard;
```

<a name="redis"></a>
### Redis

要将队列任务存储在Redis中，请在`Cargo.toml`中启用Laravel的`redis`功能，配置[Redis连接](redis.md)，并设置`QUEUE_CONNECTION=redis`：

```toml
laravel-rust = { version = "0.1", features = ["database-postgres", "redis"] }
```

将队列任务存储在与[缓存](cache.md)不同的 Redis 数据库中，因为刷新缓存会清除该数据库中的每个键。默认情况下，`default`Redis 连接使用数据库 0，`cache`连接使用数据库 1。如果您的`REDIS_URL`指定了数据库编号，则两个连接共享该数据库编号，因此您应该为队列配置专用的 Redis 连接。由于 Laravel 不为队列键添加前缀，因此单独的应用程序应使用自己的 Redis 服务器。

<a name="blocking"></a>
#### 阻塞

默认情况下，空闲工作线程在轮询新任务之前会休眠`--sleep`秒。使用`block_for`，工作进程会在该持续时间内阻塞 Redis，并在被推送时立即申请一份工作。在[你的队列配置](#defining-your-own-connections)中配置`block_for`：

```rust
use laravel::config::queue::RedisQueue;

queue.add_connection("redis", RedisQueue::from_env(env).block_for(5.seconds()));
```

Redis 集群不支持`block_for`。

<a name="amazon-sqs"></a>
### Amazon SQS

要使用[Amazon SQS](https://aws.amazon.com/sqs/)作为队列，请在`Cargo.toml`中启用Laravel的`sqs`功能并设置`QUEUE_CONNECTION=sqs`：

```toml
laravel-rust = { version = "0.1", features = ["database-postgres", "sqs"] }
```

您可以使用以下环境变量配置`sqs`连接：

| 变量 | 描述 | 默认 |
| --- | --- | --- |
| `AWS_DEFAULT_REGION` | AWS 区域 | AWS SDK解析的区域，如`AWS_REGION` |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` | AWS 凭证 | 由 AWS SDK 解析的凭证，例如容器的 IAM 角色 |
| `SQS_PREFIX` | 您的队列的基础 URL，例如`https://sqs.us-east-1.amazonaws.com/123456789012` | 按名称查找每个队列的 URL |
| `SQS_SUFFIX` | 每个队列名称后添加后缀，如`-production` | 无 |
| `SQS_QUEUE` | 连接的默认队列 | `default` |
| `AWS_ENDPOINT_URL_SQS` | 自定义 SQS 端点，例如本地模拟器 | 该区域的 AWS 终端节点 |
| `SQS_OVERFLOW_ENABLED`, `SQS_OVERFLOW_STORE` | 将超出 SQS 限制的有效负载存储在缓存存储中 | 关闭，使用默认缓存存储 |

每个队列名称直接映射到一个 SQS 队列。通过上面的前缀和后缀，`emails`队列解析为`https://sqs.us-east-1.amazonaws.com/123456789012/emails-production`。由于 Laravel 不会自动创建 SQS 队列，因此请先在 AWS 中创建它们。要启用长轮询以便空闲工作进程有效地等待新任务，请将 AWS 中每个队列的接收消息等待时间配置为最多 20 秒。

您可以派遣延迟超过 SQS 15 分钟限制的工作； Laravel 保留它们直到它们到期。因为来自 SQS 的失败任务会写入[`failed_jobs`表](#the-jobs-table)，所以`sqs`驱动程序需要数据库功能，除非您放弃失败的任务。

<a name="fifo-queues"></a>
#### 先进先出队列

任何以`.fifo`结尾的队列名称都被视为 SQS FIFO 队列，按照调度顺序一次处理每个消息组中的一个任务。当设置`SQS_SUFFIX`时，Laravel 将其插入到`.fifo`之前，因此`orders.fifo`变成`orders-production.fifo`。使用`on_group`指定消息组；分配的任务没有共享一个组：

```rust
use laravel::prelude::*;

pub async fn ship(Params(order_id): Params<i64>) -> laravel::Result<Redirect> {
    let order = Order::find_or_fail(order_id).await?;

    ShipOrder { order_id }
        .dispatch()
        .on_queue("orders.fifo")
        .on_group(format!("customer-{}", order.customer_id))
        .await?;

    Ok(Redirect::back())
}
```

SQS FIFO 队列会删除重复数据删除 ID 与过去五分钟内调度的另一个任务匹配的任何任务。默认情况下，Laravel 为每个调度生成一个唯一的 ID，因此重复的调度会单独运行。要删除重复任务，请传递您自己的`deduplication_id`：

```rust
ShipOrder { order_id }
    .dispatch()
    .on_queue("orders.fifo")
    .deduplication_id(format!("ship-order-{order_id}"))
    .await?;
```

SQS FIFO 队列不支持每条消息延迟，因此将延迟任务分派到标准队列。

<a name="large-payloads"></a>
#### 大有效载荷

SQS 消息限制为 1 MiB，分派更大的任务会返回错误。如需支持更大负载，请设置`SQS_OVERFLOW_ENABLED=true`。然后，超大的有效负载将存储在您的[缓存](cache.md)存储中，而 SQS 消息仅携带缓存密钥。设置`SQS_OVERFLOW_STORE`选择具体存储后端，或者省略它使用默认存储后端。确保您使用共享缓存存储，例如`database`或`redis`，以便所有工作进程都可以读取有效负载。

<a name="laravel-cloud"></a>
### Laravel Cloud

在[Laravel Cloud](https://cloud.laravel.com)上，托管队列提供完全托管、自动扩展的队列基础设施，且 AWS 设置为零。由于托管队列会自动扩展以吸收突然爆发的任务，因此您无需自行配置 SQS 队列、管理 IAM 凭证或调整队列服务器的大小。具有托管队列的应用程序会自动接收预配置的`cloud`连接；启用`sqs`功能并设置`QUEUE_CONNECTION=cloud`将其用作默认连接。

托管队列由 SQS 支持，因此它们支持所有[`sqs` 驱动](#amazon-sqs)功能，包括[先进先出队列](#fifo-queues)和[大有效载荷](#large-payloads)。您可以从 Laravel Cloud 的队列设置或使用`CLOUD_QUEUE_OVERFLOW_ENABLED`和`CLOUD_QUEUE_OVERFLOW_STORE`启用负载溢出。 Laravel Cloud 仪表板跟踪每个任务的进度并存储永久失败的任务，而不是将它们写入您的`failed_jobs`表，允许您直接从仪表板检查、重试或删除失败的任务。

<a name="defining-your-own-connections"></a>
### 定义您自己的连接

当您需要额外的连接时，例如将其任务存储在`reporting`数据库连接上的`report_jobs`表中的`reports`连接，请创建`src/config/queue.rs`[配置文件](configuration.md#config-files)。从`Queue::from_env`开始继承默认连接并添加您自己的连接。多个连接可能共享具有不同设置的同一驱动程序：

```rust
// src/config/queue.rs
use laravel::config::queue::{DatabaseQueue, Queue};
use laravel::config::{self, Env};

#[config::section]
fn queue(env: &Env) -> Queue {
    let mut queue = Queue::from_env(env);

    queue.add_connection(
        "reports",
        DatabaseQueue::new()
            .connection("reporting")
            .table("report_jobs")
            .queue("reports"),
    );

    queue
}
```

然后将文件添加到`src/config/mod.rs`：

```rust
mod queue;
```

然后您可以按名称将任务分派到连接，如[连接、队列和延迟](#connections-queues-and-delays)所示。

<a name="creating-jobs"></a>
## 创建任务

任务是派生`Queueable`的结构体，与包含其`handle`方法的`#[job]`实现配对。您可以将任务放置在任意模块中，例如`src/jobs/`； Laravel 会自动发现它们，因此无需注册任何内容。

例如，考虑一个播客发布应用程序，该应用程序在发布每个上传的剧集之前对其进行处理。该任务接收播客的 ID 并在运行时加载`Podcast`模型：

```rust
// src/jobs/process_podcast.rs
use laravel::queue::{Queueable, job};

use crate::models::Podcast;

#[derive(Queueable)]
pub struct ProcessPodcast {
    pub podcast_id: i64,
}

#[job]
impl ProcessPodcast {
    async fn handle(self) -> laravel::Result<()> {
        let podcast = Podcast::find_or_fail(self.podcast_id).await?;

        // Process the uploaded podcast...

        Ok(())
    }
}
```

因为队列任务会被序列化，直到工作进程执行它们，所以任务应该携带纯数据或[模型](#models-in-jobs)，而不是数据库连接或打开的文件句柄。

`handle`消耗`self`并返回`()`或`laravel::Result<()>`。除了`self`之外，它可以按任意顺序接受[服务](container.md)经`Inject<T>`，[配置部分](configuration.md#your-own-config-sections)经`Section<T>`，以及当前的[`&Attempt`](#inside-a-job)：

```rust
use laravel::container::Inject;
use laravel::queue::job;

use crate::models::Podcast;
use crate::services::AudioProcessor;

#[job]
impl ProcessPodcast {
    async fn handle(self, processor: Inject<AudioProcessor>) -> laravel::Result<()> {
        let podcast = Podcast::find_or_fail(self.podcast_id).await?;

        processor.process(&podcast).await?;

        Ok(())
    }
}
```

每个任务都在新的[应用上下文](context.md)中执行，因此像`config`、`resolve`、URL 生成和`once`这样的助手都可以工作，尽管没有 HTTP 请求或会话。 Laravel 将调度时存在的任何[上下文值](context.md#adding-to-the-context)（例如活动租户）传播到任务的执行上下文中。

<a name="models-in-jobs"></a>
### 任务中的模型

任务可以直接将模型存储为字段，而不是自己存储 ID 并加载记录。分派时，Laravel 仅序列化每个模型的主键。在`handle`运行之前，工作进程会从数据库重新加载模型，以便您的任务始终使用新数据：

```rust
// src/jobs/process_podcast.rs
use laravel::queue::{Queueable, job};

use crate::models::Podcast;

#[derive(Queueable)]
pub struct ProcessPodcast {
    pub podcast: Podcast,
}

#[job]
impl ProcessPodcast {
    async fn handle(self) -> laravel::Result<()> {
        // Process self.podcast...

        Ok(())
    }
}
```

调度时直接传模型即可，如`ProcessPodcast { podcast }.dispatch().await?`。 `Option<Podcast>`和`Vec<Podcast>`字段还存储密钥并在任务运行时重新加载模型。关系不是序列化的，因此加载`handle`需要的任何关系，例如`self.podcast.load(Podcast::episodes).await?`。

如果任务运行时模型的行不再存在，工作进程将删除该任务而不运行它。例如，没有理由处理其作者已删除的播客，并且重试该任务无论如何也无法恢复该记录。工作进程在`info`级别记录以这种方式删除的每个任务，命名丢失的模型及其键，并且该任务的[`JobProcessed`](#events)事件报告`MissingModels`结果。对于`Vec<Podcast>`字段，工作进程忽略已删除的记录并使用剩余模型运行任务。

当删除的任务是[链条](#job-chains)的一部分时，链的其余部分不会运行，并且不会调用[链`catch`回调](#chain-failures)，因为没有任务失败。在[批次](#job-batches)中，任务及其链的其余部分被视为已跳过，因此该批处理仍然可以完成并运行其`then`回调。

如果删除的记录意味着出现问题，例如发票永远不会消失的付款任务，或者必须撤消`catch`中先前步骤的链，请添加`fail_when_missing_models`以使任务永久失败，并出现`MissingModels`错误：

```rust
#[job(fail_when_missing_models)]
impl ChargeInvoice {
    // ...
}
```

即使使用`fail_when_missing_models`，失败任务的`failed`钩子也不会运行，因为工作进程无法加载任务的模型来传递给它。

<a name="job-names"></a>
### 任务名称

Laravel 将每个任务的名称记录在队列有效负载中，并在工作线程执行任务时通过该名称解析任务类型。默认情况下，名称是类型的模块路径，例如`app::jobs::ProcessPodcast`。如果重命名或移动结构，队列中已有的任务将无法解析。为了在重构过程中保持任务标识符的稳定性，请指定一个显式名称：

```rust
#[job(name = "podcasts.process")]
impl ProcessPodcast {
    // ...
}
```

队列中已有的任务保留它们序列化时使用的字段。添加新字段时，用`#[serde(default)]`注释，这样之前队列任务仍然会反序列化。重命名字段时，用`#[serde(alias = "...")]`保留以前的名称：

```rust
#[derive(Queueable)]
pub struct TranscribeEpisode {
    #[serde(alias = "podcast_id")]
    pub episode_id: i64,
    #[serde(default)]
    pub include_timestamps: bool,
}
```

如果您向作业结构体添加新的模型字段，请在使用`#[serde(default)]`时将其包装在`Option`或`Vec`中，因为模型本身没有默认值。

<a name="dispatching-jobs"></a>
## 派发任务

一旦你定义了一个任务，通过调用`#[job]`生成的`dispatch`方法来调度它并等待它。默认情况下，等待会将任务推送到默认队列连接上。此处理函数创建一个播客并将其排队以进行后台处理：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::jobs::ProcessPodcast;

#[laravel::input]
#[validate(anyone)]
pub struct NewPodcast {
    #[validate(required, max_length(255))]
    title: String,
}

pub async fn store(Valid(form): Valid<NewPodcast>) -> laravel::Result<Redirect> {
    let podcast = create!(Podcast { title: &form.title }).await?;

    ProcessPodcast { podcast }.dispatch().await?;

    Ok(Redirect::to("/podcasts"))
}
```

等待`dispatch`返回任务的`JobId`，与`attempt.id()`和[失败的任务](#failed-jobs)命令公开的ID相匹配。您可以从路由处理函数、控制台命令、计划任务、事件监听器或其他任务分派任务。

<a name="connections-queues-and-delays"></a>
### 连接、队列和延迟

在等待调度之前，您可以指定连接、选择队列或延迟任务可用时：

```rust
ProcessPodcast { podcast }
    .dispatch()
    .on_connection("redis")
    .on_queue("podcasts")
    .delay(10.minutes())
    .await?;
```

`delay`接受持续时间跨度、`Timestamp`或`ZonedDateTime`。 `sync`连接忽略延迟并立即运行任务。

如果要将任务的每次调度默认路由到特定队列，请在任务本身上设置[`queue`选项](#job-options)，例如`#[job(queue = "podcasts")]`。在调度时调用`on_queue`会覆盖该默认值。

<a name="database-transactions"></a>
### 数据库事务

当您在[数据库事务](database.md#transactions)内分派任务时，Laravel 会等到事务提交后再将任务推入队列，如果事务回滚，则将其丢弃。这可以确保工作进程在数据库记录可见之前永远不会尝试处理任务：

```rust
use laravel::db;
use laravel::model::create;

db::transaction(async |_tx| {
    let podcast = create!(Podcast { title: &form.title }).await?;

    ProcessPodcast { podcast }.dispatch().await?;

    Ok(())
})
.await?;
```

在事务内部，`dispatch`立即返回`JobId`，并在事务提交后推送任务。如果提交后推送到队列失败，`db::transaction`会返回该错误，而数据库更改仍保持提交状态，如[提交后工作](database.md#after-commit-work-from-business-logic)中所述。在这种情况下，请重试分派任务而不是重新运行事务。

[事件](events.md#database-transactions)在事务内部调度也是等到事务提交后才运行。

<a name="synchronous-dispatching"></a>
### 同步派发

如果你想在当前进程中立即执行任务而不是将其推入队列，请调用`dispatch_sync`：

```rust
ProcessPodcast { podcast }.dispatch_sync().await?;
```

任务运行其正常生命周期，`dispatch_sync`返回`handle`产生的任何错误。与`dispatch`不同，它甚至在打开的数据库事务内也会立即执行，因此任务会看到该事务中未提交的写入。

<a name="dispatching-jobs-in-bulk"></a>
### 批量派发任务

要一次入队多个任务，请将它们传递给`queue::bulk`。 Laravel 向它们发送尽可能少的后端请求，而不是单独推送每个任务：

```rust
use laravel::queue;

let subscriber_ids = Subscriber::query()
    .filter(Subscriber::podcast_id.eq(podcast.id))
    .pluck(Subscriber::id)
    .await?;

let jobs = subscriber_ids.into_iter().map(|subscriber_id| NotifySubscriber {
    podcast_id: podcast.id,
    subscriber_id,
});

queue::bulk(jobs).on_queue("notifications").await?;
```

`queue::bulk`接受单个任务、相同类型任务的迭代器或不同类型任务的元组，并按顺序返回它们的`JobId`。如果推送中途失败，则批处理中较早的任务可能已经排队。当您需要一起跟踪一组任务或在它们完成后运行回调时，请改用[任务批次](#job-batches)。

<a name="debounced-jobs"></a>
### 去抖任务

当一个任务可能会快速连续地重复调度时，您可能只想执行最新的调度。例如，如果一篇文章在几秒钟内被编辑了 3 次，那么它的搜索索引只需要更新一次。在`#[job]`上配置`debounce_for`并实施`debounce_id`以对应相互取代的调度进行分组：

```rust
use laravel::prelude::*;
use laravel::queue::{Queueable, job};

#[derive(Queueable)]
pub struct UpdateSearchIndex {
    pub post_id: i64,
}

#[job(debounce_for = 30.seconds())]
impl UpdateSearchIndex {
    fn debounce_id(&self) -> i64 {
        self.post_id
    }

    async fn handle(self) -> laravel::Result<()> {
        // Update the post's search index...

        Ok(())
    }
}
```

每个调度都会等待 30 秒，然后才有资格运行。当轮到它时，如果同一任务的新调度仍在等待中，则工作进程会丢弃它。 `debounce_id`可以返回任何实现`Display`的类型；省略它会导致该任务类型的每次调度都会取代之前的调度。

如果编辑连续到达，则每次调度都会无限期地重置窗口。要限制总延迟，请设置`max_wait`。一旦最早的待处理调度达到该年龄，下一个调度将立即运行：

```rust
#[job(debounce_for = 30.seconds(), max_wait = 2.minutes())]
```

Laravel 在默认的[缓存](cache.md)存储中跟踪去抖状态，因此请确保使用共享存储，例如`database`或`redis`。因为`sync`连接立即执行任务，所以它不会取消调度。

<a name="job-options"></a>
## 重试和超时

默认情况下，返回错误或紧急情况的任务只会尝试一次，不会重试。您可以在`#[job]`上配置重试、退避延迟和执行超时：

```rust
use laravel::prelude::*;
use laravel::queue::job;

#[job(
    queue = "podcasts",
    tries = 3,
    backoff = [10.seconds(), 1.minutes()],
    timeout = 2.minutes(),
)]
impl ProcessPodcast {
    // ...
}
```

使用这些选项，失败的任务在第二次尝试之前等待 10 秒，在第三次尝试之前等待一分钟，然后才会永久失败。当`backoff`为列表时，每个条目设置相应重试之前的等待时间，并且对于任何后续重试都会重复最终持续时间。

| 选项 | 描述 | 默认 |
| --- | --- | --- |
| `queue = "podcasts"` | 调度时未指定`on_queue`时的默认队列 | 连接的默认队列 |
| `tries = 3` | 最大尝试次数，包括释放 | `1` |
| `backoff = 30.seconds()` | 重试前等待，或列表如`[10.seconds(), 1.minutes()]` | 无延迟 |
| `timeout = 2.minutes()` | 单次尝试的最长持续时间 | 60秒 |
| `retry_for = 1.hours()` | 调度后的时间窗口，在此期间可以重试任务，替换`tries` | 无限制 |
| `max_errors = 3` | [停止重试](#limiting-errors)之前的最大失败尝试次数 | 受`tries`管辖 |
| `debounce_for`, `max_wait` | [防抖任务](#debounced-jobs)的重复数据删除窗口 | 未去抖 |
| `name = "podcasts.process"` | 稳定[任务名称](#job-names)存储在队列有效负载中 | 类型的路径 |
| `fail_when_missing_models` | 当[缺少模型行](#models-in-jobs)时任务失败 | 删除任务 |

任务选项附加到任务类型，因此在部署新代码后，更新它们适用于已经位于队列中的任务。

当任务超过其`timeout`时，工作进程将在下一个`.await`点取消该任务，并因`JobTimedOut`错误而失败。因为 Rust 的 Future 只能在`.await`点取消，所以将CPU密集或阻塞工作移至[`task::spawn_blocking`](tasks.md#blocking-work)。

当尝试失败并且将重试任务时，工作进程会将错误记录为警告。一旦任务永久失败，worker 会将其记录在[失败任务表](#failed-jobs)中，调用其[`failed` 钩子](#handling-failures)，并通过您的[错误处理函数](errors.md#reporting-errors)报告错误。具有`retry_for`的任务一旦其窗口在下一次尝试之前结束，就会永久失败，并且失败的任务将保留该尝试的错误。

<a name="limiting-errors"></a>
### 限制错误

重复[释放自己](#releasing-deleting-and-failing)的任务（例如等待外部速率限制的任务）可能需要多次尝试，但如果发生意外错误，仍然会很快失败。将`retry_for`与`max_errors`配对，以便任务可以在时间窗口内继续发布，同时在出现一定数量的错误后永久失败：

```rust
#[job(retry_for = 1.hours(), max_errors = 3)]
impl SyncContacts {
    // ...
}
```

工作进程在默认的[缓存](cache.md)存储中跟踪错误计数，因此请使用共享存储，例如`database`或`redis`。

<a name="inside-a-job"></a>
## 任务内部

任务的`handle`方法可以接受`&Attempt`来检查当前的执行情况。 `number()`返回从 1 开始的尝试计数，`id()`返回任务的`JobId`：

```rust
use laravel::queue::{Attempt, job};

#[job(tries = 3)]
impl ProcessPodcast {
    async fn handle(self, attempt: &Attempt) -> laravel::Result<()> {
        tracing::info!(id = %attempt.id(), run = attempt.number(), "processing podcast");

        // ...

        Ok(())
    }
}
```

您还可以通过`name()`、`connection()`、`queue()`检查当前任务的元数据。

<a name="releasing-deleting-and-failing"></a>
### 发布、删除和失败

`Attempt`还可以让任务控制自己的生命周期。例如，如果该任务的播客已存档，则该任务将自行删除；如果音频上传仍在进行中，则将其自身释放回队列：

```rust
use laravel::prelude::*;
use laravel::queue::{Attempt, job};

#[job(retry_for = 1.hours())]
impl ProcessPodcast {
    async fn handle(self, attempt: &Attempt) -> laravel::Result<()> {
        if self.podcast.archived {
            attempt.delete();
            return Ok(());
        }

        if !self.podcast.uploaded {
            attempt.release(30.seconds());
            return Ok(());
        }

        // Process the uploaded podcast...

        Ok(())
    }
}
```

- `release(delay)`将任务推回到队列中，以便在给定的延迟后再次运行。发布次数计入`tries`，所以发布频繁的任务应该用`retry_for`代替，如[限制错误](#limiting-errors)所示。
- `delete()`从队列中删除任务而不重试。
- `fail(error)` 任务永久失败，无需进一步重试。

这些指令在`handle`返回`Ok(())`时生效。如果`handle`返回错误，即使调用`release`，尝试也会失败。一个例外是[速率限制](rate-limiting.md#outside-a-request)错误：返回`TooManyAttempts`会自动将任务释放回队列，直到速率限制允许其运行。

<a name="handling-failures"></a>
### 处理故障

当任务永久失败时，您可能需要通知用户或清理部分工作。在`handle`旁边添加一个异步`failed`方法，该方法接受`&laravel::Error`以及任何相同的注入参数`handle`接受：

```rust
use laravel::model::update;
use laravel::queue::job;

#[job(tries = 3)]
impl ProcessPodcast {
    async fn handle(self) -> laravel::Result<()> {
        // Process the uploaded podcast...

        Ok(())
    }

    async fn failed(self, error: &laravel::Error) -> laravel::Result<()> {
        let mut podcast = self.podcast;

        update!(podcast { failure: Some(error.to_string()) }).await?;

        Ok(())
    }
}
```

`failed`接收一个从存储的有效负载反序列化的新实例，并重新加载所有模型字段，因此在`handle`期间进行的内存中的突变不会被保留。

<a name="job-middleware"></a>
## 任务中间件

当多个任务共享相同的防护或速率限制逻辑时，例如保持在邮件提供商的发送限制内或跳过未经验证的用户，请将其提取到任务中间件中，而不是在每个`handle`方法中重复它。要阻止任务与其自身重叠，请围绕[缓存锁](cache.md#atomic-locks)构建一个中间件。

<a name="defining-middleware"></a>
### 定义中间件

任务中间件是一个异步函数，从`laravel::queue`到`#[middleware]`进行注释。它接收代表管道剩余部分的`next`并返回`laravel::Result<()>`。例如，这个中间件[速率限制](rate-limiting.md#outside-a-request)每秒向所有工作进程发送 14 个任务，将超出限制的任何任务释放回队列中，直到容量可用：

```rust
use laravel::queue::{Next, middleware};
use laravel::rate_limit::{self, Limit};

#[middleware]
pub async fn mail_rate_limit(next: Next) -> laravel::Result<()> {
    rate_limit::attempt("mail", Limit::per_second(14)).await??;

    next.run().await
}
```

`next.run()`执行管道的其余部分并返回其结果，允许任务中间件在`handle`之前和之后运行代码，或者完全跳过它。在`next`之前，中间件函数可以接受`handle`接受的任何注入参数，包括`&Attempt`释放、删除或失败任务。

要将任务中的数据（例如用户 ID）传递到中间件函数中，请在`next`后声明这些参数。 `next`之前的参数是 Laravel 注入的，而`next`之后的参数则成为你在[将中间件分配给任务](#assigning-middleware-to-jobs)时传递的参数，比如`skip_unverified_users(self.user_id)`。例如，当用户未验证其电子邮件地址时，此中间件会删除任务：

```rust
use laravel::queue::{Attempt, Next, middleware};

use crate::models::User;

#[middleware]
pub async fn skip_unverified_users(
    attempt: &Attempt,
    next: Next,
    user_id: i64,
) -> laravel::Result<()> {
    let verified = User::find(user_id)
        .await?
        .is_some_and(|user| user.email_verified_at.is_some());

    if !verified {
        attempt.delete();
        return Ok(());
    }

    next.run().await
}
```

中间件还可以拦截任务返回的错误。例如，当`handle`失败而不是尝试失败时，该中间件将任务释放回队列：

```rust
#[middleware]
pub async fn release_on_error(attempt: &Attempt, next: Next) -> laravel::Result<()> {
    if let Err(error) = next.run().await {
        tracing::warn!(%error, "releasing the job after an error");
        attempt.release(1.minutes());
    }

    Ok(())
}
```

<a name="assigning-middleware-to-jobs"></a>
### 将中间件分配给任务

要将中间件附加到任务，请在其`#[job]`实现中添加`middleware`方法，采用`&self`并返回单个中间件或中间件的元组。按顺序传递任何特定于任务的参数：

```rust
use laravel::queue::{IntoMiddleware, job};

#[job(retry_for = 1.hours())]
impl SendNewsletter {
    fn middleware(&self) -> impl IntoMiddleware {
        (skip_unverified_users(self.user_id), mail_rate_limit)
    }

    async fn handle(self) -> laravel::Result<()> {
        // Send the newsletter...

        Ok(())
    }
}
```

任务中间件按照列出的顺序执行，因此这里首先运行`skip_unverified_users`，包裹`mail_rate_limit`，后者包裹`handle`。

要仅在满足条件时应用中间件，请将其包裹在`Option`中； Laravel 跳过任何`None`条目：

```rust
fn middleware(&self) -> impl IntoMiddleware {
    (
        skip_unverified_users(self.user_id),
        self.retry_errors.then_some(release_on_error),
    )
}
```

要在多个任务之间共享一组中间件，请从辅助函数返回`MiddlewareGroup`，并从每个任务的`middleware`方法返回它：

```rust
use laravel::queue::{IntoMiddleware, MiddlewareGroup, job};

pub fn mail() -> MiddlewareGroup {
    MiddlewareGroup::new().with(mail_rate_limit).with(release_on_error)
}

#[job]
impl SendNewsletter {
    fn middleware(&self) -> impl IntoMiddleware {
        mail()
    }

    async fn handle(self) -> laravel::Result<()> {
        // Send the newsletter...

        Ok(())
    }
}
```

任务的[`timeout`](#job-options)同时应用于其中间件和`handle`方法。中间件在任务执行的任何地方运行，包括在`sync`连接上和[测试尝试](#testing-a-job)中。

<a name="job-chains"></a>
## 任务链

任务链允许您指定一系列依次运行的任务序列。每个任务只有在前一个任务成功后才会被调度；如果任何任务失败，链中的其余任务将不会运行。将任务作为元组传递给`queue::chain`并等待：

```rust
use laravel::prelude::*;
use laravel::queue;

use crate::models::Podcast;

pub async fn publish(podcast: Podcast) -> laravel::Result<Redirect> {
    queue::chain((
        ProcessPodcast { podcast: podcast.clone() },
        OptimizePodcast { podcast_id: podcast.id },
        ReleasePodcast { podcast_id: podcast.id },
    ))
    .await?;

    Ok(Redirect::back())
}
```

`queue::chain`也接受单个任务或相同类型任务的迭代器，并且在动态构建链时可以使用`then`附加更多任务：

```rust
let mut chain = queue::chain(ProcessPodcast { podcast: podcast.clone() });

if !podcast.transcribed {
    chain = chain.then(TranscribePodcast { podcast_id: podcast.id });
}

chain.then(ReleasePodcast { podcast_id: podcast.id }).await?;
```

每个任务都会保留其配置的[选项](#job-options)，因此在链继续之前会自行重试。 [释放自己](#releasing-deleting-and-failing)暂停链直到成功的任务，而删除自身的任务则让链继续。由于[模型的行消失了](#models-in-jobs)结束了链而没有运行后续任务，因此任务被删除。

默认情况下，链中的每个任务都使用自己的连接和队列。要将链中的每个任务发送到同一连接或队列，请调用`on_connection`和`on_queue`。调用`delay`会延迟链中的第一个任务：

```rust
queue::chain((
    ProcessPodcast { podcast: podcast.clone() },
    OptimizePodcast { podcast_id: podcast.id },
))
.on_connection("redis")
.on_queue("podcasts")
.await?;
```

> [!NOTE]
> 将任务链中的每个任务都设计为幂等操作。如果当前任务已成功执行，但工作进程未能将下一项任务加入队列，当前任务仍会被重试。

<a name="adding-jobs-to-the-chain"></a>
### 将任务添加到链中

正在运行的任务可以通过[`&Attempt`](#inside-a-job)向其活跃链添加更多任务。 `prepend_to_chain`插入一个或多个任务以立即运行，而`append_to_chain`将它们添加到链的末尾：

```rust
use laravel::queue::{Attempt, job};

#[job]
impl ProcessPodcast {
    async fn handle(self, attempt: &Attempt) -> laravel::Result<()> {
        // ...

        // Run next...
        attempt.prepend_to_chain(TranscribePodcast { podcast_id: self.podcast.id });

        // Run at the end of the chain...
        attempt.append_to_chain((
            NotifyHosts { podcast_id: self.podcast.id },
            UpdatePodcastFeed { podcast_id: self.podcast.id },
        ));

        Ok(())
    }
}
```

两种方法都接受单个任务、不同类型任务的元组或相同类型任务的迭代器。当您将多个任务传递给`prepend_to_chain`时，它们将按照链中任何剩余任务之前列出的顺序运行。仅当当前任务成功或自行删除时，添加的任务才会排队。如果当前任务不是链的一部分，则添加任务将启动一个新链。

<a name="chain-failures"></a>
### 任务链失败

当链中的任务永久失败时，其余任务将不会运行。要对链故障做出反应，请使用`catch`注册回调：

```rust
queue::chain((
    ProcessPodcast { podcast: podcast.clone() },
    OptimizePodcast { podcast_id: podcast.id },
))
.catch(PodcastFailed { podcast_id: podcast.id })
.await?;
```

就像工作一样，回调是一个派生`Queueable`的结构，因此 Laravel 可以将其存储在链旁边。用`#[callback]`注释其`impl`并实现接收失败错误的异步`catch`方法：

```rust
use laravel::model::update;
use laravel::queue::{Queueable, callback};

use crate::models::Podcast;

#[derive(Queueable)]
pub struct PodcastFailed {
    pub podcast_id: i64,
}

#[callback]
impl PodcastFailed {
    async fn catch(self, error: &laravel::Error) -> laravel::Result<()> {
        let mut podcast = Podcast::find_or_fail(self.podcast_id).await?;

        update!(podcast { failure: Some(error.to_string()) }).await?;

        Ok(())
    }
}
```

工作进程在运行失败任务的[`failed` 钩子](#handling-failures)之前立即调用`catch`。因为回调是内联运行的，而不是作为队列任务运行的，所以它们不会被重试；它们返回的任何错误都会报告给您的错误处理函数。如果回调的模型行之一已被删除，工作器将跳过回调，除非您将`fail_when_missing_models`添加到其`#[callback]`属性以报告`MissingModels`错误。对于长时间运行或可重试的清理，请改为从回调中分派任务。

如果您稍后[重试失败的任务](#failed-jobs)并且成功，则链将恢复剩余的任务。

<a name="job-batches"></a>
## 任务批次

Laravel 的任务批处理允许您并行执行一组任务，然后在整个批处理完成后运行回调。例如，如果用户上传包含 300 个联系人的 CSV 文件，您可以将导入分为三个任务，每个任务 100 行，在工作进程中同时处理它们，并在所有三个任务完成后将导入标记为完成。

将任务传递给`queue::batch`并等待。这里，`ImportCsv`是一个导入行切片的任务：

```rust
use laravel::prelude::*;
use laravel::queue;

pub async fn start(Params(import_id): Params<i64>) -> laravel::Result<Redirect> {
    let batch_id = queue::batch([
        ImportCsv { import_id, rows: 1..=100 },
        ImportCsv { import_id, rows: 101..=200 },
        ImportCsv { import_id, rows: 201..=300 },
    ])
    .name("Import CSV")
    .then(ImportFinished { import_id })
    .catch(ImportFinished { import_id })
    .await?;

    Ok(Redirect::to(format!("/imports/{import_id}/batches/{batch_id}")))
}
```

`queue::batch`接受相同类型任务的迭代器或不同类型任务的元组。等待会分派每个任务并返回批次的`BatchId`，您可以将其用于[检查其进展](#inspecting-batches)。批量任务可以按任意顺序完成。调用`on_connection`和`on_queue`将批次中的每个任务路由到特定的连接和队列。

<a name="the-batches-tables"></a>
### 批次表

Laravel 在两个数据库表`job_batches`和`job_batch_jobs`中跟踪批处理进度。您的应用程序的`create_jobs_table`迁移会在[任务表](#the-jobs-table)旁边创建它们，因此请在分派第一批之前运行您的迁移。

无论哪个队列驱动程序运行任务，批处理记录都存储在默认数据库连接上。

<a name="batch-callbacks"></a>
### 批量回调

您可以为批次生命周期中的三个点注册[回调](#chain-failures)。工作进程在您的回调中调用匹配的方法：

| 方法 | 调用时 | 可选参数 |
| --- | --- | --- |
| `then` | 批次中的每个任务均成功 | `&Batch` |
| `catch` | 批次中的第一个任务永久失败 | `&Batch`和`&laravel::Error` |
| `finally` | 每个任务都已完成，无论是成功、失败还是被跳过 | `&Batch` |

例如，此回调标记`Import`模型完成或记录失败原因：

```rust
use laravel::model::update;
use laravel::queue::{Queueable, callback};

use crate::models::Import;

#[derive(Queueable)]
pub struct ImportFinished {
    pub import_id: i64,
}

#[callback]
impl ImportFinished {
    async fn then(self) -> laravel::Result<()> {
        let mut import = Import::find_or_fail(self.import_id).await?;

        update!(import { completed: true }).await?;

        Ok(())
    }

    async fn catch(self, error: &laravel::Error) -> laravel::Result<()> {
        let mut import = Import::find_or_fail(self.import_id).await?;

        update!(import { failure: Some(error.to_string()) }).await?;

        Ok(())
    }
}
```

`&Batch`参数反映了回调运行时批次的状态。您可以多次调用`then`、`catch`、`finally`来注册额外的回调。

对于单一用途的回调，您可以用`#[callback]`来注释异步函数。拥有的参数（例如`import_id`）与批次一起存储，而框架参数（例如`&Batch`）在运行时注入：

```rust
use laravel::queue::Batch;

#[callback]
async fn log_import(import_id: i64, batch: &Batch) {
    tracing::info!(
        import_id,
        jobs = batch.total_jobs(),
        failed = batch.failed_jobs(),
        "import finished",
    );
}

queue::batch(jobs).finally(log_import(import_id)).await?;
```

<a name="chains-and-batches"></a>
### 任务链和批次

一个批次可能包含[任务链](#job-chains)。每个链按顺序运行其任务，同时与批次中的其他项目并行运行：

```rust
queue::batch((
    queue::chain(ReleasePodcast { podcast_id: 1 })
        .then(SendReleaseNotification { podcast_id: 1 }),
    queue::chain(ReleasePodcast { podcast_id: 2 })
        .then(SendReleaseNotification { podcast_id: 2 }),
))
.then(ReleaseFinished)
.await?;
```

批次也可以是链内的一个步骤。一旦批次中的每个任务完成，链就会前进：

```rust
queue::chain(FlushPodcastCache)
    .then(queue::batch([ReleasePodcast { podcast_id: 1 }, ReleasePodcast { podcast_id: 2 }]))
    .then(queue::batch([
        SendReleaseNotification { podcast_id: 1 },
        SendReleaseNotification { podcast_id: 2 },
    ]))
    .await?;
```

如果批次被取消，例如当其中一项任务失败时，外链也会停止。

<a name="adding-jobs-and-cancelling-batches"></a>
### 添加任务和取消批次

批次内的任务可以通过[`&Attempt`](#inside-a-job)动态添加更多任务到其批次中。对于大型导入，您的处理函数可以分派单个启动任务，在后台拆分文件，而不是在 HTTP 请求期间构建数千个任务：

```rust
use laravel::queue::{Attempt, Queueable, job};

#[derive(Queueable)]
pub struct SplitImport {
    pub import_id: i64,
}

#[job]
impl SplitImport {
    async fn handle(self, attempt: &Attempt) -> laravel::Result<()> {
        let import = Import::find_or_fail(self.import_id).await?;

        let jobs = (0..import.total_rows)
            .step_by(100)
            .map(|start| ImportCsv { import_id: import.id, rows: start + 1..=start + 100 });

        attempt.add_to_batch(jobs);

        Ok(())
    }
}
```

该批次保持打开状态，直到所有添加的任务也完成。如需取消任务内的批次，请调用`attempt.cancel_batch()`；工作进程会跳过任何剩余的待处理任务，并且该批次的`then`回调将不会运行。在任务之外，用`queue::cancel_batch(batch_id).await?`取消一个批次。

<a name="inspecting-batches"></a>
### 检验批次

使用`queue::find_batch`按ID查找批次并报告其进度。如果不存在匹配批次则返回`None`：

```rust
use laravel::prelude::*;
use laravel::queue::{self, Batch, BatchId};

pub async fn show(Params(batch_id): Params<BatchId>) -> laravel::Result<Json<Batch>> {
    let batch = queue::find_batch(batch_id).await?.or_abort(404)?;

    Ok(Json(batch))
}
```

`Batch`实现了`Serialize`，所以可以直接以JSON形式返回。它提供从 0 到 100 的百分比形式的`progress`，以及`total_jobs`、`pending_jobs`、`failed_jobs`、`is_finished`和`is_cancelled`。

<a name="batch-failures"></a>
### 批量失败

默认情况下，当批处理中的任何任务永久失败时，Laravel 会取消该批处理，调用其`catch`回调，并跳过剩余的任务。即使某些任务失败，要继续处理剩余任务，请调用`allow_failures`：

```rust
queue::batch(jobs).allow_failures().catch(ImportFinished { import_id }).await?;
```

对于`allow_failures`、`catch`回调在第一次失败时运行，而`then`回调仅在每个失败任务重试并成功后运行。您可以使用`queue:retry-batch`批量重试所有失败的任务。没有`allow_failures`的批次在第一次失败时被取消，并且不能通过这种方式重试：

```shell
laravel queue:retry-batch 0199f3c2-5b8d-7f3e-9a16-2d4b8e0c7f53
```

重试的任务可能会向已完成的批次添加新任务或恢复其链。在这种情况下，批处理将保持打开状态，直到这些任务完成，然后再次运行其`finally`回调，因此编写`finally`回调以实现幂等。

<a name="pruning-batches"></a>
### 修剪批次

已完成的批次记录将保留在数据库中，直到您对其进行修剪。 `queue:prune-batches`删除超过24小时前完成的批次。通过`--hours`让它们保持更长的时间，以及[时间表](scheduling.md)每天在`src/console/mod.rs`中的命令：

```rust
use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.command("queue:prune-batches --hours=48").daily();
}
```

通过`--unfinished=N`也可以删除早于`N`小时的未完成批次，或者通过`--cancelled=N`来删除已取消的批次。仅修剪您不再计划重试的未完成批次，因为它们的回调一旦删除就永远不会运行。

<a name="running-the-worker"></a>
## 运行工作进程

使用`queue:work`命令启动一个队列worker来开始处理队列任务：

```shell
laravel queue:work
```

工作进程会持续运行，直到您停止它为止，打印每个任务的名称（不带前导`app::`）、其结果和持续时间：

```text
◆ jobs::ProcessPodcast  412.4ms
▲ jobs::SendInvoice retrying  18.2ms
  the payment service timed out
```

由于工作进程是长期存在的进程，因此它们会继续运行开始时编译的二进制文件，直到重新启动为止。本地开发时，可以使用`npm run dev`来代替管理单独的worker终端。它会一起启动您的 Web 服务器、队列工作器和 Vite 开发服务器，每当您的Rust代码或`.env`文件发生更改时，自动重建并重新启动服务器和工作器：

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
| `[connection]` | 要处理的队列连接 | 默认连接 |
| `--queue=high,default` | 要处理的队列，按优先级顺序 | 连接的默认队列 |
| `--concurrency=4` | 同时处理的任务数 | `1` |
| `--sleep=3` | 当没有可用的任务时再次轮询之前等待的秒数 | `3` |
| `--max-jobs=1000` | 处理这么多任务后退出 | 无限制 |
| `--max-time=3600` | 运行这么多秒后退出 | 无限制 |
| `--stop-when-empty` | 一旦所有监控队列为空就退出 | 关闭 |

在退出之前，工作进程完成当前正在进行的所有工作。

队列工作进程还与 HTTP 服务器一起运行应用程序的[周期性任务](tasks.md#ticks)。如果勾选仅适用于 Web 请求（例如刷新 HTTP 处理函数缓冲的计数器），请用`.when(|host| host.is_server())`进行限制。

<a name="worker-concurrency"></a>
### 工作线程并发

要在单个工作进程中同时处理多个任务，请传递`--concurrency`：

```shell
laravel queue:work --concurrency=8
```

由于并发任务共享一个工作进程，因此并发最适合等待网络或数据库的 I/O 密集型任务。将 CPU 密集型或阻塞性工作（例如图像处理）卸载到[`task::spawn_blocking`](tasks.md#blocking-work)，这样就不会拖延其他任务。您还可以在一台或多台服务器上运行多个工作进程；每份工作仅由一名工作进程担任。

<a name="running-workers-in-production"></a>
### 生产中运行工作进程

在生产中，在进程主管（例如 systemd 或 Supervisor）下运行队列工作进程，以便它们在退出时自动重新启动：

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

当工作进程收到`SIGTERM`时，它停止申请新工作并等待正在进行的工作完成。将主管的停止超时设置为最长任务的`timeout`的两倍以上，以便在最后一次尝试中超时的任务仍然有时间运行其`failed`钩子。

如果一个工作进程突然被杀死或其服务器崩溃，另一个工作进程大约一分钟后就会收回其正在进行的工作。中断的运行算作一次尝试。

<a name="laravel-cloud-workers"></a>
### 在 Laravel Cloud 上运行工作进程

当用[管理队列](#laravel-cloud)部署到[Laravel Cloud](https://cloud.laravel.com)时，不需要配置systemd、Supervisor，也不需要手动调整worker集群的大小。 Laravel Cloud 持续监控您的队列，并根据队列深度、任务延迟和吞吐量自动扩展工作线程并发度。

在流量高峰期间，云会启动额外的工作进程，以在等待时间增加之前消除积压的工作。当您的队列空闲时，工作进程可以缩小到零，这样您就无需为突发之间的空闲计算付费。 Workers 还会在每次部署时自动滚动，Laravel Cloud 仪表板提供对队列深度、吞吐量和失败任务的实时可见性。

<a name="restarting-workers"></a>
### 重启工作进程

由于工作进程不断运行他们开始时使用的二进制文件，因此在每次部署时重新启动它们。运行`queue:restart`会向所有正在运行的工作进程发出信号，以完成当前的工作并正常退出，以便您的流程主管可以使用新版本启动它们：

```shell
laravel queue:restart
```

重启信号通过默认的[缓存](cache.md)存储进行协调，因此请使用共享存储，例如`database`或`redis`。

<a name="pausing-queues"></a>
### 暂停队列

要阻止工作进程从特定队列中获取任务而不关闭工作进程（例如在维护期间），请暂停队列。指定`connection:queue`，或者仅传递队列名称来定位默认连接：

```shell
laravel queue:pause database:emails
laravel queue:pause emails
```

工作进程完成所有已在运行的任务，并将新任务保留在暂停队列中不变，直到您使用`queue:continue`恢复它：

```shell
laravel queue:continue database:emails
```

将`--all`传递给`queue:pause`或`queue:continue`以暂停或恢复所有连接上的每个队列。与`queue:restart`一样，暂停状态通过您的默认缓存存储共享。

<a name="counting-jobs"></a>
### 统计任务数

要监控队列深度，请在队列管理器上调用`sizes`，例如从计划的运行状况检查中调用，该检查会在队列备份时向您发出警报：

```rust
use laravel::queue;

if let Some(sizes) = queue::manager().sizes("database", "emails").await? {
    tracing::info!(
        pending = sizes.pending,
        running = sizes.reserved,
        total = sizes.total(),
        "emails",
    );
}
```

`pending`报告任务已准备好运行，`delayed`报告任务等待延迟，`reserved`报告当前正在处理的任务。对于不支持队列深度查询的驱动程序，`sizes`返回`None`，并且 SQS 计数是近似值。

<a name="failed-jobs"></a>
## 失败的任务

事情并不总是按计划进行。当任务永久失败时，Laravel 会将其记录在`failed_jobs`表中。运行`queue:failed`来检查失败的任务，按最新的排在前面：

```shell
laravel queue:failed
```

要重试失败的任务，请将其 ID 传递给`queue:retry`，或传递`all`以重试每个失败的任务。重试的任务将被推回其原始连接和队列，并具有新的尝试计数：

```shell
laravel queue:retry 0199f3c2-5b8d-7f3e-9a16-2d4b8e0c7f53
laravel queue:retry all
```

要删除单个失败的任务，请将其 ID 传递给`queue:forget`。要清除整个表，请运行`queue:flush`，或通过`--hours=48`仅删除超过 48 小时前失败的任务。您可以安排`queue:flush`以保持桌子易于管理：

```shell
laravel queue:forget 0199f3c2-5b8d-7f3e-9a16-2d4b8e0c7f53
laravel queue:flush --hours=48
```

要从队列中删除所有待处理任务，请运行`queue:clear`：

```shell
laravel queue:clear redis --queue=emails
```

> [!NOTE]
> 当使用[Laravel Cloud 管理的队列](#laravel-cloud)时，永久失败的任务将在 Laravel Cloud 仪表板而不是数据库的`failed_jobs`表中进行跟踪。您可以检查错误详细信息和有效负载，重试单个或批量失败的任务，以及直接从仪表板删除失败的记录，而无需对服务器运行 CLI 命令。

<a name="events"></a>
## 事件

工作进程在处理任务时将[事件](events.md)派遣到`laravel::queue::events`。监听器在任务的上下文中运行，继承在执行期间分派或添加的任何[上下文值](context.md)。

`JobProcessed`和`JobFailed`都包含描述任务的`JobInfo`类型的`event.job`字段：`id`、`name`、`connection`、`queue`和从 1 开始的`attempt`数字。

每次尝试使用`event.duration`和`event.outcome`后都会触发`JobProcessed`，这是`Succeeded`、`Released`、`Deleted`、`Debounced`、`MissingModels`、`Retrying`或`Failed`之一。由于[模型的行被删除](#models-in-jobs)报告`MissingModels`而被工作进程删除的任务，因此您可以对这些任务进行计数或发出警报，而不会导致它们失败。例如，只要任务时间超过 30 秒，此监听器就会记录警告：

```rust
use laravel::event::{Event, listener};
use laravel::prelude::*;
use laravel::queue::events::JobProcessed;

#[listener]
pub async fn warn_about_slow_jobs(event: Event<JobProcessed>) -> laravel::Result<()> {
    if event.duration > 30.seconds() {
        tracing::warn!(
            job = %event.job.name,
            queue = %event.job.queue,
            duration = %event.duration,
            "slow job",
        );
    }

    Ok(())
}
```

一旦任务永久失败，在其`failed`钩子运行后，`JobFailed`就会触发。由于失败的任务已报告给您的[错误处理函数](errors.md#reporting-errors)，因此当您需要自定义警报或指标时，请监听`JobFailed`。除了`event.job`之外，还提供了`event.error`，您可以用`is::<E>()`或`downcast_ref::<E>()`来查看：

```rust
use laravel::event::{Event, listener};
use laravel::queue::events::JobFailed;
use laravel::queue::{JobTimedOut, MissingModels};

#[listener]
pub async fn notify_on_job_failure(event: Event<JobFailed>) -> laravel::Result<()> {
    let reason = if event.error.is::<JobTimedOut>() {
        "timed out"
    } else if event.error.is::<MissingModels>() {
        "lost its models"
    } else {
        "failed"
    };

    tracing::error!(
        id = %event.job.id,
        job = %event.job.name,
        queue = %event.job.queue,
        attempt = event.job.attempt,
        error = %event.error,
        "job {reason}",
    );

    Ok(())
}
```

您可以在`event.error`上匹配的常见错误类型包括：

| 错误类型 | 原因 |
| --- | --- |
| `laravel::queue::JobTimedOut` | 尝试超出了任务的配置`timeout` |
| `laravel::queue::MissingModels` | 在运行`fail_when_missing_models`的任务之前，模型字段的数据库记录被删除 |
| `laravel::rate_limit::TooManyAttempts` | 限速任务在其`retry_for`窗口到期之前无法运行 |
| 应用程序错误 | 从`handle`返回或传递给`attempt.fail(error)`的任何错误类型 |

`sync`连接和`dispatch_sync`不调度这些事件。

<a name="writing-a-driver"></a>
## 编写驱动程序

软件包可以通过注册自定义驱动程序来支持其他队列后端，例如 Cloudflare 队列。实现`Driver`来推送、预留、清理任务，`ReservedJob`管理每个预留任务的租用和完成。 Laravel 的工作线程自动处理重试、超时和失败的任务记录，每`HEARTBEAT`更新一次活动预留，持续时间`LEASE`，因此驱动程序仅管理任务存储和预留。

以下是使用 Laravel 的[HTTP客户端](http-client.md)的 Cloudflare Queues HTTP Pull API 的示例驱动程序：

```rust
use std::time::Duration;

use laravel::http::client::{self, PendingRequest};
use laravel::queue::{Driver, LEASE, Reservation, ReservedJob};
use serde::Deserialize;
use serde_json::json;

#[derive(Debug, Clone)]
pub struct CloudflareSettings {
    pub account_id: String,
    pub token: String,
}

#[derive(Clone)]
pub struct CloudflareDriver {
    settings: CloudflareSettings,
}

impl CloudflareDriver {
    fn queue_api(&self, queue: &str) -> PendingRequest {
        client::base_url(format!(
            "https://api.cloudflare.com/client/v4/accounts/{}/queues/{queue}",
            self.settings.account_id
        ))
        .token(&self.settings.token)
        .accept_json()
        .ensure_successful()
    }
}

pub struct CloudflareJob {
    driver: CloudflareDriver,
    queue: String,
    payload: String,
    attempts: u32,
    lease_id: String,
}

#[derive(Deserialize)]
struct Envelope<T> {
    result: T,
}

#[derive(Deserialize)]
struct PullResult {
    messages: Vec<PulledMessage>,
}

#[derive(Deserialize)]
struct PulledMessage {
    body: String,
    attempts: u32,
    lease_id: String,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct AckResult {
    #[serde(default)]
    ack_count: u64,
    #[serde(default)]
    retry_count: u64,
}

impl Driver for CloudflareDriver {
    type Job = CloudflareJob;

    async fn push(
        &self,
        queue: &str,
        payload: String,
        delay: Duration,
    ) -> laravel::Result<()> {
        self.queue_api(queue)
            .post("/messages")
            .json(json!({
                "body": payload,
                "content_type": "text",
                "delay_seconds": delay.as_secs(),
            }))
            .await?;

        Ok(())
    }

    async fn reserve(&self, queues: &[String]) -> laravel::Result<Option<CloudflareJob>> {
        for queue in queues {
            let response: Envelope<PullResult> = self
                .queue_api(queue)
                .post("/messages/pull")
                .json(json!({
                    "batch_size": 1,
                    "visibility_timeout_ms": LEASE.as_millis(),
                }))
                .await?
                .json()?;

            if let Some(message) = response.result.messages.into_iter().next() {
                return Ok(Some(CloudflareJob {
                    driver: self.clone(),
                    queue: queue.clone(),
                    payload: message.body,
                    attempts: message.attempts,
                    lease_id: message.lease_id,
                }));
            }
        }

        Ok(None)
    }

    async fn clear(&self, queue: &str) -> laravel::Result<u64> {
        self.queue_api(queue)
            .post("/purge")
            .json(json!({ "delete_messages_permanently": true }))
            .await?;

        Ok(0)
    }
}

impl ReservedJob for CloudflareJob {
    fn queue(&self) -> &str {
        &self.queue
    }

    fn payload(&self) -> &str {
        &self.payload
    }

    fn attempts(&self) -> u32 {
        self.attempts
    }

    async fn renew(&self) -> laravel::Result<Reservation> {
        // Cloudflare Queues sets the visibility window on pull rather than renewing per lease...
        Ok(Reservation::Held)
    }

    async fn delete(&self) -> laravel::Result<Reservation> {
        let response: Envelope<AckResult> = self
            .driver
            .queue_api(&self.queue)
            .post("/messages/ack")
            .json(json!({ "acks": [{ "lease_id": self.lease_id }] }))
            .await?
            .json()?;

        if response.result.ack_count > 0 {
            Ok(Reservation::Held)
        } else {
            Ok(Reservation::Lost)
        }
    }

    async fn release(&self, delay: Duration) -> laravel::Result<Reservation> {
        let response: Envelope<AckResult> = self
            .driver
            .queue_api(&self.queue)
            .post("/messages/ack")
            .json(json!({
                "retries": [{
                    "lease_id": self.lease_id,
                    "delay_seconds": delay.as_secs(),
                }],
            }))
            .await?
            .json()?;

        if response.result.retry_count > 0 {
            Ok(Reservation::Held)
        } else {
            Ok(Reservation::Lost)
        }
    }
}
```

如果预约失效且另一工作进程认领该工作，则从`renew`、`delete`或`release`返回`Reservation::Lost`，示意当前工作进程停止接触该工作。您还可以覆盖`Driver::bulk`以进行批量推送，覆盖`Driver::sizes`以报告`QueueSizes`，如果您的后端记录失败的任务本身，则覆盖`ReservedJob::fail`。

在服务提供商的`register`方法中按姓名注册您的驱动：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

impl ServiceProvider for CloudflareQueueServiceProvider {
    fn register(&self, app: &mut Registrar) {
        app.queue().extend("cloudflare", async |_app, definition| {
            let settings = definition.settings::<CloudflareSettings>()?.clone();

            Ok(CloudflareDriver { settings })
        });
    }
}
```

然后配置一个引用该驱动程序的[自定义连接](#defining-your-own-connections)，传递您的驱动程序期望的任何自定义设置：

```rust
use laravel::config::queue::ConnectionConfig;

queue.add_connection(
    "cloudflare",
    ConnectionConfig::custom("cloudflare")
        .queue("emails-queue-id")
        .settings(CloudflareSettings {
            account_id: env.get("CLOUDFLARE_ACCOUNT_ID").unwrap_or_default(),
            token: env.get("CLOUDFLARE_API_TOKEN").unwrap_or_default(),
        }),
);
```

> [!NOTE]
> Laravel 在首次使用时为每个配置的连接调用一次驱动程序工厂，并在应用程序的生命周期内缓存该实例，在并发请求和工作线程之间共享它。基于 TCP 协议构建的驱动程序应在内部保留连接池或重新连接客户端，而基于`laravel::http::client`构建的驱动程序会自动共享 Laravel 的池化 HTTP 客户端。

<a name="testing"></a>
## 测试

在测试分派任务的代码时，您通常希望验证正确的任务是否已排队但不执行它，然后独立测试任务的逻辑。

在测试中，Laravel 默认将所有任务路由到`sync`连接，即使任务、链、批处理或排队通知指定了另一个连接。除非您模拟队列，否则调度的任务会立即执行。要针对真实队列后端进行测试，请覆盖测试配置中的`QUEUE_CONNECTION`。

<a name="faking-the-queue"></a>
### 使用队列测试替身

调用`queue::fake()`拦截已调度的任务，而不推送或执行它们，然后对返回的假进行断言：

```rust
use laravel::queue;
use laravel::testing::prelude::*;

#[laravel::test]
async fn uploading_a_podcast_queues_it_for_processing(app: Application) {
    let queue = queue::fake();

    app.post("/podcasts").json(json!({ "title": "Episode 1" })).await.assert_redirect();

    queue.assert_pushed::<ProcessPodcast>();
    queue.assert_pushed_times::<ProcessPodcast>(1);

    queue.assert_pushed_where::<ProcessPodcast>(|job| {
        job.podcast.title == "Episode 1" && job.queue() == "default"
    });
}
```

谓词接收反序列化任务以及`id()`、`connection()`、`queue()`和`delay()`。 `connection()`反映调度时请求的连接，`delay()`直接与`job.delay() == 10.minutes()`等持续时间跨度进行比较。也可以用`assert_not_pushed::<T>()`、`assert_not_pushed_where`、`assert_nothing_pushed()`进行断言。

测试替身只在提交后尊重数据库事务并记录任务。它还通过序列化往返每个任务，因此序列化错误会立即使您的测试失败。诸如`job.user`之类的模型字段在没有关系的情况下保留，并且不需要谓词内的数据库访问。

要仅模拟特定的工作类型，或模拟除某些工作之外的所有内容，请链接`only`或`except`。不造假的工作正常调度：

```rust
let queue = queue::fake().only::<ProcessPodcast>();
let queue = queue::fake().except::<SendInvoice>();
```

测试替身一直保持活动状态，直到其手柄掉落为止。

<a name="testing-a-job"></a>
### 测试队列任务

要直接测试任务的`handle`方法，请使用`app.job(..)`执行一次尝试并对结果进行断言。例如，此测试验证`ProcessPodcast`在上传未完成时自行释放：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn uploading_podcasts_are_released(app: Application) -> laravel::Result<()> {
    let podcast = create!(Podcast { title: "Episode 1", uploaded: false }).await?;

    app.job(ProcessPodcast { podcast })
        .await
        .assert_released_after(30.seconds());

    Ok(())
}
```

工作会像工作进程一样贯穿其[中间件](#job-middleware)。调用`attempt(n)`来模拟`attempt.number()`的特定重试次数。可用的结果断言包括`assert_succeeded`、`assert_released`、`assert_released_after`、`assert_deleted`、`assert_failed`和`assert_failed_with::<E>()`。测试尝试运行一次，无需重试或调用`failed`。

<a name="testing-chains"></a>
### 测试链

[队列测试替身](#faking-the-queue)记录每个链及其第一个任务。使用`assert_chained`和任务类型元组来验证链的顺序：

```rust
let queue = queue::fake();

app.post("/orders/42/ship").await.assert_redirect();

queue.assert_chained::<(ShipOrder, RecordShipment, UpdateInventory)>();
```

要检查链中后续任务的有效负载，请在`assert_pushed_where`内调用`chain().get::<T>(index)`：

```rust
queue.assert_pushed_where::<ShipOrder>(|job| {
    job.chain().get::<RecordShipment>(0).is_some_and(|next| next.order_id == 42)
});
```

要测试[动态修改其链](#adding-jobs-to-the-chain)的任务，请使用[`app.job(..)`](#testing-a-job)运行它并使用任务类型或任务类型元组调用`assert_chained`：

```rust
app.job(ProcessPodcast { podcast })
    .await
    .assert_succeeded()
    .assert_chained::<TranscribePodcast>();
```

<a name="testing-batches"></a>
### 测试任务批次

[队列测试替身](#faking-the-queue)拦截已分派的批次，而不写入批次表或执行其任务。用`assert_batched`对已发送批次进行断言：

```rust
let queue = queue::fake();

app.post("/imports").json(json!({ "file": "contacts.csv" })).await.assert_redirect();

queue.assert_batched(|batch| {
    batch.name() == Some("Import CSV")
        && batch.jobs().len() == 3
        && batch.jobs().get::<ImportCsv>(0).is_some_and(|job| job.rows == (1..=100))
});
```

在谓词内部，您还可以检查`then()`、`catch()`、`finally()`和`allows_failures()`。调用`queue.assert_nothing_batched()`确认没有发货批次。

因为fake不执行批量回调，所以可以直接用`app.callback`测试回调。默认情况下，回调接收一个合成的单任务批次，您可以使用`total_jobs`、`failed_jobs`和相关构建器对其进行自定义：

```rust
app.callback(ImportFinished { import_id: 7 }).total_jobs(3).then().await?;
```

要测试向其批次添加任务或取消任务的任务，请使用`app.job(..).in_batch()`执行它并使用`added_to_batch()`或`assert_batch_cancelled()`断言：

```rust
let result = app.job(ImportCsv { rows: 1..=100 }).in_batch().await;

result.assert_succeeded();

assert_eq!(result.added_to_batch().len(), 1);
assert!(
    result
        .added_to_batch()
        .get::<ImportCsv>(0)
        .is_some_and(|job| job.rows == (101..=200))
);

app.job(ImportCsv { rows: 1..=0 })
    .in_batch()
    .await
    .assert_batch_cancelled();
```
