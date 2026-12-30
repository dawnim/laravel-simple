# 队列与定时任务

开发时使用 `npm run dev`，部署后运行 `./app admin:start`。两种方式都会启动工作进程和调度器。任务默认写入数据库，也可以[使用 Redis](#redis)。

## 按业务选择队列

| 队列 | 典型任务 | 运行方式 |
| --- | --- | --- |
| `parallel` | [导入导出](./transfers.md)、定时 HTTP 请求、[网页和 App 推送](./mobile.md#push) | 可并发处理，按积压增加进程 |
| `broadcast` | [实时消息](./realtime.md) | 独立消费，与 `parallel` 共享并发组的进程上限 |
| `telegram` | [业务消息与系统告警](#telegram) | 单独的串行队列，所有节点共用一个消费者 |
| 自定义串行队列 | 同一类操作必须逐项执行 | 每条队列一个进程，每次处理一个任务 |

例如，钱包变更与库存扣减可以同时执行，但同类任务需要依次处理。在 [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) 的 `admin.New` 回调中注册两条串行队列。

```go
a.Queues.Serial = append(a.Queues.Serial, "wallet", "stock")
```

```mermaid
flowchart TD
    A[钱包任务] --> B[wallet]
    B --> C[单进程 · 并发 1]
    D[库存任务] --> E[stock]
    E --> F[单进程 · 并发 1]
```

投递钱包任务时用 `queue.OnQueue("wallet").Dispatch(ctx, job)`。每条队列内的任务互斥，失败重试仍可能改变完成顺序。涉及余额或库存时，业务代码应使用事务，并保证重复处理同一请求只记账一次。

## Telegram 消息与告警 {#telegram}

在「系统管理 → 系统设置 → Telegram」配置专用机器人。启用后，`admin:start` 自动管理[命令接收器](./telegram.md#listen)。命令回复、业务消息和告警都由 `telegram` 串行队列发送。

1. 将机器人加入目标群，确认它可以发言。填写 Token，点击「获取群组」。已配置过的机器人可以留空 Token，直接获取。
2. 在「运维通知群」按群名或 ID 选择一个或多个群，在「推送内容」勾选需要的告警。只推送[社区长帖](./telegram.md#articles)时，运维通知群可以留空。开启「启用机器人」，点击「保存修改」。
3. 点击「发送测试消息」。已保存多个群时，先选择一个测试群。只有 Telegram 确认成功后才显示「测试消息已发送」。若消息持续排队，请到「运维管理 → 队列监控」检查串行组的 `telegram` 消费者。

获取群组需要系统设置的修改权限。接收器运行时，后台从缓存读取它发现的群组。首次启用前，后台可读取 Telegram [最早的 100 条待处理更新](https://core.telegram.org/bots/api#getupdates)，不会确认或清除这些更新。Telegram [最多保留 24 小时的更新](https://core.telegram.org/bots/api#getting-updates)。

找不到群时，在群里发送页面提示的命令（例如 `/start@YourBot`），再点「获取群组」。机器人已绑定 Webhook 时，请手动输入群 ID 后按回车。「运维通知群」支持粘贴用逗号分隔的多个 ID。若其他服务正在轮询该机器人，请先停止外部轮询或换用专用机器人。

测试需要「查看」和「发送 Telegram 测试消息」权限。测试消息和业务消息共用独立的串行队列。机器人令牌保存在 `admin_settings` 的 `telegram` 分组，设置接口和操作日志均不返回原值。

「运维通知群」可分别勾选安全审计、定时任务告警和队列告警。审计通知只列出变更或事件类型和条数，例如「系统配置变更 1 条」。红点标记高风险项。定时任务或队列故障发生变化、恢复时，机器人更新原消息。`telegram` 队列自身的故障只发站内通知。

`QUEUE_CONNECTION` 和 `CACHE_STORE` 分别选用 `database` 或 `redis`。默认队列和广播队列请使用 `telegram` 以外的名称。[多机部署](./operations.md#multiple-hosts)时共享数据库、队列、缓存及缓存前缀，只在一个节点启动 `serial`。

### 从业务代码发送消息

例如，报表开始生成时发送一条消息，将返回的本地编号随报表任务保存。报表生成后，凭此编号更新原消息，并安排十分钟后删除。将示例放入 `services/report.go`，调用时传入请求或队列任务的上下文。

```go
package services

import (
    "context"
    "time"

    "github.com/dawnim/laravel-go-server/support/telegram"
)

func ReportStarted(ctx context.Context, chatID string) (int64, error) {
    return telegram.Send(ctx, chatID, telegram.Message{Text: "正在生成报表"})
}

func ReportReady(ctx context.Context, id int64, link string) error {
    err := telegram.Edit(ctx, id, telegram.Message{
        Text: "报表已生成",
        Keyboard: [][]telegram.Button{{{Text: "查看报表", URL: link}}},
    })
    if err != nil {
        return err
    }
    return telegram.DeleteAfter(ctx, id, 10*time.Minute)
}
```

- `Send` 成功表示消息已入队。需要 Telegram 原生编号时，用 `model.Find[models.AdminTelegramMessage](ctx, id)` 查询，送达后读取 `MessageID`。`ReplyTo` 使用原生编号，`ThreadID` 指定话题。
- `Photo`、`Video`、`Document` 三选一，填可访问的网址或 `file_id`。`Text` 用作媒体说明。`Edit` 保留原媒体，替换正文或说明及整组按钮，省略 `Keyboard` 会清除按钮。点击带有 `CallbackData` 的按钮时，接收器按[回调名称](./telegram.md#extend)选择处理函数。
- 发送时设置 `telegram.Message{Text: text, TTL: 120}`，机器人会在 Telegram 确认送达两分钟后删除消息。排队时间不计入，默认不自动删除。
- `Delete(ctx, id)` 立即提交删除请求。`DeleteAfter` 从调用时开始计时。发送前的多次编辑会合并，删除任务执行时若消息尚未发出，则取消发送。

发送、编辑、删除共用限额。机器人每秒最多请求 25 次，同一私聊间隔至少 1 秒，群组或以 `@` 指定的会话间隔至少 3 秒。遇到 HTTP 429 时，队列按 Telegram 返回的 `retry_after` 等待，其他会话仍可继续处理。

## 每日统计启用的版块

在 `jobs/board_report.go` 定义统计任务。任务完成后，工作进程将版块数量写入日志。

```go
package jobs

import (
    "context"
    "log/slog"

    "go.laravel.com/db"
)

type BoardReport struct{}

func (BoardReport) Handle(ctx context.Context) error {
    n, err := db.Table("bbs_boards").WhereEq("status", 1).Count(ctx)
    if err != nil {
        return err
    }
    slog.InfoContext(ctx, "Active boards", "count", n)
    return nil
}
```

在 [jobs/jobs.go](https://github.com/dawnim/laravel-simple/blob/main/jobs/jobs.go) 的 `jobs.All` 中追加 `BoardReport{}`，保留已注册的 `SendPush{}`。在 [commands/schedule.go](https://github.com/dawnim/laravel-simple/blob/main/commands/schedule.go) 导入 `"app/jobs"` 和 `"go.laravel.com/queue"`，将以下代码添加到 `Schedule`。改过模块名时，用 `go.mod` 中的模块路径替换 `app`。

```go
s.Call("boards:report", func(ctx context.Context) error {
    _, err := queue.Dispatch(ctx, jobs.BoardReport{})
    return err
}).Daily().OnOneRunner()
```

默认每天 UTC 00:00 执行。重启应用后，在「开发工具 → 定时任务」查看 `boards:report` 的下次执行时间。开发时可以暂时将 `Daily()` 改为 `EveryMinute()`，在工作进程的日志中确认 `Active boards` 和版块数量，再恢复为每天执行。

## 在后台配置 HTTP 任务 {#availability}

代码中注册的任务在后台只读。需要定时访问网址或提交 JSON 时，可直接在「开发工具 → 定时任务」新增任务。

| 类型 | 请求 | 成功条件 |
| --- | --- | --- |
| 可用性监控 | GET | 收到 HTTP 响应且状态码不属于 5xx |
| GET | 参数放入查询字符串 | 2xx |
| POST | 参数作为 JSON 请求体 | 2xx |

以主站健康检查为例，地址填 `https://tealisle.com/up`，选择时区并将 Cron 表达式设为 `*/5 * * * *`。启用后保存，选择「立即执行」，在「执行记录」查看状态码和耗时。如果希望 `404` 也触发失败，请使用 GET。三种任务都将超时、DNS 和证书错误记为失败，均不跟随重定向。

任务只能访问公网地址。设置了 `ADMIN_TASK_HOSTS` 时，目标域名还须在允许列表内。超时可设为 1 至 30 秒，失败后最多重试 2 次。对会修改数据的 POST 请求，先确认重复执行的影响。

### 上一次还没结束，下一次怎么办？

「重叠处理」按任务 ID 生效。定时触发、立即执行和后台重试都遵循同一规则。

| 模式 | 再次触发时 | 适用场景 |
| --- | --- | --- |
| 跳过（默认） | 上一次还在等待或执行时，记为「已跳过」，不再发请求 | 定时探活，只关心最新状态 |
| 排队 | 按触发顺序逐个执行，上一轮成功或失败后再开始下一轮 | 按顺序同步数据 |
| 并行 | 有空闲消费者即可开始，允许同一任务同时执行多次 | 各次请求相互独立 |

这些任务共用 `parallel` 队列。任务 A 排队时，任务 B 可以由其他空闲消费者执行，无需为每个任务启动专用进程。「执行记录」会自动刷新等待中和执行中的任务。等待超过 24 小时会记为失败。跳过不计入连续失败次数。

## 使用 Redis {#redis}

需要[队列告警](./console.md)或在多台机器上运行工作进程时，在 `.env` 中同时配置业务队列、广播队列和缓存。以下示例使用本机 Redis。

```dotenv
REDIS_URL=redis://127.0.0.1:6379
CACHE_STORE=redis
CACHE_PREFIX=tealisle_prod_
QUEUE_CONNECTION=redis
REDIS_QUEUE=parallel
BROADCAST_QUEUE_CONNECTION=redis
BROADCAST_QUEUE=broadcast
```

多机部署时，各节点使用同一 Redis 服务和缓存前缀。已有站点切换连接前，先暂停提交新任务，等待旧队列处理完毕。修改连接不会迁移待执行的任务。重启服务后，可分别测试一次[异步导出](./transfers.md)和[私信收发](./realtime.md)。

## 调整并发 {#scaling}

| 设置 | 非生产环境 | 生产环境 |
| --- | --- | --- |
| 每个进程可同时处理的任务数 `ADMIN_QUEUE_CONCURRENCY` | 2 | 4 |
| 并发组进程总数上限 `ADMIN_QUEUE_MAX_PROCESSES` | 3 | 4 |

默认两个并行队列各保留一个进程。生产环境上限为 4 时，另外两个进程可按需分配。串行进程单独计算。

[进程管理器](https://github.com/dawnim/laravel-go-server/blob/main/commands/scale.go)每 5 秒检查队列。连续两次有任务等待，且等待与执行中的任务总数超过在线处理能力时，管理器在上限内增加一个进程。连续 60 秒没有积压，且其余进程有能力接手时，一个额外进程将在完成当前任务后退出。

[多机部署](./operations.md#multiple-hosts)只运行一个伸缩管理器和一个调度器。使用 Redis 队列时，可在其他机器上运行固定数量的工作进程。

```sh
./app queue:work --queue=parallel --concurrency=4 redis
```

## 查看队列和失败记录

在「运维管理 → 队列监控」点击「串行」「并行」或「广播」筛选队列，再次点击可取消筛选。任务持续积压时，先确认对应队列有在线消费者，再检查伸缩记录、进程上限和单个任务耗时。

「未配置串行队列」表示应用没有注册专用串行队列。已注册的队列显示 `0 / 1` 在线时，才需要检查串行工作进程。

在「失败记录」按任务 ID 查日志。修复原因后选择「重试」将任务送回原队列。「删除」仅删除失败记录。[导入导出任务](./transfers.md)从对应的业务页面重试，以便重新检查文件和权限。
