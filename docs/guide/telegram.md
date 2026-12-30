# Telegram 机器人

青屿内置两条命令。发送 `/start` 打开菜单，发送 `/my` 查看本人信息。

## 启用机器人 {#listen}

1. 按[快速开始](./quickstart.md)启动应用。开发环境运行 `npm run dev`，生产环境运行 `./app admin:start`。
2. 在「系统管理 → 系统设置 → Telegram」填入专用机器人的 Token，开启「启用机器人」并保存。只用来查号时，无需选择通知群。
3. 私聊机器人，发送 `/my`。收到自己的 Telegram ID 和机器人 ID 即表示收发正常。

`admin:start` 自动管理命令接收器。停用机器人后，接收器会停止。更换 Token 后会自动重新连接。修改通知群或推送内容不会重启接收器。

接收器启动时同步默认命令菜单，保留已有业务命令，单独配置的语言和会话菜单不受影响。菜单同步失败时仍会继续接收消息。

接收器通过 [getUpdates](https://core.telegram.org/bots/api#getupdates) 长轮询接收命令和按钮回调。请勿让其他程序同时轮询同一机器人。若已绑定 Webhook，青屿保留原配置，只负责发送消息，不接收命令。

### 查看进程

运行 `./app admin:status`，按角色区分接收器和发送队列。

| 角色 | 职责 |
| --- | --- |
| `telegram` | 接收命令和回调。[多机部署](./operations.md#multiple-hosts)时同一时间只有一个节点轮询 |
| `serial` 下的 `telegram` 队列 | 发送、编辑和删除消息，包括命令回复与告警 |

`go run . admin:telegram` 仅用于单独调试接收器。调试前先停止托管该机器人的接收进程，避免重复轮询。

## 查询 ID {#lookup}

### 查看本人信息

发送 `/my` 查看自己的 Telegram ID、用户名（如已设置）和机器人 ID。群里发送 `/my` 还会显示群组 ID，话题内会多显示话题 ID。群里有多个机器人时，用 `/my@YourBot` 指定机器人。机器人会在两分钟后删除这条回复。

### 查询个人、群组或频道

私聊发送 `/start`，点击「✈️查飞机号」。选择「查询个人ID」「查询群组ID」或「查询频道ID」，再从 Telegram 列表中选一个对象。查询后，机器人收起键盘、删除提示，保留查到的 ID。

在群里点击「✈️查飞机号」，机器人会显示点击者本人的信息，并提示到私聊中查询其他对象。这条回复也会在两分钟后删除。

## 选择通知群和推送内容 {#groups}

将机器人加入目标群并允许发言。在「系统设置 → Telegram」点击「获取群组」，各通知群共用这份列表。也可以手动输入完整的群 ID（含负号），按回车确认。

| 通知群 | 接收范围 | 可选推送内容 |
| --- | --- | --- |
| [运维通知群](./queue.md#telegram) | 一个或多个群 | 安全审计、定时任务告警、队列告警 |
| [社区通知群](#articles) | 一个群 | 新增长帖 |

在各群下方勾选「推送内容」，点击「保存修改」。要暂停某类推送，取消对应勾选并保存即可，群组选择会保留。即使全部取消勾选，仍可向已保存的群发送测试消息。

在业务代码中调用 `services.TelegramTargets(ctx, "chats", event)`，其中 `event` 可选 `security`、`tasks` 或 `queues`。社区长帖需单独配置通知群。

## 推送社区长帖 {#articles}

将 `APP_URL` 设为论坛的公开地址，例如 `https://tealisle.com`。在「系统设置 → Telegram」选择「社区通知群」，勾选「新增长帖」并保存。在「摄影」版块发布长帖后，群里会收到以下消息。

> 青屿社区 · 摄影<br>
> 海边的第一场冬雨<br>
> **阅读原文 ↗**

「阅读原文 ↗」按钮打开 `/t/{id}`。Simple 在发帖事务提交后调用 Server 的 `telegram.Send`，由 `telegram` 串行队列投递。动态、回复、编辑和重复提交不会触发推送。推送失败不影响已发布的帖子。

### 接入业务推送

Simple 在 `bootstrap/app.go` 的 `admin.New` 回调中声明通知群和可选事件。`adminservices` 是 `github.com/dawnim/laravel-go-server/services` 的导入别名。

```go
a.TelegramGroups = []adminservices.TelegramGroup{{
    Key: "bbs", Label: "社区通知群",
    Events: []adminservices.Choice{{Value: "topic", Label: "新增长帖"}},
}}
```

在业务事务中用 `db.AfterCommit` 注册发送操作。下例沿用 `handlers/topics/write.go` 的导入名 `services`。`TelegramTargets` 按群组键和事件键查询接收群。机器人停用、未选群或未勾选该事件时，结果为空。

```go
return db.AfterCommit(ctx, func(ctx context.Context) error {
    chats, err := services.TelegramTargets(ctx, "bbs", "topic")
    if err != nil || len(chats) == 0 {
        return err
    }
    _, err = telegram.Send(ctx, chats[0], telegram.Message{Text: title})
    return err
})
```

同一群要接收更多类型的消息，在 `Events` 中追加选项，并在相应的业务操作中使用新的事件键。需要独立的接收群时，在 `TelegramGroups` 中追加一组。默认只选一个群。若业务允许多选，声明 `Multiple: true`，发送时遍历 `chats`。

## 添加命令和按钮 {#extend}

下面以青屿社区为例，添加自定义命令 `/report`。发送后，机器人显示「今日新帖」按钮。点击按钮，机器人会在原会话和话题中回复当天的公开新帖数量。

```mermaid
sequenceDiagram
    participant U as Telegram 用户
    participant L as 命令接收器
    participant S as 社区服务
    participant Q as 串行队列
    U->>L: /report
    L->>S: Report
    S->>Q: 提交带按钮的消息
    Q-->>U: 今日新帖
    U->>L: 点击按钮
    L->>S: report:today → Today
    S->>Q: 提交统计结果
    Q-->>U: 今天新增 8 篇公开帖子
```

### 编写处理函数

新建 `services/telegram.go`。示例复用 `models.VisibleTopics()` 过滤隐藏、已删除和版块停用的内容。自定义的 `My` 复用本人信息，只在私聊中追加应用名称。回复送达两分钟后自动删除。

```go
package services

import (
    "context"
    "fmt"
    "html"

    "github.com/dawnim/laravel-go-server/support/telegram"
    "go.laravel.com/config"
    "go.laravel.com/date"

    "app/models"
)

func Report(ctx context.Context, e telegram.Event) error {
    _, err := e.Reply(ctx, telegram.Message{
        Text: "社区日报",
        Keyboard: [][]telegram.Button{{
            {Text: "今日新帖", CallbackData: "report:today"},
        }},
    })
    return err
}

func Today(ctx context.Context, e telegram.Event) error {
    now := date.Now(ctx)
    count, err := models.VisibleTopics().
        WhereGe("created_at", date.StartOfDay(now).Unix()).
        WhereLe("created_at", now.Unix()).
        Count(ctx)
    if err != nil {
        return err
    }
    _, err = e.Reply(ctx, telegram.Message{
        Text: fmt.Sprintf("今天新增 %d 篇公开帖子。", count),
    })
    return err
}

func My(ctx context.Context, e telegram.Event) error {
    text := e.Identity()
    if e.ChatType == "private" {
        text += "\n应用名：" + html.EscapeString(config.From(ctx).App.Name)
    }
    _, err := e.Reply(ctx, telegram.Message{Text: text, ParseMode: "HTML", TTL: 120})
    return err
}
```

### 注册到宿主

在 [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) 导入 `"github.com/dawnim/laravel-go-server/support/telegram"`，在现有 `admin.New(func(a *admin.Admin) { ... })` 中加入以下赋值。命令名省略 `/`，回调名称与按钮的 `CallbackData` 完全一致。

```go
a.Telegram = telegram.Handlers{
    Commands: map[string]telegram.Handler{
        "report": services.Report,
        "my":     services.My,
    },
    Callbacks: map[string]telegram.Handler{
        "report:today": services.Today,
    },
}
```

修改处理函数后，重新编译并重启应用。在私聊中发送 `/report` 并点击「今日新帖」。在社区发一篇公开帖子，再点同一按钮，数字应增加 1。删除 `"my": services.My` 这一行即可恢复内置 `/my`。

## 处理事件 {#events}

每个处理函数都接收 `context.Context` 和 `telegram.Event`，返回 `error`。

| 字段或方法 | 用途 |
| --- | --- |
| `UserID`、`Username` | 操作者的 Telegram ID 和可选用户名。群里点击按钮时，操作者是点击者 |
| `ChatID`、`ChatType`、`ThreadID` | 会话 ID（字符串）、会话类型和话题 ID。私聊类型为 `private` |
| `MessageID` | Telegram 原生消息 ID，和队列返回的本地编号用途不同 |
| `Args` | 命令后去掉首尾空格的参数。例如 `/report week` 的参数为 `week` |
| `BotID`、`BotUsername`、`UpdateID` | 机器人 ID、机器人用户名和本次更新 ID |
| `e.Identity()` | 返回 HTML 格式的身份信息。追加动态文本时用 `html.EscapeString` 转义 |
| `e.Reply(ctx, msg)` | 沿用当前会话和话题，返回本地消息编号和错误。后续[编辑或删除](./queue.md#telegram)使用该编号 |

如需在 `/my` 中显示积分，先让用户绑定社区账号，按已验证的 `UserID` 绑定关系查询本人资料，仅在私聊中显示。用户名可能变更，Telegram ID 与社区用户主键也没有对应关系。处理按钮回调时重新检查点击者权限，尤其是多人可见的群消息。

处理函数返回错误时，`admin:start` 会自动重启接收器，重试未完成的更新。涉及积分或订单变更时，以 `BotID` 和 `UpdateID` 共同标识一次操作，在业务事务中去重。正常的权限拒绝可直接回复原因，回复入队成功后返回 `nil`。

### 选择键盘

| 需求 | 消息字段 |
| --- | --- |
| 在消息下方显示链接或回调按钮 | `Keyboard`。每个按钮使用 `URL` 或 `CallbackData`，二选一 |
| 在输入区显示自定义键盘 | `ReplyKeyboard`，类型为 `[][]telegram.ReplyButton`。私聊中用 `RequestUsers` 选择用户，`RequestChat` 选择群组或频道 |
| 收起输入区键盘 | 发送下一条消息时设 `RemoveKeyboard: true` |

同一条消息只使用一种键盘操作。回复键盘和收起键盘只能在发送时使用。Telegram 的[原生选择按钮](https://core.telegram.org/bots/api#keyboardbutton)会产生分享事件，和 `CallbackData` 按钮的回调不同。自定义业务按钮需要运行处理函数时，使用示例中的 `Keyboard`。
