# 数据库迁移

- [简介](#introduction)
- [生成迁移](#generating-migrations)
- [迁移结构](#migration-structure)
    - [框架表](#framework-tables)
    - [更改已运行的迁移](#changing-a-migration-that-has-run)
    - [在没有事务的情况下运行迁移](#running-a-migration-without-a-transaction)
    - [支持多种数据库](#supporting-several-databases)
- [运行迁移](#running-migrations)
    - [创建尚不存在的数据库](#creating-a-missing-database)
    - [检查哪些迁移已运行](#checking-which-migrations-have-run)
    - [重建数据库](#rebuilding-the-database)
    - [选择连接](#choosing-a-connection)
    - [在生产环境中运行迁移](#running-migrations-in-production)
- [注册迁移](#registering-migrations)
    - [包迁移](#package-migrations)
- [合并迁移](#squashing-migrations)
- [测试](#testing)

<a name="introduction"></a>
## 简介

迁移相当于数据库结构的版本控制。团队用代码描述并共享表结构。如果同事拉取代码后，你还需要提醒对方手动给本地数据库添加某一列，这正是迁移要解决的问题。

每次迁移都是`database/migrations`中的一个 Go 函数，它使用[数据库结构构造器](schema.md)或 SQL 更改您的架构。 Laravel 将其运行的每个迁移记录在`migrations`表中，因此`migrate`命令仅运行数据库未见过的迁移。迁移会编译到应用程序的二进制文件中，因此部署的服务器无需源文件即可运行它们。

<a name="generating-migrations"></a>
## 生成迁移

您可以使用`make:migration`命令来生成迁移。它在`database/migrations`中写入一个文件，其名称以当前 UTC 时间开头，因此您的迁移按照您创建它们的顺序运行：

```shell
laravel make:migration create_posts_table
```

该命令还将新迁移添加到`database/migrations/migrations.go`中的`All`列表中，这就是您的应用程序找到它的方式。要了解有关该列表的更多信息，请查看[登记迁移](#registering-migrations)部分。

`make:migration`使用迁移的名称来猜测该表以及迁移是否创建它。诸如`create_posts_table`或`create_posts`之类的名称以具有`id`和时间戳的新`posts`表开始迁移，而诸如`add_slug_to_posts_table`之类的名称以空的`schema.Alter`或`posts`开始迁移，在最后的`_to_`、`_from_`或`_in_`之后采用表名称。

如果名称没有说明哪个表，则生成的迁移将从空开始。您也可以自己命名表，`--create=posts`代表新表，`--table=posts`代表现有表：

```shell
laravel make:migration add_featured_flag --table=posts
```

<a name="migration-structure"></a>
## 迁移结构

每个迁移都是一个接受上下文并返回错误的函数，Laravel 在每个数据库上调用它一次。 `make:migration`为迁移后的函数命名，因此`create_posts_table`变为`createPostsTable`。例如，此迁移创建一个带有[数据库结构构造器](schema.md)的`posts`表，该表为 PostgreSQL、MySQL、MariaDB 或 SQLite 编写正确的 SQL：

```go
// database/migrations/2026_11_10_120000_create_posts_table.go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "published_at")
	})
}
```

要查看您可能添加到表中的每个列类型、索引和约束，请查看[模式构建器指南](schema.md)。迁移还可以像应用程序的其余部分一样查询数据库，使用[`db.Exec`](database.md#running-queries)、[查询构造器](queries.md)或[模型](models.md)，例如为现有行填充新列。

Laravel 在单个事务中运行每个迁移及其在`migrations`表中的条目，该事务由迁移的`ctx`携带。您使用`ctx`运行的每个模式构建器调用、查询和模型写入都会加入该事务。在 PostgreSQL 和 SQLite 上，失败的迁移会干净地回滚，而不会留下部分架构更改，因此您可以修复迁移并再次运行`migrate`。

MySQL 和 MariaDB 每当运行更改表的语句（例如`CREATE TABLE`）时都会提交事务，因此这些数据库上的失败迁移可能会保留应用其较早的语句。为了避免 MySQL 和 MariaDB 上的半应用迁移，请将每个表更改保留在其自己的迁移中。

<a name="framework-tables"></a>
### 框架表

Laravel 的一些数据库驱动程序将其数据保存在您很少更改的表中，例如`database`缓存存储的`cache`表或`database`队列驱动程序的`jobs`表。您可以直接将驱动程序的迁移助手传递为`database/migrations/migrations.go`中的`Run`，而不是在应用程序中写出每个驱动程序的列：

```go
// database/migrations/migrations.go
package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

var All = []db.Migration{
	{Name: "0001_01_01_000001_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables},
}
```

| 帮手 | 创造 |
| --- | --- |
| `auth.CreateTokensTable` | [个人访问令牌](api-authentication.md#the-tokens-table)表 |
| `cache.CreateTables` | [缓存存储的](cache.md#the-database-store)`cache`和`cache_locks`表 |
| `feature.CreateTable` | [特色旗舰店](feature-flags.md#the-features-table)`features`表 |
| `queue.CreateTables` | [队列的](queues.md#the-jobs-table)、`jobs`、`failed_jobs`、`job_batches`、`job_batch_jobs`表 |
| `session.CreateTable` | [会话驱动程序](session.md#the-database-session-table)`sessions`表 |
| `workflow.CreateTables` | [工作流程存储后端的](workflows.md#the-workflow-tables)五个`workflow_*`表 |

如果您想稍后自定义其中一个表，例如添加索引或列，请在运行后编写新的正向迁移。

<a name="changing-a-migration-that-has-run"></a>
### 更改已运行的迁移

迁移仅向前运行：没有`down`功能或回滚命令。在生产中回滚架构更改通常是不安全的，因为删除表或列可能会丢失实时数据。要更改或撤消早期迁移在实时应用程序中所做的操作，请编写一个新的迁移，例如删除早期迁移添加的列的迁移：

```go
// database/migrations/2026_11_12_090000_drop_posts_published_at.go
func dropPostsPublishedAt(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.DropColumn("published_at")
	})
}
```

Laravel 通过`All`中的条目指定的`Name`来跟踪每次迁移，其中`make:migration`设置为不带`.go`的文件名。一旦迁移在共享或生产环境中运行，切勿对其进行编辑或重命名：已编辑的迁移将不会再次运行，而重命名的迁移将再次运行。

> [!NOTE]
> 在本地开发过程中，在您的应用程序启动之前或部署新的迁移之前，您可以直接编辑表的现有迁移并运行[`migrate:fresh`](#rebuilding-the-database)从头开始重建本地数据库。

<a name="running-a-migration-without-a-transaction"></a>
### 在没有事务的情况下运行迁移

有些语句无法在事务内运行，例如在 PostgreSQL 上构建的[`Online`](schema.md#changing-large-tables)索引，并且大型回填通常需要批量提交，而不是保持一个长事务打开。要在没有自动事务的情况下运行迁移，请在`All`中的条目上设置`NoTransaction`：

```go
// database/migrations/migrations.go
var All = []db.Migration{
	// ...
	{Name: "2026_11_10_160000_index_posts_slug", Run: indexPostsSlug, NoTransaction: true},
}
```

那么迁移的`ctx`携带的是连接池而不是事务。例如，此迁移在 PostgreSQL 上构建索引，而不阻止写入`posts`：

```go
// database/migrations/2026_11_10_160000_index_posts_slug.go
func indexPostsSlug(ctx context.Context) error {
	// A failed concurrent build leaves an invalid index behind, so drop it before trying again.
	if _, err := db.Exec(ctx, "drop index concurrently if exists posts_slug_index"); err != nil {
		return err
	}

	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Index("slug").Online()
	})
}
```

每个语句立即提交，一旦函数返回`nil`，Laravel 就会记录迁移。如果没有事务的迁移中途失败，则已运行的语句将保持应用状态，下一个`migrate`将再次从顶部运行整个迁移。编写这些迁移，以便它们可以安全地运行两次，例如上面的`if exists`。

<a name="supporting-several-databases"></a>
### 支持多种数据库

虽然大多数应用程序都针对单个数据库，但[包](#package-migrations)通常会提供需要在应用程序使用的任何数据库上运行的迁移。模式构建器会为您翻译可移植的模式定义，但 Laravel 将您传递给`db.Exec`的 SQL 完全按照您编写的方式发送。当迁移需要对某个数据库进行SQL时，请用`db.From(ctx).Dialect()`检查连接的方言：

```go
// database/migrations/2026_11_11_090000_index_published_posts.go
func indexPublishedPosts(ctx context.Context) error {
	var query string

	switch db.From(ctx).Dialect() {
	case db.Postgres, db.SQLite:
		query = "create index posts_published_at_index on posts (published_at) " +
			"where published_at is not null"
	case db.MySQL, db.MariaDB:
		// MySQL and MariaDB have no partial indexes, so they index every row.
		query = "create index posts_published_at_index on posts (published_at)"
	}

	_, err := db.Exec(ctx, query)

	return err
}
```

<a name="running-migrations"></a>
## 运行迁移

要运行所有尚未运行的迁移，请使用`migrate`命令：

```shell
laravel migrate
```

`migrate`第一次创建`migrations`表，然后按名称顺序运行待执行的迁移。如果迁移失败，`migrate`停止并打印数据库的错误以及导致该错误的 SQL。之前的迁移保持应用状态，因此一旦修复失败的迁移，请再次运行`migrate`以运行其余部分。

<a name="creating-a-missing-database"></a>
### 创建尚不存在的数据库

在新机器上，`DATABASE_URL`可能会命名一个尚不存在的数据库。在 PostgreSQL、MySQL 和 MariaDB 上，`migrate`和`migrate:fresh`提供创建它，或者您可以不询问而通过`--force`创建它。 Laravel 使用 URL 的凭据进行连接，因此 URL 的用户必须具有创建数据库的权限。

只要文件的目录存在，SQLite 就会在应用程序第一次打开它时自行创建数据库文件，如[数据库指南](database.md#sqlite)所示。

<a name="checking-which-migrations-have-run"></a>
### 检查哪些迁移已运行

`migrate:status`列出每个迁移以及是否已运行。每次运行`migrate`时，它运行的迁移共享一个批次号：

```text
Migration                                Batch  Status
2026_09_01_120000_create_audits_table    1      ran, not registered
2026_10_20_090000_create_teams_table     1      ran
2026_10_21_110000_add_team_to_users             pending, out of order
2026_10_27_143000_create_posts_table     2      ran
2026_10_28_101500_create_comments_table         pending
```

`pending, out of order`标记比已运行的迁移更早的待定迁移，例如从另一个分支合并的迁移，并且`migrate`仍将运行它。 `ran, not registered`标记数据库已运行的迁移，但`All`不再列出，通常是因为您重命名或删除了它。

当`database/migrations`有`All`未列出的迁移文件时，例如您手动添加的文件，`migrate:status`会警告您，因为`migrate`只有在您将其添加到`All`后才会运行它。

<a name="rebuilding-the-database"></a>
### 重建数据库

在本地开发期间，您可能希望从头开始重建数据库。 `migrate:fresh`命令删除数据库中的每个表和视图，然后从头开始运行所有迁移。在 PostgreSQL 上，它还会删除搜索路径上模式中的函数、过程、自定义类型（包括枚举）、域和序列，同时保持已安装的扩展（例如`citext`）及其对象完好无损：

```shell
laravel migrate:fresh
```

`migrate:fresh`删除数据库中的每个表，包括没有迁移创建的表，因此不要针对其他应用程序共享的数据库运行它。

要在重建数据库后立即用行填充数据库，请传递`--seed`来运行[数据填充器](seeding.md)，或传递`--seeder=posts`来按名称运行一个数据填充器：

```shell
laravel migrate:fresh --seed
```

<a name="choosing-a-connection"></a>
### 选择连接

迁移在您的默认数据库（名称为`DATABASE_URL`）上运行，除非您将名称为[另一个连接](database.md#using-more-than-one-database)的`--database`传递给`migrate`、`migrate:fresh`或`migrate:status`，例如报告数据库：

```shell
laravel migrate --database reporting
```

迁移的`ctx`带有该连接，因此模式构建器和迁移中的`db.Exec`调用也以它为目标。每个连接都保留自己的`migrations`表，因此每个数据库都会记录其运行的迁移。

<a name="running-migrations-in-production"></a>
### 在生产环境中运行迁移

由于迁移可能会更改或删除生产数据，因此每当`APP_ENV`为`production`或未设置时，`migrate`和`migrate:fresh`都会要求确认。传递`--force`即可在没有提示的情况下运行，例如在部署脚本中。如果没有`--force`，没有终端来回答提示的部署脚本将失败而不是迁移。在服务器上，直接运行编译好的二进制文件，而不是`laravel`：

```shell
./app migrate --force
```

当您部署到多个服务器时，请从单个服务器或部署步骤运行`migrate`。如果两台服务器同时运行它，`migrate`在运行时会持有数据库锁，因此每个迁移仍然只运行一次。

> [!NOTE]
> 当您在[Laravel Cloud](https://laravel.com/cloud)上部署时，将`./app migrate --force`放入您的部署命令中。无论您拥有多少实例，云每次部署都会运行一次它们，因此您无需自己协调。

<a name="registering-migrations"></a>
## 注册迁移

Go 无法在运行时发现目录中的函数，因此`database/migrations/migrations.go`在`All`中列出您的迁移，`make:migration`将每个新迁移添加到列表的末尾：

```go
// database/migrations/migrations.go
package migrations

import "go.laravel.com/db"

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "2026_11_10_120000_create_posts_table", Run: createPostsTable},
	{Name: "2026_11_10_160000_index_posts_slug", Run: indexPostsSlug, NoTransaction: true},
}
```

新应用程序将列表传递给`bootstrap/app.go`中的 Laravel，因此`All`中的每个迁移都会自动运行：

```go
return laravel.Options{
	// ...
	Migrations: migrations.All,
}
```

`migrate`按照名称顺序运行迁移，无论它们在`All`中的顺序如何，因此您从另一个分支合并的迁移可能会出现在列表中的任何位置。如果两个迁移共享一个名称，`migrate`将拒绝运行。

<a name="package-migrations"></a>
### 包迁移

包可以发送自己的迁移，例如计费包存储发票的表，并从其[`Register`方法](packages.md#the-register-method)添加它们。 Laravel 按名称顺序与应用程序的迁移一起运行包迁移：

```go
func (b *Billing) Register(app *laravel.Registrar) error {
	app.Migrations(migrations.All...)

	return nil
}
```

该包将其迁移保留在自己的`migrations`包中，该包具有与您的应用程序类似的`All`列表。要了解更多信息，请查看[包开发指南中有关迁移的部分](packages.md#migrations)。

<a name="squashing-migrations"></a>
## 合并迁移

当您构建应用程序时，您的`database/migrations`目录可能会收集数百个迁移，每个新数据库（包括您的测试数据库）都必须运行这些迁移。如果您愿意，您可以使用`schema:dump`命令将迁移压缩到单个 SQL 文件中：

```shell
laravel schema:dump

# Dump the database schema and delete the migrations it holds...
laravel schema:dump --prune
```

当您运行此命令时，Laravel 会将数据库的架构及其`migrations`表中的行写入`database/schema/<connection>-schema.sql`。对于默认连接，此文件为`database/schema/default-schema.sql`（或当`DB_CONNECTION`选择名为[连接](database.md#using-more-than-one-database)时为`<name>-schema.sql`）。通过`--database`转储不同的连接，通过`--path`将文件写入其他位置，或通过`--without-migration-data`省略`migrations`表行。

传递`--prune`将删除`database/migrations`中的迁移文件（保留`migrations.go`和任何`_test.go`文件）并清空`All`，以便包继续编译。

当您在`migrations`表为空的数据库（例如新数据库或`migrate:fresh`之后）运行`migrate`时，Laravel 首先加载连接的模式文件，然后运行自转储以来添加的任何迁移。 `migrate:status`从表中省略压缩迁移并将它们总结为一行：

```text
Migration                              Batch  Status
2026_11_20_090000_add_avatar_to_users         pending

42 migrations are squashed into the schema dump.
```

新应用程序将`database/schema`嵌入`database/schema/schema.go`中，并将其传递给`bootstrap/app.go`中的 Laravel，因此仅运行编译的二进制文件的服务器仍然可以从转储中构建新数据库：

```go
return laravel.Options{
	// ...
	Migrations: migrations.All,
	Schema:     schema.Dumps,
}
```

转储架构后重建二进制文件，就像添加迁移后一样。如果连接不存在嵌入式转储，Laravel 会从磁盘读取`database/schema/<connection>-schema.sql`。您可以将`--schema-path`传递给`migrate`或`migrate:fresh`来加载特定文件，或者传递`--schema-only`来加载架构而不运行待执行的迁移。

您应该将架构文件提交到源代码管理，以便团队中的其他开发人员可以快速创建应用程序的初始数据库结构。

您的测试也会加载默认连接的架构文件。如果您的测试使用与本地开发不同的数据库驱动程序，例如在 PostgreSQL 上开发时使用 SQLite，请在`bootstrap/app.go`中定义专用的[连接](database.md#defining-more-connections)，以便它获得自己的模式文件：

```go
// bootstrap/app.go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Connections = map[string]config.Connection{
		"testing": {
			URL: env.String("TESTING_DATABASE_URL", "sqlite:database/testing.sqlite"),
		},
	}
}
```

在[`.env.testing`](testing.md#configuring-your-tests)中选择该连接：

```ini
DB_CONNECTION=testing
```

然后转储两个连接，以便`laraveltest.RefreshDatabase`将`database/schema/testing-schema.sql`加载到每个测试数据库中：

```shell
laravel schema:dump
laravel migrate --database=testing
laravel schema:dump --database=testing --prune
```

> [!WARNING]
> 迁移压缩支持 PostgreSQL、MySQL、MariaDB 和 SQLite，并使用数据库的命令行客户端（`pg_dump`和`psql`、`mysqldump`和`mysql`或`sqlite3`）。在任何转储或加载架构的计算机上安装客户端，包括 CI 和生产服务器。内存中的 SQLite 测试数据库直接加载架构文件，无需客户端。

<a name="testing"></a>
## 测试

要在测试之前运行迁移，请在构建测试客户端时传递[`laraveltest.RefreshDatabase`](testing.md#refreshing-the-database)，就像新应用程序一样。 Laravel 会在运行之间保留迁移的测试数据库，并在代码或模式文件发生更改时从您的[模式文件](#squashing-migrations)和每次迁移中重建它，因此您不需要自己迁移测试数据库。
