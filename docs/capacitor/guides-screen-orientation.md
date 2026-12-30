# 屏幕方向

先确定应用支持的方向，再决定某个页面是否需要临时锁定。可在视频全屏时调用 [Screen Orientation](apis-screen-orientation.md) 的 `lock`，离开页面调用 `unlock`。

原生目标的支持方向会影响运行时结果。平板分屏与手机横屏都要单独验证。

## 读取当前方向

```ts
import { ScreenOrientation } from '@capacitor/screen-orientation'

const { type } = await ScreenOrientation.orientation()
```

---

[英文原文](../en/capacitor/guides-screen-orientation.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/screen-orientation.md) · [Apache-2.0](/licenses/capacitor.txt)
