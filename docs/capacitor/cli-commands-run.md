# cap run 运行到设备

默认先同步，再编译、安装并启动应用。先列出设备，将输出的标识传给 `--target`。已同步时可用 `--no-sync`。

```sh
npx cap run android --list
npx cap run android --target emulator-5554
```

iOS 支持 `--scheme` 和 `--configuration`，Android 支持 `--flavor`。使用 `--url` 指向设备可访问的开发服务器进行[实时预览](guides-live-reload.md)。

---

[英文原文](../en/capacitor/cli-commands-run.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/run.md) · [Apache-2.0](/licenses/capacitor.txt)
