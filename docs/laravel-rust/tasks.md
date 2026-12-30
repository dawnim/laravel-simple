# 并发与任务

- [简介](#introduction)
- [同时运行操作](#concurrent-operations)
    - [限制并发数](#limiting-concurrency)
- [时间限制和暂停](#time-limits-and-pauses)
- [后台工作](#managed-background-work)
- [派生任务](#spawned-tasks)
- [阻塞工作](#blocking-work)
- [周期性任务](#ticks)
    - [选择周期性任务运行的位置](#choosing-where-ticks-run)
    - [测试周期性任务](#testing-ticks)

<a name="introduction"></a>
## 简介

请求通常要执行若干彼此独立的操作，例如为仪表盘分别统计用户和订单。并发执行时，总等待时间取决于最慢的查询。还有些工作，例如订单发货后通知 webhook，可以完全移出 HTTP 响应流程。

`laravel::task`模块提供了在后台并发运行工作的帮助程序。优先使用这些帮助程序而不是`tokio::spawn`：它们将应用程序的上下文和跟踪范围传播到生成的工作中，以便`resolve`、`config`、HTTP 客户端和日志记录继续按预期工作。

<a name="concurrent-operations"></a>
## 同时运行操作

要同时运行多个操作并等待所有操作完成，请使用`task::try_join!`。它按照您传递操作的顺序返回每个输出，或者在第一个错误时短路。例如，此仪表板处理函数并行计算用户和订单：

```rust
use laravel::db;
use laravel::prelude::*;
use laravel::task;
use serde_json::json;

pub async fn show() -> laravel::Result<Json<serde_json::Value>> {
    let (users, orders) = task::try_join!(
        db::table("users").count(),
        db::table("orders").count(),
    )?;

    Ok(Json(json!({ "users": users, "orders": orders })))
}
```

传入 Future 时省略 `.await`，宏会等待它们完成。当操作不返回`Result`时，使用`task::join!`代替。

要进行多个操作并在第一个操作完成后立即继续，请使用`task::select!`。它执行获胜分支并丢弃剩余的 future，取消它们。例如，此处理函数查询两个汇率提供程序并返回最先响应的一个：

```rust
use laravel::http::client;
use laravel::task;

pub async fn rates() -> laravel::Result<String> {
    let response = task::select! {
        response = client::get("https://rates.example.com/latest") => response?,
        response = client::get("https://backup-rates.example.com/latest") => response?,
    };

    Ok(response.text().into_owned())
}
```

这些是Tokio宏的重新导出。因为它们在当前任务中运行，所以操作可以从处理函数借用局部变量。它们共享一个线程并在等待 I/O 时交错，这对于数据库查询和 HTTP 请求非常有效。阻塞线程的代码也会停止其他操作，因此将阻塞工作移至[`spawn_blocking`](#blocking-work)。

<a name="limiting-concurrency"></a>
### 限制并发数

有时，您需要处理一系列项目，例如获取用户帐户上每个组织的 GitHub 配置文件，并且上游 API 限制您一次可以发送的请求数量。将集合、同时运行的最大操作数和异步闭包传递给`task::map`：

```rust
use laravel::http::client;
use laravel::prelude::*;
use laravel::task;
use serde_json::Value;

pub async fn index() -> laravel::Result<Json<Vec<Value>>> {
    let orgs = ["laravel", "rust-lang", "tokio-rs"];

    let profiles = task::map(orgs, 5, async |org| {
        client::get("https://api.github.com/orgs/{org}")
            .url_parameters([("org", org)])
            .await?
            .json::<Value>()
    })
    .await?;

    Ok(Json(profiles))
}
```

`task::map`按照输入项的顺序返回结果，因此无论哪个请求先完成，`profiles[0]`始终是`laravel`的配置文件。如果任何调用返回错误，`task::map`将停止启动剩余项目，删除其他正在进行的 future 以取消它们，并返回该错误。

<a name="time-limits-and-pauses"></a>
## 时间限制和暂停

只要远程服务需要，传出请求就会等待，如果上游服务挂起，这可能会占用您的处理函数。要强制执行截止日期，请将持续时间和未来传递给`task::timeout`。因为操作自己的`Result`嵌套在超时的`Result`内，所以用`??`将两者解开：

```rust
use laravel::http::client;
use laravel::prelude::*;
use laravel::task;

pub async fn rates() -> laravel::Result<String> {
    let response = task::timeout(
        3.seconds(),
        client::get("https://rates.example.com/latest"),
    )
    .await??;

    Ok(response.text().into_owned())
}
```

如果操作没有及时完成，`timeout`会取消它并返回`task::TimedOut`错误，Laravel 将其渲染为`504 Gateway Timeout`响应。由于外部`Result`仅在超时时失败，因此您可以对其进行匹配以干净地回退，例如返回缓存的速率：

```rust
use laravel::cache;
use laravel::http::client;
use laravel::prelude::*;
use laravel::task;

pub async fn rates() -> laravel::Result<String> {
    let request = client::get("https://rates.example.com/latest");

    match task::timeout(3.seconds(), request).await {
        Ok(response) => Ok(response?.text().into_owned()),
        Err(_) => Ok(cache::get::<String>("rates").await?.unwrap_or_default()),
    }
}
```

要暂停执行而不阻塞线程（例如，在速率受限的 API 调用之间），请等待`task::sleep`。当任务休眠时，其他请求继续运行：

```rust
use laravel::prelude::*;
use laravel::task;

task::sleep(500.milliseconds()).await;
```

<a name="managed-background-work"></a>
## 后台工作

当用户不需要等待操作完成时，用`task::background`运行。当您的处理函数返回其响应时，任务立即开始。例如，此处理函数将订单标记为已发货并在后台通知 Webhook：

```rust
use laravel::http::client;
use laravel::prelude::*;
use laravel::task;
use serde_json::json;

pub async fn ship(Params(id): Params<u64>) -> laravel::Result<Redirect> {
    // Mark the order as shipped...

    task::background(async move {
        client::post("https://example.com/webhooks/shipped")
            .json(json!({ "order_id": id }))
            .ensure_successful()
            .await?;

        Ok(())
    })?;

    Ok(Redirect::back())
}
```

future 返回`laravel::Result<()>`，Laravel 返回[报告](errors.md#reporting-errors)任何错误或panic，就像处理函数一样。使用`async move`捕获 ID 等自有值，并避免读取任务内的请求或会话，因为它可能比 HTTP 响应寿命更长。如果应用程序已经开始关闭，`background`本身只会返回一个错误，因此用`?`传播它。

在正常关闭期间，服务器等待正在进行的后台工作完成，直至`SERVER_SHUTDOWN_TIMEOUT`。控制台命令在退出之前也会等待后台工作，因此您也可以在[命令](console.md#background-work)和[预定的](scheduling.md)回调中使用`task::background`。

> [!WARNING]
> 后台工作并不能替代[队列](queues.md)。任务失败时不会重试，如果进程意外退出，任何未完成的工作都会丢失。对于必须可靠成功的工作（例如充值卡或发送收据），请改为分派队列任务。

<a name="spawned-tasks"></a>
## 派生任务

有时您想要启动一个操作，同时执行其他工作，并稍后在同一处理函数中收集其输出。 `task::spawn`将 future 作为一个独立的任务启动，可以在另一个工作线程上运行，并返回一个可以等待的句柄。与`laravel::task`中的其他帮助器一样，它将当前应用程序上下文和跟踪范围携带到新任务中：

```rust
use laravel::db;
use laravel::prelude::*;
use laravel::task;
use serde_json::json;

pub async fn show() -> laravel::Result<Json<serde_json::Value>> {
    let orders = task::spawn(async { db::table("orders").count().await });

    let users = db::table("users").count().await?;
    let orders = orders.await??;

    Ok(Json(json!({ "users": users, "orders": orders })))
}
```

生成的任务必须拥有它使用的任何数据，因此使用`async move`捕获值。如果任务发生panic，等待句柄就会失败；否则它返回任务的输出。当该输出本身是`Result`时，`??`将展开两层。生成的任务错误不会自动报告，因此请从处理函数返回它们或直接[报告](errors.md#reporting-errors)它们。

放下句柄并不会取消任务；它继续在后台运行，尽管服务器关闭不会等待它。对于正常关机需要等待的工作，请使用[`task::background`](#managed-background-work)。

<a name="blocking-work"></a>
## 阻塞工作

CPU 密集型工作或同步库（例如调整图像大小或构建大型导出）会阻塞其操作系统线程直到完成，从而延迟共享该线程的其他请求。使用`task::spawn_blocking`卸载阻塞代码，它在专用的阻塞线程池上运行闭包，同时保留应用程序上下文和跟踪范围：

```rust
use laravel::task;

pub async fn export() -> laravel::Result<String> {
    let csv = task::spawn_blocking(move || {
        // Build a large CSV report with a synchronous library...
        String::from("id,total\n1,100\n")
    })
    .await?;

    Ok(csv)
}
```

数据库查询和HTTP客户端请求已经是异步的，不需要`spawn_blocking`。一旦阻塞闭包开始运行，就无法在运行中取消；将其句柄包装在`task::timeout`中将停止等待输出，但闭包本身仍然运行至完成。

<a name="ticks"></a>
## 周期性任务

有时，应用程序的每个进程都会维护内存中状态，例如定期刷新的缓冲视图计数，而不是在每个请求时写入数据库。滴答在每个服务器进程和每个队列工作进程内以重复间隔运行异步回调。在`src/app.rs`中注册`with_ticks`的刻度：

```rust
use laravel::prelude::*;

use crate::services::ViewCounts;

async fn flush_view_counts(counts: Inject<ViewCounts>) -> laravel::Result<()> {
    counts.flush().await
}

Application::configure()
    .with_ticks(|ticks, _| {
        ticks
            .every(10.seconds(), flush_view_counts)
            .name("flush-view-counts")
            .when(|host| host.is_server())
            .run_on_shutdown();
    })
```

滴答回调是一个返回`()`或`laravel::Result<()>`的异步函数或闭包，并且可能注入`Inject<T>`[服务](container.md)和`Section<T>`[配置部分](configuration.md#your-own-config-sections)。每个tick都在自己的应用程序上下文中运行，其中`resolve`、`config`和`once`就像在请求中一样工作。 Laravel 会报告任何来自周期性任务的错误或panic，并继续安排未来的周期性任务。 [服务提供商](packages.md#service-providers)可以通过`register`内的`app.ticks()`注册周期性任务。

每个间隔在前一个刻度结束后开始，因此刻度永远不会重叠。您可以通过以下方法配置刻度：

| 方法 | 效果 |
| --- | --- |
| `name("flush-view-counts")` | 将日志输出的刻度命名为[测试](#testing-ticks)。 |
| `immediately()` | 进程启动后立即运行第一个刻度，而不是等待一个时间间隔。 |
| `jitter(2.seconds())` | 将每个等待随机化到给定的持续时间，这样一起启动的进程就不会步调一致。 |
| `run_on_shutdown()` | 在正在进行的请求或任务完成后，在关闭期间最后运行一次勾号，刷新任何剩余的缓冲状态。 |
| `when(\|host\| host.is_server())` | 仅在闭包接受的进程中运行tick。 |

蜱在HTTP服务器（`serve`）和每个[队列工作进程](queues.md#running-the-worker)（`queue:work`）中运行。其他控制台命令、调度程序和测试不会自动运行它们。

<a name="choosing-where-ticks-run"></a>
### 选择周期性任务运行的位置

有些勾选仅适用于特定类型的流程。例如，如果只有 HTTP 请求增加缓冲视图计数，则队列工作进程无需刷新任何内容。将闭包传递给`when`来检查当前的`Host`并在tick应该运行时返回`true`（Laravel在每个tick之前评估闭包，因此您还可以检查配置值）：

```rust
use laravel::foundation::Host;
use laravel::prelude::*;

Application::configure()
    .with_ticks(|ticks, _| {
        ticks
            .every(10.seconds(), flush_view_counts)
            .when(|host| host.is_server());

        ticks
            .every(10.seconds(), flush_job_metrics)
            .when(|host| host.is_worker());

        ticks
            .every(10.seconds(), flush_priority_metrics)
            .when(|host| match host {
                Host::Worker { queues, .. } => queues.iter().any(|queue| queue == "high"),
                _ => false,
            });
    })
```

`Host::Server`代表HTTP服务器，`Host::Worker`代表队列工作进程，携带其处理的连接和队列名称。要在您自己的[长时间运行的控制台命令](console.md#long-running-commands)内运行周期性任务，请将`with_ticks`添加到`#[command]`（例如`#[command("feeds:watch", long_running, with_ticks)]`），这会将主机设置为包含命令名称的`Host::Command`。

您还可以通过调用`foundation::host()`来检查应用程序中任何位置的当前进程主机，例如任务或服务内部。它在一次性控制台命令和测试中返回`None`：

```rust
use laravel::foundation;

if foundation::host().is_some_and(|host| host.is_worker()) {
    // Running in a queue worker...
}
```

> [!NOTE]
> 每个服务器进程和队列工作进程独立运行其匹配的滴答。对于需要在整个队列中运行一次或在一天中的特定时间运行一次的工作，请改用[调度程序](scheduling.md)。

<a name="testing-ticks"></a>
### 测试周期性任务

测试不会在计时器上运行。要在测试中执行命名的tick，请调用`app.tick`（直接调用tick而不评估其`when`闭包）并断言其效果：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn flushing_saves_view_counts(app: Application) -> laravel::Result<()> {
    app.tick("flush-view-counts").await?;

    // Assert on what the tick saved...

    Ok(())
}
```
