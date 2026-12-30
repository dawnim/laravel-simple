# 屏幕隐私 · Privacy Screen

`enable` 开启插件提供的隐私保护，`disable` 关闭，`isEnabled` 查询状态。进入敏感页面和离开页面时分别调整。

iOS 与 Android 对截屏、录制和系统任务预览的控制能力不同，按目标平台逐项验证。

## 安装

```sh
npm install @capacitor/privacy-screen
npx cap sync
```

## 离开敏感页面后关闭保护

```ts
import { PrivacyScreen } from '@capacitor/privacy-screen'
import { onMounted, onUnmounted } from 'vue'

onMounted(() => PrivacyScreen.enable())
onUnmounted(() => PrivacyScreen.disable())
```

## 方法签名

```ts
enable(config?: PrivacyScreenConfig | undefined) => Promise<{ success: boolean; }>
disable() => Promise<{ success: boolean; }>
isEnabled() => Promise<{ enabled: boolean; }>
```

---

[英文原文](../en/capacitor/apis-privacy-screen.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/privacy-screen.md) · [Apache-2.0](/licenses/capacitor.txt)
