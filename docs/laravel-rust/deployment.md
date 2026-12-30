# 部署

- [简介](#introduction)
- [生产环境构建](#building-for-production)
- [服务器上发生了什么](#what-goes-on-the-server)
- [环境配置](#environment-configuration)
- [运行服务器](#running-the-server)
    - [优雅地停下来](#stopping-gracefully)
    - [在负载均衡器后面](#behind-a-load-balancer)
    - [健康检查](#health-checks)
    - [限制连接](#limiting-connections)
- [运行迁移](#running-migrations)
- [队列工作进程和调度程序](#queue-workers-and-the-scheduler)
- [部署到 Laravel Cloud](#deploying-to-laravel-cloud)

<a name="introduction"></a>
## 简介

向用户发布应用时，需要构建生产版本、提供生产环境，并持续运行服务器、队列工作进程和调度器。本指南逐步介绍这些操作。如果希望免去服务器管理，可直接阅读[Laravel Cloud](#deploying-to-laravel-cloud)，了解如何快速发布和扩展Laravel Rust应用。

<a name="building-for-production"></a>
## 生产环境构建

您的应用程序编译为单个二进制文件，并内置了迁移。以发布模式构建它，并与其一起构建您的前端资源：

```shell
cargo build --release
npm run build
```

Cargo将二进制写入`target/release/`，以您的项目命名，例如`target/release/example-app`。发布版本比开发版本需要更长的时间，但运行速度要快得多，因此请始终部署发布版本。

如果使用Inertia[服务器端渲染](https://inertiajs.com/docs/v3/advanced/server-side-rendering)，请改为`npm run build:ssr`构建，并在生产环境中设置`INERTIA_SSR=true`。

<a name="what-goes-on-the-server"></a>
## 服务器上发生了什么

该二进制文件保存了您的Rust代码，但您的应用程序在运行时仍然会读取一些目录。将它们放在服务器上的二进制文件旁边：

- `public/`，保存`npm run build`写入`public/build/`的资源
- `resources/views/`，保存着你的[视图](views.md)以及每个页面渲染的根视图
- `storage/`，您的应用程序写入的内容，例如用于上传和日志文件
- `bootstrap/ssr/`、如果使用服务端渲染

从应用程序的目录（包含`public/`、`resources/`和`storage/`的目录）启动二进制文件。如果您的流程管理器从其他地方启动它，请将[`APP_BASE_PATH`](configuration.md#the-base-path)设置为您的应用程序的目录。

> [!NOTE]
> 本地`storage/`目录属于一台服务器，许多主机在每次部署时都会删除它。在生产中，请将上传保留在[Laravel Cloud对象存储](filesystem.md#laravel-cloud-object-storage)或[S3兼容磁盘](filesystem.md#s3-compatible-disks)中。

<a name="environment-configuration"></a>
## 环境配置

您的生产环境需要自己的设置，可以在服务器上的`.env`文件中，也可以在主机的环境变量中。至少，设置这些：

```ini
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:...
APP_URL=https://example.com
DATABASE_URL=postgres://app:secret@db.internal/example
```

在生产中使用与在您的机器上不同的密钥。在[Laravel Cloud](#deploying-to-laravel-cloud)处，每个环境都会自动获得自己的密钥。在自己的服务器上，用`./example-app key:generate --show`生成一个。随着您的应用程序的增长，[配置指南](configuration.md)将向您展示如何添加您自己的设置并在代码中的任何位置读取它们。

> [!WARNING]
> 生产时请务必将`APP_DEBUG`设为`false`。打开调试模式后，服务器错误会呈现一个页面，其中包含错误、错误原因、路由和请求，供任何人查看。

<a name="running-the-server"></a>
## 运行服务器

运行不带参数的二进制文件来为您的应用程序提供服务：

```shell
./example-app
```

服务器默认监听`127.0.0.1:8000`。在容器中或服务器必须接受来自其他计算机的连接的任何地方，请改为监听每个接口：

```ini
SERVER_HOST=0.0.0.0
SERVER_PORT=8000
```

在进程管理器（例如 systemd 或容器平台）下运行服务器，因此它会随计算机一起启动，并在停止时重新启动。要部署新版本，请替换二进制文件并重新启动该过程。

<a name="stopping-gracefully"></a>
### 优雅地停下来

当你的进程管理器用`SIGTERM`停止前一个服务器时（或者当你按 Ctrl+C 时），Laravel 会停止接受新连接，并给正在进行的请求一些时间来完成。 `SERVER_SHUTDOWN_TIMEOUT`控制服务器等待的时间，默认20秒。超时到期后仍在运行的任何请求都会收到`503`响应。保持该值短于进程管理器的终止宽限期，以便服务器在终止之前干净地退出。

关闭期间，[事件流](responses.md#event-streams)立即关闭，以便浏览器重新连接到新实例。 [周期性任务](tasks.md#ticks)停止安排新的运行，任何标记为`run_on_shutdown`的勾号将在活动请求和[背景工作](tasks.md#managed-background-work)完成后执行最后一次。

<a name="behind-a-load-balancer"></a>
### 在负载均衡器后面

大多数生产服务器都位于处理 HTTPS 的负载均衡器后面。告诉 Laravel 信任它，因此`request.ip()`返回客户端的地址，并且您的应用程序生成的 URL 以`https://`开头：

```rust
// src/app.rs
.with_middleware(|middleware, _| {
    middleware.trust_proxies(["10.0.0.0/8"]);
})
```

不确定要在该列表中添加什么？中间件指南的[信任代理](middleware.md#trusting-proxies)部分可帮助您找到负载均衡器的地址，并解释何时可以安全地信任每个代理。

<a name="health-checks"></a>
### 健康检查

负载均衡器和正常运行时间监视器通常需要一种方法来判断您的应用程序是否正在运行。您的申请在`/up`处得到答复，一旦您的申请开始，它就会以`200`答复。将负载均衡器的运行状况检查指向此 URL。如果`/up`与您的其中一条路由冲突，或者您的负载均衡器需要另一条路径，[路由指南](routing.md#the-health-route)将向您展示如何更改它。

<a name="limiting-connections"></a>
### 限制连接

默认情况下，Laravel 最多接受 8,192 个并发 TCP 连接（包括空闲的保持活动连接和打开的[事件流](responses.md#event-streams)），因此突然的流量高峰或缓慢的客户端泛滥不会耗尽服务器的内存。一旦服务器达到该限制，新连接就会等待，直到打开的连接关闭。

默认值适用于大多数应用程序，尽管您可以使用`SERVER_MAX_CONNECTIONS`环境变量进行调整：

```ini
SERVER_MAX_CONNECTIONS=2048
```

降低内存受限服务器（例如 512 MB 容器）的限制，或者如果您的应用程序同时打开数千个长期连接，则提高该限制。您也可以设置`SERVER_MAX_CONNECTIONS=0`来取消限制。

<a name="running-migrations"></a>
## 运行迁移

在新版本开始服务请求之前，运行您的[数据库迁移](migrations.md)作为每次部署的一部分。在生产中，`migrate`要求您在运行之前确认，因此在部署脚本中传递`--force`：

```shell
./example-app migrate --force
```

如果您部署到多台服务器，请仅从其中一台运行`migrate`。在[Laravel Cloud](#deploying-to-laravel-cloud)上，您不需要自己安排：将`example-app migrate --force`放入您的部署命令中，无论您有多少个实例，云都会为每个部署运行一次它们。

<a name="queue-workers-and-the-scheduler"></a>
## 队列工作进程和调度程序

如果您的应用程序调度[队列任务](queues.md)，请在进程管理器下、服务器旁边至少运行一个队列工作进程：

```shell
./example-app queue:work
```

工作线程运行其编译时使用的代码，因此在每次部署时重新启动工作线程，就像重新启动服务器一样。

如果您的应用程序有[计划任务](scheduling.md)，请添加一个每分钟运行调度程序的 cron 条目：

```shell
* * * * * cd /path/to/example-app && ./example-app schedule:run >> /dev/null 2>&1
```

如果您的日程安排有[亚分钟任务](scheduling.md#sub-minute-tasks)，则在新构建到位后运行`schedule:interrupt`，这样已经重复它们的`schedule:run`就会停止，而不是运行之前的构建直到该分钟结束：

```shell
./example-app schedule:interrupt
```

<a name="deploying-to-laravel-cloud"></a>
## 部署到 Laravel Cloud

[Laravel Cloud](https://laravel.com/cloud)是来自 Laravel 背后团队的完全托管平台，它是发布和扩展Laravel Rust应用程序的最佳方式。推送到 Git，云会构建您的应用程序、运行您的迁移并推出新版本，无需停机。

云负责处理生产中最难做好的部分：

- [自动缩放](https://laravel.com/cloud/docs/compute#autoscaling)跟随您的流量，[缩放至零](https://laravel.com/cloud/docs/compute#scale-to-zero)当您的应用程序空闲时，因此您只需为您使用的内容付费
- [预览环境](https://laravel.com/cloud/docs/preview-environments)对于每个拉取请求
- 管理[MySQL](https://laravel.com/cloud/docs/resources/databases/laravel-mysql)和[Postgres](https://laravel.com/cloud/docs/resources/databases/postgres)数据库以及[Valkey](https://laravel.com/cloud/docs/resources/caches/valkey)缓存
- [托管队列](https://laravel.com/cloud/docs/queues) 其工作进程随着等待的工作而扩展
- 内置的[调度程序](https://laravel.com/cloud/docs/scheduled-tasks)运行您的计划任务，即使它已缩放到零，也能按时唤醒您的应用程序
- [对象存储](https://laravel.com/cloud/docs/resources/object-storage)您的应用程序文件
- 已管理[WebSocket 服务器](https://laravel.com/cloud/docs/resources/websockets)
- HTTPS，全局[边缘网络](https://laravel.com/cloud/docs/network)、[日志](https://laravel.com/cloud/docs/logs)、[指标](https://laravel.com/cloud/docs/metrics/overview)，无需配置

Laravel 已经知道如何在云上运行。当你的应用程序在那里启动时，它会监听云端给它的地址和端口，无需设置`SERVER_HOST`或`SERVER_PORT`，每个环境都有自己的`APP_KEY`。创建云环境时，将前端构建添加到其构建命令中，并将迁移添加到其部署命令中：

```shell
# Build commands
cargo build --release
npm ci && npm run build

# Deploy commands
example-app migrate --force
```

云运行您的二进制文件来为您的应用程序提供服务。对于队列任务，启用`sqs`功能并设置`QUEUE_CONNECTION=cloud`以使用Cloud的[管理队列](queues.md#laravel-cloud)。对于[广播](broadcasting.md)，使用云托管的Reverb而不是在生产中运行本地[`reverb:start`](websockets.md)服务器。

应用程序日志、计划的命令输出和报告的服务器错误会自动传输到云端的[日志](https://laravel.com/cloud/docs/logs)页面。

云也运行你的[计划任务](scheduling.md)，无需管理 cron 条目。在您的环境的应用程序集群上启用 **调度程序** 开关，如 Cloud 的[计划任务指南](https://laravel.com/cloud/docs/scheduled-tasks)所示，并且 Cloud 每分钟运行`schedule:run`一次。当您的环境运行多个实例时，用[`on_one_runner`](scheduling.md#running-on-one-runner)标记只运行一次的任务，并将`CACHE_STORE`设置为每个实例共享的存储，例如`database`。

要部署您的第一个应用程序，[开始使用 Laravel Cloud](https://laravel.com/cloud)。
