# 安装与初始化

已有 Web 项目应当包含 `package.json`，构建目录中应有 `index.html` 和 `<head>`。在该项目目录安装运行时和 CLI。执行 `init` 时填写应用名与唯一应用 ID，确认 `webDir` 指向实际构建目录。

```sh
npm install @capacitor/core@9
npm install -D @capacitor/cli@9
npx cap init
npm install @capacitor/android@9 @capacitor/ios@9
npm run build
npx cap add android
npx cap add ios
```

平台工程只创建一次。青屿已包含工程，按[青屿运行步骤](../guide/mobile.md)安装依赖并同步即可。

---

[英文原文](../en/capacitor/getting-started-installation.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/getting-started/installation.md) · [Apache-2.0](/licenses/capacitor.txt)
