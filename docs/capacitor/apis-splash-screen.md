# 启动画面 · Splash Screen

`show` 展示启动画面，`hide` 在首屏可以操作时关闭。手动隐藏时要考虑首屏数据请求失败的场景，避免持续遮挡页面。

启动资源与背景色按系统版本和深浅色分别验证，Android 12 及以上还需考虑系统启动画面规则。

## 安装

```sh
npm install @capacitor/splash-screen
npx cap sync
```

## 首屏加载完成后收起

```ts
import { SplashScreen } from '@capacitor/splash-screen'
import { onMounted } from 'vue'

onMounted(() => SplashScreen.hide())
```

## 方法签名

```ts
show(options?: ShowOptions | undefined) => Promise<void>
hide(options?: HideOptions | undefined) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-splash-screen.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/splash-screen.md) · [Apache-2.0](/licenses/capacitor.txt)
