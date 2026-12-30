# 安全边界

只让可信随包页面访问原生桥，外部网页交给系统浏览器。处理外部传入的 URL、推送载荷和插件参数时检查来源及允许的操作。

应用资源可被提取，服务密钥留在服务端。接口使用 HTTPS，敏感令牌使用平台安全存储。发布前检查调试开关、明文流量例外和日志。

---

[英文原文](../en/capacitor/guides-security.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/security.md) · [Apache-2.0](/licenses/capacitor.txt)
