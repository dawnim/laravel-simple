# Telescope

- [简介](#introduction)
- [安装](#installation)
    - [仅本地安装](#local-only-installation)
    - [配置](#configuration)
    - [数据修剪](#data-pruning)
    - [仪表板授权](#dashboard-authorization)
- [升级望远镜](#upgrading-telescope)
- [过滤](#filtering)
    - [参赛作品](#filtering-entries)
    - [批次](#filtering-batches)
- [标记](#tagging)
- [可用观察者](#available-watchers)
    - [批量观察者](#batch-watcher)
    - [缓存观察者](#cache-watcher)
    - [命令观察者](#command-watcher)
    - [转储观察者](#dump-watcher)
    - [事件观察者](#event-watcher)
    - [异常观察者](#exception-watcher)
    - [守门人](#gate-watcher)
    - [HTTP 客户端观察者](#http-client-watcher)
    - [工作观察员](#job-watcher)
    - [日志观察者](#log-watcher)
    - [邮件观察者](#mail-watcher)
    - [模型观察者](#model-watcher)
    - [通知观察者](#notification-watcher)
    - [查询观察者](#query-watcher)
    - [Redis 观察者](#redis-watcher)
    - [请求观察者](#request-watcher)
    - [日程观察者](#schedule-watcher)
    - [查看观察者](#view-watcher)
- [显示用户头像](#displaying-user-avatars)

<a name="introduction"></a>
## 简介

[Laravel 望远镜](https://github.com/laravel/telescope)是您本地Laravel开发环境的绝佳伴侣。 Telescope 可以深入了解进入应用程序的请求、异常、日志条目、数据库查询、队列任务、邮件、通知、缓存操作、计划任务、变量转储等。

<img src="https://laravel.com/img/docs/telescope-example.png">

<a name="installation"></a>
## 安装

您可以使用Composer包管理器将 Telescope 安装到您的Laravel项目中：

```shell
composer require laravel/telescope
```

安装 Telescope 后，使用`telescope:install` Artisan命令发布其资源和迁移。安装 Telescope 后，还应该运行`migrate`命令来创建存储 Telescope 数据所需的表：

```shell
php artisan telescope:install

php artisan migrate
```

最后，您可以通过`/telescope`路由访问Telescope仪表板。

<a name="local-only-installation"></a>
### 仅本地安装

如果您打算仅使用 Telescope 来辅助您的本地开发，您可以使用`--dev`标志安装 Telescope：

```shell
composer require laravel/telescope --dev

php artisan telescope:install

php artisan migrate
```

运行`telescope:install`后，您应该从应用程序的`bootstrap/providers.php`配置文件中删除`TelescopeServiceProvider`服务提供商注册。相反，在`App\Providers\AppServiceProvider`类的`register`方法中手动注册 Telescope 的服务提供者。在注册提供商之前，我们会确保当前环境为`local`：

```php
/**
 * Register any application services.
 */
public function register(): void
{
    if ($this->app->environment('local') && class_exists(\Laravel\Telescope\TelescopeServiceProvider::class)) {
        $this->app->register(\Laravel\Telescope\TelescopeServiceProvider::class);
        $this->app->register(TelescopeServiceProvider::class);
    }
}
```

最后，您还应该通过在`composer.json`文件中添加以下内容来防止 Telescope 包成为[自动发现](/docs/{{version}}/packages#package-discovery)：

```json
"extra": {
    "laravel": {
        "dont-discover": [
            "laravel/telescope"
        ]
    }
},
```

<a name="configuration"></a>
### 配置

Telescope的资源发布后，其主配置文件将位于`config/telescope.php`。该配置文件允许您配置您的[观察者选项](#available-watchers)。每个配置选项都包含其用途的描述，因此请务必彻底探索该文件。

如果需要，您可以使用`enabled`配置选项完全禁用 Telescope 的数据收集：

```php
'enabled' => env('TELESCOPE_ENABLED', true),
```

<a name="content-security-policy-csp-nonce"></a>
#### 内容安全策略 (CSP) 随机数

如果您想在望远镜视图中使用的脚本和样式标签上使用[随机数属性](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/nonce)作为[内容安全策略](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP)的一部分，您可以使用`Telescope::cspNonce`方法来指定要使用的随机数。通常应在中间件中调用此方法，以便为每个请求分配一个新的随机数：

```php
use Closure;
use Illuminate\Http\Request;
use Laravel\Telescope\Telescope;
use Symfony\Component\HttpFoundation\Response;

public function handle(Request $request, Closure $next): Response
{
    Telescope::cspNonce('csp-nonce');

    return $next($request);
}
```

您可以将此中间件添加到应用程序的`config/telescope.php`配置文件中的`middleware`选项中：

```php
'middleware' => [
    'web',
    App\Http\Middleware\AddTelescopeCspNonce::class,
    Authorize::class,
],
```

<a name="data-pruning"></a>
### 数据修剪

如果不进行剪枝，`telescope_entries`表可以很快积累记录。为了缓解这种情况，您应该每天运行[时间表](/docs/{{version}}/scheduling) `telescope:prune` Artisan命令：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('telescope:prune')->daily();
```

默认情况下，所有超过 24 小时的条目都将被删除。调用命令时可以使用`hours`选项来决定望远镜数据保留多长时间。例如，以下命令将删除 48 小时前创建的所有记录：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('telescope:prune --hours=48')->daily();
```

<a name="dashboard-authorization"></a>
### 仪表板授权

可以通过`/telescope`路由访问望远镜仪表板。默认情况下，您只能在`local`环境中访问此仪表板。在你的`app/Providers/TelescopeServiceProvider.php`文件中，有一个[授权门](/docs/{{version}}/authorization#gates)定义。此授权门控制在**非本地**环境中对 Telescope 的访问。您可以根据需要自由修改此门以限制对您的望远镜安装的访问：

```php
use App\Models\User;

/**
 * Register the Telescope gate.
 *
 * This gate determines who can access Telescope in non-local environments.
 */
protected function gate(): void
{
    Gate::define('viewTelescope', function (User $user) {
        return in_array($user->email, [
            'taylor@laravel.com',
        ]);
    });
}
```

> [!WARNING]
> 您应该确保在生产环境中将`APP_ENV`环境变量更改为`production`。否则，您的望远镜安装将被公开。

<a name="upgrading-telescope"></a>
## 升级望远镜

当升级到新的 Telescope 主要版本时，请务必仔细查看[升级指南](https://github.com/laravel/telescope/blob/master/UPGRADE.md)。

此外，当升级到任何新的 Telescope 版本时，您应该重新发布 Telescope 的资源：

```shell
php artisan telescope:publish
```

为了使资源保持最新并避免将来更新时出现问题，您可以将`vendor:publish --tag=laravel-assets`命令添加到应用程序的`composer.json`文件中的`post-update-cmd`脚本中：

```json
{
    "scripts": {
        "post-update-cmd": [
            "@php artisan vendor:publish --tag=laravel-assets --ansi --force"
        ]
    }
}
```

<a name="filtering"></a>
## 过滤

<a name="filtering-entries"></a>
### 参赛作品

您可以通过`App\Providers\TelescopeServiceProvider`类中定义的`filter`闭包过滤 Telescope 记录的数据。默认情况下，该闭包记录`local`环境中的所有数据以及所有其他环境中的异常、失败任务、计划任务以及带有受监控标签的数据：

```php
use Laravel\Telescope\IncomingEntry;
use Laravel\Telescope\Telescope;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->hideSensitiveRequestDetails();

    Telescope::filter(function (IncomingEntry $entry) {
        if ($this->app->environment('local')) {
            return true;
        }

        return $entry->isReportableException() ||
            $entry->isFailedJob() ||
            $entry->isScheduledTask() ||
            $entry->isSlowQuery() ||
            $entry->hasMonitoredTag();
    });
}
```

<a name="filtering-batches"></a>
### 批次

虽然`filter`闭包过滤单个条目的数据，但您可以使用`filterBatch`方法注册一个闭包，过滤给定请求或控制台命令的所有数据。如果闭包返回`true`，则所有条目都被 Telescope 记录：

```php
use Illuminate\Support\Collection;
use Laravel\Telescope\IncomingEntry;
use Laravel\Telescope\Telescope;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->hideSensitiveRequestDetails();

    Telescope::filterBatch(function (Collection $entries) {
        if ($this->app->environment('local')) {
            return true;
        }

        return $entries->contains(function (IncomingEntry $entry) {
            return $entry->isReportableException() ||
                $entry->isFailedJob() ||
                $entry->isScheduledTask() ||
                $entry->isSlowQuery() ||
                $entry->hasMonitoredTag();
            });
    });
}
```

<a name="tagging"></a>
## 标记

Telescope 允许您通过“标签”搜索条目。通常，标签是Eloquent模型类名称或经过身份验证的用户 ID，Telescope 自动添加到条目中。有时，您可能希望将自己的自定义标签附加到条目上。为此，您可以使用`Telescope::tag`方法。 `tag`方法接受一个闭包，该闭包应返回一个标签数组。闭包返回的标签将与 Telescope 自动附加到条目的任何标签合并。通常，您应该在`App\Providers\TelescopeServiceProvider`类的`register`方法中调用`tag`方法：

```php
use Laravel\Telescope\EntryType;
use Laravel\Telescope\IncomingEntry;
use Laravel\Telescope\Telescope;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->hideSensitiveRequestDetails();

    Telescope::tag(function (IncomingEntry $entry) {
        return $entry->type === EntryType::REQUEST
            ? ['status:'.$entry->content['response_status']]
            : [];
    });
}
```

<a name="available-watchers"></a>
## 可用观察者

当执行请求或控制台命令时，望远镜“观察者”收集应用程序数据。您可以在`config/telescope.php`配置文件中自定义您想要启用的观察者列表：

```php
'watchers' => [
    Watchers\CacheWatcher::class => true,
    Watchers\CommandWatcher::class => true,
    // ...
],
```

一些观察者还允许您提供额外的自定义选项：

```php
'watchers' => [
    Watchers\QueryWatcher::class => [
        'enabled' => env('TELESCOPE_QUERY_WATCHER', true),
        'slow' => 100,
    ],
    // ...
],
```

<a name="batch-watcher"></a>
### 批量观察者

批处理观察器记录有关排队[批次](/docs/{{version}}/queues#job-batching)的信息，包括任务和连接信息。

<a name="cache-watcher"></a>
### 缓存观察者

当缓存键被命中、错过、更新和遗忘时，缓存观察器会记录数据。

<a name="command-watcher"></a>
### 命令观察者

每当执行Artisan命令时，命令观察器都会记录参数、选项、退出代码和输出。如果您想排除某些命令被观察者记录，您可以在`config/telescope.php`文件中的`ignore`选项中指定该命令：

```php
'watchers' => [
    Watchers\CommandWatcher::class => [
        'enabled' => env('TELESCOPE_COMMAND_WATCHER', true),
        'ignore' => ['key:generate'],
    ],
    // ...
],
```

<a name="dump-watcher"></a>
### 转储观察者

转储观察器在 Telescope 中记录并显示变量转储。当使用Laravel时，可以使用全局`dump`函数转储变量。必须在浏览器中打开转储观察程序选项卡才能记录转储，否则观察程序将忽略转储。

<a name="event-watcher"></a>
### 事件观察者

事件观察器记录应用程序调度的任何[事件](/docs/{{version}}/events)的有效负载、监听器和广播数据。 Laravel框架的内部事件被事件观察器忽略。

<a name="exception-watcher"></a>
### 异常观察者

异常观察器记录应用程序引发的任何可报告异常的数据和堆栈跟踪。

<a name="gate-watcher"></a>
### 守门人

门禁监控器记录您的应用程序进行的[门与策略](/docs/{{version}}/authorization)次检查的数据和结果。如果您想排除某些能力被观察者记录，您可以在`config/telescope.php`文件中的`ignore_abilities`选项中指定：

```php
'watchers' => [
    Watchers\GateWatcher::class => [
        'enabled' => env('TELESCOPE_GATE_WATCHER', true),
        'ignore_abilities' => ['viewNova'],
    ],
    // ...
],
```

<a name="http-client-watcher"></a>
### HTTP 客户端观察者

HTTP 客户端观察程序记录您的应用程序发出的传出[HTTP 客户端请求](/docs/{{version}}/http-client)。

<a name="job-watcher"></a>
### 工作观察员

Job Watcher 记录您的应用程序派发的任何[任务](/docs/{{version}}/queues)的数据和状态。

<a name="log-watcher"></a>
### 日志观察者

日志观察程序会为您的应用程序写入的任何日志记录[记录数据](/docs/{{version}}/logging)。

默认情况下，Telescope 只会记录`error`级及以上级别的日志。但是，您可以修改应用程序的`config/telescope.php`配置文件中的`level`选项来修改此行为：

```php
'watchers' => [
    Watchers\LogWatcher::class => [
        'enabled' => env('TELESCOPE_LOG_WATCHER', true),
        'level' => 'debug',
    ],

    // ...
],
```

<a name="mail-watcher"></a>
### 邮件观察者

邮件观察器允许您查看应用程序发送的[电子邮件](/docs/{{version}}/mail)的浏览器内预览及其相关数据。您也可以将电子邮件下载为`.eml`文件。

<a name="model-watcher"></a>
### 模型观察者

每当发送Eloquent [模范事件](/docs/{{version}}/eloquent#events)时，模型观察者就会记录模型变化。您可以通过观察者的`events`选项指定应记录哪些模型事件：

```php
'watchers' => [
    Watchers\ModelWatcher::class => [
        'enabled' => env('TELESCOPE_MODEL_WATCHER', true),
        'events' => ['eloquent.created*', 'eloquent.updated*'],
    ],
    // ...
],
```

如果您想记录在给定请求期间填充的模型数量，请启用`hydrations`选项：

```php
'watchers' => [
    Watchers\ModelWatcher::class => [
        'enabled' => env('TELESCOPE_MODEL_WATCHER', true),
        'events' => ['eloquent.created*', 'eloquent.updated*'],
        'hydrations' => true,
    ],
    // ...
],
```

<a name="notification-watcher"></a>
### 通知观察者

通知观察者记录您的应用程序发送的所有[通知](/docs/{{version}}/notifications)。如果通知触发电子邮件并且您启用了邮件观察程序，则该电子邮件也可以在邮件观察程序屏幕上预览。

<a name="query-watcher"></a>
### 查询观察者

查询观察器记录应用程序执行的所有查询的原始 SQL、绑定和执行时间。观察者还将任何慢于 100 毫秒的查询标记为`slow`。您可以使用观察者的`slow`选项自定义慢查询阈值：

```php
'watchers' => [
    Watchers\QueryWatcher::class => [
        'enabled' => env('TELESCOPE_QUERY_WATCHER', true),
        'slow' => 50,
    ],
    // ...
],
```

<a name="redis-watcher"></a>
### Redis 观察者

Redis 观察程序记录您的应用程序执行的所有[Redis](/docs/{{version}}/redis)条命令。如果您使用 Redis 进行缓存，Redis 观察器也会记录缓存命令。

<a name="request-watcher"></a>
### 请求观察者

请求观察器记录与应用程序处理的任何请求相关的请求、标头、会话和响应数据。您可以通过`size_limit`（以千字节为单位）选项限制您记录的响应数据：

```php
'watchers' => [
    Watchers\RequestWatcher::class => [
        'enabled' => env('TELESCOPE_REQUEST_WATCHER', true),
        'size_limit' => env('TELESCOPE_RESPONSE_SIZE_LIMIT', 64),
    ],
    // ...
],
```

<a name="schedule-watcher"></a>
### 日程观察者

调度观察程序记录您的应用程序运行的任何[计划任务](/docs/{{version}}/scheduling)的命令和输出。

<a name="view-watcher"></a>
### 查看观察者

视图观察者记录了渲染视图时使用的[视图](/docs/{{version}}/views)名称、路径、数据和“创作者”。

<a name="displaying-user-avatars"></a>
## 显示用户头像

Telescope 仪表板显示保存给定条目时经过身份验证的用户的用户头像。默认情况下，Telescope 将使用 Gravatar Web 服务检索头像。但是，您可以通过在`App\Providers\TelescopeServiceProvider`类中注册回调来自定义头像 URL。回调将接收用户的 ID 和电子邮件地址，并应返回用户的头像图像 URL：

```php
use App\Models\User;
use Laravel\Telescope\Telescope;

/**
 * Register any application services.
 */
public function register(): void
{
    // ...

    Telescope::avatar(function (?string $id, ?string $email) {
        return ! is_null($id)
            ? '/avatars/'.User::find($id)->avatar_path
            : '/generic-avatar.jpg';
    });
}
```
