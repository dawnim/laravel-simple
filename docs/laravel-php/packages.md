# 扩展包开发

- [简介](#introduction)
    - [创建包](#creating-a-package)
    - [关于门面的注意事项](#a-note-on-facades)
- [包发现](#package-discovery)
- [服务提供者](#service-providers)
- [资源](#resources)
    - [配置](#configuration)
    - [路由](#routes)
    - [数据库迁移](#migrations)
    - [语言文件](#language-files)
    - [视图](#views)
    - [查看组件](#view-components)
    - [「关于」Artisan命令](#about-artisan-command)
- [命令](#commands)
    - [优化命令](#optimize-commands)
    - [重新加载命令](#reload-commands)
- [公共资源](#public-assets)
- [发布文件组](#publishing-file-groups)

<a name="introduction"></a>
## 简介

软件包是向Laravel添加功能的主要方式。包可以是任何东西，从像[Carbon](https://github.com/briannesbitt/Carbon)这样处理日期的好方法，到像 Spatie 的[Laravel 媒体库](https://github.com/spatie/laravel-medialibrary)这样允许您将文件与Eloquent模型关联的包。

有不同类型的包。有些包是独立的，这意味着它们可以与任何PHP框架一起使用。 Carbon和Pest是独立包的示例。这些包中的任何一个都可以通过在您的`composer.json`文件中要求它们来与Laravel一起使用。

另一方面，其他软件包专门用于与Laravel一起使用。这些包可能具有专门用于增强Laravel应用程序的路由、控制器、视图和配置。本指南主要涵盖Laravel特定软件包的开发。

<a name="creating-a-package"></a>
### 创建包

开始构建新的Laravel包的最简单方法是官方的[Laravel 封装骨架](https://github.com/laravel/package-skeleton)。该框架提供了构建Laravel包所需的一切，包括服务提供商、通过Pest进行测试、通过 Larastan 进行静态分析、通过Pint进行代码格式化以及用于端到端包开发的工作台应用程序。可以使用[Laravel安装程序CLI](/docs/{{version}}/installation#creating-a-laravel-project)的`package`命令创建一个新的包：

```shell
laravel package my-package
```

交互式配置脚本将个性化您的包的框架，设置您的命名空间、服务提供者以及您需要的功能，例如配置文件、路由、视图、翻译、迁移、资源、命令和门面。

<a name="a-note-on-facades"></a>
### 关于门面的注意事项

在编写Laravel应用程序时，使用契约还是门面通常并不重要，因为两者都提供基本相同级别的可测试性。然而，在编写包时，您的包通常无法访问Laravel的所有测试辅助工具。如果您希望能够编写包测试，就好像该包安装在典型的Laravel应用程序中一样，您可以使用[管弦乐测试台](https://github.com/orchestral/testbench)包。

<a name="package-discovery"></a>
## 包发现

Laravel应用程序的`bootstrap/providers.php`文件包含应由Laravel加载的服务提供商列表。然而，您可以在包的`composer.json`文件的`extra`部分中定义提供商，以便由Laravel自动加载，而不是要求用户手动将您的服务提供商添加到列表中。除了服务提供商之外，您还可以列出您想要注册的任何[外墙](/docs/{{version}}/facades)：

```json
"extra": {
    "laravel": {
        "providers": [
            "Barryvdh\\Debugbar\\ServiceProvider"
        ],
        "aliases": {
            "Debugbar": "Barryvdh\\Debugbar\\Facade"
        }
    }
},
```

一旦您的软件包被配置为发现，Laravel将在安装时自动注册其服务提供者和门面，为您的软件包的用户创建便捷的安装体验。

<a name="opting-out-of-package-discovery"></a>
#### 选择退出包发现

如果您是某个包的使用者，并且想要禁用某个包的包发现，您可以在应用程序的`composer.json`文件的`extra`部分列出包名称：

```json
"extra": {
    "laravel": {
        "dont-discover": [
            "barryvdh/laravel-debugbar"
        ]
    }
},
```

您可以使用应用程序的`dont-discover`指令中的`*`字符来禁用所有包的包发现：

```json
"extra": {
    "laravel": {
        "dont-discover": [
            "*"
        ]
    }
},
```

<a name="service-providers"></a>
## 服务提供者

[服务提供商](/docs/{{version}}/providers)是您的包裹与Laravel之间的连接点。服务提供商负责将事物绑定到Laravel的[服务容器](/docs/{{version}}/container)中，并通知Laravel在哪里加载包资源，例如视图、配置和语言文件。

服务提供者扩展`Illuminate\Support\ServiceProvider`类并包含两个方法：`register`和`boot`。基`ServiceProvider`类位于`illuminate/support` Composer包中，您应该将其添加到您自己的包的依赖项中。要了解有关服务提供商的结构和目的的更多信息，请查看[他们的文档](/docs/{{version}}/providers)。

<a name="resources"></a>
## 资源

<a name="configuration"></a>
### 配置

通常，您需要将包的配置文件发布到应用程序的`config`目录。这将允许您的包的用户轻松覆盖您的默认配置选项。要允许发布您的配置文件，请从您的服务提供商的`boot`方法中调用`publishes`方法：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->publishes([
        __DIR__.'/../config/courier.php' => config_path('courier.php'),
    ]);
}
```

现在，当您的包的用户执行Laravel的`vendor:publish`命令时，您的文件将被复制到指定的发布位置。一旦您的配置被发布，它的值就可以像任何其他配置文件一样被访问：

```php
$value = config('courier.option');
```

> [!WARNING]
> 您不应该在配置文件中定义闭包。当用户执行`config:cache` Artisan命令时，无法正确序列化。

<a name="default-package-configuration"></a>
#### 默认包配置

您还可以将自己的包配置文件与应用程序的已发布副本合并。这将允许您的用户仅定义他们实际想要在配置文件的已发布副本中覆盖的选项。要合并配置文件值，请使用服务提供商的`register`方法中的`mergeConfigFrom`方法。

`mergeConfigFrom`方法接受包配置文件的路径作为其第一个参数，并将应用程序的配置文件副本的名称作为其第二个参数：

```php
/**
 * Register any package services.
 */
public function register(): void
{
    $this->mergeConfigFrom(
        __DIR__.'/../config/courier.php', 'courier'
    );
}
```

> [!WARNING]
> 此方法仅合并配置数组的第一层。如果您的用户部分定义了多维配置数组，则缺少的选项将不会被合并。

<a name="routes"></a>
### 路由

如果您的包中包含路由，您可以使用`loadRoutesFrom`方法加载它们。此方法将自动确定应用程序的路由是否被缓存，如果路由已经被缓存，则不会加载您的路由文件：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->loadRoutesFrom(__DIR__.'/../routes/web.php');
}
```

<a name="migrations"></a>
### 数据库迁移

如果您的包包含[数据库迁移](/docs/{{version}}/migrations)，您可以使用`publishesMigrations`方法通知Laravel给定的目录或文件包含迁移。当Laravel发布迁移时，它将自动更新其文件名中的时间戳以反映当前日期和时间：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->publishesMigrations([
        __DIR__.'/../database/migrations' => database_path('migrations'),
    ]);
}
```

<a name="language-files"></a>
### 语言文件

如果您的包裹内有[语言文件](/docs/{{version}}/localization)，您可以通过`loadTranslationsFrom`的方式告知Laravel如何装载。例如，如果您的包裹名为`courier`，则您应该将以下内容添加到您的服务提供商的`boot`方法中：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->loadTranslationsFrom(__DIR__.'/../lang', 'courier');
}
```

使用`package::file.line`语法约定引用包翻译行。因此，您可以从`messages`文件中加载`courier`包的`welcome`行，如下所示：

```php
echo trans('courier::messages.welcome');
```

您可以使用`loadJsonTranslationsFrom`方法为您的包注册JSON翻译文件。此方法接受包含包的 JSON 翻译文件的目录路径：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->loadJsonTranslationsFrom(__DIR__.'/../lang');
}
```

<a name="publishing-language-files"></a>
#### 发布语言文件

如果您想将包的语言文件发布到应用程序的`lang/vendor`目录下，可以使用服务提供商的`publishes`方法。 `publishes`方法接受一组包路径及其所需的发布位置。例如，要发布`courier`包的语言文件，您可以执行以下操作：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->loadTranslationsFrom(__DIR__.'/../lang', 'courier');

    $this->publishes([
        __DIR__.'/../lang' => $this->app->langPath('vendor/courier'),
    ]);
}
```

现在，当您的包的用户执行Laravel的`vendor:publish` Artisan命令时，您的包的语言文件将被发布到指定的发布位置。

<a name="views"></a>
### 视图

要将您的包裹的[视图](/docs/{{version}}/views)注册到Laravel，您需要告诉Laravel视图所在的位置。您可以使用服务提供商的`loadViewsFrom`方法来执行此操作。 `loadViewsFrom`方法接受两个参数：视图模板的路径和包的名称。例如，如果您的包裹名称是`courier`，则您可以将以下内容添加到您的服务提供商的`boot`方法中：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->loadViewsFrom(__DIR__.'/../resources/views', 'courier');
}
```

包视图是使用`package::view`语法约定引用的。因此，一旦您的视图路径在服务提供商中注册，您就可以从`courier`包中加载`dashboard`视图，如下所示：

```php
Route::get('/dashboard', function () {
    return view('courier::dashboard');
});
```

<a name="overriding-package-views"></a>
#### 覆盖包视图

当您使用`loadViewsFrom`方法时，Laravel实际上为您的视图注册了两个位置：应用程序的`resources/views/vendor`目录和您指定的目录。因此，以`courier`包为例，Laravel将首先检查开发者是否已将自定义版本的视图放置在`resources/views/vendor/courier`目录中。然后，如果视图尚未自定义，Laravel将搜索您在调用`loadViewsFrom`时指定的包视图目录。这使得包用户可以轻松自定义/覆盖包的视图。

<a name="publishing-views"></a>
#### 发布观点

如果您希望将您的视图发布到应用程序的`resources/views/vendor`目录中，您可以使用服务提供商的`publishes`方法。 `publishes`方法接受一组包视图路径及其所需的发布位置：

```php
/**
 * Bootstrap the package services.
 */
public function boot(): void
{
    $this->loadViewsFrom(__DIR__.'/../resources/views', 'courier');

    $this->publishes([
        __DIR__.'/../resources/views' => resource_path('views/vendor/courier'),
    ]);
}
```

现在，当您的包的用户执行Laravel的`vendor:publish` Artisan命令时，您的包的视图将被复制到指定的发布位置。

<a name="view-components"></a>
### 查看组件

如果您正在构建一个使用Blade组件的包或将组件放置在非常规目录中，则需要手动注册您的组件类及其 HTML 标签别名，以便Laravel知道在哪里可以找到该组件。您通常应该在软件包服务提供商的`boot`方法中注册您的组件：

```php
use Illuminate\Support\Facades\Blade;
use VendorPackage\View\Components\AlertComponent;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::component('package-alert', AlertComponent::class);
}
```

一旦你的组件被注册，它就可以使用它的标签别名来呈现：

```blade
<x-package-alert/>
```

<a name="autoloading-package-components"></a>
#### 自动加载包组件

或者，您也可以使用`componentNamespace`方法按照约定自动加载组件类。例如，`Nightshade`包可能有`Calendar`和`ColorPicker`组件，它们驻留在`Nightshade\Views\Components`命名空间中：

```php
use Illuminate\Support\Facades\Blade;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::componentNamespace('Nightshade\\Views\\Components', 'nightshade');
}
```

这将允许使用`package-name::`语法通过供应商名称空间使用包组件：

```blade
<x-nightshade::calendar />
<x-nightshade::color-picker />
```

Blade将通过组件名称的 pascal 大小写自动检测链接到该组件的类。还支持使用“点”表示法的子目录。

<a name="anonymous-components"></a>
#### 匿名组件

如果您的包包含匿名组件，则它们必须放置在包的“views”目录（由[loadViewsFrom 方法](#views)指定）的`components`目录中。然后，您可以通过在组件名称前加上包的视图命名空间来呈现它们：

```blade
<x-courier::alert />
```

<a name="about-artisan-command"></a>
### 「关于」Artisan命令

Laravel的内置`about` Artisan命令提供了应用程序环境和配置的概要。包可以通过`AboutCommand`类将附加信息推送到该命令的输出。通常，此信息可以通过您的包裹服务提供商的`boot`方法添加：

```php
use Illuminate\Foundation\Console\AboutCommand;

/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    AboutCommand::add('My Package', fn () => ['Version' => '1.0.0']);
}
```

<a name="commands"></a>
## 命令

要将你的包的Artisan命令注册到Laravel，你可以使用`commands`方法。此方法需要一个命令类名称数组。命令注册完成后，可以使用[Artisan 命令行界面](/docs/{{version}}/artisan)执行它们：

```php
use Courier\Console\Commands\InstallCommand;
use Courier\Console\Commands\NetworkCommand;

/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    if ($this->app->runningInConsole()) {
        $this->commands([
            InstallCommand::class,
            NetworkCommand::class,
        ]);
    }
}
```

<a name="optimize-commands"></a>
### 优化命令

Laravel的[优化命令](/docs/{{version}}/deployment#optimization)缓存应用程序的配置、事件、路由和视图。使用`optimizes`方法，你可以注册你的包自己的Artisan命令，当执行`optimize`和`optimize:clear`命令时应该调用这些命令：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    if ($this->app->runningInConsole()) {
        $this->optimizes(
            optimize: 'package:optimize',
            clear: 'package:clear-optimizations',
        );
    }
}
```

<a name="reload-commands"></a>
### 重新加载命令

Laravel的[重新加载命令](/docs/{{version}}/deployment#reloading-services)终止任何正在运行的服务，以便它们可以由系统进程监视器自动重新启动。使用`reloads`方法，你可以注册你的包自己的Artisan命令，当执行`reload`命令时应该调用这些命令：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    if ($this->app->runningInConsole()) {
        $this->reloads('package:reload');
    }
}
```

<a name="public-assets"></a>
## 公共资源

您的包可能包含 JavaScript、CSS 和图像等资源。要将这些资源发布到应用程序的`public`目录，请使用服务提供商的`publishes`方法。在本例中，我们还将添加`public`资源组标签，可用于轻松发布相关资源组：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->publishes([
        __DIR__.'/../public' => public_path('vendor/courier'),
    ], 'public');
}
```

现在，当您的包的用户执行`vendor:publish`命令时，您的资源将被复制到指定的发布位置。由于用户通常需要在每次更新包时覆盖资源，因此他们可以使用`--force`标志：

```shell
php artisan vendor:publish --tag=public --force
```

<a name="publishing-file-groups"></a>
## 发布文件组

您可能想要单独发布包资源和资源组。例如，您可能希望允许用户发布包的配置文件，而不被迫发布包的资源。您可以通过在从包的服务提供商调用`publishes`方法时“标记”它们来实现此目的。例如，我们在包服务提供者的`boot`方法中，使用标签为`courier`包定义两个发布组（`courier-config`和`courier-migrations`）：

```php
/**
 * Bootstrap any package services.
 */
public function boot(): void
{
    $this->publishes([
        __DIR__.'/../config/package.php' => config_path('package.php')
    ], 'courier-config');

    $this->publishesMigrations([
        __DIR__.'/../database/migrations/' => database_path('migrations')
    ], 'courier-migrations');
}
```

现在您的用户可以在执行`vendor:publish`命令时引用它们的标签来单独发布这些组：

```shell
php artisan vendor:publish --tag=courier-config
```

您的用户还可以使用`--provider`标志发布您的包服务提供商定义的所有可发布文件：

```shell
php artisan vendor:publish --provider="Your\Package\ServiceProvider"
```
