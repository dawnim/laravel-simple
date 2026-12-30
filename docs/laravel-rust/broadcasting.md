# 事件广播

- [简介](#introduction)
- [配置](#configuration)
- [广播事件](#broadcasting-events)
    - [渠道](#channels)
    - [有效载荷](#the-payload)
    - [自定义广播](#custom-broadcasts)
- [授权订阅](#authorizing-subscriptions)
- [接收广播](#receiving-broadcasts)
    - [安装 Laravel Echo](#installing-echo)
    - [监听事件](#listening-for-events)
    - [公共和存在渠道](#public-and-presence-channels)
    - [客户端事件](#client-events)
    - [连接状态](#connection-status)
- [调度选项](#dispatch-options)
- [一次性广播](#one-off-broadcasts)
- [队列和事务](#delivery-and-transactions)
- [测试](#testing)

<a name="introduction"></a>
## 简介

WebSocket 可以让界面随服务端的变化实时更新。例如，在订单发货、部署完成或队友加入房间时，应用可通过 WebSocket 连接将[事件](events.md)广播给浏览器，页面无须轮询服务器。

想象一下，当仓库包装货物时，客户保持订单页面打开。当订单发货时，您的应用程序会调度`OrderShipped`事件，并且其监听器通过电子邮件发送跟踪号码。通过广播，同一事件也会到达客户的浏览器，因此页面会显示跟踪号码而无需刷新。

Laravel 将广播事件发布到[混响](https://reverb.laravel.com)服务器，该服务器维护用户的 WebSocket 连接。每个事件都会发布到一个或多个命名频道，每个页面使用 Laravel Echo 或 Inertia 的[实时属性](inertia.md#live-props)订阅它需要的频道。任何人都可以订阅公共频道。您的应用程序授权订阅私人频道和在线频道，其中在线频道还通知订阅者当前还订阅了哪些人。

<a name="configuration"></a>
## 配置

`BROADCAST_CONNECTION`环境变量控制Laravel如何发布广播：

| 连接方式 | 行为 |
| --- | --- |
| `reverb` | 将事件发布到Reverb服务器。 |
| `log` | 将每个广播的事件名称、频道和负载写入日志而不是发布。新应用程序使用它进行本地开发。 |
| `discard` | 删除所有广播而不记录。 `BROADCAST_CONNECTION`未设置或为空时选择。 |

要将事件广播到计算机上的浏览器，您需要一个正在运行的Reverb服务器。对于本地开发，Laravel 在`reverb`后面包含了一个功能。将`reverb`添加到您的应用程序已为`Cargo.toml`中的`laravel-rust`启用的功能中：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["database-postgres", "redis", "sqs", "reverb"] }
```

接下来，将`BROADCAST_CONNECTION`切换为`reverb`，并在`.env`文件中选择凭据。本地Reverb服务器读取与`reverb`广播连接相同的`REVERB_APP_ID`、`REVERB_APP_KEY`和`REVERB_APP_SECRET`变量，因此这些值适用于本地开发，无需额外设置：

```ini
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=my-app
REVERB_APP_KEY=my-key
REVERB_APP_SECRET=my-secret
REVERB_HOST=localhost
REVERB_PORT=8080
REVERB_SCHEME=http
```

在服务器上保留`REVERB_APP_SECRET`。浏览器只需要应用程序密钥。

使用`reverb:start`命令启动本地Reverb服务器：

```shell
laravel reverb:start
```

要了解更多有关配置和运行本地服务器的信息，请查看[WebSocket 指南](websockets.md)。在生产中，使用 Laravel Cloud 的托管[混响服务器](https://laravel.com/cloud/docs/resources/websockets)而不是运行`reverb:start`。

Laravel 通过你的[队列](queues.md)传递广播。为了使事件在本地到达浏览器，您的应用程序、[队列工作进程](queues.md#running-the-worker)和`laravel reverb:start`都需要运行。因为`laravel dev`启动了您的应用程序、队列工作进程和 Vite，所以在单独的终端中与`laravel dev`一起运行`laravel reverb:start`。您可以使用`BROADCAST_QUEUE_CONNECTION`和`BROADCAST_QUEUE`选择专用的队列连接或队列名称，默认为您的应用程序的默认队列连接和队列。如果广播需要在不等待工作进程的情况下到达浏览器，您可以[立即发布](#delivery-and-transactions)。

<a name="broadcasting-events"></a>
## 广播事件

任何[事件](events.md#defining-events)都可以通过在`#[event(broadcast(..))]`属性中列出其频道来进行广播。例如，这个`OrderShipped`事件在私人频道上广播其顺序：

```rust
use laravel::event::Event;

#[derive(Event)]
#[event(broadcast(private = "orders.{order_id}"))]
pub struct OrderShipped {
    pub order_id: i64,
    pub tracking_number: String,
    pub(crate) internal_note: String,
}
```

像平常一样分派事件，例如从将订单标记为已发货的处理函数中分派：

```rust
use crate::events::OrderShipped;

OrderShipped {
    order_id: 42,
    tracking_number: "TRACK-123".into(),
    internal_note: "Packed by warehouse B".into(),
}
.dispatch()
.await?;
```

这会将`OrderShipped`事件发布到`private-orders.42`通道，其有效负载中包含`order_id`和`tracking_number`。任何报名参加该事件的[听众](events.md#defining-listeners)仍然照常进行。

<a name="channels"></a>
### 渠道

使用`public`、`private`、`presence`选择每个频道的可见性，重复操作即可在多个频道上播放。每个`{field}`占位符都会替换为事件中该字段的值，包括私有字段。将[模型](models.md)字段格式化为其路由键，以便您的[渠道授权回调](#authorizing-subscriptions)可以再次绑定模型：

```rust
use laravel::event::Event;

use crate::models::Order;

#[derive(Event)]
#[event(broadcast(
    name = "order.shipped",
    private = "orders.{order}",
    private = "users.{user_id}",
    public = "shipping",
))]
pub struct OrderShipped {
    pub order: Order,
    pub user_id: i64,
}
```

使用私人频道进行特定于用户或特定于订单的更新，因为任何人都可以订阅公共频道。

默认情况下，事件以其结构体名称进行广播，例如`OrderShipped`。您可以使用`name`选项覆盖此设置。当 Echo 中的[监听事件](#listening-for-events)时，为任何包含点的自定义名称添加前导点，例如`'.order.shipped'`。

<a name="the-payload"></a>
### 有效载荷

Laravel 从事件的`pub`字段构建广播有效负载，并省略私有字段和`pub(crate)`字段。有效负载中包含的每个`pub`字段必须实现`Serialize`。您还可以使用属性重命名或排除单个`pub`字段：

```rust
use laravel::event::Event;

#[derive(Event)]
#[event(broadcast(private = "orders.{order_id}"))]
pub struct OrderShipped {
    pub order_id: i64,
    #[event(rename = "trackingNumber")]
    pub tracking_number: String,
    #[event(skip)]
    pub warehouse: String,
    pub(crate) internal_note: String,
}
```

在本例中，`order_id`和`trackingNumber`被发送到浏览器，而`warehouse`和`internal_note`被省略。

通道上的每个订阅者都会收到相同的有效负载，因此仅包含允许每个授权订阅者查看的数据。

<a name="custom-broadcasts"></a>
### 自定义广播

当属性不够灵活时，例如需要自定义负载形状或只想在特定条件下广播时，请用`#[event(broadcast)]`标记事件并实现`Broadcast`trait。实现`broadcast_on`返回频道，并可选择实现`broadcast_with`作为有效负载，`broadcast_as`作为事件名称，以及`broadcast_when`有条件地跳过广播：

```rust
use laravel::broadcast::{Broadcast, Channel};
use laravel::event::Event;
use serde_json::{Value, json};

#[derive(Event)]
#[event(broadcast)]
pub struct OrderUpdated {
    pub order_id: i64,
    pub status: String,
    notify: bool,
}

impl Broadcast for OrderUpdated {
    fn broadcast_on(&self) -> laravel::Result<Vec<Channel>> {
        Ok(vec![Channel::private(format!("orders.{}", self.order_id))?])
    }

    fn broadcast_with(&self) -> laravel::Result<Value> {
        Ok(json!({ "id": self.order_id, "status": self.status }))
    }

    fn broadcast_when(&self) -> bool {
        self.notify
    }
}
```

`broadcast_with`必须返回一个JSON对象。当`broadcast_when`返回`false`时，Laravel 会跳过广播，同时仍然运行事件的监听器。要将更新的值推送到Inertia的实时属性，请按照[Inertia 指南](inertia.md#broadcast-new-values)中的内容实现`broadcast_props`。

<a name="authorizing-subscriptions"></a>
## 授权订阅

在浏览器订阅私有或在线频道之前，Echo 会向您的应用程序发送授权请求，以验证当前用户是否可以监听。新应用程序在`src/routes/channels.rs`中注册其通道，`src/app.rs`传递到`routing.channels`以服务 Echo 在`POST /broadcasting/auth`处的请求。每个通道将一个模式与一个授权回调配对，该回调接受与[处理函数](handlers.md)相同的参数，例如`Authenticated<User>`、`Auth<User>`、`Inject<T>`、`Params`和模型。

例如，假设您的应用程序有一个`Order`[模型](models.md)，每个用户有一个`team_id`列。以下频道定义允许登录用户订阅自己的订单及其团队的状态频道：

```rust
use laravel::broadcast::{Channels, Member};
use laravel::prelude::*;
use serde_json::json;

use crate::models::{Order, User};

pub fn routes(channel: &mut Channels) {
    channel.private("orders.{order}", order);
    channel.presence("teams.{team}", team);
}

async fn order(order: Order, user: Authenticated<User>) -> bool {
    order.user_id == user.id
}

async fn team(Params(team): Params<i64>, user: Authenticated<User>) -> laravel::Result<Option<Member>> {
    if user.team_id != team {
        return Ok(None);
    }

    Ok(Some(Member::new(
        user.id.to_string(),
        json!({ "id": user.id, "name": user.name }),
    )?))
}
```

提取`Authenticated<User>`会自动拒绝带有`403`响应的访客，而无需调用您的回调或重定向到登录页面。如果通道需要检查可选的身份验证状态，请提取`Auth<User>`。

私密频道回调返回`true`授权订阅，返回`false`拒绝订阅。在线状态频道回调返回`Some(Member)`，其中成员数据对频道上的其他订阅者可见，或者返回`None`以拒绝订阅。仅包含频道上每个订阅者都可以看到的成员字段。

通道模式省略了`private-`或`presence-`前缀，每个`{parameter}`匹配一个点分隔的段。浏览器无法订阅任何尚未注册的私人或在线频道。

回调像处理函数一样绑定模型，按名称匹配每个[路由参数](models.md#route-model-binding)，因此`order: Order`读取`{order}`。与嵌套路由一样，`teams.{team}.orders.{order}`将订单范围限定为该团队。如果不存在匹配的行或者参数解析失败，Laravel 将使用`403`响应拒绝订阅，而不调用回调：

```rust
use laravel::broadcast::Channels;
use laravel::prelude::*;

use crate::models::{Order, Team, User};

pub fn routes(channel: &mut Channels) {
    channel.private("teams.{team}.orders.{order}", team_order);
}

async fn team_order(team: Team, order: Order, user: Authenticated<User>) -> bool {
    user.team_id == team.id && order.user_id == user.id
}
```

新应用包含`src/routes/channels.rs`中的样本`example-channel`，返回`true`；将其替换为您自己的频道。

> [!WARNING]
> 注册通道本身不需要身份验证。不检查用户而返回`true`的回调也允许访客订阅。

<a name="receiving-broadcasts"></a>
## 接收广播

在浏览器中，[Laravel Echo](https://github.com/laravel/echo)订阅频道并监听事件。 Echo 提供了与 Laravel 的 React 前端完美集成的 React hooks。

如果页面只需要在事件到来时重新加载或更新其 Inertia 属性，请使用[实时属性](inertia.md#live-props)而不是手动编写 Echo 监听器。

<a name="installing-echo"></a>
### 安装 Laravel Echo

Reverb 使用 Pusher 协议，因此请在`laravel-echo`和`pusher-js`旁边安装 Echo 的 React 包：

```shell
npm install @laravel/echo-react laravel-echo pusher-js
```

Echo从Vite的环境变量中读取Reverb服务器的地址。您的应用程序的`.env`文件将这些值公开给 Vite，以便浏览器可以连接（仅共享应用程序密钥，而不共享秘密）：

```ini
VITE_REVERB_APP_KEY="${REVERB_APP_KEY}"
VITE_REVERB_HOST="${REVERB_HOST}"
VITE_REVERB_PORT="${REVERB_PORT}"
VITE_REVERB_SCHEME="${REVERB_SCHEME}"
```

接下来在`resources/js/app.tsx`顶部配置一次Echo：

```js
import { configureEcho } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});
```

默认情况下，Echo 在事件名称前添加`App.Events`前缀，Laravel Rust的事件不使用该前缀。设置`namespace: false`会禁用该前缀，以便您可以通过事件广播的确切名称来监听事件，例如`'OrderShipped'`。

最后，用`npm run build`重建你的资源，或者在本地开发期间运行`laravel dev`。

<a name="listening-for-events"></a>
### 监听事件

使用通道名称、事件名称和回调在组件中调用`useEcho`。 Echo 自动授权私有频道订阅，并在组件卸载时离开频道：

```js
import { useEcho } from '@laravel/echo-react';

export function OrderStatus({ order }) {
    useEcho(`orders.${order.id}`, 'OrderShipped', (event) => {
        console.log(event.tracking_number);
    });

    // ...
}
```

回调接收事件的有效负载。要监听同一通道上的多个事件，请传递事件名称数组：

```js
useEcho(`orders.${order.id}`, ['OrderShipped', 'OrderCancelled'], (event) => {
    console.log(event.order_id);
});
```

在 TypeScript 中，传递类型参数来键入事件负载：

```ts
type OrderShippedPayload = {
    order_id: number;
    tracking_number: string;
};

useEcho<OrderShippedPayload>(`orders.${order.id}`, 'OrderShipped', (event) => {
    console.log(event.tracking_number);
});
```

`useEcho`还返回助手以暂停监听、恢复监听或提前离开频道：

```js
const { stopListening, listen, leaveChannel } = useEcho(
    `orders.${order.id}`,
    'OrderShipped',
    (event) => {
        console.log(event.tracking_number);
    },
);

// Stop listening without leaving the channel...
stopListening();

// Start listening again...
listen();

// Leave the channel...
leaveChannel();
```

> [!WARNING]
> 即使使用`namespace: false`，Echo 也会将事件名称中的点转换为反斜杠。在任何包含点的事件名称前面加上前导点，例如`'.order.shipped'`或`'.export.progress'`，以便 Echo 使用书面名称。

<a name="public-and-presence-channels"></a>
### 公共和存在渠道

`useEcho`默认订阅私人频道。订阅公共频道请使用`useEchoPublic`：

```js
import { useEchoPublic } from '@laravel/echo-react';

useEchoPublic('deploys', 'DeployFinished', (event) => {
    console.log(event.environment);
});
```

状态频道还跟踪当前订阅者。使用`useEchoPresence`订阅，然后将`here`、`joining`、`leaving`回调附加到频道。 `here`接收已在场的会员列表，而`joining`和`leaving`在用户到达或离开时接收单个会员。每个成员对象与您的频道授权回调返回的`Member`负载相匹配：

```js
import { useEffect, useState } from 'react';
import { useEchoPresence } from '@laravel/echo-react';

export function TeamMembers({ team }) {
    const [members, setMembers] = useState([]);
    const { channel } = useEchoPresence(`teams.${team.id}`);

    useEffect(() => {
        channel()
            ?.here((members) => setMembers(members))
            .joining((member) => setMembers((members) => [...members, member]))
            .leaving((member) =>
                setMembers((members) =>
                    members.filter((other) => other.id !== member.id),
                ),
            );
    }, [channel]);

    return members.map((member) => <span key={member.id}>{member.name}</span>);
}
```

<a name="client-events"></a>
### 客户端事件

有时浏览器需要直接通知其他浏览器而不访问您的应用程序服务器，例如显示“正在输入”指示器。用`whisper`通过 Reverb 发送客户端事件，用`listenForWhisper`接收客户端事件。客户事件在私人和在线渠道上进行：

```js
import { useEffect } from 'react';
import { useEchoPresence } from '@laravel/echo-react';

export function MessageBox({ team, user }) {
    const { channel } = useEchoPresence(`teams.${team.id}`);

    useEffect(() => {
        channel()?.listenForWhisper('typing', (event) => {
            console.log(`${event.name} is typing...`);
        });
    }, [channel]);

    const typing = () => channel()?.whisper('typing', { name: user.name });

    return <textarea onChange={typing} />;
}
```

<a name="connection-status"></a>
### 连接状态

要显示浏览器是否连接到Reverb，请调用`useConnectionStatus`。它返回`connected`、`connecting`、`reconnecting`、`disconnected`或`failed`：

```js
import { useConnectionStatus } from '@laravel/echo-react';

export function ConnectionIndicator() {
    const status = useConnectionStatus();

    return <div>Connection: {status}</div>;
}
```

<a name="dispatch-options"></a>
## 调度选项

通常，触发操作的浏览器已经反映了更改，并且不需要接收广播。要排除当前用户的浏览器选项卡，请使用`broadcast::event`调度事件并调用`to_others`：

```rust
use laravel::broadcast;

use crate::events::OrderShipped;

broadcast::event(OrderShipped {
    order_id: 42,
    tracking_number: "TRACK-123".into(),
    internal_note: "Packed by warehouse B".into(),
})
.to_others()
.await?;
```

`to_others`从请求的`X-Socket-ID`标头中读取套接字ID，并仅排除该浏览器选项卡，而使用户的其他打开的选项卡保持订阅状态。如果请求不包含套接字 ID，则`to_others`向所有人广播。

要在每个Inertia请求（包括没有[现场属性](inertia.md#live-props)的页面）上自动发送`X-Socket-ID`标头，请在`resources/js/app.tsx`中的`configureEcho`旁边注册一个套接字ID解析器：

```js
import { socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

socketId.resolveUsing(() => echo().socketId());
```

当用`fetch`发出请求时，从Echo的`useSocketId`钩子中读取socket ID，并将其传递到`X-Socket-ID`标头中。在请求之外，例如在队列任务内，您可以直接使用`except_socket("123.456")`排除特定套接字。

`broadcast::event`像`dispatch`一样调度事件并运行其监听器，并具有以下附加选项：

| 方法 | 效果 |
| --- | --- |
| `to_others()` | 排除发送当前请求的浏览器选项卡。 |
| `except_socket(id)` | 排除给定的套接字 ID。 |
| `via(name)` | 通过指定的广播连接发布。 |
| `on_connection(name)`, `on_queue(name)` | 通过给定的队列连接或队列传送广播。 |

<a name="one-off-broadcasts"></a>
## 一次性广播

有些消息不保证专用的事件结构，例如长期运行的导出的进度更新。您可以通过传递事件名称和负载直接发布到通道。例如，导出报告的任务可以使用其`export_id`广播其进度：

```rust
use laravel::broadcast;
use serde_json::json;

broadcast::private(format!("exports.{export_id}"))
    .send("export.progress", json!({ "percent": 75 }))
    .await?;
```

`broadcast::public`、`broadcast::private`、`broadcast::presence`取通道名称，不带前缀。 `send`像广播事件一样通过队列传递，而`send_now`立即发布。两者都支持所有[调度选项](#dispatch-options)。由于上面的事件名称包含点，因此在 Echo 中以点开头进行监听：`'.export.progress'`。

一次性广播不会调度应用程序事件，因此不会运行监听器。

<a name="delivery-and-transactions"></a>
## 队列和事务

调度广播事件会准备其通道和负载，然后将任务推送到队列中以发布它们。如果暂时无法访问Reverb，任务会自动重试。如果Reverb拒绝广播，例如无效的`REVERB_APP_SECRET`，任务将立即失败，并显示Reverb的错误消息。在[数据库事务](events.md#database-transactions)内，广播会等待事务提交，回滚会将其丢弃，因此浏览器永远不会收到回滚数据的更新。

要不使用队列发布，请在`broadcast`属性中添加`immediately`。然后调度立即发布并直接返回任何Reverb错误。在事务内部，广播仍然等待提交，并且`db::transaction`将任何发布失败返回为`AfterCommitError`：

```rust
use laravel::event::Event;

#[derive(Event)]
#[event(broadcast(public = "orders", immediately))]
pub struct OrderShipped {
    pub order_id: i64,
}
```

大多数应用程序应将广播保留在队列中，以便Reverb中断不会导致传入请求失败。仅当更新必须到达浏览器而不等待队列工作进程时才到达`immediately`。

<a name="testing"></a>
## 测试

在测试中调用`broadcast::fake()`将广播记录在内存中而不是发布它们。该事件的监听器仍然正常运行：

```rust
use laravel::broadcast;
use laravel::testing::prelude::*;

use crate::events::OrderShipped;

#[laravel::test]
async fn shipping_an_order_broadcasts_it(_app: Application) -> laravel::Result<()> {
    let broadcasts = broadcast::fake();

    OrderShipped {
        order_id: 42,
        tracking_number: "TRACK-123".into(),
        internal_note: "Packed by warehouse B".into(),
    }
    .dispatch()
    .await?;

    broadcasts.assert_broadcasted_where::<OrderShipped>(|event| {
        event.channels == ["private-orders.42"]
            && event.payload["tracking_number"] == "TRACK-123"
            && event.payload.get("internal_note").is_none()
    });

    Ok(())
}
```

广播测试替身还提供`assert_broadcasted`、`assert_broadcasted_times`、`assert_not_broadcasted`、`assert_nothing_broadcasted`。要检查一次性广播，请按事件名称查找：

```rust
use serde_json::json;

let records = broadcasts.broadcast_named("export.progress");

assert_eq!(records[0].channels, ["private-exports.42"]);
assert_eq!(records[0].payload, json!({ "percent": 75 }));
```

[事件测试替身](events.md#testing-events)记录事件而不广播它，因此在测试广播时单独使用`broadcast::fake()`。
