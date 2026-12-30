# Sanctum

- [简介](#introduction)
    - [它是如何运作的](#how-it-works)
- [安装](#installation)
- [配置](#configuration)
    - [覆盖默认模型](#overriding-default-models)
- [API令牌认证](#api-token-authentication)
    - [发行 API 令牌](#issuing-api-tokens)
    - [代币能力](#token-abilities)
    - [保护路由](#protecting-routes)
    - [撤销令牌](#revoking-tokens)
    - [令牌过期](#token-expiration)
- [SPA认证](#spa-authentication)
    - [配置](#spa-configuration)
    - [正在验证](#spa-authenticating)
    - [保护路由](#protecting-spa-routes)
    - [授权私人广播频道](#authorizing-private-broadcast-channels)
- [移动应用程序身份验证](#mobile-application-authentication)
    - [发行 API 令牌](#issuing-mobile-api-tokens)
    - [保护路由](#protecting-mobile-api-routes)
    - [撤销令牌](#revoking-mobile-api-tokens)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[Laravel Sanctum](https://github.com/laravel/sanctum)为 SPA（单页应用程序）、移动应用程序和简单的基于令牌的 API 提供轻量级身份验证系统。 Sanctum允许您的应用程序的每个用户为其帐户生成多个API令牌。这些令牌可以被授予指定允许令牌执行哪些操作的能力/范围。

<a name="how-it-works"></a>
### 它是如何运作的

Laravel Sanctum的存在是为了解决两个独立的问题。在深入研究该库之前，让我们逐一讨论。

<a name="how-it-works-api-tokens"></a>
#### API令牌

首先，Sanctum是一个简单的包，您可以使用它向您的用户颁发 API 令牌，而无需复杂的 OAuth。此功能的灵感来自 GitHub 和其他颁发“个人访问令牌”的应用程序。例如，假设您的应用程序的“帐户设置”有一个屏幕，用户可以在其中为其帐户生成 API 令牌。您可以使用Sanctum来生成和管理这些代币。这些令牌通常具有很长的过期时间（年），但用户可以随时手动撤销。

Laravel Sanctum通过将用户 API 令牌存储在单个数据库表中并通过应包含有效 API 令牌的`Authorization`标头验证传入的 HTTP 请求来提供此功能。

<a name="how-it-works-spa-authentication"></a>
#### SPA认证

其次，Sanctum的存在是为了提供一种简单的方法来验证需要与Laravel支持的 API 进行通信的单页应用程序 (SPA)。这些 SPA 可能与您的Laravel应用程序存在于同一存储库中，也可能是完全独立的存储库，例如使用 Next.js 或 Nuxt 创建的 SPA。

对于此功能，Sanctum不使用任何类型的令牌。相反，Sanctum使用Laravel内置的基于 cookie 的会话身份验证服务。通常，Sanctum利用Laravel的`web`认证防护来完成此操作。这提供了CSRF保护、会话身份验证以及防止通过 XSS 泄露身份验证凭据的好处。

Sanctum仅当传入请求来自您自己的 SPA 前端时，才会尝试使用 cookie 进行身份验证。当Sanctum检查传入的 HTTP 请求时，它将首先检查身份验证 cookie，如果不存在，Sanctum将检查`Authorization`标头是否有有效的 API 令牌。

> [!NOTE]
> 仅用于 API 令牌认证或仅用于 SPA 认证时使用Sanctum是完全可以的。仅仅因为您使用Sanctum并不意味着您需要使用它提供的两个功能。

<a name="installation"></a>
## 安装

您可以通过`install:api` Artisan命令安装Laravel Sanctum：

```shell
php artisan install:api
```

接下来，如果您打算使用Sanctum来验证 SPA，请参阅本文档的[SPA认证](#spa-authentication)部分。

<a name="configuration"></a>
## 配置

<a name="overriding-default-models"></a>
### 覆盖默认模型

虽然通常不需要，但您可以自由扩展Sanctum内部使用的`PersonalAccessToken`模型：

```php
use Laravel\Sanctum\PersonalAccessToken as SanctumPersonalAccessToken;

class PersonalAccessToken extends SanctumPersonalAccessToken
{
    // ...
}
```

然后，您可以通过Sanctum提供的`usePersonalAccessTokenModel`方法指示Sanctum使用您的自定义模型。通常，您应该在应用程序的`AppServiceProvider`文件的`boot`方法中调用此方法：

```php
use App\Models\Sanctum\PersonalAccessToken;
use Laravel\Sanctum\Sanctum;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Sanctum::usePersonalAccessTokenModel(PersonalAccessToken::class);
}
```

<a name="api-token-authentication"></a>
## API令牌认证

> [!NOTE]
> 您不应使用 API 令牌来验证您自己的第一方 SPA。相反，请使用Sanctum的内置[SPA 身份验证功能](#spa-authentication)。

<a name="issuing-api-tokens"></a>
### 发行 API 令牌

Sanctum允许您颁发 API 令牌/个人访问令牌，可用于验证对您的应用程序的 API 请求。使用 API 令牌发出请求时，令牌应作为`Bearer`令牌包含在`Authorization`标头中。

要开始为用户发行代币，您的 User 模型应使用`Laravel\Sanctum\HasApiTokens`trait：

```php
use Laravel\Sanctum\HasApiTokens;

class User extends Authenticatable
{
    use HasApiTokens, HasFactory, Notifiable;
}
```

发行代币可以使用`createToken`方式。 `createToken`方法返回一个`Laravel\Sanctum\NewAccessToken`实例。 API 令牌在存储到数据库之前会使用 SHA-256 哈希进行哈希处理，但您可以使用`NewAccessToken`实例的`plainTextToken`属性访问令牌的纯文本值。您应该在创建令牌后立即向用户显示该值：

```php
use Illuminate\Http\Request;

Route::post('/tokens/create', function (Request $request) {
    $token = $request->user()->createToken($request->token_name);

    return ['token' => $token->plainTextToken];
});
```

您可以使用`HasApiTokens`trait提供的`tokens` Eloquent关系来访问所有用户的令牌：

```php
foreach ($user->tokens as $token) {
    // ...
}
```

<a name="token-abilities"></a>
### 代币能力

Sanctum允许您将“能力”分配给令牌。能力与 OAuth 的“范围”具有类似的用途。您可以将字符串能力数组作为第二个参数传递给`createToken`方法：

```php
return $user->createToken('token-name', ['server:update'])->plainTextToken;
```

当处理通过Sanctum认证的传入请求时，可以使用`tokenCan`或`tokenCant`方法判断令牌是否具有给定的能力：

```php
if ($user->tokenCan('server:update')) {
    // ...
}

if ($user->tokenCant('server:update')) {
    // ...
}
```

<a name="token-ability-middleware"></a>
#### 代币能力中间件

Sanctum还包括两个中间件，可用于验证传入请求是否已使用已被授予给定能力的令牌进行身份验证。首先，在应用程序的`bootstrap/app.php`文件中定义以下中间件别名：

```php
use Laravel\Sanctum\Http\Middleware\CheckAbilities;
use Laravel\Sanctum\Http\Middleware\CheckForAnyAbility;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->alias([
        'abilities' => CheckAbilities::class,
        'ability' => CheckForAnyAbility::class,
    ]);
})
```

`abilities`中间件可以分配给一个路由来验证传入请求的令牌是否具有所有列出的功能：

```php
Route::get('/orders', function () {
    // Token has both "check-status" and "place-orders" abilities...
})->middleware(['auth:sanctum', 'abilities:check-status,place-orders']);
```

`ability`中间件可以分配给一个路由来验证传入请求的令牌是否具有*至少一个*所列出的功能：

```php
Route::get('/orders', function () {
    // Token has the "check-status" or "place-orders" ability...
})->middleware(['auth:sanctum', 'ability:check-status,place-orders']);
```

<a name="first-party-ui-initiated-requests"></a>
#### 第一方 UI 发起的请求

为了方便起见，如果传入的经过身份验证的请求来自您的第一方 SPA 并且您正在使用Sanctum的内置[SPA认证](#spa-authentication)，则`tokenCan`方法将始终返回`true`。

但是，这并不一定意味着您的应用程序必须允许用户执行该操作。通常，您的应用程序的[授权策略](/docs/{{version}}/authorization#creating-policies)将确定令牌是否已被授予执行功能的权限，并检查用户实例本身是否应该被允许执行该操作。

例如，如果我们想象一个管理服务器的应用程序，这可能意味着检查令牌是否有权更新服务器**以及**服务器是否属于用户：

```php
return $request->user()->id === $server->user_id &&
       $request->user()->tokenCan('server:update');
```

乍一看，允许调用`tokenCan`方法并且对于第一方 UI 发起的请求始终返回`true`可能看起来很奇怪；然而，能够始终假设 API 令牌可用并且可以通过`tokenCan`方法进行检查是很方便的。通过采用这种方法，您可以始终在应用程序的授权策略中调用`tokenCan`方法，而不必担心请求是从应用程序的 UI 触发的还是由 API 的第三方使用者之一发起。

<a name="protecting-routes"></a>
### 保护路由

为了保护路由以便所有传入请求都必须经过身份验证，您应该将`sanctum`身份验证防护附加到`routes/web.php`和`routes/api.php`路由文件中的受保护路由。该防护将确保传入请求被验证为有状态、cookie 验证的请求，或者如果请求来自第三方，则包含有效的 API 令牌标头。

您可能想知道为什么我们建议您使用`sanctum`防护来验证应用程序的`routes/web.php`文件中的路由。请记住，Sanctum将首先尝试使用Laravel的典型会话身份验证 cookie 来验证传入请求。如果该 cookie 不存在，则Sanctum将尝试使用请求的`Authorization`标头中的令牌来验证请求。此外，使用Sanctum对所有请求进行身份验证可以确保我们始终可以在当前经过身份验证的用户实例上调用`tokenCan`方法：

```php
use Illuminate\Http\Request;

Route::get('/user', function (Request $request) {
    return $request->user();
})->middleware('auth:sanctum');
```

<a name="revoking-tokens"></a>
### 撤销令牌

您可以通过使用`Laravel\Sanctum\HasApiTokens`trait提供的`tokens`关系从数据库中删除它们来“撤销”令牌：

```php
// Revoke all tokens...
$user->tokens()->delete();

// Revoke the token that was used to authenticate the current request...
$request->user()->currentAccessToken()->delete();

// Revoke a specific token...
$user->tokens()->where('id', $tokenId)->delete();
```

<a name="token-expiration"></a>
### 令牌过期

默认情况下，Sanctum令牌永不过期，只能在[撤销令牌](#revoking-tokens)时失效。但是，如果您想为应用程序的 API 令牌配置过期时间，您可以通过应用程序的`sanctum`配置文件中定义的`expiration`配置选项来执行此操作。此配置选项定义颁发的令牌被视为过期之前的分钟数：

```php
'expiration' => 525600,
```

如果您想单独指定每个令牌的到期时间，您可以通过将到期时间作为第三个参数提供给`createToken`方法来实现：

```php
return $user->createToken(
    'token-name', ['*'], now()->plus(weeks: 1)
)->plainTextToken;
```

如果您为应用程序配置了令牌过期时间，您可能还希望[安排任务](/docs/{{version}}/scheduling)来修剪应用程序的过期令牌。值得庆幸的是，Sanctum包含`sanctum:prune-expired`Artisan命令，您可以使用它来完成此操作。例如，您可以配置一个计划任务来删除所有已过期至少 24 小时的过期令牌数据库记录：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('sanctum:prune-expired --hours=24')->daily();
```

<a name="spa-authentication"></a>
## SPA认证

Sanctum还提供了一种简单的方法来验证需要与Laravel支持的 API 进行通信的单页应用程序 (SPA)。这些 SPA 可能与您的Laravel应用程序存在于同一存储库中，也可能是完全独立的存储库。

对于此功能，Sanctum不使用任何类型的令牌。相反，Sanctum使用Laravel内置的基于 cookie 的会话身份验证服务。这种身份验证方法提供了CSRF保护、会话身份验证的好处，并防止通过 XSS 泄露身份验证凭据。

> [!WARNING]
> 为了进行身份验证，您的 SPA 和 API 必须共享相同的顶级域。但是，它们可以放置在不同的子域中。此外，您应确保随请求一起发送`Accept: application/json`标头以及`Referer`或`Origin`标头。

<a name="spa-configuration"></a>
### 配置

<a name="configuring-your-first-party-domains"></a>
#### 配置您的第一方域

首先，您应该配置 SPA 将从哪些域发出请求。您可以使用`sanctum`配置文件中的`stateful`配置选项来配置这些域。此配置设置确定哪些域在向您的 API 发出请求时将使用Laravel会话 cookie 维护“状态”身份验证。

为了帮助您设置第一方有状态域，Sanctum提供了两个可以包含在配置中的辅助函数。首先，`Sanctum::currentApplicationUrlWithPort()`将从`APP_URL`环境变量返回当前应用程序URL，`Sanctum::currentRequestHost()`将在有状态域列表中注入一个占位符，该占位符在运行时将被当前请求中的主机替换，以便所有具有相同域的请求都被视为有状态。

> [!WARNING]
> 如果您通过包含端口 (`127.0.0.1:8000`) 的 URL 访问应用程序，则应确保在域中包含端口号。

<a name="sanctum-middleware"></a>
#### Sanctum 中间件

接下来，您应该指示Laravel来自 SPA 的传入请求可以使用Laravel的会话 cookie 进行身份验证，同时仍然允许来自第三方或移动应用程序的请求使用 API 令牌进行身份验证。这可以通过在应用程序的`bootstrap/app.php`文件中调用`statefulApi`中间件方法轻松完成：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->statefulApi();
})
```

<a name="cors-and-cookies"></a>
#### CORS和Cookie

如果您在从在单独子域上执行的 SPA 中对应用程序进行身份验证时遇到问题，则您可能错误配置了您的CORS（跨源资源共享）或会话 cookie 设置。

`config/cors.php`配置文件默认不发布。如果需要自定义Laravel的CORS选项，则需要使用`config:publish` Artisan命令发布完整的`cors`配置文件：

```shell
php artisan config:publish cors
```

接下来，您应该确保应用程序的CORS配置返回值为`True`的`Access-Control-Allow-Credentials`标头。这可以通过将应用程序的`config/cors.php`配置文件中的`supports_credentials`选项设置为`true`来完成。

此外，您应该在应用程序的全局`axios`实例上启用`withCredentials`和`withXSRFToken`选项。这可以在您的`resources/js/app.js`文件中执行。如果您不使用 Axios 从前端发出 HTTP 请求，则应在自己的 HTTP 客户端上执行等效配置：

```js
axios.defaults.withCredentials = true;
axios.defaults.withXSRFToken = true;
```

最后，您应该确保应用程序的会话 cookie 域配置支持根域的任何子域。您可以通过在应用程序的`config/session.php`配置文件中为域添加前导`.`前缀来实现此目的：

```php
'domain' => '.domain.com',
```

<a name="spa-authenticating"></a>
### 正在验证

<a name="csrf-protection"></a>
#### CSRF防护

要验证您的 SPA，您的 SPA 的“登录”页面应首先向`/sanctum/csrf-cookie`端点发出请求，以初始化应用程序的CSRF保护：

```js
axios.get('/sanctum/csrf-cookie').then(response => {
    // Login...
});
```

在此请求期间，Laravel将设置一个包含当前CSRF令牌的`XSRF-TOKEN`cookie。然后应该对该令牌进行 URL 解码并在后续请求中传递到`X-XSRF-TOKEN`标头中，一些 HTTP 客户端库（例如 Axios 和 Angular HttpClient）会自动为您执行此操作。如果您的 JavaScript HTTP 库没有为您设置该值，您将需要手动设置`X-XSRF-TOKEN`标头，以匹配此路由设置的`XSRF-TOKEN`cookie 的 URL 解码值。

<a name="logging-in"></a>
#### 登录

一旦CSRF保护被初始化，您应该向Laravel应用程序的`/login`路由发出`POST`请求。这个`/login`路由可能是[手动实施](/docs/{{version}}/authentication#authenticating-users)或者使用像[Laravel 强化](/docs/{{version}}/fortify)这样的无头认证包。

如果登录请求成功，您将获得身份验证，并且对应用程序路由的后续请求将通过Laravel应用程序向您的客户端发出的会话 cookie 自动进行身份验证。另外，由于您的应用程序已经向`/sanctum/csrf-cookie`路由发出了请求，因此只要您的JavaScript HTTP客户端发送`X-XSRF-TOKEN`标头中`XSRF-TOKEN`cookie的值，后续请求就应该自动受到CSRF保护。

当然，如果您的用户会话由于缺乏活动而过期，则对Laravel应用程序的后续请求可能会收到 401 或 419 HTTP 错误响应。在这种情况下，您应该将用户重定向到 SPA 的登录页面。

由于这种 SPA 身份验证方法是基于会话的，因此您可以使用Laravel的标准身份验证服务，包括[“记住我”](/docs/{{version}}/authentication#remembering-users)功能。

> [!WARNING]
> 您可以自由编写自己的`/login`端点；但是，您应该确保它使用标准[Laravel提供的基于会话的身份验证服务](/docs/{{version}}/authentication#authenticating-users)对用户进行身份验证。通常，这意味着使用`web`身份验证防护。

<a name="protecting-spa-routes"></a>
### 保护路由

为了保护路由以便所有传入请求都必须经过身份验证，您应该将`sanctum`身份验证防护附加到`routes/api.php`文件中的 API 路由。此防护将确保传入请求被验证为来自 SPA 的有状态验证请求，或者如果请求来自第三方，则包含有效的 API 令牌标头：

```php
use Illuminate\Http\Request;

Route::get('/user', function (Request $request) {
    return $request->user();
})->middleware('auth:sanctum');
```

<a name="authorizing-private-broadcast-channels"></a>
### 授权私人广播频道

如果您的 SPA 需要使用[私人/现场广播频道](/docs/{{version}}/broadcasting#authorizing-channels)进行身份验证，您应该从应用程序的`bootstrap/app.php`文件中包含的`withRouting`方法中删除`channels`条目。相反，您应该调用`withBroadcasting`方法，以便您可以为应用程序的广播路由指定正确的中间件：

```php
return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        // ...
    )
    ->withBroadcasting(
        __DIR__.'/../routes/channels.php',
        ['prefix' => 'api', 'middleware' => ['api', 'auth:sanctum']],
    )
    ->create();
```

接下来，为了让Pusher的授权请求成功，您需要在初始化[Laravel Echo](/docs/{{version}}/broadcasting#client-side-installation)时提供一个自定义的Pusher`authorizer`。这允许您的应用程序将 Pusher 配置为使用`axios`实例，即[正确配置跨域请求](#cors-and-cookies)：

```js
window.Echo = new Echo({
    broadcaster: "pusher",
    cluster: import.meta.env.VITE_PUSHER_APP_CLUSTER,
    encrypted: true,
    key: import.meta.env.VITE_PUSHER_APP_KEY,
    authorizer: (channel, options) => {
        return {
            authorize: (socketId, callback) => {
                axios.post('/api/broadcasting/auth', {
                    socket_id: socketId,
                    channel_name: channel.name
                })
                .then(response => {
                    callback(false, response.data);
                })
                .catch(error => {
                    callback(true, error);
                });
            }
        };
    },
})
```

<a name="mobile-application-authentication"></a>
## 移动应用程序身份验证

您还可以使用Sanctum令牌来验证您的移动应用程序对 API 的请求。认证移动应用请求的过程与认证第三方API请求的过程类似；但是，发放 API 令牌的方式存在细微差别。

<a name="issuing-mobile-api-tokens"></a>
### 发行 API 令牌

首先，创建一个接受用户的电子邮件/用户名、密码和设备名称的路由，然后将这些凭据交换为新的Sanctum令牌。给予此端点的“设备名称”仅供参考，可以是您希望的任何值。一般来说，设备名称值应该是用户会识别的名称，例如“Nuno's iPhone 17”。

通常，您将从移动应用程序的“登录”屏幕向令牌端点发出请求。端点将返回纯文本 API 令牌，然后该令牌可以存储在移动设备上并用于发出其他 API 请求：

```php
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;
use Illuminate\Validation\ValidationException;

Route::post('/sanctum/token', function (Request $request) {
    $request->validate([
        'email' => 'required|email',
        'password' => 'required',
        'device_name' => 'required',
    ]);

    $user = User::where('email', $request->email)->first();

    if (! $user || ! Hash::check($request->password, $user->password)) {
        throw ValidationException::withMessages([
            'email' => ['The provided credentials are incorrect.'],
        ]);
    }

    return $user->createToken($request->device_name)->plainTextToken;
});
```

当移动应用程序使用令牌向您的应用程序发出 API 请求时，它应该将`Authorization`标头中的令牌作为`Bearer`令牌传递。

> [!NOTE]
> 为移动应用发行代币时，您也可以自由指定[象征性能力](#token-abilities)。

<a name="protecting-mobile-api-routes"></a>
### 保护路由

如前所述，您可以保护路由，以便所有传入请求都必须通过将`sanctum`身份验证防护附加到路由来进行身份验证：

```php
Route::get('/user', function (Request $request) {
    return $request->user();
})->middleware('auth:sanctum');
```

<a name="revoking-mobile-api-tokens"></a>
### 撤销令牌

为了允许用户撤销颁发给移动设备的 API 令牌，您可以在 Web 应用程序 UI 的“帐户设置”部分中按名称列出它们，并使用“撤销”按钮。当用户单击“撤销”按钮时，可以从数据库中删除该令牌。请记住，您可以通过`Laravel\Sanctum\HasApiTokens`trait提供的`tokens`关系来访问用户的API令牌：

```php
// Revoke all tokens...
$user->tokens()->delete();

// Revoke a specific token...
$user->tokens()->where('id', $tokenId)->delete();
```

<a name="testing"></a>
## 测试

在测试时，`Sanctum::actingAs`方法可用于验证用户身份并指定应向其令牌授予哪些能力：

```php tab=Pest
use App\Models\User;
use Laravel\Sanctum\Sanctum;

test('task list can be retrieved', function () {
    Sanctum::actingAs(
        User::factory()->create(),
        ['view-tasks']
    );

    $response = $this->get('/api/task');

    $response->assertOk();
});
```

```php tab=PHPUnit
use App\Models\User;
use Laravel\Sanctum\Sanctum;

public function test_task_list_can_be_retrieved(): void
{
    Sanctum::actingAs(
        User::factory()->create(),
        ['view-tasks']
    );

    $response = $this->get('/api/task');

    $response->assertOk();
}
```

如果您想授予令牌所有能力，则应在提供给`actingAs`方法的能力列表中包含`*`：

```php
Sanctum::actingAs(
    User::factory()->create(),
    ['*']
);
```
