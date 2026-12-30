# 运动传感器 · Motion

通过 `addListener` 订阅设备加速度或方向变化。某些浏览器要求在用户手势中申请传感器权限。

按页面需要限制更新频率，离开页面时移除监听。考虑横竖屏变化对坐标轴的影响。

## 安装

```sh
npm install @capacitor/motion
npx cap sync
```

## 读取设备方向

```ts
import { Motion } from '@capacitor/motion'
import { onUnmounted } from 'vue'

const handle = Motion.addListener('orientation', event => {
  console.log(event.alpha, event.beta, event.gamma)
})
onUnmounted(async () => (await handle).remove())
```

## 方法签名

```ts
addListener(eventName: 'accel', listenerFunc: AccelListener) => Promise<PluginListenerHandle>
addListener(eventName: 'orientation', listenerFunc: OrientationListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-motion.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/motion.md) · [Apache-2.0](/licenses/capacitor.txt)
