# iOS 原生代码

只在当前应用使用的能力可直接放进 App target。用 Swift 继承 `CAPPlugin`，声明 `CAPBridgedPlugin` 所需元数据，暴露方法并通过 bridge 注册实例。

在 TypeScript 端用同一个 `jsName` 调用 `registerPlugin`。涉及 UI 的工作回到主线程，结束时返回结果或错误。

---

[英文原文](../en/capacitor/ios-custom-code.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/custom-code.md) · [Apache-2.0](/licenses/capacitor.txt)
