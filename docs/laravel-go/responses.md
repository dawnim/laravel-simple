# 响应

- [简介](#introduction)
- [创建响应](#creating-responses)
    - [文本和 JSON](#text-and-json)
    - [HTML](#html)
    - [Inertia](#inertia)
    - [已创建，无内容](#created-and-no-content)
    - [状态代码和标头](#status-codes-and-headers)
    - [Cookie](#cookies)
- [重定向](#redirects)
    - [重定向至路由](#redirecting-to-routes)
    - [使用一次性会话数据重定向](#redirecting-with-flashed-session-data)
    - [重定向到预期页面](#redirecting-to-the-intended-page)
    - [重定向状态码](#redirect-status-codes)
- [文件](#files)
    - [文件下载](#file-downloads)
    - [文件回复](#file-responses)
    - [生成内容的下载](#downloads-of-generated-content)
- [流式响应](#streamed-responses)
    - [流式 JSON 响应](#streamed-json-responses)
    - [事件流](#event-streams)
- [你自己的回应](#responses-of-your-own)
- [测试](#testing)

<a name="introduction"></a>
## 简介

应用中的路由和处理函数都会返回 HTTP 响应，发给浏览器或 API 客户端。在 Laravel 中，每个[处理函数](handlers.md)返回一个`*web.Response`；`web`包为不同类型的响应提供相应函数，例如`web.JSON`、`web.View`和`web.Redirect`。

无论处理函数返回纯文本、JSON、渲染视图、重定向、文件下载还是实时流，Laravel 都会为您处理状态代码、标头和正文。每个函数都会返回一个响应，您可以在返回之前不断更改该响应，例如通过设置其状态代码或附加标头。

<a name="creating-responses"></a>
## 创建响应

<a name="text-and-json"></a>
### 文本和 JSON

最基本的响应是纯文本，您可以用`web.Text`返回：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Text("Hello World")
	})
}
```

构建API或返回结构化数据时，可将任意值传递给`web.JSON`。 Laravel 将值编码为 JSON，并将`Content-Type`头设置为`application/json`。结构体由其`json`标签进行编码：

```go
package health

import "go.laravel.com/web"

type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func Show(r *web.Request) *web.Response {
	return web.JSON(Health{Status: "ok", Version: "1.0.0"})
}
```

对于定义结构不会添加任何内容的小负载，您可以传递一个映射：

```go
return web.JSON(map[string]any{"status": "ok", "version": "1.0.0"})
```

由于[模型](models.md)是带有`json`标签的结构体，因此您还可以返回一个模型或模型切片：

```go
package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
```

任何标记为`json:"-"`的字段都会被排除在 JSON 之外。您的应用程序的`User`模型以这种方式标记其`Password`和`RememberToken`字段，因此它们不会在 JSON 响应中公开。

<a name="html"></a>
### HTML

当你想在服务器上渲染一个HTML页面时，返回[视图](views.md)和`web.View`。传递视图的名称及其呈现的数据：

```go
package pages

import "go.laravel.com/web"

func About(r *web.Request) *web.Response {
	return web.View("about", map[string]any{"Company": "Laravel"})
}
```

有时您已经拥有您信任的 HTML，例如您的构建步骤从 Markdown 生成的服务条款页面。将其传递给`web.HTML`以将其作为 HTML 页面发送。 `web.HTML`完全按照您提供的字符串发送，不进行转义，因此切勿将用户的值放入其中。在此示例中，生成的`terms.html`位于处理函数文件旁边，`//go:embed`将其构建到您的应用程序中：

```go
package legal

import (
	_ "embed"

	"go.laravel.com/web"
)

//go:embed terms.html
var terms string

func Terms(r *web.Request) *web.Response {
	return web.HTML(terms)
}
```

<a name="inertia"></a>
### Inertia

如果您想在 React、Vue 或 Svelte 中构建前端而不构建和维护单独的 API，您可以返回[Inertia](inertia.md)响应而不是服务器渲染的视图。将前端页面组件的名称及其属性传递给`inertia.Render`：

```go
package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
```

要了解更多关于渲染Inertia页面、共享数据和在前端处理表单的信息，请查看[Inertia 指南](inertia.md)。

<a name="created-and-no-content"></a>
### 已创建，无内容

在构建 JSON API 时，您通常会在创建资源后响应`201 Created`，在删除资源后响应`204 No Content`。 Laravel 提供`web.Created`将值编码为具有`201`状态的 JSON，并提供`web.NoContent`发送空的`204`响应。

在这个`posts`处理函数包中，`StorePost`是帖子的[验证输入](validation.md#defining-the-input)，`Store`为登录用户创建帖子，`Destroy`删除路由命名的帖子：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{UserID: models.CurrentUser(r).ID, Title: form.Title, Body: &form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Created(post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

如果您还想告诉客户新帖子的位置，请附加带有帖子 URL 的`Location`标头。 [`urls.Route`](urls.md#models-and-your-own-types)根据路由名称和帖子构建 URL：

```go
link, err := urls.Route(r, "posts.show", &post)
if err != nil {
	return web.Fail(err)
}

return web.Created(post).WithHeader("Location", link)
```

<a name="status-codes-and-headers"></a>
### 状态代码和标头

有时，处理函数需要以`200 OK`以外的状态代码进行响应，例如在排队后台导出后返回`202 Accepted`。要设置状态代码，请将`WithStatus`链接到任何响应上：

```go
package exports

import (
	"net/http"

	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	// Queue the export...

	return web.Text("Your export is being prepared.").WithStatus(http.StatusAccepted)
}
```

要将标头附加到任何响应，请为每个标头链接一次`WithHeader`。您附加的标头将替换任何同名的现有标头，包括视图的`Content-Type`等默认标头：

```go
func Feed(r *web.Request) *web.Response {
	return web.View("feed", nil).WithHeader("Content-Type", "application/rss+xml")
}

func Report(r *web.Request) *web.Response {
	return web.View("reports.show", nil).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Frame-Options", "DENY")
}
```

如果您想向标头添加第二个值而不是替换它，请使用响应的`Header`字段，它是标准的`http.Header`，如`res.Header.Add("Link", next)`中所示。要为整个路由设置缓存头，请使用[`CacheHeaders` 中间件](middleware.md#cache-headers)。

由于每种响应都是`*web.Response`，因此处理函数的不同分支可能会返回不同类型的响应。例如，此处理函数使用 JSON 应答 API 客户端，并使用视图应答浏览器：

```go
func Show(r *web.Request) *web.Response {
	report := map[string]any{"title": "Q3 Sales", "total": 1200}

	if r.ExpectsJSON() {
		return web.JSON(report)
	}

	return web.View("reports.show", report)
}
```

要响应错误状态，请返回`web.Abort`状态，或返回`web.Fail`错误。 Laravel 将[错误](errors.md)呈现为浏览器的页面和 API 客户端的 JSON，并将链接到错误响应的任何标头和 cookie 一起发送：

```go
return web.Abort(http.StatusServiceUnavailable).WithHeader("Retry-After", "60")
```

<a name="cookies"></a>
### Cookie

有时，处理函数需要在用户的浏览器中存储一个小值，例如他们喜欢的颜色主题。您可以使用`WithCookie`将 cookie 附加到任何传出响应，并使用`WithoutCookie`从浏览器中删除 cookie。 `cookie`包构建 cookie，而`cookie.Forever`则创建一个浏览器在浏览器允许的情况下保留的时间：

```go
package settings

import (
	"go.laravel.com/cookie"
	"go.laravel.com/web"
)

func UpdateTheme(r *web.Request) *web.Response {
	return web.Back().WithCookie(cookie.Forever("theme", "dark"))
}

func ForgetTheme(r *web.Request) *web.Response {
	return web.Back().WithoutCookie("theme")
}
```

要了解有关 cookie 生命周期、属性以及 Laravel 如何加密 cookie 的更多信息，请查看[Cookie指南](cookies.md)。

<a name="redirects"></a>
## 重定向

保存表单或完成操作后，通常需要将用户带到另一个页面。要重定向到路径或完整 URL（如支付服务商的收银台），请返回 `web.Redirect`。要返回来源页，请使用 `web.Back`。

```go
func Dashboard(r *web.Request) *web.Response {
	return web.Redirect("/home/dashboard")
}

func Update(r *web.Request) *web.Response {
	// Save the user's settings...

	return web.Back()
}
```

当提交的表单无效时，您不需要自己重定向回来。当您将验证错误传递给`web.Fail`时，Laravel 会将用户重定向回包含错误及其输入的表单。要了解更多信息，请查看验证指南的[验证响应](validation.md#validation-responses)部分。

<a name="redirecting-to-routes"></a>
### 重定向至路由

要重定向到您的应用程序之一的[命名路由](routing.md#named-routes)，请返回`web.RedirectRoute`以及路由名称。如果您稍后更改路由的路径，重定向将遵循它。在名称后面传递路由参数，作为名称和值成对传递。例如，创建帖子的处理函数可能会重定向到新帖子的页面：

```go
return web.RedirectRoute("posts.show", &post)
```

也可以显式指定参数名，例如 `return web.RedirectRoute("posts.show", "post", &post)`。Laravel 默认使用文章 ID 填充 `post` 参数。路由指定其他列时，例如 `/posts/{post:slug}`，就使用该列的值。详见 URL 生成指南中的[模型和自定义类型](urls.md#models-and-your-own-types)。

要重定向到 `/posts/{post}/comments/{comment}`，可以直接传入 `Post` 和 `Comment`。

```go
return web.RedirectRoute("comments.show", &post, &comment)
```

若要显式指定参数名，请在每个名称后传入对应的值。

```go
return web.RedirectRoute("comments.show", "post", &post, "comment", &comment)
```

与 `urls.Route` 一样，`web.RedirectRoute` 也接受 [`urls.Params` 映射](urls.md#route-parameters)。

```go
return web.RedirectRoute("comments.show", urls.Params{
	"post":    &post,
	"comment": &comment,
})
```

要为重定向添加当前标签页或筛选条件等查询参数，可将 `url.Values` 传给 `WithQuery`。再调用 `WithFragment` 即可滚动到目标页的指定位置，例如文章评论区。下面的示例重定向到 `/posts/42?tab=comments#reply`。

```go
return web.RedirectRoute("posts.show", &post).
	WithQuery(url.Values{"tab": {"comments"}}).
	WithFragment("reply")
```

<a name="redirecting-with-flashed-session-data"></a>
### 使用一次性会话数据重定向

重定向到新页面和[将数据刷新到会话](session.md#flash-data)经常一起出现，例如显示确认表单已保存的横幅。要为下一个请求闪烁一个值，请将`With`链接到重定向上：

```go
func Update(r *web.Request) *web.Response {
	// Update the user's profile...

	return web.Back().With("status", "Profile saved.")
}
```

闪烁的值仅适用于下一个请求。视图可以用[`session "status"`](templates.md#session-data)来读取它。如果您的应用程序使用 Inertia，请改为用[`inertia.Flash`](inertia.md#flash-data)闪烁该值，以便下一页在其一次性会话数据中接收该值。

如果处理函数中的检查失败（例如优惠券过期），您可以将用户退回，并在该字段旁边显示错误。将字段名称和消息链接到重定向`WithError`，然后链接`WithInput`，以便表单可以[重新填充自己](requests.md#old-input)：

```go
return web.Back().WithError("coupon", "That coupon has expired.").WithInput()
```

连锁附加的`WithError`调用将错误附加到更多字段，或者在失败的[表单验证](validation.md)后重定向时将`*web.InputError`传递给`WithErrors`。由于Flash数据存储在会话中，因此重定向上的`With`、`WithInput`、`WithError`和`WithErrors`仅适用于`web`中间件组中的路由。

<a name="redirecting-to-the-intended-page"></a>
### 重定向到预期页面

当访客访问需要身份验证的页面时，[`Authenticate`](authentication.md#redirecting-guests)中间件会将该页面的 URL 存储在会话中，并将访客发送到您的登录页面。他们登录后，`auth.RedirectIntended`将他们发送到他们最初请求的页面。如果会话没有这样的页面，它会重定向到您传递给它的路径（或使用`auth.RedirectIntendedRoute`回退到指定的路由）：

```go
package login

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	// Log the user in...

	return auth.RedirectIntendedRoute("dashboard")
}
```

<a name="redirect-status-codes"></a>
### 重定向状态码

默认情况下，重定向以`302 Found`状态代码响应。如果您需要不同的状态代码，请将`WithStatus`链接到重定向，例如`http.StatusSeeOther`代表`303`，或`http.StatusMovedPermanently`代表已永久移动的页面：

```go
return web.Redirect("/login").WithStatus(http.StatusSeeOther)

return web.Redirect("/pricing").WithStatus(http.StatusMovedPermanently)
```

如果旧地址不需要自己的处理函数，您可以注册一个[重定向路由](routing.md#redirect-routes)来代替。

如果你的应用程序使用了 Inertia，Laravel 在`PUT`、`PATCH`、`DELETE`个请求之后会执行[自动将`302`重定向为`303`](inertia.md#redirects)，所以你不需要自己设置状态。

<a name="files"></a>
## 文件

有些文件不应公开访问，例如只有其所有者才能看到的发票和报告。检查用户是否具有访问权限后，您可以从处理函数返回磁盘上的文件。

<a name="file-downloads"></a>
### 文件下载

要提示用户的浏览器下载文件，请返回`web.Download`以及文件的路径和浏览器保存该文件的名称。传入`""`作为名称，保留文件本身的名称：

```go
func Report(r *web.Request) *web.Response {
	return web.Download("storage/reports/q3.pdf", "Q3 Report.pdf")
}
```

<a name="file-responses"></a>
### 文件回复

要直接在浏览器中显示而不是下载文件，例如图像或PDF，请返回`web.File`。例如，该处理函数显示 ID 为路由名称的发票，如`/invoices/{invoice}`：

```go
package invoices

import (
	"fmt"

	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("invoice")
	if err != nil {
		return web.Fail(err)
	}

	return web.File(fmt.Sprintf("storage/invoices/%d.pdf", id))
}
```

对于`web.Download`和`web.File`，Laravel 从文件扩展名中设置`Content-Type`标头并响应条件和范围请求，以便浏览器可以缓存文件并恢复中断的下载。如果文件不存在，Laravel 会返回`404`。相对路径根据应用程序的[基本路径](configuration.md#the-base-path)而不是进程的工作目录进行解析。

> [!WARNING]
> 切勿直接从不受信任的用户输入构建文件路径，例如来自`r.PathValue`的原始文件名。包含`..`或前导`/`的路径可以允许用户读取您的应用程序可以读取的任何文件。使用整数 ID，如`r.PathInt`返回，在数据库中查找路径，或从[存储盘](filesystem.md)提供文件。

如果文件存储时没有扩展名，请自行设置其内容类型`WithHeader`：

```go
return web.File(fmt.Sprintf("storage/avatars/%d", id)).WithHeader("Content-Type", "image/png")
```

如果只为本次响应生成磁盘上的临时文件，例如一次性导出文件，可以通过 `r.AfterResponse` 注册删除函数。Laravel 会在响应发送完毕后调用它。

```go
path := "storage/exports/tmp-users.csv"

// Write the export...

r.AfterResponse(func() { os.Remove(path) })

return web.Download(path, "users.csv")
```

对于[存储磁盘](filesystem.md)之一上的文件，例如 S3 存储桶，请使用`web.DiskFile`和`web.DiskDownload`。两者都获取磁盘和磁盘上文件的路径，并且`storage.From`返回应用程序的默认磁盘：

```go
return web.DiskDownload(storage.From(r), "invoices/2026-11.pdf", "invoice.pdf")
```

> [!NOTE]
> Laravel 可以直接提供`public`目录中的文件，无须定义路由。对于需要由处理函数判断是否允许访问的私有文件，请使用`web.File`和`web.Download`。

<a name="downloads-of-generated-content"></a>
### 生成内容的下载

有时，您希望以下载方式提供生成的内容（例如 CSV 导出），而不是先将临时文件写入磁盘。返回`web.Attachment`和文件名以及任意`io.Reader`，Laravel 根据名称设置内容类型：

```go
package users

import (
	"encoding/csv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Export(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var export strings.Builder

	rows := csv.NewWriter(&export)
	rows.Write([]string{"name", "email"})
	for _, user := range users {
		rows.Write([]string{user.Name, user.Email})
	}
	rows.Flush()

	return web.Attachment("users.csv", strings.NewReader(export.String()))
}
```

`web.Attachment`在读取内容时发送内容，因此您也可以传递从其他服务下载的内容，而不将其保留在内存中。例如，此处理函数发送计费服务返回的发票 PDF。下载发送后，Laravel 将关闭计费服务的响应正文：

```go
package invoices

import (
	"net/http"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"
)

func Download(r *web.Request) *web.Response {
	invoice, err := httpclient.EnsureSuccessful().
		Stream(r, http.MethodGet, "https://billing.example.com/invoices/7.pdf")
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment("invoice.pdf", invoice.Body)
}
```

对于大型导出，将整个文件保存在内存中是不切实际的。相反，返回一个[`web.StreamDownload`](#streamed-responses)，它会在代码写入时发送每一行。

<a name="streamed-responses"></a>
## 流式响应

有些响应需要一段时间才能生成，例如 AI 模型逐个令牌到达的回复或部署的实时输出。流式响应不是等到整个响应准备就绪，而是在代码写入后立即将每个部分发送到客户端。

要流式传输响应，请使用写入正文的函数返回`web.Stream`。一旦处理函数返回，Laravel 就会调用该函数，并立即将每个写入发送到客户端：

```go
package deploys

import (
	"fmt"
	"io"

	"go.laravel.com/web"
)

func Deploy(r *web.Request) *web.Response {
	return web.Stream(func(w io.Writer) error {
		for _, step := range []string{"Building", "Migrating", "Done"} {
			// Run the step...

			if _, err := fmt.Fprintln(w, step); err != nil {
				return err
			}
		}

		return nil
	})
}
```

一旦客户端断开连接，写入就会失败，因此返回写入错误会停止您的函数。如果你的函数返回任何其他错误，Laravel [报告](errors.md#reporting-errors)错误并突然结束响应，这样客户端就可以知道流被缩短了。当你的函数运行时，Laravel 已经发送了状态和标头，因此错误不会成为错误页面。在返回流之前，请检查处理函数中可以执行的操作，例如用户是否可以看到部署。

流式响应默认使用`text/plain`。要发送其他内容类型，请将`WithHeader`链接到响应上：

```go
func Answer(r *web.Request) *web.Response {
	return web.Stream(func(w io.Writer) error {
		_, err := io.WriteString(w, "# Summary\n\nHere is the streamed Markdown reply.")

		return err
	}).WithHeader("Content-Type", "text/markdown")
}
```

如果您希望浏览器将流保存为文件，请返回`web.StreamDownload`。它采用文件名和同类函数，并根据名称设置内容类型。例如，此处理函数将每个帖子作为 CSV 行进行流式传输，使用[`LazyByID`](models.md#chunking-and-streaming)一次从数据库中读取 1,000 个帖子：

```go
package posts

import (
	"encoding/csv"
	"io"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Export(r *web.Request) *web.Response {
	posts := model.Query[models.Post]().LazyByID(r, 1000)

	return web.StreamDownload("posts.csv", func(w io.Writer) error {
		rows := csv.NewWriter(w)
		for post, err := range posts {
			if err != nil {
				return err
			}
			if err := rows.Write([]string{strconv.FormatInt(post.ID, 10), post.Title}); err != nil {
				return err
			}
		}

		rows.Flush()

		return rows.Error()
	})
}
```

路由的[超时](routing.md#timeouts)覆盖处理函数，但不覆盖流，因此只要有东西要发送，流就可以运行。

> [!NOTE]
> Laravel 在处理函数返回之后和发送响应正文之前保存会话。在返回流之前，在处理函数中进行任何[会话](session.md)更改，而不是在写入流的函数内进行。

在前端，您可以使用`@laravel/stream-react`或`@laravel/stream-vue`中的`useStream`钩子来使用流式响应。为您的前端安装包：

```shell
npm install @laravel/stream-react
```

`useStream`发送`POST`请求，所以在`routes/web.go`中注册`route.Post`的路由，如`route.Post("/deploy", deploys.Deploy)`。该钩子从`web`组设置的`XSRF-TOKEN`cookie中读取CSRF令牌。一旦调用`send`，钩子就会自动将每个传入的块附加到`data`：

```tsx
import { useStream } from "@laravel/stream-react";

export default function Deploy() {
    const { data, isFetching, isStreaming, send } = useStream("/deploy");

    return (
        <div>
            <pre>{data}</pre>
            {isFetching && <p>Connecting...</p>}
            <button onClick={() => send({})} disabled={isStreaming}>
                Deploy
            </button>
        </div>
    );
}
```

<a name="streamed-json-responses"></a>
### 流式 JSON 响应

当您需要以 JSON 形式返回大型列表（例如数据库中的每个用户）时，将整个列表一次加载到内存中可能会很慢且成本高昂。相反，返回`web.StreamJSON`，它会在每个项目到达时对其进行编码和发送。

传递`web.StreamJSON`一个迭代器，比如模型查询的[`LazyByID`](models.md#chunking-and-streaming)，批量读取数据库中的行。 Laravel 将项目作为 JSON 数组发送：

```go
package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return web.StreamJSON(model.Query[models.User]().LazyByID(r, 500)) // [{"id":1,...},...]
}
```

如果您希望将数组包装在顶级键下的 JSON 对象中，请使用`Key`构建`web.JSONStream`并调用其`Response`方法：

```go
return web.JSONStream[models.User]{
	Items: model.Query[models.User]().LazyByID(r, 500),
	Key:   "users",
}.Response() // {"users":[{"id":1,...},...]}
```

如果查询中途失败，Laravel [报告](errors.md#reporting-errors) 会出现错误并突然结束响应，因此客户端看到的是不完整的 JSON，而不是看起来已完成的列表。

在前端，`@laravel/stream-react`或`@laravel/stream-vue`中的`useJsonStream`钩子读取流式响应并在流完成后解析 JSON：

```tsx
import { useJsonStream } from "@laravel/stream-react";

type User = {
    id: number;
    name: string;
    email: string;
};

export default function Users() {
    const { data, send } = useJsonStream<{ users: User[] }>("/users");

    return (
        <div>
            <ul>
                {data?.users.map((user) => (
                    <li key={user.id}>{user.name}</li>
                ))}
            </ul>
            <button onClick={() => send({})}>Load Users</button>
        </div>
    );
}
```

<a name="event-streams"></a>
### 事件流

当您想要在服务器上发生事情时将更新推送到页面（例如显示作者发布帖子时有多少帖子的仪表板），请通过一个长期连接发送服务器发送的事件 (`text/event-stream`)。使用为每个`web.Event`调用`send`的函数返回`web.StreamEvents`并返回任何错误。没有`Name`的事件将作为`update`事件发送。例如，此处理函数每五秒发送一次帖子数：

```go
package posts

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Count(r *web.Request) *web.Response {
	return web.StreamEvents(func(send func(web.Event) error) error {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			count, err := model.Query[models.Post]().Count(r)
			if err != nil {
				return err
			}
			if err := send(web.Event{Data: count}); err != nil {
				return err
			}

			select {
			case <-r.Done():
				return nil
			case <-ticker.C:
			}
		}
	})
}
```

`send`一旦客户端断开连接就会失败，因此返回错误会彻底停止该功能。如果你的函数返回任何其他错误，Laravel[报告](errors.md#reporting-errors)它并结束流而不发送最终的`</stream>`事件。让函数在请求结束时停止，如示例中的`r.Done()`，或者在用户离开页面后继续运行。如果你已经有一个不会失败的`iter.Seq[web.Event]`，就把它传给`web.Events`吧。

当数据是字符串或`[]byte`时，Laravel 发送事件的`Data`，否则发送 JSON。如果您想为事件指定一个浏览器可以单独监听的自定义名称，请设置其`Name`。要发送 HTML，例如每个帖子发布时的表行，请传递带有视图名称及其数据的`web.Partial`，Laravel 会呈现该事件的视图：

```go
if err := send(web.Event{
	Name: "post-published",
	Data: web.Partial{View: "posts.row", Data: post},
}); err != nil {
	return err
}
```

在前端，来自`@laravel/stream-react`或`@laravel/stream-vue`的`useEventStream`钩子监听`update`事件并在每个事件到达时更新`message`：

```tsx
import { useEventStream } from "@laravel/stream-react";

export default function PostCount() {
    const { message } = useEventStream("/posts/count");

    return <div>{message}</div>;
}
```

当迭代器用完事件时，Laravel 会发送包含`</stream>`的最终`update`事件，以便`@laravel/stream`钩子知道流已完成。如果您使用浏览器的`EventSource`API手动消费流，请在`</stream>`到达时关闭连接，这样浏览器就不会自动重新连接：

```js
const source = new EventSource("/posts/count");

source.addEventListener("update", (event) => {
    if (event.data === "</stream>") {
        source.close();

        return;
    }

    console.log(event.data);
});
```

如果您想发送不同的最终事件，或者完全省略它，请构建一个`web.EventStream`并调用其`Response`方法：

```go
return web.EventStream{
	Events: events,
	End:    &web.Event{Name: "done", Data: "complete"},
}.Response()

return web.EventStream{
	Events:          events,
	WithoutEndEvent: true,
}.Response()
```

虽然没有事件到达，Laravel 每 15 秒发送一条评论，这样代理就不会关闭连接。

<a name="responses-of-your-own"></a>
## 你自己的回应

如果您的应用程序中的多个处理函数返回相同类型的响应，您可以为其指定一个返回`*web.Response`的函数。例如，对后台工作进行排队的 API 可能会定义一个`Accepted`函数，该函数将有效负载编码为具有`202 Accepted`状态的 JSON：

```go
package responses

import (
	"net/http"

	"go.laravel.com/web"
)

// Accepted answers a request whose work was queued.
func Accepted(value any) *web.Response {
	return web.JSON(value).WithStatus(http.StatusAccepted)
}
```

处理函数现在可以返回`responses.Accepted(job)`，并且因为它返回`*web.Response`，所以它们可以将`WithHeader`、`WithCookie`和`WithoutCookie`链接到它上面，就像链接到任何其他响应一样。

<a name="testing"></a>
## 测试

要测试您的路由返回的响应，请发送带有[测试客户端](testing.md)的请求并将断言链接到每个响应上。例如，这些测试检查`/feed`是否返回 RSS 内容类型，以及保存配置文件是否重定向回状态消息。 `From`设置请求来自的页面，`AssertRedirectBack`检查响应是否重定向到该页面：

```go
package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheFeedIsRSS(t *testing.T) {
	tests.New(t).Get("/feed").
		AssertOK().
		AssertHeader("Content-Type", "application/rss+xml")
}

func TestSavingTheProfileRedirectsBack(t *testing.T) {
	tests.New(t).From("/profile").Post("/profile", url.Values{"name": {"Taylor"}}).
		AssertRedirectBack().
		AssertSessionHas("status", "Profile saved.")
}
```

测试客户端在返回之前读取流式响应的末尾，因此`AssertSee`检查流的整个主体。要了解有关断言状态代码、标头、cookie、重定向和 JSON 响应的更多信息，请查看测试指南的[可用的断言](testing.md#available-assertions)部分。如果您想检查重定向到的页面，请查看[跟随重定向](testing.md#following-redirects)。
