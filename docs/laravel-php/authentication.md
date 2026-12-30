# 身份认证

- [简介](#introduction)
    - [入门套件](#starter-kits)
    - [数据库注意事项](#introduction-database-considerations)
    - [生态系统概述](#ecosystem-overview)
- [身份验证快速入门](#authentication-quickstart)
    - [安装入门套件](#install-a-starter-kit)
    - [检索经过身份验证的用户](#retrieving-the-authenticated-user)
    - [保护路由](#protecting-routes)
    - [登录限制](#login-throttling)
- [手动验证用户身份](#authenticating-users)
    - [记住用户](#remembering-users)
    - [其他认证方法](#other-authentication-methods)
- [HTTP 基本身份验证](#http-basic-authentication)
    - [无状态 HTTP 基本身份验证](#stateless-http-basic-authentication)
- [注销](#logging-out)
    - [使其他设备上的会话失效](#invalidating-sessions-on-other-devices)
- [密码确认](#password-confirmation)
    - [配置](#password-confirmation-configuration)
    - [路由](#password-confirmation-routing)
    - [保护路由](#password-confirmation-protecting-routes)
- [添加自定义守卫](#adding-custom-guards)
    - [关闭请求守卫](#closure-request-guards)
- [添加自定义用户提供者](#adding-custom-user-providers)
    - [用户提供商契约](#the-user-provider-contract)
    - [可验证的契约](#the-authenticatable-contract)
- [自动密码重新哈希](#automatic-password-rehashing)
- [社会认证](/docs/{{version}}/socialite)
- [事件](#events)

<a name="introduction"></a>
## 简介

许多 Web 应用程序为其用户提供了一种通过应用程序进行身份验证并“登录”的方法。在 Web 应用程序中实现此功能可能是一项复杂且存在潜在风险的工作。为此，Laravel致力于为您提供快速、安全、轻松地实施身份验证所需的工具。

Laravel的认证设施的核心是由“守卫者”和“提供者”组成。守卫定义如何针对每个请求对用户进行身份验证。例如，Laravel附带一个`session`守卫，它使用会话存储和 cookie 来维护状态。

提供者定义如何从持久存储中检索用户。 Laravel附带对使用[Eloquent](/docs/{{version}}/eloquent)和数据库查询生成器检索用户的支持。但是，您可以根据应用程序的需要自由定义其他提供程序。

您的应用程序的身份验证配置文件位于`config/auth.php`。该文件包含几个记录良好的选项，用于调整Laravel的身份验证服务的行为。

> [!NOTE]
> 守卫和提供者不应与“角色”和“权限”混淆。要了解更多有关通过权限授权用户操作的信息，请参阅[授权](/docs/{{version}}/authorization)文档。

<a name="starter-kits"></a>
### 入门套件

想快速入门吗？在新的Laravel应用程序中安装[Laravel 应用入门套件](/docs/{{version}}/starter-kits)。迁移数据库后，将浏览器导航至`/register`或分配给您的应用程序的任何其他 URL。入门套件将负责搭建您的整个身份验证系统！

**即使您选择不在最终的Laravel应用程序中使用入门工具包，安装[入门套件](/docs/{{version}}/starter-kits)也可能是学习如何在实际的Laravel项目中实现Laravel的所有身份验证功能的绝佳机会。**由于Laravel入门工具包包含您的身份验证控制器、路由和视图，因此您可以检查这些文件中的代码以了解如何实现Laravel的身份验证功能。

<a name="introduction-database-considerations"></a>
### 数据库注意事项

默认情况下，Laravel包含`app/Models`目录中的`App\Models\User` [Eloquent模型](/docs/{{version}}/eloquent)。该模型可以与默认的Eloquent认证驱动一起使用。

如果您的应用程序不使用Eloquent，您可以使用`database`身份验证提供程序，该身份验证提供程序使用Laravel查询构建器。如果您的应用程序使用MongoDB，请查看MongoDB官方[Laravel 用户认证文档](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/current/user-authentication/)。

在为`App\Models\User`模型构建数据库模式时，请确保密码列的长度至少为 60 个字符。当然，新的Laravel应用程序中包含的`users`表迁移已经创建了超过此长度的列。

另外，您应该验证您的`users`（或等效）表是否包含一个可空的、包含 100 个字符的字符串`remember_token`列。此列将用于为在登录应用程序时选择“记住我”选项的用户存储令牌。同样，新的Laravel应用程序中包含的默认`users`表迁移已经包含此列。

<a name="ecosystem-overview"></a>
### 生态系统概述

Laravel提供了几个与身份验证相关的包。在继续之前，我们将回顾Laravel中的一般身份验证生态系统并讨论每个包的预期用途。

首先，考虑身份验证的工作原理。使用网络浏览器时，用户将通过登录表单提供用户名和密码。如果这些凭据正确，应用程序会将有关经过身份验证的用户的信息存储在用户的[会话](/docs/{{version}}/session)中。发送到浏览器的 cookie 包含会话 ID，以便对应用程序的后续请求可以将用户与正确的会话相关联。收到会话cookie后，应用程序将根据会话ID检索会话数据，注意会话中已存储身份验证信息，并将认为用户“已通过身份验证”。

当远程服务需要进行身份验证才能访问 API 时，通常不使用 cookie 进行身份验证，因为没有 Web 浏览器。相反，远程服务会针对每个请求向 API 发送一个 API 令牌。应用程序可以根据有效 API 令牌表验证传入令牌，并“验证”该请求是否由与该 API 令牌关联的用户执行。

<a name="laravels-built-in-browser-authentication-services"></a>
#### Laravel内置浏览器认证服务

Laravel包括内置的身份验证和会话服务，通常通过`Auth`和`Session`门面进行访问。这些功能为从 Web 浏览器发起的请求提供基于 cookie 的身份验证。它们提供的方法允许您验证用户的凭据并对用户进行身份验证。此外，这些服务将自动在用户会话中存储正确的身份验证数据并发出用户的会话 cookie。本文档中包含有关如何使用这些服务的讨论。

**应用入门套件**

正如本文档中所讨论的，您可以手动与这些身份验证服务交互，以构建应用程序自己的身份验证层。然而，为了帮助您更快地入门，我们发布了[免费入门套件](/docs/{{version}}/starter-kits)，它为整个身份验证层提供了强大、现代的脚手架。

<a name="laravels-api-authentication-services"></a>
#### Laravel的API认证服务

Laravel提供两个可选包来帮助您管理API令牌和验证使用API令牌发出的请求：[Passport](/docs/{{version}}/passport)和[Sanctum](/docs/{{version}}/sanctum)。请注意，这些库和Laravel内置的基于 cookie 的身份验证库并不相互排斥。这些库主要专注于 API 令牌身份验证，而内置身份验证服务则专注于基于 cookie 的浏览器身份验证。许多应用程序将使用Laravel内置的基于 cookie 的身份验证服务和Laravel的 API 身份验证包之一。

**护照**

Passport 是一个 OAuth2 身份验证提供程序，提供各种 OAuth2“授权类型”，允许您颁发各种类型的令牌。一般来说，这是一个强大且复杂的 API 身份验证包。然而，大多数应用程序不需要 OAuth2 规范提供的复杂功能，这可能会让用户和开发人员感到困惑。此外，开发人员历来对如何使用 Passport 等 OAuth2 身份验证提供程序对 SPA 应用程序或移动应用程序进行身份验证感到困惑。

**Sanctum**

为了应对 OAuth2 的复杂性和开发人员的困惑，我们着手构建一个更简单、更精简的身份验证包，可以处理来自 Web 浏览器的第一方 Web 请求和通过令牌的 API 请求。这一目标是随着[Laravel Sanctum](/docs/{{version}}/sanctum)的发布而实现的，对于那些除了 API 之外还将提供第一方 Web UI 的应用程序，或者将由与后端Laravel应用程序分开存在的单页应用程序 (SPA) 或提供移动客户端的应用程序提供支持的应用程序，应将其视为首选和推荐的身份验证包。

Laravel Sanctum是一个混合Web/API身份验证包，可以管理您的应用程序的整个身份验证过程。这是可能的，因为当基于Sanctum的应用程序收到请求时，Sanctum将首先确定该请求是否包含引用经过身份验证的会话的会话 cookie。 Sanctum通过调用我们之前讨论过的Laravel的内置身份验证服务来实现此目的。如果请求未通过会话 cookie 进行身份验证，Sanctum将检查 API 令牌的请求。如果存在 API 令牌，Sanctum将使用该令牌验证请求。要了解有关此过程的更多信息，请查阅Sanctum的[“它是如何运作的”](/docs/{{version}}/sanctum#how-it-works)文档。

<a name="summary-choosing-your-stack"></a>
#### 总结和选择你的堆栈

总之，如果您的应用程序将使用浏览器访问，并且您正在构建一个整体的Laravel应用程序，那么您的应用程序将使用Laravel的内置身份验证服务。

接下来，如果您的应用程序提供了可供第三方使用的 API，您将在[Passport](/docs/{{version}}/passport)或[Sanctum](/docs/{{version}}/sanctum)之间进行选择，为您的应用程序提供 API 令牌身份验证。一般来说，如果可能的话，应该优先选择Sanctum，因为它是一个简单、完整的 API 身份验证、SPA 身份验证和移动身份验证的解决方案，包括对“范围”或“能力”的支持。

如果您正在构建由Laravel后端支持的单页应用程序（SPA），则应该使用[Laravel Sanctum](/docs/{{version}}/sanctum)。当使用Sanctum时，您将需要[手动实现您自己的后端身份验证路由](#authenticating-users)或使用[Laravel 强化](/docs/{{version}}/fortify)作为无头身份验证后端服务，为注册、密码重置、电子邮件验证等功能提供路由和控制器。

当您的应用程序绝对需要 OAuth2 规范提供的所有功能时，可以选择 Passport。此外，如果您正在构建一个将由 AI 客户端访问的[MCP服务器](/docs/{{version}}/mcp)，您应该使用 Passport，因为 MCP 客户端通常期望[使用 OAuth 进行身份验证](/docs/{{version}}/mcp#oauth)。

而且，如果您想快速入门，我们很高兴推荐[我们的应用程序入门套件](/docs/{{version}}/starter-kits)作为启动新Laravel应用程序的快速方法，该应用程序已经使用我们首选的Laravel内置身份验证服务的身份验证堆栈。

<a name="authentication-quickstart"></a>
## 身份验证快速入门

> [!NOTE]
> 文档的这一部分讨论通过[Laravel 应用入门套件](/docs/{{version}}/starter-kits)对用户进行身份验证，其中包括 UI 脚手架，可帮助您快速入门。如果您想直接与Laravel的认证系统集成，请查看[手动验证用户身份](#authenticating-users)的文档。

<a name="install-a-starter-kit"></a>
### 安装入门套件

首先，你应该[安装Laravel应用程序入门套件](/docs/{{version}}/starter-kits)。我们的入门套件提供了设计精美的起点，可将身份验证融入到您全新的Laravel应用程序中。

<a name="retrieving-the-authenticated-user"></a>
### 检索经过身份验证的用户

从入门工具包创建应用程序并允许用户注册您的应用程序并进行身份验证后，您通常需要与当前经过身份验证的用户进行交互。在处理传入请求时，您可以通过`Auth`门面的`user`方法访问经过身份验证的用户：

```php
use Illuminate\Support\Facades\Auth;

// Retrieve the currently authenticated user...
$user = Auth::user();

// Retrieve the currently authenticated user's ID...
$id = Auth::id();
```

或者，一旦用户通过身份验证，您可以通过`Illuminate\Http\Request`实例访问经过身份验证的用户。请记住，类型提示类将自动注入到您的控制器方法中。通过类型提示`Illuminate\Http\Request`对象，您可以通过请求的`user`方法从应用程序中的任何控制器方法方便地访问经过身份验证的用户：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class FlightController extends Controller
{
    /**
     * Update the flight information for an existing flight.
     */
    public function update(Request $request): RedirectResponse
    {
        $user = $request->user();

        // ...

        return redirect('/flights');
    }
}
```

<a name="determining-if-the-current-user-is-authenticated"></a>
#### 确定当前用户是否已通过身份验证

要确定发出传入 HTTP 请求的用户是否经过身份验证，您可以在`Auth`门面上使用`check`方法。如果用户通过验证，该方法将返回`true`：

```php
use Illuminate\Support\Facades\Auth;

if (Auth::check()) {
    // The user is logged in...
}
```

> [!NOTE]
> 尽管可以使用`check`方法确定用户是否经过身份验证，但在允许用户访问某些路由/控制器之前，您通常会使用中间件来验证用户是否经过身份验证。要了解更多信息，请查看[保护路由](/docs/{{version}}/authentication#protecting-routes)上的文档。

<a name="protecting-routes"></a>
### 保护路由

[路由中间件](/docs/{{version}}/middleware)可用于仅允许经过身份验证的用户访问给定的路由。 Laravel附带一个`auth`中间件，它是`Illuminate\Auth\Middleware\Authenticate`类的[中间件别名](/docs/{{version}}/middleware#middleware-aliases)。由于这个中间件已经在内部被别名为Laravel，所以你需要做的就是将中间件附加到路由定义上：

```php
Route::get('/flights', function () {
    // Only authenticated users may access this route...
})->middleware('auth');
```

<a name="redirecting-unauthenticated-users"></a>
#### 重定向未经身份验证的用户

当`auth`中间件检测到未经身份验证的用户时，会将用户重定向到`login` [命名路由](/docs/{{version}}/routing#named-routes)。您可以使用应用程序的`bootstrap/app.php`文件中的`redirectGuestsTo`方法修改此行为：

```php
use Illuminate\Http\Request;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->redirectGuestsTo('/login');

    // Using a closure...
    $middleware->redirectGuestsTo(fn (Request $request) => route('login'));
})
```

<a name="redirecting-authenticated-users"></a>
#### 重定向经过身份验证的用户

当`guest`中间件检测到经过身份验证的用户时，它会将用户重定向到`dashboard`或`home`命名路由。您可以使用应用程序的`bootstrap/app.php`文件中的`redirectUsersTo`方法修改此行为：

```php
use Illuminate\Http\Request;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->redirectUsersTo('/panel');

    // Using a closure...
    $middleware->redirectUsersTo(fn (Request $request) => route('panel'));
})
```

<a name="specifying-a-guard"></a>
#### 指定守卫

当将`auth`中间件附加到路由时，您还可以指定应使用哪个“守卫”来验证用户身份。指定的防护应对应于`auth.php`配置文件的`guards`数组中的键之一：

```php
Route::get('/flights', function () {
    // Only authenticated users may access this route...
})->middleware('auth:admin');
```

<a name="login-throttling"></a>
### 登录限制

如果您使用我们的[应用入门套件](/docs/{{version}}/starter-kits)之一，速率限制将自动应用于登录尝试。默认情况下，如果用户在多次尝试后未能提供正确的凭据，则将在一分钟内无法登录。限制对于用户的用户名/电子邮件地址及其 IP 地址是唯一的。

> [!NOTE]
> 如果您想对应用中的其他路由进行速率限制，请勾选[速率限制文档](/docs/{{version}}/routing#rate-limiting)。

<a name="authenticating-users"></a>
## 手动验证用户身份

您不需要使用Laravel的[应用入门套件](/docs/{{version}}/starter-kits)附带的认证脚手架。如果您选择不使用此脚手架，则需要直接使用Laravel身份验证类来管理用户身份验证。别担心，这很容易！

我们将通过`Auth` [门面](/docs/{{version}}/facades)访问Laravel的身份验证服务，因此我们需要确保在类的顶部导入`Auth`门面。接下来我们来看看`attempt`的方法。 `attempt`方法通常用于处理来自应用程序“登录”表单的身份验证尝试。如果认证成功，则应重新生成用户的[会话](/docs/{{version}}/session)，以防止[会话固定](https://en.wikipedia.org/wiki/Session_fixation)：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\Auth;

class LoginController extends Controller
{
    /**
     * Handle an authentication attempt.
     */
    public function authenticate(Request $request): RedirectResponse
    {
        $credentials = $request->validate([
            'email' => ['required', 'email'],
            'password' => ['required'],
        ]);

        if (Auth::attempt($credentials)) {
            $request->session()->regenerate();

            return redirect()->intended('dashboard');
        }

        return back()->withErrors([
            'email' => 'The provided credentials do not match our records.',
        ])->onlyInput('email');
    }
}
```

`attempt`方法接受键/值对数组作为其第一个参数。数组中的值将用于在数据库表中查找用户。所以，在上面的例子中，将通过`email`列的值来检索用户。如果找到用户，存储在数据库中的哈希密码将与通过数组传递给方法的`password`值进行比较。您不应该对传入请求的`password`值进行哈希处理，因为框架会在将其与数据库中的哈希密码进行比较之前自动对该值进行哈希处理。如果两个哈希密码匹配，将为用户启动经过身份验证的会话。

请记住，Laravel的身份验证服务将根据您的身份验证防护的“提供者”配置从您的数据库中检索用户。默认的`config/auth.php`配置文件中指定了Eloquent用户提供者，并指示检索用户时使用`App\Models\User`模型。您可以根据应用程序的需要在配置文件中更改这些值。

如果认证成功，`attempt`方法将返回`true`。否则，`false`将被退回。

Laravel的重定向器提供的`intended`方法会将用户重定向到他们尝试访问的URL，然后被身份验证中间件拦截。如果预期目的地不可用，则可以为此方法提供后备 URI。

<a name="specifying-additional-conditions"></a>
#### 指定附加条件

如果您愿意，除了用户的电子邮件和密码之外，您还可以在身份验证查询中添加额外的查询条件。为此，我们可以简单地将查询条件添加到传递给`attempt`方法的数组中。例如，我们可以验证用户是否被标记为“活跃”：

```php
if (Auth::attempt(['email' => $email, 'password' => $password, 'active' => 1])) {
    // Authentication was successful...
}
```

对于复杂的查询条件，您可以在凭据数组中提供一个闭包。该闭包将与查询实例一起调用，允许您根据应用程序的需求自定义查询：

```php
use Illuminate\Database\Eloquent\Builder;

if (Auth::attempt([
    'email' => $email,
    'password' => $password,
    fn (Builder $query) => $query->has('activeSubscription'),
])) {
    // Authentication was successful...
}
```

> [!NOTE]
> 在这些示例中，`email`不是必需选项，它仅用作示例。您应该使用与数据库表中的“用户名”相对应的任何列名称。

`attemptWhen`方法接收闭包作为其第二个参数，可用于在实际验证用户之前对潜在用户执行更广泛的检查。闭包接收潜在用户并应返回`true`或`false`以指示用户是否可以通过身份验证：

```php
if (Auth::attemptWhen([
    'email' => $email,
    'password' => $password,
], function (User $user) {
    return $user->isNotBanned();
})) {
    // Authentication was successful...
}
```

<a name="accessing-specific-guard-instances"></a>
#### 访问特定的 Guard 实例

通过`Auth`门面的`guard`方法，您可以指定在验证用户身份时要使用哪个守卫实例。这允许您使用完全独立的可验证模型或用户表来管理应用程序不同部分的身份验证。

传递给`guard`方法的守卫名称应与`auth.php`配置文件中配置的守卫之一相对应：

```php
if (Auth::guard('admin')->attempt($credentials)) {
    // ...
}
```

<a name="remembering-users"></a>
### 记住用户

许多网络应用程序在其登录表单上提供了“记住我”复选框。如果您想在应用程序中提供“记住我”功能，您可以将布尔值作为第二个参数传递给`attempt`方法。

当该值为`true`时，Laravel将无限期地保持用户身份验证或直到他们手动注销。您的`users`表必须包含字符串`remember_token`列，该列将用于存储“记住我”标记。新的Laravel应用程序包含的`users`表迁移已经包含此列：

```php
use Illuminate\Support\Facades\Auth;

if (Auth::attempt(['email' => $email, 'password' => $password], $remember)) {
    // The user is being remembered...
}
```

如果您的应用程序提供“记住我”功能，您可以使用`viaRemember`方法来确定当前经过身份验证的用户是否是使用“记住我”cookie 进行身份验证的：

```php
use Illuminate\Support\Facades\Auth;

if (Auth::viaRemember()) {
    // ...
}
```

<a name="other-authentication-methods"></a>
### 其他认证方法

<a name="authenticate-a-user-instance"></a>
#### 验证用户实例

如果您需要将现有的用户实例设置为当前已认证的用户，您可以将用户实例传递给`Auth`门面的`login`方法。给定的用户实例必须是`Illuminate\Contracts\Auth\Authenticatable` [契约](/docs/{{version}}/contracts)的实现。 Laravel中包含的`App\Models\User`模型已经实现了这个接口。当您已经拥有有效的用户实例时，例如在用户注册到您的应用程序后，这种身份验证方法非常有用：

```php
use Illuminate\Support\Facades\Auth;

Auth::login($user);
```

您可以将布尔值作为第二个参数传递给`login`方法。该值指示经过身份验证的会话是否需要“记住我”功能。请记住，这意味着会话将无限期地进行身份验证，或者直到用户手动注销应用程序为止：

```php
Auth::login($user, $remember = true);
```

如果需要，您可以在调用`login`方法之前指定一个认证守卫：

```php
Auth::guard('admin')->login($user);
```

<a name="authenticate-a-user-by-id"></a>
#### 通过 ID 验证用户

要使用数据库记录的主键来验证用户，可以使用`loginUsingId`方法。此方法接受您要验证的用户的主键：

```php
Auth::loginUsingId(1);
```

您可以将布尔值传递给`loginUsingId`方法的`remember`参数。该值指示经过身份验证的会话是否需要“记住我”功能。请记住，这意味着会话将无限期地进行身份验证，或者直到用户手动注销应用程序为止：

```php
Auth::loginUsingId(1, remember: true);
```

<a name="authenticate-a-user-once"></a>
#### 对用户进行一次身份验证

您可以使用`once`方法对单个请求的应用程序的用户进行身份验证。调用此方法时不会使用任何会话或cookie，并且不会调度`Login`事件：

```php
if (Auth::once($credentials)) {
    // ...
}
```

<a name="http-basic-authentication"></a>
## HTTP 基本身份验证

[HTTP 基本身份验证](https://en.wikipedia.org/wiki/Basic_access_authentication)提供了一种快速的方法来验证您的应用程序的用户，而无需设置专用的“登录”页面。首先，将`auth.basic` [中间件](/docs/{{version}}/middleware)附加到路由。 `auth.basic`中间件包含在Laravel框架中，因此不需要定义它：

```php
Route::get('/profile', function () {
    // Only authenticated users may access this route...
})->middleware('auth.basic');
```

将中间件附加到路由后，在浏览器中访问路由时，系统会自动提示您输入凭据。默认情况下，`auth.basic`中间件会假设`users`数据库表中的`email`列是用户的“用户名”。

<a name="a-note-on-fastcgi"></a>
#### 关于 FastCGI 的注释

如果您使用[PHP 快速CGI](https://www.php.net/manual/en/install.fpm.php)和 Apache 为您的Laravel应用程序提供服务，HTTP 基本身份验证可能无法正常工作。要纠正这些问题，可以将以下行添加到应用程序的`.htaccess`文件中：

```apache
RewriteCond %{HTTP:Authorization} ^(.+)$
RewriteRule .* - [E=HTTP_AUTHORIZATION:%{HTTP:Authorization}]
```

<a name="stateless-http-basic-authentication"></a>
### 无状态 HTTP 基本身份验证

您还可以使用 HTTP 基本身份验证，而无需在会话中设置用户标识符 cookie。如果您选择使用 HTTP 身份验证来验证对应用程序 API 的请求，这将非常有用。为了实现这一点，[定义一个中间件](/docs/{{version}}/middleware)调用`onceBasic`方法。如果`onceBasic`方法没有返回响应，则请求可能会进一步传递到应用程序中：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Symfony\Component\HttpFoundation\Response;

class AuthenticateOnceWithBasicAuth
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        return Auth::onceBasic() ?: $next($request);
    }

}
```

接下来，将中间件附加到路由：

```php
Route::get('/api/user', function () {
    // Only authenticated users may access this route...
})->middleware(AuthenticateOnceWithBasicAuth::class);
```

<a name="logging-out"></a>
## 注销

要手动使用户退出您的应用程序，您可以使用`Auth`门面提供的`logout`方法。这将从用户会话中删除身份验证信息，以便后续请求不会经过身份验证。

除了调用`logout`方法之外，建议您使用户的会话无效并重新生成他们的[CSRF 令牌](/docs/{{version}}/csrf)。注销用户后，您通常会将用户重定向到应用程序的根目录：

```php
use Illuminate\Http\Request;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\Auth;

/**
 * Log the user out of the application.
 */
public function logout(Request $request): RedirectResponse
{
    Auth::logout();

    $request->session()->invalidate();

    $request->session()->regenerateToken();

    return redirect('/');
}
```

<a name="invalidating-sessions-on-other-devices"></a>
### 使其他设备上的会话失效

Laravel还提供了一种机制，可以使用户在其他设备上活动的会话失效并“注销”，而无需使当前设备上的会话失效。当用户更改或更新其密码并且您希望使其他设备上的会话无效同时保持当前设备经过身份验证时，通常会使用此功能。

在开始之前，您应该确保`Illuminate\Session\Middleware\AuthenticateSession`中间件包含在应该接收会话身份验证的路由中。通常，您应该将此中间件放置在路由组定义上，以便它可以应用于应用程序的大多数路由。默认情况下，`AuthenticateSession`中间件可以使用`auth.session` [中间件别名](/docs/{{version}}/middleware#middleware-aliases)附加到路由：

```php
Route::middleware(['auth', 'auth.session'])->group(function () {
    Route::get('/', function () {
        // ...
    });
});
```

然后，就可以使用`Auth`门面提供的`logoutOtherDevices`方法。此方法要求用户确认其当前密码，您的应用程序应通过输入表单接受该密码：

```php
use Illuminate\Support\Facades\Auth;

Auth::logoutOtherDevices($currentPassword);
```

当调用`logoutOtherDevices`方法时，用户的其他会话将完全失效，这意味着他们将从之前验证过的所有守卫中“注销”。

<a name="password-confirmation"></a>
## 密码确认

在构建应用程序时，您有时可能会执行一些操作，要求用户在执行操作之前或在将用户重定向到应用程序的敏感区域之前确认其密码。 Laravel包含内置中间件，使此过程变得轻而易举。实现此功能需要您定义两个路由：一个路由用于显示要求用户确认密码的视图，另一个路由用于确认密码有效并将用户重定向到其预期目的地。

> [!NOTE]
> 以下文档讨论如何直接与Laravel的密码确认功能集成；但是，如果您想更快地开始使用，[Laravel 应用入门套件](/docs/{{version}}/starter-kits)包括对此功能的支持！

<a name="password-confirmation-configuration"></a>
### 配置

确认密码后，三小时内不会要求用户再次确认密码。但是，您可以通过更改应用程序的`config/auth.php`配置文件中的`password_timeout`配置值来配置重新提示用户输入密码之前的时间长度。

<a name="password-confirmation-routing"></a>
### 路由

<a name="the-password-confirmation-form"></a>
#### 密码确认表

首先，我们将定义一个路由来显示请求用户确认密码的视图：

```php
Route::get('/confirm-password', function () {
    return view('auth.confirm-password');
})->middleware('auth')->name('password.confirm');
```

正如您所期望的，该路由返回的视图应该有一个包含`password`字段的表单。此外，请随意在视图中包含文本，说明用户正在进入应用程序的受保护区域并且必须确认其密码。

<a name="confirming-the-password"></a>
#### 确认密码

接下来，我们将定义一个路由来处理“确认密码”视图中的表单请求。该路由将负责验证密码并将用户重定向到其预期目的地：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;

Route::post('/confirm-password', function (Request $request) {
    if (! Hash::check($request->password, $request->user()->password)) {
        return back()->withErrors([
            'password' => ['The provided password does not match our records.']
        ]);
    }

    $request->session()->passwordConfirmed();

    return redirect()->intended();
})->middleware(['auth', 'throttle:6,1']);
```

在继续之前，让我们更详细地研究一下这条路由。首先，确定请求的`password`字段是否与经过身份验证的用户的密码实际匹配。如果密码有效，我们需要通知Laravel的会话用户已确认其密码。 `passwordConfirmed`方法将在用户会话中设置一个时间戳，Laravel可以使用该时间戳来确定用户上次确认密码的时间。最后，我们可以将用户重定向到他们的预期目的地。

<a name="password-confirmation-protecting-routes"></a>
### 保护路由

您应该确保任何执行需要最近密码确认的操作的路由都被分配了`password.confirm`中间件。该中间件包含在Laravel的默认安装中，并将自动将用户的预期目的地存储在会话中，以便用户在确认密码后可以重定向到该位置。将用户的预期目的地存储在会话中后，中间件会将用户重定向到`password.confirm` [命名路由](/docs/{{version}}/routing#named-routes)：

```php
Route::get('/settings', function () {
    // ...
})->middleware(['password.confirm']);

Route::post('/settings', function () {
    // ...
})->middleware(['password.confirm']);
```

<a name="adding-custom-guards"></a>
## 添加自定义守卫

您可以使用`Auth`门面上的`extend`方法定义自己的身份验证防护。您应该在[服务提供商](/docs/{{version}}/providers)内调用`extend`方法。由于Laravel已经附带了`AppServiceProvider`，我们可以将代码放置在该提供程序中：

```php
<?php

namespace App\Providers;

use App\Services\Auth\JwtGuard;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    // ...

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Auth::extend('jwt', function (Application $app, string $name, array $config) {
            // Return an instance of Illuminate\Contracts\Auth\Guard...

            return new JwtGuard(Auth::createUserProvider($config['provider']));
        });
    }
}
```

正如您在上面的示例中看到的，传递给`extend`方法的回调应该返回`Illuminate\Contracts\Auth\Guard`的实现。该接口包含一些您需要实现来定义自定义防护的方法。一旦定义了自定义守卫，您就可以在`auth.php`配置文件的`guards`配置中引用该守卫：

```php
'guards' => [
    'api' => [
        'driver' => 'jwt',
        'provider' => 'users',
    ],
],
```

<a name="closure-request-guards"></a>
### 关闭请求守卫

实现自定义的、基于 HTTP 请求的身份验证系统的最简单方法是使用`Auth::viaRequest`方法。此方法允许您使用单个闭包快速定义身份验证过程。

首先，在应用程序的`AppServiceProvider`的`boot`方法中调用`Auth::viaRequest`方法。 `viaRequest`方法接受身份验证驱动程序名称作为其第一个参数。该名称可以是描述您的自定义防护的任何字符串。传递给该方法的第二个参数应该是一个闭包，用于接收传入的 HTTP 请求并返回一个用户实例，或者，如果身份验证失败，则`null`：

```php
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Auth::viaRequest('custom-token', function (Request $request) {
        return User::where('token', (string) $request->token)->first();
    });
}
```

定义自定义身份验证驱动程序后，您可以将其配置为`auth.php`配置文件的`guards`配置中的驱动程序：

```php
'guards' => [
    'api' => [
        'driver' => 'custom-token',
    ],
],
```

最后，您可以在将身份验证中间件分配给路由时引用守卫：

```php
Route::middleware('auth:api')->group(function () {
    // ...
});
```

<a name="adding-custom-user-providers"></a>
## 添加自定义用户提供者

如果您不使用传统的关系数据库来存储您的用户，您将需要使用您自己的身份验证用户提供程序扩展Laravel。我们将使用`Auth`门面上的`provider`方法来定义自定义用户提供者。用户提供者解析器应该返回`Illuminate\Contracts\Auth\UserProvider`的实现：

```php
<?php

namespace App\Providers;

use App\Extensions\MongoUserProvider;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    // ...

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Auth::provider('mongo', function (Application $app, array $config) {
            // Return an instance of Illuminate\Contracts\Auth\UserProvider...

            return new MongoUserProvider($app->make('mongo.connection'));
        });
    }
}
```

使用`provider`方法注册提供商后，您可以在`auth.php`配置文件中切换到新的用户提供商。首先，定义一个使用你的新驱动程序的`provider`：

```php
'providers' => [
    'users' => [
        'driver' => 'mongo',
    ],
],
```

最后，您可以在`guards`配置中引用该提供程序：

```php
'guards' => [
    'web' => [
        'driver' => 'session',
        'provider' => 'users',
    ],
],
```

<a name="the-user-provider-contract"></a>
### 用户提供商契约

`Illuminate\Contracts\Auth\UserProvider`实现负责从持久存储系统（例如 MySQL、MongoDB 等）中获取`Illuminate\Contracts\Auth\Authenticatable`实现。这两个接口允许Laravel身份验证机制继续运行，无论用户数据如何存储或使用什么类型的类来表示经过身份验证的用户：

我们看一下`Illuminate\Contracts\Auth\UserProvider`契约：

```php
<?php

namespace Illuminate\Contracts\Auth;

interface UserProvider
{
    public function retrieveById($identifier);
    public function retrieveByToken($identifier, $token);
    public function updateRememberToken(Authenticatable $user, $token);
    public function retrieveByCredentials(array $credentials);
    public function validateCredentials(Authenticatable $user, array $credentials);
    public function rehashPasswordIfRequired(Authenticatable $user, array $credentials, bool $force = false);
}
```

`retrieveById`函数通常接收代表用户的键，例如来自 MySQL 数据库的自动递增 ID。该方法应检索并返回与 ID 匹配的`Authenticatable`实现。

`retrieveByToken`函数通过唯一的`$identifier`和“记住我”`$token`来检索用户，通常存储在数据库列中，例如`remember_token`。与前面的方法一样，此方法应返回具有匹配标记值的`Authenticatable`实现。

`updateRememberToken`方法用新的`$token`更新`$user`实例的`remember_token`。在成功的“记住我”身份验证尝试或用户注销时，将向用户分配新的令牌。

当尝试对应用程序进行身份验证时，`retrieveByCredentials`方法接收传递给`Auth::attempt`方法的凭据数组。然后，该方法应该“查询”底层持久存储以查找与这些凭据匹配的用户。通常，此方法将运行带有“where”条件的查询，搜索“用户名”与`$credentials['username']`的值匹配的用户记录。该方法应该返回`Authenticatable`的实现。 **此方法不应尝试进行任何密码验证或身份验证。**

`validateCredentials`方法应将给定的`$user`与`$credentials`进行比较以验证用户身份。例如，此方法通常会使用`Hash::check`方法来比较`$user->getAuthPassword()`的值与`$credentials['password']`的值。该方法应返回`true`或`false`，表明密码是否有效。

如果需要和支持，`rehashPasswordIfRequired`方法应该重新哈希给定`$user`的密码。例如，该方法通常会使用`Hash::needsRehash`方法来确定`$credentials['password']`值是否需要重新哈希。如果需要重新哈希密码，则应使用`Hash::make`方法重新哈希密码并更新底层持久存储中的用户记录。

<a name="the-authenticatable-contract"></a>
### 可验证的契约

现在我们已经探索了`UserProvider`上的每个方法，让我们看看`Authenticatable`契约。请记住，用户提供者应该从`retrieveById`、`retrieveByToken`和`retrieveByCredentials`方法返回此接口的实现：

```php
<?php

namespace Illuminate\Contracts\Auth;

interface Authenticatable
{
    public function getAuthIdentifierName();
    public function getAuthIdentifier();
    public function getAuthPasswordName();
    public function getAuthPassword();
    public function getRememberToken();
    public function setRememberToken($value);
    public function getRememberTokenName();
}
```

这个界面很简单。 `getAuthIdentifierName`方法应返回用户的“主键”列的名称，`getAuthIdentifier`方法应返回用户的“主键”。当使用 MySQL 后端时，这可能是分配给用户记录的自动递增主键。 `getAuthPasswordName`方法应该返回用户密码列的名称。 `getAuthPassword`方法应该返回用户的哈希密码。

该接口允许身份验证系统与任何“用户”类一起工作，无论您使用什么 ORM 或存储抽象层。默认情况下，Laravel在`app/Models`目录下包含一个实现该接口的`App\Models\User`类。

<a name="automatic-password-rehashing"></a>
## 自动密码重新哈希

Laravel默认的密码哈希算法是bcrypt。 bcrypt 哈希的“工作因子”可以通过应用程序的`config/hashing.php`配置文件或`BCRYPT_ROUNDS`环境变量进行调整。

通常，随着 CPU/GPU 处理能力的增加，bcrypt 工作因子应该随着时间的推移而增加。如果您增加应用程序的 bcrypt 工作系数，当用户通过Laravel的入门套件对您的应用程序进行身份验证或当您[手动验证用户身份](#authenticating-users)通过`attempt`方法进行身份验证时，Laravel将优雅地自动重新哈希用户密码。

通常，自动密码重新哈希不会破坏您的应用程序；但是，您可以通过发布`hashing`配置文件来禁用此行为：

```shell
php artisan config:publish hashing
```

配置文件发布后，您可以将`rehash_on_login`配置值设置为`false`：

```php
'rehash_on_login' => false,
```

<a name="events"></a>
## 事件

Laravel在认证过程中调度多种[事件](/docs/{{version}}/events)。您可以[定义监听者](/docs/{{version}}/events)参加以下任何事件：

<div class="overflow-auto">

| 事件名称                                     |
| ---------------------------------------------- |
| `Illuminate\Auth\Events\Registered`            |
| `Illuminate\Auth\Events\Attempting`            |
| `Illuminate\Auth\Events\Authenticated`         |
| `Illuminate\Auth\Events\Login`                 |
| `Illuminate\Auth\Events\Failed`                |
| `Illuminate\Auth\Events\Validated`             |
| `Illuminate\Auth\Events\Verified`              |
| `Illuminate\Auth\Events\Logout`                |
| `Illuminate\Auth\Events\CurrentDeviceLogout`   |
| `Illuminate\Auth\Events\OtherDeviceLogout`     |
| `Illuminate\Auth\Events\Lockout`               |
| `Illuminate\Auth\Events\PasswordReset`         |
| `Illuminate\Auth\Events\PasswordResetLinkSent` |

</div>
