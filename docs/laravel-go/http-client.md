# HTTP客户端

- [简介](#introduction)
- [发送请求](#making-requests)
    - [响应](#responses)
    - [请求数据](#request-data)
    - [附加文件](#attaching-files)
    - [标头](#headers)
    - [身份认证](#authentication)
    - [基础 URL 和可重用客户端](#base-urls-and-reusable-clients)
    - [网址参数](#url-parameters)
    - [超时](#timeouts)
    - [重试](#retries)
    - [错误处理](#error-handling)
- [并发请求](#concurrent-requests)
- [流式响应](#streaming-responses)
    - [服务器发送的事件](#server-sent-events)
- [配置客户端](#configuring-the-client)
    - [交通选择](#transport-options)
    - [专用客户端](#dedicated-clients)
- [日志](#logging)
- [测试](#testing)
    - [模拟响应](#faking-responses)
    - [响应序列](#response-sequences)
    - [模拟回调](#fake-callbacks)
    - [模拟流式响应](#faking-streamed-responses)
    - [检查请求](#inspecting-requests)
    - [杂散请求](#stray-requests)

<a name="introduction"></a>
## 简介

大多数应用程序调用其他服务的 API。例如，您可以获取用户的 GitHub 个人资料、通过支付提供商向卡收费或发布到客户的 Webhook。 Laravel 的 HTTP 客户端给每个请求一个超时，当你要求时重试请求，并将失败转变为可以用`web.Fail`返回的错误。在您的测试中，您可能会模拟每个响应，因此您的测试套件永远不会接触网络。

客户端位于`httpclient`包中并构建于`net/http`之上。

<a name="making-requests"></a>
## 发送请求

要提出请求，请使用上下文和 URL 调用`Get`、`Post`、`Put`、`Patch`、`Delete`或`Head`。例如，此处理函数获取 GitHub 配置文件：

```go
package profiles

import (
	"go.laravel.com/httpclient"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	res, err := httpclient.Get(r, "https://api.github.com/users/taylorotwell")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

发送请求会读取整个响应正文。无论其状态如何，您都会收到响应，因此`404`或`500`不是错误。仅当请求无法发送或从未收到响应时，错误才为非零。要将失败状态视为错误，请查看[错误处理](#error-handling)部分。对于任何其他 HTTP 方法，请使用`Send(ctx, method, url)`。

您可以从处理函数、控制台命令、队列任务和监听器发送请求。上下文承载您应用程序的客户端，因此您的[设置](#configuring-the-client)和测试的[测试替身](#testing)适用于每个请求。处理函数传递`r`，任务、监听器或命令传递它收到的`ctx`。当您在自己的 goroutine 中运行工作时，请使用[`task.Run`](tasks.md#running-work-concurrently)并使用它为您提供的`ctx`发送每个请求。

<a name="responses"></a>
### 响应

`*httpclient.Response`将响应的`Status`、`Header`、`Body`和最终`URL`作为字段。它还具有用于检查响应的以下方法：

| 方法 | 退货 |
| --- | --- |
| `Successful()` | 状态是否为2xx |
| `Redirect()` | 状态是否为3xx |
| `Failed()` | 状态是4xx还是5xx |
| `ClientError()`, `ServerError()` | 状态是4xx还是5xx |
| `Text()` | 身体就像一根绳子 |
| `JSON[T]()` | 解码后的值，或者当body不是适合`T`的JSON时出错 |
| `EnsureSuccessful()` | 当状态不是 2xx 时为`*StatusError` |

要读取 JSON 主体，请将其解码为您自己的结构。给结构体的字段赋予`json`标签，因为Laravel用`encoding/json/v2`解码JSON，这与名称完全匹配。当你只需要一两个字段时，你可以解码为`map[string]any`：

```go
type GitHubUser struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

user, err := res.JSON[GitHubUser]()
if err != nil {
	return web.Fail(err)
}

raw, err := res.JSON[map[string]any]()
if err != nil {
	return web.Fail(err)
}

name := raw["name"]
```

当您期望 2xx JSON 响应并且不需要自己检查标头或状态代码时，请调用`GetJSON`、`PostJSON`、`PutJSON`、`PatchJSON`或`DeleteJSON`。每个方法都会在非 2xx 状态下失败并显示`*StatusError`，并将主体解码为目标类型：

```go
user, err := httpclient.Token(token).
	GetJSON[GitHubUser](r, "https://api.github.com/user")
```

<a name="request-data"></a>
### 请求数据

大多数 API 都采用 JSON。要发送 JSON 正文，请使用`JSON`，它采用`encoding/json/v2`可以编码的任何值：

```go
res, err := httpclient.JSON(map[string]string{"name": "Steve", "role": "Network Administrator"}).
	Post(r, "https://example.com/users")
```

要添加查询参数，请为各个参数链接`QueryParam`，或传递`Query`至`url.Values`。每次调用都会在 URL 中已有的任何参数之后添加其参数：

```go
res, err := httpclient.QueryParam("name", "Taylor").
	QueryParam("page", "2").
	Get(r, "https://example.com/users")
```

要发送表单而不是 JSON，请使用`Form`。对于任何内容类型的原始正文，请使用`Body`。要从磁盘发送文件而不将整个文件读入内存，请使用`BodyFile`，它会根据应用程序的基本路径解析相对路径：

```go
res, err := httpclient.Form(url.Values{"name": {"Sara"}, "role": {"Privacy Consultant"}}).
	Post(r, "https://example.com/users")

res, err = httpclient.Body([]byte("Remember the milk."), "text/plain").
	Put(r, "https://example.com/notes/1")

res, err = httpclient.BodyFile("storage/app/backup.zip", "application/zip").
	Put(r, "https://example.com/backups/latest")
```

<a name="attaching-files"></a>
### 附加文件

某些 API 需要文件，例如要存储的报告或要处理的图像。要将文件作为多部分表单上传，请输入`Attach`表单字段名称和`httpclient.Attachment`。客户端将任何`Form`字段与文件一起发送：

```go
res, err := httpclient.Attach("report", httpclient.AttachFile("storage/app/reports/q3.pdf")).
	Form(url.Values{"quarter": {"Q3"}}).
	Post(r, "https://example.com/reports")
```

`httpclient.AttachFile`从磁盘流式传输文件，并根据应用程序的基本路径解析相对路径。 `httpclient.AttachData(data, "avatar.png")`以您指定的文件名发送内存中已有的字节。客户端根据每个文件的名称猜测其内容类型。要发送不同的名称或内容类型，请使用`As`和`WithMime`：

```go
httpclient.AttachFile("storage/app/exports/1234.tmp").As("export.csv").WithMime("text/csv")
```

如需转发用户上传的文件，请附上上传的`Attachment()`。附件保留用户提供的文件名以及文件字节显示的内容类型。例如，此处理函数将上传的照片传递到存储服务：

```go
type PhotoForm struct {
	Photo *web.Upload `json:"photo"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PhotoForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, err := httpclient.EnsureSuccessful().
		Attach("photo", form.Photo.Attachment()).
		Post(r, "https://storage.example.com/photos")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

在处理函数本身内转发上传的文件，而不是在队列任务或`r.Background`中，因为一旦发送响应，Laravel就会[删除上传内容](requests.md#keeping-uploaded-files)。

<a name="headers"></a>
### 标头

许多 API 都需要自己的标头，例如租户或幂等密钥。要添加标题，请使用`Header`。要一次添加多个，请使用`Headers`。每个标头都会替换任何较早的同名标头：

```go
res, err := httpclient.Headers(map[string]string{"X-Tenant": "acme", "X-Locale": "en"}).
	Header("Idempotency-Key", "user-1234").
	JSON(map[string]string{"name": "Taylor"}).
	Post(r, "https://example.com/users")
```

要说出您期望返回的内容类型，请使用`Accept`或`AcceptJSON`作为 JSON：

```go
res, err := httpclient.AcceptJSON().Get(r, "https://example.com/users")

res, err = httpclient.Accept("text/csv").Get(r, "https://example.com/reports/monthly")
```

<a name="authentication"></a>
### 身份认证

大多数 API 要求每个请求都提供密钥或令牌。要在`Authorization`标头（`Authorization: Bearer <token>`）中发送不记名令牌，请使用`Token`：

```go
res, err := httpclient.Token("your-token").Get(r, "https://api.github.com/user")
```

如果API使用HTTP基本认证，则将用户名和密码传递给`BasicAuth`：

```go
res, err := httpclient.BasicAuth("taylor@laravel.com", "secret").Get(r, "https://example.com/user")
```

对于需要自己的标头中包含密钥的 API，请使用`Header`发送标头：

```go
res, err := httpclient.Header("X-Api-Key", "your-api-key").Get(r, "https://api.example.com/events")
```

Discord、Slack 等服务的入站 Webhook 会在 URL 路径中包含密钥。调用 `RedactURL` 可让追踪记录、调试日志和错误消息只保留协议和主机（如 `https://discord.com`），省略路径。

```go
_, err := httpclient.RedactURL().JSON(message).EnsureSuccessful().Post(r, webhookURL)
```

在生产应用程序中，请将密钥和令牌保留在源代码之外。读取`services.New`中[你自己的设置](configuration.md#your-own-settings)中的每一项，并将其存储在您应用程序的服务中：

```go
// services/services.go
type Services struct {
	GitHubToken string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{GitHubToken: env.String("GITHUB_TOKEN")}
}
```

然后处理函数读取带有[`services.From(r)`](handlers.md#handlers-with-dependencies)的令牌：

```go
package profiles

import (
	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	res, err := httpclient.Token(services.From(r).GitHubToken).Get(r, "https://api.github.com/user")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

<a name="base-urls-and-reusable-clients"></a>
### 基础 URL 和可重用客户端

当您从多个地方调用相同的API时，只需配置一次客户端。每个选项都会返回一个新客户端，并使您调用它的客户端保持不变，因此配置的客户端是对 API 的每个请求都从其开始的模板。客户端可以安全地在 goroutine 之间共享，因此您可以在[服务](services.md)中使用其基础 URL、令牌和错误处理来构建它：

```go
// services/services.go
type Services struct {
	GitHub *httpclient.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		GitHub: httpclient.BaseURL("https://api.github.com").
			Token(env.String("GITHUB_TOKEN")).
			AcceptJSON().
			EnsureSuccessful(),
	}
}
```

模板从`httpclient`包的函数开始，因为`BaseURL`在这里，而不是从`httpclient.New`开始。然后，模板的请求会在您发送请求的上下文中通过应用程序的客户端，因此您的[测试](#testing)仍然可以模拟它们。

在处理函数中，从具有相对 URL 的模板发送请求，客户端根据基础 URL 进行解析：

```go
func Dashboard(r *web.Request) *web.Response {
	github := services.From(r).GitHub

	user, err := github.Get(r, "/user")
	if err != nil {
		return web.Fail(err)
	}

	repos, err := github.Query(url.Values{"per_page": {"100"}}).Get(r, "/user/repos")
	if err != nil {
		return web.Fail(err)
	}

	// ...
}
```

<a name="url-parameters"></a>
### 网址参数

不要根据用户输入的`fmt.Sprintf`构建 URL，因为`../admin`等值会更改您请求的路径。相反，请在 URL 中写入`{name}`个占位符，并给出`URLParameters`每个占位符的名称及其值。客户端将每个值编码为单个路径段：

```go
res, err := httpclient.URLParameters("owner", "laravel", "repo", "framework").
	Get(r, "https://api.github.com/repos/{owner}/{repo}")
```

要插入一个值而不对其进行编码，例如整个基础 URL，请写入`{+name}`。例如，`{+api}/users`和`"api", "https://api.example.com/v2"`请求`https://api.example.com/v2/users`。

<a name="timeouts"></a>
### 超时

缓慢的服务不应让您的用户永远等待。默认情况下，请求最多等待 30 秒以获得完整响应，最多等待 10 秒才能连接。要更改一次请求的限制，请使用`Timeout`：

```go
res, err := httpclient.Timeout(3*time.Second).Get(r, "https://example.com")
```

超时的请求返回`*httpclient.ConnectionError`，其`Timeout()`方法返回`true`。要更改请求等待连接的时间，请使用`ConnectTimeout`。当其上下文结束时，例如当访问者离开页面时，请求也会停止。要更改每个请求的默认值，[配置客户端](#configuring-the-client)。

<a name="retries"></a>
### 重试

服务有时会失败一会儿，例如在部署期间或在重负载下，但同一请求在一秒钟后会成功。要在无法连接或获得 2xx 之外的状态时重试请求，请使用`Retry`。给出`Retry`尝试的次数以及两次尝试之间等待的时间。如果您进行多次等待，客户端将依次使用每个等待，然后重复最后一个：

```go
res, err := httpclient.JSON(map[string]string{"event": "order.shipped"}).
	Retry(3, 100*time.Millisecond).
	Post(r, "https://example.com/webhooks")

res, err = httpclient.Retry(
	5,
	100*time.Millisecond,
	200*time.Millisecond,
	400*time.Millisecond,
	800*time.Millisecond,
).Get(r, "https://example.com")
```

当每次尝试失败时，请求都会返回最后一次尝试的错误。

速率受限或超载的服务通常会说明何时返回。当`429`或`503`响应具有`Retry-After`标头（以秒为单位或作为日期）时，客户端在下一次尝试之前至少等待那么长时间，只要等待时间符合请求的[超时](#timeouts)或`TotalTimeout`。否则，客户端将停止重试并返回响应的错误，因此您可以处理它或稍后重试。

每次尝试都有自己的[超时](#timeouts)，因此多次重试可能会使页面等待的时间远远超出您的预期。要同时限制尝试和等待时间，请使用`TotalTimeout`：

```go
res, err := httpclient.Timeout(2*time.Second).
	Retry(5, 200*time.Millisecond, 400*time.Millisecond, 800*time.Millisecond).
	TotalTimeout(5*time.Second).
	Get(r, "https://api.github.com/users/taylorotwell")
```

如果`TotalTimeout`为 5 秒，则在还剩 3 秒时，客户端会遵守 3 秒的`Retry-After`，即使每次尝试可能只需要 2 秒。如果`Retry-After`为 24 小时，则会立即返回错误。

如果只重试部分失败，请使用`RetryWhen`。其函数接收失败尝试的错误和尝试的编号，从 1 开始计数。例如，此请求仅在无法连接时重试：

```go
res, err := httpclient.Retry(3, 100*time.Millisecond).
	RetryWhen(func(err error, attempt int) bool {
		_, unreachable := errors.AsType[*httpclient.ConnectionError](err)

		return unreachable
	}).
	Get(r, "https://example.com")
```

> [!WARNING]
> 重试会再次发送同一个请求。请只重试可安全重复的请求，例如读操作，或携带幂等键的支付请求。

<a name="error-handling"></a>
### 错误处理

4xx 或 5xx 响应本身并不是错误。但通常情况下，如果没有成功的响应，您的代码就无法继续运行。要将失败状态视为错误，请在客户端调用`EnsureSuccessful`。对于 2xx 之外的任何状态，发送后都会返回`*httpclient.StatusError`：

```go
res, err := httpclient.EnsureSuccessful().Get(r, "https://api.github.com/users/taylorotwell")
```

您也可以针对您已检查过的回复致电`res.EnsureSuccessful()`。客户端返回这些错误：

| 错误 | 当 |
| --- | --- |
| `*httpclient.ConnectionError` | 没有响应到达，因为无法到达主机、TLS 失败或请求超时 |
| `*httpclient.StatusError` | 状态在2xx之外，有`EnsureSuccessful`或`Retry`。其`Response`字段保存响应 |
| `*httpclient.DecodeError` | `JSON`无法将正文解码为您赋予它的值 |
| 任何其他错误 | 无法发送请求，例如 URL 或标头无效 |

要处理特定的故障，例如超时或丢失用户，请将错误与`errors.As`匹配：

```go
res, err := httpclient.EnsureSuccessful().Get(r, "https://api.github.com/users/taylorotwell")

var failed *httpclient.ConnectionError
var status *httpclient.StatusError
switch {
case errors.As(err, &failed) && failed.Timeout():
	// ...
case errors.As(err, &status) && status.Response.Status == http.StatusNotFound:
	// ...
case err != nil:
	return web.Fail(err)
}
```

当处理函数返回`web.Fail(err)`时，Laravel[报告](errors.md)错误并响应`500`。该报告命名 URL 并显示响应正文的开头：

```text
httpclient: the request to https://api.example.com/users returned 404 Not Found: {"message":"Not found"}
```

<a name="concurrent-requests"></a>
## 并发请求

有时您需要多个相互不依赖的响应，例如存储库及其最新版本。一个接一个地发送请求会让用户依次等待每个请求。相反，将每个请求的函数传递给[`task.Run`](tasks.md#running-work-concurrently)，它会立即运行这些函数，并在它们全部返回时返回。每个函数使用它收到的`ctx`发送其请求：

```go
package releases

import (
	"context"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	var repo, release *httpclient.Response
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			repo, err = httpclient.EnsureSuccessful().
				Get(ctx, "https://api.github.com/repos/laravel/framework")
			return err
		},
		func(ctx context.Context) (err error) {
			release, err = httpclient.EnsureSuccessful().
				Get(ctx, "https://api.github.com/repos/laravel/framework/releases/latest")
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	// ...
}
```

当一个请求失败时，`task.Run`会结束另一个函数的上下文，因此仍在等待的请求会提前停止，并且`task.Run`会返回失败请求的错误。

当您发送许多请求时，您可能希望限制一次运行的请求数量，这样就不会淹没 API。 [`task.Map`](tasks.md#limiting-how-many-run-at-once)为每个项目调用一个函数，最多同时运行您指定的数量，并按照项目的顺序返回结果：

```go
orgs := []string{"laravel", "golang", "kubernetes"}
responses, err := task.Map(
	r,
	orgs,
	5,
	func(ctx context.Context, org string) (*httpclient.Response, error) {
		return httpclient.URLParameters("org", org).Get(ctx, "https://api.github.com/orgs/{org}")
	},
)
if err != nil {
	return web.Fail(err)
}
```

<a name="streaming-responses"></a>
## 流式响应

发送请求将整个请求体读取到内存中。对于大量下载，或分段答复的 API（例如流式传输答复的 AI 模型），请改用`Stream`。 `Stream`采用 HTTP 方法和 URL，并在标头到达后立即返回标准`*http.Response`，这样您就可以在正文到来时读取正文。完成后关闭正文。

例如，此处理函数将一个大导出写入您的[`local`盘](filesystem.md#streaming-large-files)，而不将整个导出保存在内存中：

```go
res, err := httpclient.EnsureSuccessful().
	Stream(r, http.MethodGet, "https://example.com/exports/orders.csv")
if err != nil {
	return web.Fail(err)
}
defer res.Body.Close()

if err := storage.Use("local").WriteStream(r, "exports/orders.csv", res.Body); err != nil {
	return web.Fail(err)
}
```

当您进行流式传输时，[超时](#timeouts)限制每次等待更多的主体而不是整个主体，因此持续发送的长流永远不会超时。如果流停止发送，则其下一次读取将失败并显示`*httpclient.ConnectionError`。

<a name="server-sent-events"></a>
### 服务器发送的事件

许多人工智能和实时 API 将其回复流式传输为[服务器发送的事件](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)，因此聊天页面可以显示模型编写的每个单词。 `httpclient.Events`从身体中读取事件，并在完成后为您提供每个事件。每个事件保存其`Data`，其`JSON`方法对数据进行解码。

例如，该处理函数向 OpenAI 请求一首俳句，并将每段回复作为其自己的[事件流](responses.md#event-streams)传递给浏览器。处理函数在事件发送之前返回，因此它给出的函数`web.StreamEvents`会在回复完成后关闭 OpenAI 的主体：

```go
package chat

import (
	"net/http"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/services"
)

type completionChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

func Show(r *web.Request) *web.Response {
	res, err := httpclient.Token(services.From(r).OpenAIKey).
		JSON(map[string]any{
			"model":    "gpt-6.2-sol",
			"stream":   true,
			"messages": []map[string]string{{"role": "user", "content": "Write a haiku about Go."}},
		}).
		EnsureSuccessful().
		Stream(r, http.MethodPost, "https://api.openai.com/v1/chat/completions")
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamEvents(func(send func(web.Event) error) error {
		defer res.Body.Close()

		for event, err := range httpclient.Events(res.Body) {
			if err != nil {
				return err
			}
			if event.Data == "[DONE]" {
				return nil
			}

			chunk, err := event.JSON[completionChunk]()
			if err != nil || len(chunk.Choices) == 0 {
				continue
			}

			if err := send(web.Event{Data: chunk.Choices[0].Delta.Content}); err != nil {
				return err
			}
		}

		return nil
	})
}
```

<a name="configuring-the-client"></a>
## 配置客户端

您的应用程序发送的每个请求，无论是从`httpclient.Get`开始还是从您服务中的模板开始，都会通过您的应用程序的客户端。共享一个客户端可以让应用程序中的请求重用其连接、默认超时和钩子。客户端从这些默认值开始，这对于大多数应用程序来说都很好：

| 设置 | 默认 |
| --- | --- |
| 超时 | 30秒 |
| 连接超时 | 10秒 |
| 重定向 | 最多 10 个 |
| `User-Agent` | `Laravel-Go/`以及框架的版本 |

要为每个请求更改这些设置，请在`bootstrap/app.go`中的`laravel.Options`中设置`HTTP`。您的函数接收 Laravel 的客户端并返回您的应用程序使用的客户端：

```go
HTTP: func(client *httpclient.Client) *httpclient.Client {
	return client.
		Timeout(10 * time.Second).
		ConnectTimeout(5 * time.Second).
		UserAgent("Acme/1.0").
		BeforeSending(func(req *http.Request) error {
			req.Header.Set("X-Tenant", "acme")

			return nil
		}).
		AfterResponse(func(res *httpclient.Response) {
			slog.Debug("API response", "status", res.Status)
		})
},
```

构建从您收到的客户端返回的客户端，而不是从`httpclient.New`返回的客户端，因此您的测试仍然可以模拟其请求。

钩子让您可以检查或更改通过客户端传递的每个请求和响应。 `BeforeSending` 在发送每次尝试之前，钩子按照您添加它们的顺序运行，并且返回错误的钩子会使请求失败。 `AfterResponse`钩子可以看到每个返回的响应，包括对每个重试尝试的响应以及测试中的模拟响应。如果钩子对主体进行签名，则用`req.GetBody`读取主体，因此请求仍然有其主体要发送。

如果`BeforeSending`钩子只适用于一个 API，例如添加凭据的钩子，请在更改请求之前检查请求的 URL：

```go
client.BeforeSending(func(req *http.Request) error {
	if req.URL.Host == "api.example.com" {
		req.Header.Set("Authorization", "Bearer secret")
	}

	return nil
})
```

<a name="transport-options"></a>
### 交通选择

如果 API 需要代理、私有 CA 或客户端证书等连接选项，请向`Transport`传入配置了这些选项的自定义`*http.Transport`。`Transport`也接受包装了其他传输实现的`http.RoundTripper`，例如记录指标的包装器。若要更改客户端处理重定向的方式，请为`CheckRedirect`提供策略，其用法与`http.Client`的`CheckRedirect`字段相同。若要禁用重定向，请返回`http.ErrUseLastResponse`：

```go
transport := http.DefaultTransport.(*http.Transport).Clone()
transport.TLSClientConfig = &tls.Config{RootCAs: pool}

api := httpclient.Transport(transport).CheckRedirect(func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
})
```

除了应用程序的其余请求之外，具有自己的传输的客户端保留自己的连接。

<a name="dedicated-clients"></a>
### 专用客户端

有时，单个集成需要自己的`User-Agent`、更长的超时、私有证书或您不希望在每个请求上都使用的重定向策略。在这些情况下，从`httpclient`包的功能构建专用客户端，并从中发送该集成的请求。

由于具有自己的传输的客户端保留自己的连接，因此不要在每个处理函数内构建一个连接。相反，在你的[服务](services.md)中构建一次，然后在需要的地方读取它：

```go
// services/services.go
type Services struct {
	Reports *httpclient.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Reports: httpclient.BaseURL("https://reports.example.com").
			Timeout(60 * time.Second).
			UserAgent("Acme Reports/1.0").
			EnsureSuccessful(),
	}
}
```

```go
func Monthly(r *web.Request) *web.Response {
	res, err := services.From(r).Reports.Get(r, "/monthly")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Text())
}
```

即使请求通过专门的客户端，您的[测试](#testing)仍然会模拟它们。

<a name="logging"></a>
## 日志

每个请求都会记录一个`debug`行，显示其方法、URL、状态和`duration_ms`或失败的错误。要查看这些线，请设置`LOG_LEVEL=debug`。日志和错误消息中的 URL 忽略了 API 密钥经常出现的凭据和查询字符串。

当您[导出痕迹](tracing.md#traces-across-services)时，每个请求及其重试形成一个跨度。每次尝试都会发送 W3C `traceparent` 标头，以便您调用的服务可以加入跟踪。

<a name="testing"></a>
## 测试

<a name="faking-responses"></a>
### 模拟响应

您的测试不应等待其他服务或对真实卡进行收费。 `httpclienttest.New`在您的测试应用程序中安装测试替身产品。测试替身程序会在不接触网络的情况下回答您的应用程序的请求，并记录您的断言的每个请求。默认情况下，每个请求都会得到一个空的`200`：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/httpclienttest"

	"app/tests"
)

func TestShowsAGitHubProfile(t *testing.T) {
	client := tests.New(t)
	github := httpclienttest.New(client)

	client.Get("/profile").AssertOK()

	github.AssertSentCount(1)
}
```

每个测试应用都有独立的测试替身，并行测试之间不会共享。同一客户端第二次调用`httpclienttest.New`会导致测试失败；要测试多个 API，请在同一个替身上分别配置匹配规则。通过`client.Context()`直接发出的请求也会由这个替身响应，例如直接调用队列任务的`Handle`时。

要模拟特定 URL，请将 URL 模式传递给`Respond`。模式可以匹配 URL 中的任何位置，并且`*`匹配任何内容。每个请求都会得到与其匹配的第一个模式的答案。 `httpclienttest.Status`、`Text`、`JSON`做出响应，`WithStatus`、`WithHeader`、`WithBody`更改响应：

```go
github := httpclienttest.New(client).
	Respond("api.github.com/users/*", httpclienttest.JSON(map[string]string{
		"login": "taylorotwell",
		"name":  "Taylor Otwell",
	})).
	Respond("api.stripe.com/*", httpclienttest.JSON(map[string]string{
		"error": "card_declined",
	}).WithStatus(402)).
	Respond("example.com/health", httpclienttest.Status(503)).
	Respond("*", httpclienttest.Text("Hello World"))
```

要测试无法访问主机时会发生什么情况，请使用`httpclienttest.FailedConnection()`。与其模式匹配的请求失败并显示`*httpclient.ConnectionError`：

```go
github := httpclienttest.New(client).Respond("api.github.com/*", httpclienttest.FailedConnection())
```

模拟的请求会像真实请求一样通过客户端的钩子并重试，但它们在重试之间不会等待。

> [!NOTE]
> 测试替身只响应通过 Laravel HTTP 客户端发送的请求。自行发出请求的库（例如使用独立`http.Client`的 SDK）不会被拦截。要让这类库访问测试启动的服务器，请参阅测试指南的[替换依赖项](testing.md#replacing-dependencies)。

<a name="response-sequences"></a>
### 响应序列

要测试重试代码，您可能希望 URL 失败几次然后成功。 `httpclienttest.NewSequence`依次给每个请求下一个答案：

```go
github := httpclienttest.New(client).Respond("api.github.com/*", httpclienttest.NewSequence(
	httpclienttest.FailedConnection(),
	httpclienttest.Status(503),
	httpclienttest.JSON(map[string]string{"login": "taylorotwell"}),
))
```

一旦序列用完，其请求就会失败并返回`httpclient.ErrNotFaked`。要继续回答，请为以后的每个请求提供`WhenEmpty`答案。 `WhenEmpty`接受任何答案，例如响应、`FailedConnection()`或[`AnswerFunc`](#fake-callbacks)：

```go
httpclienttest.NewSequence(httpclienttest.Text("Hello World")).
	WhenEmpty(httpclienttest.JSON(map[string]string{"error": "not_found"}).WithStatus(404))
```

<a name="fake-callbacks"></a>
### 模拟回调

有时答案取决于请求，例如取决于请求发送的令牌的状态。使用`httpclienttest.AnswerFunc`，其函数接收请求并返回任意答案：

```go
api := httpclienttest.New(client).Respond(
	"api.example.com/*",
	httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
		if req.HasHeader("Authorization", "Bearer secret") {
			return httpclienttest.Status(200)
		}

		return httpclienttest.Status(401)
	}),
)
```

该函数可以检查请求的任何部分，并使用与断言相同的[`Request` 字段和方法](#inspecting-requests)。

<a name="faking-streamed-responses"></a>
### 模拟流式响应

测试替身会回答`Stream`，就像它回答其他请求一样。要模拟服务器发送的事件流，请为响应提供事件流格式的正文。例如，这个测试模拟了OpenAI对[聊天处理函数](#server-sent-events)的回复。处理函数将每个回复作为其自己的事件发送到浏览器，因此测试会查找每个事件的`data:`行：

```go
func TestChatRepliesStream(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("api.openai.com/*", httpclienttest.Text(
		"data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n"+
			"data: {\"choices\":[{\"delta\":{\"content\":\"lo!\"}}]}\n\n"+
			"data: [DONE]\n\n",
	).WithHeader("Content-Type", "text/event-stream"))

	client.Get("/chat").AssertOK().AssertSee("data: Hel").AssertSee("data: lo!")
}
```

<a name="inspecting-requests"></a>
### 检查请求

测试替身记录您的应用程序发送的每个请求，包括每次重试。 `AssertSent`采用一个接收每个请求的函数，并在该函数针对至少一个请求返回`true`时传递：

```go
github.AssertSent(func(req *httpclienttest.Request) bool {
	return req.Method == http.MethodPost &&
		req.URL == "https://example.com/users" &&
		req.HasHeader("X-Tenant", "acme") &&
		req.Data()["name"] == "Taylor"
})

github.AssertNotSent(func(req *httpclienttest.Request) bool {
	return strings.Contains(req.URL, "/posts")
})
github.AssertSentCount(5)
github.AssertNothingSent()
```

`*httpclienttest.Request`在`AssertSent`函数和[模拟回调](#fake-callbacks)中保存整个请求：

| 字段或方法 | 描述 |
| --- | --- |
| `Method` | HTTP方法，如`GET` |
| `URL` | 完整 URL，包括基础 URL 和查询字符串 |
| `Header` | 每个标题，作为`http.Header` |
| `HasHeader(name, value)` | 标头是否以完全相同的值发送 |
| `Body` | 原始本体，如`[]byte` |
| `Data()` | 一个 JSON 对象主体或表单的字段，作为`map[string]any` |
| `JSON[T]()` | 将 JSON 正文解码为您自己的类型 |
| `Files` | 附加到多部分表单的文件 |
| `HasFile(field, name)` | 是否在该表单字段下附加了具有该文件名的文件 |

例如，检查分片上传`HasFile`：

```go
github.AssertSent(func(req *httpclienttest.Request) bool { return req.HasFile("report", "q3.pdf") })
```

对于其他检查，`Sent()`返回每个请求。 `Recorded()`将每个请求与其假响应配对，对于没有得到响应的请求，假响应为零：

```go
recorded := github.Recorded()
if recorded[0].Response.Status != 500 {
	t.Errorf("the first request got %d", recorded[0].Response.Status)
}
```

<a name="stray-requests"></a>
### 杂散请求

没有模式匹配的请求会得到一个空的`200`。为了确保您的测试模拟它期望的每个请求，请致电`PreventStrayRequests`。没有模式匹配的请求会失败并显示`httpclient.ErrNotFaked`，并且错误会指定请求的方法和 URL：

```go
github := httpclienttest.New(client).
	Respond("api.github.com/*", httpclienttest.JSON(map[string]string{"login": "taylorotwell"})).
	PreventStrayRequests()
```

要让某些请求通过网络，例如对测试启动的服务器的请求，请允许其 URL 模式带有`AllowStrayRequests`。这也是测试中途停止或中断的流的方法：

```go
server := httptest.NewServer(handler)
t.Cleanup(server.Close)

github := httpclienttest.New(client).
	Respond("api.github.com/*", httpclienttest.JSON(map[string]string{"login": "taylorotwell"})).
	AllowStrayRequests(server.URL + "/*")
```
