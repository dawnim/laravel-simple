# 配置

- [简介](#introduction)
- [环境配置](#environment-configuration)
    - [确定当前环境](#determining-the-current-environment)
    - [内置设置](#the-built-in-settings)
- [更改 Laravel 的配置](#changing-laravels-configuration)
    - [读取环境变量](#reading-environment-variables)
    - [访问配置值](#accessing-configuration-values)
- [自定义配置](#your-own-settings)
- [调试模式](#debug-mode)
- [基本路径](#the-base-path)
- [测试中的配置](#configuration-in-tests)

<a name="introduction"></a>
## 简介

您的应用程序需要在您的计算机和服务器之间进行不同的设置，例如数据库凭据、邮件服务器以及您调用的服务的密钥。 Laravel 从环境变量中读取大部分设置，因此您很少需要编写任何配置代码。

当一个设置需要多个变量时，例如第二个数据库连接，您可以在自己的`Configure`函数中更改它。 Laravel 将其设置作为类型化的`config.Config`结构提供给您的代码，因此拼写错误的设置无法编译，而不是安静地读取空值。

<a name="environment-configuration"></a>
## 环境配置

根据应用程序的运行位置进行不同的设置通常很有帮助。例如，您可以在生产中使用计算机上的内存缓存和 Redis。

Laravel 从应用程序根目录中的`.env`文件读取环境变量。新应用程序包含一个包含最常用变量的`.env.example`文件，安装程序会将其复制到`.env`。如果您与团队合作，请保持`.env.example`最新的占位符值，以便每个人都可以看到应用程序需要哪些变量。

由服务器或流程管理器设置的变量优先于`.env`，因此在生产中您可以在那里设置它们。当您的应用程序启动时，Laravel 还会将`.env`文件的变量复制到进程的环境中，因此调用`os.Getenv`的库（例如支付提供商的 SDK）也会看到它们。

> [!WARNING]
> 您的`.env`文件包含加密密钥和数据库密码等秘密，因此请勿将其提交给源代码管理。

将包含空格的值用双引号引起来。一个值可以将另一个变量引用为`${NAME}`。如果一个值包含`$`，例如密码，请将其放在单引号中以保持书写形式：

```ini
APP_NAME="My Application"
MAIL_FROM_NAME="${APP_NAME} Support"
DATABASE_URL='postgres://app:s3cr$t@127.0.0.1/app'
```

<a name="determining-the-current-environment"></a>
### 确定当前环境

`APP_ENV`变量命名您的应用程序运行的环境。在您的计算机上将其设置为`local`，在服务器上将其设置为`production`。当`APP_ENV`未设置时，您的应用程序将按`production`运行。

Laravel 在制作上更加细心。例如：

- 会破坏数据的命令，如[`migrate`](migrations.md#running-migrations-in-production)，运行前会要求您确认。
- Laravel [只回答请求](middleware.md#trusting-hosts) 代表您的 `APP_URL` 及其子域中的主机。

您也可以仅在某些环境下[运行计划任务](scheduling.md#additional-constraints)。您的测试始终在`testing`环境中运行。

您可以在代码具有上下文的任何位置检查环境，例如在处理函数中。 `config`包有`local`、`testing`、`staging`、`production`常量：

```go
env := config.From(r).App.Env

if env == config.Local {
	// The environment is local...
}

if env == config.Local || env == config.Staging {
	// The environment is either local or staging...
}
```

<a name="the-built-in-settings"></a>
### 内置设置

框架的每一部分都有一段`config.Config`，它的每个字段读取一个环境变量。这些是大多数应用程序更改的设置：

| 领域 | 变量 | 默认 | 它设置了什么 |
| --- | --- | --- | --- |
| `App.Name` | `APP_NAME` | `Laravel` | 您的应用程序的名称。 |
| `App.Env` | `APP_ENV` | `production` | 您的应用程序运行所在的[环境](#determining-the-current-environment)。 |
| `App.Debug` | `APP_DEBUG` | `false` | 错误页面是否显示[详情](#debug-mode)。 |
| `App.URL` | `APP_URL` | `http://localhost` | 您的应用程序所在的 URL。 |
| `App.Key` | `APP_KEY` | 无 | [加密密钥](encryption.md#configuration)。 |
| `Server.Host` | `SERVER_HOST` | `127.0.0.1` | 服务器监听的地址。 |
| `Server.Port` | `SERVER_PORT` | `8000` | 服务器监听的端口。 |
| `Database.URL` | `DATABASE_URL` | 无 | 要连接的[数据库](database.md#configuration)。 |
| `Database.WriteURL` | `DB_WRITE_URL` | `DATABASE_URL` | 连接有[读取副本](database.md#read-and-write-connections)时写入和事务使用的数据库。 |
| `Database.ReadHosts` | `DB_READ_HOSTS` | 无 | [读取副本](database.md#read-and-write-connections)，为以逗号分隔的主机或完整 URL。 |
| `Database.Sticky` | `DB_STICKY` | `config.StickyAfterWrites` | 写入后，在[本次请求剩余时间](database.md#read-and-write-connections)内是否从主库读取。 |
| `Session.Driver` | `SESSION_DRIVER` | `cookie` | 其中[会话](session.md#configuration)数据保存。 |
| `Session.Lifetime` | `SESSION_LIFETIME` | `120`分钟 | 空闲会话持续多长时间。 |
| `Cache.Store` | `CACHE_STORE` | `memory` | 其中[缓存](cache.md#configuration)保留其值。 |
| `Cache.Connection` | `DB_CACHE_CONNECTION` | 默认数据库 | [`database` 缓存存储](cache.md#the-database-store)的连接，[`cfg.Database.Connections`](database.md#using-more-than-one-database)之一。 |
| `Cache.LockConnection` | `DB_CACHE_LOCK_CONNECTION` | `Cache.Connection` | 连接为`database`缓存存储的[锁](cache.md#atomic-locks)。 |
| `Filesystems.Default` | `FILESYSTEM_DISK` | `local` | 默认[存储盘](filesystem.md#configuration)。 |
| `Log.Level` | `LOG_LEVEL` | `info` | Laravel 写的最低的[日志级别](logging.md#log-levels)。 |
| `Log.Channels` | `LOG_CHANNEL` | `stderr` | 其中 Laravel 写的是[日志行](logging.md#channels)：`stderr`，`stdout`，`daily`，或者以逗号分隔的列表。 |
| `Mail.Mailer` | `MAIL_MAILER` | `log` | 发送您电子邮件的[邮寄者](mail.md#mailers)。 |
| `Queue.Default` | `QUEUE_CONNECTION` | 当设置`DATABASE_URL`时为`database`，否则为`sync` | Laravel 推送[任务](queues.md#connections-and-queues)的连接。 |
| `Redis.Connections["default"]` | `REDIS_URL` | `redis://127.0.0.1:6379` | 您的代码、会话和队列使用的[Redis连接](redis.md#configuration)。 |
| `Inertia.SSR` | `INERTIA_SSR` | `false` | 是否Inertia页[在服务器上渲染](inertia.md#server-side-rendering)第一。 |

`config`包的文档列出了每个字段及其读取的变量，每个功能的指南都涵盖了自己的设置。

<a name="changing-laravels-configuration"></a>
## 更改 Laravel 的配置

环境变量涵盖了大多数设置，但有些需要代码，例如第二个数据库连接或您自己的存储磁盘。对于这些，请在`bootstrap/app.go`中为您的选项赋予`Configure`功能。 Laravel 使用从您的环境构建的配置来调用该函数，并且该函数仅更改它需要的字段。

例如，要为报告数据库添加第二个数据库连接，请将连接添加到`cfg.Database.Connections`：

```go
// bootstrap/app.go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		// ...
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Connections = map[string]config.Connection{
		"reporting": {URL: env.String("REPORTING_DATABASE_URL")},
	}
}
```

当`configure`运行时，`cfg`已经保留了`DATABASE_URL`的默认连接，以及您的环境设置的所有其他设置。 [数据库指南](database.md#using-more-than-one-database)详细介绍了连接。

Laravel 在您的测试中也在[测试配置](#configuration-in-tests)上运行`configure`，因此您的测试与您的应用程序具有相同的连接和磁盘。

<a name="reading-environment-variables"></a>
### 读取环境变量

`configure` 函数通过 `env` 参数读取环境变量。变量不存在或为空（如 `SESSION_DOMAIN=`）时，`String` 返回 `""`，`Int` 返回 `0`，`Bool` 返回 `false`。

```go
domain := env.String("SESSION_DOMAIN")
retries := env.Int("IMPORT_RETRIES")
debug := env.Bool("APP_DEBUG")
```

也可以通过第二个参数指定其他默认值。

```go
name := env.String("APP_NAME", "Laravel")
lifetime := env.Int("SESSION_LIFETIME", 120)
secure := env.Bool("SESSION_SECURE_COOKIE", true)
```

对于应用启动必需的变量，请使用 `Require`。如果缺少此项，Laravel 会在启动时将它和其他无效变量一起报告。使用 `List` 可将逗号分隔的值读为字符串切片。

```go
key := env.Require("STRIPE_KEY")
roles := env.List("ADMIN_ROLES") // ADMIN_ROLES=admin,editor gives ["admin", "editor"]
```

对于具有自己类型的设置，例如时间长度，`env.Value`采用解析变量文本的函数：

```go
timeout := env.Value("REPORTING_TIMEOUT", 10*time.Second, time.ParseDuration)
```

当变量具有无意义的值时，例如`APP_DEBUG=maybe`，您的应用程序将拒绝启动并列出所有问题，包括您自己的代码读取的变量中的问题：

```text
config: APP_DEBUG is set to "maybe", which isn't true or false
config: SERVER_PORT is set to "http", which isn't a port from 1 to 65535
```

<a name="accessing-configuration-values"></a>
### 访问配置值

您可以通过使用代码收到的[上下文](context.md)调用`config.From`来读取应用程序中的任何位置（例如处理函数、中间件、任务或命令）中的配置。框架的每个部分都有自己的部分，例如`App`、`Session`或`Mail`，每个设置都是其上的一个字段。在处理函数中，传递请求：

```go
package welcome

import (
	"go.laravel.com/config"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return web.Text("Welcome to " + config.From(r).App.Name)
}
```

您为自己的应用程序添加的设置（例如您的 Stripe 密钥）将存在于您的应用程序的服务中，如[自定义配置](#your-own-settings)所述。

注册[路由](routing.md)和[定制您的中间件](middleware.md#customizing-the-defaults)的函数是例外。它们在 Laravel 构建您的应用程序时运行，在任何请求到达之前，因此它们没有上下文可传递给`config.From`。相反，他们接收配置作为第二个参数。此时配置已完成，因此路由函数可以使用它来决定要注册的内容，例如您只希望在您的计算机上注册的路由：

```go
// routes/web.go
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	if cfg.App.Env == config.Local {
		route.Get("/mail-preview", mailpreview.Show)
	}
}
```

每个请求共享相同的`config.Config`，因此一旦您的应用程序构建完毕，请将其视为只读。更改字段的处理函数也会更改每个其他请求的设置。

<a name="your-own-settings"></a>
## 自定义配置

当您的应用程序调用第三方服务（例如 Stripe）时，它需要该服务的密钥，或许还需要其自己的设置，例如等待响应的时间。从 Laravel 读取的同一环境中读取这些设置，因此它们来自您计算机上的`.env`和服务器上的进程环境。

Laravel 将该环境传递给`services.New`，即`services/services.go`中构建应用程序的[服务](services.md)的函数。阅读您构建使用它的服务的每个设置。对于一些没有专用客户端的设置，可以直接在`services/services.go`中定义一个小结构体，在`Services`中添加一个字段，然后从环境中进行设置：

```go
// services/services.go
package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Stripe Stripe
}

type Stripe struct {
	// Key is Stripe's secret key.
	Key string
	// Timeout is how long to wait for Stripe before giving up.
	Timeout time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Stripe: Stripe{
			Key:     env.String("STRIPE_KEY"),
			Timeout: time.Duration(env.Int("STRIPE_TIMEOUT", 10)) * time.Second,
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
```

新的应用程序已经具有`From`功能，该功能可以从上下文返回您的服务。 `env`参数与`configure`具有相同的[方法](#reading-environment-variables)。如果变量保存了他们无法读取的值，例如`STRIPE_TIMEOUT=soon`，您的应用程序将拒绝启动并列出问题。一旦集成发展成为自己的完整客户端，请将其移动到自己的包中并在`services.New`中进行连接，如服务指南的[随着应用程序的增长组织服务](services.md#organizing-services-as-your-application-grows)部分所述。

`Timeout`字段显示如何读取时间长度。环境变量保存纯文本，因此`time.Second`表示`STRIPE_TIMEOUT=30`表示 30 秒。如果没有该变量，超时时间为 10 秒。该字段始终包含`time.Duration`，您可以直接将其传递到[HTTP客户端](http-client.md)，就像下面的处理函数一样。

要在处理函数中使用您的设置，请将请求传递给`services.From`：

```go
package payments

import (
	"net/url"

	"go.laravel.com/httpclient"
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	stripe := services.From(r).Stripe

	_, err := httpclient.Token(stripe.Key).
		Timeout(stripe.Timeout).
		Form(url.Values{"amount": {"2000"}, "currency": {"usd"}}).
		EnsureSuccessful().
		Post(r, "https://api.stripe.com/v1/payment_intents")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

在其他地方，例如在[任务](queues.md#services-in-jobs)或命令中，传递您的代码收到的`ctx`：

```go
key := services.From(ctx).Stripe.Key
```

> [!NOTE]
> 使用 `env.String("STRIPE_KEY")` 读取密钥，实际使用时若发现它为空，再返回指明变量名的错误。每条命令都会构建服务，如果 `services.New` 因缺少密钥而失败，刚克隆且尚无 `.env` 文件的项目将无法运行 `key:generate`。

<a name="debug-mode"></a>
## 调试模式

`APP_DEBUG`控制出现问题时用户看到的程度。打开调试模式时，服务器错误的[错误页面](errors.md#debug-mode)显示错误的消息和类型，以及panic的堆栈。关闭调试模式后，页面仅显示“服务器错误”。调试模式还可以在不重新启动的情况下获取对视图的更改。您的应用程序的`.env.example`打开调试模式以进行本地开发。

> [!WARNING]
> 生产时请务必将`APP_DEBUG`设为`false`。调试页面可以向用户显示有关应用程序的敏感详细信息。

<a name="the-base-path"></a>
## 基本路径

您的应用程序将其文件保存在`public`和`storage`目录中。要在其中之一中构建文件的路径，请使用`App`部分的`StoragePath`和`PublicPath`方法，将它们的参数连接到目录中：

```go
app := config.From(ctx).App

invoice := app.StoragePath("app", "invoices", "1234.pdf")
logo := app.PublicPath("images", "logo.svg")
```

Laravel 在应用程序的基本路径中查找这些目录，并解析您提供给[`web.File`和`web.Download`](responses.md#files)的相对路径。当您开发时，基本路径是保存`go.mod`文件的目录，无论您从哪个目录运行`laravel`或`go test`。部署的二进制文件旁边没有`go.mod`文件，因此它的基本路径是您启动它的目录。

如果进程管理器从其他地方启动您的二进制文件，请将`APP_BASE_PATH`设置为包含`public`和`storage`的目录：

```ini
APP_BASE_PATH=/var/www/app
```

可以在服务器环境变量或`.env`文件中设置`APP_BASE_PATH`。Laravel 仍从`go.mod`所在目录读取`.env`；运行部署后的二进制文件时，则从启动该程序的目录读取，而不会改从基础路径读取。

<a name="configuration-in-tests"></a>
## 测试中的配置

每个测试都有自己的配置，因此更改一个测试中的设置不会影响另一个测试。测试读取您的`.env`文件（或`.env.testing`，如果存在）并应用`tests/tests.go`中的覆盖。 [测试指南](testing.md#configuring-your-tests)列出了新应用程序开始时的覆盖。

要更改一项测试的变量，请将`laraveltest.Env`传递至`tests.New`。它适用于 Laravel 的设置和你的[自己的设置](#your-own-settings)。例如，此测试检查欢迎页面是否显示应用程序的名称：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheWelcomePageShowsTheApplicationName(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_NAME": "Bookings",
	}))

	client.Get("/").AssertOK().AssertProp("name", "Bookings")
}
```

`laraveltest.Env`仅更改您命名的变量。其他所有设置均保留`.env`和`tests/tests.go`中的值。
