# 请求生命周期

- [简介](#introduction)
- [正在启动](#starting-up)
    - [创建应用程序](#creating-the-application)
    - [开机](#booting)
- [处理请求](#handling-a-request)
    - [内核](#the-kernel)
    - [全局中间件和路由](#global-middleware-and-routing)
    - [路由](#the-route)
    - [发送响应](#sending-the-response)
- [你的启动代码在哪里](#focus-on-service-providers)

<a name="introduction"></a>
## 简介

当您了解工具的工作原理时，您会对它更有信心。本指南为您提供了 Laravel 应用程序的高级概览：它是如何启动的、请求在发送到处理函数的过程中发生了什么，以及响应如何返回到浏览器。在此过程中，您将看到在哪里注册服务、添加中间件和处理错误。如果某些术语是新的，请不要担心。每个链接都链接到涵盖它的指南，整体的粗略图片就足以开始。

<a name="starting-up"></a>
## 正在启动

<a name="creating-the-application"></a>
### 创建应用程序

您在`src/app.rs`中描述您的应用程序，其中`configure`函数调用`Application::configure()`。构建器收集您的提供程序、路由、中间件和其他设置，但尚未运行任何内容。 `src/main.rs`中的`main`函数调用构建器上的`run`：

```rust
use std::process::ExitCode;

fn main() -> ExitCode {
    app::configure().run()
}
```

您的测试通过`src/testing.rs`中的`app::testing::create`构建相同的应用程序。

无论您的应用程序是在处理请求还是在运行测试，Laravel 都会按以下顺序将其组合在一起：

1. **配置。** Laravel 读取你的环境变量和`.env`文件。 [服务提供商](packages.md#service-providers)设置它们的默认值，然后[配置文件](configuration.md#config-files)运行，这样你的值就会覆盖包的值。
2. **提供程序注册。** 每个包的提供程序都会注册其服务并添加其路由、中间件、命令和其他定义。
3. **注册应用组件。** Laravel 会发现[通过`#[singleton]`和`#[bind]`声明的服务](container.md#service-functions)、监听器及命令。所有服务提供者执行完毕后，才运行`src/app.rs`中的`with_services`、`with_routing`、`with_middleware`及其他回调。
4. **Laravel 检查结果。** 错误（例如无效的环境变量、两条路由冲突或为不存在的命令安排的任务）会停止应用程序。

<a name="booting"></a>
### 开机

接下来，应用程序启动。每个提供者的`boot`方法都会运行，然后是`src/app.rs`中的`booted`回调。应用程序在服务第一个请求或运行命令之前启动一次，之后的每个请求和命令共享其[服务](container.md#services-are-shared)。如果启动钩子返回错误，应用程序将在处理任何事情之前停止。

应用启动时不会构建这些服务。第一次有组件请求某个服务时（例如处理函数声明了`Inject<T>`参数），Laravel 才创建该服务，之后复用同一实例。

应用程序启动后，`run`为其提供服务，默认为`127.0.0.1:8000`。当您命名[控制台命令](console.md)时，例如`laravel route:list`，`run`将改为运行该命令，并具有相同的配置和服务。

<a name="handling-a-request"></a>
## 处理请求

<a name="the-kernel"></a>
### 内核

每个请求首先进入 Laravel 的 HTTP 内核。对于服务器来说，内核就是整个应用程序：它接收请求并返回响应。除非请求来自[可信代理](middleware.md#trusting-proxies)，否则内核会删除转发的标头。它为请求提供了一个用于您的日志的[请求ID](logging.md#request-ids)，以及一个[上下文](context.md)，供诸如`laravel::config()`和`laravel::url::route`之类的帮助者读取。

<a name="global-middleware-and-routing"></a>
### 全局中间件和路由

接下来，请求通过全局[中间件](middleware.md)，它在每个请求上运行。它们拒绝您的应用程序不服务的主机，回答CORS请求，并修剪表单输入中的字符串。它们在路由之前运行，因此[方法欺骗](routing.md#form-method-spoofing)可以将 HTML 表单的`POST`变成您的路由期望的`PUT`或`DELETE`。

然后路由器找到与请求匹配的路由。如果没有路由匹配，Laravel 从`public/`开始提供匹配的文件。如果没有文件匹配，您的后备路由将处理该请求，或者响应是`404`。

<a name="the-route"></a>
### 路由

匹配的路由运行其中间件，然后运行其处理函数：

1. **路由文件的中间件组。** `src/routes/web.rs`中的路由运行`web`[中间件组](middleware.md#laravels-default-middleware)中的中间件，解密cookie，启动会话，并检查CSRF令牌。您的应用程序还将`HandleInertiaRequests`添加到`web`组，该组与您的Inertia页共享数据。 `src/routes/api.rs`中的路由改为运行`api`中间件组，在您添加一些中间件之前，该中间件组没有中间件，因此API路由没有会话或cookie。
2. **路由自己的中间件。** 这些是路由或包含它的路由组的[您分配的中间件](middleware.md#assigning-middleware-to-routes)，例如`Authenticate`。
3. **处理函数。** 它执行应用程序的工作并返回响应。

<a name="sending-the-response"></a>
### 发送响应

响应以相反的顺序通过路由的中间件传回，因此每个人都可以检查或更改它。当处理函数返回错误或panic时，Laravel [呈现错误](errors.md)首先作为响应。然后，路由的中间件会看到一个普通的响应，例如`404`或`500`页面，与处理函数成功时相同。

如果中间件失败或出现紧急情况，内核也会将其转换为错误响应。一个失败的请求永远不会导致服务器瘫痪。最后，内核记录请求及其状态和持续时间并发送响应。

<a name="focus-on-service-providers"></a>
## 你的启动代码在哪里

包通过服务提供者参与上述每个步骤，服务提供者添加其服务、路由、中间件和命令，并可以在应用程序启动时检查其设置。您的应用程序不需要自己的提供程序，因为`src/app.rs`具有相同的钩子，例如`with_services`和`booted`，并且它们总是在每个包的提供程序之后运行。将您的应用程序自己的启动代码放在那里。

如果您编写了一个想要发布并与社区共享的Laravel Rust包，您将使用服务提供程序来设置其默认配置，添加其路由、中间件和命令，并执行应用程序在`src/app.rs`中执行的任何其他操作。 [包开发指南](packages.md#service-providers)向您展示如何操作，并列出每个构建器及其对应的`src/app.rs`。
