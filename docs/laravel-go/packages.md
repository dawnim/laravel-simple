# 扩展包开发

- [简介](#introduction)
- [创建包](#creating-a-package)
- [Register 方法](#the-register-method)
    - [包可以添加什么](#what-a-package-can-add)
    - [注册其他扩展包](#registering-additional-packages)
    - [自定义注册构建器](#custom-registrar-builders)
- [安装包](#installing-a-package)
    - [添加模块](#adding-the-module)
    - [列出包](#listing-the-package)
- [配置](#configuration)
- [服务](#services)
- [路由](#routes)
- [中间件](#middleware)
- [视图](#views)
- [资源](#assets)
    - [使用Vite构建资源](#building-assets-with-vite)
- [数据库迁移](#migrations)
    - [数据填充器](#seeders)
- [命令和计划任务](#commands)
- [功能标志](#feature-flags)
- [错误](#errors)
- [日志](#logging)
- [启动时检查](#checks-at-startup)
- [测试包](#testing-packages)

<a name="introduction"></a>
## 简介

扩展包是为 Laravel 添加可复用功能的主要方式。它既可以只提供一个支付服务客户端，也可以是一套自带路由、视图和数据库表的完整后台管理面板。

通用Go模块，例如支付提供商的SDK，可以在任何Go程序中工作，并且您可以像往常一样用`go get`添加它们。 Laravel 包走得更远。 Laravel 包是一个普通的 Go 模块，其类型实现`laravel.Package`，并且通过该类型的[`Register`方法](#the-register-method)，包将设置、服务、路由、视图、资源和迁移添加到安装它的每个应用程序。

为了说明每个部分，我们将构建`github.com/example/inspire`，一个包，它通过自己的设置、服务、路由、中间件、视图和样式表提供鼓舞人心的报价。

<a name="creating-a-package"></a>
## 创建包

为您的包创建一个模块，然后将 Laravel 添加到其中：

```shell
go mod init github.com/example/inspire
go get go.laravel.com
```

<a name="the-register-method"></a>
## Register 方法

包是具有`Register`方法且采用`*laravel.Registrar`的任何类型。该方法是您的包添加到应用程序的所有内容的入口点。 quotes 包将其引号保持为`Quotes`类型，其`New`函数返回应用程序安装的值：

```go
// Package inspire serves inspiring quotes in a Laravel application.
package inspire

import (
	"math/rand/v2"

	laravel "go.laravel.com"
)

// Quotes are inspiring quotes. Install them with laravel.Options.Packages.
type Quotes struct {
	all []string
}

// New returns the package.
func New() *Quotes {
	return &Quotes{}
}

// Register installs the package in an application.
func (q *Quotes) Register(app *laravel.Registrar) error {
	// Read settings, then add routes, middleware, views, commands, and more...

	return nil
}

// Random returns one of the quotes.
func (q *Quotes) Random() string {
	return q.all[rand.IntN(len(q.all))]
}
```

Laravel 在应用程序启动时、在服务请求或运行命令之前调用每个已安装包的`Register`方法。您的包在`Register`顶部读取其[设置](#configuration)，因此它可以使用它们来决定添加什么。返回错误会阻止应用程序启动，从而让您的包在部署时[遇到不好的设置](#checks-at-startup)。

<a name="what-a-package-can-add"></a>
### 包可以添加什么

在`Register`内，`*laravel.Registrar`对于应用程序在`bootstrap/app.go`中设置的每个选项都有一个方法：

| 方法 | 添加 | 对应`laravel.Options` |
| --- | --- | --- |
| `Env()`, `Config()` | 没有什么。它们返回读取[你的设置](#configuration)的环境以及应用程序的最终配置。 | `Env`, `Config` |
| `Packages` | 随扩展包一起安装的[其他扩展包](#registering-additional-packages) | `Packages` |
| `Services` | 包的[服务](#services)，它的任务和应用程序的处理函数通过上下文找到它 | `Services` |
| `Web`, `API`, `Bare` | [路由](#routes)在web或API组中，或没有前缀或组中间件的裸路由 | `Routes.Web`, `Routes.API`, `Routes.Bare` |
| `Channels` | 谁可以订阅该套餐的[广播频道](#routes) | `Routes.Channels` |
| `Middleware` | 全球、网络和 API [中间件](#middleware) | `Middleware` |
| `Views`, `ViewFuncs` | [查看](#views)命名空间，[功能](templates.md#functions-of-your-own)每个视图都可以调用 | `Views`, `ViewFuncs` |
| `Assets` | 嵌入[资源](#assets)服务于`/vendor/<namespace>/` | 无 |
| `Migrations`, `Seeders` | `migrate`运行的[数据库迁移](#migrations)，`db:seed`运行的[数据填充器](#seeders) | `Migrations`, `Seeders` |
| `Commands` | [控制台命令](#commands) | `Commands` |
| `Jobs`, `Workflows`, `Schedule` | [队列任务和计划任务](#commands)、耐用[持久化工作流](workflows.md) | `Jobs`, `Workflows`, `Schedule` |
| `Listeners` | [事件监听器](events.md#listeners-from-packages) | `Listeners` |
| `Ticks` | [周期性任务](tasks.md#ticks)在每个服务器进程内重复 | `Ticks` |
| `Features` | [功能标志](#feature-flags) | `Features` |
| `Errors` | 自定义[错误](#errors)报告和渲染 | `Errors` |
| `LogHandler` | 查看每条记录的[日志处理函数](#logging) | `LogHandler` |
| `CacheStore`, `SessionStore`, `FeatureStore`, `WorkflowStore` | 应用程序按名称选择的自定义存储，例如[缓存存储](cache.md#cache-stores-of-your-own)或[会话存储](session.md#session-stores-of-your-own) | `CacheStores`, `SessionStores`, `FeatureStore`, `WorkflowStore` |
| `Mailer`, `QueueConnection`, `NotificationChannels`, `SlackActions` | [邮寄者](mail.md#writing-a-transport)、[队列连接](queues.md#writing-a-driver)、[通知渠道](notifications.md#package-channels)、[Slack动作](slack.md#writing-actions) | `Mailers`, `QueueConnections`, `NotificationChannels`, `SlackActions` |
| `SearchEngine` | `SEARCH_ENGINE`选择的[搜索引擎](search.md#custom-engines) | `SearchEngines` |

当你的包添加一个存储后端时，给它一个自己的名称，例如`vault`。然后应用程序使用与选择 Laravel 存储后端之一相同的设置来选择它，例如`CACHE_STORE=vault`。

<a name="registering-additional-packages"></a>
### 注册其他扩展包

大型扩展包可以按功能拆分，并向应用提供一个统一的安装入口。例如，监控扩展可以将健康检查和可用性追踪拆分为两个子包。在父包的 `Register` 方法中调用 `app.Packages` 即可注册这些子包。

```go
package monitoring

import (
	laravel "go.laravel.com"

	"github.com/example/monitoring/health"
	"github.com/example/monitoring/uptime"
)

type Monitoring struct{}

func New() *Monitoring {
	return &Monitoring{}
}

func (m *Monitoring) Register(app *laravel.Registrar) error {
	app.Packages(health.New(), uptime.New())

	return nil
}
```

使用方只需在 `bootstrap/app.go` 中列出 `monitoring.New()`。Laravel 在父包注册后按声明顺序调用各子包的 `Register` 方法，启动错误会指明出错的子包。子包也可以注册其他扩展包。每种扩展包类型最多运行一次，多个扩展包共用同一个子包，或应用已在 `Options.Packages` 中列出该包时，Laravel 会跳过重复项。

<a name="custom-registrar-builders"></a>
### 自定义注册构建器

有时需要让其他扩展包或应用在启动期间扩展你的包。例如，健康检查包可以让应用和其他扩展包注册自己的检查项，就像 Laravel 允许通过 `app.Web` 添加路由、通过 `app.Commands` 添加命令一样。

在 `Register` 或 `Options.Register` 中调用 `laravel.Builder[T](app)` 会返回可修改的 `*T`，首次调用时通过 `new(T)` 分配实例。可以在包的 `From` 函数旁添加一个调用 `laravel.Builder` 的辅助函数，简化注册操作。

```go
package health

import (
	"context"

	laravel "go.laravel.com"
)

type Check struct {
	Name string
	Run  func() bool
}

type Checks struct {
	checks []Check
}

func (c *Checks) Add(name string, run func() bool) *Checks {
	c.checks = append(c.checks, Check{Name: name, Run: run})

	return c
}

func (c *Checks) Failing() []string {
	var failed []string
	for _, check := range c.checks {
		if !check.Run() {
			failed = append(failed, check.Name)
		}
	}

	return failed
}

// For returns the application's Checks builder during startup registration...
func For(app *laravel.Registrar) *Checks {
	return laravel.Builder[Checks](app)
}

// From returns the registered Checks from ctx...
func From(ctx context.Context) *Checks {
	return laravel.ServicesOf[*Checks](ctx)
}
```

其他扩展包和应用可以在 `Register` 方法或 `Options.Register` 回调中调用 `health.For(app)`。

```go
func (q *QueuePackage) Register(app *laravel.Registrar) error {
	health.For(app).Add("queue", func() bool { return true })

	return nil
}
```

```go
// bootstrap/app.go (in the consuming application)
laravel.Options{
	Register: func(app *laravel.Registrar) error {
		health.For(app).Add("disk", func() bool { return true })

		return nil
	},
}
```

所有扩展包和 `Options.Register` 回调执行完毕后，Laravel 会将每个构建器注册为 `*T` 类型的服务。在 `Options.Register` 中通过 `app.Services` 显式替换该类型时，以替换后的服务为准。处理函数、任务和命令都可以通过 `From` 获取它。

```go
func Show(r *web.Request) *web.Response {
	if len(health.From(r).Failing()) > 0 {
		return web.Abort(http.StatusServiceUnavailable)
	}

	return web.Text("OK")
}
```

> [!NOTE]
> 只有在注册期间调用过 `laravel.Builder[T](app)`，Laravel 才会将该构建器注册为服务。请在扩展包自己的 `Register` 方法中调用 `health.For(app)`，这样即使应用没有注册检查项，`health.From(r)` 也能使用。

<a name="installing-a-package"></a>
## 安装包

将 Laravel 包安装到应用程序中需要两个明确的步骤：将模块添加到应用程序中，并在`bootstrap/app.go`中列出包。显式列出包可以使应用程序的启动保持透明，并让您可以在一个位置查看应用程序加载的每个包。

<a name="adding-the-module"></a>
### 添加模块

在应用程序的根目录中，添加带有`go get`的包：

```shell
go get github.com/example/inspire
```

Go解析最新版本并将模块添加到你的`go.mod`中的`require`块中：

```text
require github.com/example/inspire v0.1.0
```

当您与应用程序一起开发包时，您可以将 Go 指向本地结账，而不是在应用程序目录中创建带有`go work init . ../inspire`的工作区。

<a name="listing-the-package"></a>
### 列出包

添加模块使其类型可供导入，但它还没有向您的应用程序添加任何内容。要激活包的设置、服务、路由、视图、中间件和迁移，请将包添加到`bootstrap/app.go`中的`Packages`：

```go
package bootstrap

import (
	"github.com/example/inspire"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{inspire.New()},
		// ...
	}
}
```

Laravel 按照列出的顺序注册包，因此后面列出的包会将其中间件附加到较早的包的后面。您的应用程序自己的选项，例如`Middleware`、`Commands`和`Errors`，始终在每个包之后应用，因此您的应用程序可能会更改或删除包添加的任何内容。您的测试从相同的`bootstrap.Options`构建他们的应用程序，因此他们也安装该软件包。

<a name="configuration"></a>
## 配置

大多数软件包都会公开每个应用程序选择的设置，例如 API 密钥或是否启用某项功能。为您的包裹指定`Config`类型，并从`app.Env()`填充到`Register`的顶部。这是 Laravel 从中读取其自身设置的环境，因此您的包的设置来自开发人员计算机上的`.env`以及服务器上的进程环境：

```go
// Config is the package's settings.
type Config struct {
	// Header adds an X-Inspiration header to every web response.
	// INSPIRE_HEADER sets it, and it is on unless set.
	Header bool
	// Quotes are added to the built-in ones. INSPIRE_QUOTES sets them,
	// separated by |.
	Quotes []string
}

func (q *Quotes) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Header: env.Bool("INSPIRE_HEADER", true),
		Quotes: strings.FieldsFunc(env.String("INSPIRE_QUOTES"), func(c rune) bool {
			return c == '|'
		}),
	}
	q.all = slices.Concat(builtIn, cfg.Quotes)

	// ...

	return nil
}
```

这里，`builtIn`是包自己的引用列表。如果变量保存的值无法解析，例如`INSPIRE_HEADER=maybe`，应用程序将拒绝启动，并且其错误会在 Laravel 自己的任何无效设置旁边列出您的包设置。

有时，应用程序需要在代码中而不是在其环境中设置值，例如添加自己的引号。为了支持这一点，让`New`采用在包从环境中读取设置后更改设置的函数：

```go
// Quotes are inspiring quotes. Install them with laravel.Options.Packages.
type Quotes struct {
	configure []func(cfg *Config)
	all       []string
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment.
func New(configure ...func(cfg *Config)) *Quotes {
	return &Quotes{configure: configure}
}
```

在`Register`中，在读取环境之后和使用设置之前调用每个函数：

```go
for _, change := range q.configure {
	change(&cfg)
}
q.all = slices.Concat(builtIn, cfg.Quotes)
```

安装您的软件包的应用程序会将其更改传递到`bootstrap/app.go`中的`inspire.New`，并且所有其他设置都会保留您的软件包从环境中读取的值：

```go
Packages: []laravel.Package{
	inspire.New(func(cfg *inspire.Config) {
		cfg.Quotes = append(cfg.Quotes, "Ship it. - Taylor")
	}),
},
```

<a name="services"></a>
## 服务

`New`返回的`*Quotes`值也是您的包的服务，因为它包含引号。您的包裹的路由可以直接在`Register`中使用该值，但其[任务](#commands)不能，因为工作人员根据排队的数据构建每个任务。使用`app.Services`注册该值，并为您的包提供一个从上下文返回该值的`From`函数：

```go
func (q *Quotes) Register(app *laravel.Registrar) error {
	app.Services(q)

	// ...

	return nil
}

// From returns the Quotes that ctx's application installed.
func From(ctx context.Context) *Quotes {
	return laravel.ServicesOf[*Quotes](ctx)
}
```

`laravel.ServicesOf`通过上下文携带的应用程序中的类型查找服务，因此注册属于您的包的类型。如果两个包注册相同类型的服务，应用程序将拒绝启动。然后，您的工作可能会收到他们收到的`ctx`的报价，并且应用程序的处理函数可能会通过请求联系他们：

```go
quote := inspire.From(r).Random()
```

如果应用程序没有在`bootstrap.Options`中列出您的软件包，`From`会出现panic，因为该错误是在应用程序的设置中，而不是在任何一个请求中。

<a name="routes"></a>
## 路由

用`app.Web`添加到Web组的路由，或者用`app.API`添加到`/api`下的API组的路由。对于不应携带`/api`前缀或运行Web组会话和CSRF中间件（例如支付提供商的Webhook）的端点，请使用`app.Bare`。每种方法都采用类似于应用程序路由文件中的函数，该函数接收路由器和应用程序的配置，并且路由运行您将其添加到的组的中间件：

```go
func (q *Quotes) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, cfg *config.Config) {
		route.Get("/inspire", q.Show).Name("inspire")
		route.Get("/inspire/page", q.Page).Name("inspire.page")
	})

	return nil
}

// Show answers GET /inspire with a random quote.
func (q *Quotes) Show(r *web.Request) *web.Response {
	return web.Text(q.Random())
}
```

路由名称以扩展包名称开头，例如 `inspire.page`，避免与应用路由重名。使用方可以通过名称生成链接，例如 `urls.Route(r, "inspire.page")`。

如果您的包[广播](broadcasting.md)位于私人或在线渠道上，例如将每张发票的状态推送给其所有者的计费包，请使用`app.Channels`授权这些渠道。它具有与应用程序的`Routes.Channels`相同的功能。 Laravel 在应用程序之前匹配您的模式，因此每个模式都以您的包名称开头：

```go
app.Channels(func(channel *routing.Channels) {
	channel.PrivateRequest("billing.invoices.{invoice}", b.AuthorizeInvoice)
})
```

<a name="middleware"></a>
## 中间件

您的软件包可能会添加全局、网络或 API [中间件](middleware.md)和`app.Middleware`，它接收与应用程序的`Middleware`选项相同的`*laravel.Middleware`。因为你的包读取的是`Register`顶部的设置，所以只有当`Header`打开时，你才可以附加`AddInspiration`，而不是在每个请求上检查设置：

```go
if cfg.Header {
	app.Middleware(func(m *laravel.Middleware) {
		m.Web.Append(AddInspiration{Quotes: q})
	})
}
```

这里，`AddInspiration`是包的中间件，它为每个响应的标头添加引号。应用程序在每个包之后运行自己的`Middleware`选项，因此应用程序也可以使用`m.Remove(inspire.AddInspiration{})`删除`bootstrap/app.go`中包的中间件。

<a name="views"></a>
## 视图

由于已部署的 Laravel 应用程序通常是单个二进制文件，旁边没有包的源文件，因此将包的[视图](views.md)与`//go:embed`一起嵌入，并使用`app.Views`将它们注册到命名空间下：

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

包视图是`html/template`个文件，它们可能会调用[Laravel 的帮手](templates.md#laravels-helpers)中的每一个，例如`csrfField`、`route`、`vendorAsset`：

```html
<!-- views/quote.html -->

<link rel="stylesheet" href="{{vendorAsset "inspire" "inspire.css"}}">
<blockquote>{{.}}</blockquote>
<a href="{{route "inspire.page"}}">Another</a>
```

通过命名空间和名称渲染命名空间视图，如`inspire::quote`：

```go
// Page answers GET /inspire/page with a quote on a page.
func (q *Quotes) Page(r *web.Request) *web.Response {
	return web.View("inspire::quote", q.Random())
}
```

应用程序可以通过将文件放置在`resources/views/vendor/inspire/quote.html`来覆盖任何包视图。为了从视图的副本开始，开发人员运行`laravel vendor:publish inspire quote`。记录每个视图接收到的数据，以便应用程序的副本保持工作。

<a name="assets"></a>
## 资源

用`//go:embed`嵌入样式表、脚本和图像，并用`app.Assets`注册它们。 Laravel 在`/vendor/<namespace>/<path>`为他们提供服务：

```go
//go:embed public
var public embed.FS

func (q *Quotes) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(public, "public")
	if err != nil {
		return err
	}
	app.Assets("inspire", files)

	return nil
}
```

视图中使用[`vendorAsset`](urls.md#package-assets)函数引用包资源：

```html
<link rel="stylesheet" href="{{vendorAsset "inspire" "inspire.css"}}">
```

在Go代码中，例如处理函数，请改为调用`view.VendorAsset(r, "inspire", "inspire.css")`。 Laravel 将文件内容的哈希附加到 URL (`/vendor/inspire/inspire.css?id=34b6aba934cd2bfe`) 以进行缓存清除。应用程序可以通过在`public/vendor/inspire/`中放置替换文件来覆盖任何资源。

<a name="building-assets-with-vite"></a>
### 使用Vite构建资源

如果您的包使用 Vite 编译 JavaScript 或 CSS，例如管理仪表板的脚本，请在发布之前构建资源，提交构建的目录，并使用`//go:embed`嵌入它，以便安装您的包的应用程序不需要 Node 或 Vite。

对于单个入口点，此 Vite 8 配置输出的文件名从一个构建到下一个构建保持不变（`dist/app.js`和`dist/style.css`）：

```js
import { defineConfig } from 'vite';

export default defineConfig({
	base: '/vendor/dashboard/',
	publicDir: false,
	build: {
		outDir: 'dist',
		cssCodeSplit: false,
		rolldownOptions: {
			input: 'resources/js/app.js',
			output: {
				entryFileNames: 'app.js',
				assetFileNames: '[name][extname]',
				codeSplitting: false,
			},
		},
	},
});
```

从 JavaScript 入口点 (`import '../css/app.css'`) 导入 CSS，并将`base`设置为`/vendor/<namespace>/`，以便解析相对字体和图像 URL。注册构建目录并从您的视图链接资源：

```go
//go:embed dist
var dist embed.FS

func (d *Dashboard) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		return err
	}
	app.Assets("dashboard", files)

	return nil
}
```

```html
<link rel="stylesheet" href="{{vendorAsset "dashboard" "style.css"}}">
<script type="module" src="{{vendorAsset "dashboard" "app.js"}}"></script>
```

应用程序从其存储库下载您的模块，因此它仅接收您提交的文件。提交`dist`，即使构建的文件通常属于`.gitignore`，并在标记每个版本之前重建它：

```shell
npx vite build
git add dist
git commit -m "Build assets"
git tag v0.2.0
```

<a name="migrations"></a>
## 数据库迁移

存储数据库表的包（例如计费包的发票）可以发货[数据库迁移](migrations.md)。将它们保存在模块内的`migrations`包中。将它们列在`All`变量中，就像应用程序的`database/migrations`包所做的那样，并用`app.Migrations`注册它们：

```go
app.Migrations(migrations.All...)
```

在应用程序中运行`migrate`会按名称顺序一起执行包和应用程序迁移，`laraveltest.RefreshDatabase`也会将它们构建到测试数据库中。每个迁移的名称以创建它的时间开始，如`make:migration`，如`2026_11_11_090000_create_invoices_table`，因此它运行在它所依赖的表之后。

<a name="seeders"></a>
### 数据填充器

如果您的表在应用程序可以运行之前需要行，例如计费包提供的计划，请发送写入它们的[数据填充器](seeding.md)，并使用`app.Seeders`注册它：

```go
app.Seeders(laravel.Seeder{Name: "billing:plans", Run: seedPlans})
```

`db:seed`在应用程序自己的数据填充器之前运行您的数据填充器，因此应用程序的数据填充器可能会使用您编写的行。每个数据填充器的名字都以你的包的名字开头，就像`billing:plans`一样。应用程序可以通过添加自己的同名数据填充器来替换您的数据填充器之一。

<a name="commands"></a>
## 命令和计划任务

软件包可以注册自己的[控制台命令](console.md#writing-commands)，因此应用程序一旦安装软件包就可以获得新的命令。命令的`Run`方法接收携带应用程序的`ctx`，因此该命令读取与路由相同的配置和数据库。对于命令需要从包中获取的其他内容（例如引号），请为命令提供一个字段：

```go
// ListQuotes lists every inspiring quote.
type ListQuotes struct {
	quotes *Quotes
}

func (*ListQuotes) Name() string        { return "inspire:list" }
func (*ListQuotes) Description() string { return "List every inspiring quote" }

func (l *ListQuotes) Run(ctx context.Context, c *console.Console) error {
	for _, quote := range l.quotes.all {
		c.Line(quote)
	}

	return nil
}
```

要注册命令，请在`Register`中调用`app.Commands`，并在该字段中使用包自己的值：

```go
app.Commands(&ListQuotes{quotes: q})
```

命令名称以包名称开头，如`inspire:list`所示，因此`laravel list`将它们显示在一起。如果应用程序定义了同名的命令，则应用程序的命令将替换包的命令。

如果您的程序包需要运行重复性工作，例如每天早上通过电子邮件向订阅者发送当天的报价，请将工作写入[队列任务](queues.md#creating-jobs)并用`app.Schedule`进行安排，这与应用程序的[时间表](scheduling.md#scheduling-from-packages)具有相同类型的功能。也用`app.Jobs`注册任务类型的值，以便应用程序的工作人员知道如何运行它。如果您忽略该类型，则分派任务会返回错误：

```go
// SendDailyQuote emails the quote of the day to subscribers.
type SendDailyQuote struct{}

func (SendDailyQuote) Handle(ctx context.Context) error {
	quote := From(ctx).Random()

	// Email the quote...
	_ = quote

	return nil
}

func (q *Quotes) Register(app *laravel.Registrar) error {
	app.Services(q)
	app.Jobs(SendDailyQuote{})
	app.Schedule(func(ctx context.Context, s *schedule.Schedule) {
		s.Job(SendDailyQuote{}).DailyAt("08:00")
	})

	return nil
}
```

每当应用程序运行其调度程序时，计划的包任务就会自动运行，并且 Laravel 在应用程序自己的调度程序之前定义它们。

<a name="feature-flags"></a>
## 功能标志

要逐步对您的包进行更改，例如新的报价选择器，请为其定义[特征标志](feature-flags.md)并使用`app.Features`注册：

```go
var NewPicker = feature.Define(
	"inspire.new_picker",
	func(ctx context.Context, _ feature.Global) (bool, error) {
		return false, nil
	},
)

func (q *Quotes) Register(app *laravel.Registrar) error {
	app.Features(NewPicker)

	return nil
}
```

您的处理函数使用`feature.Active(r, NewPicker)`检查标志，就像应用程序的处理函数一样。每个标志的名称都以包的名称开头，因为两个具有相同名称的标志会阻止应用程序启动。

<a name="errors"></a>
## 错误

您的包中的一些错误是用户的问题而不是错误，例如客户银行拒绝的卡，它应该以`402`而不是`500`的形式到达浏览器。给错误类型一个`StatusCode`方法，这样应用程序就不必自己映射每个错误：

```go
// CardDeclined is a payment the customer's bank refused.
type CardDeclined struct{}

func (CardDeclined) Error() string { return "The card was declined." }

func (CardDeclined) StatusCode() int { return http.StatusPaymentRequired }
```

对于其他错误处理，请在`Register`中将`web.Errors`传递给`app.Errors`。它采用与应用程序的[`Errors`选项](errors.md#customizing-the-error-handler)相同的字段。例如，计费包可能会停止报告预期的拒绝，将卡号保留在[上次提交的输入](validation.md#errors-and-old-input)之外，并使用 JSON 回答卡被拒绝的 API 客户端，说明原因：

```go
func (b *Billing) Register(app *laravel.Registrar) error {
	app.Errors(web.Errors{
		Ignore:    func(err error) bool { return errors.Is(err, CardDeclined{}) },
		DontFlash: []string{"card.number", "card.cvc"},
		Render: func(r *web.Request, err error) *web.Response {
			if !errors.Is(err, CardDeclined{}) || !r.ExpectsJSON() {
				return nil
			}

			body := map[string]string{
				"error":   "card_declined",
				"message": err.Error(),
			}

			return web.JSON(body).WithStatus(http.StatusPaymentRequired)
		},
	})

	return nil
}
```

应用在各扩展包之后设置自己的`Errors`选项，因此遇到同一错误时，应用的`Render`先执行，优先于扩展包的处理逻辑。如果应用的`Render`返回`nil`，Laravel 会依次尝试各个扩展包的`Render`。

<a name="logging"></a>
## 日志

包可以通过`app.LogHandler`将应用程序的日志发送到自己的某个地方，例如错误跟踪器。它采用一个函数来接收应用程序的`slog`处理函数，并返回一个首先查看每条记录的处理函数。还将每条记录传递给应用程序的处理函数，以便应用程序的日志通道仍然接收它。 `slog.NewMultiHandler`将每条记录发送给两者：

```go
func (t *Tracker) Register(app *laravel.Registrar) error {
	if t.key == "" {
		return nil
	}

	app.LogHandler(func(next slog.Handler) slog.Handler {
		return slog.NewMultiHandler(next, t.Handler(slog.LevelError))
	})

	return nil
}
```

这里，`t.Handler`代表包自己的`slog.Handler`，它将给定级别或高于给定级别的记录发送到跟踪器。您的处理函数接收每条记录及其记录的上下文，因此`web.RequestID(ctx)`返回记录该记录的请求的 ID。要了解哪些记录了 Laravel 日志，例如每个请求一行，请查看[日志记录指南](logging.md)。

<a name="checks-at-startup"></a>
## 启动时检查

从`Register`返回错误会阻止应用程序启动，在部署时而不是在第一个请求时捕获错误配置。例如，带有换行符的报价不能在标头中发送，因此当其标头打开时，报价包会检查`Register`末尾的每个报价：

```go
if !cfg.Header {
	return nil
}

i := slices.IndexFunc(q.all, func(quote string) bool {
	return strings.ContainsFunc(quote, unicode.IsControl)
})
if i >= 0 {
	return fmt.Errorf(
		"the quote %q can't be sent in a header: turn off INSPIRE_HEADER, or remove the quote",
		q.all[i],
	)
}

return nil
```

启动错误会命名您的包的类型，以便开发人员可以立即识别失败的包。

Laravel 可能会对同一值多次调用`Register`，例如当测试在构建应用程序之前查找应用程序的迁移时。通过在`Register`中分配其设置和列表，使每个呼叫以相同的方式设置您的包，就像`q.all = slices.Concat(...)`一样，而不是附加到先前呼叫留下的内容。

<a name="testing-packages"></a>
## 测试包

将包的测试放在其代码旁边的`_test.go`个文件中，例如将`inspire_test.go`放在`inspire_test`包中。因为 Go 单独编译`_test`包，所以您的测试通过其导出的 API 来运行您的包，就像应用程序一样。

与应用程序不同，包没有`bootstrap/app.go`或`tests/tests.go`。提取一个辅助函数，例如`newApp`，该函数将安装到`laraveltest.New`的包传递`laravel.Options`并接受可变参数`laraveltest.Option`值，以便各个测试可以覆盖设置：

```go
package inspire_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/example/inspire"
)

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{inspire.New()},
	}, with...)
}

func TestTheRouteAnswersWithAQuote(t *testing.T) {
	client := newApp(t)

	client.Get("/inspire").AssertOK().AssertHeaderPresent("X-Inspiration")
	client.Get("/vendor/inspire/inspire.css").AssertOK()
}
```

提取帮助程序，而不是共享应用程序实例。每次调用`newApp`都会构建一个新的应用程序，具有自己的会话、缓存、模拟品、时钟和配置，因此测试不会相互影响，并且可以与`t.Parallel()`并行运行。调用`t.Helper()`使 Go 在调用测试的线路上报告设置失败，而不是在`newApp`内。

当您的测试套件跨多个文件增长时，请将`newApp`移动到文件中，例如`package inspire_test`中的`helpers_test.go`，以便包中的每个`*_test.go`文件都可以调用它。如果您的模块有多个 Go 包，它们都需要相同的测试应用程序，请将帮助程序放在`internal/testapp`包中。

当包中的每个测试都需要共享设置（例如用于包迁移的数据库驱动程序和[`laraveltest.RefreshDatabase`](testing.md#refreshing-the-database)、默认环境变量或用于验证包中间件的主机路由）时，请将该设置添加到`newApp`内。在`with...`之前添加您共享的`laraveltest.Option`值，以便单个测试传递的选项覆盖默认值：

```go
// helpers_test.go
package inspire_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/example/inspire"
)

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{inspire.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/host", func(r *web.Request) *web.Response {
					return web.Text("ok")
				})
			},
		},
	}, with...)
}
```

当包存储库没有`.env`文件时，您的包的设置将保留其后备设置。当单个测试需要更改设置时，将`laraveltest.Env`传至`newApp`：

```go
func TestTurningOffTheHeaderSkipsTheMiddleware(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"INSPIRE_HEADER": "off"}))

	client.Get("/inspire").AssertOK().AssertHeaderMissing("X-Inspiration")
}
```

如果单个测试需要直接调整`laravel.Options`，例如检查消费应用程序是否可以删除您的包的中间件，请将`laraveltest.OptionFunc`传递给`newApp`：

```go
func TestAnApplicationCanRemoveTheMiddleware(t *testing.T) {
	client := newApp(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
			m.Remove(inspire.AddInspiration{})
		}
	}))

	client.Get("/inspire").AssertOK().AssertHeaderMissing("X-Inspiration")
}
```

因为当应用程序无法启动时`laraveltest.New`测试失败，所以通过自己调用`laravel.New`并断言它返回错误来测试[启动检查](#checks-at-startup)：

```go
func TestAQuoteWithALineBreakStopsTheApplication(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env:    config.NewEnv(nil),
		Packages: []laravel.Package{
			inspire.New(func(cfg *inspire.Config) {
				cfg.Quotes = append(cfg.Quotes, "Line one\nLine two")
			}),
		},
	})

	if err == nil || !strings.Contains(err.Error(), "can't be sent in a header") {
		t.Fatalf("got %v, want an error about the header", err)
	}
}
```

用`go test ./...`运行你的包的测试。要探索测试客户端提供的其他请求、断言和模拟，请查看[测试指南](testing.md)。
