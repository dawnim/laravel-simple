# 视图

- [简介](#introduction)
- [创建和渲染视图](#creating-and-rendering-views)
    - [嵌套视图目录](#nested-view-directories)
    - [判断视图是否存在](#determining-if-a-view-exists)
    - [将视图渲染为字符串](#rendering-a-view-to-a-string)
- [将数据传递给视图](#passing-data-to-views)
    - [与所有视图共享数据](#sharing-data-with-all-views)
    - [传递标记](#passing-markup)
- [渲染片段](#rendering-fragments)
- [重新加载和部署视图](#reloading-and-deploying-views)
- [来自包的视图](#views-from-packages)
- [测试视图](#testing-views)

<a name="introduction"></a>
## 简介

从路由处理函数中将整个 HTML 文档作为字符串返回是不切实际的。视图将您的 HTML 分成`resources/views`下的专用文件，让您的处理函数专注于加载页面所需的数据。

Laravel 的视图是用 Go 的[`html/template`](https://pkg.go.dev/html/template)编写的[模板](templates.md)，它会转义出现位置的每个值，例如 HTML 文本、属性或 URL。例如`resources/views/greeting.html`中的一个简单的问候语视图如下所示：

```html
<!-- resources/views/greeting.html -->

<html>
    <body>
        <h1>Hello, {{.}}</h1>
    </body>
</html>
```

新的 Laravel 应用程序的大部分 UI 都是使用[Inertia](inertia.md)和 React 构建的，这最适合交互式 Web 应用程序。每当您需要服务器呈现的 HTML 页面（包括使用诸如[HTMX](https://htmx.org)之类的工具）以及 Inertia 的[根视图](inertia.md#the-root-view)和 HTML [电子邮件](mail.md)时，视图仍然很有用。

> [!NOTE]
> 正在寻找有关模板语法的详细信息，例如循环、布局和帮助程序？查看[模板指南](templates.md)。

<a name="creating-and-rendering-views"></a>
## 创建和渲染视图

要创建视图，请将扩展名为`.html`的文件放入`resources/views`中，然后从带有`web.View`的处理函数返回它：

```go
package greetings

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	return web.View("greeting", "James")
}
```

第一个参数是视图的名称（其在`resources/views`内的路径，不带`.html`扩展名），第二个参数是要传递给视图的数据，视图将其读取为`.`。对于不需要数据的视图，传递`nil`，如`web.View("about", nil)`。

该视图在处理函数返回后立即呈现。如果视图不存在，或者读取其数据没有的字段，Laravel 会返回`500`错误。在[调试模式](errors.md#debug-mode)中，错误页面命名了失败的视图和行。

对于不需要自己的处理逻辑或数据的静态页面，直接将其注册到`routes/web.go`和[`route.View("/about", "about", nil)`](routing.md#view-and-inertia-routes)中。

<a name="nested-view-directories"></a>
### 嵌套视图目录

视图可以组织到`resources/views`下的子目录中。使用“点”表示法来引用嵌套视图，因此`resources/views/admin/profile.html`渲染为`admin.profile`：

```go
return web.View("admin.profile", user)
```

视图包括使用相同点符号的其他嵌套视图，例如`{{template "admin.sidebar" .}}`。因为点代表目录，所以不要将它们放在文件名中。

<a name="determining-if-a-view-exists"></a>
### 判断视图是否存在

有时，页面对某些记录有自己的视图，而对其余记录有共享视图，例如带有一些计划的自定义布局的定价页面。要在渲染视图之前检查视图是否存在，请使用请求和视图名称调用`view.Exists`。它会检查您的应用程序的视图和[包](#views-from-packages)注册的视图：

```go
name := "plans." + plan.Slug
if !view.Exists(r, name) {
	name = "plans.default"
}

return web.View(name, plan)
```

<a name="rendering-a-view-to-a-string"></a>
### 将视图渲染为字符串

有时您需要视图呈现的 HTML 而不是 HTTP 响应，例如将生成的报告保存到[文件存储](filesystem.md)时。使用请求、视图名称及其数据调用`view.Render`，它会以字节形式返回 HTML：

```go
package reports

import (
	"go.laravel.com/storage"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

type Summary struct {
	Month  string
	Orders int
}

func Store(r *web.Request) *web.Response {
	html, err := view.Render(r, "reports.summary", Summary{Month: "October", Orders: 42})
	if err != nil {
		return web.Fail(err)
	}

	if err := storage.From(r).Put(r, "reports/october.html", html); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/reports")
}
```

在[任务](queues.md)或[命令](console.md)中，传递它收到的`ctx`而不是`r`。如果没有请求，视图仍然可以与`route`建立链接并读取`config`，但是读取请求的帮助器（例如`csrfField`、`auth`和`head`）将渲染失败。

> [!WARNING]
> 站点布局通常会调用`head`，因此继承该布局的视图无法在队列任务或命令中渲染。请为这些视图单独定义简单的布局，且不要调用依赖 HTTP 请求的辅助函数。

<a name="passing-data-to-views"></a>
## 将数据传递给视图

视图从处理函数接收一个值。大多数页面显示多个内容，例如标题和用户列表，因此传递一个结构，它的每个字段都成为视图按名称读取的值。例如，此处理函数加载用户并将它们与标题一起传递到视图，因此下面的视图可以循环`.Users`并渲染`{{.Title}}`：

```go
package users

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type IndexPage struct {
	Title string
	Users []models.User
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("users.index", IndexPage{Title: "Users", Users: users})
}
```

```html
<!-- resources/views/users/index.html -->

<h1>{{.Title}}</h1>

<ul>
    {{range .Users}}
        <li>{{.Name}}</li>
    {{end}}
</ul>
```

视图只能读取导出的字段和方法，因此请使用大写字母命名它们。当多个处理函数呈现同一视图时，定义结构体特别有用，因为编译器会检查每个处理函数是否提供正确的字段。您也可以传递`map[string]any`，但是拼写错误的键不会呈现任何内容，而不是失败。

<a name="sharing-data-with-all-views"></a>
### 与所有视图共享数据

当应用程序中的每个视图都需要相同的值（例如您的支持电子邮件地址）时，请使用`config`帮助程序从[配置](configuration.md)中读取它，而不是从每个处理函数中传递它：

```html
<a href="mailto:{{config.Mail.FromAddress}}">Contact support</a>
```

对于您的配置不包含的值，请添加一个函数，将其返回到`bootstrap/app.go`中的`ViewFuncs`选项。要了解如何操作，请查看模板指南的[自定义函数](templates.md#functions-of-your-own)部分。

对于每个请求都不同的数据，例如用户所在的团队，请在[中间件](middleware.md)内调用`view.Share`。 `view.Share`返回带有该值的请求副本，因此将该副本传递给`next`。只有在该请求期间呈现的视图才会收到共享值：

```go
package teams

import (
	"go.laravel.com/model"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/models"
)

func ShareCurrent(r *web.Request, next web.Next) *web.Response {
	id, ok := r.Session().Value[int64]("team_id")
	if !ok {
		return next(r)
	}

	team, err := model.Find[models.Team](r, id)
	if err != nil {
		return web.Fail(err)
	}

	return next(view.Share(r, "team", team))
}
```

将`ShareCurrent`添加到`bootstrap/app.go`中的`web`中间件组和`m.Web.Append(web.MiddlewareFunc(teams.ShareCurrent))`中。请求呈现的每个视图（包括您的布局）都可以使用`shared`读取团队，当请求不共享该名称时，它不会返回任何内容：

```html
{{with shared "team"}}<span>{{.Name}}</span>{{end}}
```

当两个中间件共享同名的值时，视图会从更靠近处理函数的中间件接收该值。您不需要共享登录用户，因为`{{user}}`会在任何视图中返回它，或者对于访客什么也不返回。

<a name="passing-markup"></a>
### 传递标记

由于视图会转义它们输出的每个字符串，因此处理函数中内置的原始 HTML 将显示为文字文本。当您想要渲染可信的 HTML 标记时，例如从 Markdown 转换的帖子正文，请将其作为`template.HTML`传递到视图。这里，`renderMarkdown`是你自己的函数，用你选择的库转换Markdown：

```go
package posts

import (
	"html/template"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ShowPage struct {
	Post models.Post
	Body template.HTML
}

func Show(r *web.Request) *web.Response {
	post, err := model.Find[models.Post](r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}

	return web.View("posts.show", ShowPage{Post: post, Body: template.HTML(renderMarkdown(post.Body))})
}
```

然后视图输出`{{.Body}}`作为标记。

> [!WARNING]
> 切勿在未先转义或清理的情况下将不受信任的用户输入转换为`template.HTML`。未转义的 HTML 按书面形式呈现，并且可能允许跨站点脚本 (XSS) 攻击。

<a name="rendering-fragments"></a>
## 渲染片段

有时，一个请求只需要页面的一个部分，例如提交后[HTMX](https://htmx.org)交换到位的表单。不要在第二个视图中复制标记，而是从现有视图中渲染单个命名块。例如，该视图将其形式定义为`form`块：

```html
<!-- resources/views/posts/create.html -->

{{template "layout" .}}

{{define "content"}}{{template "form" .}}{{end}}

{{define "form"}}
<form method="POST" action="/posts" hx-post="/posts" hx-swap="outerHTML">
    {{csrfField}}
    <input name="title" value="{{old "title" .}}">
    {{with error "title"}}<p class="error">{{.}}</p>{{end}}
</form>
{{end}}
```

在响应上调用`Fragment`以仅渲染`form`块，而不渲染布局或页面的其余部分：

```go
return web.View("posts.create", "").Fragment("form")
```

如果单个处理函数同时提供完整页面加载和部分更新，则仅当请求请求页面的一部分时才调用`Fragment`。 htmx 会在每个请求中发送一个`HX-Request`标头：

```go
res := web.View("posts.create", "")
if r.Header.Get("HX-Request") != "" {
	res = res.Fragment("form")
}

return res
```

现在正常访问`/posts/create`会渲染整个页面，而htmx只接收`form`块。

当 htmx 交换到位的表单失败[数据验证](validation.md)时，将表单及其错误发送回来，而不是重定向。用`errors.AsType`捕获验证错误，并用`WithErrors`将其传递给视图，以便视图的`error`和`errors`助手显示它：

```go
package posts

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StorePost struct {
	Title string `json:"title"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		invalid, ok := errors.AsType[*web.InputError](err)
		if !ok {
			return web.Fail(err)
		}

		return web.View("posts.create", form.Title).
			Fragment("form").
			WithErrors(invalid).
			WithStatus(http.StatusUnprocessableEntity)
	}

	// Store the post...

	return web.Redirect("/posts")
}
```

由于处理函数不会重定向，Laravel 不会闪烁旧的输入。将用户键入的内容自己传递给视图，就像此处理函数对`form.Title`所做的那样，视图将其提供给`old`作为默认值。默认情况下，htmx 不会交换`422`响应，因此[将其配置为](https://htmx.org/docs/#response-handling)。

<a name="reloading-and-deploying-views"></a>
## 重新加载和部署视图

在[调试模式](configuration.md#debug-mode)中，Laravel 从磁盘上的`resources/views`读取您的视图，并在其中一个更改时再次读取它们，因此您的编辑内容无需重新启动应用程序即可显示。当`npm run dev`运行时，保存视图也会在浏览器中重新加载页面。

在调试模式之外，Laravel 使用编译到应用程序二进制文件中的视图。新的应用程序将`resources/views`目录嵌入到`resources/resources.go`中，并将其作为`bootstrap/app.go`中的`Views`选项传递给Laravel，因此您的服务器不需要`resources/views`的副本。 Laravel 在应用程序启动时解析每个视图，因此具有语法错误的视图会停止应用程序，并显示命名文件的错误。

<a name="views-from-packages"></a>
## 来自包的视图

提供页面或电子邮件的[包](packages.md)通过将其嵌入到其模块中来发布自己的视图，然后在其`Register`方法中使用`app.Views`将它们注册到命名空间下：

```go
//go:embed views
var views embed.FS

func (q *Quotes) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(views, "views")
	if err != nil {
		return err
	}
	app.Views("inspire", files)

	return nil
}
```

包视图以`namespace::`前缀引用，因此`inspire::quote`解析为包的`views/quote.html`。 Laravel 自己的[邮件组件](mail.md#mail-components)位于`mail`命名空间中。

要覆盖应用程序中包的视图，请将自定义视图放置在`resources/views/vendor/inspire/quote.html`处，Laravel 在回退到包的副本之前会检查该视图。要从包的副本开始，请使用命名空间和视图名称运行`vendor:publish`，然后编辑它写入的文件：

```shell
laravel vendor:publish inspire quote
```

<a name="testing-views"></a>
## 测试视图

在你的[HTTP 测试](testing.md)中，你可以断言渲染哪个视图的响应并检查传递给它的数据：

```go
package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheUsersPageListsUsers(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Name = "Taylor" })

	client.Get("/users").
		AssertOK().
		AssertViewIs("users.index").
		AssertViewHas("Users.0.Name", "Taylor").
		AssertViewWhere("Users", func(users []models.User) bool { return len(users) == 1 })
}
```

`AssertViewHas`、`AssertViewMissing`、`AssertViewPresent`和`AssertViewWhere`采用由点分隔的结构字段、映射键和列表索引的路径，并检查直接传递到`web.View`的数据（不是中间件的数据[共享](#sharing-data-with-all-views)）。要对渲染的 HTML 输出本身进行断言，请使用`AssertSee`，它匹配文本，无论视图是否转义它，因此`AssertSee("Tom & Jerry")`匹配`Tom &amp; Jerry`。

要一次检查整个页面，请传递`AssertRenders`视图名称和您期望的数据。 Laravel 使用响应的请求和会话呈现该视图，并比较 HTML，显示两者的不同之处：

```go
client.Get("/greeting").AssertOK().AssertRenders("greeting", "James")
```
