# 中间件

- [简介](#introduction)
- [定义中间件](#defining-middleware)
- [注册中间件](#registering-middleware)
    - [全局中间件](#global-middleware)
    - [将中间件分配给路由](#assigning-middleware-to-routes)
    - [中间件组](#middleware-groups)
    - [中间件别名](#middleware-aliases)
    - [排序中间件](#sorting-middleware)
- [中间件参数](#middleware-parameters)
- [可终止中间件](#terminable-middleware)

<a name="introduction"></a>
## 简介

中间件提供了一种方便的机制来检查和过滤进入应用程序的 HTTP 请求。例如，Laravel包含一个中间件，用于验证您的应用程序的用户是否经过身份验证。如果用户未经过身份验证，中间件会将用户重定向到应用程序的登录屏幕。但是，如果用户经过身份验证，中间件将允许请求进一步进入应用程序。

可以编写附加中间件来执行身份验证之外的各种任务。例如，日志记录中间件可能会记录所有传入应用程序的请求。 Laravel中包含了多种中间件，包括用于认证的中间件和CSRF保护的中间件；然而，所有用户定义的中间件通常都位于应用程序的`app/Http/Middleware`目录中。

<a name="defining-middleware"></a>
## 定义中间件

要创建新的中间件，使用`make:middleware` Artisan命令：

```shell
php artisan make:middleware EnsureTokenIsValid
```

该命令将在您的`app/Http/Middleware`目录中放置一个新的`EnsureTokenIsValid`类。在此中间件中，如果提供的`token`输入与指定值匹配，我们将仅允许访问该路由。否则，我们会将用户重定向回`/home`URI：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class EnsureTokenIsValid
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        if ($request->input('token') !== 'my-secret-token') {
            return redirect('/home');
        }

        return $next($request);
    }
}
```

可以看到，如果给定的`token`与我们的秘密令牌不匹配，中间件将返回一个HTTP重定向到客户端；否则，请求将进一步传递到应用程序中。要将请求更深入地传递到应用程序中（允许中间件“传递”），您应该使用`$request`调用`$next`回调。

最好将中间件设想为一系列“层”HTTP 请求在到达您的应用程序之前必须经过的部分。每一层都可以检查请求，甚至完全拒绝它。

> [!NOTE]
> 所有中间件都通过[服务容器](/docs/{{version}}/container)解析，因此您可以在中间件的构造函数中键入提示所需的任何依赖项。

<a name="middleware-and-responses"></a>
#### 中间件和响应

当然，中间件可以在将请求更深入地传递到应用程序之前或之后执行任务。例如，以下中间件将在应用程序处理请求之前执行某些任务：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class BeforeMiddleware
{
    public function handle(Request $request, Closure $next): Response
    {
        // Perform action

        return $next($request);
    }
}
```

但是，该中间件将在应用程序处理请求之后执行其任务：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class AfterMiddleware
{
    public function handle(Request $request, Closure $next): Response
    {
        $response = $next($request);

        // Perform action

        return $response;
    }
}
```

<a name="registering-middleware"></a>
## 注册中间件

<a name="global-middleware"></a>
### 全局中间件

如果您希望在应用程序的每个 HTTP 请求期间都运行一个中间件，您可以将其附加到应用程序的`bootstrap/app.php`文件中的全局中间件堆栈中：

```php
use App\Http\Middleware\EnsureTokenIsValid;

->withMiddleware(function (Middleware $middleware): void {
     $middleware->append(EnsureTokenIsValid::class);
})
```

提供给`withMiddleware`闭包的`$middleware`对象是`Illuminate\Foundation\Configuration\Middleware`的一个实例，负责管理分配给应用程序路由的中间件。 `append`方法将中间件添加到全局中间件列表的末尾。如果你想将一个中间件添加到列表的开头，你应该使用`prepend`方法。

如果中间件需要运行在Laravel默认全局中间件堆栈中的特定点，可以使用`insertBefore`和`insertAfter`方法。这两种方法都接受堆栈中已有的中间件（您想要定位的中间件），然后是您想要插入的中间件：

```php
use App\Http\Middleware\SanitizeInput;
use App\Http\Middleware\StripCrossOriginReferer;
use Illuminate\Foundation\Http\Middleware\TrimStrings;
use Illuminate\Http\Middleware\TrustProxies;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->insertAfter(TrustProxies::class, StripCrossOriginReferer::class);

    $middleware->insertBefore(TrimStrings::class, SanitizeInput::class);
})
```

您还可以将中间件数组作为第二个参数传递给任一方法。

> [!WARNING]
> 如果您定位的中间件不是全局中间件堆栈的一部分，则不会插入任何内容。

<a name="manually-managing-laravels-default-global-middleware"></a>
#### 手动管理Laravel的默认全局中间件

如果您想手动管理Laravel的全局中间件堆栈，您可以将Laravel的默认全局中间件堆栈提供给`use`方法。然后，您可以根据需要调整默认的中间件堆栈：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->use([
        \Illuminate\Http\Middleware\ValidatePathEncoding::class,
        \Illuminate\Foundation\Http\Middleware\InvokeDeferredCallbacks::class,
        // \Illuminate\Http\Middleware\TrustHosts::class,
        \Illuminate\Http\Middleware\TrustProxies::class,
        \Illuminate\Http\Middleware\HandleCors::class,
        \Illuminate\Foundation\Http\Middleware\PreventRequestsDuringMaintenance::class,
        \Illuminate\Http\Middleware\ValidatePostSize::class,
        \Illuminate\Foundation\Http\Middleware\TrimStrings::class,
        \Illuminate\Foundation\Http\Middleware\ConvertEmptyStringsToNull::class,
    ]);
})
```

<a name="assigning-middleware-to-routes"></a>
### 将中间件分配给路由

如果你想将中间件分配给特定的路由，可以在定义路由时调用`middleware`方法：

```php
use App\Http\Middleware\EnsureTokenIsValid;

Route::get('/profile', function () {
    // ...
})->middleware(EnsureTokenIsValid::class);
```

您可以通过将中间件名称数组传递给`middleware`方法来为路由分配多个中间件：

```php
Route::get('/', function () {
    // ...
})->middleware([First::class, Second::class]);
```

<a name="excluding-middleware"></a>
#### 排除中间件

将中间件分配给一组路由时，您有时可能需要阻止中间件应用于组内的单个路由。您可以使用`withoutMiddleware`方法来完成此操作：

```php
use App\Http\Middleware\EnsureTokenIsValid;

Route::middleware([EnsureTokenIsValid::class])->group(function () {
    Route::get('/', function () {
        // ...
    });

    Route::get('/profile', function () {
        // ...
    })->withoutMiddleware([EnsureTokenIsValid::class]);
});
```

您还可以从整个[组](/docs/{{version}}/routing#route-groups)个路由定义中排除一组给定的中间件：

```php
use App\Http\Middleware\EnsureTokenIsValid;

Route::withoutMiddleware([EnsureTokenIsValid::class])->group(function () {
    Route::get('/profile', function () {
        // ...
    });
});
```

`withoutMiddleware`方法只能去除路由中间件，不适用于[全局中间件](#global-middleware)。

<a name="middleware-groups"></a>
### 中间件组

有时您可能希望将多个中间件分组在一个键下，以便更轻松地将它们分配给路由。您可以使用应用程序的`bootstrap/app.php`文件中的`appendToGroup`方法来完成此操作：

```php
use App\Http\Middleware\First;
use App\Http\Middleware\Second;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->appendToGroup('group-name', [
        First::class,
        Second::class,
    ]);

    $middleware->prependToGroup('group-name', [
        First::class,
        Second::class,
    ]);
})
```

中间件组可以使用与单个中间件相同的语法分配给路由和控制器操作：

```php
Route::get('/', function () {
    // ...
})->middleware('group-name');

Route::middleware(['group-name'])->group(function () {
    // ...
});
```

<a name="laravels-default-middleware-groups"></a>
#### Laravel的默认中间件组

Laravel包括预定义的`web`和`api`中间件组，其中包含您可能想要应用于 Web 和 API 路由的常见中间件。请记住，Laravel会自动将这些中间件组应用到相应的`routes/web.php`和`routes/api.php`文件中：

<div class="overflow-auto">

| `web`中间件组                                |
| --------------------------------------------------------- |
| `Illuminate\Cookie\Middleware\EncryptCookies`             |
| `Illuminate\Cookie\Middleware\AddQueuedCookiesToResponse` |
| `Illuminate\Session\Middleware\StartSession`              |
| `Illuminate\View\Middleware\ShareErrorsFromSession`       |
| `Illuminate\Foundation\Http\Middleware\PreventRequestForgery` |
| `Illuminate\Routing\Middleware\SubstituteBindings`        |

</div>

<div class="overflow-auto">

| `api`中间件组                         |
| -------------------------------------------------- |
| `Illuminate\Routing\Middleware\SubstituteBindings` |

</div>

如果您想将中间件附加或添加到这些组中，您可以在应用程序的`bootstrap/app.php`文件中使用`web`和`api`方法。 `web`和`api`方法是`appendToGroup`方法的便捷替代方法：

```php
use App\Http\Middleware\EnsureTokenIsValid;
use App\Http\Middleware\EnsureUserIsSubscribed;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->web(append: [
        EnsureUserIsSubscribed::class,
    ]);

    $middleware->api(prepend: [
        EnsureTokenIsValid::class,
    ]);
})
```

您甚至可以将Laravel的默认中间件组条目之一替换为您自己的自定义中间件：

```php
use App\Http\Middleware\StartCustomSession;
use Illuminate\Session\Middleware\StartSession;

$middleware->web(replace: [
    StartSession::class => StartCustomSession::class,
]);
```

或者，您可以完全删除中间件：

```php
$middleware->web(remove: [
    StartSession::class,
]);
```

如果你需要一个中间件运行在组内的特定位置，你可以使用`insertBeforeInGroup`和`insertAfterInGroup`方法：

```php
use App\Http\Middleware\EnsureUserIsSubscribed;
use Illuminate\Session\Middleware\StartSession;

$middleware->insertAfterInGroup('web', StartSession::class, EnsureUserIsSubscribed::class);
```

<a name="manually-managing-laravels-default-middleware-groups"></a>
#### 手动管理Laravel的默认中间件组

如果您想手动管理Laravel默认的`web`和`api`中间件组中的所有中间件，您可以完全重新定义组。下面的示例将使用默认中间件定义`web`和`api`中间件组，允许您根据需要自定义它们：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->group('web', [
        \Illuminate\Cookie\Middleware\EncryptCookies::class,
        \Illuminate\Cookie\Middleware\AddQueuedCookiesToResponse::class,
        \Illuminate\Session\Middleware\StartSession::class,
        \Illuminate\View\Middleware\ShareErrorsFromSession::class,
        \Illuminate\Foundation\Http\Middleware\PreventRequestForgery::class,
        \Illuminate\Routing\Middleware\SubstituteBindings::class,
        // \Illuminate\Session\Middleware\AuthenticateSession::class,
    ]);

    $middleware->group('api', [
        // \Laravel\Sanctum\Http\Middleware\EnsureFrontendRequestsAreStateful::class,
        // 'throttle:api',
        \Illuminate\Routing\Middleware\SubstituteBindings::class,
    ]);
})
```

> [!NOTE]
> 默认情况下，`bootstrap/app.php`文件会自动将`web`和`api`中间件组应用到您的应用程序对应的`routes/web.php`和`routes/api.php`文件中。

<a name="middleware-aliases"></a>
### 中间件别名

您可以在应用程序的`bootstrap/app.php`文件中为中间件指定别名。中间件别名允许您为给定的中间件类定义一个短别名，这对于具有长类名的中间件特别有用：

```php
use App\Http\Middleware\EnsureUserIsSubscribed;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->alias([
        'subscribed' => EnsureUserIsSubscribed::class
    ]);
})
```

一旦在应用程序的`bootstrap/app.php`文件中定义了中间件别名，您就可以在将中间件分配给路由时使用该别名：

```php
Route::get('/profile', function () {
    // ...
})->middleware('subscribed');
```

为了方便起见，Laravel的一些内置中间件默认是别名的。例如，`auth`中间件是`Illuminate\Auth\Middleware\Authenticate`中间件的别名。以下是默认中间件别名的列表：

<div class="overflow-auto">

| 别名              | 中间件                                                                                                    |
| ------------------ | ------------------------------------------------------------------------------------------------------------- |
| `auth`             | `Illuminate\Auth\Middleware\Authenticate`                                                                     |
| `auth.basic`       | `Illuminate\Auth\Middleware\AuthenticateWithBasicAuth`                                                        |
| `auth.session`     | `Illuminate\Session\Middleware\AuthenticateSession`                                                           |
| `cache.headers`    | `Illuminate\Http\Middleware\SetCacheHeaders`                                                                  |
| `can`              | `Illuminate\Auth\Middleware\Authorize`                                                                        |
| `guest`            | `Illuminate\Auth\Middleware\RedirectIfAuthenticated`                                                          |
| `password.confirm` | `Illuminate\Auth\Middleware\RequirePassword`                                                                  |
| `precognitive`     | `Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests`                                            |
| `signed`           | `Illuminate\Routing\Middleware\ValidateSignature`                                                             |
| `subscribed`       | `\Spark\Http\Middleware\VerifyBillableIsSubscribed`                                                           |
| `throttle`         | `Illuminate\Routing\Middleware\ThrottleRequests`或`Illuminate\Routing\Middleware\ThrottleRequestsWithRedis` |
| `verified`         | `Illuminate\Auth\Middleware\EnsureEmailIsVerified`                                                            |

</div>

<a name="sorting-middleware"></a>
### 排序中间件

极少数情况下，您可能需要中间件按特定顺序执行，但在将它们分配给路由时无法控制它们的顺序。在这些情况下，您可以使用应用程序的`bootstrap/app.php`文件中的`priority`方法指定中间件优先级：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->priority([
        \Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests::class,
        \Illuminate\Cookie\Middleware\EncryptCookies::class,
        \Illuminate\Cookie\Middleware\AddQueuedCookiesToResponse::class,
        \Illuminate\Session\Middleware\StartSession::class,
        \Illuminate\View\Middleware\ShareErrorsFromSession::class,
        \Illuminate\Foundation\Http\Middleware\PreventRequestForgery::class,
        \Laravel\Sanctum\Http\Middleware\EnsureFrontendRequestsAreStateful::class,
        \Illuminate\Routing\Middleware\ThrottleRequests::class,
        \Illuminate\Routing\Middleware\ThrottleRequestsWithRedis::class,
        \Illuminate\Routing\Middleware\SubstituteBindings::class,
        \Illuminate\Contracts\Auth\Middleware\AuthenticatesRequests::class,
        \Illuminate\Auth\Middleware\Authorize::class,
    ]);
})
```

如果您想将中间件添加到现有优先级列表中而不替换它，可以使用`prependToPriorityList`或`appendToPriorityList`方法。 `prependToPriorityList`方法将给定的中间件插入到另一个中间件之前，而`appendToPriorityList`方法将其插入到另一个中间件之后：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->prependToPriorityList(
        before: \Illuminate\Routing\Middleware\SubstituteBindings::class,
        prepend: \App\Http\Middleware\EnsureTokenIsValid::class,
    );

    $middleware->appendToPriorityList(
        after: \Illuminate\Routing\Middleware\SubstituteBindings::class,
        append: \App\Http\Middleware\EnsureUserIsSubscribed::class,
    );
})
```

`before`和`after`参数也可以是中间件类的数组。

<a name="middleware-parameters"></a>
## 中间件参数

中间件还可以接收附加参数。例如，如果您的应用程序需要在执行给定操作之前验证经过身份验证的用户是否具有给定的“角色”，您可以创建一个接收角色名称作为附加参数的`EnsureUserHasRole`中间件。

附加的中间件参数将传递给`$next`参数之后的中间件：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class EnsureUserHasRole
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next, string $role): Response
    {
        if (! $request->user()->hasRole($role)) {
            // Redirect...
        }

        return $next($request);
    }
}
```

定义路由时可以指定中间件参数，中间件名称和参数之间用`:`分隔：

```php
use App\Http\Middleware\EnsureUserHasRole;

Route::put('/post/{id}', function (string $id) {
    // ...
})->middleware(EnsureUserHasRole::class.':editor');
```

多个参数可以用逗号分隔：

```php
Route::put('/post/{id}', function (string $id) {
    // ...
})->middleware(EnsureUserHasRole::class.':editor,publisher');
```

<a name="terminable-middleware"></a>
## 可终止中间件

有时，中间件可能需要在 HTTP 响应发送到浏览器后执行一些工作。如果您在中间件上定义了`terminate`方法，并且您的Web服务器使用[快速CGI](https://www.php.net/manual/en/install.fpm.php)，则响应发送到浏览器后将自动调用`terminate`方法：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class TerminatingMiddleware
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        return $next($request);
    }

    /**
     * Handle tasks after the response has been sent to the browser.
     */
    public function terminate(Request $request, Response $response): void
    {
        // ...
    }
}
```

`terminate`方法应该同时接收请求和响应。一旦定义了可终止的中间件，您应该将其添加到应用程序的`bootstrap/app.php`文件中的路由或全局中间件列表中。

当调用中间件上的`terminate`方法时，Laravel将从[服务容器](/docs/{{version}}/container)中解析中间件的新实例。如果您想在调用`handle`和`terminate`方法时使用相同的中间件实例，请使用容器的`singleton`方法将中间件注册到容器中。通常这应该在`AppServiceProvider`的`register`方法中完成：

```php
use App\Http\Middleware\TerminatingMiddleware;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->app->singleton(TerminatingMiddleware::class);
}
```
