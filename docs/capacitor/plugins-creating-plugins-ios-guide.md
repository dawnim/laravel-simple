# Swift 实现

用 `CAPPlugin` 与 `CAPBridgedPlugin` 声明插件。`jsName` 对应前端注册名，`pluginMethods` 列出可调用方法和返回类型。Swift 方法应能被 Objective-C 运行时访问。

通过 `CAPPluginCall` 读写参数，调用系统 UI 时切到主线程。插件所需隐私项在示例工程和安装说明中一并声明。

---

[英文原文](../en/capacitor/plugins-creating-plugins-ios-guide.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/creating-plugins/ios-guide.md) · [Apache-2.0](/licenses/capacitor.txt)
