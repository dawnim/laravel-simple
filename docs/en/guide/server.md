# Server and permissions

Can an editor update a board? Which records can they change? Can they see a member’s email address? TealIsle uses **action permissions, data scopes and field permissions** to answer these questions.

## Grant access to the board editor

1. Sign in to `/admin/` as a super administrator. Create the **Board editor** role under **System → Roles**.
2. On the role row, choose **More → Menu permissions**. Set the scope to **All records**. Under **Boards**, select only **View** and **Edit**.
3. In **Administrators**, assign the role to a regular administrator who has no other roles.
4. Sign in with that account and open **Community → Boards**. Save a new board icon and refresh the forum home page. You should see the new icon. The admin page should have no create or delete buttons.

Boards are shared across the entire site. The [community routes](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) use `CanAll` to check that **one role** grants both the requested action and the **All records** scope. An editor with permission to edit only their own records and a separate role that can view all records still cannot edit a board.

```mermaid
flowchart TD
    A[Submit a board edit] --> B{One role grants edit<br/>and All records?}
    B -->|No| C[Return 403]
    B -->|Yes| D[Validate name, description, icon and status]
    D -->|Valid| E[Save and notify the forum]
    D -->|Invalid| F[Return 422]
```

### Apply a scope to each action

For records assigned to an owner or department, `Scope` combines the scopes of active roles that grant the requested action. An administrator might be able to view all orders but edit only their department’s orders. Checking `index` instead of `update` on a write would allow changes outside that department.

Use `VisibleRecords` from the [permission model](https://github.com/dawnim/laravel-go-server/blob/main/models/permissions.go) to filter queries. Use `Scope` and `CheckRecord` for rows already locked for an update. Specify the owner and department columns for your application. Apply the corresponding permission separately to lists, individual records, writes and exports.

## Control access to email

Under **Roles → More → Menu permissions**, choose **All records**. Find **Community users** and enable **View**. Expand **Field permissions** to find **Email**, or search for `bbs.users.email`.

| Field permissions | Expected result for a regular administrator |
| --- | --- |
| None | The list response omits email. Keyword searches exclude email addresses |
| Read | The list shows email addresses. With read access alone, sorting by email returns 403 |
| Read and filter | Keyword searches include email addresses |
| Read and sort | The administrator can sort by email in either direction |
| Write | Also grant the **Edit profile** action. Without read access, the administrator can enter a new address but cannot see the current one |

In **Menus**, select the field count on the **Community users** row to review the actions declared in code. Select a checkmark to view and copy the permission key, such as `bbs.users.email.read`.

### Declare restricted fields

The [user handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/users.go) declares which actions are available for email. In `routes/admin.go`, the community users menu assigns `UserFields` to `Fields`.

```go
var UserFields = []admin.FieldPermission{
    {Name: "email", Title: "邮箱", Read: true, Write: true, Filter: true, Sort: true},
}
```

List only fields that need restrictions. Filtering, sorting and exporting require read access. Importing requires write access. This declaration omits `Export`, so a role cannot grant permission to export email.

- **Standard resources** declare `Fields` in `Resources`. The package checks requests and removes unreadable fields from responses.
- **Custom handlers** apply the checks directly. The [user list](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/list.go) calls `admin.AllowField(UserFields, "email", "filter", "bbs.users", me.CanAll)` before adding email to the search columns. Check `sort`, `read` and `write` separately when sorting, returning records and updating profiles.

## Register menus and endpoints

Simple passes menus, resources and the API catalog to the package in [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go). The application defines its admin routes in [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go).

For standard CRUD, the [generator](./generator.md) appends an entry to `Resources`. For custom actions, declare a button in `Menus` and bind the endpoint to its permission in `Admin`. The **Pin** action combines the menu key `bbs.topics` and the button key `pin`.

```go
allow(bbs.Patch("/topics/{id}/pin", community.Update("topics", "pin")), "bbs.topics.pin")
```

The `bbs` group sets the `/admin/bbs` prefix and authenticates the administrator. Run `go run . admin:inspect --permission=bbs.topics.pin` and look for `PATCH /admin/bbs/topics/{id}/pin`. See [API checks](./api.md) for more examples.

## Add the package to an existing Laravel Go application

Simple already registers the package. For a separate application, the current example uses Go 1.27+ and Laravel Go v0.7.0. To develop against a local checkout, place the package next to the application and run these commands from the application root.

```sh
go mod edit -replace github.com/dawnim/laravel-go-server=../laravel-go-server
go get github.com/dawnim/laravel-go-server
```

Import `admin "github.com/dawnim/laravel-go-server"` in `bootstrap/app.go`. Add `admin.New(...)` to the `Packages` list in `Options()`, keeping the packages you already use.

```go
Packages: []laravel.Package{
    admin.New(func(a *admin.Admin) {
        a.Application = Options
    }),
},
```

Use [Simple’s environment example](https://github.com/dawnim/laravel-simple/blob/main/.env.example) to configure the database, cache, queue, `ADMIN_USERNAME` and `ADMIN_PASSWORD`. If you enable Reverb, set its app key and secret first. Run `go run . key:generate` if the new application has no `APP_KEY`.

```sh
go run . migrate --seeder admin:defaults
```

The seeder creates the administrator, a technical department, an engineer position and a test role. The test role receives site-wide access and all permissions registered at creation. Create separate roles for your team. Remove the local `replace` directive and pin a package version before release.
