# 服务提供者

- [简介](#introduction)
- [写作服务提供商](#writing-service-providers)
    - [注册方法](#the-register-method)
    - [启动方法](#the-boot-method)
- [注册提供商](#registering-providers)
- [延期提供者](#deferred-providers)

<a name="introduction"></a>
## 简介

服务提供商是所有Laravel应用程序引导的中心位置。您自己的应用程序以及Laravel的所有核心服务都是通过服务提供商引导的。

但是，“引导”是什么意思？一般来说，我们指的是**注册**事物，包括注册服务容器绑定、事件监听器、中间件，甚至路由。服务提供商是配置应用程序的中心位置。

Laravel内部使用数十个服务提供者来引导其核心服务，例如邮件程序、队列、缓存等。其中许多提供程序都是“延迟”提供程序，这意味着它们不会在每个请求时加载，而是仅在实际需要它们提供的服务时加载。

所有用户自定义的服务提供者都注册在`bootstrap/providers.php`文件中。在以下文档中，您将学习如何编写自己的服务提供商并将其注册到您的Laravel应用程序中。

> [!NOTE]
> 如果您想了解更多关于Laravel如何处理请求和内部工作的信息，请查看我们关于Laravel [请求生命周期](/docs/{{version}}/lifecycle)的文档。

<a name="writing-service-providers"></a>
## 写作服务提供商

所有服务提供商都扩展了`Illuminate\Support\ServiceProvider`类。大多数服务提供商都包含`register`和`boot`方法。在`register`方法中，你应该**只将东西绑定到[服务容器](/docs/{{version}}/container)**。您永远不应该尝试在`register`方法中注册任何事件监听器、路由或任何其他功能。

ArtisanCLI 可以通过`make:provider`命令生成新的提供者。 Laravel将自动在您的应用程序的`bootstrap/providers.php`文件中注册您的新提供商：

```shell
php artisan make:provider RiakServiceProvider
```

<a name="the-register-method"></a>
### 注册方法

正如前面提到的，在`register`方法中，你应该只将东西绑定到[服务容器](/docs/{{version}}/container)中。您永远不应该尝试在`register`方法中注册任何事件监听器、路由或任何其他功能。否则，您可能会意外使用尚未加载的服务提供商提供的服务。

我们来看看一个基础服务提供商。在任何服务提供者方法中，您始终可以访问`$app`属性，该属性提供对服务容器的访问：

```php
<?php

namespace App\Providers;

use App\Services\Riak\Connection;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\ServiceProvider;

class RiakServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        $this->app->singleton(Connection::class, function (Application $app) {
            return new Connection(config('riak'));
        });
    }
}
```

该服务提供者只定义了一个`register`方法，并使用该方法在服务容器中定义了`App\Services\Riak\Connection`的实现。如果你还不熟悉Laravel的服务容器，请查看[它的文档](/docs/{{version}}/container)。

<a name="the-bindings-and-singletons-properties"></a>
#### `bindings`和`singletons`属性

如果您的服务提供商注册了许多简单的绑定，您可能希望使用`bindings`和`singletons`属性，而不是手动注册每个容器绑定。当框架加载服务提供者时，它将自动检查这些属性并注册它们的绑定：

```php
<?php

namespace App\Providers;

use App\Contracts\DowntimeNotifier;
use App\Contracts\ServerProvider;
use App\Services\DigitalOceanServerProvider;
use App\Services\PingdomDowntimeNotifier;
use App\Services\ServerToolsProvider;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * All of the container bindings that should be registered.
     *
     * @var array
     */
    public $bindings = [
        ServerProvider::class => DigitalOceanServerProvider::class,
    ];

    /**
     * All of the container singletons that should be registered.
     *
     * @var array
     */
    public $singletons = [
        DowntimeNotifier::class => PingdomDowntimeNotifier::class,
        ServerProvider::class => ServerToolsProvider::class,
    ];
}
```

<a name="the-boot-method"></a>
### 启动方法

那么，如果我们需要在我们的服务商内注册一个[查看作曲家](/docs/{{version}}/views#view-composers)怎么办？这应该在`boot`方法中完成。 **此方法在所有其他服务提供者注册后调用**，这意味着您可以访问框架已注册的所有其他服务：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;

class ComposerServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        View::composer('view', function () {
            // ...
        });
    }
}
```

<a name="boot-method-dependency-injection"></a>
#### 引导方法依赖注入

您可以键入提示服务提供商的`boot`方法的依赖关系。 [服务容器](/docs/{{version}}/container)会自动注入你需要的任何依赖：

```php
use Illuminate\Contracts\Routing\ResponseFactory;

/**
 * Bootstrap any application services.
 */
public function boot(ResponseFactory $response): void
{
    $response->macro('serialized', function (mixed $value) {
        // ...
    });
}
```

<a name="registering-providers"></a>
## 注册提供商

所有的服务提供者都注册在`bootstrap/providers.php`配置文件中。此文件返回一个数组，其中包含应用程序的服务提供者的类名：

```php
<?php

return [
    App\Providers\AppServiceProvider::class,
];
```

当您调用`make:provider` Artisan命令时，Laravel会自动将生成的provider添加到`bootstrap/providers.php`文件中。但是，如果您手动创建了提供程序类，则应手动将提供程序类添加到数组中：

```php
<?php

return [
    App\Providers\AppServiceProvider::class,
    App\Providers\ComposerServiceProvider::class, // [tl! add]
];
```

<a name="deferred-providers"></a>
## 延期提供者

如果您的提供商**仅**在[服务容器](/docs/{{version}}/container)中注册绑定，您可以选择推迟其注册，直到实际需要注册的绑定之一为止。推迟加载此类提供程序将提高应用程序的性能，因为它不会在每次请求时都从文件系统加载。

Laravel编译并存储延迟服务提供者提供的所有服务的列表，以及其服务提供者类别的名称。然后，仅当您尝试解析其中一项服务时，Laravel才会加载服务提供者。

要延迟提供程序的加载，请实现`\Illuminate\Contracts\Support\DeferrableProvider`接口并定义`provides`方法。 `provides`方法应该返回提供者注册的服务容器绑定：

```php
<?php

namespace App\Providers;

use App\Services\Riak\Connection;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Contracts\Support\DeferrableProvider;
use Illuminate\Support\ServiceProvider;

class RiakServiceProvider extends ServiceProvider implements DeferrableProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        $this->app->singleton(Connection::class, function (Application $app) {
            return new Connection($app['config']['riak']);
        });
    }

    /**
     * Get the services provided by the provider.
     *
     * @return array<int, string>
     */
    public function provides(): array
    {
        return [Connection::class];
    }
}
```
