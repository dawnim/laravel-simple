# 限流

- [简介](#introduction)
    - [缓存配置](#cache-configuration)
- [节流路由](#throttling-routes)
    - [如何计算请求数](#how-requests-are-counted)
    - [几个限制](#several-limits)
    - [每个客户都有一个限额](#one-limit-for-every-client)
    - [为每个请求选择限制](#choosing-a-limit-for-each-request)
    - [响应](#responses)
- [限制你自己的代码](#limiting-your-own-code)
    - [只计算一些尝试](#counting-only-some-attempts)
    - [请求之外](#outside-a-request)
- [测试](#testing)

<a name="introduction"></a>
## 简介

速率限制可让您限制在给定时间窗口内发生操作的频率。例如，您可能允许每个用户每分钟发布 60 条消息。一旦用户超过该限制，Laravel 将拒绝后续请求并返回`429 Too Many Requests`响应。

速率限制还有助于保护您的应用程序免受暴力登录尝试的影响，防止大容量 API 客户端降低其他用户的性能，并将后台任务保持在第三方 API 配额内。

<a name="cache-configuration"></a>
### 缓存配置

Laravel 在默认的[缓存存储](cache.md)中跟踪速率限制尝试。内存、数据库、Redis存储都支持限速。由于内存存储位于单个进程的本地，并且在重新启动时重置，因此仅将其用于本地开发和测试。在生产中，使用数据库或 Redis 存储，以便速率限制计数器在部署中持续存在，并在所有应用程序服务器之间共享。

<a name="throttling-routes"></a>
## 节流路由

要限制客户端访问路由的频率，请在路由文件中附加`Throttle`中间件。例如，此路由每分钟允许来自每个客户端的最多 60 条消息：

```rust
use laravel::http::middleware::Throttle;

pub fn routes(route: &mut Router) {
    route
        .post("/messages", messages::store)
        .middleware(Throttle::per_minute(60));
}
```

除了`per_minute`之外，`Throttle`还提供`per_second`、`per_hour`、`per_day`和`per`以及自定义跨度，例如`Throttle::per(100, 5.minutes())`。你也可以从[`Limit`](#limiting-your-own-code)和`Throttle::new(limit)`构造出`Throttle`。

限制不会在窗口结束时立即全部重置。相反，Laravel 使用[令牌桶](https://en.wikipedia.org/wiki/Token_bucket)算法：客户端可以立即突破其配额，然后随着时间的推移稳定地恢复容量。由于每分钟 60 个请求的限制，在几秒钟内发送 60 个请求的客户端可以在大约一秒后发出下一个请求，之后每秒再发送一个请求。

因为`Throttle`是标准的[中间件](middleware.md)，所以可以将其应用于路由组或中间件栈。要对 API 中的每个路由进行速率限制，请将限制附加到`src/app.rs`中的`api`中间件组：

```rust
.with_middleware(|middleware, _| {
    middleware.api(|api| {
        api.append(Throttle::per_minute(60));
    });
})
```

配置了相同限制的路由为每个客户端共享一个计数器。例如，向上述`/messages`发送 60 个请求的客户端也耗尽了在`per_minute(60)`处限制的任何其他路由上的配额。要将路由隔离在其自己的计数器下，请为节流器指定一个存储桶名称：

```rust
route
    .post("/uploads", uploads::store)
    .middleware(Throttle::per_minute(60).bucket("uploads"));
```

如果一条路由位于多个组内，每个组都定义一个限制，则每个限制都会评估该请求。要从继承的限制中排除路由，例如监控服务轮询的健康检查端点，请使用[`without_middleware`](middleware.md#excluding-middleware)：

```rust
route.get("/status", status::show).without_middleware::<Throttle>();
```

<a name="how-requests-are-counted"></a>
### 如何计算请求数

节流阀为每个客户端跟踪一个单独的计数器。对于经过身份验证的用户，Laravel 通过用户 ID 键入计数器，以便他们的所有请求在设备和 IP 地址之间共享一个限制。对于客人，Laravel 通过由您的[可信代理](middleware.md#trusting-proxies)解析的 IP 地址来输入计数器。

Laravel 从会话或从[请求认证守卫](authentication.md#request-guards)（例如`ApiTokens`守卫）解析经过身份验证的用户。由于请求防护在`Authenticate::via`内进行身份验证，因此请在其后附加`Throttle`，以便节流阀可以识别用户而不是回退到其 IP 地址：

```rust
use laravel::auth::Authenticate;

route
    .get("/api/me", users::me)
    .middleware(Authenticate::via::<ApiTokens>())
    .middleware(Throttle::per_minute(60));
```

<a name="several-limits"></a>
### 几个限制

有时单个窗口是不够的。例如，导出路由可能允许每分钟 10 次导出，同时将总使用量限制为每天 100 次。用`and`连锁附加限制；仅当满足每个限制时才允许请求：

```rust
use laravel::http::middleware::Throttle;
use laravel::rate_limit::Limit;

route
    .prefix("/exports")
    .middleware(Throttle::per_minute(10).and(Limit::per_day(100)))
    .group(|route| {
        // ...
    });
```

<a name="one-limit-for-every-client"></a>
### 每个客户都有一个限额

有些限制会全局保护您的应用程序，而不是每个用户，例如限制所有流量中每分钟的注册总数。调用`global`在每个客户端之间共享一个计数器，并分配一个存储桶名称，这样它就不会与其他全局限制发生冲突：

```rust
route
    .post("/signups", signups::store)
    .middleware(Throttle::per_minute(1_000).bucket("signups").global());
```

<a name="choosing-a-limit-for-each-request"></a>
### 为每个请求选择限制

若限额取决于调用方（例如付费方案享有更高的 API 配额），请编写[`#[middleware]`函数](middleware.md#defining-middleware)，动态构造`Throttle`，再调用其`handle`方法。

例如，假设每个`User`都是计划设置`api_requests_per_minute`的`Team`的成员。此中间件调用`by`在登录用户团队的所有成员之间共享每个团队的限制，并为来宾回退到较低的每个 IP 限制：

```rust
use laravel::auth::Auth;
use laravel::http::middleware::Throttle;
use laravel::http::{Middleware, Next, middleware};
use laravel::prelude::*;

use crate::models::{Team, User};

#[middleware]
pub async fn throttle_api(
    auth: Auth<User>,
    request: Request,
    next: Next,
) -> laravel::Result<Response> {
    match auth.user().await? {
        Some(user) => {
            let team = Team::find_or_fail(user.team_id).await?;

            Throttle::per_minute(team.api_requests_per_minute)
                .by(format!("team:{}", team.id))
                .handle(request, next)
                .await
        }
        None => {
            Throttle::per_minute(10)
                .handle(request, next)
                .await
        }
    }
}
```

`bucket`指定要计数的功能或一组路由，`by`选择计数器跟踪谁来代替经过身份验证的用户或 IP 地址，`global`在所有客户端之间共享一个计数器。您可以组合`bucket`和`by`，为同一键的每个功能保留单独的计数器，或者在计划限制发生变化时保留团队的使用。

然后将`throttle_api`附加到您的路由或路由组中：

```rust
use laravel::routing::Router;

use crate::http::middleware::throttle_api;
use crate::http::handlers::projects;

pub fn routes(route: &mut Router) {
    route
        .prefix("/api")
        .middleware(throttle_api)
        .group(|route| {
            route.get("/projects", projects::index);
            route.post("/projects", projects::store);
        });
}
```

<a name="responses"></a>
### 响应

Laravel 在来自受限路由的每个响应上包含两个标头，指示配置的限制和剩余尝试：

```text
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 42
```

超出限制的请求永远不会到达您的处理函数。相反，Laravel 返回一个`429 Too Many Requests`响应，并带有一个`Retry-After`标头，指示客户端在重试之前应该等待多少秒。

因为`429`响应是由`TooManyAttempts`[错误](errors.md)产生的，Laravel 为 API 请求呈现 JSON，为浏览器请求呈现错误页面。要渲染自定义响应，例如显示剩余等待时间的Inertia页面，请在`src/app.rs`中注册`TooManyAttempts`的渲染器。 Laravel 仍然自动附加速率限制标头：

```rust
use laravel::inertia::props;
use laravel::rate_limit::TooManyAttempts;

.with_errors(|errors, _| {
    errors.render(|error: &TooManyAttempts, request, status| {
        let seconds = error.retry_after().as_secs().max(1);

        Some(
            request
                .inertia()?
                .render("Errors/TooManyAttempts", props! { seconds => seconds })
                .with_status(status),
        )
    });
})
```

<a name="limiting-your-own-code"></a>
## 限制你自己的代码

并非每个速率限制都属于整个路由。您可以限制用户在更广泛的处理函数中每分钟发送 5 条消息，或者限制从后台任务对第三方 API 的调用。对于这些情况，直接调用`laravel::rate_limit`中的函数即可。每个函数都接受一个键字符串来标识您所限制的内容，例如`messages:`后跟用户 ID。由于每个键跟踪一个计数器，因此如果您想针对同一操作强制执行多个窗口，请使用不同的键。

`attempt`记录一次尝试并检查是否在限制范围内。它返回一个嵌套结果：外部`Result`报告缓存错误，而内部`Result`在允许时返回`Ok(Quota)`，在限制时返回`Err(TooManyAttempts)`。在处理函数中，`??`将两者解包，因此受限制的调用会产生与`Throttle`相同的`429`响应：

```rust
use laravel::prelude::*;
use laravel::rate_limit::{self, Limit};

pub async fn store(user: Authenticated<User>) -> laravel::Result<Redirect> {
    rate_limit::attempt(&format!("messages:{}", user.id), Limit::per_minute(5)).await??;

    // Send the message...

    Ok(Redirect::back())
}
```

<a name="counting-only-some-attempts"></a>
### 只计算一些尝试

有时，只有失败的尝试才应计入限制。例如，在登录表单上，您希望限制重复的错误密码，而不计算成功的登录次数。调用`check`验证剩余容量而不增加计数器，仅在尝试失败时调用`hit`，成功后调用`clear`重置计数器。

此登录处理函数允许每个电子邮件地址和 IP 地址每分钟 5 次失败尝试，并在用户登录后清除计数器：

```rust
use laravel::auth::Auth;
use laravel::hash::Password;
use laravel::prelude::*;
use laravel::rate_limit::{self, Limit};
use laravel::validation::ValidRequest;

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[validate(required, email)]
    email: String,
    #[validate(required)]
    password: Password,
}

pub async fn login(auth: Auth<User>, login: ValidRequest<Login>) -> laravel::Result<Redirect> {
    let limit = Limit::per_minute(5);

    let key = format!("login:{}|{}", login.email.to_lowercase(), login.request().ip());

    rate_limit::check(&key, limit).await??;

    if let Err(error) = auth.attempt(&login.email, &login.password).await {
        rate_limit::hit(&key, limit).await?;
        return Err(error);
    }

    rate_limit::clear(&key).await?;

    Ok(Redirect::intended(dashboard::show, ()))
}
```

处理函数提取[`ValidRequest`](validation.md#reading-the-request-with-the-input)而不是`Valid`，因此它可以访问经过验证的`Login`字段和基础请求上的客户端 IP 地址。

<a name="outside-a-request"></a>
### 请求之外

在[队列任务](queues.md)内，用`??`传播`TooManyAttempts`会自动将任务释放回队列，直到速率限制允许其运行而不是使任务失败。例如，此任务保持在邮件提供商每秒发送 14 次的限制内：

```rust
use laravel::prelude::*;
use laravel::queue::{Queueable, job};
use laravel::rate_limit::{self, Limit};

#[derive(Queueable)]
pub struct SendNewsletter {
    pub user_id: i64,
}

#[job(retry_for = 1.hours())]
impl SendNewsletter {
    async fn handle(self) -> laravel::Result<()> {
        rate_limit::attempt("newsletter", Limit::per_second(14)).await??;

        // Send the newsletter...

        Ok(())
    }
}
```

由于限速任务在运行前可能会被释放多次，因此请配置`retry_for`而不是固定的`tries`计数。如果下一个可用的槽位超出了任务的`retry_for`窗口，Laravel 会立即使任务失败并返回`TooManyAttempts`，而不是让它等待。为了在允许发布的同时限制真正的故障，请按照[限制误差](queues.md#limiting-errors)中的描述配置`max_errors`。

如果您希望在任务达到速率限制时自定义行为（例如删除它），请匹配内部结果而不是使用`??`：

```rust
use laravel::queue::Attempt;

async fn handle(self, attempt: &Attempt) -> laravel::Result<()> {
    match rate_limit::attempt("newsletter", Limit::per_second(14)).await? {
        Ok(_) => {
            // Send the newsletter...
        }
        Err(_) => attempt.delete(),
    }

    Ok(())
}
```

<a name="testing"></a>
## 测试

每个测试都使用独立的应用程序和内存缓存运行，因此速率限制计数器在测试之间绝不会泄漏。为了验证限制随着时间的推移而恢复，[及时向前旅行](testing.md#time-travel)而不是睡眠：

```rust
use laravel::rate_limit::TooManyAttempts;
use laravel::testing::prelude::*;

#[laravel::test]
async fn messages_are_throttled(app: Application) {
    for _ in 0..60 {
        app.post("/messages").await.assert_ok();
    }

    app.post("/messages")
        .await
        .assert_status(429)
        .assert_header("x-ratelimit-remaining", "0")
        .assert_error::<TooManyAttempts>();

    app.travel(2.minutes());

    app.post("/messages").await.assert_ok();
}
```

测试请求默认源自`127.0.0.1`。使用`with_ip`模拟多个访客客户端，或使用`acting_as`测试每个用户的限制：

```rust
app.post("/messages").with_ip([203, 0, 113, 7]).await.assert_ok();

app.post("/messages").acting_as(&user).await.assert_ok();
```
