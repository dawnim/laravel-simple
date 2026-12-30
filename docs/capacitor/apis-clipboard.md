# 剪贴板 · Clipboard

用 `write` 写入文本、网址或图片，用 `read` 读取当前数据及类型。浏览器和系统可能要求用户主动触发或授权。避免在页面加载时读取剪贴板，也避免将其中的敏感内容写入日志。

## 安装

```sh
npm install @capacitor/clipboard
npx cap sync
```

## 复制帖子地址

```ts
import { Clipboard } from '@capacitor/clipboard'

await Clipboard.write({ string: 'https://tealisle.com/t/42' })
```

## 方法签名

```ts
write(options: WriteOptions) => Promise<void>
read() => Promise<ReadResult>
```

---

[英文原文](../en/capacitor/apis-clipboard.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/clipboard.md) · [Apache-2.0](/licenses/capacitor.txt)
