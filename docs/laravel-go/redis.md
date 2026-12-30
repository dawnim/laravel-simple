# Redis

- [简介](#introduction)
- [配置](#configuration)
    - [集群](#clusters)
- [运行命令](#running-commands)
    - [选择连接](#choosing-a-connection)
    - [其他命令和返回类型](#other-commands-and-return-types)
- [管道与事务](#pipelines-and-transactions)
    - [Lua脚本](#lua-scripts)
- [发布/订阅](#pubsub)
- [阻塞命令](#blocking-commands)
- [连接中断](#lost-connections)
- [在运行时添加连接](#adding-connections-at-runtime)

<a name="introduction"></a>
## 简介

[Redis](https://redis.io)是开源的内存键值数据库，支持字符串、哈希、列表、集合和有序集合，适合在多台应用服务器之间共享计数器、排行榜和分布式锁。Laravel 支持按名称配置 Redis 连接，用法类似[数据库连接](database.md)，每个连接都提供一个[go-redis](https://redis.uptrace.dev)客户端。

客户端运行每个 Redis 命令、管道、脚本和订阅。相同的连接还让[缓存](cache.md#the-redis-store)、[会话](session.md#redis-sessions)和[队列](queues.md#redis)将其数据存储在Redis中。

<a name="configuration"></a>
## 配置

您的应用程序的 Redis 设置位于`cfg.Redis.Connections`中，它也可以与 Valkey 一起使用，包括[Laravel Cloud](https://laravel.com/cloud)上的托管 Laravel Valkey。新应用程序有两个连接：`default`（大多数代码使用）和`cache`（缓存存储使用）。两者读取相同的环境变量，并为本地 Redis 服务器预先配置默认值：

| 连接方式 | URL | 默认数据库 |
| --- | --- | --- |
| `default` | `REDIS_URL`或`redis://127.0.0.1:6379` | `REDIS_DB`, 或 0 |
| `cache` | `REDIS_URL`或`redis://127.0.0.1:6379` | `REDIS_CACHE_DB`、或1 |

缓存使用独立的数据库，清除缓存不会删除应用数据。如果在 URL 中指定数据库（例如`redis://redis.internal:6379/2`中的`2`），它将同时应用于两个连接。只有希望两者共用数据库时，才应在 URL 中指定它。

URL 还包含方案、主机和任何凭据。 `redis://`通过 TCP 连接，`rediss://`通过 TLS 连接，`unix:///run/redis.sock`通过 Unix 套接字连接：

```ini
REDIS_URL=rediss://app:secret@redis.internal:6380
```

对URL中的`@`、`:`、`/`、`#`等表示含义的字符进行百分号编码，这样密码`p@ss`就变成了`p%40ss`。

当您需要除`default`和`cache`之外的额外Redis连接时，请将其添加到`bootstrap/app.go`中您的选项[`Configure`功能](configuration.md#changing-laravels-configuration)中的`cfg.Redis.Connections`中。这个在数据库2上添加了`reports`连接：

```go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Redis.Connections["reports"] = config.RedisConnection{
		URL: env.String("REDIS_REPORTS_URL", "redis://reports.internal:6379"),
		DB:  2,
	}
}
```

默认情况下，连接使用 5 秒的连接超时和 5 秒的响应超时。您可以在 URL 的查询中覆盖任一选项，例如`?read_timeout=10s`，它也接受客户端的其他选项，例如`pool_size=20`。

> [!WARNING]
> 队列键（如`queues:{default}`）以及自行存储的键都没有应用前缀。如果生产环境和预发布环境共用一台 Redis 服务器，请分别设置`REDIS_DB`和`REDIS_CACHE_DB`，让各环境使用独立的数据库，否则一个环境的工作进程可能执行另一个环境的任务。

<a name="clusters"></a>
### 集群

如果您的应用程序使用[Redis集群](https://redis.io/docs/latest/operate/oss_and_stack/management/scaling/)，请在连接的`Cluster`字段中列出一个或多个种子节点，以代替其`URL`，客户端将自动发现拓扑的其余部分：

```go
cfg.Redis.Connections["sessions"] = config.RedisConnection{
	Cluster: []string{"redis://10.0.0.1:6379", "redis://10.0.0.2:6379"},
}
```

第一个节点的凭据和查询适用于每个节点。 Redis Cluster仅支持数据库0，因此设置`DB`的集群连接失败。多键命令和事务要求所有涉及的键都位于同一个哈希槽中，因此用哈希标签（例如`{user:42}:name`和`{user:42}:email`）将相关键分组。

<a name="running-commands"></a>
## 运行命令

使用上下文调用`redis.From`来获取默认连接的客户端，该客户端对每个 Redis 命令都有一个方法。在处理函数中，将请求作为上下文传递。每个方法也获取上下文，并返回一个命令，其`Result`方法等待回复。例如，此处理函数会增加帖子的查看计数器并返回更新后的计数：

```go
package posts

import (
	"fmt"

	"go.laravel.com/redis"
	"go.laravel.com/web"
)

func View(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}

	views, err := redis.From(r).Incr(r, fmt.Sprintf("post:%d:views", id)).Result()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(views)
}
```

在请求之外，例如在[控制台命令](console.md)或[任务](queues.md)中，请传递您的`Run`或`Handle`方法接收的`ctx`。

每个命令的回复都有一个 Go 类型，例如`Get`对应`string`，`LRange`对应`[]string`，`Incr`对应`int64`，`HGetAll`对应`map[string]string`。查找丢失的列表或哈希会返回一个空集合，但在丢失的键上查找`Get`会返回错误`redis.Nil`，因此当需要丢失键时请检查它：

```go
name, err := redis.From(r).Get(r, "user:42:name").Result()
if errors.Is(err, redis.Nil) {
	name = "Guest"
} else if err != nil {
	return web.Fail(err)
}
```

要自动使密钥过期，请将生命周期传递给`Set`，如`Set(r, "report:42", data, 10*time.Minute)`，或调用`Expire`。将`0`传递至`Set`以保留该密钥，直到删除为止。

由于 Redis 值存储为字符串，因此在存储结构化值时请自行编码。例如，这些处理函数以 JSON 形式存储和检索用户的首选项：

```go
package preferences

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"go.laravel.com/redis"
	"go.laravel.com/web"
)

type Preferences struct {
	Theme string `json:"theme"`
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	preferences, err := r.Bind[Preferences]()
	if err != nil {
		return web.Fail(err)
	}

	data, err := json.Marshal(preferences)
	if err != nil {
		return web.Fail(err)
	}

	key := fmt.Sprintf("user:%d:preferences", id)
	if err := redis.From(r).Set(r, key, data, 0).Err(); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	data, err := redis.From(r).Get(r, fmt.Sprintf("user:%d:preferences", id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return web.JSON(Preferences{Theme: "light"})
	} else if err != nil {
		return web.Fail(err)
	}

	var preferences Preferences
	if err := json.Unmarshal(data, &preferences); err != nil {
		return web.Fail(err)
	}

	return web.JSON(preferences)
}
```

如果您不想自己编码值，请将它们保留在[缓存](cache.md)中，它会为您编码。

<a name="choosing-a-connection"></a>
### 选择连接

调用`redis.From`访问默认连接，或者调用`redis.Connection`并输入名称来访问另一个配置的连接：

```go
reports := redis.Connection(r, "reports")

if err := reports.HSet(r, "report:42", "status", "done").Err(); err != nil {
	return web.Fail(err)
}
if err := reports.Expire(r, "report:42", time.Hour).Err(); err != nil {
	return web.Fail(err)
}
```

每个具有相同名称的调用都会返回相同的客户端，这会保留所有请求共享的连接池，因此在需要的地方查找客户端，而不是将它们存储在结构中，并且不要关闭它们。 `redis.Connection`对`cfg.Redis.Connections`没有的名字感到panic。 Laravel 会等到您的第一个命令连接到 Redis，因此在命令实际运行之前您不会看到连接错误。

<a name="other-commands-and-return-types"></a>
### 其他命令和返回类型

要将回复解码为不同类型，例如原始字节或数字，请调用`Bytes`、`Int`或`Bool`等方法代替`Result`：

```go
avatar, err := redis.From(r).Get(r, "avatar:42").Bytes()
```

对于客户端没有方法的命令，将命令及其参数传递给`Do`，然后用`Text`，`Int64`，`Slice`或其其他方法读取回复：

```go
info, err := redis.From(r).Do(r, "CLIENT", "INFO").Text()
```

<a name="pipelines-and-transactions"></a>
## 管道与事务

当您需要一次向 Redis 发送多个命令时，请使用`Pipelined`将它们批处理为一次往返，而不是单独等待每个命令。 Redis 按顺序执行管道命令，尽管来自其他客户端的命令可能会在它们之间交错。

管道的函数接收从 Laravel 的`redis`包重新导出的`redis.Pipeliner`，因此您不需要额外的导入。例如，此控制台命令的`Run`方法重置一千个帖子的查看计数器：

```go
func (*ResetViews) Run(ctx context.Context, c *console.Console) error {
	_, err := redis.From(ctx).Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for id := 1; id <= 1000; id++ {
			pipe.Set(ctx, fmt.Sprintf("post:%d:views", id), 0, 0)
		}

		return nil
	})

	return err
}
```

当您的命令必须以原子方式执行而没有其他客户端在它们之间交错时，请改用`TxPipelined`。它在单个`MULTI`/`EXEC`块中发送所有命令，并且一旦`TxPipelined`返回，每个命令都会保留其回复：

```go
var userVisits, totalVisits *redis.IntCmd

_, err := redis.From(r).TxPipelined(r, func(tx redis.Pipeliner) error {
	userVisits = tx.Incr(r, "user_visits")
	totalVisits = tx.Incr(r, "total_visits")

	return nil
})
if err != nil {
	return web.Fail(err)
}

return web.JSON(map[string]int64{"user": userVisits.Val(), "total": totalVisits.Val()})
```

由于 Redis 在收到整个块后会一起执行事务中的每个命令，因此一个命令无法检查同一事务中较早命令的结果。当您需要基于中间值的条件逻辑时，请使用 Lua 脚本。

<a name="lua-scripts"></a>
### Lua脚本

Lua 脚本在 Redis 服务器上自动执行，同时允许您读取值并对结果进行分支。使用`redis.NewScript`定义脚本一次，然后使用客户端、键名称（在 Lua 中显示为`KEYS`）以及任何其他参数（显示为`ARGV`）调用其`Run`方法。例如，此脚本会递增一个计数器，并且一旦第一个计数器超过 5，还会递增第二个计数器：

```go
var countVisit = redis.NewScript(`
local counter = redis.call("incr", KEYS[1])

if counter > 5 then
	redis.call("incr", KEYS[2])
end

return counter
`)

counter, err := countVisit.Run(r, redis.From(r), []string{"first-counter", "second-counter"}).Int64()
```

想了解更多关于Redis脚本编写的知识，请查看[Redis Lua 脚本文档](https://redis.io/docs/latest/develop/programmability/eval-intro/)。

<a name="pubsub"></a>
## 发布/订阅

Redis Pub / Sub 允许一个人处理向任意数量的监听进程发送的广播消息。例如，处理函数可能会在订单发货时发布事件，以便订阅`orders`通道的每个进程都会收到该事件。 `Publish`发送一个字符串或字节，因此首先将结构体编码为JSON：

```go
type OrderShipped struct {
	ID int64 `json:"id"`
}

message, err := json.Marshal(OrderShipped{ID: 42})
if err != nil {
	return web.Fail(err)
}

if err := redis.From(r).Publish(r, "orders", message).Err(); err != nil {
	return web.Fail(err)
}
```

呼叫`Subscribe`打开专用连接并在 Go 通道上传递传入消息。因为订阅者会监听直到停止，所以在[控制台命令](console.md)内运行它，当您按 Ctrl+C 时，其上下文结束：

```go
func (*WatchOrders) Run(ctx context.Context, c *console.Console) error {
	subscription := redis.From(ctx).Subscribe(ctx, "orders")
	defer subscription.Close()

	messages := subscription.Channel()
	for {
		select {
		case <-ctx.Done():
			return nil
		case message := <-messages:
			var order OrderShipped
			if err := json.Unmarshal([]byte(message.Payload), &order); err != nil {
				return err
			}

			// Handle the shipped order...
		}
	}
}
```

每条消息都有以下字段：

| 领域 | 持有 |
| --- | --- |
| `Channel` | 发布消息的频道 |
| `Pattern` | 与模式订阅匹配的模式，或空字符串 |
| `Payload` | 已发布的消息，作为字符串 |

您可以传递多个名称来一次订阅多个频道，如`Subscribe(ctx, "orders", "refunds")`，或者调用`PSubscribe(ctx, "users.*")`来订阅与全局模式匹配的每个频道。关闭订阅会取消订阅并关闭其连接。

如果订阅连接中断，客户端会为您重新连接。由于订阅者断开连接时 Redis 不会缓冲消息，因此重新连接期间发布的消息将会丢失。为了保证交货，请使用[队列](queues.md)代替。

<a name="blocking-commands"></a>
## 阻塞命令

诸如`BLPOP`之类的阻塞命令会等待一个值到达。该命令在等待时保留客户端的池连接之一，因此其他请求将继续在池的其他连接上运行其命令，并且您不需要打开自己的连接。

例如，该工作人员等待`uploads`列表中的某个项目最多 5 秒，返回列表名称和项目，或超时时返回`redis.Nil`：

```go
upload, err := redis.From(ctx).BLPop(ctx, 5*time.Second, "uploads").Result()
```

阻塞命令会等待您要求的时间，甚至超过客户端的响应超时，并在其上下文结束时停止等待。

<a name="lost-connections"></a>
## 连接中断

Redis 重启或故障转移后，客户端会为后续命令自动建立新连接。如果某条命令执行时连接中断，客户端最多重试三次，写命令也一样。因此，在断线前已经到达 Redis 的写操作可能执行两次。如果重复计数会影响结果，请优先选择可安全重复的写法，例如用`SET`代替`INCR`。

<a name="adding-connections-at-runtime"></a>
## 在运行时添加连接

如果 Redis 连接地址需要在运行时确定，例如从数据库加载团队的专属服务器地址，可调用 `redis.Manager` 的 `Add` 方法添加或替换连接。处理函数、控制台命令和队列任务都支持这一操作。

```go
redis.Manager(ctx).Add("team:"+team.Slug, config.RedisConnection{URL: team.RedisURL})

keys, err := redis.Connection(ctx, "team:"+team.Slug).DBSize(ctx).Result()
```

稍后拨打`redis.Connection`将使用新设置。您之前收到的客户端会一直与旧服务器通信，直到您的应用程序关闭，缓存和会话存储也是如此。使用已有的设置添加连接会保留现有客户端，因此您可以在每个需要它的请求上添加团队的连接，而无需每次都打开新池。为每台服务器提供自己的连接名称，因为每当设置更改时，为不同的服务器重复使用一个名称就会打开一个新池。

由于添加的连接会一直保留在内存中直至被删除，因此在停用动态连接时（例如删除团队后），请务必调用`Remove`。 `Remove`关闭连接的客户端，并且仍在其上运行的任何命令都会失败：

```go
if err := redis.Manager(ctx).Remove("team:" + team.Slug); err != nil {
	return err
}
```
