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

[Redis](https://redis.io)是一个开源的内存中键值存储，支持字符串、哈希、列表、集合和排序集合，非常适合跨多个应用程序服务器的共享计数器、排行榜和分布式锁。 Laravel 在[`redis`](https://docs.rs/redis)crate顶部提供了命名的 Redis 连接，其配置与[数据库连接](database.md)类似。

Redis 支持通过`redis`Cargo功能启用，默认关闭。在你的`Cargo.toml`中启用它：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["redis"] }
```

如果没有该功能，`laravel::redis`模块将不会被编译。启用它还允许[缓存](cache.md#the-redis-store)、[会话](session.md#redis-sessions)和[队列](queues.md#redis)将其数据存储在Redis中。

<a name="configuration"></a>
## 配置

您的应用程序的 Redis 设置位于`config.redis`，它也与 Valkey 完全兼容，包括[Laravel Cloud](https://laravel.com/cloud)上托管的 Laravel Valkey。它定义了两个连接：`default`（大多数代码使用）和`cache`（缓存存储使用）。两者读取相同的环境变量，并为本地 Redis 服务器预先配置默认值：

| 连接方式 | URL | 默认数据库 |
| --- | --- | --- |
| `default` | `REDIS_URL`或`redis://127.0.0.1:6379` | `REDIS_DB`, 或 0 |
| `cache` | `REDIS_URL`或`redis://127.0.0.1:6379` | `REDIS_CACHE_DB`、或1 |

缓存使用独立的数据库，清除缓存不会删除应用数据。如果在 URL 中指定数据库（例如`redis://redis.internal:6379/2`中的`2`），它将同时应用于两个连接。只有希望两者共用数据库时，才应在 URL 中指定它。

URL 还包含方案、主机和任何凭据。 `redis://`通过 TCP 连接，`rediss://`通过 TLS 连接，`redis+unix:///run/redis.sock`通过 Unix 套接字连接：

```ini
REDIS_URL=rediss://app:secret@redis.internal:6380
```

对URL中的`@`、`:`、`/`、`#`等表示含义的字符进行百分号编码，这样密码`p@ss`就变成了`p%40ss`。

当需要`default`和`cache`之外的额外Redis连接时，创建`src/config/redis.rs`[配置文件](configuration.md#config-files)。从`Redis::from_env`开始，其中已经包含这两个连接，然后添加您的连接。这个在数据库2上添加了`reports`连接：

```rust
// src/config/redis.rs
use laravel::config::redis::{ConnectionConfig, Redis};
use laravel::config::{self, Env};

#[config::section]
fn redis(env: &Env) -> Redis {
    let mut redis = Redis::from_env(env);

    redis.add_connection(
        "reports",
        ConnectionConfig::new("redis://reports.internal:6379").database(2),
    );

    redis
}
```

然后将文件添加到`src/config/mod.rs`：

```rust
mod redis;
```

默认情况下，连接使用 1 秒的连接超时和 5 秒的响应超时。您可以覆盖`ConnectionConfig`中的任意一个，例如`.response_timeout(10.seconds())`。

> [!WARNING]
> 队列键（如`queues:{default}`）以及自行存储的键都没有应用前缀。如果生产环境和预发布环境共用一台 Redis 服务器，请分别设置`REDIS_DB`和`REDIS_CACHE_DB`，让各环境使用独立的数据库，否则一个环境的工作进程可能执行另一个环境的任务。

<a name="clusters"></a>
### 集群

如果您的应用程序使用[Redis集群](https://redis.io/docs/latest/operate/oss_and_stack/management/scaling/)，则在`src/config/redis.rs`中列出一个或多个种子节点，客户端将自动发现拓扑的其余部分：

```rust
redis.add_connection("sessions", ConnectionConfig::cluster([
    "redis://10.0.0.1:6379",
    "redis://10.0.0.2:6379",
]));
```

Redis Cluster仅支持数据库`0`。多键命令和事务要求所有涉及的键都位于同一个哈希槽中，因此用哈希标签（例如`{user:42}:name`和`{user:42}:email`）将相关键分组。集群连接不支持[发布/订阅](#pubsub)或[阻塞命令](#blocking-commands)。

<a name="running-commands"></a>
## 运行命令

直接在`laravel::redis`上调用日常 Redis 命令，以在默认连接上运行它们。例如，此处理函数会增加帖子的查看计数器并返回更新后的计数：

```rust
use laravel::prelude::*;
use laravel::redis;

pub async fn view(Params(id): Params<i64>) -> laravel::Result<Json<isize>> {
    let views = redis::incr(format!("post:{id}:views"), 1).await?;

    Ok(Json(views))
}
```

每个助手返回一个具体的Rust类型，例如`get`为`Option<String>`，`lrange`为`Vec<String>`，`incr`为`isize`，`exists`为`bool`，`hgetall`为`HashMap<String, String>`。查找丢失的键返回`None`或空集合而不是错误：

```rust
redis::set("name", "Taylor").await?;

let name = redis::get("name").await?;
let names = redis::lrange("names", 5, 10).await?;
```

顶级助手涵盖字符串和键（`get`，`set`，`set_ex`，`set_nx`，`del`，`exists`，`expire`，`ttl`，`incr`，`decr`），哈希（`hget`，`hset`，`hdel`，`hgetall`），列表（`lpush`，`rpush`，`lpop`，`rpop`，`lrange`，`llen`），集合（`sadd`， `srem`、`smembers`、`sismember`）和排序集（`zadd`、`zrem`、`zrange`、`zscore`）。要在默认连接上运行任何其他 Redis 命令，请导入`Commands`并在`redis::default_connection()?`上调用它：

```rust
use laravel::redis::{self, Commands};

let mut redis = redis::default_connection()?;

let names = redis.mget(&["user:1:name", "user:2:name"]).await?;
let token = redis.get_del("invite:42").await?;
```

要自动使密钥过期，请传递一个持续时间，例如`5.minutes()`到`set_ex`或`expire`：

```rust
redis::expire("name", 5.minutes()).await?;
```

由于 Redis 值存储为字符串，因此在存储它们时请自行序列化结构化Rust类型。例如，这些处理函数以 JSON 形式存储和检索用户的首选项：

```rust
use laravel::prelude::*;
use laravel::redis;
use serde::Serialize;

#[laravel::input]
#[derive(Serialize)]
pub struct Preferences {
    pub theme: String,
}

pub async fn update(
    Params(id): Params<i64>,
    Json(preferences): Json<Preferences>,
) -> laravel::Result<()> {
    let json = serde_json::to_string(&preferences)?;

    redis::set(format!("user:{id}:preferences"), json).await?;

    Ok(())
}

pub async fn show(Params(id): Params<i64>) -> laravel::Result<Json<Option<Preferences>>> {
    let json = redis::get(format!("user:{id}:preferences")).await?;

    Ok(Json(json.map(|json| serde_json::from_str(&json)).transpose()?))
}
```

<a name="choosing-a-connection"></a>
### 选择连接

调用`redis::default_connection()`访问默认连接，或调用`redis::connection(name)`访问另一个配置的连接：

```rust
use laravel::redis::{self, Commands};

let mut reports = redis::connection("reports")?;

reports.hset("report:42", "status", "done").await?;
reports.expire("report:42", 3600).await?;
```

查找很便宜，并且会返回共享连接的轻量级句柄，因此可以在需要的地方查找连接，而不是将它们存储在结构中。 Laravel 会等到您的第一个命令连接到 Redis，因此在命令实际运行之前您不会看到连接错误。

<a name="other-commands-and-return-types"></a>
### 其他命令和返回类型

要将回复解码为不同类型，例如原始字节，请通过`client::AsyncCommands`调用命令：

```rust
use laravel::redis::{self, client::AsyncCommands};

let mut redis = redis::default_connection()?;

let avatar: Option<Vec<u8>> = AsyncCommands::get(&mut redis, "avatar:42").await?;
```

对于没有类型化辅助方法的命令，用`command`构建命令，用`arg`附加参数，然后等待它。注释期望的返回类型，或者用`let () =`绑定回复以忽略它：

```rust
let info: String = redis.command("CLIENT").arg("INFO").await?;
```

<a name="pipelines-and-transactions"></a>
## 管道与事务

当您需要一次向 Redis 发送多个命令时，请使用`pipeline`将它们批处理为一次往返，而不是单独等待每个命令。 Redis 按顺序执行管道命令，尽管来自其他客户端的命令可能会在它们之间交错。例如，此管道重置一千个帖子的查看计数器（在每个命令上调用`ignore`，因此其回复被丢弃）：

```rust
use laravel::redis;

let () = redis::default_connection()?
    .pipeline(|pipe| {
        for id in 1..=1000 {
            pipe.set(format!("post:{id}:views"), 0).ignore();
        }
    })
    .await?;
```

当您的命令必须以原子方式执行而没有其他客户端在它们之间交错时，请改用`transaction`。它在单个`MULTI`/`EXEC`块中发送所有命令，并将其结果作为元组返回：

```rust
let (user_visits, total_visits): (i64, i64) = redis::default_connection()?
    .transaction(|tx| {
        tx.incr("user_visits", 1).incr("total_visits", 1);
    })
    .await?;
```

由于 Redis 在收到整个块后会一起执行事务中的每个命令，因此一个命令无法检查同一事务中较早命令的结果。当您需要基于中间值的条件逻辑时，请使用 Lua 脚本。

<a name="lua-scripts"></a>
### Lua脚本

Lua 脚本在 Redis 服务端以原子方式执行，脚本可以读取值并根据结果选择分支。将脚本传给`eval`，用`key`传入键名（在 Lua 中通过`KEYS`访问），用`arg`传入额外参数（通过`ARGV`访问）。以下脚本递增第一个计数器；如果递增后超过五，也递增第二个计数器：

```rust
use laravel::redis;

let counter: i64 = redis::default_connection()?
    .eval(r#"
        local counter = redis.call("incr", KEYS[1])

        if counter > 5 then
            redis.call("incr", KEYS[2])
        end

        return counter
    "#)
    .key("first-counter")
    .key("second-counter")
    .await?;
```

想了解更多关于Redis脚本编写的知识，请查看[Redis Lua 脚本文档](https://redis.io/docs/latest/develop/programmability/eval-intro/)。

<a name="pubsub"></a>
## 发布/订阅

Redis Pub / Sub 允许一个人处理向任意数量的监听进程发送的广播消息。例如，处理函数可能会在订单发货时发布事件，以便订阅`orders`通道的每个进程都会收到该事件。用任意`Serialize`值调用`publish`；字符串和数字以纯文本形式发送，而结构则以 JSON 形式序列化：

```rust
use laravel::redis;
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize)]
pub struct OrderShipped {
    pub id: i64,
}

redis::default_connection()?.publish("orders", OrderShipped { id: 42 }).await?;
redis::default_connection()?.publish("news", "We're open").await?;
```

调用`subscribe`打开专用连接并返回传入消息的异步流。因为订阅者会无限期地监听直到停止，所以在[控制台命令](console.md)内运行它：

```rust
use laravel::redis;
use laravel::stream::StreamExt;

let mut messages = redis::default_connection()?.subscribe("orders").await?;

while let Some(message) = messages.next().await {
    let order: OrderShipped = message.json()?;

    // Handle the shipped order...
}
```

每个`Message`提供以下方法：

| 方法 | 退货 |
| --- | --- |
| `channel()` | 发布消息的频道 |
| `pattern()` | 与模式订阅匹配的模式，或`None` |
| `body()` | 发布的原始消息字节 |
| `text()` | 消息负载为 UTF-8 文本 |
| `json::<T>()` | 从 JSON 反序列化的消息负载 |

您可以传递一个切片，例如`&["orders", "refunds"]`来一次订阅多个频道，或者调用`psubscribe("users.*")`来订阅与全局模式匹配的每个频道。删除流会自动取消订阅。

如果订阅连接中断，它会在最多 30 秒内尝试重新连接，然后结束流并退出`while let`循环。由于订阅者断开连接时 Redis 不会缓冲消息，因此重新连接期间发布的消息将会丢失。为了保证交货，请使用[队列](queues.md)代替。

<a name="blocking-commands"></a>
## 阻塞命令

默认情况下，每个请求在每个命名 Redis 连接上共享一个多路复用连接。在该共享连接上运行诸如`BLPOP`之类的阻塞命令会阻止在该共享连接上等待的其他请求，而`WATCH`会干扰其他请求的事务。相反，在专用连接上运行阻塞命令。

例如，该工作进程等待`uploads`列表中的某个项目最多 5 秒，超时时返回列表名称和项目或`None`：

```rust
use laravel::redis::{self, Commands};

let mut worker = redis::default_connection()?.dedicated().await?;

let upload: Option<[String; 2]> = worker.blpop("uploads", 5.0).await?;
```

`dedicated`打开到同一服务器和数据库的独立连接，没有响应超时，并在断开时将其关闭。专用连接不会自动重新连接，因此如果发生错误，请打开一个新连接。

<a name="lost-connections"></a>
## 连接中断

当 Redis 重新启动或故障转移时，Laravel 会在下一个命令中自动打开一个新连接。当连接断开时正在运行的读命令（例如`GET`）会重试一次，而写命令会返回错误，因为服务器可能已经执行了它们。

某些 Redis 服务器和代理会关闭空闲连接。如果服务器超过五秒没有应答，Laravel 会在下一个命令之前发送`PING`。如果连接丢失，Laravel 在发送命令之前会打开一个新连接。

<a name="adding-connections-at-runtime"></a>
## 在运行时添加连接

当Redis连接的URL在启动之前未知时，例如从数据库加载的连接，您可以在`src/app.rs`中的`booted`钩子内添加或替换连接：

```rust
use laravel::config::redis::ConnectionConfig;
use laravel::redis::RedisManager;

Application::configure().booted(async |app| {
    app.resolve::<RedisManager>().await?.add_connection(
        "reports",
        ConnectionConfig::new("redis://reports.internal:6379"),
    );

    Ok(())
});
```

您还可以直接从处理函数或控制台命令调用`redis::manager().add_connection(..)`和`redis::manager().remove_connection(..)`。任何已使用替换或删除连接的请求都将正常完成，旧连接一旦完成就会关闭。由于注册的连接在删除之前一直保留在内存中，因此在停用动态连接（例如每租户服务器）时，请务必调用`remove_connection`。
