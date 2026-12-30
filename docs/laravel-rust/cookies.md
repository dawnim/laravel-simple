# Cookie

- [简介](#introduction)
- [读取cookies](#reading-cookies)
- [发送cookie](#sending-cookies)
    - [Cookie 属性](#cookie-attributes)
    - [删除cookies](#deleting-cookies)
- [Cookie 和加密](#cookies-and-encryption)
    - [从加密中排除 cookie](#excluding-cookies-from-encryption)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Cookie 允许您的应用程序在访问者的浏览器中存储小块数据，并在以后的请求中读回这些数据，例如他们喜欢的颜色主题或他们是否取消了产品参观。您从`Request`读取传入的 cookie，并将传出的 cookie 附加到处理函数返回的响应中。

`web`中间件组中的路由会自动对 cookie 进行加密和签名，以便访问者无法读取或篡改它们。 `web`组之外的路由，例如`src/routes/api.rs`组中的路由，会以未加密的方式发送 cookie。对于应保留在您的服务器上的数据，请使用[会话](session.md)。

<a name="reading-cookies"></a>
## 读取cookies

要从传入请求中检索 cookie，请在`Request`上调用`cookie`。如果浏览器没有发送该 cookie，则返回`Option<String>`或`None`：

```rust
use laravel::prelude::*;

pub async fn show(request: Request) -> String {
    let theme = request.cookie("theme").unwrap_or_else(|| "light".to_owned());

    format!("Your theme is {theme}")
}
```

在`web`中间件组的路由上，`request.cookie(...)`自动返回解密后的值。如果cookie的值被客户端修改且解密失败，`cookie`返回`None`。

<a name="sending-cookies"></a>
## 发送cookie

要将 cookie 附加到传出响应，请调用`with_cookie`。传递`(name, value)`元组会创建一个会话范围的 cookie，该 cookie 会一直持续到用户关闭浏览器为止：

```rust
use laravel::prelude::*;

pub async fn update() -> Response {
    Response::new("Saved").with_cookie(("theme", "dark"))
}
```

每种响应类型都支持`with_cookie`，包括重定向、视图和`Json`。例如，更新设置后重定向的处理函数可能会将 cookie 直接附加到`Redirect`：

```rust
pub async fn update() -> Redirect {
    Redirect::to("/settings").with_cookie(("theme", "dark"))
}
```

附加 cookie 会替换响应中已有的具有相同名称、路径和域的任何 cookie。 [中间件](middleware.md)还可以将cookie附加到`next.run(request)`返回的响应中。

<a name="cookie-attributes"></a>
### Cookie 属性

要赋予 cookie 生命周期或自定义其属性，请构建`Cookie`而不是传递元组。生命周期以[跨度](time.md)的形式传递，如`30.days()`：

```rust
use laravel::cookie::{Cookie, SameSite};
use laravel::prelude::*;

pub async fn update() -> Response {
    Response::new("Saved")
        .with_cookie(Cookie::new("theme", "dark").max_age(30.days()))
        .with_cookie(Cookie::new("cookie_consent", "accepted").forever())
        .with_cookie(Cookie::new("embed", "1").same_site(SameSite::None).secure(true))
}
```

| 方法 | 属性 | 效果 |
| --- | --- | --- |
| `max_age(span)` | `Max-Age` | 将 cookie 保留这么长时间。 |
| `expires(time)` | `Expires` | 将 cookie 保留到某个时间，例如`laravel::now().end_of_day()?`。 |
| `forever()` | `Max-Age` | 将 cookie 保留 400 天，这是浏览器允许的最长期限。 |
| `path(path)`, `domain(domain)` | `Path`, `Domain` | 浏览器发送 cookie 的位置。 |
| `secure(bool)` | `Secure` | 仅通过 HTTPS 发送 cookie。 |
| `http_only(bool)` | `HttpOnly` | 对 JavaScript 隐藏 cookie。传`false`让脚本读取。 |
| `same_site(SameSite)` | `SameSite` | 浏览器是否随其他站点的请求一起发送cookie：`Lax`、`Strict`或`None`。 |

除非您覆盖它们，否则新的cookie会继承您的[会话配置](session.md#configuration)的`Path`、`Domain`、`Secure`和`SameSite`默认值，并启用`HttpOnly`。这些默认设置对于大多数 cookie 来说都是安全的，因此您通常只需要设置生命周期。

<a name="deleting-cookies"></a>
### 删除cookies

要从浏览器中删除 cookie，请在响应中调用`without_cookie`。 Laravel 在其位置发送一个过期的 cookie，以便浏览器将其删除：

```rust
use laravel::prelude::*;

pub async fn dismiss() -> Response {
    Response::new("Dismissed").without_cookie("tour")
}
```

如果 cookie 最初是使用自定义路径或域设置的，则浏览器仅在删除 cookie 指定相同的路径和域时才会将其删除。在这种情况下，传递带有这些属性的`Cookie`：

```rust
use laravel::cookie::Cookie;

Response::new("Dismissed").without_cookie(Cookie::new("tour", "").path("/admin"))
```

<a name="cookies-and-encryption"></a>
## Cookie 和加密

`EncryptCookies`中间件首先在`web`[中间件组](middleware.md#middleware-groups)中运行，并使用应用程序的[加密密钥](encryption.md#configuration)加密每个传出的cookie。当浏览器在后续请求中发回这些 cookie 时，`EncryptCookies`会在处理函数运行之前解密它们。如果 cookie 由于访问者篡改而无法解密，`EncryptCookies`将丢弃它，`request.cookie(...)`返回`None`。

> [!WARNING]
> `EncryptCookies`仅对通过它传回的响应中的 cookie 进行加密。在`web`组之外运行的中间件（例如全局中间件）会不加密地发送其 cookie。

<a name="excluding-cookies-from-encryption"></a>
### 从加密中排除 cookie

有时，JavaScript 或其他应用程序需要读取 cookie，例如在页面呈现之前应用访问者颜色主题的脚本。要从加密中排除特定cookie，请替换`src/app.rs`中`with_middleware`内的`EncryptCookies`：

```rust
use laravel::cookie::EncryptCookies;
use laravel::prelude::*;

Application::configure()
    .with_middleware(|middleware, _| {
        middleware.replace(EncryptCookies::except(["theme"]));
    })
```

为了让 JavaScript 读取浏览器中的 cookie，附加时还要禁用`HttpOnly`：

```rust
Response::new("Saved").with_cookie(Cookie::new("theme", "dark").http_only(false))
```

> [!WARNING]
> 仅排除不包含敏感数据的 cookie。访问者可以读取和修改未加密的 cookie，因此始终将其值视为不受信任的输入。

<a name="testing"></a>
## 测试

在测试中，使用`cookie`发送传入cookie，并使用`assert_cookie`和`assert_cookie_expired`断言传出cookie。两者都使用纯值，因此您不需要自己加密或解密 cookie：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_theme_can_be_changed(app: Application) {
    app.get("/").cookie("theme", "dark").await.assert_see("Your theme is dark");

    app.post("/theme").await.assert_cookie("theme", "dark");

    app.post("/tour/dismiss").await.assert_cookie_expired("tour");
}
```

要了解有关从一个响应到下一个带有`with_cookies_from`的请求携带cookie的更多信息，请查看测试指南的[cookie 和会话](testing.md#cookies-and-sessions)部分。
