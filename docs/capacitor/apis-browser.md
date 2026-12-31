# 系统浏览器窗口 · Browser

`open` 使用平台提供的浏览器界面打开网页。可监听 `browserFinished` 或 `browserPageLoaded`，离开页面时移除监听。

OAuth 等回跳场景通过[应用链接](guides-deep-links.md)接收结果，再由服务端核验登录状态。

## 安装

```sh
npm install @capacitor/browser
npx cap sync
```

## 打开帮助中心

```ts
import { Browser } from '@capacitor/browser'

await Browser.open({ url: 'https://docs.tealisle.com/' })
```

## 方法签名

```ts
open(options: OpenOptions) => Promise<void>
close() => Promise<void>
addListener(eventName: 'browserFinished', listenerFunc: () => void) => Promise<PluginListenerHandle>
addListener(eventName: 'browserPageLoaded', listenerFunc: () => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-browser.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/browser.md) · [Apache-2.0](/licenses/capacitor.txt)
