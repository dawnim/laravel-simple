# Swift Package Manager

Capacitor 9 的 `CapApp-SPM/Package.swift` 引用本地安装的 `@capacitor/ios`。新检出项目时先装 npm 依赖、执行 `npx cap sync ios`，然后打开 Xcode 解析包。

插件无法解析时核对 `node_modules` 和插件的 Swift 包声明。修复路径后可用 Xcode 的 File → Packages → Reset Package Caches 重试。

## 在青屿中准备 Swift 包依赖

```sh
npm --prefix mobile ci
npm run mobile:build
```

---

[英文原文](../en/capacitor/ios-spm.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/spm.md) · [Apache-2.0](/licenses/capacitor.txt)
