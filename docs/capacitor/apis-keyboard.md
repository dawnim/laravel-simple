# 软键盘 · Keyboard

订阅 `keyboardWillShow`、`keyboardDidShow` 和对应隐藏事件。需要自行调整布局时读取 `keyboardHeight`，检查 WebView 是否已随键盘缩小，避免重复增加底部空白。

聊天页应分别检查输入框聚焦、切换表情面板、按返回键和收起键盘后的滚动位置。

## 安装

```sh
npm install @capacitor/keyboard
npx cap sync
```

## 在聊天页订阅键盘高度

```ts
import { Keyboard } from '@capacitor/keyboard'
import { onUnmounted } from 'vue'

const handle = Keyboard.addListener('keyboardDidShow', ({ keyboardHeight }) => {
  console.log('键盘高度', keyboardHeight)
})
onUnmounted(async () => (await handle).remove())
```

## 方法签名

```ts
show() => Promise<void>
hide() => Promise<void>
setAccessoryBarVisible(options: { isVisible: boolean; }) => Promise<void>
setScroll(options: { isDisabled: boolean; }) => Promise<void>
setStyle(options: KeyboardStyleOptions) => Promise<void>
setResizeMode(options: KeyboardResizeOptions) => Promise<void>
getResizeMode() => Promise<KeyboardResizeOptions>
addListener(eventName: 'keyboardWillShow', listenerFunc: (info: KeyboardInfo) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'keyboardDidShow', listenerFunc: (info: KeyboardInfo) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'keyboardWillHide', listenerFunc: () => void) => Promise<PluginListenerHandle>
addListener(eventName: 'keyboardDidHide', listenerFunc: () => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-keyboard.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/keyboard.md) · [Apache-2.0](/licenses/capacitor.txt)
