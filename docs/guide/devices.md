# 设备管理

在 **运维管理 → 设备管理** 查看有多少台设备首次使用应用、之后是否回来，以及哪些版本出现了问题。工作概览提供当天的主要指标。排查单个用户的问题时，从 **社区管理 → 社区用户 → 登录设备** 进入，或在设备列表输入用户编号。

![设备概览的激活与活跃趋势、平台分布（演示数据）](../images/admin-devices.webp)

## 怎么读这些数字

| 指标 | 统计方式 |
| --- | --- |
| 激活 | 服务端首次收到某个平台和客户端 UUID 的有效上报。下载安装包、未打开应用、尚未上报的旧版本都不会增加计数。游客也计入。 |
| 活跃 | 每台设备每个站点自然日只算一次。近 7 天、近 30 天分别在整个窗口内去重，都包含今天。 |
| 留存 | 按激活日期分组，计算第 1、3、7、30 天当天回访的比例。例如周一激活 100 台，周二回来 35 台，次日留存为 35%。横线表示尚未到观察日或当日没有新增设备。 |
| 版本覆盖率 | 近 30 天活跃的设备中，已达到目标版本的占比。整包目标来自系统设置的「应用更新」。资源目标来自启用热更新时的 `public/updates/manifest.json`，只统计与清单原生版本匹配的设备。 |

同一台手机用浏览器、独立安装的 PWA 和 Android App 访问，会计为三台设备。同一客户端先后登录两个账号仍只算一台。设备详情里的关联时间取自会话首次成功上报。一个会话重复上报不会重复计数，退出后保留关联记录，有效会话状态随之更新。

## 标识与权限

Android 和 iOS 的统计标识取自 `CapacitorUpdater.getDeviceId()`。Web、PWA 和微信小程序各自生成随机 UUID 并保存在本地。清除数据或重装后标识可能改变。Android 的 [Device.getId()](./mobile.md#device) 仍可单独调用，统计不使用 Android ID、广告标识或设备序列号。

`admin_devices.device_key` 原样保存客户端 UUID，按平台和 UUID 联合去重。普通列表和详情只返回首尾各四位。部署前应向用户说明采集目的、字段和保存期限，并限制后台访问。

| 权限 | 可见范围 |
| --- | --- |
| `admin.devices.index` | 概览与留存 |
| `admin.devices.detail` | 设备列表、关联账号和近 30 天活跃情况 |
| `admin.devices.identifier` | 在详情中主动查看完整 UUID，需同时具备详情权限 |
| `admin.devices.errors` | 客户端异常，按用户编号筛选另需详情权限 |

后三项均需同时授予设备管理访问权限和「全部数据」范围。设备标识只用于统计，账号关联由服务端从登录会话确定。

## 排查客户端问题

例如用户反馈定位失败，先查登录设备，核对机型、系统、应用版本和资源版本，再到「客户端异常」按设备编号筛选。

- `location_timeout` 表示获取坐标超时，`location_unavailable` 表示无法定位，`place_lookup` 表示查找附近地点失败。
- `update_download`、`update_verify`、`update_rollback` 分别表示下载失败、校验失败和回滚。已知热更新目标时，异常记录显示出错的资源包版本，设备详情仍显示实际运行版本。
- `native_plugin`、`js_error`、`unhandled_rejection` 用于原生插件和脚本异常。应用在上报前崩溃或一直离线时，后台可能收不到记录。

同类异常在同一客户端一分钟内最多上报一次。服务端按日期、设备、应用与资源版本、错误码合并计数。只传预定义错误码，不传异常原文、聊天内容或 GPS 坐标。地区由服务端按请求 IP 解析，设备表只保存首次和最近地区。

## 接入自己的应用

Server 提供 `handlers/deviceactivity.Store` 和后台查询。Simple 在 `routes/api.go` 注册 `POST /api/device-activity`，支持游客和登录用户。最小请求体如下。

```json
{
  "platform": "android",
  "device_key": "e44e0bde-8eb4-4d0a-b145-bced852c9b20"
}
```

平台支持 `android`、`ios`、`web`、`pwa`、`weapp`。UUID 使用小写 v4 格式。可附带 `manufacturer`、`model`、`os_version`、`app_version`、`resource_version`、`channel`、`language` 和 `timezone`。原生 App 在构建时读取 `mobile/.env` 的 `VITE_APP_CHANNEL`，默认 `official`。渠道、激活版本和首次地区以首次上报为准。异常另传 `error_code`，热更新失败时可附 `error_version`。

成功返回 `{"day_remaining": 3600}`，数值为距离站点次日零点的秒数。客户端启动和登录后上报，同一会话恢复到前台时 15 分钟内不重复发送。跨日后的首次交互会补报，无需常驻定时器。上报失败不影响登录。原生推送令牌仍由 `POST /api/devices` 管理。

需要关联业务账号时，在 `bootstrap/app.go` 设置 `a.DeviceUsers = community.DeviceUsers`。参考 `handlers/community/devices.go` 实现会话绑定、用户编号解析和批量查询。Server 不依赖论坛的用户表。

## 更新已有站点

新安装直接执行迁移。已有社区站点还需为 `user_tokens` 添加 `device_id` 和索引。先核对[结构差异](./data.md)，确认仅涉及预期的新增项后执行同步。

```sh
./app migrate --force
./app admin:schema check --tables=user_tokens --json
./app admin:schema sync --tables=user_tokens --force
./app admin:schema check --strict
```

已有会话下次上报时自动关联。从接入上报的版本开始统计，无法从旧登录记录还原历史设备数。
