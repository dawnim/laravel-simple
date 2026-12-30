# 模拟测试

- [简介](#introduction)
- [模拟对象](#mocking-objects)
- [模拟门面](#mocking-facades)
    - [门面间谍](#facade-spies)
- [与时间互动](#interacting-with-time)

<a name="introduction"></a>
## 简介

在测试Laravel个应用程序时，您可能希望“模拟”应用程序的某些方面，以便它们在给定测试期间不会实际执行。例如，在测试调度事件的控制器时，您可能希望模拟事件监听器，以便它们在测试期间不会实际执行。这允许您只测试控制器的 HTTP 响应，而不必担心事件监听器的执行，因为事件监听器可以在自己的测试用例中进行测试。

Laravel提供了开箱即用的模拟事件、任务和其他门面的有用方法。这些帮助器主要在 Mockery 之上提供一个便利层，因此您不必手动进行复杂的 Mockery 方法调用。

<a name="mocking-objects"></a>
## 模拟对象

当模拟将通过Laravel的[服务容器](/docs/{{version}}/container)注入到应用程序中的对象时，您需要将模拟实例作为`instance`绑定绑定到容器中。这将指示容器使用对象的模拟实例，而不是构造对象本身：

```php tab=Pest
use App\Service;
use Mockery;
use Mockery\MockInterface;

test('something can be mocked', function () {
    $this->instance(
        Service::class,
        Mockery::mock(Service::class, function (MockInterface $mock) {
            $mock->expects('process');
        })
    );
});
```

```php tab=PHPUnit
use App\Service;
use Mockery;
use Mockery\MockInterface;

public function test_something_can_be_mocked(): void
{
    $this->instance(
        Service::class,
        Mockery::mock(Service::class, function (MockInterface $mock) {
            $mock->expects('process');
        })
    );
}
```

为了更方便，您可以使用Laravel的测试用例基类提供的`mock`方法。例如，以下示例与上面的示例等效：

```php
use App\Service;
use Mockery\MockInterface;

$mock = $this->mock(Service::class, function (MockInterface $mock) {
    $mock->expects('process');
});
```

当你只需要模拟一个对象的几个方法时，可以使用`partialMock`方法。未被mock的方法在调用时会正常执行：

```php
use App\Service;
use Mockery\MockInterface;

$mock = $this->partialMock(Service::class, function (MockInterface $mock) {
    $mock->expects('process');
});
```

同样，如果您想对一个对象进行[间谍](http://docs.mockery.io/en/latest/reference/spies.html)，Laravel的基本测试用例类提供`spy`方法作为`Mockery::spy`方法的便捷包装。间谍与模拟类似；然而，间谍会记录间谍和正在测试的代码之间的任何交互，允许您在代码执行后做出断言：

```php
use App\Service;

$spy = $this->spy(Service::class);

// ...

$spy->shouldHaveReceived('process');
```

<a name="mocking-facades"></a>
## 模拟门面

与传统的静态方法调用不同，[外墙](/docs/{{version}}/facades)（包括[实时门面](/docs/{{version}}/facades#real-time-facades)）可能会被mock。与传统静态方法相比，这提供了很大的优势，并为您提供了与使用传统依赖注入时相同的可测试性。测试时，您可能经常想要模拟对发生在控制器之一中的Laravel门面的调用。例如，考虑以下控制器操作：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\Cache;

class UserController extends Controller
{
    /**
     * Retrieve a list of all users of the application.
     */
    public function index(): array
    {
        $value = Cache::get('key');

        return [
            // ...
        ];
    }
}
```

我们可以使用`expects`方法来模拟对`Cache`门面的调用，该方法将返回[嘲讽](https://github.com/padraic/mockery)模拟的实例。由于门面实际上是由Laravel [服务容器](/docs/{{version}}/container)解析和管理的，因此它们比典型的静态类具有更多的可测试性。例如，让我们模拟调用`Cache`门面的`get`方法：

```php tab=Pest
<?php

use Illuminate\Support\Facades\Cache;

test('get index', function () {
    Cache::expects('get')
        ->with('key')
        ->andReturn('value');

    $response = $this->get('/users');

    // ...
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Support\Facades\Cache;
use Tests\TestCase;

class UserControllerTest extends TestCase
{
    public function test_get_index(): void
    {
        Cache::expects('get')
            ->with('key')
            ->andReturn('value');

        $response = $this->get('/users');

        // ...
    }
}
```

> [!WARNING]
> 你不应该嘲笑`Request`门面。相反，在运行测试时将所需的输入传递到[HTTP测试方法](/docs/{{version}}/http-tests)，例如`get`和`post`。同样，不要模拟`Config`门面，而是在测试中调用`Config::set`方法。

<a name="facade-spies"></a>
### 门面间谍

如果你想在某个门面上执行[间谍](http://docs.mockery.io/en/latest/reference/spies.html)，你可以在相应的门面上调用`spy`方法。间谍与模拟类似；然而，间谍会记录间谍和正在测试的代码之间的任何交互，允许您在代码执行后做出断言：

```php tab=Pest
<?php

use Illuminate\Support\Facades\Cache;

test('values are stored in cache', function () {
    Cache::spy();

    $response = $this->get('/');

    $response->assertStatus(200);

    Cache::shouldHaveReceived('put')->with('name', 'Taylor', 10);
});
```

```php tab=PHPUnit
use Illuminate\Support\Facades\Cache;

public function test_values_are_stored_in_cache(): void
{
    Cache::spy();

    $response = $this->get('/');

    $response->assertStatus(200);

    Cache::shouldHaveReceived('put')->with('name', 'Taylor', 10);
}
```

<a name="interacting-with-time"></a>
## 与时间互动

测试时，有时可能需要修改helper返回的时间，如`now`或`Illuminate\Support\Carbon::now()`。值得庆幸的是，Laravel的基本功能测试类包含允许您操纵当前时间的帮助程序：

```php tab=Pest
test('time can be manipulated', function () {
    // Travel into the future...
    $this->travel(5)->milliseconds();
    $this->travel(5)->seconds();
    $this->travel(5)->minutes();
    $this->travel(5)->hours();
    $this->travel(5)->days();
    $this->travel(5)->weeks();
    $this->travel(5)->years();

    // Travel into the past...
    $this->travel(-5)->hours();

    // Travel to an explicit time...
    $this->travelTo(now()->minus(hours: 6));

    // Return back to the present time...
    $this->travelBack();
});
```

```php tab=PHPUnit
public function test_time_can_be_manipulated(): void
{
    // Travel into the future...
    $this->travel(5)->milliseconds();
    $this->travel(5)->seconds();
    $this->travel(5)->minutes();
    $this->travel(5)->hours();
    $this->travel(5)->days();
    $this->travel(5)->weeks();
    $this->travel(5)->years();

    // Travel into the past...
    $this->travel(-5)->hours();

    // Travel to an explicit time...
    $this->travelTo(now()->minus(hours: 6));

    // Return back to the present time...
    $this->travelBack();
}
```

您还可以提供各种时间旅行方法的闭包。将在指定时间冻结时间的情况下调用闭包。一旦执行关闭，时间将恢复正常：

```php
$this->travel(5)->days(function () {
    // Test something five days into the future...
});

$this->travelTo(now()->minus(days: 10), function () {
    // Test something during a given moment...
});
```

`freezeTime`方法可用于冻结当前时间。同样，`freezeSecond`方法将冻结当前时间，但在当前秒开始时：

```php
use Illuminate\Support\Carbon;

// Freeze time and resume normal time after executing closure...
$this->freezeTime(function (Carbon $time) {
    // ...
});

// Freeze time at the current second and resume normal time after executing closure...
$this->freezeSecond(function (Carbon $time) {
    // ...
});
```

正如您所期望的，上面讨论的所有方法主要用于测试时间敏感的应用程序行为，例如锁定讨论论坛上的非活动帖子：

```php tab=Pest
use App\Models\Thread;

test('forum threads lock after one week of inactivity', function () {
    $thread = Thread::factory()->create();

    $this->travel(1)->week();

    expect($thread->isLockedByInactivity())->toBeTrue();
});
```

```php tab=PHPUnit
use App\Models\Thread;

public function test_forum_threads_lock_after_one_week_of_inactivity()
{
    $thread = Thread::factory()->create();

    $this->travel(1)->week();

    $this->assertTrue($thread->isLockedByInactivity());
}
```
