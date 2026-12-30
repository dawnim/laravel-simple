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

不同数据库的`CREATE TABLE`和`ALTER TABLE`语法略有差异，为 PostgreSQL 编写的建表 SQL 未必能直接在同事电脑上的 SQLite 中执行。使用 Laravel 的数据库结构构造器，只需用 Go 描述一次表、列和索引。Laravel 会生成对应数据库的 SQL，同一份代码可以运行在 PostgreSQL、MySQL、MariaDB 和 SQLite 上。

大多数时候您将在[数据库迁移](migrations.md)中使用模式构建器。 `schema`包的功能更改`ctx`运行的数据库的表，在迁移中是迁移的事务。例如，此迁移传递`schema.Create`一个描述`posts`表的函数：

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
		table.String("slug").Unique()
		table.Text("body").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "published_at")
	})
}
```

`schema`包中的每个函数在您调用它后立即运行其更改并返回错误，因此进行多次更改的迁移会在进行下一次更改之前检查每个错误：

```go
if err := schema.DropIfExists(ctx, "drafts"); err != nil {
	return err
}

return schema.Rename(ctx, "articles", "posts")
```

<a name="tables"></a>
## 数据表

<a name="creating-tables"></a>
### 创建表

要创建新表，请传递`schema.Create`表的名称和函数。该函数接收`*schema.Blueprint`，然后将表的列、索引和外键添加到蓝图中：

```go
return schema.Create(ctx, "flights", func(table *schema.Blueprint) {
	table.ID()
	table.String("name")
	table.String("airline")
	table.Timestamps()
})
```

<a name="changing-tables"></a>
### 修改表结构

要更改已存在的表，请使用相同类型的函数调用`schema.Alter`。 `Alter`将您定义的每一列添加到表中，而`RenameColumn`和`DropColumn`等方法则更改表已有的列：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.Integer("votes").Default(0)
	table.RenameColumn("bio", "about")
	table.DropColumn("legacy_flags")
})
```

SQLite 无法就地进行某些更改，例如更改或删除列或添加外键。对于这些更改，Laravel 会为您重建表并保留其行和索引。

<a name="renaming-and-dropping-tables"></a>
### 重命名和删除表

要为表指定新名称，请拨打`schema.Rename`。要删除表及其行，请调用`schema.Drop`或`schema.DropIfExists`：

```go
if err := schema.Rename(ctx, "articles", "posts"); err != nil {
	return err
}

return schema.Drop(ctx, "legacy_posts")
```

当表不存在时`Drop`返回错误，`DropIfExists`不存在则返回错误。重命名表不会重命名其索引或外键，因此稍后的迁移会按旧名称删除它们，例如`articles_user_id_foreign`。

<a name="table-options"></a>
### 表选项

您可以在`Create`的蓝图上设置这些选项。 MySQL 和 MariaDB 使用所有这些，其他数据库忽略它们不支持的选项：

| 方法 | 效果 |
| --- | --- |
| `table.Temporary()` | 创建一个临时表，只有此数据库会话才能看到该表 |
| `table.Engine("InnoDB")` | 设置MySQL和MariaDB存储引擎 |
| `table.Charset("utf8mb4")` | 设置 MySQL 和 MariaDB 默认字符集 |
| `table.Collation("utf8mb4_unicode_ci")` | 设置 MySQL 和 MariaDB 默认排序规则 |
| `table.Comment("Blog posts")` | 添加对 PostgreSQL、MySQL 和 MariaDB 的注释。在`Alter`下也有效 |

<a name="columns"></a>
## 列

<a name="column-types"></a>
### 列类型

该蓝图具有针对每种常见列类型的方法。除非该方法显示为`()`，否则它将采用列的名称：

| 方法 | 列 |
| --- | --- |
| `ID()` | 自增大整数主键，名为`id` |
| `Increments`, `BigIncrements`, `MediumIncrements`, `SmallIncrements`, `TinyIncrements` | 该大小的自动递增整数主键 |
| `Integer`, `BigInteger`, `MediumInteger`, `SmallInteger`, `TinyInteger` | 该大小的整数 |
| `Float`, `Double` | 浮点数 |
| `Decimal(name, total, places)` | 精确的小数，小数点后有`total`位，其中`places`位 |
| `Boolean` | 一个布尔值 |
| `Char`, `String` | 最多 255 个字符的文本。用`.Length(n)`设置另一个长度 |
| `TinyText`, `Text`, `MediumText`, `LongText` | 较长的文字。只有 MySQL 和 MariaDB 区分大小 |
| `Enum(name, "draft", "published")` | 文本必须是列出的值之一 |
| `Set(name, "parking", "wifi")` | MySQL 和 MariaDB 上任意数量的列出值 |
| `JSON`, `JSONB` | JSON 文档。只有PostgreSQL区分`JSONB` |
| `Date`, `Time`, `TimeTZ` | 日历日期或一天中的某个时间。只有PostgreSQL存储`TimeTZ`的时区 |
| `DateTime` | 没有时区的挂钟日期和时间，例如无论发生在 9:00 的约会 |
| `Timestamp` | Laravel 在 UTC 中写入的某个时刻：PostgreSQL 上的`timestamp`，MySQL、MariaDB 和 SQLite 上的`datetime` |
| `Timestamps()` | 可为空的`created_at`和`updated_at`时间戳 |
| `SoftDeletes()` | 可为空的`deleted_at`时间戳 |
| `Year` | 一年 |
| `Binary` | 二进制数据 |
| `UUID`, `ULID` | UUID 或 ULID |
| `ForeignID`, `ForeignUUID`, `ForeignULID` | 另一张数据表的钥匙，准备[外键](#foreign-keys) |
| `IPAddress`, `MACAddress` | 一个网络地址 |
| `Geometry`, `Geography` | 空间值。 PostgreSQL 需要 PostGIS 扩展 |
| `Vector(name, dimensions)` | [向量列](#vector-columns)的固定长度嵌入 |
| `Morphs`、`UUIDMorphs`、`ULIDMorphs`及其`Nullable`形式 | `{name}_type`和`{name}_id`列都有索引 |
| `RememberToken()` | 100 个字符的可为空的`remember_token` |

无论您将其扫描到[模型](models.md)还是您自己的结构中，每一列都会读入每个数据库上相同的 Go 类型：

| 列 | 围棋型 |
| --- | --- |
| `ID`、`ForeignID`、整数 | `int64`，或者更小的整数，如`int32` |
| `Float`, `Double` | `float64` |
| `Decimal` | [`numeric.Decimal`](database.md#dates-times-and-decimals)，所以没有丢失数字 |
| `Boolean` | `bool` |
| `Char`、`String`、文本类型、`Enum`、`Set`、`ULID`、`MACAddress` | `string` |
| `UUID`, `ForeignUUID` | `uuid.UUID`，来自标准库的`uuid`包 |
| `IPAddress` | `netip.Addr`，来自`net/netip` |
| `JSON`, `JSONB` | 您自己输入[`db.JSON`](database.md#json-columns-and-types-of-your-own)或`string`或`[]byte` |
| `Date` | [`date.Date`](time.md#calendar-dates)或`time.Time` |
| `DateTime`、`Timestamp`、`Timestamps()`、`SoftDeletes()`栏 | `time.Time` |
| `Time`, `TimeTZ` | `string` |
| `Year` | `int64` |
| `Binary` | `[]byte` |
| `Vector` | `db.Vector` |

当某列为`.Nullable()`时，将其读入指向其类型的指针，如`*string`或`*time.Time`。当列包含 NULL 时，指针为零。

<a name="column-modifiers"></a>
### 列修饰符

除非您另有说明，否则列均为`not null`。要更改列的定义，请将修饰符链接到列上。例如，此列最多可容纳 50 个字符，允许 NULL，并有注释：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.String("nickname").Length(50).Nullable().Comment("Shown next to posts")
})
```

| 修饰符 | 效果 |
| --- | --- |
| `.Nullable()` | 允许 NULL |
| `.Default(value)` | 将列的[默认值](#defaults)设置为插入，将其排除在外 |
| `.UseCurrent()` | 将日期或时间列默认为当前时间 |
| `.UseCurrentOnUpdate()` | 在 MySQL 和 MariaDB 上，每当行发生更改时，将时间戳设置为当前时间 |
| `.StoredAs(expr)`, `.VirtualAs(expr)` | 定义一个[生成的列](#generated-columns) |
| `.Unsigned()` | 在 MySQL 和 MariaDB 上使数字无符号 |
| `.AutoIncrement()` | 使整数自动递增，这也使其成为主键 |
| `.StartingValue(1000)` | 设置 PostgreSQL、MySQL 和 MariaDB 上自动递增列的第一个值 |
| `.Length(n)` | 设置`String`、`Char`或`Binary`列的长度 |
| `.Precision(n)` | 设置时间列保留的秒小数位，代替连接的[时间精度](database.md#time-precision)或`Float`的位 |
| `.Comment(text)` | 添加对 PostgreSQL、MySQL 和 MariaDB 的评论 |
| `.Charset(name)`, `.Collation(name)` | 设置 MySQL 和 MariaDB 上文本列的字符集或其排序规则 |
| `.After(column)`, `.First()` | 在 MySQL 和 MariaDB 上放置一个新列 |
| `.Invisible()` | 在 MySQL 和 MariaDB 上将列保留在`select *`之外 |
| `.Instant()`, `.Lock(schema.LockNone)` | 在 MySQL 和 MariaDB 上，更改[大数据表](#changing-large-tables)而不复制其行或阻止写入 |
| `.Primary()`, `.Unique()`, `.Index()`, `.FullText()`, `.SpatialIndex()` | 在该列上添加[指数](#indexes) |

MySQL或MariaDB上要在给定列后添加几列，例如`password`后的地址行，请将它们定义在`table.After`内。每列都紧跟在其前面的列之后，因此这些列保持您写入它们的顺序。其他数据库将列添加到表的末尾：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.After("password", func(table *schema.Blueprint) {
		table.String("address_line1")
		table.String("address_line2").Nullable()
		table.String("city")
	})
})
```

<a name="defaults"></a>
### 默认值

当插入将列遗漏时，默认值会填充该列。 `.Default`从`db.Raw`中获取字符串、数字、布尔值或原始表达式。 Laravel 将字符串、数字或布尔值转义为数据库的文字，并按照您编写的方式将`db.Raw`表达式复制到 SQL 中：

```go
return schema.Create(ctx, "flights", func(table *schema.Blueprint) {
	table.ID()
	table.String("status").Default("scheduled")
	table.Integer("seats").Default(180)
	table.Boolean("international").Default(false)
	table.JSON("movies").Default("[]")
	table.Date("booked_on").Default(db.Raw("(current_date)"))
})
```

MySQL默认只接受括号内的表达式，例如本例中的`(current_date)`，PostgreSQL和SQLite也接受括号。

对于[模型](models.md)要在其插入中保留一列以便应用数据库的默认值，请标记模型的字段[`db:",default"`](models.md#database-defaults)。

<a name="generated-columns"></a>
### 生成的列

有时，某一列的值始终遵循同一行中其他列的值，例如行项目的总计。生成的列可以让数据库为您计算该值。将SQL表达式传递给`StoredAs`或`VirtualAs`：

```go
return schema.Create(ctx, "line_items", func(table *schema.Blueprint) {
	table.ID()
	table.Integer("price")
	table.Integer("quantity")
	table.Integer("total").StoredAs("price * quantity")
})
```

`StoredAs`每当插入或更新行时计算值，并将该值存储在表中。 `VirtualAs`每次读取列时都会计算值，并且需要 PostgreSQL 18 或更高版本的 PostgreSQL。

<a name="changing-columns"></a>
### 更改列

要更改现有列的类型或修饰符，请在`Alter`中再次定义该列，并以`.Change()`结束链：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.String("name").Length(100).Nullable().Change()
})
```

新定义将替换旧定义，因此请列出该列应保留的每个修饰符。例如，可为空的列如果不再标记为`.Nullable()`，则将变为`not null`。

当 PostgreSQL 无法自行将列的现有值转换为新类型时，请将强制转换传递给`.Using`：

```go
table.Date("birthday").Change().Using("birthday::date")
```

<a name="renaming-and-dropping-columns"></a>
### 重命名和删除列

要重命名或删除列，请在`Alter`中调用`RenameColumn`和`DropColumn`：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.RenameColumn("bio", "about")
	table.DropColumn("legacy_flags", "legacy_notes")
})
```

`DropColumn`采用一个或多个名称，并删除这些列上的索引。您也可以调用`DropTimestamps`、`DropSoftDeletes`、`DropRememberToken`、`DropMorphs`删除`Timestamps`、`SoftDeletes`、`RememberToken`、`Morphs`添加的列。

<a name="indexes"></a>
## 索引

<a name="creating-indexes"></a>
### 创建索引

索引允许数据库在不读取整个表的情况下查找行，并且唯一索引还拒绝具有相同值的第二行。您可以使用列修饰符在一列上添加索引，或者使用蓝图方法在多列上添加索引：

```go
return schema.Create(ctx, "users", func(table *schema.Blueprint) {
	table.ID()
	table.String("email").Unique()
	table.ForeignID("team_id")
	table.Timestamps()

	table.Index("team_id", "created_at")
})
```

| 方法 | 索引 |
| --- | --- |
| `Primary(columns...)` | 主键 |
| `Unique(columns...)` | 唯一索引 |
| `Index(columns...)` | 一个索引 |
| `FullText(columns...)` | PostgreSQL、MySQL 和 MariaDB 上的[全文检索](queries.md#full-text-search)的全文索引 |
| `SpatialIndex(columns...)` | `Geometry`或`Geography`列上的空间索引（SQLite 除外） |
| `VectorIndex(column)` | PostgreSQL 和 MariaDB 上用于[向量相似度](queries.md#vector-similarity)搜索的余弦距离索引 |

Laravel 将索引命名为`{table}_{columns}_{kind}`，例如`users_email_unique`或`users_team_id_created_at_index`。要为索引指定另一个名称，请调用`.Name`：

```go
table.Unique("team_id", "email").Name("users_team_email_unique")
```

要选择索引算法，例如 PostgreSQL 的`JSONB`列的`gin`，请调用`.Algorithm`：

```go
table.Index("attributes").Algorithm("gin")
```

在 PostgreSQL 上，全文索引默认使用`english`文本搜索配置。要使用其他配置，请在索引上调用`.Language("simple")`，并为您的[全文检索](queries.md#full-text-search)提供相同的语言，以便搜索可以使用索引。

<a name="renaming-and-dropping-indexes"></a>
### 重命名和删除索引

要删除或重命名索引，请在`Alter`中传递索引名称：

```go
return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
	table.DropUnique("users_email_unique")
	table.DropIndex("users_team_id_created_at_index")
	table.RenameIndex("users_name_index", "users_display_name_index")
})
```

使用与索引类型相匹配的 drop 方法：`DropUnique`表示唯一索引，`DropFullText`、`DropSpatialIndex`或`DropVectorIndex`表示这些类型，`DropIndex`表示普通索引。 `DropPrimary()`不带参数，因为一张表只有一个主键。

<a name="foreign-keys"></a>
## 外键

外键使数据库检查行的键是否引用存在的行。例如，每个帖子都属于一个用户，因此帖子的`user_id`应该始终与用户的`id`匹配。 `Constrained`在主键列上添加外键，并从列名中找到引用的表，因此`user_id`在`users`上引用了`id`：

```go
return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
	table.ID()
	table.ForeignID("user_id").Constrained().CascadeOnDelete()
})
```

当列名与表不匹配时，用表名调用`References`，如果不是`id`则调用引用的列。要在已定义的列上添加外键（例如由多个列组成的键），请将列传递给`Foreign`。在`Constrained`或`References`之前链接列修饰符，例如`.Nullable()`，因为这些方法返回外键而不是列：

```go
table.ForeignID("author_id").Nullable().References("users").NullOnDelete()
table.ForeignUUID("team_uuid").References("teams", "uuid")
table.Foreign("order_number").References("orders", "number").CascadeOnUpdate()
```

当引用的行被删除或其键发生更改时，数据库需要知道如何处理引用它的行。通过以下方法进行选择：

| 方法 | 效果 |
| --- | --- |
| `CascadeOnDelete()`, `CascadeOnUpdate()` | 删除行，或更改其键 |
| `RestrictOnDelete()`, `RestrictOnUpdate()` | 拒绝改变 |
| `NullOnDelete()`, `NullOnUpdate()` | 将键设置为 NULL |
| `NoActionOnDelete()`, `NoActionOnUpdate()` | 拒绝更改，在语句末尾检查 |

Laravel 将外键命名为`{table}_{columns}_foreign`，例如`posts_user_id_foreign`，您也可以用`.Name`为其指定另一个名称。要删除外键，请将其名称传递给`DropForeign`。要将外键及其列放在一起，请使用列名调用`DropConstrainedForeignID`：

```go
table.DropForeign("posts_user_id_foreign")
table.DropConstrainedForeignID("author_id")
```

<a name="turning-foreign-key-checks-off"></a>
### 关闭外键检查

当您清除或数据填充相关表时，外键会强制您执行命令。例如，您必须先删除评论，然后再删除评论所属的帖子。 `schema.WithoutForeignKeyConstraints`在关闭外键检查的事务中运行您的函数，并在事务结束时重新打开检查，即使您的函数返回错误也是如此。您可以在迁移、[数据填充器](seeding.md)或控制台命令中调用它：

```go
err := schema.WithoutForeignKeyConstraints(ctx, func(ctx context.Context) error {
	if _, err := db.Table("posts").Delete(ctx); err != nil {
		return err
	}

	_, err := db.Table("comments").Delete(ctx)

	return err
})
```

使用函数的`ctx`运行内部查询，因为检查仅在事务连接上关闭。

在 PostgreSQL 和 SQLite 上，每个引用在函数返回时都必须再次有效。 SQLite 在提交之前检查每个引用。 PostgreSQL 无法关闭检查，因此它只会延迟对用`.Deferrable()`创建的外键的检查，直到提交：

```go
table.ForeignID("post_id").Constrained().Deferrable()
```

<a name="check-constraints"></a>
## 检查约束条件

检查约束是每行都必须满足的条件，例如产品价格永远不会为负。无论哪个代码写入该行，数据库都会拒绝任何破坏条件的插入或更新。为检查命名，并用 SQL 编写其条件：

```go
return schema.Create(ctx, "products", func(table *schema.Blueprint) {
	table.ID()
	table.Decimal("price", 8, 2)
	table.Check("products_price_check", "price >= 0")
})
```

检查的条件不能接受绑定参数，因此将每个值写入 SQL 中。要删除支票，请将其名称传递给`Alter`中的`table.DropCheck("products_price_check")`。

<a name="vector-columns"></a>
## 向量列

如果您的应用程序按含义搜索文档，例如查找与用户问题类似的帮助文章，您将在向量列中存储每个文档的嵌入。向量列保存 AI 模型嵌入的维度数，并适用于[向量相似度](queries.md#vector-similarity)查询。向量列适用于具有 pgvector 扩展的 PostgreSQL 以及 MariaDB 11.7 或更高版本。

在 PostgreSQL 上，如果数据库还没有扩展名，`schema.EnsureVectorExtension`会安装 pgvector。 MariaDB 内置了向量，因此在 MariaDB 上该函数不执行任何操作：

```go
func createDocumentsTable(ctx context.Context) error {
	if err := schema.EnsureVectorExtension(ctx); err != nil {
		return err
	}

	return schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Vector("embedding", 1536).Index()
	})
}
```

在向量列上调用`.Index()`会添加余弦距离索引，因此相似性搜索不会读取每一行。要索引已存在的向量列，请在`Alter`中调用`table.VectorIndex("embedding")`而不是`table.Index("embedding")`。 MariaDB每张表最多索引一个向量列，并且该列必须是`not null`。

<a name="changing-large-tables"></a>
## 修改大表

在新表上立即完成的更改可能会阻塞繁忙的生产表几分钟，而数据库会复制其行或对其进行锁定。 PostgreSQL、MySQL 和 MariaDB 都提供了在您更改表时保持表可用的选项。

在 PostgreSQL 上，构建索引会阻止写入表，直到索引准备就绪。并发调用`.Online()`建索引，继续写入。 PostgreSQL 无法在事务内同时建立索引，因此在`All`至[在没有事务的情况下运行迁移](migrations.md#running-a-migration-without-a-transaction)中的迁移条目上设置`NoTransaction`。其他数据库忽略`.Online()`：

```go
// database/migrations/migrations.go
var All = []db.Migration{
	// ...
	{Name: "2026_11_12_090000_index_users_last_seen_at", Run: indexUsersLastSeenAt, NoTransaction: true},
}
```

```go
// database/migrations/2026_11_12_090000_index_users_last_seen_at.go
func indexUsersLastSeenAt(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Index("last_seen_at").Online()
	})
}
```

在 MySQL 和 MariaDB 上，`.Instant()`通过仅更改表的元数据而不复制其行来添加、更改或删除列。 `.Lock(...)`在列、索引或外键上设置数据库在进行更改时可能采取的最强锁定：`schema.LockNone`让读取和写入继续进行，`schema.LockShared`让读取在写入等待时继续进行。如果数据库无法在这些限制内进行更改，则语句将失败，而不是复制或锁定表，因此您可以在部署停止之前发现情况。其他数据库忽略两者：

```go
return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
	table.String("coupon").Nullable().Instant()
	table.Index("coupon").Lock(schema.LockNone)
	table.DropColumn("legacy_notes").Instant()
})
```

<a name="inspecting-the-schema"></a>
## 检查架构

有时迁移需要知道数据库已有的内容，例如早期部署是否手动添加了列。 `schema.HasTable`和`schema.HasColumn`读取数据库当前的schema：

```go
has, err := schema.HasColumn(ctx, "users", "email")
if err != nil {
	return err
}
if !has {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("email").Nullable()
	})
}

return nil
```

`schema`包具有以下读取数据库模式的函数：

| 功能 | 退货 |
| --- | --- |
| `HasTable(ctx, table)` | 表是否存在 |
| `HasColumn(ctx, table, column)`, `HasColumns(ctx, table, columns...)` | 表是否有该列，或者每一列 |
| `HasView(ctx, view)` | 视图是否存在 |
| `HasIndex(ctx, table, nameOrColumns...)`, `HasUnique(...)` | 表是否有索引或唯一索引，具有该名称或按顺序在这些列上 |
| `Tables(ctx)`, `Views(ctx)` | 数据库的表和视图 |
| `Columns(ctx, table)`, `Indexes(ctx, table)`, `ForeignKeys(ctx, table)` | 表的列、索引和外键 |
| `Types(ctx)` | PostgreSQL 数据库自己的类型，例如它的枚举 |

`Columns`返回数据库报告的每列的类型和默认值，因此同一列在 PostgreSQL、MySQL、MariaDB 和 SQLite 上的读取方式不同。
