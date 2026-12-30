# SMS

- [简介](#introduction)
- [配置](#configuration)
    - [Telnyx](#telnyx)
    - [添加发件人](#adding-senders)
- [发送消息](#sending-messages)
    - [电话号码](#phone-numbers)
    - [消息排队](#queueing-messages)
- [测试](#testing)

<a name="introduction"></a>
## 简介

短信会发送给不查看电子邮件的用户，这使得它们非常适合登录代码和紧急警报。生产中`laravel::sms`模块通过[Telnyx](https://telnyx.com)发送短信，并写入开发中的日志中。

当您想要通过多个渠道（例如关于同一张已付款发票的电子邮件和短信）联系用户时，请发送[通知](notifications.md#sms-messages)。通知使用此页面上的配置发送短信。

<a name="configuration"></a>
## 配置

Laravel 从这些环境变量中读取其短信配置：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `SMS_SENDER` | 默认发件人 | `log` |
| `SMS_FROM` | 消息来自的号码、短代码或发件人 ID | 无 |
| `SMS_QUEUE_CONNECTION`, `SMS_QUEUE` | [排队的消息](#queueing-messages)去哪里 | 默认队列连接和队列 |

默认情况下，Laravel 使用`log`发送者，因此新应用程序永远不会发送真正的文本消息，除非您配置 Telnyx。它将每个收件人记录在`info`处，将邮件正文记录在`debug`处。要在本地查看消息正文（例如开发期间的登录代码），请提高 SMS 的日志级别：

```ini
LOG_LEVEL=info,laravel::sms=debug
```

<a name="telnyx"></a>
### Telnyx

在 Telnyx 门户中创建 API 密钥，然后选择`telnyx`发件人：

```ini
SMS_SENDER=telnyx
SMS_FROM=+15555550100
TELNYX_KEY=KEY0123
```

Telnyx需要知道消息来自哪个号码，因此设置`SMS_FROM`、`TELNYX_MESSAGING_PROFILE_ID`或两者都设置。仅使用消息传递配置文件时，Telnyx 从配置文件的号码池中选择一个号码。

一旦 Telnyx 接受消息，就会返回`send`，但运算符仍可能拒绝投递。例如，美国运算符会阻止来自未注册 10DLC 的号码的消息。您将在 Telnyx 门户中的消息状态中找到这些失败，而不是在`send`中的错误中。

<a name="adding-senders"></a>
### 添加发件人

如果您的应用程序需要第二个 Telnyx 帐户或消息配置文件，例如将待命警报与客户消息分开，请在`src/app.rs`中注册指定发件人：

```rust
use laravel::config::sms::Telnyx;

Application::configure()
    .with_config(|config, env| {
        let key: String = env.get("TELNYX_ALERTS_KEY").unwrap_or_default();

        config.sms.add_sender(
            "alerts",
            Telnyx::new(key)
                .messaging_profile_id("40017f8e-49bd-4f6a-a7a2-9c1b5d7a2f61")
                .from("+15555550150"),
        );
    })
```

发件人的`from`号码将取代其消息的`SMS_FROM`，未设置时回落至`SMS_FROM`。设置数字[关于消息本身](#sending-messages)会覆盖两者。

要通过`alerts`发送者发送，请将其命名为`sender`。与`send`和`queue`配合使用：

```rust
use laravel::sms;

sms::to("+15555550123").sender("alerts").send("The deploy finished.").await?;
```

<a name="sending-messages"></a>
## 发送消息

要发送短信，请将收件人号码传递至`sms::to`，将正文传递至`send`。例如，假设您的应用程序在`users`上有一个`Order`[模型](models.md)和一个可为空的`phone`列：

```rust
use laravel::prelude::*;
use laravel::sms;

pub async fn ship(Params(id): Params<i64>) -> laravel::Result<Redirect> {
    let order = Order::find_or_fail(id).await?;
    let customer = User::find_or_fail(order.user_id).await?;

    // Ship the order...

    if let Some(phone) = &customer.phone {
        sms::to(phone).send(format!("Order #{} has shipped.", order.id)).await?;
    }

    Ok(Redirect::back())
}
```

`send`等待提供者接受消息。要从`SMS_FROM`以外的号码发送，请传递`sms::Message`：

```rust
use laravel::sms::{self, Message};

sms::to("+15555550123")
    .send(Message::new("Your order shipped.").from("+15555550199"))
    .await?;
```

Laravel 在调用 Telnyx 之前会验证收件人和正文，因此无效号码或空消息会在`send`调用时立即失败。消息不会自动截断：Telnyx 将长消息分成多个段，并按每个段计费（GSM 文本最多 160 个字符，包含表情符号或非 GSM 字符时最多 70 个字符），因此请保持警报和验证码简洁。

<a name="phone-numbers"></a>
### 电话号码

收件人电话号码必须采用 E.164 格式，并带有前导`+`和国家/地区代码，例如`+15555550123`。 `sms::to`接受`&str`、`String`或`PhoneNumber`并删除格式字符，例如空格、破折号、点和括号（因此`+1 (555) 555-0123`有效）。

没有国家代码（例如`555-0123`）的号码无法验证，因为国家号码在不同国家/地区之间不明确，因此在收集时以 E.164 格式存储用户电话号码。

<a name="queueing-messages"></a>
### 消息排队

在请求期间同步发送 SMS 会增加外部网络延迟，并将请求的成功与 Telnyx 可用性联系起来。改为调用`queue`通过[队列工作进程](queues.md#running-the-worker)传递消息，失败时自动重试。在等待之前，您可以延迟交货或选择特定队列：

```rust
use laravel::sms;
use laravel::time::ToSpan;

sms::to("+15555550123")
    .queue("Your order shipped.")
    .delay(5.minutes())
    .on_queue("sms")
    .await?;
```

该任务保存使用您的应用程序密钥加密的消息，因此您可以对登录代码进行排队。与每个任务一样，它等待当前的[数据库事务](queues.md#database-transactions)提交，并且回滚会丢弃它。重试不会向客户发送两次短信，因为每次尝试都会向 Telnyx 发送相同的幂等密钥。

<a name="testing"></a>
## 测试

您不希望您的测试套件向真实的手机发送短信。 `sms::fake()`记录消息而不是发送消息，并像真正发送一样检查每一条消息，因此无效的号码仍然无法通过测试：

```rust
use laravel::model::create;
use laravel::sms;
use laravel::testing::prelude::*;

#[laravel::test]
async fn customers_hear_when_their_order_ships(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
        phone: "+15555550123",
    })
    .await?;
    let order = create!(Order { user_id: user.id, total: 2500 }).await?;
    let sms = sms::fake();

    app.post(format!("/orders/{}/ship", order.id)).await.assert_redirect();

    sms.assert_sent_where(|message| {
        message.to() == "+15555550123" && message.text().contains("has shipped")
    });

    Ok(())
}
```

测试替身将`send`计数为已发送，将`queue`计数为已排队，并且对每个计数都有断言：

| 方法 | 断言或返回 |
| --- | --- |
| `assert_sent_where(predicate)`, `assert_queued_where(predicate)` | 已发送或排队的消息与谓词匹配 |
| `assert_sent_times(count)`, `assert_queued_times(count)` | 恰好有`count`条消息已发送或排队 |
| `assert_nothing_sent()` | 没有消息被发送或排队 |
| `sent()`, `queued()` | 每条已发送或排队的消息均按顺序排列 |

谓词接收消息，有`to()`、`from()`、`text()`。排队的消息还有`connection()`、`queue()`、`delay()`，所以你可以检查它的工作会去哪里：

```rust
sms.assert_queued_where(|message| message.queue() == "sms" && message.delay() == 5.minutes());
```
