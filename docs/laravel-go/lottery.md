# 概率抽选

- [简介](#introduction)
- [执行概率抽选](#drawing)
    - [会话清理赔率](#session-cleanup-odds)
- [测试](#testing)

<a name="introduction"></a>
## 简介

有些代码只需在部分请求中执行，例如每 100 次请求约有 1 次记录额外诊断信息，或每 20 位访客约有 1 位看到反馈问卷。概率抽选会根据指定概率决定是否执行操作。Laravel 自身就以 2% 的概率在请求期间清理过期的[会话](session.md#the-database-session-table)。

<a name="drawing"></a>
## 执行概率抽选

定义`lottery.Odds(wins, outOf)`抽奖，调用`Draw`，中奖时返回`true`。 `Draw`需要一个上下文，例如请求`r`，这样测试就可以决定抽签的结果。您可以在应用程序中的任何位置进行绘制，例如在处理函数或中间件内。例如，此仪表板处理函数显示 20 次访问中有 1 次的调查：

```go
package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/lottery"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{
		"survey": lottery.Odds(1, 20).Draw(r),
	})
}
```

每次调用`Draw`都是一次新的抽奖，因此同一用户在某些访问中看到调查，而在其他访问中看不到。当每个用户都应该获得一次抽奖并保留其结果时，例如当您向 10 名用户中的 1 名用户推出一项新功能时，请改为在[特征标志](feature-flags.md#defining-features)内进行抽奖。 Laravel 存储每个用户的标志结果。

<a name="session-cleanup-odds"></a>
### 会话清理赔率

默认赔率 100 中 2 适合大多数应用。如果您希望 Laravel 或多或少地清理过期会话，请在应用程序的[`configure`功能](configuration.md#changing-laravels-configuration)中的`bootstrap/app.go`中设置`cfg.Session.Lottery`：

```go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Session.Lottery = lottery.Odds(1, 50)
}
```

<a name="testing"></a>
## 测试

随机结果会使测试不稳定，因此您可以决定测试中每次抽签的结果。构建测试客户端时通过`laraveltest.Lottery`。此测试使每次平局都获胜，因此仪表板总是要求反馈：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/lottery"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardAsksForFeedback(t *testing.T) {
	client := tests.New(t, laraveltest.Lottery(lottery.AlwaysWin))
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Get("/dashboard").
		AssertInertia("Dashboard").
		AssertProp("survey", true)
}
```

`laraveltest.Lottery`采用以下结果之一，该结果决定测试应用程序中的每次平局，包括会话清理平局和功能标志中的平局：

```go
// Every draw wins, whatever its odds...
laraveltest.Lottery(lottery.AlwaysWin)

// Every draw loses, whatever its odds...
laraveltest.Lottery(lottery.AlwaysLose)

// The next draw wins, then one loses, then draws are random again...
laraveltest.Lottery(lottery.Fix(true, false))
```

每个测试都会构建自己的应用程序，因此将`AlwaysWin`传递给一个测试永远不会影响并行运行的测试中的绘制。

`lottery.Fix`按照应用程序中发生的顺序提供预定结果以进行绘制。在 HTTP 测试中，会话中间件可能会在处理函数运行之前绘制用于清理，并且`share`函数也可能绘制[与您的页面共享功能](feature-flags.md#sharing-features-with-pages)。为了可靠地控制处理函数的绘制，请使用`AlwaysWin`或`AlwaysLose`，或使用[`feature.Fake`](feature-flags.md#testing)来固定特定的功能标志。
