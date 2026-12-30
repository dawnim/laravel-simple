# Imports and exports

In **System → Positions**, import one position and export all active positions. The admin console and API accept CSV and XLSX. Small transfers finish within the request. Larger transfers run in the background, so you can leave the page after submitting them.

## Import a position

Grant `admin.positions.index` to view positions and `admin.positions.import` or `admin.positions.export` for the corresponding action. Access to **Task Results → Exports** also requires `admin.exports.index`.

Select **Import** and download the template. Keep the Chinese headers and column order exactly as supplied. Enter the position on the second row.

```text
岗位名称,岗位编码,排序,状态,备注
Content editor,content_editor,10,1,Daily editing
```

- Upload one file at a time, up to 32 MiB. Use UTF-8 for CSV. For XLSX, the importer reads only the first worksheet.
- Each cell holds up to 255 characters. Name and code are required. Codes must be unique within the file and across existing positions.
- Sort order is an integer and defaults to `0`. Status is `1` for enabled or `2` for disabled and defaults to `1`.

Review the first 10 non-empty data rows in the preview. **Confirm import** validates the entire file and writes the positions and audit logs in one transaction. If any row fails validation, the system saves none of the rows. After a successful import, search for `content_editor` to find the new position.

## Export filtered rows

Set the status filter to **Enabled** and run the search. Under **Export → Export filtered rows**, choose XLSX or CSV. The export includes all matching records the account can access across all pages. Background jobs save the filters and run the query when the job starts, so changes to the data can affect the final row count.

| Operation | Immediate result | Queued on `parallel` |
| --- | --- | --- |
| Import | Up to 2,000 rows and 5 MiB | Either limit exceeded |
| Export | Up to 10,000 records | More than 10,000 records |

Import counts exclude headers and blank rows. Pass `async=true` in the API request to queue a small transfer.

```mermaid
flowchart TD
    A["Confirm import or request export"] --> B{"Over a limit or async requested?"}
    B -->|No| C["Process synchronously"]
    C --> D["Return row count or download file"]
    B -->|Yes| E["Return task ID and enqueue on parallel"]
    E --> F["Recheck permissions and run"]
    F -->|Success| G["Check import history or download export"]
    F -->|Failure| H["Read error, correct the file or retry"]
```

## Track progress and handle failures

Open **Positions → Import → Imports** for queued imports or **Task Results → Exports** for downloads. Only the requester can access a task. The service checks permissions again when the job runs and when the requester downloads the file.

| State | What to do |
| --- | --- |
| Waiting | Only waiting tasks can be cancelled. If a task stays here, check for a worker on the [`parallel` queue](./queue.md). On multiple hosts, the API and workers need access to the same database, cache, and private storage. |
| Failed | For validation errors, correct the file and upload it again. Transient failures get up to three attempts. You can retry a failed task before it expires. Import retries use the original file. |
| Expired | Exports remain available for seven days after completion. An expired download returns HTTP `410`. Request a new export. The scheduler removes expired files hourly. |

## Test an import and a queued export via the API

The following commands add a position to a local test database. Set `ADMIN_TOKEN` to a valid administrator access token. If you already imported the example position, use a different code.

Download the template, append a row, and request a preview. Check `data.columns` and `data.rows` in the response.

```sh
base=http://127.0.0.1:8000/admin
auth="Authorization: Bearer $ADMIN_TOKEN"
curl -fsS -H "$auth" "$base/positions/import-template?format=csv" -o positions.csv
printf 'Content editor,content_editor,10,1,Daily editing\n' >> positions.csv
curl -fsS -H "$auth" -F file=@positions.csv "$base/positions/imports"
```

After checking the preview, submit the same file with `confirm=1`. The response should show `1` in `data.count`.

```sh
curl -fsS -H "$auth" -F file=@positions.csv -F confirm=1 "$base/positions/imports"
```

Queue an export of active positions. The API returns HTTP `202` with the task ID in `data.id` and the progress URL in `data.url`.

```sh
curl -fsS -H "$auth" --json '{"format":"xlsx","status":1,"async":true}' "$base/positions/exports"
```

Replace `42` with the task ID and check its status.

```sh
id=42
curl -fsS -H "$auth" "$base/transfers/$id"
```

When `data.status` is `success`, download the workbook and check for the new position.

```sh
curl -fsS -H "$auth" "$base/exports/$id/download" -o positions.xlsx
```

## Add transfers to an application page

Enable **Import and export** during [code generation](./generator.md) to create `transfers.go` in the resource handler directory and register the routes. For an existing resource, follow the [positions example](https://github.com/dawnim/laravel-go-server/blob/main/services/position_sheet.go) to configure `services.Sheet`.

- `Columns` defines the headers. `Values` returns cells in the same order.
- `Parse` reads and validates one row. `Validate` checks the entire batch for issues such as duplicate codes.
- `Query` applies filters. `Scope` enforces the export action's [data scope](./server.md) on both count and export queries.

For resources with field permissions, the service checks `write` for imported columns, `export` for exported columns, and `filter` for fields used as filters. Requests that include unauthorized fields return HTTP `403`.

[Routes](https://github.com/dawnim/laravel-go-server/blob/main/routes/transfers.go) · [Permission checks](https://github.com/dawnim/laravel-go-server/blob/main/services/transfers.go) · [Queue job](https://github.com/dawnim/laravel-go-server/blob/main/jobs/process_transfer.go)
