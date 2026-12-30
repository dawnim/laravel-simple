# cap sync 同步工程

依次执行 [copy](cli-commands-copy.md) 与 [update](cli-commands-update.md)。先完成 Web 构建，再运行下面的命令。省略平台时同步所有已添加的原生工程。

```sh
npx cap sync
npx cap sync ios
```

使用 CocoaPods 时可加 `--deployment` 锁定依赖。`--inline` 可内联源映射，便于调试 Android WebView。

---

[英文原文](../en/capacitor/cli-commands-sync.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/sync.md) · [Apache-2.0](/licenses/capacitor.txt)
