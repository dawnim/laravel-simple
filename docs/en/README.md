# TealIsle Admin developer guide

[TealIsle Docs](https://docs.tealisle.com/en/) · [GitHub Pages](https://dawnim.github.io/laravel-simple/en/)

TealIsle Admin pairs a Laravel Go package with a Vue 3 admin library. **Laravel Simple** uses both to build TealIsle Community. The project includes the admin panel, the community website, an installable web app (PWA), native projects for iOS and Android, and a WeChat Mini Program.

Follow the [quick start](./guide/quickstart.md) to run the example. To add TealIsle to an existing Laravel Go project, start with [server integration](./guide/server.md) and [admin pages](./guide/admin.md). Run commands from the project root unless a section specifies another directory.

## Getting started

| Guide | What it covers |
| --- | --- |
| [Quick start](guide/quickstart.md) | Choose a template, install dependencies, sign in and publish a topic |
| [Framework features](guide/features.md) | Identify what each package provides and add a custom setting |
| [Directory structure](guide/structure.md) | Find entry points and trace an icon change from the admin panel to the community |
| [Admin handbook](guide/console.md) | Assign roles, review changes and configure storage and email |

## Community and mobile

| Guide | What it covers |
| --- | --- |
| [Community frontend architecture](guide/frontend.md) | Trace a request from page to API and see what the five clients share |
| [TealIsle Community](guide/forum.md) | Publish posts, reply, send messages and moderate content |
| [Mobile apps and PWA](guide/mobile.md) | [Command reference](guide/mobile.md#build), local testing, iOS and Android releases, and [WeChat Mini Programs](guide/mobile.md#wechat) |
| [Sharing and app links](guide/sharing.md) | Open one URL on the web or in the app and add sharing to announcements |
| [Attachments and editor](guide/media.md) | Use the image library and Markdown editor, track file usage and review unused files |
| [Community announcements](guide/announcements.md) | Build an end-to-end feature, from the database and publishing permissions to the inbox |

## Admin development

| Guide | What it covers |
| --- | --- |
| [Server and permissions](guide/server.md) | Register menus and routes, control actions and fields, and scope access to records |
| [Admin pages](guide/admin.md) | Share field definitions across tables and forms and customize controls |
| [Code generation](guide/generator.md) | Generate models, routes and pages from a table and verify permissions |
| [API and permission checks](guide/api.md) | Trace handlers, export OpenAPI and TypeScript definitions and compare API versions |
| [Imports and exports](guide/transfers.md) | Process CSV and Excel files, track progress and download results |

## Deployment and operations

| Guide | What it covers |
| --- | --- |
| [Deployment and maintenance](guide/operations.md) | Build the site, configure a reverse proxy and check service health |
| [Real-time messaging](guide/realtime.md) | Authorize channels and distribute events across WebSocket gateways |
| [Queues and schedules](guide/queue.md) | Choose serial or parallel processing and monitor backlogs and workers |
| [Devices](guide/devices.md) | Track activation and retention, find a user's devices, and investigate client errors by version |
| [Telegram bots](guide/telegram.md) | Look up user, group and channel IDs and add commands and button callbacks |
| [Schema synchronization](guide/data.md) | Manage migrations, compare snapshots and apply schema changes |
| [Security audits and alerts](guide/security.md) | Review alert rules, notification channels and service connections |
| [Maintaining the docs](guide/docs.md) | Preview both languages and publish to a custom domain or GitHub Pages |

## Reference

- [Laravel Go](laravel-go/index.md) · The server framework used by TealIsle
- [Capacitor](capacitor/index.md) · Native projects, plugins and platform configuration
- [Laravel PHP](laravel-php/index.md) · PHP framework reference
- [Laravel Rust](laravel-rust/index.md) · Rust framework reference

Each reference lists its version, source and license. The Chinese Laravel translations and documentation theme build on [Dawn](https://github.com/dawnim/dawn-simple/tree/main/docs). Each Capacitor chapter pairs an English source with a Chinese guide.
