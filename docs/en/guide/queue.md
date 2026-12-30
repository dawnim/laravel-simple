# Queues and schedules

Both `npm run dev` and `./app admin:start` start workers and the scheduler. Jobs use the database by default. You can also [use Redis](#redis).

## Choose a queue

| Queue | Typical jobs | Execution |
| --- | --- | --- |
| `parallel` | [Imports and exports](./transfers.md), scheduled HTTP requests and [web and app push notifications](./mobile.md#push) | Processes jobs concurrently and scales with demand |
| `broadcast` | [Real-time messages](./realtime.md) | Has dedicated workers and shares the process limit with `parallel` |
| `telegram` | [Business messages and alerts](#telegram) | One dedicated serial worker serves all nodes. |
| Custom serial queue | Operations that must run one at a time | One worker per queue, one job per worker at a time |

For example, wallet updates and stock deductions can run concurrently while each operation runs serially within its own queue. Register two queues in the `admin.New` callback in [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go).

```go
a.Queues.Serial = append(a.Queues.Serial, "wallet", "stock")
```

```mermaid
flowchart TD
    A[Wallet updates] --> B[wallet]
    B --> C[One worker · concurrency 1]
    D[Stock deductions] --> E[stock]
    E --> F[One worker · concurrency 1]
```

Send a wallet job with `queue.OnQueue("wallet").Dispatch(ctx, job)`. Jobs on the same queue cannot run simultaneously, but retries can change the order in which they finish. Use transactions and make repeated requests safe so the same job cannot deduct a balance or stock twice.

## Telegram messages and alerts {#telegram}

Configure a dedicated bot under **System → Settings → Telegram**. Once you enable the bot, `admin:start` manages the [command listener](./telegram.md#listen) automatically. The serial `telegram` worker sends command replies, business messages and alerts.

1. Add the bot to the group and allow it to send messages. Enter the token and select **Get groups**. Leave the token blank to use the saved one.
2. Under **Ops groups**, select one or more groups by name or ID and choose the alerts under **Notifications**. Leave **Ops groups** empty if you only want [article announcements](./telegram.md#articles). Enable the bot and select **Save changes**.
3. Click **Send test message**. If you saved multiple groups, choose one first. The panel confirms delivery only after Telegram accepts the message. If the message stays queued, check the `telegram` worker in the serial group under **Operations → Queues**.

Group discovery requires permission to edit settings. While the listener is running, the panel reads the groups it has cached. Before you enable the bot, the panel can read the [first 100 pending updates](https://core.telegram.org/bots/api#getupdates) without acknowledging them. Telegram keeps pending updates for [up to 24 hours](https://core.telegram.org/bots/api#getting-updates).

If a group is missing, send the command shown in the panel (for example, `/start@YourBot`) in that group and try again. If the bot uses a webhook, enter the ID manually and press Enter. **Ops groups** also accepts comma-separated IDs. If another service polls the bot, stop that poller first or use a dedicated bot.

Testing requires the **View** and **Send Telegram test message** permissions. Tests use the same dedicated serial queue as business messages. The token lives in the `telegram` group of `admin_settings`. The settings API and audit log never return the token.

You can enable security audit notifications, scheduled task alerts and queue alerts independently for **Ops groups**. Audit notifications list event types and counts only. A red circle marks high-risk items. The bot edits the original task or queue alert when the issue changes or clears. Alerts about the `telegram` queue itself go only to the admin inbox.

Set both `QUEUE_CONNECTION` and `CACHE_STORE` to `database` or `redis`. Reserve the `telegram` queue name for the bot. In a [multi-host deployment](./operations.md#multiple-hosts), share the database, queue, cache and cache prefix and run the `serial` role on one host.

### Send messages from your application

For example, send a message when a report starts and save the returned local ID with the report job. When the report is ready, use that ID to update the original message and schedule deletion in ten minutes. Save this example as `services/report.go` and pass the request or job context to each function.

```go
package services

import (
    "context"
    "time"

    "github.com/dawnim/laravel-go-server/support/telegram"
)

func ReportStarted(ctx context.Context, chatID string) (int64, error) {
    return telegram.Send(ctx, chatID, telegram.Message{Text: "Generating report"})
}

func ReportReady(ctx context.Context, id int64, link string) error {
    err := telegram.Edit(ctx, id, telegram.Message{
        Text: "Report ready",
        Keyboard: [][]telegram.Button{{{Text: "View report", URL: link}}},
    })
    if err != nil {
        return err
    }
    return telegram.DeleteAfter(ctx, id, 10*time.Minute)
}
```

- A successful `Send` means the message is queued. To get Telegram's native ID, query `model.Find[models.AdminTelegramMessage](ctx, id)` and read `MessageID` after delivery. Use the native ID for `ReplyTo` and a topic ID for `ThreadID`.
- Set one of `Photo`, `Video` or `Document` to a public URL or a Telegram `file_id`. `Text` becomes the caption. `Edit` keeps the media and replaces the text or caption and the entire keyboard. Omitting `Keyboard` removes all buttons. The listener matches `CallbackData` to a [registered callback](./telegram.md#extend).
- Set `TTL: 120` in `telegram.Message` to delete it two minutes after Telegram accepts it. Time in the queue does not count. The default is to keep the message.
- `Delete(ctx, id)` queues deletion immediately. The `DeleteAfter` timer starts when you call it. Edits before delivery are combined. If deletion runs before the message goes out, the worker cancels the send.

Sends, edits and deletions share a budget of 25 requests per second per bot. Requests to the same private chat are spaced at least one second apart. Groups and chats addressed by `@` require three seconds. On HTTP 429, the worker respects Telegram's `retry_after` and can process other chats in the meantime.

## Count active boards daily

Define the job in `jobs/board_report.go`. The worker writes the number of active boards to its log.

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

Append `BoardReport{}` to `jobs.All` in [jobs/jobs.go](https://github.com/dawnim/laravel-simple/blob/main/jobs/jobs.go), keeping `SendPush{}` registered. In [commands/schedule.go](https://github.com/dawnim/laravel-simple/blob/main/commands/schedule.go), import `"app/jobs"` and `"go.laravel.com/queue"` and add the following call to `Schedule`. If you renamed the module, replace `app` with the module path from `go.mod`.

```go
s.Call("boards:report", func(ctx context.Context) error {
    _, err := queue.Dispatch(ctx, jobs.BoardReport{})
    return err
}).Daily().OnOneRunner()
```

The job runs at midnight UTC. Restart the application and check the next run of `boards:report` under **Developer tools → Scheduled tasks**. To test locally, temporarily replace `Daily()` with `EveryMinute()`. Look for `Active boards` and the count in the worker log, then restore the daily schedule.

## Schedule HTTP requests {#availability}

Tasks registered in code appear as read-only entries. To check a URL or submit JSON on a schedule, create a task under **Developer tools → Scheduled tasks**.

| Type | Request | Success condition |
| --- | --- | --- |
| Uptime check | GET | Any HTTP response outside the 5xx range |
| GET | Query parameters | 2xx |
| POST | JSON request body | 2xx |

For a health check, enter `https://tealisle.com/up`, choose a time zone and set the cron expression to `*/5 * * * *`. Enable and save the task. Choose **Run now** and check the response status and duration in the execution history. Use GET if a `404` should count as a failure. All three types treat timeouts and DNS or certificate errors as failures. None follows redirects.

Tasks can only reach public addresses. When `ADMIN_TASK_HOSTS` is set, include the destination hostname in that list. The timeout is 1–30 seconds, with up to two retries. For POST requests that modify data, check how the destination handles duplicate requests.

### What if the previous run is still pending?

The **Overlap** setting applies per task ID. Scheduled runs, manual runs and retries from the dashboard follow the same rule.

| Mode | On the next trigger | Example |
| --- | --- | --- |
| Skip (default) | If a run is waiting or running, mark the new run as skipped without making a request. | Health checks where only the latest result matters |
| Queue | Run in trigger order. Start the next request after the previous one succeeds or fails. | Ordered data synchronization |
| Parallel | Start as soon as a worker is available, even if another run is active. | Independent requests |

All three modes use the `parallel` queue. While task A waits its turn, a free worker can handle task B. No dedicated process is required per task. The run history refreshes automatically while runs are waiting or in progress. Runs waiting longer than 24 hours are marked as failed. Skips do not affect the consecutive failure count.

## Configure Redis {#redis}

To enable [queue alerts](./console.md) or run workers across hosts, set the queue, broadcast queue, and cache in `.env`. This example uses a local Redis server.

```dotenv
REDIS_URL=redis://127.0.0.1:6379
CACHE_STORE=redis
CACHE_PREFIX=tealisle_prod_
QUEUE_CONNECTION=redis
REDIS_QUEUE=parallel
BROADCAST_QUEUE_CONNECTION=redis
BROADCAST_QUEUE=broadcast
```

For a cluster, use the same Redis server and cache prefix on all nodes. Before switching an existing deployment, pause new submissions and let workers finish jobs on the old connection. Changing the connection does not move pending jobs. Restart services and [check an asynchronous export](./transfers.md) and [direct message](./realtime.md).

## Tune concurrency {#scaling}

| Setting | Non-production | Production |
| --- | --- | --- |
| Concurrent jobs per worker `ADMIN_QUEUE_CONCURRENCY` | 2 | 4 |
| Total process limit for the parallel group `ADMIN_QUEUE_MAX_PROCESSES` | 3 | 4 |

Each of the two default parallel queues keeps one worker running. With the production limit of four, the manager can allocate two more as needed. Serial workers have a separate allocation.

The [process manager](https://github.com/dawnim/laravel-go-server/blob/main/commands/scale.go) samples queues every five seconds. If two successive samples show pending work and the total of pending and reserved jobs exceeds online capacity, the manager adds one worker up to the limit. After 60 seconds with no pending jobs, an extra worker finishes its current work and exits if the remaining workers can handle the load.

For [multiple hosts](./operations.md#multiple-hosts), run one scaling manager and one scheduler. With Redis queues, you can add fixed workers on other hosts.

```sh
./app queue:work --queue=parallel --concurrency=4 redis
```

## Inspect queues and failed jobs

Under **Operations → Queues**, select **Serial**, **Parallel** or **Broadcast** to filter the list. Select the same group again to clear the filter. For a growing backlog, check for an active consumer on that queue before reviewing scaling decisions, the process cap and job duration.

**No serial queues configured** means the application has no dedicated serial queues. If a registered queue shows `0 / 1` online, check its worker process.

Use the job ID in **Failures** to find the logs. After correcting the cause, choose **Retry** to return the job to its queue. **Delete** removes the failure record only. Retry [imports and exports](./transfers.md) from the relevant application page to recheck the file and permissions.
