# CSRF 防护

- [简介](#csrf-introduction)
- [阻止CSRF个请求](#preventing-csrf-requests)
    - [原产地验证](#origin-verification)
    - [排除 URI](#csrf-excluding-uris)
- [X-CSRF-令牌](#csrf-x-csrf-token)
- [X-XSRF-令牌](#csrf-x-xsrf-token)

<a name="csrf-introduction"></a>
## 简介

跨站点请求伪造是一种恶意利用，代表经过身份验证的用户执行未经授权的命令。值得庆幸的是，Laravel可以轻松保护您的应用程序免受[跨站请求伪造](https://en.wikipedia.org/wiki/Cross-site_request_forgery)（CSRF）攻击。

<a name="csrf-explanation"></a>
#### 漏洞的解释

如果您不熟悉跨站点请求伪造，让我们讨论一下如何利用此漏洞的示例。假设您的应用程序有一个`/user/email`路由，该路由接受`POST`请求以更改经过身份验证的用户的电子邮件地址。最有可能的是，该路由期望`email`输入字段包含用户想要开始使用的电子邮件地址。

如果没有CSRF保护，恶意网站可能会创建一个 HTML 表单，指向您应用程序的`/user/email`路由并提交恶意用户自己的电子邮件地址：

```blade
<form action="https://your-application.com/user/email" method="POST">
    <input type="email" value="malicious-email@example.com">
</form>

<script>
    document.forms[0].submit();
</script>
```

如果恶意网站在页面加载时自动提交表单，则恶意用户只需引诱您的应用程序的毫无戒心的用户访问他们的网站，他们的电子邮件地址就会在您的应用程序中被更改。

为了防止此漏洞，我们需要检查每个传入的`POST`、`PUT`、`PATCH`、`DELETE`或`QUERY`请求，以获取恶意应用程序无法访问的秘密会话值。

<a name="preventing-csrf-requests"></a>
## 阻止CSRF个请求

默认情况下包含在`web`中间件组中的`Illuminate\Foundation\Http\Middleware\PreventRequestForgery` [中间件](/docs/{{version}}/middleware)，使用两层方法保护您的应用程序免受跨站点请求伪造。

首先，中间件检查浏览器的`Sec-Fetch-Site`标头。现代浏览器会自动在每个请求上设置此标头，指示它是否源自同一来源、同一站点或跨站点源。如果标头指示请求来自同一来源，则立即允许该请求，无需任何令牌验证。

如果源验证未通过 - 例如，因为请求来自不发送`Sec-Fetch-Site`标头的较旧浏览器，或者因为连接不安全 - 中间件将回退到传统的CSRF令牌验证。

Laravel自动为应用程序管理的每个活动[用户会话](/docs/{{version}}/session)生成一个CSRF“令牌”。此令牌用于验证经过身份验证的用户是否是实际向应用程序发出请求的人。由于此令牌存储在用户的会话中，并且每次重新生成会话时都会发生变化，因此恶意应用程序无法访问它。

当前会话的CSRF令牌可以通过请求的会话或通过`csrf_token`辅助函数访问：

```php
use Illuminate\Http\Request;

Route::get('/token', function (Request $request) {
    $token = $request->session()->token();

    $token = csrf_token();

    // ...
});
```

每当您在应用程序中定义“POST”、“PUT”、“PATCH”或“DELETE” HTML 表单时，都应该在表单中包含一个隐藏的CSRF `_token`字段，以便CSRF保护中间件可以验证请求。为了方便起见，您可以使用`@csrf` Blade指令来生成隐藏的令牌输入字段：

```blade
<form method="POST" action="/profile">
    @csrf

    <!-- Equivalent to... -->
    <input type="hidden" name="_token" value="{{ csrf_token() }}" />
</form>
```

<a name="csrf-tokens-and-spas"></a>
#### CSRF 令牌和SPA

如果您正在构建使用Laravel作为 API 后端的 SPA，则应查阅[Laravel Sanctum 文档](/docs/{{version}}/sanctum)以获取有关使用 API 进行身份验证并防范CSRF漏洞的信息。

<a name="origin-verification"></a>
### 原产地验证

如上所述，Laravel的请求伪造中间件首先检查`Sec-Fetch-Site`标头以确定请求是否来自同源。默认情况下，如果此检查未通过，中间件将回退到CSRF令牌验证。

但是，如果您想仅依赖源验证并完全禁用CSRF令牌回退，您可以使用应用程序的`bootstrap/app.php`文件中的`preventRequestForgery`方法来实现：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->preventRequestForgery(originOnly: true);
})
```

当使用仅源模式时，源验证失败的请求将收到`403`HTTP 响应，而不是通常与CSRF令牌不匹配相关的`419`响应。

> [!WARNING]
> `Sec-Fetch-Site`标头仅由浏览器通过安全 (HTTPS) 连接发送。如果您的应用程序不是通过 HTTPS 提供服务，则源验证将不可用，中间件将退回到CSRF令牌验证。

如果您的应用需要接受来自子域的请求（例如`dashboard.example.com`接受来自`example.com`的请求），除了同源请求之外，您还可以允许同站请求：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->preventRequestForgery(allowSameSite: true);
})
```

<a name="csrf-excluding-uris"></a>
### 从CSRF保护中排除 URI

有时您可能希望从CSRF保护中排除一组 URI。例如，如果您使用[条纹](https://stripe.com)处理付款并使用他们的 webhook 系统，则您需要将您的 Stripe webhook 处理函数路由从CSRF保护中排除，因为 Stripe 不知道将什么CSRF令牌发送到您的路由。

通常，您应该将这些类型的路由放置在`web`中间件组之外，Laravel适用于`routes/web.php`文件中的所有路由。但是，您也可以通过将特定路由的 URI 提供给应用程序的`bootstrap/app.php`文件中的`preventRequestForgery`方法来排除特定路由：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->preventRequestForgery(except: [
        'stripe/*',
        'http://example.com/foo/bar',
        'http://example.com/foo/*',
    ]);
})
```

> [!NOTE]
> 为了方便起见，当[运行测试](/docs/{{version}}/testing)时，所有路由都会自动禁用CSRF中间件。

<a name="csrf-x-csrf-token"></a>
## X-CSRF-TOKEN

除了检查CSRF令牌作为POST参数之外，`PreventRequestForgery`中间件还会检查`X-CSRF-TOKEN`请求头。例如，您可以将令牌存储在 HTML `meta` 标记中：

```blade
<meta name="csrf-token" content="{{ csrf_token() }}">
```

然后，您可以指示 jQuery 之类的库自动将令牌添加到所有请求标头中。这为使用传统 JavaScript 技术的基于 AJAX 的应用程序提供了简单、方便的CSRF保护：

```js
$.ajaxSetup({
    headers: {
        'X-CSRF-TOKEN': $('meta[name="csrf-token"]').attr('content')
    }
});
```

<a name="csrf-x-xsrf-token"></a>
## X-XSRF-TOKEN

Laravel将当前CSRF令牌存储在加密的`XSRF-TOKEN`cookie中，该cookie包含在框架生成的每个响应中。您可以使用cookie值来设置`X-XSRF-TOKEN`请求头。

该 cookie 主要是为了方便开发人员而发送的，因为一些 JavaScript 框架和库（例如 Angular 和 Axios）会自动将其值放置在同源请求的`X-XSRF-TOKEN`标头中。
