# 触觉反馈 · Haptics

`impact` 表示一次触碰反馈，`notification` 用于操作结果，连续选择可配合 `selectionStart`、`selectionChanged` 与 `selectionEnd`。设备可能没有振动能力，重要状态仍应提供文字或视觉反馈。

## 安装

```sh
npm install @capacitor/haptics
npx cap sync
```

## 选择完成时轻触反馈

```ts
import { Haptics, ImpactStyle } from '@capacitor/haptics'

await Haptics.impact({ style: ImpactStyle.Light })
```

## 方法签名

```ts
impact(options?: ImpactOptions | undefined) => Promise<void>
notification(options?: NotificationOptions | undefined) => Promise<void>
vibrate(options?: VibrateOptions | undefined) => Promise<void>
selectionStart() => Promise<void>
selectionChanged() => Promise<void>
selectionEnd() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-haptics.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/haptics.md) · [Apache-2.0](/licenses/capacitor.txt)
