# 操作菜单 · Action Sheet

`showActions` 接收标题与选项列表，返回选中项的索引。用索引对应原始操作，取消与删除等破坏性操作应分别处理。iPad 上还需检查弹出菜单的定位。

## 安装

```sh
npm install @capacitor/action-sheet
npx cap sync
```

## 选择图片来源

```ts
import { ActionSheet } from '@capacitor/action-sheet'

const result = await ActionSheet.showActions({
  title: '添加照片',
  options: [{ title: '拍照' }, { title: '从相册选取' }]
})
if (!result.canceled) console.log(result.index === 0 ? '拍照' : '相册')
```

## 方法签名

```ts
showActions(options: ShowActionsOptions) => Promise<ShowActionsResult>
```

---

[英文原文](../en/capacitor/apis-action-sheet.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/action-sheet.md) · [Apache-2.0](/licenses/capacitor.txt)
