# 设计方向接口

在 `definitions.ts` 声明 `orientation`、`lock` 与 `unlock`。读取方向返回结构化结果，锁定和解除锁定只返回完成状态。

用 `addListener` 订阅方向变更，返回可清理的监听句柄。`index.ts` 注册插件并导出类型和调用入口。

## 声明和注册接口

```ts
import { registerPlugin } from '@capacitor/core'

interface ScreenOrientationPlugin {
  orientation(): Promise<{ type: OrientationType }>
  lock(options: { orientation: OrientationType }): Promise<void>
  unlock(): Promise<void>
}

export const orientation = registerPlugin<ScreenOrientationPlugin>('ScreenOrientation')
```

---

[英文原文](../en/capacitor/plugins-tutorial-designing-api.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/tutorial/designing-api.md) · [Apache-2.0](/licenses/capacitor.txt)
