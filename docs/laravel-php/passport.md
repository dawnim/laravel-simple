# Passport

- [简介](#introduction)
    - [护照还是Sanctum？](#passport-or-sanctum)
- [安装](#installation)
    - [部署护照](#deploying-passport)
    - [升级护照](#upgrading-passport)
- [配置](#configuration)
    - [令牌生命周期](#token-lifetimes)
    - [覆盖默认模型](#overriding-default-models)
    - [覆盖路由](#overriding-routes)
- [授权码授予](#authorization-code-grant)
    - [管理客户](#managing-clients)
    - [请求令牌](#requesting-tokens)
    - [管理代币](#managing-tokens)
    - [刷新代币](#refreshing-tokens)
    - [撤销令牌](#revoking-tokens)
    - [清除代币](#purging-tokens)
- [使用 PKCE 授予授权码](#code-grant-pkce)
    - [创建客户端](#creating-a-auth-pkce-grant-client)
    - [请求令牌](#requesting-auth-pkce-grant-tokens)
- [设备授权授予](#device-authorization-grant)
    - [创建设备授权授予客户端](#creating-a-device-authorization-grant-client)
    - [请求令牌](#requesting-device-authorization-grant-tokens)
- [密码授予](#password-grant)
    - [创建密码授予客户端](#creating-a-password-grant-client)
    - [请求令牌](#requesting-password-grant-tokens)
    - [请求所有范围](#requesting-all-scopes)
    - [自定义用户提供者](#customizing-the-user-provider)
    - [自定义用户名字段](#customizing-the-username-field)
    - [自定义密码验证](#customizing-the-password-validation)
- [隐性授予](#implicit-grant)
- [客户凭证授予](#client-credentials-grant)
    - [检索令牌](#retrieving-tokens)
- [个人访问令牌](#personal-access-tokens)
    - [创建个人访问客户端](#creating-a-personal-access-client)
    - [自定义用户提供者](#customizing-the-user-provider-for-pat)
    - [管理个人访问令牌](#managing-personal-access-tokens)
- [保护路由](#protecting-routes)
    - [通过中间件](#via-middleware)
    - [传递访问令牌](#passing-the-access-token)
- [代币范围](#token-scopes)
    - [定义范围](#defining-scopes)
    - [默认范围](#default-scope)
    - [为令牌分配范围](#assigning-scopes-to-tokens)
    - [检查范围](#checking-scopes)
- [SPA认证](#spa-authentication)
- [事件](#events)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[Laravel 护照](https://github.com/laravel/passport)在几分钟内为您的Laravel应用程序提供完整的 OAuth2 服务器实现。 Passport 构建在由 Andy Millington 和 Simon Hamp 维护的[联盟 OAuth2 服务器](https://github.com/thephpleague/oauth2-server)之上。

> [!NOTE]
> 本文档假设您已经熟悉 OAuth2。如果您对 OAuth2 一无所知，请考虑先熟悉一下 OAuth2 的常规[术语](https://oauth2.thephpleague.com/terminology/)和功能，然后再继续。

<a name="passport-or-sanctum"></a>
### 护照还是Sanctum？

在开始之前，您可能希望确定Laravel护照或[Laravel Sanctum](/docs/{{version}}/sanctum)是否更适合您的申请。如果你的应用程序绝对需要支持OAuth2，那么你应该使用LaravelPassport。

但是，如果您尝试验证单页应用程序、移动应用程序或颁发 API 令牌，则应使用[Laravel Sanctum](/docs/{{version}}/sanctum)。 Laravel Sanctum不支持OAuth2；但是，它提供了更简单的 API 身份验证开发体验。

<a name="installation"></a>
## 安装

您可以通过`install:api` Artisan命令安装LaravelPassport：

```shell
php artisan install:api --passport
```

此命令将发布并运行创建应用程序存储 OAuth2 客户端和访问令牌所需的表所需的数据库迁移。该命令还将创建生成安全访问令牌所需的加密密钥。

运行`install:api`命令后，将`Laravel\Passport\HasApiTokens`trait和`Laravel\Passport\Contracts\OAuthenticatable`接口添加到`App\Models\User`模型中。此trait将为您的模型提供一些辅助方法，允许您检查经过身份验证的用户的令牌和范围：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Laravel\Passport\Contracts\OAuthenticatable;
use Laravel\Passport\HasApiTokens;

class User extends Authenticatable implements OAuthenticatable
{
    use HasApiTokens, HasFactory, Notifiable;
}
```

最后，在应用程序的`config/auth.php`配置文件中，您应该定义一个`api`身份验证防护，并将`driver`选项设置为`passport`。这将指示您的应用程序在验证传入的 API 请求时使用 Passport 的`TokenGuard`：

```php
'guards' => [
    'web' => [
        'driver' => 'session',
        'provider' => 'users',
    ],

    'api' => [
        'driver' => 'passport',
        'provider' => 'users',
    ],
],
```

<a name="deploying-passport"></a>
### 部署护照

第一次将 Passport 部署到应用程序的服务器时，您可能需要运行`passport:keys`命令。此命令生成 Passport 生成访问令牌所需的加密密钥。生成的密钥通常不保存在源代码管理中：

```shell
php artisan passport:keys
```

如有必要，您可以定义加载 Passport 密钥的路径。您可以使用`Passport::loadKeysFrom`方法来完成此操作。通常，应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法调用此方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::loadKeysFrom(__DIR__.'/../secrets/oauth');
}
```

<a name="loading-keys-from-the-environment"></a>
#### 从环境加载密钥

或者，您也可以使用`vendor:publish` Artisan命令发布Passport的配置文件：

```shell
php artisan vendor:publish --tag=passport-config
```

发布配置文件后，您可以通过将应用程序的加密密钥定义为环境变量来加载它们：

```ini
PASSPORT_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----
<private key here>
-----END RSA PRIVATE KEY-----"

PASSPORT_PUBLIC_KEY="-----BEGIN PUBLIC KEY-----
<public key here>
-----END PUBLIC KEY-----"
```

<a name="upgrading-passport"></a>
### 升级护照

升级到新的 Passport 主要版本时，请务必仔细查看[升级指南](https://github.com/laravel/passport/blob/master/UPGRADE.md)。

<a name="configuration"></a>
## 配置

<a name="token-lifetimes"></a>
### 令牌生命周期

默认情况下，Passport 颁发长期访问令牌，该令牌在一年后过期。如果您想配置更长/更短的令牌生命周期，您可以使用`tokensExpireIn`、`refreshTokensExpireIn`、`personalAccessTokensExpireIn`方法。这些方法应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中调用：

```php
use Carbon\CarbonInterval;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::tokensExpireIn(CarbonInterval::days(15));
    Passport::refreshTokensExpireIn(CarbonInterval::days(30));
    Passport::personalAccessTokensExpireIn(CarbonInterval::months(6));
}
```

> [!WARNING]
> Passport 数据库表中的`expires_at`列是只读的，仅用于显示目的。发行令牌时，Passport 将过期信息存储在签名和加密的令牌中。如果您需要使令牌无效，您应该[撤销它](#revoking-tokens)。

<a name="overriding-default-models"></a>
### 覆盖默认模型

您可以通过定义自己的模型并扩展相应的 Passport 模型来自由扩展 Passport 内部使用的模型：

```php
use Laravel\Passport\Client as PassportClient;

class Client extends PassportClient
{
    // ...
}
```

定义模型后，您可以通过`Laravel\Passport\Passport`类指示 Passport 使用您的自定义模型。通常，您应该在应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中告知 Passport 有关您的自定义模型的信息：

```php
use App\Models\Passport\AuthCode;
use App\Models\Passport\Client;
use App\Models\Passport\DeviceCode;
use App\Models\Passport\RefreshToken;
use App\Models\Passport\Token;
use Laravel\Passport\Passport;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::useTokenModel(Token::class);
    Passport::useRefreshTokenModel(RefreshToken::class);
    Passport::useAuthCodeModel(AuthCode::class);
    Passport::useClientModel(Client::class);
    Passport::useDeviceCodeModel(DeviceCode::class);
}
```

<a name="overriding-routes"></a>
### 覆盖路由

有时您可能希望自定义 Passport 定义的路由。为此，您首先需要忽略 Passport 注册的路由，方法是将`Passport::ignoreRoutes`添加到应用程序的`AppServiceProvider`的`register`方法中：

```php
use Laravel\Passport\Passport;

/**
 * Register any application services.
 */
public function register(): void
{
    Passport::ignoreRoutes();
}
```

然后，您可以将[它的路由文件](https://github.com/laravel/passport/blob/master/routes/web.php)中Passport定义的路由复制到您应用程序的`routes/web.php`文件中，并根据您的喜好进行修改：

```php
Route::group([
    'as' => 'passport.',
    'prefix' => config('passport.path', 'oauth'),
    'namespace' => '\Laravel\Passport\Http\Controllers',
], function () {
    // Passport routes...
});
```

<a name="authorization-code-grant"></a>
## 授权码授予

通过授权代码使用 OAuth2 是大多数开发人员熟悉 OAuth2 的方式。使用授权代码时，客户端应用程序会将用户重定向到您的服务器，他们将在其中批准或拒绝向客户端颁发访问令牌的请求。

首先，我们需要指示 Passport 如何返回我们的“授权”视图。

所有授权视图的渲染逻辑都可以使用`Laravel\Passport\Passport`类提供的适当方法来定制。通常，您应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中调用此方法：

```php
use Inertia\Inertia;
use Laravel\Passport\Passport;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    // By providing a view name...
    Passport::authorizationView('auth.oauth.authorize');

    // By providing a closure...
    Passport::authorizationView(
        fn ($parameters) => Inertia::render('Auth/OAuth/Authorize', [
            'request' => $parameters['request'],
            'authToken' => $parameters['authToken'],
            'client' => $parameters['client'],
            'user' => $parameters['user'],
            'scopes' => $parameters['scopes'],
        ])
    );
}
```

Passport 将自动定义返回此视图的`/oauth/authorize`路由。您的`auth.oauth.authorize`模板应包含一个向`passport.authorizations.approve`路由发出 POST 请求以批准授权的表单，以及一个向`passport.authorizations.deny`路由发出 DELETE 请求以拒绝授权的表单。 `passport.authorizations.approve`和`passport.authorizations.deny`路由需要`state`，`client_id`和`auth_token`字段。

<a name="managing-clients"></a>
### 管理客户

构建需要与应用程序的 API 交互的应用程序的开发人员需要通过创建“客户端”来向您的应用程序注册。通常，这包括提供应用程序的名称和 URI，您的应用程序可以在用户批准其授权请求后重定向到该 URI。

<a name="managing-first-party-clients"></a>
#### 第一方客户端

创建客户端最简单的方法是使用`passport:client` Artisan命令。此命令可用于创建第一方客户端或测试您的 OAuth2 功能。当您运行`passport:client`命令时，Passport 将提示您提供有关您的客户端的更多信息，并为您提供客户端 ID 和密钥：

```shell
php artisan passport:client
```

如果您希望为您的客户端允许多个重定向 URI，当`passport:client`命令提示您输入 URI 时，您可以使用逗号分隔的列表来指定它们。任何包含逗号的 URI 都应该进行 URI 编码：

```shell
https://third-party-app.com/callback,https://example.com/oauth/redirect
```

<a name="managing-third-party-clients"></a>
#### 第三方客户

由于您的应用程序的用户将无法使用`passport:client`命令，您可以使用`Laravel\Passport\ClientRepository`类的`createAuthorizationCodeGrantClient`方法为给定用户注册客户端：

```php
use App\Models\User;
use Laravel\Passport\ClientRepository;

$user = User::find($userId);

// Creating an OAuth app client that belongs to the given user...
$client = app(ClientRepository::class)->createAuthorizationCodeGrantClient(
    user: $user,
    name: 'Example App',
    redirectUris: ['https://third-party-app.com/callback'],
    confidential: false,
    enableDeviceFlow: true
);

// Retrieving all the OAuth app clients that belong to the user...
$clients = $user->oauthApps()->get();
```

`createAuthorizationCodeGrantClient`方法返回`Laravel\Passport\Client`的实例。您可以向用户显示`$client->id`作为客户端 ID，将`$client->plainSecret`作为客户端密钥。

<a name="requesting-tokens"></a>
### 请求令牌

<a name="requesting-tokens-redirecting-for-authorization"></a>
#### 重定向授权

创建客户端后，开发人员可以使用其客户端 ID 和密钥向您的应用程序请求授权代码和访问令牌。首先，使用应用程序应该向应用程序的`/oauth/authorize`路由发出重定向请求，如下所示：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Str;

Route::get('/redirect', function (Request $request) {
    $request->session()->put('state', $state = Str::random(40));

    $query = http_build_query([
        'client_id' => 'your-client-id',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'response_type' => 'code',
        'scope' => 'user:read orders:create',
        'state' => $state,
        // 'prompt' => '', // "none", "consent", or "login"
    ]);

    return redirect('https://passport-app.test/oauth/authorize?'.$query);
});
```

`prompt`参数可用于指定 Passport 应用程序的身份验证行为。

如果`prompt`值为`none`，并且用户尚未通过 Passport 应用程序进行身份验证，则 Passport 将始终抛出身份验证错误。如果值为`consent`，则 Passport 将始终显示授权批准屏幕，即使所有范围先前已授予消费应用程序。当值为`login`时，Passport 应用程序将始终提示用户重新登录应用程序，即使他们已经有一个现有会话。

如果未提供`prompt`值，则仅当用户之前未授权访问所请求范围的消费应用程序时，才会提示用户进行授权。

> [!NOTE]
> 请记住，`/oauth/authorize`路由已由 Passport 定义。您不需要手动定义该路由。

<a name="approving-the-request"></a>
#### 批准请求

当收到授权请求时，Passport 会根据`prompt`参数的值（如果存在）自动响应，并可能向用户显示一个模板，允许他们批准或拒绝授权请求。如果他们批准请求，他们将被重定向回使用应用程序指定的`redirect_uri`。 `redirect_uri`必须与创建客户端时指定的`redirect`URL匹配。

有时您可能希望跳过授权提示，例如在授权第一方客户端时。您可以通过[扩展`Client`模型](#overriding-default-models)并定义`skipsAuthorization`方法来完成此操作。如果`skipsAuthorization`返回`true`，客户端将被批准，并且用户将立即重定向回`redirect_uri`，除非消费应用程序在重定向授权时明确设置了`prompt`参数：

```php
<?php

namespace App\Models\Passport;

use Illuminate\Contracts\Auth\Authenticatable;
use Laravel\Passport\Client as BaseClient;

class Client extends BaseClient
{
    /**
     * Determine if the client should skip the authorization prompt.
     *
     * @param  \Laravel\Passport\Scope[]  $scopes
     */
    public function skipsAuthorization(Authenticatable $user, array $scopes): bool
    {
        return $this->firstParty();
    }
}
```

<a name="requesting-tokens-converting-authorization-codes-to-access-tokens"></a>
#### 将授权代码转换为访问令牌

如果用户批准授权请求，他们将被重定向回使用应用程序。消费者应首先根据重定向之前存储的值验证`state`参数。如果状态参数匹配，那么消费者应该向您的应用程序发出`POST`请求以请求访问令牌。该请求应包含用户批准授权请求时您的应用程序发出的授权代码：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;

Route::get('/callback', function (Request $request) {
    $state = $request->session()->pull('state');

    throw_unless(
        strlen($state) > 0 && $state === $request->state,
        InvalidArgumentException::class,
        'Invalid state value.'
    );

    $response = Http::asForm()->post('https://passport-app.test/oauth/token', [
        'grant_type' => 'authorization_code',
        'client_id' => 'your-client-id',
        'client_secret' => 'your-client-secret',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'code' => $request->code,
    ]);

    return $response->json();
});
```

此`/oauth/token`路由将返回包含`access_token`、`refresh_token`和`expires_in`属性的 JSON 响应。 `expires_in`属性包含访问令牌过期之前的秒数。

> [!NOTE]
> 与`/oauth/authorize`路由一样，`/oauth/token`路由是由 Passport 为您定义的。无需手动定义此路由。

<a name="managing-tokens"></a>
### 管理代币

您可以使用`Laravel\Passport\HasApiTokens`trait的`tokens`方法检索用户的授权令牌。例如，这可用于为您的用户提供一个仪表板来跟踪他们与第三方应用程序的连接：

```php
use App\Models\User;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Support\Facades\Date;
use Laravel\Passport\Token;

$user = User::find($userId);

// Retrieving all of the valid tokens for the user...
$tokens = $user->tokens()
    ->where('revoked', false)
    ->where('expires_at', '>', Date::now())
    ->get();

// Retrieving all the user's connections to third-party OAuth app clients...
$connections = $tokens->load('client')
    ->reject(fn (Token $token) => $token->client->firstParty())
    ->groupBy('client_id')
    ->map(fn (Collection $tokens) => [
        'client' => $tokens->first()->client,
        'scopes' => $tokens->pluck('scopes')->flatten()->unique()->values()->all(),
        'tokens_count' => $tokens->count(),
    ])
    ->values();
```

<a name="refreshing-tokens"></a>
### 刷新代币

如果您的应用程序颁发短期访问令牌，则用户将需要通过颁发访问令牌时提供给他们的刷新令牌来刷新其访问令牌：

```php
use Illuminate\Support\Facades\Http;

$response = Http::asForm()->post('https://passport-app.test/oauth/token', [
    'grant_type' => 'refresh_token',
    'refresh_token' => 'the-refresh-token',
    'client_id' => 'your-client-id',
    'client_secret' => 'your-client-secret', // Required for confidential clients only...
    'scope' => 'user:read orders:create',
]);

return $response->json();
```

此`/oauth/token`路由将返回包含`access_token`、`refresh_token`和`expires_in`属性的 JSON 响应。 `expires_in`属性包含访问令牌过期之前的秒数。

<a name="revoking-tokens"></a>
### 撤销令牌

您可以在`Laravel\Passport\Token`模型上使用`revoke`方法撤销令牌。您可以在`Laravel\Passport\RefreshToken`模型上使用`revoke`方法撤销令牌的刷新令牌：

```php
use Laravel\Passport\Passport;
use Laravel\Passport\Token;

$token = Passport::token()->find($tokenId);

// Revoke an access token...
$token->revoke();

// Revoke the token's refresh token...
$token->refreshToken?->revoke();

// Revoke all of the user's tokens...
User::find($userId)->tokens()->each(function (Token $token) {
    $token->revoke();
    $token->refreshToken?->revoke();
});
```

<a name="purging-tokens"></a>
### 清除代币

当令牌被撤销或过期时，您可能希望将它们从数据库中清除。 Passport 附带的`passport:purge` Artisan命令可以为您执行此操作：

```shell
# Purge revoked and expired tokens, auth codes, and device codes...
php artisan passport:purge

# Only purge tokens expired for more than 6 hours...
php artisan passport:purge --expired --hours=6

# Only purge revoked tokens, auth codes, and device codes...
php artisan passport:purge --revoked

# Only purge expired tokens, auth codes, and device codes...
php artisan passport:purge --expired
```

您还可以在应用程序的`routes/console.php`文件中配置[预定的工作](/docs/{{version}}/scheduling)，以按计划自动修剪您的代币：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('passport:purge')->hourly();
```

<a name="code-grant-pkce"></a>
## 使用 PKCE 授予授权码

使用“代码交换证明密钥”(PKCE) 授予的授权代码是一种验证单页应用程序或移动应用程序访问 API 的安全方法。当您无法保证客户端机密会被秘密存储或为了减轻授权代码被攻击者拦截的威胁时，应使用此授权。在将授权代码交换为访问令牌时，“代码验证程序”和“代码质询”的组合将替换客户端机密。

<a name="creating-a-auth-pkce-grant-client"></a>
### 创建客户端

在您的应用程序可以通过 PKCE 授予的授权代码颁发令牌之前，您需要创建一个启用 PKCE 的客户端。您可以使用`passport:client` Artisan命令和`--public`选项来执行此操作：

```shell
php artisan passport:client --public
```

<a name="requesting-auth-pkce-grant-tokens"></a>
### 请求令牌

<a name="code-verifier-code-challenge"></a>
#### 代码验证器和代码挑战

由于此授权授予不提供客户端密钥，因此开发人员需要生成代码验证程序和代码质询的组合才能请求令牌。

验证码应为43～128个字符的随机字符串，包含字母、数字和`"-"`、`"."`、`"_"`、`"~"`字符，如[RFC 7636 规范](https://tools.ietf.org/html/rfc7636)中定义。

代码挑战应该是带有 URL 和文件名安全字符的 Base64 编码字符串。应删除尾随的`'='`字符，并且不应出现换行符、空格或其他附加字符。

```php
$encoded = base64_encode(hash('sha256', $codeVerifier, true));

$codeChallenge = strtr(rtrim($encoded, '='), '+/', '-_');
```

<a name="code-grant-pkce-redirecting-for-authorization"></a>
#### 重定向授权

创建客户端后，您可以使用客户端 ID 以及生成的代码验证程序和代码质询从您的应用程序请求授权代码和访问令牌。首先，使用应用程序应向应用程序的`/oauth/authorize`路由发出重定向请求：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Str;

Route::get('/redirect', function (Request $request) {
    $request->session()->put('state', $state = Str::random(40));

    $request->session()->put(
        'code_verifier', $codeVerifier = Str::random(128)
    );

    $codeChallenge = strtr(rtrim(
        base64_encode(hash('sha256', $codeVerifier, true))
    , '='), '+/', '-_');

    $query = http_build_query([
        'client_id' => 'your-client-id',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'response_type' => 'code',
        'scope' => 'user:read orders:create',
        'state' => $state,
        'code_challenge' => $codeChallenge,
        'code_challenge_method' => 'S256',
        // 'prompt' => '', // "none", "consent", or "login"
    ]);

    return redirect('https://passport-app.test/oauth/authorize?'.$query);
});
```

<a name="code-grant-pkce-converting-authorization-codes-to-access-tokens"></a>
#### 将授权代码转换为访问令牌

如果用户批准授权请求，他们将被重定向回使用应用程序。消费者应根据重定向之前存储的值验证`state`参数，如标准授权代码授予中所示。

如果状态参数匹配，消费者应该向您的应用程序发出`POST`请求以请求访问令牌。该请求应包含用户批准授权请求时应用程序发出的授权代码以及最初生成的代码验证程序：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;

Route::get('/callback', function (Request $request) {
    $state = $request->session()->pull('state');

    $codeVerifier = $request->session()->pull('code_verifier');

    throw_unless(
        strlen($state) > 0 && $state === $request->state,
        InvalidArgumentException::class
    );

    $response = Http::asForm()->post('https://passport-app.test/oauth/token', [
        'grant_type' => 'authorization_code',
        'client_id' => 'your-client-id',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'code_verifier' => $codeVerifier,
        'code' => $request->code,
    ]);

    return $response->json();
});
```

<a name="device-authorization-grant"></a>
## 设备授权授予

OAuth2 设备授权允许无浏览器或有限输入设备（例如电视和游戏机）通过交换“设备代码”来获取访问令牌。使用设备流时，设备客户端将指示用户使用辅助设备（例如计算机或智能手机）并连接到您的服务器，他们将在其中输入提供的“用户代码”并批准或拒绝访问请求。

首先，我们需要指示 Passport 如何返回我们的“用户代码”和“授权”视图。

所有授权视图的渲染逻辑都可以使用`Laravel\Passport\Passport`类提供的适当方法来定制。通常，您应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中调用此方法。

```php
use Inertia\Inertia;
use Laravel\Passport\Passport;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    // By providing a view name...
    Passport::deviceUserCodeView('auth.oauth.device.user-code');
    Passport::deviceAuthorizationView('auth.oauth.device.authorize');

    // By providing a closure...
    Passport::deviceUserCodeView(
        fn ($parameters) => Inertia::render('Auth/OAuth/Device/UserCode')
    );

    Passport::deviceAuthorizationView(
        fn ($parameters) => Inertia::render('Auth/OAuth/Device/Authorize', [
            'request' => $parameters['request'],
            'authToken' => $parameters['authToken'],
            'client' => $parameters['client'],
            'user' => $parameters['user'],
            'scopes' => $parameters['scopes'],
        ])
    );

    // ...
}
```

Passport 将自动定义返回这些视图的路由。您的`auth.oauth.device.user-code`模板应包含一个向`passport.device.authorizations.authorize`路由发出 GET 请求的表单。 `passport.device.authorizations.authorize`路由需要`user_code`查询参数。

您的`auth.oauth.device.authorize`模板应包含一个向`passport.device.authorizations.approve`路由发出 POST 请求以批准授权的表单，以及一个向`passport.device.authorizations.deny`路由发出 DELETE 请求以拒绝授权的表单。 `passport.device.authorizations.approve`和`passport.device.authorizations.deny`路由需要`state`，`client_id`和`auth_token`字段。

<a name="creating-a-device-authorization-grant-client"></a>
### 创建设备授权授予客户端

在您的应用程序可以通过设备授权授予颁发令牌之前，您需要创建一个启用设备流的客户端。您可以使用`passport:client` Artisan命令和`--device`选项来执行此操作。此命令将创建启用第一方设备流的客户端，并为您提供客户端 ID 和密钥：

```shell
php artisan passport:client --device
```

另外，您可以使用`ClientRepository`类上的`createDeviceAuthorizationGrantClient`方法来注册属于给定用户的第三方客户端：

```php
use App\Models\User;
use Laravel\Passport\ClientRepository;

$user = User::find($userId);

$client = app(ClientRepository::class)->createDeviceAuthorizationGrantClient(
    user: $user,
    name: 'Example Device',
    confidential: false,
);
```

<a name="requesting-device-authorization-grant-tokens"></a>
### 请求令牌

<a name="device-code"></a>
#### 请求设备代码

创建客户端后，开发人员可以使用其客户端 ID 向您的应用程序请求设备代码。首先，消费设备应该向应用程序的`/oauth/device/code`路由发出`POST`请求来请求设备代码：

```php
use Illuminate\Support\Facades\Http;

$response = Http::asForm()->post('https://passport-app.test/oauth/device/code', [
    'client_id' => 'your-client-id',
    'scope' => 'user:read orders:create',
]);

return $response->json();
```

这将返回包含`device_code`、`user_code`、`verification_uri`、`interval`和`expires_in`属性的 JSON 响应。 `expires_in`属性包含设备代码到期之前的秒数。 `interval`属性包含消费设备在轮询`/oauth/token`路由时在请求之间应等待的秒数，以避免速率限制错误。

> [!NOTE]
> 请记住，`/oauth/device/code`路由已由 Passport 定义。您不需要手动定义该路由。

<a name="user-code"></a>
#### 显示验证 URI 和用户代码

一旦获得设备代码请求，消费设备应指示用户使用另一设备并访问所提供的`verification_uri`并输入`user_code`以批准授权请求。

<a name="polling-token-request"></a>
#### 轮询令牌请求

由于用户将使用单独的设备来授予（或拒绝）访问权限，因此使用设备应轮询应用程序的`/oauth/token`路由以确定用户何时响应请求。消费设备在请求设备代码时应使用 JSON 响应中提供的最小轮询`interval`，以避免速率限制错误：

```php
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Sleep;

$interval = 5;

do {
    Sleep::for($interval)->seconds();

    $response = Http::asForm()->post('https://passport-app.test/oauth/token', [
        'grant_type' => 'urn:ietf:params:oauth:grant-type:device_code',
        'client_id' => 'your-client-id',
        'client_secret' => 'your-client-secret', // Required for confidential clients only...
        'device_code' => 'the-device-code',
    ]);

    if ($response->json('error') === 'slow_down') {
        $interval += 5;
    }
} while (in_array($response->json('error'), ['authorization_pending', 'slow_down']));

return $response->json();
```

如果用户批准了授权请求，则会返回包含`access_token`、`refresh_token`、`expires_in`属性的JSON响应。 `expires_in`属性包含访问令牌过期之前的秒数。

<a name="password-grant"></a>
## 密码授予

> [!WARNING]
> 我们不再建议使用密码授予令牌。相反，您应该选择[OAuth2 服务器当前推荐的授权类型](https://oauth2.thephpleague.com/authorization-server/which-grant/)。

OAuth2 密码授予允许您的其他第一方客户端（例如移动应用程序）使用电子邮件地址/用户名和密码获取访问令牌。这使您可以安全地向第一方客户端颁发访问令牌，而无需您的用户完成整个 OAuth2 授权代码重定向流程。

要启用密码授予，请调用应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中的`enablePasswordGrant`方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::enablePasswordGrant();
}
```

<a name="creating-a-password-grant-client"></a>
### 创建密码授予客户端

在您的应用程序可以通过密码授予颁发令牌之前，您需要创建一个密码授予客户端。您可以使用`passport:client` Artisan命令和`--password`选项来执行此操作。

```shell
php artisan passport:client --password
```

<a name="requesting-password-grant-tokens"></a>
### 请求令牌

启用授权并创建密码授予客户端后，您可以通过使用用户的电子邮件地址和密码向`/oauth/token`路由发出`POST`请求来请求访问令牌。请记住，该路由已由 Passport 注册，因此无需手动定义。如果请求成功，您将收到服务器返回的 JSON 响应中的`access_token`和`refresh_token`：

```php
use Illuminate\Support\Facades\Http;

$response = Http::asForm()->post('https://passport-app.test/oauth/token', [
    'grant_type' => 'password',
    'client_id' => 'your-client-id',
    'client_secret' => 'your-client-secret', // Required for confidential clients only...
    'username' => 'taylor@laravel.com',
    'password' => 'my-password',
    'scope' => 'user:read orders:create',
]);

return $response->json();
```

> [!NOTE]
> 请记住，默认情况下访问令牌是长期存在的。不过，如果需要，您可以自由选择[配置您的最大访问令牌生命周期](#configuration)。

<a name="requesting-all-scopes"></a>
### 请求所有范围

使用密码授予或客户端凭据授予时，您可能希望为应用程序支持的所有范围授权令牌。您可以通过请求`*`范围来做到这一点。如果您请求`*`范围，则令牌实例上的`can`方法将始终返回`true`。此范围只能分配给使用`password`或`client_credentials`授权发行的代币：

```php
use Illuminate\Support\Facades\Http;

$response = Http::asForm()->post('https://passport-app.test/oauth/token', [
    'grant_type' => 'password',
    'client_id' => 'your-client-id',
    'client_secret' => 'your-client-secret', // Required for confidential clients only...
    'username' => 'taylor@laravel.com',
    'password' => 'my-password',
    'scope' => '*',
]);
```

<a name="customizing-the-user-provider"></a>
### 自定义用户提供者

如果您的应用程序使用多个[认证用户提供者](/docs/{{version}}/authentication#introduction)，您可以在通过`artisan passport:client --password`命令创建客户端时提供`--provider`选项来指定密码授予客户端使用哪个用户提供者。给定的提供程序名称应与应用程序的`config/auth.php`配置文件中定义的有效提供程序匹配。然后您可以[使用中间件保护您的路由](#multiple-authentication-guards)确保只有来自守卫指定提供商的用户才获得授权。

<a name="customizing-the-username-field"></a>
### 自定义用户名字段

当使用密码授权进行身份验证时，Passport 将使用您的可验证模型的`email`属性作为“用户名”。但是，您可以通过在模型上定义`findForPassport`方法来自定义此行为：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Laravel\Passport\Bridge\Client;
use Laravel\Passport\Contracts\OAuthenticatable;
use Laravel\Passport\HasApiTokens;

class User extends Authenticatable implements OAuthenticatable
{
    use HasApiTokens, Notifiable;

    /**
     * Find the user instance for the given username.
     */
    public function findForPassport(string $username, Client $client): User
    {
        return $this->where('username', $username)->first();
    }
}
```

<a name="customizing-the-password-validation"></a>
### 自定义密码验证

当使用密码授权进行身份验证时，Passport 将使用您模型的`password`属性来验证给定的密码。如果你的模型没有`password`属性或者你想自定义密码验证逻辑，你可以在你的模型上定义`validateForPassportPasswordGrant`方法：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Support\Facades\Hash;
use Laravel\Passport\Contracts\OAuthenticatable;
use Laravel\Passport\HasApiTokens;

class User extends Authenticatable implements OAuthenticatable
{
    use HasApiTokens, Notifiable;

    /**
     * Validate the password of the user for the Passport password grant.
     */
    public function validateForPassportPasswordGrant(string $password): bool
    {
        return Hash::check($password, $this->password);
    }
}
```

<a name="implicit-grant"></a>
## 隐性授予

> [!WARNING]
> 我们不再建议使用隐式授予令牌。相反，您应该选择[OAuth2 服务器当前推荐的授权类型](https://oauth2.thephpleague.com/authorization-server/which-grant/)。

隐式授权类似于授权码授权；但是，令牌会返回给客户端而不交换授权代码。此授权最常用于无法安全存储客户端凭据的 JavaScript 或移动应用程序。要启用授权，请调用应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中的`enableImplicitGrant`方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::enableImplicitGrant();
}
```

在您的应用程序可以通过隐式授予颁发令牌之前，您需要创建一个隐式授予客户端。您可以使用`passport:client` Artisan命令和`--implicit`选项来执行此操作。

```shell
php artisan passport:client --implicit
```

启用授权并创建隐式客户端后，开发人员可以使用其客户端 ID 向您的应用程序请求访问令牌。使用应用程序应该向应用程序的`/oauth/authorize`路由发出重定向请求，如下所示：

```php
use Illuminate\Http\Request;

Route::get('/redirect', function (Request $request) {
    $request->session()->put('state', $state = Str::random(40));

    $query = http_build_query([
        'client_id' => 'your-client-id',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'response_type' => 'token',
        'scope' => 'user:read orders:create',
        'state' => $state,
        // 'prompt' => '', // "none", "consent", or "login"
    ]);

    return redirect('https://passport-app.test/oauth/authorize?'.$query);
});
```

> [!NOTE]
> 请记住，`/oauth/authorize`路由已由 Passport 定义。您不需要手动定义该路由。

<a name="client-credentials-grant"></a>
## 客户凭证授予

客户端凭据授予适用于机器对机器的身份验证。例如，您可以在通过 API 执行维护任务的计划任务中使用此授权。

在您的应用程序可以通过客户端凭据授予颁发令牌之前，您需要创建一个客户端凭据授予客户端。您可以使用`passport:client` Artisan命令的`--client`选项来执行此操作：

```shell
php artisan passport:client --client
```

接下来，将`Laravel\Passport\Http\Middleware\EnsureClientIsResourceOwner`中间件分配给一个路由：

```php
use Laravel\Passport\Http\Middleware\EnsureClientIsResourceOwner;

Route::get('/orders', function (Request $request) {
    // Access token is valid and the client is resource owner...
})->middleware(EnsureClientIsResourceOwner::class);
```

要将对路由的访问限制在特定范围内，您可以向`using`方法提供所需范围的列表：

```php
Route::get('/orders', function (Request $request) {
    // Access token is valid, the client is resource owner, and has both "servers:read" and "servers:create" scopes...
})->middleware(EnsureClientIsResourceOwner::using('servers:read', 'servers:create'));
```

> [!WARNING]
> [底层 OAuth2 服务器](https://oauth2.thephpleague.com/database-setup/#:~:text=Please%20note%20that,the%20bearer%20token.)将令牌的`sub`声明设置为客户端凭据令牌的客户端标识符。默认情况下，Passport 对客户端使用 UUID，因此这不会与用户的整数主键冲突。但是，如果您将`Passport::$clientUuids`设置为`false`，则客户端凭据令牌可能会无意中解析 ID 与客户端 ID 匹配的用户。在这种情况下，使用此中间件无法保证传入的令牌是客户端凭据令牌。

<a name="retrieving-tokens"></a>
### 检索令牌

要使用此授予类型检索令牌，请向`oauth/token`端点发出请求：

```php
use Illuminate\Support\Facades\Http;

$response = Http::asForm()->post('https://passport-app.test/oauth/token', [
    'grant_type' => 'client_credentials',
    'client_id' => 'your-client-id',
    'client_secret' => 'your-client-secret',
    'scope' => 'servers:read servers:create',
]);

return $response->json()['access_token'];
```

<a name="personal-access-tokens"></a>
## 个人访问令牌

有时，您的用户可能希望向自己颁发访问令牌，而不需要经历典型的授权代码重定向流程。允许用户通过应用程序的 UI 向自己颁发令牌对于允许用户试验您的 API 很有用，或者通常可以作为颁发访问令牌的更简单方法。

> [!NOTE]
> 如果您的应用程序主要使用 Passport 来颁发个人访问令牌，请考虑使用[Laravel Sanctum](/docs/{{version}}/sanctum)、Laravel的轻量级第一方库来颁发 API 访问令牌。

<a name="creating-a-personal-access-client"></a>
### 创建个人访问客户端

在您的应用程序可以颁发个人访问令牌之前，您需要创建个人访问客户端。您可以通过执行带有`--personal`选项的`passport:client` Artisan命令来完成此操作。如果您已经运行过`passport:install`命令，则无需运行此命令：

```shell
php artisan passport:client --personal
```

<a name="customizing-the-user-provider-for-pat"></a>
### 自定义用户提供者

如果您的应用程序使用多个[认证用户提供者](/docs/{{version}}/authentication#introduction)，您可以在通过`artisan passport:client --personal`命令创建客户端时提供`--provider`选项来指定个人访问授权客户端使用哪个用户提供者。给定的提供程序名称应与应用程序的`config/auth.php`配置文件中定义的有效提供程序匹配。然后您可以[使用中间件保护您的路由](#multiple-authentication-guards)确保只有来自守卫指定提供商的用户才获得授权。

<a name="managing-personal-access-tokens"></a>
### 管理个人访问令牌

创建个人访问客户端后，您可以使用`App\Models\User`模型实例上的`createToken`方法为给定用户颁发令牌。 `createToken`方法接受标记的名称作为其第一个参数，并接受可选的[范围](#token-scopes)数组作为其第二个参数：

```php
use App\Models\User;
use Illuminate\Support\Facades\Date;
use Laravel\Passport\Token;

$user = User::find($userId);

// Creating a token without scopes...
$token = $user->createToken('My Token')->accessToken;

// Creating a token with scopes...
$token = $user->createToken('My Token', ['user:read', 'orders:create'])->accessToken;

// Creating a token with all scopes...
$token = $user->createToken('My Token', ['*'])->accessToken;

// Retrieving all the valid personal access tokens that belong to the user...
$tokens = $user->tokens()
    ->with('client')
    ->where('revoked', false)
    ->where('expires_at', '>', Date::now())
    ->get()
    ->filter(fn (Token $token) => $token->client->hasGrantType('personal_access'));
```

<a name="protecting-routes"></a>
## 保护路由

<a name="via-middleware"></a>
### 通过中间件

Passport 包含一个[认证守卫](/docs/{{version}}/authentication#adding-custom-guards)，它将验证传入请求的访问令牌。一旦你配置了`api`守卫来使用`passport`驱动程序，你只需要在任何需要有效访问令牌的路由上指定`auth:api`中间件：

```php
Route::get('/user', function () {
    // Only API authenticated users may access this route...
})->middleware('auth:api');
```

> [!WARNING]
> 如果您使用[客户凭证授予](#client-credentials-grant)，您应该使用[`Laravel\Passport\Http\Middleware\EnsureClientIsResourceOwner`中间件](#client-credentials-grant)来保护您的路由，而不是`auth:api`中间件。

<a name="multiple-authentication-guards"></a>
#### 多重认证卫士

如果您的应用程序对可能使用完全不同的Eloquent模型的不同类型的用户进行身份验证，您可能需要为应用程序中的每个用户提供程序类型定义一个防护配置。这使您可以保护针对特定用户提供商的请求。例如，给定以下守卫配置`config/auth.php`配置文件：

```php
'guards' => [
    'api' => [
        'driver' => 'passport',
        'provider' => 'users',
    ],

    'api-customers' => [
        'driver' => 'passport',
        'provider' => 'customers',
    ],
],
```

以下路由将利用`api-customers`守卫，它使用`customers`用户提供程序来验证传入请求：

```php
Route::get('/customer', function () {
    // ...
})->middleware('auth:api-customers');
```

> [!NOTE]
> 有关通过 Passport 使用多个用户提供商的更多信息，请参阅[个人访问令牌文档](#customizing-the-user-provider-for-pat)和[密码授予文档](#customizing-the-user-provider)。

<a name="passing-the-access-token"></a>
### 传递访问令牌

当调用受 Passport 保护的路由时，应用程序的 API 使用者应在其请求的`Authorization`标头中将其访问令牌指定为`Bearer`令牌。例如使用`Http`Facade时：

```php
use Illuminate\Support\Facades\Http;

$response = Http::withHeaders([
    'Accept' => 'application/json',
    'Authorization' => "Bearer $accessToken",
])->get('https://passport-app.test/api/user');

return $response->json();
```

<a name="token-scopes"></a>
## 代币范围

范围允许您的 API 客户端在请求访问帐户的授权时请求一组特定的权限。例如，如果您正在构建电子商务应用程序，则并非所有 API 使用者都需要能够下订单。相反，您可以允许消费者仅请求授权访问订单发货状态。换句话说，范围允许应用程序的用户限制第三方应用程序可以代表他们执行的操作。

<a name="defining-scopes"></a>
### 定义范围

您可以使用应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中的`Passport::tokensCan`方法来定义API的范围。 `tokensCan`方法接受范围名称和范围描述的数组。范围描述可以是您想要的任何内容，并将在授权审批屏幕上向用户显示：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::tokensCan([
        'user:read' => 'Retrieve the user info',
        'orders:create' => 'Place orders',
        'orders:read:status' => 'Check order status',
    ]);
}
```

<a name="default-scope"></a>
### 默认范围

如果客户端没有请求任何特定范围，您可以配置 Passport 服务器以使用`defaultScopes`方法将默认范围附加到令牌。通常，您应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法中调用此方法：

```php
use Laravel\Passport\Passport;

Passport::tokensCan([
    'user:read' => 'Retrieve the user info',
    'orders:create' => 'Place orders',
    'orders:read:status' => 'Check order status',
]);

Passport::defaultScopes([
    'user:read',
    'orders:create',
]);
```

<a name="assigning-scopes-to-tokens"></a>
### 为令牌分配范围

<a name="when-requesting-authorization-codes"></a>
#### 请求授权码时

当使用授权码授予请求访问令牌时，消费者应将其所需的范围指定为`scope`查询字符串参数。 `scope`参数应该是以空格分隔的范围列表：

```php
Route::get('/redirect', function () {
    $query = http_build_query([
        'client_id' => 'your-client-id',
        'redirect_uri' => 'https://third-party-app.com/callback',
        'response_type' => 'code',
        'scope' => 'user:read orders:create',
    ]);

    return redirect('https://passport-app.test/oauth/authorize?'.$query);
});
```

<a name="when-issuing-personal-access-tokens"></a>
#### 颁发个人访问令牌时

如果您使用`App\Models\User`模型的`createToken`方法颁发个人访问令牌，您可以将所需范围的数组作为第二个参数传递给该方法：

```php
$token = $user->createToken('My Token', ['orders:create'])->accessToken;
```

<a name="checking-scopes"></a>
### 检查范围

Passport 包括两个中间件，可用于验证传入请求是否已使用已授予给定范围的令牌进行身份验证。

<a name="check-for-all-scopes"></a>
#### 检查所有范围

`Laravel\Passport\Http\Middleware\CheckToken`中间件可以分配给一个路由来验证传入请求的访问令牌是否具有所有列出的范围：

```php
use Laravel\Passport\Http\Middleware\CheckToken;

Route::get('/orders', function () {
    // Access token has both "orders:read" and "orders:create" scopes...
})->middleware(['auth:api', CheckToken::using('orders:read', 'orders:create')]);
```

<a name="check-for-any-scopes"></a>
#### 检查任何范围

`Laravel\Passport\Http\Middleware\CheckTokenForAnyScope`中间件可以分配给一个路由，以验证传入请求的访问令牌是否具有“至少一个”列出的范围：

```php
use Laravel\Passport\Http\Middleware\CheckTokenForAnyScope;

Route::get('/orders', function () {
    // Access token has either "orders:read" or "orders:create" scope...
})->middleware(['auth:api', CheckTokenForAnyScope::using('orders:read', 'orders:create')]);
```

<a name="scope-attributes"></a>
#### 范围属性

如果您的应用程序使用[控制器中间件属性](/docs/{{version}}/controllers#middleware-attributes)，您可以使用`Laravel\Passport\Attributes\AuthorizeToken`属性作为 Passport 范围中间件的便捷快捷方式：

```php
<?php

namespace App\Http\Controllers;

use Laravel\Passport\Attributes\AuthorizeToken;

#[AuthorizeToken('orders:read')]
#[AuthorizeToken('orders:create', only: ['store'])]
class OrderController
{
    #[AuthorizeToken(['orders:read', 'orders:create'], anyScope: true)]
    public function index()
    {
        // Access token has either "orders:read" or "orders:create" scope...
    }

    public function store()
    {
        // Access token has both "orders:read" and "orders:create" scopes...
    }
}
```

默认情况下，`AuthorizeToken`属性需要所有给定的范围。如果通过`anyScope: true`，则当令牌至少具有给定范围之一时，请求将被授权。

<a name="checking-scopes-on-a-token-instance"></a>
#### 检查令牌实例的范围

一旦访问令牌经过身份验证的请求进入您的应用程序，您仍然可以在经过身份验证的`App\Models\User`实例上使用`tokenCan`方法检查令牌是否具有给定范围：

```php
use Illuminate\Http\Request;

Route::get('/orders', function (Request $request) {
    if ($request->user()->tokenCan('orders:create')) {
        // ...
    }
});
```

<a name="additional-scope-methods"></a>
#### 其他范围方法

`scopeIds`方法将返回所有定义的ID/名称的数组：

```php
use Laravel\Passport\Passport;

Passport::scopeIds();
```

`scopes`方法将返回所有定义范围的数组作为`Laravel\Passport\Scope`的实例：

```php
Passport::scopes();
```

`scopesFor`方法将返回与给定 ID/名称匹配的`Laravel\Passport\Scope`实例数组：

```php
Passport::scopesFor(['user:read', 'orders:create']);
```

您可以使用`hasScope`方法确定给定范围是否已定义：

```php
Passport::hasScope('orders:create');
```

<a name="spa-authentication"></a>
## SPA认证

构建 API 时，能够从 JavaScript 应用程序使用您自己的 API 非常有用。这种 API 开发方法允许您自己的应用程序使用您与世界共享的相同 API。您的 Web 应用程序、移动应用程序、第三方应用程序以及您可能在各种包管理器上发布的任何 SDK 都可能使用相同的 API。

通常，如果您想从 JavaScript 应用程序使用 API，则需要手动向应用程序发送访问令牌，并将其与每个请求一起传递到应用程序。但是，Passport 包含一个可以为您处理此问题的中间件。您所需要做的就是将`CreateFreshApiToken`中间件附加到应用程序的`bootstrap/app.php`文件中的`web`中间件组中：

```php
use Laravel\Passport\Http\Middleware\CreateFreshApiToken;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->web(append: [
        CreateFreshApiToken::class,
    ]);
})
```

> [!WARNING]
> 您应该确保`CreateFreshApiToken`中间件是中间件堆栈中列出的最后一个中间件。

该中间件将在您发出的响应中附加一个`laravel_token`cookie。此 cookie 包含一个加密的 JWT，Passport 将使用它来验证来自 JavaScript 应用程序的 API 请求。 JWT 的生命周期等于您的`session.lifetime`配置值。现在，由于浏览器将自动发送带有所有后续请求的 cookie，因此您可以向应用程序的 API 发出请求，而无需显式传递访问令牌：

```js
axios.get('/api/user')
    .then(response => {
        console.log(response.data);
    });
```

<a name="customizing-the-cookie-name"></a>
#### 自定义 Cookie 名称

如果需要，您可以使用`Passport::cookie`方法自定义`laravel_token`cookie的名称。通常，应该从应用程序的`App\Providers\AppServiceProvider`类的`boot`方法调用此方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Passport::cookie('custom_name');
}
```

<a name="csrf-protection"></a>
#### CSRF防护

使用此身份验证方法时，您需要确保请求中包含有效的CSRF令牌标头。框架应用程序中包含的默认LaravelJavaScript 脚手架和所有入门套件都包含一个[阿克西奥斯](https://github.com/axios/axios)实例，它将自动使用加密的`XSRF-TOKEN`cookie 值在同源请求上发送`X-XSRF-TOKEN`标头。

> [!NOTE]
> 如果您选择发送`X-CSRF-TOKEN`标头而不是`X-XSRF-TOKEN`，则需要使用`csrf_token()`提供的未加密令牌。

<a name="events"></a>
## 事件

Passport 在发出访问令牌和刷新令牌时引发事件。您可以[监听这些事件](/docs/{{version}}/events)删除或撤销数据库中的其他访问令牌：

<div class="overflow-auto">

| 事件名称                                    |
| --------------------------------------------- |
| `Laravel\Passport\Events\AccessTokenCreated`  |
| `Laravel\Passport\Events\AccessTokenRevoked`  |
| `Laravel\Passport\Events\RefreshTokenCreated` |

</div>

<a name="testing"></a>
## 测试

Passport 的`actingAs`方法可用于指定当前已验证的用户及其范围。赋予`actingAs`方法的第一个参数是用户实例，第二个参数是应授予用户令牌的范围数组：

```php tab=Pest
use App\Models\User;
use Laravel\Passport\Passport;

test('orders can be created', function () {
    Passport::actingAs(
        User::factory()->create(),
        ['orders:create']
    );

    $response = $this->post('/api/orders');

    $response->assertStatus(201);
});
```

```php tab=PHPUnit
use App\Models\User;
use Laravel\Passport\Passport;

public function test_orders_can_be_created(): void
{
    Passport::actingAs(
        User::factory()->create(),
        ['orders:create']
    );

    $response = $this->post('/api/orders');

    $response->assertStatus(201);
}
```

Passport 的`actingAsClient`方法可用于指定当前已验证的客户端及其范围。赋予`actingAsClient`方法的第一个参数是客户端实例，第二个参数是应授予客户端令牌的范围数组：

```php tab=Pest
use Laravel\Passport\Client;
use Laravel\Passport\Passport;

test('servers can be retrieved', function () {
    Passport::actingAsClient(
        Client::factory()->create(),
        ['servers:read']
    );

    $response = $this->get('/api/servers');

    $response->assertStatus(200);
});
```

```php tab=PHPUnit
use Laravel\Passport\Client;
use Laravel\Passport\Passport;

public function test_servers_can_be_retrieved(): void
{
    Passport::actingAsClient(
        Client::factory()->create(),
        ['servers:read']
    );

    $response = $this->get('/api/servers');

    $response->assertStatus(200);
}
```
