# 服务

- [简介](#introduction)
- [构建您的服务](#building-your-services)
    - [取决于其他服务](#depending-on-other-services)
    - [接口和具体类型](#interfaces-and-concrete-types)
    - [可重用的 HTTP 客户端](#reusable-http-clients)
- [使用服务](#using-services)
    - [在处理函数和中间件中](#in-handlers-and-middleware)
    - [在任务、命令和域包中](#in-jobs-commands-and-domain-packages)
- [随着应用程序的增长组织服务](#organizing-services-as-your-application-grows)
    - [`Services`属于什么](#what-belongs-on-services)
    - [避免循环导入](#avoiding-import-cycles)
- [共享状态和并发](#shared-state-and-concurrency)
- [使用服务进行测试](#testing-with-services)

<a name="introduction"></a>
## 简介

应用通常在启动时创建依赖项，由多个处理函数和任务共用，例如支付客户端、搜索客户端或地理编码器。每个请求都重建客户端会浪费连接，也会重复读取环境变量。逐层经由路由文件、任务结构体和辅助函数传递所有依赖，则会让函数签名越来越复杂。

应用程序可以通过`services/services.go`中的`services`包来解决这个问题。它定义了一个`Services`结构体，用于保存应用程序的共享依赖项，一个`New`函数，用于在启动时从您的环境中构造它们，以及一个`From`函数，用于从任何请求或[上下文](context.md)中读回它们：

```go
// services/services.go
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
```

在`bootstrap/app.go`、`Services: laravel.BuildServices(services.New)`中向应用程序注册您的构造函数。 Laravel 在构建自己的子系统（例如数据库、缓存、队列和跟踪）后调用`services.New`一次，并将结果`*Services`附加到应用程序。因为您的服务存在于应用程序上而不是包级全局变量中，所以每个测试都会构建自己的隔离`Services`，并且可以交换字段，而不会影响并行运行的其他测试。

Laravel 的内置子系统（数据库、缓存、邮件程序、存储磁盘和队列）已经通过自己的包附加到上下文，例如`db.Table`和`mail.To`。您只需将应用程序自己的客户端、SDK 和自定义设置添加到`services.Services`。

<a name="building-your-services"></a>
## 构建您的服务

当您的应用程序与外部服务（例如 Stripe）通信时，将客户端编写在自己的包中，例如`billing`，并在`services/services.go`中连接它的实例。例如，这个`billing`包将您的支付提供商包装在`Client`类型后面：

```go
// billing/client.go
package billing

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"go.laravel.com/httpclient"
)

type Client struct {
	key      string
	currency string
}

func NewClient(key, currency string) *Client {
	return &Client{key: key, currency: currency}
}

func (c *Client) Charge(ctx context.Context, cents int64) error {
	if c.key == "" {
		return errors.New("billing: STRIPE_KEY is not set")
	}

	_, err := httpclient.Token(c.key).
		Form(url.Values{
			"amount":   {strconv.FormatInt(cents, 10)},
			"currency": {c.currency},
		}).
		EnsureSuccessful().
		Post(ctx, "https://api.stripe.com/v1/payment_intents")

	return err
}
```

接下来，在`Services`中添加`Billing`字段，并在`services.New`内构建客户端。 Laravel 传递相同的`*config.Env`来读取自己的设置，因此您的变量来自本地的`.env`和生产中的进程环境：

```go
// services/services.go
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/billing"
)

type Services struct {
	Billing *billing.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Billing: billing.NewClient(
			env.String("STRIPE_KEY"),
			env.String("BILLING_CURRENCY", "usd"),
		),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
```

如果环境变量持有无效值，例如`env.Int`需要数字的文本，Laravel 将在启动时停止并列出问题。要了解有关从`env`读取类型化变量的更多信息，请查看配置指南的[自定义配置](configuration.md#your-own-settings)部分。

> [!NOTE]
> 在 `services.New` 中用 `env.String` 读取密钥，等到实际调用客户端时再报告缺失的密钥。Laravel 执行每条控制台命令都会构建服务。若此时因密钥缺失而失败，尚无 `.env` 文件的新项目将无法执行 `laravel key:generate` 等命令。

<a name="depending-on-other-services"></a>
### 取决于其他服务

当一个服务需要另一个服务时，在`services.New`中构造第一个依赖项并将其传递给第二个服务的构造函数。例如，如果您的`billing.Client`在充值之前需要`tax.Calculator`来计算销售税，请先构建`taxCalculator`并将其交给`billing.NewClient`：

```go
// services/services.go
func New(env *config.Env, app *laravel.App) Services {
	taxCalculator := tax.NewCalculator(env.String("TAX_API_KEY"))

	billingClient := billing.NewClient(
		env.String("STRIPE_KEY"),
		env.String("BILLING_CURRENCY", "usd"),
		taxCalculator,
	)

	return Services{
		Tax:     taxCalculator,
		Billing: billingClient,
	}
}
```

显式传递依赖项可以使图形保持在一处可见，并让 Go 编译器在应用程序运行之前捕获丢失的参数。

<a name="interfaces-and-concrete-types"></a>
### 接口和具体类型

从`Services`上的具体指针类型开始，例如`*billing.Client`。当您有多个实现或者想要在测试中放入轻量级内存中测试替身而不启动 HTTP 测试服务器时，请使用接口字段。

例如，一个`geo`包可能会在 Mapbox 实现旁边定义一个小的`Geocoder`接口：

```go
// geo/geocoder.go
package geo

import "context"

type Coordinates struct {
	Latitude  float64
	Longitude float64
}

type Geocoder interface {
	Locate(ctx context.Context, address string) (Coordinates, error)
}
```

在`services/services.go`中，键入字段作为`geo.Geocoder`接口，同时在`New`中连接生产实现：

```go
// services/services.go
type Services struct {
	Billing  *billing.Client
	Geocoder geo.Geocoder
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Billing: billing.NewClient(
			env.String("STRIPE_KEY"),
			env.String("BILLING_CURRENCY", "usd"),
		),
		Geocoder: geo.NewMapbox(env.String("MAPBOX_TOKEN")),
	}
}
```

<a name="reusable-http-clients"></a>
### 可重用的 HTTP 客户端

当集成仅需要配置的基础 URL、承载令牌和超时时，您不需要自己的包装器包。将可重复使用的`*httpclient.Client`模板直接存储在`Services`上：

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

从`httpclient.BaseURL`开始模板，在您传递给`Get`或`Post`的上下文中通过应用程序路由请求，因此`httpclienttest`仍然在测试中拦截它们。要了解更多信息，请查看 HTTP 客户端指南的[基础 URL 和可重用客户端](http-client.md#base-urls-and-reusable-clients)部分。

<a name="using-services"></a>
## 使用服务

<a name="in-handlers-and-middleware"></a>
### 在处理函数和中间件中

在任何处理函数中将请求`r`传递到`services.From`或[中间件](middleware.md)以读取您的应用程序的服务：

```go
// handlers/invoices/invoices.go
package invoices

import (
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	if err := services.From(r).Billing.Charge(r, 2000); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

<a name="in-jobs-commands-and-domain-packages"></a>
### 在任务、命令和域包中

在处理函数之外，函数采用`ctx context.Context`而不是`*web.Request`。将`ctx`传递给`services.From(ctx)`，以便代码从队列任务、事件监听器、控制台命令、计划任务或处理函数运行。例如，此队列任务使用相同的`Billing`客户端收取发票费用：

```go
// jobs/charge_invoice.go
package jobs

import (
	"context"

	"app/services"
)

type ChargeInvoice struct {
	AmountCents int64
}

func (j ChargeInvoice) Handle(ctx context.Context) error {
	return services.From(ctx).Billing.Charge(ctx, j.AmountCents)
}
```

安装的 Laravel 包分别注册自己的服务并公开自己的`From`帮助程序，例如`inspire.From(r)`。要了解有关编写具有自己的服务的包的更多信息，请查看包开发指南的[服务](packages.md#services)部分。

<a name="organizing-services-as-your-application-grows"></a>
## 随着应用程序的增长组织服务

在小型应用程序中，在`services`目录中放置一个微小的设置结构或一个简短的帮助文件就可以了。随着应用程序的增长，保持`services`包的精简，以便`services/services.go`保持专注于`Services`结构，`New`和`From`，并将每个真正的集成或域区域放置在其自己的根级包中：

```text
bootstrap/
    app.go              # Registers Services: laravel.BuildServices(services.New)
services/
    services.go         # Holds Services, New, and From
billing/
    client.go           # Stripe client and types
    middleware.go       # billing.Subscribed middleware
search/
    client.go           # Search index client
geo/
    geocoder.go         # Geocoder interface
    mapbox.go           # Mapbox implementation
orders/
    place.go            # Domain functions such as orders.Place(ctx, ...)
handlers/
    orders/             # HTTP handlers calling orders.Place(r, ...)
jobs/
    charge_invoice.go   # Queued jobs calling services.From(ctx) or orders
```

`services/`内的每个文件都是同一个Go包（`package services`）的一部分。在一个目录中保留十个集成会迫使您为每种类型和助手添加前缀（`StripeClient`、`StripeError`、`SearchClient`、`SearchError`），这样它们的名称就不会冲突。将每个集成放在自己的包中可以保持名称清晰（`billing.Client`、`search.Client`、`geo.Geocoder`），并让每个包将相关代码放在一起，例如将`billing.Subscribed`中间件放在`billing.Client`旁边。

<a name="what-belongs-on-services"></a>
### `Services`属于什么

当某个值需要启动配置、外部 SDK 或连接池、可重用的`httpclient.Client`或共享的进程内状态（例如缓冲指标编写器）时，将字段添加到`services.Services`。

无状态域逻辑不需要`Services`上的结构体或字段。不要创建零字段`OrderService`结构并将其注册在`services.New`中，而是在域包中编写普通函数，例如接受`ctx context.Context`作为其第一个参数的`orders`。这些函数可以查询数据库、调度事件、直接调用`services.From(ctx)`：

```go
// orders/place.go
package orders

import (
	"context"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func Place(ctx context.Context, userID int64, totalCents int64) (models.Order, error) {
	if err := services.From(ctx).Billing.Charge(ctx, totalCents); err != nil {
		return models.Order{}, err
	}

	order := models.Order{
		UserID:     userID,
		TotalCents: totalCents,
	}
	if err := model.Create(ctx, &order); err != nil {
		return models.Order{}, err
	}

	return order, nil
}
```

仅限于单个请求的值，例如登录用户或当前租户，也不属于`Services`。使用`r.User`（或从`ctx`中的`auth.User`）读取用户，或将请求范围的值附加到请求的上下文，如[添加自定义值](context.md#adding-values-of-your-own)所述。

<a name="avoiding-import-cycles"></a>
### 避免循环导入

Go 禁止循环包导入，因此应用程序的包遵循单向依赖流：

```text
bootstrap -> handlers, jobs, commands -> orders -> services -> billing, search, geo
```

- `bootstrap`导入您的路由、处理函数、任务、命令和`services`。
- `handlers`、`jobs`、`commands`、`listeners`以及`orders`等域包导入`services`来调用`services.From(ctx)`。
- `services`导入`billing`、`search`、`geo`等集成包，以便`services.New`可以构建它们。

因为`services`导入`billing`，所以`billing`包不能导入`services`。如果`billing`需要其他服务，则将其作为`billing.NewClient`中的参数接受，并从`services.New`中传入，如[取决于其他服务](#depending-on-other-services)所示。保持集成包独立于`services`也使得它们可以在单元测试中直接测试。

<a name="shared-state-and-concurrency"></a>
## 共享状态和并发

每个 HTTP 请求、队列任务、监听器和控制台命令共享`services.New`构建的同一个`*services.Services`实例。因此，您存储在`Services`上的每项服务必须能够安全地同时从多个 goroutine 调用。

切勿将每个请求的值（例如登录用户或请求的区域设置）存储在服务结构的字段中。将请求特定的值作为方法参数传递，或者从`ctx`参数中读取它们。如果服务保存可变的内存状态，例如缓存映射或指标缓冲区，请使用`sync.Mutex`或原子值保护该状态，并使用`go test -race ./...`运行测试套件以尽早捕获数据竞争。

<a name="testing-with-services"></a>
## 使用服务进行测试

每个调用`tests.New(t)`的测试都会使用从测试环境（`.env.testing`或`.env`，加上`tests/tests.go`中的覆盖和任何每个测试`laraveltest.Env`）创建的新`*services.Services`实例来构建自己的应用程序。由于没有测试与其他测试共享服务，因此您可以通过三种简洁的方法来控制功能测试中的外部依赖项：

1. **提供测试环境变量。**  当测试需要`services.New`读取特定设置时，将`laraveltest.Env`传递给`tests.New`，例如`laraveltest.Env(map[string]string{"BILLING_CURRENCY": "eur"})`。
2. **替换`services.From(client.Context())`上的字段。**  在发送请求之前，将一个假实现或指向`httptest.Server`的客户端直接分配到测试应用程序的`Services`结构体上，例如`services.From(client.Context()).Geocoder = &fakeGeocoder{}`。测试结束后无需恢复任何内容。
3. **使用`httpclienttest`模拟 HTTP 请求。**  如果服务通过 Laravel 的`httpclient`包发送请求，则使用`httpclienttest.New(t, client)`模拟传出的 HTTP 调用，而无需替换该服务。

要查看测试中交换服务和伪造 HTTP 响应的完整示例，请查看测试指南的[替换依赖项](testing.md#replacing-dependencies)部分和 HTTP 客户端指南的[测试](http-client.md#testing)部分。
