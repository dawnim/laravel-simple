# 缓存

- [简介](#introduction)
- [配置](#configuration)
    - [驱动程序先决条件](#driver-prerequisites)
- [缓存使用情况](#cache-usage)
    - [获取缓存实例](#obtaining-a-cache-instance)
    - [从缓存中检索项目](#retrieving-items-from-the-cache)
    - [在缓存中存储项目](#storing-items-in-the-cache)
    - [延长物品的使用寿命](#extending-item-lifetime)
    - [从缓存中删除项目](#removing-items-from-the-cache)
    - [缓存记忆化](#cache-memoization)
    - [缓存助手](#the-cache-helper)
- [缓存标签](#cache-tags)
    - [存储标记的缓存项目](#storing-tagged-cache-items)
    - [访问标记的缓存项](#accessing-tagged-cache-items)
    - [删除标记的缓存项目](#removing-tagged-cache-items)
- [原子锁](#atomic-locks)
    - [管理锁](#managing-locks)
    - [跨进程管理锁](#managing-locks-across-processes)
    - [清爽的锁](#refreshing-locks)
    - [并发限制](#concurrency-limiting)
- [缓存故障转移](#cache-failover)
- [添加自定义缓存驱动程序](#adding-custom-cache-drivers)
    - [编写驱动程序](#writing-the-driver)
    - [注册驱动程序](#registering-the-driver)
- [事件](#events)

<a name="introduction"></a>
## 简介

应用程序执行的某些数据检索或处理任务可能是 CPU 密集型的，或者需要几秒钟才能完成。在这种情况下，通常会将检索到的数据缓存一段时间，以便在后续请求相同数据时可以快速检索该数据。缓存的数据通常存储在非常快的数据存储中，例如[内存缓存](https://memcached.org)或[Redis](https://redis.io)。

值得庆幸的是，Laravel为各种缓存后端提供了一个富有表现力的统一 API，使您能够利用其极快的数据检索速度并加快您的 Web 应用程序的速度。

<a name="configuration"></a>
## 配置

您的应用程序的缓存配置文件位于`config/cache.php`。在此文件中，您可以指定您希望在整个应用程序中默认使用的缓存存储。 Laravel支持流行的缓存后端，如[内存缓存](https://memcached.org)、[Redis](https://redis.io)、[动态数据库](https://aws.amazon.com/dynamodb)、关系数据库和开箱即用的文件系统磁盘。此外，还提供基于文件的缓存驱动程序，而`array`和`null`缓存驱动程序为您的自动化测试提供了方便的缓存后端。

缓存配置文件还包含您可以查看的各种其他选项。默认情况下，Laravel配置为使用`database`缓存驱动程序，该驱动程序将序列化的缓存对象存储在应用程序的数据库中。

<a name="driver-prerequisites"></a>
### 驱动程序先决条件

<a name="prerequisites-database"></a>
#### 数据库

当使用`database`缓存驱动时，您将需要一个数据库表来包含缓存数据。通常，这包含在Laravel的默认`0001_01_01_000001_create_cache_table.php` [数据库迁移](/docs/{{version}}/migrations)中；但是，如果您的应用程序不包含此迁移，您可以使用`make:cache-table` Artisan命令来创建它：

```shell
php artisan make:cache-table

php artisan migrate
```

<a name="memcached"></a>
#### 内存缓存

使用Memcached驱动需要安装[Memcached PECL 包](https://pecl.php.net/package/memcached)。您可以在`config/cache.php`配置文件中列出您所有的Memcached服务器。该文件已包含`memcached.servers`条目以帮助您入门：

```php
'memcached' => [
    // ...

    'servers' => [
        [
            'host' => env('MEMCACHED_HOST', '127.0.0.1'),
            'port' => env('MEMCACHED_PORT', 11211),
            'weight' => 100,
        ],
    ],
],
```

如果需要，可以将`host`选项设置为 UNIX 套接字路径。如果这样做，`port`选项应设置为`0`：

```php
'memcached' => [
    // ...

    'servers' => [
        [
            'host' => '/var/run/memcached/memcached.sock',
            'port' => 0,
            'weight' => 100
        ],
    ],
],
```

<a name="redis"></a>
#### Redis

在使用Laravel的Redis缓存之前，您需要通过PECL安装PhpRedisPHP扩展或通过Composer安装`predis/predis`包。 [Laravel Sail](/docs/{{version}}/sail)已经包含此扩展。另外，[Laravel Cloud](https://cloud.laravel.com)、[Laravel 锻造](https://forge.laravel.com)等官方Laravel应用平台都默认安装了PhpRedis扩展。

有关配置Redis的更多信息，请参阅其[Laravel 文档页](/docs/{{version}}/redis#configuration)。

<a name="storage"></a>
#### 存储

`storage`缓存驱动程序允许您将缓存值存储在任何应用程序配置的[文件系统磁盘](/docs/{{version}}/filesystem)上。当您想要使用现有磁盘（例如 S3 磁盘）作为键/值缓存存储时，这会很有用：

```php
'storage' => [
    'driver' => 'storage',
    'disk' => env('CACHE_STORAGE_DISK'),
    'path' => env('CACHE_STORAGE_PATH', 'framework/cache/data'),
],
```

<a name="dynamodb"></a>
#### 动态数据库

在使用[动态数据库](https://aws.amazon.com/dynamodb)缓存驱动程序之前，您必须创建一个DynamoDB表来存储所有缓存数据。通常，该表应命名为`cache`。但是，您应该根据`cache`配置文件中`stores.dynamodb.table`配置值的值来命名表。表名也可以通过`DYNAMODB_CACHE_TABLE`环境变量设置。

该表还应该有一个字符串分区键，其名称与应用程序的`cache`配置文件中的`stores.dynamodb.attributes.key`配置项的值相对应。默认情况下，分区键应命名为`key`。

通常，DynamoDB 不会主动从表中删除过期项目。因此，你应该在桌子上[启用生存时间 (TTL)](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html)。配置表的TTL设置时，应将TTL属性名称设置为`expires_at`。

接下来，安装 AWS SDK，以便您的Laravel应用程序可以与 DynamoDB 通信：

```shell
composer require aws/aws-sdk-php
```

此外，您应确保为 DynamoDB 缓存存储配置选项提供值。通常这些选项，例如`AWS_ACCESS_KEY_ID`和`AWS_SECRET_ACCESS_KEY`，应该在应用程序的`.env`配置文件中定义：

```php
'dynamodb' => [
    'driver' => 'dynamodb',
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'table' => env('DYNAMODB_CACHE_TABLE', 'cache'),
    'endpoint' => env('DYNAMODB_ENDPOINT'),
],
```

<a name="mongodb"></a>
#### MongoDB

如果您使用的是 MongoDB，官方`mongodb/laravel-mongodb`包提供了`mongodb`缓存驱动程序，可以使用`mongodb`数据库连接进行配置。 MongoDB支持TTL索引，可以用来自动清除过期的缓存项。

有关配置MongoDB的更多信息，请参阅MongoDB[缓存和锁文档](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/cache/)。

<a name="cache-usage"></a>
## 缓存使用情况

<a name="obtaining-a-cache-instance"></a>
### 获取缓存实例

要获取缓存存储实例，您可以使用`Cache`门面，这是我们将在整个文档中使用的。 `Cache`门面提供了对Laravel缓存契约底层实现的便捷、简洁的访问：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\Cache;

class UserController extends Controller
{
    /**
     * Show a list of all users of the application.
     */
    public function index(): array
    {
        $value = Cache::get('key');

        return [
            // ...
        ];
    }
}
```

<a name="accessing-multiple-cache-stores"></a>
#### 访问多个缓存存储

使用`Cache`门面，您可以通过`store`方法访问各种缓存存储。传递给`store`方法的密钥应该对应于`cache`配置文件中`stores`配置数组中列出的存储后端之一：

```php
$value = Cache::store('file')->get('foo');

Cache::store('redis')->put('bar', 'baz', 600); // 10 Minutes
```

<a name="retrieving-items-from-the-cache"></a>
### 从缓存中检索项目

`Cache`门面的`get`方法用于从缓存中检索项目。如果缓存中不存在该项，则返回`null`。如果您愿意，您可以将第二个参数传递给`get`方法，指定您希望在该项目不存在时返回的默认值：

```php
$value = Cache::get('key');

$value = Cache::get('key', 'default');
```

您甚至可以传递一个闭包作为默认值。如果指定的项在缓存中不存在，则返回闭包的结果。传递闭包允许您推迟从数据库或其他外部服务检索默认值：

```php
$value = Cache::get('key', function () {
    return DB::table(/* ... */)->get();
});
```

<a name="determining-item-existence"></a>
#### 确定项目是否存在

`has`方法可用于确定缓存中是否存在某个项目。如果该项存在但其值为`null`，该方法也会返回`false`：

```php
if (Cache::has('key')) {
    // ...
}
```

<a name="incrementing-decrementing-values"></a>
#### 递增/递减值

`increment`和`decrement`方法可用于调整缓存中整数项的值。这两种方法都接受一个可选的第二个参数，指示增加或减少项目值的量：

```php
// Initialize the value if it does not exist...
Cache::add('key', 0, now()->plus(hours: 4));

// Increment or decrement the value...
Cache::increment('key');
Cache::increment('key', $amount);
Cache::decrement('key');
Cache::decrement('key', $amount);
```

<a name="retrieve-store"></a>
#### 检索和存储

有时您可能希望从缓存中检索项目，但如果请求的项目不存在，也存储默认值。例如，您可能希望从缓存中检索所有用户，或者如果用户不存在，则从数据库中检索它们并将其添加到缓存中。您可以使用`Cache::remember`方法来完成此操作：

```php
$value = Cache::remember('users', $seconds, function () {
    return DB::table('users')->get();
});
```

如果缓存中不存在该项，则将执行传递给`remember`方法的闭包，并将其结果放入缓存中。

如果你需要知道该项目是否是从缓存中检索的，而不是通过执行给定的闭包，你可以使用`rememberWithWarmth`方法。此方法返回一个包含缓存值的数组和一个布尔值，指示该项目是否是“warm”，这意味着它是从缓存中检索的并且未从闭包中解析：

```php
[$value, $warm] = Cache::rememberWithWarmth('users', $seconds, function () {
    return DB::table('users')->get();
});
```

你可以使用`rememberForever`方法从缓存中检索一个项目，或者如果它不存在则永久存储它：

```php
$value = Cache::rememberForever('users', function () {
    return DB::table('users')->get();
});
```

<a name="swr"></a>
#### 重新验证时已过时

使用`Cache::remember`方法时，如果缓存值已过期，部分用户可能会遇到响应速度慢的情况。对于某些类型的数据，在后台重新计算缓存值时允许提供部分过时的数据可能会很有用，从而防止某些用户在计算缓存值时遇到响应时间缓慢的情况。这通常被称为“stale-while-revalidate”模式，`Cache::flexible`方法提供了该模式的实现。

灵活的方法接受一个数组，该数组指定缓存值被视为“新鲜”的时间以及何时变为“陈旧”。数组中的第一个值表示缓存被视为新鲜的秒数，而第二个值定义在需要重新计算之前缓存可以作为陈旧数据提供的时间。

如果在刷新期间（第一个值之前）发出请求，则立即返回缓存，无需重新计算。如果在过时期间（两个值之间）发出请求，则向用户提供过时值，并在响应发送给用户后注册[延迟函数](/docs/{{version}}/helpers#deferred-functions)以刷新缓存值。如果在第二个值之后发出请求，则认为缓存已过期，并立即重新计算该值，这可能会导致用户响应变慢：

```php
$value = Cache::flexible('users', [5, 10], function () {
    return DB::table('users')->get();
});
```

<a name="retrieve-delete"></a>
#### 检索和删除

如果您需要从缓存中检索某个项目然后删除该项目，可以使用`pull`方法。与`get`方法一样，如果缓存中不存在该项目，则返回`null`：

```php
$value = Cache::pull('key');

$value = Cache::pull('key', 'default');
```

<a name="storing-items-in-the-cache"></a>
### 在缓存中存储项目

您可以在`Cache`门面上使用`put`方法将项目存储在缓存中：

```php
Cache::put('key', 'value', $seconds = 10);
```

如果不将存储时间传递给`put`方法，则该项目将无限期存储：

```php
Cache::put('key', 'value');
```

除了以整数形式传递秒数之外，您还可以传递一个代表缓存项所需过期时间的`DateTime`实例：

```php
Cache::put('key', 'value', now()->plus(minutes: 10));
```

<a name="store-if-not-present"></a>
#### 如果不存在则存储

`add`方法只会将项目添加到缓存（如果缓存存储中尚不存在该项目）。如果该项目确实被添加到缓存中，该方法将返回`true`。否则，该方法将返回`false`。 `add`方法是一个原子操作：

```php
Cache::add('key', 'value', $seconds);
```

<a name="extending-item-lifetime"></a>
### 延长物品的使用寿命

`touch`方法允许您延长现有缓存项的生命周期（TTL）。如果缓存项存在且过期时间成功延长，`touch`方法将返回`true`。如果缓存中不存在该项，该方法将返回`false`：

```php
Cache::touch('key', 3600);
```

您可以提供`DateTimeInterface`、`DateInterval`或`Carbon`实例来指定确切的过期时间：

```php
Cache::touch('key', now()->addHours(2));
```

<a name="storing-items-forever"></a>
#### 永久存储物品

`forever`方法可用于将项目永久存储在缓存中。由于这些项目不会过期，因此必须使用`forget`方法手动将它们从缓存中删除：

```php
Cache::forever('key', 'value');
```

> [!NOTE]
> 如果您使用 Memcached 驱动程序，当缓存达到其大小限制时，“永久”存储的项目可能会被删除。

<a name="removing-items-from-the-cache"></a>
### 从缓存中删除项目

您可以使用`forget`方法从缓存中删除项目：

```php
Cache::forget('key');
```

您还可以通过提供零或负数的过期秒数来删除项目：

```php
Cache::put('key', 'value', 0);

Cache::put('key', 'value', -5);
```

您可以使用`flush`方法清除整个缓存：

```php
Cache::flush();
```

您可以使用`flushLocks`方法清除缓存中的所有原子锁：

```php
Cache::flushLocks();
```

> [!WARNING]
> 刷新缓存不尊重您配置的缓存“前缀”，并且将从缓存中删除所有条目。清除其他应用程序共享的缓存时请仔细考虑这一点。

<a name="cache-memoization"></a>
### 缓存记忆化

Laravel的`memo`缓存驱动程序允许您在单个请求或任务执行期间将解析的缓存值临时存储在内存中。这可以防止在同一执行中重复缓存命中，从而显着提高性能。

要使用记忆缓存，请调用`memo`方法：

```php
use Illuminate\Support\Facades\Cache;

$value = Cache::memo()->get('key');
```

`memo`方法可以选择接受缓存存储的名称，该名称指定记忆驱动程序将装饰的底层缓存存储：

```php
// Using the default cache store...
$value = Cache::memo()->get('key');

// Using the Redis cache store...
$value = Cache::memo('redis')->get('key');
```

对给定键的第一个`get`调用将从缓存存储中检索值，但同一请求或任务中的后续调用将从内存中检索值：

```php
// Hits the cache...
$value = Cache::memo()->get('key');

// Does not hit the cache, returns memoized value...
$value = Cache::memo()->get('key');
```

当调用修改缓存值的方法（如`put`、`increment`、`remember`等）时，记忆缓存会自动忘记记忆值，并将变异方法调用委托给底层缓存存储：

```php
Cache::memo()->put('name', 'Taylor'); // Writes to underlying cache...
Cache::memo()->get('name');           // Hits underlying cache...
Cache::memo()->get('name');           // Memoized, does not hit cache...

Cache::memo()->put('name', 'Tim');    // Forgets memoized value, writes new value...
Cache::memo()->get('name');           // Hits underlying cache again...
```

<a name="the-cache-helper"></a>
### 缓存助手

除了使用`Cache`门面之外，您还可以使用全局`cache`函数通过缓存检索和存储数据。当使用单个字符串参数调用`cache`函数时，它将返回给定键的值：

```php
$value = cache('key');
```

如果您向函数提供键/值对数组和过期时间，它将在指定的时间内将值存储在缓存中：

```php
cache(['key' => 'value'], $seconds);

cache(['key' => 'value'], now()->plus(minutes: 10));
```

当不带任何参数调用`cache`函数时，它返回`Illuminate\Contracts\Cache\Factory`实现的实例，允许您调用其他缓存方法：

```php
cache()->remember('users', $seconds, function () {
    return DB::table('users')->get();
});
```

> [!NOTE]
> 当测试对全局`cache`函数的调用时，您可以像使用[测试门面](/docs/{{version}}/mocking#mocking-facades)一样使用`Cache::shouldReceive`方法。

<a name="cache-tags"></a>
## 缓存标签

> [!WARNING]
> 使用`file`、`dynamodb`、`database`、`storage`缓存驱动时，不支持缓存标签。

<a name="storing-tagged-cache-items"></a>
### 存储标记的缓存项目

缓存标签允许您标记缓存中的相关项目，然后刷新已分配给定标签的所有缓存值。您可以通过传入有序的标签名称数组来访问带标签的缓存。例如，让我们访问一个标记的缓存并将`put`一个值放入缓存中：

```php
use Illuminate\Support\Facades\Cache;

Cache::tags(['people', 'artists'])->put('John', $john, $seconds);
Cache::tags(['people', 'authors'])->put('Anne', $anne, $seconds);
```

<a name="accessing-tagged-cache-items"></a>
### 访问标记的缓存项

如果不提供用于存储值的标签，则可能无法访问通过标签存储的项目。要检索带标签的缓存项，请将相同的有序标签列表传递给`tags`方法，然后使用要检索的键调用`get`方法：

```php
$john = Cache::tags(['people', 'artists'])->get('John');

$anne = Cache::tags(['people', 'authors'])->get('Anne');
```

<a name="removing-tagged-cache-items"></a>
### 删除标记的缓存项目

您可以刷新分配有标签或标签列表的所有项目。例如，以下代码将删除所有标记有`people`、`authors`或两者的缓存。因此，`Anne`和`John`都会从缓存中删除：

```php
Cache::tags(['people', 'authors'])->flush();
```

相反，下面的代码只会删除标记为`authors`的缓存值，因此`Anne`将被删除，但不会删除`John`：

```php
Cache::tags('authors')->flush();
```

<a name="atomic-locks"></a>
## 原子锁

> [!WARNING]
> 要利用此功能，您的应用程序必须使用`memcached`、`redis`、`dynamodb`、`database`、`file`或`array`缓存驱动程序作为应用程序的默认缓存驱动程序。此外，所有服务器必须与同一中央缓存服务器通信。

<a name="managing-locks"></a>
### 管理锁

原子锁允许操作分布式锁，而无需担心竞争条件。例如，[Laravel Cloud](https://cloud.laravel.com)使用原子锁来确保服务器上一次只有一个远程任务正在执行。您可以使用`Cache::lock`方法创建和管理锁：

```php
use Illuminate\Support\Facades\Cache;

$lock = Cache::lock('foo', 10);

if ($lock->get()) {
    // Lock acquired for 10 seconds...

    $lock->release();
}
```

`get`方法也接受闭包。执行关闭后，Laravel会自动释放锁：

```php
Cache::lock('foo', 10)->get(function () {
    // Lock acquired for 10 seconds and automatically released...
});
```

如果您请求时锁不可用，您可以指示Laravel等待指定的秒数。如果在指定时限内无法获取锁，则会抛出`Illuminate\Contracts\Cache\LockTimeoutException`：

```php
use Illuminate\Contracts\Cache\LockTimeoutException;

$lock = Cache::lock('foo', 10);

try {
    $lock->block(5);

    // Lock acquired after waiting a maximum of 5 seconds...
} catch (LockTimeoutException $e) {
    // Unable to acquire lock...
} finally {
    $lock->release();
}
```

上面的例子可以通过向`block`方法传递一个闭包来简化。当将闭包传递给此方法时，Laravel将尝试在指定的秒数内获取锁，并在执行闭包后自动释放锁：

```php
Cache::lock('foo', 10)->block(5, function () {
    // Lock acquired for 10 seconds after waiting a maximum of 5 seconds...
});
```

<a name="managing-locks-across-processes"></a>
### 跨进程管理锁

有时，您可能希望在一个进程中获取锁并在另一进程中释放它。例如，您可能在 Web 请求期间获取锁定，并希望在由该请求触发的队列任务结束时释放锁定。在这种情况下，您应该将锁的作用域“所有者令牌”传递给队列任务，以便任务可以使用给定令牌重新实例化锁。

在下面的示例中，如果成功获取锁，我们将分派队列任务。另外，我们将通过锁的`owner`方法将锁的所有者令牌传递给队列任务：

```php
$podcast = Podcast::find($id);

$lock = Cache::lock('processing', 120);

if ($lock->get()) {
    ProcessPodcast::dispatch($podcast, $lock->owner());
}
```

在我们应用程序的`ProcessPodcast`任务中，我们可以使用所有者令牌恢复和释放锁定：

```php
Cache::restoreLock('processing', $this->owner)->release();
```

如果你想释放一个锁而不尊重它当前的所有者，你可以使用`forceRelease`方法：

```php
Cache::lock('processing')->forceRelease();
```

<a name="refreshing-locks"></a>
### 清爽的锁

如果您需要延长当前拥有的锁的有效期，可以使用`refresh`方法。如果未提供秒数，则将使用锁定的原始持续时间。这对于长时间运行的操作非常有用，在这些操作中，您更喜欢获取短锁并定期扩展它，而不是获取具有很长过期时间的锁：

```php
$lock = Cache::lock('generate-reports', 60);

if ($lock->get()) {
    foreach ($reports as $report) {
        $report->generate();

        // Extend the lock for another 60 seconds...
        $lock->refresh();
    }

    $lock->release();
}
```

<a name="concurrency-limiting"></a>
### 并发限制

Laravel的原子锁功能还提供了几种限制闭包并发执行的方法。当您只想允许在您的基础设施中运行一个实例时，请使用`withoutOverlapping`：

```php
Cache::withoutOverlapping('foo', function () {
    // Lock acquired after waiting a maximum of 10 seconds...
});
```

默认情况下，锁会一直保持到闭包执行完毕，并且该方法最多等待 10 秒来获取锁。您可以使用其他参数自定义这些值：

```php
Cache::withoutOverlapping('foo', function () {
    // Lock acquired for 120 seconds after waiting a maximum of 5 seconds...
}, lockFor: 120, waitFor: 5);
```

如果在指定的等待时间内无法获取锁，则会抛出`Illuminate\Contracts\Cache\LockTimeoutException`。

如果想要控制并行度，可以使用`funnel`方法设置最大并发执行数。 `funnel`方法适用于任何支持锁的缓存驱动程序：

```php
Cache::funnel('foo')
    ->limit(3)
    ->releaseAfter(60)
    ->block(10)
    ->then(function () {
        // Concurrency lock acquired...
    }, function () {
        // Could not acquire concurrency lock...
    });
```

`funnel`键标识被限制的资源。 `limit`方法定义最大并发执行数。 `releaseAfter`方法在自动释放获取的槽位之前设置一个以秒为单位的安全超时。 `block`方法设置等待可用槽的秒数。

如果您更喜欢通过异常处理超时而不是提供失败闭包，则可以省略第二个闭包。如果在指定的等待时间内无法获取锁，则会抛出`Illuminate\Cache\Limiters\LimiterTimeoutException`：

```php
use Illuminate\Cache\Limiters\LimiterTimeoutException;

try {
    Cache::funnel('foo')
        ->limit(3)
        ->releaseAfter(60)
        ->block(10)
        ->then(function () {
            // Concurrency lock acquired...
        });
} catch (LimiterTimeoutException $e) {
    // Unable to acquire concurrency lock...
}
```

如果您想使用特定的缓存存储作为并发限制器，您可以在所需的存储上调用`funnel`方法：

```php
Cache::store('redis')->funnel('foo')
    ->limit(3)
    ->block(10)
    ->then(function () {
        // Concurrency lock acquired using the "redis" store...
    });
```

> [!NOTE]
> `funnel`方法要求缓存存储实现`Illuminate\Contracts\Cache\LockProvider`接口。如果您尝试将`funnel`与不支持锁的缓存存储一起使用，则会抛出`BadMethodCallException`。

<a name="cache-failover"></a>
## 缓存故障转移

`failover`缓存驱动程序在与缓存交互时提供自动故障转移功能。如果`failover`存储的主缓存存储因任何原因发生故障，Laravel将自动尝试使用列表中下一个配置的存储。这对于确保缓存可靠性至关重要的生产环境中的高可用性特别有用。

要配置故障转移缓存存储，请指定`failover`驱动程序并提供要按顺序尝试的存储名称数组。默认情况下，Laravel在应用程序的`config/cache.php`配置文件中包含示例故障转移配置：

```php
'failover' => [
    'driver' => 'failover',
    'stores' => [
        'database',
        'array',
    ],
],
```

配置使用`failover`驱动程序的存储后，您需要在应用程序的`.env`文件中将故障转移存储设置为默认缓存存储，以使用故障转移功能：

```ini
CACHE_STORE=failover
```

当缓存存储操作失败并激活故障转移时，Laravel将调度`Illuminate\Cache\Events\CacheFailedOver`事件，允许您报告或记录缓存存储失败。

<a name="adding-custom-cache-drivers"></a>
## 添加自定义缓存驱动程序

<a name="writing-the-driver"></a>
### 编写驱动程序

要创建我们的自定义缓存驱动程序，我们首先需要实现`Illuminate\Contracts\Cache\Store` [契约](/docs/{{version}}/contracts)。因此，MongoDB 缓存实现可能如下所示：

```php
<?php

namespace App\Extensions;

use Illuminate\Contracts\Cache\Store;

class MongoStore implements Store
{
    public function get($key) {}
    public function many(array $keys) {}
    public function put($key, $value, $seconds) {}
    public function putMany(array $values, $seconds) {}
    public function increment($key, $value = 1) {}
    public function decrement($key, $value = 1) {}
    public function forever($key, $value) {}
    public function touch($key, $seconds) {}
    public function forget($key) {}
    public function flush() {}
    public function getPrefix() {}
}
```

我们只需要使用 MongoDB 连接来实现这些方法。有关如何实现这些方法的示例，请查看[Laravel 框架源码](https://github.com/laravel/framework)中的`Illuminate\Cache\MemcachedStore`。一旦我们的实现完成，我们就可以通过调用`Cache`facade的`extend`方法来完成我们的自定义驱动注册：

```php
Cache::extend('mongo', function (Application $app) {
    return Cache::repository(new MongoStore);
});
```

> [!NOTE]
> 如果您想知道将自定义缓存驱动程序代码放在哪里，您可以在`app`目录中创建一个`Extensions`命名空间。但是，请记住，Laravel没有严格的申请结构，您可以根据自己的喜好自由组织您的申请。

<a name="registering-the-driver"></a>
### 注册驱动程序

为了使用Laravel注册自定义缓存驱动程序，我们将在`Cache`门面上使用`extend`方法。由于其他服务提供商可能会尝试在其`boot`方法中读取缓存的值，因此我们将在`booting`回调中注册我们的自定义驱动程序。通过使用`booting`回调，我们可以确保在我们应用程序的服务提供者上调用`boot`方法之前，但在所有服务提供者上调用`register`方法之后注册自定义驱动程序。我们将在应用程序的`App\Providers\AppServiceProvider`类的`register`方法中注册`booting`回调：

```php
<?php

namespace App\Providers;

use App\Extensions\MongoStore;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        $this->app->booting(function () {
             Cache::extend('mongo', function (Application $app) {
                 return Cache::repository(new MongoStore);
             });
         });
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        // ...
    }
}
```

传递给`extend`方法的第一个参数是驱动程序的名称。这将对应你的`config/cache.php`配置文件中的`driver`选项。第二个参数是一个应该返回`Illuminate\Cache\Repository`实例的闭包。闭包将传递一个`$app`实例，它是[服务容器](/docs/{{version}}/container)的实例。

注册您的扩展程序后，将应用程序的`config/cache.php`配置文件中的`CACHE_STORE`环境变量或`default`选项更新为您的扩展程序名称。

<a name="events"></a>
## 事件

要在每个缓存操作上执行代码，您可以监听缓存调度的各种[事件](/docs/{{version}}/events)：

<div class="overflow-auto">

| 事件名称                                      |
|-------------------------------------------------|
| `Illuminate\Cache\Events\CacheFlushed`          |
| `Illuminate\Cache\Events\CacheFlushing`         |
| `Illuminate\Cache\Events\CacheFlushFailed`      |
| `Illuminate\Cache\Events\CacheLocksFlushed`     |
| `Illuminate\Cache\Events\CacheLocksFlushing`    |
| `Illuminate\Cache\Events\CacheLocksFlushFailed` |
| `Illuminate\Cache\Events\CacheHit`              |
| `Illuminate\Cache\Events\CacheMissed`           |
| `Illuminate\Cache\Events\ForgettingKey`         |
| `Illuminate\Cache\Events\KeyForgetFailed`       |
| `Illuminate\Cache\Events\KeyForgotten`          |
| `Illuminate\Cache\Events\KeyWriteFailed`        |
| `Illuminate\Cache\Events\KeyWritten`            |
| `Illuminate\Cache\Events\RetrievingKey`         |
| `Illuminate\Cache\Events\RetrievingManyKeys`    |
| `Illuminate\Cache\Events\WritingKey`            |
| `Illuminate\Cache\Events\WritingManyKeys`       |

</div>

为了提高性能，您可以通过在应用程序的`config/cache.php`配置文件中将给定缓存存储的`events`配置选项设置为`false`来禁用缓存事件：

```php
'database' => [
    'driver' => 'database',
    // ...
    'events' => false,
],
```
