# iOS 配置

应用显示名、Bundle Identifier 和签名归属在 Xcode 的 App target 设置。相机、定位等能力需要在 `Info.plist` 写明用途，按插件文档选择对应键。

推送和关联域名等能力还涉及 entitlements 与 Apple 开发者后台。更换 Bundle ID 后重新检查描述文件。

## 声明拍照用途

```xml
<key>NSCameraUsageDescription</key>
<string>用于拍摄要发布到社区的照片。</string>
<key>NSPhotoLibraryUsageDescription</key>
<string>用于选择帖子和消息中的配图。</string>
```

---

[英文原文](../en/capacitor/ios-configuration.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/configuration.md) · [Apache-2.0](/licenses/capacitor.txt)
