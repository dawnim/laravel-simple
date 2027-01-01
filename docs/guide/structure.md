# 目录结构

[Laravel Simple](https://github.com/dawnim/laravel-simple) 包含 Go 应用、管理后台、社区网站、移动应用和微信小程序。开发业务时只需克隆这一个仓库。Go Modules 和 npm 分别安装服务端与前端扩展。

```mermaid
flowchart TD
    A[管理后台] -->|/admin/| B[Laravel Go]
    C[网站与 PWA] --> D[共用的 Vue 页面]
    E[iOS 与 Android] -->|Capacitor| D
    D --> H[共用社区接口]
    I[微信小程序] -->|Taro 4| H
    H -->|/api/| B
    B --> F[laravel-go-server]
    A --> G[laravel-admin]
    D -->|编辑器与媒体组件| G
```

## 应用目录

从下表定位常用文件。跨端改动可对照[社区前端架构](./frontend.md#changes)。

| 开发任务 | 相关文件 |
| --- | --- |
| 修改后台页面与权限 | `admin/src/views/` 和 `routes/admin.go` |
| 调整聊天工具栏 | 网站和 App 修改 `resources/js/components/Composer.vue`，微信小程序修改 `mini/src/components/EditorInput.vue` |
| 调整各端共用的帖子操作栏 | `resources/js/components/TopicActions.vue` 和 `resources/js/api/community.ts` |
| 添加主题色 | `resources/js/palettes.json` 和[界面翻译](./forum.md#languages) |
| 调整公开帖子在网页源代码中的内容 | `handlers/forum/` 和 `resources/views/forum.html` |
| 调整拍照或系统分享功能 | `mobile/main.ts` 和相应的[原生工程](./mobile.md#native) |
| 调整[应用锁](./mobile.md#app-lock) | `mobile/Privacy.vue`、`mobile/PatternGrid.vue` 和 `mobile/privacy.ts` |

### laravel-simple

```text
laravel-simple/
├── main.go                  # 启动 Laravel Go
├── bootstrap/app.go         # 注册扩展、路由、迁移与调度
├── routes/
│   ├── web.go               # 论坛页面和后台入口
│   ├── api.go               # 前台账号、帖子、回复、互动、聊天和附件
│   ├── admin.go             # 后台资源、业务菜单、权限和管理接口
│   └── channels.go          # WebSocket 频道授权
├── handlers/                # 按资源处理请求
│   ├── community/           # 后台版块管理与内容审核
│   ├── boards/              # 前台可见版块
│   └── forum/               # 论坛首屏与帖子详情的服务端渲染
├── actions/                 # 发帖、附件引用、聊天等业务操作
├── models/                  # 用户、版块、主题、回复等模型
├── database/
│   ├── migrations/          # 业务表迁移
│   ├── schema/              # 各数据库的结构快照
│   └── seeders/             # 业务初始数据
├── admin/
│   ├── src/main.ts          # 挂载后台，按文件路径注册页面
│   ├── src/views/bbs/       # 社区管理页面
│   └── vite.config.ts       # 同时构建后台和论坛
├── mini/                    # Taro 4 与 Vue 3 微信小程序
│   ├── config/index.js      # 站点与 WebSocket 地址
│   ├── project.config.json  # 微信开发者工具工程与 AppID
│   ├── src/app.ts           # 启动与登录状态恢复
│   ├── src/app.config.ts    # 页面注册与窗口配置
│   ├── src/forum.ts         # 请求、会话与主题
│   ├── src/realtime.ts      # 频道订阅和前后台切换
│   ├── src/pages/           # 广场、详情、发布、聊天和个人主页
│   └── src/components/      # 导航、编辑器和图库
├── mobile/
│   ├── main.ts              # App 入口与原生能力
│   ├── media.ts             # 定位、语音录制、相册保存与文件导出
│   ├── Privacy.vue          # 应用锁设置流程与全屏锁定界面
│   ├── PatternGrid.vue      # 九宫格手势输入
│   ├── privacy.ts           # 图案校验与应用锁安全存储
│   ├── updates.ts           # 启动检查、热更新和整包升级提示
│   ├── hot.mjs              # 生成密钥与签名资源包
│   ├── vite.config.ts       # 构建 App 内置的网页资源
│   ├── capacitor.config.ts  # 应用标识和 Web 构建目录
│   ├── ios/                 # Xcode 工程
│   └── android/             # Android Studio 工程
├── resources/
│   ├── js/                  # 论坛 Vue 组件、接口和实时订阅
│   │   ├── main.ts          # 网站与 PWA 入口
│   │   ├── router.ts        # 网站与 App 共用的页面路由
│   │   ├── live.ts          # 网站、PWA 与 App 的实时订阅
│   │   ├── api/             # 社区接口、消息合并与提交请求号
│   │   ├── types.ts         # 各端共用的数据类型
│   │   ├── palettes.json    # 各端共用的明暗主题色
│   │   ├── pages/           # 网站、PWA 与 App 的页面
│   │   ├── components/      # 帖子卡片、操作栏、编辑器
│   │   ├── composables/     # 附件与 Markdown 处理
│   │   ├── styles/          # 导航、主题列表、编辑器与消息样式
│   │   └── platform.ts      # 站点地址和设备功能接口
│   └── views/               # Go 渲染的 HTML 模板
├── lang/                    # 应用翻译与语言配置
├── commands/schedule.go     # 定时任务
├── jobs/                    # 队列任务
├── events/                  # 社区广播事件
├── notifications/           # 互动通知
├── tests/feature/           # 接口、权限和页面测试
├── scripts/templates/       # 打包 admin.zip 和 bbs.zip，供 CLI 创建项目
├── docs/                    # 双语手册、Laravel 与 Capacitor 参考
├── public/                  # 静态资源与构建产物
│   ├── build/               # 论坛与后台构建产物
│   ├── docs/                # 文档静态站点
│   ├── updates/             # 已发布的 App 热更新清单和资源包
│   ├── pwa/                 # 应用图标与离线页
│   └── sw.js                # PWA 的 Service Worker
├── storage/                 # 本地文件、会话和日志
└── deploy/                  # 部署工具和 systemd 服务示例
```

### 新接口放在哪里

以一篇帖子为例，按请求入口查找路由。

| 请求 | 文件 | 用途 |
| --- | --- | --- |
| `GET /t/{id}` | [web.go](https://github.com/dawnim/laravel-simple/blob/main/routes/web.go) | 输出带正文的 HTML，供浏览器和搜索引擎读取 |
| `GET /api/bbs/topics/{id}` | [api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go) | 返回帖子数据。框架自动加上 `/api` 前缀 |
| `PATCH /admin/bbs/topics/{id}/pin` | [admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) | 校验管理员的 `bbs.topics.pin` 权限和全站数据范围 |
| `POST /api/broadcasting/auth` | [channels.go](https://github.com/dawnim/laravel-simple/blob/main/routes/channels.go) | 校验用户能否订阅频道，由 `api.go` 在登录组中注册 |

## 扩展源码

### laravel-go-server

[服务端扩展](https://github.com/dawnim/laravel-go-server)提供通用管理接口。业务菜单和权限在 Simple 的 `routes/admin.go` 中定义。详见[服务端与权限](./server.md)。

```text
laravel-go-server/
├── admin.go                 # admin.New 与扩展注册
├── routes/                  # 后台 API 和通用资源路由
├── handlers/                # 账号、角色、附件、监控等接口
├── models/                  # 管理员、权限、文件等模型
├── services/                # 存储、审计、配置和消息服务
├── create/                  # 青屿 CLI，下载模板并创建项目
├── commands/                # 启动进程、项目改名和数据库维护
├── database/
│   ├── migrations/          # 扩展自带的表
│   ├── seeders/             # 后台默认数据
│   └── schema/              # 读取、比较和同步数据库结构
├── internal/reverb/         # WebSocket 网关
└── support/                 # 用户编号、客户端 IP 和离线定位
```

### laravel-admin

[前端扩展](https://github.com/dawnim/laravel-admin)提供后台页面和公共组件。论坛单独引入 `@dawnim/laravel-admin/editor` 和 `@dawnim/laravel-admin/media`，复用编辑器和图片组件。详见[后台页面](./admin.md)与[附件和编辑器](./media.md)。

```text
laravel-admin/
├── src/
│   ├── index.ts             # createAdmin 与公共组件导出
│   ├── api/                 # 后台接口请求
│   ├── components/          # 布局、表格、表单和上传控件
│   ├── views/               # 扩展内置页面
│   ├── router/              # 路由注册与访问控制
│   ├── locales/             # 后台界面翻译
│   ├── editor/              # Markdown 编辑器和正文渲染
│   ├── media/               # 上传、头像与组图
│   └── realtime.ts          # 实时连接
├── types/                   # 随包发布的类型声明
└── tests/                   # 扩展测试
```

## 从启动到打开页面

1. `npm run dev` 同时启动 Air 和 Vite。Air 编译 Go 应用并执行 `admin:start`，Vite 加载后台和论坛两个入口。
2. [main.go](https://github.com/dawnim/laravel-simple/blob/main/main.go) 将 [bootstrap.Options()](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) 交给 `laravel.Run`。扩展加载 `routes.Resources` 和 `routes.Menus`，`Routes.Bare` 挂载 `routes.Admin(catalog)`。
3. 访问 `/admin/` 时，[后台入口](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) 把 `src/views/bbs/boards.vue` 映射到菜单路径 `/bbs/boards`。访问论坛首页时，Go 先渲染页面，`resources/js/main.ts` 再接管交互。
4. App 从 `mobile/main.ts` 启动，与网站共用路由和 Vue 页面。`npm run mobile:build` 生成 `mobile/dist/` 并同步到两个原生工程。更新已安装的 App 页面，需单独[发布热更新或完整安装包](./mobile.md#release)。
5. [开发微信小程序](./mobile.md#wechat)时，运行 `npm run wechat:dev`。Taro 读取 `mini/src/app.config.ts`，将页面编译到 `mini/dist/`。网站和 App 通过 `resources/js/api/request.ts` 发送请求，小程序通过 `mini/src/forum.ts` 发送请求，各端将请求函数传给同一个 `community()`。

## 从后台改一个版块图标 {#board-icon}

在「社区管理 → 版块管理」编辑一个启用的版块。沿着下面四步，可以从表单找到前台最终显示的图标。

| 步骤 | 源码与职责 |
| --- | --- |
| 选择图标 | [boards.vue](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue) 用 `IconPicker` 更新 `form.icon`。 |
| 校验权限 | [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) 为 `/admin/bbs/boards/{id}` 的更新请求检查 `bbs.boards.update` 和全站数据范围。 |
| 保存 | [SaveBoard](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/boards.go) 将图标写入 `bbs_boards.icon`，触发 `bbs.boards.changed`。 |
| 刷新版块 | 登录用户的浏览器通过 [live.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts) 订阅事件。[Feed.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Feed.vue) 监听 `boardVersion`，重新获取版块，用 `BoardIcon.vue` 显示图标。 |

如果后台已保存，前台却看不到图标，先看 `GET /api/bbs/boards` 的响应。接口只返回启用的版块。如果 `icon` 已更新，检查 `BoardIcon.vue`。如果登录后仍需手动刷新才能看到变化，检查[频道授权](./realtime.md#channels)。

微信小程序的[版块页](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/boards.vue)在重新进入时读取版块。若图标显示为井号，检查 [Taro 构建配置](https://github.com/dawnim/laravel-simple/blob/main/mini/config/index.js)是否包含该图标。可在 `mini/.env.local` 中设置 `TARO_APP_BOARD_ICONS=leaf-line,sun-line`，省略 `ri:` 前缀，然后重新构建。
