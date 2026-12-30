# 命令钩子

在 `package.json` 的 `scripts` 中声明钩子，例如 `capacitor:sync:before` 与 `capacitor:sync:after`。适合在同步前准备资源、同步后进行文件检查。

先核对所用命令支持的钩子。脚本再次调用触发自己的命令会造成递归。

---

[英文原文](../en/capacitor/cli-hooks.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/hooks.md) · [Apache-2.0](/licenses/capacitor.txt)
