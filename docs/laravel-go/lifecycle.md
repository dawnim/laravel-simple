# 请求生命周期

- [简介](#introduction)
- [正在启动](#starting-up)
    - [创建应用程序](#creating-the-application)
    - [运行命令](#running-a-command)
- [处理请求](#handling-a-request)
    - [内核](#the-kernel)
    - [全局中间件和路由](#global-middleware-and-routing)
    - [路由](#the-route)
    - [发送响应](#sending-the-response)
- [正在关闭](#shutting-down)
- [你的启动代码在哪里](#where-your-startup-code-goes)

<a name="introduction"></a>
## 简介

了解工具的运行方式，有助于更有把握地使用它。本指南介绍 Laravel 应用如何启动、请求到达处理函数前经历哪些步骤，以及响应如何返回浏览器。你也会看到应该在哪里构建服务、添加中间件和处理错误。初次阅读只需掌握整体流程，遇到陌生术语时可通过文中的链接查阅对应章节。

<a name="starting-up"></a>
## 正在启动

<a name="creating-the-application"></a>
### 创建应用程序

您在`bootstrap/app.go`中描述您的应用程序，其中`Options`函数返回`laravel.Options`值。这些选项列出了您的路由、中间件、迁移、命令和其他设置，但尚未运行任何内容。 `main.go`中的`main`函数将它们传递给`laravel.Run`：

```go
func main() {
	laravel.Run(bootstrap.Options())
}
```

构建应用前，`laravel.Run` 会将 `.env` 文件中的变量复制到进程环境中。因此在 `services.New` 执行时，依赖库已经可以通过 `os.Getenv` 读取这些变量。

您的测试通过`tests/tests.go`中的`tests.New`函数从相同的选项构建相同的应用程序。

无论您的应用程序是在处理请求还是在运行测试，Laravel 都会按以下顺序将其组合在一起：

1. **配置。**  Laravel 找到你的应用程序的根目录，从环境中读取你的[配置](configuration.md)和你的`.env`文件，并运行你的[`Configure`](configuration.md#changing-laravels-configuration)函数（如果有的话），用于环境变量不能很好地保存的设置，例如第二个数据库。
2. **包注册。**  您的每个[包](packages.md)都会看到您的最终配置并添加其路由、中间件、视图、迁移和命令。
3. **您的应用程序注册。**  如果您在`bootstrap/app.go`中提供`Register`函数，Laravel 在您的包之后调用它，以便您可以使用`app.Env()`添加自定义存储后端、邮件程序、队列连接或 OAuth 提供商。然后 Laravel 构建它的[默认中间件](middleware.md#laravels-default-middleware)，让你的包更改列表，并将它们传递给你的`Middleware`函数，所以你的更改是最后的。 `routes/`中的路由文件在包裹路由之后运行。 Laravel 还准备了您的配置描述的[数据库](database.md)、缓存、会话和队列，尽管它在第一次查询之前不会连接到数据库。
4. **Laravel 检查结果。**  错误（例如无效的环境变量或响应同一请求的两条路由）会停止应用程序。 Laravel 立即列出所有问题，并且`laravel.Run`打印它们并在应用程序接受单个请求之前退出。

最后，Laravel 调用`services.New`，它会构建您的应用程序自己的[服务](services.md)，例如它调用的 API 的客户端。它构建它们一次，从那时起每个请求、任务和命令都共享它们。

Laravel 不会在全局变量中保留应用程序的任何状态。相反，它将应用程序放在它运行的每个请求、任务和命令的[上下文](context.md)中。这就是为什么每个测试都可以构建自己的应用程序，具有自己的路由、会话和配置，并与其他测试并行运行。

<a name="running-a-command"></a>
### 运行命令

应用构建完成后，`laravel.Run` 将应用的日志记录器设为 `slog` 的默认记录器，再从命令行读取命令名称。

如果没有命令名称，`laravel.Run`运行`serve`，默认在`127.0.0.1:8000`上为您的应用程序提供服务。当您命名[控制台命令](console.md)（例如`laravel route:list`）或您的应用程序定义的命令时，`laravel.Run`将使用相同的配置、数据库和服务运行该命令。

<a name="handling-a-request"></a>
## 处理请求

<a name="the-kernel"></a>
### 内核

每个请求首先进入 Laravel 的 HTTP 内核。 Go 的 HTTP 服务器用标准的`*http.Request`调用你的应用程序，内核将其包装在[`web.Request`](requests.md)中。仅当请求来自[可信代理](middleware.md#trusting-proxies)时，内核才会从`X-Forwarded-*`标头中读取访问者的地址和方案。它为请求提供日志的[请求ID](logging.md#request-ids)，并从路径中删除尾部斜杠，因此`/users/`到达`/users`的路由。它还将应用程序放在请求的[上下文](context.md#where-each-context-comes-from)中，因此您传递的代码`r`可以到达您的配置、数据库和服务。

如果你的应用程序有[健康路由](routing.md#the-health-route)，例如`/up`，内核会在任何中间件运行之前回答它。

<a name="global-middleware-and-routing"></a>
### 全局中间件和路由

接下来，请求通过全局[中间件](middleware.md)，它在每个请求上运行。它们添加安全标头，拒绝应用程序不服务的主机，回答 CORS 请求，并修剪表单输入中的字符串。它们在路由之前运行，因此[方法欺骗](routing.md#form-method-spoofing)可以将 HTML 表单的`POST`变成您的路由期望的`PUT`或`DELETE`。

然后路由器找到与请求匹配的路由。如果路由与路径匹配，但均不接受请求的方法，则响应为`405`。如果根本没有路由匹配，Laravel 会从`public/`处提供匹配文件。如果两者都没有匹配的文件，则您的[后备路由](routing.md#fallback-routes)处理该请求，或者响应是`404`。

<a name="the-route"></a>
### 路由

一旦 Laravel 有了路由，路由的[超时](routing.md#timeouts)开始，请求通过路由的中间件，然后是它的处理函数：

1. **路由文件的中间件组。** `routes/web.go` 中的路由运行 `web` [中间件组](middleware.md#laravels-default-middleware)，负责解密 Cookie、启动会话并校验 CSRF 令牌。应用还在 `bootstrap/app.go` 中为 `web` 组添加会话认证和 Inertia 中间件。`routes/api.go` 中的路由则使用 `api` 中间件组。
2. **路由自己的中间件。**  这些是路由或包含它的路由组的[您分配的中间件](middleware.md#assigning-middleware-to-routes)，例如`auth.Authenticate`。
3. **处理函数。**  Laravel 首先读取请求的主体，因此格式错误或[太大](routing.md#request-limits)的主体在您的代码看到它之前就会失败。然后你的[处理函数](handlers.md)完成你的应用程序的工作并返回`*web.Response`。

<a name="sending-the-response"></a>
### 发送响应

响应以相反的顺序通过路由的中间件传回，因此每个中间件都可以检查或更改其状态、标头和 cookie。当处理函数返回`web.Fail(err)`或发生panic时，Laravel 首先响应[呈现错误](errors.md)。然后，路由的中间件会看到一个普通的响应，例如`404`或`500`页面，与处理函数成功时相同。

如果中间件失败或出现panic，Laravel 也会将其转换为错误响应。一个失败的请求永远不会导致服务器瘫痪。

最外层中间件返回后，内核按顺序执行已注册的 [`laravel.OnFinish` 回调](context.md#finish-callbacks)，然后写入响应。此时会话已经保存，随后才开始发送[流式响应](responses.md#streamed-responses)或文件。最后，内核执行处理函数通过 [`r.AfterResponse`](context.md#running-work-after-the-response) 注册的函数，并记录请求的状态和耗时。

<a name="shutting-down"></a>
## 正在关闭

当服务器收到`SIGTERM`，或者您按Ctrl+C，它将停止接受新连接，关闭打开的[事件流](responses.md#event-streams)，并等待`SERVER_SHUTDOWN_TIMEOUT`（默认20秒）请求、[周期性任务](tasks.md#ticks)和[背景工作](context.md#background-work)完成，然后运行标记为`RunOnShutdown`的刻度。要了解更多信息，请查看部署指南的[优雅地停下来](deployment.md#stopping-gracefully)部分。

<a name="where-your-startup-code-goes"></a>
## 你的启动代码在哪里

包通过其`Register`方法参与上述每个步骤，该方法添加其路由、中间件、服务和命令，并且可以在应用程序启动时[检查他们的设置](packages.md#checks-at-startup)。你的应用程序不需要自己的包，因为`bootstrap/app.go`中的选项具有相同的钩子，例如`Configure`，`Register`，`Middleware`和`Services`，并且Laravel总是在每个包之后应用它们。将您的应用程序自己的启动代码放在那里。

如果您编写了一个要发布并与社区共享的 Laravel 包，您将实现`Register`来从环境中读取包的设置，添加其路由、中间件和命令，并执行您的应用程序在`bootstrap/app.go`中执行的任何其他操作。 [包开发指南](packages.md)向您展示了如何操作。
