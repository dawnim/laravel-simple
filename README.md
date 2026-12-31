<p align="center">
  <img src="public/pwa/island.svg" width="56" height="56" alt="青屿">
</p>

<h1 align="center">青屿Admin · 青屿社区</h1>

<p align="center">
  基于 Laravel Go 和 Vue 3 的管理后台与社区应用，支持网站、PWA、iOS、Android 和微信小程序
</p>
<p align="center">
  <a href="https://docs.tealisle.com/">青屿文档</a> ·
  <a href="https://dawnim.github.io/laravel-simple/">GitHub Pages</a> ·
  <a href="#start">本地运行</a> ·
  <a href="#mobile">移动开发</a> ·
  <a href="#gallery">动态组图</a> ·
  <a href="#admin">管理后台</a> ·
  <a href="#extensions">扩展接入</a> ·
  <a href="https://docs.tealisle.com/en/README.html">English</a>
</p>

![青屿社区桌面首页，左侧浏览主题和配图，右侧切换版块](docs/images/forum-desktop.webp)

## 青屿社区

> 青屿，互联网里的一座小岛。

一条动态可以配 1 至 9 张图。长帖支持 Markdown 图文混排，首页自动提取摘要与配图，详情页保留正文中的图片位置。

![社区首页、图文长帖与动态评论](docs/images/forum-mobile.webp)

- **[外观](https://docs.tealisle.com/guide/forum.html#appearance)**　提供岛屿青、海湾蓝、鸢尾紫、玫瑰红、琥珀橙五种主题色。明暗模式可手动切换，也可跟随系统。
- **多语言**　内置中文和英文界面，支持[添加其他语言](https://docs.tealisle.com/guide/forum.html#languages)。用户发布的内容保留原文。
- **[个人图库](https://docs.tealisle.com/guide/media.html#library)**　头像、帖子、回复和聊天可复用同一张图片。发帖和回复可在提交前预览配图，聊天选中后直接发送。
- **消息**　消息中心集中展示回复、引用、提及和社区公告，支持私信与聊天广场。
- **长帖推送**　[配置 Telegram 群](https://docs.tealisle.com/guide/telegram.html)后，新长帖可自动推送版块、标题和原文链接。短动态和回复不触发推送。
- **内容管理**　后台可按角色授权置顶、锁定、移版、隐藏回复和禁言等操作。
- **服务端渲染**　公开帖子的 HTML 包含标题、正文和回复，搜索引擎可直接读取。

<a id="gallery"></a>
## 动态组图

同一组照片在电脑端采用紧凑布局，在手机端采用方形布局。下图从 1 张到 9 张逐一对照，左侧为电脑端，右侧为手机端。

![1 到 9 张图片的排列对照，每组左侧紧凑、右侧方形](docs/images/forum-layouts.webp)

布局随窗口宽度切换，也可在「个人设置 → 图片排版」中指定。

<a id="admin"></a>
## 管理后台

Laravel Admin 提供管理界面，Laravel Go Server 负责权限、队列和实时通信。

[![工作概览，查看管理员与附件数量、月度登录汇总和近十天的登录趋势](docs/images/admin-dashboard.webp)](docs/images/admin-dashboard.webp)

后台按角色分配菜单、操作和字段权限。社区管理员还可以在前台直接管理帖子、回复和违规账号。

| 主题管理 | 角色权限 |
| :---: | :---: |
| [![主题列表中的作者、版块、阅读量、回复数和置顶、锁定状态](docs/images/admin-topics.webp)](docs/images/admin-topics.webp) | [![为社区运营设置数据范围、按钮和字段权限](docs/images/admin-permissions.webp)](docs/images/admin-permissions.webp) |

| 服务监控 | 队列监控 |
| :---: | :---: |
| [![查看节点负载、CPU、内存、磁盘和 Go 运行状态](docs/images/admin-service.webp)](docs/images/admin-service.webp) | [![查看串行、并行和广播队列的进程、积压和处理趋势](docs/images/admin-queues.webp)](docs/images/admin-queues.webp) |

截图来自演示环境，点击可查看原图。

<a id="extensions"></a>
## 扩展接入

项目保留 [Laravel Go 官方骨架](https://github.com/laravel/go)。两个扩展通过 Go Modules 和 npm 安装，只需克隆本仓库。

| 扩展 | 用途 | 接入位置 |
| --- | --- | --- |
| [Laravel Go Server](https://github.com/dawnim/laravel-go-server) | 后台权限、附件存储、队列和 WebSocket | [bootstrap/app.go](bootstrap/app.go) |
| [Laravel Admin](https://github.com/dawnim/laravel-admin) | 后台布局、表格和表单。论坛也复用它的编辑器和组图组件 | [admin/src/main.ts](admin/src/main.ts) |

「版块管理」的菜单、接口和权限定义在 [routes/admin.go](routes/admin.go)，列表和表单写在[版块管理页](admin/src/views/bbs/boards.vue)。[发帖框](resources/js/components/Composer.vue)和[帖子卡片](resources/js/components/Post.vue)展示了前台如何复用扩展组件。

<a id="start"></a>
## 本地运行

准备 Git、Go 1.27+ 和 Node.js 22.12 或更高版本。默认使用 SQLite。选择以下一种方式安装，也可将[安装指南](https://docs.tealisle.com/install.md)交给编程助手执行。

**青屿 CLI**　从[最新正式版](https://github.com/dawnim/laravel-simple/releases/latest)下载社区模板 `bbs.zip`。省略 `--template=bbs` 即可使用纯后台模板 `admin.zip`。

```sh
go run docs.tealisle.com/create@latest my-app --template=bbs
```

`@latest` 选择最新版 CLI。要固定 Simple 模板，在命令末尾加 `--version=vX.Y.Z`，将 `vX.Y.Z` 换成含对应 ZIP 的[发布标签](https://github.com/dawnim/laravel-simple/releases)。模板锁定两个扩展的版本。新版模板只影响新建项目。

**GitHub**　克隆完整仓库，保留 Git 记录和远程地址。

```sh
git clone https://github.com/dawnim/laravel-simple.git my-app
cd my-app
go run . admin:install
```

安装程序生成 `.env`、初始化数据库并启动开发服务。设置管理员密码时，留空可自动生成。用 `admin` 登录[管理后台](http://127.0.0.1:8000/admin/)。社区项目可以在[论坛](http://127.0.0.1:8000/)注册账号，纯后台项目的首页会跳转到管理后台。

再次启动时，进入 `my-app` 目录，`npm run dev` 会同时运行前端、Go 服务、队列、调度和 WebSocket。使用 pnpm 时，首次安装加 `--pm=pnpm`，后续运行 `pnpm dev`。

也可以在项目根目录执行 `docker compose up --build`。首次启动从 `init` 日志查看管理员密码。

<a id="mobile"></a>
## 移动应用、PWA 与微信小程序

手机网站、PWA 和 App 共用 [Vue 页面](resources/js/pages/)和底部导航。打开帖子，顶部显示所属版块，轻点底部评论栏就能回复。iOS 和 Android 应用通过 [Capacitor](mobile/) 调用相机、相册、系统分享和推送通知。

聊天广场可以查看在线成员，分别设置普通消息和提及提醒。将网站添加到主屏幕后，可在「个人设置」开启[系统通知](https://docs.tealisle.com/guide/mobile.html)，接收私信和互动提醒。

![聊天广场、广场设置与个人设置](docs/images/forum-chat.webp)

论坛顶部的「App」打开[下载页](https://docs.tealisle.com/guide/mobile.html#download)。可为 iOS 和 Android 分别配置下载地址，未配置的平台会显示添加到主屏幕的指引。

启动本地服务后，使用 Node.js 24+，在另一个终端进入项目根目录。已有 `mobile/.env.local` 时跳过第二行。

```sh
npm --prefix mobile ci
cp mobile/.env.example mobile/.env.local
```

示例配置指向正式站。先按[本机联调](https://docs.tealisle.com/guide/mobile.html#local)设置地址和公钥，再从项目根目录运行 `npm run ios` 或 `npm run android`。两个命令都会构建、同步资源并打开对应的 IDE。

在根目录运行 `npm run build:apk` 生成 [Android 安装包](https://docs.tealisle.com/guide/mobile.html#debug-apk)。默认使用调试签名，配置发布密钥后自动打 Release 包。Mac 上配好 Xcode 签名后，运行 `npm run build:ipa` [导出 iOS 安装包](https://docs.tealisle.com/guide/mobile.html#ipa)。两条命令都只在本机打包。

[移动端命令速查](https://docs.tealisle.com/guide/mobile.html#build) · [打包与签名](https://docs.tealisle.com/guide/mobile.html#release) · [分享链接与 App 跳转](https://docs.tealisle.com/guide/sharing.html) · [Capacitor 参考](https://docs.tealisle.com/capacitor/)

### 微信小程序

[小程序工程](mini/)使用 Taro 4 和 Vue 3。它与网站共用[社区接口](resources/js/api/community.ts)、数据类型和主题色。安装社区模板或克隆完整仓库后，保持 `npm run dev` 运行，另开终端在项目根目录执行以下命令。

```sh
npm --prefix mini ci
npm run wechat:dev
```

用微信开发者工具导入 `mini/`，开发模式默认连接 `http://127.0.0.1:8000`。联调聊天、真机预览或发布前，按[小程序配置](https://docs.tealisle.com/guide/mobile.html#wechat)设置站点、WebSocket 和 AppID。运行 `npm run wechat:check` 检查类型，`npm run wechat:build` 生成 `mini/dist/`。

## 使用文档

[快速开始](https://docs.tealisle.com/guide/quickstart.html) · [目录结构](https://docs.tealisle.com/guide/structure.html) · [框架功能](https://docs.tealisle.com/guide/features.html) · [社区前端架构](https://docs.tealisle.com/guide/frontend.html) · [社区开发](https://docs.tealisle.com/guide/forum.html) · [部署与维护](https://docs.tealisle.com/guide/operations.html)

克隆完整仓库并安装项目依赖后，运行 `npm --prefix docs ci` 和 `npm --prefix docs run dev` 预览中英文手册。`npm --prefix docs run build` 将静态站点生成到 `public/docs/`。参见[独立域名与 GitHub Pages 部署](https://docs.tealisle.com/guide/docs.html)。
