# 通知

- [简介](#introduction)
- [生成通知](#generating-notifications)
- [发送通知](#sending-notifications)
    - [使用需通知的trait](#using-the-notifiable-trait)
    - [使用通知门面](#using-the-notification-facade)
    - [指定交付渠道](#specifying-delivery-channels)
    - [排队通知](#queueing-notifications)
    - [按需通知](#on-demand-notifications)
- [邮件通知](#mail-notifications)
    - [格式化邮件消息](#formatting-mail-messages)
    - [自定义发送者](#customizing-the-sender)
    - [自定义收件人](#customizing-the-recipient)
    - [自定义主题](#customizing-the-subject)
    - [自定义邮件程序](#customizing-the-mailer)
    - [自定义模板](#customizing-the-templates)
    - [附件](#mail-attachments)
    - [添加标签和元数据](#adding-tags-metadata)
    - [自定义Symfony消息](#customizing-the-symfony-message)
    - [使用可邮寄物品](#using-mailables)
    - [预览邮件通知](#previewing-mail-notifications)
- [Markdown 邮件通知](#markdown-mail-notifications)
    - [生成消息](#generating-the-message)
    - [写消息](#writing-the-message)
    - [定制组件](#customizing-the-components)
- [数据库通知](#database-notifications)
    - [先决条件](#database-prerequisites)
    - [格式化数据库通知](#formatting-database-notifications)
    - [访问通知](#accessing-the-notifications)
    - [将通知标记为已读](#marking-notifications-as-read)
- [广播通知](#broadcast-notifications)
    - [先决条件](#broadcast-prerequisites)
    - [设置广播通知的格式](#formatting-broadcast-notifications)
    - [监听通知](#listening-for-notifications)
- [短信通知](#sms-notifications)
    - [先决条件](#sms-prerequisites)
    - [设置短信通知格式](#formatting-sms-notifications)
    - [自定义“发件人”号码](#customizing-the-from-number)
    - [添加客户参考](#adding-a-client-reference)
    - [路由短信通知](#routing-sms-notifications)
- [Slack通知](#slack-notifications)
    - [先决条件](#slack-prerequisites)
    - [设置 Slack 通知的格式](#formatting-slack-notifications)
    - [Slack互动](#slack-interactivity)
    - [路由 Slack 通知](#routing-slack-notifications)
    - [通知外部 Slack 工作区](#notifying-external-slack-workspaces)
- [本地化通知](#localizing-notifications)
- [测试](#testing)
- [通知事件](#notification-events)
- [自定义频道](#custom-channels)

<a name="introduction"></a>
## 简介

除了支持[发送电子邮件](/docs/{{version}}/mail)之外，Laravel还支持通过多种传递渠道发送通知，包括电子邮件、短信（通过[沃纳奇](https://www.vonage.com/communications-apis/)，以前称为 Nexmo）和[Slack](https://slack.com)。此外，还创建了多种[社区建立的通知渠道](https://laravel-notification-channels.com/about/#suggesting-a-new-channel)来通过数十种不同的渠道发送通知！通知也可能存储在数据库中，以便它们可以显示在您的 Web 界面中。

通常，通知应该是简短的信息性消息，通知用户应用程序中发生的事情。例如，如果您正在编写计费应用程序，您可以通过电子邮件和 SMS 渠道向用户发送“发票已付”通知。

<a name="generating-notifications"></a>
## 生成通知

在Laravel中，每个通知都由一个类表示，该类通常存储在`app/Notifications`目录中。如果您在应用程序中没有看到此目录，请不要担心 - 当您运行`make:notification` Artisan命令时，它将为您创建：

```shell
php artisan make:notification InvoicePaid
```

该命令将在您的`app/Notifications`目录中放置一个新的通知类。每个通知类包含一个`via`方法和可变数量的消息构建方法，例如`toMail`或`toDatabase`，它们将通知转换为为该特定渠道定制的消息。

<a name="sending-notifications"></a>
## 发送通知

<a name="using-the-notifiable-trait"></a>
### 使用需通知的trait

通知可以通过两种方式发送：使用`Notifiable`trait的`notify`方法或使用`Notification` [门面](/docs/{{version}}/facades)方法。默认情况下，`Notifiable`trait包含在应用程序的`App\Models\User`模型中：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

class User extends Authenticatable
{
    use Notifiable;
}
```

该trait提供的`notify`方法期望接收一个通知实例：

```php
use App\Notifications\InvoicePaid;

$user->notify(new InvoicePaid($invoice));
```

> [!NOTE]
> 请记住，您可以在任何模型上使用`Notifiable`trait。您不仅限于将其包含在您的`User`模型中。

<a name="using-the-notification-facade"></a>
### 使用通知门面

或者，您也可以通过`Notification` [门面](/docs/{{version}}/facades)发送通知。当您需要向多个可通知实体（例如用户集合）发送通知时，此方法非常有用。要使用门面发送通知，请将所有可通知实体和通知实例传递给`send`方法：

```php
use Illuminate\Support\Facades\Notification;

Notification::send($users, new InvoicePaid($invoice));
```

您也可以使用`sendNow`方式立即发送通知。即使通知实现了`ShouldQueue`接口，该方法也会立即发送通知：

```php
Notification::sendNow($developers, new DeploymentCompleted($deployment));
```

<a name="specifying-delivery-channels"></a>
### 指定交付渠道

每个通知类都有一个`via`方法，用于确定通知将通过哪些渠道传递。通知可以通过`mail`、`database`、`broadcast`、`vonage`、`slack`通道发送。

> [!NOTE]
> 如果您想使用其他传递渠道，例如 Telegram 或 Pusher，请查看社区驱动的[Laravel 通知渠道网站](http://laravel-notification-channels.com)。

`via`方法接收`$notifiable`实例，该实例将是通知发送到的类的实例。您可以使用`$notifiable`来决定通知应该通过哪些渠道发送：

```php
/**
 * Get the notification's delivery channels.
 *
 * @return array<int, string>
 */
public function via(object $notifiable): array
{
    return $notifiable->prefers_sms ? ['vonage'] : ['mail', 'database'];
}
```

<a name="queueing-notifications"></a>
### 排队通知

> [!WARNING]
> 在排队通知之前，您应该配置您的队列和[开始一个工作进程](/docs/{{version}}/queues#running-the-queue-worker)。

发送通知可能需要一些时间，特别是当通道需要进行外部 API 调用来传递通知时。为了加快应用程序的响应时间，请通过将`ShouldQueue`接口和`Queueable`trait添加到您的类中来让您的通知排队。使用`make:notification`命令生成的所有通知已经导入了接口和trait，因此您可以立即将它们添加到您的通知类中：

```php
<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;

class InvoicePaid extends Notification implements ShouldQueue
{
    use Queueable;

    // ...
}
```

一旦`ShouldQueue`接口添加到您的通知中，您就可以像平常一样发送通知了。 Laravel将检测类上的`ShouldQueue`接口并自动对通知的传递进行排队：

```php
$user->notify(new InvoicePaid($invoice));
```

对通知进行排队时，将为每个收件人和渠道组合创建一个队列任务。例如，如果您的通知有三个收件人和两个通道，则六个任务将被分派到队列中。

<a name="delaying-notifications"></a>
#### 延迟通知

如果您想延迟通知的发送，您可以将`delay`方法链接到您的通知实例上：

```php
$delay = now()->plus(minutes: 10);

$user->notify((new InvoicePaid($invoice))->delay($delay));
```

您可以向`delay`方法传递一个数组来指定特定通道的延迟量：

```php
$user->notify((new InvoicePaid($invoice))->delay([
    'mail' => now()->plus(minutes: 5),
    'sms' => now()->plus(minutes: 10),
]));
```

或者，您可以在通知类本身上定义一个`withDelay`方法。 `withDelay`方法应该返回一个通道名称和延迟值的数组：

```php
/**
 * Determine the notification's delivery delay.
 *
 * @return array<string, \Illuminate\Support\Carbon>
 */
public function withDelay(object $notifiable): array
{
    return [
        'mail' => now()->plus(minutes: 5),
        'sms' => now()->plus(minutes: 10),
    ];
}
```

<a name="customizing-the-notification-queue-connection"></a>
#### 自定义通知队列连接

默认情况下，排队通知将使用应用程序的默认队列连接进行排队。如果您想指定用于特定通知的不同连接，您可以从通知的构造函数中调用`onConnection`方法：

```php
<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;

class InvoicePaid extends Notification implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new notification instance.
     */
    public function __construct()
    {
        $this->onConnection('redis');
    }
}
```

或者，如果您想指定通知支持的每个通知通道应使用的特定队列连接，您可以在通知上定义一个`viaConnections`方法。此方法应返回通道名称/队列连接名称对的数组：

```php
/**
 * Determine which connections should be used for each notification channel.
 *
 * @return array<string, string>
 */
public function viaConnections(): array
{
    return [
        'mail' => 'redis',
        'database' => 'sync',
    ];
}
```

<a name="customizing-notification-channel-queues"></a>
#### 自定义通知通道队列

如果您想为通知支持的每个通知通道指定一个特定的队列，您可以在通知上定义一个`viaQueues`方法。此方法应返回通道名称/队列名称对的数组：

```php
/**
 * Determine which queues should be used for each notification channel.
 *
 * @return array<string, string>
 */
public function viaQueues(): array
{
    return [
        'mail' => 'mail-queue',
        'slack' => 'slack-queue',
    ];
}
```

<a name="customizing-queued-notification-job-properties"></a>
#### 自定义排队通知任务属性

您可以通过在通知类上定义队列属性来自定义底层队列任务的行为。这些属性将由发送通知的队列任务继承：

```php
<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;
use Illuminate\Queue\Attributes\FailOnTimeout;
use Illuminate\Queue\Attributes\MaxExceptions;
use Illuminate\Queue\Attributes\Timeout;
use Illuminate\Queue\Attributes\Tries;

#[Tries(5)]
#[Timeout(120)]
#[MaxExceptions(3)]
#[FailOnTimeout]
class InvoicePaid extends Notification implements ShouldQueue
{
    use Queueable;

    // ...
}
```

如果您想通过[加密](/docs/{{version}}/encryption)确保队列通知数据的隐私性和完整性，请将`ShouldBeEncrypted`接口添加到您的通知类中：

```php
<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldBeEncrypted;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;

class InvoicePaid extends Notification implements ShouldQueue, ShouldBeEncrypted
{
    use Queueable;

    // ...
}
```

除了直接在通知类上定义这些属性之外，您还可以定义`RetryFor`属性或定义`backoff`和`retryUntil`方法来指定排队通知任务的退避策略和重试超时：

```php
use DateTime;

/**
 * Calculate the number of seconds to wait before retrying the notification.
 */
public function backoff(): int
{
    return 3;
}

/**
 * Determine the time at which the notification should timeout.
 */
public function retryUntil(): DateTime
{
    return now()->plus(minutes: 5);
}
```

> [!NOTE]
> 有关这些任务属性和方法的更多信息，请查看[队列任务](/docs/{{version}}/queues#max-job-attempts-and-timeout)上的文档。

<a name="queued-notification-middleware"></a>
#### 排队通知中间件

排队通知可以定义中间件[就像队列任务一样](/docs/{{version}}/queues#job-middleware)。首先，在您的通知类上定义一个`middleware`方法。 `middleware`方法将接收`$notifiable`和`$channel`变量，这些变量允许您根据通知的目的地自定义返回的中间件：

```php
use Illuminate\Queue\Middleware\RateLimited;

/**
 * Get the middleware the notification job should pass through.
 *
 * @return array<int, object>
 */
public function middleware(object $notifiable, string $channel)
{
    return match ($channel) {
        'mail' => [new RateLimited('postmark')],
        'slack' => [new RateLimited('slack')],
        default => [],
    };
}
```

<a name="queued-notifications-and-database-transactions"></a>
#### 排队通知和数据库事务

当在数据库事务内调度排队通知时，它们可能会在数据库事务提交之前由队列处理。发生这种情况时，您在数据库事务期间对模型或数据库记录所做的任何更新可能尚未反映在数据库中。此外，在事务中创建的任何模型或数据库记录可能不存在于数据库中。如果您的通知依赖于这些模型，则在处理发送排队通知的任务时可能会发生意外错误。

如果您的队列连接的`after_commit`配置选项设置为`false`，您仍然可以在发送通知时调用`afterCommit`方法来指示在所有打开的数据库事务提交后应调度特定的排队通知：

```php
use App\Notifications\InvoicePaid;

$user->notify((new InvoicePaid($invoice))->afterCommit());
```

或者，您可以从通知的构造函数中调用`afterCommit`方法：

```php
<?php

namespace App\Notifications;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;

class InvoicePaid extends Notification implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new notification instance.
     */
    public function __construct()
    {
        $this->afterCommit();
    }
}
```

> [!NOTE]
> 要了解有关解决这些问题的更多信息，请查看有关[队列任务和数据库事务](/docs/{{version}}/queues#jobs-and-database-transactions)的文档。

<a name="determining-if-the-queued-notification-should-be-sent"></a>
#### 确定是否应发送排队通知

在为队列分派排队通知以进行后台处理后，队列工作进程通常会接受该通知并将其发送给其预期接收者。

但是，如果您想在队列工作器处理完队列通知后最终确定是否应该发送队列通知，您可以在通知类上定义一个`shouldSend`方法。如果该方法返回`false`，则不会发送通知：

```php
/**
 * Determine if the notification should be sent.
 */
public function shouldSend(object $notifiable, string $channel): bool
{
    return $this->invoice->isPaid();
}
```

<a name="after-sending-notifications"></a>
#### 发送通知后

如果你想在通知发送后执行代码，你可以在通知类上定义一个`afterSending`方法。此方法将接收可通知实体、通道名称以及来自通道的响应：

```php
/**
 * Handle the notification after it has been sent.
 */
public function afterSending(object $notifiable, string $channel, mixed $response): void
{
    // ...
}
```

<a name="on-demand-notifications"></a>
### 按需通知

有时，您可能需要向未存储为应用程序“用户”的人员发送通知。使用`Notification`门面的`route`方法，您可以在发送通知之前指定临时通知路由信息：

```php
use Illuminate\Broadcasting\Channel;
use Illuminate\Support\Facades\Notification;

Notification::route('mail', 'taylor@example.com')
    ->route('vonage', '5555555555')
    ->route('slack', '#slack-channel')
    ->route('broadcast', [new Channel('channel-name')])
    ->notify(new InvoicePaid($invoice));
```

如果您想在向`mail`路由发送点播通知时提供收件人姓名，您可以提供一个数组，其中包含电子邮件地址作为键，名称作为数组中第一个元素的值：

```php
Notification::route('mail', [
    'barrett@example.com' => 'Barrett Blair',
])->notify(new InvoicePaid($invoice));
```

使用`routes`方法，您可以一次为多个通知渠道提供临时路由信息：

```php
Notification::routes([
    'mail' => ['barrett@example.com' => 'Barrett Blair'],
    'vonage' => '5555555555',
])->notify(new InvoicePaid($invoice));
```

<a name="mail-notifications"></a>
## 邮件通知

<a name="formatting-mail-messages"></a>
### 格式化邮件消息

如果通知支持以电子邮件形式发送，则应在通知类上定义`toMail`方法。此方法将接收`$notifiable`实体并应返回`Illuminate\Notifications\Messages\MailMessage`实例。

`MailMessage`类包含一些简单的方法来帮助您构建事务性电子邮件。邮件消息可能包含文本行以及“号召性用语”。我们来看一个例子`toMail`方法：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    $url = url('/invoice/'.$this->invoice->id);

    return (new MailMessage)
        ->greeting('Hello!')
        ->line('One of your invoices has been paid!')
        ->lineIf($this->amount > 0, "Amount paid: {$this->amount}")
        ->action('View Invoice', $url)
        ->line('Thank you for using our application!');
}
```

> [!NOTE]
> 请注意，我们在`toMail`方法中使用`$this->invoice->id`。您可以将通知生成消息所需的任何数据传递到通知的构造函数中。

在此示例中，我们注册一条问候语、一行文本、号召性用语，然后是另一行文本。 `MailMessage`对象提供的这些方法使得格式化小型事务性电子邮件变得简单而快速。然后，邮件通道会将消息组件转换为带有纯文本副本的精美、响应式 HTML 电子邮件模板。以下是`mail`通道生成的电子邮件示例：

<img src="https://laravel.com/img/docs/notification-example-2.png">

> [!NOTE]
> 发送邮件通知时，请务必在`config/app.php`配置文件中设置`name`配置选项。该值将用在邮件通知消息的页眉和页脚中。

<a name="error-messages"></a>
#### 错误信息

某些通知会通知用户错误，例如发票付款失败。您可以在构建邮件时调用`error`方法来指示邮件消息有错误。当在邮件消息上使用`error`方法时，号召性用语按钮将变为红色而不是黑色：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->error()
        ->subject('Invoice Payment Failed')
        ->line('...');
}
```

<a name="other-mail-notification-formatting-options"></a>
#### 其他邮件通知格式选项

您可以使用`view`方法来指定用于呈现通知电子邮件的自定义模板，而不是在通知类中定义文本“行”：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)->view(
        'mail.invoice.paid', ['invoice' => $this->invoice]
    );
}
```

您可以通过将视图名称作为数组的第二个元素传递给`view`方法来指定邮件消息的纯文本视图：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)->view(
        ['mail.invoice.paid', 'mail.invoice.paid-text'],
        ['invoice' => $this->invoice]
    );
}
```

或者，如果您的消息只有纯文本视图，您可以使用`text`方法：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)->text(
        'mail.invoice.paid-text', ['invoice' => $this->invoice]
    );
}
```

<a name="customizing-the-sender"></a>
### 自定义发送者

默认情况下，邮件的发件人/发件人地址在`config/mail.php`配置文件中定义。但是，您可以使用`from`方法指定特定通知的发件人地址：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->from('barrett@example.com', 'Barrett Blair')
        ->line('...');
}
```

<a name="customizing-the-recipient"></a>
### 自定义收件人

当通过`mail`通道发送通知时，通知系统会自动在您的通知实体上查找`email`属性。您可以通过在通知实体上定义`routeNotificationForMail`方法来自定义用于发送通知的电子邮件地址：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Notifications\Notification;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * Route notifications for the mail channel.
     *
     * @return  array<string, string>|string
     */
    public function routeNotificationForMail(Notification $notification): array|string
    {
        // Return email address only...
        return $this->email_address;

        // Return email address and name...
        return [$this->email_address => $this->name];
    }
}
```

<a name="customizing-the-subject"></a>
### 自定义主题

默认情况下，电子邮件的主题是格式为“标题大小写”的通知的类名称。因此，如果您的通知类别名为`InvoicePaid`，则电子邮件的主题将为`Invoice Paid`。如果您想为消息指定不同的主题，您可以在构建消息时调用`subject`方法：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->subject('Notification Subject')
        ->line('...');
}
```

<a name="customizing-the-mailer"></a>
### 自定义邮件程序

默认情况下，电子邮件通知将使用`config/mail.php`配置文件中定义的默认邮件程序发送。但是，您可以在构建消息时通过调用`mailer`方法在运行时指定不同的邮件程序：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->mailer('postmark')
        ->line('...');
}
```

<a name="customizing-the-templates"></a>
### 自定义模板

您可以通过发布通知包的资源来修改邮件通知使用的 HTML 和纯文本模板。运行该命令后，邮件通知模板将位于`resources/views/vendor/notifications`目录下：

```shell
php artisan vendor:publish --tag=laravel-notifications
```

<a name="mail-attachments"></a>
### 附件

要向电子邮件通知添加附件，请在构建消息时使用`attach`方法。 `attach`方法接受文件的绝对路径作为其第一个参数：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->greeting('Hello!')
        ->attach('/path/to/file');
}
```

> [!NOTE]
> 通知邮件消息提供的`attach`方法也接受[可附着的物体](/docs/{{version}}/mail#attachable-objects)。更多内容请查阅综合[可附加对象文档](/docs/{{version}}/mail#attachable-objects)。

当将文件附加到消息时，您还可以通过将`array`作为第二个参数传递给`attach`方法来指定显示名称和/或MIME类型：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->greeting('Hello!')
        ->attach('/path/to/file', [
            'as' => 'name.pdf',
            'mime' => 'application/pdf',
        ]);
}
```

必要时，可以使用`attachMany`方法将多个文件附加到一条消息中：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->greeting('Hello!')
        ->attachMany([
            '/path/to/forge.svg',
            '/path/to/vapor.svg' => [
                'as' => 'Logo.svg',
                'mime' => 'image/svg+xml',
            ],
        ]);
}
```

您可以使用`attachFromStorageDisk`方法附加存在于特定[文件系统盘](/docs/{{version}}/filesystem)上的文件。此方法接受磁盘名称和该磁盘上文件的路径：

```php
use App\Mail\InvoicePaid as InvoicePaidMailable;

/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): Mailable
{
    return (new InvoicePaidMailable($this->invoice))
        ->to($notifiable->email)
        ->attachFromStorageDisk('s3', '/path/to/file', 'invoice.pdf', [
            'mime' => 'application/pdf',
        ]);
}
```

<a name="raw-data-attachments"></a>
#### 原始数据附件

`attachData`方法可用于附加原始字节字符串作为附件。调用`attachData`方法时，您应该提供应分配给附件的文件名：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->greeting('Hello!')
        ->attachData($this->pdf, 'name.pdf', [
            'mime' => 'application/pdf',
        ]);
}
```

<a name="adding-tags-metadata"></a>
### 添加标签和元数据

某些第三方电子邮件提供商（例如 Mailgun 和 Postmark）支持消息“标签”和“元数据”，它们可用于对应用程序发送的电子邮件进行分组和跟踪。您可以通过`tag`和`metadata`方法向电子邮件添加标签和元数据：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->greeting('Comment Upvoted!')
        ->tag('upvote')
        ->metadata('comment_id', $this->comment->id);
}
```

如果您的应用程序使用 Mailgun 驱动程序，您可以查阅 Mailgun 的文档以获取有关[标签](https://documentation.mailgun.com/docs/mailgun/user-manual/tracking-messages/#tags)和[元数据](https://documentation.mailgun.com/docs/mailgun/user-manual/sending-messages/#attaching-metadata-to-messages)的更多信息。同样，也可以查阅 Postmark 文档以获取有关其支持[标签](https://postmarkapp.com/blog/tags-support-for-smtp)和[元数据](https://postmarkapp.com/support/article/1125-custom-metadata-faq)的更多信息。

如果您的应用程序使用 Amazon SES 发送电子邮件，您应该使用`metadata`方法将[SES“标签”](https://docs.aws.amazon.com/ses/latest/APIReference/API_MessageTag.html)附加到消息中。

<a name="customizing-the-symfony-message"></a>
### 自定义Symfony消息

`MailMessage`类的`withSymfonyMessage`方法允许您注册一个闭包，在发送消息之前将使用SymfonyMessage实例调用该闭包。这使您有机会在传递消息之前深度自定义消息：

```php
use Symfony\Component\Mime\Email;

/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->withSymfonyMessage(function (Email $message) {
            $message->getHeaders()->addTextHeader(
                'Custom-Header', 'Header Value'
            );
        });
}
```

<a name="using-mailables"></a>
### 使用可邮寄物品

如果需要，您可以从通知的`toMail`方法返回完整的[可邮寄物品](/docs/{{version}}/mail)。当返回`Mailable`而不是`MailMessage`时，您需要使用可邮寄对象的`to`方法指定消息收件人：

```php
use App\Mail\InvoicePaid as InvoicePaidMailable;
use Illuminate\Mail\Mailable;

/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): Mailable
{
    return (new InvoicePaidMailable($this->invoice))
        ->to($notifiable->email);
}
```

<a name="mailables-and-on-demand-notifications"></a>
#### 可邮寄和按需通知

如果您发送[按需通知](#on-demand-notifications)，则给予`toMail`方法的`$notifiable`实例将是`Illuminate\Notifications\AnonymousNotifiable`的实例，它提供`routeNotificationFor`方法，可用于检索应将按需通知发送到的电子邮件地址：

```php
use App\Mail\InvoicePaid as InvoicePaidMailable;
use Illuminate\Notifications\AnonymousNotifiable;
use Illuminate\Mail\Mailable;

/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): Mailable
{
    $address = $notifiable instanceof AnonymousNotifiable
        ? $notifiable->routeNotificationFor('mail')
        : $notifiable->email;

    return (new InvoicePaidMailable($this->invoice))
        ->to($address);
}
```

<a name="previewing-mail-notifications"></a>
### 预览邮件通知

在设计邮件通知模板时，可以像典型的Blade模板一样在浏览器中快速预览渲染的邮件消息，非常方便。因此，Laravel允许您直接从路由闭合或控制器返回由邮件通知生成的任何邮件消息。当返回`MailMessage`时，它将被渲染并显示在浏览器中，让您可以快速预览其设计，而无需将其发送到实际的电子邮件地址：

```php
use App\Models\Invoice;
use App\Notifications\InvoicePaid;

Route::get('/notification', function () {
    $invoice = Invoice::find(1);

    return (new InvoicePaid($invoice))
        ->toMail($invoice->user);
});
```

<a name="markdown-mail-notifications"></a>
## Markdown 邮件通知

Markdown 邮件通知允许您利用预先构建的邮件通知模板，同时让您更自由地编写更长的自定义消息。由于消息是用 Markdown 编写的，Laravel能够为消息呈现漂亮、响应式的 HTML 模板，同时还自动生成纯文本副本。

<a name="generating-the-message"></a>
### 生成消息

要生成具有相应 Markdown 模板的通知，可以使用`make:notification` Artisan命令中的`--markdown`选项：

```shell
php artisan make:notification InvoicePaid --markdown=mail.invoice.paid
```

与所有其他邮件通知一样，使用 Markdown 模板的通知应在其通知类上定义`toMail`方法。但是，不要使用`line`和`action`方法来构造通知，而是使用`markdown`方法来指定应使用的 Markdown 模板的名称。您希望提供给模板的数据数组可以作为该方法的第二个参数传递：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    $url = url('/invoice/'.$this->invoice->id);

    return (new MailMessage)
        ->subject('Invoice Paid')
        ->markdown('mail.invoice.paid', ['url' => $url]);
}
```

<a name="writing-the-message"></a>
### 写消息

Markdown 邮件通知使用Blade组件和 Markdown 语法的组合，使您可以轻松构建通知，同时利用Laravel预先制作的通知组件：

```blade
<x-mail::message>
# Invoice Paid

Your invoice has been paid!

<x-mail::button :url="$url">
View Invoice
</x-mail::button>

Thanks,<br>
{{ config('app.name') }}
</x-mail::message>
```

> [!NOTE]
> 编写 Markdown 电子邮件时不要使用过多的缩进。根据 Markdown 标准，Markdown 解析器会将缩进的内容呈现为代码块。

<a name="button-component"></a>
#### 按钮组件

按钮组件呈现居中的按钮链接。该组件接受两个参数，一个`url`和一个可选的`color`。支持的颜色有`primary`、`green`、`red`。您可以根据需要向通知添加任意数量的按钮组件：

```blade
<x-mail::button :url="$url" color="green">
View Invoice
</x-mail::button>
```

<a name="panel-component"></a>
#### 面板组件

面板组件在面板中呈现给定的文本块，该面板的背景颜色与通知的其余部分略有不同。这允许您将注意力吸引到给定的文本块：

```blade
<x-mail::panel>
This is the panel content.
</x-mail::panel>
```

<a name="table-component"></a>
#### 表组件

表格组件允许您将 Markdown 表格转换为 HTML 表格。该组件接受 Markdown 表格作为其内容。使用默认的 Markdown 表格对齐语法支持表格列对齐：

```blade
<x-mail::table>
| Laravel       | Table         | Example       |
| ------------- | :-----------: | ------------: |
| Col 2 is      | Centered      | $10           |
| Col 3 is      | Right-Aligned | $20           |
</x-mail::table>
```

<a name="customizing-the-components"></a>
### 定制组件

您可以将所有 Markdown 通知组件导出到您自己的应用程序中进行自定义。导出组件，使用`vendor:publish` Artisan命令发布`laravel-mail`资源标签：

```shell
php artisan vendor:publish --tag=laravel-mail
```

该命令会将Markdown邮件组件发布到`resources/views/vendor/mail`目录下。 `mail`目录将包含`html`和`text`目录，每个目录都包含每个可用组件的各自表示。您可以根据自己的喜好自由定制这些组件。

<a name="customizing-the-css"></a>
#### 自定义 CSS

导出组件后，`resources/views/vendor/mail/html/themes`目录下会包含一个`default.css`文件。您可以在此文件中自定义 CSS，您的样式将自动内联到 Markdown 通知的 HTML 表示中。

如果您想为Laravel的Markdown组件构建一个全新的主题，您可以在`html/themes`目录中放置一个CSS文件。命名并保存CSS文件后，更新`mail`配置文件的`theme`选项以匹配您的新主题的名称。

要为单个通知自定义主题，您可以在构建通知的邮件消息时调用`theme`方法。 `theme`方法接受发送通知时应使用的主题名称：

```php
/**
 * Get the mail representation of the notification.
 */
public function toMail(object $notifiable): MailMessage
{
    return (new MailMessage)
        ->theme('invoice')
        ->subject('Invoice Paid')
        ->markdown('mail.invoice.paid', ['url' => $url]);
}
```

<a name="database-notifications"></a>
## 数据库通知

<a name="database-prerequisites"></a>
### 先决条件

`database`通知通道将通知信息存储在数据库表中。该表将包含通知类型以及描述通知的 JSON 数据结构等信息。

您可以查询该表以在应用程序的用户界面中显示通知。但是，在此之前，您需要创建一个数据库表来保存通知。您可以使用`make:notifications-table`命令生成具有正确表模式的[迁移](/docs/{{version}}/migrations)：

```shell
php artisan make:notifications-table

php artisan migrate
```

> [!NOTE]
> 如果您的通知模型使用[UUID 或 ULID 主键](/docs/{{version}}/eloquent#uuid-and-ulid-keys)，您应该在通知表迁移中将`morphs`方法替换为[uuidMorphs](/docs/{{version}}/migrations#column-method-uuidMorphs)或[乌里德变形](/docs/{{version}}/migrations#column-method-ulidMorphs)。

<a name="formatting-database-notifications"></a>
### 格式化数据库通知

如果通知支持存储在数据库表中，则应在通知类上定义`toDatabase`或`toArray`方法。此方法将接收一个`$notifiable`实体并应返回一个普通的PHP数组。返回的数组将被编码为 JSON 并存储在`notifications`表的`data`列中。我们来看一个例子`toArray`方法：

```php
/**
 * Get the array representation of the notification.
 *
 * @return array<string, mixed>
 */
public function toArray(object $notifiable): array
{
    return [
        'invoice_id' => $this->invoice->id,
        'amount' => $this->invoice->amount,
    ];
}
```

当通知存储在应用程序的数据库中时，`type`列将默认设置为通知的类名，`read_at`列将默认设置为`null`。但是，您可以通过在通知类中定义`databaseType`和`initialDatabaseReadAtValue`方法来自定义此行为：

```php
use Illuminate\Support\Carbon;

/**
 * Get the notification's database type.
 */
public function databaseType(object $notifiable): string
{
    return 'invoice-paid';
}

/**
 * Get the initial value for the "read_at" column.
 */
public function initialDatabaseReadAtValue(): ?Carbon
{
    return null;
}
```

<a name="todatabase-vs-toarray"></a>
#### `toDatabase`对`toArray`

`broadcast`通道也使用`toArray`方法来确定将哪些数据广播到 JavaScript 支持的前端。如果您希望`database`和`broadcast`通道有两种不同的数组表示形式，则应该定义`toDatabase`方法而不是`toArray`方法。

<a name="accessing-the-notifications"></a>
### 访问通知

将通知存储在数据库中后，您需要一种便捷的方式从可通知实体访问它们。 `Illuminate\Notifications\Notifiable`trait包含在Laravel的默认`App\Models\User`模型中，包含返回实体通知的`notifications` [Eloquent 关系](/docs/{{version}}/eloquent-relationships)。要获取通知，您可以像任何其他Eloquent关系一样访问此方法。默认情况下，通知将按`created_at`时间戳排序，最新的通知位于集合的开头：

```php
$user = App\Models\User::find(1);

foreach ($user->notifications as $notification) {
    echo $notification->type;
}
```

如果您只想检索“未读”的通知，可以使用`unreadNotifications`关系。同样，这些通知将按`created_at`时间戳排序，最新通知位于集合的开头：

```php
$user = App\Models\User::find(1);

foreach ($user->unreadNotifications as $notification) {
    echo $notification->type;
}
```

如果只想检索“已读”通知，可以使用`readNotifications`关系：

```php
$user = App\Models\User::find(1);

foreach ($user->readNotifications as $notification) {
    echo $notification->type;
}
```

> [!NOTE]
> 要从 JavaScript 客户端访问通知，您应该为应用程序定义一个通知控制器，该控制器返回可通知实体（例如当前用户）的通知。然后，您可以从 JavaScript 客户端向该控制器的 URL 发出 HTTP 请求。

<a name="marking-notifications-as-read"></a>
### 将通知标记为已读

通常，当用户查看通知时，您需要将其标记为“已读”。 `Illuminate\Notifications\Notifiable`trait提供了`markAsRead`方法，该方法更新通知数据库记录中的`read_at`列：

```php
$user = App\Models\User::find(1);

foreach ($user->unreadNotifications as $notification) {
    $notification->markAsRead();
}
```

但是，您可以直接对通知集合使用`markAsRead`方法，而不是循环遍历每个通知：

```php
$user->unreadNotifications->markAsRead();
```

您还可以使用批量更新查询将所有通知标记为已读，而无需从数据库中检索它们：

```php
$user = App\Models\User::find(1);

$user->unreadNotifications()->update(['read_at' => now()]);
```

您可以`delete`通知将其从表格中完全删除：

```php
$user->notifications()->delete();
```

<a name="broadcast-notifications"></a>
## 广播通知

<a name="broadcast-prerequisites"></a>
### 先决条件

在广播通知之前，您应该配置并熟悉Laravel的[事件广播](/docs/{{version}}/broadcasting)服务。事件广播提供了一种对来自 JavaScript 驱动的前端的服务器端Laravel事件做出反应的方法。

<a name="formatting-broadcast-notifications"></a>
### 设置广播通知的格式

`broadcast`频道使用Laravel的[事件广播](/docs/{{version}}/broadcasting)服务广播通知，允许您的JavaScript驱动的前端实时捕获通知。如果通知支持广播，您可以在通知类上定义`toBroadcast`方法。此方法将接收`$notifiable`实体并应返回`BroadcastMessage`实例。如果`toBroadcast`方法不存在，则使用`toArray`方法来收集应该广播的数据。返回的数据将被编码为 JSON 并广播到 JavaScript 支持的前端。我们来看一个`toBroadcast`方法的例子：

```php
use Illuminate\Notifications\Messages\BroadcastMessage;

/**
 * Get the broadcastable representation of the notification.
 */
public function toBroadcast(object $notifiable): BroadcastMessage
{
    return new BroadcastMessage([
        'invoice_id' => $this->invoice->id,
        'amount' => $this->invoice->amount,
    ]);
}
```

<a name="broadcast-queue-configuration"></a>
#### 广播队列配置

所有广播通知都排队等待广播。如果您想配置用于对广播操作进行排队的队列连接或队列名称，可以使用`BroadcastMessage`中的`onConnection`和`onQueue`方法：

```php
return (new BroadcastMessage($data))
    ->onConnection('sqs')
    ->onQueue('broadcasts');
```

<a name="customizing-the-notification-type"></a>
#### 自定义通知类型

除了您指定的数据外，所有广播通知还有一个包含通知的完整类名的`type`字段。如果您想自定义通知`type`，您可以在通知类上定义`broadcastType`方法：

```php
/**
 * Get the type of the notification being broadcast.
 */
public function broadcastType(): string
{
    return 'broadcast.message';
}
```

<a name="listening-for-notifications"></a>
### 监听通知

通知将在使用`{notifiable}.{id}`约定格式化的私人频道上广播。因此，如果您向 ID 为`1`的`App\Models\User`实例发送通知，则该通知将在`App.Models.User.1`私有频道上广播。使用[Laravel Echo](/docs/{{version}}/broadcasting#client-side-installation)时，您可以使用`notification`方法轻松监听某个频道的通知：

```js
Echo.private('App.Models.User.' + userId)
    .notification((notification) => {
        console.log(notification.type);
    });
```

<a name="using-react-or-vue"></a>
#### 使用 React、Vue 或 Svelte

Laravel Echo 包含 React、Vue 和 Svelte 钩子，可以轻松监听通知。首先，调用`useEchoNotification`钩子，该钩子用于监听通知。当消耗组件被卸载时，`useEchoNotification`钩子会自动离开通道：

```js tab=React
import { useEchoNotification } from "@laravel/echo-react";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
);
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoNotification } from "@laravel/echo-vue";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
);
</script>
```

```svelte tab=Svelte
<script>
import { useEchoNotification } from "@laravel/echo-svelte";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
);
</script>
```

默认情况下，钩子监听所有通知。要指定您想要监听的通知类型，您可以向`useEchoNotification`提供字符串或类型数组：

```js tab=React
import { useEchoNotification } from "@laravel/echo-react";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
    'App.Notifications.InvoicePaid',
);
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoNotification } from "@laravel/echo-vue";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
    'App.Notifications.InvoicePaid',
);
</script>
```

```svelte tab=Svelte
<script>
import { useEchoNotification } from "@laravel/echo-svelte";

useEchoNotification(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.type);
    },
    'App.Notifications.InvoicePaid',
);
</script>
```

您还可以指定通知有效负载数据的形状，以提供更高的类型安全性和编辑便利性：

```ts
type InvoicePaidNotification = {
    invoice_id: number;
    created_at: string;
};

useEchoNotification<InvoicePaidNotification>(
    `App.Models.User.${userId}`,
    (notification) => {
        console.log(notification.invoice_id);
        console.log(notification.created_at);
        console.log(notification.type);
    },
    'App.Notifications.InvoicePaid',
);
```

<a name="customizing-the-notification-channel"></a>
#### 自定义通知渠道

如果您想自定义某个实体的广播通知在哪个频道上广播，您可以在通知实体上定义一个`receivesBroadcastNotificationsOn`方法：

```php
<?php

namespace App\Models;

use Illuminate\Broadcasting\PrivateChannel;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * The channels the user receives notification broadcasts on.
     */
    public function receivesBroadcastNotificationsOn(): string
    {
        return 'users.'.$this->id;
    }
}
```

<a name="sms-notifications"></a>
## 短信通知

<a name="sms-prerequisites"></a>
### 先决条件

在Laravel中发送短信通知由[沃纳奇](https://www.vonage.com/)（以前称为 Nexmo）提供支持。在通过 Vonage 发送通知之前，您需要安装`laravel/vonage-notification-channel`和`guzzlehttp/guzzle`包：

```shell
composer require laravel/vonage-notification-channel guzzlehttp/guzzle
```

包装内含[配置文件](https://github.com/laravel/vonage-notification-channel/blob/3.x/config/vonage.php)。但是，您不需要将此配置文件导出到您自己的应用程序。您可以简单地使用`VONAGE_KEY`和`VONAGE_SECRET`环境变量来定义您的Vonage公钥和私钥。

定义密钥后，您应该设置一个`VONAGE_SMS_FROM`环境变量来定义默认发送短信的电话号码。您可以在 Vonage 控制面板中生成此电话号码：

```ini
VONAGE_SMS_FROM=15556666666
```

<a name="formatting-sms-notifications"></a>
### 设置短信通知格式

如果通知支持短信发送，则应在通知类上定义`toVonage`方法。此方法将接收`$notifiable`实体并应返回`Illuminate\Notifications\Messages\VonageMessage`实例：

```php
use Illuminate\Notifications\Messages\VonageMessage;

/**
 * Get the Vonage / SMS representation of the notification.
 */
public function toVonage(object $notifiable): VonageMessage
{
    return (new VonageMessage)
        ->content('Your SMS message content');
}
```

<a name="unicode-content"></a>
#### 统一码内容

如果您的短信将包含unicode字符，则在构造`VonageMessage`实例时应调用`unicode`方法：

```php
use Illuminate\Notifications\Messages\VonageMessage;

/**
 * Get the Vonage / SMS representation of the notification.
 */
public function toVonage(object $notifiable): VonageMessage
{
    return (new VonageMessage)
        ->content('Your unicode message')
        ->unicode();
}
```

<a name="customizing-the-from-number"></a>
### 自定义“发件人”号码

如果您想从与`VONAGE_SMS_FROM`环境变量指定的电话号码不同的电话号码发送一些通知，您可以在`VonageMessage`实例上调用`from`方法：

```php
use Illuminate\Notifications\Messages\VonageMessage;

/**
 * Get the Vonage / SMS representation of the notification.
 */
public function toVonage(object $notifiable): VonageMessage
{
    return (new VonageMessage)
        ->content('Your SMS message content')
        ->from('15554443333');
}
```

<a name="adding-a-client-reference"></a>
### 添加客户参考

如果您想跟踪每个用户、团队或客户的成本，您可以在通知中添加“客户参考”。 Vonage 将允许您使用此客户参考生成报告，以便您可以更好地了解特定客户的 SMS 使用情况。客户端引用可以是最多 40 个字符的任何字符串：

```php
use Illuminate\Notifications\Messages\VonageMessage;

/**
 * Get the Vonage / SMS representation of the notification.
 */
public function toVonage(object $notifiable): VonageMessage
{
    return (new VonageMessage)
        ->clientReference((string) $notifiable->id)
        ->content('Your SMS message content');
}
```

<a name="routing-sms-notifications"></a>
### 路由短信通知

要将 Vonage 通知路由到正确的电话号码，请在您的通知实体上定义`routeNotificationForVonage`方法：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Notifications\Notification;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * Route notifications for the Vonage channel.
     */
    public function routeNotificationForVonage(Notification $notification): string
    {
        return $this->phone_number;
    }
}
```

<a name="slack-notifications"></a>
## Slack通知

<a name="slack-prerequisites"></a>
### 先决条件

在发送Slack通知之前，您需要通过Composer安装Slack通知通道：

```shell
composer require laravel/slack-notification-channel
```

此外，您必须为您的 Slack 工作区创建一个[Slack应用程序](https://api.slack.com/apps?new_app=1)。

如果您只需将通知发送到创建应用程序的同一个 Slack 工作区，则应确保您的应用程序具有`chat:write`、`chat:write.public`和`chat:write.customize`范围。可以从 Slack 内的“OAuth 和权限”应用程序管理选项卡添加这些范围。

接下来，复制应用程序的“机器人用户 OAuth 令牌”并将其放置在应用程序的`services.php`配置文件中的`slack`配置数组中。该令牌可以在 Slack 中的“OAuth & Permissions”选项卡上找到：

```php
'slack' => [
    'notifications' => [
        'bot_user_oauth_token' => env('SLACK_BOT_USER_OAUTH_TOKEN'),
        'channel' => env('SLACK_BOT_USER_DEFAULT_CHANNEL'),
    ],
],
```

<a name="slack-app-distribution"></a>
#### 应用程序分发

如果您的应用程序将向应用程序用户拥有的外部 Slack 工作区发送通知，您将需要通过 Slack“分发”您的应用程序。可以通过 Slack 中应用程序的“管理分发”选项卡来管理应用程序分发。一旦您的应用程序被分发，您可以代表您的应用程序的用户使用[Socialite](/docs/{{version}}/socialite)至[获取 Slack Bot 代币](/docs/{{version}}/socialite#slack-bot-scopes)。

<a name="formatting-slack-notifications"></a>
### 设置 Slack 通知的格式

如果通知支持作为 Slack 消息发送，则应在通知类上定义`toSlack`方法。此方法将接收`$notifiable`实体并应返回`Illuminate\Notifications\Slack\SlackMessage`实例。您可以使用[Slack 的 Block Kit API](https://api.slack.com/block-kit)构建丰富的通知。下面的例子可以在[Slack 的 Block Kit 构建器](https://app.slack.com/block-kit-builder/T01KWS6K23Z#%7B%22blocks%22:%5B%7B%22type%22:%22header%22,%22text%22:%7B%22type%22:%22plain_text%22,%22text%22:%22Invoice%20Paid%22%7D%7D,%7B%22type%22:%22context%22,%22elements%22:%5B%7B%22type%22:%22plain_text%22,%22text%22:%22Customer%20%231234%22%7D%5D%7D,%7B%22type%22:%22section%22,%22text%22:%7B%22type%22:%22plain_text%22,%22text%22:%22An%20invoice%20has%20been%20paid.%22%7D,%22fields%22:%5B%7B%22type%22:%22mrkdwn%22,%22text%22:%22*Invoice%20No:*%5Cn1000%22%7D,%7B%22type%22:%22mrkdwn%22,%22text%22:%22*Invoice%20Recipient:*%5Cntaylor@laravel.com%22%7D%5D%7D,%7B%22type%22:%22divider%22%7D,%7B%22type%22:%22section%22,%22text%22:%7B%22type%22:%22plain_text%22,%22text%22:%22Congratulations!%22%7D%7D%5D%7D)中预览：

```php
use Illuminate\Notifications\Slack\BlockKit\Blocks\ContextBlock;
use Illuminate\Notifications\Slack\BlockKit\Blocks\SectionBlock;
use Illuminate\Notifications\Slack\SlackMessage;

/**
 * Get the Slack representation of the notification.
 */
public function toSlack(object $notifiable): SlackMessage
{
    return (new SlackMessage)
        ->text('One of your invoices has been paid!')
        ->headerBlock('Invoice Paid')
        ->contextBlock(function (ContextBlock $block) {
            $block->text('Customer #1234');
        })
        ->sectionBlock(function (SectionBlock $block) {
            $block->text('An invoice has been paid.');
            $block->field("*Invoice No:*\n1000")->markdown();
            $block->field("*Invoice Recipient:*\ntaylor@laravel.com")->markdown();
        })
        ->dividerBlock()
        ->sectionBlock(function (SectionBlock $block) {
            $block->text('Congratulations!');
        });
}
```

<a name="using-slacks-block-kit-builder-template"></a>
#### 使用 Slack 的 Block Kit Builder 模板

您可以将 Slack 的 Block Kit Builder 生成的原始 JSON 负载提供给`usingBlockKitTemplate`方法，而不是使用链式消息构建器方法来构建 Block Kit 消息：

```php
use Illuminate\Notifications\Slack\SlackMessage;
use Illuminate\Support\Str;

/**
 * Get the Slack representation of the notification.
 */
public function toSlack(object $notifiable): SlackMessage
{
    $template = <<<JSON
        {
          "blocks": [
            {
              "type": "header",
              "text": {
                "type": "plain_text",
                "text": "Team Announcement"
              }
            },
            {
              "type": "section",
              "text": {
                "type": "plain_text",
                "text": "We are hiring!"
              }
            }
          ]
        }
    JSON;

    return (new SlackMessage)
        ->usingBlockKitTemplate($template);
}
```

<a name="slack-interactivity"></a>
### Slack互动

Slack的Block Kit通知系统为[处理用户交互](https://api.slack.com/interactivity/handling)提供了强大的功能。要利用这些功能，您的 Slack 应用程序应启用“交互性”并配置一个指向您的应用程序提供的 URL 的“请求 URL”。这些设置可以通过 Slack 中的“交互性和快捷方式”应用程序管理选项卡进行管理。

在下面的示例中，使用`actionsBlock`方法，Slack将向您的“请求URL”发送`POST`请求，其负载包含单击按钮的Slack用户、单击按钮的ID等。然后，您的应用程序可以根据负载确定要采取的操作。你还应该[验证请求](https://api.slack.com/authentication/verifying-requests-from-slack)是 Slack 制作的：

```php
use Illuminate\Notifications\Slack\BlockKit\Blocks\ActionsBlock;
use Illuminate\Notifications\Slack\BlockKit\Blocks\ContextBlock;
use Illuminate\Notifications\Slack\BlockKit\Blocks\SectionBlock;
use Illuminate\Notifications\Slack\SlackMessage;

/**
 * Get the Slack representation of the notification.
 */
public function toSlack(object $notifiable): SlackMessage
{
    return (new SlackMessage)
        ->text('One of your invoices has been paid!')
        ->headerBlock('Invoice Paid')
        ->contextBlock(function (ContextBlock $block) {
            $block->text('Customer #1234');
        })
        ->sectionBlock(function (SectionBlock $block) {
            $block->text('An invoice has been paid.');
        })
        ->actionsBlock(function (ActionsBlock $block) {
             // ID defaults to "button_acknowledge_invoice"...
            $block->button('Acknowledge Invoice')->primary();

            // Manually configure the ID...
            $block->button('Deny')->danger()->id('deny_invoice');
        });
}
```

<a name="slack-confirmation-modals"></a>
#### 确认模态

如果您希望用户在执行某个操作之前需要确认该操作，您可以在定义按钮时调用`confirm`方法。 `confirm`方法接受一条消息和一个接收`ConfirmObject`实例的闭包：

```php
use Illuminate\Notifications\Slack\BlockKit\Blocks\ActionsBlock;
use Illuminate\Notifications\Slack\BlockKit\Blocks\ContextBlock;
use Illuminate\Notifications\Slack\BlockKit\Blocks\SectionBlock;
use Illuminate\Notifications\Slack\BlockKit\Composites\ConfirmObject;
use Illuminate\Notifications\Slack\SlackMessage;

/**
 * Get the Slack representation of the notification.
 */
public function toSlack(object $notifiable): SlackMessage
{
    return (new SlackMessage)
        ->text('One of your invoices has been paid!')
        ->headerBlock('Invoice Paid')
        ->contextBlock(function (ContextBlock $block) {
            $block->text('Customer #1234');
        })
        ->sectionBlock(function (SectionBlock $block) {
            $block->text('An invoice has been paid.');
        })
        ->actionsBlock(function (ActionsBlock $block) {
            $block->button('Acknowledge Invoice')
                ->primary()
                ->confirm(
                    'Acknowledge the payment and send a thank you email?',
                    function (ConfirmObject $dialog) {
                        $dialog->confirm('Yes');
                        $dialog->deny('No');
                    }
                );
        });
}
```

<a name="inspecting-slack-blocks"></a>
#### 检查 Slack 块

如果您想快速检查您已经构建的块，您可以在`SlackMessage`实例上调用`dd`方法。 `dd`方法将生成一个 URL 并将其转储到 Slack 的[块套件生成器](https://app.slack.com/block-kit-builder/)，该 URL 在浏览器中显示有效负载和通知的预览。您可以将`true`传递给`dd`方法来转储原始负载：

```php
return (new SlackMessage)
    ->text('One of your invoices has been paid!')
    ->headerBlock('Invoice Paid')
    ->dd();
```

<a name="routing-slack-notifications"></a>
### 路由 Slack 通知

要将 Slack 通知定向到适当的 Slack 团队和渠道，请在您的可通知模型上定义`routeNotificationForSlack`方法。此方法可以返回三个值之一：

- `null` - 推迟路由到通知本身中配置的通道。您可以在构建`SlackMessage`时使用`to`方法来配置通知内的通道。
- 指定要将通知发送到的 Slack 通道的字符串，例如`#support-channel`。
- 一个`SlackRoute`实例，允许您指定 OAuth 令牌和通道名称，例如`SlackRoute::make($this->slack_channel, $this->slack_token)`。此方法应用于向外部工作区发送通知。

例如，从`routeNotificationForSlack`方法返回`#support-channel`会将通知发送到与位于应用程序的`services.php`配置文件中的机器人用户 OAuth 令牌关联的工作区中的`#support-channel`通道：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Notifications\Notification;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * Route notifications for the Slack channel.
     */
    public function routeNotificationForSlack(Notification $notification): mixed
    {
        return '#support-channel';
    }
}
```

<a name="notifying-external-slack-workspaces"></a>
### 通知外部 Slack 工作区

> [!NOTE]
> 在向外部 Slack 工作区发送通知之前，您的 Slack 应用程序必须为[分布式](#slack-app-distribution)。

当然，您经常需要向应用程序用户拥有的 Slack 工作区发送通知。为此，您首先需要为用户获取 Slack OAuth 令牌。值得庆幸的是，[Laravel Socialite](/docs/{{version}}/socialite)包含一个 Slack 驱动程序，可让您轻松地使用 Slack 和[获取机器人令牌](/docs/{{version}}/socialite#slack-bot-scopes)对应用程序的用户进行身份验证。

一旦您获得了机器人令牌并将其存储在应用程序的数据库中，您就可以使用`SlackRoute::make`方法将通知路由到用户的工作区。此外，您的应用程序可能需要为用户提供一个机会来指定应将通知发送到哪个通道：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Notifications\Notification;
use Illuminate\Notifications\Slack\SlackRoute;

class User extends Authenticatable
{
    use Notifiable;

    /**
     * Route notifications for the Slack channel.
     */
    public function routeNotificationForSlack(Notification $notification): mixed
    {
        return SlackRoute::make($this->slack_channel, $this->slack_token);
    }
}
```

<a name="localizing-notifications"></a>
## 本地化通知

Laravel允许您在 HTTP 请求当前区域设置之外的区域设置中发送通知，如果通知排队，甚至会记住该区域设置。

为了实现这一点，`Illuminate\Notifications\Notification`类提供了`locale`方法来设置所需的语言。当评估通知时，应用程序将更改为此区域设置，然后在评估完成时恢复到之前的区域设置：

```php
$user->notify((new InvoicePaid($invoice))->locale('es'));
```

多个可通知条目的本地化也可以通过`Notification`门面实现：

```php
Notification::locale('es')->send(
    $users, new InvoicePaid($invoice)
);
```

<a name="user-preferred-locales"></a>
#### 用户首选区域设置

有时，应用程序会存储每个用户的首选区域设置。通过在您的可通知模型上实施`HasLocalePreference`契约，您可以指示Laravel在发送通知时使用此存储的区域设置：

```php
use Illuminate\Contracts\Translation\HasLocalePreference;

class User extends Model implements HasLocalePreference
{
    /**
     * Get the user's preferred locale.
     */
    public function preferredLocale(): string
    {
        return $this->locale;
    }
}
```

一旦您实现了该接口，Laravel将在向模型发送通知和邮件时自动使用首选区域设置。因此，使用该接口时无需调用`locale`方法：

```php
$user->notify(new InvoicePaid($invoice));
```

<a name="testing"></a>
## 测试

您可以使用`Notification`门面的`fake`方法来阻止发送通知。通常，发送通知与您实际测试的代码无关。最有可能的是，简单地断言Laravel被指示发送给定通知就足够了。

调用`Notification`门面的`fake`方法后，您可以断言通知已指示发送给用户，甚至检查通知收到的数据：

```php tab=Pest
<?php

use App\Notifications\OrderShipped;
use Illuminate\Support\Facades\Notification;

test('orders can be shipped', function () {
    Notification::fake();

    // Perform order shipping...

    // Assert that no notifications were sent...
    Notification::assertNothingSent();

    // Assert a notification was sent to the given users...
    Notification::assertSentTo(
        [$user], OrderShipped::class
    );

    // Assert a notification was not sent...
    Notification::assertNotSentTo(
        [$user], AnotherNotification::class
    );

    // Assert a notification was sent twice...
    Notification::assertSentTimes(WeeklyReminder::class, 2);

    // Assert that a notification was sent to a user exactly once...
    Notification::assertSentToOnce($user, OrderShipped::class);

    // Assert that a given number of notifications were sent...
    Notification::assertCount(3);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Notifications\OrderShipped;
use Illuminate\Support\Facades\Notification;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_orders_can_be_shipped(): void
    {
        Notification::fake();

        // Perform order shipping...

        // Assert that no notifications were sent...
        Notification::assertNothingSent();

        // Assert a notification was sent to the given users...
        Notification::assertSentTo(
            [$user], OrderShipped::class
        );

        // Assert a notification was not sent...
        Notification::assertNotSentTo(
            [$user], AnotherNotification::class
        );

        // Assert a notification was sent twice...
        Notification::assertSentTimes(WeeklyReminder::class, 2);

        // Assert that a notification was sent to a user exactly once...
        Notification::assertSentToOnce($user, OrderShipped::class);

        // Assert that a given number of notifications were sent...
        Notification::assertCount(3);
    }
}
```

您可以将闭包传递给`assertSentTo`或`assertNotSentTo`方法，以断言已发送的通知通过了给定的“真实性测试”。如果至少发送了一个通过给定真值测试的通知，则断言将成功：

```php
Notification::assertSentTo(
    $user,
    function (OrderShipped $notification, array $channels) use ($order) {
        return $notification->order->id === $order->id;
    }
);
```

或者，您可以将预期属性值数组作为第三个参数传递给`assertSentTo`或`assertNotSentTo`：

```php
Notification::assertSentTo($user, OrderShipped::class, ['order' => $order]);
```

所有指定的属性必须匹配。值使用严格相等进行比较，而Eloquent模型使用其`is`方法进行比较。您还可以将预期属性值的数组作为第二个参数传递给`assertSentOnDemand`。

<a name="testing-on-demand-notifications"></a>
#### 按需通知

如果您测试的代码发送[按需通知](#on-demand-notifications)，则可以测试是否通过`assertSentOnDemand`方法发送按需通知：

```php
Notification::assertSentOnDemand(OrderShipped::class);
Notification::assertSentOnDemandOnce(OrderShipped::class);
```

通过将闭包作为第二个参数传递给`assertSentOnDemand`方法，您可以确定按需通知是否发送到正确的“路由”地址：

```php
Notification::assertSentOnDemand(
    OrderShipped::class,
    function (OrderShipped $notification, array $channels, object $notifiable) use ($user) {
        return $notifiable->routes['mail'] === $user->email;
    }
);
```

<a name="notification-events"></a>
## 通知事件

<a name="notification-sending-event"></a>
#### 通知发送事件

当发送通知时，通知系统会调度`Illuminate\Notifications\Events\NotificationSending`事件。这包含“可通知”实体和通知实例本身。您可以在您的应用程序中为此事件创建[事件监听器](/docs/{{version}}/events)：

```php
use Illuminate\Notifications\Events\NotificationSending;

class CheckNotificationStatus
{
    /**
     * Handle the event.
     */
    public function handle(NotificationSending $event): void
    {
        // ...
    }
}
```

如果`NotificationSending`事件的事件监听器从其`handle`方法返回`false`，则不会发送通知：

```php
/**
 * Handle the event.
 */
public function handle(NotificationSending $event): bool
{
    return false;
}
```

在事件监听器中，您可以访问事件的`notifiable`、`notification`和`channel`属性来了解有关通知接收者或通知本身的更多信息：

```php
/**
 * Handle the event.
 */
public function handle(NotificationSending $event): void
{
    // $event->channel
    // $event->notifiable
    // $event->notification
}
```

<a name="notification-sent-event"></a>
#### 通知发送事件

当发送通知时，`Illuminate\Notifications\Events\NotificationSent` [事件](/docs/{{version}}/events)由通知系统调度。这包含“可通知”实体和通知实例本身。您可以在您的应用程序中为此事件创建[事件监听器](/docs/{{version}}/events)：

```php
use Illuminate\Notifications\Events\NotificationSent;

class LogNotification
{
    /**
     * Handle the event.
     */
    public function handle(NotificationSent $event): void
    {
        // ...
    }
}
```

在事件监听器中，您可以访问事件的`notifiable`、`notification`、`channel`和`response`属性来了解有关通知接收者或通知本身的更多信息：

```php
/**
 * Handle the event.
 */
public function handle(NotificationSent $event): void
{
    // $event->channel
    // $event->notifiable
    // $event->notification
    // $event->response
}
```

<a name="custom-channels"></a>
## 自定义频道

Laravel附带了一些通知渠道，但您可能想编写自己的驱动程序以通过其他渠道传递通知。 Laravel让事情变得简单。首先，定义一个包含`send`方法的类。该方法应该接收两个参数：`$notifiable`和`$notification`。

在`send`方法中，您可以调用通知上的方法来检索您的频道理解的消息对象，然后将通知发送到`$notifiable`实例，但您希望：

```php
<?php

namespace App\Notifications;

use Illuminate\Notifications\Notification;

class VoiceChannel
{
    /**
     * Send the given notification.
     */
    public function send(object $notifiable, Notification $notification): void
    {
        $message = $notification->toVoice($notifiable);

        // Send notification to the $notifiable instance...
    }
}
```

一旦定义了通知通道类，您就可以从任何通知的`via`方法返回类名称。在此示例中，通知的`toVoice`方法可以返回您选择代表语音消息的任何对象。例如，您可以定义自己的`VoiceMessage`类来表示这些消息：

```php
<?php

namespace App\Notifications;

use App\Notifications\Messages\VoiceMessage;
use App\Notifications\VoiceChannel;
use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Notifications\Notification;

class InvoicePaid extends Notification
{
    use Queueable;

    /**
     * Get the notification channels.
     */
    public function via(object $notifiable): string
    {
        return VoiceChannel::class;
    }

    /**
     * Get the voice representation of the notification.
     */
    public function toVoice(object $notifiable): VoiceMessage
    {
        // ...
    }
}
```
