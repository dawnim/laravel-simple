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

Laravel 的`StartSession`中间件在每个请求开始时加载会话，并在发送响应时保存它。由于`web`[中间件组](middleware.md#middleware-groups)包含`StartSession`，因此`src/routes/web.rs`中的每条路由都会自动访问该会话。 `src/routes/api.rs`中的路由是无状态的，并且不会启动会话。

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
| `SESSION_COOKIE` | cookie 的名称 | 应用程序名称，如`my_app_session` |
| `SESSION_DOMAIN` | Cookie的`Domain` | 无 |
| `SESSION_SECURE_COOKIE` | cookie 是否仅通过 HTTPS 发送 | 当`APP_URL`为`https`时 |
| `SESSION_SAME_SITE` | Cookie的`SameSite` | `lax` |
| `SESSION_EXPIRE_ON_CLOSE` | 浏览器关闭时会话是否结束 | `false` |

只要您的会话保持较小，`cookie`驱动程序就可以很好地工作。浏览器会忽略大于 4 KB 的 cookie，并且该限制包括表单提交失败后出现的任何旧输入和验证错误，因此单个长文本字段可能会溢出 cookie。在调试模式和测试中，超过 cookie 大小限制的会话会使请求失败。如果遇到此限制，请减少会话中的存储量或切换到`database`或`redis`驱动程序。

<a name="the-database-session-table"></a>
### 数据库会话表

`database`驱动程序将会话存储在`sessions`表中。新应用程序在其初始迁移中包含此表以及`users`表。如果您的应用程序还没有，请添加一个仅包含`session::table!`宏的[迁移](migrations.md)，该宏将创建表：

```rust
// database/migrations/2026_01_01_000000_create_sessions_table.rs
laravel::session::table!();
```

如果您想更改表，例如因为您的用户使用 UUID 作为主键而将 UUID 存储在`user_id`中，请将宏替换为它代表的迁移并对其进行编辑。对于 UUID，定义`user_id`和`table.uuid("user_id")`：

```rust
// database/migrations/2026_01_01_000000_create_sessions_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("sessions", |table| {
            table.string("id").primary();
            table.big_integer("user_id").nullable().index();
            table.string("ip_address").length(45).nullable();
            table.text("user_agent").nullable();
            table.long_text("payload");
            table.timestamp("last_activity").index();
        })
        .await
}
```

每行记录登录用户的 ID、IP 地址和会话最近请求中的用户代理，这使得可以向用户显示活动设备列表。

默认情况下，`database`驱动程序使用您默认的[数据库连接](database.md#configuration)和一个名为`sessions`的表。要使用不同的连接或表名称，请设置`SESSION_CONNECTION`或`SESSION_TABLE`。

你不需要安排清理工作，因为 Laravel 会使用[彩票](lottery.md)自动删除每 100 个请求中的 2 个过期行。要自定义这些清理赔率，请在`src/config/session.rs`中设置`lottery`字段：

```rust
// src/config/session.rs
use laravel::config::session::Session;
use laravel::config::{self, Env};
use laravel::lottery::Lottery;

#[config::section]
fn session(env: &Env) -> Session {
    Session {
        lottery: Lottery::odds(1, 50),
        ..Session::from_env(env)
    }
}
```

<a name="redis-sessions"></a>
### Redis 会话

要将会话存储在 Redis 中，请将 Laravel 的`redis`Cargo功能添加到`Cargo.toml`中的`laravel-rust`：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["database-postgres", "redis"] }
```

然后选择`.env`文件中的`redis`驱动：

```ini
SESSION_DRIVER=redis
```

驱动程序使用您默认的[Redis连接](redis.md#configuration)，或者`SESSION_CONNECTION`命名的连接。 Redis 会自动使空闲会话过期，并且会话默认使用与缓存不同的 Redis 数据库，因此清除缓存不会让用户注销。

<a name="interacting-with-the-session"></a>
## 与会话交互

要在处理函数中读取或写入会话数据，请采用`Session`参数。 `Session`包含在[预导入模块](prelude.md)中：

```rust
use laravel::prelude::*;

pub async fn show(session: Session) -> String {
    let theme: Option<String> = session.get("theme");

    format!("You're using the {} theme", theme.as_deref().unwrap_or("light"))
}
```

路由中间件也可以采用`Session`参数。在不运行`StartSession`的路由（例如`api`路由）上采用`Session`，会导致请求失败并出现服务器错误。如果您的处理函数已经采用`Request`参数，或者在可能没有会话的路由上运行，请改为调用`request.session()`，这会返回`laravel::Result<&Session>`。

> [!NOTE]
> Laravel 在处理函数返回之后和发送响应正文之前保存会话。如果返回[流式响应](responses.md#streamed-responses)，请在返回流之前在处理函数中进行任何会话更改。

<a name="retrieving-data"></a>
### 检索数据

`get`方法从会话中检索一个项目并将其反序列化为您要求的类型。如果键丢失或存储的值与请求的类型不匹配，则返回`None`。您可以使用“点”表示法来读取嵌套值：

```rust
let theme: Option<String> = session.get("settings.theme");

let locale: String = session.get("settings.locale").unwrap_or_else(|| "en".to_owned());
```

要检查某个项目是否存在而不是`null`，请使用`has`。要检查某个键是否存在，即使其值为`null`，请使用`exists`：

```rust
if session.has("settings") {
    // ...
}

if session.exists("settings") {
    // ...
}
```

要检索一项并将其从会话中一次性删除，请使用`pull`。要将会话中的每个项目检索为 JSON 映射，请使用`all`：

```rust
let coupon: Option<String> = session.pull("coupon");

let data = session.all();
```

<a name="storing-data"></a>
### 存储数据

要在会话中存储项目，请使用键和实现`Serialize`的任何值调用`put`：

```rust
session.put("theme", "dark");
```

您还可以使用“点”表示法来存储嵌套值。 Laravel 会自动创建嵌套的 JSON 对象，因此您稍后可以使用`session.get("settings")`将其读回结构体（或`serde_json::Value`）：

```rust
#[derive(Deserialize)]
pub struct Settings {
    pub theme: String,
    pub locale: String,
}

session.put("settings.theme", "dark");
session.put("settings.locale", "fr");

let settings: Option<Settings> = session.get("settings");
```

<a name="flash-data"></a>
### 一次性会话数据

有时您只想在会话中存储下一个请求的项目，例如表单提交后的确认横幅。 `flash`方法为当前请求和下一个请求存储一个值，之后Laravel将其删除：

```rust
use laravel::prelude::*;

pub async fn store(session: Session) -> laravel::Result<Redirect> {
    // Create the post...

    session.flash("status", "Post published!");

    Ok(Redirect::to("/posts"))
}
```

下次请求时，用`session.get("status")`读取闪烁的值。您也可以使用[`with`](responses.md#redirecting-with-flashed-session-data)直接在重定向上刷新数据：

```rust
Ok(Redirect::to("/posts").with("status", "Post published!"))
```

如果您需要保留一次性会话数据以供额外请求，请调用`reflash`保留所有闪存项目，或调用`keep`仅保留特定键：

```rust
session.reflash();
session.keep(["status", "error"]);
```

要仅闪烁当前请求的项目，请使用`now`：

```rust
session.now("status", "Post published!");
```

<a name="deleting-data"></a>
### 删除数据

要从会话中删除单个项目，请调用`forget`。要一次性清除会话中的所有数据，请调用`flush`。调用`flush`会保留会话的[CSRF 令牌](csrf.md)，因此用户已经打开的表单仍然可以提交：

```rust
session.forget("coupon");

session.flush();
```

<a name="regenerating-the-session-id"></a>
### 重新生成会话 ID

重新生成会话 ID 可以防止攻击者在登录之前在用户的浏览器中植入已知的会话 ID，从而利用会话固定攻击。Laravel 的[认证](authentication.md)会在用户登录时自动重新生成会话 ID，但如果您构建自定义登录流程，请调用`regenerate`。您现有的会话数据将保留在新 ID 下：

```rust
session.regenerate()?;
```

当用户退出时，调用`invalidate`即可清除所有会话数据并一次性生成新的会话ID。如果你使用 Laravel 内置的身份验证，[`auth.logout()`](authentication.md#logging-out)已经为你调用了`invalidate`：

```rust
session.invalidate()?;
```

`regenerate`和`invalidate`也都会生成一个新的CSRF令牌。使用服务器端驱动程序（例如`database`或`redis`），旧的会话 ID 会立即停止工作。因为`cookie`驱动程序在服务器上不存储任何状态，所以旧会话 cookie 的副本在过期之前仍然有效，因此在注销时使用服务器端驱动程序必须在各处撤销会话。

<a name="session-stores-of-your-own"></a>
## 您自己的会话存储

如果您需要将会话存储在 Laravel 内置驱动程序未覆盖的后端（例如 Memcached）中，请实现`SessionStore`trait：

```rust
use std::time::Duration;

use laravel::session::{Identity, SessionStore, Write};

pub struct MemcachedStore {
    // Your Memcached client...
}

impl SessionStore for MemcachedStore {
    async fn read(&self, id: &str, lifetime: Duration) -> laravel::Result<Option<String>> {
        // Return the payload stored under the ID...
        todo!()
    }

    async fn write(
        &self,
        id: &str,
        payload: String,
        lifetime: Duration,
        identity: &Identity,
        write: Write,
    ) -> laravel::Result<()> {
        // Store the payload under the ID, and expire it after the lifetime...
        todo!()
    }

    async fn destroy(&self, id: &str) -> laravel::Result<()> {
        // Delete the payload stored under the ID...
        todo!()
    }
}
```

Laravel 会为您序列化和加密会话，因此您的存储后端会保存每个有效负载并按原样返回：

- `read`返回存储在ID下的有效负载，或者当不存在会话或会话空闲时间超过`lifetime`时返回`None`。
- `write`存储负载。当`write`为`Write::Existing`时，仅当会话仍然存在时才更新记录，因此在请求运行期间因注销而销毁的会话将保持销毁状态。 `identity`保存用户的ID、IP地址和用户代理，供记录它们的存储后端使用。
- `destroy`删除会话，例如在其 ID 重新生成或失效后。

两种附加方法是可选的。当您的后端不会自动使密钥过期时，实施`collect_garbage`以删除过期会话，如果您的存储后端可以通过用户 ID 查找会话，则实施`destroy_others`以在用户更改密码时删除用户的其他会话。

一旦你实现了存储后端，在`src/app.rs`中将其注册为驱动程序并用`SESSION_DRIVER=memcached`选择它：

```rust
use laravel::prelude::*;

Application::configure()
    .with_services(|app| {
        app.sessions().extend("memcached", |_app| async { Ok(MemcachedStore {}) });
    })
```

工厂收到[容器](container.md)，因此可以解析服务，例如客户端注册为单例。包可以通过在其[服务提供商的](packages.md#service-providers)`register`方法中调用`app.sessions().extend(...)`来注册自定义驱动程序。

<a name="testing"></a>
## 测试

测试默认使用`memory`会话驱动程序。要使用会话数据数据填充请求，请调用`with_session`。要断言请求在会话中留下的内容（包括一次性会话数据），请使用`assert_session_has`和`assert_session_missing`：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn placing_an_order_uses_the_coupon(app: Application) {
    app.post("/orders")
        .with_session(json!({ "coupon": "WELCOME10" }))
        .await
        .assert_session_has("status", "Order placed!")
        .assert_session_missing("coupon");
}
```

要仅验证会话中是否存在密钥而不断言其确切值，请使用`assert_session_present`。要了解有关使用自定义断言检查会话值或跨多个请求携带会话的更多信息，请查看测试指南的[cookie 和会话](testing.md#cookies-and-sessions)部分。
