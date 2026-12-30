# WebSockets

- [简介](#introduction)
    - [推送协议](#the-pusher-protocol)
- [安装](#installation)
- [配置](#configuration)
    - [应用凭证](#application-credentials)
    - [服务器地址](#server-address)
    - [传输层安全协议](#tls)
    - [允许的来源](#allowed-origins)
    - [连接超时和限制](#connection-timeouts-and-limits)
    - [客户端事件](#client-events)
    - [速率限制](#rate-limiting)
    - [为多个应用程序提供服务](#serving-multiple-applications)
- [运行服务器](#running-the-server)
    - [调试](#debugging)
- [生产](#production)

<a name="introduction"></a>
## 简介

Laravel 附带了 Reverb，这是一个本地 WebSocket 服务器，因此您可以在计算机上使用[事件广播](broadcasting.md)和 Laravel Echo 开发实时功能，而无需运行外部服务。

例如，在构建订单跟踪页面时，您可以在应用程序旁边启动 Reverb，从处理函数分派`OrderShipped`事件，并通过本地 WebSocket 连接观看更新到达您的浏览器。

该服务器用于本地开发。当您部署到生产环境时，请将您的凭据切换到[Laravel Cloud](https://laravel.com/cloud)上的托管混响。要了解如何广播事件、授权私人频道和在线频道以及使用 Echo 从浏览器订阅，请查看[广播指南](broadcasting.md)。

<a name="the-pusher-protocol"></a>
### 推送协议

Reverb 实现 Pusher 协议而不是原始 WebSocket 有线格式。因此，您不需要自己构建消息帧、重新连接处理或通道路由。 Laravel Echo、`pusher-js`和任何其他与 Pusher 兼容的客户端库都可以连接到 Reverb，无需自定义适配器，并且您可以通过仅更新环境变量从本地`reverb:start`移动到[Laravel Cloud](https://laravel.com/cloud)上的托管 Reverb。

该协议不是在各个套接字之间直接传递消息，而是围绕命名通道和客户端事件组织连接：

- **公共频道** 允许任何连接的客户端无需授权即可订阅并接收广播事件，例如部署通知或实时比分。
- **私人渠道**（`private-*`）将特定于用户的更新（例如订单状态更改）限制为授权订阅者。在 Laravel 中，您[授权私人频道](broadcasting.md#authorizing-subscriptions)在`src/routes/channels.rs`中使用单个回调返回`true`或`false`。
- **在线频道**（`presence-*`）通过跟踪当前订阅的用户建立在私人频道之上。 Reverb向每个新订阅者发送当前会员列表，并在会员加入或离开时通知其他订阅者。您可以在`src/routes/channels.rs`中[授权存在通道](broadcasting.md#authorizing-subscriptions)返回会员的详细信息，并使用 Echo 的[`useEchoPresence`](broadcasting.md#public-and-presence-channels)钩子跟踪谁在线。
- **缓存频道** （`cache-*`、`private-cache-*`和`presence-cache-*`）记住最近发布到频道的事件，并在新客户端订阅时立即重播。
- **客户端事件**  (`client-*`) 允许订阅的浏览器直接通过 Reverb 向专用或在线通道上的其他订阅者发送消息（例如键入指示符），而无需向您的应用程序发出 HTTP 请求。使用 Echo 的[`whisper`](broadcasting.md#client-events)助手发送和接收它们。

Reverb 不需要访问您的数据库或会话。当浏览器订阅私人或在线频道时，Echo 会在`POST /broadcasting/auth`处询问您的应用程序，Laravel 则用`REVERB_APP_SECRET`签署授权，以便 Reverb 可以直接验证它。您的应用程序使用相同的密钥对将广播事件发布到 Reverb 的 HTTP 请求进行签名。

<a name="installation"></a>
## 安装

本地Reverb服务器通过可选的`reverb`Cargo功能启用，该功能默认关闭，因此不运行它的应用程序不会编译其依赖项。将`reverb`添加到您的应用程序已为`Cargo.toml`中的`laravel-rust`启用的功能中：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["database-postgres", "redis", "sqs", "reverb"] }
```

启用`reverb`功能会在您的应用程序中注册`reverb:start`控制台命令。您仅需要此功能来在本地运行`reverb:start`。如果没有它，将广播发布到[Laravel Cloud](https://laravel.com/cloud)上的托管Reverb是可行的。

<a name="configuration"></a>
## 配置

Reverb 从`.env`文件中的环境变量中读取其服务器地址和应用程序设置。对于大多数本地设置，您只需要设置应用程序凭据，并且可以保留其他所有内容的默认值。

<a name="application-credentials"></a>
### 应用凭证

在浏览器或您的应用程序可以与 Reverb 通信之前，双方都需要匹配的应用程序凭据来验证 WebSocket 连接和签名的广播请求。将`REVERB_APP_ID`、`REVERB_APP_KEY`、`REVERB_APP_SECRET`添加到`.env`文件中：

```ini
REVERB_APP_ID=my-app-id
REVERB_APP_KEY=my-app-key
REVERB_APP_SECRET=my-app-secret
```

`reverb:start`读取`reverb`[广播连接](broadcasting.md#configuration)使用的相同三个变量，因此您的应用程序和本地混响服务器保持同步，而无需重复凭据。在启动服务器之前设置所有三个值，否则`reverb:start`会出错退出。

在服务器上保留`REVERB_APP_SECRET`。浏览器只需要`REVERB_APP_KEY`，您的`.env`文件将其作为`VITE_REVERB_APP_KEY`暴露给Vite。要了解如何在浏览器中启用`BROADCAST_CONNECTION=reverb`和配置 Echo，请查看[广播指南](broadcasting.md#installing-echo)。

<a name="server-address"></a>
### 服务器地址

默认情况下，Reverb 监听`0.0.0.0`和端口`8080`，因此它接受每个网络接口上的连接。如果`8080`端口已在您的机器上使用，或者您只想绑定环回，请在`.env`文件中设置`REVERB_SERVER_HOST`和`REVERB_SERVER_PORT`。

保持`REVERB_SERVER_HOST`和`REVERB_SERVER_PORT`与`REVERB_HOST`和`REVERB_PORT`不同。 `REVERB_SERVER_HOST`和`REVERB_SERVER_PORT`告诉`reverb:start`要绑定到哪个地址，而`REVERB_HOST`和`REVERB_PORT`告诉你的应用程序和浏览器连接到哪里。例如，当您的应用程序和浏览器连接到`localhost:8080`时，Reverb 可能会监听`0.0.0.0:8080`：

```ini
REVERB_SERVER_HOST=0.0.0.0
REVERB_SERVER_PORT=8080

REVERB_HOST=localhost
REVERB_PORT=8080
```

当您的本地设置需要时，您还可以在`.env`中配置两个可选服务器设置：

| 变量 | 默认 | 目的 |
| --- | --- | --- |
| `REVERB_SERVER_PATH` | 空 | 当反向代理将子路径转发到Reverb时，为每个Reverb路由添加路径前缀，例如`/reverb`。 |
| `REVERB_MAX_REQUEST_SIZE` | `10000` | 设置接受的最大HTTP API请求体Reverb，以字节为单位。较大的请求会收到`413`响应。 |

<a name="tls"></a>
### TLS

当您的本地应用程序通过 HTTPS 提供页面时，浏览器会阻止来自这些页面的不安全`ws://`连接。您可以通过将`REVERB_SERVER_TLS_CERT`指向`.env`文件中的 PEM 证书文件，直接让`reverb:start`服务`wss://`和`https://`。

您的应用程序的`reverb`广播机构信任您操作系统的证书存储，因此由本地受信任的证书颁发机构签名的证书适用于浏览器和您的应用程序。例如，您可以安装本地证书颁发机构，并使用[MK证书](https://github.com/FiloSottile/mkcert)在应用程序的根目录中生成`localhost`证书：

```shell
mkcert -install
mkcert localhost
```

`mkcert localhost`创建`localhost.pem`和`localhost-key.pem`。将`.env`中的文件指向`REVERB_SERVER_TLS_CERT`和`REVERB_SERVER_TLS_KEY`，将`REVERB_HOST`设置为证书覆盖的主机名，并将`REVERB_SCHEME`设置为`https`：

```ini
REVERB_SERVER_TLS_CERT=localhost.pem
REVERB_SERVER_TLS_KEY=localhost-key.pem

REVERB_HOST=localhost
REVERB_SCHEME=https
```

使用`REVERB_SCHEME=https`，Echo 通过`wss://`连接，并且您的应用程序通过`https://`发布广播。当设置`REVERB_SERVER_TLS_CERT`时，`reverb:start`在其端口上仅接受 TLS 连接，并在启动时打印`Reverb running at wss://…`。

相对路径根据应用程序的基本路径进行解析，并且证书文件可能包含服务器证书之后的中间证书。仅当私钥位于单独文件中时才需要`REVERB_SERVER_TLS_KEY`。当`REVERB_SERVER_TLS_KEY`未设置时，`reverb:start`从证书文件中读取密钥。如果证书文件没有密钥，`reverb:start`会退出并显示错误，告诉您设置`REVERB_SERVER_TLS_KEY`。

<a name="allowed-origins"></a>
### 允许的来源

默认情况下，Reverb 接受来自任何来源（`*`）的 WebSocket 连接。如果您想在本地开发时镜像更严格的源规则，请将`REVERB_APP_ALLOWED_ORIGINS`设置为以逗号分隔的主机名列表：

```ini
REVERB_APP_ALLOWED_ORIGINS=localhost,*.myapp.test
```

Reverb 将每个条目与浏览器`Origin`标头的主机名进行比较，因此列出主机名而不是带有方案或端口的完整 URL。 `*`通配符匹配主机名中的任意字符序列。例如，`*.myapp.test`允许`http://app.myapp.test:5173`，并且拒绝`https://myapp.test`和没有`Origin`标头的连接。

<a name="connection-timeouts-and-limits"></a>
### 连接超时和限制

Reverb 检查空闲连接是否仍然有效，并限制每个应用程序的消息大小和订阅。默认值适用于大多数本地开发，您可以在`.env`中覆盖其中任何一个：

| 变量 | 默认 | 目的 |
| --- | --- | --- |
| `REVERB_APP_PING_INTERVAL` | `60` | 在Reverb对连接执行 ping 操作之前，连接可能会保持静默秒数。如果连接再次保持沉默那么长时间，Reverb将关闭它。 |
| `REVERB_APP_ACTIVITY_TIMEOUT` | `30` | 浏览器在发送 ping 之前等待未收到Reverb消息的秒数。 |
| `REVERB_APP_MAX_MESSAGE_SIZE` | `10000` | 浏览器可以发送的最大 WebSocket 消息（以字节为单位）。 |
| `REVERB_APP_MAX_CONNECTIONS` | 无限制 | 应用程序的最大同时打开 WebSocket 连接数。 |
| `REVERB_APP_MAX_CHANNELS_PER_CONNECTION` | `1000` | 单个浏览器连接可以同时订阅的最大频道数。 |

<a name="client-events"></a>
### 客户端事件

当浏览器发送[客户端事件](broadcasting.md#client-events)（例如使用 Echo 的`whisper`方法键入指示符）时，Reverb 会将这些`client-`事件直接转发给频道上的其他订阅者。 `REVERB_APP_ACCEPT_CLIENT_EVENTS_FROM`变量控制哪些连接可以发送它们：

- `members`（默认）：仅允许订阅频道的连接发送客户端事件。在在线状态通道上，Reverb 会附加发送者的在线状态`user_id`，因此浏览器无法冒充其他成员。
- `all`：允许任何打开的连接发送客户端事件，即使它没有订阅通道。
- `none`：禁用客户端事件并回复每个错误。

例如，要关闭本地应用程序的客户端事件，请将`.env`中的变量设置为`none`：

```ini
REVERB_APP_ACCEPT_CLIENT_EVENTS_FROM=none
```

<a name="rate-limiting"></a>
### 速率限制

Reverb 可以限制每个浏览器连接在一个时间窗口内可以发送的消息数量。默认情况下速率限制是关闭的，您可以在测试前端如何处理受限制的连接时在`.env`中打开它：

```ini
REVERB_APP_RATE_LIMITING_ENABLED=true
REVERB_APP_RATE_LIMIT_MAX_ATTEMPTS=60
REVERB_APP_RATE_LIMIT_DECAY_SECONDS=60
REVERB_APP_RATE_LIMIT_TERMINATE=false
```

每个窗口在连接发送第一条消息时启动，并持续`REVERB_APP_RATE_LIMIT_DECAY_SECONDS`秒（默认为`60`）。在该窗口内，连接最多可以发送`REVERB_APP_RATE_LIMIT_MAX_ATTEMPTS`条消息（默认为`60`条）。当连接超出限制时，Reverb 会回复速率限制错误，并默认使连接保持打开状态。设置`REVERB_APP_RATE_LIMIT_TERMINATE=true`关闭连接。

<a name="serving-multiple-applications"></a>
### 为多个应用程序提供服务

环境变量配置一个应用程序，并且涵盖大多数项目。当您在计算机上并排开发两个应用程序（例如店面和管理仪表板）时，如果您在`src/config/reverb.rs`[配置文件](configuration.md#config-files)中注册第二个应用程序，则一台本地Reverb服务器可以为这两个应用程序提供服务。

从`Reverb::from_env(env)`开始，保留主应用程序的环境设置，用`App::new`构建每个额外的应用程序，调整您需要的任何字段，然后将其推送到`reverb.apps`：

```rust
// src/config/reverb.rs
use laravel::config::reverb::{App, ClientEvents, Reverb};
use laravel::config::{self, Env};

#[config::section]
fn reverb(env: &Env) -> Reverb {
    let mut reverb = Reverb::from_env(env);

    let mut admin = App::new(
        env.require::<String>("ADMIN_REVERB_APP_ID"),
        env.require::<String>("ADMIN_REVERB_APP_KEY"),
        env.require::<String>("ADMIN_REVERB_APP_SECRET"),
    );

    admin.allowed_origins = vec!["admin.myapp.test".into()];
    admin.client_events = ClientEvents::None;

    reverb.apps.push(admin);

    reverb
}
```

在`src/config/mod.rs`中声明`mod reverb;`，以便您的应用程序加载该文件。

<a name="running-the-server"></a>
## 运行服务器

启用`reverb`功能并在`.env`中设置凭据后，使用`reverb:start`命令启动本地Reverb服务器：

```shell
laravel reverb:start
```

Reverb默认监听`0.0.0.0:8080`，并在准备就绪时打印其 WebSocket URL。按`Ctrl+C`停止服务器。 Reverb退出前关闭打开的连接。

如果单次运行需要不同的主机或端口而不更改`.env`，则传递`--host`或`--port`：

```shell
laravel reverb:start --host=127.0.0.1 --port=9000
```

如果您的设置在路径前缀下提供混响，请通过`--path`覆盖该运行的`REVERB_SERVER_PATH`：

```shell
laravel reverb:start --path=/reverb
```

由于 Laravel 默认通过您的队列传递广播事件，因此请在另一个终端中与`laravel reverb:start`一起运行您的网络服务器和[队列工作进程](queues.md#running-the-worker)。运行[`laravel dev`](development.md#running-your-application-locally)会同时启动Web服务器、队列工作进程和Vite。

<a name="debugging"></a>
### 调试

默认情况下，Reverb 仅打印其启动地址。当您对错过的事件或订阅失败进行故障排除时，输入`--debug`即可观看实时服务器事件：

```shell
laravel reverb:start --debug
```

启用`--debug`后，Reverb 会打印连接的打开和关闭、频道订阅和取消订阅、耳语、已发布的事件及其收件人计数以及协议错误。

<a name="production"></a>
## 生产

`reverb:start`服务器用于本地开发。它在单个进程中运行，将所有连接和通道状态保留在内存中，并且不能跨多个服务器进行扩展。

在生产中，在[Laravel Cloud](https://laravel.com/cloud)上使用托管混响，它会为您处理 TLS 和缩放。将你的生产变量`REVERB_APP_ID`、`REVERB_APP_KEY`、`REVERB_APP_SECRET`、`REVERB_HOST`、`REVERB_PORT`和`REVERB_SCHEME`指向你的 Laravel Cloud Reverb 集群，你的应用程序将发布到它而不运行`reverb:start`。
