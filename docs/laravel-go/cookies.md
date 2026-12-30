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

Cookie 可以在访客的浏览器中存储少量数据，供后续请求读取，例如用户偏好的配色或是否已关闭产品导览。从请求中读取客户端发来的 Cookie，将要发送的 Cookie 附加到处理函数返回的响应上。每个 Cookie 都是标准的`*http.Cookie`；`cookie`包可帮助你创建带有常用属性的 Cookie。

`web`中间件组中的路由会自动对 cookie 进行加密和签名，以便访问者无法读取或篡改它们。 `web`组之外的路由，例如`routes/api.go`组中的路由，会以未加密的方式发送 cookie。对于应保留在您的服务器上的数据，请使用[会话](session.md)。

<a name="reading-cookies"></a>
## 读取cookies

要从传入请求中检索 cookie，请在请求上调用`Cookie`。如果浏览器没有发送该 cookie，它会返回`*http.Cookie`或`http.ErrNoCookie`：

```go
package settings

import "go.laravel.com/web"

func Show(r *web.Request) *web.Response {
	theme := "light"
	if c, err := r.Cookie("theme"); err == nil {
		theme = c.Value
	}

	return web.Text("Your theme is " + theme)
}
```

在`web`中间件组的路由上，`c.Value`自动保存解密后的值。如果客户端修改了cookie的值并且解密失败，`r.Cookie`返回`http.ErrNoCookie`。要检索请求发送的每个 cookie，请调用`r.Cookies`。

<a name="sending-cookies"></a>
## 发送cookie

要将 cookie 附加到传出响应，请致电`WithCookie`。将`cookie.New`cookie的名称、值、生命周期作为[`time.Duration`](time.md#lengths-of-time)传递，如`30*24*time.Hour`：

```go
package settings

import (
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	return web.Text("Saved").WithCookie(cookie.New("theme", "dark", 30*24*time.Hour))
}
```

每个响应都支持`WithCookie`，包括重定向、视图和 JSON。例如，更新设置后重定向的处理函数可以将 cookie 直接附加到重定向：

```go
func Update(r *web.Request) *web.Response {
	return web.Redirect("/settings").WithCookie(cookie.New("theme", "dark", 30*24*time.Hour))
}
```

附加 cookie 会替换响应中已有的具有相同名称、路径和域的任何 cookie。 [中间件](middleware.md#middleware-and-responses)还可以将cookie附加到`next`返回的响应中。

<a name="cookie-attributes"></a>
### Cookie 属性

要仅保留 cookie 直至访问者关闭浏览器，请使用`cookie.Session`构建它，或将`0`作为生命周期传递给`cookie.New`。要在浏览器允许的时间内保留 cookie，请使用`cookie.Forever`。每个`cookie`函数返回一个标准的`*http.Cookie`，因此您可以通过设置其字段来自定义任何其他属性：

```go
package settings

import (
	"net/http"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	embed := cookie.Session("embed", "1")
	embed.SameSite = http.SameSiteNoneMode
	embed.Secure = true

	return web.Text("Saved").
		WithCookie(cookie.New("theme", "dark", 30*24*time.Hour)).
		WithCookie(cookie.Forever("cookie_consent", "accepted")).
		WithCookie(embed)
}
```

| 函数或字段 | 属性 | 效果 |
| --- | --- | --- |
| `cookie.New(name, value, lifetime)` | `Max-Age` | 将 cookie 保留这么长时间。传递`0`作为会话cookie。 |
| `cookie.Session(name, value)` | | 保留 cookie，直到访问者关闭浏览器。 |
| `cookie.Forever(name, value)` | `Max-Age` | 将 cookie 保留 400 天，这是浏览器允许的最长期限。 |
| `Expires` | `Expires` | 将 cookie 保留到某个时间，例如`date.EndOfDay(date.Now(r))`。 |
| `Path`, `Domain` | `Path`, `Domain` | 浏览器发送 cookie 的位置。 |
| `Secure` | `Secure` | 仅通过 HTTPS 发送 cookie。 |
| `HttpOnly` | `HttpOnly` | 对 JavaScript 隐藏 cookie。设置为`false`让脚本读取。 |
| `SameSite` | `SameSite` | 浏览器是否随其他站点的请求一起发送cookie：`http.SameSiteLaxMode`、`http.SameSiteStrictMode`或`http.SameSiteNoneMode`。 |

除非您自己设置，否则cookie会继承您的[会话配置](session.md#configuration)默认的`Path`、`Domain`、`Secure`和`SameSite`，并且`cookie`功能启用`HttpOnly`。这些默认设置对于大多数 cookie 来说都是安全的，因此您通常只需要选择生命周期。

<a name="deleting-cookies"></a>
### 删除cookies

要从浏览器中删除 cookie，请在响应中调用`WithoutCookie`。 Laravel 在其位置发送一个过期的 cookie，以便浏览器将其删除：

```go
func Dismiss(r *web.Request) *web.Response {
	return web.Text("Dismissed").WithoutCookie("tour")
}
```

如果 cookie 最初是使用自定义路径或域设置的，则浏览器仅在删除 cookie 指定相同的路径和域时才会将其删除。在这种情况下，用`cookie.Forget`构建删除cookie，设置这些字段，然后用`WithCookie`附加它：

```go
tour := cookie.Forget("tour")
tour.Path = "/admin"

return web.Text("Dismissed").WithCookie(tour)
```

<a name="cookies-and-encryption"></a>
## Cookie 和加密

`EncryptCookies`中间件首先在`web`[中间件组](middleware.md#middleware-groups)中运行，并使用应用程序的[加密密钥](encryption.md#configuration)加密每个传出的cookie。当浏览器在以后的请求中发回这些 cookie 时，`EncryptCookies`会在处理函数运行之前解密它们。如果 cookie 由于访问者篡改而无法解密，`EncryptCookies`将丢弃它，`r.Cookie`返回`http.ErrNoCookie`，就好像浏览器没有发送它一样。

> [!WARNING]
> `EncryptCookies`仅对通过它传回的响应中的 cookie 进行加密。在`web`组之外运行的中间件（例如全局中间件）会不加密地发送其 cookie。

<a name="excluding-cookies-from-encryption"></a>
### 从加密中排除 cookie

有时，JavaScript 或其他应用程序需要读取 cookie，例如在页面呈现之前应用访问者颜色主题的脚本。要从加密中排除特定cookie，请将`bootstrap/app.go`中的[`Middleware`选项](middleware.md#customizing-the-defaults)中的`EncryptCookies`替换：

```go
import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Replace(middleware.EncryptCookies{Except: []string{"theme"}})
},
```

为了让 JavaScript 读取浏览器中的 cookie，在构建时还要清除其`HttpOnly`字段：

```go
theme := cookie.Forever("theme", "dark")
theme.HttpOnly = false

return web.Text("Saved").WithCookie(theme)
```

> [!WARNING]
> 仅排除不包含敏感数据的 cookie。访问者可以读取和修改未加密的 cookie，因此始终将其值视为不受信任的输入。

<a name="testing"></a>
## 测试

在测试中，使用客户端的`WithCookie`发送传入cookie，并使用`AssertCookie`和`AssertCookieExpired`断言传出cookie。两者都使用纯值，因此您不需要自己加密或解密 cookie：

```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheThemeCanBeChanged(t *testing.T) {
	client := tests.New(t)

	client.WithCookie("theme", "dark").Get("/").AssertSee("Your theme is dark")

	client.Post("/theme", nil).AssertCookie("theme", "dark")

	client.Post("/tour/dismiss", nil).AssertCookieExpired("tour")
}
```

要了解更多关于测试客户端如何从一个响应到下一个请求携带cookie的信息，请查看测试指南的[cookie 和会话](testing.md#cookies-and-sessions)部分。
