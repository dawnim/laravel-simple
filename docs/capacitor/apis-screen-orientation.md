# 屏幕方向 · Screen Orientation

`orientation` 获取当前方向，`lock` 锁定，`unlock` 解除。监听 `screenOrientationChange` 可以在方向变更后调整布局。

iPad 分屏、Android 大屏和 Web 全屏策略可能限制方向锁定，布局仍应适配可用宽度。

## 安装

```sh
npm install @capacitor/screen-orientation
npx cap sync
```

## 进入和退出横屏阅读

```ts
import { ScreenOrientation } from '@capacitor/screen-orientation'
import { onMounted, onUnmounted } from 'vue'

onMounted(() => ScreenOrientation.lock({ orientation: 'landscape' }))
onUnmounted(() => ScreenOrientation.unlock())
```

## 方法签名

```ts
orientation() => Promise<ScreenOrientationResult>
lock(options: OrientationLockOptions) => Promise<void>
unlock() => Promise<void>
addListener(eventName: 'screenOrientationChange', listenerFunc: (orientation: ScreenOrientationResult) => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-screen-orientation.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/screen-orientation.md) · [Apache-2.0](/licenses/capacitor.txt)
