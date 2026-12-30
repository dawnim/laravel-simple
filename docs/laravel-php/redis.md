# Redis

- [简介](#introduction)
- [配置](#configuration)
    - [集群](#clusters)
    - [普雷迪斯](#predis)
    - [PHPRedis](#phpredis)
- [与 Redis 交互](#interacting-with-redis)
    - [事务](#transactions)
    - [流水线命令](#pipelining-commands)
- [发布/订阅](#pubsub)

<a name="introduction"></a>
## 简介

[Redis](https://redis.io)是一个开源的、先进的键值存储。它通常被称为数据结构服务器，因为键可以包含[字符串](https://redis.io/docs/latest/develop/data-types/strings/)、[哈希值](https://redis.io/docs/latest/develop/data-types/hashes/)、[列表](https://redis.io/docs/latest/develop/data-types/lists/)、[套](https://redis.io/docs/latest/develop/data-types/sets/)和[排序集](https://redis.io/docs/latest/develop/data-types/sorted-sets/)。

在Laravel中使用 Redis 前，建议通过 PECL 安装[PHPRedis](https://github.com/phpredis/phpredis) PHP扩展。相比用PHP编写的用户态扩展包，该扩展安装较复杂，但在大量使用 Redis 的应用中可能具有更好的性能。如果使用[Laravel Sail](/docs/{{version}}/sail)，应用的 Docker 容器中已预装此扩展。

如果您无法安装PhpRedis扩展，可以通过Composer安装`predis/predis`包。 Predis是一个完全用PHP编写的Redis客户端，不需要任何额外的扩展：

```shell
composer require predis/predis
```

<a name="configuration"></a>
## 配置

您可以通过`config/database.php`配置文件配置应用程序的Redis设置。在此文件中，您将看到一个`redis`数组，其中包含您的应用程序使用的 Redis 服务器：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    'options' => [
        'cluster' => env('REDIS_CLUSTER', 'redis'),
        'prefix' => env('REDIS_PREFIX', Str::slug((string) env('APP_NAME', 'laravel')).'-database-'),
    ],

    'default' => [
        'url' => env('REDIS_URL'),
        'host' => env('REDIS_HOST', '127.0.0.1'),
        'username' => env('REDIS_USERNAME'),
        'password' => env('REDIS_PASSWORD'),
        'port' => env('REDIS_PORT', '6379'),
        'database' => env('REDIS_DB', '0'),
    ],

    'cache' => [
        'url' => env('REDIS_URL'),
        'host' => env('REDIS_HOST', '127.0.0.1'),
        'username' => env('REDIS_USERNAME'),
        'password' => env('REDIS_PASSWORD'),
        'port' => env('REDIS_PORT', '6379'),
        'database' => env('REDIS_CACHE_DB', '1'),
    ],

],
```

配置文件中定义的每个 Redis 服务器都需要有名称、主机和端口，除非您定义单个 URL 来表示 Redis 连接：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    'options' => [
        'cluster' => env('REDIS_CLUSTER', 'redis'),
        'prefix' => env('REDIS_PREFIX', Str::slug((string) env('APP_NAME', 'laravel')).'-database-'),
    ],

    'default' => [
        'url' => 'tcp://127.0.0.1:6379?database=0',
    ],

    'cache' => [
        'url' => 'tls://user:password@127.0.0.1:6380?database=1',
    ],

],
```

<a name="key-prefixes"></a>
#### 关键前缀

使用 Redis 配置的`prefix`选项为存储在 Redis 中的每个键添加前缀Laravel。默认情况下，此前缀源自您的应用程序名称。如果同一应用程序的多个实例共享一个 Redis 服务器，例如托管在同一台计算机上的生产环境和临时环境，它们将使用相同的前缀并读取彼此的数据。例如，一个实例的队列工作进程可以处理由另一实例分派的任务。

为了避免这种情况，请使用`REDIS_PREFIX`环境变量为每个实例赋予唯一的前缀，或者使用`REDIS_DB`和`REDIS_CACHE_DB`环境变量将每个实例指向自己的Redis数据库：

```ini
REDIS_PREFIX=laravel-staging-database-
```

如果您的应用程序使用[Horizon](/docs/{{version}}/horizon)，Horizon将其自己的数据存储在单独的前缀下，可以使用`HORIZON_PREFIX`环境变量进行配置。

> [!WARNING]
> 更改现有应用程序的前缀将导致忽略先前前缀下存储的所有队列任务和缓存值。

<a name="configuring-the-connection-scheme"></a>
#### 配置连接方案

默认情况下，Redis 客户端连接到您的 Redis 服务器时将使用`tcp`方案；但是，您可以通过在 Redis 服务器的配置数组中指定`scheme`配置选项来使用 TLS / SSL 加密：

```php
'default' => [
    'scheme' => 'tls',
    'url' => env('REDIS_URL'),
    'host' => env('REDIS_HOST', '127.0.0.1'),
    'username' => env('REDIS_USERNAME'),
    'password' => env('REDIS_PASSWORD'),
    'port' => env('REDIS_PORT', '6379'),
    'database' => env('REDIS_DB', '0'),
],
```

<a name="clusters"></a>
### 集群

如果您的应用程序正在使用 Redis 服务器集群，您应该在 Redis 配置的`clusters`键中定义这些集群。默认情况下此配置键不存在，因此您需要在应用程序的`config/database.php`配置文件中创建它：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    'options' => [
        'cluster' => env('REDIS_CLUSTER', 'redis'),
        'prefix' => env('REDIS_PREFIX', Str::slug((string) env('APP_NAME', 'laravel')).'-database-'),
    ],

    'clusters' => [
        'default' => [
            [
                'url' => env('REDIS_URL'),
                'host' => env('REDIS_HOST', '127.0.0.1'),
                'username' => env('REDIS_USERNAME'),
                'password' => env('REDIS_PASSWORD'),
                'port' => env('REDIS_PORT', '6379'),
                'database' => env('REDIS_DB', '0'),
            ],
        ],
    ],

    // ...
],
```

默认情况下，Laravel将使用原生Redis集群，因为`options.cluster`配置值设置为`redis`。 Redis 集群是一个很好的默认选项，因为它可以优雅地处理故障转移。

Laravel使用Predis时还支持客户端分片。然而，客户端分片不处理故障转移；因此，它主要适用于可从另一个主数据存储获取的临时缓存数据。

如果您想使用客户端分片而不是原生 Redis 集群，您可以删除应用程序的`config/database.php`配置文件中的`options.cluster`配置值：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    'clusters' => [
        // ...
    ],

    // ...
],
```

<a name="predis"></a>
### 普雷迪斯

如果您希望应用程序通过 Predis 包与 Redis 交互，则应确保`REDIS_CLIENT`环境变量的值为`predis`：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'predis'),

    // ...
],
```

除了默认配置选项外，Predis 还支持可以为每个 Redis 服务器定义的附加[连接参数](https://github.com/nrk/predis/wiki/Connection-Parameters)。要利用这些附加配置选项，请将它们添加到应用程序的`config/database.php`配置文件中的 Redis 服务器配置中：

```php
'default' => [
    'url' => env('REDIS_URL'),
    'host' => env('REDIS_HOST', '127.0.0.1'),
    'username' => env('REDIS_USERNAME'),
    'password' => env('REDIS_PASSWORD'),
    'port' => env('REDIS_PORT', '6379'),
    'database' => env('REDIS_DB', '0'),
    'read_write_timeout' => 60,
],
```

<a name="phpredis"></a>
### PHPRedis

默认情况下，Laravel将使用PhpRedis扩展与Redis通信。 Laravel用于与 Redis 通信的客户端由`redis.client`配置选项的值决定，该值通常反映`REDIS_CLIENT`环境变量的值：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    // ...
],
```

除了默认的配置选项外，PhpRedis还支持以下附加连接参数：`name`、`persistent`、`persistent_id`、`prefix`、`read_timeout`、`retry_interval`、`max_retries`、`backoff_algorithm`、`backoff_base`、`backoff_cap`、`timeout`和`context`。您可以在`config/database.php`配置文件中将以下任何选项添加到您的 Redis 服务器配置中：

```php
'default' => [
    'url' => env('REDIS_URL'),
    'host' => env('REDIS_HOST', '127.0.0.1'),
    'username' => env('REDIS_USERNAME'),
    'password' => env('REDIS_PASSWORD'),
    'port' => env('REDIS_PORT', '6379'),
    'database' => env('REDIS_DB', '0'),
    'read_timeout' => 60,
    'context' => [
        // 'auth' => ['username', 'secret'],
        // 'stream' => ['verify_peer' => false],
    ],
],
```

<a name="retry-and-backoff-configuration"></a>
#### 重试和退避配置

`retry_interval`、`max_retries`、`backoff_algorithm`、`backoff_base`和`backoff_cap`选项可用于配置PhpRedis客户端应如何尝试重新连接到Redis服务器。支持以下退避算法：`default`、`decorrelated_jitter`、`equal_jitter`、`exponential`、`uniform`、`constant`：

```php
'default' => [
    'url' => env('REDIS_URL'),
    'host' => env('REDIS_HOST', '127.0.0.1'),
    'username' => env('REDIS_USERNAME'),
    'password' => env('REDIS_PASSWORD'),
    'port' => env('REDIS_PORT', '6379'),
    'database' => env('REDIS_DB', '0'),
    'max_retries' => env('REDIS_MAX_RETRIES', 3),
    'backoff_algorithm' => env('REDIS_BACKOFF_ALGORITHM', 'decorrelated_jitter'),
    'backoff_base' => env('REDIS_BACKOFF_BASE', 100),
    'backoff_cap' => env('REDIS_BACKOFF_CAP', 1000),
],
```

Laravel短暂连接失败后自动重试一次安全读取命令。您可以使用`command_retries`选项来配置所有Redis命令的重试次数：

```php
'default' => [
    // ...
    'command_retries' => env('REDIS_COMMAND_RETRIES', 0),
],
```

Predis 3.4.0 及更高版本通过`Retry`类支持内置重试和退避配置。您可以使用`max_retries`选项配置重试，并使用`retry`选项配置退避策略。 `retry`选项应该是由以下策略类之一作为键控的数组：`NoBackoff`、`EqualBackoff`或`ExponentialBackoff`：

```php
use Predis\Retry\Strategy\ExponentialBackoff;

'default' => [
    'url' => env('REDIS_URL'),
    // ...
    'retry' => [
        ExponentialBackoff::class => [
            env('REDIS_BACKOFF_BASE', 100),
            env('REDIS_BACKOFF_CAP', 1000),
            true, // Enable jitter...
        ],
    ],
    'max_retries' => env('REDIS_MAX_RETRIES', 3),
],
```

当 Predis 与 Redis 集群一起使用时，您可以在集群配置的`parameters`选项中定义重试配置：

```php
use Predis\Retry\Strategy\NoBackoff;

'clusters' => [
    'default' => [
        // ...
    ],
],

'options' => [
    'cluster' => env('REDIS_CLUSTER', 'redis'),
    'parameters' => [
        'retry' => [
            NoBackoff::class => [],
        ],
        'max_retries' => env('REDIS_MAX_RETRIES', 3),
    ],
],
```

<a name="unix-socket-connections"></a>
#### Unix 套接字连接

Redis 连接还可以配置为使用 Unix 套接字而不是 TCP。这可以消除与应用程序位于同一服务器上的 Redis 实例连接的 TCP 开销，从而提高性能。要将Redis配置为使用Unix套接字，请将`REDIS_HOST`环境变量设置为Redis套接字的路径，将`REDIS_PORT`环境变量设置为`0`：

```env
REDIS_HOST=/run/redis/redis.sock
REDIS_PORT=0
```

<a name="phpredis-serialization"></a>
#### PhpRedis 序列化和压缩

PhpRedis 扩展还可以配置为使用各种序列化器和压缩算法。这些算法可以通过 Redis 配置的`options`数组进行配置：

```php
'redis' => [

    'client' => env('REDIS_CLIENT', 'phpredis'),

    'options' => [
        'cluster' => env('REDIS_CLUSTER', 'redis'),
        'prefix' => env('REDIS_PREFIX', Str::slug((string) env('APP_NAME', 'laravel')).'-database-'),
        'serializer' => Redis::SERIALIZER_MSGPACK,
        'compression' => Redis::COMPRESSION_LZ4,
    ],

    // ...
],
```

目前支持的序列化器包括：`Redis::SERIALIZER_NONE`（默认）、`Redis::SERIALIZER_PHP`、`Redis::SERIALIZER_JSON`、`Redis::SERIALIZER_IGBINARY`、`Redis::SERIALIZER_MSGPACK`。

支持的压缩算法包括：`Redis::COMPRESSION_NONE`（默认）、`Redis::COMPRESSION_LZF`、`Redis::COMPRESSION_ZSTD`、`Redis::COMPRESSION_LZ4`。

<a name="interacting-with-redis"></a>
## 与 Redis 交互

您可以通过调用`Redis` [门面](/docs/{{version}}/facades)上的各种方法与Redis进行交互。 `Redis`门面支持动态方法，这意味着您可以调用门面上的任何[Redis命令](https://redis.io/commands)，命令将直接传递到Redis。在本例中，我们将通过调用`Redis`门面上的`get`方法来调用Redis`GET`命令：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\Redis;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show the profile for the given user.
     */
    public function show(string $id): View
    {
        return view('user.profile', [
            'user' => Redis::get('user:profile:'.$id)
        ]);
    }
}
```

如上所述，您可以在`Redis`门面调用任何Redis命令。 Laravel使用魔术方法将命令传递到Redis服务器。如果 Redis 命令需要参数，您应该将它们传递给门面的相应方法：

```php
use Illuminate\Support\Facades\Redis;

Redis::set('name', 'Taylor');

$values = Redis::lrange('names', 5, 10);
```

或者，您可以使用`Redis`门面的`command`方法将命令传递到服务器，该方法接受命令名称作为其第一个参数，并接受值数组作为其第二个参数：

```php
$values = Redis::command('lrange', ['name', 5, 10]);
```

<a name="using-multiple-redis-connections"></a>
#### 使用多个 Redis 连接

您的应用程序的`config/database.php`配置文件允许您定义多个Redis连接/服务器。您可以使用`Redis`门面的`connection`方法获取到特定Redis连接的连接：

```php
$redis = Redis::connection('connection-name');
```

要获取默认Redis连接的实例，您可以调用`connection`方法而不需要任何附加参数：

```php
$redis = Redis::connection();
```

<a name="transactions"></a>
### 事务

`Redis`门面的`transaction`方法为Redis的本机`MULTI`和`EXEC`命令提供了方便的包装。 `transaction`方法接受闭包作为其唯一参数。该闭包将接收一个 Redis 连接实例，并可以向该实例发出它想要的任何命令。闭包内发出的所有 Redis 命令都将在单个原子事务中执行：

```php
use Redis;
use Illuminate\Support\Facades;

Facades\Redis::transaction(function (Redis $redis) {
    $redis->incr('user_visits', 1);
    $redis->incr('total_visits', 1);
});
```

> [!WARNING]
> 定义 Redis 事务时，您不能从 Redis 连接中检索任何值。请记住，您的事务作为单个原子操作执行，并且该操作在整个闭包完成执行其命令之前不会执行。

#### 卢阿脚本

`eval`方法提供了另一种在单个原子操作中执行多个 Redis 命令的方法。然而，`eval`方法的优点是能够在该操作期间与 Redis 进行交互并检查 Redis 键值。 Redis脚本编写在[Lua编程语言](https://www.lua.org)中。

`eval`方法一开始可能有点吓人，但我们将探索一个基本示例来打破僵局。 `eval`方法需要几个参数。首先，您应该将 Lua 脚本（作为字符串）传递给该方法。其次，您应该传递与脚本交互的键的数量（作为整数）。第三，您应该传递这些键的名称。最后，您可以传递您需要在脚本中访问的任何其他附加参数。

在此示例中，我们将增加一个计数器，检查其新值，如果第一个计数器的值大于 5，则增加第二个计数器。最后，我们将返回第一个计数器的值：

```php
$value = Redis::eval(<<<'LUA'
    local counter = redis.call("incr", KEYS[1])

    if counter > 5 then
        redis.call("incr", KEYS[2])
    end

    return counter
LUA, 2, 'first-counter', 'second-counter');
```

> [!NOTE]
> 有关Redis脚本的更多信息请查阅[Redis 文档](https://redis.io/commands/eval)。

<a name="pipelining-commands"></a>
### 流水线命令

有时您可能需要执行数十条 Redis 命令。您可以使用`pipeline`方法，而不是为每个命令都通过网络访问您的 Redis 服务器。 `pipeline`方法接受一个参数：一个接收 Redis 实例的闭包。您可以向此 Redis 实例发出所有命令，它们将同时发送到 Redis 服务器，以减少到服务器的网络行程。命令仍将按照发出的顺序执行：

```php
use Redis;
use Illuminate\Support\Facades;

Facades\Redis::pipeline(function (Redis $pipe) {
    for ($i = 0; $i < 1000; $i++) {
        $pipe->set("key:$i", $i);
    }
});
```

<a name="pubsub"></a>
## 发布/订阅

Laravel为Redis`publish`和`subscribe`命令提供了便捷的接口。这些 Redis 命令允许您监听给定“通道”上的消息。您可以从另一个应用程序甚至使用另一种编程语言向通道发布消息，从而允许应用程序和进程之间轻松通信。

首先，我们使用`subscribe`方法设置一个通道监听器。我们将此方法调用放在[Artisan命令](/docs/{{version}}/artisan)中，因为调用`subscribe`方法会开始一个长时间运行的过程：

```php
<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Support\Facades\Redis;

class RedisSubscribe extends Command
{
    /**
     * The name and signature of the console command.
     *
     * @var string
     */
    protected $signature = 'redis:subscribe';

    /**
     * The console command description.
     *
     * @var string
     */
    protected $description = 'Subscribe to a Redis channel';

    /**
     * Execute the console command.
     */
    public function handle(): void
    {
        Redis::subscribe(['test-channel'], function (string $message) {
            echo $message;
        });
    }
}
```

现在我们可以使用`publish`方法向频道发布消息：

```php
use Illuminate\Support\Facades\Redis;

Route::get('/publish', function () {
    // ...

    Redis::publish('test-channel', json_encode([
        'name' => 'Adam Wathan'
    ]));
});
```

<a name="wildcard-subscriptions"></a>
#### 通配符订阅

使用`psubscribe`方法，您可以订阅通配符频道，这对于捕获所有频道上的所有消息可能很有用。通道名称将作为第二个参数传递给提供的闭包：

```php
Redis::psubscribe(['*'], function (string $message, string $channel) {
    echo $message;
});

Redis::psubscribe(['users.*'], function (string $message, string $channel) {
    echo $message;
});
```
