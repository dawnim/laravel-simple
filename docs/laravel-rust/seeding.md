# 数据填充

- [简介](#introduction)
- [编写数据填充器](#writing-seeders)
    - [数据填充器目录](#where-seeders-live)
    - [使用模型工厂](#using-model-factories)
    - [呼叫额外的数据填充器](#calling-additional-seeders)
    - [禁用模型事件](#muting-model-events)
    - [数据填充器可以再次运行](#seeders-you-can-run-again)
- [运行数据填充器](#running-seeders)
    - [迁移后数据填充](#seeding-after-migrating)
    - [选择连接](#choosing-a-connection)
    - [强制数据填充器在生产中运行](#forcing-seeding-production)
- [测试数据填充](#seeding-in-tests)

<a name="introduction"></a>
## 简介

Laravel 能够使用 Seeder 函数向您的数据库添加测试数据，从而在运行迁移后立即为您提供测试帐户、示例记录和基线参考数据。

数据填充器是一个带有`#[seeder]`注释的异步函数。新应用程序将数据填充器放置在`database/seeders`中，`db:seed`运行默认的`database`数据填充器，除非您指定另一个：

```rust
// database/seeders/mod.rs
use laravel::db::seeder;
use laravel::model::create;

use crate::models::User;

/// Seed the application's database.
#[seeder(default, without_events)]
pub async fn database() -> laravel::Result<()> {
    // User::factory().count(10).create().await?;

    create!(User::factory() {
        name: "Test User",
        email: "test@example.com",
    })
    .await?;

    Ok(())
}
```

要使用默认数据填充器填充数据库，请执行`db:seed`命令：

```shell
laravel db:seed
```

<a name="writing-seeders"></a>
## 编写数据填充器

数据填充器不带参数并返回`laravel::Result<()>`。在数据填充器中，您可以使用[`create!`](models.md#creating-models)、[查询生成器](queries.md)、原始 SQL 或[模型工厂](factories.md)插入记录。该函数的名称用作数据填充器的 CLI 名称。例如，此数据填充程序创建应用程序的默认角色：

```rust
// database/seeders/roles.rs
use laravel::db::seeder;
use laravel::model::row;

use crate::models::Role;

#[seeder]
pub async fn roles() -> laravel::Result<()> {
    let roles = ["admin", "editor", "viewer"].map(|name| row!(Role { name }));

    Role::upsert(roles, [Role::name], [Role::name]).await?;

    Ok(())
}
```

由于`upsert`与`name`匹配角色（假设`name`上有唯一索引），因此重新运行此数据填充程序将不会插入重复的行。

数据填充器在您的应用程序上下文中运行，例如[控制台命令](console.md)，因此`config()`，`laravel::resolve`，并且您的模型都可用：

```rust
let importer = laravel::resolve::<CatalogImporter>().await?;
```

<a name="where-seeders-live"></a>
### 数据填充器目录

新应用将`database/seeders`挂载为`src/lib.rs`中的`seeders`模块：

```rust
// src/lib.rs
#[path = "../database/seeders/mod.rs"]
pub mod seeders;
```

Laravel 会自动发现编译到您的 crate 中的每个`#[seeder]`函数，因此添加新的数据填充器只需要在`database/seeders/mod.rs`中声明其模块。重新导出数据填充器函数，以便其他数据填充器和测试可以调用它：

```rust
// database/seeders/mod.rs
mod posts;
mod roles;

pub use posts::posts;
pub use roles::roles;
```

<a name="using-model-factories"></a>
### 使用模型工厂

手动为数十条记录编写列很快就会变得乏味。您可以在数据填充器内使用[模型工厂](factories.md)来生成真实的测试数据。例如，此数据填充程序创建 10 个用户，每个用户发布了 5 个帖子：

```rust
// database/seeders/posts.rs
use laravel::db::seeder;

use crate::models::{Post, User};

#[seeder]
pub async fn posts() -> laravel::Result<()> {
    User::factory()
        .count(10)
        .has(User::posts, Post::factory().published().count(5))
        .create()
        .await?;

    Ok(())
}
```

当数据填充不需要作为模型实例返回的数千行时，请在工厂上调用[`insert`](factories.md#inserting-many-rows)而不是`create`以批量语句写入行，而不是每条记录插入一次。

<a name="calling-additional-seeders"></a>
### 呼叫额外的数据填充器

随着种子数据的增长，将其拆分为集中的数据填充器函数，并从默认的`database`数据填充器中按顺序调用它们：

```rust
#[seeder(default, without_events)]
pub async fn database() -> laravel::Result<()> {
    roles().await?;
    posts().await?;
    comments().await?;

    Ok(())
}
```

每个数据填充器每次`db:seed`运行最多执行一次，即使多个数据填充器调用它也是如此。这意味着数据填充器可以安全地调用它所依赖的数据填充器，而无需创建重复的记录。例如，`comments`调用`super::posts()`，因此单独运行`db:seed comments`仍然有帖子可供评论：

```rust
// database/seeders/comments.rs
use laravel::db::seeder;

use crate::models::{Comment, Post, User};

#[seeder]
pub async fn comments() -> laravel::Result<()> {
    super::posts().await?;

    let users = User::all().await?;
    let posts = Post::all().await?;

    Comment::factory()
        .count(300)
        .recycle(&users)
        .recycle(&posts)
        .insert()
        .await?;

    Ok(())
}
```

如果您需要一个可重复使用的助手，可以使用不同的参数多次运行，例如创建两个不同规模的团队，请编写常规的`async fn`而不是`#[seeder]`并从您的数据填充器中调用它。

<a name="muting-model-events"></a>
### 禁用模型事件

在数据填充开发数据时，您通常不希望模型事件引发副作用，例如欢迎电子邮件。将`without_events`添加到`#[seeder(without_events)]`会对该数据填充器及其调用的每个数据填充器静音[模型事件](models.md#muting-events)，因此像`Created<User>`这样的监听器将不会运行：

```rust
// database/seeders/users.rs
use laravel::db::seeder;

use crate::models::User;

#[seeder(without_events)]
pub async fn users() -> laravel::Result<()> {
    User::factory().count(50).create().await?;

    Ok(())
}
```

模型钩子仍然执行，因此仍然设置`creating`钩子中填充的字段（例如 slugs）。默认的`database`数据填充器开箱即可启用`without_events`。

<a name="seeders-you-can-run-again"></a>
### 数据填充器可以再次运行

在`email`列的唯一索引上运行默认数据填充器两次失败，因为测试用户已经存在。在本地开发过程中，`migrate:fresh --seed`通过从空数据库开始来避免这种情况。对于您打算在生产中运行的数据填充器，例如添加默认角色的数据填充器，请使用[`first_or_create`](models.md#finding-or-creating-models)、`update_or_create`或`upsert`使其具有幂等性（如上面的`roles`数据填充器）。

当将工厂传递给`first_or_create`时，也将查找列包含在工厂属性中：

```rust
User::first_or_create(
    User::email.eq("test@example.com"),
    create!(User::factory() { name: "Test User", email: "test@example.com" }),
)
.await?;
```

如果不覆盖工厂中的`email`，每次运行都会生成一个随机电子邮件地址并插入重复的用户。

您的应用程序在处理请求之前所依赖的必需参考数据属于[迁移](migrations.md)，因此它在每次部署期间每个数据库运行一次。

<a name="running-seeders"></a>
## 运行数据填充器

运行`db:seed`来执行默认的数据填充器，或者传递数据填充器的名称以仅运行该数据填充器：

```shell
laravel db:seed
laravel db:seed posts
```

`db:seed`打印每个已完成的数据填充器及其执行时间：

```text
◆ roles  2.1ms
◆ posts  118.0ms
◆ comments  41.6ms
◆ database  163.2ms
◆ Database seeded.
```

Laravel 将每个`db:seed`调用包装在单个事务中，因此如果任何数据填充器失败，所有更改都会干净地回滚。在 MySQL 和 MariaDB 上，像`TRUNCATE`或`CREATE TABLE`这样的语句会触发隐式提交，因此在它们之前插入的行将被保留。

如果外键约束使插入顺序变得困难，请将操作包装在[`without_foreign_key_constraints`](schema.md#turning-foreign-key-checks-off)中（在 PostgreSQL 上，这仅适用于用`.deferrable()`定义的外键）。

<a name="seeding-after-migrating"></a>
### 迁移后数据填充

要在一个命令中重建和数据填充开发数据库，请将`--seed`传递到`migrate:fresh`（或`--seeder=posts`以运行特定数据填充器）。 `migrate`命令接受相同的选项：

```shell
laravel migrate:fresh --seed
laravel migrate:fresh --seeder=posts
```

<a name="choosing-a-connection"></a>
### 选择连接

除非您用`--database`指定另一个连接，否则数据填充器会根据您的默认连接运行。当命令运行时，该连接将成为默认连接，因此您的模型和查询会自动瞄准它：

```shell
laravel db:seed --database=reporting
```

<a name="forcing-seeding-production"></a>
### 强制数据填充器在生产中运行

由于数据填充可以修改或覆盖数据，因此生产中会提示`db:seed`确认。传递`--force`即可运行而不提示，例如在部署脚本中：

```shell
./app db:seed roles --force
```

<a name="seeding-in-tests"></a>
## 测试数据填充

要在测试套件中运行数据填充程序（对于单个测试、每个测试之前或每个测试数据库一次），请选中[测试指南中有关数据库数据填充的部分](testing.md#seeding-the-database)。
