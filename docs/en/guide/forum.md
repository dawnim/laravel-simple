# TealIsle Community

TealIsle Community is the forum included in Simple. Visitors can browse public topics. Members can publish, reply, save topics, and exchange direct messages. Sign in with your username or email address and your password. All clients support [rolling 90-day sessions](./mobile.md#session). Forum accounts are separate from administrator accounts at `/admin/`.

A fresh installation includes the **General discussion** board. Publish an article on the website and open the same link on a phone to check the layout, image previews, and reply notifications. The [mobile website, PWA, and native apps](./mobile.md) share the same Vue pages. The [WeChat Mini Program](./mobile.md#wechat) uses its own pages and connects to the same forum.

See [where to change each client](./frontend.md#changes) for the files behind publishing, chat and profile settings.

<img src="../../images/forum-desktop.webp" alt="TealIsle Community home page" width="2496" height="1442">

## Choose a color palette {#appearance}

Select **Island teal** (default), **Bay blue**, **Iris**, **Rose**, or **Amber**. The choice takes effect immediately and stays on the current device.

- **Website, PWA and apps** — Sign in and open the avatar menu or **Settings → Accent color**. The theme button in the header cycles through system, light and dark modes.
- **WeChat** — Open **Me** and tap the settings icon to choose a display mode and accent color.

All clients read [palettes.json](https://github.com/dawnim/laravel-simple/blob/main/resources/js/palettes.json). To add a color, give it a stable `name`, a translated `label`, and a value for both `light` and `dark`.

## Site footer {#footer}

Open **System management → System settings → Basic settings** in Admin. Enter the copyright holder. The year updates automatically. Leave the ICP and public security registration numbers blank to omit them.

The links point to the Simple repository and TealIsle documentation by default. Enter your own HTTPS URLs or hide both links. Hiding them preserves the saved URLs.

In a desktop browser, the footer appears at the bottom of the page except in Messages and the composer. The mobile website, standalone PWA at any screen width, native apps and WeChat Mini Program show the footer only at the bottom of **Settings**. Open **Me** and tap the gear in the top right of your profile card.

The GitHub icon opens the source repository and the book icon opens the documentation. On phones, swipe across long registration details to read them in full. In the WeChat Mini Program, tap an icon to copy the link.

## Browse and publish topics {#publish}

The feed opens on **Active**. Choose a board and a sort order. The website and apps keep this order when you switch boards in the feed. Pinned topics that match the current filters appear first.

| Order | How topics are ranked |
| --- | --- |
| Active | Most recent reply first, using the publication date for topics without replies |
| Latest | Most recently published first |
| Popular | Topics published in the last seven days, ranked by reply count and then by likes |

Choose **Publish** and select a board. Drafts stay on the current device. Both formats appear in the same feed.

On phones, the website, PWA and apps show **Feed**, **Boards**, **+**, **Messages** and **Me** along the bottom. Tap **+** to start a post or article, choose a board and tap **Publish** in the top right. When reading a topic, tap the board name at the top to browse that board. Use **…** to share or copy the link.

On phones, insert several emoji, then tap the keyboard icon to resume typing at the cursor.

- **Posts** accept up to 512 characters and nine photos. You can post just text or photos. Tap the gallery icon or **Add photos** to open [My photos](./media.md#library). Select photos in order and tap **Done**. Drag to reorder them on desktop. On phones and in WeChat, press and hold first. Drafts save the order. After publishing, choose **Edit** to change it.
- **Articles** combine text and inline images. Select **Write article**, enter a title of 1–200 characters, and write the body in Markdown. Paste an image or choose one from [My photos](./media.md). The feed extracts an excerpt and thumbnails. The article displays each image where you placed it.

The preview adjusts to the number of photos. Choose **Compact** or **Square** under **Settings → Photo layout**. **Auto** uses Compact on desktop and Square on phones. Readers see their preferred layout with the photos in the order you chose.

On a phone, open a photo and swipe to browse. Double-tap or pinch to zoom, drag to inspect details and tap once to close. In the app, use the download button at the top left to save the current photo.

**Public place.** Type a place on a short post, or tap **Locate** on the web (HTTPS or localhost), in the PWA or in the app. Allow location access and pick a nearby place. When available, the city appears before the name, for example **Beijing·Majiawan Wetland Park**. You can edit or clear the result. If you deny access or the search returns no results, you can still type a name or post without one.

The client only [looks up nearby places](./mobile.md#nearby) when you tap **Locate**. The forum receives only the final place name. Readers can see it, so leave out details such as a house number.

Articles and short posts without a tagged place show the region recorded at publication. Profiles show the region of the last successful sign-in. The server looks up the city from the IP address, then the state or province, then the country. Unknown regions are hidden. IP addresses remain private.

Opening an article or post counts as one view. Browsing the feed, previewing edits, paging through replies and signing in on the same page do not add views. The count also appears in **Community → Topics** in the admin panel.

You can [announce new articles in a Telegram group](./telegram.md#articles). Each announcement includes the board, title and a link to the article.

```mermaid
flowchart TD
    A["Choose a board"] --> B["Post · text or images"]
    A --> C["Article · title and Markdown"]
    B --> D["POST /api/bbs/topics"]
    C --> D
    D --> E{"Same author and request_id?"}
    E -->|Retry| F["Return existing topic"]
    E -->|New| G["Save topic, link files and award points"]
    G --> H["Return new topic"]
```

### Publish from another client

Send an authenticated `POST /api/bbs/topics` request with a member token. Both formats require a `board_id` and a `request_id`. The examples show two separate requests for the same board. Substitute your own board and attachment IDs.

```json
{
  "board_id": 1,
  "request_id": "trip-photo-001",
  "text": "Low tide left small pools between the rocks.",
  "place": "Qingdao·Lighthouse Bay",
  "image_ids": [88, 89]
}
```

```json
{
  "board_id": 1,
  "request_id": "trip-article-001",
  "title": "Notes from the intertidal zone",
  "content": "## After low tide\n\n![Tide pool](attachment:88)\n\nThe same pool at different times of day."
}
```

For an article, supply only `title` and `content` as content fields. Sending `text` or a nonempty `image_ids` array with an article will fail validation. Generate a new request ID for each submission. Reuse it for retries so the server can recognize the original submission and avoid awarding points twice.

The [topic handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/topics/write.go) stores both formats in `bbs_topics`. Only articles have a separate body in `bbs_posts`. Edit an existing topic with `PATCH /api/bbs/topics/{id}`.

The optional `place` on a short post accepts up to 80 characters. Omit it on edit to keep the tag, or send an empty string to clear it. Converting a post to an article also clears it. The feed and detail page display `place` when present and fall back to `region`. Editing the tag leaves the server-recorded region intact.

`GET /api/bbs/topics/{id}` counts the visit and returns the updated `view_count`. Add `?preview=1` when editing. If the page already includes the server-rendered article, call `POST /api/bbs/topics/{id}/views` once instead to record the view and get the count, like and bookmark state.

### Public user numbers and media URLs {#profile-links}

Read `unique_id` as a string. Use it for profile links such as `/u/8203701` and for `user_id` when filtering topics or starting a direct conversation. For later requests use the conversation ID returned by the server, such as `dm:27`. Keep internal user keys in the database and authenticated admin tools.

Published media uses `/api/bbs/{resource}/{id}/attachments/{attachment}`. For avatars, use the returned `avatar` URL directly. Its resource ID is the public user number. For topics, replies, announcements and chat messages the ID identifies the content. A chat attachment requires access to the conversation. Personal library downloads require a login. Only use a revocable share link when the owner explicitly shares a file.

When upgrading from a version that exposed internal user IDs, update the server and all clients together. Ask users to save unsent drafts first. Old drafts stay on the device. The new client cannot safely assign them to the signed-in account.

## Replies, quotes, and mentions {#notifications}

On a phone, tap **Say something…** at the bottom of a topic to expand the reply box, or tap the smiley to open the emoji picker. On the mobile website, PWA and apps, collapsing the box leaves a one-line draft preview. Tap it to resume writing. After you submit, the keyboard closes and the page scrolls to your reply.

The compact editor places its toolbar below the text box on desktop and mobile. Select **Reply** at the far right to send. In WeChat, the button is at the top right of the reply panel.

Type `@` in a topic or reply and choose a member from the suggestions. Each submission can mention up to ten people. When one reply both quotes and mentions the same person, they receive a single notification.

To verify delivery, use two accounts.

1. As the author, publish an article that mentions another member.
2. As the other member, open **Messages → Notifications → Mentions**. Follow the link, quote the article, and mention the author in your reply.
3. As the author, open the notification. It should take you to the reply identified by the `#r-{id}` fragment.

```mermaid
sequenceDiagram
    participant A as Author
    participant S as Forum
    participant B as Recipient
    A->>S: Publish a mention
    S->>S: Save content and notification in one transaction
    S-->>A: Confirm publication
    alt Recipient online
        S-->>B: Signal inbox update over WebSocket
    else Recipient offline
        B->>S: Sign in again or reconnect
    end
    B->>S: Fetch unread count and open notification
    S-->>B: Return content visible to the recipient
```

The [notification handler](https://github.com/dawnim/laravel-simple/blob/main/actions/notifications.go) groups reasons by recipient. The [realtime client](https://github.com/dawnim/laravel-simple/blob/main/resources/js/live.ts) refreshes unread counts and messages after reconnecting. The website, PWA and native apps can also receive [push notifications](./mobile.md#push).

## Chat Plaza and direct messages {#chat}

Open **Messages → Chat Plaza** to join a discussion. To send a direct message, visit a member’s profile and choose **Message**. The inbox also contains **Notifications** and [Announcements](./announcements.md).

| Conversation | Text limit | Attachments and actions |
| --- | --- | --- |
| Chat Plaza | 1,000 characters per message | Up to nine attachments, replies, quotes, and mentions. Each account can send one message per second |
| Direct message | 2,000 characters per message | Up to nine attachments, replies, quotes, and an option to block the other member |

The chat toolbar stays above the input. On phones, switch between emoji, photos and files, then tap the keyboard icon to resume typing at the cursor. You can recall your own messages within two minutes.

- **Photos and files** — Tap the image icon or paperclip to [browse recent photos or files](./media.md#library). **Selecting an item sends it immediately.** Your draft stays in the input.
- **Voice messages** — In Chat Plaza or a direct conversation on iOS or Android, tap the microphone. After granting permission, press and hold the talk button. The bubble shows the elapsed time and a live waveform. Release to send. Slide up until the bubble turns red and release to cancel, or slide back down to keep talking. Recording stops at 60 seconds and waits for you to release. Switching apps during recording cancels it. Tap a voice bubble on any client to play or pause it.
- **Reactions** — In Chat Plaza or a direct conversation, choose an emoji from the message menu or tap one beneath the message. You can leave one reaction per message. Tap the same emoji to remove it or a different one to replace it. Matching emoji share a count. Reactions leave unread counts unchanged.
- **Desktop** — Press Enter to send and Shift + Enter to insert a line break. When choosing an input method candidate or an @mention, Enter confirms that selection first.
- **Mobile, PWA, apps and WeChat** — Use the keyboard’s send key. For emoji-only messages, a send icon appears in the lower-right corner of the input. Line breaks in the Mini Program depend on WeChat and the keyboard.

In a custom client, send `{"emoji":"👍"}` to `PUT /api/bbs/messages/{id}/reaction` to add or replace a reaction. Use `DELETE` on the same path to remove it. The response groups `reactions` by emoji. Each `count` is the number of people who chose it, and `mine` marks the current user’s choice.

### Read receipts and voice playback {#receipts}

In a direct conversation, one check mark means sent. Two mean the other member has read through that message. Chat Plaza has no per-person read receipts. A dot in your theme color marks a voice message you have not played. Opening the conversation leaves the dot in place. Once playback starts, it disappears across your signed-in devices.

Custom clients compare outgoing message IDs with the conversation’s `peer_last_read_id`. For unplayed audio, send `PUT /api/bbs/messages/{id}/attachments/{attachment}/played` when playback starts. The attachment’s `played` flag belongs to the current listener.

### Chat Plaza alerts and online members {#lobby}

In **Chat Plaza**, select **…** in the top right, or **Chat settings** in WeChat. Both preferences apply to your account across devices. Muted messages remain visible in the conversation, and you can still find interactions in **Notifications**.

| Setting | Default | Effect when enabled |
| --- | --- | --- |
| Mute regular messages | On | Other members’ general messages do not trigger push notifications |
| Mute mentions | Off | Mentions, replies and quotes directed at you in Chat Plaza do not trigger push notifications |

Only one rule applies to each message. Keep the defaults for alerts about mentions, replies and quotes only. Muted mentions stay silent even when you allow regular messages.

**Online now** counts [connected community accounts](./realtime.md#channels), including members browsing topics. Each account counts once across devices. The list refreshes every 15 seconds while settings are visible. Select an avatar to open the member’s profile.

### Catching up after a disconnect {#history}

A [WebSocket event](./realtime.md#channels) carries a message ID. The client fetches the content with the reader’s credentials. To catch up from a known message, request `GET /api/bbs/conversations/{code}/messages?after_id=120`. Each page holds up to 30 messages.

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    Note over C,S: 35 new messages while offline
    C->>S: GET messages?after_id=120
    S-->>C: 30 messages, more available
    C->>S: GET messages?after_id=150
    S-->>C: Last 5 messages
    C->>C: Merge by ID
    C->>S: PUT read after viewing
```

The example uses consecutive IDs for clarity. Always use the last ID returned by the API and check `has_more_after`. Use `before_id` for older messages and `around_id` for a quoted message. The [shared merge function](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/messages.ts) replaces an existing row when its recall status changes. Retrying the same send reuses `request_id`. Editing the draft creates a new request.

## Moderation and points {#moderation}

Administrators use the **Community** section of the admin panel, subject to their [role permissions](./server.md). Forum moderators use their own member accounts on the public site.

| Admin page | Effect in the forum |
| --- | --- |
| Announcements | Set the start and end in one date and time range. Set just one boundary or leave both empty and publish manually |
| Topics | Read the text first. Thumbnails load as you scroll. Edit articles and posts, pin, move, hide, lock or delete them. A locked topic remains readable. Ordinary members cannot reply or edit it |
| Replies | Edit, hide or delete replies. A hidden reply can be made visible again |
| Chat Plaza | Edit text, hide or delete a message. Deleting clears the text and attachment references and cannot be undone. Closing the plaza leaves direct messages available |
| Community users | Edit profiles, reset passwords, mute or disable accounts, adjust points, view the ledger or grant moderator access |

**Muting and disabling accounts.** Muted members can sign in and read, but cannot post, reply or send public or direct messages. A mute expires at the selected time or can be lifted early. Disabling an account ends all sessions and prevents sign-in. Resetting a password signs the member out on every device without changing the account status.

**Admin permissions.** Assign global data access and grant edit and delete permissions separately for topics, replies and Chat Plaza. Password resets have a separate permission under Community users. Admins with attachment access can supplement existing images from the admin library. Editing preserves authorship and points.

**Forum moderators.** Grant moderator access under Community users. Moderators can edit or delete other members’ topics and replies from the forum. In Chat Plaza, the message menu lets them edit text, delete messages or ban a member. This role gives no access to the admin panel, other members’ direct messages or their personal libraries. Moderators can keep or remove existing images when editing someone else’s content.

## Points and balance {#accounts}

Open **Me** and tap your points or balance on the profile card to open **Account history**. Switch between **Points history** and **Balance history** to see the reason, time, amount and running total for each change. Only you see these shortcuts on your profile. In the apps, tap [Version details](./mobile.md#live-updates) at the bottom right to check for updates.

| Account | Website and app path | Activity |
| --- | --- | --- |
| Points | `/settings/bills` | An article earns 5 points, a short post earns 2 and a reply earns 1. Edits earn no additional points. Authorized administrators can adjust points |
| Balance | `/settings/bills?account=balance` | Currently read-only. Publishing, replying and adjusting points leave the balance unchanged |

The server locks the member record, updates `users.score` and writes to `score_bills` in one transaction. Each entry satisfies `before + value = after`. Deductions cannot leave a negative score. The balance and its history use `users.balance` and `bills` respectively. Each history has a separate [admin permission](./api.md#ledgers).

## Check the initial HTML and SEO {#seo}

[Opening a topic](./frontend.md#first-paint) compares the requests on a direct visit and a client-side navigation.

Open a public article directly at `/t/{id}` and choose **View Page Source**. Find a sentence from the article inside `<article>`, then check the title and the `rel="canonical"` link. The Elements panel shows the page after scripts have run and cannot establish what the server sent.

The [Go handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/forum.go) reads the topic and replies. The [web template](https://github.com/dawnim/laravel-simple/blob/main/resources/views/forum.html) renders the HTML before Vue takes over. Search results use `noindex, follow`. Messages, settings, and the composer use `noindex, nofollow`. See [shared links and app navigation](./sharing.md) to check how the same URL opens in a browser and an installed app.

On a public topic, check for `DiscussionForumPosting` in the HTML and the publication date in `article:published_time`. If the topic has a photo, the first image supplies its link preview. Turn JavaScript off and reload to check that the feed, photos, and public replies are still readable. The [WeChat sharing path](./sharing.md) leaves the public URL unchanged.

## Add an interface language {#languages}

The language menu changes interface labels. Names, drafts, posts, and messages keep their original text. On the website, Go reads the `bbs_locale` cookie for the initial response. The app stores the preference locally under `bbs.locale` and [follows the system language](./mobile.md#native) by default.

For Japanese, create `lang/ja_JP.json` using `en_US.json` as a model. Use the Chinese interface strings as keys and preserve placeholders such as `{name}` and `:n`. The frontend discovers the file as `ja-JP`. Recompile Go, rebuild the website, and sync the app. Check the language after switching, reloading, and restarting. The Markdown editor currently has Chinese and English toolbar labels and uses English for other languages.

The Mini Program reads `lang/en_US.json` directly. To support another language there, add its dictionary to `mini/src/forum.ts` and a language option to `mini/src/pages/settings.vue`. Rebuild with `npm run wechat:build`.
