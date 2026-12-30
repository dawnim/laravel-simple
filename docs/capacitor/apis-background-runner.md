# 后台任务 · Background Runner

在插件配置中指定脚本、任务标识和事件。后台执行环境独立于页面，无法访问 DOM。任务完成或失败时应及时结束调用。

后台执行受系统调度、电量与权限限制。精确定时的业务放在服务端，客户端每次运行时按上次成功时间同步。

## 安装

```sh
npm install @capacitor/background-runner
npx cap sync
```

## 配置同步任务

```json
{
  "plugins": {
    "BackgroundRunner": {
      "label": "com.example.app.sync",
      "src": "runners/sync.js",
      "event": "refresh",
      "repeat": true,
      "interval": 30,
      "autoStart": true
    }
  }
}
```

## 方法签名

```ts
checkPermissions() => any
requestPermissions(options: RequestPermissionOptions) => any
dispatchEvent<T = void>(options: DispatchEventOptions) => any
addListener(eventName: 'backgroundRunnerNotificationReceived', listenerFunc: (event: NotificationActionEvent) => void) => any
removeNotificationListeners() => any
```

---

[英文原文](../en/capacitor/apis-background-runner.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/background-runner.md) · [Apache-2.0](/licenses/capacitor.txt)
