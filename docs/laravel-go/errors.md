# 错误处理

- [简介](#introduction)
- [调试模式](#debug-mode)
- [返回错误](#returning-errors)
    - [定义自己的错误](#defining-your-own-errors)
    - [自身状态错误](#errors-with-their-own-status)
    - [构建自己的响应的错误](#errors-that-build-their-own-response)
    - [添加上下文](#adding-context)
- [HTTP 错误](#http-errors)
    - [标头](#headers)
- [输入无效](#invalid-input)
- [失败和预期结果](#failures-and-expected-outcomes)
    - [报告和继续](#reporting-and-carrying-on)
    - [panic](#panics)
- [错误页面](#error-pages)
- [自定义错误处理函数](#customizing-the-error-handler)
    - [报告错误](#reporting-errors)
    - [忽略错误](#ignoring-errors)
    - [渲染错误](#rendering-errors)
    - [调整每个错误响应](#adjusting-every-error-response)
    - [统一 JSON 错误响应](#formatting-json-error-responses)
    - [保留旧输入中的输入](#keeping-input-out-of-old-input)
    - [包中的错误](#errors-from-packages)
    - [检查错误](#inspecting-errors)
- [测试错误](#testing-errors)

<a name="introduction"></a>
## 简介

当您创建新的 Laravel 项目时，已经为您配置了错误处理。每当处理函数因错误而失败时，例如当请求的帖子不存在或数据库查询失败时，Laravel 会将错误转换为 HTTP 响应：API 客户端的 JSON 和浏览器的错误页面。当服务器[失败](#failures-and-expected-outcomes)出现错误时，Laravel 也会记录它，以便您可以调查出了什么问题。

每当您需要自定义应用程序报告或呈现错误的方式时，请在`bootstrap/app.go`中设置`Errors`选项。

<a name="debug-mode"></a>
## 调试模式

`APP_DEBUG`环境变量控制当服务器发生故障时 Laravel 公开多少详细信息。当`APP_DEBUG=true`时，失败的错误页面显示错误的消息及其 Go 类型、失败或panic行周围的源、它包装的错误、请求的标头和路由，以及panic的堆栈。 JSON 响应包括`error`键中的类型和`trace`键中的panic堆栈。该类型是您用`fmt.Errorf`添加的任何上下文下方的类型，因此包装为`loading post 7: %w`的`*db.QueryError`仍显示为`*db.QueryError`。

当`APP_DEBUG=false`时，Laravel 会将失败消息替换为“服务器错误”，因此为日志写入的内部消息永远不会泄露给用户。唯一的例外是您故意为具有`web.Abort`或`web.Abortf`的客户端引发的故障，例如`web.Abortf(http.StatusServiceUnavailable, "We're upgrading. Back in a minute.")`，其消息 JSON 响应包括。无论设置如何，Laravel [日志](logging.md)完全错误。除非您将其打开，否则调试模式将关闭，并且新应用程序会在`.env`中启用它以进行本地开发：

```ini
APP_DEBUG=true
```

> [!WARNING]
> 生产时请务必将`APP_DEBUG`设为`false`。调试页面向用户公开堆栈跟踪和内部错误消息，例如查询或文件路径。

<a name="returning-errors"></a>
## 返回错误

处理函数和中间件返回`*web.Response`。当处理函数从它调用的代码中收到错误时，它会因错误而失败并返回`web.Fail(err)`。除非错误选择状态码，否则 Laravel 会响应`500 Internal Server Error`：

```go
package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
```

如果数据库查询失败，`model.FromRoute`返回错误，并以`500`响应。如果没有用户匹配路由的ID，则返回`*db.NotFoundError`，它会响应`404`，因为它带有[自己的地位](#errors-with-their-own-status)。

只有处理函数将错误转换为响应。您的处理函数调用的代码（例如任务也调用的[你自己的包](structure.md#adding-your-own-packages)之一中的函数）返回普通的`error`。当你想返回一次性错误时，用`errors.New`或`fmt.Errorf`创建一个：

```go
func headerRow(contents string) (string, error) {
	header, _, _ := strings.Cut(contents, "\n")
	if header == "" {
		return "", errors.New("the import file has no header row")
	}

	return header, nil
}
```

当处理函数因此错误而失败时，Laravel 会将其视为`500`失败，记录消息，同时向调试模式之外的用户显示“服务器错误”。

<a name="defining-your-own-errors"></a>
### 定义自己的错误

当调用您的代码需要区分一个故障和另一个故障时（例如数据库中断导致卡被拒绝），请为该故障提供一个自己的错误。对于不需要详细信息的故障，用`errors.New`声明Sentry错误。对于包含详细信息的失败，例如卡被拒绝的原因，请使用`Error`方法定义类型：

```go
package billing

import "errors"

// ErrBelowMinimum means the amount is too small to charge.
var ErrBelowMinimum = errors.New("The amount is below the minimum.")

// A DeclinedError means the card issuer declined the charge.
type DeclinedError struct {
	Reason string
}

func (e *DeclinedError) Error() string {
	return "The card was declined: " + e.Reason
}
```

调用者用`errors.Is`检查Sentry错误，用`errors.As`或`errors.AsType`检查错误类型。两者都会检查他们正在寻找的错误周围的每个错误[包裹着](#adding-context)：

```go
if declined, ok := errors.AsType[*billing.DeclinedError](err); ok {
	// Show declined.Reason to the customer...
}
```

<a name="errors-with-their-own-status"></a>
### 自身状态错误

要将 HTTP 状态代码与错误关联起来，例如卡被拒绝的`402 Payment Required`，请为错误指定`StatusCode`方法。每个因错误而失败的处理函数都会以该状态进行响应，而不转换错误本身：

```go
func (e *DeclinedError) StatusCode() int {
	return http.StatusPaymentRequired
}
```

来自`errors.New`的Sentry错误没有自己的方法，因此需要状态的Sentry是未导出类型的值：

```go
// ErrBelowMinimum means the amount is too small to charge.
var ErrBelowMinimum = belowMinimum{}

type belowMinimum struct{}

func (belowMinimum) Error() string   { return "The amount is below the minimum." }
func (belowMinimum) StatusCode() int { return http.StatusUnprocessableEntity }
```

来自库的错误没有`StatusCode`方法，并且您无法添加一个。要在返回此类错误时为其提供状态，请将其包装在`web.Error`中，并将状态和错误作为其`Err`字段。例如，当搜索服务关闭时，该处理函数会响应`503`：

```go
results, err := search.Posts(r, filters.Query)
if err != nil {
	return web.Fail(&web.Error{Status: http.StatusServiceUnavailable, Err: err})
}
```

<a name="errors-that-build-their-own-response"></a>
### 构建自己的响应的错误

有些失败总是将用户带到同一个地方。例如，当某个功能需要订阅时，您可以将浏览器重定向到计划页面并为 API 客户端提供`402`。错误可以通过实现`web.Responder`来构建其整个响应，因此每个因错误而失败的处理函数都会发送相同的响应：

```go
package billing

import (
	"net/http"

	"go.laravel.com/web"
)

// ErrSubscriptionRequired sends the user to the plans page.
var ErrSubscriptionRequired = subscriptionRequired{}

type subscriptionRequired struct{}

func (subscriptionRequired) Error() string { return "A subscription is required." }

func (subscriptionRequired) Respond(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return web.Abort(http.StatusPaymentRequired)
	}

	return web.RedirectRoute("billing.plans")
}
```

如果您的应用程序使用 Inertia，`Respond`方法也可能将错误呈现为其自己的页面。要了解更多信息，请查看Inertia指南的[将错误渲染为页面](inertia.md#rendering-an-error-as-a-page)部分。

<a name="adding-context"></a>
### 添加上下文

诸如`connection refused`之类的低级错误很少能解释您的应用程序在发生时正在做什么。要为日志附加上下文，请将错误用`fmt.Errorf`和`%w`括起来：

```go
post, err := model.FromRoute[models.Post](r)
if err != nil {
	return web.Fail(fmt.Errorf("loading post %s for editing: %w", r.PathValue("post"), err))
}
```

上下文成为消息的开头，因此您的日志显示为`loading post 42 for editing: ...`，后跟原始错误消息。包装后的错误保留了原始错误的状态，因此带有上下文的`404`仍然是`404`，并且`errors.Is`和`errors.As`仍然找到原始错误。

上下文适用于开发人员，而不是最终用户。 Laravel 记录并报告整个消息，但响应仅显示选择状态的错误消息，因此您可以安全地包含 ID 或租户名称。具有上下文的`404`仍然响应“未找到”。要自定义用户看到的页面，请自定义您的[错误页面](#error-pages)。

<a name="http-errors"></a>
## HTTP 错误

有时处理函数需要停止并直接响应 HTTP 状态，例如`404 Not Found`或`403 Forbidden`。 `web.Abort`返回您给它的状态代码的错误响应。例如，此处理函数仅允许帖子作者删除它：

```go
package posts

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if post.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}

	// Delete the post...

	return web.RedirectRoute("posts.index")
}
```

用户会看到状态的标准文本，例如“禁止”。要显示您自己的消息，请使用`web.Abortf`，它会将消息格式化为`fmt.Errorf`：

```go
return web.Abortf(http.StatusConflict, "The name %q is taken.", user.Name)
```

`web.Abort`和`web.Abortf`返回响应，因此只有处理函数或中间件可以返回它们。处理函数下面的代码返回一个`error`。例如，解决已解决的票证就是冲突。返回`web.Errorf`，其状态和消息与`web.Abortf`相同：

```go
func Resolve(ctx context.Context, ticket *models.Ticket) error {
	if ticket.Status == models.StatusResolved {
		return web.Errorf(http.StatusConflict, "Ticket #%d is already resolved.", ticket.ID)
	}

	// Resolve the ticket...

	return nil
}
```

处理函数将错误传递给`web.Fail`，就像任何其他错误一样，用户会收到带有消息的`409`。调用`Resolve`的任务会收到一个普通错误，其文本是消息。

对于跨多个处理函数的可重用权限检查，[策略](authorization.md)通常比每个处理函数中的重复条件更清晰。

<a name="headers"></a>
### 标头

任何错误响应都可能携带标头，例如`503 Service Unavailable`响应上的`Retry-After`，Laravel 会包含它们，无论错误呈现为 JSON 还是 HTML。在处理函数中，将`WithHeader`链接到`web.Abort`返回的响应上：

```go
return web.Abort(http.StatusServiceUnavailable).WithHeader("Retry-After", "60")
```

处理函数下面的代码返回错误而不是响应，因此它将标头放在错误本身上。例如，导出功能可能会限制用户导出数据的频率。构建一个`web.Error`并设置其`Header`字段，处理函数照常将错误传递给`web.Fail`：

```go
return &web.Error{
	Status:  http.StatusTooManyRequests,
	Message: "You've already exported your data this minute. Try again shortly.",
	Header:  http.Header{"Retry-After": {"60"}},
}
```

<a name="invalid-input"></a>
## 输入无效

验证规则会在处理函数对其执行操作之前捕获大多数无效输入。当您的处理函数发现规则无法表达的问题时，例如已被邀请的电子邮件地址，请返回`web.Invalid`以及字段名称及其消息：

```go
return web.Invalid("email", "That email is already invited.")
```

Laravel 将此错误视为失败[数据验证](validation.md#adding-errors-after-validation)。对于浏览器表单提交，Laravel 会重定向回包含错误和旧输入的表单。对于 API 请求，Laravel 响应`422 Unprocessable Content`和一个列出每个字段错误的 JSON 负载：

```json
{
    "message": "That email is already invited.",
    "errors": {
        "email": ["That email is already invited."]
    }
}
```

要了解更多关于定义验证规则和返回验证错误的信息，请查看[验证指南](validation.md)。

<a name="failures-and-expected-outcomes"></a>
## 失败和预期结果

Laravel 根据 HTTP 状态代码不同地处理错误：

- **失败** 有`5xx`个服务器状态，例如`500`或`503`。 Laravel 通过记录错误并将其传递给您的[报告钩子](#reporting-errors)来报告它们，并对调试模式之外的用户隐藏它们的消息。
- **预期结果** 有任何其他状态，通常是`4xx`客户状态，例如`404`、`403`或`422`。 Laravel 不会报告它们。 JSON 响应包含错误消息，而 HTML 错误页面显示其状态。

您选择的带有`web.Abort`、`web.Abortf`或`web.Error`但没有`Err`字段的状态不是错误，因此 Laravel 不会报告它，即使是`503`。当状态后面出现问题时，在`%w`或`Err`字段中给出错误的原因，Laravel 会报告失败及其原因。

<a name="reporting-and-carrying-on"></a>
### 报告和继续

有时失败不应该破坏整个请求。例如，即使您想知道推荐服务已关闭，产品页面仍然可以在没有推荐的情况下呈现。当处理函数继续时，调用`r.Report`记录并报告错误。

该处理函数获取带有[HTTP客户端](http-client.md)的推荐。如果请求失败，它会报告错误并呈现带有空列表的页面：

```go
package products

import (
	"fmt"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}

	var recommendations []map[string]any

	url := fmt.Sprintf("https://recommendations.example.com/products/%d", product.ID)
	res, err := httpclient.EnsureSuccessful().Get(r, url)
	if err == nil {
		recommendations, err = res.JSON[[]map[string]any]()
	}
	if err != nil {
		r.Report(err)
	}

	return web.View("products.show", map[string]any{
		"Product":         product,
		"Recommendations": recommendations,
	})
}
```

`r.Report`使用请求的[上下文](logging.md#adding-context)记录错误并将其传递到您的报告钩子。它跳过了预期的结果，因此报告`404`没有任何作用。

处理函数下面的代码，例如处理函数和命令都调用的任务或函数，具有`ctx`而不是请求。该代码报告`laravel.Report`，它在请求、任务、命令、监听器或计划任务中工作：

```go
if err := search.Index(ctx, post); err != nil {
	laravel.Report(ctx, fmt.Errorf("indexing post %d for search: %w", post.ID, err))
}
```

<a name="panics"></a>
### panic

如果处理函数或中间件发生panic，Laravel 会恢复panic，报告保存panic值及其堆栈的`*web.PanicError`，并在应用程序继续服务其他请求时呈现`500`响应。即便如此，对于您预期的失败，请返回错误，并为错误保留panic。

> [!WARNING]
> Laravel 不会捕获你自行启动的 goroutine 中的 panic；未捕获的 panic 会终止整个进程。可以用[`r.Background`](context.md#background-work)启动后台操作，由它捕获并报告 panic，也可以在自己的 goroutine 中调用 recover。

<a name="error-pages"></a>
## 错误页面

请求[期望 JSON](requests.md#content-negotiation)以及对`routes/api.go`中的路由的每个请求都会收到 JSON 格式的错误，例如`{"message": "Not Found"}`。所有其他请求都会收到 HTML 错误页面。

在 JSON 中，消息来自设置状态码的错误，无论是传递给`web.Abortf`还是`web.Errorf`，还是由错误的`Error`方法返回并带有[`StatusCode`方法](#errors-with-their-own-status)：

```go
return web.Abortf(http.StatusNotFound, "That post doesn't exist.")
```

例如，如果失败并显示`*billing.DeclinedError`（`402`），则会产生“该卡被拒绝：资金不足”，即使您在其周围包含了上下文。 `web.Abort`产生状态的原因短语，例如“未找到”或“页面已过期”，并且丢失的数据库行在调试模式之外产生“未找到”。服务器故障会产生“服务器错误”，除非调试模式已打开或您使用`web.Abort`或`web.Abortf`。

无论是否开启调试模式，HTML 错误页都会显示状态码和原因短语，例如「404 Not Found」或「503 Service Unavailable」。`403` 页面显示具体的错误消息，以解释[策略拒绝访问](authorization.md#denying-with-a-message)的原因。调试模式下，服务器故障会显示调试页面。

要自定义错误页面，请创建以状态代码命名的[视图](views.md)，例如`resources/views/errors/404.html`。您还可以在`errors/4xx.html`和`errors/5xx.html`处为没有专用视图的任何状态创建后备视图。每个视图都会收到一个`web.ErrorPage`和`Status`，其`Title`，例如“未找到”，`Message`页面显示：

```html
{{template "layout" .}}

{{define "content"}}
	<h1>{{.Status}}</h1>
	<p>{{.Message}}</p>
{{end}}
```

如果您的应用程序使用[Inertia](inertia.md)，您可能会使用前端页面组件来呈现错误。在`bootstrap/app.go`中的`inertia.Middleware`的`ErrorPage`字段中命名该组件，就像新应用程序对`ErrorPage: "Error"`所做的那样。要了解更多信息，请查看Inertia指南的[错误页面](inertia.md#error-pages)部分。

要了解有关在错误页面上设置标题和其他元数据的更多信息，请查看标题元数据指南的[错误页面](head.md#error-pages)部分。

<a name="customizing-the-error-handler"></a>
## 自定义错误处理函数

要自定义应用程序报告和呈现错误的方式，请在`bootstrap/app.go`中设置`Errors`选项。 `web.Errors`各栏位为选填项，您可以只设置您需要的栏位：

```go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

func Options() laravel.Options {
	return laravel.Options{
		Errors: web.Errors{
			Ignore:  ignoreError,
			Report:  reportError,
			Render:  renderError,
			Respond: finishError,
		},

		// ...
	}
}
```

下面的部分定义了`bootstrap`包中的每个函数。

<a name="reporting-errors"></a>
### 报告错误

Laravel 在`error`级别自动记录每个服务器故障。要将故障也发送到外部服务，请设置`Report`功能。 Laravel 会用每个报告的错误和报告的上下文来调用它。在请求期间，上下文是`*web.Request`本身，因此您可以读取请求的路由。 `laravel.Report`从任务或命令报告的错误没有请求，[命令](console.md#exit-status)、[队列任务](queues.md)或[计划任务](scheduling.md)失败的错误也没有请求，Laravel 也报告了这些错误：

```go
func reportError(ctx context.Context, err error) {
	if r, ok := ctx.(*web.Request); ok {
		// Tag the error with r.Route().Name...
	}

	// Send the error to your error tracker...
}
```

要将错误发送到 Sentry，请参阅日志指南中的 [Sentry](logging.md#sentry) 一节，其中包含完整的 `Report` 钩子示例。

Go 错误不携带堆栈跟踪。为了帮助您找到发生故障的位置，Laravel 在日志行中添加了一个`location`字段，保存名为`web.Fail`、`web.Abort`或`web.Abortf`的处理函数或中间件所在的文件和行。每个报告的错误也记录它的Go`type`：

```text
level=ERROR msg="charge failed: connection refused" method=POST path=/orders location=/srv/app/handlers/orders/orders.go:42 type=*net.OpError request_id=6f1c0a9d2b3e4f5a8c7d9e0f1a2b3c4d
```

<a name="ignoring-errors"></a>
### 忽略错误

为了将预期的故障排除在日志和错误跟踪器之外，请针对 Laravel 不应报告的每个错误从`Ignore`返回`true`。例如，已经在其他地方监视其搜索服务的应用程序可能会忽略该服务的错误：

```go
func ignoreError(err error) bool {
	return errors.Is(err, search.ErrUnavailable)
}
```

忽略的错误仍然照常呈现响应。

<a name="rendering-errors"></a>
### 渲染错误

要以自己的方式呈现一些错误，请设置`Render`功能。它接收请求和错误，并返回要发送的响应，或`nil`回退到 Laravel 的默认渲染。 Laravel 对每个错误都会调用`Render`，包括对没有路由匹配的路径调用`404`，以及在错误本身的[`Respond`方法](#errors-that-build-their-own-response)之前。

例如，如果您的博客移至其自己的域，此函数会将旧的`/blog/`地址重定向到新域，并将所有其他错误留给 Laravel：

```go
func renderError(r *web.Request, err error) *web.Response {
	if web.StatusOf(err) == http.StatusNotFound && strings.HasPrefix(r.URL.Path, "/blog/") {
		return web.Redirect("https://blog.example.com" + strings.TrimPrefix(r.URL.Path, "/blog"))
	}

	return nil
}
```

Laravel 发送任何响应`Render`返回的内容，因此当它显示错误时将其状态设置为`WithStatus`，否则响应将为`200 OK`。当`Render`构建自己的页面时，用`web.PublicMessage(r, err)`而不是`err.Error()`显示错误，因此该页面会忽略您的上下文，并在调试模式之外出现故障时显示“服务器错误”。

使用 Inertia 的应用可以在 `Render` 中检查 `middleware.ErrCSRFTokenMismatch`。当 CSRF 令牌过期时，将用户重定向回表单并显示提示。详见 Inertia 指南中的[页面过期](inertia.md#expired-pages)。

<a name="adjusting-every-error-response"></a>
### 调整每个错误响应

要修改每个呈现的错误响应，请设置`Respond`功能。它接收请求、渲染的响应和错误，并返回要发送的响应，无论`Render`构建响应还是 Laravel 构建响应。例如，此函数可以防止浏览器和代理缓存错误页面：

```go
func finishError(r *web.Request, res *web.Response, err error) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}
```

<a name="formatting-json-error-responses"></a>
### 统一 JSON 错误响应

如果 API 要求所有错误采用同一结构，例如 RFC 7807 Problem Details，可在 `Respond` 中配合使用 `web.PublicMessage` 和 `res.WithBody`。`PublicMessage` 提供适合客户端显示的消息，非调试模式下会隐藏开发上下文和内部错误详情。`WithBody` 替换响应体，同时保留状态码和 `Retry-After` 等响应头。

```go
func finishError(r *web.Request, res *web.Response, err error) *web.Response {
	if !r.ExpectsJSON() {
		return res
	}

	body := map[string]any{
		"type":   "about:blank",
		"title":  http.StatusText(res.Status),
		"status": res.Status,
		"detail": web.PublicMessage(r, err),
	}
	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		body["errors"] = invalid.Fields
	}

	return res.WithBody(web.JSON(body)).WithHeader("Content-Type", "application/problem+json")
}
```

如需只在指定路由上检查或重写错误响应，可以在路由中间件中调用 `res.Cause()`。它返回生成 Laravel 内置错误响应的原始错误，正常响应则返回 `nil`。未匹配路由的 `404` 和 `405` 请求会跳过路由中间件。需要整个 API 使用相同格式时，建议使用 `Errors.Respond`。

<a name="keeping-input-out-of-old-input"></a>
### 保留旧输入中的输入

当无效表单重定向回来时，Laravel 将提交的字段闪现到会话中为[上次提交的输入](validation.md#errors-and-old-input)。 Laravel 从不闪烁`password`、`password_confirmation`或`current_password`。要排除其他敏感字段，请将它们列在`DontFlash`字段中，嵌套字段使用“点”表示法：

```go
Errors: web.Errors{
	DontFlash: []string{"ssn", "card.number", "card.cvc"},
},
```

当您在[重定向](responses.md#redirecting-with-flashed-session-data)上闪烁输入`WithInput`时，Laravel 也会忽略这些字段。

<a name="errors-from-packages"></a>
### 包中的错误

包通过在包的`Register`方法中传递`web.Errors`到`app.Errors`来配置自己的错误。您的应用程序的`Errors`选项适用于每个包之后，因此您的`Render`在包之前运行，而您的`Respond`最后看到响应。要了解有关在包中注册错误的更多信息，请查看包开发指南的[错误](packages.md#errors)部分。

<a name="inspecting-errors"></a>
### 检查错误

在错误处理函数的函数和测试中，您可以使用以下函数检查错误：

| 功能 | 退货 |
| --- | --- |
| `web.StatusOf(err)` | 错误响应的状态，例如选择“无”的错误为`402`或`500`。 |
| `web.PublicMessage(r, err)` | 错误响应消息向用户显示。 |
| `errors.Is(err, billing.ErrBelowMinimum)` | 错误是否为`billing.ErrBelowMinimum`或换行。 |
| `errors.AsType[*billing.DeclinedError](err)` | 底层`*billing.DeclinedError`，如果有的话。 |
| `err.Error()` | 它的全部信息，包括围绕它的任何上下文。 |

<a name="testing-errors"></a>
## 测试错误

在[HTTP 测试](testing.md)中，每个响应都会保留其呈现的错误，因此您可以直接对错误进行断言，而不是匹配 HTML 文本。使用`AssertError`检查呈现的错误，使用`errors.Is`检查呈现的错误，使用`AssertReportedWhere`检查请求是否报告了给定类型的错误（包括传递给`r.Report`的错误），使用`AssertNothingReported`验证根本没有报告任何失败：

```go
package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclient"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/billing"
	"app/models"
	"app/tests"
)

func TestASmallChargeIsRejected(t *testing.T) {
	client := tests.New(t)

	client.Post("/checkout", url.Values{"amount": {"10"}}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertError(billing.ErrBelowMinimum).
		AssertNothingReported()
}

func TestProductsShowWithoutRecommendations(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).
		Respond("recommendations.example.com/*", httpclienttest.FailedConnection())

	product := models.Product{Name: "Desk lamp"}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	client.Get(fmt.Sprintf("/products/%d", product.ID)).
		AssertOK().
		AssertReportedWhere(func(err *httpclient.ConnectionError) bool {
			return strings.HasPrefix(err.URL, "https://recommendations.example.com/")
		})
}
```

`AssertReportedWhere`找到其函数所采用的类型的报告错误，与`errors.AsType`一样，并在函数返回`true`时通过。要检查渲染响应的错误的类型和字段，请使用`AssertErrorWhere`。要使用`errors.Is`检查报告的错误，请使用`AssertReported`，或对于不应该报告的错误使用`AssertNotReported`：

```go
client.Post("/checkout", url.Values{"card": {"4000000000000002"}}).
	AssertErrorWhere(func(err *billing.DeclinedError) bool {
		return err.Reason == "insufficient funds"
	}).
	AssertNotReported(billing.ErrBelowMinimum)
```

当`laravel.Report`报告请求之外的错误时，例如来自使用`client.Attempt`运行测试的任务，则没有响应保留该错误。相反，在测试客户端上调用`AssertReported`，它会记录应用程序在测试过程中报告的每个错误：

```go
client.Attempt(jobs.PublishPost{PostID: post.ID}).AssertSucceeded()
client.AssertReported(search.ErrUnavailable)
```

被测试的应用程序在调试模式下运行并记录到测试中，因此当请求失败并出现意外的`500`时，测试的输出会显示导致该错误的错误。
