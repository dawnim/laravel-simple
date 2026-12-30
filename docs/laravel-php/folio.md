# Folio

- [简介](#introduction)
- [安装](#installation)
    - [页面路径/URI](#page-paths-uris)
    - [子域路由](#subdomain-routing)
- [创建路由](#creating-routes)
    - [嵌套路由](#nested-routes)
    - [索引航线](#index-routes)
- [路由参数](#route-parameters)
- [路由模型绑定](#route-model-binding)
    - [软删除模型](#soft-deleted-models)
- [渲染钩子](#render-hooks)
- [命名路由](#named-routes)
- [中间件](#middleware)
- [路由缓存](#route-caching)

<a name="introduction"></a>
## 简介

[Laravel 对开本](https://github.com/laravel/folio)是一个功能强大的基于页面的路由器，旨在简化Laravel应用程序中的路由。使用LaravelFolio，生成路由就像在应用程序的`resources/views/pages`目录中创建Blade模板一样轻松。

例如，要创建可通过`/greeting`URL访问的页面，只需在应用程序的`resources/views/pages`目录中创建`greeting.blade.php`文件即可：

```blade
<div>
    Hello World
</div>
```

<a name="installation"></a>
## 安装

首先，使用Composer包管理器将 Folio 安装到您的项目中：

```shell
composer require laravel/folio
```

安装Folio后，您可以执行`folio:install` Artisan命令，该命令会将Folio的服务提供程序安装到您的应用程序中。该服务提供商注册 Folio 将在其中搜索路由/页面的目录：

```shell
php artisan folio:install
```

<a name="page-paths-uris"></a>
### 页面路径/URI

默认情况下，Folio 从应用程序的`resources/views/pages`目录提供页面，但您可以在 Folio 服务提供商的`boot`方法中自定义这些目录。

例如，有时在同一个Laravel应用程序中指定多个 Folio 路径可能会很方便。您可能希望为应用程序的“管理”区域提供一个单独的 Folio 页面目录，同时为应用程序的其余页面使用另一个目录。

您可以使用`Folio::path`和`Folio::uri`方法来完成此操作。 `path`方法注册 Folio 在路由传入 HTTP 请求时将扫描页面的目录，而`uri`方法指定该页面目录的“基本 URI”：

```php
use Laravel\Folio\Folio;

Folio::path(resource_path('views/pages/guest'))->uri('/');

Folio::path(resource_path('views/pages/admin'))
    ->uri('/admin')
    ->middleware([
        '*' => [
            'auth',
            'verified',

            // ...
        ],
    ]);
```

<a name="subdomain-routing"></a>
### 子域路由

您还可以根据传入请求的子域路由到页面。例如，您可能希望将来自`admin.example.com`的请求路由到与 Folio 其余页面不同的页面目录。您可以通过在调用`Folio::path`方法之后调用`domain`方法来完成此操作：

```php
use Laravel\Folio\Folio;

Folio::domain('admin.example.com')
    ->path(resource_path('views/pages/admin'));
```

`domain`方法还允许您捕获部分域或子域作为参数。这些参数将被注入到您的页面模板中：

```php
use Laravel\Folio\Folio;

Folio::domain('{account}.example.com')
    ->path(resource_path('views/pages/admin'));
```

<a name="creating-routes"></a>
## 创建路由

您可以通过在任何 Folio 安装目录中放置Blade模板来创建 Folio 路由。默认情况下，Folio 会挂载`resources/views/pages`目录，但您可以在 Folio 服务提供商的`boot`方法中自定义这些目录。

将Blade模板放入 Folio 安装目录后，您可以立即通过浏览器访问它。例如，位于`pages/schedule.blade.php`的页面可以在您的浏览器中通过`http://example.com/schedule`访问。

要快速查看您所有 Folio 页面/路由的列表，您可以调用`folio:list` Artisan命令：

```shell
php artisan folio:list
```

<a name="nested-routes"></a>
### 嵌套路由

您可以通过在 Folio 目录之一内创建一个或多个目录来创建嵌套路由。例如，要创建可通过`/user/profile`访问的页面，请在`pages/user`目录中创建`profile.blade.php`模板：

```shell
php artisan folio:page user/profile

# pages/user/profile.blade.php → /user/profile
```

<a name="index-routes"></a>
### 索引航线

有时，您可能希望将给定页面设为目录的“索引”。通过在 Folio 目录中放置`index.blade.php`模板，对该目录根目录的任何请求都将被路由到该页面：

```shell
php artisan folio:page index
# pages/index.blade.php → /

php artisan folio:page users/index
# pages/users/index.blade.php → /users
```

<a name="route-parameters"></a>
## 路由参数

通常，您需要将传入请求的 URL 片段注入到您的页面中，以便您可以与它们交互。例如，您可能需要访问正在显示其个人资料的用户的“ID”。为此，您可以将页面文件名的一部分封装在方括号中：

```shell
php artisan folio:page "users/[id]"

# pages/users/[id].blade.php → /users/1
```

捕获的片段可以作为Blade模板中的变量进行访问：

```html
<div>
    User {{ $id }}
</div>
```

要捕获多个片段，可以在封装的片段前面加上三个点`...`：

```shell
php artisan folio:page "users/[...ids]"

# pages/users/[...ids].blade.php → /users/1/2/3
```

当捕获多个段时，捕获的段将以数组的形式注入到页面中：

```html
<ul>
    @foreach ($ids as $id)
        <li>User {{ $id }}</li>
    @endforeach
</ul>
```

<a name="route-model-binding"></a>
## 路由模型绑定

如果页面模板文件名的通配符段对应于应用程序的Eloquent模型之一，Folio 将自动利用Laravel的路由模型绑定功能，并尝试将解析的模型实例注入到您的页面中：

```shell
php artisan folio:page "users/[User]"

# pages/users/[User].blade.php → /users/1
```

捕获的模型可以作为Blade模板中的变量进行访问。模型的变量名称将转换为“驼峰式大小写”：

```html
<div>
    User {{ $user->id }}
</div>
```

#### 自定义密钥

有时您可能希望使用除`id`以外的列来解析绑定的Eloquent模型。为此，您可以在页面的文件名中指定该列。例如，文件名为`[Post:slug].blade.php`的页面将尝试通过`slug`列而不是`id`列解析绑定模型。

在 Windows 上，您应该使用`-`来分隔模型名称和按键：`[Post-slug].blade.php`。

#### 模型位置

默认情况下，Folio 将在应用程序的`app/Models`目录中搜索您的模型。但是，如果需要，您可以在模板的文件名中指定完全限定的模型类名称：

```shell
php artisan folio:page "users/[.App.Models.User]"

# pages/users/[.App.Models.User].blade.php → /users/1
```

<a name="soft-deleted-models"></a>
### 软删除模型

默认情况下，解析隐式模型绑定时不会检索已软删除的模型。不过，如果您愿意，您可以通过调用页面模板中的`withTrashed`函数来指示 Folio 检索软删除的模型：

```php
<?php

use function Laravel\Folio\{withTrashed};

withTrashed();

?>

<div>
    User {{ $user->id }}
</div>
```

<a name="render-hooks"></a>
## 渲染钩子

默认情况下，Folio 将返回页面Blade模板的内容作为传入请求的响应。但是，您可以通过调用页面模板中的`render`函数来自定义响应。

`render`函数接受一个闭包，该闭包将接收 Folio 渲染的`View`实例，允许您向视图添加其他数据或自定义整个响应。除了接收`View`实例之外，任何额外的路由参数或模型绑定也将提供给`render`闭包：

```php
<?php

use App\Models\Post;
use Illuminate\Support\Facades\Auth;
use Illuminate\View\View;

use function Laravel\Folio\render;

render(function (View $view, Post $post) {
    if (! Auth::user()->can('view', $post)) {
        return response('Unauthorized', 403);
    }

    return $view->with('photos', $post->author->photos);
}); ?>

<div>
    {{ $post->content }}
</div>

<div>
    This author has also taken {{ count($photos) }} photos.
</div>
```

<a name="named-routes"></a>
## 命名路由

您可以使用`name`函数为给定页面的路由指定名称：

```php
<?php

use function Laravel\Folio\name;

name('users.index');
```

就像Laravel的命名路由一样，您可以使用`route`函数来生成已指定名称的 Folio 页面的 URL：

```blade
<a href="{{ route('users.index') }}">
    All Users
</a>
```

如果页面有参数，你可以简单地将它们的值传递给`route`函数：

```php
route('users.show', ['user' => $user]);
```

<a name="middleware"></a>
## 中间件

您可以通过调用页面模板中的`middleware`函数将中间件应用到特定页面：

```php
<?php

use function Laravel\Folio\{middleware};

middleware(['auth', 'verified']);

?>

<div>
    Dashboard
</div>
```

或者，要将中间件分配给一组页面，您可以在调用`Folio::path`方法后链接`middleware`方法。

为了指定中间件应该被应用到哪些页面，可以使用它们应该被应用到的页面的相应URL模式来对中间件阵列进行键控。 `*`字符可以用作通配符：

```php
use Laravel\Folio\Folio;

Folio::path(resource_path('views/pages'))->middleware([
    'admin/*' => [
        'auth',
        'verified',

        // ...
    ],
]);
```

您可以在中间件数组中包含闭包来定义内联、匿名中间件：

```php
use Closure;
use Illuminate\Http\Request;
use Laravel\Folio\Folio;

Folio::path(resource_path('views/pages'))->middleware([
    'admin/*' => [
        'auth',
        'verified',

        function (Request $request, Closure $next) {
            // ...

            return $next($request);
        },
    ],
]);
```

<a name="route-caching"></a>
## 路由缓存

使用 Folio 时，您应该始终利用[Laravel的路由缓存能力](/docs/{{version}}/routing#route-caching)。 Folio 监听`route:cache` Artisan命令，以确保正确缓存 Folio 页面定义和路由名称，以获得最佳性能。
