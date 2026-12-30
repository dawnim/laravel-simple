# 异步调用的生命周期

原生方法需要等待其他回调时，保存当前调用并凭回调 ID 找回。一次性请求在结果返回后释放，持续回调可启用 `keepAlive`。

长时间订阅需要显式停止，结束时释放保存的调用和平台监听器，避免内存泄漏及重复回调。

---

[英文原文](../en/capacitor/reference-core-apis-saving-calls.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/reference/core-apis/saving-calls.md) · [Apache-2.0](/licenses/capacitor.txt)
