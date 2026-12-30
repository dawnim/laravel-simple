# Scout

- [简介](#introduction)
- [安装](#installation)
    - [排队](#queueing)
- [驱动程序先决条件](#driver-prerequisites)
    - [阿尔戈利亚](#algolia)
    - [Meilisearch](#meilisearch)
    - [Typesense](#typesense)
    - [Turbopuffer](#turbopuffer)
- [配置](#configuration)
    - [配置可搜索数据](#configuring-searchable-data)
- [数据库/收集引擎](#database-and-collection-engines)
    - [数据库引擎](#database-engine)
    - [采集引擎](#collection-engine)
- [第三方引擎配置](#third-party-engine-configuration)
    - [配置模型索引](#configuring-model-indexes)
    - [阿尔戈利亚](#algolia-configuration)
    - [Meilisearch](#meilisearch-configuration)
    - [Typesense](#typesense-configuration)
    - [Turbopuffer](#turbopuffer-configuration)
- [第三方引擎索引](#indexing)
    - [批量导入](#batch-import)
    - [添加记录](#adding-records)
    - [更新记录](#updating-records)
    - [删除记录](#removing-records)
    - [暂停索引](#pausing-indexing)
    - [有条件可搜索模型实例](#conditionally-searchable-model-instances)
- [搜索中](#searching)
    - [Where 子句](#where-clauses)
    - [语义搜索](#semantic-search)
    - [分页](#pagination)
    - [软删除](#soft-deleting)
    - [自定义引擎搜索](#customizing-engine-searches)
- [定制引擎](#custom-engines)

<a name="introduction"></a>
## 简介

[Laravel Scout](https://github.com/laravel/scout)提供了一个简单的、基于驱动程序的解决方案，用于将全文搜索添加到您的[Eloquent款](/docs/{{version}}/eloquent)中。使用模型观察者，Scout将自动使您的搜索索引与您的Eloquent记录保持同步。

Scout附带内置`database`引擎，该引擎使用 MySQL / PostgreSQL 全文索引和`LIKE`子句来搜索现有数据库 - 无需外部服务。对于大多数应用程序，这就是您所需要的。有关Laravel中可用的所有搜索选项的概述，请参阅[搜索文档](/docs/{{version}}/search)。

当您需要诸如拼写错误容忍、分面过滤、矢量搜索或大规模地理搜索等功能时，Scout还包括[阿尔戈利亚](https://www.algolia.com/)、[Meilisearch](https://www.meilisearch.com)、[Typesense](https://typesense.org)和[Turbopuffer](https://turbopuffer.com)的驱动程序。还有一个“集合”驱动程序可供本地开发，您也可以随意编写[定制引擎](#custom-engines)。

<a name="installation"></a>
## 安装

首先，通过Composer包管理器安装Scout：

```shell
composer require laravel/scout
```

安装Scout后，需要使用`vendor:publish` Artisan命令发布Scout配置文件。该命令会将`scout.php`配置文件发布到您应用程序的`config`目录：

```shell
php artisan vendor:publish --provider="Laravel\Scout\ScoutServiceProvider"
```

最后，将`Laravel\Scout\Searchable`trait添加到您想要可搜索的模型中。此trait将注册一个模型观察者，该观察者将自动使模型与您的搜索驱动程序保持同步：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Searchable;

class Post extends Model
{
    use Searchable;
}
```

<a name="queueing"></a>
### 排队

当使用的引擎不是`database`或`collection`引擎时，您应该在使用库之前强烈考虑配置[队列驱动程序](/docs/{{version}}/queues)。运行队列工作程序将允许Scout对将模型信息同步到搜索索引的所有操作进行排队，从而为应用程序的 Web 界面提供更好的响应时间。

配置完队列驱动后，将`config/scout.php`配置文件中的`queue`选项的值设置为`true`：

```php
'queue' => true,
```

即使当`queue`选项设置为`false`时，重要的是要记住一些Scout驱动程序（如 Algolia 和Meilisearch）始终异步索引记录。换句话说，即使索引操作已在您的Laravel应用程序中完成，搜索引擎本身可能不会立即反映新的和更新的记录。

要指定Scout任务使用的连接和队列，您可以将`queue`配置选项定义为数组：

```php
'queue' => [
    'connection' => 'redis',
    'queue' => 'scout'
],
```

当然，如果您自定义Scout任务使用的连接和队列，则应该运行队列工作程序来处理该连接和队列上的任务：

```shell
php artisan queue:work redis --queue=scout
```

<a name="unique-jobs"></a>
#### 独特的工作

在写入量大的应用程序中，您可能希望防止Scout为相同模型记录排队重复任务。您可以通过注册`MakeSearchableUniquely`和`RemoveFromSearchUniquely`工作类别来选择独特的索引工作，通常是在服务提供商的`boot`方法中：

```php
use Laravel\Scout\Jobs\MakeSearchableUniquely;
use Laravel\Scout\Jobs\RemoveFromSearchUniquely;
use Laravel\Scout\Scout;

Scout::makeSearchableUsing(MakeSearchableUniquely::class);
Scout::removeFromSearchUsing(RemoveFromSearchUniquely::class);
```

这些任务使用Laravel的[独特的工作锁定](/docs/{{version}}/queues#unique-jobs)来避免在匹配任务已排队时为相同的可搜索模型记录调度重复的排队索引操作。

<a name="driver-prerequisites"></a>
## 驱动程序先决条件

<a name="algolia"></a>
### 阿尔戈利亚

使用 Algolia 驱动程序时，您应该在`config/scout.php`配置文件中配置您的 Algolia `id`和`secret`凭证。配置完您的凭据后，您还需要通过Composer包管理器安装 AlgoliaPHPSDK：

```shell
composer require algolia/algoliasearch-client-php
```

<a name="meilisearch"></a>
### Meilisearch

[Meilisearch](https://www.meilisearch.com)是一个快速、开源的搜索引擎，支持全文、语义和混合搜索。如果您不确定如何在本地机器上安装Meilisearch，您可以使用[Laravel Sail](/docs/{{version}}/sail#meilisearch)、Laravel官方支持的Docker开发环境。制作时可以[自托管](https://www.meilisearch.com/docs/learn/self_hosted/getting_started_with_self_hosted_meilisearch) Meilisearch或用[Meilisearch 云](https://www.meilisearch.com/cloud)。

使用Meilisearch驱动时，需要通过Composer包管理器安装Meilisearch PHPSDK：

```shell
composer require meilisearch/meilisearch-php http-interop/http-factory-guzzle
```

然后，在应用程序的`.env`文件中设置`SCOUT_DRIVER`环境变量以及Meilisearch `host`和`key`凭据：

```ini
SCOUT_DRIVER=meilisearch
MEILISEARCH_HOST=http://127.0.0.1:7700
MEILISEARCH_KEY=masterKey
```

有关Meilisearch的更多信息，请参阅[Meilisearch 文档](https://www.meilisearch.com/docs/getting_started/overview)。

<a name="typesense"></a>
### Typesense

[Typesense](https://typesense.org)是一个快如闪电的开源搜索引擎，支持关键词搜索、语义搜索、地理搜索和矢量搜索。

您可以[自托管](https://typesense.org/docs/guide/install-typesense.html#option-2-local-machine-self-hosting) Typesense或使用[Typesense 云](https://cloud.typesense.org)。

要开始使用Typesense和Scout，请通过Composer包管理器安装Typesense PHPSDK：

```shell
composer require typesense/typesense-php
```

然后，在应用程序的 .env 文件中设置`SCOUT_DRIVER`环境变量以及Typesense主机和 API 密钥凭据：

```ini
SCOUT_DRIVER=typesense
TYPESENSE_API_KEY=masterKey
TYPESENSE_HOST=localhost
```

如果您使用[Laravel Sail](/docs/{{version}}/sail)，则可能需要调整`TYPESENSE_HOST`环境变量以匹配 Docker 容器名称。您还可以选择指定安装的端口、路径和协议：

```ini
TYPESENSE_PORT=8108
TYPESENSE_PATH=
TYPESENSE_PROTOCOL=http
```

您的Typesense集合的其他设置和架构定义可以在您的应用程序的`config/scout.php`配置文件中找到。有关Typesense的更多信息，请参阅[Typesense 文档](https://typesense.org/docs/guide/#quick-start)。

<a name="turbopuffer"></a>
### Turbopuffer

[Turbopuffer](https://turbopuffer.com)是一个支持全文、语义、混合搜索的搜索引擎。要使用Turbopuffer驱动程序，请设置`SCOUT_DRIVER`环境变量并提供您的TurbopufferAPI密钥：

```ini
SCOUT_DRIVER=turbopuffer
TURBOPUFFER_API_KEY=tpuf_...
TURBOPUFFER_REGION=gcp-us-central1
```

`TURBOPUFFER_REGION`环境变量是可选的，默认为`gcp-us-central1`。

<a name="configuration"></a>
## 配置

<a name="configuring-searchable-data"></a>
### 配置可搜索数据

默认情况下，给定模型的整个`toArray`形式将保留到其搜索索引中。如果你想自定义同步到搜索索引的数据，你可以重写模型上的`toSearchableArray`方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Searchable;

class Post extends Model
{
    use Searchable;

    /**
     * Get the indexable data array for the model.
     *
     * @return array<string, mixed>
     */
    public function toSearchableArray(): array
    {
        $array = $this->toArray();

        // Customize the data array...

        return $array;
    }
}
```

<a name="configuring-search-engines-per-model"></a>
#### 配置模型引擎

搜索时，Scout通常会使用应用程序的`scout`配置文件中指定的默认搜索引擎。但是，可以通过覆盖模型上的`searchableUsing`方法来更改特定模型的搜索引擎：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Engines\Engine;
use Laravel\Scout\Scout;
use Laravel\Scout\Searchable;

class User extends Model
{
    use Searchable;

    /**
     * Get the engine used to index the model.
     */
    public function searchableUsing(): Engine
    {
        return Scout::engine('meilisearch');
    }
}
```

<a name="database-and-collection-engines"></a>
## 数据库/收集引擎

<a name="database-engine"></a>
### 数据库引擎

> [!WARNING]
> 该数据库引擎当前支持 MySQL 和 PostgreSQL，两者都提供对快速全文列索引的支持。

`database`引擎使用MySQL / PostgreSQL全文索引和`LIKE`子句直接搜索您现有的数据库。对于许多应用程序来说，这是添加搜索的最简单、最实用的方法——无需外部服务或额外的基础设施。

要使用数据库引擎，请将`SCOUT_DRIVER`环境变量设置为`database`：

```ini
SCOUT_DRIVER=database
```

配置完成后，您可以针对您的模型[定义您的可搜索数据](#configuring-searchable-data)并启动[执行搜索查询](#searching)。与第三方引擎不同，数据库引擎不需要单独的索引步骤 - 它直接搜索数据库表。

<a name="database-semantic-and-hybrid-search"></a>
#### 语义和混合搜索

使用具有`pgvector`扩展名的 PostgreSQL 时，数据库引擎支持语义和混合搜索。首先，将可为空的向量列和全文索引添加到模型的表中。向量列必须可为空，因为Scout在模型持久化后存储嵌入：

```php
Schema::ensureVectorExtensionExists();

Schema::table('articles', function (Blueprint $table) {
    // ...

    $table->vector('embedding', dimensions: 1536)->nullable();
    $table->vectorIndex('embedding');
    $table->fullText(['title', 'body']);
});
```

接下来，在模型上定义一个`toSearchableEmbedding`方法。该方法可以返回Scout应该嵌入的源文本或预先计算的嵌入数组。 Scout默认将嵌入存储在`embedding`列中；要使用另一列，请在模型上定义`searchableEmbeddingColumn`方法。

#### 自定义数据库搜索策略

默认情况下，数据库引擎将对您拥有[配置为可搜索](#configuring-searchable-data)的每个模型属性执行`LIKE`查询。但是，您可以为特定列分配更有效的搜索策略。 `SearchUsingFullText`属性将使用数据库的该列的全文索引，而`SearchUsingPrefix`将仅匹配字符串的开头（`example%`），而不是在整个字符串（`%example%`）中搜索。

要定义此行为，请将PHP属性分配给模型的`toSearchableArray`方法。任何没有属性的列将继续使用默认的`LIKE`策略：

```php
use Laravel\Scout\Attributes\SearchUsingFullText;
use Laravel\Scout\Attributes\SearchUsingPrefix;

/**
 * Get the indexable data array for the model.
 *
 * @return array<string, mixed>
 */
#[SearchUsingPrefix(['id', 'email'])]
#[SearchUsingFullText(['bio'])]
public function toSearchableArray(): array
{
    return [
        'id' => $this->id,
        'name' => $this->name,
        'email' => $this->email,
        'bio' => $this->bio,
    ];
}
```

> [!WARNING]
> 在指定某列应使用全文查询约束之前，请确保该列已被分配[全文索引](/docs/{{version}}/migrations#available-index-types)。

<a name="postgresql-full-text-search"></a>
#### PostgreSQL 全文搜索

使用 PostgreSQL 时，Scout可以搜索存储的`tsvector`列，进行索引、加权全文搜索。首先，在迁移中使用`searchable`方法添加生成的`search_vector`列及其 GIN 索引：

```php
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

Schema::table('posts', function (Blueprint $table) {
    $table->searchable(['title' => 'A', 'body' => 'D']);
});
```

列权重范围从`A`（最高）到`D`（最低）。您还可以传递一个不带权重的列名称列表，例如`['title', 'body']`，为每列分配默认权重`D`。当源列更改时，PostgreSQL 会自动更新生成的列。

接下来，将`SearchUsingFullText`属性应用到模型的`toSearchableArray`方法中，将`vector`选项设置为`true`：

```php
use Laravel\Scout\Attributes\SearchUsingFullText;

/**
 * Get the indexable data array for the model.
 *
 * @return array<string, mixed>
 */
#[SearchUsingFullText(['search_vector'], ['vector' => true])]
public function toSearchableArray(): array
{
    return ['search_vector' => null];
}
```

只需要列名； Scout直接查找存储值。仅返回向量列，避免为其他属性添加`LIKE`子句，这会阻止 PostgreSQL 使用 GIN 索引。

`searchable`方法还接受文本搜索配置、三元组索引列和自定义向量列名称：

```php
$table->searchable(
    columns: ['title' => 'A', 'body' => 'D'],
    language: 'english',
    trigram: ['title'],
    tsvector: 'search_vector',
);
```

要在回滚迁移时删除生成的列及其索引，请使用`dropSearchable`方法，传递相同的三元组列和向量列名称：

```php
Schema::table('posts', function (Blueprint $table) {
    $table->dropSearchable(trigram: ['title'], tsvector: 'search_vector');
});
```

#### PostgreSQL 搜索选项

您可以使用`SearchUsingFullText`属性的第二个参数来自定义 PostgreSQL 全文搜索：

| 选项 | 描述 | 默认 |
| --- | --- | --- |
| `vector` | 全文列是否存储`tsvector`列。 | `false` |
| `language` | 文本搜索配置，如`english`或`public.english_unaccent`。 | `english` |
| `mode` | 查询语法：`plain`、`phrase`、`websearch`、`raw`。 | `plain` |
| `rank` | 排名功能：`ts_rank`或`ts_rank_cd`。 | `ts_rank` |
| `trigram` | 用于拼写错误匹配的列名或列数组。 | 无 |
| `trigram_mode` | 三元匹配是作为`fallback`使用还是与全文匹配混合使用`blend`。 | `fallback` |

`plain`模式搜索所有查询词，而`phrase`按顺序匹配词。 `websearch`模式支持网络搜索语法，例如引用短语和排除术语，`raw`接受PostgreSQL`tsquery`语法。当搜索存储的向量列时，`language`必须与用于生成该列的文本搜索配置相匹配。

要启用拼写错误容错，请在迁移和属性选项中指定三元组列：

```php
#[SearchUsingFullText(['search_vector'], ['vector' => true, 'trigram' => ['title']])]
public function toSearchableArray(): array
{
    return ['search_vector' => null];
}
```

默认情况下，Scout仅当初始搜索未返回结果时才使用三元匹配重试搜索。将`trigram_mode`设置为`blend`以将三元匹配与全文匹配一起包含，并将三元相似度纳入相关性排名。

> [!WARNING]
> 三元组匹配要求连接的搜索路径上存在可用的`pg_trgm`扩展名。当提供三元组列时，`searchable`迁移方法会创建扩展，因此运行迁移的数据库用户必须具有创建它的权限。

您可以使用`options`方法覆盖`mode`、`language`、`rank`、`trigram`和`trigram_mode`选项进行单独搜索：

```php
$posts = Post::search('"laravel scout"')->options(['mode' => 'websearch'])->get();
```

<a name="collection-engine"></a>
### 采集引擎

“集合”引擎适用于快速原型、极小的数据集（几百条记录）或运行测试。它从数据库中检索所有可能的记录，并使用Laravel的`Str::is`帮助程序在PHP中过滤它们，因此它不需要任何索引或特定于数据库的功能。对于超出琐碎用例的任何事情，您应该使用[数据库引擎](#database-engine)来代替。

要使用收集引擎，您只需将`SCOUT_DRIVER`环境变量的值设置为`collection`，或者直接在应用程序的`scout`配置文件中指定`collection`驱动程序：

```ini
SCOUT_DRIVER=collection
```

一旦您将集合驱动程序指定为您的首选驱动程序，您就可以针对您的模型启动[执行搜索查询](#searching)。使用收集引擎时不需要搜索引擎索引，例如种子 Algolia、Meilisearch或Typesense索引所需的索引。

#### 与数据库引擎的区别

数据库引擎使用全文索引和`LIKE`子句来有效地查找匹配记录，而收集引擎则拉取所有记录并在PHP中过滤它们。集合引擎是最可移植的选项，因为它适用于Laravel支持的所有关系数据库（包括 SQLite 和 SQL Server）；然而，它的效率明显低于数据库引擎，不应该用于大型数据集。

<a name="third-party-engine-configuration"></a>
## 第三方引擎配置

以下配置选项仅在使用第三方搜索引擎（例如 Algolia、Meilisearch或Typesense）时相关。如果您使用的是[数据库引擎](#database-engine)，则可以跳过本节。

<a name="configuring-model-indexes"></a>
### 配置模型索引

使用第三方引擎时，每个Eloquent模型都会与给定的搜索“索引”同步，该索引包含该模型的所有可搜索记录。默认情况下，每个模型都将保留到与模型的典型“表”名称匹配的索引。通常，这是模型名称的复数形式；但是，您可以通过覆盖模型上的`searchableAs`方法来自由定制模型的索引：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Searchable;

class Post extends Model
{
    use Searchable;

    /**
     * Get the name of the index associated with the model.
     */
    public function searchableAs(): string
    {
        return 'posts_index';
    }
}
```

或者，您可以使用`SearchableAs`属性指定模型的索引。使用此属性时，应用程序的`scout`配置文件中定义的`prefix`仍将添加到索引名称之前：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Attributes\SearchableAs;
use Laravel\Scout\Searchable;

#[SearchableAs('posts_index')]
class Post extends Model
{
    use Searchable;
}
```

> [!NOTE]
> `searchableAs`方法和`SearchableAs`属性在使用数据库引擎时不起作用，数据库引擎总是直接搜索模型的数据库表。

<a name="configuring-the-model-id"></a>
#### 配置模型 ID

默认情况下，Scout将使用模型的主键作为存储在搜索索引中的模型的唯一ID/键。如果您在使用第三方引擎时需要自定义此行为，您可以覆盖模型上的`getScoutKey`、`getScoutKeyName`和`getScoutKeyType`方法。 `getScoutKeyType`方法告诉Scout如何查询与您的搜索结果匹配的模型，因此当您的自定义键不是整数时，它应该返回`string`：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Searchable;

class User extends Model
{
    use Searchable;

    /**
     * Get the value used to index the model.
     */
    public function getScoutKey(): mixed
    {
        return $this->email;
    }

    /**
     * Get the key name used to index the model.
     */
    public function getScoutKeyName(): mixed
    {
        return 'email';
    }

    /**
     * Get the key type used to query the model.
     */
    public function getScoutKeyType(): string
    {
        return 'string';
    }
}
```

<a name="algolia-configuration"></a>
### 阿尔戈利亚

<a name="algolia-index-settings"></a>
#### 索引设置

有时您可能想要在 Algolia 索引上配置其他设置。虽然您可以通过 Algolia UI 管理这些设置，但有时直接从应用程序的`config/scout.php`配置文件管理索引配置的所需状态会更有效。

这种方法允许您通过应用程序的自动部署管道部署这些设置，从而避免手动配置并确保跨多个环境的一致性。您可以配置可过滤的属性、排名、分面或[任何其他支持的设置](https://www.algolia.com/doc/rest-api/search/#tag/Indices/operation/setSettings)。

首先，在应用程序的`config/scout.php`配置文件中为每个索引添加设置：

```php
use App\Models\User;
use App\Models\Flight;

'algolia' => [
    'id' => env('ALGOLIA_APP_ID', ''),
    'secret' => env('ALGOLIA_SECRET', ''),
    'index-settings' => [
        User::class => [
            'searchableAttributes' => ['id', 'name', 'email'],
            'attributesForFaceting'=> ['filterOnly(email)'],
            // Other settings fields...
        ],
        Flight::class => [
            'searchableAttributes'=> ['id', 'destination'],
        ],
    ],
],
```

如果给定索引下的模型是可软删除的并且包含在`index-settings`数组中，则Scout将自动包含对该索引上软删除模型的分面支持。如果您没有其他分面属性可以为软删除模型索引定义，您可以简单地向该模型的`index-settings`数组添加一个空条目：

```php
'index-settings' => [
    Flight::class => []
],
```

配置完应用程序的索引设置后，必须调用`scout:sync-index-settings` Artisan命令。此命令将通知 Algolia 您当前配置的索引设置。为了方便起见，您可能希望将此命令作为部署过程的一部分：

```shell
php artisan scout:sync-index-settings
```

<a name="algolia-identifying-users"></a>
#### 识别用户

Scout允许您在使用Algolia时自动识别用户。在 Algolia 仪表板中查看搜索分析时，将经过身份验证的用户与搜索操作相关联可能会有所帮助。您可以通过在应用程序的`.env`文件中将`SCOUT_IDENTIFY`环境变量定义为`true`来启用用户识别：

```ini
SCOUT_IDENTIFY=true
```

启用此功能还将请求的 IP 地址和经过身份验证的用户的主要标识符传递给 Algolia，以便该数据与用户发出的任何搜索请求相关联。

<a name="meilisearch-configuration"></a>
### Meilisearch

<a name="meilisearch-index-settings"></a>
#### 索引设置

Meilisearch需要您预先定义索引搜索设置，例如可过滤属性、可排序属性和[其他支持的设置字段](https://docs.meilisearch.com/reference/api/settings.html)。

可过滤属性是您在调用Scout的`where`方法时计划过滤的任何属性，而可排序属性是您在调用Scout的`orderBy`方法时计划排序的任何属性。要定义索引设置，请调整应用程序的`scout`配置文件中`meilisearch`配置条目的`index-settings`部分：

```php
use App\Models\User;
use App\Models\Flight;

'meilisearch' => [
    'host' => env('MEILISEARCH_HOST', 'http://localhost:7700'),
    'key' => env('MEILISEARCH_KEY', null),
    'index-settings' => [
        User::class => [
            'filterableAttributes'=> ['id', 'name', 'email'],
            'sortableAttributes' => ['created_at'],
            // Other settings fields...
        ],
        Flight::class => [
            'filterableAttributes'=> ['id', 'destination'],
            'sortableAttributes' => ['updated_at'],
        ],
    ],
],
```

如果给定索引下的模型是可软删除的并且包含在`index-settings`数组中，则Scout将自动支持对该索引上的软删除模型进行过滤。如果您没有其他可过滤或可排序的属性来为可软删除模型索引定义，您可以简单地向该模型的`index-settings`数组添加一个空条目：

```php
'index-settings' => [
    Flight::class => []
],
```

配置完应用程序的索引设置后，必须调用`scout:sync-index-settings` Artisan命令。此命令将告知Meilisearch您当前配置的索引设置。为了方便起见，您可能希望将此命令作为部署过程的一部分：

```shell
php artisan scout:sync-index-settings
```

<a name="meilisearch-semantic-and-hybrid-search"></a>
#### 语义和混合搜索

要使用语义或混合搜索与Meilisearch，请在每个可搜索模型的索引设置和嵌入设置中配置嵌入器：

```php
'meilisearch' => [
    // ...
    'index-settings' => [
        Article::class => [
            'embedders' => [
                'default' => [
                    'source' => 'userProvided',
                    'dimensions' => 1536,
                ],
            ],
        ],
    ],
    'model-settings' => [
        Article::class => [
            'embedding' => [
                'embedder' => 'default',
                'dimensions' => 1536,
            ],
        ],
    ],
],
```

模型的`toSearchableEmbedding`方法可能会返回源文本，其中Scout使用[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)或预先计算的嵌入数组嵌入。更新配置后，运行`scout:sync-index-settings`命令。

或者，您可以通过将嵌入`driver`设置为`meilisearch`来使用Meilisearch的原生嵌入。在此模式下，Meilisearch使用配置的嵌入器生成文档和查询嵌入，因此不需要`dimensions`选项和`toSearchableEmbedding`方法：

```php
'meilisearch' => [
    'index-settings' => [
        Article::class => [
            'embedders' => [
                'default' => [
                    'source' => 'openAi',
                    'apiKey' => env('OPENAI_API_KEY'),
                    'model' => 'text-embedding-3-small',
                    'documentTemplate' => 'An article titled {{ doc.title }}: {{ doc.body }}',
                ],
            ],
        ],
    ],
    'model-settings' => [
        Article::class => [
            'embedding' => [
                'embedder' => 'default',
                'driver' => 'meilisearch',
            ],
        ],
    ],
],
```

当使用原生嵌入时，Scout不会生成向量或将向量添加到索引文档中。您仍然可以使用`vector`搜索选项提供预先计算的查询向量。与其他索引设置一样，更新嵌入器配置后运行`scout:sync-index-settings`命令。

有关可用嵌入器源及其选项的更多信息，请参阅[Meilisearch 混合搜索文档](https://www.meilisearch.com/docs/capabilities/hybrid_search/getting_started)。

<a name="meilisearch-data-types"></a>
#### 可搜索的数据类型

Meilisearch只会对正确类型的数据进行过滤操作（`>`、`<`等）。自定义可搜索数据时，应确保数值转换为正确的类型：

```php
public function toSearchableArray()
{
    return [
        'id' => (int) $this->id,
        'name' => $this->name,
        'price' => (float) $this->price,
    ];
}
```

<a name="typesense-configuration"></a>
### Typesense

<a name="typesense-searchable-data"></a>
#### 准备可搜索数据

使用Typesense时，您的可搜索模型必须定义`toSearchableArray`方法，将模型的主键转换为字符串，并将创建日期转换为 UNIX 时间戳：

```php
/**
 * Get the indexable data array for the model.
 *
 * @return array<string, mixed>
 */
public function toSearchableArray(): array
{
    return array_merge($this->toArray(),[
        'id' => (string) $this->id,
        'created_at' => $this->created_at->timestamp,
    ]);
}
```

您还应该在应用程序的`config/scout.php`文件中定义Typesense集合模式。集合模式描述了可通过Typesense搜索的每个字段的数据类型。有关所有可用模式选项的更多信息，请参阅[Typesense 文档](https://typesense.org/docs/latest/api/collections.html#schema-parameters)。

如果您需要在定义后更改Typesense集合的模式，您可以运行`scout:flush`和`scout:import`，这将删除所有现有的索引数据并重新创建模式。或者，您可以使用Typesense的API来修改集合的模式而不删除任何索引数据。

如果您的可搜索模型是软删除的，您应该在应用程序的`config/scout.php`配置文件中模型相应的Typesense模式中定义`__soft_deleted`字段：

```php
User::class => [
    'collection-schema' => [
        'fields' => [
            // ...
            [
                'name' => '__soft_deleted',
                'type' => 'int32',
                'optional' => true,
            ],
        ],
    ],
],
```

<a name="typesense-embeddings"></a>
#### 嵌入

要启用语义和混合搜索，请在模型的Typesense配置中定义`embedding`设置和向量场。默认情况下，Scout使用[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)生成嵌入：

```php
use App\Models\Article;

'model-settings' => [
    Article::class => [
        'collection-schema' => [
            'fields' => [
                ['name' => 'title', 'type' => 'string'],
                ['name' => 'embedding', 'type' => 'float[]', 'num_dim' => 1536],
            ],
        ],
        'search-parameters' => ['query_by' => 'title'],
        'embedding' => [
            'attribute' => 'embedding',
            'dimensions' => 1536,
        ],
    ],
],
```

您模型的`toSearchableEmbedding`方法应返回Scout应嵌入的源文本或预先计算的嵌入数组：

```php
public function toSearchableEmbedding(): string|array
{
    return $this->title.' '.$this->body;
}
```

<a name="typesense-dynamic-search-parameters"></a>
#### 动态搜索参数

Typesense允许您在通过`options`方法执行搜索操作时动态修改[搜索参数](https://typesense.org/docs/latest/api/search.html#search-parameters)：

```php
use App\Models\Todo;

Todo::search('Groceries')->options([
    'query_by' => 'title, description'
])->get();
```

<a name="turbopuffer-configuration"></a>
### Turbopuffer

Turbopuffer每个模型都需要一个模式和可搜索的属性。在`scout`配置文件中的`turbopuffer`配置的`model-settings`数组中定义它们：

```php
use App\Models\Article;

'turbopuffer' => [
    // ...
    'model-settings' => [
        Article::class => [
            'searchable-attributes' => [
                'title' => 3,
                'body' => 1,
            ],
            'schema' => [
                'title' => ['type' => 'string', 'full_text_search' => true],
                'body' => ['type' => 'string', 'full_text_search' => true],
                'status' => ['type' => 'string'],
            ],
        ],
    ],
],
```

分配给`searchable-attributes`的数值是相对BM25权重。在上面的示例中，文章标题中的匹配贡献的分数是正文中匹配的分数的三倍。

要启用语义和混合搜索，请将`embedding`设置和向量模式添加到模型的配置中：

```php
'turbopuffer' => [
    // ...
    'model-settings' => [
        Article::class => [
            'searchable-attributes' => [
                'title' => 3,
                'body' => 1,
            ],
            'embedding' => [
                'attribute' => 'embedding',
                'dimensions' => 1536,
            ],
            'schema' => [
                'title' => ['type' => 'string', 'full_text_search' => true],
                'body' => ['type' => 'string', 'full_text_search' => true],
                'embedding' => ['type' => '[1536]f32', 'ann' => true],
            ],
        ],
    ],
],
```

您模型的`toSearchableEmbedding`方法应返回Scout应嵌入的源文本或预先计算的嵌入数组。 Scout使用[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)生成源文本嵌入。

或者，您可以使用Turbopuffer的原生嵌入，而无需安装LaravelAI SDK或定义`toSearchableEmbedding`方法。将嵌入驱动设置为`turbopuffer`，并在可搜索源属性上配置`embed`模式：

```php
'embedding' => [
    'driver' => 'turbopuffer',
    'attribute' => 'embedding_text',
],

'schema' => [
    // ...
    'embedding_text' => [
        'type' => 'string',
        'embed' => [
            'model' => 'voyage/voyage-4',
            'dimensions' => 1024,
            'attribute' => 'embedding',
        ],
    ],
],
```

源属性必须包含在模型的`toSearchableArray`输出中。

<a name="indexing"></a>
## 第三方引擎索引

> [!NOTE]
> 本节中描述的索引功能主要与使用第三方引擎（Algolia、Meilisearch、Typesense或Turbopuffer）时相关。数据库引擎直接搜索您的数据库表，因此不需要手动索引管理。

<a name="batch-import"></a>
### 批量导入

如果您将Scout安装到现有项目中，您可能已经有需要导入索引的数据库记录。 Scout提供`scout:import` Artisan命令，您可以使用该命令将所有现有记录导入到搜索索引中：

```shell
php artisan scout:import "App\Models\Post"
```

`scout:queue-import`命令可用于使用[队列任务](/docs/{{version}}/queues)导入所有现有记录：

```shell
php artisan scout:queue-import "App\Models\Post" --chunk=500
```

`flush`命令可用于从搜索索引中删除模型的所有记录：

```shell
php artisan scout:flush "App\Models\Post"
```

<a name="modifying-the-import-query"></a>
#### 修改导入查询

如果您想修改用于检索所有模型以进行批量导入的查询，您可以在模型上定义一个`makeAllSearchableUsing`方法。这是在导入模型之前添加可能需要的任何急切关系加载的好地方：

```php
use Illuminate\Database\Eloquent\Builder;

/**
 * Modify the query used to retrieve models when making all of the models searchable.
 */
protected function makeAllSearchableUsing(Builder $query): Builder
{
    return $query->with('author');
}
```

> [!WARNING]
> 当使用队列批量导入模型时，通过`makeAllSearchableUsing`方法预加载的关系在处理任务时变为[再次完整恢复](/docs/{{version}}/queues#handling-relationships)，因此应用于它们的任何约束都会丢失。如果您需要约束关系，请在任务中运行的[`makeSearchableUsing`](#modifying-records-before-importing)方法中预先加载它。

<a name="adding-records"></a>
### 添加记录

一旦您将`Laravel\Scout\Searchable`trait添加到模型中，您所需要做的就是`save`或`create`一个模型实例，它将自动添加到您的搜索索引中。如果您已将Scout配置为[使用队列](#queueing)，此操作将由您的队列工作进程在后台执行：

```php
use App\Models\Order;

$order = new Order;

// ...

$order->save();
```

<a name="adding-records-via-query"></a>
#### 通过查询添加记录

如果您想通过Eloquent查询将模型集合添加到搜索索引中，您可以将`searchable`方法链接到Eloquent查询。 `searchable`方法将[将结果分块](/docs/{{version}}/eloquent#chunking-results)进行查询并将记录添加到您的搜索索引中。同样，如果您已将Scout配置为使用队列，则所有块都将由您的队列工作进程在后台导入：

```php
use App\Models\Order;

Order::where('price', '>', 100)->searchable();
```

您还可以在Eloquent关系实例上调用`searchable`方法：

```php
$user->orders()->searchable();
```

或者，如果内存中已经有Eloquent个模型的集合，则可以在集合实例上调用`searchable`方法将模型实例添加到其对应的索引中：

```php
$orders->searchable();
```

> [!NOTE]
> `searchable`方法可以被认为是“upsert”操作。换句话说，如果模型记录已经在您的索引中，它将被更新。如果搜索索引中不存在，则将其添加到索引中。

<a name="updating-records"></a>
### 更新记录

要更新可搜索模型，您只需更新模型实例的属性并将模型`save`更新到您的数据库。 Scout会自动将更改保存到您的搜索索引中：

```php
use App\Models\Order;

$order = Order::find(1);

// Update the order...

$order->save();
```

您还可以在Eloquent查询实例上调用`searchable`方法来更新模型集合。如果您的搜索索引中不存在模型，则会创建它们：

```php
Order::where('price', '>', 100)->searchable();
```

如果您想更新关系中所有模型的搜索索引记录，您可以在关系实例上调用`searchable`：

```php
$user->orders()->searchable();
```

或者，如果内存中已经有Eloquent个模型的集合，则可以在集合实例上调用`searchable`方法来更新相应索引中的模型实例：

```php
$orders->searchable();
```

<a name="modifying-records-before-importing"></a>
#### 导入前修改记录

有时，您可能需要先准备模型集合，然后才能搜索它们。例如，您可能希望立即加载关系，以便可以将关系数据有效地添加到您的搜索索引中。为此，在相应的模型上定义一个`makeSearchableUsing`方法：

```php
use Illuminate\Database\Eloquent\Collection;

/**
 * Modify the collection of models being made searchable.
 */
public function makeSearchableUsing(Collection $models): Collection
{
    return $models->load('author');
}
```

<a name="conditionally-updating-the-search-index"></a>
#### 有条件地更新搜索索引

默认情况下，无论修改了哪些属性，Scout都会重新索引更新的模型。如果您想自定义此行为，您可以在模型上定义`searchIndexShouldBeUpdated`方法：

```php
/**
 * Determine if the search index should be updated.
 */
public function searchIndexShouldBeUpdated(): bool
{
    return $this->wasRecentlyCreated || $this->wasChanged(['title', 'body']);
}
```

<a name="removing-records"></a>
### 删除记录

要从索引中删除记录，您只需从数据库中`delete`该模型即可。即使您使用[软删除](/docs/{{version}}/eloquent#soft-deleting)模型也可以这样做：

```php
use App\Models\Order;

$order = Order::find(1);

$order->delete();
```

如果您不想在删除记录之前检索模型，可以在Eloquent查询实例上使用`unsearchable`方法：

```php
Order::where('price', '>', 100)->unsearchable();
```

如果你想删除关系中所有模型的搜索索引记录，你可以在关系实例上调用`unsearchable`：

```php
$user->orders()->unsearchable();
```

或者，如果内存中已经有Eloquent个模型的集合，则可以在集合实例上调用`unsearchable`方法来从相应的索引中删除模型实例：

```php
$orders->unsearchable();
```

要从相应的索引中删除所有模型记录，可以调用`removeAllFromSearch`方法：

```php
Order::removeAllFromSearch();
```

<a name="pausing-indexing"></a>
### 暂停索引

有时您可能需要对模型执行一批Eloquent操作，而不将模型数据同步到您的搜索索引。您可以使用`withoutSyncingToSearch`方法来完成此操作。该方法接受一个将立即执行的闭包。闭包中发生的任何模型操作都不会同步到模型的索引：

```php
use App\Models\Order;

Order::withoutSyncingToSearch(function () {
    // Perform model actions...
});
```

<a name="conditionally-searchable-model-instances"></a>
### 有条件可搜索模型实例

有时您可能只需要使模型在某些条件下可搜索。例如，假设您有`App\Models\Post`个模型，该模型可能处于两种状态之一：“草稿”和“已发布”。您可能只想允许“已发布”的帖子可搜索。为了实现这一点，您可以在模型上定义一个`shouldBeSearchable`方法：

```php
/**
 * Determine if the model should be searchable.
 */
public function shouldBeSearchable(): bool
{
    return $this->isPublished();
}
```

`shouldBeSearchable`方法仅在通过`save`和`create`方法、查询或关系操作模型时应用。直接使用`searchable`方法使模型或集合可搜索将会覆盖`shouldBeSearchable`方法的结果。

> [!WARNING]
> 当使用Scout的“数据库”引擎时，`shouldBeSearchable`方法不适用，因为所有可搜索的数据始终存储在数据库中。要在使用数据库引擎时实现类似的行为，您应该使用[where 子句](#where-clauses)来代替。

<a name="searching"></a>
## 搜索中

您可以使用`search`方法开始搜索模型。搜索方法接受将用于搜索模型的单个字符串。然后，您应该将`get`方法链接到搜索查询上，以检索与给定搜索查询匹配的Eloquent模型：

```php
use App\Models\Order;

$orders = Order::search('Star Trek')->get();
```

由于Scout搜索返回Eloquent个模型的集合，您甚至可以直接从路由或控制器返回结果，它们将自动转换为 JSON：

```php
use App\Models\Order;
use Illuminate\Http\Request;

Route::get('/search', function (Request $request) {
    return Order::search($request->search)->get();
});
```

如果您想在转换为Eloquent模型之前获得原始搜索结果，可以使用`raw`方法：

```php
$orders = Order::search('Star Trek')->raw();
```

<a name="semantic-search"></a>
### 语义搜索

数据库、Meilisearch、Typesense和Turbopuffer引擎支持语义搜索，根据查询的含义来匹配记录。当Scout生成嵌入时，语义和混合搜索需要[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)。 [Typesense的原生嵌入](#typesense-embeddings)、[Turbopuffer的原生嵌入](#turbopuffer-configuration)和预计算查询向量不需要LaravelAI SDK。

为所选引擎配置嵌入后，在搜索查询上调用`semantic`方法：

```php
$articles = Article::search('staying cool in the summer')
    ->semantic()
    ->get();
```

当所选引擎支持时，您可以提供最小相似度阈值：

```php
$articles = Article::search('renewable energy storage')
    ->semantic(minSimilarity: 0.6)
    ->get();
```

要结合全文搜索和语义搜索，请使用`hybrid`方法。它的前两个参数控制文本和语义结果的相对权重：

```php
$articles = Article::search('renewable energy storage')
    ->hybrid(textWeight: 1, semanticWeight: 2)
    ->get();
```

<a name="custom-indexes"></a>
#### 自定义索引

使用第三方引擎搜索时，通常会在模型的[可搜索的](#configuring-model-indexes)方法指定的索引上执行搜索查询。但是，您可以使用`within`方法来指定应该搜索的自定义索引：

```php
$orders = Order::search('Star Trek')
    ->within('tv_shows_popularity_desc')
    ->get();
```

<a name="where-clauses"></a>
### Where 子句

Scout允许您在搜索查询中添加“where”子句。例如，基本相等性检查对于按所有者 ID 确定搜索查询的范围非常有用：

```php
use App\Models\Order;

$orders = Order::search('Star Trek')->where('user_id', 1)->get();
```

您还可以使用`=`、`!=`、`<`、`>`、`>=`、`<=`比较运算符来构建更高级的查询：

```php
Order::search('Star Trek')
  ->where('status', '=', 'completed')
  ->where('is_refunded', '!=', true)
  ->where('total_price', '>', 100)
  ->where('shipping_cost', '<', 20)
  ->where('discount_percent', '>=', 10)
  ->where('item_count', '<=', 5)
  ->get();
```

此外，`whereIn`方法可用于验证给定列的值是否包含在给定数组中：

```php
$orders = Order::search('Star Trek')->whereIn(
    'status', ['open', 'paid']
)->get();
```

`whereNotIn`方法验证给定列的值是否不包含在给定数组中：

```php
$orders = Order::search('Star Trek')->whereNotIn(
    'status', ['closed']
)->get();
```

> [!WARNING]
> 如果您的应用程序使用Meilisearch，则必须在使用Scout的“where”子句之前配置应用程序的[可过滤的属性](#meilisearch-index-settings)。

<a name="customizing-the-eloquent-results-query"></a>
#### 自定义Eloquent结果查询

在Scout从应用程序的搜索引擎检索匹配Eloquent模型的列表后，Eloquent用于通过主键检索所有匹配模型。您可以通过调用`query`方法来自定义此查询。 `query`方法接受一个闭包，该闭包将接收Eloquent查询构建器实例作为参数：

```php
use App\Models\Order;
use Illuminate\Database\Eloquent\Builder;

$orders = Order::search('Star Trek')
    ->query(fn (Builder $query) => $query->with('invoices'))
    ->get();
```

当使用第三方引擎时，该回调是在从搜索引擎检索到相关模型后调用的，因此不应将其用于“过滤”结果 - 请改用[Scoutwhere子句](#where-clauses)。然而，当使用数据库引擎时，`query`方法的约束直接应用于数据库查询，因此您也可以使用它来进行过滤。

<a name="pagination"></a>
### 分页

除了检索模型集合之外，您还可以使用`paginate`方法对搜索结果进行分页。这个方法将返回一个`Illuminate\Pagination\LengthAwarePaginator`实例，就像你有[对传统的Eloquent查询进行分页](/docs/{{version}}/pagination)一样：

```php
use App\Models\Order;

$orders = Order::search('Star Trek')->paginate();
```

您可以通过将数量作为第一个参数传递给`paginate`方法来指定每页检索多少个模型：

```php
$orders = Order::search('Star Trek')->paginate(15);
```

在使用数据库引擎时，也可以使用`simplePaginate`方法。与`paginate`检索匹配记录总数以便显示页码不同，`simplePaginate`仅确定当前页面之外是否有更多结果，这对于只需要“上一页”和“下一页”链接的大型数据集来说更加高效：

```php
$orders = Order::search('Star Trek')->simplePaginate(15);
```

检索到结果后，您可以使用[Blade](/docs/{{version}}/blade)显示结果并呈现页面链接，就像对传统的Eloquent查询进行分页一样：

```html
<div class="container">
    @foreach ($orders as $order)
        {{ $order->price }}
    @endforeach
</div>

{{ $orders->links() }}
```

当然，如果您想以 JSON 形式检索分页结果，您可以直接从路由或控制器返回分页器实例：

```php
use App\Models\Order;
use Illuminate\Http\Request;

Route::get('/orders', function (Request $request) {
    return Order::search($request->input('query'))->paginate(15);
});
```

> [!WARNING]
> 由于搜索引擎不知道您的Eloquent模型的全局范围定义，因此您不应在使用Scout分页的应用程序中使用全局范围。或者，您应该在通过Scout搜索时重新创建全局范围的约束。

<a name="soft-deleting"></a>
### 软删除

如果您的索引模型为[软删除](/docs/{{version}}/eloquent#soft-deleting)，并且您需要搜索软删除的模型，请将`config/scout.php`配置文件的`soft_delete`选项设置为`true`：

```php
'soft_delete' => true,
```

当该配置选项为`true`时，Scout不会从搜索索引中删除软删除的模型。相反，它会在索引记录上设置一个隐藏的`__soft_deleted`属性。然后，您可以在搜索时使用`withTrashed`或`onlyTrashed`方法找回软删除的记录：

```php
use App\Models\Order;

// Include trashed records when retrieving results...
$orders = Order::search('Star Trek')->withTrashed()->get();

// Only include trashed records when retrieving results...
$orders = Order::search('Star Trek')->onlyTrashed()->get();
```

> [!NOTE]
> 当使用`forceDelete`永久删除软删除模型时，Scout会自动将其从搜索索引中删除。

<a name="customizing-engine-searches"></a>
### 自定义引擎搜索

如果您需要对引擎的搜索行为进行高级定制，您可以将闭包作为第二个参数传递给`search`方法。例如，您可以在搜索查询传递到 Algolia 之前使用此回调将地理位置数据添加到您的搜索选项中：

```php
use Algolia\AlgoliaSearch\SearchIndex;
use App\Models\Order;

Order::search(
    'Star Trek',
    function (SearchIndex $algolia, string $query, array $options) {
        $options['body']['query']['bool']['filter']['geo_distance'] = [
            'distance' => '1000km',
            'location' => ['lat' => 36, 'lon' => 111],
        ];

        return $algolia->search($query, $options);
    }
)->get();
```

<a name="custom-engines"></a>
## 定制引擎

<a name="writing-the-engine"></a>
#### 编写引擎

如果内置的Scout搜索引擎之一不能满足您的需求，您可以编写自己的自定义引擎并将其注册到Scout。你的引擎应该扩展`Laravel\Scout\Engines\Engine`抽象类。这个抽象类包含您的自定义引擎必须实现的八个方法：

```php
use Laravel\Scout\Builder;

abstract public function update($models);
abstract public function delete($models);
abstract public function search(Builder $builder);
abstract public function paginate(Builder $builder, $perPage, $page);
abstract public function mapIds($results);
abstract public function map(Builder $builder, $results, $model);
abstract public function getTotalCount($results);
abstract public function flush($model);
```

您可能会发现回顾这些方法在`Laravel\Scout\Engines\AlgoliaEngine`类上的实现很有帮助。本课程将为您提供一个良好的起点，帮助您学习如何在自己的引擎中实现这些方法。

<a name="registering-the-engine"></a>
#### 注册引擎

一旦您编写了自定义引擎，您可以使用Scout引擎管理器的`extend`方法将其注册到Scout。 Scout的引擎管理器可以从Laravel服务容器解析。您应该从`App\Providers\AppServiceProvider`类的`boot`方法或您的应用程序使用的任何其他服务提供者中调用`extend`方法：

```php
use App\ScoutExtensions\MySqlSearchEngine;
use Laravel\Scout\EngineManager;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    resolve(EngineManager::class)->extend('mysql', function () {
        return new MySqlSearchEngine;
    });
}
```

一旦您的引擎注册完成，您可以在应用程序的`config/scout.php`配置文件中将其指定为默认的Scout `driver`：

```php
'driver' => 'mysql',
```
