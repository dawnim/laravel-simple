# CSRF防护

- [简介](#introduction)
- [Laravel 如何保护您的应用程序](#how-laravel-protects-your-application)
- [发送令牌](#sending-the-token)
    - [表单](#forms)
    - [JavaScript 和Inertia](#javascript-and-inertia)
- [从保护中排除 URI](#excluding-uris-from-protection)
- [接受来自子域的请求](#accepting-requests-from-subdomains)

<a name="introduction"></a>
## 简介

跨站请求伪造（CSRF）是一种攻击，其中另一个网站使登录用户的浏览器向您的应用程序发送请求。例如，假设您的应用程序有一个`/user/email`路由，该路由接受`POST`更改用户电子邮件地址的请求。如果没有保护，恶意网站可能会包含一个表单，将攻击者自己的电子邮件地址发布到该路由，并在页面加载后立即提交：

```html
<form action="https://your-application.com/user/email" method="POST">
    <input type="email" name="email" value="malicious-email@example.com">
</form>

<script>
    document.forms[0].submit();
</script>
```

用户的浏览器将其会话 cookie 与请求一起发送。因此，如果攻击者引诱您的用户之一访问该页面，您的应用程序会将用户的电子邮件地址更改为攻击者的电子邮件地址。

Laravel 默认防护这类请求。`web`[中间件组](middleware.md#middleware-groups)中的中间件会检查除`GET`、`HEAD`和`OPTIONS`以外的所有请求。这三种方法不受检查，所以响应这些方法的路由不应修改数据。

<a name="how-laravel-protects-your-application"></a>
## Laravel 如何保护您的应用程序

`web`组中的`PreventRequestForgery`中间件分两步检查每个请求：

1. 如果浏览器的`Sec-Fetch-Site`标头表明请求来自您的应用程序自己的来源，则中间件会允许它通过。现代浏览器通过 HTTPS 发送此标头，因此此步骤几乎涵盖了来自您自己页面的每个请求。
2. 否则，请求中必须携带用户[会话](session.md)中存储的CSRF token。如果令牌丢失或不匹配，中间件将拒绝请求并返回`419`响应。

另一个站点无法读取您的用户令牌，因此它无法伪造携带该令牌的请求。 Laravel 还会在用户每次登录或注销时更改令牌。

如果您的应用程序使用[Inertia](inertia.md)，您可以通过消息将用户带回到他们的表单，而不是向他们显示`419`页面。要了解更多信息，请查看Inertia指南的[页面过期](inertia.md#expired-pages)部分。

<a name="sending-the-token"></a>
## 发送令牌

大多数来自您自己页面的请求都会通过`Sec-Fetch-Site`检查，因此`PreventRequestForgery`永远不需要查看它们的CSRF令牌。但是，较旧的浏览器不会发送`Sec-Fetch-Site`标头，并且没有浏览器通过纯 HTTP 发送它，因此这些请求必须携带令牌。为了确保每个请求都有效，请从所有表单和 JavaScript 请求中发送CSRF令牌。

<a name="forms"></a>
### 表单

HTML 表单在隐藏的`_token`字段中发送令牌。您不需要自己编写该字段。在[视图](templates.md#forms-and-csrf)中，在表单内调用`csrf_field()`，Laravel 用当前 token 渲染隐藏字段：

```html
<form method="POST" action="/profile">
    {{ csrf_field() }}

    <!-- Renders <input type="hidden" name="_token" value="..."> -->
</form>
```

<a name="javascript-and-inertia"></a>
### JavaScript 和Inertia

JavaScript 请求通常不需要额外的工作。对于来自`web`组中的路由的每个响应，`PreventRequestForgery`中间件将CSRF令牌放入`XSRF-TOKEN`cookie中。 HTTP 客户端（例如 Axios）和[Inertia](inertia.md)客户端读取该 cookie 并自动将其值发送回`X-XSRF-TOKEN`标头中。

有些客户端，比如浏览器内置的`fetch`，不读取cookie。对于这些，请改为在`X-CSRF-TOKEN`标头中发送令牌。首先，使用`csrf_token()`在布局视图中的`<meta>`标签中渲染令牌：

```html
<meta name="csrf-token" content="{{ csrf_token() }}">
```

然后在每次发送请求时读取标签，而不是在页面加载时读取一次，因为令牌在用户登录时发生变化：

```js
fetch("/messages", {
    method: "POST",
    headers: {
        "Content-Type": "application/json",
        "X-CSRF-TOKEN": document.querySelector('meta[name="csrf-token"]').content,
    },
    body: JSON.stringify({ body: "Hello!" }),
});
```

<a name="excluding-uris-from-protection"></a>
## 从保护中排除 URI

有时您可能需要从 CSRF 保护中排除一些 URI。例如，如果您使用 Stripe 处理付款并使用其 Webhooks，Stripe 的服务器会直接发布到您的应用程序，并且 Stripe 无法知道您用户的 CSRF 令牌。如果适用，请使用提供商发送的签名来验证这些请求。

Webhook 很少需要会话，因此它的最佳位置通常是`src/routes/api.rs`，而CSRF保护不包括在内。如果您想将网络钩子保留在`src/routes/web.rs`中，您可以将其从`PreventRequestForgery`中排除。

要一次排除多个 URI，例如每个 Webhook 路由，请将`src/app.rs`中的`PreventRequestForgery`中间件替换为列出要跳过的 URI 的中间件。 `*`匹配 URI 的任何部分，因此`stripe/*`排除`/stripe/webhook`、`/stripe/refunds`以及`/stripe`下的所有其他 URI：

```rust
use laravel::http::middleware::PreventRequestForgery;

.with_middleware(|middleware, _| {
    middleware.replace(
        PreventRequestForgery::new().except(["stripe/*", "webhooks/*"]),
    );
})
```

要排除单个路由，您可以在路由文件中的路由定义上调用`without_middleware`。这会将排除项保留在其适用的路由旁边：

```rust
use laravel::http::middleware::PreventRequestForgery;

route
    .post("/stripe/webhook", webhooks::stripe)
    .without_middleware::<PreventRequestForgery>();
```

<a name="accepting-requests-from-subdomains"></a>
## 接受来自子域的请求

某些应用程序跨越多个相互发布的子域。例如，`dashboard.example.com`上的页面可能会将表单发布到`example.com`。浏览器将该请求标记为来自同一站点而不是同一来源，因此`PreventRequestForgery`检查它是否有CSRF令牌。要让来自其他子域的请求在没有令牌的情况下通过，请将`src/app.rs`中的中间件替换为调用`allow_same_site`的中间件：

```rust
use laravel::http::middleware::PreventRequestForgery;

.with_middleware(|middleware, _| {
    middleware.replace(PreventRequestForgery::new().allow_same_site());
})
```
