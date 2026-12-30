# Android 配置

应用 ID 和构建版本由 Gradle 配置，桌面名称通常位于 `app/src/main/res/values/strings.xml`。插件要求的权限、Intent Filter 与组件声明写入 `AndroidManifest.xml`。

在 Android Studio 检查合并后的 Manifest。危险权限仍需在运行时向用户申请。

## 在 Manifest 中声明网络权限

```xml
<uses-permission android:name="android.permission.INTERNET" />
```

---

[英文原文](../en/capacitor/android-configuration.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/configuration.md) · [Apache-2.0](/licenses/capacitor.txt)
