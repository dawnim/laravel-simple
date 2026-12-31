# 快速开始

[Laravel Simple](https://github.com/dawnim/laravel-simple) 包含管理后台、青屿社区、iOS 和 Android 工程、微信小程序。首次安装默认使用 SQLite，数据、会话、缓存和队列保存在本机，开发环境无需单独启动 Redis。

| 使用场景 | 入口 |
| --- | --- |
| 体验社区或开发业务功能 | [本地安装](#install)，也可以使用 [Docker](#docker) |
| 只需要管理后台 | [创建项目](#cli)时选择 `admin` 模板 |
| 开发 iOS 或 Android App | 启动网站服务，再[配置 Capacitor 工程](./mobile.md#run-app) |
| 开发微信小程序 | 安装社区后，按[微信小程序](./mobile.md#wechat)配置 Taro 和微信开发者工具 |
| 已有 Laravel Go 应用 | 直接接入[服务端扩展](./server.md)与[后台页面](./admin.md) |

## 本地安装 {#install}

准备 Git、Go 1.27+ 和 Node.js 22.12 或更高版本。移动工程需要 Node.js 24 或更高版本。以下示例使用 npm，也支持 pnpm 10。

新建项目可用青屿 CLI，阅读完整示例或跟踪源码更新可直接克隆 GitHub 仓库。也可以在[文档首页](../index.md)选择「Agent」，复制安装指令交给编程助手。助手会在新目录 `my-app` 安装后台和社区，并检查两个首页。

### 使用青屿 CLI {#cli}

选择一条命令，指定一个尚未创建的目录。CLI 默认创建项目、执行 `admin:install` 并启动开发服务。

```sh
# 管理后台、青屿社区、PWA、App 和微信小程序
go run docs.tealisle.com/create@latest my-app --template=bbs

# 仅管理后台
go run docs.tealisle.com/create@latest my-admin
```

以第一条命令为例，整个安装过程在你的电脑上完成。

1. **运行创建工具**　Go 获取 `docs.tealisle.com/create` 模块并在本地运行。直接从源码仓库下载时，Go 通过域名下的 [`go-import` 标记](./docs.md#domain)找到 [Server 仓库的 `create` 目录](https://github.com/dawnim/laravel-go-server/tree/main/create)。
2. **下载项目模板**　创建工具从 [Simple 最新正式版](https://github.com/dawnim/laravel-simple/releases/latest)下载 `bbs.zip`。省略 `--template=bbs` 时下载 `admin.zip`。模板已锁定 Server 和 Admin 的依赖版本。
3. **初始化项目**　工具解压模板，运行 `go mod tidy` 和 `admin:rename`，将项目移入 `my-app/`，再执行 [`admin:install`](#first-run) 安装并启动开发服务。

CLI 与模板独立发版。团队需要复现同一套环境时，分别指定两个版本。

| 选项 | 用途 |
| --- | --- |
| `create@latest` | 使用最新 CLI。改用 `create@vX.Y.Z` 可固定创建工具的版本 |
| `--version=vX.Y.Z` | 指定 Simple 的发布标签。请在 [Releases](https://github.com/dawnim/laravel-simple/releases) 中确认该版本包含所选模板的 ZIP |

将 `vX.Y.Z` 替换为实际版本号。默认以目录名作为 Go 模块名，可用 `--module=example.com/my-app` 指定模块路径。

创建时可选 `--pm=pnpm` 和 `--database=mariadb`。如需手动安装或启动，可加以下选项之一。

- `--no-install` 整理 Go 依赖并设置模块名后退出。稍后在项目根目录运行 `go run . admin:install`。
- `--no-dev` 完成安装后退出。稍后运行 `npm run dev` 或 `pnpm dev`。

### 从 GitHub 克隆 {#github}

克隆完整仓库可获得社区示例、Git 记录、双语文档、部署脚本和自动化工作流。CLI 模板不包含 `docs/`、`deploy.sh` 和工作流。

```sh
git clone https://github.com/dawnim/laravel-simple.git my-app
cd my-app
go run . admin:install
```

如需[更改项目名](#rename)或[使用独立数据库](#database)，请在最后一条命令前完成相应设置。

### 首次启动 {#first-run}

安装程序创建 `.env`，生成应用密钥和 WebSocket 凭据，执行数据库迁移，写入初始数据并安装网站依赖。按提示设置管理员密码，留空时终端会显示一次随机密码。

安装完成后开发服务自动启动。按 Ctrl+C 停止服务，下次在项目目录执行 `npm run dev` 即可。使用 pnpm 时，首次安装加 `--pm=pnpm`，以后运行 `pnpm dev`。

| 入口 | 默认地址 | 用途 |
| --- | --- | --- |
| 网站首页 | [127.0.0.1:8000](http://127.0.0.1:8000/) | 社区项目打开论坛，纯后台项目跳转到 `/admin/` |
| 管理后台 | [127.0.0.1:8000/admin/](http://127.0.0.1:8000/admin/) | 使用 `admin` 和安装时的密码登录 |
| WebSocket | `127.0.0.1:8080` | 为社区和后台推送实时消息 |
| Vite | `127.0.0.1:5173` | 提供开发资源和热更新，页面入口仍是 8000 端口 |

```mermaid
flowchart TD
    A[npm run dev 或 pnpm dev] --> B[Vite · 5173]
    A --> C[Air 编译 Go 应用]
    C --> D[admin:start]
    D --> E[网站与后台 · 8000]
    D --> F[WebSocket · 8080]
    D --> G[队列与调度]
```

### 验证安装

纯后台项目可直接登录[管理后台](http://127.0.0.1:8000/admin/)。社区项目还可以验证前后台联动。

1. 在社区注册账号，进入「综合讨论」发布一条动态。
2. 用管理员账号登录后台，在「社区管理 → 主题管理」置顶该动态。
3. 刷新社区首页，确认动态出现在置顶位置。测试结束后取消置顶。

如页面无法访问，在项目根目录另开终端执行 `go run . admin:status --wait=60s`，确认 HTTP、队列、调度和 WebSocket 的运行状态。

### 手机网站、PWA 与 App

手机浏览器直接访问网站即可使用移动布局。部署 HTTPS 后，可将 [PWA](./mobile.md#web) 添加到主屏幕。两者随网站更新。

`bbs` 模板和完整仓库还包含两个独立工程。保持开发服务运行，在项目根目录另开终端，按需安装依赖并配置本机地址和 Reverb 公钥。

| 目标 | 首次安装 | 配置后运行 |
| --- | --- | --- |
| [iOS 和 Android](./mobile.md#local) | `npm --prefix mobile ci` | `npm run ios` 或 `npm run android`，在原生工程中启动 |
| [微信小程序](./mobile.md#wechat) | `npm --prefix mini ci` | `npm run wechat:dev`，将 `mini/` 导入微信开发者工具 |

修改页面前可先看[社区前端架构](./frontend.md#clients)。构建和打包命令见[移动开发命令速查](./mobile.md#build)。

## Docker 启动 {#docker}

已安装 Docker Compose 时，在仓库根目录执行以下命令。镜像构建过程会安装 Go 和前端依赖。

```sh
docker compose up --build
```

首次启动时，另开终端运行 `docker compose logs init` 查看初始密码。访问地址与本地安装相同，容器仅向本机开放 8000 和 8080 端口。运行 `docker compose down` 停止服务，数据库、密钥和上传文件保留在 `storage` 卷中。

## 自定义安装

### 项目名称与模块路径 {#rename}

克隆后、首次安装前，在应用根目录执行以下命令。

```sh
go run . admin:rename example.com/my-app
```

命令更新 Go 模块路径和项目内导入，使用 `my-app` 作为项目名，并调整根目录的前端包名、npm 锁文件、默认缓存前缀、Reverb 标识和 systemd 服务说明。目录名、数据库连接和密钥保持原值。iOS 和 Android 的应用标识需在[移动工程](./mobile.md#app-links)中单独设置。微信 AppID 在 `mini/project.config.json` 中设置。

### 独立数据库 {#database}

先创建空数据库。以 MariaDB 为例，在尚未生成 `.env` 的新项目中，用以下命令替代默认安装命令。

```sh
go run . admin:install --database=mariadb
```

按提示输入连接地址，例如 `mariadb://app:password@127.0.0.1:3306/my_app`。密码中的特殊字符需要进行 URL 编码。安装程序将地址写入新建的 `.env`。已有配置时，`DATABASE_URL` 的协议必须与 `--database` 一致。

::: tip 首次配置
让安装程序生成 `.env`。直接复制 `.env.example` 会留下空的 Reverb 凭据，可能导致安装命令无法启动。
:::

多实例部署时，共用数据库并配置共享缓存与队列。详见[部署与维护](./operations.md)。

### `go run . admin:install` 选项

`--skip-frontend` 和 `--no-interaction` 只用于安装命令。使用 CLI 时，先用 `--no-install` 创建项目，再进入项目目录执行安装命令。

| 参数 | 说明 |
| --- | --- |
| `--pm=pnpm` | 使用 pnpm。两种锁文件同时存在时默认使用 npm |
| `--no-dev` | 安装依赖后退出，适用于持续集成 |
| `--skip-frontend` | 仅初始化服务端，适用于前端已构建的镜像 |
| `--no-interaction` | 跳过交互提示，可通过环境变量 `ADMIN_PASSWORD` 提供初始密码 |
| `--database` | 可选 `sqlite`、`mariadb`、`mysql` 或 `postgres` |

## 使用本地扩展创建项目 {#local-create}

同时开发两个扩展时，将 `laravel-go-server`、`laravel-admin` 和 `laravel-simple` 克隆到同一目录。先在 `laravel-admin` 中运行 `npm ci && npm run build`，然后在 `laravel-go-server` 中选择一条命令。目标目录需尚未创建。

```sh
# 仅管理后台，默认模板为 admin
go run ./create/main.go ../my-admin --local

# 管理后台、社区网站、App 和微信小程序
go run ./create/main.go ../my-forum --local --template=bbs --pm=pnpm --module=example.com/my-forum
```

本地创建需要包含 `scripts/templates/` 的 Simple Git 工作目录。以下两个选项均不能与 `--version` 同用。

- `--source=../laravel-simple` 使用指定的 Simple 目录，保留模板锁定的扩展版本。
- `--local` 默认使用 `../laravel-simple`，并将同级的两个本地扩展复制到新项目的 `.tealisle/`。也可同时指定 `--source` 更换 Simple 目录。

### 维护模板

在 Simple 根目录运行以下命令，可预览发布包的内容。两个 ZIP 都包含 npm 和 pnpm 锁文件，CLI 按所选包管理器保留一份。

```sh
go run ./scripts/templates admin > admin.zip
go run ./scripts/templates bbs > bbs.zip
```

推送 Simple 正式版标签后，安装工作流验证两套模板，测试通过后将两个 ZIP 附到 GitHub Release。只更新模板时，无需重新发布 CLI。
