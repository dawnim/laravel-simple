# React Hooks

在用户操作中调用插件，将结果写入组件状态。通过 `useEffect` 注册原生事件，组件卸载时移除订阅。

插件异步返回监听句柄时也要处理组件已经卸载的情况，避免再次进入页面后收到重复通知。

---

[英文原文](../en/capacitor/guides-react-hooks.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/react-hooks.md) · [Apache-2.0](/licenses/capacitor.txt)
