# Pennant

- [简介](#introduction)
- [安装](#installation)
- [配置](#configuration)
- [定义特征](#defining-features)
    - [基于类别的功能](#class-based-features)
- [检查功能](#checking-features)
    - [条件执行](#conditional-execution)
    - [`HasFeatures`trait](#the-has-features-trait)
    - [Blade 指令](#blade-directive)
    - [中间件](#middleware)
    - [拦截功能检查](#intercepting-feature-checks)
    - [内存缓存](#in-memory-cache)
- [适用范围](#scope)
    - [指定范围](#specifying-the-scope)
    - [全球范围](#global-scope)
    - [默认范围](#default-scope)
    - [可空范围](#nullable-scope)
    - [确定范围](#identifying-scope)
    - [序列化范围](#serializing-scope)
- [丰富的特征值](#rich-feature-values)
- [检索多个特征](#retrieving-multiple-features)
- [预加载](#eager-loading)
- [更新值](#updating-values)
    - [批量更新](#bulk-updates)
    - [清洗功能](#purging-features)
- [测试](#testing)
- [添加自定义Pennant驱动程序](#adding-custom-pennant-drivers)
    - [实施驱动程序](#implementing-the-driver)
    - [注册驱动程序](#registering-the-driver)
    - [外部定义特征](#defining-features-externally)
- [事件](#events)

<a name="introduction"></a>
## 简介

[Laravel Pennant](https://github.com/laravel/pennant)是一个简单且轻量级的功能标志包 - 没有多余的东西。功能标志使您能够自信地逐步推出新的应用程序功能、A/B 测试新的界面设计、补充基于主干的开发策略等等。

<a name="installation"></a>
## 安装

首先，使用Composer包管理器将Pennant安装到您的项目中：

```shell
composer require laravel/pennant
```

接下来，您应该使用`vendor:publish` Artisan命令发布Pennant配置和迁移文件：

```shell
php artisan vendor:publish --provider="Laravel\Pennant\PennantServiceProvider"
```

最后，您应该运行应用程序的数据库迁移。这将创建一个`features`表，Pennant用来为其`database`驱动程序提供动力：

```shell
php artisan migrate
```

<a name="configuration"></a>
## 配置

发布Pennant的资源后，其配置文件将位于`config/pennant.php`。该配置文件允许您指定Pennant将使用的默认存储机制来存储解析的功能标志值。

Pennant包括支持通过`array`驱动程序将已解析的特征标志值存储在内存数组中。或者，Pennant可以通过`database`驱动程序将解析的特征标志值持久存储在关系数据库中，这是Pennant使用的默认存储机制。

<a name="defining-features"></a>
## 定义特征

为了定义一个特征，你可以使用`Feature`门面提供的`define`方法。您将需要提供该功能的名称，以及将调用以解析该功能的初始值的闭包。

通常，功能是使用`Feature`门面在服务提供者中定义的。闭包将收到功能检查的“范围”。最常见的是，范围是当前经过身份验证的用户。在此示例中，我们将定义一个功能，用于向应用程序的用户逐步推出新的 API：

```php
<?php

namespace App\Providers;

use App\Models\User;
use Illuminate\Support\Lottery;
use Illuminate\Support\ServiceProvider;
use Laravel\Pennant\Feature;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Feature::define('new-api', fn (User $user) => match (true) {
            $user->isInternalTeamMember() => true,
            $user->isHighTrafficCustomer() => false,
            default => Lottery::odds(1 / 100),
        });
    }
}
```

如您所见，我们的功能有以下规则：

- 所有内部团队成员都应该使用新的 API。
- 任何高流量客户都不应该使用新的 API。
- 否则，该功能应以百分之一的活跃机会随机分配给用户。

第一次为给定用户检查`new-api`特征时，关闭的结果将由存储驱动程序存储。下次针对同一用户检查该功能时，将从存储中检索该值，并且不会调用闭包。

为了方便起见，如果一个特征定义只返回一个彩票，你可以完全省略闭包：

    Feature::define('site-redesign', Lottery::odds(1, 1000));

<a name="class-based-features"></a>
### 基于类别的功能

Pennant还允许您定义基于类的特征。与基于闭包的特征定义不同，不需要在服务提供者中注册基于类的特征。要创建基于类的特征，您可以调用`pennant:feature` Artisan命令。默认情况下，要素类将放置在您应用程序的`app/Features`目录中：

```shell
php artisan pennant:feature NewApi
```

编写要素类时，只需定义一个`resolve`方法，调用该方法即可解析给定范围内要素的初始值。同样，范围通常是当前经过身份验证的用户：

```php
<?php

namespace App\Features;

use App\Models\User;
use Illuminate\Support\Lottery;

class NewApi
{
    /**
     * Resolve the feature's initial value.
     */
    public function resolve(User $user): mixed
    {
        return match (true) {
            $user->isInternalTeamMember() => true,
            $user->isHighTrafficCustomer() => false,
            default => Lottery::odds(1 / 100),
        };
    }
}
```

如果您想手动解析基于类的功能实例，您可以调用`Feature`门面上的`instance`方法：

```php
use App\Features\NewApi;
use Laravel\Pennant\Feature;

$instance = Feature::instance(NewApi::class);
```

> [!NOTE]
> 要素类是通过[容器](/docs/{{version}}/container)解析的，因此您可以在需要时将依赖项注入到要素类的构造函数中。

#### 自定义存储的功能名称

默认情况下，Pennant将存储要素类的完全限定类名称。如果您希望将存储的要素名称与应用程序的内部结构解耦，可以在要素类上添加`Name`属性。该属性的值将存储在类名的位置：

```php
<?php

namespace App\Features;

use Laravel\Pennant\Attributes\Name;

#[Name('new-api')]
class NewApi
{
    // ...
}
```

<a name="checking-features"></a>
## 检查功能

要确定某个功能是否处于活动状态，您可以在`Feature`门面上使用`active`方法。默认情况下，会根据当前经过身份验证的用户检查功能：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Laravel\Pennant\Feature;

class PodcastController
{
    /**
     * Display a listing of the resource.
     */
    public function index(Request $request): Response
    {
        return Feature::active('new-api')
            ? $this->resolveNewApiResponse($request)
            : $this->resolveLegacyApiResponse($request);
    }

    // ...
}
```

虽然默认情况下会针对当前经过身份验证的用户检查功能，但您可以轻松地针对其他用户或[范围](#scope)检查该功能。为此，请使用`Feature`门面提供的`for`方法：

```php
return Feature::for($user)->active('new-api')
    ? $this->resolveNewApiResponse($request)
    : $this->resolveLegacyApiResponse($request);
```

Pennant还提供了一些额外的便捷方法，在确定某个功能是否处于活动状态时可能会很有用：

```php
// Determine if all of the given features are active...
Feature::allAreActive(['new-api', 'site-redesign']);

// Determine if any of the given features are active...
Feature::someAreActive(['new-api', 'site-redesign']);

// Determine if a feature is inactive...
Feature::inactive('new-api');

// Determine if all of the given features are inactive...
Feature::allAreInactive(['new-api', 'site-redesign']);

// Determine if any of the given features are inactive...
Feature::someAreInactive(['new-api', 'site-redesign']);
```

> [!NOTE]
> 当在 HTTP 上下文之外使用Pennant时，例如在Artisan命令或队列任务中，您通常应该[明确指定功能的范围](#specifying-the-scope)。或者，您可以定义一个[默认范围](#default-scope)来考虑经过身份验证的 HTTP 上下文和未经身份验证的上下文。

<a name="checking-class-based-features"></a>
#### 检查基于类的功能

对于基于类的功能，您应该在检查功能时提供类名称：

```php
<?php

namespace App\Http\Controllers;

use App\Features\NewApi;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Laravel\Pennant\Feature;

class PodcastController
{
    /**
     * Display a listing of the resource.
     */
    public function index(Request $request): Response
    {
        return Feature::active(NewApi::class)
            ? $this->resolveNewApiResponse($request)
            : $this->resolveLegacyApiResponse($request);
    }

    // ...
}
```

<a name="conditional-execution"></a>
### 条件执行

如果某个功能处于活动状态，`when`方法可用于流畅地执行给定的闭包。此外，如果该功能处于非活动状态，可以提供第二个闭包并将执行该闭包：

```php
<?php

namespace App\Http\Controllers;

use App\Features\NewApi;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Laravel\Pennant\Feature;

class PodcastController
{
    /**
     * Display a listing of the resource.
     */
    public function index(Request $request): Response
    {
        return Feature::when(NewApi::class,
            fn () => $this->resolveNewApiResponse($request),
            fn () => $this->resolveLegacyApiResponse($request),
        );
    }

    // ...
}
```

`unless`方法与`when`方法相反，如果该功能处于非活动状态，则执行第一个闭包：

```php
return Feature::unless(NewApi::class,
    fn () => $this->resolveLegacyApiResponse($request),
    fn () => $this->resolveNewApiResponse($request),
);
```

<a name="the-has-features-trait"></a>
### `HasFeatures`trait

Pennant的`HasFeatures`trait可以添加到应用程序的`User`模型（或任何其他具有trait的模型）中，以提供直接从模型检查trait的流畅、便捷的方法：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Laravel\Pennant\Concerns\HasFeatures;

class User extends Authenticatable
{
    use HasFeatures;

    // ...
}
```

一旦trait被添加到你的模型中，你可以通过调用`features`方法轻松检查trait：

```php
if ($user->features()->active('new-api')) {
    // ...
}
```

当然，`features`方法提供了许多其他方便的方法来与功能交互：

```php
// Values...
$value = $user->features()->value('purchase-button');
$values = $user->features()->values(['new-api', 'purchase-button']);

// State...
$user->features()->active('new-api');
$user->features()->allAreActive(['new-api', 'server-api']);
$user->features()->someAreActive(['new-api', 'server-api']);

$user->features()->inactive('new-api');
$user->features()->allAreInactive(['new-api', 'server-api']);
$user->features()->someAreInactive(['new-api', 'server-api']);

// Conditional execution...
$user->features()->when('new-api',
    fn () => /* ... */,
    fn () => /* ... */,
);

$user->features()->unless('new-api',
    fn () => /* ... */,
    fn () => /* ... */,
);
```

<a name="blade-directive"></a>
### Blade 指令

为了使检查Blade中的功能成为一种无缝体验，Pennant提供了`@feature`和`@featureany`指令：

```blade
@feature('site-redesign')
    <!-- 'site-redesign' is active -->
@else
    <!-- 'site-redesign' is inactive -->
@endfeature

@featureany(['site-redesign', 'beta'])
    <!-- 'site-redesign' or `beta` is active -->
@endfeatureany
```

<a name="middleware"></a>
### 中间件

Pennant还包括[中间件](/docs/{{version}}/middleware)，可用于在调用路由之前验证当前经过身份验证的用户是否有权访问某个功能。您可以将中间件分配给路由并指定访问该路由所需的功能。如果任何指定功能对于当前经过身份验证的用户处于非活动状态，则路由将返回`400 Bad Request` HTTP 响应。多个特征可以传递给静态`using`方法。

```php
use Illuminate\Support\Facades\Route;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;

Route::get('/api/servers', function () {
    // ...
})->middleware(EnsureFeaturesAreActive::using('new-api', 'servers-api'));
```

<a name="customizing-the-response"></a>
#### 自定义响应

如果您想自定义当列出的功能之一处于非活动状态时中间件返回的响应，您可以使用`EnsureFeaturesAreActive`中间件提供的`whenInactive`方法。通常，应在应用程序的服务提供商之一的`boot`方法中调用此方法：

```php
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    EnsureFeaturesAreActive::whenInactive(
        function (Request $request, array $features) {
            return new Response(status: 403);
        }
    );

    // ...
}
```

<a name="intercepting-feature-checks"></a>
### 拦截功能检查

有时，在检索给定特征的存储值之前执行一些内存中检查可能很有用。想象一下，您正在功能标志后面开发一个新的 API，并且希望能够禁用新的 API，而不会丢失存储中任何已解析的功能值。如果您发现新 API 中存在错误，您可以轻松地为除内部团队成员之外的所有人禁用它，修复错误，然后为之前有权访问该功能的用户重新启用新 API。

可以用[基于类的特征](#class-based-features) `before`的方法来实现。如果存在，`before`方法始终在从存储中检索值之前在内存中运行。如果从该方法返回非`null`值，则在请求期间将使用该值代替该功能的存储值：

```php
<?php

namespace App\Features;

use App\Models\User;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Lottery;

class NewApi
{
    /**
     * Run an always-in-memory check before the stored value is retrieved.
     */
    public function before(User $user): mixed
    {
        if (Config::get('features.new-api.disabled')) {
            return $user->isInternalTeamMember();
        }
    }

    /**
     * Resolve the feature's initial value.
     */
    public function resolve(User $user): mixed
    {
        return match (true) {
            $user->isInternalTeamMember() => true,
            $user->isHighTrafficCustomer() => false,
            default => Lottery::odds(1 / 100),
        };
    }
}
```

您还可以使用此功能来安排之前在功能标志后面的功能的全局部署：

```php
<?php

namespace App\Features;

use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Config;

class NewApi
{
    /**
     * Run an always-in-memory check before the stored value is retrieved.
     */
    public function before(User $user): mixed
    {
        if (Config::get('features.new-api.disabled')) {
            return $user->isInternalTeamMember();
        }

        if (Carbon::parse(Config::get('features.new-api.rollout-date'))->isPast()) {
            return true;
        }
    }

    // ...
}
```

<a name="in-memory-cache"></a>
### 内存缓存

当检查一个特征时，Pennant将创建结果的内存缓存。如果您使用`database`驱动程序，这意味着在单个请求中重新检查相同的功能标志将不会触发额外的数据库查询。这也确保了该功能在请求期间具有一致的结果。

如果需要手动刷新内存缓存，可以使用`Feature`门面提供的`flushCache`方法：

```php
Feature::flushCache();
```

<a name="scope"></a>
## 适用范围

<a name="specifying-the-scope"></a>
### 指定范围

正如所讨论的，通常会根据当前经过身份验证的用户来检查功能。然而，这可能并不总是适合您的需求。因此，可以通过`Feature`门面的`for`方法指定您想要检查给定功能的范围：

```php
return Feature::for($user)->active('new-api')
    ? $this->resolveNewApiResponse($request)
    : $this->resolveLegacyApiResponse($request);
```

当然，特征范围并不局限于“用户”。想象一下，您已经构建了一种新的计费体验，并将其推广给整个团队而不是个人用户。也许您希望最老的团队比新团队的推出速度更慢。您的特征分辨率闭包可能如下所示：

```php
use App\Models\Team;
use Illuminate\Support\Carbon;
use Illuminate\Support\Lottery;
use Laravel\Pennant\Feature;

Feature::define('billing-v2', function (Team $team) {
    if ($team->created_at->isAfter(new Carbon('1st Jan, 2023'))) {
        return true;
    }

    if ($team->created_at->isAfter(new Carbon('1st Jan, 2019'))) {
        return Lottery::odds(1 / 100);
    }

    return Lottery::odds(1 / 1000);
});
```

你会注意到我们定义的闭包并不期望一个`User`，而是期望一个`Team`模型。要确定此功能是否对用户团队有效，您应该将团队传递给`Feature`门面提供的`for`方法：

```php
if (Feature::for($user->team)->active('billing-v2')) {
    return redirect('/billing/v2');
}

// ...
```

<a name="global-scope"></a>
### 全球范围

要使用全局范围检查或与功能交互，无论配置的默认范围解析器如何，请使用`globally`方法。这对于应用程序范围的功能标志非常有用，例如暂时启用维护行为或向每个用户推出功能：

```php
Feature::globally()->active('new-api');

Feature::globally()->activate('new-api');
```

<a name="default-scope"></a>
### 默认范围

还可以自定义用于检查功能的默认范围Pennant。例如，也许您的所有功能都会针对当前经过身份验证的用户团队而不是用户进行检查。您不必每次检查功能时都调用`Feature::for($user->team)`，您可以将团队指定为默认范围。通常，这应该在应用程序的服务提供商之一中完成：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Auth;
use Illuminate\Support\ServiceProvider;
use Laravel\Pennant\Feature;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Feature::resolveScopeUsing(fn ($driver) => Auth::user()?->team);

        // ...
    }
}
```

如果没有通过`for`方法明确提供范围，则功能检查现在将使用当前经过身份验证的用户团队作为默认范围：

```php
Feature::active('billing-v2');

// Is now equivalent to...

Feature::for($user->team)->active('billing-v2');
```

<a name="nullable-scope"></a>
### 可空范围

如果您在检查功能时提供的范围是`null`，并且该功能的定义不支持通过可空类型或在联合类型中包含`null`来支持`null`，则Pennant将自动返回`false`作为功能的结果值。

因此，如果您传递给某个功能的范围可能是`null`，并且您希望调用该功能的值解析器，则应该在功能的定义中考虑到这一点。如果您检查Artisan命令、队列任务或未经身份验证的路由中的功能，则可能会出现`null`范围。由于这些上下文中通常没有经过身份验证的用户，因此默认范围将为`null`。

如果您并不总是[明确指定您的功能范围](#specifying-the-scope)，那么您应该确保范围的类型是“可为空”并在功能定义逻辑中处理`null`范围值：

```php
use App\Models\User;
use Illuminate\Support\Lottery;
use Laravel\Pennant\Feature;

Feature::define('new-api', fn (User $user) => match (true) {// [tl! remove]
Feature::define('new-api', fn (User|null $user) => match (true) {// [tl! add]
    $user === null => true,// [tl! add]
    $user->isInternalTeamMember() => true,
    $user->isHighTrafficCustomer() => false,
    default => Lottery::odds(1 / 100),
});
```

<a name="identifying-scope"></a>
### 确定范围

Pennant的内置`array`和`database`存储驱动程序知道如何正确存储所有PHP数据类型以及Eloquent模型的范围标识符。但是，如果您的应用程序使用第三方Pennant驱动程序，该驱动程序可能不知道如何在您的应用程序中正确存储Eloquent模型或其他自定义类型的标识符。

鉴于此，Pennant允许您通过在应用程序中用作Pennant范围的对象上实现`FeatureScopeable`约定来格式化范围值以进行存储。

例如，假设您在单个应用程序中使用两个不同的功能驱动程序：内置`database`驱动程序和第三方“Flag Rocket”驱动程序。 “Flag Rocket”驱动不知道如何正确存放Eloquent模型。相反，它需要一个`FlagRocketUser`实例。通过实现`FeatureScopeable`契约定义的`toFeatureIdentifier`，我们可以自定义为我们的应用程序使用的每个驱动程序提供的可存储范围值：

```php
<?php

namespace App\Models;

use FlagRocket\FlagRocketUser;
use Illuminate\Database\Eloquent\Model;
use Laravel\Pennant\Contracts\FeatureScopeable;

class User extends Model implements FeatureScopeable
{
    /**
     * Cast the object to a feature scope identifier for the given driver.
     */
    public function toFeatureIdentifier(string $driver): mixed
    {
        return match($driver) {
            'database' => $this,
            'flag-rocket' => FlagRocketUser::fromId($this->flag_rocket_id),
        };
    }
}
```

<a name="serializing-scope"></a>
### 序列化范围

默认情况下，在存储与Eloquent模型关联的特征时，Pennant将使用完全限定的类名。如果您已经在使用[Eloquent 变形贴图](/docs/{{version}}/eloquent-relationships#custom-polymorphic-types)，您可以选择让Pennant也使用变形贴图来将存储的功能与您的应用程序结构分离。

为此，在服务提供者中定义Eloquent变形贴图后，您可以调用`Feature`门面的`useMorphMap`方法：

```php
use Illuminate\Database\Eloquent\Relations\Relation;
use Laravel\Pennant\Feature;

Relation::enforceMorphMap([
    'post' => 'App\Models\Post',
    'video' => 'App\Models\Video',
]);

Feature::useMorphMap();
```

<a name="rich-feature-values"></a>
## 丰富的特征值

到目前为止，我们主要将特征显示为二进制状态，这意味着它们要么是“活动”，要么是“非活动”，但是Pennant也允许您存储丰富的值。

例如，假设您正在为应用程序的“立即购买”按钮测试三种新颜色。您可以返回一个字符串，而不是从特征定义中返回`true`或`false`：

```php
use Illuminate\Support\Arr;
use Laravel\Pennant\Feature;

Feature::define('purchase-button', fn (User $user) => Arr::random([
    'blue-sapphire',
    'seafoam-green',
    'tart-orange',
]));
```

您可以使用`value`方法检索`purchase-button`特征的值：

```php
$color = Feature::value('purchase-button');
```

Pennant包含的Blade指令还可以轻松根据功能的当前值有条件地渲染内容：

```blade
@feature('purchase-button', 'blue-sapphire')
    <!-- 'blue-sapphire' is active -->
@elsefeature('purchase-button', 'seafoam-green')
    <!-- 'seafoam-green' is active -->
@elsefeature('purchase-button', 'tart-orange')
    <!-- 'tart-orange' is active -->
@endfeature
```

> [!NOTE]
> 当使用丰富的值时，重要的是要知道当一个特征具有除`false`以外的任何值时，该特征被认为是“活跃的”。

当调用[有条件`when`](#conditional-execution)方法时，特征的丰富值将提供给第一个闭包：

```php
Feature::when('purchase-button',
    fn ($color) => /* ... */,
    fn () => /* ... */,
);
```

同样，当调用条件`unless`方法时，特征的丰富值将提供给可选的第二个闭包：

```php
Feature::unless('purchase-button',
    fn () => /* ... */,
    fn ($color) => /* ... */,
);
```

<a name="retrieving-multiple-features"></a>
## 检索多个特征

`values`方法允许检索给定范围内的多个特征：

```php
Feature::values(['billing-v2', 'purchase-button']);

// [
//     'billing-v2' => false,
//     'purchase-button' => 'blue-sapphire',
// ]
```

或者，您可以使用`all`方法检索给定范围内所有已定义特征的值：

```php
Feature::all();

// [
//     'billing-v2' => false,
//     'purchase-button' => 'blue-sapphire',
//     'site-redesign' => true,
// ]
```

然而，基于类的特征是动态注册的，并且在被显式检查之前不被Pennant所知。这意味着如果在当前请求期间尚未检查应用程序的基于类的功能，则它们可能不会出现在`all`方法返回的结果中。

如果您想确保使用`all`方法时始终包含要素类，则可以使用Pennant的要素发现功能。首先，在应用程序的服务提供者之一中调用`discover`方法：

```php
<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use Laravel\Pennant\Feature;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Feature::discover();

        // ...
    }
}
```

`discover`方法将在应用程序的`app/Features`目录中注册所有要素类。现在，`all`方法将在其结果中包含这些类，无论它们在当前请求期间是否已被检查：

```php
Feature::all();

// [
//     'App\Features\NewApi' => true,
//     'billing-v2' => false,
//     'purchase-button' => 'blue-sapphire',
//     'site-redesign' => true,
// ]
```

<a name="eager-loading"></a>
## 预加载

尽管Pennant为单个请求保留所有已解析特征的内存缓存，但仍然可能遇到性能问题。为了缓解这个问题，Pennant提供了预加载特征值的能力。

为了说明这一点，假设我们正在检查循环中某个功能是否处于活动状态：

```php
use Laravel\Pennant\Feature;

foreach ($users as $user) {
    if (Feature::for($user)->active('notifications-beta')) {
        $user->notify(new RegistrationSuccess);
    }
}
```

假设我们使用数据库驱动程序，此代码将为循环中的每个用户执行数据库查询 - 可能执行数百个查询。然而，使用Pennant的`load`方法，我们可以通过预先加载用户或范围集合的特征值来消除这个潜在的性能瓶颈：

```php
Feature::for($users)->load(['notifications-beta']);

foreach ($users as $user) {
    if (Feature::for($user)->active('notifications-beta')) {
        $user->notify(new RegistrationSuccess);
    }
}
```

要仅在尚未加载特征值时加载特征值，可以使用`loadMissing`方法：

```php
Feature::for($users)->loadMissing([
    'new-api',
    'purchase-button',
    'notifications-beta',
]);
```

您可以使用`loadAll`方法加载所有定义的特征：

```php
Feature::for($users)->loadAll();
```

<a name="updating-values"></a>
## 更新值

当第一次解析某个特征的值时，底层驱动程序会将结果存储在存储中。这通常是确保用户跨请求获得一致体验所必需的。但是，有时您可能需要手动更新该功能的存储值。

为此，您可以使用`activate`和`deactivate`方法来“打开”或“关闭”功能：

```php
use Laravel\Pennant\Feature;

// Activate the feature for the default scope...
Feature::activate('new-api');

// Deactivate the feature for the given scope...
Feature::for($user->team)->deactivate('billing-v2');
```

还可以通过为`activate`方法提供第二个参数来手动设置特征的丰富值：

```php
Feature::activate('purchase-button', 'seafoam-green');
```

要指示Pennant忘记某个特征的存储值，可以使用`forget`方法。当再次检查该特征时，Pennant将从其特征定义中解析该特征的值：

```php
Feature::forget('purchase-button');
```

<a name="bulk-updates"></a>
### 批量更新

要批量更新存储的特征值，可以使用`activateForEveryone`和`deactivateForEveryone`方法。

例如，假设您现在对`new-api`功能的稳定性充满信心，并为您的结帐流程找到了最佳的`'purchase-button'`颜色 - 您可以相应地更新所有用户的存储值：

```php
use Laravel\Pennant\Feature;

Feature::activateForEveryone('new-api');

Feature::activateForEveryone('purchase-button', 'seafoam-green');
```

或者，您可以为所有用户停用该功能：

```php
Feature::deactivateForEveryone('new-api');
```

> [!NOTE]
> 这只会更新Pennant的存储驱动程序存储的已解析特征值。您还需要更新应用程序中的功能定义。

<a name="purging-features"></a>
### 清洗功能

有时，从存储中清除整个功能可能很有用。如果您已从应用程序中删除了该功能，或者您已对该功能的定义进行了调整并希望向所有用户推出，则通常需要执行此操作。

您可以使用`purge`方法删除某个特征的所有存储值：

```php
// Purging a single feature...
Feature::purge('new-api');

// Purging multiple features...
Feature::purge(['new-api', 'purchase-button']);
```

如果你想从存储中清除_所有_特征，你可以调用不带任何参数的`purge`方法：

```php
Feature::purge();
```

由于清除功能作为应用程序部署管道的一部分非常有用，因此Pennant包含`pennant:purge` Artisan命令，该命令将从存储中清除提供的功能：

```shell
php artisan pennant:purge new-api

php artisan pennant:purge new-api purchase-button
```

还可以清除除给定功能列表中的功能之外的所有功能。例如，假设您想要清除所有功能，但在存储中保留“new-api”和“purchase-button”功能的值。为此，您可以将这些功能名称传递给`--except`选项：

```shell
php artisan pennant:purge --except=new-api --except=purchase-button
```

为了方便起见，`pennant:purge`命令还支持`--except-registered`标志。该标志表示除了那些在服务提供者中明确注册的功能之外的所有功能都应该被清除：

```shell
php artisan pennant:purge --except-registered
```

<a name="testing"></a>
## 测试

当测试与功能标志交互的代码时，在测试中控制功能标志的返回值的最简单方法是简单地重新定义功能。例如，假设您的应用程序的服务提供商之一定义了以下功能：

```php
use Illuminate\Support\Arr;
use Laravel\Pennant\Feature;

Feature::define('purchase-button', fn () => Arr::random([
    'blue-sapphire',
    'seafoam-green',
    'tart-orange',
]));
```

要在测试中修改该功能的返回值，您可以在测试开始时重新定义该功能。即使服务提供商中仍然存在`Arr::random()`实现，以下测试始终会通过：

```php tab=Pest
use Laravel\Pennant\Feature;

test('it can control feature values', function () {
    Feature::define('purchase-button', 'seafoam-green');

    expect(Feature::value('purchase-button'))->toBe('seafoam-green');
});
```

```php tab=PHPUnit
use Laravel\Pennant\Feature;

public function test_it_can_control_feature_values()
{
    Feature::define('purchase-button', 'seafoam-green');

    $this->assertSame('seafoam-green', Feature::value('purchase-button'));
}
```

相同的方法可用于基于类的特征：

```php tab=Pest
use Laravel\Pennant\Feature;

test('it can control feature values', function () {
    Feature::define(NewApi::class, true);

    expect(Feature::value(NewApi::class))->toBeTrue();
});
```

```php tab=PHPUnit
use App\Features\NewApi;
use Laravel\Pennant\Feature;

public function test_it_can_control_feature_values()
{
    Feature::define(NewApi::class, true);

    $this->assertTrue(Feature::value(NewApi::class));
}
```

如果您的功能返回`Lottery`实例，则有一些有用的[可用的测试辅助工具](/docs/{{version}}/helpers#testing-lotteries)。

<a name="store-configuration"></a>
#### 存储后端配置

您可以通过在应用程序的`phpunit.xml`文件中定义`PENNANT_STORE`环境变量来配置Pennant在测试期间将使用的存储：

```xml
<?xml version="1.0" encoding="UTF-8"?>
<phpunit colors="true">
    <!-- ... -->
    <php>
        <env name="PENNANT_STORE" value="array"/>
        <!-- ... -->
    </php>
</phpunit>
```

<a name="adding-custom-pennant-drivers"></a>
## 添加自定义Pennant驱动程序

<a name="implementing-the-driver"></a>
#### 实施驱动程序

如果Pennant现有的存储驱动程序都不适合您的应用程序的需要，您可以编写自己的存储驱动程序。您的自定义驱动程序应该实现`Laravel\Pennant\Contracts\Driver`接口：

```php
<?php

namespace App\Extensions;

use Laravel\Pennant\Contracts\Driver;

class RedisFeatureDriver implements Driver
{
    public function define(string $feature, callable $resolver): void {}
    public function defined(): array {}
    public function getAll(array $features): array {}
    public function get(string $feature, mixed $scope): mixed {}
    public function set(string $feature, mixed $scope, mixed $value): void {}
    public function setForAllScopes(string $feature, mixed $value): void {}
    public function delete(string $feature, mixed $scope): void {}
    public function purge(array|null $features): void {}
}
```

现在，我们只需要使用 Redis 连接来实现这些方法。有关如何实现这些方法的示例，请查看[Pennant 源代码](https://github.com/laravel/pennant/blob/1.x/src/Drivers/DatabaseDriver.php)中的`Laravel\Pennant\Drivers\DatabaseDriver`

> [!NOTE]
> Laravel不附带包含您的扩展的目录。您可以随意将它们放置在您喜欢的任何地方。在这个例子中，我们创建了一个`Extensions`目录来存放`RedisFeatureDriver`。

<a name="registering-the-driver"></a>
#### 注册驱动程序

一旦你的驱动程序被实现，你就可以用Laravel注册它。要向Pennant添加额外的驱动程序，可以使用`Feature`门面提供的`extend`方法。您应该从应用程序之一的[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用`extend`方法：

```php
<?php

namespace App\Providers;

use App\Extensions\RedisFeatureDriver;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\ServiceProvider;
use Laravel\Pennant\Feature;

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
        Feature::extend('redis', function (Application $app) {
            return new RedisFeatureDriver($app->make('redis'), $app->make('events'), []);
        });
    }
}
```

驱动程序注册完成后，您可以在应用程序的`config/pennant.php`配置文件中使用`redis`驱动程序：

```php
'stores' => [

    'redis' => [
        'driver' => 'redis',
        'connection' => null,
    ],

    // ...

],
```

<a name="defining-features-externally"></a>
### 外部定义特征

如果您的驱动程序是第三方功能标志平台的包装器，您可能会在平台上定义功能，而不是使用Pennant的`Feature::define`方法。如果是这种情况，您的自定义驱动程序还应该实现`Laravel\Pennant\Contracts\DefinesFeaturesExternally`接口：

```php
<?php

namespace App\Extensions;

use Laravel\Pennant\Contracts\Driver;
use Laravel\Pennant\Contracts\DefinesFeaturesExternally;

class FeatureFlagServiceDriver implements Driver, DefinesFeaturesExternally
{
    /**
     * Get the features defined for the given scope.
     */
    public function definedFeaturesForScope(mixed $scope): array {}

    /* ... */
}
```

`definedFeaturesForScope`方法应该返回为提供的范围定义的功能名称列表。

<a name="events"></a>
## 事件

Pennant调度各种事件，这些事件在跟踪整个应用程序中的功能标志时非常有用。

### `Laravel\Pennant\Events\FeatureRetrieved`

每当出现[功能已检查](#checking-features)时就会调度此事件。此事件对于针对整个应用程序中功能标志的使用情况创建和跟踪指标可能很有用。

### `Laravel\Pennant\Events\FeatureResolved`

第一次解析特定范围内的功能值时调度此事件。

### `Laravel\Pennant\Events\UnknownFeatureResolved`

第一次解决特定范围的未知功能时调度此事件。如果您打算删除功能标志但不小心在整个应用程序中留下了对其的杂散引用，则监听此事件可能会很有用：

```php
<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Log;
use Laravel\Pennant\Events\UnknownFeatureResolved;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Event::listen(function (UnknownFeatureResolved $event) {
            Log::error("Resolving unknown feature [{$event->feature}].");
        });
    }
}
```

### `Laravel\Pennant\Events\DynamicallyRegisteringFeatureClass`

当在请求期间第一次动态检查[基于类的特征](#class-based-features)时调度此事件。

### `Laravel\Pennant\Events\UnexpectedNullScopeEncountered`

当`null`范围传递到[不支持空值](#nullable-scope)的功能定义时，将调度此事件。

这种情况会得到妥善处理，该功能将返回`false`。但是，如果您想选择退出此功能的默认优雅行为，您可以在应用程序的`AppServiceProvider`的`boot`方法中注册此事件的监听器：

```php
use Illuminate\Support\Facades\Log;
use Laravel\Pennant\Events\UnexpectedNullScopeEncountered;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(UnexpectedNullScopeEncountered::class, fn () => abort(500));
}
```

### `Laravel\Pennant\Events\FeatureUpdated`

当更新范围的功能时，通常通过调用`activate`或`deactivate`来调度此事件。

### `Laravel\Pennant\Events\FeatureUpdatedForAllScopes`

当更新所有范围的功能时，通常通过调用`activateForEveryone`或`deactivateForEveryone`来调度此事件。

### `Laravel\Pennant\Events\FeatureDeleted`

当删除范围内的功能时，通常通过调用`forget`来调度此事件。

### `Laravel\Pennant\Events\FeaturesPurged`

清除特定功能时调度此事件。

### `Laravel\Pennant\Events\AllFeaturesPurged`

清除所有功能时将调度此事件。
