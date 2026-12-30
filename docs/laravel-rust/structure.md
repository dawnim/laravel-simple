# 目录结构

- [简介](#introduction)
- [根目录](#the-root-directory)
    - [`resources`目录](#the-resources-directory)
    - [`storage`目录](#the-storage-directory)
    - [`tests`目录](#the-tests-directory)
- [`src`目录](#the-src-directory)
    - [配置您的应用程序](#configuring-your-application)
    - [路由、处理函数和中间件](#routes-handlers-and-middleware)
    - [模型](#models)
    - [配置文件](#config-files)
    - [控制台命令和时间表](#console-commands-and-the-schedule)
    - [事件和监听器](#events-and-listeners)
    - [添加您自己的模块](#adding-your-own-modules)

<a name="introduction"></a>
## 简介

新的 Laravel 应用程序已经为您的路由、处理函数、模型和页面组件提供了位置，因此您、您的队友以及与您一起编写代码的代理知道在哪里可以找到每个部分。

当您工作时，会出现一些 Git 忽略的路径：`target/`、`node_modules/`中Cargo的构建输出、Vite 构建到`public/build/`中的资源、`bootstrap/ssr/`中的 SSR 包以及您的`.env`文件。

<a name="the-root-directory"></a>
## 根目录

| 路径 | 它包含什么 |
| --- | --- |
| `Cargo.toml` | 您的项目名称、依赖项以及框架的[Cargo 特点](database.md#drivers)，例如数据库驱动程序。 |
| `build.rs` | 添加迁移时重建应用程序，因为您的迁移会编译到二进制文件中。 |
| `.env` | 您的[环境配置](configuration.md#environment-configuration)，例如您的数据库URL和加密密钥。 |
| `package.json` | 你的前端依赖和npm脚本，例如`npm run dev`。 |
| `vite.config.ts` | Vite 的配置：它的插件、前端的入口点以及`npm run check`适用的格式和 lint 规则。 |
| `database/migrations/` | 您的[迁移](migrations.md)，每次更改一个Rust个文件。 |
| `database/seeders/` | 你的[数据填充器](seeding.md)，用行填充数据库。 |
| `src/` | 您的申请是[Rust 代码](#the-src-directory)。 |
| `resources/` | 你的[前端的源码](#the-resources-directory)，比如页面组件和样式。 |
| `public/` | 您的应用程序按原样使用的文件，例如`favicon.ico`和`public/build/`中的资源。 |
| `storage/` | [您的应用程序写入的文件](#the-storage-directory)运行时，例如上传和日志。 |
| `bootstrap/ssr/` | `npm run build:ssr`构建的[服务器端渲染](inertia.md#server-side-rendering)包。 |
| `tests/` | 你的[测试](#the-tests-directory)。 |

您可以在`Cargo.toml`的`[package]`部分重命名您的项目。不过，保留`[lib]`名称`app`，因为 Laravel 和您的测试通过该名称找到您的代码，如`use app::models::User`中所示。

<a name="the-resources-directory"></a>
### `resources`目录

`resources`目录存放你的前端源码，Vite将其构建到`public/build/`中：

| 路径 | 它包含什么 |
| --- | --- |
| `resources/js/app.tsx` | 您的前端入口点，从Inertia开始。 |
| `resources/js/pages/` | 您的[Inertia](inertia.md)页组件。处理函数按名称渲染一个，因此`inertia::render("Welcome", ...)`渲染`Welcome.tsx`。 `Error.tsx`呈现您的应用程序的[错误页面](inertia.md#error-pages)。 |
| `resources/views/app.html` | [根视图](inertia.md#the-root-view)，每个页面呈现的 HTML 文档。您的另一个[视图](views.md)也位于`resources/views`中。 |
| `resources/css/app.css` | 您的风格，导入 Tailwind。 |
| `resources/images/` | 您的页面导入的图像。 Vite 将它们与您的其他资源捆绑在一起。 |

<a name="the-storage-directory"></a>
### `storage`目录

`storage`目录保存着你的应用程序写入的文件，Git 会忽略里面的内容。 `storage/app/`用于您的应用程序保留的文件，例如上传或 SQLite 数据库。 `public`[磁盘](filesystem.md)将其文件存储在`storage/app/public`中，而Laravel[为他们服务](filesystem.md#the-public-disk)将其文件存储在`/storage`中，因此用户可以从`/storage/avatars/1.png`中下载存储在`avatars/1.png`中的头像。 `local`盘保存`storage/app/private`中的私人文件。

在生产中，您通常会将上传存储在对象存储中，因此每个服务器都会看到相同的文件，并且它们在重新部署后仍然存在。 [Laravel Cloud对象存储](filesystem.md#laravel-cloud-object-storage)开箱即用，没有额外的Cargo功能，您还可以通过启用 Laravel 的`s3`功能来使用任何[S3兼容磁盘](filesystem.md#s3-compatible-disks)。

当您使用`daily`[日志通道](logging.md#channels)时，`storage/logs/`保存日志文件。默认情况下，日志会转到标准错误，因此该目录将保持为空，直到您更改该设置。

<a name="the-tests-directory"></a>
### `tests`目录

`tests`目录保存着你的[测试](testing.md)。 Cargo将其中的每个文件编译为一个单独的crate，具体取决于您的应用程序，因此测试只能看到模块`src/lib.rs`声明`pub`。你的应用程序从两个开始：`welcome.rs`测试欢迎页面，`api.rs`测试`/api/version`路由。用`cargo test`运行它们。正如[刷新数据库](testing.md#refreshing-the-database)所解释的，他们需要一个 PostgreSQL 数据库。

<a name="the-src-directory"></a>
## `src`目录

您的大部分代码都位于`src`中，每种代码都有一个模块，例如`routes`用于您的路由文件，`models`用于您的模型。

<a name="configuring-your-application"></a>
### 配置您的应用程序

`src/app.rs`配置您的应用程序。它的`configure`功能会注册您的迁移、您的包的[服务提供商](packages.md#service-providers)、您的[认证](authentication.md)守卫、您的路由文件和您的[中间件](middleware.md)。每当您注册新内容时，您都会回到它。

`src/main.rs`运行该配置。如果没有参数，它会为您的应用程序提供服务，并且使用命令名称（例如`laravel migrate`），它会运行[控制台命令](console.md)。

`src/testing.rs`从相同的`configure`函数开始，因此您的测试运行您发布的应用程序。它调用`for_testing`来读取`.env.testing`或`.env`，应用您的测试环境覆盖，并启用`refresh_database`，这为每个测试提供了自己的数据库。 `#[laravel::test]`调用其`create`函数，因此在那里添加仅测试覆盖，如[配置您的测试](testing.md#configuring-your-tests)所述。

`src/lib.rs`声明您的应用程序的模块，如[添加您自己的模块](#adding-your-own-modules)所述。

<a name="routes-handlers-and-middleware"></a>
### 路由、处理函数和中间件

`src/routes`目录存放着你的路由文件。大多数路由属于`web.rs`，其路由以会话、加密cookie、[CSRF保护](csrf.md)和Inertia运行。 `api.rs`中的路由是无状态的，Laravel 在其 URI 中添加`/api`前缀，因此`api.rs`中的`/version`路由在`/api/version`处响应。 `channels.rs`决定谁可以订阅您的私人信息和状态[广播频道](broadcasting.md)。 [路由](routing.md#the-default-route-files)详细介绍了路由文件。

路由指向[处理函数](handlers.md)，`src/http/handlers`中的异步函数将请求转换为响应。为每个资源提供自己的模块，例如`handlers::posts`用于列出、显示和存储帖子的路由。 `src/http/middleware`保存您的[中间件](middleware.md)，包括`HandleInertiaRequests`，每页都有[共享数据](inertia.md#shared-data)，以及您可以替换的示例`#[middleware]`功能。

<a name="models"></a>
### 模型

`src/models`目录保存着你的[模型](models.md)。模型是一种读取和写入数据库表之一的结构。您的应用程序从其`users`表的`User`模型开始，[认证](authentication.md)用于登录用户。

<a name="config-files"></a>
### 配置文件

`src/config`目录保存着你的[配置文件](configuration.md#config-files)。大多数设置来自您的`.env`文件，因此新应用程序只有三个：`database.rs`用于您的数据库连接，`cors.rs`用于[跨域请求](routing.md#cors)，`services.rs`用于[你自己的部分](configuration.md#your-own-config-sections)，例如您的Sentry DSN。当您需要更改环境变量无法表达的内容时，例如添加缓存存储，您可以在此处添加文件。

<a name="console-commands-and-the-schedule"></a>
### 控制台命令和时间表

`src/console`目录保存着你的[控制台命令](console.md#writing-commands)。 `src/console/mod.rs`声明每个命令的文件并保存你的[时间表](scheduling.md)。

您的应用程序以`inspire.rs`中的示例`inspire`命令开始，当您运行`laravel inspire`时，该命令会打印鼓舞人心的报价，以及每小时运行一次的计划。它可以向您显示命令的形状，因此您可以在编写自己的命令后将其删除。将其`mod`行及其日程表条目也从`src/console/mod.rs`中删除。

<a name="events-and-listeners"></a>
### 事件和监听器

`src/events`目录保存你的[事件](events.md)，描述你的应用程序所做的事情的结构，例如`UserRegistered`。 `src/listeners`目录保存着对其做出响应的`#[listener]`函数。例如，`send_welcome_email`听众可能会向每个新用户发送电子邮件。您的应用程序从`ExampleEvent`和`handle_example`中的每一个开始，以显示它们的形状。

<a name="adding-your-own-modules"></a>
### 添加您自己的模块

随着应用程序的增长，您将编写应用程序还没有模块的代码。为每种类型提供自己的模块。这些是常见的：

| 模块 | 它包含什么 |
| --- | --- |
| `src/jobs/` | 你的[队列任务](queues.md#creating-jobs)。 |
| `src/mail/` | 你的[可邮寄的](mail.md#writing-mailables)。 |
| `src/notifications.rs` | 你的[通知](notifications.md#writing-notifications)。 |
| `src/policies/` | 你的[授权策略](authorization.md#writing-policies)。 |
| `src/services/` | 您的[服务](container.md)，已注册到[`#[singleton]`或`#[bind]`](container.md#service-functions)。 |
| `src/features.rs` | 你的[功能开关](feature-flags.md#defining-features)。 |

在`src/lib.rs`中声明每个新模块，并在该模块的`mod.rs`中声明其文件。这个`jobs`模块在`src/jobs/send_welcome_email.rs`中承担`SendWelcomeEmail`的工作：

```rust
// src/lib.rs
pub mod jobs;
```

```rust
// src/jobs/mod.rs
mod send_welcome_email;

pub use send_welcome_email::SendWelcomeEmail;
```

当您的测试需要其项目时，例如您的测试检查已分派的任务，请声明模块`pub`。您的应用程序保持`console`私有，因为测试按名称运行命令。

您还可以将较大的功能分组到其自己的模块中，而不是将其拆分到基于种类的目录中。例如，`src/services/`适用于独立的 API 客户端，而`src/billing/`模块可以将其支付客户端、配置部分、中间件和队列任务集中在一处。

Laravel 会通过任何声明的模块中的属性找到您的命令、计划、监听器、任务、服务、功能标志和配置部分，因此您无需将它们注册到`src/app.rs`中。 Rust不过，仅编译您声明的模块。如果您忘记了`mod`行，Rust会跳过该文件而不发出警告，并且其中不会运行任何内容。
