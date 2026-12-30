# 实现浏览器方向控制

Web 端从 `screen.orientation` 读取当前方向，订阅 `change` 并传递统一格式的事件。调用锁定功能前检查浏览器是否支持以及是否要求全屏。

页面退出时解除锁定并移除监听。使用不支持锁定的浏览器测试错误处理。

---

[英文原文](../en/capacitor/plugins-tutorial-implementing-for-web.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/tutorial/implementing-for-web.md) · [Apache-2.0](/licenses/capacitor.txt)
