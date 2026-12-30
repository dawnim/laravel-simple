# 文件上传与下载 · File Transfer

下载前通过 [Filesystem](apis-filesystem.md) 的 `getUri` 获取目标文件 URI，再调用 `downloadFile`。上传使用 `uploadFile` 并按服务端协议配置字段、认证和内容类型。

需显示进度时注册 `progress` 事件，在完成、失败和离开页面时清理订阅。

## 安装

```sh
npm install @capacitor/file-transfer
npx cap sync
```

## 下载文件到缓存目录

```ts
import { FileTransfer } from '@capacitor/file-transfer'
import { Directory, Filesystem } from '@capacitor/filesystem'

const { uri } = await Filesystem.getUri({
  path: 'report.pdf',
  directory: Directory.Cache
})
await FileTransfer.downloadFile({ url: 'https://example.com/report.pdf', path: uri })
```

## 方法签名

```ts
downloadFile(options: DownloadFileOptions) => Promise<DownloadFileResult>
uploadFile(options: UploadFileOptions) => Promise<UploadFileResult>
addListener(eventName: "progress", listenerFunc: (progress: ProgressStatus) => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-file-transfer.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/file-transfer.md) · [Apache-2.0](/licenses/capacitor.txt)
