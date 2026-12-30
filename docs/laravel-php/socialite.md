# Socialite

- [简介](#introduction)
- [安装](#installation)
- [升级中Socialite](#upgrading-socialite)
- [配置](#configuration)
- [身份认证](#authentication)
    - [路由](#routing)
    - [认证与存储](#authentication-and-storage)
    - [访问范围](#access-scopes)
    - [Slack 机器人范围](#slack-bot-scopes)
    - [可选参数](#optional-parameters)
- [检索用户详细信息](#retrieving-user-details)
- [测试](#testing)

<a name="introduction"></a>
## 简介

除了典型的基于表单的身份验证之外，Laravel还提供了一种简单、便捷的方式，使用[Laravel Socialite](https://github.com/laravel/socialite)向 OAuth 提供商进行身份验证。 Socialite目前支持通过 Facebook、X、LinkedIn、Google、GitHub、GitLab、Bitbucket 和 Slack 进行身份验证。

> [!NOTE]
> 其他平台的适配器可通过社区驱动的[Socialite 供应商](https://socialiteproviders.com/)网站获得。

<a name="installation"></a>
## 安装

要开始使用Socialite，请使用Composer包管理器将包添加到项目的依赖项中：

```shell
composer require laravel/socialite
```

<a name="upgrading-socialite"></a>
## 升级中Socialite

当升级到Socialite的新主要版本时，请务必仔细检查[升级指南](https://github.com/laravel/socialite/blob/master/UPGRADE.md)。

<a name="configuration"></a>
## 配置

在使用Socialite之前，您需要为您的应用程序使用的 OAuth 提供商添加凭据。通常，可以通过在您将进行身份验证的服务的仪表板中创建“开发人员应用程序”来检索这些凭据。

这些凭证应放置在您的应用程序的`config/services.php`配置文件中，并应使用密钥`facebook`、`x`、`linkedin-openid`、`google`、`github`、`gitlab`、`bitbucket`、`slack`或`slack-openid`，具体取决于您的应用程序所需的提供商：

```php
'github' => [
    'client_id' => env('GITHUB_CLIENT_ID'),
    'client_secret' => env('GITHUB_CLIENT_SECRET'),
    'redirect' => 'http://example.com/callback-url',
],
```

> [!NOTE]
> 如果`redirect`选项包含相对路径，则会自动解析为完全限定的 URL。

<a name="authentication"></a>
## 身份认证

<a name="routing"></a>
### 路由

要使用 OAuth 提供程序对用户进行身份验证，您将需要两个路由：一个用于将用户重定向到 OAuth 提供程序，另一个用于在身份验证后接收来自提供程序的回调。下面的示例路由演示了这两种路由的实现：

```php
use Laravel\Socialite\Socialite;

Route::get('/auth/redirect', function () {
    return Socialite::driver('github')->redirect();
});

Route::get('/auth/callback', function () {
    $user = Socialite::driver('github')->user();

    // $user->token
});
```

`Socialite`门面提供的`redirect`方法负责将用户重定向到OAuth提供者，而`user`方法将检查传入的请求并在提供者批准身份验证请求后从提供者检索用户的信息。

<a name="authentication-and-storage"></a>
### 认证与存储

从 OAuth 提供商检索到用户后，您可以确定该用户是否存在于您的应用程序的数据库中并[验证用户身份](/docs/{{version}}/authentication#authenticate-a-user-instance)。如果应用程序的数据库中不存在该用户，您通常会在数据库中创建一条新记录来代表该用户：

```php
use App\Models\User;
use Illuminate\Support\Facades\Auth;
use Laravel\Socialite\Socialite;

Route::get('/auth/callback', function () {
    $githubUser = Socialite::driver('github')->user();

    $user = User::updateOrCreate([
        'github_id' => $githubUser->id,
    ], [
        'name' => $githubUser->name,
        'email' => $githubUser->email,
        'github_token' => $githubUser->token,
        'github_refresh_token' => $githubUser->refreshToken,
    ]);

    Auth::login($user);

    return redirect('/dashboard');
});
```

> [!NOTE]
> 有关特定 OAuth 提供商提供哪些用户信息的更多信息，请参阅[检索用户详细信息](#retrieving-user-details)上的文档。

<a name="access-scopes"></a>
### 访问范围

在重定向用户之前，您可以使用`scopes`方法来指定认证请求中应包含的“范围”。此方法会将所有先前指定的范围与您指定的范围合并：

```php
use Laravel\Socialite\Socialite;

return Socialite::driver('github')
    ->scopes(['read:user', 'public_repo'])
    ->redirect();
```

您可以使用`setScopes`方法覆盖认证请求上所有现有的范围：

```php
return Socialite::driver('github')
    ->setScopes(['read:user', 'public_repo'])
    ->redirect();
```

<a name="slack-bot-scopes"></a>
### Slack 机器人范围

Slack的API提供了[不同类型的访问令牌](https://api.slack.com/authentication/token-types)，每个都有自己的一组[权限范围](https://api.slack.com/scopes)。 Socialite与以下两种 Slack 访问令牌类型兼容：

<div class="content-list" markdown="1">

- 机器人（前缀为`xoxb-`）
- 用户（前缀为`xoxp-`）

</div>

默认情况下，`slack`驱动程序将生成一个`user`令牌，调用驱动程序的`user`方法将返回用户的详细信息。

如果您的应用程序将向应用程序用户拥有的外部 Slack 工作区发送通知，则机器人令牌主要有用。要生成机器人令牌，请在将用户重定向到 Slack 进行身份验证之前调用`asBotUser`方法：

```php
return Socialite::driver('slack')
    ->asBotUser()
    ->setScopes(['chat:write', 'chat:write.public', 'chat:write.customize'])
    ->redirect();
```

另外，在Slack认证后将用户重定向回您的应用程序后，您必须先调用`asBotUser`方法，然后再调用`user`方法：

```php
$user = Socialite::driver('slack')->asBotUser()->user();
```

生成机器人代币时，`user`方法仍然会返回`Laravel\Socialite\Two\User`实例；然而，只有`token`属性会被填充。该令牌可以被存储以便[向经过身份验证的用户的 Slack 工作区发送通知](/docs/{{version}}/notifications#notifying-external-slack-workspaces)。

<a name="optional-parameters"></a>
### 可选参数

许多 OAuth 提供程序支持重定向请求上的其他可选参数。要在请求中包含任何可选参数，请使用关联数组调用`with`方法：

```php
use Laravel\Socialite\Socialite;

return Socialite::driver('google')
    ->with(['hd' => 'example.com'])
    ->redirect();
```

> [!WARNING]
> 使用`with`方法时，注意不要传递`state`或`response_type`等保留关键字。

<a name="retrieving-user-details"></a>
## 检索用户详细信息

当用户被重定向回您应用程序的认证回调路由后，您可以使用Socialite的`user`方法检索用户的详细信息。 `user`方法返回的用户对象提供了多种属性和方法，您可以使用它们在自己的数据库中存储有关用户的信息。

该对象可能有不同的属性和方法，具体取决于您进行身份验证的 OAuth 提供程序是否支持 OAuth 1.0 还是 OAuth 2.0：

```php
use Laravel\Socialite\Socialite;

Route::get('/auth/callback', function () {
    $user = Socialite::driver('github')->user();

    // OAuth 2.0 providers...
    $token = $user->token;
    $refreshToken = $user->refreshToken;
    $expiresIn = $user->expiresIn;

    // OAuth 1.0 providers...
    $token = $user->token;
    $tokenSecret = $user->tokenSecret;

    // All providers...
    $user->getId();
    $user->getNickname();
    $user->getName();
    $user->getEmail();
    $user->getAvatar();
});
```

<a name="retrieving-user-details-from-a-token-oauth2"></a>
#### 从令牌中检索用户详细信息

如果您已经拥有用户的有效访问令牌，您可以使用Socialite的`userFromToken`方法检索他们的用户详细信息：

```php
use Laravel\Socialite\Socialite;

$user = Socialite::driver('github')->userFromToken($token);
```

如果您通过 iOS 应用程序使用 Facebook 有限登录，Facebook 将返回 OIDC 令牌而不是访问令牌。要从 OIDC 令牌检索用户详细信息，请向`userFromToken`方法提供用于启动登录的随机数：

```php
$user = Socialite::driver('facebook')->userFromToken($token, $nonce);
```

<a name="stateless-authentication"></a>
#### 无状态认证

`stateless`方法可用于禁用会话状态验证。当将社交身份验证添加到不使用基于 cookie 的会话的无状态 API 时，这非常有用：

```php
use Laravel\Socialite\Socialite;

return Socialite::driver('google')->stateless()->user();
```

<a name="testing"></a>
## 测试

Laravel Socialite 提供了一种测试 OAuth 身份验证流程的便捷方法，而无需向 OAuth 提供商发出实际请求。 `fake`方法允许您模拟 OAuth 提供者的行为并定义应返回的用户数据。

<a name="faking-the-redirect"></a>
#### 伪造重定向

要测试您的应用程序是否正确地将用户重定向到 OAuth 提供商，您可以在向重定向路由发出请求之前调用`fake`方法。这将导致Socialite返回一个到虚假授权 URL 的重定向，而不是重定向到实际的 OAuth 提供者：

```php
use Laravel\Socialite\Socialite;

test('user is redirected to github', function () {
    Socialite::fake('github');

    $response = $this->get('/auth/github/redirect');

    $response->assertRedirect();
});
```

<a name="faking-the-callback"></a>
#### 伪造回调

要测试应用程序的回调路由，您可以调用`fake`方法并提供一个`User`实例，当您的应用程序向提供商请求用户详细信息时应返回该实例。 `User`实例可以使用`fake`方法创建：

```php
use Laravel\Socialite\Socialite;
use Laravel\Socialite\Two\User;

test('user can login with github', function () {
    Socialite::fake('github', User::fake([
        'id' => 'github-123',
        'name' => 'Jason Beggs',
        'email' => 'jason@example.com',
    ]));

    $response = $this->get('/auth/github/callback');

    $response->assertRedirect('/dashboard');

    $this->assertDatabaseHas('users', [
        'name' => 'Jason Beggs',
        'email' => 'jason@example.com',
        'github_id' => 'github-123',
    ]);
});
```

默认情况下，`User`实例将包含虚假的 OAuth 令牌值。如果需要，您可以通过将附加属性传递给`fake`方法来覆盖这些值：

```php
$fakeUser = User::fake([
    'id' => 'github-123',
    'name' => 'Jason Beggs',
    'email' => 'jason@example.com',
    'token' => 'fake-token',
    'refreshToken' => 'fake-refresh-token',
    'expiresIn' => 3600,
    'approvedScopes' => ['read', 'write'],
]);
```

OAuth 1 用户可能会使用`Laravel\Socialite\One\User`类进行模拟。
