# 原生对话框 · Dialog

`alert` 用于提示，`confirm` 返回确认结果，`prompt` 获取用户输入。读取结果时先区分取消和确认，再使用输入值。多字段表单更适合使用原有页面组件。

## 安装

```sh
npm install @capacitor/dialog
npx cap sync
```

## 确认是否放弃草稿

```ts
import { Dialog } from '@capacitor/dialog'

const { value: discard } = await Dialog.confirm({
  title: '退出编辑',
  message: '放弃未保存的内容？',
  okButtonTitle: '放弃',
  cancelButtonTitle: '继续编辑'
})
```

## 方法签名

```ts
alert(options: AlertOptions) => Promise<void>
prompt(options: PromptOptions) => Promise<PromptResult>
confirm(options: ConfirmOptions) => Promise<ConfirmResult>
```

---

[英文原文](../en/capacitor/apis-dialog.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/dialog.md) · [Apache-2.0](/licenses/capacitor.txt)
