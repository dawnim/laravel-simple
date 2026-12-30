# 网络状态 · Network

`getStatus` 读取当前网络状态，`networkStatusChange` 通知网络变化。可在恢复连接时重新加载页面数据或重连 WebSocket。

连接到网络仍可能无法访问具体服务，业务请求结果才是服务器可用性的依据。

## 安装

```sh
npm install @capacitor/network
npx cap sync
```

## 监听网络切换

```ts
import { Network } from '@capacitor/network'
import { onUnmounted } from 'vue'

const subscription = Network.addListener('networkStatusChange', ({ connected }) => {
  console.log(connected ? '已联网' : '已断开')
})
onUnmounted(async () => (await subscription).remove())
```

## 方法签名

```ts
getStatus() => Promise<ConnectionStatus>
addListener(eventName: 'networkStatusChange', listenerFunc: ConnectionStatusChangeListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-network.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/network.md) · [Apache-2.0](/licenses/capacitor.txt)
