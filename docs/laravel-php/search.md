# 搜索

- [简介](#introduction)
    - [全文搜索](#introduction-full-text-search)
    - [语义/矢量搜索](#introduction-semantic-vector-search)
    - [重新排名](#introduction-reranking)
    - [Scout 搜索引擎](#introduction-scout-search-engines)
- [全文搜索](#full-text-search)
    - [添加全文索引](#adding-full-text-indexes)
    - [运行全文查询](#running-full-text-queries)
- [语义/矢量搜索](#semantic-vector-search)
    - [生成嵌入](#generating-embeddings)
    - [存储和索引向量](#storing-and-indexing-vectors)
    - [按相似度查询](#querying-by-similarity)
- [重新排名结果](#reranking-results)
- [Laravel Scout](#laravel-scout)
    - [数据库引擎](#database-engine)
    - [第三方引擎](#third-party-engines)
- [组合技术](#combining-techniques)

<a name="introduction"></a>
## 简介

几乎每个应用程序都需要搜索。无论您的用户是在知识库中搜索相关文章、探索产品目录，还是针对文档语料库提出自然语言问题，Laravel都提供内置工具来处理这些场景，而且您通常不需要任何外部服务即可实现这些目的。

大多数应用程序会发现Laravel提供的内置数据库驱动的选项已经足够了——只有当您需要大规模的分面过滤或地理搜索等功能时，才需要外部搜索服务。

<a name="introduction-full-text-search"></a>
#### 全文搜索

当您需要关键字相关性排名时（数据库根据结果与搜索词的匹配程度对结果进行评分和排序），Laravel的`whereFullText`查询构建器方法利用 MariaDB、MySQL 和 PostgreSQL 上的本机全文索引。全文搜索了解单词边界和词干，因此搜索“running”可以匹配包含“run”的记录。不需要外部服务。

<a name="introduction-semantic-vector-search"></a>
#### 语义/矢量搜索

对于通过*含义*而不是精确关键字匹配结果的人工智能驱动的语义搜索，`whereVectorSimilarTo`查询构建器方法使用存储在具有`pgvector`扩展名的PostgreSQL或MariaDB中的向量嵌入。例如，搜索“纳帕谷最佳酒庄”可能会出现一篇标题为“值得参观的顶级葡萄园”的文章 - 即使这些词不重叠。矢量搜索需要具有`pgvector`扩展名的 PostgreSQL 或 MariaDB 11.7 或更高版本，以及[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)。

<a name="introduction-reranking"></a>
#### 重新排名

Laravel的[人工智能软件开发工具包](/docs/{{version}}/ai-sdk)提供重新排序功能，使用人工智能模型根据与查询的语义相关性对任何结果集进行重新排序。重新排名作为快速初始检索步骤（如全文搜索）之后的第二阶段尤其强大，可为您提供速度和语义准确性。

<a name="introduction-scout-search-engines"></a>
#### Laravel Scout 搜索

对于需要`Searchable`trait自动保持搜索索引与Eloquent模型同步的应用程序，[Laravel Scout](/docs/{{version}}/scout)提供内置数据库引擎和第三方服务驱动程序，例如Algolia、Meilisearch、Typesense和Turbopuffer。

<a name="full-text-search"></a>
## 全文搜索

虽然`LIKE`查询对于简单的子字符串匹配很有效，但它们不理解语言。 `LIKE`搜索“running”将找不到包含“run”的记录，并且结果不会按相关性进行排名 - 它们只是按照数据库找到它们的顺序返回。全文搜索通过使用理解单词边界、词干和相关性评分的专用索引来解决这两个问题，从而允许数据库首先返回最相关的结果。

MariaDB、MySQL 和 PostgreSQL 内置快速全文搜索 — 无需外部搜索服务。您只需为要搜索的列添加全文索引，然后使用`whereFullText`查询构建器方法对其进行搜索即可。

> [!WARNING]
> 目前 MariaDB、MySQL 和 PostgreSQL 支持全文搜索。

<a name="adding-full-text-indexes"></a>
### 添加全文索引

要使用全文搜索，请首先向要搜索的列添加全文索引。您可以将索引添加到单个列，或传递列数组来创建同时搜索多个字段的复合索引：

```php
Schema::create('articles', function (Blueprint $table) {
    $table->id();
    $table->string('title');
    $table->text('body');
    $table->timestamps();

    $table->fullText(['title', 'body']);
});
```

在 PostgreSQL 上，您可以为索引指定语言配置，该配置控制单词的词干提取方式：

```php
$table->fullText('body')->language('english');
```

有关创建索引的更多信息，请参阅[迁移文档](/docs/{{version}}/migrations#available-index-types)。

<a name="running-full-text-queries"></a>
### 运行全文查询

索引到位后，使用`whereFullText`查询构建器方法对其进行搜索。 Laravel将为您的数据库驱动程序生成适当的 SQL - 例如，`MATCH(...) AGAINST(...)`在 MariaDB 和 MySQL 上，以及`to_tsvector(...) @@ plainto_tsquery(...)`在 PostgreSQL 上：

```php
$articles = Article::whereFullText('body', 'web developer')->get();
```

使用 MariaDB 和 MySQL 时，结果会自动按相关性分数排序。在 PostgreSQL 上，`whereFullText`过滤匹配记录，但不会按相关性对它们进行排序 - 如果您需要在 PostgreSQL 上自动进行相关性排序，请考虑使用[Scout的数据库引擎](#database-engine)，它会为您处理这个问题。

如果您创建了跨多个列的复合全文索引，您可以通过将相同的列数组传递给`whereFullText`来搜索所有这些索引：

```php
$articles = Article::whereFullText(
    ['title', 'body'], 'web developer'
)->get();
```

`orWhereFullText`方法可用于添加全文检索子句作为“或”条件。欲了解完整详情，请参阅[查询生成器文档](/docs/{{version}}/queries#full-text-where-clauses)。

<a name="semantic-vector-search"></a>
## 语义/矢量搜索

全文搜索依赖于匹配的关键字——查询中的单词必须（以某种形式）出现在数据中。语义搜索采用了一种根本不同的方法：它使用人工智能生成的向量嵌入将文本的“含义”表示为数字数组，然后查找含义与查询最相似的结果。例如，搜索“纳帕谷最佳酒庄”可能会出现一篇标题为“值得参观的顶级葡萄园”的文章——即使这些词根本不重叠。

矢量搜索的基本工作流程是：为每段内容生成嵌入（数字数组）并将其与数据一起存储，然后在搜索时为用户的查询生成嵌入并查找向量空间中与其最接近的存储嵌入。

> [!NOTE]
> 矢量搜索需要[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)，PostgreSQL（需要`pgvector`扩展）、MariaDB 11.7 或更高版本以及 MongoDB（需要[Laravel MongoDB包](https://laravel.com/docs/13.x/mongodb)）支持。 [Laravel Cloud](https://laravel.com/cloud)上的所有 Postgres 数据库都已安装`pgvector`。

<a name="generating-embeddings"></a>
### 生成嵌入

嵌入是一个高维数值数组（通常是数百或数千个数字），表示一段文本的语义。您可以使用Laravel的`Stringable`类上可用的`toEmbeddings`方法为字符串生成嵌入：

```php
use Illuminate\Support\Str;

$embedding = Str::of('Napa Valley has great wine.')->toEmbeddings();
```

要一次为多个输入生成嵌入（这比一次生成一个输入更有效，因为它只需要对嵌入提供程序进行一次 API 调用），请使用`Embeddings`类：

```php
use Laravel\Ai\Embeddings;

$response = Embeddings::for([
    'Napa Valley has great wine.',
    'Laravel is a PHP framework.',
])->generate();

$response->embeddings; // [[0.123, 0.456, ...], [0.789, 0.012, ...]]
```

有关配置嵌入提供程序、自定义维度和缓存的更多详细信息，请参阅[人工智能SDK文档](/docs/{{version}}/ai-sdk#embeddings)。

<a name="storing-and-indexing-vectors"></a>
### 存储和索引向量

要存储向量嵌入，请在迁移中定义`vector`列，指定与嵌入提供程序的输出匹配的维度数（例如，OpenAI 的`text-embedding-3-small`模型为 1536）。您还应该在该列上调用`index`来创建 HNSW（Hierarchical Navigable Small World）索引，这可以显着加快大型数据集上的相似性搜索速度：

```php
Schema::ensureVectorExtensionExists();

Schema::create('documents', function (Blueprint $table) {
    $table->id();
    $table->string('title');
    $table->text('content');
    $table->vector('embedding', dimensions: 1536)->index();
    $table->timestamps();
});
```

`Schema::ensureVectorExtensionExists`方法确保在创建表之前在 PostgreSQL 数据库上启用`pgvector`扩展。

在你的Eloquent模型上，使用`AsVector`强制转换，以便Laravel自动处理PHP数组和数据库矢量格式之间的转换：

```php
use Illuminate\Database\Eloquent\Casts\AsVector;

protected function casts(): array
{
    return [
        'embedding' => AsVector::class,
    ];
}
```

有关向量列和索引的更多详细信息，请参阅[迁移文档](/docs/{{version}}/migrations#available-column-types)。

<a name="querying-by-similarity"></a>
### 按相似度查询

存储内容的嵌入后，您可以使用`whereVectorSimilarTo`方法搜索类似记录。该方法使用余弦相似度将给定的嵌入与存储的向量进行比较，过滤掉低于`minSimilarity`阈值的结果，并自动按相关性对结果进行排序 - 首先是最相似的记录。阈值应为`0.0`和`1.0`之间的值，其中`1.0`表示向量相同：

```php
$documents = Document::query()
    ->whereVectorSimilarTo('embedding', $queryEmbedding, minSimilarity: 0.4)
    ->limit(10)
    ->get();
```

为方便起见，当给出纯字符串而不是嵌入数组时，Laravel将使用您配置的嵌入提供程序自动为您生成嵌入。这意味着您可以直接传递用户的搜索查询，而无需先手动将其转换为嵌入：

```php
$documents = Document::query()
    ->whereVectorSimilarTo('embedding', 'best wineries in Napa Valley')
    ->limit(10)
    ->get();
```

对于矢量查询的较低级别控制，还可以使用`whereVectorDistanceLessThan`、`selectVectorDistance`和`orderByVectorDistance`方法。这些方法使您可以直接使用距离值而不是相似度分数，选择计算的距离作为结果中的列，或手动控制排序。完整详情请参阅[查询生成器文档](/docs/{{version}}/queries#vector-similarity-clauses)和[人工智能SDK文档](/docs/{{version}}/ai-sdk#querying-embeddings)。

<a name="reranking-results"></a>
## 重新排名结果

重新排序是一种人工智能模型根据每个结果与给定查询在语义上的相关程度对一组结果进行重新排序的技术。与需要预先计算和存储嵌入的矢量搜索不同，重新排名适用于任何文本集合 - 它将原始内容和查询作为输入，并返回按相关性排序的项目。

重新排序作为快速初始检索步骤之后的第二阶段尤其强大。例如，您可以使用全文搜索快速将数千条记录缩小到前 50 条候选记录，然后使用重新排名将最相关的结果放在顶部。这种“检索然后重新排序”模式为您提供了速度和语义准确性。

您可以使用`Reranking`类对字符串数组进行重新排序：

```php
use Laravel\Ai\Reranking;

$response = Reranking::of([
    'Django is a Python web framework.',
    'Laravel is a PHP web application framework.',
    'React is a JavaScript library for building user interfaces.',
])->rerank('PHP frameworks');

$response->first()->document; // "Laravel is a PHP web application framework."
```

Laravel集合还有一个`rerank`宏，它接受字段名称（或闭包）和查询，从而可以轻松地对Eloquent结果进行重新排名：

```php
$articles = Article::all()
    ->rerank('body', 'Laravel tutorials');
```

有关配置重新排名提供商和可用选项的完整详细信息，请参阅[人工智能SDK文档](/docs/{{version}}/ai-sdk#reranking)。

<a name="laravel-scout"></a>
## Laravel Scout

上述搜索技术都是您在代码中直接调用的查询构建器方法。 [Laravel Scout](/docs/{{version}}/scout)采用不同的方法：它提供了`Searchable`trait，您可以将其添加到Eloquent模型中，并且Scout在创建、更新和删除记录时自动保持搜索索引同步。当您希望模型始终可搜索而无需手动管理索引更新时，这尤其方便。

<a name="database-engine"></a>
### 数据库引擎

Scout的内置数据库引擎对您现有的数据库执行全文和`LIKE`搜索——无需外部服务或额外的基础设施。只需将`Searchable`trait添加到您的模型中，并定义一个`toSearchableArray`方法来返回您想要搜索的列。

您可以使用PHP属性来控制每列的搜索策略。 `SearchUsingFullText`将使用数据库的全文索引，`SearchUsingPrefix`将仅从字符串的开头（`example%`）进行匹配，任何没有属性的列都使用默认的`LIKE`策略，两侧带有通配符（`%example%`）：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Attributes\SearchUsingFullText;
use Laravel\Scout\Attributes\SearchUsingPrefix;
use Laravel\Scout\Searchable;

class Article extends Model
{
    use Searchable;

    #[SearchUsingPrefix(['id'])]
    #[SearchUsingFullText(['title', 'body'])]
    public function toSearchableArray(): array
    {
        return [
            'id' => $this->id,
            'title' => $this->title,
            'body' => $this->body,
        ];
    }
}
```

> [!WARNING]
> 在指定某列使用全文查询约束之前，请确保该列已被赋值[全文索引](/docs/{{version}}/migrations#available-index-types)。

添加trait后，您可以使用Scout的`search`方法搜索您的模型。 Scout的数据库引擎会自动按相关性对结果进行排序，即使在 PostgreSQL 上也是如此：

```php
$articles = Article::search('Laravel')->get();
```

当您的搜索需求中等并且希望在不部署外部服务的情况下享受Scout自动索引同步的便利时，数据库引擎是一个不错的选择。它可以很好地处理最常见的搜索用例，包括过滤、分页和软删除记录处理。欲了解完整详情，请参阅[Scout 文档](/docs/{{version}}/scout#database-engine)。

在 PostgreSQL 上，Scout还支持[加权全文搜索和拼写错误容忍度](/docs/{{version}}/scout#postgresql-full-text-search)，使用存储的`tsvector`列和`pg_trgm`扩展。

<a name="third-party-engines"></a>
### 第三方引擎

Scout还支持[阿尔戈利亚](https://www.algolia.com/)、[Meilisearch](https://www.meilisearch.com)、[Typesense](https://typesense.org)等第三方搜索引擎。这些专用搜索服务提供高级功能，例如拼写错误容忍、分面过滤、地理搜索和自定义排名规则，这些功能在大规模或当您需要高度完善的即输入即搜索体验时变得非常重要。

由于Scout在其所有驱动程序中提供了统一的 API，因此以后从数据库引擎切换到第三方引擎只需要最少的代码更改。仅当您的应用程序的需求超出数据库所能提供的范围时，您才可以从数据库引擎开始并迁移到第三方服务。

有关配置第三方引擎的完整详细信息，请参阅[Scout 文档](/docs/{{version}}/scout)。

> [!NOTE]
> 许多应用程序永远不需要外部搜索引擎。本页描述的内置技术涵盖了绝大多数用例。

<a name="combining-techniques"></a>
## 组合技术

本页描述的搜索技术并不相互排斥——将它们组合起来通常会产生最佳结果。以下是两种常见模式，演示了这些工具如何协同工作。

**全文检索+重新排序**

使用全文搜索快速将大型数据集缩小到候选集，然后应用重新排名以按语义相关性对这些候选集进行排序。这为您提供了数据库本机全文搜索的速度和人工智能驱动的相关性评分的准确性：

```php
$articles = Article::query()
    ->whereFullText('body', $request->input('query'))
    ->limit(50)
    ->get()
    ->rerank('body', $request->input('query'), limit: 10);
```

**矢量搜索+传统过滤器**

将向量相似度与标准`where`子句相结合，将语义搜索范围限定到记录子集。当您想要基于含义的搜索但需要按所有权、类别或任何其他属性限制结果时，这非常有用：

```php
$documents = Document::query()
    ->where('team_id', $user->team_id)
    ->whereVectorSimilarTo('embedding', $request->input('query'))
    ->limit(10)
    ->get();
```
