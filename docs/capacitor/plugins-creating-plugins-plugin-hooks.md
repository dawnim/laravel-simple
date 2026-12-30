# 插件钩子

插件可以在 `package.json` 的 `scripts` 中监听 `capacitor:copy:before`、`capacitor:update:after` 或 `capacitor:sync:after` 等事件。

使用 `CAPACITOR_PLATFORM_NAME` 区分平台。对文件的修改应当可以重复执行，避免同步时重复写入同一配置。

---

[英文原文](../en/capacitor/plugins-creating-plugins-plugin-hooks.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/creating-plugins/plugin-hooks.md) · [Apache-2.0](/licenses/capacitor.txt)
