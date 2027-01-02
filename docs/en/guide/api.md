# API and permission checks

Which endpoint adjusts a member’s points? Who can call it? In a local application, open **Developer tools → API reference** and search for `bbs.users.adjust` to trace the action.

| Detail | Example | What to check |
| --- | --- | --- |
| Method and path | `POST /admin/bbs/users/{id}/score-bills` | The request sent by the client |
| Permission | `bbs.users.adjust` | Whether the role can adjust points |
| Route | [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) | The route group, permissions and middleware |
| Handler | [community.Adjust](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/users.go) | How the points update, ledger entry and audit record share a transaction |

The page requires `APP_ENV=local` and `admin.api.index`. You can run GET requests under `/admin/` with your current account. Adjusting points requires a POST request, so the page only shows its definition.

## Points and balance permissions {#ledgers}

**Community users → Account history** shows only the tabs an administrator can access. The existing `bbs.users.bills` permission still covers points. Viewing balances requires a separate grant.

| Action | Admin endpoint | Permission |
| --- | --- | --- |
| View points history | `GET /admin/bbs/users/{id}/score-bills` | `bbs.users.bills` |
| Adjust points | `POST /admin/bbs/users/{id}/score-bills` | `bbs.users.adjust` |
| View the balance column and balance history | `GET /admin/bbs/users/{id}/bills` | `bbs.users.balance` |

For example, send `{"request_id":"review-42","value":-3,"remark":"Reverse a duplicate reward"}` to deduct three points. A positive value adds points. Keep the same request ID and contents when retrying an adjustment. Balances are currently read-only.

Members use `GET /api/bbs/me/score-bills` for their points and `GET /api/bbs/me/bills` for their balance on the [Account history](./forum.md#accounts) page. Both endpoints identify the member from the signed-in session.

## Browse and export by module

The page opens on **Admin**. To find the reply endpoints shared by the website, PWA, native apps and WeChat Mini Program, select **Client → Content → Replies**. The sidebar shows the endpoint count for each category. On narrow screens, use the selector above the table.

Keyword and HTTP method filters apply to the list only. Click **OpenAPI** to export the selected category and all its subcategories. Select **All endpoints** for the full specification. Each operation includes its full category path in `tags`.

Admin endpoints use their permission keys to match menu entries. To group application routes, add their prefixes to `apiCategories` in `routes/api.go`. The longest matching prefix wins.

## Find endpoints from the command line

Run these commands from the application root. `admin:inspect` reads registered `/admin/` and `/api/` routes, including the forum API shared by all clients.

```sh
go run . admin:inspect --route=/api/bbs/announcements
go run . admin:inspect --permission=bbs.users.adjust --json
go run . admin:inspect --table=bbs_announcements
go run . admin:inspect --model=AdminRole
```

`--route` and `--model` accept partial matches. Use exact names with `--permission` and `--table`. When you combine filters, all must match. Searching by the public announcement path finds both the list and detail endpoints. Searching by table finds only endpoints with a declared model.

The permissions column shows checks registered on the route. A handler may also enforce ownership, [field permissions](./server.md) or rules that depend on the record’s state. For example, deleting a published announcement also requires permission to publish. Check the handler when investigating a 403 response.

## Export API definitions

```sh
go run . admin:openapi --output=openapi.json
go run . admin:types --output=api.d.ts
```

The first command generates an OpenAPI 3.1 document. The second generates an `AdminAPI` interface. Generated resources declare request and response fields through `Input` and `Model`. For custom endpoints, declare types in `Catalog()` in `routes/admin.go`. The `allow` helper in `Admin` records permissions and attaches middleware. Routes without a declared model remain searchable but have no generated TypeScript types.

## Check for changes before release

Save a snapshot of the current API before editing endpoints.

```sh
go run . admin:snapshot --output=baseline.json
```

After making changes, compare the new version in the same application environment. Development tools register extra routes locally, which can produce unrelated differences across environments.

```sh
go run . admin:check --from=baseline.json
```

The command exits with a nonzero status if an endpoint or permission disappears, a route changes permissions or middleware, or a declared field disappears or changes type. Before updating the baseline, check whether older app versions still rely on the affected endpoints. Run `go run . admin:check` alone to find routes that reference undefined permissions.
