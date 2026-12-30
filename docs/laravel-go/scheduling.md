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
- [按顺序运行任务](#running-tasks-in-order)
- [亚分钟任务](#sub-minute-tasks)
    - [中断亚分钟任务](#interrupting-sub-minute-tasks)
- [任务输出](#task-output)
- [任务钩子](#task-hooks)
- [事件](#events)
- [从包中进行调度](#scheduling-from-packages)
- [测试](#testing)

<a name="introduction"></a>
## 简介

有些任务按时间执行，例如每周发送摘要或每晚清理过期记录。以往可能需要在服务器上为每个任务分别配置 cron 条目。这样一来，调度配置就存放在服务器上，无法随代码进行版本控制；每次查看或修改它都要登录服务器。

Laravel 的调度程序允许您在应用程序的代码中（在其运行的命令旁边）定义调度。该计划经过代码审查并与应用程序的其余部分一起部署，并且您的服务器只需要一个 cron 条目，该条目每分钟运行一次计划程序。

<a name="defining-schedules"></a>
## 定义时间表

新应用程序在`commands/schedule.go`中的`Schedule`函数中定义其时间表，`bootstrap/app.go`将其作为`Options.Schedule`传递给应用程序。例如，此计划每天午夜调用一个函数来清除表：

```go
package commands

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-recent-users", func(ctx context.Context) error {
		_, err := db.Table("recent_users").Delete(ctx)

		return err
	}).Daily()
}
```

`Call` 为任务和要运行的函数命名。该名称标识了`schedule:list`、日志和调度程序锁中的任务。如果函数返回错误或出现紧急情况，任务就会失败。

每次任务运行时，它的函数都会收到一个自己的`ctx`，它携带着你的应用程序。通过`ctx`到达数据库、队列以及您的应用程序的[服务](services.md)和`services.From(ctx)`。例如，此任务每小时与您的计费提供商同步到期的发票：

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("sync-invoices", func(ctx context.Context) error {
		return services.From(ctx).Billing.SyncDueInvoices(ctx)
	}).Hourly()
}
```

这里，`Billing`代表您自己的计费客户端，`services.New`是在`services/services.go`中构建的。

`Schedule`功能也接收上下文，因此时间表本身可能取决于您的设置。例如，您可以仅在计费打开时同步发票，此时您的计费设置名称为：

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	billing := services.From(ctx).Billing

	if billing.SyncEnabled {
		s.Call("sync-invoices", billing.SyncDueInvoices).DailyAt(billing.SyncAt)
	}
}
```

Laravel 自己的设置也在那里，通过`config.From(ctx)`。

<a name="scheduling-commands-and-programs"></a>
### 调度命令和程序

除了功能之外，您还可以安排自己的[控制台命令](console.md#writing-commands)和其他节目。 `Command`在应用程序的新进程中运行您的命令之一。按照您在`laravel`之后键入的方式编写命令行。调度程序按照 shell 的方式将行拆分为单词，但它不会启动 shell，因此`$HOME`和`*`完全按照所写的方式到达命令：

```go
s.Command("emails:send Taylor --force").DailyAt("08:00")
```

当您的代码计算参数（例如配置中的值）时，请在命令行之后传递该值。调度程序完全按照给定的方式添加每个参数，因此空格、引号和`$`不需要转义。要运行另一个程序，请使用`Exec`，它采用程序名称及其参数：

```go
s.Command("backup:run --disk", config.From(ctx).Filesystems.Default).Daily()
s.Exec("node", "scripts/report.js").Hourly()
```

如果命令行需要 shell 的管道或重定向，请使用`Shell`：

```go
s.Shell("node scripts/report.js | gzip > storage/report.gz").Daily()
```

只传递`Shell`你写的命令行，不传递用户输入。每个进程都在应用程序的基目录中运行，因此相对路径从那里开始。

<a name="scheduling-queued-jobs"></a>
### 安排队列任务

计划函数在`schedule:run`进程内运行，因此部署或崩溃可能会中途停止该函数。对于需要超过几秒钟的工作，请安排[队列任务](queues.md)和`Job`。当任务到期时，调度程序将任务推送到队列中，然后工作人员运行它：

```go
s.Job(jobs.SendWeeklyDigest{}).WeeklyOn(time.Monday, "08:00")
```

使用`OnQueue`和`OnConnection`覆盖任务的默认队列或队列连接：

```go
s.Job(jobs.SendWeeklyDigest{}).
	OnConnection("redis").
	OnQueue("emails").
	WeeklyOn(time.Monday, "08:00")
```

在`jobs.All`中列出任务类型，就像您派发的任何任务一样。

<a name="running-the-scheduler"></a>
## 运行调度程序

`schedule:run`命令启动当前分钟到期的所有任务。在您的服务器上，使用您构建的二进制文件添加一个每分钟运行一次的 cron 条目：

```cron
* * * * * cd /path/to/your-app && ./app schedule:run >> /dev/null 2>&1
```

由于任务同时运行，`schedule:run`等待所有任务完成才退出。如果任务失败，调度程序会记录错误，仍然运行其他任务，然后以状态 1 退出。调度程序不会赶上它错过的分钟数，例如服务器关闭时。

> [!NOTE]
> 在[Laravel Cloud](https://laravel.com/cloud)，Cloud 为您的应用程序运行调度程序，因此您不需要 cron 条目。

<a name="running-the-scheduler-locally"></a>
### 在本地运行调度程序

您通常不会在本地计算机上添加 cron 条目。相反，运行`schedule:work`，它会在每分钟开始时运行到期任务并显示其输出，直到您停止它：

```shell
laravel schedule:work
```

<a name="listing-tasks"></a>
### 列出任务

要查看每个任务及其时间表和下一次运行时间（UTC），请运行`schedule:list`。添加`-v`以包含每个任务的完整命令行，或添加`--json`以获得其他工具可以读取的输出：

```shell
laravel schedule:list
```

<a name="frequencies-and-constraints"></a>
## 频率和限制

调度程序评估 cron 表达式、星期几以及 UTC 时间窗口。任务每分钟运行一次，除非您为其指定其他频率。您可以选择以下任何一种频率方法：

| 方法 | 时间表 |
| --- | --- |
| `Cron("*/5 8-17 * * MON-FRI")` | 自定义五字段 cron 表达式 |
| `EverySecond()`、`EveryFiveSeconds()`、`EveryThirtySeconds()`等 | 每分钟内多次，如[亚分钟任务](#sub-minute-tasks)描述 |
| `EveryMinute()` | 每分钟 |
| `EveryTwoMinutes()`、`EveryFiveMinutes()`、`EveryFifteenMinutes()`等 | 每隔几分钟 |
| `Hourly()`, `HourlyAt(17)` | 每小时、零分钟或指定分钟 |
| `EveryTwoHours()`、`EverySixHours()`等 | 从午夜开始每隔几个小时 |
| `Daily()`, `DailyAt("13:00")` | 每天，午夜或指定时间 |
| `TwiceDaily(1, 13)`, `TwiceDailyAt(1, 13, 15)` | 每天的两个给定时间、零分钟或给定分钟 |
| `Weekly()`, `WeeklyOn(time.Monday, "08:00")` | 星期日午夜，或给定的工作日和时间 |
| `Monthly()`, `MonthlyOn(4, "15:00")` | 第一天午夜或给定的日期和时间 |
| `DaysOfMonth(1, 10, 20)` | 该月的指定日期，午夜 |
| `TwiceMonthly(1, 16, "13:00")` | 该月的两天，在给定时间 |
| `LastDayOfMonth("15:00")` | 该月的最后一天，在给定时间 |
| `Quarterly()`, `QuarterlyOn(4, "14:00")` | 一月、四月、七月和十月的第一天午夜，或这些月份的给定日期和时间 |
| `Yearly()`, `YearlyOn(time.June, 1, "17:00")` | 1 月 1 日午夜或给定的月份、日期和时间 |

您可以使用`Weekdays`、`Weekends`或`Mondays`至`Sundays`将频率缩小到一周中的某些天。 `Days(time.Sunday, time.Wednesday)`选择您命名的日期，`At("13:00")`设置一天中的时间。该任务每周一 13:00 运行：

```go
s.Command("reports:generate").Weekly().Mondays().At("13:00")
```

<a name="additional-constraints"></a>
### 额外的限制

有时，任务应该仅在特定时间运行，例如在工作时间发送电子邮件。 `Between`仅在一个时间窗口内运行任务，`UnlessBetween`在一个时间窗口内跳过任务。两种方法都包含结束时间，窗口可能会跨越午夜，如`23:00`到`04:00`：

```go
s.Command("emails:send").Hourly().Between("08:00", "17:00")
```

`Environments`仅在给定的[环境](configuration.md#determining-the-current-environment)中运行任务，如`APP_ENV`设置它们：

```go
s.Command("emails:send").Daily().Environments("staging", "production")
```

`When`仅当您的函数返回`true`时才运行任务，`Skip`当您的函数返回`true`时跳过该任务。如果添加多个`When`函数，则只有当每个函数都返回`true`时任务才会运行。返回错误的函数使任务失败。例如，此任务跳过圣诞节：

```go
s.Command("emails:send").Daily().Skip(func(ctx context.Context) (bool, error) {
	_, month, day := date.Now(ctx).UTC().Date()

	return month == time.December && day == 25, nil
})
```

<a name="timezones"></a>
### 时区

调度器按 UTC 计算所有时间。如果任务需要在夏令时切换前后始终按当地时间执行，例如全年都在芝加哥当地时间上午 8 点发送报告，请同时安排两个可能的 UTC 小时，再用`When`谓词检查当地小时数：

```go
chicago, _ := time.LoadLocation("America/Chicago")

s.Command("reports:send").TwiceDaily(13, 14).When(func(ctx context.Context) (bool, error) {
	return date.Now(ctx).In(chicago).Hour() == 8, nil
})
```

<a name="preventing-overlap"></a>
## 防止重叠

默认情况下，即使任务之前的运行仍在进行，任务也会启动。要在较早的运行仍在进行时跳过运行，请使用`WithoutOverlapping`：

```go
s.Command("emails:send").EveryMinute().WithoutOverlapping()
```

当任务运行时，`WithoutOverlapping`会锁定你的[缓存](cache.md)。每个`schedule:run`都是它自己的进程，因此锁需要每个进程共享的存储，例如[`database` 店铺](cache.md#the-database-store)及其锁表。 `memory`存储将锁保留在一个进程内，下一分钟的`schedule:run`看不到它。如果您使用`memory`存储的锁，`schedule:list`会警告您。

若默认缓存无法在进程间共享，可将 [`cache.Use`](cache.md#using-several-stores) 返回的共享存储传给 `UseCache`。调度器会将所有任务的锁存放在该存储中。

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.UseCache(cache.Use("database"))

	s.Command("emails:send").EveryMinute().WithoutOverlapping()
}
```

锁会在 24 小时后过期，以防崩溃导致其失效。要选择更短的时间，请使用长度大于任务最长运行时间的`WithoutOverlappingFor`：

```go
s.Call("prune-recent-users", pruneRecentUsers).EveryMinute().WithoutOverlappingFor(10 * time.Minute)
```

如果崩溃留下了任务的锁，`schedule:clear-cache`命令会释放每个任务的重叠锁。运行它只是为了从崩溃中恢复，因为它还会释放仍在运行的任务的锁：

```shell
laravel schedule:clear-cache
```

<a name="running-on-one-runner"></a>
## 只在一个运行实例上执行

当`schedule:run`在多个服务器上运行时，每个服务器都运行每个任务。例如，如果三台服务器运行调度程序，则周五晚上的报告将生成三次。 `OnOneRunner`每分钟只让一台服务器运行任务：

```go
s.Command("reports:generate").Fridays().At("17:00").OnOneRunner()
```

第一个到达任务的服务器会在该分钟内锁定您的缓存，而其他服务器则跳过该任务。每个服务器必须共享相同的缓存存储，因此将存储设置为[防止重叠](#preventing-overlap)描述的。

`OnOneRunner`不会阻止长时间任务与下一分钟的跑步重叠，因此当跑步持续时间可能超过一分钟时，请将其与`WithoutOverlapping`结合起来。

<a name="naming-tasks"></a>
### 命名任务

服务器通过任务的名称、计划和运行的命令来识别任务。任务的任务以任务类型命名，因此，如果您多次使用不同的值调度一种任务类型，请使用`Name`为每个任务指定自己的名称。否则，服务器无法区分任务，并且只有其中一个任务运行：

```go
s.Job(jobs.SendDigest{Plan: "pro"}).Name("pro-digest").Daily().OnOneRunner()
s.Job(jobs.SendDigest{Plan: "free"}).Name("free-digest").Daily().OnOneRunner()
```

<a name="running-tasks-in-order"></a>
## 按顺序运行任务

到期任务按照您定义的顺序开始，但它们同时运行，因此它们可以按任何顺序完成。有时，较晚的任务需要较早任务的结果，例如仅在帐户核对后才发送报表。标记较早的任务`Blocking`，其后定义的任务等待其完成：

```go
s.Command("reports:generate").Hourly()
s.Command("accounts:reconcile").Hourly().Blocking()
s.Command("statements:send").Hourly()
```

这里`statements:send`会等待`accounts:reconcile`完成，而`accounts:reconcile`不会等待先于它启动的`reports:generate`。如果若干步骤必须始终一起执行，请将它们写进同一个函数或命令。

<a name="sub-minute-tasks"></a>
## 亚分钟任务

Cron 每分钟最多启动`schedule:run`一次，但计划任务可能每秒运行一次：

```go
s.Command("orders:sync").EveryTenSeconds()
```

当一分钟内的任务到期时，`schedule:run`将在该分钟的剩余时间内继续运行并重复其中的任务。其他频率方法仍然选择分钟，因此`EveryTenSeconds().Weekdays()`仅在工作日重复。如果在上一次运行仍在进行时重复到期，则调度程序会跳过该重复。对于较长的工作，将亚分钟任务缩短[调度队列任务](#scheduling-queued-jobs)，当多个服务器运行调度程序时，使用[`OnOneRunner`](#running-on-one-runner)。

对于在每个服务器进程内重复的工作，例如刷新内存中缓冲的计数，请改用[勾选](tasks.md#ticks)。 Ticks 在`serve`内运行，不需要 cron 条目。

<a name="interrupting-sub-minute-tasks"></a>
### 中断亚分钟任务

由于当亚分钟任务到期时，`schedule:run`会在该分钟的剩余时间内保持运行，因此在部署之前开始的运行会不断重复其先前构建的任务，直到该分钟结束。要尽快停止它，请在新的二进制文件就位后将`schedule:interrupt`命令添加到部署脚本中：

```shell
./app schedule:interrupt
```

每台服务器上正在进行的每个`schedule:run`都会在一秒钟内注意到该信号。它不再重复，等待已经运行的任务完成，然后退出。下一分钟的`schedule:run`将使用您的新二进制文件。该信号与调度程序的[重叠锁](#preventing-overlap)通过相同的缓存存储，因此该存储必须是每个进程共享的，例如`database`或`redis`，而不是`memory`。

<a name="task-output"></a>
## 任务输出

调度程序会丢弃命令、程序或 shell 命令打印的内容。要保留输出，请使用`SendOutputTo`，用输出替换文件内容，或使用`AppendOutputTo`，将输出添加到文件末尾。相对路径从应用程序的基目录开始，并且文件的目录必须已经存在：

```go
s.Command("emails:send").Daily().SendOutputTo("storage/logs/emails.log")

s.Command("emails:send").Daily().AppendOutputTo("storage/logs/emails.log")
```

函数或任务没有要捕获的输出，因此请从中写入[日志](logging.md)个条目。

<a name="task-hooks"></a>
## 任务钩子

有时您需要知道任务的进展情况，例如在夜间导入失败时提醒某人。您可以在任务之前使用`Before`运行代码，在任务之后使用`After`、`OnSuccess`和`OnFailure`运行代码。当任务返回错误、panic或以非 0 状态退出时，任务将失败。如果`Before`钩子失败，则任务不会运行。其他钩子接收一个`schedule.Result`，其中保存任务的`Err`、`ExitCode`、`Duration`及其`Output`文件的路径：

```go
s.Command("emails:send").Daily().
	Before(func(ctx context.Context) error {
		slog.InfoContext(ctx, "Sending the emails.")

		return nil
	}).
	OnSuccess(func(ctx context.Context, result schedule.Result) error {
		slog.InfoContext(ctx, "Sent the emails.", "duration", result.Duration)

		return nil
	}).
	OnFailure(func(ctx context.Context, result schedule.Result) error {
		slog.ErrorContext(ctx, "Couldn't send the emails.", "error", result.Err)

		return nil
	})
```

当任务将其输出发送到带有`SendOutputTo`或`AppendOutputTo`的文件时，`result.Output`保存文件的路径，连接到应用程序的基目录，因此钩子可以读取该文件。例如，此钩子将报告的输出复制到[文件存储](filesystem.md)，流式传输文件而不是将其读入内存：

```go
s.Command("reports:generate").Daily().
	SendOutputTo("storage/logs/report.log").
	OnSuccess(func(ctx context.Context, result schedule.Result) error {
		output, err := os.Open(result.Output)
		if err != nil {
			return err
		}
		defer output.Close()

		return storage.Use("s3").WriteStream(ctx, "logs/report.log", output)
	})
```

要将输出附加到电子邮件，请将路径传递给[`mail.AttachFile`](mail.md#attachments)。

在无论任务是否成功都会运行的`After`钩子内，调用`result.Succeeded()`来检查任务是否干净地完成。与预定函数一样，每个钩子都会收到一个承载您的应用程序的`ctx`，因此它可能会通过`services.From(ctx)`到达您的服务。

<a name="events"></a>
## 事件

Hook 一次处理一项任务。要在一个地方处理每个任务的失败，例如将它们全部报告给团队的聊天室，请在任务运行时监听调度程序从`schedule`包调度的[事件](events.md)：

| 事件 | 发送时间 |
| --- | --- |
| `TaskStarting` | 任务开始。 |
| `TaskFinished` | 无论任务是否成功，任务及其钩子都会完成。 |
| `TaskSkipped` | 由于`When`或`Skip`函数、另一个运行程序或重叠锁，到期任务无法运行。 |
| `TaskFailed` | 任务、检查、锁定或钩子失败。 |

在你的`listeners`包中定义一个[监听器](events.md#defining-listeners)，当任何任务失败时提醒你：

```go
func ReportFailedTask(ctx context.Context, e schedule.TaskFailed) error {
	slog.ErrorContext(ctx, "A scheduled task failed.", "task", e.Result.Task.Name, "error", e.Result.Err)

	return nil
}
```

要注册监听器，请将`laravel.Listen(ReportFailedTask)`添加到`listeners.All`。要了解有关监听器的更多信息，请查看[事件指南](events.md#registering-listeners)。

当任务运行时，Laravel 将任务的名称添加到您使用任务的`ctx`记录的每一行中，作为`task`字段，因此您可以在日志中找到任务的行，而无需自己记录其名称：

```text
level=INFO msg="Sent the emails." duration=1.204s task=emails:send
```

要了解有关 Laravel 添加到日志行的字段的更多信息，请查看日志指南的[命令、任务和计划任务](logging.md#command-context)部分。

<a name="scheduling-from-packages"></a>
## 从包中进行调度

包可以传送自己的任务，例如它每天早上生成的报告。包通过`app.Schedule`从其`Register`方法调度它们，Laravel 在应用程序自己的调度之前定义它们：

```go
func (Package) Register(app *laravel.Registrar) error {
	app.Commands(&GenerateReport{})
	app.Schedule(func(ctx context.Context, s *schedule.Schedule) {
		s.Command("reports:generate").DailyAt("06:00")
	})

	return nil
}
```

这里，`GenerateReport`是包的命令。要了解有关编写包的更多信息，请查看[包装指南](packages.md)。

<a name="testing"></a>
## 测试

调度程序仅决定任务何时运行，因此您的测试不需要运行它。每个任务都是一个命令、一个任务或一个函数，您可以直接使用测试客户端来测试其中每一个。对于每一项，编写您在没有安排的情况下要编写的测试。

在`Schedule`中内联编写的函数无法从测试中调用，因此请为传递给`Call`的函数指定一个自己的名称，并按该名称对其进行调度。例如，从[定义时间表](#defining-schedules)进行的夜间清理可能会移至`commands/schedule.go`中的`PruneRecentUsers`函数：

```go
package commands

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-recent-users", PruneRecentUsers).Daily()
}

func PruneRecentUsers(ctx context.Context) error {
	_, err := db.Table("recent_users").Delete(ctx)

	return err
}
```

然后，您的测试使用测试客户端的上下文调用该函数，该上下文携带测试的应用程序和数据库：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/commands"
	"app/tests"
)

func TestPruningRecentUsersEmptiesTheTable(t *testing.T) {
	client := tests.New(t)

	err := db.Table("recent_users").Insert(client.Context(), db.Values{"name": "Taylor"})
	if err != nil {
		t.Fatal(err)
	}

	if err := commands.PruneRecentUsers(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("recent_users", 0)
}
```

要测试计划命令，请使用`client.Command`运行其命令行，如控制台指南的[测试命令](console.md#testing-commands)部分所示。要测试计划的任务，请使用`client.Attempt`尝试运行一次，如队列指南的[测试队列任务](queues.md#testing-a-job)部分所示：

```go
client.Command("emails:send Taylor --force").AssertSuccessful()
client.Attempt(jobs.SendWeeklyDigest{}).AssertSucceeded()
```

如果您的任务工作取决于日期，例如涵盖上个月的报告，则在调用函数、命令或任务之前将[旅行](testing.md#time-travel) 改为该日期。要检查每个任务的运行时间，请运行[`schedule:list`](#listing-tasks)，它会显示每个任务的下一次运行时间。
