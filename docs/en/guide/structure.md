# Directory structure

[Laravel Simple](https://github.com/dawnim/laravel-simple) contains the Go application, admin pages, community website, mobile apps, and WeChat Mini Program. To work on the application, clone this repository. Go Modules and npm install the two extensions.

```mermaid
flowchart TD
    A[Admin panel] -->|/admin/| B[Laravel Go]
    C[Website and PWA] --> D[Shared Vue pages]
    E[iOS and Android] -->|Capacitor| D
    D --> H[Shared community API]
    I[WeChat Mini Program] -->|Taro 4| H
    H -->|/api/| B
    B --> F[laravel-go-server]
    A --> G[laravel-admin]
    D -->|Editor and media| G
```

## Application files

Use the table to locate common files. For changes across clients, see the [community frontend](./frontend.md#changes).

| Change | Start here |
| --- | --- |
| Edit an admin page or its permissions | `admin/src/views/` and `routes/admin.go` |
| Change the chat toolbar | `resources/js/components/Composer.vue` for the web and apps, `mini/src/components/EditorInput.vue` for WeChat |
| Change shared topic actions | `resources/js/components/TopicActions.vue` and `resources/js/api/community.ts` |
| Add a color palette | `resources/js/palettes.json` and the [interface translations](./forum.md#languages) |
| Change the HTML returned for a public topic | `handlers/forum/` and `resources/views/forum.html` |
| Adjust the camera or the system share sheet | `mobile/main.ts` and the corresponding [native project](./mobile.md#native) |
| Customize [app lock](./mobile.md#app-lock) | `mobile/Privacy.vue`, `mobile/PatternGrid.vue` and `mobile/privacy.ts` |

### laravel-simple

```text
laravel-simple/
├── main.go                  # Start Laravel Go
├── bootstrap/app.go         # Register packages, routes, migrations and schedules
├── routes/
│   ├── web.go               # Forum pages and admin entry
│   ├── api.go               # Accounts, topics, replies, reactions, chat and attachments
│   ├── admin.go             # Admin resources, menus, permissions and endpoints
│   └── channels.go          # WebSocket channel authorization
├── handlers/                # HTTP handlers by resource
│   ├── community/           # Board management and moderation
│   ├── boards/              # Boards visible to readers
│   └── forum/               # Server-rendered feed and topic pages
├── actions/                 # Publishing, attachment references and chat
├── models/                  # Users, boards, topics and replies
├── database/
│   ├── migrations/          # Application tables
│   ├── schema/              # Schema snapshots by database engine
│   └── seeders/             # Initial application data
├── admin/
│   ├── src/main.ts          # Mount the admin panel and map files to pages
│   ├── src/views/bbs/       # Forum administration pages
│   └── vite.config.ts       # Build the website and admin panel
├── mini/                    # Taro 4 and Vue 3
│   ├── config/index.js      # API and WebSocket endpoints
│   ├── project.config.json  # WeChat DevTools project and AppID
│   ├── src/app.ts           # Start the app and restore the session
│   ├── src/app.config.ts    # Pages and window settings
│   ├── src/forum.ts         # Requests, sessions and themes
│   ├── src/realtime.ts      # Subscriptions and foreground changes
│   ├── src/pages/           # Feed, topic, composer, chat and profile
│   └── src/components/      # Navigation, editor and gallery
├── mobile/
│   ├── main.ts              # App entry and native features
│   ├── media.ts             # Location, recording, photo and file export
│   ├── Privacy.vue          # App lock setup and full-screen lock
│   ├── PatternGrid.vue      # 3 × 3 pattern input
│   ├── privacy.ts           # Pattern verification and secure storage for app lock
│   ├── updates.ts           # Startup checks, live updates and full upgrade prompts
│   ├── hot.mjs              # Generate keys and sign resource bundles
│   ├── vite.config.ts       # Build web assets for the app
│   ├── capacitor.config.ts  # App identity and web build directory
│   ├── ios/                 # Xcode project
│   └── android/             # Android Studio project
├── resources/
│   ├── js/                  # Forum Vue components, API calls and subscriptions
│   │   ├── main.ts          # Website and PWA entry point
│   │   ├── router.ts        # Routes shared by the website and apps
│   │   ├── live.ts          # Web, PWA and app subscriptions
│   │   ├── api/             # Community API, message merging and request IDs
│   │   ├── types.ts         # Types shared with the Mini Program
│   │   ├── palettes.json    # Shared light and dark accent colors
│   │   ├── pages/           # Website, PWA and Capacitor pages
│   │   ├── components/      # Topic cards, actions and composer
│   │   ├── composables/     # Attachments and Markdown
│   │   ├── styles/          # Navigation, feed, composer and messages
│   │   └── platform.ts      # Site URL and native feature interfaces
│   └── views/               # HTML templates rendered by Go
├── lang/                    # Application translations and locale settings
├── commands/schedule.go     # Scheduled tasks
├── jobs/                    # Queued jobs
├── events/                  # Forum broadcasts
├── notifications/           # Interaction notifications
├── tests/feature/           # API, authorization and page tests
├── scripts/templates/       # Build admin.zip and bbs.zip for the CLI
├── docs/                    # Bilingual guides, Laravel and Capacitor references
├── public/                  # Static files and build output
│   ├── build/               # Forum and admin assets
│   ├── docs/                # Static documentation site
│   ├── updates/             # Published app bundles and live update manifest
│   ├── pwa/                 # App icons and offline page
│   └── sw.js                # PWA service worker
├── storage/                 # Local files, sessions and logs
└── deploy/                  # Deployment tools and systemd examples
```

### Where to add a route

Follow a topic from its public page to the moderation screen.

| Request | File | Purpose |
| --- | --- | --- |
| `GET /t/{id}` | [web.go](https://github.com/dawnim/laravel-simple/blob/main/routes/web.go) | Render the topic body in HTML for browsers and search engines |
| `GET /api/bbs/topics/{id}` | [api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go) | Return topic data. The framework adds the `/api` prefix |
| `PATCH /admin/bbs/topics/{id}/pin` | [admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) | Require `bbs.topics.pin` and site-wide scope for the admin |
| `POST /api/broadcasting/auth` | [channels.go](https://github.com/dawnim/laravel-simple/blob/main/routes/channels.go) | Check channel access. The authenticated group in `api.go` registers this endpoint |

## Package source

### laravel-go-server

The [server package](https://github.com/dawnim/laravel-go-server) provides the shared admin API. Define application menus and permissions in Simple’s `routes/admin.go`. See [Server and permissions](./server.md).

```text
laravel-go-server/
├── admin.go                 # admin.New and package registration
├── routes/                  # Admin API and resource routes
├── handlers/                # Accounts, roles, attachments and monitoring
├── models/                  # Admin accounts, permissions and files
├── services/                # Storage, auditing, settings and messaging
├── create/                  # TealIsle CLI, template downloads and project setup
├── commands/                # Process management, renaming and database tools
├── database/
│   ├── migrations/          # Package tables
│   ├── seeders/             # Default admin data
│   └── schema/              # Inspect, compare and synchronize schemas
├── internal/reverb/         # WebSocket gateway
└── support/                 # User identifiers, client IPs and offline geolocation
```

### laravel-admin

The [Vue package](https://github.com/dawnim/laravel-admin) supplies admin pages and shared components. The forum imports `@dawnim/laravel-admin/editor` and `@dawnim/laravel-admin/media` directly. See [Admin pages](./admin.md) and [Attachments and editor](./media.md).

```text
laravel-admin/
├── src/
│   ├── index.ts             # createAdmin and public exports
│   ├── api/                 # Admin API clients
│   ├── components/          # Layout, tables, forms and upload controls
│   ├── views/               # Built-in admin pages
│   ├── router/              # Route registration and access checks
│   ├── locales/             # Admin translations
│   ├── editor/              # Markdown editor and renderer
│   ├── media/               # Uploads, avatars and galleries
│   └── realtime.ts          # Real-time connection
├── types/                   # Published type declarations
└── tests/                   # Package tests
```

## From startup to the first page

1. `npm run dev` starts Air and Vite. Air compiles the Go application and runs `admin:start`. Vite serves the admin and forum entry points.
2. [main.go](https://github.com/dawnim/laravel-simple/blob/main/main.go) passes [bootstrap.Options()](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) to `laravel.Run`. The package loads `routes.Resources` and `routes.Menus`. The application mounts `routes.Admin(catalog)` through `Routes.Bare`.
3. At `/admin/`, the [admin entry point](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) maps `src/views/bbs/boards.vue` to the menu path `/bbs/boards`. On the forum home page, Go renders the initial HTML and `resources/js/main.ts` takes over browser interactions.
4. The app starts from `mobile/main.ts` and shares its Vue pages and router with the website. `npm run mobile:build` produces `mobile/dist/` and copies the assets into both native projects. To change pages on installed apps, publish a [live update or full build](./mobile.md#release).
5. [WeChat development](./mobile.md#wechat) uses `npm run wechat:dev`. Taro reads `mini/src/app.config.ts` and writes `mini/dist/`. The site and apps use `resources/js/api/request.ts` to send requests. The Mini Program uses `mini/src/forum.ts`. Both pass their request function to `community()`.

## Change a board icon {#board-icon}

Open **Community → Boards** and edit an enabled board. Follow the icon from the form to the forum feed.

| Step | Where to look |
| --- | --- |
| Pick an icon | [boards.vue](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue) binds `IconPicker` to `form.icon`. |
| Authorize | [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) requires `bbs.boards.update` and site-wide data access for updates to `/admin/bbs/boards/{id}`. |
| Save | [SaveBoard](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/boards.go) stores the icon in `bbs_boards.icon` and dispatches `bbs.boards.changed`. |
| Refresh | [live.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts) subscribes for signed-in users. [Feed.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Feed.vue) watches `boardVersion`, reloads the boards and displays the icon with `BoardIcon.vue`. |

If the icon is missing, check `GET /api/bbs/boards` first. It returns only enabled boards. If the response contains the new `icon`, inspect `BoardIcon.vue`. If signed-in readers see the change only after a reload, check [channel authorization](./realtime.md#channels).

The [WeChat boards page](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/boards.vue) reloads boards each time it appears. If a hash symbol replaces the icon, check the [Taro build configuration](https://github.com/dawnim/laravel-simple/blob/main/mini/config/index.js). Add any missing icons to `mini/.env.local`, for example `TARO_APP_BOARD_ICONS=leaf-line,sun-line`. Omit the `ri:` prefix and rebuild the Mini Program.
