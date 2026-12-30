# 日志

- [简介](#introduction)
- [配置](#configuration)
    - [可用的通道驱动程序](#available-channel-drivers)
    - [渠道先决条件](#channel-prerequisites)
    - [记录弃用警告](#logging-deprecation-warnings)
- [构建日志堆栈](#building-log-stacks)
- [写入日志消息](#writing-log-messages)
    - [上下文信息](#contextual-information)
    - [写入特定通道](#writing-to-specific-channels)
- [Monolog频道定制](#monolog-channel-customization)
    - [为频道定制独白](#customizing-monolog-for-channels)
    - [创建 Monolog 处理函数通道](#creating-monolog-handler-channels)
    - [通过工厂创建自定义渠道](#creating-custom-channels-via-factories)
- [使用 Pail 跟踪日志消息](#tailing-log-messages-using-pail)
    - [安装](#pail-installation)
    - [用途](#pail-usage)
    - [过滤日志](#pail-filtering-logs)

<a name="introduction"></a>
## 简介

为了帮助您更多地了解应用程序中发生的情况，Laravel提供了强大的日志记录服务，允许您将消息记录到文件、系统错误日志，甚至记录到 Slack 以通知您的整个团队。

Laravel日志记录是基于“通道”的。每个通道代表一种特定的日志信息写入方式。例如，`single`通道将日志文件写入单个日志文件，而`slack`通道将日志消息发送到Slack。日志消息可以根据其严重性写入多个通道。

在底层，Laravel利用[独白](https://github.com/Seldaek/monolog)库，它为各种强大的日志处理函数提供支持。 Laravel使得配置这些处理函数变得轻而易举，允许您混合和匹配它们来自定义应用程序的日志处理。

<a name="configuration"></a>
## 配置

控制应用程序日志记录行为的所有配置选项都位于`config/logging.php`配置文件中。该文件允许您配置应用程序的日志通道，因此请务必查看每个可用通道及其选项。我们将在下面回顾一些常见的选项。

默认情况下，Laravel在记录消息时将使用`stack`通道。 `stack`通道用于将多个日志通道聚合为一个通道。有关构建堆栈的更多信息，请查看[下面的文档](#building-log-stacks)。

<a name="available-channel-drivers"></a>
### 可用的通道驱动程序

每个日志通道均由“驱动程序”供电。驱动程序确定实际记录日志消息的方式和位置。以下日志通道驱动程序在每个Laravel应用程序中可用。大多数这些驱动程序的条目已存在于应用程序的`config/logging.php`配置文件中，因此请务必查看此文件以熟悉其内容：

<div class="overflow-auto">

| 名称         | 描述                                                          |
| ------------ | -------------------------------------------------------------------- |
| `custom`     | 调用指定工厂来创建通道的驱动程序。         |
| `daily`      | 一个基于`RotatingFileHandler`的 Monolog 驱动程序，每天轮换。    |
| `monthly`    | 基于`RotatingFileHandler`的 Monolog 驱动程序，每月轮换一次。  |
| `errorlog`   | 一个基于`ErrorLogHandler`的 Monolog 驱动程序。                           |
| `monolog`    | Monolog 工厂驱动程序可以使用任何受支持的 Monolog 处理函数。 |
| `single`     | 基于单个文件或路径的记录器通道（`StreamHandler`）。        |
| `slack`      | 一个基于`SlackWebhookHandler`的 Monolog 驱动程序。                        |
| `stack`      | 便于创建“多通道”通道的包装器。           |
| `syslog`     | 一个基于`SyslogHandler`的 Monolog 驱动程序。                              |

</div>

> [!NOTE]
> 查看[高级渠道定制](#monolog-channel-customization)上的文档以了解有关`monolog`和`custom`驱动程序的更多信息。

<a name="configuring-the-channel-name"></a>
#### 配置通道名称

默认情况下，Monolog 会实例化一个与当前环境匹配的“通道名称”，例如`production`或`local`。要更改此值，您可以在频道配置中添加`name`选项：

```php
'stack' => [
    'driver' => 'stack',
    'name' => 'channel-name',
    'channels' => ['single', 'slack'],
],
```

<a name="channel-prerequisites"></a>
### 渠道先决条件

<a name="configuring-the-single-daily-and-monthly-channels"></a>
#### 配置单次、每日和每月频道

`single`、`daily`、`monthly`通道有`bubble`、`permission`、`locking`三个可选配置选项。

<div class="overflow-auto">

| 名称         | 描述                                                                   | 默认 |
| ------------ | ----------------------------------------------------------------------------- | ------- |
| `bubble`     | 指示消息在处理后是否应冒泡到其他通道。 | `true`  |
| `locking`    | 在写入日志文件之前尝试锁定该日志文件。                            | `false` |
| `permission` | 日志文件的权限。                                                   | `0644`  |

</div>

另外，`daily`和`monthly`通道的保留策略可以通过`max_files`配置选项进行配置。 `LOG_DAILY_DAYS`环境变量也可用于配置`daily`通道的保留。

<a name="configuring-the-papertrail-channel"></a>
#### 配置 Papertrail 通道

`papertrail`通道需要`host`和`port`配置选项。这些可以通过`PAPERTRAIL_URL`和`PAPERTRAIL_PORT`环境变量来定义。您可以从[纸迹](https://help.papertrailapp.com/kb/configuration/configuring-centralized-logging-from-php-apps/#send-events-from-php-app)获取这些值。

<a name="configuring-the-slack-channel"></a>
#### 配置 Slack 通道

`slack`通道需要`url`配置选项。该值可以通过`LOG_SLACK_WEBHOOK_URL`环境变量定义。此 URL 应与您为 Slack 团队配置的[传入网络钩子](https://slack.com/apps/A0F7XDUAZ-incoming-webhooks)的 URL 匹配。

默认情况下，Slack只会接收`critical`级及以上级别的日志；但是，您可以使用`LOG_LEVEL`环境变量或通过修改 Slack 日志通道配置数组中的`level`配置选项来调整此设置。

<a name="logging-deprecation-warnings"></a>
### 记录弃用警告

PHP、Laravel和其他库经常通知用户它们的某些功能已被弃用，并将在未来版本中删除。如果您想记录这些弃用警告，您可以使用`LOG_DEPRECATIONS_CHANNEL`环境变量或在应用程序的`config/logging.php`配置文件中指定您首选的`deprecations`日志通道：

```php
'deprecations' => [
    'channel' => env('LOG_DEPRECATIONS_CHANNEL', 'null'),
    'trace' => env('LOG_DEPRECATIONS_TRACE', false),
],

'channels' => [
    // ...
]
```

或者，您可以定义一个名为`deprecations`的日志通道。如果存在具有此名称的日志通道，它将始终用于记录弃用：

```php
'channels' => [
    'deprecations' => [
        'driver' => 'single',
        'path' => storage_path('logs/php-deprecation-warnings.log'),
    ],
],
```

<a name="building-log-stacks"></a>
## 构建日志堆栈

如前所述，为了方便起见，`stack`驱动程序允许您将多个通道组合成一个日志通道。为了说明如何使用日志堆栈，让我们看一下您可能在生产应用程序中看到的示例配置：

```php
'channels' => [
    'stack' => [
        'driver' => 'stack',
        'channels' => ['syslog', 'slack'], // [tl! add]
        'ignore_exceptions' => false,
    ],

    'syslog' => [
        'driver' => 'syslog',
        'level' => env('LOG_LEVEL', 'debug'),
        'facility' => env('LOG_SYSLOG_FACILITY', LOG_USER),
        'replace_placeholders' => true,
    ],

    'slack' => [
        'driver' => 'slack',
        'url' => env('LOG_SLACK_WEBHOOK_URL'),
        'username' => env('LOG_SLACK_USERNAME', 'Laravel Log'),
        'emoji' => env('LOG_SLACK_EMOJI', ':boom:'),
        'level' => env('LOG_LEVEL', 'critical'),
        'replace_placeholders' => true,
    ],
],
```

让我们来剖析一下这个配置。首先，请注意我们的`stack`通道通过其`channels`选项聚合了另外两个通道：`syslog`和`slack`。因此，在记录消息时，这两个通道都有机会记录消息。然而，正如我们将在下面看到的，这些通道是否实际记录消息可能由消息的严重性/“级别”决定。

<a name="log-levels"></a>
#### 日志级别

请注意上例中`syslog`和`slack`通道配置中出现的`level`配置选项。此选项确定通道记录消息必须达到的最低“级别”。 Monolog 为Laravel的日志服务提供支持，提供[RFC 5424 规范](https://tools.ietf.org/html/rfc5424)中定义的所有日志级别。按照严重性降序排列，这些日志级别为：**紧急**、**警报**、**严重**、**错误**、**警告**、**通知**、**信息**和**调试**。

所以，假设我们使用`debug`方法记录一条消息：

```php
Log::debug('An informational message.');
```

根据我们的配置，`syslog`通道会将消息写入系统日志；但是，由于错误消息不是`critical`或以上，因此不会发送到 Slack。但是，如果我们记录`emergency`消息，它将被发送到系统日志和 Slack，因为`emergency`级别高于两个通道的最低级别阈值：

```php
Log::emergency('The system is down!');
```

<a name="writing-log-messages"></a>
## 写入日志消息

您可以使用`Log` [门面](/docs/{{version}}/facades)将信息写入日志。如前所述，记录器提供了[RFC 5424 规范](https://tools.ietf.org/html/rfc5424)中定义的八种日志记录级别：**紧急**、**警报**、**严重**、**错误**、**警告**、**通知**、**信息**和**调试**：

```php
use Illuminate\Support\Facades\Log;

Log::emergency($message);
Log::alert($message);
Log::critical($message);
Log::error($message);
Log::warning($message);
Log::notice($message);
Log::info($message);
Log::debug($message);
```

您可以调用这些方法中的任何一个来记录相应级别的消息。默认情况下，消息将写入您的`logging`配置文件配置的默认日志通道：

```php
<?php

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Support\Facades\Log;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show the profile for the given user.
     */
    public function show(string $id): View
    {
        Log::info('Showing the user profile for user: {id}', ['id' => $id]);

        return view('user.profile', [
            'user' => User::findOrFail($id)
        ]);
    }
}
```

<a name="contextual-information"></a>
### 上下文信息

上下文数据的数组可以被传递到日志方法。此上下文数据将被格式化并与日志消息一起显示：

```php
use Illuminate\Support\Facades\Log;

Log::info('User {id} failed to login.', ['id' => $user->id]);
```

有时，您可能希望指定一些应包含在特定通道中的所有后续日志条目中的上下文信息。例如，您可能希望记录与应用程序的每个传入请求关联的请求 ID。为此，您可以调用`Log`门面的`withContext`方法：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;
use Symfony\Component\HttpFoundation\Response;

class AssignRequestId
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $requestId = (string) Str::uuid();

        Log::withContext([
            'request-id' => $requestId
        ]);

        $response = $next($request);

        $response->headers->set('Request-Id', $requestId);

        return $response;
    }
}
```

如果您想跨_所有_日志记录通道共享上下文信息，您可以调用`Log::shareContext()`方法。此方法将为所有创建的通道以及随后创建的任何通道提供上下文信息：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;
use Symfony\Component\HttpFoundation\Response;

class AssignRequestId
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $requestId = (string) Str::uuid();

        Log::shareContext([
            'request-id' => $requestId
        ]);

        // ...
    }
}
```

> [!NOTE]
> 如果您需要在处理队列任务时共享日志上下文，您可以使用[任务中间件](/docs/{{version}}/queues#job-middleware)。

<a name="writing-to-specific-channels"></a>
### 写入特定通道

有时您可能希望将消息记录到应用程序默认通道以外的通道。您可以使用`Log`门面上的`channel`方法来检索并记录到配置文件中定义的任何通道：

```php
use Illuminate\Support\Facades\Log;

Log::channel('slack')->info('Something happened!');
```

如果你想创建一个由多个通道组成的按需日志堆栈，你可以使用`stack`方法：

```php
Log::stack(['single', 'slack'])->info('Something happened!');
```

<a name="on-demand-channels"></a>
#### 点播频道

还可以通过在运行时提供配置来创建点播频道，而无需该配置出现在应用程序的`logging`配置文件中。为此，您可以将配置数组传递给`Log`门面的`build`方法：

```php
use Illuminate\Support\Facades\Log;

Log::build([
  'driver' => 'single',
  'path' => storage_path('logs/custom.log'),
])->info('Something happened!');
```

您可能还希望在按需日志记录堆栈中包含一个按需通道。这可以通过将您的点播频道实例包含在传递给`stack`方法的数组中来实现：

```php
use Illuminate\Support\Facades\Log;

$channel = Log::build([
  'driver' => 'single',
  'path' => storage_path('logs/custom.log'),
]);

Log::stack(['slack', $channel])->info('Something happened!');
```

<a name="monolog-channel-customization"></a>
## Monolog频道定制

<a name="customizing-monolog-for-channels"></a>
### 为频道定制独白

有时您可能需要完全控制如何为现有通道配置 Monolog。例如，您可能想为Laravel的内置`single`通道配置自定义Monolog`FormatterInterface`实现。

首先，在通道配置上定义一个`tap`数组。 `tap`数组应该包含一个类列表，这些类应该有机会在创建 Monolog 实例后对其进行自定义（或“利用”）。这些类没有放置的常规位置，因此您可以在应用程序中自由创建一个目录来包含这些类：

```php
'single' => [
    'driver' => 'single',
    'tap' => [App\Logging\CustomizeFormatter::class],
    'path' => storage_path('logs/laravel.log'),
    'level' => env('LOG_LEVEL', 'debug'),
    'replace_placeholders' => true,
],
```

一旦您在频道上配置了`tap`选项，您就可以定义自定义 Monolog 实例的类了。这个类只需要一个方法：`__invoke`，它接收一个`Illuminate\Log\Logger`实例。 `Illuminate\Log\Logger`实例代理所有方法调用到底层Monolog实例：

```php
<?php

namespace App\Logging;

use Illuminate\Log\Logger;
use Monolog\Formatter\LineFormatter;

class CustomizeFormatter
{
    /**
     * Customize the given logger instance.
     */
    public function __invoke(Logger $logger): void
    {
        foreach ($logger->getHandlers() as $handler) {
            $handler->setFormatter(new LineFormatter(
                '[%datetime%] %channel%.%level_name%: %message% %context% %extra%'
            ));
        }
    }
}
```

> [!NOTE]
> 所有的“tap”类都由[服务容器](/docs/{{version}}/container)解析，因此它们所需的任何构造函数依赖项都会自动注入。

<a name="creating-monolog-handler-channels"></a>
### 创建 Monolog 处理函数通道

Monolog有多种[可用的处理函数](https://github.com/Seldaek/monolog/tree/main/src/Monolog/Handler)和Laravel，不包括每一种内置通道。在某些情况下，您可能希望创建一个自定义通道，它只是一个特定 Monolog 处理函数的实例，而没有相应的Laravel日志驱动程序。这些通道可以使用`monolog`驱动程序轻松创建。

当使用`monolog`驱动程序时，`handler`配置选项用于指定将实例化哪个处理函数。或者，可以使用`handler_with`配置选项指定处理函数所需的任何构造函数参数：

```php
'logentries' => [
    'driver'  => 'monolog',
    'handler' => Monolog\Handler\SyslogUdpHandler::class,
    'handler_with' => [
        'host' => 'my.logentries.internal.datahubhost.company.com',
        'port' => '10000',
    ],
],
```

<a name="monolog-formatters"></a>
#### 独白格式化程序

当使用`monolog`驱动程序时，Monolog`LineFormatter`将被用作默认格式化程序。但是，您可以使用`formatter`和`formatter_with`配置选项自定义传递给处理函数的格式化程序类型：

```php
'browser' => [
    'driver' => 'monolog',
    'handler' => Monolog\Handler\BrowserConsoleHandler::class,
    'formatter' => Monolog\Formatter\HtmlFormatter::class,
    'formatter_with' => [
        'dateFormat' => 'Y-m-d',
    ],
],
```

如果您使用的 Monolog 处理函数能够提供自己的格式化程序，您可以将`formatter`配置选项的值设置为`default`：

```php
'newrelic' => [
    'driver' => 'monolog',
    'handler' => Monolog\Handler\NewRelicHandler::class,
    'formatter' => 'default',
],
```

<a name="monolog-processors"></a>
#### 单声道处理器

Monolog 还可以在记录消息之前对其进行处理。您可以创建自己的处理器或使用[Monolog 提供的现有处理器](https://github.com/Seldaek/monolog/tree/main/src/Monolog/Processor)。

如果您想为`monolog`驱动程序自定义处理器，请在通道配置中添加`processors`配置值：

```php
'memory' => [
    'driver' => 'monolog',
    'handler' => Monolog\Handler\StreamHandler::class,
    'handler_with' => [
        'stream' => 'php://stderr',
    ],
    'processors' => [
        // Simple syntax...
        Monolog\Processor\MemoryUsageProcessor::class,

        // With options...
        [
            'processor' => Monolog\Processor\PsrLogMessageProcessor::class,
            'with' => ['removeUsedContextFields' => true],
        ],
    ],
],
```

<a name="creating-custom-channels-via-factories"></a>
### 通过工厂创建自定义渠道

如果您想定义一个完全自定义的通道，在其中您可以完全控制 Monolog 的实例化和配置，您可以在`config/logging.php`配置文件中指定`custom`驱动程序类型。你的配置应该包含一个`via`选项，其中包含将被调用以创建 Monolog 实例的工厂类的名称：

```php
'channels' => [
    'example-custom-channel' => [
        'driver' => 'custom',
        'via' => App\Logging\CreateCustomLogger::class,
    ],
],
```

配置`custom`驱动程序通道后，您就可以定义将创建 Monolog 实例的类。这个类只需要一个`__invoke`方法，该方法应该返回 Monolog 记录器实例。该方法将接收通道配置数组作为其唯一参数：

```php
<?php

namespace App\Logging;

use Monolog\Logger;

class CreateCustomLogger
{
    /**
     * Create a custom Monolog instance.
     */
    public function __invoke(array $config): Logger
    {
        return new Logger(/* ... */);
    }
}
```

<a name="tailing-log-messages-using-pail"></a>
## 使用 Pail 跟踪日志消息

通常，您可能需要实时跟踪应用程序的日志。例如，在调试问题或监视应用程序日志中是否存在特定类型的错误时。

Laravel Pail 是一个软件包，可让您直接从命令行轻松深入Laravel 应用程序的日志文件。与标准的`tail`命令不同，Pail 设计为可与任何日志驱动程序一起使用，包括[Laravel 守夜人](https://nightwatch.laravel.com)、Sentry 或 Flare。此外，Pail 还提供了一组有用的过滤器来帮助您快速找到所需的内容。

<img src="https://laravel.com/img/docs/pail-example.png">

<a name="pail-installation"></a>
### 安装

> [!WARNING]
> Laravel桶需要[PCNTL](https://www.php.net/manual/en/book.pcntl.php) PHP延长线。

首先，使用Composer包管理器将 Pail 安装到您的项目中：

```shell
composer require --dev laravel/pail
```

<a name="pail-usage"></a>
### 用途

要启动跟踪日志，请运行`pail`命令：

```shell
php artisan pail
```

要增加输出的详细程度并避免截断（…），请使用`-v`选项：

```shell
php artisan pail -v
```

为了获得最大的详细程度并显示异常堆栈跟踪，请使用`-vv`选项：

```shell
php artisan pail -vv
```

要停止拖尾日志，请随时按`Ctrl+C`。

<a name="pail-filtering-logs"></a>
### 过滤日志

<a name="pail-filtering-logs-filter-option"></a>
#### `--filter`

您可以使用`--filter`选项按类型、文件、消息和堆栈跟踪内容过滤日志：

```shell
php artisan pail --filter="QueryException"
```

<a name="pail-filtering-logs-message-option"></a>
#### `--message`

要仅按消息过滤日志，您可以使用`--message`选项：

```shell
php artisan pail --message="User created"
```

<a name="pail-filtering-logs-level-option"></a>
#### `--level`

`--level`选项可用于按[日志级别](#log-levels)过滤日志：

```shell
php artisan pail --level=error
```

<a name="pail-filtering-logs-user-option"></a>
#### `--user`

要仅显示给定用户经过身份验证时写入的日志，您可以将用户的 ID 提供给`--user`选项：

```shell
php artisan pail --user=1
```
