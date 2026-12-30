# 通知

- [简介](#introduction)
- [撰写通知](#writing-notifications)
    - [邮件消息](#mail-messages)
    - [短信](#sms-messages)
    - [Slack消息](#slack-messages)
- [须通知的事项](#notifiables)
- [发送通知](#sending-notifications)
    - [排队通知](#queueing-notifications)
- [为每个通知选择渠道](#choosing-channels)
- [扩展包通知渠道](#package-channels)
    - [通过扩展包通知渠道发送](#sending-through-a-package-channel)
    - [编写频道](#writing-a-channel)
- [测试](#testing)

<a name="introduction"></a>
## 简介

客户支付发票后，你可能既要发送邮件和短信，还要在其团队的 Slack 频道发布付款消息。通知只需描述一次事件，再为每个渠道构建消息；Laravel 会将这些消息发送给你指定的每个用户或团队。

Laravel 通过电子邮件、短信、Slack 和[定制扩展包通知渠道](#package-channels)（例如 Discord）发送通知。电子邮件使用[邮件](mail.md)，短信使用[SMS](sms.md)，继承了这些指南的配置和队列，因此请先配置您计划使用的每个通道。

保持通知简短且信息丰富。要发送一封带有自己的布局和附件（例如订单收据）的电子邮件，请直接发送[可邮寄的](mail.md)。

<a name="writing-notifications"></a>
## 撰写通知

每个通知都是一个结构体，保存其消息所需的数据，与带有`#[notification]`注释的`impl`块配对。为通知支持的每个通道定义`mail`、`sms`或`slack`方法，通常在`src/notifications.rs`等模块中。

例如，假设您的应用程序有`Invoice`[模型](models.md)和`InvoicePaidEmail`[可邮寄的](#mail-messages)。当用户的发票已支付时，此通知会提醒用户：

```rust
use laravel::mail::Mailable;
use laravel::notification;

use crate::mail::InvoicePaidEmail;

pub struct InvoicePaid {
    pub invoice: Invoice,
}

#[notification]
impl InvoicePaid {
    fn mail(&self, user: &User) -> impl Mailable {
        InvoicePaidEmail { name: user.name.clone(), invoice_id: self.invoice.id }
    }

    fn sms(&self, _user: &User) -> String {
        format!("Invoice #{} is paid. Thanks!", self.invoice.id)
    }
}
```

每个方法的第二个参数是接收消息的可通知的，这里是`&User`。 `impl`中的每个方法都采用相同的可通知类型。要将通知也发送给团队，请编写第二个`#[notification]` impl，其方法采用`&Team`，就像[Slack示例](#slack-messages)一样。

通道方法是同步的，因此在发送通知之前加载您需要的任何相关模型或数据。因为 Laravel 在发送通知的处理函数或任务中调用这些方法，所以路由 URL、配置和[上下文值](context.md)可以直接使用。如果通道方法可能失败（例如生成路由 URL 时），则返回`laravel::Result`；任何错误都会在传递任何消息之前中止发送。

通知拥有自己的数据，就像[可邮寄的](mail.md#writing-mailables)一样，因此[假的](#testing)可以保留它以供测试。当发送后仍需要值时，将其克隆到通知中，如`InvoicePaid { invoice: invoice.clone() }`。

<a name="mail-messages"></a>
### 邮件消息

`mail`返回通知者收到的电子邮件。它可能是派生的可邮寄的、可邮寄的[自己构建消息](mail.md#building-the-message-yourself)或`Message`。 `InvoicePaidEmail`是一个派生的邮件，它用`name`和`invoice_id`来呈现`resources/views/mail/invoice-paid-email.html`：

```rust
use laravel::mail::Mailable;

#[derive(Mailable)]
#[mail(subject = "Invoice #{invoice_id} is paid")]
pub struct InvoicePaidEmail {
    pub name: String,
    pub invoice_id: i64,
}
```

Laravel 会自动附加通知者的电子邮件地址作为收件人，因此 mailable 不需要指定`to`。要了解有关视图、主题和附件的更多信息，请查看[邮件](mail.md#writing-mailables)指南。

<a name="sms-messages"></a>
### 短信

`sms`将文本返回为`String`或`&str`，它从您的`SMS_FROM`号中发出。要从其他号码发送，请返回`sms::Message`：

```rust
use laravel::sms;

fn sms(&self, _user: &User) -> sms::Message {
    sms::Message::new(format!("Invoice #{} is paid.", self.invoice.id)).from("+15555550199")
}
```

<a name="slack-messages"></a>
### Slack消息

`slack`返回[`slack::Message`](slack.md#writing-messages)，带有区块、按钮等块。 Slack 消息通常会发送到团队的频道而不是某个用户。例如，假设您的应用程序有一个带有`slack_channel_id`列的`Team`模型：

```rust
use laravel::notification;
use laravel::prelude::*;
use laravel::slack::{Button, Message, Section};

#[notification]
impl InvoicePaid {
    fn slack(&self, _team: &Team) -> laravel::Result<Message> {
        let url = route!(invoices::show, &self.invoice)?;
        let amount = format!("${:.2}", self.invoice.total as f64 / 100.0);

        Ok(Message::new(format!("Invoice #{} is paid", self.invoice.id))
            .section(Section::new("Invoice paid.").field("Amount", amount))
            .actions([Button::link("View invoice", url)]))
    }
}
```

消息发送至团队的[Slack路由](#notifiables)。要设置 Slack 应用程序并处理按钮点击，请查看[Slack指南](slack.md)。

<a name="notifiables"></a>
## 须通知的事项

可通知的是接收通知的类型，例如`User`或`Team`。对于其支持的每个渠道，执行`ReceivesMail`、`ReceivesSms`或`ReceivesSlack`以提供其电子邮件地址、电话号码或[Slack路由](slack.md#routing-notifications)。假设您的用户表有一个可为空的`phone`列：

```rust
use laravel::mail::Address;
use laravel::notification::{ReceivesMail, ReceivesSlack, ReceivesSms};
use laravel::slack::Route;
use laravel::sms::PhoneNumber;

impl ReceivesMail for User {
    fn mail_address(&self) -> Option<Address> {
        Some(Address::new(&self.email).with_name(&self.name))
    }
}

impl ReceivesSms for User {
    fn sms_number(&self) -> Option<PhoneNumber> {
        self.phone.as_deref().map(PhoneNumber::new)
    }
}

impl ReceivesSlack for Team {
    fn slack_route(&self) -> Option<Route> {
        self.slack_channel_id.as_deref().map(Route::channel)
    }
}
```

当这些方法之一返回`None`时，发送会跳过该可通知的通道，而不会出现错误。没有电话号码注册的用户仍然会收到电子邮件。

通知需要对其通知构建的每个通道进行实现。将`InvoicePaid`发送到没有`ReceivesSms`的类型无法编译。

<a name="sending-notifications"></a>
## 发送通知

要发送通知，请用`notification::to`指定收件人，然后调用`queue`或`send`。大多数处理函数应该[队列](#queueing-notifications)通知，以便 HTTP 响应不会等待外部提供者。该处理函数收取发票费用并通知客户：

```rust
use laravel::notification;
use laravel::prelude::*;

use crate::models::Invoice;
use crate::notifications::InvoicePaid;

pub async fn pay(Params(id): Params<i64>) -> laravel::Result<Redirect> {
    let invoice = Invoice::query()
        .with(Invoice::user)
        .find_or_fail(id)
        .await?;

    // Charge the invoice...

    notification::to(&invoice.user)
        .queue(InvoicePaid { invoice: invoice.clone() })
        .await?;

    Ok(Redirect::back())
}
```

`send`立即发送消息并等待各提供商接受。 `to`接受对单个通知的引用、通知的切片或`Vec`、引用的`Vec`、[`Authenticated<User>`](authentication.md#retrieving-the-logged-in-user)或加载的[关系](model-relationships.md#eager-loading)（例如`&invoice.user`或`&team.members`）。要同时通知多个团队：

```rust
let teams = Team::all().await?;

notification::to(&teams).send(WeeklySummary { report }).await?;
```

当单个通知为多个可通知类型实现`#[notification]`时，Rust无法从`&Vec<T>`、`&Authenticated<T>`或加载的关系包装器推断目标类型。在这种情况下，请传递切片或取消引用包装器：

```rust
let teams = Team::all().await?;

notification::to(teams.as_slice()).send(InvoicePaid { invoice }).await?;
```

<a name="queueing-notifications"></a>
### 排队通知

`queue`从[队列工作进程](queues.md#running-the-worker)发送消息，当其提供者失败时，它会重试每条消息，因此在对通知进行排队之前启动一个工作线程。在等待`queue`之前，您可以延迟消息并选择它们的任务进入的队列：

```rust
use laravel::time::ToSpan;

notification::to(&user)
    .queue(InvoicePaid { invoice })
    .delay(5.minutes())
    .on_queue("notifications")
    .await?;
```

`queue`为每个通知对象和通道调度一项任务，如[排队的邮件](mail.md#queueing-mail)和[排队短信](sms.md#queueing-messages)一样。三个用户和两个频道可以完成六项任务，并且失败的短信只会重试该短信，而不会重试电子邮件。

如果没有`on_connection`和`on_queue`，电子邮件任务使用`MAIL_QUEUE_CONNECTION`和`MAIL_QUEUE`，短信任务使用`SMS_QUEUE_CONNECTION`和`SMS_QUEUE`，Slack 和包通道任务使用默认连接和队列。

如果您将通知放入[数据库事务](database.md#transactions)内，Laravel 会等待分派任务，直到事务提交。如果事务回滚，排队的通知将被丢弃，因此用户永远不会收到有关未保存的更改的通知。

<a name="choosing-channels"></a>
## 为每个通知选择渠道

默认情况下，通知会在其`#[notification]`块中定义的每个通道上传递。但是，您可能希望让各个用户选择加入或退出特定渠道，或者根据通知的数据决定使用哪些渠道。要控制每个收件人的递送，请在通知中添加`channels`方法。例如，假设您的用户表在设置页面上配置了`sms_alerts`列：

```rust
use laravel::notification;
use laravel::notification::{Mail, Selected, Sms};

#[notification]
impl InvoicePaid {
    // `mail` and `sms` as before...

    fn channels(&self, user: &User, channels: &mut Selected<Self, User>) {
        channels.add(Mail);

        if user.sms_alerts && self.invoice.total >= 10_000 {
            channels.add(Sms);
        }
    }
}
```

`channels` 在 Laravel 构建任何消息之前，为每个可通知运行一次。它不能等待或失败，因此无法查询数据库。在发送之前将其所需的内容加载到可通知或通知中。

<a name="package-channels"></a>
## 扩展包通知渠道

您的用户可能需要 Laravel 没有渠道的通知，例如 Discord。包可以添加该频道，并且您的通知会在其电子邮件和短信旁边构建其消息。

<a name="sending-through-a-package-channel"></a>
### 通过扩展包通知渠道发送

要通过包通道发送，请在`#[notification]`实现中用`#[via(..)]`和通道类型注释方法。例如，假设`discord_notifications`包提供`Discord`通道，将`DiscordMessage`发送到 webhook URL：

```rust
use discord_notifications::{Discord, DiscordMessage};
use laravel::notification;
use laravel::notification::Receives;

#[notification]
impl InvoicePaid {
    // `mail` and `sms` as before...

    #[via(Discord)]
    fn discord(&self, _user: &User) -> DiscordMessage {
        DiscordMessage::new(format!("Invoice #{} is paid.", self.invoice.id))
    }
}
```

可通知的实现`Receives<Discord>`，其`route`方法返回包定义的目标值。假设您的用户表有一个可为空的`discord_webhook_url`列：

```rust
impl Receives<Discord> for User {
    fn route(&self) -> Option<String> {
        self.discord_webhook_url.clone()
    }
}
```

与内置频道一样，每当`Receives<Discord>::route`返回`Some`时，默认包含包频道。如果您的通知定义了[`channels`](#choosing-channels)方法来选择每个收件人的渠道，请通过将其渠道类型传递给`channels.add`来包含包渠道：

```rust
use discord_notifications::Discord;
use laravel::notification;
use laravel::notification::{Mail, Selected};

#[notification]
impl InvoicePaid {
    // `mail`, `sms`, and `discord` as before...

    fn channels(&self, user: &User, channels: &mut Selected<Self, User>) {
        channels.add(Mail);

        if user.discord_alerts {
            channels.add(Discord);
        }
    }
}
```

将通道类型传递给`channels.add`是经过类型检查的：只有当通知定义了`#[via(Discord)]`方法并且可通知实现`Receives<Discord>`时，代码才会编译。

<a name="writing-a-channel"></a>
### 编写频道

通道是一个单元结构，其`impl`上有`#[notification::channel]`。 `impl`包含一个异步`send`函数，该函数接受路由和消息，并在提供者接受消息后返回。这是该软件包将提供的 Discord 频道：

```rust
use laravel::http::client;
use laravel::notification;
use serde::{Deserialize, Serialize};

#[derive(Clone, Copy)]
pub struct Discord;

#[derive(Serialize, Deserialize)]
pub struct DiscordMessage {
    pub content: String,
}

impl DiscordMessage {
    pub fn new(content: impl Into<String>) -> Self {
        Self { content: content.into() }
    }
}

#[notification::channel(name = "discord")]
impl Discord {
    async fn send(webhook_url: String, message: DiscordMessage) -> laravel::Result<()> {
        client::post(webhook_url).json(&message).ensure_successful().await?;

        Ok(())
    }

    fn check(message: &DiscordMessage) -> laravel::Result<()> {
        if message.content.chars().count() > 2000 {
            return Err(laravel::abort_with(
                500,
                "a Discord message holds at most 2,000 characters",
            ));
        }

        Ok(())
    }
}
```

`send`的参数类型成为通道的路由和消息类型。两者都必须实现`Serialize`和`Deserialize`，因为队列任务存储它们。 `send`在应用程序的上下文中运行，因此它可以读取配置并解析服务，例如持有API令牌的[配置部分](configuration.md#your-own-config-sections)。

可选的`check`函数在通知构建时在每条消息上运行。提供者拒绝的消息会在发送它的代码和您的测试中失败，而不是在队列工作进程上失败。使用它来限制提供者文档，例如 Discord 的 2,000 个字符。

当您为自定义通道排队通知时，Laravel 会在队列任务负载中记录通道的`name`，以便工作进程知道要调用哪个通道的`send`函数。如果省略`name`，Laravel 默认为结构体的完整Rust模块路径（例如`discord_notifications::channels::Discord`）。

为您的通道提供明确的`name`可以将队列任务与模块布局分离。这样，如果您稍后将该结构移动到另一个模块或重命名它，队列中已经存在的任务将继续运行而不会失败：

```rust
#[notification::channel(name = "discord")]
impl DiscordWebhook {
    async fn send(webhook_url: String, message: DiscordMessage) -> laravel::Result<()> {
        // ...
    }
}
```

<a name="testing"></a>
## 测试

大多数测试应该检查您的代码是否发送了通知，而不是提供商发送了通知。 `notification::fake()`记录通知而不是发送通知。测试替身仍然像真实发送一样构建和呈现每条消息，因此模板错误或无效的电话号码无法通过测试：

```rust
use laravel::model::create;
use laravel::notification;
use laravel::testing::prelude::*;

#[laravel::test]
async fn paying_an_invoice_notifies_the_customer(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    let invoice = create!(Invoice { user_id: user.id, total: 120_000 }).await?;

    let notifications = notification::fake();

    app.post(format!("/invoices/{}/pay", invoice.id)).await.assert_redirect();

    notifications.assert_sent_to_where::<InvoicePaid>(&user, |sent| {
        sent.notification().invoice.id == invoice.id && sent.sms().is_none()
    });

    Ok(())
}
```

每个传递给谓词的`SentNotification`都会通过`notification()`公开原始通知，并与`queued()`一起检查它是否已排队而不是同步发送。您还可以使用`mail()`检查呈现的电子邮件或使用`mailable::<M>()`检查构建它的可邮寄结构：

```rust
notifications.assert_sent_to_where::<InvoicePaid>(&user, |sent| {
    sent.queued()
        && sent
            .mail()
            .is_some_and(|email| email.subject() == format!("Invoice #{} is paid", invoice.id))
        && sent.mailable::<InvoicePaidEmail>().is_some_and(|mail| mail.name == user.name)
});
```

当该通道被跳过以进行通知时，每个通道访问器返回`None`（例如上面的泰勒没有电话号码，所以`sent.sms()`是`None`）。短信发送后，使用`sms()`查看短信：

```rust
notifications.assert_sent_to_where::<InvoicePaid>(&user, |sent| {
    sent.sms().is_some_and(|sms| sms.text().contains("Thanks!"))
});
```

对于 Slack 和自定义包通道，将通道类型传递给`message::<C>()`以检查构建的消息：

```rust
use discord_notifications::Discord;
use laravel::notification::Slack;

notifications.assert_sent_to_where::<InvoicePaid>(&team, |sent| {
    sent.message::<Slack>()
        .is_some_and(|message| message.text().contains(&format!("Invoice #{}", invoice.id)))
});

notifications.assert_sent_to_where::<InvoicePaid>(&user, |sent| {
    sent.message::<Discord>()
        .is_some_and(|message| message.content.contains(&format!("Invoice #{}", invoice.id)))
});
```

测试替身有这些断言：

| 方法 | 断言或返回 |
| --- | --- |
| `assert_sent::<T>()` | 类型`T`的通知已发送或排队至少一次 |
| `assert_sent_to::<T>(&notifiable)` | 类型`T`的通知已发送或排队到此可通知的 |
| `assert_sent_to_where::<T>(&notifiable, predicate)` | 此通知的类型`T`的通知与谓词匹配 |
| `assert_not_sent_to::<T>(&notifiable)` | 没有类型`T`的通知被发送或排队到该通知中 |
| `assert_sent_where::<T>(predicate)` | 类型为`T`的通知，对于一个可通知的，与谓词匹配 |
| `assert_sent_times::<T>(count)` | 类型`T`的通知正好达到`count`个可通知的数量 |
| `assert_not_sent::<T>()` | 没有发送或排队类型`T`的通知 |
| `assert_nothing_sent()` | 没有发送或排队通知 |
| `sent::<T>()` | 类型`T`的每个`SentNotification`及其通知，按顺序 |

虚假记录已发送和排队的通知；用`SentNotification::queued()`来区分。

当通知假处于活动状态时，通知不会到达[邮件假冒](mail.md#testing)或[短信假冒](sms.md#testing)。如果没有它，这些测试替身就会在常规电子邮件和短信旁边记录通知消息。
