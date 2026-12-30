# 远程推送 · Push Notifications

先订阅 `registration` 和 `registrationError`，再检查权限并调用 `register`。iOS 通常取得 APNs 令牌，Android 取得 FCM 令牌。登录后将令牌与平台提交给服务端，令牌变化时更新绑定。

前台使用 `pushNotificationReceived` 接收内容，点击通知使用 `pushNotificationActionPerformed` 取得操作与数据。发布前核对系统权限、服务端凭据和通知渠道。详见[青屿推送配置](../guide/mobile.md)。

## 安装

```sh
npm install @capacitor/push-notifications
npx cap sync
```

## 申请授权并注册

在 iOS 的 Xcode 工程中选择 App → Signing & Capabilities → + Capability → Push Notifications。Android 工程需要自己的 `google-services.json`。将注册回调放在登录后执行，监听器随会话结束移除。

```ts
import { PushNotifications } from '@capacitor/push-notifications'
import { Capacitor } from '@capacitor/core'

async function enablePush(accessToken: string) {
  const { receive } = await PushNotifications.requestPermissions()
  if (receive !== 'granted') return

  const handle = await PushNotifications.addListener('registration', ({ value }) =>
    fetch('https://tealisle.com/api/devices', {
      method: 'POST',
      headers: { Authorization: 'Bearer ' + accessToken, 'Content-Type': 'application/json' },
      body: JSON.stringify({ platform: Capacitor.getPlatform(), token: value })
    })
  )
  await PushNotifications.register()
  return handle
}
```

## 方法签名

```ts
register() => Promise<void>
unregister() => Promise<void>
getDeliveredNotifications() => Promise<DeliveredNotifications>
removeDeliveredNotifications(delivered: DeliveredNotifications) => Promise<void>
removeAllDeliveredNotifications() => Promise<void>
createChannel(channel: Channel) => Promise<void>
deleteChannel(args: { id: string; }) => Promise<void>
listChannels() => Promise<ListChannelsResult>
checkPermissions() => Promise<PermissionStatus>
requestPermissions() => Promise<PermissionStatus>
addListener(eventName: 'registration', listenerFunc: (token: Token) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'registrationError', listenerFunc: (error: RegistrationError) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'pushNotificationReceived', listenerFunc: (notification: PushNotificationSchema) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'pushNotificationActionPerformed', listenerFunc: (notification: ActionPerformed) => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-push-notifications.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/push-notifications.md) · [Apache-2.0](/licenses/capacitor.txt)
