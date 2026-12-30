# 视图

- [简介](#introduction)
    - [在 React / Svelte / Vue 中编写视图](#writing-views-in-react-svelte-or-vue)
- [创建和渲染视图](#creating-and-rendering-views)
    - [嵌套视图目录](#nested-view-directories)
    - [创建第一个可用视图](#creating-the-first-available-view)
    - [确定视图是否存在](#determining-if-a-view-exists)
- [将数据传递到视图](#passing-data-to-views)
    - [与所有视图共享数据](#sharing-data-with-all-views)
- [查看作曲家](#view-composers)
    - [查看创作者](#view-creators)
- [优化视图](#optimizing-views)

<a name="introduction"></a>
## 简介

当然，直接从路由和控制器返回整个 HTML 文档字符串是不切实际的。值得庆幸的是，视图提供了一种将所有 HTML 放入单独文件中的便捷方法。

视图将控制器/应用程序逻辑与表示逻辑分开，并存储在`resources/views`目录中。当使用Laravel时，视图模板通常使用[Blade 模板语言](/docs/{{version}}/blade)来编写。一个简单的视图可能看起来像这样：

```blade
<!-- View stored in resources/views/greeting.blade.php -->

<html>
    <body>
        <h1>Hello, {{ $name }}</h1>
    </body>
</html>
```

由于该视图存储在`resources/views/greeting.blade.php`，我们可以使用全局`view`助手返回它，如下所示：

```php
Route::get('/', function () {
    return view('greeting', ['name' => 'James']);
});
```

> [!NOTE]
> 正在寻找有关如何编写Blade模板的更多信息？查看完整的[Blade 文档](/docs/{{version}}/blade)以开始使用。

<a name="writing-views-in-react-svelte-or-vue"></a>
### 在 React / Svelte / Vue 中编写视图

许多开发人员开始更喜欢使用 React、Svelte 或 Vue 来编写模板，而不是通过Blade在PHP中编写前端模板。 Laravel让这一切变得轻松，这要归功于[Inertia](https://inertiajs.com/)，这个库可以轻松地将你的 React / Svelte / Vue 前端连接到你的Laravel后端，而无需构建 SPA 的典型复杂性。

我们的[React、Svelte 和 Vue 应用程序入门套件](/docs/{{version}}/starter-kits)为您的下一个Laravel由Inertia提供支持的应用程序提供了一个良好的起点。

<a name="creating-and-rendering-views"></a>
## 创建和渲染视图

您可以通过在应用程序的`resources/views`目录中放置一个扩展名为`.blade.php`的文件或使用`make:view` Artisan命令来创建视图：

```shell
php artisan make:view greeting
```

`.blade.php`扩展名通知框架该文件包含[Blade 模板](/docs/{{version}}/blade)。 Blade模板包含 HTML 以及Blade指令，可让您轻松回显值、创建“if”语句、迭代数据等。

创建视图后，您可以使用全局`view`助手从应用程序的路由或控制器之一返回它：

```php
Route::get('/', function () {
    return view('greeting', ['name' => 'James']);
});
```

也可以使用`View`门面返回视图：

```php
use Illuminate\Support\Facades\View;

return View::make('greeting', ['name' => 'James']);
```

可以看到，传递给`view`助手的第一个参数对应于`resources/views`目录中的视图文件的名称。第二个参数是应可供视图使用的数据数组。在本例中，我们传递`name`变量，该变量使用[Blade语法](/docs/{{version}}/blade)显示在视图中。

<a name="nested-view-directories"></a>
### 嵌套视图目录

视图也可以嵌套在`resources/views`目录的子目录中。 “点”表示法可用于引用嵌套视图。例如，如果您的视图存储在`resources/views/admin/profile.blade.php`，您可以从应用程序的路由/控制器之一返回它，如下所示：

```php
return view('admin.profile', $data);
```

> [!WARNING]
> 查看目录名称不应包含`.`字符。

<a name="creating-the-first-available-view"></a>
### 创建第一个可用视图

使用`View`门面的`first`方法，您可以创建给定视图数组中存在的第一个视图。如果您的应用程序或包允许自定义或覆盖视图，这可能很有用：

```php
use Illuminate\Support\Facades\View;

return View::first(['custom.admin', 'admin'], $data);
```

<a name="determining-if-a-view-exists"></a>
### 确定视图是否存在

如果需要判断视图是否存在，可以使用`View`门面。如果视图存在，`exists`方法将返回`true`：

```php
use Illuminate\Support\Facades\View;

if (View::exists('admin.profile')) {
    // ...
}
```

<a name="passing-data-to-views"></a>
## 将数据传递到视图

正如您在前面的示例中看到的，您可以将数据数组传递给视图以使该数据可供视图使用：

```php
return view('greetings', ['name' => 'Victoria']);
```

以这种方式传递信息时，数据应该是带有键/值对的数组。向视图提供数据后，您可以使用数据的键（例如`<?php echo $name; ?>`）访问视图中的每个值。

作为将完整数据数组传递给`view`辅助函数的替代方法，您可以使用`with`方法将单独的数据添加到视图中。 `with`方法返回视图对象的实例，以便您可以在返回视图之前继续链接方法：

```php
return view('greeting')
    ->with('name', 'Victoria')
    ->with('occupation', 'Astronaut');
```

<a name="sharing-data-with-all-views"></a>
### 与所有视图共享数据

有时，您可能需要与应用程序呈现的所有视图共享数据。您可以使用`View`门面的`share`方法来执行此操作。通常，您应该在服务提供商的`boot`方法中调用`share`方法。您可以随意将它们添加到`App\Providers\AppServiceProvider`类中或生成一个单独的服务提供者来容纳它们：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\View;
use Illuminate\Support\ServiceProvider;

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
        View::share('key', 'value');
    }
}
```

<a name="view-composers"></a>
## 查看作曲家

视图编辑器是渲染视图时调用的回调或类方法。如果您希望在每次呈现视图时将数据绑定到视图，视图编辑器可以帮助您将该逻辑组织到单个位置。如果应用程序中的多个路由或控制器返回相同的视图并且始终需要特定的数据，则视图编辑器可能特别有用。

通常，视图编辑器将在您的应用程序之一的[服务提供商](/docs/{{version}}/providers)中注册。在这个例子中，我们假设`App\Providers\AppServiceProvider`将容纳这个逻辑。

我们将使用`View`facade 的`composer`方法来注册视图编辑器。 Laravel不包含基于类的视图编辑器的默认目录，因此您可以随意组织它们。例如，您可以创建一个`app/View/Composers`目录来容纳应用程序的所有视图编辑器：

```php
<?php

namespace App\Providers;

use App\View\Composers\ProfileComposer;
use Illuminate\Support\Facades;
use Illuminate\Support\ServiceProvider;
use Illuminate\View\View;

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
        // Using class-based composers...
        Facades\View::composer('profile', ProfileComposer::class);

        // Using closure-based composers...
        Facades\View::composer('welcome', function (View $view) {
            // ...
        });

        Facades\View::composer('dashboard', function (View $view) {
            // ...
        });
    }
}
```

现在我们已经注册了composer，每次渲染`profile`视图时都会执行`App\View\Composers\ProfileComposer`类的`compose`方法。我们来看一个composer类的例子：

```php
<?php

namespace App\View\Composers;

use App\Repositories\UserRepository;
use Illuminate\View\View;

class ProfileComposer
{
    /**
     * Create a new profile composer.
     */
    public function __construct(
        protected UserRepository $users,
    ) {}

    /**
     * Bind data to the view.
     */
    public function compose(View $view): void
    {
        $view->with('count', $this->users->count());
    }
}
```

正如您所看到的，所有视图编辑器都是通过[服务容器](/docs/{{version}}/container)解析的，因此您可以在编辑器的构造函数中键入提示所需的任何依赖项。

<a name="attaching-a-composer-to-multiple-views"></a>
#### 将Composer附加到多个视图

您可以通过将视图数组作为第一个参数传递给`composer`方法，将视图编辑器一次附加到多个视图：

```php
use App\Views\Composers\MultiComposer;
use Illuminate\Support\Facades\View;

View::composer(
    ['profile', 'dashboard'],
    MultiComposer::class
);
```

`composer`方法还接受`*`字符作为通配符，允许您将作曲家附加到所有视图：

```php
use Illuminate\Support\Facades;
use Illuminate\View\View;

Facades\View::composer('*', function (View $view) {
    // ...
});
```

<a name="view-creators"></a>
### 查看创作者

视图“创建者”与视图编辑器非常相似；但是，它们在视图实例化后立即执行，而不是等到视图即将渲染时执行。要注册视图创建者，请使用`creator`方法：

```php
use App\View\Creators\ProfileCreator;
use Illuminate\Support\Facades\View;

View::creator('profile', ProfileCreator::class);
```

<a name="optimizing-views"></a>
## 优化视图

默认情况下，Blade模板视图是按需编译的。当执行渲染视图的请求时，Laravel将确定该视图的编译版本是否存在。如果该文件存在，Laravel将确定未编译视图的修改时间是否比已编译视图更新。如果编译视图不存在，或者未编译视图被修改，Laravel将重新编译视图。

在请求期间编译视图可能会对性能产生较小的负面影响，因此Laravel提供`view:cache` Artisan命令来预编译应用程序使用的所有视图。为了提高性能，您可能希望在部署过程中运行此命令：

```shell
php artisan view:cache
```

您可以使用`view:clear`命令来清除视图缓存：

```shell
php artisan view:clear
```
