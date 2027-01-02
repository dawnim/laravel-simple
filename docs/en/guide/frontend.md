---
pageClass: mobile-guide
---

# Community frontend architecture

To add a post action, start with the shared toolbar. To change the WeChat composer, start with the [input component](#composer). To make a new post field visible to search engines, check the HTML returned by Go.

**The website, PWA, iOS and Android share Vue pages.** The **WeChat Mini Program** compiles its own pages with Taro 4 and Vue 3. All five clients share API calls, data types and selected components. The admin panel has its own entry point and permissions.

## From entry point to page {#clients}

```mermaid
flowchart TD
    W["Web · PWA"] --> V["Vue Router"]
    A["iOS · Android"] -->|Capacitor| V
    M["WeChat"] -->|Taro 4| T["mini/src/pages"]
    V --> P["resources/js/pages"]
    P --> C["Shared components and API calls"]
    T --> C
    C --> F["fetch"]
    C --> R["Taro.request"]
    F --> API["Go · /api/"]
    R --> API
```

| Client | Where to start |
| --- | --- |
| Website and PWA | [main.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/main.ts) registers the download route and the production service worker. [router.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/router.ts) maps URLs to Vue pages. |
| iOS and Android | [mobile/main.ts](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts) checks [resource and app versions](./mobile.md#live-updates) at launch, exposes [native features](./mobile.md#native) such as QR scanning, location, recording and file export to shared Vue pages through `device.app`, and starts the website router. |
| WeChat | [app.config.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.config.ts) registers pages. [app.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/app.ts) restores the viewer and starts real-time subscriptions. |
| Admin panel | [admin/src/main.ts](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) loads the admin extension and project pages. Administrators manage content through `/admin/`. |

The browser and Capacitor pass the function in [request.ts](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/request.ts) to [community()](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts). WeChat supplies its own function in [mini/src/forum.ts](https://github.com/dawnim/laravel-simple/blob/main/mini/src/forum.ts). Both expand `/topics/42` to `/api/bbs/topics/42` and leave full paths such as `/api/profile` and `/api/attachments` intact.

## Opening a topic {#first-paint}

Pasting `/t/42` into the address bar starts a different request from selecting the same topic in the feed. On a direct visit, Go includes the public post and the current page of replies in the HTML. Vue reads `#forum-data` and requests the view count and the reader’s like and save status.

```mermaid
sequenceDiagram
    participant U as Reader
    participant V as Client
    participant G as Go
    alt Direct web visit
        U->>G: GET /t/42
        G-->>U: Post, replies and initial data
        U->>V: Start Vue
        V->>G: POST /api/bbs/topics/42/views
        G-->>V: View count, like and save status
    else In-app navigation or Mini Program
        U->>V: Open topic 42
        V->>G: GET /api/bbs/topics/42
        G-->>V: Topic with updated view count
        V->>G: GET /api/bbs/topics/42/replies
        G-->>V: Current page of replies
    end
```

The topic endpoint already counts the visit. Pass `?preview=1` when previewing an edit. Paging through replies only requests the reply list. If the count increases twice, check the network log for both paths running on the same visit.

When changing public content, check the [Go template](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html), [Vue discussion page](https://github.com/dawnim/laravel-simple/blob/main/resources/js/pages/Discussion.vue) and [WeChat topic page](https://github.com/dawnim/laravel-simple/blob/main/mini/src/pages/topic.vue). The client loads personal data such as saved posts and direct messages through authenticated endpoints. See [initial HTML and SEO](./forum.md#seo).

### Mobile navigation and loading states {#navigation}

[App.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/App.vue) shows bottom navigation on the feed, board list, inbox and your own profile. Topics, the publishing screen and conversations use [PageBar.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/PageBar.vue). Back follows page history when available. On a direct visit, a topic leads back to its board and a conversation leads back to the inbox.

When you reload settings, messages or the publishing screen, Go first renders a skeleton matching the page layout. Vue uses [ContentSkeleton.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/ContentSkeleton.vue) to reserve space for posts, replies and messages as they load. Check `resources/views/forum.html` and `resources/js/styles/skeleton.css` together when changing a layout. Throttle the browser network and reload a public topic and a private conversation. Public text should be readable immediately, while private messages appear only after authentication.

When you return to the feed, a profile or the inbox, the client restores recent content and your reading position while it checks for updates. Chats keep a window of nearby messages and wait for the server response before marking them as read. WeChat uses native `switchTab` navigation for Feed, Boards, Messages and Me. Recent views stay in memory and are cleared on sign-out or account changes.

## Follow a save action through the code {#favorite}

1. Selecting **Save** makes the shared [TopicActions.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/TopicActions.vue) emit `favorite`. It renders actions and counters in order. Each client provides icons through slots.
2. The [web and app card](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue) and the [WeChat card](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/Post.vue) check the session and call `bbs.react(topic, 'favorite')`.
3. `react` reads `topic.favorited`. It sends `PUT /api/bbs/topics/42/favorite` to save a post and `DELETE` to remove it. Both routes require sign-in in [routes/api.go](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go).
4. The client updates the post from the response. Sign in on another device with the same account and check **Me → Saved**.

## From the composer to a saved reply {#composer}

The web and native apps use [Composer.vue](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Composer.vue). In WeChat, [EditorInput.vue](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/EditorInput.vue) handles the keyboard, cursor and pickers. Both use the same [community API](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts).

1. Select a photo from the [library](./media.md#library). The reply keeps the attachment ID until you submit it. In chat, selecting the same photo sends it immediately and leaves any typed text in the input.
2. On submit, [createSubmission()](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/submission.ts) generates a `request_id`. Retrying the same reply in the same editor reuses the ID. Changing the text, image selection or reply target creates a new one.
3. To test a change, place the cursor in the middle of a sentence, add two emoji, select a photo and resume typing. Check the insertion point, then submit. On a phone, the keyboard should stay closed after the reply appears.

## Where to make a change {#changes}

| Change | Files to check |
| --- | --- |
| Add a palette | Define light and dark colors in `resources/js/palettes.json` and [translate the name](./forum.md#languages). All clients read the same list. |
| Change a post field | Compare the [publish request](./forum.md#publish) in `resources/js/pages/Write.vue` and `mini/src/pages/publish.vue`, then update Go validation and response types. |
| Edit the profile card | The website and apps share `resources/js/pages/Feed.vue` and `resources/js/images/bay.svg`. WeChat uses `mini/src/pages/profile.vue`. Read points from `viewer.score`, the balance from `viewer.balance` and native app versions from `mobile/updates.ts`. |
| Edit [Account history](./forum.md#accounts) | Use `resources/js/pages/Bills.vue` for the website and apps and `mini/src/pages/bills.vue` for WeChat. Both call `bills(page, account)` in `resources/js/api/community.ts` with `score` or `balance`. |
| Change the avatar picker | See `resources/js/pages/Settings.vue` and `mini/src/pages/settings.vue`. Submit the selected attachment ID as described in [file references](./media.md#inventory). |
| Change Chat Plaza preferences and the online list | The website and apps use `resources/js/pages/messages/LobbySettings.vue`. WeChat uses `mini/src/pages/lobby.vue`. Both share `resources/js/composables/lobby.ts`. |
| Change chat | The web and apps use `resources/js/pages/messages/`. WeChat uses `mini/src/pages/chat.vue`. Both use `resources/js/api/messages.ts` to merge messages and detect emoji-only text. |
| Investigate unread counts | Check `resources/js/live.ts`, `mini/src/realtime.ts` and [Reverb channel authorization](./realtime.md#channels). |

## Verify and release {#verify}

In the full community project, install dependencies at the root and in `mobile/` and `mini/`. Run these checks from the project root with Node.js 24.

```sh
node --test tests/community.test.mjs
npm run types:check
npx vue-tsc --noEmit -p mobile/tsconfig.json
npm run wechat:check
npm run build
npm run mobile:build
npm run wechat:build
```

`npm run build` generates website and admin assets. The PWA updates with the website. `mobile:build` syncs pages to the native projects. `wechat:build` writes `mini/dist/` for WeChat DevTools. Upload the Mini Program in WeChat DevTools. App page fixes can ship as [live updates](./mobile.md#live-updates). Native changes require a [full build](./mobile.md#release).
