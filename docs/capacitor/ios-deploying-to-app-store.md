# 发布到 App Store

先在 Apple Developer 和 App Store Connect 配置应用标识、团队与商店记录。在 Xcode 更新版本号和构建号，选择通用 iOS 设备并执行 Product → Archive。

在 Organizer 中验证归档、上传到 App Store Connect。用 TestFlight 验证正式配置、冷启动、权限和网络，再填写隐私说明、截图和审核资料。

## 在平台工程所在目录生成归档

```sh
xcodebuild -project ios/App/App.xcodeproj -scheme App \
  -configuration Release -destination 'generic/platform=iOS' \
  -archivePath build/TealIsle.xcarchive archive
```

---

[英文原文](../en/capacitor/ios-deploying-to-app-store.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/deploying-to-app-store.md) · [Apache-2.0](/licenses/capacitor.txt)
