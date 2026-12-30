# 系统分享 · Share

`canShare` 检查平台支持，`share` 打开系统分享面板。分享帖子时传入外部浏览器可访问的 HTTPS 地址。分享文件时使用设备可读取的 URI。

Android 默认允许分享缓存目录内的文件，其他位置需检查 FileProvider 配置。用户取消分享后保留当前页面和草稿。

## 安装

```sh
npm install @capacitor/share
npx cap sync
```

## 分享公开主题

```ts
import { Share } from '@capacitor/share'

const { value } = await Share.canShare()
if (value) await Share.share({ title: '青屿社区', url: 'https://tealisle.com/t/42' })
```

## 方法签名

```ts
canShare() => Promise<CanShareResult>
share(options: ShareOptions) => Promise<ShareResult>
```

---

[英文原文](../en/capacitor/apis-share.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/share.md) · [Apache-2.0](/licenses/capacitor.txt)
