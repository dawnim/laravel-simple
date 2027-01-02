# Schema synchronization

`migrate` runs pending migrations. `admin:schema check` compares the live database with the target schema and can detect a missing column or index even when the migration history is current. `admin:schema sync` applies supported changes and checks the result again.

**Schema snapshots contain schema definitions and migration history only.** Use your operations tooling to back up and restore production data.

## Refresh snapshots after a schema change

During development, edit the original create-table migration for changes to an existing table. Give each new table its own migration. `migrate` skips migrations that have already run. For example, adding an index to the original topics migration creates the index on a fresh install, but your existing development database still needs the change.

Run these commands from the application root in development or test.

```sh
go run . migrate
go run . admin:schema snapshot
go run . admin:schema check --json
```

`snapshot` loads any existing schema baseline into a temporary database, runs the migrations and writes `database/schema/<connection>-<dialect>.json`. An index added manually to your development database will be missing from this snapshot. Declare the intended structure in a migration.

| Setting | How to use it |
| --- | --- |
| Database engine | Simple keeps separate snapshots for MariaDB, MySQL, PostgreSQL and SQLite, such as `default-mariadb.json`. Generate each snapshot against its own engine |
| Temporary database | SQLite runs in memory. Other engines require permission to create and drop a temporary database |
| Named connections | Set `--database=reporting` for a configured connection. Use the same connection when generating, checking and syncing |
| Third-party tables | Set `ADMIN_SCHEMA_KEEP=partner_events,external_jobs` to exclude the named tables from checks and synchronization. Snapshots still include all migrations |

Simple sets `a.Application = Options` in [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) and embeds snapshots in the executable via [schema.Dumps](https://github.com/dawnim/laravel-simple/blob/main/database/schema/schema.go). Track snapshots with the migrations and rebuild the application after updating them.

## Review differences

`check` reads migration history, tables, columns, indexes, comments and constraints. In the JSON report, `count` gives the number of differences. Each entry in `changes` includes the current definition (`current`), expected definition (`target`) and risk level (`risk`). Review the proposed SQL in `statements` when available.

| Risk | Examples | Action |
| --- | --- | --- |
| `additive` | A missing table, a column that can be added directly or a regular index | `sync` applies these changes by default |
| `destructive` | Dropping a column, changing its type or adding a unique index | Review the SQL before opting in with `--prune` |
| `manual` | Different migration histories or a change the current engine cannot apply automatically | Check the migration history and write a separate migration if necessary |

To add a missing index on the topics table, limit the check and sync to that table. Then check the entire database.

```sh
go run . admin:schema check --tables=bbs_topics --json
go run . admin:schema sync --tables=bbs_topics
go run . admin:schema check --strict
```

`--tables` accepts a comma-separated list of names for `check` and `sync` only. If the migration history differs from the snapshot, `sync` stops. Verify the application version and `migrate:status` before applying missing migrations.

## Deploy to production

If you are upgrading a v1.1.1 community, follow the [points migration steps](./operations.md#points-upgrade) to stop old writers and reconcile the existing ledger first.

Run the upgrade on one machine using the new executable. Review migration status first, then check the live schema.

```sh
./app migrate:status
./app migrate --force
./app admin:schema check --json
```

If the report still shows missing tables or indexes, verify the SQL and the affected tables. This example limits synchronization to forum topics and posts.

```sh
./app admin:schema check --tables=bbs_topics,bbs_posts --json
./app admin:schema sync --tables=bbs_topics,bbs_posts --force
./app admin:schema check --strict
```

`check --strict` exits with code `3` if it finds differences. A successful `sync` also exits with `3` if differences remain. Your CI pipeline can use this status to block a release.

::: warning Destructive changes in production
`--force` allows synchronization in production. `--prune` authorizes **every** executable destructive change within the selected scope and can cause data loss. Review the SQL with the same table selection and verify that you can restore the backup. If a rename appears as a drop and an addition, write a separate migration to preserve the existing data. MariaDB and MySQL may commit some changes before an interruption. Check the live schema again before retrying.
:::

[Schema command source](https://github.com/dawnim/laravel-go-server/blob/main/commands/schema.go)
