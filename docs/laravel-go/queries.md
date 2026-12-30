# 查询构造器

- [简介](#introduction)
- [运行查询](#running-queries)
    - [检索行](#retrieving-rows)
    - [聚合值](#aggregates)
    - [分块和流式传输](#chunking-and-streaming)
- [选择语句](#select-statements)
- [条件](#conditions)
    - [比较列和值](#comparing-columns-and-values)
    - [组合条件](#combining-conditions)
    - [列表和范围](#lists-and-ranges)
    - [子查询与 EXISTS](#subqueries-and-exists)
    - [JSON 列](#json-columns)
    - [日期](#dates)
    - [全文检索](#full-text-search)
    - [向量相似度](#vector-similarity)
- [排序、分组、限制和偏移](#ordering-grouping-limit-and-offset)
- [条件子句](#conditional-clauses)
- [联表查询](#joins)
- [UNION 联合查询](#unions)
- [原始表达式](#raw-expressions)
- [插入记录](#inserts)
    - [批量写入与冲突更新](#upserts)
- [更新](#updates)
    - [更新或插入](#update-or-insert)
    - [从其他数据源更新](#updating-from-another-source)
- [删除](#deletes)
- [连接与事务](#connections-and-transactions)
    - [悲观锁](#pessimistic-locking)
- [调试](#debugging)

<a name="introduction"></a>
## 简介

大部分数据库操作都可以归结为读写记录，例如列出最新帖子、统计订单或归档不再活跃的记录。查询构造器允许你通过调用 Go 方法编写查询，并将结果读取到自定义结构体中。

Laravel 为您的数据库编写 SQL，将每个值绑定为参数，并使用与[原始查询](database.md#running-queries)相同的连接、只读副本和事务在 PostgreSQL、MySQL、MariaDB 或 SQLite 上运行查询。因为[模型](models.md)建立在查询构建器的基础上，所以该页面上的读取、更新和删除也适用于模型查询。

使用 `db.Table` 开始查询一张表。它返回 `*db.Query`，可以先链式添加查询条件，再调用 `Get` 等方法执行。例如，下面的处理器列出最受欢迎的十篇已发布文章。

```go
// handlers/posts/posts.go
package posts

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Post struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Votes       int64      `json:"votes"`
	PublishedAt *time.Time `json:"published_at"`
}

func Index(r *web.Request) *web.Response {
	posts, err := db.Table("posts").
		WhereGt("votes", 100).
		WhereNotNull("published_at").
		OrderByDesc("votes").
		Limit(10).
		Get[Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
```

`Get`返回行切片，按名称将列与字段匹配，如[将行映射到结构](database.md#mapping-rows-to-structs)所述。

查询是普通的 Go 值。每个子句方法都返回一个新查询，原查询保持不变，可以保存、传递给函数或多次执行。只有调用接受上下文的方法（如 `Get`、`Count` 或 `Update`）时，才会访问数据库。在处理器中传入请求 `r`，在任务、命令或自定义函数中传入收到的 `context.Context`。查询使用上下文携带的数据库，并自动加入该上下文所在的[事务](#connections-and-transactions)。

```go
published := db.Table("posts").WhereNotNull("published_at")

total, err := published.Count(ctx)
if err != nil {
	return err
}

posts, err := published.OrderByDesc("votes").Limit(20).Get[Post](ctx)
```

<a name="running-queries"></a>
## 运行查询

<a name="retrieving-rows"></a>
### 检索行

这些方法中的每一个都运行查询并将其读取的内容扫描到您在括号中命名的类型中：

| 方法 | 退货 |
| --- | --- |
| `Get[T](ctx)` | 每一行，如`[]T` |
| `First[T](ctx)` | 第一行，为`T`。没有一行是`*db.NotFoundError` |
| `Find[T](ctx, id)` | `id`列等于`id`的行，为`T`。没有一行是`*db.NotFoundError` |
| `Sole[T](ctx)` | 唯一匹配的行，为`T`。没有一行是`*db.NotFoundError`，有几行是`*db.MultipleRowsError` |
| `Value[V](ctx, column)` | 第一行的一列。没有一行是`*db.NotFoundError` |
| `Pluck[V](ctx, column)` | 每行一列，如`[]V` |
| `Exists(ctx)` | 是否有行匹配 |

例如，您可能会读取用户的电子邮件地址或精选帖子的标题：

```go
email, err := db.Table("users").WhereEq("name", "Taylor").Value[string](ctx, "email")

titles, err := db.Table("posts").WhereEq("featured", true).Pluck[string](ctx, "title")
```

对于可能为 `NULL` 的列，可以使用 `Value[*string]` 读取指针，`NULL` 对应 `nil`。要将结果写入已有的指针，可以使用 `GetInto`、`FirstInto`、`FindInto` 和 `SoleInto`。

`*db.NotFoundError` 会返回 `404`，因此查询单条记录的处理器可以直接将错误传给 `web.Fail`。调用 `Find` 时，请使用 `r.PathInt` 取得整数。如果将 `r.PathValue` 返回的字符串直接传入，PostgreSQL 会拒绝用 `hello` 这样的文本查询整数列，导致请求返回 `500`，而非预期的 `404`。

```go
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}

	post, err := db.Table("posts").Find[Post](r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}
```

<a name="aggregates"></a>
### 聚合值

`Count`和`CountDistinct`返回`int`。 `Sum`、`Avg`、`Min`和`Max`以括号中的类型返回列的聚合：

```go
users, err := db.Table("users").Count(ctx)

votes, err := db.Table("posts").WhereEq("user_id", 42).Sum[int64](ctx, "votes")

rating, err := db.Table("reviews").Avg[*float64](ctx, "stars")

buyers, err := db.Table("orders").WhereMonth("created_at", "=", 11).CountDistinct(ctx, "user_id")
```

没有匹配行时，`Sum` 返回 `0`，`Avg`、`Min` 和 `Max` 则读取到 `NULL`。如果查询可能没有结果，后三个方法可以使用指针类型（如 `Max[*int64]`），此时 `NULL` 对应 `nil`。

将`decimal`列（例如订单总计）求和为[`numeric.Decimal`](database.md#dates-times-and-decimals)，从而保留`float64`四舍五入的每个数字：

```go
import "go.laravel.com/numeric"

revenue, err := db.Table("orders").WhereEq("status", "paid").Sum[numeric.Decimal](ctx, "total")
```

<a name="chunking-and-streaming"></a>
### 分块和流式传输

处理成千上万条记录时，可以用 `ChunkByID` 分批读取，减少内存占用。它返回分页迭代器，按唯一且非空的键排序，支持整数、UUID、ULID 和字符串。每页从上一页最后一个键之后开始，因此可以在循环中更新或删除读到的行。在方括号中指定行类型。

```go
type User struct {
	ID    int64
	Email string
}

inactive := db.Table("users").WhereEq("active", false)

for users, err := range inactive.ChunkByID[User](ctx, 100, "id") {
	if err != nil {
		return err
	}

	ids := make([]int64, len(users))
	for i, user := range users {
		ids[i] = user.ID
	}

	_, err = db.Table("users").
		WhereIn("id", ids).
		Update(ctx, db.Values{"archived": true})
	if err != nil {
		return err
	}
}
```

要从最高到最低移动按键，请使用`ChunkByIDDesc`。 `LazyByID`和`LazyByIDDesc`采用相同的参数并一次生成一行，同时仍然一次查询一页：

```go
for user, err := range db.Table("users").LazyByIDDesc[User](ctx, 500, "id") {
	if err != nil {
		return err
	}

	fmt.Println(user.ID, user.Email)
}
```

`Chunk(ctx, size)`页用限制和偏移代替，因此查询需要`OrderBy`。仅当循环不更改匹配的行时才使用它。 `Cursor`流式传输一个查询的每一行并保持其连接直到循环结束。在事务内部，游标循环内的查询失败并显示`db.ErrCursorOpen`，因此当循环需要写入时，首先读取带有`Get`的行。

<a name="select-statements"></a>
## 选择语句

您可能并不总是想从数据库表中选择每一列。使用`Select`命名您需要的列，包括可选的`as`别名，使用`Distinct`仅返回唯一的行。每次调用`Select`都会添加到查询已读取的列中：

```go
type author struct {
	ID     int64
	Author string
}
authors, err := db.Table("users").Select("id", "users.name as author").Get[author](ctx)

roles, err := db.Table("users").Distinct().Pluck[string](ctx, "role")
```

Laravel 引用您传递给`Select`的每个名称，因此`Select("count(*)")`读取名为`count(*)`的列。要选择表达式，请使用`SelectRaw`：

```go
type userTotal struct {
	UserID        int64
	LifetimeTotal int64
}
totals, err := db.Table("orders").
	Select("user_id").
	SelectRaw("sum(total) as lifetime_total").
	GroupBy("user_id").
	Get[userTotal](ctx)
```

> [!WARNING]
> 尽管 Laravel 引用每个表和列名以防止 SQL 注入，但将不受信任的请求输入作为列名传递仍然会暴露用户不应读取或排序的列。在将用户提供的列名传递给查询之前，始终根据显式允许列表验证用户提供的列名。

<a name="conditions"></a>
## 条件

<a name="comparing-columns-and-values"></a>
### 比较列和值

使用运算符辅助方法进行常见比较，或者当您想显式传递运算符时使用`Where`：

```go
db.Table("users").WhereEq("active", true).WhereGe("votes", 100)

db.Table("users").Where("votes", ">=", 100)
```

| 帮手 | `Or` 帮手 | 操作员 | SQL |
| --- | --- | --- | --- |
| `WhereEq(column, value)` | `OrWhereEq` | `=` | `=` |
| `WhereNe(column, value)` | `OrWhereNe` | `<>`, `!=` | `<>` |
| `WhereLt(column, value)` | `OrWhereLt` | `<` | `<` |
| `WhereLe(column, value)` | `OrWhereLe` | `<=` | `<=` |
| `WhereGt(column, value)` | `OrWhereGt` | `>` | `>` |
| `WhereGe(column, value)` | `OrWhereGe` | `>=` | `>=` |
| `Where(column, "like", value)` | `OrWhere` | `like`, `not like` | `like`, `not like` |

使用任何其他运算符的查询在运行时都会失败，因此来自变量的运算符无法注入 SQL。

`Where` 的值始终作为参数绑定，字符串也会按值处理。要比较同一行的两列，例如筛选创建后又编辑过的文章，请使用 `WhereColumn`。

```go
db.Table("posts").WhereColumn("updated_at", ">", "created_at")
```

`like`运算符在 MySQL 和 SQLite 上忽略大小写，但在 PostgreSQL 上则不然，其中`T%`与`taylor`不匹配。对于在每个数据库上表现相同的模式，请使用`WhereLike`，其最后一个参数表示大小写是否重要。搜索框通常忽略大小写，而优惠券代码可能不会，所以`SUMMER25`和`summer25`是不同的代码：

```go
db.Table("users").WhereLike("name", "%taylor%", false)
db.Table("coupons").WhereLike("code", "SUMMER%", true)
```

`WhereNotLike`采用相同的参数并保留不匹配的行。 `OrWhereLike`和`OrWhereNotLike`将其条件与`or`连接起来。

搜索框可以用 `WhereContains` 匹配列中任意位置的文本，忽略大小写。它将 `%` 和 `_` 视为普通字符，因此搜索 `50%` 不会匹配 `500`。

```go
db.Table("offers").WhereContains("title", "50%")
```

`WhereNull` 检查 `NULL`，`WhereNotNull` 检查 `IS NOT NULL`。与 `nil` 比较也会生成 `is null`，例如 `Where("deleted_at", "=", nil)`。

```go
db.Table("users").WhereNotNull("email_verified_at")
```

在 SQL 中，`Where("team_id", "<>", 2)`会忽略`team_id`为`NULL`的行。当您想要包含这些行时，请使用`WhereDistinctFrom`，它将`NULL`视为其自己的值。 `WhereNotDistinctFrom`是它的相反数，即`NULL`与`NULL`匹配的等式：

```go
var teamID *int64 // nil for users without a team

db.Table("users").WhereDistinctFrom("team_id", 2)
db.Table("users").WhereNotDistinctFrom("team_id", teamID)
```

对于没有方法的数据库特定运算符，例如 PostgreSQL 的正则表达式运算符（`~*`），请用[`WhereRaw`](#raw-expressions)编写条件：

```go
db.Table("users").WhereRaw("email ~* ?", pattern)
```

<a name="combining-conditions"></a>
### 组合条件

每个`Where`添加一个与`and`连接的条件，`OrWhere`添加一个与`or`连接的条件。它们按照 SQL 的方式进行分组，其中`and`位于`or`之前，因此`Where(a).OrWhere(b).Where(c)`的计算结果为`a or (b and c)`。要自己对条件进行分组，请将函数传递给`WhereGroup`，该函数将函数添加的条件包装在括号中：

```go
posts := db.Table("posts").
	WhereNotNull("published_at").
	WhereGroup(func(q *db.Query) *db.Query {
		return q.WhereEq("featured", true).OrWhereGe("votes", 50)
	})
```

```sql
select * from "posts" where "published_at" is not null and ("featured" = $1 or "votes" >= $2)
```

`OrWhereGroup`与`or`一起加入其组。当查询除了`OrWhere`之外还有其他条件时，将`OrWhere`放在一个组中，这样共享函数稍后添加的条件仍然适用于每一行。

<a name="lists-and-ranges"></a>
### 列表和范围

`WhereIn`保留值在切片中的行，`WhereNotIn`保留值不在切片中的行。空切片不匹配`WhereIn`中的任何行，以及`WhereNotIn`中的每一行：

```go
ids := []int64{3, 7, 42}

db.Table("users").WhereIn("id", ids)
db.Table("posts").WhereNotIn("status", []string{"draft", "archived"})
```

`WhereBetween`保留值在包含范围内的行：

```go
db.Table("users").WhereBetween("votes", 1, 100)
```

<a name="subqueries-and-exists"></a>
### 子查询与 EXISTS

您可以将另一个查询传递给`WhereIn`和`WhereNotIn`来过滤子查询的结果，或者作为`Where`中的值与子查询的单个值进行比较。用`db.Table`构建子查询，并省略运行它的方法：

```go
following := db.Table("follows").Select("followed_id").WhereEq("follower_id", 42)

feed := db.Table("posts").WhereIn("user_id", following)

largest := db.Table("orders").SelectRaw("max(total)")

biggestOrders := db.Table("orders").WhereEq("total", largest)
```

当您想将子查询放在比较的左侧时，请使用`WhereSub`。子查询通过表名引用外部查询的列，并带有`WhereColumn`。例如，此查询检索计划名为`"Pro"`的所有用户：

```go
plan := db.Table("plans").Select("name").WhereColumn("plans.id", "=", "users.plan_id")

proUsers := db.Table("users").WhereSub(plan, "=", "Pro")
```

要选择子查询的值作为列，请使用带别名的`SelectSub`。例如，此查询选择每个用户的姓名及其帖子总数作为`posts_count`：

```go
posts := db.Table("posts").SelectRaw("count(*)").WhereColumn("posts.user_id", "=", "users.id")

type author struct {
	Name       string
	PostsCount int64
}
authors, err := db.Table("users").Select("name").SelectSub(posts, "posts_count").Get[author](ctx)
```

要按子查询的值对行进行排序，请使用`OrderBySub`或`OrderBySubDesc`。例如，此查询按最近登录的方式列出用户，从最后登录的用户开始：

```go
lastLogin := db.Table("logins").
	SelectRaw("max(created_at)").
	WhereColumn("logins.user_id", "=", "users.id")

users := db.Table("users").OrderBySubDesc(lastLogin)
```

`WhereExists`匹配子查询至少返回一行的行，`WhereNotExists`匹配其他行。例如，此查询检索至少下了一个订单的每个用户：

```go
orders := db.Table("orders").WhereColumn("orders.user_id", "=", "users.id")

customers := db.Table("users").WhereExists(orders)
```

<a name="json-columns"></a>
### JSON 列

在列名中使用`->`可以读取 JSON 列，使用`[n]`可以读取数组元素。具有路径的列适用于`Where`、`WhereIn`、`WhereNull`、`Select`、`OrderBy`、`GroupBy`以及聚合：

```go
db.Table("users").WhereEq("options->language", "en")
db.Table("users").WhereEq("options->languages[0]", "en")
db.Table("users").WhereEq("options->notifications->mentions", true)
```

与文档保存的类型进行比较：数字表示 JSON 数字，字符串表示 JSON 字符串。在 SQLite 上，`WhereEq("options->size", "3")`与`{"size": 3}`不匹配。

您还可以查询 JSON 数组和对象键。 `WhereJSONContains`保留数组中包含值的行，或切片的每个值，`WhereJSONDoesntContain`保留其他行。 `WhereJSONContainsKey`保留文档具有键的行，即使是包含`null`的行，而`WhereJSONDoesntContainKey`保留其他行。 `WhereJSONLength`比较数组的长度：

```go
db.Table("users").WhereJSONContains("options->languages", "en")
db.Table("users").WhereJSONContains("options->languages", []string{"en", "de"})
db.Table("users").WhereJSONDoesntContainKey("options->theme")
db.Table("users").WhereJSONLength("options->languages", ">", 1)
```

当选定的 JSON 路径包含文本时，它会扫描到`string`。要将路径扫描到结构体字段中，请为其指定一个与该字段匹配的别名：

```go
type userLanguage struct {
	Name     string
	Language string
}
users, err := db.Table("users").Select("name", "options->language as language").Get[userLanguage](ctx)
```

<a name="dates"></a>
### 日期

您可以使用`WhereDate`、`WhereTime`、`WhereYear`、`WhereMonth`或`WhereDay`来比较日期和时间列的一部分。 `WhereDate`和`WhereTime`取文字或`time.Time`：

```go
db.Table("orders").WhereDate("created_at", "=", "2026-10-31")
db.Table("orders").WhereYear("created_at", "=", 2026)
```

这些子句会对列调用函数，使数据库无法使用该列的索引。对于大表，建议直接比较取值范围，例如 `WhereBetween("created_at", start, end)`。

查询逾期发票或当天订单时，经常需要与当前时间比较。`WherePast` 和 `WhereFuture` 将列值与当前时刻比较，`WhereToday`、`WhereBeforeToday` 和 `WhereAfterToday` 则将日期与今天比较。

```go
db.Table("invoices").WherePast("due_at").WhereNull("paid_at")
db.Table("orders").WhereToday("created_at")
db.Table("events").WhereAfterToday("starts_at")
```

要包含现在时，请使用`WhereNowOrPast`、`WhereNowOrFuture`、`WhereTodayOrBefore`或`WhereTodayOrAfter`。日期列中具有`NULL`值的行不符合这些条件。

当查询运行时，这些条件从上下文中读取 Laravel 的 UTC 时钟。当您需要特定用户所在时区的“今天”时，请改为查询该用户一天的开始和结束之间的范围：

```go
chicago, err := time.LoadLocation("America/Chicago")
if err != nil {
	return err
}

start := date.TodayIn(ctx, chicago).In(chicago)
end := start.AddDate(0, 0, 1)

db.Table("orders").WhereGe("created_at", start).WhereLt("created_at", end)
```

<a name="full-text-search"></a>
### 全文检索

`like`条件在大型文本列上会变慢并且无法对其匹配项进行排名。对于文章或帖子的搜索框，请改用全文搜索。 `db.FullText`描述了一种搜索，该搜索匹配其列包含搜索词作为单词而不是精确子字符串的行。它在 PostgreSQL、MySQL 和 MariaDB 上运行。使用`WhereFullText`进行搜索过滤不会对结果进行排序，因此如果您想首先找到最相关的匹配项，请将相同的搜索传递给`OrderByRelevance`：

```go
func Search(r *web.Request) *web.Response {
	var params struct {
		Q string `json:"q"`
	}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	search := db.FullText{Columns: []string{"title", "body"}, Terms: params.Q}

	posts, err := db.Table("posts").
		WhereFullText(search).
		OrderByRelevance(search).
		Limit(10).
		Get[Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
```

全文索引必须与搜索的列完全一致。使用迁移中的 [`table.FullText`](schema.md#creating-indexes) 创建索引，例如 `table.FullText("title", "body")`。

你可以用`db.FullText`的`Mode`字段自定义数据库解析搜索词的方式，用`Language`字段设置PostgreSQL的文本搜索配置，除非你另外设置，否则就是`english`：

```go
search := db.FullText{
	Columns:  []string{"title", "body"},
	Terms:    `"query builder" -legacy`,
	Mode:     db.WebSearch,
	Language: "english",
}
```

| 模式 | 数据库 | 描述 |
| --- | --- | --- |
| `db.NaturalLanguage` | PostgreSQL、MySQL、MariaDB | 默认。 PostgreSQL 将行与每个单词匹配，而 MySQL 和 MariaDB 将行与其中任何单词匹配 |
| `db.WebSearch` | PostgreSQL | 搜索引擎语法：短语的引号，`or`和`-`排除单词 |
| `db.Phrase` | PostgreSQL | 将相邻的单词按顺序匹配 |
| `db.Boolean` | MySQL、玛丽亚数据库 | 布尔模式：必填词前`+`，排除词前`-`，前缀后`*` |
| `db.Expanded` | MySQL、玛丽亚数据库 | 使用最佳匹配的单词扩展搜索 |

使用另一个数据库模式的查询在运行时会失败。 PostgreSQL 对单词进行词干处理，因此“running”会找到“run”。 MySQL没有，所以在`db.Boolean`模式下搜索`run*`来匹配单词开头。

MySQL 和 MariaDB 无法搜索尚未提交的行，并且测试的行永远不会提交，因此插入其搜索的行的测试什么也找不到。将它们插入到以[`laraveltest.SeedOnce`](testing.md#seeding-the-database)运行测试的数据填充器中，其行已提交。

> [!WARNING]
> 对`taylor@example.com`或`C++`等普通输入使用`db.Boolean`模式，可能出现语法错误。此模式只应处理由应用代码构造的检索表达式。处理搜索框输入时，MySQL 使用默认模式，PostgreSQL 使用`db.WebSearch`。

<a name="vector-similarity"></a>
### 向量相似度

向量搜索按语义查找相近的记录。为每行存储一个嵌入向量，即可查询与目标向量最接近的行。支持安装了 [pgvector](https://github.com/pgvector/pgvector) 扩展的 PostgreSQL，以及 MariaDB 11.7 及更高版本。使用 [`table.Vector`](schema.md#vector-columns) 创建向量列。

使用 [AI SDK](ai.md#querying-embeddings) 时，在插入或更新记录时用 `db.Embed` 包裹纯文本，Laravel 会在执行查询前自动生成嵌入向量。

```go
err := db.Table("documents").Insert(ctx, db.Values{
	"title":     "Napa Valley Guide",
	"embedding": db.Embed("Napa Valley has great wine."),
})
```

`WhereVectorSimilarTo(column, target, minSimilarity)` 筛选相似度至少为 `minSimilarity` 的行，按相似度从高到低排列。余弦相似度的范围是 -1 到 1。方向相同的向量得 1，垂直得 0，方向相反得 -1。传入普通字符串会自动生成并缓存查询向量。

```go
type Document struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Embedding db.Vector `json:"-"`
}

documents, err := db.Table("documents").
	WhereVectorSimilarTo("embedding", "best wineries in Napa Valley", 0.4).
	Limit(10).
	Get[Document](ctx)
```

如果已有嵌入向量，例如从另一条记录读取的 `db.Vector`、`ai.Embedding` 或 `[]float32`，可以直接传给 `Insert`、`WhereVectorSimilarTo` 或 `OrderByVectorDistance`。

```go
embedding := db.Vector{0.12, -0.53, 0.88}

documents, err := db.Table("documents").
	WhereVectorSimilarTo("embedding", embedding, 0.4).
	Limit(10).
	Get[Document](ctx)
```

查询向量的维度必须与列一致。若只需查找最相近的几条记录，例如与搜索词或当前文章最接近的五篇文档，可以用 `OrderByVectorDistance("embedding", document.Embedding)` 配合数量限制，也可以直接传入字符串。存储的向量可以读到 `db.Vector` 字段，直接传给以上任一方法。有关向量的生成、缓存及查询，参见 [AI SDK 指南](ai.md#querying-embeddings)。

<a name="ordering-grouping-limit-and-offset"></a>
## 排序、分组、限制和偏移

`OrderBy`按列升序排序查询结果，`OrderByDesc`按降序排序。您可以链接多个调用来按多个列进行排序：

```go
db.Table("users").OrderByDesc("created_at").OrderBy("name")
```

`Latest()` 和 `Oldest()` 默认按 `created_at` 降序和升序排列，也可以指定其他列，例如文章的发布时间。

```go
db.Table("logins").Latest().Limit(10)
db.Table("posts").Oldest("published_at")
```

各数据库对 `NULL` 的排序规则不同，建议使用 `created_at` 这样的非空列排序。

要按指定的值列表排序，例如按客服团队处理工单的状态顺序排列，请使用 `InOrderOf`。不在列表中的值排在最后。

```go
db.Table("tickets").InOrderOf("status", "escalated", "open", "pending").OrderBy("id")
```

`InRandomOrder` 可以随机排序。复用查询时，例如复用信息流查询，可以调用 `Reorder` 清除现有排序条件，再用 `OrderBy` 设置新的排序方式。

```go
quote, err := db.Table("quotes").InRandomOrder().Value[string](ctx, "body")

newest := db.Table("posts").Latest()
byTitle := newest.Reorder().OrderBy("title")
```

要按请求中的方向排序（如 `?direction=desc`），请用 `db.ParseDirection` 解析并传给 `OrderByDirection`。它接受 `asc` 和 `desc`，忽略大小写，其他值会导致请求返回 `400`。

```go
var params struct {
	Direction string `json:"direction"`
}
if err := r.QueryInto(&params); err != nil {
	return web.Fail(err)
}

direction, err := db.ParseDirection(cmp.Or(params.Direction, "asc"))
if err != nil {
	return web.Fail(err)
}

posts := db.Table("posts").OrderByDirection("title", direction)
```

`GroupBy`和`Having`方法对查询结果进行分组并过滤结果组。重复`Having`中的聚合表达式，而不是引用其别名，因为PostgreSQL不允许在`having`子句中使用列别名。 `OrHaving`与`or`连接条件，`HavingRaw`采用任何其他表达式：

```go
type authorCount struct {
	UserID int64
	Posts  int64
}
authors, err := db.Table("posts").
	Select("user_id").
	SelectRaw("count(*) as posts").
	GroupBy("user_id").
	Having("count(*)", ">", 10).
	Get[authorCount](ctx)
```

您可以使用`Limit`和`Offset`来限制返回的行数或跳过给定的行数。 `ForPage(page, perPage)`方法使用从 1 开始的页码同时设置两者：

```go
db.Table("users").OrderBy("id").ForPage(3, 15) // limit 15 offset 30
```

列出帖子的页面通常会显示每个帖子的最新评论。 `Limit(3)`总共会给您三个评论，因此添加`LimitPer("post_id")`来将限制应用于每个帖子的评论。当您通过模型关系加载评论时，带有限制的[约束预加载](model-relationships.md#constraining-eager-loads)会为您执行此操作：

```go
newest := db.Table("comments").
	WhereIn("post_id", postIDs).
	Latest().
	Limit(3).
	LimitPer("post_id")
```

要从请求中读取当前页面并自动生成分页链接，请使用`Paginate`。要了解更多信息，请查看[分页](pagination.md)指南。

导出时若需复用分页查询，可以调用 `WithoutLimit` 移除行数限制，再调用 `Offset(0)` 从第一行开始。原查询仍返回请求指定的页。

```go
page := db.Table("users").OrderBy("id").ForPage(3, 15)
allUsers := page.WithoutLimit().Offset(0)
```

<a name="conditional-clauses"></a>
## 条件子句

搜索页允许自由组合筛选条件。`WhereContainsIf` 和 `WhereEqIf` 只在第一个参数为真时应用相应子句。

例如，传入 [`validation.Sometimes`](validation.md#fields-a-request-may-leave-out) 的 `Present` 字段即可区分 `?votes=0` 和未提供筛选条件。前者只查没有得票的文章，后者则不限票数。

```go
func Search(r *web.Request) *web.Response {
	var filters struct {
		Title string                    `json:"title"`
		Votes validation.Sometimes[int] `json:"votes"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	posts, err := db.Table("posts").
		WhereContainsIf(filters.Title != "", "title", filters.Title).
		WhereEqIf(filters.Votes.Present, "votes", filters.Votes.Value).
		Latest().
		Get[Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
```

如果作者下拉框用 `0` 表示所有作者，可以使用 `WhereEqIf(authorID != 0, "user_id", authorID)`。要一次应用多个子句，请使用 [`When`](models.md#scopes)。

当多个查询共享相同的约束时，将它们提取到接受并返回`*db.Query`的函数中，并应用`Scope`：

```go
func published(q *db.Query) *db.Query {
	return q.WhereEq("status", "published").WhereNotNull("published_at")
}

posts := db.Table("posts").Scope(published).Latest("published_at").Limit(10)
count, err := db.Table("posts").Scope(published).WhereEq("user_id", 42).Count(ctx)
```

<a name="joins"></a>
## 联表查询

使用 `Join`、`LeftJoin` 和 `RightJoin` 连接其他表。每个方法都接受一个可带别名的表名、两个列名及其比较运算符。联表查询时，使用表名或别名限定列名，例如 `o.id`。左连接没有匹配行时，右表的列为 `NULL`，请用指针字段接收。

```go
type orderLine struct {
	ID       int64
	Email    string
	Refunded *int64
}
lines, err := db.Table("orders as o").
	Join("users as u", "u.id", "=", "o.user_id").
	LeftJoin("refunds as r", "r.order_id", "=", "o.id").
	Select("o.id", "u.email", "r.amount as refunded").
	Get[orderLine](ctx)
```

连接条件不止一个时，例如只匹配已批准的退款，可以使用 `JoinOn`、`LeftJoinOn` 或 `RightJoinOn`。在传入的函数中用 `WhereColumn` 比较两列，其他 `Where` 方法用于与值比较。

```go
refunds := db.Table("orders as o").
	LeftJoinOn("refunds as r", func(q *db.Query) *db.Query {
		return q.WhereColumn("r.order_id", "=", "o.id").WhereEq("r.status", "approved")
	}).
	Select("o.id", "r.amount as refunded")
```

对于没有连接条件的笛卡尔积，使用`CrossJoin`：

```go
variants := db.Table("sizes").CrossJoin("colors")
```

您还可以使用`JoinSub`或`LeftJoinSub`连接子查询，为其指定别名。例如，此查询将每个用户与其最近发布的时间戳连接起来：

```go
latest := db.Table("posts").
	Select("user_id").
	SelectRaw("max(created_at) as last_posted_at").
	GroupBy("user_id")

authors := db.Table("users").
	JoinSub(latest, "latest", "latest.user_id", "=", "users.id").
	Select("users.name", "latest.last_posted_at")
```

还可以将子查询和别名传给 `db.TableSub`，直接查询派生表。例如，查找累计消费超过 1,000 的顾客。

```go
totals := db.Table("orders").Select("user_id").SelectRaw("sum(total) as spent").GroupBy("user_id")

bigSpenders, err := db.TableSub(totals, "totals").WhereGt("spent", 1000).Pluck[int64](ctx, "user_id")
```

<a name="unions"></a>
## UNION 联合查询

您可以使用`Union`（删除重复行）或`UnionAll`（保留所有行）组合两个或多个查询的结果。查询必须选择相同数量的列。第一个查询的顺序、限制和偏移量适用于组合结果集，`Count`、`Exists`和[分页器](pagination.md)对组合行进行计数：

```go
noFirstName := db.Table("users").Select("id", "email").WhereNull("first_name")

type userEmail struct {
	ID    int64
	Email string
}
users, err := db.Table("users").
	Select("id", "email").
	WhereNull("last_name").
	Union(noFirstName).
	OrderBy("id").
	Get[userEmail](ctx)
```

<a name="raw-expressions"></a>
## 原始表达式

有时您可能需要插入查询生成器不直接建模的 SQL 表达式，例如窗口函数或自定义算术。原始方法将 SQL 嵌入查询中，并为每个`?`绑定一个值，就像[原始查询](database.md#binding-values)一样。绑定一个列表，用[`db.In`](database.md#binding-values)传递：

| 方法 | 添加 |
| --- | --- |
| `SelectRaw(sql, args...)` | 选定的列 |
| `WhereRaw(sql, args...)`, `OrWhereRaw(sql, args...)` | 括号内为条件 |
| `HavingRaw(sql, args...)` | 团体的条件 |
| `OrderByRaw(sql, args...)` | 一个排序 |

```go
multiplier, minimum := 1.5, 1000
seasons := []int{2025, 2026}

type rankedPlayer struct {
	Name     string
	Position int64
}
ranked, err := db.Table("players").
	Select("name").
	SelectRaw("rank() over (order by score desc) as position").
	WhereRaw("score * ? > ?", multiplier, minimum).
	WhereRaw("season in (?)", db.In(seasons)).
	OrderByRaw("score * ? desc", multiplier).
	Get[rankedPlayer](ctx)
```

要在值的位置使用表达式，例如查找赞成票超过反对票两倍的文章，请用 `db.Raw` 包裹表达式。它可以用作 `Where`、插入或更新操作的值。

```go
db.Table("posts").WhereGt("votes", db.Raw("downvotes * ?", 2))
```

> [!WARNING]
> Laravel 在查询中逐字嵌入原始表达式的 SQL。将输入作为`?`的参数传递，并且永远不要根据用户输入构建 SQL 字符串。

<a name="inserts"></a>
## 插入记录

下列方法通过 `db.Table` 直接写入数据库表。使用模型时，建议调用 [`model.Create`](models.md#creating-models)，Laravel 会自动设置模型的时间戳。使用查询构造器时，需要手动提供 `created_at` 等时间戳列。

使用`Insert`和`db.Values`从列名映射到值以将新行插入表中：

```go
err := db.Table("users").Insert(ctx, db.Values{
	"name":  "Taylor",
	"email": "taylor@example.com",
	"votes": 0,
})
```

要在单个语句中插入多行，请传递多个指定相同列的`db.Values`。当行来自切片时，用`...`传递：

```go
emails := []string{"taylor@example.com", "abigail@example.com", "jess@example.com"}

rows := make([]db.Values, len(emails))
for i, email := range emails {
	rows[i] = db.Values{"email": email, "subscribed": true}
}

err := db.Table("subscribers").Insert(ctx, rows...)
```

由于每个值都以参数形式绑定，大批量插入可能超过数据库的参数上限。导入大量记录时，可用 `slices.Chunk(rows, 1000)` 分批，再逐批调用 `Insert`。

如果表有自增 ID，可以用 `InsertGetID` 插入记录并取回生成的 `id`，例如跳转到新记录的详情页。使用 MySQL 和 MariaDB 时，`id` 必须是表的自增列。

```go
func Store(r *web.Request) *web.Response {
	var form struct {
		Title string `json:"title"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)

	id, err := db.Table("posts").InsertGetID(r, db.Values{
		"title":      form.Title,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", id)
}
```

在您的应用程序中，在插入之前[验证](validation.md)输入。

要静默跳过违反唯一索引的行，请使用`InsertOrIgnore`。它返回插入的行数：

```go
inserted, err := db.Table("users").InsertOrIgnore(ctx,
	db.Values{"id": 1, "email": "taylor@example.com"},
	db.Values{"id": 2, "email": "abigail@example.com"},
)
```

> [!WARNING]
> `InsertOrIgnore` 也可能掩盖重复记录之外的错误。例如，MySQL 和 MariaDB 可能截断过长的字符串后仍插入该行。如果数据无效时必须报错，请使用 `Insert`。

要直接从另一个查询的结果插入行，请使用`InsertUsing`。它以与子查询所选列相同的顺序填充您命名的列，并返回它插入的行数：

```go
inactive := db.Table("users").Select("id", "email").WhereEq("active", false)

archived, err := db.Table("archived_users").InsertUsing(ctx, []string{"user_id", "email"}, inactive)
```

<a name="upserts"></a>
### 批量写入与冲突更新

`Upsert`方法插入尚不存在的行并更新已存在的匹配行。上下文后面的第一个参数提供要插入的行，第二个参数列出标识现有记录的唯一列，第三个参数列出找到匹配行时要更新的列：

```go
_, err := db.Table("flights").Upsert(ctx,
	[]db.Values{
		{"departure": "Oakland", "destination": "San Diego", "price": 99},
		{"departure": "Chicago", "destination": "New York", "price": 150},
	},
	[]string{"departure", "destination"},
	[]string{"price"},
)
```

标识列必须具有唯一索引。传递`nil`作为最后一个参数来更新不属于其中之一的每一列。

当您需要从现有行计算更新值而不是直接替换它们时，请使用`UpsertSet`，它采用要设置的值而不是列列表，并使用`db.Excluded(column)`引用传入值。使用表名称限定现有列，以便 PostgreSQL 可以将它们与传入值区分开来。例如，当路径已存在时，此更新插入会增加页面的视图计数：

```go
_, err := db.Table("page_views").UpsertSet(ctx,
	[]db.Values{{"path": "/", "views": 1}},
	[]string{"path"},
	db.Values{"views": db.Raw("page_views.views + ?", db.Excluded("views"))},
)
```

<a name="updates"></a>
## 更新

使用`Update`和`db.Values`来修改与查询约束匹配的行。它返回匹配的行数，每个值可以是 Go 值、`db.Raw`表达式或[`validation.Sometimes`](validation.md#fields-a-request-may-leave-out)字段（存在时写入该值，不存在时省略该列）：

```go
_, err := db.Table("users").
	WhereEq("id", 1).
	Update(ctx, db.Values{"votes": db.Raw("votes + ?", 1), "name": "Taylor"})
```

为了更新计数器或余额等数字列，查询构建器提供`Increment`和`Decrement`。对于金钱和其他确切金额，请传递`numeric.Decimal`：

```go
_, err := db.Table("users").WhereEq("id", 1).Increment(ctx, "votes", 5)

_, err = db.Table("accounts").WhereEq("id", 42).Decrement(ctx, "balance", numeric.MustParse("25.00"))
```

要更新 JSON 列中的单个字段而不覆盖文档的其余部分，请在列键中使用`->`语法：

```go
_, err := db.Table("users").WhereEq("id", 1).Update(ctx, db.Values{"options->theme": "dark"})
```

表级更新和删除语句中包含连接、分组、排序或行数限制会返回错误。如果需要用这些子句限定写入范围，可以通过 `WhereIn("id", db.Table(...))` 等子查询筛选。

<a name="update-or-insert"></a>
### 更新或插入

如果要更新现有记录或在不存在匹配记录的情况下插入该记录，请使用`UpdateOrInsert`。第一个`db.Values`参数定义用于定位现有行的属性，第二个参数提供要更新或插入的值：

```go
err := db.Table("users").UpdateOrInsert(ctx,
	db.Values{"email": "taylor@example.com"},
	db.Values{"name": "Taylor", "votes": 2},
)
```

因为`UpdateOrInsert`在写入之前检查是否有匹配的行，所以两个并发请求可能都会插入。当您需要原子冲突处理时，首选[`Upsert`](#upserts)。

<a name="updating-from-another-source"></a>
### 从其他数据源更新

有时需要从另一张表或查询为每行取不同的新值。例如，商店在一天结束时集中处理退货，需要按各商品的退货数量补回库存。`UpdateFrom` 可以在一条语句中更新所有商品。依次传入数据源、将源记录与目标记录匹配的函数，以及要设置的值。

```go
returned := db.Table("returns as r").
	Select("product_id").
	SelectRaw("sum(quantity) as quantity").
	WhereNull("processed_at").
	GroupBy("product_id")

updated, err := db.Table("products").UpdateFrom(ctx, returned,
	func(q *db.Query) *db.Query {
		return q.WhereColumn("r.product_id", "=", "products.id")
	},
	db.Values{"stock": db.Raw("products.stock + r.quantity")},
)
```

数据源可以是表名，也可以是查询。使用查询时，通过表名或别名读取源记录。没有匹配记录的商品库存保持不变。语句同时读取两个数据源，需要用表名限定每个读取的列，例如 `products.stock`。每条目标记录最多应匹配一条源记录，可能匹配多条时请先分组。模型查询也提供 `UpdateFrom`，并且会设置模型的 `updated_at` 列。

如果新值已经在应用中，例如仓库盘点得到的数量，可以将 `db.Raw` 用作数据源。PostgreSQL 的 `unnest` 可以将切片转换成多行。

```go
ids := []int64{1, 2, 3}
counts := []int64{40, 12, 0}

_, err := db.Table("products").UpdateFrom(ctx,
	db.Raw("unnest(?::bigint[], ?::bigint[]) as counted (id, stock)", ids, counts),
	func(q *db.Query) *db.Query {
		return q.WhereColumn("counted.id", "=", "products.id")
	},
	db.Values{"stock": db.Raw("counted.stock")},
)
```

<a name="deletes"></a>
## 删除

使用`Delete`删除与您的查询约束匹配的行。它返回已删除的行数。要从表中删除每一行并重置其自动增量计数器，请调用`Truncate`：

```go
_, err := db.Table("users").WhereLt("votes", 10).Delete(ctx)

err = db.Table("sessions").Truncate(ctx)
```

在 PostgreSQL 和 MySQL 上，`Truncate`在另一个表的外键引用的表上失败，因此用`Delete`来清空这样的表。

<a name="connections-and-transactions"></a>
## 连接与事务

除非上下文选择另一个配置的连接，否则查询将针对您的默认数据库连接运行。使用`db.Connection`获取一个上下文，其查询按名称在连接上运行：

```go
reporting := db.Connection(ctx, "reporting")

signups, err := db.Table("events").WhereEq("kind", "signup").Count(reporting)
```

在`db.Transaction`函数内，您使用函数上下文运行的每个查询都在事务中运行，因此所有语句都会一起提交或回滚：

```go
func Transfer(ctx context.Context, from, to, amount int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("accounts").
			WhereEq("id", from).
			Decrement(ctx, "balance", amount)
		if err != nil {
			return err
		}

		_, err = db.Table("accounts").
			WhereEq("id", to).
			Increment(ctx, "balance", amount)
		if err != nil {
			return err
		}

		return db.Table("transfers").Insert(ctx, db.Values{
			"from_id": from,
			"to_id":   to,
			"amount":  amount,
		})
	})
}
```

配置[读写连接](database.md#read-and-write-connections)后，读查询默认使用副本。需要从主库读取时，例如读取另一请求刚写入的行，可以将 `db.Writer(r)` 作为查询上下文。

```go
order, err := db.Table("orders").Find[Order](db.Writer(r), id)
```

<a name="pessimistic-locking"></a>
### 悲观锁

两个并发请求同时读取并更新同一行（如账户余额）时，一次写入可能覆盖另一次写入。在事务中，`LockForUpdate` 会阻止其他事务修改或锁定选中的行，直到事务结束。`SharedLock` 则允许其他事务读取，同时禁止修改。

```go
var ErrInsufficientFunds = errors.New("the account's balance is too low")

func Withdraw(ctx context.Context, id, amount int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		balance, err := db.Table("accounts").
			WhereEq("id", id).
			LockForUpdate().
			Value[int64](ctx, "balance")
		if err != nil {
			return err
		}
		if balance < amount {
			return ErrInsufficientFunds
		}

		_, err = db.Table("accounts").WhereEq("id", id).Decrement(ctx, "balance", amount)

		return err
	})
}
```

锁定查询总是针对写入者运行。 SQLite 不支持行级锁，因此这两种方法都不执行任何操作，但由于它一次只允许一个写入者，因此您可以使用[`db.TransactionWithAttempts`](database.md#handling-deadlocks)安全地重试有争议的事务。

<a name="skipping-or-failing-on-locked-rows"></a>
#### 跳过已锁定的行或立即报错

默认情况下，锁定查询会等待，直到释放冲突的锁。调用`SkipLocked`可以忽略被其他事务锁定的行，这在多个工作人员从共享表中获取任务时很有用，或者调用`NoWait`在行被锁定时立即失败。对于该错误，`db.FailureOf`返回`db.LockTimeout`。当查询没有自己的锁时，这两种方法都会锁定要更新的行。在 MySQL 上，这两种方法都需要 MySQL 8.0 或更高版本，而在 MariaDB 上，它们需要 MariaDB 10.6 或更高版本：

```go
id, err := db.Table("exports").
	WhereNull("started_at").
	OrderBy("id").
	SkipLocked().
	Value[int64](ctx, "id")
```

<a name="locking-specific-tables"></a>
#### 锁定指定的表

联表查询默认锁定所有读取的表中匹配的行。如果只需要修改其中一张表，可以将表名或别名传给 `LockOnly`，让其他事务仍能锁定其余表的记录。下面的查询只锁定订单，顾客记录仍然可用。`LockOnly` 需要 MySQL 8.0 或更高版本，MariaDB 始终锁定所有表的匹配行。

```go
status, err := db.Table("orders as o").
	Join("customers as c", "c.id", "=", "o.customer_id").
	WhereEq("o.id", 42).
	WhereEq("c.active", true).
	LockForUpdate().
	LockOnly("o").
	Value[string](ctx, "o.status")
```

<a name="non-key-updates"></a>
#### 更新非键列

在 PostgreSQL 中，如果新行的外键引用了被 `LockForUpdate` 锁定的行，插入操作也需要等待，例如为已锁定的顾客新建订单。若不会修改该行的键或删除该行，可以使用 `LockForNoKeyUpdate` 允许这些插入操作。MySQL 和 MariaDB 没有这种锁，此方法的效果与 `LockForUpdate` 相同。

```go
credit, err := db.Table("customers").
	WhereEq("id", 7).
	LockForNoKeyUpdate().
	Value[int64](ctx, "credit")
```

<a name="debugging"></a>
## 调试

要检查查询将发送到数据库而不运行它的 SQL 和绑定值，请调用`ToSQL`：

```go
sql, args, err := db.Table("users").WhereGt("votes", 100).ToSQL(ctx)

// On PostgreSQL, sql is: select * from "users" where "votes" > $1
// and args is []any{100}.
```

要查看应用执行的每条查询，请将 `LOG_LEVEL` 设为 `debug`。如果需要处理每条查询，例如上报慢查询，可以注册[查询监听器](database.md#listening-for-queries)。
