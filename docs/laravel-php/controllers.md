# 控制器

- [简介](#introduction)
- [编写控制器](#writing-controllers)
    - [基本控制器](#basic-controllers)
    - [单动作控制器](#single-action-controllers)
- [控制器中间件](#controller-middleware)
    - [中间件属性](#middleware-attributes)
    - [授权属性](#authorization-attributes)
- [资源控制器](#resource-controllers)
    - [部分资源路由](#restful-partial-resource-routes)
    - [嵌套资源](#restful-nested-resources)
    - [命名资源路由](#restful-naming-resource-routes)
    - [命名资源路由参数](#restful-naming-resource-route-parameters)
    - [界定资源路由范围](#restful-scoping-resource-routes)
    - [本地化资源 URI](#restful-localizing-resource-uris)
    - [补充资源控制器](#restful-supplementing-resource-controllers)
    - [单例资源控制器](#singleton-resource-controllers)
    - [中间件和资源控制器](#middleware-and-resource-controllers)
- [依赖注入和控制器](#dependency-injection-and-controllers)

<a name="introduction"></a>
## 简介

您可能希望使用“控制器”类来组织此行为，而不是将所有请求处理逻辑定义为路由文件中的闭包。控制器可以将相关的请求处理逻辑分组到单个类中。例如，`UserController`类可能会处理与用户相关的所有传入请求，包括显示、创建、更新和删除用户。控制器默认存放在`app/Http/Controllers`目录下。

<a name="writing-controllers"></a>
## 编写控制器

<a name="basic-controllers"></a>
### 基本控制器

要快速生成新的控制器，可以运行`make:controller` Artisan命令。默认情况下，您的应用程序的所有控制器都存储在`app/Http/Controllers`目录中：

```shell
php artisan make:controller UserController
```

让我们看一个基本控制器的示例。控制器可以有任意数量的公共方法来响应传入的 HTTP 请求：

```php
<?php

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show the profile for a given user.
     */
    public function show(string $id): View
    {
        return view('user.profile', [
            'user' => User::findOrFail($id)
        ]);
    }
}
```

一旦编写了控制器类和方法，您就可以定义控制器方法的路由，如下所示：

```php
use App\Http\Controllers\UserController;

Route::get('/user/{id}', [UserController::class, 'show']);
```

当传入请求与指定的路由 URI 匹配时，将调用`App\Http\Controllers\UserController`类中的`show`方法，并将路由参数传递给该方法。

> [!NOTE]
> **不需要**控制器来扩展基类。但是，有时扩展包含应在所有控制器之间共享的方法的基本控制器类会很方便。

<a name="single-action-controllers"></a>
### 单动作控制器

如果控制器操作特别复杂，您可能会发现将整个控制器类专用于该单个操作很方便。为此，您可以在控制器中定义单个`__invoke`方法：

```php
<?php

namespace App\Http\Controllers;

class ProvisionServer extends Controller
{
    /**
     * Provision a new web server.
     */
    public function __invoke()
    {
        // ...
    }
}
```

为单一操作控制器注册路由时，不需要指定控制器方法。相反，您可以简单地将控制器的名称传递给路由器：

```php
use App\Http\Controllers\ProvisionServer;

Route::post('/server', ProvisionServer::class);
```

使用`make:controller` Artisan命令中的`--invokable`选项可以生成一个可调用的控制器：

```shell
php artisan make:controller ProvisionServer --invokable
```

> [!NOTE]
> 控制器存根可以使用[存根出版](/docs/{{version}}/artisan#stub-customization)进行定制。

<a name="controller-middleware"></a>
## 控制器中间件

[中间件](/docs/{{version}}/middleware)可以分配给你的路由文件中控制器的路由：

```php
Route::get('/profile', [UserController::class, 'show'])->middleware('auth');
```

或者，您可能会发现在控制器类中指定中间件很方便。为此，您的控制器应该实现`HasMiddleware`接口，这表明控制器应该有一个静态`middleware`方法。通过此方法，您可以返回应应用于控制器操作的中间件数组：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Routing\Controllers\HasMiddleware;
use Illuminate\Routing\Controllers\Middleware;

class UserController implements HasMiddleware
{
    /**
     * Get the middleware that should be assigned to the controller.
     */
    public static function middleware(): array
    {
        return [
            'auth',
            new Middleware('log', only: ['index']),
            new Middleware('subscribed', except: ['store']),
        ];
    }

    // ...
}
```

您还可以将控制器中间件定义为闭包，这提供了一种定义内联中间件的便捷方法，而无需编写整个中间件类：

```php
use Closure;
use Illuminate\Http\Request;

/**
 * Get the middleware that should be assigned to the controller.
 */
public static function middleware(): array
{
    return [
        function (Request $request, Closure $next) {
            return $next($request);
        },
    ];
}
```

<a name="middleware-attributes"></a>
### 中间件属性

您还可以使用PHP属性将中间件分配给控制器：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Routing\Attributes\Controllers\Middleware;

#[Middleware('auth')]
#[Middleware('log', only: ['index'])]
#[Middleware('subscribed', except: ['store'])]
class UserController
{
    // ...
}
```

您也可以将中间件属性放置在各个控制器方法上。分配给方法的中间件将与在类级别分配的中间件合并：

```php
<?php

namespace App\Http\Controllers;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Routing\Attributes\Controllers\Middleware;

#[Middleware('auth')]
class UserController
{
    #[Middleware('log')]
    #[Middleware('subscribed')]
    public function index()
    {
        // ...
    }

    #[Middleware(static function (Request $request, Closure $next) {
        // ...

        return $next($request);
    })]
    public function store()
    {
        // ...
    }
}
```

要从控制器或单个控制器方法中排除中间件，请使用`WithoutMiddleware`属性。您可以使用`only`和`except`参数将类级属性限制为特定的控制器方法：

```php
<?php

namespace App\Http\Controllers;

use App\Http\Middleware\EnsureTokenIsValid;
use Illuminate\Routing\Attributes\Controllers\WithoutMiddleware;

#[WithoutMiddleware('subscribed', except: ['index'])]
class UserController
{
    #[WithoutMiddleware(EnsureTokenIsValid::class)]
    public function index()
    {
        // ...
    }

    public function show()
    {
        // ...
    }
}
```

类级`WithoutMiddleware`属性由子控制器继承。该属性只能去除路由中间件，不适用于[全局中间件](/docs/{{version}}/middleware#global-middleware)。

<a name="authorization-attributes"></a>
### 授权属性

如果您通过策略授权控制器操作，则可以使用`Authorize`属性作为`can`中间件的便捷快捷方式：

```php
<?php

namespace App\Http\Controllers;

use App\Models\Comment;
use App\Models\Post;
use Illuminate\Routing\Attributes\Controllers\Authorize;

class CommentController
{
    #[Authorize('create', [Comment::class, 'post'])]
    public function store(Post $post)
    {
        // ...
    }

    #[Authorize('delete', 'comment')]
    public function destroy(Comment $comment)
    {
        // ...
    }
}
```

第一个参数是您希望授权的能力。第二个参数是模型类、路由参数或应传递给策略的参数。

<a name="resource-controllers"></a>
## 资源控制器

如果您将应用程序中的每个Eloquent模型视为一个“资源”，那么通常会对应用程序中的每个资源执行相同的操作集。例如，假设您的应用程序包含一个`Photo`模型和一个`Movie`模型。用户很可能可以创建、读取、更新或删除这些资源。

由于这种常见的用例，Laravel资源路由通过一行代码将典型的创建、读取、更新和删除（“CRUD”）路由分配给控制器。首先，我们可以使用`make:controller` Artisan命令的`--resource`选项来快速创建一个控制器来处理这些动作：

```shell
php artisan make:controller PhotoController --resource
```

该命令将在`app/Http/Controllers/PhotoController.php`处生成一个控制器。控制器将包含每个可用资源操作的方法。接下来，您可以注册指向控制器的资源路由：

```php
use App\Http\Controllers\PhotoController;

Route::resource('photos', PhotoController::class);
```

此单个路由声明创建多个路由来处理资源上的各种操作。生成的控制器已经为每个操作存根了方法。请记住，您始终可以通过运行`route:list` Artisan命令来快速概览应用程序的路由。

你甚至可以通过将数组传递给`resources`方法来一次注册多个资源控制器：

```php
Route::resources([
    'photos' => PhotoController::class,
    'posts' => PostController::class,
]);
```

`softDeletableResources`方法注册了很多资源控制器，它们都使用`withTrashed`方法：

```php
Route::softDeletableResources([
    'photos' => PhotoController::class,
    'posts' => PostController::class,
]);
```

<a name="actions-handled-by-resource-controllers"></a>
#### 资源控制器处理的操作

<div class="overflow-auto">

| 动词      | URI                    | 行动  | 路由名称     |
| --------- | ---------------------- | ------- | -------------- |
| GET       | `/photos`              | 指数   | 照片索引   |
| GET       | `/photos/create`       | 创造  | 照片.创建  |
| POST      | `/photos`              | 存储后端   | 照片存储后端   |
| GET       | `/photos/{photo}`      | 显示    | 照片展示    |
| GET       | `/photos/{photo}/edit` | 编辑    | 照片.编辑    |
| 放置/修补 | `/photos/{photo}`      | 更新  | 照片.更新  |
| DELETE    | `/photos/{photo}`      | 摧毁 | 照片.销毁 |

</div>

<a name="customizing-missing-model-behavior"></a>
#### 自定义缺失模型行为

通常，如果未找到隐式绑定的资源模型，则会生成 404 HTTP 响应。但是，您可以在定义资源路由时通过调用`missing`方法来自定义此行为。 `missing`方法接受一个闭包，如果无法为任何资源的路由找到隐式绑定模型，则将调用该闭包：

```php
use App\Http\Controllers\PhotoController;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Redirect;

Route::resource('photos', PhotoController::class)
    ->missing(function (Request $request) {
        return Redirect::route('photos.index');
    });
```

<a name="soft-deleted-models"></a>
#### 软删除模型

通常，隐式模型绑定不会检索已为[软删除](/docs/{{version}}/eloquent#soft-deleting)的模型，而是返回 404 HTTP 响应。但是，您可以在定义资源路由时调用`withTrashed`方法来指示框架允许软删除模型：

```php
use App\Http\Controllers\PhotoController;

Route::resource('photos', PhotoController::class)->withTrashed();
```

不带参数调用`withTrashed`将允许软删除`show`、`edit`和`update`资源路由的模型。您可以通过将数组传递给`withTrashed`方法来指定这些路由的子集：

```php
Route::resource('photos', PhotoController::class)->withTrashed(['show']);
```

<a name="specifying-the-resource-model"></a>
#### 指定资源模型

如果您使用[路由模型绑定](/docs/{{version}}/routing#route-model-binding)并且希望资源控制器的方法对模型实例进行类型提示，则可以在生成控制器时使用`--model`选项：

```shell
php artisan make:controller PhotoController --model=Photo --resource
```

<a name="generating-form-requests"></a>
#### 生成表单请求

您可以在生成资源控制器时提供`--requests`选项来指示Artisan生成[表单请求类](/docs/{{version}}/validation#form-request-validation)用于控制器的存储和更新方法：

```shell
php artisan make:controller PhotoController --model=Photo --resource --requests
```

<a name="restful-partial-resource-routes"></a>
### 部分资源路由

声明资源路由时，您可以指定控制器应处理的操作子集，而不是完整的默认操作集：

```php
use App\Http\Controllers\PhotoController;

Route::resource('photos', PhotoController::class)->only([
    'index', 'show'
]);

Route::resource('photos', PhotoController::class)->except([
    'create', 'store', 'update', 'destroy'
]);
```

<a name="api-resource-routes"></a>
#### API资源路由

在声明 API 将使用的资源路由时，您通常会希望排除呈现 HTML 模板的路由，例如`create`和`edit`。为了方便起见，您可以使用`apiResource`方法自动排除这两条路由：

```php
use App\Http\Controllers\PhotoController;

Route::apiResource('photos', PhotoController::class);
```

您可以通过将数组传递给`apiResources`方法来一次注册多个API资源控制器：

```php
use App\Http\Controllers\PhotoController;
use App\Http\Controllers\PostController;

Route::apiResources([
    'photos' => PhotoController::class,
    'posts' => PostController::class,
]);
```

要快速生成不包含`create`或`edit`方法的API资源控制器，请在执行`make:controller`命令时使用`--api`开关：

```shell
php artisan make:controller PhotoController --api
```

<a name="restful-nested-resources"></a>
### 嵌套资源

有时您可能需要定义嵌套资源的路由。例如，照片资源可能具有附加到照片的多个评论。要嵌套资源控制器，您可以在路由声明中使用“点”表示法：

```php
use App\Http\Controllers\PhotoCommentController;

Route::resource('photos.comments', PhotoCommentController::class);
```

该路由将注册一个可以使用如下 URI 访问的嵌套资源：

```text
/photos/{photo}/comments/{comment}
```

<a name="scoping-nested-resources"></a>
#### 界定嵌套资源的范围

Laravel的[隐式模型绑定](/docs/{{version}}/routing#implicit-model-binding-scoping)功能可以自动确定嵌套绑定的范围，以便确认解析的子模型属于父模型。通过在定义嵌套资源时使用`scoped`方法，您可以启用自动范围界定以及指示Laravel应通过哪个字段检索子资源。有关如何实现此目的的更多信息，请参阅[确定资源路由范围](#restful-scoping-resource-routes)中的文档。

<a name="shallow-nesting"></a>
#### 浅嵌套

通常，URI 中并不完全需要同时具有父 ID 和子 ID，因为子 ID 已经是唯一标识符。当使用唯一标识符（例如自动递增主键）来标识 URI 段中的模型时，您可以选择使用“浅嵌套”：

```php
use App\Http\Controllers\CommentController;

Route::resource('photos.comments', CommentController::class)->shallow();
```

该路由定义将定义以下路由：

<div class="overflow-auto">

| 动词      | URI                               | 行动  | 路由名称             |
| --------- | --------------------------------- | ------- | ---------------------- |
| GET       | `/photos/{photo}/comments`        | 指数   | 照片.评论.索引  |
| GET       | `/photos/{photo}/comments/create` | 创造  | 照片.评论.创建 |
| POST      | `/photos/{photo}/comments`        | 存储后端   | 照片.评论.存储后端  |
| GET       | `/comments/{comment}`             | 显示    | 评论显示          |
| GET       | `/comments/{comment}/edit`        | 编辑    | 评论.编辑          |
| 放置/修补 | `/comments/{comment}`             | 更新  | 评论.更新        |
| DELETE    | `/comments/{comment}`             | 摧毁 | 评论.销毁       |

</div>

<a name="restful-naming-resource-routes"></a>
### 命名资源路由

默认情况下，所有资源控制器操作都有一个路由名称；但是，您可以通过传递带有所需路由名称的`names`数组来覆盖这些名称：

```php
use App\Http\Controllers\PhotoController;

Route::resource('photos', PhotoController::class)->names([
    'create' => 'photos.build'
]);
```

<a name="restful-naming-resource-route-parameters"></a>
### 命名资源路由参数

默认情况下，`Route::resource`将根据资源名称的“单数”版本为您的资源路由创建路由参数。您可以使用`parameters`方法轻松地在每个资源的基础上覆盖它。传入`parameters`方法的数组应该是资源名称和参数名称的关联数组：

```php
use App\Http\Controllers\AdminUserController;

Route::resource('users', AdminUserController::class)->parameters([
    'users' => 'admin_user'
]);
```

上面的示例为资源的`show`路由生成以下 URI：

```text
/users/{admin_user}
```

<a name="restful-scoping-resource-routes"></a>
### 界定资源路由范围

Laravel的[作用域隐式模型绑定](/docs/{{version}}/routing#implicit-model-binding-scoping)功能可以自动确定嵌套绑定的范围，以便确认解析的子模型属于父模型。通过在定义嵌套资源时使用`scoped`方法，您可以启用自动范围界定以及指示Laravel应通过哪个字段检索子资源：

```php
use App\Http\Controllers\PhotoCommentController;

Route::resource('photos.comments', PhotoCommentController::class)->scoped([
    'comment' => 'slug',
]);
```

该路由将注册一个范围内的嵌套资源，可以使用如下所示的 URI 访问该资源：

```text
/photos/{photo}/comments/{comment:slug}
```

当使用自定义键控隐式绑定作为嵌套路由参数时，Laravel将自动确定查询范围，以通过其父级使用约定来猜测父级上的关系名称来检索嵌套模型。在这种情况下，假设`Photo`模型具有名为`comments`（路由参数名称的复数）的关系，可用于检索`Comment`模型。

<a name="restful-localizing-resource-uris"></a>
### 本地化资源 URI

默认情况下，`Route::resource`将使用英语动词和复数规则创建资源URI。如果需要对`create`、`edit`动作动词进行本地化，可以使用`Route::resourceVerbs`的方法。这可以在应用程序的`App\Providers\AppServiceProvider`中的`boot`方法的开头完成：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Route::resourceVerbs([
        'create' => 'crear',
        'edit' => 'editar',
    ]);
}
```

Laravel的复数支持[您可以根据需要配置多种不同的语言](/docs/{{version}}/localization#pluralization-language)。一旦动词和复数语言被定制，诸如`Route::resource('publicacion', PublicacionController::class)`的资源路由注册将产生以下URI：

```text
/publicacion/crear

/publicacion/{publicacion}/editar
```

<a name="restful-supplementing-resource-controllers"></a>
### 补充资源控制器

如果您需要向资源控制器添加除默认资源路由集之外的其他路由，您应该在调用`Route::resource`方法之前定义这些路由；否则，`resource`方法定义的路由可能会无意中优先于您的补充路由：

```php
use App\Http\Controllers\PhotoController;

Route::get('/photos/popular', [PhotoController::class, 'popular']);
Route::resource('photos', PhotoController::class);
```

> [!NOTE]
> 请记住让控制器保持专注。如果您发现自己经常需要典型资源操作集之外的方法，请考虑将控制器拆分为两个较小的控制器。

<a name="singleton-resource-controllers"></a>
### 单例资源控制器

有时，您的应用程序的资源可能只有一个实例。例如，用户的“个人资料”可以被编辑或更新，但一个用户不能拥有多个“个人资料”。同样，图像可以具有单个“缩略图”。这些资源称为“单例资源”，这意味着该资源可能存在且只有一个实例。在这些场景中，您可以注册一个“单例”资源控制器：

```php
use App\Http\Controllers\ProfileController;
use Illuminate\Support\Facades\Route;

Route::singleton('profile', ProfileController::class);
```

上面的单例资源定义将注册以下路由。正如您所看到的，“创建”路由没有为单例资源注册，并且注册的路由不接受标识符，因为可能只存在一个资源实例：

<div class="overflow-auto">

| 动词      | URI             | 行动 | 路由名称     |
| --------- | --------------- | ------ | -------------- |
| GET       | `/profile`      | 显示   | 个人资料显示   |
| GET       | `/profile/edit` | 编辑   | 个人资料.编辑   |
| 放置/修补 | `/profile`      | 更新 | 配置文件.更新 |

</div>

单例资源也可以嵌套在标准资源中：

```php
Route::singleton('photos.thumbnail', ThumbnailController::class);
```

在本例中，`photos`资源将接收所有[标准资源路由](#actions-handled-by-resource-controllers)；然而，`thumbnail`资源将是具有以下路由的单例资源：

<div class="overflow-auto">

| 动词      | URI                              | 行动 | 路由名称              |
| --------- | -------------------------------- | ------ | ----------------------- |
| GET       | `/photos/{photo}/thumbnail`      | 显示   | 照片.缩略图.显示   |
| GET       | `/photos/{photo}/thumbnail/edit` | 编辑   | 照片.缩略图.编辑   |
| 放置/修补 | `/photos/{photo}/thumbnail`      | 更新 | 照片.缩略图.更新 |

</div>

<a name="creatable-singleton-resources"></a>
#### 可创建的单例资源

有时，您可能希望为单例资源定义创建和存储路由。为此，您可以在注册单例资源路由时调用`creatable`方法：

```php
Route::singleton('photos.thumbnail', ThumbnailController::class)->creatable();
```

在此示例中，将注册以下路由。可以看到，对于可创建的单例资源，也会注册一条`DELETE`路由：

<div class="overflow-auto">

| 动词      | URI                                | 行动  | 路由名称               |
| --------- | ---------------------------------- | ------- | ------------------------ |
| GET       | `/photos/{photo}/thumbnail/create` | 创造  | 照片.缩略图.创建  |
| POST      | `/photos/{photo}/thumbnail`        | 存储后端   | 照片.缩略图.store   |
| GET       | `/photos/{photo}/thumbnail`        | 显示    | 照片.缩略图.显示    |
| GET       | `/photos/{photo}/thumbnail/edit`   | 编辑    | 照片.缩略图.编辑    |
| 放置/修补 | `/photos/{photo}/thumbnail`        | 更新  | 照片.缩略图.更新  |
| DELETE    | `/photos/{photo}/thumbnail`        | 摧毁 | 照片.缩略图.销毁 |

</div>

如果您希望Laravel为单例资源注册`DELETE`路由，但不注册创建或存储路由，则可以使用`destroyable`方法：

```php
Route::singleton(...)->destroyable();
```

<a name="api-singleton-resources"></a>
#### API 单例资源

`apiSingleton`方法可用于注册将通过API操作的单例资源，从而使`create`和`edit`路由变得不必要：

```php
Route::apiSingleton('profile', ProfileController::class);
```

当然，API单例资源也可能是`creatable`，它会为该资源注册`store`和`destroy`条路由：

```php
Route::apiSingleton('photos.thumbnail', ProfileController::class)->creatable();
```
<a name="middleware-and-resource-controllers"></a>
### 中间件和资源控制器

Laravel允许您使用`middleware`、`middlewareFor`和`withoutMiddlewareFor`方法将中间件分配给所有或仅特定的资源路由方法。这些方法提供了对将哪个中间件应用于每个资源操作的细粒度控制。

#### 将中间件应用于所有方法

您可以使用`middleware`方法将中间件分配给资源或单例资源路由生成的所有路由：

```php
Route::resource('users', UserController::class)
    ->middleware(['auth', 'verified']);

Route::singleton('profile', ProfileController::class)
    ->middleware('auth');
```

#### 将中间件应用于特定方法

您可以使用`middlewareFor`方法将中间件分配给给定资源控制器的一个或多个特定方法：

```php
Route::resource('users', UserController::class)
    ->middlewareFor('show', 'auth');

Route::apiResource('users', UserController::class)
    ->middlewareFor(['show', 'update'], 'auth');

Route::resource('users', UserController::class)
    ->middlewareFor('show', 'auth')
    ->middlewareFor('update', 'auth');

Route::apiResource('users', UserController::class)
    ->middlewareFor(['show', 'update'], ['auth', 'verified']);
```

`middlewareFor`方法也可以与单例和API单例资源控制器结合使用：

```php
Route::singleton('profile', ProfileController::class)
    ->middlewareFor('show', 'auth');

Route::apiSingleton('profile', ProfileController::class)
    ->middlewareFor(['show', 'update'], 'auth');
```

#### 从特定方法中排除中间件

您可以使用`withoutMiddlewareFor`方法将中间件从资源控制器的特定方法中排除：

```php
Route::middleware(['auth', 'verified', 'subscribed'])->group(function () {
    Route::resource('users', UserController::class)
        ->withoutMiddlewareFor('index', ['auth', 'verified'])
        ->withoutMiddlewareFor(['create', 'store'], 'verified')
        ->withoutMiddlewareFor('destroy', 'subscribed');
});
```

<a name="dependency-injection-and-controllers"></a>
## 依赖注入和控制器

<a name="constructor-injection"></a>
#### 构造函数注入

Laravel [服务容器](/docs/{{version}}/container)用于解析所有Laravel控制器。因此，您可以在其构造函数中键入控制器可能需要的任何依赖项。声明的依赖项将自动解析并注入到控制器实例中：

```php
<?php

namespace App\Http\Controllers;

use App\Repositories\UserRepository;

class UserController extends Controller
{
    /**
     * Create a new controller instance.
     */
    public function __construct(
        protected UserRepository $users,
    ) {}
}
```

<a name="method-injection"></a>
#### 方法注入

除了构造函数注入之外，您还可以类型提示对控制器方法的依赖关系。方法注入的一个常见用例是将`Illuminate\Http\Request`实例注入到控制器方法中：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class UserController extends Controller
{
    /**
     * Store a new user.
     */
    public function store(Request $request): RedirectResponse
    {
        $name = $request->name;

        // Store the user...

        return redirect('/users');
    }
}
```

如果您的控制器方法也需要来自路由参数的输入，请在其他依赖项之后列出您的路由参数。例如，如果您的路由定义如下：

```php
use App\Http\Controllers\UserController;

Route::put('/user/{id}', [UserController::class, 'update']);
```

您仍然可以通过定义控制器方法来键入提示`Illuminate\Http\Request`并访问`id`参数，如下所示：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class UserController extends Controller
{
    /**
     * Update the given user.
     */
    public function update(Request $request, string $id): RedirectResponse
    {
        // Update the user...

        return redirect('/users');
    }
}
```
