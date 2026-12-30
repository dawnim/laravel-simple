# Web 桥接 API

`registerPlugin` 用统一名称关联 TypeScript 接口和平台实现。`WebPlugin` 提供事件监听和通知机制。

浏览器实现可以在 `registerPlugin` 的 `web` 选项中动态导入。用 [JavaScript 工具](basics-utilities.md) 检查运行平台与可用能力。

## 按需加载 Web 端实现

```ts
import { registerPlugin } from '@capacitor/core'
import type { MyPlugin } from './definitions'

export const myPlugin = registerPlugin<MyPlugin>('MyPlugin', {
  web: () => import('./web').then(module => new module.MyPluginWeb())
})
```

---

[英文原文](../en/capacitor/reference-core-apis-web.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/reference/core-apis/web.md) · [Apache-2.0](/licenses/capacitor.txt)
