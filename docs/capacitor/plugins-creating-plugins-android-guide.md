# Android 实现

继承 `Plugin` 并添加 `@CapacitorPlugin` 注解。暴露的方法接收 `PluginCall`，返回结构化数据时使用 `JSObject`。

权限和外部 Activity 的结果通过相应回调返回。恢复页面后再检查回调是否与原始请求匹配，避免重复返回。

---

[英文原文](../en/capacitor/plugins-creating-plugins-android-guide.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/creating-plugins/android-guide.md) · [Apache-2.0](/licenses/capacitor.txt)
