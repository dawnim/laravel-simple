# 可安装网站 PWA

通过 HTTPS 提供站点，在页面引入 Web App Manifest，声明名称、图标、启动地址和显示模式。按需求注册 Service Worker，明确缓存范围与版本更新规则。

在浏览器开发者工具检查 Manifest、Service Workers 和 Cache Storage，再测试安装、离线打开与重新联网。青屿保留服务器渲染的公开页面，见[移动应用与 PWA](../guide/mobile.md)。

## 在生产构建中注册离线页

```ts
if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(console.warn)
}
```

---

[英文原文](../en/capacitor/web-progressive-web-apps.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/web/progressive-web-apps.md) · [Apache-2.0](/licenses/capacitor.txt)
