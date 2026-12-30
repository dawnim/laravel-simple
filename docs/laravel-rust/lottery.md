# 概率抽选

- [简介](#introduction)
- [执行概率抽选](#drawing)
- [测试](#testing)

<a name="introduction"></a>
## 简介

有时，您希望代码仅在请求的一小部分上运行，例如为 100 个请求中的 1 个请求记录额外的诊断信息，或向 20 个请求中的 1 个访问者显示反馈调查。 `Lottery` 决定是否根据您指定的几率运行操作。 Laravel 在内部使用抽签来修剪每 100 个请求中的 2 个过期的[会话](session.md#the-database-session-table)。

<a name="drawing"></a>
## 执行概率抽选

定义`Lottery::odds(wins, out_of)`抽奖，调用`draw()`，中奖时返回`true`。您可以在应用程序中的任何位置进行绘制，例如在处理函数或中间件内。例如，此仪表板处理函数显示 20 次访问中有 1 次的调查：

```rust
use laravel::inertia::{self, Page, props};
use laravel::lottery::Lottery;

pub async fn show(user: User) -> Page {
    let survey = Lottery::odds(1, 20).draw();

    inertia::render("Dashboard", props! { user, survey })
}
```

每次调用`draw`都是一次新的抽奖，因此同一用户在某些访问中看到调查，而在其他访问中看不到。当每个用户都应该获得一次抽奖并保留其结果时，例如当您向 10 名用户中的 1 名用户推出一项新功能时，请改为在[功能开关](feature-flags.md#defining-features)内进行抽奖。 Laravel 存储每个用户的标志结果。

<a name="testing"></a>
## 测试

随机结果会使测试不稳定，因此您可以决定测试中每次抽签的结果。此测试使每次平局都获胜，因此仪表板总是要求反馈：

```rust
use laravel::lottery::Lottery;
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_dashboard_asks_for_feedback(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    Lottery::always_win();

    app.get("/dashboard")
        .acting_as(&user)
        .await
        .assert_inertia()
        .equals("survey", true);

    Ok(())
}
```

这些函数决定测试应用程序中的每次绘制，包括会话清理绘制和功能标志中的绘制：

```rust
// Every draw wins, whatever its odds...
Lottery::always_win();

// Every draw loses, whatever its odds...
Lottery::always_lose();

// The next draw wins, then one loses, then draws are random again...
Lottery::fix([true, false]);

// Draws are random again...
Lottery::determine_results_normally();
```

每个测试都使用独立的应用程序运行，因此在一个测试中调用`always_win`永远不会影响并行运行的测试中的绘制。

`Lottery::fix`按照应用程序中发生的顺序提供预定结果以进行绘制。在 HTTP 测试中，会话中间件会在处理函数运行之前进行绘制以进行清理，并且诸如[`ShareFeatures`](feature-flags.md#sharing-features-with-pages)之类的中间件也可能会进行绘制。要可靠地控制处理函数的绘制，请使用`always_win`或`always_lose`，或使用[`feature::fake`](feature-flags.md#testing)固定特定功能标志。
