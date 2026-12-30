# 上下文

- [简介](#introduction)
    - [它是如何运作的](#how-it-works)
- [捕捉上下文](#capturing-context)
    - [堆栈](#stacks)
- [检索上下文](#retrieving-context)
    - [确定项目是否存在](#determining-item-existence)
- [删除上下文](#removing-context)
- [隐藏的上下文](#hidden-context)
- [事件](#events)
    - [序列化上下文](#dehydrating)
    - [填充](#hydrated)

<a name="introduction"></a>
## 简介

Laravel的“上下文”功能使您能够在应用程序中执行的请求、任务和命令中捕获、检索和共享信息。这些捕获的信息也包含在应用程序写入的日志中，使您可以更深入地了解写入日志条目之前发生的周围代码执行历史记录，并允许您跟踪整个分布式系统的执行流。

<a name="how-it-works"></a>
### 它是如何运作的

了解Laravel的上下文功能的最佳方法是使用内置日志记录功能来查看它的实际情况。首先，您可以[将信息添加到上下文中](#capturing-context)使用`Context`门面。在此示例中，我们将使用[中间件](/docs/{{version}}/middleware)将请求 URL 和唯一的跟踪 ID 添加到每个传入请求的上下文中：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Context;
use Illuminate\Support\Str;
use Symfony\Component\HttpFoundation\Response;

class AddContext
{
    /**
     * Handle an incoming request.
     */
    public function handle(Request $request, Closure $next): Response
    {
        Context::add('url', $request->url());
        Context::add('trace_id', Str::uuid()->toString());

        return $next($request);
    }
}
```

添加到上下文的信息会自动作为元数据附加到整个请求中写入的任何[日志条目](/docs/{{version}}/logging)。将上下文附加为元数据可以使传递到各个日志条目的信息与通过`Context`共享的信息区分开来。例如，假设我们写入以下日志条目：

```php
Log::info('User authenticated.', ['auth_id' => Auth::id()]);
```

写入的日志将包含传递给日志条目的`auth_id`，但它也将包含上下文的`url`和`trace_id`作为元数据：

```text
User authenticated. {"auth_id":27} {"url":"https://example.com/login","trace_id":"e04e1a11-e75c-4db3-b5b5-cfef4ef56697"}
```

添加到上下文的信息也可用于分派到队列的任务。例如，假设我们在向上下文添加一些信息后将`ProcessPodcast`任务分派到队列：

```php
// In our middleware...
Context::add('url', $request->url());
Context::add('trace_id', Str::uuid()->toString());

// In our controller...
ProcessPodcast::dispatch($podcast);
```

当任务被调度时，当前存储在上下文中的任何信息都会被捕获并与任务共享。然后，在任务执行时，捕获的信息会被合并回当前上下文中。因此，如果我们的任务的处理方法是写入日志：

```php
class ProcessPodcast implements ShouldQueue
{
    use Queueable;

    // ...

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        Log::info('Processing podcast.', [
            'podcast_id' => $this->podcast->id,
        ]);

        // ...
    }
}
```

生成的日志条目将包含在最初分派任务的请求期间添加到上下文的信息：

```text
Processing podcast. {"podcast_id":95} {"url":"https://example.com/login","trace_id":"e04e1a11-e75c-4db3-b5b5-cfef4ef56697"}
```

尽管我们重点关注Laravel上下文的内置日志记录相关功能，但以下文档将说明上下文如何允许您跨 HTTP 请求/队列任务边界共享信息，甚至如何添加未用日志条目写入的[隐藏上下文数据](#hidden-context)。

<a name="capturing-context"></a>
## 捕捉上下文

您可以使用`Context`门面的`add`方法在当前上下文中存储信息：

```php
use Illuminate\Support\Facades\Context;

Context::add('key', 'value');
```

要一次添加多个项目，您可以将关联数组传递给`add`方法：

```php
Context::add([
    'first_key' => 'value',
    'second_key' => 'value',
]);
```

`add`方法将覆盖共享相同密钥的任何现有值。如果您只想在键不存在的情况下向上下文添加信息，则可以使用`addIf`方法：

```php
Context::add('key', 'first');

Context::get('key');
// "first"

Context::addIf('key', 'second');

Context::get('key');
// "first"
```

Context 还提供了增加或减少给定键的便捷方法。这两种方法都至少接受一个参数：要跟踪的密钥。可以提供第二个参数来指定键应增加或减少的量：

```php
Context::increment('records_added');
Context::increment('records_added', 5);

Context::decrement('records_added');
Context::decrement('records_added', 5);
```

<a name="conditional-context"></a>
#### 条件上下文

`when`方法可用于根据给定条件将数据添加到上下文中。如果给定条件评估为`true`，则将调用提供给`when`方法的第一个闭包，而如果条件评估为`false`，则将调用第二个闭包：

```php
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Context;

Context::when(
    Auth::user()->isAdmin(),
    fn ($context) => $context->add('permissions', Auth::user()->permissions),
    fn ($context) => $context->add('permissions', []),
);
```

<a name="scoped-context"></a>
#### 范围上下文

`scope`方法提供了一种在给定回调执行期间临时修改上下文并在回调执行完成时将上下文恢复到原始状态的方法。此外，您可以在闭包执行时传递应合并到上下文中的额外数据（作为第二个和第三个参数）。

```php
use Illuminate\Support\Facades\Context;
use Illuminate\Support\Facades\Log;

Context::add('trace_id', 'abc-999');
Context::addHidden('user_id', 123);

Context::scope(
    function () {
        Context::add('action', 'adding_friend');

        $userId = Context::getHidden('user_id');

        Log::debug("Adding user [{$userId}] to friends list.");
        // Adding user [987] to friends list.  {"trace_id":"abc-999","user_name":"taylor_otwell","action":"adding_friend"}
    },
    data: ['user_name' => 'taylor_otwell'],
    hidden: ['user_id' => 987],
);

Context::all();
// [
//     'trace_id' => 'abc-999',
// ]

Context::allHidden();
// [
//     'user_id' => 123,
// ]
```

> [!WARNING]
> 如果上下文中的对象在作用域闭包内被修改，则该变化将反映在作用域之外。

<a name="stacks"></a>
### 堆栈

Context 提供了创建“堆栈”的能力，“堆栈”是按添加顺序存储的数据列表。可以通过调用`push`方法向堆栈添加信息：

```php
use Illuminate\Support\Facades\Context;

Context::push('breadcrumbs', 'first_value');

Context::push('breadcrumbs', 'second_value', 'third_value');

Context::get('breadcrumbs');
// [
//     'first_value',
//     'second_value',
//     'third_value',
// ]
```

堆栈可用于捕获有关请求的历史信息，例如整个应用程序中发生的事件。例如，您可以创建一个事件监听器，以便在每次执行查询时推送到堆栈，将查询 SQL 和持续时间捕获为元组：

```php
use Illuminate\Support\Facades\Context;
use Illuminate\Support\Facades\DB;

// In AppServiceProvider.php...
DB::listen(function ($event) {
    Context::push('queries', [$event->time, $event->sql]);
});
```

可以使用`stackContains`和`hiddenStackContains`方法判断一个值是否在堆栈中：

```php
if (Context::stackContains('breadcrumbs', 'first_value')) {
    //
}

if (Context::hiddenStackContains('secrets', 'first_value')) {
    //
}
```

`stackContains`和`hiddenStackContains`方法还接受闭包作为第二个参数，允许对值比较操作进行更多控制：

```php
use Illuminate\Support\Facades\Context;
use Illuminate\Support\Str;

return Context::stackContains('breadcrumbs', function ($value) {
    return Str::startsWith($value, 'query_');
});
```

<a name="retrieving-context"></a>
## 检索上下文

您可以使用`Context`门面的`get`方法从上下文中检索信息：

```php
use Illuminate\Support\Facades\Context;

$value = Context::get('key');
```

`only`和`except`方法可用于检索上下文中的信息子集：

```php
$data = Context::only(['first_key', 'second_key']);

$data = Context::except(['first_key']);
```

`pull`方法可用于从上下文中检索信息并立即将其从上下文中删除：

```php
$value = Context::pull('key');
```

如果上下文数据存储在[堆栈](#stacks)中，则可以使用`pop`方法从堆栈中弹出项目：

```php
Context::push('breadcrumbs', 'first_value', 'second_value');

Context::pop('breadcrumbs');
// second_value

Context::get('breadcrumbs');
// ['first_value']
```

`remember`和`rememberHidden`方法可用于从上下文中检索信息，同时如果请求的信息不存在，则将上下文值设置为给定闭包返回的值：

```php
$permissions = Context::remember(
    'user-permissions',
    fn () => $user->permissions,
);
```

如果你想检索上下文中存储的所有信息，可以调用`all`方法：

```php
$data = Context::all();
```

<a name="determining-item-existence"></a>
### 确定项目是否存在

您可以使用`has`和`missing`方法来确定上下文是否为给定的键存储了任何值：

```php
use Illuminate\Support\Facades\Context;

if (Context::has('key')) {
    // ...
}

if (Context::missing('key')) {
    // ...
}
```

无论存储的值如何，`has`方法都会返回`true`。因此，例如，具有`null`值的键将被视为存在：

```php
Context::add('key', null);

Context::has('key');
// true
```

<a name="removing-context"></a>
## 删除上下文

`forget`方法可用于从当前上下文中删除键及其值：

```php
use Illuminate\Support\Facades\Context;

Context::add(['first_key' => 1, 'second_key' => 2]);

Context::forget('first_key');

Context::all();

// ['second_key' => 2]
```

通过向`forget`方法提供一个数组，您可能会一次忘记几个键：

```php
Context::forget(['first_key', 'second_key']);
```

<a name="hidden-context"></a>
## 隐藏的上下文

上下文提供了存储“隐藏”数据的能力。此隐藏信息不会附加到日志中，并且无法通过上面记录的数据检索方法访问。 Context 提供了一组不同的方法来与隐藏的上下文信息进行交互：

```php
use Illuminate\Support\Facades\Context;

Context::addHidden('key', 'value');

Context::getHidden('key');
// 'value'

Context::get('key');
// null
```

“隐藏”方法反映了上面记录的非隐藏方法的功能：

```php
Context::addHidden(/* ... */);
Context::addHiddenIf(/* ... */);
Context::pushHidden(/* ... */);
Context::getHidden(/* ... */);
Context::pullHidden(/* ... */);
Context::popHidden(/* ... */);
Context::onlyHidden(/* ... */);
Context::exceptHidden(/* ... */);
Context::allHidden(/* ... */);
Context::hasHidden(/* ... */);
Context::missingHidden(/* ... */);
Context::forgetHidden(/* ... */);
```

<a name="events"></a>
## 事件

Context 调度两个事件，使您能够钩子上下文的填充和脱水过程。

为了说明如何使用这些事件，想象一下在应用程序的中间件中，您根据传入 HTTP 请求的`Accept-Language`标头设置`app.locale`配置值。上下文的事件允许您在请求期间捕获该值并将其恢复到队列上，确保队列上发送的通知具有正确的`app.locale`值。我们可以使用上下文的事件和[隐藏的](#hidden-context)数据来实现这一点，以下文档将对此进行说明。

<a name="dehydrating"></a>
### 序列化上下文

每当任务被分派到队列时，上下文中的数据就会“脱水”并与任务的有效负载一起捕获。 `Context::dehydrating`方法允许您注册一个将在脱水过程中调用的闭包。在此闭包中，您可以更改将与队列任务共享的数据。

通常，您应该在应用程序的`AppServiceProvider`类的`boot`方法中注册`dehydrating`回调：

```php
use Illuminate\Log\Context\Repository;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\Context;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Context::dehydrating(function (Repository $context) {
        $context->addHidden('locale', Config::get('app.locale'));
    });
}
```

> [!NOTE]
> 您不应该在`dehydrating`回调中使用`Context`门面，因为这会改变当前进程的上下文。确保您仅对传递给回调的存储库进行更改。

<a name="hydrated"></a>
### 填充

每当队列任务开始在队列上执行时，与该任务共享的任何上下文都将“填充”回当前上下文。 `Context::hydrated`方法允许您注册一个将在填充过程中调用的闭包。

通常，您应该在应用程序的`AppServiceProvider`类的`boot`方法中注册`hydrated`回调：

```php
use Illuminate\Log\Context\Repository;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\Facades\Context;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Context::hydrated(function (Repository $context) {
        if ($context->hasHidden('locale')) {
            Config::set('app.locale', $context->getHidden('locale'));
        }
    });
}
```

> [!NOTE]
> 您不应在`hydrated`回调中使用`Context`门面，而应确保仅对传递给回调的存储库进行更改。
