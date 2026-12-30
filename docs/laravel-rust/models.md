# 模型入门

- [简介](#introduction)
- [声明模型](#declaring-models)
    - [表名和列名](#table-and-column-names)
    - [主键](#primary-keys)
    - [定义字段](#defining-fields)
    - [时间戳](#timestamps)
    - [枚举列](#enum-columns)
    - [JSON 列](#json-columns)
    - [多列的值](#values-over-several-columns)
- [检索模型](#retrieving-models)
    - [使用类型化列进行过滤](#filtering-with-typed-columns)
    - [聚合值](#aggregates)
    - [与子查询比较](#comparing-with-subqueries)
    - [对结果进行分页](#paginating-results)
    - [范围](#scopes)
    - [分块和流式传输](#chunking-and-streaming)
    - [结果排序](#ordering-results)
    - [模型比较](#comparing-models)
- [路由模型绑定](#route-model-binding)
    - [自定义密钥](#customizing-the-key)
    - [嵌套模型](#nested-models)
- [创建模型](#creating-models)
    - [填充结构](#fill-structs)
    - [必填栏目](#required-columns)
    - [一起创建相关模型](#creating-related-models-together)
    - [逐步构建创建](#building-a-create-in-steps)
    - [寻找或创建模型](#finding-or-creating-models)
    - [插入多行](#inserting-many-rows)
    - [复制模型](#replicating-models)
- [更新模型](#updating-models)
    - [仅更新请求发送的字段](#updating-only-the-fields-a-request-sends)
    - [增加一列](#incrementing-a-column)
    - [逐步构建更新](#building-an-update-in-steps)
    - [更新多行](#updating-many-rows)
    - [从数据库重新加载](#reloading-from-the-database)
- [删除模型](#deleting-models)
- [序列化模型](#serializing-models)
- [钩子](#hooks)
- [事件](#events)
    - [禁用事件](#muting-events)
    - [其中写入运行钩子和事件](#which-writes-run-hooks-and-events)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 包含一个内置的对象关系映射器（ORM），用于使用类型化的Rust结构来处理数据库。每个数据库表都有一个相应的模型，允许您查询、插入、更新和删除记录，同时在编译时检查列名称、关系和类型。

模型是一个用`#[model]`注释的Rust结构，其中每个字段映射到一列，每个实例代表一行。模型建立在与原始表相同的[查询生成器](queries.md)上，并使用`create!`和`update!`宏安全地写入更改。

在开始之前，[配置数据库连接](database.md#configuration)并创建带有[迁移](migrations.md)的模型表。模型位于`src/models/`中，每个模型一个文件，以及包含的`User`模型：

```rust
// src/models/post.rs
use laravel::model::{BelongsTo, model};
use laravel::time::Timestamp;

use crate::models::User;

#[model]
pub struct Post {
    pub id: i64,
    pub user_id: i64,
    pub title: String,
    pub body: Option<String>,
    #[default]
    pub votes: i64,
    #[default]
    pub views: i64,
    pub published_at: Option<Timestamp>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub user: BelongsTo<User>,
}
```

`#[default]`标记具有数据库默认值的列（例如`votes`和`views`），允许您省略`create!`中的这些字段并接收数据库分配的值。 `user`字段不是数据库列；它为创作该帖子的用户定义了[关系](model-relationships.md#belongs-to)。

您可以直接从路由处理函数查询模型：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::Post;

pub async fn index() -> laravel::Result<Page> {
    let posts = Post::query()
        .filter(Post::votes.gt(100) & Post::published_at.is_not_null())
        .order_by(Post::published_at.desc())
        .get()
        .await?;

    Ok(inertia::render("Posts/Index", props! { posts }))
}
```

`Post::votes`和`Post::published_at`是[类型化的列](#filtering-with-typed-columns)。由于每一列都带有其Rust类型，因此将`Post::votes`与字符串进行比较会在编译时失败，而不是在运行时失败。

<a name="declaring-models"></a>
## 声明模型

将`#[model]`应用于名为[领域](#defining-fields)的结构体。每个字段的Rust类型决定了其列的读写方式，可为空的列被包裹在`Option<T>`中。

`#[model]`宏会自动导出`Clone`、`Debug`、`Serialize`，无需您自行导出。要控制哪些字段出现在 JSON 和Inertia响应中，请查看[序列化模型](#serializing-models)。

<a name="table-and-column-names"></a>
### 表名和列名

Laravel 按约定推断表、主键和列名称，因此大多数模型不需要覆盖：

| 公约 | 规则 | 覆盖 |
| --- | --- | --- |
| 连接方式 | 默认连接 | `#[model(connection = "directory")]` |
| 表 | 蛇形结构体的名称，采用复数形式：`BlogPost`是`blog_posts`，`Category`是`categories` | `#[model(table = "people")]` |
| 钥匙 | `id`字段 | `#[key]`在另一个领域 |
| 列 | 字段名称 | `#[column("is_admin")]`在场上 |
| 路由键 | 关键 | `#[model(route_key = "slug")]` |

```rust
use laravel::model::model;
use laravel::str::Uuid;

#[model(table = "people", connection = "directory", route_key = "slug")]
pub struct Person {
    #[key]
    pub uuid: Uuid,
    pub slug: String,
    #[column("is_admin")]
    pub admin: bool,
}
```

`#[model]`生成关联的函数和方法，例如`query`、`find`、`create`、`update`和`delete`，因此结构体字段不能重用这些名称。如果表中有名为`query`的列，请将Rust字段命名为其他名称，并用`#[column("query")]`进行注释。

<a name="primary-keys"></a>
### 主键

Laravel 确定如何根据键字段的类型生成新的主键。大多数表使用数据库分配的自动递增`i64`键：

| 钥匙类型 | 新钥匙 |
| --- | --- |
| `i64`、`i32`等整数类型 | 由数据库分配，如`table.id()`创建的自增列 |
| `Uuid` | `create`生成一个按时间排序的版本7 UUID |
| `Ulid` | `create`生成ULID |
| `String` | 创建模型时必须明确提供 |

<a name="defining-fields"></a>
### 定义字段

模型结构上的每个字段对应于其数据库表中的一列。将可为空的列包裹在`Option<T>`中，并用`#[default]`注释具有数据库默认值的列，以便在创建记录时可以省略它们。

例如，`Invoice`模型可能会组合数字、精确小数、日历日期、IP 地址和时间戳：

```rust
use std::net::IpAddr;

use laravel::model::model;
use laravel::numeric::Decimal;
use laravel::str::Uuid;
use laravel::time::{Timestamp, civil::Date};

#[model]
pub struct Invoice {
    pub id: Uuid,
    pub number: String,
    pub subtotal: Decimal,
    #[default]
    pub paid: bool,
    pub due_on: Option<Date>,
    pub billed_from: Option<IpAddr>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
```

Laravel 开箱即用地支持以下字段类型（对于可为空的列，它们中的任何一个都可以包裹在`Option<T>`中）：

| Rust类型 | 进口 | 柱类 |
| --- | --- | --- |
| `i8`, `i16`, `i32`, `i64` | 预导入模块 | 有符号整数 |
| `u8`, `u16`, `u32`, `u64`, `usize` | 预导入模块 | 无符号整数 |
| `f32`, `f64` | 预导入模块 | 浮点数 |
| `Decimal` | `laravel::numeric::Decimal` | 确切[小数](database.md#decimals)（金钱、费率） |
| `bool` | 预导入模块 | 布尔值 |
| `String` | 预导入模块 | 文字/`VARCHAR` |
| `Vec<u8>` | 预导入模块 | 二进制 / `BLOB` / `BYTEA` |
| `Timestamp` | `laravel::time::Timestamp` | 时间戳（`TIMESTAMPTZ`/`TIMESTAMP`） |
| `civil::Date`, `civil::Time`, `civil::DateTime` | `laravel::time::civil` | 日历日期、时间和日期时间 |
| `Uuid`, `Ulid` | `laravel::str` | UUID 和 ULID |
| `IpAddr`, `Ipv4Addr`, `Ipv6Addr` | `std::net` | IP地址 |
| `Json<T>`, `serde_json::Value`, `#[derive(db::Json)]` | `laravel::db` | [JSON 列](#json-columns) |
| `#[derive(Enum)]` | 预导入模块 | [枚举列](#enum-columns) |
| `Vector` | `laravel::db::Vector` | 向量嵌入（`pgvector`/MariaDB） |
| `Encrypted<T>` | `laravel::crypt::Encrypted` | [加密列](encryption.md#encrypting-model-columns) |
| `PasswordHash` | `laravel::hash::PasswordHash` | 哈希密码 |
| `RememberToken` | `laravel::auth::RememberToken` | 身份验证记住令牌 |

<a name="timestamps"></a>
### Timestamps

如果您的模型定义了`created_at`和`updated_at`字段（如`Timestamp`或`Option<Timestamp>`来匹配[`table.timestamps()`](schema.md#column-types)），Laravel 会自动填充`create!`并在每次更新时刷新`updated_at`。如果您在创建或更新期间显式传递时间戳，Laravel 会保留您的值，这在导入历史记录时非常有用。 Laravel 将模型时间戳截断为连接的[时间精度](database.md#time-precision)，以便它们与数据库存储的内容匹配。

模型查询方法（`update`、`increment`、`decrement`）也保持`updated_at`。批量`insert`调用和原始[`db::table`](queries.md)查询不会自动设置时间戳，因此需要时明确提供它们。

<a name="enum-columns"></a>
### 枚举列

要将Rust枚举存储在文本列中，请与`Clone`、`Debug`、`Serialize`和`Deserialize`一起导出`Enum`。 Laravel 使用其Serde名称存储每个变体（例如`"pro"`和`#[serde(rename_all = "snake_case")]`）：

```rust
// src/models/customer.rs
use laravel::prelude::*;
use laravel::model::model;
use serde::{Deserialize, Serialize};

#[derive(Clone, Copy, Debug, PartialEq, Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
pub enum Plan {
    Free,
    Pro,
}

#[model]
pub struct Customer {
    pub id: i64,
    pub email: String,
    pub plan: Plan,
}
```

枚举列适用于类型化查询和写入，例如`Customer::plan.eq(Plan::Pro)`和`update!(customer { plan: Plan::Pro })`。要存储其变体携带数据的枚举，请派生[`db::Json`](#json-columns)并将其存储在 JSON 列中。

<a name="json-columns"></a>
### JSON 列

当列存储结构化 JSON 数据（例如用户首选项或集成设置）时，为形状定义Rust结构并派生`db::Json`以及`Clone`、`Debug`、`Serialize`和`Deserialize`。在迁移中用`table.json(..)`或`table.jsonb(..)`回退该列：

```rust
// src/models/user.rs
use laravel::db;
use laravel::model::model;
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize, db::Json)]
pub struct Preferences {
    pub theme: String,
    pub notifications: bool,
}

#[model]
pub struct User {
    pub id: i64,
    pub email: String,
    pub preferences: Preferences,
}
```

如果不需要专用的结构体，字段也可以使用`Json<Vec<T>>`、`Json<HashMap<K, V>>`或`serde_json::Value`。

创建带有`db::Json`字段的模型时，传递一个变量或将内联结构体文字包装在`create!`内的括号中，这样它就不会被解析为嵌套的[相关模型](#creating-related-models-together)：

```rust
use laravel::model::create;

let preferences = Preferences {
    theme: "light".into(),
    notifications: true,
};

let mut user = create!(User { email: "taylor@laravel.com", preferences }).await?;
```

要替换整个 JSON 值，请将更新后的结构传递给`update!`：

```rust
use laravel::model::update;

let mut preferences = user.preferences.clone();
preferences.theme = "dark".into();

update!(user { preferences }).await?;
```

要就地更新单个嵌套键而不替换整个 JSON 文档，请使用`db::values!`和箭头符号（`column->key`）调用`update_values`。在模型上调用`update_values`会在 SQL 中写入更改并重新加载模型，而在查询上调用它会更新单个语句中的所有匹配行：

```rust
use laravel::db::values;

user.update_values(values! { "preferences->theme": "dark" }).await?;

User::query()
    .filter(User::id.eq(user.id))
    .update_values(values! { "preferences->notifications": false })
    .await?;
```

您还可以使用`path`直接在键入的列上按 JSON 键过滤模型，使用`->`分隔嵌套键并使用`[n]`索引数组，或者使用`json_contains`和`json_length`检查 JSON 数组成员资格和长度：

```rust
let dark_mode_users = User::query()
    .filter(User::preferences.path("theme").eq("dark"))
    .get()
    .await?;

let email_subscribers = User::query()
    .filter(User::preferences.path("notifications->email").eq(true))
    .filter(User::preferences.path("languages[0]").eq("en"))
    .get()
    .await?;
```

要了解有关 JSON 路径表达式、`json_contains`和`json_length`的更多信息，请查看[查询生成器的 JSON 列部分](queries.md#json-columns)。

<a name="values-over-several-columns"></a>
### 多列的值

当一个值跨越多个列时，例如您想要分别求和和索引的金额和货币的价格，请在包含这些列的结构上派生`db::Embed`并标记模型字段`#[embed]`：

```rust
// src/models/order.rs
use laravel::db;
use laravel::model::model;
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize, db::Embed)]
pub struct Money {
    pub amount: i64,
    pub currency: String,
}

#[model]
pub struct Order {
    pub id: i64,
    #[embed]
    pub total: Money,
    #[embed(prefix = "refunded")]
    pub refunded: Money,
}
```

默认情况下，Laravel 在每个嵌入列前面加上模型的字段名称前缀，因此`total`映射到`total_amount`和`total_currency`，`refunded`映射到`refunded_amount`和`refunded_currency`。传递`#[embed(prefix = "")]`即可使用嵌入结构体的字段名称，不带前缀。嵌入结构应与`db::Embed`一起派生出`Clone`、`Debug`、`Serialize`和`Deserialize`，并且其每个字段都必须是有效的列类型。

传递单个`Money`值会填充`create!`、`update!`、[填充结构](#fill-structs)和查询更新中的所有基础列。将结构体文字括在`create!`内的括号中，这样它就不会被解析为嵌套相关模型：

```rust
use laravel::model::{create, update};

let usd = |amount| Money { amount, currency: "USD".into() };

let mut order = create!(Order {
    total: usd(1500),
    refunded: (Money { amount: 0, currency: "USD".into() }),
})
.await?;

update!(order { refunded: usd(500) }).await?;
```

`Order::total`为每个嵌入字段公开一个类型列，允许您过滤或提取单个子列，或立即将整个嵌入值与`eq`和`ne`进行比较：

```rust
let large_orders = Order::query()
    .filter(Order::total.amount.gt(1000))
    .get()
    .await?;

let currencies = Order::query()
    .pluck(Order::total.currency)
    .await?;

let price = Money { amount: 1500, currency: "USD".into() };

let matching = Order::query().filter(Order::total.eq(&price)).get().await?;
let others = Order::query().filter(Order::total.ne(&price)).get().await?;
```

更新只写入实际发生变化的子列，JSON序列化将字段表示为嵌套对象（如`"total": { "amount": 1500, "currency": "USD" }`）。

<a name="retrieving-models"></a>
## 检索模型

一旦你声明了一个模型并迁移了它的表，你就可以使用`all`从表中检索所有记录：

```rust
use crate::models::Post;

let posts = Post::all().await?;
```

对于过滤、排序、限制或[分页](pagination.md)，请以`Post::query()`开始查询，它包装模型表的[查询生成器](queries.md)，并以`get`结束：

```rust
let posts = Post::query()
    .filter(Post::published_at.is_not_null())
    .order_by(Post::published_at.desc())
    .limit(10)
    .get()
    .await?;
```

要通过主键检索单个模型，请调用`find`，它返回`Option<Post>`：

```rust
let post: Option<Post> = Post::find(1).await?;
```

如果您希望在不存在匹配行时以`404`响应失败，请使用`find_or_fail`。它返回一个`ModelNotFound`错误，Laravel 自动将其转换为`404`响应（为 JSON 客户端呈现``No query results for model `Post` with the key `1`.``或为浏览器呈现 404 错误页面）：

```rust
use laravel::prelude::*;

use crate::models::Post;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<Json<Post>> {
    // Returns a 404 response automatically if no post has this ID...
    let post = Post::find_or_fail(id).await?;

    Ok(Json(post))
}
```

当模型的ID直接来自像这样的路由参数时，您通常会让[路由模型绑定](#route-model-binding)加载模型并自动为您返回`404`。

要在单个查询中通过主键检索多个模型，请将键列表传递给`find_many`：

```rust
let posts = Post::find_many([1, 2, 3]).await?;
```

要检索与条件匹配的第一个模型，请使用`first_where`，或将`first`或`first_or_fail`链接到查询上。与`find_or_fail`一样，当没有行匹配时，`first_or_fail`会响应`404`：

```rust
let post = Post::first_where(Post::title.eq("Hello")).await?;

let post = Post::query()
    .filter(Post::votes.gt(100))
    .order_by(Post::published_at.desc())
    .first()
    .await?;

let post = Post::query()
    .filter(Post::slug.eq(slug))
    .first_or_fail()
    .await?;
```

当你已经有了模型集合并需要它们的主键时，在切片上调用`keys()`或`Vec`按顺序提取它们：

```rust
let users = User::query()
    .order_by(User::name)
    .limit(10)
    .get()
    .await?;

let posts = Post::query()
    .filter(Post::user_id.is_in(users.keys()))
    .get()
    .await?;
```

要检索单个列的值而不对整个模型进行水化，请将类型化列传递给`pluck`（返回`Vec<T>`）或`value`（返回`Option<T>`）。两者都会自动推断列的确切Rust类型：

```rust
let titles = Post::query()
    .order_by(Post::title)
    .pluck(Post::title)
    .await?;

let title = Post::query()
    .filter(Post::id.eq(1))
    .value(Post::title)
    .await?;
```

> [!NOTE]
> 由于填充模型需要每一列，因此模型查询始终选择所有列，并且不会公开`select`或`add_select`。要包含相关记录的计算值，例如每个帖子的评论数，请使用[`with_count`及其他关系聚合](model-relationships.md#counting-related-rows)。要仅选择列的子集到自定义结构中，请改用[`db::table`](queries.md#retrieving-rows)。

<a name="filtering-with-typed-columns"></a>
### 使用类型化列进行过滤

`#[model]`为结构体上的每个字段生成一个类型化列常量，例如`Post::title`和`Post::votes`。每列都提供了类型检查的比较方法，如`eq`、`ne`、`lt`、`gt`、`is_in`和`is_null`，因此在编译时将列与错误类型进行比较会失败：

```rust
let posts = Post::query()
    .filter(Post::user_id.eq(user.id))
    .filter(Post::votes.ge(10))
    .filter(Post::published_at.is_not_null())
    .get()
    .await?;

let selected = Post::query()
    .filter(Post::id.is_in([1, 2, 3]))
    .filter(Post::title.ne("Draft"))
    .get()
    .await?;
```

每个比较接受一个拥有的值、一个引用或相同类型的另一列； `String`列也接受`&str`，`Option<T>`列也接受`T`。与`&`、`|`、`!`组合条件：

```rust
let posts = Post::query()
    .filter(Post::title.starts_with("Laravel") & Post::votes.ge(10))
    .filter(Post::updated_at.gt(Post::created_at))
    .order_by(Post::votes.desc())
    .get()
    .await?;
```

以下是类型列上可用的所有比较和排序方法：

| 方法 | 列 | SQL |
| --- | --- | --- |
| `eq`, `ne`, `lt`, `le`, `gt`, `ge` | 每栏 | `=`, `<>`, `<`, `<=`, `>`, `>=` |
| `is_in(values)`, `is_not_in(values)` | 每栏 | `in (...)`、`not in (...)`。空的`is_in`不匹配任何行，空的`is_not_in`匹配每一行，而[子查询](#comparing-with-subqueries)匹配它返回的行 |
| `between(low, high)` | 每栏 | `between ... and ...` |
| `is_null()`, `is_not_null()` | `Option<T>`栏 | `is null`, `is not null` |
| `like(pattern)` | `String`、`Option<String>`列 | `like`，其中`%`和`_`为通配符 |
| `like_case_sensitive(pattern)` | `String`、`Option<String>`列 | 所有数据库均区分大小写`like` |
| `starts_with`, `ends_with`, `contains` | `String`、`Option<String>`列 | `like`，其中文本中的`%`和`_`仅匹配它们自己 |
| `is_past()`, `is_future()` | `Timestamp`、`Option<Timestamp>`列 | `<`或`>`[当前时间](queries.md#dates) |
| `is_today()`, `is_before_today()`, `is_after_today()` | `Timestamp`、`Option<Timestamp>`列 | 该列的日期`=`、`<`或`>`今天的 UTC 日期 |
| `asc()`, `desc()` | 每栏 | 一个排序 |

您还可以将类型化列传递到查询构建器需要列的任何位置，包括`order_by`、`pluck`和`group_by([Post::user_id])`。

当需要类型化列不建模的SQL条件时，将它们与`db::raw!`组合起来：

```rust
use laravel::db;

let posts = Post::query()
    .filter(Post::votes.gt(100) & db::raw!("extract(dow from created_at) = 1"))
    .get()
    .await?;
```

<a name="aggregates"></a>
### 聚合值

模型查询支持与[`db::table`](queries.md#aggregates)相同的聚合方法，包括`count`、`exists`、`sum`、`avg`、`min`、`max`：

```rust
let published = Post::query()
    .filter(Post::published_at.is_not_null())
    .count()
    .await?;

let has_drafts = Post::query()
    .filter(Post::published_at.is_null())
    .exists()
    .await?;

let total_votes: Option<i64> = Post::query().sum(Post::votes).await?;
let average_votes: Option<f64> = Post::query().avg(Post::votes).await?;
let top_votes: Option<i64> = Post::query().max(Post::votes).await?;
```

<a name="comparing-with-subqueries"></a>
### 与子查询比较

有时，您想要比较的值存在于另一个表中或需要跨行聚合。例如，您可以列出对某个精选帖子发表评论的任何人所撰写的帖子，或者投票数高于网站平均水平的帖子。不要先加载这些值，而是在模型查询上调用`select_column`将其缩小为单列或聚合表达式，并将其传递给`is_in`或任何比较，以便数据库将其作为子查询运行：

```rust
let commented = Comment::query()
    .join("posts", Post::id.eq(Comment::post_id))
    .filter(Post::featured.eq(true))
    .select_column(Comment::user_id);

let posts = Post::query()
    .filter(Post::user_id.is_in(commented))
    .get()
    .await?;

let average = Post::query().select_column(Post::votes.avg());

let popular = Post::query()
    .filter(Post::votes.gt(average))
    .get()
    .await?;
```

您可以传递任何类型的列、列聚合（`count`、`count_distinct`、`sum`、`avg`、`min`、`max`）或`db::table`查询选择单个列。

<a name="paginating-results"></a>
### 对结果进行分页

显示长模型列表时，在模型查询上调用`paginate`可返回单页记录以及页面链接和总计：

```rust
let posts = Post::query()
    .filter(Post::published_at.is_not_null())
    .order_by(Post::published_at.desc())
    .paginate(15)
    .await?;
```

您还可以调用`simple_paginate`进行上一个/下一个分页而不进行总计数查询，或者调用`cursor_paginate`进行大型数据集上基于游标的分页。要了解有关渲染分页链接、无限滚动和自定义页面 URL 的更多信息，请查看[分页指南](pagination.md)。

<a name="scopes"></a>
### 范围

如果您发现自己在查询中重复使用相同的过滤器，例如热门或已发布的帖子，您可以将范围定义为模型上返回`db::Condition`的关联函数，然后将其传递给`filter`：

```rust
use laravel::db::Condition;

impl Post {
    pub fn popular() -> Condition {
        Post::votes.gt(100)
    }

    pub fn is_published() -> Condition {
        Post::published_at.is_not_null()
    }
}

let posts = Post::query()
    .filter(Post::popular() & Post::is_published())
    .get()
    .await?;
```

由于`#[model]`为每个字段定义了一个类型化列常量，因此为范围指定与列字段不同的名称（例如`is_published`而不是`published_at`）。

范围还可以接受参数，例如过滤特定作者的帖子：

```rust
impl Post {
    pub fn by(user: &User) -> Condition {
        Post::user_id.eq(user.id)
    }
}

let posts = Post::query()
    .filter(Post::by(&user) & Post::is_published())
    .get()
    .await?;
```

如果可重用范围除了过滤器之外还需要应用排序、限制或预加载，则接受并返回`Builder<Self>`，并将其链接到任何带有`scope`的查询：

```rust
use laravel::db::Builder;

impl Post {
    pub fn trending(query: Builder<Post>) -> Builder<Post> {
        query.filter(Post::votes.gt(10)).order_by(Post::votes.desc()).limit(10)
    }
}

let posts = Post::query()
    .filter(Post::is_published())
    .scope(Post::trending)
    .get()
    .await?;
```

<a name="chunking-and-streaming"></a>
### 分块和流式传输

当控制台命令或后台任务需要处理数以万计的模型时，将它们一次性全部加载到内存中是不切实际的。相反，使用`chunk_by_id`在页面中流式传输模型，该页面按主键分页，因此即使循环更新或删除行，它仍然安全：

```rust
use laravel::stream::TryStreamExt;

let mut pages = Post::query().filter(Post::votes.eq(0)).chunk_by_id(100);

while let Some(posts) = pages.try_next().await? {
    for post in posts {
        post.delete().await?;
    }
}
```

`lazy_by_id`一次为一个模型生成相同的分页结果，`chunk`使用查询自己的`order_by`子句进行分页。使用`chunk_by_id_desc`或`lazy_by_id_desc`将主键从最高到最低移动。所有这些分块方法都会为每个页面预加载用`with`请求的任何[关系](model-relationships.md#eager-loading)。相比之下，`cursor`通过单个查询流式传输各个行，因此无法预加载关系。

<a name="ordering-results"></a>
### 结果排序

要对模型查询进行排序，请将键入的列传递给`order_by`（默认升序，或调用`.desc()`进行降序排列）。链接多个`order_by`调用会按顺序添加决胜局：

```rust
let posts = Post::query()
    .order_by(Post::votes.desc())
    .order_by(Post::title)
    .get()
    .await?;
```

对于按时间戳列排序，`latest`将最新的排在最前面，`oldest`将最旧的排在最前面：

```rust
let posts = Post::query().latest(Post::created_at).limit(10).get().await?;
```

有时您需要按自定义域顺序而不是按字母或数字顺序对行进行排序。例如，支持队列应在高优先级票证之前显示紧急票证，即使`"urgent"`按字母顺序排序在`"high"`之后：

```rust
// src/models/ticket.rs
use laravel::prelude::*;
use laravel::model::model;
use laravel::time::Timestamp;
use serde::{Deserialize, Serialize};

#[derive(Clone, Copy, Debug, Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
pub enum Priority {
    Low,
    Medium,
    High,
    Urgent,
}

#[model]
pub struct Ticket {
    pub id: i64,
    pub priority: Priority,
    pub created_at: Timestamp,
}
```

使用`in_order_of`可以根据列值在列表中的位置对行进行排序。其值不在列表中的任何行都显示在最后：

```rust
use crate::models::{Priority, Ticket};

let tickets = Ticket::query()
    .in_order_of(Ticket::priority, [Priority::Urgent, Priority::High])
    .order_by(Ticket::created_at)
    .get()
    .await?;
```

此查询首先返回紧急票证，然后是高优先级票证，然后是低优先级票证和中等优先级票证（每组中最旧的票证排在最前面）。由于`in_order_of`针对列进行了类型检查，因此`[Priority::Urgent]`可以编译，而`["urgent"]`则不能。

<a name="comparing-models"></a>
### 模型比较

要检查两个模型实例是否代表相同的数据库记录，例如检查评论的作者是否也写了该帖子，请调用`is`或`is_not`。加载的`#[belongs_to]`和`#[has_one]`关系直接支持这两种方法：

```rust
let post = Post::query()
    .with(Post::user)
    .with(Post::comments.with(Comment::user))
    .find_or_fail(id)
    .await?;

for comment in &post.comments {
    let from_author = comment.user.is(&post.user);
}
```

`is`仅比较模型的主键和数据库连接，因此从`archive`连接加载的用户不被视为等于默认连接上具有相同键的用户，而更新其他列的模型仍然与其原始记录匹配。如果您想要在每个领域（例如在测试中）进行价值级别比较，请导出`PartialEq`并使用`==`。当`#[belongs_to]`关系未加载时，直接比较外键（`post.user_id == user.id`）。

<a name="route-model-binding"></a>
## 路由模型绑定

检查或修改模型的路由通常在 URL 中包含其键，例如`/posts/42`。不要手动查询帖子，而是将其声明为处理函数参数。 Laravel 从与蛇形结构名称匹配的路由参数解析模型：`{post}`代表`Post`，或`{blog_post}`代表`BlogPost`：

```rust
// src/routes/web.rs
route.get("/posts/{post}", posts::show);
```

```rust
use laravel::inertia::{self, Page, props};

use crate::models::Post;

pub async fn show(post: Post) -> Page {
    inertia::render("Posts/Show", props! { post })
}
```

Laravel 将参数与模型的主键或配置的`route_key`进行匹配。丢失的记录或无法解析的值，例如`i64`键的`/posts/hello`，会自动返回`404`响应。

您也可以将模型直接传递给`route!`和`redirect!`来代替其原始密钥：

```rust
// "/posts/42", or "/posts/hello-world" with route_key = "slug"
Ok(redirect!(posts::show, &post))
```

当一条路由绑定了两个相同模型类型的参数时，如`/users/{user}/friends/{friend}`，则提取其中一个为`user: User`，另一个解析为`request.model::<User>("friend").await?`。

<a name="customizing-the-key"></a>
### 自定义密钥

有时，单个路由应该通过不同的列解析模型。例如，公共博客路由可能会按`slug`查找帖子，而管理路由继续使用主键。在路由参数中的冒号后面指定列名称，同时仍在处理函数中提取`post: Post`：

```rust
// src/routes/web.rs
route.get("/blog/{post:slug}", blog::show);
route.get("/admin/posts/{post}", admin::posts::show);
```

Laravel 使用该列的Rust类型来解析路由段，该类型必须是文本、整数、UUID 或 ULID。命名模型上不存在的字段会失败，并出现命名未知字段的`500`错误。

URL 生成会自动尊重每个路由的参数语法，因此传递相同的`Post`会为两个路由生成正确的 URL：

```rust
route!(blog::show, &post)?;         // "http://localhost/blog/hello-world"
route!(admin::posts::show, &post)?; // "http://localhost/admin/posts/42"
```

如果每条路由都需要在同一列绑定一个模型，则将`#[model]`设置为`route_key`，而不是如图[表名和列名](#table-and-column-names)所示。

<a name="nested-models"></a>
### 嵌套模型

一条路由可以将一个模型嵌套在另一个模型下，例如`/users/{user}/blog/{post:slug}`。当 child 参数使用[自定义键](#customizing-the-key)（如`{post:slug}`）时，Laravel 会自动将帖子范围限定为该用户。对另一个用户的帖子的请求返回`404`，允许两个用户各自拥有一个带有别名`hello-world`的帖子：

```rust
route.get("/users/{user}/blog/{post:slug}", blog::show);

pub async fn show(user: User, post: Post) -> Page {
    inertia::render("Posts/Show", props! { user, post })
}
```

当子参数通过主键绑定时（如`/users/{user}/posts/{post}`），Laravel 默认独立绑定。要要求子级属于父级，请在路由上调用`scope_bindings`或嵌套[`resource!`](routing.md#nested-resources)：

```rust
route.get("/users/{user}/posts/{post}", posts::show).scope_bindings();

resource!(users::posts).scope_bindings();
```

要为整组路由启用作用域绑定，请在`group`之前调用`scope_bindings`：

```rust
route.scope_bindings().group(|route| {
    route.get("/users/{user}/posts/{post}", posts::show);
    route.get("/teams/{team}/members/{user}", members::show);
});
```

Laravel 通过连接两个模型的[关系](model-relationships.md)来解析范围子级。首先，它在父级上查找与复数子参数名称匹配的关系（例如`User::posts`对应`{post}`），支持`#[has_one]`、`#[has_many]`、`#[belongs_to_many]`和[通过关系](model-relationships.md#has-many-through)。对于`scope_bindings`，`/teams/{team}/members/{user}`仅匹配该团队的成员，而`/projects/{project}/deployments/{deployment}`仅匹配属于该项目环境的部署。如果父模型没有匹配的关系名称，Laravel 将回退到指向父模型的子模型的`#[belongs_to]`关系，或者两个模型之间的唯一关系。 [一对多中取一条记录](model-relationships.md#has-one-of-many)诸如`latest_order`之类的关系永远不会用于范围绑定，而[过滤关系](model-relationships.md#filtered-relationships)诸如`admins`之类的关系永远不会隐藏诸如`members`之类的未经过滤的关系。

父参数是紧邻子参数之前的参数，以其模型命名（例如`{user}`代表`User`）。您还可以在子参数上的`#[belongs_to]`关系之后命名父参数，例如当`Post`声明`author`关系时为`{author}`：

```rust
use laravel::model::{BelongsTo, model};

#[model]
pub struct Post {
    pub id: i64,
    pub author_id: i64,
    pub title: String,
    #[belongs_to]
    pub author: BelongsTo<User>,
}
```

```rust
route.get("/authors/{author}/posts/{post}", posts::show).scope_bindings();
```

在此处理函数中，提取`post: Post`并使用`request.model::<User>("author").await?`查找作者。

如果两个模型共享多个关系并且没有一个与参数名称匹配，Laravel 将返回一个`500`错误，列出不明确的关系。如果两个模型之间不存在关系，则子模型将在没有范围的情况下进行绑定。

要使用自定义键禁用路由上的自动作用域，请在路由或组上调用`without_scoped_bindings`：

```rust
route.get("/users/{user}/blog/{post:slug}", blog::show).without_scoped_bindings();
```

路由级呼叫会覆盖其组的设置，因此`scope_bindings`组内的单个路由可以使用`without_scoped_bindings`选择退出，反之亦然。

<a name="creating-models"></a>
## 创建模型

`create!`插入一行并返回用其生成的键[时间戳](#timestamps)和数据库默认值填充的存储模型。该处理函数为登录用户创建一个帖子：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn store(Authenticated(user): Authenticated<User>) -> laravel::Result<Redirect> {
    let post = create!(Post { title: "My first post", user: &user }).await?;

    Ok(redirect!(posts::show, &post))
}
```

每个字段设置相同名称的列，任何省略的列都会收到`NULL`或其数据库默认值。速记字段语法的工作方式与标准Rust结构体文字相同，并且 [`#[belongs_to]`关系](model-relationships.md#belongs-to) 接受相关模型，因此`user: &user`填充`user_id`。

每个字段接受其列类型的值或从中克隆的引用，以及常见的转换：`&str`代表`String`，`T`代表`Option<T>`，`laravel::now()`代表`Timestamp`，以及纯文本密码或[`Password`](hashing.md#password-fields)代表`PasswordHash`，Laravel在存储之前用[`hash::make`](hashing.md)进行哈希处理。如果值与列不匹配，编译器错误会列出可接受的类型。

<a name="fill-structs"></a>
### 填充结构

从请求输入创建模型时，客户端可以提交表单从未呈现的字段。允许任意字段填充模型将使攻击者发送`is_admin=1`并升级他们的权限。

填充结构显式列出了允许请求写入的列。用`#[laravel::input(fills = Post)]`注释，以模型为目标，导出`Deserialize`、[`Validate`](validation.md)、`Fill`，然后将`..input`铺在`create!`的末尾：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::{Post, User};

#[laravel::input(fills = Post)]
#[validate(authenticated)]
pub struct NewPost {
    #[validate(required, max_length(255))]
    pub title: String,
    #[validate(required)]
    pub body: String,
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Redirect> {
    let post = create!(Post { user: &user, ..input }).await?;

    Ok(redirect!(posts::show, &post))
}
```

因为填充结构只写入您在其上声明的字段，所以像`user_id`这样的列不能被客户端篡改。为每个表单定义一个专用的填充结构，仅包含允许表单修改的字段。放置在`..input`之前的显式字段会覆盖`input`中的值，匹配Rust的结构更新语法。

两个字段属性自定义字段映射到模型的方式：

- `#[fill(column = "nickname")]`将表单字段映射到模型上不同名称的列。
- `#[fill(skip)]`从模型写入中排除该字段，这对于您单独处理的额外输入（如`tag_ids`）很有用。

如果创建模型后还要使用`input`，例如读取带有`#[fill(skip)]`标记的字段，请改用`..&input`借用输入。下面的处理函数先创建帖子，再通过[`#[belongs_to_many]`关联](model-relationships.md#belongs-to-many)挂接标签：

```rust
use crate::models::Tag;

#[laravel::input(fills = Post)]
#[validate(authenticated)]
pub struct NewPost {
    #[validate(required, max_length(255))]
    pub title: String,
    #[fill(skip)]
    #[serde(default)]
    #[validate(max_items(10), each(exists(Tag::id)))]
    pub tag_ids: Vec<i64>,
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Redirect> {
    let post = create!(Post { user: &user, ..&input }).await?;

    post.tags().attach(&input.tag_ids).await?;

    Ok(redirect!(posts::show, &post))
}
```

`update!(post { ..&input })`和构建者的`fill(&input)`也接受借用的参考。

当构建仅提交更改字段的部分更新端点时，请将可选表单字段包装在`Sometimes<T>`中。要了解更多信息，请查看[仅更新请求发送的字段](#updating-only-the-fields-a-request-sends)。

要了解有关`#[laravel::input]`结构体、验证规则、授权和自定义错误消息的更多信息，请查看[验证指南](validation.md#validation-quickstart)。

<a name="fill-structs-outside-a-request"></a>
#### 填充请求之外的结构

当填充结构体不是来自HTTP请求时，例如控制台命令或后台任务使用的域结构体，直接用`#[fills(Post)]`派生`Fill`，如果还想用[`validate`](validation.md#validating-outside-a-request)检查其字段，则添加`Validate`：

```rust
use laravel::model::{Fill, create};
use laravel::validation::Validate;

use crate::models::{Post, User};

#[derive(Validate, Fill)]
#[fills(Post)]
pub struct PublishPost {
    #[validate(required, max_length(255))]
    pub title: String,
    #[validate(required)]
    pub body: String,
}

pub async fn publish(author: &User, input: PublishPost) -> laravel::Result<Post> {
    input.validate().await?;

    create!(Post {
        user: author,
        ..input
    })
    .await
}
```

<a name="required-columns"></a>
### 必填栏目

每个不可为空的列都是必需的，除非它带有`#[default]`，是生成的主键，或者是托管时间戳。如果您在`create!`中省略了必填列，编译将失败，并显示一条消息，列出缺少的字段：

```text
error[E0080]: evaluation panicked: can't create a `Post` without `user` (or `user_id`) and `title`
```

当所需列由填充结构、[`creating` 钩子](#hooks)或关系构建器（例如`user.posts()`）动态提供时，Laravel 将检查推迟到运行时，如果缺少任何内容，则在执行插入之前返回错误。您还可以通过以`..`结束字段来显式选择退出编译时检查，如[`first_or_create`](#finding-or-creating-models)所示。

<a name="creating-related-models-together"></a>
### 一起创建相关模型

在`create!`内传递关系字段的结构体文字会自动插入该相关记录。 Laravel 在主行之前插入`#[belongs_to]`父母，并在之后插入`#[has_one]`、`#[has_many]`、`#[belongs_to_many]`及其对应的[多态性](model-relationships.md#polymorphic-relationships)：

```rust
use laravel::model::create;

use crate::models::{Post, User};

let post = create!(Post {
    title: "Hello",
    user: User { name: "Abigail", email: "abigail@laravel.com", password: "secret" },
})
.await?;
```

要一次插入多个相同类型的模型，请将括号列表传递给`create!`，这将按顺序返回已创建模型的`Vec`：

```rust
let posts = create!([
    Post { title: "One", user: &user },
    Post { title: "Two", user: &user },
])
.await?;
```

两种形式都将所有插入包含在单个事务中，因此任何失败都会回滚所有内容。返回的模型已经在内存中保存了新创建的关系，因此读取上面的`post.user`不需要额外的查询，并且与父模型一起创建的子模型已经将该父模型保存在其`#[belongs_to]`或`#[morph_to]`字段中。

<a name="building-a-create-in-steps"></a>
### 逐步构建创建

当要设置的列取决于运行时条件时，请使用`Post::create()`而不是`create!`返回的构建器。它为每个列和关系公开一个设置器，加上`.fill(input)`作为相当于`..input`的构建器。如果作者的电子邮件经过验证，此版本的`store`处理函数会立即发布帖子：

```rust
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Redirect> {
    let mut create = Post::create().user(&user).fill(input);

    if user.email_verified_at.is_some() {
        create = create.published_at(laravel::now());
    }

    let post = create.await?;

    Ok(redirect!(posts::show, &post))
}
```

<a name="finding-or-creating-models"></a>
### 寻找或创建模型

有时您想要检索与条件匹配的现有记录，或者在不存在匹配项时插入它（例如通过电子邮件查找用户）。将条件和`create!`表达式或填充结构传递给`first_or_create`：

```rust
use laravel::model::create;

use crate::models::User;

let user = User::first_or_create(
    User::email.eq(email),
    create!(User { name, password, .. }),
)
.await?;
```

当插入新行时，Laravel 会自动从查找条件中复制与`&`组合的任何`eq`值，因此您不需要在`create!`内重复`email`（尾随的`..`告诉`create!`条件提供了它）。非等号子句如`gt`或`|`仅用于查找。

`update_or_create`接受相同的参数，但如果匹配的行已经存在，则用提供的值更新它，而不是原样返回：

```rust
let user = User::update_or_create(
    User::email.eq("taylor@laravel.com"),
    create!(User { name: "Taylor Otwell", password: "secret", .. }),
)
.await?;
```

当您需要知道该记录是新创建的还是已经存在时（例如，仅在创建时发送欢迎电子邮件），请在等待之前链接`.found_or_created()`。返回`FoundOrCreated::Created(model)`或`FoundOrCreated::Found(model)`：

```rust
use laravel::mail;
use laravel::model::FoundOrCreated;

use crate::mail::Welcome;

let user = User::first_or_create(User::email.eq(email), create!(User { name, password, .. }))
    .found_or_created()
    .await?;

if let FoundOrCreated::Created(user) = &user {
    mail::to(user).queue(Welcome::new(user)?).await?;
}

let user = user.into_model();
```

如果另一个并发请求在查找和插入之间插入行，则失败的请求将解析为`Found`，确保欢迎电子邮件仅发送一次。

在查找列上添加唯一索引（如`email`），以便并发请求无法插入重复行。有了唯一索引，Laravel 就会捕获失败插入中的约束违规，并自动获取获胜行。

<a name="inserting-many-rows"></a>
### 插入多行

导入大量记录时，用`create!`逐条插入会很慢，而且很少需要将每个填充模型都恢复。使用`insert`和`row!`宏（或一系列[填充结构](#fill-structs)）将所有行写入单个 SQL 语句中，并返回插入的行数：

```rust
use laravel::model::row;

use crate::models::User;

let inserted = User::insert(row!([
    User { email: "taylor@laravel.com", name: "Taylor", password: "secret" },
    User { email: "abigail@laravel.com", name: "Abigail", password: "secret" },
]))
.await?;
```

当插入动态记录列表（例如从 CSV 解析的行）时，请将每个项目映射为单行`row!(User { .. })`：

```rust
let rows = imports.into_iter().map(|item| {
    row!(User {
        email: item.email,
        name: item.name,
        password: item.password,
    })
});

let inserted = User::insert(rows).await?;
```

`insert`仍然自动设置时间戳和哈希`PasswordHash`列。 `row!`在编译时验证所需的列，而填充结构在语句执行前验证。

<a name="upserts"></a>
当某些传入行可能已经存在时，使用`upsert`在单个语句中插入新行并更新现有行。传递行、标识现有记录的唯一列以及冲突时要更新的列：

```rust
let rows = row!([
    User { email: "taylor@laravel.com", name: "Taylor Otwell", password: "secret" },
    User { email: "jess@laravel.com", name: "Jess", password: "secret" },
]);

let affected = User::upsert(rows, [User::email], [User::name]).await?;
```

由于类型化列带有其Rust类型，因此Rust数组仅接受相同类型的列。当匹配或更新不同类型的列（例如`String`和`Option<Timestamp>`）时，请传递一个元组：

```rust
// Same column types (`i64` and `i64`): pass an array...
Post::upsert(posts, [Post::id], [Post::votes, Post::views]).await?;

// Mixed column types (`String` and `Option<Timestamp>`): pass a tuple...
User::upsert(users, [User::email], (User::name, User::email_verified_at)).await?;
```

当具有匹配电子邮件地址的用户已存在时，`upsert`仅更新`name`和`updated_at`，而保留所有其他列不变。 PostgreSQL 和 SQLite 需要在标识列上有唯一索引。 MySQL 和 MariaDB 使用表上的每个主索引或唯一索引来检测冲突，与[查询建造商`upsert`](queries.md#upserts)一样。

因为`insert`和`upsert`在没有填充模型的情况下写入行，所以它们不会运行[钩子](#hooks)，分派[事件](#events)，或创建嵌套的相关模型（而是传递现有的父模型，例如`user: &user`）。

<a name="replicating-models"></a>
### 复制模型

当您想要创建与现有模型共享大部分属性的新记录时，例如将送货地址复制为帐单地址，请在`create!`末尾展开`..shipping.replicate()`并仅覆盖不同的字段：

```rust
use laravel::model::create;

use crate::models::Address;

let shipping = create!(Address {
    kind: "shipping",
    line_1: "123 Example Street",
    city: "Victorville",
    state: "CA",
    postcode: "90001",
})
.await?;

let billing = create!(Address { kind: "billing", ..shipping.replicate() }).await?;
```

新行接收新的主键和时间戳，并且`..shipping.replicate()`之前的任何字段都会覆盖复制的列。从`shipping`加载的关系不会被复制，因为相关行（例如订单）仍然链接到原始行； [加载它们](model-relationships.md#loading-into-models-you-already-have)需要时就上新模型。创建构建器也通过`.fill(shipping.replicate())`接受副本。

要从副本中排除特定列，以便它们回退到数据库默认值或`NULL`，请使用数组（对于一种类型的列）或元组（对于混合类型）链接`.except(...)`。例如，此处理函数复制航班，但不复制其上次飞行时间或飞行员：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::Flight;

pub async fn duplicate(flight: Flight) -> laravel::Result<Redirect> {
    let copy = create!(Flight {
        ..flight.replicate().except((Flight::last_flown_at, Flight::last_pilot_id))
    })
    .await?;

    Ok(redirect!(flights::show, &copy))
}
```

<a name="updating-models"></a>
## 更新模型

`update!`修改现有模型，仅写入随`updated_at`一起更改的列。例如，此处理函数通过[路由模型绑定](#route-model-binding)解析帖子并从经过验证的表单更新它：

```rust
use laravel::model::update;
use laravel::prelude::*;

use crate::models::Post;

#[laravel::input(fills = Post)]
#[validate(anyone)]
pub struct EditPost {
    #[validate(required, max_length(255))]
    pub title: String,
}

pub async fn update(
    mut post: Post,
    Valid(input): Valid<EditPost>,
) -> laravel::Result<Redirect> {
    update!(post { published_at: laravel::now(), ..input }).await?;

    Ok(redirect!(posts::show, &post))
}
```

字段分配遵循与`create!`相同的规则：传递`None`清除`Option`列，并将相关模型传递给`#[belongs_to]`字段，例如`user: &other`更新`user_id`。等待后，`post`将更新后的值反映到内存中。如果字段值没有实际更改，Laravel 会完全跳过查询、钩子和事件。

要在单个查询中更新多条记录，请勾选[更新多行](#updating-many-rows)。

<a name="updating-only-the-fields-a-request-sends"></a>
### 仅更新请求发送的字段

当请求中省略时，`Option`字段将写入`NULL`。这与 HTML 表单匹配，该表单提交每个字段并发送空文本输入作为`null`。仅发送已更改字段的 JSON `PATCH` 请求或Inertia 表单会忽略未更改的字段，因此`Option` 字段将清除这些列。

为了区分省略的字段和显式的`null`值，请将这些字段声明为`Sometimes<T>`。省略的字段解码为`Sometimes::Missing`并被`..input`跳过，保留其现有的列值，而提交的字段解码为`Sometimes::Present`。对于`Sometimes<Option<T>>`字段，显式的`null`解码为`Present(None)`并清除该列。例如，假设`users`有一个可为空的`bio`列：

```rust
use laravel::model::update;
use laravel::prelude::*;
use laravel::validation::Sometimes;

use crate::models::User;

#[laravel::input(fills = User)]
#[validate(authenticated)]
pub struct EditProfile {
    #[validate(required, max_length(255))]
    pub name: Sometimes<String>,
    #[validate(max_length(1000))]
    pub bio: Sometimes<Option<String>>,
}

pub async fn update(
    Authenticated(mut user): Authenticated<User>,
    Valid(input): Valid<EditProfile>,
) -> laravel::Result<Redirect> {
    update!(user { ..input }).await?;

    Ok(Redirect::back())
}
```

在这种形式下，发送`{"name": "Taylor"}`更新`name`而不触及`bio`，而发送`{"bio": null}`则清除`bio`而不触及`name`。

验证会跳过请求中省略的任何`Sometimes`字段，因此`name`上的`required`意味着该值存在时不能为空。要了解有关验证规则和辅助方法（例如`present()`）的更多信息，请查看[请求可能省略的字段](validation.md#fields-a-request-may-leave-out)。

`create!`还会跳过缺失的`Sometimes`字段，以便它们的列接收数据库默认值。在创建表单必须始终提供的字段中省略`Sometimes`。

<a name="incrementing-a-column"></a>
### 增加一列

诸如帖子浏览次数之类的计数器会经常由并发请求更新。在`update!`内使用`+=`或`-=`会发出原子数据库更新（例如`views = views + 1`），因此并发增量永远不会相互覆盖，并随后更新内存中模型：

```rust
update!(post { views += 1 }).await?;
update!(post { votes -= 1 }).await?;
```

`+=`和`-=`适用于整数、浮点和`Decimal`列。您也可以直接调用`post.increment(Post::views, 1)`或`post.decrement(Post::votes, 1)`。

<a name="building-an-update-in-steps"></a>
### 逐步构建更新

正如`Post::create()`动态构建插入一样，`post.update()`返回一个构建器，与`fill`、`increment`和`decrement`一起为每列公开一个设置器。例如，以下代码更新表单中的帖子，并在将其保存为草稿时清除`published_at`：

```rust
use laravel::time::Timestamp;

let mut update = post.update().fill(&input);

if input.draft {
    update = update.published_at(None::<Timestamp>);
}

update.await?;
```

由于`Option`列的setter接受多个可选类型，因此用其内部类型（例如`None::<Timestamp>`）注释`None`。

<a name="updating-many-rows"></a>
### 更新多行

当您需要对与查询匹配的每条记录应用相同的更改时，例如发布用户的所有草稿，请将查询传递给`update!`而不是单个模型，以执行批量`UPDATE`语句，而不将行加载到内存中：

```rust
use laravel::model::update;
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn publish_drafts(
    Authenticated(user): Authenticated<User>,
) -> laravel::Result<Redirect> {
    update!(user.posts().filter(Post::published_at.is_null()) {
        published_at: laravel::now(),
    })
    .await?;

    Ok(Redirect::back())
}
```

`update!`返回受影响的行数。字段的工作方式类似于单模型更新，因此拼写错误的列和不匹配的类型无法编译，并且`views += 1`、`..input`和`user: &editor`都可以工作。 Laravel 也会自动更新`updated_at`，除非你明确设置：

```rust
update!(Post::query().filter(Post::user_id.eq(old_author.id)) {
    user: &new_author,
})
.await?;

update!(Post::query().filter(!Post::published_at.is_null()) {
    views += 1,
})
.await?;
```

由于批量查询更新从不实例化模型，因此它们不会运行[钩子](#hooks)或分派[事件](#events)。当监听器必须接收每个更改记录的事件时，加载模型并单独更新它们。

您还可以将关系查询传递给`update!`，包括`#[belongs_to_many]`关系，或者使用`update()`、`increment`和`decrement`动态构建批量更新：

```rust
update!(post.tags() { featured: true }).await?;

Post::query()
    .filter(Post::published_at.is_null())
    .update()
    .published_at(laravel::now())
    .await?;

Post::query()
    .filter(!Post::published_at.is_null())
    .increment(Post::views, 1)
    .await?;
```

对于类型化 setter 无法表达的写入，例如更新单个 JSON 路径或从 SQL 中的另一列计算一列，请使用`db::values!`调用`update_values`。尽管在编译时不会检查列名称和值类型，但查询的过滤器、表、连接和`updated_at`时间戳仍然适用：

```rust
use laravel::db::{col, values};

Post::query()
    .filter(Post::votes.gt(100))
    .update_values(values! { "options->theme": "dark", score: col("votes") * 2 })
    .await?;
```

模型还提供`update_values`，它更新行并像[`refresh`](#reloading-from-the-database)一样重新加载它，因此模型反映了数据库写入的列：

```rust
post.update_values(values! { "options->theme": "dark" }).await?;
```

<a name="reloading-from-the-database"></a>
### 从数据库重新加载

如果另一个请求、监听器或批量查询在您加载记录后更新记录，请使用`fresh`从数据库中获取全新的`Option<Post>`（如果该行被删除，则返回`None`），或使用`refresh`重新加载现有模型和任何[负载关系](model-relationships.md#eager-loading)：

```rust
let latest: Option<Post> = post.fresh().await?;

post.refresh().await?;
```

<a name="deleting-models"></a>
## 删除模型

对模型调用`delete`以从数据库中删除其行。因为`delete`按值消耗模型，Rust可以防止您之后意外使用已删除的模型：

```rust
post.delete().await?;
```

如果您已经知道要删除的记录的主键，例如批量操作中选择的ID，请将它们传递给`destroy`。它在删除每个模型之前加载它，因此[钩子](#hooks)和[事件](#events)仍然运行，并返回删除的记录数：

```rust
let deleted = Post::destroy([1, 2, 3]).await?;
```

要直接在 SQL 中删除匹配的行而不加载它们，请在查询中调用`delete`。它返回已删除的行数，并且像[批量更新](#updating-many-rows)一样，跳过钩子和事件：

```rust
let deleted = Post::query()
    .filter(Post::votes.eq(0))
    .delete()
    .await?;
```

请注意，对`#[belongs_to_many]`关系调用`post.tags().delete()`会删除`Tag`行本身；如果只取消标签与帖子的链接，请调用[`detach`](model-relationships.md#attaching-and-syncing-join-rows)。

模型查询删除还支持`order_by`和`limit`，可以轻松批量修剪旧行。例如，此查询删除最旧的 1,000 个帖子：

```rust
let deleted = Post::query().oldest(Post::created_at).limit(1000).delete().await?;
```

[批量更新](#updating-many-rows)也支持`order_by`和`limit`。例如，此查询发布十个最旧的草稿：

```rust
let drafts = Post::query()
    .filter(Post::published_at.is_null())
    .oldest(Post::created_at)
    .limit(10);

update!(drafts { published_at: laravel::now() }).await?;
```

<a name="serializing-models"></a>
## 序列化模型

由于`#[model]`自动派生`Serialize`，因此您可以直接从JSON端点（`Json(post)`）返回模型或将它们传递到Inertia页面（`props! { post }`）和视图（`data! { post }`）。默认情况下，结构上的每一列都包含在序列化输出中。

要隐藏序列化响应中的列，例如内部注释或帐单标识符，请用`#[serde(skip)]`（或`#[serde(skip_serializing)]`，如果模型还派生`Deserialize`）对其进行注释：

```rust
use laravel::auth::RememberToken;
use laravel::crypt::Encrypted;
use laravel::hash::PasswordHash;
use laravel::model::model;

#[model]
pub struct User {
    pub id: i64,
    pub name: String,
    pub email: String,
    #[serde(skip)]
    pub password: PasswordHash,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    #[serde(skip)]
    pub api_secret: Option<Encrypted<String>>,
    #[serde(skip)]
    pub internal_notes: Option<String>,
}
```

敏感包装类型（`PasswordHash`、`RememberToken`和`Encrypted<T>`）故意不实现`Serialize`，并且`#[model]`在编译时拒绝它们，除非它们被标记为`#[serde(skip)]`，以防止秘密意外泄漏到前端。

一些字段在没有任何属性的情况下会自动跳过：

- **卸载的关系：**`BelongsTo`、`HasOne`、`HasMany`和其他关系字段将从 JSON 中省略，除非您使用`with`预先加载它们（并且仅当使用`with_count`请求时才会出现诸如`posts_count`之类的关系聚合）。
- **框架元数据：** 由`#[model]`添加的内部字段，例如加载记录的数据库连接，始终会被跳过。

标准Serde属性也适用于模型：在列上使用`#[serde(rename = "...")]`，在结构上使用`#[serde(rename_all = "camelCase")]`（重命名列、加载的关系和关系聚合），或使用`#[serde(skip_serializing_if = "Option::is_none")]`来省略`None`值。仅当您需要从 JSON 反序列化回模型时，例如将其存储在[缓存](cache.md)中时，才在模型上派生`Deserialize`。

当端点需要与模型不同的 JSON 形状时，例如仅向管理员公开额外字段或包含计算属性，请定义派生`Serialize`的专用响应结构并使用`Json`返回它：

```rust
use laravel::prelude::*;
use serde::Serialize;

use crate::models::User;

#[derive(Serialize)]
pub struct PublicProfile {
    pub id: i64,
    pub name: String,
}

impl From<User> for PublicProfile {
    fn from(user: User) -> Self {
        Self {
            id: user.id,
            name: user.name,
        }
    }
}

pub async fn show(user: User) -> Json<PublicProfile> {
    Json(user.into())
}
```

<a name="hooks"></a>
## 钩子

一些不变量应该适用于模型的每次写入，无论其源自何处，例如保持文章的标题与其标题同步或防止对锁定的文章进行编辑。模型钩子在模型写入执行之前运行，并且可能会改变挂起的值或返回错误以中止操作。用`#[model(hooks)]`注释模型并实现`Hooks`。每个方法都有一个默认的无操作实现，因此仅实现您需要的钩子：

```rust
use laravel::model::{Changes, Draft, Hooks, model};
use laravel::str::Str;

#[model(hooks)]
pub struct Article {
    pub id: i64,
    pub title: String,
    pub slug: String,
    pub locked: bool,
}

impl Hooks for Article {
    async fn creating(article: &mut Draft<Self>) -> laravel::Result<()> {
        if let Some(slug) = article.get(Article::title).map(|title| title.slug()) {
            article.set(Article::slug, slug);
        }

        Ok(())
    }

    async fn updating(&mut self, changes: &Changes<Self>) -> laravel::Result<()> {
        if changes.has(Article::title) {
            laravel::abort_if(self.locked, 409)?;

            self.slug = self.title.slug();
        }

        Ok(())
    }

    async fn deleting(&self) -> laravel::Result<()> {
        laravel::abort_if(self.locked, 409)
    }
}
```

| 钩子 | 收到 | 跑步 |
| --- | --- | --- |
| `creating` | 即将插入的列中的`Draft`个 | 插入之前 |
| `updating` | 模型及其变化，以及`Changes` | 更新之前。更新还会写入钩子对模型所做的更改 |
| `deleting` | 模型 | 删除前 |

由于插入之前不存在模型实例，因此`creating`收到`Draft`而不是`&mut Self`。调用`draft.get(column)`检查待处理的列值（返回`Option`）并调用`draft.set(column, value)`修改它。当插入记录及其标题更改时，同时实现`creating`和`updating`可以使`slug`保持同步。

<a name="events"></a>
## 事件

每次单模型写入后，Laravel 会从`laravel::model`分派`Created<M>`、`Updated<M>`或`Deleted<M>`[事件](events.md)。注册一个监听器以对模型写入做出反应，而不会将副作用耦合到处理函数，例如每当新用户注册时发送欢迎电子邮件：

```rust
// src/listeners/send_welcome_email.rs
use laravel::event::{Event, listener};
use laravel::model::Created;

use crate::models::User;

#[listener]
async fn send_welcome_email(event: Event<Created<User>>) -> laravel::Result<()> {
    let user = &event.model;

    // Send the welcome email to user.email...

    Ok(())
}
```

每个模型事件都通过`event.model`提供受影响的记录。在[事务](database.md#transactions)中，模型事件监听器等到事务提交后才运行；事务回滚时不运行，从而避免向注册失败的用户发邮件。若要让监听器在事务内同步执行，使它的数据库写入也随事务回滚，请标记[`#[listener(at_dispatch)]`](events.md#running-listeners-in-the-transaction)。

`Updated`事件还包括`event.changes`，详细说明更新期间哪些列发生了变化：

```rust
use laravel::event::{Event, listener};
use laravel::model::Updated;

#[listener]
async fn verify_new_email(event: Event<Updated<User>>) -> laravel::Result<()> {
    if event.changes.has(User::email) {
        let previous: &str = event.changes.old(User::email);

        // Notify the previous address about the change...
    }

    Ok(())
}
```

使用`changes.new(column)`检查更新的值，或迭代`changes`以接收每个更改的列的名称及其先前值和新值（对于写入审核日志很有用）。

要在队列工作进程中异步处理事件，请给监听器标记[`#[listener(queued)]`](events.md#queued-listeners)。Laravel 仅序列化模型的键，任务执行时再加载记录。在队列监听器中，`changes`只记录已更改的列名，不包含值；可用`changes.has(column)`或`changes.columns()`查看。队列监听器不能订阅`Deleted`，因为这时数据库中已无该记录。[队列任务](queues.md#models-in-jobs)也根据模型键序列化并重新加载模型。

<a name="muting-events"></a>
### 禁用事件

要在不分派模型事件的情况下执行写入（例如，在不应发送电子邮件的数据填充器内），请在创建或更新时链接`quietly()`，或调用`delete_quietly()`：

```rust
create!(Post { title: "Hello", user: &user }).quietly().await?;
update!(post { views += 1 }).quietly().await?;
post.delete_quietly().await?;
```

要在多个操作中静音模型事件，请将异步块包装在`model::without_events`中。模型钩子仍然在块内执行，因此仍然填充派生字段（例如 slugs）：

```rust
use laravel::model::{self, create};

model::without_events(async {
    create!(User { name: "Taylor", email: "taylor@laravel.com", password: "secret" }).await?;
    create!(User { name: "Abigail", email: "abigail@laravel.com", password: "secret" }).await?;

    Ok::<_, laravel::Error>(())
})
.await?;
```

<a name="which-writes-run-hooks-and-events"></a>
### 其中写入运行钩子和事件

钩子和事件仅针对对模型实例进行操作的写入运行。批量查询写入，`insert`和`upsert`直接在SQL中修改行，而不需要水化模型，因此它们会跳过两者：

| 写 | 钩子 | 事件 |
| --- | --- | --- |
| `create!`、`create`，列出相关模型，通过关系创建 | 每行`creating` | 每行`Created` |
| `first_or_create`和`update_or_create` | 插入时`creating`，更新时`updating` | 插入时`Created`，更新时`Updated` |
| `update!`、`update`、`increment`、`decrement` | `updating` | `Updated` |
| `delete`和`destroy` | `deleting` | 各模型`Deleted` |
| 查询中的`insert`、`upsert`、`update_values`、`update!`、`update`、`delete` | 无 | 无 |

<a name="testing"></a>
## 测试

在您的测试中，用[工厂](factories.md)数据填充记录，练习您的路由，并用[数据库断言](testing.md#database-assertions)验证数据库状态。启用[`refresh_database`](testing.md#refreshing-the-database)，以便每个测试都针对干净的迁移模式运行：

```rust
// tests/posts.rs
use laravel::testing::prelude::*;

use app::models::{Post, User};

#[laravel::test]
async fn users_can_delete_their_posts(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let post = Post::factory().for_(Post::user, &user).create().await?;

    app.delete(&format!("/posts/{}", post.id)).acting_as(&user).await.assert_redirect();

    app.assert_model_missing(&post).await;

    Ok(())
}
```

由于自动递增序列在测试中不断递增，因此请针对您创建的模型返回的键进行断言，而不是像`1`这样的硬编码 ID。

要了解有关数据库断言、刷新和数据填充测试数据库以及测试模型事件的更多信息，请查看[测试指南的数据库测试部分](testing.md#testing-the-database)。
