# Admin handbook

Sign in at `/admin/` with an administrator account. The website and app share forum accounts, which are separate from administrator accounts. This example grants an auditor read-only access to logs and verifies the result.

## Create a read-only audit account

Sign in with administrative privileges and open **System**. You can reuse an existing department and position.

| Page | Action |
| --- | --- |
| Departments | Add Operations with code `operations` and no parent department. |
| Positions | Add Auditor with code `auditor` and enable it. |
| Roles | Create Log Reader with identifier `audit_reader`. Under **More → Menu permissions**, grant **View** for **Sign-ins** and **Activity** only. Leave **Clear** unchecked. |
| Administrators | Enter a username, real name and password. Select Operations, Auditor and Log Reader, then enable and save the account. |

Departments and positions describe organizational assignments. Roles grant access to features. Activity logs can contain other administrators' actions, so restrict access to authorized reviewers. For record scope and field permissions, see [Server integration](./server.md).

### Verify permissions and inspect a change

1. Sign in as the auditor in a separate browser session. Under **Operations**, confirm that both log pages open and neither shows **Delete** or **Clear by date**.
2. In the original admin session, edit the Auditor position's description. Save and note the time.
3. Return to the auditor session. Filter **Sign-ins** by the original administrator's username and sign-in date. Check the result, IP address and device.
4. Filter **Activity** by operator and edit date. Match the resource, record ID and action, then open the entry to compare the values before and after the edit.

Both logs show **Region** next to the IP address. For public addresses, the column shows the country, region and city where available. Hover over the location to see the network provider. Loopback addresses appear as **Localhost** and private addresses as **Private network**. Historical entries also use the current offline database, so locations are approximate.

## Configure file storage

Choose the default disk under **System → Settings → Storage**.

- **Follow system** uses the server's default disk. **Local storage** writes files to the application host.
- For S3, Alibaba Cloud OSS, Tencent Cloud COS, Qiniu or Upyun, enter the bucket, region, endpoint and credentials from your provider's S3-compatible configuration.

Run **Test access** and then select **Save changes**. In **Attachments**, upload a new image, verify its disk and open the preview. Use a new image so deduplication cannot reuse an existing file.

The default disk applies to new files. Keep previous disks readable until the files have been migrated. On multiple hosts, give all nodes that handle attachments access to the same files. See [Attachments and the editor](./media.md).

## Verify email delivery {#mail}

1. Under **System → Settings → Email**, choose SMTP and enter the host, port, credentials and sender address. Select STARTTLS or TLS as required by your provider.
2. Enter a recipient under **Test email** and select **Send**. With edit permission, the test uses the current form values. Select **Save changes** after verification.
3. Under **Operations → Email logs**, filter by recipient and date. Check the submission result, then check the inbox. **Log only** creates a record without delivering mail.

For test permissions and credential storage, see [Security and settings](./security.md#settings).

## Inspect services and cache entries

Under **Operations → Services**, select a node to check CPU, memory, disk, database connections and Redis status. For delayed messages, inspect connection and subscription counts under **Realtime nodes**, then check the broadcast backlog under **Queues**. See [Real-time messaging](./realtime.md) for delivery across nodes.

To verify cache reads and writes, use a temporary Redis key in a test environment.

1. Under **Operations → Cache**, find **Application cache** and choose **Manage entries → Add**. Enter `audit-demo` as the key suffix and `{"enabled":true}` as the value. Choose **Expires in seconds** and enter `300`.
2. Save, select **View / Edit**, change `true` to `false` and choose **Keep current** for expiration. Reopen the entry and check the value and remaining lifetime.
3. Select **Clear** on that row and confirm that the temporary entry is gone.

## Respond to operational alerts

Active super administrators can open an alert from **Notifications** in the top bar. Scheduled task and queue alerts also send a recovery notification when the issue clears.

| Alert | Where to look |
| --- | --- |
| Three consecutive scheduled task failures | Check status codes, duration and errors under **Developer tools → Scheduled tasks → Execution history**. Correct the cause and select **Run now**. |
| Pending jobs with no workers on two consecutive checks, repeated backlog growth or multiple workers on a serial queue | Review workers and their nodes under **Operations → Queues**. |
| A job failed permanently in the last five minutes | Find the job ID in **Failures** and check the logs before [retrying](./queue.md). |
| Unusual sign-ins, permission changes or a large export | Review the related records in [Security audit](./security.md) and document the outcome. |

Queue alerts require [Redis as the default queue connection](./queue.md#redis) and a running scheduler. Checks skip paused queues. Permanent failure alerts also require queue metrics.
