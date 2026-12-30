# 测试

- [简介](#introduction)
- [编写测试](#writing-tests)
    - [运行测试](#running-tests)
- [配置您的测试](#configuring-your-tests)
- [发送请求](#making-requests)
    - [命名路由](#named-routes)
    - [自定义请求标头](#customizing-request-headers)
    - [发送输入](#sending-input)
    - [上传文件](#uploading-files)
    - [Cookie 和会话](#cookies-and-sessions)
    - [充当用户](#acting-as-a-user)
    - [跟随重定向](#following-redirects)
    - [重定向回来](#redirecting-back)
- [可用的断言](#available-assertions)
    - [状态断言](#status-assertions)
    - [重定向断言](#redirect-assertions)
    - [标头和下载断言](#header-and-download-assertions)
    - [内容断言](#content-assertions)
    - [验证断言](#validation-assertions)
    - [直接检查响应](#inspecting-responses-directly)
- [测试 JSON API](#testing-json-apis)
    - [链式 JSON 断言](#fluent-json-assertions)
- [测试Inertia页面](#testing-inertia-pages)
- [测试视图](#testing-views)
- [测试页面元数据](#testing-head-metadata)
- [测试错误](#testing-errors)
- [测试数据库](#testing-the-database)
    - [刷新数据库](#refreshing-the-database)
    - [为数据库数据填充](#seeding-the-database)
    - [数据库断言](#database-assertions)
- [测试替身](#fakes)
- [替换依赖项](#replacing-dependencies)
- [时间旅行](#time-travel)
- [直接调用你的代码](#calling-your-code-directly)
- [测试控制台命令](#testing-console-commands)

<a name="introduction"></a>
## 简介

Laravel 在构建时就考虑到了测试。您可以通过应用程序的中间件、路由和处理函数发送 HTTP 请求，而无需启动服务器，然后用几行代码检查响应：

```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK()
}
```

在此测试中，`tests.New`构建您的应用程序并为其返回一个客户端。 `Get`通过中间件、路由和错误处理发送`GET`请求，就像来自浏览器的请求一样，`AssertOK`检查`200`状态代码。大多数测试应该如下所示，因为发送请求的测试会一起检查您的路由、中间件和处理函数。

当处理函数启动[背景工作](context.md#background-work)时，一旦工作完成，请求就会返回，因此测试可以检查工作做了什么。

<a name="writing-tests"></a>
## 编写测试

Laravel 测试是普通的 Go 测试，因此您可以使用已经使用的工具来运行它们。测试是一个名称以`Test`开头的函数，位于一个名称以`_test.go`结尾的文件中。

您的应用程序的测试位于`feature_test`包的`tests/feature`目录中。新申请以`tests/feature/welcome_test.go`开头，检查欢迎页面。在其旁边为您的申请的每个部分添加一个文件，例如为您的帖子添加`posts_test.go`。每个测试都会使用`tests.New`构建您的应用程序，其中`tests/tests.go`定义：

```go
package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
```

`laraveltest.New`按照`main.go`的方式构建应用程序，从[`bootstrap.Options`](structure.md#configuring-your-application)开始，包括您的[服务](services.md)。 `with`中的每个选项都会改变一次测试的申请，例如[`laraveltest.FakeDisk("public")`](filesystem.md#testing)。您的应用程序的`tests.New`添加了[`RefreshDatabase`](#refreshing-the-database)，因此每个测试都有自己的数据库。将每个测试需要的内容保留在`tests.New`中，因此每个测试仅命名其更改的内容。对您的任务、监听器和命令的测试也使用`tests.New`，因此它们也属于`tests/feature`。

仅计算值的代码（例如为订单定价的函数）不需要应用程序。在同一个包中，在代码旁边使用简单的 Go 测试对其进行测试：

```go
package orders

import "testing"

func TestShippingIsFreeOverFiftyDollars(t *testing.T) {
	if got := Shipping(Order{Subtotal: 6000}); got != 0 {
		t.Errorf("shipping was %d, want 0", got)
	}
}
```

当断言失败时，它会报告测试失败，以及它所期望的内容和得到的响应，然后测试继续进行。每个断言都会返回响应，因此您可以将它们链接起来：

```go
client.Get("/").AssertOK().AssertSee("Laravel").AssertHeader("Content-Type", "text/html; charset=utf-8")
```

每次调用`tests.New`都会构建一个新的应用程序，该应用程序具有自己的服务、时钟、会话和配置，因此一个测试无法更改另一个测试所看到的内容，并且测试可以与`t.Parallel()`并行运行。

<a name="running-tests"></a>
### 运行测试

使用 Go 的测试运行器运行测试。要仅运行其中一些，请命名包并传递与部分名称匹配的模式：

```shell
go test ./...

go test ./tests/feature -run Invitations
```

受测试的应用程序会记录到测试中，因此失败的测试会显示它发送的每个请求以及应用程序报告的每个错误。通过`-v`也可以看到通过测试的日志。在您的 CI 服务器上，添加`-race`以使用 Go 的竞争检测器运行测试，该检测器会查找无锁共享数据的处理函数。

<a name="configuring-your-tests"></a>
## 配置您的测试

`laraveltest.New`读取`.env`文件（优先考虑shell中设置的变量），将`APP_ENV`设置为`testing`，并应用`tests/tests.go`中`laraveltest.Env`传递的覆盖。 `tests/tests.go`不覆盖`.env`中的任何变量，例如`DATABASE_URL`或您应用程序自己的API密钥，照常生效。

如果`.env`中的变量丢失或为空，例如 CI 中的`APP_KEY`没有`.env`文件，`laraveltest.New`将填充新的`APP_KEY`以及`tests/tests.go`设置的相同快速内存回退，以便您的测试仍然运行。

若要为所有测试修改环境变量，请在 `tests/tests.go` 的 `laraveltest.Env` 中添加或编辑对应项。若希望使用 `.env` 的值，例如使用其中配置的 Redis 缓存，请删除 `tests/tests.go` 中对应的覆盖项。

您也可以在项目根目录中创建一个`.env.testing`文件。当`.env.testing`存在时，`laraveltest.New`读取它而不是`.env`，并且`tests/tests.go`中的覆盖仍然适用于它。

要覆盖一次测试的变量，请将`laraveltest.Env`传递给`tests.New`。后面的`laraveltest.Env`选项位于前面的选项之上，它们配置 Laravel 的设置以及您的[服务](services.md)和[包](packages.md#testing-packages)读取的设置。例如，此测试在生产运行时检查调试模式关闭的页面：

```go
func TestErrorsHideTheirDetailsInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_DEBUG": "false",
	}))

	client.Get("/reports/broken").AssertStatus(500).AssertDontSee("connection refused")
}
```

相同的选项设置您自己的服务从`services.New`中的`env`读取的变量：

```go
func TestPricesAreShownInEuros(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BILLING_CURRENCY": "eur",
	}))

	client.Get("/pricing").AssertSee("€")
}
```

传递一个空字符串，例如`"STRIPE_KEY": ""`，以清除单个测试中继承自`.env`的变量。

<a name="making-requests"></a>
## 发送请求

客户端对于每个 HTTP 方法都有一个方法。每个都采用一个路径，其中可能包含一个查询字符串，并返回一个`*webtest.Response`用于链接[断言](#available-assertions)：

```go
func TestPostsAreListed(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts?page=2").AssertOK().AssertSee("Posts")
}
```

`Post`、`Put`、`Patch`采取形式发送，`Delete`、`Head`只采取路径。客户端在每个请求中发送`Sec-Fetch-Site: same-origin`，就像浏览器对您自己的页面所做的那样，因此其请求在没有令牌的情况下传递[跨站请求伪造保护](csrf.md)。

<a name="named-routes"></a>
### 命名路由

用 `client.GetRoute` 访问命名路由。只有一个参数的路由可以直接传入模型或其键值。若只需生成 URL，请使用 `client.Route`、`client.SignedRoute` 或 `client.TemporarySignedRoute`。路由名或参数无效时，这些方法都会使测试失败。

```go
post := client.Create(factories.Post)

client.GetRoute("posts.show", &post).AssertOK()

link := client.TemporarySignedRoute("invitations.accept", time.Hour, &invitation)
client.Get(link).AssertOK()
```

也可以显式指定参数名，例如 `client.GetRoute("posts.show", "post", &post)` 或 `client.Route("posts.show", "post", &post)`。测试客户端支持与 `urls.Route` 相同的[路由参数](urls.md#route-parameters)，包括多个模型。例如，传入 `Post` 和 `Comment` 访问 `/posts/{post}/comments/{comment}`。

```go
client.GetRoute("comments.show", &post, &comment).AssertOK()
```

<a name="customizing-request-headers"></a>
### 自定义请求标头

`WithHeader`返回一个在每个请求中发送标头的客户端：

```go
client.WithHeader("Accept-Language", "fr").Get("/").AssertSee("Bienvenue")
```

要使用不记名令牌验证 API 请求，请调用`WithToken`，这会设置`Authorization`标头：

```go
client.WithToken("test-token").GetJSON("/api/user").AssertOK()
```

`WithHeader`或`WithToken`返回的客户端与其来自的客户端共享其cookie，因此您可以为单个请求添加标头而不会丢失会话。

请求来自地址`192.0.2.1`。要从其他 IP 地址发送它们，例如当您测试[可信代理](middleware.md#trusting-proxies)或[速率限制](rate-limiting.md#testing)时，请使用`WithIP`：

```go
client.WithIP("203.0.113.7").Post("/login", nil).AssertRedirect("/login")
```

<a name="sending-input"></a>
### 发送输入

`Post`、`Put`和`Patch`发送表单，就像浏览器提交表单一样，因此验证失败的表单会重定向回来并显示错误。表单是`url.Values`，表单字段的标准库类型，`nil`不发送任何输入。要将 JSON 发送到 API，请使用`PostJSON`、`PutJSON`或`PatchJSON`，其中[测试 JSON API](#testing-json-apis)涵盖：

```go
func TestUsersCanSignUp(t *testing.T) {
	client := tests.New(t)

	client.Post("/sign-up", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"taylor@laravel.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
	}).AssertRedirect("/dashboard")

	client.PostJSON("/api/users", map[string]any{"name": "Abigail", "email": "abigail@laravel.com"}).
		AssertCreated()
}
```

要完全按照您编写的方式发送原始正文（例如签名的 Webhook 负载），请使用`PostBody`、`PutBody`或`PatchBody`以及内容类型和字节：

```go
client.WithHeader("Stripe-Signature", signature).
	PostBody("/webhooks/stripe", "application/json", []byte(`{"type": "invoice.paid"}`)).
	AssertOK()
```

对于任何其他 HTTP 方法或自定义请求设置，请使用`httptest.NewRequest`构建`*http.Request`并使用`Do`发送：

```go
request := httptest.NewRequest("POST", "/webhooks/stripe", strings.NewReader(`{"type": "invoice.paid"}`))
request.Header.Set("Content-Type", "application/json")

client.Do(request).AssertOK()
```

<a name="uploading-files"></a>
### 上传文件

要测试文件上传，请调用`Upload`，它会在`POST`请求中发送一个多部分表单，其中包含您提供的字段和文件。 `webtest.File`命名表单字段、文件和文件内容，您可以从`testdata`目录中的固定装置中读取它们：

```go
png, err := os.ReadFile("testdata/avatar.png")
if err != nil {
	t.Fatal(err)
}

client.Upload("/profile/avatar", url.Values{"caption": {"Me"}}, webtest.File{
	Field:   "avatar",
	Name:    "avatar.png",
	Content: png,
}).AssertRedirect("/profile")
```

要测试大小限制或图像上传而不在存储库中保留固定文件，请使用`webtest.FakeFile(field, name, kilobytes)`（生成该大小的文件）或`webtest.FakeImage(field, name, width, height)`（生成这些尺寸的有效 PNG）：

```go
client.Upload("/profile/avatar", nil, webtest.FakeImage("avatar", "avatar.png", 640, 480)).
	AssertRedirect("/profile")

client.Upload("/documents", nil, webtest.FakeFile("document", "report.pdf", 6000)).
	AssertInvalid("document")
```

由于`FakeFile`用零填充文件，因此检查文件包含内容的验证规则（例如`rule.Image`和`rule.Mimes`）将拒绝它。

<a name="cookies-and-sessions"></a>
### Cookie 和会话

客户端会保留收到的 cookie，并与以后的请求一起发送它们，就像浏览器一样。因此，一个测试可以跟踪访问者的多个请求，并且会话从每个请求延续到下一个请求：

```go
func TestTheCartRemembersItsItems(t *testing.T) {
	client := tests.New(t)

	client.Post("/cart", url.Values{"product": {"42"}}).AssertRedirect("/cart")

	client.Get("/cart").AssertOK().AssertSee("1 item")
}
```

每个测试开始时都没有会话。要使用其中已有的数据（例如先前页面存储的优惠券）启动一个，请致电`WithSession`。然后使用`AssertSessionHas`和`AssertSessionMissing`查看handler存储的内容或[闪烁](session.md#flash-data)：

```go
client.WithSession(map[string]any{"coupon": "WELCOME10"}).
	Post("/checkout", nil).
	AssertRedirect("/orders").
	AssertSessionHas("status", "Order placed!").
	AssertSessionMissing("coupon")
```

会话密钥可以使用点符号，例如`settings.theme`。使用`AssertSessionPresent`仅检查某个键是否有值，或者使用`AssertSessionWhere`使用您自己的函数检查值，其参数类型是读取值的类型：

```go
client.Post("/cart", url.Values{"product": {"7"}}).
	AssertSessionPresent("cart").
	AssertSessionWhere("cart", func(cart []int) bool { return slices.Contains(cart, 7) })
```

会话断言仅对运行会话中间件的路由起作用，例如`routes/web.go`中的路由。

要发送您自己的 cookie，请使用其纯值调用`WithCookie`，即使路由[加密它的cookie](cookies.md#cookies-and-encryption)也是如此。在响应中，`AssertCookie`在加密之前检查应用程序设置的 cookie 值，`AssertCookieExpired`检查响应是否删除了 cookie。 `AssertCookiePresent`和`AssertCookieMissing`检查响应是否设置了cookie：

```go
client.WithCookie("theme", "dark").Get("/").AssertSee("dark")

client.Post("/theme", url.Values{"theme": {"dark"}}).AssertCookie("theme", "dark")

client.Post("/tour/dismiss", nil).AssertCookieExpired("tour")
```

客户端充当一个浏览器。您使用`WithHeader`、`WithCookie`、`From`或`ActingAs`创建的每个客户端都会共享其 cookie，从而共享其会话。要关注第二位访客或第二台设备上的同一用户，请拨打`NewBrowser`。它返回同一应用程序的客户端，具有相同的数据库、时钟和模拟品，但具有自己的 cookie jar。例如，此测试检查更改密码是否使用户在其他设备上注销：

```go
func TestChangingThePasswordLogsOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taylor@laravel.com" })
	login := url.Values{"email": {"taylor@laravel.com"}, "password": {"password"}}

	laptop := client
	laptop.Post("/login", login).AssertAuthenticated()
	phone := client.NewBrowser()
	phone.Post("/login", login).AssertAuthenticated()

	laptop.Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertValid()

	laptop.Get("/dashboard").AssertOK()
	phone.Get("/dashboard").AssertRedirect("/login")
}
```

第二次调用`tests.New`不会为您提供第二个浏览器。它构建一个单独的应用程序，拥有自己的加密密钥、数据库事务和时钟。

<a name="acting-as-a-user"></a>
### 充当用户

应用程序的大多数页面都是针对登录用户的，例如仪表板。要以用户身份发送请求，请创建一个带有[工厂](factories.md)的请求并将其传递给`ActingAs`，这将返回一个其请求是该用户的客户端：

```go
package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersSeeTheirDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK()
}
```

要在登录、注册或注销请求后检查谁登录，请使用`AssertAuthenticated`、`AssertAuthenticatedAs(&user)`或`AssertGuest`。他们读取请求留下的会话，因此以`ActingAs`发送的请求将被视为访客请求，除非您的处理函数将用户登录。您工厂的用户拥有密码`password`：

```go
client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
	AssertRedirect("/dashboard").
	AssertAuthenticatedAs(&user)

client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
	AssertGuest()
```

如需了解更多信息，请查看认证指南的[测试](authentication.md#testing)部分。

<a name="following-redirects"></a>
### 跟随重定向

表单通常会通过重定向进行响应，访问者会看到重定向所指向的页面。客户端像浏览器一样遵循每个重定向：它使用收到的 cookie 发送一个`GET`请求，因此一个请求会检查这两个步骤。 `AssertRedirect`检查你发送的请求重定向到哪里，以及检查访问者登陆的页面后的断言，包括其[一次性消息](session.md#flash-data)：

```go
client.Post("/posts", url.Values{"title": {"Hello"}}).
	AssertRedirect("/posts").
	AssertOK().
	AssertSee("Post created!")
```

在客户端遵循其重定向之前，验证和会话断言会在您发送的请求离开会话时读取会话，因此它们仍然会看到它闪烁的错误和数据。

客户端在重定向到另一个站点（例如支付提供商的结账）时停止，并返回该重定向供您使用`AssertRedirect`进行检查。要检查重定向本身的状态或标头，请使用`WithoutRedirects`发送请求：

```go
client.WithoutRedirects().Post("/posts", url.Values{"title": {"Hello"}}).
	AssertFound().
	AssertHeader("Location", "/posts")
```

<a name="redirecting-back"></a>
### 重定向回来

验证失败的表单会将浏览器发送回其来源页面，并将错误暂存到会话及其发送的输入。用`From`告诉测试客户端请求来自哪个页面，然后用`AssertRedirectBackWithErrors`检查重定向：

```go
func TestSignUpsNeedAValidEmail(t *testing.T) {
	client := tests.New(t)

	form := url.Values{"name": {"Taylor"}, "email": {"taylor"}, "password": {"secret123"}}

	client.From("/sign-up").Post("/sign-up", form).
		AssertRedirectBackWithErrors("email").
		AssertSessionHasInput("email", "taylor").
		AssertSessionMissingInput("password")
}
```

`From`设置请求的`Referer`标头。 `AssertRedirectBack`仅检查重定向，`AssertRedirectBackWithoutErrors`还检查验证是否通过。 `AssertSessionHasInput`检查下一页表单显示的[上次提交的输入](validation.md#errors-and-old-input)，密码字段永远不会闪烁。

<a name="available-assertions"></a>
## 可用的断言

对响应的每个断言都会返回响应，因此您可以将多个检查链接在一起。除了下面的断言之外，专门的部分还包括[cookie 和会话](#cookies-and-sessions)、[身份认证](#acting-as-a-user)、[JSON](#testing-json-apis)、[Inertia](#testing-inertia-pages)、[视图](#testing-views)、[页面元数据](#testing-head-metadata)和[错误](#testing-errors)。

<a name="status-assertions"></a>
### 状态断言

将`AssertStatus`与状态代码一起使用，或调用常见 HTTP 状态的指定断言之一：

```go
client.Get("/posts").AssertOK()
client.PostJSON("/api/posts", map[string]any{"title": "Hello"}).AssertCreated()
client.Delete("/api/posts/1").AssertNoContent()
client.Get("/missing").AssertNotFound()
client.Get("/custom").AssertStatus(http.StatusTeapot)
```

| 断言 | 断言 |
| --- | --- |
| `AssertStatus(status)` | 确切的状态代码 |
| `AssertOK()`, `AssertCreated()`, `AssertAccepted()`, `AssertNoContent()` | 主体为空的`200`、`201`、`202`或`204` |
| `AssertSuccessful()`, `AssertClientError()`, `AssertServerError()` | 任意`2xx`、`4xx`、`5xx`状态 |
| `AssertBadRequest()`, `AssertUnauthorized()`, `AssertPaymentRequired()`, `AssertForbidden()`, `AssertNotFound()` | A`400`、`401`、`402`、`403`或`404` |
| `AssertMethodNotAllowed()`, `AssertNotAcceptable()`, `AssertRequestTimeout()`, `AssertConflict()`, `AssertGone()` | A`405`、`406`、`408`、`409`或`410` |
| `AssertUnsupportedMediaType()`, `AssertUnprocessable()`, `AssertFailedDependency()`, `AssertTooManyRequests()` | A`415`、`422`、`424`或`429` |
| `AssertInternalServerError()`, `AssertServiceUnavailable()` | A`500`或`503` |

<a name="redirect-assertions"></a>
### 重定向断言

要检查请求重定向到的位置，请将路径或 URL 传递给`AssertRedirect`。要检查它是否重定向到命名路由，请将`AssertRedirectToRoute`与路由的名称和参数一起使用，就像[`urls.Route`](urls.md)使用它们一样。 `AssertRedirectToSignedRoute`还检查该 URL 是否具有未过期的有效[签名](urls.md#signed-urls)：

```go
client.Post("/posts", url.Values{"title": {"Hello"}}).AssertRedirect("/posts")

client.Post("/orders", url.Values{"plan": {"pro"}}).AssertRedirectToRoute("orders.show", "order", 1)

client.Post("/invitations", url.Values{"email": {"abigail@laravel.com"}}).
	AssertRedirectToSignedRoute("invitations.accept", "invitation", 7)
```

| 断言 | 断言 |
| --- | --- |
| `AssertRedirect(location)`, `AssertRedirectContains(text)` | 您发送的请求重定向到路径或 URL，或者包含文本的位置 |
| `AssertRedirectToRoute(name, params...)` | 重定向到指定的路由 |
| `AssertRedirectToSignedRoute(name, params...)` | 重定向到指定路由的有效[签名网址](urls.md#signed-urls) |
| `AssertRedirectBack()`, `AssertRedirectBackWithErrors(fields...)`, `AssertRedirectBackWithoutErrors()` | 重定向回请求来源的页面[来自](#redirecting-back) |
| `AssertMovedPermanently()`, `AssertFound()`, `AssertNotModified()`, `AssertTemporaryRedirect()`, `AssertPermanentRedirect()` | A`301`、`302`、`304`、`307`或`308`，您只能看到[不遵循重定向](#following-redirects) |

<a name="header-and-download-assertions"></a>
### 标头和下载断言

要检查响应的标头，或者响应下载文件，请使用标头并下载断言：

```go
client.Get("/api/posts").
	AssertHeader("X-Request-Id", "req_123").
	AssertHeaderContains("Cache-Control", "no-store").
	AssertHeaderPresent("ETag").
	AssertHeaderMissing("X-Powered-By")

client.Get("/invoices/1/download").AssertOK().AssertDownload("invoice-1.pdf")
```

| 断言 | 断言 |
| --- | --- |
| `AssertHeader(key, value)`, `AssertHeaderContains(key, text)` | 标头的确切值或其一部分 |
| `AssertHeaderPresent(key)`, `AssertHeaderMissing(key)` | 响应有或没有标题 |
| `AssertDownload(name)` | 响应下载一个名为 |

<a name="content-assertions"></a>
### 内容断言

要检查响应正文中的文本或 HTML，请使用内容断言：

```go
client.Get("/posts").
	AssertOK().
	AssertSee("Taylor's Post").
	AssertDontSee("Draft Post").
	AssertSeeInOrder("First Post", "Second Post").
	AssertSeeHTML("<h1>Posts</h1>")
```

| 断言 | 断言 |
| --- | --- |
| `AssertSee(text)`, `AssertDontSee(text)` | 正文包含文本或不包含文本，如书面形式或模板转义它 |
| `AssertSeeInOrder(texts...)` | 正文按顺序包含文本 |
| `AssertSeeText(text)`、`AssertDontSeeText(text)` | 正文是否包含指定文本。比较前会去除标签、解码字符引用并合并空白。要断言某段 HTML 不存在，请使用 `AssertDontSeeHTML`。 |
| `AssertSeeTextInOrder(texts...)` | 正文是否按顺序包含各段文本。 |
| `AssertSeeHTML(markup)`, `AssertDontSeeHTML(markup)` | 正文包含的标记与所写的完全一致，或者不包含 |

<a name="validation-assertions"></a>
### 验证断言

要检查哪些字段未通过验证或通过验证，请使用验证断言。他们从`422` JSON 响应中读取错误，或者从发回表单时的会话中读取错误：

```go
client.Post("/sign-up", url.Values{"name": {"Taylor"}, "email": {"not-an-email"}}).
	AssertInvalid("email", "password").
	AssertValid("name").
	AssertInvalidMessage("email", "valid email")

client.Post("/settings/password", url.Values{"password": {"short"}}).
	AssertInvalidIn("password", "password")
```

| 断言 | 断言 |
| --- | --- |
| `AssertInvalid(fields...)` | 验证失败，每个字段都出现错误 |
| `AssertValid(fields...)` | 所有字段都没有错误，或者没有字段，验证已通过 |
| `AssertInvalidMessage(field, text)` | 该字段的错误消息之一包含文本 |
| `AssertInvalidIn(bag, fields...)`, `AssertInvalidMessageIn(bag, field, text)`, `AssertValidIn(bag, fields...)` | 对于将错误放在[命名袋](validation.md#pages-with-several-forms)中的表单，进行相同的检查 |

<a name="inspecting-responses-directly"></a>
### 直接检查响应

对于没有断言覆盖的检查，读取响应的`Status`、`Header`和`Body`字段，并用`t.Errorf`报告，就像在任何 Go 测试中一样。 `Cookie(name)`返回响应设置的cookie，保存其解密值，`JSON[T]()`将主体解码为`T`类型的值。 `Request`字段保存您的应用程序看到的请求，例如回答哪条路由：

```go
res := client.Get("/users/7").AssertOK()

if name := res.Request.Route().Name; name != "users.show" {
	t.Errorf("the route was %q", name)
}

t.Log(res.Body)
```

仅当测试失败或将`-v`传递到`go test`时，Go 才会显示测试记录的内容。

<a name="testing-json-apis"></a>
## 测试 JSON API

`GetJSON` 发送要求返回 JSON 的 `GET` 请求。`PostJSON`、`PutJSON` 和 `PatchJSON` 还会将传入的结构体或映射等值编码为 JSON 请求体。`DeleteJSON` 发送要求返回 JSON 的 `DELETE` 请求，也可以附带 JSON 请求体。

`AssertJSON`检查主体是否包含值。将结构镜像到您关心的字段，Laravel 会忽略您未提及的对象的键，例如`id`、`email`或`meta`，以及列表中您给出的项目之后的项目。列表中的项目按顺序进行比较，从第一个项目开始。例如，如果`/api/users`返回：

```json
{
	"data": [
		{ "id": 1, "name": "Taylor", "email": "taylor@laravel.com" },
		{ "id": 2, "name": "Abigail", "email": "abigail@laravel.com" }
	],
	"meta": { "total": 2 }
}
```

您只需要提供您想要检查的密钥：

```go
func TestUsersAreListed(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/users").AssertOK().AssertJSON(map[string]any{
		"data": []any{
			map[string]any{"name": "Taylor"},
			map[string]any{"name": "Abigail"},
		},
	})
}
```

断言失败时，JSON首先不同的失败名称，如`data.1.name`。

要通过点路径检查一个值，请调用`AssertJSONPath`。路径的段是对象键和列表索引，因此`data.0.name`读取第一个用户的名称。要计算列表或对象的项目，请使用`AssertJSONCount`，其中路径`""`计算主体本身：

```go
client.GetJSON("/api/users").
	AssertJSONPath("data.0.name", "Taylor").
	AssertJSONCount("data", 2)
```

要使用自己的代码检查值，请将函数传递给`AssertJSONPathWhere`，其参数类型是读取值的类型。要检查路径是否没有值，请使用`AssertJSONMissingPath`：

```go
client.GetJSON("/api/users").
	AssertJSONPathWhere("meta.total", func(total int) bool { return total >= 2 }).
	AssertJSONMissingPath("data.0.password")
```

要匹配整个正文，没有其他键或项目，请使用`AssertExactJSON`或`AssertSimilarJSON`接受任意顺序的列表。

`AssertJSON`从正文顶部开始匹配，`AssertJSONFragment`检查对象是否出现在正文中的任何位置，例如列表中的一个用户，而`AssertJSONMissing`检查它是否出现在任何地方：

```go
client.GetJSON("/api/users").
	AssertJSONFragment(map[string]any{"name": "Taylor", "role": "admin"}).
	AssertJSONMissing(map[string]any{"name": "Jess"})
```

要检查实体的键和嵌套而不固定其值，请使用`AssertJSONStructure`。列表命名所需的键，映射给出每个键值的结构，键`*`给出列表中每个项目的结构：

```go
client.GetJSON("/api/users").AssertJSONStructure(map[string]any{
	"data": map[string]any{"*": []any{"id", "name", map[string]any{"team": []any{"id", "name"}}}},
	"meta": []any{"total"},
})
```

如果结构未命名的键也无法通过测试，请使用`AssertExactJSONStructure`。

要将主体作为您自己的类型使用，请使用`JSON[T]()`对其进行解码，当主体不是该类型的有效 JSON 时，测试将失败。字段仅与与其名称完全相同的键匹配，因此为每个字段指定一个`json`标签：

```go
type usersResponse struct {
	Data []struct {
		Name string `json:"name"`
	} `json:"data"`
}

body := client.GetJSON("/api/users").AssertOK().JSON[usersResponse]()
```

<a name="fluent-json-assertions"></a>
### 链式 JSON 断言

API 响应可以开始发送无人打算发送的字段，例如添加到模型中的敏感列。 `AssertJSONMatches`将主体作为`*webtest.JSON`传递给您的函数，如果主体中的任何键未被选中，则失败，除非您使用`Etc`允许其余键：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestUsersAreShownWithoutTheirPassword(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/users/1").AssertJSONMatches(func(j *webtest.JSON) {
		j.Equals("id", 1).
			Equals("name", "Taylor").
			Missing("password").
			Scope("team", func(team *webtest.JSON) { team.Has("id").Etc() })
	})
}
```

使用`Scope`检查路径上的对象或列表，函数内的路径从那里开始，`First`检查列表的第一项，`Each`检查每个项目，`Etc`允许您不检查的键：

```go
client.GetJSON("/api/users").AssertJSONMatches(func(j *webtest.JSON) {
	j.Count("data", 2).
		First("data", func(user *webtest.JSON) { user.Equals("name", "Taylor").Etc() }).
		Each("data", func(user *webtest.JSON) {
			user.Where("id", func(id int) bool { return id > 0 }).Missing("password").Etc()
		}).
		Etc()
})
```

| 方法 | 断言 |
| --- | --- |
| `Has(path)`, `HasAny(paths...)`, `Missing(path)` | 一条路径有值，其中一条路径有值，或者没有值 |
| `Equals(path, want)` | 路径上的值 |
| `Where(path, check)` | 路径上的值通过您的检查，读取为函数的参数类型 |
| `Contains(path, item)` | 列表或对象具有该项目 |
| `Count(path, n)`, `CountBetween(path, least, most)` | 列表或对象有多少个项目 |
| `Scope(path, check)`, `First(path, check)`, `Each(path, check)` | 路径、列表的第一项或每个项目的值，具有其自己的功能 |
| `Etc()` | 没什么：它允许函数不检查的键 |

<a name="testing-inertia-pages"></a>
## 测试Inertia页面

要测试[Inertia](inertia.md)页面，请使用该页面的组件调用`AssertInertia`，然后使用`AssertProp`和`AssertPropMissing`通过点路径检查其属性：

```go
client.Get("/users/1").
	AssertOK().
	AssertInertia("Users/Show").
	AssertProp("user.name", "Taylor").
	AssertPropMissing("user.password")
```

`AssertPropCount` 检查属性中的元素数量。例如，收到用户列表后，可以先验证长度，再检查第一位用户的数据。

```go
client.Get("/users").
	AssertPropCount("users", 3).
	AssertProp("users.0.name", "Taylor")
```

对于延迟属性、闪现数据、部分重新加载以及用`AssertInertiaMatches`检查每个属性，请查看Inertia指南的[测试页面](inertia.md#testing-pages)部分。

<a name="testing-views"></a>
## 测试视图

渲染[视图](views.md)的响应保留了视图名和处理器传入的数据，因此无需匹配 HTML 就能验证。`AssertViewIs` 检查视图名，`AssertViewHas` 按点号路径读取映射键、结构体导出字段、无参导出方法（如分页器的 `Items`）和切片元素，例如 `Users.0.Name` 或 `Posts.Items.0.Title`。

```go
func TestTheUserListShowsEachUser(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Name = "Taylor" })

	client.Get("/users").
		AssertOK().
		AssertViewIs("users.index").
		AssertViewHas("Users.0.Name", "Taylor")
}
```

要将整个页面与根据您期望的数据呈现的视图进行比较，请使用`AssertRenders`，视图指南的[测试视图](views.md#testing-views)部分对此进行了描述。

<a name="testing-head-metadata"></a>
## 测试页面元数据

要检查页面的[头部元数据](head.md)，例如标题和社交标签，可使用 `AssertTitle`、`AssertMeta` 和 `AssertMetaMissing`。它们会读取 HTML 页面的 `<head>` 或 Inertia 页面的 `head` 属性，同一组测试可用于这两种页面。

```go
client.Get("/posts/1").
	AssertOK().
	AssertTitle("Hello World · Laravel").
	AssertMeta("og:title", "Hello World · Laravel").
	AssertMetaMissing("robots")
```

对于结构化数据、规范 URL 等链接以及头部断言的其余部分，请查看头部指南的[测试头部](head.md#testing-the-head)部分。

<a name="testing-errors"></a>
## 测试错误

为[错误](errors.md)呈现的响应会保留其来源的错误，因此您可以检查错误本身，而不是匹配页面的文本。例如，假设当卡被拒绝时，您的结账处理函数会失败并显示`store.ErrCardDeclined`。 `AssertError`像`errors.Is`一样检查响应的错误，`AssertErrorWhere`像`errors.As`一样找到某种类型的错误，并检查其字段：

```go
client.Post("/checkout", nil).AssertPaymentRequired().AssertError(store.ErrCardDeclined)

client.Post("/checkout", nil).AssertErrorWhere(func(err *store.DeclinedError) bool {
	return err.Reason == "insufficient funds"
})
```

`AssertReported`检查请求[报道](errors.md)是否存在匹配错误，要么是因为请求失败，要么是因为您的代码将其传递给`r.Report`。 `AssertNotReported`检查请求是否报告没有匹配错误，`AssertNothingReported`检查请求是否报告没有任何错误。

当`laravel.Report`报告请求之外的错误（例如来自任务）时，没有响应保留该错误。相反，在客户端调用`AssertReported`，它会检查应用程序在测试期间报告的每个错误。要了解更多信息，请查看错误处理指南的[测试错误](errors.md#testing-errors)部分。

<a name="testing-the-database"></a>
## 测试数据库

注册用户或下订单的测试需要一个包含您的表的数据库，并且之前的测试没有留下任何行。 Laravel 为每个测试提供一个您的迁移构建的数据库，并在测试结束时回滚测试写入的内容。

<a name="refreshing-the-database"></a>
### 刷新数据库

您的应用程序的`tests.New`将`laraveltest.RefreshDatabase`传递到`laraveltest.New`，因此它构建的每个测试都有一个数据库：

```go
package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestPublishingAPostSavesIt(t *testing.T) {
	client := tests.New(t)

	client.Post("/posts", url.Values{"title": {"Hello"}}).AssertRedirect("/posts")

	client.AssertDatabaseHas("posts", db.Values{"title": "Hello"})
}
```

测试不会针对名称为`DATABASE_URL`的数据库运行，因为它们会更改您的开发数据。相反，每个测试包都会借用旁边的测试数据库的编号副本，其他正在运行的包不会使用该副本，因此`go test ./...`可以立即运行您的包。例如，当`DATABASE_URL`为`postgres://postgres@127.0.0.1/laravel`时，测试使用`laravel_test_1`、`laravel_test_2`，依此类推。 `RefreshDatabase`使用`.env`或`.env.testing`文件中的`DATABASE_URL`、您的 shell 环境或`laraveltest.Env`。它在 PostgreSQL 和 MySQL 上创建副本，因此数据库用户需要创建数据库的权限。在 SQLite 上，每个客户端都会在内存中获取一个新数据库。

副本会在测试运行之间保留，因此您的测试不必每次都等待迁移。当应用程序的代码或包的测试发生变化（包括迁移）时，Laravel 会从您的所有[数据库迁移](migrations.md)重建包的副本。如果您[压制了你的迁移](migrations.md#squashing-migrations)进入了一个模式文件，Laravel 首先加载该文件，然后仅运行您之后添加的迁移，当您有数百个迁移时，这会更快地构建测试数据库。更改架构文件也会重建副本。

如果您的应用程序没有数据库，请从`tests/tests.go`中删除`laraveltest.RefreshDatabase`，您的测试将不需要数据库服务器。

每个客户端都在一个从未提交的事务中运行，因此当测试结束时其更改就会消失。客户端的请求、它的工厂以及您用[`client.Context()`](#calling-your-code-directly)调用的代码都使用该事务，并且您的应用程序自己的事务作为其中的保存点运行。请记住这些差异：

- 自动增量 ID 从一个测试一直计数到下一个测试，因为回滚不会重置它们。断言您的应用程序返回的 ID，而不是固定的 ID，例如`1`。
- 在迁移中而不是在测试中创建表。在 MySQL 上，诸如`CREATE TABLE`之类的语句会提交事务。
- 测试写入的行对其他连接不可见，例如您自己启动的队列工作进程。

要为测试提供所需的行，请使用客户端的`Create`和[模型工厂](factories.md)创建它们，如[充当用户](#acting-as-a-user)中所示。 `Create`通过客户端的事务插入模型，插入失败时测试失败。

<a name="seeding-the-database"></a>
### 为数据库数据填充

如果测试只需要一两个记录，则优先选择[模型工厂](factories.md)而不是数据填充器，因此每个测试都会显示它所依赖的数据：

```go
user := client.Create(factories.User)

posts := client.CreateMany(3, factories.Post.For(user))
```

当测试需要更大的行集时，用您的[数据填充器](seeding.md)之一的名字来调用客户的`Seed`。它在客户端的事务中运行，因此当测试结束时它的行会消失。没有名字，它运行每个数据填充器，就像`db:seed`一样：

```go
func TestTheArchiveListsEveryPost(t *testing.T) {
	client := tests.New(t)

	client.Seed("posts").Get("/archive").AssertOK().AssertSee("Archive")
}
```

当大多数测试需要相同的行（例如您的角色）时，请为测试数据库的每个副本数据填充一次。 `tests/tests.go`中的`RefreshDatabase`旁添加`laraveltest.SeedOnce`：

```go
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("roles"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
```

数据填充器在迁移重建副本后立即运行，并且它们的行已提交。每个测试仅回滚自己的更改，因此每个测试都从种子行开始，包括对行进行计数或列出的测试。与迁移一样，当您的代码或测试发生更改时，数据填充器会再次运行，并且它们运行时不会出现测试的模拟。

一个包的测试共享一份，所以一个包的每个测试都需要相同的`SeedOnce`，这就是为什么`tests.New`是它的位置。通过其他数据填充器的测试失败并说明副本具有哪些数据填充器。

`Seed`和`SeedOnce`都需要`RefreshDatabase`，因此测试无法将种子数据写入您的开发数据库。

<a name="database-assertions"></a>
### 数据库断言

要检查您的应用程序写入的内容，请在客户端上使用`AssertDatabaseHas`和其他数据库断言。各自通过客户端的事务来读表：

```go
func TestCancellingAnImportFailsIt(t *testing.T) {
	client := tests.New(t)

	client.Post("/imports/7/cancel", nil).AssertRedirect("/imports")

	client.AssertDatabaseHas("imports", db.Values{"id": 7, "status": "failed"})
	client.AssertDatabaseMissing("imports", db.Values{"id": 7, "failed_at": nil})
	client.AssertDatabaseEmpty("import_chunks")
}
```

| 断言 | 断言 |
| --- | --- |
| `AssertDatabaseHas(table, values)` | 一行具有所有给定的列值 |
| `AssertDatabaseMissing(table, values)` | 没有行具有所有给定的列值 |
| `AssertDatabaseCount(table, count)` | 该表恰好有`count`行 |
| `AssertDatabaseEmpty(table)` | 该表没有行 |
| `AssertModelExists(&model)` | 模型的行存在，通过其 ID 找到 |
| `AssertModelMissing(&model)` | 模型的行不存在 |

`nil`值与 NULL 匹配。当`AssertDatabaseHas`失败时，它会显示表的第一行，因此您可以看到应用程序写入的内容。

这些断言默认读取主数据库。如果应用写入[具名连接](database.md#using-more-than-one-database)，例如 `reporting` 数据库中的审计记录，请先调用 `OnConnection` 并传入连接名。

```go
client.OnConnection("reporting").AssertDatabaseCount("audits", 1)
```

检查日期或计算结果时，可用 `client.Find` 按主键加载模型。如果已有模型，可在请求后使用 `client.Refresh` 原地刷新。两者查找失败时都会使测试失败。

```go
imported := client.Find[models.Import](importID)
client.Post(client.Route("imports.cancel", &imported), nil).AssertRedirect("/imports")
client.Refresh(&imported)

if imported.FailedAt == nil {
	t.Error("the import has no failed_at time")
}
```

请求删除模型后，使用 `client.AssertModelMissing(&post)` 确认记录已不存在。

<a name="fakes"></a>
## 测试替身

Laravel 不是调用外部 API、发送真实的电子邮件或在测试中运行外部进程，而是提供了模拟的记录您的应用程序发送的内容，以便您可以检查它。首先构建客户端，然后将其传递给每个模拟品的`New`，后者将模拟品安装在该客户端的应用程序中并返回它。请求运行后，使用模拟者自己的断言检查它发送的内容：

```go
func TestPlacingAnOrder(t *testing.T) {
	client := tests.New(t)
	dispatched := eventtest.New(client)
	emails := mailtest.New(client)

	client.Post("/orders", url.Values{"total": {"2500"}}).AssertRedirect("/orders")

	emails.AssertSent[mails.OrderConfirmed]()
	dispatched.AssertDispatched[events.OrderPlaced]()
}
```

每个子系统的指南都涵盖了其模拟和断言：

- [事件广播](broadcasting.md#testing) (`broadcasttest.New`)
- [事件](events.md#testing-events) (`eventtest.New`)
- [HTTP客户端](http-client.md#testing) (`httpclienttest.New`)
- [邮件](mail.md#testing) (`mailtest.New`)
- [通知](notifications.md#testing) (`notificationtest.New`)
- [进程](processes.md#testing) (`processtest.New`)
- [队列](queues.md#faking-the-queue) (`queuetest.New`)
- [Slack](slack.md#testing) (`slacktest.New`)
- [短信](sms.md#testing) (`smstest.New`)

一些模拟会改变请求读取的内容而不是发送的内容。 `laraveltest.FakeDisk("public")`选项用临时目录替换[存储磁盘](filesystem.md#testing)，`feature.Fake(client.Context(), features.NewAPI, true)`将[特征标志](feature-flags.md#testing)固定到一个值。

> [!NOTE]
> 同一个应用实例对每种类型只保存一个测试替身。对同一测试客户端第二次调用同一个包的`New`会使测试失败；请保存第一次调用返回的替身。

<a name="replacing-dependencies"></a>
## 替换依赖项

要测试与外部系统（例如支付提供商）通信的代码，请将应用程序使用的服务替换为不会离开流程的服务。您的处理函数和任务从`services.From(ctx)`获取服务，这会返回`services.New`为应用程序构建的服务。每个测试都会构建自己的应用程序，因此测试可能会替换服务，并且之后没有任何内容可以交换回来。

如果服务使用 Laravel 的[HTTP客户端](http-client.md#base-urls-and-reusable-clients)发送请求，则使用`httpclienttest`模拟它们，如[测试替身](#fakes)所示。对于发出自己的请求的客户端（例如提供商的 SDK），请将其指向您的测试启动的服务器。例如，假设您的`billing.Client`呼叫提供者的`BaseURL`字段中的地址。该测试使用标准库的`httptest`包启动一个假的提供程序，并设置`services.From(client.Context())`返回的服务的`Billing`字段：

```go
package feature_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"app/billing"
	"app/services"
	"app/tests"
)

func TestInvoicesAreListed(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"id": 1, "total": 4200}]`)
	}))
	t.Cleanup(provider.Close)

	billingClient := billing.NewClient("sk_test_key", "usd")
	billingClient.BaseURL = provider.URL

	client := tests.New(t)
	services.From(client.Context()).Billing = billingClient

	client.Get("/invoices").AssertOK().AssertSee("4200")
}
```

应用程序在每次请求时都会读取其服务，因此下一个请求将使用替换，而其他服务仍保持为`services.New`构建的状态。

当服务是一个接口时，例如查找地址坐标的`Geocoder`，您的测试替身可以是实现该接口的自己的小型类型。这个假的返回固定坐标并记录它所询问的每个地址，因此测试永远不会调用真正的地理编码服务：

```go
package feature_test

import (
	"context"
	"slices"
	"testing"

	"app/geo"
	"app/services"
	"app/tests"
)

type fakeGeocoder struct {
	addresses []string
}

func (g *fakeGeocoder) Locate(ctx context.Context, address string) (geo.Coordinates, error) {
	g.addresses = append(g.addresses, address)

	return geo.Coordinates{Latitude: 41.8781, Longitude: -87.6298}, nil
}

func TestStoresAreFoundNearTheAddress(t *testing.T) {
	client := tests.New(t)
	geocoder := &fakeGeocoder{}
	services.From(client.Context()).Geocoder = geocoder

	client.Get("/stores?address=Chicago").AssertOK()

	if !slices.Equal(geocoder.addresses, []string{"Chicago"}) {
		t.Errorf("geocoded %v, want [Chicago]", geocoder.addresses)
	}
}
```

> [!WARNING]
> 在第一个使用服务的请求之前替换该服务，并且不要在请求运行时更改它。

<a name="time-travel"></a>
## 时间旅行

要测试稍后会发生什么（例如邀请到期），请将应用程序的时间提前而不是等待。例如，假设您的邀请链接有效一天：

```go
package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

func TestInvitationsExpireAfterADay(t *testing.T) {
	client := tests.New(t)

	type invitationResponse struct {
		Link string `json:"link"`
	}
	invitation := client.PostJSON("/invitations", nil).AssertCreated().JSON[invitationResponse]()

	client.Travel(25 * time.Hour)

	client.Get(invitation.Link).AssertForbidden()
}
```

`Travel`将时间向前移动`time.Duration`。在它运行之后，应用程序的时间保持静止，直到您调用`TravelBack`。每个方法都会返回客户端，因此您可以在其后链接一个请求。您还可以调用这些方法：

- `TravelTo(t)`前往`time.Time`。对于一个月或一年，将其添加到当前时间，如`client.TravelTo(client.Now().AddDate(0, 1, 0))`。
- `Now()`返回应用程序的当前时间，用于将您的应用程序与其自身的构建时间进行比较，例如安排在现在两小时后的帖子：`client.Now().Add(2 * time.Hour)`。
- `Freeze()`时间停止在原处。
- `FreezeSecond()`在当前秒开始时停止时间，因此您的测试的时间与数据库存储到第二秒的时间进行比较完全匹配。
- `TravelBack()`回到现在。

Laravel 在检查时间的任何地方都会读取移动的时间，例如会话、缓存值、[签名 URL](urls.md#signed-urls)、[速率限制](rate-limiting.md)、延迟任务和模型时间戳。每个测试的应用程序都有自己的时钟，因此并行运行的测试不会移动彼此的时间。在您自己的代码中，用[`date.Now(ctx)`](time.md#the-current-time)而不是`time.Now()`读取时间，以便测试可以移动它。

<a name="calling-your-code-directly"></a>
## 直接调用你的代码

有些代码通过直接调用比通过请求更容易测试，例如监听器、模型的钩子或对帖子进行排名的函数。就像调用任何 Go 函数一样调用它，并且在需要上下文的地方，传递`client.Context()`。该上下文承载客户端的应用程序，因此您的代码会达到与客户端请求相同的配置、服务和模拟，并且其查询在客户端的事务中运行。

例如，假设您的应用程序有一个`digest`包，其中包含返回用户投票最多的帖子的函数：

```go
package digest

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func PopularPosts(ctx context.Context, user models.User) ([]models.Post, error) {
	return model.Query[models.Post]().WhereEq("user_id", user.ID).OrderByDesc("votes").Limit(5).Get(ctx)
}
```

此测试创建两个帖子，然后使用客户端上下文调用该函数：

```go
package feature_test

import (
	"testing"

	"app/database/factories"
	"app/digest"
	"app/models"
	"app/tests"
)

func TestPopularPostsStartWithTheMostVoted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Post.For(user), func(p *models.Post) { p.Votes = 10 })
	popular := client.Create(factories.Post.For(user), func(p *models.Post) { p.Votes = 150 })

	posts, err := digest.PopularPosts(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 2 || posts[0].ID != popular.ID {
		t.Errorf("got %v, want the post with 150 votes first", posts)
	}
}
```

对于读取`auth.User`登录用户的代码，从充当用户`client.ActingAs(&user).Context()`的客户端获取上下文。要像工作人员一样通过其中间件运行一次队列任务，请使用`client.Attempt`，队列指南的[测试队列任务](queues.md#testing-a-job)部分对此进行了介绍。

> [!NOTE]
> 请传入`client.Context()`，而非`t.Context()`或`context.Background()`。后两者不包含应用实例，Laravel 的函数会触发 panic，并提示应传入哪个上下文。

<a name="testing-console-commands"></a>
## 测试控制台命令

要在测试中运行[控制台命令](console.md)，请使用命令行调用客户端的`Command`，就像在`laravel`之后键入它一样。该命令在客户端的应用程序和事务中运行，Laravel 捕获其输出和退出状态供您检查：

```go
func TestStaleDraftsArePruned(t *testing.T) {
	client := tests.New(t)

	client.Command("posts:prune --days=30").
		AssertSuccessful().
		AssertErrorOutputContains("Deleted 2 drafts.")
}
```

`Line`和`Table`的结果进入标准输出，因此用`AssertOutputContains`检查它们。来自`Info`、`Success`、`Warn`、`Error`的消息以及`Run`返回的错误，转到标准错误，因此用`AssertErrorOutputContains`检查它们。您还可以通过`AssertOutputMissing`、`AssertErrorOutputMissing`和`AssertNoOutput`检查是否没有输出。

要回答命令的提示，请按照命令询问的顺序为每个提示传递一个`laraveltest.Answer`：

```go
client.Command("user:create",
	laraveltest.Answer("What is the user's name?", "Taylor"),
	laraveltest.Answer("Create the user?", "yes"),
).AssertSuccessful()
```

要了解更多信息，请查看控制台指南的[测试命令](console.md#testing-commands)部分。
