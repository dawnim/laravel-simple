# 文件系统 · Filesystem

`readFile` 与 `writeFile` 读写文件。文本使用明确的编码，二进制按插件要求传递。`getUri` 用于获取可交给其他原生插件的路径，`stat` 用于取得文件属性。

临时分享文件可放在 `Directory.Cache`。长期数据要选择持久目录。iOS 检查文件时间戳相关的[隐私清单](ios-privacy-manifest.md)，Android 注意分区存储限制。

## 安装

```sh
npm install @capacitor/filesystem
npx cap sync
```

## 将文本写入应用目录

```ts
import { Directory, Encoding, Filesystem } from '@capacitor/filesystem'

const file = { path: 'draft.txt', directory: Directory.Data, encoding: Encoding.UTF8 }
await Filesystem.writeFile({ ...file, data: '海风吹过青屿。' })
const { data } = await Filesystem.readFile(file)
```

## 方法签名

```ts
checkPermissions() => Promise<PermissionStatus>
requestPermissions() => Promise<PermissionStatus>
readFile(options: ReadFileOptions) => Promise<ReadFileResult>
readFileInChunks(options: ReadFileInChunksOptions, callback: ReadFileInChunksCallback) => Promise<CallbackID>
writeFile(options: WriteFileOptions) => Promise<WriteFileResult>
appendFile(options: AppendFileOptions) => Promise<void>
deleteFile(options: DeleteFileOptions) => Promise<void>
mkdir(options: MkdirOptions) => Promise<void>
rmdir(options: RmdirOptions) => Promise<void>
readdir(options: ReaddirOptions) => Promise<ReaddirResult>
getUri(options: GetUriOptions) => Promise<GetUriResult>
stat(options: StatOptions) => Promise<StatResult>
rename(options: RenameOptions) => Promise<void>
copy(options: CopyOptions) => Promise<CopyResult>
downloadFile(options: DownloadFileOptions) => Promise<DownloadFileResult>
addListener(eventName: 'progress', listenerFunc: ProgressListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-filesystem.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/filesystem.md) · [Apache-2.0](/licenses/capacitor.txt)
