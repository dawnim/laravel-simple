# 应用内浏览器 · InAppBrowser

根据场景选择 `openInWebView`、`openInSystemBrowser` 或 `openInExternalBrowser`。前两种入口在应用内展示，后一种交给外部浏览器。

只对预期地址开放导航。登录回调按原协议校验，结束后移除浏览器事件监听。

## 安装

```sh
npm install @capacitor/inappbrowser
npx cap sync
```

## 交给外部浏览器打开

```ts
import { InAppBrowser } from '@capacitor/inappbrowser'

await InAppBrowser.openInExternalBrowser({ url: 'https://docs.tealisle.com/' })
```

## 方法签名

```ts
openInWebView(model: OpenInWebViewParameterModel) => Promise<void>
openInSystemBrowser(model: OpenInSystemBrowserParameterModel) => Promise<void>
openInExternalBrowser(model: OpenInDefaultParameterModel) => Promise<void>
close() => Promise<void>
addListener(eventName: "browserClosed" | "browserPageLoaded", listenerFunc: () => void) => Promise<PluginListenerHandle>
addListener(eventName: "browserPageNavigationCompleted", listenerFunc: (data: BrowserPageNavigationCompletedEventData) => void) => Promise<PluginListenerHandle>
removeAllListeners() => void
```

---

[英文原文](../en/capacitor/apis-inappbrowser.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/inappbrowser.md) · [Apache-2.0](/licenses/capacitor.txt)
