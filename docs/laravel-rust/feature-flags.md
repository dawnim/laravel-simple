# 功能开关

- [简介](#introduction)
- [配置](#storage)
    - [功能表](#the-features-table)
- [定义特征](#defining-features)
    - [存储的名称](#stored-names)
    - [异步功能、服务和配置](#services-and-config)
- [富类型值](#rich-values)
- [检查功能](#checking-features)
    - [用户](#users)
    - [团队和其他范围](#teams-and-other-scopes)
    - [访客](#guests)
    - [应用范围的功能](#application-wide-features)
    - [中间件](#middleware)
    - [与页面共享功能](#sharing-features-with-pages)
    - [预加载](#eager-loading)
- [更新值](#updating-values)
    - [同时针对所有作用域](#every-scope-at-once)
    - [清除功能开关记录](#purging-features)
- [按名称标记](#flags-by-name)
- [定制店](#custom-stores)
- [测试](#testing)

<a name="introduction"></a>
## 简介

功能标志可让您逐步推出新功能，而无需在每一步都重新部署。您可以首先为员工启用新的 API，然后将其扩展到百分之一的客户，最后为所有人启用。您还可以运行 A/B 实验，例如向每个用户显示三种按钮颜色之一并保留转换效果最好的版本。

在 Laravel 中，功能标志是一个Rust函数，它确定用户、团队或整个应用程序的初始值。 Laravel 存储该解析值，以便用户在每个后续请求中获得一致的体验，直到您显式更新或清除它。

<a name="storage"></a>
## 配置

默认情况下，Laravel 会在数据库中保留功能值，因此每个服务器都同意每个用户的标志状态，并且值在部署中仍然存在。使用以下环境变量配置特征存储：

| 变量 | 默认 | 目的 |
| --- | --- | --- |
| `FEATURE_STORE` | `database` | `database`、`memory`或[定制店](#custom-stores)的名字。 |
| `DB_FEATURE_CONNECTION` | 默认连接 | `database`存储所使用的数据库连接。 |
| `DB_FEATURE_TABLE` | `features` | `database`存储所使用的表名。 |

`memory`存储将解析值保留在每个进程的内存中，并在重新启动时丢弃它们。它非常适合本地开发和测试，并且在您的应用程序未配置数据库时自动使用。

<a name="the-features-table"></a>
### 功能开关表

`database`存储需要`features`表，默认情况下不创建。在[迁移](migrations.md#framework-tables)和`laravel::feature::table!()`中创建：

```rust
// database/migrations/2026_01_01_000000_create_features_table.rs
laravel::feature::table!();
```

如果您想自定义表，例如使用不同的表名称或添加列，请将宏替换为它代表的迁移并进行编辑：

```rust
// database/migrations/2026_01_01_000000_create_features_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("features", |table| {
            table.id();
            table.string("name");
            table.string("scope");
            table.text("value");
            table.timestamps();
            table.unique(["name", "scope"]);
        })
        .await
}
```

将唯一索引保留在`name`和`scope`上，以便同一用户的并发首次检查始终收敛于单个存储值。

<a name="defining-features"></a>
## 定义特征

通过用`#[flag]`注释函数来定义特征。 Laravel 会自动发现每个`#[flag]`函数，无需手动注册，您可以在`src/features.rs`中将它们组织在一起。该函数接收其评估的范围（通常为`&User`）并返回该功能是否处于活动状态。例如，此标志为员工和 1% 的其他用户启用了新的 API：

```rust
// src/features.rs
use laravel::feature::flag;
use laravel::lottery::Lottery;

use crate::models::User;

#[flag]
pub fn new_api(user: &User) -> bool {
    user.is_staff || Lottery::odds(1, 100).draw()
}
```

该函数在每个用户第一次检查时运行一次，Laravel 存储它返回的内容。后续检查直接读取存储的值，而无需再次调用该函数，因此每个用户都会获得一次[彩票](lottery.md)抽奖并保留该结果。

`#[flag]`生成一个与函数同名的单元结构体，您在检查特征时传递该单元结构体。功能名称拼写错误会在编译时失败。

> [!NOTE]
> 因为`#[flag]`用函数名定义了一个单元结构体，所以写`let new_api = user.features().active(new_api).await?`不会编译，因为Rust将`let`模式中的`new_api`视为结构体。改为导入模块并参考`features::new_api`。

<a name="stored-names"></a>
### 存储的名称

Laravel 将每个标志存储在其函数名称下，除非您用`name`覆盖它。由于重命名函数会孤立现有的存储行，因此在重构时保留原始存储名称：

```rust
use laravel::feature::flag;

use crate::models::User;

#[flag(name = "new_api")]
pub fn new_servers_api(user: &User) -> bool {
    user.is_staff
}
```

您还可以使用`name`为模板或管理页面的标志提供更清晰的标识符，例如`purchase-button`。

<a name="services-and-config"></a>
### 异步功能、服务和配置

`#[flag]`函数可能是`async`并返回`laravel::Result`，允许其查询数据库或外部服务。例如，此标志为至少发表了十篇帖子的作者启用了新编辑器：

```rust
use laravel::feature::flag;

use crate::models::{Post, User};

#[flag]
pub async fn new_editor(user: &User) -> laravel::Result<bool> {
    let published = Post::query()
        .filter(Post::user_id.eq(user.id))
        .filter(!Post::published_at.is_null())
        .count()
        .await?;

    Ok(published >= 10)
}
```

如果函数返回错误，则检查会传播该错误而不存储任何内容，并且下一次检查会再次调用该函数。

在范围参数之后，标志函数还可以按任意顺序接受`Inject<T>`[服务](container.md#in-handlers)和`Section<T>`[配置部分](configuration.md#your-own-config-sections)。 Laravel 仅当函数在范围的第一次检查上运行时才会解决这些问题，因此稍后更改配置不会更改已存储的值。

<a name="rich-values"></a>
## 富类型值

并非每个功能都是简单的布尔值。对于多变体实验（例如测试“立即购买”按钮的三种颜色），返回`Option<T>`，其中`Some(value)`对该变体有效，而`None`无效。值类型必须实现`Serialize`、`Deserialize`、`Clone`：

```rust
use laravel::feature::flag;
use serde::{Deserialize, Serialize};

use crate::models::User;

#[derive(Clone, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum ButtonColor {
    BlueSapphire,
    SeafoamGreen,
    TartOrange,
}

#[flag(name = "purchase-button")]
pub fn purchase_button(user: &User) -> Option<ButtonColor> {
    Some(match user.id % 3 {
        0 => ButtonColor::BlueSapphire,
        1 => ButtonColor::SeafoamGreen,
        _ => ButtonColor::TartOrange,
    })
}
```

Laravel 将丰富的值存储为 JSON，例如`"seafoam-green"`。如果存储的值无法再反序列化为预期类型（例如，删除枚举变体后），Laravel 会重新运行 flag 函数并存储新结果。

<a name="checking-features"></a>
## 检查功能

每次检查都会将功能与范围（例如用户或团队）配对。在范围上调用`.features()`（由预导入模块中的`HasFeatures`trait提供），然后调用`active`或`value`。

<a name="users"></a>
### 用户

用户模型自动支持`.features()`。在处理函数中，提取`Authenticated<User>`并调用`active`：

```rust
use laravel::prelude::*;

use crate::features;
use crate::models::User;

pub async fn index(user: Authenticated<User>) -> laravel::Result<Response> {
    if user.features().active(features::new_api).await? {
        return servers::v2::index().await;
    }

    servers::v1::index().await
}
```

使用`value`检索flag函数返回的键入结果，无论是`bool`还是[丰富的价值](#rich-values)：

```rust
match user.features().value(features::purchase_button).await? {
    Some(color) => {
        // Show the button in this color...
    }
    None => {
        // Don't show the button...
    }
}
```

Laravel 将当前请求的剩余部分的每个解析值缓存在内存中，因此同一用户多次检查同一功能只需查询存储一次。后续请求再次从存储中读取。

<a name="teams-and-other-scopes"></a>
### 团队和其他范围

要将某个功能的范围扩展到整个团队，例如每个团队成员都应该一起看到的新计费页面，请在您的`Team`模型上实施`HasFeatures`。 `feature_key`返回 Laravel 用于存储该团队值的稳定标识符：

```rust
use laravel::feature::{HasFeatures, ScopeKey};

use crate::models::Team;

impl HasFeatures for Team {
    fn feature_key(&self) -> ScopeKey {
        ScopeKey::new("Team", self.id)
    }
}
```

使用短的、永久的范围类型，例如`"Team"`。更改范围种类会导致先前存储的该类型的值。

团队范围的标志函数取`&Team`。例如，此标志为拥有 50 个或更多席位的团队以及 1% 的较小团队启用新的计费页面：

```rust
use laravel::feature::flag;
use laravel::lottery::Lottery;

use crate::models::Team;

#[flag]
pub fn billing_v2(team: &Team) -> bool {
    team.seats >= 50 || Lottery::odds(1, 100).draw()
}
```

直接在已加载的`Team`上检查功能：

```rust
if team.features().active(features::billing_v2).await? {
    return Ok(Redirect::to("/billing/v2").into_response());
}
```

每个标志都键入其范围，因此检查`User`上的团队功能无法编译。

<a name="guests"></a>
### 访客

对于不运行该功能的客人，采用`&User`的标志评估为非活动状态。要为客人评估旗帜，请接受`Option<&User>`。 Laravel 为客人传递`None`，所有客人共享一个存储值：

```rust
use laravel::feature::flag;

use crate::models::User;

#[flag]
pub fn holiday_banner(user: Option<&User>) -> bool {
    user.is_none_or(|user| !user.is_staff)
}
```

在登录用户和访客均可访问的处理函数中，提取`Auth<User>`并直接在`auth.user()`返回的`Option<User>`上调用`.features()`（当`None`时，Laravel 评估访客的标志）：

```rust
use laravel::auth::Auth;
use laravel::prelude::*;

use crate::features;
use crate::models::User;

pub async fn home(auth: Auth<User>) -> laravel::Result<Response> {
    let user = auth.user().await?;

    if user.features().active(features::holiday_banner).await? {
        // Show the banner...
    }

    Ok(view("home", ()).into_response())
}
```

当您想直接查看或更新访客范围而不需要`Option<User>`时，请调用`feature::guest::<User>()`。

<a name="application-wide-features"></a>
### 应用范围的功能

当某个功能对每个人都有单一值时，例如计划维护横幅，请定义一个不带范围参数的`#[flag]`函数：

```rust
use laravel::feature::flag;

#[flag]
pub fn maintenance_banner() -> bool {
    false
}
```

使用`laravel::feature`中的顶级函数检查和更新应用程序范围的功能：

```rust
use laravel::feature;

if feature::active(features::maintenance_banner).await? {
    // ...
}
```

<a name="middleware"></a>
### 中间件

要限制启用某功能的用户的路由，请附加`RequireFeature`中间件。当该功能处于非活动状态时，Laravel 会响应`400 Bad Request`：

```rust
use laravel::feature::RequireFeature;
use laravel::prelude::*;

use crate::features;

pub fn routes(route: &mut Router) {
    route
        .get("/api/servers", servers::index)
        .middleware(RequireFeature::new(features::new_api));
}
```

如需多个功能，请为每个功能附加一个`RequireFeature`。要在该功能处于非活动状态时返回自定义响应，请使用处理函数链接`.otherwise(..)`：

```rust
route
    .get("/servers", servers::index)
    .middleware(
        RequireFeature::new(features::new_api)
            .otherwise(async || Redirect::to("/upgrade")),
    );
```

`RequireFeature`支持用户特征和应用范围特征。对于团队范围的功能，编写自定义[中间件](middleware.md)来解析团队并调用`team.features().active(..)`。

<a name="sharing-features-with-pages"></a>
### 向页面共享功能开关状态

前端页面经常需要功能标志来显示或隐藏 UI 元素。调用`.all()`返回为该范围类型定义的每个功能，作为由存储的名称作为键控的 JSON 对象，非活动标志设置为`false`，丰富的值序列化为 JSON：

```json
{ "new_api": true, "purchase-button": "seafoam-green", "holiday_banner": false }
```

在[Inertia](inertia.md)应用程序中，从中间件的[`share`](inertia.md#shared-data)方法共享此对象，以便每个页面都接收它：

```rust
// src/http/middleware/handle_inertia_requests.rs
use laravel::inertia::{self, Props, props};
use laravel::prelude::*;

use crate::models::User;

impl inertia::Middleware for HandleInertiaRequests {
    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let user: Option<User> = request.user().await?;
        let features = user.features().all().await?;

        Ok(props! {
            features => features,
        })
    }
}
```

对于服务器渲染的[模板](templates.md)，将`ShareFeatures`附加到`src/app.rs`中的`web`中间件组：

```rust
use laravel::feature::ShareFeatures;

.with_middleware(|middleware, _| {
    middleware.web(|web| {
        web.append(ShareFeatures::<User>::new());
    });
})
```

然后模板可以使用标记的存储名称调用`feature(name)`。传递未定义的标志名称会使模板渲染失败：

```jinja
{% if feature("new_api") %}
    <a href="/api/docs">Try the new API</a>
{% endif %}

{% if feature("purchase-button") == "tart-orange" %}
    <button class="bg-orange-500">Buy now</button>
{% endif %}
```

> [!WARNING]
> 在 UI 中隐藏链接或按钮并不能保护其背后的路由。始终检查路由处理函数中的功能或用[`RequireFeature`](#middleware)保护它。

<a name="eager-loading"></a>
### 预加载

当渲染范围列表（例如团队表）并检查每个范围的功能时，逐一查询会导致对存储进行 N+1 查找。在循环之前调用`feature::load`以在单个查询中获取每个范围的值：

```rust
use laravel::feature;

feature::load(features::billing_v2, &teams).await?;

for team in &teams {
    let billing = team.features().active(features::billing_v2).await?;

    // ...
}
```

<a name="updating-values"></a>
## 更新值

您可以通过处理函数、命令或任务以编程方式更新范围的存储值（例如，授予客户对功能的早期访问权限）：

```rust
use crate::features::{self, ButtonColor};

user.features().activate(features::new_api).await?;

user.features()
    .activate_with(features::purchase_button, ButtonColor::TartOrange)
    .await?;

user.features().deactivate(features::new_api).await?;
user.features().forget(features::purchase_button).await?;
```

使用`activate`作为布尔标志，使用`activate_with`作为丰富值标志。调用`forget`会删除存储的行，以便下一次检查重新运行标志函数。对于应用程序范围的功能，调用匹配的顶级函数，例如`feature::deactivate(features::maintenance_banner).await?`。

<a name="every-scope-at-once"></a>
### 同时针对所有作用域

一旦某个功能准备好全面发布或实验有了获胜者，请调用`feature::everyone()`立即更新该标志的每个存储条目：

```rust
use laravel::feature;

use crate::features::{self, ButtonColor};

feature::everyone().activate(features::new_api).await?;

feature::everyone()
    .activate_with(features::purchase_button, ButtonColor::SeafoamGreen)
    .await?;
```

`activate`、`activate_with`、`deactivate`仅修改数据库中已存储的条目。从未检查过的用户在第一次检查时仍会收到标志函数的结果，因此在最终推出时也要更新该函数。调用`forget`会删除每个存储的条目，以便所有作用域在下次检查时重新评估该函数。

<a name="purging-features"></a>
### 清除功能开关记录

使用`feature:purge`命令可以从存储中删除已存储的特征行。清除代码中仍然定义的功能会导致在下一次检查时从其`#[flag]`函数重新计算它，而清除已删除的功能会清除其旧行：

```shell
laravel feature:purge new_api purchase-button
```

在没有名称的情况下运行`feature:purge`会清除所有存储的功能，以便重新评估每个定义的标志。传递`--except`以保留特定名称，或传递`--except-defined`（例如，在部署期间）以仅清除应用程序中不再定义的标志：

```shell
laravel feature:purge --except-defined
```

<a name="flags-by-name"></a>
## 按名称标记

管理仪表板或 API 以字符串形式接收标志名称，而不是编译时`#[flag]`类型。调用`feature::find`通过其存储的名称作为`AnyFlag`查找标志（如果未定义则返回`None`）。每个检查和变异方法都接受`AnyFlag`，并以 JSON 形式传递丰富的值。

例如，此处理函数为`PUT /admin/users/{user}/flags`处的用户更新标志（使用管理员[授权](authorization.md)保护路由）：

```rust
use laravel::feature;
use laravel::http::NoContent;
use laravel::prelude::*;

use crate::models::User;

#[laravel::input]
#[validate(anyone)]
pub struct UpdateFlag {
    #[validate(required)]
    name: String,
    value: Option<serde_json::Value>,
}

pub async fn update(
    user: User,
    Valid(input): Valid<UpdateFlag>,
) -> laravel::Result<NoContent> {
    let flag = feature::find(&input.name).or_abort(404)?;

    match input.value {
        Some(value) => user.features().activate_with(flag, value).await?,
        None => user.features().deactivate(flag).await?,
    }

    Ok(NoContent)
}
```

JSON 值必须反序列化为标志的预期类型（例如`ButtonColor::SeafoamGreen`对应`"seafoam-green"`）。无效的 JSON 值会返回命名标志的`422`响应，而不修改存储。要列出应用程序中定义的每个标志，请调用`feature::defined()`。

<a name="custom-stores"></a>
## 定制店

要将功能标记保留在另一个后端（例如 Redis 或外部功能标记服务）中，请实施`laravel::feature::FeatureStore`。值作为 JSON 字符串传递，以功能名称和范围为键：

```rust
use laravel::feature::{FeatureStore, ScopeKey, StoredValues};

pub struct RedisFeatureStore;

impl FeatureStore for RedisFeatureStore {
    async fn get_many(
        &self,
        features: &[&str],
        scopes: &[ScopeKey],
    ) -> laravel::Result<StoredValues> {
        // Read every pair's value in one round trip...
        todo!()
    }

    async fn add(
        &self,
        feature: &str,
        scope: &ScopeKey,
        value: &str,
    ) -> laravel::Result<Option<String>> {
        // Store the value unless the scope has one, returning any existing value...
        todo!()
    }

    async fn set(
        &self,
        feature: &str,
        scope: &ScopeKey,
        value: &str,
    ) -> laravel::Result<()> {
        // Store the value, replacing any earlier one...
        todo!()
    }

    async fn update_all(&self, feature: &str, value: &str) -> laravel::Result<()> {
        // Replace every stored value of the feature...
        todo!()
    }

    async fn forget(&self, feature: &str, scope: &ScopeKey) -> laravel::Result<()> {
        // Delete the scope's value...
        todo!()
    }

    async fn purge(&self, features: &[&str]) -> laravel::Result<()> {
        // Delete every value of these features...
        todo!()
    }

    async fn stored_names(&self) -> laravel::Result<Vec<String>> {
        // Return the name of every feature that has a stored value...
        todo!()
    }
}
```

`add`必须以原子方式检查和插入（例如忽略唯一键冲突的插入），以便并发的首次检查在一个值上达成一致。由远程功能标志服务支持的存储后端还可以实现`defined_for`来公开Rust中未声明的标志，调用者可以通过`user.features().find(name)`进行查找。

在`with_services`内的`src/app.rs`中注册您的自定义存储后端，然后用`FEATURE_STORE=redis`选择它：

```rust
Application::configure()
    .with_services(|app| {
        app.features()
            .extend("redis", |_app| async { Ok(RedisFeatureStore) });
    })
```

包可以通过`app.features().extend(..)`在[服务提供商的](packages.md#service-providers)`register`方法中注册自定义存储后端。

<a name="testing"></a>
## 测试

测试默认使用`memory`存储，并且每个测试都从空存储开始使用独立的应用程序运行，因此不需要`features`表。

使用`feature::fake`在测试的其余部分中固定所有范围内的特征值：

```rust
use laravel::feature;
use laravel::testing::prelude::*;

use app::features::{self, ButtonColor};

#[laravel::test]
async fn the_new_api_lists_servers(app: Application) {
    feature::fake(features::new_api, true);
    feature::fake(features::purchase_button, Some(ButtonColor::TartOrange));

    app.get("/api/servers").await.assert_ok();
}
```

要为每个范围返回不同的值，请使用带有标志范围参数的闭包调用`feature::fake_using`（例如`&User`）：

```rust
feature::fake_using(features::new_api, |user| user.id == 1);
```

对于使用[彩票](lottery.md#testing)的功能，可以调用`Lottery::always_win()`或`Lottery::always_lose()`。在特定标志很重要的 HTTP 测试中，优先选择`feature::fake`而不是`Lottery::fix`，因为会话垃圾收集和`ShareFeatures`可能会在处理函数运行之前消耗固定的抽奖。
