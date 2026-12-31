# Community announcements

A scheduled maintenance notice shows how editorial permissions and timing work together. An editor prepares the text and images, a publisher decides when to release them, and the forum stops serving both the page and its images when the notice expires.

The `bbs` template includes this workflow. If you use the standalone `admin` template, you can [generate a basic announcements page](#generate) in a separate project.

## Publish and verify {#publish}

In **System → Roles**, give both roles the **All records** scope. The actions below use the `bbs.announcements` permission prefix.

| Role | Actions | What the role can do |
| --- | --- | --- |
| Editor | `index`, `store`, `update` | View announcements and create or edit drafts |
| Publisher | All editor actions plus `publish` | Publish, withdraw and edit published announcements |

To add images, grant permission to view, upload and download attachments. Deleting a draft requires `destroy`. Once an announcement is marked as published, editing or deleting it requires `publish` as well as the corresponding action, even before the start time or after expiry.

1. As an editor, open **Community → Announcements** and create “Friday maintenance”. Add an image and a short notice such as “Posting and replies will be unavailable on Friday from 10 to 10:30 pm. You can still read existing posts.” Save the draft and click its title to preview it. Editors have no publish switch.
2. As a publisher, leave both dates blank for this first test. In the list, switch the notice from **Draft** to **Published**.
3. Sign in to the forum on the website, in the PWA, in a native app or in the WeChat Mini Program. Open **Messages → Announcements** and select the notice to check the text and image. In a browser, open `/announcements/{id}` directly and view the page source. The `<article>` element should contain the full text.
4. Switch the notice back to **Draft**. Refresh the public list and confirm the notice has disappeared. The original page, detail API and image URL should all return 404. Editors can still preview the draft in the admin panel.

## Schedule a notice

To give readers advance warning, set the start time to Friday at 6 pm, the end time to 10:30 pm and turn on publishing. The notice appears at 6 pm and disappears at 10:30 pm. The admin panel still shows **Published** because the server checks visibility on each request.

| Field | Rule |
| --- | --- |
| `status` | `1` means published and `2` means draft. Drafts are never public. |
| `starts_at` | Leave blank to make the notice visible as soon as it is published. |
| `ends_at` | Leave blank for no expiry. If both dates are set, the end must be later than the start. |

The API accepts Unix timestamps in seconds. When updating an announcement, omit a date to keep it or send `null` to clear it.

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as TealIsle server
    participant P as Publisher
    participant R as Reader
    E->>S: Save Markdown draft
    S->>S: Store content and link images
    P->>S: Publish
    S->>S: Check permission and update status
    R->>S: Request the notice or an image
    alt Published and within the scheduled window
        S-->>R: Return text or image
    else Draft, scheduled for later or expired
        S-->>R: 404
    end
```

## How readers get the notice

The [admin page](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/announcements.vue) saves changes through the [admin routes](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go). The publish switch sends `{"value":1}` to `PATCH /admin/bbs/announcements/{id}/publish`. To withdraw the notice, it sends `{"value":2}`.

When the [admin handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/announcements.go) saves an announcement, it replaces each image URL in the body with `attachment:ID`. Each reference records the `bbs_announcement` scope, the `bbs_announcements` table and the announcement’s primary key as `resource_id`. Removing the original upload from the library leaves the image available. Deleting the notice releases its references. See [Media management](./media.md) for file cleanup.

The [forum handlers](https://github.com/dawnim/laravel-simple/blob/main/handlers/forum/announcements.go) apply [one visibility rule](https://github.com/dawnim/laravel-simple/blob/main/models/announcement.go) across all clients. You can check each address in a browser.

| Address | Result when the notice is hidden |
| --- | --- |
| `/api/bbs/announcements` | The list omits the notice |
| `/api/bbs/announcements/{id}` | 404 |
| `/api/bbs/announcements/{id}/attachments/{attachment}` | 404 |
| `/announcements/{id}` | 404 |

Run `go test ./tests/feature -run TestAnnouncementVisibility` in the `bbs` project root to verify scheduling, image access, server-rendered HTML and deletion.

## Generate a basic announcements page {#generate}

This exercise creates a standalone `admin` project where you can list, add, edit and delete announcements. The `bbs` template implements publication permissions, scheduling and the reader interface separately. Skip this exercise in an existing forum project to avoid creating the same table twice.

Create an admin-only project with the [TealIsle CLI](./quickstart.md#cli). Use an empty database for the exercise.

```sh
go run docs.tealisle.com/create@latest bulletin --template=admin --no-dev
cd bulletin
```

Create `announcements.json` in the new project root. The `search` flag makes the title searchable and `markdown` selects the editor for the body.

```json
{
  "new": true,
  "table": "bbs_announcements",
  "title": "Announcements",
  "parent_key": "admin.system",
  "fields": [
    { "name": "title", "label": "Title", "type": "text", "list": true, "search": true, "required": true },
    { "name": "content", "label": "Body", "type": "markdown", "required": true },
    { "name": "status", "label": "Status", "type": "number", "list": true, "required": true }
  ]
}
```

Review the file list before writing the files, applying the migration and running the generated test.

```sh
go run . admin:generate bbs_announcements --definition=announcements.json --directory=bbs --mode=full --preview
go run . admin:generate bbs_announcements --definition=announcements.json --directory=bbs --mode=full
go run . migrate
go run . admin:inspect --permission=app.bbs_announcements.index
go test ./tests/feature -run TestBbsAnnouncementsRequireAdmin
npm run dev
```

Open **System → Announcements**, create a record and search for it by title. The `parent_key` setting selects the parent menu. The `--directory=bbs` option writes the page to `admin/src/views/bbs/`. Look in `Resources` in `routes/admin.go` for the new `/admin/bbs_announcements` endpoint and its `app.bbs_announcements` permission prefix. See the [code generator](./generator.md) for more options.
