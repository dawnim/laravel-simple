# 限流

- [简介](#introduction)
    - [缓存配置](#cache-configuration)
- [基本用法](#basic-usage)
    - [手动增加尝试次数](#manually-incrementing-attempts)
    - [清算尝试](#clearing-attempts)

<a name="introduction"></a>
## 简介

Laravel包括一个简单易用的速率限制抽象，它与应用程序的[缓存](cache)结合使用，提供了一种简单的方法来限制指定时间窗口内的任何操作。

> [!NOTE]
> 如果您对传入 HTTP 请求进行速率限制感兴趣，请参阅[速率限制器中间件文档](/docs/{{version}}/routing#rate-limiting)。

<a name="cache-configuration"></a>
### 缓存配置

通常，速率限制器利用应用程序的`cache`配置文件中的`default`键定义的默认应用程序缓存。但是，您可以通过在应用程序的`cache`配置文件中定义`limiter`键来指定速率限制器应使用哪个缓存驱动程序：

```php
'default' => env('CACHE_STORE', 'database'),

'limiter' => 'redis', // [tl! add]
```

<a name="basic-usage"></a>
## 基本用法

`Illuminate\Support\Facades\RateLimiter`门面可用于与速率限制器交互。速率限制器提供的最简单的方法是`attempt`方法，该方法将给定回调的速率限制在给定的秒数内。

当回调没有剩余可用尝试时，`attempt`方法返回`false`；否则，`attempt`方法将返回回调结果或`true`。 `attempt`方法接受的第一个参数是速率限制器“key”，它可以是您选择的任何表示速率限制的操作的字符串：

```php
use Illuminate\Support\Facades\RateLimiter;

$executed = RateLimiter::attempt(
    'send-message:'.$user->id,
    $perMinute = 5,
    function() {
        // Send message...
    }
);

if (! $executed) {
    return 'Too many messages sent!';
}
```

如果有必要，你可以为`attempt`方法提供第四个参数，它是“衰减率”，或者是直到可用尝试被重置之前的秒数。例如，我们可以修改上面的示例以允许每两分钟五次尝试：

```php
$executed = RateLimiter::attempt(
    'send-message:'.$user->id,
    $perTwoMinutes = 5,
    function() {
        // Send message...
    },
    $decayRate = 120,
);
```

<a name="manually-incrementing-attempts"></a>
### 手动增加尝试次数

如果您想手动与速率限制器交互，可以使用多种其他方法。例如，您可以调用`tooManyAttempts`方法来确定给定的速率限制器键是否超出了其每分钟允许的最大尝试次数：

```php
use Illuminate\Support\Facades\RateLimiter;

if (RateLimiter::tooManyAttempts('send-message:'.$user->id, $perMinute = 5)) {
    return 'Too many attempts!';
}

RateLimiter::increment('send-message:'.$user->id);

// Send message...
```

当对可能同时接收多个请求的端点进行速率限制时，您可能希望检查`increment`方法返回的值，而不是使用`tooManyAttempts`和`increment`作为单独的操作。当使用`redis`、`memcached`或`database`缓存存储时，该值会自动递增，确保每个并发请求收到唯一的计数：

```php
use Illuminate\Support\Facades\RateLimiter;

$perMinute = 5;

if (RateLimiter::increment('send-message:'.$user->id) > $perMinute) {
    return 'Too many attempts!';
}

// Send message...
```

或者，您可以使用`remaining`方法来检索给定按键的剩余尝试次数。如果给定的按键还有剩余重试次数，您可以调用`increment`方法来增加总尝试次数：

```php
use Illuminate\Support\Facades\RateLimiter;

if (RateLimiter::remaining('send-message:'.$user->id, $perMinute = 5)) {
    RateLimiter::increment('send-message:'.$user->id);

    // Send message...
}
```

如果您想将给定速率限制器键的值增加超过 1，您可以向`increment`方法提供所需的数量：

```php
RateLimiter::increment('send-message:'.$user->id, amount: 5);
```

<a name="determining-limiter-availability"></a>
#### 确定限制器的可用性

当某个键没有剩余尝试次数时，`availableIn`方法返回剩余的秒数，直到可以进行更多尝试：

```php
use Illuminate\Support\Facades\RateLimiter;

if (RateLimiter::tooManyAttempts('send-message:'.$user->id, $perMinute = 5)) {
    $seconds = RateLimiter::availableIn('send-message:'.$user->id);

    return 'You may try again in '.$seconds.' seconds.';
}

RateLimiter::increment('send-message:'.$user->id);

// Send message...
```

<a name="clearing-attempts"></a>
### 清算尝试

您可以使用`clear`方法重置给定速率限制键的尝试次数。例如，当接收者读取给定消息时，您可以重置尝试次数：

```php
use App\Models\Message;
use Illuminate\Support\Facades\RateLimiter;

/**
 * Mark the message as read.
 */
public function read(Message $message): Message
{
    $message->markAsRead();

    RateLimiter::clear('send-message:'.$message->user_id);

    return $message;
}
```
