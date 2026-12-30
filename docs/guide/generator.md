# 代码生成

代码生成器根据现有表或新表定义，创建模型、管理接口、菜单、Vue 页面和功能测试。后台页面和命令行使用同一套模板。生成的接口位于 `/admin/`，供管理员使用。网站和 App 面向社区用户的接口需在 `/api/` 下单独定义，见[社区公告实战](./announcements.md)。

## 选择数据来源和页面形式

在应用根目录将 `.env` 中的 `APP_ENV` 设为 `local`，连接开发数据库。打开「开发工具 → 代码生成」，当前管理员需要 `admin.generator.index` 权限。

1. **选择数据来源**。已有数据表时选「现有表」，生成器会读取列名、类型和注释。选「新建表」时，填写表名并添加字段，生成器会额外创建迁移。
2. **设置菜单和路径**。填写菜单名称并选择上级菜单。页面目录留空表示 `admin/src/views`，填 `shop/content` 表示 `admin/src/views/shop/content`。接口路径不随页面目录改变。
3. **选择页面形式**。标准列表和表单选 `CrudPage`，只需维护字段定义。需要改动布局或交互时选「完整页面」，直接修改生成的 Vue 代码。需要批量处理时开启「导入导出」。
4. **预览页面**。调整字段顺序、标题、控件和必填项，分别查看列表和表单。可用作关键词搜索的字段类型是 `text` 和 `textarea`。

| 操作 | 结果 |
| --- | --- |
| 预览代码 | 逐项查看文件内容，区分新建、追加、相同和冲突。超级管理员还可以查看差异 |
| 下载代码 | 获取包含源码和表定义 JSON 的 ZIP，适合手动合并已有代码 |
| 写入项目 | 超级管理员确认清单后写入文件并更新注册代码。需要 `admin.generator.write` 权限，存在冲突时停止写入 |

现有表应使用整数主键 `id`。`created_at` 和 `updated_at` 需要成对出现。归属和时间字段默认只读。系统表、保留表或含密码、令牌等敏感字段的表不适合自动生成，需要单独设计表单和权限。

### 只预览，不写入文件

在包含论坛的 Simple 项目中，可以用版块表了解完整页面会生成哪些文件。

```sh
go run . admin:generate bbs_boards --mode=full --directory=shop --preview
```

`--preview` 只显示文件状态。加上 `--json` 可以查看源码和差异。**单独使用 `--json` 仍会写入文件**，只做检查时请保留 `--preview`。

## 新建商城公告

本例创建 `shop_announcements`，与论坛自带的 `bbs_announcements` 独立。在项目根目录保存以下内容为 `announcements.json`。迁移会自动添加 `id`、`created_at` 和 `updated_at`。

```json
{
  "new": true,
  "table": "shop_announcements",
  "title": "公告管理",
  "parent_key": "admin.system",
  "transfers": true,
  "fields": [
    { "name": "title", "label": "标题", "type": "text", "list": true, "search": true, "required": true },
    { "name": "content", "label": "正文", "type": "markdown", "required": true },
    { "name": "status", "label": "状态", "type": "number", "list": true, "required": true }
  ]
}
```

先预览。确认目录和文件清单后，再写入项目并执行迁移。

```sh
go run . admin:generate shop_announcements --definition=announcements.json --directory=content --preview
go run . admin:generate shop_announcements --definition=announcements.json --directory=content
go run . migrate
```

菜单位于「系统管理 → 公告管理」，页面路径为 `/content/shop_announcements`，管理接口为 `/admin/shop_announcements`。`parent_key` 决定菜单位置，`--directory` 决定页面目录。

| 文件 | 用途 |
| --- | --- |
| `models/shop_announcement.go` | 声明公告模型 |
| `handlers/shopannouncements/` | 处理增删改查。开启导入导出后还会生成 `transfers.go` |
| `routes/admin.go` | 导入处理器包，在 `Resources` 中登记模型、输入类型、处理器和可选的导入导出服务 |
| `admin/src/views/content/shop_announcements.vue` | 定义后台列表和表单 |
| `database/migrations/` | 保存并注册新表迁移。现有表跳过此步骤 |
| `tests/feature/shop_announcements_test.go` | 检查未登录请求能否访问接口 |

## 验证路由和权限

```sh
go run . admin:inspect --permission=app.shop_announcements.index
go run . admin:check
go test ./tests/feature -run TestShopAnnouncementsRequireAdmin
```

查询结果应包含 `GET /admin/shop_announcements` 和 `GET /admin/shop_announcements/{id}`。启用导入导出后，还会列出导入模板、导入记录和导出等接口。生成的测试验证未登录请求返回 401。

重启应用并刷新后台。在「系统管理 → 角色管理」选择「更多 → 菜单权限」，为普通管理员分配以下权限。权限前缀为 `app.shop_announcements`。

| 操作 | 权限后缀 |
| --- | --- |
| 列表和详情 | `index` |
| 新增、修改、删除 | `store`、`update`、`destroy` |
| [导入、导出](./transfers.md) | `index` 加 `import` 或 `export` |

先只授予查看权限，确认列表和详情可读，直接提交新增请求返回 403。再授予新增权限，创建一条公告并按标题搜索。若公告按部门隔离，还应在查询、写入和导出时检查[数据范围](./server.md)。新增迁移后更新[结构快照](./data.md)。

[生成命令](https://github.com/dawnim/laravel-go-server/blob/main/commands/generate.go) · [代码模板](https://github.com/dawnim/laravel-go-server/tree/main/resources/stubs)
