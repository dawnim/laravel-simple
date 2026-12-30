# 系统栏 · System Bars

`SystemBars` 随 `@capacitor/core` 提供。`setStyle` 控制系统栏样式，`show` 和 `hide` 切换可见性，`setAnimation` 设置过渡。跟随主题变化检查浅色与深色图标的可读性。

系统栏显示状态可能被导航或系统手势改变，返回页面后重新核对可用区域。

## 设置系统栏明暗

```ts
import { SystemBars, SystemBarsStyle } from '@capacitor/core'

await SystemBars.setStyle({ style: SystemBarsStyle.Dark })
```

## 方法签名

```ts
setStyle(options: SystemBarsStyleOptions) => Promise<void>
getStyle(options?: SystemBarsGetStyleOptions) => Promise<SystemBarsGetStyleResult>
show(options?: SystemBarsVisibilityOptions) => Promise<void>
hide(options?: SystemBarsVisibilityOptions) => Promise<void>
setAnimation(options: SystemBarsAnimationOptions) => Promise<void>
addListener(eventName: 'statusTap', listenerFunc: () => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-system-bars.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/system-bars.md) · [Apache-2.0](/licenses/capacitor.txt)
