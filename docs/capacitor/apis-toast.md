# 短提示 · Toast

调用 `show` 显示简短反馈，可以指定文字、时长和位置。各平台对显示位置和时长有自己的限制。

适合复制成功等轻量提示。需要用户处理的错误应同时在相关字段或操作区域提供可持续查看的说明。

## 安装

```sh
npm install @capacitor/toast
npx cap sync
```

## 显示轻量提示

```ts
import { Toast } from '@capacitor/toast'

await Toast.show({ text: '地址已复制', duration: 'short' })
```

## 方法签名

```ts
show(options: ShowOptions) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-toast.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/toast.md) · [Apache-2.0](/licenses/capacitor.txt)
