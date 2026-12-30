# 方法返回类型

一次性的读取、写入通常返回 Promise。原生方法完成时调用 `resolve`，失败时调用 `reject`。不需要等待的操作可以声明无返回值。

持续产生结果时使用事件或回调，并设计取消订阅的方式。每个平台保持一致的返回结构和错误语义。

## 声明一次性的方向读取接口

```ts
export interface OrientationPlugin {
  orientation(): Promise<{ type: OrientationType }>
}
```

---

[英文原文](../en/capacitor/plugins-creating-plugins-method-types.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/creating-plugins/method-types.md) · [Apache-2.0](/licenses/capacitor.txt)
