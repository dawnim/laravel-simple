# 路由

- [基本路由](#basic-routing)
    - [默认路由文件](#the-default-route-files)
    - [可用的路由方法](#available-router-methods)
    - [重定向路由](#redirect-routes)
    - [视图和Inertia路由](#view-and-inertia-routes)
    - [列出您的路由](#listing-your-routes)
- [路由参数](#route-parameters)
    - [可选参数](#optional-parameters)
    - [限制参数值](#restricting-parameter-values)
    - [路径参数中的模型](#models-in-route-parameters)
- [命名路由](#named-routes)
- [路由组](#route-groups)
    - [前缀](#prefixes)
    - [中间件](#middleware)
    - [路由名称前缀](#route-name-prefixes)
    - [域路由](#domain-routing)
    - [页面元数据](#head-metadata)
- [资源路由](#resource-routes)
    - [嵌套资源](#nested-resources)
    - [单例资源](#singleton-resources)
    - [某些操作的中间件](#resource-middleware)
- [后备路由](#fallback-routes)
- [模拟表单请求方法](#form-method-spoofing)
- [访问当前路由](#accessing-the-current-route)
- [请求限制](#request-limits)
- [超时](#timeouts)
- [跨域资源共享](#cors)
- [健康检查路由](#the-health-route)

<a name="basic-routing"></a>
## 基本路由

用户访问页面或提交表单时，Laravel 根据请求方法和路径（如`GET /greeting`）匹配路由，由路由决定哪个函数处理请求。最简单的路由将路径与一个返回响应的函数字面量关联：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/greeting", func(r *web.Request) *web.Response {
		return web.Text("Hello World")
	})
}
```

函数文字对于快速页面来说很方便，但随着应用程序的增长，充满函数文字的路由文件会变得难以阅读，因为每个页面的逻辑都位于一个位置。所以大多数路由都指向[处理函数](handlers.md)：`handlers/`下包中的命名函数。路由文件保留一个简短的路径列表，每个处理函数保存一页的代码。处理函数接收[请求](requests.md)，其中包含路由的[参数](#route-parameters)，并返回[反应](responses.md)：

```go
import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/users", users.Index)
	route.Get("/users/{user}", users.Show)
	route.Post("/users", users.Store)
}
```

<a name="the-default-route-files"></a>
### 默认路由文件

您的路由存在于`routes`包中的两个函数中：`Web`和`API`。您的应用程序将这两个函数传递给`bootstrap/app.go`中的 Laravel：

```go
package bootstrap

import (
	laravel "go.laravel.com"

	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
	}
}
```

对于大多数应用程序，您将首先在`routes/web.go`中定义路由。这些是浏览器访问的页面，它们在`web`[中间件组](middleware.md#middleware-groups)内运行，这为它们提供了加密的cookie，[会话](session.md)和[跨站请求伪造保护](csrf.md)。

供其他应用、脚本或服务调用的 API 路由应定义在 `routes/api.go` 中。`api` 中间件组中的路由默认无状态。可以使用个人访问令牌[认证 API 请求](api-authentication.md)，也可以让自己的前端使用会话 Cookie。

Laravel 会为 `routes/api.go` 中的每条路径添加 `/api` 前缀。例如，该文件中定义的 `/users` 路由通过 `/api/users` 访问。这些路由的[错误响应](errors.md)始终为 JSON。如果应用不提供 API，可以在选项中省略 `API`。

您可以将 API 放在另一个前缀下，例如带有版本号的前缀。在`bootstrap/app.go`中的路由功能旁边设置`APIPrefix`：

```go
Routes: laravel.Routes{
	Web:       routes.Web,
	API:       routes.API,
	APIPrefix: "/api/v1",
},
```

默认情况下，[跨域资源共享](#cors)只允许其他源端调用`/api`下的路径。如果您的前缀从其他地方开始，例如`/v1`，请将其路径也添加到 CORS 中间件的`Paths`中。

有时您需要不属于这两个文件的路由，例如支付提供商的 Webhooks。 Webhooks 不是来自浏览器，因此它们不需要会话或 CSRF 检查，并且提供商希望它们位于您选择的路径，例如`/webhooks/stripe`，而不是在`/api`下。将这些路由注册到自己的函数中，并将其传递给 Laravel 作为`Bare`。它的路由没有会话，没有 CSRF 检查，也没有前缀，所以你自己选择他们的中间件：

```go
// bootstrap/app.go
Routes: laravel.Routes{
	Web:    routes.Web,
	API:    routes.API,
	Bare:   routes.Webhooks,
	Health: "/up",
},
```

```go
// routes/webhooks.go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/webhooks"
	"app/stripe"
)

func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Middleware(stripe.VerifySignature{}).Post("/webhooks/stripe", webhooks.Stripe)
}
```

每个路由函数都会收到您应用程序的[配置](configuration.md)，因此您可能只在某些环境下注册某些路由。例如，预览电子邮件的页面在您处理电子邮件时很有用，但它不应该存在于生产中：

```go
// routes/web.go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	if cfg.App.Env == config.Local {
		route.Get("/previews/welcome-email", previews.WelcomeEmail)
	}
}
```

<a name="available-router-methods"></a>
### 可用的路由方法

路由器对每个 HTTP 方法都有一个方法：

```go
route.Get(uri, handler)
route.Post(uri, handler)
route.Put(uri, handler)
route.Patch(uri, handler)
route.Delete(uri, handler)
route.Options(uri, handler)
```

`Get`条路由也响应`HEAD`条请求。要回答多种方法，请使用`Match`。要回答每种方法，请使用`Any`：

```go
import "net/http"

route.Match([]string{http.MethodGet, http.MethodPost}, "/search", search.Show)

route.Any("/webhooks/stripe", webhooks.Stripe)
```

有些库为您提供标准的`http.Handler`，例如指标端点，而不是 Laravel 处理函数。要了解如何使用`route.Handle`安装一个，请查看处理函数指南的[标准处理函数](handlers.md#standard-handlers)部分。

<a name="redirect-routes"></a>
### 重定向路由

仅重定向到另一个 URI 的路由不需要处理函数。用`Redirect`代替`302`，或者用`PermanentRedirect`代替`301`：

```go
route.Redirect("/here", "/there")

route.PermanentRedirect("/here", "/there")
```

当您重命名网站的一部分时，重定向尤其方便。假设您的博客帖子从`/posts`移至`/articles`。访问者和搜索引擎仍然保留旧链接，因此将它们重定向到新链接。目的地可以使用与旧 URI 相同的参数：

```go
route.PermanentRedirect("/posts/{post}", "/articles/{post}")

route.PermanentRedirect("/blog/{slug...}", "https://blog.example.com/{slug...}")
```

第二个重定向使用[通配符参数](#wildcard-parameters)、`{slug...}`，捕获路径的其余部分、斜杠等。因此，`/blog/2026/hello-world`重定向到`https://blog.example.com/2026/hello-world`，当您将网站的整个部分移动到另一个域时，这很方便。

<a name="view-and-inertia-routes"></a>
### 视图和Inertia路由

有些页面背后没有逻辑，例如“关于”页面或“定价”页面，其内容完全位于其模板中。仅渲染页面的处理函数将是一个没有任何内容的函数，因此路由本身可能会渲染[视图](views.md)或[Inertia页面组件](inertia.md)。将`View`与视图名称及其数据一起使用，或将`Inertia`与页面组件的名称一起使用：

```go
route.View("/about", "about", nil)

route.Inertia("/pricing", "Pricing")
```

视图接收您传递的数据，此处为`nil`，以及数据[与每个视图共享](views.md#sharing-data-with-all-views)。页面组件仅接收您的[共享属性](inertia.md#shared-data)。当页面需要来自数据库或请求的数据时，编写处理函数。

<a name="listing-your-routes"></a>
### 列出您的路由

`route:list`[控制台命令](console.md)为您提供应用程序定义的每条路由的概述。它列出了每个路由的方法、URI、处理函数和[姓名](#named-routes)：

```shell
laravel route:list
```

您还可以向命令添加一些选项。 `--middleware`（或`-v`）显示每个路由的中间件，`--json`将列表打印为脚本和其他工具的 JSON。要仅查看部分路由，请使用`--path=admin`按 URI、用`--name=users`按名称、用`--handler=photos`按处理函数或用`--method=POST`按方法过滤列表。

<a name="route-parameters"></a>
## 路由参数

要捕获路径的一段（例如用户的 ID），请在大括号中定义路由参数。每个参数填充一整段，因此`/users/user-{id}`不是有效路径：

```go
route.Get("/users/{user}", users.Show)
route.Get("/posts/{post}/comments/{comment}", comments.Show)
```

处理函数通过名称和`r.PathValue`读取每个参数，这会以字符串形式返回段。当您需要数字形式的参数时，调用`r.PathInt`，它返回`int64`。如果该段不是整数，例如`/users/taylor`，`PathInt`将返回错误，并将该错误传递给`web.Fail`会返回`404`：

```go
package comments

import (
	"fmt"

	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	post, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(fmt.Sprintf("Comment %s on post %d", r.PathValue("comment"), post))
}
```

<a name="wildcard-parameters"></a>
通配符参数在名称后写上`...`，捕获路径的其余部分，包括斜杠。通配符必须是路径的最后一段。例如，`/files/reports/2026/summary.pdf`的请求到达该路由，`r.PathValue("path")`返回`reports/2026/summary.pdf`：

```go
route.Get("/files/{path...}", files.Show)
```

当多个路由与一条路径匹配时，Laravel 会选择最具体的路由，而不是您注册的第一个路由。固定段（例如`create`）比参数（例如`{user}`）更具体，参数比通配符（例如`{path...}`）更具体。因此，即使您先注册了`/users/{user}`，`/users/create`也会到达`/users/create`路由。如果两条路由都不是更具体，例如`/teams/{team}/new`和`/teams/all/{view}`，都匹配`/teams/all/new`，您的应用程序将拒绝启动，Laravel 会命名注册每个路由的文件和行。

> [!WARNING]
> 通配符可以包含`..`，它会爬出目录。如果您打开一个通配符命名的文件，请使用`os.OpenInRoot`打开它，这会拒绝其目录之外的路径。

<a name="optional-parameters"></a>
### 可选参数

在参数名称中添加`?`，使其成为可选段。可选参数必须位于路径末尾：

```go
route.Get("/archive/{year?}/{month?}", archive.Show)
```

该路由匹配`/archive`、`/archive/2026`、`/archive/2026/10`。当请求遗漏参数时，`PathValue`返回`""`，因此您的处理函数选择缺少参数的含义：

```go
func Show(r *web.Request) *web.Response {
	year := r.PathValue("year")
	if year == "" {
		return web.Text("All archives")
	}

	return web.Text("Archive for " + year + ", month " + r.PathValue("month"))
}
```

<a name="restricting-parameter-values"></a>
### 限制参数值

参数匹配其段中的任何文本，但许多路由仅对某些值有意义。例如，用户的 ID 是一个数字，因此`/users/taylor`应该是`404`，而不是到达您的处理函数。使用参数名称和来自`routing`包的约束将`Where`链接到路由上：

```go
import "go.laravel.com/routing"

route.Get("/users/{user}", users.Show).Where("user", routing.Number)
```

在路由的中间件和处理函数运行之前，参数不适合的请求会获得`404`。不会检查请求遗漏的可选参数。这些是`routing`包提供的约束：

| 约束 | 接受 |
| --- | --- |
| `routing.Number` | 数字，例如`42` |
| `routing.Alpha` | 字母，例如`taylor` |
| `routing.AlphaNumeric` | 字母和数字，如`abc123` |
| `routing.UUID` | 一个UUID，例如`9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d` |
| `routing.ULID` | ULID，如`01ARZ3NDEKTSV4RRFFQ69G5FAV` |
| `routing.In(values...)` | 仅列出您列出的值 |
| `routing.Matches(pattern)` | 正则表达式整体匹配的文本 |

例如，存储后端可能只销售电影、歌曲和绘画，并且其帖子可能包含小写字母、数字和破折号：

```go
route.Get("/categories/{category}", categories.Show).
	Where("category", routing.In("movies", "songs", "paintings"))

route.Get("/posts/{slug}", posts.Show).Where("slug", routing.Matches(`[a-z0-9-]+`))
```

通过这些路由，`/categories/songs`到达存储后端的歌曲，`/categories/podcasts`到达`404`。约束是`func(string) bool`，所以你也可以传递你自己的函数。

如果多个路由共享一个参数，例如每个管理路由都有`id`，则在路由器上调用`Where`即可。你在它返回的路由器上注册的路由会限制该参数，不带该参数的路由不受影响。对于相同的参数，路由自己的`Where`替换路由器的：

```go
admin := route.Prefix("/admin").Where("id", routing.Number)

admin.Get("/users/{id}", adminusers.Show)
admin.Get("/teams/{id}", adminteams.Show)
```

`Where`也限制[域](#domain-routing)参数，如`{account}.example.com`中的`{account}`。

<a name="models-in-route-parameters"></a>
### 路径参数中的模型

如果路由参数保存了[模型](models.md)的 ID，例如 `/posts/{post}` 中的文章 ID，可以在处理函数中调用 `model.FromRoute` 查找模型。如果 ID 无效或找不到对应文章，`FromRoute` 返回的错误会生成 `404` 响应。

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}
```

`FromRoute` 默认使用模型类型的蛇形命名作为参数名，因此 `Post` 读取 `{post}`，`BlogPost` 读取 `{blog_post}`。若路由使用其他名称，例如 `/articles/{article}`，请显式传入。

```go
post, err := model.FromRoute[models.Post](r, "article")
```

要通过其他列查找文章，请在路由参数的冒号后指定列名，如 `/blog/{post:slug}`。`model.FromRoute` 会按该列查询。它只依赖请求，也能在[中间件](middleware.md)中使用。在 `/users/{user}/posts/{post}` 这样的嵌套路由中，应通过用户查找文章，避免在一个用户的 URL 下显示另一个用户的文章。详见模型指南中的[通过路由查找模型](models.md#finding-a-model-from-a-route)。

<a name="named-routes"></a>
## 命名路由

为路由命名后，应用其他部分可以按名称引用该路由，避免重复书写路径。在路由定义后链式调用 `Name` 即可为路由命名。

```go
route.Get("/users/{user}", users.Show).Name("users.show")
```

在处理函数或中间件中，可以将路由名称传给 `urls.Route` 生成 URL，或传给 `web.RedirectRoute` 进行重定向。如果路由只有一个参数，直接在名称后传入参数值即可。

```go
import (
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

link, err := urls.Route(r, "users.show", 7) // http://localhost/users/7

return web.RedirectRoute("users.show", 7)
```

也可以显式指定参数名。对于 `/users/{user}`，以下两种写法会生成相同的 URL。

```go
link, err := urls.Route(r, "users.show", "user", 7)

return web.RedirectRoute("users.show", "user", 7)
```

可以直接传入模型代替 ID。Laravel 默认使用模型的 ID 填充参数，也可以通过 [`RouteKeyName`](models.md#finding-a-model-from-a-route) 指定其他列。如果路由已指定列，如 `/blog/{post:slug}`，则使用路由指定的列。

```go
link, err := urls.Route(r, "posts.show", &post) // http://localhost/posts/42

return web.RedirectRoute("blog.show", &post) // http://localhost/blog/hello-world
```

对 `/posts/{post}/comments/{comment}` 这样的嵌套路由，可直接传入两个模型。Laravel 与 [`model.FromRoute`](models.md#finding-a-model-from-a-route) 一样，按模型类型的蛇形名称匹配参数。例如 `Post` 匹配 `{post}`，`Comment` 匹配 `{comment}`，因此传入模型的顺序不限。

```go
// http://localhost/posts/42/comments/7
link, err := urls.Route(r, "comments.show", &post, &comment)

return web.RedirectRoute("comments.show", &post, &comment)
```

也可以显式指定每个参数名，按名称和值成对传入，或使用 `urls.Params` 映射。下列调用生成的 URL 相同。

```go
link, err := urls.Route(r, "comments.show", "post", &post, "comment", &comment)

link, err = urls.Route(r, "comments.show", urls.Params{
	"post":    &post,
	"comment": &comment,
})
```

如果传入 ID、参数名与模型名不对应，或两个参数属于同一模型类型，请显式指定参数名。例如，Laravel 无法自动判断两个 `User` 中谁是发件人、谁是收件人。

```go
return web.RedirectRoute("messages.show", "sender", &sender, "recipient", &recipient)
```

在[视图](templates.md#urls)中生成路由链接时，请将路由名称传给 `route`，然后成对传入参数名和值。

```html
<a href="{{route "posts.show" "post" .Post.ID}}">{{.Post.Title}}</a>
```

更多 URL 生成功能，包括添加查询字符串和创建签名 URL，详见 [URL 生成指南](urls.md)。

<a name="route-groups"></a>
## 路由组

路由通常共享前缀、中间件或域。例如，管理区域中的每条路由都可能以`/admin`开头，并且需要登录用户。不要在每条路由上重复这些设置，而是向路由器询问具有这些设置的另一个路由器。 `Prefix`、`Name`、`Middleware`和`Domain`各自返回一个新的路由器，该路由器将路由注册到同一应用程序中，因此您可以在变量中保留一组路由。这里，[`auth.Authenticate`](authentication.md#protecting-routes)将未登录的访问者引导至登录页面：

```go
import "go.laravel.com/auth"

admin := route.Prefix("/admin").Middleware(auth.Authenticate{})

admin.Get("/", dashboard.Show)
admin.Get("/users", adminusers.Index)
```

原来的路由器没有改变，所以你以后在`route`注册的路由既没有前缀，也没有中间件。

如果您希望组的路由在其设置下缩进，请使用接收新路由器的函数调用`Group`。此示例注册与上一个示例相同的路由：

```go
route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/", dashboard.Show)
	route.Get("/users", adminusers.Index)
})
```

您也可以将一个组放置在另一个组内。内部组的前缀添加在外部组的前缀之后，并且内部组的路由运行两个组中的中间件。

<a name="prefixes"></a>
### 前缀

`Prefix`方法将路径添加到组中每条路由的起点。例如，您可能希望每个管理路由都以`/admin`开头：

```go
admin := route.Prefix("/admin")

admin.Get("/users", adminusers.Index) // Answers /admin/users.
```

<a name="middleware"></a>
### 中间件

要在组中的每条路由上运行[中间件](middleware.md)，请拨打`Middleware`。您可以将其与其他设置（例如前缀）结合起来。 Laravel 按照列出的顺序运行中间件：

```go
admin := route.Prefix("/admin").Middleware(auth.Authenticate{})

admin.Get("/", dashboard.Show)
admin.Get("/reports", reports.Index)
```

您还可以将中间件分配给单个路由。在组内，路由在组的中间件之后运行自己的中间件。在这里，每个管理页面都需要登录用户，计费页面还需要经过验证的电子邮件地址：

```go
admin := route.Prefix("/admin").Middleware(auth.Authenticate{})

admin.Get("/", dashboard.Show)
admin.Get("/billing", billing.Show).Middleware(auth.RequireVerifiedEmail{})
```

有时，组中的一条路由不应运行该组的中间件之一。拨打该路由上的`Without`。此状态页面位于`/admin`下，但任何人都可以看到它：

```go
admin := route.Prefix("/admin").Middleware(auth.Authenticate{})

admin.Get("/", dashboard.Show)
admin.Get("/status", status.Show).Without(auth.Authenticate{})
```

`Without`也适用于`web`和`api`组的中间件，例如CSRF保护，以及当您在路由器上调用它时，适用于整个组，如`route.Without(middleware.ValidateCSRFToken{})`中。要了解更多信息，请查看中间件指南的[不包括中间件](middleware.md#excluding-middleware)部分。

<a name="route-name-prefixes"></a>
### 路由名称前缀

管理区域通常具有反映公共区域的路由，例如每个区域中的用户列表，并且它们的名称会发生冲突。 `Name`方法为组中每条路由的名称添加前缀。 Laravel 完全按照你写的方式添加前缀，因此前缀以`.`结尾：

```go
admin := route.Prefix("/admin").Name("admin.")

admin.Get("/users", adminusers.Index).Name("users.index") // Named admin.users.index.
```

<a name="domain-routing"></a>
### 域路由

使用`Domain`将群组限制为主机。域可以捕获主机的一部分作为参数，例如多租户应用程序中的每个客户的帐户：

```go
route.Domain("admin.example.com").Group(func(route *routing.Router) {
	route.Get("/dashboard", admin.Dashboard)
})

route.Domain("{account}.example.com").Group(func(route *routing.Router) {
	route.Get("/users/{user}", users.Show)
})
```

第二组匹配`acme.example.com/users/42`。它的处理函数使用`r.PathValue`从域中读取帐户，与从路径中读取用户的方法相同：

```go
func Show(r *web.Request) *web.Response {
	account, user := r.PathValue("account"), r.PathValue("user")

	return web.Text("User " + user + " on the " + account + " account")
}
```

域参数匹配主机的一部分，因此`{account}.example.com`匹配`acme.example.com`但不匹配`eu.acme.example.com`。带域的路由优先于不带域的路由，参数较少的域优先于参数较多的域，因此`admin.example.com`无论您先注册哪个组都会到达自己的路由。

> [!WARNING]
> 在生产中，Laravel 仅响应您的`APP_URL`及其子域中的主机的请求。如果域路由使用了其他主机，例如`APP_URL`为`https://example.com`时的`example.org`，请将该主机添加到您的[可信主机](middleware.md#trusting-hosts)中。否则，Laravel 将用`400`拒绝其请求。

当您链接到这些域之一上的路由时，请传递域的参数以及路径的参数：

```go
// http://acme.example.com/users/42
link, err := urls.Route(r, "users.show", "account", "acme", "user", 42)
```

要了解更多信息，请查看 URL 生成指南的[域参数](urls.md#domain-parameters)部分。

<a name="head-metadata"></a>
### 页面元数据

`WithHead`给出一条路由或一个组的[页面元数据](head.md#metadata-for-routes)，例如页面标题或机器人规则。例如，搜索引擎不应索引管理区域，并且其仪表板需要标题：

```go
import "go.laravel.com/head"

admin := route.Prefix("/admin").WithHead(head.Head{Robots: "noindex, nofollow"})

admin.Get("/dashboard", dashboard.Show).WithHead(head.Head{Title: "Dashboard"})
```

当路由及其组都设置相同的标签（例如标题）时，Laravel 将使用路由的值。处理函数仍然可以通过调用[`head.Merge`](head.md#metadata-for-a-page)来更改其自己页面的任何标签。

<a name="resource-routes"></a>
## 资源路由

大多数应用程序的模型需要相同的创建、读取、更新和删除 (CRUD) 路由集。例如，照片库需要一个列出照片的页面、一个用于上传新照片的表单、一个显示单张照片的页面以及用于编辑和删除照片的路由。为每个模型注册这七个路由会重复，因此 Laravel 可以一次注册所有路由。传递`Resource`资源名称和[处理函数](handlers.md)用于其操作：

```go
import (
	"go.laravel.com/routing"

	"app/handlers/photos"
)

route.Resource("photos", routing.Resource{
	Index:   photos.Index,
	Create:  photos.Create,
	Store:   photos.Store,
	Show:    photos.Show,
	Edit:    photos.Edit,
	Update:  photos.Update,
	Destroy: photos.Destroy,
})
```

您设置的每个字段都会获取其操作的路由和名称：

| 领域 | 方法 | 统一资源标识符 | 路由名称 |
| --- | --- | --- | --- |
| `Index` | `GET` | `/photos` | `photos.index` |
| `Create` | `GET` | `/photos/create` | `photos.create` |
| `Store` | `POST` | `/photos` | `photos.store` |
| `Show` | `GET` | `/photos/{photo}` | `photos.show` |
| `Edit` | `GET` | `/photos/{photo}/edit` | `photos.edit` |
| `Update` | `PUT`或`PATCH` | `/photos/{photo}` | `photos.update` |
| `Destroy` | `DELETE` | `/photos/{photo}` | `photos.destroy` |

您遗漏的字段没有路由。例如，仅列出和显示照片集`Index`和`Show`的API。

由于路由是普通路由，因此其管理人员可能会发现照片为[模型](#models-in-route-parameters)。 `model.FromRoute`通过`{photo}`参数查找照片，或者返回一个错误并用`404`响应，您可以链接到模型本身的路由：

```go
// handlers/photos/photos.go
func Show(r *web.Request) *web.Response {
	photo, err := model.FromRoute[models.Photo](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(photo.Title)
}
```

```go
link, err := urls.Route(r, "photos.show", &photo) // http://localhost/photos/42
```

该参数是资源名称的单数形式，其中破折号写为下划线。所以`photos`有`{photo}`，`blog-posts`有`{blog_post}`，处理函数用`r.PathValue("blog_post")`读取。如果您想要其他名称，请设置`Parameter`字段：

```go
route.Resource("categories", routing.Resource{
	Show:      categories.Show,
	Parameter: "slug",
})
```

要给资源一个前缀或中间件，请在[组](#route-groups)上注册资源。

<a name="nested-resources"></a>
### 嵌套资源

有些资源只有在另一个资源内部才有意义。例如，照片库中的每条评论都会发布在照片上。您可以在`/photos/42/comments`处列出对照片 42 的评论，并在`/photos/42/comments/7`处显示一条评论。要嵌套这样的资源，请将其注册到一个以父级路径为前缀并带有[名称前缀](#route-name-prefixes)的组中。然后评论处理函数读取`photo`和`comment`参数：

```go
route.Prefix("/photos/{photo}").Name("photos.").Resource("comments", routing.Resource{
	Index: comments.Index, // GET /photos/{photo}/comments, named photos.comments.index.
	Store: comments.Store,
	Show:  comments.Show, // GET /photos/{photo}/comments/{comment}, named photos.comments.show.
})
```

一旦评论存在，它自己的 ID 通常就足以找到它，而不需要前面的照片 ID。如果您希望在这种情况下使用较短的 URI，请将单个评论上的操作注册为它们自己的资源。列出和存储评论的路由位于照片下方，因为它们需要知道评论属于哪张照片：

```go
route.Prefix("/photos/{photo}").Name("photos.").Resource("comments", routing.Resource{
	Index: comments.Index, // GET /photos/{photo}/comments
	Store: comments.Store, // POST /photos/{photo}/comments
})

route.Resource("comments", routing.Resource{
	Show:    comments.Show,    // GET /comments/{comment}
	Update:  comments.Update,  // PUT /comments/{comment}
	Destroy: comments.Destroy, // DELETE /comments/{comment}
})
```

<a name="singleton-resources"></a>
### 单例资源

有些资源并不是事物的列表。每个用户只有一个个人资料，因此其 URI 中不需要 ID：`/profile`显示登录用户的个人资料，`/profile/edit`显示用于更改它的表单。要注册这样的资源，请调用`Singleton`。单例可以有除`Index`之外的任何动作，因为只列出其中之一：

```go
route.Singleton("profile", routing.Singleton{
	Show:   profile.Show,   // GET /profile, named profile.show.
	Edit:   profile.Edit,   // GET /profile/edit
	Update: profile.Update, // PUT or PATCH /profile
})
```

单例也可能属于另一个资源。例如，每个用户在`/users/{user}/avatar`有一个头像：

```go
route.Prefix("/users/{user}").Name("users.").Singleton("avatar", routing.Singleton{
	Show:   avatars.Show, // GET /users/{user}/avatar, named users.avatar.show.
	Update: avatars.Update,
})
```

<a name="resource-middleware"></a>
### 某些操作的中间件

有时，只有某些资源的操作需要中间件。每个动作都是一条普通的路由，因此您可以通过一个路由器注册一些动作，而通过另一个路由器注册其余的动作。在此示例中，任何登录用户都可以列出和显示照片，但只有具有[验证了他们的电子邮件地址](verification.md#requiring-a-verified-email)的用户可以存储、更改或删除照片：

```go
signedIn := route.Middleware(auth.Authenticate{})

signedIn.Resource("photos", routing.Resource{
	Index: photos.Index,
	Show:  photos.Show,
})

signedIn.Middleware(auth.RequireVerifiedEmail{}).Resource("photos", routing.Resource{
	Store:   photos.Store,
	Update:  photos.Update,
	Destroy: photos.Destroy,
})
```

每条路由都保留其常规路径和名称，例如`photos.store`。要阻止某些操作运行组的中间件之一，请在`Without`的路由器上注册这些操作。

<a name="fallback-routes"></a>
## 后备路由

如果没有后备，没有匹配路由的请求将获得`404`页面。 `Fallback`方法定义了一个处理这些请求的路由：

```go
route.Fallback(pages.NotFound)
```

新应用程序以返回`web.Abort(http.StatusNotFound)`的回退结束`routes/web.go`。 `routes/web.go`中的后备运行`web`中间件组，就像文件的其他路由一样，因此未知页面呈现为您的Inertia[错误页面](inertia.md#error-pages)。后备仅处理其组前缀下的路径。例如，在`route.Prefix("/v2")`上注册的后备处理`/v2`下的未知路径，而在`routes/web.go`末尾的后备处理其他所有内容。

在请求到达您的后备之前，Laravel 会从应用程序的`public`目录（如果有）提供一个匹配文件。例如，请求`/robots.txt`得到`public/robots.txt`。

<a name="form-method-spoofing"></a>
## 模拟表单请求方法

HTML 表单只能发送`GET`和`POST`个请求。要从表单调用`PUT`、`PATCH`或`DELETE`路由，请添加隐藏的`_method`字段。 Laravel 使用字段的值作为请求的方法。在视图中，`methodField`为您写入该字段：

```html
<form action="/photos/7" method="POST">
    {{methodField "DELETE"}}
    {{csrfField}}

    <button>Delete photo</button>
</form>
```

在上传文件的表单中，将`_method`字段放在文件输入之前，因为 Laravel 只查找正文开头的字段。 [Inertia](inertia.md)和其他JavaScript客户端发送真实的`PUT`、`PATCH`和`DELETE`请求，因此它们不需要`_method`。

<a name="accessing-the-current-route"></a>
## 访问当前路由

有时除处理函数之外的代码需要知道匹配的是哪个路由，例如仅适用于某些页面的[中间件](middleware.md)。路由中间件读取带有`r.PathValue`的域或路径参数，就像处理函数一样，当路由没有这样的参数时，获取`""`：

```go
if account := r.PathValue("account"); account != "" {
	slog.InfoContext(r, "Serving an account page", "account", account)
}
```

`r.Route()`返回与请求匹配的路由。它的字段包含路由的名称、URI、域、方法和处理函数：

```go
current := r.Route()

current.Name    // "users.show"
current.URI     // "/users/{user}"
current.Handler // "app/handlers/users.Show"
```

要根据一种或多种模式检查路由名称，请拨打`r.RouteIs`。模式中的`*`代表任何文本：

```go
if r.RouteIs("admin.*") {
	// ...
}
```

[全局中间件](middleware.md#global-middleware)在路由之前运行，因此`r.Route()`在那里返回空路由。路由中间件和处理函数会看到匹配的路由。

<a name="request-limits"></a>
## 请求限制

接受任意大小的请求主体的服务器可以让一个客户端填满其内存或磁盘。所以Laravel限制每个请求体，当请求超过限制时返回`413 Content Too Large`：

| 限制 | 默认 | 它限制了什么 |
| --- | --- | --- |
| `Body` | 2 兆字节 | JSON 或表单正文的大小。 |
| `Uploads` | 16 兆字节 | 多部分正文的大小，包括其文件。 |
| `Fields` | 1000 | JSON 正文、表单正文或查询字符串中的字段数。 |
| `Files` | 20 | 正文中的文件数量。 |

默认值适合大多数路由，但某些路由需要更多空间，例如视频上传。在该路由上调用`Limits`以提高其限制，应用程序的其余部分保留默认值。通过`web.NoLimit`取消对流式传输自己的请求正文的路由的限制：

```go
import "go.laravel.com/web"

route.Post("/videos", videos.Store).Limits(web.Limits{Uploads: 512 << 20})
route.Post("/streams", streams.Ingest).Limits(web.Limits{Body: web.NoLimit})
```

您也可以在路由器上调用`Limits`，例如`route.Prefix("/imports").Limits(...)`，来更改组内每条路由的限制。您保留为零的字段将保留路由已有的限制。要更改整个应用程序的默认字段和文件数，请在`.env`文件中设置`SERVER_MAX_INPUT_VARS`和`SERVER_MAX_FILE_UPLOADS`。

<a name="timeouts"></a>
## 超时

永远等待缓慢查询的处理函数会保持连接打开，并且足够多的连接不会为其他访问者留下空间。所以每条路由都有30秒的时间来回答。如果一条路由需要更长的时间，访问者会得到`503 Service Unavailable`，Laravel 会报告一条命名该路由的错误。

有些路由需要更多时间，例如构建大型报告的路由。在路由或群组上拨打`Timeout`以更改其超时。超时为零可以让路由按照需要的时间运行：

```go
import "time"

route.Post("/reports", reports.Store).Timeout(2 * time.Minute)

exports := route.Prefix("/exports").Timeout(5 * time.Minute)
```

超时限制适用于路由的中间件和处理函数，不包括发送响应的时间。即使超过了时限，[流式响应](responses.md#streamed-responses)或大文件下载仍可继续。

> [!WARNING]
> 到达超时时间后，Laravel 会向客户端发送响应，并取消[请求的上下文](context.md#when-a-request-ends)，但无法强制停止处理函数。请将`r`传给每一次数据库查询和 HTTP 调用，使它们也能响应取消信号。

<a name="cors"></a>
## 跨域资源共享

当另一个源上的 JavaScript 调用您的应用程序时，例如`app.example.com`上的单页应用程序调用您的 API，浏览器首先会询问您是否允许。 Laravel 的`HandleCORS`中间件为您回答这些跨域资源共享（CORS）请求。默认情况下，任何源端都可以调用`/api`下的路径，不能调用其他路径。

要更改谁可以调用您的应用程序，请替换`bootstrap/app.go`的`Middleware`选项中的中间件。这个例子只允许`https://app.example.com`，让其请求携带cookie，并让浏览器记住答案一个小时：

```go
import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Replace(middleware.HandleCORS{
		Paths:            []string{"api/*"},
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowCredentials: true,
		MaxAge:           time.Hour,
	})
},
```

这些是设置`HandleCORS`：

| 领域 | 它允许什么 | 空时 |
| --- | --- | --- |
| `Paths` | 回答其他来源的路径，其中`*`代表任何文本 | `api/*` |
| `AllowedOrigins` | 可能调用您的应用程序的来源，例如`https://*.example.com` | 每个原点，除非你设置了`AllowedOriginPatterns` |
| `AllowedOriginPatterns` | 可能调用您的应用程序的其他来源的正则表达式 | 无 |
| `AllowedMethods` | 其他来源可以使用的方法 | 每种方法 |
| `AllowedHeaders` | 其他来源可能发送的请求标头 | 每个标题 |
| `ExposedHeaders` | 他们的 JavaScript 可能读取的响应标头 | 无 |
| `MaxAge` | 浏览器可以记住预检答案多长时间 | 浏览器默认的 |
| `AllowCredentials` | 请求是否可以携带访问者的cookie | `false` |

当您需要允许遵循`*`无法表达的模式的源时，例如`https://pr-42.preview.example.com`处每个拉取请求的预览部署，请在`AllowedOriginPatterns`中列出它们的正则表达式。当表达式匹配它的任何部分时，Laravel 允许使用原点，因此以`^`开始表达式并以`$`结束以匹配整个原点：

```go
m.Replace(middleware.HandleCORS{
	AllowedOrigins: []string{"https://app.example.com"},
	AllowedOriginPatterns: []*regexp.Regexp{
		regexp.MustCompile(`^https://pr-\d+\.preview\.example\.com$`),
	},
})
```

如果您设置了`AllowCredentials`，还要在`AllowedOrigins`或`AllowedOriginPatterns`中列出您信任的来源。否则，任何网站都可能以登录访问者的身份调用您的应用程序。

<a name="the-health-route"></a>
## 健康检查路由

负载均衡器、容器平台和正常运行时间监视器会在向您的应用程序发送流量之前询问其是否已启动。新应用程序在`/up`处回答它们，`Health`选项在`bootstrap/app.go`中设置：

```go
Routes: laravel.Routes{
	Web:    routes.Web,
	Health: "/up",
},
```

在任何中间件运行之前，运行状况路由会用`200`应答`GET`请求，因此检查不需要会话并且可以在任何主机上工作。如果您不想选择健康路由，请将`Health`留空。
