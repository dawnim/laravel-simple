# Real-time messaging

The website, PWA, iOS and Android apps, WeChat Mini Program and admin panel share a Reverb gateway. For a direct message, the sender writes the message over HTTP. The recipient gets a WebSocket event and requests the conversation through the authenticated API. Messages remain in the database so clients can catch up after a disconnect.

```mermaid
sequenceDiagram
    participant A as Sender
    participant API as Go application
    participant Q as Broadcast queue
    participant WS as Gateway
    participant B as Recipient
    B->>WS: Open a WebSocket connection
    WS-->>B: Return socket_id
    B->>API: Send login token, socket_id and channel name
    API-->>B: Return subscription signature
    B->>WS: Subscribe to personal channel
    A->>API: Send a direct message
    API->>Q: Save message and queue event
    Q->>WS: Publish over private network
    WS-->>B: Signal conversation change
    B->>API: Request unread counts and messages
    API-->>B: Return messages visible to this account
```

## Verify the connection

1. Start the local services using the [quick start](./quickstart.md). The default database queue supports a single gateway without Redis. Check the gateway with `curl -fsS http://127.0.0.1:8080/up`.
2. Sign in to two forum accounts in separate browser sessions. In the Network panel, look for a `101` handshake on `/app/{key}` and a `200` response from `/api/broadcasting/auth`.
3. Open the other account's profile and send a direct message. Its unread count should change immediately. Open the conversation and verify the message. Repeat with the mobile app and [WeChat Mini Program](./mobile.md#wechat) in the foreground.
4. Send another message from the website while the Mini Program is in the background. Return to the Mini Program and check that it reconnects, subscribes to the personal channel and refreshes the unread count.

Queue workers deliver [push notifications](./mobile.md#push) separately through Web Push for the website and PWA, or GoRush for native apps. WeChat receives live updates in the foreground.

## Gateway addresses {#gateway}

The [single-host example](./operations.md#site) serves HTTPS and WSS on one domain. Configure the listener, internal publisher and client addresses separately.

| Component | Settings | Example |
| --- | --- | --- |
| Gateway process | `REVERB_SERVER_HOST`, `REVERB_SERVER_PORT` | `127.0.0.1:8080` |
| Broadcast worker | `REVERB_SCHEME`, `REVERB_HOST`, `REVERB_PORT` | Publish through `http://127.0.0.1:8080/apps/` |
| Website, admin panel and PWA | `REVERB_PUBLIC_URL` | `https://tealisle.com` connects to `wss://tealisle.com/app/{key}` |
| Capacitor | `VITE_REVERB_URL`, `VITE_REVERB_APP_KEY` | `https://tealisle.com` and the server’s `REVERB_APP_KEY` |
| Taro for WeChat | `TARO_APP_REVERB_URL`, `TARO_APP_REVERB_APP_KEY` | `wss://tealisle.com` and the server’s `REVERB_APP_KEY` |

The server embeds the public key and gateway URL in rendered pages. If `REVERB_PUBLIC_URL` is unset, the browser inherits the internal publishing address. Specify the public URL in production. Rebuild the apps and Mini Program after changing either value. Each client appends `/app/{key}` to the address.

The gateway checks the connection origin separately. To accept the website and both production WebViews, use the following setting.

```dotenv
REVERB_APP_ALLOWED_ORIGINS=tealisle.com,capacitor://localhost,https://localhost
```

Adjust the list to match the actual `Origin` of additional domains or debug builds. Keep `REVERB_APP_SECRET` on the server for signing. Never include it in a page or app bundle.

## Authorize channels {#channels}

Community clients request signatures with `POST /api/broadcasting/auth`. The admin panel uses `POST /admin/broadcasting/auth`. The table lists channel names as registered on the server.

| Channel | Subscribers | Events |
| --- | --- | --- |
| `admin.{id}` | The matching administrator | Admin chat, notifications and export status |
| `user.{unique_id}` | The matching forum user | Direct messages, interactions and read receipts |
| `bbs.community` | Signed-in forum users | Board, topic and Chat Plaza availability changes |
| `bbs.lobby` | Signed-in users while Chat Plaza is open | Chat Plaza updates |

The website, PWA and native apps subscribe through [Laravel Echo](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts). The Mini Program connects with [Taro.connectSocket](https://github.com/dawnim/laravel-simple/blob/main/mini/src/realtime.ts). In network traces, look for the personal channel with its `presence-` prefix, such as `presence-user.8203701`. Once subscribed, the client joins `private-bbs.community`. It joins `private-bbs.lobby` when the user enters Chat Plaza while it is open.

The [channel routes](https://github.com/dawnim/laravel-simple/blob/main/routes/channels.go) check the account and sign the subscription. The [application bootstrap](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) uses `a.UserSession` to validate forum sessions and `a.PrivateChannel` to restrict which private channels a personal connection can join. Update both authorization points when adding a private channel.

[Chat Plaza’s online list](./forum.md#lobby) uses personal channels. `GET /api/bbs/lobby/online?page=1` looks up channels with the `presence-user.` prefix and returns a count and up to 30 profiles per page. A single gateway queries Reverb directly. With multiple gateways, Redis merges the sets of connected accounts. Multiple tabs count once, and admin accounts use separate channels.

### Change a board icon

The [board handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/boards.go) calls the following code after saving.

```go
return actions.Changed(ctx, "bbs.boards.changed", b.ID)
```

The [event definition](https://github.com/dawnim/laravel-simple/blob/main/events/forum.go) sends the change to `bbs.community`. The [client subscription](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts) receives `.bbs.boards.changed` and increments `boardVersion` to refresh the board list.

## Run multiple gateways {#scaling}

```mermaid
flowchart TD
    A[Broadcast queue] --> B[Internal gateway endpoint]
    B --> C[Redis Pub/Sub]
    C --> D[Gateway A]
    C --> E[Gateway B]
    D --> F[Browser and PWA]
    E --> G[Mobile app]
    E --> H[WeChat Mini Program]
```

1. [Assign service roles](./operations.md#multiple-hosts). Give each gateway a distinct `ADMIN_NODE_ID` and a reachable private address.
2. Share the Reverb credentials and Redis instance across gateways. Set `REVERB_SCALING_ENABLED=true` and use the same `REVERB_SCALING_CHANNEL` within each environment, for example `forum:production:reverb`. Use a separate channel for testing.
3. Start each gateway with `./app admin:start --only=ws`. Add it to the load balancer after its internal `/up` check passes. Point `REVERB_HOST` on broadcast workers to the internal endpoint.
4. Check connection and subscription counts under **Operations → Services → Realtime nodes**. Connect two accounts to different gateways and exchange direct messages.

## Diagnose delayed messages

| Symptom | Check first |
| --- | --- |
| The handshake does not return `101` | Check the public URL and TLS certificate. Confirm that the proxy preserves `/app/{key}` and the upgrade headers. |
| Only the mobile app fails | Check the URL and public key in the package and the WebView origin. For authorization failures, check API cross-origin settings and the login token. |
| The Mini Program loads topics but misses events | Check the allowed `socket` domain in WeChat, the WSS address and the public key. Inspect the authorization response for the personal channel. |
| Messages appear every few seconds | The forum attempts to sync every 12 seconds when disconnected. Check whether the personal subscription succeeded. |
| No connected clients receive events | Check the [broadcast queue](./queue.md) and verify that workers can reach the private publishing endpoint. |
| Delivery fails only across gateways | Compare Redis connections, scaling settings and channel names. |
