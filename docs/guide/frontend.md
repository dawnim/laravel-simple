---
pageClass: mobile-guide
---

# 社区前端架构

给帖子加一个操作，先看共用的操作栏。改微信聊天框，先看[输入组件](#composer)。要让搜索引擎读到新增的帖子字段，还得检查 Go 返回的 HTML。

青屿社区有两套页面。**网站、PWA、iOS 和 Android 共用 Vue 页面**。**微信小程序用 Taro 4 和 Vue 3 编译独立页面**。五端共用社区接口、数据类型和部分组件。管理后台有自己的入口和权限。

## 从入口找到页面 {#clients}

```mermaid
flowchart TD
    W["网站 · PWA"] --> V["Vue Router"]
    A["iOS · Android"] -->|Capacitor| V
    M["微信小程序"] -->|Taro 4| T["mini/src/pages"]
    V --> P["resources/js/pages"]
    P --> C["共用组件与社区接口"]
    T --> C
    C --> F["浏览器 fetch"]
    C --> R["Taro.request"]
    F --> API["Go · /api/"]
    R --> API
```

| 运行环境 | 入口与页面 |
| --- | --- |
| 网站、PWA | [main.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/main.ts) 注册下载页和生产版 Service Worker。[router.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/router.ts) 把网址映射到 Vue 页面 |
| iOS、Android | [mobile/main.ts](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts) 在启动时检查[资源和安装包版本](./mobile.md#live-updates)，通过 `device.app` 向共享 Vue 页面提供扫码、定位、录音、文件保存等[原生能力](./mobile.md#native)，沿用网站路由 |
| 微信小程序 | [app.config.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.config.ts) 注册页面。[app.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.ts) 在启动时恢复用户资料并初始化实时订阅 |
| 管理后台 | [admin/src/main.ts](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) 加载后台扩展和业务页面。后台账号通过 `/admin/` 管理社区内容 |

浏览器和 App 向 [community()](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts) 传入 [request.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/request.ts) 的请求函数，小程序传入 [mini/src/forum.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/forum.ts) 的请求函数。两者都把 `/topics/42` 补全为 `/api/bbs/topics/42`，保留 `/api/profile`、`/api/attachments` 等完整路径。

## 打开一篇长帖 {#first-paint}

把 `/t/42` 粘贴到地址栏，与从广场点击同一篇帖子，第一次请求不同。直接访问时，Go 已经把公开正文和当前页回复写进 HTML。Vue 读取页面里的 `#forum-data`，补齐当前用户的点赞、收藏和阅读量。

```mermaid
sequenceDiagram
    participant U as 读者
    participant V as 社区前端
    participant G as Go 服务
    alt 直接访问网页
        U->>G: GET /t/42
        G-->>U: 公开正文、回复与首屏数据
        U->>V: 启动 Vue
        V->>G: POST /api/bbs/topics/42/views
        G-->>V: 阅读量、点赞和收藏状态
    else 站内跳转或从应用打开
        U->>V: 进入主题 42
        V->>G: GET /api/bbs/topics/42
        G-->>V: 主题与本次阅读量
        V->>G: GET /api/bbs/topics/42/replies
        G-->>V: 当前页回复
    end
```

详情接口已记录本次阅读。编辑预览传入 `?preview=1`，回复翻页只请求回复列表。排查阅读量重复时，先在网络面板确认同一次打开只走图中的一条路径。

公开内容改动要同时检查 [Go 模板](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html)、[Vue 详情页](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Discussion.vue)和[微信详情页](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/topic.vue)。登录用户的收藏和私信等个人数据通过授权接口获取。参见[首屏与 SEO 验收](./forum.md#seo)。

### 移动导航和加载占位 {#navigation}

[App.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/App.vue) 在广场、版块列表、消息列表和自己的主页显示底部导航。进入帖子、发布页或会话后，顶部切换为 [PageBar.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/PageBar.vue)。点返回时优先回到上一页。直接打开分享链接时，帖子可回到所属版块，会话可回到消息列表。

直接刷新设置、消息或发布页时，Go 先输出对应布局的骨架屏。Vue 加载数据时通过 [ContentSkeleton.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/ContentSkeleton.vue) 为帖子、回复和消息列表预留空间。修改页面布局时，同步检查 `resources/views/forum.html` 和 `resources/js/styles/skeleton.css`。可在浏览器限速后分别刷新公开帖子和私信页，确认公开正文直接可读，私信内容只在身份验证后出现。

在应用内切换页面时，广场、个人主页和消息页会保留最近浏览的内容与位置，返回后在后台刷新。聊天只保留阅读位置附近的消息，接口确认后才更新已读。小程序的「广场、版块、消息、我的」使用原生 `switchTab` 切换。最近浏览的数据只保存在内存里，退出或切换账号时清空。

## 跟着一次收藏读代码 {#favorite}

1. 点击「收藏」时，共用的 [TopicActions.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/TopicActions.vue) 发出 `favorite` 事件。按钮顺序和计数在这里维护，图标由各端通过插槽提供。
2. [网站和 App 的帖子卡片](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue)与[小程序的帖子卡片](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/Post.vue)分别检查登录状态并调用 `bbs.react(topic, 'favorite')`。
3. `react` 根据 `topic.favorited` 选择请求方法。首次收藏使用 `PUT /api/bbs/topics/42/favorite`，取消使用 `DELETE`。两条路由都在 [routes/api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go) 的登录用户分组中。
4. 客户端用服务端返回值更新帖子。用同一账号在另一端打开「我的 → 我的收藏」，核对结果。

## 从选图到提交回复 {#composer}

网站和 App 使用 [Composer.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Composer.vue)。微信小程序由 [EditorInput.vue](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/EditorInput.vue) 管理键盘、光标和面板。两套界面调用同一组[社区接口](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts)。

1. 从[个人图库](./media.md#library)选图时，回复框会暂存附件编号，等用户提交。聊天框里选图则直接发送，输入框中的文字会保留。
2. 提交时，[createSubmission()](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/submission.ts) 生成 `request_id`。在同一编辑器重试相同的回复，沿用原请求号。修改文字、配图或回复对象后再提交，会生成新的请求号。
3. 修改编辑器后，把光标放在一句话中间，连续插入两个表情，选一张图片，再切回键盘继续输入。检查文字插入的位置。手机上还要确认回复成功后键盘保持收起。

## 修改功能时先看哪里 {#changes}

| 需求 | 修改位置 |
| --- | --- |
| 添加主题色 | 在 `resources/js/palettes.json` 增加明暗色值，补充[名称翻译](./forum.md#languages)。各端从同一份列表读取 |
| 修改发帖字段 | 对照[发布请求](./forum.md#publish)，核对 `resources/js/pages/Write.vue` 和 `mini/src/pages/publish.vue` 生成的请求体，再更新 Go 校验和返回类型 |
| 调整个人卡片 | 网站和 App 共用 `resources/js/pages/Feed.vue` 和 `resources/js/images/bay.svg`，微信看 `mini/src/pages/profile.vue`。本人的积分取自 `viewer.score`，余额取自 `viewer.balance`，原生端版本由 `mobile/updates.ts` 提供 |
| 调整[账户明细](./forum.md#accounts) | 网站和 App 看 `resources/js/pages/Bills.vue`，微信看 `mini/src/pages/bills.vue`。共用 `resources/js/api/community.ts` 的 `bills(page, account)`，`account` 取 `score` 或 `balance` |
| 调整图库与头像 | 网站和 App 看 `resources/js/pages/Settings.vue`，微信看 `mini/src/pages/settings.vue`。选图后提交附件编号，见[文件引用](./media.md#inventory) |
| 调整聊天 | 网站和 App 看 `resources/js/pages/messages/`，微信看 `mini/src/pages/chat.vue`。消息合并、纯表情识别共用 `resources/js/api/messages.ts` |
| 调整广场提醒和在线成员 | 共享逻辑在 `resources/js/composables/lobby.ts`，网页和 App 使用 `resources/js/pages/messages/LobbySettings.vue`，微信使用 `mini/src/pages/lobby.vue` |
| 排查跨端未读数 | 检查 `resources/js/live.ts`、`mini/src/realtime.ts` 和 [Reverb 频道授权](./realtime.md#channels) |

## 验证与发布 {#verify}

在完整的社区项目中安装根目录、`mobile/` 和 `mini/` 各自的依赖。用 Node.js 24 在项目根目录执行以下检查。

```sh
node --test tests/community.test.mjs
npm run types:check
npx vue-tsc --noEmit -p mobile/tsconfig.json
npm run wechat:check
npm run build
npm run mobile:build
npm run wechat:build
```

`npm run build` 生成网站和后台资源。PWA 随网站更新。`mobile:build` 把页面同步到原生工程，`wechat:build` 生成微信开发者工具使用的 `mini/dist/`。小程序通过微信开发者工具上传。App 页面修复可[发布热更新](./mobile.md#live-updates)，原生变更需要[重新打包](./mobile.md#release)。
