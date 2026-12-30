# 屏幕阅读器 · Screen Reader

`isEnabled` 检查系统读屏状态，`speak` 播报必要的动态提示。页面保留正确的语义、可访问名称和焦点顺序。

实时消息应控制播报频率，避免和系统已读出的按钮及状态提示重复。

## 安装

```sh
npm install @capacitor/screen-reader
npx cap sync
```

## 播报操作结果

```ts
import { ScreenReader } from '@capacitor/screen-reader'

const { value } = await ScreenReader.isEnabled()
if (value) await ScreenReader.speak({ value: '草稿已保存' })
```

## 方法签名

```ts
isEnabled() => Promise<{ value: boolean; }>
speak(options: SpeakOptions) => Promise<void>
addListener(eventName: 'stateChange', listener: StateChangeListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-screen-reader.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/screen-reader.md) · [Apache-2.0](/licenses/capacitor.txt)
