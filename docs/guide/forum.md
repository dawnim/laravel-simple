# 青屿社区

青屿社区是 Simple 自带的论坛示例。访客可以浏览公开主题，注册后可以发帖、回复、收藏和私信。使用用户名或邮箱配合密码登录。论坛账号与 `/admin/` 的管理员账号相互独立。

首次安装会创建「综合讨论」版块。可以先在网页发一篇长帖，再用手机打开同一链接，验证正文排版、图片预览和回复通知。[手机网站、PWA 和 App](./mobile.md) 共用 Vue 页面。[微信小程序](./mobile.md#wechat)使用独立页面，连接同一个论坛。

修改发帖、聊天或个人设置时，可按[功能查找对应的前端文件](./frontend.md#changes)。

<img src="../images/forum-desktop.webp" alt="青屿社区首页" width="2496" height="1442">

## 选择主题色 {#appearance}

默认使用「岛屿青」，还可选择「海湾蓝」「鸢尾紫」「玫瑰红」和「琥珀橙」。选择后立即生效，偏好保存在当前设备上。

- **网站、PWA 和 App**　登录后打开头像菜单，或进入「个人设置 → 主题色」。顶部的主题按钮可循环切换跟随系统、亮色和暗色。
- **微信小程序**　进入「我的」，点右上角的设置图标，分别选择明暗模式和主题色。

各端共用 [palettes.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/palettes.ts)。添加配色时填写固定标识 `name`、显示名称 `label` 和明暗两套颜色值 `light`、`dark`，并补充名称翻译。

## 浏览和发布主题 {#publish}

广场默认按「活跃」排序。网站和 App 在广场切换版块时保留当前排序。符合筛选条件的置顶主题优先显示。

| 排序 | 列表规则 |
| --- | --- |
| 活跃 | 最近有回复的主题排在前面，无回复时按发布时间计算 |
| 最新 | 按主题发布时间倒序排列 |
| 热门 | 只看最近 7 天发布的主题，先比较回复数，再比较点赞数 |

选择「发布」并指定版块。草稿保存在当前设备上，两种发布形式使用同一个主题列表。

发动态或回复时，工具栏在输入框下方。网站、PWA 和 App 的提交按钮在工具栏最右侧，微信小程序的提交按钮在编辑区右上角。

电脑上，表情和[图库](./media.md#library)在对应按钮旁弹出，输入框保持原位。手机上，点表情或图库图标就能切换面板。可以连续插入多个表情，再点键盘图标回到原来的光标位置继续输入。

- **动态**适合简短内容，最多 512 个字符和 9 张图片。可以只发文字或只发图片。动态和回复中的图片可以先预览或移除，点提交按钮后才会发布。
- **长帖**适合图文混排。选择「写长帖」，填写 1 至 200 个字符的标题和 Markdown 正文。可以直接粘贴图片，也可以从[个人图库](./media.md)选择。列表从正文提取摘要和配图，详情页只在插入位置显示图片。

发帖时，服务器根据请求 IP 查询地区。能识别时，主题上显示地区名称。

打开长帖或动态详情，阅读量增加一次。浏览列表、预览编辑、切换回复页和在详情页登录都不会额外计数。作者和访客看到相同的累计阅读量，后台「社区管理 → 主题管理」也会显示。

新长帖可以[推送到 Telegram 群](./telegram.md#articles)。群里只显示版块、标题和原文入口。

```mermaid
flowchart TD
    A["选择版块"] --> B["动态 · 短文或配图"]
    A --> C["长帖 · 标题与 Markdown 正文"]
    B --> D["POST /api/bbs/topics"]
    C --> D
    D --> E{"同一作者用过这个请求号吗？"}
    E -->|重试| F["返回已有主题"]
    E -->|首次提交| G["保存主题、关联附件、发放积分"]
    G --> H["返回新主题"]
```

### 接入其他客户端

使用论坛账号的令牌调用 `POST /api/bbs/topics`。两种形式都要传 `board_id` 和 `request_id`。下面是同一版块内的两个独立请求，版块和附件编号需换成实际值。

```json
{
  "board_id": 1,
  "request_id": "trip-photo-001",
  "text": "退潮后，礁石间留下了许多小水潭。",
  "image_ids": [88, 89]
}
```

```json
{
  "board_id": 1,
  "request_id": "trip-article-001",
  "title": "潮间带观察笔记",
  "content": "## 退潮之后\n\n![潮池](attachment:88)\n\n记录同一处潮池在不同时段的变化。"
}
```

长帖只提交标题和正文两个内容字段。若同时传入动态的 `text` 或非空 `image_ids`，接口会拒绝请求。每次新发布生成新的请求号，重试同一次提交时沿用原值，避免重复创建主题和发放积分。

[主题处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/topics/write.go)将两种主题都写入 `bbs_topics`。只有长帖另存一条 `bbs_posts` 正文记录。编辑已有主题调用 `PATCH /api/bbs/topics/{id}`。

详情接口 `GET /api/bbs/topics/{id}` 已计入本次阅读，返回累计值 `view_count`。编辑时加上 `?preview=1`。如果页面已有服务端渲染的正文，只调用一次 `POST /api/bbs/topics/{id}/views`，同时获取阅读量、点赞和收藏状态。

## 回复、引用和提及 {#notifications}

在帖子或回复中输入 `@`，从候选列表选择用户。一次最多提及 10 人。同一条回复既引用又提及同一位用户时，对方只收到一条通知。

可用两个账号验证这条流程。

1. 作者发布长帖，在正文中提及另一位成员。
2. 该成员打开「消息 → 互动通知 → @我」，进入长帖，引用原文并在回复中提及作者。
3. 作者打开通知，应直接定位到对应回复。回复链接末尾的 `#r-{id}` 标识该条回复。

```mermaid
sequenceDiagram
    participant A as 作者
    participant S as 论坛
    participant B as 收件人
    A->>S: 发布内容并提及成员
    S->>S: 在同一事务中保存内容和通知
    S-->>A: 发布成功
    alt 收件人在线
        S-->>B: WebSocket 通知收件箱有更新
    else 收件人离线
        B->>S: 重新登录或恢复连接
    end
    B->>S: 查询未读数并打开通知
    S-->>B: 返回当前可见的内容
```

[通知写入](https://github.com/dawnim/laravel-simple/blob/main/actions/notifications.go)按收件人合并原因。[实时连接](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts)恢复后，客户端重新获取未读数和消息。App 还可启用[系统推送](./mobile.md#push)。

## 全站聊天室和私信 {#chat}

打开「消息 → 全站聊天室」参与公开讨论。要发私信，进入对方主页选择「私信」。消息列表还提供「互动通知」和[社区公告](./announcements.md)入口。

| 场景 | 文字上限 | 附件与操作 |
| --- | --- | --- |
| 全站聊天室 | 每条 1,000 个字符 | 最多 9 个附件，支持回复、引用和 @ 提及。每个账号每秒最多发一条 |
| 私信 | 每条 2,000 个字符 | 最多 9 个附件，支持回复、引用和屏蔽对方 |

聊天工具栏始终在输入框上方。手机上可以直接切换表情、图片和附件，点键盘图标就能从原来的光标位置继续输入。自己的消息可以在发送后两分钟内撤回。

- **图片和文件**　点图片图标或回形针，在[快捷面板](./media.md#library)选择最近上传的图片或文件。**选中即发送**，输入框里的草稿会保留。
- **电脑**按 Enter 发送，按 Shift + Enter 换行。使用输入法选词或选择提及对象时，Enter 先确认当前选择。
- **手机网站、PWA、App 和微信小程序** 使用键盘上的发送键。只输入表情时，输入框右下角会显示发送图标，点一下即可发送。小程序的换行操作取决于微信客户端和输入法。

### 断线后如何补齐私信 {#history}

[WebSocket 事件](./realtime.md#channels)带回消息编号，客户端凭当前账号的令牌读取内容。假设断线前读到了第 120 号消息，重连后可以用 `GET /api/bbs/conversations/{code}/messages?after_id=120` 补拉，每页最多 30 条。

```mermaid
sequenceDiagram
    participant C as 客户端
    participant S as 服务端
    Note over C,S: 离线期间收到 35 条私信
    C->>S: GET messages?after_id=120
    S-->>C: 30 条，后面还有消息
    C->>S: GET messages?after_id=150
    S-->>C: 剩余 5 条
    C->>C: 按消息编号合并
    C->>S: 阅读后 PUT read 更新已读位置
```

图中为便于说明使用了连续编号。实际请求要取响应里最后一条消息的编号，并检查 `has_more_after`。向上翻页用 `before_id`，定位引用用 `around_id`。同一条消息被撤回时，[共用的合并逻辑](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/messages.ts)用最新状态替换原记录。重试发送同一条消息沿用 `request_id`，修改草稿后重新生成。

## 管理内容和积分 {#moderation}

管理员按[角色权限](./server.md)在后台「社区管理」中操作。前台的社区管理员则使用自己的论坛账号管理内容，无需登录后台。

| 后台入口 | 对社区的影响 |
| --- | --- |
| 主题管理 | 置顶影响排序，移版改变所属版块。锁定后仍可阅读，普通成员不能继续回复，作者不能编辑 |
| 回复管理 | 隐藏的回复不再公开显示 |
| 社区用户 | 可修改资料、禁言、调整积分、查询流水或授予社区管理权限。禁言期间不能发帖、回复或发送消息 |
| 聊天大厅 | 关闭全站聊天室后，私信仍可用 |

社区管理员可在前台编辑或删除他人的主题和回复、封禁违规用户。代为编辑时只能保留或移除已有图片，不能访问作者图库或新增图片。这项授权不授予后台权限。

发布长帖获得 5 分，发布动态获得 2 分，回复获得 1 分。编辑不重复计分。成员在「个人设置 → 积分明细」查阅流水。服务端在同一事务中锁定用户、更新余额并写入 `bills`。每笔流水满足 `before + value = after`，扣分后余额不能为负。

## 验证网页首屏与 SEO {#seo}

参照[长帖加载时序图](./frontend.md#first-paint)，分别验证地址栏直接打开和站内跳转。

直接打开一篇公开长帖的 `/t/{id}` 地址，选择「查看网页源代码」。在 `<article>` 中找到正文原句，再检查页面标题和 `rel="canonical"` 链接。开发者工具的「元素」面板显示的是脚本执行后的页面，无法单独证明首屏包含正文。

[Go 处理器](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/forum.go)读取主题和回复，[网页模板](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html)输出 HTML，Vue 接管后续交互。搜索结果标记为 `noindex, follow`，消息、个人设置和发帖页标记为 `noindex, nofollow`。同一地址如何在浏览器和已安装的 App 中打开，见[分享链接与 App 跳转](./sharing.md)。

公开主题页的 HTML 含 `DiscussionForumPosting` 标记和 `article:published_time` 发布时间。主题有配图时，分享预览使用第一张图。关闭 JavaScript 后刷新，仍可浏览列表、图片和公开回复。[微信分享路径](./sharing.md)不影响网站的公开网址。

## 增加界面语言 {#languages}

语言菜单只切换界面文案，昵称、草稿、帖子和消息保留原文。网页通过 `bbs_locale` Cookie 让 Go 在首次渲染时使用所选语言，App 将偏好存入设备的 `bbs.locale`。

以日语为例，在 `lang/` 新增 `ja_JP.json`，参考 `en_US.json` 使用中文原文作为键，保留 `{name}`、`:n` 等占位符。前端会将其识别为 `ja-JP`。重新编译 Go、构建网站并同步 App，再验证切换、刷新和重新启动。Markdown 编辑器目前提供中文与英文两套工具栏文案，其他语言使用英文。

微信小程序直接读取 `lang/en_US.json`。增加语言时，还需在 `mini/src/forum.ts` 加载对应词典，在 `mini/src/pages/settings.vue` 添加语言选项，并运行 `npm run wechat:build` 重新构建。
