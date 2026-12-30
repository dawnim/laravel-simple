# 上下文

- [简介](#introduction)
    - [每个上下文来自哪里](#where-each-context-comes-from)
- [添加到上下文](#adding-to-the-context)
    - [隐藏值](#hidden-values)
    - [添加自定义值](#adding-values-of-your-own)
- [使用 Once 缓存结果](#memoizing-with-once)
    - [键值](#keyed-values)
- [结束回调](#finish-callbacks)
    - [合并重复回调](#deduplicating-callbacks)
- [当请求结束时](#when-a-request-ends)
- [响应后运行工作](#running-work-after-the-response)
- [后台工作](#background-work)

<a name="introduction"></a>
## 简介

每个请求和每条控制台命令都在各自的上下文中运行。这个上下文是标准 Go`context.Context`，包含应用实例以及该请求或命令专属的值。在处理函数中，请求`r`本身就是这个上下文。

在应用程序的深处，函数通常需要配置值、路由的 URL 或服务。不要将应用程序传递给每个可能需要它的函数，而是给函数一个`ctx context.Context`作为其第一个参数。 Laravel 的函数，例如`config.From`、`urls.Route`和`services.From`，从该上下文中读取它们需要的内容。

例如，`models/user.go`中的`User`模型上的方法可以构建用户的个人资料 URL，而不将应用程序作为参数：

```go
package models

import (
	"context"

	"go.laravel.com/urls"
)

func (u *User) ProfileURL(ctx context.Context) (string, error) {
	return urls.Route(ctx, "users.show", u)
}
```

处理函数调用`user.ProfileURL(r)`，并且在请求之外运行的代码传递它收到的`ctx`。由于`r`与`r.Context()`返回的上下文相同，因此您也可以将`r`传递给任何其他采用上下文的Go库，例如HTTP客户端。

<a name="where-each-context-comes-from"></a>
### 每个上下文来自哪里

Laravel 为您的代码提供一个上下文，该上下文承载应用程序在任何地方运行该代码。处理函数和[中间件](middleware.md)接收请求`r`。 [队列任务](queues.md)、[监听器](events.md)、[命令](console.md)和[计划任务](scheduling.md)各自收到一个`ctx`，您的[测试](testing.md#calling-your-code-directly)到`client.Context()`也是如此。任务、命令或计划任务没有登录用户，因此请在[模型场](queues.md#models-in-jobs)中为任务指定其所代表的用户。

将您自己的函数的参数声明为`context.Context`，而不是`*web.Request`。接受`*web.Request`的函数只能在请求期间运行，而接受上下文的函数也可以从任务、命令或测试中运行。有关请求的其他所有内容都保留在请求本身上，例如其输入、会话和路由，因此请在处理函数中读取所需的值并将它们作为参数传递。

如果您传递一个不包含应用程序的上下文，例如`context.Background()`或`t.Context()`，Laravel 的函数会出现panic，并显示一条消息，该消息命名该函数并说明要传递哪个上下文：

```text
urls.Route needs the application's context, but ctx doesn't carry it: pass the request, the ctx that your job, listener, or command received, or client.Context() in a test, not context.Background() or t.Context()
```

在保存应用程序但在所有这些位置之外运行的代码中，例如您自己的`main`函数，`app.Context(ctx)`返回承载应用程序的上下文。

<a name="adding-to-the-context"></a>
## 添加到上下文

当您阅读日志时，您通常想知道线路来自哪个租户或用户。 `log`包将这样的值添加到上下文中，并且您使用该上下文记录的每一行都包含它们，因此您可以找到租户请求记录的每一行。 [中间件](middleware.md)是添加它们的好地方：

```go
package tenants

import (
	"strings"

	"go.laravel.com/log"
	"go.laravel.com/web"
)

func Identify(r *web.Request, next web.Next) *web.Response {
	// acme.example.com is the acme tenant...
	tenant, _, _ := strings.Cut(r.Host, ".")

	return next(r.WithContext(log.With(r, "tenant", tenant)))
}
```

与`context.WithValue`一样，`log.With`返回一个新的上下文，而不是更改您传递给它的上下文，因此`Identify`中间件将请求传递给`r.WithContext`。再次添加键会替换其值。使用`slog`的上下文函数之一进行记录，例如`slog.InfoContext`，因此该行包含对数值，以及 Laravel 为您添加的[请求的ID](logging.md#request-ids)：

```go
slog.InfoContext(ctx, "Order placed.", "order", order.ID)
```

请求中稍后运行的任何代码都可以读回带有`log.Value`的值，该值报告上下文是否携带密钥。你可以用`log.Without`删除一个键，它也会返回一个新的上下文：

```go
if tenant, ok := log.Value(ctx, "tenant"); ok {
	slog.InfoContext(ctx, "Tenant found.", "slug", tenant.String())
}
```

[队列任务](queues.md)以调度它的上下文的日志值开头，因此任务的日志行带有与请求相同的租户。当请求报告服务器错误时，报告也会携带日志值，您的[报告钩子](errors.md#reporting-errors)可以用`log.Attrs(r)`读取它们，例如在错误跟踪器中标记错误。要查看日志值在日志文件中的外观，请查看日志记录指南的[添加上下文](logging.md#adding-context)部分。

<a name="hidden-values"></a>
### 隐藏值

有时，队列任务需要一个不应出现在日志中的值，例如充当另一个用户的管理员的 ID。添加`log.WithHidden`，上下文的任务携带该内容，但其日志行不显示。使用`log.Hidden`读回该值，这将其返回为您命名的类型，并使用`log.WithoutHidden`将其删除：

```go
ctx = log.WithHidden(ctx, "impersonator", admin.ID)

impersonator, ok := log.Hidden[int64](ctx, "impersonator")
```

任务以 JSON 形式接收隐藏值，因此请命名该值的 JSON 解码成的类型，例如 ID 为`int64`。

<a name="adding-values-of-your-own"></a>
### 添加自定义值

对于仅在同一请求中编码需要的值，例如子域名的团队，请改为用`context.WithValue`将其添加到上下文中。将上下文密钥保留为一个包的私有状态，并为该包提供一个读取该值的函数，这样其他包就无法覆盖该值或将其读取为错误类型。例如，这个`teams`包将团队加载到其`Resolve`中间件中，并从`FromContext`返回它：

```go
package teams

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

func Resolve(r *web.Request, next web.Next) *web.Response {
	team, err := model.Query[models.Team]().
		WhereEq("slug", r.PathValue("team")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	ctx := context.WithValue(r.Context(), contextKey{}, team)

	return next(r.WithContext(ctx))
}

func FromContext(ctx context.Context) (models.Team, bool) {
	team, ok := ctx.Value(contextKey{}).(models.Team)

	return team, ok
}
```

`Resolve`中间件后面的处理函数调用`teams.FromContext(r)`，处理函数将其上下文传递给的任何函数也是如此。仅将上下文用于描述整个请求的值，例如团队。当只有一个函数需要值时，请将值作为参数传递，因为函数的签名无法显示函数从上下文中读取的内容。

<a name="memoizing-with-once"></a>
## 使用 Once 缓存结果

有时，请求的多个部分需要相同的值，例如处理函数和共享 Inertia 属性显示的用户计数。不要查询两次，而是用`laravel.Once`包装加载值的函数。该函数每个请求运行一次，同一请求中的后续调用将获取第一个调用的结果。将包装的函数声明为包变量，例如在`User`模型旁边的`models/user.go`中：

```go
package models

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"
)

var UserCount = laravel.Once(func(ctx context.Context) (int, error) {
	return model.Query[User]().Count(ctx)
})
```

处理函数呼叫`models.UserCount(r)`。即使多个 goroutine 同时发出请求，该函数也会运行一次。仅记住当前请求的结果，因此下一个请求会再次运行该函数，并且每个任务尝试、命令和计划任务的运行都会记住自己的结果。 `Once`像任何其他结果一样记住错误，因此失败的查询在下一个请求之前不会再次运行。不会记住发生panic或由于上下文结束而失败的调用。

每个调用者都会得到相同的结果，因此当函数返回指针、切片或映射时，每个调用者都会共享它指向的内容。不要在一个调用者中更改该值，或者在更改之前复制它。

<a name="keyed-values"></a>
### 键值

当函数接受参数（例如用户 ID）时，请使用`laravel.OnceFor`，它会记住每个参数的单独结果。在请求中调用两次`models.FindUser(r, 1)`查询数据库一次，而`models.FindUser(r, 2)`运行自己的查询并记住自己的结果：

```go
var FindUser = laravel.OnceFor(func(ctx context.Context, id int64) (User, error) {
	return model.Find[User](ctx, id)
})
```

参数必须是Go可以与`==`进行比较的值，例如`int64`ID或`string`。例如，传递`user.ID`而不是整个`User`。

<a name="finish-callbacks"></a>
## 结束回调

请求、命令或队列任务结束时，可能需要清理资源或写出缓冲的数据。例如，文件导入时创建的临时目录，即使中途出错也要移除。可以使用 `laravel.OnFinish` 注册回调。

```go
package contacts

import (
	"context"
	"os"

	laravel "go.laravel.com"
)

func Import(ctx context.Context, workingDir string) error {
	laravel.OnFinish(ctx, func(ctx context.Context) error {
		return os.RemoveAll(workingDir)
	})

	// Read and import the contacts...

	return nil
}
```

即使处理函数返回错误，Laravel 也会按注册顺序执行所有回调，并提供相同的上下文值。如果某个回调返回错误或发生 panic，Laravel 会报告问题并继续执行其余回调，不会改变响应或退出码。

HTTP 请求的结束回调会在发送响应前执行。如果不希望回调延迟响应，可以改为[后台运行](#background-work)。

<a name="deduplicating-callbacks"></a>
### 合并重复回调

在一次请求或任务中，同一段代码可能反复执行。例如，监听器在批量导入时会暂存多次写入。调用 `laravel.OnFinishFor` 并传入一个键，可以让 Laravel 为每个键只保留一个待执行的回调。

```go
laravel.OnFinishFor(ctx, "bulk-ops", func(ctx context.Context) error {
	// Flush buffered changes...

	return nil
})
```

使用相同的键再次调用 `laravel.OnFinishFor`，会在原来的位置替换之前的回调。键可以是任意可比较的 Go 值，因此扩展包可以使用未导出的结构体类型，避免与其他调用方冲突。

<a name="when-a-request-ends"></a>
## 当请求结束时

请求的上下文还包含一件事：是否有人仍然需要该请求的工作。当访问者离开时，例如关闭页面，当路由的[超时](routing.md#timeouts)通过时，当服务器为[关闭](lifecycle.md#shutting-down)并且请求在截止日期仍在运行时，以及一旦 Laravel 发送了响应，Laravel 会取消上下文。对于超时或关闭，Laravel 用`503`回答访问者。

Go 无法从外部停止正在运行的函数，因此取消上下文并不会结束您的处理函数。相反，它结束了监视上下文的工作。接收到`r`的查询会立即返回一个错误，您的处理函数会因该错误而失败，并且 Laravel 会回答但不会报告该错误，因为处理函数没有做错任何事情。因此，将`r`传递给每个查询和 HTTP 调用的处理函数不需要其他代码来处理超时和关闭。

仅计算而不等待查询或调用的循环永远不会看到取消。如果循环运行时间较长，请在每次循环时自行检查上下文：

```go
for _, row := range rows {
	if err := r.Err(); err != nil {
		return web.Fail(err)
	}

	total += score(row)
}
```

<a name="running-work-after-the-response"></a>
## 响应后运行工作

某些清理操作必须等响应发送完毕后才能执行，例如删除下载所用的临时文件。通过 `r.AfterResponse` 注册清理函数，Laravel 会在响应发送完毕后执行它，无论请求成功还是失败。

```go
package reports

import (
	"os"

	"go.laravel.com/web"
)

func Download(r *web.Request) *web.Response {
	path, err := build(r, r.PathValue("report"))
	if err != nil {
		return web.Fail(err)
	}

	r.AfterResponse(func() { os.Remove(path) })

	return web.Download(path, "report.pdf")
}
```

这里的 `build` 代表生成报表并返回文件路径的自定义函数。执行 `AfterResponse` 时，请求上下文已经结束，但连接要等所有回调返回后才会释放。因此只将它用于快速清理，耗时操作请放到[后台任务](#background-work)中执行。

<a name="background-work"></a>
## 后台工作

以`go`开头的 goroutine 仅获取您传递给它的上下文。如果你传递`r`，那么一旦发送响应，goroutine 的查询就会失败，因为请求的上下文此时已经结束，并且 goroutine 中的panic会结束你的整个应用程序。要运行不需要等待响应的工作，例如告诉 webhook 订单已发货，请以`r.Background`开始，处理函数将不等待而返回：

```go
package orders

import (
	"context"

	"go.laravel.com/web"

	"app/store"
	"app/webhooks"
)

func Ship(r *web.Request) *web.Response {
	order, err := store.ShipOrder(r, r.PathValue("order"))
	if err != nil {
		return web.Fail(err)
	}

	r.Background(func(ctx context.Context) error {
		return webhooks.OrderShipped(ctx, order.ID)
	})

	return web.Back()
}
```

这里`app/store`和`app/webhooks`代表你自己的代码。工作的`ctx`承载了应用程序和您的[添加了](#adding-to-the-context)值，并且它共享请求的`Once`结果，但是发送响应时它并没有结束，因此将`ctx`传递给工作，而不是`r`。如果您在[事务](database.md#transactions)内开始工作，则一旦事务提交，它就会开始，并且回滚会丢弃它。在开始之前，请先从请求中读取工作所需的内容，因为处理函数会在此处加载`order`，因为一旦处理函数返回，Laravel 就会关闭请求正文并删除其上传的文件。

当工作返回错误或panic时，Laravel [报告](errors.md#reporting-errors)它，因为它报告处理函数。当服务器[关闭](lifecycle.md#shutting-down)时，等待后台工作，最多`SERVER_SHUTDOWN_TIMEOUT`。在您的测试中，请求仅在其启动的后台工作完成后才返回，因此您的断言可以看到该工作做了什么。

具有`ctx`而不是请求的代码，例如[命令](console.md#background-work)、任务或计划任务，以`laravel.Background`开始后台工作。命令在进程退出之前等待其启动的后台工作：

```go
laravel.Background(ctx, func(ctx context.Context) error {
	return webhooks.PostPublished(ctx, post.ID)
})
```

当您稍后在同一个处理函数中需要工作结果，或者想要一次运行多个操作时，请勾选[并发和任务指南](tasks.md)。

> [!WARNING]
> 后台执行不提供[队列](queues.md)的可靠性。失败后不会重试，如果进程崩溃，或发布时没能在关闭时限内完成，任务就会丢失。信用卡扣款、发送收据等必须完成的操作应派发到队列。
