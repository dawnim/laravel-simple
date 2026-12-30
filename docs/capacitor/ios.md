# 运行 iOS 应用

Capacitor 9 最低支持 iOS 16。安装 Xcode 27 或更新版本后，先同步依赖，再用 `npx cap open ios` 打开工程。在 Xcode 选择 App Scheme 和目标模拟器，按 ⌘R 运行。

连接真机时在 Signing & Capabilities 选择开发团队，并在设备上开启开发者模式。用 Safari 的开发菜单检查 WebView。

## 列出可用的模拟器

```sh
xcrun simctl list devices available
npx cap run ios --list
```

---

[英文原文](../en/capacitor/ios.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/index.md) · [Apache-2.0](/licenses/capacitor.txt)
