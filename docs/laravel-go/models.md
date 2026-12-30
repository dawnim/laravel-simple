# 模型入门

- [简介](#introduction)
- [声明模型](#declaring-models)
    - [表名和列名](#table-and-column-names)
    - [主键](#primary-keys)
    - [定义字段](#defining-fields)
    - [数据库默认值](#database-defaults)
    - [时间戳](#timestamps)
    - [枚举列](#enum-columns)
    - [JSON 列](#json-columns)
    - [多列的值](#values-over-several-columns)
- [检索模型](#retrieving-models)
    - [过滤模型](#filtering-models)
    - [聚合值](#aggregates)
    - [与子查询比较](#comparing-with-subqueries)
    - [对结果进行分页](#paginating-results)
    - [范围](#scopes)
    - [分块和流式传输](#chunking-and-streaming)
    - [结果排序](#ordering-results)
    - [模型比较](#comparing-models)
- [从路由中查找模型](#finding-a-model-from-a-route)
    - [自定义密钥](#customizing-the-key)
    - [嵌套模型](#nested-models)
- [创建模型](#creating-models)
    - [从表单中获取值](#taking-values-from-a-form)
    - [批量创建模型](#creating-many-models)
    - [寻找或创建模型](#finding-or-creating-models)
    - [更新插入](#upserts)
    - [复制模型](#replicating-models)
- [更新模型](#updating-models)
    - [仅更新请求发送的字段](#updating-only-the-fields-a-request-sends)
    - [保存每一列](#saving-every-column)
    - [增加一列](#incrementing-a-column)
    - [更新多行](#updating-many-rows)
    - [从数据库重新加载](#reloading-from-the-database)
- [删除模型](#deleting-models)
- [事务中的模型](#models-in-transactions)
- [序列化模型](#serializing-models)
- [钩子](#hooks)
- [事件](#events)
    - [禁用事件](#muting-events)
    - [其中写入运行钩子和事件](#which-writes-run-hooks-and-events)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 内置对象关系映射器（ORM），可以使用普通 Go 结构体操作数据库。每张表对应一个模型，通过模型即可查询、新增、更新和删除记录，省去重复的 SQL。

一个模型实例代表数据库表中的一行。请嵌入 `model.Model`，让 Laravel 记录返回该行的连接以及已加载的[关联](model-relationships.md#reading-loaded-relationships)。主键、时间戳和其他列均由你自行声明。

在开始之前，[配置你的数据库](database.md#configuration)并创建带有[迁移](migrations.md)的模型表。模型位于应用程序的`models`包中，每个模型一个文件，以及包含的`User`模型：

```go
// models/post.go
package models

import (
	"time"

	"go.laravel.com/model"
)

type Post struct {
	model.Model

	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Body        *string    `json:"body"`
	Votes       int64      `json:"votes" db:",default"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
```

可空列使用指针（`*string`，`*time.Time`），Go 将其读作`NULL`的`nil`。 `db:",default"`标签用[数据库默认值](#database-defaults)标记列，允许您在创建记录时省略它并接收数据库分配的值。 `User`字段不是数据库列；它为创作该帖子的用户定义了[关系](model-relationships.md#belongs-to)。

您可以直接从路由处理函数查询模型。每个`model`函数都需要一个`context.Context`承载应用程序的数据库连接，`*web.Request`实现`context.Context`：

```go
package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		WhereGt("votes", 100).
		WhereNotNull("published_at").
		Latest("published_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{"posts": posts})
}
```

`Get`返回`[]models.Post`。当没有行匹配时，它返回一个空切片而不是`nil`，因此 JSON 响应序列化为`[]`而不是`null`。

<a name="declaring-models"></a>
## 声明模型

模型是一个带有`ID`字段和每个[列](#defining-fields)字段的 Go 结构体。每个字段的 Go 类型决定了其列的读写方式，可为空的列是指针（`*T`）。

模型使用标准`json`结构标签序列化为 JSON。要控制 JSON 和 Inertia 响应中显示哪些字段，请查看[序列化模型](#serializing-models)。

<a name="table-and-column-names"></a>
### 表名和列名

Laravel 按惯例推断表名和列名，因此大多数模型不需要覆盖：

| 公约 | 规则 | 覆盖 |
| --- | --- | --- |
| 表 | 蛇形结构体的名称，采用复数形式：`BlogPost`是`blog_posts`，`Category`是`categories` | 实施`TableName() string` |
| 列 | 蛇形格式的字段名称：`UserID`为`user_id`，`PublishedAt`为`published_at`，`GitHubToken`为`git_hub_token` | `db:"is_admin"`场上的标签 |
| 非列字段 | 被 ORM 忽略 | `db:"-"`，或者[关系](model-relationships.md)的`model`标签 |

```go
type Person struct {
	model.Model

	ID    int64  `json:"id"`
	Admin bool   `json:"admin" db:"is_admin"`
	Notes string `json:"-" db:"-"`
}

func (Person) TableName() string {
	return "members"
}
```

<a name="primary-keys"></a>
### 主键

Laravel 决定如何根据`ID`字段的类型和`db`标签生成新的主键。大多数表使用数据库分配的自动递增`int64`键：

| 关键字段 | 新钥匙 |
| --- | --- |
| `int64`、`int32`等整数类型 | 由数据库分配，如`table.ID()`创建的自增列 |
| `uuid.UUID` | `Create`、`FirstOrCreate`、`InsertMany`和`Upsert`取零值时会生成按时间排序的 UUIDv7；添加`db:",default"`标签则交给数据库分配。 |
| `string`已标记`db:",uuid"` | 空时生成版本 7 UUID 字符串 |
| `string`已标记`db:",ulid"` | 为空时生成 26 个字符的 ULID 字符串 |
| 普通`string`或自定义类型 | 创建模型时必须明确提供 |

如果您在创建模型之前自行设置了`uuid.UUID`、`db:",uuid"`或`db:",ulid"`键，Laravel 会保留您的值。实现`encoding.TextUnmarshaler`（例如`uuid.UUID`）的自定义键类型让[`model.FromRoute`](#finding-a-model-from-a-route)从路由参数中解析它。

<a name="defining-fields"></a>
### 定义字段

模型结构上的每个字段对应于其数据库表中的一列。对可为空的列使用指针（`*T`），并使用`db:",default"`标记具有数据库默认值的列，以便在创建记录时可以省略它们。

例如，`Invoice`模型可能会组合数字、精确小数、日历日期、IP 地址和时间戳：

```go
// models/invoice.go
package models

import (
	"net/netip"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Invoice struct {
	model.Model

	ID         uuid.UUID       `json:"id"`
	Number     string          `json:"number"`
	Subtotal   numeric.Decimal `json:"subtotal"`
	Paid       bool            `json:"paid" db:",default"`
	DueOn      *date.Date      `json:"due_on"`
	BilledFrom *netip.Addr     `json:"billed_from"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
```

Laravel 开箱即用地支持以下字段类型（其中任何一个都可以是可空列的指针`*T`）：

| 围棋型 | 进口 | 柱类 |
| --- | --- | --- |
| `int64`、`int32`等整数类型 | 内置 | 有符号和无符号整数 |
| `float32`, `float64` | 内置 | 浮点数 |
| `numeric.Decimal` | `go.laravel.com/numeric` | 确切[小数](database.md#dates-times-and-decimals)（金钱、费率） |
| `bool` | 内置 | 布尔值 |
| `string`，或者自定义字符串类型 | 内置 | 文字/`VARCHAR`、[枚举列](#enum-columns) |
| `[]byte` | 内置 | 二进制 / `BLOB` / `BYTEA` |
| `time.Time` | `time` | 时间戳（`TIMESTAMPTZ`/`TIMESTAMP`） |
| `date.Date` | `go.laravel.com/date` | 日历日期 |
| `uuid.UUID` | `uuid` | [UUID](database.md#enums-uuids-and-ip-addresses) |
| `netip.Addr` | `net/netip` | [IP地址](database.md#enums-uuids-and-ip-addresses) |
| `db.JSON[T]` | `go.laravel.com/db` | [JSON 列](#json-columns) |
| `db.Vector` | `go.laravel.com/db` | 向量嵌入（`pgvector`/MariaDB） |
| `crypt.Encrypted[T]` | `go.laravel.com/crypt` | [加密列](encryption.md#encrypting-model-columns) |

实现`driver.Valuer`和`sql.Scanner`的自定义类型也可以直接用作模型字段。当多个模型共享`CreatedAt`、`UpdatedAt`等列时，可以将它们分组为一个嵌入结构体；它的字段映射到列，就像直接在模型上声明一样。

<a name="database-defaults"></a>
### 数据库默认值

默认情况下，`model.Create`写入每一列，包括保留为零值的字段。当某列有数据库默认值时（例如`status`列默认为`'draft'`），写入Go的零值会用`""`覆盖默认值。

用`db:",default"`标记这些字段。当标记字段保持其零值时，`model.Create`会省略`INSERT`中的列，因此应用数据库默认值，然后将存储的值读回到结构中：

```go
type Order struct {
	model.Model

	ID        int64     `json:"id"`
	Status    string    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

显式设置字段（例如`Order{Status: "paid"}`）会写入您的值。您可以将`default`与自定义列名称结合起来，如`db:"state,default"`所示。

由于 Go 无法区分显式零值和省略字段，因此当需要向默认列写入零值时（例如`active`默认为`true`时的`Active *bool`），请使用指针：`nil`使用数据库默认值，而指向`false`的指针写入`false`。

<a name="timestamps"></a>
### 时间戳

如果您的模型定义了`CreatedAt`和`UpdatedAt`字段（如`time.Time`或`*time.Time`来匹配[`table.Timestamps()`](schema.md#column-types)），Laravel 会自动填充`model.Create`并在每次更新时刷新`UpdatedAt`。如果您在创建模型之前显式设置时间戳，Laravel 会保留您的值，这在导入历史记录时非常有用。

模型查询方法（`Update`、`Increment`、`Decrement`）也保持`updated_at`。原始[`db.Table`](queries.md)查询不会自动设置时间戳，因此需要时显式提供它们。

<a name="enum-columns"></a>
### 枚举列

要将枚举存储在文本列中，请为每个变体定义一个带有常量的字符串类型。命名字符串类型直接作为文本读取和写入，无需额外的方法：

```go
// models/customer.go
package models

import "go.laravel.com/model"

type Plan string

const (
	Free Plan = "free"
	Pro  Plan = "pro"
)

type Customer struct {
	model.Model

	ID    int64  `json:"id"`
	Email string `json:"email"`
	Plan  Plan   `json:"plan"`
}
```

枚举字段直接与查询和写入一起使用，例如`WhereEq("plan", models.Pro)`和`db.Values{"plan": models.Pro}`。要存储带有附加字段的结构化值，请改用[JSON 列](#json-columns)。

<a name="json-columns"></a>
### JSON 列

若某列存储用户偏好、集成设置等结构化 JSON 数据，请定义描述其结构的 Go 结构体，再用 [`db.JSON[T]`](database.md#json-columns-and-types-of-your-own) 包装。在迁移中将列定义为`table.JSON`或`table.JSONB`：

```go
// models/user.go
type Preferences struct {
	Theme         string `json:"theme"`
	Notifications bool   `json:"notifications"`
}

type User struct {
	model.Model

	ID          int64                `json:"id"`
	Email       string               `json:"email"`
	Preferences db.JSON[Preferences] `json:"preferences"`
}
```

`model.Create`将值序列化为JSON，读取模型将其解码为`user.Preferences.V`。要就地更新单个嵌套键而不替换整个 JSON 文档，请在[`model.Update`](#updating-models)中使用箭头符号（`column->key`）。调用`model.Update`会在 SQL 中写入更改并重新加载结构上的列，而在查询上调用`Update`会更新单个语句中的所有匹配行：

```go
err := model.Update(r, &user, db.Values{"preferences->theme": "dark"})

_, err = model.Query[models.User]().
	WhereEq("id", user.ID).
	Update(r, db.Values{"preferences->notifications": false})
```

您还可以使用相同的箭头表示法按 JSON 键过滤模型：

```go
darkModeUsers, err := model.Query[models.User]().
	WhereEq("preferences->theme", "dark").
	Get(r)
```

要了解有关 JSON 路径表达式、`WhereJSONContains`和`WhereJSONLength`的更多信息，请查看[查询生成器的 JSON 列部分](queries.md#json-columns)。

<a name="values-over-several-columns"></a>
### 多列的值

当一个值跨越多个列时，例如您想要单独求和和索引的金额和货币的价格，请定义一个包含这些列的结构体，并用`db:",embed"`标记模型字段：

```go
// models/order.go
type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type Order struct {
	model.Model

	ID       int64 `json:"id"`
	Total    Money `json:"total" db:",embed"`
	Refunded Money `json:"refunded" db:"refund,embed"`
}
```

默认情况下，Laravel 在每个嵌入列前加上模型字段的列名作为前缀，因此`Total`映射到`total_amount`和`total_currency`，`Refunded`（标记为`db:"refund,embed"`）映射到`refund_amount`和`refund_currency`。要使用不带前缀的嵌入结构体的列名称，请匿名嵌入它（`struct { ID int64; Money }`）。

传递`Money`值会填充`model.Create`、`model.Update`和`WhereEq`中的所有基础列，而各个子列可以直接按名称过滤、排序或选取：

```go
order := models.Order{Total: models.Money{Amount: 1500, Currency: "USD"}}
err := model.Create(r, &order)

err = model.Update(r, &order, db.Values{"refund": models.Money{Amount: 500, Currency: "USD"}})

matching, err := model.Query[models.Order]().WhereEq("total", order.Total).Get(r)
large, err := model.Query[models.Order]().WhereGt("total_amount", 1000).Get(r)
```

JSON序列化将嵌入字段表示为嵌套对象（例如`"total": {"amount": 1500, "currency": "USD"}`）。 `db:",embed"`标签也适用于[`db.Table`](queries.md)查询。

<a name="retrieving-models"></a>
## 检索模型

声明模型并迁移其表后，您可以使用`model.Query`和`Get`从表中检索所有记录：

```go
posts, err := model.Query[models.Post]().Get(r)
```

对于过滤、排序、限制或[分页](pagination.md)，在调用`Get`之前链接[查询构造器](queries.md)子句：

```go
posts, err := model.Query[models.Post]().
	WhereNotNull("published_at").
	Latest("published_at").
	Limit(10).
	Get(r)
```

要通过主键检索单个模型，请调用`model.Find`。如果没有行匹配，`Find`返回`*db.NotFoundError`，`web.Fail`自动变成`404`响应：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.Find[models.Post](r, r.PathValue("post"))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}
```

当模型的 key 来自路由参数时，通常会使用[`model.FromRoute`](#finding-a-model-from-a-route)来代替，当参数解析失败时（例如`/posts/hello`），它也会返回`404`。要自行处理缺失行，请选中`db.IsNotFound(err)`，它同时匹配`*db.NotFoundError`和`sql.ErrNoRows`。

要在单个查询中通过 ID 检索多个模型，请将 ID 传递给`FindMany`。它按照查询的顺序返回匹配的模型，并跳过任何没有行的 ID：

```go
posts, err := model.Query[models.Post]().OrderBy("title").FindMany(r, form.PostIDs)
```

要检索与查询匹配的第一个模型，请调用`First`（当没有行匹配时返回`*db.NotFoundError`）。当查询必须精确匹配一行时，请改为调用`Sole`，如果多行匹配，它也会返回`*db.MultipleRowsError`：

```go
post, err := model.Query[models.Post]().
	WhereGt("votes", 100).
	Latest("published_at").
	First(r)

post, err = model.Query[models.Post]().WhereEq("slug", slug).Sole(r)
```

要从模型切片中提取主键，请将切片传递给`model.Keys`：

```go
users, err := model.Query[models.User]().OrderBy("name").Limit(10).Get(r)
if err != nil {
	return web.Fail(err)
}

posts, err := model.Query[models.Post]().WhereIn("user_id", model.Keys(users)).Get(r)
```

要检索单个列而不加载完整模型，请调用`Pluck`获取值的切片或调用`Value`获取第一个匹配行的值：

```go
titles, err := model.Query[models.Post]().OrderBy("title").Pluck[string](r, "title")

title, err := model.Query[models.Post]().WhereEq("id", 1).Value[string](r, "title")
```

> [!NOTE]
> 模型查询选择每一列来填充结构。要包含相关行的计算值（例如每个帖子的评论数），请使用[`WithCount`与其他关系聚合](model-relationships.md#counting-related-models)。要将列的子集选择到自定义结构中，请改用[`db.Table`](queries.md#retrieving-rows)。

<a name="filtering-models"></a>
### 过滤模型

使用运算符助手（`WhereEq`、`WhereNe`、`WhereLt`、`WhereLe`、`WhereGt`、`WhereGe`）或`Where`以及显式运算符来缩小结果范围。您链接的每个子句都与`AND`结合：

```go
posts, err := model.Query[models.Post]().
	WhereEq("user_id", user.ID).
	WhereGe("votes", 10).
	WhereNotNull("published_at").
	Get(r)
```

模型查询支持与查询生成器相同的条件：

| 方法 | 匹配列所在的模型 |
| --- | --- |
| `WhereEq`, `WhereNe`, `WhereLt`, `WhereLe`, `WhereGt`, `WhereGe` | 使用`=`、`<>`、`<`、`<=`、`>`或`>=`与`value`进行比较 |
| `Where(column, operator, value)` | 使用`=`、`<>`、`<`、`<=`、`>`、`>=`、`like`、`not like`与`value`进行比较 |
| `WhereIn(column, values)`, `WhereNotIn` | 是（或不是）在切片中或[子查询](#comparing-with-subqueries)；空切片不匹配任何行 |
| `WhereBetween(column, low, high)` | 落在两个值之间 |
| `WhereNull(column)`, `WhereNotNull` | 是（或不是）`NULL` |
| `WhereLike(column, pattern, caseSensitive)` | 匹配`like`模式（也可以选择`OrWhereLike`、`WhereNotLike`、`OrWhereNotLike`） |
| `WhereColumn(first, operator, second)` | 与同一行的另一列进行比较 |
| `WherePast(column)`, `WhereFuture` | 在当前时间之前（或之后） |
| `WhereToday(column)`, `WhereBeforeToday`, `WhereAfterToday` | 落在 UTC 今天、之前或之后 |

使用`OrWhere`（以及`OrWhereEq`、`OrWhereGt`等）将条件与`OR`连接，用`WhereGroup`将分组条件括在括号中：

```go
posts, err := model.Query[models.Post]().
	WhereNotNull("published_at").
	WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereGt("votes", 100).OrWhereEq("user_id", user.ID)
	}).
	Get(r)
```

当您构建查询时，Laravel 会根据模型的架构验证每个列名称，并在拼写错误时立即出现panic：

```text
model: Post has no column "vots": its columns are id, user_id, title, body, votes, published_at, created_at, updated_at
```

由于未知列会发生panic，因此在将用户提供的列名（例如排序参数）传递给查询子句之前，请始终根据允许列表验证它们。

要按联接表进行过滤，请在其列前添加表名作为前缀。无前缀的列引用模型的表：

```go
posts, err := model.Query[models.Post]().
	Join("users", "users.id", "=", "user_id").
	WhereEq("users.active", true).
	Get(r)
```

对于查询方法未涵盖的数据库特定表达式，请使用`WhereRaw`（跳过列验证）：

```go
posts, err := model.Query[models.Post]().
	WhereGt("votes", 100).
	WhereRaw("extract(dow from created_at) = ?", 1).
	Get(r)
```

模型查询是不可变的值：每个子句返回一个新的构建器而不修改原始构建器，因此您可以将基本查询存储在变量中并从中派生多个查询。

<a name="aggregates"></a>
### 聚合值

模型查询公开与[`db.Table`条查询](queries.md#aggregates)相同的聚合方法：`Count`、`CountDistinct`、`Exists`、`Sum`、`Avg`、`Min`和`Max`。 `Sum`、`Avg`、`Min`和`Max`将它们的结果类型作为类型参数：

```go
published, err := model.Query[models.Post]().WhereNotNull("published_at").Count(r)

hasDrafts, err := model.Query[models.Post]().WhereNull("published_at").Exists(r)

totalVotes, err := model.Query[models.Post]().Sum[int64](r, "votes")
averageVotes, err := model.Query[models.Post]().Avg[*float64](r, "votes")
topVotes, err := model.Query[models.Post]().Max[*int64](r, "votes")
```

当没有行匹配时，`Sum`返回`0`。由于 SQL 在空集上对`Avg`、`Min`和`Max`返回`NULL`，因此当查询可能匹配零行时请求指针类型（例如`*float64`或`*int64`）。

<a name="comparing-with-subqueries"></a>
### 与子查询比较

当过滤器依赖于另一个表中的值或跨行聚合时，请在模型查询（或`db.Table`查询）上调用`Select`并将其直接传递给`WhereIn`或`Where`，以便数据库将其作为单个语句中的子查询进行计算：

```go
banned := model.Query[models.User]().WhereEq("banned", true).Select("id")

posts, err := model.Query[models.Post]().WhereIn("user_id", banned).Get(r)

average := db.Table("posts").SelectRaw("avg(votes)")

popular, err := model.Query[models.Post]().WhereGt("votes", average).Get(r)
```

`Select`像其他子句一样根据模型的字段验证其列名称。

<a name="paginating-results"></a>
### 对结果进行分页

对于较长的模型列表，请将`Get`替换为`Paginate`以返回一页记录以及分页元数据。 `r.Page`从请求中读取当前页码：

```go
posts, err := model.Query[models.Post]().
	WhereNotNull("published_at").
	Latest("published_at").
	Paginate(r, r.Page(15))
```

您还可以使用`SimplePaginate`作为上一个和下一个链接，而无需总行数，或者使用`CursorPaginate`作为大型数据集。要了解有关渲染分页链接和自定义 URL 的更多信息，请查看[分页指南](pagination.md)。

<a name="scopes"></a>
### 范围

范围允许您将可重用的查询约束封装为模型旁边的普通函数，并使用`Scope`应用它们：

```go
// models/post.go
func Popular(q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereGt("votes", 100)
}

func Published(q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereNotNull("published_at")
}
```

```go
posts, err := model.Query[models.Post]().
	Scope(models.Popular).
	Scope(models.Published).
	Latest("published_at").
	Get(r)
```

对于参数化作用域，返回作用域函数：

```go
func By(userID int64) func(*model.Builder[Post]) *model.Builder[Post] {
	return func(q *model.Builder[Post]) *model.Builder[Post] {
		return q.WhereEq("user_id", userID)
	}
}
```

只有在用户输入关键词时才搜索标题，可以使用 [`WhereContainsIf`](queries.md#conditional-clauses)。Laravel 会将 `%` 和 `_` 视为普通字符。要按条件一次应用多个子句，请使用 `When`。

```go
posts, err := model.Query[models.Post]().
	WhereContainsIf(search != "", "title", search).
	When(publishedOnly, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereNotNull("published_at").Latest("published_at")
	}).
	Get(r)
```

<a name="chunking-and-streaming"></a>
### 分块和流式传输

在[控制台命令](console.md)或后台任务中处理数千行时，批量加载记录而不是将整个表保存在内存中。 `ChunkByID`按主键排序的页面遍历表，因此您可以在迭代时安全地更新或删除行：

```go
func DeleteUnvotedPosts(ctx context.Context) error {
	unvoted := model.Query[models.Post]().WhereEq("votes", 0)

	for posts, err := range unvoted.ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, post := range posts {
			if err := model.Delete(ctx, &post); err != nil {
				return err
			}
		}
	}

	return nil
}
```

`LazyByID`在后台获取相同的页面，同时一次生成一个模型（`for post, err := range unvoted.LazyByID(ctx, 100)`）。 `ChunkByIDDesc`和`LazyByIDDesc`按降序遍历主键。

`Chunk`页使用查询自己的`OrderBy`和`OFFSET`，这对于自定义顺序的只读通行证很有用；在更改或删除影响查询过滤器或顺序的行时避免使用它。 `Chunk`、`ChunkByID`、`LazyByID`都支持[预加载](model-relationships.md#eager-loading)。

`Cursor`执行单个查询并一次流式传输一个模型，无需缓冲页面。它不会预加载关系并保持数据库游标打开直到迭代完成，因此请保持循环内的工作简短。

<a name="ordering-results"></a>
### 结果排序

用`OrderBy`指定升序，用`OrderByDesc`指定降序。链式调用可依次添加排序条件；前一条件的值相同时，再按后一条件排序：

```go
posts, err := model.Query[models.Post]().
	OrderByDesc("votes").
	OrderBy("title").
	Get(r)
```

`Latest` 和 `Oldest` 默认按 `created_at` 降序和升序排列，也可以传入其他时间戳列。

```go
posts, err := model.Query[models.Post]().Latest().Limit(10).Get(r)
```

要按另一个表中的值对模型进行排序（例如按最近登录对用户进行排序），请将标量[`db.Table`](queries.md)子查询传递给`OrderBySub`或`OrderBySubDesc`：

```go
lastLogin := db.Table("logins").
	SelectRaw("max(created_at)").
	WhereColumn("logins.user_id", "=", "users.id")

users, err := model.Query[models.User]().OrderBySubDesc(lastLogin).Get(r)
```

要按关系计数排序，请查看[按关系计数排序](model-relationships.md#filtering-by-the-number-of-related-models)。

要按自定义域顺序而不是按字母或数字对行进行排序（例如紧急支持票在高优先级票之前），请使用`InOrderOf`。其值不在列表中的行显示在最后：

```go
// models/ticket.go
package models

import (
	"time"

	"go.laravel.com/model"
)

type Priority string

const (
	Low    Priority = "low"
	Medium Priority = "medium"
	High   Priority = "high"
	Urgent Priority = "urgent"
)

type Ticket struct {
	model.Model

	ID        int64     `json:"id"`
	Priority  Priority  `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}
```

```go
tickets, err := model.Query[models.Ticket]().
	InOrderOf("priority", models.Urgent, models.High).
	OrderBy("created_at").
	Get(r)
```

这首先返回紧急票证，然后返回高优先级票证，然后一起返回低优先级票证和中等优先级票证，并在每组中先返回最旧的票证。

<a name="comparing-models"></a>
### 模型比较

要检查两个模型实例是否代表同一数据库行（例如验证评论的作者是否也写了该帖子），请将指针传递给`model.Is`：

```go
post, err := model.Query[models.Post]().With("user", "comments.user").Find(r, r.PathValue("post"))
if err != nil {
	return web.Fail(err)
}

for _, comment := range post.Comments {
	fromAuthor := model.Is(comment.User, post.User)
	// ...
}
```

`model.Is` 同时比较主键和查询记录的数据库连接。例如，归档数据库和主数据库中 ID 同为 `1` 的用户会被视为不同用户。事务与其所属连接视为同一连接。

修改 `Name` 等字段不会影响比较。如果任一指针为 `nil`、任一 ID 为零，或者只有一个模型记录了连接，`model.Is` 返回 `false`。后续查询使用的连接仍由传入的上下文决定。

<a name="finding-a-model-from-a-route"></a>
## 从路由中查找模型

`model.FromRoute` 默认按模型类型的蛇形名称读取路由参数。例如，`BlogPost` 对应 `{blog_post}`。下面的示例从 `/posts/{post}` 加载 `Post`。

```go
// routes/web.go
route.Get("/posts/{post}", posts.Show).Name("posts.show")
```

```go
func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
```

如果参数名称不同，请显式指定。例如，`/articles/{article}` 可以使用 `model.FromRoute[models.Post](r, "article")`。

`FromRoute` 会将参数解析为模型 `ID` 字段的类型。解析失败或没有匹配行时，它会返回 `*db.NotFoundError`，对应 `404` 响应。如果已有类型正确的键（如 `post.UserID`），可以直接调用 `model.Find`。

```go
author, err := model.Find[models.User](r, post.UserID)
```

<a name="customizing-the-key"></a>
### 自定义密钥

如果模型的每条路由都应通过除`id`之外的列（例如`slug`）解析，则在模型上实现`RouteKeyName() string`：

```go
// models/post.go
func (Post) RouteKeyName() string { return "slug" }
```

当您传递模型时，URL 生成会自动遵循`RouteKeyName`：

```go
return web.RedirectRoute("posts.show", &post) // /posts/hello-world
```

要绑定单个路由上的另一列，同时在其他位置保留`id`，请在路由路径中以冒号命名该列：

```go
// routes/web.go
route.Get("/blog/{post:slug}", posts.Show).Name("blog.show")
```

您还可以使用`model.FromRouteBy`显式指定列，或通过模型查询确定查找范围（对于与查询不匹配的记录返回`404`）：

```go
post, err := model.FromRouteBy[models.Post](r, "post", "slug")

post, err = model.Query[models.Post]().Scope(models.Published).FromRoute(r)
```

<a name="nested-models"></a>
### 嵌套模型

对于嵌套路由如`/users/{user}/posts/{post}`，通过父级的[关系](model-relationships.md#querying-related-models)解析子级。对另一个用户的帖子的请求返回`404`，并且两个用户可以各自拥有具有相同 slug 的帖子：

```go
func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	post, err := model.Related[models.Post](&user).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"user": user, "post": post})
}
```

如果 `User` 有多个指向 `Post` 的关联，请给 `Related` 传入关联名。也可以显式指定路由参数名，例如 `model.Related[models.Post](&user, "published_posts").FromRoute(r, "article")` 只在该用户已发布的文章中查找 `{article}`。

这种写法也适用于 `belongs_to_many` 关联。例如，`/teams/{team}/members/{user}` 只匹配该团队的成员。

<a name="creating-models"></a>
## 创建模型

`model.Create`插入一行并用其生成的主键、[时间戳](#timestamps)和[数据库默认值](#database-defaults)填充结构体：

```go
post := models.Post{Title: "My first post", UserID: user.ID}
if err := model.Create(r, &post); err != nil {
	return web.Fail(err)
}

return web.RedirectRoute("posts.show", &post)
```

当插入违反唯一约束（例如重复的电子邮件地址）时，`db.IsUniqueViolation(err)`返回`true`，因此您可以返回友好的验证错误，而不是使请求失败。

<a name="taking-values-from-a-form"></a>
### 从表单中获取值

从请求输入创建模型时，客户端可以提交表单从未呈现的字段。将请求验证到专用表单结构中，并仅将允许的字段复制到模型中：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: &form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
```

切勿直接验证模型结构中的请求输入，因为这将允许客户端填充敏感列，例如`votes`或`is_admin`。

<a name="creating-many-models"></a>
### 批量创建模型

要在单个事务中插入多个模型，请将切片传递给`model.CreateMany`。每条记录运行其[钩子](#hooks)，调度其[事件](#events)，并接收其生成的密钥；如果任何插入失败，事务将回滚并且切片保持不变：

```go
posts := []models.Post{
	{Title: "Release notes", UserID: user.ID},
	{Title: "Upgrade guide", UserID: user.ID},
}
if err := model.CreateMany(r, posts); err != nil {
	return web.Fail(err)
}

// posts[0].ID and posts[1].ID hold the new IDs...
```

对于批量导入或插入数千行的数据填充器，请使用`model.InsertMany`代替。它执行多行`INSERT`语句，而不读回生成的键，并跳过[钩子](#hooks)和[事件](#events)。

要通过关系创建模型，请查看[创建相关模型](model-relationships.md#creating-related-models)。

<a name="finding-or-creating-models"></a>
### 寻找或创建模型

要检索与一组属性匹配的记录或在不存在匹配行的情况下创建该记录，请调用`model.FirstOrCreate`。首先传递查找属性，然后传递新行的任何附加属性（如果不需要，则传递`nil`）：

```go
// models/tag.go
type Tag struct {
	model.Model

	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

```go
tag, _, err := model.FirstOrCreate[models.Tag](r,
	db.Values{"slug": form.Slug},
	db.Values{"name": form.Name},
)
```

`model.UpdateOrCreate`采用相同的参数，在找到匹配项时使用第二组属性更新现有行：

```go
tag, _, err := model.UpdateOrCreate[models.Tag](r,
	db.Values{"slug": form.Slug},
	db.Values{"name": form.Name},
)
```

两个函数都返回`bool`，表示是否创建了新行：

```go
user, created, err := model.FirstOrCreate[models.User](r,
	db.Values{"email": profile.Email},
	db.Values{"name": profile.Name},
)
if err != nil {
	return web.Fail(err)
}

if created {
	// Queue the welcome email to user.Email...
}
```

为查询列（如 `slug` 或 `email`）添加唯一索引，防止并发请求插入重复记录。如果另一请求抢先插入记录，Laravel 会读取该行。在 MariaDB 上，这次读取可能导致数据库回滚事务。可用 [`db.TransactionWithAttempts`](database.md#handling-deadlocks) 重试整个事务。

<a name="upserts"></a>
### 更新插入

要在单个 SQL 语句中插入新行并更新现有行（例如同步产品提要），请使用模型、唯一标识列以及冲突时要更新的列调用`model.Upsert`：

```go
func ImportProducts(ctx context.Context) error {
	products := []models.Product{
		{SKU: "TSHIRT-M", Name: "T-shirt, medium", Price: 2500},
		{SKU: "TSHIRT-L", Name: "T-shirt, large", Price: 2500},
	}

	_, err := model.Upsert(ctx, products, []string{"sku"}, "name", "price")

	return err
}
```

标识列必须具有唯一索引。发生冲突时，`Upsert`会更新与`updated_at`一起列出的列（或者当没有传递更新列时，除了`id`和`created_at`之外的每个非标识列）。与`InsertMany`一样，`Upsert`不会填充生成的 ID 或运行钩子和事件。

<a name="replicating-models"></a>
### 复制模型

要将现有模型复制到新行（例如从送货地址创建帐单地址），请致电`model.Replicate`。它返回一个带有清零 ID、时间戳和关系的副本，您可以使用`model.Create`修改和插入这些副本：

```go
billing := model.Replicate(shipping)
billing.Kind = "billing"
billing.Instructions = nil

if err := model.Create(r, &billing); err != nil {
	return web.Fail(err)
}
```

重置为零值（例如`Instructions = nil`）的任何字段都会存储`NULL`或创建时该列的数据库默认值。

<a name="updating-models"></a>
## 更新模型

`model.Update`仅写入您与`updated_at`一起指定的列，然后将更新的字段重新加载到结构中：

```go
package posts

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{"title": form.Title}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
```

`model.Update`将每个值与模型的当前字段进行比较，并在没有任何变化时跳过查询，[`Updating` 钩子](#hooks)和[`Updated` 事件](#events)。如果该行不再存在，`Update`返回`*db.NotFoundError`。

要在单个语句中更新多行，请选中[更新多行](#updating-many-rows)。

<a name="updating-only-the-fields-a-request-sends"></a>
### 仅更新请求发送的字段

对于`PATCH`请求或客户端仅发送他们修改的字段的部分表单，将可选字段包装在[`validation.Sometimes`](validation.md#fields-a-request-may-leave-out)中并直接在`db.Values`中传递。 Laravel 解包每个现有字段并省略请求遗漏的任何字段：

```go
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type EditProfile struct {
	Name validation.Sometimes[string]  `json:"name"`
	Bio  validation.Sometimes[*string] `json:"bio"`
}

func (f *EditProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Bio, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[EditProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{
		"name": form.Name,
		"bio":  form.Bio,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

在这种形式下，`{"name": "Taylor"}`更新`name`而不触及`bio`，而`{"bio": null}`清除`bio`而不触及`name`。直接在`db.Values`中传递`Sometimes`值可以跨越`model.Update`、`model.Query[T]().Update`、`model.UpdateJoinRow`、`model.AttachWith`和`model.SyncWith`。

<a name="saving-every-column"></a>
### 保存每一列

当您已经修改了模型结构上的多个字段时，`model.Save`将写入除`id`和`created_at`之外的每一列，刷新`updated_at`，并重新加载存储的行：

```go
published := date.Now(r)
post.Title = "Release notes"
post.PublishedAt = &published

err := model.Save(r, &post)
```

`Save`仅更新现有行，如果模型 ID 为零则返回错误；使用`model.Create`获取新记录。

<a name="incrementing-a-column"></a>
### 增加一列

要在并发下自动调整数字计数器（例如帖子的投票数）而不丢失更新，请使用`model.Increment`或`model.Decrement`。两者都在 SQL 中运行（`votes = votes + 1`），刷新`updated_at`，运行[钩子](#hooks)和[事件](#events)，并使用存储的值更新结构：

```go
err := model.Increment(r, &post, "votes", 1)
err = model.Decrement(r, &post, "votes", 1)
```

对于其他SQL表达式，将`db.Raw`传递给`model.Update`，例如`db.Values{"rating": db.Raw("rating * ?", 1.1)}`。

<a name="updating-many-rows"></a>
### 更新多行

要更新与单个`UPDATE`语句中的查询匹配的每一行而不将模型加载到内存中，请对模型查询调用`Update`。它会自动刷新`updated_at`（除非您显式设置）并返回受影响的行数：

```go
package posts

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func PublishDrafts(r *web.Request) *web.Response {
	user := r.User[models.User]()

	_, err := model.Query[models.Post]().
		WhereEq("user_id", user.ID).
		WhereNull("published_at").
		Update(r, db.Values{"published_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

查询还支持`Increment`和`Decrement`：

```go
changed, err := model.Query[models.Post]().WhereNotNull("published_at").Increment(r, "votes", 1)
```

查询更新根据模型的架构验证列名称，并支持[JSON 路径](#json-columns)和`db.Raw`表达式。因为它们直接在 SQL 中修改行而不对模型进行水化，所以它们不会运行[钩子](#hooks)或分派[事件](#events)。查询更新不能包含连接、`OrderBy`或`Limit`。

<a name="reloading-from-the-database"></a>
### 从数据库重新加载

要重新加载模型以及从数据库中加载的任何关系，请调用`model.Refresh`：

```go
if err := model.Refresh(r, &post); err != nil {
	return web.Fail(err)
}
```

要从数据库获取新副本而不改变现有结构（并且不重新加载关系），请调用`model.Fresh`。如果该行被删除，则两者都返回`*db.NotFoundError`：

```go
stored, err := model.Fresh(r, &post)
```

<a name="deleting-models"></a>
## 删除模型

要删除模型实例，请将其传递给`model.Delete`。如果该行已被删除，`Delete`返回`*db.NotFoundError`：

```go
func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.index")
}
```

要通过主键删除多个模型，同时仍运行每个模型的[`Deleting` 钩子](#hooks)和[`Deleted` 事件](#events)，请调用`model.Destroy`。它在一个事务中加载和删除匹配的行，返回删除的计数并跳过丢失的 ID：

```go
deleted, err := model.Destroy[models.Post](r, form.PostIDs...)
```

要直接在 SQL 中删除匹配行而不加载模型，请在模型查询上调用`Delete`。与[查询更新](#updating-many-rows)一样，查询删除跳过钩子和事件：

```go
deleted, err := model.Query[models.Post]().WhereNull("published_at").Delete(r)
```

<a name="models-in-transactions"></a>
## 事务中的模型

`model`包中的每个函数都针对其`context.Context`所携带的数据库连接执行。在[`db.Transaction`](database.md#transactions)内，将回调的`ctx`传递给每个模型调用，以便所有写入一起提交或回滚：

```go
func Vote(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		vote := models.Vote{PostID: post.ID}
		if err := model.Create(ctx, &vote); err != nil {
			return err
		}

		return model.Increment(ctx, &post, "votes", 1)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}
```

任何传递`r`而不是`ctx`的调用都会在事务之外运行，并且不会因错误而回滚。

<a name="serializing-models"></a>
## 序列化模型

当从`web.JSON`返回或使用标准`json`结构标签作为[Inertia](inertia.md)属性传递时，模型直接序列化为 JSON。

要隐藏敏感列，例如密码哈希、记住令牌或 JSON 响应中的内部注释，请用`json:"-"`标记它们。没有`json:"-"`的[`crypt.Encrypted`](encryption.md#encrypting-model-columns)字段无法封送，因此加密的秘密不会意外泄漏到浏览器：

```go
// models/user.go
type User struct {
	model.Model

	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	InternalNotes *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}
```

标准`json`标签选项照常工作，包括`omitzero`（省略卸载的[模型关联](model-relationships.md#serializing-relationships)和零值）和自定义字段名称，例如`json:"createdAt"`。

当端点需要与模型不同的 JSON 形状时，定义专用响应结构并返回`web.JSON`：

```go
type PublicProfile struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(PublicProfile{ID: user.ID, Name: user.Name})
}
```

<a name="hooks"></a>
## 钩子

一些不变量应该适用于模型的每次写入，无论其源自何处，例如保持文章的标题与其标题同步或防止对锁定的文章进行编辑。模型钩子是指针接收器方法，在行更改之前在每个单模型写入内运行，允许您改变挂起的值或返回错误以中止写入。仅实现您需要的钩子：

```go
// models/article.go
package models

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

var ErrLocked = errors.New("the article is locked")

type Article struct {
	model.Model

	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	Locked    bool      `json:"locked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (a *Article) Creating(ctx context.Context) error {
	a.Slug = slug(a.Title)

	return nil
}

func (a *Article) Updating(ctx context.Context, values db.Values) error {
	if a.Locked {
		return ErrLocked
	}
	if title, ok := values["title"].(string); ok {
		values["slug"] = slug(title)
	}

	return nil
}

func (a *Article) Deleting(ctx context.Context) error {
	if a.Locked {
		return ErrLocked
	}

	return nil
}

func slug(title string) string {
	return strings.ToLower(strings.Join(strings.Fields(title), "-"))
}
```

| 钩子 | 收到 | 跑步 |
| --- | --- | --- |
| `Creating(ctx)` | 即将插入的模型 | 插入之前；插入写入钩子所做的任何更改 |
| `Updating(ctx, values)` | 当前模型和正在写入的`db.Values` | 更新前；更新写入对`values`所做的任何更改 |
| `Deleting(ctx)` | 模型 | 删除之前 |

在`Updating`期间，模型仍然保留其先前的值，而`values`包含传入的更改（或`model.Save`的每一列），因此从`values`读取更新的字段。

钩子在与写入相同的事务内运行，并且`ctx`携带该事务，因此如果写入失败，钩子内进行的任何数据库查询都会回滚。要将`ErrLocked`这样的钩子错误映射到特定的 HTTP 状态，请在处理函数中检查`errors.Is(err, models.ErrLocked)`，或者为错误指定[`StatusCode() int`](errors.md#errors-with-their-own-status)方法。

<a name="events"></a>
## 事件

每次单模型写入后，Laravel 都会调度`model.Created[M]`、`model.Updated[M]`或`model.Deleted[M]`[事件](events.md)。注册一个监听器以对模型写入做出反应，而不会将副作用耦合到处理函数，例如每当新用户注册时发送欢迎电子邮件：

```go
// listeners/send_welcome_email.go
package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func SendWelcomeEmail(ctx context.Context, e model.Created[models.User]) error {
	// Send the welcome email to e.Model.Email...

	return nil
}
```

在`listeners.All`处注册监听器：

```go
// listeners/listeners.go
var All = []laravel.Listener{
	laravel.Listen(SendWelcomeEmail),
}
```

每个模型事件都会在`e.Model`上公开受影响的记录。在[事务](#models-in-transactions)内，监听器会等待事务提交，如果事务回滚，监听器就会被跳过，从而防止因注册失败而发送电子邮件。要在事务内同步运行监听器，请使用[`laravel.ListenAtDispatch`](events.md#running-listeners-in-the-transaction)注册它。

`model.Updated`事件还包括`e.Changes`和`e.Changed(column)`来检查哪些列及其`Old`和`New`值发生了变化：

```go
func NotifyPreviousEmail(ctx context.Context, e model.Updated[models.User]) error {
	change, ok := e.Changed("email")
	if !ok {
		return nil
	}

	// Notify change.Old.(string) that the account now uses e.Model.Email...

	return nil
}
```

<a name="muting-events"></a>
### 禁用事件

要执行写入而不分派模型事件（例如，在不应发送欢迎电子邮件的[数据填充器](seeding.md)内），请传递`event.Muted(ctx)`。模型钩子仍在运行，因此仍会填充派生字段（例如 slugs）：

```go
// database/seeders/users.go
package seeders

import (
	"context"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/models"
)

func users(ctx context.Context) error {
	users := []models.User{
		{Name: "Taylor", Email: "taylor@laravel.com"},
		{Name: "Abigail", Email: "abigail@laravel.com"},
	}

	return model.CreateMany(event.Muted(ctx), users)
}
```

<a name="which-writes-run-hooks-and-events"></a>
### 其中写入运行钩子和事件

钩子和事件仅针对对模型实例进行操作的写入运行。批量查询写入，`model.Upsert`和`model.InsertMany`直接在SQL中修改行，而不需要水化模型，因此它们会跳过两者：

| 写 | 钩子 | 事件 |
| --- | --- | --- |
| `model.Create`、`model.CreateMany`、`model.CreateRelated`、`model.CreateManyRelated` | `Creating` | `Created` |
| `model.FirstOrCreate` | 插入时`Creating` | 插入时`Created` |
| `model.UpdateOrCreate` | 插入时`Creating`，更新时`Updating` | 插入时`Created`，更新时`Updated` |
| `model.Update`、`model.Save`、`model.Increment`、`model.Decrement` | `Updating` | `Updated` |
| `model.Delete`和`model.Destroy` | `Deleting` | 各模型`Deleted` |
| 查询中的`model.Upsert`、`model.InsertMany`和`Update`/`Delete` | 无 | 无 |

<a name="testing"></a>
## 测试

在您的测试中，用[模型工厂](factories.md)数据填充记录，练习您的路由，并用[数据库断言](testing.md#database-assertions)验证数据库状态。您的应用程序的`tests.New`助手[刷新数据库](testing.md#refreshing-the-database)会自动执行，因此每个测试都以干净的模式开始：

```go
// tests/feature/posts_test.go
func TestUsersCanDeleteTheirPosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For(user))

	client.ActingAs(&user).Delete(fmt.Sprintf("/posts/%d", post.ID)).AssertRedirect("/posts")

	client.AssertModelMissing(&post)
}
```

由于自动递增序列在测试中不断递增，因此请针对工厂返回的 ID（例如`post.ID`）而不是硬编码数字（例如`1`）进行断言。要了解有关数据库断言、刷新和数据填充测试数据库以及测试模型事件的更多信息，请查看测试指南的[数据库断言](testing.md#database-assertions)部分。
