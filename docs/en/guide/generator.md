# Code generation

Start from an existing table or a new table definition to generate a model, admin endpoints, a menu, a Vue page and feature tests. The admin UI and CLI use the same templates. The generated endpoints live under `/admin/`. Define public and member endpoints for the website and apps separately under `/api/`, as in [Community announcements](./announcements.md).

## Choose a table and page layout

Set `APP_ENV=local` in the application’s `.env` file and connect to a development database. Open **Developer tools → Code generator** with the `admin.generator.index` permission.

1. **Select the data source.** Choose **Existing table** to read column names, types and comments. Choose **New table** to define the table and fields and generate a migration.
2. **Name the menu and set the path.** Choose a parent menu. Leave the page directory blank for `admin/src/views` or enter `shop/content` for `admin/src/views/shop/content`. The API path stays the same.
3. **Choose a page layout.** Use `CrudPage` to maintain a list and form through field definitions. Choose **Full page** if you want to edit the Vue layout or behavior directly. Enable imports and exports if needed.
4. **Preview the page.** Adjust the field order, labels, controls and required fields. Check both the list and form. Keyword search supports `text` and `textarea` fields.

| Action | Result |
| --- | --- |
| Preview code | See the contents and status of each file, including new files, additions, unchanged files and conflicts. Super administrators can also see diffs |
| Download code | Download a ZIP with the source files and a JSON table definition for manual merging |
| Write to project | A super administrator with `admin.generator.write` confirms the file list and writes the files and registrations. Conflicts block the write |

Existing tables should use an integer primary key named `id`. If you include timestamps, supply both `created_at` and `updated_at`. Ownership and timestamp fields are read-only by default. Design forms and access controls manually for system tables, reserved tables and tables with sensitive fields such as passwords or tokens.

### Preview files without writing them

In a Simple project that includes the forum, try the boards table to see the files a full page would generate.

```sh
go run . admin:generate bbs_boards --mode=full --directory=shop --preview
```

`--preview` shows file status. Add `--json` to see source code and diffs. **Using `--json` alone still writes files.** Keep `--preview` when you only want to inspect the output.

## Create store announcements

This example creates `shop_announcements`, separate from the forum’s `bbs_announcements` table. Save the following as `announcements.json` in the project root. The migration adds `id`, `created_at` and `updated_at` automatically.

```json
{
  "new": true,
  "table": "shop_announcements",
  "title": "Announcements",
  "parent_key": "admin.system",
  "transfers": true,
  "fields": [
    { "name": "title", "label": "Title", "type": "text", "list": true, "search": true, "required": true },
    { "name": "content", "label": "Body", "type": "markdown", "required": true },
    { "name": "status", "label": "Status", "type": "number", "list": true, "required": true }
  ]
}
```

Preview the files first. Check the paths before writing the files and running the migration.

```sh
go run . admin:generate shop_announcements --definition=announcements.json --directory=content --preview
go run . admin:generate shop_announcements --definition=announcements.json --directory=content
go run . migrate
```

The menu entry appears under **System → Announcements**. The page path is `/content/shop_announcements`, and the API path is `/admin/shop_announcements`. The `parent_key` setting selects the parent menu, while `--directory` sets the page directory.

| File | Purpose |
| --- | --- |
| `models/shop_announcement.go` | Defines the model |
| `handlers/shopannouncements/` | Handles CRUD operations. Enabling imports and exports adds `transfers.go` |
| `routes/admin.go` | Imports the handlers and registers the model, input type, handlers and optional import and export service in `Resources` |
| `admin/src/views/content/shop_announcements.vue` | Defines the admin list and form |
| `database/migrations/` | Adds and registers a migration for new tables only |
| `tests/feature/shop_announcements_test.go` | Checks that the endpoints require authentication |

## Verify routes and permissions

```sh
go run . admin:inspect --permission=app.shop_announcements.index
go run . admin:check
go test ./tests/feature -run TestShopAnnouncementsRequireAdmin
```

Look for `GET /admin/shop_announcements` and `GET /admin/shop_announcements/{id}`. Enabling imports and exports adds endpoints for templates, import history and exports. The generated test checks that unauthenticated requests return 401.

Restart the application and refresh the admin panel. In **System → Roles**, choose **More → Menu permissions** and assign permissions to a regular administrator. Each key starts with `app.shop_announcements`.

| Action | Permission suffix |
| --- | --- |
| List and detail | `index` |
| Create, edit and delete | `store`, `update` and `destroy` respectively |
| [Import or export](./transfers.md) | `index` plus `import` or `export` |

Grant view access first. Verify that the administrator can open the list and detail pages, but a direct POST to the collection returns 403. Then grant create access, add an announcement and search for its title. If announcements belong to departments, enforce [data scopes](./server.md) on reads, writes and exports. Refresh the [schema snapshot](./data.md) after adding migrations.

[Generator command](https://github.com/dawnim/laravel-go-server/blob/main/commands/generate.go) · [Templates](https://github.com/dawnim/laravel-go-server/tree/main/resources/stubs)
