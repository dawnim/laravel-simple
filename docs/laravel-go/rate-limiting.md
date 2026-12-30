# 限流

- [简介](#introduction)
    - [缓存配置](#cache-configuration)
- [路由限流](#throttling-routes)
    - [如何计算请求数](#how-requests-are-counted)
    - [组合多个限额](#several-limits)
    - [所有客户端共用限额](#one-limit-for-every-client)
    - [按请求设置限额](#choosing-a-limit-for-each-request)
    - [响应](#responses)
- [在业务代码中限流](#limiting-your-own-code)
    - [清除尝试次数](#clearing-attempts)
    - [按条件计数](#counting-only-some-attempts)
    - [在请求之外限流](#outside-a-request)
- [测试](#testing)

<a name="introduction"></a>
## 简介

限流允许你控制一段时间内某个操作最多可以执行多少次。例如，可以限制每个用户每分钟发布 60 条消息。超过限制后，Laravel 将拒绝后续请求并返回`429 Too Many Requests`响应。

速率限制还有助于保护您的应用程序免受暴力登录尝试的影响，防止大容量 API 客户端降低其他用户的应用程序速度，并使后台任务保持在它们调用的第三方 API 的配额范围内。

<a name="cache-configuration"></a>
### 缓存配置

Laravel 会在应用程序的默认[缓存存储](cache.md)中跟踪速率限制尝试。 `memory`、`database`、`redis`存储所有支持的速率限制。由于`memory`存储是单个进程的本地存储，并且在进程重新启动时重置，因此仅将其用于本地开发和测试。在生产中，使用`database`或`redis`存储，因此速率限制计数在部署后仍有效，并且每个应用程序服务器共享它们。 `discard` 存储后端根本不保留任何计数，因此对于`discard` 存储后端，Laravel 不会限制任何内容。

<a name="throttling-routes"></a>
## 路由限流

要限制客户端调用路由的频率，请在路由文件中的`middleware`包中附加一个节流中间件。例如，此路由允许每个客户端每分钟最多发布 60 条消息：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/messages"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/messages", messages.Store).
		Middleware(middleware.ThrottlePerMinute(60))
}
```

除了 `middleware.ThrottlePerMinute`，还可以使用 `middleware.ThrottlePerSecond`、`middleware.ThrottlePerHour`、`middleware.ThrottlePerDay`，或用 `middleware.ThrottlePer` 自定义时间段，例如 `middleware.ThrottlePer(100, 5*time.Minute)`。这些方法都返回 `middleware.Throttle`，可以继续链式配置。

限制不会在窗口结束时立即全部重置。相反，Laravel 使用[令牌桶](https://en.wikipedia.org/wiki/Token_bucket)算法：客户端可能会突然使用其全部配额，然后随着时间的推移稳定地获得尝试。由于每分钟 60 个请求的限制，在几秒钟内发送 60 个请求的客户端可能会在大约一秒后发出下一个请求，之后每秒还会发出一个请求。

因为`Throttle`是普通的[中间件](middleware.md)，所以也可以将其附加到路由组和中间件组中。要对 API 中的每个路由进行速率限制，请将限制附加到`bootstrap/app.go`中的`api`中间件组：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.API.Append(middleware.ThrottlePerMinute(60))
},
```

具有相同限制的路由共享每个客户端的计数。例如，向上面的`/messages`发送 60 个请求的客户端也用完了其在每分钟限制 60 个路由上的请求。要为路由提供自己的计数，请使用存储桶名称链接`WithBucket`：

```go
route.Post("/uploads", uploads.Store).
	Middleware(middleware.ThrottlePerMinute(60).WithBucket("uploads"))
```

路由嵌套在多个带有限流规则的分组中时，每条规则都会计入本次请求。要让某个路由免受分组限流影响，例如供监控服务轮询的健康检查接口，请在路由上调用 [`Without`](middleware.md#excluding-middleware)。

```go
route.Get("/status", status.Show).Without(middleware.Throttle{})
```

<a name="how-requests-are-counted"></a>
### 如何计算请求数

Laravel 按用户 ID 统计已登录用户的请求，同一用户的不同设备和 IP 地址共用额度。对于访客，Laravel 使用[可信代理](middleware.md#trusting-proxies)提供的客户端地址。每个 IPv4 地址单独计数，同一 `/64` 网段内的 IPv6 地址共用额度，在网段内更换地址不会重置计数。

Laravel 从会话或[请求守卫](authentication.md#stateless-authentication)中获取当前用户，例如通过 `apitokens.User` 守卫读取 API 令牌。请求守卫在 `auth.Via` 中完成登录，因此应将限流中间件放在 `auth.Via` 之后，避免将已登录用户计为访客。

```go
import "go.laravel.com/auth"

route.Middleware(auth.Via(apitokens.User), middleware.ThrottlePerMinute(60)).
	Get("/me", users.Me)
```

<a name="several-limits"></a>
### 组合多个限额

有时单个窗口是不够的。例如，导出路由可能允许每分钟突发 10 次导出，同时将总使用量限制为每天 100 次。将`WithLimits`与额外的`rate.Limit`值链接起来。仅当请求在每个限制内时才会到达处理函数：

```go
route.Prefix("/exports").
	Middleware(middleware.ThrottlePerMinute(10).WithLimits(rate.PerDay(100))).
	Group(func(route *routing.Router) {
		// ...
	})
```

<a name="one-limit-for-every-client"></a>
### 所有客户端共用限额

有些限制保护您的整个应用程序而不是每个用户，例如所有流量中每分钟总注册数的上限。链`Globally`在每个客户端之间共享一个计数，并为节流器指定一个带有`WithBucket`的存储桶名称，这样它的计数就不会与其他全局节流器冲突：

```go
route.Post("/signups", signups.Store).
	Middleware(middleware.ThrottlePerMinute(1000).WithBucket("signups").Globally())
```

<a name="choosing-a-limit-for-each-request"></a>
### 按请求设置限额

如果限额取决于调用者，例如付费套餐提供更高的 API 配额，可以编写[中间件](middleware.md#defining-middleware)，为每个请求创建 `Throttle` 并调用其 `Handle` 方法。

假设每个 `models.User` 都属于一个 `models.Team`，团队套餐决定 `APIRequestsPerMinute` 的值。以下中间件通过 `WithKey` 让已登录用户所在团队的所有成员共用额度，并为访客设置更低的限额。

```go
package teams

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ThrottleAPI limits each team's API requests to its plan's limit.
type ThrottleAPI struct{}

func (ThrottleAPI) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) {
		return middleware.ThrottlePerMinute(10).Handle(r, next)
	}

	user := r.User[models.User]()

	team, err := model.Find[models.Team](r, user.TeamID)
	if err != nil {
		return web.Fail(err)
	}

	return middleware.ThrottlePerMinute(team.APIRequestsPerMinute).
		WithKey(fmt.Sprintf("team:%d", team.ID)).
		Handle(r, next)
}
```

`WithBucket` 指定需要计数的功能或路由组。`WithKey` 用自定义键代替默认的用户或客户端网段，决定哪些请求共用计数。`Globally` 则让所有客户端共用计数。组合使用 `WithBucket` 和 `WithKey`，可以在同一键下按功能分别计数。指定桶后，计数的名称不再包含限额，因此更改套餐限额不会重置团队已用的额度。

然后将`teams.ThrottleAPI`附加到`routes/web.go`中的路由或路由组中：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/projects"
	"app/teams"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/api").
		Middleware(teams.ThrottleAPI{}).
		Group(func(route *routing.Router) {
			route.Get("/projects", projects.Index)
			route.Post("/projects", projects.Store)
		})
}
```

<a name="responses"></a>
### 响应

Laravel 向来自受限路由的每个响应添加两个标头，给出路由的限制和客户端留下的尝试：

```text
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 42
```

超出限制的请求永远不会到达您的处理函数。相反，Laravel 使用`429 Too Many Requests`和`Retry-After`标头进行响应，该标头给出了客户端在重试之前应等待的秒数。

因为`429`响应来自`*rate.TooManyAttemptsError`[错误](errors.md)，Laravel 会为需要 JSON 的请求呈现 JSON，否则会呈现错误页面。要呈现自己的响应，例如显示剩余等待时间的 Inertia 页面，请检查`bootstrap/app.go`中`Errors`选项的`Render`功能中是否有错误。 Laravel 仍将速率限制标头添加到您的响应中：

```go
import (
	"errors"
	"math"

	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

Errors: web.Errors{
	Render: func(r *web.Request, err error) *web.Response {
		tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err)
		if !ok || r.ExpectsJSON() {
			return nil
		}

		seconds := max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)

		return inertia.Render("Errors/TooManyAttempts", inertia.Props{"seconds": seconds}).
			WithStatus(429)
	},
},
```

<a name="limiting-your-own-code"></a>
## 在业务代码中限流

有时只需限制某个操作，例如在处理器中限制每位用户每分钟发送 5 条消息，或在后台任务中限制对第三方 API 的调用次数。此时可以直接调用 `rate` 包中的函数。第一个参数传入上下文，在处理器中即请求本身。第二个参数用字符串标识限流对象，例如 `messages:` 加用户 ID。

`rate.Attempt`记录一次尝试并检查是否在限制范围内。当尝试被允许时，它返回剩下的`rate.Quota`，当尝试被限制时，它返回`*rate.TooManyAttemptsError`。在处理函数中，将错误传递给`web.Fail`，并且受限制的调用将获得与`Throttle`发送的相同的`429`响应。此处理函数在需要登录用户的路由上允许每个用户每分钟发送 5 条消息：

```go
package messages

import (
	"fmt"

	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if _, err := rate.Attempt(r, fmt.Sprintf("messages:%d", user.ID), rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	// Send the message...

	return web.Back()
}
```

要针对同一操作强制执行多个窗口（例如路由中间件上的`WithLimits`），请在第一个窗口之后传递额外的限制。仅当在每个限制内时才允许尝试。为每个限制指定不同的范围，因为键为每个范围保留一个计数：

```go
_, err := rate.Attempt(r, fmt.Sprintf("messages:%d", user.ID), rate.PerMinute(5), rate.PerDay(100))
```

<a name="clearing-attempts"></a>
### 清除尝试次数

有些操作成功后，需要重置客户端的限流计数。例如，Laravel 会[限制登录尝试次数](authentication.md#throttling-login-attempts)，并在密码匹配时清除计数。要重置自己的计数，可以在操作成功后将相同的键传给 `rate.Clear`。

```go
if err := rate.Clear(r, fmt.Sprintf("invitations:%d", user.ID)); err != nil {
	return web.Fail(err)
}
```

<a name="counting-only-some-attempts"></a>
### 按条件计数

有时只想统计失败次数，且成功操作也不能清除之前的失败记录。例如兑换优惠码时，有效的优惠码既不应消耗额度，也不应重置失败次数。可以先调用 `rate.Check` 检查剩余额度，仅在尝试失败时调用 `rate.Hit` 计数。

下面的处理器允许每位用户每小时输入 5 次无效优惠码。

```go
package coupons

import (
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RedeemCoupon struct {
	Code string `json:"code"`
}

func (f *RedeemCoupon) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(64)),
	)
}

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()

	form, err := r.Validate[RedeemCoupon]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerHour(5)
	key := fmt.Sprintf("coupon-failures:%d", user.ID)

	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}

	coupon, err := model.Query[models.Coupon]().
		WhereEq("code", form.Code).
		First(r)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		if hitErr := rate.Hit(r, key, limit); hitErr != nil {
			return web.Fail(hitErr)
		}

		return web.Invalid("code", "That coupon code is invalid.")
	}
	if err != nil {
		return web.Fail(err)
	}

	// Apply coupon...

	return web.Back()
}
```

<a name="outside-a-request"></a>
### 在请求之外限流

在[队列任务](queues.md)内，从`Handle`返回`*rate.TooManyAttemptsError`会将任务放回到队列中，直到速率限制允许其运行，而不是使任务失败。例如，无论有多少工作人员运行该任务，该任务都保持在邮件提供商每秒发送 14 次的限制内：

```go
package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/rate"
)

type SendNewsletter struct {
	UserID int64
}

func (SendNewsletter) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour}
}

func (j SendNewsletter) Handle(ctx context.Context) error {
	if _, err := rate.Attempt(ctx, "newsletter", rate.PerSecond(14)); err != nil {
		return err
	}

	// Send the newsletter...

	return nil
}
```

因为限速任务在运行前可能会被释放多次，所以给该任务一个`RetryFor`而不是固定的尝试次数。如果下一次可用的尝试超出了任务的`RetryFor`，则工作人员会立即使任务失败并返回`*rate.TooManyAttemptsError`，而不是让它等待。为了在允许发布的同时限制真正的故障，请按照[限制误差](queues.md#limiting-errors)中的描述设置`MaxErrors`。

如果希望任务触发限流时执行自定义操作，例如放弃本次简报发送，可以用 `errors.AsType` 检查错误。在此处返回 `nil`，任务即可结束，且不会发送任何内容。

```go
_, err := rate.Attempt(ctx, "newsletter", rate.PerSecond(14))
if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
	return nil
}
if err != nil {
	return err
}

// Send the newsletter...
```

<a name="testing"></a>
## 测试

每个测试都会使用空的`memory`缓存构建自己的应用程序，因此速率限制计数不会在测试之间泄漏。为了验证限制随着时间的推移而恢复，[及时向前旅行](testing.md#time-travel)而不是睡觉：

```go
package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

func TestMessagesAreThrottled(t *testing.T) {
	client := tests.New(t)

	for range 60 {
		client.PostJSON("/api/messages", map[string]any{"body": "Hello"}).AssertOK()
	}

	client.PostJSON("/api/messages", map[string]any{"body": "Hello"}).
		AssertTooManyRequests().
		AssertHeader("X-RateLimit-Remaining", "0")

	client.Travel(2 * time.Minute)

	client.PostJSON("/api/messages", map[string]any{"body": "Hello"}).AssertOK()
}
```

测试请求默认来自`192.0.2.1`。使用`WithIP`模拟多个访客客户端，或使用`ActingAs`测试每个用户的限制：

```go
client.WithIP("203.0.113.7").PostJSON("/api/messages", map[string]any{"body": "Hello"}).AssertOK()

client.ActingAs(&user).PostJSON("/api/messages", map[string]any{"body": "Hello"}).AssertOK()
```
