# 自定义控制器

需要修改 WebView 容器时，继承 `CAPBridgeViewController` 并在相应生命周期中调用父类。原生插件注册可放在 `capacitorDidLoad()`。

确认 App 实际创建的是自定义控制器。Capacitor 9 新工程的入口由 SwiftUI 管理，升级工程的旧 storyboard 设置见[迁移指南](updating-9-0.md)。

---

[英文原文](../en/capacitor/ios-viewcontroller.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/viewcontroller.md) · [Apache-2.0](/licenses/capacitor.txt)
