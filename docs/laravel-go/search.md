# 搜索

- [简介](#introduction)
- [配置](#configuration)
    - [搜索引擎](#search-engines)
    - [创建索引](#creating-indexes)
- [使模型可搜索](#making-models-searchable)
    - [搜索标签](#search-tags)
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

`search`包可为[模型](models.md)添加全文检索和语义搜索。例如，博客可以让读者按标题和正文搜索，同时只显示已发布的帖子。用标签标记模型中参与搜索的字段后，`search.Query`就会返回匹配的模型，还可以像普通模型查询一样继续筛选、排序和分页：

```go
// models/post.go
package models

import "time"

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id" search:"filterable"`
	Title     string    `json:"title" search:"text,weight=3"`
	Body      string    `json:"body" search:"fulltext"`
	Category  string    `json:"category" search:"filterable"`
	Published bool      `json:"published" search:"filterable"`
	CreatedAt time.Time `json:"created_at" search:"filterable,sortable"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

然后，处理函数将读者的搜索词传递给`search.Query`以检索匹配的帖子：

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	Limit(15).
	Get(r)
```

默认情况下，Laravel 使用`database`引擎，该引擎使用`like`条件以及 PostgreSQL、MySQL 和 MariaDB 上数据库的全文索引直接针对模型的表运行每个搜索。因为它不需要额外的服务，也不需要单独的数据副本，所以它是一个很好的起点。

当您的应用程序超出数据库搜索范围时，例如当读者希望容忍拼写错误或表包含数百万行时，您可以通过更改环境变量切换到[Meilisearch](#meilisearch)、[Typesense](#typesense)或[Turbopuffer](#turbopuffer)。这些服务会为您的可搜索行保留一个专用索引，并且当您的模型发生更改时，Laravel 会保留该索引[同步](#keeping-the-index-in-sync)。您的模型定义和搜索查询在各个引擎中保持不变。

<a name="configuration"></a>
## 配置

在`bootstrap/app.go`内的`Searchable`中列出每个可搜索模型的零值：

```go
// bootstrap/app.go
Searchable: []any{models.Post{}},
```

Laravel 在应用程序启动时验证每个列出的模型的搜索标签，如果模型没有搜索标签或使用未知标签，则返回错误。

Laravel 从环境变量中读取您的搜索设置。默认值适用于大多数应用程序：

| 变量 | 默认 | 它的作用 |
| --- | --- | --- |
| `SEARCH_ENGINE` | `database` | 选择搜索引擎：`database`、`meilisearch`、`typesense`、`turbopuffer`或`discard`。 |
| `SEARCH_QUEUE` | `false` | 从[队列任务](#queueing-syncs)而不是在请求期间运行索引同步。 |
| `SEARCH_PREFIX` | 无前缀 | 在每个索引名称和同步锁定密钥前面添加文本，例如`staging_`，以便共享搜索服务或缓存的应用程序不会发生冲突。 |

<a name="search-engines"></a>
### 搜索引擎

`database`引擎直接搜索PostgreSQL、MySQL、MariaDB、SQLite，不需要额外的环境变量。当您想要禁用索引和搜索时，例如在共享生产数据库的登台服务器上，请设置`SEARCH_ENGINE=discard`。 `discard`引擎不存储任何内容，不查找任何内容，也不嵌入任何内容，因此它永远不会调用您的[包埋机](#embedding-your-models)。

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
TYPESENSE_HOST=127.0.0.1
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
TURBOPUFFER_API_KEY=tpuf_your_key
TURBOPUFFER_REGION=gcp-us-central1
```

<a name="creating-indexes"></a>
### 创建索引

专用搜索引擎跟踪源自您的[搜索标签](#search-tags)的索引设置，例如哪些字段可搜索、可过滤和可排序。运行`search:index`创建缺失的索引并推送这些设置：

```shell
laravel search:index
```

是否需要预先运行`search:index`取决于引擎：

- **Meilisearch**  在过滤、排序或使用嵌入器之前需要`search:index`，因为在推送这些设置之前，Meilisearch 会拒绝过滤和排序。 Laravel 等待设置更新完成，以便在部署后立即使用它们进行搜索。
- **Typesense**  在第一次写入时自动创建缺失的集合，因此在向现有集合添加新的标记字段时只需`search:index`。
- **Turbopuffer**  创建命名空间并在每次写入时自动应用您的架构，因此您可以立即开始编写文档，而无需先运行`search:index`（运行它会在下一次写入之前推送架构更改）。
- **`database`和`discard`** 没有保留单独的索引，因此`search:index`和`search:delete-index`报告没有任何事情可做。

Typesense 和 Turbopuffer 都无法更改现有字段的类型，因此在更改标记字段的 Go 类型后，请运行`search:delete-index`、`search:index`和`search:import`来重建索引。当没有任何更改时，再次运行`search:index`是安全的，因此您仍然可以在`search:import`之前将其包含在部署脚本中。

要创建或更新特定模型的索引，请传递它们的名称：

```shell
laravel search:index Post
```

搜索尚不存在的索引会返回空结果而不是失败，因此页面在首次导入之前可以继续工作。如果在新服务器上搜索什么也没找到，请检查`SEARCH_PREFIX`是否与创建索引时使用的前缀匹配。

要删除索引及其所有文档和设置，例如用`SearchIndex`重命名索引后，请使用模型名称或索引名称运行`search:delete-index`。 `SEARCH_PREFIX` 会自动添加，除非名称已以此开头：

```shell
laravel search:delete-index Post
laravel search:delete-index old_posts
```

当索引不存在时，该命令表示没有任何内容可删除，并且仍然会成功，因此清理旧索引的部署脚本可以安全地运行多次。

<a name="making-models-searchable"></a>
## 使模型可搜索

要使模型可搜索，请将`search`结构体标签添加到搜索读取的字段中，并在`bootstrap/app.go`中的`Searchable`中列出模型的零值：

```go
// models/post.go
package models

type Post struct {
	ID        int64  `json:"id"`
	Title     string `json:"title" search:"text"`
	Published bool   `json:"published" search:"filterable"`
}
```

<a name="search-tags"></a>
### 搜索标签

搜索仅读取您标记的字段，因此未标记的列（例如`stripe_customer_id`）不会出现在您的索引中。标记字段`text`将其标记为可搜索文本。要将一个文本字段中的匹配排名高于另一个文本字段（在支持字段权重的引擎上），请添加`weight=N`：

```go
// models/post.go
package models

type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title" search:"text,weight=3"`
	Body  string `json:"body" search:"text"`
}
```

过滤和排序也需要标签，因为搜索只能对索引跟踪的字段进行过滤或排序。标记字段`filterable`以使其在搜索查询中可过滤，标记为`sortable`以使其可排序。用逗号组合标签，例如`search:"filterable,sortable"`或`search:"text,filterable"`。

每个搜索标签控制索引如何处理该字段：

| 标签 | 目的 |
| --- | --- |
| `text` | 将字段标记为可搜索文本。 |
| `weight=N` | 在支持权重的引擎上，此文本字段中的匹配排名高于较轻的字段。 |
| `filterable` | 使该字段可用于搜索过滤器。 |
| `sortable` | 使该字段可用于对搜索结果进行排序。 |

文本标签适用于字符串字段，每个可搜索模型至少需要一个。 `filterable`和`sortable`适用于字符串、数字、布尔值、`time.Time`字段以及编组到文本（例如`uuid.UUID`）的类型。模型的主键始终被索引，并且可以在没有标签的情况下进行过滤或排序。无法为文本搜索标记主键；如果查询可能是 ID，请在处理函数中按主键查找行。

<a name="engine-specific-behavior"></a>
### 特定于引擎的行为

虽然您的模型定义和搜索查询在各个引擎中保持相同，但每个引擎在匹配文本、索引字段和排序结果时都有自己的优势和细微差别。选择或更换引擎时请记住以下详细信息。

<a name="database-engine"></a>
#### 数据库

在`database`引擎上，`text`运行不区分大小写的子字符串`like`匹配（`%terms%`）并且`weight=N`被忽略。为了获得更好的性能或更严格的数据库查询匹配，您可以使用两个额外的文本标签：

- `prefix`运行前缀`like`匹配（`terms%`），可以使用标准索引，适合电子邮件地址或 slugs 等字段。
- `fulltext`运行基于单词的全文搜索，按相关性排名，适合长文本，例如简介或文章正文。

```go
// models/user.go
package models

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name" search:"text"`
	Email string `json:"email" search:"prefix"`
	Bio   string `json:"bio" search:"fulltext"`
}
```

专用引擎将`prefix`和`fulltext`视为与`text`相同，因为它们已经自动处理标记化、前缀匹配和全文索引。

`fulltext`字段需要 PostgreSQL、MySQL 和 MariaDB 上的全文索引。使用[`table.FullText`](schema.md#creating-indexes)在迁移中创建它：

```go
table.Text("body")
table.FullText("body")
```

<a name="meilisearch-and-typesense"></a>
#### Meilisearch 和 Typesense

Meilisearch 和 Typesense 会匹配整个单词和单词前缀，并具有拼写错误容差，而不是任意子字符串，因此`onara`不会匹配“Editorial Carbonara”，而`otw`则匹配“Taylor Otwell”。

在 Typesense 上，主键存储为文本，因此搜索无法按主键排序或使用`WhereLt`、`WhereLe`、`WhereGt`或`WhereGe`进行过滤（仅限`WhereEq`、`WhereNe`、`WhereIn`和`WhereNotIn`）。

<a name="turbopuffer-engine"></a>
#### Turbopuffer

Turbopuffer 匹配整个单词并将搜索词的最后一个单词视为前缀。 Turbopuffer 不支持对具有搜索词的查询进行排序，因此`OrderBy`、`Latest`和`Oldest`会返回错误，除非搜索词为空。

<a name="naming-the-index"></a>
### 命名索引

默认情况下，每个可搜索模型的索引以其表命名，前面带有`SEARCH_PREFIX`。在`database`引擎上，索引就是表本身。如果您想要不同的索引名称，例如当两个模型共享一个表时，请在模型上定义一个`SearchIndex`方法：

```go
func (Post) SearchIndex() string {
	return "articles"
}
```

<a name="choosing-which-rows-are-searchable"></a>
### 选择可搜索的行

默认情况下，模型表中的每一行都是可搜索的。当搜索结果中只应出现某些行时，例如已发布的帖子而不是草稿，请在模型上定义`SearchIndexed`方法。它接收模型的查询并缩小范围。每次搜索、同步和导入都从它返回的查询开始，因此即使没有`WhereEq("published", true)`，草稿也不会出现：

```go
func (Post) SearchIndexed(q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereEq("published", true)
}
```

因为`SearchIndexed`使用的是普通模型查询，所以它支持任意条件，也支持`With`的预加载。

<a name="searching"></a>
## 搜索中

使用模型类型和要查找的术语调用`search.Query`，然后使用`Get`、`First`、`Keys`、`Paginate`或`SimplePaginate`等终端方法运行它。默认情况下，结果按相关性排名。例如，该处理函数使用[`r.Query`](requests.md#query-string-input)读取`q`查询参数，并以 JSON 形式返回匹配的帖子：

```go
// handlers/posts/index.go
package posts

import (
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
)

type PostSearch struct {
	Q string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	params, err := r.Query[PostSearch]()
	if err != nil {
		return web.Fail(err)
	}

	posts, err := search.Query[models.Post](params.Q).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
```

除了`Get`之外，您还可以只获取最佳匹配，限制结果数量，或者只获取匹配的主键而不加载模型：

```go
post, err := search.Query[models.Post]("carbonara").First(r)

posts, err := search.Query[models.Post]("carbonara").Limit(5).Get(r)

ids, err := search.Query[models.Post]("carbonara").Keys(r)
```

当没有匹配时，`First`返回`*db.NotFoundError`（响应`404`）。要对结果进行分页，请调用`Paginate`或`SimplePaginate`，如[分页](#pagination)中所述。

<a name="filtering-and-ordering"></a>
### 过滤和排序

搜索接受与模型查询相同的过滤条件。使用`WhereEq`、`WhereNe`、`WhereLt`、`WhereLe`、`WhereGt`和`WhereGe`将列与值进行比较，使用`WhereIn`或`WhereNotIn`与值的切片进行比较：

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	WhereNe("user_id", user.ID).
	WhereGe("created_at", time.Now().AddDate(0, 0, -30)).
	Limit(20).
	Get(r)
```

结果默认按相关性排序。要按其他字段排序，请使用 `OrderBy` 或 `OrderByDesc`。`Latest()` 和 `Oldest()` 默认按 `created_at` 排序，也可以指定其他列，如 `Latest("published_at")`。排序列需要标记 `search:"sortable"`。

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	Latest().
	Get(r)
```

外键是最常见的过滤器之一，例如将文档范围限定为多租户应用程序中的当前团队。标记外键`search:"filterable"`并在每次搜索时按其过滤：

```go
type Document struct {
	ID     int64  `json:"id"`
	TeamID int64  `json:"team_id" search:"filterable"`
	Title  string `json:"title" search:"text"`
}

documents, err := search.Query[models.Document](terms).
	WhereEq("team_id", team.ID).
	Paginate(r, r.Page(15))
```

如果搜索框旁有分类选项，可用 `WhereEqIf` 仅在读者选择分类后才筛选。第一个参数决定是否添加筛选条件，因此也可以按 `0` 或 `false` 等值筛选。

```go
type PostSearch struct {
	Q        string `json:"q"`
	Category string `json:"category"`
}

params, err := r.Query[PostSearch]()
if err != nil {
	return web.Fail(err)
}

posts, err := search.Query[models.Post](params.Q).
	WhereEq("published", true).
	WhereEqIf(params.Category != "", "category", params.Category).
	Paginate(r, r.Page(15))
```

如果多个子句依赖同一条件，可以向 `When` 传入回调。例如，已登录的作者勾选「只看我的文章」时，只搜索该作者的文章并按时间倒序排列。

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	When(onlyMine, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
		return q.WhereEq("user_id", user.ID).Latest()
	}).
	Get(r)
```

向每个过滤器传递一个字段类型的值，例如`team_id`为整数，`published`为`bool`，或`created_at`为`time.Time`。 Laravel 在传递值时将其发送到引擎，将`time.Time`转换为索引保存的 Unix 秒，因此在过滤之前解析从查询字符串中读取的日期或数字。

每个`Where`方法都添加了每场比赛都必须通过的条件。要匹配一个字段的多个值中的任何一个，例如两个类别中任一类别的帖子，请使用`WhereIn`：

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	WhereIn("category", []string{"go", "rust"}).
	Get(r)
```

搜索可能仅按主键或标记为`filterable`的字段进行过滤，并且仅按主键或标记为`sortable`的字段进行排序。

<a name="loading-relationships"></a>
### 加载关系

因为搜索返回普通模型，所以您可以用`With`预先加载它们的[模型关联](model-relationships.md)，就像模型查询一样：

```go
posts, err := search.Query[models.Post](terms).
	With("user").
	Paginate(r, r.Page(15))
```

要在每次搜索模型时立即加载关系，请在[`SearchIndexed`](#choosing-which-rows-are-searchable)内调用`With`。

<a name="pagination"></a>
### 分页

要对搜索结果进行分页，请调用`Paginate`或`SimplePaginate`。两者都返回[分页指南](pagination.md)中描述的相同的`*pagination.Paginator`和`*pagination.SimplePaginator`类型。他们的页面链接保留了请求的整个查询字符串，因此`/posts?q=carbonara&sort=new`的第 2 页链接到`/posts?q=carbonara&sort=new&page=2`：

```go
posts, err := search.Query[models.Post](terms).
	WhereEq("published", true).
	Paginate(r, r.Page(15))
```

`Paginate`对每个匹配行进行计数，以便显示总页数。如果您只需要上一个和下一个链接，请拨打`SimplePaginate`跳过计数。

<a name="engine-options"></a>
### 发动机选项

每个搜索服务都提供 Laravel 未封装的功能，例如 Meilisearch 用于计算每个字段值的匹配项的方面。使用`Options`传递服务自身的参数，将它们合并到传出请求中，并在需要服务的完整 JSON 响应作为`map[string]any`时调用`Raw`。 `database`引擎没有发送请求，因此使用`Options`或`Raw`进行搜索会返回错误。在此示例中，处理函数按作者对匹配的帖子进行计数：

```go
results, err := search.Query[models.Post](terms).
	Options(map[string]any{"facets": []string{"user_id"}}).
	Raw(r)
if err != nil {
	return web.Fail(err)
}

return web.JSON(results["facetDistribution"])
```

任何与 Laravel 发送的参数同名的选项都会替换 Laravel 的值。例如，传递Meilisearch的`filter`或Typesense的`filter_by`会替换Laravel生成的过滤器，传递诸如`per_page`之类的分页选项会覆盖`Limit`和`Paginate`。

传递本机过滤器选项也是您在不同字段中表达`OR`条件的方式。因为它替换了 Laravel 构建的每个过滤器（包括租户过滤器，如`team_id`），所以在表达式中包含所有必需的条件。例如，在Meilisearch上，`team_id`、`shared`、`owner_id`标记为`filterable`：

```go
filter := fmt.Sprintf(
	"team_id = %d AND (shared = true OR owner_id = %d)",
	team.ID,
	user.ID,
)

documents, err := search.Query[models.Document](terms).
	Options(map[string]any{"filter": filter}).
	Get(r)
```

<a name="semantic-search"></a>
## 语义搜索

文本搜索会找到包含读者文字的帖子，但读者经常用不同的文字描述他们想要的内容。有人输入“意大利面食谱”，希望您的帖子标题为“我如何制作carbonara”，即使它从未使用“意大利面”一词。

语义搜索按含义匹配帖子。嵌入模型将每篇文章的文本转换为嵌入，即将具有相似含义的文本靠近在一起的数字列表，并且每次搜索都会将读者的术语与存储的嵌入进行比较。

<a name="embedding-your-models"></a>
### 嵌入您的模型

要使模型可按含义搜索，请在其上定义`SearchEmbeddingDimensions`，返回嵌入模型生成的维度数，例如 OpenAI 的`text-embedding-3-small`为 1,536：

```go
// models/post.go
func (Post) SearchEmbeddingDimensions() int {
	return 1536
}
```

Laravel 如何存储这些向量取决于您的搜索引擎：

- **Meilisearch、Typesense 和 Turbopuffer**  将每个模型的嵌入与其其他字段一起直接存储在搜索索引中，因此您的数据库表不需要`embedding`列。添加`SearchEmbeddingDimensions`后，运行`search:index`（在Meilisearch和Typesense上）使索引包含向量字段，然后运行[`search:import`](#importing-and-flushing)嵌入现有行。
- **`database`**  将每个模型的嵌入存储在模型表上名为`embedding`的向量列中（在具有 pgvector 和 MariaDB 11.7+ 的 PostgreSQL 上受支持）。

<a name="storing-embeddings-in-your-database"></a>
#### 将嵌入存储在数据库中

如果您使用`database`引擎，请在迁移中添加具有相同维数的可为空的`embedding`向量列。您的模型结构不需要它的字段。在 PostgreSQL 上，如果需要，先调用`schema.EnsureVectorExtension`安装 pgvector：

```go
// database/migrations/2026_11_21_090000_add_embedding_to_posts_table.go
func addEmbeddingToPostsTable(ctx context.Context) error {
	if err := schema.EnsureVectorExtension(ctx); err != nil {
		return err
	}

	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Vector("embedding", 1536).Nullable()
	})
}
```

在 PostgreSQL 上，您可以链接`.Index()`（或调用`table.VectorIndex("embedding")`）来添加 HNSW 向量索引，以便在大型表上进行更快的语义搜索。了解更多请查看[架构生成器指南中有关向量列的部分](schema.md#vector-columns)：

```go
table.Vector("embedding", 1536).Nullable().Index()
```

<a name="registering-an-embedder"></a>
#### 注册嵌入器

Laravel 通过 [AI SDK](ai.md#embeddings) 自动生成嵌入向量，使用 `AI_EMBEDDINGS_PROVIDER` 配置的服务以及 `SearchEmbeddingDimensions` 返回的维度，自动处理文档与查询提示及缓存。无需在 `bootstrap/app.go` 额外配置。

如需指定其他服务或模型，请实现 `search.Embedder`，按输入文本顺序为每条文本返回一个 `db.Vector`，然后在 `bootstrap/app.go` 中注册为 `SearchEmbedder`。

```go
// services/embedder.go
package services

import (
	"context"

	"go.laravel.com/ai"
	"go.laravel.com/db"
)

type Embedder struct{}

func (Embedder) Embed(ctx context.Context, texts []string) ([]db.Vector, error) {
	res, err := ai.Embeddings(texts...).
		Provider("openai").
		Dimensions(1536).
		Run(ctx)
	if err != nil {
		return nil, err
	}

	return res.Embeddings, nil
}
```

```go
// bootstrap/app.go
return laravel.Options{
	SearchEmbedder: services.Embedder{},
	// ...
}
```

每次[同步](#keeping-the-index-in-sync)时，Laravel 都会为模型生成嵌入向量，每次调用最多处理 100 条记录。使用 `database` 引擎时，`model.Create` 或更新已标记字段后也会生成向量，并写入 `embedding` 列，且不会触发二次同步。要为已有数据生成向量，请运行 [`search:import`](#importing-and-flushing)。

<a name="customizing-the-embedded-text"></a>
#### 自定义嵌入文本

默认情况下，Laravel 嵌入所有标记为`text`、`prefix`或`fulltext`的非空文本字段，并用空行连接。未标记的列永远不会嵌入或发送到索引。

要自定义嵌入的文本（例如，当正文超出模型的标记限制时仅嵌入标题），请定义`SearchEmbeddingInput`。因为 Laravel 无法判断`SearchEmbeddingInput`读取哪些字段，所以定义它会在每次更新时同步，除非您还定义了[`SearchNeedsReindex`](#keeping-the-index-in-sync)：

```go
func (p Post) SearchEmbeddingInput() string {
	return p.Title
}
```

当要嵌入的文本为空时，Laravel 会跳过调用嵌入器并清除模型存储的嵌入。

<a name="searching-by-meaning"></a>
### 按含义搜索

调用`Semantic`根据帖子存储的嵌入与读者术语的嵌入的接近程度对帖子进行排名，最相似的排在第一位。 Laravel 在搜索运行时嵌入术语，并且与帖子的文本不直接匹配，因此“意大利面食谱”找到了 Carbonara 帖子：

```go
posts, err := search.Query[models.Post]("pasta recipes").
	Semantic().
	Limit(10).
	Get(r)
```

紧密度通过余弦相似度来衡量，其中 1 表示相同的含义，对于不相关的文本，值趋向于 0。在`database`引擎上，语义搜索默认保留相似度至少为`0.4`的帖子。 Meilisearch、Typesense 和 Turbopuffer 根据相似度对每个帖子进行排名，没有自己的界限。通过`MinSimilarity`自行设置截止点。 Turbopuffer 没有相似度截止，因此`MinSimilarity`返回错误：

```go
posts, err := search.Query[models.Post](q).
	Semantic().
	MinSimilarity(0.5).
	Paginate(r, r.Page(15))
```

在Meilisearch上，`MinSimilarity`是Meilisearch排名得分的阈值，而不是余弦相似度的阈值，并且具有不相关含义的帖子在那里得分约为0.5。

由于每个嵌入模型的余弦相似度分数分布不同，因此您可能需要通过测试一些示例查询并提高不相关结果开始处的阈值来针对您自己的数据调整`MinSimilarity`。

过滤器、`With`、`Limit`和所有终端方法的工作方式与文本搜索中的工作方式相同。由于相似性决定了顺序，因此在语义搜索中调用`OrderBy`、`OrderByDesc`、`Latest`或`Oldest`会返回命名冲突的错误。带有空术语的语义或混合搜索也会返回错误，因此当搜索框为空时，回退到文本搜索。

<a name="hybrid-search"></a>
### 混合搜索

语义搜索可能会错过包含确切关键字或产品代码的帖子，而文本搜索会错过以不同单词表达相同想法的帖子。调用`Hybrid`将两者结合起来，合并文本排名和语义排名，以便在这两个方面得分都很高的帖子首先出现：

```go
posts, err := search.Query[models.Post](q).
	Hybrid().
	Paginate(r, r.Page(15))
```

默认情况下，文本和语义排名具有相同的权重（`1`和`1`）。为了强调其中之一，请调用`Weights`，并在文本权重后面加上语义权重。这些数字是相对的：传递`1`和`2`给出的语义影响是文本匹配的两倍，这在读者很少猜测你的确切术语的帮助中心中效果很好：

```go
posts, err := search.Query[models.Post](q).
	Hybrid().
	Weights(1, 2).
	Paginate(r, r.Page(15))
```

`MinSimilarity`设置混合搜索语义半部分的最小相似度，因此与读者的文字及其含义均不匹配的帖子永远不会出现。

每个引擎都会以自己的方式合并两个排名，因此相同的搜索可能会对每个引擎的帖子进行不同的排序。

<a name="letting-the-engine-embed"></a>
### 让引擎嵌入

如果您不想从应用程序中调用嵌入提供程序，Meilisearch、Typesense 和 Turbopuffer 可以为您的文档和搜索词本身生成嵌入。你的模型只需要它的标准`search`标签，没有`SearchEmbeddingDimensions`方法，也没有注册`SearchEmbedder`：

```go
// models/post.go
package models

type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title" search:"text,weight=3"`
	Body  string `json:"body" search:"text"`
}
```

使用以下示例之一为所选引擎配置嵌入环境变量后，`Semantic()`和`Hybrid()`将自动工作。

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

对于Meilisearch自己运行的Hugging Face模型，将`MEILISEARCH_EMBEDDING_SOURCE`设置为`huggingFace`，或者设置为`openAi`，并在`MEILISEARCH_EMBEDDING_MODEL`中命名模型。 OpenAI模型还需要`MEILISEARCH_EMBEDDING_API_KEY`：

```ini
MEILISEARCH_EMBEDDING_SOURCE=huggingFace
MEILISEARCH_EMBEDDING_MODEL=BAAI/bge-small-en-v1.5
```

```ini
MEILISEARCH_EMBEDDING_SOURCE=openAi
MEILISEARCH_EMBEDDING_MODEL=text-embedding-3-small
MEILISEARCH_EMBEDDING_API_KEY=sk-your-key
```

由于Meilisearch将嵌入器配置存储在每个索引的设置中，因此运行`laravel search:index`（即使在还没有数据的新应用程序上）以在可搜索索引上注册嵌入器。 Meilisearch 嵌入每个模型标记文本字段的前 400 个字节，并用空行连接。

如果您稍后更改源、模型或标记文本字段（或取消设置`MEILISEARCH_EMBEDDING_SOURCE`），请再次运行`laravel search:index`以更新或删除嵌入器。

如果您想自己配置嵌入器（例如带有自定义`documentTemplate`的嵌入器，如[Meilisearch 的人工智能搜索指南](https://www.meilisearch.com/docs/capabilities/hybrid_search/getting_started)所述），请将`MEILISEARCH_EMBEDDER`设置为其名称，`search:index`保持其设置不变：

```ini
MEILISEARCH_EMBEDDER=posts
```

<a name="keeping-the-index-in-sync"></a>
## 保持索引同步

每当您的应用程序在可搜索模型上调用`model.Create`、`model.Update`、`model.Save`或`model.Delete`时，Laravel 都会在写入的[数据库事务](database.md#transactions)提交后同步该行。如果事务回滚，则不会同步任何内容。

Typesense 和 Turbopuffer 会在同步写入返回时立即反映出来。 Meilisearch 在后台应用异步写入，因此在`model.Create`或`model.Update`返回后，新的或更新的帖子可能需要一段时间才会出现在搜索结果中。

每次同步都会通过 [`SearchIndexed`](#choosing-which-rows-are-searchable) 重新读取记录。若仍能查到，Laravel 会将已标记的字段发送到索引。若已查不到，例如文章已撤回或删除，则从索引中移除该记录。

仅具有搜索标签的模型仅在标记字段发生更改时才会在更新时同步，因此在每个页面视图上调用`model.Increment(r, &post, "views", 1)`会跳过同步。定义`SearchIndexed`或`SearchEmbeddingInput`的模型会在每次更新时同步，因为对任何列的更新都可能会更改该行是否属于索引或其包含的内容。要命名触发同步的列，请定义`SearchNeedsReindex`：

```go
func (Post) SearchNeedsReindex(e model.Updated[Post]) bool {
	for _, column := range []string{"title", "body", "published"} {
		if _, ok := e.Changed(column); ok {
			return true
		}
	}

	return false
}
```

如果搜索引擎在同步期间失败，例如当搜索服务无法访问时，数据库写入仍然会成功，因为该行已保存，并且重试请求可能会保存它两次。 `model.Create`，另一个模型在`db.Transaction`内部或外部写入 return `nil`，Laravel 向应用程序的错误报告器报告同步错误。要在短暂中断期间自动重试，请启用[排队同步](#queueing-syncs)。服务恢复后，拨打`search.Sync`或运行[`search:import`](#importing-and-flushing)发送丢失的行。因为你直接调用`search.Sync`，它会向调用者返回同步错误。

`database`引擎直接查询您的表，并且没有单独的索引来同步，除了定义[`SearchEmbeddingDimensions`](#embedding-your-models)的模型的嵌入之外。

<a name="queueing-syncs"></a>
### 排队同步

默认情况下，Laravel 在写入模型的请求期间同步索引。在生产中，设置`SEARCH_QUEUE=true`，以便同步在您的[队列](queues.md)上运行，并且缓慢的搜索服务永远不会延迟网络请求：

```ini
SEARCH_QUEUE=true
```

排队同步携带模型的密钥，并在工作线程运行时重新读取该行，因此索引会收到最新保存的版本。当编辑器在几秒钟内多次自动保存帖子时，Laravel [去抖](queues.md#debounced-jobs)单行在运行之前会同步 5 秒（最多 1 分钟）。如果搜索服务暂时不可用，排队同步会重试最多 10 次，并延迟 1、5 和 30 秒，然后再移动到失败的任务表，并出现模型和键命名错误（例如`search: syncing models.Post 42: ...`）。

每个单行同步还会在默认的[缓存](cache.md)存储中获取该行的锁定，因此较旧、较慢的同步无法覆盖较新的同步。如果排队同步发现该行被锁定，它将释放回队列并在一秒钟后再次尝试，这算作 10 次尝试之一。由于去抖动和行锁都存在于缓存中，因此在生产中使用共享缓存存储，例如`database`或`redis`。

要调整去抖动窗口，请在`bootstrap/app.go`中的`laravel.Options`上设置[`Configure`回调](configuration.md#changing-laravels-configuration)中的`cfg.Search.DebounceFor`和`cfg.Search.MaxWait`：

```go
// bootstrap/app.go
return laravel.Options{
	Configure: func(cfg *config.Config, env *config.Env) {
		cfg.Search.DebounceFor = 10 * time.Second
		cfg.Search.MaxWait = 2 * time.Minute
	},
	// ...
}
```

<a name="writes-that-skip-model-events"></a>
### 跳过模型事件的写入

批量查询操作如`db.Table("posts").Update`或`Insert`不会调度[模型事件](models.md#events)，因此 Laravel 不会自动同步它们。运行批量写入后，将模型、模型切片或模型查询传递给`search.Sync`：

```go
_, err := db.Table("posts").
	WhereEq("user_id", user.ID).
	Update(r, db.Values{"published": false})
if err != nil {
	return web.Fail(err)
}

err = search.Sync(r, model.Query[models.Post]().WhereEq("user_id", user.ID))
```

`search.Sync`从您传递的模型、切片或查询中提取主键，通过[`SearchIndexed`](#choosing-which-rows-are-searchable)以 500 块为单位重新查询数据库，更新插入仍然匹配的行，并删除不再存在或不再匹配`SearchIndexed`的任何键。当`SEARCH_QUEUE=true`时，它每 500 行调度一个队列任务，而不进行去抖动。

查询仅查找仍然存在的行，因此批量删除后，传递给`search.Sync`的查询无法找到已删除的帖子来删除它们。在删除它们之前先阅读它们的密钥，然后传递仅包含这些密钥的`search.Sync`个帖子。每个同步在运行时都会再次读取其行，并删除行已消失的键：

```go
posts := model.Query[models.Post]().WhereEq("user_id", user.ID)

ids, err := posts.Pluck[int64](r, "id")
if err != nil {
	return web.Fail(err)
}

if _, err := posts.Delete(r); err != nil {
	return web.Fail(err)
}

deleted := make([]models.Post, len(ids))
for i, id := range ids {
	deleted[i] = models.Post{ID: id}
}

err = search.Sync(r, deleted)
```

<a name="pausing-syncing"></a>
### 暂停同步

当您需要写入多行而不单独同步每一行时，例如在随后导入整个表的数据填充器中，请传递用`search.Muted`包裹的上下文：

```go
muted := search.Muted(ctx)

for _, post := range posts {
	if err := model.Create(muted, &post); err != nil {
		return err
	}
}
```

由于`search.Muted`返回派生上下文而不修改`ctx`，因此任何后续使用`ctx`的写入都会继续正常同步。其他模型事件监听器继续接收写入事件，并且显式调用`search.Sync`仍然会同步静音上下文的行。要跳过每个事件监听器（包括同步），请使用`event.Muted`。

<a name="importing-and-flushing"></a>
### 导入与清空索引

当您使现有模型可搜索或更改其标签时，请使用模型名称（例如`Post`或`models.Post`）运行`search:import`，以 500 块为单位更新插入`SearchIndexed`返回的每一行，从而就地更新现有文档。当`SEARCH_QUEUE=true`时，Laravel 每 500 行排队一个任务。通过`--fresh`先清除索引（例如，删除不再匹配`SearchIndexed`的陈旧文档）：

```shell
laravel search:import Post
laravel search:import Post --fresh
```

要从模型索引中删除每个文档而不重新导入，请运行`search:flush`：

```shell
laravel search:flush Post
```

对于定义[`SearchEmbeddingDimensions`](#embedding-your-models)的模型，`search:import`还会为每行重新生成嵌入（包括在`database`引擎上，它填充`embedding`列）。在切换嵌入模型或更改模型嵌入的文本后运行它。由于 Laravel 以 100 行为批次调用嵌入提供程序，因此导入大表可能需要一段时间。

<a name="custom-engines"></a>
## 定制引擎

如果你想使用 Laravel 未自带的搜索服务，例如 Algolia，请实现`search.Engine`。引擎存储文档并使用匹配的键回答搜索。 Laravel 将每个查询转换为`search.Request`，验证过滤器并根据标签进行排序，并加载引擎返回的键的模型，因此引擎永远不会看到模型或数据库查询：

```go
type Engine interface {
	Upsert(
		ctx context.Context,
		index *search.Index,
		documents []search.Document,
	) error
	Delete(ctx context.Context, index *search.Index, keys []any) error
	Search(
		ctx context.Context,
		index *search.Index,
		request search.Request,
	) (search.Hits, error)
	Flush(ctx context.Context, index *search.Index) error
	SyncIndex(ctx context.Context, index *search.Index) error
	DeleteIndex(ctx context.Context, name string) (bool, error)
}
```

`search.Index`描述了模型的标记字段，以便您的引擎可以从中导出其设置。 `SyncIndex`在索引丢失时创建索引并发送这些设置，`search:index`为每个可搜索模型调用它。在`bootstrap/app.go`的`Register`选项中按名称注册您的引擎，然后用`SEARCH_ENGINE=algolia`选择它：

```go
// bootstrap/app.go
return laravel.Options{
	// ...

	Register: func(app *laravel.Registrar) error {
		app.SearchEngine("algolia", algolia.New())

		return nil
	},
}
```

[包](packages.md#what-a-package-can-add)在其`Register`方法内以与`app.SearchEngine`相同的方式注册搜索引擎。在`bootstrap/app.go`中注册的引擎会覆盖同名包的引擎。

<a name="testing"></a>
## 测试

我们建议在`database`引擎上运行测试。它会搜索您的测试数据库，因此测试可以创建帖子并搜索它们，而无需搜索服务。新申请在`tests/tests.go`中设置`SEARCH_ENGINE`至`database`：

```go
// tests/tests.go
laraveltest.Env(map[string]string{
	// ...
	"SEARCH_ENGINE": "database",
	// ...
}),
```

在此示例中，测试创建两个帖子并搜索已发布的帖子：

```go
// tests/feature/search_test.go
package feature_test

import (
	"testing"

	"go.laravel.com/search"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSearchesFindOnlyPublishedPosts(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) {
		p.Title, p.Published = "Carbonara at home", true
	})
	client.Create(factories.Post, func(p *models.Post) {
		p.Title, p.Published = "Draft about carbonara", false
	})

	posts, err := search.Query[models.Post]("carbonara").
		WhereEq("published", true).
		Get(client.Context())
	if err != nil || len(posts) != 1 || posts[0].Title != "Carbonara at home" {
		t.Errorf("found %v, %v, want only the published post", posts, err)
	}
}
```

如果你的大部分测试不关心搜索，你可以在`tests/tests.go`中将`SEARCH_ENGINE`设置为`discard`。 `discard`引擎不会保留任何内容，也不会发现任何内容，Laravel 不会在其上嵌入任何内容，因此创建定义[`SearchEmbeddingDimensions`](#embedding-your-models)的模型不会调用您的嵌入器。搜索测试然后用`laraveltest.Env(map[string]string{"SEARCH_ENGINE": "database"})`再次设置`database`引擎。

<a name="testing-against-a-dedicated-engine"></a>
#### 针对专用引擎进行测试

引擎特定的行为，例如 Typesense 的拼写错误容忍度，仅在真实服务中显示（参见[引擎特定的行为](#engine-specific-behavior)）。将这些测试保存在带有构建标记（例如`integration`）的文件中，用`laraveltest.Env`覆盖`SEARCH_ENGINE`，并设置专用的`SEARCH_PREFIX`（例如`test_blog_`），因此刷新或删除测试索引永远不会影响您的开发索引：

```go
//go:build integration

// tests/feature/search_integration_test.go
package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/search"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTypesenseToleratesTypos(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SEARCH_ENGINE": "typesense",
		"SEARCH_PREFIX": "test_blog_",
	}))

	client.Command("search:flush Post").AssertSuccessful()
	client.Command("search:index Post").AssertSuccessful()

	// Defer deletion so it runs before the test context ends...
	defer client.Command("search:delete-index Post")

	client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Carbonara at home"
	})

	posts, err := search.Query[models.Post]("carbonra").Get(client.Context())
	if err != nil || len(posts) != 1 {
		t.Errorf("found %v, %v, want the carbonara post", posts, err)
	}
}
```

运行标记为`integration`和`-tags`的测试。简单的`go test ./...`会省略带有构建标签的文件，因此您的日常测试运行不需要搜索服务：

```shell
go test -tags integration ./...
```

语义搜索调用您的`SearchEmbedder`来嵌入读者的术语，因此也将语义搜索放入集成组中。

> [!NOTE]
> 在 MySQL 和 MariaDB 上，全文检索看不到尚未提交的事务所写入的行，而使用数据库刷新机制的测试不会提交事务。测试这两种数据库的`fulltext`搜索时，请使用[`laraveltest.SeedOnce`](testing.md#seeding-the-database)执行数据填充，让用于测试的记录实际提交。
