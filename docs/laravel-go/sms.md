# 短信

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

短信会发送给不查看电子邮件的用户，这使得它们非常适合登录代码和紧急警报。 `sms`包在生产中通过[Telnyx](https://telnyx.com)发送短信，并将其写入开发中的日志中。

当您想要通过多个渠道（例如关于同一张已付款发票的电子邮件和短信）联系用户时，请发送[通知](notifications.md#sms-messages)。通知使用此页面上的配置发送短信。

<a name="configuration"></a>
## 配置

Laravel 从这些环境变量中读取其短信配置：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `SMS_SENDER` | 默认发件人 | `log` |
| `SMS_FROM` | 消息来自的号码、短代码或发件人 ID | 无 |
| `SMS_QUEUE_CONNECTION`, `SMS_QUEUE` | [排队的消息](#queueing-messages)去哪里 | 默认队列连接和队列 |

默认情况下，Laravel 使用`log`发送者，因此新应用程序永远不会发送真正的文本消息，除非您配置 Telnyx。它将每个收件人记录在`info`处，将消息文本记录在`debug`处。要在本地查看消息文本而不在各处打开调试日志，请提高`sms`包的日志级别：

```ini
LOG_LEVEL=info,sms=debug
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

一旦 Telnyx 接受消息，就会返回`Send`，但运算符仍可能拒绝投递。例如，美国运算符会阻止来自未注册 10DLC 的号码的消息。您将在 Telnyx 门户中的消息状态中找到这些失败，而不是在`Send`中的错误中。

<a name="adding-senders"></a>
### 添加发件人

如果您的应用程序需要第二个 Telnyx 帐户或消息配置文件，例如将待命警报与客户消息分开，请在`bootstrap/app.go`中选项的[`Configure`功能](configuration.md#changing-laravels-configuration)中添加指定发件人：

```go
func configure(cfg *config.Config, env *config.Env) {
	cfg.SMS.Senders = map[string]config.Telnyx{
		"alerts": {
			Key:                env.String("TELNYX_ALERTS_KEY"),
			MessagingProfileID: "40017f8e-49bd-4f6a-a7a2-9c1b5d7a2f61",
			From:               "+15555550150",
		},
	}
}
```

发件人的`From`号码将取代其消息的`SMS_FROM`，当空时回落到`SMS_FROM`。设置数字[关于消息本身](#sending-messages)会覆盖两者。

要通过`alerts`发送者发送，请将其命名为`sms.Use`。与`Send`和`Queue`配合使用：

```go
err := sms.Use("alerts").To("+15555550123").Send(ctx, "The deploy finished.")
```

<a name="sending-messages"></a>
## 发送消息

要发送短信，请将收件人号码传递给`sms.To`，然后将请求和文本传递给`Send`。例如，假设您的应用程序有`Order`[模型](models.md)和`users`上的`phone`列，该列可能为空。当客户的订单发货时，该处理函数会向客户发送短信：

```go
package orders

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/web"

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

	if customer.Phone != "" {
		text := fmt.Sprintf("Order #%d has shipped.", order.ID)
		if err := sms.To(customer.Phone).Send(r, text); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
```

`Send`等待提供者接受消息。 [命令](console.md)、一份工作或一个监听器会传递它收到的`ctx`来代替`r`。要从`SMS_FROM`以外的号码发送，请在`Send`之前拨打`From`：

```go
err := sms.To("+15555550123").From("+15555550199").Send(r, "Your order shipped.")
```

Laravel 在调用 Telnyx 之前会验证收件人和文本，因此无效号码或空消息会立即从`Send`返回错误。消息不会自动截断：Telnyx 将长消息分成多个段，并按每个段计费（GSM 文本最多 160 个字符，包含表情符号或非 GSM 字符时最多 70 个字符），因此请保持警报和验证码简洁。

<a name="phone-numbers"></a>
### 电话号码

收件人电话号码必须采用 E.164 格式，并带有前导`+`和国家/地区代码，例如`+15555550123`。 `sms.To`去掉空格、破折号、点、括号等格式化字符，所以`+1 (555) 555-0123`有效。

没有国家/地区代码的号码（例如`555-0123`）将无法验证，因为国家/地区号码在不同国家/地区之间不明确，因此在收集用户电话号码时，请以 E.164 格式存储用户电话号码。 `sms.Normalize`返回该格式的数字或错误，因此保存用户设置的处理函数可以检查该数字并告诉用户要修复什么：

```go
phone, err := sms.Normalize(form.Phone)
if err != nil {
	return web.Invalid(
		"phone",
		"Enter your phone number with its country code, such as +1 555 555 0123.",
	)
}
```

<a name="queueing-messages"></a>
### 消息排队

在请求期间同步发送 SMS 会增加外部网络延迟，并将请求的成功与 Telnyx 可用性联系起来。改为调用`Queue`通过[队列工作进程](queues.md#running-the-worker)传递消息，失败时自动重试。在拨打`Queue`之前，您可以用`Delay`延迟投递，或者用`OnQueue`选择特定队列并用`OnConnection`连接：

```go
err := sms.To("+15555550123").
	Delay(5*time.Minute).
	OnQueue("sms").
	Queue(r, "Your order shipped.")
```

该任务保存使用您的应用程序密钥加密的消息，因此您可以对登录代码进行排队。与每个任务一样，它等待当前的[数据库事务](queues.md#jobs-and-database-transactions)提交，并且回滚会丢弃它。重试不会向客户发送两次短信，因为每次尝试都会向 Telnyx 发送相同的幂等密钥。

<a name="testing"></a>
## 测试

您不希望您的测试套件向真实的手机发送短信。 `smstest.New`在您的测试应用程序中安装一个测试替身的应用程序，该应用程序记录消息而不是发送消息，并像真正的发送一样检查每一条消息，因此无效的号码仍然无法通过测试：

```go
package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/models"
	"app/tests"
)

func TestCustomersHearWhenTheirOrderShips(t *testing.T) {
	client := tests.New(t)
	texts := smstest.New(client)

	user := models.User{Name: "Taylor", Email: "taylor@laravel.com", Phone: "+15555550123"}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	order := models.Order{UserID: user.ID, Total: 2500}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatal(err)
	}

	page := fmt.Sprintf("/orders/%d", order.ID)
	client.From(page).Post(page+"/ship", nil).AssertRedirectBack()

	texts.AssertSent(func(message sms.Message) bool {
		return message.To == "+15555550123" && strings.Contains(message.Text, "has shipped")
	})
}
```

测试替身将`Send`计数为已发送，将`Queue`计数为已排队，并且对每个计数都有断言：

| 方法 | 断言或返回 |
| --- | --- |
| `AssertSent(match)`, `AssertQueued(match)` | 已发送或排队的消息匹配`match` |
| `AssertSentTimes(count)`, `AssertQueuedTimes(count)` | 恰好有`count`条消息已发送或排队 |
| `AssertNothingSent()` | 没有消息被发送或排队 |
| `Sent()`, `Queued()` | 每条已发送或排队的消息均按顺序排列 |

`AssertSent`向`match`传入一个`sms.Message`，其中包含`To`、`From`和`Text`字段。`AssertQueued`传入的是`sms.QueuedMessage`，还包含`Sender`、`Connection`、`Queue`和`Delay`字段，便于检查任务将被发往何处：

```go
texts.AssertQueued(func(message sms.QueuedMessage) bool {
	return message.Queue == "sms" && message.Delay == 5*time.Minute
})
```
