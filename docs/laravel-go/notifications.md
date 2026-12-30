# 通知

- [简介](#introduction)
- [撰写通知](#writing-notifications)
    - [邮件消息](#mail-messages)
    - [短信](#sms-messages)
    - [Slack消息](#slack-messages)
- [须通知的事项](#notifiables)
- [发送通知](#sending-notifications)
    - [排队通知](#queueing-notifications)
    - [按需通知](#on-demand-notifications)
- [为每个通知选择渠道](#choosing-channels)
- [扩展包通知渠道](#package-channels)
    - [通过扩展包通知渠道发送](#sending-through-a-package-channel)
    - [编写频道](#writing-a-channel)
- [测试](#testing)

<a name="introduction"></a>
## 简介

客户支付发票后，你可能既要发送邮件和短信，还要在其团队的 Slack 频道发布付款消息。通知只需描述一次事件，再为每个渠道构建消息；Laravel 会将这些消息发送给你指定的每个用户或团队。

Laravel 通过电子邮件、短信、Slack 和[扩展包通知渠道](#package-channels)（例如 Discord）发送通知。电子邮件使用[邮件](mail.md)，短信使用[短信](sms.md)。两个通道都使用这些指南中的配置和队列，因此请首先配置您计划使用的每个通道。

保持通知简短且信息丰富。要发送一封带有自己的布局和附件（例如订单收据）的电子邮件，请直接发送[可邮寄的](mail.md)。

<a name="writing-notifications"></a>
## 撰写通知

通知是一种保存其消息所需数据的类型。它的`Messages`方法返回`notification.Messages`，它在`Mail`字段中保存电子邮件，在`Channels`字段中保存每个其他渠道的消息，例如短信。您可以将您的通知保存在一个包中，例如`app/notifications`，每个通知一个文件。

例如，假设您的应用程序有`Invoice`[模型](models.md)和`InvoicePaidEmail`[可邮寄的](#mail-messages)。当用户的发票已支付时，此通知会提醒用户：

```go
// notifications/invoice_paid.go
package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/notification"
	"go.laravel.com/sms"

	"app/mails"
	"app/models"
)

type InvoicePaid struct {
	Invoice models.Invoice
}

func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mails.InvoicePaidEmail{Name: user.Name, InvoiceID: n.Invoice.ID},
		Channels: []any{
			sms.Text{Body: fmt.Sprintf("Invoice #%d is paid. Thanks!", n.Invoice.ID)},
		},
	}, nil
}
```

`Messages` 的第二个参数是通知接收者，这里是 `*models.User`。参数类型决定通知可以发给谁。要把相同的消息发给团队，可以再定义一种通知类型，让其 `Messages` 接收 `*models.Team`，如 [Slack 示例](#slack-messages)所示。

Laravel 在发送消息之前，会在当前处理器或任务中为每位接收者调用一次 `Messages`。可使用其中的 `ctx` 生成 URL 或读取配置。若在此处查询数据库，每位接收者都会触发一次查询。建议在发送前加载所需模型，存入通知对象的字段中。`Messages` 返回错误时，发送流程会在发出任何消息前停止。

<a name="mail-messages"></a>
### 邮件消息

`Mail`保存一位通知者收到的电子邮件。它可能是您自己的[可邮寄的](mail.md#writing-mailables)，也可能是`mail.Message`，这也是可邮寄的。 `InvoicePaidEmail`是一个邮件，它用`Name`和`InvoiceID`来呈现`resources/views/mails/invoice-paid.html`：

```go
// mails/invoice_paid.go
package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

type InvoicePaidEmail struct {
	Name      string
	InvoiceID int64
}

func (m InvoicePaidEmail) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Invoice #%d is paid", m.InvoiceID),
		View:    "mails.invoice-paid",
		Data:    m,
	}
}
```

Laravel 会自动将电子邮件地址发送至通知者的[邮件地址](#notifiables)，因此邮件不会指定收件人。要了解有关视图、主题和附件的更多信息，请查看[邮件指南](mail.md#writing-mailables)。

<a name="sms-messages"></a>
### 短信

短信是通知的`Channels`中的`sms.Text`。 Laravel 从您的`SMS_FROM`号码发送`Body`。要从其他号码发送，请设置文本的`From`：

```go
sms.Text{Body: fmt.Sprintf("Invoice #%d is paid.", n.Invoice.ID), From: "+15555550199"}
```

<a name="slack-messages"></a>
### Slack消息

Slack 消息通过通知的 `Channels` 字段传入 [`slack.Message`](slack.md#writing-messages)，其中可以包含分区和按钮等内容。要向团队频道发送通知，可让 `Messages` 接收团队对象。例如，假设 `Team` 模型有一个 `slack_channel_id` 列。下面的通知展示发票金额，并提供跳转到发票页的按钮。

```go
// notifications/team_invoice_paid.go
package notifications

import (
	"context"

	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/urls"

	"app/models"
)

type TeamInvoicePaid struct {
	Invoice models.Invoice
}

func (n TeamInvoicePaid) Messages(ctx context.Context, team *models.Team) (notification.Messages, error) {
	link, err := urls.Route(ctx, "invoices.show", n.Invoice.ID)
	if err != nil {
		return notification.Messages{}, err
	}
	amount := slack.Markdownf("$%.2f", float64(n.Invoice.Total)/100)

	return notification.Messages{
		Channels: []any{slack.Message{
			Text: slack.Markdownf("Invoice #%d is paid", n.Invoice.ID),
			Blocks: []slack.Block{
				slack.Section{
					Text:   "Invoice paid.",
					Fields: []slack.Field{{Label: "Amount", Value: amount}},
				},
				slack.Actions{Elements: []slack.Element{
					slack.Button{Label: "View invoice", URL: link},
				}},
			},
		}},
	}, nil
}
```

消息发送至团队的[Slack路由](#notifiables)。要设置 Slack 应用程序并处理按钮点击，请查看[Slack指南](slack.md)。

<a name="notifiables"></a>
## 须通知的事项

可通知的是接收通知的类型，例如`*models.User`或`*models.Team`。对于它支持的每个渠道，通知者都有`MailAddress`、`SMSNumber`或`SlackRoute`方法来返回其电子邮件地址、电话号码或[Slack路由](slack.md#routing-notifications)。假设你的users表还有一个`phone`列，其中保存着[E.164表单](sms.md#phone-numbers)中的数字或者为空，而你的teams表有一个`slack_channel_id`列：

```go
// models/user.go
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) SMSNumber() string {
	return u.Phone
}

// models/team.go
func (t Team) SlackRoute() slack.Route {
	return slack.Route{Channel: t.SlackChannelID}
}
```

当这些方法之一返回其零值（例如空电话号码）时，发送会跳过该可通知的通道，而不会出现错误。没有电话号码注册的用户仍然会收到电子邮件。

通知需要为其通知构建的每个通道提供一个方法。如果`User`没有`SMSNumber`方法，则发送`InvoicePaid`（它会构建一条短信）会出现panic并命名要实现的接口，此处为`sms.Notifiable`。

<a name="sending-notifications"></a>
## 发送通知

要发送通知，请将请求、通知及其通知项传递给`notification.Queue`或`notification.Send`。大多数处理函数应该[队列](#queueing-notifications)通知，以便 HTTP 响应不会等待外部提供者。该处理函数收取发票费用并通知客户：

```go
// handlers/invoices/pay.go
package invoices

import (
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
)

func Pay(r *web.Request) *web.Response {
	invoice, err := model.FromRoute[models.Invoice](r)
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Find[models.User](r, invoice.UserID)
	if err != nil {
		return web.Fail(err)
	}

	// Charge the invoice...

	if err := notification.Queue(r, notifications.InvoicePaid{Invoice: invoice}, &customer); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

`Send`立即投递消息并等待各提供商接受。 [命令](console.md)、一份工作或一个监听器会传递它收到的`ctx`来代替`r`。这两个函数都可以接受任意数量的通知，当您从查询中获得一部分模型时，例如`[]models.Team`，请将其直接传递给`notification.QueueAll`或`notification.SendAll`：

```go
err := notification.SendAll(ctx, notifications.WeeklySummary{Report: report}, teams)
```

<a name="queueing-notifications"></a>
### 排队通知

`Queue`从[队列工作进程](queues.md#running-the-worker)发送消息，当其提供者失败时，它会重试每条消息，因此在对通知进行排队之前启动一个工作线程。您可以延迟消息并选择它们的任务进入的队列，从`notification.Delay`、`notification.OnQueue`或`notification.OnConnection`开始，并将其他消息链接在`Queue`之前：

```go
err := notification.OnQueue("notifications").
	Delay(5*time.Minute).
	Queue(r, notifications.InvoicePaid{Invoice: invoice}, &customer)
```

`Queue`立即构建并渲染每条消息，因此模板错误不会对任何内容进行排队。然后它为每个通知和通道分派一项任务，如[排队的邮件](mail.md#queueing-mail)和[排队短信](sms.md#queueing-messages)所做的那样。三个用户和两个频道可以完成六项任务，并且失败的短信只会重试该短信，而不会重试电子邮件。

未指定 `OnConnection` 和 `OnQueue` 时，邮件任务使用 `MAIL_QUEUE_CONNECTION` 和 `MAIL_QUEUE`，短信任务使用 `SMS_QUEUE_CONNECTION` 和 `SMS_QUEUE`，Slack 和扩展包通道的任务使用默认连接和队列。邮件任务还遵循 [`MAIL_TRIES` 和 `MAIL_BACKOFF`](mail.md#queueing-mail) 的设置。

如果您将通知放入[数据库事务](database.md#transactions)内，并传递事务的`ctx`，Laravel 将等待分派任务，直到事务提交。如果事务回滚，排队的通知将被丢弃，因此用户永远不会收到有关未保存的更改的通知。 `Send`不等待提交，因此将您在事务内发送的通知排队。

<a name="on-demand-notifications"></a>
### 按需通知

有时您需要通知不是您的模型之一的人，例如您的运营团队的邮箱。 `notification.Routes`是将每个频道的名称映射到该频道上的地址的通知。例如，导入数据的[命令](console.md)可以告诉操作导入何时完成：

```go
ops := notification.Routes{
	"mail":  mail.Addr("ops@example.com", "Operations"),
	"slack": slack.Route{Channel: "C0123ABCDEF"},
}

err := notification.Send(ctx, notifications.ImportFinished{Rows: count}, ops)
```

将`mail.Address`用作`"mail"`，将电话号码字符串用作`"sms"`，将`slack.Route`用作`"slack"`。 Laravel 会跳过路由未命名的每个通道。您按需发送的通知将`notification.Routes`作为其`Messages`参数：

```go
func (n ImportFinished) Messages(ctx context.Context, ops notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail:     mail.Message{Subject: fmt.Sprintf("Imported %d rows", n.Rows)},
		Channels: []any{slack.Message{Text: slack.Markdownf("Imported %d rows", n.Rows)}},
	}, nil
}
```

<a name="choosing-channels"></a>
## 为每个通知选择渠道

默认情况下，通知者会在每个填写`Messages`的通道上收到一条消息。但是，您可能希望让各个用户选择加入或退出特定渠道，或者根据通知的数据决定使用哪些渠道。因为`Messages`接收到可通知的内容，所以它可以为该接收者留下频道的消息。例如，假设您的用户表在设置页面上配置了`sms_alerts`列：

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	messages := notification.Messages{
		Mail: mails.InvoicePaidEmail{Name: user.Name, InvoiceID: n.Invoice.ID},
	}

	if user.SMSAlerts && n.Invoice.Total >= 10_000 {
		text := sms.Text{Body: fmt.Sprintf("Invoice #%d is paid.", n.Invoice.ID)}
		messages.Channels = append(messages.Channels, text)
	}

	return messages, nil
}
```

在此示例中，每个用户都会收到电子邮件，并且只有打开文本警报的用户才会收到文本，并且仅限 100 美元或以上的发票。

<a name="package-channels"></a>
## 扩展包通知渠道

您的用户可能需要 Laravel 没有渠道的通知，例如 Discord。包可以添加该频道，并且您的通知会在其电子邮件和短信旁边构建其消息。

<a name="sending-through-a-package-channel"></a>
### 通过扩展包通知渠道发送

要通过扩展包通知渠道发送，请将渠道的消息添加到通知的`Channels`中。 Laravel 通过消息类型查找通道。例如，假设`github.com/example/discord`包提供了一个将`discord.Message`发送到 webhook URL 的通道：

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mails.InvoicePaidEmail{Name: user.Name, InvoiceID: n.Invoice.ID},
		Channels: []any{
			discord.Message{Content: fmt.Sprintf("Invoice #%d is paid.", n.Invoice.ID)},
		},
	}, nil
}
```

notificable 实现了包的`discord.Notifiable`接口，其`DiscordWebhookURL`方法返回 webhook URL。假设您的用户表有一个可为空的`discord_webhook_url`列：

```go
// models/user.go
func (u User) DiscordWebhookURL() string {
	if u.DiscordWebhook == nil {
		return ""
	}

	return *u.DiscordWebhook
}
```

与内置频道一样，只要`DiscordWebhookURL`返回 URL，用户就会收到 Discord 消息。为了让用户[选择他们的频道](#choosing-channels)，将Discord消息保留在`Channels`之外（对于关闭它的用户）。

<a name="writing-a-channel"></a>
### 编写频道

通道有一个名称、其通知者实现的用于提供其路由的方法，以及将一条消息发送到一条路由并在提供者接受消息后返回的函数。 `notification.NewChannel`由这三部分构建通道。这是该包提供的 Discord 频道，它用 Laravel 的[HTTP客户端](http-client.md)发布每条消息：

```go
// Package discord sends Laravel notifications to Discord webhooks.
package discord

import (
	"context"
	"errors"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// Notifiable receives Discord notifications at a webhook URL.
type Notifiable interface {
	DiscordWebhookURL() string
}

// Message is a Discord message.
type Message struct {
	Content string `json:"content"`
}

// Validate checks the message against Discord's limits.
func (m Message) Validate() error {
	if len([]rune(m.Content)) > 2000 {
		return errors.New("a Discord message holds at most 2,000 characters")
	}

	return nil
}

// Channel sends Discord messages to each notifiable's webhook URL.
var Channel = notification.NewChannel("discord", Notifiable.DiscordWebhookURL, send)

func send(ctx context.Context, webhookURL string, message Message) error {
	_, err := httpclient.RedactURL().JSON(message).EnsureSuccessful().Post(ctx, webhookURL)

	return err
}
```

发送函数的参数类型成为通道的路由和消息类型。队列任务将两者存储为 JSON，因此它们必须编码为 JSON 并解码回来，就像字符串和带有`json`标签的结构一样。发送函数接收工作人员或发送者的`ctx`，因此它可以读取配置和应用程序的服务，例如 API 令牌。

当消息类型具有`Validate() error`方法时，就像`Message`一样，Laravel 在通知构建消息时在每条消息上调用它。提供者拒绝的消息会在发送它的代码和您的测试中失败，而不是在队列工作进程上失败。使用它来限制提供者文档，例如 Discord 的 2,000 个字符。

当发送函数失败时，队列任务会再次尝试，除非错误有返回 true 的`Permanent() bool`方法。对于已删除的 webhook 的`404`，`EnsureSuccessful`返回的错误已经具有该方法，因此上面的 Discord 通道会停止重试，而没有自己的代码。

当您对包通道的通知进行排队时，Laravel 会在队列任务中记录通道的名称（此处为`"discord"`），以便工作人员知道要调用哪个通道的发送函数。使用包后请保持名称不变，以便队列中已有的任务继续运行。

该包在其`Register`方法中注册其通道，然后每个安装该包的应用程序都可以通过它发送：

```go
func (p *Package) Register(app *laravel.Registrar) error {
	app.NotificationChannels(Channel)

	return nil
}
```

如果您在自己的应用程序中编写频道，请将其列在应用程序的选项中的`bootstrap/app.go`中，如`NotificationChannels: []notification.Channel{discord.Channel}`中。当两个通道共享名称或消息类型时，应用程序无法启动。

<a name="testing"></a>
## 测试

大多数测试应该检查您的代码是否发送了通知，而不是提供商发送了通知。 `notificationtest.Fake`记录通知而不是发送通知。构建客户端，然后将其传递给`notificationtest.New`，后者在客户端的应用程序中安装模拟的版本。假的仍然像真实发送一样构建、渲染和验证每条消息，因此模板错误或太长的 Discord 消息会导致测试失败：

```go
package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/models"
	"app/notifications"
	"app/tests"
)

func TestPayingAnInvoiceNotifiesTheCustomer(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	customer := models.User{Name: "Taylor", Email: "taylor@laravel.com"}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}

	invoice := models.Invoice{UserID: customer.ID, Total: 120_000}
	if err := model.Create(client.Context(), &invoice); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/invoices/%d/pay", invoice.ID), nil).AssertRedirectBack()

	sent.AssertSentTo(&customer, func(paid notificationtest.Sent[notifications.InvoicePaid]) bool {
		return paid.Notification.Invoice.ID == invoice.ID && paid.Mail != nil
	})
}
```

测试替身会为每个通知接收方记录一条`notificationtest.Sent`。`Notification`字段保存原始通知，`Queued`标明该通知是否进入队列。还可以在`Mail`字段中检查渲染后的邮件，通过`Mailable`获取构建该邮件的对象：

```go
sent.AssertSentTo(&customer, func(paid notificationtest.Sent[notifications.InvoicePaid]) bool {
	if !paid.Queued || paid.Mail == nil {
		return false
	}
	email, ok := paid.Mailable[mails.InvoicePaidEmail]()

	return ok &&
		paid.Mail.Subject == fmt.Sprintf("Invoice #%d is paid", invoice.ID) &&
		email.Name == customer.Name
})
```

当通知人未收到电子邮件时，`Mail`为`nil`。对于其他每个频道，`Message`返回可通知收到的消息，`false`则跳过该频道。例如，上面的泰勒没有电话号码，因此没有发送短信。对于拥有该产品的客户，请检查文本：

```go
sent.AssertSentTo(&customer, func(paid notificationtest.Sent[notifications.InvoicePaid]) bool {
	text, ok := paid.Message[sms.Text]()

	return ok && strings.Contains(text.Body, "Thanks!")
})
```

要检查 Slack 或包频道消息，请同时使用该消息的类型调用`Message`：

```go
sent.AssertSentTo(&team, func(paid notificationtest.Sent[notifications.TeamInvoicePaid]) bool {
	message, ok := paid.Message[slack.Message]()

	return ok && strings.Contains(string(message.Text), fmt.Sprintf("Invoice #%d", invoice.ID))
})

sent.AssertSentTo(&customer, func(paid notificationtest.Sent[notifications.InvoicePaid]) bool {
	message, ok := paid.Message[discord.Message]()

	return ok && strings.Contains(message.Content, fmt.Sprintf("Invoice #%d", invoice.ID))
})
```

模拟者的断言采用通知的类型。 `AssertSent`和`AssertSentTo`也采用接收每个`notificationtest.Sent`的可选函数，当您传递一个时，Go会从中推断出类型，如上面的示例所示。如果没有，请命名其类型，如`sent.AssertSentTo[notifications.InvoicePaid](&customer)`。测试替身有这些断言：

| 方法 | 断言或返回 |
| --- | --- |
| `AssertSent[T](match...)` | 类型`T`的通知至少已发送或排队一次，并且在您通过`match`时匹配 |
| `AssertSentTo[T](notifiable, match...)` | 类型`T`的通知已发送或排队到此通知，并且当您通过`match`时匹配 |
| `AssertNotSentTo[T](notifiable)` | 没有类型`T`的通知被发送或排队到该通知中 |
| `AssertSentTimes[T](count)` | 类型`T`的通知正好达到`count`个可通知的数量 |
| `AssertNotSent[T]()` | 没有发送或排队类型`T`的通知 |
| `AssertNothingSent()` | 没有发送或排队通知 |
| `Sent[T]()` | 类型`T`的每个`notificationtest.Sent`及其通知，按顺序 |

测试替身通过地址和路由来区分通知，因此测试自己的`customer`与处理函数加载的用户相匹配。它记录排队的通知而不是排队，因此测试不需要工作人员，并且在事务提交时记录事务内排队的通知。使用`Queued`字段区分已发送通知和排队通知。

当通知假处于活动状态时，通知不会到达[邮件测试替身](mail.md#testing)或[短信测试替身](sms.md#testing)。如果没有它，这些测试替身者就会将通知消息与您的其他电子邮件和短信一起记录。
