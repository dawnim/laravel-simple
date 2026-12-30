# 缓存

- [简介](#introduction)
- [配置](#configuration)
    - [数据库存储](#the-database-store)
    - [Redis 存储](#the-redis-store)
    - [故障转移存储](#the-failover-store)
    - [使用多个存储后端](#using-several-stores)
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
- [您自己的缓存存储](#cache-stores-of-your-own)
- [测试](#testing)

<a name="introduction"></a>
## 简介

您的应用程序执行的某些工作可能很慢或成本很高，例如生成需要几秒钟的报告或调用限制您调用频率的外部 API。当该数据在每个请求中都不会更改时，您可以将其缓存一段时间，以便以后的请求读取存储的值而不是重复该工作。

Laravel 为每个缓存存储提供一个 API，因此您可以从内存存储开始，然后转移到数据库或 Redis，而无需更改应用程序的代码。例如，此仪表板处理函数最多每 10 分钟对用户进行一次计数：

```go
package dashboard

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	users, err := cache.Remember(
		r,
		"users:count",
		10*time.Minute,
		func(ctx context.Context) (int, error) {
			return db.Table("users").Count(ctx)
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(fmt.Sprintf("%d users", users))
}
```

<a name="configuration"></a>
## 配置

`CACHE_STORE`环境变量选择`cache`包的函数使用的默认存储。 Laravel 包含几个内置存储后端：

| 存储后端 | 保持价值观 |
| --- | --- |
| `memory` | 只要进程运行，就在每个进程的内存中。 Laravel 在未设置`CACHE_STORE`时使用它。 |
| `database` | 在共享[数据库](database.md)表中，如[数据库存储](#the-database-store)描述。 |
| `redis` | 在共享[Redis](redis.md)服务器上，如[Redis 存储](#the-redis-store)所述。 |
| `failover` | 正如[故障转移存储](#the-failover-store)所描述的，在几家有效的存储后端中的第一家中。 |
| `discard` | 无处可去。每次读取都会丢失，这会关闭缓存。 |

新应用程序使用`database`存储，因此每个进程和服务器共享缓存值、[锁](#atomic-locks)和[速率限制](rate-limiting.md)：

```ini
CACHE_STORE=database
```

当您的应用程序在单个服务器上运行并且不需要其缓存来重新启动时，`memory`存储可以很好地工作。

Laravel 将`CACHE_PREFIX`放在每个缓存键前面，因此共享存储的应用程序不会读取彼此的值。前缀默认为根据应用程序名称构建的前缀，例如`laravel_cache_`。

<a name="the-database-store"></a>
### 数据库存储

`database`存储将缓存值保存在`cache`表中，将[原子锁](#atomic-locks)保存在`cache_locks`表中。您的应用程序的`create_cache_table`迁移使用`cache.CreateTables(ctx)`创建两个表，因此在使用`database`存储之前运行您的迁移：

```shell
laravel migrate
```

如果您需要将缓存表添加到现有应用程序中，请在[迁移](migrations.md)内调用`cache.CreateTables(ctx)`。它使用您配置的表名称（`DB_CACHE_TABLE`和`DB_CACHE_LOCK_TABLE`）创建两个表。

默认情况下，`database`存储使用`DATABASE_URL`命名的数据库。您可以用`DB_CACHE_TABLE`和`DB_CACHE_LOCK_TABLE`为表指定其他名称。如需将缓存保留在其他数据库上，请将数据库添加至[`cfg.Database.Connections`](database.md#defining-more-connections)并命名为`DB_CACHE_CONNECTION`。

锁与缓存值位于同一数据库上。如果您想锁定另一个数据库，请将该数据库也添加到`cfg.Database.Connections`并命名为`DB_CACHE_LOCK_CONNECTION`：

```ini
DB_CACHE_LOCK_CONNECTION=locks
```

Laravel 大约每小时删除一次过期行，因此不需要计划任务。要立即删除过期的行，请运行`cache:prune`，传递一个可选的存储名称来修剪该存储而不是默认存储：

```shell
laravel cache:prune
laravel cache:prune database
```

> [!NOTE]
> 如果当前[数据库事务](database.md#transactions)和缓存使用同一数据库，缓存写入会加入事务，并随事务失败而回滚。若要让缓存写入独立于事务，请通过`DB_CACHE_CONNECTION`为缓存指定其他数据库。通常[锁](#atomic-locks)不会加入事务，因此一旦获取锁，其他请求就能看到它，事务回滚也不会释放它。SQLite 是例外：它同时只允许一次写入，在事务外获取锁会一直等到事务结束，所以锁会加入事务。

<a name="the-redis-store"></a>
### Redis 存储

`redis`存储在`cache`[Redis连接](redis.md#configuration)上保留缓存值，除非您设置`REDIS_CACHE_DB`，否则它使用数据库1，并在`default`连接上保持锁定。它还可以与 Valkey 配合使用，包括[Laravel Cloud](https://laravel.com/cloud)上托管的 Valkey。配置好 Redis 连接后，在`.env`文件中选择`redis`存储：

```ini
CACHE_STORE=redis
```

如果您想向其他 Redis 连接发送值或锁，请在`REDIS_CACHE_CONNECTION`和`REDIS_CACHE_LOCK_CONNECTION`中命名。 Redis 会自行使键过期，因此不需要修剪。

> [!WARNING]
> 清空`redis`存储会删除`cache`连接所用 Redis 数据库中的所有键，无论前缀是什么。请像默认配置那样，让`cache`连接使用独立的 Redis 数据库，将自己的 Redis 键存放在其他库中。

<a name="the-failover-store"></a>
### 故障转移存储

如果您的主缓存存储变得不可用，则每个读取或写入缓存的请求都会失败。 `failover`存储后端按顺序尝试存储后端列表，并在操作失败时移至下一个存储后端。 `CACHE_FAILOVER_STORES`列出店铺，默认为`database,memory`：

```ini
CACHE_STORE=failover
CACHE_FAILOVER_STORES=redis,database
```

当存储后端开始出现故障时，Laravel 会记录警告。在故障转移期间，值不会在存储之间复制，并且[原子锁](#atomic-locks)永远不会发生故障转移：锁始终使用列表中的第一个存储，因此当该存储关闭时，获取锁定会彻底失败。

<a name="using-several-stores"></a>
### 使用多个存储后端

大多数应用只需要 `CACHE_STORE` 指定的存储。若要将报表单独缓存在数据库中，其余数据仍用 Redis，可将存储名传给 `cache.Use`。它返回 `*cache.Cache`，提供与本页函数对应的方法。

```go
reports := cache.Use("database")

total, err := reports.Remember(
	r,
	"reports:total",
	time.Hour,
	func(ctx context.Context) (int, error) {
		return db.Table("orders").Count(ctx)
	},
)
```

`cache.Use` 接受[内置存储](#configuration)、[自定义存储](#cache-stores-of-your-own)或[扩展包](packages.md)注册的名称。如果存储不存在，或未配置数据库却使用 `database`，调用存储方法时会触发 panic 并提示修复方法。

<a name="using-the-cache"></a>
## 使用缓存

`cache`包的函数，如`Get`、`Remember`，先取`context.Context`，使用上下文携带的应用程序的缓存。在处理函数中，传递请求`r`。 [队列任务](queues.md)、[事件监听器](events.md)或[控制台命令](console.md)会传递它收到的`ctx`，因此相同的缓存代码在它们中都起作用。

如果你想在请求结束后的 Goroutine 中使用缓存，请使用[`r.Background`](context.md#background-work)启动 Goroutine 并使用它为你的函数提供的上下文，而不是使用`go`启动你自己的 Goroutine。

<a name="retrieving-items"></a>
### 读取缓存项

使用`cache.Get`检索一个值作为您在括号中写入的类型。 Go 无法从键算出类型，因此需要括号。当密钥丢失或过期时，`Get`报告`false`。您可以使用`cache.Has`检查某个键是否有值：

```go
name, ok, err := cache.Get[string](r, "user:42:name")

cached, err := cache.Has(r, "user:42:name")
```

要在一次调用中检索一个值并将其从缓存中删除，请使用`cache.Pull`。例如，邀请码只能使用一次：

```go
code, ok, err := cache.Pull[string](r, "invitation:42:code")
```

要在一次调用中获取多个密钥，请使用`cache.Many`。它从每个具有值的键返回到该值的映射，因此映射中缺少缺失的键：

```go
names, err := cache.Many[string](r, "user:1:name", "user:2:name")
```

<a name="retrieve-and-store"></a>
### 检索并存储

通常，您需要从缓存中读取值并在该值丢失时进行计算。 `cache.Remember`在一次调用中处理这两种情况：如果有的话，它会返回缓存的值，或者调用您的函数并存储函数在给定持续时间内返回的内容。例如，这会将您发布的帖子的标题缓存一小时：

```go
titles, err := cache.Remember(r, "posts:titles", time.Hour, func(ctx context.Context) ([]string, error) {
	return db.Table("posts").WhereNotNull("published_at").Pluck[string](ctx, "title")
})
```

如果您的函数返回错误，`Remember`将返回错误而不缓存任何内容。

如果多个请求同时错过缓存，则每个请求都会调用该函数。当工作一次只需要运行一次时，用[原子锁](#atomic-locks)来协调。

<a name="stale-while-revalidate"></a>
### 刷新期间使用旧值

使用`Remember`时，第一个发现过期值的请求必须等待您的函数重新计算它。对于缓慢的查询或 API 调用，`cache.Flexible`通过在后台刷新值时立即提供过时的值来避免等待。传递值保持新鲜的时间，然后 Laravel 总共可以服务它多长时间：

```go
posts, err := cache.Flexible(
	r,
	"posts:count",
	5*time.Minute,
	10*time.Minute,
	func(ctx context.Context) (int, error) {
		return db.Table("posts").Count(ctx)
	},
)
```

前5分钟，`Flexible`直接返回缓存值。在 5 到 10 分钟之间，它会立即返回过时的值，并在新的 goroutine 中调用您的函数来替换它，因此请求不会等待。 10 分钟后，该值过期，下一个请求在`Flexible`返回之前调用该函数，与`Remember`一样。

由于后台调用可能会在发送响应后完成，因此它会收到请求结束时不会取消的上下文。使用`ctx`而不是请求来完成函数内的工作。如果后台调用失败，Laravel 会记录错误并继续提供过时的值。

<a name="storing-items"></a>
### 写入缓存项

使用`cache.Put`来存储给定生命周期的值。每个缓存值都需要一个生命周期，因此请给出很少更改的较长值：

```go
err := cache.Put(r, "user:42:name", "Taylor", 10*time.Minute)

err = cache.Put(r, "settings", map[string]string{"theme": "dark"}, 24*time.Hour)
```

值存储为 JSON，因此您可以存储`encoding/json`可以编码的任何内容，并将其读回为解码成的任何类型。如果`Get`发现一个值不能解码为您要求的类型，它会返回错误而不是报告`false`。相比之下，`Remember`和`Flexible`将这样的值视为缺失并再次计算它，因此更改结构体字段的部署可以继续工作。

仅当键还没有值时才使用`cache.Add`存储值。 Laravel 一步检查并写入，如果它存储了该值，则`Add`报告`true`，如果另一个请求先到达那里，则报告`false`：

```go
started, err := cache.Add(r, "report:monthly:started", true, 10*time.Minute)
if err != nil {
	return web.Fail(err)
}
if started {
	// This request generates the report...
}
```

使用`cache.PutMany`存储具有共享生命周期的多个键和值，使用`cache.Touch`为现有键赋予新的生命周期而不重写其值。 `Touch`报告按键是否有触摸值：

```go
err := cache.PutMany(r, map[string]any{
	"user:1:name": "Taylor",
	"user:2:name": "Abigail",
}, 10*time.Minute)

touched, err := cache.Touch(r, "report:monthly", 30*time.Minute)
```

<a name="counters"></a>
### 计数器

使用`cache.IncrementOrAdd`增加整数计数器并返回其新值。如果计数器尚不存在，`IncrementOrAdd`将使用给定的数量和生命周期创建它。例如，这会计算一分钟窗口内客户端的请求：

```go
hits, err := cache.IncrementOrAdd(r, "hits:"+r.IP(), 1, time.Minute)
```

`cache.Increment`调整现有计数器而不改变其生命周期，如果密钥不存在则报告`false`。要递减计数器，请传递负数：

```go
visits, ok, err := cache.Increment(r, "visits", 1)

remaining, ok, err := cache.Increment(r, "credits", -1)
```

<a name="removing-items"></a>
### 删除缓存项

使用`cache.Forget`删除单个键，或使用`cache.Flush`清除存储中的每个值：

```go
err := cache.Forget(r, "user:42:name")

err = cache.Flush(r)
```

您还可以使用`cache:clear`命令刷新默认存储或按名称存储：

```shell
laravel cache:clear
laravel cache:clear database
```

每个正在运行的进程都保留自己的`memory`存储，因此`cache:clear`无法清除正在运行的Web服务器的`memory`存储。重新启动服务器即可清除`memory`存储。

> [!WARNING]
> 清空缓存时会忽略`CACHE_PREFIX`。清空`database`存储会清空整张缓存表，包括共用该表的其他应用写入的数据。

<a name="memoizing-reads"></a>
### 缓存读取结果

当单个请求多次读取相同的缓存键时，例如中间件、布局和处理函数各自需要的设置值，`cache.Memo`可以避免到存储的额外往返。它返回带有备忘录的默认存储，该备忘录将其读取的每个值保留在内存中以供当前请求的其余部分使用：

```go
settings := cache.Memo()

theme, ok, err := settings.Get[string](r, "settings:theme") // Reads the store...
theme, ok, err = settings.Get[string](r, "settings:theme")  // Served from memory...
```

同一请求中的 `cache.Memo()` 共享内存缓存，中间件和处理函数读取同一键时只需访问一次后端。对其他存储调用 `Memo` 即可启用，例如 `cache.Use("database").Memo()`。写入或删除键会清除其内存副本，后续读取会得到最新值。

<a name="atomic-locks"></a>
## 原子锁

原子锁可让您协调工作，以便一次只有一个进程运行关键部分，例如生成多个用户同时请求的昂贵报告。 `database`和`redis`存储上的锁由每个进程和服务器共享。 `memory`存储上的锁仅在单个进程内进行协调，而`discard`存储上的锁不强制执行锁定。

<a name="managing-locks"></a>
### 管理锁

拨打`cache.Lock`并输入锁名称和最长持锁时间。 `Run`尝试获取锁，如果成功则运行你的函数，并在函数返回或出现紧急情况时自动释放锁。在此示例中，生成报告时到达的请求会收到一条消息，而不是再次生成报告：

```go
package reports

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/web"
)

func Generate(r *web.Request) *web.Response {
	lock := cache.Lock("reports", 10*time.Second)

	acquired, err := lock.Run(r, func(ctx context.Context) error {
		// Generate the report...
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if !acquired {
		return web.Text("The report is already being generated.")
	}

	return web.Text("Report generated.")
}
```

如果锁不可用，可以用`BlockRun`等待，传入等待时间和要运行的函数。如果在时间耗尽之前无法获取锁，`BlockRun`会返回`*cache.LockTimeoutError`，当您将其传递给`web.Fail`时，Laravel 将其渲染为`423 Locked`响应：

```go
lock := cache.Lock("reports", 10*time.Second)
err := lock.BlockRun(r, 5*time.Second, func(ctx context.Context) error {
	// Lock acquired after waiting up to 5 seconds...
	return nil
})
if err != nil {
	return web.Fail(err)
}
```

要自己管理获取和释放，例如当[为锁续期](#refreshing-locks)或在另一个进程中释放时，请与`defer lock.Release(r)`配对调用`Acquire`或`Block`。

如果要自己处理超时，例如要求用户稍后再试，请用`errors.AsType`检查错误：

```go
if _, ok := errors.AsType[*cache.LockTimeoutError](err); ok {
	// Unable to acquire the lock...
}
```

当用锁保护[数据库事务](database.md#transactions)时，在启动事务之前获取锁，因此只有在事务提交后锁才会被释放。

> [!WARNING]
> 用`Acquire`或`Block`手动获取的锁都要调用`Release`释放；也可以使用会自动释放锁的`Run`和`BlockRun`。未释放的锁会一直持有到过期，请将有效期设得比受保护的操作更长，或在执行过程中为锁[刷新](#refreshing-locks)。

<a name="managing-locks-across-processes"></a>
### 跨进程管理锁

有时您需要在一个进程中获取锁定并在另一个进程中释放它，例如在处理函数中获取锁定并在[队列任务](queues.md)完成时释放它。 `Owner`返回标识锁持有者的令牌，因此将该令牌传递给任务：

```go
package podcasts

import (
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
)

func Process(r *web.Request) *web.Response {
	podcastID, err := r.PathInt("podcast")
	if err != nil {
		return web.Fail(err)
	}

	lock := cache.Lock("processing", 2*time.Minute)

	acquired, err := lock.Acquire(r)
	if err != nil {
		return web.Fail(err)
	}
	if acquired {
		job := jobs.ProcessPodcast{PodcastID: podcastID, Owner: lock.Owner()}

		if _, err := queue.Dispatch(r, job); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
```

在任务内，用`cache.RestoreLock`和所有者令牌恢复锁定，并释放它：

```go
// jobs/process_podcast.go
package jobs

import (
	"context"

	"go.laravel.com/cache"
)

type ProcessPodcast struct {
	PodcastID int64
	Owner     string
}

func (j ProcessPodcast) Handle(ctx context.Context) error {
	// Process the podcast...

	_, err := cache.RestoreLock("processing", j.Owner).Release(ctx)

	return err
}
```

要直接释放锁而不检查当前所有者，调用 `ForceReleaseLock`。

```go
err := cache.ForceReleaseLock(r, "processing")
```

<a name="refreshing-locks"></a>
### 为锁续期

对于长时间运行的工作，请采取短暂的锁定并随着工作的进展延长它，而不是预先猜测很长时间。 `Refresh`从此将锁延长原来的生命周期，如果有其他所有者持有该锁则报告`false`：

```go
lock := cache.Lock("yearly-reports", time.Minute)

acquired, err := lock.Acquire(r)
if err != nil {
	return web.Fail(err)
}
if !acquired {
	return web.Text("The reports are already being generated.")
}
defer lock.Release(r)

for month := 1; month <= 12; month++ {
	refreshed, err := lock.Refresh(r)
	if err != nil {
		return web.Fail(err)
	}
	if !refreshed {
		return web.Text("Another process took over the reports.")
	}

	// Generate the month's report...
}
```

如果锁过期且同时没有其他人占用，则`Refresh`再次占用并报告`true`。当锁空闲时，另一个进程可以完成一些工作，因此在每个步骤之前而不是之后刷新。

由于恢复的锁不知道其原来的生命周期，因此用`RefreshFor`来延长它，例如`RefreshFor(ctx, 2*time.Minute)`。

<a name="logging"></a>
## 日志

缓存为它读取、写入或删除的每个键写入`debug`[日志](logging.md)行。每行包含存储后端名称和不带`CACHE_PREFIX`的键，并省略缓存值。请求期间写入的一行带有请求的 ID，因此您可以找到一个请求读取的每个键。通过将日志级别设置为`debug`来显示这些行：

```ini
LOG_LEVEL=debug
```

| 留言 | 写于何时 |
| --- | --- |
| `cache hit` | 读取发现一个值。 |
| `cache missed` | 读取没有发现任何价值。 |
| `cache written` | 值被存储，或者计数器发生变化。 |
| `cache forgotten` | 一把钥匙被移除。 |
| `cache flushed` | 一家存储后端被冲垮了。 |

<a name="cache-stores-of-your-own"></a>
## 您自己的缓存存储

要将缓存值存储在没有内置存储的后端（例如 Memcached）中，请实现`cache.Store`接口。您的存储后端只需要按键保存字节即可； Laravel 为您处理 JSON 编码、键前缀、生命周期和日志记录：

```go
type Store interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Put(ctx context.Context, key string, value []byte, ttl time.Duration) error
	CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error)
	Increment(ctx context.Context, key string, by int64) (int64, bool, error)
	Forget(ctx context.Context, key string) error
	Flush(ctx context.Context) error
	AcquireLock(ctx context.Context, name, owner string, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, name, owner string) (bool, error)
	LockOwner(ctx context.Context, name string) (string, error)
}
```

每个方法的文档注释说明了该方法必须执行的操作。 `CompareAndSwap`必须一步检查写入，因为`Add`和[限流](rate-limiting.md)依赖于它。如果你的后端可以一次往返读写多个key，你也可以实现`cache.ManyStore`的`GetMany`和`PutMany`方法，`cache.Many`和`cache.PutMany`会用到它们。如果你的后端保留过期值直到有东西删除它们，那么实现`cache.PruningStore`的`Prune`方法，`cache:prune`将调用它。

在`bootstrap/app.go`的`Register`选项中按名称注册您的存储后端。在此示例中，`stores`是您自己的包，用于保存 Memcached 存储：

```go
return laravel.Options{
	// ...

	Register: func(app *laravel.Registrar) error {
		app.CacheStore("memcached", stores.NewMemcachedStore(
			app.Env().String("MEMCACHED_ADDR", "127.0.0.1:11211"),
		))

		return nil
	},
}
```

[包](packages.md#what-a-package-can-add)在其`Register`方法中以与`app.CacheStore`相同的方式注册存储。接下来，选择`.env`文件中的存储后端：

```ini
CACHE_STORE=memcached
```

在任何接受存储名称的位置均可使用该名称，例如 `cache.Use("memcached")` 或 `CACHE_FAILOVER_STORES=memcached,memory`。若使用 `redis` 等内置名称，自定义存储将覆盖同名内置存储。

<a name="testing"></a>
## 测试

测试使用`memory`存储，如[配置您的测试](testing.md#configuring-your-tests)中所述。每个测试都使用自己的应用程序运行，并以空缓存开始。 `client.Context()`携带测试的应用程序，因此您可以将其传递给测试中`cache`包中的任何函数：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/cache"

	"app/tests"
)

func TestReportsAreCached(t *testing.T) {
	client := tests.New(t)

	client.Get("/reports/monthly").AssertOK()

	cached, err := cache.Has(client.Context(), "report:monthly")
	if err != nil || !cached {
		t.Errorf("the monthly report isn't cached (%v)", err)
	}
}
```

缓存的值会在应用程序的时钟上过期，因此您可以使用[时间旅行](testing.md#time-travel)（例如`client.Travel(2 * time.Hour)`）来测试值过期后会发生什么，而不是等待。
