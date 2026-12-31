# 社区公告开发实例

以一则「周五晚间维护」公告为例，编辑可以提前写好图文，负责人决定何时发布。维护结束后，论坛会同时停止展示公告和配图。

`bbs` 模板已包含完整功能，可以直接按下面的步骤操作。使用 `admin` 模板的开发者可以先[生成公告管理页面](#generate)。

## 发布与验证 {#publish}

在「系统管理 → 角色管理」中配置两个角色，数据范围都选「全部数据」。以下操作的权限前缀为 `bbs.announcements`。

| 角色 | 权限 | 可执行的操作 |
| --- | --- | --- |
| 编辑 | `index`、`store`、`update` | 查看公告、新建和修改草稿 |
| 发布人 | 编辑的全部权限，另加 `publish` | 发布、撤回和修改已发布的公告 |

插入图片还需要附件查看、上传和下载权限。删除草稿需要 `destroy`。公告一旦标记为已发布，即使尚未上线或已经过期，修改和删除都要同时具备相应操作权限和发布权限。

1. 编辑打开「社区管理 → 社区公告」，新增「周五晚间维护」，填写正文并插入一张图片。可以写「本周五 22:00 至 22:30 暂停发帖和回复，已发布的内容可正常阅读。」保存后点击标题预览。编辑看不到发布开关。
2. 发布人打开同一条草稿，先留空上线和下线时间，在列表中将「草稿」切换为「已发布」。
3. 在网站、PWA、App 或微信小程序登录论坛，打开「消息 → 社区公告」，点击标题查看正文及配图。在浏览器直接访问 `/announcements/{id}`，查看网页源代码，确认 `<article>` 中包含公告正文。
4. 发布人将公告切回「草稿」。刷新公告列表，这条公告应已消失。重新请求原详情页、详情接口和配图地址，都应返回 404。后台仍可预览草稿。

## 设置展示时段

如需提前通知读者，可将上线时间设为周五 18:00，下线时间设为当晚 22:30，然后开启发布。18:00 起可见，22:30 起隐藏。后台仍显示「已发布」，因为服务器在每次读取时判断可见性。

| 条件 | 规则 |
| --- | --- |
| `status` | `1` 为已发布，`2` 为草稿。草稿始终不可见 |
| `starts_at` | 留空时发布后立即展示 |
| `ends_at` | 留空时不设截止时间。若同时填写两项，下线时间必须晚于上线时间 |

接口使用 Unix 秒。更新时省略时间字段会保留原值，传 `null` 可以取消对应的时间限制。

```mermaid
sequenceDiagram
    participant E as 编辑
    participant S as 青屿服务端
    participant P as 发布人
    participant R as 论坛读者
    E->>S: 保存 Markdown 草稿
    S->>S: 保存正文并关联配图
    P->>S: 开启发布
    S->>S: 检查发布权限并更新状态
    R->>S: 请求公告详情或配图
    alt 已发布且在展示时段内
        S-->>R: 返回正文或图片
    else 草稿、未上线或已过期
        S-->>R: 404
    end
```

## 从后台到读者

[后台页面](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/announcements.vue)通过[管理路由](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) 保存公告。切换发布状态时，页面向 `PATCH /admin/bbs/announcements/{id}/publish` 提交 `{"value":1}`，撤回时提交 `{"value":2}`。

[保存公告](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/announcements.go)时，服务端将正文图片地址替换为 `attachment:编号`。引用记录的 `scope` 是 `bbs_announcement`，`resource_table` 是 `bbs_announcements`，`resource_id` 是公告主键。移除图库中的原上传记录不会影响配图。删除公告才会解除关联，文件清理见[附件管理](./media.md)。

[论坛处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/announcements.go)对各端使用[同一套展示条件](https://github.com/dawnim/laravel-simple/blob/main/models/announcement.go)。以下地址均可直接用浏览器检查。

| 地址 | 公告不可见时的结果 |
| --- | --- |
| `/api/bbs/announcements` | 返回的列表不包含该公告 |
| `/api/bbs/announcements/{id}` | 返回 404 |
| `/api/bbs/announcements/{id}/attachments/{attachment}` | 返回 404 |
| `/announcements/{id}` | 返回 404 |

在 `bbs` 项目根目录运行 `go test ./tests/feature -run TestAnnouncementVisibility`，可验证展示时段、配图访问、服务端渲染和删除操作。

## 生成公告管理页面 {#generate}

这个练习适用于独立的 `admin` 项目。它会生成基本的增删改查页面。上面的发布权限、展示时段和论坛阅读入口由 `bbs` 项目单独实现。已有论坛的项目请跳过这一步，以免重复建表。

用[青屿 CLI](./quickstart.md#cli) 创建一个独立后台，使用空数据库完成练习。

```sh
go run docs.tealisle.com/create@latest bulletin --template=admin --no-dev
cd bulletin
```

在新项目根目录创建 `announcements.json`。用 `search` 指定可搜索的标题，用 `markdown` 指定正文编辑器。

```json
{
  "new": true,
  "table": "bbs_announcements",
  "title": "社区公告",
  "parent_key": "admin.system",
  "fields": [
    { "name": "title", "label": "标题", "type": "text", "list": true, "search": true, "required": true },
    { "name": "content", "label": "正文", "type": "markdown", "required": true },
    { "name": "status", "label": "状态", "type": "number", "list": true, "required": true }
  ]
}
```

先检查预览列出的文件，再写入项目、执行迁移并运行生成的测试。

```sh
go run . admin:generate bbs_announcements --definition=announcements.json --directory=bbs --mode=full --preview
go run . admin:generate bbs_announcements --definition=announcements.json --directory=bbs --mode=full
go run . migrate
go run . admin:inspect --permission=app.bbs_announcements.index
go test ./tests/feature -run TestBbsAnnouncementsRequireAdmin
npm run dev
```

打开「系统管理 → 社区公告」，新增一条记录并按标题搜索。`parent_key` 决定父菜单，`--directory=bbs` 将页面写入 `admin/src/views/bbs/`。在 `routes/admin.go` 的 `Resources` 中可以找到新注册的 `/admin/bbs_announcements` 接口，权限前缀为 `app.bbs_announcements`。更多选项见[代码生成器](./generator.md)。
