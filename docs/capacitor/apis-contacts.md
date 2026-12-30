# 通讯录 · Contacts

只选择一位联系人时优先使用 `pickContact` 或 `pickContactField`。批量读取通讯录前确认系统授权与需要的字段。

保存或删除时保留原始标识，操作完成后重新加载相关记录。注意同名联系人和缺少电话的情况。

此插件仅支持 iOS 与 Android。

## 安装

```sh
npm install @capacitor/contacts
npx cap sync
```

## 只选一个联系人

```ts
import { Contacts } from '@capacitor/contacts'

const contact = await Contacts.pickContact()
```

## 方法签名

```ts
find(options: ContactFindOptions) => Promise<ContactFindResult>
save(options: ContactSaveOptions) => Promise<Contact>
remove(options: ContactRemoveOptions) => Promise<void>
pickContact() => Promise<Contact>
pickContactField(options: PickContactFieldOptions) => Promise<PickedContactField>
```

---

[英文原文](../en/capacitor/apis-contacts.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/contacts.md) · [Apache-2.0](/licenses/capacitor.txt)
