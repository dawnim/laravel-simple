# 请求生命周期

- [简介](#introduction)
- [生命周期概述](#lifecycle-overview)
    - [第一步](#first-steps)
    - [HTTP/控制台内核](#http-console-kernels)
    - [服务提供者](#service-providers)
    - [路由](#routing)
    - [完成](#finishing-up)
- [关注服务提供商](#focus-on-service-providers)

<a name="introduction"></a>
## 简介

在“现实世界”中使用任何工具时，如果您了解该工具的工作原理，您会感到更加自信。应用程序开发也不例外。当您了解开发工具的功能时，您使用它们会感到更加舒适和自信。

本文档的目标是为您提供关于Laravel框架如何工作的良好、高级的概述。通过更好地了解整体框架，一切都不再那么“神奇”，您将更有信心构建您的应用程序。如果您不能立即理解所有术语，请不要灰心！只要尝试对正在发生的事情有一个基本的了解，当您探索文档的其他部分时，您的知识就会增长。

<a name="lifecycle-overview"></a>
## 生命周期概述

<a name="first-steps"></a>
### 第一步

对Laravel应用程序的所有请求的入口点是`public/index.php`文件。所有请求都通过您的 Web 服务器（Apache / Nginx）配置定向到此文件。 `index.php`文件包含的代码并不多。相反，它是加载框架其余部分的起点。

`index.php`文件加载Composer生成的自动加载器定义，然后从`bootstrap/app.php`检索Laravel应用程序的实例。 Laravel本身采取的第一个动作是创建应用程序/[服务容器](/docs/{{version}}/container)的实例。

<a name="http-console-kernels"></a>
### HTTP/控制台内核

接下来，根据进入应用程序的请求类型，使用应用程序实例的`handleRequest`或`handleCommand`方法将传入请求发送到 HTTP 内核或控制台内核。这两个内核充当所有请求流经的中心位置。现在，我们只关注 HTTP 内核，它是`Illuminate\Foundation\Http\Kernel`的一个实例。

HTTP内核定义了一个数组`bootstrappers`，该数组将在请求执行之前运行。这些引导程序配置错误处理、配置日志记录[检测应用环境](/docs/{{version}}/configuration#environment-configuration)，并执行实际处理请求之前需要完成的其他任务。通常，这些类处理内部Laravel配置，您无需担心。

HTTP 内核还负责通过应用程序的中间件堆栈传递请求。这些中间件处理读写[HTTP会话](/docs/{{version}}/session)、确定应用程序是否处于维护模式、[验证CSRF令牌](/docs/{{version}}/csrf)等等。我们很快就会详细讨论这些。

HTTP 内核的`handle`方法的方法签名非常简单：它接收`Request`并返回`Response`。将内核视为代表整个应用程序的大黑匣子。向其发送 HTTP 请求，它将返回 HTTP 响应。

<a name="service-providers"></a>
### 服务提供者

最重要的内核引导操作之一是为您的应用程序加载[服务提供商](/docs/{{version}}/providers)。服务提供者负责引导框架的所有各种组件，例如数据库、队列、验证和路由组件。

Laravel将遍历此提供者列表并实例化每个提供者。实例化提供者后，将在所有提供者上调用`register`方法。然后，一旦所有提供者都已注册，就会在每个提供者上调用`boot`方法。因此，服务提供者可能依赖于每个容器绑定在其`boot`方法执行时注册并可用。

本质上Laravel提供的每个主要功能都是由服务提供商引导和配置的。由于服务提供者引导并配置框架提供的如此多的功能，因此它们是整个Laravel引导过程中最重要的方面。

虽然该框架内部使用了数十个服务提供商，但您也可以选择创建自己的服务提供商。您可以在`bootstrap/providers.php`文件中找到您的应用程序正在使用的用户定义或第三方服务提供商的列表。

<a name="routing"></a>
### 路由

一旦应用程序启动并注册了所有服务提供商，`Request`将被交给路由器进行调度。路由器会将请求分派到路由或控制器，并运行任何特定于路由的中间件。

中间件提供了一种方便的机制来过滤或检查进入应用程序的 HTTP 请求。例如，Laravel包含一个中间件，用于验证应用程序的用户是否经过身份验证。如果用户未通过身份验证，中间件会将用户重定向到登录屏幕。但是，如果用户经过身份验证，中间件将允许请求进一步进入应用程序。有些中间件分配给应用程序内的所有路由，如`PreventRequestsDuringMaintenance`，而有些中间件只分配给特定路由或路由组。您可以通过阅读完整的[中间件文档](/docs/{{version}}/middleware)来了解更多关于中间件的知识。

如果请求通过了所有匹配的路由分配的中间件，则将执行路由或控制器方法，并且路由或控制器方法返回的响应将通过路由的中间件链发回。

<a name="finishing-up"></a>
### 完成

一旦路由或控制器方法返回响应，响应将通过路由的中间件向外传回，从而使应用程序有机会修改或检查传出响应。

最后，一旦响应通过中间件返回，HTTP 内核的`handle`方法将响应对象返回到应用程序实例的`handleRequest`，并且该方法对返回的响应调用`send`方法。 `send`方法将响应内容发送到用户的网络浏览器。我们现在已经完成了整个Laravel请求生命周期的旅程！

<a name="focus-on-service-providers"></a>
## 关注服务提供商

服务提供商确实是引导Laravel应用程序的关键。创建应用程序实例，注册服务提供者，并将请求传递给引导的应用程序。真的就是这么简单！

牢牢掌握如何通过服务提供商构建和引导Laravel应用程序非常有价值。您的应用程序的用户定义的服务提供者存储在`app/Providers`目录中。

默认情况下，`AppServiceProvider`是相当空的。该提供程序是添加应用程序自己的引导和服务容器绑定的好地方。对于大型应用程序，您可能希望创建多个服务提供程序，每个服务提供程序都针对您的应用程序使用的特定服务提供更细粒度的引导。
