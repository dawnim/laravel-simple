# 请求

- [简介](#introduction)
- [访问请求](#accessing-the-request)
- [请求路径、主机和方法](#request-path-host-and-method)
- [请求标头](#request-headers)
- [内容协商](#content-negotiation)
- [Cookie](#cookies)
- [输入](#input)
    - [检索输入](#retrieving-input)
    - [查询字符串输入](#query-string-input)
    - [原始主体和 JSON](#the-raw-body-and-json)
    - [上次提交的输入](#old-input)
- [文件](#files)
    - [检索上传的文件](#retrieving-uploaded-files)
    - [文件名、类型和扩展名](#file-names-types-and-extensions)
    - [保留上传的文件](#keeping-uploaded-files)
- [带类型且已验证的输入](#typed-validated-input)
- [中间件输入](#input-in-middleware)
    - [转换输入](#transforming-input)

<a name="introduction"></a>
## 简介

Laravel 的`web.Request`提供当前 HTTP 请求的信息，包括 URL、请求头、Cookie，以及客户端提交的字段和文件。例如，注册表单的处理函数可读取用户填写的姓名和邮箱，API 端点可读取客户端发送的 JSON。

对于大多数表单和 API 端点，您不需要一次读取一个字段。相反，您可以将期望的输入描述为结构体，Laravel 会填充该结构体并为您验证输入。

<a name="accessing-the-request"></a>
## 访问请求

每个[处理函数](handlers.md)和[中间件](middleware.md)接收当前请求作为其第一个参数，因此您可以从`r`读取标头、cookie、路由参数和输入：

```go
package users

import (
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id := r.PathValue("user")
	agent := r.Header.Get("User-Agent")

	// ...
	return web.Text(id + " (" + agent + ")")
}
```

Laravel 在处理函数运行之前读取请求的正文，因此 JSON 和表单输入可供使用。 `web.Request`嵌入了Go的`*http.Request`，因此你从`net/http`中知道的字段和方法保留了它们通常的名称，例如`r.Method`，`r.URL`，`r.Header`和`r.PathValue`。如果图书馆接受标准请求，您可以通过`r.Request`。

请求也是`context.Context`。当您运行查询、调用缓存或调用您自己的采用`ctx`的函数时，请传递`r`本身。

<a name="request-path-host-and-method"></a>
## 请求路径、主机和方法

您的处理函数通常需要知道请求发送到何处。例如，您可以根据请求的路径在导航中突出显示当前页面，或者从其完整 URL 构建链接。 path 和 method 是标准请求的字段，请求提供了几种读取其 URL 和主机的方法：

```go
import "net/http"

r.URL.Path     // "/users/1"
r.FullURL()    // "https://example.com/users/1?tab=posts"
r.Root()       // "https://example.com"
r.Host         // "example.com", with the port when the URL has one
r.Hostname()   // "example.com", without the port
r.IsSecure()   // Whether it was made over HTTPS
r.IP()         // The client's IP address, such as "203.0.113.5"
r.IPNetwork()  // The IPv4 address or IPv6 network, such as "2001:db8::/64"

if r.Method == http.MethodPost {
	// ...
}
```

要检查路径是否与模式匹配，请使用`r.Is`。 `*`匹配路径的任何部分，因此`admin/*`匹配`/admin/users`和`/admin/users/1`。如果传递多个模式，当路径与其中任何一个匹配时，`r.Is`返回`true`：

```go
if r.Is("admin/*") {
	// ...
}
```

如果您的应用程序在负载均衡器后面运行，则`r.IP`、`r.Host`和`r.IsSecure`描述负载均衡器对您的应用程序的请求，而不是客户端的原始请求。一旦您[信任负载均衡器作为代理](middleware.md#trusting-proxies)，他们就会描述客户的要求。

有时您需要使用不同的查询字符串链接到当前页面，例如对列表进行排序或在页面之间移动。使用`r.FullURLWithQuery`添加或替换查询参数，使用`r.FullURLWithoutQuery`删除查询参数。例如`https://example.com/users?page=2`：

```go
import "net/url"

r.FullURLWithQuery(url.Values{"sort": {"name"}}) // "https://example.com/users?page=2&sort=name"
r.FullURLWithoutQuery("page")                    // "https://example.com/users"
```

要读取路由参数，例如`/users/{user}`中的`{user}`，请使用`r.PathValue`或`r.PathInt`。要了解有关路由参数的更多信息，或检查哪条路由与`r.RouteIs`的请求匹配，请查看路由指南的[路由参数](routing.md#route-parameters)和[访问当前路由](routing.md#accessing-the-current-route)部分。

<a name="request-headers"></a>
## 请求标头

要读取客户端发送的标头，例如发出请求的浏览器的`User-Agent`，请使用标准`r.Header.Get`。当客户端没有发送 header 时，返回`""`。如果您的API使用令牌对客户端进行身份验证，`r.BearerToken`会从`Authorization: Bearer`标头中读取令牌，并且当没有令牌时也会返回`""`：

```go
agent := r.Header.Get("User-Agent")

token := r.BearerToken()
```

有时，您需要客户端发送的每个标头，例如在设置集成时记录 Webhook 提供商向您发送的内容。 `r.Header`是标准的`http.Header`，从每个标头的名称到其值的映射，因此您可以循环遍历它：

```go
import "log/slog"

for name, values := range r.Header {
	slog.InfoContext(r, "Webhook header.", "header", name, "values", values)
}
```

客户端可以为一个标头名称发送多个值，例如多次发送的`Accept`标头。 `r.Header.Get`仅返回第一个值。要阅读所有内容，请使用`r.Header.Values`：

```go
for _, value := range r.Header.Values("Accept") {
	// ...
}
```

<a name="content-negotiation"></a>
## 内容协商

有时，一个 URL 可以服务多种客户端，例如需要 HTML 页面的浏览器和需要 JSON 的脚本。每个客户端在其`Accept`标头中列出了它可以处理的响应类型，并且请求提供了一些读取该列表的方法。

要检查客户端是否完全接受某种类型，请使用`r.Accepts`。例如，在提供报告的 CSV 导出之前，您可以检查客户端是否可以接收 CSV：

```go
if r.Accepts("text/csv") {
	// Offer the CSV export...
}
```

要按客户端偏好选择响应格式，请将支持的类型传给`r.Prefers`。它按客户端`Accept`请求头中的顺序和质量权重选择类型；若客户端不接受任何可用类型，则返回`""`。请求没有`Accept`头时，优先选择你列出的第一种类型。例如，下面的处理函数向请求 Markdown 的 AI 客户端返回 Markdown 文档，向浏览器返回 HTML：

```go
package docs

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	markdown := "# Installation\n\nRun `laravel new example-app`."

	if r.Prefers("text/html", "text/markdown") == "text/markdown" {
		return web.Text(markdown).WithHeader("Content-Type", "text/markdown")
	}

	return web.View("docs.page", map[string]any{"markdown": markdown})
}
```

如果只需要知道是否用JSON应答，则使用`r.ExpectsJSON`。对于对`routes/api.go`中的路由的每个请求，即使`curl`等 API 客户端未发送`Accept`标头，并且对于任何`Accept`标头更喜欢 JSON 的请求，它都会返回`true`。 Laravel 在决定是否将错误渲染为 JSON 时会进行相同的检查，因此请使用`ExpectsJSON`作为您在`routes/web.go`和`routes/api.go`中注册的处理函数。例如，此处理函数将帖子作为 JSON 返回给 API 客户端，并作为页面返回给其他所有人：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if r.ExpectsJSON() {
		return web.JSON(posts)
	}

	return web.View("posts.index", posts)
}
```

浏览器和一些前端库（包括 Inertia）可以在用户单击页面链接之前加载页面，因此页面会在用户单击链接时立即显示。这些请求带有`Sec-Purpose: prefetch`或`Purpose: prefetch`标头，`r.IsPrefetch`为其返回`true`。用户可能永远不会看到预取的页面，因此请跳过计算页面浏览量等副作用：

```go
if !r.IsPrefetch() {
	// Count the page view...
}
```

<a name="cookies"></a>
## Cookie

要读取cookie的值，例如用户选择的颜色主题，请使用`r.CookieValue`。当浏览器没有发送cookie时，它会返回`""`，因此您可以将其与`cmp.Or`配对作为默认值：

```go
theme := cmp.Or(r.CookieValue("theme"), "light")
```

要检查`*http.Cookie`本身或区分空 cookie 和丢失的 cookie，请使用`r.Cookie`，当浏览器未发送 cookie 时返回`http.ErrNoCookie`：

```go
if c, err := r.Cookie("theme"); err == nil {
	// ...
}
```

在`web`中间件组中的路由上，Laravel 会加密您的 cookie，因此`r.CookieValue`和`c.Value`保存解密的值。如果浏览器更改了cookie的值，`r.CookieValue`返回`""`，`r.Cookie`返回`http.ErrNoCookie`，就好像浏览器没有发送它一样。要了解有关设置和删除cookie的更多信息，请查看cookie指南的[发送cookies](cookies.md#sending-cookies)部分。

<a name="input"></a>
## 输入

<a name="retrieving-input"></a>
### 检索输入

请求的正文输入来自 JSON 对象、URL 编码表单或`multipart/form-data`正文。您可以通过为您期望的字段定义带有`json`标记的结构来读取正文输入，因此您的处理函数只能看到它所要求的内容，并且查询字符串参数不能渗透到表单或 JSON 正文中。当这些字段需要验证规则（例如最大长度）时，请使用[`r.Validate`](#typed-validated-input)。当不需要验证规则时，直接用`r.Bind`解码body：

```go
package users

import "go.laravel.com/web"

type newUser struct {
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	Roles     []string `json:"roles"`
	Subscribe bool     `json:"subscribe"`
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[newUser]()
	if err != nil {
		return web.Fail(err)
	}

	// Store the user...

	return web.RedirectRoute("users.index")
}
```

`r.Bind`按照字段要求的任何类型读取表单文本。例如，`age=42`填充`int`，选中复选框的`on`用`true`填充`bool`。嵌套表单字段填充嵌套结构和切片，因此`address[city]`填充`Address`结构的`City`字段，`items[0][sku]`填充`Items`切片中第一项的`SKU`。如果请求未发送字段，则结构体的字段将保持其零值。如果需要绑定到已经填充的结构体，请调用`r.BindInto(&input)`。

如果值不适合字段的类型，例如`age=abc`，`r.Bind`将返回[无效输入](errors.md#invalid-input)错误，该错误会使用诸如“年龄字段必须是整数”之类的消息来命名每个错误字段。按原样将错误传递给`web.Fail`，Laravel 将按照验证失败的方式进行响应：它将浏览器重定向回表单，并为其他客户端提供`422`响应。要更改消息或为字段指定更友好的名称，请改用[`r.Validate`](#typed-validated-input)。

Laravel 的默认中间件会修剪除密码之外的每个输入字符串中的空格，并将空字符串变成`nil`，因此用户留空的字段会被读取为缺失。他们对查询字符串和正文执行此操作。要了解有关关闭某个字段或免除某个字段的更多信息，请查看中间件指南的[自定义默认值](middleware.md#customizing-the-defaults)部分。

<a name="query-string-input"></a>
### 查询字符串输入

搜索或列表页面通常从查询字符串中读取其过滤器，例如`/products?status=archived&max_price=50`。将参数描述为带有`json`标签的结构体，并调用`r.Query`或`r.QueryInto`。它们只读取查询字符串，忽略请求的任何正文，并将文本解析为日期、数字、切片和其他类型的字段：

```go
package products

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type ProductFilters struct {
	Q        string     `json:"q"`
	Page     int        `json:"page"`
	Status   string     `json:"status"`
	MaxPrice *float64   `json:"max_price"`
	Since    *date.Date `json:"since"`
}

func (f *ProductFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.Status, rule.In("active", "archived")),
	)
}

func Index(r *web.Request) *web.Response {
	filters := ProductFilters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	// List the products...

	return web.Text(fmt.Sprintf("Page %d for %q", filters.Page, filters.Q))
}
```

`r.Query`和`r.QueryInto`对于可选字段来说比较宽松。当访问者提交空白搜索表单（`?q=&page=`）或打开过时的书签（`?status=deleted&page=abc&page=0`）时，Laravel 会删除错误参数并保留字段的零值（或其在`r.QueryInto`中的起始值，例如上面的`Page: 1`），而不是使页面失败。

当需要查询参数时（例如OAuth回调中的`code`和`state`），在`Rules()`中添加`rule.Required`。如果所需参数丢失、为空或无效，`r.Query`返回`400 Bad Request`错误包装`*web.InputError`：API客户端收到`400`个JSON响应，列出每个字段的错误，浏览器收到`400`个错误页面而不是重定向：

```go
type OAuthCallback struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

func (f *OAuthCallback) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.State, rule.Required),
	)
}

func Callback(r *web.Request) *web.Response {
	params, err := r.Query[OAuthCallback]()
	if err != nil {
		return web.Fail(err)
	}

	// Exchange params.Code and verify params.State...
	return web.Redirect("/")
}
```

<a name="the-raw-body-and-json"></a>
### 原始主体和 JSON

`r.Validate`和`r.Bind`仅读取命名字段，因此它们无法读取顶级为数组或单个值的JSON正文，例如`[{"sku": "A-1", "quantity": 2}]`。要将 JSON 正文直接解码为任何类型，请调用`r.JSON[T]()`，它会针对空或格式错误的 JSON 返回`400`错误，并让`r.Body`再次可读（使用`r.JSONInto(&dst)`解码为现有值）：

```go
package orders

import (
	"fmt"

	"go.laravel.com/web"
)

type item struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

func Import(r *web.Request) *web.Response {
	items, err := r.JSON[[]item]()
	if err != nil {
		return web.Fail(err)
	}

	// Import the items...

	return web.Text(fmt.Sprintf("Imported %d items", len(items)))
}
```

有时您需要客户端发送的确切字节，例如验证 Stripe 的 Webhook 上的签名。 Laravel 在处理函数运行之前读取表单或 JSON 主体，但将主体的字节保留在适当的位置，因此您可以像在任何 Go 程序中一样读取`r.Body`。在 Laravel 修剪任何空白之前，它会准确地保存客户端发送的正文。对于 JSON 正文，即 JSON 文本，例如`{"name":"  Taylor  "}`。对于 URL 编码表单，它是编码文本，例如`name=++Taylor++`。对于`multipart/form-data`主体，`r.Body`是空的，因为 Laravel 在读取主体时将上传的文件保存到磁盘，而不是将主体保留在内存中：

```go
import "io"

payload, err := io.ReadAll(r.Body)
if err != nil {
	return web.Fail(err)
}

signature := r.Header.Get("Stripe-Signature")

// Verify the signature against the payload...
```

<a name="old-input"></a>
### 上次提交的输入

当表单验证失败时，Laravel 会将表单的输入闪烁到[会话](session.md#flash-data)，这样您就可以用用户输入的内容重新填写表单。您的视图通常会用`old`读取这个旧输入。要了解更多信息，请查看模板指南的[验证错误和旧输入](templates.md#validation-errors-and-old-input)部分。

如果您想在处理函数中读取旧输入，请使用会话的`OldInput`方法。它返回字段的值以及旧输入是否具有该字段：

```go
email, ok := r.Session().OldInput("email")
```

要自己刷新输入，例如在您自己的检查失败后，请使用请求的输入重定向回来。 Laravel 从不保留旧输入中的`password`、`password_confirmation`和`current_password`字段：

```go
return web.Back().WithInput()
```

> [!NOTE]
> 如果您的应用程序使用[Inertia](inertia.md)，则不需要旧的输入。Inertia表单将用户的输入保留在浏览器中。

<a name="files"></a>
## 文件

<a name="retrieving-uploaded-files"></a>
### 检索上传的文件

当用户上传头像或将照片附加到帖子时，文件到达`multipart/form-data`正文，因此表单需要`enctype="multipart/form-data"`。将每个上传声明为输入结构上的`*web.Upload`字段（对于多文件输入，例如`<input type="file" name="photos[]" multiple>`为`[]*web.Upload`），并使用`r.Validate`或`r.Bind`读取它。当用户没有选择文件时，`*web.Upload`字段为`nil`：

```go
package avatars

import "go.laravel.com/web"

type UpdateAvatar struct {
	Avatar *web.Upload   `json:"avatar"`
	Photos []*web.Upload `json:"photos"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[UpdateAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Avatar != nil {
		// ...
	}

	for _, photo := range form.Photos {
		// ...
	}

	return web.Back()
}
```

要在使用前检查文件的类型和大小，请在`Rules()`中添加文件规则并调用`r.Validate`。要了解更多信息，请查看验证指南的[验证文件](validation.md#files)部分。

默认情况下，上传的表单最大可为 16 MiB，并且最多可上传 20 个文件。如果某个路由接受较大的文件，请用`Limits`提高其限制，例如`.Limits(web.Limits{Uploads: 100 << 20})`为 100 MiB。要允许更多文件，请设置`SERVER_MAX_FILE_UPLOADS`环境变量。超过任一限制的表单在处理函数运行之前都会收到`413`响应。要了解更多信息，请查看路由指南的[请求限制](routing.md#request-limits)部分。

<a name="file-names-types-and-extensions"></a>
### 文件名、类型和扩展名

`*web.Upload`告诉您用户上传的文件，例如其大小和类型：

```go
avatar.Name          // "Taylor's photo.PNG"
avatar.Size          // In bytes
avatar.ContentType() // "image/png"
avatar.Extension()   // "png"
```

Laravel 通过读取文件自己的字节来确定`ContentType`和`Extension`，而不是通过信任用户给它的名称。因此决定接受`ContentType`中的什么。当 Laravel 无法识别文件类型时，`ContentType`返回`application/octet-stream`，`Extension`返回`""`。

> [!WARNING]
> `Name`是用户浏览器发送的名称，删除了任何目录。永远不要相信它来决定文件是什么，也永远不要将它用作路径。

有时您需要自己读取上传文件的内容，例如导入 CSV 文件中的联系人。 Laravel 将每次上传保存到临时文件，然后`Open`打开该文件进行读取。例如，此处理函数一次读取上传的 CSV 文件一行，因此即使是大文件也不会一次全部位于内存中，并将每一行添加到`contacts`表中：

```go
package contacts

import (
	"encoding/csv"
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Import(r *web.Request) *web.Response {
	var form struct {
		Contacts *web.Upload `json:"contacts"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.Contacts == nil {
		return web.Abortf(http.StatusUnprocessableEntity, "Choose a CSV file to import.")
	}

	file, err := form.Contacts.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	rows := csv.NewReader(file)
	rows.FieldsPerRecord = 2

	for {
		row, err := rows.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return web.Abortf(
				http.StatusUnprocessableEntity,
				"Each row needs a name and an email address.",
			)
		}

		contact := db.Values{"name": row[0], "email": row[1]}
		if err := db.Table("contacts").Insert(r, contact); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
```

如果库本身读取文件，例如需要文件名的图像处理器，则传递`Path`，这将返回临时文件所在的位置：

```go
path := upload.Path()
```

<a name="keeping-uploaded-files"></a>
### 保留上传的文件

Laravel 将每次上传保存在临时文件中，并在发送响应后将其删除。要保留上传内容，请在处理函数返回之前将其存储在您的[存储磁盘](filesystem.md)和`Store`之一上。传递请求、磁盘和存储文件的目录，Laravel 为文件提供一个唯一的、随机生成的名称和正确的扩展名：

```go
import "go.laravel.com/storage"

path, err := avatar.Store(r, storage.Use("public"), "avatars")
```

`Store`返回文件在磁盘上的路径，您可以将其保存在数据库中以便以后再次查找该文件。

如果您想自己选择文件名，请使用`StoreAs`并在目录后面传递名称：

```go
path, err := avatar.StoreAs(r, storage.Use("public"), "avatars", "profile.png")
```

要了解有关存储上传的更多信息，例如首先验证上传，请查看文件存储指南的[文件上传](filesystem.md#file-uploads)部分。

<a name="typed-validated-input"></a>
## 带类型且已验证的输入

要将表单的输入作为您自己的类型接收，请使用`json`标记描述结构中的字段，为该结构提供`Rules`方法，并在处理函数中调用`r.Validate`。例如，此处理函数接收新用户的姓名和电子邮件地址：

```go
package users

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type NewUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

func Store(r *web.Request) *web.Response {
	user, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	// Store the user...

	return web.RedirectRoute("users.index")
}
```

当输入通过其规则时，`Validate`填充结构并且您的处理函数继续。否则，将错误原样传递给`web.Fail`。 Laravel 将浏览器重定向回包含错误和用户键入的输入的表单，并向 API 客户端提供列出错误的`422` JSON 响应。要了解有关您可能使用的规则的更多信息，请查看[验证指南](validation.md)。

<a name="input-in-middleware"></a>
## 中间件输入

[中间件](middleware.md)也接收请求，并以与处理函数相同的方法读取输入。对`r.Bind`或`r.Validate`的第一次调用会读取正文，因此路由中间件会像处理函数一样查看表单或 JSON 正文的字段。例如，此中间件记录每次登录尝试的电子邮件地址：

```go
package auth

import (
	"log/slog"

	"go.laravel.com/web"
)

type LogLoginAttempts struct{}

func (LogLoginAttempts) Handle(r *web.Request, next web.Next) *web.Response {
	var form struct {
		Email string `json:"email"`
	}
	if err := r.BindInto(&form); err == nil && form.Email != "" {
		slog.InfoContext(r, "Login attempt.", "email", form.Email)
	}

	return next(r)
}
```

仅在附加到路由或组的中间件中读取正文输入。 [全局中间件](middleware.md#global-middleware)在 Laravel 应用路由的[请求限制](routing.md#request-limits)之前运行，因此读取那里的正文输入将使每个路由保持默认限制。要规范全局中间件中的输入而不强制加载主体，请使用[`r.Transform`](#transforming-input)。

<a name="transforming-input"></a>
### 转换输入

有时，中间件应该在每次读取每个路由时更改字段，而不强制加载正文。为此，请使用`r.Transform`。 Laravel 使用每个值的“点”符号键和值调用您的函数，并使用您的函数返回的值。它在请求到目前为止的输入上运行您的函数，并在请求读取它们后再次在正文的字段上运行您的函数。 Laravel 自己的`TrimStrings`和`ConvertEmptyStrings`中间件就是这样工作的。例如，该中间件将`email`字段小写：

```go
package input

import (
	"strings"

	"go.laravel.com/web"
)

type LowercaseEmails struct{}

func (LowercaseEmails) Handle(r *web.Request, next web.Next) *web.Response {
	r.Transform(func(key string, value any) any {
		if email, ok := value.(string); ok && key == "email" {
			return strings.ToLower(email)
		}

		return value
	})

	return next(r)
}
```

如果您只需要对输入结构体中的特定字段进行小写或大写，您可以直接用`transform:"lowercase"`或`transform:"uppercase"`标记这些字段，而不用编写中间件。要了解更多信息，请查看验证指南的[转换输入字段](validation.md#transforming-input-fields)部分。
