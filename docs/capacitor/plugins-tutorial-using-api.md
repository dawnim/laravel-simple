# 在页面中调用

进入签字页时读取当前方向并注册变化监听。用户进入横屏签字模式时调用 `lock`，离开或关闭时调用 `unlock`。

保存监听句柄，在页面卸载时移除。连续进入、退出两次，确认每次旋转只更新一次布局。

---

[英文原文](../en/capacitor/plugins-tutorial-using-api.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/tutorial/using-api.md) · [Apache-2.0](/licenses/capacitor.txt)
