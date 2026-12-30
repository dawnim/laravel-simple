# 使用插件

在包含 Capacitor 配置的目录安装插件，同步原生依赖并重新构建。先完成插件所需的系统配置，在用户主动触发操作时申请权限。

```sh
npm install @capacitor/share@9
npx cap sync
```

```ts
import { Share } from '@capacitor/share'

await Share.share({ title: '青屿社区', url: 'https://tealisle.com/' })
```

分享按钮需响应点击事件。对取消分享和缺少系统支持分别处理。

---

[英文原文](../en/capacitor/basics-using-plugins.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/basics/using-plugins.md) · [Apache-2.0](/licenses/capacitor.txt)
