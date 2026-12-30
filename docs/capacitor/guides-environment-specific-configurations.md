# 区分开发与生产

可在 `capacitor.config.ts` 读取构建环境，按环境切换应用名称、原生 scheme、flavor 等。先在各平台创建匹配的目标，再选择编译参数。

原生配置与 Web 编译变量分别在同步和构建时读取。修改接口域名后重新构建资源，检查发布包不含开发入口。

---

[英文原文](../en/capacitor/guides-environment-specific-configurations.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/environment-specific-configurations.md) · [Apache-2.0](/licenses/capacitor.txt)
