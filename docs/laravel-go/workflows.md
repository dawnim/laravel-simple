# 持久化工作流

- [简介](#introduction)
    - [工作流实例如何推进](#how-a-run-advances)
- [设置](#setup)
    - [工作流程表](#the-workflow-tables)
    - [选择存储后端](#choosing-a-store)
- [定义工作流程](#defining-workflows)
- [开始运行](#starting-runs)
    - [确保工作流只启动一次](#starting-a-run-once)
    - [属性](#attributes)
    - [删除运行数据](#deleting-a-runs-data)
- [步骤](#steps)
    - [重试和超时](#retries-and-timeouts)
    - [永久步骤失败](#permanent-step-failures)
    - [并行步骤](#parallel-steps)
- [`Handle`的规则](#rules-for-handle)
    - [工作流仍在运行时修改其定义](#changing-a-workflow-with-runs-in-flight)
- [睡觉](#sleeping)
- [等待并恢复](#waiting-and-resuming)
    - [提前恢复工作流](#early-resumes)
    - [带类型的令牌](#typed-tokens)
    - [恢复 URL](#resume-urls)
    - [收件箱](#inboxes)
- [检查和取消运行](#inspecting-and-cancelling-runs)
    - [命令](#commands)
- [事件](#events)
- [写一个存储后端](#writing-a-store)
- [测试](#testing)
    - [模拟工作流启动](#faking-starts)
    - [在测试中运行工作流程](#running-a-workflow-in-a-test)
    - [测试等待并恢复](#testing-waits-and-resumes)

<a name="introduction"></a>
## 简介

有些业务流程需要持续数天。例如，新用户注册后先收到欢迎邮件，三天后如果仍未创建项目，再发送入门提示。如果只用[队列任务](queues.md)实现，就得串联延迟任务、用数据库状态列记录进度，还要定期查找卡在中途的用户并处理。

工作流程允许您将整个流程编写为一个 Go 方法。 Laravel 运行每个步骤一次，保存它返回的内容，并在睡眠、Webhooks、部署和工作重启之间进行运行：

```go
// workflows/onboard_user.go
package workflows

import (
	"context"
	"time"

	"go.laravel.com/workflow"
)

type OnboardUser struct {
	UserID int64 `json:"user_id"`
}

func (o OnboardUser) Handle(run *workflow.Run) error {
	if err := run.Do("send welcome email", o.sendWelcomeEmail); err != nil {
		return err
	}
	if err := run.Sleep(3 * 24 * time.Hour); err != nil {
		return err
	}
	projects, err := run.Step("count projects", o.countProjects)
	if err != nil || projects > 0 {
		return err
	}

	return run.Do("send tips", o.sendTips)
}

func (o OnboardUser) sendWelcomeEmail(ctx context.Context) error {
	// Send the welcome email...
	return nil
}

func (o OnboardUser) countProjects(ctx context.Context) (int, error) {
	// Count the user's projects...
	return 0, nil
}

func (o OnboardUser) sendTips(ctx context.Context) error {
	// Send the tips...
	return nil
}
```

<a name="how-a-run-advances"></a>
### 工作流实例如何推进

工作流在现有队列工作人员和连接上运行，因此无需部署任何新内容。运行的每次进展都是一个队列任务。 Worker从顶部调用`Handle`，返回已运行的每个步骤的记录结果，并运行第一个尚未运行的步骤。

当运行达到睡眠、等待或步骤的重试退避时，它会挂起。该操作永远不会返回，worker 完成任务，Laravel 将下一个进度排队等待运行有事情要做。当工作流程休眠时，没有工作人员闲置，因此等待两周的运行在此期间什么也没有使用。

<a name="setup"></a>
## 设置

工作流程需要连接上的[队列工作进程](queues.md#running-the-worker)，这可能会延迟任务，例如`database`、`redis`或`sqs`。

当工作人员前进时，Laravel 通过名称找到运行的工作流程，因此请在您的应用程序中注册每个工作流程类型的值。使用您的工作流程列表创建`workflows/workflows.go`：

```go
// workflows/workflows.go
package workflows

var All = []any{
	OnboardUser{},
	ApproveExpense{},
}
```

然后将列表传递给`bootstrap/app.go`中的应用程序：

```go
return laravel.Options{
	// ...
	Jobs:      jobs.All,
	Workflows: workflows.All,
}
```

<a name="the-workflow-tables"></a>
### 工作流程表

`database`工作流程存储在默认数据库连接上的五个表中保存运行。新应用程序没有这些表，因此在开始工作流程之前，请在[迁移](migrations.md)中使用`workflow.CreateTables`创建它们：

```go
// database/migrations/2026_01_01_000000_create_workflow_tables.go
package migrations

import (
	"context"

	"go.laravel.com/workflow"
)

func createWorkflowTables(ctx context.Context) error {
	return workflow.CreateTables(ctx)
}
```

`workflow.CreateTables`创建`workflow_runs`、`workflow_steps`、`workflow_waits`、`workflow_resumes`、`workflow_attributes`及其索引。将迁移添加到`migrations.All`，然后运行`laravel migrate`。要将这些表保留在另一个数据库连接上，请将`DB_WORKFLOW_CONNECTION`设置为该连接的名称。

<a name="choosing-a-store"></a>
### 选择存储后端

默认情况下，Laravel 将工作流运行在`database`存储中，并在测试时切换到`memory`存储，因此您的工作流测试不需要表。设置`WORKFLOW_STORE`选择其他店铺。当进程退出时，`memory`存储会丢失每次运行，因此切勿在生产中使用它。

在`bootstrap/app.go`的`Register`选项中以名称注册一个[存储你写的](#writing-a-store)，然后用`WORKFLOW_STORE=dynamodb`选择它：

```go
return laravel.Options{
	// ...
	Workflows: workflows.All,
	Register: func(app *laravel.Registrar) error {
		app.WorkflowStore("dynamodb", dynamo.NewStore(
			app.Env().String("DYNAMO_WORKFLOWS_TABLE", "workflows"),
		))

		return nil
	},
}
```

因为`WORKFLOW_STORE`选择了存储后端，所以您的测试将保留在他们为您选择的`memory`存储后端中。 [包](packages.md)在其`Register`方法中以与`app.WorkflowStore`相同的方式注册存储。

<a name="defining-workflows"></a>
## 定义工作流程

与[任务](queues.md#creating-jobs)一样，工作流程是一个结构体，其字段是其输入。它的`Handle`方法可以发挥作用。将每个工作流程放在`workflows`目录下各自的文件中，并在`workflows.All`中注册它的值。

`Handle`接收`*workflow.Run`，其方法是工作流的持久操作：步骤、睡眠和等待。它返回一个错误，或者一个值和一个错误。返回值是运行的输出，如[`workflow.Find`](#inspecting-and-cancelling-runs)和`workflow:show`所示。返回的错误使运行失败。

Laravel 在运行开始时将工作流程的字段编码为 JSON，并在每次前进时对它们进行解码，因此给字段`json`标签并将它们保留为纯数据，例如 ID。在步骤内，通过步骤的`ctx`读取您的服务和数据库，如`services.From(ctx)`。例如，以下是一个完整的工作流程文件，它对订单收费、通过电子邮件发送收据并将收据作为运行的输出返回：

```go
// workflows/checkout.go
package workflows

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/mails"
	"app/models"
	"app/services"
)

type Receipt struct {
	ChargeID string `json:"charge_id"`
}

type Checkout struct {
	OrderID int64 `json:"order_id"`
}

func (c Checkout) Handle(run *workflow.Run) (Receipt, error) {
	receipt, err := run.Step("charge card", c.chargeCard)
	if err != nil {
		return Receipt{}, err
	}

	if err := run.Do("send receipt", c.sendReceipt(receipt)); err != nil {
		return Receipt{}, err
	}

	return receipt, nil
}

func (c Checkout) chargeCard(ctx context.Context) (Receipt, error) {
	order, err := model.Find[models.Order](ctx, c.OrderID)
	if err != nil {
		return Receipt{}, err
	}

	chargeID, err := services.From(ctx).Billing.Charge(ctx, order)
	if err != nil {
		return Receipt{}, err
	}

	return Receipt{ChargeID: chargeID}, nil
}

func (c Checkout) sendReceipt(receipt Receipt) func(context.Context) error {
	return func(ctx context.Context) error {
		order, err := model.Find[models.Order](ctx, c.OrderID)
		if err != nil {
			return err
		}

		return mail.To(mail.Addr(order.Email)).Send(ctx, mails.OrderReceipt{
			Order:    order,
			ChargeID: receipt.ChargeID,
		})
	}
}
```

Laravel 根据包路径和类型来命名工作流，例如`app/workflows.Checkout`，并在每次运行时存储该名称。重命名或移动类型会使其运行留下一个没有任何响应的名称，因此给一个工作流程，您可能会移动`WorkflowName`方法。要将工作流的任务发送到自己的队列，还需要添加`WorkflowOptions`方法：

```go
func (Checkout) WorkflowName() string {
	return "orders.checkout"
}

func (Checkout) WorkflowOptions() workflow.Options {
	return workflow.Options{Queue: "workflows"}
}
```

工作流程还可能有一个`Failed`方法，Laravel 在运行永久失败后调用一次，例如将订单标记为失败，以便您的支持团队看到它：

```go
func (c Checkout) Failed(ctx context.Context, err error) error {
	_, updateErr := db.Table("orders").
		WhereEq("id", c.OrderID).
		Update(ctx, db.Values{"status": "failed"})

	return updateErr
}
```

Laravel 报错，`Failed`返回到你的[错误报告](errors.md)。要对每一次失败的运行（而不是一个工作流程）采取行动，请监听[`workflow.RunFailed`](#events)。

<a name="starting-runs"></a>
## 开始运行

要开始运行，请将工作流程传递到`workflow.Start`，就像您调度任务一样。 `Start`保存运行，将其第一次提前排队，并返回运行的 ID：

```go
package registration

import (
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/models"
	"app/workflows"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := workflow.Start(r, workflows.OnboardUser{UserID: user.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/dashboard")
}
```

您可以将运行的任务发送到特定的队列连接或队列，或者延迟运行开始。您在开始时选择的连接和队列适用于运行的整个生命周期：

```go
id, err := workflow.OnConnection("redis").
	OnQueue("workflows").
	Delay(time.Hour).
	Start(r, workflows.OnboardUser{UserID: user.ID})
```

要在设定的时间开始运行，例如团队试验结束时，请使用`DelayUntil`：

```go
id, err := workflow.DelayUntil(team.TrialEndsAt).
	Start(r, workflows.ConvertTrial{TeamID: team.ID})
```

在`db.Transaction`内启动的运行会等待事务提交，如果回滚则根本不会启动，就像[派发任务](queues.md#jobs-and-database-transactions)一样。 Laravel 还保留请求的[上下文值](context.md#adding-to-the-context)，例如活动租户，并在每次运行时恢复它们。

<a name="starting-a-run-once"></a>
### 确保工作流只启动一次

提交两次的表单或传递两次的 Webhook 可以启动相同的工作流程两次。为了防止第二次运行，请用`workflow.StartOnce`和一个键启动。如果未完成的运行已持有密钥，则`StartOnce`不保存任何内容并返回该运行：

```go
func Submit(r *web.Request) *web.Response {
	expenseID, err := r.PathInt("expense")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	key := fmt.Sprintf("expenses.%d", expenseID)

	started, err := workflow.StartOnce(r, key, workflows.ApproveExpense{ExpenseID: expenseID})
	if err != nil {
		return web.Fail(err)
	}
	if started.Outcome == workflow.StartedExisting {
		slog.InfoContext(r, "The expense is already waiting for approval.", "run", started.ID)
	}

	return web.Redirect("/expenses")
}
```

`started.Outcome`为`workflow.StartedNew`或`workflow.StartedExisting`，`started.ID`为新运行的ID或持有密钥的运行的ID。运行一旦完成、失败或取消，就会放弃其密钥，因此在被拒绝后再次提交费用会开始新的运行。在`db.Transaction`里面，`StartOnce`返回`workflow.StartedOnCommit`，并在事务提交时检查key。

<a name="attributes"></a>
### 属性

属性是运行中的简短标签，例如其租户或所在阶段。您可以通过`workflow:list --attribute`按属性选择运行，并在`workflow:show`和`RunInfo.Attributes`中读取它们。要在启动时赋予运行属性，请使用`workflow.Attribute`：

```go
id, err := workflow.Attribute("tenant", "acme").
	Attribute("plan", "pro").
	Start(r, workflows.OnboardUser{UserID: user.ID})
```

您还可以在运行过程中更改运行的属性，以便运行应用程序的人员可以了解运行处于哪个阶段，而无需阅读其步骤。再次设置属性会替换其值：

```go
if _, err := run.Step("charge card", c.chargeCard); err != nil {
	return err
}
run.SetAttribute("phase", "shipping")
```

每当进度结束时，Laravel 都会通过睡眠、等待、完成或失败来保存属性。保持属性值简短且不含敏感数据，因为只要您保留它，它们就会一直保留在运行中。

<a name="deleting-a-runs-data"></a>
### 删除运行数据

运行会保留其输入、步骤的输出及其自身的输出，直到`workflow:prune`将其删除。对于处理敏感数据（例如银行详细信息）的工作流程，请使用`PurgeWhenFinished`开始运行，这会在运行完成、失败或取消后立即删除该数据：

```go
id, err := workflow.PurgeWhenFinished().
	Start(r, workflows.VerifyBankAccount{AccountID: account.ID})
```

运行保留其 ID、状态、属性以及其步骤的名称和时间，因此`workflow:list`和`workflow:show`仍然显示它，用`<data deleted>`代替其输入。它的`RunInfo.Purged`是`true`，它的`Output`是空的，因此请保存步骤内所需的任何输出。失败的清除运行无法重试。

<a name="steps"></a>
## 步骤

`run.Step`运行一个函数一次，并将其返回的结果保存在步骤名称下。在以后的进展中，`Step`返回保存的值，而无需再次调用该函数。该函数接收自己的`ctx`并返回一个值和一个错误，因此它可能是工作流的方法或内联函数：

```go
receipt, err := run.Step("charge card", c.chargeCard)
if err != nil {
	return err
}

total, err := run.Step("total the order", func(ctx context.Context) (int64, error) {
	order, err := model.Find[models.Order](ctx, c.OrderID)
	if err != nil {
		return 0, err
	}

	return order.Total, nil
})
```

该值每次都会经过 JSON，包括第一个，因此返回一个在编码到 JSON 并返回后仍然存在的类型，例如带有`json`标签的结构。对于仅返回错误的步骤，请使用`run.Do`：

```go
if err := run.Do("send receipt", c.sendReceipt(receipt)); err != nil {
	return err
}
```

步骤名称标识跨进度保存的结果，显示在`workflow:show`中，并让测试替换步骤的输出。每个名称在一次运行中必须是唯一的，因此在循环中调用步骤时请包含索引或键：

```go
for _, day := range []int{1, 3, 7} {
	if err := run.Sleep(time.Duration(day) * 24 * time.Hour); err != nil {
		return err
	}
	if err := run.Do(fmt.Sprintf("send reminder %d", day), o.sendReminder(day)); err != nil {
		return err
	}
}
```

<a name="retries-and-timeouts"></a>
### 重试和超时

默认情况下，Laravel 会尝试失败的步骤最多 3 次。它在第二次尝试之前等待 10 秒，在第三次尝试之前等待一分钟，并且panic会被视为失败的尝试。您可以更改步骤的尝试、其退避以及一次尝试可以运行的时间：

```go
receipt, err := run.Step("charge card", c.chargeCard,
	workflow.Tries(5),
	workflow.Backoff(10*time.Second, time.Minute, 10*time.Minute),
	workflow.Timeout(30*time.Second),
)
```

运行在每次退避期间暂停，因此在等待时不会保留任何工作线程。当退避等待时间耗尽时，最后一个会重复。超过超时时间的尝试失败，其`ctx`结束。

有些服务会告诉您何时重试，例如 API 的`429`响应具有`Retry-After`标头。要等待那么长时间来代替步骤的退避，请通过`workflow.RetryAfter`或`workflow.RetryAt`返回错误并指定时间。该尝试仍然计入该步骤的尝试：

```go
func (s SyncContacts) syncContacts(ctx context.Context) error {
	res, err := httpclient.Post(ctx, "https://crm.example.com/contacts/sync")
	if err != nil {
		return err
	}
	if wait, ok := res.RetryAfter(ctx); ok {
		return workflow.RetryAfter(wait, errors.New("the CRM is busy"))
	}

	return res.EnsureSuccessful()
}
```

`res.RetryAfter`报告仅等待带有`Retry-After`标头的`429`或`503`响应。任何其他失败的响应都将通过`EnsureSuccessful`失败，并且该步骤在其退避后再次尝试。

如果某个工作线程在某个步骤的工作完成后但在 Laravel 保存其结果之前崩溃，则该步骤会再次运行，因此请确保您的步骤可以安全地重复。在步骤内，`workflow.CurrentStep(ctx)`返回正在进行的尝试。它的`Key`结合了运行的 ID 和步骤的名称，并且在多次尝试中保持不变，因此您可以将其作为幂等密钥传递给支付提供商，以防止重试两次收费：

```go
func (c Checkout) chargeCard(ctx context.Context) (Receipt, error) {
	res, err := httpclient.Header("Idempotency-Key", workflow.CurrentStep(ctx).Key).
		JSON(map[string]int64{"order_id": c.OrderID}).
		EnsureSuccessful().
		Post(ctx, "https://payments.example.com/charges")
	if err != nil {
		return Receipt{}, err
	}

	return res.JSON[Receipt]()
}
```

`CurrentStep(ctx).Number`是尝试的编号，从1开始，例如更改该步骤在最后一次尝试时执行的操作。

<a name="permanent-step-failures"></a>
### 永久步骤失败

有些错误不会因再次尝试而消失，例如银行拒绝的卡。要立即失败该步骤，请通过`workflow.Fatal`返回错误：

```go
receipt, err := gateway.Charge(ctx, c.OrderID)
if errors.Is(err, gateway.ErrDeclined) {
	return Receipt{}, workflow.Fatal(err)
}
```

当步骤用完尝试次数或返回`Fatal`错误时，`Step`返回`*workflow.StepFailedError`，其中保存步骤的名称及其最后一个错误。从`Handle`返回它会导致运行失败。在以后的每次前进中，该步骤都会返回相同的错误，因此检查它的代码每次都会采用相同的分支。

这让你可以用普通的 Go 编写补偿步骤。例如，旅行预订工作流程可能会在预订酒店失败时取消航班：

```go
flight, err := run.Step("book flight", t.bookFlight)
if err != nil {
	return err
}
if _, err := run.Step("book hotel", t.bookHotel); err != nil {
	if cancelErr := run.Do("cancel flight", t.cancelFlight(flight)); cancelErr != nil {
		return cancelErr
	}

	return err
}
```

`"cancel flight"`是一个普通步骤，因此 Laravel 会重试并保存其结果，就像对`"book flight"`和`"book hotel"`所做的那样。

<a name="parallel-steps"></a>
### 并行步骤

`run.Go`在自己的 Goroutine 中运行一个步骤，因此多个步骤在当前的 Worker 上同时运行。它返回一个任务，任务的`Wait`返回步骤返回的内容：

```go
projects := run.Go("count projects", o.countProjects)
teammates := run.Go("count teammates", o.countTeammates)

p, err := projects.Wait()
if err != nil {
	return err
}
t, err := teammates.Wait()
if err != nil {
	return err
}
```

等待每一个任务之后再进行下一个操作。当一个任务的步骤必须等待再次尝试时，一旦其他任务完成，运行就会暂停，并且它们的结果将保留以供下一次前进。

要将工作分散到许多队列工作人员并等待所有工作，请在步骤内分派[任务批次](queues.md#job-batches)，并等待批次的`Then`回调[简历](#waiting-and-resuming)的标记。 Laravel 将回调作为队列任务运行，因此在`jobs.All`中列出其类型：

```go
// jobs/import_finished.go
type ImportFinished struct {
	Token workflow.Token[bool] `json:"token"`
}

func (c ImportFinished) Then(ctx context.Context, batch *queue.Batch) error {
	_, err := workflow.Resume(ctx, c.Token, true)

	return err
}
```

```go
func (i ImportContacts) Handle(run *workflow.Run) error {
	token := workflow.Token[bool](fmt.Sprintf("imports.%d.done", i.ImportID))

	if err := run.Do("dispatch batch", func(ctx context.Context) error {
		chunks := make([]jobs.ImportCSV, len(i.Chunks))
		for n, rows := range i.Chunks {
			chunks[n] = jobs.ImportCSV{Rows: rows}
		}
		_, err := queue.NewBatch(chunks).
			Then(jobs.ImportFinished{Token: token}).
			Dispatch(ctx)

		return err
	}); err != nil {
		return err
	}
	if _, err := run.WaitFor(token); err != nil {
		return err
	}

	return run.Do("mark import complete", i.markComplete)
}
```

<a name="rules-for-handle"></a>
## `Handle`的规则

`Handle`每次前进都从顶部运行，因此每次到达同一点时都必须走相同的路径。 Laravel 检查它能做什么，然后运行失败，并出现命名规则的错误：

- **在步骤内执行所有 I/O。**  步骤外的查询或 HTTP 调用可能会在下一次前进时返回不同的内容。
- **仅在工作流的字段以及返回的步骤、睡眠和等待上进行分支。**  读取步骤内的时间和随机值。 `run.ID()`和`run.StartedAt()`每次前进都会返回相同的值，因此您可以在任何地方使用它们。
- **为每个步骤和睡眠指定其自己的名称，并等待每个令牌一次。**  重复使用步骤的名称或等待令牌会使运行失败，就像通过两个收件箱读取一个令牌的收件箱一样。
- **仅通过`run.Go`运行goroutine中的步骤，并在睡眠或生成令牌之前等待每个任务。** 任务未完成时的未命名睡眠或`run.NewToken`调用将导致运行失败，因为其编号可能会在下一次前进时发生变化。

当一个操作暂停运行时，它不会返回，并且它后面的代码也不会提前运行。 `Handle`中的延迟功能仍然运行，因此不要延迟应该发生一次的工作，例如发送电子邮件。

<a name="changing-a-workflow-with-runs-in-flight"></a>
### 工作流仍在运行时修改其定义

工作流会休眠并等待数天，因此您通常会在工作流的某些运行正在进行时部署对工作流的更改。当睡眠运行唤醒时，工作人员运行新的`Handle`，并将每个步骤与运行保存的步骤按名称进行匹配。添加和删除步骤是安全的，但重命名步骤或更改其返回的内容需要小心：

| 改变 | 对尚未结束的工作流实例的影响 |
| --- | --- |
| 添加一个步骤 | 一旦到达步骤，运行就会运行新步骤。 |
| 删除一个步骤 | 运行会忽略该步骤保存的结果。 |
| 重命名步骤 | 运行会以其新名称再次运行该步骤，因此不要重命名具有副作用的步骤。 |
| 更改步骤的类型 | 运行失败，命名该步骤，除非保存的 JSON 仍解码为新类型。 |
| 重写流程 | 编写一种新的工作流程类型，并保留旧的工作流程类型直至其运行完成。 |

<a name="sleeping"></a>
## 睡觉

调用`run.Sleep`暂停运行一段时间，或调用`run.SleepUntil`暂停运行一段时间。 Laravel 按照运行到达的顺序对运行的睡眠进行编号，因此`workflow:show`将它们列为`sleep 1`、`sleep 2`，依此类推。您可以用`workflow.Named`来命名睡眠：

```go
if err := run.Sleep(3 * 24 * time.Hour); err != nil {
	return err
}
if err := run.Sleep(time.Hour, workflow.Named("trial grace period")); err != nil {
	return err
}
if err := run.SleepUntil(t.TrialEndsAt); err != nil {
	return err
}
```

睡眠是延迟的队列任务，因此它们需要一个可以延迟任务的队列连接。 SQS FIFO 队列不能，并且`sync`连接在分派时运行每个任务，因此它的运行会在第一次睡眠时停止，直到测试或`workflow:recover`将其推进。

<a name="waiting-and-resuming"></a>
## 等待并恢复

某些工作流程等待人员或其他服务，例如批准费用的经理。 `run.WaitFor`暂停运行，直到应用程序的另一部分为运行的令牌赋予`workflow.Resume`值。例如，此工作流程等待经理的决定：

```go
// workflows/approve_expense.go
package workflows

import (
	"fmt"

	"go.laravel.com/workflow"
)

type Decision string

const (
	Approved Decision = "approved"
	Rejected Decision = "rejected"
)

type ApproveExpense struct {
	ExpenseID int64 `json:"expense_id"`
}

func (a ApproveExpense) Handle(run *workflow.Run) error {
	if err := run.Do("ask the manager", a.askManager); err != nil {
		return err
	}
	token := workflow.Token[Decision](fmt.Sprintf("expenses.%d.decision", a.ExpenseID))
	decision, err := run.WaitFor(token)
	if err != nil {
		return err
	}
	if decision == Approved {
		return run.Do("pay out", a.payOut)
	}

	return run.Do("notify the employee", a.notifyRejected)
}
```

当运行达到`WaitFor`时，它会声明`expenses.42.decision`并拥有令牌，直到运行完成、失败或取消。在此示例中，发送给经理的电子邮件链接到其处理函数恢复运行的路由：

```go
func Approve(r *web.Request) *web.Response {
	token := workflow.Token[workflows.Decision](
		"expenses." + r.PathValue("expense") + ".decision",
	)
	resumed, err := workflow.Resume(r, token, workflows.Approved)
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		return web.Redirect("/expenses").With(
			"status",
			"This expense was already decided.",
		)
	}

	return web.Redirect("/expenses")
}
```

当未完成的运行拥有令牌并接收值时，`workflow.Resume`返回`workflow.ResumeDelivered`。当没有未完成的运行拥有该令牌时，Laravel 不存储任何内容并返回`workflow.ResumeNotFound`，因此第二次点击已经决定的费用不会影响以后的运行。在`db.Transaction`内，`Resume`等待事务提交并返回`workflow.ResumeOnCommit`。

令牌是一个标识符，而不是秘密。任何能够到达该路由的人都可以恢复跑步，因此请使用[策略](authorization.md)（例如检查登录用户管理费用）或[签名网址](urls.md#signed-urls)来保护该路由。

诸如`expenses.42.decision`之类的令牌针对当前拥有它的任何未完成的运行，因此在旧选项卡中保持打开状态的批准页面仍然可以决定更新的运行。如果页面只应恢复呈现它的运行，请在令牌中包含运行的 ID，并在页面的表单或链接中传递该令牌（[恢复 URL](#resume-urls) 自动携带其令牌）：

```go
token := workflow.Token[Decision](
	fmt.Sprintf("expenses.%d.decision.%s", a.ExpenseID, run.ID()),
)
decision, err := run.WaitFor(token)
```

一次只有一个未完成的运行可以拥有一个代币。如果第二次运行等待另一个未完成的运行已拥有的令牌，则第二次运行将失败并出现命名所有者错误。将记录的 ID 包含在您的标记中，并在记录一次最多有一次未完成的运行时使用[`StartOnce`](#starting-a-run-once)。

要在一段时间后停止等待，请使用带有超时的`run.WaitWithin`。当简历到达之前经过一段时间后，它会报告`false`：

```go
decision, decided, err := run.WaitWithin(token, 3*24*time.Hour)
if err != nil {
	return err
}
if !decided {
	return run.Do("escalate", a.escalate)
}
```

要在恢复之前检查等待令牌的运行，例如读取其属性，请调用`workflow.WaitingFor`。当当前没有运行等待令牌时，它会报告`false`，包括具有[声称](#early-resumes)令牌但尚未达到其等待时间的运行：

```go
run, found, err := workflow.WaitingFor(r, token)
if err != nil {
	return web.Fail(err)
}
if !found {
	return web.Abort(http.StatusNotFound)
}
// Check run.Attributes before resuming...
```

<a name="early-resumes"></a>
### 提前恢复工作流

有时，在运行达到等待时间之前，简历就会到达。例如，某个步骤可能会要求支付提供商向卡收费，并且提供商的 Webhook 可能会在该步骤完成且运行到达`WaitFor`之前到达您的应用程序。因为还没有运行拥有该令牌，所以`workflow.Resume`返回`workflow.ResumeNotFound`。

要捕获提前恢复，请在使用`workflow.ClaimToken`开始运行时领取令牌。该运行立即拥有令牌，并且在到达`WaitFor`之前发送的任何值都按到达顺序排队：

```go
id, err := workflow.ClaimToken(workflows.ChargedFor(order.ID)).
	Start(r, workflows.ChargeOrder{OrderID: order.ID})
```

如果另一个未完成的运行已经拥有该令牌，则启动运行会失败并显示`*workflow.TokenOwnedError`。您可以为运行将等待的每个令牌链接`ClaimToken`。

如果您在运行开始时不知道令牌，请在`workflow.Resume`返回`workflow.ResumeNotFound`时以非`2xx`状态响应 Webhook，以便提供程序在运行等待时重试。 [Webhook URL](#webhook-urls)自动返回`404 Not Found`；在你自己的路由中，检查结果：

```go
func Charged(r *web.Request) *web.Response {
	charge, err := r.JSON[workflows.Charge]()
	if err != nil {
		return web.Fail(err)
	}
	orderID, err := r.PathInt("order")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	resumed, err := workflow.Resume(r, workflows.ChargedFor(orderID), charge)
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		return web.Abort(http.StatusNotFound)
	}

	return web.NoContent().WithStatus(http.StatusAccepted)
}
```

<a name="typed-tokens"></a>
### 带类型的令牌

`workflow.Token[T]`是一个字符串，也命名了其值的类型。工作流和恢复它的处理函数共享一个令牌，因此编译器检查处理函数是否发送了`Decision`，并且当运行解码该值时没有任何失败。定义一个返回令牌的函数，并从两侧调用它：

```go
func DecisionFor(expenseID int64) workflow.Token[Decision] {
	return workflow.Token[Decision](fmt.Sprintf("expenses.%d.decision", expenseID))
}
```

```go
// In the workflow...
decision, err := run.WaitFor(DecisionFor(a.ExpenseID))

// In the route's handler...
_, err := workflow.Resume(r, workflows.DecisionFor(expenseID), workflows.Approved)
```

令牌是一个字符串，因此模型或工作流结构可以保留一个。

如果应用代码无须知道令牌，例如只有[恢复 URL](#resume-urls)会到达这个等待点，`run.NewToken`会根据本次运行的 ID 生成令牌：

```go
decision := run.NewToken[Decision]()
```

<a name="resume-urls"></a>
### 恢复 URL

当路由的存在只是为了恢复工作流程时，就像上面的`Approve`处理函数一样，Laravel 可以制作签名 URL 来为您恢复运行。

`workflow.ResumeURL`返回一个签名链接，该链接以固定值恢复运行，例如电子邮件中的“批准”按钮。在发送电子邮件的步骤中构建 URL：

```go
token := DecisionFor(a.ExpenseID)

if err := run.Do("email the manager", func(ctx context.Context) error {
	approve, err := workflow.ResumeURL(
		ctx,
		token,
		Approved,
		workflow.Expires(3*24*time.Hour),
	)
	if err != nil {
		return err
	}

	return mail.To(mail.Addr(a.ManagerEmail)).Send(ctx, mails.ApproveExpense{ApproveURL: approve})
}); err != nil {
	return err
}
decision, err := run.WaitFor(token)
```

当没有未完成的运行拥有令牌时，URL 用`202 Accepted`或`404 Not Found`响应`GET`和`POST`请求。 `HEAD`请求不恢复任何内容，因此链接检查器无法批准费用，并且签名无效或过期的请求会收到`403`。

<a name="webhook-urls"></a>
#### Webhook URL

`workflow.WebhookURL`返回一个签名的 URL，另一个服务可以将 JSON 发送到该 URL，并且运行将请求的正文作为其值。例如，此步骤使用回调 URL 将收据发送到扫描服务，并且工作流等待扫描仪 POST 回收据的总计：

```go
type Scan struct {
	TotalCents int64 `json:"total_cents"`
}
```

```go
token := workflow.Token[Scan](fmt.Sprintf("expenses.%d.scan", a.ExpenseID))

if err := run.Do("request receipt scan", func(ctx context.Context) error {
	callback, err := workflow.WebhookURL(ctx, token)
	if err != nil {
		return err
	}
	_, err = httpclient.JSON(map[string]string{
		"receipt_url":  a.ReceiptURL,
		"callback_url": callback,
	}).
		EnsureSuccessful().
		Post(ctx, "https://scanner.example.com/scans")

	return err
}); err != nil {
	return err
}
scan, err := run.WaitFor(token)
```

正文不是 JSON 的请求会得到`400`，并且运行会继续等待。该运行在下一次前进时将主体解码为令牌的类型，如果主体未解码，则运行失败。

<a name="customizing-the-resume-response"></a>
#### 自定义响应

要使用您自己的页面代替`202 Accepted`进行回答，例如“谢谢，费用已批准”视图，请使用`workflow.Through`将 URL 指向您的其中一条路由，并以名称和值的形式给出路由的参数。路由的处理函数使用`workflow.Accept`恢复运行，检查签名并返回值：

```go
approve, err := workflow.ResumeURL(ctx, token, Approved,
	workflow.Expires(3*24*time.Hour),
	workflow.Through("expenses.decided", "expense", a.ExpenseID),
)
```

```go
// routes/web.go
route.Get("/expenses/{expense}/decided", expenses.Decided).Name("expenses.decided")
```

```go
func Decided(r *web.Request) *web.Response {
	resume, err := workflow.Accept[workflows.Decision](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("expenses.decided", map[string]any{
		"expense":        r.PathValue("expense"),
		"approved":       resume.Value == workflows.Approved,
		"alreadyDecided": resume.Outcome == workflow.ResumeNotFound,
	})
}
```

当签名无效或过期时，`Accept`返回错误，并以`403`响应，因此`web.Fail`发送正确的响应。当没有未完成的运行拥有令牌时，例如当经理在运行完成后再次单击链接时，`resume.Outcome`是`workflow.ResumeNotFound`。路由中间件在处理函数之前运行，因此将`Authenticate`放在路由上可确保只有登录用户才能恢复运行。

签名仅证明您的应用程序创建了该 URL，而不证明是谁打开了该 URL，因此知道该链接的任何人都可以恢复运行，包括电子邮件提供商的链接扫描程序。对于敏感审批，请将路由放在`Authenticate`后面，或链接到表单调用`workflow.Resume`的页面。

<a name="inboxes"></a>
### 收件箱

`run.WaitFor`等待一个值。要随着时间的推移接收许多值，例如投票或回复，请使用`run.Inbox`打开令牌的收件箱。每次调用收件箱的`Next`都会暂停运行，直到下一个值到达，并按值到达的顺序返回这些值。

例如，一项大额支出可能需要两名经理批准。此工作流程询问批准者，然后读取他们的投票。一旦有人投反对票，它就会拒绝该费用，一旦两个不同的经理投赞成票，它就会批准该费用，并在五天没有投票的情况下过期：

```go
type Vote struct {
	ApproverID int64 `json:"approver_id"`
	Approve    bool  `json:"approve"`
}

type Outcome string

type ApproveLargeExpense struct {
	ExpenseID int64 `json:"expense_id"`
}

func VotesFor(expenseID int64) workflow.Token[Vote] {
	return workflow.Token[Vote](fmt.Sprintf("expenses.%d.votes", expenseID))
}

func (a ApproveLargeExpense) Handle(run *workflow.Run) (Outcome, error) {
	if err := run.Do("ask the approvers", a.askApprovers); err != nil {
		return "", err
	}

	votes := run.Inbox(VotesFor(a.ExpenseID))
	approvers := map[int64]bool{}
	for len(approvers) < 2 {
		vote, ok, err := votes.NextWithin(5 * 24 * time.Hour)
		switch {
		case err != nil:
			return "", err
		case !ok:
			return "expired", nil
		case !vote.Approve:
			return "rejected", nil
		}
		approvers[vote.ApproverID] = true
	}

	return "approved", nil
}
```

每张选票都通过`workflow.Resume`带着收件箱的令牌到达收件箱，就像单个等待值一样。当您的代码返回时，或者当五天过去且`NextWithin`报告`false`时，循环结束。

Laravel 记录了一次超时的读取，因此每次后续的进展都会在同一次读取时离开循环，即使之后有投票到达。迟到的投票不会丢失。超时仅适用于该阅读，因此同一收件箱上稍后的`NextWithin`会立即返回投票。

您还可以为收件箱的令牌构建[简历和 webhook URL](#resume-urls)，例如每个批准者电子邮件中的“批准”和“拒绝”链接：

```go
approve, err := workflow.ResumeURL(
	ctx,
	VotesFor(a.ExpenseID),
	Vote{ApproverID: approver.ID, Approve: true},
)
```

对 URL 的每个请求都会向收件箱添加另一个值，因此单击链接两次的审批者会投票两次。计算不同的批准者而不是值，如上面的`approvers`映射所做的那样。

第一个`Next`或`NextWithin`声明运行的令牌，如`WaitFor`，然后收件箱接收发送到令牌的每个值，包括运行执行步骤时到达的值。要捕获第一次读取之前发送的值，[开始运行时领取令牌](#early-resumes)。一次运行最多可以读取收件箱 1,000 次，因此请将较长的对话交给新的运行。

<a name="inspecting-and-cancelling-runs"></a>
## 检查和取消运行

`workflow.Find`返回运行的状态、步骤及其输出或错误。 `workflow.RunInfo`编码为 JSON，因此处理函数可以将其返回给进度页面：

```go
func Show(r *web.Request) *web.Response {
	run, found, err := workflow.Find(r, workflow.RunID(r.PathValue("run")))
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(run)
}
```

`RunInfo`具有运行的`Status`、其`Steps`及其尝试和时间、其`Output`（JSON）、其`Error`和其`Attributes`。它的`WaitingFor`方法返回运行等待的标记，而等待的`StepInfo.TimedOut`则告诉等待从恢复应答的等待中超时。

使用 `workflow.Runs` 可以按时间从新到旧查看最近的运行记录。Laravel 默认最多返回 50 条匹配记录，可用 `Limit` 调整数量。例如，以下处理函数返回指定租户最近十次失败的结账流程。

```go
func FailedCheckouts(r *web.Request) *web.Response {
	runs, err := workflow.Runs(r, workflow.Filter{
		Workflow:   "orders.checkout",
		Status:     workflow.Failed,
		Attributes: map[string]string{"tenant": "acme"},
		Limit:      10,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(runs)
}
```

每条 `workflow.RunSummary` 包含运行 ID、工作流名称、状态、属性和时间戳。需要详情时，请将 ID 传给 `workflow.Find`。

要停止运行，请调用`workflow.Cancel`，`workflow:cancel`也会调用。正在运行的步骤结束，之后没有任何步骤开始。 Laravel 会根据你给出的原因调度`workflow.RunCancelled`，这也显示在`workflow:show`和`RunInfo.Error`中：

```go
cancelled, err := workflow.Cancel(ctx, id, "the customer closed their account")
```

当运行不存在或已结束时，`Cancel`报告`false`。

工作流运行期间如果因服务中断而失败，可以在服务恢复后重试。`workflow.Retry` 会将工作流重新入队，复用已完成步骤的结果，并重置失败步骤的尝试次数。

```go
func Retry(r *web.Request) *web.Response {
	retried, err := workflow.Retry(r, workflow.RunID(r.PathValue("run")))
	if err != nil {
		return web.Fail(err)
	}
	if !retried {
		return web.Abort(http.StatusConflict)
	}

	return web.NoContent()
}
```

如果工作流运行记录不存在、未失败或已被 Laravel 清理，`Retry` 返回 `false`。

您可以在模型上保留运行的 ID，以便稍后查找或取消运行，例如每个用户的入职运行。在迁移中添加可为空的`onboarding_run_id`列，作为`uuid`列或 36 个字符的字符串，然后向模型添加`*workflow.RunID`字段：

```go
type User struct {
	ID              int64           `db:"id"`
	OnboardingRunID *workflow.RunID `db:"onboarding_run_id"`
}
```

开始运行时保存 ID，并在需要运行时读回它：

```go
// When starting the workflow...
id, err := workflow.Start(r, workflows.OnboardUser{UserID: user.ID})
if err != nil {
	return web.Fail(err)
}
if err := model.Update(r, user, db.Values{"onboarding_run_id": id}); err != nil {
	return web.Fail(err)
}

// Later, when inspecting or cancelling the run...
if user.OnboardingRunID != nil {
	run, found, err := workflow.Find(r, *user.OnboardingRunID)
}
```

<a name="commands"></a>
### 命令

| 命令 | 描述 |
| --- | --- |
| `workflow:list` | 列出运行，最新的在前。用`--status failed`、`--name orders.checkout`、`--attribute tenant=acme`选择它们。 |
| `workflow:show ID` | 显示运行的输入、状态、属性和输出或错误，以及每个步骤的尝试、时间和错误。 |
| `workflow:retry ID` | 从失败的步骤继续失败的运行。之前的步骤会保留其结果，而失败的步骤则会恢复其尝试。 |
| `workflow:cancel ID` | 取消未完成的运行。通过`--reason`说出原因。 |
| `workflow:recover` | 将启动、休眠结束、超时或重试已到期至少 15 分钟的工作流，以及恢复后仍未继续执行的工作流重新入队。 |
| `workflow:prune` | 删除超过 24 小时前完成的运行及其步骤和恢复值。按`--hours 72`更改年龄。 |

将`--json`传递给`workflow:list`或`workflow:show`可打印一行 JSON，适用于脚本和仪表板。

如果没有 ID，`workflow:cancel`会取消`--status`、`--name`、`--attribute`选择的未完成的运行，最多可达`--limit`，默认为 50。它会在取消之前询问，除非您通过`--force`：

```shell
laravel workflow:cancel --attribute tenant=acme --reason "the tenant closed their account"
```

唤醒是延迟的队列任务，因此在保存运行和排队唤醒之间崩溃的工作线程，或者某人清除的队列，可能会使运行陷入困境。 `commands/schedule.go`中的[时间表](scheduling.md)`workflow:recover`和`workflow:prune`恢复搁浅的运行并保持工作流程表较小：

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("workflow:recover").EveryFiveMinutes()
	s.Command("workflow:prune").Daily()
}
```

<a name="events"></a>
## 事件

Laravel 在运行结束时分派[事件](events.md)：当工作流返回时分派`workflow.RunCompleted`，在运行永久失败且其`Failed`方法已运行后分派`workflow.RunFailed`，当运行取消时分派`workflow.RunCancelled`及其`Reason`。 Laravel 还会向您的[错误报告](errors.md)报告运行失败的错误。监听器接收运行开始时的[上下文值](context.md#adding-to-the-context)，例如活动租户，因此他们的日志条目包括它们：

```go
// listeners/log_failed_workflow.go
package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/workflow"
)

func LogFailedWorkflow(ctx context.Context, e workflow.RunFailed) error {
	slog.ErrorContext(ctx, "A workflow run failed.", "run", e.RunID, "error", e.Err)

	return nil
}
```

每次运行都会获得一个以工作流程命名的[链路追踪](tracing.md)跨度，例如`workflow orders.checkout`，并且每次尝试步骤都会获得一个子跨度，例如`step charge card`。跨度记录运行的 ID、步骤的名称和尝试的编号。当跨度的前进或尝试失败时，它被标记为失败。当请求开始或恢复运行时，它排队的提前会继续请求的跟踪，因此请求和它启动的工作会出现在同一跟踪中。

<a name="writing-a-store"></a>
## 写一个存储后端

要将运行存储在另一个后端（例如 DynamoDB）中，请实施`workflow.Store`。 Laravel 会重播运行、重试步骤、对值进行编码并分派任务，因此您的存储仅保留运行并协调四个原子操作：使用新的`workflow.Lease`令牌声明运行的租约，将每个令牌分配给一个未完成的运行，对令牌所有者保留的值进行编号，并将等待与恢复相匹配。提前期间的每次写入（`Record`、`Wait`、`StopWaiting`、`SetAttributes`、`Renew`和`Release`）都会收到`workflow.Lease`，并且如果租约不再有效，则必须返回`workflow.ErrLeaseLost`而不改变状态。当没有未完成的运行拥有令牌时，`Resume`不存储任何内容。 `workflow.Store`文档描述了每种方法的完整契约：

```go
package dynamo

import (
	"context"
	"time"

	"go.laravel.com/workflow"
)

type Store struct {
	table string
	// DynamoDB client...
}

func NewStore(table string) *Store {
	return &Store{table: table}
}

func (s *Store) Create(
	ctx context.Context,
	run workflow.NewRun,
) (workflow.RunID, error) {
	// Save the run and claim its tokens unless unique or taken...
	return "", nil
}

func (s *Store) Claim(
	ctx context.Context,
	id workflow.RunID,
	lease time.Duration,
) (workflow.Claim, error) {
	// Acquire the lease with a fresh workflow.Lease and return the run...
	return workflow.Claim{State: workflow.Ended}, nil
}

func (s *Store) Record(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	entry workflow.Entry,
) error {
	// Save the step, sleep, or wait entry while lease is active...
	return nil
}

func (s *Store) Wait(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	token string,
	number int,
) (string, bool, error) {
	// Claim the token, record the wait, or return a value while lease is active...
	return "", false, nil
}

func (s *Store) StopWaiting(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	token string,
) error {
	// Clear the run's wait for the token after a timeout while lease is active...
	return nil
}

func (s *Store) Resume(
	ctx context.Context,
	token, value string,
) (workflow.RunID, bool, error) {
	// Queue the value for the token's owner, or ignore if unowned...
	return "", false, nil
}

func (s *Store) Waiting(
	ctx context.Context,
	token string,
) (workflow.RunID, bool, error) {
	// Return the run currently waiting for the token...
	return "", false, nil
}

func (s *Store) SetAttributes(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	attributes map[string]string,
) error {
	// Replace the run's attributes while lease is active...
	return nil
}

func (s *Store) Renew(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	duration time.Duration,
) error {
	// Extend the run's lease while lease is active...
	return nil
}

func (s *Store) Release(
	ctx context.Context,
	id workflow.RunID,
	lease workflow.Lease,
	outcome workflow.Outcome,
	now time.Time,
) error {
	// Save the outcome, clear the lease, and free tokens while lease is active...
	return nil
}

func (s *Store) Find(
	ctx context.Context,
	id workflow.RunID,
) (workflow.RunRecord, bool, error) {
	// Load the run by ID...
	return workflow.RunRecord{}, false, nil
}

func (s *Store) Entries(
	ctx context.Context,
	id workflow.RunID,
) ([]workflow.Entry, error) {
	// Load the run's entries in order...
	return nil, nil
}

func (s *Store) List(
	ctx context.Context,
	filter workflow.Filter,
) ([]workflow.RunRecord, error) {
	// Return matching runs, newest first...
	return nil, nil
}

func (s *Store) Cancel(
	ctx context.Context,
	id workflow.RunID,
	reason string,
	now time.Time,
) (bool, error) {
	// Cancel an unfinished run and release its unique key and tokens...
	return false, nil
}

func (s *Store) Retry(
	ctx context.Context,
	id workflow.RunID,
	now time.Time,
) (bool, error) {
	// Mark a failed run pending again without its failed entries...
	return false, nil
}

func (s *Store) Overdue(
	ctx context.Context,
	now time.Time,
) ([]workflow.RunRecord, error) {
	// Return runs with an overdue wake-up, lease, or resume...
	return nil, nil
}

func (s *Store) Prune(
	ctx context.Context,
	before time.Time,
) (int64, error) {
	// Delete runs finished before the cutoff, with entries and values...
	return 0, nil
}
```

`workflowtest.StoreContract`根据该合同检查存储后端。在空存储后端的测试中运行它：

```go
func TestDynamoStore(t *testing.T) {
	workflowtest.StoreContract(t, t.Context(), dynamo.NewStore(testTable(t)))
}
```

然后使用存储后端。在选项的`Register`函数（或包的`Register`方法）中用`app.WorkflowStore`按名称注册它，以便`WORKFLOW_STORE`可以命名它，如[选择存储后端](#choosing-a-store)所示。

<a name="testing"></a>
## 测试

在测试中，Laravel 默认使用`memory`工作流存储和`sync`队列连接，因此您的工作流测试既不需要数据库表，也不需要工作器。

<a name="faking-starts"></a>
### 模拟工作流启动

当您测试一个处理函数并且只需要知道它启动了一个工作流程时，请调用`workflowtest.New`。假的记录了应用程序启动的运行，但不保存或运行它们：

```go
func TestRegisteringStartsOnboarding(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)

	client.Post("/register", url.Values{"email": {"taylor@laravel.com"}}).
		AssertRedirect("/dashboard")

	started.AssertStarted[workflows.OnboardUser]()
	started.AssertStarted(func(w workflows.OnboardUser) bool { return w.UserID == 1 })
}
```

测试替身还有`AssertStartedTimes`、`AssertNotStarted`、`AssertNothingStarted`。要仅模拟某些工作流程并让其他工作流程启动，请传递`workflowtest.Only`或`workflowtest.Except`。

<a name="running-a-workflow-in-a-test"></a>
### 在测试中运行工作流程

`workflowtest.Start`开始运行并推进直至完成或暂停。然后，您可以使用`client.Travel`移动时钟，并调用运行的`Advance`，就像唤醒运行的工作人员一样：

```go
func TestOnboardingSendsTipsWhenTheUserHasNoProjects(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	user := client.Create(factories.User)

	run := workflowtest.Start(client, workflows.OnboardUser{UserID: user.ID})

	sent.AssertSent[mails.Welcome]()
	run.AssertSleeping()

	client.Travel(3 * 24 * time.Hour)
	run.Advance()

	sent.AssertSent[mails.GettingStartedTips]()
	run.AssertCompleted()
}
```

该运行还有`AssertCompletedWith`、`AssertFailed`、`AssertFailedWith`、`AssertCancelled`、`AssertRetrying`、`AssertStepRan`、`AssertStepNotRan`和`AssertStepTries`。每个都返回运行，因此您可以链接它们。

步骤有名称，因此测试可以用`workflowtest.WithStep`替换步骤的输出，而不是伪造步骤调用的服务：

```go
run := workflowtest.Start(client, workflows.Checkout{OrderID: 1},
	workflowtest.WithStep("charge card", workflows.Receipt{ChargeID: "ch_1"}),
)
```

替换的步骤在 0 次尝试后记录为完成，因此`run.AssertStepTries("charge card", 0)`检查是否使用了测试的输出。

<a name="testing-waits-and-resumes"></a>
### 测试等待并恢复

当工作流程等待`WaitFor`或读取收件箱时，用`run.AssertWaitingFor`检查其令牌，然后使用值调用`run.Resume`。 `Resume`赋予代币价值并立即推进运行：

```go
func TestApprovedExpensesArePaidOut(t *testing.T) {
	client := tests.New(t)
	token := workflows.DecisionFor(42)

	run := workflowtest.Start(client, workflows.ApproveExpense{ExpenseID: 42})
	run.AssertWaitingFor(token)

	run.Resume(token, workflows.Approved).AssertStepRan("pay out").AssertCompleted()
}
```

对于[收件箱](#inboxes)，每个值调用一次`run.Resume`，顺序为：

```go
token := workflows.VotesFor(42)
run := workflowtest.Start(client, workflows.ApproveLargeExpense{ExpenseID: 42})
run.AssertWaitingFor(token)

run.Resume(token, workflows.Vote{ApproverID: 1, Approve: true}).
	AssertWaitingFor(token)
run.Resume(token, workflows.Vote{ApproverID: 2, Approve: true}).
	AssertCompletedWith(workflows.Outcome("approved"))
```

要测试在运行达到等待时间之前到达的[提前恢复](#early-resumes)，请在使用`workflowtest.ClaimToken`开始测试运行时声明令牌：

```go
run := workflowtest.Start(
	client,
	workflows.ChargeOrder{OrderID: 42},
	workflowtest.ClaimToken(workflows.ChargedFor(42)),
)
```

要测试`WaitWithin`超时时会发生什么，请超越超时并继续运行而不恢复它：

```go
run := workflowtest.Start(client, workflows.ApproveExpense{ExpenseID: 42})

client.Travel(4 * 24 * time.Hour)
run.Advance().AssertCompleted()
```
