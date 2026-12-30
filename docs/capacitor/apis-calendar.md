# 系统日历 · Calendar

按需检查并请求日历权限。用户希望先审阅内容时可使用 `createEventInteractively`。批量查询或修改事件时，记录日历与事件标识。

全天事件与具体时刻分开处理，检查时区变更、跨日和重复日程。

此插件仅支持 iOS 与 Android。

## 安装

```sh
npm install @capacitor/calendar
npx cap sync
```

## 打开系统日历

```ts
import { Calendar } from '@capacitor/calendar'

await Calendar.openCalendar()
```

## 方法签名

```ts
checkPermissions() => Promise<CalendarPermissionStatus>
requestPermissions(options?: RequestPermissionsOptions | undefined) => Promise<CalendarPermissionStatus>
createEvent(options: CreateEventOptions) => Promise<CreateEventResult>
createEventInteractively(options: CreateEventOptions) => Promise<CreateEventResult>
modifyEvent(options: ModifyEventOptions) => Promise<void>
findEvents(options: FindEventsOptions) => Promise<FindEventsResult>
deleteEvent(options: DeleteEventOptions) => Promise<void>
listCalendars() => Promise<ListCalendarsResult>
createCalendar(options: CreateCalendarOptions) => Promise<CreateCalendarResult>
deleteCalendar(options: DeleteCalendarOptions) => Promise<void>
openCalendar(options?: OpenCalendarOptions | undefined) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-calendar.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/calendar.md) · [Apache-2.0](/licenses/capacitor.txt)
