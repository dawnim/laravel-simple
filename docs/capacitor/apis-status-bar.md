# 状态栏 · Status Bar

`setStyle` 调整图标明暗，`show`、`hide` 控制可见性。部分系统版本限制背景色和覆盖方式，使用布局安全区避让状态栏。

需要同时管理状态栏和底部导航栏时参阅[系统栏](apis-system-bars.md)。

## 安装

```sh
npm install @capacitor/status-bar
npx cap sync
```

## 调整状态栏图标

```ts
import { StatusBar, Style } from '@capacitor/status-bar'

await StatusBar.setStyle({ style: Style.Dark })
```

## 方法签名

```ts
setStyle(options: StyleOptions) => Promise<void>
setBackgroundColor(options: BackgroundColorOptions) => Promise<void>
show(options?: AnimationOptions | undefined) => Promise<void>
hide(options?: AnimationOptions | undefined) => Promise<void>
getInfo() => Promise<StatusBarInfo>
setOverlaysWebView(options: SetOverlaysWebViewOptions) => Promise<void>
addListener(eventName: 'statusBarVisibilityChanged', listenerFunc: VisibilityChangeListener) => Promise<PluginListenerHandle>
addListener(eventName: 'statusBarOverlayChanged', listenerFunc: OverlayChangeListener) => Promise<PluginListenerHandle>
```

---

[英文原文](../en/capacitor/apis-status-bar.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/status-bar.md) · [Apache-2.0](/licenses/capacitor.txt)
