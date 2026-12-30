# 门面

- [简介](#introduction)
- [何时使用门面](#when-to-use-facades)
    - [Facade 与依赖注入](#facades-vs-dependency-injection)
    - [门面与辅助函数](#facades-vs-helper-functions)
- [外墙的工作原理](#how-facades-work)
- [实时门面](#real-time-facades)
- [门面类参考](#facade-class-reference)

<a name="introduction"></a>
## 简介

在整个Laravel文档中，您将看到通过“门面”与Laravel的功能交互的代码示例。门面为应用程序的[服务容器](/docs/{{version}}/container)中可用的类提供了“静态”接口。 Laravel拥有许多门面，可以访问Laravel的几乎所有功能。

Laravel门面充当服务容器中底层类的“静态代理”，提供简洁、富有表现力的语法的好处，同时比传统静态方法保持更多的可测试性和灵活性。如果您不完全理解门面是如何工作的，那也没关系 - 只要顺其自然并继续学习Laravel即可。

Laravel的所有门面都在`Illuminate\Support\Facades`命名空间中定义。因此，我们可以像这样轻松访问门面：

```php
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Route;

Route::get('/cache', function () {
    return Cache::get('key');
});
```

在整个Laravel文档中，许多示例将使用门面来演示框架的各种功能。

<a name="helper-functions"></a>
#### 辅助函数

为了补充门面，Laravel提供了各种全局“辅助功能”，使与常见的Laravel功能交互变得更加容易。您可能与之交互的一些常见辅助函数有`view`、`response`、`url`、`config`等等。 Laravel提供的每个辅助函数都记录了其相应的功能；然而，在专用的[帮助文档](/docs/{{version}}/helpers)中可以找到完整的列表。

例如，我们可以简单地使用`response`函数，而不是使用`Illuminate\Support\Facades\Response`门面来生成JSON响应。由于辅助函数是全局可用的，因此您无需导入任何类即可使用它们：

```php
use Illuminate\Support\Facades\Response;

Route::get('/users', function () {
    return Response::json([
        // ...
    ]);
});

Route::get('/users', function () {
    return response()->json([
        // ...
    ]);
});
```

<a name="when-to-use-facades"></a>
## 何时使用门面

外墙有很多好处。它们提供了简洁、易记的语法，允许您使用Laravel的功能，而无需记住必须手动注入或配置的长类名。此外，由于它们对PHP动态方法的独特使用，它们很容易测试。

然而，使用外墙时必须小心。门面的主要危险是“范围蔓延”。由于门面非常易于使用并且不需要注入，因此可以很容易地让您的类继续增长并在单个类中使用许多门面。使用依赖注入，大型构造函数向您提供的视觉反馈表明您的类变得太大，从而减轻了这种潜力。因此，在使用门面时，请特别注意班级的规模，以使其责任范围保持狭窄。如果您的班级规模太大，请考虑将其分成多个较小的班级。

<a name="facades-vs-dependency-injection"></a>
### Facade 与依赖注入

依赖注入的主要好处之一是能够交换注入类的实现。这在测试期间非常有用，因为您可以注入模拟或存根并断言在存根上调用了各种方法。

通常，不可能模拟或存根真正的静态类方法。然而，由于门面使用动态方法来代理对从服务容器解析的对象的方法调用，因此我们实际上可以像测试注入的类实例一样测试门面。例如，给定以下路由：

```php
use Illuminate\Support\Facades\Cache;

Route::get('/cache', function () {
    return Cache::get('key');
});
```

使用Laravel的门面测试方法，我们可以编写以下测试来验证`Cache::get`方法是否使用我们期望的参数调用：

```php tab=Pest
use Illuminate\Support\Facades\Cache;

test('basic example', function () {
    Cache::shouldReceive('get')
        ->with('key')
        ->andReturn('value');

    $response = $this->get('/cache');

    $response->assertSee('value');
});
```

```php tab=PHPUnit
use Illuminate\Support\Facades\Cache;

/**
 * A basic functional test example.
 */
public function test_basic_example(): void
{
    Cache::shouldReceive('get')
        ->with('key')
        ->andReturn('value');

    $response = $this->get('/cache');

    $response->assertSee('value');
}
```

<a name="facades-vs-helper-functions"></a>
### 门面与辅助函数

除了门面之外，Laravel还包括各种“辅助”功能，可以执行常见任务，例如生成视图、触发事件、调度任务或发送 HTTP 响应。其中许多辅助函数执行与相应门面相同的功能。例如，这个门面调用和助手调用是等效的：

```php
return Illuminate\Support\Facades\View::make('profile');

return view('profile');
```

门面和辅助函数之间绝对没有实际区别。使用辅助函数时，您仍然可以像测试相应的门面一样测试它们。例如，给定以下路由：

```php
Route::get('/cache', function () {
    return cache('key');
});
```

`cache`助手将调用`Cache`门面底层类的`get`方法。因此，即使我们使用辅助函数，我们也可以编写以下测试来验证是否使用我们期望的参数调用该方法：

```php
use Illuminate\Support\Facades\Cache;

/**
 * A basic functional test example.
 */
public function test_basic_example(): void
{
    Cache::shouldReceive('get')
        ->with('key')
        ->andReturn('value');

    $response = $this->get('/cache');

    $response->assertSee('value');
}
```

<a name="how-facades-work"></a>
## 外墙的工作原理

在Laravel应用程序中，门面是一个提供对容器中对象的访问的类。实现这项工作的机器属于`Facade`类。 Laravel的门面，以及您创建的任何自定义门面，都将扩展基本`Illuminate\Support\Facades\Facade`类。

`Facade`基类使用`__callStatic()`魔术方法来推迟从门面到从容器解析的对象的调用。在下面的例子中，调用了Laravel缓存系统。浏览一下这段代码，人们可能会假设在`Cache`类上调用了静态`get`方法：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\Cache;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show the profile for the given user.
     */
    public function showProfile(string $id): View
    {
        $user = Cache::get('user:'.$id);

        return view('profile', ['user' => $user]);
    }
}
```

请注意，在文件顶部附近，我们正在“导入”`Cache`门面。该门面充当访问`Illuminate\Contracts\Cache\Factory`接口的底层实现的代理。我们使用门面进行的任何调用都将被传递到Laravel缓存服务的底层实例。

如果我们看一下`Illuminate\Support\Facades\Cache`类，你会发现没有静态方法`get`：

```php
class Cache extends Facade
{
    /**
     * Get the registered name of the component.
     */
    protected static function getFacadeAccessor(): string
    {
        return 'cache';
    }
}
```

相反，`Cache`门面扩展了`Facade`基类并定义了`getFacadeAccessor()`方法。该方法的作用是返回服务容器绑定的名称。当用户引用`Cache`门面上的任何静态方法时，Laravel解析来自[服务容器](/docs/{{version}}/container)的`cache`绑定，并针对该对象运行请求的方法（在本例中为`get`）。

<a name="real-time-facades"></a>
## 实时门面

使用实时门面，您可以将应用程序中的任何类视为门面。为了说明如何使用它，我们首先检查一些不使用实时门面的代码。例如，假设我们的`Podcast`模型有一个`publish`方法。然而，为了发布播客，我们需要注入一个`Publisher`实例：

```php
<?php

namespace App\Models;

use App\Contracts\Publisher;
use Illuminate\Database\Eloquent\Model;

class Podcast extends Model
{
    /**
     * Publish the podcast.
     */
    public function publish(Publisher $publisher): void
    {
        $this->update(['publishing' => now()]);

        $publisher->publish($this);
    }
}
```

将发布者实现注入到方法中可以让我们轻松地单独测试该方法，因为我们可以模拟注入的发布者。然而，它要求我们每次调用`publish`方法时始终传递一个发布者实例。使用实时门面，我们可以保持相同的可测试性，同时不需要显式传递`Publisher`实例。要生成实时门面，请在导入类的命名空间前添加`Facades`：

```php
<?php

namespace App\Models;

use App\Contracts\Publisher; // [tl! remove]
use Facades\App\Contracts\Publisher; // [tl! add]
use Illuminate\Database\Eloquent\Model;

class Podcast extends Model
{
    /**
     * Publish the podcast.
     */
    public function publish(Publisher $publisher): void // [tl! remove]
    public function publish(): void // [tl! add]
    {
        $this->update(['publishing' => now()]);

        $publisher->publish($this); // [tl! remove]
        Publisher::publish($this); // [tl! add]
    }
}
```

当使用实时门面时，发布者实现将使用出现在`Facades`前缀之后的接口或类名部分从服务容器中解析出来。测试时，我们可以使用Laravel内置的门面测试辅助工具来模拟该方法调用：

```php tab=Pest
<?php

use App\Models\Podcast;
use Facades\App\Contracts\Publisher;
use Illuminate\Foundation\Testing\RefreshDatabase;

pest()->use(RefreshDatabase::class);

test('podcast can be published', function () {
    $podcast = Podcast::factory()->create();

    Publisher::shouldReceive('publish')->once()->with($podcast);

    $podcast->publish();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Models\Podcast;
use Facades\App\Contracts\Publisher;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class PodcastTest extends TestCase
{
    use RefreshDatabase;

    /**
     * A test example.
     */
    public function test_podcast_can_be_published(): void
    {
        $podcast = Podcast::factory()->create();

        Publisher::shouldReceive('publish')->once()->with($podcast);

        $podcast->publish();
    }
}
```

<a name="facade-class-reference"></a>
## 门面类参考

下面您将找到每个门面及其底层类。这是一个有用的工具，可用于快速挖掘给定门面根的 API 文档。如果适用，还包括[服务容器绑定](/docs/{{version}}/container)键。

<div class="overflow-auto">

| 门面 | 班级 | 服务容器绑定 |
| --- | --- | --- |
| 应用程序 | [照明\基础\应用](https://api.laravel.com/docs/{{version}}/Illuminate/Foundation/Application.html) | `app` |
| Artisan | [照亮\契约\控制台\内核](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Console/Kernel.html) | &nbsp; |
| 身份验证（实例） | [照亮\契约\验证\守卫](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Auth/Guard.html) | `auth.driver` |
| 授权 | [照亮\Auth\AuthManager](https://api.laravel.com/docs/{{version}}/Illuminate/Auth/AuthManager.html) | `auth` |
| Blade | [Illuminate\View\Compilers\BladeCompiler](https://api.laravel.com/docs/{{version}}/Illuminate/View/Compilers/BladeCompiler.html) | `blade.compiler` |
| 广播（实例） | [照亮\契约\广播\广播者](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Broadcasting/Broadcaster.html) | &nbsp; |
| 广播 | [照亮\契约\广播\工厂](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Broadcasting/Factory.html) | &nbsp; |
| 巴士 | [照亮\契约\巴士\调度员](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Bus/Dispatcher.html) | &nbsp; |
| 缓存（实例） | [照亮\缓存\存储库](https://api.laravel.com/docs/{{version}}/Illuminate/Cache/Repository.html) | `cache.store` |
| 缓存 | [照亮\缓存\缓存管理器](https://api.laravel.com/docs/{{version}}/Illuminate/Cache/CacheManager.html) | `cache` |
| Cloud | [Illuminate\Foundation\Cloud\CloudManager](https://api.laravel.com/docs/{{version}}/Illuminate/Foundation/Cloud/CloudManager.html) | &nbsp; |
| 配置 | [照亮\配置\存储库](https://api.laravel.com/docs/{{version}}/Illuminate/Config/Repository.html) | `config` |
| 背景 | [照亮\日志\上下文\存储库](https://api.laravel.com/docs/{{version}}/Illuminate/Log/Context/Repository.html) | &nbsp; |
| Cookie | [照亮\Cookie\CookieJar](https://api.laravel.com/docs/{{version}}/Illuminate/Cookie/CookieJar.html) | `cookie` |
| 地穴 | [照明\加密\加密器](https://api.laravel.com/docs/{{version}}/Illuminate/Encryption/Encrypter.html) | `encrypter` |
| 日期 | [照亮\支持\DateFactory](https://api.laravel.com/docs/{{version}}/Illuminate/Support/DateFactory.html) | `date` |
| 数据库（实例） | [照亮\数据库\连接](https://api.laravel.com/docs/{{version}}/Illuminate/Database/Connection.html) | `db.connection` |
| DB | [照亮\数据库\DatabaseManager](https://api.laravel.com/docs/{{version}}/Illuminate/Database/DatabaseManager.html) | `db` |
| 事件 | [照亮\事件\调度程序](https://api.laravel.com/docs/{{version}}/Illuminate/Events/Dispatcher.html) | `events` |
| 例外情况（实例） | [照亮\契约\调试\异常处理函数](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Debug/ExceptionHandler.html) | &nbsp; |
| 例外情况 | [照亮\基础\异常\处理函数](https://api.laravel.com/docs/{{version}}/Illuminate/Foundation/Exceptions/Handler.html) | &nbsp; |
| 文件 | [照亮\文件系统\文件系统](https://api.laravel.com/docs/{{version}}/Illuminate/Filesystem/Filesystem.html) | `files` |
| 门 | [照亮\契约\身份验证\访问\门](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Auth/Access/Gate.html) | &nbsp; |
| 哈希值 | [Illuminate\Contracts\Hashing\Hasher](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Hashing/Hasher.html) | `hash` |
| HTTP | [照亮\Http\Client\Factory](https://api.laravel.com/docs/{{version}}/Illuminate/Http/Client/Factory.html) | &nbsp; |
| 郎 | [照明\翻译\翻译器](https://api.laravel.com/docs/{{version}}/Illuminate/Translation/Translator.html) | `translator` |
| 日志 | [照明\日志\LogManager](https://api.laravel.com/docs/{{version}}/Illuminate/Log/LogManager.html) | `log` |
| 邮件（实例） | [照亮\邮件\邮件程序](https://api.laravel.com/docs/{{version}}/Illuminate/Mail/Mailer.html) | `mailer` |
| 邮件 | [照亮\邮件\MailManager](https://api.laravel.com/docs/{{version}}/Illuminate/Mail/MailManager.html) | `mail.manager` |
| 通知 | [照亮\通知\ChannelManager](https://api.laravel.com/docs/{{version}}/Illuminate/Notifications/ChannelManager.html) | &nbsp; |
| 密码（实例） | [照亮\Auth\密码\PasswordBroker](https://api.laravel.com/docs/{{version}}/Illuminate/Auth/Passwords/PasswordBroker.html) | `auth.password.broker` |
| 密码 | [Illuminate\Auth\Passwords\PasswordBrokerManager](https://api.laravel.com/docs/{{version}}/Illuminate/Auth/Passwords/PasswordBrokerManager.html) | `auth.password` |
| 管道（实例） | [照明\管道\管道](https://api.laravel.com/docs/{{version}}/Illuminate/Pipeline/Pipeline.html) | &nbsp; |
| 工艺流程 | [照亮\流程\工厂](https://api.laravel.com/docs/{{version}}/Illuminate/Process/Factory.html) | &nbsp; |
| 队列（基类） | [照亮\队列\队列](https://api.laravel.com/docs/{{version}}/Illuminate/Queue/Queue.html) | &nbsp; |
| 队列（实例） | [照亮\契约\队列\队列](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Queue/Queue.html) | `queue.connection` |
| 队列 | [照亮\队列\队列管理器](https://api.laravel.com/docs/{{version}}/Illuminate/Queue/QueueManager.html) | `queue` |
| 速率限制器 | [照亮\缓存\速率限制器](https://api.laravel.com/docs/{{version}}/Illuminate/Cache/RateLimiter.html) | &nbsp; |
| 重定向 | [照亮\路由\重定向器](https://api.laravel.com/docs/{{version}}/Illuminate/Routing/Redirector.html) | `redirect` |
| Redis（实例） | [照亮\Redis\连接\连接](https://api.laravel.com/docs/{{version}}/Illuminate/Redis/Connections/Connection.html) | `redis.connection` |
| Redis | [照亮\Redis\RedisManager](https://api.laravel.com/docs/{{version}}/Illuminate/Redis/RedisManager.html) | `redis` |
| 请求 | [照亮\Http\请求](https://api.laravel.com/docs/{{version}}/Illuminate/Http/Request.html) | `request` |
| 响应（实例） | [照亮\Http\响应](https://api.laravel.com/docs/{{version}}/Illuminate/Http/Response.html) | &nbsp; |
| 回应 | [Illuminate\Contracts\Routing\ResponseFactory](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Routing/ResponseFactory.html) | &nbsp; |
| 路由 | [照亮\路由\路由器](https://api.laravel.com/docs/{{version}}/Illuminate/Routing/Router.html) | `router` |
| 时间表 | [照亮\控制台\调度\时间表](https://api.laravel.com/docs/{{version}}/Illuminate/Console/Scheduling/Schedule.html) | &nbsp; |
| 模式 | [照亮\数据库\模式\生成器](https://api.laravel.com/docs/{{version}}/Illuminate/Database/Schema/Builder.html) | &nbsp; |
| 会话（实例） | [照亮\会话\存储](https://api.laravel.com/docs/{{version}}/Illuminate/Session/Store.html) | `session.store` |
| 会话 | [照亮\会话\SessionManager](https://api.laravel.com/docs/{{version}}/Illuminate/Session/SessionManager.html) | `session` |
| 存储（实例） | [照亮\契约\文件系统\文件系统](https://api.laravel.com/docs/{{version}}/Illuminate/Contracts/Filesystem/Filesystem.html) | `filesystem.disk` |
| 存储 | [照亮\文件系统\FilesystemManager](https://api.laravel.com/docs/{{version}}/Illuminate/Filesystem/FilesystemManager.html) | `filesystem` |
| URL | [照亮\路由\UrlGenerator](https://api.laravel.com/docs/{{version}}/Illuminate/Routing/UrlGenerator.html) | `url` |
| 验证器（实例） | [照明\验证\验证器](https://api.laravel.com/docs/{{version}}/Illuminate/Validation/Validator.html) | &nbsp; |
| 验证器 | [照明\验证\工厂](https://api.laravel.com/docs/{{version}}/Illuminate/Validation/Factory.html) | `validator` |
| 视图（实例） | [照明\视图\视图](https://api.laravel.com/docs/{{version}}/Illuminate/View/View.html) | &nbsp; |
| 查看 | [照亮\视图\工厂](https://api.laravel.com/docs/{{version}}/Illuminate/View/Factory.html) | `view` |
| Vite | [照亮\基础\Vite](https://api.laravel.com/docs/{{version}}/Illuminate/Foundation/Vite.html) | &nbsp; |

</div>
