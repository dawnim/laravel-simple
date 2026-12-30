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
| `reverb` | 将事件发布到混响服务器。 |
| `log` | 将每个广播的事件名称、频道和负载写入日志而不是发布。新应用程序使用它进行本地开发。 |
| `discard` | 删除所有广播而不记录。当`BROADCAST_CONNECTION`未设定时选择。 |

只有 Reverb 服务器可以签署订阅，因此使用`log`或`discard`，Laravel 会拒绝使用`403`对私人或在线频道的所有订阅，即使您的回调允许。要在浏览器中尝试私人频道，请在本地运行 Reverb 并切换到`reverb`连接。

要将事件广播到计算机上的浏览器，您需要一个正在运行的混响服务器。 Laravel 通过`reverb:start`命令包含本地 Reverb 服务器。首先，将`BROADCAST_CONNECTION`切换到`reverb`，并在`.env`文件中选择凭据。本地混响服务器读取与`reverb`广播连接相同的`REVERB_APP_ID`、`REVERB_APP_KEY`和`REVERB_APP_SECRET`变量，因此这些值适用于本地开发，无需额外设置：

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

Laravel 通过你的[队列](queues.md)传递广播。为了使事件在本地到达浏览器，您的应用程序、[队列工作进程](queues.md#running-the-worker)和`laravel reverb:start`都需要运行。因为`laravel dev`启动了您的应用程序、队列工作程序和 Vite，所以在单独的终端中与`laravel dev`一起运行`laravel reverb:start`。您可以使用`BROADCAST_QUEUE_CONNECTION`和`BROADCAST_QUEUE`选择专用的队列连接或队列名称，默认为您的应用程序的默认队列连接和队列。如果广播需要在不等待工作人员的情况下到达浏览器，您可以[立即发布](#delivery-and-transactions)。

<a name="broadcasting-events"></a>
## 广播事件

任何[事件](events.md#defining-events)都可以通过给它一个返回其频道的`BroadcastOn`方法来广播。例如，您应用程序的`events`包中的这个`OrderShipped`事件在私人频道上广播其订单：

```go
package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type OrderShipped struct {
	OrderID        int64  `json:"order_id"`
	TrackingNumber string `json:"tracking_number"`
	InternalNote   string `json:"-"`
}

func (e OrderShipped) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("orders.%d", e.OrderID))}
}
```

像平常一样分派事件，例如从将订单标记为已发货的处理函数中分派：

```go
package orders

import (
	"go.laravel.com/event"
	"go.laravel.com/web"

	"app/events"
)

func Ship(r *web.Request) *web.Response {
	// Ship the order...

	err := event.Dispatch(r, events.OrderShipped{
		OrderID:        42,
		TrackingNumber: "TRACK-123",
		InternalNote:   "Packed by warehouse B",
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

这会将`OrderShipped`事件发布到`private-orders.42`通道，其有效负载中包含`order_id`和`tracking_number`。任何报名参加该事件的[监听器](events.md#defining-listeners)仍然照常进行。 Laravel 在运行监听器之前广播该事件，并且失败的广播不会阻止它们，因此 Reverb 中断不会让客户失去跟踪电子邮件的费用。 `event.Dispatch`仍然返回广播的错误，并与任何监听器的错误相结合。

<a name="channels"></a>
### 渠道

使用`broadcast.Public`、`broadcast.Private`、`broadcast.Presence`选择各通道的可见性。每个都采用不带`private-`或`presence-`前缀的频道名称。要在多个频道上广播，例如订单自己的频道、其客户的频道和公共运输板，请返回每个频道：

```go
type OrderShipped struct {
	OrderID int64 `json:"order_id"`
	UserID  int64 `json:"user_id"`
}

func (e OrderShipped) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("orders.%d", e.OrderID)),
		broadcast.Private(fmt.Sprintf("users.%d", e.UserID)),
		broadcast.Public("shipping"),
	}
}
```

使用私人频道进行特定于用户或特定于订单的更新，因为任何人都可以订阅公共频道。通道名称的各个部分用点分隔，如`orders.42`，因为名称只能包含字母、数字和`_ - = @ , . ;`。

<a name="the-payload"></a>
### 有效载荷

Laravel 根据事件的 JSON 编码构建广播有效负载，因此事件的`json`标签决定浏览器接收的内容。标签重命名字段，`json:"-"`省略它，并且从未发送未导出的字段：

```go
type OrderShipped struct {
	OrderID        int64  `json:"order_id"`
	TrackingNumber string `json:"trackingNumber"`
	Warehouse      string `json:"-"`
	internalNote   string
}
```

在本例中，`order_id`和`trackingNumber`被发送到浏览器，而`Warehouse`和`internalNote`被省略。

通道上的每个订阅者都会收到相同的有效负载，因此仅包含允许每个授权订阅者查看的数据。

<a name="custom-broadcasts"></a>
### 自定义广播

有时，事件的字段不是正确的有效负载，例如当您需要自定义有效负载形状或只想在某些条件下广播时。 Laravel 在事件上寻找一些可选方法：`BroadcastWith`返回负载，`BroadcastAs`返回事件名称，`BroadcastWhen`返回`false`跳过广播：

```go
package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type OrderUpdated struct {
	OrderID int64
	Status  string
	Notify  bool
}

func (e OrderUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("orders.%d", e.OrderID))}
}

func (e OrderUpdated) BroadcastWith() any {
	return map[string]any{"id": e.OrderID, "status": e.Status}
}

func (e OrderUpdated) BroadcastAs() string {
	return "order.updated"
}

func (e OrderUpdated) BroadcastWhen() bool {
	return e.Notify
}
```

`BroadcastWith`必须返回一个编码为JSON对象的值。当`BroadcastWhen`返回`false`，或者`BroadcastOn`没有返回频道时，Laravel 会跳过广播，同时仍然运行事件的监听器。默认情况下，事件以其类型名称进行广播，例如`OrderUpdated`。当 Echo 中的[监听事件](#listening-for-events)时，为任何包含点的自定义名称添加前导点，例如`'.order.updated'`。

要将更新的值推送到 Inertia 的实时属性，请为事件提供`BroadcastProps`方法，如[Inertia 指南](inertia.md#broadcast-new-values)中所述。 props 随负载一起传输，因此每个订阅者也会收到它们。

<a name="authorizing-subscriptions"></a>
## 授权订阅

在浏览器订阅私有或在线频道之前，Echo 会向您的应用程序发送授权请求，以验证当前用户是否可以监听。新应用程序在`routes/channels.go`中注册其通道，`bootstrap/app.go`作为`Routes.Channels`传递以服务Echo在`POST /broadcasting/auth`处的请求。每个通道将一个模式与接收请求的授权回调配对，因此回调可以像[处理函数](handlers.md)一样读取登录用户和通道的参数。

例如，假设您的应用程序有一个`Order`[模型](models.md)，每个用户有一个`TeamID`字段。以下频道定义允许用户订阅自己的订单及其团队的状态频道：

```go
package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("orders.{order}", order)
	channel.Presence("teams.{team}", team)
}

func order(r *web.Request, user *models.User) (bool, error) {
	order, err := model.FromRoute[models.Order](r)
	if err != nil {
		return false, err
	}

	return order.UserID == user.ID, nil
}

func team(r *web.Request, user *models.User) (*broadcast.Member, error) {
	if strconv.FormatInt(user.TeamID, 10) != r.PathValue("team") {
		return nil, nil
	}

	return &broadcast.Member{
		ID:   strconv.FormatInt(user.ID, 10),
		Info: map[string]any{"id": user.ID, "name": user.Name},
	}, nil
}
```

Laravel 会先用 `403` 拒绝未登录的访客，回调收到的 `user` 一定有值。私有频道回调返回 `true` 允许订阅，返回 `false` 拒绝。在线频道回调返回 `*broadcast.Member` 表示允许，返回 `nil` 表示拒绝。成员资料对频道内所有订阅者可见，请从已登录用户中选取可公开的字段，勿直接采用请求参数。

通道模式省略`private-`或`presence-`前缀，每个`{parameter}`匹配一个点分隔的段，回调用`r.PathValue`读取该段或用`model.FromRoute`绑定到模型。浏览器无法订阅任何尚未注册的私人或在线频道。

当回调返回 `401`、`403` 或 `404` 错误时，例如 `auth.Authorize` 拒绝授权或模型不存在，Laravel 统一返回 `403`。其他错误按处理函数的常规方式处理。浏览器只会收到拒绝结果，日志会记录频道名和具体原因。

新应用在 `routes/channels.go` 中提供了允许所有已登录用户订阅的 `example-channel`，请替换为自己的频道。如果通过签名令牌授权，或[扩展包](packages.md#routes)无法预知应用的用户类型，可用 `channel.PrivateRequest` 或 `channel.PresenceRequest`。这两个方法仅向回调传入 `*web.Request`，访客身份需由回调自行验证。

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

默认情况下，Echo 在事件名称前添加`App.Events`前缀，而 Laravel 的事件不使用此前缀。设置`namespace: false`会禁用该前缀，以便您可以通过事件广播的确切名称来监听事件，例如`'OrderShipped'`。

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
> 即使设置了`namespace: false`，Echo 仍会将事件名内部的点转换为反斜杠。对于包含点的事件名，请像`'.order.updated'`或`'.export.progress'`那样再加一个前导点，让 Echo 按原样使用事件名。

<a name="public-and-presence-channels"></a>
### 公共和存在渠道

`useEcho`默认订阅私人频道。订阅公共频道请使用`useEchoPublic`：

```js
import { useEchoPublic } from '@laravel/echo-react';

useEchoPublic('deploys', 'DeployFinished', (event) => {
    console.log(event.environment);
});
```

状态频道还跟踪当前订阅者。使用`useEchoPresence`订阅，然后将`here`、`joining`、`leaving`回调附加到频道。 `here`接收已在场的会员列表，而`joining`和`leaving`在用户到达或离开时接收单个会员。每个成员对象就是你的频道授权回调返回的`Info`：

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

通常，触发操作的浏览器已经反映了更改，并且不需要接收广播。要排除当前用户的浏览器选项卡，请使用`broadcast.ToOthers`返回的上下文调度事件：

```go
import (
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

err := event.Dispatch(broadcast.ToOthers(r), events.OrderShipped{
	OrderID:        42,
	TrackingNumber: "TRACK-123",
	InternalNote:   "Packed by warehouse B",
})
```

`ToOthers`从请求的`X-Socket-ID`标头中读取套接字ID，并仅排除该浏览器选项卡，而使用户的其他打开的选项卡保持订阅状态。如果请求中没有携带socket ID，`ToOthers`不排除任何人。

要在每个 Inertia 请求上发送套接字 ID，请告诉 Inertia 从`resources/js/app.tsx`中的 Echo 读取它：

```js
import { socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

socketId.resolveUsing(() => echo().socketId());
```

当用`fetch`发出请求时，从Echo的`useSocketId`钩子中读取socket ID，并将其传递到`X-Socket-ID`标头中。在请求之外，例如在队列任务内，您可以直接使用`broadcast.ExceptSocket(ctx, "123.456")`排除特定套接字。

事件还可以通过定义这些可选方法来选择其广播的传播方式：

| 方法 | 效果 |
| --- | --- |
| `BroadcastVia() string` | 通过`cfg.Broadcasting.Connections`中的命名连接发布。 |
| `BroadcastQueue() (connection, queue string)` | 通过给定的队列连接或队列传送广播。空字符串保留默认值。 |

例如，此事件将其广播保留在自己的队列中，因此繁忙的提要不会阻碍应用程序的其他任务：

```go
func (OrderShipped) BroadcastQueue() (connection, queue string) {
	return "", "broadcasts"
}
```

<a name="one-off-broadcasts"></a>
## 一次性广播

有些消息不保证专用的事件类型，例如长期运行的导出的进度更新。您可以将频道、事件名称和负载传递给`broadcast.Send`，直接发布到频道。例如，导出报表的[任务](queues.md)可以使用其`ExportID`广播其进度：

```go
package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/broadcast"
)

type ExportReport struct {
	ExportID int64
}

func (j ExportReport) Handle(ctx context.Context) error {
	// Export the first rows...

	return broadcast.Send(
		ctx,
		broadcast.Private(fmt.Sprintf("exports.%d", j.ExportID)),
		"export.progress",
		map[string]any{"percent": 75},
	)
}
```

有效负载必须编码为 JSON 对象。 `Send`像广播事件一样通过队列传递，而`SendNow`立即发布。当您将`ToOthers`或`ExceptSocket`返回的上下文传递给它们时，两者都会省略浏览器。要选择连接或队列，请从`broadcast.Via`、`broadcast.OnConnection`或`broadcast.OnQueue`开始，如`broadcast.OnQueue("exports").Send(...)`所示。由于上面的事件名称包含点，因此在 Echo 中以点开头进行监听：`'.export.progress'`。

一次性广播不会调度应用程序事件，因此不会运行监听器。

<a name="delivery-and-transactions"></a>
## 队列和事务

调度广播事件会准备其通道和负载，然后将任务推送到队列中以发布它们。如果混响暂时无法访问，任务会自动重试。如果 Reverb 拒绝广播，例如无效的`REVERB_APP_SECRET`，则任务会立即失败，并显示 Reverb 错误消息。在[数据库事务](database.md#transactions)内，广播会等待，直到最外层事务提交，并且回滚会丢弃它，因此浏览器永远不会收到回滚数据的更新：

```go
err := db.Transaction(r, func(ctx context.Context) error {
	_, err := db.Table("orders").
		WhereEq("id", 42).
		Update(ctx, db.Values{"status": "shipped"})
	if err != nil {
		return err
	}

	return event.Dispatch(ctx, events.OrderShipped{OrderID: 42})
})
```

要在不使用队列的情况下发布，请为事件提供返回`true`的`BroadcastNow`方法。然后调度立即发布并直接返回任何混响错误。在事务内部，广播仍然等待提交。如果失败，则数据保持提交状态，并且`db.Transaction`将错误报告为`*db.AfterCommitError`而不是返回它：

```go
func (OrderShipped) BroadcastNow() bool {
	return true
}
```

大多数应用程序应将广播保留在队列中，以便混响中断不会导致传入请求失败。仅当更新必须到达浏览器而不等待队列工作人员时才到达`BroadcastNow`。

<a name="testing"></a>
## 测试

使用测试的客户端调用`broadcasttest.New`将广播记录在内存中，而不是排队或发布它们。该事件的监听器仍然正常运行：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"

	"app/events"
	"app/tests"
)

func TestShippingAnOrderBroadcastsIt(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)

	client.Post("/orders/42/ship", nil).AssertNoContent()

	broadcasts.AssertBroadcasted(func(_ events.OrderShipped, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == broadcast.Private("orders.42") &&
			b.Payload()["tracking_number"] == "TRACK-123" &&
			b.Payload()["InternalNote"] == nil
	})
}
```

该函数接收事件及其`Broadcast`，其中保存订阅者将收到的通道和有效负载。 `Payload`将有效负载解码为`map[string]any`（其中 JSON 数字解码为`float64`），或调用`b.JSON[T]()`将其解码为类型化结构。广播假还提供`AssertBroadcastedTimes`、`AssertNotBroadcasted`和`AssertNothingBroadcasted`，并且可以仅使用事件类型来调用`AssertBroadcasted`，如`broadcasts.AssertBroadcasted[events.OrderShipped]()`。要检查一次性广播，请按事件名称查找：

```go
progress := broadcasts.Named("export.progress")
if len(progress) != 1 || progress[0].Payload()["percent"] != 75.0 {
	t.Errorf("the export's progress was broadcast as %v", progress)
}
```

[事件测试替身](events.md#testing-events)记录事件而不广播它，因此在测试广播时单独使用`broadcasttest.New`。如果测试也模拟了[队列](queues.md#testing)，也请安装广播模拟，因为否则队列模拟将保留每个广播的任务而不运行它。
