# 接口与权限检查

在「社区用户」中调整积分时，后台调用哪条接口？谁可以调用它？在本地开发环境打开「开发工具 → 接口文档」，搜索 `bbs.users.adjust`，即可查看这次操作的完整路径。

| 详情 | 示例 | 用途 |
| --- | --- | --- |
| 方法与路径 | `POST /admin/bbs/users/{id}/score-bills` | 核对客户端发出的请求 |
| 权限标识 | `bbs.users.adjust` | 核对角色是否拥有「调整积分」权限 |
| 路由定义 | [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) | 查看路由分组、权限和中间件 |
| 处理函数 | [community.Adjust](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/users.go) | 查看积分变更、流水和审计记录如何在同一事务中保存 |

接口文档页面需要 `APP_ENV=local` 和 `admin.api.index` 权限。页面只允许使用当前管理员身份调试 `/admin/` 下的 GET 接口。调整积分属于写操作，只能在这里查看定义。

## 积分和余额权限 {#ledgers}

管理员在「社区用户 → 账户明细」中只能看到已授权的流水。原有的 `bbs.users.bills` 权限仍用于积分。查看余额需要单独授权。

| 操作 | 后台接口 | 权限 |
| --- | --- | --- |
| 查积分流水 | `GET /admin/bbs/users/{id}/score-bills` | `bbs.users.bills` |
| 调整积分 | `POST /admin/bbs/users/{id}/score-bills` | `bbs.users.adjust` |
| 查看用户列表中的余额及余额流水 | `GET /admin/bbs/users/{id}/bills` | `bbs.users.balance` |

调整积分的请求体示例为 `{"request_id":"review-42","value":-3,"remark":"撤销重复奖励"}`。正数增加积分，负数扣减积分。重试同一笔调整时沿用相同的请求号和内容。余额目前只读。

论坛成员在[账户明细](./forum.md#accounts)中查询自己的记录。积分和余额分别使用 `GET /api/bbs/me/score-bills` 和 `GET /api/bbs/me/bills`，服务端根据登录身份确定用户。

## 按模块查找和导出

页面默认显示「后台管理」。要查网站、PWA、App 和微信小程序共用的回复接口，选择「前台应用 → 社区内容 → 帖子回复」。宽屏下，左侧目录显示各分类的接口数量。窄屏下，在表格上方切换分类。

关键词和请求方式只筛选当前列表。点击 **OpenAPI** 可导出当前分类及其子分类的全部接口。要导出完整文档，先选「全部接口」。每条接口的 `tags` 保留完整分类路径。

后台接口按权限标识匹配菜单。业务接口可在 `routes/api.go` 的 `apiCategories` 中指定分类，匹配时优先使用最长的路由前缀。

## 从命令行定位接口

在应用根目录运行。`admin:inspect` 读取已注册的 `/admin/` 和 `/api/` 路由，既能查后台操作，也能查各端共用的社区接口。

```sh
go run . admin:inspect --route=/api/bbs/announcements
go run . admin:inspect --permission=bbs.users.adjust --json
go run . admin:inspect --table=bbs_announcements
go run . admin:inspect --model=AdminRole
```

`--route` 和 `--model` 支持部分匹配，`--permission` 和 `--table` 使用完整名称。多个条件同时生效。按路由查询公开公告，可以看到列表和详情接口。按表名查询时，只能找到已声明模型的接口。

权限列展示路由上登记的权限。处理器还可能检查记录归属、[字段权限](./server.md)和业务状态。例如，删除已发布的公告还需要发布权限。实际排查 403 时，应同时查看处理器。

## 导出接口定义

```sh
go run . admin:openapi --output=openapi.json
go run . admin:types --output=api.d.ts
```

前者生成 OpenAPI 3.1 文档，后者生成 `AdminAPI` 类型。生成的资源通过 `Input` 和 `Model` 声明请求与响应字段。手写接口可在 `routes/admin.go` 的 `Catalog()` 中补充类型，`Admin` 中的 `allow` 负责登记权限并绑定中间件。未声明模型的路由仍可检索，但不会生成 TypeScript 类型。

## 发布前检查接口变化

在修改接口之前，保存一份当前版本的接口快照。

```sh
go run . admin:snapshot --output=baseline.json
```

修改后，在相同应用环境中运行检查。开发环境会多注册一些路由，跨环境比较可能产生无关差异。

```sh
go run . admin:check --from=baseline.json
```

删除接口或权限、改变路由权限或中间件、删除已声明的字段或改变字段类型，都会使检查返回非零状态。更新快照前，确认仍在使用旧版本的 App 是否依赖这些接口。直接运行 `go run . admin:check` 可以检查当前路由引用的权限是否都已定义。
