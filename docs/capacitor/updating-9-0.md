# 应用升级至 9.0

准备 Node.js 24、Xcode 27 与 Android 编译平台 API 37。最低系统提升至 iOS 16、Android API 26。将 CLI 升级至 9.x，运行 `npx cap migrate`，再复核自定义原生文件。

iOS 使用 SwiftUI 入口，Swift 包从已安装的 npm 依赖解析。Android 按需加入 Cordova 模块，检查旧 Gradle 引用。实时预览用 `--url` 传完整开发地址。

执行 `npx cap sync`，分别验证两个平台的冷启动、链接、通知与原生插件。自有插件另见[插件升级至 9.0](updating-plugins-9-0.md)。

## 在旧版应用的 Capacitor 工程中执行迁移

```sh
npm install -D @capacitor/cli@9
npx cap migrate
npx cap sync
```

---

[英文原文](../en/capacitor/updating-9-0.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/updating/9-0.md) · [Apache-2.0](/licenses/capacitor.txt)
