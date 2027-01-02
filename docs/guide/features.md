# 框架功能

青屿Admin 提供服务端和管理后台两个扩展。[Laravel Simple](https://github.com/dawnim/laravel-simple) 用这两个扩展实现青屿社区，展示如何用同一套服务端接口支持网站、PWA、App 和微信小程序。

| 组成 | 提供的功能 | 开发入口 |
| --- | --- | --- |
| [Laravel Go Server](./server.md) | 后台账号、权限、文件存储、队列与实时通信 | 在 `bootstrap/app.go` 注册业务资源、菜单与设置 |
| [Laravel Admin](./admin.md) | 后台布局、列表、表单、Markdown 编辑器和媒体组件 | 在 `admin/src/views/` 添加业务页面 |
| [青屿社区](./forum.md) | 版块、帖子、回复、公告和聊天 | 在 `routes/api.go` 定义接口，在 `resources/js/api/` 维护共用请求 |
| [网站和 PWA](./frontend.md#first-paint) | Go 渲染公开内容，Vue 接管交互 | 修改 `resources/views/forum.html` 和 `resources/js/pages/` |
| [iOS 和 Android](./mobile.md#run-app) | 复用网站的 Vue 页面，调用相机、分享和通知 | 在 `mobile/` 配置 Capacitor 和原生功能 |
| [微信小程序](./mobile.md#wechat) | 使用 Taro 4 和 Vue 3，复用社区接口和部分组件 | 在 `mini/src/app.config.ts` 注册页面，在 `mini/src/pages/` 开发 |

## 后台如何读取版块列表

管理员调整帖子的所属版块时，需要选择目标版块。移版窗口与版块管理页共用一个列表接口。服务端根据当前管理员的权限决定是否返回数据。

```mermaid
flowchart TD
    A[社区管理 · 版块管理] --> B[Vue 页面 /bbs/boards]
    B --> C[请求 /admin/bbs/boards]
    C --> D{数据范围为全站，且可<br/>查看版块或移版？}
    D -->|是| E[读取版块列表]
    D -->|否| F[拒绝访问]
```

- [后台入口](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts)将 `admin/src/views` 下的页面交给 `createAdmin`。在[版块页面](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue)调整字段和交互。
- [应用入口](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go)在 `admin.New` 中注册扩展。`a.Resources = routes.Resources` 注册通用业务资源，`a.Menus = routes.Menus` 加入自定义菜单。
- [后台路由](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go)逐条绑定处理器和权限。读取版块列表需要全站范围的 `bbs.boards.index` 或 `bbs.topics.move`，方便版主移版时选择目标版块。

## 为社区增加欢迎语

假设运营人员需要定期更换社区欢迎语。将文案保存到后台设置，各端就能通过同一接口读取最新内容。下面添加设置和接口。展示位置可参考[各端页面与组件](./frontend.md#changes)。

在 `bootstrap/app.go` 导入 `adminservices "github.com/dawnim/laravel-go-server/services"`，在现有 `admin.New` 回调中加入一个配置组。

```go
a.Options = append(a.Options, adminservices.OptionGroup{
    Name: "社区设置",
    Options: []adminservices.Option{
        {Key: "bbs.welcome", Label: "欢迎语", Type: "textarea"},
    },
})
```

重启应用，在「系统管理 → 系统设置 → 社区设置」填写欢迎语并保存。分组和字段由代码维护，后台修改字段值。在 [routes/api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go) 的 `API` 函数中加入读取接口。该文件已经导入 `services` 和 `web`。

```go
route.Get("/welcome", func(r *web.Request) *web.Response {
    welcome, err := services.OptionValue[string](r, "bbs.welcome")
    if err != nil {
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"welcome": welcome})
})
```

将欢迎语设为「欢迎来到青屿社区」，打开 `/api/welcome`。修改文案并保存后，刷新接口即可看到新内容。

```json
{"welcome":"欢迎来到青屿社区"}
```

公开接口只返回欢迎语。`secret` 类型的配置在数据库中以明文保存，仅供服务端读取，详见[安全审计与告警](./security.md)。

## 用户编号

[用户编号扩展](https://github.com/dawnim/laravel-go-server/blob/main/support/identity/users.go)通过 `identity.Users[models.User]` 注册。安装迁移为已有用户补齐 `unique_id`，通过模型创建用户时自动分配编号。业务关联使用 `users.id`，显示和查找用户可以用 `unique_id`。迁移站点时保留 `admin_settings` 中的编号配置和原 `APP_KEY`。

## 发布地区

[发帖处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/topics/write.go)通过 `geoip.Lookup(r, clientip.IP(r))` 查询发布地点。首次使用时，先下载离线库，再用公网地址验证查询结果。

```sh
go run . admin:geoip update
go run . admin:geoip status
go run . admin:geoip lookup 1.1.1.1
```

长帖和未标记地点的动态显示 IP 所在城市。缺少城市时显示省、州或自治区，仍无结果时显示国家或地区。内网地址及无法定位的地址不显示地区。若作者为动态[选择或填写了公开地点](./forum.md#publish)，优先显示该地点，例如「北京市·马家湾湿地公园」。

使用反向代理时，将实际代理地址或网段填入 `TRUSTED_PROXIES`。开启 `GEOIP_AUTO_UPDATE=true` 后由调度器每日更新离线库。
