# 测试插件调用

单元测试可替换插件导出，模拟返回值、权限拒绝和用户取消。插件对象使用代理时，测试框架可通过模块替换或手工 mock 提供同名方法。

对监听器模拟注册与移除，断言组件卸载后无重复回调。涉及系统弹窗、文件 URI 和原生权限的流程仍应在设备上验收。

---

[英文原文](../en/capacitor/guides-mocking-plugins.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/mocking-plugins.md) · [Apache-2.0](/licenses/capacitor.txt)
