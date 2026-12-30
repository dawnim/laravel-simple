# 上下文

- [简介](#introduction)
- [添加到上下文](#adding-to-the-context)
    - [隐藏值](#hidden-values)
- [记住一次](#memoizing-with-once)
    - [键值](#keyed-values)
    - [一旦停业](#once-closures)
- [派生任务](#spawned-tasks)

<a name="introduction"></a>
## 简介

应用处理的每个请求和控制台命令都有独立的上下文。上下文是[Tokio 任务局部](https://docs.rs/tokio/latest/tokio/macro.task_local.html)值，其中保存应用实例以及当前请求或命令专属的数据。

在应用程序的深处，函数通常需要配置值、路由的 URL 或服务。您可以从任何函数调用诸如`laravel::config`、`laravel::url::route`和`laravel::resolve`之类的帮助程序，然后它们从上下文中读取所需的内容，而不是将应用程序传递给可能需要它的每个函数。

例如，应用程序中的任何函数都可以构建用户的个人资料 URL，而不将应用程序作为参数：

```rust
use crate::http::handlers::users;
use crate::models::User;

pub fn profile_url(user: &User) -> laravel::Result<String> {
    laravel::url::route(users::show, user.id)
}
```

队列任务[队列监听器](events.md#queued-listeners)和计划任务也各自在自己的上下文中运行，当它们采用`Application`参数时，您的[测试](testing.md#unit-and-application-tests)也是如此。

<a name="adding-to-the-context"></a>
## 添加到上下文

当您阅读日志时，您通常想知道线路来自哪个租户或用户。上下文可以为您保存这些值。上下文中写入的每个日志行都带有它们，因此您可以找到记录的租户请求的每一行。 [中间件](middleware.md)是添加它们的好地方：

```rust
use laravel::http::{Next, middleware};
use laravel::prelude::*;

#[middleware]
pub async fn identify_tenant(request: Request, next: Next) -> Response {
    // `acme.example.com` is the `acme` tenant...
    let tenant = request.host().split('.').next().unwrap_or_default().to_owned();

    laravel::context::add("tenant", tenant);

    next.run(request).await
}
```

再次添加键会替换其值。请求中稍后运行的任何代码都可以用`get`读回值，当键没有值时返回`None`：

```rust
use laravel::context;

let tenant: Option<String> = context::get("tenant");
```

您也可以用`context::has("tenant")`检查某个键，用`context::forget("tenant")`删除它。

当请求结束时，Laravel 会删除您添加到其上下文中的值。 [队列任务](queues.md)以调度它的代码的值开头，因此它的日志行带有与请求相同的租户。当任务失败时，会报告其错误以及这些值和任务添加的值。要查看日志文件中的值的外观（无论是纯文本还是 JSON），请查看日志记录指南的[添加上下文](logging.md#adding-context)部分。

<a name="hidden-values"></a>
### 隐藏值

对于只有您自己的代码需要的值，请使用`add_hidden`，这样可以将该值保留在日志之外。用`get_hidden`读回，用`forget_hidden`删除：

```rust
use laravel::context;

context::add_hidden("plan", "pro");

let plan: Option<String> = context::get_hidden("plan");
```

<a name="memoizing-with-once"></a>
## 记住一次

同一请求的多处代码可能需要相同的值，例如处理函数和共享的Inertia属性都要显示某项计数。给异步函数标记`#[laravel::once]`即可避免重复查询。函数体在每个请求中只执行一次，此后的调用得到首次结果的克隆。可以将这类函数放在任何模块中，例如放入`src/models/mod.rs`与模型相邻：

```rust
use crate::models::User;

#[laravel::once]
pub async fn user_count() -> laravel::Result<u64> {
    User::query().count().await
}
```

即使多个呼叫者同时询问，主体也会运行一次。只会记住当前请求的结果，因此下一个请求会再次运行主体。 `once`像任何其他结果一样记住错误，因此在下一个请求之前不会重试失败的查询。

每个调用者都会获得结果的克隆，因此该值必须实现`Clone`。如果没有，或者数据很大，例如由数千行构建的报表，则以`Arc`返回。然后每个调用者共享一个值，克隆`Arc`仅复制一个指针：

```rust
use std::sync::Arc;

use crate::reports::SalesReport;

#[laravel::once]
pub async fn sales_report() -> laravel::Result<Arc<SalesReport>> {
    Ok(Arc::new(SalesReport::build().await?))
}
```

<a name="keyed-values"></a>
### 键值

当函数接受参数时，`once`会记住每组参数的单独结果。在请求中调用两次`find_user(1)`查询数据库一次，而`find_user(2)`运行自己的查询并记住自己的结果：

```rust
use crate::models::User;

#[laravel::once]
pub async fn find_user(id: i64) -> laravel::Result<Option<User>> {
    User::find(id).await
}
```

参数必须是实现`Hash`的自有值，例如`i64`ID 或`String`。例如，传递`user.id`而不是整个`User`，传递`slug.to_owned()`而不是`&str`。

<a name="once-closures"></a>
### 一旦停业

要记住函数中间的值，请使用闭包调用`laravel::once`，或者使用键和接收它的闭包调用`laravel::once_for`：

```rust
use crate::models::User;

pub async fn find_user(id: i64) -> laravel::Result<Option<User>> {
    laravel::once_for(id, async |id| User::find(id).await).await
}
```

闭包无法捕获变量，因此将值所依赖的任何内容作为键传递。

<a name="spawned-tasks"></a>
## 派生任务

使用`tokio::spawn`生成的任务在没有上下文的情况下启动，因为任务本地值不会延续到新任务。其中的帮助程序会出现panic，并显示一条指定该帮助程序的消息：

```text
`laravel::url::to()` can only be used inside the application: while it handles a request or runs a command, in `Application::scope`, or in a task spawned with `laravel::task::spawn`
```

用[`laravel::task::spawn`](tasks.md#spawned-tasks)代替。它将当前上下文和跟踪范围携带到新任务中：

```rust
use laravel::task;

let handle = task::spawn(async { laravel::url::to("/users") });

let url = handle.await?;
```

该任务共享上下文，因此`once`仍然只计算每个值一次，并且任务的日志行包含您[添加了](#adding-to-the-context)的值。当您准备好一次运行更多工作时，[并发和任务指南](tasks.md)展示了如何一次运行多个操作，以及如何在后台运行工作而不让用户等待。
