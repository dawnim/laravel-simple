# 服务容器

- [简介](#introduction)
    - [零配置分辨率](#zero-configuration-resolution)
    - [何时使用容器](#when-to-use-the-container)
- [装订](#binding)
    - [装订基础知识](#binding-basics)
    - [将接口绑定到实现](#binding-interfaces-to-implementations)
    - [上下文绑定](#contextual-binding)
    - [上下文属性](#contextual-attributes)
    - [绑定基元](#binding-primitives)
    - [绑定类型变量](#binding-typed-variadics)
    - [标记](#tagging)
    - [扩展绑定](#extending-bindings)
- [解决](#resolving)
    - [制作方法](#the-make-method)
    - [自动注射](#automatic-injection)
- [方法调用和注入](#method-invocation-and-injection)
- [集装箱事件](#container-events)
    - [重新绑定](#rebinding)
- [PSR-11](#psr-11)

<a name="introduction"></a>
## 简介

Laravel服务容器是管理类依赖和执行依赖注入的强大工具。依赖注入是一个奇特的短语，本质上意味着：类依赖项通过构造函数或在某些情况下通过“setter”方法“注入”到类中。

让我们看一个简单的例子：

```php
<?php

namespace App\Http\Controllers;

use App\Services\AppleMusic;
use Illuminate\View\View;

class PodcastController extends Controller
{
    /**
     * Create a new controller instance.
     */
    public function __construct(
        protected AppleMusic $apple,
    ) {}

    /**
     * Show information about the given podcast.
     */
    public function show(string $id): View
    {
        return view('podcasts.show', [
            'podcast' => $this->apple->findPodcast($id)
        ]);
    }
}
```

在本例中，`PodcastController`需要从 Apple Music 等数据源检索播客。因此，我们将**注入**一个能够检索播客的服务。由于服务被注入，我们可以在测试我们的应用程序时轻松地“模拟”或创建`AppleMusic`服务的虚拟实现。

深入了解Laravel服务容器对于构建强大的大型应用程序以及为Laravel核心本身做出贡献至关重要。

<a name="zero-configuration-resolution"></a>
### 零配置分辨率

如果一个类没有依赖项或仅依赖于其他具体类（而不是接口），则不需要指示容器如何解析该类。例如，您可以将以下代码放入`routes/web.php`文件中：

```php
<?php

class Service
{
    // ...
}

Route::get('/', function (Service $service) {
    dd($service::class);
});
```

在此示例中，点击应用程序的`/`路由将自动解析`Service`类并将其注入到您的路由处理函数中。这正在改变游戏规则。这意味着您可以开发应用程序并利用依赖项注入，而不必担心臃肿的配置文件。

值得庆幸的是，您在构建Laravel应用程序时将编写的许多类会自动通过容器接收其依赖项，包括[控制器](/docs/{{version}}/controllers)、[事件监听器](/docs/{{version}}/events)、[中间件](/docs/{{version}}/middleware)等。另外，您可以在[队列任务](/docs/{{version}}/queues)的`handle`方法中键入提示依赖关系。一旦您尝到了自动和零配置依赖注入的强大功能，就感觉没有它就不可能进行开发。

<a name="when-to-use-the-container"></a>
### 何时使用容器

由于零配置分辨率，您通常会键入提示对路由、控制器、事件监听器和其他地方的依赖关系，而无需手动与容器交互。例如，您可以在路由定义中键入提示`Illuminate\Http\Request`对象，以便您可以轻松访问当前请求。尽管我们不需要与容器交互来编写此代码，但它正在幕后管理这些依赖项的注入：

```php
use Illuminate\Http\Request;

Route::get('/', function (Request $request) {
    // ...
});
```

在许多情况下，借助自动依赖项注入和[外墙](/docs/{{version}}/facades)，您可以构建Laravel应用程序，而无需**永远**手动绑定或解析容器中的任何内容。 **那么，您什么时候会手动与容器交互？** 让我们检查两种情况。

首先，如果您编写一个实现接口的类，并且希望在路由或类构造函数上类型提示该接口，则必须[告诉容器如何解析该接口](#binding-interfaces-to-implementations)。其次，如果您[写一个Laravel包](/docs/{{version}}/packages)打算与其他Laravel开发人员共享，您可能需要将包的服务绑定到容器中。

<a name="binding"></a>
## 装订

<a name="binding-basics"></a>
### 装订基础知识

<a name="simple-bindings"></a>
#### 简单绑定

几乎所有服务容器绑定都将在[服务提供商](/docs/{{version}}/providers)内注册，因此大多数示例将演示在该上下文中使用容器。

在服务提供商内，您始终可以通过`$this->app`属性访问容器。我们可以使用`bind`方法注册一个绑定，传递我们希望注册的类或接口名称以及返回该类实例的闭包：

```php
use App\Services\Transistor;
use App\Services\PodcastParser;
use Illuminate\Contracts\Foundation\Application;

$this->app->bind(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

请注意，我们接收容器本身作为解析器的参数。然后我们可以使用容器来解决我们正在构建的对象的子依赖关系。

如前所述，您通常会与服务提供商内的容器进行交互；但是，如果您想与服务提供商之外的容器进行交互，您可以通过`App` [门面](/docs/{{version}}/facades)来实现：

```php
use App\Services\Transistor;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\Facades\App;

App::bind(Transistor::class, function (Application $app) {
    // ...
});
```

仅当尚未为给定类型注册绑定时，您才可以使用`bindIf`方法来注册容器绑定：

```php
$this->app->bindIf(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

为了方便起见，您可以省略提供您希望注册为单独参数的类或接口名称，而是允许Laravel从您提供给`bind`方法的闭包的返回类型推断类型：

```php
App::bind(function (Application $app): Transistor {
    return new Transistor($app->make(PodcastParser::class));
});
```

> [!NOTE]
> 如果类不依赖于任何接口，则无需将类绑定到容器中。容器不需要被告知如何构建这些对象，因为它可以使用反射自动解析这些对象。

<a name="binding-a-singleton"></a>
#### 绑定单例

`singleton`方法将一个类或接口绑定到容器中，该容器只应解析一次。一旦解析了单例绑定，后续调用容器时将返回相同的对象实例：

```php
use App\Services\Transistor;
use App\Services\PodcastParser;
use Illuminate\Contracts\Foundation\Application;

$this->app->singleton(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

仅当尚未为给定类型注册绑定时，您才可以使用`singletonIf`方法来注册单例容器绑定：

```php
$this->app->singletonIf(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

<a name="singleton-attribute"></a>
#### 单例属性

或者，你可以用`#[Singleton]`属性标记一个接口或类，以指示容器它应该被解析一次：

```php
<?php

namespace App\Services;

use Illuminate\Container\Attributes\Singleton;

#[Singleton]
class Transistor
{
    // ...
}
```

<a name="binding-scoped"></a>
#### 绑定作用域单例

`scoped`方法将一个类或接口绑定到容器中，在给定的Laravel请求/任务生命周期内只能解析一次。虽然此方法与`singleton`方法类似，但每当Laravel应用程序开始新的“生命周期”时，使用`scoped`方法注册的实例都会被刷新，例如当[Laravel 辛烷值](/docs/{{version}}/octane)工作进程处理新请求或当Laravel [队列工作进程](/docs/{{version}}/queues)处理新任务时：

```php
use App\Services\Transistor;
use App\Services\PodcastParser;
use Illuminate\Contracts\Foundation\Application;

$this->app->scoped(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

仅当尚未为给定类型注册绑定时，您才可以使用`scopedIf`方法来注册作用域容器绑定：

```php
$this->app->scopedIf(Transistor::class, function (Application $app) {
    return new Transistor($app->make(PodcastParser::class));
});
```

<a name="scoped-attribute"></a>
#### 范围属性

或者，您可以使用`#[Scoped]`属性标记接口或类，以向容器指示它应该在给定的Laravel请求/任务生命周期内解析一次：

```php
<?php

namespace App\Services;

use Illuminate\Container\Attributes\Scoped;

#[Scoped]
class Transistor
{
    // ...
}
```

<a name="binding-instances"></a>
#### 绑定实例

您也可以使用`instance`方法将现有的对象实例绑定到容器中。给定的实例将始终在后续调用容器时返回：

```php
use App\Services\Transistor;
use App\Services\PodcastParser;

$service = new Transistor(new PodcastParser);

$this->app->instance(Transistor::class, $service);
```

<a name="binding-interfaces-to-implementations"></a>
### 将接口绑定到实现

服务容器的一个非常强大的功能是它能够将接口绑定到给定的实现。例如，假设我们有一个`EventPusher`接口和一个`RedisEventPusher`实现。一旦我们编写了该接口的`RedisEventPusher`实现，我们就可以将其注册到服务容器中，如下所示：

```php
use App\Contracts\EventPusher;
use App\Services\RedisEventPusher;

$this->app->bind(EventPusher::class, RedisEventPusher::class);
```

该语句告诉容器，当类需要`EventPusher`的实现时，应该注入`RedisEventPusher`。现在我们可以在由容器解析的类的构造函数中类型提示`EventPusher`接口。请记住，Laravel应用程序中的控制器、事件监听器、中间件和各种其他类型的类始终使用容器进行解析：

```php
use App\Contracts\EventPusher;

/**
 * Create a new class instance.
 */
public function __construct(
    protected EventPusher $pusher,
) {}
```

<a name="bind-attribute"></a>
#### 绑定属性

Laravel还提供了`Bind`属性以增加便利性。您可以将此属性应用于任何接口，以告诉Laravel每当请求该接口时应自动注入哪个实现。使用`Bind`属性时，无需在您的应用程序的服务提供商中进行任何额外的服务注册。

此外，可以在接口上放置多个`Bind`属性，以便配置应为给定环境集注入的不同实现：

```php
<?php

namespace App\Contracts;

use App\Services\FakeEventPusher;
use App\Services\RedisEventPusher;
use Illuminate\Container\Attributes\Bind;

#[Bind(RedisEventPusher::class)]
#[Bind(FakeEventPusher::class, environments: ['local', 'testing'])]
interface EventPusher
{
    // ...
}
```

此外，可以应用[辛格尔顿](#singleton-attribute)和[范围](#scoped-attribute)属性来指示容器绑定是否应该在每个请求/任务生命周期解析一次或一次：

```php
use App\Services\RedisEventPusher;
use Illuminate\Container\Attributes\Bind;
use Illuminate\Container\Attributes\Singleton;

#[Bind(RedisEventPusher::class)]
#[Singleton]
interface EventPusher
{
    // ...
}
```

对于依赖于任意条件的绑定，您可以使用`BindWhen`属性。封盖可以接收容器，并且当应该应用绑定时应该返回`true`。 `Bind`和`BindWhen`属性按照它们声明的顺序进行计算：

```php
use App\Services\BetaEventPusher;
use Illuminate\Container\Attributes\BindWhen;
use Laravel\Pennant\Feature;

#[BindWhen(BetaEventPusher::class, static fn () => Feature::active('beta-events'))]
interface EventPusher
{
    // ...
}
```

> [!NOTE]
> `BindWhen`属性要求PHP8.5以上。

<a name="contextual-binding"></a>
### 上下文绑定

有时，您可能有两个使用相同接口的类，但您希望将不同的实现注入到每个类中。例如，两个控制器可能依赖于`Illuminate\Contracts\Filesystem\Filesystem` [契约](/docs/{{version}}/contracts)的不同实现。 Laravel提供了一个简单、链式接口来定义这种行为：

```php
use App\Http\Controllers\PhotoController;
use App\Http\Controllers\UploadController;
use App\Http\Controllers\VideoController;
use Illuminate\Contracts\Filesystem\Filesystem;
use Illuminate\Support\Facades\Storage;

$this->app->when(PhotoController::class)
    ->needs(Filesystem::class)
    ->give(function () {
        return Storage::disk('local');
    });

$this->app->when([VideoController::class, UploadController::class])
    ->needs(Filesystem::class)
    ->give(function () {
        return Storage::disk('s3');
    });
```

<a name="contextual-attributes"></a>
### 上下文属性

由于上下文绑定通常用于注入驱动程序或配置值的实现，因此Laravel提供了各种上下文绑定属性，允许注入这些类型的值，而无需在服务提供者中手动定义上下文绑定。

例如，`Storage`属性可以用来注入特定的[存储盘](/docs/{{version}}/filesystem)：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Container\Attributes\Storage;
use Illuminate\Contracts\Filesystem\Filesystem;

class PhotoController extends Controller
{
    public function __construct(
        #[Storage('local')] protected Filesystem $filesystem
    ) {
        // ...
    }
}
```

Laravel除了`Storage`属性外，还提供`Auth`、`Cache`、`Config`、`Context`、`DB`、`Give`、`Log`、`RequestAttribute`、`RouteParameter`、[标签](#tagging)属性：

```php
<?php

namespace App\Http\Controllers;

use App\Contracts\UserRepository;
use App\Models\Organization;
use App\Models\Photo;
use App\Repositories\DatabaseRepository;
use Illuminate\Container\Attributes\Auth;
use Illuminate\Container\Attributes\Cache;
use Illuminate\Container\Attributes\Config;
use Illuminate\Container\Attributes\Context;
use Illuminate\Container\Attributes\DB;
use Illuminate\Container\Attributes\Give;
use Illuminate\Container\Attributes\Log;
use Illuminate\Container\Attributes\RequestAttribute;
use Illuminate\Container\Attributes\RouteParameter;
use Illuminate\Container\Attributes\Tag;
use Illuminate\Contracts\Auth\Guard;
use Illuminate\Contracts\Cache\Repository;
use Illuminate\Database\Connection;
use Psr\Log\LoggerInterface;

class PhotoController extends Controller
{
    public function __construct(
        #[Auth('web')] protected Guard $auth,
        #[Cache('redis')] protected Repository $cache,
        #[Config('app.timezone')] protected string $timezone,
        #[Context('uuid')] protected string $uuid,
        #[Context('ulid', hidden: true)] protected string $ulid,
        #[DB('mysql')] protected Connection $connection,
        #[Give(DatabaseRepository::class)] protected UserRepository $users,
        #[Log('daily')] protected LoggerInterface $log,
        #[RequestAttribute('organization')] protected Organization $organization,
        #[RouteParameter] protected Photo $photo,
        #[Tag('reports')] protected iterable $reports,
    ) {
        // ...
    }
}
```

`RouteParameter`属性将解析与变量名匹配的路由参数。如果需要，可以明确指定路由参数名称：`#[RouteParameter('photo')]`。

`RequestAttribute`属性将解析当前请求的[属性包](https://symfony.com/doc/current/components/http_foundation.html#accessing-request-data)：`#[RequestAttribute('organization')]`中给定键下存储的值。

另外，Laravel提供了`CurrentUser`属性，用于将当前经过身份验证的用户注入到给定的路由或类中：

```php
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;

Route::get('/user', function (#[CurrentUser] User $user) {
    return $user;
})->middleware('auth');
```

<a name="defining-custom-attributes"></a>
#### 定义自定义属性

您可以通过实现`Illuminate\Contracts\Container\ContextualAttribute`契约来创建自己的上下文属性。容器将调用属性的`resolve`方法，该方法应该解析应注入到使用该属性的类中的值。在下面的例子中，我们将重新实现Laravel的内置`Config`属性：

```php
<?php

namespace App\Attributes;

use Attribute;
use Illuminate\Contracts\Container\Container;
use Illuminate\Contracts\Container\ContextualAttribute;
use ReflectionParameter;

#[Attribute(Attribute::TARGET_PARAMETER)]
class Config implements ContextualAttribute
{
    /**
     * Create a new attribute instance.
     */
    public function __construct(public string $key, public mixed $default = null)
    {
    }

    /**
     * Resolve the configuration value.
     *
     * @param  self  $attribute
     * @param  \Illuminate\Contracts\Container\Container  $container
     * @param  \ReflectionParameter  $parameter
     * @return mixed
     */
    public static function resolve(self $attribute, Container $container, ReflectionParameter $parameter)
    {
        return $container->make('config')->get($attribute->key, $attribute->default);
    }
}
```

<a name="binding-primitives"></a>
### 绑定基元

有时，您可能有一个类接收一些注入的类，但也需要注入的原始值，例如整数。您可以轻松地使用上下文绑定来注入您的类可能需要的任何值：

```php
use App\Http\Controllers\UserController;

$this->app->when(UserController::class)
    ->needs('$variableName')
    ->give($value);
```

有时，一个类可能依赖于[标记的](#tagging)个实例的数组。使用`giveTagged`方法，您可以轻松地注入带有该标签的所有容器绑定：

```php
$this->app->when(ReportAggregator::class)
    ->needs('$reports')
    ->giveTagged('reports');
```

如果您需要从应用程序的配置文件之一注入值，您可以使用`giveConfig`方法：

```php
$this->app->when(ReportAggregator::class)
    ->needs('$timezone')
    ->giveConfig('app.timezone');
```

<a name="binding-typed-variadics"></a>
### 绑定类型变量

有时，您可能有一个类，它使用可变参数构造函数参数接收类型化对象的数组：

```php
<?php

use App\Models\Filter;
use App\Services\Logger;

class Firewall
{
    /**
     * The filter instances.
     *
     * @var array
     */
    protected $filters;

    /**
     * Create a new class instance.
     */
    public function __construct(
        protected Logger $logger,
        Filter ...$filters,
    ) {
        $this->filters = $filters;
    }
}
```

使用上下文绑定，您可以通过为`give`方法提供一个闭包来解决此依赖性，该闭包返回已解析的`Filter`实例的数组：

```php
$this->app->when(Firewall::class)
    ->needs(Filter::class)
    ->give(function (Application $app) {
          return [
              $app->make(NullFilter::class),
              $app->make(ProfanityFilter::class),
              $app->make(TooLongFilter::class),
          ];
    });
```

为了方便起见，您也可以只提供一个类名数组，以便在`Firewall`需要`Filter`实例时由容器解析：

```php
$this->app->when(Firewall::class)
    ->needs(Filter::class)
    ->give([
        NullFilter::class,
        ProfanityFilter::class,
        TooLongFilter::class,
    ]);
```

<a name="variadic-tag-dependencies"></a>
#### 可变标签依赖关系

有时，一个类可能具有可变参数依赖性，该依赖性被类型提示为给定类（`Report ...$reports`）。使用`needs`和`giveTagged`方法，您可以轻松地为给定的依赖项注入带有[标签](#tagging)的所有容器绑定：

```php
$this->app->when(ReportAggregator::class)
    ->needs(Report::class)
    ->giveTagged('reports');
```

<a name="tagging"></a>
### 标记

有时，您可能需要解析所有特定“类别”的绑定。例如，也许您正在构建一个报告分析器，该分析器接收许多不同的`Report`接口实现的数组。注册`Report`实现后，可以使用`tag`方法为其分配标签：

```php
$this->app->bind(CpuReport::class, function () {
    // ...
});

$this->app->bind(MemoryReport::class, function () {
    // ...
});

$this->app->tag([CpuReport::class, MemoryReport::class], 'reports');
```

一旦服务被标记，您可以通过容器的`tagged`方法轻松解决它们：

```php
$this->app->bind(ReportAnalyzer::class, function (Application $app) {
    return new ReportAnalyzer($app->tagged('reports'));
});
```

<a name="extending-bindings"></a>
### 扩展绑定

`extend`方法允许修改已解析的服务。例如，当解析服务时，您可以运行额外的代码来装饰或配置该服务。 `extend`方法接受两个参数，您正在扩展的服务类和一个应该返回修改后的服务的闭包。闭包接收正在解析的服务和容器实例：

```php
$this->app->extend(Service::class, function (Service $service, Application $app) {
    return new DecoratedService($service);
});
```

<a name="resolving"></a>
## 解决

<a name="the-make-method"></a>
### `make`方法

您可以使用`make`方法从容器中解析出类实例。 `make`方法接受您想要解析的类或接口的名称：

```php
use App\Services\Transistor;

$transistor = $this->app->make(Transistor::class);
```

如果类的某些依赖项无法通过容器解析，您可以通过将它们作为关联数组传递到`makeWith`方法中来注入它们。例如，我们可以手动传递`Transistor`服务所需的`$id`构造函数参数：

```php
use App\Services\Transistor;

$transistor = $this->app->makeWith(Transistor::class, ['id' => 1]);
```

`bound`方法可用于判断容器中是否显式绑定了类或接口：

```php
if ($this->app->bound(Transistor::class)) {
    // ...
}
```

如果您在服务提供商之外的代码位置无法访问`$app`变量，则可以使用`App` [门面](/docs/{{version}}/facades)或`app` [帮手](/docs/{{version}}/helpers#method-app)从容器中解析类实例：

```php
use App\Services\Transistor;
use Illuminate\Support\Facades\App;

$transistor = App::make(Transistor::class);

$transistor = app(Transistor::class);
```

如果您希望将Laravel容器实例本身注入到由容器解析的类中，您可以在类的构造函数中键入提示`Illuminate\Container\Container`类：

```php
use Illuminate\Container\Container;

/**
 * Create a new class instance.
 */
public function __construct(
    protected Container $container,
) {}
```

<a name="automatic-injection"></a>
### 自动注射

或者，重要的是，您可以在由容器解析的类的构造函数中类型提示依赖关系，包括[控制器](/docs/{{version}}/controllers)、[事件监听器](/docs/{{version}}/events)、[中间件](/docs/{{version}}/middleware)等等。另外，您可以在[队列任务](/docs/{{version}}/queues)的`handle`方法中键入提示依赖关系。实际上，这就是容器应如何解析大多数对象的方式。

例如，您可以在控制器的构造函数中对应用程序定义的服务进行类型提示。该服务将自动解析并注入到类中：

```php
<?php

namespace App\Http\Controllers;

use App\Services\AppleMusic;

class PodcastController extends Controller
{
    /**
     * Create a new controller instance.
     */
    public function __construct(
        protected AppleMusic $apple,
    ) {}

    /**
     * Show information about the given podcast.
     */
    public function show(string $id): Podcast
    {
        return $this->apple->findPodcast($id);
    }
}
```

<a name="method-invocation-and-injection"></a>
## 方法调用和注入

有时您可能希望在对象实例上调用方法，同时允许容器自动注入该方法的依赖项。例如，给定以下类：

```php
<?php

namespace App;

use App\Services\AppleMusic;

class PodcastStats
{
    /**
     * Generate a new podcast stats report.
     */
    public function generate(AppleMusic $apple): array
    {
        return [
            // ...
        ];
    }
}
```

你可以通过容器调用`generate`方法，如下所示：

```php
use App\PodcastStats;
use Illuminate\Support\Facades\App;

$stats = App::call([new PodcastStats, 'generate']);
```

`call`方法接受任何PHP可调用。容器的`call`方法甚至可以用来调用闭包，同时自动注入其依赖项：

```php
use App\Services\AppleMusic;
use Illuminate\Support\Facades\App;

$result = App::call(function (AppleMusic $apple) {
    // ...
});
```

<a name="container-events"></a>
## 集装箱事件

服务容器每次解析对象时都会触发一个事件。您可以使用`resolving`方法监听该事件：

```php
use App\Services\Transistor;
use Illuminate\Contracts\Foundation\Application;

$this->app->resolving(Transistor::class, function (Transistor $transistor, Application $app) {
    // Called when container resolves objects of type "Transistor"...
});

$this->app->resolving(function (mixed $object, Application $app) {
    // Called when container resolves object of any type...
});
```

正如您所看到的，正在解析的对象将被传递给回调，允许您在将对象提供给其使用者之前设置该对象的任何其他属性。

<a name="rebinding"></a>
### 重新绑定

`rebinding`方法允许您监听服务何时重新绑定到容器，这意味着它在初始绑定后再次注册或覆盖。当您需要在每次更新特定绑定时更新依赖项或修改行为时，这会很有用：

```php
use App\Contracts\PodcastPublisher;
use App\Services\SpotifyPublisher;
use App\Services\TransistorPublisher;
use Illuminate\Contracts\Foundation\Application;

$this->app->bind(PodcastPublisher::class, SpotifyPublisher::class);

$this->app->rebinding(
    PodcastPublisher::class,
    function (Application $app, PodcastPublisher $newInstance) {
        //
    },
);

// New binding will trigger rebinding closure...
$this->app->bind(PodcastPublisher::class, TransistorPublisher::class);
```

<a name="psr-11"></a>
## PSR-11

Laravel的服务容器实现[PSR-11](https://github.com/php-fig/fig-standards/blob/master/accepted/PSR-11-container.md)接口。因此，您可以通过类型提示PSR-11容器接口来获取Laravel容器的实例：

```php
use App\Services\Transistor;
use Psr\Container\ContainerInterface;

Route::get('/', function (ContainerInterface $container) {
    $service = $container->get(Transistor::class);

    // ...
});
```

如果无法解析给定的标识符，则会引发异常。如果标识符从未绑定过，则例外是`Psr\Container\NotFoundExceptionInterface`的实例。如果标识符已绑定但无法解析，则会抛出`Psr\Container\ContainerExceptionInterface`的实例。
