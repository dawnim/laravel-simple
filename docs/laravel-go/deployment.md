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

应用面向用户上线前，需要构建生产版本、配置生产环境，并确保服务器、队列工作进程和调度器持续运行。本指南逐步介绍这些操作。如果希望免去自行管理服务器的工作，可以直接阅读[Laravel Cloud](#deploying-to-laravel-cloud)一节；这是快速发布和扩缩 Laravel Go 应用的方式。

<a name="building-for-production"></a>
## 生产环境构建

您的应用程序编译为单个二进制文件，其中内置了迁移、数据填充器和[视图](views.md)。首先构建前端资源，然后构建二进制文件：

```shell
npm run build
go build -o app .
```

`go build`将二进制文件写入应用程序目录中的`app`。如果您的服务器运行与您的机器不同的操作系统或处理器，例如 x86 服务器上的 Linux，而您在 Mac 上工作，则在构建时设置`GOOS`和`GOARCH`：

```shell
GOOS=linux GOARCH=amd64 go build -o app .
```

如果您使用Inertia的[服务器端渲染](inertia.md#server-side-rendering)，请改为使用`npm run build:ssr`构建，并在生产环境中设置`INERTIA_SSR=true`。

<a name="what-goes-on-the-server"></a>
## 服务器上发生了什么

二进制文件包含 Go 代码、视图和[译文](localization.md)。应用在运行时还会读取一些目录，请将以下目录放在服务器上与二进制文件相同的位置。

- `public/`，保存`npm run build`写入`public/build/`的资源
- `storage/`，您的应用程序写入的内容，例如用于上传和日志文件
- `bootstrap/ssr/`、如果使用服务端渲染

从应用程序的目录（包含`public/`和`storage/`的目录）启动二进制文件。如果您的流程管理器从其他地方启动它，请将[`APP_BASE_PATH`](configuration.md#the-base-path)设置为您的应用程序的目录。

> [!NOTE]
> 本地`storage/`目录属于一台服务器，许多主机在每次部署时都会删除它。在生产中，请将上传保留在[Laravel Cloud对象存储](filesystem.md#laravel-cloud-object-storage)或[S3兼容磁盘](filesystem.md#s3-compatible-disks)中。

<a name="environment-configuration"></a>
## 环境配置

您的生产环境需要自己的设置，可以在应用程序目录的`.env`文件中，也可以在主机的环境变量中。当两者设置相同的变量时，Laravel 使用主机的值。至少，设置这些：

```ini
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:...
APP_URL=https://example.com
DATABASE_URL=postgres://app:secret@db.internal/example
```

在生产中使用与在您的机器上不同的密钥。在[Laravel Cloud](#deploying-to-laravel-cloud)，Cloud 为每个环境生成一个单独的密钥。在自己的服务器上，用`./app key:generate --show`生成一个。随着您的应用程序的增长，[配置指南](configuration.md)将向您展示如何添加您自己的设置并在代码中的任何位置读取它们。

> [!WARNING]
> 生产环境请将`APP_DEBUG`设为`false`。开启调试模式后，任何人访问服务器错误页都能看到错误详情和 panic 调用栈。

<a name="running-the-server"></a>
## 运行服务器

运行不带参数的二进制文件来为您的应用程序提供服务：

```shell
./app
```

服务器默认监听`127.0.0.1:8000`，只有你自己的机器才能到达。在容器中或服务器必须接受来自其他计算机的连接的任何地方，请改为监听每个接口：

```ini
SERVER_HOST=0.0.0.0
SERVER_PORT=8000
```

在进程管理器（例如 systemd 或容器平台）下运行服务器，因此它会随计算机一起启动，并在停止时重新启动。要部署新版本，请替换二进制文件并重新启动该过程。

<a name="stopping-gracefully"></a>
### 优雅地停下来

当你的进程管理器用`SIGTERM`停止旧服务器时（或者当你按 Ctrl+C 时），Laravel 会停止接受新连接，并给正在进行的请求一些时间来完成。服务器最多等待 20 秒。要更改该限制，请将`SERVER_SHUTDOWN_TIMEOUT`设置为略低于进程管理器在终止进程之前等待的时间的秒数，以便服务器首先自行退出：

```ini
SERVER_SHUTDOWN_TIMEOUT=30
```

如果超出限制后请求仍在运行，Laravel 会取消该请求的上下文并返回`503`。

当服务器停止时，它会立即关闭您的[事件流](responses.md#event-streams)，以便浏览器重新连接到新服务器。您的[周期性任务](tasks.md#ticks)停止开始新的运行，任何标记为`RunOnShutdown`的勾号将在请求和正在进行的[背景工作](context.md#background-work)完成后运行最后一次。

<a name="behind-a-load-balancer"></a>
### 在负载均衡器后面

大多数生产服务器都位于处理 HTTPS 的负载均衡器后面。告诉 Laravel 信任`bootstrap/app.go`中的负载均衡器，因此`r.IP()`返回访问者的地址，并且您的应用程序生成的 URL 以`https://`开头：

```go
// bootstrap/app.go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.TrustedProxies = []string{"10.0.0.0/8"}
},
```

不确定要在该列表中添加什么？中间件指南的[信任代理](middleware.md#trusting-proxies)部分解释了要列出哪些地址，以及何时可以安全地信任每个代理。

<a name="health-checks"></a>
### 健康检查

负载均衡器和正常运行时间监视器通常需要一种方法来判断您的应用程序是否正在运行。您的申请在`/up`处得到答复，一旦您的申请开始，它就会以`200`答复。将负载均衡器的运行状况检查指向此 URL。如果`/up`与您的其中一条路由冲突，或者您的负载均衡器需要另一条路径，[路由指南](routing.md#the-health-route)将向您展示如何更改它。

<a name="limiting-connections"></a>
### 限制连接

默认情况下，Laravel 最多同时接受 8,192 个 TCP 连接，包括空闲的长连接和已打开的[事件流](responses.md#event-streams)，避免流量突增耗尽服务器内存。达到上限后，新连接会等待现有连接关闭。如果接收请求头超过 10 秒，Laravel 会关闭连接。如果连续 60 秒未收到新的请求体数据，Laravel 会结束该请求。

默认值适用于大多数应用程序，尽管您可以使用`SERVER_MAX_CONNECTIONS`环境变量进行调整：

```ini
SERVER_MAX_CONNECTIONS=2048
```

降低内存受限服务器（例如 512 MB 容器）的限制，或者如果您的应用程序同时打开数千个长期连接，则提高该限制。您也可以设置`SERVER_MAX_CONNECTIONS=0`来取消限制。

在不稳定的移动网络上传输大文件时，请求体上传可能长时间暂停。可以使用 `SERVER_BODY_TIMEOUT` 延长等待时间，单位为秒。

```ini
SERVER_BODY_TIMEOUT=120
```

设置 `SERVER_BODY_TIMEOUT=0` 会取消这一限制。当客户端停止发送请求体时，连接将一直占用到请求[超时](routing.md#timeouts)。Laravel 在匹配路由前读取表单请求体，路由超时无法覆盖这段时间。除非前置代理已设置限制，否则建议保留该超时。

<a name="running-migrations"></a>
## 运行迁移

在新版本开始服务请求之前，运行您的[数据库迁移](migrations.md)作为每次部署的一部分。在生产中，`migrate`要求您在运行之前确认，因此在部署脚本中传递`--force`：

```shell
./app migrate --force
```

如果部署到多台服务器，请从一台服务器或部署步骤运行`migrate`。 Laravel 在迁移时持有数据库锁，因此如果两个服务器同时运行，每个迁移仍会运行一次。在[Laravel Cloud](#deploying-to-laravel-cloud)上，将`./app migrate --force`放入您的部署命令中，无论您拥有多少个实例，云都会为每个部署运行一次它们。

<a name="queue-workers-and-the-scheduler"></a>
## 队列工作进程和调度程序

如果您的应用程序调度[队列任务](queues.md)，请在进程管理器下、服务器旁边至少运行一个队列工作程序：

```shell
./app queue:work
```

工作线程运行它所构建的代码，因此在每次部署时重新启动工作线程，就像您重新启动服务器一样。替换二进制后运行`./app queue:restart`。每个任务线程完成其正在运行的任务并退出，并且您的进程管理器使用新的二进制文件再次启动每个任务线程。要了解更多信息，请查看队列指南的[在生产中运行工作进程](queues.md#running-workers-in-production)部分。

如果您的应用程序有[计划任务](scheduling.md)，请添加一个每分钟运行调度程序的 cron 条目：

```cron
* * * * * cd /path/to/app && ./app schedule:run >> /dev/null 2>&1
```

如果您的日程安排有[亚分钟任务](scheduling.md#sub-minute-tasks)，请在替换二进制文件后运行`./app schedule:interrupt`，这样已经重复它们的`schedule:run`就会停止，而不是运行之前的构建直到该分钟结束。

<a name="deploying-to-laravel-cloud"></a>
## 部署到 Laravel Cloud

[Laravel Cloud](https://laravel.com/cloud)是来自 Laravel 背后团队的完全托管平台，它是发布和扩展 Laravel Go 应用程序的最佳方式。推送到 Git，云会构建您的应用程序、运行您的迁移并推出新版本，无需停机。

云负责处理生产中最难做好的部分：

- [自动缩放](https://laravel.com/cloud/docs/compute#autoscaling)跟随您的流量，[缩放至零](https://laravel.com/cloud/docs/compute#scale-to-zero)当您的应用程序空闲时，因此您只需为您使用的内容付费
- [预览环境](https://laravel.com/cloud/docs/preview-environments)对于每个拉取请求
- 管理[MySQL](https://laravel.com/cloud/docs/resources/databases/laravel-mysql)和[Postgres](https://laravel.com/cloud/docs/resources/databases/postgres)数据库以及[Valkey](https://laravel.com/cloud/docs/resources/caches/valkey)缓存
- [托管队列](https://laravel.com/cloud/docs/queues) 其工作进程随着等待的工作而扩展
- 内置的[调度程序](https://laravel.com/cloud/docs/scheduled-tasks)运行您的计划任务，即使它已缩放到零，也能按时唤醒您的应用程序
- [对象存储](https://laravel.com/cloud/docs/resources/object-storage)您的应用程序文件
- 已管理[WebSocket 服务器](https://laravel.com/cloud/docs/resources/websockets)
- HTTPS，全局[边缘网络](https://laravel.com/cloud/docs/network)、[日志](https://laravel.com/cloud/docs/logs)、[指标](https://laravel.com/cloud/docs/metrics/overview)，无需配置

您不需要为 Cloud 配置 Laravel。当你的应用程序在那里启动时，它会监听云端给它的地址和端口，所以你不用设置`SERVER_HOST`或`SERVER_PORT`，而是[信任 Cloud 的代理](middleware.md#trusting-proxies)。云还为每个环境生成单独的`APP_KEY`。创建云环境时，将前端和 Go 构建添加到其构建命令，并将迁移添加到其部署命令：

```shell
# Build commands
npm ci && npm run build
go build -o app .

# Deploy commands
./app migrate --force
```

云运行您的二进制文件来为您的应用程序提供服务。对于队列任务，设置`QUEUE_CONNECTION=cloud`以使用Cloud的[管理队列](queues.md#laravel-cloud)。对于[事件广播](broadcasting.md)，使用云的托管混响而不是在生产中运行本地[`reverb:start`](websockets.md)服务器。

应用程序日志、计划的命令输出和报告的服务器错误会自动传输到云端的[日志](https://laravel.com/cloud/docs/logs)页面。

云也运行你的[计划任务](scheduling.md)，无需管理 cron 条目。在您的环境的应用程序集群上启用 **调度程序**  开关，如 Cloud 的[计划任务指南](https://laravel.com/cloud/docs/scheduled-tasks)所示，并且 Cloud 每分钟运行`schedule:run`一次。当您的环境运行多个实例时，用[`OnOneRunner`](scheduling.md#running-on-one-runner)标记只运行一次的任务，并将`CACHE_STORE`设置为每个实例共享的存储，例如`database`。

要部署您的第一个应用程序，[开始使用 Laravel Cloud](https://laravel.com/cloud)。
