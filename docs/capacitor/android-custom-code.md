# Android 原生代码

应用内部插件可以放入 app 模块。以 `@CapacitorPlugin` 声明名称，用 `@PluginMethod` 暴露可调用方法，在 `MainActivity` 注册插件类。

从 `PluginCall` 取参数，通过 `resolve` 或 `reject` 结束调用。需要启动系统界面时使用 Activity 回调处理结果与取消。

---

[英文原文](../en/capacitor/android-custom-code.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/custom-code.md) · [Apache-2.0](/licenses/capacitor.txt)
