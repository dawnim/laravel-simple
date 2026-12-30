# 本地通知 · Local Notifications

`schedule` 在设备上设置日程，`getPending` 检查待触发任务，`cancel` 按标识撤销。先处理通知授权，Android 还需关注通知渠道及精确闹钟权限。

适用于本机定时提醒。服务器发来的消息使用[远程推送](apis-push-notifications.md)。

## 安装

```sh
npm install @capacitor/local-notifications
npx cap sync
```

## 授权后设置一分钟提醒

```ts
import { LocalNotifications } from '@capacitor/local-notifications'

const { display } = await LocalNotifications.requestPermissions()
if (display === 'granted') {
  await LocalNotifications.schedule({
    notifications: [{
      id: 1, title: '草稿提醒', body: '继续编辑你的帖子',
      schedule: { at: new Date(Date.now() + 60000) }
    }]
  })
}
```

## 方法签名

```ts
schedule(options: ScheduleOptions) => Promise<ScheduleResult>
update(options: ScheduleOptions) => Promise<ScheduleResult>
getPending() => Promise<PendingResult>
registerActionTypes(options: RegisterActionTypesOptions) => Promise<void>
cancel(options: CancelOptions) => Promise<void>
cancelAll() => Promise<void>
areEnabled() => Promise<EnabledResult>
getDeliveredNotifications() => Promise<DeliveredNotifications>
removeDeliveredNotifications(delivered: DeliveredNotifications) => Promise<void>
removeDeliveredNotificationsById(options: RemoveByIdsOptions) => Promise<void>
removeAllDeliveredNotifications() => Promise<void>
getByIds(options: GetByIdsOptions) => Promise<GetNotificationsResult>
getAll(options?: GetAllOptions | undefined) => Promise<GetNotificationsResult>
createChannel(channel: Channel) => Promise<void>
deleteChannel(args: { id: string; }) => Promise<void>
listChannels() => Promise<ListChannelsResult>
checkPermissions() => Promise<PermissionStatus>
requestPermissions() => Promise<PermissionStatus>
changeExactNotificationSetting() => Promise<SettingsPermissionStatus>
checkExactNotificationSetting() => Promise<SettingsPermissionStatus>
addListener(eventName: 'localNotificationReceived', listenerFunc: (notification: LocalNotificationSchema) => void) => Promise<PluginListenerHandle>
addListener(eventName: 'localNotificationActionPerformed', listenerFunc: (notificationAction: ActionPerformed) => void) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-local-notifications.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/local-notifications.md) · [Apache-2.0](/licenses/capacitor.txt)
