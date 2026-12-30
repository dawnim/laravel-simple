# 应用链接

iOS 为应用添加 Associated Domains，在站点提供 `apple-app-site-association`。Android 在 Manifest 声明可验证的链接，在 `/.well-known/assetlinks.json` 配置包名与签名证书指纹。

用 [App](apis-app.md) 的 `getLaunchUrl` 处理冷启动，`appUrlOpen` 处理运行中的链接。先核对协议和域名，再交给前端路由。验证已安装和未安装应用时的行为。

两个文件都放在目标域名的 `/.well-known/` 下，通过 HTTPS 直接提供 JSON。按实际签名信息替换 `APPIDPREFIX` 与 `RELEASE_CERTIFICATE_SHA256`。

## iOS 关联文件

将文件命名为 `apple-app-site-association`，无需附加 `.json`。

```json
{
  "applinks": {
    "apps": [],
    "details": [{
      "appID": "APPIDPREFIX.com.tealisle.bbs",
      "paths": ["/t/*", "/u/*", "/messages/*", "/announcements/*"]
    }]
  }
}
```

## Android 关联文件

文件名为 `assetlinks.json`。以下包名和 iOS 的 Bundle ID 都以青屿为例。

```json
[{
  "relation": ["delegate_permission/common.handle_all_urls"],
  "target": {
    "namespace": "android_app",
    "package_name": "com.tealisle.bbs",
    "sha256_cert_fingerprints": ["RELEASE_CERTIFICATE_SHA256"]
  }
}]
```

---

[英文原文](../en/capacitor/guides-deep-links.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/deep-links.md) · [Apache-2.0](/licenses/capacitor.txt)
