# 青屿Admin 开发手册

[青屿文档](https://docs.tealisle.com/) · [GitHub Pages](https://dawnim.github.io/laravel-simple/)

青屿Admin 由 Laravel Go 服务端扩展和 Vue 3 后台组件库组成。示例项目 **Laravel Simple** 使用这两个扩展实现青屿社区，包含管理后台、社区网站、PWA、iOS、Android 和微信小程序。

初次使用，按[快速开始](./guide/quickstart.md)启动后台和社区。已有 Laravel Go 项目，可以从[服务端接入](./guide/server.md)和[后台页面](./guide/admin.md)开始。除非另有说明，命令均在项目根目录执行。

## 入门

| 章节 | 内容 |
| --- | --- |
| [快速开始](guide/quickstart.md) | 选择项目模板，安装依赖，登录后台并发布第一篇帖子 |
| [框架功能](guide/features.md) | 区分扩展和示例项目的职责，添加自定义设置 |
| [目录结构](guide/structure.md) | 定位路由、页面与构建入口，追踪版块图标的更新过程 |
| [后台使用手册](guide/console.md) | 分配角色，核对操作记录，配置存储与邮件 |

## 社区与移动端

| 章节 | 内容 |
| --- | --- |
| [社区前端架构](guide/frontend.md) | 从页面入口追踪请求，了解五端如何共享代码、加载首屏和更新数据 |
| [青屿社区](guide/forum.md) | 发布动态和长帖，处理回复、私信、通知与内容审核 |
| [移动应用与 PWA](guide/mobile.md) | [命令速查](guide/mobile.md#build)、本机联调、iOS 和 Android 打包发布、[微信小程序接入](guide/mobile.md#wechat) |
| [分享链接与 App 跳转](guide/sharing.md) | 用同一个网址打开网页或 App，为社区公告添加分享入口 |
| [附件与编辑器](guide/media.md) | 接入图库与 Markdown，管理图片引用和文件清理 |
| [社区公告开发实例](guide/announcements.md) | 从数据表、发布权限到社区消息中心，完成一项业务功能 |

## 后台开发

| 章节 | 内容 |
| --- | --- |
| [服务端与权限](guide/server.md) | 注册菜单和接口，控制操作、字段与数据范围 |
| [后台页面](guide/admin.md) | 用同一组字段定义列表和表单，自定义单元格与输入控件 |
| [代码生成](guide/generator.md) | 从已有数据表生成模型、接口和页面，检查路由与授权 |
| [接口与权限检查](guide/api.md) | 查找处理函数，导出 OpenAPI 和 TypeScript 类型，比较接口变更 |
| [导入与导出](guide/transfers.md) | 处理 CSV 和 Excel 文件，跟踪任务进度并下载结果 |

## 部署与运维

| 章节 | 内容 |
| --- | --- |
| [部署与维护](guide/operations.md) | 构建生产环境，配置域名和反向代理，检查服务状态 |
| [实时通信](guide/realtime.md) | 配置频道授权、WebSocket 网关与跨节点消息分发 |
| [队列与定时任务](guide/queue.md) | 配置串行和并发队列，监控任务积压与进程数量 |
| [设备管理](guide/devices.md) | 了解设备激活、活跃和留存，按用户查找设备、版本和客户端异常 |
| [Telegram 机器人](guide/telegram.md) | 查询个人、群组和频道 ID，扩展命令与按钮回调 |
| [数据库结构同步](guide/data.md) | 管理迁移与结构快照，预览并同步差异 |
| [安全审计与告警](guide/security.md) | 核对告警规则、通知渠道和外部服务连接 |
| [文档维护与发布](guide/docs.md) | 本地预览、双语维护、独立域名与 GitHub Pages 部署 |

## 技术参考

- [Laravel Go](laravel-go/index.md) · 青屿使用的服务端框架
- [Capacitor](capacitor/index.md) · 移动工程、设备插件与平台配置
- [Laravel PHP](laravel-php/index.md) · PHP 框架参考
- [Laravel Rust](laravel-rust/index.md) · Rust 框架参考

各卷首页注明版本、来源与许可。Laravel 中文译文与文档主题基于 [Dawn](https://github.com/dawnim/dawn-simple/tree/main/docs)。Capacitor 各章提供中文导读与对应的英文原文。
