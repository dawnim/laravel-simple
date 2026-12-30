# URL生成

- [简介](#introduction)
- [配置](#configuration)
- [路由的 URL](#urls-for-routes)
    - [路由参数](#route-parameters)
    - [域参数](#domain-parameters)
    - [模型和您自己的类型](#models-and-your-own-types)
- [路径的 URL](#urls-for-paths)
    - [打包资源](#package-assets)
- [当前网址](#the-current-url)
- [签名 URL](#signed-urls)
    - [验证签名的路由请求](#validating-signed-route-requests)
    - [响应无效的签名路由](#responding-to-invalid-signed-routes)

<a name="introduction"></a>
## 简介

`urls`包提供了为应用程序的路由和路径生成绝对 URL 的函数。例如，当您构建链接到帖子评论的 API 响应，或向客户发送包含取消订阅链接的电子邮件时，`urls`会使用正确的方案和主机构建完整的 URL。

您还可以生成签名 URL，以保护路由和查询参数免遭篡改，或在一段时间后自动过期。

<a name="configuration"></a>
## 配置

`urls`包中的每个函数都将`context.Context`作为其第一个参数，它告诉 Laravel URL 的构建位置。在 HTTP 请求期间，传递`r`，生成的 URL 将使用请求到达时所使用的方案和主机。在请求之外，例如在[队列任务](queues.md)或[控制台命令](console.md)中，传递Laravel给任务或命令的`ctx`，Laravel将使用`APP_URL`环境变量来代替。确保将`APP_URL`设置为生产中应用程序的公共 URL，以便从后台任务发送的链接不会指向`http://localhost`：

```ini
APP_URL=https://example.com
```

<a name="urls-for-routes"></a>
## 路由的 URL

您可以通过将路由名称传递给`urls.Route`来生成指向任何应用程序[命名路由](routing.md#named-routes)的 URL。由于链接对路由进行命名而不是重复其路径，因此如果您稍后更改路由的路径，每个生成的 URL 都会自动更新。

例如，给定注册为`route.Get("/users/{user}", users.Show).Name("users.show")`的路由，处理函数可能会为用户`1`生成 URL，如下所示：

```go
package users

import (
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	link, err := urls.Route(r, "users.show", 1) // "http://example.com/users/1"
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"url": link})
}
```

`urls.Route`当没有该名称的路由或缺少必需的参数时返回错误。将错误传递给`web.Fail`，Laravel 响应`500`和[报告错误](errors.md)。

在模板中，将路由名称和参数传递给`route`，例如`{{route "users.show" "user" .ID}}`。要了解有关在视图中生成链接的更多信息，请查看模板指南的[网址](templates.md#urls)部分。如果您想将用户重定向到处理函数的路由，请返回[`web.RedirectRoute`](responses.md#redirecting-to-routes)，它接受相同的参数。

<a name="route-parameters"></a>
### 路由参数

只有一个参数的路由可直接传值，也可以同时传入名称和值。传入多个 ID 时，请按参数名和值成对传入。多余的参数会加入查询字符串。

```go
urls.Route(r, "home")                                   // "http://example.com"
urls.Route(r, "users.show", 1)                          // "http://example.com/users/1"
urls.Route(r, "users.show", "user", 1)                  // "http://example.com/users/1"
urls.Route(r, "comments.show", "post", 1, "comment", 2) // "http://example.com/posts/1/comments/2"

// "http://example.com/users?page=2"
urls.Route(r, "users.index", "page", 2)

// "http://example.com/users/1?tab=posts"
urls.Route(r, "users.show", "user", 1, "tab", "posts")
```

如果已有模型，可以直接传入。例如，为 `/posts/{post}/comments/{comment}` 生成链接时，传入 `Post` 和 `Comment` 即可。Laravel 按模型类型的蛇形名称匹配域名或路径参数，因此模型的传入顺序不限。

```go
link, err := urls.Route(r, "comments.show", &post, &comment)
```

若两个模型匹配同一个参数，或某个模型没有匹配的参数，`urls.Route` 会返回错误。也可以始终显式指定参数名，成对传入名称和值或传入一个 `urls.Params` 映射。

```go
link, err := urls.Route(r, "comments.show", "post", &post, "comment", &comment)

link, err = urls.Route(r, "comments.show", urls.Params{
	"post":    &post,
	"comment": &comment,
})
```

生成链接时可以通过映射按需添加参数。例如，只在用户输入搜索词时保留搜索条件。

```go
params := urls.Params{"page": 2}
if filters.Search != "" {
	params["search"] = filters.Search
}

link, err := urls.Route(r, "users.index", params)
```

要省略尾随[可选参数](routing.md#optional-parameters)，请将其省略或传递空字符串。由于`r.PathValue`针对请求遗漏的参数返回`""`，因此您可以将处理函数收到的值直接转发到`urls.Route`。对于`/archive/{year?}/{month?}`的路由：

```go
urls.Route(r, "archive")                            // "http://example.com/archive"
urls.Route(r, "archive", "year", 2026, "month", 10) // "http://example.com/archive/2026/10"

// For a request to /archive/2026: "http://example.com/archive/2026"
urls.Route(r, "archive", "year", r.PathValue("year"), "month", r.PathValue("month"))
```

<a name="domain-parameters"></a>
### 域参数

如果路由定义在[域名组](routing.md#domain-routing)中，`urls.Route` 会按该域名生成主机名。请同时传入域名参数和路径参数，Laravel 不会从当前请求中读取它们。

例如，给定`{account}.example.com`组内`/users/{user}`处名为`users.show`的路由：

```go
// "http://acme.example.com/users/42"
urls.Route(r, "users.show", "account", "acme", "user", 42)
```

<a name="models-and-your-own-types"></a>
### 模型和您自己的类型

由于您经常会生成[模型](models.md)的链接，因此您可以将模型本身或指向它的指针作为路由参数传递。 Laravel 使用模型的 ID、其[`RouteKeyName`方法](models.md#finding-a-model-from-a-route)返回的列或路由占位符中指定的特定列（例如`{post:slug}`对应的`slug`）来填充参数。

例如，此 API 处理函数返回一条帖子及其评论的 URL：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	// "http://example.com/posts/42/comments"
	comments, err := urls.Route(r, "posts.comments.index", &post)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"title":        post.Title,
		"comments_url": comments,
	})
}
```

字符串、整数和 UUID 都可以作为开箱即用的路由参数，因为 Laravel 以`fmt.Sprint`的方式格式化每个值。如果您想传递自己的类型，例如类别枚举，请为该类型提供一个`String`方法，该方法返回 URL 应包含的文本：

```go
type Category int

const (
	Engineering Category = iota
	Design
	Product
)

func (c Category) String() string {
	return [...]string{"engineering", "design", "product"}[c]
}

// "http://example.com/articles/engineering"
link, err := urls.Route(r, "articles.category", Engineering)
```

<a name="urls-for-paths"></a>
## 路径的 URL

有时你需要一个没有命名路由的路径的绝对URL，例如`public`目录中的静态文件。将路径传递给`urls.To`，Laravel 会在前面添加您的应用程序的方案和主机。如果您传递完整的 URL，例如`https://laravel.com`，`urls.To`将原样返回：

```go
import "go.laravel.com/urls"

link := urls.To(r, "/about") // "http://example.com/about"
```

<a name="package-assets"></a>
### 打包资源

[包](packages.md#assets)可以提供自己的 CSS、JavaScript 和图像。要生成这些文件之一的 URL，请使用包的资源命名空间和文件的路径调用`view.VendorAsset`。 Laravel 将文件的哈希附加到查询字符串中，以便浏览器在文件发生更改时自动获取新副本：

```go
// "http://example.com/vendor/inspire/inspire.css?id=34b6aba934cd2bfe"
link := view.VendorAsset(r, "inspire", "inspire.css")
```

<a name="the-current-url"></a>
## 当前网址

要在处理函数中读取传入请求的 URL，请调用`r.FullURL`，或从`r.URL.Path`读取路径。要读取用户访问的最后一个页面，请在[会话](session.md)上调用`PreviousURL`，当用户尚未访问其他页面时返回`""`：

```go
func Show(r *web.Request) *web.Response {
	current := r.FullURL()                // "http://example.com/users?page=2"
	path := r.URL.Path                    // "/users"
	previous := r.Session().PreviousURL() // "http://example.com/dashboard"

	// ...
}
```

要了解有关添加或删除查询参数构建当前页面链接的更多信息，请查看请求指南的[请求路径、主机和方法](requests.md#request-path-host-and-method)部分。

<a name="signed-urls"></a>
## 签名 URL

有些链接代表用户行事，而不要求他们登录，例如时事通讯中的取消订阅链接。由于该路由是公开访问的，因此您需要验证没有人篡改 URL 中的用户 ID 或其他参数。签名的 URL 会将加密的`signature`哈希值附加到查询字符串中，以便 Laravel 可以检测 URL 的任何部分是否已被修改。

要创建路由的签名 URL，请调用`urls.SignedRoute`，它接受与`urls.Route`相同的参数：

```go
import "go.laravel.com/urls"

// "http://example.com/unsubscribe/1?signature=…"
link, err := urls.SignedRoute(r, "unsubscribe", 1)
```

如果链接在一段时间后过期（例如临时发票下载），请使用`urls.TemporarySignedRoute`表示链接的有效期限。如果链接应在特定时间停止工作，例如付款链接在发票到期时过期，请在该时间使用`urls.TemporarySignedRouteUntil`：

```go
import "time"

download, err := urls.TemporarySignedRoute(r, "invoices.download", 30*time.Minute, 42)

payment, err := urls.TemporarySignedRouteUntil(r, "invoices.pay", invoice.DueAt, &invoice)
```

Laravel 使用应用程序的`APP_KEY`对 URL 进行签名，因此如果未设置`APP_KEY`，签名将失败。签名 URL 还保留`signature`和`expires`查询参数，因此请避免将这些名称用于您自己的路由或查询参数。

<a name="validating-signed-route-requests"></a>
### 验证签名的路由请求

要拒绝没有有效签名的请求，请将`ValidateSignature`[中间件](middleware.md#assigning-middleware-to-routes)分配给`routes/web.go`中的路由。当签名丢失、无效或过期时，它会响应`403`：

```go
import "go.laravel.com/middleware"

route.Get("/unsubscribe/{user}", newsletter.Unsubscribe).
	Name("unsubscribe").
	Middleware(middleware.ValidateSignature{})
```

如果您想在处理函数中手动验证签名，请调用`r.HasValidSignature`：

```go
func Unsubscribe(r *web.Request) *web.Response {
	if !r.HasValidSignature() {
		return web.Abort(http.StatusForbidden)
	}

	// Unsubscribe the user...

	return web.Redirect("/")
}
```

> [!WARNING]
> 签名只覆盖 URL，不覆盖请求体。请用`r.PathValue`从路由参数读取签名所保护的值，或用`r.Query`从查询字符串读取；不要从`r.Validate`或`r.Bind`读取。

一些电子邮件提供商会自动将跟踪参数（例如`utm_source`）附加到外发电子邮件中的链接，这会使签名无效。如果要允许单个路由上的特定查询参数，请在`ValidateSignature`的`Ignore`字段中列出它们：

```go
route.Get("/unsubscribe/{user}", newsletter.Unsubscribe).
	Name("unsubscribe").
	Middleware(middleware.ValidateSignature{Ignore: []string{"utm_source", "utm_campaign"}})
```

要忽略应用程序中每个签名 URL 上的跟踪参数，请将它们列在`APP_SIGNED_URL_IGNORE`环境变量中。 `r.HasValidSignature`也忽略这些参数：

```ini
APP_SIGNED_URL_IGNORE=utm_source,utm_campaign,fbclid
```

由于签名不包含被忽略的参数，因此任何人都可以修改它们，因此永远不要相信它们的值。

如果您的应用程序在终止 TLS 的负载均衡器后面运行，则[信任负载均衡器](middleware.md#trusting-proxies)。否则，每个请求似乎都是通过`http`到达的，并且为`https`签名的 URL 未通过签名检查。

<a name="responding-to-invalid-signed-routes"></a>
### 响应无效的签名路由

当有人打开已过期或已修改的签名链接时，Laravel 会返回`403`错误页面，显示“此链接已过期”或“签名无效”。中间件失败的错误是`ValidateSignature`，对于已用完的临时链接，换行`urls.ErrExpired`，或者对于丢失或无效的签名，换行`urls.ErrInvalidSignature`，因此`errors.Is`将两者区分开来。

要呈现自定义响应，例如在链接过期时主动发送新链接，请在`bootstrap`包中写入[`Render`功能](errors.md#rendering-errors)，并在`bootstrap/app.go`的`Errors`选项中将其设置为`Render`：

```go
package bootstrap

import (
	"errors"
	"net/http"

	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, urls.ErrExpired) {
		return web.Text("This link has expired. Please request a new one.").
			WithStatus(http.StatusForbidden)
	}

	return nil
}
```

返回`nil`将所有其他错误留给 Laravel。
