# 配置项

`appId` 标识应用，`appName` 定义显示名，`webDir` 指向包含 `index.html` 的构建目录。`ios`、`android` 分别声明平台选项，`plugins` 提供插件配置。完整的 `CapacitorConfig` 类型及默认值见[英文配置表](../en/capacitor/reference-config.md)。

```ts
import type { CapacitorConfig } from '@capacitor/cli'

export default {
  appId: 'com.tealisle.bbs',
  appName: '青屿社区',
  webDir: 'dist'
} satisfies CapacitorConfig
```

配置文件会随同步写入原生工程，避免放入私密凭据。

---

[英文原文](../en/capacitor/reference-config.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/reference/config.md) · [Apache-2.0](/licenses/capacitor.txt)
