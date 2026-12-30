# JavaScript 工具

从 `@capacitor/core` 导入 `Capacitor`。用 `getPlatform()` 区分 `web`、`ios`、`android`，用 `isNativePlatform()` 判断是否运行在原生壳内。

`isPluginAvailable(name)` 检查插件实现，具体设备能力仍以插件返回值为准。展示设备文件时可用 `convertFileSrc(path)` 转为 WebView 能读取的地址，分享给其他用户须使用可访问的网络地址。

## 判断当前运行平台

```ts
import { Capacitor } from '@capacitor/core'

const platform = Capacitor.getPlatform()
const nativeCamera = Capacitor.isNativePlatform() && Capacitor.isPluginAvailable('Camera')
```

---

[英文原文](../en/capacitor/basics-utilities.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/basics/utilities.md) · [Apache-2.0](/licenses/capacitor.txt)
