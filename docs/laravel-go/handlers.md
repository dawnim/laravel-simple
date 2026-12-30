# 处理函数

- [简介](#introduction)
- [编写处理函数](#writing-handlers)
    - [基本处理函数](#basic-handlers)
    - [处理函数和路由](#handlers-and-routes)
- [读取请求](#reading-the-request)
- [具有依赖关系的处理函数](#handlers-with-dependencies)
- [标准处理函数](#standard-handlers)

<a name="introduction"></a>
## 简介

除了在路由文件中直接编写函数字面量，还可以用处理函数组织请求逻辑。处理函数接收请求并返回响应，相关函数可以放在同一个包中。例如，`posts`包可以包含用于列出、展示和创建博客文章的处理函数。应用将这些包放在`handlers`目录。

<a name="writing-handlers"></a>
## 编写处理函数

<a name="basic-handlers"></a>
### 基本处理函数

处理函数从[请求](requests.md)中读取它需要的内容并返回[反应](responses.md)。例如，这是`handlers/posts/posts.go`中的`posts`包。它的`Index`处理函数列出了每个帖子，`Show`显示单个帖子，`Store`从提交的表单创建一个帖子：

```go
package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewPost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
```

每个处理函数只从请求中读取它需要的内容：

- `Show` 根据[路由参数查找帖子](models.md#finding-a-model-from-a-route)，如 `/posts/42` 对应 ID 为 42 的帖子。若参数名为 `{article}` 而非 `{post}`，请显式指定 `model.FromRoute[models.Post](r, "article")`。找不到帖子时，`web.Fail` 返回 `404`。
- `Store`[验证](validation.md)表单的输入变成`NewPost`。如果输入无效，`web.Fail`将用户返回到有错误的表单。否则，`Store`创建帖子并重定向到新帖子的页面。

当处理函数收到错误时，例如数据库查询失败，它会返回`web.Fail(err)`。 Laravel [渲染](errors.md)将错误作为响应，例如错误页面，并在服务器错误时报告它。如果处理函数需要用自己的状态进行答复，例如对于可能看不到帖子的用户，则返回`403`，它将返回`web.Abort(http.StatusForbidden)`。要了解更多信息，请查看错误处理指南的[HTTP 错误](errors.md#http-errors)部分。

<a name="handlers-and-routes"></a>
### 处理函数和路由

编写完处理函数后，在路由文件中为其指定一条路由，例如`routes/web.go`。当请求与路由的路径匹配时，Laravel 读取请求的正文并调用处理函数：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/posts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/posts", posts.Index).Name("posts.index")
	route.Get("/posts/{post}", posts.Show).Name("posts.show")
	route.Post("/posts", posts.Store).Name("posts.store")
}
```

命名路由可以避免在其他地方重复写路径。例如 `urls.Route(r, "posts.show", &post)` 返回帖子的 URL，如 `http://example.com/posts/42`。

`posts.show` 只有一个参数，可以省略参数名。要显式指定，可写成 `urls.Route(r, "posts.show", "post", &post)` 或 `web.RedirectRoute("posts.show", "post", &post)`。

对于多个参数，Laravel 可按模型名称匹配路由参数。例如可用 `urls.Route(r, "users.posts.show", &user, &post)` 生成 `/users/{user}/posts/{post}` 的链接。显式指定多个参数的方法见[命名路由](routing.md#named-routes)。

某些处理函数应仅针对某些用户运行，例如创建帖子的处理函数，只有登录用户才能访问。要在处理函数运行之前检查请求，请将[中间件](middleware.md#assigning-middleware-to-routes)附加到处理函数的路由中。例如，`auth.Authenticate`将访客重定向到您的登录页面：

```go
import "go.laravel.com/auth"

route.Post("/posts", posts.Store).Name("posts.store").Middleware(auth.Authenticate{})
```

许多包都包含相同的一组处理函数：`Index`、`Create`、`Store`、`Show`、`Edit`、`Update`和`Destroy`，它们列出、创建、显示、更改和删除模型。您可以使用`route.Resource`一次性注册所有路由，而不是为每个路由注册一条路由。要了解更多信息，请查看路由指南的[资源路由](routing.md#resource-routes)部分。

<a name="reading-the-request"></a>
## 读取请求

每个处理函数都有相同的签名`func(r *web.Request) *web.Response`，并从`r`中读取它需要的内容。该请求嵌入了Go的`*http.Request`，因此`r.Header`、`r.URL`和`r.PathValue`是您已经知道的标准请求。该请求也是[上下文](context.md)，因此将`r`传递给任何等待的东西，例如数据库查询。然后查询停止[请求结束时](context.md#when-a-request-ends)，例如当访问者关闭页面时。

这些是处理函数最常拨打的电话：

| 致电 | 它返回什么 |
| --- | --- |
| `model.FromRoute[models.Post](r)` | 获取[路由参数](models.md#finding-a-model-from-a-route)对应的模型，找不到时返回 `404` 错误。 |
| `r.User[models.User]()` | 当前[登录用户](authentication.md#retrieving-the-logged-in-user)；访客返回 nil。 |
| `r.Validate[NewPost]()` | 将请求的正文输入[已验证](validation.md)到您的结构中。 |
| `r.Query[PostFilters]()` | 请求的[查询字符串](requests.md#query-string-input)，解析到你的结构中。 |
| `r.PathValue("post")` | A[路由参数](routing.md#route-parameters)，作为字符串。 |
| `r.Session()` | 请求的[会话](session.md)，在`web`组中的路由上。 |
| `services.From(r)` | 您的申请是[服务](#handlers-with-dependencies)。 |

Laravel 在处理函数运行之前读取请求的主体，因此格式错误或太大的主体会在代码看到之前失败。然后，处理函数可以按任意顺序、任意频繁地读取用户、路由的模型和输入。例如，此处理函数在`auth.Authenticate`后面的路由上，从经过验证的表单更新登录用户的个人资料，然后将它们发送回它们来自的页面：

```go
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type EditProfile struct {
	Name string `json:"name"`
}

func (f *EditProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Update(r *web.Request) *web.Response {
	user := r.User[models.User]()

	form, err := r.Validate[EditProfile]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

因为请求中嵌入了`*http.Request`，所以你也可以调用它的标准方法，比如`r.FormValue`。不过，比起`r.FormValue`和自己解码`r.Body`，更喜欢`r.Validate`和上面的输入法。标准方法返回一个空值或一个错误，您的处理函数必须将其转换为响应，因此输入无效的用户永远不会看到出了什么问题。使用`r.Validate`，表单在重定向后获取其错误，并且 JSON 客户端以 JSON 形式获取它们。

<a name="handlers-with-dependencies"></a>
## 具有依赖关系的处理函数

许多处理函数需要比请求寿命更长的东西，例如支付提供商的客户端或搜索索引。这些是您的应用程序的[服务](services.md)。当应用程序启动时，Laravel 从[你的设置](configuration.md#your-own-settings)开始构建它们，并且处理函数用`services.From(r)`到达它们。例如，此处理函数列出了来自计费服务的用户发票：

```go
package invoices

import (
	"go.laravel.com/web"

	"app/services"
)

func Index(r *web.Request) *web.Response {
	invoices, err := services.From(r).Billing.Invoices(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(invoices)
}
```

中间件也会根据收到的请求调用`services.From(r)`。处理函数下面的函数采用`ctx context.Context`并调用`services.From(ctx)`，因此它们也可以根据任务或命令工作。包的服务来自于包而不是，如`inspire.From(r)`。要了解更多信息，请查看套件指南的[服务](packages.md#services)部分。

在测试中，您可以用测试替身服务替换一项服务，例如从不向银行卡收费的计费客户端。您的测试构建的每个应用程序都有自己的服务，因此您之后无需交换回任何内容。要了解如何操作，请查看测试指南的[替换依赖项](testing.md#replacing-dependencies)部分。

属于单个请求的值（例如登录用户）不是服务。相反，请求的上下文携带它。如果您希望中间件添加您自己的值，例如子域名的团队，请查看上下文指南的[添加自定义值](context.md#adding-values-of-your-own)部分。

<a name="standard-handlers"></a>
## 标准处理函数

Go 的生态系统的大部分都是为`net/http`编写的，许多库为您提供`http.Handler`，例如 Prometheus 指标端点或反向代理。要从您的应用程序中提供一个，请使用`route.Handle`安装它。然后处理函数回答其路径上的每个方法：

```go
import (
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Handle("/metrics", promhttp.Handler())
}
```

该路由仍然运行其中间件，因此您可以在`auth.Authenticate`后面放置一个标准处理函数。 Laravel 不读取请求的正文，因此标准处理函数可以读取正文本身。

要为一种方法安装标准处理函数，请以该方法开始模式，就像处理`http.ServeMux`一样。例如，支付提供商的库可能会为其`POST`请求提供`webhook`处理函数：

```go
route.Handle("POST /webhooks/stripe", webhook)
```

对于标准处理函数，请使用`route.Handle`而不是`route.Post`，因为`route.Post`路由会在其处理函数运行之前读取表单的正文。如果您也想使用标准中间件，请查看中间件指南的[标准中间件](middleware.md#standard-middleware)部分。

你的申请本身就是一个`http.Handler`。因此，您可以将`laravel.New`返回的值与您自己的`http.Server`一起提供，或者将您的应用程序安装到更大的程序中。
