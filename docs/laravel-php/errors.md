# 错误处理

- [简介](#introduction)
- [配置](#configuration)
- [处理异常](#handling-exceptions)
    - [报告异常情况](#reporting-exceptions)
    - [异常日志级别](#exception-log-levels)
    - [按类型忽略异常](#ignoring-exceptions-by-type)
    - [渲染异常](#rendering-exceptions)
    - [可报告和可渲染的异常](#renderable-exceptions)
- [限制报告的异常](#throttling-reported-exceptions)
- [HTTP 异常](#http-exceptions)
    - [自定义 HTTP 错误页面](#custom-http-error-pages)

<a name="introduction"></a>
## 简介

当您启动一个新的Laravel项目时，错误和异常处理已经为您配置好了；但是，在任何时候，您都可以使用应用程序的`bootstrap/app.php`中的`withExceptions`方法来管理应用程序如何报告和呈现异常。

提供给`withExceptions`闭包的`$exceptions`对象是`Illuminate\Foundation\Configuration\Exceptions`的一个实例，负责管理应用程序中的异常处理。我们将在本文档中更深入地研究这个对象。

<a name="configuration"></a>
## 配置

`config/app.php`配置文件中的`debug`选项决定了实际向用户显示多少有关错误的信息。默认情况下，此选项设置为尊重存储在`.env`文件中的`APP_DEBUG`环境变量的值。

本地开发时，应将`APP_DEBUG`环境变量设置为`true`。

> [!WARNING]
> 在您的生产环境中，`APP_DEBUG`的值应始终为`false`。如果在生产中将该值设置为`true`，您可能会面临向应用程序的最终用户暴露敏感配置值的风险。

<a name="handling-exceptions"></a>
## 处理异常

<a name="reporting-exceptions"></a>
### 报告异常情况

在Laravel中，异常报告用于记录异常或将其发送到外部服务，如[Laravel 守夜人](https://nightwatch.laravel.com)、[Sentry](https://github.com/getsentry/sentry-laravel)或[耀斑](https://flareapp.io)。默认情况下，将根据您的[记录](/docs/{{version}}/logging)配置记录异常情况。但是，您可以随意记录异常情况。

如果您需要以不同的方式报告不同类型的异常，您可以在应用程序的`bootstrap/app.php`中使用`report`异常方法来注册一个闭包，当需要报告给定类型的异常时，应执行该闭包。 Laravel将通过检查闭包的类型提示来确定闭包报告的异常类型：

```php
use App\Exceptions\InvalidOrderException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->report(function (InvalidOrderException $e) {
        // ...
    });
})
```

当您使用`report`方法注册自定义异常报告回调时，Laravel仍然会使用应用程序的默认日志记录配置来记录异常。如果您希望停止将异常传播到默认日志堆栈，您可以在定义报告回调时使用`stop`方法或从回调中返回`false`：

```php
use App\Exceptions\InvalidOrderException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->report(function (InvalidOrderException $e) {
        // ...
    })->stop();

    $exceptions->report(function (InvalidOrderException $e) {
        return false;
    });
})
```

> [!NOTE]
> 要自定义给定异常的异常报告，您还可以使用[可报告的例外情况](/docs/{{version}}/errors#renderable-exceptions)。

<a name="global-log-context"></a>
#### 全局日志上下文

如果可用，Laravel会自动将当前用户的 ID 作为上下文数据添加到每个异常的日志消息中。您可以使用应用程序的`bootstrap/app.php`文件中的`context`异常方法来定义您自己的全局上下文数据。此信息将包含在您的应用程序编写的每个异常日志消息中：

```php
->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->context(fn () => [
        'foo' => 'bar',
    ]);
})
```

<a name="exception-log-context"></a>
#### 异常日志上下文

虽然向每条日志消息添加上下文可能很有用，但有时特定的异常可能具有您希望包含在日志中的唯一上下文。通过在应用程序的异常之一上定义`context`方法，您可以指定与该异常相关的任何数据，这些数据应添加到异常的日志条目中：

```php
<?php

namespace App\Exceptions;

use Exception;

class InvalidOrderException extends Exception
{
    // ...

    /**
     * Get the exception's context information.
     *
     * @return array<string, mixed>
     */
    public function context(): array
    {
        return ['order_id' => $this->orderId];
    }
}
```

<a name="the-report-helper"></a>
#### `report`帮手

有时您可能需要报告异常但继续处理当前请求。 `report`辅助函数可以让你快速报告异常，而无需向用户渲染错误页面：

```php
public function isValid(string $value): bool
{
    try {
        // Validate the value...
    } catch (Throwable $e) {
        report($e);

        return false;
    }
}
```

<a name="deduplicating-reported-exceptions"></a>
#### 删除重复报告的异常

如果您在整个应用程序中使用`report`功能，您有时可能会多次报告相同的异常，从而在日志中创建重复的条目。

如果您想确保单个异常实例只报告一次，您可以在应用程序的`bootstrap/app.php`文件中调用`dontReportDuplicates`异常方法：

```php
->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->dontReportDuplicates();
})
```

现在，当使用同一个异常实例调用`report`帮助程序时，只会报告第一个调用：

```php
$original = new RuntimeException('Whoops!');

report($original); // reported

try {
    throw $original;
} catch (Throwable $caught) {
    report($caught); // ignored
}

report($original); // ignored
report($caught); // ignored
```

<a name="exception-log-levels"></a>
### 异常日志级别

当消息写入应用程序的[日志](/docs/{{version}}/logging)时，消息将写入指定的[日志级别](/docs/{{version}}/logging#log-levels)，这表明所记录消息的严重性或重要性。

如上所述，即使您使用`report`方法注册自定义异常报告回调，Laravel仍然会使用应用程序的默认日志记录配置来记录异常；但是，由于日志级别有时会影响记录消息的通道，因此您可能希望配置记录某些异常的日志级别。

为此，您可以在应用程序的`bootstrap/app.php`文件中使用`level`异常方法。此方法接收异常类型作为其第一个参数，接收日志级别作为其第二个参数：

```php
use PDOException;
use Psr\Log\LogLevel;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->level(PDOException::class, LogLevel::CRITICAL);
})
```

<a name="ignoring-exceptions-by-type"></a>
### 按类型忽略异常

在构建应用程序时，可能会出现一些您不想报告的异常类型。要忽略这些异常，您可以在应用程序的`bootstrap/app.php`文件中使用`dontReport`异常方法。提供给该方法的任何类都不会被报告；但是，它们可能仍然具有自定义渲染逻辑：

```php
use App\Exceptions\InvalidOrderException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->dontReport([
        InvalidOrderException::class,
    ]);
})
```

或者，您也可以简单地用`Illuminate\Contracts\Debug\ShouldntReport`接口“标记”一个异常类。当异常被标记为该接口时，Laravel的异常处理函数将永远不会报告该异常：

```php
<?php

namespace App\Exceptions;

use Exception;
use Illuminate\Contracts\Debug\ShouldntReport;

class PodcastProcessingException extends Exception implements ShouldntReport
{
    //
}
```

如果您需要更多地控制何时忽略特定类型的异常，您可以为`dontReportWhen`方法提供一个闭包：

```php
use App\Exceptions\InvalidOrderException;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->dontReportWhen(function (Throwable $e) {
        return $e instanceof PodcastProcessingException &&
               $e->reason() === 'Subscription expired';
    });
})
```

在内部，Laravel已经为您忽略了某些类型的错误，例如由 404 HTTP 错误导致的异常、由源不匹配生成的 403 HTTP 响应或由无效的CSRF令牌生成的 419 HTTP 响应。如果您想指示Laravel停止忽略给定类型的异常，您可以在应用程序的`bootstrap/app.php`文件中使用`stopIgnoring`异常方法：

```php
use Symfony\Component\HttpKernel\Exception\HttpException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->stopIgnoring(HttpException::class);
})
```

<a name="rendering-exceptions"></a>
### 渲染异常

默认情况下，Laravel异常处理函数将为您将异常转换为 HTTP 响应。但是，您可以自由地为给定类型的异常注册自定义渲染闭包。您可以通过使用应用程序的`bootstrap/app.php`文件中的`render`异常方法来完成此操作。

传递给`render`方法的闭包应该返回`Illuminate\Http\Response`的实例，该实例可以通过`response`帮助器生成。 Laravel将通过检查闭包的类型提示来确定闭包呈现的异常类型：

```php
use App\Exceptions\InvalidOrderException;
use Illuminate\Http\Request;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->render(function (InvalidOrderException $e, Request $request) {
        return response()->view('errors.invalid-order', status: 500);
    });
})
```

您还可以使用`render`方法来覆盖内置Laravel或Symfony异常（例如`NotFoundHttpException`）的渲染行为。如果给予`render`方法的闭包没有返回值，则将使用Laravel的默认异常渲染：

```php
use Illuminate\Http\Request;
use Symfony\Component\HttpKernel\Exception\NotFoundHttpException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->render(function (NotFoundHttpException $e, Request $request) {
        if ($request->is('api/*')) {
            return response()->json([
                'message' => 'Record not found.'
            ], 404);
        }
    });
})
```

<a name="rendering-exceptions-as-json"></a>
#### 将异常呈现为 JSON

渲染异常时，Laravel会根据请求的`Accept`标头自动确定异常应该渲染为 HTML 还是 JSON 响应。如果您想自定义Laravel如何确定是否渲染 HTML 或 JSON 异常响应，您可以使用`shouldRenderJsonWhen`方法：

```php
use Illuminate\Http\Request;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->shouldRenderJsonWhen(function (Request $request, Throwable $e) {
        if ($request->is('admin/*')) {
            return true;
        }

        return $request->expectsJson();
    });
})
```

<a name="customizing-the-exception-response"></a>
#### 自定义异常响应

极少数情况下，您可能需要自定义由Laravel的异常处理函数呈现的整个 HTTP 响应。为此，您可以使用`respond`方法注册一个响应定制闭包：

```php
use Symfony\Component\HttpFoundation\Response;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->respond(function (Response $response) {
        if ($response->getStatusCode() === 419) {
            return back()->with([
                'message' => 'The page expired, please try again.',
            ]);
        }

        return $response;
    });
})
```

<a name="renderable-exceptions"></a>
### 可报告和可渲染的异常

您可以直接在应用程序的异常上定义`report`和`render`方法，而不是在应用程序的`bootstrap/app.php`文件中定义自定义报告和呈现行为。当这些方法存在时，框架将自动调用它们：

```php
<?php

namespace App\Exceptions;

use Exception;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

class InvalidOrderException extends Exception
{
    /**
     * Report the exception.
     */
    public function report(): void
    {
        // ...
    }

    /**
     * Render the exception as an HTTP response.
     */
    public function render(Request $request): Response
    {
        return response(/* ... */);
    }
}
```

如果你的异常扩展了一个已经可渲染的异常，例如内置的Laravel或Symfony异常，你可以从异常的`render`方法返回`false`来渲染异常的默认HTTP响应：

```php
/**
 * Render the exception as an HTTP response.
 */
public function render(Request $request): Response|bool
{
    if (/** Determine if the exception needs custom rendering */) {

        return response(/* ... */);
    }

    return false;
}
```

如果您的异常包含仅在满足某些条件时才需要的自定义报告逻辑，您可能需要指示Laravel有时使用默认的异常处理配置来报告异常。为此，您可以从异常的`report`方法返回`false`：

```php
/**
 * Report the exception.
 */
public function report(): bool
{
    if (/** Determine if the exception needs custom reporting */) {

        // ...

        return true;
    }

    return false;
}
```

> [!NOTE]
> 您可以键入提示`report`方法所需的任何依赖项，它们将由Laravel的[服务容器](/docs/{{version}}/container)自动注入到方法中。

<a name="throttling-reported-exceptions"></a>
### 限制报告的异常

如果您的应用程序报告大量异常，您可能需要限制实际记录或发送到应用程序的外部错误跟踪服务的异常数量。

要对异常进行随机采样，您可以在应用程序的`bootstrap/app.php`文件中使用`throttle`异常方法。 `throttle`方法接收一个应该返回`Lottery`实例的闭包：

```php
use Illuminate\Support\Lottery;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->throttle(function (Throwable $e) {
        return Lottery::odds(1, 1000);
    });
})
```

还可以根据异常类型进行有条件采样。如果您只想对特定异常类的实例进行采样，则可以仅为该类返回`Lottery`实例：

```php
use App\Exceptions\ApiMonitoringException;
use Illuminate\Support\Lottery;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->throttle(function (Throwable $e) {
        if ($e instanceof ApiMonitoringException) {
            return Lottery::odds(1, 1000);
        }
    });
})
```

您还可以通过返回`Limit`实例而不是`Lottery`来对记录或发送到外部错误跟踪服务的异常进行速率限制。如果您想防止突然爆发的异常淹没您的日志，例如，当您的应用程序使用的第三方服务关闭时，这非常有用：

```php
use Illuminate\Broadcasting\BroadcastException;
use Illuminate\Cache\RateLimiting\Limit;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->throttle(function (Throwable $e) {
        if ($e instanceof BroadcastException) {
            return Limit::perMinute(300);
        }
    });
})
```

默认情况下，限制将使用异常的类作为速率限制键。您可以通过使用`Limit`上的`by`方法指定您自己的密钥来自定义此：

```php
use Illuminate\Broadcasting\BroadcastException;
use Illuminate\Cache\RateLimiting\Limit;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->throttle(function (Throwable $e) {
        if ($e instanceof BroadcastException) {
            return Limit::perMinute(300)->by($e->getMessage());
        }
    });
})
```

当然，对于不同的异常，您可以返回`Lottery`和`Limit`实例的混合：

```php
use App\Exceptions\ApiMonitoringException;
use Illuminate\Broadcasting\BroadcastException;
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Support\Lottery;
use Throwable;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->throttle(function (Throwable $e) {
        return match (true) {
            $e instanceof BroadcastException => Limit::perMinute(300),
            $e instanceof ApiMonitoringException => Lottery::odds(1, 1000),
            default => Limit::none(),
        };
    });
})
```

<a name="http-exceptions"></a>
## HTTP 异常

一些异常描述来自服务器的 HTTP 错误代码。例如，这可能是“找不到页面”错误 (404)、“未经授权的错误”(401)，甚至是开发人员生成的 500 错误。为了从应用程序中的任何位置生成这样的响应，您可以使用`abort`助手：

```php
abort(404);
```

<a name="custom-http-error-pages"></a>
### 自定义 HTTP 错误页面

Laravel可以轻松显示各种HTTP状态代码的自定义错误页面。例如，要自定义 404 HTTP 状态码的错误页面，请创建`resources/views/errors/404.blade.php`视图模板。对于应用程序生成的所有 404 错误，都会呈现此视图。该目录中的视图的命名应与它们对应的 HTTP 状态代码相匹配。由`abort`函数引发的`Symfony\Component\HttpKernel\Exception\HttpException`实例将作为`$exception`变量传递给视图：

```blade
<h2>{{ $exception->getMessage() }}</h2>
```

您可以使用`vendor:publish` Artisan命令发布Laravel的默认错误页面模板。模板发布后，您可以根据自己的喜好对其进行自定义：

```shell
php artisan vendor:publish --tag=laravel-errors
```

<a name="fallback-http-error-pages"></a>
#### 后备 HTTP 错误页面

您还可以为给定的一系列 HTTP 状态代码定义“后备”错误页面。如果发生的特定 HTTP 状态代码没有对应的页面，则将呈现此页面。为此，请在应用程序的`resources/views/errors`目录中定义`4xx.blade.php`模板和`5xx.blade.php`模板。

定义后备错误页面时，后备页面不会影响`401`、`402`、`403`、`404`、`419`、`429`、`500`和`503`错误响应，因为Laravel有针对这些状态代码的内部专用页面。要自定义为这些状态代码呈现的页面，您应该为每个状态代码单独定义一个自定义错误页面。
