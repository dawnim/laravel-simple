# Slack

- [简介](#introduction)
- [设置 Slack 应用程序](#setting-up-a-slack-app)
- [路由通知](#routing-notifications)
    - [发布到您自己的工作区](#posting-to-your-own-workspace)
    - [发布到用户的工作区](#posting-to-your-users-workspaces)
- [写消息](#writing-messages)
    - [文本和转义](#text-and-escaping)
    - [消息区块](#blocks)
    - [消息选项](#message-options)
    - [Slack 的限制](#slacks-limits)
- [按钮和菜单](#buttons-and-menus)
    - [接收交互](#receiving-interactions)
    - [书写动作](#writing-actions)
    - [菜单](#menus)
    - [回复用户](#replying-to-the-user)
- [测试](#testing)

<a name="introduction"></a>
## 简介

许多团队已经关注 Slack 的部署、支付和操作警报，这使其成为发送通知的自然场所。 Laravel 可以将[通知](notifications.md)作为[Block Kit](https://docs.slack.dev/block-kit)消息发送到 Slack，其中包含部分、字段、图像和交互式按钮，当有人单击它们时，这些按钮会运行应用程序的代码，例如从付款提醒中退还发票。

例如，假设您的应用程序有一个`Team`模型。此通知会在部署站点时向团队发出警报：

```go
// notifications/deployed.go
package notifications

import (
	"context"

	"go.laravel.com/notification"
	"go.laravel.com/slack"

	"app/models"
)

type Deployed struct {
	Site   string
	Commit string
	URL    string
}

func (n Deployed) Messages(ctx context.Context, team *models.Team) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{slack.Message{
			Text: slack.Markdownf("%s was deployed", n.Site),
			Blocks: []slack.Block{
				slack.Header{Text: "Deployment finished"},
				slack.Section{Text: slack.Markdownf("Deployed `%s` to *%s*.", n.Commit, n.Site)},
				slack.Actions{Elements: []slack.Element{
					slack.Button{Label: "View deployment", URL: n.URL, Style: slack.Primary},
				}},
			},
		}},
	}, nil
}
```

一旦你有[设置 Slack 应用程序](#setting-up-a-slack-app)并给团队一个[Slack路由](#routing-notifications)，就用`notification.Send(r, deployed, team)`发送。

<a name="setting-up-a-slack-app"></a>
## 设置 Slack 应用程序

在发送 Slack 消息之前，请创建一个 Slack 应用程序。该应用程序是发布您的消息的机器人，其令牌位于`SLACK_BOT_TOKEN`中。要发布到您自己的工作区，例如针对您的团队的警报：

1. 打开[您的应用程序](https://api.slack.com/apps)，选择**创建新应用** ，然后选择**从头开始** 。为应用程序命名并选择您的工作区。
2. 打开 **OAuth 和权限** 。在**Bot Token范围** 下，添加`chat:write`。
3. 选择“**安装到工作区** ”，然后选择“**允许** ”。
4. 将`xoxb-`开头的**Bot User OAuth Token** 复制到`SLACK_BOT_TOKEN`中。
5. 在频道中输入`/invite @YourApp`，邀请应用程序加入其发布的每个频道。

要在没有邀请的情况下发布到任何公共频道，也请添加`chat:write.public`范围。私人频道总是需要邀请。

当您的消息包含按钮或菜单时，还要将[接收交互](#receiving-interactions)设置为`SLACK_SIGNING_SECRET`。仅发布到客户工作区的应用程序会为每个工作区存储一个令牌，并保留`SLACK_BOT_TOKEN`未设置，如[发布到用户的工作区](#posting-to-your-users-workspaces)所述。

<a name="routing-notifications"></a>
## 路由通知

一个可通知的有一个`SlackRoute`方法，该方法返回一个`slack.Route`，它表明它的 Slack 消息被传递到哪里。

<a name="posting-to-your-own-workspace"></a>
### 发布到您自己的工作区

假设您的团队表有一个`slack_channel_id`列，对于尚未选择频道的团队来说该列为空：

```go
// models/team.go
func (t Team) SlackRoute() slack.Route {
	return slack.Route{Channel: t.SlackChannelID}
}
```

当`SlackRoute`返回没有频道或 webhook 的路由时（就像此处为未选择频道的团队所做的那样），可通知者不会收到 Slack 消息。

路由的`Channel`采用通道ID，例如`C0123ABCDEF`，或名称，例如`#ops`。更喜欢 ID，因为在有人重命名频道后它们仍然有效。您可以在 Slack 的详细信息底部找到频道的 ID。一旦您在 Slack 应用程序设置中打开 **应用程序主页**  下的 **消息选项卡** ，用户 ID（例如`U0123ABCDEF`）就会通过您的应用程序发布到该用户的直接消息。

如果您不需要在应用程序运行时选择渠道或管理机器人令牌，您可以通过设置路由的`Webhook`来将通知路由到 Slack [传入网络钩子](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks)。这对于让客户将 webhook URL 粘贴到他们的通知设置中，或者在不设置`SLACK_BOT_TOKEN`的情况下发布内部警报非常有用：

```go
// models/team.go
func (t Team) SlackRoute() slack.Route {
	return slack.Route{Webhook: t.SlackWebhookURL}
}
```

每个传入的 webhook 都与在 Slack 中创建时选择的通道绑定，因此 Laravel 将每条消息发布到该通道。与机器人令牌不同，传入的 Webhook 无法发布到其他渠道或更改发件人的名称和图标。

<a name="posting-to-your-users-workspaces"></a>
### 发布到用户的工作区

通知客户的平台（例如在每个团队的渠道中发送部署消息）需要在每个客户的工作区中使用其应用程序。每个客户都通过 Slack 的 OAuth 流程添加您的应用程序，这为您的应用程序提供了其工作区的机器人令牌。

<a name="distributing-your-app"></a>
#### 分发您的应用程序

1. 在应用程序的设置中，打开 **OAuth 和权限** 。在**重定向URL** 下，添加您的回调URL，例如`https://example.com/slack/callback`。它必须使用 HTTPS。
2. 添加您的应用程序需要的机器人令牌范围，例如`chat:write`和`incoming-webhook`。使用`incoming-webhook`，添加应用程序的人在 Slack 的同意屏幕上选择一个频道。
3. 打开**管理分发** 并激活公共分发。然后，其他工作区可以添加您的应用程序，而无需在 Slack Marketplace 中列出。
4. 复制**基本信息** 中的**Client ID** 和**Client Secret** ，并将其添加到您的`.env`文件中：

```ini
SLACK_CLIENT_ID=1234567890.1234567890
SLACK_CLIENT_SECRET=your-client-secret
```

Laravel 会为您读取这两个值，下一节中的`slack`函数会使用它们，因此您的应用程序不会自行传递它们。

<a name="adding-the-app-to-a-workspace"></a>
#### 将应用程序添加到工作区

两个处理函数添加该应用程序：一个将客户发送到 Slack，另一个处理函数将客户发送回 Slack。第一个在[会话](session.md)中存储随机的`state`，第二个对其进行检查，因此另一个站点无法将其自己的工作区连接到您客户的团队。

假设每个用户都有一个`team_id`列，并且您的团队表有一个`slack_channel_id`列和一个名为`slack_bot_token`的可为空的`text`列。任何持有机器人令牌的人都可以在客户的工作区中发布您的应用程序，因此[加密列](encryption.md#encrypting-model-columns)：

```go
// models/team.go
type Team struct {
	ID             int64                    `json:"id"`
	Name           string                   `json:"name"`
	SlackChannelID string                   `json:"slack_channel_id"`
	SlackBotToken  *crypt.Encrypted[string] `json:"-"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}
```

`slack.AuthorizeURL`返回 Slack 同意屏幕的地址，以及您的客户端 ID、范围和状态。客户允许应用程序后，`slack.Install`用 Slack 发回的代码交换工作区的机器人令牌和客户选择的频道。回调将两者存储在团队中：

```go
// handlers/slackapp/slackapp.go
package slackapp

import (
	"crypto/rand"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"
	"go.laravel.com/web"

	"app/models"
)

func Connect(r *web.Request) *web.Response {
	state := rand.Text()

	r.Session().Put("slack.state", state)

	return web.Redirect(slack.AuthorizeURL(r, state, "chat:write", "incoming-webhook"))
}

func Callback(r *web.Request) *web.Response {
	var params struct {
		State string `json:"state"`
		Code  string `json:"code"`
	}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	state, _ := r.Session().Pull[string]("slack.state")
	if state == "" || state != params.State {
		return web.Abort(http.StatusForbidden)
	}

	if params.Code == "" {
		return web.Abort(http.StatusBadRequest)
	}

	installation, err := slack.Install(r, params.Code)
	if err != nil {
		return web.Fail(err)
	}

	team, err := model.Find[models.Team](r, r.User[models.User]().TeamID)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &team, db.Values{
		"slack_channel_id": installation.Webhook.ChannelID,
		"slack_bot_token":  installation.BotToken,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/settings/notifications")
}
```

当客户取消时，Slack 会向他们发送回`error`查询参数而不是`code`，因此回调会响应`400`。

为经过身份验证的用户在`routes/web.go`中注册两个处理函数，因此会话中间件处于活动状态：

```go
// routes/web.go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/slack/connect", slackapp.Connect)
	route.Get("/slack/callback", slackapp.Callback)
})
```

然后使用团队设置页面上的 **添加到 Slack**  按钮链接到第一条路由：

```html
<a href="/slack/connect">Add to Slack</a>
```

<a name="routing-to-an-installation"></a>
#### 向指定安装实例发送通知

一旦团队连接了他们的工作区，请更新团队的`SlackRoute`方法，以使用该团队自己的机器人令牌而不是`SLACK_BOT_TOKEN`发布每个通知。因为`SlackBotToken`是`crypt.Encrypted[string]`，Laravel 在模型加载时对其进行解密，所以你可以将其`Value`作为路由的`Token`传递：

```go
// models/team.go
func (t Team) SlackRoute() slack.Route {
	if t.SlackBotToken == nil || t.SlackChannelID == "" {
		return slack.Route{}
	}

	return slack.Route{Channel: t.SlackChannelID, Token: t.SlackBotToken.Value}
}
```

尚未添加您的应用程序的团队会获得空路由，因此该团队不会收到 Slack 消息。

团队通常希望稍后在另一个渠道中发布消息，例如他们在您的设置页面上选择的渠道。将该频道的 ID 存储在`slack_channel_id`中，并要求团队邀请您的应用程序加入`/invite @YourApp`的频道。当应用具有`chat:write.public`范围时，公共频道不需要邀请。

<a name="writing-messages"></a>
## 写消息

通过将`slack.Message`添加到其`Channels`中，将通知发布到 Slack。消息以其后备文本开始。 Slack 在桌面和移动通知中显示此文本，并将其提供给屏幕阅读器来代替块，因此请使其与块保持同步：

```go
message := slack.Message{Text: "Invoice #42 was paid by Taylor"}
```

<a name="text-and-escaping"></a>
### 文本和转义

Slack 将`&`、`<`和`>`读取为标记。例如，`<!channel>`通知整个频道，`<https://example.com|click>`是一个链接。消息的文本、节的文本和节的字段都是`slack.Markdown`，Laravel 会按原样发送，因此您在代码中编写的文本可能会使用 Slack 的格式，例如`*bold*`、`_italic_`和`` `code` ``。

来自其他来源的文本（如客户姓名）必须先转义，以免有人将姓名设为`<!channel>`而通知整个频道。Go 不允许把`string`变量赋给`slack.Markdown`字段，请使用以下函数构造 Markdown：

| 功能 | 退货 |
| --- | --- |
| `slack.Markdownf("*%s* paid", name)` | Markdown 格式类似于`fmt.Sprintf`，它会转义每个参数，除非它是`slack.Markdown` |
| `slack.Escape(text)` | 带有`&`、`<`、`>`的文本转义 |
| `slack.Mention(userID)` | 通知用户的提及，如`<@U0123ABCDEF>` |
| `slack.Link(url, label)` | 带有转义标签的链接 |
| `slack.Date(t)` | 每个读者在自己的时区看到的日期和时间 |

将它们与`Markdownf`组合起来，这使得每一个都保持原样，因为它已经是`slack.Markdown`了：

```go
text := slack.Markdownf(
	"%s deployed %s at %s",
	slack.Mention("U0123ABCDEF"),
	slack.Link("https://forge.test", "forge.test"),
	slack.Date(date.Now(ctx)),
)
```

要发送您自己的标记，例如`<!here>`，请转换一个常量，如`slack.Markdown("<!here> The deploy failed.")`。切勿转换用户编写的文本。

<a name="blocks"></a>
### 消息区块

![包含金额和计划字段的发票支付 Slack 消息，以及用于查看发票和打开账单的按钮](images/slack-invoice-paid.webp)

将消息的`Blocks`中的[块套件元件](https://docs.slack.dev/reference/block-kit/block-elements)按照从上到下的顺序列出：

```go
message := slack.Message{
	Text: "Invoice #42 was paid",
	Blocks: []slack.Block{
		slack.Header{Text: "Invoice paid"},
		slack.Section{
			Text: "Taylor paid invoice *#42*.",
			Fields: []slack.Field{
				{Label: "Amount", Value: "$1,200"},
				{Label: "Plan", Value: "Pro"},
			},
			Accessory: slack.Image{URL: "https://example.com/avatars/taylor.png", AltText: "Taylor"},
		},
		slack.Divider{},
		slack.Image{URL: "https://example.com/charts/revenue.png", AltText: "Revenue this month"},
		slack.Actions{Elements: []slack.Element{
			slack.Button{
				Label: "View invoice",
				URL:   "https://example.com/invoices/42",
				Style: slack.Primary,
			},
			slack.Button{Label: "Billing", URL: "https://example.com/billing"},
		}},
		slack.Context{Elements: []slack.ContextElement{slack.Markdown("Sent by Example")}},
	},
}
```

| 块 | 添加 |
| --- | --- |
| `slack.Header` | 大号、粗体、纯文本 |
| `slack.Section` | Markdown 文本、最多十个两列字段和一个附件（按钮、菜单或图像） |
| `slack.Divider` | 块之间有一条线 |
| `slack.Image` | 一张图片 |
| `slack.Actions` | 按钮和菜单并排 |
| `slack.Context` | 小文字和图像，例如`slack.Markdown("Deployed by Taylor")`旁边的`slack.Image` |
| `slack.JSONBlock` | 任何块，写为Slack的JSON，对于这里没有类型的块，例如`rich_text` |

`slack.Button`加`URL`打开网址，加`Action`则运行[互动动作](#writing-actions)。设置`Style: slack.Primary`为绿色按钮，设置为`slack.Danger`为红色按钮，设置`Confirm: &slack.Confirm{Text: "Refund $1,200?"}`为在操作运行之前需要确认。

> [!NOTE]
> 要在设计消息时检查消息的布局，请打印`message.BuilderURL()`返回的链接，这将打开预加载了块的 Slack 的 Block Kit Builder。

<a name="message-options"></a>
### 消息选项

除了块之外，消息还具有用于线程和链接预览的字段：将`Thread`设置为消息的时间戳以在其线程内回复，`ReplyBroadcast`也可以在频道中显示回复，`HideLinkPreviews`或`HideMediaPreviews`关闭Slack的自动预览。

要以其他名称或图标发布，例如带有火箭的“部署机器人”，请设置`Username`和`IconEmoji`或`IconURL`。这些字段需要`chat:write.customize`范围，而 webhooks 会忽略它们：

```go
message := slack.Message{
	Text:             "Deploy finished.",
	Thread:           "1700000000.000100",
	HideLinkPreviews: true,
	Username:         "Deploy bot",
	IconEmoji:        ":rocket:",
}
```

<a name="slacks-limits"></a>
### Slack 的限制

Slack 会拒绝超过其 Block Kit 限制的消息，例如一条消息 50 个块、部分文本 3,000 个字符以及按钮标签中的 75 个字符。 Laravel 在发送任何内容之前，在通知构建消息时会根据这些限制检查每条消息，因此超过限制的消息会在测试中失败，而不仅仅是在生产中失败。

当 Slack 由于其他原因拒绝消息时，发送会失败并出现 Slack 错误，例如`channel_not_found`或`not_in_channel`。

<a name="buttons-and-menus"></a>
## 按钮和菜单

有些消息要求响应，例如带有**退款** 按钮的付款提醒或带有用于设置其优先级的菜单的事件。当有人单击按钮或从菜单中进行选择时，Slack 会向您的应用程序发送请求。 Laravel 检查 Slack 是否签署了请求，然后运行按钮的操作，这可能会更新消息或回复单击的人。

<a name="receiving-interactions"></a>
### 接收交互

如果您的消息包含带有`Action`的按钮或菜单，则仅需要交互端点。如果您只发送单向通知或带有`URL`的按钮，则可以跳过此设置。

1. 挂载`routes/api.go`中的`slack.Interactions`，其路由跳过CSRF保护：

    ```go
    // routes/api.go
    route.Handle("POST /slack/interactions", slack.Interactions{})
    ```

2. 在应用程序的设置中，打开**交互性和快捷方式** 并启用**交互性** 。将**请求URL** 设置为路由的URL，例如`https://example.com/api/slack/interactions`。如果**Socket Mode** 启用，请先在**设置** 下将其关闭，因为`slack.Interactions`通过HTTP接收请求。
3. 将**基本信息** 中的**签名秘钥** 复制到`SLACK_SIGNING_SECRET`中。

Slack 期望在三秒内得到响应，因此`slack.Interactions`将每个操作排队并立即响应。 [运行队列工作进程](queues.md#running-the-worker)，或在开发中设置`QUEUE_CONNECTION=sync`以在请求期间运行操作。

<a name="writing-actions"></a>
### 书写动作

动作是一种类型，其字段是其数据。它的`Handle`方法接收`ctx`和`*slack.Interaction`。您可以在呈现其按钮的通知旁边定义一个操作，或者随着应用程序的增长将您的操作分组到`actions`包中。

例如，假设您的用户表有`slack_id`和`is_admin`列，而您的发票表有一个可以为空的`refunded_at`列。当管理员单击按钮时，此操作将退还发票：

```go
// actions/refund.go
package actions

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/slack"

	"app/models"
)

type Refund struct {
	InvoiceID int64 `json:"invoice_id"`
}

func (a Refund) Handle(ctx context.Context, interaction *slack.Interaction) error {
	user, err := model.Query[models.User]().WhereEq("slack_id", interaction.UserID).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return interaction.Reply(ctx, slack.Message{
			Text: "Connect your Slack account to refund invoices.",
		})
	}
	if err != nil {
		return err
	}

	if !user.IsAdmin {
		return interaction.Reply(ctx, slack.Message{Text: "Only admins can refund invoices."})
	}

	_, err = db.Table("invoices").
		WhereEq("id", a.InvoiceID).
		Update(ctx, db.Values{"refunded_at": date.Now(ctx)})
	if err != nil {
		return err
	}

	text := slack.Markdownf("Invoice #%d refunded by %s", a.InvoiceID, slack.Mention(interaction.UserID))

	return interaction.Update(ctx, slack.Message{Text: text})
}
```

在应用程序选项中的`bootstrap/app.go`中列出每个操作类型的值，以便队列工作人员可以在 Slack 发回操作时找到该操作。单击未列出的操作类型不会执行任何操作：

```go
SlackActions: []slack.Action{actions.Refund{}},
```

将操作放入按钮中，Slack 会在每次单击时将其发回：

```go
slack.Button{
	Label:   "Refund",
	Action:  actions.Refund{InvoiceID: 42},
	Style:   slack.Danger,
	Confirm: &slack.Confirm{Text: "Refund $1,200?"},
}
```

`Handle`返回`error`，这会使操作的工作失败，就像错误使任何其他工作失败一样。

该消息将操作的字段存储为 JSON，因此将它们保留为 ID 并将其余部分加载到`Handle`中。没有人可以更改这些字段，因为 Slack 会签署每个请求，但任何可以看到该消息的人都可以单击该按钮。请务必检查`Handle`点击的人是否可以执行该操作，如上面的`Refund`那样。

因为动作以[队列任务](queues.md)运行，所以动作可能具有与[其他任务](queues.md#job-options)相同的`JobOptions`方法，例如给它自己的队列和一些尝试：

```go
func (Refund) JobOptions() queue.Options {
	return queue.Options{Queue: "slack", Tries: 3}
}
```

Slack 还会在每次点击时发回操作的名称。默认情况下，名称是类型的包路径和名称，例如`app/actions.Refund`，因此移动或重命名类型会破坏已发送消息中的按钮。在重命名一个动作之前，给它一个返回其旧名称的`ActionName`方法。例如，如果将`Refund`重命名为`IssueRefund`：

```go
func (IssueRefund) ActionName() string { return "app/actions.Refund" }
```

> [!NOTE]
> 为了填写用户的`slack_id`，大多数应用程序要么使用 Slack 的[`users.lookupByEmail`](https://docs.slack.dev/reference/methods/users.lookupByEmail)Web API 方法（需要`users:read.email`机器人作用域）通过电子邮件进行查找，并将 ID 存储在用户上，或者在用户通过 OAuth 连接其 Slack 帐户时存储它。

<a name="menus"></a>
### 菜单

您可以在`Actions`块内添加菜单，或将一个菜单附加到某个部分的文本旁边作为该部分的`Accessory`。

`slack.Select`显示最多 100 个选项的下拉列表，每个选项都有相同类型的操作，选择一个选项即可运行其操作。例如，假设您的应用程序定义了带有`IncidentID`和`Level`的`SetPriority`操作：

```go
priority := slack.Select{Placeholder: "Set priority", Options: []slack.Option{
	{Label: "Low", Action: actions.SetPriority{IncidentID: 7, Level: "low"}},
	{Label: "High", Action: actions.SetPriority{IncidentID: 7, Level: "high"}},
}}

message := slack.Message{
	Text:   "Incident #7 opened",
	Blocks: []slack.Block{slack.Actions{Elements: []slack.Element{priority}}},
}
```

当您想要一个紧凑的“⋯”按钮而不是完整的下拉菜单时，请使用`slack.Overflow`最多五个选项。它与次要操作部分的`Accessory`完美搭配：

```go
menu := slack.Overflow{Options: []slack.Option{
	{Label: "Acknowledge", Action: actions.ManageIncident{IncidentID: 7, Status: "acknowledged"}},
	{Label: "Close", Action: actions.ManageIncident{IncidentID: 7, Status: "closed"}},
}}

section := slack.Section{Text: "Incident *#7*: API latency spike", Accessory: menu}
```

要让某人从工作区的用户中进行选择，请使用`slack.UsersSelect`和要运行的操作：

```go
assign := slack.UsersSelect{
	Placeholder: "Assign to...",
	Action:      actions.AssignIncident{IncidentID: 7},
}
```

在操作的`Handle`方法中，从`interaction.SelectedUser`中读取所选用户的 Slack ID：

```go
if slackUserID := interaction.SelectedUser; slackUserID != "" {
	// Assign the incident...
}
```

同样，`slack.ConversationsSelect`让某人从工作区中选择一个频道或对话，`interaction.SelectedConversation`将所选对话的 ID 保存在`Handle`中：

```go
forward := slack.ConversationsSelect{
	Placeholder: "Forward to channel...",
	Action:      actions.ForwardIncident{IncidentID: 7},
}
```

<a name="replying-to-the-user"></a>
### 回复用户

`*slack.Interaction`通过 Slack 每次点击时发送的响应 URL 进行响应，因此不需要机器人令牌。

要发送只有点击按钮或菜单的人才能看到的消息，请拨打`Reply`：

```go
err := interaction.Reply(ctx, slack.Message{Text: "Only admins can refund invoices."})
```

要替换保留按钮或菜单的消息，请拨打`Update`。 `Reply`和`Update`都取`slack.Message`，所以响应也可能有块：

```go
err := interaction.Update(ctx, slack.Message{
	Text:   "Invoice #42 refunded",
	Blocks: []slack.Block{slack.Section{Text: "Invoice *#42* has been refunded."}},
})
```

要完全删除该消息，请拨打`Delete`：

```go
err := interaction.Delete(ctx)
```

Slack 允许在 30 分钟内对一次点击最多做出 5 次响应。之后，发送通知。

<a name="testing"></a>
## 测试

在测试中，您可以检查 Slack 通知是否随预期内容一起发送，而无需发布到真实工作区。 [通知测试替身](notifications.md#testing)与其他通道一起记录Slack消息，`Message[slack.Message]()`返回构建的消息：

```go
package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/slack"

	"app/models"
	"app/notifications"
	"app/tests"
)

func TestDeployingNotifiesTheTeam(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	team := &models.Team{Name: "Forge", SlackChannelID: "C0123ABCDEF"}
	if err := model.Create(client.Context(), team); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/teams/%d/deployments", team.ID), nil).AssertOK()

	sent.AssertSentTo(team, func(deployed notificationtest.Sent[notifications.Deployed]) bool {
		message, ok := deployed.Message[slack.Message]()

		return ok && strings.Contains(string(message.Text), "was deployed")
	})
}
```

超过[Slack 的限制](#slacks-limits)的消息无法通过测试，因为它会导致真正的发送失败。要检查 Slack 收到的 JSON，请模拟[HTTP客户端](http-client.md#testing)，然后将请求正文读取到`slack.com/api/chat.postMessage`。

要测试一个动作，您可以使用您自己的`Interaction`来调用其`Handle`方法。 `slacktest.Fake`记录操作的响应，而不是将其发送到 Slack，并将响应的`Response`字段设置为`slack.Replied`、`slack.Updated`或`slack.Deleted`。例如，此测试检查[`Refund`](#writing-actions)操作是否拒绝非管理员用户：

```go
func TestOnlyAdminsCanRefundInvoices(t *testing.T) {
	client := tests.New(t)
	posts := slacktest.New(client)

	// Create a user who isn't an admin, with the Slack ID U0123ABCDEF...

	interaction := &slack.Interaction{UserID: "U0123ABCDEF", ChannelID: "C0123ABCDEF"}

	err := actions.Refund{InvoiceID: 42}.Handle(client.Context(), interaction)
	if err != nil {
		t.Fatal(err)
	}

	posts.AssertSent(func(post slack.Post) bool {
		return post.Response == slack.Replied && post.Message.Text == "Only admins can refund invoices."
	})
}
```
