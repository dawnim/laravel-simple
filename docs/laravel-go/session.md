# 会话

- [简介](#introduction)
    - [配置](#configuration)
    - [数据库会话表](#the-database-session-table)
    - [Redis 会话](#redis-sessions)
- [与会话交互](#interacting-with-the-session)
    - [检索数据](#retrieving-data)
    - [存储数据](#storing-data)
    - [一次性会话数据](#flash-data)
    - [删除数据](#deleting-data)
    - [重新生成会话 ID](#regenerating-the-session-id)
- [您自己的会话存储](#session-stores-of-your-own)
- [测试](#testing)

<a name="introduction"></a>
## 简介

由于 HTTP 是无状态的，因此会话提供了一种跨多个请求存储有关用户的信息的方法。例如，会话跟踪谁登录、存储用户选择的颜色主题或通过重定向携带状态消息。

Laravel 的 `StartSession` 中间件在每个请求开始时加载会话，在发送响应时保存会话。由于 `web` [中间件组](middleware.md#middleware-groups)包含 `StartSession`，`routes/web.go` 中的每条路由都能直接访问会话。`routes/api.go` 中的路由默认无状态。

<a name="configuration"></a>
### 配置

`SESSION_DRIVER`环境变量配置 Laravel 存储会话数据的位置。新应用程序使用`database`驱动程序，这对于大多数应用程序来说是正确的选择，因为每个服务器共享相同的会话，并且会话在部署后仍然存在。

Laravel 包含几个内置的会话驱动程序：

- `database`将会话存储在数据库的[表](#the-database-session-table)中。
- `redis`将会话存储在[Redis / Valkey](#redis-sessions)中。
- `file`将会话存储在`storage/framework/sessions`中的磁盘上。
- `cookie`将会话存储在加密的cookie中，不需要服务器端存储。 `SESSION_DRIVER`未设置时为默认值。
- `memory`将会话存储在内存中，并在服务器重新启动时清除它们，非常适合测试。

会话在不活动`SESSION_LIFETIME`分钟后过期（默认为 120 分钟）。 `cookie`驱动程序始终对会话数据进行加密。要加密其他驱动程序存储的会话数据，请设置`SESSION_ENCRYPT=true`：

```ini
SESSION_DRIVER=database
SESSION_LIFETIME=120
SESSION_ENCRYPT=false
```

您可以使用这些环境变量自定义会话 cookie 本身，但默认值适用于大多数应用程序：

| 变量 | 套装 | 默认 |
| --- | --- | --- |
| `SESSION_COOKIE` | cookie 的名称 | 应用程序名称，如`laravel_session` |
| `SESSION_DOMAIN` | Cookie的`Domain` | 无 |
| `SESSION_SECURE_COOKIE` | cookie 是否仅通过 HTTPS 发送 | 当请求通过 HTTPS 到达时 |
| `SESSION_SAME_SITE` | Cookie的`SameSite` | `lax` |
| `SESSION_EXPIRE_ON_CLOSE` | 浏览器关闭时会话是否结束 | `false` |

只要您的会话保持较小，`cookie`驱动程序就可以很好地工作。浏览器会忽略大于 4 KB 的 cookie，并且该限制包括表单提交失败后出现的任何旧输入和验证错误，因此单个长文本字段可能会溢出 cookie。在调试模式和测试中，超过 cookie 大小限制的会话会使请求失败。如果遇到此限制，请减少会话中的存储量或切换到`database`或`redis`驱动程序。

<a name="the-database-session-table"></a>
### 数据库会话表

`database`驱动程序将会话存储在`sessions`表中。新应用程序在其初始迁移中包含此表以及`users`表。如果你的应用还没有，生成一个[迁移](migrations.md)，其中`make:migration`也添加到`database/migrations/migrations.go`中的`All`列表中：

```shell
laravel make:migration create_sessions_table
```

然后在迁移中调用`session.CreateTable(ctx)`来创建`sessions`表，其中包含`database`驱动程序期望的列：

```go
// database/migrations/2026_01_01_000000_create_sessions_table.go
package migrations

import (
	"context"

	"go.laravel.com/session"
)

func createSessionsTable(ctx context.Context) error {
	return session.CreateTable(ctx)
}
```

如果您的用户使用 UUID 作为主键，请使用`schema.Create`创建表并用`table.UUID("user_id")`定义`user_id`。每行记录登录用户的 ID、IP 地址和会话最近请求中的用户代理，这使得可以向用户显示活动设备列表。

默认情况下，`database`驱动程序使用您默认的[数据库连接](database.md#configuration)和一个名为`sessions`的表。要使用[不同的连接](database.md#using-more-than-one-database)或表名，请设置`SESSION_CONNECTION`或`SESSION_TABLE`。

你不需要安排清理工作，因为 Laravel 会使用[概率抽选](lottery.md)自动删除每 100 个请求中的 2 个过期行。要自定义这些清理赔率，请在`bootstrap/app.go`中的选项的[`Configure`功能](configuration.md#changing-laravels-configuration)中设置`cfg.Session.Lottery`：

```go
import (
	"go.laravel.com/config"
	"go.laravel.com/lottery"
)

func configure(cfg *config.Config, env *config.Env) {
	cfg.Session.Lottery = lottery.Odds(1, 50)
}
```

<a name="redis-sessions"></a>
### Redis 会话

要将会话存储在 Redis 中，请在`.env`文件中选择`redis`驱动程序：

```ini
SESSION_DRIVER=redis
```

驱动程序使用您的`default`[Redis连接](redis.md#configuration)，读取`REDIS_URL`，或由`SESSION_CONNECTION`命名的连接。 Redis 会自动使空闲会话过期，并且会话默认使用与您的[缓存](cache.md#the-redis-store)不同的 Redis 数据库，因此清除缓存不会让用户退出。

<a name="interacting-with-the-session"></a>
## 与会话交互

要在处理函数中读取或写入会话数据，请在请求上调用`r.Session()`：

```go
package settings

import (
	"fmt"

	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	theme, ok := r.Session().Value[string]("theme")
	if !ok {
		theme = "light"
	}

	return web.Text(fmt.Sprintf("You're using the %s theme", theme))
}
```

路由中间件也可能调用`r.Session()`。在不运行`StartSession`的路由上调用`r.Session()`，例如`api`路由，会出现panic，并且请求失败并出现服务器错误。如果您的中间件运行在可能没有会话的路由上，请先检查`r.HasSession()`。

> [!NOTE]
> Laravel 在处理函数返回之后和发送响应之前保存会话。如果返回[流式响应](responses.md#streamed-responses)，请在返回`web.Stream`之前在处理函数中进行任何会话更改，因为 Laravel 在保存会话后调用流的函数。

<a name="retrieving-data"></a>
### 检索数据

如果键不存在、值为 `nil`，或值无法转换为指定类型，`Value` 的第二个返回值就是 `false`。可以用点号读取嵌套值。

```go
locale, ok := r.Session().Value[string]("settings.locale")
```

若检查 `ok` 只是为了设置默认值，可以直接使用 `ValueOr`。Go 会从默认值推断类型，因此前面的主题示例可以简化为一行。

```go
theme := r.Session().ValueOr("theme", "light")
```

只有在 `Value` 的 `ok` 会返回 `false` 时，`ValueOr` 才返回默认值。例如，用户已关闭紧凑模式时，下列调用会返回已存储的 `false`，即使给出的默认值是 `true`。

```go
compact := r.Session().ValueOr("settings.compact", true)
```

会话将其数据存储为 JSON，因此当您需要特定类型时可以使用`Value`方法。 `Get`方法返回 JSON 解码的项目，或者当项目丢失时返回`nil`，因此您存储为`int`的数字从`Get`返回为`float64`，而结构返回为`map[string]any`：

```go
status := r.Session().Get("status")
```

要检查某个项目是否存在而不是`nil`，请使用`Has`。要检查某个键是否存在，即使其值为`nil`，请使用`Exists`：

```go
if r.Session().Has("settings") {
	// ...
}

if r.Session().Exists("settings") {
	// ...
}
```

要检索键入的项目并将其从会话中一次性删除，请使用`Pull`。与`Value`一样，它将存储的值转换为您在括号中命名的类型，如果键丢失或不合适，则返回`false`。要将会话中每个项目的副本检索为映射，请使用`All`：

```go
coupon, ok := r.Session().Pull[string]("coupon")

data := r.Session().All()
```

<a name="storing-data"></a>
### 存储数据

要在会话中存储项目，请使用键和 JSON 可以编码的任何值（例如字符串、数字、切片、映射或具有导出字段的结构体）调用`Put`：

```go
r.Session().Put("theme", "dark")
```

您还可以使用“点”表示法来存储嵌套值。 Laravel 会自动创建嵌套的 JSON 对象，因此您稍后可以使用`Value`将其读回到结构中：

```go
type Settings struct {
	Theme  string `json:"theme"`
	Locale string `json:"locale"`
}

r.Session().Put("settings.theme", "dark")
r.Session().Put("settings.locale", "fr")

settings, ok := r.Session().Value[Settings]("settings")
```

<a name="flash-data"></a>
### 一次性会话数据

有时您只想在会话中存储下一个请求的项目，例如表单提交后的确认横幅。 `Flash`方法为当前请求和下一个请求存储一个值，之后Laravel将其删除：

```go
package posts

import "go.laravel.com/web"

func Store(r *web.Request) *web.Response {
	// Create the post...

	r.Session().Flash("status", "Post published!")

	return web.Redirect("/posts")
}
```

下次请求时，用`r.Session().Value[string]("status")`读取闪烁的值。您也可以使用[`With`](responses.md#redirecting-with-flashed-session-data)直接在重定向上刷新数据：

```go
return web.Redirect("/posts").With("status", "Post published!")
```

如果您需要保留一次性会话数据以供额外请求，请调用`Reflash`保留所有闪存项目，或调用`Keep`仅保留特定键：

```go
r.Session().Reflash()
r.Session().Keep("status", "error")
```

要仅闪烁当前请求的项目，请使用`Now`：

```go
r.Session().Now("status", "Post published!")
```

<a name="deleting-data"></a>
### 删除数据

要从会话中删除项目，请将其密钥传递给`Forget`。要一次性清除会话中的所有数据，请拨打`Flush`。调用`Flush`会保留会话的[CSRF代币](csrf.md)，因此用户已经打开的表单仍然可以提交：

```go
r.Session().Forget("coupon")

r.Session().Flush()
```

<a name="regenerating-the-session-id"></a>
### 重新生成会话 ID

重新生成会话 ID 可以防止攻击者在登录之前在用户的浏览器中植入已知的会话 ID，从而利用会话固定攻击。Laravel 的[身份认证](authentication.md)会在用户登录时自动重新生成会话 ID，但如果您构建自定义登录流程，请调用`Regenerate`。您现有的会话数据将保留在新 ID 下：

```go
r.Session().Regenerate()
```

当用户退出时，调用`Invalidate`即可清除所有会话数据并一次性生成新的会话ID。如果你使用 Laravel 内置的身份验证，[`auth.Logout`](authentication.md#logging-out)已经为你调用了`Invalidate`：

```go
r.Session().Invalidate()
```

`Regenerate`和`Invalidate`都会生成一个新的CSRF令牌。使用服务器端驱动程序（例如`database`或`redis`），旧的会话 ID 会立即停止工作。因为`cookie`驱动程序在服务器上不存储任何状态，所以旧会话 cookie 的副本在过期之前仍然有效，因此在注销时使用服务器端驱动程序必须在各处撤销会话。

<a name="session-stores-of-your-own"></a>
## 您自己的会话存储

如果你需要在 Laravel 内置驱动未覆盖的后端存储会话，例如 Memcached，请实现`session.Store`接口：

```go
package sessions

import (
	"context"
	"time"

	"go.laravel.com/session"
)

type MemcachedStore struct {
	Addr     string
	Lifetime time.Duration
	// Your Memcached client...
}

func (s *MemcachedStore) Read(ctx context.Context, id string) ([]byte, error) {
	// Return the payload stored under the ID...
	return nil, nil
}

func (s *MemcachedStore) Write(
	ctx context.Context,
	id string,
	payload []byte,
	write session.Write,
) error {
	// Store the payload under the ID, and expire it after the lifetime...
	return nil
}

func (s *MemcachedStore) Destroy(ctx context.Context, id string) error {
	// Delete the payload stored under the ID...
	return nil
}
```

Laravel 会为您对会话进行编码，并在`SESSION_ENCRYPT`为`true`时对其进行加密，因此您的存储后端会保存每个有效负载并按原样返回：

- `Read`返回存储在ID下的有效负载，或`nil`当不存在会话或会话闲置时间超过其生命周期时，不会出现错误。
- `Write`存储负载。当`write.Existing`为`true`时，仅当会话仍然存在时才更新记录，因此在请求运行期间因注销而销毁的会话将保持销毁状态。 `write`还保存用户的 ID、IP 地址和记录它们的存储后端的用户代理。
- `Destroy`删除会话，例如在其 ID 重新生成或失效后。

每种方法都会接收请求的上下文，因此您的存储后端可能会通过`services.From(ctx)`联系[服务](services.md#in-jobs-commands-and-domain-packages)中的客户。

两个附加接口是可选的。当您的后端不会自动使密钥过期时，实施`session.GarbageCollector`以删除过期会话，如果您的存储后端可以通过用户 ID 查找会话，则实施`session.UserSessions`以在用户更改密码时删除用户的其他会话。

一旦你实现了存储后端，在`bootstrap/app.go`中的选项的`Register`功能中将其注册为一个名称，然后用`SESSION_DRIVER=memcached`选择它：

```go
Register: func(app *laravel.Registrar) error {
	app.SessionStore("memcached", &sessions.MemcachedStore{
		Addr:     app.Env().String("MEMCACHED_ADDR", "127.0.0.1:11211"),
		Lifetime: 2 * time.Hour,
	})

	return nil
},
```

因为`SESSION_DRIVER`选择了存储后端，所以您的测试停留在他们为您选择的`memory`驱动程序上。包以与`Register`方法中的`app.SessionStore("memcached", store)`相同的方式注册自定义驱动程序。要了解更多信息，请查看套件指南的[包可以添加什么](packages.md#what-a-package-can-add)部分。

<a name="testing"></a>
## 测试

测试默认使用`memory`会话驱动程序。要使用会话数据数据填充请求，请调用`WithSession`。要断言请求在会话中留下的内容（包括一次性会话数据），请使用`AssertSessionHas`和`AssertSessionMissing`：

```go
package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestPlacingAnOrderUsesTheCoupon(t *testing.T) {
	client := tests.New(t)

	client.WithSession(map[string]any{"coupon": "WELCOME10"}).
		Post("/orders", url.Values{"product": {"42"}}).
		AssertSessionHas("status", "Order placed!").
		AssertSessionMissing("coupon")
}
```

要仅验证会话中是否存在密钥而不断言其确切值，请使用`AssertSessionPresent`。要了解有关跨多个请求进行会话或跟踪第二个浏览器的更多信息，请查看测试指南的[cookie 和会话](testing.md#cookies-and-sessions)部分。
