# Fortify

- [简介](#introduction)
    - [什么是强化？](#what-is-fortify)
    - [我什么时候应该使用 Fortify？](#when-should-i-use-fortify)
- [安装](#installation)
    - [强化功能](#fortify-features)
    - [禁用视图](#disabling-views)
- [身份认证](#authentication)
    - [自定义用户身份验证](#customizing-user-authentication)
    - [自定义身份验证管道](#customizing-the-authentication-pipeline)
    - [自定义重定向](#customizing-authentication-redirects)
- [双因素身份验证](#two-factor-authentication)
    - [启用双因素身份验证](#enabling-two-factor-authentication)
    - [使用双因素身份验证进行身份验证](#authenticating-with-two-factor-authentication)
    - [禁用双因素身份验证](#disabling-two-factor-authentication)
- [万能钥匙](#passkeys)
    - [启用密钥](#enabling-passkeys)
    - [JavaScript 客户端](#passkeys-javascript-client)
    - [使用密钥进行身份验证](#authenticating-with-passkeys)
    - [使用密钥确认密码](#confirming-password-with-passkeys)
    - [注册密钥](#registering-passkeys)
    - [删除万能钥匙](#deleting-passkeys)
- [注册](#registration)
    - [定制注册](#customizing-registration)
- [密码重置](#password-reset)
    - [请求密码重置链接](#requesting-a-password-reset-link)
    - [重置密码](#resetting-the-password)
    - [自定义密码重置](#customizing-password-resets)
- [邮箱验证](#email-verification)
    - [保护路由](#protecting-routes)
- [密码确认](#password-confirmation)

<a name="introduction"></a>
## 简介

[Laravel 强化](https://github.com/laravel/fortify)是Laravel的前端不可知身份验证后端实现。 Fortify 注册了实现Laravel所有身份验证功能所需的路由和控制器，包括登录、注册、密码重置、电子邮件验证等。安装Fortify后，可以运行`route:list` Artisan命令查看Fortify已经注册的路由。

由于 Fortify 不提供自己的用户界面，因此它需要与您自己的用户界面配对，该用户界面向其注册的路由发出请求。我们将在本文档的其余部分中详细讨论如何向这些路由发出请求。

> [!NOTE]
> 请记住，Fortify 是一个旨在让您抢先实现Laravel身份验证功能的软件包。 **您不需要使用它。** 您始终可以按照[认证](/docs/{{version}}/authentication)、[密码重置](/docs/{{version}}/passwords)和[电子邮件验证](/docs/{{version}}/verification)文档中提供的文档手动与Laravel的身份验证服务进行交互。

<a name="what-is-fortify"></a>
### 什么是强化？

如前所述，LaravelFortify 是Laravel的前端不可知身份验证后端实现。 Fortify 注册了实现Laravel所有身份验证功能所需的路由和控制器，包括登录、注册、密码重置、电子邮件验证等。

**您无需使用 Fortify 即可使用Laravel的身份验证功能。** 您始终可以按照[认证](/docs/{{version}}/authentication)、[密码重置](/docs/{{version}}/passwords)和[电子邮件验证](/docs/{{version}}/verification)文档中提供的文档手动与Laravel的身份验证服务进行交互。

如果您是Laravel的新手，您不妨探索一下[我们的应用程序入门套件](/docs/{{version}}/starter-kits)。 Laravel的应用程序入门套件在内部使用 Fortify 为您的应用程序提供身份验证脚手架，其中包括使用[Tailwind CSS](https://tailwindcss.com)构建的用户界面。这可以让您学习并熟悉Laravel的身份验证功能。

LaravelFortify 本质上采用了我们的应用程序入门套件的路由和控制器，并将它们作为不包含用户界面的软件包提供。这使您仍然可以快速构建应用程序身份验证层的后端实现，而无需绑定到任何特定的前端意见。

<a name="when-should-i-use-fortify"></a>
### 我什么时候应该使用 Fortify？

您可能想知道什么时候适合使用LaravelFortify。首先，如果您使用的是Laravel和[应用入门套件](/docs/{{version}}/starter-kits)之一，则不需要安装LaravelFortify，因为Laravel的所有应用程序入门套件都使用 Fortify，并且已经提供了完整的身份验证实现。

如果您没有使用应用程序入门套件并且您的应用程序需要身份验证功能，您有两种选择：手动实现应用程序的身份验证功能或使用LaravelFortify 提供这些功能的后端实现。

如果您选择安装 Fortify，您的用户界面将向本文档中详细介绍的 Fortify 身份验证路由发出请求，以便对用户进行身份验证和注册。

如果您选择手动与Laravel的身份验证服务交互而不是使用 Fortify，您可以按照[认证](/docs/{{version}}/authentication)、[密码重置](/docs/{{version}}/passwords)和[电子邮件验证](/docs/{{version}}/verification)文档中提供的文档进行操作。

<a name="laravel-fortify-and-laravel-sanctum"></a>
#### Laravel强化Laravel Sanctum

一些开发者对[Laravel Sanctum](/docs/{{version}}/sanctum)和LaravelFortify 之间的区别感到困惑。因为这两个包解决了两个不同但相关的问题，所以LaravelFortify 和Laravel Sanctum不是相互排斥或竞争的包。

Laravel Sanctum仅涉及管理 API 令牌并使用会话 cookie 或令牌对现有用户进行身份验证。 Sanctum不提供任何处理用户注册、密码重置等的路由。

如果您尝试为提供API或作为单页应用程序后端的应用程序手动构建身份验证层，您完全有可能同时使用LaravelFortify（用于用户注册、密码重置等）和Laravel Sanctum（API令牌管理、会话身份验证）。

<a name="installation"></a>
## 安装

首先，使用Composer包管理器安装 Fortify：

```shell
composer require laravel/fortify
```

接下来，使用`fortify:install` Artisan命令发布Fortify的资源：

```shell
php artisan fortify:install
```

该命令会将 Fortify 的操作发布到您的`app/Actions`目录，如果该目录不存在，则会创建该目录。此外，`FortifyServiceProvider`、配置文件和所有必要的数据库迁移都将被发布。

接下来，您应该迁移数据库：

```shell
php artisan migrate
```

<a name="fortify-features"></a>
### 强化功能

`fortify`配置文件包含`features`配置数组。该数组定义 Fortify 默认公开哪些后端路由/功能。我们建议您仅启用以下功能，这是大多数Laravel应用程序提供的基本身份验证功能：

```php
'features' => [
    Features::registration(),
    Features::resetPasswords(),
    Features::emailVerification(),
],
```

<a name="disabling-views"></a>
### 禁用视图

默认情况下，Fortify 定义旨在返回视图的路由，例如登录屏幕或注册屏幕。但是，如果您正在构建 JavaScript 驱动的单页应用程序，则可能不需要这些路由。因此，您可以通过将应用程序的`config/fortify.php`配置文件中的`views`配置值设置为`false`来完全禁用这些路由：

```php
'views' => false,
```

<a name="disabling-views-and-password-reset"></a>
#### 禁用视图和密码重置

如果您选择禁用 Fortify 的视图并且将为您的应用程序实现密码重置功能，您仍然应该定义一个名为`password.reset`的路由，负责显示您的应用程序的“重置密码”视图。这是必要的，因为Laravel的`Illuminate\Auth\Notifications\ResetPassword`通知将通过`password.reset`命名路由生成密码重置 URL。

<a name="authentication"></a>
## 身份认证

首先，我们需要指示 Fortify 如何返回“登录”视图。请记住，Fortify 是一个无头身份验证库。如果您想要前端实现已经为您完成的Laravel的身份验证功能，您应该使用[应用入门套件](/docs/{{version}}/starter-kits)。

所有身份验证视图的呈现逻辑都可以使用通过`Laravel\Fortify\Fortify`类提供的适当方法来定制。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法。 Fortify 将负责定义返回此视图的`/login`路由：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::loginView(function () {
        return view('auth.login');
    });

    // ...
}
```

您的登录模板应包含一个向`/login`发出 POST 请求的表单。 `/login`端点需要字符串`email`/`username`和`password`。电子邮件/用户名字段的名称应与`config/fortify.php`配置文件中的`username`值匹配。另外，可以提供布尔值`remember`字段来指示用户想要使用Laravel提供的“记住我”功能。

如果登录尝试成功，Fortify 会将您重定向到通过应用程序的`fortify`配置文件中的`home`配置选项配置的 URI。如果登录请求是 XHR 请求，将返回 200 HTTP 响应。

如果请求不成功，用户将被重定向回登录屏幕，并且验证错误将通过共享的`$errors` [Blade模板变量](/docs/{{version}}/validation#quick-displaying-the-validation-errors)提供给您。或者，对于 XHR 请求，验证错误将随 422 HTTP 响应一起返回。

<a name="customizing-user-authentication"></a>
### 自定义用户身份验证

Fortify 将根据提供的凭据和为您的应用程序配置的身份验证防护自动检索和验证用户。但是，您有时可能希望对登录凭据的身份验证方式和用户的检索方式进行完全自定义。值得庆幸的是，Fortify 可以让您使用`Fortify::authenticateUsing`方法轻松完成此任务。

该方法接受一个接收传入 HTTP 请求的闭包。该闭包负责验证附加到请求的登录凭据并返回关联的用户实例。如果凭证无效或找不到用户，关闭时应返回`null`或`false`。通常，这个方法应该从`FortifyServiceProvider`的`boot`方法中调用：

```php
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::authenticateUsing(function (Request $request) {
        $user = User::where('email', $request->email)->first();

        if ($user &&
            Hash::check($request->password, $user->password)) {
            return $user;
        }
    });

    // ...
}
```

<a name="authentication-guard"></a>
#### 认证卫士

您可以在应用程序的`fortify`配置文件中自定义 Fortify 使用的身份验证防护。但是，您应该确保配置的守卫是`Illuminate\Contracts\Auth\StatefulGuard`的实现。如果您尝试使用LaravelFortify 来验证 SPA，则应将Laravel的默认`web`防护与[Laravel Sanctum](https://laravel.com/docs/sanctum)结合使用。

<a name="customizing-the-authentication-pipeline"></a>
### 自定义身份验证管道

LaravelFortify 通过可调用类的管道对登录请求进行身份验证。如果您愿意，您可以定义一个自定义的类管道，登录请求应通过该类进行管道传输。每个类都应该有一个`__invoke`方法，用于接收传入的`Illuminate\Http\Request`实例，并且与[中间件](/docs/{{version}}/middleware)一样，还有一个`$next`变量，该变量被调用以将请求传递给管道中的下一个类。

要定义您的自定义管道，您可以使用`Fortify::authenticateThrough`方法。此方法接受一个闭包，该闭包应返回类数组以通过管道传输登录请求。通常，应该从`App\Providers\FortifyServiceProvider`类的`boot`方法调用此方法。

下面的示例包含默认管道定义，您可以在进行自己的修改时将其用作起点：

```php
use Laravel\Fortify\Actions\AttemptToAuthenticate;
use Laravel\Fortify\Actions\CanonicalizeUsername;
use Laravel\Fortify\Actions\EnsureLoginIsNotThrottled;
use Laravel\Fortify\Actions\PrepareAuthenticatedSession;
use Laravel\Fortify\Actions\RedirectIfTwoFactorAuthenticatable;
use Laravel\Fortify\Features;
use Laravel\Fortify\Fortify;
use Illuminate\Http\Request;

Fortify::authenticateThrough(function (Request $request) {
    return array_filter([
            config('fortify.limiters.login') ? null : EnsureLoginIsNotThrottled::class,
            config('fortify.lowercase_usernames') ? CanonicalizeUsername::class : null,
            Features::enabled(Features::twoFactorAuthentication()) ? RedirectIfTwoFactorAuthenticatable::class : null,
            AttemptToAuthenticate::class,
            PrepareAuthenticatedSession::class,
    ]);
});
```

#### 身份验证限制

默认情况下，Fortify 将使用`EnsureLoginIsNotThrottled`中间件限制身份验证尝试。该中间件会限制用户名和 IP 地址组合特有的尝试。

某些应用程序可能需要不同的方法来限制身份验证尝试，例如仅通过 IP 地址进行限制。因此，Fortify 允许您通过`fortify.limiters.login`配置选项来指定您自己的[速率限制器](/docs/{{version}}/routing#rate-limiting)。

配置自定义登录速率限制器后，Fortify 会自动将相应的`throttle`中间件应用到其登录路由中，因此您无需手动附加此中间件。

此配置选项在您的应用程序的`config/fortify.php`配置文件中可用。

> [!NOTE]
> 结合使用限制、[双因素身份验证](/docs/{{version}}/fortify#two-factor-authentication)和外部 Web 应用程序防火墙 (WAF) 将为您的合法应用程序用户提供最强大的防御。

<a name="customizing-authentication-redirects"></a>
### 自定义重定向

如果登录尝试成功，Fortify 会将您重定向到通过应用程序的`fortify`配置文件中的`home`配置选项配置的 URI。如果登录请求是 XHR 请求，将返回 200 HTTP 响应。用户注销应用程序后，用户将被重定向到`/`URI。

如果您需要对此行为进行高级定制，您可以将`LoginResponse`和`LogoutResponse`契约的实现绑定到Laravel [服务容器](/docs/{{version}}/container)中。通常，这应该在应用程序的`App\Providers\FortifyServiceProvider`类的`register`方法中完成：

```php
use Laravel\Fortify\Contracts\LogoutResponse;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->app->instance(LogoutResponse::class, new class implements LogoutResponse {
        public function toResponse($request)
        {
            return redirect('/');
        }
    });
}
```

<a name="two-factor-authentication"></a>
## 双因素身份验证

当启用 Fortify 的双因素身份验证功能时，用户需要在身份验证过程中输入六位数字令牌。此令牌是使用基于时间的一次性密码 (TOTP) 生成的，可以从任何 TOTP 兼容的移动身份验证应用程序（例如 Google Authenticator）检索该密码。

在开始之前，您应该首先确保您的应用程序的`App\Models\User`模型使用`Laravel\Fortify\TwoFactorAuthenticatable`trait：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Laravel\Fortify\TwoFactorAuthenticatable;

class User extends Authenticatable
{
    use Notifiable, TwoFactorAuthenticatable;
}
```

接下来，您应该在应用程序中构建一个屏幕，用户可以在其中管理其双因素身份验证设置。此屏幕应允许用户启用和禁用双因素身份验证，以及重新生成其双因素身份验证恢复代码。

> 默认情况下，`fortify`配置文件的`features`数组指示Fortify的二因素身份验证设置在修改之前需要密码确认。因此，您的应用程序应该在继续之前实现 Fortify 的[密码确认](#password-confirmation)功能。

<a name="enabling-two-factor-authentication"></a>
### 启用双因素身份验证

要开始启用双因素身份验证，您的应用程序应向 Fortify 定义的`/user/two-factor-authentication`端点发出 POST 请求。如果请求成功，用户将被重定向回之前的URL，并且`status`会话变量将被设置为`two-factor-authentication-enabled`。您可以在模板中检测此`status`会话变量以显示相应的成功消息。如果请求是XHR请求，`200`将返回HTTP响应。

选择启用二因素身份验证后，用户仍必须通过提供有效的二因素身份验证代码来“确认”其二因素身份验证配置。因此，您的“成功”消息应该指示用户仍然需要两步身份验证确认：

```html
@if (session('status') == 'two-factor-authentication-enabled')
    <div class="mb-4 font-medium text-sm">
        Please finish configuring two-factor authentication below.
    </div>
@endif
```

接下来，您应该显示双因素身份验证二维码，供用户扫描到其身份验证器应用程序。如果您使用Blade来渲染应用程序的前端，您可以使用用户实例上可用的`twoFactorQrCodeSvg`方法检索QR码SVG：

```php
$request->user()->twoFactorQrCodeSvg();
```

如果您正在构建 JavaScript 驱动的前端，您可以向`/user/two-factor-qr-code`端点发出 XHR GET 请求来检索用户的双因素身份验证二维码。该端点将返回一个包含`svg`键的 JSON 对象。

<a name="confirming-two-factor-authentication"></a>
#### 确认双因素身份验证

除了显示用户的双因素身份验证二维码之外，您还应该提供一个文本输入，用户可以在其中提供有效的身份验证代码来“确认”其双因素身份验证配置。该代码应通过对 Fortify 定义的`/user/confirmed-two-factor-authentication`端点的 POST 请求提供给Laravel应用程序。

如果请求成功，用户将被重定向回之前的URL，并且`status`会话变量将被设置为`two-factor-authentication-confirmed`：

```html
@if (session('status') == 'two-factor-authentication-confirmed')
    <div class="mb-4 font-medium text-sm">
        Two-factor authentication confirmed and enabled successfully.
    </div>
@endif
```

如果通过XHR请求向二元认证确认端点发出请求，将返回`200`HTTP响应。

<a name="displaying-the-recovery-codes"></a>
#### 显示恢复代码

您还应该显示用户的两因素恢复代码。这些恢复代码允许用户在无法访问其移动设备时进行身份验证。如果您使用Blade来渲染应用程序的前端，您可以通过经过身份验证的用户实例访问恢复代码：

```php
(array) $request->user()->recoveryCodes();
```

如果您正在构建 JavaScript 驱动的前端，您可以向`/user/two-factor-recovery-codes`端点发出 XHR GET 请求。该端点将返回一个包含用户恢复代码的 JSON 数组。

要重新生成用户的恢复代码，您的应用程序应向`/user/two-factor-recovery-codes`端点发出 POST 请求。

<a name="authenticating-with-two-factor-authentication"></a>
### 使用双因素身份验证进行身份验证

在身份验证过程中，Fortify 会自动将用户重定向到应用程序的两因素身份验证质询屏幕。但是，如果您的应用程序发出 XHR 登录请求，则身份验证尝试成功后返回的 JSON 响应将包含具有`two_factor`布尔属性的 JSON 对象。您应该检查此值以了解是否应该重定向到应用程序的两因素身份验证质询屏幕。

要开始实现二因素身份验证功能，我们需要指示 Fortify 如何返回二因素身份验证质询视图。 Fortify 的所有身份验证视图渲染逻辑都可以使用通过`Laravel\Fortify\Fortify`类提供的适当方法进行自定义。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::twoFactorChallengeView(function () {
        return view('auth.two-factor-challenge');
    });

    // ...
}
```

Fortify 将负责定义返回此视图的`/two-factor-challenge`路由。您的`two-factor-challenge`模板应包含一个向`/two-factor-challenge`端点发出 POST 请求的表单。 `/two-factor-challenge`操作需要包含有效 TOTP 令牌的`code`字段或包含用户恢复代码之一的`recovery_code`字段。

如果登录尝试成功，Fortify 会将用户重定向到通过应用程序的`fortify`配置文件中的`home`配置选项配置的 URI。如果登录请求是 XHR 请求，将返回 204 HTTP 响应。

如果请求不成功，用户将被重定向回两因素质询屏幕，并且验证错误将通过共享的`$errors` [Blade模板变量](/docs/{{version}}/validation#quick-displaying-the-validation-errors)提供给您。或者，对于 XHR 请求，验证错误将通过 422 HTTP 响应返回。

<a name="disabling-two-factor-authentication"></a>
### 禁用双因素身份验证

要禁用双因素身份验证，您的应用程序应向`/user/two-factor-authentication`端点发出 DELETE 请求。请记住，Fortify 的双因素身份验证端点在被调用之前需要[密码确认](#password-confirmation)。

<a name="passkeys"></a>
## 万能钥匙

Fortify 支持使用 WebAuthn 的密钥身份验证。密钥允许用户使用 Face ID、Touch ID、Windows Hello 或硬件安全密钥等平台身份验证器进行身份验证，无需密码。

<a name="enabling-passkeys"></a>
### 启用密钥

首先，请确保在应用程序的`fortify`配置文件中启用`passkeys`功能：

```php
use Laravel\Fortify\Features;

'features' => [
    // ...
    Features::passkeys([
        'confirmPassword' => true,
    ]),
],
```

`confirmPassword`选项决定在注册或删除密钥之前，Fortify 是否需要[密码确认](#password-confirmation)。

接下来，确保您的应用程序的`App\Models\User`模型实现`Laravel\Fortify\Contracts\PasskeyUser`并使用`Laravel\Fortify\PasskeyAuthenticatable`trait：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Laravel\Fortify\Contracts\PasskeyUser;
use Laravel\Fortify\PasskeyAuthenticatable;

class User extends Authenticatable implements PasskeyUser
{
    use Notifiable, PasskeyAuthenticatable;
}
```

Fortify 的密钥配置选项可以使用应用程序的`config/fortify.php`文件中的`passkeys`配置数组进行自定义：

```php
'passkeys' => [
    'relying_party_id' => parse_url(config('app.url'), PHP_URL_HOST),
    'allowed_origins' => [config('app.url')],
    'user_handle_secret' => config('app.key'),
    'timeout' => 60000,
],
```

> [!NOTE]
> Fortify 包装了`laravel/passkeys` Composer包并为您进行配置。如果您使用 Fortify 的密钥功能，则应使用应用程序的`config/fortify.php`文件配置密钥。您不需要发布`laravel/passkeys`配置文件，其中定义的任何值都将被 Fortify 覆盖。

`relying_party_id`应该与您的应用程序的域匹配。 `allowed_origins`数组列出了可以完成密钥注册和认证的浏览器源。 `user_handle_secret`用于派生不透明的用户标识符，确保在密钥注册中识别同一用户。 `timeout`选项控制密钥注册和身份验证操作可以保持活动状态的时间。

Fortify 在其密钥登录、确认和注册路由中应用了专用的密钥速率限制器。如果需要，您可以使用`fortify.limiters.passkeys`配置选项和相应的`RateLimiter::for(...)`定义进行自定义。

<a name="passkeys-javascript-client"></a>
### JavaScript 客户端

如果您正在构建自定义前端，包括带有浏览器端脚本的Blade应用程序，您可以使用官方的[`@laravel/passkeys`](https://www.npmjs.com/package/@laravel/passkeys)包。该包处理浏览器 WebAuthn 仪式并将请求发送到 Fortify 的密钥端点。

通过 npm 安装包：

```shell
npm install @laravel/passkeys
```

然后，您可以从前端启动密钥注册和验证：

```js
import { Passkeys } from "@laravel/passkeys";

await Passkeys.register({ name: "MacBook Pro" });
await Passkeys.verify();
```

如果您的应用程序使用自定义密钥端点 URI，您可以在每次调用的基础上覆盖路由：

```js
await Passkeys.verify({
    routes: {
        options: "/passkeys/confirm/options",
        submit: "/passkeys/confirm",
    },
});

await Passkeys.register({
    name: "MacBook Pro",
    routes: {
        options: "/user/passkeys/options",
        submit: "/user/passkeys",
    },
});
```

该包还通过`@laravel/passkeys/react`、`@laravel/passkeys/vue`和`@laravel/passkeys/svelte`提供了 React、Vue 和 Svelte 助手。

<a name="authenticating-with-passkeys"></a>
### 使用密钥进行身份验证

要使用密钥对用户进行身份验证，您的应用程序应首先向`/passkeys/login/options`端点发出 GET 请求。该端点返回您的前端应传递给`navigator.credentials.get(...)`的WebAuthn质询选项。

浏览器返回凭证后，您的应用程序应使用凭证负载向`/passkeys/login`发出 POST 请求。您还可以包含一个布尔值`remember`字段。

如果请求成功，Fortify 会将用户登录到配置的防护中并返回：

<div class="content-list" markdown="1">

- 标准请求的重定向响应到您的预期目的地。
- 包含 JSON 有效负载的`200`HTTP 响应，以及用于 XHR 请求的`redirect`键。

</div>

<a name="confirming-password-with-passkeys"></a>
### 使用密钥确认密码

对于经过身份验证的会话，Fortify 提供了满足当前会话Laravel的密码确认要求的密钥确认端点。

要确认密钥，您的应用程序应首先向`/passkeys/confirm/options`发出 GET 请求。该端点返回您的前端应传递给`navigator.credentials.get(...)`的WebAuthn质询选项。

浏览器返回凭证后，您的应用程序应使用凭证负载向`/passkeys/confirm`发出 POST 请求。

如果请求成功，Fortify 将当前会话标记为密码已确认并返回：

<div class="content-list" markdown="1">

- 标准请求的重定向响应到您的预期目的地。
- 包含 JSON 有效负载的`200`HTTP 响应，以及用于 XHR 请求的`redirect`键。

</div>

<a name="registering-passkeys"></a>
### 注册密钥

要为经过身份验证的用户注册密钥，您的应用程序应首先向`/user/passkeys/options`发出 GET 请求。该端点返回前端应传递给`navigator.credentials.create(...)`的 WebAuthn 创建选项。

浏览器返回凭证后，您的应用程序应向`/user/passkeys`发出 POST 请求，其中包含`name`字段和`credential`字段，其中包含`navigator.credentials.create(...)`返回的序列化[`PublicKeyCredential`](https://developer.mozilla.org/en-US/docs/Web/API/PublicKeyCredential)对象。

如果请求成功，Fortify 将返回：

<div class="content-list" markdown="1">

- 对于标准请求，会话中状态为`passkey-registered`的重定向回响应。
- `200`HTTP 响应，其 JSON 负载包含`status`密钥，以及新注册的密钥的`id`和`name`。

</div>

<a name="deleting-passkeys"></a>
### 删除万能钥匙

要删除密钥，您的应用程序应向`/user/passkeys/{passkey}`发出删除请求。

如果请求成功，Fortify 将返回：

<div class="content-list" markdown="1">

- 对于标准请求，会话中状态为`passkey-deleted`的重定向回响应。
- 带有 JSON 有效负载的`200`HTTP 响应，其中包含用于 XHR 请求的`status`键。

</div>

<a name="registration"></a>
## 注册

要开始实现应用程序的注册功能，我们需要指示 Fortify 如何返回“注册”视图。请记住，Fortify 是一个无头身份验证库。如果您想要前端实现已经为您完成的Laravel的身份验证功能，您应该使用[应用入门套件](/docs/{{version}}/starter-kits)。

Fortify 的所有视图渲染逻辑都可以使用`Laravel\Fortify\Fortify`类提供的适当方法进行定制。通常，您应该从`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::registerView(function () {
        return view('auth.register');
    });

    // ...
}
```

Fortify 将负责定义返回此视图的`/register`路由。您的`register`模板应包含一个表单，该表单向 Fortify 定义的`/register`端点发出 POST 请求。

`/register`端点需要字符串`name`、字符串电子邮件地址/用户名、`password`和`password_confirmation`字段。电子邮件/用户名字段的名称应与应用程序的`fortify`配置文件中定义的`username`配置值匹配。

如果注册尝试成功，Fortify 会将用户重定向到通过应用程序的`fortify`配置文件中的`home`配置选项配置的 URI。如果请求是 XHR 请求，将返回 201 HTTP 响应。

如果请求不成功，用户将被重定向回注册屏幕，并且验证错误将通过共享`$errors` [Blade模板变量](/docs/{{version}}/validation#quick-displaying-the-validation-errors)提供给您。或者，对于 XHR 请求，验证错误将通过 422 HTTP 响应返回。

<a name="customizing-registration"></a>
### 定制注册

用户验证和创建过程可以通过修改安装LaravelFortify时生成的`App\Actions\Fortify\CreateNewUser`操作来自定义。

<a name="password-reset"></a>
## 密码重置

<a name="requesting-a-password-reset-link"></a>
### 请求密码重置链接

要开始实现应用程序的密码重置功能，我们需要指示 Fortify 如何返回“忘记密码”视图。请记住，Fortify 是一个无头身份验证库。如果您想要前端实现已经为您完成的Laravel的身份验证功能，您应该使用[应用入门套件](/docs/{{version}}/starter-kits)。

Fortify 的所有视图渲染逻辑都可以使用`Laravel\Fortify\Fortify`类提供的适当方法进行定制。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::requestPasswordResetLinkView(function () {
        return view('auth.forgot-password');
    });

    // ...
}
```

Fortify 将负责定义返回此视图的`/forgot-password`端点。您的`forgot-password`模板应包含一个向`/forgot-password`端点发出 POST 请求的表单。

`/forgot-password`端点需要一个字符串`email`字段。该字段/数据库列的名称应与应用程序的`fortify`配置文件中的`email`配置值匹配。

<a name="handling-the-password-reset-link-request-response"></a>
#### 处理密码重置链接请求响应

如果密码重置链接请求成功，Fortify 会将用户重定向回`/forgot-password`端点，并向用户发送一封电子邮件，其中包含可用于重置密码的安全链接。如果请求是 XHR 请求，将返回 200 HTTP 响应。

请求成功后重定向回`/forgot-password`端点后，`status`会话变量可用于显示密码重置链接请求尝试的状态。

`$status`会话变量的值将与应用程序的`passwords` [语言文件](/docs/{{version}}/localization)中定义的翻译字符串之一匹配。如果你想自定义这个值，并且还没有发布Laravel的语言文件，可以通过`lang:publish` Artisan命令来实现：

```html
@if (session('status'))
    <div class="mb-4 font-medium text-sm text-green-600">
        {{ session('status') }}
    </div>
@endif
```

如果请求不成功，用户将被重定向回请求密码重置链接屏幕，并且验证错误将通过共享的`$errors` [Blade模板变量](/docs/{{version}}/validation#quick-displaying-the-validation-errors)提供给您。或者，对于 XHR 请求，验证错误将通过 422 HTTP 响应返回。

<a name="resetting-the-password"></a>
### 重置密码

为了完成应用程序的密码重置功能的实现，我们需要指示 Fortify 如何返回“重置密码”视图。

Fortify 的所有视图渲染逻辑都可以使用`Laravel\Fortify\Fortify`类提供的适当方法进行定制。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;
use Illuminate\Http\Request;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::resetPasswordView(function (Request $request) {
        return view('auth.reset-password', ['request' => $request]);
    });

    // ...
}
```

Fortify 将负责定义显示此视图的路由。您的`reset-password`模板应包含一个向`/reset-password`发出 POST 请求的表单。

`/reset-password`端点需要一个字符串`email`字段、一个`password`字段、一个`password_confirmation`字段和一个名为`token`的隐藏字段，其中包含`request()->route('token')`的值。 “电子邮件”字段/数据库列的名称应与应用程序的`fortify`配置文件中定义的`email`配置值匹配。

<a name="handling-the-password-reset-response"></a>
#### 处理密码重置响应

如果密码重置请求成功，Fortify 将重定向回`/login`路由，以便用户可以使用新密码登录。此外，还会设置一个`status`会话变量，以便您可以在登录屏幕上显示重置成功的状态：

```blade
@if (session('status'))
    <div class="mb-4 font-medium text-sm text-green-600">
        {{ session('status') }}
    </div>
@endif
```

如果请求是 XHR 请求，将返回 200 HTTP 响应。

如果请求不成功，用户将被重定向回重置密码屏幕，并且验证错误将通过共享`$errors` [Blade模板变量](/docs/{{version}}/validation#quick-displaying-the-validation-errors)提供给您。或者，对于 XHR 请求，验证错误将通过 422 HTTP 响应返回。

<a name="customizing-password-resets"></a>
### 自定义密码重置

可以通过修改安装LaravelFortify时生成的`App\Actions\Fortify\ResetUserPassword`操作来自定义密码重置过程。

<a name="email-verification"></a>
## 邮箱验证

注册后，您可能希望用户在继续访问您的应用程序之前验证他们的电子邮件地址。首先，请确保在`fortify`配置文件的`features`数组中启用`emailVerification`功能。接下来，您应该确保您的`App\Models\User`类实现`Illuminate\Contracts\Auth\MustVerifyEmail`接口。

完成这两个设置步骤后，新注册用户将收到一封电子邮件，提示他们验证其电子邮件地址所有权。但是，我们需要告知 Fortify 如何显示电子邮件验证屏幕，通知用户需要单击电子邮件中的验证链接。

Fortify 的所有视图渲染逻辑都可以使用`Laravel\Fortify\Fortify`类提供的适当方法进行定制。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::verifyEmailView(function () {
        return view('auth.verify-email');
    });

    // ...
}
```

当用户通过Laravel的内置`verified`中间件重定向到`/email/verify`端点时，Fortify 将负责定义显示此视图的路由。

您的`verify-email`模板应包含一条信息消息，指示用户单击发送到其电子邮件地址的电子邮件验证链接。

<a name="resending-email-verification-links"></a>
#### 重新发送电子邮件验证链接

如果您愿意，您可以在应用程序的`verify-email`模板中添加一个按钮，以触发对`/email/verification-notification`端点的 POST 请求。当该端点收到请求时，新的验证电子邮件链接将通过电子邮件发送给用户，以便用户在前一个验证链接被意外删除或丢失时获得新的验证链接。

如果重新发送验证链接电子邮件的请求成功，Fortify 将使用`status`会话变量将用户重定向回`/email/verify`端点，允许您向用户显示一条信息性消息，通知他们操作已成功。如果请求是 XHR 请求，将返回 202 HTTP 响应：

```blade
@if (session('status') == 'verification-link-sent')
    <div class="mb-4 font-medium text-sm text-green-600">
        A new email verification link has been emailed to you!
    </div>
@endif
```

<a name="protecting-routes"></a>
### 保护路由

要指定一个或一组路由要求用户验证其电子邮件地址，您应该将Laravel的内置`verified`中间件附加到该路由。 `verified`中间件别名由Laravel自动注册，并作为`Illuminate\Auth\Middleware\EnsureEmailIsVerified`中间件的别名：

```php
Route::get('/dashboard', function () {
    // ...
})->middleware(['verified']);
```

<a name="password-confirmation"></a>
## 密码确认

在构建应用程序时，您有时可能会执行一些需要用户在执行操作之前确认其密码的操作。通常，这些路由受到Laravel内置的`password.confirm`中间件的保护。

要开始实现密码确认功能，我们需要指示 Fortify 如何返回应用程序的“密码确认”视图。请记住，Fortify 是一个无头身份验证库。如果您想要前端实现已经为您完成的Laravel的身份验证功能，您应该使用[应用入门套件](/docs/{{version}}/starter-kits)。

Fortify 的所有视图渲染逻辑都可以使用`Laravel\Fortify\Fortify`类提供的适当方法进行定制。通常，您应该从应用程序的`App\Providers\FortifyServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Fortify\Fortify;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Fortify::confirmPasswordView(function () {
        return view('auth.confirm-password');
    });

    // ...
}
```

Fortify 将负责定义返回此视图的`/user/confirm-password`端点。您的`confirm-password`模板应包含一个向`/user/confirm-password`端点发出 POST 请求的表单。 `/user/confirm-password`端点需要一个包含用户当前密码的`password`字段。

如果密码与用户的当前密码匹配，Fortify 会将用户重定向到他们尝试访问的路由。如果请求是 XHR 请求，将返回 201 HTTP 响应。

如果请求不成功，用户将被重定向回确认密码屏幕，并且验证错误将通过共享的`$errors` Blade模板变量提供给您。或者，对于 XHR 请求，验证错误将通过 422 HTTP 响应返回。
