# 青屿Admin 安装指南

在新目录安装管理后台和青屿社区。默认使用 npm 和 SQLite。安装前检查目录、工具版本和端口，保留已有数据库、配置和正在运行的服务。

## 安装示例项目

需要 Git、Go 1.27+ 和 Node.js 22.12 或更高版本。开发移动 App 需要 Node.js 24 或更高版本。

以下两种方式任选其一。CLI 默认从 [Simple 最新正式版](https://github.com/dawnim/laravel-simple/releases/latest)下载模板。以下命令使用社区模板 `bbs.zip`，仅需后台时省略 `--template=bbs`，使用 `admin.zip`。

```sh
go run docs.tealisle.com/create@latest my-app --template=bbs --no-install
cd my-app
go run . admin:install --no-dev --no-interaction
npm run dev
```

`@latest` 选择最新版 CLI。用户指定 Simple 版本时，在第一条命令末尾加 `--version=vX.Y.Z`，将 `vX.Y.Z` 替换为指定标签。先核对[该版本的附件](https://github.com/dawnim/laravel-simple/releases)。缺少对应 ZIP 时报告原因，请勿自行更换版本。

需要完整仓库或 CLI 域名暂时不可用时，使用 GitHub 方式。确认目标目录尚未创建。

```sh
git clone https://github.com/dawnim/laravel-simple.git my-app
cd my-app
go run . admin:install --no-dev --no-interaction
npm run dev
```

安装程序创建 `.env`，生成密钥，初始化数据库并安装网站依赖。首次安装时，在本地终端查看生成的管理员密码。不要将密码、配置文件或上传目录写入交付记录。

使用 pnpm 10 时，给 `admin:install` 和用到的 `create` 命令加上 `--pm=pnpm`，最后一行换成 `pnpm dev`。以后只需在项目根目录重复最后一行。

## 使用本地扩展

将三个仓库放在同一目录下。先在 `laravel-admin` 中执行 `npm ci && npm run build`，再在 `laravel-go-server` 中按需选择一条命令。目标目录必须尚未创建。

```sh
# 社区网站、管理后台和移动工程
go run ./create/main.go ../my-app --local --template=bbs

# 仅管理后台
go run ./create/main.go ../my-app --local --template=admin
```

`--local` 使用同级的 Simple 源码打包模板，并接入两个本地扩展。可用 `--source=../laravel-simple` 指定源码目录，单独使用 `--source` 时沿用模板锁定的扩展版本。使用本地源码时省略 `--version`。

创建命令默认安装并启动开发服务。用 `--module=example.com/my-app` 指定 Go 模块路径。`--no-install` 在整理 Go 依赖并设置模块名后退出。`bbs` 模板包含[社区前端](guide/frontend.html)。

## 移动端联调

仅需手机网站或 PWA 时，直接使用网站构建。如果还要调试其他客户端，在项目根目录按需安装对应依赖。

- [iOS 和 Android](guide/mobile.html#local)　运行 `npm --prefix mobile ci`，在 `mobile/.env.local` 设置本机服务地址与公钥，再运行 `npm run ios` 或 `npm run android`。
- [微信小程序](guide/mobile.html#wechat)　运行 `npm --prefix mini ci`，在 `mini/.env.local` 配置本机服务与 WebSocket，再运行 `npm run wechat:dev`。用微信开发者工具导入 `mini/`。

两个工程的环境示例都指向正式站。本机联调前请核对目标地址，保留已有配置。

## 检查运行状态

1. 在项目根目录另开终端，运行 `go run . admin:status --wait=60s` 查看进程状态。
2. 打开 <http://127.0.0.1:8000/admin/> 检查登录页。默认管理员账号为 `admin`。
3. 使用社区模板时，打开 <http://127.0.0.1:8000/> 检查首页。社区账号需单独注册。
4. 返回项目目录、启动命令和访问地址。如有失败，说明具体步骤和报错，保留现场供排查。
