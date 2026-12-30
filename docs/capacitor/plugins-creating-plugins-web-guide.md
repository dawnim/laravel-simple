# Web 与 PWA 实现

继承 `WebPlugin` 并实现同一套 TypeScript 接口。注册插件时为 `web` 传入动态加载函数，首次使用时再加载浏览器实现。

优先使用浏览器原生能力。平台没有对应能力时返回明确的不可用状态，让页面可以替换或隐藏入口。

---

[英文原文](../en/capacitor/plugins-creating-plugins-web-guide.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/creating-plugins/web-guide.md) · [Apache-2.0](/licenses/capacitor.txt)
