# 事件

- [简介](#introduction)
- [定义事件](#defining-events)
- [定义监听器](#defining-listeners)
    - [注册监听器](#registering-listeners)
    - [监听多个事件](#listening-for-several-events)
    - [来自包的监听器](#listeners-from-packages)
    - [查看监听器](#listing-listeners)
- [调度事件](#dispatching-events)
    - [失败](#failures)
    - [后台发送](#dispatching-in-the-background)
- [队列监听器](#queued-listeners)
    - [队列选项](#queue-options)
    - [任务方法](#job-methods)
    - [消除监听器的抖动](#debouncing-listeners)
- [数据库事务](#database-transactions)
    - [在事务中运行监听器](#running-listeners-in-the-transaction)
- [测试事件](#testing-events)
    - [模拟指定事件](#faking-selected-events)
    - [测试监听器](#testing-a-listener)
    - [测试队列监听器](#testing-queued-listeners)

<a name="introduction"></a>
## 简介

事件使您可以解耦应用程序的各个部分，因此单个操作可能会触发多个副作用。当客户下订单时，您可能需要通过电子邮件发送收据、记录审核日志条目并通知仓库。不要在每个新步骤中增加订单代码，而是调度一个`OrderPlaced`事件并让独立的监听器对其做出反应。

事件是一个普通的 Go 结构，监听器是一个接受上下文和事件的函数。您在`listeners.All`中列出您的监听器，并且您的代码用`event.Dispatch`调度事件。当您创建、更新或删除模型时，模型还会分派[模型事件](models.md#events)，并且[事件广播](broadcasting.md)允许您通过 WebSocket 将事件推送到浏览器。

<a name="defining-events"></a>
## 定义事件

事件是一个保存其监听器需要知道的内容的结构。您可以将您的事件保存在`events`包中：

```go
// events/order_placed.go
package events

type OrderPlaced struct {
	OrderID int64
	Email   string
	Total   int64
}
```

事件不需要方法或标签。将监听器所需的 ID 和值复制到事件中，而不是`*web.Request`，因此当命令或测试调度事件时监听器也可以工作。

<a name="defining-listeners"></a>
## 定义监听器

监听器是一个函数，它接受`context.Context`和一个事件，并返回`error`。新的应用程序将监听器保留在`listeners`包中。例如，该监听者通过电子邮件将`OrderReceipt`[可邮寄的](mail.md#writing-mailables)发送给客户：

```go
// listeners/send_receipt.go
package listeners

import (
	"context"

	"go.laravel.com/mail"

	"app/events"
	"app/mails"
)

func SendReceipt(ctx context.Context, e events.OrderPlaced) error {
	receipt := mails.OrderReceipt{OrderID: e.OrderID}

	return mail.To(mail.Addr(e.Email)).Send(ctx, receipt)
}
```

监听器通过其`ctx`到达应用程序的其余部分，就像处理函数通过`r`到达应用程序的其余部分一样。查询和模型写入`ctx`在您的数据库上运行，`config.From(ctx)`返回您的配置，[`services.From(ctx)`](services.md)返回您自己的服务，例如支付提供商的客户端。监听器接收调度事件所用的上下文，因此在请求期间，[`auth.User`](authentication.md#retrieving-the-logged-in-user)返回登录用户。

<a name="registering-listeners"></a>
### 注册监听器

监听器仅在您注册后运行。新应用程序在`listeners.All`中列出其监听器，将`bootstrap.Options`传递给应用程序。将每个函数包装在`laravel.Listen`中，它从函数的第二个参数中获取事件类型：

```go
// listeners/listeners.go
package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(SendReceipt),
	laravel.Listen(RecordAuditEntry),
}
```

一个事件可以有任意数量的监听器。它们按照您列出的顺序依次运行。

<a name="listening-for-several-events"></a>
### 监听多个事件

有时，一个监听器应该对多种事件做出反应，例如为用户所做的每个更改记录审核条目。当监听器的事件类型是接口时，监听器会接收实现该接口的每个事件。例如，如果每个可审计事件都有一个`AuditEntry`方法，则一个监听器可以记录所有这些事件：

```go
// listeners/record_audit_entry.go
package listeners

import (
	"context"

	"go.laravel.com/db"
)

type Auditable interface {
	AuditEntry() string
}

func RecordAuditEntry(ctx context.Context, e Auditable) error {
	return db.Table("audit_entries").Insert(ctx, db.Values{"entry": e.AuditEntry()})
}
```

`any`的监听器接收您的应用程序调度的每个事件。

<a name="listeners-from-packages"></a>
### 来自包的监听器

[包](packages.md)也可能对您的应用程序事件做出反应，例如向每个新用户发送报价。包在其`Register`方法中用`app.Listeners`注册其监听器：

```go
func (q *Quotes) Register(app *laravel.Registrar) error {
	app.Listeners(laravel.Listen(q.QuoteOnSignUp))

	return nil
}
```

包的监听器在应用程序自己的同一事件监听器之前运行。

<a name="listing-listeners"></a>
### 查看监听器

[控制台命令](console.md) `event:list` 按执行顺序列出各事件注册的监听器，并标明哪些在[派发时执行](#running-listeners-in-the-transaction)，哪些[进入队列](#queued-listeners)。

```shell
laravel event:list
```

默认只显示包名和符号名。`-vv` 显示完整路径，`--event` 按名称包含的文本筛选事件，`--json` 以 JSON 输出监听器列表。

```shell
laravel event:list --event=OrderPlaced
```

同一监听器出现两次就会执行两次。使用 `event:list` 可以快速发现重复注册。

<a name="dispatching-events"></a>
## 调度事件

要通知事件的监听者，请将事件与上下文一起传递给`event.Dispatch`。例如，给定`Order`[模型](models.md)，该函数创建一个订单并调度`OrderPlaced`：

```go
// store/orders.go
package store

import (
	"context"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func PlaceOrder(ctx context.Context, customer models.User, total int64) (models.Order, error) {
	order := models.Order{UserID: customer.ID, Total: total}
	if err := model.Create(ctx, &order); err != nil {
		return models.Order{}, err
	}

	err := event.Dispatch(ctx, events.OrderPlaced{
		OrderID: order.ID,
		Email:   customer.Email,
		Total:   total,
	})

	return order, err
}
```

`Dispatch`依次运行事件的监听器，并在全部完成后返回。处理函数用`r`调用`PlaceOrder`，这是`context.Context`，并且[命令](console.md)或任务传递它收到的`ctx`。

如果只有监听器需要订单明细，可以通过 `event.HasListeners` 在没有注册监听器时跳过查询。

```go
if event.HasListeners[events.OrderPlaced](ctx) {
	// Load the line items...
}
```

<a name="failures"></a>
### 失败

如果监听器返回错误，则事件的其余监听器不会运行，并且`Dispatch`返回该错误。将错误传递给`web.Fail`的处理函数以[错误响应](errors.md)响应。订单已保存，因此为了防止失败的监听器使请求失败，请使用`laravel.Report`报告错误而不是返回它：

```go
err := event.Dispatch(ctx, events.OrderPlaced{
	OrderID: order.ID,
	Email:   customer.Email,
	Total:   total,
})
if err != nil {
	laravel.Report(ctx, err)
}

return order, nil
```

在[数据库事务](#database-transactions)内，监听器在事务提交后运行，因此`db.Transaction`报告其错误。

<a name="dispatching-in-the-background"></a>
### 后台发送

当调用者不需要等待监听器时，例如 ping 分析服务的监听器，将事件分派为[背景工作](context.md#background-work)。 `laravel.Background`在自己的goroutine中运行dispatch并立即返回：

```go
placed := events.OrderPlaced{OrderID: order.ID, Email: customer.Email, Total: total}

laravel.Background(ctx, func(ctx context.Context) error {
	return event.Dispatch(ctx, placed)
})
```

在处理函数中，使用相同的函数调用`r.Background`。因为没有人等待监听器，Laravel [报告](errors.md#reporting-errors)他们的错误。在[数据库事务](#database-transactions)内，后台工作仅在事务提交后才开始，回滚会将其丢弃。当服务器[关闭](lifecycle.md#shutting-down)时，等待后台工作直至`SERVER_SHUTDOWN_TIMEOUT`。

> [!WARNING]
> 后台工作仅保留在内存中并且不会重试，因此崩溃或重新启动可能会丢失它。对于必须可靠完成的工作，请使用[队列监听器](#queued-listeners)。

<a name="queued-listeners"></a>
## 队列监听器

当监听器执行缓慢的工作时，例如发送电子邮件或调用其他服务，请改为在您的[队列](queues.md)上运行它。队列存储工作直到工作人员运行它，因此队列监听器有两个部分：一个[任务](queues.md#creating-jobs)，其字段保存工作所需的内容，其`Handle`方法执行工作，以及一个从事件构建任务的函数。例如，这个队列监听器替换了[定义监听器](#defining-listeners)中的`SendReceipt`函数：

```go
// listeners/send_receipt.go
package listeners

import (
	"context"

	"go.laravel.com/mail"

	"app/events"
	"app/mails"
)

type SendReceipt struct {
	OrderID int64
	Email   string
}

func QueueReceipt(e events.OrderPlaced) SendReceipt {
	return SendReceipt{OrderID: e.OrderID, Email: e.Email}
}

func (j SendReceipt) Handle(ctx context.Context) error {
	receipt := mails.OrderReceipt{OrderID: j.OrderID}

	return mail.To(mail.Addr(j.Email)).Send(ctx, receipt)
}
```

用`laravel.ListenQueued`注册监听器，它从函数的参数中获取事件的类型：

```go
var All = []laravel.Listener{
	laravel.ListenQueued(QueueReceipt),
}
```

调度`OrderPlaced`现在会推送`SendReceipt`任务，因此[队列工作进程](queues.md#running-the-worker)运行监听器的工作，而事件的其他监听器仍在调度中运行。 Laravel 将每个队列监听器的任务类型添加到队列的任务中，因此您无需将其列在`jobs.All`中。在数据库事务中，只有在事务提交后才会推送任务，就像任何[队列任务](queues.md#jobs-and-database-transactions)一样。

该任务是普通任务，因此其`Handle`可以[释放、删除或失败](queues.md#releasing-deleting-and-failing)运行。队列将任务的字段存储为 JSON，因此请从事件中复制工作所需的 ID 和值，如`QueueReceipt`所做的那样。任务字段还可以保存[模型](queues.md#models-in-jobs)，工作人员在`Handle`运行之前再次从数据库中读取该字段。如果此时模型的行已被删除，工作人员将删除任务而不运行它，除非任务的选项设置为`FailWhenMissingModels`。

<a name="queue-options"></a>
### 队列选项

收据电子邮件可能属于`emails`队列，并在您的邮件提供商出现故障时重试几次。给任务一个`JobOptions`方法来选择它的队列、尝试、退避和超时，至于[任意任务](queues.md#job-options)：

```go
func (SendReceipt) JobOptions() queue.Options {
	return queue.Options{
		Queue:   "emails",
		Tries:   3,
		Backoff: []time.Duration{time.Minute},
	}
}
```

要将任务推送到另一个连接，或延迟它，请在`listeners.All`中注册时在监听器上调用`Connection`和`Delay`：

```go
laravel.ListenQueued(QueueReceipt).Connection("redis").Delay(10 * time.Minute)
```

队列将任务存储在其类型名称下，例如`app/listeners.SendReceipt`。在重命名或移动任务可能仍在等待的队列监听器之前，请为任务提供返回旧名称的[`JobName`](queues.md#job-names)方法。

<a name="job-methods"></a>
### 任务方法

当队列监听器需要超过`Handle`个时，请为其任务提供此表中`Handle`下面的任何可选方法：

| 方法 | 目的 |
| --- | --- |
| `Handle(ctx) error` | 在工作线程上运行监听器的工作。 |
| `Failed(ctx, err) error` | 任务时清理[永远失败](queues.md#handling-failures)。 |
| `ShouldQueue() bool` | 返回`false`跳过推送该事件的任务。 |
| `JobOptions() queue.Options` | 选择任务的队列、尝试次数、退避、超时和[去抖](#debouncing-listeners)。 |
| `Middleware() []queue.Middleware` | 返回包裹`Handle`的[任务中间件](queues.md#job-middleware)。 |
| `DebounceID() string` | [去抖](#debouncing-listeners)组运行。 |

例如，此监听器为 50 美元或以上的订单奖励一张礼品卡（`Total`以美分为单位），并在每次尝试失败时记录一条警告：

```go
// listeners/reward_gift_card.go
package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/models"
)

type RewardGiftCard struct {
	OrderID int64
	Total   int64
}

func QueueGiftCard(e events.OrderPlaced) RewardGiftCard {
	return RewardGiftCard{OrderID: e.OrderID, Total: e.Total}
}

func (j RewardGiftCard) ShouldQueue() bool {
	return j.Total >= 5000
}

func (RewardGiftCard) JobOptions() queue.Options {
	return queue.Options{Queue: "rewards", Tries: 3}
}

func (j RewardGiftCard) Handle(ctx context.Context) error {
	return model.Create(ctx, &models.GiftCard{OrderID: j.OrderID, Amount: 500})
}

func (j RewardGiftCard) Failed(ctx context.Context, err error) error {
	slog.WarnContext(ctx, "Couldn't reward a gift card.", "order", j.OrderID, "error", err)

	return nil
}
```

`ShouldQueue`在任务推送之前运行，因此跳过的事件永远不会到达队列。

<a name="debouncing-listeners"></a>
### 消除监听器的抖动

同一事件在短时间内反复触发时，可能只需要处理最后一次。例如，用户在一分钟内保存五次个人资料，只应收到一封确认邮件。监听 [`model.Updated[models.User]`](models.md#events) 事件，并为任务设置`DebounceFor`选项，定义`DebounceID`方法以对相关事件分组：

```go
// listeners/send_profile_updated_email.go
package listeners

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

type SendProfileUpdatedEmail struct {
	User models.User `queue:"model"`
}

func QueueProfileUpdatedEmail(e model.Updated[models.User]) SendProfileUpdatedEmail {
	return SendProfileUpdatedEmail{User: e.Model}
}

func (SendProfileUpdatedEmail) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

func (j SendProfileUpdatedEmail) DebounceID() string {
	return strconv.FormatInt(j.User.ID, 10)
}

func (j SendProfileUpdatedEmail) Handle(ctx context.Context) error {
	return mail.To(j.User).Send(ctx, mails.ProfileUpdated{User: j.User})
}
```

现在，每个用户在上次更新后一分钟都会收到一封电子邮件。如果没有`DebounceID`，每个`SendProfileUpdatedEmail`个任务都会在所有用户中替换之前的任务。为了确保用户继续保存时电子邮件仍然会发出，请用`MaxWait`限制等待时间，例如`queue.Options{DebounceFor: time.Minute, MaxWait: 5 * time.Minute}`。

队列跟踪默认[缓存](cache.md)存储中的去抖任务，因此请使用每个服务器共享的存储，例如`database`或`redis`。要了解有关去抖选项的更多信息，请查看队列指南的[防抖任务](queues.md#debounced-jobs)部分。

<a name="database-transactions"></a>
## 数据库事务

在[数据库事务](database.md#transactions)内调度的事件会等到最外面的事务提交后再运行其监听器。如果事务回滚，Laravel 会丢弃挂起的事件，因此监听器永远不会发送收据或读取从未保存的行。在事务之外，`Dispatch`立即运行监听器。 [任务](queues.md#jobs-and-database-transactions)和[广播](broadcasting.md#delivery-and-transactions)也等待事务提交。

例如，此版本的`PlaceOrder`将订单及其付款一起保存，并且仅在两者都提交后才调度`OrderPlaced`：

```go
// store/orders.go
package store

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func PlaceOrder(ctx context.Context, customer models.User, total int64) (models.Order, error) {
	order := models.Order{UserID: customer.ID, Total: total}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &order); err != nil {
			return err
		}

		payment := models.Payment{OrderID: order.ID, Amount: total}
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.OrderPlaced{
			OrderID: order.ID,
			Email:   customer.Email,
			Total:   total,
		})
	})

	return order, err
}
```

在事务内部，`Dispatch`立即返回`nil`并保留事件直到提交。如果持有的监听器在提交后失败，则订单已保存，因此`db.Transaction`[报告](errors.md#reporting-and-carrying-on)监听器出错并返回`nil`。要了解有关等待提交的工作的更多信息，请查看数据库指南的[提交后工作](database.md#after-commit-work)部分。

用`db.Transaction`传递给其函数的`ctx`进行调度。来自函数外部的上下文，例如处理函数的`r`，不在事务中，因此它的调度会在提交之前立即运行监听器。

<a name="running-listeners-in-the-transaction"></a>
### 在事务中运行监听器

一些监听器必须参与事务本身，例如保留库存的事务，该事务应该成功或与订单一起回滚。将这些监听器注册为`laravel.ListenAtDispatch`，以便它们在您分派事件时立即运行，而不是等待提交：

```go
// listeners/reserve_stock.go
package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func ReserveStock(ctx context.Context, e events.OrderPlaced) error {
	return model.Create(ctx, &models.Reservation{OrderID: e.OrderID})
}
```

```go
var All = []laravel.Listener{
	laravel.ListenAtDispatch(ReserveStock),
	laravel.ListenQueued(QueueReceipt),
}
```

监听器接收到dispatch的`ctx`，它在事务中，所以它按照顺序写入commit或者roll back。它的错误失败`Dispatch`，并且从事务函数返回该错误会回滚事务。该事件的其他监听器仍在等待提交。保持这些监听器快速运行，因为事务在它们运行时保持其行锁。

有些事件作为一个整体属于事务内部，例如`StockReserved`事件，其每个监听器都写入必须按顺序回滚的行。要在调度时运行事件的每个监听器，包括那些用`laravel.Listen`注册的监听器，请为事件提供返回`true`的`AtDispatch`方法：

```go
type StockReserved struct {
	OrderID int64
}

func (StockReserved) AtDispatch() bool {
	return true
}
```

<a name="testing-events"></a>
## 测试事件

测试负责派发事件的代码时，通常只需检查它是否派发了正确的事件，监听器可以单独测试。`eventtest.New`会在测试应用中安装测试替身，记录派发的事件并阻止监听器运行。传入测试客户端后，即可对返回的替身进行断言：

```go
// tests/feature/orders_test.go
package feature_test

import (
	"testing"

	"go.laravel.com/eventtest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestPlacingAnOrderDispatchesAnEvent(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	dispatched := eventtest.New(client)

	client.ActingAs(&user).
		PostJSON("/api/orders", map[string]any{"total": 2500}).
		AssertCreated()

	dispatched.AssertDispatched[events.OrderPlaced]()

	dispatched.AssertDispatched(func(e events.OrderPlaced) bool {
		return e.Email == user.Email && e.Total == 2500
	})

	dispatched.AssertDispatchedTimes[events.OrderPlaced](1)
}
```

您还可以调用`AssertNotDispatched`（它采用类型或匹配函数）和`AssertNothingDispatched()`。要直接检查记录的事件，`dispatched.Dispatched[events.OrderPlaced]()`按发送顺序返回它们。

测试替身也会记录模型事件，例如工厂创建的用户的`model.Created[models.User]`事件。在安装模拟品之前创建测试所需的行，如上面的测试所示，因此模拟品仅记录请求分派的内容。每个测试都使用`tests.New`构建自己的应用程序，因此并行运行的测试永远不会看到彼此的事件。

<a name="faking-selected-events"></a>
### 模拟指定事件

要仅模拟特定事件，而所有其他事件照常运行其监听器，请将它们命名为`eventtest.Only`：

```go
dispatched := eventtest.New(client,
	eventtest.Only(events.OrderPlaced{}, events.OrderCancelled{}),
)
```

要模拟除特定事件之外的所有事件，请使用`eventtest.Except`，例如`eventtest.New(client, eventtest.Except(events.OrderShipped{}))`。

<a name="testing-a-listener"></a>
### 测试监听器

要测试单个监听器而不运行同一事件的其他监听器，请使用`client.Context()`和事件调用监听器。上下文承载了被测试的应用程序，因此监听器的查询运行在测试的数据库上，并假装你安装在客户端上，例如[邮件测试替身](mail.md#testing)，也适用于监听器：

```go
func TestReservingStock(t *testing.T) {
	client := tests.New(t)

	if err := listeners.ReserveStock(client.Context(), events.OrderPlaced{OrderID: 42}); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("reservations", db.Values{"order_id": 42})
}
```

使用[`RefreshDatabase`](testing.md#refreshing-the-database)，一旦应用程序自己的事务提交，等待提交的监听器仍然会运行，即使测试之后回滚所有内容。

<a name="testing-queued-listeners"></a>
### 测试队列监听器

队列监听器推送任务。要验证调度事件是否已将监听器的任务排队，请使用[队列测试替身](queues.md#faking-the-queue)：

```go
func TestPlacingAnOrderQueuesTheReceipt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)

	client.ActingAs(&user).
		PostJSON("/api/orders", map[string]any{"total": 2500}).
		AssertCreated()

	queued.AssertPushed(func(job queuetest.Job[listeners.SendReceipt]) bool {
		return job.Job.Email == user.Email && job.Queue == "emails"
	})
}
```

事件测试替身会阻止监听器执行，同时启用事件和队列测试替身时，就不会有任何任务进入队列。测试队列监听器时，只启用队列测试替身。

要测试任务的工作，例如发布或失败，请使用您的函数构建任务并使用[`client.Attempt`](queues.md#testing-a-job)运行一次尝试：

```go
job := listeners.QueueReceipt(events.OrderPlaced{
	OrderID: 42,
	Email:   "taylor@example.com",
	Total:   2500,
})

client.Attempt(job).AssertSucceeded()
```
