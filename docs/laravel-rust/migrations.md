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
    - [添加迁移后重建](#rebuilding-after-adding-a-migration)
    - [包迁移](#package-migrations)
- [合并迁移](#squashing-migrations)
- [测试](#testing)

<a name="introduction"></a>
## 简介

迁移相当于数据库结构的版本控制。团队用代码描述并共享表结构。如果同事拉取代码后，你还需要提醒对方手动给本地数据库添加某一列，这正是迁移要解决的问题。

每个迁移都是`database/migrations`中的Rust文件，它使用[模式构建器](schema.md)或SQL更改您的架构。 Laravel 将其运行的每个迁移记录在`migrations`表中，因此`migrate`命令仅运行数据库未见过的迁移。迁移会编译到应用程序的二进制文件中，因此部署的服务器无需源文件即可运行它们。

<a name="generating-migrations"></a>
## 生成迁移

您可以使用`make:migration`命令来生成迁移。它在`database/migrations`中写入一个文件，其名称以当前 UTC 时间开头，因此您的迁移按照您创建它们的顺序运行：

```shell
laravel make:migration create_posts_table
```

`make:migration`从迁移名称推断目标表和操作。诸如`create_posts_table`或`create_posts`之类的名称将一个带有`id`和时间戳的新`posts`表搭建起来，而诸如`add_slug_to_posts_table`之类的名称则通过在最后的`_to_`、`_from_`或`_in_`之后提取表名来搭建`alter("posts", ..)`块。

如果无法从名称推断出该表，则生成的迁移将从空开始。您还可以明确指定表，对于新表使用`--create=posts`，对于现有表使用`--table=posts`。

<a name="migration-structure"></a>
## 迁移结构

每个迁移都定义了一个公共`migrate`函数，Laravel 对每个数据库执行一次。例如，此迁移使用[模式构建器](schema.md)创建`posts`表，自动为 PostgreSQL、MySQL、MariaDB 或 SQLite 生成相应的 SQL：

```rust
// database/migrations/2026_10_27_143000_create_posts_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("posts", |table| {
            table.id();
            table.foreign_id("user_id").constrained().cascade_on_delete();
            table.string("title");
            table.timestamp("published_at").nullable();
            table.timestamps();

            table.index(["user_id", "published_at"]);
        })
        .await
}
```

要查看表蓝图上可用的每个列类型、索引和约束，请查看[架构生成器](schema.md)指南。迁移还可以使用与应用程序其余部分相同的[查询接口](database.md#raw-queries)执行查询，例如运行`db::query!`来回填新列。由于`migrate`在您的应用程序上下文中运行，因此`config()`和容器服务也可用。

当`migrate`接受`&mut AnyTransaction<'_>`时，Laravel 会将您的迁移及其在`migrations`表中的条目包装在单个事务中。在 PostgreSQL 和 SQLite 上，失败的迁移会干净地回滚，而不会留下部分架构更改，因此您可以修复文件并重新运行`migrate`。在迁移连接上执行的任何查询都会自动参与事务。

每当 DDL 语句（例如`CREATE TABLE`）运行时，MySQL 和 MariaDB 都会发出隐式提交，因此这些引擎上的失败迁移可能会应用较早的语句。为了避免 MySQL 和 MariaDB 上的半应用迁移，请将每个表更改保留在其自己的迁移文件中。

<a name="framework-tables"></a>
### 框架表

Laravel 的一些数据库驱动程序将其数据保存在您很少更改的表中，例如`database`缓存存储的`cache`表或`database`队列驱动程序的`jobs`表。您可以通过仅包含驱动程序宏的迁移来创建这些表，而不是将每个驱动程序的架构复制到应用程序中：

```rust
// database/migrations/0001_01_01_000001_create_cache_table.rs
laravel::cache::tables!();
```

| 宏 | 创造 |
| --- | --- |
| `laravel::cache::tables!()` | [缓存存储的](cache.md#the-database-store)`cache`和`cache_locks`表 |
| `laravel::feature::table!()` | [特色旗舰店](feature-flags.md#the-features-table)`features`表 |
| `laravel::queue::tables!()` | [队列的](queues.md#the-jobs-table)、`jobs`、`failed_jobs`、`job_batches`、`job_batch_jobs`表 |
| `laravel::session::table!()` | [会话驱动程序](session.md#the-database-session-table)`sessions`表 |
| `laravel::workflow::tables!()` | [工作流程存储后端的](workflows.md#the-workflow-tables)五个`workflow_*`表 |

每个宏定义了迁移的`migrate`函数并在事务中运行它。如果您想稍后更改其中一个表，例如重命名它或添加列，请将宏替换为其指南显示的迁移并进行编辑。已运行的迁移不会再次运行，因此请对新迁移中已存在的表进行更改。

<a name="changing-a-migration-that-has-run"></a>
### 更改已运行的迁移

迁移是仅向前的：没有`down`功能或回滚命令。在生产中回滚架构更改通常是不安全的，因为删除表或列可能会丢失实时数据，因此在实时应用程序中修改或撤消先前的迁移是通过编写新的前向迁移来完成的（例如删除之前添加的列）：

```rust
// database/migrations/2026_11_02_090000_drop_posts_published_at.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .alter("posts", |table| {
            table.drop_column("published_at");
        })
        .await
}
```

Laravel 通过文件名跟踪每次迁移（不带`.rs`）。一旦迁移在共享或生产环境中运行，切勿对其进行编辑或重命名：已编辑的迁移将不会再次运行，而重命名的迁移将再次运行。

> [!NOTE]
> 在本地开发过程中，在应用程序启动之前（或者部署新的迁移之前），您可以直接修改表的现有迁移并运行[`migrate:fresh`](#rebuilding-the-database)从头开始重建本地数据库。

<a name="running-a-migration-without-a-transaction"></a>
### 在没有事务的情况下运行迁移

有些语句无法在事务内部执行，例如 PostgreSQL 上构建的[`online`](schema.md#changing-large-tables)并发索引，并且大数据回填通常需要批量提交，而不是保存单个长时间运行的事务。要选择退出自动事务，请接受`&AnyConnection`而不是`&mut AnyTransaction<'_>`：

```rust
// database/migrations/2026_10_27_160000_index_posts_slug.rs
use laravel::db::AnyConnection;

pub async fn migrate(db: &AnyConnection) -> laravel::Result<()> {
    // A failed concurrent build leaves an invalid index behind, so drop it before trying again.
    db.query("DROP INDEX CONCURRENTLY IF EXISTS posts_slug_index").statement().await?;

    db.schema()
        .alter("posts", |table| {
            table.index("slug").online();
        })
        .await?;

    Ok(())
}
```

每条语句都会立即提交，一旦`migrate`返回`Ok(())`，Laravel 就会记录迁移。如果非事务性迁移中途失败，已经运行的语句仍然适用，并且下一个`migrate`运行将从顶部开始执行该文件，因此将这些迁移编写为幂等的（例如使用上面的`IF EXISTS`）。

<a name="supporting-several-databases"></a>
### 支持多种数据库

虽然大多数应用程序都针对单个数据库引擎，但包通常会提供需要在应用程序使用的任何数据库上运行的迁移。模式生成器为您转换可移植的模式定义，而原始 SQL 则按书面形式发送。当迁移需要引擎特定的SQL时，在`tx.driver()`上分支：

```rust
// database/migrations/2026_10_28_090000_index_published_posts.rs
use laravel::db::{AnyTransaction, Driver};

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    // MySQL and MariaDB have no partial indexes, so they index every row...
    let sql = match tx.driver() {
        Driver::Postgres | Driver::Sqlite => {
            "CREATE INDEX posts_published_at_index ON posts (published_at) WHERE published_at IS NOT NULL"
        }
        Driver::MySql | Driver::MariaDb => {
            "CREATE INDEX posts_published_at_index ON posts (published_at)"
        }
    };

    tx.query(sql).statement().await?;

    Ok(())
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

在新机器上，您的配置可能指向尚不存在的数据库。在PostgreSQL、MySQL、MariaDB上，`migrate`和`migrate:fresh`提示自动创建，或者通过`--force`不提示创建。配置的数据库用户必须具有创建数据库的权限。

当连接 URL 以`?mode=rwc`结尾时，SQLite 会自行创建数据库文件，如[数据库指南](database.md#sqlite)所示。

<a name="checking-which-migrations-have-run"></a>
### 检查哪些迁移已运行

`migrate:status`列出每个迁移以及是否已运行。每次运行`migrate`时，它运行的迁移共享一个批次号：

```text
Migration                                  Batch  Status
2026_09_01_120000_create_audits_table      1      ran, not registered
2026_10_20_090000_create_teams_table       1      ran
2026_10_21_110000_add_team_to_users               pending, out of order
2026_10_27_143000_create_posts_table       2      ran
2026_10_28_101500_create_comments_table           pending
```

`pending, out of order`表示待处理的迁移，其时间戳早于已经运行的迁移（例如从另一个分支合并的迁移）； `migrate`依然会执行。 `ran, not registered`表示数据库中记录的迁移不再存在于您的应用程序中，通常是因为其文件被重命名或删除。

在您[压制你的迁移](#squashing-migrations)之后，模式转储中的迁移不再有文件。 `migrate:status`将它们排除在列表之外，并在其下方的一行上进行计数，例如`42 migrations are squashed into the schema dump.`

<a name="rebuilding-the-database"></a>
### 重建数据库

在本地开发期间，您可能希望从头开始重建数据库。 `migrate:fresh`命令删除数据库中的每个表和视图，然后从头开始运行所有迁移：

```shell
laravel migrate:fresh
```

`migrate:fresh`删除数据库中的所有表，包括在 Laravel 迁移之外创建的表，因此避免针对与其他应用程序共享的数据库运行它。在 PostgreSQL 上，它还会删除搜索路径上模式中的函数、过程、自定义类型（包括枚举）、域和序列，同时保持已安装的扩展（例如`citext`）及其对象完好无损。

要在重建数据库后立即数据填充数据库，请传递`--seed`来运行[默认数据填充器](seeding.md)，或传递`--seeder=posts`来运行特定的数据填充器：

```shell
laravel migrate:fresh --seed
```

<a name="choosing-a-connection"></a>
### 选择连接

除非您将`--database`传递给`migrate`、`migrate:fresh`或`migrate:status`，否则迁移将针对您的默认连接运行。当命令运行时，该连接也会成为默认连接，因此迁移内的原始`db::query!`调用也会自动将其作为目标：

```shell
laravel migrate --database reporting
```

<a name="running-migrations-in-production"></a>
### 在生产环境中运行迁移

由于迁移可能会更改或删除生产数据，因此每当`APP_ENV`为`production`或未设置时，`migrate`和`migrate:fresh`都会要求确认。传递`--force`即可在没有提示的情况下运行，例如在部署脚本中（在服务器上，直接调用编译的二进制文件而不是`laravel`）：

```shell
./app migrate --force
```

跨多个服务器部署时，从单个服务器或部署步骤运行`migrate`。由于`migrate`不获取分布式锁，因此从多个实例并发运行它可能会导致两个服务器同时执行相同的迁移。

> [!NOTE]
> 在[Laravel Cloud](https://laravel.com/cloud)上部署时，部署命令会在每次部署时自动运行一次，因此您无需自行协调。

<a name="registering-migrations"></a>
## 注册迁移

新应用程序将其`database/migrations`目录注册到`src/app.rs`中，因此您添加到其中的每个迁移都会自动运行：

```rust
use laravel::Application;
use laravel::foundation::ApplicationBuilder;

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_migrations(laravel::db::migrations!("database/migrations"))
        // ...
}
```

`migrations!`宏在编译时读取该目录，并将每个`.rs`文件直接嵌入其中。子目录不会被扫描，因此将所有迁移文件直接保留在`database/migrations`中。

<a name="rebuilding-after-adding-a-migration"></a>
### 添加迁移后重建

Cargo当您编辑现有迁移时会自动重新编译，但它不会自行检测新添加或删除的文件。您的应用程序的`build.rs`指示Cargo查看迁移目录：

```rust
// build.rs
fn main() {
    println!("cargo::rerun-if-changed=database/migrations");
}
```

如果您将迁移移动到其他目录，请更新`src/app.rs`和`build.rs`中的路径。

<a name="package-migrations"></a>
### 包迁移

包可以发送自己的迁移并在其[服务提供商的](packages.md#service-providers)`register`方法中注册它们。 Laravel 按文件名顺序与应用程序的迁移一起运行包迁移：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    app.migrations().add(laravel::db::migrations!("database/migrations"));
}
```

路径是相对于包的`Cargo.toml`的，包需要`build.rs`看`database/migrations`，如[包开发指南](packages.md#migrations)中所覆盖。

<a name="squashing-migrations"></a>
## 合并迁移

当您构建应用程序时，您可能会随着时间的推移积累越来越多的迁移。这可能会导致您的`database/migrations`目录保存数百个迁移，每个新数据库（包括您的测试数据库）都必须运行这些迁移。如果您愿意，您可以将迁移“压缩”到单个 SQL 文件中。首先，运行`schema:dump`命令：

```shell
laravel schema:dump

# Dump the current database schema and prune all existing migrations...
laravel schema:dump --prune
```

当您运行此命令时，Laravel 会将模式文件写入应用程序的`database/schema`目录，该目录以数据库连接命名，例如`database/schema/postgres-schema.sql`。该文件包含数据库的表、索引和其他对象，后面是`migrations`表中记录的行。通过`--path`将文件写入到不同的位置，或者如果您只想要没有`migrations`表行的模式，则通过`--without-migration-data`。

传递`--prune`会删除`database/migrations`中的`.rs`迁移文件，同时保持包迁移不变。

当您迁移尚未记录迁移的数据库时，Laravel 首先执行连接模式文件中的 SQL 语句，然后运行自转储以来添加的所有剩余迁移。 `migrate:fresh`在删除桌子后执行相同的操作。您可以通过`--schema-path`来加载不同的文件，或者通过`--schema-only`来加载模式而不运行待执行的迁移：

```shell
laravel migrate:fresh --schema-path=database/schema/archive-schema.sql
```

新的应用程序将`database/schema`与迁移一起嵌入到已编译的二进制文件中，以便仅运行您的二进制文件的服务器在修剪后仍然可以构建新的数据库。两个目录均在`src/app.rs`中注册并在`build.rs`中观看：

```rust
// src/app.rs
pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_migrations(laravel::db::migrations!("database/migrations"))
        .with_schema(laravel::db::schema!("database/schema"))
        // ...
}

// build.rs
fn main() {
    println!("cargo::rerun-if-changed=database/migrations");
    println!("cargo::rerun-if-changed=database/schema");
}
```

如果连接不存在嵌入模式文件，Laravel 会从磁盘读取`database/schema/<connection>-schema.sql`。

如果您的应用程序的测试使用与本地开发不同的数据库连接，也请转储该连接的模式文件，以便您的测试可以从中构建数据库：

```shell
laravel schema:dump
laravel schema:dump --database=testing --prune
```

您应该将架构文件提交到源代码管理，以便团队中的其他开发人员可以快速创建应用程序的初始数据库结构。

> [!WARNING]
> 迁移压缩支持 PostgreSQL、MySQL、MariaDB 和 SQLite，并使用数据库的命令行客户端（`pg_dump`和`psql`、`mysqldump`和`mysql`或`sqlite3`）。在任何转储或加载架构的计算机上安装客户端，包括 CI 和生产服务器。内存中的 SQLite 测试数据库直接加载架构文件，无需客户端。

<a name="testing"></a>
## 测试

要在每次测试之前自动运行迁移，请在构建测试应用程序时调用[`refresh_database`](testing.md#refreshing-the-database)。 Laravel 会缓存已迁移的架构，并在迁移文件发生更改时重新运行迁移。如果您有[压制了你的迁移](#squashing-migrations)，Laravel 首先加载架构文件，然后运行其后的迁移。
