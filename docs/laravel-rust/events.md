# 事件

- [简介](#introduction)
- [定义事件](#defining-events)
- [定义监听器](#defining-listeners)
    - [发现标记的监听器](#discovering-tagged-listeners)
    - [注册监听器](#registering-listeners)
- [调度事件](#dispatching-events)
    - [失败](#failures-and-cancellation)
    - [后台调度](#background-dispatch)
- [队列监听器](#queued-listeners)
    - [队列选项](#queue-options)
    - [监听器结构体](#listener-structs)
    - [消除监听器的抖动](#debouncing-listeners)
- [数据库事务](#database-transactions)
    - [在事务中运行监听器](#running-listeners-in-the-transaction)
- [测试事件](#testing-events)
    - [模拟指定事件](#faking-selected-events)
    - [测试监听器](#testing-a-listener)
    - [测试队列监听器](#testing-queued-listeners)

<a name="introduction"></a>
## 简介

事件提供了一种干净的方法来解耦应用程序的各个部分，因此单个操作可以触发多个副作用。当客户下订单时，您可能需要通过电子邮件发送收据、记录审核日志条目并通知仓库。不要用每一个新步骤来增加你的订单逻辑，而是调度一个`OrderPlaced`事件并让独立的监听者对其做出反应。

事件是一个普通的Rust结构体，监听器是一个标有`#[listener]`的异步函数。 Laravel 在应用程序启动时自动发现您的监听器，因此不需要手动注册。模型还会在创建、更新或删除时分派[模型事件](models.md#events)，并且[广播](broadcasting.md)允许您通过 WebSocket 将事件推送到浏览器。

<a name="defining-events"></a>
## 定义事件

事件是派生`Event`的结构。新应用程序将事件保存在`src/events/`中：

```rust
use laravel::event::Event;

#[derive(Event)]
pub struct OrderPlaced {
    pub order_id: i64,
    pub email: String,
    pub total: i64,
}
```

事件存储自有值（例如`String`而不是`&str`），因此克隆或复制监听器所需的任何数据，而不是从请求中借用。

<a name="defining-listeners"></a>
## 定义监听器

监听器是一个带有`#[listener]`注释的异步函数。它的第一个参数是`Event<T>`，它取消对事件结构的引用，并且返回`()`或`laravel::Result<()>`。新应用程序将听众留在`src/listeners/`中。例如，这位听众向`OrderReceipt`发送了一封电子邮件[可邮寄的](mail.md#writing-mailables)：

```rust
use laravel::event::{Event, listener};
use laravel::mail;

use crate::events::OrderPlaced;
use crate::mail::OrderReceipt;

#[listener]
pub async fn send_receipt(event: Event<OrderPlaced>) -> laravel::Result<()> {
    mail::to(&event.email)
        .send(OrderReceipt {
            order_id: event.order_id,
        })
        .await?;

    Ok(())
}
```

与 HTTP 处理函数一样，监听器可以在事件参数之后以任意顺序通过`Inject<T>`接受[服务](container.md)，通过`Section<T>`接受[配置部分](configuration.md#your-own-config-sections)。

<a name="discovering-tagged-listeners"></a>
### 发现标记的监听器

Laravel 会自动发现应用程序的`app`库箱中的`#[listener]`个函数。你可以将它们放在任何模块中，只要`src/lib.rs`声明该模块并使其被编译即可。新应用程序声明`pub mod listeners`并标记监听器`pub`，以便测试可以直接引用它们。

包选择在其服务提供商的`register`方法中进行监听器发现：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    app.events().discover(env!("CARGO_CRATE_NAME"));
}
```

如果您的应用程序的库箱未命名为`app`，请在`src/app.rs`中的`with_events`内调用`events.discover(env!("CARGO_CRATE_NAME"))`。

<a name="registering-listeners"></a>
### 注册监听器

要注册不带`#[listener]`的监听器（例如内联闭包或另一个 crate 中定义的函数），请在`src/app.rs`中的`with_events`内调用`events.listen`。 Laravel 从监听器的第一个参数推断事件类型：

```rust
use laravel::event::Event;

Application::configure()
    .with_events(|events, _config| {
        events.listen(async |event: Event<OrderPlaced>| {
            tracing::info!(order_id = event.order_id, "Order placed");
        });
    })
```

包可以使用`app.events().listen(..)`在其服务提供商的`register`方法中手动注册监听器。

> [!WARNING]
> 不要同时将`#[listener]`函数传递给`events.listen`，否则每次调度都会运行两次。

<a name="dispatching-events"></a>
## 调度事件

在事件实例上调用`dispatch`来通知其监听者。例如，给定`Order`[模型](models.md)，该函数创建一个订单并调度`OrderPlaced`：

```rust
use laravel::model::create;

use crate::events::OrderPlaced;
use crate::models::{Order, User};

pub async fn place_order(user: &User, total: i64) -> laravel::Result<Order> {
    let order = create!(Order {
        user_id: user.id,
        total,
    })
    .await?;

    OrderPlaced {
        order_id: order.id,
        email: user.email.clone(),
        total,
    }
    .dispatch()
    .await?;

    Ok(order)
}
```

`dispatch`按顺序调用事件的监听器，并在所有监听器完成后解析。

<a name="failures-and-cancellation"></a>
### 失败

如果监听器返回错误，则将跳过任何剩余的监听器并且`dispatch`返回该错误。使用`?`传播错误的处理函数返回[错误响应](errors.md)。为了防止失败的监听器使请求失败，请报告错误而不是返回错误：

```rust
let event = OrderPlaced {
    order_id: order.id,
    email: user.email.clone(),
    total,
};

if let Err(error) = event.dispatch().await {
    laravel::report(error);
}
```

在[数据库事务](#database-transactions)内，监听器在事务提交后运行，因此监听器错误由`db::transaction`返回。

<a name="background-dispatch"></a>
### 后台调度

当请求不需要等待监听完成时，调用`dispatch_background`。它在当前进程的后台任务中启动监听器并立即返回，无需`.await`：

```rust
OrderPlaced {
    order_id: order.id,
    email: user.email.clone(),
    total,
}
.dispatch_background()?;
```

因为没有调用者等待任务，Laravel [报告](errors.md)任何监听器都会自动出错。在[数据库事务](#database-transactions)内，后台任务仅在事务提交后启动，回滚会将其丢弃。在正常关闭期间，服务器等待进行中的后台事件最多`SERVER_SHUTDOWN_TIMEOUT`。

> [!WARNING]
> 后台事件仅保留在内存中并且不会重试，因此崩溃或重新启动可能会丢失它们。对于必须可靠完成的工作，请使用[队列监听器](#queued-listeners)。

<a name="queued-listeners"></a>
## 队列监听器

若监听器需要发邮件或调用第三方 API 等较慢的操作，可用`#[listener(queued)]`让它在[队列](queues.md)中执行。队列会序列化事件并在工作进程处理时恢复它，因此事件还须派生`Queueable`：

```rust
use laravel::event::{Event, listener};
use laravel::mail;
use laravel::queue::Queueable;

use crate::mail::OrderReceipt;

#[derive(Event, Queueable)]
pub struct OrderPlaced {
    pub order_id: i64,
    pub email: String,
    pub total: i64,
}

#[listener(queued)]
pub async fn send_receipt(event: Event<OrderPlaced>) -> laravel::Result<()> {
    mail::to(&event.email)
        .send(OrderReceipt {
            order_id: event.order_id,
        })
        .await?;

    Ok(())
}
```

现在分派事件会推送包含该事件的任务，因此[队列工作进程](queues.md#running-the-worker)异步执行监听器，而任何非排队监听器仍然内联运行。在数据库事务中，只有在事务提交后才会推送任务，就像任何[队列任务](queues.md#database-transactions)一样。

队列监听器的行为类似于[任务](queues.md#inside-a-job)。在`Event<T>`之后，他们可以接受`Inject<T>`服务，`Section<T>`配置部分，以及`&Attempt`来释放、删除或失败任务。事件字段还可以保存[模型](queues.md#models-in-jobs)，工作进程在调用监听器之前从数据库重新加载该字段。如果此时模型的行已被删除，则工作进程将删除任务而不调用监听器，除非监听器具有`fail_when_missing_models`选项。

<a name="queue-options"></a>
### 队列选项

`#[listener(queued, ..)]`支持所有[`#[job]`选项](queues.md#job-options)，包括`queue`、`tries`、`backoff`和`timeout`，也支持`connection`与`delay`：

```rust
#[listener(
    queued,
    connection = "redis",
    queue = "emails",
    delay = 10.minutes(),
    tries = 3,
    backoff = 1.minutes(),
)]
pub async fn send_receipt(event: Event<OrderPlaced>) -> laravel::Result<()> {
    // Email the receipt...
    todo!()
}
```

Laravel 使用监听器的模块路径来识别队列任务，例如`app::listeners::send_receipt`。在重命名或移动可能仍有正在队列任务的监听器之前，请通过设置`name = "app::listeners::send_receipt"`来保持兼容性。

<a name="listener-structs"></a>
### 监听器结构体

当队列监听器需要`handle`之外的额外钩子时，将`#[listener(queued)]`放在单元结构体的`impl`块上。实现异步`handle`函数以及下面的任何可选钩子（不采用`self`）：

| 功能 | 参数 | 目的 |
| --- | --- | --- |
| `handle` | `Event<T>`，加上服务、配置部分和`&Attempt` | 在工作线程上执行监听器。 |
| `failed` | `Event<T>`、`&laravel::Error`，加上服务、配置部分和`&Attempt` | 任务时清理[永久失败](queues.md#handling-failures)。 |
| `should_queue` | `&T` | 返回`false`以跳过此事件的监听器排队。 |
| `middleware` | `&T` | 返回[任务中间件](queues.md#job-middleware)包裹监听器。 |
| `debounce_id` | `&T` | 组[去抖](#debouncing-listeners)监听器运行。 |

例如，此监听器为 50 美元或以上（以美分为单位的`total`）的订单奖励一张礼品卡，并在所有重试失败时记录一条警告：

```rust
use laravel::event::{Event, listener};
use laravel::model::create;

use crate::events::OrderPlaced;
use crate::models::GiftCard;

pub struct RewardGiftCard;

#[listener(queued, queue = "rewards", tries = 3)]
impl RewardGiftCard {
    fn should_queue(event: &OrderPlaced) -> bool {
        event.total >= 5000
    }

    async fn handle(event: Event<OrderPlaced>) -> laravel::Result<()> {
        create!(GiftCard {
            order_id: event.order_id,
            amount: 500,
        })
        .await?;

        Ok(())
    }

    async fn failed(event: Event<OrderPlaced>, error: &laravel::Error) {
        tracing::warn!(
            order_id = event.order_id,
            %error,
            "Couldn't reward a gift card",
        );
    }
}
```

`should_queue`在任务推送之前运行，因此跳过的监听器永远不会触及队列。

<a name="debouncing-listeners"></a>
### 消除监听器的抖动

当事件快速连续地重复触发时，您可能只想处理最后一次发生的事件。例如，用户在一分钟内保存其个人资料五次，应该收到一封确认电子邮件，而不是五封。监听[`Updated<User>`](models.md#events)模型事件，其中`debounce_for`和`debounce_id`对相关事件进行分组：

```rust
use laravel::event::{Event, listener};
use laravel::mail;
use laravel::model::Updated;

use crate::mail::ProfileUpdated;
use crate::models::User;

pub struct SendProfileUpdatedEmail;

#[listener(queued, debounce_for = 1.minutes())]
impl SendProfileUpdatedEmail {
    fn debounce_id(event: &Updated<User>) -> i64 {
        event.model.id
    }

    async fn handle(event: Event<Updated<User>>) -> laravel::Result<()> {
        mail::to(&event.model.email)
            .send(ProfileUpdated {
                user: event.model.clone(),
            })
            .await?;

        Ok(())
    }
}
```

现在，每个用户在上次更新后一分钟都会收到一封电子邮件。如果没有`debounce_id`，每个`Updated<User>`事件将在所有用户之间共享一个去抖键。为了保证用户持续保存时监听器仍然运行，请用`max_wait`限制等待时间，例如`#[listener(queued, debounce_for = 1.minutes(), max_wait = 5.minutes())]`。

去抖任务会在默认的[缓存](cache.md)存储中进行跟踪，因此在运行多个服务器时请使用`database`或`redis`等共享存储。您可以在[防抖任务](queues.md#debounced-jobs)文档中了解有关去抖选项的更多信息。

<a name="database-transactions"></a>
## 数据库事务

在[数据库事务](database.md#transactions)内调度的事件会等到最外面的事务提交后再运行其监听器。如果事务回滚，挂起的事件将被丢弃，因此监听器永远不会发送收据或读取未提交的行。在事务之外，`dispatch`立即运行监听器。 [任务](queues.md#database-transactions)和[广播](broadcasting.md#delivery-and-transactions)也等待事务提交。

例如，此版本的`place_order`以原子方式保存订单及其付款，并仅在两者提交后才分派`OrderPlaced`：

```rust
use laravel::db;
use laravel::model::create;

use crate::events::OrderPlaced;
use crate::models::{Order, Payment, User};

pub async fn place_order(user: &User, total: i64) -> laravel::Result<Order> {
    let order = db::transaction(async |_| {
        let order = create!(Order {
            user_id: user.id,
            total,
        })
        .await?;

        create!(Payment {
            order_id: order.id,
            amount: total,
        })
        .await?;

        OrderPlaced {
            order_id: order.id,
            email: user.email.clone(),
            total,
        }
        .dispatch()
        .await?;

        Ok(order)
    })
    .await?;

    Ok(order)
}
```

在事务内部，`dispatch`立即返回`Ok`并推迟执行直到提交。如果延迟监听器在提交后失败，`db::transaction`将返回`AfterCommitError`，而数据库更改仍保持提交状态。避免重试事务，因为订单已保存。您可以在[数据库事务](database.md#after-commit-work-from-business-logic)文档中了解有关处理提交后失败的更多信息。

<a name="running-listeners-in-the-transaction"></a>
### 在事务中运行监听器

一些监听器必须参与事务本身，例如保留应该成功的库存或与订单一起回滚。用`#[listener(at_dispatch)]`注释这些监听器，以便它们在调用`dispatch`时立即运行，而不是等待提交：

```rust
use laravel::event::{Event, listener};
use laravel::model::create;

use crate::events::OrderPlaced;
use crate::models::Reservation;

#[listener(at_dispatch)]
pub async fn reserve_stock(event: Event<OrderPlaced>) -> laravel::Result<()> {
    create!(Reservation {
        order_id: event.order_id,
    })
    .await?;

    Ok(())
}
```

因为`dispatch`在返回之前运行`at_dispatch`监听器，所以它们的数据库会使用封闭事务写入提交或回滚，并且使用`?`传播错误会回滚事务。该事件的所有其他监听器仍在等待提交。保持`at_dispatch`监听器快速运行，因为事务在执行时会持有其行锁。

要在调度时运行事件的每个监听器，请用`#[event(at_dispatch)]`标记事件结构。在`with_events`中手动注册监听者时，调用`events.listen_at_dispatch(reserve_stock)`。

<a name="testing-events"></a>
## 测试事件

在测试分派事件的代码时，您通常希望在单独测试监听器时断言已分派预期事件。调用`event::fake()`来记录已调度的事件而不执行其监听器，然后对返回的假值运行断言：

```rust
use laravel::event;
use laravel::model::create;
use laravel::testing::prelude::*;
use serde_json::json;

use app::events::OrderPlaced;
use app::models::User;

#[laravel::test]
async fn placing_an_order_dispatches_an_event(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@example.com",
        password: "password",
    })
    .await?;

    let events = event::fake();

    app.post("/orders")
        .acting_as(&user)
        .json(json!({ "total": 2500 }))
        .await
        .assert_created();

    events.assert_dispatched::<OrderPlaced>();

    events.assert_dispatched_where::<OrderPlaced>(|event| {
        event.email == "taylor@example.com" && event.total == 2500
    });

    events.assert_dispatched_times::<OrderPlaced>(1);

    Ok(())
}
```

您也可以调用`assert_not_dispatched::<T>()`、`assert_not_dispatched_where`、`assert_nothing_dispatched()`。要直接检查记录的事件，`events.dispatched::<OrderPlaced>()`按调度顺序返回它们。

测试替身在手柄的整个生命周期内都保持活跃状态；删除句柄将恢复正常的事件调度。每个测试应用程序都维护一个隔离的假，因此并发测试永远不会看到彼此的事件。

<a name="faking-selected-events"></a>
### 模拟指定事件

要仅模拟特定事件，同时允许所有其他事件正常运行其监听器，请在运行应用程序之前链接`.only::<T>()`：

```rust
let events = event::fake()
    .only::<OrderPlaced>()
    .only::<OrderCancelled>();
```

模拟除特定事件之外的所有事件，链`.except::<T>()`，例如`event::fake().except::<OrderShipped>()`。

<a name="testing-a-listener"></a>
### 测试监听器

要单独测试单个监听器而不为同一事件运行其他监听器，请将监听器和事件实例传递给`app.listener`。监听器正常解析其注入的服务，因此[交换测试替身](testing.md#swapping-services)和像[邮件假冒](mail.md#testing)这样的帮助器按预期工作：

```rust
use laravel::mail;
use laravel::testing::prelude::*;

use app::events::OrderPlaced;
use app::listeners::send_receipt;
use app::mail::OrderReceipt;

#[laravel::test]
async fn customers_get_a_receipt(app: Application) -> laravel::Result<()> {
    let mail = mail::fake();

    app.listener(
        send_receipt,
        OrderPlaced {
            order_id: 42,
            email: "taylor@example.com".into(),
            total: 2500,
        },
    )
    .await?;

    mail.assert_sent_where::<OrderReceipt>(|email| email.has_to("taylor@example.com"));

    Ok(())
}
```

`app.listener`返回监听器产生的任何错误。对于队列监听器，`app.listener`将其任务推入队列；因为测试使用`sync`队列连接，即使监听器指定自定义`connection`，任务也会在`app.listener`返回之前执行。

<a name="testing-queued-listeners"></a>
### 测试队列监听器

排队的监听器推送取消引用事件的`Queued<L>`任务。要验证调度事件是否已将监听器排队，请使用[队列测试替身](queues.md#faking-the-queue)：

```rust
use laravel::event::Queued;
use laravel::model::create;
use laravel::queue;
use laravel::testing::prelude::*;
use serde_json::json;

use app::listeners::send_receipt;
use app::models::User;

#[laravel::test]
async fn placing_an_order_queues_the_receipt(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@example.com",
        password: "password",
    })
    .await?;

    let queue = queue::fake();

    app.post("/orders")
        .acting_as(&user)
        .json(json!({ "total": 2500 }))
        .await
        .assert_created();

    queue.assert_pushed_where::<Queued<send_receipt>>(|job| {
        job.email == "taylor@example.com" && job.queue() == "emails"
    });

    Ok(())
}
```

因为`event::fake()`根本阻止监听器运行，所以当两者都处于活动状态时，没有任何内容到达队列。测试队列监听器时单独使用`queue::fake()`。

要测试单个任务尝试的行为（例如释放或失败），请直接使用[`app.job`](queues.md#testing-a-job)运行排队监听任务：

```rust
app.job(Queued::<send_receipt>::new(OrderPlaced {
    order_id: 42,
    email: "taylor@example.com".into(),
    total: 2500,
}))
.await
.assert_succeeded();
```
