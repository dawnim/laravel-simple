# 安装

- [认识 Laravel](#meet-laravel)
- [创建应用程序](#creating-an-application)
    - [安装 Laravel CLI](#installing-the-laravel-cli)
    - [创建您的应用程序](#creating-your-application)
    - [数据库和迁移](#databases-and-migrations)
    - [运行应用程序](#running-the-application)
- [在生产环境中运行](#running-in-production)
    - [健康检查](#health-checks)
- [部署到 Laravel Cloud](#deploying-to-laravel-cloud)
- [后续步骤](#next-steps)

<a name="meet-laravel"></a>
## 认识 Laravel

> [!WARNING]
> Laravel Rust 目前处于 Beta 阶段。1.0 之前的版本可能会对 API 和配置作出不向后兼容的变更。

Laravel Rust是全栈 Web 应用框架。它提供路由、中间件、会话、数据库工具、队列和测试辅助工具，让你可以专注于业务开发。

Laravel 基于[Axum](https://docs.rs/axum)与[Tokio](https://tokio.rs)构建，采用全异步架构。少量线程即可处理成千上万个并发请求；某个请求等待数据库或其他服务时，其余请求仍可继续。在此基础上，Laravel 提供身份认证、数据验证、队列、邮件、通知和广播等全栈功能。

<a name="creating-an-application"></a>
## 创建应用

在创建第一个 Laravel 应用程序之前，请在您的计算机上安装Rust、Node.js 和 Git。

Laravel 需要Rust 1.99 或更高版本。如果尚未安装Rust，请使用Rust的官方安装工具[rustup](https://rustup.rs)：

```shell
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
```

在 Windows 上，请从[rustup.rs](https://rustup.rs)下载安装程序。如果您已经有Rust，请运行`rustup update`以获取最新的稳定版本。

您的应用程序的前端是使用 Node.js 构建的。从[Node.js 网站](https://nodejs.org/en/download)下载 LTS 版本，它提供适用于 macOS 和 Windows 的图形安装程序。大多数机器已经安装了 Git。如果您的没有，请从[Git 网站](https://git-scm.com/downloads)下载。

<a name="installing-the-laravel-cli"></a>
### 安装 Laravel CLI

Laravel CLI 创建新应用程序并运行应用程序的命令。在 macOS 和 Linux 上，使用以下命令安装它：

```shell
curl -fsSL https://laravel.com/install.sh | sh
```

在 Windows 上，请在 PowerShell 中运行以下命令：

```powershell
powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"
```

安装程序将`laravel`命令放入`~/.laravel/bin`中，并将该目录添加到`PATH`中，因此在使用之前打开一个新终端。当新版本的 CLI 发布时，`laravel new`会告诉您并为您提供更新。

#### 解决 PATH 冲突

[Laravel Herd](https://herd.laravel.com)和旧的基于 Composer 的 Laravel 安装程序还提供了`laravel`命令。如果您已安装，请打开一个新终端并检查您的 shell 首先找到哪个可执行文件文件：

```shell
laravel --version
```

输出应以`Laravel CLI`开头。如果打印不同的安装程序版本，则`PATH`上的`~/.laravel/bin`之前会出现另一个目录。您可以通过在 macOS 和 Linux 上运行`which -a laravel`或在 Windows 上的 PowerShell 中运行`Get-Command laravel -All`来检查`PATH`上的每个`laravel`二进制文件。

要将新的 Laravel CLI 首先放在 macOS 和 Linux 上，请将安装程序添加到 shell 配置文件中的`PATH`行（例如`~/.zshrc`或`~/.bashrc`）移至任何 Herd 或 Composer `PATH`条目下方。如果您使用 Composer 安装了旧版安装程序并且不再需要它，您也可以使用`composer global remove laravel/installer`将其删除。在 Windows 上，将`%USERPROFILE%\.laravel\bin`移动到用户`Path`环境变量中的 Herd 或 Composer 目录上方。然后打开一个新的终端并再次运行`laravel --version`进行确认。

<a name="creating-your-application"></a>
### 创建您的应用程序

现在用`laravel new`创建您的应用程序。当询问您要使用哪种语言时，选择Rust。如果您想跳过该问题（例如在脚本中），请跳过`--rust`：

```shell
laravel new example-app
cd example-app
```

CLI 将新应用程序下载到`example-app`目录中，创建其`.env`文件，安装其前端依赖项并编译它，因此您的第一个命令立即启动。您的新应用程序设置有[Inertia](inertia.md)、React、TypeScript、Tailwind 和[Vite Plus](https://viteplus.dev/)。

CLI 还会生成您的应用程序的加密密钥，并将其设置为`.env`中的`APP_KEY`。此密钥会加密您的 cookie 和会话，因此请保密。稍后若要更改，请按照[钥匙旋转指南](encryption.md#gracefully-rotating-encryption-keys)进行操作。

您的`.env`文件保存在您的计算机和服务器之间更改的设置，例如数据库 URL 和 API 密钥。由于它保存着您的秘密，因此请勿将其提交给源代码控制。 [配置指南](configuration.md)覆盖`.env`和`src/config/`中的配置文件。

> [!NOTE]
> 无论您如何称呼您的项目，您的应用程序的库始终命名为`app`，因此您的导入以`app::`开头。要重命名您的项目，请更改`Cargo.toml`的`[package]`部分中的`name`。

<a name="databases-and-migrations"></a>
### 数据库和迁移

您的应用程序将其用户、队列任务和其他数据存储在数据库中，因此请在启动应用程序之前进行设置。新应用程序默认使用 PostgreSQL，我们建议针对您计划在生产中运行的同一数据库进行开发，以便您的查询、迁移和测试的行为方式相同。默认情况下，你的`.env`文件连接到名为`laravel`的本地 PostgreSQL 数据库：

```ini
DB_CONNECTION=postgres
DATABASE_URL=postgres://postgres@127.0.0.1/laravel
```

> [!NOTE]
> 如果您本地尚未安装 PostgreSQL，[DBngin](https://dbngin.com/)（macOS 和 Windows）和[Postgres.app](https://postgresapp.com/)（macOS）让您只需点击几下即可启动本地 PostgreSQL 服务器。

您可以更改这些默认值以适合您的数据库。 [数据库指南](database.md#configuration)详细介绍了这些设置。然后从应用程序目录运行[迁移](migrations.md)来创建`users`、`sessions`和队列表：

```shell
laravel migrate
```

如果数据库尚不存在，`migrate`会提议创建它。

您可以改用 SQLite 或 MySQL。在`Cargo.toml`中，将`laravel-rust`上的`database-postgres`特征替换为`database-sqlite`或`database-mysql`。然后点`.env`到你的数据库：

```ini
DB_CONNECTION=sqlite
DATABASE_URL=sqlite://storage/app/database.sqlite?mode=rwc
```

`?mode=rwc`选项告诉 SQLite 在应用程序第一次连接时创建该文件。您的应用程序的[迁移](migrations.md)适用于每个受支持的数据库。

<a name="running-the-application"></a>
### 运行应用程序

接下来，使用`laravel dev`启动您的应用程序，这会同时启动您的应用程序、队列工作器和 Vite Plus：

```shell
laravel dev
```

应用程序启动后，在浏览器中访问`http://127.0.0.1:8000`即可看到其欢迎页面。当您更改Rust代码或`.env`文件时，您的应用程序将重建并重新启动，并且服务器恢复后浏览器中的页面将刷新。

Vite运行时，你的前端编辑内容会通过热重载的方式出现在浏览器中，并且当你在`resources/views/`中编辑模板时，页面会刷新。

您的应用程序有自己的控制台命令，例如`route:list`，其中[列出您的路由](routing.md#listing-your-routes)。从应用程序的目录或其中的任何目录通过`laravel`运行它们。 CLI 首先编译您的应用程序，并且仅在构建失败时显示编译器的输出：

```shell
laravel route:list
```

要查看应用程序拥有的每个命令，请运行`laravel list`。

要检查前端的格式、lint 规则和类型，请运行`npm run check`。要应用它可以进行的修复，请运行`npm run check:fix`。

<a name="running-in-production"></a>
## 在生产环境中运行

当您准备好查看应用程序在生产中如何运行时，停止 Vite，构建前端资源并在发布模式下运行应用程序：

```shell
npm run build
cargo run --release
```

如果使用Inertia[服务器端渲染](https://inertiajs.com/docs/v3/advanced/server-side-rendering)，请设置`INERTIA_SSR=true`并用`npm run build:ssr`来构建。然后与您的应用程序一起运行`node bootstrap/ssr/app.js`。

当您准备好将应用程序放在服务器上时，[部署指南](deployment.md)将引导您在生产中构建、配置和运行它。

> [!WARNING]
> 部署前请确认`APP_ENV`为`production`、`APP_DEBUG`为`false`。打开调试模式后，服务器错误会呈现一个页面，其中包含错误、错误原因、路由和请求，供任何人查看。

<a name="health-checks"></a>
### 健康检查

负载均衡器和正常运行时间监视器通常需要一种方法来判断您的应用程序是否正在运行。您的应用程序在`/up`处回答这些健康检查，一旦您的应用程序开始，它就会响应`200`。该路由已在`src/app.rs`中注册，您可以在此处更改其路径：

```rust
.with_routing(|routing, _| {
    routing
        .web(routes::web::routes)
        .api(routes::api::routes)
        .health("/up");
})
```

将您的负载均衡器或监控服务指向此 URL。 [路由指南](routing.md#the-health-route)涵盖了健康路径检查的内容。

<a name="deploying-to-laravel-cloud"></a>
## 部署到 Laravel Cloud

当您准备好将Laravel Rust应用程序置于真实用户面前时，[Laravel Cloud](https://laravel.com/cloud)是运行它的最佳位置。 Laravel Cloud 是 Laravel 背后团队提供的完全托管的部署平台。每次您推送到 Git 时，它都会部署您的应用程序，包括：

- [自动缩放](https://laravel.com/cloud/docs/compute#autoscaling)跟随您的流量，[缩放至零](https://laravel.com/cloud/docs/compute#scale-to-zero)当您的应用程序空闲时，因此您只需为您使用的内容付费
- [预览环境](https://laravel.com/cloud/docs/preview-environments)对于每个拉取请求
- 管理[MySQL](https://laravel.com/cloud/docs/resources/databases/laravel-mysql)和[Postgres](https://laravel.com/cloud/docs/resources/databases/postgres)数据库以及[Valkey](https://laravel.com/cloud/docs/resources/caches/valkey)缓存
- [托管队列](https://laravel.com/cloud/docs/queues) 其工作进程随着等待的工作而扩展
- [对象存储](https://laravel.com/cloud/docs/resources/object-storage)您的应用程序文件
- 已管理[WebSocket 服务器](https://laravel.com/cloud/docs/resources/websockets)

要部署您的应用程序，[开始使用 Laravel Cloud](https://laravel.com/cloud)。

<a name="next-steps"></a>
## 后续步骤

现在您的应用程序正在运行，您可能想知道接下来要学习什么。从这些指南开始，了解 Laravel 应用程序如何组合在一起：

- [开发环境](development.md)
- [配置](configuration.md)
- [目录结构](structure.md)
- [请求生命周期](lifecycle.md)

一旦您熟悉了基础知识，您就可以开始构建了。这些指南将引导您完成大多数应用程序首先使用的部分，从定义路由和验证输入到存储数据和测试您的工作：

- [路由](routing.md)
- [数据验证](validation.md)
- [数据库](database.md)
- [模型](models.md)
- [Inertia](inertia.md)
- [测试](testing.md)
