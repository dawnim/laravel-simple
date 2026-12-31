---
pageClass: mobile-guide
---

# 移动应用与 PWA

手机网站、PWA 和 Capacitor App 共用 `resources/js/pages/` 下的 Vue 页面。微信小程序使用 `mini/src/pages/` 下的 Taro 页面。各端共用社区账号和数据。修改功能时，可先查阅[各端入口](./frontend.md#clients)。

<img src="../images/forum-mobile.webp" alt="社区首页、图文长帖与动态评论" width="2732" height="1806">

<img src="../images/forum-chat.webp" alt="聊天广场、广场设置和个人设置" width="2732" height="1806">

- **[手机网站](#web)**　部署 Go 服务和网站资源，读者打开链接即可浏览和发帖。
- **[PWA](#web)**　网站启用 HTTPS 后，读者可将社区添加到主屏幕。PWA 随网站更新。
- **[iOS 和 Android App](#run-app)**　分别构建安装包，可调用相机、系统分享和推送。页面修复可用[热更新](#live-updates)，原生插件变更需重新打包。
- **[微信小程序](#wechat)**　Taro 4 和 Vue 3 编译 `mini/` 下的小程序页面。小程序与网站、App 共用社区接口、数据类型和[主题色](./forum.md#appearance)。

[系统通知](#push) · [下载页](#download) · [开发命令速查](#build) · [模拟器运行](#simulator) · [打包 APK](#debug-apk) · [导出 IPA](#ipa)

## 网站和 PWA {#web}

1. 在项目根目录执行 `npm run build`，按[部署与维护](./operations.md)发布 Go 服务和 `public/`。将 `/t/{id}` 和 `/announcements/{id}` 等路由交给 Go 渲染，确保[首屏 HTML](./frontend.md#first-paint) 包含公开正文。
2. 从手机访问 HTTPS 首页。iPhone 在 Safari 的分享菜单中选择「添加到主屏幕」。Android 在浏览器菜单中选择「安装应用」或「添加到主屏幕」。
3. 从主屏幕打开社区，确认图标、名称和启动页。首次联网访问后，断网刷新一个论坛页面，应看到离线提示。恢复网络后刷新即可继续阅读。

`public/pwa/manifest.json` 定义名称、图标和启动地址。生产版网站通过 `resources/js/main.ts` 注册 `/sw.js`。它只缓存离线页和图标，帖子、消息、登录信息和 API 响应均不写入这份缓存。离线时无法浏览旧帖子或发送新内容。

### 登录有效期 {#session}

[登录和注册接口](https://github.com/dawnim/laravel-simple/blob/main/handlers/apitokens/apitokens.go)根据客户端提交的 `platform` 签发令牌。添加到主屏幕后，从图标打开独立窗口并登录，才能获得 PWA 的长期会话。已有网页令牌的有效期不变。

| 登录入口 | `platform` | 有效期 |
| --- | --- | --- |
| 普通浏览器标签页、微信小程序 | 不传 | 24 小时，到期重新登录 |
| 从主屏幕或桌面独立启动的 PWA | `pwa` | 90 天，活跃时续期 |
| iOS、Android App | `ios`、`android` | 90 天，活跃时续期 |

长期会话签发或续期满 24 小时后，下一次通过认证的请求会将到期时间延至请求后的第 90 天。退出登录会撤销当前会话及其推送绑定。

### 配置 App 下载页 {#download}

在论坛顶部选择「App」即可打开 `/download`。电脑端可扫码转到手机。原生 App 和以独立窗口运行的 PWA 会隐藏入口。

在服务端 `.env` 中配置以下地址，保存后重启 Go 服务。

- `APP_URL` 填写手机可访问的论坛 HTTPS 地址。二维码指向该地址下的 `/download`。
- `BBS_IOS_URL` 填写 App Store 链接。
- `BBS_ANDROID_URL` 填写应用商店链接或已签名的发布版 APK 地址。

两个平台的链接均可使用 HTTPS 网址或以 `/` 开头的站内路径。某个平台留空时，下载页会引导该平台的用户将网站添加到主屏幕。

如果用论坛直接分发 Android 安装包，将[已签名的发布版 APK](#debug-apk) 放到 `public/downloads/tealisle.apk`，再设置 `BBS_ANDROID_URL=/downloads/tealisle.apk`。该目录下的 APK 不随 Git 部署，更新时需单独上传。调试包、签名私钥和密码文件都不能放进 `public/`。

## 首次运行 App {#run-app}

选择[社区模板](./quickstart.md#cli)（`--template=bbs`）或克隆完整仓库。纯后台模板没有 `mobile/` 和 `mini/`。只开发手机网站或 PWA 时，使用[网站构建](#web)即可。

项目已包含 `mobile/ios/` 和 `mobile/android/`，无需重新创建原生工程。按目标平台准备 [Capacitor 开发环境](../capacitor/getting-started-environment-setup.md)。

| 环境 | 项目要求 |
| --- | --- |
| 通用 | Node.js 24+，用 `node -v` 检查 |
| iOS | macOS、Xcode 27+ 及命令行工具、iOS 16+ 模拟器 |
| Android | JDK 21、Android SDK 37、Platform Tools、API 26+ 模拟器。使用 IDE 时安装 Android Studio |

1. 按[快速开始](./quickstart.md)安装社区，保留开发服务运行。已安装的项目在根目录执行 `npm run dev` 或 `pnpm dev` 即可。先在网站发一篇帖子，稍后在 App 核对。
2. 另开终端，进入含 `go.mod` 的项目根目录。移动工程使用独立的 npm 锁文件，即使根目录使用 pnpm，也执行下面的命令。
3. 首次配置时复制环境文件。已有 `mobile/.env.local` 时跳过第二行。

```sh
npm --prefix mobile ci
cp mobile/.env.example mobile/.env.local
```

如果计划使用[热更新](#live-updates)，在首次构建安装包前执行一次 `npm run hot:keys`，让安装包内置验签公钥。已有密钥的项目沿用原密钥。

安装程序会在根目录安装 Vue、Vite 和编辑器等共享依赖。若需要重新安装，npm 项目执行 `npm ci`，pnpm 项目执行 `pnpm install --frozen-lockfile`。

### 连接本机服务 {#local}

`npm run mobile:dev` 默认连接 `http://127.0.0.1:8000`。构建 App 前，在 `mobile/.env.local` 中填写 `VITE_SITE_URL`，并将下方公钥替换为服务端 `.env` 的 `REVERB_APP_KEY`。

```dotenv
VITE_SITE_URL=http://127.0.0.1:8000
VITE_REVERB_URL=http://127.0.0.1:8080
VITE_REVERB_APP_KEY=替换为本机公钥
VITE_PUSH_ENABLED=false
```

`VITE_REVERB_URL` 使用 `http://` 或 `https://`，客户端据此选择 WS 或 WSS。调整服务端口时同步修改地址与下方转发命令。

- **iOS 模拟器** 可以直接连接 Mac，接着运行 `npm run ios`。
- **Android 模拟器** 使用 Debug 构建。启动模拟器后，在终端确认设备在线并转发两个端口，再运行 `npm run android`。
- **真机** 建议连接设备可访问的 HTTPS 测试站。手机上的 `127.0.0.1` 指向设备自身。移动构建仅允许 `localhost` 和 `127.0.0.1` 使用 HTTP。

```sh
adb devices
adb reverse tcp:8000 tcp:8000
adb reverse tcp:8080 tcp:8080
adb reverse --list
```

多台设备同时在线时，在 `adb` 后加 `-s 设备编号`。结束联调可分别执行 `adb reverse --remove tcp:8000` 和 `adb reverse --remove tcp:8080`。

本机 Reverb 默认允许 `localhost,127.0.0.1`。按完整来源限制时，允许 iOS 的 `capacitor://localhost` 和本机 HTTP 调试下 Android 的 `http://localhost`。

## 移动开发命令速查 {#build}

以下命令在**项目根目录**执行。打开 IDE 和打包的命令都会自动构建并同步资源。打包时无需启动开发服务，生成的文件只保存在本机。

| 命令 | 用途 |
| --- | --- |
| `npm run dev` | 一起启动网站、后台、Go 服务、队列、调度与 WebSocket。网站入口为 `http://127.0.0.1:8000/` |
| `npm run build` | 构建网站和后台到 `public/build/`。PWA 随网站发布 |
| `npm run wechat:dev` | 编译[微信小程序](#wechat)到 `mini/dist/`，监听文件变化 |
| `npm run wechat:check` | 检查小程序类型，不生成构建文件 |
| `npm run wechat:build` | 编译一次小程序，供预览或上传 |
| `npm run mobile:dev` | 单独启动 App 的 Vite 浏览器预览，按终端地址访问。需要可用的 API 服务 |
| `npm run mobile:build` | 构建 `mobile/dist/`，再执行 `cap sync`，同步网页资源和插件到两个原生工程 |
| `npm run hot:keys` | 首次生成 App 热更新签名密钥，保存在 `mobile/keys/` |
| `npm run build:hot` | 按 `HOT_VERSION` 构建并签名[热更新资源包](#live-updates)，输出到 `mobile/build/hot/` |
| `npm run ios` | 同步后打开 Xcode。选择 App 和模拟器，按 ⌘R 运行 |
| `npm run android` | 同步后打开 Android Studio。等待 Gradle 同步，选择设备并点击 Run |
| `npm run build:apk` | 生成[可安装的 APK](#debug-apk)。默认使用调试签名，配置发布密钥后生成签名 Release 包 |
| `npm run build:ipa` | 在 Mac 上归档并[导出 IPA](#ipa)，默认供已注册的测试设备安装 |
| `npm run build:android` | 生成 [Google Play 使用的 AAB](#distribution)，与 APK 共用发布密钥 |
| `npm run build:ios` | 只生成 [Xcode 归档](#distribution)，适合稍后在 Xcode 中选择分发方式 |

网站 Vite 通常占用 5173。要固定 App 预览地址并检查移动端类型，在根目录执行以下命令。预览只验证网页布局和接口，相机、系统分享和通知需在原生端验证。

```sh
npx vue-tsc --noEmit -p mobile/tsconfig.json
npm run mobile:dev -- --host 127.0.0.1 --port 5174 --strictPort
```

### 从命令行运行模拟器 {#simulator}

先在根目录执行 `npm run mobile:build`，再进入 `mobile/`。选择一个平台，用 [`cap run --list`](../capacitor/cli-commands-run.md) 返回的 Target ID 替换示例值。刚完成同步时可加 `--no-sync`，避免重复同步。

```sh
# iOS
npx cap run ios --list
npx cap run ios --target "模拟器ID" --no-sync
```

```sh
# Android
npx cap run android --list
npx cap run android --target emulator-5554 --no-sync
```

打开网页上刚发布的帖子，确认连到了同一站点。再用另一个账号发送私信，验证[实时消息](./realtime.md)。公钥为空时客户端会定时拉取更新，消息稍后出现并不能证明 WebSocket 已连接。

### 在 mobile/ 目录单独操作 {#mobile-scripts}

`mobile/` 有自己的 `package.json`。这里的 `npm run dev` 只启动移动预览，`npm run build` 等同于根目录的 `npm run mobile:build`。其余同名脚本直接使用上次同步的资源。

| 在 `mobile/` 执行 | 实际操作 |
| --- | --- |
| `npm run ios` / `npm run android` | [打开原生工程](../capacitor/cli-commands-open.md)，适合只修改 Swift 或 Android 代码后继续调试 |
| `npm run build:apk` / `npm run build:ipa` | 使用已经同步的资源生成 Android 或 iOS 安装包 |
| `npm run build:ios` / `npm run build:android` | 直接归档 iOS 或构建 Android AAB，跳过网页构建和同步 |
| `npx cap ls` | 查看各平台安装的插件 |
| `npx cap copy android` | [复制](../capacitor/cli-commands-copy.md)已有的 `dist/` 和配置到 Android 工程 |
| `npx cap sync android` | [同步](../capacitor/cli-commands-sync.md)现有资源并更新原生依赖。指定 `ios` 可只同步 iOS，省略平台会同步两端 |

修改 Vue、样式或 `mobile/.env.local` 后，回到根目录重新运行 `npm run mobile:build`，再从 IDE 启动。单独执行 `cap sync` 不会重新编译 Vue。

## 连接线上服务 {#production}

同域部署时，网站和 App 通过同一域名访问接口与 WebSocket。以下配置写入 `mobile/.env.local`，替换示例域名和公钥后重新构建。

```dotenv
VITE_SITE_URL=https://forum.example.com
VITE_REVERB_URL=
VITE_REVERB_APP_KEY=替换为线上公钥
VITE_PUSH_ENABLED=false
```

- `VITE_SITE_URL` 用于 API、附件和分享链接，只取协议、域名和端口。省略 `VITE_REVERB_URL` 时，实时连接沿用该地址。网关独立部署时可填写 `https://ws.example.com`。
- 打包前，将 `VITE_REVERB_APP_KEY` 设为服务端的 `REVERB_APP_KEY` 公钥。缺少公钥时，App 登录后每 12 秒轮询一次。安装后进入聊天广场，确认 WebSocket 已连接。
- 这些值会写入安装包。应用密钥、`REVERB_APP_SECRET`、推送网关令牌和签名凭据都应留在受控环境中。
- API 和 WebSocket 分别校验来源。若代理或中间件限制 `/api/*` 跨域访问，允许 iOS 的 `capacitor://localhost` 和 Android 的 `https://localhost`，放行 `OPTIONS` 预检及 `Authorization`、`Content-Type` 请求头。

在**服务端** `.env` 中配置网关允许的来源，然后重启网关。使用 `mobile:dev` 时还需允许实际的开发服务器来源。

```dotenv
REVERB_APP_ALLOWED_ORIGINS=forum.example.com,capacitor://localhost,https://localhost
```

## 原生能力 {#native}

`mobile/main.ts` 接入设备功能，共享页面通过 `resources/js/platform.ts` 调用。新增[插件](../capacitor/basics-using-plugins.md)时，在 `mobile/` 安装依赖，回到项目根目录执行 `npm run mobile:build`，再编译原生工程。

| 场景 | 行为及验证方法 |
| --- | --- |
| 登录 | App 按站点将令牌保存在设备安全存储中。重新启动 App，验证能恢复[有效会话](#session) |
| 拍照与选图 | [Camera](../capacitor/apis-camera.md) 返回的图片转为 `File`，沿用[论坛上传流程](./media.md#upload)。从设备选图或从个人图库复用旧图，均可发布 |
| 分享与保存 | [Share](../capacitor/apis-share.md) 分享公开网页地址。保存文件时先写入 [Filesystem](../capacitor/apis-filesystem.md) 缓存，再打开系统分享面板 |
| 返回 | [App](../capacitor/apis-app.md) 处理应用链接和 Android 返回键。先关闭弹窗、输入面板、全屏编辑器或菜单，再按页面导航返回。在首页没有历史记录时可最小化应用 |
| 键盘 | 在[聊天](./forum.md#chat)中输入多行文字，确认表情面板不遮挡输入框，键盘发送键只发送一次。调整[键盘](../capacitor/apis-keyboard.md)后再检查横屏和底部安全区 |

### 更换应用标识和域名 {#app-links}

默认应用标识为 `com.tealisle.bbs`。修改 `mobile/capacitor.config.ts` 中的 `appId` 时，同时修改 iOS 的 Bundle Identifier，以及 Android 的 `applicationId`、`namespace`、原生包路径和 `res/values/strings.xml` 中的标识。

将 `VITE_SITE_URL` 改为目标站点。若希望手机点击帖子链接时打开 App，还需配置网站与应用之间的关联。

- **iOS**　在开发者后台为 App ID 开通 Associated Domains。在 `mobile/ios/App/App/App.entitlements` 填写 `applinks:你的域名`。网站关联文件使用实际的 App ID 前缀和 Bundle ID。参见 [Apple 域名关联](https://developer.apple.com/documentation/xcode/supporting-associated-domains)。
- **Android**　更新 `mobile/android/app/src/main/AndroidManifest.xml` 的 `android:host`。网站关联文件填写应用包名和发布签名证书的 SHA-256 指纹。启用 Play App Signing 的项目使用应用签名证书，上传证书的指纹可能不同。参见 [Android 网站关联](https://developer.android.com/training/app-links/configure-assetlinks)。

按[应用链接示例](../capacitor/guides-deep-links.md)生成两个关联文件。替换示例域名，确认以下地址直接返回 HTTP 200 和 JSON。重新打包安装后，按[分享链接与 App 跳转](./sharing.md)验证已安装和未安装两种情况。

```sh
curl -i https://forum.example.com/.well-known/apple-app-site-association
curl -i https://forum.example.com/.well-known/assetlinks.json
```

## 系统通知 {#push}

[WebSocket](./realtime.md) 负责在线更新。浏览器和 PWA 使用 Web Push，原生 App 通过 GoRush 转发给 APNs 或 FCM。两条推送通道可独立开启。微信小程序在前台接收实时消息，返回前台时同步未读数。

### 网站和 PWA 开启 Web Push {#web-push}

使用 HTTPS 部署[生产版网站](#web)，确认浏览器已注册 `/sw.js`。首次配置时，在可信终端用 [web-push 命令行工具](https://github.com/web-push-libs/web-push#command-line)生成一对 VAPID 密钥。

```sh
npx web-push generate-vapid-keys --json
```

将输出的两个值写入**服务端** `.env`，填写站点维护者的联系邮箱。所有应用节点和队列进程共用这对密钥，日常部署时沿用原值。私钥只保存在服务端。

```dotenv
WEB_PUSH_PUBLIC_KEY=替换为输出中的publicKey
WEB_PUSH_PRIVATE_KEY=替换为输出中的privateKey
WEB_PUSH_SUBJECT=mailto:ops@example.com
```

1. 重启 Go 服务和[队列进程](./queue.md)。服务端检查公私钥是否匹配。配置缺失或密钥不匹配时，个人设置会提示「本站暂未开启系统通知」。
2. 在支持推送的浏览器登录，打开「个人设置 → 接收系统通知」，允许浏览器发送通知。[iPhone 和 iPad](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/) 需使用 iOS 或 iPadOS 16.4 及以上版本，先添加到主屏幕，再从图标打开。
3. 将网页切到后台，在另一台设备上用其他账号发一条私信。点击通知，确认能打开对应会话。关闭「接收系统通知」可取消当前浏览器的订阅。

排查时，在浏览器网络面板查看 `GET /api/web-push` 返回的公钥和当前会话的订阅地址。开启时客户端用 `PUT` 绑定订阅，关闭时用 `DELETE` 解绑。[投递任务](https://github.com/dawnim/laravel-simple/blob/main/jobs/send_web_push.go)收到推送服务的 `404` 或 `410` 后会清理失效订阅。

### iOS 和 Android App 开启推送 {#native-push}

1. iOS 在 Xcode 的 App → Signing & Capabilities 添加 Push Notifications，配置签名和 APNs。Android 在 Firebase 注册同一包名，将 `google-services.json` 放入 `mobile/android/app/`。详见[远程推送](../capacitor/apis-push-notifications.md)。
2. 在 [GoRush](https://github.com/appleboy/gorush) 配置 APNs 和 FCM，并在网关或代理启用 HTTPS 和 Bearer 校验。服务端 `.env` 填写 `GORUSH_URL=https://push.example.com/api/push` 和 `GORUSH_TOKEN`，重启服务及[队列进程](./queue.md)。任一项为空时停用原生推送。
3. 在移动端设置 `VITE_PUSH_ENABLED=true`，重新构建并安装。用户登录并允许通知后，客户端通过 `POST /api/devices` 将平台和设备令牌绑定到当前会话。退出登录会撤销该会话。
4. 将 App 切至后台，用另一个账号发送私信。点击通知，确认能进入对应会话。

### 哪些消息会提醒 {#delivery}

[推送任务](https://github.com/dawnim/laravel-simple/blob/main/jobs/send_push.go)在投递前检查会话、内容可见性和[聊天广场的提醒设置](./forum.md#lobby)。私信和互动通知若已在另一台设备上读过，任务会跳过。通知只显示通用提示，点击后由客户端登录读取正文。

```mermaid
flowchart TD
    A["新消息或互动通知"] --> B["队列检查收件人和提醒设置"]
    B --> C{"有符合条件的订阅或设备吗？"}
    C -->|没有| D["结束"]
    C -->|网站或 PWA| E["Web Push → Service Worker"]
    C -->|原生 App| F["GoRush → APNs 或 FCM"]
    E --> G["点击提醒，打开会话或帖子"]
    F --> G
```

## 发布和排错 {#release}

```mermaid
flowchart TD
    A[共用 Vue 页面] -->|npm run build| B["public/build/"]
    A -->|npm run mobile:build| C[Capacitor 同步原生工程]
    I[Taro 4 页面] -->|npm run wechat:build| K["mini/dist/"]
    B -->|随 Go 服务部署| E[网站和 PWA]
    C -->|签名打包| G[iOS 和 Android]
    A -->|npm run build:hot| L["mobile/build/hot/"]
    L -->|deploy.sh| G
    K -->|微信开发者工具上传| J[微信小程序]
    E & G & J --> H[论坛 API 与 WebSocket]
```

### App 热更新 {#live-updates}

打开「我的」，点个人卡片右下角的 `app v1.0.7 · res v1.0.8`，可查看更新说明或手动检查更新。前者是安装包版本，后者是正在运行的页面资源版本。使用内置资源时两者相同。

**首次打包**时在项目根目录执行一次 `npm run hot:keys`。将 `mobile/keys/private.pem` 存放在可信的签名环境并安全备份，切勿提交或上传到站点公开目录。构建 APK 或 IPA 时需有对应的 `public.pem`。未内置公钥的旧包要先升级一次整包。

**发布页面修复**时，假设 Android 的 `versionName` 和 iOS 的 `MARKETING_VERSION` 都是 `1.0.7`。沿用整包构建时的 [`mobile/.env.local`](#production)，在根目录执行以下命令。

```sh
HOT_VERSION=1.0.8 HOT_NOTES='修复评论区布局' npm run build:hot
```

把 `mobile/build/hot/` 下的 `1.0.8.zip` 和 `manifest.json` 一起[发布到站点](./operations.md#hot)。`HOT_NOTES` 可省略。资源版本使用三段数字，必须高于原生版本和已发布的资源版本。签名绑定站点和原生版本。此包只适用于同一站点、原生版本为 `1.0.7` 的设备。

```mermaid
flowchart TD
    A[启动后检查更新] --> B{有兼容新版？}
    B -->|否| C[继续使用当前版本]
    B -->|是| D[验签、后台下载并核对 SHA-256]
    D -->|失败| C
    D -->|成功| E[下次冷启动加载新资源]
    E --> F{按时就绪？}
    F -->|是| G[保留新版]
    F -->|否| H[回滚并跳过失败版本]
```

更新不会打断输入。切到后台再回来仍使用当前资源。测试时先登录并保存草稿，确认下载完成后彻底退出再打开，检查版本、登录状态与草稿。新资源启动超时会触发 [Capacitor Updater 回滚](https://capgo.app/docs/plugins/updater/self-hosted/manual-update/)。修复后用更高的版本号重新发布。

在后台「系统设置 → 应用更新」调整策略。

| 设置 | 行为 |
| --- | --- |
| 开启热更新 | 默认开启。关闭后停止新下载。已下载的资源仍在下次冷启动生效，整包升级提示不受影响 |
| Android 最低版本、iOS 最低版本 | 默认留空。设为 `1.0.7` 等版本号并配置对应的[下载地址](#download)后，更低版本会收到整包升级提示 |
| 强制整包升级 | 默认关闭。开启后，低于最低版本的用户无法跳过升级提示。先验证下载链接可用 |

原生代码、权限或插件变化需发整包。iOS 发布前核对 [App Store 审核指南 2.5.2](https://developer.apple.com/app-store/review/guidelines/#software-requirements)，不得通过下载代码新增或改变应用功能。

### Android 打包与试装 {#debug-apk}

在项目根目录运行下方命令。首次试装无需准备密钥，Android 会自动使用调试签名。

```sh
npm run build:apk
```

连接测试设备并开启 USB 调试。默认安装包位于下方命令所示的路径。

```sh
adb install -r mobile/android/app/build/outputs/apk/debug/app-debug.apk
```

**生成签名发布包**。准备好[发布密钥](https://developer.android.com/studio/publish/app-signing)，将 `mobile/android/keystore.properties.example` 复制为同目录的 `keystore.properties`，填写三个值。密钥文件建议放在仓库外。

```properties
storeFile=/path/to/upload.jks
storePassword=密钥库密码
keyAlias=upload
```

若密钥有独立密码，再填写 `keyPassword`。重新运行 `npm run build:apk`，产物为 `mobile/android/app/build/outputs/apk/release/app-release.apk`。签名错误时构建会失败。配置文件已加入 Git 忽略列表，请勿提交密钥或密码。

调试包和发布包签名不同，无法相互覆盖安装。卸载旧包会清除本机应用数据。Windows 下也可先运行 `npm run mobile:build`，进入 `mobile/android/` 执行 `.\gradlew.bat :app:assembleApk`。

### iOS 导出 IPA {#ipa}

在 Mac 上执行 `npm run ios` 打开 Xcode。首次打包时，在 App 的 **Signing & Capabilities** 中选择 Team，核对 Bundle Identifier 和 Associated Domains。确认本机钥匙串中有可用的签名证书及私钥，描述文件匹配应用和[测试设备](https://developer.apple.com/documentation/xcode/distributing-your-app-to-registered-devices)。之后直接在项目根目录运行。

```sh
npm run build:ipa
```

命令先归档，再将 IPA 导出到 `mobile/build/ipa/`。默认使用 Xcode 选定的团队和 `debugging` 导出方式。脚本自动生成 `ExportOptions.plist`。只在需要指定团队或更换分发方式时修改 `mobile/.env.local`。

```dotenv
IOS_TEAM_ID=ABCDE12345
IOS_EXPORT_METHOD=debugging
```

将示例团队 ID 换成你的 Apple 团队 ID。开发设备使用 `debugging`，向已注册设备分发测试包使用 `release-testing`，准备提交 App Store Connect 时使用 `app-store-connect`。三种方式都只导出本地文件。模拟器调试使用 `npm run ios`。

### 商店分发与归档 {#distribution}

切回[正式站点](#production)并核对应用标识。iOS 在 Xcode 设置 Version 和 Build。Android 在 `mobile/android/app/build.gradle` 更新 `versionName` 和 `versionCode`。

| 命令 | 产物与下一步 |
| --- | --- |
| `npm run build:ios` | 生成 `mobile/build/TealIsle.xcarchive`。用 Xcode 打开归档，选择分发方式，导出 IPA 或上传至 [App Store](../capacitor/ios-deploying-to-app-store.md) |
| `npm run build:android` | 生成 `mobile/android/app/build/outputs/bundle/release/app-release.aab`。已配置[发布密钥](#debug-apk)时自动签名，未配置时生成未签名的 AAB。上传至 [Google Play](../capacitor/android-deploying-to-google-play.md) 前需签名 |

### 常见问题 {#troubleshooting}

| 现象 | 优先检查 |
| --- | --- |
| Xcode 提示缺少团队或描述文件 | 核对 Team、Bundle Identifier、所需权限和签名证书。设置了 `IOS_TEAM_ID` 时，它会覆盖工程里的 Team |
| 找不到 `adb` | 确认已安装 Android SDK Platform Tools，并将 SDK 下的 `platform-tools/` 加入 `PATH` |
| Gradle 提示 `languageVersion=21` | 相机插件需要 JDK 21。将终端的 `JAVA_HOME` 和 Android Studio 的 Gradle JDK 指向 JDK 21，在 `mobile/android/` 运行 `./gradlew -q javaToolchains` 核对 |
| App 能启动，主题列表为空或请求失败 | 从设备访问站点，核对 HTTPS 证书、API 跨域配置和 WebView 来源 |
| 网站已更新，App 仍是旧页面 | 在「我的」查看版本，核对[热更新清单](./operations.md#hot)是否匹配原生版本。整包升级时确认已安装新包 |
| 聊天有延迟 | 核对 Reverb 公钥、来源和代理的 WebSocket 转发。离线重连时客户端会重新同步未读状态 |
| 私信正常，收不到系统通知 | 核对通知权限、登录有效期、未读状态和队列。网站检查 [Web Push 订阅](#web-push)，原生 App 检查 [GoRush 日志和平台回执](#native-push) |
| 找不到 Swift 包或 Gradle 依赖 | 先安装 `mobile/` 的依赖并同步，再查看 [iOS](../capacitor/ios-troubleshooting.md) 或 [Android](../capacitor/android-troubleshooting.md) 排错指南 |

## 微信小程序 {#wechat}

选择 `bbs` 模板或克隆完整仓库。[小程序工程](https://github.com/dawnim/laravel-simple/tree/main/mini)用 Taro 4 和 Vue 3 编写页面和导航。它与网站共用[社区接口](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts)、帖子操作栏、聊天消息合并逻辑和[主题色](./forum.md#appearance)。用已有的论坛用户名或邮箱配合密码登录即可。

### 本机联调

1. 按[快速开始](./quickstart.md)安装社区，在一个终端保持 `npm run dev` 运行。
2. 另开终端，进入项目根目录。小程序使用独立的 `mini/package-lock.json`。已有 `mini/.env.local` 时跳过第二行。

   ```sh
   npm --prefix mini ci
   cp mini/.env.example mini/.env.local
   ```

3. 按下方配置修改 `mini/.env.local`。公钥取自服务端 `.env` 的 `REVERB_APP_KEY`。

   ```dotenv
   TARO_APP_SITE_URL=http://127.0.0.1:8000
   TARO_APP_REVERB_URL=ws://127.0.0.1:8080
   TARO_APP_REVERB_APP_KEY=替换为本机公钥
   ```

4. 运行 `npm run wechat:dev`，用微信开发者工具导入 **`mini/`**。[project.config.json](https://github.com/dawnim/laravel-simple/blob/main/mini/project.config.json) 已将小程序根目录指向 `dist/`。默认 `touristappid` 供本地调试。如果开发者工具拦截本机请求，仅在这次本地调试中关闭域名校验。
5. 打开网站发布的帖子，登录后回复一张图片，回到网站核对。再用另一个账号发私信，核对[频道授权](./realtime.md#channels)和未读数。转发[帖子卡片](./sharing.md)后，确认接收者能打开同一篇帖子。

[构建配置](https://github.com/dawnim/laravel-simple/blob/main/mini/config/index.js)在编译时读取环境变量，改动后需重启监听。开发模式默认连接 `http://127.0.0.1:8000`。运行 `npm run wechat:build` 前必须设置 `TARO_APP_SITE_URL`。只有 `127.0.0.1` 和 `localhost` 可以使用 HTTP。

WebSocket 默认沿用站点的主机和端口。若 Reverb 使用独立端口，在 `TARO_APP_REVERB_URL` 填入网关地址，无需追加 `/app/` 路径。未配置公钥时，小程序在前台每 12 秒同步一次。切入后台时停止同步并断开连接，返回前台后重新连接。`REVERB_APP_SECRET` 只保留在服务端。

如果新增的版块图标显示为井号，在 `mini/.env.local` 中[补充图标名称](./structure.md#board-icon)后重新构建。

### 真机预览和发布

在 `mini/project.config.json` 填入自己的小程序 AppID。手机上的 `127.0.0.1` 指向手机自身。按[主站部署示例](./operations.md#site)修改 `mini/.env.local`，使用手机可访问的 HTTPS 站点、WSS 网关和目标站点的公钥。在小程序后台为 `request`、`uploadFile`、`downloadFile` 配置对应的 HTTPS 合法域名，为 `socket` 配置 WSS 合法域名，恢复域名校验。

开发监听和生产构建都会写入 `mini/dist/`。先停止监听，再执行以下命令。

```sh
npm run wechat:check
npm run wechat:build
```

在开发者工具中扫码预览，确认后上传并提交审核。网站和小程序分别发布，公开帖子的 `/t/42` 等网址继续交给 Go 输出[首屏 HTML](./forum.md#seo)。
