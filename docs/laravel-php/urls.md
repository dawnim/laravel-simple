# URL 生成

- [简介](#introduction)
- [基础](#the-basics)
    - [生成 URL](#generating-urls)
    - [访问当前 URL](#accessing-the-current-url)
- [命名路由的 URL](#urls-for-named-routes)
    - [签名 URL](#signed-urls)
- [控制器操作的 URL](#urls-for-controller-actions)
- [链式 URI 对象](#fluent-uri-objects)
- [默认值](#default-values)

<a name="introduction"></a>
## 简介

Laravel提供了几个帮助器来帮助您为您的应用程序生成URL。当在模板和 API 响应中构建链接时，或者在生成到应用程序其他部分的重定向响应时，这些助手主要有用。

<a name="the-basics"></a>
## 基础

<a name="generating-urls"></a>
### 生成 URL

`url`帮助器可用于为您的应用程序生成任意 URL。生成的 URL 将自动使用应用程序处理的当前请求中的方案（HTTP 或 HTTPS）和主机：

```php
$post = App\Models\Post::find(1);

echo url("/posts/{$post->id}");

// http://example.com/posts/1
```

要生成带有查询字符串参数的 URL，可以使用`query`方法：

```php
echo url()->query('/posts', ['search' => 'Laravel']);

// https://example.com/posts?search=Laravel

echo url()->query('/posts?sort=latest', ['search' => 'Laravel']);

// http://example.com/posts?sort=latest&search=Laravel
```

提供路径中已存在的查询字符串参数将覆盖其现有值：

```php
echo url()->query('/posts?sort=latest', ['sort' => 'oldest']);

// http://example.com/posts?sort=oldest
```

值数组也可以作为查询参数传递。这些值将在生成的 URL 中正确键入和编码：

```php
echo $url = url()->query('/posts', ['columns' => ['title', 'body']]);

// http://example.com/posts?columns%5B0%5D=title&columns%5B1%5D=body

echo urldecode($url);

// http://example.com/posts?columns[0]=title&columns[1]=body
```

<a name="accessing-the-current-url"></a>
### 访问当前 URL

如果没有为`url`助手提供路径，则返回`Illuminate\Routing\UrlGenerator`实例，允许您访问有关当前 URL 的信息：

```php
// Get the current URL without the query string...
echo url()->current();

// Get the current URL including the query string...
echo url()->full();
```

这些方法也可以通过`URL` [门面](/docs/{{version}}/facades)访问：

```php
use Illuminate\Support\Facades\URL;

echo URL::current();
```

<a name="accessing-the-previous-url"></a>
#### 访问上一个 URL

有时，了解用户之前访问的 URL 会很有帮助。您可以通过`url`助手的`previous`和`previousPath`方法访问之前的URL：

```php
// Get the full URL for the previous request...
echo url()->previous();

// Get the path for the previous request...
echo url()->previousPath();
```

或者，通过[会话](/docs/{{version}}/session)，您可以将之前的URL作为[链式URI](#fluent-uri-objects)实例访问：

```php
use Illuminate\Http\Request;

Route::post('/users', function (Request $request) {
    $previousUri = $request->session()->previousUri();

    // ...
});
```

还可以通过会话检索之前访问过的 URL 的路由名称：

```php
$previousRoute = $request->session()->previousRoute();
```

<a name="urls-for-named-routes"></a>
## 命名路由的 URL

`route`助手可用于生成[命名路由](/docs/{{version}}/routing#named-routes)的 URL。命名路由允许您生成 URL，而无需耦合到路由上定义的实际 URL。因此，如果路由的 URL 发生变化，则无需更改对`route`函数的调用。例如，假设您的应用程序包含如下定义的路由：

```php
Route::get('/post/{post}', function (Post $post) {
    // ...
})->name('post.show');
```

要生成此路由的 URL，您可以使用`route`助手，如下所示：

```php
echo route('post.show', ['post' => 1]);

// http://example.com/post/1
```

当然，`route`辅助函数也可以用来生成带有多个参数的路由的URL：

```php
Route::get('/post/{post}/comment/{comment}', function (Post $post, Comment $comment) {
    // ...
})->name('comment.show');

echo route('comment.show', ['post' => 1, 'comment' => 3]);

// http://example.com/post/1/comment/3
```

与路由定义参数不对应的任何其他数组元素都将添加到 URL 的查询字符串中：

```php
echo route('post.show', ['post' => 1, 'search' => 'rocket']);

// http://example.com/post/1?search=rocket
```

<a name="eloquent-models"></a>
#### Eloquent 模型

您经常会使用路由键（通常是主键）[Eloquent款](/docs/{{version}}/eloquent)来生成 URL。因此，您可以将Eloquent个模型作为参数值传递。 `route`helper会自动提取模型的route key：

```php
echo route('post.show', ['post' => $post]);
```

<a name="signed-urls"></a>
### 签名 URL

Laravel允许您轻松创建命名路由的“签名”URL。这些 URL 在查询字符串中附加了一个“签名”哈希值，允许Laravel验证该 URL 自创建以来未被修改。签名 URL 对于可公开访问但需要一层保护以防止 URL 操纵的路由特别有用。

例如，您可以使用签名 URL 来实现通过电子邮件发送给客户的公共“取消订阅”链接。要创建命名路由的签名 URL，请使用`URL`门面的`signedRoute`方法：

```php
use Illuminate\Support\Facades\URL;

return URL::signedRoute('unsubscribe', ['user' => 1]);
```

您可以通过向`signedRoute`方法提供`absolute`参数来从签名的 URL 哈希中排除该域：

```php
return URL::signedRoute('unsubscribe', ['user' => 1], absolute: false);
```

如果您想生成一个临时的签名路由URL，并在指定的时间后过期，您可以使用`temporarySignedRoute`方法。当Laravel验证临时签名路由 URL 时，它将确保编码到签名 URL 中的过期时间戳尚未过期：

```php
use Illuminate\Support\Facades\URL;

return URL::temporarySignedRoute(
    'unsubscribe', now()->plus(minutes: 30), ['user' => 1]
);
```

<a name="validating-signed-route-requests"></a>
#### 验证签名的路由请求

要验证传入请求是否具有有效签名，您应该在传入的`Illuminate\Http\Request`实例上调用`hasValidSignature`方法：

```php
use Illuminate\Http\Request;

Route::get('/unsubscribe/{user}', function (Request $request) {
    if (! $request->hasValidSignature()) {
        abort(401);
    }

    // ...
})->name('unsubscribe');
```

有时，您可能需要允许应用程序的前端将数据附加到签名 URL，例如在执行客户端分页时。因此，您可以指定使用`hasValidSignatureWhileIgnoring`方法验证签名 URL 时应忽略的请求查询参数。请记住，忽略参数允许任何人修改请求中的这些参数：

```php
if (! $request->hasValidSignatureWhileIgnoring(['page', 'order'])) {
    abort(401);
}
```

您可以将`signed`（`Illuminate\Routing\Middleware\ValidateSignature`）[中间件](/docs/{{version}}/middleware)分配给路由，而不是使用传入请求实例来验证签名 URL。如果传入的请求没有有效签名，中间件将自动返回`403`HTTP响应：

```php
Route::post('/unsubscribe/{user}', function (Request $request) {
    // ...
})->name('unsubscribe')->middleware('signed');
```

如果您的签名 URL 不包含 URL 哈希中的域，您应该向中间件提供`relative`参数：

```php
Route::post('/unsubscribe/{user}', function (Request $request) {
    // ...
})->name('unsubscribe')->middleware('signed:relative');
```

> [!WARNING]
> 签名仅涵盖 URL 的路径和查询字符串。任何其他请求输入（例如表单或 JSON 请求正文）均未签名，并且可以由用户自由修改。由于Laravel将这些输入源合并在一起，并赋予请求正文优先于查询字符串的优先级，因此使用除`query`之外的任何方法（例如`input`、`all`或动态请求属性）检索输入可能会返回覆盖带符号查询字符串值的无符号值。因此，您应该始终使用`query`方法检索有符号值，例如`$request->query('email')`。这包括`GET`个请求，因为特制的`GET`个请求仍然可以包含 JSON 请求正文。

<a name="responding-to-invalid-signed-routes"></a>
#### 响应无效的签名路由

访问已过期的签名 URL 时，用户会看到通用的`403`错误页。若要自定义这一行为，可以在应用的`bootstrap/app.php`文件中为`InvalidSignatureException`异常定义渲染闭包：

```php
use Illuminate\Routing\Exceptions\InvalidSignatureException;

->withExceptions(function (Exceptions $exceptions): void {
    $exceptions->render(function (InvalidSignatureException $e) {
        return response()->view('errors.link-expired', status: 403);
    });
})
```

<a name="urls-for-controller-actions"></a>
## 控制器操作的 URL

`action`函数为给定的控制器操作生成一个 URL：

```php
use App\Http\Controllers\HomeController;

$url = action([HomeController::class, 'index']);
```

如果控制器方法接受路由参数，您可以将路由参数的关联数组作为第二个参数传递给函数：

```php
$url = action([UserController::class, 'profile'], ['id' => 1]);
```

<a name="fluent-uri-objects"></a>
## 链式 URI 对象

Laravel的`Uri`类提供了一个方便、链式接口，用于通过对象创建和操作 URI。该类包装了底层 League URI 包提供的功能，并与Laravel的路由系统无缝集成。

您可以使用静态方法轻松创建`Uri`实例：

```php
use App\Http\Controllers\UserController;
use App\Http\Controllers\InvokableController;
use Illuminate\Support\Uri;

// Generate a URI instance from the given string...
$uri = Uri::of('https://example.com/path');

// Generate URI instances to paths, named routes, or controller actions...
$uri = Uri::to('/dashboard');
$uri = Uri::route('users.show', ['user' => 1]);
$uri = Uri::signedRoute('users.show', ['user' => 1]);
$uri = Uri::temporarySignedRoute('user.index', now()->plus(minutes: 5));
$uri = Uri::action([UserController::class, 'index']);
$uri = Uri::action(InvokableController::class);

// Generate a URI instance from the current request URL...
$uri = $request->uri();

// Generate a URI instance from the previous request URL...
$uri = $request->session()->previousUri();
```

一旦你有了 URI 实例，你就可以流畅地修改它：

```php
$uri = Uri::of('https://example.com')
    ->withScheme('http')
    ->withHost('test.com')
    ->withPort(8000)
    ->withPath('/users')
    ->withQuery(['page' => 2])
    ->withFragment('section-1');
```

有关使用 Fluent URI 对象的更多信息，请参阅[URI 文档](/docs/{{version}}/helpers#uri)。

<a name="default-values"></a>
## 默认值

对于某些应用程序，您可能希望为某些 URL 参数指定请求范围内的默认值。例如，假设您的许多路由都定义了`{locale}`参数：

```php
Route::get('/{locale}/posts', function () {
    // ...
})->name('post.index');
```

每次调用`route`助手都要传递`locale`，很麻烦。因此，您可以使用`URL::defaults`方法为该参数定义一个默认值，该默认值将在当前请求期间始终应用。您可能希望从[路由中间件](/docs/{{version}}/middleware#assigning-middleware-to-routes)调用此方法，以便您可以访问当前请求：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\URL;
use Symfony\Component\HttpFoundation\Response;

class SetDefaultLocaleForUrls
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        URL::defaults(['locale' => $request->user()->locale]);

        return $next($request);
    }
}
```

设置`locale`参数的默认值后，通过`route`助手生成 URL 时不再需要传递其值。

<a name="url-defaults-middleware-priority"></a>
#### URL 默认值和中间件优先级

设置 URL 默认值可能会干扰Laravel对隐式模型绑定的处理。因此，你应该[优先考虑你的中间件](/docs/{{version}}/middleware#sorting-middleware)设置的URL默认在Laravel自己的`SubstituteBindings`中间件之前执行。您可以使用应用程序的`bootstrap/app.php`文件中的`priority`中间件方法来完成此操作：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->prependToPriorityList(
        before: \Illuminate\Routing\Middleware\SubstituteBindings::class,
        prepend: \App\Http\Middleware\SetDefaultLocaleForUrls::class,
    );
})
```
