# Android 排错

Gradle 同步失败时依次核对 Gradle JDK、Android SDK 路径、网络和第一条依赖错误。找不到设备时用 `adb devices` 检查授权状态。

已安装但页面空白时查看 Logcat 与 Chrome 远程调试。模拟器内的 `127.0.0.1` 指向模拟器，访问开发机可用 `10.0.2.2` 或 `adb reverse`，同时检查明文流量策略。

## 查看 Java 和编译信息

```sh
cd android
./gradlew --version
./gradlew assembleDebug --stacktrace
```

---

[英文原文](../en/capacitor/android-troubleshooting.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/troubleshooting.md) · [Apache-2.0](/licenses/capacitor.txt)
