# 实时通信

网站、PWA、iOS 和 Android App、微信小程序与管理后台共用 Reverb 网关。以私信为例，发送方通过 HTTP 写入消息，接收方收到 WebSocket 事件后，按会话权限读取内容。私信正文保存在数据库中，断线期间的消息可以补取。

```mermaid
sequenceDiagram
    participant A as 发送方
    participant API as Go 应用
    participant Q as 广播队列
    participant WS as 实时网关
    participant B as 接收方
    B->>WS: 建立 WebSocket 连接
    WS-->>B: 返回 socket_id
    B->>API: 携带登录令牌、socket_id 和频道名申请授权
    API-->>B: 返回订阅签名
    B->>WS: 订阅个人频道
    A->>API: 发送私信
    API->>Q: 保存后投递变更事件
    Q->>WS: 通过内网发布事件
    WS-->>B: 提示会话有更新
    B->>API: 获取未读数和会话内容
    API-->>B: 返回当前账号可见的消息
```

## 验证实时连接

1. 按[快速开始](./quickstart.md)启动本地服务。默认配置使用数据库队列，单个网关无需 Redis。执行 `curl -fsS http://127.0.0.1:8080/up` 检查网关。
2. 在两个独立浏览器会话登录不同的论坛账号。打开开发者工具的「网络」面板，检查 `/app/{key}` 握手返回 `101`，`/api/broadcasting/auth` 返回 `200`。
3. 从一个账号打开对方主页并发送私信。另一个账号的未读数应随即变化，打开会话核对内容。在 App 和[微信小程序](./mobile.md#wechat)前台重复测试。
4. 将小程序切到后台，从网站再发一条私信。切回小程序，确认重新建立连接、订阅个人频道并更新未读数。

[系统通知](./mobile.md#push)由队列独立投递。网站和 PWA 使用 Web Push，原生 App 使用 GoRush。微信小程序在前台接收实时消息。

## 网关地址与连接来源 {#gateway}

[主站示例](./operations.md#site)用同一域名提供 HTTPS 和 WSS。以下设置分别决定网关监听、服务端发布和客户端连接。

| 使用者 | 配置 | 示例 |
| --- | --- | --- |
| 网关进程 | `REVERB_SERVER_HOST`、`REVERB_SERVER_PORT` | `127.0.0.1:8080` |
| 广播队列 | `REVERB_SCHEME`、`REVERB_HOST`、`REVERB_PORT` | 通过 `http://127.0.0.1:8080/apps/` 发布 |
| 网站、后台与 PWA | `REVERB_PUBLIC_URL` | `https://tealisle.com`，客户端连接 `wss://tealisle.com/app/{key}` |
| Capacitor | `VITE_REVERB_URL`、`VITE_REVERB_APP_KEY` | `https://tealisle.com` 和服务端的 `REVERB_APP_KEY` |
| Taro 微信小程序 | `TARO_APP_REVERB_URL`、`TARO_APP_REVERB_APP_KEY` | `wss://tealisle.com` 和服务端的 `REVERB_APP_KEY` |

应用在渲染网页时注入公钥和网关地址。未设置 `REVERB_PUBLIC_URL` 时，网页沿用内部发布地址。生产环境应明确设置公开地址，避免浏览器连接到内网。App 和小程序在构建时读取配置，变更后需要重新构建。客户端自行拼接 `/app/{key}`。

网关单独校验连接来源。以下配置允许主站及两个正式版 App 的 WebView 连接。

```dotenv
REVERB_APP_ALLOWED_ORIGINS=tealisle.com,capacitor://localhost,https://localhost
```

使用其他域名或调试构建时，按实际 `Origin` 调整。`REVERB_APP_SECRET` 仅供服务端签名，不写入网页或 App。

## 频道授权 {#channels}

社区各端通过 `POST /api/broadcasting/auth` 申请签名，管理后台使用 `POST /admin/broadcasting/auth`。下表使用服务端注册的频道名。

| 频道 | 订阅条件 | 事件 |
| --- | --- | --- |
| `admin.{id}` | 当前管理员本人 | 后台聊天、通知、导出状态 |
| `user.{unique_id}` | 当前论坛用户本人 | 私信、互动通知、已读状态 |
| `bbs.community` | 已登录的论坛用户 | 版块、主题和聊天广场开关变更 |
| `bbs.lobby` | 已登录且聊天广场开放 | 广场消息变更 |

网站、PWA 和 App 用 [Laravel Echo](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts) 订阅。微信小程序用 [Taro.connectSocket](https://github.com/dawnim/laravel-simple/blob/main/mini/src/realtime.ts) 直接连接网关。查看网络请求时，个人频道名带 `presence-` 前缀，如 `presence-user.8203701`。订阅成功后再加入 `private-bbs.community`，进入已开放的聊天广场时才加入 `private-bbs.lobby`。

[频道路由](https://github.com/dawnim/laravel-simple/blob/main/routes/channels.go)校验账号并返回订阅签名。[应用入口](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go)通过 `a.UserSession` 校验论坛会话，通过 `a.PrivateChannel` 限定个人连接可以加入的私有频道。新增私有频道时，同步更新这两处规则。

[聊天广场的在线名单](./forum.md#lobby)来自个人频道。`GET /api/bbs/lobby/online?page=1` 按 `presence-user.` 前缀查询，返回总人数和每页最多 30 人的资料。单网关直接查询 Reverb，多网关从 Redis 合并各节点的在线账号。同一用户打开多个页面只计一次，后台账号使用独立频道。

### 版块图标更新示例

[版块处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/boards.go)在保存后调用以下代码。

```go
return actions.Changed(ctx, "bbs.boards.changed", b.ID)
```

[事件定义](https://github.com/dawnim/laravel-simple/blob/main/events/forum.go)将变更发到 `bbs.community`。[前端订阅](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts)收到 `.bbs.boards.changed` 后递增 `boardVersion`，触发版块列表刷新。

## 部署多个网关 {#scaling}

```mermaid
flowchart TD
    A[广播队列] --> B[内网网关入口]
    B --> C[Redis 发布与订阅]
    C --> D[网关 A]
    C --> E[网关 B]
    D --> F[浏览器与 PWA]
    E --> G[App]
    E --> H[微信小程序]
```

1. 按[多机部署](./operations.md#multiple-hosts)分配节点。每个网关使用独立的 `ADMIN_NODE_ID` 和可从内网访问的监听地址。
2. 网关共用 Reverb 凭据和 Redis，将 `REVERB_SCALING_ENABLED` 设为 `true`。同一环境使用相同的 `REVERB_SCALING_CHANNEL`，例如 `forum:production:reverb`。测试环境另设频道。
3. 各网关运行 `./app admin:start --only=ws`。通过内部 `/up` 检查后，将节点加入负载均衡。广播队列通过 `REVERB_HOST` 指向内网入口。
4. 在「运维管理 → 服务监控 → 实时节点」核对连接数和订阅数。让两个账号分别连接不同网关，验证跨节点私信。

## 排查消息延迟

| 现象 | 优先检查 |
| --- | --- |
| 握手未返回 `101` | 公开地址、TLS 证书、反向代理是否保留 `/app/{key}` 和升级请求头 |
| 网页正常，只有 App 连不上 | 安装包内的地址、公钥和 WebView 来源。若授权请求失败，再查 API 跨域配置和登录令牌 |
| 小程序能读帖子，收不到实时事件 | 检查微信后台的 `socket` 合法域名、WSS 地址与公钥，再检查个人频道的授权响应 |
| 消息每隔十几秒才更新 | 论坛在连接离线时每 12 秒尝试同步。检查个人频道是否已成功订阅 |
| 所有在线用户都收不到事件 | [广播队列](./queue.md)是否积压，消费者能否访问内部发布地址 |
| 同节点正常，跨节点收不到 | 各网关的 Redis 连接、分发开关和频道名称 |
