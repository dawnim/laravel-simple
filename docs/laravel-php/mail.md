# 邮件

- [简介](#introduction)
    - [配置](#configuration)
    - [驱动程序先决条件](#driver-prerequisites)
    - [故障转移配置](#failover-configuration)
    - [循环配置](#round-robin-configuration)
- [生成邮件](#generating-mailables)
- [编写邮件](#writing-mailables)
    - [配置发送者](#configuring-the-sender)
    - [配置视图](#configuring-the-view)
    - [查看数据](#view-data)
    - [附件](#attachments)
    - [内联附件](#inline-attachments)
    - [可附着的物体](#attachable-objects)
    - [标头](#headers)
    - [标签和元数据](#tags-and-metadata)
    - [自定义Symfony消息](#customizing-the-symfony-message)
- [Markdown 邮件](#markdown-mailables)
    - [生成 Markdown 邮件](#generating-markdown-mailables)
    - [编写 Markdown 消息](#writing-markdown-messages)
    - [定制组件](#customizing-the-components)
- [发送邮件](#sending-mail)
    - [排队邮件](#queueing-mail)
- [渲染邮件](#rendering-mailables)
    - [在浏览器中预览邮件](#previewing-mailables-in-the-browser)
- [本地化邮件](#localizing-mailables)
- [测试](#testing-mailables)
    - [测试可邮寄内容](#testing-mailable-content)
    - [测试可邮寄发送](#testing-mailable-sending)
- [邮件和本地开发](#mail-and-local-development)
- [事件](#events)
- [定制运输](#custom-transports)
    - [附加Symfony 交通](#additional-symfony-transports)

<a name="introduction"></a>
## 简介

发送电子邮件不一定很复杂。 Laravel提供了一个干净、简单的电子邮件 API，由流行的[Symfony 邮寄者](https://symfony.com/doc/current/mailer.html)组件提供支持。 Laravel和SymfonyMailer 提供通过 SMTP、Cloudflare、Mailgun、Postmark、Resend、Amazon SES 和`sendmail`发送电子邮件的驱动程序，使您可以快速开始通过您选择的本地或基于云的服务发送邮件。

<a name="configuration"></a>
### 配置

Laravel的电子邮件服务可以通过您的应用程序的`config/mail.php`配置文件进行配置。该文件中配置的每个邮件程序可能有其自己独特的配置，甚至其自己独特的“传输”，允许您的应用程序使用不同的电子邮件服务来发送某些电子邮件消息。例如，您的应用程序可能使用 Postmark 发送事务电子邮件，同时使用 Amazon SES 发送批量电子邮件。

在你的`mail`配置文件中，你会发现一个`mailers`配置数组。该数组包含Laravel支持的每个主要邮件驱动程序/传输的示例配置条目，而`default`配置值确定当您的应用程序需要发送电子邮件时默认使用哪个邮件程序。

<a name="driver-prerequisites"></a>
### 驱动/运输先决条件

基于 API 的驱动程序（例如 Mailgun、Postmark 和 Resend）通常比通过 SMTP 服务器发送邮件更简单、更快。只要有可能，我们建议您使用这些驱动程序之一。

<a name="cloudflare-driver"></a>
#### Cloudflare 驱动程序

要使用Cloudflare驱动程序，请通过Composer安装Symfony的HTTP Client：

```shell
composer require symfony/http-client
```

接下来，您需要在应用程序的`config/mail.php`配置文件中进行两项更改。首先，将您的默认邮件程序设置为`cloudflare`：

```php
'default' => env('MAIL_MAILER', 'cloudflare'),
```

其次，将以下配置数组添加到你的`mailers`数组中：

```php
'cloudflare' => [
    'transport' => 'cloudflare',
],
```

配置完应用程序的默认邮件程序后，将以下选项添加到您的`config/services.php`配置文件中：

```php
'cloudflare' => [
    'account_id' => env('CLOUDFLARE_ACCOUNT_ID'),
    'key' => env('CLOUDFLARE_KEY'),
],
```

<a name="mailgun-driver"></a>
#### 邮枪驱动程序

要使用 Mailgun 驱动程序，请通过Composer安装Symfony的 Mailgun Mailer 传输：

```shell
composer require symfony/mailgun-mailer symfony/http-client
```

接下来，您需要在应用程序的`config/mail.php`配置文件中进行两项更改。首先，将您的默认邮件程序设置为`mailgun`：

```php
'default' => env('MAIL_MAILER', 'mailgun'),
```

其次，将以下配置数组添加到你的`mailers`数组中：

```php
'mailgun' => [
    'transport' => 'mailgun',
    // 'client' => [
    //     'timeout' => 5,
    // ],
],
```

配置完应用程序的默认邮件程序后，将以下选项添加到您的`config/services.php`配置文件中：

```php
'mailgun' => [
    'domain' => env('MAILGUN_DOMAIN'),
    'secret' => env('MAILGUN_SECRET'),
    'endpoint' => env('MAILGUN_ENDPOINT', 'api.mailgun.net'),
    'scheme' => 'https',
],
```

如果您使用的不是美国[邮件枪地区](https://documentation.mailgun.com/docs/mailgun/api-reference/api-overview#mailgun-regions)，您可以在`services`配置文件中定义您所在地区的端点：

```php
'mailgun' => [
    'domain' => env('MAILGUN_DOMAIN'),
    'secret' => env('MAILGUN_SECRET'),
    'endpoint' => env('MAILGUN_ENDPOINT', 'api.eu.mailgun.net'),
    'scheme' => 'https',
],
```

<a name="postmark-driver"></a>
#### 邮戳驱动程序

要使用[Postmark](https://postmarkapp.com/)驱动程序，请通过Composer安装Symfony的 Postmark Mailer 传输：

```shell
composer require symfony/postmark-mailer symfony/http-client
```

接下来，将应用程序的`config/mail.php`配置文件中的`default`选项设置为`postmark`。配置应用程序的默认邮件程序后，请确保您的`config/services.php`配置文件包含以下选项：

```php
'postmark' => [
    'key' => env('POSTMARK_API_KEY'),
],
```

如果您想指定给定邮件程序应使用的邮戳消息流，您可以将`message_stream_id`配置选项添加到邮件程序的配置数组中。该配置数组可以在您应用程序的`config/mail.php`配置文件中找到：

```php
'postmark' => [
    'transport' => 'postmark',
    'message_stream_id' => env('POSTMARK_MESSAGE_STREAM_ID'),
    // 'client' => [
    //     'timeout' => 5,
    // ],
],
```

通过这种方式，您还可以使用不同的消息流设置多个邮戳邮件程序。

<a name="resend-driver"></a>
#### 重新发送驱动程序

要使用[Resend](https://resend.com/)驱动，请通过Composer安装Resend的PHPSDK：

```shell
composer require resend/resend-php
```

接下来，将应用程序的`config/mail.php`配置文件中的`default`选项设置为`resend`。配置应用程序的默认邮件程序后，请确保您的`config/services.php`配置文件包含以下选项：

```php
'resend' => [
    'key' => env('RESEND_API_KEY'),
],
```

<a name="ses-driver"></a>
#### SES驱动程序

要使用 Amazon SES 驱动程序，您必须首先安装PHP的 Amazon AWS SDK。您可以通过Composer包管理器安装该库：

```shell
composer require aws/aws-sdk-php
```

接下来，将`config/mail.php`配置文件中的`default`选项设置为`ses`，并验证您的`config/services.php`配置文件是否包含以下选项：

```php
'ses' => [
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
],
```

要通过会话令牌使用 AWS [临时凭证](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp_use-resources.html)，您可以将`token`密钥添加到应用程序的 SES 配置中：

```php
'ses' => [
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'token' => env('AWS_SESSION_TOKEN'),
],
```

要与SES的[订阅管理功能](https://docs.aws.amazon.com/ses/latest/dg/sending-email-subscription-management.html)进行交互，您可以在邮件消息的[标头](#headers)方法返回的数组中返回`X-Ses-List-Management-Options`标头：

```php
/**
 * Get the message headers.
 */
public function headers(): Headers
{
    return new Headers(
        text: [
            'X-Ses-List-Management-Options' => 'contactListName=MyContactList;topicName=MyTopic',
        ],
    );
}
```

要通过SES[租户](https://docs.aws.amazon.com/ses/latest/dg/tenants.html)发送电子邮件，您可以从`headers`方法返回`X-Ses-Tenant-Name`标头。 Laravel发送消息时会将标头值作为`TenantName`选项传递给SES：

```php
public function headers(): Headers
{
    return new Headers(
        text: [
            'X-Ses-Tenant-Name' => 'tenant-id',
        ],
    );
}
```

如果您想定义发送电子邮件时将Laravel传递给AWS SDK的`SendEmail`方法的[附加选项](https://docs.aws.amazon.com/aws-sdk-php/v3/api/api-sesv2-2019-09-27.html#sendemail)，您可以在`ses`配置中定义`options`数组：

```php
'ses' => [
    'key' => env('AWS_ACCESS_KEY_ID'),
    'secret' => env('AWS_SECRET_ACCESS_KEY'),
    'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    'options' => [
        'ConfigurationSetName' => 'MyConfigurationSet',
        'EmailTags' => [
            ['Name' => 'foo', 'Value' => 'bar'],
        ],
    ],
],
```

<a name="failover-configuration"></a>
### 故障转移配置

有时，您配置的用于发送应用程序邮件的外部服务可能会关闭。在这些情况下，定义一个或多个备份邮件传递配置非常有用，这些配置将在您的主要传递驱动程序发生故障时使用。

为了实现这一点，您应该在应用程序的`mail`配置文件中定义一个使用`failover`传输的邮件程序。应用程序的`failover`邮件程序的配置数组应包含一组`mailers`，该数组引用应选择配置的邮件程序进行传递的顺序：

```php
'mailers' => [
    'failover' => [
        'transport' => 'failover',
        'mailers' => [
            'postmark',
            'mailgun',
            'sendmail',
        ],
        'retry_after' => 60,
    ],

    // ...
],
```

配置使用`failover`传输的邮件程序后，您需要在应用程序的`.env`文件中将故障转移邮件程序设置为默认邮件程序，以使用故障转移功能：

```ini
MAIL_MAILER=failover
```

<a name="round-robin-configuration"></a>
### 循环配置

`roundrobin`传输允许您在多个邮件程序之间分配邮件工作量。首先，在应用程序的`mail`配置文件中定义一个使用`roundrobin`传输的邮件程序。应用程序的`roundrobin`邮件程序的配置数组应包含一组`mailers`，该数组引用应使用哪些配置的邮件程序进行传递：

```php
'mailers' => [
    'roundrobin' => [
        'transport' => 'roundrobin',
        'mailers' => [
            'ses',
            'postmark',
        ],
        'retry_after' => 60,
    ],

    // ...
],
```

一旦定义了循环邮件程序，您应该将此邮件程序设置为应用程序使用的默认邮件程序，方法是将其名称指定为应用程序的`mail`配置文件中的`default`配置键的值：

```php
'default' => env('MAIL_MAILER', 'roundrobin'),
```

循环传输从配置的邮件程序列表中随机选择一个邮件程序，然后为每个后续电子邮件切换到下一个可用的邮件程序。与有助于实现*[高可用性](https://en.wikipedia.org/wiki/High_availability)*的`failover`传输相反，`roundrobin`传输提供*[负载平衡](https://en.wikipedia.org/wiki/Load_balancing_(computing))*。

<a name="generating-mailables"></a>
## 生成邮件

构建Laravel个应用程序时，应用程序发送的每种类型的电子邮件都表示为“可邮寄”类。这些类存放在`app/Mail`目录下。如果您在应用程序中没有看到这个目录，请不要担心，因为当您使用`make:mail` Artisan命令创建第一个可邮寄类时，它将为您生成：

```shell
php artisan make:mail OrderShipped
```

<a name="writing-mailables"></a>
## 编写邮件

生成可邮寄的类后，将其打开，以便我们可以探索其内容。 Mailable类配置有多种方法，包括`envelope`、`content`、`attachments`方法。

`envelope`方法返回一个`Illuminate\Mail\Mailables\Envelope`对象，该对象定义消息的主题，有时还定义消息的接收者。 `content`方法返回一个`Illuminate\Mail\Mailables\Content`对象，该对象定义将用于生成消息内容的[Blade 模板](/docs/{{version}}/blade)。

<a name="configuring-the-sender"></a>
### 配置发送者

<a name="using-the-envelope"></a>
#### 使用信封

首先，让我们探讨一下配置电子邮件的发件人。或者，换句话说，电子邮件将“来自”谁。有两种方法可以配置发送器。首先，您可以在邮件信封上指定“发件人”地址：

```php
use Illuminate\Mail\Mailables\Address;
use Illuminate\Mail\Mailables\Envelope;

/**
 * Get the message envelope.
 */
public function envelope(): Envelope
{
    return new Envelope(
        from: new Address('jeffrey@example.com', 'Jeffrey Way'),
        subject: 'Order Shipped',
    );
}
```

如果您愿意，您还可以指定`replyTo`地址：

```php
return new Envelope(
    from: new Address('jeffrey@example.com', 'Jeffrey Way'),
    replyTo: [
        new Address('taylor@example.com', 'Taylor Otwell'),
    ],
    subject: 'Order Shipped',
);
```

<a name="using-a-global-from-address"></a>
#### 使用全局`from`地址

但是，如果您的应用程序对其所有电子邮件使用相同的“发件人”地址，则将其添加到您生成的每个可邮寄类中可能会变得很麻烦。相反，您可以在`config/mail.php`配置文件中指定一个全局“发件人”地址。如果可邮寄类中没有指定其他“发件人”地址，则将使用此地址：

```php
'from' => [
    'address' => env('MAIL_FROM_ADDRESS', 'hello@example.com'),
    'name' => env('MAIL_FROM_NAME', 'Example'),
],
```

另外，你可以在你的`config/mail.php`配置文件中定义一个全局的“reply_to”地址：

```php
'reply_to' => [
    'address' => 'example@example.com',
    'name' => 'App Name',
],
```

<a name="configuring-the-view"></a>
### 配置视图

在可邮寄类的`content`方法中，您可以定义`view`，或者在呈现电子邮件内容时应使用哪个模板。由于每封电子邮件通常使用[Blade 模板](/docs/{{version}}/blade)来呈现其内容，因此在构建电子邮件的 HTML 时，您可以使用Blade模板引擎的全部功能和便利性：

```php
/**
 * Get the message content definition.
 */
public function content(): Content
{
    return new Content(
        view: 'mail.orders.shipped',
    );
}
```

> [!NOTE]
> 您可能希望创建一个`resources/views/mail`目录来存放您所有的电子邮件模板；但是，您可以将它们随意放置在`resources/views`目录中的任何位置。

<a name="plain-text-emails"></a>
#### 纯文本电子邮件

如果您想定义电子邮件的纯文本版本，您可以在创建邮件的`Content`定义时指定纯文本模板。与`view`参数一样，`text`参数应该是一个模板名称，将用于呈现电子邮件的内容。您可以自由定义消息的 HTML 和纯文本版本：

```php
/**
 * Get the message content definition.
 */
public function content(): Content
{
    return new Content(
        view: 'mail.orders.shipped',
        text: 'mail.orders.shipped-text'
    );
}
```

为了清楚起见，`html`参数可以用作`view`参数的别名：

```php
return new Content(
    html: 'mail.orders.shipped',
    text: 'mail.orders.shipped-text'
);
```

<a name="view-data"></a>
### 查看数据

<a name="via-public-properties"></a>
#### 通过公共财产

通常，您需要将一些数据传递到您的视图，以便在呈现电子邮件的 HTML 时使用。您可以通过两种方式将数据提供给您的视图。首先，在可邮寄类上定义的任何公共属性都将自动可供视图使用。因此，例如，您可以将数据传递到可邮寄类的构造函数中，并将该数据设置为该类中定义的公共属性：

```php
<?php

namespace App\Mail;

use App\Models\Order;
use Illuminate\Bus\Queueable;
use Illuminate\Mail\Mailable;
use Illuminate\Mail\Mailables\Content;
use Illuminate\Queue\SerializesModels;

class OrderShipped extends Mailable
{
    use Queueable, SerializesModels;

    /**
     * Create a new message instance.
     */
    public function __construct(
        public Order $order,
    ) {}

    /**
     * Get the message content definition.
     */
    public function content(): Content
    {
        return new Content(
            view: 'mail.orders.shipped',
        );
    }
}
```

一旦数据被设置为公共属性，它将自动在您的视图中可用，因此您可以像访问Blade模板中的任何其他数据一样访问它：

```blade
<div>
    Price: {{ $order->price }}
</div>
```

<a name="via-the-with-parameter"></a>
#### 通过`with`参数：

如果您想在发送到模板之前自定义电子邮件数据的格式，您可以通过`Content`定义的`with`参数手动将数据传递到视图。通常，您仍然会通过可邮寄类的构造函数传递数据；但是，您应该将此数据设置为`protected`或`private`属性，这样数据就不会自动提供给模板：

```php
<?php

namespace App\Mail;

use App\Models\Order;
use Illuminate\Bus\Queueable;
use Illuminate\Mail\Mailable;
use Illuminate\Mail\Mailables\Content;
use Illuminate\Queue\SerializesModels;

class OrderShipped extends Mailable
{
    use Queueable, SerializesModels;

    /**
     * Create a new message instance.
     */
    public function __construct(
        protected Order $order,
    ) {}

    /**
     * Get the message content definition.
     */
    public function content(): Content
    {
        return new Content(
            view: 'mail.orders.shipped',
            with: [
                'orderName' => $this->order->name,
                'orderPrice' => $this->order->price,
            ],
        );
    }
}
```

一旦数据通过`with`参数传递，它将自动在您的视图中可用，因此您可以像访问Blade模板中的任何其他数据一样访问它：

```blade
<div>
    Price: {{ $orderPrice }}
</div>
```

<a name="attachments"></a>
### 附件

要向电子邮件添加附件，您需要将附件添加到消息的`attachments`方法返回的数组中。首先，您可以通过向`Attachment`类提供的`fromPath`方法提供文件路径来添加附件：

```php
use Illuminate\Mail\Mailables\Attachment;

/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromPath('/path/to/file'),
    ];
}
```

当将文件附加到邮件时，您还可以使用`as`和`withMime`方法指定附件的显示名称和/或MIME类型：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromPath('/path/to/file')
            ->as('name.pdf')
            ->withMime('application/pdf'),
    ];
}
```

<a name="attaching-files-from-disk"></a>
#### 从磁盘附加文件

如果您在[文件系统磁盘](/docs/{{version}}/filesystem)之一上存储了文件，您可以使用`fromStorage`附件方法将其附加到电子邮件中：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromStorage('/path/to/file'),
    ];
}
```

当然，您也可以指定附件的名称和 MIME 类型：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromStorage('/path/to/file')
            ->as('name.pdf')
            ->withMime('application/pdf'),
    ];
}
```

如果您需要指定默认磁盘以外的存储磁盘，可以使用`fromStorageDisk`方法：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromStorageDisk('s3', '/path/to/file')
            ->as('name.pdf')
            ->withMime('application/pdf'),
    ];
}
```

<a name="raw-data-attachments"></a>
#### 原始数据附件

`fromData`附件方法可用于将原始字节串作为附件附加。例如，如果您已在内存中生成 PDF 并且希望将其附加到电子邮件而不将其写入磁盘，则可以使用此方法。 `fromData`方法接受一个闭包，该闭包解析原始数据字节以及附件应分配的名称：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [
        Attachment::fromData(fn () => $this->pdf, 'Report.pdf')
            ->withMime('application/pdf'),
    ];
}
```

<a name="inline-attachments"></a>
### 内联附件

将内联图像嵌入到电子邮件中通常很麻烦；然而，Laravel提供了一种将图像附加到电子邮件的便捷方法。要嵌入内嵌图像，请在电子邮件模板中的`$message`变量上使用`embed`方法。 Laravel自动使`$message`变量可用于您的所有电子邮件模板，因此您无需担心手动传递它：

```blade
<body>
    Here is an image:

    <img src="{{ $message->embed($pathToImage) }}">
</body>
```

> [!WARNING]
> `$message`变量在纯文本消息模板中不可用，因为纯文本消息不使用内联附件。

<a name="embedding-raw-data-attachments"></a>
#### 嵌入原始数据附件

如果您已经有了想要嵌入到电子邮件模板中的原始图像数据字符串，您可以在`$message`变量上调用`embedData`方法。当调用`embedData`方法时，您需要提供一个应分配给嵌入图像的文件名：

```blade
<body>
    Here is an image from raw data:

    <img src="{{ $message->embedData($data, 'example-image.jpg') }}">
</body>
```

<a name="attachable-objects"></a>
### 可附着的物体

虽然通过简单的字符串路径将文件附加到消息通常就足够了，但在许多情况下，应用程序中的可附加实体由类表示。例如，如果您的应用程序将照片附加到消息中，则您的应用程序也可能有一个代表该照片的`Photo`模型。既然如此，直接将`Photo`模型传递给`attach`方法不是很方便吗？可附加的物体可以让你做到这一点。

首先，在可附加到消息的对象上实现`Illuminate\Contracts\Mail\Attachable`接口。该接口规定您的类定义一个返回`Illuminate\Mail\Attachment`实例的`toMailAttachment`方法：

```php
<?php

namespace App\Models;

use Illuminate\Contracts\Mail\Attachable;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Mail\Attachment;

class Photo extends Model implements Attachable
{
    /**
     * Get the attachable representation of the model.
     */
    public function toMailAttachment(): Attachment
    {
        return Attachment::fromPath('/path/to/file');
    }
}
```

一旦定义了可附加对象，您就可以在构建电子邮件时从`attachments`方法返回该对象的实例：

```php
/**
 * Get the attachments for the message.
 *
 * @return array<int, \Illuminate\Mail\Mailables\Attachment>
 */
public function attachments(): array
{
    return [$this->photo];
}
```

当然，附件数据可以存储在远程文件存储服务（例如 Amazon S3）上。因此，Laravel还允许您从存储在应用程序之一[文件系统磁盘](/docs/{{version}}/filesystem)上的数据生成附件实例：

```php
// Create an attachment from a file on your default disk...
return Attachment::fromStorage($this->path);

// Create an attachment from a file on a specific disk...
return Attachment::fromStorageDisk('backblaze', $this->path);
```

此外，您可以通过内存中的数据创建附件实例。要实现此目的，请为`fromData`方法提供一个闭包。闭包应返回表示附件的原始数据：

```php
return Attachment::fromData(fn () => $this->content, 'Photo Name');
```

Laravel还提供了您可以用来自定义附件的其他方法。例如，您可以使用`as`和`withMime`方法来自定义文件名和MIME类型：

```php
return Attachment::fromPath('/path/to/file')
    ->as('Photo Name')
    ->withMime('image/jpeg');
```

<a name="headers"></a>
### 标头

有时您可能需要将附加标头附加到传出消息中。例如，您可能需要设置自定义`Message-Id`或其他任意文本标题。

要实现此目的，请在您的邮件上定义一个`headers`方法。 `headers`方法应该返回一个`Illuminate\Mail\Mailables\Headers`实例。该类接受`messageId`、`references`、`text`参数。当然，您可以仅提供特定消息所需的参数：

```php
use Illuminate\Mail\Mailables\Headers;

/**
 * Get the message headers.
 */
public function headers(): Headers
{
    return new Headers(
        messageId: 'custom-message-id@example.com',
        references: ['previous-message@example.com'],
        text: [
            'X-Custom-Header' => 'Custom Value',
        ],
    );
}
```

<a name="tags-and-metadata"></a>
### 标签和元数据

某些第三方电子邮件提供商（例如 Mailgun 和 Postmark）支持消息“标签”和“元数据”，它们可用于对应用程序发送的电子邮件进行分组和跟踪。您可以通过`Envelope`定义将标签和元数据添加到电子邮件中：

```php
use Illuminate\Mail\Mailables\Envelope;

/**
 * Get the message envelope.
 *
 * @return \Illuminate\Mail\Mailables\Envelope
 */
public function envelope(): Envelope
{
    return new Envelope(
        subject: 'Order Shipped',
        tags: ['shipment'],
        metadata: [
            'order_id' => $this->order->id,
        ],
    );
}
```

如果您的应用程序使用 Mailgun 驱动程序，您可以查阅 Mailgun 的文档以获取有关[标签](https://documentation.mailgun.com/docs/mailgun/user-manual/tracking-messages/#tags)和[元数据](https://documentation.mailgun.com/docs/mailgun/user-manual/sending-messages/#attaching-metadata-to-messages)的更多信息。同样，也可以查阅 Postmark 文档以获取有关其支持[标签](https://postmarkapp.com/blog/tags-support-for-smtp)和[元数据](https://postmarkapp.com/support/article/1125-custom-metadata-faq)的更多信息。

如果您的应用程序使用 Amazon SES 发送电子邮件，您应该使用`metadata`方法将[SES“标签”](https://docs.aws.amazon.com/ses/latest/APIReference/API_MessageTag.html)附加到消息中。

<a name="customizing-the-symfony-message"></a>
### 自定义Symfony消息

Laravel的邮件功能由SymfonyMailer 提供支持。 Laravel允许您注册自定义回调，这些回调将在发送消息之前与Symfony消息实例一起调用。这使您有机会在发送消息之前对其进行深度自定义。为此，请在`Envelope`定义上定义一个`using`参数：

```php
use Illuminate\Mail\Mailables\Envelope;
use Symfony\Component\Mime\Email;

/**
 * Get the message envelope.
 */
public function envelope(): Envelope
{
    return new Envelope(
        subject: 'Order Shipped',
        using: [
            function (Email $message) {
                // ...
            },
        ]
    );
}
```

<a name="markdown-mailables"></a>
## Markdown 邮件

Markdown 可邮寄消息允许您利用可邮寄中的[邮件通知](/docs/{{version}}/notifications#mail-notifications)的预构建模板和组件。由于消息是用 Markdown 编写的，Laravel能够为消息呈现漂亮的、响应式的 HTML 模板，同时还自动生成纯文本副本。

<a name="generating-markdown-mailables"></a>
### 生成 Markdown 邮件

要生成具有相应 Markdown 模板的邮件，可以使用`make:mail` Artisan命令中的`--markdown`选项：

```shell
php artisan make:mail OrderShipped --markdown=mail.orders.shipped
```

然后，在其`content`方法中配置可邮寄的`Content`定义时，使用`markdown`参数而不是`view`参数：

```php
use Illuminate\Mail\Mailables\Content;

/**
 * Get the message content definition.
 */
public function content(): Content
{
    return new Content(
        markdown: 'mail.orders.shipped',
        with: [
            'url' => $this->orderUrl,
        ],
    );
}
```

<a name="writing-markdown-messages"></a>
### 编写 Markdown 消息

Markdown 邮件使用Blade组件和 Markdown 语法的组合，使您可以轻松构建邮件消息，同时利用Laravel的预构建电子邮件 UI 组件：

```blade
<x-mail::message>
# Order Shipped

Your order has been shipped!

<x-mail::button :url="$url">
View Order
</x-mail::button>

Thanks,<br>
{{ config('app.name') }}
</x-mail::message>
```

> [!NOTE]
> 编写 Markdown 电子邮件时不要使用过多的缩进。根据 Markdown 标准，Markdown 解析器会将缩进的内容呈现为代码块。

> [!WARNING]
> Blade的`{{ }}` echo 语句会转义 HTML，但不会转义 Markdown，因此用户提供的数据（例如链接和图像）中的 Markdown 语法将在电子邮件中呈现。要转义链接和图像语法，请在`AppServiceProvider`的`boot`方法中调用`Illuminate\Mail\Markdown::withSecuredEncoding()`。

<a name="button-component"></a>
#### 按钮组件

按钮组件呈现居中的按钮链接。该组件接受两个参数，一个`url`和一个可选的`color`。支持的颜色有`primary`、`success`、`error`。您可以根据需要向消息中添加任意数量的按钮组件：

```blade
<x-mail::button :url="$url" color="success">
View Order
</x-mail::button>
```

<a name="panel-component"></a>
#### 面板组件

面板组件在面板中呈现给定的文本块，该面板的背景颜色与消息的其余部分略有不同。这允许您将注意力吸引到给定的文本块：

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

您可以将所有 Markdown 邮件组件导出到您自己的应用程序中进行自定义。导出组件，使用`vendor:publish` Artisan命令发布`laravel-mail`资源标签：

```shell
php artisan vendor:publish --tag=laravel-mail
```

该命令会将Markdown邮件组件发布到`resources/views/vendor/mail`目录下。 `mail`目录将包含`html`和`text`目录，每个目录都包含每个可用组件的各自表示。您可以根据自己的喜好自由定制这些组件。

<a name="customizing-the-css"></a>
#### 自定义 CSS

导出组件后，`resources/views/vendor/mail/html/themes`目录下会包含一个`default.css`文件。您可以在此文件中自定义 CSS，您的样式将自动转换为 Markdown 邮件消息的 HTML 表示形式中的内联 CSS 样式。

如果您想为Laravel的Markdown组件构建一个全新的主题，您可以在`html/themes`目录中放置一个CSS文件。命名并保存 CSS 文件后，更新应用程序的`config/mail.php`配置文件的`theme`选项以匹配新主题的名称。

要为单个可邮寄内容自定义主题，您可以将可邮寄类的`$theme`属性设置为发送该可邮寄内容时应使用的主题名称。

<a name="sending-mail"></a>
## 发送邮件

要发送信息，请使用`Mail` [门面](/docs/{{version}}/facades)上的`to`方法。 `to`方法接受电子邮件地址、用户实例或用户集合。如果您传递一个对象或对象集合，邮件程序在确定电子邮件收件人时将自动使用它们的`email`和`name`属性，因此请确保这些属性在您的对象上可用。一旦指定了收件人，您就可以将可邮寄类的实例传递给`send`方法：

```php
<?php

namespace App\Http\Controllers;

use App\Mail\OrderShipped;
use App\Models\Order;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Mail;

class OrderShipmentController extends Controller
{
    /**
     * Ship the given order.
     */
    public function store(Request $request): RedirectResponse
    {
        $order = Order::findOrFail($request->order_id);

        // Ship the order...

        Mail::to($request->user())->send(new OrderShipped($order));

        return redirect('/orders');
    }
}
```

发送消息时，您不仅限于指定“收件人”收件人。您可以通过将各自的方法链接在一起来自由设置“to”、“cc”和“bcc”收件人：

```php
Mail::to($request->user())
    ->cc($moreUsers)
    ->bcc($evenMoreUsers)
    ->send(new OrderShipped($order));
```

<a name="looping-over-recipients"></a>
#### 循环接收者

有时，您可能需要通过迭代收件人/电子邮件地址数组来将可邮寄邮件发送到收件人列表。然而，由于`to`方法将电子邮件地址附加到可邮寄的收件人列表中，因此循环中的每次迭代都会向每个先前的收件人发送另一封电子邮件。因此，您应该始终为每个收件人重新创建可邮寄实例：

```php
foreach (['taylor@example.com', 'dries@example.com'] as $recipient) {
    Mail::to($recipient)->send(new OrderShipped($order));
}
```

<a name="sending-mail-via-a-specific-mailer"></a>
#### 通过特定的邮件程序发送邮件

默认情况下，Laravel将使用在应用程序的`mail`配置文件中配置为`default`邮件程序的邮件程序发送电子邮件。但是，您可以使用`mailer`方法使用特定的邮件程序配置来发送消息：

```php
Mail::mailer('postmark')
    ->to($request->user())
    ->send(new OrderShipped($order));
```

<a name="queueing-mail"></a>
### 排队邮件

<a name="queueing-a-mail-message"></a>
#### 邮件消息排队

由于发送电子邮件会对应用程序的响应时间产生负面影响，因此许多开发人员选择将电子邮件排队以供后台发送。 Laravel使用其内置的[统一队列API](/docs/{{version}}/queues)使这变得容易。要对邮件消息进行排队，请在指定消息的收件人后使用`Mail`门面上的`queue`方法：

```php
Mail::to($request->user())
    ->cc($moreUsers)
    ->bcc($evenMoreUsers)
    ->queue(new OrderShipped($order));
```

此方法将自动将任务推送到队列中，以便在后台发送消息。使用此功能前，您需要[配置您的队列](/docs/{{version}}/queues)。

<a name="delayed-message-queueing"></a>
#### 延迟消息队列

如果您希望延迟发送排队的电子邮件，您可以使用`later`方法。作为其第一个参数，`later`方法接受一个`DateTime`实例，指示何时应发送消息：

```php
Mail::to($request->user())
    ->cc($moreUsers)
    ->bcc($evenMoreUsers)
    ->later(now()->plus(minutes: 10), new OrderShipped($order));
```

<a name="pushing-to-specific-queues"></a>
#### 推送到特定队列

由于使用`make:mail`命令生成的所有可邮寄类都使用`Illuminate\Bus\Queueable`trait，因此您可以在任何可邮寄类实例上调用`onQueue`和`onConnection`方法，允许您指定消息的连接和队列名称：

```php
$message = (new OrderShipped($order))
    ->onConnection('sqs')
    ->onQueue('emails');

Mail::to($request->user())
    ->cc($moreUsers)
    ->bcc($evenMoreUsers)
    ->queue($message);
```

或者，您可以使用可邮寄类上的`Connection`和`Queue`属性来指定连接和队列：

```php
use Illuminate\Queue\Attributes\Connection;
use Illuminate\Queue\Attributes\Queue;

#[Connection('sqs')]
#[Queue('emails')]
class OrderShipped extends Mailable
{
    // ...
}
```

<a name="queueing-by-default"></a>
#### 默认排队

如果您有希望始终排队的可邮寄课程，您可以在该课程上实施`ShouldQueue`契约。现在，即使你在邮寄时调用`send`方法，可邮寄仍然会排队，因为它实现了契约：

```php
use Illuminate\Contracts\Queue\ShouldQueue;

class OrderShipped extends Mailable implements ShouldQueue
{
    // ...
}
```

<a name="queued-mailables-and-database-transactions"></a>
#### 排队邮件和数据库事务

当在数据库事务内分派排队的邮件时，它们可能会在数据库事务提交之前由队列处理。发生这种情况时，您在数据库事务期间对模型或数据库记录所做的任何更新可能尚未反映在数据库中。此外，在事务中创建的任何模型或数据库记录可能不存在于数据库中。如果您的可邮寄数据依赖于这些模型，则在处理发送排队可邮寄数据的任务时可能会发生意外错误。

如果您的队列连接的`after_commit`配置选项设置为`false`，您仍然可以在发送邮件消息时调用`afterCommit`方法来指示在所有打开的数据库事务提交后应分派特定的排队邮件：

```php
Mail::to($request->user())->send(
    (new OrderShipped($order))->afterCommit()
);
```

或者，您可以从 mailable 的构造函数中调用`afterCommit`方法：

```php
<?php

namespace App\Mail;

use Illuminate\Bus\Queueable;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Mail\Mailable;
use Illuminate\Queue\SerializesModels;

class OrderShipped extends Mailable implements ShouldQueue
{
    use Queueable, SerializesModels;

    /**
     * Create a new message instance.
     */
    public function __construct()
    {
        $this->afterCommit();
    }
}
```

> [!NOTE]
> 要了解有关解决这些问题的更多信息，请查看有关[队列任务和数据库事务](/docs/{{version}}/queues#jobs-and-database-transactions)的文档。

<a name="queued-email-failures"></a>
#### 排队电子邮件失败

当排队的电子邮件失败时，排队的可邮件类上的`failed`方法将被调用（如果已定义）。导致排队电子邮件失败的`Throwable`实例将被传递给`failed`方法：

```php
<?php

namespace App\Mail;

use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Mail\Mailable;
use Illuminate\Queue\SerializesModels;
use Throwable;

class OrderDelayed extends Mailable implements ShouldQueue
{
    use SerializesModels;

    /**
     * Handle a queued email's failure.
     */
    public function failed(Throwable $exception): void
    {
        // ...
    }
}
```

<a name="rendering-mailables"></a>
## 渲染邮件

有时您可能希望捕获可邮寄邮件的 HTML 内容而不发送它。为此，您可以调用可邮寄的`render`方法。此方法将以字符串形式返回可邮寄的评估 HTML 内容：

```php
use App\Mail\InvoicePaid;
use App\Models\Invoice;

$invoice = Invoice::find(1);

return (new InvoicePaid($invoice))->render();
```

<a name="previewing-mailables-in-the-browser"></a>
### 在浏览器中预览邮件

在设计邮件模板时，可以像典型的Blade模板一样在浏览器中快速预览渲染的邮件模板，非常方便。因此，Laravel允许您直接从路由封闭或控制器退回任何邮件。当邮件返回时，它将在浏览器中呈现并显示，使您可以快速预览其设计，而无需将其发送到实际的电子邮件地址：

```php
Route::get('/mailable', function () {
    $invoice = App\Models\Invoice::find(1);

    return new App\Mail\InvoicePaid($invoice);
});
```

<a name="localizing-mailables"></a>
## 本地化邮件

Laravel允许您在请求当前区域设置之外的区域设置中发送邮件，如果邮件排队，甚至会记住该区域设置。

为了实现这一点，`Mail`门面提供了`locale`方法来设置所需的语言。当评估可邮寄模板时，应用程序将更改为此区域设置，然后在评估完成后恢复到之前的区域设置：

```php
Mail::to($request->user())->locale('es')->send(
    new OrderShipped($order)
);
```

<a name="user-preferred-locales"></a>
#### 用户首选区域设置

有时，应用程序会存储每个用户的首选区域设置。通过在您的一个或多个模型上实施`HasLocalePreference`契约，您可以指示Laravel在发送邮件时使用此存储的区域设置：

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

实现该接口后，Laravel在向模型发送邮件和通知时将自动使用首选区域设置。因此，使用该接口时无需调用`locale`方法：

```php
Mail::to($request->user())->send(new OrderShipped($order));
```

<a name="testing-mailables"></a>
## 测试

<a name="testing-mailable-content"></a>
### 测试可邮寄内容

Laravel提供了多种检查邮件结构的方法。此外，Laravel提供了几种方便的方法来测试您的邮件是否包含您期望的内容：

```php tab=Pest
use App\Mail\InvoicePaid;
use App\Models\User;

test('mailable content', function () {
    $user = User::factory()->create();

    $mailable = new InvoicePaid($user);

    $mailable->assertFrom('jeffrey@example.com');
    $mailable->assertTo('taylor@example.com');
    $mailable->assertHasCc('abigail@example.com');
    $mailable->assertHasBcc('victoria@example.com');
    $mailable->assertHasReplyTo('tyler@example.com');
    $mailable->assertHasSubject('Invoice Paid');
    $mailable->assertHasTag('example-tag');
    $mailable->assertHasMetadata('key', 'value');

    $mailable->assertSeeInHtml($user->email);
    $mailable->assertDontSeeInHtml('Invoice Not Paid');
    $mailable->assertSeeInOrderInHtml(['Invoice Paid', 'Thanks']);

    $mailable->assertSeeInText($user->email);
    $mailable->assertDontSeeInText('Invoice Not Paid');
    $mailable->assertSeeInOrderInText(['Invoice Paid', 'Thanks']);

    $mailable->assertHasAttachment('/path/to/file');
    $mailable->assertHasAttachment(Attachment::fromPath('/path/to/file'));
    $mailable->assertHasAttachedData($pdfData, 'name.pdf', ['mime' => 'application/pdf']);
    $mailable->assertHasAttachmentFromStorage('/path/to/file', 'name.pdf', ['mime' => 'application/pdf']);
    $mailable->assertHasAttachmentFromStorageDisk('s3', '/path/to/file', 'name.pdf', ['mime' => 'application/pdf']);
});
```

```php tab=PHPUnit
use App\Mail\InvoicePaid;
use App\Models\User;

public function test_mailable_content(): void
{
    $user = User::factory()->create();

    $mailable = new InvoicePaid($user);

    $mailable->assertFrom('jeffrey@example.com');
    $mailable->assertTo('taylor@example.com');
    $mailable->assertHasCc('abigail@example.com');
    $mailable->assertHasBcc('victoria@example.com');
    $mailable->assertHasReplyTo('tyler@example.com');
    $mailable->assertHasSubject('Invoice Paid');
    $mailable->assertHasTag('example-tag');
    $mailable->assertHasMetadata('key', 'value');

    $mailable->assertSeeInHtml($user->email);
    $mailable->assertDontSeeInHtml('Invoice Not Paid');
    $mailable->assertSeeInOrderInHtml(['Invoice Paid', 'Thanks']);

    $mailable->assertSeeInText($user->email);
    $mailable->assertDontSeeInText('Invoice Not Paid');
    $mailable->assertSeeInOrderInText(['Invoice Paid', 'Thanks']);

    $mailable->assertHasAttachment('/path/to/file');
    $mailable->assertHasAttachment(Attachment::fromPath('/path/to/file'));
    $mailable->assertHasAttachedData($pdfData, 'name.pdf', ['mime' => 'application/pdf']);
    $mailable->assertHasAttachmentFromStorage('/path/to/file', 'name.pdf', ['mime' => 'application/pdf']);
    $mailable->assertHasAttachmentFromStorageDisk('s3', '/path/to/file', 'name.pdf', ['mime' => 'application/pdf']);
}
```

正如您所期望的，“HTML”断言断言您的可邮寄的 HTML 版本包含给定的字符串，而“文本”断言断言您的可邮寄的纯文本版本包含给定的字符串。

<a name="testing-mailable-sending"></a>
### 测试可邮寄发送

我们建议将可邮寄内容的测试与断言给定可邮寄内容“发送”给特定用户的测试分开进行。通常，可邮寄内容与您正在测试的代码无关，只需断言Laravel被指示发送给定可邮寄就足够了。

您可以使用`Mail`门面的`fake`方法来阻止邮件发送。调用`Mail`门面的`fake`方法后，您可以断言邮件已被指示发送给用户，甚至检查邮件收到的数据：

```php tab=Pest
<?php

use App\Mail\OrderShipped;
use Illuminate\Support\Facades\Mail;

test('orders can be shipped', function () {
    Mail::fake();

    // Perform order shipping...

    // Assert that no mailables were sent...
    Mail::assertNothingSent();

    // Assert that a mailable was sent...
    Mail::assertSent(OrderShipped::class);

    // Assert a mailable was sent twice...
    Mail::assertSent(OrderShipped::class, 2);

    // Assert a mailable was sent to an email address...
    Mail::assertSent(OrderShipped::class, 'example@laravel.com');

    // Assert a mailable was sent to multiple email addresses...
    Mail::assertSent(OrderShipped::class, ['example@laravel.com', '...']);

    // Assert a mailable was not sent...
    Mail::assertNotSent(AnotherMailable::class);

    // Assert a mailable was sent twice...
    Mail::assertSentTimes(OrderShipped::class, 2);

    // Assert that a mailable was sent exactly once...
    Mail::assertSentOnce(OrderShipped::class);

    // Assert 3 total mailables were sent...
    Mail::assertSentCount(3);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Mail\OrderShipped;
use Illuminate\Support\Facades\Mail;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_orders_can_be_shipped(): void
    {
        Mail::fake();

        // Perform order shipping...

        // Assert that no mailables were sent...
        Mail::assertNothingSent();

        // Assert that a mailable was sent...
        Mail::assertSent(OrderShipped::class);

        // Assert a mailable was sent twice...
        Mail::assertSent(OrderShipped::class, 2);

        // Assert a mailable was sent to an email address...
        Mail::assertSent(OrderShipped::class, 'example@laravel.com');

        // Assert a mailable was sent to multiple email addresses...
        Mail::assertSent(OrderShipped::class, ['example@laravel.com', '...']);

        // Assert a mailable was not sent...
        Mail::assertNotSent(AnotherMailable::class);

        // Assert a mailable was sent twice...
        Mail::assertSentTimes(OrderShipped::class, 2);

        // Assert that a mailable was sent exactly once...
        Mail::assertSentOnce(OrderShipped::class);

        // Assert 3 total mailables were sent...
        Mail::assertSentCount(3);
    }
}
```

如果您在后台排队等待投递邮件，您应该使用`assertQueued`方法而不是`assertSent`：

```php
Mail::assertQueued(OrderShipped::class);
Mail::assertQueuedOnce(OrderShipped::class);
Mail::assertNotQueued(OrderShipped::class);
Mail::assertNothingQueued();
Mail::assertQueuedCount(3);
```

您还可以使用`assertOutgoingCount`方法断言已发送或排队的邮件总数：

```php
Mail::assertOutgoingCount(3);
```

您可以将闭包传递给`assertSent`、`assertNotSent`、`assertQueued`或`assertNotQueued`方法，以断言已发送的邮件已通过给定的“真实性测试”。如果发送的至少一份邮件通过了给定的真实性测试，则断言将成功：

```php
Mail::assertSent(function (OrderShipped $mail) use ($order) {
    return $mail->order->id === $order->id;
});
```

当调用`Mail`门面的断言方法时，所提供的闭包接受的可邮寄实例公开了用于检查可邮寄的有用方法：

```php
Mail::assertSent(OrderShipped::class, function (OrderShipped $mail) use ($user) {
    return $mail->hasTo($user->email) &&
           $mail->hasCc('...') &&
           $mail->hasBcc('...') &&
           $mail->hasReplyTo('...') &&
           $mail->hasFrom('...') &&
           $mail->hasSubject('...') &&
           $mail->hasMetadata('order_id', $mail->order->id) &&
           $mail->usesMailer('ses');
});
```

可邮寄实例还包括几种用于检查可邮寄附件的有用方法：

```php
use Illuminate\Mail\Mailables\Attachment;

Mail::assertSent(OrderShipped::class, function (OrderShipped $mail) {
    return $mail->hasAttachment(
        Attachment::fromPath('/path/to/file')
            ->as('name.pdf')
            ->withMime('application/pdf')
    );
});

Mail::assertSent(OrderShipped::class, function (OrderShipped $mail) {
    return $mail->hasAttachment(
        Attachment::fromStorageDisk('s3', '/path/to/file')
    );
});

Mail::assertSent(OrderShipped::class, function (OrderShipped $mail) use ($pdfData) {
    return $mail->hasAttachment(
        Attachment::fromData(fn () => $pdfData, 'name.pdf')
    );
});
```

您可能已经注意到，有两种断言邮件未发送的方法：`assertNotSent`和`assertNotQueued`。有时您可能希望断言没有邮件被发送**或**排队。为此，您可以使用`assertNothingOutgoing`和`assertNotOutgoing`方法：

```php
Mail::assertNothingOutgoing();

Mail::assertNotOutgoing(function (OrderShipped $mail) use ($order) {
    return $mail->order->id === $order->id;
});
```

<a name="mail-and-local-development"></a>
## 邮件和本地开发

在开发发送电子邮件的应用程序时，您可能不希望实际将电子邮件发送到实时电子邮件地址。 Laravel提供了几种在本地开发过程中“禁用”实际发送电子邮件的方法。

<a name="log-driver"></a>
#### 日志驱动程序

`log`邮件驱动程序不会发送您的电子邮件，而是将所有电子邮件写入您的日志文件以供检查。通常，该驱动程序仅在本地开发期间使用。有关按环境配置应用程序的更多信息，请查看[配置文档](/docs/{{version}}/configuration#environment-configuration)。

<a name="mailtrap"></a>
#### HELO / Mailtrap 电子邮件沙箱 / Mailpit

或者，您可以使用[HELO](https://usehelo.com)或[Mailtrap 电子邮件沙箱](https://mailtrap.io/email-sandbox/)等服务以及`smtp`驱动程序将您的电子邮件发送到“虚拟”邮箱，您可以在真实的电子邮件客户端中查看它们。这种方法的好处是允许您在 Mailtrap Email Sandbox 的消息查看器中实际检查最终电子邮件。

如果您使用[Laravel Sail](/docs/{{version}}/sail)，您可以使用[Mailpit](https://github.com/axllent/mailpit)预览您的信息。当Sail运行时，您可以访问Mailpit界面：`http://localhost:8025`。

<a name="using-a-global-to-address"></a>
#### 使用全局`to`地址

最后，您可以通过调用`Mail`门面提供的`alwaysTo`方法来指定全局“to”地址。通常，应从应用程序服务提供商之一的`boot`方法调用此方法：

```php
use Illuminate\Support\Facades\Mail;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    if ($this->app->environment('local')) {
        Mail::alwaysTo('taylor@example.com');
    }
}
```

当使用`alwaysTo`方法时，邮件消息中任何附加的“抄送”或“密件抄送”地址都将被删除。

<a name="events"></a>
## 事件

Laravel发送邮件消息时调度两个事件。 `MessageSending`事件在消息发送之前调度，而`MessageSent`事件在消息发送后调度。请记住，这些事件是在邮件“发送”时调度的，而不是在邮件排队时调度的。您可以在应用程序中为这些事件创建[事件监听器](/docs/{{version}}/events)：

```php
use Illuminate\Mail\Events\MessageSending;
// use Illuminate\Mail\Events\MessageSent;

class LogMessage
{
    /**
     * Handle the event.
     */
    public function handle(MessageSending $event): void
    {
        // ...
    }
}
```

<a name="custom-transports"></a>
## 定制运输

Laravel包括各种邮件运输；但是，您可能希望编写自己的传输方式，以通过Laravel不支持开箱即用的其他服务来发送电子邮件。首先，定义一个扩展`Symfony\Component\Mailer\Transport\AbstractTransport`类的类。然后，在你的交通工具上实现`doSend`和`__toString`方法：

```php
<?php

namespace App\Mail;

use MailchimpTransactional\ApiClient;
use Symfony\Component\Mailer\SentMessage;
use Symfony\Component\Mailer\Transport\AbstractTransport;
use Symfony\Component\Mime\Address;
use Symfony\Component\Mime\MessageConverter;

class MailchimpTransport extends AbstractTransport
{
    /**
     * Create a new Mailchimp transport instance.
     */
    public function __construct(
        protected ApiClient $client,
    ) {
        parent::__construct();
    }

    /**
     * {@inheritDoc}
     */
    protected function doSend(SentMessage $message): void
    {
        $email = MessageConverter::toEmail($message->getOriginalMessage());

        $this->client->messages->send(['message' => [
            'from_email' => $email->getFrom(),
            'to' => collect($email->getTo())->map(function (Address $email) {
                return ['email' => $email->getAddress(), 'type' => 'to'];
            })->all(),
            'subject' => $email->getSubject(),
            'text' => $email->getTextBody(),
        ]]);
    }

    /**
     * Get the string representation of the transport.
     */
    public function __toString(): string
    {
        return 'mailchimp';
    }
}
```

一旦你定义了你的自定义传输，你可以通过`Mail`门面提供的`extend`方法来注册它。通常，这应该在应用程序的`AppServiceProvider`的`boot`方法中完成。 `$config`参数将被传递给`extend`方法提供的闭包。该参数将包含在应用程序的`config/mail.php`配置文件中为邮件程序定义的配置数组：

```php
use App\Mail\MailchimpTransport;
use Illuminate\Support\Facades\Mail;
use MailchimpTransactional\ApiClient;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Mail::extend('mailchimp', function (array $config = []) {
        $client = new ApiClient;

        $client->setApiKey($config['key']);

        return new MailchimpTransport($client);
    });
}
```

定义并注册自定义传输后，您可以在应用程序的`config/mail.php`配置文件中创建使用新传输的邮件程序定义：

```php
'mailchimp' => [
    'transport' => 'mailchimp',
    'key' => env('MAILCHIMP_API_KEY'),
    // ...
],
```

<a name="additional-symfony-transports"></a>
### 附加Symfony 交通

Laravel包括对一些现有Symfony维护的邮件传输的支持，例如 Mailgun 和 Postmark。但是，您可能希望扩展Laravel以支持额外的Symfony维护的传输。您可以通过Composer索取必要的Symfony邮件并通过Laravel注册运输。例如，您可以安装并注册“Brevo”（原“Sendinblue”）Symfony邮件程序：

```shell
composer require symfony/brevo-mailer symfony/http-client
```

安装 Brevo 邮件程序包后，您可以将 Brevo API 凭证的条目添加到应用程序的`services`配置文件中：

```php
'brevo' => [
    'key' => env('BREVO_API_KEY'),
],
```

接下来，您可以使用`Mail`门面的`extend`方法来注册Laravel传输。通常，这应该在服务提供商的`boot`方法中完成：

```php
use Illuminate\Support\Facades\Mail;
use Symfony\Component\Mailer\Bridge\Brevo\Transport\BrevoTransportFactory;
use Symfony\Component\Mailer\Transport\Dsn;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Mail::extend('brevo', function () {
        return (new BrevoTransportFactory)->create(
            new Dsn(
                'brevo+api',
                'default',
                config('services.brevo.key')
            )
        );
    });
}
```

注册传输后，您可以在应用程序的`config/mail.php`配置文件中创建一个使用新传输的邮件程序定义：

```php
'brevo' => [
    'transport' => 'brevo',
    // ...
],
```
