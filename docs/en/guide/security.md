# Security audits and alerts

**Operations → Security audit** reports unusual sign-ins and sensitive actions by administrators. The rules read admin login and operation logs. They do not cover community accounts signing in on the forum or in the app.

## Investigate an alert

1. Search by account or IP. Open an alert to check when it fired, how many events matched, and which records were involved.
2. For a permission change, follow the linked operation log to identify the operator and compare the role's permissions before and after the change. An alert links to up to 20 source records.
3. Add a note and select **Resolve**. You can ignore false positives. If a case needs further investigation, reopen it and review past notes in **Action history**.

Responders need `admin.alerts.index` and `admin.alerts.resolve`. Grant `admin.alerts.rules` separately to administrators who manage rules, previews, and notification channels.

## How the system counts events

The [scheduler](./queue.md) runs `admin:security` every minute. It examines the current and previous five-minute intervals. Each rule can trigger one alert per subject in each interval. Later matches increase the count.

For example, six failed sign-ins from one IP between 10:00 and 10:04 produce a single alert with six matches. The fifth failure triggers the alert at the default threshold. Counting starts over at 10:05.

| Rule | Default threshold | What counts |
| --- | --- | --- |
| Failed sign-ins per IP | 5 | Attempts from the same IP |
| Failed sign-ins per account | 5 | Attempts for the same account |
| Change of region | 1 | A change between successful sign-ins by the same account. Requires the [offline IP database](./features.md) to identify both regions. |
| Permission changes | 1 | Changes to roles, menus, or role assignments by one operator |
| Settings changes | 1 | Changes to system settings or audit rules by one operator |
| Bulk deletion | 10 records | Records deleted by one operator |
| Bulk export | 1,000 rows | Total rows requested for export by one operator |
| Audit log cleanup | 1 | An operator clears login, operation, or email logs |

## Preview a threshold change

Before lowering the failed sign-in threshold per IP from five to three, compare the two settings against recent logs.

1. Open **Audit rules → Preview**, select the last day, and choose **Run preview**.
2. Under **Triggers**, set the threshold to three. Run the preview again for the same period.
3. Compare the totals and check which additional IPs appear before saving. The preview covers the last hour, day, or seven days and lists the latest 100 matches.

```mermaid
flowchart LR
    A[Login and operation logs] --> B[Audit rules]
    B -->|Preview| C[Review matches]
    B -->|Scheduled scan| D[Threshold met]
    D --> E[Record alert and notify admins]
    E --> F[Investigate and resolve]
```

Previews read retained logs without creating alerts or sending notifications. The default `ADMIN_LOG_RETENTION_DAYS=0` disables automatic cleanup. Set a positive number of days to remove older login, operation, email, and task logs daily at 03:00. Alert history remains available after cleanup, but deleted source records cannot be opened.

## Configure notifications

Active super admins receive inbox notifications and [WebSocket](./realtime.md) updates while online. To notify the on-call team, open **Audit rules → Notifications** and configure one or more channels. Clear a field and save to disable that channel.

| Channel | Configuration |
| --- | --- |
| Email | Enter one recipient. [Verify SMTP delivery](./console.md#mail) first. |
| WeCom | Enter a group bot webhook URL on `qyapi.weixin.qq.com`. |
| Feishu | Enter a custom bot webhook URL on `open.feishu.cn`. If the bot requires a keyword, allow `安全审计`. |

External notifications contain only the number of new alerts and the high-risk count. Sign in to the admin console to inspect accounts, IPs, and actions.

## Test storage and email {#settings}

Opening **System → Settings** requires `admin.settings.index`. Editors can test changes before selecting **Save changes** to apply them. Operators with view and test permissions alone use the saved values.

| Page and permission | Test and expected result |
| --- | --- |
| Storage · `admin.settings.test-storage` | Select a disk and choose **Test access**. The test writes a temporary file, verifies its contents, deletes it, and reports elapsed time. The attachment library stays unchanged. |
| Email · `admin.settings.test-mail` | Enter a recipient, choose **Send**, and check both the email log and the inbox. **Log only** skips delivery. |

Re-enter credentials when changing destinations. The service does not forward stored credentials to a new destination. Migrate any remaining files before replacing a bucket.

::: warning Database access
`admin_settings` stores each group as a JSON object. Cloud credentials, SMTP passwords, custom `secret` fields, and bot URLs are stored in plain text. The settings API and operation logs mask these values. Restrict read access to the database and any exported copies.
:::
