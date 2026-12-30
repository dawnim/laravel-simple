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
- [`handle`的规则](#rules-for-handle)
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

应用程序中的某些进程需要几天而不是几秒钟。入职新用户可能需要发送欢迎电子邮件、等待三天以及发送入门提示（如果他们尚未创建项目）。单独使用[队列](queues.md)来实现该流程需要链接延迟的任务、跟踪状态列中的进度以及为停滞的用户安排扫描命令。

工作流可让您将整个流程表达为单个异步函数。 Laravel 执行每个步骤一次，保留其结果，并在睡眠、外部 Webhooks、部署和工作进程重启之间恢复执行：

```rust
// src/workflows/onboard_user.rs
use laravel::queue::Queueable;
use laravel::time::ToSpan;
use laravel::workflow::{Run, workflow};

#[derive(Queueable)]
pub struct OnboardUser {
    pub user_id: i64,
}

#[workflow]
impl OnboardUser {
    async fn handle(self, run: &Run) -> laravel::Result<()> {
        run.step("send welcome email", self.send_welcome_email()).await?;

        run.sleep(3.days()).await?;

        if run.step("count projects", self.count_projects()).await? == 0 {
            run.step("send tips", self.send_tips()).await?;
        }

        Ok(())
    }
}
```

<a name="how-a-run-advances"></a>
### 工作流实例如何推进

工作流在现有队列工作进程和连接上运行，因此无需部署额外的基础设施。每个进展都作为队列任务执行：工作进程从顶部调用`handle`，立即重播其结果已存储的任何步骤，并运行下一个未记录的步骤。

当执行达到睡眠、等待或步骤重试退避时，运行将暂停。工作进程完成当前的工作并以适当的延迟安排下一次的提前。当工作流程休眠时，没有工作进程闲置，因此等待两周的运行在此期间不会消耗任何资源。

<a name="setup"></a>
## 设置

工作流程需要由支持延迟任务的连接支持的[队列工作进程](queues.md#running-the-worker)，例如`database`、`redis`或`sqs`。

<a name="the-workflow-tables"></a>
### 工作流数据表

`database`工作流程存储在默认数据库连接上跨五个表持续运行。由于新应用程序默认不包含这些表，因此在开始工作流程之前添加仅包含`workflow::tables!`宏的[迁移](migrations.md)。该宏创建所有五个表：

```rust
// database/migrations/2026_01_01_000000_create_workflow_tables.rs
laravel::workflow::tables!();
```

如果您想更改表，例如添加索引，请将宏替换为它代表的迁移并进行编辑：

```rust
// database/migrations/2026_01_01_000000_create_workflow_tables.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("workflow_runs", |table| {
            table.string("id").length(36).primary();
            table.string("workflow");
            table.long_text("input");
            table.long_text("context");
            table.string("connection");
            table.string("queue");
            table.string("status").length(16);
            table.long_text("output").nullable();
            table.text("error").nullable();
            table.timestamp("wake_at").nullable();
            table.timestamp("leased_until").nullable();
            table.string("lease_token").length(36).nullable();
            table.timestamp("created_at");
            table.timestamp("finished_at").nullable();
            table.string("unique_key").nullable().unique();
            table.boolean("purge_data").default(false);

            table.index(["workflow", "id"]);
            table.index(["status", "wake_at"]);
            table.index("finished_at");
        })
        .await?;

    tx.schema()
        .create("workflow_steps", |table| {
            table.id();
            table.string("run_id").length(36);
            table.string("kind").length(8);
            table.string("name");
            table.string("status").length(16);
            table.integer("tries");
            table.long_text("output").nullable();
            table.text("error").nullable();
            table.timestamp("wake_at").nullable();
            table.timestamp("started_at");
            table.timestamp("finished_at").nullable();

            table.unique(["run_id", "kind", "name"]);
        })
        .await?;

    tx.schema()
        .create("workflow_waits", |table| {
            table.string("token").primary();
            table.string("run_id").length(36);
            table.integer("number").nullable();
            table.timestamp("resumed_at").nullable();

            table.index("run_id");
        })
        .await?;

    tx.schema()
        .create("workflow_resumes", |table| {
            table.string("run_id").length(36);
            table.string("token");
            table.big_integer("number");
            table.long_text("value");
            table.timestamp("created_at");

            table.primary(["run_id", "token", "number"]);
        })
        .await?;

    tx.schema()
        .create("workflow_attributes", |table| {
            table.string("run_id").length(36);
            table.string("name");
            table.string("value");

            table.primary(["run_id", "name"]);
            table.index(["name", "value"]);
        })
        .await
}
```

要将这些表存储在单独的数据库连接上，请设置`DB_WORKFLOW_CONNECTION`。

<a name="choosing-a-store"></a>
### 选择存储后端

默认情况下，Laravel 将工作流运行存储在`database`存储中，在测试中切换到`memory`存储，因此工作流测试不需要数据库表。设置`WORKFLOW_STORE`选择不同的存储后端。因为`memory`存储在进程退出时会丢失所有状态，所以切勿在生产中使用它。

您可以在`src/config/workflow.rs`中定义其他存储，例如针对另一个连接的数据库存储或包提供的自定义存储：

```rust
// src/config/workflow.rs
use laravel::config::workflow::{DatabaseStore, Workflow};
use laravel::config::{self, Env};

#[config::section]
fn workflow(env: &Env) -> Workflow {
    let mut workflow = Workflow::from_env(env);

    workflow.add_store("database", DatabaseStore::new().connection("workflows"));

    workflow
}
```

<a name="defining-workflows"></a>
## 定义工作流

与[任务](queues.md#creating-jobs)一样，工作流程是派生`Queueable`与`#[workflow]`实现配对的结构。将每个工作流程放在`src/workflows/`下各自的文件中。

该结构的字段形成工作流的输入。 Laravel 在运行开始时保留它们，并在每次前进时向`handle`提供一个新的反序列化副本。模型字段仅序列化其主键并在每次前进时重新加载，因此它们始终反映最新的数据库状态而不是运行开始时的状态。仅在记录步骤内的可变模型列上进行分支，并且当运行休眠时行可能发生更改时，更喜欢存储 ID 而不是模型。

`handle`采用`self`和`&Run`，以及任意顺序的任何`Inject<T>`服务或`Section<T>`配置部分。它返回`laravel::Result<T>`，其中`T`是`()`或任何可序列化的输出类型。

`#[workflow]`接受两个选项：

| 选项 | 描述 |
| --- | --- |
| `name = "users.onboard"` | 运行时保持稳定的标识符。默认为类型的模块路径 |
| `queue = "workflows"` | 启动时未设置`on_queue`时运行任务的默认队列 |

尚未结束的工作流实例通过名称解析其工作流程实现，因此重命名或移动没有显式`name`孤儿活动运行的结构。在将工作流程部署到生产之前分配一个稳定的`name`。

工作流还可以定义一个`failed`方法，当运行永久失败时运行一次。它接收`&laravel::Error`以及任何`Inject<T>`服务或`Section<T>`配置部分，返回`()`或`laravel::Result<()>`，并且 Laravel 报告它返回的任何错误。因为`failed`从其存储的输入恢复工作流，所以如果模型字段的行被删除，它就不会运行。听[`RunFailed`](#events)观察每一次失败：

```rust
use laravel::container::Inject;
use laravel::workflow::{Run, workflow};

#[workflow(name = "orders.checkout")]
impl Checkout {
    async fn handle(self, run: &Run, payments: Inject<Payments>) -> laravel::Result<()> {
        run.step("charge card", payments.charge(self.order_id)).await?;

        Ok(())
    }

    async fn failed(self, error: &laravel::Error, slack: Inject<Slack>) {
        slack.alert(format!("checkout {} failed: {error}", self.order_id)).await;
    }
}
```

<a name="starting-runs"></a>
## 启动工作流实例

`#[workflow]`生成一个`start`方法，类似于任务的`dispatch`。等待它持续运行，将其第一次进展排队，并返回`RunId`：

```rust
use laravel::prelude::*;

use crate::workflows::OnboardUser;

pub async fn store(user: User) -> laravel::Result<Redirect> {
    OnboardUser { user_id: user.id }.start().await?;

    Ok(Redirect::to("/dashboard"))
}
```

您可以将运行的任务路由到特定的队列连接或队列，或延迟其启动。开始时选择的连接和队列适用于运行的整个生命周期：

```rust
use laravel::time::ToSpan;

let run_id = OnboardUser { user_id: user.id }
    .start()
    .on_connection("redis")
    .on_queue("workflows")
    .delay(1.hours())
    .await?;
```

在`db::transaction`内启动工作流程会等待事务提交，并在回滚时被丢弃，就像[派发任务](queues.md#database-transactions)一样。 Laravel 捕获当前的[上下文值](context.md)，例如活跃租户，并在每次前进时恢复它们。

<a name="starting-a-run-once"></a>
### 确保工作流只启动一次

重复的表单提交或重复的 Webhook 可能会触发相同的工作流程两次。为了防止重复运行，请将唯一性键传递给`unique`。如果活动运行已持有该密钥，则`start`返回现有运行而不是创建新运行：

```rust
use laravel::prelude::*;
use laravel::workflow::Started;

pub async fn submit(Params(expense_id): Params<i64>) -> laravel::Result<Redirect> {
    let started = ApproveExpense { expense_id }
        .start()
        .unique(format!("expenses.{expense_id}"))
        .await?;

    if let Started::Existing(run_id) = started {
        tracing::info!(%run_id, "the expense is already waiting for approval");
    }

    Ok(Redirect::to("/expenses"))
}
```

唯一的开始返回`Started::New(run_id)`或`Started::Existing(run_id)`。当您想要`RunId`而不匹配变体时，请调用`started.id()`。运行一旦完成、失败或取消，就会释放其密钥，因此在拒绝后重新提交费用会启动新的运行。在`db::transaction`内，`start`返回`Started::Pending`并检查提交时的唯一性。

<a name="attributes"></a>
### 属性

属性将可搜索元数据附加到运行，例如其租户或当前阶段。您可以使用`workflow:list --attribute`进行筛选，并使用`workflow:show`或`RunInfo::attributes()`进行检查。开始运行时设置初始属性：

```rust
let run_id = OnboardUser { user_id: user.id }
    .start()
    .attribute("tenant", "acme")
    .attribute("plan", "pro")
    .await?;
```

您还可以随着工作流程的进展更新属性，以便操作员可以查看运行的当前阶段，而无需检查各个步骤。后面的赋值会覆盖之前的同名值：

```rust
run.step("charge card", self.charge_card()).await?;
run.set_attribute("phase", "shipping");
```

每当进度因睡眠、等待、完成或失败而结束时，属性都会保留。重播以相同的顺序重新应用它们，无需额外写入。

保持属性值简短且不敏感，因为它们在运行的生命周期内保持存储。

<a name="deleting-a-runs-data"></a>
### 删除运行数据

工作流程运行保留其输入、步骤输出和最终输出，直到`workflow:prune`删除它们。对于处理银行详细信息等敏感数据的工作流程，一旦运行完成、失败或取消，链`purge_when_finished`即可擦除这些有效负载：

```rust
let run_id = VerifyBankAccount { account_id }
    .start()
    .purge_when_finished()
    .await?;
```

运行仍保留其 ID、状态、属性以及步骤名称和时间戳，因此`workflow:list`和`workflow:show`继续显示，并用`<data deleted>`代替其输入。 `RunInfo::purged()`返回`true`，`output()`返回`None`，因此将任何需要的工作流输出保留在步骤内。失败的清除运行无法重试。

<a name="steps"></a>
## 步骤

`run.step(name, work)`执行`work`一次，并将其结果保留在`name`下。该工作可以是任何未来返回的`laravel::Result<T>`，其中`T`是可序列化的，例如工作流结构上的异步方法或内联异步块：

```rust
let receipt = run.step("charge card", self.charge_card()).await?;

let total = run
    .step("total the order", async {
        let order = Order::find_or_fail(self.order_id).await?;

        order.total().await
    })
    .await?;
```

不等未来就过去。仅当步骤尚未记录时，Laravel 才会等待`work`；在后续进展中，它会立即返回存储的结果。

步骤名称标识重播中记录的结果，出现在`workflow:show`中，并让测试存根各个步骤。每个步骤名称在一次运行中必须是唯一的，因此在循环中调用步骤时包括一个区分索引或键：

```rust
for day in [1, 3, 7] {
    run.sleep(day.days()).await?;
    run.step(format!("send reminder {day}"), self.send_reminder(day)).await?;
}
```

<a name="retries-and-timeouts"></a>
### 重试和超时

默认情况下，步骤失败后最多重试三次，退避间隔为 10 秒和 1 分钟。发生 panic 也算一次失败。可以自定义步骤的重试次数、退避策略和超时时间：

```rust
let receipt = run
    .step("charge card", self.charge_card())
    .tries(5)
    .backoff([10.seconds(), 1.minutes(), 10.minutes()])
    .timeout(30.seconds())
    .await?;
```

在每次退避延迟期间，运行都会暂停，因此没有工作进程陷入等待。当`backoff`是一个列表时，对于任何剩余的重试，最终持续时间都会重复。

一些外部故障会告诉您何时重试，例如 API 返回`Retry-After`标头。返回`workflow::retry_after(when, error)`以使用特定跨度或时间戳覆盖步骤的退避。重试仍计入步骤`tries`：

```rust
use laravel::http::client;
use laravel::prelude::*;
use laravel::workflow;

#[derive(Debug, thiserror::Error)]
#[error("the CRM is busy")]
struct CrmBusy;

async fn sync_contacts(&self) -> laravel::Result<()> {
    let response = client::post("https://crm.example.com/contacts/sync").await?;

    if response.status() == StatusCode::TOO_MANY_REQUESTS {
        let seconds: i64 = response
            .header("retry-after")
            .and_then(|seconds| seconds.parse().ok())
            .unwrap_or(60);

        return Err(workflow::retry_after(seconds.seconds(), CrmBusy));
    }

    Ok(())
}
```

如果一个工作线程在某个步骤完成外部工作之后但在 Laravel 记录其结果之前崩溃，则该步骤将再次运行，因此将步骤设计为幂等的。在步骤内，`workflow::current_step()`返回活动步骤句柄，其`key()`在重试中确定性地组合运行 ID 和步骤名称。将`step.key()`作为幂等键传递给支付网关或外部API，以防止重复的副作用：

```rust
use serde_json::json;

async fn charge_card(&self) -> laravel::Result<()> {
    let step = workflow::current_step();

    client::post("https://payments.example.com/charges")
        .header("Idempotency-Key", step.key())
        .json(json!({ "order_id": self.order_id }))
        .await?;

    Ok(())
}
```

您还可以检查`step.attempt()`以查看从 1 开始的尝试次数，例如在调整最终重试时的行为时。

<a name="permanent-step-failures"></a>
### 步骤永久失败

要立即使某个步骤失败而不重试，例如银行拒绝银行卡时，请用`workflow::fatal`包裹错误：

```rust
use laravel::workflow;

async fn charge_card(&self) -> laravel::Result<Receipt> {
    self.gateway.charge(self.order_id).await.map_err(workflow::fatal)
}
```

当步骤耗尽重试次数或返回`fatal`时，`run.step(..).await`将解析为包含步骤名称和最终错误的`workflow::StepFailed`错误。用`?`传播它会导致运行失败。在随后的每次重播中，该步骤都会返回记录的错误，因此错误处理和分支在重播中的行为相同。

您可以用明文Rust表达补偿事务。例如，如果预订酒店失败，旅行预订工作流程可以取消航班：

```rust
let flight = run.step("book flight", self.book_flight()).await?;

if let Err(error) = run.step("book hotel", self.book_hotel()).await {
    run.step("cancel flight", self.cancel_flight(&flight)).await?;

    return Err(error);
}
```

`"cancel flight"`是正常的工作流程步骤，因此 Laravel 会像`"book flight"`和`"book hotel"`一样重试并记录它。

<a name="parallel-steps"></a>
### 并行步骤

使用`task::try_join!`可以在当前worker上同时运行多个步骤。如果其中一个步骤永久失败，`task::try_join!`将取消剩余步骤并返回该错误：

```rust
use laravel::task;

let (projects, teammates) = task::try_join!(
    run.step("count projects", self.count_projects()),
    run.step("count teammates", self.count_teammates()),
)?;
```

要在多个队列工作进程之间分散工作并等待所有工作完成，请在启动工作流程时使用[索赔](#early-resumes)完成标记，以便快速批处理无法在`wait_for`运行之前完成，分派一个[任务批次](queues.md#job-batches)，其`finally`回调调用[`workflow::resume`](#waiting-and-resuming)来判断批处理是否成功，并使用`run.wait_for`暂停工作流程：

```rust
use laravel::queue::{self, Batch, callback};
use laravel::workflow::{self, Run};

#[callback]
async fn batch_finished(token: String, batch: &Batch) -> laravel::Result<()> {
    workflow::resume(token, batch.failed_jobs() == 0).await?;

    Ok(())
}

// Claim the token before starting so early completions are buffered:
// ImportContacts { import_id, chunks }
//     .start()
//     .claim(format!("imports.{import_id}.done"))
//     .await?;

async fn handle(self, run: &Run) -> laravel::Result<()> {
    let token = format!("imports.{}.done", self.import_id);

    run.step("dispatch batch", async {
        let jobs = self.chunks.iter().cloned().map(|rows| ImportCsv { rows });

        queue::batch(jobs).finally(batch_finished(token.clone())).await?;

        Ok(())
    })
    .await?;

    let succeeded = run.wait_for::<bool>(&token).await?;

    if !succeeded {
        return Err(laravel::Error::msg("one or more import jobs failed"));
    }

    run.step("mark import complete", self.mark_complete()).await?;

    Ok(())
}
```

<a name="rules-for-handle"></a>
## `handle`的规则

因为`handle`每次前进都会从顶部重放，因此它必须遵循确定性控制流。 Laravel 会强制执行它可以执行的操作，如果违反规则，则会导致运行失败并出现描述性错误：

- **执行步骤内的所有 I/O。** 步骤外部的数据库查询或 HTTP 调用可能会在重播时返回不同的结果。如果`handle`等待除`&Run`上的操作以外的任何操作，则运行失败并报告其通过的最后一步。
- **仅根据工作流输入和记录的步骤、睡眠或等待结果进行分支。** 读取步骤内的当前时间和随机值。 `run.id()`和`run.started_at()`在重播中具有确定性，并且可以在任何地方安全调用。
- **保持步骤名称和等待令牌在运行中唯一。** 重复使用步骤名称或等待令牌会使运行失败，就像通过两个单独的`Inbox`句柄从同一收件箱令牌读取一样。
- **避免`task::select!`并在步骤周围生成任务。**取消的分支会在步骤中停止并在下一个前进时重新开始。要在一段时间后终止等待，请将`.timeout(..)`链接到`wait_for`，而不是将其与`task::select!`中的`run.sleep`组合。

<a name="changing-a-workflow-with-runs-in-flight"></a>
### 工作流仍在运行时修改其定义

由于工作流程可能会休眠或等待数天，因此您通常会在现有运行仍在进行中时部署对工作流程的更改。当睡眠运行醒来时，Laravel 运行新部署的`handle`方法，并将每个`run.step`调用与已为该运行记录的步骤名称进行匹配。这使得在大多数情况下添加或删除步骤都是安全的，而重命名步骤或更改存储的返回类型则需要格外小心：

| 改变 | 对飞行中运行的影响 |
| --- | --- |
| 添加一个步骤 | 到达后运行新步骤 |
| 删除一个步骤 | 忽略之前记录的结果 |
| 重命名步骤 | 以新名称再次执行，因此避免重命名具有副作用的步骤 |
| 更改步骤的输出类型 | 命名步骤失败，除非存储的 JSON 仍然反序列化；使用`#[serde(default)]`和`#[serde(alias)]` |
| 重写流程 | 引入新的工作流结构并保留旧的工作流结构，直到现有运行完成 |

<a name="sleeping"></a>
## 休眠

调用`run.sleep`暂停运行一段时间，或调用`run.sleep_until`等待特定的`Timestamp`或`ZonedDateTime`。连续睡眠会自动编号，在`workflow:show`中显示为`sleep 1`、`sleep 2`等，尽管您可以用`named`标记任何睡眠：

```rust
use laravel::time::ToSpan;

run.sleep(3.days()).await?;

run.sleep(1.hours()).named("trial grace period").await?;

run.sleep_until(self.trial_ends_at).await?;
```

由于睡眠是作为延迟队列任务实现的，因此它们需要支持延迟的队列连接。 SQS FIFO 队列不支持延迟，`sync`连接立即执行任务，在第一次睡眠时暂停，直到测试或`workflow:recover`推进运行。

<a name="waiting-and-resuming"></a>
## 等待并恢复

`run.wait_for::<T>(token)`暂停运行，直到应用程序的另一部分通过`workflow::resume(token, value)`传递值。例如，此工作流程将暂停，直到经理批准或拒绝费用：

```rust
use laravel::workflow::{Run, workflow};
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub enum Decision {
    Approved,
    Rejected { reason: String },
}

#[workflow]
impl ApproveExpense {
    async fn handle(self, run: &Run) -> laravel::Result<()> {
        run.step("ask the manager", self.ask_manager()).await?;

        let decision = run
            .wait_for::<Decision>(format!("expenses.{}.decision", self.expense_id))
            .await?;

        match decision {
            Decision::Approved => run.step("pay out", self.pay_out()).await,
            Decision::Rejected { reason } => {
                run.step("notify the employee", self.reject(&reason)).await
            }
        }
    }
}
```

当运行到达`wait_for`时，它声明对`expenses.42.decision`的所有权，直到运行完成、失败或取消。在此示例中，批准电子邮件链接到其处理函数恢复等待运行的路由：

```rust
use laravel::prelude::*;
use laravel::workflow::{self, Resumed};

pub async fn approve(Params(expense_id): Params<i64>) -> laravel::Result<Redirect> {
    let resumed =
        workflow::resume(format!("expenses.{expense_id}.decision"), Decision::Approved).await?;

    if resumed == Resumed::NotFound {
        return Ok(
            Redirect::to("/expenses")
                .with("status", "This expense was already decided."),
        );
    }

    Ok(Redirect::to("/expenses"))
}
```

当活动运行拥有令牌并接收值时，`workflow::resume`返回`Resumed::Delivered`，或者当没有活动运行拥有令牌时返回`Resumed::NotFound`（不存储任何内容，因此重复点击已决定的费用不会意外恢复未来的运行）。在`db::transaction`、`workflow::resume`内推迟交付直至提交并返回`Resumed::Pending`。

等待令牌是一个标识符，而不是秘密。任何能够到达该路由的人都可以恢复跑步，因此请使用授权[策略](authorization.md)（例如，检查登录用户管理费用）或[签名网址](urls.md#signed-urls)来保护它。

由于像`expenses.42.decision`这样的每个记录令牌总是路由到当前处于活动状态的该费用的运行，因此在旧选项卡中保持打开状态的批准页面仍然可以决定更新的运行。如果页面只应恢复呈现它的特定运行，请在令牌中包含`run.id()`并在表单或链接中传递该令牌（或使用[恢复 URL](#resume-urls)，它会为您嵌入令牌）：

```rust
let token = format!("expenses.{}.decision.{}", self.expense_id, run.id());

let decision = run.wait_for::<Decision>(token).await?;
```

一次只有一个活跃运行可以拥有给定的代币；如果第二次运行对另一个活动运行已拥有的令牌调用`wait_for`，则第二次运行将失败并出现命名所有者的错误。将记录的 ID 包含在令牌中，并在记录一次只能有一次活动运行时使用[独特的开始](#starting-a-run-once)。

链接`.timeout(span)`将等待的返回类型更改为`Option<T>`，如果在恢复到达之前经过了持续时间，则产生`None`：

```rust
let decision = run
    .wait_for::<Decision>(format!("expenses.{}.decision", self.expense_id))
    .timeout(3.days())
    .await?;
```

要在恢复等待运行之前检查它（例如，检查其属性），请调用`workflow::waiting_for(token)`。对于当前在该令牌上暂停的运行，它返回`Some(RunInfo)`；如果没有运行在等待（包括具有[声称](#early-resumes)令牌但尚未达到`wait_for`的运行），则返回`None`：

```rust
let waiting = workflow::waiting_for(format!("expenses.{expense_id}.decision")).await?;

if let Some(run) = waiting {
    // Check run.attributes() before resuming...
}
```

<a name="early-resumes"></a>
### 提前恢复

有时，在工作流程到达`wait_for`之前，简历就已到达。例如，某个步骤可能会要求支付网关对卡进行收费，并且网关的 Webhook 可能会在该步骤完成且工作流程前进到`run.wait_for`之前访问您的应用程序。因为还没有运行拥有该令牌，所以`workflow::resume`返回`Resumed::NotFound`。

要缓冲运行的提前恢复，请在启动时申领令牌。该运行立即拥有令牌，并且在到达`wait_for`之前发送的任何值都将按顺序排队并传递：

```rust
let run_id = ChargeOrder { order_id }
    .start()
    .claim(format!("orders.{order_id}.charged"))
    .await?;
```

如果另一个活动运行已拥有该令牌，则启动运行将失败。您可以为运行将等待的每个令牌链接`claim`。

如果您在开始时不知道令牌，请在`workflow::resume`返回`Resumed::NotFound`时从您的 webhook 处理函数返回非 2xx 状态，以便提供程序在运行等待时重试。 [Webhook URL](#webhook-urls)通过回复`404 Not Found`自动执行此操作。在自定义路由处理函数中，匹配结果：

```rust
use laravel::prelude::*;
use laravel::workflow::{self, Resumed};

pub async fn charged(
    Params(order_id): Params<i64>,
    Json(charge): Json<Charge>,
) -> StatusCode {
    match workflow::resume(format!("orders.{order_id}.charged"), charge).await {
        Ok(Resumed::NotFound) => StatusCode::NOT_FOUND,
        Ok(_) => StatusCode::ACCEPTED,
        Err(_) => StatusCode::INTERNAL_SERVER_ERROR,
    }
}
```

<a name="typed-tokens"></a>
### 带类型的令牌

使用字符串标记，工作流和恢复工作流的处理函数是解耦的，因此没有什么可以阻止处理函数发送错误的类型并在运行时导致反序列化失败。定义一个返回`workflow::Token<T>`的助手，以便双方在编译时共享相同的令牌字符串和有效负载类型：

```rust
use laravel::workflow::Token;

pub fn decision(expense_id: i64) -> Token<Decision> {
    Token::new(format!("expenses.{expense_id}.decision"))
}
```

然后，工作流程可以等待而不指定涡轮鱼，并且处理函数根据`Decision`进行类型检查：

```rust
// In the workflow...
let decided = run.wait_for(decision(self.expense_id)).await?;

// In the route's handler...
workflow::resume(decision(expense_id), Decision::Approved).await?;
```

只要接受令牌，纯字符串仍然受支持。 `Token<T>`序列化为其底层字符串，因此您可以将其存储在模型或工作流结构上。

<a name="resume-urls"></a>
### 恢复 URL

当路由的存在只是为了恢复工作流程时，就像上面的`approve`处理函数一样，Laravel 可以为您生成两种样式的签名 URL。

`workflow::resume_url(token, value)`返回`ResumeUrl`，表示嵌入固定负载的签名链接，例如电子邮件中的“批准”按钮。 `ResumeUrl`实现了`Display`和`Serialize`，因此您可以调用`.to_string()`或将其直接传递到可邮寄、模板或JSON负载中：

```rust
use laravel::mail;
use laravel::time::ToSpan;
use laravel::workflow;

let token = format!("expenses.{}.decision", self.expense_id);

run.step("email the manager", async {
    let approval_url = workflow::resume_url(&token, Decision::Approved)?
        .expires(3.days())
        .to_string();

    mail::to(&self.manager_email)
        .send(ApproveExpenseMail { approval_url })
        .await
})
.await?;

let decision = run.wait_for::<Decision>(&token).await?;
```

<a name="webhook-urls"></a>
#### Webhook URL

`workflow::webhook_url(token)`生成一个签名的回调 URL，外部服务可以将 JSON 发送到该 URL 以恢复您的工作流程。例如，在下面的步骤中，我们将上传的收据 URL 以及签名的回调 URL 发送到外部收据扫描服务，然后暂停工作流程，直到扫描仪 POST 回扫描的总金额（以美分为单位）：

```rust
use laravel::http::client;
use serde::Deserialize;
use serde_json::json;

#[derive(Deserialize)]
pub struct Scan {
    pub total_cents: i64,
}

let token = format!("expenses.{}.scan", self.expense_id);

run.step("request receipt scan", async {
    let callback_url = workflow::webhook_url(&token)?.to_string();

    client::post("https://scanner.example.com/scans")
        .json(json!({ "receipt_url": self.receipt_url, "callback_url": callback_url }))
        .ensure_successful()
        .await?;

    Ok(())
})
.await?;

let scan = run.wait_for::<Scan>(&token).await?;
```

主体不是有效 JSON 的 Webhook 请求会在运行保持等待时收到`400`响应。默认情况下，工作流在下一次前进时将正文解码为`T`，如果架构不匹配，则运行失败。

<a name="customizing-the-resume-response"></a>
#### 自定义响应

默认情况下，Laravel 自动提供这些 URL 并响应`202 Accepted`（或者当没有活动运行拥有该令牌时响应`404 Not Found`）。要返回自定义视图、JSON 有效负载或重定向，请将`respond`与您的路由处理函数之一及其参数链接起来，并接受`workflow::Resume<T>`作为处理函数的最终参数：

```rust
use laravel::prelude::*;
use laravel::view::View;
use laravel::workflow::{self, Resume, Resumed};

pub async fn decided(
    Params(expense_id): Params<i64>,
    resume: Resume<Decision>,
) -> View {
    let approved = matches!(resume.value, Decision::Approved);
    let already_decided = resume.outcome == Resumed::NotFound;

    view(
        "expenses.decided",
        data! {
            expense_id => expense_id,
            approved => approved,
            already_decided => already_decided,
        },
    )
}
```

```rust
let approval_url = workflow::resume_url("expenses.42.decision", Decision::Approved)?
    .expires(3.days())
    .respond(expenses::decided, 42)?;
```

提取`Resume<T>`会验证签名，在处理函数运行之前恢复工作流程，并提供解码后的有效负载。无效或过期签名返回`403`而不调用处理函数。如果没有未完成的运行拥有令牌，例如当用户在运行完成后再次单击链接时，`resume.outcome`是`Resumed::NotFound`。不提取`Resume<T>`的路由无法通过`respond`进行编译。路由中间件会预先运行，因此附加`Authenticate`可确保只有登录用户才能恢复运行。

因为签名仅证明 Laravel 生成了 URL，而不证明是谁打开了它，所以任何知道该链接的人都可以触发它，包括自动电子邮件链接扫描仪。对于敏感批准，请使用`Authenticate`保护路由或链接到在表单提交时调用`workflow::resume`的确认页面。

<a name="inboxes"></a>
### 收件箱

`run.wait_for`等待单个值，而`run.inbox_for::<T>(token)`让工作流程随着时间的推移接收多条消息。每次调用`next()`都会暂停运行，直到另一条消息到达该令牌，并按到达顺序传递消息。

例如，假设一笔巨额开支需要两位不同经理的批准。下面的工作流程通知审批者并循环传入`Vote`消息，如果有人投票反对，则立即拒绝费用，一旦两个不同的经理投票赞成，则批准该费用，或者如果投票之间经过五天，则过期：

```rust
use std::collections::HashSet;

use laravel::queue::Queueable;
use laravel::time::ToSpan;
use laravel::workflow::{Run, workflow};
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Vote {
    pub approver_id: i64,
    pub approve: bool,
}

#[derive(Serialize, Deserialize)]
pub enum Outcome {
    Approved,
    Rejected,
    Expired,
}

#[derive(Queueable)]
pub struct ApproveLargeExpense {
    pub expense_id: i64,
}

#[workflow]
impl ApproveLargeExpense {
    async fn handle(self, run: &Run) -> laravel::Result<Outcome> {
        let mut votes = run.inbox_for::<Vote>(format!("expenses.{}.votes", self.expense_id));

        run.step("ask the approvers", self.ask_approvers()).await?;

        let mut approvers = HashSet::new();

        while let Some(vote) = votes.next().timeout(5.days()).await? {
            if !vote.approve {
                return Ok(Outcome::Rejected);
            }

            approvers.insert(vote.approver_id);

            if approvers.len() == 2 {
                return Ok(Outcome::Approved);
            }
        }

        Ok(Outcome::Expired)
    }
}
```

每个批准者的投票通过路由处理函数中的`workflow::resume(format!("expenses.{expense_id}.votes"), vote)`传递。当您的代码返回或中断时，或者当`.timeout(span)`过去且`next()`返回`None`时，循环退出。

一旦读取超时，Laravel 会记录该超时，以便在循环之后的任何步骤中正常执行，并且即使稍后消息到达，也会在同一点重放退出循环。由于每次读取都有超时，因此超时后再次调用`next()`将继续监听并接收稍后到达的任何消息，而不会跳过它们。

您还可以为收件箱令牌构建[简历和 webhook URL](#resume-urls)。由于每个请求都会附加另一条消息，因此单击链接两次会发送两次投票，因此请像上面的`HashSet`那样按批准者 ID 进行重复数据删除，而不是计算原始消息。

第一个`next()`声明运行的令牌，就像`wait_for`一样，然后收件箱传递发送到令牌的每条消息，包括在运行忙于某个步骤时到达的消息。要保留第一次阅读之前发送的消息，[在开始时领取令牌](#early-resumes)。由于消息会在每次前进时重播，因此一次运行最多可以从单个收件箱读取 1,000 次，然后才会失败。

<a name="inspecting-and-cancelling-runs"></a>
## 检查和取消运行

`workflow::find`按ID加载运行，返回其状态、步骤、输出或错误。 `RunInfo`实现`Serialize`，因此处理函数可以直接将其作为进度页面的 JSON 返回：

```rust
use laravel::prelude::*;
use laravel::workflow::{self, RunId, RunInfo};

pub async fn show(Params(run_id): Params<RunId>) -> laravel::Result<Json<RunInfo>> {
    let run = workflow::find(run_id).await?.or_abort(404)?;

    Ok(Json(run))
}
```

`RunInfo`为`status()`、`steps()`提供尝试次数和时间，`output::<T>()`、`error()`、`attributes()`和`waiting_for()`。在等待记录上，`timed_out()`区分超时等待和恢复等待。

调用`workflow::cancel(run_id)`停止事件运行并调度`RunCancelled`，与`workflow:cancel`命令匹配。任何当前正在执行的步骤都会完成，并且不会启动更多步骤。您可以选择附加出现在`workflow:show`、`RunInfo::error()`和`RunCancelled`事件中的原因：

```rust
workflow::cancel(run_id).reason("the customer closed their account").await?;
```

`RunId`是一个 UUID，直接绑定和解码为`uuid`数据库列，因此您可以将其存储在模型上以便稍后跟踪或检查运行。在迁移中添加`table.uuid("onboarding_run_id").nullable()`列，然后在模型中添加`RunId`字段：

```rust
use laravel::model::{model, update};
use laravel::workflow::{self, RunId};

#[model]
pub struct User {
    pub id: i64,
    pub onboarding_run_id: Option<RunId>,
}

// When starting the workflow...
let run_id = OnboardUser { user_id: user.id }.start().await?;

update!(user { onboarding_run_id: Some(run_id) }).await?;

// Later, when inspecting or cancelling the run...
if let Some(run_id) = user.onboarding_run_id {
    let run = workflow::find(run_id).await?;
}
```

<a name="commands"></a>
### 命令

| 命令 | 描述 |
| --- | --- |
| `workflow:list` | 列出运行，最新的在前。按`--status=failed`、`--name=users.onboard`、`--attribute tenant=acme`过滤 |
| `workflow:show {id}` | 显示运行的输入、状态、属性、输出或错误，以及每个步骤的尝试、计时和错误 |
| `workflow:retry {id}` | 从失败的步骤恢复失败的运行，同时保持先前记录的步骤完整并重置步骤的重试 |
| `workflow:cancel {id}` | 取消活动运行。通过`--reason="..."`记录原因 |
| `workflow:recover` | 重新排队其睡眠、超时、重试或恢复到期且没有挂起的唤醒任务的运行 |
| `workflow:prune` | 删除超过 24 小时前完成的运行及其步骤和恢复值。使用`--hours=72`自定义保留 |

将`--json`传递给`workflow:list`或`workflow:show {id}`以获得适合脚本和仪表板的单行 JSON 输出。

当没有ID调用时，`workflow:cancel`目标是匹配`--status`、`--name`和`--attribute`的未完成运行，上限为`--limit`，默认为50。除非您通过`--force`，否则它会提示确认：

```shell
laravel workflow:cancel --attribute tenant=acme --reason="the tenant closed their account"
```

由于唤醒被安排为延迟的队列任务，因此工作线程在持久运行和将其唤醒排队或清除队列之间崩溃可能会使运行陷入困境。 `src/console/mod.rs`中的[时间表](scheduling.md)`workflow:recover`和`workflow:prune`恢复搁浅的运行并保持工作流程表干净：

```rust
use laravel::schedule::{self, Schedule};

#[schedule::tasks]
fn schedule(schedule: &mut Schedule) {
    schedule.command("workflow:recover").every_five_minutes();
    schedule.command("workflow:prune").daily();
}
```

<a name="events"></a>
## 事件

Laravel 从`laravel::workflow::events`分派[事件](events.md)：当工作流程完成时分派`RunCompleted`，在永久失败及其`failed`钩子后分派`RunFailed`，当取消运行时分派`RunCancelled`及其`reason`。失败的运行也会报告给您的错误处理函数。运行开始时捕获的任何[上下文值](context.md)（例如活动租户）都会在[听众](events.md#defining-listeners)执行之前恢复，因此日志条目会自动包含它们：

```rust
use laravel::event::{Event, listener};
use laravel::workflow::events::RunFailed;

#[listener]
pub async fn log_failed_workflow(event: Event<RunFailed>) {
    tracing::error!(run = %event.run_id, error = %event.error, "A workflow run failed");
}
```

每次运行进行时，Laravel 都会创建一个以工作流程命名的[追踪](tracing.md)跨度，例如`workflow users.onboard`。每个步骤尝试都会创建一个子范围，例如`step charge card`，记录运行 ID、步骤名称和尝试编号。两个跨度都被标记为因错误而失败，并且启动或恢复运行会继续调用者的跟踪，以便触发 HTTP 请求和工作流的执行出现在同一跟踪中。

<a name="writing-a-store"></a>
## 实现存储后端

要持久化工作流程在另一个后端（例如 DynamoDB）中运行，请实施`laravel::workflow::store::Store`。 Laravel 处理重播编排、步骤重试、序列化和任务调度，因此自定义存储仅处理持久性和原子协调。有四个操作必须是原子的：使用新的`Lease`令牌声明运行租约，将令牌所有权分配给单个活动运行，对附加到令牌所有者队列的值进行编号，以及将等待与待处理的恢复相匹配。提前期间的每个写入（`record`、`wait`、`stop_waiting`、`set_attributes`、`renew`和`release`）都会收到`Lease`，并且如果租约不再有效，则必须在不改变状态的情况下拒绝写入。当没有活动运行拥有令牌时，`resume`必须丢弃该值而不是存储它：

```rust
use std::collections::BTreeMap;
use std::time::Duration;

use laravel::time::Timestamp;
use laravel::workflow::RunId;
use laravel::workflow::store::{
    Claim, Created, Delivery, Entry, Filter, Lease, NewRun, Outcome, RunRecord, Store, Waited,
};

#[derive(Debug)]
pub struct DynamoSettings {
    pub table: String,
}

pub struct DynamoStore {
    table: String,
    // DynamoDB client...
}

impl DynamoStore {
    pub async fn connect(table: &str) -> laravel::Result<Self> {
        Ok(Self { table: table.to_owned() })
    }
}

impl Store for DynamoStore {
    async fn create(&self, run: NewRun) -> laravel::Result<Created> {
        // Save the run and claim `run.tokens` unless unique or token conflicts...
        Ok(Created::Saved)
    }

    async fn claim(&self, id: RunId, lease: Duration) -> laravel::Result<Claim> {
        // Acquire the lease with a fresh `Lease` token and return the run...
        Ok(Claim::Ended)
    }

    async fn record(
        &self,
        id: RunId,
        lease: &Lease,
        entry: Entry,
    ) -> laravel::Result<bool> {
        // Upsert the step, sleep, or wait entry while `lease` is active...
        Ok(true)
    }

    async fn wait(
        &self,
        id: RunId,
        lease: &Lease,
        token: &str,
        number: u32,
    ) -> laravel::Result<Waited> {
        // Claim `token`, register the wait, or return a value while `lease` is active...
        Ok(Waited::Waiting)
    }

    async fn stop_waiting(
        &self,
        id: RunId,
        lease: &Lease,
        token: &str,
    ) -> laravel::Result<bool> {
        // Clear the run's wait on `token` after a timeout while `lease` is active...
        Ok(true)
    }

    async fn resume(&self, token: &str, value: String) -> laravel::Result<Delivery> {
        // Append `value` to the token owner's queue, or discard if unowned...
        Ok(Delivery::NotFound)
    }

    async fn waiting(&self, token: &str) -> laravel::Result<Option<RunId>> {
        // Return the ID of the run currently waiting on `token`...
        Ok(None)
    }

    async fn set_attributes(
        &self,
        id: RunId,
        lease: &Lease,
        attributes: BTreeMap<String, String>,
    ) -> laravel::Result<bool> {
        // Replace the run's stored attributes while `lease` is active...
        Ok(true)
    }

    async fn renew(
        &self,
        id: RunId,
        lease: &Lease,
        duration: Duration,
    ) -> laravel::Result<bool> {
        // Extend the run's lease while `lease` is active...
        Ok(true)
    }

    async fn release(
        &self,
        id: RunId,
        lease: &Lease,
        outcome: Outcome,
        now: Timestamp,
    ) -> laravel::Result<bool> {
        // Apply `outcome`, clear the lease, and free tokens while `lease` is active...
        Ok(true)
    }

    async fn find(&self, id: RunId) -> laravel::Result<Option<RunRecord>> {
        // Load a run record by ID...
        Ok(None)
    }

    async fn entries(&self, id: RunId) -> laravel::Result<Vec<Entry>> {
        // Load all recorded entries for the run in order...
        Ok(Vec::new())
    }

    async fn list(&self, filter: Filter) -> laravel::Result<Vec<RunRecord>> {
        // Query runs matching `filter`, newest first...
        Ok(Vec::new())
    }

    async fn cancel(
        &self,
        id: RunId,
        reason: Option<String>,
        now: Timestamp,
    ) -> laravel::Result<bool> {
        // Cancel the run via `RunRecord::cancel` and release its keys...
        Ok(false)
    }

    async fn retry(&self, id: RunId, now: Timestamp) -> laravel::Result<bool> {
        // Reset a failed run to pending at `now` and clear failed entries...
        Ok(false)
    }

    async fn overdue(&self, now: Timestamp) -> laravel::Result<Vec<RunRecord>> {
        // Return runs with an expired `wake_at`, lease, or ready wait...
        Ok(Vec::new())
    }

    async fn prune(&self, before: Timestamp) -> laravel::Result<u64> {
        // Delete runs finished before `before` with their entries and values...
        Ok(0)
    }
}
```

按`src/app.rs`中的名称注册存储后端驱动或套餐服务商：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

impl ServiceProvider for DynamoWorkflowServiceProvider {
    fn register(&self, app: &mut Registrar) {
        app.workflow().extend("dynamodb", async |_app, definition| {
            let settings = definition.settings::<DynamoSettings>()?;

            DynamoStore::connect(&settings.table).await
        });
    }
}
```

然后使用该驱动程序配置一个存储后端并用`WORKFLOW_STORE=dynamodb`选择它：

```rust
// src/config/workflow.rs
use laravel::config::workflow::{StoreConfig, Workflow};
use laravel::config::{self, Env};

#[config::section]
fn workflow(env: &Env) -> Workflow {
    let mut workflow = Workflow::from_env(env);

    workflow.add_store(
        "dynamodb",
        StoreConfig::custom("dynamodb").settings(DynamoSettings { table: "workflows".into() }),
    );

    workflow
}
```

<a name="testing"></a>
## 测试

在测试中，Laravel 默认使用`memory`工作流存储和`sync`队列连接，因此工作流测试既不需要数据库表，也不需要运行工作线程。

<a name="faking-starts"></a>
### 模拟工作流启动

当测试只需要验证工作流是否启动的路由处理函数时，调用`workflow::fake()`来记录启动而不保存或执行它们：

```rust
use laravel::testing::prelude::*;
use laravel::workflow;

#[laravel::test]
async fn registering_starts_onboarding(app: Application) {
    let workflows = workflow::fake();

    app.post("/register")
        .json(json!({ "email": "taylor@laravel.com" }))
        .await
        .assert_redirect();

    workflows.assert_started::<OnboardUser>();
    workflows.assert_started_where::<OnboardUser>(|run| run.user_id == 1);
}
```

测试替身还提供`assert_started_times::<T>(count)`和`assert_nothing_started()`，保持活动状态直到其手柄掉落。

<a name="running-a-workflow-in-a-test"></a>
### 在测试中运行工作流程

`app.workflow(..)`开始运行并推进直至完成或暂停。然后可以用`app.travel`移动时钟并调用`run.advance()`来模拟工作进程唤醒运行：

```rust
use laravel::mail;
use laravel::testing::prelude::*;

#[laravel::test]
async fn onboarding_sends_tips_when_user_has_no_projects(
    app: Application,
) -> laravel::Result<()> {
    let mail = mail::fake();
    let user = User::factory().create().await?;

    let run = app.workflow(OnboardUser { user_id: user.id }).await;

    mail.assert_sent::<Welcome>();
    run.assert_sleeping();

    app.travel(3.days());
    run.advance().await;

    mail.assert_sent::<GettingStartedTips>();
    run.assert_completed();

    Ok(())
}
```

返回运行的附加断言包括`assert_completed`、`assert_completed_with`、`assert_failed`、`assert_failed_with(message)`、`assert_retrying(name)`、`assert_step_ran(name)`、`assert_step_not_ran(name)`和`assert_step_tries(name, count)`。

由于步骤是命名的，因此您可以直接在测试中存根步骤的输出，而无需伪造底层服务：

```rust
let run = app
    .workflow(Checkout { order_id: 1 })
    .with_step("charge card", Receipt { id: "re_1".into() })
    .await;
```

存根步骤记录为通过零次尝试完成，因此`run.assert_step_tries("charge card", 0)`验证存根已使用。

<a name="testing-waits-and-resumes"></a>
### 测试等待并恢复

当工作流程在`run.wait_for`或`run.inbox_for`处暂停时，使用`run.assert_waiting_for(token)`断言等待令牌，然后调用`run.resume(token, value)`传递有效负载并立即推进运行。两种方法都接受纯字符串或[已输入`Token<T>`](#typed-tokens)：

```rust
use laravel::testing::prelude::*;

use crate::workflows::approve_expense::{ApproveExpense, Decision, decision};

#[laravel::test]
async fn approved_expenses_are_paid_out(app: Application) -> laravel::Result<()> {
    let token = decision(42);

    let run = app.workflow(ApproveExpense { expense_id: 42 }).await;

    run.assert_waiting_for(&token);

    run.resume(token, Decision::Approved)
        .await
        .assert_step_ran("pay out")
        .assert_completed();

    Ok(())
}
```

对于[收件箱](#inboxes)，每收到一条消息，按顺序调用一次`run.resume`：

```rust
use crate::workflows::approve_large_expense::{ApproveLargeExpense, Outcome, Vote};

let token = "expenses.42.votes";
let run = app.workflow(ApproveLargeExpense { expense_id: 42 }).await;

run.assert_waiting_for(token);

run.resume(token, Vote { approver_id: 1, approve: true })
    .await
    .assert_waiting_for(token);

run.resume(token, Vote { approver_id: 2, approve: true })
    .await
    .assert_completed_with(Outcome::Approved);
```

要测试在运行到达`wait_for`之前到达的[提前恢复](#early-resumes)，请在开始测试运行时领取令牌：

```rust
let run = app
    .workflow(ChargeOrder { order_id: 42 })
    .claim("orders.42.charged")
    .await;
```

要测试等待的`.timeout(..)`分支，请超过超时并调用`run.advance()`而不恢复：

```rust
let run = app.workflow(ApproveExpense { expense_id: 42 }).await;

app.travel(4.days());
run.advance().await.assert_completed();
```
