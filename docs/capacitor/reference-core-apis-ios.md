# iOS 桥接 API

`CAPPlugin` 提供对 bridge、配置与事件的访问。通过 `CAPPluginCall` 读取参数，在成功、失败或功能不可用时返回相应结果。

需要在其他回调中继续处理的请求可由 bridge 保存，结束时释放。涉及 UI 展示请使用当前控制器和主线程。

---

[英文原文](../en/capacitor/reference-core-apis-ios.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/reference/core-apis/ios.md) · [Apache-2.0](/licenses/capacitor.txt)
