# 分享链接与 App 跳转

读者在 App 里分享一篇帖子，朋友收到的是一个普通网址，例如 `https://tealisle.com/t/42`。朋友可以在浏览器中直接阅读。手机安装了 App、完成域名关联且允许应用打开链接时，系统也可以把这个网址交给 App，直接进入帖子详情。

网站、PWA 和 App 分享公开网址，微信小程序分享页面卡片。两种链接使用相同的内容编号。Go 在每次读取时检查内容是否可见。

## 同一篇帖子如何打开

```mermaid
flowchart TD
    A["分享 https://tealisle.com/t/42"] --> B{系统交给 App 打开？}
    B -->|否| C["网站请求 /t/42"]
    C --> D[Go 输出标题、正文和回复]
    D --> E[Vue 接管页面交互]
    B -->|是| F[检查站点域名与页面路由]
    F --> G[读取帖子和回复接口]
    I[微信小程序卡片] --> J["/pages/topic?id=42"]
    J --> G
    G --> H[显示帖子与回复]
```

| 环节 | 代码 | 作用 |
| --- | --- | --- |
| 生成链接 | [Post.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue) | 用公开站点地址和帖子路径组成网址。网页与 PWA 复制链接，App 调用系统分享面板 |
| 打开网页 | [forum.Show](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/forum.go) | 读取公开帖子及当前页回复，通过 [forum.html](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html) 输出 HTML |
| 打开 App | [mobile/main.ts](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts) | 应用启动时读取启动链接，运行中监听打开链接事件。只处理本站且路由已注册的地址 |
| 加载详情 | [Discussion.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Discussion.vue) | 直接访问网页时复用[首屏数据](./frontend.md#first-paint)。在 App 内或站内跳转时通过接口读取详情 |

[platform.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/platform.ts) 中的 `site` 表示公开站点地址。网站默认采用当前域名，App 使用构建时的 `VITE_SITE_URL`。如果直接分享 App 内的 `location.href`，收件人可能得到一个指向 `localhost` 的地址。

## 在微信内分享

[微信小程序](./mobile.md#wechat)在 `useShareAppMessage` 中返回标题和页面路径。路径对应 [app.config.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.config.ts) 注册的页面。要在浏览器中打开内容，将站点的 HTTPS 地址与公开路径拼成完整网址。

| 内容 | 网站、PWA 和 App 的公开路径 | 小程序卡片路径 |
| --- | --- | --- |
| [版块](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/home.vue) | `/?board_id=3` | `/pages/home?board=3` |
| [帖子](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/topic.vue) | `/t/42` | `/pages/topic?id=42` |
| [公告](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/announcement.vue) | `/announcements/42` | `/pages/announcement?id=42` |

## 为公告添加分享按钮

小程序已支持转发公告。以下练习为网站、PWA 和 App 的公告页增加分享按钮。先[发布一条公告](./announcements.md#publish)用于测试。

### 1. 复用帖子分享逻辑

将 `Post.vue` 中的 `copy` 函数移入 `resources/js/forum.ts`，改为接收页面路径。将 `forum.ts` 的平台导入改为 `import { device, site } from './platform'`。文件已导入 `t` 并提供 `notice`。

```ts
export async function sharePage(path: string) {
  const link = site + path
  if (device.app) return device.app.share(link)
  await navigator.clipboard.writeText(link)
  notice(t('链接已复制'))
}
```

在 `Post.vue` 从 `../forum` 导入 `sharePage`，移除原来的 `notice` 导入。把分享按钮上的 `@click="copy"` 改为 `@click="sharePage(url)"`。这里的 `url` 已经是 `/t/42` 这样的页面路径。

### 2. 添加公告入口

在 [Announcement.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Announcement.vue) 中，给现有的 `../platform` 导入加上 `device`，给 `../forum` 导入加上 `sharePage`。将按钮放在公告的 `<header>` 内，紧接在 `<time>` 之后。

```vue
<button class="subtle push" @click="sharePage('/announcements/' + announcement.id)">
  {{ t(device.app ? '分享' : '复制链接') }}
</button>
```

使用 `/announcements/42` 分享公告详情。地址 `/messages/announcements` 打开登录用户的消息中心，`/api/bbs/announcements/42` 返回 JSON。

### 3. 检查结果

1. 在网站上打开已发布的公告，点击「复制链接」。用未登录的浏览器打开该网址，应能阅读公告。查看网页源代码，确认有标题和正文。
2. 重新[构建并安装 App](./mobile.md#build)，在同一篇公告上点击「分享」，检查系统分享面板中的网址与网站一致。
3. 完成[域名关联](./mobile.md#app-links)后，从手机的备忘录或消息应用打开链接。分别在 App 已退出和正在运行时测试，确认进入同一篇公告。
4. 在测试环境下架公告，重新请求公开页面和接口。两者都应停止返回原文。

## 常见问题

| 现象 | 检查方法 |
| --- | --- |
| 分享地址指向本机或测试站点 | 检查 `mobile/.env.local` 中的 `VITE_SITE_URL`，重新构建并安装 App |
| 网页刷新后出现 404 或只剩空白页面 | 确认反向代理把 `/t/` 和 `/announcements/` 交给 Go 处理，检查[网站部署](./operations.md) |
| 链接只能在浏览器中打开 | 检查系统的默认打开方式、站点关联文件、应用标识和签名。Android 还需要在清单中声明路径 |
| 已进入 App，页面却没有切换 | 比对链接与 `site` 的协议、域名和端口，再检查 [router.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/router.ts) 是否注册对应页面 |
