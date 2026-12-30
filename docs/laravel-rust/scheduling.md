# 任务调度

- [简介](#introduction)
- [定义时间表](#defining-schedules)
    - [调度命令和程序](#scheduling-commands-and-programs)
    - [安排队列任务](#scheduling-queued-jobs)
- [运行调度程序](#running-the-scheduler)
    - [在本地运行调度程序](#running-the-scheduler-locally)
    - [列出任务](#listing-tasks)
- [频率和限制](#frequencies-and-constraints)
    - [额外的限制](#additional-constraints)
    - [时区](#timezones)
- [防止重叠](#preventing-overlap)
- [只在一个运行实例上执行](#running-on-one-runner)
    - [命名任务](#naming-tasks)
- [按顺序运行任务](#concurrent-tasks)
- [亚分钟任务](#sub-minute-tasks)
    - [中断亚分钟任务](#interrupting-sub-minute-tasks)
- [任务输出](#output-and-hooks)
- [任务钩子](#task-hooks)
- [事件](#lifecycle-events)
- [从包中进行调度](#scheduling-from-packages)
- [测试](#testing)

<a name="introduction"></a>
## 简介

许多应用程序都有按计划运行的重复工作，而不是响应 HTTP 请求，例如发送每周摘要或每晚修剪陈旧记录。过去，您可能在服务器上为每个任务管理一个单独的 cron 条目，从而使您的日程安排不受源代码控制，并在服务器发生变化时强制您通过 SSH 登录到服务器。

Laravel 的调度程序可让您在应用程序代码及其运行的命令中流畅地表达整个计划。您的日程安排位于源代码管理中并与您的应用程序一起部署，而您的服务器只需要每分钟运行一个 cron 条目`schedule:run`。

<a name="defining-schedules"></a>
## 定义时间表

新应用程序使用 Laravel 自动发现的`#[schedule::tasks]`属性在`src/console/mod.rs`中定义其时间表。例如，此计划每天午夜调用异步函数来修剪表：

```rust
use laravel::db;
use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.call(prune_recent_users).daily();
}

async fn prune_recent_users() -> laravel::Result<()> {
    db::table("recent_users").delete().await?;

    Ok(())
}
```

预定的回调可以是返回`()`或`laravel::Result<()>`的异步函数或闭包。他们还可以通过`Section<T>`接受通过`Inject<T>`和[配置部分](configuration.md#your-own-config-sections)注入的服务，并在新的[应用上下文](context.md)中每次运行时重新解决：

```rust
use laravel::config::Section;
use laravel::container::Inject;
use laravel::schedule::{self, Schedule};

use crate::config::billing::Billing;
use crate::services::BillingService;

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.call(sync_invoices).hourly();
}

async fn sync_invoices(
    billing: Inject<BillingService>,
    config: Section<Billing>,
) -> laravel::Result<()> {
    billing.sync_due_invoices(&config.account_id).await?;

    Ok(())
}
```

当您的计划定义本身取决于配置时，`schedule`函数也可以接受`&Config`作为第二个参数：

```rust
use laravel::config::Config;
use laravel::schedule::{self, Schedule};

use crate::config::billing::Billing;

#[schedule::tasks]
fn schedule(schedule: &mut Schedule, config: &Config) {
    let billing = config.section::<Billing>();

    if billing.sync_enabled {
        schedule.call(sync_invoices).daily_at(&billing.sync_at);
    }
}
```

<a name="scheduling-commands-and-programs"></a>
### 调度命令和程序

除了回调之外，您还可以安排[控制台命令](console.md#writing-commands)和外部节目。 `command`在新进程中运行应用程序的命令之一。像在终端中一样编写命令行；调度程序使用 shell 样式的引用来分割参数，而不调用 shell，因此诸如`$HOME`之类的变量和诸如`*`之类的全局变量按字面传递：

```rust
schedule.command("emails:send Taylor --force").daily_at("08:00");
```

当运行时计算参数时，例如配置中的值，请在其后面附加`args`，这样空格、引号和`$`就不需要转义。使用`exec`也可以使用`args`来调度外部可执行文件：

```rust
use laravel::config::Config;
use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule, config: &Config) {
    schedule.command("backup:run --disk").args([&config.filesystems.default]).daily();

    schedule.exec("node").args(["scripts/report.js"]).hourly();
}
```

要通过带有管道或重定向的 shell 运行命令，请使用`shell`：

```rust
schedule.shell("node scripts/report.js | gzip > storage/report.gz").daily();
```

只将可信的命令字符串传递给`shell`，从不由用户输入。所有计划的进程都以应用程序的基本路径作为其工作目录执行。

<a name="scheduling-queued-jobs"></a>
### 安排队列任务

由于回调在`schedule:run`进程内运行，因此部署或崩溃可能会中断长时间运行的工作。对于需要超过几秒钟的任务，请安排[队列任务](queues.md)和`job`，以便队列工作进程在后台处理它：

```rust
use laravel::schedule::{self, Schedule, Weekday};

use crate::jobs::SendWeeklyDigest;

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule
        .job(SendWeeklyDigest)
        .weekly_on(Weekday::Monday, "08:00");
}
```

使用`on_queue`和`on_connection`覆盖任务的默认队列或队列连接：

```rust
schedule
    .job(SendWeeklyDigest)
    .on_connection("redis")
    .on_queue("emails")
    .weekly_on(Weekday::Monday, "08:00");
```

<a name="running-the-scheduler"></a>
## 运行调度程序

`schedule:run`命令评估您的日程安排并运行当前分钟到期的每项任务。在您的服务器上，添加一个 cron 条目，每分钟调用您编译的二进制文件：

```cron
* * * * * cd /path/to/your-app && ./your-app schedule:run >> /dev/null 2>&1
```

到期任务同时运行，`schedule:run`等待所有任务完成后退出。如果任务失败，Laravel 会将错误报告给您的[错误处理函数](errors.md#reporting-errors)并继续运行剩余的任务。调度程序不会在停机后回填错过的分钟数。

> [!NOTE]
> 在[Laravel Cloud](https://laravel.com/cloud)上部署时，云可以自动管理和运行您的应用程序的调度程序，而无需手动输入 cron。

<a name="running-the-scheduler-locally"></a>
### 在本地运行调度程序

本地开发时，不需要配置cron。运行`schedule:work`而不是在每分钟开始时调用`schedule:run`，直到您停止它：

```shell
laravel schedule:work
```

<a name="listing-tasks"></a>
### 列出任务

运行`schedule:list`以查看每个计划任务及其 cron 表达式和 UTC 下一次运行时间。传递`-v`以包含完整的命令行，或传递`--json`以获取机器可读的输出：

```shell
laravel schedule:list
```

<a name="frequencies-and-constraints"></a>
## 频率和限制

默认情况下，计划任务每分钟运行一次，并且所有频率均以 UTC 计算。您可以使用以下任意频率方法自定义计划：

| 方法 | 时间表 |
| --- | --- |
| `cron("*/5 8-17 * * MON-FRI")` | 自定义五字段 cron 表达式 |
| `every_second()`、`every_five_seconds()`、`every_thirty_seconds()`等 | 每分钟内多次，如[亚分钟任务](#sub-minute-tasks)描述 |
| `every_minute()` | 每分钟 |
| `every_two_minutes()`、`every_five_minutes()`、`every_fifteen_minutes()`等 | 每隔几分钟 |
| `hourly()`, `hourly_at(17)` | 每小时、零分钟或指定分钟 |
| `every_two_hours()`、`every_six_hours()`等 | 从午夜开始每隔几个小时 |
| `daily()`, `daily_at("13:00")` | 每天，午夜或指定时间 |
| `twice_daily(1, 13)`, `twice_daily_at(1, 13, 15)` | 每天的两个给定时间、零分钟或给定分钟 |
| `weekly()`, `weekly_on(Weekday::Monday, "08:00")` | 星期日午夜，或给定的工作日和时间 |
| `monthly()`, `monthly_on(4, "15:00")` | 第一天午夜或给定的日期和时间 |
| `days_of_month([1, 10, 20])` | 该月的指定日期，午夜 |
| `twice_monthly(1, 16, "13:00")` | 该月的两天，在给定时间 |
| `last_day_of_month("15:00")` | 该月的最后一天，在给定时间 |
| `quarterly()`, `quarterly_on(4, "14:00")` | 一月、四月、七月和十月的第一天午夜，或这些月份的给定日期和时间 |
| `yearly()`, `yearly_on(6, 1, "17:00")` | 1 月 1 日午夜或给定的月份、日期和时间 |

您可以使用`weekdays`、`weekends`或`mondays`至`sundays`将频率缩小到一周中的某些天。 `days([Weekday::Sunday, Weekday::Wednesday])`选择特定的工作日，`at("13:00")`设置一天中的时间。该任务每周一 13:00 运行：

```rust
schedule.command("reports:generate").weekly().mondays().at("13:00");
```

<a name="additional-constraints"></a>
### 额外的限制

使用`between`仅在特定时间窗口内运行任务，或使用`unless_between`在该窗口内跳过该任务。两个端点都包含在内，并且窗口可能跨越午夜，例如`23:00`到`04:00`：

```rust
schedule.command("emails:send").hourly().between("08:00", "17:00");
```

使用`environments`将任务限制为特定的[环境](configuration.md#determining-the-current-environment)匹配`APP_ENV`：

```rust
schedule.command("emails:send")
    .daily()
    .environments(["staging", "production"]);
```

使用`when`仅当异步谓词返回`true`时运行任务，或使用`skip`在谓词返回`true`时抑制任务。谓词返回`bool`或`laravel::Result<bool>`并且可以接受`Inject<T>`服务和`Section<T>`配置部分。当附加多个`when`谓词时，所有谓词都必须返回`true`：

```rust
schedule
    .command("emails:send")
    .daily()
    .skip(async || {
        let today = laravel::now();

        today.month() == 12 && today.day() == 25
    });
```

<a name="timezones"></a>
### 时区

调度器按 UTC 计算所有时间。如果任务在夏令时切换前后都要遵循同一本地时间，例如全年都在芝加哥时间上午 8 点发送报告，请为两个可能的 UTC 小时都安排执行时间，再用`when`谓词检查本地小时：

```rust
schedule
    .command("reports:send")
    .twice_daily(13, 14)
    .when(async || -> laravel::Result<bool> {
        Ok(laravel::now().in_tz("America/Chicago")?.hour() == 8)
    });
```

<a name="preventing-overlap"></a>
## 防止重叠

默认情况下，即使前一个实例仍在执行，计划任务也会运行。要在较早的运行仍在进行时跳过运行，请链接`without_overlapping`：

```rust
schedule.command("emails:send").every_minute().without_overlapping();
```

`without_overlapping`对于持续时间变化不可预测的任务特别有用。当任务运行时，它会获取您的[缓存](cache.md)存储中的锁。由于每个`schedule:run`调用都在单独的进程中运行，因此请配置共享缓存存储，例如`database`或`redis`；默认的`memory`存储是单个进程的本地存储，无法跨调用进行协调。

如果您的默认缓存存储不是共享的，请调用`use_cache`为所有计划任务选择一个共享存储。 `database`存储后端需要其[锁表](cache.md#the-database-store)：

```rust
#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.use_cache("database");

    schedule.command("emails:send").every_minute().without_overlapping();
}
```

重叠锁会在 24 小时后自动过期，因此崩溃的进程无法无限期地阻止任务。要设置更短的到期时间，请调用`without_overlapping_for`，其持续时间长于任务的预期最大运行时间：

```rust
use laravel::time::ToSpan;

schedule
    .call(prune_recent_users)
    .name("prune-recent-users")
    .every_minute()
    .without_overlapping_for(10.minutes());
```

使用`without_overlapping`的回调必须指定`name`，以便调度程序可以派生出稳定的锁定密钥。

如果崩溃留下重叠锁，请运行`schedule:clear-cache`清除所有重叠锁。仅将其用于崩溃恢复，因为它还会释放仍在运行的任务所持有的锁：

```shell
laravel schedule:clear-cache
```

<a name="running-on-one-runner"></a>
## 只在一个运行实例上执行

如果您的应用程序跨多个服务器运行`schedule:run`，则除非协调，否则每个服务器都将执行每个到期任务。例如，运行调度程序的三台服务器将各自生成周五晚上的报告。链`on_one_runner`，因此在给定的一分钟内只有一台服务器执行任务：

```rust
schedule.command("reports:generate")
    .fridays()
    .at("17:00")
    .on_one_runner();
```

第一个到达任务的服务器会获取该分钟的缓存锁，从而导致所有其他服务器跳过它。所有服务器必须共享相同的缓存存储，如[防止重叠](#preventing-overlap)中所述。

由于`on_one_runner`仅在一分钟内进行重复数据删除，因此对于可能运行时间超过一分钟的任务，请将其与`without_overlapping`结合使用。

<a name="naming-tasks"></a>
### 命名任务

服务器通过名称、计划和命令来识别任务。使用`on_one_runner`的回调需要显式的`name`，因为Rust函数类型名称可能因构建而异。当使用不同的参数多次调度相同的回调时，为每个注册分配一个唯一的名称：

```rust
for account in [42, 84] {
    schedule
        .call(move || async move { tracing::info!(account, "Checking account") })
        .name(format!("check-account-{account}"))
        .hourly()
        .on_one_runner();
}
```

<a name="concurrent-tasks"></a>
## 按顺序运行任务

到期任务按照定义的顺序开始并同时执行，因此它们可以按任何顺序完成。当后续任务必须等待较早任务完成才能开始时，将该任务标记为`blocking`：

```rust
schedule.command("reports:generate").hourly();
schedule.command("accounts:reconcile").hourly().blocking();
schedule.command("statements:send").hourly();
```

这里，`statements:send`等待`accounts:reconcile`完成，而`accounts:reconcile`与`reports:generate`同时运行。如果多个步骤必须始终严格按顺序执行，请将它们组合成一个回调或命令。

<a name="sub-minute-tasks"></a>
## 亚分钟任务

虽然 cron 每分钟触发一次`schedule:run`，但您可以安排任务以每秒运行一次：

```rust
schedule.command("orders:sync").every_second();
```

当一分钟内的任务到期时，`schedule:run`在该分钟的剩余时间内保持活动状态并按计划重复该任务。额外的限制仍然适用于分钟级别，因此`every_ten_seconds().weekdays()`仅在工作日运行。如果下一个间隔到达时上一个迭代仍在运行，则调度程序会跳过该时间间隔。对于繁重的工作，通过[调度队列任务](#scheduling-queued-jobs)保持亚分钟任务的轻量级，并将它们与跨多个服务器的[`on_one_runner`](#running-on-one-runner)结合起来。

对于每个服务器进程或队列工作器范围内的重复工作，例如刷新内存缓冲区，请改用[勾选](tasks.md#ticks)。 Ticks 在`serve`和`queue:work`内运行，不需要 cron。

<a name="interrupting-sub-minute-tasks"></a>
### 中断亚分钟任务

由于当亚分钟任务到期时，`schedule:run`会在该分钟的剩余时间内保持运行，因此在部署之前开始的运行会不断重复其先前构建的任务，直到该分钟结束。要尽快停止它，请在新构建到位后将`schedule:interrupt`命令添加到部署脚本中：

```shell
./your-app schedule:interrupt
```

每台服务器上正在进行的每个`schedule:run`都会在一秒钟内注意到该信号。它不再重复，等待已经运行的任务完成，然后退出。下一分钟的`schedule:run`将使用您的新版本。该信号与调度程序的[重叠锁](#preventing-overlap)通过相同的缓存存储，因此该存储必须是每个进程共享的，例如`database`或`redis`，而不是`memory`。

<a name="output-and-hooks"></a>
## 任务输出

默认情况下，调度程序会丢弃来自调度命令和外部进程的控制台输出。要将输出捕获到文件中，请使用`send_output_to`覆盖文件或使用`append_output_to`追加到文件（首先确保目标目录存在）：

```rust
schedule
    .command("emails:send")
    .daily()
    .send_output_to("storage/logs/emails.log");

schedule
    .command("emails:send")
    .daily()
    .append_output_to("storage/logs/emails.log");
```

即使没有`send_output_to`，来自应用程序计划命令的日志消息和报告的错误仍然会自动发送到您配置的[日志通道](logging.md#channels)。预定的闭包没有要捕获的流程输出，因此也在闭包内使用[记录](logging.md)。

<a name="task-hooks"></a>
## 任务钩子

使用`before`、`after`、`on_success`、`on_failure`在计划任务运行之前或之后执行代码。如果任务返回错误、紧急情况或以非零状态代码退出，则该任务将被视为失败。如果`before`钩子失败，则任务本身不会运行。运行后钩子收到`Event<TaskResult>`以及任务的`error`、`exit_code`、`duration`和`output`：

```rust
use laravel::event::Event;
use laravel::schedule::TaskResult;

schedule
    .command("emails:send")
    .daily()
    .before(async || tracing::info!("Sending emails"))
    .on_success(async |result: Event<TaskResult>| {
        tracing::info!(duration = %result.duration, "Sent emails");
    })
    .on_failure(async |result: Event<TaskResult>| {
        tracing::error!(error = ?result.error, "Couldn't send emails");
    });
```

当任务使用`send_output_to`或`append_output_to`捕获输出时，`result.output`包含`TaskOutput`和`text()`和`bytes()`将文件读入内存，`stream()`将块流式传输到[文件存储](filesystem.md)而不缓冲整个文件，`path()`将文件路径直接传递到[电子邮件附件](mail.md#attachments)：

```rust
use laravel::event::Event;
use laravel::schedule::TaskResult;
use laravel::storage;

schedule
    .command("reports:generate")
    .daily()
    .send_output_to("storage/logs/report.log")
    .on_success(async |result: Event<TaskResult>| -> laravel::Result<()> {
        if let Some(output) = &result.output {
            let stream = output.stream().await?;

            storage::disk("s3")?.write_stream("logs/report.log", stream).await?;
        }

        Ok(())
    });
```

在`after`钩子内，调用`result.succeeded()`检查任务是否顺利完成。与预定的回调一样，钩子可以接受`Inject<T>`个服务和`Section<T>`个配置部分。

<a name="lifecycle-events"></a>
## 事件

调度程序在每个任务的生命周期中调度`laravel::schedule::events`中的[事件](events.md)。监听`ScheduledTaskFailed`可以让您集中所有计划任务失败的警报：

| 事件 | 发送时间 |
| --- | --- |
| `ScheduledTaskStarting` | 任务开始。 |
| `ScheduledTaskFinished` | 无论结果如何，任务及其钩子都会完成。 |
| `ScheduledTaskSkipped` | 由于`when`或`skip`谓词、另一个运行程序或重叠锁而跳过到期任务。 |
| `ScheduledTaskFailed` | 任务、谓词、锁或钩子失败。 |

在`src/listeners/`中定义一个[听众](events.md#defining-listeners)来监控任务执行或失败时发出警报：

```rust
use laravel::event::{Event, listener};
use laravel::schedule::events::ScheduledTaskFailed;

#[listener]
pub async fn log_failed_task(event: Event<ScheduledTaskFailed>) {
    tracing::error!(
        task = %event.result.task.name,
        error = ?event.result.error,
        "Scheduled task failed",
    );
}
```

<a name="scheduling-from-packages"></a>
## 从包中进行调度

包可以在其[服务提供商的](packages.md#service-providers)`register`方法中注册自己的计划任务，例如夜间清理或早晨报告：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

impl ServiceProvider for ReportsProvider {
    fn register(&self, app: &mut Registrar) {
        app.commands().add::<GenerateReport>();

        app.schedule().command("reports:generate").daily_at("06:00");
    }
}
```

这里，`ReportsProvider`是套餐的服务提供商，`GenerateReport`是其[命令结构](console.md#command-structs)。

<a name="testing"></a>
## 测试

调度程序仅决定任务何时运行，因此您的测试不需要运行它。每个任务都是一个命令、一个任务或一个异步函数，您可以直接测试其中每一个。对于每一项，编写您在没有安排的情况下要编写的测试。

无法从测试中调用`schedule`中的内联闭包，因此将传递给`call`的工作移动到命名的`pub async fn`中并按名称安排它。例如，从`src/console/mod.rs`中的[定义时间表](#defining-schedules)`pub`创建`prune_recent_users`，并在`src/lib.rs`中声明`pub mod console;`，以便集成测试可以导入它：

```rust
// src/console/mod.rs
use laravel::db;
use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.call(prune_recent_users).daily();
}

pub async fn prune_recent_users() -> laravel::Result<()> {
    db::table("recent_users").delete().await?;

    Ok(())
}
```

然后，您的测试直接在`#[laravel::test]`内调用该函数，该函数在测试的应用程序和数据库内运行：

```rust
// tests/scheduling.rs
use laravel::db;
use laravel::testing::prelude::*;

#[laravel::test]
async fn pruning_recent_users_empties_the_table(app: Application) -> laravel::Result<()> {
    db::table("recent_users")
        .insert(db::values! { name: "Taylor" })
        .await?;

    app::console::prune_recent_users().await?;

    app.assert_database_count("recent_users", 0).await;

    Ok(())
}
```

要测试计划命令，请使用`app.command`运行其命令行，如控制台指南的[测试命令](console.md#testing-commands)部分所示。要测试计划的任务，请使用`app.job`尝试运行一次，如队列指南的[测试工作](queues.md#testing-a-job)部分所示：

```rust
app.command("emails:send Taylor --force").await.assert_successful();

app.job(SendWeeklyDigest).await.assert_succeeded();
```

如果您的任务工作取决于日期，例如涵盖上个月的报告，则在调用函数、命令或任务之前将[旅行](testing.md#time-travel) 改为该日期。要检查每个任务的运行时间，请运行[`schedule:list`](#listing-tasks)，它会显示每个任务的下一次运行时间。
