# 邮箱验证

- [简介](#introduction)
    - [模型准备](#model-preparation)
    - [数据库准备](#database-preparation)
- [路由](#verification-routing)
    - [邮件验证通知](#the-email-verification-notice)
    - [电子邮件验证处理函数](#the-email-verification-handler)
    - [重新发送验证邮件](#resending-the-verification-email)
    - [保护路由](#protecting-routes)
- [定制化](#customization)
- [事件](#events)

<a name="introduction"></a>
## 简介

许多 Web 应用程序要求用户在使用该应用程序之前验证其电子邮件地址。 Laravel提供了方便的内置服务来发送和验证电子邮件验证请求，而不是强迫您为创建的每个应用程序手动重新实现此功能。

> [!NOTE]
> 想快速入门吗？在新的Laravel应用程序中安装[Laravel 应用入门套件](/docs/{{version}}/starter-kits)之一。入门套件将负责构建整个身份验证系统，包括电子邮件验证支持。

<a name="model-preparation"></a>
### 模型准备

在开始之前，请验证您的`App\Models\User`模型是否实现了`Illuminate\Contracts\Auth\MustVerifyEmail`契约：

```php
<?php

namespace App\Models;

use Illuminate\Contracts\Auth\MustVerifyEmail;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

class User extends Authenticatable implements MustVerifyEmail
{
    use Notifiable;

    // ...
}
```

将此界面添加到您的模型后，新注册的用户将自动收到一封包含电子邮件验证链接的电子邮件。这是无缝发生的，因为Laravel自动为`Illuminate\Auth\Events\Registered`事件注册`Illuminate\Auth\Listeners\SendEmailVerificationNotification` [监听器](/docs/{{version}}/events)。

如果您在应用程序中手动实现注册而不是使用[入门套件](/docs/{{version}}/starter-kits)，则应确保在用户注册成功后调度`Illuminate\Auth\Events\Registered`事件：

```php
use Illuminate\Auth\Events\Registered;

event(new Registered($user));
```

<a name="database-preparation"></a>
### 数据库准备

接下来，您的`users`表必须包含`email_verified_at`列来存储验证用户电子邮件地址的日期和时间。通常，这包含在Laravel的默认`0001_01_01_000000_create_users_table.php`数据库迁移中。

<a name="verification-routing"></a>
## 路由

为了正确实施电子邮件验证，需要定义三个路由。首先，需要一个路由来向用户显示通知，要求他们点击注册后Laravel发送给他们的验证电子邮件中的电子邮件验证链接。

其次，需要一个路由来处理用户单击电子邮件中的电子邮件验证链接时生成的请求。

第三，如果用户不小心丢失了第一个验证链接，则需要一个路由来重新发送验证链接。

<a name="the-email-verification-notice"></a>
### 邮件验证通知

如前所述，应定义一个路由，该路由将返回一个视图，指示用户单击注册后Laravel通过电子邮件发送给他们的电子邮件验证链接。当用户尝试访问应用程序的其他部分而不首先验证其电子邮件地址时，将向用户显示此视图。请记住，只要您的`App\Models\User`模型实现`MustVerifyEmail`接口，链接就会自动通过电子邮件发送给用户：

```php
Route::get('/email/verify', function () {
    return view('auth.verify-email');
})->middleware('auth')->name('verification.notice');
```

返回邮件验证通知的路由名称为`verification.notice`。为路由分配这个确切的名称非常重要，因为如果用户尚未验证其电子邮件地址，`verified`中间件[包含在Laravel中](#protecting-routes)将自动重定向到此路由名称。

> [!NOTE]
> 手动实现邮件验证时，需要您自行定义验证通知视图的内容。如果您想要包含所有必要的身份验证和验证视图的脚手架，请查看[Laravel 应用入门套件](/docs/{{version}}/starter-kits)。

<a name="the-email-verification-handler"></a>
### 电子邮件验证处理函数

接下来，我们需要定义一个路由，用于处理用户单击通过电子邮件发送给他们的电子邮件验证链接时生成的请求。该路由应命名为`verification.verify`并分配`auth`和`signed`中间件：

```php
use Illuminate\Foundation\Auth\EmailVerificationRequest;

Route::get('/email/verify/{id}/{hash}', function (EmailVerificationRequest $request) {
    $request->fulfill();

    return redirect('/home');
})->middleware(['auth', 'signed'])->name('verification.verify');
```

在继续之前，让我们仔细看看这条路由。首先，您会注意到我们使用`EmailVerificationRequest`请求类型而不是典型的`Illuminate\Http\Request`实例。 `EmailVerificationRequest`是包含在Laravel中的[表单请求](/docs/{{version}}/validation#form-request-validation)。该请求将自动负责验证请求的`id`和`hash`参数。

接下来我们可以直接调用请求的`fulfill`方法。该方法将调用经过身份验证的用户的`markEmailAsVerified`方法并调度`Illuminate\Auth\Events\Verified`事件。 `markEmailAsVerified`方法可通过`Illuminate\Foundation\Auth\User`基类用于默认的`App\Models\User`模型。用户的电子邮件地址经过验证后，您可以将其重定向到您希望的任何位置。

<a name="resending-the-verification-email"></a>
### 重新发送验证邮件

有时，用户可能会放错或意外删除电子邮件地址验证电子邮件。为了适应这种情况，您可能希望定义一个路由以允许用户请求重新发送验证电子邮件。然后，您可以通过在[审核通知查看](#the-email-verification-notice)内放置一个简单的表单提交按钮来向此路由发出请求：

```php
use Illuminate\Http\Request;

Route::post('/email/verification-notification', function (Request $request) {
    $request->user()->sendEmailVerificationNotification();

    return back()->with('message', 'Verification link sent!');
})->middleware(['auth', 'throttle:6,1'])->name('verification.send');
```

<a name="protecting-routes"></a>
### 保护路由

[路由中间件](/docs/{{version}}/middleware)可用于仅允许经过验证的用户访问给定的路由。 Laravel包含`verified`[中间件别名](/docs/{{version}}/middleware#middleware-aliases)，它是`Illuminate\Auth\Middleware\EnsureEmailIsVerified`中间件类的别名。由于这个别名已经被Laravel自动注册，所以您需要做的就是将`verified`中间件附加到路由定义中。通常，该中间件与`auth`中间件配对：

```php
Route::get('/profile', function () {
    // Only verified users may access this route...
})->middleware(['auth', 'verified']);
```

如果未经验证的用户尝试访问已分配此中间件的路由，则会自动重定向到`verification.notice` [命名路由](/docs/{{version}}/routing#named-routes)。

<a name="customization"></a>
## 定制化

<a name="verification-email-customization"></a>
#### 验证邮件定制

虽然默认的电子邮件验证通知应该满足大多数应用程序的要求，但Laravel允许您自定义电子邮件验证邮件消息的构造方式。

首先，将一个闭包传递给`Illuminate\Auth\Notifications\VerifyEmail`通知提供的`toMailUsing`方法。闭包将接收正在接收通知的可通知模型实例以及用户必须访问以验证其电子邮件地址的签名电子邮件验证 URL。闭包应该返回`Illuminate\Notifications\Messages\MailMessage`的实例。通常，您应该从应用程序的`AppServiceProvider`类的`boot`方法中调用`toMailUsing`方法：

```php
use Illuminate\Auth\Notifications\VerifyEmail;
use Illuminate\Notifications\Messages\MailMessage;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    // ...

    VerifyEmail::toMailUsing(function (object $notifiable, string $url) {
        return (new MailMessage)
            ->subject('Verify Email Address')
            ->line('Click the button below to verify your email address.')
            ->action('Verify Email Address', $url);
    });
}
```

> [!NOTE]
> 了解更多关于邮件通知的信息，请查阅[邮件通知文档](/docs/{{version}}/notifications#mail-notifications)。

<a name="events"></a>
## 事件

使用[Laravel 应用入门套件](/docs/{{version}}/starter-kits)时，Laravel在邮件验证过程中发送`Illuminate\Auth\Events\Verified` [事件](/docs/{{version}}/events)。如果您手动处理应用程序的电子邮件验证，您可能希望在验证完成后手动调度这些事件。
