# 会话

- [简介](#introduction)
    - [配置](#configuration)
    - [驱动程序先决条件](#driver-prerequisites)
- [与会话交互](#interacting-with-the-session)
    - [检索数据](#retrieving-data)
    - [存储数据](#storing-data)
    - [一次性会话数据](#flash-data)
    - [删除数据](#deleting-data)
    - [重新生成会话 ID](#regenerating-the-session-id)
- [会话缓存](#session-cache)
- [会话阻塞](#session-blocking)
- [添加自定义会话驱动程序](#adding-custom-session-drivers)
    - [实施驱动程序](#implementing-the-driver)
    - [注册驱动程序](#registering-the-driver)

<a name="introduction"></a>
## 简介

由于 HTTP 驱动的应用程序是无状态的，因此会话提供了一种跨多个请求存储有关用户的信息的方法。该用户信息通常放置在可以从后续请求访问的持久存储/后端中。

Laravel 附带各种会话后端，可通过富有表现力的统一 API 进行访问。包括对流行后端（如[内存缓存](https://memcached.org)、[Redis](https://redis.io)）和数据库的支持。

<a name="configuration"></a>
### 配置

您的应用程序的会话配置文件存储在`config/session.php`。请务必查看此文件中可用的选项。默认情况下，Laravel配置为使用`database`会话驱动程序。

会话`driver`配置选项定义每个请求的会话数据存储位置。 Laravel包含多种驱动：

<div class="content-list" markdown="1">

- `file`-会话存储在`storage/framework/sessions`中。
- `cookie` - 会话存储在安全、加密的 cookie 中。
- `database`-会话存储在关系数据库中。
- `memcached`/`redis`-会话存储在这些快速、基于缓存的存储之一中。
- `dynamodb`-会话存储在AWS DynamoDB中。
- `array`-会话存储在PHP数组中并且不会被持久化。

</div>

> [!NOTE]
> 阵列驱动程序主要在[测试](/docs/{{version}}/testing)期间使用，并防止会话中存储的数据被持久化。

<a name="driver-prerequisites"></a>
### 驱动程序先决条件

<a name="database"></a>
#### 数据库

当使用`database`会话驱动程序时，您需要确保有一个数据库表来包含会话数据。通常，这包含在Laravel的默认`0001_01_01_000000_create_users_table.php` [数据库迁移](/docs/{{version}}/migrations)中；然而，如果由于某种原因你没有`sessions`表，你可以使用`make:session-table` Artisan命令来生成这个迁移：

```shell
php artisan make:session-table

php artisan migrate
```

<a name="redis"></a>
#### Redis

在使用Laravel的Redis会话之前，您需要通过PECL安装PhpRedisPHP扩展或通过Composer安装`predis/predis`包。有关配置Redis的更多信息，请参阅Laravel的[Redis 文档](/docs/{{version}}/redis#configuration)。

> [!NOTE]
> `SESSION_CONNECTION`环境变量，或者`session.php`配置文件中的`connection`选项，可以用来指定使用哪个Redis连接进行会话存储。

<a name="interacting-with-the-session"></a>
## 与会话交互

<a name="retrieving-data"></a>
### 检索数据

在Laravel中处理会话数据有两种主要方法：全局`session`帮助程序和通过`Request`实例。首先，让我们看看通过`Request`实例访问会话，该实例可以在路由闭包或控制器方法上进行类型提示。请记住，控制器方法依赖项是通过Laravel [服务容器](/docs/{{version}}/container)自动注入的：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show the profile for the given user.
     */
    public function show(Request $request, string $id): View
    {
        $value = $request->session()->get('key');

        // ...

        $user = $this->users->find($id);

        return view('user.profile', ['user' => $user]);
    }
}
```

当您从会话中检索项目时，您还可以将默认值作为第二个参数传递给`get`方法。如果会话中不存在指定的键，则将返回此默认值。如果将闭包作为默认值传递给`get`方法，并且请求的键不存在，则将执行闭包并返回其结果：

```php
$value = $request->session()->get('key', 'default');

$value = $request->session()->get('key', function () {
    return 'default';
});
```

<a name="the-global-session-helper"></a>
#### 全局会话助手

您也可以使用全局`session` PHP函数来检索和存储会话中的数据。当使用单个字符串参数调用`session`帮助器时，它将返回该会话密钥的值。当使用键/值对数组调用助手时，这些值将存储在会话中：

```php
Route::get('/home', function () {
    // Retrieve a piece of data from the session...
    $value = session('key');

    // Specifying a default value...
    $value = session('key', 'default');

    // Store a piece of data in the session...
    session(['key' => 'value']);
});
```

> [!NOTE]
> 通过 HTTP 请求实例使用会话与使用全局`session`助手之间几乎没有实际区别。两种方法都是[可测试的](/docs/{{version}}/testing)和`assertSessionHas`方法，该方法在您的所有测试用例中都可用。

<a name="retrieving-all-session-data"></a>
#### 检索所有会话数据

如果你想检索会话中的所有数据，可以使用`all`方法：

```php
$data = $request->session()->all();
```

<a name="retrieving-a-portion-of-the-session-data"></a>
#### 检索部分会话数据

`only`和`except`方法可用于检索会话数据的子集：

```php
$data = $request->session()->only(['username', 'email']);

$data = $request->session()->except(['username', 'email']);
```

<a name="determining-if-an-item-exists-in-the-session"></a>
#### 确定会话中是否存在项目

要确定会话中是否存在某个项目，可以使用`has`方法。如果该项存在但不存在`null`，则`has`方法返回`true`：

```php
if ($request->session()->has('users')) {
    // ...
}
```

要判断会话中是否存在某项，即使其值为`null`，也可以使用`exists`方法：

```php
if ($request->session()->exists('users')) {
    // ...
}
```

要确定某个项目是否不存在于会话中，您可以使用`missing`方法。如果该项不存在，`missing`方法返回`true`：

```php
if ($request->session()->missing('users')) {
    // ...
}
```

<a name="storing-data"></a>
### 存储数据

要在会话中存储数据，您通常会使用请求实例的`put`方法或全局`session`帮助器：

```php
// Via a request instance...
$request->session()->put('key', 'value');

// Via the global "session" helper...
session(['key' => 'value']);
```

<a name="pushing-to-array-session-values"></a>
#### 推送到数组会话值

`push`方法可用于将新值推送到作为数组的会话值上。例如，如果`user.teams`键包含团队名称数组，您可以将新值推送到数组中，如下所示：

```php
$request->session()->push('user.teams', 'developers');
```

<a name="retrieving-deleting-an-item"></a>
#### 检索和删除项目

`pull`方法将在单个语句中从会话中检索和删除项目：

```php
$value = $request->session()->pull('key', 'default');
```

<a name="incrementing-and-decrementing-session-values"></a>
#### 递增和递减会话值

如果您的会话数据包含您想要递增或递减的整数，您可以使用`increment`和`decrement`方法：

```php
$request->session()->increment('count');

$request->session()->increment('count', $incrementBy = 2);

$request->session()->decrement('count');

$request->session()->decrement('count', $decrementBy = 2);
```

<a name="flash-data"></a>
### 一次性会话数据

有时您可能希望在会话中存储项目以供下一个请求使用。您可以使用`flash`方法进行操作。使用此方法存储在会话中的数据将立即可用并且在后续 HTTP 请求期间可用。在后续的HTTP请求之后，刷新的数据将被删除。一次性会话数据主要用于短暂的状态消息：

```php
$request->session()->flash('status', 'Task was successful!');
```

如果您需要为多个请求保留 Flash 数据，您可以使用`reflash`方法，该方法将保留所有 Flash 数据以用于额外的请求。如果您只需要保留特定的Flash数据，可以使用`keep`方法：

```php
$request->session()->reflash();

$request->session()->keep(['username', 'email']);
```

如果你想只为当前请求保留你的Flash数据，你可以使用`now`方法：

```php
$request->session()->now('status', 'Task was successful!');
```

<a name="deleting-data"></a>
### 删除数据

`forget`方法将从会话中删除一条数据。如果您想删除会话中的所有数据，可以使用`flush`方法：

```php
// Forget a single key...
$request->session()->forget('name');

// Forget multiple keys...
$request->session()->forget(['name', 'status']);

$request->session()->flush();
```

<a name="regenerating-the-session-id"></a>
### 重新生成会话 ID

通常会重新生成会话 ID，以防止恶意用户对您的应用程序进行[会话固定](https://owasp.org/www-community/attacks/Session_fixation)攻击。

Laravel如果您使用Laravel [应用入门套件](/docs/{{version}}/starter-kits)或[Laravel 强化](/docs/{{version}}/fortify)之一，则在认证时自动重新生成会话ID；但如果您需要手动重新生成Session ID，可以使用`regenerate`方法：

```php
$request->session()->regenerate();
```

如果需要在一条语句中重新生成会话ID并删除会话中的所有数据，可以使用`invalidate`方法：

```php
$request->session()->invalidate();
```

<a name="session-cache"></a>
## 会话缓存

Laravel的会话缓存提供了一种便捷的方式来缓存仅限于单个用户会话的数据。与全局应用程序缓存不同，会话缓存数据会根据会话自动隔离，并在会话过期或销毁时被清除。会话缓存支持所有熟悉的[Laravel缓存方式](/docs/{{version}}/cache)，如`get`、`put`、`remember`、`forget`等，但范围仅限于当前会话。

会话缓存非常适合存储临时的、用户特定的数据，您希望在同一会话中的多个请求中保留这些数据，但不需要永久存储这些数据。这包括表单数据、临时计算、API 响应或任何其他应与特定用户会话相关联的临时数据。

可以通过会话上的`cache`方法访问会话缓存：

```php
$discount = $request->session()->cache()->get('discount');

$request->session()->cache()->put(
    'discount', 10, now()->plus(minutes: 5)
);
```

有关Laravel的缓存方法的更多信息，请参阅[缓存文档](/docs/{{version}}/cache)。

<a name="session-blocking"></a>
## 会话阻塞

> [!WARNING]
> 要利用会话阻塞，您的应用程序必须使用支持[原子锁](/docs/{{version}}/cache#atomic-locks)的缓存驱动程序。目前，这些缓存驱动包括`memcached`、`dynamodb`、`redis`、`mongodb`（包含在官方`mongodb/laravel-mongodb`包中）、`database`、`file`、`array`驱动。另外，您不可以使用`cookie`会话驱动程序。

默认情况下，Laravel允许使用同一会话的请求同时执行。因此，例如，如果您使用 JavaScript HTTP 库向应用程序发出两个 HTTP 请求，它们将同时执行。对于许多应用程序来说，这不是问题；但是，会话数据丢失可能会发生在一小部分应用程序中，这些应用程序向两个不同的应用程序端点发出并发请求，而这两个应用程序端点都将数据写入会话。

为了缓解这种情况，Laravel提供了允许您限制给定会话的并发请求的功能。首先，您可以简单地将`block`方法链接到您的路由定义上。在此示例中，对`/profile`端点的传入请求将获取会话锁。当此锁被持有时，任何对共享相同会话 ID 的`/profile`或`/order`端点的传入请求将等待第一个请求完成执行，然后再继续执行：

```php
Route::post('/profile', function () {
    // ...
})->block($lockSeconds = 10, $waitSeconds = 10);

Route::post('/order', function () {
    // ...
})->block($lockSeconds = 10, $waitSeconds = 10);
```

`block`方法接受两个可选参数。 `block`方法接受的第一个参数是会话锁在释放之前应保持的最大秒数。当然，如果请求在此时间之前完成执行，锁会提前释放。

`block`方法接受的第二个参数是请求在尝试获取会话锁时应等待的秒数。如果请求在给定的秒数内无法获得会话锁，则会抛出`Illuminate\Contracts\Cache\LockTimeoutException`。

如果这两个参数均未传递，则获取锁的时间最多为 10 秒，并且请求在尝试获取锁时将等待最多 10 秒：

```php
Route::post('/profile', function () {
    // ...
})->block();
```

<a name="adding-custom-session-drivers"></a>
## 添加自定义会话驱动程序

<a name="implementing-the-driver"></a>
### 实施驱动程序

如果现有的会话驱动程序都不满足您的应用程序的需求，Laravel可以让您编写自己的会话处理函数。您的自定义会话驱动程序应该实现PHP的内置`SessionHandlerInterface`。该接口仅包含一些简单的方法。存根 MongoDB 实现如下所示：

```php
<?php

namespace App\Extensions;

class MongoSessionHandler implements \SessionHandlerInterface
{
    public function open($savePath, $sessionName) {}
    public function close() {}
    public function read($sessionId) {}
    public function write($sessionId, $data) {}
    public function destroy($sessionId) {}
    public function gc($lifetime) {}
}
```

由于Laravel不包含容纳您的扩展的默认目录。您可以随意将它们放置在您喜欢的任何地方。在这个例子中，我们创建了一个`Extensions`目录来存放`MongoSessionHandler`。

由于这些方法的目的不太容易理解，这里概述了每种方法的目的：

<div class="content-list" markdown="1">

- `open`方法通常用于基于文件的会话存储系统。由于Laravel附带了`file`会话驱动程序，因此您很少需要在此方法中放置任何内容。您只需将此方法留空即可。
- `close`方法与`open`方法一样，通常也可以忽略。对于大多数驱动程序来说，这是不需要的。
- `read`方法应返回与给定`$sessionId`关联的会话数据的字符串版本。在驱动程序中检索或存储会话数据时，无需执行任何序列化或其他编码，因为Laravel将为您执行序列化。
- `write`方法应该将与`$sessionId`关联的给定`$data`字符串写入某个持久存储系统，例如MongoDB或您选择的其他存储系统。再次强调，你不应该执行任何序列化 - Laravel已经为你处理好了。
- `destroy`方法应该从持久存储中删除与`$sessionId`相关的数据。
- `gc`方法应该销毁早于给定`$lifetime`（秒数）的所有会话数据。对于像 Memcached 和 Redis 这样的自过期系统，此方法可以留空。

</div>

<a name="registering-the-driver"></a>
### 注册驱动程序

一旦你的驱动程序被实现，你就可以用Laravel注册它。要添加额外的驱动程序到Laravel的会话后端，您可以使用`Session` [门面](/docs/{{version}}/facades)提供的`extend`方法。您应该从[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用`extend`方法。您可以从现有的`App\Providers\AppServiceProvider`中执行此操作或创建一个全新的提供程序：

```php
<?php

namespace App\Providers;

use App\Extensions\MongoSessionHandler;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\Facades\Session;
use Illuminate\Support\ServiceProvider;

class SessionServiceProvider extends ServiceProvider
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
        Session::extend('mongo', function (Application $app) {
            // Return an implementation of SessionHandlerInterface...
            return new MongoSessionHandler;
        });
    }
}
```

注册会话驱动程序后，您可以使用`SESSION_DRIVER`环境变量或在应用程序的`config/session.php`配置文件中指定`mongo`驱动程序作为应用程序的会话驱动程序。
