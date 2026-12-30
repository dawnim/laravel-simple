# 预览文件 · File Viewer

根据来源选择本地路径、应用资源或网络 URL 的打开方法。文档打开与媒体预览提供不同接口。确认系统具备对应的查看器，私有文件先完成受控下载并在使用结束后清理。

## 安装

```sh
npm install @capacitor/file-viewer
npx cap sync
```

## 预览已下载的文档

```ts
import { FileViewer } from '@capacitor/file-viewer'
import { Directory, Filesystem } from '@capacitor/filesystem'

const { uri } = await Filesystem.getUri({
  path: 'report.pdf',
  directory: Directory.Cache
})
await FileViewer.openDocumentFromLocalPath({ path: uri })
```

## 方法签名

```ts
openDocumentFromLocalPath(options: OpenFromLocalPathOptions) => Promise<void>
openDocumentFromResources(options: OpenFromResourcesOptions) => Promise<void>
openDocumentFromUrl(options: OpenFromUrlOptions) => Promise<void>
previewMediaContentFromLocalPath(options: PreviewMediaFromLocalPathOptions) => Promise<void>
previewMediaContentFromResources(options: PreviewMediaFromResourcesOptions) => Promise<void>
previewMediaContentFromUrl(options: PreviewMediaFromUrlOptions) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-file-viewer.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/file-viewer.md) · [Apache-2.0](/licenses/capacitor.txt)
