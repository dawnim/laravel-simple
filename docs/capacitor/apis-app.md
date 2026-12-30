# 应用生命周期 · App

`getState` 可读取当前活跃状态。订阅 `appStateChange`、`pause` 和 `resume` 后，可以按前后台切换暂停与恢复任务。

冷启动通过 `getLaunchUrl` 读取链接，运行时通过 `appUrlOpen` 处理。Android 打开相机等系统页面后进程可能被回收，可监听 `appRestoredResult` 取回结果。处理返回键时优先关闭弹窗或回退页面。

## 安装

```sh
npm install @capacitor/app
npx cap sync
```

## 读取冷启动链接

```ts
import { App } from '@capacitor/app'

const launch = await App.getLaunchUrl()
if (launch) {
  const url = new URL(launch.url)
  if (url.origin === 'https://tealisle.com') {
    console.log(url.pathname)
  }
}
```

## 方法签名

```ts
exitApp() => Promise<void>
getInfo() => Promise<AppInfo>
getState() => Promise<AppState>
getLaunchUrl() => Promise<AppLaunchUrl | undefined>
minimizeApp() => Promise<void>
getAppLanguage() => Promise<AppLanguageCode>
toggleBackButtonHandler(options: ToggleBackButtonHandlerOptions) => Promise<void>
toggleEdgeGestureHandler(options: ToggleEdgeGestureHandlerOptions) => Promise<void>
addListener(eventName: 'appStateChange', listenerFunc: StateChangeListener) => Promise<PluginListenerHandle>
addListener(eventName: 'pause', listenerFunc: () => void) => Promise<PluginListenerHandle>
addListener(eventName: 'resume', listenerFunc: () => void) => Promise<PluginListenerHandle>
addListener(eventName: 'appUrlOpen', listenerFunc: URLOpenListener) => Promise<PluginListenerHandle>
addListener(eventName: 'appRestoredResult', listenerFunc: RestoredListener) => Promise<PluginListenerHandle>
addListener(eventName: 'backButton', listenerFunc: BackButtonListener) => Promise<PluginListenerHandle>
addListener(eventName: 'edgeGesture', listenerFunc: EdgeGestureListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-app.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/app.md) · [Apache-2.0](/licenses/capacitor.txt)
