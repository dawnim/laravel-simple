# 邮件

- [简介](#introduction)
- [配置](#configuration)
    - [邮件发送器](#mailers)
    - [Resend](#resend)
        - [模板和主题](#transport-options)
    - [Amazon SES](#amazon-ses)
    - [故障转移](#failing-over)
    - [定义您自己的邮件程序](#defining-your-own-mailers)
- [编写邮件](#writing-mailables)
    - [自己构建消息](#building-the-message-yourself)
- [邮件视图](#mail-views)
    - [邮件组件](#mail-components)
    - [纯文本版本](#plain-text-versions)
    - [自定义布局](#customizing-the-layout)
    - [定制组件](#customizing-the-components)
    - [预览邮件](#previewing-mail)
- [发送邮件](#sending-mail)
    - [收件人](#recipients)
    - [邮件排队](#queueing-mail)
    - [在后台发送](#sending-in-the-background)
- [附件](#attachments)
    - [内嵌图像](#inline-images)
- [追踪和记录](#tracing-and-logging)
- [编写传输](#writing-a-transport)
- [测试](#testing)

<a name="introduction"></a>
## 简介

发送交易电子邮件（例如订单确认和密码重置）应该干净且可预测。使用`laravel::mail`，您将每种类型的电子邮件表示为可邮寄的结构，其字段填充电子邮件[视图](views.md)，并通过重新发送、Amazon SES 或自定义传输来传送。

Laravel 并没有捆绑开箱即用的 SMTP 传输，尽管应用程序和包可能会按[编写自定义传输](#writing-a-transport)加一。

<a name="configuration"></a>
## 配置

邮件配置命名默认邮件程序、发件人以及邮件程序本身。首先，将这些变量设置为`.env`：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `MAIL_MAILER` | 默认邮件程序 | `log` |
| `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` | 每封未设置自己的电子邮件的发件人 | `hello@example.com`，以`APP_NAME`命名 |
| `MAIL_QUEUE_CONNECTION`, `MAIL_QUEUE` | [排队的电子邮件](#queueing-mail)去哪里 | 默认队列连接和队列 |
| `MAIL_LOGO_URL` | 图片在[电子邮件标头](#mail-views) | 无，所以标题显示`APP_NAME` |

<a name="mailers"></a>
### 邮件发送器

每个邮件发送者通过传输发送电子邮件：

| 交通 | 描述 |
| --- | --- |
| `resend` | 通过[重新发送的API](#resend)发送。 |
| `ses` | 通过[Amazon SES](#amazon-ses)发送。需要`ses`功能。 |
| `log` | 将每封电子邮件写入应用程序日志而不是发送。 |
| `failover` | 按顺序尝试邮件，直到[故障转移](#failing-over)时有一个成功。 |

`log`邮件程序是默认设置，因此在您选择提供商之前，新应用程序不会发送任何内容。保留它以供当地发展。它在`info`处记录每封电子邮件的发件人、收件人、主题和纯文本正文，在`debug`处记录 HTML 正文，以便您可以阅读您的应用程序将发送的内容。

要通过默认邮件程序之外的邮件程序（例如`ses`邮件程序）发送一封电子邮件，请以`mail::mailer`而不是`mail::to`开头：

```rust
mail::mailer("ses").to(&customer).send(OrderShipped::new(order)?).await?;
```

<a name="resend"></a>
### Resend

[Resend](https://resend.com)只需要一个API密钥，不需要Cargo功能，因此它是从`log`邮件程序到真实电子邮件的最短路径。将`RESEND_API_KEY`设置为您的API key，然后选择邮件程序：

```ini
MAIL_MAILER=resend
RESEND_API_KEY=re_123
```

<a name="transport-options"></a>
#### 模板和主题

重新发送可以将电子邮件的设计存储为托管模板，并允许收件人按主题取消订阅。 `with`添加一个选项，只有`resend`传输读取：

```rust
use laravel::mail::{Message, resend};
use laravel::view::{data, view};

Message::new()
    .subject("Welcome to Acme")
    .with(
        resend::Template::new("welcome")
            .variable("CTA_LINK", "https://acme.test/start"),
    );

Message::new()
    .subject("What's new in October")
    .view(view("mail.changelog", data! { month => "October" }))
    .with(resend::Topic::new("product-updates"));
```

重发模板提供正文，因此第一条消息没有`view`、`html`或`text`。其他传输会忽略重新发送的选项，因此模板电子邮件在 SES 上失败，因为没有正文可发送。

<a name="amazon-ses"></a>
### Amazon SES

要通过 Amazon SES 发送，请在`Cargo.toml`中启用 Laravel 的`ses`功能：

```toml
laravel-rust = { version = "0.1", features = ["ses"] }
```

`ses`邮件内容为`AWS_DEFAULT_REGION`、`AWS_ACCESS_KEY_ID`、`AWS_SECRET_ACCESS_KEY`和`AWS_SESSION_TOKEN`。如果没有它们，它将使用 AWS 开发工具包的默认设置，例如服务器的 IAM 角色。 `SES_CONFIGURATION_SET`发送带有该配置集的每封电子邮件：

```ini
MAIL_MAILER=ses
AWS_DEFAULT_REGION=us-east-1
SES_CONFIGURATION_SET=transactional
```

<a name="failing-over"></a>
### 故障转移

当您的提供商出现中断时，故障转移邮件程序会发送备份。内置的`failover`邮件程序尝试`resend`，然后`ses`，并在其中一个失败时记录警告，然后再继续下一个。要使用它，请选择它作为您的默认邮件程序：

```ini
MAIL_MAILER=failover
```

要以不同的顺序或在其他邮件程序之间进行故障转移，[定义你自己的](#defining-your-own-mailers)`failover`邮件程序：

```rust
mail.add_mailer("failover", MailerConfig::failover(["ses", "resend"]));
```

<a name="defining-your-own-mailers"></a>
### 定义您自己的邮件程序

当您需要默认之外的另一个邮件程序时，例如用于营销电子邮件的第二个重新发送帐户，请创建`src/config/mail.rs`[配置文件](configuration.md#config-files)。从`Mail::from_env`开始，其中已经包含了上面的邮件，然后添加您的：

```rust
// src/config/mail.rs
use laravel::config::mail::{Mail, Resend};
use laravel::config::{self, Env};

#[config::section]
fn mail(env: &Env) -> Mail {
    let mut mail = Mail::from_env(env);

    mail.add_mailer("marketing", Resend::new(env.require::<String>("RESEND_MARKETING_KEY")));

    mail
}
```

然后将文件添加到`src/config/mod.rs`：

```rust
mod mail;
```

然后您可以按姓名通过邮件发送，如`mail::mailer("marketing")`。

<a name="writing-mailables"></a>
## 编写邮件

mailable 是代表一种电子邮件的结构体，通常放置在`src/mail.rs`中。派生`Mailable`以将其字段直接公开到其电子邮件视图。例如，假设您的应用程序有`Order`[模型](models.md)：

```rust
use laravel::mail::Mailable;

#[derive(Mailable)]
#[mail(subject = "Your order has shipped")]
pub struct OrderShipped {
    pub order: Order,
    pub url: String,
}
```

电子邮件的视图以 kebab 大小写的结构命名，因此`OrderShipped`呈现`resources/views/mail/order-shipped.html`。视图通过名称读取每个字段，如`{{ order.id }}`，因此每个字段的类型必须实现`Serialize`。

默认情况下，`#[derive(Mailable)]`将该视图呈现为电子邮件的 HTML 正文，并自动从中生成匹配的[纯文本版本](#plain-text-versions)，确保邮件客户端和垃圾邮件过滤器接收这两种格式，而无需维护两个单独的模板。

您可以使用`#[mail(..)]`中的选项自定义主题、HTML 视图和纯文本视图。如果省略`subject`，Laravel 会将结构体名称转换为单词（例如`"Order Shipped"`）。主题字符串还可以使用`{field}`占位符插入结构字段，并且`view`覆盖默认模板路径：

```rust
#[derive(Mailable)]
#[mail(subject = "Order #{order_id} has shipped", view = "mail.shipped")]
pub struct OrderShipped {
    pub order_id: i64,
    pub url: String,
}
```

如果您更喜欢编写专用的纯文本模板而不是使用生成的文本正文，请在`view`旁边传递`text`（或单独指定`text`以发送纯文本电子邮件）：

```rust
#[derive(Mailable)]
#[mail(
    subject = "Your order has shipped",
    view = "mail.shipped",
    text = "mail.shipped-text",
)]
pub struct OrderShipped {
    pub order: Order,
    pub url: String,
}
```

当可邮寄需要计算字段（例如路由 URL 或格式化总计）时，请在结构上定义构造函数，以便调用者不必在每次发送电子邮件时构建这些值。因为您在处理函数或任务中构造了可邮寄内容，所以构造函数可以访问`route!`、`laravel::config()`和当前请求上下文：

```rust
use laravel::prelude::*;

impl OrderShipped {
    pub fn new(order: Order) -> laravel::Result<Self> {
        let url = route!(orders::show, &order)?;

        Ok(Self { order, url })
    }
}
```

您还可以注释结构字段以直接在可邮寄内容上设置收件人和附件。 `#[mail(to)]`、`#[mail(cc)]`、`#[mail(bcc)]`和`#[mail(reply_to)]`接受任何转换为[收件人](#recipients)的类型，同时保持该字段在模板中可用，而`#[mail(attach)]`附加[`Attachment`](#attachments)而不将其传递到模板：

```rust
use laravel::mail::{Attachment, Mailable};

#[derive(Mailable)]
pub struct InvoicePaid {
    #[mail(to)]
    pub user: User,
    pub total: String,
    #[mail(attach)]
    pub pdf: Attachment,
}
```

<a name="building-the-message-yourself"></a>
### 自己构建消息

对于标签、标题或随数据变化的消息，请自行实现`Mailable`。其`build`方法返回`Message`发送：

```rust
use laravel::mail::{Mailable, Message};
use laravel::prelude::*;
use laravel::view::{data, view};

pub struct OrderShipped {
    pub order: Order,
}

impl Mailable for OrderShipped {
    fn build(&self) -> laravel::Result<Message> {
        let url = route!(orders::show, &self.order)?;

        Ok(Message::new()
            .subject(format!("Order #{} has shipped", self.order.id))
            .view(view("mail.order-shipped", data! { order => self.order, url }))
            .tag("category", "shipping"))
    }
}
```

`Message`是一个具有以下方法的构建器：

| 方法 | 套装 |
| --- | --- |
| `from` | 发件人，而不是`MAIL_FROM_ADDRESS`。 |
| `reply_to` | 回复的地址。 |
| `to`, `cc`, `bcc` | 收件人，添加到收件人的发送名称。 |
| `subject` | 主题。 |
| `view` | HTML 正文和从同一视图生成的文本正文。 |
| `html`, `text` | HTML 或纯文本正文，来自`View`或字符串。 |
| `attach` | 一个[附件](#attachments)。 |
| `embed` | 一个[内联图像](#inline-images)。 |
| `header` | 自定义标头，例如`List-Unsubscribe`。 |
| `tag` | 提供商与电子邮件一起存储的名称和值，用于过滤和 Webhook。 |
| `with` | 一个提供者的选项，例如[重新发送模板](#transport-options)。 |

`build`借用`&self`，因此[邮件假冒](#testing)可以保留测试中断言的可邮寄内容。通过引用传递字段（例如`.to(&self.user)`和`.text(&self.summary)`），并在需要时克隆拥有的值（例如`.attach(self.pdf.clone())`，因为`Attachment`便宜地共享其底层字节）。

因为`Message`本身实现了`Mailable`，所以您可以快速发送一次性电子邮件，而无需定义专用结构：

```rust
use laravel::mail::{self, Message};

mail::to("ops@example.com")
    .send(Message::new().subject("Import finished").text("The nightly import finished."))
    .await?;
```

<a name="mail-views"></a>
## 邮件视图

邮件视图是标准的[视图](views.md)存储在`resources/views`中。扩展`laravel::mail.message`将您的电子邮件包装在 Laravel 的默认响应式布局中，并带有品牌标头（显示您的徽标或链接到`APP_URL`的`APP_NAME`）和页脚。将您的电子邮件正文放在`content`块内：

```html
<!-- resources/views/mail/order-shipped.html -->
{% extends "laravel::mail.message" %}
{% import "laravel::mail.components" as mail %}

{% block content %}
    <h1>Your order shipped</h1>
    <p>
        Thanks for shopping with us! We've packed up order #{{ order.id }} and handed it
        to the carrier.
    </p>
    <p>
        Use the tracking link below for the latest updates. It may take a few hours for
        the first scan to appear.
    </p>

    {% call mail.panel() %}
        <strong>Estimated delivery</strong><br>
        {{ order.eta }}
    {% endcall %}

    {{ mail.button("Track your order", url) }}
{% endblock %}
```

邮件视图在没有当前请求的情况下呈现，因此它们不会接收会话、验证错误或与`laravel::view::share`共享的数据。

要在标题中显示您的徽标，请将`MAIL_LOGO_URL`设置为公共 URL。使用 64 像素高、最多 400 像素宽的 PNG，因为 Gmail 和 Outlook 不显示 SVG 图像。

<a name="mail-components"></a>
### 邮件组件

![一封已发送订单的电子邮件，其中包含预计交货日期范围和“跟踪订单”按钮](images/mail-order-shipped.webp)

Laravel 的内置邮件组件为您的电子邮件提供了干净、现代的设计，开箱即用，看起来很棒，并且适用于大多数应用程序，使您免于与电子邮件 HTML 和内联样式纠缠。在每个使用它们的视图中导入`laravel::mail.components`中的[宏观成分](templates.md#components-with-macros)，如上图：

| 组件 | 演出 |
| --- | --- |
| `mail.button(label, url, color="primary", align="left")` | 按钮样式的链接：黑色，或当`color`为`"secondary"`时带边框的白色。 `align`也可以取`"center"`和`"right"` |
| `{% call mail.panel() %}..{% endcall %}` | 一个将内容区分开来的盒子 |
| `{% call mail.table() %}..{% endcall %}` | HTML 的包装`<table>` |
| `{% call mail.subcopy() %}..{% endcall %}` | 正文下方有精美印刷。放入`subcopy`块 |
| `mail.header(name, url, logo=none)` | `laravel::mail.message`显示的标题行 |
| `{% call mail.footer() %}..{% endcall %}` | `laravel::mail.message`显示的页脚行 |

`laravel::mail.message`有这些块：

| 块 | 持有 | 默认 |
| --- | --- | --- |
| `content` | 电子邮件的正文 | 空 |
| `subcopy` | 小字体，例如按钮的 URL | 空 |
| `header` | 标题行 | `mail.header(app_name, app_url, logo=mail_logo)` |
| `footer` | 页脚行 | `© {{ app_name }}. All rights reserved.` |
| `head` | `<head>`中的额外标签 | 空 |

每个邮件视图都可以读取`app_name`、`app_url`、`mail_logo`、`APP_NAME`、`APP_URL`、`MAIL_LOGO_URL`。

<a name="plain-text-versions"></a>
### 纯文本版本

有些人将电子邮件视为纯文本，垃圾邮件过滤器更信任具有文本正文的电子邮件。 `view`通过使用简化的组件标记渲染模板并将 HTML 转换为纯文本，为每封电子邮件生成文本正文。上面的订单邮箱变成：

```text
Acme: https://acme.test

Your order shipped
==================

Order #42 is on its way.

    Arriving Friday

Track your order: https://acme.test/orders/42/track

© Acme. All rights reserved.
```

在第二次渲染期间，`mail_text`变量为 true，因此您自己的视图可能会遗漏文本中没有位置的标记，如`{% if not mail_text %}<img src="..." alt="">{% endif %}`中所示。要自己编写文本正文，请将视图或字符串传递给`text`，或在派生邮件上设置`text`选项。

<a name="customizing-the-layout"></a>
### 自定义布局

要为每封电子邮件提供相同的页脚、页眉或额外的 CSS，请编写您自己的基本视图。扩展`laravel::mail.message`并覆盖其块：

```html
<!-- resources/views/mail/base.html -->
{% extends "laravel::mail.message" %}
{% import "laravel::mail.components" as mail %}

{% block footer %}
    {% call mail.footer() %}
        Acme Inc. · <a href="{{ url('/settings/email') }}">Email preferences</a>
    {% endcall %}
{% endblock %}

{% block head %}
    <style>.content h1 { font-size: 20px; }</style>
{% endblock %}
```

然后扩展你的基础视图而不是`laravel::mail.message`：

```html
<!-- resources/views/mail/order-shipped.html -->
{% extends "mail.base" %}
{% import "laravel::mail.components" as mail %}

{% block content %}
    <h1>Your order shipped</h1>

    {{ mail.button("Track your order", url) }}
{% endblock %}
```

生成的文本正文也使用您的块。 `head`块中的 CSS 可以重新设置标题、段落、链接、列表和表格的样式。它无法更改组件的颜色，因为某些邮件客户端会忽略`<style>`块，因此组件会内联设置其样式。要改变这些，[复制组件](#customizing-the-components)。

<a name="customizing-the-components"></a>
### 定制组件

要更改组件或框架本身，请将框架的视图从其`resources/views/mail/`目录复制到`resources/views/vendor/laravel/mail/`，保留文件名，然后编辑您的副本。 Laravel 使用您的副本代替它自己的副本：

| 框架视图 | 你的副本 |
| --- | --- |
| `laravel::mail.components` | `resources/views/vendor/laravel/mail/components.html` |
| `laravel::mail.message` | `resources/views/vendor/laravel/mail/message.html` |
| `laravel::mail.layout` | `resources/views/vendor/laravel/mail/layout.html` |

`components.html`的副本会替换每个组件，因此请保留不更改的组件。在组件中，`{% if mail_text %}`选择文本渲染的标记。

<a name="previewing-mail"></a>
### 预览邮件

设计电子邮件时，您可以直接在浏览器中预览，而无需发送。派生`Mailable`的结构会自动实现`IntoResponse`，因此开发路由可以直接返回可邮寄的内容：

```rust
use laravel::prelude::*;

pub async fn preview(order: Order) -> laravel::Result<OrderShipped> {
    OrderShipped::new(order)
}
```

`Message`和`Email`也实现`IntoResponse`。对于手动实现`Mailable`的邮件（没有`#[derive(Mailable)]`），将其传递给`mail::render`并返回渲染的`Email`：

```rust
use laravel::mail::{self, Email};
use laravel::prelude::*;

pub async fn preview(order: Order) -> laravel::Result<Email> {
    mail::render(OrderShipped::new(order)?)
}
```

两者都会呈现电子邮件的 HTML 正文（如果存在），或者对于纯文本电子邮件则回退到其纯文本正文。

<a name="sending-mail"></a>
## 发送邮件

要发送邮件，请用`mail::to`指定收件人，然后调用`queue`、`send`或`send_background`。大多数处理函数应该`queue`发送电子邮件，这样 HTTP 响应就不会等待邮件提供商，并且队列工作进程可以重试暂时性故障：

```rust
use laravel::mail;
use laravel::prelude::*;

use crate::mail::OrderShipped;
use crate::models::Order;

pub async fn ship(Params(id): Params<i64>) -> laravel::Result<Redirect> {
    let order = Order::query().with(Order::user).find_or_fail(id).await?;

    // Ship the order...

    mail::to(&order.user).queue(OrderShipped::new(order)?).await?;

    Ok(Redirect::back())
}
```

发送取得可邮寄邮件的所有权。要在发送后继续使用某个值，请为可邮寄的内容提供一个克隆，如`OrderShipped::new(order.clone())?`。

所有三种传递方法都会在返回之前立即呈现并验证电子邮件，因此在任何内容到达您的邮件提供商之前，模板错误或无效地址都会在调用站点上出现：

- **`queue`** 将渲染的电子邮件推送到您的[队列](#queueing-mail)上，并立即返回，同时队列工作进程通过自动重试来交付邮件，从而在崩溃和部署中幸存下来。
- **`send`** 同步发送电子邮件并等待提供商的响应，这在控制台命令或已经处理重试的后台任务中很有用：

```rust
mail::to(&order.user).send(OrderShipped::new(order)?).await?;
```

- **`send_background`** 生成一个进程内任务来传递电子邮件，而无需等待提供者或需要队列工作进程，尽管它不会重试或在重新启动后继续存在。

如果邮件已使用`#[mail(to)]`定义其收件人，则可以完全跳过`mail::to`并将邮件直接传递给`mail::queue`、`mail::send`或`mail::send_background`：

```rust
mail::queue(InvoicePaid { user, total, pdf }).await?;
```

<a name="recipients"></a>
### 收件人

`to`、`cc`和`bcc`接受`&str`、`String`、`(email, name)`对、`Address`或数组、`Vec`或它们的切片。要直接发送给您的用户，请执行一次`From<&User> for Address`，例如`src/models/user.rs`：

```rust
use laravel::mail::Address;

impl From<&User> for Address {
    fn from(user: &User) -> Self {
        Address::new(&user.email).with_name(&user.name)
    }
}
```

实施后，您可以将`&User`（以及加载的关系，如`&order.user`或`&team.members`、纯电子邮件字符串、`(email, name)`对或它们的集合）传递给`to`、`cc`和`bcc`：

```rust
mail::to(&user);
mail::to(&order.user);
mail::to(("taylor@laravel.com", "Taylor Otwell"));
mail::to(["taylor@laravel.com", "james@laravel.com"]);
mail::to(&user).cc("sales@example.com").bcc("audit@example.com");
```

相同的转换涵盖[`Authenticated<User>`](authentication.md#retrieving-the-logged-in-user)，因此处理函数可以直接发送给登录用户。例如，假设您的应用程序定义了`Welcome`可邮寄：

```rust
use laravel::auth::Authenticated;

pub async fn resend_welcome(user: Authenticated<User>) -> laravel::Result<&'static str> {
    mail::to(&user).queue(Welcome).await?;

    Ok("We've sent the welcome email again.")
}
```

<a name="queueing-mail"></a>
### 邮件排队

`queue`通过[队列工作进程](queues.md#running-the-worker)发送邮件，邮件服务商出错时工作进程会重试。在等待发送操作前，可以延迟邮件发送并选择任务投递位置。例如，在上面的`ship`处理函数中：

```rust
use laravel::time::ToSpan;

mail::to(&order.user)
    .queue(OrderShipped::new(order)?)
    .delay(10.minutes())
    .on_connection("redis")
    .on_queue("mail")
    .await?;
```

当您对电子邮件进行排队时，Laravel 会呈现电子邮件，并使用您的应用程序密钥对其进行加密，因此密码重置链接和其他机密在队列中是安全的。与每个任务一样，电子邮件等待当前的[数据库事务](queues.md#database-transactions)提交，并且回滚会丢弃它。

当您将其排队时，电子邮件的内容是固定的，因此延迟的电子邮件会显示当时的顺序。当电子邮件必须显示发送时的数据时，请派出您自己的[任务](queues.md)来加载数据并调用`send`：

```rust
use laravel::mail;
use laravel::queue::{Queueable, job};

#[derive(Queueable)]
pub struct SendDeliveryUpdate {
    pub order_id: i64,
}

#[job]
impl SendDeliveryUpdate {
    async fn handle(self) -> laravel::Result<()> {
        let order = Order::query()
            .with(Order::user)
            .find_or_fail(self.order_id)
            .await?;

        mail::to(&order.user).send(OrderShipped::new(order)?).await?;

        Ok(())
    }
}
```

<a name="sending-in-the-background"></a>
### 在后台发送

如果您想发送电子邮件而无需等待邮件提供商且无需运行队列工作进程，请调用`send_background`。与`send`和`queue`不同，`send_background`是同步的（不需要`.await`），因为它立即呈现电子邮件并将传递交给正在进行的后台任务：

```rust
mail::to(&order.user).send_background(OrderShipped::new(order)?)?;
```

如果在数据库事务内调用，则后台发送会等到事务提交后再发送电子邮件，并且会自动报告任何发送错误。由于后台任务不会持久化，因此它们不会在失败时重试，并且不会在进程重新启动或部署后继续存在，因此对于必须可靠传递的电子邮件使用[`queue`](#queueing-mail)。

<a name="attachments"></a>
## 附件

要将文件附加到派生邮件，请添加用`#[mail(attach)]`注释的`Attachment`字段（或在[手动构建`Message`](#building-the-message-yourself)时添加链`.attach(..)`）：

```rust
use laravel::mail::{self, Attachment, Mailable};

#[derive(Mailable)]
#[mail(subject = "Invoice #{number}")]
pub struct InvoicePaid {
    pub number: i64,
    #[mail(attach)]
    pub invoice: Attachment,
    #[mail(attach)]
    pub terms: Attachment,
}

mail::to(&user)
    .queue(InvoicePaid {
        number,
        invoice: Attachment::from_bytes(pdf, format!("Invoice-{number}.pdf")),
        terms: Attachment::from_path("resources/terms.pdf"),
    })
    .await?;
```

电子邮件的附件总计最多可达 25 MiB。您可以将`.name(..)`和`.content_type(..)`链接到任意`Attachment`上，以覆盖向收件人显示的文件名和 MIME 类型（默认情况下，名称来自路径或 URL，MIME 类型从扩展名推断）。

#### 从磁盘或 URL 附加文件

使用`Attachment::from_path`附加应用程序附带的文件（相对于应用程序基本路径），或使用`Attachment::from_url`通过 HTTPS 附加远程文件。发送电子邮件时两者都会读取文件：

```rust
let terms = Attachment::from_path("resources/terms.pdf");

let guide = Attachment::from_url("https://acme.test/guides/onboarding.pdf")
    .name("Onboarding.pdf")
    .content_type("application/pdf");
```

#### 附加内存中的字节并上传

当内存中已有文件内容时（例如生成的`Vec<u8>`或`String`），请使用`Attachment::from_bytes`，或使用`Attachment::from_upload`附加[上传的文件](requests.md#files)，例如已验证表单的`receipt`字段：

```rust
let invoice = Attachment::from_bytes(pdf, format!("Invoice-{number}.pdf"));

let receipt = Attachment::from_upload(&form.receipt).await?;
```

#### 从存储附加文件

使用`Attachment::from_storage`（默认为[存储盘](filesystem.md)）或`Attachment::from_storage_disk`附加存储在磁盘或S3上的文件。

虽然`from_bytes`和`from_upload`将完整文件字节序列化到排队电子邮件的任务负载中，但存储附件仅存储文件路径并在工作进程发送电子邮件时读取文件。对于大文件的排队邮件，请先将上传的内容存储在共享磁盘上，然后用`from_storage_disk`附加：

```rust
use laravel::auth::Authenticated;
use laravel::http::UploadedFile;
use laravel::mail::{self, Attachment, Mailable};
use laravel::prelude::*;

#[derive(Mailable)]
pub struct ContractReceived {
    #[mail(attach)]
    pub contract: Attachment,
}

#[laravel::input]
#[validate(authenticated)]
pub struct StoreContract {
    #[validate(required, mimes("pdf"))]
    contract: UploadedFile,
}

pub async fn store(
    user: Authenticated<User>,
    Valid(form): Valid<StoreContract>,
) -> laravel::Result<Redirect> {
    let path = form.contract.store("mail-attachments").disk("s3").await?;

    mail::to(&user)
        .queue(ContractReceived {
            contract: Attachment::from_storage_disk("s3", path)
                .name("Contract.pdf"),
        })
        .await?;

    Ok(Redirect::back())
}
```

因为`store`生成一个随机文件名，所以链`.name(..)`让收件人看到一个友好的文件名。确保文件保留在磁盘上，直到电子邮件和任何重试完成；使用存储生命周期规则或[计划任务](scheduling.md)清理旧附件。

<a name="inline-images"></a>
### 内嵌图像

要让图片显示在邮件正文中，可用`embed`将其嵌入并指定内容 ID。HTML 正文或邮件视图通过`cid:`URL 引用它：

```rust
use laravel::mail::{Attachment, Message};

Message::new()
    .subject("Welcome to Acme")
    .embed("logo", Attachment::from_path("resources/images/logo.png"))
    .html(r#"<img src="cid:logo" alt="Acme"><p>Thanks for signing up.</p>"#)
```

<a name="tracing-and-logging"></a>
## 追踪和记录

Laravel [痕迹](tracing.md)每封电子邮件位于`mail.render`个范围和`mail.send`个范围内。这些跨度包含可邮寄的类型、邮件发送者和 ID，但不包含地址、主题或正文。排队的电子邮件的任务会继续跟踪将其排队的代码。每次成功发送还会在`laravel::mail`目标下写入`debug`行，如[框架日志行](logging.md#framework-log-lines)所述。

<a name="writing-a-transport"></a>
## 编写传输

要通过其他提供商传递电子邮件，请实现`laravel::mail::Transport`trait。例如，这个 Postmark 传输使用 Laravel 的[HTTP客户端](http-client.md)，因此您可以使用 HTTP fake 干净地测试它：

```rust
use laravel::http::client;
use laravel::mail::{Email, SentMessage, Transport};
use serde::Deserialize;
use serde_json::json;

pub struct PostmarkTransport {
    pub token: String,
}

#[derive(Deserialize)]
struct Accepted {
    #[serde(rename = "MessageID")]
    id: String,
}

impl Transport for PostmarkTransport {
    async fn send(&self, email: &Email) -> laravel::Result<SentMessage> {
        let to: Vec<String> = email.to().iter().map(ToString::to_string).collect();

        let accepted: Accepted = client::post("https://api.postmarkapp.com/email")
            .header("X-Postmark-Server-Token", &self.token)
            .json(json!({
                "From": email.from().to_string(),
                "To": to.join(","),
                "Subject": email.subject(),
                "HtmlBody": email.html(),
                "TextBody": email.text(),
            }))
            .ensure_successful()
            .await?
            .json()?;

        Ok(SentMessage::new(accepted.id))
    }
}
```

传输会收到一封 Laravel 已经渲染和验证的电子邮件。从`send`返回提供者错误，以便队列工作进程重试失败的交付。来自`ensure_successful`（除`408`、`409`或`429`之外的`4xx`回复将立即导致电子邮件失败而无需重试，因为重复请求将收到相同的拒绝。

注册传输驱动程序并在`src/app.rs`中为其添加邮件程序。驱动程序工厂在邮件程序第一次发送时延迟运行（如果您将可重复使用的传输作为crate运输，请将其注册在[服务提供商](packages.md#service-providers)内）：

```rust
// src/app.rs
use laravel::Application;
use laravel::config::mail::MailerConfig;

pub struct PostmarkConfig {
    pub token: String,
}

Application::configure()
    .with_config(|config, env| {
        config.set(PostmarkConfig {
            token: env.get("POSTMARK_TOKEN").unwrap_or_default(),
        });

        config
            .mail
            .add_mailer("postmark", MailerConfig::custom("postmark"));
    })
    .with_services(|app| {
        app.mail().extend("postmark", async |app, _mailer| {
            let token = app.config().section::<PostmarkConfig>().token.clone();

            Ok(PostmarkTransport { token })
        });
    })
```

然后选择邮件程序并在`.env`中提供其令牌：

```ini
MAIL_MAILER=postmark
POSTMARK_TOKEN=pm_123
```

自定义传输还可以通过实现`TransportOption`来定义特定于提供商的选项（例如重新发送的模板和主题）：

```rust
use laravel::mail::TransportOption;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct MessageStream(pub String);

impl TransportOption for MessageStream {
    const NAME: &'static str = "postmark.message_stream";
}
```

用`with`构建`Message`时附加该选项，然后使用`email.option`在你的交通工具的`send`方法中读取它：

```rust
// When building the message...
Message::new()
    .subject("Product updates")
    .view(view("mail.updates", data! {}))
    .with(MessageStream("broadcast".into()));

// Inside PostmarkTransport::send...
let stream = email
    .option::<MessageStream>()?
    .map(|option| option.0)
    .unwrap_or_else(|| "outbound".into());
```

<a name="testing"></a>
## 测试

当您测试发送电子邮件的代码时，您想知道它发送了哪封电子邮件以及发送给谁，而无需联系提供商。 `mail::fake()`记录电子邮件而不是发送它。假冒者将每个可邮寄内容与其呈现的电子邮件一起保留，因此您的断言可以检查可邮寄内容的字段以及视图。它还读取带有`from_path`或`from_storage`附加的每个文件，因此模板错误或丢失附件会导致测试失败，即使对于您排队的电子邮件也是如此：

```rust
use laravel::mail;
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn shipping_an_order_emails_the_customer(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    let order = create!(Order { user_id: user.id, total: 2500 }).await?;

    let mail = mail::fake();

    app.post(format!("/orders/{}/ship", order.id)).await.assert_redirect();

    mail.assert_queued_where::<OrderShipped>(|queued| {
        queued.mailable().order.id == order.id
            && queued.has_to("taylor@laravel.com")
    });

    Ok(())
}
```

`send`和`send_background`计为已发送，`queue`计为已排队：

| 方法 | 断言或返回 |
| --- | --- |
| `assert_sent::<T>()`, `assert_queued::<T>()` | 类型`T`的邮件已发送或排队至少一次 |
| `assert_sent_where::<T>(predicate)`, `assert_queued_where::<T>(predicate)` | 已发送或已排队的类型为`T`的电子邮件与谓词匹配 |
| `assert_sent_times::<T>(count)`, `assert_queued_times::<T>(count)` | 类型为`T`的邮件已发送或排队恰好`count`次 |
| `assert_not_sent::<T>()` | 没有发送或排队类型为`T`的邮件 |
| `assert_nothing_sent()` | 没有发送或排队的电子邮件 |
| `sent::<T>()`, `queued::<T>()` | 每封发送或排队的类型为`T`的电子邮件及其可邮寄的邮件，按顺序排列 |

传递给`assert_sent_where`或`assert_queued_where`的谓词接收录制的电子邮件，其中提供`subject()`、`html()`、`text()`、`has_to`、`has_cc`、`has_bcc`和`mailable()`来检查渲染的消息和原始邮件的字段：

```rust
mail.assert_sent_where::<OrderShipped>(|sent| {
    sent.has_to("taylor@laravel.com")
        && sent.has_cc("sales@example.com")
        && sent.subject() == "Your order has shipped"
        && sent.html().is_some_and(|html| html.contains("Track your order"))
        && sent.mailable().order.id == order.id
});
```

对于排队的电子邮件，谓词还可以通过`connection()`、`queue()`和`delay()`验证配置了哪个队列连接、队列名称和延迟：

```rust
mail.assert_queued_where::<OrderShipped>(|queued| {
    queued.connection() == "redis"
        && queued.queue() == "mail"
        && queued.delay() == 10.minutes()
});
```

要在不经过路由的情况下单独测试可邮寄内容，请使用`mail::render`渲染它并检查返回的`Email`：

```rust
let email = mail::render(OrderShipped::new(order)?)?;

assert_eq!(email.subject(), "Your order has shipped");
assert!(email.text().unwrap().contains("Order #42 is on its way."));
```
