# 本地存储

按数据生命周期选择存储方式。轻量设置使用 [Preferences](apis-preferences.md)，文件使用 [Filesystem](apis-filesystem.md)，需要索引或事务的离线数据适合 SQLite。

系统可能回收 WebView 的浏览器存储或临时缓存。令牌等敏感值交给平台安全存储，用户退出时清理对应凭据。

## 保存偏好并在需要时清除

```ts
import { Preferences } from '@capacitor/preferences'

const key = 'forum.layout'
await Preferences.set({ key, value: 'compact' })
const { value } = await Preferences.get({ key })
await Preferences.remove({ key })
```

---

[英文原文](../en/capacitor/guides-storage.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/storage.md) · [Apache-2.0](/licenses/capacitor.txt)
