# Deployment and maintenance

One domain can serve the forum, admin panel, API and WebSocket connections. The mobile site and PWA ship with the website. The iOS app, Android app and WeChat Mini Program have separate releases and share the same API, files and gateway.

## Plan domains and ports

The example uses two sites on one host. If you only need the application, the first site is enough.

| Public address | Service | Local address or directory |
| --- | --- | --- |
| `https://tealisle.com/` | Forum, PWA, `/admin/`, `/api/` and attachments | `127.0.0.1:8000` |
| `wss://tealisle.com/app/{key}` | Live connections from browsers, apps and WeChat | `127.0.0.1:8080` |
| `https://docs.tealisle.com/` | Optional documentation site | `public/docs/` |

```mermaid
flowchart TD
    A[Browser and PWA] --> B[Main site · HTTPS]
    C[iOS and Android] --> B
    I[WeChat Mini Program] --> B
    B -->|Pages, API and files| D[Go app · 8000]
    B -->|/app/| E[WebSocket gateway · 8080]
    D --> F[Broadcast queue]
    F -->|Internal /apps/| E
    G[Documentation site] --> H[VitePress static files]
```

Build the [documentation](./docs.md#domain) locally or in CI. From the full repository root, run `npm ci`, `npm --prefix docs ci` and `npm --prefix docs run build`. Point the documentation domain at `public/docs/`. Port `5173` is for local development only.

## Build and install

These steps run the Go binary directly. For containers, see [Docker deployment](#docker).

Before the first deployment of the admin-only template or after editing a table creation migration, run `go run . admin:schema snapshot` in development with the same database engine as production. This generates the [schema snapshot](./data.md). Then build for the target operating system and architecture.

```sh
npm ci
npm run types:check
npm run build
go build -o app .
```

For pnpm projects, replace the first three lines with `pnpm install --frozen-lockfile`, `pnpm run types:check` and `pnpm run build`.

Copy `app`, `public/` and `.env.example` to the application directory on the server. Exclude `public/hot`. The installer needs write access to the application directory and `storage/`. For a new deployment with no `.env` yet, choose one command.

```sh
# SQLite
./app admin:install --skip-frontend

# MariaDB. Enter the connection URL for an empty database when prompted.
./app admin:install --skip-frontend --database=mariadb
```

The installer generates `.env`, the application key and Reverb credentials, then runs migrations and seeds the database. Save the initial admin password. When upgrading, retain `.env` and `storage/`, including the `APP_KEY` used to map user IDs.

To display where posts were published, run these commands as the service user on each HTTP node. Nodes that share the same storage directory only need one download.

```sh
./app admin:geoip update
./app admin:geoip status
./app admin:geoip lookup 223.5.5.5
```

Check that every database reports `ready: true` and the lookup returns a location. Startup does not download missing databases. Set `GEOIP_AUTO_UPDATE=true` to refresh them daily at 03:30. Existing posts keep their original location.

## Configure the main site {#site}

Edit the server's `.env` before starting the application. This example assumes Nginx runs on the same host as the Go binary and receives HTTPS requests directly.

```dotenv
APP_ENV=production
APP_DEBUG=false
APP_URL=https://tealisle.com
SERVER_HOST=127.0.0.1
SERVER_PORT=8000
TRUSTED_PROXIES=127.0.0.1

BROADCAST_CONNECTION=reverb
REVERB_SERVER_HOST=127.0.0.1
REVERB_SERVER_PORT=8080
REVERB_HOST=127.0.0.1
REVERB_PORT=8080
REVERB_SCHEME=http
REVERB_PUBLIC_URL=https://tealisle.com
REVERB_APP_ALLOWED_ORIGINS=tealisle.com,capacitor://localhost,https://localhost
```

- `SERVER_PORT` and `REVERB_SERVER_PORT` set the HTTP and WebSocket listening ports. On a single host, use the same port for `REVERB_PORT` and `REVERB_SERVER_PORT` so workers can publish to the gateway.
- `APP_URL` and `REVERB_PUBLIC_URL` are public addresses. Use `https://` for the gateway URL. Clients connect over WSS. If only the internal ports change, update the proxy and restart the services.
- Keep the generated Reverb credentials. Clients need only the public `REVERB_APP_KEY` and public addresses. Keep `REVERB_APP_SECRET` on the server.

| Client | Site address | Gateway |
| --- | --- | --- |
| [Capacitor](./mobile.md#production) | `VITE_SITE_URL=https://tealisle.com` | `VITE_REVERB_URL=https://tealisle.com` |
| [WeChat Mini Program](./mobile.md#wechat) | `TARO_APP_SITE_URL=https://tealisle.com` | `TARO_APP_REVERB_URL=wss://tealisle.com` |

Replace the TealIsle domains with your own. Both clients read these settings at build time. Register the HTTPS and WSS domains in the WeChat console as well. After a domain change, rebuild and publish each affected client.

### Nginx reverse proxy

Place these rules inside the main site's HTTPS `server` block. Keep the original request path. Only `/app/` needs a [WebSocket upgrade](https://nginx.org/en/docs/http/websocket.html). Block public access to `/apps/`, which the backend uses to publish events.

```nginx
location ^~ /apps/ {
    return 404;
}

location ^~ /app/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 120s;
}

location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_set_header X-Forwarded-For $remote_addr;
    client_max_body_size 40m;
}
```

Let Go render routes such as `/t/{id}`. A catch-all rewrite to `index.html` would bypass server rendering. If a load balancer or CDN precedes Nginx, configure trusted proxies and client IP forwarding for that chain. Allow room for both file content and form fields in the proxy upload limit.

## Start and verify

```sh
./app admin:schema check --strict
./app admin:start
```

`admin:start` runs in the foreground and manages HTTP, WebSocket, queue and scheduler processes. It automatically starts the command listener when you enable the [Telegram bot](./telegram.md#listen).

When using systemd, enable only one unit from `deploy/` per instance. Both units run `admin:start` and would compete for the same ports.

| Deployment | Unit | Command |
| --- | --- | --- |
| Run a compiled binary | [`laravel-app.service`](https://github.com/dawnim/laravel-simple/blob/main/deploy/laravel-app.service), also included in CLI templates | `./app admin:start` |
| [Run from source](#source) using the full repository | [`tealisle.service`](https://github.com/dawnim/laravel-simple/blob/main/deploy/tealisle.service) | `go run . admin:start` |

Adjust the service account and paths in the unit file. After startup, run these checks from a separate terminal in the same directory and environment.

```sh
./app admin:status --wait=30s --json
curl -fsS http://127.0.0.1:8000/up
curl -fsS http://127.0.0.1:8080/up
curl -fsS https://tealisle.com/up
```

1. Check that `ready` is `true` and both local health checks succeed. The public `/up` endpoint checks only the HTTP application.
2. Verify sign-in at `/admin/`. In a signed-out browser, open a public topic and check the [initial HTML](./frontend.md#first-paint) for the post body. Open the same URL on a phone and check attachments.
3. Exchange direct messages between two accounts on the website and each target client. Keep the app or Mini Program in the foreground and verify that unread counts update immediately. See [channel authorization](./realtime.md#channels) to troubleshoot subscriptions.

If migrations are pending, run `./app migrate --force` on one node, then `./app admin:schema check --strict`. Review any remaining [schema differences](./data.md) before restarting the nodes. Set `APP_VERSION` to identify the release in the process report.

### Migrating community points from v1.1.1 {#points-upgrade}

In v1.1.1, `users.balance` and `bills` tracked community points. v1.1.2 updates the original table definitions. New installations need no transfer. On existing sites, `migrate` skips completed migrations. Synchronize the schema and move [existing points](./forum.md#accounts) separately. `deploy.sh` skips both steps.

Pause writes on every node, back up the database and reconcile each member’s points with their history. Resolve any monetary entries, unknown types or discrepancies first. Check the changes on one node using the new executable.

```sh
./app admin:schema check --tables=users,bills,score_bills --json
```

Expect only the new `users.score` column, the `score_bills` table and updated balance comments. Some databases classify comment changes as `destructive`. Confirm that no statement drops data or changes column types before running the following commands. Omit `--prune` if all changes are additive.

```sh
./app admin:schema sync --tables=users,bills,score_bills --force --prune
./app admin:schema check --strict
```

Transfer the data **once**, before the new version starts accepting writes.

1. Confirm that all scores are zero and `score_bills` is empty. In one transaction, copy `bills` into `score_bills` by column name. Preserve the original IDs, users, request IDs, amounts and timestamps.
2. Verify each entry, copy `balance` into `score`, then zero `balance`. Remove only the verified entries from `bills`. Reconcile totals and row counts for each member. Roll back on any discrepancy. On PostgreSQL, align the `score_bills.id` sequence with the copied IDs.
3. After committing, start the new version. Menu permissions load from code. Grant **Balance history** separately to existing roles that need it. Update the website, apps and Mini Program together. Older clients interpret `balance` and `/api/bbs/me/bills` as points and points history.

## Run from source on one host {#source}

The full repository includes `deploy.sh` for source deployments. By default it updates the application managed by the installed `tealisle.service` unit. If you edit the unit file in the repository, reinstall it and run `systemctl daemon-reload`.

Keep the source code, `.env` and `storage/` together. Set the web root to `public/` only. After the initial installation, edit `WorkingDirectory` and the absolute path to Go in `ExecStart` in the [systemd example](https://github.com/dawnim/laravel-simple/blob/main/deploy/tealisle.service). The service account needs read access to the source and `.env`, and write access to `storage/`.

Install the unit as `/etc/systemd/system/tealisle.service`, then run `systemctl daemon-reload` and `systemctl enable --now tealisle`. The service runs `go run . admin:start` with its cache under `/var/cache/tealisle`.

For subsequent releases, run `sudo ./deploy.sh` from the project root. The script fetches `origin/main` and Git tags, then checks Go compilation in a temporary directory. It builds the frontend with npm only if the asset manifest is missing or the frontend source, dependencies or translations changed. It then fast-forwards the local branch, updates static assets, restarts the service and checks the processes.

To build off the server, run `npm ci && npm run build` at the same commit locally or in CI. Upload the contents of `public/build/` to a separate directory, then run `sudo PREBUILT_DIR=/var/tmp/tealisle-build ./deploy.sh` to use those assets and skip the website and admin build.

To update the docs, upload the contents of `public/docs/`, including `manifest.json`, to a fresh directory on the server. Use the first command to deploy the application and docs together or the second to publish the docs without restarting the application.

```sh
sudo PREBUILT_DOCS_DIR=/var/tmp/tealisle-docs ./deploy.sh
sudo PREBUILT_DOCS_DIR=/var/tmp/tealisle-docs ./deploy.sh --docs-only
```

The script requires Node.js 22.12+ for asset checks. It verifies the upload and the CLI entry before publishing. The application and documentation each keep their current and previous sets of hashed assets. Older unused files remain for at least 48 hours after detection and are removed the next time that set is deployed. Cleanup excludes uploads and APKs.

At startup, the service sets `APP_VERSION` from the checked-out Git commit. No `.env` changes are needed. A tagged release shows its tag, such as `v1.2.0`. Three commits later, the version looks like `v1.2.0-3-gabc1234`. With no matching release tag, the service uses the short commit ID.

The deployment script lets Go and npm manage build resources without extra CPU, memory or disk I/O limits. Run migrations separately. Build the documentation locally or in CI and upload only the static files.

### Deploy an app live update {#hot}

**Sign locally or in CI** to keep the private key off the server. Follow the [mobile guide](./mobile.md#live-updates) to build a signed bundle. Place the matching public key at `mobile/keys/public.pem` on the server. Upload the new ZIP and `manifest.json` to a separate directory. Run one of these commands from the full repository root.

```sh
# Publish assets only, without fetching code or restarting services
sudo PREBUILT_HOT_DIR=/var/tmp/tealisle-hot ./deploy.sh --hot-only

# Deploy with the application. PREBUILT_DIR and PREBUILT_DOCS_DIR can also be set
sudo PREBUILT_HOT_DIR=/var/tmp/tealisle-hot ./deploy.sh
```

**To build on the server**, also provision `mobile/keys/private.pem` and [`mobile/.env.local`](./mobile.md#production). When mobile or shared frontend files change, `sudo ./deploy.sh` uses the release tag on the target commit, such as `v1.1.1`. Without a tag it defers the update. To select the version explicitly, run `sudo HOT_VERSION=1.1.1 ./deploy.sh`.

When native projects, Capacitor configuration or mobile dependencies change, the script skips automatic live updates and rejects `PREBUILT_HOT_DIR` for that deployment. Increment both native versions together and ship a full app build.

The script checks the native version, signature and ZIP’s SHA-256 digest, installs the ZIP in `public/updates/`, then replaces `manifest.json` atomically. It keeps the latest three versions. You can republish an identical ZIP under the same version. Downgrades are rejected. The CLI’s `bbs` template omits `deploy.sh`. Publish these two files in the same order in your deployment pipeline.

Run `curl -fsS https://forum.example.com/api/bbs/app-update` to verify the deployment. All nodes must serve the same manifest and bundle. The endpoint returns `Cache-Control: no-store`. Keep the update policy out of CDN caches.

- **Live updates** — For this example, check that `enabled` is true, `bundle.native` is `1.1.0`, `bundle.version` is `1.1.1` and `/updates/1.1.1.zip` downloads successfully. Server retention and [on-device cleanup](./mobile.md#live-updates) are independent.
- **Full upgrades** — Check `android_url`, `android_latest`, `android_min` and the corresponding `ios_` fields. Test the package at the download URL before [setting the minimum version](./mobile.md#app-policy) for each platform.

## Docker deployment {#docker}

Run `docker compose up --build --wait` at the project root. [Compose](https://github.com/dawnim/laravel-simple/blob/main/compose.yaml) runs `init` to prepare the database and starts `app` only after initialization succeeds. Both services run as a non-root user in the same Alpine image. Only the build stages need Go and Node.js.

The image links `/app/.env` to the `.env` file on the `storage` volume. Keep the volume across updates to retain keys, SQLite data and local attachments. For an external database, set `DATABASE_URL` under `x-runtime.environment` so both services use the same database.

The container listens on `0.0.0.0`. The host publishes both ports on loopback. To avoid a port conflict on the host, edit `services.app.ports`.

```yaml
ports:
  - "127.0.0.1:18000:8000"
  - "127.0.0.1:18080:8080"
```

With this mapping, Nginx on the host uses `18000` and `18080`. Inside the container the services still use `8000` and `8080`. Set `APP_URL` and `REVERB_PUBLIC_URL` to the public URLs and forward the original `Host` header. Visit the home page and admin panel through the public domain after deployment. A successful `/up` check alone cannot confirm that the domain is configured correctly.

To troubleshoot, check process readiness, then probe HTTP and WebSocket from inside the container. For an interactive shell, run `docker compose exec app sh`.

```sh
docker compose logs --tail=100 app
docker compose exec app ./server admin:status --json
docker compose exec app wget -qO- http://127.0.0.1:8000/up
docker compose exec app wget -qO- http://127.0.0.1:8080/up
```

The application logs to stderr by default. Compose rotates logs with the `local` driver. Set `LOG_FORMAT=json` for structured log collection.

## Run on multiple hosts {#multiple-hosts}

Give each `admin:start` instance a unique `ADMIN_NODE_ID`. Nodes share the database, Redis, cache prefix, application key, Reverb credentials and attachment storage. To scale a service independently, split the combined command into the roles below. Avoid running a second, full copy alongside them.

| Command | Placement |
| --- | --- |
| `./app admin:start --only=http` | Add instances behind a load balancer as request volume grows. |
| `./app admin:start --only=ws` | Add gateways for more connections and enable [Redis distribution](./realtime.md#scaling). |
| `./app admin:start --only=parallel` | Run one manager for [automatic queue scaling](./queue.md#scaling). |
| `./app admin:start --only=serial,schedule` | Run the scheduler and serial queues on one host. The `serial` role also manages the Telegram listener when the bot is enabled. |
| `./app admin:start --only=telegram` | Optionally run a standby listener on another host to receive commands and callbacks. |

Nodes running only `http`, `ws`, `parallel` or `schedule` do not receive Telegram updates. Listener nodes use the same primary database, cache and cache prefix. A shared lock lets only one node poll at a time. Keep one `serial` instance running to deliver replies and alerts even if you have a standby listener.

If the reverse proxy runs on a different host, bind the services to reachable private addresses. Set `REVERB_HOST` on the publishing processes to an internal gateway or load balancer.
