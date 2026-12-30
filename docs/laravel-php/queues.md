# 队列

- [简介](#introduction)
    - [连接与队列](#connections-vs-queues)
    - [驱动程序注释和先决条件](#driver-prerequisites)
- [创建任务](#creating-jobs)
    - [生成工作类别](#generating-job-classes)
    - [班级结构](#class-structure)
    - [独特的工作](#unique-jobs)
    - [去抖工作](#debounced-jobs)
    - [加密任务](#encrypted-jobs)
- [任务中间件](#job-middleware)
    - [限流](#rate-limiting)
    - [防止工作重叠](#preventing-job-overlaps)
    - [限制异常](#throttling-exceptions)
    - [释放任务](#releasing-jobs)
    - [跳过工作](#skipping-jobs)
- [派发任务](#dispatching-jobs)
    - [延迟调度](#delayed-dispatching)
    - [同步调度](#synchronous-dispatching)
    - [批量调度](#bulk-dispatching)
    - [派遣前的准备工作](#preparing-jobs-before-dispatch)
    - [任务和数据库事务](#jobs-and-database-transactions)
    - [任务链](#job-chaining)
    - [自定义队列和连接](#customizing-the-queue-and-connection)
    - [指定最大任务尝试次数/超时值](#max-job-attempts-and-timeout)
    - [SQS FIFO 和公平队列](#sqs-fifo-and-fair-queues)
    - [队列故障转移](#queue-failover)
    - [错误处理](#error-handling)
- [任务批处理](#job-batching)
    - [定义可批处理任务](#defining-batchable-jobs)
    - [发货批次](#dispatching-batches)
    - [任务链和批次](#chains-and-batches)
    - [批量添加任务](#adding-jobs-to-batches)
    - [检验批次](#inspecting-batches)
    - [取消批次](#cancelling-batches)
    - [批量失败](#batch-failures)
    - [修剪批次](#pruning-batches)
    - [在 DynamoDB 中存储批次](#storing-batches-in-dynamodb)
- [排队关闭](#queueing-closures)
- [运行队列工作进程](#running-the-queue-worker)
    - [`queue:work`命令](#the-queue-work-command)
    - [队列优先级](#queue-priorities)
    - [队列工作进程和部署](#queue-workers-and-deployment)
    - [对工作进程信号做出反应](#reacting-to-worker-signals)
    - [任务过期和超时](#job-expirations-and-timeouts)
    - [暂停和恢复队列工作进程](#pausing-and-resuming-queue-workers)
- [主管配置](#supervisor-configuration)
- [处理失败的任务](#dealing-with-failed-jobs)
    - [失败任务后的清理](#cleaning-up-after-failed-jobs)
    - [重试失败的任务](#retrying-failed-jobs)
    - [忽略缺失的模型](#ignoring-missing-models)
    - [修剪失败的任务](#pruning-failed-jobs)
    - [在 DynamoDB 中存储失败的任务](#storing-failed-jobs-in-dynamodb)
    - [禁用失败任务存储](#disabling-failed-job-storage)
    - [失败的任务事件](#failed-job-events)
- [从队列中清除任务](#clearing-jobs-from-queues)
- [监控您的队列](#monitoring-your-queues)
- [测试](#testing)
    - [伪造一部分工作](#faking-a-subset-of-jobs)
    - [测试任务链](#testing-job-chains)
    - [测试任务批次](#testing-job-batches)
    - [测试任务/队列交互](#testing-job-queue-interactions)
- [工作事件](#job-events)

<a name="introduction"></a>
## 简介

在构建 Web 应用程序时，您可能需要执行一些任务，例如解析和存储上传的 CSV 文件，这些任务在典型的 Web 请求期间需要很长时间才能执行。值得庆幸的是，Laravel允许您轻松创建可以在后台处理的队列任务。通过将时间密集型任务移至队列，您的应用程序可以以极快的速度响应 Web 请求，并为您的客户提供更好的用户体验。

Laravel队列提供跨各种不同队列后端的统一排队API，例如[Amazon SQS](https://aws.amazon.com/sqs/)、[Redis](https://redis.io)，甚至是关系数据库。

Laravel的队列配置选项存储在应用程序的`config/queue.php`配置文件中。在此文件中，您将找到框架中包含的每个队列驱动程序的连接配置，包括数据库、[Amazon SQS](https://aws.amazon.com/sqs/)、[Redis](https://redis.io)和[豆茎](https://beanstalkd.github.io/)驱动程序，以及将立即执行任务的同步驱动程序（在开发或测试期间使用）。还包括一个`null`队列驱动程序，它会丢弃队列任务。

> [!NOTE]
> Laravel Horizon是一个漂亮的仪表板和配置系统，适用于您的 Redis 驱动的队列。查看完整的[Horizon 文档](/docs/{{version}}/horizon)以获取更多信息。

<a name="connections-vs-queues"></a>
### 连接与队列

在开始使用Laravel队列之前，了解“连接”和“队列”之间的区别很重要。在你的`config/queue.php`配置文件中，有一个`connections`配置数组。此选项定义与后端队列服务（例如 Amazon SQS、Beanstalk 或 Redis）的连接。然而，任何给定的队列连接都可能有多个“队列”，这些“队列”可以被认为是不同的堆栈或队列任务的堆。

请注意，`queue`配置文件中的每个连接配置示例都包含一个`queue`属性。这是任务发送到给定连接时将被分派到的默认队列。换句话说，如果您调度任务时没有显式定义应调度到哪个队列，则该任务将被放置在连接配置的`queue`属性中定义的队列上：

```php
use App\Jobs\ProcessPodcast;

// This job is sent to the default connection's default queue...
ProcessPodcast::dispatch();

// This job is sent to the default connection's "emails" queue...
ProcessPodcast::dispatch()->onQueue('emails');
```

某些应用程序可能不需要将任务推送到多个队列，而是更喜欢有一个简单的队列。然而，将任务推送到多个队列对于希望优先处理任务或分段处理任务的应用程序特别有用，因为Laravel队列工作器允许您指定应按优先级处理哪些队列。例如，如果您将任务推送到`high`队列，您可以运行一个为它们提供更高处理优先级的工作线程：

```shell
php artisan queue:work --queue=high,default
```

<a name="driver-prerequisites"></a>
### 驱动程序注释和先决条件

<a name="database"></a>
#### 数据库

为了使用`database`队列驱动程序，您将需要一个数据库表来保存任务。通常，这包含在Laravel的默认`0001_01_01_000002_create_jobs_table.php` [数据库迁移](/docs/{{version}}/migrations)中；但是，如果您的应用程序不包含此迁移，您可以使用`make:queue-table` Artisan命令来创建它：

```shell
php artisan make:queue-table

php artisan migrate
```

<a name="redis"></a>
#### Redis

为了使用`redis`队列驱动程序，您应该在`config/database.php`配置文件中配置Redis数据库连接。

如果您的应用程序的多个实例共享一个 Redis 服务器，则每个实例应使用自己的[键前缀](/docs/{{version}}/redis#key-prefixes)或 Redis 数据库。否则，一个实例的队列工作进程可能会处理由另一实例分派的任务。

> [!WARNING]
> `redis`队列驱动程序不支持`serializer`和`compression`Redis选项。

<a name="redis-cluster"></a>
##### Redis集群

如果您的 Redis 队列连接使用[Redis集群](https://redis.io/docs/latest/operate/rs/databases/durability-ha/clustering)，则您的队列名称必须包含[关键哈希标签](https://redis.io/docs/latest/develop/using-commands/keyspace/#hashtags)。这是为了确保给定队列的所有 Redis 键都放入同一个哈希槽中所必需的：

```php
'redis' => [
    'driver' => 'redis',
    'connection' => env('REDIS_QUEUE_CONNECTION', 'default'),
    'queue' => env('REDIS_QUEUE', '{default}'),
    'retry_after' => env('REDIS_QUEUE_RETRY_AFTER', 90),
    'block_for' => null,
    'after_commit' => false,
],
```

<a name="blocking"></a>
##### 阻塞

使用Redis队列时，您可以使用`block_for`配置选项来指定驱动程序在迭代工作循环并重新轮询Redis数据库之前应等待任务可用的时间。

根据队列负载调整此值比不断轮询 Redis 数据库以查找新任务更有效。例如，您可以将该值设置为`5`，表示驱动程序在等待任务可用时应阻塞五秒钟：

```php
'redis' => [
    'driver' => 'redis',
    'connection' => env('REDIS_QUEUE_CONNECTION', 'default'),
    'queue' => env('REDIS_QUEUE', 'default'),
    'retry_after' => env('REDIS_QUEUE_RETRY_AFTER', 90),
    'block_for' => 5,
    'after_commit' => false,
],
```

> [!WARNING]
> 将`block_for`设置为`0`将导致队列工作进程无限期阻塞，直到有任务可用。这也将阻止处理诸如`SIGTERM`之类的信号，直到处理完下一个任务。

<a name="sqs-overflow-storage"></a>
#### SQS溢出存储

Amazon SQS 限制排队消息负载的最大大小。如果您需要调度负载可能超过此限制的任务，您可以配置Laravel将超大的SQS负载存储在缓存存储中，并通过SQS发送指针。要启用此功能，请在 SQS 队列连接配置中添加`overflow`数组：

```php
'sqs' => [
    'driver' => 'sqs',
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'prefix' => env('SQS_PREFIX', 'https://sqs.us-east-1.amazonaws.com/your-account-id'),
    'queue' => env('SQS_QUEUE', 'default'),
    'suffix' => env('SQS_SUFFIX'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'after_commit' => false,
    'overflow' => [
        'enabled' => env('SQS_OVERFLOW_ENABLED', false),
        'store' => env('SQS_OVERFLOW_STORE'),
        'always' => false,
        'delete_after_processing' => true,
        'flush_on_clear' => env('SQS_OVERFLOW_FLUSH_ON_CLEAR', false),
    ],
],
```

当启用溢出存储时，Laravel将在配置的缓存存储中存储至少 1 MB 的有效负载。如果`always`选项为`true`，则每个SQS负载将被存储在缓存存储中，无论其大小如何。由于队列任务在处理时需要从缓存存储中检索其有效负载，因此您应该选择一个可以保留有效负载直到工作进程处理它们的存储。默认情况下，在成功处理任务并从 SQS 中删除存储的有效负载后，将删除存储的有效负载。

如果`flush_on_clear`选项为`true`，则当`queue:clear`命令清除SQS队列时，配置的溢出缓存存储将被刷新。由于刷新缓存存储可能会删除该存储中的所有项目，因此在启用此选项时，您应该将 SQS 溢出存储配置为使用专用缓存存储。

<a name="other-driver-prerequisites"></a>
#### 其他驱动程序先决条件

列出的队列驱动程序需要以下依赖项。这些依赖项可以通过Composer包管理器安装：

<div class="content-list" markdown="1">

- 亚马逊SQS：`aws/aws-sdk-php ~3.0`
- 豆茎：`pda/pheanstalk ^7.0|^8.0`
- Redis：`predis/predis ~3.0`或phpredisPHP扩展
- [MongoDB](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/queues/): `mongodb/laravel-mongodb`

</div>

<a name="creating-jobs"></a>
## 创建任务

<a name="generating-job-classes"></a>
### 生成工作类别

默认情况下，您的应用程序的所有可队列任务都存储在`app/Jobs`目录中。如果`app/Jobs`目录不存在，则运行`make:job` Artisan命令时会创建该目录：

```shell
php artisan make:job ProcessPodcast
```

生成的类将实现`Illuminate\Contracts\Queue\ShouldQueue`接口，指示Laravel将该任务推入队列异步运行。

> [!NOTE]
> 工作存根可以使用[存根出版](/docs/{{version}}/artisan#stub-customization)进行定制。

<a name="class-structure"></a>
### 班级结构

任务类非常简单，通常只包含一个`handle`方法，当任务被队列处理时调用该方法。首先，让我们看一个示例任务类。在此示例中，我们假设我们管理播客发布服务，并且需要在发布之前处理上传的播客文件：

```php
<?php

namespace App\Jobs;

use App\Models\Podcast;
use App\Services\AudioProcessor;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public Podcast $podcast,
    ) {}

    /**
     * Execute the job.
     */
    public function handle(AudioProcessor $processor): void
    {
        // Process uploaded podcast...
    }
}
```

在这个例子中，请注意，我们能够将[Eloquent模型](/docs/{{version}}/eloquent)直接传递到队列任务的构造函数中。由于任务正在使用的`Queueable`trait，Eloquent模型及其加载的关系将在任务处理时优雅地序列化和反序列化。

如果您的队列任务在其构造函数中接受Eloquent模型，则只有该模型的标识符将被序列化到队列中。当任务实际处理时，队列系统将自动从数据库中重新检索完整的模型实例及其加载的关系。这种模型序列化方法允许将更小的任务负载发送到队列驱动程序。

<a name="handle-method-dependency-injection"></a>
#### `handle`方法依赖注入

当任务被队列处理时，会调用`handle`方法。请注意，我们能够键入提示对任务的`handle`方法的依赖关系。 Laravel [服务容器](/docs/{{version}}/container)自动注入这些依赖。

如果您想完全控制容器如何将依赖项注入到`handle`方法中，您可以使用容器的`bindMethod`方法。 `bindMethod`方法接受一个接收任务和容器的回调。在回调中，您可以随意调用`handle`方法。通常，您应该从`App\Providers\AppServiceProvider` [服务提供商](/docs/{{version}}/providers)的`boot`方法中调用此方法：

```php
use App\Jobs\ProcessPodcast;
use App\Services\AudioProcessor;
use Illuminate\Contracts\Foundation\Application;

$this->app->bindMethod([ProcessPodcast::class, 'handle'], function (ProcessPodcast $job, Application $app) {
    return $job->handle($app->make(AudioProcessor::class));
});
```

> [!WARNING]
> 二进制数据，例如原始图像内容，应在传递到队列任务之前通过`base64_encode`函数。否则，任务在放入队列时可能无法正确序列化为 JSON。

<a name="handling-relationships"></a>
#### 排队关系

由于当任务排队时，所有加载的Eloquent模型关系也会被序列化，因此序列化的任务字符串有时会变得非常大。此外，当反序列化任务并从数据库重新检索模型关系时，将完整检索它们。反序列化任务时，将不会应用在任务排队过程中序列化模型之前应用的任何先前关系约束。因此，如果您希望使用给定关系的子集，则应该在队列任务中重新约束该关系。

或者，为了防止关系被序列化，您可以在设置属性值时调用模型上的`withoutRelations`方法。此方法将返回模型的实例，但不带其加载的关系：

```php
/**
 * Create a new job instance.
 */
public function __construct(
    Podcast $podcast,
) {
    $this->podcast = $podcast->withoutRelations();
}
```

如果只需要删除特定关系，保留其余关系，可以使用`withoutRelation`方法：

```php
$this->podcast = $podcast->withoutRelation('comments');
```

如果您使用[PHP 建造商属性提升](https://www.php.net/manual/en/language.oop5.decon.php#language.oop5.decon.constructor.promotion)并希望指示Eloquent模型不应序列化其关系，您可以使用`WithoutRelations`属性：

```php
use Illuminate\Queue\Attributes\WithoutRelations;

/**
 * Create a new job instance.
 */
public function __construct(
    #[WithoutRelations]
    public Podcast $podcast,
) {}
```

为了方便起见，如果您希望序列化所有没有关系的模型，您可以将`WithoutRelations`属性应用于整个类，而不是将该属性应用于每个模型：

```php
<?php

namespace App\Jobs;

use App\Models\DistributionPlatform;
use App\Models\Podcast;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\WithoutRelations;

#[WithoutRelations]
class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public Podcast $podcast,
        public DistributionPlatform $platform,
    ) {}
}
```

如果任务接收Eloquent个模型的集合或数组而不是单个模型，则在反序列化和执行任务时，该集合中的模型将不会恢复其关系。这是为了防止处理大量模型的任务过度使用资源。

<a name="unique-jobs"></a>
### 独特的工作

> [!WARNING]
> 独特的任务需要支持[锁](/docs/{{version}}/cache#atomic-locks)的缓存驱动程序。目前，`memcached`、`redis`、`dynamodb`、`database`、`file`、`array`缓存驱动支持原子锁。

> [!WARNING]
> 独特的任务限制不适用于批次内的任务。

有时，您可能希望确保在任何时间点队列中只有特定任务的一个实例。您可以通过在您的工作类别上实现`ShouldBeUnique`接口来实现。该接口不需要您在类上定义任何其他方法：

```php
<?php

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Contracts\Queue\ShouldBeUnique;

class UpdateSearchIndex implements ShouldQueue, ShouldBeUnique
{
    // ...
}
```

在上面的例子中，`UpdateSearchIndex`工作是唯一的。因此，如果任务的另一个实例已在队列中并且尚未完成处理，则不会调度该任务。

在某些情况下，您可能想要定义一个特定的“键”来使任务唯一，或者您可能想要指定一个超时，超过该超时任务将不再保持唯一。为此，您可以使用`UniqueFor`属性并在任务类上定义`uniqueId`方法：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Contracts\Queue\ShouldBeUnique;
use Illuminate\Queue\Attributes\UniqueFor;

#[UniqueFor(3600)]
class UpdateSearchIndex implements ShouldQueue, ShouldBeUnique
{
    /**
     * The product instance.
     *
     * @var \App\Models\Product
     */
    public $product;

    /**
     * Get the unique ID for the job.
     */
    public function uniqueId(): string
    {
        return $this->product->id;
    }
}
```
在上面的示例中，`UpdateSearchIndex`任务通过产品 ID 是唯一的。因此，具有相同产品 ID 的任务的任何新调度都将被忽略，直到现有任务完成处理。此外，如果现有任务在一小时内未处理，则唯一锁将被释放，并且可以将具有相同唯一键的另一个任务分派到队列中。

> [!WARNING]
> 如果您的应用程序从多个Web服务器或容器分派任务，您应该确保所有服务器都与同一个中央缓存服务器通信，以便Laravel可以准确确定任务是否唯一。

<a name="keeping-jobs-unique-until-processing-begins"></a>
#### 在处理开始之前保持任务的唯一性

默认情况下，在任务完成处理或所有重试尝试失败后，唯一任务将被“解锁”。但是，在某些情况下，您可能希望在处理任务之前立即解锁任务。为了实现这一点，你的工作应该实施`ShouldBeUniqueUntilProcessing`契约而不是`ShouldBeUnique`契约：

```php
<?php

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Contracts\Queue\ShouldBeUniqueUntilProcessing;

class UpdateSearchIndex implements ShouldQueue, ShouldBeUniqueUntilProcessing
{
    // ...
}
```

<a name="unique-job-locks"></a>
#### 独特的工作锁定

在幕后，当派发`ShouldBeUnique`任务时，Laravel尝试使用`uniqueId`键获取[锁](/docs/{{version}}/cache#atomic-locks)。如果已持有锁，则不会分派任务。当任务完成处理或所有重试尝试失败时，将释放此锁。默认情况下，Laravel会使用默认的缓存驱动来获取这个锁。然而，如果你想使用另一个驱动程序来获取锁，你可以定义一个`uniqueVia`方法来返回应该使用的缓存驱动程序：

```php
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Support\Facades\Cache;

class UpdateSearchIndex implements ShouldQueue, ShouldBeUnique
{
    // ...

    /**
     * Get the cache driver for the unique job lock.
     */
    public function uniqueVia(): Repository
    {
        return Cache::driver('redis');
    }
}
```

> [!NOTE]
> 如果您只需要限制任务的并发处理，请使用[无重叠](/docs/{{version}}/queues#preventing-job-overlaps)任务中间件。

<a name="debounced-jobs"></a>
### 去抖工作

有时，您可能希望确保当同一任务在短时间内多次调度时，只有最新的调度实际执行。您可以通过将`DebounceFor`属性添加到您的任务中来实现：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\DebounceFor;

#[DebounceFor(30)]
class UpdateSearchIndex implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(public int $productId)
    {
    }

    /**
     * Get the debounce ID for the job.
     */
    public function debounceId(): string
    {
        return (string) $this->productId;
    }
}
```

在上面的示例中，在`30`秒内重复调度同一产品的`UpdateSearchIndex`将使任务去抖动，以便仅运行最新的调度。

如果您想限制频繁重新分派的任务可以推迟的时间，您可以为`DebounceFor`属性提供`maxWait`参数：

```php
#[DebounceFor(30, maxWait: 120)]
class UpdateSearchIndex implements ShouldQueue
{
    use Queueable;

    // ...
}
```

您可以通过在任务中定义`debounceVia`方法来自定义用于去抖动跟踪的缓存存储：

```php
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Support\Facades\Cache;

public function debounceVia(): Repository
{
    return Cache::driver('redis');
}
```

如果去抖任务被较新的调度取代，Laravel将调度`Illuminate\Queue\Events\JobDebounced`事件并从队列中删除被取代的任务。

> [!WARNING]
> 去抖动工作和独特工作是相互排斥的。使用`DebounceFor`属性的任务不应实现`ShouldBeUnique`。

> [!WARNING]
> 如果您的应用程序从多个 Web 服务器或容器分派去抖任务，则应确保所有服务器都与同一中央缓存服务器通信。

<a name="encrypted-jobs"></a>
### 加密任务

Laravel允许您通过[加密](/docs/{{version}}/encryption)确保任务数据的隐私性和完整性。首先，只需将`ShouldBeEncrypted`接口添加到任务类中即可。一旦这个接口被添加到类中，Laravel将在将您的任务推送到队列之前自动对其进行加密：

```php
<?php

use Illuminate\Contracts\Queue\ShouldBeEncrypted;
use Illuminate\Contracts\Queue\ShouldQueue;

class UpdateSearchIndex implements ShouldQueue, ShouldBeEncrypted
{
    // ...
}
```

<a name="job-middleware"></a>
## 任务中间件

任务中间件允许您围绕队列任务的执行包装自定义逻辑，从而减少任务本身的样板文件。例如，考虑以下`handle`方法，该方法利用Laravel的Redis速率限制功能，仅允许每五秒处理一个任务：

```php
use Illuminate\Support\Facades\Redis;

/**
 * Execute the job.
 */
public function handle(): void
{
    Redis::throttle('key')->block(0)->allow(1)->every(5)->then(function () {
        info('Lock obtained...');

        // Handle job...
    }, function () {
        // Could not obtain lock...

        return $this->release(5);
    });
}
```

虽然此代码有效，但`handle`方法的实现会变得嘈杂，因为它充斥着 Redis 速率限制逻辑。此外，必须为我们想要限制速率的任何其他任务复制此速率限制逻辑。我们可以定义一个处理速率限制的任务中间件，而不是在handle方法中进行速率限制：

```php
<?php

namespace App\Jobs\Middleware;

use Closure;
use Illuminate\Support\Facades\Redis;

class RateLimited
{
    /**
     * Process the queued job.
     *
     * @param  \Closure(object): void  $next
     */
    public function handle(object $job, Closure $next): void
    {
        Redis::throttle('key')
            ->block(0)->allow(1)->every(5)
            ->then(function () use ($job, $next) {
                // Lock obtained...

                $next($job);
            }, function () use ($job) {
                // Could not obtain lock...

                $job->release(5);
            });
    }
}
```

正如您所看到的，像[路由中间件](/docs/{{version}}/middleware)一样，任务中间件接收正在处理的任务以及应该调用以继续处理任务的回调。

您可以使用`make:job-middleware` Artisan命令生成一个新的任务中间件类。创建任务中间件后，可以通过从任务的`middleware`方法返回它们来将它们附加到任务。此方法在`make:job` Artisan命令搭建的任务中不存在，因此您需要手动将其添加到您的任务类中：

```php
use App\Jobs\Middleware\RateLimited;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [new RateLimited];
}
```

> [!NOTE]
> 任务中间件也可以指定为[可排队事件监听器](/docs/{{version}}/events#queued-event-listeners)、[可邮寄的](/docs/{{version}}/mail#queueing-mail)、[通知](/docs/{{version}}/notifications#queueing-notifications)。

<a name="rate-limiting"></a>
### 限流

虽然我们刚刚演示了如何编写您自己的速率限制任务中间件，但Laravel实际上包含一个速率限制中间件，您可以利用它来限制任务的速率。与[路由速率限制器](/docs/{{version}}/routing#defining-rate-limiters)一样，任务速率限制器是使用`RateLimiter`门面的`for`方法来定义的。

例如，您可能希望允许用户每小时备份一次数据，但对高级客户不施加此类限制。为此，您可以在`AppServiceProvider`的`boot`方法中定义一个`RateLimiter`：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Support\Facades\RateLimiter;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    RateLimiter::for('backups', function (object $job) {
        return $job->user->vipCustomer()
            ? Limit::none()
            : Limit::perHour(1)->by($job->user->id);
    });
}
```

在上面的例子中，我们定义了每小时的费率限制；但是，您可以使用`perMinute`方法轻松定义基于分钟的速率限制。另外，您可以将任何您想要的值传递给速率限制的`by`方法；但是，该值最常用于按客户划分速率限制：

```php
return Limit::perMinute(50)->by($job->user->id);
```

一旦定义了速率限制，您就可以使用`Illuminate\Queue\Middleware\RateLimited`中间件将速率限制器附加到您的任务中。每次任务超过速率限制时，该中间件都会根据速率限制持续时间以适当的延迟将任务释放回队列：

```php
use Illuminate\Queue\Middleware\RateLimited;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [new RateLimited('backups')];
}
```

将速率受限的任务释放回队列仍会增加任务的总数`attempts`。您可能希望相应地调整您的职业类别中的`Tries`和`MaxExceptions`属性。或者，您可能希望使用[重试直到方法](#time-based-attempts)来定义不再尝试该任务之前的时间量。

使用`releaseAfter`方法，您还可以指定再次尝试释放的任务之前必须经过的秒数：

```php
/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new RateLimited('backups'))->releaseAfter(60)];
}
```

如果您不想在限速时重试某个任务，可以使用`dontRelease`方法：

```php
/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new RateLimited('backups'))->dontRelease()];
}
```

<a name="rate-limiting-with-redis"></a>
#### Redis 的速率限制

如果您使用的是Redis，则可以使用`Illuminate\Queue\Middleware\RateLimitedWithRedis`中间件，该中间件针对Redis进行了微调，比基本的限速中间件更加高效：

```php
use Illuminate\Queue\Middleware\RateLimitedWithRedis;

public function middleware(): array
{
    return [new RateLimitedWithRedis('backups')];
}
```

`connection`方法可以用来指定中间件应该使用哪个Redis连接：

```php
return [(new RateLimitedWithRedis('backups'))->connection('limiter')];
```

<a name="preventing-job-overlaps"></a>
### 防止工作重叠

Laravel包含一个`Illuminate\Queue\Middleware\WithoutOverlapping`中间件，可让您防止基于任意键的任务重叠。当队列任务正在修改一次只能由一个任务修改的资源时，这会很有帮助。

例如，假设您有一个更新用户信用评分的队列任务，并且您希望防止同一用户 ID 的信用评分更新任务重叠。为此，您可以从任务的`middleware`方法返回`WithoutOverlapping`中间件：

```php
use Illuminate\Queue\Middleware\WithoutOverlapping;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [new WithoutOverlapping($this->user->id)];
}
```

将重叠任务释放回队列仍会增加任务的总尝试次数。您可能希望相应地调整您的职业类别中的`Tries`和`MaxExceptions`属性。例如，默认将`Tries`保留为 1 将防止以后重试任何重叠任务。

任何相同类型的重叠任务将被释放回队列。您还可以指定再次尝试释放的任务之前必须经过的秒数：

```php
/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new WithoutOverlapping($this->order->id))->releaseAfter(60)];
}
```

如果您想立即删除重叠的任务以免重试，可以使用`dontRelease`方法：

```php
/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new WithoutOverlapping($this->order->id))->dontRelease()];
}
```

`WithoutOverlapping`中间件由Laravel的原子锁功能提供支持。有时，您的任务可能会意外失败或超时，导致锁未释放。因此，您可以使用`expireAfter`方法显式定义一个锁过期时间。例如，下面的示例将指示Laravel在任务开始处理三分钟后释放`WithoutOverlapping`锁：

```php
/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new WithoutOverlapping($this->order->id))->expireAfter(180)];
}
```

> [!WARNING]
> `WithoutOverlapping`中间件需要支持[锁](/docs/{{version}}/cache#atomic-locks)的缓存驱动程序。目前，`memcached`、`redis`、`dynamodb`、`database`、`file`、`array`缓存驱动支持原子锁。

<a name="sharing-lock-keys"></a>
#### 跨任务类别共享锁密钥

默认情况下，`WithoutOverlapping`中间件只会阻止同一类的重叠任务。因此，尽管两个不同的任务类别可能使用相同的锁定密钥，但不会阻止它们重叠。但是，您可以使用`shared`方法指示Laravel跨任务类别应用密钥：

```php
use Illuminate\Queue\Middleware\WithoutOverlapping;

class ProviderIsDown
{
    // ...

    public function middleware(): array
    {
        return [
            (new WithoutOverlapping("status:{$this->provider}"))->shared(),
        ];
    }
}

class ProviderIsUp
{
    // ...

    public function middleware(): array
    {
        return [
            (new WithoutOverlapping("status:{$this->provider}"))->shared(),
        ];
    }
}
```

<a name="throttling-exceptions"></a>
### 限制异常

Laravel包括一个`Illuminate\Queue\Middleware\ThrottlesExceptions`中间件，允许您限制异常。一旦任务抛出给定数量的异常，所有执行该任务的进一步尝试都会被延迟，直到指定的时间间隔过去。该中间件对于与不稳定的第三方服务交互的任务特别有用。

例如，让我们想象一个与第三方 API 交互的队列任务开始抛出异常。要限制异常，您可以从任务的`middleware`方法返回`ThrottlesExceptions`中间件。通常，该中间件应与实现[基于时间的尝试](#time-based-attempts)的任务配对：

```php
use DateTime;
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [new ThrottlesExceptions(10, 5 * 60)];
}

/**
 * Determine the time at which the job should timeout.
 */
public function retryUntil(): DateTime
{
    return now()->plus(minutes: 30);
}
```

中间件接受的第一个构造函数参数是任务在被限制之前可以抛出的异常数，而第二个构造函数参数是任务被限制后再次尝试之前应该经过的秒数。在上面的代码示例中，如果任务连续抛出 10 个异常，我们将等待 5 分钟，然后再次尝试该任务，但受到 30 分钟时间限制的限制。

当任务抛出异常但尚未达到异常阈值时，通常会立即重试该任务。但是，您可以在将中间件附加到任务时通过调用`backoff`方法来指定此类任务应延迟的分钟数：

```php
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(10, 5 * 60))->backoff(5)];
}
```

`backoff`方法还接受一个接收抛出异常的闭包，允许动态确定延迟：

```php
use App\Exceptions\RateLimitedException;
use Illuminate\Queue\Middleware\ThrottlesExceptions;
use Throwable;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(10, 5 * 60))->backoff(
        fn (Throwable $throwable) => $throwable instanceof RateLimitedException
            ? $throwable->retryAfterMinutes()
            : 5
    )];
}
```

在内部，该中间件使用Laravel的缓存系统来实现速率限制，并利用任务的类名作为缓存“键”。在将中间件附加到任务时，您可以通过调用`by`方法来覆盖此键。如果您有多个任务与同一个第三方服务交互，并且您希望它们共享一个公共的节流“桶”，以确保它们遵守单个共享限制，这可能会很有用：

```php
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(10, 10 * 60))->by('key')];
}
```

默认情况下，该中间件将限制每个异常。您可以在将中间件附加到您的任务时通过调用`when`方法来修改此行为。只有当提供给`when`方法的闭包返回`true`时，异常才会被阻止：

```php
use Illuminate\Http\Client\HttpClientException;
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(10, 10 * 60))->when(
        fn (Throwable $throwable) => $throwable instanceof HttpClientException
    )];
}
```

与`when`方法不同，`deleteWhen`方法允许您在发生给定异常时完全删除任务：

```php
use App\Exceptions\CustomerDeletedException;
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(2, 10 * 60))->deleteWhen(CustomerDeletedException::class)];
}
```

如果您希望将受限制的异常报告给应用程序的异常处理函数，可以通过在将中间件附加到任务时调用`report`方法来实现。或者，您可以为`report`方法提供一个闭包，并且仅当给定的闭包返回`true`时才会报告异常：

```php
use Illuminate\Http\Client\HttpClientException;
use Illuminate\Queue\Middleware\ThrottlesExceptions;

/**
 * Get the middleware the job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(): array
{
    return [(new ThrottlesExceptions(10, 10 * 60))->report(
        fn (Throwable $throwable) => $throwable instanceof HttpClientException
    )];
}
```

<a name="throttling-exceptions-with-redis"></a>
#### 使用 Redis 限制异常

如果您使用的是Redis，则可以使用`Illuminate\Queue\Middleware\ThrottlesExceptionsWithRedis`中间件，该中间件针对Redis进行了微调，并且比基本的异常节流中间件更加高效：

```php
use Illuminate\Queue\Middleware\ThrottlesExceptionsWithRedis;

public function middleware(): array
{
    return [new ThrottlesExceptionsWithRedis(10, 10 * 60)];
}
```

`connection`方法可以用来指定中间件应该使用哪个Redis连接：

```php
return [(new ThrottlesExceptionsWithRedis(10, 10 * 60))->connection('limiter')];
```

<a name="releasing-jobs"></a>
### 释放任务

`Release`中间件允许您将任务释放回队列而不执行它。如果给定条件评估为`true`，`Release::when`方法将释放任务，而如果条件评估为`false`，`Release::unless`方法将释放任务：

```php
use Illuminate\Queue\Middleware\Release;

/**
 * Get the middleware the job should pass through.
 */
public function middleware(): array
{
    return [
        Release::when($condition, releaseAfter: 60),
    ];
}
```

将任务释放回队列仍会增加任务的总尝试次数。您可能希望相应地调整您的职业类别中的`Tries`和`MaxExceptions`属性。

您还可以将`Closure`传递给`when`和`unless`方法以进行更复杂的条件评估：

```php
use Illuminate\Queue\Middleware\Release;

/**
 * Get the middleware the job should pass through.
 */
public function middleware(): array
{
    return [
        Release::when(function (): bool {
            return ! $this->order->isPaid();
        }, releaseAfter: 60),
    ];
}
```

<a name="skipping-jobs"></a>
### 跳过工作

`Skip`中间件允许您指定应跳过/删除任务，而无需修改任务的逻辑。如果给定条件评估为`true`，`Skip::when`方法将删除任务，而如果条件评估为`false`，`Skip::unless`方法将删除任务：

```php
use Illuminate\Queue\Middleware\Skip;

/**
 * Get the middleware the job should pass through.
 */
public function middleware(): array
{
    return [
        Skip::when($condition),
    ];
}
```

您还可以将`Closure`传递给`when`和`unless`方法以进行更复杂的条件评估：

```php
use Illuminate\Queue\Middleware\Skip;

/**
 * Get the middleware the job should pass through.
 */
public function middleware(): array
{
    return [
        Skip::when(function (): bool {
            return $this->shouldSkip();
        }),
    ];
}
```

<a name="dispatching-jobs"></a>
## 派发任务

一旦你编写了你的任务类，你可以使用任务本身的`dispatch`方法来调度它。传递给`dispatch`方法的参数将被传递给任务的构造函数：

```php
<?php

namespace App\Http\Controllers;

use App\Jobs\ProcessPodcast;
use App\Models\Podcast;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class PodcastController extends Controller
{
    /**
     * Store a new podcast.
     */
    public function store(Request $request): RedirectResponse
    {
        $podcast = Podcast::create(/* ... */);

        // ...

        ProcessPodcast::dispatch($podcast);

        return redirect('/podcasts');
    }
}
```

如果您想有条件派发任务，可以使用`dispatchIf`和`dispatchUnless`方法：

```php
ProcessPodcast::dispatchIf($accountActive, $podcast);

ProcessPodcast::dispatchUnless($accountSuspended, $podcast);
```

在新的Laravel应用程序中，`database`连接被定义为默认队列。您可以通过更改应用程序的`.env`文件中的`QUEUE_CONNECTION`环境变量来指定不同的默认队列连接。

<a name="delayed-dispatching"></a>
### 延迟调度

如果你想指定一个任务不应该立即被队列工作进程处理，你可以在调度任务时使用`delay`方法。例如，我们指定任务在分派后 10 分钟后才能进行处理：

```php
<?php

namespace App\Http\Controllers;

use App\Jobs\ProcessPodcast;
use App\Models\Podcast;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class PodcastController extends Controller
{
    /**
     * Store a new podcast.
     */
    public function store(Request $request): RedirectResponse
    {
        $podcast = Podcast::create(/* ... */);

        // ...

        ProcessPodcast::dispatch($podcast)
            ->delay(now()->plus(minutes: 10));

        return redirect('/podcasts');
    }
}
```

在某些情况下，任务可能配置了默认延迟。如果您需要绕过这个延迟并立即调度任务，您可以使用`withoutDelay`方法：

```php
ProcessPodcast::dispatch($podcast)->withoutDelay();
```

> [!WARNING]
> Amazon SQS 队列服务的最大延迟时间为 15 分钟。

<a name="synchronous-dispatching"></a>
### 同步调度

如果您想立即（同步）调度任务，可以使用`dispatchSync`方法。使用此方法时，任务不会排队，而是在当前进程内立即执行：

```php
<?php

namespace App\Http\Controllers;

use App\Jobs\ProcessPodcast;
use App\Models\Podcast;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class PodcastController extends Controller
{
    /**
     * Store a new podcast.
     */
    public function store(Request $request): RedirectResponse
    {
        $podcast = Podcast::create(/* ... */);

        // Create podcast...

        ProcessPodcast::dispatchSync($podcast);

        return redirect('/podcasts');
    }
}
```

<a name="deferred-dispatching"></a>
#### 延期调度

使用延迟同步调度，您可以在当前进程期间、但在 HTTP 响应发送给用户之后调度要处理的任务。这使您可以同步处理“排队”任务，而不会降低用户的应用程序体验。要推迟同步任务的执行，请将任务分派到`deferred`连接：

```php
RecordDelivery::dispatch($order)->onConnection('deferred');
```

`deferred`连接也作为默认的[故障转移队列](#queue-failover)。

同样，`background`连接在HTTP响应发送给用户后处理任务；然而，该任务是在单独生成的PHP进程中处理的，从而允许PHP-FPM /应用程序工作进程可用于处理另一个传入的 HTTP 请求：

```php
RecordDelivery::dispatch($order)->onConnection('background');
```

<a name="bulk-dispatching"></a>
### 批量调度

如果您需要一次调度多个独立的任务，并且不需要[批次](#job-batching)跟踪或回调，您可以使用`Bus`门面的`bulk`方法。 Laravel将按照配置的队列连接和队列名称对任务进行分组，并将每个组批量推送到适当的队列：

```php
use App\Jobs\ProcessUser;
use Illuminate\Support\Facades\Bus;

Bus::bulk(
    $users->map(fn ($user) => new ProcessUser($user))
);
```

<a name="preparing-jobs-before-dispatch"></a>
### 派遣前的准备工作

如果一个任务在被推入队列之前需要准备或检查其状态，则该任务可以实现`Illuminate\Contracts\Queue\PreparesForDispatch`接口。 Laravel会在调度任务之前调用任务的`prepareForDispatch`方法。如果该方法返回`false`，则任务不会被调度：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\PreparesForDispatch;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Cache;

class SyncPodcasts implements PreparesForDispatch, ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public array $podcastIds,
    ) {}

    /**
     * Prepare the job before dispatching.
     */
    public function prepareForDispatch(): bool
    {
        return collect($this->podcastIds)
            ->reject(fn (int $id) => Cache::has("podcast-syncing:{$id}"))
            ->isNotEmpty();
    }
}
```

<a name="jobs-and-database-transactions"></a>
### 任务和数据库事务

虽然在数据库事务中分派任务是完全可以的，但您应该特别小心以确保您的任务实际上能够成功执行。在事务内分派任务时，该任务可能会在父事务提交之前由工作进程处理。发生这种情况时，您在数据库事务期间对模型或数据库记录所做的任何更新可能尚未反映在数据库中。此外，在事务中创建的任何模型或数据库记录可能不存在于数据库中。

值得庆幸的是，Laravel提供了几种解决这个问题的方法。首先，您可以在队列连接的配置数组中设置`after_commit`连接选项：

```php
'redis' => [
    'driver' => 'redis',
    // ...
    'after_commit' => true,
],
```

当`after_commit`选项为`true`时，可以在数据库事务中调度任务；然而，Laravel将等到打开的父数据库事务提交后才实际分派任务。当然，如果当前没有打开数据库事务，则将立即分派任务。

如果事务由于事务期间发生异常而回滚，则该事务期间分派的任务将被丢弃。

> [!NOTE]
> 将`after_commit`配置选项设置为`true`还将导致在提交所有打开的数据库事务后调度任何排队的事件监听器、邮件、通知和广播事件。

<a name="specifying-commit-dispatch-behavior-inline"></a>
#### 指定内联提交调度行为

如果您不将`after_commit`队列连接配置选项设置为`true`，您仍然可以指示在提交所有打开的数据库事务后应分派特定任务。为此，您可以将`afterCommit`方法链接到您的调度操作上：

```php
use App\Jobs\ProcessPodcast;

ProcessPodcast::dispatch($podcast)->afterCommit();
```

同样，如果`after_commit`配置选项设置为`true`，您可以指示应立即分派特定任务，而无需等待任何打开的数据库事务提交：

```php
ProcessPodcast::dispatch($podcast)->beforeCommit();
```

<a name="job-chaining"></a>
### 任务链

任务链允许您指定在主任务成功执行后应按顺序运行的队列任务列表。如果序列中的一项任务失败，则其余任务将不会运行。要执行队列任务链，可以使用`Bus`门面提供的`chain`方法。 Laravel的命令总线是一个较低级别的组件，队列任务调度构建在其之上：

```php
use App\Jobs\OptimizePodcast;
use App\Jobs\ProcessPodcast;
use App\Jobs\ReleasePodcast;
use Illuminate\Support\Facades\Bus;

Bus::chain([
    new ProcessPodcast,
    new OptimizePodcast,
    new ReleasePodcast,
])->dispatch();
```

除了链接任务类实例之外，您还可以链接闭包：

```php
Bus::chain([
    new ProcessPodcast,
    new OptimizePodcast,
    function () {
        Podcast::update(/* ... */);
    },
])->dispatch();
```

> [!WARNING]
> 在任务内使用`$this->delete()`方法删除任务不会阻止处理链接任务。仅当链中的任务失败时，链才会停止执行。

<a name="chain-connection-queue"></a>
#### 链式连接和队列

如果您想指定链接任务所使用的连接和队列，您可以使用`onConnection`和`onQueue`方法。这些方法指定应使用的队列连接和队列名称，除非已为队列任务显式分配不同的连接/队列：

```php
Bus::chain([
    new ProcessPodcast,
    new OptimizePodcast,
    new ReleasePodcast,
])->onConnection('redis')->onQueue('podcasts')->dispatch();
```

<a name="adding-jobs-to-the-chain"></a>
#### 将任务添加到链中

有时，您可能需要将某个任务从现有任务链中的另一个任务添加到该链中。您可以使用`prependToChain`和`appendToChain`方法来完成此操作：

```php
/**
 * Execute the job.
 */
public function handle(): void
{
    // ...

    // Prepend to the current chain, run job immediately after current job...
    $this->prependToChain(new TranscribePodcast);

    // Append to the current chain, run job at end of chain...
    $this->appendToChain(new TranscribePodcast);
}
```

<a name="chain-failures"></a>
#### 任务链失败

当链接任务时，您可以使用`catch`方法来指定当链中的任务失败时应调用的闭包。给定的回调将接收导致任务失败的`Throwable`实例：

```php
use Illuminate\Support\Facades\Bus;
use Throwable;

Bus::chain([
    new ProcessPodcast,
    new OptimizePodcast,
    new ReleasePodcast,
])->catch(function (Throwable $e) {
    // A job within the chain has failed...
})->dispatch();
```

> [!WARNING]
> 由于链式回调是由Laravel队列序列化并稍后执行的，因此不应在链式回调中使用`$this`变量。

<a name="customizing-the-queue-and-connection"></a>
### 自定义队列和连接

<a name="dispatching-to-a-particular-queue"></a>
#### 调度到特定队列

通过将任务推送到不同的队列，您可以对队列任务进行“分类”，甚至可以优先考虑分配给各个队列的工作进程数量。请记住，这不会将任务推送到队列配置文件定义的不同队列“连接”，而只会推送到单个连接中的特定队列。要指定队列，请在调度任务时使用`onQueue`方法：

```php
<?php

namespace App\Http\Controllers;

use App\Jobs\ProcessPodcast;
use App\Models\Podcast;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class PodcastController extends Controller
{
    /**
     * Store a new podcast.
     */
    public function store(Request $request): RedirectResponse
    {
        $podcast = Podcast::create(/* ... */);

        // Create podcast...

        ProcessPodcast::dispatch($podcast)->onQueue('processing');

        return redirect('/podcasts');
    }
}
```

或者，您可以通过调用任务构造函数中的`onQueue`方法来指定任务的队列：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct()
    {
        $this->onQueue('processing');
    }
}
```

<a name="dispatching-to-a-particular-connection"></a>
#### 分派到特定连接

如果您的应用程序与多个队列连接交互，您可以使用`onConnection`方法指定将任务推送到哪个连接：

```php
<?php

namespace App\Http\Controllers;

use App\Jobs\ProcessPodcast;
use App\Models\Podcast;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class PodcastController extends Controller
{
    /**
     * Store a new podcast.
     */
    public function store(Request $request): RedirectResponse
    {
        $podcast = Podcast::create(/* ... */);

        // Create podcast...

        ProcessPodcast::dispatch($podcast)->onConnection('sqs');

        return redirect('/podcasts');
    }
}
```

您可以将`onConnection`和`onQueue`方法链接在一起来指定任务的连接和队列：

```php
ProcessPodcast::dispatch($podcast)
    ->onConnection('sqs')
    ->onQueue('processing');
```

或者，您可以通过调用任务构造函数中的`onConnection`方法来指定任务的连接：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct()
    {
        $this->onConnection('sqs');
    }
}
```

<a name="queue-routing"></a>
#### 队列路由

您可以使用`Queue`门面的`route`方法为特定任务类定义默认连接和队列。当您想要确保某些任务始终使用特定队列而不需要在任务上指定连接或队列时，这非常有用。

除了路由特定的任务类之外，您还可以将接口、trait或父类传递给`route`方法。当您执行此操作时，任何实现接口、使用trait或扩展父类的任务都将自动使用配置的连接和队列。

通常，您应该从服务提供者的`boot`方法中调用`route`方法：

```php
use App\Concerns\RequiresVideo;
use App\Jobs\ProcessPodcast;
use App\Jobs\ProcessVideo;
use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Support\Facades\Queue;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Queue::route(ProcessPodcast::class, connection: 'redis', queue: 'podcasts');
    Queue::route(RequiresVideo::class, queue: 'video');
    Queue::route(ShouldBroadcast::class, queue: 'events');
}
```

当指定的连接没有队列时，任务将被发送到默认队列：

```php
Queue::route(ProcessPodcast::class, connection: 'redis');
```

您还可以通过将数组传递给`route`方法来一次路由多个任务类：

```php
Queue::route([
    ProcessPodcast::class => ['redis', 'podcasts'], // Connection and queue
    ProcessVideo::class => 'videos', // Queue only (uses default connection)
]);
```

> [!NOTE]
> 队列路由仍然可以被任务基于每个任务覆盖。

您可以使用`forward`方法将任务从一个队列转发到另一个队列和/或连接。当您需要更改队列基础架构而不修改单个任务或调度位置时，这非常有用：

```php
Queue::forward('reports', 'reports.fifo', 'sqs');
Queue::forward('payments', connection: 'sqs');
Queue::forward('updates', 'notifications');
```

您还可以通过传递数组来一次转发多个队列：

```php
Queue::forward([
    'reports' => 'reports.fifo',
    'emails' => 'emails.fifo',
], connection: 'sqs');
```

在任务上配置的显式连接优先于转发的连接。

<a name="max-job-attempts-and-timeout"></a>
### 指定最大任务尝试次数/超时值

<a name="max-attempts"></a>
#### 最大尝试次数

任务尝试是Laravel队列系统的核心概念，并为许多高级功能提供支持。虽然它们一开始看起来可能令人困惑，但在修改默认配置之前了解它们的工作原理非常重要。

当任务被调度时，它被推送到队列中。然后，一名工作进程捡起它并尝试执行它。这是一次工作尝试。

然而，尝试并不一定意味着任务的`handle`方法被执行。尝试也可以通过多种方式“消耗”：

<div class="content-list" markdown="1">

- 任务在执行期间遇到未处理的异常。
- 使用`$this->release()`手动将任务释放回队列。
- `WithoutOverlapping`、`RateLimited`等中间件获取锁失败，释放任务。
- 任务超时。
- 任务的`handle`方法运行并完成，不会引发异常。

</div>

您可能不想无限期地继续尝试某项工作。因此，Laravel提供了多种方式来指定可以尝试任务的次数或时间。

> [!NOTE]
> 默认情况下，Laravel只会尝试一次任务。如果您的任务使用`WithoutOverlapping`或`RateLimited`等中间件，或者您手动释放任务，您可能需要通过`tries`选项增加允许的尝试次数。

指定任务可以尝试的最大次数的一种方法是通过Artisan命令行上的`--tries`开关。这将适用于工作进程处理的所有任务，除非正在处理的任务指定了可以尝试的次数：

```shell
php artisan queue:work --tries=3
```

如果任务超过其最大尝试次数，它将被视为“失败”任务。有关处理失败任务的更多信息，请参阅[失败的任务文档](#dealing-with-failed-jobs)。如果将`--tries=0`提供给`queue:work`命令，则任务将无限期地重试。

您可以通过使用`Tries`属性定义任务类别本身可以尝试任务的最大次数，从而采取更精细的方法。如果在任务中指定了最大尝试次数，它将优先于命令行中提供的`--tries`值：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\Tries;

#[Tries(5)]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

如果需要动态控制某个任务的最大尝试次数，可以在该任务上定义一个`tries`方法：

```php
/**
 * Determine number of times the job may be attempted.
 */
public function tries(): int
{
    return 5;
}
```

<a name="time-based-attempts"></a>
#### 基于时间的尝试

作为定义任务失败之前可以尝试多少次的替代方法，您可以定义不应再尝试该任务的时间。这允许在给定时间范围内尝试任意次数的任务。要定义不应再尝试任务的时间，请向任务类添加`retryUntil`方法。这个方法应该返回一个`DateTime`实例：

```php
use DateTime;

/**
 * Determine the time at which the job should timeout.
 */
public function retryUntil(): DateTime
{
    return now()->plus(minutes: 10);
}
```

如果同时定义了`retryUntil`和`tries`，则Laravel优先于`retryUntil`方法。

或者，您可以使用任务类上的`RetryFor`属性定义相对重试窗口：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\RetryFor;

#[RetryFor(hours: 1)]
class ProcessPodcast implements ShouldQueue
{
    use Queueable;
}
```

第一个参数指定持续时间（以秒为单位），或者您可以传递命名的`minutes`和`hours`参数：

```php
#[RetryFor(90)]
#[RetryFor(minutes: 10)]
#[RetryFor(hours: 4)]
#[RetryFor(hours: 1, minutes: 30)]
```

如果在任务类上定义了`retryUntil`方法或属性，则它优先于`RetryFor`属性。

> [!NOTE]
> 您还可以在[排队事件监听器](/docs/{{version}}/events#queued-event-listeners)和[排队通知](/docs/{{version}}/notifications#queueing-notifications)上定义`Tries`或`RetryFor`属性或`retryUntil`方法。

<a name="max-exceptions"></a>
#### 最大例外数

有时你可能希望指定一个任务可以尝试多次，但如果重试是由给定数量的未处理异常触发的（而不是直接由`release`方法释放），则该任务应该失败。为此，您可以在您的工作类别中使用`Tries`和`MaxExceptions`属性：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\MaxExceptions;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Support\Facades\Redis;

#[Tries(25)]
#[MaxExceptions(3)]
class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        Redis::throttle('key')->allow(10)->every(60)->then(function () {
            // Lock obtained, process the podcast...
        }, function () {
            // Unable to obtain lock...
            return $this->release(10);
        });
    }
}
```

在此示例中，如果应用程序无法获取 Redis 锁，任务将被释放 10 秒，并且将继续重试最多 25 次。但是，如果任务抛出三个未处理的异常，任务将会失败。

默认情况下，由于工作进程崩溃或被终止（例如内存不足）而结束的尝试不计入任务的最大异常数。如果您希望这些尝试算作例外，您可以将`CountCrashesAsExceptions`属性添加到您的工作类别中：

```php
use Illuminate\Queue\Attributes\CountCrashesAsExceptions;
use Illuminate\Queue\Attributes\MaxExceptions;
use Illuminate\Queue\Attributes\Tries;

#[Tries(25)]
#[MaxExceptions(3)]
#[CountCrashesAsExceptions]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

当此属性存在时，工作线程会在任务处理时将标记存储在应用程序的缓存中。如果下次尝试任务时标记仍然存在，则前一次尝试将被视为例外。

<a name="stopping-retries-by-exception"></a>
#### 因异常而停止重试

有时，异常表明队列任务应该立即失败，而不是被释放以进行另一次尝试。您可以使用应用程序的`bootstrap/app.php`文件中的`dontRetry`异常方法配置异常类型以停止任务重试：

```php
use App\Exceptions\InvalidPodcastSourceException;
use Illuminate\Foundation\Configuration\Exceptions;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->dontRetry([
        InvalidPodcastSourceException::class,
    ]);
})
```

如果您需要更多地控制何时停止重试，您可以提供对`dontRetryWhen`方法的关闭。当关闭返回`true`时，任务将被标记为失败，并且不会重试：

```php
use App\Exceptions\PodcastProcessingException;
use Illuminate\Foundation\Configuration\Exceptions;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->dontRetryWhen(function (PodcastProcessingException $e) {
        return $e->reason() === 'Subscription expired';
    });
})
```

<a name="timeout"></a>
#### 超时

通常，您大致知道队列任务预计需要多长时间。因此，Laravel允许您指定一个“超时”值。默认情况下，超时值为 60 秒。如果任务的处理时间超过超时值指定的秒数，则处理该任务的工作程序将退出并出现错误。通常情况下，worker 会通过[在您的服务器上配置的进程管理器](#supervisor-configuration)自动重启。

任务可以运行的最大秒数可以使用Artisan命令行上的`--timeout`开关指定：

```shell
php artisan queue:work --timeout=30
```

如果任务因持续超时而超出其最大尝试次数，则会将其标记为失败。

您还可以使用任务类上的`Timeout`属性来定义任务允许运行的最大秒数。如果在任务上指定了超时，它将优先于在命令行上指定的任何超时：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\Timeout;

#[Timeout(120)]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

有时，IO 阻塞进程（例如套接字或传出 HTTP 连接）可能不遵守您指定的超时。因此，在使用这些功能时，您应该始终尝试使用它们的 API 来指定超时。例如，当使用[狂饮](https://docs.guzzlephp.org)时，您应该始终指定连接和请求超时值。

> [!WARNING]
> 必须安装[PCNTL](https://www.php.net/manual/en/book.pcntl.php) PHP扩展才能指定任务超时。此外，任务的“超时”值应始终小于其[“之后重试”](#job-expiration)值。否则，任务可能会在实际完成执行或超时之前重新尝试。当用`--once`选项调用`queue:work`命令时，`--timeout`选项无效。

<a name="failing-on-timeout"></a>
#### 超时失败

如果您想指示某个任务在超时时应标记为[失败了](#dealing-with-failed-jobs)，您可以在任务类上使用`FailOnTimeout`属性：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\FailOnTimeout;

#[FailOnTimeout]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

> [!NOTE]
> 默认情况下，当任务超时时，它会消耗一次尝试并被释放回队列（如果允许重试）。但是，如果您将任务配置为超时失败，则无论尝试设置的值如何，都不会重试。

<a name="sqs-fifo-and-fair-queues"></a>
### SQS FIFO 和公平队列

Laravel支持[Amazon SQS FIFO（先进先出）](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html)、[公平](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fair-queues.html)队列。 FIFO 队列允许您按照任务发送的确切顺序处理任务，同时通过消息重复数据删除确保一次性处理。

FIFO 队列需要消息组 ID 来确定哪些任务可以并行处理。具有相同组ID的任务是顺序处理的，而具有不同组ID的消息可以并发处理。

Laravel提供了一种链式`onGroup`方法来在调度任务时指定消息组ID：

```php
ProcessOrder::dispatch($order)
    ->onGroup("customer-{$order->customer_id}");
```

如果您将任务调度到 SQS FIFO 队列而未指定消息组，Laravel将使用队列名称作为消息组 ID。

SQS FIFO 队列支持消息重复数据删除，以确保一次性处理。在任务类中实现`deduplicationId`方法来提供自定义重复数据删除ID：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ProcessSubscriptionRenewal implements ShouldQueue
{
    use Queueable;

    // ...

    /**
     * Get the job's deduplication ID.
     */
    public function deduplicationId(): string
    {
        return "renewal-{$this->subscription->id}";
    }
}
```

<a name="fair-queues"></a>
#### 公平队列

如果您使用的是 SQS 标准队列，则设置消息组可启用公平排队。换句话说，一旦您分配组，SQS 将使用它们来维持跨租户/工作负载的公平交付。不需要额外的Laravel配置。

您也可以直接在任务上定义一个`messageGroup`方法，而不是在调度时调用`onGroup`：

```php
<?php

namespace App\Jobs;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ProcessOrder implements ShouldQueue
{
    use Queueable;

    // ...

    /**
     * Get the job's message group.
     */
    public function messageGroup(): string
    {
        return "customer-{$this->order->customer_id}";
    }
}
```

<a name="fifo-listeners-mail-and-notifications"></a>
#### FIFO 监听器、邮件和通知

使用 FIFO 队列时，您还需要在监听器、邮件和通知上定义消息组。或者，您可以将这些对象的排队实例分派到非 FIFO 队列。

要为[排队事件监听器](/docs/{{version}}/events#queued-event-listeners)定义消息组，请在监听器上定义`messageGroup`方法。您还可以选择定义一个`deduplicator`方法，该方法接收事件并返回一个生成重复数据删除 ID 的闭包：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Closure;

class SendShipmentNotification
{
    // ...

    /**
     * Get the job's message group.
     */
    public function messageGroup(): string
    {
        return 'shipments';
    }

    /**
     * Get the job's deduplicator.
     */
    public function deduplicator(OrderShipped $event): Closure
    {
        return fn () => "shipment-notification-{$event->order->id}";
    }
}
```

当发送要在 FIFO 队列中排队的[邮件消息](/docs/{{version}}/mail)时，您应该在发送通知时调用`onGroup`方法，也可以选择调用`withDeduplicator`方法：

```php
use App\Mail\InvoicePaid;
use Illuminate\Support\Facades\Mail;

$invoicePaid = (new InvoicePaid($invoice))
    ->onGroup('invoices')
    ->withDeduplicator(fn () => 'invoices-'.$invoice->id);

Mail::to($request->user())->send($invoicePaid);
```

当发送要在 FIFO 队列中排队的[通知](/docs/{{version}}/notifications)时，您应该在发送通知时调用`onGroup`方法，也可以选择调用`withDeduplicator`方法：

```php
use App\Notifications\InvoicePaid;

$invoicePaid = (new InvoicePaid($invoice))
    ->onGroup('invoices')
    ->withDeduplicator(fn () => 'invoices-'.$invoice->id);

$user->notify($invoicePaid);
```

<a name="queue-failover"></a>
### 队列故障转移

`failover`队列驱动程序在将任务推送到队列时提供自动故障转移功能。如果`failover`配置的主队列连接由于任何原因失败，Laravel将自动尝试将任务推送到列表中下一个配置的连接。这对于确保队列可靠性至关重要的生产环境中的高可用性特别有用。

要配置故障转移队列连接，请指定`failover`驱动程序并提供要按顺序尝试的连接名称数组。默认情况下，Laravel在应用程序的`config/queue.php`配置文件中包含示例故障转移配置：

```php
'failover' => [
    'driver' => 'failover',
    'connections' => [
        'redis',
        'database',
        'sync',
    ],
],
```

配置使用`failover`驱动程序的连接后，您需要在应用程序的`.env`文件中将故障转移连接设置为默认队列连接，以使用故障转移功能：

```ini
QUEUE_CONNECTION=failover
```

接下来，为故障转移连接列表中的每个连接至少启动一个工作线程：

```shell
php artisan queue:work redis
php artisan queue:work database
```

> [!NOTE]
> 您不需要使用`sync`、`background`或`deferred`队列驱动程序来运行连接工作线程，因为这些驱动程序在当前PHP进程中处理任务。

当队列连接操作失败并激活故障转移时，Laravel将调度`Illuminate\Queue\Events\QueueFailedOver`事件，允许您报告或记录队列连接失败。

> [!NOTE]
> 如果您使用Laravel Horizon，请记住Horizon仅管理Redis队列。如果您的故障转移列表包括`database`，您应该在Horizon旁边运行常规的`php artisan queue:work database`过程。

<a name="error-handling"></a>
### 错误处理

如果在处理任务时引发异常，该任务将自动释放回队列，以便可以再次尝试。该任务将继续被释放，直到尝试次数达到您的应用程序允许的最大次数为止。最大尝试次数由`queue:work` Artisan命令上使用的`--tries`开关定义。或者，可以在任务类别本身上定义最大尝试次数。有关运行队列工作程序的更多信息[可以在下面找到](#running-the-queue-worker)。

<a name="manually-releasing-a-job"></a>
#### 手动发布任务

有时您可能希望手动将任务释放回队列中，以便稍后可以再次尝试。您可以通过调用`release`方法来完成此操作：

```php
/**
 * Execute the job.
 */
public function handle(): void
{
    // ...

    $this->release();
}
```

默认情况下，`release`方法会将任务释放回队列中以立即处理。但是，您可以通过将整数或日期实例传递给`release`方法来指示队列在给定的秒数过去之前不让任务可供处理：

```php
$this->release(10);

$this->release(now()->plus(seconds: 10));
```

如果您的任务定义了[退避](#dealing-with-failed-jobs)，您可以使用`releaseUsingBackoff`方法来释放任务，并使用其回退为当前尝试指定的延迟。当退避是一个数组并且任务尝试的次数多于数组中的值时，将使用最后一个值。如果任务没有定义退避，则将其释放以立即处理：

```php
use Illuminate\Queue\Attributes\Backoff;

#[Backoff([10, 30, 60])]
class CheckPaymentStatus implements ShouldQueue
{
    /**
     * Execute the job.
     */
    public function handle(): void
    {
        if ($this->payment->isPending()) {
            $this->releaseUsingBackoff();

            return;
        }

        // ...
    }
}
```

<a name="manually-failing-a-job"></a>
#### 手动使任务失败

有时您可能需要手动将任务标记为“失败”。为此，您可以调用`fail`方法：

```php
/**
 * Execute the job.
 */
public function handle(): void
{
    // ...

    $this->fail();
}
```

如果你想因为捕获到异常而将你的任务标记为失败，你可以将异常传递给`fail`方法。或者，为了方便起见，您可以传递字符串错误消息，该消息将为您转换为异常：

```php
$this->fail($exception);

$this->fail('Something went wrong.');
```

> [!NOTE]
> 有关失败任务的更多信息，请查看[处理工作失败的文档](#dealing-with-failed-jobs)。

<a name="fail-jobs-on-exceptions"></a>
#### 因特定异常而导致任务失败

`FailOnException` [任务中间件](#job-middleware)允许您在抛出特定异常时短路重试。这允许重试暂时性异常（例如外部 API 错误），但在持久性异常（例如用户权限被撤销）上永久失败任务：

```php
<?php

namespace App\Jobs;

use App\Models\User;
use Illuminate\Auth\Access\AuthorizationException;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Queue\Middleware\FailOnException;
use Illuminate\Support\Facades\Http;

#[Tries(3)]
class SyncChatHistory implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public User $user,
    ) {}

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        $this->user->authorize('sync-chat-history');

        $response = Http::throw()->get(
            "https://chat.laravel.test/?user={$this->user->uuid}"
        );

        // ...
    }

    /**
     * Get the middleware the job should pass through.
     */
    public function middleware(): array
    {
        return [
            new FailOnException([AuthorizationException::class])
        ];
    }
}
```

<a name="job-batching"></a>
## 任务批处理

Laravel的任务批处理功能使您可以轻松地并行执行一组任务，然后在该批任务执行完成后执行某些操作。

在开始之前，您应该创建一个数据库迁移来构建一个表，该表将包含有关任务批次的元信息，例如其完成百分比。这个迁移可以使用`make:queue-batches-table` Artisan命令生成：

```shell
php artisan make:queue-batches-table

php artisan migrate
```

<a name="defining-batchable-jobs"></a>
### 定义可批处理任务

要定义可批处理的任务，您应该照常[创建一个可队列任务](#creating-jobs)；但是，您应该将`Illuminate\Bus\Batchable`trait添加到工作类别中。此trait提供对`batch`方法的访问，该方法可用于检索任务正在执行的当前批处理：

```php
<?php

namespace App\Jobs;

use Illuminate\Bus\Batchable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ImportCsv implements ShouldQueue
{
    use Batchable, Queueable;

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        if ($this->batch()->cancelled()) {
            // Determine if the batch has been cancelled...

            return;
        }

        // Import a portion of the CSV file...
    }
}
```

<a name="dispatching-batches"></a>
### 发货批次

要调度一批任务，应该使用`Bus`门面的`batch`方法。当然，批处理主要在与完成回调结合使用时有用。因此，您可以使用`then`、`catch`、`finally`方法来定义批次的完成回调。每个回调在被调用时都会收到一个`Illuminate\Bus\Batch`实例。

当运行多个队列工作程序时，批处理中的任务将并行处理。因此，任务完成的顺序可能与它们添加到批次中的顺序不同。有关如何按顺序运行一系列任务的信息，请参阅[任务链和批次](#chains-and-batches)上的文档。

在此示例中，我们假设正在对一批任务进行排队，每个任务处理 CSV 文件中给定数量的行：

```php
use App\Jobs\ImportCsv;
use Illuminate\Bus\Batch;
use Illuminate\Support\Facades\Bus;
use Throwable;

$batch = Bus::batch([
    new ImportCsv(1, 100),
    new ImportCsv(101, 200),
    new ImportCsv(201, 300),
    new ImportCsv(301, 400),
    new ImportCsv(401, 500),
])->before(function (Batch $batch) {
    // The batch has been created but no jobs have been added...
})->progress(function (Batch $batch) {
    // A single job has completed successfully...
})->then(function (Batch $batch) {
    // All jobs completed successfully...
})->catch(function (Batch $batch, Throwable $e) {
    // Batch job failure detected...
})->finally(function (Batch $batch) {
    // The batch has finished executing...
})->dispatch();

return $batch->id;
```

批次的 ID 可通过`$batch->id`属性访问，在发货后可用于[查询Laravel命令总线](#inspecting-batches)获取有关该批次的信息。

> [!WARNING]
> 由于批量回调是由Laravel队列序列化并稍后执行的，因此不应在回调中使用`$this`变量。此外，由于批处理任务包含在数据库事务中，因此触发隐式提交的数据库语句不应在任务中执行。

<a name="naming-batches"></a>
#### 命名批次

如果批次被命名，一些工具如[Laravel Horizon](/docs/{{version}}/horizon)和[Laravel 望远镜](/docs/{{version}}/telescope)可能会为批次提供更用户友好的调试信息。要为批次指定任意名称，可以在定义批次时调用`name`方法：

```php
$batch = Bus::batch([
    // ...
])->then(function (Batch $batch) {
    // All jobs completed successfully...
})->name('Import CSV')->dispatch();
```

<a name="batch-connection-queue"></a>
#### 批量连接和队列

如果您想指定批量任务所使用的连接和队列，可以使用`onConnection`和`onQueue`方法。所有批处理任务必须在同一连接和队列中执行：

```php
$batch = Bus::batch([
    // ...
])->then(function (Batch $batch) {
    // All jobs completed successfully...
})->onConnection('redis')->onQueue('imports')->dispatch();
```

<a name="chains-and-batches"></a>
### 任务链和批次

您可以通过将链接的任务放入数组中来定义批次内的一组[连锁工作](#job-chaining)。例如，我们可以并行执行两个任务链，并在两个任务链都完成处理时执行回调：

```php
use App\Jobs\ReleasePodcast;
use App\Jobs\SendPodcastReleaseNotification;
use Illuminate\Bus\Batch;
use Illuminate\Support\Facades\Bus;

Bus::batch([
    [
        new ReleasePodcast(1),
        new SendPodcastReleaseNotification(1),
    ],
    [
        new ReleasePodcast(2),
        new SendPodcastReleaseNotification(2),
    ],
])->then(function (Batch $batch) {
    // All jobs completed successfully...
})->dispatch();
```

相反，您可以通过在链中定义批次来在[链条](#job-chaining)内运行批次任务。例如，您可以首先运行一批任务来发布多个播客，然后运行一批任务来发送发布通知：

```php
use App\Jobs\FlushPodcastCache;
use App\Jobs\ReleasePodcast;
use App\Jobs\SendPodcastReleaseNotification;
use Illuminate\Support\Facades\Bus;

Bus::chain([
    new FlushPodcastCache,
    Bus::batch([
        new ReleasePodcast(1),
        new ReleasePodcast(2),
    ]),
    Bus::batch([
        new SendPodcastReleaseNotification(1),
        new SendPodcastReleaseNotification(2),
    ]),
])->dispatch();
```

<a name="adding-jobs-to-batches"></a>
### 批量添加任务

有时，从批处理任务中向批处理添加其他任务可能很有用。当您需要批处理数千个任务（这些任务在 Web 请求期间可能需要很长时间才能分派）时，此模式非常有用。因此，您可能希望分派第一批“加载器”任务，以便用更多任务来补充该批任务：

```php
$batch = Bus::batch([
    new LoadImportBatch,
    new LoadImportBatch,
    new LoadImportBatch,
])->then(function (Batch $batch) {
    // All jobs completed successfully...
})->name('Import Contacts')->dispatch();
```

在此示例中，我们将使用`LoadImportBatch`任务通过其他任务来填充批次。为此，我们可以在批处理实例上使用`add`方法，该实例可以通过任务的`batch`方法访问：

```php
use App\Jobs\ImportContacts;
use Illuminate\Support\Collection;

/**
 * Execute the job.
 */
public function handle(): void
{
    if ($this->batch()->cancelled()) {
        return;
    }

    $this->batch()->add(Collection::times(1000, function () {
        return new ImportContacts;
    }));
}
```

> [!WARNING]
> 您只能将属于同一批次的任务中的任务添加到批次中。

<a name="inspecting-batches"></a>
### 检验批次

提供给批次完成回调的`Illuminate\Bus\Batch`实例具有多种属性和方法，可帮助您与给定批次的任务进行交互和检查：

```php
// The UUID of the batch...
$batch->id;

// The name of the batch (if applicable)...
$batch->name;

// The number of jobs assigned to the batch...
$batch->totalJobs;

// The number of jobs that have not been processed by the queue...
$batch->pendingJobs;

// The number of jobs that have failed...
$batch->failedJobs;

// The number of jobs that have been processed thus far...
$batch->processedJobs();

// The completion percentage of the batch (0-100)...
$batch->progress();

// Indicates if the batch has finished executing...
$batch->finished();

// Cancel the execution of the batch...
$batch->cancel();

// Indicates if the batch has been cancelled...
$batch->cancelled();
```

<a name="returning-batches-from-routes"></a>
#### 从路由返回批次

所有`Illuminate\Bus\Batch`实例都是 JSON 可序列化的，这意味着您可以直接从应用程序的其中一个路由返回它们，以检索包含批次信息（包括其完成进度）的 JSON 有效负载。这样可以方便地在应用程序的 UI 中显示有关批次完成进度的信息。

要通过 ID 检索批次，您可以使用`Bus`门面的`findBatch`方法：

```php
use Illuminate\Support\Facades\Bus;
use Illuminate\Support\Facades\Route;

Route::get('/batch/{batchId}', function (string $batchId) {
    return Bus::findBatch($batchId);
});
```

<a name="cancelling-batches"></a>
### 取消批次

有时您可能需要取消给定批次的执行。这可以通过在`Illuminate\Bus\Batch`实例上调用`cancel`方法来完成：

```php
/**
 * Execute the job.
 */
public function handle(): void
{
    if ($this->user->exceedsImportLimit()) {
        $this->batch()->cancel();

        return;
    }

    if ($this->batch()->cancelled()) {
        return;
    }
}
```

正如您在前面的示例中可能已经注意到的那样，批处理任务通常应在继续执行之前确定其相应的批处理是否已被取消。不过，为了方便起见，您也可以将`SkipIfBatchCancelled` [中间件](#job-middleware)指定给任务。正如其名称所示，如果对应的批次已被取消，该中间件将指示Laravel不处理该任务：

```php
use Illuminate\Queue\Middleware\SkipIfBatchCancelled;

/**
 * Get the middleware the job should pass through.
 */
public function middleware(): array
{
    return [new SkipIfBatchCancelled];
}
```

<a name="batch-failures"></a>
### 批量失败

当批量任务失败时，将调用`catch`回调（如果已分配）。仅针对批处理中失败的第一个任务调用此回调。

<a name="allowing-failures"></a>
#### 允许失败

当批次内的任务失败时，Laravel会自动将该批次标记为“已取消”。如果您愿意，您可以禁用此行为，以便任务失败时不会自动将批次标记为已取消。这可以通过在分派批次时调用`allowFailures`方法来完成：

```php
$batch = Bus::batch([
    // ...
])->then(function (Batch $batch) {
    // All jobs completed successfully...
})->allowFailures()->dispatch();
```

您可以选择为`allowFailures`方法提供一个闭包，该方法将在每次任务失败时执行：

```php
$batch = Bus::batch([
    // ...
])->allowFailures(function (Batch $batch, $exception) {
    // Handle individual job failures...
})->dispatch();
```

<a name="retrying-failed-batch-jobs"></a>
#### 重试失败的批处理任务

为了方便起见，Laravel提供了`queue:retry-batch` Artisan命令，允许您轻松重试给定批次的所有失败任务。此命令接受应重试失败任务的批处理的 UUID：

```shell
php artisan queue:retry-batch 32dbc76c-4f82-4749-b610-a639fe0099b5
```

<a name="pruning-batches"></a>
### 修剪批次

如果不进行剪枝，`job_batches`表可以很快积累记录。为了缓解这种情况，您应该每天运行[时间表](/docs/{{version}}/scheduling) `queue:prune-batches` Artisan命令：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('queue:prune-batches')->daily();
```

默认情况下，所有超过 24 小时的已完成批次都将被修剪。调用该命令时可以使用`hours`选项来确定批量数据的保留时间。例如，以下命令将删除 48 小时前完成的所有批次：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('queue:prune-batches --hours=48')->daily();
```

有时，您的`job_batches`表可能会累积从未成功完成的批次的批次记录，例如任务失败且该任务从未成功重试的批次。您可以使用`unfinished`选项指示`queue:prune-batches`命令修剪这些未完成的批次记录：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('queue:prune-batches --hours=48 --unfinished=72')->daily();
```

同样，您的`job_batches`表也可能会累积已取消批次的批次记录。您可以使用`cancelled`选项指示`queue:prune-batches`命令删除这些已取消的批次记录：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('queue:prune-batches --hours=48 --cancelled=72')->daily();
```

<a name="storing-batches-in-dynamodb"></a>
### 在 DynamoDB 中存储批次

Laravel还支持在[动态数据库](https://aws.amazon.com/dynamodb)中存储批次元信息而不是关系数据库。但是，您需要手动创建 DynamoDB 表来存储所有批次记录。

通常，该表应命名为`job_batches`，但您应该根据应用程序的`queue`配置文件中的`queue.batching.table`配置值的值来命名该表。

<a name="dynamodb-batch-table-configuration"></a>
#### DynamoDB 批处理表配置

`job_batches`表应该有一个名为`application`的字符串主分区键和一个名为`id`的字符串主排序键。键的`application`部分将包含应用程序的名称，由应用程序的`app`配置文件中的`name`配置值定义。由于应用程序名称是 DynamoDB 表键的一部分，因此您可以使用同一个表来存储多个Laravel个应用程序的任务批次。

另外，如果您想利用[自动批量修剪](#pruning-batches-in-dynamodb)，您可以为您的表定义`ttl`属性。

<a name="dynamodb-configuration"></a>
#### DynamoDB 配置

接下来，安装 AWS SDK，以便您的Laravel应用程序可以与 Amazon DynamoDB 通信：

```shell
composer require aws/aws-sdk-php
```

然后将`queue.batching.driver`配置选项的值设置为`dynamodb`。另外，您还应该在`batching`配置数组中定义`key`、`secret`、`region`配置选项。这些选项将用于向 AWS 进行身份验证。使用`dynamodb`驱动时，不需要`queue.batching.database`配置选项：

```php
'batching' => [
    'driver' => env('QUEUE_BATCHING_DRIVER', 'dynamodb'),
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'table' => 'job_batches',
],
```

<a name="pruning-batches-in-dynamodb"></a>
#### DynamoDB 中的批量修剪

当使用[动态数据库](https://aws.amazon.com/dynamodb)存储任务批次信息时，用于修剪存储在关系数据库中的批次的典型修剪命令将不起作用。相反，您可以使用[DynamoDB 的本机 TTL 功能](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html)自动删除旧批次的记录。

如果您使用`ttl`属性定义 DynamoDB 表，则可以定义配置参数来指示Laravel如何修剪批量记录。 `queue.batching.ttl_attribute`配置值定义保存 TTL 的属性名称，而`queue.batching.ttl`配置值定义相对于上次更新记录的时间，可以从 DynamoDB 表中删除批量记录的秒数：

```php
'batching' => [
    'driver' => env('QUEUE_BATCHING_DRIVER', 'dynamodb'),
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'table' => 'job_batches',
    'ttl_attribute' => 'ttl',
    'ttl' => 60 * 60 * 24 * 7, // 7 days...
],
```

<a name="queueing-closures"></a>
## 排队关闭

您也可以分派一个闭包，而不是将任务类分派到队列。这对于需要在当前请求周期之外执行的快速、简单的任务非常有用。将闭包分派到队列时，闭包的代码内容经过加密签名，以便在传输过程中无法修改：

```php
use App\Models\Podcast;

$podcast = Podcast::find(1);

dispatch(function () use ($podcast) {
    $podcast->publish();
});
```

要为排队的闭包分配一个名称，该名称可以被队列报告仪表板使用，并通过`queue:work`命令显示，您可以使用`name`方法：

```php
dispatch(function () {
    // ...
})->name('Publish Podcast');
```

使用`catch`方法，您可以提供一个闭包，如果排队的闭包在耗尽所有队列的[配置的重试尝试](#max-job-attempts-and-timeout)后未能成功完成，则应执行该闭包：

```php
use Throwable;

dispatch(function () use ($podcast) {
    $podcast->publish();
})->catch(function (Throwable $e) {
    // This job has failed...
});
```

> [!WARNING]
> 由于`catch`回调被序列化并由Laravel队列稍后执行，因此您不应该在`catch`回调中使用`$this`变量。

<a name="running-the-queue-worker"></a>
## 运行队列工作进程

<a name="the-queue-work-command"></a>
### `queue:work`命令

Laravel包括一个Artisan命令，该命令将启动队列工作程序并在新任务被推入队列时处理它们。您可以使用`queue:work` Artisan命令来运行worker。请注意，一旦`queue:work`命令启动，它将继续运行，直到手动停止或您关闭终端：

```shell
php artisan queue:work
```

> [!NOTE]
> 要保持`queue:work`进程在后台永久运行，您应该使用进程监视器（例如[主管](#supervisor-configuration)）来确保队列工作程序不会停止运行。

如果您希望在命令的输出中包含已处理的任务 ID、连接名称和队列名称，则可以在调用`queue:work`命令时包含`-v`标志：

```shell
php artisan queue:work -v
```

请记住，队列工作进程是长期存在的进程，并将启动的应用程序状态存储在内存中。因此，他们在启动后不会注意到您的代码库中的更改。所以，在您的部署过程中，一定要[重新启动您的队列工作进程](#queue-workers-and-deployment)。此外，请记住，应用程序创建或修改的任何静态状态都不会在任务之间自动重置。

或者，您也可以运行`queue:listen`命令。使用`queue:listen`命令时，当您想要重新加载更新的代码或重置应用程序状态时，无需手动重新启动worker；然而，该命令的效率明显低于`queue:work`命令：

```shell
php artisan queue:listen
```

<a name="running-multiple-queue-workers"></a>
#### 运行多个队列工作进程

要将多个工作进程分配到队列并同时处理任务，您只需启动多个`queue:work`个进程即可。这可以通过终端中的多个选项卡在本地完成，也可以使用流程管理器的配置设置在生产中完成。 [使用主管时](#supervisor-configuration)，可以使用`numprocs`配置值。

<a name="specifying-the-connection-queue"></a>
#### 指定连接和队列

您还可以指定工作进程应使用哪个队列连接。传递给`work`命令的连接名称应与`config/queue.php`配置文件中定义的连接之一相对应：

```shell
php artisan queue:work redis
```

默认情况下，`queue:work`命令仅处理给定连接上默认队列的任务。但是，您可以通过仅处理给定连接的特定队列来进一步自定义队列工作程序。例如，如果您的所有电子邮件都在`redis`队列连接上的`emails`队列中处理，您可以发出以下命令来启动仅处理该队列的工作程序：

```shell
php artisan queue:work redis --queue=emails
```

<a name="processing-a-specified-number-of-jobs"></a>
#### 处理指定数量的任务

`--once`选项可用于指示工作进程仅处理队列中的单个任务：

```shell
php artisan queue:work --once
```

`--max-jobs`选项可以用来指示worker处理给定数量的任务然后退出。当与[主管](#supervisor-configuration)结合使用时，此选项可能很有用，以便您的工作进程在处理给定数量的任务后自动重新启动，释放他们可能积累的任何内存：

```shell
php artisan queue:work --max-jobs=1000
```

<a name="processing-all-queued-jobs-then-exiting"></a>
#### 处理所有队列任务然后退出

`--stop-when-empty`选项可用于指示worker处理完所有任务，然后优雅退出。如果您希望在队列为空后关闭容器，则在处理 Docker 容器内的Laravel个队列时，此选项非常有用：

```shell
php artisan queue:work --stop-when-empty
```

<a name="processing-jobs-for-a-given-number-of-seconds"></a>
#### 在给定的秒数内处理任务

`--max-time`选项可用于指示工作进程在给定的秒数内处理任务，然后退出。当与[主管](#supervisor-configuration)结合使用时，此选项可能很有用，以便您的工作进程在处理给定时间的任务后自动重新启动，释放他们可能积累的任何内存：

```shell
# Process jobs for one hour and then exit...
php artisan queue:work --max-time=3600
```

<a name="worker-sleep-duration"></a>
#### 工作进程睡眠时间

当队列中有可用任务时，工作进程将继续处理任务，任务之间不会有任何延迟。然而，`sleep`选项决定了如果没有可用的工作，工作进程将“睡眠”多少秒。当然，在睡眠时，worker不会处理任何新的任务：

```shell
php artisan queue:work --sleep=3
```

<a name="maintenance-mode-queues"></a>
#### 维护模式和队列

当您的申请处于[维护方式](/docs/{{version}}/configuration#maintenance-mode)时，不会处理任何队列任务。一旦应用程序退出维护模式，任务将继续正常处理。

要强制队列工作进程在启用维护模式的情况下处理任务，您可以使用`--force`选项：

```shell
php artisan queue:work --force
```

<a name="resource-considerations"></a>
#### 资源考虑因素

`--memory`选项指定工作线程应退出的内存限制（以兆字节为单位）。默认情况下，此限制为 128 兆字节。您还可以指定PHP配置的`memory_limit`的百分比：

```shell
php artisan queue:work --memory=60%
```

基于百分比的限制需要有限的PHP `memory_limit`。如果PHP的内存限制是无限的（`-1`），请改为使用以兆字节为单位的限制。像[主管](#supervisor-configuration)这样的进程监视器可以在worker退出后自动重启。

守护进程队列工作进程在处理每个任务之前不会“重新启动”框架。因此，您应该在每个任务完成后释放所有繁重的资源。例如，如果您正在用[GD库](https://www.php.net/manual/en/book.image.php)执行[图像处理](/docs/{{version}}/images)，那么当您处理完图像后，应该用`imagedestroy`释放内存。

<a name="queue-priorities"></a>
### 队列优先级

有时您可能希望优先考虑队列的处理方式。例如，在您的`config/queue.php`配置文件中，您可以将`redis`连接的默认`queue`设置为`low`。然而，有时您可能希望将任务推送到`high`优先级队列，如下所示：

```php
dispatch((new Job)->onQueue('high'));
```

要启动一个工作程序，在继续处理`low`队列上的任何任务之前验证所有`high`队列任务是否已处理，请将逗号分隔的队列名称列表传递给`work`命令：

```shell
php artisan queue:work --queue=high,low
```

<a name="queue-workers-and-deployment"></a>
### 队列工作进程和部署

由于队列工作进程是长期存在的进程，因此如果不重新启动，它们将不会注意到代码的更改。因此，使用队列工作进程部署应用程序的最简单方法是在部署过程中重新启动工作线程。您可以通过发出`queue:restart`命令来正常重启所有worker：

```shell
php artisan queue:restart
```

此命令将指示所有队列工作进程在处理完当前任务后正常退出，以便不会丢失现有任务。由于执行`queue:restart`命令时队列工作程序将退出，因此您应该运行诸如[主管](#supervisor-configuration)之类的进程管理器来自动重新启动队列工作程序。

> [!NOTE]
> 队列使用[缓存](/docs/{{version}}/cache)来存储重启信号，因此在使用此功能之前，您应该验证是否为您的应用程序正确配置了缓存驱动程序。

<a name="reacting-to-worker-signals"></a>
### 对工作进程信号做出反应

当队列worker在处理任务时收到`SIGQUIT`、`SIGTERM`、`SIGINT`等终止信号时，worker将完成当前任务并退出。但是，您的任务可能需要在服务器或容器编排器停止进程之前对信号做出反应。例如，长时间运行的导入任务可能需要停止提取新记录并保存其当前进度。

要对任务内的工作进程信号做出反应，请实现`Illuminate\Contracts\Queue\Interruptible`接口并在任务中定义`interrupted`方法。 Worker收到的信号号会传递给`interrupted`方法：

```php
<?php

namespace App\Jobs;

use App\Models\Import;
use Illuminate\Contracts\Queue\Interruptible;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class ImportProducts implements ShouldQueue, Interruptible
{
    use Queueable;

    protected bool $shouldStop = false;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public Import $import,
    ) {}

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        foreach ($this->import->pendingRows() as $row) {
            if ($this->shouldStop) {
                break;
            }

            // Import the product row...
        }

        $this->import->saveProgress();
    }

    /**
     * Handle a signal received by the queue worker.
     */
    public function interrupted(int $signal): void
    {
        $this->shouldStop = true;
    }
}
```

仅当任务当前正在运行时工作线程接收到进程信号时，才会调用`interrupted`方法。它不能替代[超时](#worker-timeouts)或工作的[`failed`方法](#cleaning-up-after-failed-jobs)。

<a name="job-expirations-and-timeouts"></a>
### 任务过期和超时

<a name="job-expiration"></a>
#### 工作到期

在你的`config/queue.php`配置文件中，每个队列连接定义了一个`retry_after`选项。此选项指定队列连接在重试正在处理的任务之前应等待的秒数。例如，如果将`retry_after`的值设置为`90`，则如果任务已处理90秒而没有被释放或删除，则该任务将被释放回队列中。通常，您应该将`retry_after`值设置为您的任务完成处理所需合理时间的最大秒数。

> [!WARNING]
> 唯一不包含`retry_after`值的队列连接是 Amazon SQS。 SQS 将根据 AWS 控制台中管理的[默认可见性超时](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/AboutVT.html)重试任务。

<a name="worker-timeouts"></a>
#### 工作线程超时

`queue:work` Artisan命令公开`--timeout`选项。默认情况下，`--timeout`值为 60 秒。如果任务的处理时间超过超时值指定的秒数，则处理该任务的工作程序将退出并出现错误。通常情况下，worker 会通过[在您的服务器上配置的进程管理器](#supervisor-configuration)自动重启：

```shell
php artisan queue:work --timeout=60
```

`retry_after`配置选项和`--timeout`CLI选项不同，但共同确保任务不会丢失并且任务仅成功处理一次。

> [!WARNING]
> `--timeout`值应始终比`retry_after`配置值至少短几秒。这将确保处理冻结任务的工作进程始终在重试任务之前终止。如果您的`--timeout`选项比您的`retry_after`配置值长，您的任务可能会被处理两次。

<a name="pausing-and-resuming-queue-workers"></a>
### 暂停和恢复队列工作进程

有时，您可能需要暂时阻止队列工作进程处理新任务，而不完全停止该工作线程。例如，您可能希望在系统维护期间暂停任务处理。 Laravel提供`queue:pause`和`queue:continue` Artisan命令来暂停和恢复队列工作进程。

要暂停特定队列，请提供队列连接名称和队列名称：

```shell
php artisan queue:pause database:default
```

本例中，`database`为队列连接名称，`default`为队列名称。一旦队列暂停，处理该队列中任务的任何工作进程将继续完成当前任务，但在队列恢复之前不会拾取任何新任务。

要暂停每个连接上每个队列的任务处理，请使用`--all`选项：

```shell
php artisan queue:pause --all
```

要恢复处理暂停队列上的任务，请使用`queue:continue`命令：

```shell
php artisan queue:continue database:default
```

要恢复每个连接上每个队列的任务处理，请使用`--all`选项和`queue:resume`命令：

```shell
php artisan queue:resume --all
```

恢复队列后，工作进程将立即开始处理该队列中的新任务。恢复所有队列不会恢复单独暂停的队列。请注意，暂停队列不会停止工作进程本身 - 它只会阻止工作进程处理指定队列中的新任务。

<a name="worker-restart-and-pause-signals"></a>
#### 工作进程重启和暂停信号

默认情况下，队列工作进程会在每次任务迭代时轮询缓存驱动程序以获取重新启动和暂停信号。虽然此轮询对于响应`queue:restart`和`queue:pause`命令至关重要，但它确实会带来一点性能开销。

如果您需要优化性能并且不需要这些中断功能，您可以通过调用`Queue`门面上的`withoutInterruptionPolling`方法来全局禁用此轮询。这通常应该在`AppServiceProvider`的`boot`方法中完成：

```php
use Illuminate\Support\Facades\Queue;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Queue::withoutInterruptionPolling();
}
```

或者，您可以通过在`Illuminate\Queue\Worker`类上设置静态`$restartable`或`$pausable`属性来单独禁用重新启动或暂停轮询：

```php
use Illuminate\Queue\Worker;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Worker::$restartable = false;
    Worker::$pausable = false;
}
```

> [!WARNING]
> 当中断轮询被禁用时，工作进程将不会响应`queue:restart`或`queue:pause`命令（取决于禁用哪些功能）。

<a name="supervisor-configuration"></a>
## 主管配置

在生产中，您需要一种方法来保持`queue:work`进程运行。 `queue:work`进程可能因多种原因停止运行，例如超出工作超时或执行`queue:restart`命令。

因此，您需要配置一个进程监视器，它可以检测您的`queue:work`进程何时退出并自动重新启动它们。此外，进程监视器可以让您指定要同时运行的`queue:work`个进程。 Supervisor是Linux环境中常用的进程监视器，我们将在下面的文档中讨论如何配置它。

<a name="installing-supervisor"></a>
#### 安装主管

Supervisor是Linux操作系统的进程监视器，如果`queue:work`个进程失败，它会自动重新启动它们。要在 Ubuntu 上安装 Supervisor，您可以使用以下命令：

```shell
sudo apt-get install supervisor
```

> [!NOTE]
> 如果自己配置和管理 Supervisor 听起来很困难，请考虑使用[Laravel Cloud](https://cloud.laravel.com)，它提供了一个完全托管的平台来运行Laravel队列工作进程。

<a name="configuring-supervisor"></a>
#### 配置主管

Supervisor配置文件一般存放在`/etc/supervisor/conf.d`目录下。在此目录中，您可以创建任意数量的配置文件来指示主管如何监视您的进程。例如，让我们创建一个启动并监视`queue:work`进程的`laravel-worker.conf`文件：

```ini
[program:laravel-worker]
process_name=%(program_name)s_%(process_num)02d
command=php /home/forge/app.com/artisan queue:work --sleep=3 --tries=3 --max-time=3600
autostart=true
autorestart=true
stopasgroup=true
killasgroup=true
user=forge
numprocs=8
redirect_stderr=true
stdout_logfile=/home/forge/app.com/worker.log
stopwaitsecs=3600
```

在此示例中，`numprocs`指令将指示 Supervisor 运行八个`queue:work`进程并监视所有进程，如果失败则自动重新启动它们。您应该更改配置的`command`指令以反映您所需的队列连接和工作选项。

> [!WARNING]
> 您应该确保`stopwaitsecs`的值大于您运行时间最长的任务所消耗的秒数。否则，Supervisor 可能会在处理完成之前终止该任务。

<a name="starting-supervisor"></a>
#### 起始主管

创建配置文件后，您可以使用以下命令更新 Supervisor 配置并启动进程：

```shell
sudo supervisorctl reread

sudo supervisorctl update

sudo supervisorctl start "laravel-worker:*"
```

有关Supervisor的更多信息，请查阅[主管文档](http://supervisord.org/index.html)。

<a name="dealing-with-failed-jobs"></a>
## 处理失败的任务

有时您的队列任务会失败。别担心，事情并不总是按计划进行！ Laravel包括通往[指定应尝试任务的最大次数](#max-job-attempts-and-timeout)的便捷方式。异步任务超过此尝试次数后，将被插入到`failed_jobs`数据库表中。 [同步调度任务](/docs/{{version}}/queues#synchronous-dispatching)失败的情况不会存储在该表中，并且它们的异常会立即由应用程序处理。

创建`failed_jobs`表的迁移通常已经存在于新的Laravel应用程序中。但是，如果您的应用程序不包含该表的迁移，您可以使用`make:queue-failed-table`命令来创建迁移：

```shell
php artisan make:queue-failed-table

php artisan migrate
```

当运行[队列工作进程](#running-the-queue-worker)进程时，您可以使用`queue:work`命令上的`--tries`开关指定任务应尝试的最大次数。如果您没有为`--tries`选项指定值，则任务将仅尝试一次或任务类别的`Tries`属性指定的次数：

```shell
php artisan queue:work redis --tries=3
```

使用`--backoff`选项，您可以指定在重试遇到异常的任务之前应等待多少秒Laravel。默认情况下，任务会立即释放回队列中，以便可以再次尝试：

```shell
php artisan queue:work redis --tries=3 --backoff=3
```

如果您想配置在每个任务上重试遇到异常的任务之前应等待多少秒Laravel，您可以在任务类上使用`Backoff`属性：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\Backoff;

#[Backoff(3)]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

如果你需要更复杂的逻辑来确定任务的退避时间，你可以在你的任务类上定义一个`backoff`方法：

```php
/**
 * Calculate the number of seconds to wait before retrying the job.
 */
public function backoff(): int
{
    return 3;
}
```

您可以通过定义退避值数组来轻松配置“指数”退避。在此示例中，第一次重试的重试延迟将为 1 秒，第二次重试的重试延迟为 5 秒，第三次重试的重试延迟为 10 秒，如果还有更多尝试，则后续每次重试的重试延迟为 10 秒：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\Backoff;

#[Backoff([1, 5, 10])]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

<a name="cleaning-up-after-failed-jobs"></a>
### 失败任务后的清理

当特定任务失败时，您可能希望向用户发送警报或恢复该任务部分完成的任何操作。为了实现这一点，您可以在您的任务类上定义一个`failed`方法。导致任务失败的`Throwable`实例将被传递给`failed`方法：

```php
<?php

namespace App\Jobs;

use App\Models\Podcast;
use App\Services\AudioProcessor;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Throwable;

class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public Podcast $podcast,
    ) {}

    /**
     * Execute the job.
     */
    public function handle(AudioProcessor $processor): void
    {
        // Process uploaded podcast...
    }

    /**
     * Handle a job failure.
     */
    public function failed(?Throwable $exception): void
    {
        // Send user notification of failure, etc...
    }
}
```

> [!WARNING]
> 在调用`failed`方法之前实例化一个新的任务实例；因此，在`handle`方法中可能发生的任何类属性修改都将丢失。

失败的任务不一定是遇到未处理的异常。当任务用尽所有允许的尝试时，也可能被视为失败。这些尝试可以通过多种方式进行：

<div class="content-list" markdown="1">

- 任务超时。
- 任务在执行期间遇到未处理的异常。
- 任务可以手动或通过中间件释放回队列。

</div>

如果最终尝试由于任务执行期间抛出异常而失败，则该异常将传递给任务的`failed`方法。但是，如果任务因达到允许的最大尝试次数而失败，则`$exception`将是`Illuminate\Queue\MaxAttemptsExceededException`的实例。同样，如果任务由于超过配置的超时而失败，则`$exception`将是`Illuminate\Queue\TimeoutExceededException`的实例。

<a name="retrying-failed-jobs"></a>
### 重试失败的任务

要查看已插入`failed_jobs`数据库表中的所有失败任务，可以使用`queue:failed` Artisan命令：

```shell
php artisan queue:failed
```

`queue:failed`命令会列出任务ID、连接、队列、失败时间等任务信息。任务 ID 可用于重试失败的任务。例如，要重试 ID 为`ce7bb17c-cdd8-41f0-a8ec-7b4fef4e5ece`的失败任务，请发出以下命令：

```shell
php artisan queue:retry ce7bb17c-cdd8-41f0-a8ec-7b4fef4e5ece
```

如有必要，您可以将多个 ID 传递给命令：

```shell
php artisan queue:retry ce7bb17c-cdd8-41f0-a8ec-7b4fef4e5ece 91401d2c-0784-4f43-824c-34f94a33c24d
```

您还可以重试特定队列的所有失败任务：

```shell
php artisan queue:retry --queue=name
```

要重试所有失败的任务，请执行`queue:retry`命令并传递`all`作为 ID：

```shell
php artisan queue:retry all
```

如果你想删除失败的任务，可以使用`queue:forget`命令：

```shell
php artisan queue:forget 91401d2c-0784-4f43-824c-34f94a33c24d
```

> [!NOTE]
> 当使用[Horizon](/docs/{{version}}/horizon)时，应使用`horizon:forget`命令来删除失败的任务，而不是使用`queue:forget`命令。

要从`failed_jobs`表中删除所有失败的任务，可以使用`queue:flush`命令：

```shell
php artisan queue:flush
```

`queue:flush`命令将从队列中删除所有失败的任务记录，无论失败的任务有多旧。您可以使用`--hours`选项仅删除特定小时前或更早失败的任务：

```shell
php artisan queue:flush --hours=48
```

<a name="ignoring-missing-models"></a>
### 忽略缺失的模型

当将Eloquent模型注入到任务中时，该模型会自动序列化，然后放入队列中，并在处理任务时从数据库中重新检索。但是，如果在任务等待工作进程处理时模型已被删除，您的任务可能会失败并显示`ModelNotFoundException`。

为了方便起见，您可以选择使用任务类别上的`DeleteWhenMissingModels`属性自动删除缺少模型的任务。当该属性存在时，Laravel将悄悄放弃该任务，而不引发异常：

```php
<?php

namespace App\Jobs;

use Illuminate\Queue\Attributes\DeleteWhenMissingModels;

#[DeleteWhenMissingModels]
class ProcessPodcast implements ShouldQueue
{
    // ...
}
```

<a name="pruning-failed-jobs"></a>
### 修剪失败的任务

您可以通过调用`queue:prune-failed` Artisan命令来修剪应用程序的`failed_jobs`表中的记录：

```shell
php artisan queue:prune-failed
```

默认情况下，所有超过 24 小时的失败任务记录都将被删除。如果为该命令提供`--hours`选项，则仅保留最近 N 小时内插入的失败任务记录。例如，以下命令将删除超过 48 小时前插入的所有失败任务记录：

```shell
php artisan queue:prune-failed --hours=48
```

<a name="storing-failed-jobs-in-dynamodb"></a>
### 在 DynamoDB 中存储失败的任务

Laravel还支持将失败的任务记录存储在[动态数据库](https://aws.amazon.com/dynamodb)中，而不是关系数据库表中。但是，您必须手动创建 DynamoDB 表来存储所有失败的任务记录。通常，该表应命名为`failed_jobs`，但您应该根据应用程序的`queue`配置文件中的`queue.failed.table`配置值的值来命名该表。

`failed_jobs`表应该有一个名为`application`的字符串主分区键和一个名为`uuid`的字符串主排序键。键的`application`部分将包含应用程序的名称，由应用程序的`app`配置文件中的`name`配置值定义。由于应用程序名称是 DynamoDB 表键的一部分，因此您可以使用同一个表来存储多个Laravel个应用程序的失败任务。

此外，请确保您安装 AWS 开发工具包，以便您的Laravel应用程序可以与 Amazon DynamoDB 通信：

```shell
composer require aws/aws-sdk-php
```

接下来，将`queue.failed.driver`配置选项的值设置为`dynamodb`。另外，您应该在失败的任务配置数组中定义`key`、`secret`和`region`配置选项。这些选项将用于向 AWS 进行身份验证。使用`dynamodb`驱动时，不需要`queue.failed.database`配置选项：

```php
'failed' => [
    'driver' => env('QUEUE_FAILED_DRIVER', 'dynamodb'),
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'table' => 'failed_jobs',
],
```

<a name="disabling-failed-job-storage"></a>
### 禁用失败任务存储

您可以通过将`queue.failed.driver`配置选项的值设置为`null`来指示Laravel放弃失败的任务而不存储它们。通常，这可以通过`QUEUE_FAILED_DRIVER`环境变量来完成：

```ini
QUEUE_FAILED_DRIVER=null
```

<a name="failed-job-events"></a>
### 失败的任务事件

如果您想注册一个在任务失败时调用的事件监听器，您可以使用`Queue`门面的`failing`方法。例如，我们可以从Laravel中包含的`AppServiceProvider`的`boot`方法为该事件附加一个闭包：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Queue;
use Illuminate\Support\ServiceProvider;
use Illuminate\Queue\Events\JobFailed;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        // ...
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Queue::failing(function (JobFailed $event) {
            // $event->connectionName
            // $event->job
            // $event->exception
        });
    }
}
```

<a name="clearing-jobs-from-queues"></a>
## 从队列中清除任务

> [!NOTE]
> 当使用[Horizon](/docs/{{version}}/horizon)时，应使用`horizon:clear`命令来清除队列中的任务，而不是使用`queue:clear`命令。

如果您想删除默认连接的默认队列中的所有任务，可以使用`queue:clear` Artisan命令：

```shell
php artisan queue:clear
```

您还可以提供`connection`参数和`queue`选项来从特定连接和队列中删除任务：

```shell
php artisan queue:clear redis --queue=emails
```

> [!WARNING]
> 从队列中清除任务仅适用于 SQS、Redis 和数据库队列驱动程序。此外，SQS 消息删除过程最多需要 60 秒，因此在清除队列后最多 60 秒发送到 SQS 队列的任务也可能会被删除。

<a name="monitoring-your-queues"></a>
## 监控您的队列

如果您的队列突然收到大量任务，它可能会变得不堪重负，导致任务完成需要很长时间的等待。如果您愿意，Laravel可以在您的队列任务计数超过指定阈值时提醒您。

首先，您应该将`queue:monitor`命令安排到[每分钟跑一次](/docs/{{version}}/scheduling)。该命令接受您希望监视的队列的名称以及所需的任务计数阈值：

```shell
php artisan queue:monitor redis:default,redis:deployments --max=100
```

单独安排此命令不足以触发通知，提醒您队列的不堪重负状态。当命令遇到任务数超过阈值的队列时，将调度`Illuminate\Queue\Events\QueueBusy`事件。您可以在应用程序的`AppServiceProvider`中监听此事件，以便向您或您的开发团队发送通知：

```php
use App\Notifications\QueueHasLongWaitTime;
use Illuminate\Queue\Events\QueueBusy;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Notification;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(function (QueueBusy $event) {
        Notification::route('mail', 'dev@example.com')
            ->notify(new QueueHasLongWaitTime(
                $event->connectionName,
                $event->queue,
                $event->size
            ));
    });
}
```

<a name="testing"></a>
## 测试

当测试调度任务的代码时，您可能希望指示Laravel不实际执行任务本身，因为任务的代码可以直接测试，并且与调度它的代码分开。当然，为了测试任务本身，您可以实例化一个任务实例并直接在测试中调用`handle`方法。

您可以使用`Queue`门面的`fake`方法来防止队列任务实际被推送到队列中。调用`Queue`门面的`fake`方法后，您可以断言应用程序尝试将任务推送到队列：

```php tab=Pest
<?php

use App\Jobs\AnotherJob;
use App\Jobs\ShipOrder;
use Illuminate\Support\Facades\Queue;

test('orders can be shipped', function () {
    Queue::fake();

    // Perform order shipping...

    // Assert that no jobs were pushed...
    Queue::assertNothingPushed();

    // Assert a job was pushed to a given queue...
    Queue::assertPushedOn('queue-name', ShipOrder::class);

    // Assert a job was pushed
    Queue::assertPushed(ShipOrder::class);

    // Assert a job was pushed exactly once...
    Queue::assertPushedOnce(ShipOrder::class);

    // Assert a job was pushed twice...
    Queue::assertPushedTimes(ShipOrder::class, 2);

    // Assert a job was not pushed...
    Queue::assertNotPushed(AnotherJob::class);

    // Assert that a closure was pushed to the queue...
    Queue::assertClosurePushed();

    // Assert that a closure was not pushed...
    Queue::assertClosureNotPushed();

    // Assert the total number of jobs that were pushed...
    Queue::assertCount(3);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Jobs\AnotherJob;
use App\Jobs\ShipOrder;
use Illuminate\Support\Facades\Queue;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_orders_can_be_shipped(): void
    {
        Queue::fake();

        // Perform order shipping...

        // Assert that no jobs were pushed...
        Queue::assertNothingPushed();

        // Assert a job was pushed to a given queue...
        Queue::assertPushedOn('queue-name', ShipOrder::class);

        // Assert a job was pushed
        Queue::assertPushed(ShipOrder::class);

        // Assert a job was pushed exactly once...
        Queue::assertPushedOnce(ShipOrder::class);

        // Assert a job was pushed twice...
        Queue::assertPushedTimes(ShipOrder::class, 2);

        // Assert a job was not pushed...
        Queue::assertNotPushed(AnotherJob::class);

        // Assert that a closure was pushed to the queue...
        Queue::assertClosurePushed();

        // Assert that a closure was not pushed...
        Queue::assertClosureNotPushed();

        // Assert the total number of jobs that were pushed...
        Queue::assertCount(3);
    }
}
```

您可以将闭包传递给`assertPushed`、`assertNotPushed`、`assertClosurePushed`或`assertClosureNotPushed`方法，以断言推送的任务通过了给定的“真实性测试”。如果至少推送了一项通过给定真值测试的任务，则断言将成功：

```php
use Illuminate\Queue\CallQueuedClosure;

Queue::assertPushed(function (ShipOrder $job) use ($order) {
    return $job->order->id === $order->id;
});

Queue::assertClosurePushed(function (CallQueuedClosure $job) {
    return $job->name === 'validate-order';
});
```

或者，您可以将预期属性值的数组作为第二个参数传递给`assertPushed`或`assertNotPushed`，或者作为第三个参数传递给`assertPushedOn`：

```php
Queue::assertPushed(ShipOrder::class, ['order' => $order]);

Queue::assertPushedOn('shipping', ShipOrder::class, ['order' => $order]);
```

所有指定的属性必须匹配。值使用严格相等进行比较，而Eloquent模型使用其`is`方法进行比较。 `Bus`门面的`assertDispatched`、`assertNotDispatched`、`assertDispatchedSync`和`assertDispatchedAfterResponse`方法也接受预期属性值的数组作为其第二个参数。

<a name="faking-a-subset-of-jobs"></a>
### 伪造一部分工作

如果你只需要模拟特定的任务，同时让其他任务正常执行，你可以将要模拟的任务的类名传递给`fake`方法：

```php tab=Pest
test('orders can be shipped', function () {
    Queue::fake([
        ShipOrder::class,
    ]);

    // Perform order shipping...

    // Assert a job was pushed twice...
    Queue::assertPushedTimes(ShipOrder::class, 2);
});
```

```php tab=PHPUnit
public function test_orders_can_be_shipped(): void
{
    Queue::fake([
        ShipOrder::class,
    ]);

    // Perform order shipping...

    // Assert a job was pushed twice...
    Queue::assertPushedTimes(ShipOrder::class, 2);
}
```

您可以使用`except`方法模拟除一组指定任务之外的所有任务：

```php
Queue::fake()->except([
    ShipOrder::class,
]);
```

<a name="testing-job-chains"></a>
### 测试任务链

要测试任务链，您需要利用`Bus`门面的伪造功能。 `Bus`门面的`assertChained`方法可用于断言[任务链](/docs/{{version}}/queues#job-chaining)已被调度。 `assertChained`方法接受链式任务数组作为其第一个参数：

```php
use App\Jobs\RecordShipment;
use App\Jobs\ShipOrder;
use App\Jobs\UpdateInventory;
use Illuminate\Support\Facades\Bus;

Bus::fake();

// ...

Bus::assertChained([
    ShipOrder::class,
    RecordShipment::class,
    UpdateInventory::class
]);
```

正如您在上面的示例中看到的，链接任务的数组可能是任务类名称的数组。但是，您也可以提供一系列实际任务实例。这样做时，Laravel将确保任务实例属于同一类，并且与您的应用程序调度的链式任务具有相同的属性值：

```php
Bus::assertChained([
    new ShipOrder,
    new RecordShipment,
    new UpdateInventory,
]);
```

您可以使用`assertDispatchedWithoutChain`方法来断言任务是在没有任务链的情况下推送的：

```php
Bus::assertDispatchedWithoutChain(ShipOrder::class);
```

<a name="testing-chain-modifications"></a>
#### 测试链修改

如果是链式任务[将任务添加到现有链之前或追加](#adding-jobs-to-the-chain)，您可以使用该任务的`assertHasChain`方法来断言该任务具有预期的剩余任务链：

```php
$job = new ProcessPodcast;

$job->handle();

$job->assertHasChain([
    new TranscribePodcast,
    new OptimizePodcast,
    new ReleasePodcast,
]);
```

`assertDoesntHaveChain`方法可用于断言任务的剩余链为空：

```php
$job->assertDoesntHaveChain();
```

<a name="testing-chained-batches"></a>
#### 测试链式批次

如果您的任务链[包含一批任务](#chains-and-batches)，您可以通过在链断言中插入`Bus::chainedBatch`定义来断言链式批次符合您的期望：

```php
use App\Jobs\ShipOrder;
use App\Jobs\UpdateInventory;
use Illuminate\Bus\PendingBatch;
use Illuminate\Support\Facades\Bus;

Bus::assertChained([
    new ShipOrder,
    Bus::chainedBatch(function (PendingBatch $batch) {
        return $batch->jobs->count() === 3;
    }),
    new UpdateInventory,
]);
```

<a name="testing-job-batches"></a>
### 测试任务批次

`Bus`门面的`assertBatched`方法可用于断言[一批任务](/docs/{{version}}/queues#job-batching)已被调度。赋予`assertBatched`方法的闭包接收`Illuminate\Bus\PendingBatch`的实例，该实例可用于检查批次内的任务：

```php
use Illuminate\Bus\PendingBatch;
use Illuminate\Support\Facades\Bus;

Bus::fake();

// ...

Bus::assertBatched(function (PendingBatch $batch) {
    return $batch->name == 'Import CSV' &&
           $batch->jobs->count() === 10;
});
```

可以对待处理的批次使用`hasJobs`方法来验证该批次是否包含预期的任务。该方法接受任务实例、类名或闭包的数组：

```php
Bus::assertBatched(function (PendingBatch $batch) {
    return $batch->hasJobs([
        new ProcessCsvRow(row: 1),
        new ProcessCsvRow(row: 2),
        new ProcessCsvRow(row: 3),
    ]);
});
```

当使用闭包时，闭包将接收任务实例。预期的任务类型将从闭包的类型提示中推断出来：

```php
Bus::assertBatched(function (PendingBatch $batch) {
    return $batch->hasJobs([
        fn (ProcessCsvRow $job) => $job->row === 1,
        fn (ProcessCsvRow $job) => $job->row === 2,
        fn (ProcessCsvRow $job) => $job->row === 3,
    ]);
});
```

您可以使用`assertBatchCount`方法来断言已调度给定数量的批次：

```php
Bus::assertBatchCount(3);
```

您可以使用`assertNothingBatched`来断言没有发送任何批次：

```php
Bus::assertNothingBatched();
```

<a name="testing-job-batch-interaction"></a>
#### 测试任务/批处理交互

此外，您有时可能需要测试单个任务与其基础批次的交互。例如，您可能需要测试任务是否取消了其批次的进一步处理。为此，您需要通过`withFakeBatch`方法为任务分配一个假批次。 `withFakeBatch`方法返回一个包含任务实例和假批次的元组：

```php
[$job, $batch] = (new ShipOrder)->withFakeBatch();

$job->handle();

$this->assertTrue($batch->cancelled());
$this->assertEmpty($batch->added);
```

<a name="testing-job-queue-interactions"></a>
### 测试任务/队列交互

有时，您可能需要测试一个队列任务[将自身释放回队列](#manually-releasing-a-job)。或者，您可能需要测试任务是否已自行删除。您可以通过实例化任务并调用`withFakeQueueInteractions`方法来测试这些队列交互。

一旦任务的队列交互被模拟，您就可以在任务上调用`handle`方法。调用任务后，可以使用各种断言方法来验证任务的队列交互：

```php
use App\Exceptions\CorruptedAudioException;
use App\Jobs\ProcessPodcast;

$job = (new ProcessPodcast)->withFakeQueueInteractions();

$job->handle();

$job->assertReleased(delay: 30);
$job->assertDeleted();
$job->assertNotDeleted();
$job->assertFailed();
$job->assertFailedWith(CorruptedAudioException::class);
$job->assertNotFailed();
```

<a name="job-events"></a>
## 工作事件

使用`Queue` [门面](/docs/{{version}}/facades)上的`before`和`after`方法，您可以指定在处理队列任务之前或之后执行的回调。这些回调是为仪表板执行额外日志记录或增量统计的绝佳机会。通常，您应该从[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用这些方法。例如，我们可以使用Laravel包含的`AppServiceProvider`：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Queue;
use Illuminate\Support\ServiceProvider;
use Illuminate\Queue\Events\JobProcessed;
use Illuminate\Queue\Events\JobProcessing;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        // ...
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Queue::before(function (JobProcessing $event) {
            // $event->connectionName
            // $event->job
            // $event->job->payload()
        });

        Queue::after(function (JobProcessed $event) {
            // $event->connectionName
            // $event->job
            // $event->job->payload()
        });
    }
}
```

使用`Queue` [门面](/docs/{{version}}/facades)上的`looping`方法，您可以指定在工作进程尝试从队列中获取任务之前执行的回调。例如，您可以注册一个闭包来回滚之前失败的任务留下的任何事务：

```php
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Queue;

Queue::looping(function () {
    while (DB::transactionLevel() > 0) {
        DB::rollBack();
    }
});
```

当队列工作进程无法从队列中检索任务时，Laravel也会调度`Illuminate\Queue\Events\WorkerIdle`事件：

```php
use Illuminate\Queue\Events\WorkerIdle;
use Illuminate\Support\Facades\Event;

Event::listen(function (WorkerIdle $event) {
    // $event->connectionName
    // $event->queue
    // $event->workerOptions
});
```
