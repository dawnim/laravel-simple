# Framework features

TealIsle Admin provides two packages for Laravel Go applications. [Laravel Simple](https://github.com/dawnim/laravel-simple) combines them in TealIsle Community, where one backend serves the website, PWA, apps and WeChat Mini Program.

| Component | Responsibilities | Where to customize it |
| --- | --- | --- |
| [Laravel Go Server](./server.md) | Admin accounts, permissions, files, queues and real-time messaging | Register resources, menus and settings in `bootstrap/app.go` |
| [Laravel Admin](./admin.md) | Admin layout, tables, forms, the Markdown editor and media components | Add business pages under `admin/src/views/` |
| [TealIsle Community](./forum.md) | Boards, topics, replies, announcements and chat | Define routes in `routes/api.go` and shared requests in `resources/js/api/` |
| [Website and PWA](./frontend.md#first-paint) | Go renders public content and Vue handles interactions | Edit `resources/views/forum.html` and `resources/js/pages/` |
| [iOS and Android](./mobile.md#run-app) | Reuse the website’s Vue pages and access the camera, sharing and notifications | Configure Capacitor and native integrations in `mobile/` |
| [WeChat Mini Program](./mobile.md#wechat) | Build Taro 4 and Vue 3 pages with the shared API and selected components | Register pages in `mini/src/app.config.ts` and implement them in `mini/src/pages/` |

## How the admin panel loads a board list

A moderator moving a topic needs to see the available boards. The same endpoint supplies the board management page and the destination picker. The server checks the administrator’s permissions for each request.

```mermaid
flowchart TD
    A[Community · Boards] --> B[Vue page /bbs/boards]
    B --> C[Request /admin/bbs/boards]
    C --> D{Site-wide access and<br/>permission to view boards<br/>or move topics?}
    D -->|Yes| E[Read board list]
    D -->|No| F[Deny access]
```

- The [admin entry point](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) passes pages under `admin/src/views` to `createAdmin`. Edit fields and interactions in the [board page](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue).
- The [application bootstrap](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) configures the extension in `admin.New`. Use `a.Resources = routes.Resources` to load standard resources and `a.Menus = routes.Menus` to load custom menus.
- Each [admin route](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) specifies a handler and permissions. Listing boards requires `bbs.boards.index` or `bbs.topics.move` with site-wide scope. This lets moderators select a destination when moving a topic.

## Add a welcome message

Let administrators edit the message without rebuilding the app. The example adds a setting and a public endpoint. To display the message, read the endpoint from the [appropriate page for each client](./frontend.md#changes).

In `bootstrap/app.go`, import `adminservices "github.com/dawnim/laravel-go-server/services"`. Add a group to the existing `admin.New` callback.

```go
a.Options = append(a.Options, adminservices.OptionGroup{
    Name: "Community settings",
    Options: []adminservices.Option{
        {Key: "bbs.welcome", Label: "Welcome message", Type: "textarea"},
    },
})
```

Restart the application and save a welcome message under **System → Settings → Community settings**. The code defines the fields. Administrators edit their values. Add the following route inside `API` in [routes/api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go), which already imports `services` and `web`.

```go
route.Get("/welcome", func(r *web.Request) *web.Response {
    welcome, err := services.OptionValue[string](r, "bbs.welcome")
    if err != nil {
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"welcome": welcome})
})
```

Save `Welcome to TealIsle` and open `/api/welcome`. Edit the message and refresh to verify that the response changes.

```json
{"welcome":"Welcome to TealIsle"}
```

Return only the public field. Settings of type `secret` are stored in plain text. Keep them on the server. See [Security audits and alerts](./security.md).

## Public user IDs

Simple registers the [user ID extension](https://github.com/dawnim/laravel-go-server/blob/main/support/identity/users.go) through `identity.Users[models.User]`. The installation migration fills missing `unique_id` values for existing accounts. New users created through the model get a number automatically. Use `users.id` for relations and `unique_id` for display and lookup. When moving the site, retain the identity settings in `admin_settings` and the original `APP_KEY`.

## Posting region

The [topic handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/topics/write.go) looks up the posting location with `geoip.Lookup(r, clientip.IP(r))`. Download the offline data, inspect its status and try a public address.

```sh
go run . admin:geoip update
go run . admin:geoip status
go run . admin:geoip lookup 1.1.1.1
```

Articles and short posts without a place tag show the city associated with the IP address. If the city is unavailable, the forum falls back to the state or province, then the country or region. Private and unresolved addresses have no region label. When the author [selects or enters a public place](./forum.md#publish) on a short post, that label takes priority, for example **Beijing·Majiawan Wetland Park**.

Behind a reverse proxy, list the actual proxy addresses or networks in `TRUSTED_PROXIES`. Set `GEOIP_AUTO_UPDATE=true` for daily updates through the scheduler.
