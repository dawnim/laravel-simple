# 分离平台代码

让插件桥接层负责接收参数和返回结果，将方向计算、平台状态变更放在可独立测试的实现中。

同一套输入在各端返回同样的方向值。原生实现保持系统类型，跨桥传递时再转换为接口约定的对象。

---

[英文原文](../en/capacitor/plugins-tutorial-code-abstraction.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/plugins/tutorial/code-abstraction.md) · [Apache-2.0](/licenses/capacitor.txt)
