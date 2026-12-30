# 轻量偏好设置 · Preferences

`set` 和 `get` 存取字符串值，结构化数据可使用 JSON 编解码。按键删除使用 `remove`。适合语言、主题与上次选择等小型设置。

iOS 使用 UserDefaults 时检查[隐私清单](ios-privacy-manifest.md)。敏感令牌应使用平台安全存储。

## 安装

```sh
npm install @capacitor/preferences
npx cap sync
```

## 保存阅读偏好

```ts
import { Preferences } from '@capacitor/preferences'

await Preferences.set({ key: 'reading.fontSize', value: '16' })
const { value } = await Preferences.get({ key: 'reading.fontSize' })
```

## 方法签名

```ts
configure(options: ConfigureOptions) => Promise<void>
get(options: GetOptions) => Promise<GetResult>
set(options: SetOptions) => Promise<void>
remove(options: RemoveOptions) => Promise<void>
clear() => Promise<void>
keys() => Promise<KeysResult>
migrate() => Promise<MigrateResult>
removeOld() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-preferences.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/preferences.md) · [Apache-2.0](/licenses/capacitor.txt)
