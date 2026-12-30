# Android SDK 版本

`minSdk` 决定可安装的最低系统，`compileSdk` 决定编译时可见的 API，`targetSdk` 决定平台适用的行为规则。Capacitor 9 模板使用 API 37 编译，最低 API 26。

在 SDK Manager 安装目标平台，再检查 `variables.gradle` 和 app 模块 Gradle 配置。升级后重点回归权限、后台任务和系统栏布局。

---

[英文原文](../en/capacitor/android-setting-target-sdk.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/setting-target-sdk.md) · [Apache-2.0](/licenses/capacitor.txt)
