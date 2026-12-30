# HTTP 客户端

- [简介](#introduction)
- [提出请求](#making-requests)
    - [请求数据](#request-data)
    - [标头](#headers)
    - [身份认证](#authentication)
    - [超时](#timeout)
    - [重试](#retries)
    - [错误处理](#error-handling)
    - [Guzzle中间件](#guzzle-middleware)
    - [狂饮选项](#guzzle-options)
- [并发请求](#concurrent-requests)
    - [请求池](#request-pooling)
    - [请求批处理](#request-batching)
- [宏](#macros)
- [测试](#testing)
    - [伪造回应](#faking-responses)
    - [检查请求](#inspecting-requests)
    - [防止杂散请求](#preventing-stray-requests)
- [事件](#events)

<a name="introduction"></a>
## 简介

Laravel围绕[Guzzle HTTP 客户端](http://docs.guzzlephp.org/en/stable/)提供了一个富有表现力的、最小的 API，允许您快速发出传出 HTTP 请求以与其他 Web 应用程序进行通信。 LaravelGuzzle 的包装专注于其最常见的用例和美妙的开发人员体验。

<a name="making-requests"></a>
## 提出请求

您可以使用`Http`门面提供的`head`、`get`、`post`、`put`、`patch`、`delete`方法进行请求。首先，我们来看看如何向另一个 URL 发出基本的`GET`请求：

```php
use Illuminate\Support\Facades\Http;

$response = Http::get('http://example.com');
```

`get`方法返回`Illuminate\Http\Client\Response`的实例，它提供了多种可用于检查响应的方法：

```php
$response->body() : string;
$response->json($key = null, $default = null, $flags = null) : mixed;
$response->object() : object;
$response->collect($key = null) : Illuminate\Support\Collection;
$response->resource() : resource;
$response->status() : int;
$response->successful() : bool;
$response->redirect(): bool;
$response->failed() : bool;
$response->clientError() : bool;
$response->header($header) : string;
$response->headers() : array;
```

`Illuminate\Http\Client\Response`对象还实现了PHP `ArrayAccess`接口，允许您直接在响应上访问JSON响应数据：

```php
return Http::get('http://example.com/users/1')['name'];
```

除了上面列出的响应方法之外，还可以使用以下方法来确定响应是否具有特定的状态代码：

```php
$response->ok() : bool;                  // 200 OK
$response->created() : bool;             // 201 Created
$response->accepted() : bool;            // 202 Accepted
$response->noContent() : bool;           // 204 No Content
$response->movedPermanently() : bool;    // 301 Moved Permanently
$response->found() : bool;               // 302 Found
$response->badRequest() : bool;          // 400 Bad Request
$response->unauthorized() : bool;        // 401 Unauthorized
$response->paymentRequired() : bool;     // 402 Payment Required
$response->forbidden() : bool;           // 403 Forbidden
$response->notFound() : bool;            // 404 Not Found
$response->requestTimeout() : bool;      // 408 Request Timeout
$response->conflict() : bool;            // 409 Conflict
$response->unprocessableEntity() : bool; // 422 Unprocessable Entity
$response->tooManyRequests() : bool;     // 429 Too Many Requests
$response->serverError() : bool;         // >= 500 Server Error
```

<a name="uri-templates"></a>
#### URI 模板

HTTP 客户端还允许您使用[URI 模板规范](https://www.rfc-editor.org/rfc/rfc6570)构建请求 URL。要定义你的URI模板可以扩展的URL参数，你可以使用`withUrlParameters`方法：

```php
Http::withUrlParameters([
    'endpoint' => 'https://laravel.com',
    'page' => 'docs',
    'version' => '13.x',
    'topic' => 'validation',
])->get('{+endpoint}/{page}/{version}/{topic}');
```

<a name="dumping-requests"></a>
#### 转储请求

如果您想在发送前转储发出的请求实例并终止脚本的执行，您可以将`dd`方法添加到请求定义的开头：

```php
return Http::dd()->get('http://example.com');
```

<a name="request-data"></a>
### 请求数据

当然，在发出`POST`、`PUT`和`PATCH`请求时，通常会随请求发送附加数据，因此这些方法接受数据数组作为第二个参数。默认情况下，数据将使用`application/json`内容类型发送：

```php
use Illuminate\Support\Facades\Http;

$response = Http::post('http://example.com/users', [
    'name' => 'Steve',
    'role' => 'Network Administrator',
]);
```

<a name="get-request-query-parameters"></a>
#### GET 请求查询参数

当发出`GET`请求时，您可以直接将查询字符串附加到 URL 或将键/值对数组作为第二个参数传递给`get`方法：

```php
$response = Http::get('http://example.com/users', [
    'name' => 'Taylor',
    'page' => 1,
]);
```

或者，可以使用`withQueryParameters`方法：

```php
Http::retry(3, 100)->withQueryParameters([
    'name' => 'Taylor',
    'page' => 1,
])->get('http://example.com/users');
```

<a name="sending-form-url-encoded-requests"></a>
#### 发送表单 URL 编码请求

如果您想使用`application/x-www-form-urlencoded`内容类型发送数据，则应在发出请求之前调用`asForm`方法：

```php
$response = Http::asForm()->post('http://example.com/users', [
    'name' => 'Sara',
    'role' => 'Privacy Consultant',
]);
```

<a name="sending-a-raw-request-body"></a>
#### 发送原始请求正文

如果您想在请求时提供原始请求体，可以使用`withBody`方法。内容类型可以通过该方法的第二个参数提供：

```php
$response = Http::withBody(
    base64_encode($photo), 'image/jpeg'
)->post('http://example.com/photo');
```

<a name="multi-part-requests"></a>
#### 多部分请求

如果您想以多部分请求发送文件，您应该在发出请求之前调用`attach`方法。此方法接受文件的名称及其内容。如果需要，您可以提供第三个参数，该参数将被视为文件的文件名，而第四个参数可用于提供与文件关联的标头：

```php
$response = Http::attach(
    'attachment', file_get_contents('photo.jpg'), 'photo.jpg', ['Content-Type' => 'image/jpeg']
)->post('http://example.com/attachments');
```

您可以传递流资源，而不是传递文件的原始内容：

```php
$photo = fopen('photo.jpg', 'r');

$response = Http::attach(
    'attachment', $photo, 'photo.jpg'
)->post('http://example.com/attachments');
```

<a name="headers"></a>
### 标头

可以使用`withHeaders`方法将标头添加到请求中。这个`withHeaders`方法接受一个键/值对数组：

```php
$response = Http::withHeaders([
    'X-First' => 'foo',
    'X-Second' => 'bar'
])->post('http://example.com/users', [
    'name' => 'Taylor',
]);
```

您可以使用`accept`方法来指定您的应用程序期望响应您的请求的内容类型：

```php
$response = Http::accept('application/json')->get('http://example.com/users');
```

为了方便起见，您可以使用`acceptJson`方法快速指定您的应用程序期望`application/json`内容类型来响应您的请求：

```php
$response = Http::acceptJson()->get('http://example.com/users');
```

`withHeaders`方法将新标头合并到请求的现有标头中。如果需要，您可以使用`replaceHeaders`方法完全替换所有标头：

```php
$response = Http::withHeaders([
    'X-Original' => 'foo',
])->replaceHeaders([
    'X-Replacement' => 'bar',
])->post('http://example.com/users', [
    'name' => 'Taylor',
]);
```

<a name="authentication"></a>
### 身份认证

您可以分别使用`withBasicAuth`和`withDigestAuth`方法指定基本和摘要身份验证凭据：

```php
// Basic authentication...
$response = Http::withBasicAuth('taylor@laravel.com', 'secret')->post(/* ... */);

// Digest authentication...
$response = Http::withDigestAuth('taylor@laravel.com', 'secret')->post(/* ... */);
```

<a name="bearer-tokens"></a>
#### 不记名代币

如果您想快速将不记名令牌添加到请求的`Authorization`标头中，可以使用`withToken`方法：

```php
$response = Http::withToken('token')->post(/* ... */);
```

<a name="timeout"></a>
### 超时

`timeout`方法可用于指定等待响应的最大秒数。默认情况下，HTTP 客户端将在 30 秒后超时：

```php
$response = Http::timeout(3)->get(/* ... */);
```

如果超过给定的超时时间，将抛出`Illuminate\Http\Client\ConnectionException`的实例。

您可以使用`connectTimeout`方法指定尝试连接到服务器时等待的最大秒数。默认值为 10 秒：

```php
$response = Http::connectTimeout(3)->get(/* ... */);
```

<a name="retries"></a>
### 重试

如果您希望 HTTP 客户端在客户端或服务器发生错误时自动重试请求，可以使用`retry`方法。 `retry`方法接受请求应尝试的最大次数以及Laravel在两次尝试之间应等待的毫秒数：

```php
$response = Http::retry(3, 100)->post(/* ... */);
```

如果你想手动计算两次尝试之间休眠的毫秒数，你可以将一个闭包作为第二个参数传递给`retry`方法：

```php
use Exception;

$response = Http::retry(3, function (int $attempt, Exception $exception) {
    return $attempt * 100;
})->post(/* ... */);
```

为了方便起见，您还可以提供一个数组作为`retry`方法的第一个参数。该数组将用于确定后续尝试之间休眠的毫秒数：

```php
$response = Http::retry([100, 200])->post(/* ... */);
```

如果需要，您可以将第三个参数传递给`retry`方法。第三个参数应该是一个可调用的，用于确定是否应该实际尝试重试。例如，您可能希望仅在初始请求遇到`ConnectionException`时才重试请求：

```php
use Illuminate\Http\Client\PendingRequest;
use Throwable;

$response = Http::retry(3, 100, function (Throwable $exception, PendingRequest $request) {
    return $exception instanceof ConnectionException;
})->post(/* ... */);
```

如果请求尝试失败，您可能希望在进行新尝试之前对请求进行更改。您可以通过修改为`retry`方法提供的可调用对象提供的请求参数来实现此目的。例如，如果第一次尝试返回身份验证错误，您可能希望使用新的授权令牌重试请求：

```php
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Client\RequestException;
use Throwable;

$response = Http::withToken($this->getToken())->retry(2, 0, function (Throwable $exception, PendingRequest $request) {
    if (! $exception instanceof RequestException || $exception->response->status() !== 401) {
        return false;
    }

    $request->withToken($this->getNewToken());

    return true;
})->post(/* ... */);
```

如果所有请求都失败，则会抛出`Illuminate\Http\Client\RequestException`的实例。如果您想禁用此行为，您可以提供一个值为`false`的`throw`参数。禁用后，在尝试所有重试后，将返回客户端收到的最后一个响应：

```php
$response = Http::retry(3, 100, throw: false)->post(/* ... */);
```

> [!WARNING]
> 如果由于连接问题导致所有请求失败，即使将`throw`参数设置为`false`，仍然会抛出`Illuminate\Http\Client\ConnectionException`。

<a name="error-handling"></a>
### 错误处理

与 Guzzle 的默认行为不同，Laravel的 HTTP 客户端包装器不会在客户端或服务器错误时抛出异常（来自服务器的`400`和`500`级响应）。您可以使用`successful`、`clientError`或`serverError`方法确定是否返回了这些错误之一：

```php
// Determine if the status code is >= 200 and < 300...
$response->successful();

// Determine if the status code is >= 400...
$response->failed();

// Determine if the response has a 400 level status code...
$response->clientError();

// Determine if the response has a 500 level status code...
$response->serverError();

// Immediately execute the given callback if there was a client or server error...
$response->onError(callable $callback);
```

<a name="throwing-exceptions"></a>
#### 抛出异常

如果你有一个响应实例，并且想在响应状态码指示客户端或服务器错误时抛出`Illuminate\Http\Client\RequestException`的实例，你可以使用`throw`或`throwIf`方法：

```php
use Illuminate\Http\Client\Response;

$response = Http::post(/* ... */);

// Throw an exception if a client or server error occurred...
$response->throw();

// Throw an exception if an error occurred and the given condition is true...
$response->throwIf($condition);

// Throw an exception if an error occurred and the given closure resolves to true...
$response->throwIf(fn (Response $response) => true);

// Throw an exception if an error occurred and the given condition is false...
$response->throwUnless($condition);

// Throw an exception if an error occurred and the given closure resolves to false...
$response->throwUnless(fn (Response $response) => false);

// Throw an exception if the response has a specific status code...
$response->throwIfStatus(403);

// Throw an exception unless the response has a specific status code...
$response->throwUnlessStatus(200);

// Throw an exception if a server error occurred (status >= 500)...
$response->throwIfServerError();

// Throw an exception if a client error occurred (status >= 400 and < 500)...
$response->throwIfClientError();

return $response['user']['id'];
```

`Illuminate\Http\Client\RequestException`实例有一个公共`$response`属性，它允许您检查返回的响应。

如果没有发生错误，`throw`方法将返回响应实例，允许您将其他操作链接到`throw`方法上：

```php
return Http::post(/* ... */)->throw()->json();
```

如果你想在异常抛出之前执行一些额外的逻辑，你可以将一个闭包传递给`throw`方法。调用闭包后会自动抛出异常，因此您不需要从闭包内重新抛出异常：

```php
use Illuminate\Http\Client\Response;
use Illuminate\Http\Client\RequestException;

return Http::post(/* ... */)->throw(function (Response $response, RequestException $e) {
    // ...
})->json();
```

默认情况下，`RequestException`消息在记录或报告时会被截断为 120 个字符。要自定义或禁用此行为，您可以在`bootstrap/app.php`文件中配置应用程序的注册行为时使用`truncateAt`和`dontTruncate`方法：

```php
use Illuminate\Http\Client\RequestException;

->registered(function (): void {
    // Truncate request exception messages to 240 characters...
    RequestException::truncateAt(240);

    // Disable request exception message truncation...
    RequestException::dontTruncate();
})
```

或者，您可以使用`truncateExceptionsAt`方法自定义每个请求的异常截断行为：

```php
return Http::truncateExceptionsAt(240)->post(/* ... */);
```

<a name="guzzle-middleware"></a>
### Guzzle中间件

由于Laravel的 HTTP 客户端由 Guzzle 提供支持，因此您可以利用[Guzzle中间件](https://docs.guzzlephp.org/en/stable/handlers-and-middleware.html)来操作传出请求或检查传入响应。要操作传出请求，请通过`withRequestMiddleware`方法注册一个 Guzzle 中间件：

```php
use Illuminate\Support\Facades\Http;
use Psr\Http\Message\RequestInterface;

$response = Http::withRequestMiddleware(
    function (RequestInterface $request) {
        return $request->withHeader('X-Example', 'Value');
    }
)->get('http://example.com');
```

同样，您可以通过`withResponseMiddleware`方法注册中间件来检查传入的HTTP响应：

```php
use Illuminate\Support\Facades\Http;
use Psr\Http\Message\ResponseInterface;

$response = Http::withResponseMiddleware(
    function (ResponseInterface $response) {
        $header = $response->getHeader('X-Example');

        // ...

        return $response;
    }
)->get('http://example.com');
```

<a name="global-middleware"></a>
#### 全局中间件

有时，您可能想要注册一个适用于每个传出请求和传入响应的中间件。为此，您可以使用`globalRequestMiddleware`和`globalResponseMiddleware`方法。通常，这些方法应该在应用程序的`AppServiceProvider`的`boot`方法中调用：

```php
use Illuminate\Support\Facades\Http;

Http::globalRequestMiddleware(fn ($request) => $request->withHeader(
    'User-Agent', 'Example Application/1.0'
));

Http::globalResponseMiddleware(fn ($response) => $response->withHeader(
    'X-Finished-At', now()->toDateTimeString()
));
```

<a name="guzzle-options"></a>
### 狂饮选项

您可以使用`withOptions`的方式为发出的请求指定附加的[Guzzle 请求选项](http://docs.guzzlephp.org/en/stable/request-options.html)。 `withOptions`方法接受一个键/值对数组：

```php
$response = Http::withOptions([
    'debug' => true,
])->get('http://example.com/users');
```

<a name="global-options"></a>
#### 全局选项

要为每个传出请求配置默认选项，您可以使用`globalOptions`方法。通常，应该从应用程序的`AppServiceProvider`的`boot`方法调用此方法：

```php
use Illuminate\Support\Facades\Http;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Http::globalOptions([
        'allow_redirects' => false,
    ]);
}
```

<a name="concurrent-requests"></a>
## 并发请求

有时，您可能希望同时发出多个 HTTP 请求。换句话说，您希望同时分派多个请求，而不是按顺序发出请求。当与慢速 HTTP API 交互时，这可以带来显着的性能改进。

<a name="request-pooling"></a>
### 请求池

值得庆幸的是，您可以使用`pool`方法来完成此操作。 `pool`方法接受一个闭包，该闭包接收`Illuminate\Http\Client\Pool`实例，允许您轻松地将请求添加到请求池中进行调度：

```php
use Illuminate\Http\Client\Pool;
use Illuminate\Support\Facades\Http;

$responses = Http::pool(fn (Pool $pool) => [
    $pool->get('http://localhost/first'),
    $pool->get('http://localhost/second'),
    $pool->get('http://localhost/third'),
]);

return $responses[0]->ok() &&
       $responses[1]->ok() &&
       $responses[2]->ok();
```

正如您所看到的，每个响应实例都可以根据其添加到池中的顺序进行访问。如果您愿意，您可以使用`as`方法命名请求，这样您就可以通过名称访问相应的响应：

```php
use Illuminate\Http\Client\Pool;
use Illuminate\Support\Facades\Http;

$responses = Http::pool(fn (Pool $pool) => [
    $pool->as('first')->get('http://localhost/first'),
    $pool->as('second')->get('http://localhost/second'),
    $pool->as('third')->get('http://localhost/third'),
]);

return $responses['first']->ok();
```

请求池的最大并发数可以通过向`pool`方法提供`concurrency`参数来控制。该值确定处理请求池时可以并发进行的 HTTP 请求的最大数量：

```php
$responses = Http::pool(fn (Pool $pool) => [
    // ...
], concurrency: 5);
```

如果池化请求在连接级别失败（例如超时或 DNS 故障），则`$responses`数组中的相应条目将是`Illuminate\Http\Client\ConnectionException`实例而不是`Response`实例：

```php
foreach ($responses as $response) {
    if ($response instanceof Throwable) {
        // The request failed to connect...
    } elseif ($response->failed()) {
        // The request connected but received an error response...
    }
}
```

<a name="customizing-concurrent-requests"></a>
#### 自定义并发请求

`pool`方法不能与其他HTTP客户端方法（例如`withHeaders`或`middleware`方法）链接。如果您想将自定义标头或中间件应用于池中的请求，您应该在池中的每个请求上配置这些选项：

```php
use Illuminate\Http\Client\Pool;
use Illuminate\Support\Facades\Http;

$headers = [
    'X-Example' => 'example',
];

$responses = Http::pool(fn (Pool $pool) => [
    $pool->withHeaders($headers)->get('http://laravel.test/test'),
    $pool->withHeaders($headers)->get('http://laravel.test/test'),
    $pool->withHeaders($headers)->get('http://laravel.test/test'),
]);
```

<a name="request-batching"></a>
### 请求批处理

在Laravel中处理并发请求的另一种方法是使用`batch`方法。与`pool`方法一样，它接受一个接收`Illuminate\Http\Client\Batch`实例的闭包，允许您轻松地将请求添加到请求池中进行调度，但它也允许您定义完成回调：

```php
use Illuminate\Http\Client\Batch;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\RequestException;
use Illuminate\Http\Client\Response;
use Illuminate\Support\Facades\Http;

$responses = Http::batch(fn (Batch $batch) => [
    $batch->get('http://localhost/first'),
    $batch->get('http://localhost/second'),
    $batch->get('http://localhost/third'),
])->before(function (Batch $batch) {
    // The batch has been created but no requests have been initialized...
})->progress(function (Batch $batch, int|string $key, Response $response) {
    // An individual request has completed successfully...
})->then(function (Batch $batch, array $results) {
    // All requests completed successfully...
})->catch(function (Batch $batch, int|string $key, Response|RequestException|ConnectionException $response) {
    // Batch request failure detected...
})->finally(function (Batch $batch, array $results) {
    // The batch has finished executing...
})->send();
```

与`pool`方法一样，您可以使用`as`方法来命名您的请求：

```php
$responses = Http::batch(fn (Batch $batch) => [
    $batch->as('first')->get('http://localhost/first'),
    $batch->as('second')->get('http://localhost/second'),
    $batch->as('third')->get('http://localhost/third'),
])->send();
```

调用`send`方法启动`batch`后，无法再向其中添加新的请求。尝试这样做将导致抛出`Illuminate\Http\Client\BatchInProgressException`异常。

请求批次的最大并发数可以通过`concurrency`方法控制。该值确定处理批量请求时可以同时进行的 HTTP 请求的最大数量：

```php
$responses = Http::batch(fn (Batch $batch) => [
    // ...
])->concurrency(5)->send();
```

<a name="inspecting-batches"></a>
#### 检验批次

提供给批量完成回调的`Illuminate\Http\Client\Batch`实例具有多种属性和方法，可帮助您与给定批量的请求进行交互并检查：

```php
// The number of requests assigned to the batch...
$batch->totalRequests;

// The number of requests that have not been processed yet...
$batch->pendingRequests;

// The number of requests that have failed...
$batch->failedRequests;

// The number of requests that have been processed thus far...
$batch->processedRequests();

// Indicates if the batch has finished executing...
$batch->finished();

// Indicates if the batch has request failures...
$batch->hasFailures();
```
<a name="deferring-batches"></a>
#### 推迟批次

当调用`defer`方法时，该批请求不会立即执行。相反，Laravel将在当前应用程序请求的 HTTP 响应发送给用户后执行批处理，从而使您的应用程序感觉快速且响应灵敏：

```php
use Illuminate\Http\Client\Batch;
use Illuminate\Support\Facades\Http;

$responses = Http::batch(fn (Batch $batch) => [
    $batch->get('http://localhost/first'),
    $batch->get('http://localhost/second'),
    $batch->get('http://localhost/third'),
])->then(function (Batch $batch, array $results) {
    // All requests completed successfully...
})->defer();
```

<a name="macros"></a>
## 宏

LaravelHTTP 客户端允许您定义“宏”，它可以作为一种流畅、富有表现力的机制，在与整个应用程序中的服务交互时配置公共请求路径和标头。首先，您可以在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中定义宏：

```php
use Illuminate\Support\Facades\Http;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Http::macro('github', function () {
        return Http::withHeaders([
            'X-Example' => 'example',
        ])->baseUrl('https://github.com');
    });
}
```

配置宏后，您可以从应用程序中的任何位置调用它，以使用指定的配置创建待处理的请求：

```php
$response = Http::github()->get('/');
```

<a name="testing"></a>
## 测试

许多Laravel服务提供了帮助您轻松且富有表现力地编写测试的功能，Laravel的 HTTP 客户端也不例外。 `Http`facade 的`fake`方法允许您指示 HTTP 客户端在发出请求时返回存根/虚拟响应。

<a name="faking-responses"></a>
### 伪造回应

例如，要指示 HTTP 客户端为每个请求返回空的`200`状态码响应，您可以调用不带参数的`fake`方法：

```php
use Illuminate\Support\Facades\Http;

Http::fake();

$response = Http::post(/* ... */);
```

<a name="faking-specific-urls"></a>
#### 伪造特定 URL

或者，您可以将数组传递给`fake`方法。该数组的键应代表您希望模拟的 URL 模式及其关联的响应。 `*`字符可以用作通配符。您可以使用`Http`门面的`response`方法为这些端点构建存根/假响应：

```php
Http::fake([
    // Stub a JSON response for GitHub endpoints...
    'github.com/*' => Http::response(['foo' => 'bar'], 200, $headers),

    // Stub a string response for Google endpoints...
    'google.com/*' => Http::response('Hello World', 200, $headers),
]);
```

任何对未被模拟的 URL 发出的请求都将实际执行。如果您想指定一个后备 URL 模式来存根所有不匹配的 URL，您可以使用单个`*`字符：

```php
Http::fake([
    // Stub a JSON response for GitHub endpoints...
    'github.com/*' => Http::response(['foo' => 'bar'], 200, ['Headers']),

    // Stub a string response for all other endpoints...
    '*' => Http::response('Hello World', 200, ['Headers']),
]);
```

为了方便起见，可以通过提供字符串、数组或整数作为响应来生成简单的字符串、JSON 和空响应：

```php
Http::fake([
    'google.com/*' => 'Hello World',
    'github.com/*' => ['foo' => 'bar'],
    'chatgpt.com/*' => 200,
]);
```

再次调用`fake`不会替换您已经注册的存根。新的存根会添加到现有存根之后，并且第一个与请求的 URL 匹配的存根将提供其响应。因此，如果测试模拟了一个 URL，并随后使用相同的 URL 模式调用`fake`，则较早的存根会继续响应。每个匹配的存根仍然会在每个请求上调用，因此即使较早的存根提供了响应，为同一 URL 注册的[响应序列](#faking-response-sequences)也会被消耗。

<a name="faking-connection-exceptions"></a>
#### 伪造异常

有时，如果 HTTP 客户端在尝试发出请求时遇到`Illuminate\Http\Client\ConnectionException`，您可能需要测试应用程序的行为。可以使用`failedConnection`方法指示HTTP客户端抛出连接异常：

```php
Http::fake([
    'github.com/*' => Http::failedConnection(),
]);
```

要测试应用程序在抛出`Illuminate\Http\Client\RequestException`时的行为，您可以使用`failedRequest`方法：

```php
$this->mock(GithubService::class)
    ->shouldReceive('getUser')
    ->andThrow(
        Http::failedRequest(['code' => 'not_found'], 404)
    );
```

<a name="faking-response-sequences"></a>
#### 伪造响应序列

有时您可能需要指定单个 URL 应按特定顺序返回一系列虚假响应。您可以使用`Http::sequence`方法来构建响应来完成此操作：

```php
Http::fake([
    // Stub a series of responses for GitHub endpoints...
    'github.com/*' => Http::sequence()
        ->push('Hello World', 200)
        ->push(['foo' => 'bar'], 200)
        ->pushStatus(404),
]);
```

当响应序列中的所有响应都已被消耗后，任何进一步的请求都将导致响应序列抛出异常。如果你想指定一个序列为空时返回的默认响应，你可以使用`whenEmpty`方法：

```php
Http::fake([
    // Stub a series of responses for GitHub endpoints...
    'github.com/*' => Http::sequence()
        ->push('Hello World', 200)
        ->push(['foo' => 'bar'], 200)
        ->whenEmpty(Http::response()),
]);
```

如果你想模拟一系列响应，但不需要指定要模拟的特定 URL 模式，你可以使用`Http::fakeSequence`方法：

```php
Http::fakeSequence()
    ->push('Hello World', 200)
    ->whenEmpty(Http::response());
```

<a name="fake-callback"></a>
#### 假回拨

如果您需要更复杂的逻辑来确定对某些端点返回什么响应，您可以将闭包传递给`fake`方法。该闭包将接收`Illuminate\Http\Client\Request`的实例并应返回响应实例。在你的闭包中，你可以执行任何必要的逻辑来确定返回什么类型的响应：

```php
use Illuminate\Http\Client\Request;

Http::fake(function (Request $request) {
    return Http::response('Hello World', 200);
});
```

<a name="inspecting-requests"></a>
### 检查请求

当伪造响应时，您有时可能希望检查客户端收到的请求，以确保您的应用程序发送正确的数据或标头。您可以通过在调用`Http::fake`之后调用`Http::assertSent`方法来完成此操作。

`assertSent`方法接受一个闭包，该闭包将接收一个`Illuminate\Http\Client\Request`实例，并应返回一个布尔值，指示请求是否符合您的期望。为了使测试通过，必须至少发出一个符合给定期望的请求：

```php
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

Http::fake();

Http::withHeaders([
    'X-First' => 'foo',
])->post('http://example.com/users', [
    'name' => 'Taylor',
    'role' => 'Developer',
]);

Http::assertSent(function (Request $request) {
    return $request->hasHeader('X-First', 'foo') &&
           $request->url() == 'http://example.com/users' &&
           $request['name'] == 'Taylor' &&
           $request['role'] == 'Developer';
});
```

如果需要，您可以使用`assertNotSent`方法断言特定请求未发送：

```php
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;

Http::fake();

Http::post('http://example.com/users', [
    'name' => 'Taylor',
    'role' => 'Developer',
]);

Http::assertNotSent(function (Request $request) {
    return $request->url() === 'http://example.com/posts';
});
```

您可以使用`assertSentCount`方法来断言测试期间“发送”了多少个请求：

```php
Http::fake();

Http::assertSentCount(5);
```

或者，您可以使用`assertNothingSent`方法来断言测试期间没有发送请求：

```php
Http::fake();

Http::assertNothingSent();
```

<a name="recording-requests-and-responses"></a>
#### 记录请求/响应

您可以使用`recorded`方法来收集所有请求及其相应的响应。 `recorded`方法返回包含`Illuminate\Http\Client\Request`和`Illuminate\Http\Client\Response`实例的数组集合：

```php
Http::fake([
    'https://laravel.com' => Http::response(status: 500),
    'https://nova.laravel.com/' => Http::response(),
]);

Http::get('https://laravel.com');
Http::get('https://nova.laravel.com/');

$recorded = Http::recorded();

[$request, $response] = $recorded[0];
```

此外，`recorded`方法接受一个闭包，该闭包将接收`Illuminate\Http\Client\Request`和`Illuminate\Http\Client\Response`的实例，并可用于根据您的期望过滤请求/响应对：

```php
use Illuminate\Http\Client\Request;
use Illuminate\Http\Client\Response;

Http::fake([
    'https://laravel.com' => Http::response(status: 500),
    'https://nova.laravel.com/' => Http::response(),
]);

Http::get('https://laravel.com');
Http::get('https://nova.laravel.com/');

$recorded = Http::recorded(function (Request $request, Response $response) {
    return $request->url() !== 'https://laravel.com' &&
           $response->successful();
});
```

<a name="preventing-stray-requests"></a>
### 防止杂散请求

如果您想确保在您的单独测试或完整测试套件中通过 HTTP 客户端发送的所有请求都是模拟的，您可以调用`preventStrayRequests`方法。调用此方法后，任何没有相应假响应的请求都会抛出异常，而不是发出实际的 HTTP 请求：

```php
use Illuminate\Support\Facades\Http;

Http::preventStrayRequests();

Http::fake([
    'github.com/*' => Http::response('ok'),
]);

// An "ok" response is returned...
Http::get('https://github.com/laravel/framework');

// An exception is thrown...
Http::get('https://laravel.com');
```

有时，您可能希望阻止大多数杂散请求，同时仍允许执行特定请求。为此，您可以将 URL 模式数组传递给`allowStrayRequests`方法。任何与给定模式之一匹配的请求都将被允许，而所有其他请求将继续抛出异常：

```php
use Illuminate\Support\Facades\Http;

Http::preventStrayRequests();

Http::allowStrayRequests([
    'http://127.0.0.1:5000/*',
]);

// This request is executed...
Http::get('http://127.0.0.1:5000/generate');

// An exception is thrown...
Http::get('https://laravel.com');
```

<a name="events"></a>
## 事件

Laravel在发送HTTP请求的过程中触发三个事件。 `RequestSending`事件在发送请求之前触发，而`ResponseReceived`事件在收到给定请求的响应后触发。如果没有收到给定请求的响应，则会触发`ConnectionFailed`事件。

`RequestSending`和`ConnectionFailed`事件都包含公共`$request`属性，您可以使用它来检查`Illuminate\Http\Client\Request`实例。同样，`ResponseReceived`事件包含`$request`属性以及`$response`属性，可用于检查`Illuminate\Http\Client\Response`实例。您可以在应用程序中为这些事件创建[事件监听器](/docs/{{version}}/events)：

```php
use Illuminate\Http\Client\Events\RequestSending;

class LogRequest
{
    /**
     * Handle the event.
     */
    public function handle(RequestSending $event): void
    {
        // $event->request ...
    }
}
```
