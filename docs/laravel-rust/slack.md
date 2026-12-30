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

许多团队已经监控 Slack 的部署、支付和操作警报，使其成为发送通知的自然场所。 Laravel 可以将[通知](notifications.md)作为[Block Kit](https://docs.slack.dev/block-kit)消息发送到 Slack，其中包含直接触发应用程序代码的部分、字段、图像和交互式按钮，例如从付款提醒中退还发票。

例如，假设您的应用程序有一个`Team`模型。此通知会在部署站点时向团队发出警报：

```rust
use laravel::notification;
use laravel::slack::{self, Button, Message, Section};

pub struct Deployed {
    pub site: String,
    pub commit: String,
    pub url: String,
}

#[notification]
impl Deployed {
    fn slack(&self, _team: &Team) -> Message {
        Message::new(format!("{} was deployed", self.site))
            .header("Deployment finished")
            .section(Section::new(slack::markdown!(
                "Deployed `{}` to *{}*.",
                self.commit,
                self.site,
            )))
            .actions([Button::link("View deployment", &self.url).primary()])
    }
}
```

一旦你有[设置 Slack 应用程序](#setting-up-a-slack-app)并给团队一个[Slack路由](#routing-notifications)，就通过`notification::to(&team).send(deployed)`发送。

<a name="setting-up-a-slack-app"></a>
## 设置 Slack 应用程序

在发送 Slack 消息之前，请创建一个 Slack 应用程序。该应用程序是发布您的消息的机器人，其令牌位于`SLACK_BOT_TOKEN`中。要发布到您自己的工作区，例如针对您的团队的警报：

1. 打开[您的应用程序](https://api.slack.com/apps)，选择**创建新应用** ，然后选择**从头开始** 。为应用程序命名并选择您的工作区。
2. 打开 **OAuth 和权限** 。在**Bot Token范围** 下，添加`chat:write`。
3. 选择“**安装到工作区** ”，然后选择“**允许** ”。
4. 将`xoxb-`开头的**Bot User OAuth Token** 复制到`SLACK_BOT_TOKEN`中。
5. 在频道中输入`/invite @YourApp`，邀请应用程序加入其发布的每个频道。

要在没有邀请的情况下发布到任何公共频道，也请添加`chat:write.public`范围。私人频道总是需要邀请。

当您的消息包含按钮或菜单时，还要将[接收交互](#receiving-interactions)配置为`SLACK_SIGNING_SECRET`。专门发布到客户工作空间的应用程序存储每个工作空间的令牌并保持`SLACK_BOT_TOKEN`未设置；在[发布到用户的工作区](#posting-to-your-users-workspaces)下进行配置。

<a name="routing-notifications"></a>
## 路由通知

Notificates 实现`ReceivesSlack`来指定其 Slack 消息的传递位置。

<a name="posting-to-your-own-workspace"></a>
### 发布到您自己的工作区

假设您的团队表有一个可为空的`slack_channel_id`列：

```rust
use laravel::notification::ReceivesSlack;
use laravel::slack::Route;

impl ReceivesSlack for Team {
    fn slack_route(&self) -> Option<Route> {
        self.slack_channel_id.as_deref().map(Route::channel)
    }
}
```

当`slack_route`返回`None`时，正如此处对于尚未选择频道的团队所做的那样，可通知者不会收到 Slack 消息。

`Route::channel`采用通道ID，例如`C0123ABCDEF`，或名称，例如`#ops`。更喜欢 ID，因为在有人重命名频道后它们仍然有效。您可以在 Slack 的详细信息底部找到频道的 ID。一旦您在 Slack 应用程序设置中的 **应用程序主页** 下启用 **消息选项卡**，传递用户 ID（例如`U0123ABCDEF`）即可通过您的应用程序发布到该用户的直接消息。

如果您不需要动态选择频道或管理机器人令牌，您可以将通知路由到 Slack[传入网络钩子](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks)而不是使用`Route::webhook`。这对于让客户将 Webhook URL 粘贴到其通知设置中，或者在不配置`SLACK_BOT_TOKEN`的情况下发布内部警报非常有用：

```rust
use laravel::notification::ReceivesSlack;
use laravel::slack::Route;

impl ReceivesSlack for Team {
    fn slack_route(&self) -> Option<Route> {
        self.slack_webhook_url.as_deref().map(Route::webhook)
    }
}
```

每个传入的 webhook 都与在 Slack 中创建时选择的特定通道绑定，因此 Laravel 将每条消息直接发布到该通道。与机器人令牌不同，传入的 Webhook 无法发布到任意渠道或自定义发件人的用户名和图标。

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

Laravel 将这两个值读取到您的`slack`配置中，以便`slack::authorize_url`和`slack::install`自动使用它们。

<a name="adding-the-app-to-a-workspace"></a>
#### 将应用程序添加到工作区

两个处理函数添加该应用程序：一个将客户发送到 Slack，另一个处理函数将客户发送回 Slack。第一个在会话中存储随机的`state`，第二个对其进行检查，因此另一个站点无法将其自己的工作区连接到您客户的团队。

假设每个用户都有一个`team_id`列，并且您的`Team`模型定义了一个可为空的`slack_channel_id`列以及一个[加密的](encryption.md#encrypting-model-columns)`slack_bot_token: Option<Encrypted<String>>`列。 `slack::authorize_url`使用您的客户端 ID、请求的范围和`state`构建 Slack 的同意屏幕 URL。客户批准您的应用程序后，`slack::install`将 Slack 发回的代码交换为工作区的机器人令牌和客户选择的渠道，并且回调将两者存储在团队中：

```rust
use laravel::auth::Authenticated;
use laravel::model::update;
use laravel::prelude::*;
use laravel::slack;

pub async fn connect(session: Session) -> laravel::Result<Redirect> {
    let state = laravel::str::random(40);

    session.put("slack_state", &state);

    Ok(Redirect::to(slack::authorize_url(
        &state,
        ["chat:write", "incoming-webhook"],
    )?))
}

#[laravel::query]
pub struct Callback {
    code: String,
    state: String,
}

pub async fn callback(
    user: Authenticated<User>,
    session: Session,
    Query(Callback { code, state: sent }): Query<Callback>,
) -> laravel::Result<Redirect> {
    let state = session.pull::<String>("slack_state");
    laravel::abort_unless(state.as_deref() == Some(sent.as_str()), 403)?;

    let installation = slack::install(&code).await?;

    let mut team = Team::find_or_fail(user.team_id).await?;

    update!(team {
        slack_channel_id: installation.webhook.map(|webhook| webhook.channel_id),
        slack_bot_token: installation.bot_token,
    })
    .await?;

    Ok(Redirect::to("/settings/notifications"))
}
```

当客户取消时，Slack 会向他们发送回`error`查询参数而不是`code`，因此回调会响应`400`。

为经过身份验证的用户在`routes::web`中注册两个处理函数，以便会话中间件处于活动状态。假设处理函数住在`http::handlers::slack_app`：

```rust
use laravel::auth::Authenticate;

pub fn routes(route: &mut Router) {
    route.middleware(Authenticate).group(|route| {
        route.get("/slack/connect", slack_app::connect);
        route.get("/slack/callback", slack_app::callback);
    });
}
```

然后使用团队设置页面上的 **添加到 Slack**  按钮链接到第一条路由：

```html
<a href="/slack/connect">Add to Slack</a>
```

<a name="routing-to-an-installation"></a>
#### 向指定安装实例发送通知

一旦团队连接了他们的工作区，请更新您的`ReceivesSlack`实施，以使用该团队自己的机器人令牌而不是全局`SLACK_BOT_TOKEN`来验证每个通知。因为`slack_bot_token`是`Encrypted<String>`列，Laravel 在模型加载时会自动解密它，所以你可以直接将其传递给`.token(...)`：

```rust
use laravel::notification::ReceivesSlack;
use laravel::slack::Route;

impl ReceivesSlack for Team {
    fn slack_route(&self) -> Option<Route> {
        Some(
            Route::channel(self.slack_channel_id.as_deref()?)
                .token(self.slack_bot_token.as_ref()?.as_str()),
        )
    }
}
```

团队通常希望稍后在另一个渠道中发布消息，例如他们在您的设置页面上选择的渠道。将该频道的 ID 存储在`slack_channel_id`中，并要求团队邀请您的应用程序加入`/invite @YourApp`的频道。当应用具有`chat:write.public`范围时，公共频道不需要邀请。

<a name="writing-messages"></a>
## 写消息

通知的`slack`方法返回用后备文本初始化的`slack::Message`。 Slack 在桌面和移动通知中显示此文本，并将其公开给屏幕阅读器而不是块，因此请使其与块内容保持一致：

```rust
use laravel::slack::Message;

let message = Message::new("Invoice #42 was paid by Taylor");
```

<a name="text-and-escaping"></a>
### 文本和转义

Slack 将`&`、`<`和`>`读取为标记。例如，`<!channel>`通知整个频道，`<https://example.com|click>`是一个链接。 Laravel 在您提供消息的每个字符串中都会转义这些字符，因此名为`<!channel>`的客户无法通知您的整个频道。 Slack 的其他格式仍然适用于字符串，例如`*bold*`、`_italic_`和`` `code` ``。

要发送提及、链接和日期，请构建`slack::Markdown`，Laravel 按原样发送：

| 功能 | 退货 |
| --- | --- |
| `slack::markdown!("*{}* paid", name)` | Markdown 格式如`format!`，转义插值参数，除非它们是`Markdown` |
| `slack::mention(user_id)` | 通知用户的提及，如`<@U0123ABCDEF>` |
| `slack::link(url, label)` | 带有转义标签的链接 |
| `slack::date(timestamp)` | 每个读者在自己的时区看到的日期和时间 |
| `Markdown::raw(markup)` | 自己写的标记，如`<!here>` |

将它们与`markdown!`组合起来：

```rust
use laravel::slack;

let text = slack::markdown!(
    "{} deployed {} at {}",
    slack::mention("U0123ABCDEF"),
    slack::link("https://forge.test", "forge.test"),
    slack::date(laravel::now()),
);
```

切勿传递用户写入`Markdown::raw`的文本。

<a name="blocks"></a>
### 消息区块

![包含金额和计划字段的发票支付 Slack 消息，以及用于查看发票和打开账单的按钮](images/slack-invoice-paid.webp)

`Message`上的连锁积木方法从上到下依次堆叠[块套件元件](https://docs.slack.dev/reference/block-kit/block-elements)：

```rust
use laravel::slack::{Button, Image, Message, Section};

let message = Message::new("Invoice #42 was paid")
    .header("Invoice paid")
    .section(
        Section::new("Taylor paid invoice *#42*.")
            .field("Amount", "$1,200")
            .field("Plan", "Pro")
            .accessory(Image::new("https://example.com/avatars/taylor.png", "Taylor")),
    )
    .divider()
    .image("https://example.com/charts/revenue.png", "Revenue this month")
    .actions([
        Button::link("View invoice", "https://example.com/invoices/42").primary(),
        Button::link("Billing", "https://example.com/billing"),
    ])
    .context(["Sent by Example"]);
```

| 方法 | 添加 |
| --- | --- |
| `header(text)` | 大号、粗体、纯文本 |
| `section(section)` | A`Section`，或文字代表一 |
| `divider()` | 块之间有一条线 |
| `image(url, alt_text)` | 一张图片 |
| `actions(elements)` | 按钮和菜单并排 |
| `context(elements)` | 小文字和图像 |
| `block(block)` | 任何方块，包括`serde_json::Value`表示没有建造者的方块，例如`rich_text` |

`Section`可以包含 Markdown 文本、最多十个两列字段和一个附件元素（按钮、菜单或图像）。 `actions`和`context`接受同质元素的数组，或者混合元素类型时接受元组（例如`.context((Image::new(avatar_url, "Taylor"), "Deployed by Taylor"))`）。

使用`Button::link(label, url)`打开URL，使用`Button::action(label, action)`触发[互动动作](#writing-actions)。链`.primary()`表示绿色按钮，链`.danger()`表示红色按钮，链`.confirm("Refund $1,200?")`表示在触发操作之前需要确认。

> [!NOTE]
> 要在设计消息时检查消息的布局，请打印`message.builder_url()`，这将打开预装了块的 Slack 的 Block Kit Builder。

<a name="message-options"></a>
### 消息选项

除了块之外，`Message`支持线程和链接预览选项：调用`thread(ts)`在现有线程内回复，`reply_broadcast()`也将回复回显到频道，`unfurl_links(false)`或`unfurl_media(false)`禁用自动预览。

要以其他名称或图标（例如带有火箭的“部署机器人”）发布，请调用`username(name)`、`icon_emoji(":rocket:")`或`icon_url(url)`。这些需要`chat:write.customize`范围，而 webhooks 会忽略它们：

```rust
use laravel::slack::Message;

Message::new("Deploy finished.")
    .thread(&self.thread_ts)
    .unfurl_links(false)
    .username("Deploy bot")
    .icon_emoji(":rocket:")
```

<a name="slacks-limits"></a>
### Slack 的限制

Slack 会拒绝超过其 Block Kit 限制的消息，例如一条消息 50 个块、部分文本 3,000 个字符以及按钮标签中的 75 个字符。 Laravel 在发送任何内容之前都会根据这些限制检查每条消息，因此超过限制的消息会在测试中失败，而不仅仅是在生产中失败。

当 Slack 由于其他原因拒绝消息时，发送会失败并出现 Slack 错误，例如`channel_not_found`或`not_in_channel`。

<a name="buttons-and-menus"></a>
## 按钮和菜单

有些消息要求响应，例如带有**退款** 按钮的付款提醒或带有用于设置其优先级的菜单的事件。当有人单击按钮或从菜单中进行选择时，Slack 会向您的应用程序发送请求。 Laravel 检查 Slack 是否签署了请求，然后运行按钮的操作，这可能会更新消息或回复单击的人。

<a name="receiving-interactions"></a>
### 接收交互

如果您的 Slack 消息包含交互操作按钮（`Button::action`）或菜单，则只需配置交互端点。如果您只发送单向通知或链接按钮（`Button::link`），则可以跳过此设置。

1. 添加`slack::interactions`到`routes::api`的路由，该路由跳过CSRF保护：

    ```rust
    use laravel::slack;

    pub fn routes(route: &mut Router) {
        route.post("/slack/interactions", slack::interactions);
    }
    ```

2. 在应用程序的设置中，打开**交互性和快捷方式**并启用**交互性**。将**请求URL**设置为路由的URL，例如`https://example.com/api/slack/interactions`。如果**Socket Mode**启用，请先在**设置**下将其关闭，因为`slack::interactions`通过HTTP接收请求。
3. 将**基本信息** 中的**签名秘钥** 复制到`SLACK_SIGNING_SECRET`中。

Slack 期望在三秒内得到响应，因此`slack::interactions`将每个操作排队并立即响应。 [运行队列工作进程](queues.md#running-the-worker)，或者在开发中设置`QUEUE_CONNECTION=sync`，在请求过程中同步执行动作。

<a name="writing-actions"></a>
### 书写动作

动作是一个可序列化的结构体，其中`impl`上的`#[slack::action]`定义了其异步`handle`方法。只要在`src/lib.rs`中声明了它们的模块，Laravel 就会自动发现操作，因此您可以在呈现其按钮的通知旁边定义一个操作（例如，在`src/notifications/`中），或者随着应用程序的增长将它们分组到专用的`src/slack/`模块中。

例如，假设您的用户表具有可为空的`slack_id`和`is_admin`列，并且您的发票表具有可为空的`refunded_at`列。当管理员单击按钮时，此操作将退还发票：

```rust
use laravel::model::update;
use laravel::slack::{self, Interaction};
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct Refund {
    pub invoice_id: i64,
}

#[slack::action]
impl Refund {
    async fn handle(self, interaction: &Interaction) -> laravel::Result<()> {
        let user = User::first_where(User::slack_id.eq(interaction.user_id())).await?;

        let Some(user) = user else {
            return interaction.reply("Connect your Slack account to refund invoices.").await;
        };

        if !user.is_admin {
            return interaction.reply("Only admins can refund invoices.").await;
        }

        let mut invoice = Invoice::find_or_fail(self.invoice_id).await?;

        update!(invoice { refunded_at: laravel::now() }).await?;

        let message = slack::markdown!(
            "Invoice #{} refunded by {}",
            self.invoice_id,
            slack::mention(interaction.user_id()),
        );

        interaction.update(message).await
    }
}
```

将操作放入按钮中，Slack 会在每次单击时将其发回：

```rust
use laravel::slack::Button;

Button::action("Refund", Refund { invoice_id: 42 }).danger().confirm("Refund $1,200?")
```

`handle`占用`self`，以及可选的`&Interaction`、`Inject<T>`服务和`Section<T>`配置部分。返回`()`或`laravel::Result<()>`。

该消息存储操作的字段，因此将它们保留为 ID，并将其余部分加载到`handle`中。没有人可以更改这些字段，因为 Slack 会签署每个请求，但任何可以看到该消息的人都可以单击该按钮。请务必检查`handle`点击的人是否可以执行该操作，如上面的`Refund`那样。

操作以[队列任务](queues.md)运行，因此`#[slack::action]`支持与[`#[job]`](queues.md#job-options)相同的选项，例如`queue`、`tries`以及稳定的`name`：

```rust
#[slack::action(name = "refund", queue = "slack", tries = 3)]
impl Refund {
    async fn handle(self, interaction: &Interaction) -> laravel::Result<()> {
        // ...
    }
}
```

> [!NOTE]
> 为了填充用户的`slack_id`，大多数应用程序要么使用 Slack 的[`users.lookupByEmail`](https://docs.slack.dev/reference/methods/users.lookupByEmail)Web API 方法（需要`users:read.email`机器人范围）通过电子邮件查找它并缓存用户的 ID，或者在用户通过 OAuth 连接其 Slack 帐户时存储它。

<a name="menus"></a>
### 菜单

您可以在`actions`块内添加交互式菜单，或在带有`Section::accessory`的部分文本旁边附加一个菜单。

`Select`显示最多 100 个绑定到相同类型操作的自定义选项的下拉列表，在选择时分派所选选项的操作。例如，假设您的应用程序定义了一个带有`incident_id`和`Level`枚举的`SetPriority`操作：

```rust
use laravel::slack::{Message, Select};

let priority = Select::new("Set priority")
    .option("Low", SetPriority { incident_id: 7, level: Level::Low })
    .option("High", SetPriority { incident_id: 7, level: Level::High });

Message::new("Incident #7 opened").actions([priority])
```

当您想要一个紧凑的“⋯”按钮而不是完整的下拉菜单时，请使用`Overflow`最多五个选项。它自然地与`Section::accessory`配对进行次要动作：

```rust
use laravel::slack::{Overflow, Section};

let menu = Overflow::new()
    .option(
        "Acknowledge",
        ManageIncident { incident_id: 7, action: IncidentAction::Acknowledge },
    )
    .option("Close", ManageIncident { incident_id: 7, action: IncidentAction::Close });

Section::new("Incident *#7*: API latency spike").accessory(menu)
```

要让某人从工作区的用户中进行选择，请使用`UsersSelect`和要调度的操作：

```rust
use laravel::slack::{Message, UsersSelect};

Message::new("Incident #7 opened").actions([
    UsersSelect::new("Assign to...", AssignIncident { incident_id: 7 }),
])
```

在操作的`handle`方法中，调用`interaction.selected_user()`来读取所选用户的 Slack ID：

```rust
if let Some(slack_user_id) = interaction.selected_user() {
    // Assign the incident...
}
```

同样，`ConversationsSelect`让某人从工作区中选择一个 Slack 频道或对话，`interaction.selected_conversation()`在`handle`中返回所选的对话 ID：

```rust
use laravel::slack::{ConversationsSelect, Message};

Message::new("Incident #7 opened").actions([
    ConversationsSelect::new("Forward to channel...", ForwardIncident { incident_id: 7 }),
])
```

<a name="replying-to-the-user"></a>
### 回复用户

`Interaction`通过 Slack 包含的每个交互有效负载的响应 URL 进行响应，因此不需要机器人令牌。

要发送仅对单击按钮或菜单的用户可见的临时消息，请调用`reply`：

```rust
interaction.reply("Only admins can refund invoices.").await?;
```

如需替换包含按钮或菜单的原始消息，请调用`update`。 `reply`和`update`都接受纯文本、`slack::Markdown`或带块的完整`slack::Message`：

```rust
use laravel::slack::{Message, Section};

interaction
    .update(
        Message::new("Invoice #42 refunded")
            .section(Section::new("Invoice *#42* has been refunded.")),
    )
    .await?;
```

要完全删除原始消息，请调用`delete`：

```rust
interaction.delete().await?;
```

Slack 允许在每次交互后的 30 分钟内回复最多五条消息。超过该时限后，请改发普通通知。

<a name="testing"></a>
## 测试

在测试中，您可以验证 Slack 通知是否随预期内容一起发送，而无需发布到真实工作区。 [通知测试替身](notifications.md#testing)与其他通道一起记录 Slack 消息，`message::<Slack>()`返回构建的消息：

```rust
use laravel::model::create;
use laravel::notification::{self, Slack};
use laravel::testing::prelude::*;

#[laravel::test]
async fn deploying_notifies_the_team(app: Application) -> laravel::Result<()> {
    let team = create!(Team { name: "Forge", slack_channel_id: "C0123ABCDEF" }).await?;

    let notifications = notification::fake();

    app.post(format!("/teams/{}/deployments", team.id)).await.assert_ok();

    notifications.assert_sent_to_where::<Deployed>(&team, |sent| {
        sent.message::<Slack>().is_some_and(|message| message.text().contains("was deployed"))
    });

    Ok(())
}
```

超过[Slack 的限制](#slacks-limits)的消息无法通过测试，因为它会导致真正的发送失败。要检查 Slack 收到的 JSON，请模拟[HTTP客户端](http-client.md#testing)，然后将请求正文读取到`slack.com/api/chat.postMessage`。
