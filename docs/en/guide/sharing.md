# Sharing and app links

When a member shares a topic from the app, the recipient gets a regular URL such as `https://tealisle.com/t/42`. Anyone with access to the topic can read it in a browser. If the app is installed, the domain is associated with it and the device allows app links, the system can open the topic in the app.

The website, PWA and apps share a public URL. The WeChat Mini Program shares a page card. Both forms use the same content ID. Go checks visibility on every request.

## How a topic opens

```mermaid
flowchart TD
    A["Share https://tealisle.com/t/42"] --> B{Does the OS open the app?}
    B -->|No| C["Browser requests /t/42"]
    C --> D[Go renders the topic and replies]
    D --> E[Vue handles interaction]
    B -->|Yes| F[Check the site and route]
    F --> G[Fetch the topic and replies from the API]
    I[WeChat Mini Program card] --> J["/pages/topic?id=42"]
    J --> G
    G --> H[Display the topic and replies]
```

| Step | Source | Behavior |
| --- | --- | --- |
| Share | [Post.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue) | Combine the public site URL and the topic path. The website and PWA copy the URL. The app opens the system share sheet |
| Open on the web | [forum.Show](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/forum.go) | Load the public topic and the current page of replies, then render [forum.html](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html) |
| Open in the app | [mobile/main.ts](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts) | Read the launch URL or listen for a link while running. Accept registered routes on the configured site |
| Load details | [Discussion.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Discussion.vue) | Reuse data from the [initial HTML](./frontend.md#first-paint) on a direct visit. Fetch details from the API during in-app navigation |

The `site` export in [platform.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/platform.ts) points to the public website. It defaults to the current origin in a browser. Mobile builds use `VITE_SITE_URL`. Sharing `location.href` directly from the app could give the recipient a link to `localhost`.

## Share within WeChat

The [Mini Program](./mobile.md#wechat) returns a title and a page path from `useShareAppMessage`. The path must match a page in [app.config.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.config.ts). For a browser link, combine the HTTPS site address with the public path.

| Content | Public path for web, PWA and apps | Mini Program card path |
| --- | --- | --- |
| [Board](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/home.vue) | `/?board_id=3` | `/pages/home?board=3` |
| [Topic](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/topic.vue) | `/t/42` | `/pages/topic?id=42` |
| [Announcement](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/announcement.vue) | `/announcements/42` | `/pages/announcement?id=42` |

## Add sharing to announcements

The Mini Program already supports sharing announcements. This exercise adds a share button to the website, PWA and apps. [Publish an announcement](./announcements.md#publish) to test the change.

### 1. Reuse the topic sharing code

Move the `copy` function from `Post.vue` to `resources/js/forum.ts` and change it to take a page path. In `forum.ts`, change the platform import to `import { device, site } from './platform'`. The file already imports `t` and defines `notice`.

```ts
export async function sharePage(path: string) {
  const link = site + path
  if (device.app) return device.app.share(link)
  await navigator.clipboard.writeText(link)
  notice(t('链接已复制'))
}
```

In `Post.vue`, replace the `notice` import from `../forum` with `sharePage`. Change the button handler from `@click="copy"` to `@click="sharePage(url)"`. The existing `url` is a page path such as `/t/42`.

### 2. Add the button

In [Announcement.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Announcement.vue), add `device` to the import from `../platform` and `sharePage` to the import from `../forum`. Insert the button inside the announcement's `<header>`, immediately after `<time>`.

```vue
<button class="subtle push" @click="sharePage('/announcements/' + announcement.id)">
  {{ t(device.app ? '分享' : '复制链接') }}
</button>
```

Share the detail page at `/announcements/42`. The path `/messages/announcements` opens a signed-in member's inbox, while `/api/bbs/announcements/42` returns JSON.

### 3. Verify the change

1. Open a published announcement on the website and copy its URL. Follow it in a signed-out browser. Check that the page source contains the title and body.
2. [Rebuild and install the app](./mobile.md#build). Tap **Share** on the same announcement and compare the URL in the share sheet with the website link.
3. After [associating the domain](./mobile.md#app-links), open the link from a notes or messaging app. Try once with the community app closed and once while it is running. Both should open the same announcement.
4. Unpublish the test announcement. Request the page and API again. Both should stop serving the original content.

## Troubleshooting

| Symptom | Check |
| --- | --- |
| The shared URL points to a local or test server | Check `VITE_SITE_URL` in `mobile/.env.local`, then rebuild and reinstall the app |
| Reloading shows a 404 or a blank page | Confirm that the reverse proxy forwards `/t/` and `/announcements/` to Go. See [Deployment](./operations.md) |
| Links only open in the browser | Check device preferences, site association files, app identifiers and signing. Android also needs the path in its manifest |
| The app opens but stays on the previous screen | Compare the scheme, host and port with `site` and check the route in [router.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/router.ts) |
