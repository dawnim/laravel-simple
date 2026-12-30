# 搜索

- [简介](#introduction)
- [配置](#configuration)
    - [搜索引擎](#search-engines)
    - [创建索引](#creating-indexes)
- [使模型可搜索](#making-models-searchable)
    - [标记字段](#marking-fields)
    - [特定于引擎的行为](#engine-specific-behavior)
    - [命名索引](#naming-the-index)
    - [选择可搜索的行](#choosing-which-rows-are-searchable)
- [搜索中](#searching)
    - [过滤和排序](#filtering-and-ordering)
    - [加载关系](#loading-relationships)
    - [分页](#pagination)
    - [发动机选项](#engine-options)
- [语义搜索](#semantic-search)
    - [嵌入您的模型](#embedding-your-models)
    - [按含义搜索](#searching-by-meaning)
    - [混合搜索](#hybrid-search)
    - [让引擎嵌入](#letting-the-engine-embed)
- [保持索引同步](#keeping-the-index-in-sync)
    - [排队同步](#queueing-syncs)
    - [跳过模型事件的写入](#writes-that-skip-model-events)
    - [暂停同步](#pausing-syncing)
    - [导入与清空索引](#importing-and-flushing)
- [定制引擎](#custom-engines)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 可以为你的[模型](models.md)添加全文和语义搜索。例如，博客可能允许读者按标题和正文搜索帖子，同时仅显示已发布的条目。您标记搜索应在模型上读取的字段，然后`Post::search("rust")`返回匹配的帖子，准备好像任何模型查询一样过滤、排序和分页：

```rust
use laravel::model::model;
use laravel::search::Searchable;
use laravel::time::Timestamp;

#[model(searchable)]
pub struct Post {
    pub id: i64,
    #[search]
    pub title: String,
    #[search(full_text)]
    pub body: String,
    #[search(filterable)]
    pub published: bool,
    #[search(filterable, sortable)]
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

impl Searchable for Post {}
```

然后，处理函数将读者的搜索词传递给`Post::search`以检索匹配的帖子：

```rust
let posts = Post::search(terms)
    .filter(Post::published.eq(true))
    .limit(15)
    .get()
    .await?;
```

默认情况下，Laravel 使用`database`引擎，它使用`LIKE`条件和数据库的全文索引直接针对模型的表运行每个搜索。因为它不需要额外的服务，也不需要单独的数据副本，所以它是一个很好的起点。

当您的应用程序超出数据库搜索范围时，例如当读者希望容忍拼写错误或表包含数百万行时，您可以通过更改环境变量切换到[Meilisearch](#meilisearch)、[Typesense](#typesense)或[Turbopuffer](#turbopuffer)。这些服务会为您的可搜索行保留一个专用索引，并且当您的模型发生更改时，Laravel 会保留该索引[同步](#keeping-the-index-in-sync)。您的模型定义和搜索查询在各个引擎中保持不变。

<a name="configuration"></a>
## 配置

搜索是可选的Cargo功能。在应用程序的`Cargo.toml`中启用`laravel-rust`上的`search`：

```toml
[dependencies]
laravel-rust = { version = "1", features = ["database-postgres", "search"] }
```

Laravel 从环境变量中读取您的搜索设置。默认值适用于大多数应用程序：

| 变量 | 默认 | 它的作用 |
| --- | --- | --- |
| `SEARCH_ENGINE` | `database` | 选择搜索引擎：`database`、`meilisearch`、`typesense`、`turbopuffer`或`discard`。 |
| `SEARCH_QUEUE` | `false` | 从[队列任务](#queueing-syncs)而不是在请求期间运行索引同步。 |
| `SEARCH_PREFIX` | 无前缀 | 在每个索引名称和同步锁定密钥前面添加文本，例如`staging_`，以便共享搜索服务或缓存的应用程序不会发生冲突。 |

<a name="search-engines"></a>
### 搜索引擎

`database`引擎直接搜索PostgreSQL、MySQL、MariaDB、SQLite，不需要额外的环境变量。当您想要禁用索引和搜索时，例如在共享生产数据库的登台服务器上，请设置`SEARCH_ENGINE=discard`。 `discard`引擎什么也不存储，什么也找不到，也从不调用你的[包埋机](#embedding-your-models)。

要使用专用搜索服务，请在`.env`文件中设置`SEARCH_ENGINE`以及该服务的凭据。

<a name="meilisearch"></a>
#### Meilisearch

[Meilisearch](https://www.meilisearch.com)是一个开源搜索引擎，您可以自行托管或在Meilisearch云上运行。设置`SEARCH_ENGINE`，您的服务器 URL，以及您的主密钥或 API 密钥：

```ini
SEARCH_ENGINE=meilisearch
MEILISEARCH_HOST=http://127.0.0.1:7700
MEILISEARCH_KEY=masterKey
```

`MEILISEARCH_HOST`默认为`http://localhost:7700`。对于没有主密钥启动的本地服务器，您可以保留`MEILISEARCH_KEY`未设置。

<a name="typesense"></a>
#### Typesense

[Typesense](https://typesense.org)是一个开源搜索引擎，您可以自行托管或在 Typesense Cloud 上运行。设置`SEARCH_ENGINE`以及服务器的主机、端口、协议和 API 密钥：

```ini
SEARCH_ENGINE=typesense
TYPESENSE_HOST=localhost
TYPESENSE_PORT=8108
TYPESENSE_PROTOCOL=http
TYPESENSE_API_KEY=xyz
```

`TYPESENSE_HOST`默认为`localhost`，`TYPESENSE_PORT`默认为`8108`，`TYPESENSE_PROTOCOL`默认为`http`。

<a name="turbopuffer"></a>
#### Turbopuffer

[Turbopuffer](https://turbopuffer.com)是一个基于对象存储的托管搜索引擎。设置`SEARCH_ENGINE`、您的 API 密钥以及您的区域（如果与默认的`gcp-us-central1`不同）：

```ini
SEARCH_ENGINE=turbopuffer
TURBOPUFFER_API_KEY=your-api-key
TURBOPUFFER_REGION=gcp-us-central1
```

<a name="creating-indexes"></a>
### 创建索引

专用搜索引擎跟踪源自您的[场标记](#marking-fields)的索引设置，例如哪些字段可搜索、可过滤和可排序。运行`search:index`创建缺失的索引并推送这些设置：

```shell
laravel search:index
```

是否需要预先运行`search:index`取决于引擎：

- **Meilisearch**  在过滤、排序或使用嵌入器之前需要`search:index`，因为在推送这些设置之前，Meilisearch 会拒绝过滤和排序。 Laravel 等待设置更新完成，以便在部署后立即使用它们进行搜索。
- **Typesense** 在第一次写入时自动创建缺失集合，因此在向现有集合添加新标记字段时只需`search:index`。
- **Turbopuffer**  创建命名空间并在每次写入时自动应用您的架构，因此您可以立即开始编写文档，而无需先运行`search:index`（运行它会在下一次写入之前推送架构更改）。
- **`database`和`discard`** 没有保留单独的索引，因此`search:index`和`search:delete-index`报告没有任何事情可做。

Typesense和Turbopuffer都不能改变已有字段的类型，所以改变标记字段的Rust类型后，运行`search:delete-index`、`search:index`、`search:import`重建索引。当没有任何更改时，再次运行`search:index`是安全的，因此您仍然可以在`search:import`之前将其包含在部署脚本中。

要创建或更新单个模型的索引，请传递其结构名称或索引名称（带或不带`SEARCH_PREFIX`，因此使用`staging_`，`staging_posts`和`posts`都匹配`Post`）：

```shell
laravel search:index Post
```

搜索尚不存在的索引会返回空结果（`null`对应`raw`）而不是失败，因此页面在首次导入之前可以继续工作。如果在新服务器上搜索什么也没找到，请检查`SEARCH_PREFIX`是否与创建索引时使用的前缀匹配。

要删除索引及其所有文档和设置，例如用`searchable(index = "..")`重命名索引后，请使用模型名称或索引名称运行`search:delete-index`。 `SEARCH_PREFIX` 会自动添加，除非名称已以此开头：

```shell
laravel search:delete-index Post
laravel search:delete-index old_posts
```

当索引不存在时，该命令表示没有任何内容可删除，并且在每个引擎上和任何名称上仍然会成功，因此删除旧索引的部署脚本可能会再次运行。

<a name="making-models-searchable"></a>
## 使模型可搜索

要使模型可搜索，请将`searchable`添加到其`#[model(..)]`属性中，将搜索的字段标记为`#[search]`，并实现`Searchable`。 `Searchable`上的每个方法都有一个默认实现，因此一个空块就足以启动：

```rust
// src/models/post.rs
use laravel::model::model;
use laravel::search::Searchable;

#[model(searchable)]
pub struct Post {
    pub id: i64,
    #[search]
    pub title: String,
    #[search(filterable)]
    pub published: bool,
}

impl Searchable for Post {}
```

<a name="marking-fields"></a>
### 标记字段

搜索仅读取您标记的字段，因此未标记的列（例如`stripe_customer_id`）不会出现在您的索引中。裸露的`#[search]`将字段标记为可搜索文本。要将一个文本字段中的匹配排名高于另一个文本字段（在支持字段权重的引擎上），请传递`weight`：

```rust
use laravel::model::model;
use laravel::search::Searchable;

#[model(searchable)]
pub struct Post {
    pub id: i64,
    #[search(weight = 3)]
    pub title: String,
    #[search]
    pub body: String,
}

impl Searchable for Post {}
```

过滤和排序也需要标记，因为搜索只能对索引跟踪的字段进行过滤或排序。标记字段`filterable`以使其在搜索查询中可过滤，标记为`sortable`以使其可排序。单个字段可以同时包含：

```rust
#[search(filterable, sortable)]
pub created_at: Timestamp,
```

文本字段也可以是可过滤或可排序的。当字段既要匹配搜索词又允许过滤时，请在`filterable`或`sortable`旁边写上`text`，例如读者通过键入或从下拉列表中选择来搜索的类别：

```rust
#[search(text, filterable)]
pub category: String,
```

每个字段标记控制索引如何处理该字段：

| 马克 | 目的 |
| --- | --- |
| `#[search]`或`#[search(text)]` | 将字段标记为可搜索文本。 |
| `#[search(weight = 3)]` | 在支持权重的引擎上，此文本字段中的匹配排名高于较轻的字段。 |
| `#[search(filterable)]` | 使该字段可用于搜索过滤器。 |
| `#[search(sortable)]` | 使该字段可用于对搜索结果进行排序。 |

文本标记适用于`String`字段，而`filterable`和`sortable`适用于任何标量列。模型的主键始终被索引，并且可以在没有标记的情况下进行过滤或排序。无法标记主键用于文本搜索；如果查询可能是 ID，请在处理函数中按主键查找行。

<a name="engine-specific-behavior"></a>
### 特定于引擎的行为

虽然您的模型定义和搜索查询在各个引擎中保持相同，但每个引擎在匹配文本、索引字段和排序结果时都有自己的优势和细微差别。选择或更换引擎时请记住以下详细信息。

<a name="database-engine"></a>
#### 数据库

在`database`引擎上，裸露的`#[search]`运行不区分大小写的子字符串`LIKE`匹配（`%terms%`），并且`weight`被忽略。为了获得更好的性能或更严格的数据库查询匹配，您可以使用两个附加文本标记：

- `#[search(prefix)]`运行前缀`LIKE`匹配（`terms%`），可以使用标准索引，适合电子邮件地址或 slugs 等字段。
- `#[search(full_text)]`运行基于单词的全文搜索，按相关性排名，适合长文本，例如简介或文章正文。

```rust
use laravel::model::model;
use laravel::search::Searchable;

#[model(searchable)]
pub struct User {
    pub id: i64,
    #[search]
    pub name: String,
    #[search(prefix)]
    pub email: String,
    #[search(full_text)]
    pub bio: String,
}

impl Searchable for User {}
```

专用引擎将`prefix`和`full_text`视为与`#[search]`相同，因为它们已经自动处理标记化、前缀匹配和全文索引。

`full_text`字段需要 PostgreSQL、MySQL 和 MariaDB 上的全文索引。在表的迁移中用[`table.full_text`](schema.md#creating-indexes)创建：

```rust
table.text("body");
table.full_text(["body"]);
```

<a name="meilisearch-and-typesense"></a>
#### Meilisearch 和 Typesense

Meilisearch 和 Typesense 会匹配整个单词和单词前缀，并具有拼写错误容差，而不是任意子字符串，因此`onara`不会匹配“Editorial Carbonara”，而`otw`则匹配“Taylor Otwell”。

在Typesense上，主键存储为文本，因此搜索无法按主键排序或使用`lt`、`le`、`gt`或`ge`进行过滤（仅限`eq`、`ne`、`is_in`和`is_not_in`）。

<a name="turbopuffer-engine"></a>
#### Turbopuffer

Turbopuffer匹配整个单词，并将搜索词的最后一个单词视为前缀。 Turbopuffer不支持对具有搜索词的查询进行排序，因此除非搜索词为空，否则`order_by`、`latest`和`oldest`将失败。

<a name="naming-the-index"></a>
### 命名索引

默认情况下，每个可搜索模型的索引以其表命名，前面带有`SEARCH_PREFIX`。在`database`引擎上，索引就是表本身。如果您想要不同的索引名称，例如当两个模型共享一张表时，请将`index`传递给`searchable`：

```rust
#[model(searchable(index = "articles"))]
pub struct Post {
    // ...
}
```

<a name="choosing-which-rows-are-searchable"></a>
### 选择可搜索的行

默认情况下，模型表中的每一行都是可搜索的。当搜索结果中只应出现某些行时，例如已发表的帖子而不是草稿，请在`Searchable`上执行`indexed`。它接收模型的查询并缩小范围。每次搜索、同步和导入都从它返回的查询开始：

```rust
use laravel::db::Builder;
use laravel::search::Searchable;

impl Searchable for Post {
    fn indexed(query: Builder<Self>) -> Builder<Self> {
        query.filter(Post::published.eq(true))
    }
}
```

因为`indexed`使用的是普通模型查询，所以它支持任何条件，包括关系条件和用`with`进行预加载。例如，论坛可能只允许具有至少一个回复的主题可供搜索。关系的`exists`条件来自`Relation`trait，因此将其导入模型文件中：

```rust
use laravel::db::Builder;
use laravel::model::Relation;
use laravel::search::Searchable;

impl Searchable for Post {
    fn indexed(query: Builder<Self>) -> Builder<Self> {
        query.filter(Post::comments.exists())
    }
}
```

<a name="searching"></a>
## 搜索中

在模型的`#[model(searchable)]`属性中加入`searchable`即可获得`search`方法。将搜索词传给`Post::search`，再调用`get`获取匹配的模型，默认按相关性排序。下面的处理函数用[`#[laravel::query]`](requests.md#query-string-input)结构体读取查询参数`q`，并将匹配的帖子以 JSON 返回：

```rust
use laravel::prelude::*;

use crate::models::Post;

#[laravel::query]
pub struct PostSearch {
    #[default]
    q: String,
}

pub async fn index(
    Query(search): Query<PostSearch>,
) -> laravel::Result<Json<Vec<Post>>> {
    let posts = Post::search(&search.q).get().await?;

    Ok(Json(posts))
}
```

除了`get`之外，您还可以只获取最佳匹配，限制结果数量，或者只获取匹配的主键而不加载模型：

```rust
let post = Post::search("rust").first().await?;

let posts = Post::search("rust").limit(5).get().await?;

let ids = Post::search("rust").keys().await?;
```

`first`返回`Option<Post>`，没有行匹配时返回`None`。

`Post::search`返回`laravel::search::Query<Post>`。如果多个处理函数将相同的过滤器添加到其搜索中，例如公共搜索页面和管理页面都仅搜索已发布的帖子，则您可以编写一个接受并返回该类型的函数：

```rust
use laravel::search::Query;

use crate::models::Post;

fn published(search: Query<Post>) -> Query<Post> {
    search.filter(Post::published.eq(true))
}
```

<a name="filtering-and-ordering"></a>
### 过滤和排序

搜索接受与模型查询相同的过滤条件。例如，博客的搜索框可能会将结果限制为已发布的帖子：

```rust
let posts = Post::search(terms)
    .filter(Post::published.eq(true))
    .get()
    .await?;
```

默认情况下，结果按相关性排名。如果您的搜索页面允许用户覆盖相关性排名（例如，将匹配的帖子最新排序在前或按价格对产品排序），请调用`order_by`、`latest`或`oldest`：

```rust
let posts = Post::search(terms)
    .filter(Post::published.eq(true))
    .latest(Post::created_at)
    .get()
    .await?;
```

有些过滤器仅在读者要求时才适用，例如从搜索框旁边的下拉列表中选择的类别。无需分几步构建搜索，而是将可选值传递给`when_some`。 Laravel 仅当值为`Some`时才应用过滤器，并将里面的值传递给它。如果`Post`有一个标记为`#[search(filterable)]`的`category`字段，则仅当请求有一个时，处理函数可能会过滤`category`查询参数：

```rust
use laravel::prelude::*;

use crate::models::Post;

#[laravel::query]
pub struct PostSearch {
    #[default]
    q: String,
    category: Option<String>,
}

pub async fn index(
    Query(search): Query<PostSearch>,
) -> laravel::Result<Json<Vec<Post>>> {
    let posts = Post::search(&search.q)
        .when_some(search.category, |query, category| {
            query.filter(Post::category.eq(category))
        })
        .get()
        .await?;

    Ok(Json(posts))
}
```

`when`与`bool`的作用相同，例如`.when(only_published, |search| search.filter(Post::published.eq(true)))`。

每个`filter`使用`eq`、`ne`、`lt`、`le`、`gt`或`ge`将一个字段与一个值进行比较，或者使用`is_in`或`is_not_in`与一列值进行比较。每场比赛都必须通过您添加的每个过滤器。要匹配一个字段的任意多个值，例如两个类别中任一类别的帖子，请使用`is_in`：

```rust
let posts = Post::search(terms)
    .filter(Post::published.eq(true))
    .filter(Post::category.is_in(["go", "rust"]))
    .get()
    .await?;
```

过滤器必须针对标记为`filterable`的字段或模型的主键，并且排序必须针对标记为`sortable`的字段或主键。

搜索查询不支持复合条件（`&`、`|`、`!`）和纯 SQL 条件（`like`、关系`has`、`db::raw!`）。将仅限 SQL 的约束改为[`indexed`](#choosing-which-rows-are-searchable)。

<a name="loading-relationships"></a>
### 加载关系

当您的结果需要相关模型，例如每个帖子的作者时，请调用`with`。它[预加载关系](model-relationships.md#eager-loading)到返回的模型上，就像模型查询的`with`所做的那样：

```rust
let posts = Post::search(terms)
    .with(Post::author)
    .get()
    .await?;
```

要在每次搜索模型时立即加载关系，请在[`indexed`](#choosing-which-rows-are-searchable)内调用`with`。

<a name="pagination"></a>
### 分页

要对搜索结果进行分页，请调用`paginate`或`simple_paginate`。两者都返回相同的[分页器](pagination.md)作为模型查询，并且它们的页面链接保留了请求的整个查询字符串，因此`/posts?q=rust`的第2页链接到`/posts?q=rust&page=2`：

```rust
use laravel::pagination::Paginator;
use laravel::prelude::*;

use crate::models::Post;

#[laravel::query]
pub struct PostSearch {
    #[default]
    q: String,
}

pub async fn index(
    Query(search): Query<PostSearch>,
) -> laravel::Result<Json<Paginator<Post>>> {
    let posts = Post::search(&search.q)
        .filter(Post::published.eq(true))
        .paginate(15)
        .await?;

    Ok(Json(posts))
}
```

`paginate`对每个匹配行进行计数，以便显示总页数。如果您只需要上一个和下一个链接，请调用`simple_paginate`跳过计数。

<a name="engine-options"></a>
### 发动机选项

每个搜索服务都提供 Laravel 不换行的设置，例如Meilisearch的`matchingStrategy`或Typesense的`num_typos`。将它们作为 JSON 传递给`options`，Laravel 将它们合并到传出请求中。 `database`引擎没有发送请求，因此用`options`或`raw`进行搜索会失败：

```rust
use serde_json::json;

let posts = Post::search(terms)
    .options(json!({ "matchingStrategy": "all" }))
    .get()
    .await?;
```

当您需要比加载模型更多的引擎响应时，例如Meilisearch的突出显示片段，请调用`raw`而不是`get`。它将引擎的完整 JSON 响应返回为`serde_json::Value`。默认情况下，Laravel 仅针对每个文档的主键询问Meilisearch和Typesense，因此当您希望在原始响应中添加其他字段时，请在Meilisearch上传递`attributesToRetrieve`（或在Typesense上传递`include_fields`）：

```rust
use serde_json::json;

let response = Post::search(terms)
    .options(json!({
        "attributesToRetrieve": ["id", "title"],
        "attributesToHighlight": ["title"],
    }))
    .raw()
    .await?;

if let Some(hits) = response["hits"].as_array() {
    for hit in hits {
        let id = hit["id"].as_i64();
        let highlighted = hit["_formatted"]["title"].as_str();
        // ...
    }
}
```

任何与 Laravel 发送的参数同名的选项都会替换 Laravel 的值。例如，传递Meilisearch的`filter`会替换Laravel生成的过滤器，传递`limit`会覆盖Laravel的分页大小。

传递本机过滤器选项也是您在不同字段中表达`OR`条件的方式。因为它替换了 Laravel 构建的每个过滤器（包括租户过滤器，如`team_id`），所以在表达式中包含所有必需的条件。例如，在Meilisearch上，将`team_id`、`shared`、`user_id`标记为`filterable`：

```rust
let filter = format!(
    "team_id = {} AND (shared = true OR user_id = {})",
    user.team_id, user.id
);

let posts = Post::search(terms)
    .options(json!({ "filter": filter }))
    .get()
    .await?;
```

<a name="semantic-search"></a>
## 语义搜索

文本搜索会找到包含读者文字的帖子，但读者经常用不同的文字描述他们想要的内容。有人输入“意大利面食谱”，希望您的帖子标题为“我如何制作carbonara”，即使它从未使用“意大利面”一词。

语义搜索按含义匹配帖子。嵌入模型将每篇文章的文本转换为嵌入，即将具有相似含义的文本靠近在一起的数字列表，并且每次搜索都会将读者的术语与存储的嵌入进行比较。

<a name="embedding-your-models"></a>
### 嵌入您的模型

要使模型可按含义搜索，请在`#[model(..)]`中声明其嵌入，并使用嵌入模型生成的维度数，例如 OpenAI 的`text-embedding-3-small`为 1,536：

```rust
use laravel::model::model;
use laravel::search::Searchable;

#[model(searchable(embedding(dimensions = 1536)))]
pub struct Post {
    pub id: i64,
    #[search(weight = 3)]
    pub title: String,
    #[search(full_text)]
    pub body: String,
}

impl Searchable for Post {}
```

Laravel 如何存储这些向量取决于您的搜索引擎：

- **Meilisearch、Typesense和Turbopuffer**将每个模型的嵌入与其其他字段一起直接存储在搜索索引中，因此您的数据库表不需要`embedding`列。添加`embedding(...)`后，运行`search:index`（在Meilisearch和Typesense上），使索引包含向量字段，然后运行[`search:import`](#importing-and-flushing)嵌入现有行。
- **`database`**  将每个模型的嵌入存储在模型表上名为`embedding`的向量列中（在具有 pgvector 和 MariaDB 11.7+ 的 PostgreSQL 上受支持）。

<a name="storing-embeddings-in-your-database"></a>
#### 将嵌入存储在数据库中

如果您使用`database`引擎，请在迁移中添加具有相同维数的可为空的`embedding`向量列。您的模型结构不需要它的字段：

```rust
table.vector("embedding", 1536).nullable();
```

在 PostgreSQL 上，您可以链接`.index()`来添加 HNSW 向量索引，以便在大型表上进行更快的语义搜索。了解更多请查看[架构生成器指南中有关向量列的部分](schema.md#vector-columns)：

```rust
table.vector("embedding", 1536).nullable().index();
```

<a name="registering-an-embedder"></a>
#### 注册嵌入器

Laravel 本身不会调用嵌入提供者，因此请在`src/app.rs`中使用`app.search().embed_with`注册嵌入器函数。您的嵌入器会收到一个`Vec<String>`，并以相同的顺序为每个输入文本返回一个`laravel::db::Vector`：

```rust
// src/app.rs
use laravel::db::Vector;

Application::configure()
    .with_services(|app| {
        app.search().embed_with(|texts: Vec<String>| async move {
            // Generate embeddings with OpenAI or another provider...
            Ok(Vec::<Vector>::new())
        });
    })
    // ...
```

注册后，Laravel 每当[同步](#keeping-the-index-in-sync)时都会嵌入一个模型（每次调用最多 100 行）。在`database`引擎上，Laravel 仍然在`create!`之后以及更新标记字段后嵌入模型，将向量保存到`embedding`列，而不会触发另一次同步。要嵌入已存在的行，请运行[`search:import`](#importing-and-flushing)。

<a name="customizing-the-embedded-text"></a>
#### 自定义嵌入文本

默认情况下，Laravel 嵌入所有标记为搜索的非空文本字段（`#[search]`、`prefix`、`full_text`或`weight`），并用空行连接。未标记的列永远不会嵌入或发送到索引。

要自定义嵌入的文本（例如，当正文超出模型的令牌限制时仅嵌入标题），请实施`embedding_input`。因为 Laravel 无法判断`embedding_input`读取哪些列，所以返回`Some`会在每次更新时同步，除非您也覆盖[`needs_reindex`](#keeping-the-index-in-sync)：

```rust
use laravel::search::Searchable;

impl Searchable for Post {
    fn embedding_input(&self) -> Option<String> {
        Some(self.title.clone())
    }
}
```

当要嵌入的文本为空时，Laravel 会跳过调用嵌入器并清除模型存储的嵌入。

<a name="searching-by-meaning"></a>
### 按含义搜索

调用`semantic`根据帖子存储的嵌入与读者术语的嵌入的接近程度对帖子进行排名，最相似的排在第一位。 Laravel 在搜索运行时嵌入术语，并且与帖子的文本不直接匹配，因此“意大利面食谱”找到了 Carbonara 帖子：

```rust
let posts = Post::search("pasta recipes")
    .semantic()
    .limit(10)
    .get()
    .await?;
```

紧密度通过余弦相似度来衡量，其中 1 表示相同的含义，对于不相关的文本，值趋向于 0。在`database`引擎上，语义搜索默认保留相似度至少为`0.4`的帖子。 Meilisearch、Typesense和Turbopuffer按照相似度对每个帖子进行排名，没有截止点。通过`min_similarity`自行设置截止点：

```rust
let posts = Post::search(terms)
    .semantic()
    .min_similarity(0.5)
    .paginate(15)
    .await?;
```

在Meilisearch上，`min_similarity`是Meilisearch排名得分的阈值，而不是余弦相似度的阈值，并且具有不相关含义的帖子在那里得分约为0.5。 Turbopuffer没有相似性截止点，所以`min_similarity`在那里失败。

由于每个嵌入模型的余弦相似度分数分布不同，因此您可能需要通过测试一些示例查询并提高不相关结果开始处的阈值来针对您自己的数据调整`min_similarity`。

过滤器、`with`、`limit`和分页的工作方式与文本搜索相同。由于相似性决定了顺序，因此使用`order_by`、`latest`或`oldest`进行语义搜索会失败，并出现命名冲突的错误。带有空白术语的语义或混合搜索也会失败，因为没有可比较的意义，因此当搜索框为空时，回退到文本搜索。

<a name="hybrid-search"></a>
### 混合搜索

语义搜索可能会错过包含确切关键字或产品代码的帖子，而文本搜索会错过以不同单词表达相同想法的帖子。调用`hybrid`将两者结合起来，合并文本排名和语义排名，以便在这两个方面得分都很高的帖子首先出现：

```rust
let posts = Post::search(terms).hybrid().paginate(15).await?;
```

默认情况下，文本和语义排名具有相同的权重（`1.0`和`1.0`）。为了强调其中之一，请调用`weights`，并在文本权重后面加上语义权重。这些数字是相对的：传递`1.0`和`2.0`给出的语义影响是文本匹配的两倍，这在读者很少猜测你的确切术语的帮助中心中效果很好：

```rust
let posts = Post::search(terms)
    .hybrid()
    .weights(1.0, 2.0)
    .paginate(15)
    .await?;
```

`min_similarity`设置混合搜索语义半部分的最小相似度，因此与读者的文字及其含义均不匹配的帖子永远不会出现。

每个引擎都会以自己的方式合并两个排名，因此相同的搜索可能会对每个引擎的帖子进行不同的排序。

<a name="letting-the-engine-embed"></a>
### 让引擎嵌入

如果您不想从应用程序中调用嵌入提供程序，Meilisearch、Typesense和Turbopuffer可以为您的文档和搜索词本身生成嵌入。你的模型只需要标准的`#[model(searchable)]`属性和文本标记，没有`embedding(...)`声明，也没有`embed_with`回调：

```rust
use laravel::model::model;
use laravel::search::Searchable;

#[model(searchable)]
pub struct Post {
    pub id: i64,
    #[search(weight = 3)]
    pub title: String,
    #[search]
    pub body: String,
}

impl Searchable for Post {}
```

使用以下示例之一为所选引擎配置嵌入环境变量后，`semantic()`和`hybrid()`将自动工作。

<a name="typesense-embeddings"></a>
#### Typesense

将`TYPESENSE_EMBEDDING_MODEL`设置为Typesense支持的模型，例如其内置的`ts/all-MiniLM-L12-v2`，然后运行`laravel search:index`。该命令添加 Typesense 根据模型的文本字段计算的`embedding`字段：

```ini
TYPESENSE_EMBEDDING_MODEL=ts/all-MiniLM-L12-v2
```

<a name="turbopuffer-embeddings"></a>
#### Turbopuffer

将`TURBOPUFFER_EMBEDDING_MODEL`设置为您所在地区可用的[Turbopuffer 的嵌入模型](https://turbopuffer.com/docs/embedding)之一。 Laravel 将每个帖子的文本字段（用空行连接）写入 Turbopuffer 嵌入的`embedding_input`属性：

```ini
TURBOPUFFER_EMBEDDING_MODEL=openai/text-embedding-3-small
```

由于 Turbopuffer 按嵌入令牌计费，因此运行`laravel search:import`一次即可嵌入现有行，而不是在每次部署时运行。如果命名空间已经保存了设置`TURBOPUFFER_EMBEDDING_MODEL`之前的文档，请使用`search:delete-index`、`search:index`和`search:import`重建命名空间。

<a name="meilisearch-embeddings"></a>
#### Meilisearch

对于Meilisearch自行运行的模型，将`MEILISEARCH_EMBEDDING_SOURCE`设置为`huggingFace`，或者设置为`openAi`，并在`MEILISEARCH_EMBEDDING_MODEL`中命名该模型。 OpenAI模型还需要`MEILISEARCH_EMBEDDING_API_KEY`：

```ini
MEILISEARCH_EMBEDDING_SOURCE=huggingFace
MEILISEARCH_EMBEDDING_MODEL=BAAI/bge-small-en-v1.5
```

```ini
MEILISEARCH_EMBEDDING_SOURCE=openAi
MEILISEARCH_EMBEDDING_MODEL=text-embedding-3-small
MEILISEARCH_EMBEDDING_API_KEY=sk-...
```

由于Meilisearch将嵌入器配置存储在每个索引的设置中，因此运行`laravel search:index`（即使在尚无数据的新应用程序上）以在可搜索索引上注册嵌入器。 Meilisearch嵌入每个模型标记文本字段的前 400 字节，并用空行连接。

如果您稍后更改源、模型或标记文本字段（或取消设置`MEILISEARCH_EMBEDDING_SOURCE`），请再次运行`laravel search:index`以更新或删除嵌入器。

如果您想自己在每个索引的设置中配置嵌入器（例如带有自定义`documentTemplate`的嵌入器，如[Meilisearch人工智能搜索指南](https://www.meilisearch.com/docs/capabilities/hybrid_search/getting_started)所述），请将`MEILISEARCH_EMBEDDER`设置为其名称。然后 Laravel 使用该嵌入器进行搜索，而不修改其设置：

```ini
MEILISEARCH_EMBEDDER=posts
```

<a name="keeping-the-index-in-sync"></a>
## 保持索引同步

每当您的应用程序在可搜索模型上调用`create!`、`update!`、`delete`或`destroy`时，Laravel 都会在写入的[数据库事务](database.md#transactions)提交后同步该行。如果事务回滚，则不会同步任何内容。

Typesense和Turbopuffer反映同步写入一返回。 Meilisearch在后台异步应用写入，因此新的或更新的帖子可能需要一段时间才能在写入完成后出现在搜索结果中。

每次同步都会通过[`indexed`](#choosing-which-rows-are-searchable)重新读取该行。如果`indexed`仍然返回该行，Laravel 将其标记的字段发送到索引。如果没有，例如当帖子取消发布或删除时，Laravel 会从索引中删除该行。

仅当更新更改标记字段或主键时才会同步，因此更新未标记的列（例如视图计数）会跳过同步。定义`indexed`或`embedding_input`的模型会在每次更新时同步，因为 Laravel 无法分辨这些方法检查哪些列。要控制哪些列更改会触发同步，请覆盖`needs_reindex`：

```rust
use laravel::model::Changes;
use laravel::search::Searchable;

impl Searchable for Post {
    fn needs_reindex(&self, changes: &Changes<Self>) -> bool {
        changes.has(Post::title) || changes.has(Post::author_id)
    }
}
```

如果搜索引擎在同步期间失败（例如当搜索服务无法访问时），数据库写入仍然会成功，因为该行已保存。 Laravel 没有使写入失败，而是[报告](errors.md#reporting-errors)模型名称和密钥的同步错误，以及`create!`、`update!`、`delete`或周围事务照常返回。要在短暂中断期间自动重试，请启用[排队同步](#queueing-syncs)。一旦服务恢复，将受影响的行传递给`search::sync`或运行`search:import`以重新同步表。因为你直接调用`search::sync`，它会向调用者返回同步错误。

`database`引擎直接查询表，没有单独的索引来同步，除了[他们宣称](#embedding-your-models)模型的嵌入。

<a name="queueing-syncs"></a>
### 排队同步

默认情况下，Laravel 在模型写入返回之前同步索引。在生产中，设置`SEARCH_QUEUE=true`，以便同步在您的[队列](queues.md)上运行，并且缓慢的搜索服务永远不会延迟网络请求：

```ini
SEARCH_QUEUE=true
```

当编辑在一分钟内多次保存帖子时，索引只需要最终版本。 Laravel [去抖](queues.md#debounced-jobs)单行同步，因此任务在运行之前等待 5 秒以进行进一步编辑（最多 1 分钟）。如果搜索服务暂时不可用，排队同步会重试最多 10 次，并延迟 1、5 和 30 秒，然后再移动到失败的任务表，并出现模型和键命名错误（例如``syncing `Post` 42: ...``）。

每个单行同步还会在默认的[缓存](cache.md)存储中获取该行的锁定，因此较旧、较慢的同步无法覆盖较新的同步。如果排队同步发现该行被锁定，它会释放回队列一秒钟，这算作 10 次尝试之一。由于去抖动和行锁都存在于缓存中，因此在生产中使用共享缓存存储，例如`database`或`redis`。

要调整去抖动窗口，请创建`src/config/search.rs`[配置文件](configuration.md#config-files)并将其注册到`src/config/mod.rs`中：

```rust
// src/config/search.rs
use laravel::config::search::Search;
use laravel::config::{self, Env};
use laravel::time::ToSpan;

#[config::section]
fn search(env: &Env) -> Search {
    Search {
        debounce_for: 10.seconds().into(),
        max_wait: 2.minutes().into(),
        ..Search::from_env(env)
    }
}
```

<a name="writes-that-skip-model-events"></a>
### 跳过模型事件的写入

批量查询操作如`Post::query().filter(..).update()`、`insert`和`upsert`不会调度[模型事件](models.md#events)，因此 Laravel 不会自动同步它们。运行批量写入后，将相同的查询传递给`search::sync`：

```rust
use laravel::search;

Post::query()
    .filter(Post::author_id.eq(author.id))
    .update()
    .published(false)
    .await?;

search::sync(Post::query().filter(Post::author_id.eq(author.id))).await?;
```

`search::sync`接受模型查询、单个模型（例如`&post`）或模型列表。它提取它们的主键，通过[`indexed`](#choosing-which-rows-are-searchable)以 500 个块的形式重新查询数据库，更新插入仍然匹配的行，并删除不再存在或不再匹配`indexed`的任何键。当`SEARCH_QUEUE=true`时，每 500 行调度一个队列任务，不进行去抖动。

当您已有要删除的记录 ID 时，`Post::destroy(ids).await?`将删除它们并自动同步索引。对于基于查询的批量删除，`search::sync`看不到已删除的行，因此首先加载帖子，运行删除，然后将它们传递给`search::sync`以将其从索引中删除：

```rust
use laravel::search;

let posts = Post::query().filter(Post::author_id.eq(author.id));
let deleted = posts.get().await?;

posts.delete().await?;

search::sync(&deleted).await?;
```

<a name="pausing-syncing"></a>
### 暂停同步

当您需要写入多行而不单独同步每一行时，例如在随后导入整个表的数据填充器中，请将写入包装在`search::without_syncing`中：

```rust
use laravel::search;

search::without_syncing(async || {
    // Create the posts...
    Ok(())
})
.await?;
```

其他模型事件监听器继续在`without_syncing`内运行。在闭包内显式调用`search::sync`仍然会同步您传递给它的行。即使在事务提交之后，在[数据库事务](database.md#transactions)内执行的写入也不会同步，无论`without_syncing`包装事务还是在其中运行。

在暂停同步的数据填充器或插入大量行`insert`的数据填充器之后，运行`search:import`，以便索引保存新帖子：

```shell
laravel db:seed
laravel search:import Post
```

<a name="importing-and-flushing"></a>
### 导入与清空索引

当您使现有模型可搜索或更改其标记时，运行`search:import`以 500 块为单位更新插入`indexed`返回的每一行，从而就地更新现有文档。当`SEARCH_QUEUE=true`时，Laravel 每 500 行排队一个任务。传递模型的结构体名称或索引名称（带或不带`SEARCH_PREFIX`）：

```shell
laravel search:import Post
```

要在导入前清除索引（例如，删除不再匹配`indexed`的陈旧文档），请传递`--fresh`。要从模型索引中删除每个文档而不重新导入，请运行`search:flush`：

```shell
laravel search:import Post --fresh
laravel search:flush Post
```

对于[声明嵌入](#embedding-your-models)的模型，`search:import`还会为每行重新生成嵌入（包括在`database`引擎上，它填充`embedding`列）。在切换嵌入模型或更改模型嵌入的文本后运行它。由于 Laravel 以 100 行为批次调用嵌入提供程序，因此导入大表可能需要一段时间。

<a name="custom-engines"></a>
## 定制引擎

如果你想使用 Laravel 未自带的搜索服务，例如 Algolia，请为你自己的类型实现`search::Engine`。引擎存储 Laravel 发送的文档并使用匹配行的键回答搜索。 Laravel 在调用引擎之前根据您的标记验证过滤器和订单，然后加载返回键的模型：

```rust
use laravel::search::{Document, Engine, Hits, Index, Search};
use serde_json::Value;

pub struct Algolia {
    pub app_id: String,
}

impl Engine for Algolia {
    async fn upsert(
        &self,
        index: &Index,
        documents: &[Document],
    ) -> laravel::Result<()> {
        // Send the documents to Algolia...
        todo!()
    }

    async fn delete(&self, index: &Index, keys: &[Value]) -> laravel::Result<()> {
        // Remove the documents with these keys...
        todo!()
    }

    async fn search(&self, index: &Index, search: &Search) -> laravel::Result<Hits> {
        // Search Algolia and return the keys it finds...
        todo!()
    }

    async fn flush(&self, index: &Index) -> laravel::Result<()> {
        // Remove every document...
        todo!()
    }

    async fn sync_index(&self, index: &Index) -> laravel::Result<()> {
        // Create the index when it's missing, and send its settings...
        todo!()
    }

    async fn delete_index(&self, name: &str) -> laravel::Result<bool> {
        // Delete the index, returning whether it existed...
        todo!()
    }
}
```

接下来，使用`EngineConfig::custom`选择`src/config/search.rs`中的引擎并附加您的设置结构：

```rust
// src/config/search.rs
use laravel::config::search::{EngineConfig, Search};
use laravel::config::{self, Env};

#[derive(Debug)]
pub struct AlgoliaSettings {
    pub app_id: String,
}

#[config::section]
fn search(env: &Env) -> Search {
    let settings = AlgoliaSettings {
        app_id: env.get("ALGOLIA_APP_ID").unwrap_or_default(),
    };

    Search {
        engine: EngineConfig::custom("algolia").settings(settings).into(),
        ..Search::from_env(env)
    }
}
```

最后在`src/app.rs`中注册同名发动机厂。 Laravel 在第一次搜索或同步时调用工厂，并通过`definition.settings`传递您的设置：

```rust
// src/app.rs
Application::configure()
    .with_services(|app| {
        app.search().extend("algolia", async |_app, definition| {
            let settings = definition.settings::<AlgoliaSettings>()?;

            Ok(Algolia {
                app_id: settings.app_id.clone(),
            })
        });
    })
```

包可以在其[服务提供商的](packages.md#service-providers)`register`方法中注册自定义引擎。如果`SEARCH_ENGINE`命名了一个没有代码注册的引擎，应用程序将无法启动，并出现命名错误。

<a name="testing"></a>
## 测试

大多数可搜索模型的测试应在`database`引擎上运行。新应用程序将`SEARCH_ENGINE=database`固定在`src/testing.rs`中，因此即使您的`.env`选择Meilisearch进行开发，您的测试也会使用它。 `database`引擎直接搜索您的测试数据库，因此创建帖子并搜索它的测试不需要搜索服务，也不需要超出您通常的[测试数据库](testing.md#refreshing-the-database)之外的设置：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_search_page_finds_published_posts(
    app: Application,
) -> laravel::Result<()> {
    create!(Post { title: "Rust tips", published: true }).await?;
    create!(Post { title: "Rust drafts", published: false }).await?;

    app.get("/posts?q=rust")
        .await
        .assert_ok()
        .assert_json(json!({ "data": [{ "title": "Rust tips" }] }));

    Ok(())
}
```

每次同步时[声明其嵌入](#embedding-your-models)都会调用您的嵌入器的模型，即使在`database`引擎上也是如此，因此这些测试将调用您的嵌入提供程序。当测试不关心搜索时，例如帖子编辑表单的测试，请在`discard`引擎上运行。 `discard`引擎不会索引任何内容，也不会找到任何内容，也不会调用您的嵌入器。要在每次测试中使用它，请更改`src/testing.rs`中的`SEARCH_ENGINE`覆盖：

```rust
// src/testing.rs
.with_envs([
    // ...
    ("SEARCH_ENGINE", "discard"),
])
```

<a name="testing-against-a-dedicated-engine"></a>
#### 针对专用引擎进行测试

引擎特定的行为，例如Typesense的拼写错误容忍度，仅在真实服务中显示。将这些测试保存在单独的文件中，例如`tests/search_engines.rs`并将其标记为`#[ignore]`。用`with_envs`覆盖`SEARCH_ENGINE`并设置专用的`SEARCH_PREFIX`（例如`test_blog_`），这样删除测试索引就不会影响您的开发索引：

```rust
// tests/search_engines.rs
use laravel::model::create;
use laravel::testing::prelude::*;

fn app_on_typesense() -> Application {
    app::testing::configure()
        .with_envs([
            ("SEARCH_ENGINE", "typesense"),
            ("SEARCH_PREFIX", "test_blog_"),
        ])
        .create()
}

#[laravel::test(app = app_on_typesense)]
#[ignore = "needs Typesense"]
async fn typesense_tolerates_typos(app: Application) -> laravel::Result<()> {
    app.command("search:index Post").await.assert_successful();
    let post = create!(Post { title: "Carbonara at home" }).await?;

    let found = Post::search("carbonra").keys().await;
    app.command("search:delete-index Post").await.assert_successful();

    assert_eq!(found?, [post.id]);

    Ok(())
}
```

要仅运行该组，请传递`--ignored`，并添加`--test search_engines`以仅运行该文件中的测试：

```shell
cargo test -- --ignored

cargo test --test search_engines -- --ignored
```

> [!NOTE]
> 在 MySQL 和 MariaDB 上，全文搜索无法查看未提交事务中写入的行。因为使用[`refresh_database`](testing.md#refreshing-the-database)的测试回滚而不提交，所以在 MySQL 或 MariaDB 上的测试找不到`full_text`匹配。在 PostgreSQL 上测试它们。
