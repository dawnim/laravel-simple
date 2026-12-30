# 运行 Android 应用

Capacitor 9 的 Android 模板最低支持 API 26。用 Android Studio 安装项目要求的 SDK，创建模拟器或连接开启 USB 调试的设备。在工程目录执行 `npx cap sync android` 和 `npx cap open android`。

等待 Gradle 同步完成，选择 app 和目标设备后运行。用 `adb devices` 检查连接，在 Chrome 的 `chrome://inspect` 中调试 WebView。

## 检查设备连接与系统版本

```sh
adb devices
adb shell getprop ro.build.version.sdk
npx cap run android --list
```

---

[英文原文](../en/capacitor/android.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/index.md) · [Apache-2.0](/licenses/capacitor.txt)
