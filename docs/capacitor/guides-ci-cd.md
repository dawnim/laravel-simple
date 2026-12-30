# 持续集成

锁定 Node、原生工具链和 npm 依赖版本。在 CI 中先编译 Web，执行 `npx cap sync`，再分别构建 Android 与 iOS。iOS 构建任务放在具备 Xcode 的 macOS 环境。

将签名证书和密钥交由受保护的发布任务读取。保存归档、版本号和测试结果，内部测试通过后再交付商店。

---

[英文原文](../en/capacitor/guides-ci-cd.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/ci-cd.md) · [Apache-2.0](/licenses/capacitor.txt)
