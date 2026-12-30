# Pulse

- [简介](#introduction)
- [安装](#installation)
    - [配置](#configuration)
- [Dashboard](#dashboard)
    - [授权](#dashboard-authorization)
    - [定制化](#dashboard-customization)
    - [解析用户](#dashboard-resolving-users)
    - [卡片](#dashboard-cards)
- [捕获条目](#capturing-entries)
    - [录音机](#recorders)
    - [过滤](#filtering)
- [性能](#performance)
    - [使用不同的数据库](#using-a-different-database)
    - [Redis 摄取](#ingest)
    - [采样](#sampling)
    - [修剪](#trimming)
    - [处理脉冲异常](#pulse-exceptions)
- [定制卡](#custom-cards)
    - [卡组件](#custom-card-components)
    - [造型](#custom-card-styling)
    - [数据采集和聚合](#custom-card-data)

<a name="introduction"></a>
## 简介

[Laravel 脉搏](https://github.com/laravel/pulse)让您对应用程序的性能和使用情况一目了然。借助 Pulse，您可以追踪缓慢任务和端点等瓶颈，找到最活跃的用户等等。

对于单个事件的深入调试，请查看[Laravel 望远镜](/docs/{{version}}/telescope)。

<a name="installation"></a>
## 安装

> [!WARNING]
> Pulse 的第一方存储实现目前需要 MySQL、MariaDB 或 PostgreSQL 数据库。如果您使用不同的数据库引擎，则需要单独的 MySQL、MariaDB 或 PostgreSQL 数据库来存储 Pulse 数据。

您可以使用Composer包管理器安装 Pulse：

```shell
composer require laravel/pulse
```

接下来，您应该使用`vendor:publish` Artisan命令发布Pulse配置和迁移文件：

```shell
php artisan vendor:publish --provider="Laravel\Pulse\PulseServiceProvider"
```

最后，您应该运行`migrate`命令来创建存储Pulse数据所需的表：

```shell
php artisan migrate
```

一旦 Pulse 的数据库迁移运行完毕，您就可以通过`/pulse`路径访问 Pulse 仪表板。

> [!NOTE]
> 如果您不想将 Pulse 数据存储在应用程序的主数据库中，您可以[指定专用数据库连接](#using-a-different-database)。

<a name="configuration"></a>
### 配置

Pulse 的许多配置选项都可以使用环境变量进行控制。要查看可用选项、注册新记录器或配置高级选项，您可以发布`config/pulse.php`配置文件：

```shell
php artisan vendor:publish --tag=pulse-config
```

如果您的缓存配置定义了`serializable_classes`数组，则需要将这些类添加到该数组中以支持默认的脉冲卡：

```php
'serializable_classes' => [
    // ...
    Carbon\CarbonImmutable::class,
    Illuminate\Support\Collection::class,
    stdClass::class,
],
```

<a name="dashboard"></a>
## Dashboard

<a name="dashboard-authorization"></a>
### 授权

可以通过`/pulse`路由访问 Pulse 仪表板。默认情况下，您只能在`local`环境中访问此仪表板，因此您需要通过自定义`'viewPulse'`授权门来为您的生产环境配置授权。您可以在应用程序的`app/Providers/AppServiceProvider.php`文件中完成此操作：

```php
use App\Models\User;
use Illuminate\Support\Facades\Gate;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Gate::define('viewPulse', function (User $user) {
        return $user->isAdmin();
    });

    // ...
}
```

<a name="dashboard-customization"></a>
### 定制化

可以通过发布仪表板视图来配置 Pulse 仪表板卡和布局。仪表板视图将发布到`resources/views/vendor/pulse/dashboard.blade.php`：

```shell
php artisan vendor:publish --tag=pulse-dashboard
```

仪表板由[Livewire](https://livewire.laravel.com/)提供支持，允许您自定义卡片和布局，而无需重建任何 JavaScript 资源。

在此文件中，`<x-pulse>`组件负责渲染仪表板并为卡片提供网格布局。如果您希望仪表板跨越屏幕的整个宽度，您可以向组件提供`full-width`属性：

```blade
<x-pulse full-width>
    ...
</x-pulse>
```

默认情况下，`<x-pulse>`组件将创建一个 12 列网格，但您可以使用`cols`属性自定义它：

```blade
<x-pulse cols="16">
    ...
</x-pulse>
```

每张卡片接受`cols`和`rows`属性来控制空间和位置：

```blade
<livewire:pulse.usage cols="4" rows="2" />
```

大多数卡片还接受`expand`属性来显示完整卡片而不是滚动：

```blade
<livewire:pulse.slow-queries expand />
```

<a name="dashboard-resolving-users"></a>
### 解析用户

对于显示用户信息的卡（例如“应用程序使用情况”卡），Pulse 将仅记录用户的 ID。渲染仪表板时，Pulse 将从默认的`Authenticatable`模型中解析`name`和`email`字段，并使用 Gravatar Web 服务显示头像。

您可以通过调用应用程序的`App\Providers\AppServiceProvider`类中的`Pulse::user`方法来自定义字段和头像。

`user`方法接受一个闭包，该闭包将接收要显示的`Authenticatable`模型，并应返回一个包含`name`、`extra`和`avatar`信息给用户的数组：

```php
use Laravel\Pulse\Facades\Pulse;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Pulse::user(fn ($user) => [
        'name' => $user->name,
        'extra' => $user->email,
        'avatar' => $user->avatar_url,
    ]);

    // ...
}
```

> [!NOTE]
> 您可以通过实现`Laravel\Pulse\Contracts\ResolvesUsers`契约并将其绑定在Laravel的[服务容器](/docs/{{version}}/container#binding-a-singleton)中来完全自定义如何捕获和检索经过身份验证的用户。

<a name="dashboard-cards"></a>
### 卡片

<a name="servers-card"></a>
#### 服务器

`<livewire:pulse.servers />`卡显示所有运行`pulse:check`命令的服务器的系统资源使用情况。有关系统资源报告的更多信息，请参阅有关[服务器记录器](#servers-recorder)的文档。

如果您更换基础设施中的服务器，您可能希望在给定的持续时间后停止在 Pulse 仪表板中显示不活动的服务器。您可以使用`ignore-after`属性来完成此操作，该属性接受秒数，在该秒数之后应从 Pulse 仪表板中删除不活动的服务器。或者，您可以提供相对时间格式的字符串，例如`1 hour`或`3 days and 1 hour`：

```blade
<livewire:pulse.servers ignore-after="3 hours" />
```

<a name="application-usage-card"></a>
#### 应用程序使用

`<livewire:pulse.usage />`卡显示向您的应用程序发出请求、调度任务以及遇到缓慢请求的前 10 位用户。

如果您希望同时在屏幕上查看所有使用指标，您可以多次包含卡片并指定`type`属性：

```blade
<livewire:pulse.usage type="requests" />
<livewire:pulse.usage type="slow_requests" />
<livewire:pulse.usage type="jobs" />
```

要了解如何自定义 Pulse 检索和显示用户信息的方式，请参阅我们的文档[解析用户](#dashboard-resolving-users)。

> [!NOTE]
> 如果您的应用程序收到大量请求或派发大量任务，您不妨启用[抽样](#sampling)。有关详细信息，请参阅[用户请求记录器](#user-requests-recorder)、[用户任务记录器](#user-jobs-recorder)和[慢任务记录器](#slow-jobs-recorder)文档。

<a name="exceptions-card"></a>
#### 例外情况

`<livewire:pulse.exceptions />`卡显示您的申请中发生异常的频率和新近度。默认情况下，异常根据异常类和发生位置进行分组。有关详细信息，请参阅[异常记录器](#exceptions-recorder)文档。

<a name="queues-card"></a>
#### 队列

`<livewire:pulse.queues />`卡显示应用程序中队列的吞吐量，包括排队、正在处理、已处理、已释放和失败的任务数。有关详细信息，请参阅[队列记录器](#queues-recorder)文档。

<a name="slow-requests-card"></a>
#### 缓慢的请求

`<livewire:pulse.slow-requests />`卡显示对您的应用程序的传入请求超过配置的阈值（默认情况下为 1,000 毫秒）。有关详细信息，请参阅[慢请求记录器](#slow-requests-recorder)文档。

<a name="slow-jobs-card"></a>
#### 缓慢的工作

`<livewire:pulse.slow-jobs />`卡显示应用程序中超过配置阈值的队列任务，默认情况下为 1,000 毫秒。有关详细信息，请参阅[慢任务记录器](#slow-jobs-recorder)文档。

<a name="slow-queries-card"></a>
#### 慢速查询

`<livewire:pulse.slow-queries />`卡显示您的应用程序中超过配置阈值的数据库查询，默认情况下为 1,000 毫秒。

默认情况下，慢查询根据 SQL 查询（无绑定）及其发生位置进行分组，但如果您希望仅根据 SQL 查询进行分组，则可以选择不捕获位置。

如果由于非常大的 SQL 查询接收语法高亮而遇到渲染性能问题，您可以通过添加`without-highlighting`属性来禁用高亮：

```blade
<livewire:pulse.slow-queries without-highlighting />
```

更多信息请参见[慢查询记录器](#slow-queries-recorder)文档。

<a name="slow-outgoing-requests-card"></a>
#### 传出请求缓慢

`<livewire:pulse.slow-outgoing-requests />`卡显示使用Laravel的[HTTP客户端](/docs/{{version}}/http-client)发出的超出配置阈值（默认为 1,000 毫秒）的传出请求。

默认情况下，条目将按完整 URL 分组。但是，您可能希望使用正则表达式对类似的传出请求进行规范化或分组。更多信息请参见[慢速传出请求记录器](#slow-outgoing-requests-recorder)文档。

<a name="cache-card"></a>
#### 缓存

`<livewire:pulse.cache />`卡显示您的应用程序的缓存命中和未命中统计信息，包括全局的和单个键的。

默认情况下，条目将按键分组。但是，您可能希望使用正则表达式对相似的键进行规范化或分组。更多信息请参见[缓存交互记录器](#cache-interactions-recorder)文档。

<a name="capturing-entries"></a>
## 捕获条目

大多数Pulse记录器会根据Laravel调度的框架事件自动捕获条目。然而，[服务器记录器](#servers-recorder)和一些第三方卡必须定期轮询信息。要使用这些卡，您必须在所有单独的应用程序服务器上运行`pulse:check`守护进程：

```shell
php artisan pulse:check
```

> [!NOTE]
> 要让`pulse:check`进程在后台永久运行，应该使用进程监视器（例如Supervisor）来确保该命令不会停止运行。

由于`pulse:check`命令是一个长期存在的进程，因此在不重新启动的情况下它不会看到代码库的更改。您应该在应用程序的部署过程中通过调用`pulse:restart`命令来优雅地重新启动该命令：

```shell
php artisan pulse:restart
```

> [!NOTE]
> Pulse 使用[缓存](/docs/{{version}}/cache)来存储重启信号，因此在使用此功能之前，您应该验证是否为您的应用程序正确配置了缓存驱动程序。

<a name="recorders"></a>
### 录音机

记录器负责从应用程序中捕获条目以记录在 Pulse 数据库中。记录器在[脉冲配置文件](#configuration)的`recorders`部分进行注册和配置。

<a name="cache-interactions-recorder"></a>
#### 缓存交互

`CacheInteractions`记录器捕获有关应用程序中发生的[缓存](/docs/{{version}}/cache)命中和未命中的信息，并显示在[缓存](#cache-card)卡上。

您可以选择调整[采样率](#sampling)和忽略的按键模式。

您还可以配置按键分组，以便将相似的按键分组为单个条目。例如，您可能希望从缓存相同类型信息的密钥中删除唯一 ID。使用正则表达式配置组来“查找和替换”密钥的部分。配置文件中包含一个示例：

```php
Recorders\CacheInteractions::class => [
    // ...
    'groups' => [
        // '/:\d+/' => ':*',
    ],
],
```

将使用第一个匹配的模式。如果没有模式匹配，则将按原样捕获密钥。

<a name="exceptions-recorder"></a>
#### 例外情况

`Exceptions`记录器捕获有关您的申请中发生的可报告异常的信息，并显示在[例外情况](#exceptions-card)卡上。

您可以选择调整[采样率](#sampling)并忽略异常模式。您还可以配置是否捕获异常源自的位置。捕获的位置将显示在 Pulse 仪表板上，有助于追踪异常源；但是，如果相同的异常发生在多个位置，则每个唯一位置都会出现多次。

<a name="queues-recorder"></a>
#### 队列

`Queues`记录器捕获有关应用程序队列的信息以显示在[队列](#queues-card)上。

您可以选择调整[采样率](#sampling)和忽略的任务模式。

<a name="slow-jobs-recorder"></a>
#### 缓慢的工作

`SlowJobs`记录器捕获有关应用程序中发生的慢速任务的信息，并显示在[缓慢的工作](#slow-jobs-recorder)卡上。

您可以选择调整慢速任务阈值[采样率](#sampling)和忽略的任务模式。

您可能有一些工作预计比其他工作需要更长的时间。在这些情况下，您可以配置每个任务的阈值：

```php
Recorders\SlowJobs::class => [
    // ...
    'threshold' => [
        '#^App\\Jobs\\GenerateYearlyReports$#' => 5000,
        'default' => env('PULSE_SLOW_JOBS_THRESHOLD', 1000),
    ],
],
```

如果没有正则表达式模式与任务的类名匹配，则将使用`'default'`值。

<a name="slow-outgoing-requests-recorder"></a>
#### 传出请求缓慢

`SlowOutgoingRequests`记录器捕获使用Laravel的[HTTP客户端](/docs/{{version}}/http-client)发出的超出配置阈值的传出HTTP请求的信息，并在[传出请求缓慢](#slow-outgoing-requests-card)卡上显示。

您可以选择调整慢速传出请求阈值[采样率](#sampling)和忽略的 URL 模式。

您可能有一些传出请求，您预计比其他请求需要更长的时间。在这些情况下，您可以配置每个请求的阈值：

```php
Recorders\SlowOutgoingRequests::class => [
    // ...
    'threshold' => [
        '#backup.zip$#' => 5000,
        'default' => env('PULSE_SLOW_OUTGOING_REQUESTS_THRESHOLD', 1000),
    ],
],
```

如果没有正则表达式模式与请求的 URL 匹配，则将使用`'default'`值。

您还可以配置 URL 分组，以便将相似的 URL 分组为单个条目。例如，您可能希望仅从 URL 路径或按域分组中删除唯一 ID。使用正则表达式配置组来“查找和替换”URL 的某些部分。配置文件中包含一些示例：

```php
Recorders\SlowOutgoingRequests::class => [
    // ...
    'groups' => [
        // '#^https://api\.github\.com/repos/.*$#' => 'api.github.com/repos/*',
        // '#^https?://([^/]*).*$#' => '\1',
        // '#/\d+#' => '/*',
    ],
],
```

将使用第一个匹配的模式。如果没有匹配的模式，则将按原样捕获 URL。

<a name="slow-queries-recorder"></a>
#### 慢速查询

`SlowQueries`记录器捕获应用程序中超出配置阈值的任何数据库查询，以显示在[慢速查询](#slow-queries-card)卡上。

您可以选择调整慢速查询阈值[采样率](#sampling)和忽略的查询模式。您还可以配置是否捕获查询位置。捕获的位置将显示在 Pulse 仪表板上，这可以帮助追踪查询来源；但是，如果在多个位置进行相同的查询，则每个唯一位置都会出现多次。

您可能有一些查询预计比其他查询需要更长的时间。在这些情况下，您可以配置每个查询的阈值：

```php
Recorders\SlowQueries::class => [
    // ...
    'threshold' => [
        '#^insert into `yearly_reports`#' => 5000,
        'default' => env('PULSE_SLOW_QUERIES_THRESHOLD', 1000),
    ],
],
```

如果没有正则表达式模式与查询的 SQL 匹配，则将使用`'default'`值。

<a name="slow-requests-recorder"></a>
#### 缓慢的请求

`Requests`记录器捕获有关向您的应用程序发出的请求的信息，以显示在[缓慢的请求](#slow-requests-card)和[应用程序使用](#application-usage-card)卡上。

您可以选择调整慢速路由阈值[采样率](#sampling)和忽略的路径。

您可能有一些请求预计会比其他请求花费更长的时间。在这些情况下，您可以配置每个请求的阈值：

```php
Recorders\SlowRequests::class => [
    // ...
    'threshold' => [
        '#^/admin/#' => 5000,
        'default' => env('PULSE_SLOW_REQUESTS_THRESHOLD', 1000),
    ],
],
```

如果没有正则表达式模式与请求的 URL 匹配，则将使用`'default'`值。

<a name="servers-recorder"></a>
#### 服务器

`Servers`记录器捕获为您的应用程序提供支持的服务器的CPU、内存和存储使用情况，并显示在[服务器](#servers-card)卡上。该记录器要求[脉冲：检查命令](#capturing-entries)在您想要监控的每台服务器上运行。

每个报告服务器必须有一个唯一的名称。默认情况下，Pulse 将使用PHP的`gethostname`函数返回的值。如果你想自定义，可以设置`PULSE_SERVER_NAME`环境变量：

```env
PULSE_SERVER_NAME=load-balancer
```

Pulse 配置文件还允许您自定义受监控的目录。

<a name="user-jobs-recorder"></a>
#### 用户任务

`UserJobs`记录器捕获有关在您的应用程序中调度任务的用户的信息，并显示在[应用程序使用](#application-usage-card)卡上。

您可以选择调整[采样率](#sampling)和忽略的任务模式。

<a name="user-requests-recorder"></a>
#### 用户请求

`UserRequests`记录器捕获有关向您的应用程序发出请求的用户的信息，并显示在[应用程序使用](#application-usage-card)卡上。

您可以选择调整[采样率](#sampling)并忽略 URL 模式。

<a name="filtering"></a>
### 过滤

正如我们所看到的，许多[录音机](#recorders)提供了通过配置“忽略”传入条目的功能，例如请求的 URL。但是，有时根据其他因素（例如当前经过身份验证的用户）过滤掉记录可能很有用。要过滤掉这些记录，您可以将一个闭包传递给 Pulse 的`filter`方法。通常，应该在应用程序的`AppServiceProvider`的`boot`方法中调用`filter`方法：

```php
use Illuminate\Support\Facades\Auth;
use Laravel\Pulse\Entry;
use Laravel\Pulse\Facades\Pulse;
use Laravel\Pulse\Value;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Pulse::filter(function (Entry|Value $entry) {
        return Auth::user()->isNotAdmin();
    });

    // ...
}
```

<a name="performance"></a>
## 性能

Pulse 旨在融入现有应用程序，而不需要任何额外的基础设施。然而，对于高流量应用程序，有多种方法可以消除 Pulse 对应用程序性能可能产生的影响。

<a name="using-a-different-database"></a>
### 使用不同的数据库

对于高流量应用程序，您可能更愿意使用 Pulse 的专用数据库连接，以避免影响您的应用程序数据库。

您可以通过设置`PULSE_DB_CONNECTION`环境变量来自定义 Pulse 使用的[数据库连接](/docs/{{version}}/database#configuration)。

```env
PULSE_DB_CONNECTION=pulse
```

<a name="ingest"></a>
### Redis 摄取

> [!WARNING]
> Redis Ingest 需要 Redis 6.2 或更高版本以及`phpredis`或`predis`作为应用程序配置的 Redis 客户端驱动程序。

默认情况下，当 HTTP 响应发送到客户端或处理完任务后，Pulse 会将条目直接存储到[配置的数据库连接](#using-a-different-database)；但是，您可以使用 Pulse 的 Redis 摄取驱动程序将条目发送到 Redis 流。可以通过配置`PULSE_INGEST_DRIVER`环境变量来启用：

```ini
PULSE_INGEST_DRIVER=redis
```

Pulse 默认会使用你默认的[Redis连接](/docs/{{version}}/redis#configuration)，但你可以通过`PULSE_REDIS_CONNECTION`环境变量进行自定义：

```ini
PULSE_REDIS_CONNECTION=pulse
```

> [!WARNING]
> 使用 Redis 摄取驱动程序时，您的 Pulse 安装应始终使用与 Redis 支持的队列不同的 Redis 连接（如果适用）。

使用Redis采集时，您需要运行`pulse:work`命令来监控流并将条目从Redis移动到Pulse的数据库表中。

```shell
php artisan pulse:work
```

> [!NOTE]
> 为了让`pulse:work`进程在后台永久运行，您应该使用进程监视器（例如Supervisor）来确保Pulse工作线程不会停止运行。

由于`pulse:work`命令是一个长期存在的进程，因此在不重新启动的情况下它不会看到代码库的更改。您应该在应用程序的部署过程中通过调用`pulse:restart`命令来优雅地重新启动该命令：

```shell
php artisan pulse:restart
```

> [!NOTE]
> Pulse 使用[缓存](/docs/{{version}}/cache)来存储重启信号，因此在使用此功能之前，您应该验证是否为您的应用程序正确配置了缓存驱动程序。

<a name="sampling"></a>
### 采样

默认情况下，Pulse 将捕获应用程序中发生的每个相关事件。对于高流量应用程序，这可能导致需要在仪表板中聚合数百万个数据库行，尤其是在较长的时间段内。

您也可以选择在某些脉冲数据记录仪上启用“采样”。例如，在[用户请求](#user-requests-recorder)记录器上将采样率设置为`0.1`将意味着您仅记录应用程序的大约 10% 的请求。在仪表板中，这些值将被放大并带有前缀`~`以表明它们是近似值。

一般来说，特定指标的条目越多，您可以安全地将采样率设置得越低，而不会牺牲太多的准确性。

<a name="trimming"></a>
### 修剪

一旦存储的条目超出仪表板窗口，Pulse 将自动修剪它们。使用可在 Pulse [配置文件](#configuration)中自定义的抽签系统摄取数据时会进行修剪。

<a name="pulse-exceptions"></a>
### 处理脉冲异常

如果在捕获 Pulse 数据时发生异常，例如无法连接到存储数据库，Pulse 将默默地失败，以避免影响您的应用程序。

如果您希望自定义如何处理这些异常，您可以为`handleExceptionsUsing`方法提供一个闭包：

```php
use Laravel\Pulse\Facades\Pulse;
use Illuminate\Support\Facades\Log;

Pulse::handleExceptionsUsing(function ($e) {
    Log::debug('An exception happened in Pulse', [
        'message' => $e->getMessage(),
        'stack' => $e->getTraceAsString(),
    ]);
});
```

<a name="custom-cards"></a>
## 定制卡

Pulse 允许您构建自定义卡片来显示与您的应用程序特定需求相关的数据。 Pulse 使用[Livewire](https://livewire.laravel.com)，因此您可能需要在构建第一张自定义卡之前使用[查看其文档](https://livewire.laravel.com/docs)。

<a name="custom-card-components"></a>
### 卡组件

在LaravelPulse中创建自定义卡首先要扩展基础`Card` Livewire组件并定义相应的视图：

```php
namespace App\Livewire\Pulse;

use Laravel\Pulse\Livewire\Card;
use Livewire\Attributes\Lazy;

#[Lazy]
class TopSellers extends Card
{
    public function render()
    {
        return view('livewire.pulse.top-sellers');
    }
}
```

当使用Livewire的[延迟加载](https://livewire.laravel.com/docs/lazy)功能时，`Card`组件将自动提供一个占位符，该占位符尊重传递给组件的`cols`和`rows`属性。

在编写 Pulse 卡的相应视图时，您可以利用 Pulse 的Blade组件来获得一致的外观和感觉：

```blade
<x-pulse::card :cols="$cols" :rows="$rows" :class="$class" wire:poll.5s="">
    <x-pulse::card-header name="Top Sellers">
        <x-slot:icon>
            ...
        </x-slot:icon>
    </x-pulse::card-header>

    <x-pulse::scroll :expand="$expand">
        ...
    </x-pulse::scroll>
</x-pulse::card>
```

`$cols`、`$rows`、`$class`和`$expand`变量应传递到各自的Blade组件，以便可以从仪表板视图自定义卡片布局。您可能还希望在视图中包含`wire:poll.5s=""`属性，以使卡片自动更新。

一旦您定义了Livewire组件和模板，该卡可能会包含在您的[仪表板视图](#dashboard-customization)中：

```blade
<x-pulse>
    ...

    <livewire:pulse.top-sellers cols="4" />
</x-pulse>
```

> [!NOTE]
> 如果您的卡包含在包装中，则需要使用`Livewire::component`方法将组件注册为Livewire。

<a name="custom-card-styling"></a>
### 造型

如果您的卡需要除 Pulse 包含的类和组件之外的其他样式，可以使用一些选项为您的卡添加自定义 CSS。

<a name="custom-card-styling-vite"></a>
#### Laravel Vite集成

如果您的自定义卡位于应用程序的代码库中并且您正在使用Laravel的[Vite集成](/docs/{{version}}/vite)，则可以更新您的`vite.config.js`文件以包含卡的专用 CSS 入口点：

```js
laravel({
    input: [
        'resources/css/pulse/top-sellers.css',
        // ...
    ],
}),
```

然后你可以在[仪表板视图](#dashboard-customization)中使用`@vite` Blade指令，指定你的卡的CSS入口点：

```blade
<x-pulse>
    @vite('resources/css/pulse/top-sellers.css')

    ...
</x-pulse>
```

<a name="custom-card-styling-css"></a>
#### CSS 文件

对于其他用例，包括包中包含的 Pulse 卡，您可以通过在Livewire组件上定义一个`css`方法来指示 Pulse 加载其他样式表，该方法返回 CSS 文件的文件路径：

```php
class TopSellers extends Card
{
    // ...

    protected function css()
    {
        return __DIR__.'/../../dist/top-sellers.css';
    }
}
```

当此卡包含在仪表板上时，Pulse 会自动将此文件的内容包含在`<style>`标签内，因此不需要将其发布到`public`目录。

<a name="custom-card-styling-tailwind"></a>
#### Tailwind CSS

使用 Tailwind CSS 时，您应该创建一个专用的 CSS 入口点。以下示例排除了 Pulse 已包含的 Tailwind 的[预检](https://tailwindcss.com/docs/preflight)基本样式，并使用 CSS 选择器确定 Tailwind 的范围，以避免与 Pulse 的 Tailwind 类发生冲突：

```css
@import "tailwindcss/theme.css";

@custom-variant dark (&:where(.dark, .dark *));
@source "./../../views/livewire/pulse/top-sellers.blade.php";

@theme {
  /* ... */
}

#top-sellers {
  @import "tailwindcss/utilities.css" source(none);
}
```

您还需要在卡片视图中包含与入口点中的 CSS 选择器相匹配的`id`或`class`属性：

```blade
<x-pulse::card id="top-sellers" :cols="$cols" :rows="$rows" class="$class">
    ...
</x-pulse::card>
```

<a name="custom-card-data"></a>
### 数据采集和聚合

定制卡可以从任何地方获取和显示数据；但是，您可能希望利用 Pulse 强大且高效的数据记录和聚合系统。

<a name="custom-card-data-capture"></a>
#### 捕获条目

Pulse允许您使用`Pulse::record`方法记录“条目”：

```php
use Laravel\Pulse\Facades\Pulse;

Pulse::record('user_sale', $user->id, $sale->amount)
    ->sum()
    ->count();
```

提供给`record`方法的第一个参数是您正在记录的条目的`type`，而第二个参数是`key`，用于确定如何对聚合数据进行分组。对于大多数聚合方法，您还需要指定要聚合的`value`。在上面的例子中，被聚合的值为`$sale->amount`。然后，您可以调用一种或多种聚合方法（例如`sum`），以便 Pulse 可以将预先聚合的值捕获到“桶”中，以便以后高效检索。

可用的聚合方法有：

* `avg`
* `count`
* `max`
* `min`
* `sum`

> [!NOTE]
> 在构建捕获当前经过身份验证的用户 ID 的卡包时，您应该使用`Pulse::resolveAuthenticatedUserId()`方法，该方法尊重对应用程序所做的任何[用户解析器自定义](#dashboard-resolving-users)。

<a name="custom-card-data-retrieval"></a>
#### 检索聚合数据

在扩展 Pulse 的`Card` Livewire组件时，您可以使用`aggregate`方法来检索仪表板中查看的时间段的聚合数据：

```php
class TopSellers extends Card
{
    public function render()
    {
        return view('livewire.pulse.top-sellers', [
            'topSellers' => $this->aggregate('user_sale', ['sum', 'count'])
        ]);
    }
}
```

`aggregate`方法返回PHP `stdClass`个对象的集合。每个对象将包含之前捕获的`key`属性，以及每个请求的聚合的键：

```blade
@foreach ($topSellers as $seller)
    {{ $seller->key }}
    {{ $seller->sum }}
    {{ $seller->count }}
@endforeach
```

Pulse 将主要从预先聚合的存储桶中检索数据；因此，指定的聚合必须已使用`Pulse::record`方法预先捕获。最旧的存储桶通常会部分落在该周期之外，因此 Pulse 将聚合最旧的条目以填补空白并给出整个周期的准确值，而无需聚合每个轮询请求的整个周期。

您还可以使用`aggregateTotal`方法检索给定类型的总值。例如，以下方法将检索所有用户销售额的总计，而不是按用户对它们进行分组。

```php
$total = $this->aggregateTotal('user_sale', 'sum');
```

<a name="custom-card-displaying-users"></a>
#### 显示用户

当使用将用户 ID 记录为键的聚合时，您可以使用`Pulse::resolveUsers`方法将键解析为用户记录：

```php
$aggregates = $this->aggregate('user_sale', ['sum', 'count']);

$users = Pulse::resolveUsers($aggregates->pluck('key'));

return view('livewire.pulse.top-sellers', [
    'sellers' => $aggregates->map(fn ($aggregate) => (object) [
        'user' => $users->find($aggregate->key),
        'sum' => $aggregate->sum,
        'count' => $aggregate->count,
    ])
]);
```

`find`方法返回一个包含`name`、`extra`和`avatar`键的对象，您可以选择将其直接传递给`<x-pulse::user-card>` Blade组件：

```blade
<x-pulse::user-card :user="{{ $seller->user }}" :stats="{{ $seller->sum }}" />
```

<a name="custom-recorders"></a>
#### 定制录音机

包作者可能希望提供记录器类以允许用户配置数据捕获。

记录器注册在应用程序的`config/pulse.php`配置文件的`recorders`部分：

```php
[
    // ...
    'recorders' => [
        Acme\Recorders\Deployments::class => [
            // ...
        ],

        // ...
    ],
]
```

录音机可以通过指定`$listen`属性来监听事件。 Pulse会自动注册监听器并调用录音器`record`方法：

```php
<?php

namespace Acme\Recorders;

use Acme\Events\Deployment;
use Illuminate\Support\Facades\Config;
use Laravel\Pulse\Facades\Pulse;

class Deployments
{
    /**
     * The events to listen for.
     *
     * @var array<int, class-string>
     */
    public array $listen = [
        Deployment::class,
    ];

    /**
     * Record the deployment.
     */
    public function record(Deployment $event): void
    {
        $config = Config::get('pulse.recorders.'.static::class);

        Pulse::record(
            // ...
        );
    }
}
```
