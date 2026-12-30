# 数据库

- [简介](#introduction)
- [配置](#configuration)
    - [驱动](#drivers)
    - [SQLite](#sqlite)
    - [定义更多连接](#defining-more-connections)
    - [时间精度](#time-precision)
    - [驱动程序选项](#typed-options-and-session-policy)
- [运行查询](#raw-queries)
    - [执行 SELECT 查询](#running-a-select-query)
    - [运行插入、更新和删除语句](#running-insert-update-and-delete-statements)
    - [绑定值](#captured-bindings)
    - [将行映射到结构](#mapping-rows-to-structs)
    - [返回插入的 ID 和行](#typed-and-bulk-returning-writes)
    - [JSON 列](#json-collections-and-identifiers)
    - [枚举、UUID 和 IP 地址](#enums-and-ip-addresses)
    - [日期和时间戳](#dates-and-timestamps)
    - [小数](#decimals)
    - [流式传输结果](#scalars-streaming-and-multiple-results)
    - [处理错误](#metadata-errors-and-escaping)
- [事务](#transactions)
    - [处理死锁](#retrying-concurrency-failures)
    - [提交后工作](#after-commit-work-from-business-logic)
    - [自己管理事务](#managing-a-transaction-yourself)
- [使用多个连接](#driver-neutral-connections)
    - [作用域内的默认连接](#scoped-default-connections)
    - [在运行时添加连接](#laziness-and-dynamic-connections)
- [读写连接](#read-and-write-connections)
    - [防止跨请求的过时读取](#preventing-stale-database-reads)
- [监听查询](#query-diagnostics)
- [直接使用 SQLx](#native-sqlx-access)
- [测试](#testing)

<a name="introduction"></a>
## 简介

几乎每个现代 Web 应用程序都与数据库交互。 Laravel 构建于[SQLx](https://github.com/launchbadge/sqlx)之上，为 PostgreSQL、MySQL、MariaDB 和 SQLite 提供第一方支持，无论您是通过`db::query!`、链式[查询生成器](queries.md)还是[模型](models.md)使用原始 SQL。

大多数应用程序的查询将通过模型和查询生成器。本指南将逐步介绍配置数据库连接、使用事务和只读副本，以及在 SQL 本身最清晰的查询时编写原始 SQL。创建和修改表参见[数据库迁移](migrations.md)。

<a name="configuration"></a>
## 配置

数据库设置位于`src/config/database.rs`。新应用程序默认定义单个`postgres`连接。 `DB_CONNECTION`配置默认连接名称，`DATABASE_URL`配置其连接字符串：

```ini
DB_CONNECTION=postgres
DATABASE_URL=postgres://postgres@127.0.0.1/laravel
```

Laravel 从 URL 方案中选择驱动程序：`postgres://`、`mysql://`、`mariadb://`或`sqlite:`。虽然 MySQL 和 MariaDB 共享有线协议，但它们的 SQL 语法在某些地方有所不同，因此对 MariaDB 服务器使用`mariadb://`，以便查询生成器生成与 MariaDB 兼容的 SQL。

<a name="drivers"></a>
### 驱动

每个数据库驱动程序都通过`laravel-rust`上的Cargo功能启用，因此您的应用程序仅编译它使用的驱动程序。新应用程序启用`Cargo.toml`中的`database-postgres`。如需切换驱动程序或添加其他数据库引擎，请更新`Cargo.toml`中的功能列表：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["database-postgres", "database-sqlite"] }
```

| 特点 | 数据库 |
| --- | --- |
| `database-postgres` | PostgreSQL |
| `database-mysql` | MySQL and MariaDB |
| `database-sqlite` | SQLite |

如果没有驱动程序功能，`laravel::db`模块就不存在，数据库会话、缓存和队列驱动程序也无法运行。

<a name="sqlite"></a>
### SQLite

SQLite将整个数据库保存在一个文件中，无需单独的服务器来运行，从而方便本地开发和小型应用程序。要使用它代替 PostgreSQL，请将`Cargo.toml`中的`database-postgres`替换为`database-sqlite`，然后配置您的`.env`文件：

```ini
DB_CONNECTION=sqlite
DATABASE_URL=sqlite://storage/app/database.sqlite?mode=rwc
```

该路径相对于应用程序的根目录。 `mode=rwc`在首次使用时创建文件，前提是父目录已存在。

您还可以在URL中设置SQLite的[`journal_mode`](https://www.sqlite.org/pragma.html#pragma_journal_mode)、[`synchronous`](https://www.sqlite.org/pragma.html#pragma_synchronous)和`busy_timeout`（以毫秒为单位）。您省略的选项保留其默认值。例如，`wal`日志模式允许在另一个连接写入时继续读取：

```ini
DATABASE_URL=sqlite://storage/app/database.sqlite?mode=rwc&journal_mode=wal&synchronous=normal
```

<a name="defining-more-connections"></a>
### 定义更多连接

当您的应用程序与多个数据库（例如单独的报告数据库）对话时，请在`src/config/database.rs`中注册其他命名连接。从`Database::from_env(env)`开始，因此您的默认连接继续从环境中读取`DB_CONNECTION`、`DATABASE_URL`、`DB_MAX_CONNECTIONS`、`DB_TIME_PRECISION`和[读写](#read-and-write-connections)变量：

```rust
use laravel::config::database::{ConnectionConfig, Database};
use laravel::config::{self, Env};

#[config::section]
fn database(env: &Env) -> Database {
    let mut database = Database::from_env(env);

    database.add_connection(
        "reporting",
        ConnectionConfig::new(env.get("REPORTING_DATABASE_URL").unwrap_or_default())
            .max_connections(20),
    );

    database
}
```

默认情况下，每个连接维护一个最多包含 10 个打开连接的池。在高并发情况下，您可以将默认连接池大小提高为`DB_MAX_CONNECTIONS`，使所有应用程序实例的总连接数低于数据库服务器的连接限制：

```ini
DB_MAX_CONNECTIONS=20
```

对于其他连接，将`max_connections`链接到`ConnectionConfig`上，如上面`reporting`所示。查询最多等待 30 秒以从池中获取连接，然后返回错误。要调整池超时，请在`ConnectionConfig`上调用`acquire_timeout`、`idle_timeout`或`max_lifetime`，例如`.acquire_timeout(5.seconds())`。

Laravel 在第一个查询时延迟打开连接池，因此无法访问的数据库不会阻止您的应用程序启动，除非您自己的启动钩子查询它。

要在命名连接上运行查询，请参见[使用多个连接](#driver-neutral-connections)。

<a name="time-precision"></a>
### 时间精度

默认情况下，每个数据库连接存储时间戳、日期时间和微秒精度（6 位秒小数位）的时间，与 PostgreSQL 和 MySQL 支持的最大精度相匹配。在将时间值发送到数据库之前，Laravel 会将其截断为连接的精度，而不是让数据库对其进行舍入，并且默认情况下[模式构建器的](schema.md#column-types)时间列使用相同的精度。这样，在`laravel::now()`处写入的行永远不会向前舍入到未来，因此对直到`laravel::now()`的记录的查询总是能找到它。

要存储整秒，或从`0`到`6`的任何其他精度，请在`.env`文件中设置`DB_TIME_PRECISION`：

```ini
DB_TIME_PRECISION=0
```

对于其他连接，将`time_precision`链接到`src/config/database.rs`中的`ConnectionConfig`上：

```rust
database.add_connection(
    "legacy",
    ConnectionConfig::new("mysql://app@10.0.0.5/legacy").time_precision(0),
);
```

在迁移中自定义具有`.precision(n)`的列时，至少为其指定连接的精度。精度低于其连接的列会导致数据库对传入值进行舍入而不是截断它们，而精度较高的列仍然只接收截断为连接精度的值。

> [!NOTE]
> 如果您在已运行迁移的应用程序中更改`DB_TIME_PRECISION`，请编写新的迁移以使用`.precision(n).change()`更新现有时间列。

<a name="typed-options-and-session-policy"></a>
### 驱动程序选项

对于 TLS、Unix 套接字或其他不适合 URL 的设置，请从驱动程序的 SQLx 选项中在`src/config/database.rs`中构建连接。 `initialize`池每次打开新连接时运行SQL：

```rust
use laravel::config::database::{ConnectionConfig, Database};
use laravel::config::{self, Env};
use laravel::db::sqlx::postgres::{PgConnectOptions, PgSslMode};

#[config::section]
fn database(env: &Env) -> Database {
    let mut database = Database::from_env(env);

    let postgres = ConnectionConfig::postgres(
        PgConnectOptions::new()
            .host("db.internal")
            .username("app")
            .database("app")
            .ssl_mode(PgSslMode::Require),
    )
    .initialize("SET search_path TO app, public");

    database.add_connection("postgres", postgres);

    database
}
```

`ConnectionConfig::mysql`、`ConnectionConfig::mariadb`和`ConnectionConfig::sqlite`接受相同的构建器选项。当使用驱动程序选项替换默认连接时，如果您需要自定义池大小或时间精度，请直接将`max_connections`或`time_precision`链接到`ConnectionConfig`上。

<a name="raw-queries"></a>
## 运行查询

配置连接后，您可以使用`db::query!`宏运行查询。像往常一样编写 SQL，并将任何Rust变量括在大括号中。该宏将每个变量绑定为查询参数，因此变量永远无法注入 SQL。该处理函数通过 URL 中的 ID 查找用户，如果没有该用户，则返回`404`：

```rust
use laravel::db;
use laravel::prelude::*;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<String> {
    let user = db::query!("SELECT id, name FROM users WHERE id = {id}")
        .select_one()
        .await?
        .or_abort(404)?;

    let name: String = user.try_get("name")?;

    Ok(name)
}
```

该宏在您的默认连接上运行查询。编译时，它不会根据架构检查 SQL，因此拼写错误的列在查询运行时是一个错误，而不是编译错误。

<a name="running-a-select-query"></a>
### 执行 SELECT 查询

`select`返回每个匹配行，`select_one`返回第一行（如果有）。使用`try_get`按名称或从零开始的位置读取一行的列：

```rust
use laravel::db;

let active = true;

let users = db::query!("SELECT id, name FROM users WHERE active = {active}")
    .select()
    .await?;

for user in users {
    let name: String = user.try_get("name")?;
}
```

大多数时候，您需要将行作为结构体，如[将行映射到结构](#mapping-rows-to-structs)所示。当查询返回单个值时，例如计数，`scalar`直接返回。当没有行时返回`None`：

```rust
let count = db::query!("SELECT COUNT(*) FROM users").scalar::<i64>().await?.unwrap_or(0);
```

当调用返回多个结果集的存储过程时，使用`select_result_sets`按顺序收集每个结果集并读取其`rows`：

```rust
let account_id = 42;

let sets = db::query!("CALL account_summary({account_id})")
    .select_result_sets()
    .await?;

for row in &sets[0].rows {
    let balance: i64 = row.try_get("balance")?;
}

for row in &sets[1].rows {
    let invoice_id: i64 = row.try_get("id")?;
}
```

<a name="running-insert-update-and-delete-statements"></a>
### 运行插入、更新和删除语句

使用`insert`、`update`、`delete`方法对数据库执行写语句。 `update`和`delete`都返回受查询影响的行数：

```rust
use laravel::db;

let (name, email) = ("Taylor", "taylor@example.com");

db::query!("INSERT INTO users (name, email) VALUES ({name}, {email})")
    .insert()
    .await?;

let updated = db::query!("UPDATE users SET votes = 100 WHERE name = {name}")
    .update()
    .await?;

let deleted = db::query!("DELETE FROM users WHERE votes < 10").delete().await?;
```

要取回新行的 ID，请参见[返回插入的 ID 和行](#typed-and-bulk-returning-writes)。对于不返回任何内容的语句，例如`DROP TABLE`，请使用`statement`：

```rust
db::query!("DROP TABLE users").statement().await?;
```

要运行以分号分隔的多个语句，请使用`unprepared`。因为它直接发送 SQL 而不进行准备，所以如果查询包含任何捕获的变量，它无法绑定值并返回错误：

```rust
db::query!(
    "CREATE TABLE audit_logs (id INTEGER PRIMARY KEY, message TEXT);
     CREATE INDEX audit_logs_message_index ON audit_logs (message);"
)
.unprepared()
.await?;
```

<a name="captured-bindings"></a>
### 绑定值

捕获可以命名变量或字段，例如`{email}`、`{user.id}`或`{form.address.city}`。宏借用了每一个变量，因此您以后可以继续使用变量。它只接受名称和字段，因此首先将其他任何内容（例如方法调用）计算到变量中。

要与列表匹配，请用`{...name}`展开`Vec`、数组或切片。它为每一项绑定一个参数：

```rust
use laravel::db;

let roles = vec!["admin", "editor"];

let users = db::query!("SELECT * FROM users WHERE role IN ({...roles})")
    .select()
    .await?;
```

空列表会在不运行查询的情况下返回错误，因此当列表来自输入时，请先检查是否有错误。将捕获放在 SQL 引号和注释之外，并写入文字大括号`{{`或`}}`。

<a name="bulk-row-expansion"></a>
#### 插入多行

要在一条语句中插入集合，请用`{...users(name, email)}`展开它。扩展为每个项目写入一个带括号的行，绑定您列出的字段：

```rust
use laravel::db;

struct NewUser {
    name: String,
    email: String,
}

let users = vec![
    NewUser { name: "Taylor".into(), email: "taylor@example.com".into() },
    NewUser { name: "Jess".into(), email: "jess@example.com".into() },
];

let inserted = db::query!("INSERT INTO users (name, email) VALUES {...users(name, email)}")
    .insert()
    .await?;

let count = inserted.rows_affected();
```

将展开式直接放在`VALUES`后面，不要用括号括起来。每个字段都是一个参数，PostgreSQL 和 MySQL 在一个查询中允许 65,535 个参数，而 SQLite 允许 32,766 个。分块插入更大的集合。

<a name="mapping-rows-to-structs"></a>
### 将行映射到结构

要将行映射到您自己的结构中，请导出`db::FromRow`并调用`select_as`或`select_one_as`。字段按名称映射到列，`#[db(rename = "...")]`将字段映射到具有其他名称的列：

```rust
use laravel::db;

#[derive(Debug, db::FromRow)]
struct Subscriber {
    id: i64,
    #[db(rename = "email_address")]
    email: String,
    nickname: Option<String>,
}

let id = 42;

let subscriber: Option<Subscriber> =
    db::query!("SELECT id, email_address, nickname FROM subscribers WHERE id = {id}")
        .select_one_as()
        .await?;

let subscribers = db::query!("SELECT id, email_address, nickname FROM subscribers")
    .select_as::<Subscriber>()
    .await?;
```

映射忽略额外的列。缺失列或非`Option`字段中的 NULL 会返回错误。要从每一行读取一列，请将每一行映射到该列的类型：

```rust
let ids = db::query!("SELECT id FROM users WHERE active").select_as::<i64>().await?;
```

`#[db(json)]`将 JSON 列解码为实现`Deserialize`的任意字段。在`Option`字段上，SQL NULL 和 JSON `null`都读为`None`：

```rust
#[derive(db::FromRow)]
struct User {
    id: i64,
    #[db(json)]
    roles: Vec<String>,
    #[db(json)]
    preferences: Option<serde_json::Value>,
}
```

要将列映射到单字段包装结构，请派生`Newtype`，并由[预导入模块](prelude.md)导入。然后，该结构体将绑定并解码为其包装的值，因此它可以用作`FromRow`字段和[模型](models.md)列：

```rust
use laravel::db;
use laravel::prelude::*;

#[derive(Debug, Newtype)]
struct Email(String);

#[derive(Debug, db::FromRow)]
struct Subscriber {
    id: i64,
    email: Email,
}
```

对于自定义转换，例如将文本列中的 IANA 时区名称解析为`TimeZone`，请实现`db::Decode`。 `index`是该列在行中从零开始的位置，您可以将其传递给`row.try_get`来读取底层数据库值：

```rust
use laravel::db::{AnyRow, Decode};
use laravel::time::tz::TimeZone;

struct UserTimeZone(TimeZone);

impl Decode for UserTimeZone {
    fn decode(row: &AnyRow, index: usize) -> laravel::Result<Self> {
        let name: String = row.try_get(index)?;

        Ok(Self(TimeZone::get(&name)?))
    }
}
```

<a name="typed-and-bulk-returning-writes"></a>
### 返回插入的 ID 和行

要检索新插入的行的 ID，请调用`insert_returning_id`。在 PostgreSQL 和 SQLite 上包含`RETURNING id`子句；在 MySQL 和 MariaDB 上，省略该子句，Laravel 会自动读取自增 ID：

```rust
use laravel::db;

let name = "Taylor";

let id: Option<i64> = db::query!("INSERT INTO users (name) VALUES ({name}) RETURNING id")
    .insert_returning_id()
    .await?;
```

要从写入中返回整行，请编写`RETURNING`子句并使用其中一种返回方法。 `_as`方法将行映射到`db::FromRow`：

```rust
#[derive(db::FromRow)]
struct User {
    id: i64,
    name: String,
}

let (id, name) = (42, "Taylor Otwell");

let user = db::query!("UPDATE users SET name = {name} WHERE id = {id} RETURNING id, name")
    .update_returning_as::<User>()
    .await?;
```

| 声明 | 第一行，为`Option<T>` | 每一行，如`Vec<T>` |
| --- | --- | --- |
| `INSERT` | `insert_returning_as` | `insert_returning_all_as` |
| `UPDATE` | `update_returning_as` | `update_returning_all_as` |
| `DELETE` | `delete_returning_as` | `delete_returning_all_as` |

每种方法还有一个不带`_as`后缀的原始变体，例如`insert_returning`或`update_returning_all`，它返回`AnyRow`个值，您可以用`try_get`读取：

```rust
if let Some(row) = db::query!(
    "UPDATE users SET name = {name} WHERE id = {id} RETURNING id, name"
)
.update_returning()
.await?
{
    let updated_name: String = row.try_get("name")?;
}
```

PostgreSQL和SQLite在`INSERT`、`UPDATE`、`DELETE`上支持`RETURNING`，MariaDB在`INSERT`、`DELETE`上支持，MySQL不支持`RETURNING`。

<a name="json-collections-and-identifiers"></a>
### JSON 列

要将自定义Rust类型存储为 JSON，请在Serde的trait旁边派生`db::Json`。将其作为标准参数绑定在查询中，并使用`try_get`或作为`FromRow`字段读回：

```rust
use laravel::db;
use laravel::prelude::*;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, db::Json)]
struct Preferences {
    theme: String,
    notifications: bool,
}

let id = 42;
let preferences = Preferences { theme: "dark".into(), notifications: true };

db::query!("UPDATE users SET preferences = {preferences} WHERE id = {id}")
    .update()
    .await?;

let row = db::query!("SELECT preferences FROM users WHERE id = {id}")
    .select_one()
    .await?
    .or_abort(404)?;

let preferences: Preferences = row.try_get("preferences")?;
```

捕获为`{roles}`的`Vec`或其他集合绑定为单个 JSON 值，而`{...roles}`将其扩展为每个项目的一个参数。 PostgreSQL 和 MySQL 将 JSON 存储在本机 JSON 列中，而 SQLite 将其存储为文本。

<a name="enums-and-ip-addresses"></a>
### 枚举、UUID 和 IP 地址

要将没有字段的枚举存储为文本，请派生`Enum`，并由[预导入模块](prelude.md)导入。它使用与Serde相同的名称，因此`#[serde(rename_all)]`和`#[serde(rename)]`决定存储的内容：

```rust
use laravel::db;
use laravel::prelude::*;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
enum Status {
    PendingReview,
    Active,
}

let id = 42;
let status = Status::PendingReview;

db::query!("UPDATE posts SET status = {status} WHERE id = {id}")
    .update()
    .await?;
```

这存储`pending_review`。读取与任何变体都不匹配的字符串会返回错误。对于其变体保存数据的枚举，请改为派生`db::Json`并将其存储在 JSON 列中，例如`table.json("payment_method")`或`table.jsonb("payment_method")`：

```rust
use laravel::db;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, db::Json)]
enum PaymentMethod {
    Card { last4: String },
    BankTransfer,
}

let id = 42;
let method = PaymentMethod::Card { last4: "4242".into() };

db::query!("UPDATE orders SET payment_method = {method} WHERE id = {id}")
    .update()
    .await?;
```

对于UUID和ULID，使用`laravel::str::Uuid`和`laravel::str::Ulid`。 `Uuid` 在 PostgreSQL 上绑定为本机 UUID，在其他数据库上绑定为文本，而`Ulid` 始终绑定为文本。 `IpAddr`也绑定为文本，因此将其存储在文本列中，就像模式构建器的`ip_address`列所做的那样：

```rust
use std::net::IpAddr;

use laravel::db;
use laravel::str::{self, Ulid, Uuid};

let id: Uuid = str::uuid();
let trace_id: Ulid = str::ulid();
let ip_address: IpAddr = "203.0.113.7".parse()?;

db::query!(
    "INSERT INTO logins (id, trace_id, ip_address) VALUES ({id}, {trace_id}, {ip_address})"
)
.insert()
.await?;
```

<a name="dates-and-timestamps"></a>
### 日期和时间戳

日期和时间使用[`laravel::time`](time.md)中的类型：

```rust
use laravel::db;
use laravel::prelude::*;
use laravel::time::Timestamp;
use laravel::time::civil::Date;

let id = 42;
let ships_on: Date = "2026-11-20".parse()?;
let paid_at = laravel::now().timestamp();

db::query!("UPDATE orders SET ships_on = {ships_on}, paid_at = {paid_at} WHERE id = {id}")
    .update()
    .await?;

let order = db::query!("SELECT ships_on, paid_at FROM orders WHERE id = {id}")
    .select_one()
    .await?
    .or_abort(404)?;

let paid_at: Option<Timestamp> = order.try_get("paid_at")?;
```

| Rust类型 | 它包含什么 | PostgreSQL | MySQL | SQLite |
| --- | --- | --- | --- | --- |
| `time::civil::Date` | 日历日期 | `DATE` | `DATE` | 文字 |
| `time::civil::Time` | 一天中的某个时间 | `TIME` | `TIME` | 文字 |
| `time::civil::DateTime` | 日期和时间，没有时区 | `TIMESTAMP` | `DATETIME` | 文字 |
| `time::Timestamp` | 瞬间 | `TIMESTAMPTZ`或`TIMESTAMP` | `TIMESTAMP`或`DATETIME` | 文字 |

Laravel 以 UTC 格式存储时间，因此`Timestamp`字段会读取每个数据库上模式构建器的`timestamps()`列，即使其中一些列没有时区。

<a name="decimals"></a>
### 小数

对于价格或账户余额等精确小数，请使用`laravel::numeric::Decimal`而不是浮点数：

```rust
use laravel::db;
use laravel::numeric::Decimal;
use laravel::prelude::*;

let id = 42;
let subtotal: Decimal = "149.99".parse()?;
let tax: Decimal = "12.37".parse()?;
let total = (&subtotal + &tax).round(2);

db::query!("UPDATE orders SET total = {total} WHERE id = {id}")
    .update()
    .await?;

let order = db::query!("SELECT total FROM orders WHERE id = {id}")
    .select_one()
    .await?
    .or_abort(404)?;

let total: Decimal = order.try_get("total")?;
```

`Decimal`支持标准算术（`+`、`-`、`*`、`/`）、比较和舍入助手，例如`.round(2)`和`.with_scale(2)`。当您以后想重用它们时，可以借用诸如`&subtotal + &tax`之类的操作数。

`Decimal`在 PostgreSQL 上映射到`NUMERIC`，在 MySQL 上映射到`DECIMAL`，在 SQLite 上映射到`NUMERIC`或文本。从字符串而不是浮点数中解析小数，以便保留每个数字。由于 SQLite 没有原生精确小数类型，并将小数`NUMERIC`值存储为浮点数（大约 15 位精度），因此将更高精度的小数存储在 SQLite 上的文本列中。

<a name="scalars-streaming-and-multiple-results"></a>
### 流式传输结果

`select`立即将每个匹配行加载到内存中，这在处理大型表（例如完整订户列表）时可能会耗尽内存。要一次处理一行，请使用异步闭包调用`each`；迭代在出现第一个错误时立即停止：

```rust
use laravel::db;

db::query!("SELECT email FROM subscribers").each(async |row| {
    let email: String = row.try_get("email")?;

    // Send the newsletter...

    Ok(())
}).await?;
```

`each`保持与池的连接直到完成，因此不要将缓慢的工作排除在闭包之外。闭包不能更改其外部的变量。要收集行、保持运行总计或提前停止，请使用`cursor`，它返回行流：

```rust
use laravel::db;
use laravel::stream::TryStreamExt;

let mut cursor = db::query!("SELECT id, email FROM subscribers ORDER BY id").cursor();
let mut sent = 0;

while let Some(row) = cursor.try_next().await? {
    let email: String = row.try_get("email")?;

    // Send the newsletter...

    sent += 1;
}
```

要将每个流式传输行直接映射到派生`db::FromRow`的结构体中，请使用`cursor_as`：

```rust
use laravel::db;
use laravel::stream::TryStreamExt;

#[derive(db::FromRow)]
struct Subscriber {
    id: i64,
    email: String,
}

let mut cursor = db::query!("SELECT id, email FROM subscribers ORDER BY id")
    .cursor_as::<Subscriber>();

while let Some(subscriber) = cursor.try_next().await? {
    tracing::info!(id = subscriber.id, email = %subscriber.email, "Processing subscriber");
}
```

<a name="metadata-errors-and-escaping"></a>
### 处理错误

查询失败返回标准`laravel::Error`值，因此从处理函数用`?`传播它们会产生`500`响应。每条错误信息包括数据库错误、连接名称、驱动程序和SQL查询，如`no such table: subscribers (Connection: primary, Driver: SQLite, SQL: INSERT INTO subscribers (email) VALUES (?))`。消息中省略了绑定值，并且错误跟踪构建查询的调用站点。要处理特定的约束失败，例如重复的电子邮件地址，请使用`db::is_unique_violation`检查错误：

```rust
use laravel::db;
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct Subscribe {
    #[validate(required, email)]
    email: String,
}

pub async fn subscribe(
    Valid(Subscribe { email }): Valid<Subscribe>,
) -> laravel::Result<Redirect> {
    match db::query!("INSERT INTO subscribers (email) VALUES ({email})").insert().await {
        Ok(_) => {}
        Err(error) if db::is_unique_violation(&error) => {
            // Already subscribed...
        }
        Err(error) => return Err(error),
    }

    Ok(Redirect::back())
}
```

Laravel 提供了帮助程序来对 PostgreSQL、MySQL、MariaDB 和 SQLite 中的常见数据库错误进行分类：

| 帮手 | 火柴 |
| --- | --- |
| `db::is_unique_violation(&error)` | 违反唯一或主键约束 |
| `db::is_foreign_key_violation(&error)` | 违反外键约束 |
| `db::is_check_violation(&error)` | `CHECK`违反约束 |
| `db::is_lost_connection(&error)` | 连接断开、服务器重新启动或只读主节点故障转移 |

<a name="transactions"></a>
## 事务

在两个帐户之间转移资金时，两个更新必须同时成功或失败。使用`db::transaction`在默认连接上的数据库事务内运行异步闭包；当闭包返回`Ok`时，Laravel 会自动提交并在错误时回滚：

```rust
use laravel::db;

let (from, to, amount) = (1_i64, 2_i64, 25_i64);

db::transaction(async |tx| {
    db::query!(tx, "UPDATE accounts SET balance = balance - {amount} WHERE id = {from}")
        .update()
        .await?;

    db::query!(tx, "UPDATE accounts SET balance = balance + {amount} WHERE id = {to}")
        .update()
        .await?;

    Ok(())
})
.await?;
```

闭包可能会借用你的变量并返回一个值，该值在提交后返回`db::transaction`：

```rust
let order_id: i64 = db::transaction(async |tx| {
    let order_id = db::query!(
        tx,
        "INSERT INTO orders (user_id, total) VALUES ({user_id}, {total}) RETURNING id"
    )
        .insert_returning_id()
        .await?
        .expect("inserted order ID");

    db::query!(tx, "INSERT INTO order_items (order_id, sku) VALUES ({order_id}, {sku})")
        .insert()
        .await?;

    Ok(order_id)
})
.await?;
```

要在另一个连接上运行事务，请在该连接上调用`transaction`：`db::connection("reporting")?.transaction(async |tx| { .. })`。

在闭包内部，事务连接上的每个查询都会加入事务，甚至不经过`tx`的查询。辅助函数可以运行普通的`db::query!`或模型查询，并且仍然可以看到未提交的行，并且它的写入会与您的写入一起回滚。数据库会话、缓存和队列存储、`unique`和`exists`[验证规则](validation.md#database-records)以及等待的监听器都参与活动事务。

在另一个事务的闭包中调用`db::transaction`会创建一个保存点。当内部闭包失败时，只有其写入回滚，外部事务继续。一个函数可以将自己的写入包装在`db::transaction`中，无论您是否在事务中调用它，它的工作原理都是相同的。

一些查询在事务中的行为有所不同：

- 以`task::spawn`开头的任务的查询失败，因为该任务可能比事务的寿命更长。相反，请等待事务内的工作，或在提交后启动它。
- 要编写必须在回滚后幸存的内容（例如审核条目），请在`db::default_connection()?.outside_transaction()`上运行它。
- 在 MySQL 和 SQLite 上，`each`闭包内的查询会失败，因为游标保留了事务的连接。先读带`select`的行。
- MySQL 在运行更改表的语句（例如`CREATE TABLE`）时提交事务，因此请不要在事务中进行架构更改。

<a name="retrying-concurrency-failures"></a>
### 处理死锁

在高并发情况下，两个事务可能会死锁并导致数据库中止其中一个事务。 `transaction_with_attempts`当发生死锁或MySQL/SQLite锁等待超时时自动重试关闭，最多达到指定的尝试总数：

```rust
use laravel::db;

let id = 42_i64;

db::transaction_with_attempts(3, async |tx| {
    db::query!(tx, "UPDATE accounts SET balance = balance + 1 WHERE id = {id}")
        .update()
        .await?;

    Ok(())
})
.await?;
```

每次尝试都会运行闭包的新副本，因此闭包必须为`Clone`。它可能借用你的变量，但不会改变它们。其他错误（例如违反约束）不会重试。将不能运行两次的副作用（例如发送电子邮件）保留在闭包之外，并将其注册为[提交后工作](#after-commit-work-from-business-logic)。

<a name="after-commit-work-from-business-logic"></a>
### 提交后工作

有些工作只有在提交其描述的数据后才会发生，例如发送订单确认。 `db::after_commit`可以在事务内的任何位置工作的寄存器，无需传递事务。此函数记录订单，并在订单提交后记录它：

```rust
use laravel::db;

pub async fn place_order(user_id: i64, total: i64) -> laravel::Result<()> {
    db::query!("INSERT INTO orders (user_id, total) VALUES ({user_id}, {total})")
        .insert()
        .await?;

    db::after_commit(async move || {
        tracing::info!(user_id, "Order placed");

        Ok(())
    })
    .await
}

db::transaction(async |_| place_order(1, 4_999).await).await?;
```

当没有事务处于活动状态时，回调会立即运行。如果事务回滚，Laravel 会丢弃它。在嵌套保存点内，回调会等待，直到最外面的事务提交。

回调在连接释放后运行，因此它可能会查询已提交的数据。它的闭包必须拥有它捕获的内容，这就是示例使用`async move`的原因。如果回调失败，`db::transaction`返回`AfterCommitError`，同时提交的数据仍然保存。

提交后回调保存在内存中，因此如果进程在运行之前停止，它们就会丢失。为了持久的后续工作，请改为[派发队列任务](queues.md)。事务内分派的任务会自动等待提交，[事件](events.md#database-transactions)也是如此，标记为`at_dispatch`的监听器除外。

<a name="managing-a-transaction-yourself"></a>
### 自己管理事务

`db::transaction`为您提交和回滚，这对于大多数代码来说是正确的选择。当您需要自己决定何时提交或回滚时，请在连接上调用`db::begin`或`begin`。在事务上调用`begin`会创建一个保存点：

```rust
use laravel::db;

let mut transaction = db::begin().await?;

db::query!(transaction, "INSERT INTO notes (body) VALUES ('Keep this note')")
    .insert()
    .await?;

let mut savepoint = transaction.begin().await?;

db::query!(savepoint, "INSERT INTO notes (body) VALUES ('Discard this note')")
    .insert()
    .await?;

savepoint.rollback().await?;

transaction.commit().await?;
```

删除尚未提交的事务会将其回滚。不经过事务的查询，和`db::after_commit`，只在`transaction.scope(async |tx| { .. })`里面加入。

<a name="driver-neutral-connections"></a>
## 使用多个连接

`db::query!`在您的默认连接上运行。要在另一个上运行查询，请使用`db::connection`按名称查找连接并将其传递到 SQL 之前：

```rust
use laravel::db;

let reporting = db::connection("reporting")?;
let month = "2026-10";

let totals = db::query!(
    reporting,
    "SELECT region, SUM(total) FROM sales WHERE month = {month} GROUP BY region"
)
.select()
.await?;
```

`db::default_connection()`返回默认连接。连接句柄的克隆成本很低，并且在第一个查询运行之前不会打开池。由于 Laravel 不会跨数据库引擎转换原始 SQL，因此在编写特定于数据库的 SQL 时可以匹配`connection.driver()`：

```rust
use laravel::db::{self, Driver};

let connection = db::default_connection()?;

let version = match connection.driver() {
    Driver::Postgres => db::query!(connection, "SELECT version()")
        .scalar::<String>()
        .await?,
    Driver::MySql | Driver::MariaDb => db::query!(connection, "SELECT VERSION()")
        .scalar::<String>()
        .await?,
    Driver::Sqlite => db::query!(connection, "SELECT sqlite_version()")
        .scalar::<String>()
        .await?,
};
```

<a name="scoped-default-connections"></a>
### 作用域内的默认连接

某些应用程序将每个租户保留在自己的数据库中，因此请求中的每个查询都必须转到该租户的连接。 `db::using_connection`在 future 运行时更改其中的每个查询的默认连接，包括查询构建器和模型：

```rust
use laravel::db;

db::using_connection("tenant_42", async {
    let count = db::query!("SELECT COUNT(*) FROM projects").scalar::<i64>().await?;

    // ...

    Ok::<_, laravel::Error>(())
})
.await?;
```

当 future 结束时，默认返回到前一个。以`task::spawn`开始的任务会继承覆盖，但原始的Tokio任务则不会。

<a name="laziness-and-dynamic-connections"></a>
### 在运行时添加连接

您可以通过注入`DatabaseManager`在运行时注册和删除命名连接。调用`add_connection`延迟注册一个连接，直到第一个查询运行时才打开其池，并且`remove_connection`取消注册它并在活动查询完成后关闭其池：

```rust
use laravel::config::database::ConnectionConfig;
use laravel::container::Inject;
use laravel::db::DatabaseManager;

pub async fn connect_shard(database: Inject<DatabaseManager>, shard: &str, url: String) {
    database.add_connection(shard, ConnectionConfig::new(url));
}

pub async fn disconnect_shard(database: Inject<DatabaseManager>, shard: &str) {
    database.remove_connection(shard);
}
```

已注册的连接将保留在`DatabaseManager`中，直到被删除，因此请保持命名连接的数量有限。对于一次性或临时连接，例如从客户提供的数据库导入，请调用`database.connect`来创建一个未注册的连接，该连接的池在句柄丢失时自动关闭：

```rust
use laravel::config::database::ConnectionConfig;
use laravel::container::Inject;
use laravel::db::{self, DatabaseManager};

pub async fn import_from(
    database: Inject<DatabaseManager>,
    url: String,
) -> laravel::Result<i64> {
    let external = database.connect(ConnectionConfig::new(url))?;

    let count = db::query!(external, "SELECT COUNT(*) FROM customers")
        .scalar::<i64>()
        .await?
        .unwrap_or(0);

    Ok(count)
}
```

<a name="read-and-write-connections"></a>
## 读写连接

随着流量的增长，您可能需要发送`SELECT`条语句来读取副本以及每次写入主数据库。在`DB_READ_HOSTS`中列出您的副本主机，以逗号分隔：

```ini
DATABASE_URL=postgres://app:secret@primary.internal/app
DB_READ_HOSTS=replica-1.internal,replica-2.internal:5433
DB_STICKY=true
```

每个副本都与`DATABASE_URL`的凭据、数据库和选项连接，并且在您提供一个时仅更改主机和端口。 Laravel 为每个新连接随机选择一个副本。

有时，副本需要自己的凭据，例如只读用户或不同的数据库名称。对于该副本，列出其完整 URL 而不是其主机，Laravel 将使用写入的 URL。您可以将这两种形式混合在一个列表中：

```ini
DATABASE_URL=postgres://app:secret@primary.internal/app
DB_READ_HOSTS=replica-1.internal,postgres://reader:secret@replica-2.internal/app
```

如果您的提供商为主节点提供了自己的 URL，例如故障转移到新主节点的写入器端点，请将其设置为`DB_WRITE_URL`。然后写入和事务使用`DB_WRITE_URL`，而仅主机副本仍然从`DATABASE_URL`获取其凭据、数据库和选项：

```ini
DATABASE_URL=postgres://app:secret@db.internal/app
DB_WRITE_URL=postgres://app:secret@writer.db.internal/app
DB_READ_HOSTS=reader-1.db.internal,reader-2.db.internal
```

连接上的每个 URL 必须使用相同的数据库驱动程序，因此您无法将 PostgreSQL 编写器与 MySQL 副本配对。刷新数据库的测试仍然从`DATABASE_URL`创建数据库。

这些变量配置默认连接。要提供另一个连接副本，或在代码中配置它们，请在`src/config/database.rs`中为连接提供`read`端点，以及可选的`write`端点：

```rust
use laravel::config::database::{ConnectionConfig, Endpoint};

database.add_connection(
    "reporting",
    ConnectionConfig::new("postgres://app:password@reporting/app")
        .read(Endpoint::hosts(["reporting-replica-1", "reporting-replica-2"]))
        .sticky(true),
);
```

`Endpoint::hosts`保留连接的凭据、数据库和选项，仅更改主机。要与其他凭据连接，请改用`Endpoint::new(url)`。要从您自己的变量中读取与`DB_READ_HOSTS`格式相同的列表，请使用`env.get::<Endpoint>("REPORTING_READ_HOSTS")`。

当您在代码中配置默认连接并调用`apply_env`时，设置的每个变量都会替换其命名的设置，并且连接会保留未设置变量的设置。

Laravel 通过运行查询的方法来路由每个查询。 `select`、`select_one`、`scalar`和游标从副本中读取。写入、返回方法以及事务中的每个查询都使用写入器：设置时使用`DB_WRITE_URL`，否则使用`DATABASE_URL`。原始查询、查询生成器和模型都遵循这些规则。

副本可能会短暂落后于作者。启用`sticky`后，一旦请求、队列任务或控制台命令写入连接，后续读取将使用写入器来处理该请求、任务或命令的其余部分，因此它始终读取自己的写入。要强制对写入器执行单个查询，例如读取另一个请求写入的行，请调用`use_write_connection`：

```rust
use laravel::db;

let id = 42_i64;

let order = db::query!("SELECT * FROM orders WHERE id = {id}")
    .use_write_connection()
    .select_one()
    .await?;
```

要将请求的其余部分的每个读取发送给写入器，请在连接上调用`use_write_connection_when_reading(true)`。

<a name="preventing-stale-database-reads"></a>
### 防止跨请求的过时读取

如果用户更新帖子然后重新加载页面，只读副本可能仍会显示旧标题。当更新请求结束时，`sticky`选项结束。要在副本赶上时将用户的下一个请求发送给写入器，请将`PreventStaleDatabaseReads`附加到`src/app.rs`中的`web`中间件组：

```rust
use laravel::http::middleware::PreventStaleDatabaseReads;

.with_middleware(|middleware, _| {
    middleware.web(|web| {
        web.append(PreventStaleDatabaseReads::default());
    });
})
```

在写入默认连接后的两秒钟内，中间件会将该连接上的读取发送到写入器以获取同一会话中的请求。如果您的副本需要更多时间，请传递持续时间：

```rust
use laravel::time::ToSpan;

web.append(PreventStaleDatabaseReads::new(5.seconds()));
```

中间件必须在`StartSession`之后运行。当您使用数据库会话驱动程序时，Laravel 甚至在中间件运行之前就从编写器加载会话。来自其他会话和其他连接的读取保持其通常的路由。

<a name="query-diagnostics"></a>
## 监听查询

要查看应用程序运行的每个查询，例如记录慢速查询，请使用`db::listen`注册监听器。在`src/app.rs`中的`booted`回调中，或者在服务提供商的`boot`方法中执行此操作：

```rust
use laravel::db;
use laravel::time::ToSpan;

.booted(async |_| {
    db::listen(|query| {
        if query.elapsed > 500.milliseconds() {
            let types: Vec<_> = query
                .bindings
                .iter()
                .map(|binding| binding.type_name)
                .collect();

            tracing::warn!(
                connection = %query.connection,
                sql = %query.sql,
                bindings = ?types,
                elapsed = %query.elapsed,
                location = %query.location,
                "Slow query",
            );
        }
    });
})
```

对于所有连接上的每个成功查询，监听器都会收到`QueryInfo`，包括[事务](#transactions)的开始、提交、回滚和保存点，公开`connection`、`sql`、`elapsed`、`location`和`bindings`。 `query.bindings`中的每个条目提供参数的Rust`type_name`，同时默认将`value`保留为`None`，以便密码和令牌不会出现在您的日志中。

<a name="native-sqlx-access"></a>
## 直接使用 SQLx

当您需要 Laravel 无法包装的内容时，例如只有一个数据库具有的类型，请直接使用 SQLx。 Laravel 将其重新导出为`laravel::db::sqlx`。 `db::default_connection_for`和`db::connection_for`返回一个驱动程序的连接，该驱动程序的查询将值与`bind`绑定并返回SQLx自己的行：

```rust
use laravel::db::{self, sqlx::{Postgres, Row}};

let connection = db::default_connection_for::<Postgres>()?;

let rows = connection
    .query("SELECT name FROM users WHERE tags @> $1")
    .bind(vec!["beta"])
    .select()
    .await?;

let names = rows.iter().map(|row| row.try_get("name")).collect::<Result<Vec<String>, _>>()?;
```

PostgreSQL 对其占位符进行编号`$1`、`$2`等，而 MySQL 和 SQLite 使用`?`。对于SQLx自带的查询功能，用`acquire`从池中取出一个本机连接。当你扔掉它时，它会回到池中，所以完成后立即将其扔掉：

```rust
let mut native = connection.acquire().await?;

let count: i64 = db::sqlx::query_scalar("SELECT count(*) FROM users")
    .fetch_one(&mut *native)
    .await?;
```

在您在此类连接上开始的事务中，改为在`tx.native()`上运行 SQLx 查询，以便它们加入事务。

直接通过原生连接执行查询会绕过 Laravel 的查询监听器和粘性读取机制。如果通过原生连接在启用粘性读取的连接上写入了数据，请调用`connection.set_record_modification_state(true)`。

<a name="testing"></a>
## 测试

涉及数据库的测试每次都需要查询表和干净的记录。新应用程序在`src/testing.rs`中调用[`refresh_database`](testing.md#refreshing-the-database)，因此每个测试都从您的迁移开始，并在结束时回滚。有关测试中数据库断言、数据填充和刷新数据库的完整概述，请参阅[测试数据库](testing.md#testing-the-database)。
