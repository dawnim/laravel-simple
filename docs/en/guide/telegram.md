# Telegram bots

TealIsle includes two commands. Use `/start` to open the menu and `/my` to see your details.

## Enable the bot {#listen}

1. [Start the application](./quickstart.md) with `npm run dev` in development or `./app admin:start` in production.
2. Open **System → Settings → Telegram**, enter the token for a dedicated bot, enable it and save. You can leave all groups empty if you only need ID lookups.
3. Send `/my` to the bot in a private chat. A reply with your Telegram ID and the bot ID confirms that both receiving and sending work.

`admin:start` manages the command listener automatically. Disabling the bot stops the listener. Changing the token reconnects it. Changes to groups or notifications leave the listener running.

On startup, the listener updates the default command menu and keeps existing business commands. It leaves language-specific and chat-specific menus unchanged. If Telegram rejects the menu update, the listener continues polling.

The listener uses [getUpdates](https://core.telegram.org/bots/api#getupdates) to receive commands and button callbacks through long polling. Do not run another poller for the same bot. If the bot has a webhook, TealIsle leaves it intact and only sends messages.

### Check the processes

Run `./app admin:status` and check the role column to distinguish the listener from the outgoing worker.

| Role | Responsibility |
| --- | --- |
| `telegram` | Receives commands and callbacks. In a [multi-host deployment](./operations.md#multiple-hosts), only one node polls at a time. |
| `serial` worker for the `telegram` queue | Sends, edits and deletes messages, including replies and alerts. |

Use `go run . admin:telegram` only to debug the listener in isolation. Stop the managed listener for the bot first to avoid concurrent polling.

## Look up IDs {#lookup}

### Your details

Send `/my` to see your Telegram ID, username (if set) and the bot ID. In a group, `/my` also shows the group ID and, where applicable, the topic ID. Use `/my@YourBot` to address a specific bot. The bot deletes this reply after two minutes.

### Users, groups and channels

Send `/start` in a private chat and tap **✈️查飞机号**. Choose **查询个人ID** (user), **查询群组ID** (group) or **查询频道ID** (channel), then select one item in Telegram. The bot removes the prompt and keyboard and leaves the ID in the chat.

In a group, tapping **✈️查飞机号** shows the details of the person who tapped it and directs them to a private chat for other lookups. This reply also expires after two minutes.

## Choose groups and notifications {#groups}

Add the bot to each group and allow it to post. In **Settings → Telegram**, click **Get groups** once to populate all group selectors. You can also enter a group ID, including the minus sign, and press Enter.

| Setting | Recipients | Available notifications |
| --- | --- | --- |
| [Ops groups](./queue.md#telegram) | One or more groups | Security audit, scheduled task alerts, queue alerts |
| [Community group](#articles) | One group | New articles |

Choose **Notifications** under each selector and click **Save changes**. To pause a notification, clear its checkbox and save. This keeps the selected groups. You can still send a test message to a saved group even when all its notifications are off.

To find the groups subscribed to an event, call `services.TelegramTargets(ctx, "chats", event)`. Use `security`, `tasks` or `queues` for `event`. Configure a community group separately for article announcements.

## Announce new articles {#articles}

Set `APP_URL` to the public forum address, for example `https://tealisle.com`. Under **Settings → Telegram**, select a **Community group**, check **New articles** and save. An article published on the 摄影 board produces this message.

> 青屿社区 · 摄影<br>
> 海边的第一场冬雨<br>
> **阅读原文 ↗**

The button opens the article at `/t/{id}`. After the database transaction commits, Simple calls Server’s `telegram.Send` to enqueue the message on the serial `telegram` queue. Short posts, replies, edits and duplicate submissions do not trigger announcements. The article stays published if delivery fails.

### Register application notifications

Simple declares the group and its events in the `admin.New` callback in `bootstrap/app.go`. It imports `github.com/dawnim/laravel-go-server/services` as `adminservices`.

```go
a.TelegramGroups = []adminservices.TelegramGroup{{
    Key: "bbs", Label: "社区通知群",
    Events: []adminservices.Choice{{Value: "topic", Label: "新增长帖"}},
}}
```

Register a `db.AfterCommit` callback inside the transaction. The handler in `handlers/topics/write.go` imports the same package as `services`. `TelegramTargets` looks up recipients by group key and event key. It returns no recipients if the bot is disabled, the group is empty or the event is unchecked.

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

To add a notification for the same group, append an option to `Events` and use its key in the corresponding handler. For a separate destination, add an entry to `TelegramGroups`. A destination accepts one group by default. Set `Multiple: true` to allow several groups and send to each ID in `chats`.

## Add a command and a button {#extend}

This example adds a custom `/report` command to TealIsle Community. It displays a **New posts today** button. Each tap counts today’s public posts and sends the result to the same chat and topic.

```mermaid
sequenceDiagram
    participant U as Telegram user
    participant L as Listener
    participant S as Community service
    participant Q as Serial queue
    U->>L: /report
    L->>S: Report
    S->>Q: Queue message with button
    Q-->>U: New posts today
    U->>L: Tap button
    L->>S: report:today → Today
    S->>Q: Queue result
    Q-->>U: 8 new public posts today
```

### Write the handlers

Create `services/telegram.go`. The example uses `models.VisibleTopics()` to exclude hidden posts, deleted posts and posts in disabled boards. The custom `My` handler reuses the identity details and appends the application name in private chats. Replies expire two minutes after delivery.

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
        Text: "Daily community report",
        Keyboard: [][]telegram.Button{{
            {Text: "New posts today", CallbackData: "report:today"},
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
        Text: fmt.Sprintf("New public posts today: %d", count),
    })
    return err
}

func My(ctx context.Context, e telegram.Event) error {
    text := e.Identity()
    if e.ChatType == "private" {
        text += "\nApp: " + html.EscapeString(config.From(ctx).App.Name)
    }
    _, err := e.Reply(ctx, telegram.Message{Text: text, ParseMode: "HTML", TTL: 120})
    return err
}
```

### Register the handlers

In [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go), import `"github.com/dawnim/laravel-go-server/support/telegram"`. Add the assignment below inside the existing `admin.New(func(a *admin.Admin) { ... })` callback. Omit the leading slash from command names. Callback keys must match the button’s `CallbackData` exactly.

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

Rebuild and restart the application after changing a handler. Send `/report` in private and tap **New posts today**. Publish a public post, then tap the same button again. The count should increase by one. Remove the `"my": services.My` entry to restore the built-in `/my` handler.

## Handle events {#events}

Each handler takes a `context.Context` and a `telegram.Event` and returns an `error`.

| Field or method | Meaning |
| --- | --- |
| `UserID`, `Username` | The sender’s Telegram ID and optional username. For callbacks, these identify the person who tapped the button |
| `ChatID`, `ChatType`, `ThreadID` | Chat ID as a string, chat type and topic ID. Private chats use `private` |
| `MessageID` | Telegram’s native message ID, separate from the local queue record ID |
| `Args` | Arguments after the command with surrounding whitespace removed. For `/report week` this is `week` |
| `BotID`, `BotUsername`, `UpdateID` | Bot ID, bot username and the ID of this update |
| `e.Identity()` | Identity details in HTML. Escape any text you append with `html.EscapeString` |
| `e.Reply(ctx, msg)` | Queue a reply in the same chat and topic. Returns a local message ID and an error. Use that ID to [edit or delete the reply](./queue.md#telegram) |

To show points in `/my`, require a verified link between the community account and the sender’s `UserID`. Show account details only in private chats. Usernames can change, and Telegram IDs are independent of community account IDs. Authorize the person clicking a button on every callback, especially in groups.

If a handler returns an error, `admin:start` automatically restarts the listener, which retries the unfinished update. For changes to points or orders, use `BotID` and `UpdateID` together to prevent duplicate writes in the business transaction. For an expected permission denial, reply with the reason and return `nil` if the reply was queued.

### Choose a keyboard

| Goal | Message field |
| --- | --- |
| Display links or callback buttons below a message | `Keyboard`. Set either `URL` or `CallbackData` on each button |
| Display a custom keyboard in the input area | `ReplyKeyboard` of type `[][]telegram.ReplyButton`. In private chats use `RequestUsers` for users or `RequestChat` for groups and channels |
| Dismiss the custom keyboard | Send the next message with `RemoveKeyboard: true` |

Choose one keyboard operation per message. Reply keyboards and keyboard removal are available only when sending a message. Telegram’s [native picker buttons](https://core.telegram.org/bots/api#keyboardbutton) send sharing events. Use inline `Keyboard` buttons as shown above to trigger a `CallbackData` handler.
