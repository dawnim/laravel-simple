# 响应

- [创建响应](#creating-responses)
    - [将标头附加到响应](#attaching-headers-to-responses)
    - [将 Cookie 附加到响应中](#attaching-cookies-to-responses)
    - [Cookie 和加密](#cookies-and-encryption)
- [重定向](#redirects)
    - [重定向到命名路由](#redirecting-named-routes)
    - [重定向到控制器操作](#redirecting-controller-actions)
    - [重定向到外部域](#redirecting-external-domains)
    - [使用刷新的会话数据进行重定向](#redirecting-with-flashed-session-data)
- [其他响应类型](#other-response-types)
    - [查看回复](#view-responses)
    - [JSON 响应](#json-responses)
    - [降价回应](#markdown-responses)
    - [文件下载](#file-downloads)
    - [文件回应](#file-responses)
- [流式响应](#streamed-responses)
    - [使用流式响应](#consuming-streamed-responses)
    - [流式 JSON 响应](#streamed-json-responses)
    - [事件流 (SSE)](#event-streams)
    - [流式下载](#streamed-downloads)
- [响应宏](#response-macros)

<a name="creating-responses"></a>
## 创建响应

<a name="strings-arrays"></a>
#### 字符串和数组

所有路由和控制器都应返回响应以发送回用户的浏览器。 Laravel提供了几种不同的返回响应方式。最基本的响应是从路由或控制器返回一个字符串。框架会自动将字符串转换为完整的 HTTP 响应：

```php
Route::get('/', function () {
    return 'Hello World';
});
```

除了从路由和控制器返回字符串之外，您还可以返回数组。框架会自动将数组转换为 JSON 响应：

```php
Route::get('/', function () {
    return [1, 2, 3];
});
```

> [!NOTE]
> 您知道您也可以从您的路由或控制器返回[Eloquent 收藏](/docs/{{version}}/eloquent-collections)吗？它们将自动转换为 JSON。试一试吧！

<a name="response-objects"></a>
#### 响应对象

通常，您不会只是从路由操作中返回简单的字符串或数组。相反，您将返回完整的`Illuminate\Http\Response`个实例或[视图](/docs/{{version}}/views)。

返回完整的`Response`实例允许您自定义响应的 HTTP 状态代码和标头。 `Response`实例继承自`Symfony\Component\HttpFoundation\Response`类，该类提供了多种构建HTTP响应的方法：

```php
Route::get('/home', function () {
    return response('Hello World', 200)
        ->header('Content-Type', 'text/plain');
});
```

<a name="eloquent-models-and-collections"></a>
#### Eloquent 模型与收藏

您还可以直接从您的路由和控制器返回[Eloquent ORM](/docs/{{version}}/eloquent)个模型和集合。当您这样做时，Laravel将自动将模型和集合转换为 JSON 响应，同时尊重模型的[隐藏属性](/docs/{{version}}/eloquent-serialization#hiding-attributes-from-json)：

```php
use App\Models\User;

Route::get('/user/{user}', function (User $user) {
    return $user;
});
```

<a name="attaching-headers-to-responses"></a>
### 将标头附加到响应

请记住，大多数响应方法都是可链接的，从而可以流畅地构建响应实例。例如，您可以使用`header`方法在响应中添加一系列标头，然后再将其发送回用户：

```php
return response($content)
    ->header('Content-Type', $type)
    ->header('X-Header-One', 'Header Value')
    ->header('X-Header-Two', 'Header Value');
```

或者，您可以使用`withHeaders`方法指定要添加到响应中的标头数组：

```php
return response($content)
    ->withHeaders([
        'Content-Type' => $type,
        'X-Header-One' => 'Header Value',
        'X-Header-Two' => 'Header Value',
    ]);
```

您可以使用`withoutHeader`方法从传出响应中删除特定标头：

```php
return response($content)->withoutHeader('X-Debug');

return response($content)->withoutHeader(['X-Debug', 'X-Powered-By']);
```

<a name="cache-control-middleware"></a>
#### 缓存控制中间件

Laravel包含一个`cache.headers`中间件，可以用来快速设置一组路由的`Cache-Control`头。应使用与相应缓存控制指令等效的“蛇形命名法”来提供指令，并用分号分隔。如果指令列表中指定了`etag`，则响应内容的 xxh128 哈希将自动设置为 ETag 标识符：

```php
Route::middleware('cache.headers:public;max_age=30;s_maxage=300;stale_while_revalidate=600;etag')->group(function () {
    Route::get('/privacy', function () {
        // ...
    });

    Route::get('/terms', function () {
        // ...
    });
});
```

<a name="attaching-cookies-to-responses"></a>
### 将 Cookie 附加到响应中

您可以使用`cookie`方法将cookie附加到传出的`Illuminate\Http\Response`实例。您应该向此方法传递名称、值和 cookie 被视为有效的分钟数：

```php
return response('Hello World')->cookie(
    'name', 'value', $minutes
);
```

`cookie`方法还接受一些不常用的参数。一般来说，这些参数与赋予PHP的原生[设置cookie](https://secure.php.net/manual/en/function.setcookie.php)方法的参数具有相同的目的和含义：

```php
return response('Hello World')->cookie(
    'name', 'value', $minutes, $path, $domain, $secure, $httpOnly
);
```

如果您想确保 cookie 与传出响应一起发送，但您还没有该响应的实例，则可以使用`Cookie`门面来“排队”cookie，以便在发送响应时将其附加到响应中。 `queue`方法接受创建cookie实例所需的参数。这些 cookie 将在发送到浏览器之前附加到传出响应中：

```php
use Illuminate\Support\Facades\Cookie;

Cookie::queue('name', 'value', $minutes);
```

<a name="generating-cookie-instances"></a>
#### 生成 Cookie 实例

如果您想生成一个稍后可以附加到响应实例的`Symfony\Component\HttpFoundation\Cookie`实例，您可以使用全局`cookie`帮助器。该 cookie 不会被发送回客户端，除非它附加到响应实例：

```php
$cookie = cookie('name', 'value', $minutes);

return response('Hello World')->cookie($cookie);
```

<a name="expiring-cookies-early"></a>
#### Cookie 提前过期

您可以通过传出响应的`withoutCookie`或`withoutCookies`方法使cookie过期来删除cookie：

```php
return response('Hello World')->withoutCookie('name');

return response('Hello World')->withoutCookies([
    'name',
    'email',
    'preferences',
]);
```

如果您还没有传出响应的实例，您可以使用`Cookie`门面的`expire`方法来使 cookie 过期：

```php
Cookie::expire('name');
```

<a name="cookies-and-encryption"></a>
### Cookie 和加密

默认情况下，由于`Illuminate\Cookie\Middleware\EncryptCookies`中间件，Laravel生成的所有cookie都经过加密和签名，因此客户端无法修改或读取它们。如果您想对您的应用程序生成的一部分 cookie 禁用加密，您可以在应用程序的`bootstrap/app.php`文件中使用`encryptCookies`方法：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->encryptCookies(except: [
        'cookie_name',
    ]);
})
```

> [!NOTE]
> 一般来说，永远不应该禁用 cookie 加密，因为这会使您的 cookie 面临潜在的客户端数据泄露和篡改。

<a name="redirects"></a>
## 重定向

重定向响应是`Illuminate\Http\RedirectResponse`类的实例，并且包含将用户重定向到另一个 URL 所需的正确标头。有多种方法可以生成`RedirectResponse`实例。最简单的方法是使用全局`redirect`助手：

```php
Route::get('/dashboard', function () {
    return redirect('/home/dashboard');
});
```

有时您可能希望将用户重定向到之前的位置，例如当提交的表单无效时。您可以使用全局`back`辅助函数来完成此操作。由于该功能使用[会话](/docs/{{version}}/session)，请确保调用`back`功能的路由使用`web`中间件组：

```php
Route::post('/user/profile', function () {
    // Validate the request...

    return back()->withInput();
});
```

<a name="redirecting-named-routes"></a>
### 重定向到命名路由

当您不带参数调用`redirect`帮助器时，将返回`Illuminate\Routing\Redirector`的实例，允许您调用`Redirector`实例上的任何方法。例如，要为命名路由生成`RedirectResponse`，可以使用`route`方法：

```php
return redirect()->route('login');
```

如果你的路由有参数，你可以将它们作为第二个参数传递给`route`方法：

```php
// For a route with the following URI: /profile/{id}

return redirect()->route('profile', ['id' => 1]);
```

<a name="populating-parameters-via-eloquent-models"></a>
#### 通过Eloquent模型填充参数

如果您要重定向到带有从Eloquent模型填充的“ID”参数的路由，则可以传递模型本身。 ID将自动提取：

```php
// For a route with the following URI: /profile/{id}

return redirect()->route('profile', [$user]);
```

如果您想自定义放置在路由参数中的值，您可以在路由参数定义中指定列（`/profile/{id:slug}`），或者您可以覆盖Eloquent模型上的`getRouteKey`方法：

```php
/**
 * Get the value of the model's route key.
 */
public function getRouteKey(): mixed
{
    return $this->slug;
}
```

<a name="redirecting-controller-actions"></a>
### 重定向到控制器操作

您还可以生成重定向至[控制器动作](/docs/{{version}}/controllers)。为此，请将控制器和操作名称传递给`action`方法：

```php
use App\Http\Controllers\UserController;

return redirect()->action([UserController::class, 'index']);
```

如果你的控制器路由需要参数，你可以将它们作为第二个参数传递给`action`方法：

```php
return redirect()->action(
    [UserController::class, 'profile'], ['id' => 1]
);
```

<a name="redirecting-external-domains"></a>
### 重定向到外部域

有时您可能需要重定向到应用程序外部的域。您可以通过调用`away`方法来实现，该方法会创建一个`RedirectResponse`，而无需任何额外的 URL 编码、验证或验证：

```php
return redirect()->away('https://www.google.com');
```

<a name="redirecting-with-flashed-session-data"></a>
### 使用刷新的会话数据进行重定向

重定向到新的 URL 和[将数据刷新到会话](/docs/{{version}}/session#flash-data)通常是同时完成的。通常，这是在成功执行操作后向会话显示成功消息时完成的。为了方便起见，您可以创建一个`RedirectResponse`实例并将数据闪存到单个链式方法链中的会话中：

```php
Route::post('/user/profile', function () {
    // ...

    return redirect('/dashboard')->with('status', 'Profile updated!');
});
```

用户重定向后，您可以显示[会话](/docs/{{version}}/session)处的闪现消息。例如，使用[Blade语法](/docs/{{version}}/blade)：

```blade
@if (session('status'))
    <div class="alert alert-success">
        {{ session('status') }}
    </div>
@endif
```

<a name="redirecting-with-input"></a>
#### 通过输入重定向

您可以使用`RedirectResponse`实例提供的`withInput`方法将当前请求的输入数据刷新到会话中，然后将用户重定向到新位置。如果用户遇到验证错误，通常会执行此操作。输入闪现到会话后，您可以在下一个请求期间轻松[检索它](/docs/{{version}}/requests#retrieving-old-input)重新填充表单：

```php
return back()->withInput();
```

<a name="other-response-types"></a>
## 其他响应类型

`response`助手可用于生成其他类型的响应实例。当不带参数调用`response`助手时，返回`Illuminate\Contracts\Routing\ResponseFactory` [契约](/docs/{{version}}/contracts)的实现。该契约提供了几种生成响应的有用方法。

<a name="view-responses"></a>
### 查看回复

如果您需要控制响应的状态和标头，但还需要返回[视图](/docs/{{version}}/views)作为响应的内容，则应该使用`view`方法：

```php
return response()
    ->view('hello', $data, 200)
    ->header('Content-Type', $type);
```

当然，如果您不需要传递自定义HTTP状态代码或自定义标头，您可以使用全局`view`辅助函数。

<a name="json-responses"></a>
### JSON 响应

`json`方法会自动将`Content-Type`头设置为`application/json`，并使用`json_encode` PHP函数将给定的数组转换为JSON：

```php
return response()->json([
    'name' => 'Abigail',
    'state' => 'CA',
]);
```

如果您想创建 JSONP 响应，可以将`json`方法与`withCallback`方法结合使用：

```php
return response()
    ->json(['name' => 'Abigail', 'state' => 'CA'])
    ->withCallback($request->input('callback'));
```

<a name="markdown-responses"></a>
### 降价回应

`markdown`方法可用于返回`Content-Type`标题设置为`text/markdown`的 Markdown 内容：

```php
return response()->markdown("# Hello\n\nWorld");
```

您可以传递自定义 HTTP 状态代码和一组附加标头作为第二个和第三个参数：

```php
return response()->markdown('# Not Found', 404, ['X-Custom-Header' => 'Value']);
```

<a name="file-downloads"></a>
### 文件下载

`download`方法可用于生成强制用户浏览器在给定路径下载文件的响应。 `download`方法接受文件名作为该方法的第二个参数，该参数将确定下载文件的用户看到的文件名。最后，您可以将 HTTP 标头数组作为第三个参数传递给该方法：

```php
return response()->download($pathToFile);

return response()->download($pathToFile, $name, $headers);
```

> [!WARNING]
> Symfony 管理文件下载的 HttpFoundation 要求下载的文件具有 ASCII 文件名。

<a name="file-responses"></a>
### 文件回应

`file`方法可用于直接在用户的浏览器中显示文件，例如图像或PDF，而不是启动下载。此方法接受文件的绝对路径作为其第一个参数，并接受标头数组作为其第二个参数：

```php
return response()->file($pathToFile);

return response()->file($pathToFile, $headers);
```

<a name="streamed-responses"></a>
## 流式响应

通过在生成数据时将数据流式传输到客户端，您可以显着减少内存使用量并提高性能，尤其是对于非常大的响应。流式响应允许客户端在服务器完成发送数据之前开始处理数据：

```php
Route::get('/stream', function () {
    return response()->stream(function (): void {
        foreach (['developer', 'admin'] as $string) {
            echo $string;
            ob_flush();
            flush();
            sleep(2); // Simulate delay between chunks...
        }
    }, 200, ['X-Accel-Buffering' => 'no']);
});
```

为了方便起见，如果你提供给`stream`方法的闭包返回[发电机](https://www.php.net/manual/en/language.generators.overview.php)，Laravel将自动刷新生成器返回的字符串之间的输出缓冲区，并禁用 Nginx 输出缓冲：

```php
Route::post('/chat', function () {
    return response()->stream(function (): Generator {
        $stream = OpenAI::client()->chat()->createStreamed(...);

        foreach ($stream as $response) {
            yield $response->choices[0];
        }
    });
});
```

<a name="consuming-streamed-responses"></a>
### 使用流式响应

流式响应可以使用Laravel的`stream`npm包来使用，它提供了一个方便的API来与Laravel响应和事件流交互。首先，安装`@laravel/stream-react`、`@laravel/stream-vue`或`@laravel/stream-svelte`包：

```shell tab=React
npm install @laravel/stream-react
```

```shell tab=Vue
npm install @laravel/stream-vue
```

```shell tab=Svelte
npm install @laravel/stream-svelte
```

然后，可以使用`useStream`来消费事件流。提供您的流 URL 后，当内容从您的Laravel应用程序返回时，钩子将自动使用连接的响应更新`data`：

```tsx tab=React
import { useStream } from "@laravel/stream-react";

function App() {
    const { data, isFetching, isStreaming, send } = useStream("chat");

    const sendMessage = () => {
        send({
            message: `Current timestamp: ${Date.now()}`,
        });
    };

    return (
        <div>
            <div>{data}</div>
            {isFetching && <div>Connecting...</div>}
            {isStreaming && <div>Generating...</div>}
            <button onClick={sendMessage}>Send Message</button>
        </div>
    );
}
```

```vue tab=Vue
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";

const { data, isFetching, isStreaming, send } = useStream("chat");

const sendMessage = () => {
    send({
        message: `Current timestamp: ${Date.now()}`,
    });
};
</script>

<template>
    <div>
        <div>{{ data }}</div>
        <div v-if="isFetching">Connecting...</div>
        <div v-if="isStreaming">Generating...</div>
        <button @click="sendMessage">Send Message</button>
    </div>
</template>
```

```svelte tab=Svelte
<script>
import { useStream } from "@laravel/stream-svelte";

const stream = useStream("chat");

const sendMessage = () => {
    stream.send({
        message: `Current timestamp: ${Date.now()}`,
    });
};
</script>

<div>
    <div>{$stream.data}</div>
    {#if $stream.isFetching}
        <div>Connecting...</div>
    {/if}
    {#if $stream.isStreaming}
        <div>Generating...</div>
    {/if}
    <button onclick={sendMessage}>Send Message</button>
</div>
```

当通过`send`将数据发送回流时，在发送新数据之前会取消与流的活动连接。所有请求均以 JSON `POST` 请求形式发送。

> [!WARNING]
> 由于`useStream`钩子向您的应用程序发出`POST`请求，因此需要有效的CSRF令牌。提供CSRF代币的最简单方法是[通过元标记将其包含在应用程序布局的头部中](/docs/{{version}}/csrf#csrf-x-csrf-token)。

赋予`useStream`的第二个参数是一个选项对象，您可以使用它来自定义流消费行为。该对象的默认值如下所示：

```tsx tab=React
import { useStream } from "@laravel/stream-react";

function App() {
    const { data } = useStream("chat", {
        id: undefined,
        initialInput: undefined,
        headers: undefined,
        csrfToken: undefined,
        onResponse: (response: Response) => void,
        onData: (data: string) => void,
        onCancel: () => void,
        onFinish: () => void,
        onError: (error: Error) => void,
    });

    return <div>{data}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";

const { data } = useStream("chat", {
    id: undefined,
    initialInput: undefined,
    headers: undefined,
    csrfToken: undefined,
    onResponse: (response: Response) => void,
    onData: (data: string) => void,
    onCancel: () => void,
    onFinish: () => void,
    onError: (error: Error) => void,
});
</script>

<template>
    <div>{{ data }}</div>
</template>
```

```svelte tab=Svelte
<script>
import { useStream } from "@laravel/stream-svelte";

const stream = useStream("chat", {
    id: undefined,
    initialInput: undefined,
    headers: undefined,
    csrfToken: undefined,
    onResponse: (response) => {},
    onData: (data) => {},
    onCancel: () => {},
    onFinish: () => {},
    onError: (error) => {},
});
</script>

<div>{$stream.data}</div>
```

在流成功初始响应后触发`onResponse`，并将原始[回应](https://developer.mozilla.org/en-US/docs/Web/API/Response)传递给回调。 `onData`在接收到每个块时调用 - 当前块被传递给回调。 `onFinish`当流完成并且在获取/读取周期期间抛出错误时调用。

默认情况下，初始化时不会向流发出请求。您可以使用`initialInput`选项将初始有效负载传递给流：

```tsx tab=React
import { useStream } from "@laravel/stream-react";

function App() {
    const { data } = useStream("chat", {
        initialInput: {
            message: "Introduce yourself.",
        },
    });

    return <div>{data}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";

const { data } = useStream("chat", {
    initialInput: {
        message: "Introduce yourself.",
    },
});
</script>

<template>
    <div>{{ data }}</div>
</template>
```

```svelte tab=Svelte
<script>
import { useStream } from "@laravel/stream-svelte";

const stream = useStream("chat", {
    initialInput: {
        message: "Introduce yourself.",
    },
});
</script>

<div>{$stream.data}</div>
```

要手动取消流，可以使用钩子返回的`cancel`方法：

```tsx tab=React
import { useStream } from "@laravel/stream-react";

function App() {
    const { data, cancel } = useStream("chat");

    return (
        <div>
            <div>{data}</div>
            <button onClick={cancel}>Cancel</button>
        </div>
    );
}
```

```vue tab=Vue
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";

const { data, cancel } = useStream("chat");
</script>

<template>
    <div>
        <div>{{ data }}</div>
        <button @click="cancel">Cancel</button>
    </div>
</template>
```

```svelte tab=Svelte
<script>
import { useStream } from "@laravel/stream-svelte";

const stream = useStream("chat");
</script>

<div>
    <div>{$stream.data}</div>
    <button onclick={() => stream.cancel()}>Cancel</button>
</div>
```

每次使用`useStream`钩子时，都会生成一个随机的`id`来标识流。这会随着每个请求的`X-STREAM-ID`标头发送回服务器。当从多个组件消费同一个流时，您可以通过提供自己的`id`来读取和写入流：

```tsx tab=React
// App.tsx
import { useStream } from "@laravel/stream-react";

function App() {
    const { data, id } = useStream("chat");

    return (
        <div>
            <div>{data}</div>
            <StreamStatus id={id} />
        </div>
    );
}

// StreamStatus.tsx
import { useStream } from "@laravel/stream-react";

function StreamStatus({ id }) {
    const { isFetching, isStreaming } = useStream("chat", { id });

    return (
        <div>
            {isFetching && <div>Connecting...</div>}
            {isStreaming && <div>Generating...</div>}
        </div>
    );
}
```

```vue tab=Vue
<!-- App.vue -->
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";
import StreamStatus from "./StreamStatus.vue";

const { data, id } = useStream("chat");
</script>

<template>
    <div>
        <div>{{ data }}</div>
        <StreamStatus :id="id" />
    </div>
</template>

<!-- StreamStatus.vue -->
<script setup lang="ts">
import { useStream } from "@laravel/stream-vue";

const props = defineProps<{
    id: string;
}>();

const { isFetching, isStreaming } = useStream("chat", { id: props.id });
</script>

<template>
    <div>
        <div v-if="isFetching">Connecting...</div>
        <div v-if="isStreaming">Generating...</div>
    </div>
</template>
```

```svelte tab=Svelte
<!-- App.svelte -->
<script>
import { useStream } from "@laravel/stream-svelte";
import StreamStatus from "./StreamStatus.svelte";

const stream = useStream("chat");
</script>

<div>
    <div>{$stream.data}</div>
    <StreamStatus id={stream.id} />
</div>

<!-- StreamStatus.svelte -->
<script>
import { useStream } from "@laravel/stream-svelte";

let { id } = $props();

const stream = useStream("chat", { id });
</script>

<div>
    {#if $stream.isFetching}
        <div>Connecting...</div>
    {/if}
    {#if $stream.isStreaming}
        <div>Generating...</div>
    {/if}
</div>
```

<a name="streamed-json-responses"></a>
### 流式 JSON 响应

如果您需要增量传输JSON数据，您可以使用`streamJson`方法。此方法对于需要以 JavaScript 可以轻松解析的格式逐步发送到浏览器的大型数据集特别有用：

```php
use App\Models\User;

Route::get('/users.json', function () {
    return response()->streamJson([
        'users' => User::cursor(),
    ]);
});
```

`useJsonStream` 钩子与[useStream 钩子](#consuming-streamed-responses) 相同，只是它会在完成流式传输后尝试将数据解析为 JSON：

```tsx tab=React
import { useJsonStream } from "@laravel/stream-react";

type User = {
    id: number;
    name: string;
    email: string;
};

function App() {
    const { data, send } = useJsonStream<{ users: User[] }>("users");

    const loadUsers = () => {
        send({
            query: "taylor",
        });
    };

    return (
        <div>
            <ul>
                {data?.users.map((user) => (
                    <li>
                        {user.id}: {user.name}
                    </li>
                ))}
            </ul>
            <button onClick={loadUsers}>Load Users</button>
        </div>
    );
}
```

```vue tab=Vue
<script setup lang="ts">
import { useJsonStream } from "@laravel/stream-vue";

type User = {
    id: number;
    name: string;
    email: string;
};

const { data, send } = useJsonStream<{ users: User[] }>("users");

const loadUsers = () => {
    send({
        query: "taylor",
    });
};
</script>

<template>
    <div>
        <ul>
            <li v-for="user in data?.users" :key="user.id">
                {{ user.id }}: {{ user.name }}
            </li>
        </ul>
        <button @click="loadUsers">Load Users</button>
    </div>
</template>
```

```svelte tab=Svelte
<script>
import { useJsonStream } from "@laravel/stream-svelte";

const stream = useJsonStream("users");

const loadUsers = () => {
    stream.send({
        query: "taylor",
    });
};
</script>

<div>
    <ul>
        {#if $stream.data?.users}
            {#each $stream.data.users as user (user.id)}
                <li>{user.id}: {user.name}</li>
            {/each}
        {/if}
    </ul>
    <button onclick={loadUsers}>Load Users</button>
</div>
```

<a name="event-streams"></a>
### 事件流 (SSE)

`eventStream`方法可用于使用`text/event-stream`内容类型返回服务器发送事件（SSE）流式响应。 `eventStream`方法接受一个闭包，当响应可用时，该闭包应该[产量](https://www.php.net/manual/en/language.generators.overview.php)响应流：

```php
Route::get('/chat', function () {
    return response()->eventStream(function () {
        $stream = OpenAI::client()->chat()->createStreamed(...);

        foreach ($stream as $response) {
            yield $response->choices[0];
        }
    });
});
```

如果你想自定义事件的名称，你可以生成一个`StreamedEvent`类的实例：

```php
use Illuminate\Http\StreamedEvent;

yield new StreamedEvent(
    event: 'update',
    data: $response->choices[0],
);
```

<a name="consuming-event-streams"></a>
#### 使用事件流

事件流可以使用Laravel的`stream`npm包来使用，它提供了一个方便的API来与Laravel事件流交互。首先，安装`@laravel/stream-react`、`@laravel/stream-vue`或`@laravel/stream-svelte`包：

```shell tab=React
npm install @laravel/stream-react
```

```shell tab=Vue
npm install @laravel/stream-vue
```

```shell tab=Svelte
npm install @laravel/stream-svelte
```

然后，可以使用`useEventStream`来消费事件流。提供您的流 URL 后，当消息从您的Laravel应用程序返回时，钩子将自动使用连接的响应更新`message`：

```jsx tab=React
import { useEventStream } from "@laravel/stream-react";

function App() {
  const { message } = useEventStream("/chat");

  return <div>{message}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useEventStream } from "@laravel/stream-vue";

const { message } = useEventStream("/chat");
</script>

<template>
  <div>{{ message }}</div>
</template>
```

```svelte tab=Svelte
<script>
import { useEventStream } from "@laravel/stream-svelte";

const eventStream = useEventStream("/chat");
</script>

<div>{$eventStream.message}</div>
```

赋予`useEventStream`的第二个参数是一个选项对象，您可以使用它来自定义流消费行为。该对象的默认值如下所示：

```jsx tab=React
import { useEventStream } from "@laravel/stream-react";

function App() {
  const { message } = useEventStream("/stream", {
    eventName: "update",
    onMessage: (message) => {
      //
    },
    onError: (error) => {
      //
    },
    onComplete: () => {
      //
    },
    endSignal: "</stream>",
    glue: " ",
  });

  return <div>{message}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useEventStream } from "@laravel/stream-vue";

const { message } = useEventStream("/chat", {
  eventName: "update",
  onMessage: (message) => {
    // ...
  },
  onError: (error) => {
    // ...
  },
  onComplete: () => {
    // ...
  },
  endSignal: "</stream>",
  glue: " ",
});
</script>
```

```svelte tab=Svelte
<script>
import { useEventStream } from "@laravel/stream-svelte";

const eventStream = useEventStream("/chat", {
    eventName: "update",
    onMessage: (event) => {
        //
    },
    onError: (error) => {
        //
    },
    onComplete: () => {
        //
    },
    endSignal: "</stream>",
    glue: " ",
    replace: false,
});
</script>
```

事件流也可以由应用程序的前端通过[事件源](https://developer.mozilla.org/en-US/docs/Web/API/EventSource)对象手动使用。当流完成时，`eventStream`方法将自动向事件流发送`</stream>`更新：

```js
const source = new EventSource('/chat');

source.addEventListener('update', (event) => {
    if (event.data === '</stream>') {
        source.close();

        return;
    }

    console.log(event.data);
});
```

要自定义发送到事件流的最终事件，您可以为`eventStream`方法的`endStreamWith`参数提供`StreamedEvent`实例：

```php
return response()->eventStream(function () {
    // ...
}, endStreamWith: new StreamedEvent(event: 'update', data: '</stream>'));
```

<a name="streamed-downloads"></a>
### 流式下载

有时您可能希望将给定操作的字符串响应转换为可下载的响应，而不必将该操作的内容写入磁盘。这种情况下可以使用`streamDownload`方法。此方法接受回调、文件名和可选的标头数组作为其参数：

```php
use App\Services\GitHub;

return response()->streamDownload(function () {
    echo GitHub::api('repo')
        ->contents()
        ->readme('laravel', 'laravel')['contents'];
}, 'laravel-readme.md');
```

<a name="response-macros"></a>
## 响应宏

如果您想定义一个可以在各种路由和控制器中重复使用的自定义响应，您可以在`Response`门面上使用`macro`方法。通常，您应该从您的应用程序之一的[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用此方法，例如`App\Providers\AppServiceProvider`服务提供者：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Response;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Response::macro('caps', function (string $value) {
            return Response::make(strtoupper($value));
        });
    }
}
```

`macro`函数接受名称作为其第一个参数，接受闭包作为其第二个参数。当从`ResponseFactory`实现或`response`帮助器调用宏名称时，将执行宏的闭包：

```php
return response()->caps('foo');
```
