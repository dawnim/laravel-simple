# Firebase 推送

在 Firebase 创建与应用标识一致的项目，Android 将 `google-services.json` 放入 app 模块。iOS 使用 Firebase Messaging 时添加 `GoogleService-Info.plist`，配置 APNs 并启用推送能力。

先监听注册回调，再申请权限并注册。[Push Notifications](apis-push-notifications.md) 在 iOS 默认返回 APNs 令牌，使用 FCM 跨平台发送时还需接入 iOS 的 FCM 令牌。服务端保存令牌与设备归属，分别验证前台、后台和点击启动。

---

[英文原文](../en/capacitor/guides-push-notifications-firebase.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/push-notifications-firebase.md) · [Apache-2.0](/licenses/capacitor.txt)
