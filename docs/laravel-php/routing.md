# 路由

- [基本路由](#basic-routing)
    - [默认路由文件](#the-default-route-files)
    - [重定向路由](#redirect-routes)
    - [查看路由](#view-routes)
    - [列出您的路由](#listing-your-routes)
    - [路由定制](#routing-customization)
- [路由参数](#route-parameters)
    - [所需参数](#required-parameters)
    - [可选参数](#parameters-optional-parameters)
    - [正则表达式约束](#parameters-regular-expression-constraints)
- [命名路由](#named-routes)
- [路由组](#route-groups)
    - [中间件](#route-group-middleware)
    - [控制器](#route-group-controllers)
    - [子域路由](#route-group-subdomain-routing)
    - [路由前缀](#route-group-prefixes)
    - [路由名称前缀](#route-group-name-prefixes)
- [路由模型绑定](#route-model-binding)
    - [隐式绑定](#implicit-binding)
    - [隐式枚举绑定](#implicit-enum-binding)
    - [显式绑定](#explicit-binding)
- [后备路由](#fallback-routes)
- [限流](#rate-limiting)
    - [定义速率限制器](#defining-rate-limiters)
    - [将速率限制器附加到路由](#attaching-rate-limiters-to-routes)
- [模拟表单请求方法](#form-method-spoofing)
- [访问当前路由](#accessing-the-current-route)
- [跨域资源共享（CORS）](#cors)
- [路由缓存](#route-caching)

<a name="basic-routing"></a>
## 基本路由

最基本的Laravel路由接受 URI 和闭包，提供了一种非常简单且富有表现力的定义路由和行为的方法，无需复杂的路由配置文件：

```php
use Illuminate\Support\Facades\Route;

Route::get('/greeting', function () {
    return 'Hello World';
});
```

<a name="the-default-route-files"></a>
### 默认路由文件

所有Laravel条路由均在您的路由文件中定义，该文件位于`routes`目录中。这些文件由Laravel使用应用程序的`bootstrap/app.php`文件中指定的配置自动加载。 `routes/web.php`文件定义了您的网络界面的路由。这些路由被分配了`web` [中间件组](/docs/{{version}}/middleware#laravels-default-middleware-groups)，提供会话状态和CSRF保护等功能。

对于大多数应用程序，您将首先在`routes/web.php`文件中定义路由。在浏览器中输入定义的路由的 URL 即可访问`routes/web.php`中定义的路由。例如，您可以通过浏览器导航至`http://example.com/user`访问以下路径：

```php
use App\Http\Controllers\UserController;

Route::get('/user', [UserController::class, 'index']);
```

<a name="api-routes"></a>
#### API 路由

如果您的应用程序还将提供无状态API，您可以使用`install:api` Artisan命令启用API路由：

```shell
php artisan install:api
```

`install:api`命令安装[Laravel Sanctum](/docs/{{version}}/sanctum)，它提供了一个强大而简单的 API 令牌身份验证防护，可用于对第三方 API 消费者、SPA 或移动应用程序进行身份验证。另外，`install:api`命令创建`routes/api.php`文件：

```php
Route::get('/user', function (Request $request) {
    return $request->user();
})->middleware('auth:sanctum');
```

当然，您可以在应该公开访问的路由上省略`auth:sanctum`中间件。

`routes/api.php`中的路由是无状态的，分配给`api` [中间件组](/docs/{{version}}/middleware#laravels-default-middleware-groups)。此外，`/api`URI 前缀会自动应用于这些路由，因此您无需手动将其应用于文件中的每个路由。您可以通过修改应用程序的`bootstrap/app.php`文件来更改前缀：

```php
->withRouting(
    api: __DIR__.'/../routes/api.php',
    apiPrefix: 'api/admin',
    // ...
)
```

<a name="available-router-methods"></a>
#### 可用的路由方法

路由器允许您注册响应任何 HTTP 动词的路由：

```php
Route::get($uri, $callback);
Route::post($uri, $callback);
Route::put($uri, $callback);
Route::patch($uri, $callback);
Route::delete($uri, $callback);
Route::options($uri, $callback);
Route::query($uri, $callback);
```

`query`方法注册一个响应`QUERY`HTTP动词的路由，允许客户端发送查询的请求主体。 `web`中间件组中的`QUERY`条路由以[CSRF保护](/docs/{{version}}/csrf)为准。

有时您可能需要注册一个响应多个 HTTP 动词的路由。您可以使用`match`方法进行操作。或者，您甚至可以使用`any`方法注册一个响应所有HTTP动词（包括`QUERY`）的路由：

```php
Route::match(['get', 'post'], '/', function () {
    // ...
});

Route::any('/', function () {
    // ...
});
```

> [!NOTE]
> 定义共享同一 URI 的多个路由时，使用`get`、`post`、`put`、`patch`、`delete`、`options`、`query`方法的路由应先定义使用`any`、`match`、`redirect`方法的路由。这可确保传入请求与正确的路由匹配。

<a name="dependency-injection"></a>
#### 依赖注入

您可以在路由的回调签名中键入提示路由所需的任何依赖项。声明的依赖会自动解析并由Laravel [服务容器](/docs/{{version}}/container)注入到回调中。例如，您可以键入提示`Illuminate\Http\Request`类，将当前的 HTTP 请求自动注入到您的路由回调中：

```php
use Illuminate\Http\Request;

Route::get('/users', function (Request $request) {
    // ...
});
```

<a name="csrf-protection"></a>
#### CSRF防护

请记住，任何指向`web`路由文件中定义的`POST`、`PUT`、`PATCH`或`DELETE`路由的 HTML 表单都应包含CSRF标记字段。否则，请求将被拒绝。您可以在[CSRF 文档](/docs/{{version}}/csrf)中阅读更多关于CSRF保护的内容：

```blade
<form method="POST" action="/profile">
    @csrf
    ...
</form>
```

<a name="redirect-routes"></a>
### 重定向路由

如果你定义了一个重定向到另一个URI的路由，你可以使用`Route::redirect`方法。此方法提供了一种方便的快捷方式，因此您不必定义完整的路由或控制器来执行简单的重定向：

```php
Route::redirect('/here', '/there');
```

默认情况下，`Route::redirect`返回`302`状态码。您可以使用可选的第三个参数自定义状态代码：

```php
Route::redirect('/here', '/there', 301);
```

或者，您可以使用`Route::permanentRedirect`方法返回`301`状态码：

```php
Route::permanentRedirect('/here', '/there');
```

> [!WARNING]
> 在重定向路由中使用路由参数时，以下参数被Laravel保留，不能使用：`destination`和`status`。

<a name="view-routes"></a>
### 查看路由

如果你的路由只需要返回[视图](/docs/{{version}}/views)，你可以使用`Route::view`方法。与`redirect`方法一样，该方法提供了一个简单的快捷方式，这样您就不必定义完整的路由或控制器。 `view`方法接受 URI 作为其第一个参数，并接受视图名称作为其第二个参数。此外，您可以提供一个数据数组作为可选的第三个参数传递给视图：

```php
Route::view('/welcome', 'welcome');

Route::view('/welcome', 'welcome', ['name' => 'Taylor']);
```

> [!WARNING]
> 在查看路由中使用路由参数时，以下参数被Laravel保留，不能使用：`view`、`data`、`status`、`headers`。

<a name="listing-your-routes"></a>
### 列出您的路由

`route:list` Artisan命令可以轻松提供您的应用程序定义的所有路由的概述：

```shell
php artisan route:list
```

默认情况下，分配给每个路由的路由中间件不会显示在`route:list`输出中；但是，您可以通过在命令中添加`-v`选项来指示Laravel显示路由中间件和中间件组名称：

```shell
php artisan route:list -v

# Expand middleware groups...
php artisan route:list -vv
```

你也可以指示Laravel只显示 URI 包含给定字符串的路由：

```shell
php artisan route:list --path=api
```

另外，你可以在执行`route:list`命令时提供`--except-vendor`选项来指示Laravel隐藏第三方包定义的任何路由：

```shell
php artisan route:list --except-vendor
```

同样，你也可以在执行`route:list`命令时提供`--only-vendor`选项来指示Laravel只显示第三方包定义的路由：

```shell
php artisan route:list --only-vendor
```

<a name="routing-customization"></a>
### 路由定制

默认情况下，你的应用程序的路由是由`bootstrap/app.php`文件配置和加载的：

```php
<?php

use Illuminate\Foundation\Application;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        commands: __DIR__.'/../routes/console.php',
        health: '/up',
    )->create();
```

但是，有时您可能想要定义一个全新的文件来包含应用程序路由的子集。为此，您可以为`withRouting`方法提供`then`闭包。在此关闭期间，您可以注册您的申请所需的任何其他路由：

```php
use Illuminate\Support\Facades\Route;

->withRouting(
    web: __DIR__.'/../routes/web.php',
    commands: __DIR__.'/../routes/console.php',
    health: '/up',
    then: function () {
        Route::middleware('api')
            ->prefix('webhooks')
            ->name('webhooks.')
            ->group(base_path('routes/webhooks.php'));
    },
)
```

或者，您甚至可以通过为`withRouting`方法提供`using`闭包来完全控制路由注册。当传递此参数时，框架将不会注册任何 HTTP 路由，您需要手动注册所有路由：

```php
use Illuminate\Support\Facades\Route;

->withRouting(
    commands: __DIR__.'/../routes/console.php',
    using: function () {
        Route::middleware('api')
            ->prefix('api')
            ->group(base_path('routes/api.php'));

        Route::middleware('web')
            ->group(base_path('routes/web.php'));
    },
)
```

<a name="route-parameters"></a>
## 路由参数

<a name="required-parameters"></a>
### 所需参数

有时您需要捕获路由中的 URI 片段。例如，您可能需要从 URL 捕获用户的 ID。您可以通过定义路由参数来做到这一点：

```php
Route::get('/user/{id}', function (string $id) {
    return 'User '.$id;
});
```

您可以根据路由需要定义任意数量的路由参数：

```php
Route::get('/posts/{post}/comments/{comment}', function (string $postId, string $commentId) {
    // ...
});
```

路由参数始终包含在`{}`大括号内，并且应由字母字符组成。路由参数名称中也可以使用下划线 (`_`)。路由参数根据其顺序注入到路由回调/控制器中 - 路由回调/控制器参数的名称并不重要。

<a name="parameters-and-dependency-injection"></a>
#### 参数和依赖注入

如果您的路由具有您希望Laravel服务容器自动注入到您的路由回调中的依赖项，您应该在依赖项之后列出您的路由参数：

```php
use Illuminate\Http\Request;

Route::get('/user/{id}', function (Request $request, string $id) {
    return 'User '.$id;
});
```

<a name="parameters-optional-parameters"></a>
### 可选参数

有时，您可能需要指定一个并不总是出现在 URI 中的路由参数。您可以通过在参数名称后放置`?`标记来实现。确保为路由的相应变量指定默认值：

```php
Route::get('/user/{name?}', function (?string $name = null) {
    return $name;
});

Route::get('/user/{name?}', function (?string $name = 'John') {
    return $name;
});
```

<a name="parameters-regular-expression-constraints"></a>
### 正则表达式约束

您可以在路由实例上使用`where`方法来约束路由参数的格式。 `where`方法接受参数名称和定义如何约束参数的正则表达式：

```php
Route::get('/user/{name}', function (string $name) {
    // ...
})->where('name', '[A-Za-z]+');

Route::get('/user/{id}', function (string $id) {
    // ...
})->where('id', '[0-9]+');

Route::get('/user/{id}/{name}', function (string $id, string $name) {
    // ...
})->where(['id' => '[0-9]+', 'name' => '[a-z]+']);
```

为了方便起见，`whereNumber`、`whereAlpha`、`whereAlphaNumeric`、`whereUuid`、`whereUlid`和`whereIn`方法为您的路由添加通用模式约束：

```php
Route::get('/user/{id}/{name}', function (string $id, string $name) {
    // ...
})->whereNumber('id')->whereAlpha('name');

Route::get('/user/{name}', function (string $name) {
    // ...
})->whereAlphaNumeric('name');

Route::get('/user/{id}', function (string $id) {
    // ...
})->whereUuid('id');

Route::get('/user/{id}', function (string $id) {
    // ...
})->whereUlid('id');

Route::get('/category/{category}', function (string $category) {
    // ...
})->whereIn('category', ['movie', 'song', 'painting']);

Route::get('/category/{category}', function (string $category) {
    // ...
})->whereIn('category', CategoryEnum::cases());
```

如果传入请求与路由模式约束不匹配，将返回 404 HTTP 响应。

<a name="parameters-global-constraints"></a>
#### 全局约束

如果你希望路由参数始终受给定的正则表达式约束，可以使用`pattern`方法。您应该在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中定义这些模式：

```php
use Illuminate\Support\Facades\Route;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Route::pattern('id', '[0-9]+');
}
```

定义模式后，它会自动应用于使用该参数名称的所有路由：

```php
Route::get('/user/{id}', function (string $id) {
    // Only executed if {id} is numeric...
});
```

<a name="parameters-encoded-forward-slashes"></a>
#### 编码正斜杠

Laravel路由组件允许除`/`之外的所有字符出现在路由参数值中。您必须使用`where`条件正则表达式明确允许`/`成为占位符的一部分：

```php
Route::get('/search/{search}', function (string $search) {
    return $search;
})->where('search', '.*');
```

> [!WARNING]
> 仅最后一个路由段支持编码正斜杠。

<a name="named-routes"></a>
## 命名路由

命名路由可以方便地生成特定路由的 URL 或重定向。您可以通过将`name`方法链接到路由定义来指定路由的名称：

```php
Route::get('/user/profile', function () {
    // ...
})->name('profile');
```

您还可以为控制器操作指定路由名称：

```php
Route::get(
    '/user/profile',
    [UserProfileController::class, 'show']
)->name('profile');
```

> [!WARNING]
> 路由名称应始终是唯一的。

<a name="generating-urls-to-named-routes"></a>
#### 生成命名路由的 URL

一旦你为给定的路由分配了名称，你就可以在生成 URL 或通过Laravel的`route`和`redirect`辅助函数进行重定向时使用该路由的名称：

```php
// Generating URLs...
$url = route('profile');

// Generating Redirects...
return redirect()->route('profile');

return to_route('profile');
```

如果命名路由定义了参数，则可以将参数作为第二个参数传递给`route`函数。给定的参数将自动插入到生成的 URL 中的正确位置：

```php
Route::get('/user/{id}/profile', function (string $id) {
    // ...
})->name('profile');

$url = route('profile', ['id' => 1]);
```

如果您在数组中传递其他参数，这些键/值对将自动添加到生成的 URL 的查询字符串中：

```php
Route::get('/user/{id}/profile', function (string $id) {
    // ...
})->name('profile');

$url = route('profile', ['id' => 1, 'photos' => 'yes']);

// http://example.com/user/1/profile?photos=yes
```

> [!NOTE]
> 有时，您可能希望为 URL 参数指定请求范围内的默认值，例如当前区域设置。为此，您可以使用[URL::默认方法](/docs/{{version}}/urls#default-values)。

<a name="inspecting-the-current-route"></a>
#### 检查当前路由

如果您想确定当前请求是否路由到给定的命名路由，您可以在 Route 实例上使用`named`方法。例如，您可以从路由中间件检查当前的路由名称：

```php
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Handle an incoming request.
 *
 * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
 */
public function handle(Request $request, Closure $next): Response
{
    if ($request->route()->named('profile')) {
        // ...
    }

    return $next($request);
}
```

<a name="route-groups"></a>
## 路由组

路由组允许您在大量路由之间共享路由属性，例如中间件，而无需在每个单独的路由上定义这些属性。

嵌套组尝试智能地将属性与其父组“合并”。中间件和`where`条件被合并，同时附加名称和前缀。 URI 前缀中的命名空间分隔符和斜杠会在适当的情况下自动添加。

<a name="route-group-middleware"></a>
### 中间件

要将[中间件](/docs/{{version}}/middleware)分配给组内的所有路由，可以在定义组之前使用`middleware`方法。中间件按照数组中列出的顺序执行：

```php
Route::middleware(['first', 'second'])->group(function () {
    Route::get('/', function () {
        // Uses first & second middleware...
    });

    Route::get('/user/profile', function () {
        // Uses first & second middleware...
    });
});
```

<a name="route-group-controllers"></a>
### 控制器

如果一组路由都使用同一个[控制器](/docs/{{version}}/controllers)，则可以使用`controller`的方法来定义该组内所有路由的公共控制器。然后，在定义路由时，您只需要提供它们调用的控制器方法：

```php
use App\Http\Controllers\OrderController;

Route::controller(OrderController::class)->group(function () {
    Route::get('/orders/{id}', 'show');
    Route::post('/orders', 'store');
});
```

<a name="route-group-subdomain-routing"></a>
### 子域路由

路由组也可用于处理子域路由。子域可以像路由 URI 一样分配路由参数，从而允许您捕获子域的一部分以在路由或控制器中使用。可以在定义组之前调用`domain`方法来指定子域：

```php
Route::domain('{account}.example.com')->group(function () {
    Route::get('/user/{id}', function (string $account, string $id) {
        // ...
    });
});
```

<a name="route-group-prefixes"></a>
### 路由前缀

`prefix`方法可用于为组中的每个路由添加给定 URI 的前缀。例如，您可能希望为组内的所有路由 URI 添加前缀`admin`：

```php
Route::prefix('admin')->group(function () {
    Route::get('/users', function () {
        // Matches The "/admin/users" URL
    });
});
```

<a name="route-group-name-prefixes"></a>
### 路由名称前缀

`name`方法可用于为组中的每个路由名称添加给定字符串的前缀。例如，您可能希望为组中所有路由的名称添加前缀`admin`。给定的字符串完全按照指定的方式作为路由名称的前缀，因此我们确保在前缀中提供尾随的`.`字符：

```php
Route::name('admin.')->group(function () {
    Route::get('/users', function () {
        // Route assigned name "admin.users"...
    })->name('users');
});
```

<a name="route-model-binding"></a>
## 路由模型绑定

将模型 ID 注入到路由或控制器操作时，您通常会查询数据库以检索与该 ID 对应的模型。 Laravel路由模型绑定提供了一种便捷的方法，可以将模型实例直接自动注入到路由中。例如，您可以注入与给定 ID 匹配的整个`User`模型实例，而不是注入用户的 ID。

<a name="implicit-binding"></a>
### 隐式绑定

Laravel自动解析在路由或控制器动作中定义的Eloquent模型，其类型提示变量名称与路由段名称匹配。例如：

```php
use App\Models\User;

Route::get('/users/{user}', function (User $user) {
    return $user->email;
});
```

由于`$user`变量被类型提示为`App\Models\User` Eloquent模型，并且变量名称与`{user}`URI段匹配，因此Laravel将自动注入ID与请求URI中相应值匹配的模型实例。如果在数据库中未找到匹配的模型实例，将自动生成 404 HTTP 响应。

当然，使用控制器方法时，隐式绑定也是可能的。再次注意，`{user}`URI 段与控制器中的`$user`变量相匹配，其中包含`App\Models\User`类型提示：

```php
use App\Http\Controllers\UserController;
use App\Models\User;

// Route definition...
Route::get('/users/{user}', [UserController::class, 'show']);

// Controller method definition...
public function show(User $user)
{
    return view('user.profile', ['user' => $user]);
}
```

<a name="implicit-soft-deleted-models"></a>
#### 软删除模型

通常，隐式模型绑定不会检索已成为[软删除](/docs/{{version}}/eloquent#soft-deleting)的模型。但是，您可以通过将`withTrashed`方法链接到您的路由定义来指示隐式绑定检索这些模型：

```php
use App\Models\User;

Route::get('/users/{user}', function (User $user) {
    return $user->email;
})->withTrashed();
```

<a name="customizing-the-default-key-name"></a>
#### 自定义密钥

有时您可能希望使用除`id`以外的列来解析Eloquent个模型。为此，您可以在路由参数定义中指定该列：

```php
use App\Models\Post;

Route::get('/posts/{post:slug}', function (Post $post) {
    return $post;
});
```

如果您希望模型绑定在检索给定模型类时始终使用除`id`之外的数据库列，您可以将`RouteKey`属性应用于Eloquent模型：

```php
use Illuminate\Database\Eloquent\Attributes\RouteKey;
use Illuminate\Database\Eloquent\Model;

#[RouteKey('slug')]
class Post extends Model
{
    // ...
}
```

<a name="implicit-model-binding-scoping"></a>
#### 自定义键和范围

当在单个路由定义中隐式绑定多个Eloquent模型时，您可能希望限制第二个Eloquent模型的范围，使其必须是前一个Eloquent模型的子级。例如，考虑以下路由定义，它通过 slug 为特定用户检索博客文章：

```php
use App\Models\Post;
use App\Models\User;

Route::get('/users/{user}/posts/{post:slug}', function (User $user, Post $post) {
    return $post;
});
```

当使用自定义键控隐式绑定作为嵌套路由参数时，Laravel将自动确定查询范围，以通过其父级使用约定来猜测父级上的关系名称来检索嵌套模型。在这种情况下，假设`User`模型具有名为`posts`（路由参数名称的复数形式）的关系，可用于检索`Post`模型。

如果您愿意，即使未提供自定义键，您也可以指示Laravel限定“子”绑定的范围。为此，您可以在定义路由时调用`scopeBindings`方法：

```php
use App\Models\Post;
use App\Models\User;

Route::get('/users/{user}/posts/{post}', function (User $user, Post $post) {
    return $post;
})->scopeBindings();
```

或者，您可以指示整个路由定义组使用作用域绑定：

```php
Route::scopeBindings()->group(function () {
    Route::get('/users/{user}/posts/{post}', function (User $user, Post $post) {
        return $post;
    });
});
```

同样，您可以通过调用`withoutScopedBindings`方法显式指示Laravel不作用域绑定：

```php
Route::get('/users/{user}/posts/{post:slug}', function (User $user, Post $post) {
    return $post;
})->withoutScopedBindings();
```

<a name="customizing-missing-model-behavior"></a>
#### 自定义缺失模型行为

通常，如果未找到隐式绑定模型，则会生成 404 HTTP 响应。但是，您可以在定义路由时通过调用`missing`方法来自定义此行为。 `missing`方法接受一个闭包，如果找不到隐式绑定模型，则将调用该闭包：

```php
use App\Http\Controllers\LocationsController;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Redirect;

Route::get('/locations/{location:slug}', [LocationsController::class, 'show'])
    ->name('locations.view')
    ->missing(function (Request $request) {
        return Redirect::route('locations.index');
    });
```

<a name="implicit-enum-binding"></a>
### 隐式枚举绑定

PHP8.1引入了对[枚举](https://www.php.net/manual/en/language.enumerations.backed.php)的支持。为了补充此功能，Laravel允许您在路由定义上键入提示[字符串支持的枚举](https://www.php.net/manual/en/language.enumerations.backed.php)，并且Laravel仅在该路由段对应于有效的枚举值时才会调用该路由。否则，将自动返回 404 HTTP 响应。例如，给定以下枚举：

```php
<?php

namespace App\Enums;

enum Category: string
{
    case Fruits = 'fruits';
    case People = 'people';
}
```

您可以定义一条只有当`{category}`路段为`fruits`或`people`时才会被调用的路由。否则，Laravel将返回 404 HTTP 响应：

```php
use App\Enums\Category;
use Illuminate\Support\Facades\Route;

Route::get('/categories/{category}', function (Category $category) {
    return $category->value;
});
```

<a name="explicit-binding"></a>
### 显式绑定

您不需要使用Laravel的隐式、基于约定的模型解析来使用模型绑定。您还可以显式定义路由参数如何与模型对应。要注册显式绑定，请使用路由器的`model`方法来指定给定参数的类。您应该在`AppServiceProvider`类的`boot`方法的开头定义显式模型绑定：

```php
use App\Models\User;
use Illuminate\Support\Facades\Route;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Route::model('user', User::class);
}
```

接下来，定义一个包含`{user}`参数的路由：

```php
use App\Models\User;

Route::get('/users/{user}', function (User $user) {
    // ...
});
```

由于我们已将所有`{user}`参数绑定到`App\Models\User`模型，因此该类的实例将被注入到路由中。因此，例如，对`users/1`的请求将从数据库中注入ID为`1`的`User`实例。

如果在数据库中找不到匹配的模型实例，将自动生成 404 HTTP 响应。

<a name="customizing-the-resolution-logic"></a>
#### 自定义解析逻辑

如果你想定义自己的模型绑定解析逻辑，可以使用`Route::bind`方法。传递给`bind`方法的闭包将接收 URI 段的值，并且应该返回应该注入到路由中的类的实例。同样，这种定制应该在应用程序的`AppServiceProvider`的`boot`方法中进行：

```php
use App\Models\User;
use Illuminate\Support\Facades\Route;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Route::bind('user', function (string $value) {
        return User::where('name', $value)->firstOrFail();
    });
}
```

或者，您可以覆盖Eloquent模型上的`resolveRouteBinding`方法。此方法将接收 URI 段的值，并应返回应注入到路由中的类的实例：

```php
/**
 * Retrieve the model for a bound value.
 *
 * @param  mixed  $value
 * @param  string|null  $field
 * @return \Illuminate\Database\Eloquent\Model|null
 */
public function resolveRouteBinding($value, $field = null)
{
    return $this->where('name', $value)->firstOrFail();
}
```

如果路由使用[隐式绑定作用域](#implicit-model-binding-scoping)，则将使用`resolveChildRouteBinding`方法来解析父模型的子绑定：

```php
/**
 * Retrieve the child model for a bound value.
 *
 * @param  string  $childType
 * @param  mixed  $value
 * @param  string|null  $field
 * @return \Illuminate\Database\Eloquent\Model|null
 */
public function resolveChildRouteBinding($childType, $value, $field)
{
    return parent::resolveChildRouteBinding($childType, $value, $field);
}
```

<a name="fallback-routes"></a>
## 后备路由

使用`Route::fallback`方法，您可以定义一个路由，当没有其他路由匹配传入请求时将执行该路由。通常，未处理的请求将通过应用程序的异常处理函数自动呈现“404”页面。但是，由于您通常会在`routes/web.php`文件中定义`fallback`路由，因此`web`中间件组中的所有中间件都将应用于该路由。您可以根据需要随意向此路由添加其他中间件：

```php
Route::fallback(function () {
    // ...
});
```

<a name="rate-limiting"></a>
## 限流

<a name="defining-rate-limiters"></a>
### 定义速率限制器

Laravel包括强大且可定制的速率限制服务，您可以利用它们来限制给定路由或一组路由的流量。首先，您应该定义满足应用程序需求的速率限制器配置。

速率限制器可以在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中定义：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    RateLimiter::for('api', function (Request $request) {
        return Limit::perMinute(60)->by($request->user()?->id ?: $request->ip());
    });
}
```

速率限制器是使用`RateLimiter`门面的`for`方法定义的。 `for`方法接受速率限制器名称和一个闭包，该闭包返回应应用于分配给速率限制器的路由的限制配置。限制配置是`Illuminate\Cache\RateLimiting\Limit`类的实例。此类包含有用的“构建器”方法，以便您可以快速定义限制。速率限制器名称可以是您希望的任何字符串：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    RateLimiter::for('global', function (Request $request) {
        return Limit::perMinute(1000);
    });
}
```

如果传入的请求超过指定的速率限制，将自动按Laravel返回带有 429 HTTP 状态码的响应。如果您想定义自己的响应并通过速率限制返回，您可以使用`response`方法：

```php
RateLimiter::for('global', function (Request $request) {
    return Limit::perMinute(1000)->response(function (Request $request, array $headers) {
        return response('Custom response...', 429, $headers);
    });
});
```

由于速率限制器回调接收传入的 HTTP 请求实例，因此您可以根据传入的请求或经过身份验证的用户动态构建适当的速率限制：

```php
RateLimiter::for('uploads', function (Request $request) {
    return $request->user()?->vipCustomer()
        ? Limit::none()
        : Limit::perHour(10);
});
```

<a name="segmenting-rate-limits"></a>
#### 分段率限制

有时您可能希望按某个任意值对速率限制进行分段。例如，您可能希望允许用户每个 IP 地址每分钟访问给定路由 100 次。为此，您可以在设置速率限制时使用`by`方法：

```php
RateLimiter::for('uploads', function (Request $request) {
    return $request->user()->vipCustomer()
        ? Limit::none()
        : Limit::perMinute(100)->by($request->ip());
});
```

为了使用另一个示例来说明此功能，我们可以将每个经过身份验证的用户 ID 对路由的访问限制为每分钟 100 次，或者将访客的每个 IP 地址限制为每分钟 10 次：

```php
RateLimiter::for('uploads', function (Request $request) {
    return $request->user()
        ? Limit::perMinute(100)->by($request->user()->id)
        : Limit::perMinute(10)->by($request->ip());
});
```

<a name="multiple-rate-limits"></a>
#### 多重速率限制

如果需要，您可以返回给定速率限制器配置的速率限制数组。将根据路由在数组中的放置顺序来评估每个速率限制：

```php
RateLimiter::for('login', function (Request $request) {
    return [
        Limit::perMinute(500),
        Limit::perMinute(3)->by($request->input('email')),
    ];
});
```

如果您要分配由相同的`by`值分段的多个速率限制，则应确保每个`by`值都是唯一的。实现这一点的最简单方法是给`by`方法的值添加前缀：

```php
RateLimiter::for('uploads', function (Request $request) {
    return [
        Limit::perMinute(10)->by('minute:'.$request->user()->id),
        Limit::perDay(1000)->by('day:'.$request->user()->id),
    ];
});
```

<a name="response-base-rate-limiting"></a>
#### 基于响应的速率限制

除了对传入请求进行速率限制外，Laravel还允许您使用`after`方法根据响应进行速率限制。当您只想对速率限制计算某些响应（例如验证错误、404 响应或其他特定 HTTP 状态代码）时，这非常有用。

`after`方法接受一个接收响应的闭包，如果响应应计入速率限制，则应返回`true`，如果应忽略响应，则应返回`false`。这对于通过限制连续 404 响应来防止枚举攻击特别有用，或者允许用户重试验证失败的请求，而不会耗尽端点上的速率限制（该端点仅应限制成功的操作）：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;
use Symfony\Component\HttpFoundation\Response;

RateLimiter::for('resource-not-found', function (Request $request) {
    return Limit::perMinute(10)
        ->by($request->user()?->id ?: $request->ip())
        ->after(function (Response $response) {
            // Only count 404 responses toward the rate limit to prevent enumeration...
            return $response->status() === 404;
        });
});
```

<a name="attaching-rate-limiters-to-routes"></a>
### 将速率限制器附加到路由

可以使用`throttle` [中间件](/docs/{{version}}/middleware)将速率限制器附加到路由或路由组。节流中间件接受您希望分配给路由的速率限制器的名称：

```php
Route::middleware(['throttle:uploads'])->group(function () {
    Route::post('/audio', function () {
        // ...
    });

    Route::post('/video', function () {
        // ...
    });
});
```

<a name="throttling-with-redis"></a>
#### 使用 Redis 进行节流

默认情况下，`throttle`中间件映射到`Illuminate\Routing\Middleware\ThrottleRequests`类。但是，如果您使用 Redis 作为应用程序的缓存驱动程序，您可能希望指示Laravel使用 Redis 来管理速率限制。为此，您应该在应用程序的`bootstrap/app.php`文件中使用`throttleWithRedis`方法。该方法将`throttle`中间件映射到`Illuminate\Routing\Middleware\ThrottleRequestsWithRedis`中间件类：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->throttleWithRedis();
    // ...
})
```

<a name="form-method-spoofing"></a>
## 模拟表单请求方法

HTML 表单不支持`PUT`、`PATCH`或`DELETE`操作。因此，当定义从 HTML 表单调用的`PUT`、`PATCH`或`DELETE`路由时，您需要在表单中添加隐藏的`_method`字段。与`_method`字段一起发送的值将用作HTTP请求方法：

```blade
<form action="/example" method="POST">
    <input type="hidden" name="_method" value="PUT">
    <input type="hidden" name="_token" value="{{ csrf_token() }}">
</form>
```

为了方便起见，您可以使用`@method` [Blade指令](/docs/{{version}}/blade)来生成`_method`输入字段：

```blade
<form action="/example" method="POST">
    @method('PUT')
    @csrf
</form>
```

<a name="accessing-the-current-route"></a>
## 访问当前路由

您可以使用`Route`门面上的`current`、`currentRouteName`和`currentRouteAction`方法来访问有关处理传入请求的路由的信息：

```php
use Illuminate\Support\Facades\Route;

$route = Route::current(); // Illuminate\Routing\Route
$name = Route::currentRouteName(); // string
$action = Route::currentRouteAction(); // string
```

您可以参考[Route 门面的底层类](https://api.laravel.com/docs/{{version}}/Illuminate/Routing/Router.html)和[路由实例](https://api.laravel.com/docs/{{version}}/Illuminate/Routing/Route.html)的API文档来查看路由器和路由类上可用的所有方法。

<a name="cors"></a>
## 跨域资源共享（CORS）

Laravel可以根据您配置的值自动响应CORS `OPTIONS`HTTP请求。 `OPTIONS`请求将自动由自动包含在应用程序的全局中间件堆栈中的`HandleCors` [中间件](/docs/{{version}}/middleware)处理。

有时，您可能需要为您的应用程序自定义CORS配置值。您可以通过使用`config:publish` Artisan命令发布`cors`配置文件来实现：

```shell
php artisan config:publish cors
```

该命令将在应用程序的`config`目录中放置`cors.php`配置文件。

> [!NOTE]
> 有关CORS和CORS标题的更多信息，请参阅[MDN 网络文档CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS#The_HTTP_response_headers)。

<a name="route-caching"></a>
## 路由缓存

将应用程序部署到生产环境时，您应该利用Laravel的路由缓存。使用路由缓存将大大减少注册所有应用程序路由所需的时间。生成路由缓存，执行`route:cache` Artisan命令：

```shell
php artisan route:cache
```

运行此命令后，您的缓存路由文件将在每次请求时加载。请记住，如果添加任何新路由，您将需要生成新的路由缓存。因此，您应该在项目部署期间只运行`route:cache`命令。

您可以使用`route:clear`命令来清除路由缓存：

```shell
php artisan route:clear
```
