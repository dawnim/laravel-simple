# 文字缩放 · Text Zoom

`getPreferred` 获取用户偏好，`get` 读取当前比例，`set` 修改缩放。需要恢复时以用户偏好为准。

放大字体后检查表单、底部导航、弹窗和长文本，保持内容可读与操作可达。

## 安装

```sh
npm install @capacitor/text-zoom
npx cap sync
```

## 恢复系统偏好

```ts
import { TextZoom } from '@capacitor/text-zoom'

const { value } = await TextZoom.getPreferred()
await TextZoom.set({ value })
```

## 方法签名

```ts
get() => Promise<GetResult>
getPreferred() => Promise<GetPreferredResult>
set(options: SetOptions) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-text-zoom.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/text-zoom.md) · [Apache-2.0](/licenses/capacitor.txt)
