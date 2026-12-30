# Capacitor 9

为青屿社区打包或启用离线页，从[移动应用与 PWA](../guide/mobile.md)开始。以下按官方文档编排，每章提供中文导读和对应的英文原文。

来源 · [ionic-team/capacitor-docs @ 7cc9c1f1](https://github.com/ionic-team/capacitor-docs/tree/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs) · [Apache-2.0](/licenses/capacitor.txt)

## 快速入门

- [认识 Capacitor](intro.md)
- [开发环境](getting-started-environment-setup.md)
- [安装与初始化](getting-started-installation.md)
- [日常开发](basics-workflow.md)
- [应用配置](basics-configuring-your-app.md)
- [使用插件](basics-using-plugins.md)
- [JavaScript 工具](basics-utilities.md)
- [界面与交互](getting-started-ui.md)
- [项目模板](getting-started-templates.md)
- [VS Code 扩展](getting-started-vscode-extension.md)
- [配合 Ionic](getting-started-with-ionic.md)
- [常见问题](getting-started-faqs.md)

## 命令行

- [命令行概览](cli.md)
- [cap init 初始化](cli-commands-init.md)
- [cap add 添加平台](cli-commands-add.md)
- [cap sync 同步工程](cli-commands-sync.md)
- [cap copy 复制资源](cli-commands-copy.md)
- [cap update 更新原生依赖](cli-commands-update.md)
- [cap open 打开原生工程](cli-commands-open.md)
- [cap run 运行到设备](cli-commands-run.md)
- [cap build 打包](cli-commands-build.md)
- [cap ls 查看插件](cli-commands-ls.md)
- [命令钩子](cli-hooks.md)
- [使用统计](cli-telemetry.md)

## iOS

- [运行 iOS 应用](ios.md)
- [iOS 配置](ios-configuration.md)
- [Swift Package Manager](ios-spm.md)
- [隐私清单](ios-privacy-manifest.md)
- [自定义控制器](ios-viewcontroller.md)
- [iOS 原生代码](ios-custom-code.md)
- [发布到 App Store](ios-deploying-to-app-store.md)
- [iOS 排错](ios-troubleshooting.md)

## Android

- [运行 Android 应用](android.md)
- [Android 配置](android-configuration.md)
- [Android SDK 版本](android-setting-target-sdk.md)
- [Android 原生代码](android-custom-code.md)
- [发布到 Google Play](android-deploying-to-google-play.md)
- [Android 排错](android-troubleshooting.md)

## 浏览器与 PWA

- [浏览器运行](web.md)
- [可安装网站 PWA](web-progressive-web-apps.md)
- [PWA Elements](web-pwa-elements.md)

## 应用开发

- [实时预览](guides-live-reload.md)
- [区分开发与生产](guides-environment-specific-configurations.md)
- [自动化原生配置](guides-automated-configuration.md)
- [启动图与图标](guides-splash-screens-and-icons.md)
- [屏幕方向](guides-screen-orientation.md)
- [本地存储](guides-storage.md)
- [应用链接](guides-deep-links.md)
- [自动填充账号](guides-autofill-credentials.md)
- [Firebase 推送](guides-push-notifications-firebase.md)
- [安全边界](guides-security.md)
- [测试插件调用](guides-mocking-plugins.md)
- [持续集成](guides-ci-cd.md)
- [交付与更新](guides-deploying-updates.md)

## 集成与示例

- [Ionic 相册示例](guides-ionic-framework-app.md)
- [Angular 集成](guides-angular.md)
- [React Hooks](guides-react-hooks.md)
- [Web 游戏](guides-games.md)
- [应用广告](guides-ads.md)
- [应用内购买](guides-in-app-purchases.md)
- [社区资源](guides-community.md)

## 插件选型

- [认识插件](plugins.md)
- [官方插件](plugins-official.md)
- [社区插件](plugins-community.md)
- [商业插件](plugins-enterprise.md)
- [Cordova 插件](plugins-cordova.md)

## 插件 API

- [操作菜单](apis-action-sheet.md)
- [应用生命周期](apis-app.md)
- [启动其他应用](apis-app-launcher.md)
- [后台任务](apis-background-runner.md)
- [条码与二维码](apis-barcode-scanner.md)
- [系统浏览器窗口](apis-browser.md)
- [系统日历](apis-calendar.md)
- [拍照与相册](apis-camera.md)
- [剪贴板](apis-clipboard.md)
- [通讯录](apis-contacts.md)
- [Cookie 管理](apis-cookies.md)
- [设备信息](apis-device.md)
- [原生对话框](apis-dialog.md)
- [文件上传与下载](apis-file-transfer.md)
- [预览文件](apis-file-viewer.md)
- [文件系统](apis-filesystem.md)
- [地理位置](apis-geolocation.md)
- [Google 地图](apis-google-maps.md)
- [触觉反馈](apis-haptics.md)
- [健康与运动](apis-health-fitness.md)
- [原生 HTTP](apis-http.md)
- [应用内浏览器](apis-inappbrowser.md)
- [软键盘](apis-keyboard.md)
- [端侧模型（实验性）](apis-local-llm.md)
- [本地通知](apis-local-notifications.md)
- [运动传感器](apis-motion.md)
- [网络状态](apis-network.md)
- [轻量偏好设置](apis-preferences.md)
- [屏幕隐私](apis-privacy-screen.md)
- [远程推送](apis-push-notifications.md)
- [屏幕方向](apis-screen-orientation.md)
- [屏幕阅读器](apis-screen-reader.md)
- [系统分享](apis-share.md)
- [启动画面](apis-splash-screen.md)
- [状态栏](apis-status-bar.md)
- [系统栏](apis-system-bars.md)
- [文字缩放](apis-text-zoom.md)
- [短提示](apis-toast.md)

## 配置与运行时

- [配置项](reference-config.md)
- [核心 API](reference-core-apis.md)
- [跨端数据类型](reference-core-apis-data-types.md)
- [iOS 桥接 API](reference-core-apis-ios.md)
- [Android 桥接 API](reference-core-apis-android.md)
- [Web 桥接 API](reference-core-apis-web.md)
- [异步调用的生命周期](reference-core-apis-saving-calls.md)
- [版本支持策略](reference-support-policy.md)

## 开发插件

- [创建插件](plugins-creating-plugins-overview.md)
- [开发与调试](plugins-creating-plugins-development-workflow.md)
- [方法返回类型](plugins-creating-plugins-method-types.md)
- [读取配置](plugins-creating-plugins-configuration-values.md)
- [插件钩子](plugins-creating-plugins-plugin-hooks.md)
- [Swift 实现](plugins-creating-plugins-ios-guide.md)
- [Android 实现](plugins-creating-plugins-android-guide.md)
- [Web 与 PWA 实现](plugins-creating-plugins-web-guide.md)

## 插件教程

- [示例准备](plugins-tutorial-getting-started.md)
- [设计方向接口](plugins-tutorial-designing-api.md)
- [实现 iOS 方向控制](plugins-tutorial-implementing-for-ios.md)
- [实现 Android 方向控制](plugins-tutorial-implementing-for-android.md)
- [实现浏览器方向控制](plugins-tutorial-implementing-for-web.md)
- [分离平台代码](plugins-tutorial-code-abstraction.md)
- [在页面中调用](plugins-tutorial-using-api.md)
- [打包插件](plugins-tutorial-packaging.md)

## 从 Cordova 迁移

- [Cordova 迁移概览](cordova.md)
- [制定迁移策略](cordova-migration-strategy.md)
- [迁移应用](cordova-migrating-from-cordova-to-capacitor.md)

## 应用与插件升级

- [应用升级至 9.0](updating-9-0.md)
- [应用升级至 8.5](updating-8-5.md)
- [应用升级至 8.0](updating-8-0.md)
- [应用升级至 7.0](updating-7-0.md)
- [应用升级至 6.0](updating-6-0.md)
- [应用升级至 5.0](updating-5-0.md)
- [应用升级至 4.0](updating-4-0.md)
- [应用升级至 3.0](updating-3-0.md)
- [应用升级至 2.0](updating-2-0.md)
- [应用升级至 1.1](updating-1-1.md)
- [插件升级至 9.0](updating-plugins-9-0.md)
- [插件升级至 8.0](updating-plugins-8-0.md)
- [插件升级至 7.0](updating-plugins-7-0.md)
- [插件升级至 6.0](updating-plugins-6-0.md)
- [插件升级至 5.0](updating-plugins-5-0.md)
- [插件升级至 3.0](updating-plugins-3-0.md)
