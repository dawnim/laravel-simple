# 中间件

- [简介](#introduction)
- [定义中间件](#defining-middleware)
    - [中间件和响应](#middleware-and-responses)
- [注册中间件](#registering-middleware)
    - [全局中间件](#global-middleware)
    - [将中间件分配给路由](#assigning-middleware-to-routes)
    - [中间件组](#middleware-groups)
    - [排除中间件](#excluding-middleware)
    - [排序](#ordering)
- [带设置的中间件](#middleware-with-settings)
- [Laravel 的默认中间件](#laravels-default-middleware)
    - [自定义默认值](#customizing-the-defaults)
    - [信任代理](#trusting-proxies)
    - [信任主机](#trusting-hosts)
    - [安全标头](#security-headers)
- [速率限制](#rate-limiting)
- [缓存标头](#cache-headers)
- [标准中间件](#standard-middleware)

<a name="introduction"></a>
## 简介

中间件用于检查和过滤进入应用的 HTTP 请求。例如，Laravel 内置的认证中间件会检查用户是否已登录。未登录时，它将用户重定向到登录页；已登录时，请求继续交给处理函数。

您可以为除身份验证之外的各种任务编写自己的中间件。例如，一个中间件可能会检查用户是否有付费订阅，而另一个中间件可能会向每个响应添加标头。 Laravel 包含几个自己的中间件，例如启动会话并保护表单免受跨站点请求伪造的中间件。您自己的中间件通常位于其所属功能的包中，例如检查订阅的中间件的`billing`包。

Laravel 还限制每个请求的正文的大小以及每个请求可能花费的时间。您可以在路由上设置这些限制，而不是使用中间件。要了解更多信息，请查看路由指南的[请求限制](routing.md#request-limits)和[超时](routing.md#timeouts)部分。

<a name="defining-middleware"></a>
## 定义中间件

中间件是具有`Handle`方法的类型。 `Handle`接收请求，`next`是一个将请求传递给应用程序其余部分的函数，并返回响应。因为每个中间件都存在于其功能包中，所以使用它的路由读起来很好，如`billing.Subscribed{}`中所示。例如，此中间件将未订阅的用户发送到定价页面：

```go
package billing

import (
	"go.laravel.com/web"

	"app/models"
	"app/store"
)

// Subscribed sends users without an active subscription to the pricing page.
type Subscribed struct{}

func (Subscribed) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()

	subscribed, err := store.HasSubscription(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !subscribed {
		return web.Redirect("/pricing")
	}

	return next(r)
}
```

如果用户没有订阅，中间件会进行重定向应答，并且不会调用`next`，因此处理函数不会运行。如果查找失败，`web.Fail(err)`会将错误转换为[错误响应](errors.md)，就像在处理函数中一样。否则，`next(r)`将请求更深入地传递到您的应用程序中，并且中间件返回返回的响应。

中间件从`r`读取它需要的内容，就像处理函数一样：标头和输入、带有`r.PathValue`的路由参数、带有`r.User`的登录用户以及带有`services.From(r)`的应用程序的[服务](services.md)。请记住，`Subscribed`读取登录用户，因此它必须在`auth.Authenticate`后面的路由上运行。要将值传递给处理函数（例如子域名命名的帐户），请将该值放入请求的上下文中。要了解如何操作，请查看上下文指南的[添加自定义值](context.md#adding-values-of-your-own)部分。

> [!NOTE]
> 这个示例只读取用户。调用`r.Bind`等方法读取输入时会消耗请求体，而全局中间件此时还拿不到路由配置的请求大小限制。安全读取和转换输入的方法见请求指南的[中间件输入](requests.md#input-in-middleware)。

有些中间件足够短，以至于它们自己的类型会很混乱。你可以把这样的中间件写成一个函数，然后用`web.MiddlewareFunc`进行转换。例如，此中间件要求搜索引擎不要索引预览页面：

```go
func noIndex(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("X-Robots-Tag", "noindex")
}

route.Get("/preview", preview.Show).Middleware(web.MiddlewareFunc(noIndex))
```

<a name="middleware-and-responses"></a>
### 中间件和响应

一些中间件在处理函数之后完成工作，例如为每个响应添加标头。 `next`之前的代码在处理函数之前运行，一旦响应准备好，它之后的代码就会运行。例如，该中间件测量请求花费了多长时间，并向响应添加`Server-Timing`标头：

```go
package metrics

import (
	"fmt"
	"time"

	"go.laravel.com/web"
)

// Timing reports how long the application took in the Server-Timing header.
type Timing struct{}

func (Timing) Handle(r *web.Request, next web.Next) *web.Response {
	start := time.Now()

	res := next(r)
	res.Header.Set("Server-Timing", fmt.Sprintf("app;dur=%d", time.Since(start).Milliseconds()))

	return res
}
```

`next`始终返回响应，即使处理函数失败。此时，Laravel 已经将处理函数的错误转换为错误页面，因此您的中间件会在`res.Status`中看到诸如`404`或`500`之类的状态，并且它添加的标头也会到达错误页面。

需要替换响应体并保留状态码及 `Retry-After`、`Set-Cookie` 等响应头时，请调用 `WithBody`。它会移除旧响应体对应的 `Content-Length`、`Content-Type` 和 `ETag` 等响应头，并应用新响应体的响应头。

```go
func wrapNotFound(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Status != http.StatusNotFound {
		return res
	}

	return res.WithBody(web.JSON(map[string]any{"error": "Not found"})).
		WithHeader("Content-Type", "application/problem+json")
}
```

在中间件中，可以调用 `res.Cause()` 检查或重新格式化 Laravel 错误处理器生成的响应。自定义错误响应的方式详见[错误处理指南](errors.md#formatting-json-error-responses)。

如果某些操作需要在响应发送后执行，例如删除临时文件，可通过 `r.AfterResponse` 注册函数。详见上下文指南的[响应后运行工作](context.md#running-work-after-the-response)。

<a name="registering-middleware"></a>
## 注册中间件

<a name="global-middleware"></a>
### 全局中间件

要对应用程序的每个 HTTP 请求运行中间件，例如上面的`metrics.Timing`中间件，请将其附加到全局中间件。使用`bootstrap/app.go`中的`Middleware`选项，其函数接收Laravel默认的中间件：

```go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/metrics"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...

		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(metrics.Timing{})
		},
	}
}
```

`Append`将中间件添加到全局中间件的末尾，最靠近处理函数，`Prepend`将其添加到开头。该函数的第二个参数是您应用程序的[配置](configuration.md)，因此您只能在某些环境中添加中间件。例如，这仅在调试模式打开时添加计时标头：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	if cfg.App.Debug {
		m.Global.Append(metrics.Timing{})
	}
},
```

<a name="assigning-middleware-to-routes"></a>
### 将中间件分配给路由

大多数中间件属于某些路由而不是所有路由。要将中间件分配给单个路由，请将`Middleware`链接到路由文件中的路由定义上：

```go
import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/profile"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/profile", profile.Show).Middleware(auth.Authenticate{})
}
```

要将一个中间件分配到多个路由，请在路由器上拨打`Middleware`。它返回一个[路由组](routing.md#route-groups)，其路由都运行中间件：

```go
account := route.Middleware(auth.Authenticate{})

account.Get("/profile", profile.Show)
account.Get("/invoices", invoices.Index)
```

要一次分配多个中间件，请将它们全部传递给`Middleware`。 Laravel 按照您列出的顺序运行它们，因此在本示例中，`auth.Authenticate` 确保用户在`auth.RequireVerifiedEmail` 检查他们的电子邮件地址之前登录：

```go
route.Get("/billing", subscriptions.Edit).Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{})
```

<a name="middleware-groups"></a>
### 中间件组

当多个路由共享同一组中间件时，例如需要登录、经过验证的订阅者的报告，您可以将中间件捆绑到您自己的函数中。像这样的团体不需要注册。从函数返回列表，并将其传递给`Middleware`：

```go
func subscribers() []web.Middleware {
	return []web.Middleware{auth.Authenticate{}, auth.RequireVerifiedEmail{}, billing.Subscribed{}}
}

route.Prefix("/reports").Middleware(subscribers()...).Group(func(route *routing.Router) {
	// ...
})
```

Laravel 也有自己的两个中间件组，每个[路由文件](routing.md#the-default-route-files)一个。 `routes/web.go`中的路由在`web`组内运行，`routes/api.go`中的路由在`api`组内运行。要将中间件添加到任一组中，请将其附加到`bootstrap/app.go`的`Middleware`选项中。在这里，每个网页都会获取计时标头，每个 API 请求都必须携带一个 API 密钥，由您自己的`apikeys.Required`中间件检查：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(metrics.Timing{})
	m.API.Append(apikeys.Required{})
},
```

<a name="excluding-middleware"></a>
### 排除中间件

有时，路由不应该运行其组的中间件之一。例如，订阅已失效的用户仍需要访问计费页面来续订。将`Without`链接到该路由上：

```go
account := route.Middleware(auth.Authenticate{}, billing.Subscribed{})

account.Get("/invoices", invoices.Index)
account.Get("/billing", subscriptions.Edit).Without(billing.Subscribed{})
```

`Without`还会从`web`和`api`组中删除中间件。例如，Stripe 无法通过其 webhook 请求发送 CSRF 令牌，因此您的 webhook 路由需要跳过`web`组的[跨站请求伪造保护](csrf.md#excluding-uris-from-protection)。如果多个路由需要相同的例外，例如您的所有 webhook，请改为在路由器上调用`Without`。您在路由器上注册的每个路由返回的都会跳过中间件：

```go
import "go.laravel.com/middleware"

hooks := route.Prefix("/webhooks").Without(middleware.ValidateCSRFToken{})

hooks.Post("/stripe", webhooks.Stripe)
hooks.Post("/github", webhooks.GitHub)
```

`Without`按类型匹配中间件，因此`Without(billing.Plan{})`排除[`billing.Plan`](#middleware-with-settings)，无论其`Name`是什么。要排除您编写为函数的中间件，请再次转换相同的函数，如`Without(web.MiddlewareFunc(noIndex))`。

`Without`不能排除全局中间件，因为全局中间件在 Laravel 匹配路由之前运行。要更改全局中间件，[更换或移除](#customizing-the-defaults)它。

<a name="ordering"></a>
### 排序

当请求到达路由时，其中间件按以下顺序运行：

1. 全局中间件，根据每个请求运行。
2. `web`或`api`中间件组，取决于路由是在`routes/web.go`还是`routes/api.go`中定义。 [裸露路由](routing.md#the-default-route-files)跳过此步骤。
3. 您分配给包含该路由的[路由组](routing.md#route-groups)的任何中间件。当组嵌套时，外部组的中间件先于内部组的中间件运行。
4. 任何直接附加到路由定义的中间件，例如`route.Get(...).Middleware(auth.Authenticate{})`。

在每个步骤中，中间件按照您添加它们的顺序运行。在出去时，他们会看到相反顺序的响应。

全局中间件在 Laravel 匹配路由之前运行，因此它们也会针对不匹配路由的请求运行。它们还在`web`组启动会话之前运行，因此它们无法读取[当前路由](routing.md#accessing-the-current-route)、会话或登录用户。需要其中任何一个的中间件都属于您的路由或`web`组。您的路由上的中间件始终在`StartSession`和`auth.Session`之后运行。如果将中间件附加到`web`组，请将其附加到`bootstrap/app.go`中添加`auth.Session`的行之后。

要检查路由上的顺序，请列出它们及其中间件。每个路由的中间件按照它们运行的顺序出现在其处理函数下，没有全局中间件：

```shell
laravel route:list --middleware
```

<a name="middleware-with-settings"></a>
## 带设置的中间件

某些中间件需要来自使用它们的路由的值，例如用户必须查看页面的计划。将这些设置保存在中间件的字段中。例如，此中间件会回答`403`，除非登录用户的计划是其`Name`字段中的计划：

```go
package billing

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/store"
)

// Plan forbids users whose plan isn't Name.
type Plan struct {
	Name string
}

func (m Plan) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()

	plan, err := store.PlanOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if plan != m.Name {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
```

要在路由上使用`Plan`，请将其`Name`设置为该路由所需的计划，例如`billing.Plan{Name: "team"}`。 `Plan`读取登录用户，所以将其列在`auth.Authenticate`之后。在此示例中，团队计划上的用户可以看到团队的成员，但只有企业计划上的用户可以看到其审核日志：

```go
import "go.laravel.com/auth"

team := route.Middleware(auth.Authenticate{})

team.Get("/team/members", members.Index).Middleware(billing.Plan{Name: "team"})
team.Get("/team/audit-log", auditlog.Index).Middleware(billing.Plan{Name: "enterprise"})
```

<a name="laravels-default-middleware"></a>
## Laravel 的默认中间件

新的 Laravel 应用程序附带了多个已注册的中间件。有些会在每个请求上运行，例如从表单输入中删除空格并回答 API 的跨源请求。其他的仅运行`web`组中的路由，它们在其中启动会话、加密您的 cookie，并保护您的表单免遭跨站点请求伪造。您不需要自己设置其中任何一个，但了解每个的作用会有所帮助。它们按照列出的顺序运行，并且每个都是`middleware`包中的一种类型：

| 中间件 | 位置 | 它的作用 |
| --- | --- | --- |
| 可信代理 | 在所有其他人之前 | 除非请求来自[可信代理](#trusting-proxies)，否则删除`X-Forwarded-*`标头。 |
| `SecurityHeaders` | 全球 | 在每个回复中添加[安全标头](#security-headers)。 |
| `TrustHosts` | 全球 | 拒绝[托管您的应用程序不服务](#trusting-hosts)的请求。 |
| `HandleCORS` | 全球 | 对您的 API 回答[跨域请求](routing.md#cors)。 |
| `SpoofMethods` | 全球 | 让[HTML 表单](routing.md#form-method-spoofing)发送`PUT`、`PATCH`和`DELETE`请求。 |
| `TrimStrings` | 全球 | 删除字符串输入中的空格（密码除外）。 |
| `ConvertEmptyStrings` | 全球 | 将空字符串输入转换为`nil`，因此空白字段读作缺失。 |
| `EncryptCookies` | `web` | 加密你设置的[Cookie](cookies.md)，回来后解密。 |
| `StartSession` | `web` | 请求前加载[会话](session.md)，请求后保存。 |
| `ValidateCSRFToken` | `web` | 拒绝改变状态的跨站点请求，如[跨站请求伪造保护](csrf.md)所解释的。 |

新应用还会在 `bootstrap/app.go` 中向 `web` 组追加两个中间件。[`auth.Session`](authentication.md#the-session-middleware) 获取当前登录用户，[`inertia.Middleware`](inertia.md#the-inertia-middleware) 渲染 Inertia 页面。

<a name="customizing-the-defaults"></a>
### 自定义默认值

有时默认中间件需要不同的设置，或者根本不需要。例如，您可能希望除 Webhooks 之外的所有位置都受到 CSRF 保护，防止用户的个人简介被修剪，或者将空字符串保留为字符串。 `m.Replace`在原来的位置换入一个带有其他设置的中间件，`m.Remove`去掉一个。两者都会查看全局中间件以及`web`和`api`组，因此不需要为组命名。如果中间件出现在多个中间件中，则它会在每个中间件中被替换或删除：

```go
import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Replace(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
	m.Replace(middleware.TrimStrings{Except: []string{"profile.bio"}})

	m.Remove(middleware.ConvertEmptyStrings{})
},
```

`TrimStrings`和`ConvertEmptyStrings`把`Except`中的字段单独留下。用点命名一个嵌套字段，因此`profile.bio`是`profile`内的`bio`字段。

您的`Middleware`函数在每[包](packages.md#middleware)添加其中间件后运行，因此您也可以在包的中间件上使用`m.Replace`和`m.Remove`。

<a name="trusting-proxies"></a>
### 信任代理

当您的应用程序在终止 TLS 的负载均衡器后面运行时，负载均衡器会在`X-Forwarded-*`标头中描述原始请求：访问者的 IP 地址以及他们是否使用 HTTPS。任何客户端都可以发送这些标头，因此 Laravel 会忽略它们，除非请求来自您信任的代理。如果没有受信任的代理，`r.IP()`会返回您的负载均衡器的地址，并且您的应用程序生成的 URL 以`http://`开头。

在`bootstrap/app.go`的`Middleware`选项中列出您的负载均衡器的IP地址或网络：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.TrustedProxies = []string{"10.0.0.0/8"}
},
```

如果负载均衡器地址不固定，可以用 `"*"` 信任直接连接应用的代理。Laravel 取 `X-Forwarded-For` 中最后一个与该代理地址不同的 IP 作为访客地址。更靠前的地址可能由访客提供，因此会被忽略。

在 [Laravel Cloud](https://laravel.com/cloud) 上无需另行配置。如果没有显式列出可信代理，Laravel 默认信任直接连接应用的代理，效果与 `"*"` 相同。

Laravel 默认信任可信代理发送的所有 `X-Forwarded-*` 请求头，其中 `X-Forwarded-Host` 会覆盖请求的主机名。有些代理自行设置 `X-Forwarded-For`，却原样传递访客提供的 `X-Forwarded-Host`，这样访客就能控制应用生成的 URL 中的主机名。如果代理采用这种配置，请在 `m.TrustedHeaders` 中仅列出由代理设置的请求头。

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.TrustedProxies = []string{"10.0.0.0/8"}
	m.TrustedHeaders = []string{"X-Forwarded-For", "X-Forwarded-Proto"}
},
```

Laravel 会从每个请求中移除未列出的转发请求头。上例中的 `r.IP()` 仍返回访客地址，而 `r.Host` 保留代理通过 `Host` 请求头发送的主机名。

> [!WARNING]
> 如果请求经过多层代理，例如负载均衡器前还有 CDN，`"*"` 会返回 CDN 的地址。请列出每一层代理所在的网段，以便 Laravel 跳过所有代理，找到访客的地址。

<a name="trusting-hosts"></a>
### 信任主机

Laravel 根据请求的主机名生成密码重置链接等绝对 URL，伪造的`Host`请求头可能让这些链接指向其他网站。生产环境只响应`APP_URL`中配置的主机及其子域名的请求，其他主机名会收到`400 Bad Request`。在`local`和`testing`环境中，Laravel 不检查主机名，开发时可以使用任意地址。

如果您的应用程序还为其他主机提供服务，请将`TrustHosts`替换为列出它们的主机。该列表取代了默认列表，因此也包括您的`APP_URL`的主机。 `*.example.com`表示`example.com`的每个子域，但不是`example.com`本身：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Replace(middleware.TrustHosts{
		Hosts: []string{"example.com", "*.example.com", "example.org"},
	})
},
```

<a name="security-headers"></a>
### 安全标头

Laravel 为每个响应添加了两个安全标头，包括错误页面和`public`目录中的文件，以保护您的访问者免受点击劫持和内容嗅探：

| 标头 | 它的作用 |
| --- | --- |
| `X-Frame-Options: SAMEORIGIN` | 阻止其他网站在`<iframe>`中显示您的页面，而您自己的页面仍然可以。 |
| `X-Content-Type-Options: nosniff` | 告诉浏览器使用您发送的`Content-Type`，而不是根据内容猜测响应的类型。 |

如果响应已经设置了任一标头，Laravel 会保留您的值。如果您的负载均衡器或CDN已经添加了这些标头，您可以用`m.Remove(middleware.SecurityHeaders{})`删除中间件。

有时，一个页面需要出现在其他网站上，例如客户嵌入的小部件。 `SecurityHeaders`是全局中间件，所以一条路由不能用`Without`跳过它。相反，如果您希望 API 的响应保留标头，请将`SecurityHeaders`移至`bootstrap/app.go`中的`web`组，也移至`api`组：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Remove(middleware.SecurityHeaders{})

	m.Web.Prepend(middleware.SecurityHeaders{})
	m.API.Prepend(middleware.SecurityHeaders{})
},
```

然后将`SecurityHeaders`从`routes/web.go`中小部件的路由中排除：

```go
route.Get("/widget", widget.Show).Without(middleware.SecurityHeaders{})
```

请记住，一旦`SecurityHeaders`在`web`和`api`组中运行，不匹配任何路由的路径的`public`和`404`页中的文件将不再带有这些标头。

<a name="rate-limiting"></a>
## 速率限制

有些路由很容易被滥用，例如向您发送电子邮件的联系表单或执行昂贵工作的 API 端点。为了保护它们，您可以通过在路由中添加`Throttle`中间件来限制每个客户端可以发出的请求数量。一旦客户端超过限制，Laravel 就会响应`429 Too Many Requests`，直到经过足够的时间。例如，此路由每分钟最多接受来自每个客户端的 60 条消息：

```go
import "go.laravel.com/middleware"

route.Post("/messages", messages.Store).Middleware(middleware.ThrottlePerMinute(60))
```

要了解更多信息，包括如何单独限制每个用户以及如何在一条路由上设置多个限制，请查看[速率限制文档](rate-limiting.md)。

<a name="cache-headers"></a>
## 缓存标头

有些回复对每个访问者来说都是一样的，例如定价页面显示的计划列表。要让浏览器和 CDN 缓存路由的响应，请将`CacheHeaders`添加到路由或组中。 `CacheHeaders`在成功响应`GET`和`HEAD`请求时设置`Cache-Control`标头，因此错误页面永远不会被缓存。例如，`routes/api.go`中的这条路由可以让任何缓存将计划保留一个小时：

```go
import (
	"time"

	"go.laravel.com/middleware"
)

route.Get("/plans", plans.Index).Middleware(middleware.CacheHeaders{
	Public: true,
	MaxAge: time.Hour,
	ETag:   true,
})
```

`Public`让共享缓存（例如 CDN）存储响应，`Private`只让访问者的浏览器存储响应。 `MaxAge`是响应保持新鲜的时间。其他字段，例如`NoStore`和`SharedMaxAge`，设置其余的`Cache-Control`指令。

使用`ETag`，已经具有当前版本响应的浏览器将获得空的`304 Not Modified`而不是正文。您的处理函数仍在运行，因此 ETag 可以节省带宽，但不会节省构建响应的工作。

> [!WARNING]
> `web`组会在响应中设置会话 Cookie 等 Cookie；共享缓存不应保存这种响应。请仅在`web`组以外的路由上使用`Public`，例如 API 路由。凡是包含当前登录用户信息的响应，都不要使用它。

<a name="standard-middleware"></a>
## 标准中间件

Go 的大部分中间件都是为`net/http`编写的，作为一个接受`http.Handler`并返回另一个值的函数。要将这些函数之一用作 Laravel 中间件，请将其用`web.WrapMiddleware`包装。然后，您可以在该页面使用中间件的任何地方使用包装的中间件。例如，使用`unrolled/secure`包将`Referrer-Policy`和`Permissions-Policy`标头添加到每个响应中：

```go
import (
	"github.com/unrolled/secure"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	headers := secure.New(secure.Options{
		ReferrerPolicy:    "strict-origin-when-cross-origin",
		PermissionsPolicy: "camera=(), microphone=(), geolocation=()",
	})

	m.Global.Append(web.WrapMiddleware(headers.Handler))
},
```

Laravel 通过您包装的函数来区分包装的中间件。对于[排除](#excluding-middleware)或[删除](#customizing-the-defaults)包装的中间件，再次包装相同的函数，如`Without(web.WrapMiddleware(headers.Handler))`。

> [!NOTE]
> 包装的中间件可以更改处理函数在内存中构建的响应正文，并且可以更改文件或流式响应的标头。

如果您想从某条路由提供标准`http.Handler`，请查看[标准处理函数](handlers.md#standard-handlers)上的处理函数指南部分。
