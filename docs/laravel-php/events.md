# 事件

- [简介](#introduction)
- [生成事件和监听器](#generating-events-and-listeners)
- [注册事件和监听器](#registering-events-and-listeners)
    - [事件发现](#event-discovery)
    - [手动注册事件](#manually-registering-events)
    - [关闭监听器](#closure-listeners)
- [定义事件](#defining-events)
- [定义监听器](#defining-listeners)
- [排队事件监听器](#queued-event-listeners)
    - [手动与队列交互](#manually-interacting-with-the-queue)
    - [排队事件监听器和数据库事务](#queued-event-listeners-and-database-transactions)
    - [排队监听中间件](#queued-listener-middleware)
    - [加密队列监听器](#encrypted-queued-listeners)
    - [独特的事件监听器](#unique-event-listeners)
        - [仅在开始处理前保持监听器唯一](#keeping-listeners-unique-until-processing-begins)
        - [独特的监听器锁](#unique-listener-locks)
    - [去抖事件监听器](#debounced-event-listeners)
    - [处理失败的任务](#handling-failed-jobs)
- [调度事件](#dispatching-events)
    - [数据库事务后调度事件](#dispatching-events-after-database-transactions)
    - [推迟事件](#deferring-events)
- [事件订阅者](#event-subscribers)
    - [编写事件订阅者](#writing-event-subscribers)
    - [注册事件订阅者](#registering-event-subscribers)
- [测试](#testing)
    - [伪造事件的子集](#faking-a-subset-of-events)
    - [范围事件测试替身](#scoped-event-fakes)

<a name="introduction"></a>
## 简介

Laravel的事件提供了一个简单的观察者模式实现，允许您订阅和监听应用程序中发生的各种事件。事件类通常存储在`app/Events`目录中，而其监听器存储在`app/Listeners`目录中。如果您在应用程序中没有看到这些目录，请不要担心，因为当您使用Artisan控制台命令生成事件和监听器时，将为您创建它们。

事件是解耦应用程序各个方面的好方法，因为单个事件可以有多个彼此不依赖的监听器。例如，您可能希望在每次订单发货时向您的用户发送一条 Slack 通知。您可以引发一个`App\Events\OrderShipped`事件，监听器可以接收该事件并使用该事件来调度 Slack 通知，而不是将订单处理代码耦合到 Slack 通知代码。

<a name="generating-events-and-listeners"></a>
## 生成事件和监听器

要快速生成事件和监听器，可以使用`make:event`和`make:listener` Artisan命令：

```shell
php artisan make:event PodcastProcessed

php artisan make:listener SendPodcastNotification --event=PodcastProcessed
```

为了方便起见，您也可以调用`make:event`和`make:listener` Artisan命令，而无需附加参数。当你这样做时，Laravel会自动提示你输入类名，并且在创建监听器时，它应该监听的事件：

```shell
php artisan make:event

php artisan make:listener
```

<a name="registering-events-and-listeners"></a>
## 注册事件和监听器

<a name="event-discovery"></a>
### 事件发现

默认情况下，Laravel将通过扫描应用程序的`Listeners`目录自动查找并注册您的事件监听器。当Laravel找到任何以`handle`或`__invoke`开头的监听器类方法时，Laravel会将这些方法注册为该方法签名中类型提示的事件的事件监听器：

```php
use App\Events\PodcastProcessed;

class SendPodcastNotification
{
    /**
     * Handle the event.
     */
    public function handle(PodcastProcessed $event): void
    {
        // ...
    }
}
```

您可以使用PHP的联合类型监听多个事件：

```php
/**
 * Handle the event.
 */
public function handle(PodcastProcessed|PodcastPublished $event): void
{
    // ...
}
```

如果您打算将监听器存储在不同的目录或多个目录中，您可以在应用程序的`bootstrap/app.php`文件中指示Laravel使用`withEvents`方法扫描这些目录：

```php
->withEvents(discover: [
    __DIR__.'/../app/Domain/Orders/Listeners',
])
```

您可以使用`*`字符作为通配符在多个相似目录中扫描监听器：

```php
->withEvents(discover: [
    __DIR__.'/../app/Domain/*/Listeners',
])
```

`event:list`命令可用于列出应用程序中注册的所有监听器：

```shell
php artisan event:list
```

<a name="event-discovery-in-production"></a>
#### 生产中的事件发现

为了提高应用程序的速度，您应该使用`optimize`或`event:cache` Artisan命令缓存应用程序所有监听器的清单。通常，该命令应作为应用程序的[部署流程](/docs/{{version}}/deployment#optimization)的一部分运行。框架将使用此清单来加速事件注册过程。 `event:clear`命令可用于破坏事件缓存。

<a name="dynamic-event-discovery"></a>
#### 动态事件发现

要动态控制是否发现给定的监听器，您可以在监听器类上实现`ShouldBeDiscovered`接口，并定义一个返回布尔值的`shouldBeDiscovered`方法。如果该方法返回`false`，则在事件发现过程中不会注册监听器：

```php
use Illuminate\Contracts\Events\ShouldBeDiscovered;

class SendPodcastNotification implements ShouldBeDiscovered
{
    /**
     * Handle the event.
     */
    public function handle(PodcastProcessed $event): void
    {
        // ...
    }

    /**
     * Determine if the listener should be discovered.
     */
    public static function shouldBeDiscovered(): bool
    {
        return app()->environment('production');
    }
}
```

<a name="manually-registering-events"></a>
### 手动注册事件

使用`Event`门面，您可以在应用程序的`AppServiceProvider`的`boot`方法中手动注册事件及其相应的监听器：

```php
use App\Domain\Orders\Events\PodcastProcessed;
use App\Domain\Orders\Listeners\SendPodcastNotification;
use Illuminate\Support\Facades\Event;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(
        PodcastProcessed::class,
        SendPodcastNotification::class,
    );
}
```

`event:list`命令可用于列出应用程序中注册的所有监听器：

```shell
php artisan event:list
```

<a name="closure-listeners"></a>
### 关闭监听器

通常，监听器被定义为类；但是，您也可以在应用程序的`AppServiceProvider`的`boot`方法中手动注册基于闭包的事件监听器：

```php
use App\Events\PodcastProcessed;
use Illuminate\Support\Facades\Event;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(function (PodcastProcessed $event) {
        // ...
    });
}
```

<a name="queueable-anonymous-event-listeners"></a>
#### 可排队的匿名事件监听器

注册基于闭包的事件监听器时，可以将监听器闭包包装在`Illuminate\Events\queueable`函数中，以指示Laravel使用[队列](/docs/{{version}}/queues)执行监听器：

```php
use App\Events\PodcastProcessed;
use function Illuminate\Events\queueable;
use Illuminate\Support\Facades\Event;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(queueable(function (PodcastProcessed $event) {
        // ...
    }));
}
```

与队列任务一样，您可以使用`onConnection`、`onQueue`和`delay`方法来自定义队列监听器的执行：

```php
Event::listen(queueable(function (PodcastProcessed $event) {
    // ...
})->onConnection('redis')->onQueue('podcasts')->delay(now()->plus(seconds: 10)));
```

如果您想处理匿名排队监听器故障，您可以在定义`queueable`监听器时提供对`catch`方法的闭包。该闭包将接收事件实例和导致监听器失败的`Throwable`实例：

```php
use App\Events\PodcastProcessed;
use function Illuminate\Events\queueable;
use Illuminate\Support\Facades\Event;
use Throwable;

Event::listen(queueable(function (PodcastProcessed $event) {
    // ...
})->catch(function (PodcastProcessed $event, Throwable $e) {
    // The queued listener failed...
}));
```

<a name="wildcard-event-listeners"></a>
#### 通配符事件监听器

您还可以使用`*`字符作为通配符参数来注册监听器，从而允许您在同一个监听器上捕获多个事件。通配符监听器接收事件名称作为其第一个参数，并将整个事件数据数组作为其第二个参数：

```php
Event::listen('event.*', function (string $eventName, array $data) {
    // ...
});
```

<a name="defining-events"></a>
## 定义事件

事件类本质上是一个数据容器，保存与事件相关的信息。例如，假设`App\Events\OrderShipped`事件接收[Eloquent ORM](/docs/{{version}}/eloquent)对象：

```php
<?php

namespace App\Events;

use App\Models\Order;
use Illuminate\Broadcasting\InteractsWithSockets;
use Illuminate\Foundation\Events\Dispatchable;
use Illuminate\Queue\SerializesModels;

class OrderShipped
{
    use Dispatchable, InteractsWithSockets, SerializesModels;

    /**
     * Create a new event instance.
     */
    public function __construct(
        public Order $order,
    ) {}
}
```

正如您所看到的，该事件类不包含任何逻辑。它是购买的`App\Models\Order`实例的容器。如果使用PHP的`serialize`函数序列化事件对象，例如使用[排队的监听器](#queued-event-listeners)时，事件使用的`SerializesModels`trait将优雅地序列化任何Eloquent模型。

<a name="defining-listeners"></a>
## 定义监听器

接下来，让我们看一下示例事件的监听器。事件监听器在其`handle`方法中接收事件实例。当使用`--event`选项调用`make:listener` Artisan命令时，将自动导入正确的事件类并在`handle`方法中键入提示事件。在`handle`方法中，您可以执行响应事件所需的任何操作：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;

class SendShipmentNotification
{
    /**
     * Create the event listener.
     */
    public function __construct() {}

    /**
     * Handle the event.
     */
    public function handle(OrderShipped $event): void
    {
        // Access the order using $event->order...
    }
}
```

> [!NOTE]
> 您的事件监听器还可以类型提示它们对其构造函数所需的任何依赖项。所有事件监听都是通过Laravel [服务容器](/docs/{{version}}/container)解析，所以依赖会自动注入。

<a name="stopping-the-propagation-of-an-event"></a>
#### 停止事件的传播

有时，您可能希望停止向其他监听器传播事件。您可以通过从监听器的`handle`方法返回`false`来实现此目的。

<a name="queued-event-listeners"></a>
## 排队事件监听器

如果您的监听器要执行缓慢的任务（例如发送电子邮件或发出 HTTP 请求），则对监听器进行排队可能会很有用。在使用队列监听器之前，请确保[配置您的队列](/docs/{{version}}/queues)并在您的服务器或本地开发环境上启动队列工作器。

要指定监听器应该排队，请将`ShouldQueue`接口添加到监听器类中。 `make:listener` Artisan命令生成的监听器已经将此接口导入到当前命名空间中，因此您可以立即使用它：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;

class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```

就是这样！现在，当调度该监听器处理的事件时，事件调度器将使用Laravel的[排队系统](/docs/{{version}}/queues)自动将监听器排队。如果队列执行监听器时没有抛出异常，则队列任务在处理完成后将自动删除。

<a name="customizing-the-queue-connection-queue-name"></a>
#### 自定义队列连接、名称和延迟

如果您想自定义事件监听器的队列连接、队列名称或队列延迟时间，您可以在监听器类上使用`Connection`、`Queue`和`Delay`属性：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\Connection;
use Illuminate\Queue\Attributes\Delay;
use Illuminate\Queue\Attributes\Queue;

#[Connection('sqs')]
#[Queue('listeners')]
#[Delay(60)]
class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```
如果你想定义监听器的队列连接、队列名称或运行时的延迟，你可以在监听器上定义`viaConnection`、`viaQueue`或`withDelay`方法：

```php
/**
 * Get the name of the listener's queue connection.
 */
public function viaConnection(): string
{
    return 'sqs';
}

/**
 * Get the name of the listener's queue.
 */
public function viaQueue(): string
{
    return 'listeners';
}

/**
 * Get the number of seconds before the job should be processed.
 */
public function withDelay(OrderShipped $event): int
{
    return $event->highPriority ? 0 : 60;
}
```

如果您希望所有排队的监听器使用相同的队列而不自定义每个监听器类，您可以改为[将`ShouldQueue`契约路由到队列](/docs/{{version}}/queues#queue-routing)。

<a name="conditionally-queueing-listeners"></a>
#### 有条件地队列监听器

有时，您可能需要根据某些仅在运行时可用的数据来确定监听器是否应排队。为了实现这一点，可以向监听器添加`shouldQueue`方法来确定监听器是否应该排队。如果`shouldQueue`方法返回`false`，监听器将不会排队：

```php
<?php

namespace App\Listeners;

use App\Events\OrderCreated;
use Illuminate\Contracts\Queue\ShouldQueue;

class RewardGiftCard implements ShouldQueue
{
    /**
     * Reward a gift card to the customer.
     */
    public function handle(OrderCreated $event): void
    {
        // ...
    }

    /**
     * Determine whether the listener should be queued.
     */
    public function shouldQueue(OrderCreated $event): bool
    {
        return $event->order->subtotal >= 5000;
    }
}
```

<a name="manually-interacting-with-the-queue"></a>
### 手动与队列交互

如果您需要手动访问监听器底层队列任务的`delete`和`release`方法，您可以使用`Illuminate\Queue\InteractsWithQueue`trait来实现。默认情况下，此trait会导入到生成的监听器上，并提供对这些方法的访问：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\InteractsWithQueue;

class SendShipmentNotification implements ShouldQueue
{
    use InteractsWithQueue;

    /**
     * Handle the event.
     */
    public function handle(OrderShipped $event): void
    {
        if ($condition) {
            $this->release(30);
        }
    }
}
```

<a name="queued-event-listeners-and-database-transactions"></a>
### 排队事件监听器和数据库事务

当在数据库事务内分派排队监听器时，它们可能会在数据库事务提交之前由队列处理。发生这种情况时，您在数据库事务期间对模型或数据库记录所做的任何更新可能尚未反映在数据库中。此外，在事务中创建的任何模型或数据库记录可能不存在于数据库中。如果您的监听器依赖于这些模型，则在处理调度排队监听器的任务时可能会发生意外错误。

如果队列连接的`after_commit`配置选项设置为`false`，您仍然可以通过在监听器类上实现`ShouldQueueAfterCommit`接口来指示在提交所有打开的数据库事务后应调度特定的排队监听器：

```php
<?php

namespace App\Listeners;

use Illuminate\Contracts\Queue\ShouldQueueAfterCommit;
use Illuminate\Queue\InteractsWithQueue;

class SendShipmentNotification implements ShouldQueueAfterCommit
{
    use InteractsWithQueue;
}
```

> [!NOTE]
> 要了解有关解决这些问题的更多信息，请查看有关[队列任务和数据库事务](/docs/{{version}}/queues#jobs-and-database-transactions)的文档。

<a name="queued-listener-middleware"></a>
### 排队监听中间件

排队的监听器也可以利用[任务中间件](/docs/{{version}}/queues#job-middleware)。任务中间件允许您围绕排队监听器的执行包装自定义逻辑，从而减少监听器本身的样板文件。创建任务中间件后，可以通过从监听器的`middleware`方法返回它们来将它们附加到监听器：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use App\Jobs\Middleware\RateLimited;
use Illuminate\Contracts\Queue\ShouldQueue;

class SendShipmentNotification implements ShouldQueue
{
    /**
     * Handle the event.
     */
    public function handle(OrderShipped $event): void
    {
        // Process the event...
    }

    /**
     * Get the middleware the listener should pass through.
     *
     * @return array<int, object>
     */
    public function middleware(OrderShipped $event): array
    {
        return [new RateLimited];
    }
}
```

<a name="encrypted-queued-listeners"></a>
#### 加密队列监听器

Laravel允许您通过[加密](/docs/{{version}}/encryption)确保排队监听者数据的隐私性和完整性。首先，只需将`ShouldBeEncrypted`接口添加到监听器类中即可。一旦这个接口被添加到类中，Laravel将在将其推送到队列之前自动加密您的监听器：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldBeEncrypted;
use Illuminate\Contracts\Queue\ShouldQueue;

class SendShipmentNotification implements ShouldQueue, ShouldBeEncrypted
{
    // ...
}
```

<a name="unique-event-listeners"></a>
### 独特的事件监听器

> [!WARNING]
> 独特的监听器需要支持[锁](/docs/{{version}}/cache#atomic-locks)的缓存驱动程序。目前，`memcached`、`redis`、`dynamodb`、`database`、`file`、`array`缓存驱动支持原子锁。

有时，您可能希望确保在任何时间点队列中都只有一个特定监听器的实例。您可以通过在监听器类上实现`ShouldBeUnique`接口来实现：

```php
<?php

namespace App\Listeners;

use App\Events\LicenseSaved;
use Illuminate\Contracts\Queue\ShouldBeUnique;
use Illuminate\Contracts\Queue\ShouldQueue;

class AcquireProductKey implements ShouldQueue, ShouldBeUnique
{
    public function __invoke(LicenseSaved $event): void
    {
        // ...
    }
}
```

在上面的例子中，`AcquireProductKey`监听器是唯一的。因此，如果监听器的另一个实例已在队列中并且尚未完成处理，则监听器不会排队。这可确保每个许可证仅获取一个产品密钥，即使许可证快速连续保存多次也是如此。

在某些情况下，您可能希望定义一个特定的“键”来使监听器变得唯一，或者您可能希望指定一个超时，超过该超时后监听器将不再保持唯一。为此，您可以在监听器类上定义`uniqueId`和`uniqueFor`属性或方法。这些方法接收事件实例，允许您使用事件数据来构造返回值：

```php
<?php

namespace App\Listeners;

use App\Events\LicenseSaved;
use Illuminate\Contracts\Queue\ShouldBeUnique;
use Illuminate\Contracts\Queue\ShouldQueue;

class AcquireProductKey implements ShouldQueue, ShouldBeUnique
{
    /**
     * The number of seconds after which the listener's unique lock will be released.
     *
     * @var int
     */
    public $uniqueFor = 3600;

    public function __invoke(LicenseSaved $event): void
    {
        // ...
    }

    /**
     * Get the unique ID for the listener.
     */
    public function uniqueId(LicenseSaved $event): string
    {
        return 'listener:'.$event->license->id;
    }
}
```

在上面的示例中，`AcquireProductKey`监听器通过许可证 ID 是唯一的。因此，相同许可证的监听器的任何新调度都将被忽略，直到现有监听器完成处理。这可以防止为同一许可证获取重复的产品密钥。此外，如果现有监听器在一小时内未得到处理，则唯一锁将被释放，并且具有相同唯一键的另一个监听器可以排队。

> [!WARNING]
> 如果您的应用程序从多个 Web 服务器或容器调度事件，您应该确保所有服务器都与同一中央缓存服务器通信，以便Laravel可以准确确定监听器是否唯一。

<a name="keeping-listeners-unique-until-processing-begins"></a>
#### 仅在开始处理前保持监听器唯一

默认情况下，在监听器完成处理或所有重试尝试失败后，唯一监听器将“解锁”。但是，在某些情况下，您可能希望监听器在处理之前立即解锁。为了实现这一点，你的监听器应该实现`ShouldBeUniqueUntilProcessing`契约而不是`ShouldBeUnique`契约：

```php
<?php

namespace App\Listeners;

use App\Events\LicenseSaved;
use Illuminate\Contracts\Queue\ShouldBeUniqueUntilProcessing;
use Illuminate\Contracts\Queue\ShouldQueue;

class AcquireProductKey implements ShouldQueue, ShouldBeUniqueUntilProcessing
{
    // ...
}
```

<a name="unique-listener-locks"></a>
#### 独特的监听器锁

在幕后，当派遣`ShouldBeUnique`监听器时，Laravel尝试使用`uniqueId`键获取[锁](/docs/{{version}}/cache#atomic-locks)。如果已经持有锁，则不会调度监听器。当监听器完成处理或所有重试尝试失败时，将释放此锁。默认情况下，Laravel会使用默认的缓存驱动来获取这个锁。然而，如果你想使用另一个驱动程序来获取锁，你可以定义一个`uniqueVia`方法来返回应该使用的缓存驱动程序：

```php
<?php

namespace App\Listeners;

use App\Events\LicenseSaved;
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Support\Facades\Cache;

class AcquireProductKey implements ShouldQueue, ShouldBeUnique
{
    // ...

    /**
     * Get the cache driver for the unique listener lock.
     */
    public function uniqueVia(LicenseSaved $event): Repository
    {
        return Cache::driver('redis');
    }
}
```

> [!NOTE]
> 如果您只需要限制一个监听器的并发处理，请使用[无重叠](/docs/{{version}}/queues#preventing-job-overlaps)任务中间件。

<a name="debounced-event-listeners"></a>
### 去抖事件监听器

有时，您可能只想处理短时间内重复调度的事件的最新实例。您可以通过将`DebounceFor`属性添加到队列监听器来实现：

```php
<?php

namespace App\Listeners;

use App\Events\ProductUpdated;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\DebounceFor;

#[DebounceFor(30)]
class UpdateProductSearchIndex implements ShouldQueue
{
    /**
     * Handle the event.
     */
    public function handle(ProductUpdated $event): void
    {
        // Update the product's search index...
    }

    /**
     * Get the debounce ID for the listener.
     */
    public function debounceId(ProductUpdated $event): string
    {
        return (string) $event->product->getKey();
    }
}
```

在上面的示例中，在`30`秒内重复调度同一产品的`ProductUpdated`个事件将使监听器去抖，以便仅处理最新的事件。不同的去抖 ID 是独立处理的。

如果您想限制频繁调度的事件可以延迟监听器的时间，您可以为`DebounceFor`属性提供`maxWait`参数：

```php
#[DebounceFor(30, maxWait: 120)]
class UpdateProductSearchIndex implements ShouldQueue
{
    // ...
}
```

您可以通过在监听器上定义`debounceVia`方法来自定义用于去抖动跟踪的缓存存储。该方法接收事件实例并应返回缓存存储库：

```php
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Support\Facades\Cache;

public function debounceVia(ProductUpdated $event): Repository
{
    return Cache::driver('redis');
}
```

去抖动监听器和独特监听器是相互排斥的。使用`DebounceFor`属性的监听器不应实现`ShouldBeUnique`。

> [!WARNING]
> 如果您的应用程序从多个 Web 服务器或容器调度事件，您应该确保所有服务器都与同一中央缓存服务器通信。

<a name="handling-failed-jobs"></a>
### 处理失败的任务

有时，您的排队事件监听器可能会失败。如果排队监听器超过队列工作器定义的最大尝试次数，则会在监听器上调用`failed`方法。 `failed`方法接收事件实例和导致失败的`Throwable`：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\InteractsWithQueue;
use Throwable;

class SendShipmentNotification implements ShouldQueue
{
    use InteractsWithQueue;

    /**
     * Handle the event.
     */
    public function handle(OrderShipped $event): void
    {
        // ...
    }

    /**
     * Handle a job failure.
     */
    public function failed(OrderShipped $event, Throwable $exception): void
    {
        // ...
    }
}
```

<a name="specifying-queued-listener-maximum-attempts"></a>
#### 指定排队监听器的最大尝试次数

如果您的队列监听器之一遇到错误，您可能不希望它无限期地重试。因此，Laravel提供了多种方式来指定监听器可以尝试多少次或多长时间。

您可以在监听器类上使用`Tries`属性来指定监听器在被视为失败之前可以尝试的次数：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Queue\InteractsWithQueue;

#[Tries(5)]
class SendShipmentNotification implements ShouldQueue
{
    use InteractsWithQueue;

    // ...
}
```

作为定义监听器在失败之前可以尝试多少次的替代方法，您可以定义不应再尝试监听器的时间。这允许监听器在给定时间范围内尝试任意次数。要定义不应再尝试监听器的时间，请向监听器类添加`retryUntil`方法。这个方法应该返回一个`DateTimeInterface`实例：

```php
use DateTimeInterface;

/**
 * Determine the time at which the listener should timeout.
 */
public function retryUntil(): DateTimeInterface
{
    return now()->plus(minutes: 5);
}
```

如果同时定义了`retryUntil`和`tries`，则Laravel优先于`retryUntil`方法。

或者，您可以使用监听器类上的`RetryFor`属性定义相对重试窗口：

```php
use Illuminate\Queue\Attributes\RetryFor;

#[RetryFor(minutes: 5)]
class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```

<a name="specifying-queued-listener-backoff"></a>
#### 指定排队监听器退避

如果您想配置在重试遇到异常的监听器之前应等待多少秒Laravel，您可以在监听器类上使用`Backoff`属性：

```php
<?php

namespace App\Listeners;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\Backoff;

#[Backoff(3)]
class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```

如果你需要更复杂的逻辑来确定监听器的退避时间，你可以在你的监听器类上定义一个`backoff`方法：

```php
/**
 * Calculate the number of seconds to wait before retrying the queued listener.
 */
public function backoff(OrderShipped $event): int
{
    return 3;
}
```

您可以通过从`backoff`方法返回一组退避值来轻松配置“指数”退避。在此示例中，第一次重试的重试延迟将为 1 秒，第二次重试的重试延迟为 5 秒，第三次重试的重试延迟为 10 秒，如果还有更多尝试，则后续每次重试的重试延迟为 10 秒：

```php
/**
 * Calculate the number of seconds to wait before retrying the queued listener.
 *
 * @return list<int>
 */
public function backoff(OrderShipped $event): array
{
    return [1, 5, 10];
}
```

<a name="specifying-queued-listener-max-exceptions"></a>
#### 指定排队监听器最大异常数

有时你可能希望指定一个队列监听器可以尝试多次，但如果重试是由给定数量的未处理异常触发的（而不是直接由`release`方法释放），则应该失败。为此，您可以在监听器类上使用`Tries`和`MaxExceptions`属性：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\MaxExceptions;
use Illuminate\Queue\Attributes\Tries;
use Illuminate\Queue\InteractsWithQueue;

#[Tries(25)]
#[MaxExceptions(3)]
class SendShipmentNotification implements ShouldQueue
{
    use InteractsWithQueue;

    /**
     * Handle the event.
     */
    public function handle(OrderShipped $event): void
    {
        // Process the event...
    }
}
```

在此示例中，监听器将重试最多 25 次。但是，如果监听器抛出三个未处理的异常，则监听器将失败。

<a name="specifying-queued-listener-timeout"></a>
#### 指定排队监听器超时

通常，您大致知道排队的监听器需要多长时间。因此，Laravel允许您指定一个“超时”值。如果监听器的处理时间超过超时值指定的秒数，则处理监听器的工作线程将退出并出现错误。您可以使用监听器类上的`Timeout`属性来定义允许监听器运行的最大秒数：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\Timeout;

#[Timeout(120)]
class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```

如果你想指示一个监听器在超时时应被标记为失败，你可以在监听器类上使用`FailOnTimeout`属性：

```php
<?php

namespace App\Listeners;

use App\Events\OrderShipped;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\FailOnTimeout;

#[FailOnTimeout]
class SendShipmentNotification implements ShouldQueue
{
    // ...
}
```

<a name="dispatching-events"></a>
## 调度事件

要调度事件，您可以调用事件的静态`dispatch`方法。此方法由`Illuminate\Foundation\Events\Dispatchable`trait在事件上可用。传递给`dispatch`方法的任何参数都将传递给事件的构造函数：

```php
<?php

namespace App\Http\Controllers;

use App\Events\OrderShipped;
use App\Models\Order;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class OrderShipmentController extends Controller
{
    /**
     * Ship the given order.
     */
    public function store(Request $request): RedirectResponse
    {
        $order = Order::findOrFail($request->order_id);

        // Order shipment logic...

        OrderShipped::dispatch($order);

        return redirect('/orders');
    }
}
```

如果你想有条件地调度一个事件，你可以使用`dispatchIf`和`dispatchUnless`方法：

```php
OrderShipped::dispatchIf($condition, $order);

OrderShipped::dispatchUnless($condition, $order);
```

> [!NOTE]
> 测试时，断言某些事件已调度但未实际触发其监听器会很有帮助。 Laravel的[内置测试辅助工具](#testing)轻而易举。

<a name="dispatching-events-after-database-transactions"></a>
### 数据库事务后调度事件

有时，您可能希望指示Laravel仅在事件数据库事务提交后调度事件。为此，您可以在事件类上实现`ShouldDispatchAfterCommit`接口。

该接口指示Laravel在当前数据库事务提交之前不调度事件。如果事务失败，该事件将被丢弃。如果调度该事件时没有数据库事务正在进行，则该事件将立即调度：

```php
<?php

namespace App\Events;

use App\Models\Order;
use Illuminate\Broadcasting\InteractsWithSockets;
use Illuminate\Contracts\Events\ShouldDispatchAfterCommit;
use Illuminate\Foundation\Events\Dispatchable;
use Illuminate\Queue\SerializesModels;

class OrderShipped implements ShouldDispatchAfterCommit
{
    use Dispatchable, InteractsWithSockets, SerializesModels;

    /**
     * Create a new event instance.
     */
    public function __construct(
        public Order $order,
    ) {}
}
```

<a name="deferring-events"></a>
### 推迟事件

延迟事件允许您延迟模型事件的分派和事件监听器的执行，直到特定代码块完成之后。当您需要确保在触发事件监听器之前创建所有相关记录时，这特别有用。

要推迟事件，请为`Event::defer()`方法提供一个闭包：

```php
use App\Models\User;
use Illuminate\Support\Facades\Event;

Event::defer(function () {
    $user = User::create(['name' => 'Victoria Otwell']);

    $user->posts()->create(['title' => 'My first post!']);
});
```

闭包内触发的所有事件都将在闭包执行后调度。这确保事件监听器可以访问延迟执行期间创建的所有相关记录。如果闭包内发生异常，则不会调度延迟事件。

要仅推迟特定事件，请将事件数组作为第二个参数传递给`defer`方法：

```php
use App\Models\User;
use Illuminate\Support\Facades\Event;

Event::defer(function () {
    $user = User::create(['name' => 'Victoria Otwell']);

    $user->posts()->create(['title' => 'My first post!']);
}, ['eloquent.created: '.User::class]);
```

<a name="event-subscribers"></a>
## 事件订阅者

<a name="writing-event-subscribers"></a>
### 编写事件订阅者

事件订阅者是可以从订阅者类本身订阅多个事件的类，允许您在单个类中定义多个事件处理函数。订阅者应该定义一个`subscribe`方法，它接收一个事件调度程序实例。您可以在给定的调度程序上调用`listen`方法来注册事件监听器：

```php
<?php

namespace App\Listeners;

use Illuminate\Auth\Events\Login;
use Illuminate\Auth\Events\Logout;
use Illuminate\Events\Dispatcher;

class UserEventSubscriber
{
    /**
     * Handle user login events.
     */
    public function handleUserLogin(Login $event): void {}

    /**
     * Handle user logout events.
     */
    public function handleUserLogout(Logout $event): void {}

    /**
     * Register the listeners for the subscriber.
     */
    public function subscribe(Dispatcher $events): void
    {
        $events->listen(
            Login::class,
            [UserEventSubscriber::class, 'handleUserLogin']
        );

        $events->listen(
            Logout::class,
            [UserEventSubscriber::class, 'handleUserLogout']
        );
    }
}
```

如果您的事件监听器方法是在订阅者本身内定义的，您可能会发现从订阅者的`subscribe`方法返回事件和方法名称数组更方便。 Laravel注册事件监听器时会自动判断订阅者的类名：

```php
<?php

namespace App\Listeners;

use Illuminate\Auth\Events\Login;
use Illuminate\Auth\Events\Logout;
use Illuminate\Events\Dispatcher;

class UserEventSubscriber
{
    /**
     * Handle user login events.
     */
    public function handleUserLogin(Login $event): void {}

    /**
     * Handle user logout events.
     */
    public function handleUserLogout(Logout $event): void {}

    /**
     * Register the listeners for the subscriber.
     *
     * @return array<string, string>
     */
    public function subscribe(Dispatcher $events): array
    {
        return [
            Login::class => 'handleUserLogin',
            Logout::class => 'handleUserLogout',
        ];
    }
}
```

<a name="registering-event-subscribers"></a>
### 注册事件订阅者

写入订阅者后，如果Laravel跟在Laravel的[事件发现约定](#event-discovery)之后，就会自动在订阅者中注册处理方法。否则，您可以使用`Event`门面的`subscribe`方法手动注册您的订阅者。通常，这应该在应用程序的`AppServiceProvider`的`boot`方法中完成：

```php
<?php

namespace App\Providers;

use App\Listeners\UserEventSubscriber;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Event::subscribe(UserEventSubscriber::class);
    }
}
```

<a name="testing"></a>
## 测试

当测试分派事件的代码时，您可能希望指示Laravel不实际执行事件的监听器，因为监听器的代码可以直接与分派相应事件的代码分开测试。当然，为了测试监听器本身，您可以实例化一个监听器实例并直接在测试中调用`handle`方法。

使用`Event`门面的`fake`方法，您可以阻止监听器执行，执行被测试的代码，然后使用`assertDispatched`、`assertNotDispatched`和`assertNothingDispatched`方法断言您的应用程序调度了哪些事件：

```php tab=Pest
<?php

use App\Events\OrderFailedToShip;
use App\Events\OrderShipped;
use Illuminate\Support\Facades\Event;

test('orders can be shipped', function () {
    Event::fake();

    // Perform order shipping...

    // Assert that an event was dispatched...
    Event::assertDispatched(OrderShipped::class);

    // Assert an event was dispatched twice...
    Event::assertDispatched(OrderShipped::class, 2);

    // Assert an event was dispatched once...
    Event::assertDispatchedOnce(OrderShipped::class);

    // Assert an event was not dispatched...
    Event::assertNotDispatched(OrderFailedToShip::class);

    // Assert that no events were dispatched...
    Event::assertNothingDispatched();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Events\OrderFailedToShip;
use App\Events\OrderShipped;
use Illuminate\Support\Facades\Event;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * Test order shipping.
     */
    public function test_orders_can_be_shipped(): void
    {
        Event::fake();

        // Perform order shipping...

        // Assert that an event was dispatched...
        Event::assertDispatched(OrderShipped::class);

        // Assert an event was dispatched twice...
        Event::assertDispatched(OrderShipped::class, 2);

        // Assert an event was dispatched once...
        Event::assertDispatchedOnce(OrderShipped::class);

        // Assert an event was not dispatched...
        Event::assertNotDispatched(OrderFailedToShip::class);

        // Assert that no events were dispatched...
        Event::assertNothingDispatched();
    }
}
```

您可以将闭包传递给`assertDispatched`或`assertNotDispatched`方法，以断言已调度的事件通过了给定的“真实性测试”。如果至少调度了一个通过给定真值测试的事件，则断言将成功：

```php
Event::assertDispatched(function (OrderShipped $event) use ($order) {
    return $event->order->id === $order->id;
});
```

或者，您可以将预期属性值的数组作为第二个参数传递给`assertDispatched`或`assertNotDispatched`：

```php
Event::assertDispatched(OrderShipped::class, ['order' => $order]);
```

所有指定的属性必须匹配。值使用严格相等进行比较，而Eloquent模型使用其`is`方法进行比较。

如果你只是想断言事件监听器正在监听给定的事件，你可以使用`assertListening`方法：

```php
Event::assertListening(
    OrderShipped::class,
    SendShipmentNotification::class
);
```

> [!WARNING]
> 调用`Event::fake()`后，不会执行任何事件监听器。因此，如果您的测试使用依赖于事件的模型工厂，例如在模型的`creating`事件期间创建 UUID，则您应该在使用工厂之后**调用`Event::fake()`。

<a name="faking-a-subset-of-events"></a>
### 伪造事件的子集

如果你只想为一组特定的事件模拟事件监听器，你可以将它们传递给`fake`或`fakeFor`方法：

```php tab=Pest
test('orders can be processed', function () {
    Event::fake([
        OrderCreated::class,
    ]);

    $order = Order::factory()->create();

    Event::assertDispatched(OrderCreated::class);

    // Other events are dispatched as normal...
    $order->update([
        // ...
    ]);
});
```

```php tab=PHPUnit
/**
 * Test order process.
 */
public function test_orders_can_be_processed(): void
{
    Event::fake([
        OrderCreated::class,
    ]);

    $order = Order::factory()->create();

    Event::assertDispatched(OrderCreated::class);

    // Other events are dispatched as normal...
    $order->update([
        // ...
    ]);
}
```

您可以使用`except`方法模拟除一组指定事件之外的所有事件：

```php
Event::fake()->except([
    OrderCreated::class,
]);
```

<a name="scoped-event-fakes"></a>
### 范围事件测试替身

如果你只想在测试的一部分中模拟事件监听器，你可以使用`fakeFor`方法：

```php tab=Pest
<?php

use App\Events\OrderCreated;
use App\Models\Order;
use Illuminate\Support\Facades\Event;

test('orders can be processed', function () {
    $order = Event::fakeFor(function () {
        $order = Order::factory()->create();

        Event::assertDispatched(OrderCreated::class);

        return $order;
    });

    // Events are dispatched as normal and observers will run...
    $order->update([
        // ...
    ]);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Events\OrderCreated;
use App\Models\Order;
use Illuminate\Support\Facades\Event;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * Test order process.
     */
    public function test_orders_can_be_processed(): void
    {
        $order = Event::fakeFor(function () {
            $order = Order::factory()->create();

            Event::assertDispatched(OrderCreated::class);

            return $order;
        });

        // Events are dispatched as normal and observers will run...
        $order->update([
            // ...
        ]);
    }
}
```
