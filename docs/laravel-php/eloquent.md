# 模型入门

- [简介](#introduction)
- [生成模型类](#generating-model-classes)
- [Eloquent 示范公约](#eloquent-model-conventions)
    - [表名](#table-names)
    - [主键](#primary-keys)
    - [UUID 和 ULID 密钥](#uuid-and-ulid-keys)
    - [时间戳](#timestamps)
    - [数据库连接](#database-connections)
    - [默认属性值](#default-attribute-values)
    - [写入后刷新属性](#refreshing-attributes-after-writes)
    - [配置Eloquent严格性](#configuring-eloquent-strictness)
- [检索模型](#retrieving-models)
    - [集合](#collections)
    - [分块结果](#chunking-results)
    - [使用惰性集合进行分块](#chunking-using-lazy-collections)
    - [游标](#cursors)
    - [高级子查询](#advanced-subqueries)
- [检索单个模型/聚合](#retrieving-single-models)
    - [检索或创建模型](#retrieving-or-creating-models)
    - [检索聚合](#retrieving-aggregates)
- [插入和更新模型](#inserting-and-updating-models)
    - [插入记录](#inserts)
    - [更新](#updates)
    - [批量分配](#mass-assignment)
    - [更新插入](#upserts)
- [删除模型](#deleting-models)
    - [软删除](#soft-deleting)
    - [查询软删除模型](#querying-soft-deleted-models)
- [修剪模型](#pruning-models)
- [复制模型](#replicating-models)
- [查询范围](#query-scopes)
    - [全球范围](#global-scopes)
    - [本地范围](#local-scopes)
    - [待定属性](#pending-attributes)
    - [查询后回调](#after-query-callbacks)
- [模型比较](#comparing-models)
- [事件](#events)
    - [使用闭包](#events-using-closures)
    - [观察员](#observers)
    - [禁用事件](#muting-events)

<a name="introduction"></a>
## 简介

Laravel包括Eloquent，一个对象关系映射器（ORM），它使与数据库的交互变得愉快。使用Eloquent时，每个数据库表都有一个对应的“模型”，用于与该表进行交互。除了从数据库表中检索记录之外，Eloquent模型还允许您从表中插入、更新和删除记录。

> [!NOTE]
> 开始之前，请务必在应用程序的`config/database.php`配置文件中配置数据库连接。有关配置数据库的更多信息，请查看[数据库配置文档](/docs/{{version}}/database#configuration)。

<a name="generating-model-classes"></a>
## 生成模型类

首先，让我们创建一个Eloquent模型。模型通常位于`app\Models`目录中并扩展`Illuminate\Database\Eloquent\Model`类。您可以使用`make:model` [Artisan命令](/docs/{{version}}/artisan)来生成新模型：

```shell
php artisan make:model Flight
```

如果你想在生成模型时生成[数据库迁移](/docs/{{version}}/migrations)，可以使用`--migration`或`-m`选项：

```shell
php artisan make:model Flight --migration
```

生成模型时，您可以生成各种其他类型的类，例如工厂、数据填充器、策略、控制器和表单请求。此外，这些选项可以组合起来一次创建多个类：

```shell
# Generate a model and a FlightFactory class...
php artisan make:model Flight --factory
php artisan make:model Flight -f

# Generate a model and a FlightSeeder class...
php artisan make:model Flight --seed
php artisan make:model Flight -s

# Generate a model and a FlightController class...
php artisan make:model Flight --controller
php artisan make:model Flight -c

# Generate a model, FlightController resource class, and form request classes...
php artisan make:model Flight --controller --resource --requests
php artisan make:model Flight -crR

# Generate a model and a FlightPolicy class...
php artisan make:model Flight --policy

# Generate a model and a migration, factory, seeder, and controller...
php artisan make:model Flight -mfsc

# Shortcut to generate a model, migration, factory, seeder, policy, controller, and form requests...
php artisan make:model Flight --all
php artisan make:model Flight -a

# Generate a pivot model...
php artisan make:model Member --pivot
php artisan make:model Member -p
```

<a name="inspecting-models"></a>
#### 检查模型

有时，仅通过浏览代码来确定模型的所有可用属性和关系可能很困难。相反，尝试使用`model:show` Artisan命令，它可以方便地概述所有模型的属性和关系：

```shell
php artisan model:show Flight
```

<a name="eloquent-model-conventions"></a>
## Eloquent 示范公约

`make:model`命令生成的模型将放置在`app/Models`目录下。让我们检查一个基本模型类并讨论Eloquent的一些关键约定：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Flight extends Model
{
    // ...
}
```

<a name="table-names"></a>
### 表名

看完上面的例子，你可能已经注意到，我们没有告诉Eloquent哪个数据库表对应于我们的`Flight`模型。按照约定，除非显式指定另一个名称，否则类的“蛇形”复数名称将用作表名称。因此，在这种情况下，Eloquent将假设`Flight`模型将记录存储在`flights`表中，而`AirTrafficController`模型将假设将记录存储在`air_traffic_controllers`表中。

如果你的模型对应的数据库表不符合这个约定，你可以使用`Table`属性手动指定模型的表名：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table('my_flights')]
class Flight extends Model
{
    // ...
}
```


<a name="primary-keys"></a>
### 主键

Eloquent也会假设每个模型对应的数据库表都有一个名为`id`的主键列。如有必要，您可以使用`Table`属性上的`key`参数指定不同的列作为模型的主键：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table(key: 'flight_id')]
class Flight extends Model
{
    // ...
}
```

另外，Eloquent假设主键是一个递增的整数值，这意味着Eloquent会自动将主键转换为整数。如果您希望使用非递增或非数字主键，则应在`Table`属性上指定`keyType`和`incrementing`参数：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table(key: 'uuid', keyType: 'string', incrementing: false)]
class Flight extends Model
{
    // ...
}
```

如果您只需要禁用自动递增ID，则可以使用`WithoutIncrementing`属性：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\WithoutIncrementing;
use Illuminate\Database\Eloquent\Model;

#[WithoutIncrementing]
class Flight extends Model
{
    // ...
}
```

<a name="composite-primary-keys"></a>
#### “复合”主键

Eloquent要求每个模型至少有一个唯一标识的“ID”可以作为其主键。 Eloquent模型不支持“复合”主键。但是，除了表的唯一标识主键之外，您还可以向数据库表添加额外的多列唯一索引。

<a name="uuid-and-ulid-keys"></a>
### UUID 和 ULID 密钥

您可以选择使用 UUID，而不是使用自动递增整数作为Eloquent模型的主键。 UUID 是通用唯一的字母数字标识符，长度为 36 个字符。

如果您希望模型使用 UUID 键而不是自动递增整数键，您可以在模型上使用`Illuminate\Database\Eloquent\Concerns\HasUuids`trait。当然，你应该确保模型有[UUID 等效主键列](/docs/{{version}}/migrations#column-method-uuid)：

```php
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Model;

class Article extends Model
{
    use HasUuids;

    // ...
}

$article = Article::create(['title' => 'Traveling to Europe']);

$article->id; // "018f2b5c-6a7f-7b12-9d6f-2f8a4e0c9c11"
```

默认情况下，`HasUuids`trait将为您的模型生成[UUIDv7](/docs/{{version}}/strings#method-str-uuid7)个标识符。这些 UUID 对于索引数据库存储来说更有效，因为它们可以按字典顺序排序。

您可以通过在模型上定义`newUniqueId`方法来覆盖给定模型的 UUID 生成过程。此外，您可以通过在模型上定义`uniqueIds`方法来指定哪些列应该接收 UUID：

```php
use Ramsey\Uuid\Uuid;

/**
 * Generate a new UUID for the model.
 */
public function newUniqueId(): string
{
    return (string) Uuid::uuid4();
}

/**
 * Get the columns that should receive a unique identifier.
 *
 * @return array<int, string>
 */
public function uniqueIds(): array
{
    return ['id', 'discount_code'];
}
```

如果您愿意，您可以选择使用“ULID”而不是 UUID。 ULID 与 UUID 类似；然而，它们的长度只有 26 个字符。与有序 UUID 一样，ULID 可以按字典顺序排序，以实现高效的数据库索引。要使用 ULID，您应该在模型上使用`Illuminate\Database\Eloquent\Concerns\HasUlids`trait。您还应该确保模型有[ULID 等效主键列](/docs/{{version}}/migrations#column-method-ulid)：

```php
use Illuminate\Database\Eloquent\Concerns\HasUlids;
use Illuminate\Database\Eloquent\Model;

class Article extends Model
{
    use HasUlids;

    // ...
}

$article = Article::create(['title' => 'Traveling to Asia']);

$article->id; // "01gd4d3tgrrfqeda94gdbtdk5c"
```

<a name="timestamps"></a>
### Timestamps

默认情况下，Eloquent期望模型对应的数据库表中存在`created_at`和`updated_at`列。 Eloquent创建或更新模型时会自动设置这些列的值。如果您不希望这些列由Eloquent自动管理，您可以在模型的`Table`属性上将`timestamps`设置为`false`：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table(timestamps: false)]
class Flight extends Model
{
    // ...
}
```

如果您只需要禁用时间戳，可以使用`WithoutTimestamps`属性：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\WithoutTimestamps;
use Illuminate\Database\Eloquent\Model;

#[WithoutTimestamps]
class Flight extends Model
{
    // ...
}
```

如果您需要自定义模型时间戳的格式，您可以在`Table`属性上使用`dateFormat`参数。这决定了日期属性如何存储在数据库中：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

#[Table(dateFormat: 'U')]
class Flight extends Model
{
    // ...
}
```

如果只需要定义日期格式，可以使用`DateFormat`属性：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\DateFormat;
use Illuminate\Database\Eloquent\Model;

#[DateFormat('U')]
class Flight extends Model
{
    // ...
}
```

如果您需要自定义用于存储时间戳的列的名称，您可以在模型上定义`CREATED_AT`和`UPDATED_AT`常量：

```php
<?php

class Flight extends Model
{
    /**
     * The name of the "created at" column.
     *
     * @var string|null
     */
    public const CREATED_AT = 'creation_date';

    /**
     * The name of the "updated at" column.
     *
     * @var string|null
     */
    public const UPDATED_AT = 'updated_date';
}
```

如果您想在不修改模型`updated_at`时间戳的情况下执行模型操作，您可以在给定`withoutTimestamps`方法的闭包内对模型进行操作：

```php
Model::withoutTimestamps(fn () => $post->increment('reads'));
```

<a name="database-connections"></a>
### 数据库连接

默认情况下，所有Eloquent模型将使用为您的应用程序配置的默认数据库连接。如果您想指定与特定模型交互时应使用的不同连接，您可以使用`Connection`属性：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Connection;
use Illuminate\Database\Eloquent\Model;

#[Connection('mysql')]
class Flight extends Model
{
    // ...
}
```

<a name="default-attribute-values"></a>
### 默认属性值

默认情况下，新实例化的模型实例将不包含任何属性值。如果您想为模型的某些属性定义默认值，您可以在模型上定义`$attributes`属性。放置在`$attributes`数组中的属性值应该是原始的、“可存储”的格式，就像它们刚刚从数据库中读取一样：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Flight extends Model
{
    /**
     * The model's default values for attributes.
     *
     * @var array<string, mixed>
     */
    protected $attributes = [
        'options' => '[]',
        'delayed' => false,
    ];
}
```

<a name="refreshing-attributes-after-writes"></a>
### 写入后刷新属性

如果您的数据库包含生成的列，您可以配置Eloquent以在插入或更新模型后刷新特定属性。为此，请在模型上定义`Refreshes`属性：

```php
use Illuminate\Database\Eloquent\Attributes\Refreshes;

#[Refreshes('name')]
class User extends Model
{
    // ...
}
```

您可以将多个属性指定为数组：

```php
#[Refreshes(['name', 'slug'])]
```

模型编写完成后，配置的属性将从数据库中刷新。

<a name="configuring-eloquent-strictness"></a>
### 配置Eloquent严格性

Laravel提供了多种方法，允许您在各种情况下配置Eloquent的行为和“严格性”。

首先，`preventLazyLoading`方法接受一个可选的布尔参数，指示是否应该阻止延迟加载。例如，您可能希望仅在非生产环境中禁用延迟加载，以便即使生产代码中意外存在延迟加载关系，您的生产环境也将继续正常运行。通常，该方法应该在应用程序的`AppServiceProvider`的`boot`方法中调用：

```php
use Illuminate\Database\Eloquent\Model;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Model::preventLazyLoading(! $this->app->isProduction());
}
```

另外，您可以指示Laravel在尝试通过调用`preventSilentlyDiscardingAttributes`方法来填充不可填充的属性时抛出异常。当尝试设置尚未添加到模型的`fillable`数组中的属性时，这可以帮助防止在本地开发期间出现意外错误：

```php
Model::preventSilentlyDiscardingAttributes(! $this->app->isProduction());
```

<a name="retrieving-models"></a>
## 检索模型

创建模型和[其关联的数据库表](/docs/{{version}}/migrations#generating-migrations)后，您就可以开始从数据库中检索数据了。您可以将每个Eloquent模型视为强大的[查询生成器](/docs/{{version}}/queries)，允许您流畅地查询与模型关联的数据库表。模型的`all`方法将从模型关联的数据库表中检索所有记录：

```php
use App\Models\Flight;

foreach (Flight::all() as $flight) {
    echo $flight->name;
}
```

<a name="building-queries"></a>
#### 构建查询

Eloquent `all`方法将返回模型表中的所有结果。然而，由于每个Eloquent模型充当[查询生成器](/docs/{{version}}/queries)，您可以为查询添加额外的约束，然后调用`get`方法来检索结果：

```php
$flights = Flight::where('active', 1)
    ->orderBy('name')
    ->limit(10)
    ->get();
```

> [!NOTE]
> 由于Eloquent模型是查询构建器，因此您应该查看Laravel的[查询生成器](/docs/{{version}}/queries)提供的所有方法。在编写Eloquent查询时，您可以使用这些方法中的任何一种。

<a name="refreshing-models"></a>
#### 令人耳目一新的模型

如果您已有从数据库检索到的Eloquent模型的实例，则可以使用`fresh`和`refresh`方法“刷新”模型。 `fresh`方法将从数据库中重新检索模型。现有模型实例不会受到影响：

```php
$flight = Flight::where('number', 'FR 900')->first();

$freshFlight = $flight->fresh();
```

`refresh`方法将使用数据库中的新数据重新填充现有模型。此外，其所有加载的关系也将被刷新：

```php
$flight = Flight::where('number', 'FR 900')->first();

$flight->number = 'FR 456';

$flight->refresh();

$flight->number; // "FR 900"
```

如果需要在事务内刷新模型并获取悲观锁，可以使用`refreshForUpdate`方法。此方法使用`FOR UPDATE`锁重新加载模型：

```php
DB::transaction(function () use ($flight) {
    $flight->refreshForUpdate();

    // Update the locked model...
});
```

<a name="collections"></a>
### 集合

正如我们所看到的，Eloquent方法像`all`和`get`一样从数据库中检索多条记录。但是，这些方法不会返回普通的PHP数组。相反，返回`Illuminate\Database\Eloquent\Collection`的实例。

Eloquent `Collection`类扩展了Laravel的基`Illuminate\Support\Collection`类，它提供了[各种有用的方法](/docs/{{version}}/collections#available-methods)用于与数据集合交互。例如，`reject`方法可用于根据调用闭包的结果从集合中删除模型：

```php
$flights = Flight::where('destination', 'Paris')->get();

$flights = $flights->reject(function (Flight $flight) {
    return $flight->cancelled;
});
```

除了Laravel的基集合类提供的方法之外，Eloquent集合类还提供[一些额外的方法](/docs/{{version}}/eloquent-collections#available-methods)，专门用于与Eloquent模型的集合进行交互。

由于Laravel的所有集合都实现了PHP的可迭代接口，因此您可以像数组一样循环遍历集合：

```php
foreach ($flights as $flight) {
    echo $flight->name;
}
```

<a name="chunking-results"></a>
### 分块结果

如果您尝试通过`all`或`get`方法加载数万条Eloquent条记录，您的应用程序可能会耗尽内存。代替使用这些方法，`chunk`方法可以用来更有效地处理大量模型。

`chunk`方法将检索Eloquent模型的子集，将它们传递给闭包进行处理。由于一次仅检索当前的Eloquent模型块，因此在处理大量模型时，`chunk`方法将显着减少内存使用量：

```php
use App\Models\Flight;
use Illuminate\Database\Eloquent\Collection;

Flight::chunk(200, function (Collection $flights) {
    foreach ($flights as $flight) {
        // ...
    }
});
```

传递给`chunk`方法的第一个参数是您希望每个“块”接收的记录数。将为从数据库检索的每个块调用作为第二个参数传递的闭包。将执行数据库查询来检索传递给闭包的每个记录块。

如果您根据在迭代结果时也将更新的列来过滤`chunk`方法的结果，则应使用`chunkById`方法。在这些场景中使用`chunk`方法可能会导致意外且不一致的结果。在内部，`chunkById`方法将始终检索`id`列大于前一个块中最后一个模型的模型：

```php
Flight::where('departed', true)
    ->chunkById(200, function (Collection $flights) {
        $flights->each->update(['departed' => false]);
    }, column: 'id');
```

由于`chunkById`和`lazyById`方法将它们自己的“where”条件添加到正在执行的查询中，因此您通常应该在闭包中[逻辑分组](/docs/{{version}}/queries#logical-grouping)您自己的条件：

```php
Flight::where(function ($query) {
    $query->where('delayed', true)->orWhere('cancelled', true);
})->chunkById(200, function (Collection $flights) {
    $flights->each->update([
        'departed' => false,
        'cancelled' => true
    ]);
}, column: 'id');
```

<a name="chunking-using-lazy-collections"></a>
### 使用惰性集合进行分块

`lazy`方法的工作原理与[`chunk`方法](#chunking-results)类似，即在幕后以块的形式执行查询。然而，`lazy`方法不是将每个块直接传递到回调中，而是返回Eloquent个模型的扁平[惰性收集](/docs/{{version}}/collections#lazy-collections)，这让您可以将结果作为单个流进行交互：

```php
use App\Models\Flight;

foreach (Flight::lazy() as $flight) {
    // ...
}
```

如果您根据在迭代结果时也将更新的列来过滤`lazy`方法的结果，则应使用`lazyById`方法。在内部，`lazyById`方法将始终检索`id`列大于前一个块中最后一个模型的模型：

```php
Flight::where('departed', true)
    ->lazyById(200, column: 'id')
    ->each->update(['departed' => false]);
```

您可以使用`lazyByIdDesc`的方法，按照`id`的降序对结果进行过滤。

<a name="cursors"></a>
### 游标

与`lazy`方法类似，`cursor`方法可用于在迭代数万条Eloquent模型记录时显着减少应用程序的内存消耗。

`cursor`方法只会执行单个数据库查询；然而，各个Eloquent模型在实际迭代之前不会被水化。因此，在任何给定时间迭代游标时，内存中仅保留一个Eloquent模型。

> [!WARNING]
> 由于`cursor`方法一次仅在内存中保存一个Eloquent模型，因此它无法预加载关系。如果您需要预加载关系，请考虑使用[`lazy`方法](#chunking-using-lazy-collections)代替。

在内部，`cursor`方法使用PHP [发电机](https://www.php.net/manual/en/language.generators.overview.php)来实现这个功能：

```php
use App\Models\Flight;

foreach (Flight::where('destination', 'Zurich')->cursor() as $flight) {
    // ...
}
```

`cursor`返回`Illuminate\Support\LazyCollection`实例。 [惰性集合](/docs/{{version}}/collections#lazy-collections)允许您使用典型Laravel集合中可用的许多集合方法，同时一次仅将单个模型加载到内存中：

```php
use App\Models\User;

$users = User::cursor()->filter(function (User $user) {
    return $user->id > 500;
});

foreach ($users as $user) {
    echo $user->id;
}
```

尽管`cursor`方法使用的内存比常规查询少得多（一次只在内存中保存一个Eloquent模型），但它最终仍然会耗尽内存。这是[由于PHP的 PDO 驱动程序内部将所有原始查询结果缓存在其缓冲区中](https://www.php.net/manual/en/mysqlinfo.concepts.buffering.php)。如果您正在处理大量Eloquent条记录，请考虑使用[`lazy`方法](#chunking-using-lazy-collections)条记录。

<a name="advanced-subqueries"></a>
### 高级子查询

<a name="subquery-selects"></a>
#### 子查询选择

Eloquent还提供高级子查询支持，允许您在单个查询中从相关表中提取信息。例如，假设我们有一张飞往目的地的航班`destinations`的表和一张`flights`的航班表。 `flights`表包含`arrived_at`列，表示航班到达目的地的时间。

使用查询构建器的`select`和`addSelect`方法可用的子查询功能，我们可以使用单个查询选择所有`destinations`以及最近到达该目的地的航班名称：

```php
use App\Models\Destination;
use App\Models\Flight;

return Destination::addSelect(['last_flight' => Flight::select('name')
    ->whereColumn('destination_id', 'destinations.id')
    ->orderByDesc('arrived_at')
    ->limit(1)
])->get();
```

<a name="subquery-ordering"></a>
#### 子查询排序

另外，查询构建器的`orderBy`函数支持子查询。继续使用我们的航班示例，我们可以使用此功能根据最后一个航班到达该目的地的时间对所有目的地进行排序。同样，这可以在执行单个数据库查询时完成：

```php
return Destination::orderByDesc(
    Flight::select('arrived_at')
        ->whereColumn('destination_id', 'destinations.id')
        ->orderByDesc('arrived_at')
        ->limit(1)
)->get();
```

<a name="retrieving-single-models"></a>
## 检索单个模型/聚合

除了检索与给定查询匹配的所有记录外，您还可以使用`find`、`first`或`firstWhere`方法检索单个记录。这些方法不返回模型集合，而是返回单个模型实例：

```php
use App\Models\Flight;

// Retrieve a model by its primary key...
$flight = Flight::find(1);

// Retrieve the first model matching the query constraints...
$flight = Flight::where('active', 1)->first();

// Alternative to retrieving the first model matching the query constraints...
$flight = Flight::firstWhere('active', 1);
```

有时，如果未找到结果，您可能希望执行其他操作。 `findOr`和`firstOr`方法将返回单个模型实例，或者，如果没有找到结果，则执行给定的闭包。闭包返回的值将被视为该方法的结果：

```php
$flight = Flight::findOr(1, function () {
    // ...
});

$flight = Flight::where('legs', '>', 3)->firstOr(function () {
    // ...
});
```

<a name="retrieving-single-column-values"></a>
#### 检索单列值

如果不需要整个模型，可以使用`value`方法从与查询匹配的第一个模型中检索单个列的值。如果没有找到匹配的模型，则返回`null`：

```php
$name = Flight::where('active', 1)->value('name');
```

`valueOrFail`方法的行为类似于`value`；但是，如果没有找到结果，则会抛出`Illuminate\Database\Eloquent\ModelNotFoundException`：

```php
$name = Flight::where('active', 1)->valueOrFail('name');
```

仅当只有一个模型与查询匹配时，`soleValue`方法才会检索列的值。如果没有找到结果，就会抛出`Illuminate\Database\Eloquent\ModelNotFoundException`。如果有多个模型匹配，则会抛出`Illuminate\Database\MultipleRecordsFoundException`：

```php
$name = Flight::where('number', 'FR 900')->soleValue('name');
```

<a name="not-found-exceptions"></a>
#### 未发现异常

有时，如果未找到模型，您可能希望抛出异常。这在路由或控制器中特别有用。 `findOrFail`和`firstOrFail`方法将检索查询的第一个结果；但是，如果没有找到结果，则会抛出`Illuminate\Database\Eloquent\ModelNotFoundException`：

```php
$flight = Flight::findOrFail(1);

$flight = Flight::where('legs', '>', 3)->firstOrFail();
```

如果没有捕获到`ModelNotFoundException`，则会自动向客户端发送 404 HTTP 响应：

```php
use App\Models\Flight;

Route::get('/api/flights/{id}', function (string $id) {
    return Flight::findOrFail($id);
});
```

<a name="retrieving-or-creating-models"></a>
### 检索或创建模型

`firstOrCreate`方法将尝试使用给定的列/值对来定位数据库记录。如果在数据库中找不到模型，则会插入一条记录，其中包含将第一个数组参数与可选的第二个数组参数合并而产生的属性。

`firstOrNew`方法与`firstOrCreate`一样，将尝试在数据库中查找与给定属性匹配的记录。但是，如果没有找到模型，则会返回一个新的模型实例。请注意，`firstOrNew`返回的模型尚未持久化到数据库中。您需要手动调用`save`方法来持久化它：

```php
use App\Models\Flight;

// Retrieve flight by name or create it if it doesn't exist...
$flight = Flight::firstOrCreate([
    'name' => 'London to Paris'
]);

// Retrieve flight by name or create it with the name, delayed, and arrival_time attributes...
$flight = Flight::firstOrCreate(
    ['name' => 'London to Paris'],
    ['delayed' => 1, 'arrival_time' => '11:30']
);

// Retrieve flight by name or instantiate a new Flight instance...
$flight = Flight::firstOrNew([
    'name' => 'London to Paris'
]);

// Retrieve flight by name or instantiate with the name, delayed, and arrival_time attributes...
$flight = Flight::firstOrNew(
    ['name' => 'Tokyo to Sydney'],
    ['delayed' => 1, 'arrival_time' => '11:30']
);
```

<a name="retrieving-aggregates"></a>
### 检索聚合

与Eloquent模型交互时，还可以使用Laravel [查询生成器](/docs/{{version}}/queries)提供的`count`、`sum`、`max`等[聚合方法](/docs/{{version}}/queries#aggregates)。正如您所料，这些方法返回标量值而不是Eloquent模型实例：

```php
$count = Flight::where('active', 1)->count();

$max = Flight::where('active', 1)->max('price');
```

<a name="inserting-and-updating-models"></a>
## 插入和更新模型

<a name="inserts"></a>
### 插入记录

当然，当使用Eloquent时，我们不仅仅需要从数据库中检索模型。我们还需要插入新记录。值得庆幸的是，Eloquent让事情变得简单。要将新记录插入数据库，您应该实例化一个新的模型实例并在模型上设置属性。然后，在模型实例上调用`save`方法：

```php
<?php

namespace App\Http\Controllers;

use App\Models\Flight;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class FlightController extends Controller
{
    /**
     * Store a new flight in the database.
     */
    public function store(Request $request): RedirectResponse
    {
        // Validate the request...

        $flight = new Flight;

        $flight->name = $request->name;

        $flight->save();

        return redirect('/flights');
    }
}
```

在此示例中，我们将传入 HTTP 请求中的`name`字段分配给`App\Models\Flight`模型实例的`name`属性。当我们调用`save`方法时，就会向数据库中插入一条记录。模型的`created_at`和`updated_at`时间戳会在调用`save`方法时自动设置，无需手动设置。

如果您想将模型保存在数据库事务中，可以使用`saveOrFail`方法。如果保存过程中抛出异常，事务将自动回滚：

```php
$flight->saveOrFail();
```

或者，您可以使用`create`方法使用单个PHP语句“保存”新模型。插入的模型实例会通过`create`方法返回给您：

```php
use App\Models\Flight;

$flight = Flight::create([
    'name' => 'London to Paris',
]);
```

然而，在使用`create`方法之前，您需要在模型类上指定`Fillable`或`Guarded`属性。这些属性是必需的，因为默认情况下所有Eloquent模型都受到针对大规模分配漏洞的保护。如需了解更多关于批量分配的信息，请参阅[批量任务文档](#mass-assignment)。

<a name="updates"></a>
### 更新

`save`方法也可用于更新数据库中已存在的模型。要更新模型，您应该检索它并设置您想要更新的任何属性。然后，您应该调用模型的`save`方法。同样，`updated_at`时间戳会自动更新，因此无需手动设置其值：

```php
use App\Models\Flight;

$flight = Flight::find(1);

$flight->name = 'Paris to London';

$flight->save();
```

如果你想在数据库事务中更新模型，你可以使用`updateOrFail`方法。如果更新过程中抛出异常，事务会自动回滚：

```php
$flight->updateOrFail(['name' => 'Paris to London']);
```

有时，如果不存在匹配模型，您可能需要更新现有模型或创建新模型。与`firstOrCreate`方法一样，`updateOrCreate`方法会持久化模型，因此不需要手动调用`save`方法。

在下面的示例中，如果存在`departure`位置为`Oakland`且`destination`位置为`San Diego`的航班，则其`price`和`discounted`列将被更新。如果不存在这样的航班，则会创建一个新航班，该航班具有将第一个参数数组与第二个参数数组合并而产生的属性：

```php
$flight = Flight::updateOrCreate(
    ['departure' => 'Oakland', 'destination' => 'San Diego'],
    ['price' => 99, 'discounted' => 1]
);
```

当使用`firstOrCreate`或`updateOrCreate`等方法时，您可能不知道是否已创建新模型或已更新现有模型。 `wasRecentlyCreated`属性指示模型是否是在其当前生命周期内创建的：

```php
$flight = Flight::updateOrCreate(
    // ...
);

if ($flight->wasRecentlyCreated) {
    // New flight record was inserted...
}
```

<a name="mass-updates"></a>
#### 大量更新

还可以针对与给定查询匹配的模型执行更新。在此示例中，所有航班号为`active`且航班号为`destination`或`San Diego`的航班将被标记为延误：

```php
Flight::where('active', 1)
    ->where('destination', 'San Diego')
    ->update(['delayed' => 1]);
```

`update`方法需要一个由列和值对组成的数组，表示应更新的列。 `update`方法返回受影响的行数。

> [!WARNING]
> 通过Eloquent进行批量更新时，更新后的模型不会触发`saving`、`saved`、`updating`、`updated`模型事件。这是因为在发布批量更新时从未实际检索模型。

<a name="examining-attribute-changes"></a>
#### 检查属性更改

Eloquent提供`isDirty`、`isClean`和`wasChanged`方法来检查模型的内部状态并确定其属性与最初检索模型时相比有何变化。

`isDirty`方法确定自检索模型以来模型的任何属性是否已更改。您可以将特定的属性名称或属性数组传递给`isDirty`方法来确定是否有任何属性是“脏”的。 `isClean`方法将确定自模型检索以来属性是否保持不变。此方法还接受一个可选的属性参数：

```php
use App\Models\User;

$user = User::create([
    'first_name' => 'Taylor',
    'last_name' => 'Otwell',
    'title' => 'Developer',
]);

$user->title = 'Painter';

$user->isDirty(); // true
$user->isDirty('title'); // true
$user->isDirty('first_name'); // false
$user->isDirty(['first_name', 'title']); // true

$user->isClean(); // false
$user->isClean('title'); // false
$user->isClean('first_name'); // true
$user->isClean(['first_name', 'title']); // false

$user->save();

$user->isDirty(); // false
$user->isClean(); // true
```

`wasChanged`方法确定当前请求周期内最后一次保存模型时是否有任何属性发生更改。如果需要，您可以传递属性名称来查看特定属性是否已更改：

```php
$user = User::create([
    'first_name' => 'Taylor',
    'last_name' => 'Otwell',
    'title' => 'Developer',
]);

$user->title = 'Painter';

$user->save();

$user->wasChanged(); // true
$user->wasChanged('title'); // true
$user->wasChanged(['title', 'slug']); // true
$user->wasChanged('first_name'); // false
$user->wasChanged(['first_name', 'title']); // true
```

`getOriginal`方法返回一个包含模型原始属性的数组，无论模型自检索以来有何变化。如果需要，您可以传递特定的属性名称来获取特定属性的原始值：

```php
$user = User::find(1);

$user->name; // John
$user->email; // john@example.com

$user->name = 'Jack';
$user->name; // Jack

$user->getOriginal('name'); // John
$user->getOriginal(); // Array of original attributes...
```

`getChanges`方法返回一个数组，其中包含上次保存模型时更改的属性，而`getPrevious`方法返回一个数组，其中包含上次保存模型之前的原始属性值：

```php
$user = User::find(1);

$user->name; // John
$user->email; // john@example.com

$user->update([
    'name' => 'Jack',
    'email' => 'jack@example.com',
]);

$user->getChanges();

/*
    [
        'name' => 'Jack',
        'email' => 'jack@example.com',
    ]
*/

$user->getPrevious();

/*
    [
        'name' => 'John',
        'email' => 'john@example.com',
    ]
*/
```

<a name="mass-assignment"></a>
### 批量分配

您可以使用`create`方法使用单个PHP语句来“保存”新模型。插入的模型实例将通过以下方法返回给您：

```php
use App\Models\Flight;

$flight = Flight::create([
    'name' => 'London to Paris',
]);
```

然而，在使用`create`方法之前，您需要在模型类上指定`Fillable`或`Guarded`属性。这些属性是必需的，因为默认情况下所有Eloquent模型都受到针对大规模分配漏洞的保护。

当用户传递意外的 HTTP 请求字段并且该字段更改了数据库中您未预料到的列时，就会出现批量分配漏洞。例如，恶意用户可能通过 HTTP 请求发送`is_admin`参数，然后将其传递给模型的`create`方法，从而允许用户将自己升级为管理员。

因此，首先，您应该定义要进行批量分配的模型属性。您可以使用模型上的`Fillable`属性来执行此操作。例如，让我们的`Flight`模型的`name`属性可以批量分配：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

#[Fillable(['name'])]
class Flight extends Model
{
    // ...
}
```

一旦你指定了哪些属性可以批量赋值，你就可以使用`create`方法在数据库中插入一条新记录。 `create`方法返回新创建的模型实例：

```php
$flight = Flight::create(['name' => 'London to Paris']);
```

如果你已经有一个模型实例，你可以使用`fill`方法用属性数组填充它：

```php
$flight->fill(['name' => 'Amsterdam to Frankfurt']);
```

<a name="mass-assignment-json-columns"></a>
#### 批量分配和 JSON 列

分配 JSON 列时，必须在模型的`Fillable`属性中指定每列的批量可分配键。为了安全起见，Laravel在使用`Guarded`属性时不支持更新嵌套的JSON属性：

```php
use Illuminate\Database\Eloquent\Attributes\Fillable;

#[Fillable(['options->enabled'])]
class Flight extends Model
{
    // ...
}
```

<a name="allowing-mass-assignment"></a>
#### 允许批量分配

如果您想让所有属性都可批量分配，您可以在模型上使用`Unguarded`属性。如果您选择不保护模型，则应特别注意始终手工制作传递给Eloquent的`fill`、`create`和`update`方法的数组：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Unguarded;
use Illuminate\Database\Eloquent\Model;

#[Unguarded]
class Flight extends Model
{
    // ...
}
```

<a name="mass-assignment-exceptions"></a>
#### 批量分配例外

默认情况下，执行批量分配操作时，不包含在`Fillable`属性中的属性将被默默丢弃。在生产中，这是预期的行为；然而，在本地开发过程中，这可能会导致人们对模型更改为何未生效感到困惑。

如果您愿意，您可以指示Laravel在尝试通过调用`preventSilentlyDiscardingAttributes`方法来填充不可填充的属性时抛出异常。通常，该方法应该在应用程序的`AppServiceProvider`类的`boot`方法中调用：

```php
use Illuminate\Database\Eloquent\Model;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Model::preventSilentlyDiscardingAttributes($this->app->isLocal());
}
```

<a name="upserts"></a>
### 更新插入

Eloquent的`upsert`方法可用于在单个原子操作中更新或创建记录。该方法的第一个参数包含要插入或更新的值，而第二个参数列出唯一标识关联表中记录的列。该方法的第三个也是最后一个参数是一个列数组，如果数据库中已存在匹配的记录，则应更新该列。如果模型上启用了时间戳，`upsert`方法将自动设置`created_at`和`updated_at`时间戳：

```php
Flight::upsert([
    ['departure' => 'Oakland', 'destination' => 'San Diego', 'price' => 99],
    ['departure' => 'Chicago', 'destination' => 'New York', 'price' => 150]
], uniqueBy: ['departure', 'destination'], update: ['price']);
```

> [!WARNING]
> 除SQL Server 之外的所有数据库都要求`upsert`方法的第二个参数中的列具有“主”或“唯一”索引。此外，MariaDB和MySQL数据库驱动程序忽略`upsert`方法的第二个参数，并始终使用表的“主”和“唯一”索引来检测现有记录。

<a name="deleting-models"></a>
## 删除模型

要删除模型，可以调用模型实例的`delete`方法：

```php
use App\Models\Flight;

$flight = Flight::find(1);

$flight->delete();
```

如果您想在数据库事务中删除模型，可以使用`deleteOrFail`方法。如果删除过程中抛出异常，事务会自动回滚：

```php
$flight->deleteOrFail();
```

<a name="deleting-an-existing-model-by-its-primary-key"></a>
#### 通过主键删除现有模型

在上面的例子中，我们在调用`delete`方法之前从数据库中检索模型。但是，如果您知道模型的主键，则可以通过调用`destroy`方法来删除模型而不显式检索它。除了接受单个主键之外，`destroy`方法还将接受多个主键、主键数组或[收藏](/docs/{{version}}/collections)主键：

```php
Flight::destroy(1);

Flight::destroy(1, 2, 3);

Flight::destroy([1, 2, 3]);

Flight::destroy(collect([1, 2, 3]));
```

如果您使用[软删除模型](#soft-deleting)，您可以通过`forceDestroy`方法永久删除模型：

```php
Flight::forceDestroy(1);
```

> [!NOTE]
> `destroy`方法单独加载每个模型并调用`delete`方法，以便为每个模型正确调度`deleting`和`deleted`事件。

<a name="deleting-models-using-queries"></a>
#### 使用查询删除模型

当然，您可以构建Eloquent查询来删除所有符合您查询条件的模型。在此示例中，我们将删除所有标记为非事件的航班。与批量更新一样，批量删除不会为已删除的模型调度模型事件：

```php
$deleted = Flight::where('active', 0)->delete();
```

要删除表中的所有模型，您应该执行不添加任何条件的查询：

```php
$deleted = Flight::query()->delete();
```

> [!WARNING]
> 当通过Eloquent执行批量删除语句时，将不会为删除的模型调度`deleting`和`deleted`模型事件。这是因为执行删除语句时从未实际检索模型。

<a name="soft-deleting"></a>
### 软删除

除了从数据库中实际删除记录之外，Eloquent还可以“软删除”模型。当模型被软删除时，它们实际上并没有从数据库中删除。相反，在模型上设置`deleted_at`属性，指示模型被“删除”的日期和时间。要为模型启用软删除，请将`Illuminate\Database\Eloquent\SoftDeletes`trait添加到模型中：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\SoftDeletes;

class Flight extends Model
{
    use SoftDeletes;
}
```

> [!NOTE]
> `SoftDeletes`trait会自动为你将`deleted_at`属性投射到`DateTime`/`Carbon`实例。

您还应该将`deleted_at`列添加到数据库表中。 Laravel [模式构建器](/docs/{{version}}/migrations)包含一个创建该列的辅助方法：

```php
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

Schema::table('flights', function (Blueprint $table) {
    $table->softDeletes();
});

Schema::table('flights', function (Blueprint $table) {
    $table->dropSoftDeletes();
});
```

现在，当您在模型上调用`delete`方法时，`deleted_at`列将被设置为当前日期和时间。但是，模型的数据库记录将保留在表中。当查询使用软删除的模型时，软删除的模型将自动从所有查询结果中排除。

要判断给定的模型实例是否被软删除，可以使用`trashed`方法：

```php
if ($flight->trashed()) {
    // ...
}
```

<a name="restoring-soft-deleted-models"></a>
#### 恢复软删除的模型

有时您可能希望“取消删除”软删除的模型。要恢复软删除的模型，可以在模型实例上调用`restore`方法。 `restore`方法将模型的`deleted_at`列设置为`null`：

```php
$flight->restore();
```

您还可以在查询中使用`restore`方法来恢复多个模型。同样，与其他“批量”操作一样，这不会为恢复的模型调度任何模型事件：

```php
Flight::withTrashed()
    ->where('airline_id', 1)
    ->restore();
```

在构建[关系](/docs/{{version}}/eloquent-relationships)查询时也可以使用`restore`方法：

```php
$flight->history()->restore();
```

<a name="permanently-deleting-models"></a>
#### 永久删除模型

有时您可能需要真正从数据库中删除模型。您可以使用`forceDelete`方法从数据库表中永久删除软删除的模型：

```php
$flight->forceDelete();
```

构建Eloquent关系查询时也可以使用`forceDelete`方法：

```php
$flight->history()->forceDelete();
```

<a name="querying-soft-deleted-models"></a>
### 查询软删除模型

<a name="including-soft-deleted-models"></a>
#### 包括软删除模型

如上所述，软删除模型将自动从查询结果中排除。但是，您可以通过调用查询上的`withTrashed`方法来强制将软删除的模型包含在查询结果中：

```php
use App\Models\Flight;

$flights = Flight::withTrashed()
    ->where('account_id', 1)
    ->get();
```

在构建[关系](/docs/{{version}}/eloquent-relationships)查询时也可以调用`withTrashed`方法：

```php
$flight->history()->withTrashed()->get();
```

<a name="retrieving-only-soft-deleted-models"></a>
#### 仅检索软删除的模型

`onlyTrashed`方法将检索**仅**软删除模型：

```php
$flights = Flight::onlyTrashed()
    ->where('airline_id', 1)
    ->get();
```

<a name="pruning-models"></a>
## 修剪模型

有时您可能想要定期删除不再需要的模型。为此，您可以将`Illuminate\Database\Eloquent\Prunable`或`Illuminate\Database\Eloquent\MassPrunable`trait添加到您想要定期修剪的模型中。将trait之一添加到模型后，实现`prunable`方法，该方法返回Eloquent查询构建器，用于解析不再需要的模型：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Prunable;

class Flight extends Model
{
    use Prunable;

    /**
     * Get the prunable model query.
     */
    public function prunable(): Builder
    {
        return static::where('created_at', '<=', now()->minus(months: 1));
    }
}
```

当模型标记为`Prunable`时，你还可以在模型上定义一个`pruning`方法。该方法将在模型被删除之前调用。在从数据库中永久删除模型之前，此方法可用于删除与模型关联的任何其他资源（例如存储的文件）：

```php
/**
 * Prepare the model for pruning.
 */
protected function pruning(): void
{
    // ...
}
```

配置完可修剪模型后，您应该在应用程序的`routes/console.php`文件中安排`model:prune` Artisan命令。您可以自由选择运行此命令的适当时间间隔：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('model:prune')->daily();
```

在幕后，`model:prune`命令将自动检测应用程序的`app/Models`目录中的“Prunable”模型。如果您的模型位于不同的位置，您可以使用`--model`选项指定模型类名称：

```php
Schedule::command('model:prune', [
    '--model' => [Address::class, Flight::class],
])->daily();
```

如果您希望在修剪所有其他检测到的模型时排除某些模型被修剪，您可以使用`--except`选项：

```php
Schedule::command('model:prune', [
    '--except' => [Address::class, Flight::class],
])->daily();
```

您可以通过执行带有`--pretend`选项的`model:prune`命令来测试您的`prunable`查询。假装时，`model:prune`命令将简单地报告如果该命令实际运行，将修剪多少条记录：

```shell
php artisan model:prune --pretend
```

> [!WARNING]
> 软删除模型如果与可修剪查询匹配，将被永久删除（`forceDelete`）。

<a name="mass-pruning"></a>
#### 大规模修剪

当模型被标记为`Illuminate\Database\Eloquent\MassPrunable`trait时，模型将使用批量删除查询从数据库中删除。因此，`pruning`方法不会被调用，`deleting`和`deleted`模型事件也不会被调度。这是因为在删除之前从未实际检索模型，从而使修剪过程更加高效：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\MassPrunable;

class Flight extends Model
{
    use MassPrunable;

    /**
     * Get the prunable model query.
     */
    public function prunable(): Builder
    {
        return static::where('created_at', '<=', now()->minus(months: 1));
    }
}
```

<a name="replicating-models"></a>
## 复制模型

您可以使用`replicate`方法创建现有模型实例的未保存副本。当您的模型实例共享许多相同的属性时，此方法特别有用：

```php
use App\Models\Address;

$shipping = Address::create([
    'type' => 'shipping',
    'line_1' => '123 Example Street',
    'city' => 'Victorville',
    'state' => 'CA',
    'postcode' => '90001',
]);

$billing = $shipping->replicate()->fill([
    'type' => 'billing'
]);

$billing->save();
```

要排除一个或多个属性被复制到新模型中，您可以将一个数组传递给`replicate`方法：

```php
$flight = Flight::create([
    'destination' => 'LAX',
    'origin' => 'LHR',
    'last_flown' => '2020-03-04 11:00:00',
    'last_pilot_id' => 747,
]);

$flight = $flight->replicate([
    'last_flown',
    'last_pilot_id'
]);
```

<a name="query-scopes"></a>
## 查询范围

<a name="global-scopes"></a>
### 全球范围

全局范围允许您向给定模型的所有查询添加约束。 Laravel自己的[软删除](#soft-deleting)功能利用全局范围仅从数据库中检索“未删除”模型。编写自己的全局作用域可以提供一种方便、简单的方法来确保给定模型的每个查询都受到某些约束。

<a name="generating-scopes"></a>
#### 生成范围

要生成新的全局作用域，您可以调用`make:scope` Artisan命令，该命令会将生成的作用域放置在应用程序的`app/Models/Scopes`目录中：

```shell
php artisan make:scope AncientScope
```

<a name="writing-global-scopes"></a>
#### 编写全局范围

编写全局作用域很简单。首先，使用`make:scope`命令生成一个实现`Illuminate\Database\Eloquent\Scope`接口的类。 `Scope`接口要求您实现一种方法：`apply`。 `apply`方法可以根据需要向查询添加`where`约束或其他类型的子句：

```php
<?php

namespace App\Models\Scopes;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Scope;

class AncientScope implements Scope
{
    /**
     * Apply the scope to a given Eloquent query builder.
     */
    public function apply(Builder $builder, Model $model): void
    {
        $builder->where('created_at', '<', now()->minus(years: 2000));
    }
}
```

> [!NOTE]
> 如果您的全局范围是向查询的 select 子句添加列，则应该使用`addSelect`方法而不是`select`。这将防止意外替换查询的现有 select 子句。

<a name="applying-global-scopes"></a>
#### 应用全局范围

要将全局范围分配给模型，您可以简单地将`ScopedBy`属性放在模型上：

```php
<?php

namespace App\Models;

use App\Models\Scopes\AncientScope;
use Illuminate\Database\Eloquent\Attributes\ScopedBy;

#[ScopedBy([AncientScope::class])]
class User extends Model
{
    //
}
```

或者，您可以通过覆盖模型的`booted`方法并调用模型的`addGlobalScope`方法来手动注册全局范围。 `addGlobalScope`方法接受范围的实例作为其唯一的参数：

```php
<?php

namespace App\Models;

use App\Models\Scopes\AncientScope;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * The "booted" method of the model.
     */
    protected static function booted(): void
    {
        static::addGlobalScope(new AncientScope);
    }
}
```

将上例中的范围添加到`App\Models\User`模型后，调用`User::all()`方法将执行以下 SQL 查询：

```sql
select * from `users` where `created_at` < 0021-02-18 00:00:00
```

<a name="anonymous-global-scopes"></a>
#### 匿名全球范围

Eloquent还允许您使用闭包定义全局作用域，这对于不保证自己的单独类的简单作用域特别有用。当使用闭包定义全局作用域时，您应该提供您自己选择的作用域名称作为`addGlobalScope`方法的第一个参数：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * The "booted" method of the model.
     */
    protected static function booted(): void
    {
        static::addGlobalScope('ancient', function (Builder $builder) {
            $builder->where('created_at', '<', now()->minus(years: 2000));
        });
    }
}
```

<a name="removing-global-scopes"></a>
#### 删除全局范围

如果您想删除给定查询的全局范围，您可以使用`withoutGlobalScope`方法。此方法接受全局范围的类名作为其唯一参数：

```php
User::withoutGlobalScope(AncientScope::class)->get();
```

或者，如果您使用闭包定义了全局作用域，则应该传递分配给全局作用域的字符串名称：

```php
User::withoutGlobalScope('ancient')->get();
```

如果你想删除几个甚至全部查询的全局范围，你可以使用`withoutGlobalScopes`和`withoutGlobalScopesExcept`方法：

```php
// Remove all of the global scopes...
User::withoutGlobalScopes()->get();

// Remove some of the global scopes...
User::withoutGlobalScopes([
    FirstScope::class, SecondScope::class
])->get();

// Remove all global scopes except the given ones...
User::withoutGlobalScopesExcept([
    SecondScope::class,
])->get();
```

<a name="local-scopes"></a>
### 本地范围

本地范围允许您定义常见的查询约束集，您可以在整个应用程序中轻松地重复使用它们。例如，您可能需要经常检索所有被视为“热门”的用户。要定义范围，请将`Scope`属性添加到Eloquent方法中。

范围应始终返回相同的查询构建器实例或`void`：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Scope a query to only include popular users.
     */
    #[Scope]
    protected function popular(Builder $query): void
    {
        $query->where('votes', '>', 100);
    }

    /**
     * Scope a query to only include active users.
     */
    #[Scope]
    protected function active(Builder $query): void
    {
        $query->where('active', 1);
    }
}
```

<a name="utilizing-a-local-scope"></a>
#### 使用本地范围

定义范围后，您可以在查询模型时调用范围方法。您甚至可以将调用链接到各种范围：

```php
use App\Models\User;

$users = User::popular()->active()->orderBy('created_at')->get();
```

通过`or`查询运算符组合多个Eloquent模型范围可能需要使用闭包来实现正确的[逻辑分组](/docs/{{version}}/queries#logical-grouping)：

```php
$users = User::popular()->orWhere(function (Builder $query) {
    $query->active();
})->get();
```

然而，由于这可能很麻烦，Laravel提供了一种“高阶”`orWhere`方法，允许您在不使用闭包的情况下流畅地将作用域链接在一起：

```php
$users = User::popular()->orWhere->active()->get();
```

<a name="dynamic-scopes"></a>
#### 动态范围

有时您可能希望定义一个接受参数的范围。首先，只需将附加参数添加到作用域方法的签名中即可。范围参数应定义在`$query`参数之后：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Scope a query to only include users of a given type.
     */
    #[Scope]
    protected function ofType(Builder $query, string $type): void
    {
        $query->where('type', $type);
    }
}
```

将预期参数添加到作用域方法的签名后，您可以在调用作用域时传递参数：

```php
$users = User::ofType('admin')->get();
```

属性范围方法应该是`protected`。当从模型类中调用属性范围时，通过查询构建器实例（例如`static::query()->ofType('admin')`）调用该范围，以确保调用通过Eloquent的范围处理进行路由。

<a name="pending-attributes"></a>
### 待定属性

如果你想使用范围来创建与约束范围具有相同属性的模型，则可以在构建范围查询时使用`withAttributes`方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

class Post extends Model
{
    /**
     * Scope the query to only include drafts.
     */
    #[Scope]
    protected function draft(Builder $query): void
    {
        $query->withAttributes([
            'hidden' => true,
        ]);
    }
}
```

`withAttributes`方法将使用给定属性将`where`条件添加到查询中，并且还将给定属性添加到通过范围创建的任何模型中：

```php
$draft = Post::draft()->create(['title' => 'In Progress']);

$draft->hidden; // true
```

要指示`withAttributes`方法不向查询添加`where`条件，可以将`asConditions`参数设置为`false`：

```php
$query->withAttributes([
    'hidden' => true,
], asConditions: false);
```

<a name="after-query-callbacks"></a>
### 查询后回调

`afterQuery`方法允许您注册一个闭包，在执行查询后将使用该闭包调用该闭包。这在[本地范围](#local-scopes)中特别有用，因为它允许范围修改它检索的模型：

```php
#[Scope]
protected function matching(Builder $query, string $term): void
{
    // Add a blog post excerpt property on each Post in the resulting collection...
    $query->whereFullText('body', $term)->afterQuery(function (Collection $posts) use ($term) {
        $posts->each(fn (Post $post) => $post->excerpt = Str::excerpt($post->body, $term));
    });
}
```

<a name="comparing-models"></a>
## 模型比较

有时您可能需要确定两个模型是否“相同”。 `is`和`isNot`方法可用于快速验证两个模型是否具有相同的主键、表和数据库连接：

```php
if ($post->is($anotherPost)) {
    // ...
}

if ($post->isNot($anotherPost)) {
    // ...
}
```

使用`belongsTo`、`hasOne`、`morphTo`、`morphOne` [关系](/docs/{{version}}/eloquent-relationships)时，也可以使用`is`、`isNot`方法。当您想要比较相关模型而不发出查询来检索该模型时，此方法特别有用：

```php
if ($post->author()->is($user)) {
    // ...
}
```

<a name="events"></a>
## 事件

> [!NOTE]
> 想要将您的Eloquent事件直接广播到您的客户端应用程序吗？查看Laravel的[模型事件广播](/docs/{{version}}/broadcasting#model-broadcasting)。

Eloquent模型调度多个事件，允许您钩子模型生命周期中的以下时刻：`retrieved`、`creating`、`created`、`updating`、`updated`、`saving`、`saved`、`deleting`、`deleted`、`trashed`、`forceDeleting`、`forceDeleted`、`restoring`、`restored`和`replicating`。

当从数据库检索现有模型时，将调度`retrieved`事件。当第一次保存新模型时，将调度`creating`和`created`事件。当修改现有模型并调用`save`方法时，将调度`updating`/`updated`事件。当创建或更新模型时，即使模型的属性尚未更改，也会调度`saving`/`saved`事件。以`-ing`结尾的事件名称在对模型的任何更改持久化之前调度，而以`-ed`结尾的事件在对模型的更改持久化之后调度。

要开始监听模型事件，请在Eloquent模型上定义`$dispatchesEvents`属性。此属性将Eloquent模型生命周期的各个点映射到您自己的[事件类](/docs/{{version}}/events)。每个模型事件类应该期望通过其构造函数接收受影响模型的实例：

```php
<?php

namespace App\Models;

use App\Events\UserDeleted;
use App\Events\UserSaved;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * The event map for the model.
     *
     * @var array<string, string>
     */
    protected $dispatchesEvents = [
        'saved' => UserSaved::class,
        'deleted' => UserDeleted::class,
    ];
}
```

定义并映射Eloquent事件后，您可以使用[事件监听器](/docs/{{version}}/events#defining-listeners)来处理事件。

> [!WARNING]
> 当通过Eloquent发出批量更新或删除查询时，不会为受影响的模型调度`saved`、`updated`、`deleting`和`deleted`模型事件。这是因为在执行批量更新或删除时永远不会实际检索模型。

<a name="events-using-closures"></a>
### 使用闭包

您可以注册在分派各种模型事件时执行的闭包，而不是使用自定义事件类。通常，您应该在模型的`booted`方法中注册这些闭包：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * The "booted" method of the model.
     */
    protected static function booted(): void
    {
        static::created(function (User $user) {
            // ...
        });
    }
}
```

如果需要，您可以在注册模型事件时使用[可排队的匿名事件监听器](/docs/{{version}}/events#queueable-anonymous-event-listeners)。这将指示Laravel使用应用程序的[队列](/docs/{{version}}/queues)在后台执行模型事件监听器：

```php
use function Illuminate\Events\queueable;

static::created(queueable(function (User $user) {
    // ...
}));
```

<a name="observers"></a>
### 观察员

<a name="defining-observers"></a>
#### 定义观察者

如果您正在监听给定模型上的许多事件，则可以使用观察者将所有监听器分组到一个类中。观察者类的方法名称反映了您希望监听的Eloquent个事件。这些方法中的每一个都接收受影响的模型作为其唯一的参数。 `make:observer` Artisan命令是创建新观察者类最简单的方法：

```shell
php artisan make:observer UserObserver --model=User
```

该命令会将新观察者放置在您的`app/Observers`目录中。如果该目录不存在，Artisan将为您创建该目录。您的新观察者将如下所示：

```php
<?php

namespace App\Observers;

use App\Models\User;

class UserObserver
{
    /**
     * Handle the User "created" event.
     */
    public function created(User $user): void
    {
        // ...
    }

    /**
     * Handle the User "updated" event.
     */
    public function updated(User $user): void
    {
        // ...
    }

    /**
     * Handle the User "deleted" event.
     */
    public function deleted(User $user): void
    {
        // ...
    }

    /**
     * Handle the User "restored" event.
     */
    public function restored(User $user): void
    {
        // ...
    }

    /**
     * Handle the User "forceDeleted" event.
     */
    public function forceDeleted(User $user): void
    {
        // ...
    }
}
```

要注册观察者，可以在对应的模型上放置`ObservedBy`属性：

```php
use App\Observers\UserObserver;
use Illuminate\Database\Eloquent\Attributes\ObservedBy;

#[ObservedBy([UserObserver::class])]
class User extends Authenticatable
{
    //
}
```

或者，您可以通过在您想要观察的模型上调用`observe`方法来手动注册观察者。您可以在应用程序的`AppServiceProvider`类的`boot`方法中注册观察者：

```php
use App\Models\User;
use App\Observers\UserObserver;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    User::observe(UserObserver::class);
}
```

> [!NOTE]
> 观察者还可以监听其他事件，例如`saving`和`retrieved`。这些事件在[事件](#events)文档中进行了描述。

<a name="observers-and-database-transactions"></a>
#### 观察者和数据库事务

当在数据库事务中创建模型时，您可能希望指示观察者仅在提交数据库事务后执行其事件处理函数。您可以通过在观察者上实现`ShouldHandleEventsAfterCommit`接口来实现这一点。如果数据库事务未在进行中，事件处理函数将立即执行：

```php
<?php

namespace App\Observers;

use App\Models\User;
use Illuminate\Contracts\Events\ShouldHandleEventsAfterCommit;

class UserObserver implements ShouldHandleEventsAfterCommit
{
    /**
     * Handle the User "created" event.
     */
    public function created(User $user): void
    {
        // ...
    }
}
```

<a name="muting-events"></a>
### 禁用事件

您有时可能需要暂时“静音”模型触发的所有事件。您可以使用`withoutEvents`方法来实现这一点。 `withoutEvents`方法接受闭包作为其唯一参数。在这个闭包内执行的任何代码都不会调度模型事件，闭包返回的任何值都将由`withoutEvents`方法返回：

```php
use App\Models\User;

$user = User::withoutEvents(function () {
    User::findOrFail(1)->delete();

    return User::find(2);
});
```

<a name="saving-a-single-model-without-events"></a>
#### 保存没有事件的单个模型

有时您可能希望“保存”给定模型而不分派任何事件。您可以使用`saveQuietly`方法来完成此操作：

```php
$user = User::findOrFail(1);

$user->name = 'Victoria Faith';

$user->saveQuietly();
```

您还可以“更新”、“删除”、“软删除”、“恢复”和“复制”给定模型而不分派任何事件：

```php
$user->deleteQuietly();
$user->forceDeleteQuietly();
$user->restoreQuietly();
```
