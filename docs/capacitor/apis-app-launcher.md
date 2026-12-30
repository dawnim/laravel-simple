# 启动其他应用 · App Launcher

先用 `canOpenUrl` 检查目标协议，再用 `openUrl` 启动。iOS 查询自定义协议需要在 `LSApplicationQueriesSchemes` 声明，Android 11 及以上还受包可见性限制。仅处理可信协议和预期参数。

## 安装

```sh
npm install @capacitor/app-launcher
npx cap sync
```

## 用邮件客户端联系支持团队

```ts
import { AppLauncher } from '@capacitor/app-launcher'

const url = 'mailto:support@example.com'
const { value } = await AppLauncher.canOpenUrl({ url })
if (value) await AppLauncher.openUrl({ url })
```

## 方法签名

```ts
canOpenUrl(options: CanOpenURLOptions) => Promise<CanOpenURLResult>
openUrl(options: OpenURLOptions) => Promise<OpenURLResult>
```

---

[英文原文](../en/capacitor/apis-app-launcher.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/app-launcher.md) · [Apache-2.0](/licenses/capacitor.txt)
