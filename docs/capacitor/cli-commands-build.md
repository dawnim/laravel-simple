# cap build 打包

根据平台生成 AAB、APK 或 IPA。构建前先同步 Web 资源，并在本机或 CI 中配置签名。用 `--scheme` 选择 iOS Scheme、`--flavor` 选择 Android 变体。

```sh
npx cap build android --help
npx cap build ios --help
```

青屿的发布脚本直接调用 Gradle 与 xcodebuild，见[发布步骤](../guide/mobile.md)。

---

[英文原文](../en/capacitor/cli-commands-build.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/build.md) · [Apache-2.0](/licenses/capacitor.txt)
