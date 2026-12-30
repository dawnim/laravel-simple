# 服务端与权限

给版块编辑分配权限时，通常要回答三个问题。能否修改版块？能修改哪些记录？能否看到用户邮箱？青屿分别用**操作权限、数据范围和字段权限**控制这三件事。

## 为版块编辑授权

1. 用超级管理员登录 `/admin/`，在「系统管理 → 角色管理」创建「版块编辑」角色。
2. 在角色行选择「更多 → 菜单权限」。数据范围选「全部数据」，只勾选「版块管理」下的「查看」和「修改」。
3. 在「后台账号」将角色分配给一个没有其他角色的普通管理员。
4. 换用该账号打开「社区管理 → 版块管理」。修改一个版块图标，保存并刷新论坛首页。新图标应当可见，后台没有新增或删除按钮。

版块供全站使用。[社区路由](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go)通过 `CanAll` 检查**同一个角色**是否同时具备所需权限和「全部数据」范围。一个角色有修改权但范围仅限本人，另一个角色能看全部数据却没有修改权，两者合起来仍然不能修改版块。

```mermaid
flowchart TD
    A[提交版块修改] --> B{同一角色拥有修改权限<br/>和全部数据范围？}
    B -->|否| C[返回 403]
    B -->|是| D[校验名称、简介、图标和状态]
    D -->|通过| E[保存并通知论坛刷新]
    D -->|失败| F[返回 422]
```

### 按操作限定记录范围

对于按负责人或部门划分的业务数据，`Scope` 只合并授予当前操作的有效角色范围。例如，一个角色能查看全公司的订单，另一个角色只能修改本部门订单。编辑时必须按 `update` 判断，沿用 `index` 的范围会允许跨部门修改。

[权限模型](https://github.com/dawnim/laravel-go-server/blob/main/models/permissions.go)提供 `VisibleRecords` 过滤查询，`Scope` 和 `CheckRecord` 检查已锁定的记录。业务代码需要指定负责人和部门字段。列表、详情、写入和导出分别使用对应的操作权限。

## 单独控制邮箱的访问权限

在「角色管理 → 更多 → 菜单权限」将数据范围设为「全部数据」，搜索「社区用户」并勾选「查看」。点「字段权限」右侧的「展开」，找到「邮箱」。也可以直接搜索 `bbs.users.email`。

| 授予的字段权限 | 保存后用普通管理员验证 |
| --- | --- |
| 未勾选 | 列表响应不包含邮箱，关键词搜索也不匹配邮箱 |
| 查看 | 列表显示邮箱。单独授予查看权时，按邮箱排序会返回 403 |
| 查看、筛选 | 关键词搜索可以匹配邮箱地址 |
| 查看、排序 | 可按邮箱升序或降序排列 |
| 修改 | 还需勾选按钮权限「修改资料」。没有查看权时可以填写新地址，原地址不显示 |

在「菜单管理」点击「社区用户」行的「字段 1」，可查看代码允许的操作。点击对勾查看并复制权限标识，例如 `bbs.users.email.read`。

### 在代码中声明受限字段

[用户处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/users.go)声明邮箱支持的操作，`routes/admin.go` 将 `UserFields` 赋给社区用户菜单的 `Fields`。

```go
var UserFields = []admin.FieldPermission{
    {Name: "email", Title: "邮箱", Read: true, Write: true, Filter: true, Sort: true},
}
```

只列需要限制的字段。筛选、排序和导出都依赖查看权，导入依赖修改权。这里没有声明 `Export`，因此角色不能授予邮箱导出权限。

- **通用资源**在 `Resources` 中设置 `Fields`，扩展会检查请求并从响应中移除不可见字段。
- **手写接口**在[列表查询](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/list.go)前调用 `admin.AllowField(UserFields, "email", "filter", "bbs.users", me.CanAll)`，根据结果决定是否搜索邮箱。排序、返回数据和修改资料分别检查 `sort`、`read` 和 `write`。

## 注册菜单与接口

Simple 在 [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) 将菜单、资源和接口目录交给扩展。业务路由集中在 [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go)。

标准增删改查可用[代码生成器](./generator.md)向 `Resources` 追加资源声明。自定义操作需要在 `Menus` 声明按钮，再在 `Admin` 中绑定请求和权限。以「主题管理 → 置顶」为例，菜单标识 `bbs.topics` 与按钮标识 `pin` 组成 `bbs.topics.pin`。

```go
allow(bbs.Patch("/topics/{id}/pin", community.Update("topics", "pin")), "bbs.topics.pin")
```

`bbs` 路由组提供 `/admin/bbs` 前缀和管理员身份验证。运行 `go run . admin:inspect --permission=bbs.topics.pin`，应看到 `PATCH /admin/bbs/topics/{id}/pin`。更多查询方式见[接口与权限检查](./api.md)。

## 在已有 Laravel Go 应用中接入

Simple 已完成注册。以下步骤适用于独立接入扩展的项目。当前示例使用 Go 1.27+ 和 Laravel Go v0.7.0。本地开发时将扩展放在应用的同级目录，在应用根目录执行以下命令。

```sh
go mod edit -replace github.com/dawnim/laravel-go-server=../laravel-go-server
go get github.com/dawnim/laravel-go-server
```

在 `bootstrap/app.go` 导入 `admin "github.com/dawnim/laravel-go-server"`，将 `admin.New(...)` 加入 `Options()` 的 `Packages` 列表，保留原有扩展。

```go
Packages: []laravel.Package{
    admin.New(func(a *admin.Admin) {
        a.Application = Options
    }),
},
```

参考 [Simple 环境配置](https://github.com/dawnim/laravel-simple/blob/main/.env.example) 设置数据库、缓存、队列、`ADMIN_USERNAME` 和 `ADMIN_PASSWORD`。启用 Reverb 时先填好应用密钥和私钥。新应用若没有 `APP_KEY`，先运行 `go run . key:generate`。

```sh
go run . migrate --seeder admin:defaults
```

初始化会创建管理员、技术部、工程师和「测试」角色。该角色首次创建时拥有全部数据范围和当时已注册的所有权限。正式使用时按职责另建角色。发布前移除本地 `replace` 并锁定扩展版本。
