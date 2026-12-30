# 并发与任务

- [简介](#introduction)
- [同时运行工作](#running-work-concurrently)
    - [取第一个结果](#taking-the-first-result)
    - [限制同时运行的数量](#limiting-how-many-run-at-once)
- [时间限制和暂停](#time-limits-and-pauses)
- [后台工作](#background-work)
- [开始任务](#starting-a-task)
- [事务中的任务](#tasks-in-a-transaction)
- [周期性任务](#ticks)
    - [选择周期性任务运行的位置](#choosing-where-ticks-run)
    - [测试周期性任务](#testing-ticks)

<a name="introduction"></a>
## 简介

一个请求常常需要多项互不依赖的数据，例如仪表盘上的用户数和订单数。并发加载时，等待时间取决于最慢的查询，无须把多个查询的耗时相加。让 webhook 得知订单已发货这样的操作，甚至可以完全移到响应之后执行。

`task`包同时运行工作，给工作一个时间限制，并在一个 goroutine 中开始工作，您稍后会收集其结果。更喜欢它而不是纯粹的`go`声明。您传递的每个函数都会接收一个上下文，其中包含调用者的应用程序、登录用户和跟踪，因此查询、缓存、HTTP 客户端和日志记录在其中的工作就像在处理函数中一样。函数中的panic会以错误的形式返回给您，并以`500`响应，其中您自己的 goroutine 中的panic会结束整个过程。

<a name="running-work-concurrently"></a>
## 同时运行工作

要同时运行多个函数并等待所有函数，请将它们传递给`task.Run`。每个函数都会写入自己的结果，并且每个函数返回后`Run`都会返回，因此处理函数可以读取其之后的结果。例如，此仪表板处理函数同时对用户和订单进行计数：

```go
package dashboard

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	var users, orders int

	err := task.Run(r,
		func(ctx context.Context) (err error) {
			users, err = db.Table("users").Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			orders, err = db.Table("orders").Count(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"users": users, "orders": orders})
}
```

将每个函数的`ctx`传递给其工作，而不是`r`。当一个函数失败时，`Run`返回该函数的错误，并且其他函数的上下文以该错误为原因结束，因此仍在运行中的查询或 HTTP 请求会提前停止，而不是做没人会读到的工作。

当您有两个各自返回一个值的函数时，`task.Both`会同时运行它们并返回两个值，而无需声明外部变量：

```go
users, orders, err := task.Both(r,
	func(ctx context.Context) (int, error) { return db.Table("users").Count(ctx) },
	func(ctx context.Context) (int, error) { return db.Table("orders").Count(ctx) },
)
```

当任务集是动态决定的时，例如在循环中或在条件后面，用`task.NewGroup`创建一个组，用`g.Go`启动每个函数，并用`g.Wait`等待所有函数：

```go
g := task.NewGroup(r)
g.Go(func(ctx context.Context) error { return syncContacts(ctx) })
if includeBilling {
	g.Go(func(ctx context.Context) error { return syncInvoices(ctx) })
}
if err := g.Wait(); err != nil {
	return web.Fail(err)
}
```

<a name="taking-the-first-result"></a>
### 取第一个结果

有时，两个服务可以回答同一问题，您只需要先回答即可。要对多个函数进行竞争并在其中一个完成后立即继续，请将它们传递给`task.First`，这将返回第一个要返回的函数的结果。例如，此处理函数查询两个汇率提供程序并以先回答者为准进行响应：

```go
package rates

import (
	"context"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Latest(r *web.Request) *web.Response {
	res, err := task.First(r,
		func(ctx context.Context) (*httpclient.Response, error) {
			return httpclient.Get(ctx, "https://rates.example.com/latest")
		},
		func(ctx context.Context) (*httpclient.Response, error) {
			return httpclient.Get(ctx, "https://backup-rates.example.com/latest")
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

第一个返回的函数获胜，即使它返回错误。一旦一个函数获胜，`First`就会结束其他函数的上下文并不等待它们就返回，因此它们的请求被取消，它们的结果被丢弃。查询和 HTTP 请求在其上下文结束时停止，但您自己的函数也应该检查其`ctx`，因此它在丢失后不会继续运行。

<a name="limiting-how-many-run-at-once"></a>
### 限制同时运行的数量

有时，您需要获取一系列内容，例如用户所属的每个组织的个人资料，并且您调用的 API 会限制您一次可以发送的请求数量。 `task.Map`为每一项调用一个函数，最多同时运行您指定的调用次数，并按照项的顺序返回结果。例如，此处理函数获取每个组织的配置文件，一次五个：

```go
package organizations

import (
	"context"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	orgs := []string{"laravel", "golang", "kubernetes"}

	responses, err := task.Map(
		r,
		orgs,
		5,
		func(ctx context.Context, org string) (*httpclient.Response, error) {
			return httpclient.URLParameters("org", org).Get(ctx, "https://api.github.com/orgs/{org}")
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	profiles := make([]map[string]any, len(responses))
	for i, res := range responses {
		profile, err := res.JSON[map[string]any]()
		if err != nil {
			return web.Fail(err)
		}
		profiles[i] = profile
	}

	return web.JSON(profiles)
}
```

`responses[0]`是对`laravel`的响应，以先完成的请求为准。当一个调用失败时，`Map`返回该调用的错误，不再启动更多调用，并结束仍在运行的调用的上下文，如`task.Run`所做的那样。

若无需收集每次调用的结果，请使用 `task.Each`。例如，向一组收件地址发送[欢迎邮件](mail.md)，每次最多同时发送五封。

```go
err := task.Each(r, emails, 5, func(ctx context.Context, email string) error {
	return mail.To(mail.Addr(email)).Send(ctx, welcome)
})
```

<a name="time-limits-and-pauses"></a>
## 时间限制和暂停

只要远程服务需要，传出请求就会等待，如果服务挂起，这可能会占用您的处理函数。要强制执行截止日期，请将限制和函数传递给`task.Timeout`。函数的上下文在极限处结束，`Timeout`返回函数的结果，或者当极限首先通过时返回`*task.TimeoutError`：

```go
package rates

import (
	"context"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Latest(r *web.Request) *web.Response {
	res, err := task.Timeout(r, 3*time.Second, func(ctx context.Context) (*httpclient.Response, error) {
		return httpclient.Get(ctx, "https://rates.example.com/latest")
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

一旦超过限制，`Timeout`就会返回，即使函数忽略其上下文，并且以`*task.TimeoutError`失败的处理函数会以`504 Gateway Timeout`响应。当作品有后备时，用`errors.AsType`检查是否有错误，并使用后备代替，例如您上次存储在[缓存](cache.md)中的费率：

```go
func Latest(r *web.Request) *web.Response {
	res, err := task.Timeout(r, 3*time.Second, func(ctx context.Context) (*httpclient.Response, error) {
		return httpclient.Get(ctx, "https://rates.example.com/latest")
	})
	if _, ok := errors.AsType[*task.TimeoutError](err); ok {
		rates, _, err := cache.Get[string](r, "rates")
		if err != nil {
			return web.Fail(err)
		}

		return web.Text(rates)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

要暂停，例如在调用限制调用频率的 API 之间，请使用`task.Sleep`。与`time.Sleep`不同的是，当上下文结束时，例如当访问者离开或服务器关闭时，它会提前返回并出现错误，因此长时间的暂停不会让无人需要的工作继续运行：

```go
if err := task.Sleep(ctx, 500*time.Millisecond); err != nil {
	return err
}
```

<a name="background-work"></a>
## 后台工作

当用户不需要等待某些工作完成时，可以从`r.Background`开始。当你的处理函数返回其响应时，工作立即在它自己的 goroutine 中开始。例如，此处理函数将订单标记为已发货，并告诉后台的 Webhook：

```go
package orders

import (
	"context"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"
)

func Ship(r *web.Request) *web.Response {
	id, err := r.PathInt("order")
	if err != nil {
		return web.Fail(err)
	}

	// Mark the order as shipped...

	r.Background(func(ctx context.Context) error {
		_, err := httpclient.JSON(map[string]int64{"order_id": id}).
			EnsureSuccessful().
			Post(ctx, "https://example.com/webhooks/shipped")

		return err
	})

	return web.Back()
}
```

工作的上下文承载应用程序，但不承载请求的取消或事务，因此一旦发送响应，工作就会继续。在开始之前从请求中读取工作所需的内容，例如上面的订单 ID，因为一旦处理函数返回，请求的正文和上传就会消失。 Laravel [报告](errors.md#reporting-errors) 工作的错误或panic，因为它报告了处理函数。在事务内部，一旦事务提交，工作就会开始，因此 Webhook 永远不会听说已回滚的订单。

在正常关闭期间，服务器等待正在进行的后台工作，直至`SERVER_SHUTDOWN_TIMEOUT`。命令和任务通过将其`ctx`传递给`laravel.Background`来启动后台工作，命令在进程退出之前等待其后台工作。要了解更多信息，请查看控制台指南的[背景工作](console.md#background-work)部分。

> [!WARNING]
> 后台任务不具备[队列](queues.md)的可靠性。失败时不会重试，进程崩溃时尚未完成的操作也会丢失。信用卡扣款或发送收据等必须成功的操作应派发到队列。

<a name="starting-a-task"></a>
## 开始任务

有时您想要开始一些工作，同时做其他事情，然后在同一个处理函数中收集工作结果。 `task.Go`在自己的goroutine中启动一个函数并立即返回`*task.Task`，任务的`Wait`方法等待该函数并返回其结果。诸如`db.Table("orders").Count`这样的方法值已经是上下文的函数，因此您可以直接传递它：

```go
package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	orders := task.Go(r, db.Table("orders").Count)

	users, err := db.Table("users").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	orderCount, err := orders.Wait()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"users": users, "orders": orderCount})
}
```

`Wait`返回函数的错误，或者将其中的panic作为错误。 Laravel 不会自行报告任务的错误，因此请从您的处理函数返回它或自己[报告](errors.md#reporting-errors)它。

当请求结束时，函数的上下文结束。如果你从未调用`Wait`，该函数仍然运行，但服务器关闭时不会等待它。对于需要正常关闭的工作，请使用[背景工作](#background-work)。

<a name="tasks-in-a-transaction"></a>
## 事务中的任务

在事务内部，例如在`db.Transaction`内部或在使用[`RefreshDatabase`](testing.md#refreshing-the-database)的测试中，您传递给`task`包的函数仍然同时运行，并且它们的查询在事务中运行。事务一次运行一个查询，因此函数的查询在其连接上轮流进行，而它们的其他工作（例如 HTTP 请求）则同时运行。这意味着使用`task.Run`加载数据的处理函数在测试中的工作方式与在生产中的工作方式相同。要在事务中运行您自己的 goroutine，请查看数据库指南的[事务中的并发工作](database.md#concurrent-work-in-a-transaction)部分。

<a name="ticks"></a>
## 周期性任务

有时，应用程序的每个进程都会在内存中保存状态，例如每隔几秒缓冲和刷新的视图计数，而不是在每个请求时写入数据库。一个刻度在每个正在运行的服务器进程和每个[队列工作进程](queues.md#running-the-worker)内每隔一定时间运行一个函数。在`bootstrap/app.go`中列出`Options.Ticks`中的勾号：

```go
func Options() laravel.Options {
	return laravel.Options{
		// ...
		Ticks: []laravel.Tick{
			{
				Name:          "flush-view-counts",
				Every:         10 * time.Second,
				When:          func(host laravel.Host) bool { return host.IsServer() },
				Run:           flushViewCounts,
				RunOnShutdown: true,
			},
		},
	}
}

func flushViewCounts(ctx context.Context) error {
	return services.From(ctx).ViewCounts.Flush(ctx)
}
```

这里`ViewCounts`代表你自己的一个服务，将计数缓冲在内存中。勾选的`Run`函数接收承载应用程序的上下文，因此您的服务、配置、查询和日志记录在其中工作，就像在处理函数中一样。 Laravel [报告](errors.md#reporting-errors) 一个周期性任务的错误或panic，因为它报告了一个处理函数，并且下一个周期性任务照常运行。 A[包](packages.md)在其`Register`方法中添加`app.Ticks`的刻度。

间隔从前一个刻度结束时开始计算，因此刻度永远不会重叠。您可以使用以下字段配置勾选：

| 领域 | 效果 |
| --- | --- |
| `Name` | 在其日志行和[测试](#testing-ticks)中为刻度命名。每个周期性任务都需要一个自己的名字。 |
| `Immediately` | 流程一开始就运行第一个刻度，而不是稍后运行一个时间间隔。 |
| `Jitter` | 随机等待比间隔长得多或短得多的时间，因此一起启动的进程不会步调一致。必须小于`Every`。 |
| `RunOnShutdown` | 当进程停止时，在请求、任务和正在进行的后台工作完成后，最后运行一次勾号，这样它们缓冲的内容就不会丢失。 |
| `When` | 仅在函数返回`true`的[主机](#choosing-where-ticks-run)处运行勾选。 |

刻度线在`serve`、每个[队列工作进程](queues.md#running-the-worker)（`queue:work`）以及实现`WithTicks() bool`的[长时间运行的控制台命令](console.md#long-running-commands)中运行。其他命令、调度程序和测试不会单独运行它们。

> [!NOTE]
> 每个符合条件的进程都会独立执行每个周期性任务。如果某项操作应在所有服务器中只运行一次，或需要在一天中的指定时刻运行，请使用[调度程序](scheduling.md)。

<a name="choosing-where-ticks-run"></a>
### 选择周期性任务运行的位置

有些勾选仅适用于一种流程。例如，如果只有 HTTP 请求增加缓冲视图计数，则队列工作人员无需刷新任何内容。在周期性任务上设置`When`以检查当前的`laravel.Host`并在周期性任务应该运行时返回`true`（Laravel 在每次周期性任务之前调用`When`，因此您还可以检查配置值）：

```go
Ticks: []laravel.Tick{
	{
		Name:  "flush-view-counts",
		Every: 10 * time.Second,
		When:  func(host laravel.Host) bool { return host.IsServer() },
		Run:   flushViewCounts,
	},
	{
		Name:  "flush-job-metrics",
		Every: 10 * time.Second,
		When:  func(host laravel.Host) bool { return host.IsWorker() },
		Run:   flushJobMetrics,
	},
	{
		Name:  "flush-priority-metrics",
		Every: 10 * time.Second,
		When: func(host laravel.Host) bool {
			return host.IsWorker() && slices.Contains(host.Queues, "high")
		},
		Run: flushPriorityMetrics,
	},
}
```

`host.IsServer()`匹配HTTP服务器，`host.IsWorker()`匹配`queue:work`（与`host.Connection`和`host.Queues`），`host.IsCommand()`匹配启用勾选的[长时间运行的命令](console.md#long-running-commands)（与`host.Command`）。

您还可以通过调用`laravel.CurrentHost(ctx)`来检查应用程序中任何位置的当前主机，例如任务或服务内部。它在一次性控制台命令和测试中返回`false`：

```go
if host, ok := laravel.CurrentHost(ctx); ok && host.IsWorker() {
	// Running in a queue worker...
}
```

<a name="testing-ticks"></a>
### 测试周期性任务

测试不会在计时器上运行。要在测试中运行周期性任务，请使用周期性任务的名称调用客户端的`Tick`方法，然后断言周期性任务做了什么。使用[`RefreshDatabase`](testing.md#refreshing-the-database)，蜱的查询在客户端的事务中运行：

```go
func TestFlushingSavesViewCounts(t *testing.T) {
	client := tests.New(t)

	if err := client.Tick("flush-view-counts"); err != nil {
		t.Fatal(err)
	}

	// Assert on what the tick saved...
}
```
