# 密码重置

- [简介](#introduction)
    - [配置](#configuration)
    - [驱动程序先决条件](#driver-prerequisites)
    - [模型准备](#model-preparation)
    - [配置可信主机](#configuring-trusted-hosts)
- [路由](#routing)
    - [请求密码重置链接](#requesting-the-password-reset-link)
    - [重置密码](#resetting-the-password)
- [删除过期的令牌](#deleting-expired-tokens)
- [定制化](#password-customization)

<a name="introduction"></a>
## 简介

大多数网络应用程序都为用户提供了重置忘记密码的方法。 Laravel提供了发送密码重置链接和安全重置密码的便捷服务，而不是强迫您为创建的每个应用程序手动重新实现此功能。

> [!NOTE]
> 想快速入门吗？在新的Laravel应用程序中安装Laravel [应用入门套件](/docs/{{version}}/starter-kits)。 Laravel的入门套件将负责搭建您的整个身份验证系统，包括重置忘记的密码。

<a name="configuration"></a>
### 配置

您的应用程序的密码重置配置文件存储在`config/auth.php`处。请务必查看此文件中可用的选项。默认情况下，Laravel配置为使用`database`密码重置驱动程序。

密码重置`driver`配置选项定义密码重置数据的存储位置。 Laravel包括两个驱动程序：

<div class="content-list" markdown="1">

- `database`——密码重置数据存储在关系数据库中。
- `cache` - 密码重置数据存储在您的基于缓存的存储之一中。

</div>

<a name="driver-prerequisites"></a>
### 驱动程序先决条件

<a name="database"></a>
#### 数据库

当使用默认的`database`驱动程序时，必须创建一个表来存储应用程序的密码重置令牌。通常，这包含在Laravel的默认`0001_01_01_000000_create_users_table.php`数据库迁移中。

<a name="cache"></a>
#### 缓存

还有一个缓存驱动程序可用于处理密码重置，这不需要专用的数据库表。条目由用户电子邮件地址的 SHA-256 哈希值作为密钥：

```php
'passwords' => [
    'users' => [
        'driver' => 'cache',
        'provider' => 'users',
        'store' => 'passwords', // Optional...
        'expire' => 60,
        'throttle' => 60,
    ],
],
```

为了防止调用`artisan cache:clear`刷新您的密码重置数据，您可以选择使用`store`配置键指定一个单独的缓存存储。该值应对应于您在`config/cache.php`配置值中配置的存储后端。

<a name="model-preparation"></a>
### 模型准备

在使用Laravel的密码重置功能之前，您的应用程序的`App\Models\User`模型必须使用`Illuminate\Notifications\Notifiable`trait。通常，此trait已包含在使用新Laravel应用程序创建的默认`App\Models\User`模型中。

接下来，验证您的`App\Models\User`模型是否实现`Illuminate\Contracts\Auth\CanResetPassword`契约。框架中包含的`App\Models\User`模型已经实现了该接口，并使用`Illuminate\Auth\Passwords\CanResetPassword`trait来包含实现该接口所需的方法。

<a name="configuring-trusted-hosts"></a>
### 配置可信主机

默认情况下，Laravel将响应它收到的所有请求，无论 HTTP 请求的`Host`标头的内容如何。此外，在 Web 请求期间生成应用程序的绝对 URL 时，将使用`Host`标头的值。

通常，您应该将 Web 服务器（例如 Nginx 或 Apache）配置为仅向与给定主机名匹配的应用程序发送请求。然而，如果您没有能力直接定制您的网络服务器，并且需要指示Laravel只响应某些主机名，您可以通过在应用程序的`bootstrap/app.php`文件中使用`trustHosts`中间件方法来实现。当您的应用程序提供密码重置功能时，这一点尤其重要。

要了解更多关于此中间件的方法，请查阅[TrustHosts 中间件文档](/docs/{{version}}/requests#configuring-trusted-hosts)。

<a name="routing"></a>
## 路由

为了正确实现对允许用户重置密码的支持，我们需要定义多个路由。首先，我们需要一对路由来处理允许用户通过其电子邮件地址请求密码重置链接。其次，一旦用户访问通过电子邮件发送给他们的密码重置链接并完成密码重置表单，我们将需要一对路由来处理实际重置密码。

<a name="requesting-the-password-reset-link"></a>
### 请求密码重置链接

<a name="the-password-reset-link-request-form"></a>
#### 密码重置链接申请表

首先，我们将定义请求密码重置链接所需的路由。首先，我们将定义一个返回带有密码重置链接请求表单的视图的路由：

```php
Route::get('/forgot-password', function () {
    return view('auth.forgot-password');
})->middleware('guest')->name('password.request');
```

此路由返回的视图应该有一个包含`email`字段的表单，该字段将允许用户请求给定电子邮件地址的密码重置链接。

<a name="password-reset-link-handling-the-form-submission"></a>
#### 处理表单提交

接下来，我们将定义一个处理“忘记密码”视图中的表单提交请求的路由。该路由将负责验证电子邮件地址并向相应用户发送密码重置请求：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Password;

Route::post('/forgot-password', function (Request $request) {
    $request->validate(['email' => 'required|email']);

    $status = Password::sendResetLink(
        $request->only('email')
    );

    return $status === Password::ResetLinkSent
        ? back()->with(['status' => __($status)])
        : back()->withErrors(['email' => __($status)]);
})->middleware('guest')->name('password.email');
```

在继续之前，让我们更详细地研究一下这条路由。首先，验证请求的`email`属性。接下来，我们将使用Laravel的内置“密码代理”（通过`Password`门面）向用户发送密码重置链接。密码代理将负责通过给定字段（在本例中为电子邮件地址）检索用户，并通过Laravel的内置[通知系统](/docs/{{version}}/notifications)向用户发送密码重置链接。

`sendResetLink`方法返回一个“状态”slug。该状态可以使用Laravel的[本地化](/docs/{{version}}/localization)助手来翻译，以便向用户显示关于其请求状态的用户友好消息。密码重置状态的翻译由您的应用程序的`lang/{lang}/passwords.php`语言文件决定。状态段的每个可能值的条目位于`passwords`语言文件中。

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

您可能想知道当调用`Password`门面的`sendResetLink`方法时，Laravel如何知道如何从应用程序的数据库中检索用户记录。 Laravel密码代理利用您的身份验证系统的“用户提供者”来检索数据库记录。密码代理使用的用户提供程序在`config/auth.php`配置文件的`passwords`配置数组中配置。要了解有关编写自定义用户提供程序的更多信息，请参阅[认证文件](/docs/{{version}}/authentication#adding-custom-user-providers)。

> [!NOTE]
> 手动重置密码时，需要您自己定义视图和路由的内容。如果您想要包含所有必要的身份验证和验证逻辑的脚手架，请查看[Laravel 应用入门套件](/docs/{{version}}/starter-kits)。

<a name="resetting-the-password"></a>
### 重置密码

<a name="the-password-reset-form"></a>
#### 密码重置表单

接下来，我们将定义一旦用户单击通过电子邮件发送给他们的密码重置链接并提供新密码后实际重置密码所需的路由。首先，让我们定义显示用户单击重置密码链接时显示的重置密码表单的路由。该路由会收到一个`token`参数，我们稍后将使用该参数来验证密码重置请求：

```php
Route::get('/reset-password/{token}', function (string $token) {
    return view('auth.reset-password', ['token' => $token]);
})->middleware('guest')->name('password.reset');
```

该路由返回的视图应显示一个包含`email`字段、`password`字段、`password_confirmation`字段和隐藏`token`字段的表单，该字段应包含我们的路由收到的秘密`$token`的值。

<a name="password-reset-handling-the-form-submission"></a>
#### 处理表单提交

当然，我们需要定义一个路由来实际处理密码重置表单提交。该路由将负责验证传入请求并更新数据库中的用户密码：

```php
use App\Models\User;
use Illuminate\Auth\Events\PasswordReset;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Password;
use Illuminate\Support\Str;

Route::post('/reset-password', function (Request $request) {
    $request->validate([
        'token' => 'required',
        'email' => 'required|email',
        'password' => 'required|min:8|confirmed',
    ]);

    $status = Password::reset(
        $request->only('email', 'password', 'password_confirmation', 'token'),
        function (User $user, string $password) {
            $user->forceFill([
                'password' => Hash::make($password)
            ])->setRememberToken(Str::random(60));

            $user->save();

            event(new PasswordReset($user));
        }
    );

    return $status === Password::PasswordReset
        ? redirect()->route('login')->with('status', __($status))
        : back()->withErrors(['email' => [__($status)]]);
})->middleware('guest')->name('password.update');
```

在继续之前，让我们更详细地研究一下这条路由。首先，验证请求的`token`、`email`和`password`属性。接下来，我们将使用Laravel的内置“密码代理”（通过`Password`门面）来验证密码重置请求凭证。

如果提供给密码代理的令牌、电子邮件地址和密码有效，则将调用传递给`reset`方法的闭包。在此闭包中，接收用户实例和提供给密码重置表单的纯文本密码，我们可以更新数据库中的用户密码。

`reset`方法返回一个“状态”slug。该状态可以使用Laravel的[本地化](/docs/{{version}}/localization)助手来翻译，以便向用户显示关于其请求状态的用户友好消息。密码重置状态的翻译由您的应用程序的`lang/{lang}/passwords.php`语言文件决定。状态段的每个可能值的条目位于`passwords`语言文件中。如果您的应用程序不包含`lang`目录，您可以使用`lang:publish` Artisan命令创建它。

在继续之前，您可能想知道在调用`Password`门面的`reset`方法时，Laravel如何知道如何从应用程序的数据库中检索用户记录。 Laravel密码代理利用您的身份验证系统的“用户提供者”来检索数据库记录。密码代理使用的用户提供程序在`config/auth.php`配置文件的`passwords`配置数组中配置。要了解有关编写自定义用户提供程序的更多信息，请参阅[认证文件](/docs/{{version}}/authentication#adding-custom-user-providers)。

<a name="deleting-expired-tokens"></a>
## 删除过期的令牌

如果您使用`database`驱动程序，已过期的密码重置令牌仍将存在于您的数据库中。不过，您可以使用`auth:clear-resets` Artisan命令轻松删除这些记录：

```shell
php artisan auth:clear-resets
```

如果您想自动化此过程，请考虑将命令添加到应用程序的[调度程序](/docs/{{version}}/scheduling)：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('auth:clear-resets')->everyFifteenMinutes();
```

<a name="password-customization"></a>
## 定制化

<a name="reset-link-customization"></a>
#### 重置链接自定义

您可以使用`ResetPassword`通知类提供的`createUrlUsing`方法自定义密码重置链接URL。此方法接受一个闭包，该闭包接收正在接收通知的用户实例以及密码重置链接令牌。通常，您应该从应用程序的`AppServiceProvider`的`boot`方法中调用此方法：

```php
use App\Models\User;
use Illuminate\Auth\Notifications\ResetPassword;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    ResetPassword::createUrlUsing(function (User $user, string $token) {
        return 'https://example.com/reset-password?token='.$token;
    });
}
```

<a name="reset-email-customization"></a>
#### 重置电子邮件自定义

您可以轻松修改用于向用户发送密码重置链接的通知类。首先，覆盖`App\Models\User`模型上的`sendPasswordResetNotification`方法。在此方法中，您可以使用您自己创建的任何[通知类](/docs/{{version}}/notifications)来发送通知。密码重置`$token`是该方法接收的第一个参数。您可以使用此`$token`构建您选择的密码重置 URL 并向用户发送通知：

```php
use App\Notifications\ResetPasswordNotification;

/**
 * Send a password reset notification to the user.
 *
 * @param  string  $token
 */
public function sendPasswordResetNotification($token): void
{
    $url = 'https://example.com/reset-password?token='.$token;

    $this->notify(new ResetPasswordNotification($url));
}
```
