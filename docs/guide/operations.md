# 部署与维护

一个域名即可提供论坛、管理后台、API 和 WebSocket 服务。手机网站和 PWA 随网站发布。iOS、Android 和微信小程序分别发布客户端，共用主站的 API、附件和实时网关。

## 规划域名与端口

以一台服务器上的两个站点为例。只部署应用时，保留主站即可。

| 公网地址 | 服务 | 内部地址或目录 |
| --- | --- | --- |
| `https://tealisle.com/` | 论坛、PWA、`/admin/`、`/api/`、附件 | `127.0.0.1:8000` |
| `wss://tealisle.com/app/{key}` | 浏览器、App 和微信小程序的实时连接 | `127.0.0.1:8080` |
| `https://docs.tealisle.com/` | 可选的独立文档站 | `public/docs/` |

```mermaid
flowchart TD
    A[浏览器与 PWA] --> B[主站 · HTTPS]
    C[iOS 与 Android] --> B
    I[微信小程序] --> B
    B -->|网页、API、附件| D[Go 应用 · 8000]
    B -->|/app/| E[WebSocket 网关 · 8080]
    D --> F[广播队列]
    F -->|内网 /apps/| E
    G[文档站] --> H[VitePress 静态文件]
```

在本机或 CI 的完整仓库根目录依次执行 `npm ci`、`npm --prefix docs ci` 和 `npm --prefix docs run build`。将[文档域名](./docs.md#domain)指向 `public/docs/`。`5173` 仅供本地 Vite 开发服务使用。

## 构建与首次安装

以下命令适用于直接运行 Go 程序的部署方式。使用容器时，转到 [Docker 部署](#docker)。

纯后台模板首次部署前，或修改建表迁移后，在开发环境使用与生产环境相同的数据库类型，运行 `go run . admin:schema snapshot` 生成[数据库结构快照](./data.md)。然后在与目标系统匹配的构建环境执行以下命令。

```sh
npm ci
npm run types:check
npm run build
go build -o app .
```

使用 pnpm 的项目将前三行换成 `pnpm install --frozen-lockfile`、`pnpm run types:check` 和 `pnpm run build`。

将 `app`、`public/` 和 `.env.example` 复制到服务器的应用目录，排除 `public/hot`。首次安装需要可写的应用目录和 `storage/`。在尚无 `.env` 的目录选择一种安装方式。

```sh
# SQLite
./app admin:install --skip-frontend

# MariaDB，按提示输入空库的连接地址
./app admin:install --skip-frontend --database=mariadb
```

安装命令生成 `.env`、应用密钥和 Reverb 凭据，并执行迁移和初始化。记录初始管理员密码。已有站点升级时，沿用原来的 `.env` 和 `storage/`，保留用于用户编号映射的 `APP_KEY`。

若要显示发帖地区，在每个 HTTP 节点用运行服务的账号初始化离线 IP 库。共用同一存储目录的节点只需下载一次。

```sh
./app admin:geoip update
./app admin:geoip status
./app admin:geoip lookup 223.5.5.5
```

确认各库的 `ready` 均为 `true`，查询结果包含地区。启动服务不会自动下载缺失的库。`GEOIP_AUTO_UPDATE=true` 开启每天 03:30 的更新，已发布帖子的地区保持不变。

## 配置主站 {#site}

在启动前编辑服务器的 `.env`。以下示例假设 Nginx 与 Go 程序运行在同一台机器，Nginx 直接接收公网 HTTPS 请求。

```dotenv
APP_ENV=production
APP_DEBUG=false
APP_URL=https://tealisle.com
SERVER_HOST=127.0.0.1
SERVER_PORT=8000
TRUSTED_PROXIES=127.0.0.1

BROADCAST_CONNECTION=reverb
REVERB_SERVER_HOST=127.0.0.1
REVERB_SERVER_PORT=8080
REVERB_HOST=127.0.0.1
REVERB_PORT=8080
REVERB_SCHEME=http
REVERB_PUBLIC_URL=https://tealisle.com
REVERB_APP_ALLOWED_ORIGINS=tealisle.com,capacitor://localhost,https://localhost
```

- `SERVER_PORT` 和 `REVERB_SERVER_PORT` 分别指定 HTTP 与 WebSocket 监听端口。单机直连时，将内部广播端口 `REVERB_PORT` 设为与 `REVERB_SERVER_PORT` 相同的值。
- `APP_URL` 和 `REVERB_PUBLIC_URL` 填写客户端使用的公开地址。后者使用 `https://`，客户端自动建立 WSS 连接。更换内部端口后，更新反向代理并重启服务即可。
- 保留安装时生成的 Reverb 凭据。客户端只需要 `REVERB_APP_KEY` 公钥和公开地址，`REVERB_APP_SECRET` 只保存在服务端。

| 客户端 | 站点地址 | 实时网关 |
| --- | --- | --- |
| [Capacitor](./mobile.md#production) | `VITE_SITE_URL=https://tealisle.com` | `VITE_REVERB_URL=https://tealisle.com` |
| [微信小程序](./mobile.md#wechat) | `TARO_APP_SITE_URL=https://tealisle.com` | `TARO_APP_REVERB_URL=wss://tealisle.com` |

将示例中的青屿域名替换为自己的域名。以上配置在构建时生效。微信后台还需登记 HTTPS 和 WSS 合法域名。更换域名后，重新构建并发布对应客户端。

### Nginx 反向代理

将以下配置放在主站已启用 HTTPS 的 `server` 块中。代理保留原始请求路径，只有 `/app/` 需要[升级为 WebSocket 连接](https://nginx.org/en/docs/http/websocket.html)。`/apps/` 供内部广播使用，禁止通过公网代理访问。

```nginx
location ^~ /apps/ {
    return 404;
}

location ^~ /app/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 120s;
}

location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $remote_addr;
    client_max_body_size 40m;
}
```

`/t/{id}` 等页面交给 Go 渲染，避免统一重写到 `index.html`。如有上游负载均衡或 CDN，请按实际代理链设置可信来源和客户端 IP。上传限制应为文件和表单数据预留空间。

## 启动与验收

```sh
./app admin:schema check --strict
./app admin:start
```

`admin:start` 在前台运行，管理 HTTP、WebSocket、队列和调度进程。启用 [Telegram 机器人](./telegram.md#listen)后，它会自动启动命令接收器。

使用 systemd 时，同一实例只启用 `deploy/` 中的一个服务文件。两者都运行 `admin:start`，同时启动会争用端口。

| 部署方式 | 服务文件 | 启动命令 |
| --- | --- | --- |
| 运行已编译的程序 | [`laravel-app.service`](https://github.com/dawnim/laravel-simple/blob/main/deploy/laravel-app.service)，CLI 模板也包含此文件 | `./app admin:start` |
| [完整仓库的源码部署](#source) | [`tealisle.service`](https://github.com/dawnim/laravel-simple/blob/main/deploy/tealisle.service) | `go run . admin:start` |

按实际运行账号和路径调整服务文件。启动后，另开终端，在相同目录和环境下检查服务。

```sh
./app admin:status --wait=30s --json
curl -fsS http://127.0.0.1:8000/up
curl -fsS http://127.0.0.1:8080/up
curl -fsS https://tealisle.com/up
```

1. 确认 `ready` 为 `true`，两个内部健康检查都成功。公网 `/up` 只检查 HTTP 应用。
2. 确认可以登录 `/admin/`。用未登录的浏览器打开公开帖子，查看网页源代码并核对[首屏正文](./frontend.md#first-paint)。在手机浏览器打开同一网址，检查附件。
3. 用两个账号分别在网站和目标客户端互发私信。App 和小程序保持在前台，确认未读数实时更新。排查订阅问题见[频道授权](./realtime.md#channels)。

有待执行的迁移时，先在一个节点执行 `./app migrate --force`，再运行 `./app admin:schema check --strict`。若仍有差异，按[数据库结构维护](./data.md)核对后再重启各节点。`APP_VERSION` 可用于在进程状态中区分版本。

### 从 v1.1.1 迁移社区积分 {#points-upgrade}

v1.1.1 用 `users.balance` 和 `bills` 记录社区积分。v1.1.2 直接修改了原建表迁移，新安装无需转账。旧库执行 `migrate` 会跳过已运行的迁移，需要单独同步结构并转移[历史积分](./forum.md#accounts)。`deploy.sh` 不执行这两步。

暂停所有节点的写入，备份数据库，逐人核对原积分与流水。若旧账包含资金、未知类型或无法对上的金额，请先分清归属。在一个节点用新版程序检查差异。

```sh
./app admin:schema check --tables=users,bills,score_bills --json
```

应仅新增 `users.score`、`score_bills` 并更新余额相关注释。部分数据库把修改注释标为 `destructive`。逐条确认 SQL 不会删除数据或改变字段类型后，再执行以下命令。若仅有新增项，省略 `--prune`。

```sh
./app admin:schema sync --tables=users,bills,score_bills --force --prune
./app admin:schema check --strict
```

在新版开始写入前，**仅执行一次**数据转移。

1. 确认 `users.score` 全为零、`score_bills` 为空。在同一事务内将原 `bills` 按列复制到 `score_bills`，保留流水 ID、用户、请求号、金额和时间。
2. 逐条核对后，先将原 `balance` 赋给 `score`，再将 `balance` 归零。只从 `bills` 删除已复制并核对过的记录。逐人核对积分及流水笔数，发现差异就回滚。使用 PostgreSQL 时同步 `score_bills.id` 的自增序列。
3. 提交事务后启动新版。菜单权限随代码加载，已有角色要查看余额需单独授予「余额流水」。同步更新网站、App 和微信小程序。旧客户端仍会把 `balance` 和 `/api/bbs/me/bills` 当作积分和积分流水。

## 单机源码部署 {#source}

完整仓库中的 `deploy.sh` 用于发布源码，默认重启 `tealisle.service`。如果修改了仓库里的服务文件，需重新安装该文件并执行 `systemctl daemon-reload`。

源码、`.env` 和 `storage/` 可放在同一项目目录。站点根目录只指向 `public/`。首次安装后，按实际路径修改 [systemd 示例](https://github.com/dawnim/laravel-simple/blob/main/deploy/tealisle.service) 的 `WorkingDirectory` 和 `ExecStart`，后者使用 Go 的绝对路径。服务账号需要读取源码和 `.env`，并能写入 `storage/`。

将服务文件安装到 `/etc/systemd/system/tealisle.service`，执行 `systemctl daemon-reload` 和 `systemctl enable --now tealisle`。服务通过 `go run . admin:start` 启动，Go 缓存放在 `/var/cache/tealisle`。

后续发布在项目根目录执行 `sudo ./deploy.sh`。脚本拉取 `origin/main` 和 Git 标签，在临时目录检查 Go 编译。缺少构建清单，或前端源码、依赖、语言包有变化时，才会运行 npm 构建。检查通过后，脚本快进本地分支、更新静态资源、重启服务并检查进程状态。

在本地或 CI 用同一提交运行 `npm ci && npm run build`，将 `public/build/` 上传到服务器的独立目录。执行 `sudo PREBUILT_DIR=/var/tmp/tealisle-build ./deploy.sh` 可直接使用该目录，跳过网站和后台的构建。

发布文档时，把本机构建的 `public/docs/` 内所有文件（含 `manifest.json`）上传到服务器的空目录。以下命令任选一条，第一条同时更新应用和文档，第二条只更新文档，不重启应用。

```sh
sudo PREBUILT_DOCS_DIR=/var/tmp/tealisle-docs ./deploy.sh
sudo PREBUILT_DOCS_DIR=/var/tmp/tealisle-docs ./deploy.sh --docs-only
```

脚本使用 Node.js 22.12+ 检查静态文件，发布前核对上传清单和 CLI 入口。应用和文档分别保留当前和上一版带哈希的资源。首次发现不再引用的文件至少保留 48 小时，之后在下次发布同类资源时清理。上传文件和 APK 不参与清理。

服务每次启动时从当前 Git 提交读取 `APP_VERSION`，无需修改 `.env`。发布标签上的提交显示标签名，如 `v1.2.0`。此后有 3 次提交时显示 `v1.2.0-3-gabc1234`。没有可用的版本标签时显示短提交号。

Go 和 npm 使用默认并发度，发布脚本不额外限制 CPU、内存或磁盘 I/O。数据库迁移单独执行。文档在本地或 CI 构建，线上只同步静态文件。

### 发布 App 热更新 {#hot}

建议**在本地或 CI 签名**。按[移动端指南](./mobile.md#live-updates)生成资源包。服务器只需保存与安装包一致的 `mobile/keys/public.pem`。将本次构建的 ZIP 和 `manifest.json` 上传至独立目录，在完整仓库根目录任选一条命令。

```sh
# 只发资源，沿用当前代码，不重启服务
sudo PREBUILT_HOT_DIR=/var/tmp/tealisle-hot ./deploy.sh --hot-only

# 与应用一同发布，也可同时指定 PREBUILT_DIR 和 PREBUILT_DOCS_DIR
sudo PREBUILT_HOT_DIR=/var/tmp/tealisle-hot ./deploy.sh
```

**在服务器自动构建**时，另需配置 `mobile/keys/private.pem` 和 [`mobile/.env.local`](./mobile.md#production)。执行 `sudo ./deploy.sh`，脚本检测到移动端或共享前端变更时，采用目标提交的正式标签（如 `v1.1.1`）。无标签时暂缓热更新，也可执行 `sudo HOT_VERSION=1.1.1 ./deploy.sh` 显式指定版本。

原生工程、Capacitor 配置或移动端依赖变化时，脚本会跳过自动热更新，并拒绝在本次部署中同时发布 `PREBUILT_HOT_DIR`。请同步提高 Android 和 iOS 的原生版本号并发布完整安装包。

脚本校验原生版本、签名和 ZIP 的 SHA-256，将 ZIP 放入 `public/updates/`，最后原子替换 `manifest.json`，保留最近三个版本。同一版本只允许重发相同的包，不能降级。CLI 的 `bbs` 模板不含 `deploy.sh`，可在自己的发布流程中按相同顺序部署这两个文件。

用 `curl -fsS https://forum.example.com/api/bbs/app-update` 检查发布结果。多节点部署时，每个节点应提供同一份清单和资源包。此接口返回 `Cache-Control: no-store`，请避免 CDN 缓存更新策略。

- **热更新**　按上例确认 `enabled` 已开启、`bundle.native` 为 `1.1.0`、`bundle.version` 为 `1.1.1`，且 `/updates/1.1.1.zip` 可以下载。服务器保留的历史包与[设备上的资源清理](./mobile.md#live-updates)相互独立。
- **整包升级**　检查 `android_url`、`android_latest`、`android_min` 和对应的 `ios_` 字段。先试装下载链接中的新包，再按平台[设置最低版本](./mobile.md#app-policy)。

## Docker 部署 {#docker}

在项目根目录执行 `docker compose up --build --wait`。[Compose](https://github.com/dawnim/laravel-simple/blob/main/compose.yaml) 先运行 `init` 初始化数据库，成功后才启动 `app`。两者使用同一份 Alpine 镜像，以非 root 用户运行。Go 和 Node.js 只在构建时使用。

`/app/.env` 指向 `storage` 卷中的 `.env`。更新镜像时保留该卷，里面有应用密钥、SQLite 数据和本地附件。使用外部数据库时，在 `x-runtime.environment` 统一设置 `DATABASE_URL`，确保初始化和运行连接同一个库。

容器内监听 `0.0.0.0`，宿主机默认只在回环地址开放两个端口。若宿主机端口冲突，修改 `services.app.ports`。

```yaml
ports:
  - "127.0.0.1:18000:8000"
  - "127.0.0.1:18080:8080"
```

此时宿主机上的 Nginx 使用 `18000` 和 `18080`。容器内的监听和广播端口仍为 `8000` 和 `8080`。将 `APP_URL` 和 `REVERB_PUBLIC_URL` 设为对外访问地址，让反向代理透传原始 `Host`。上线后用实际域名访问首页和后台，单独检查 `/up` 无法确认域名配置是否正确。

排查问题时，先看各进程的就绪状态，再从容器内分别检查 HTTP 和 WebSocket 服务。需要交互排查时，运行 `docker compose exec app sh` 进入容器。

```sh
docker compose logs --tail=100 app
docker compose exec app ./server admin:status --json
docker compose exec app wget -qO- http://127.0.0.1:8000/up
docker compose exec app wget -qO- http://127.0.0.1:8080/up
```

应用默认将日志写到标准错误，Compose 使用 `local` 驱动轮转日志。接入日志采集服务时可设置 `LOG_FORMAT=json`。

## 多机部署 {#multiple-hosts}

每个 `admin:start` 实例使用唯一的 `ADMIN_NODE_ID`。各节点共用数据库、Redis、缓存前缀、应用密钥、Reverb 凭据和附件存储。需要单独扩容的服务可按下表拆开运行，避免同一节点再启动完整服务。

| 启动命令 | 部署方式 |
| --- | --- |
| `./app admin:start --only=http` | 按请求量增加实例，由负载均衡分发 |
| `./app admin:start --only=ws` | 按连接数增加网关，开启 [Redis 跨节点分发](./realtime.md#scaling) |
| `./app admin:start --only=parallel` | 由一个实例负责并行队列的[自动伸缩](./queue.md#scaling) |
| `./app admin:start --only=serial,schedule` | 由一个实例负责调度和串行队列。启用 Telegram 后，`serial` 同时管理命令接收器 |
| `./app admin:start --only=telegram` | 可选。在另一台机器上部署备用接收器，只负责接收命令和回调 |

只运行 `http`、`ws`、`parallel` 或 `schedule` 的节点不接收 Telegram 更新。接收节点共用主库、缓存和缓存前缀，通过共享锁保证同一时间只有一个节点轮询。备用接收器不处理发送队列，仍需保留一个 `serial` 实例来投递回复和告警。

当反向代理与服务分属不同机器时，监听地址改为可从内网访问的地址。各广播进程的 `REVERB_HOST` 指向内网网关或内部负载均衡器。
