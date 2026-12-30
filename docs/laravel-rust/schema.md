# 数据库结构构造器

- [简介](#introduction)
- [数据表](#tables)
    - [创建表](#creating-tables)
    - [修改表结构](#changing-tables)
    - [重命名和删除表](#renaming-and-dropping-tables)
    - [表选项](#table-options)
- [列](#columns)
    - [列类型](#column-types)
    - [列修饰符](#column-modifiers)
    - [默认值](#defaults)
    - [生成的列](#generated-columns)
    - [更改列](#changing-columns)
    - [重命名和删除列](#renaming-and-dropping-columns)
- [索引](#indexes)
    - [创建索引](#creating-indexes)
    - [重命名和删除索引](#renaming-and-dropping-indexes)
- [外键](#foreign-keys)
    - [关闭外键检查](#turning-foreign-key-checks-off)
- [检查约束条件](#check-constraints)
- [向量列](#vector-columns)
- [修改大表](#changing-large-tables)
- [检查架构](#inspecting-the-schema)

<a name="introduction"></a>
## 简介

每个数据库引擎对`CREATE TABLE`和`ALTER TABLE`使用的 DDL 语法略有不同，因此为 PostgreSQL 编写的原始模式 SQL 可能会在本地测试中使用的 SQLite 数据库上失败。 Laravel 的模式构建器允许您在Rust中定义一次表、列和索引，同时为 PostgreSQL、MySQL、MariaDB 和 SQLite 生成特定于数据库的 SQL。

大多数模式更改都位于[迁移](migrations.md)内。您可以在迁移事务上调用`schema()`来创建或更改表：

```rust
// database/migrations/2026_10_27_143000_create_posts_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("posts", |table| {
            table.id();
            table.foreign_id("user_id").constrained().cascade_on_delete();
            table.string("title");
            table.string("slug").unique();
            table.text("body").nullable();
            table.timestamp("published_at").nullable();
            table.timestamps();

            table.index(["user_id", "published_at"]);
        })
        .await
}
```

每个模式操作都会在您`.await`时运行，因此对于迁移的`migrate`函数中的每个附加语句再次调用`tx.schema()`：

```rust
tx.schema().drop_if_exists("drafts").await?;
tx.schema().rename("articles", "posts").await?;
```

要检查模式操作将执行但不运行的 SQL，请调用`to_sql()`而不是等待它。

<a name="tables"></a>
## 数据表

<a name="creating-tables"></a>
### 创建表

要创建新的数据库表，请将表名和闭包传递给`create`。闭包接收一个`Blueprint`实例，您可以使用它来定义表的列、索引和约束：

```rust
tx.schema()
    .create("flights", |table| {
        table.id();
        table.string("name");
        table.string("airline");
        table.timestamps();
    })
    .await?;
```

<a name="changing-tables"></a>
### 修改表结构

要修改现有表，请使用表名和`Blueprint`闭包调用`alter`。在`alter`中定义列会将其添加到表中，而`rename_column`和`drop_column`等方法会修改现有列：

```rust
tx.schema()
    .alter("users", |table| {
        table.integer("votes").default(0);
        table.rename_column("bio", "about");
        table.drop_column("legacy_flags");
    })
    .await?;
```

SQLite 无法就地执行某些更改，例如更改列类型或添加外键。对于这些操作，Laravel 会自动重建表，同时保留其行和索引。

<a name="renaming-and-dropping-tables"></a>
### 重命名和删除表

使用`rename`重命名现有表，使用`drop`或`drop_if_exists`删除表及其数据：

```rust
tx.schema().rename("posts", "articles").await?;
tx.schema().drop("articles").await?;
tx.schema().drop_if_exists("drafts").await?;
```

如果表不存在，调用`drop`将返回错误，而`drop_if_exists`则默默地成功。由于重命名表不会重命名其现有索引或外键（例如`posts_user_id_foreign`），因此如果您在以后的迁移中删除它们，请按其原始名称引用它们。

<a name="table-options"></a>
### 表选项

您可以在`create`内配置这些表格选项。 MySQL 和 MariaDB 尊重所有这些，而其他数据库则忽略它们不支持的选项：

| 方法 | 效果 |
| --- | --- |
| `table.temporary()` | 创建一个临时表，只有此数据库会话才能看到该表 |
| `table.engine("InnoDB")` | 设置MySQL和MariaDB存储引擎 |
| `table.charset("utf8mb4")` | 设置 MySQL 和 MariaDB 默认字符集 |
| `table.collation("utf8mb4_unicode_ci")` | 设置 MySQL 和 MariaDB 默认排序规则 |
| `table.comment("Blog posts")` | 添加对 PostgreSQL、MySQL 和 MariaDB 的注释。在`alter`下也有效 |

<a name="columns"></a>
## 列

<a name="column-types"></a>
### 列类型

架构生成器提供了将每种常见列类型添加到表蓝图中的方法。除非用`()`注明，否则每种方法都接受列名：

| 方法 | 列 |
| --- | --- |
| `id()` | 自增大整数主键，名为`id` |
| `increments`, `big_increments`, `medium_increments`, `small_increments`, `tiny_increments` | 该大小的自动递增整数主键 |
| `integer`, `big_integer`, `medium_integer`, `small_integer`, `tiny_integer` | 该大小的整数 |
| `float`, `double` | 浮点数 |
| `decimal(name, total, places)` | 精确的小数，小数点后有`total`位，其中`places`位 |
| `boolean` | 一个布尔值 |
| `char`, `string` | 最多 255 个字符的文本。用`.length(n)`设置另一个长度 |
| `tiny_text`, `text`, `medium_text`, `long_text` | 较长的文字。只有 MySQL 和 MariaDB 区分大小 |
| `enumeration(name, ["draft", "published"])` | 文本仅限于列出的允许值 |
| `set(name, values)` | MySQL和MariaDB`set` |
| `json`, `jsonb` | JSON 文档。只有PostgreSQL区分`jsonb` |
| `date`, `time`, `time_tz` | 日历日期或一天中的某个时间。只有PostgreSQL存储`time_tz`的时区 |
| `date_time` | 没有时区的挂钟日期和时间，例如无论发生在 9:00 的约会 |
| `timestamp` | Laravel 在 UTC 中写入的某个时刻：PostgreSQL 上的`timestamp`，MySQL、MariaDB 和 SQLite 上的`datetime` |
| `timestamps()` | 可为空的`created_at`和`updated_at`时间戳 |
| `soft_deletes()` | 可为空的`deleted_at`时间戳 |
| `year` | 一年 |
| `binary` | 二进制数据 |
| `uuid`, `ulid` | UUID 或 ULID |
| `foreign_id`, `foreign_uuid`, `foreign_ulid` | 另一张桌子的钥匙，准备[外键](#foreign-keys) |
| `ip_address`, `mac_address` | 以文本形式存储的网络地址 |
| `geometry`, `geography` | 空间值。 PostgreSQL 需要 PostGIS 扩展 |
| `vector(name, dimensions)` | [向量列](#vector-columns)的固定长度嵌入 |
| `morphs`、`uuid_morphs`、`ulid_morphs`及其`nullable_`形式 | `{name}_type`和`{name}_id`列都有索引 |
| `remember_token()` | 100 个字符的可为空的`remember_token` |

无论您将其映射到[模型](models.md)还是[`db::FromRow`](database.md#mapping-rows-to-structs)结构，每列都会在每个受支持的数据库中解码为相同的Rust类型：

| 列 | Rust类型 |
| --- | --- |
| `id`、`foreign_id`、整数 | `i64`，或者更小的整数，如`i32` |
| `float`, `double` | `f64` |
| `decimal` | `laravel::numeric::Decimal` |
| `boolean` | `bool` |
| `char`、`string`、文本类型、`enumeration`、`set`、`mac_address` | `String` |
| `json`, `jsonb` | `serde_json::Value`，或者您自己输入`db::Json<T>` |
| `date` | `laravel::time::civil::Date` |
| `time`, `time_tz` | `laravel::time::civil::Time` |
| `timestamps()`、`soft_deletes()`等日期时间类型 | `laravel::time::Timestamp`或`civil::DateTime`表示挂钟时间 |
| `year` | `i32` |
| `binary` | `Vec<u8>` |
| `uuid`, `foreign_uuid` | `laravel::str::Uuid` |
| `ulid`, `foreign_ulid` | `laravel::str::Ulid` |
| `ip_address` | `std::net::IpAddr` |
| `vector` | `laravel::db::Vector` |

当某列标记为`.nullable()`时，将其对应的Rust字段类型包裹在`Option<T>`中。

<a name="column-modifiers"></a>
### 列修饰符

列默认为`NOT NULL`。链接列修饰符以自定义列的定义：

```rust
tx.schema()
    .alter("users", |table| {
        table.string("nickname").length(50).nullable().comment("Shown next to posts");
    })
    .await?;
```

| 修饰符 | 效果 |
| --- | --- |
| `.nullable()` | 允许 NULL |
| `.default(value)` | 插入时省略时设置列的[默认值](#defaults) |
| `.use_current()` | 将日期或时间列默认为当前时间 |
| `.use_current_on_update()` | 在 MySQL 和 MariaDB 上，每当行发生更改时，将时间戳设置为当前时间 |
| `.stored_as(expr)`, `.virtual_as(expr)` | 定义一个[生成的列](#generated-columns) |
| `.unsigned()` | 在 MySQL 和 MariaDB 上生成无符号整数 |
| `.auto_increment()` | 使整数自动递增，这也使其成为主键 |
| `.starting_value(1000)` | 设置 PostgreSQL、MySQL 和 MariaDB 上自动递增列的第一个值 |
| `.length(n)` | 设置`string`、`char`或`binary`列的长度 |
| `.precision(n)` | 设置时间列的秒小数位（覆盖连接的[时间精度](database.md#time-precision)），或设置浮点数的位 |
| `.comment(text)` | 添加对 PostgreSQL、MySQL 和 MariaDB 的评论 |
| `.charset(name)`, `.collation(name)` | 设置 MySQL 和 MariaDB 上文本列的字符集或其排序规则 |
| `.after(column)`, `.first()` | 在 MySQL 和 MariaDB 上放置一个新列 |
| `.invisible()` | 在 MySQL 和 MariaDB 上将列保留在`select *`之外 |
| `.instant()`, `.lock(Lock::None)` | 在 MySQL 和 MariaDB 上，更改[大桌子](#changing-large-tables)而不复制行或阻止写入 |
| `.primary()`, `.unique()`, `.index()`, `.full_text()`, `.spatial_index()` | 在该列上添加[指数](#indexes) |

要在 MySQL 和 MariaDB 上的给定列之后放置多个新列，请将它们添加到`table.after(column, |table| { .. })`内，其中每列都紧接在前一列之后放置：

```rust
table.after("password", |table| {
    table.string("address_line1");
    table.string("address_line2").nullable();
    table.string("city");
});
```

<a name="defaults"></a>
### 默认值

当插入忽略某列时，默认值会填充该列。 `.default`接受文字值或原始表达式。对于活动数据库，诸如`0`、`false`或`"draft"`之类的文字值将被转义，而`db::raw!`表达式将逐字发出：

```rust
use laravel::db;

tx.schema()
    .create("flights", |table| {
        table.id();
        table.string("status").default("scheduled");
        table.integer("seats").default(180);
        table.boolean("international").default(false);
        table.json("movies").default("[]");
        table.date("booked_on").default(db::raw!("current_date"));
    })
    .await?;
```

给模型字段标记[`#[default]`](models.md#table-and-column-names)后，模型会读取该列的数据库默认值。

<a name="generated-columns"></a>
### 生成的列

生成的列自动从同一行中的其他列派生其值。将用`col`构建的表达式传递给`stored_as`或`virtual_as`：

```rust
use laravel::db::col;

tx.schema()
    .create("line_items", |table| {
        table.id();
        table.integer("price");
        table.integer("quantity");
        table.integer("total").stored_as(col("price") * col("quantity"));
    })
    .await?;
```

`stored_as`每当插入或更新行时计算并保留该值。 `virtual_as`计算读取时的值，在 PostgreSQL 上使用时需要 PostgreSQL 18 或更高版本。

<a name="changing-columns"></a>
### 更改列

要修改现有列的类型或属性，请在`alter`和链`.change()`内重新定义它：

```rust
tx.schema()
    .alter("users", |table| {
        table.string("name").length(100).nullable().change();
    })
    .await?;
```

由于`.change()`替换了列的完整定义，因此请包含该列应保留的每个修饰符。您省略的任何修饰符都会被删除；例如，省略`.nullable()`会将可为空的列更改回`NOT NULL`。

当更改 PostgreSQL 上的列类型需要显式转换时，链`.using(...)`来转换现有值：

```rust
use laravel::db;

table.date("birthday").change().using(db::raw!("birthday::date"));
```

<a name="renaming-and-dropping-columns"></a>
### 重命名和删除列

在`alter`内使用`rename_column`和`drop_column`来重命名或删除表中现有的列：

```rust
tx.schema()
    .alter("users", |table| {
        table.rename_column("bio", "about");
        table.drop_column(["legacy_flags", "legacy_notes"]);
    })
    .await?;
```

`drop_column`接受单个列名或名称列表。当您从复合索引中删除列时，MySQL 和 MariaDB 可以保留其余列上的索引。如果要在每个数据库上删除索引，请先删除索引。

您还可以使用`drop_timestamps`、`drop_soft_deletes`、`drop_remember_token`和`drop_morphs`来删除由相应辅助方法创建的列。

<a name="indexes"></a>
## 索引

<a name="creating-indexes"></a>
### 创建索引

索引使数据库可以在不扫描整个表的情况下找到匹配的行，并且唯一索引还可以防止重复值。您可以使用列修饰符将索引附加到单个列，或者在蓝图上跨多个列定义复合索引：

```rust
tx.schema()
    .create("users", |table| {
        table.id();
        table.string("email").unique();
        table.foreign_id("team_id");
        table.timestamps();

        table.index(["team_id", "created_at"]);
    })
    .await?;
```

| 方法 | 索引 |
| --- | --- |
| `primary(columns)` | 主键 |
| `unique(columns)` | 唯一索引 |
| `index(columns)` | 一个索引 |
| `full_text(columns)` | PostgreSQL、MySQL 和 MariaDB 上的[`db::search`](queries.md#full-text-search)全文索引 |
| `spatial_index(columns)` | 空间索引（SQLite 除外） |
| `vector_index(column)` | [向量列](#vector-columns)的余弦距离索引 |

Laravel 使用约定`{table}_{columns}_{kind}`生成索引名称，例如`users_email_unique`或`users_team_id_created_at_index`。您可以通过`.name(..)`指定自定义名称：

```rust
table.unique(["team_id", "email"]).name("users_team_email_unique");
```

要选择特定的索引算法，例如PostgreSQL的`gin`列`jsonb`，链`.algorithm(..)`：

```rust
table.index("attributes").algorithm("gin");
```

在PostgreSQL上，全文索引默认使用`english`文本搜索配置。要使用不同的配置，请在索引上链接`.language("simple")`并将相同的语言传递给[`db::search`](queries.md#full-text-search)，以便查询可以使用索引。

<a name="renaming-and-dropping-indexes"></a>
### 重命名和删除索引

要删除索引，请传递其显式名称或索引列列表，以便 Laravel 可以派生其常规名称：

```rust
tx.schema()
    .alter("users", |table| {
        table.drop_unique(["email"]);
        table.drop_index("users_team_id_created_at_index");
        table.rename_index("users_name_index", "users_display_name_index");
    })
    .await?;
```

除了`drop_index`和`drop_unique`之外，蓝图还提供了`drop_full_text`、`drop_spatial_index`、`drop_vector_index`和`drop_primary()`（由于表只有一个主键，所以不带任何参数）。

<a name="foreign-keys"></a>
## 外键

外键约束强制跨表的引用完整性。调用`constrained`从列名推断引用的表，因此`user_id`自动在`users`上引用`id`：

```rust
tx.schema()
    .create("posts", |table| {
        table.id();
        table.foreign_id("user_id").constrained().cascade_on_delete();
    })
    .await?;
```

使用`references`指向显式表，使用`.column(..)`引用除`id`以外的列，或使用`foreign`作为复合键。在`constrained`或`references`之前链接列修饰符，例如`.nullable()`，因为这些方法将构建器转换为外键约束：

```rust
table.foreign_id("author_id").nullable().references("users").null_on_delete();
table.foreign_uuid("team_uuid").references("teams").column("uuid");
table.foreign(["order_number"]).references("orders", ["number"]).cascade_on_update();
```

使用以下方法配置删除和更新操作：

| 方法 | 效果 |
| --- | --- |
| `cascade_on_delete()`, `cascade_on_update()` | 删除行，或更改其键 |
| `restrict_on_delete()`, `restrict_on_update()` | 拒绝改变 |
| `null_on_delete()`, `null_on_update()` | 将键设置为 NULL |
| `no_action_on_delete()`, `no_action_on_update()` | 拒绝更改，在语句末尾检查 |

Laravel 使用约定`{table}_{columns}_foreign`（例如`posts_user_id_foreign`）生成外键名称，也可以用`.name(..)`指定自定义名称。您可以按名称或其列删除外键，或调用`drop_constrained_foreign_id`一步删除约束及其列：

```rust
table.drop_foreign("posts_user_id_foreign");
table.drop_foreign(["user_id"]);
table.drop_constrained_foreign_id("author_id");
```

<a name="turning-foreign-key-checks-off"></a>
### 关闭外键检查

当截断或数据填充相关表时，外键约束可能会强制执行尴尬的执行顺序。 `without_foreign_key_constraints`在禁用外键检查的事务内运行回调，并在事务完成时自动恢复它们，即使回调返回错误。在连接的架构上调用它，例如在数据填充器或控制台命令中：

```rust
use laravel::db;

db::default_connection()?
    .schema()
    .without_foreign_key_constraints(async |_| {
        db::table("posts").truncate().await?;
        db::table("users").truncate().await
    })
    .await?;
```

在 PostgreSQL 和 SQLite 上，所有外键引用必须在事务提交之前再次有效。 SQLite 在提交时验证每个引用，而 PostgreSQL 只推迟检查用`.deferrable()`创建的外键。

<a name="check-constraints"></a>
## 检查约束条件

检查约束对写入表的每一行强制执行一个条件，例如确保产品的价格永远不会为负。数据库拒绝任何违反约束的插入或更新。使用[查询生成器条件 API](queries.md#conditions)构建表达式：

```rust
use laravel::db::col;

tx.schema()
    .create("products", |table| {
        table.id();
        table.decimal("price", 8, 2);
        table.check("products_price_check", col("price").ge(0));
    })
    .await?;
```

要删除现有的检查约束，请调用`table.drop_check("products_price_check")`。

<a name="vector-columns"></a>
## 向量列

向量列存储[向量相似度](queries.md#vector-similarity)个查询的固定长度嵌入。它们在 PostgreSQL（带有`pgvector`扩展）和 MariaDB 11.7 或更高版本上受支持。在 PostgreSQL 上，在服务器上安装`pgvector`，然后调用`ensure_vector_extension`为您的数据库启用它。 MariaDB 有内置的向量支持，因此请跳过该调用：

```rust
use laravel::db::Driver;

if tx.driver() == Driver::Postgres {
    tx.schema().ensure_vector_extension().await?;
}

tx.schema()
    .create("documents", |table| {
        table.id();
        table.string("title");
        table.vector("embedding", 3).index();
    })
    .await?;
```

使用嵌入模型返回的维度数。本例使用从[向量相似度示例](queries.md#vector-similarity)开始的三维嵌入。

直接将`.index()`链接到`vector`列会自动创建一个余弦距离向量索引（HNSW 在 PostgreSQL 上带有`vector_cosine_ops`，或者在 MariaDB 上带有`VECTOR INDEX ... DISTANCE=cosine`）。当向`alter`内的现有列添加向量索引时，调用`table.vector_index("embedding")`而不是`table.index("embedding")`。 MariaDB支持每个表最多索引一个向量列，并且该列必须是`NOT NULL`。

<a name="changing-large-tables"></a>
## 修改大表

如果数据库重写行或锁定写入，则在新表上立即完成的更改可能会阻塞繁忙的生产表几分钟。每个数据库引擎都提供特定的选项来保持表在更改期间可用。

在 PostgreSQL 上，创建索引通常会阻止对表的写入，直到索引完成构建。链接`.online()`以发出`CREATE INDEX CONCURRENTLY`，以便可以继续写入。由于 PostgreSQL 不允许在事务内并发创建索引，因此将其放置在接受`&AnyConnection`的[非事务性迁移](migrations.md#running-a-migration-without-a-transaction)中。其他数据库忽略`.online()`：

```rust
use laravel::db::AnyConnection;

pub async fn migrate(db: &AnyConnection) -> laravel::Result<()> {
    db.schema()
        .alter("users", |table| {
            table.index("last_seen_at").online();
        })
        .await
}
```

在 MySQL 和 MariaDB 上，链接`.instant()`通过仅更新表元数据而不复制行来添加、修改或删除列。在列、索引或外键上链接`.lock(..)`会限制语句允许的锁定级别：`Lock::None`允许并发读取和写入，而`Lock::Shared`允许并发读取。如果数据库无法在这些约束下执行操作，则语句将失败，而不是复制或锁定表。其他数据库忽略这两个选项：

```rust
use laravel::db::schema::Lock;

tx.schema()
    .alter("orders", |table| {
        table.string("coupon").nullable().instant();
        table.index("coupon").lock(Lock::None);
    })
    .await?;
```

<a name="inspecting-the-schema"></a>
## 检查架构

您可以通过迁移或控制台命令检查数据库的现有表、列和索引：

```rust
if !tx.schema().has_table("flights").await? {
    // ...
}

if tx.schema().has_column("users", "email").await? {
    // ...
}
```

| 方法 | 退货 |
| --- | --- |
| `has_table(table)` | 表是否存在 |
| `has_column(table, column)`, `has_columns(table, columns)` | 表是否具有给定列或所有给定列 |
| `has_index(table, index)`, `has_unique(table, index)` | 表是否具有具有该名称或在这些列上的索引或唯一索引 |
| `has_view(view)` | 视图是否存在 |
| `tables()`, `views()`, `types()` | 数据库的表、视图和 PostgreSQL 类型 |
| `columns(table)`, `indexes(table)`, `foreign_keys(table)` | 表的列、索引和外键 |

列类型名称和默认表达式以每个数据库引擎的本机格式返回，因此它们在 PostgreSQL、MySQL、MariaDB 和 SQLite 之间有所不同。
