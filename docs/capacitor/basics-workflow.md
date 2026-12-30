# 日常开发

改页面时先在浏览器预览，再构建 Web、同步原生工程、编译并在设备上运行。`cap sync` 同时复制资源和更新原生依赖。

```sh
npm run build
npx cap sync
npx cap open android
```

iOS 将最后的目标改为 `ios`。青屿将构建和同步合并成 `npm run mobile:build`。

---

[英文原文](../en/capacitor/basics-workflow.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/basics/workflow.md) · [Apache-2.0](/licenses/capacitor.txt)
