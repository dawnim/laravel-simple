# 应用配置

在 `capacitor.config.ts` 或 `capacitor.config.json` 中定义 `appId`、`appName` 与 `webDir`。应用 ID 影响签名、推送及商店身份，生成平台工程后改名还要同步更新原生目标。

修改插件配置后运行 [cap sync](cli-commands-sync.md)。`server.url` 用于联调，发布包应加载随包构建的静态资源。详见[配置项](reference-config.md)。

---

[英文原文](../en/capacitor/basics-configuring-your-app.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/basics/configuring-your-app.md) · [Apache-2.0](/licenses/capacitor.txt)
