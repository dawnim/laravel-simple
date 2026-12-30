# 实时预览

先启动 Web 开发服务器，确保目标设备可以访问该地址。Capacitor 9 用 `--url` 指定完整开发地址。

```sh
npx cap run android --url http://10.0.2.2:5173
```

示例适用于能访问宿主机端口的 Android 模拟器。按实际端口和网络策略替换，真机使用可达的开发地址。发包前重新构建、同步并验证使用本地静态资源。

---

[英文原文](../en/capacitor/guides-live-reload.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/live-reload.md) · [Apache-2.0](/licenses/capacitor.txt)
