# Reverb

- [简介](#introduction)
- [安装](#installation)
- [配置](#configuration)
    - [申请凭证](#application-credentials)
    - [允许的来源](#allowed-origins)
    - [附加应用](#additional-applications)
    - [SSL](#ssl)
- [运行服务器](#running-server)
    - [调试](#debugging)
    - [正在重启](#restarting)
- [监控](#monitoring)
- [在生产中运行Reverb](#production)
    - [打开文件](#open-files)
    - [事件循环](#event-loop)
    - [网络服务器](#web-server)
    - [港口](#ports)
    - [流程管理](#process-management)
    - [缩放](#scaling)
- [事件](#events)

<a name="introduction"></a>
## 简介

[Laravel Reverb](https://github.com/laravel/reverb)将超快且可扩展的实时 WebSocket 通信直接引入您的Laravel应用程序，并提供与Laravel现有的[事件广播工具](/docs/{{version}}/broadcasting)套件的无缝集成。

<a name="installation"></a>
## 安装

您可以使用`install:broadcasting` Artisan命令安装Reverb：

```shell
php artisan install:broadcasting
```

<a name="configuration"></a>
## 配置

在幕后，`install:broadcasting` Artisan命令将运行`reverb:install`命令，这将使用一组合理的默认配置选项安装Reverb。如果您想进行任何配置更改，可以通过更新Reverb的环境变量或更新`config/reverb.php`配置文件来实现。

<a name="application-credentials"></a>
### 申请凭证

为了建立到Reverb的连接，必须在客户端和服务器之间交换一组Reverb“应用程序”凭据。这些凭据在服务器上配置，用于验证来自客户端的请求。您可以使用以下环境变量定义这些凭据：

```ini
REVERB_APP_ID=my-app-id
REVERB_APP_KEY=my-app-key
REVERB_APP_SECRET=my-app-secret
```

<a name="allowed-origins"></a>
### 允许的来源

您还可以通过更新`config/reverb.php`配置文件的`apps`部分中的`allowed_origins`配置值的值来定义客户端请求的来源。来自未在您允许的来源中列出的来源的任何请求都将被拒绝。您可以使用`*`允许所有来源：

```php
'apps' => [
    [
        'app_id' => 'my-app-id',
        'allowed_origins' => ['laravel.com'],
        // ...
    ]
]
```

<a name="additional-applications"></a>
### 附加应用

通常，Reverb为其安装的应用程序提供 WebSocket 服务器。然而，可以使用单个Reverb安装来服务多个应用程序。

例如，您可能希望维护一个Laravel应用程序，该应用程序通过Reverb为多个应用程序提供 WebSocket 连接。这可以通过在应用程序的`config/reverb.php`配置文件中定义多个`apps`来实现：

```php
'apps' => [
    [
        'app_id' => 'my-app-one',
        // ...
    ],
    [
        'app_id' => 'my-app-two',
        // ...
    ],
],
```

<a name="ssl"></a>
### SSL

在大多数情况下，安全的 WebSocket 连接在请求被代理到您的Reverb服务器之前由上游 Web 服务器（Nginx 等）处理。

然而，有时它可能很有用，例如在本地开发期间，让Reverb服务器直接处理安全连接。如果您正在使用[Laravel 牧群](https://herd.laravel.com)安全站点功能，或者您正在使用[Laravel 代客泊车](/docs/{{version}}/valet)并已针对您的应用程序运行[安全命令](/docs/{{version}}/valet#securing-sites)，您可以使用为您的站点生成的 Herd / Valet 证书来保护您的Reverb连接。为此，请将`REVERB_HOST`环境变量设置为您站点的主机名，或者在启动Reverb服务器时显式传递主机名选项：

```shell
php artisan reverb:start --host="0.0.0.0" --port=8080 --hostname="laravel.test"
```

由于 Herd 和 Valet 域解析为`localhost`，运行上面的命令将导致您的Reverb服务器可以通过`wss://laravel.test:8080`处的安全 WebSocket 协议（`wss`）访问。

您还可以通过在应用程序的`config/reverb.php`配置文件中定义`tls`选项来手动选择证书。在`tls`个选项数组中，您可以提供[PHP的SSL上下文选项](https://www.php.net/manual/en/context.ssl.php)支持的任何选项：

```php
'options' => [
    'tls' => [
        'local_cert' => '/path/to/cert.pem'
    ],
],
```

<a name="running-server"></a>
## 运行服务器

Reverb服务器可以使用`reverb:start` Artisan命令启动：

```shell
php artisan reverb:start
```

默认情况下，Reverb服务器将在`0.0.0.0:8080`处启动，使其可以从所有网络接口访问。

如果您需要指定自定义主机或端口，可以在启动服务器时通过`--host`和`--port`选项来指定：

```shell
php artisan reverb:start --host=127.0.0.1 --port=9000
```

或者，您可以在应用程序的`.env`配置文件中定义`REVERB_SERVER_HOST`和`REVERB_SERVER_PORT`环境变量。

`REVERB_SERVER_HOST`和`REVERB_SERVER_PORT`环境变量不应与`REVERB_HOST`和`REVERB_PORT`混淆。前者指定运行Reverb服务器本身的主机和端口，而后者指示Laravel向何处发送广播消息。例如，在生产环境中，您可以将请求从端口`443`上的公共Reverb主机名路由到在`0.0.0.0:8080`上运行的Reverb服务器。在这种情况下，您的环境变量将定义如下：

```ini
REVERB_SERVER_HOST=0.0.0.0
REVERB_SERVER_PORT=8080

REVERB_HOST=ws.laravel.com
REVERB_PORT=443
```

<a name="debugging"></a>
### 调试

为了提高性能，Reverb默认不输出任何调试信息。如果您想查看通过Reverb服务器的数据流，您可以为`reverb:start`命令提供`--debug`选项：

```shell
php artisan reverb:start --debug
```

<a name="restarting"></a>
### 正在重启

由于Reverb是一个长时间运行的进程，因此如果不通过`reverb:restart` Artisan命令重新启动服务器，对代码的更改将不会反映出来。

`reverb:restart`命令确保在停止服务器之前所有连接都正常终止。如果您使用进程管理器（例如 Supervisor）运行Reverb，则在所有连接终止后，进程管理器将自动重新启动服务器：

```shell
php artisan reverb:restart
```

<a name="monitoring"></a>
## 监控

Reverb可以通过与[Laravel 脉搏](/docs/{{version}}/pulse)集成进行监控。通过启用Reverb的 Pulse 集成，您可以跟踪服务器正在处理的连接和消息的数量。

要启用集成，您首先应确保您有[安装脉冲](/docs/{{version}}/pulse#installation)。然后，将Reverb的任何记录器添加到应用程序的`config/pulse.php`配置文件中：

```php
use Laravel\Reverb\Pulse\Recorders\ReverbConnections;
use Laravel\Reverb\Pulse\Recorders\ReverbMessages;

'recorders' => [
    ReverbConnections::class => [
        'sample_rate' => 1,
    ],

    ReverbMessages::class => [
        'sample_rate' => 1,
    ],

    // ...
],
```

接下来，将每个记录器的脉冲卡添加到您的[脉冲仪表板](/docs/{{version}}/pulse#dashboard-customization)中：

```blade
<x-pulse>
    <livewire:reverb.connections cols="full" />
    <livewire:reverb.messages cols="full" />
    ...
</x-pulse>
```

通过定期轮询新更新来记录连接活动。为了确保此信息在 Pulse 仪表板上正确呈现，您必须在Reverb服务器上运行`pulse:check`守护程序。如果您在[水平缩放](#scaling)配置中运行Reverb，则应该仅在其中一台服务器上运行此守护程序。

<a name="production"></a>
## 在生产中运行Reverb

由于 WebSocket 服务器的长期运行特性，您可能需要对服务器和托管环境进行一些优化，以确保您的Reverb服务器能够有效地处理服务器上可用资源的最佳连接数。

> [!NOTE]
> [Laravel Cloud](https://cloud.laravel.com)提供由Laravel Reverb集群支持的完全托管的 WebSocket 基础设施，允许您扩展和交付Reverb启用的应用程序，而无需管理基础设施。

<a name="open-files"></a>
### 打开文件

每个 WebSocket 连接都保存在内存中，直到客户端或服务器断开连接。在 Unix 和类 Unix 环境中，每个连接都由一个文件表示。然而，操作系统和应用程序级别允许打开的文件数量通常受到限制。

<a name="operating-system"></a>
#### 操作系统

在基于 Unix 的操作系统上，您可以使用`ulimit`命令来确定允许打开的文件数量：

```shell
ulimit -n
```

该命令将显示不同用户允许的打开文件限制。您可以通过编辑`/etc/security/limits.conf`文件来更新这些值。例如，将`forge`用户的最大打开文件数更新为 10,000 个，如下所示：

```ini
# /etc/security/limits.conf
forge        soft  nofile  10000
forge        hard  nofile  10000
```

<a name="event-loop"></a>
### 事件循环

在底层，Reverb使用 ReactPHP 事件循环来管理服务器上的 WebSocket 连接。默认情况下，该事件循环由`stream_select`驱动，不需要任何额外的扩展。然而，`stream_select`通常限制为 1,024 个打开文件。因此，如果您计划处理超过 1,000 个并发连接，则需要使用不受相同限制的替代事件循环。

Reverb将自动切换至`ext-uv`供电回路（如有）。此PHP扩展可通过 PECL 安装：

```shell
pecl install uv
```

<a name="web-server"></a>
### 网络服务器

在大多数情况下，Reverb在服务器上的非面向 Web 的端口上运行。因此，为了将流量路由到Reverb，您应该配置反向代理。假设Reverb在主机`0.0.0.0`和端口`8080`上运行，并且您的服务器使用 Nginx Web 服务器，则可以使用以下 Nginx 站点配置为您的Reverb服务器定义反向代理：

```nginx
server {
    ...

    location / {
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header Scheme $scheme;
        proxy_set_header SERVER_PORT $server_port;
        proxy_set_header REMOTE_ADDR $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "Upgrade";

        proxy_pass http://0.0.0.0:8080;
    }

    ...
}
```

> [!WARNING]
> Reverb监听`/app`处的WebSocket连接并处理`/apps`处的API请求。您应该确保处理Reverb个请求的 Web 服务器可以为这两个 URI 提供服务。如果您使用[Laravel 锻造](https://forge.laravel.com)来管理您的服务器，您的Reverb服务器将默认正确配置。

通常，Web 服务器配置为限制允许的连接数量，以防止服务器过载。要将 Nginx Web 服务器上允许的连接数增加到 10,000，应更新`nginx.conf`文件的`worker_rlimit_nofile`和`worker_connections`值：

```nginx
user forge;
worker_processes auto;
pid /run/nginx.pid;
include /etc/nginx/modules-enabled/*.conf;
worker_rlimit_nofile 10000;

events {
  worker_connections 10000;
  multi_accept on;
}
```

上面的配置将允许每个进程最多生成 10,000 个 Nginx 工作线程。此外，此配置将 Nginx 的打开文件限制设置为 10,000。

<a name="ports"></a>
### 港口

基于 Unix 的操作系统通常会限制服务器上可以打开的端口数量。您可以通过以下命令查看当前允许的范围：

```shell
cat /proc/sys/net/ipv4/ip_local_port_range
# 32768	60999
```

上面的输出显示服务器最多可以处理 28,231 (60,999 - 32,768) 个连接，因为每个连接都需要一个空闲端口。虽然我们建议[水平缩放](#scaling)增加允许的连接数，但您可以通过更新服务器的`/etc/sysctl.conf`配置文件中允许的端口范围来增加可用的开放端口数。

<a name="process-management"></a>
### 流程管理

大多数情况下，您应该使用进程管理器（例如 Supervisor）来确保Reverb服务器持续运行。如果您使用 Supervisor 运行Reverb，您应该更新服务器`supervisor.conf`文件的`minfds`设置，以确保 Supervisor 能够打开处理与Reverb服务器的连接所需的文件：

```ini
[supervisord]
...
minfds=10000
```

<a name="scaling"></a>
### 缩放

如果您需要处理的连接数量超过单个服务器允许的数量，您可以水平扩展您的Reverb服务器。利用Redis的发布/订阅功能，Reverb能够管理跨多个服务器的连接。当应用程序的Reverb服务器之一收到消息时，该服务器将使用 Redis 将传入消息发布到所有其他服务器。

要启用水平缩放，您应该在应用程序的`.env`配置文件中将`REVERB_SCALING_ENABLED`环境变量设置为`true`：

```env
REVERB_SCALING_ENABLED=true
```

接下来，您应该有一个专用的中央 Redis 服务器，所有Reverb服务器都将与其通信。 Reverb将使用[为您的应用程序配置的默认 Redis 连接](/docs/{{version}}/redis#configuration)将消息发布到您所有的Reverb服务器。

一旦您启用了Reverb的扩展选项并配置了Redis服务器，您只需在能够与您的Redis服务器通信的多个服务器上调用`reverb:start`命令即可。这些Reverb服务器应放置在负载平衡器后面，该负载平衡器在服务器之间均匀分配传入请求。

<a name="events"></a>
## 事件

Reverb在连接和消息处理的生命周期内调度内部事件。您可以[监听这些事件](/docs/{{version}}/events)在管理连接或交换消息时执行操作。

以下事件由Reverb调度：

#### `Laravel\Reverb\Events\ChannelCreated`

创建通道时调度。当第一个连接订阅特定频道时，通常会发生这种情况。该事件接收`Laravel\Reverb\Protocols\Pusher\Channel`实例。

#### `Laravel\Reverb\Events\ChannelRemoved`

当通道被删除时调度。这通常发生在最后一个连接取消订阅频道时。该事件接收`Laravel\Reverb\Protocols\Pusher\Channel`实例。

#### `Laravel\Reverb\Events\ConnectionPruned`

当服务器修剪过时的连接时调度。该事件接收`Laravel\Reverb\Contracts\Connection`实例。

#### `Laravel\Reverb\Events\MessageReceived`

当从客户端连接收到消息时调度。该事件接收`Laravel\Reverb\Contracts\Connection`实例和原始字符串`$message`。

#### `Laravel\Reverb\Events\MessageSent`

当消息发送到客户端连接时调度。该事件接收`Laravel\Reverb\Contracts\Connection`实例和原始字符串`$message`。
