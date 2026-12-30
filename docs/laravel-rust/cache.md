# 缓存

- [简介](#introduction)
- [配置](#configuration)
    - [数据库存储](#the-database-store)
    - [Redis 存储](#the-redis-store)
    - [故障转移](#failing-over)
    - [定义您自己的存储后端](#defining-your-own-stores)
- [使用缓存](#using-the-cache)
    - [读取缓存项](#retrieving-items)
    - [检索并存储](#retrieve-and-store)
    - [刷新期间使用旧值](#stale-while-revalidate)
    - [写入缓存项](#storing-items)
    - [计数器](#counters)
    - [删除缓存项](#removing-items)
    - [缓存读取结果](#memoizing-reads)
- [原子锁](#atomic-locks)
    - [管理锁](#managing-locks)
    - [跨进程管理锁](#managing-locks-across-processes)
    - [为锁续期](#refreshing-locks)
- [日志](#logging)
- [自定义驱动程序](#custom-drivers)
- [测试](#testing)

<a name="introduction"></a>
## 简介

您的应用程序执行的某些工作可能很慢或成本很高，例如生成多秒报告或调用速率受限的外部 API。当该数据在每个请求中都不会更改时，您可以将其缓存一段时间，以便后续请求读取存储的值而不是重复工作。

Laravel 在每个缓存后端提供单一、统一的 API，允许您从内存存储开始并移动到数据库或 Redis，而无需更改应用程序代码。例如，此仪表板处理函数最多每 10 分钟对用户进行一次计数：

```rust
use laravel::cache;
use laravel::prelude::*;

use crate::models::User;

pub async fn show() -> laravel::Result<String> {
    let users: u64 = cache::remember("users:count", 10.minutes(), async || {
        User::query().count().await
    })
    .await?;

    Ok(format!("{users} users"))
}
```

<a name="configuration"></a>
## 配置

`CACHE_STORE`环境变量选择`laravel::cache`中的函数使用的默认存储。 Laravel 包含几个内置存储后端：

| 存储后端 | 存储 |
| --- | --- |
| `memory` | 在进程的生命周期内，在每个进程的内存中。 Laravel 在未设置`CACHE_STORE`时使用它。 |
| `database` | 在配置为[数据库存储](#the-database-store)的共享[数据库](database.md)表中。 |
| `redis` | 在配置为[Redis 存储](#the-redis-store)的共享[Redis](redis.md)服务器中。 |
| `failover` | 在`database`存储中，当[故障转移](#failing-over)时回落到`memory`。 |
| `discard` | 无处。每次读取都会丢失，从而有效地禁用缓存。 |

新应用程序使用`database`存储，因此每个进程和服务器共享缓存数据：

```ini
CACHE_STORE=database
```

当您的应用程序在单个服务器上运行并且不需要其缓存来重新启动时，`memory`存储效果很好。

`CACHE_PREFIX` 被添加到每个缓存键的前面，这样共享一个存储的多个应用程序就不会发生冲突。它默认为从应用程序名称派生的前缀，例如`my_app_cache_`。

<a name="the-database-store"></a>
### 数据库存储

`database`存储将缓存值保存在`cache`表中，将[原子锁](#atomic-locks)保存在`cache_locks`表中。新应用程序在其`create_cache_table`迁移中创建两个表，其中仅包含`cache::tables!`宏：

```rust
// database/migrations/0001_01_01_000001_create_cache_table.rs
laravel::cache::tables!();
```

在使用`database`存储之前运行迁移：

```shell
laravel migrate
```

默认情况下，`database`存储使用您的默认数据库连接。您可以使用`DB_CACHE_CONNECTION`和`DB_CACHE_TABLE`将其指向另一个连接或表，并使用`DB_CACHE_LOCK_CONNECTION`和`DB_CACHE_LOCK_TABLE`单独定制锁。如果重命名表，请将宏替换为它代表的迁移，并更改表名称以匹配：

```rust
// database/migrations/0001_01_01_000001_create_cache_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("cache", |table| {
            table.string("key").primary();
            table.medium_text("value");
            table.timestamp("expiration").index();
        })
        .await?;

    tx.schema()
        .create("cache_locks", |table| {
            table.string("key").primary();
            table.string("owner");
            table.timestamp("expiration").index();
        })
        .await
}
```

Laravel 大约每小时自动修剪一次过期行，因此不需要计划任务。要立即删除过期条目，请运行`cache:prune`（传递可选存储后端名称以定位特定存储后端）：

```shell
laravel cache:prune
laravel cache:prune reports
```

> [!NOTE]
> 在存储连接上的[数据库事务](database.md#transactions)内，缓存写入参与事务并在事务失败时回滚。为了保持缓存写入独立于您的事务，请通过`DB_CACHE_CONNECTION`为缓存存储分配一个单独的连接。

<a name="the-redis-store"></a>
### Redis 存储

`redis`存储在`cache`[Redis连接](redis.md#configuration)上保存缓存值并锁定`default`连接。它还与 Valkey 完全兼容，包括[Laravel Cloud](https://laravel.com/cloud)上托管的 Laravel Valkey。启用Laravel的`redis`Cargo功能后（[Redis指南](redis.md)中介绍），选择`.env`文件中的`redis`存储：

```ini
CACHE_STORE=redis
```

如果要将值或锁路由到不同的 Redis 连接，请使用`REDIS_CACHE_CONNECTION`和`REDIS_CACHE_LOCK_CONNECTION`。 Redis 会自动使键过期，因此不需要修剪。

> [!WARNING]
> 刷新`redis`存储会删除该连接的 Redis 数据库中的每个键，无论前缀如何。将`cache`连接保留在其自己的 Redis 数据库上，就像默认配置一样。当值和锁共享数据库时（例如在[集群](redis.md#clusters)上），缓存的值和同名的锁共享相同的 Redis 键，因此请为它们指定不同的名称。

<a name="failing-over"></a>
### 故障转移

如果您的主缓存存储不可用，则读取或写入缓存的请求将失败，除非您配置故障转移。 `failover`存储按顺序尝试存储列表，每当操作失败时就回退到下一个存储。内置`failover`存储先尝试`database`，然后尝试`memory`：

```ini
CACHE_STORE=failover
```

要在其他存储后端之间进行故障转移，[定义自定义`failover`存储后端](#defining-your-own-stores)：

```rust
cache.add_store("failover", StoreConfig::failover(["redis", "database"]));
```

每当存储后端开始出现故障时，Laravel 就会记录一条警告。在故障转移期间，值不会在存储之间复制，并且[原子锁](#atomic-locks)永远不会发生故障转移：锁定始终针对列表中的第一个存储，因此当该存储关闭时锁定会彻底失败。

<a name="defining-your-own-stores"></a>
### 定义您自己的存储后端

大多数应用程序只需要内置存储后端。当您需要额外的存储后端时，例如缓存报表的专用表，请从`Cache::from_env`开始创建`src/config/cache.rs`[配置文件](configuration.md#config-files)并添加您的存储后端：

```rust
// src/config/cache.rs
use laravel::config::cache::{Cache, DatabaseStore};
use laravel::config::{self, Env};

#[config::section]
fn cache(env: &Env) -> Cache {
    let mut cache = Cache::from_env(env);

    cache.add_store(
        "reports",
        DatabaseStore::new()
            .connection("reporting")
            .table("report_cache"),
    );

    cache
}
```

将模块注册到`src/config/mod.rs`：

```rust
mod cache;
```

然后您可以使用`cache::store("reports")`按名称访问存储后端。

<a name="using-the-cache"></a>
## 使用缓存

`laravel::cache`中的顶级函数在您的默认缓存存储上运行。如需与其他店铺互动，请调用`cache::store`并输入店铺名称；它使用相同的方法返回一个存储库：

```rust
use laravel::cache;

let report: Option<String> = cache::store("reports")?.get("monthly").await?;
```

您可以从处理函数、中间件、控制台命令、队列任务以及应用程序运行的任何其他地方使用缓存。如果您生成自己的异步任务并想要访问其中的缓存，请使用[`laravel::task::spawn`](tasks.md#spawned-tasks)而不是`tokio::spawn`。

<a name="retrieving-items"></a>
### 读取缓存项

使用`cache::get`检索一个值作为请求的类型。如果密钥丢失或过期，`get`返回`None`。您可以使用`cache::has`检查密钥是否存在：

```rust
use laravel::cache;

let name: Option<String> = cache::get("user:42:name").await?;

if cache::has("user:42:name").await? {
    // ...
}
```

要检索一个值并立即将其从缓存中删除，请使用`cache::pull`：

```rust
let token: Option<String> = cache::pull("invite:42").await?;
```

要在一次调用中获取多个键，请使用`cache::many`，它以与请求的键相同的顺序返回值：

```rust
let names: Vec<Option<String>> = cache::many(["user:1:name", "user:2:name"]).await?;
```

<a name="retrieve-and-store"></a>
### 检索并存储

通常，您需要从缓存中读取某个项目，并在该项目丢失时对其进行计算。 `cache::remember` 在一次调用中处理这两个问题：它返回缓存的值（如果存在），或者运行闭包并在给定的时间内存储返回的值。例如，这将发布的帖子标题缓存一小时：

```rust
use laravel::cache;
use laravel::prelude::*;

use crate::models::Post;

let titles: Vec<String> = cache::remember("posts:titles", 1.hour(), async || {
    Post::query()
        .filter(!Post::published_at.is_null())
        .pluck(Post::title)
        .await
})
.await?;
```

因为闭包返回`laravel::Result`，所以你可以在里面使用`?`。如果闭包返回错误，`remember`会传播错误而不缓存任何内容。

如果多个并发请求同时错过缓存，则每个请求都会运行闭包。当工作一次只需要运行一次时，用[原子锁](#atomic-locks)来协调。

<a name="stale-while-revalidate"></a>
### 刷新期间使用旧值

使用`remember`时，第一个看到过期条目的请求必须等待闭包重新计算它。对于缓慢的查询或 API 调用，`cache::flexible`通过立即提供过时的值并在后台刷新它来避免延迟峰值。同时传递新鲜持续时间和总宽限持续时间：

```rust
use laravel::cache;
use laravel::prelude::*;

use crate::models::Post;

let posts: u64 = cache::flexible("posts:count", 5.minutes(), 10.minutes(), async || {
    Post::query().count().await
})
.await?;
```

前5分钟，`flexible`直接返回缓存值。在 5 到 10 分钟之间，它会立即返回旧值，同时[托管后台工作](tasks.md#managed-background-work)重新计算新值，因此请求不会被阻止。 10 分钟后，该条目过期，下一个请求会像`remember`一样内联重新计算它。

由于闭包可能在发送 HTTP 响应后执行，因此将任何捕获的数据移动或克隆到闭包中。

<a name="storing-items"></a>
### 写入缓存项

使用`cache::put`来存储给定生命周期的值。每个缓存的项目都需要一个过期时间，因此请提供很少更改的值以延长生命周期：

```rust
use laravel::cache;
use laravel::prelude::*;
use serde_json::json;

cache::put("user:42:name", "Taylor", 10.minutes()).await?;

cache::put("settings", json!({ "theme": "dark" }), 1.day()).await?;
```

值被序列化为 JSON，因此您可以存储任何实现`Serialize`的类型，并将其读回为任何实现`Deserialize`的类型。如果`get`发现存储的值无法反序列化为请求的类型，则返回错误而不是`None`。相比之下，`remember`和`flexible`将不兼容的缓存值视为未命中并重新计算它们，因此更改结构形状的部署可以正常恢复。

仅当键不存在时才使用`cache::add`存储值。检查和写入以原子方式发生，如果值已存储，则返回`true`；如果另一个请求击败它，则返回`false`：

```rust
if cache::add("report:monthly:started", true, 10.minutes()).await? {
    // This request generates the report...
}
```

使用`cache::put_many`来存储多个具有共享生命周期的键值对，使用`cache::touch`来延长现有键的生命周期而不重写其值：

```rust
cache::put_many([("user:1:name", "Taylor"), ("user:2:name", "Abigail")], 10.minutes()).await?;

cache::touch("report:monthly", 30.minutes()).await?;
```

<a name="counters"></a>
### 计数器

使用`cache::increment_or_add`增加一个整数计数器，如果尚不存在，则使用给定的初始数量和生命周期创建它，并返回新值。例如，这会计算一分钟窗口内客户端的请求：

```rust
use laravel::cache;
use laravel::prelude::*;

let hits = cache::increment_or_add("hits:203.0.113.7", 1, 1.minute()).await?;
```

`cache::increment`和`cache::decrement`调整现有计数器而不改变其过期时间，如果键不存在则返回`None`：

```rust
let visits: Option<i64> = cache::increment("visits", 1).await?;
let remaining: Option<i64> = cache::decrement("credits", 1).await?;
```

<a name="removing-items"></a>
### 删除缓存项

使用`cache::forget`删除单个密钥，或使用`cache::flush`清除存储后端中的所有条目：

```rust
use laravel::cache;

cache::forget("user:42:name").await?;

cache::flush().await?;
```

您还可以使用`cache:clear`命令刷新默认存储或按名称指定特定存储：

```shell
laravel cache:clear
laravel cache:clear reports
```

每个正在运行的进程都保留一个单独的`memory`存储，因此`cache:clear`无法清除正在运行的Web服务器的内存缓存。重新启动服务器以清除`memory`存储。

> [!WARNING]
> 冲洗忽略`CACHE_PREFIX`。刷新`database`存储会清空整个缓存表，包括共享该表的其他应用程序写入的条目。

<a name="memoizing-reads"></a>
### 缓存读取结果

当单个请求多次读取相同的缓存键时，例如跨多个组件需要的配置值，`cache::memo()`可以避免到存储的冗余往返。它包装默认存储并将读取结果保留在内存中以供当前请求的其余部分使用：

```rust
use laravel::cache;

let cache = cache::memo()?;

let theme: Option<String> = cache.get("settings:theme").await?; // Reads the store...
let theme: Option<String> = cache.get("settings:theme").await?; // Served from memory...
```

要记忆另一个存储后端，请对其调用`.memo()`，例如`cache::store("reports")?.memo()`。写入或忘记密钥会清除其记忆条目，因此请求始终会看到自己的写入。

<a name="atomic-locks"></a>
## 原子锁

原子锁允许您协调分布式工作，因此一次只有一个进程执行关键部分，例如生成多个用户同时请求的昂贵报告。 `database`和`redis`存储上的锁在所有进程和服务器之间共享。 `memory`存储上的锁仅在单个进程内进行协调，而`discard`存储上的锁不强制执行锁定。

<a name="managing-locks"></a>
### 管理锁

调用`cache::lock`并输入锁名称和保持锁的最长持续时间。调用`acquire`尝试立即获取锁，如果成功则返回`true`：

```rust
use laravel::cache;
use laravel::prelude::*;

let lock = cache::lock("reports", 10.seconds())?;

if lock.acquire().await? {
    // Lock acquired for 10 seconds...

    lock.release().await?;
}
```

或者，将闭包传递给`get`。 Laravel 获取锁，运行闭包，然后自动释放锁，即使闭包返回错误也是如此。如果另一个进程已经持有锁，`get`返回`None`而不运行闭包：

```rust
let sent: Option<()> = cache::lock("invoices", 2.minutes())?
    .get(async || {
        // Send the invoices...

        Ok(())
    })
    .await?;
```

如果锁不可用，您可以使用`block`指示 Laravel 等待给定的秒数。如果在超时之前无法获取锁，`block`会失败并出现`LockTimeout`错误，如果从处理函数返回，Laravel 会将其呈现为`423 Locked`响应：

```rust
let report: String = cache::lock("reports", 10.seconds())?
    .block(5.seconds())
    .get(async || {
        // Generate the report...

        Ok(String::from("..."))
    })
    .await?;
```

自己处理超时，直接await`block`，用`is::<LockTimeout>()`检查错误：

```rust
use laravel::cache::{self, LockTimeout};
use laravel::prelude::*;

let lock = cache::lock("reports", 10.seconds())?;

match lock.block(5.seconds()).await {
    Ok(()) => {
        // Lock acquired after waiting up to 5 seconds...

        lock.release().await?;
    }
    Err(error) if error.is::<LockTimeout>() => {
        // Unable to acquire the lock...
    }
    Err(error) => return Err(error),
}
```

当用锁保护[数据库事务](database.md#transactions)时，在开始事务之前获取锁，这样锁只有在事务提交后才会被释放。

> [!WARNING]
> 通过`acquire`或等待`block`获取的锁必须用`release`显式释放。丢弃锁或panic不会释放它，因此它会一直保持到其持续时间到期。选择比受保护的工作更长的持续时间，或[刷新](#refreshing-locks)随着工作的进展锁定。使用`get`自动释放锁定，即使请求被取消。

<a name="managing-locks-across-processes"></a>
### 跨进程管理锁

有时您需要在一个进程中获取锁并在另一个进程中释放它，例如在 HTTP 处理函数中获取锁并在[队列任务](queues.md)完成时释放它。将锁的`owner`令牌传递给任务：

```rust
use laravel::cache;
use laravel::prelude::*;

use crate::jobs::ProcessPodcast;

pub async fn process(Params(podcast_id): Params<i64>) -> laravel::Result<Redirect> {
    let lock = cache::lock("processing", 2.minutes())?;

    if lock.acquire().await? {
        let owner = lock.owner().to_owned();

        ProcessPodcast { podcast_id, owner }.dispatch().await?;
    }

    Ok(Redirect::back())
}
```

在任务中，使用所有者令牌恢复锁定并释放它：

```rust
// src/jobs/process_podcast.rs
use laravel::cache;
use laravel::queue::{Queueable, job};

#[derive(Queueable)]
pub struct ProcessPodcast {
    pub podcast_id: i64,
    pub owner: String,
}

#[job]
impl ProcessPodcast {
    async fn handle(self) -> laravel::Result<()> {
        // Process the podcast...

        cache::restore_lock("processing", &self.owner)?.release().await?;

        Ok(())
    }
}
```

要释放锁，无论其当前所有者是谁，请调用`force_release`。

<a name="refreshing-locks"></a>
### 为锁续期

对于长时间运行的任务，获取一个短期锁并随着工作的进展延长它，而不是预先猜测过长的持续时间。 `refresh`将锁的过期时间从当前时间重置为原始持续时间，如果锁已经过期或被其他所有者持有，则返回`false`：

```rust
use laravel::cache;
use laravel::prelude::*;

let lock = cache::lock("yearly-reports", 1.minute())?;

if lock.acquire().await? {
    for month in 1..=12 {
        // Generate the month's report...

        lock.refresh().await?;
    }

    lock.release().await?;
}
```

因为恢复的锁不知道原来的持续时间，所以用`refresh_for(1.minute())`来延长它。

<a name="logging"></a>
## 日志

缓存在其读取、写入或删除的每个键的`laravel::cache`目标下写入`debug`[日志行](logging.md#framework-log-lines)。每个条目都包含存储后端名称和无前缀密钥，不记录缓存值。通过提高`laravel::cache`日志级别来启用这些日志：

```ini
LOG_LEVEL=info,laravel::cache=debug
```

| 留言 | 写于何时 |
| --- | --- |
| `Cache hit` | 读取发现一个值。 |
| `Cache missed` | 读取没有发现任何价值。 |
| `Cache key written` | 存储一个值。 |
| `Cache key forgotten` | 一把钥匙被移除。 |
| `Cache flushed` | 一家存储后端被冲垮了。 |

<a name="custom-drivers"></a>
## 自定义驱动程序

要将缓存值存储在没有内置驱动程序的后端（例如 Memcached）中，请实现`laravel::cache::Store`trait。您的驱动程序只需要通过键存储和检索编码的字符串； Laravel 为您处理 JSON 序列化、键前缀、持续时间和日志记录：

```rust
use std::time::Duration;

use laravel::cache::Store;

pub struct MemcachedStore {
    pub server: String,
}

impl Store for MemcachedStore {
    async fn get(&self, key: &str) -> laravel::Result<Option<String>> {
        // Return the value stored under the key...
        todo!()
    }

    async fn put(&self, key: &str, value: String, ttl: Duration) -> laravel::Result<()> {
        // Store the value under the key, and expire it after the TTL...
        todo!()
    }

    async fn add(&self, key: &str, value: String, ttl: Duration) -> laravel::Result<bool> {
        // Store the value only if the key is missing, and return whether you stored it...
        todo!()
    }

    async fn increment(&self, key: &str, by: i64) -> laravel::Result<Option<i64>> {
        // Add to an existing counter and return its new value, or `None` when the key is missing...
        todo!()
    }

    async fn forget(&self, key: &str) -> laravel::Result<bool> {
        // Delete the key, and return whether it existed...
        todo!()
    }

    async fn flush(&self) -> laravel::Result<()> {
        // Delete every key...
        todo!()
    }
}
```

支持原子锁，[速率限制](rate-limiting.md)可选。要支持自定义存储后端上锁，请在`Store`上实施`acquire_lock`、`release_lock`、`force_release_lock`、`refresh_lock`和`lock_owner`。为了支持速率限制，实现`compare_and_swap`：

```rust
async fn acquire_lock(&self, name: &str, owner: &str, ttl: Duration) -> laravel::Result<bool> {
    // Acquire the lock for `owner` until `ttl` elapses if it is currently free...
    todo!()
}

async fn release_lock(&self, name: &str, owner: &str) -> laravel::Result<bool> {
    // Release the lock only if `owner` holds it...
    todo!()
}

async fn force_release_lock(&self, name: &str) -> laravel::Result<()> {
    // Release the lock regardless of owner...
    todo!()
}

async fn refresh_lock(&self, name: &str, owner: &str, ttl: Duration) -> laravel::Result<bool> {
    // Extend an unexpired lock held by `owner` to `ttl` from now...
    todo!()
}

async fn lock_owner(&self, name: &str) -> laravel::Result<Option<String>> {
    // Return the current owner if the lock is held and unexpired...
    todo!()
}

async fn compare_and_swap(
    &self,
    key: &str,
    current: Option<&str>,
    new: String,
    ttl: Duration,
) -> laravel::Result<bool> {
    // Atomically store `new` for `ttl` only if the current value matches `current`...
    todo!()
}
```

在`src/app.rs`中按姓名注册您的驱动。当您的应用程序第一次使用该驱动程序访问存储时，Laravel 会延迟调用工厂：

```rust
Application::configure()
    .with_services(|app| {
        app.cache().extend("memcached", async |_app, _definition| {
            Ok(MemcachedStore {
                server: "127.0.0.1:11211".into(),
            })
        });
    })
```

包可以在其[服务提供商的](packages.md#service-providers)`register`方法中注册其驱动程序。接下来[定义一个存储后端](#defining-your-own-stores)引用您的驱动程序名称并在`.env`中选择它：

```rust
cache.add_store("memcached", StoreConfig::custom("memcached"));
```

```ini
CACHE_STORE=memcached
```

如果多个存储后端共享一个具有不同设置的驱动程序，例如两台 Memcached 服务器，请使用`StoreConfig::custom("memcached").settings(..)`附加每个存储后端的设置，并通过`definition.settings::<T>()`在工厂内部读取它们。

<a name="testing"></a>
## 测试

测试默认使用`memory`存储，如[配置您的测试](testing.md#configuring-your-tests)中所述。每个测试都使用独立的应用程序运行，并以空缓存开始，因此您可以直接在测试中与缓存进行交互：

```rust
use laravel::cache;
use laravel::testing::prelude::*;

#[laravel::test]
async fn reports_are_cached(app: Application) -> laravel::Result<()> {
    app.get("/reports/monthly").await.assert_ok();

    assert!(cache::has("report:monthly").await?);

    Ok(())
}
```

缓存过期遵循应用程序的时钟，因此您可以使用[时间旅行](testing.md#time-travel)而不是休眠来测试过期行为。
