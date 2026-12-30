# iOS 排错

先在 Xcode 查看第一条编译错误。缺少 Swift 包时核对 npm 安装与 `cap sync ios` 的输出，签名问题检查 Bundle ID、Team 和描述文件。

设备白屏时确认同步产物中存在 `index.html`，再用 Safari 检查脚本异常、资源地址与接口证书。依赖已修复但仍命中旧产物时清理构建目录。

## 确认当前开发工具链

```sh
xcode-select -p
xcodebuild -version
xcrun simctl list runtimes
```

---

[英文原文](../en/capacitor/ios-troubleshooting.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/ios/troubleshooting.md) · [Apache-2.0](/licenses/capacitor.txt)
