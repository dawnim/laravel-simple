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
    - [消息](#the-message)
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

大多数应用程序都会向用户发送电子邮件，例如订单发货时的确认信息或重置忘记密码的链接。使用`mail`包，您将每种类型的电子邮件表示为可邮寄的类型，其`Build`方法返回要发送的消息，并以电子邮件[视图](views.md)作为其正文。然后，您可以通过重新发送、Amazon SES 或[你自己写的运输](#writing-a-transport)来交付它。

<a name="configuration"></a>
## 配置

邮件配置命名默认邮件程序、发件人以及邮件程序本身。首先，将这些变量设置为`.env`：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `MAIL_MAILER` | 默认邮件程序 | `log` |
| `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` | 每封未命名的电子邮件的发件人 | `hello@example.com`，以`APP_NAME`命名 |
| `MAIL_QUEUE_CONNECTION`, `MAIL_QUEUE` | [排队的电子邮件](#queueing-mail)去哪里 | 队列的默认连接以及该连接的默认队列 |
| `MAIL_TRIES`、`MAIL_BACKOFF` | 每封[队列邮件](#queueing-mail)的发送尝试次数，以及以逗号分隔的重试间隔（秒） | `3` 和 `10,60` |
| `MAIL_LOGO_URL` | 图片在[电子邮件标头](#mail-views) | 无，所以标题显示`APP_NAME` |

<a name="mailers"></a>
### 邮件发送器

邮件程序是一种发送电子邮件的指定方式，例如通过 Resend 或 Amazon SES。 `MAIL_MAILER`选择每封电子邮件都会经过的邮件程序，除非发送它的代码指定了另一个邮件程序。 Laravel 包含这些邮件程序：

| 梅勒 | 描述 |
| --- | --- |
| `resend` | 通过[重新发送的API](#resend)发送。 |
| `ses` | 通过[Amazon SES](#amazon-ses)发送。 |
| `log` | 将每封电子邮件写入应用程序日志而不是发送。 |
| `failover` | 按顺序尝试邮件，直到[故障转移](#failing-over)时有一个成功。 |

`log`邮件程序是默认设置，因此在您选择提供商之前，新应用程序不会发送任何内容。保留它以供当地发展。它将每封电子邮件的发件人、收件人、主题和纯文本正文记录在`info`级别，将 HTML 正文记录在`debug`级别，以便您可以阅读您的应用程序将发送的内容。

有时，一种电子邮件应该通过不同的提供商，例如通过 SES 接收收据，而电子邮件的其余部分则通过重新发送。要通过默认邮件程序之外的邮件程序发送一封电子邮件，请以`mail.Use`和邮件程序名称开头，而不是`mail.To`：

```go
err := mail.Use("ses").To(customer).Send(r, mails.OrderShipped{Order: order})
```

<a name="resend"></a>
### Resend

[Resend](https://resend.com)只需要一个API密钥，因此它是从`log`邮件程序到真实电子邮件的最短路径。将`RESEND_API_KEY`设置为您的API key，然后选择邮件程序：

```ini
MAIL_MAILER=resend
RESEND_API_KEY=re_123
```

<a name="transport-options"></a>
#### 模板和主题

重新发送可以将电子邮件的设计存储为托管模板，并允许收件人按主题取消订阅。 `mail/resend`包将两者都作为只有`resend`传输读取的选项。将它们列在消息的`Options`中：

```go
import (
	"go.laravel.com/mail"
	"go.laravel.com/mail/resend"
)

welcome := mail.Message{
	Subject: "Welcome to Acme",
	Options: []mail.TransportOption{
		resend.Template{
			ID:        "welcome",
			Variables: map[string]any{"CTA_LINK": "https://acme.test/start"},
		},
	},
}

changelog := mail.Message{
	Subject: "What's new in October",
	View:    "mails.changelog",
	Data:    "October",
	Options: []mail.TransportOption{resend.Topic{ID: "product-updates"}},
}
```

重发模板提供正文，因此第一条消息没有`View`、`HTML`或`Text`。其他传输会忽略重新发送的选项，因此模板电子邮件在 SES 上失败，因为没有正文可发送。

<a name="amazon-ses"></a>
### Amazon SES

要通过 Amazon SES 发送，请选择`ses`邮件程序并用`AWS_DEFAULT_REGION`命名您的区域。 `SES_CONFIGURATION_SET`是可选的，并发送具有该配置集的每封电子邮件：

```ini
MAIL_MAILER=ses
AWS_DEFAULT_REGION=us-east-1
SES_CONFIGURATION_SET=transactional
```

`ses`邮件内容为`AWS_ACCESS_KEY_ID`、`AWS_SECRET_ACCESS_KEY`和`AWS_SESSION_TOKEN`。如果没有它们，它会像[S3盘](filesystem.md#aws-credentials)一样查找凭证，例如`AWS_PROFILE`命名的配置文件，或者 EC2 实例、ECS 任务或 EKS Pod 上服务器的 IAM 角色。 SES 仅从您已验证的地址和域发送。

<a name="failing-over"></a>
### 故障转移

当您的提供商出现中断时，故障转移邮件程序会发送备份。内置的`failover`邮件程序尝试`resend`，然后`ses`，并在其中一个失败时记录警告，然后再继续下一个。要使用它，请选择它作为您的默认邮件程序：

```ini
MAIL_MAILER=failover
```

要以不同的顺序或在其他邮件程序之间进行故障转移，请按顺序在`bootstrap/app.go`中选项的[`configure`功能](configuration.md#changing-laravels-configuration)中列出它尝试的邮件程序：

```go
// bootstrap/app.go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Mail.Failover = []string{"ses", "resend"}
}
```

<a name="defining-your-own-mailers"></a>
### 定义您自己的邮件程序

当您需要默认之外的另一个邮件程序时，例如用于营销电子邮件的第二个重新发送帐户，请在`bootstrap/app.go`中的选项的`Register`功能中以您将发送的名称进行注册。在测试中读取`app.Env()`的凭证尊重`.env.testing`和`laraveltest.Env`：

```go
// bootstrap/app.go
func Options() laravel.Options {
	return laravel.Options{
		Register: func(app *laravel.Registrar) error {
			app.Mailer("marketing", &resend.Transport{
				Key: app.Env().String("RESEND_MARKETING_KEY"),
			})

			return nil
		},
		// ...
	}
}
```

然后您可以按姓名通过邮件发送，如`mail.Use("marketing").To(user).Queue(r, mails.Changelog{})`。要为 Laravel 不包含的提供商添加邮件程序，[写一个传输](#writing-a-transport)您自己的。

<a name="writing-mailables"></a>
## 编写邮件

可发送邮件的类型通常定义在应用的 `mails` 包中，其 `Build` 方法返回要发送的 `mail.Message`。假设应用有一个 `Order` [模型](models.md)。

```go
// mails/order_shipped.go
package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type OrderShipped struct {
	Order models.Order
}

func (m OrderShipped) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Order #%d has shipped", m.Order.ID),
		View:    "mails.order-shipped",
		Data:    m,
	}
}
```

`View`命名电子邮件的视图，因此`mails.order-shipped`呈现`resources/views/mails/order-shipped.html`。 `Data`是视图显示的内容。传递可邮寄本身让视图可以通过名称读取每个字段，如`{{.Order.ID}}`中所示。

Laravel 将该视图呈现为电子邮件的 HTML 正文，并自动从中生成匹配的[纯文本版本](#plain-text-versions)，因此邮件客户端和垃圾邮件过滤器可以接收这两种格式，而无需维护两个模板。

发送邮件的代码负责填充邮件对象字段。调用 `Send` 或 `Queue` 时，Laravel 会调用 `Build`。可以通过 `Build` 收到的 `ctx` 读取配置或生成 URL。与邮件视图一样，生成的 URL 以 `APP_URL` 开头。

可邮寄邮件还可以在其消息中命名其自己的收件人和附件，例如始终发送给其相关用户的发票电子邮件。 `To`、`CC`、`BCC`、`ReplyTo`取[地址](#recipients)，`Attachments`取[附件](#attachments)：

```go
type InvoicePaid struct {
	User   models.User
	Number int
	PDF    []byte
}

func (m InvoicePaid) Build(ctx context.Context) mail.Message {
	return mail.Message{
		To:      []mail.Address{m.User.MailAddress()},
		Subject: fmt.Sprintf("Invoice #%d", m.Number),
		View:    "mails.invoice-paid",
		Data:    m,
		Attachments: []mail.Attachment{
			mail.AttachData(m.PDF, fmt.Sprintf("Invoice-%d.pdf", m.Number)),
		},
	}
}
```

<a name="the-message"></a>
### 消息

`mail.Message` 包含有关电子邮件的所有内容，可邮寄仅设置其电子邮件所需的字段：

| 领域 | 套装 |
| --- | --- |
| `From` | 发件人，而不是`MAIL_FROM_ADDRESS`和`MAIL_FROM_NAME`。 |
| `ReplyTo` | 回复的地址。 |
| `To`, `CC`, `BCC` | 收件人，向收件人添加发送姓名的代码。 |
| `Subject` | 主题。 |
| `View` | 呈现 HTML 正文的视图的名称以及从同一视图生成的文本正文。 |
| `Data` | `View`和`TextView`显示什么。 |
| `TextView` | 渲染文本主体的[`.txt`查看](#plain-text-versions)的名称，而不是生成的名称。 |
| `HTML` | 您自己为没有`View`的电子邮件构建的 HTML 正文（例如使用 Markdown 渲染器）。 |
| `Text` | 纯文本正文，而不是生成的正文。如果有`Text`而没有`View`，则邮件只有文本正文。 |
| `Attachments` | [要附加的文件](#attachments). |
| `Inline` | [内嵌图像](#inline-images)，按内容ID。 |
| `Headers` | 自定义标头，例如`List-Unsubscribe`。 |
| `Tags` | 提供商随电子邮件一起存储的名称和值，用于过滤和 Webhook。 |
| `Options` | 一个提供商的选项，例如[重新发送模板](#transport-options)。 |

由于`mail.Message`也是可邮寄的，因此您可以在不定义类型的情况下快速发送一次性电子邮件，例如在每晚导入完成时向您的运营团队发送的注释：

```go
err := mail.To(mail.Addr("ops@example.com")).Send(ctx, mail.Message{
	Subject: "Import finished",
	Text:    "The nightly import finished.",
})
```

<a name="mail-views"></a>
## 邮件视图

邮件视图是`resources/views`中的`html/template`个文件，就像您的应用程序的其他[视图](views.md)一样。渲染`mail::layout`将您的电子邮件包装在 Laravel 的响应式布局中，并带有显示您的徽标的标题或链接到`APP_URL`的`APP_NAME`以及页脚。将电子邮件正文放在布局的`content`块中：

```html
<!-- resources/views/mails/order-shipped.html -->

{{template "mail::layout" .}}

{{define "content"}}
<h1>Your order shipped</h1>
<p>
    Thanks for shopping with us! We've packed up order #{{.Order.ID}} and handed it
    to the carrier.
</p>
<p>
    Use the tracking link below for the latest updates. It may take a few hours for
    the first scan to appear.
</p>

{{template "mail::panel" (render "delivery" .)}}

{{template "mail::button" (dict
    "Label" "Track your order"
    "URL" (route "orders.show" "order" .Order.ID)
)}}
{{end}}

{{define "delivery"}}<strong>Estimated delivery</strong><br>{{.Order.ETA}}{{end}}
```

电子邮件通常是从任务或命令中发出的，因此即使处理函数发送了电子邮件，邮件视图也会在没有请求的情况下呈现。您仍然可以使用`route`、`url`和`config`，它们的URL以`APP_URL`开头。读取请求的函数，例如`old`、`csrfField`和`session`，渲染失败。

要在标题中显示您的徽标，请将`MAIL_LOGO_URL`设置为公共 URL。使用 64 像素高、最多 400 像素宽的 PNG，因为 Gmail 和 Outlook 不显示 SVG 图像。

<a name="mail-components"></a>
### 邮件组件

![一封已发送订单的电子邮件，其中包含预计交货日期范围和“跟踪订单”按钮](images/mail-order-shipped.webp)

Laravel 的内置邮件组件为您的电子邮件提供了干净、现代的设计，适用于大多数应用程序，并使您免于与电子邮件 HTML 和内联样式纠缠。每个组件都有一个值，所以用`dict`传递一个按钮的设置，用`render`传递一个将内容包装成自己的块的组件，如上所示：

| 组件 | 演出 |
| --- | --- |
| `{{template "mail::button" (dict "Label" "Pay" "URL" .URL)}}` | 链接样式为按钮：黑色，或添加`"Secondary" true`时带有边框的白色。添加`"Align" "center"`或`"Align" "right"`即可移动。 |
| `{{template "mail::panel" (render "eta" .)}}` | 一个将内容区分开来的盒子。 |
| `{{template "mail::table" (render "items" .)}}` | HTML`<table>`的包装。 |
| `{{template "mail::subcopy" (render "link" .)}}` | 正文下方有精美印刷。将其放入`subcopy`块中。 |
| `{{template "mail::header"}}` | `mail::layout`显示的标题行。 |
| `{{template "mail::footer" "Acme Inc."}}` | `mail::layout`显示的页脚。 |

`render` 使用您传递的值运行视图自己的`{{define}}` 块之一，并返回该块的 HTML。例如，表所包含的块可能会循环遍历订单的项目：

```html
{{template "mail::table" (render "items" .)}}

{{define "items"}}
<table>
<tr><th>Item</th><th>Qty</th><th>Amount</th></tr>
{{range .Order.Items}}<tr><td>{{.Name}}</td><td>{{.Qty}}</td><td>{{.Amount}}</td></tr>{{end}}
</table>
{{end}}
```

`mail::layout`有这些块：

| 块 | 持有 | 默认 |
| --- | --- | --- |
| `content` | 电子邮件的正文 | 空 |
| `subcopy` | 小字体，例如按钮的 URL | 空 |
| `header` | 标题行 | `{{template "mail::header"}}` |
| `footer` | 页脚 | `© {{config.App.Name}}. All rights reserved.` |
| `head` | `<head>`中的额外标签 | 空 |

布局用`config`读取您的应用程序的名称、URL 和徽标，如`{{config.App.Name}}`中所示，您自己的邮件视图也可能执行相同的操作。

<a name="plain-text-versions"></a>
### 纯文本版本

有些人将电子邮件视为纯文本，垃圾邮件过滤器更信任具有文本正文的电子邮件。 Laravel 通过使用简化的组件标记再次渲染视图，并将 HTML 转换为纯文本，为每封电子邮件生成文本正文。上面的订单邮箱变成：

```text
Acme: https://acme.test

Your order shipped
==================

Thanks for shopping with us! We've packed up order #42 and handed it to the carrier.

Use the tracking link below for the latest updates. It may take a few hours for the first scan to appear.

    Estimated delivery
    November 27–30

Track your order: https://acme.test/orders/42

© Acme. All rights reserved.
```

在第二次渲染期间，`isText`为 true，因此您自己的视图可能会遗漏文本中没有位置的标记，如`{{if not isText}}<img src="https://acme.test/images/hero.png" alt="">{{end}}`中所示。

如果您想自己编写文本正文，请添加同名的`.txt`视图，例如`resources/views/mails/order-shipped.txt`，并将消息的`TextView`设置为`mails.order-shipped`。 `text/template`渲染文件并且不转义任何内容，因此`&`和`<`按原样显示：

```text
Your order #{{.Order.ID}} shipped, and arrives {{.Order.ETA}}.

Track it at {{route "orders.show" "order" .Order.ID}}
```

对于完全不需要查看的文本正文，设置消息的`Text`。

<a name="customizing-the-layout"></a>
### 自定义布局

要为每封电子邮件提供相同的页脚、页眉或额外的 CSS，请编写您自己的基本视图。渲染`mail::layout`并定义要更改的块：

```html
<!-- resources/views/mails/base.html -->

{{template "mail::layout" .}}

{{define "footer"}}{{template "mail::footer" (render "preferences" .)}}{{end}}

{{define "preferences"}}Acme Inc. · <a href="{{url "/settings/email"}}">Email preferences</a>{{end}}

{{define "head"}}<style>.content h1 { font-size: 20px; }</style>{{end}}
```

然后渲染你的基础视图而不是`mail::layout`：

```html
<!-- resources/views/mails/order-shipped.html -->

{{template "mails.base" .}}

{{define "content"}}
<h1>Your order shipped</h1>

{{template "mail::button" (dict
    "Label" "Track your order"
    "URL" (route "orders.show" "order" .Order.ID)
)}}
{{end}}
```

要更改单个电子邮件的阻止，请在该电子邮件的视图中定义它。生成的文本正文也使用您的块。 `head`块中的 CSS 可以重新设置标题、段落、链接、列表和表的样式。它无法更改组件的颜色，因为某些邮件客户端会忽略`<style>`块，因此组件会内联设置其样式。要改变这些，[复制组件](#customizing-the-components)。

<a name="customizing-the-components"></a>
### 定制组件

要更改组件或布局本身，请将 Laravel 的视图复制到`resources/views/vendor/mail/`并编辑您的副本。 `vendor:publish`命令复制一个组件，例如按钮：

```shell
laravel vendor:publish mail button
```

运行不带组件名称的命令来复制每个组件和布局。然后，Laravel 在任何电子邮件使用该组件的地方呈现您的副本，包括 Laravel 自己的密码重置和验证电子邮件，并为您未复制的每个电子邮件继续使用自己的视图：

| Laravel 的观点 | 你的副本 |
| --- | --- |
| `mail::button` | `resources/views/vendor/mail/button.html` |
| `mail::layout` | `resources/views/vendor/mail/layout.html` |

每个组件的视图都有一个`{{if isText}}`分支，用于写入组件用于文本渲染的标记，例如按钮的标签和 URL。当您更改组件的 HTML 时，请保留该分支。

<a name="outlook"></a>
> [!NOTE]
> 由于`html/template`会删除 HTML 注释，因此请使用`{{mso ...}}`发出 Outlook 条件注释（`<!--[if mso]>...<![endif]-->`）。 `mso`写入未转义的标记，因此仅传递视图中写入的文字字符串，而不传递用户数据。

<a name="previewing-mail"></a>
### 预览邮件

设计电子邮件时，您可以在浏览器中预览它而无需发送。 `mail.Render`返回传输将收到的`*mail.Email`，因此您仅在本地环境中注册的路由可能会返回电子邮件的 HTML：

```go
// handlers/mailpreview/mailpreview.go
package mailpreview

import (
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func OrderShipped(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r)
	if err != nil {
		return web.Fail(err)
	}

	email, err := mail.Render(r, mails.OrderShipped{Order: order})
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(email.HTML)
}
```

<a name="sending-mail"></a>
## 发送邮件

要发送邮件，请将收件人命名为`mail.To`并致电`Queue`或`Send`。大多数处理函数应该对电子邮件进行排队，因此响应不会等待邮件提供商，并且队列工作人员可以重试失败的发送。例如，该处理函数发送订单并向客户发送电子邮件：

```go
package orders

import (
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func Ship(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r)
	if err != nil {
		return web.Fail(err)
	}

	customer, err := model.Find[models.User](r, order.UserID)
	if err != nil {
		return web.Fail(err)
	}

	// Ship the order...

	if err := mail.To(customer).Queue(r, mails.OrderShipped{Order: order}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", &order)
}
```

应用程序中的[队列任务](queues.md)、[命令](console.md)或更深层次的函数会像此处理函数一样发送电子邮件，但传递的是它收到的`ctx`而不是`r`。

这两种方法都会在返回之前渲染并检查电子邮件，因此无法渲染的视图、无效地址或缺少收件人会在任何内容到达您的邮件提供商之前在调用站点返回错误：

- **`Queue`**  将渲染的电子邮件推送到您的[队列](#queueing-mail)上，并在队列工作人员交付邮件时立即返回，并在崩溃和部署中进行重试。
- **`Send`**  立即发送电子邮件并等待提供商的答复，当拒绝电子邮件时返回提供商的错误。 Laravel 不会重试失败的发送，因此在命令中或在自行重试的任务中使用`Send`：

```go
err := mail.To(customer).Send(ctx, mails.OrderShipped{Order: order})
```

如果邮件已经在其消息中指定了收件人，如[`InvoicePaid`](#writing-mailables)，您可以跳过`mail.To`并将邮件直接传递给`mail.Queue`或`mail.Send`：

```go
err := mail.Queue(r, mails.InvoicePaid{User: user, Number: 42, PDF: pdf})
```

<a name="recipients"></a>
### 收件人

`To`、`CC`和`BCC`取任意数量的具有`MailAddress`方法的值，例如`mail.Address`。在`models/user.go`中给你的`User`模型提供这个方法，这样你就可以直接传递用户：

```go
// models/user.go
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}
```

为任何其他接收电子邮件的模型提供自己的`MailAddress`方法，例如在帐单地址接收发票的团队。对于文字电子邮件地址，请使用`mail.Addr(email, name...)`，它会构建`mail.Address`。每个调用都会添加收件人并返回一个新的邮件程序，因此您可以链接调用，并保留一个邮件程序以向同一个人发送多封电子邮件：

```go
mail.To(user)
mail.To(mail.Addr("taylor@laravel.com", "Taylor Otwell"))
mail.To(
	mail.Addr("taylor@laravel.com"),
	mail.Addr("james@laravel.com"),
)
mail.To(user).
	CC(mail.Addr("sales@example.com")).
	BCC(mail.Addr("audit@example.com"))
```

登录用户是`*models.User`，具有相同的方法，因此处理函数可以直接向他们发送。例如，假设您的应用程序定义了`Welcome`可邮寄：

```go
func ResendWelcome(r *web.Request) *web.Response {
	if err := mail.To(models.CurrentUser(r)).Queue(r, mails.Welcome{}); err != nil {
		return web.Fail(err)
	}

	return web.Text("We've sent the welcome email again.")
}
```

<a name="queueing-mail"></a>
### 邮件排队

`Queue`通过[队列工作进程](queues.md#running-the-worker)发送邮件，服务提供方失败时会重试。邮件任务使用`MAIL_QUEUE_CONNECTION`和`MAIL_QUEUE`指定的连接和队列。调用`Queue`之前，可以延迟发送邮件并指定任务的目标队列。以上面的`Ship`处理函数为例：

```go
err := mail.To(customer).
	Delay(10*time.Minute).
	OnConnection("redis").
	OnQueue("mail").
	Queue(r, mails.OrderShipped{Order: order})
```

工作进程默认最多尝试发送每封队列邮件三次。第二次尝试前等待 10 秒，第三次尝试前等待 1 分钟。如果邮件服务仍不可用，邮件会成为[失败任务](queues.md#failed-jobs)，收件人也就收不到邮件。需要延长重试时间时，请在 `.env` 中设置 `MAIL_TRIES` 和 `MAIL_BACKOFF`。这两项设置适用于所有队列邮件，包括 Laravel 发送的密码重置邮件和验证邮件。

```ini
MAIL_TRIES=8
MAIL_BACKOFF=10,60,600
```

使用以上配置，工作进程在前两次重试前分别等待 10 秒和 1 分钟，之后每次重试前等待 10 分钟。要单独设置某封邮件的重试策略，可以在入队前调用 `Tries` 和 `Backoff`。

```go
err := mail.To(customer).
	Tries(5).
	Backoff(30*time.Second, 5*time.Minute).
	Queue(r, mails.OrderShipped{Order: order})
```

邮件内容在入队时就已确定，因此延迟发送的邮件显示的是当时的订单信息。如果邮件必须显示发送时的最新数据，请自行派发[任务](queues.md)，在任务中加载数据并调用 `Send`。

```go
// jobs/send_delivery_update.go
package jobs

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type SendDeliveryUpdate struct {
	OrderID int64
}

func (j SendDeliveryUpdate) Handle(ctx context.Context) error {
	order, err := model.Find[models.Order](ctx, j.OrderID)
	if err != nil {
		return err
	}

	customer, err := model.Find[models.User](ctx, order.UserID)
	if err != nil {
		return err
	}

	return mail.To(customer).Send(ctx, mails.OrderShipped{Order: order})
}
```

<a name="sending-in-the-background"></a>
### 在后台发送

如果您想在不等待邮件提供商且不运行队列工作程序的情况下发送电子邮件，请将其发送为[背景工作](context.md#background-work)。在上面的`Ship`处理函数中，处理函数然后返回而不等待提供者：

```go
r.Background(func(ctx context.Context) error {
	return mail.To(customer).Send(ctx, mails.OrderShipped{Order: order})
})

return web.RedirectRoute("orders.show", &order)
```

在[事务](database.md#transactions)内，一旦事务提交，后台发送就会开始，并且回滚会丢弃它。 Laravel 报告发送失败，服务器关闭时等待后台发送完成。但是，后台工作不会存储在任何地方，因此不会重试失败的发送，并且崩溃会丢失电子邮件。对于必须到达的电子邮件，请使用[`Queue`](#queueing-mail)。

> [!NOTE]
> `Queue`会自动等待活跃的[数据库事务](database.md#transactions)提交，然后再调度，而`Send`会立即交付。如果在事务中调用`Send`，则将其包装在[`db.AfterCommit`](database.md#after-commit-work)中。

<a name="attachments"></a>
## 附件

要将文件附加到电子邮件，请将它们列在邮件的`Attachments`中。例如，此邮件附有您的应用程序提供的发票 PDF 以及您的服务条款：

```go
type InvoicePaid struct {
	Number int
	PDF    []byte
}

func (m InvoicePaid) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Invoice #%d", m.Number),
		View:    "mails.invoice-paid",
		Data:    m,
		Attachments: []mail.Attachment{
			mail.AttachData(m.PDF, fmt.Sprintf("Invoice-%d.pdf", m.Number)),
			mail.AttachFile("resources/terms.pdf"),
		},
	}
}
```

文件可能来自内存、应用程序自己的文件、存储磁盘或网络。 Laravel 对每个源都有一个函数：

| 功能 | 附件 |
| --- | --- |
| `AttachData(data, name)` | 内存中已有的字节，例如应用程序生成的 PDF。 |
| `AttachUpload(upload, name)` | 访问者[已上传](requests.md#files)当前请求的文件。 |
| `AttachFile(path)` | 随您的应用程序一起提供的文件。相对路径是相对于应用程序的基本路径的。 |
| `AttachDisk(disk, name)` | 您的应用程序之一的[存储磁盘](filesystem.md)上的文件，例如 S3，按磁盘名称。 |
| `AttachFS(fsys, name)` | 任意`fs.FS`中的文件，例如您嵌入的文件。 |
| `AttachURL(url)` | HTTPS URL 处的文件。重新发送会自行获取它，其他传输会下载它。 |

电子邮件的附件总计最多可达 25 MiB。您可以在任何附件上链接`As`和`WithMime`来设置收件人看到的文件名和内容类型。默认情况下，名称是路径或 URL 的最后一部分，内容类型遵循名称的扩展名，例如`application/pdf`代表`Contract.pdf`：

```go
mail.AttachURL("https://acme.test/guides/onboarding").
	As("Onboarding.pdf").
	WithMime("application/pdf")
```

`AttachFile`、`AttachDisk`、`AttachFS`、`AttachURL`发送邮件时读取文件。排队电子邮件的任务仅存储每个文件所在的位置，因此当工作人员发送电子邮件时，该文件必须仍然存在，并且`Queue`针对来自`AttachFS`的附件返回错误，任务无法存储该附件。 `AttachData`和`AttachUpload`是例外，因为任务保存它们的字节。

一旦发送响应，Laravel 就会删除上传的文件，因此当您调用`Send`或`Queue`时，`AttachUpload`会读取该文件。它从文件内容中检测内容类型，而不是信任访问者浏览器声明的内容。例如，此处理函数通过电子邮件向用户发送他们上传的已签署合同的副本：

```go
func StoreContract(r *web.Request) *web.Response {
	var form struct {
		Contract *web.Upload `json:"contract"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.Contract == nil {
		return web.Invalid("contract", "Choose the signed contract to upload.")
	}

	err := mail.To(models.CurrentUser(r)).Queue(r, mail.Message{
		Subject:     "Your signed contract",
		Text:        "Here's a copy of the contract you signed.",
		Attachments: []mail.Attachment{mail.AttachUpload(form.Contract, "Contract.pdf")},
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

访问者的浏览器对文件进行命名，因此请为附件指定一个您自己的名称，例如`Contract.pdf`，或者传递`contract.Name`以保留访问者的名称。该任务会保留整个文件，直到工作人员发送电子邮件为止，因此对于大文件，将[存储上传](requests.md#keeping-uploaded-files)放在您的工作人员可以访问的磁盘上，并用`AttachDisk`附加它。确保文件保留在磁盘上，直到发送电子邮件和任何重试为止，并使用存储生命周期规则或[计划任务](scheduling.md)清理旧附件。

<a name="inline-images"></a>
### 内嵌图像

要在电子邮件内显示图像而不是作为附件，请将其放在邮件内容 ID 下的`Inline`中：

```go
mail.Message{
	Subject: "Welcome to Acme",
	View:    "mails.welcome",
	Inline:  map[string]mail.Attachment{"logo": mail.AttachFile("resources/images/logo.png")},
}
```

然后视图显示带有`cid:` URL 和相同内容 ID 的图像：

```html
<img src="cid:logo" alt="Acme">
```

<a name="tracing-and-logging"></a>
## 追踪和记录

当您的应用程序[出口痕迹](tracing.md)时，Laravel 会在发送电子邮件的请求、命令或任务的范围内跟踪`mail.render`范围和`mail.send`范围中的每封电子邮件。这些跨度包含邮件的类型、邮件发送者、传输方式、电子邮件的 ID 以及它有多少个收件人，但不包含地址、主题或正文。 Resend 和 SES 邮件程序使用 Laravel 的[HTTP客户端](http-client.md)，因此每个`mail.send`范围都包含一个用于提供者请求的子范围，并且[HTTP 客户端测试替身](http-client.md#testing)在测试中拦截这些请求。每次成功发送还会在`debug`级写入`mail sent`行，其中指定邮件发送者、电子邮件 ID 和可邮寄的类型。

<a name="writing-a-transport"></a>
## 编写传输

要通过其他提供商（例如 Postmark）传递电子邮件，请编写传输方式，该传输方式可以是具有`Send(ctx, *mail.Email) error`方法的任何类型。例如，这个 Postmark 传输使用 Laravel 的[HTTP客户端](http-client.md)，因此您可以使用 HTTP 客户端 fake 来测试它：

```go
// mails/postmark.go
package mails

import (
	"context"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
)

type Postmark struct {
	Token string
}

func (p Postmark) Send(ctx context.Context, email *mail.Email) error {
	var to []string
	for _, address := range email.To {
		to = append(to, address.String())
	}

	_, err := httpclient.Header("X-Postmark-Server-Token", p.Token).
		JSON(map[string]any{
			"From":     email.From.String(),
			"To":       strings.Join(to, ","),
			"Subject":  email.Subject,
			"HtmlBody": email.HTML,
			"TextBody": email.Text,
		}).
		EnsureSuccessful().
		Post(ctx, "https://api.postmarkapp.com/email")

	return err
}
```

传输会收到一封 Laravel 已经渲染并检查过的电子邮件。对于接受原始邮件的提供商，`email.MIME(ctx)`以 MIME 形式返回电子邮件及其附件。从`Send`返回提供商错误，因此发送电子邮件的代码会收到这些错误，并且队列工作人员会重试失败的递送。来自`EnsureSuccessful`（除`408`、`409`或`429`之外的`4xx`响应会立即使排队的电子邮件失败，而无需重试，因为重复请求将收到相同的拒绝。

在`bootstrap/app.go`中选项的`Register`功能中，以`MAIL_MAILER`选择的名称将运输工具注册为邮寄程序。此示例从`POSTMARK_TOKEN`变量到`app.Env()`读取 API 令牌：

```go
// bootstrap/app.go
func Options() laravel.Options {
	return laravel.Options{
		Register: func(app *laravel.Registrar) error {
			app.Mailer("postmark", mails.Postmark{
				Token: app.Env().String("POSTMARK_TOKEN"),
			})

			return nil
		},
		// ...
	}
}
```

然后选择邮件程序并在`.env`中提供其令牌：

```ini
MAIL_MAILER=postmark
POSTMARK_TOKEN=pm_123
```

使用 Laravel 内置邮件程序之一的名称注册邮件程序，例如`ses`，替换 Laravel 的邮件程序。如果您要在[包](packages.md)中运送可重复使用的运输工具，请使用`app.Mailer("postmark", transport)`从包裹的`Register`方法中添加邮件。应用程序自己的同名邮件程序获胜。

自定义传输还可以定义特定于提供商的选项，例如重新发送的模板和主题。选项是一种类型，其`TransportOption`方法返回选项的名称。排队的电子邮件将其选项保存为 JSON，因此选项的类型必须编码为 JSON：

```go
type MessageStream struct {
	ID string `json:"id"`
}

func (MessageStream) TransportOption() string { return "postmark.message_stream" }
```

列出消息的`Options`中的选项，然后使用电子邮件的`Option`方法在您的传输器的`Send`中读取它，该方法还会报告电子邮件是否有一个：

```go
// When building the message...
mail.Message{
	Subject: "Product updates",
	View:    "mails.updates",
	Options: []mail.TransportOption{MessageStream{ID: "broadcast"}},
}

// Inside Postmark's Send...
stream, ok, err := email.Option[MessageStream]()
if err != nil {
	return err
}
if !ok {
	stream.ID = "outbound"
}
```

<a name="testing"></a>
## 测试

当您测试发送电子邮件的代码时，您想知道它发送了哪封电子邮件以及发送给谁，而无需联系提供商。 `mailtest.New`为您的测试应用程序提供一个模拟的邮件程序，该邮件程序会记录电子邮件而不是发送电子邮件。测试替身将每个可邮寄的内容与其呈现的电子邮件一起保存，因此您的断言可以检查可邮寄的字段以及视图，并且无法呈现的视图将无法通过测试：

```go
package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/tests"
)

func TestShippingAnOrderEmailsTheCustomer(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	// Create the user and order 42...

	client.Post("/orders/42/ship", nil).AssertRedirect("/orders/42")

	emails.AssertQueued(func(m mails.OrderShipped, email mail.QueuedEmail) bool {
		return m.Order.ID == 42 && email.HasTo("taylor@laravel.com")
	})
}
```

`Send`计为已发送，`Queue`计为已排队。假记录对电子邮件进行排队，而不是对其进行排队，因此测试不需要工作人员。断言采用可邮寄的类型以及接收可邮寄及其电子邮件的可选函数。当您传递函数时，Go 会从函数的第一个参数推断类型：

| 方法 | 断言或返回 |
| --- | --- |
| `AssertSent[T](match...)`, `AssertQueued[T](match...)` | 类型`T`的邮件已发送或排队，并且在您通过`match`时匹配 |
| `AssertSentTimes[T](count)`, `AssertQueuedTimes[T](count)` | 恰好发送或排队了`count`个类型`T`的邮件 |
| `AssertNotSent[T]()` | 没有发送或排队类型为`T`的邮件 |
| `AssertNothingSent()` | 没有发送或排队的电子邮件 |
| `Sent[T]()`, `Queued[T]()` | 每个已发送或已排队的类型为`T`的可邮寄邮件及其电子邮件（按顺序） |
| `Emails()`, `QueuedEmails()` | 按顺序发送或排队的每封电子邮件 |

传递给匹配函数的电子邮件具有传输读取的字段，例如`Subject`、`HTML`、`Text`和`Attachments`，其`HasTo`、`HasCC`和`HasBCC`方法检查收件人：

```go
emails.AssertSent(func(m mails.OrderShipped, email *mail.Email) bool {
	return m.Order.ID == 42 &&
		email.HasTo("taylor@laravel.com") &&
		email.HasCC("sales@example.com") &&
		email.Subject == "Order #42 has shipped" &&
		strings.Contains(email.HTML, "Track your order")
})
```

对于排队的电子邮件，`AssertQueued`的匹配函数接收`mail.QueuedEmail`，其中还保存电子邮件排队的`Connection`、`Queue`和`Delay`。空的`Connection`或`Queue`表示默认：

```go
emails.AssertQueued(func(m mails.OrderShipped, email mail.QueuedEmail) bool {
	return email.Connection == "redis" && email.Queue == "mail" && email.Delay == 10*time.Minute
})
```

要在不经过路由的情况下自行测试可邮寄内容，请使用`mail.Render`渲染它并检查返回的电子邮件：

```go
email, err := mail.Render(client.Context(), mails.OrderShipped{Order: order})
if err != nil {
	t.Fatal(err)
}

if !strings.Contains(email.Text, "We've packed up order #42") {
	t.Errorf("text body = %q", email.Text)
}
```
