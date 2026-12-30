# 模型关联

- [简介](#introduction)
- [声明关系](#declaring-relationships)
    - [一对一与一对多](#has-one-and-has-many)
    - [反向一对多关联](#belongs-to)
    - [多对多关联](#belongs-to-many)
    - [一对多中取一条记录](#has-one-of-many)
    - [远程一对一与远程一对多](#has-many-through)
    - [过滤关系](#filtered-relationships)
- [查询相关模型](#querying-related-models)
- [按相关行过滤](#filtering-by-related-rows)
    - [按相关行数过滤](#filtering-by-the-number-of-related-rows)
- [预加载](#eager-loading)
    - [嵌套预加载](#nested-eager-loading)
    - [限制预加载](#constraining-eager-loads)
    - [计算相关行数](#counting-related-rows)
    - [总和、极值、平均值和存在性](#other-aggregate-functions)
    - [加载到您已有的模型中](#loading-into-models-you-already-have)
    - [读取加载的关系](#reading-loaded-relationships)
- [创建和更新相关模型](#creating-related-models)
- [附加和同步中间表记录](#attaching-and-syncing-join-rows)
- [定义中间表记录模型](#defining-join-row-models)
    - [访问中间表记录属性](#accessing-join-row-attributes)
    - [直接查询中间表记录](#querying-join-rows-directly)
    - [按中间表记录列过滤和排序](#filtering-by-join-row-columns)
    - [编写中间表记录列](#writing-join-row-columns)
- [多态关系](#polymorphic-relationships)
    - [声明多态关系](#declaring-polymorphic-relationships)
    - [加载多态关系](#loading-polymorphic-relationships)
    - [按关系引用的模型进行过滤](#filtering-polymorphic-relationships)
    - [编写多态关系](#writing-polymorphic-relationships)
    - [多对多的多态关系](#many-to-many-polymorphic-relationships)
- [序列化关系](#serializing-relationships)

<a name="introduction"></a>
## 简介

表格通常是相互关联的：一篇博客文章有一个作者和许多评论。关系允许您在[模型](models.md)上声明一次这些连接，然后加载、过滤和创建相关模型，而无需手动编写连接查询。

关系是模型上用`#[belongs_to]`或`#[has_many]`等属性注释的字段。比如这个`Post`属于一个用户，有很多评论：

```rust
// src/models/post.rs
use laravel::model::{BelongsTo, HasMany, model};
use laravel::time::Timestamp;

use crate::models::{Comment, User};

#[model]
pub struct Post {
    pub id: i64,
    pub user_id: i64,
    pub title: String,
    #[default]
    pub votes: i64,
    pub published_at: Option<Timestamp>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[belongs_to]
    pub user: BelongsTo<User>,
    #[has_many]
    pub comments: HasMany<Comment>,
}
```

声明关系后，您可以在查询模型时预先加载它：

```rust
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::models::Post;

pub async fn show(Params(id): Params<i64>) -> laravel::Result<Page> {
    let post = Post::query()
        .with((Post::user, Post::comments))
        .find_or_fail(id)
        .await?;

    Ok(inertia::render("Posts/Show", props! { post }))
}
```

关系永远不会在幕后延迟加载。预先用`with`加载你需要的关系（或者直接通过`post.comments()`等方法查询），从设计上防止意外的N+1查询。

<a name="declaring-relationships"></a>
## 声明关系

使用关系属性及其匹配的包装类型来注释模型字段（例如`#[belongs_to]`与`BelongsTo<User>`或`#[has_many]`与`HasMany<Comment>`）。关系字段不是数据库列，查询默认返回未加载的关系字段，直到您通过[预加载](#eager-loading)请求它们。

<a name="has-one-and-has-many"></a>
### 一对一与一对多

`#[has_many]`关系将父模型连接到任意数量的子记录。例如，某个用户有很多帖子，每个帖子的`user_id`列存储该用户的主键。默认情况下，Laravel 希望子表上的外键与父结构体的蛇形名称加上`_id`（`User`对应`user_id`，`BlogPost`对应`blog_post_id`）：

```rust
// src/models/user.rs
use laravel::auth::Authenticatable;
use laravel::model::{HasMany, model};

use crate::models::Post;

#[model]
#[derive(Authenticatable)]
pub struct User {
    pub id: i64,
    pub name: String,
    pub email: String,
    // Other fields...

    #[has_many]
    pub posts: HasMany<Post>,
}
```

当每个父级最多存在一个相关行时，`#[has_one]`关系遵循相同的命名约定，例如带有`user_id`列的`Profile`。当记录可能不存在时，将目标类型包裹在`Option`（`HasOne<Option<Profile>>`）中，因为如果找不到配置文件，则加载非可选`HasOne<Profile>`会失败：

```rust
#[has_one]
pub profile: HasOne<Option<Profile>>,
```

如果外键或父键使用非默认列名，则用`foreign_key`和`local_key`覆盖它们。例如，这会匹配`author_email`列等于用户的`email`列的帖子：

```rust
#[has_many(foreign_key = "author_email", local_key = "email")]
pub authored_posts: HasMany<Post>,
```

<a name="belongs-to"></a>
### 反向一对多关联

`#[belongs_to]`关系是`#[has_one]`和`#[has_many]`的逆关系，将当前模型上的外键列链接到另一个模型的主键。按照惯例，Laravel 在字段名称后附加`_id`，因此`user`变为`user_id`：

```rust
use laravel::model::{BelongsTo, model};

use crate::models::User;

#[model]
pub struct Post {
    pub id: i64,
    pub user_id: i64,
    pub editor_id: Option<i64>,

    #[belongs_to]
    pub user: BelongsTo<User>,
    #[belongs_to]
    pub editor: BelongsTo<Option<User>>,
}
```

每当外键可为空（如上面的`editor_id`）或引用的记录可能不存在时，请使用`BelongsTo<Option<User>>`，因为如果父行丢失，预加载非可选的`BelongsTo<User>`会返回错误。

如果您的表使用非标准列名称，请明确指定它们。 `foreign_key`为本模型上的列，`owner_key`为相关模型上的引用列。这里，`author`将帖子的`author_email`列与用户的`email`列相匹配：

```rust
#[belongs_to(foreign_key = "author_email", owner_key = "email")]
pub author: BelongsTo<User>,
```

<a name="belongs-to-many"></a>
### 多对多关联

多对多关系通过中间连接表在两个方向上连接模型。例如，一个帖子可能有很多标签，每个标签可能多对多关联帖子：

```rust
// src/models/post.rs
use laravel::model::{BelongsToMany, model};

use crate::models::Tag;

#[model]
pub struct Post {
    pub id: i64,
    // ...

    #[belongs_to_many]
    pub tags: BelongsToMany<Tag>,
}
```

```rust
// src/models/tag.rs
use laravel::model::model;

#[model]
pub struct Tag {
    pub id: i64,
    pub name: String,
}
```

默认情况下，Laravel 通过使用下划线按字母顺序连接两个模型的蛇形名称来确定连接表名称（因此`Post`和`Tag`使用`post_tag`），并期望以每个模型命名的外键列加上`_id`（`post_id`和`tag_id`）。

在[迁移](migrations.md)中创建连接表，在一对外键上添加唯一索引，这样同一个标签就不能被附加到一个帖子上两次：

```rust
// database/migrations/2026_11_07_120000_create_post_tag_table.rs
use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("post_tag", |table| {
            table.foreign_id("post_id").constrained().cascade_on_delete();
            table.foreign_id("tag_id").constrained().cascade_on_delete();

            table.unique(["post_id", "tag_id"]);
        })
        .await
}
```

要自定义连接表或列名称，请将它们作为属性参数传递：

```rust
#[belongs_to_many(
    table = "role_user",
    foreign_join_key = "member_id",
    related_join_key = "role_id",
)]
pub roles: BelongsToMany<Role>,
```

<a name="has-one-of-many"></a>
### 一对多中取一条记录

当模型具有许多相关行时，您通常需要轻松访问单个重要记录，例如用户最近的订单。在`#[has_many]`关系旁边声明`#[has_one(latest_of_many)]`关系：

```rust
// src/models/user.rs
use laravel::model::{HasMany, HasOne, model};

use crate::models::Order;

#[model]
pub struct User {
    pub id: i64,
    // ...

    #[has_many]
    pub orders: HasMany<Order>,
    #[has_one(latest_of_many)]
    pub latest_order: HasOne<Option<Order>>,
}
```

`latest_of_many`选择主键最大的顺序，`oldest_of_many`选择最小的主键。除非保证每个用户都有订单，否则将该字段声明为`HasOne<Option<Order>>`。

要按时间戳或其他列而不是主键排序，请将列传递给`latest_of_many`或`oldest_of_many`：

```rust
#[has_one(latest_of_many = Order::placed_at)]
pub latest_order: HasOne<Option<Order>>,
```

要按列的最大或最小值选择记录，例如用户按价格最大的订单，请使用`of_many`和`max`或`min`：

```rust
#[has_one(of_many(Order::price, max))]
pub largest_order: HasOne<Option<Order>>,
```

`max`和`latest_of_many`的较大主键以及`min`和`oldest_of_many`的较小主键将打破平局。排除排序列为`NULL`的行。 `#[morph_one]`和`#[has_one_through]`接受相同的选项，例如`#[morph_one(Image::imageable, latest_of_many)]`。

多对一关系就像任何其他`#[has_one]`与`with`、`with_count`和`has_where`一样。条件专门应用于单个选定的行，因此此查询查找最新订单处于待处理状态的用户，而不是具有任何待处理订单的用户：

```rust
use crate::models::{Order, User};

let waiting = User::query()
    .has_where(User::latest_order, Order::status.eq("pending"))
    .with(User::latest_order)
    .get()
    .await?;
```

[受约束的预加载](#constraining-eager-loads)在选择行后也适用：`User::latest_order.query(|orders| orders.filter(..))`首先选择最新的订单，只有满足过滤器时才加载它。如果您想要匹配条件的行中的最新订单（例如最新支付的订单），请在关系属性上声明[`filter`](#filtered-relationships)，以便过滤器在选择之前运行。

<a name="has-many-through"></a>
### 远程一对一与远程一对多

直通关系通过中间模型到达遥远的行。例如，假设一个项目有多个环境，每个环境有多个部署。即使`deployments`不直接引用`projects`，项目也可以通过其环境查询其所有部署：

```rust
// src/models/project.rs
use laravel::model::{HasMany, HasManyThrough, model};

use crate::models::{Deployment, Environment};

#[model]
pub struct Project {
    pub id: i64,
    pub name: String,

    #[has_many]
    pub environments: HasMany<Environment>,
    #[has_many_through(Project::environments, Environment::deployments)]
    pub deployments: HasManyThrough<Deployment>,
}
```

```rust
// src/models/environment.rs
use laravel::model::{HasMany, model};

use crate::models::Deployment;

#[model]
pub struct Environment {
    pub id: i64,
    pub project_id: i64,
    pub name: String,

    #[has_many]
    pub deployments: HasMany<Deployment>,
}
```

`#[has_many_through]`引用两个现有关系：父模型与中间模型的关系，其次是中间模型与目标模型的关系。两个步骤都可以是`#[has_one]`、`#[has_many]`、`#[morph_one]`或`#[morph_many]`（不包括[一对多中取一条记录](#has-one-of-many)关系）。由于键是从这两个关系继承的，因此属性不采用任何键选项。

当最多存在一个相关行时，`#[has_one_through]`遵循相同的模式，例如通过机械师的汽车到达汽车的所有者：

```rust
#[has_one]
pub car: HasOne<Option<Car>>,
#[has_one_through(Mechanic::car, Car::owner)]
pub car_owner: HasOneThrough<Option<Owner>>,
```

要通过中间模型选择多行之一，例如项目在所有环境中的最新部署，请将[`latest_of_many`](#has-one-of-many)选项直接放在`#[has_one_through]`上，而不是在第二步中引用`latest_of_many`关系：

```rust
#[has_one_through(
    Project::environments,
    Environment::deployments,
    latest_of_many,
)]
pub latest_deployment: HasOneThrough<Option<Deployment>>,
```

A 通过关系查询和预加载，如`#[has_many]`或`#[has_one]`：`project.deployments`读取加载的部署，`project.deployments()`构建查询，`Project::deployments`与`with`、`has`和`with_count`配合使用。由于查询会连接中间表，因此您还可以对其列进行过滤（例如，仅获取生产环境中的部署）：

```rust
let deployments = project
    .deployments()
    .filter(Environment::name.eq("production"))
    .get()
    .await?;
```

直通关系是只读的，因为它无法确定哪个中间环境应拥有新部署。相反，通过其环境创建部署，例如`create!(environment.deployments() { .. })`。在插入任何内容之前尝试通过`project.deployments()`创建失败，并返回命名`Environment::deployments`的错误。

<a name="filtered-relationships"></a>
### 过滤关系

有时，您需要一个仅公开相关行子集的命名关系，例如用户发布的帖子或管理角色。将`filter`条件与未过滤的关系一起传递给关系属性：

```rust
// src/models/user.rs
use laravel::model::{HasMany, model};

use crate::models::Post;

#[model]
pub struct User {
    pub id: i64,
    // ...

    #[has_many]
    pub posts: HasMany<Post>,
    #[has_many(filter = !Post::published_at.is_null())]
    pub published_posts: HasMany<Post>,
}
```

过滤关系的行为类似于任何`#[has_many]`：`user.published_posts()`、`with`、`with_count`、`has`、`has_where`和`doesnt_have_where`都自动将自身限制为匹配行。例如，此查询检索至少有一篇已发布帖子的每个用户以及这些已发布帖子：

```rust
use crate::models::User;

let authors = User::query()
    .has(User::published_posts)
    .with(User::published_posts)
    .get()
    .await?;
```

`filter`表达式使用与`query().filter(...)`中一样的类型化列，因此列名和值类型在编译时进行验证。您可以将条件与`&`组合起来，或者调用[范围](models.md#scopes)，例如`filter = Post::published()`。除`#[morph_to]`之外的所有关系属性都支持`filter`。

#### 过滤中间表记录列

`#[belongs_to_many]`上、`filter`上也可以约束[中间表记录](#defining-join-row-models)上的列。例如，此关系仅返回用户的`role_user`成员资格具有`level = "admin"`的角色：

```rust
#[belongs_to_many(filter = Membership::level.eq("admin"))]
pub admin_roles: BelongsToMany<Role, Membership>,
```

#### 通过过滤关系创建和更新

当您通过过滤关系创建记录时，Laravel 会自动填充任何受`eq`约束的列，以便插入的行满足过滤器：

```rust
use laravel::model::create;

// Automatically sets `approved` to `true`...
let comment = create!(post.approved_comments() { body: "Thanks!" }).await?;

// Automatically sets `level` to `"admin"` on the join row...
user.admin_roles().attach(&role).await?;
```

非等式过滤器（例如`!Post::published_at.is_null()`）不会自动填充，因此通过`user.published_posts()`创建的帖子仍然是草稿，除非您自己设置`published_at`。

在过滤的`#[belongs_to_many]`关系上，写入方法（`detach`、`sync`、`toggle`和`update_join_row`）仅影响与过滤器匹配的中间表记录，而其他角色保持不变：

```rust
// Replaces only the user's admin roles, leaving non-admin roles intact...
user.admin_roles().sync(&input.role_ids).await?;
```

由于用户每个角色只有一个`role_user`行，因此对用户已在另一级别拥有的角色调用`attach`会违反唯一索引。要提升现有成员资格，请通过未过滤的关系更新中间表记录：

```rust
use laravel::model::joined;

user.roles()
    .update_join_row(&role, joined!(Membership { level: "admin" }))
    .await?;
```

#### 将过滤器与其他关系相结合

您可以将`filter`与[一对多中取一条记录](#has-one-of-many)和[通过关系](#has-many-through)组合起来：

```rust
// Selects the latest published post...
#[has_one(latest_of_many, filter = !Post::published_at.is_null())]
pub latest_published_post: HasOne<Option<Post>>,

// Fetches comments only on the user's published posts...
#[has_many_through(User::published_posts, Post::comments)]
pub published_comments: HasManyThrough<Comment>,
```

[嵌套路由绑定](models.md#nested-models)通过过滤关系限定范围也仅解析匹配的行。

<a name="querying-related-models"></a>
## 查询相关模型

将关系作为方法调用会返回范围已限定为该父模型的查询构建器。例如，`user.posts()`返回仅限于该用户帖子的`db::Builder<Post>`，支持每个[查询生成器](queries.md)子句。此处理函数返回登录用户的草稿，最新的在前：

```rust
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn drafts(
    Authenticated(user): Authenticated<User>,
) -> laravel::Result<Json<Vec<Post>>> {
    let drafts = user
        .posts()
        .filter(Post::published_at.is_null())
        .order_by(Post::created_at.desc())
        .get()
        .await?;

    Ok(Json(drafts))
}
```

计算和删除相关行遵循相同的模式：

```rust
let count = user.posts().count().await?;

user.posts().filter(Post::votes.lt(-10)).delete().await?;
```

由于 Laravel 将每个`filter`调用括在自己的括号中，因此将条件与`|`组合仍然会限制结果为该用户的帖子：`user.posts().filter(Post::votes.gt(100) | Post::title.eq("Hello"))`永远不会匹配其他用户的帖子。

在`#[belongs_to_many]`关系上，该方法返回`model::ManyToMany`，它公开[连接表写入](#attaching-and-syncing-join-rows)以及`get()`和`count()`等快捷方式。要链接附加查询子句，例如`filter`或`order_by`，请先调用`query()`：

```rust
let post = Post::find_or_fail(1).await?;

let tags = post.tags().query().order_by(Tag::name).get().await?;
```

<a name="filtering-by-related-rows"></a>
## 按相关行过滤

您可以使用`has`、`has_where`、`doesnt_have`和`doesnt_have_where`根据是否存在相关记录来过滤模型查询：

```rust
use crate::models::{Post, User};

let authors = User::query()
    .has(User::posts)
    .get()
    .await?;

let popular = User::query()
    .has_where(User::posts, Post::votes.gt(10))
    .get()
    .await?;

let lurkers = User::query()
    .doesnt_have(User::posts)
    .get()
    .await?;

let unrecognized = User::query()
    .doesnt_have_where(User::posts, Post::votes.gt(10))
    .get()
    .await?;
```

`User::posts.exists()`产生与可组合的`db::Condition`相同的检查，允许您将其与`|`、`&`和`!`组合或将其嵌套在`has_where`内。例如，这些查询查找拥有帖子或`@laravel.com`地址的用户，以及至少拥有一篇带有评论的帖子的用户：

```rust
let users = User::query()
    .filter(User::posts.exists() | User::email.ends_with("@laravel.com"))
    .get()
    .await?;

let commented = User::query()
    .has_where(User::posts, Post::comments.exists())
    .get()
    .await?;
```

`exists_where`构建`has_where`的条件形式，因此您可以将其与`|`或其他过滤器组合。例如，这会查找帖子超过 10 票或地址为`@laravel.com`的用户：

```rust
let users = User::query()
    .filter(
        User::posts.exists_where(Post::votes.gt(10))
            | User::email.ends_with("@laravel.com"),
    )
    .get()
    .await?;
```

<a name="filtering-by-the-number-of-related-rows"></a>
### 按相关行数过滤

当检查至少一个相关行还不够时（例如列出具有三个或更多帖子的作者的排行榜），请使用`User::posts.count()`并将其与数字进行比较：

```rust
use crate::models::{Post, User};

let prolific = User::query()
    .filter(User::posts.count().ge(3))
    .get()
    .await?;
```

若只想统计符合条件的关联记录，请使用`count_where`。例如，下面的查询找出至少发表过三篇得票数超过 10 的帖子的用户：

```rust
let popular = User::query()
    .filter(User::posts.count_where(Post::votes.gt(10)).ge(3))
    .get()
    .await?;
```

计数比较会返回标准的`db::Condition`，可以用`|`组合这些条件，也可以将条件嵌套在`has_where`中。下面分别查询恰好发表过一篇帖子或邮箱地址属于`@laravel.com`的用户，以及至少有一篇帖子收到五条及以上评论的用户：

```rust
let users = User::query()
    .filter(User::posts.count().eq(1) | User::email.ends_with("@laravel.com"))
    .get()
    .await?;

let discussed = User::query()
    .has_where(User::posts, Post::comments.count().ge(5))
    .get()
    .await?;
```

您还可以将关系计数传递给`order_by`，以根据模型拥有的相关记录数量对模型进行排序。例如，这会检索帖子最多的十个用户：

```rust
let busiest = User::query()
    .order_by(User::posts.count().desc())
    .limit(10)
    .get()
    .await?;
```

关系计数支持整数`eq`、`ne`、`lt`、`le`、`gt`、`ge`、`between`。

<a name="eager-loading"></a>
## 预加载

假设您在每个作者的名字旁边列出了 25 个帖子。在循环内查询每个帖子的作者将运行 26 个查询：一个针对帖子，一个针对每个作者。预加载将其减少为两个查询。将关系传递给`with`以将其加载到查询返回的每个模型中：

```rust
use crate::models::Post;

let posts = Post::query().with(Post::user).get().await?;

for post in &posts {
    println!("{} by {}", post.title, post.user.name);
}
```

Laravel 首先运行`posts`查询，然后运行单个查询来获取所有引用的用户并填充每个帖子的`user`字段。要立即加载多个关系，请将它们作为元组传递（每个关系运行一个查询）：

```rust
let posts = Post::query()
    .with((Post::user, Post::comments))
    .get()
    .await?;
```

<a name="nested-eager-loading"></a>
### 嵌套预加载

为了热切加载相关模型的关系，将`with`链接到关系描述符上。例如，这会加载每个用户的帖子以及每个帖子的评论和标签：

```rust
use crate::models::{Post, User};

let users = User::query()
    .with(User::posts.with((Post::comments, Post::tags)))
    .get()
    .await?;
```

<a name="constraining-eager-loads"></a>
### 限制预加载

要过滤、排序或限制在预加载期间获取的相关记录，请将闭包传递给关系的`query`方法。例如，这会加载每个用户最近发布的三个帖子：

```rust
use crate::models::{Post, User};

let users = User::query()
    .with(User::posts.query(|posts| {
        posts
            .filter(!Post::published_at.is_null())
            .order_by(Post::published_at.desc())
            .limit(3)
    }))
    .get()
    .await?;
```

预加载中的`limit`和`offset`适用于每个父记录而不是全局，因此每个用户最多会收到三个帖子。限制预加载时始终包含`order_by`，以便选择具有确定性。

您可以按任一顺序链接`with`和`query`，并在多个级别嵌套约束。例如，这会加载每个用户最近发布的三个帖子以及这些帖子上已批准的评论：

```rust
use crate::models::{Comment, Post, User};

let users = User::query()
    .with(
        User::posts
            .query(|posts| {
                posts
                    .filter(!Post::published_at.is_null())
                    .order_by(Post::published_at.desc())
                    .limit(3)
            })
            .with(Post::comments.query(|comments| {
                comments.filter(Comment::approved.eq(true))
            })),
    )
    .get()
    .await?;
```

<a name="counting-related-rows"></a>
### 计算相关行数

要检索相关记录的数量而不加载记录本身，请在查询上调用`with_count`并在关系字段上使用`count()`读取结果：

```rust
use crate::models::Post;

let posts = Post::query().with_count(Post::comments).get().await?;

for post in &posts {
    println!("{} has {} comments", post.title, post.comments.count());
}
```

传递约束关系以仅计算相关行的子集。例如，这会计算每个帖子的批准评论：

```rust
use crate::models::{Comment, Post};

let posts = Post::query()
    .with_count(Post::comments.query(|comments| {
        comments.filter(Comment::approved.eq(true))
    }))
    .get()
    .await?;
```

<a name="other-aggregate-functions"></a>
### 总和、极值、平均值和存在性

除了计数之外，Laravel 还可以计算相关模型列的总和、平均值、最小值和最大值，而无需加载相关行。例如，作者目录可以通过调用`with_sum`、`with_max`、`with_min`或`with_avg`并从关系字段上的匹配方法读取值来获取每个用户的总帖子投票和最近发布时间戳：

```rust
use laravel::time::Timestamp;

use crate::models::{Post, User};

let users = User::query()
    .with_sum(User::posts, Post::votes)
    .with_max(User::posts, Post::published_at)
    .get()
    .await?;

for user in &users {
    let votes: i64 = user.posts.sum(Post::votes);
    let latest: Option<Timestamp> = user.posts.max(Post::published_at);
}
```

返回类型取决于聚合和列类型：

| 方法 | 列 | 返回类型 |
| --- | --- | --- |
| `sum(column)` | 数字列 | `i64`为整数，`f64`为浮点数，`Decimal`为小数（不存在相关行时为`0`） |
| `avg(column)` | 数字列 | `Option<f64>` |
| `max(column)`, `min(column)` | 数字、文本、日期和时间 | `Option<T>`为柱内类型 |

使用`with_exists`检查是否存在相关行，并通过`exists()`读取布尔值。与`with_count`一样，它接受单个关系或元组：

```rust
let users = User::query()
    .with_exists((User::posts, User::profile))
    .get()
    .await?;

let writers = users
    .iter()
    .filter(|user| user.posts.exists())
    .count();
```

约束关系适用于每种聚合方法，您还可以聚合[中间表记录列](#defining-join-row-models)，例如`with_max(User::roles, Membership::expires_at)`。单个关系字段可以同时存储多个计算聚合（例如，`with_count(User::posts)`和`with_sum(User::posts, Post::votes)`）。

由于模型查询会水化模型的每一列，因此它们不会公开`select`或`add_select`。这些关系聚合方法涵盖了大多数摘要视图；对于任意自定义投影，将[`db::table`](queries.md#retrieving-rows)查询到派生`db::FromRow`的结构中。

<a name="loading-into-models-you-already-have"></a>
### 加载到您已有的模型中

当你已经持有一个模型（例如通过[路由模型绑定](models.md#route-model-binding)注入的模型）或`Vec`个模型时，使用`with`接受的任何关系或元组调用`load`：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::{Post, User};

pub async fn show(mut user: User) -> laravel::Result<Page> {
    user.load(User::posts.with(Post::comments)).await?;

    Ok(inertia::render("Users/Show", props! { user }))
}
```

```rust
let mut users = User::all().await?;

users.load((User::posts, User::profile)).await?;
```

也可以用`.query(..)`来约束`load`，如[受约束的预加载](#constraining-eager-loads)所示：

```rust
user.load(User::posts.query(|posts| {
    posts
        .filter(Post::published_at.is_not_null())
        .order_by(Post::published_at.desc())
        .limit(5)
}))
.await?;
```

`load`始终执行其查询并替换任何先前加载的值。当某些模型可能已经加载了关系时，请使用`load_missing`代替。例如，如果一个助手渲染带有作者的帖子，并且一些调用者已经预加载了`Post::user`、`load_missing`，则仅查询缺少的作者，并在每个帖子已经有一个作者时完全跳过查询：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::Post;

pub async fn render_feed(mut posts: Vec<Post>) -> laravel::Result<Page> {
    posts.load_missing(Post::user).await?;

    Ok(inertia::render("Posts/Feed", props! { posts }))
}
```

嵌套关系还会跳过每个级别上已加载的关系。这会为尚未加载的用户加载帖子，然后加载每个缺少它们的帖子的评论，包括已加载的帖子：

```rust
users.load_missing(User::posts.with(Post::comments)).await?;
```

#### 加载计数和聚合

`load_count`对您已持有的模型上的相关行进行计数，镜像查询中的`with_count`。 `load_exists`、`load_sum`、`load_max`、`load_min`和`load_avg`也适用于单个模型和`Vec`切片。此处理函数显示来自路由模型绑定的用户及其帖子计数和总票数：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::{Post, User};

pub async fn show(mut user: User) -> laravel::Result<Page> {
    user.load_count(User::posts).await?;
    user.load_sum(User::posts, Post::votes).await?;

    Ok(inertia::render("Users/Show", props! { user }))
}
```

您还可以在已加载的关系字段上调用这些加载器，例如在加载用户的帖子后计算每个帖子的评论：

```rust
user.load(User::posts).await?;
user.posts.load_count(Post::comments).await?;
```

从[`with_count`](#counting-related-rows)开始计数并不会将关系本身标记为已加载，因此`load_missing`仍会加载相关模型。传递给`load_missing`的约束仅适用于尚未加载关系的模型；已经保存加载记录的模型将保持它们不变，除非您调用`load`。

<a name="reading-loaded-relationships"></a>
### 读取加载的关系

加载后，关系字段直接取消引用其基础值（`User`代表`BelongsTo<User>`，`&[Comment]`代表`HasMany<Comment>`）：

```rust
let post = Post::query().with((Post::user, Post::comments)).find_or_fail(1).await?;

let author = &post.user.name;
let count = post.comments.len();

for comment in &post.comments {
    // ...
}
```

访问尚未加载的关系会出现panic，并显示一条消息，指出缺少的预加载：

```text
Post::comments isn't loaded; add `.with(Post::comments)` to the query
```

当关系可能已加载或未加载时，检查`is_loaded()`或使用`try_loaded()`安全地读取它，这会返回`Option<&T>`而不会惊慌：

```rust
if post.user.is_loaded() {
    println!("Author: {}", post.user.name);
}

if let Some(comments) = post.comments.try_loaded() {
    println!("{} comments loaded", comments.len());
}
```

如果您加载了关系而不是调用`with_count`或`with_exists`，则`post.comments.count()`和`post.comments.exists()`仍然可以通过检查加载的记录来工作。读取未请求的任何其他聚合（例如`sum`、`max`、`min`或`avg`）会因确切的添加调用而发生panic，例如``add `.with_max(User::posts, Post::votes)` to the query``。

<a name="creating-related-models"></a>
## 创建和更新相关模型

要插入属于现有父记录的子记录，请将父记录的关系查询传递给`create!`。 Laravel 自动填充外键 (`post_id`)：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn store(
    post: Post,
    Authenticated(user): Authenticated<User>,
) -> laravel::Result<Redirect> {
    create!(post.comments() { body: "First!", user: &user }).await?;

    Ok(Redirect::back())
}
```

关系创建还接受[填充结构](models.md#fill-structs)（`create!(post.comments() { ..input })`）或记录列表：

```rust
let comments = create!([
    post.comments() { body: "One", user: &user },
    post.comments() { body: "Two", user: &user },
])
.await?;
```

在`#[belongs_to_many]`关系上，`create!`在连接表中插入新的相关模型及其链接行：

```rust
let tag = create!(post.tags() { name: "Rust" }).await?;
```

当您需要动态构建插入时，调用`post.comments().create()`来预填充创建构建器，或调用`create_many`来插入构建器列表或在一个事务中填充结构：

```rust
let comment = post
    .comments()
    .create()
    .body("Nice post!")
    .user(&user)
    .await?;

let tags = post
    .tags()
    .create_many([
        Tag::create().name("Rust"),
        Tag::create().name("Laravel"),
    ])
    .await?;
```

您还可以通过嵌套关系字段的结构文字，在单个`create!`调用中插入父级及其相关模型。所有插入都在一个事务中运行，并将关系存储在内存中：

```rust
let post = create!(Post {
    title: "Hello",
    user: User {
        name: "Abigail",
        email: "abigail@laravel.com",
        password: "secret",
    },
})
.await?;
```

要了解有关嵌套和批量创建的更多信息，请查看[一起创建相关模型](models.md#creating-related-models-together)。

要将`#[belongs_to]`关系重新分配给不同的父模型（例如将帖子转移给另一位作者），请在`update!`内分配新的父模型：

```rust
use laravel::model::update;

update!(post { user: &user }).await?;
```

Laravel 更新数据库中的`user_id`并刷新内存中的`post.user`，这样您就可以立即读取它，而无需再次查询。

<a name="attaching-and-syncing-join-rows"></a>
## 附加和同步中间表记录

与外键直接位于子表上的一对多关系不同，多对多关系将其链接存储在中间连接表中（例如连接`posts`和`tags`的`post_tag`）。 Laravel 不需要手动在连接表中插入和删除行，而是直接在`#[belongs_to_many]`关系上提供辅助方法，用于附加、分离、同步、切换和更新中间表记录。

要将一个或多个相关记录链接到模型，请将模型、主键或数组`Vec`或其中之一的切片传递给`attach`：

```rust
post.tags().attach(&rust).await?;
post.tags().attach([&rust, &release]).await?;
post.tags().attach([1, 2]).await?;
```

要从连接表中删除链接而不删除相关模型本身，请调用`detach`。它接受与`attach`相同的参数并返回删除的中间表记录数：

```rust
post.tags().detach(&release).await?;
post.tags().detach([1, 2]).await?;
```

当表单提交模型应有的完整相关记录集时，例如编辑帖子时选择的标签，请使用`sync`。它附加任何尚未链接的 ID，并分离列表中省略的任何现有链接：

```rust
use laravel::prelude::*;

use crate::models::Post;

#[laravel::input]
#[validate(anyone)]
pub struct PostTags {
    pub tag_ids: Vec<i64>,
}

pub async fn update(post: Post, Valid(input): Valid<PostTags>) -> laravel::Result<Redirect> {
    post.tags().sync(&input.tag_ids).await?;

    Ok(Redirect::back())
}
```

如果你想翻转一组记录的链接状态，分离当前链接的任何记录并附加任何未链接的记录，请调用`toggle`：

```rust
post.tags().toggle([&rust, &release]).await?;
```

`sync`和`toggle`都返回一个`model::SyncChanges`结构体，其中列出了`attached`、`detached`和`updated`键：

```rust
let changes = post.tags().sync([2, 3]).await?;

if !changes.attached.is_empty() {
    // Notify followers of the new tags...
}
```

要在链接行时在中间表记录上设置额外的列，请将每个模型或键与`db::values!`配对。 `attach`和`toggle`在新插入的行上写入这些列，而`sync`也在每个保留的行上更新它们：

```rust
use laravel::db;

post.tags()
    .attach((&rust, db::values! { pinned: true }))
    .await?;

post.tags()
    .sync([
        (&release, db::values! { pinned: true }),
        (&rust, db::values! { pinned: false }),
    ])
    .await?;
```

要更新现有中间表记录上的额外列而不附加或分离任何记录，请调用`update_join_row`：

```rust
post.tags()
    .update_join_row(&rust, db::values! { pinned: true })
    .await?;
```

要读回这些列和相关模型并让编译器检查它们的名称和类型，请在[中间表记录](#defining-join-row-models)中描述它们。

<a name="defining-join-row-models"></a>
## 定义中间表记录模型

连接表通常包含两个以上的外键。例如，用户的角色可以通过`role_user`上的`expires_at`列到期。要读取相关模型旁边的额外连接列，请定义一个用`#[join_row]`注释的结构，其中包含每列的字段：

```rust
// src/models/membership.rs
use laravel::model::join_row;
use laravel::time::Timestamp;

#[join_row(table = "role_user")]
pub struct Membership {
    pub level: String,
    pub expires_at: Option<Timestamp>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}
```

仅列出您关心的连接表列。按照约定，表名是蛇形结构体名称（如`role_user`代表`RoleUser`）；使用`#[join_row(table = "..")]`指定不同的表名。字段类型`#[column("..")]`、`#[default]`和`created_at`/`updated_at`时间戳的工作方式与模型字段类似，`#[join_row]`自动派生`Clone`、`Debug`和`Serialize`，因此连接属性[在`join`键下序列化](#serializing-relationships)。

在模型上定义关系时，将 join-row 结构体作为关系两侧的第二个类型参数传递（关系自动从中间表记录继承表名称）：

```rust
// src/models/user.rs
use laravel::model::{BelongsToMany, model};

use crate::models::{Membership, Role};

#[model]
pub struct User {
    pub id: i64,
    // ...

    #[belongs_to_many]
    pub roles: BelongsToMany<Role, Membership>,
}
```

```rust
// src/models/role.rs
#[model]
pub struct Role {
    pub id: i64,
    pub name: String,

    #[belongs_to_many]
    pub users: BelongsToMany<User, Membership>,
}
```

<a name="accessing-join-row-attributes"></a>
### 访问中间表记录属性

预加载将`user.roles`的每个项目填充为`model::Joined<Role, Membership>`，这取消引用`Role`并公开`.join`上的连接表属性：

```rust
pub async fn show(mut user: User) -> laravel::Result<Page> {
    user.load(User::roles).await?;

    let admin_until = user
        .roles
        .iter()
        .find(|role| role.name == "admin")
        .and_then(|role| role.join.expires_at);

    Ok(inertia::render("Users/Show", props! { user, admin_until }))
}
```

因为`Joined<Role, Membership>`取消引用`Role`，所以角色字段和方法直接对其起作用，`&Joined<Role, Membership>`传递到任何需要`&Role`的地方，并且关系写入直接接受它：

```rust
let role = &user.roles[0];

println!("{} ({})", role.name, role.join.level);

audit_role(role); // accepts `&Role`

user.roles().detach(role).await?;
```

<a name="querying-join-rows-directly"></a>
### 直接查询中间表记录

要查询用户的角色及其中间表记录而不将其填充到`user`上（例如，对长列表进行分页时），请在关系上调用`joined()`，用`query`链接可选子句，并以`get`、`first`、`paginate`、`simple_paginate`或`cursor`结束。例如，此查询一次对用户的角色 15 个进行分页，按创建每个成员资格的时间排序，并返回每个`Role`与其`Membership`中间表记录配对：

```rust
let roles = user
    .roles()
    .joined()
    .query(|roles| roles.order_by(Membership::created_at.desc()))
    .paginate(15)
    .await?;
```

`find`和`find_or_fail`通过主键获取单个附加模型及其中间表记录，如果记录未链接，则`find`返回`None`：

```rust
let expires_at = user
    .roles()
    .joined()
    .find(2)
    .await?
    .and_then(|role| role.join.expires_at);
```

直接调用`user.roles().get()`继续返回没有中间表记录的普通`Role`模型。

<a name="filtering-by-join-row-columns"></a>
### 按中间表记录列过滤和排序

`#[join_row]`生成类型化列常量（例如`Membership::expires_at`），该常量适用于连接连接表的任何查询：关系查询、约束预加载、`has_where`、`doesnt_have_where`和`with_count`。您可以直接在中间表记录结构上定义可重用的查询范围和实例方法：

```rust
use laravel::db::Condition;

impl Membership {
    /// Memberships that haven't expired...
    pub fn current() -> Condition {
        Membership::expires_at.is_null() | Membership::expires_at.gt(laravel::now())
    }

    /// Whether this membership hasn't expired...
    pub fn is_current(&self) -> bool {
        self.expires_at
            .is_none_or(|expires_at| expires_at > laravel::now().timestamp())
    }
}

// Load the user's active roles, newest first...
let user = User::query()
    .with(User::roles.query(|roles| {
        roles
            .filter(Membership::current())
            .order_by(Membership::created_at.desc())
    }))
    .find_or_fail(1)
    .await?;

// Find users with an active admin role...
let admins = User::query()
    .has_where(User::roles, Role::name.eq("admin") & Membership::current())
    .get()
    .await?;

// Find users with no active roles...
let lapsed = User::query()
    .doesnt_have_where(User::roles, Membership::current())
    .get()
    .await?;
```

一旦`user.roles`被加载，`is_current`可以让你过滤内存中过期的角色：

```rust
let expired: Vec<&str> = user
    .roles
    .iter()
    .filter(|role| !role.join.is_current())
    .map(|role| role.name.as_str())
    .collect();
```

要检查用户是否拥有活动角色而不加载其所有角色（例如在授权策略内），请过滤关系查询并调用`exists`：

```rust
let is_admin = user
    .roles()
    .query()
    .filter(Role::name.eq("admin") & Membership::current())
    .exists()
    .await?;
```

`latest`、`oldest`、`pluck`和`value`也接受中间表记录列：

```rust
let newest: Vec<String> = user
    .roles()
    .query()
    .latest(Membership::created_at)
    .pluck(Role::name)
    .await?;
```

<a name="writing-join-row-columns"></a>
### 编写中间表记录列

要通过编译时类型检查填充`attach`、`sync`、`toggle`或`update_join_row`中的连接表列，请将每个相关模型与`joined!`配对。标准Rust字段速记在这里也适用：

```rust
use laravel::model::joined;
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct GrantRole {
    pub level: String,
}

pub async fn grant(
    user: User,
    role: Role,
    Valid(GrantRole { level }): Valid<GrantRole>,
) -> laravel::Result<Redirect> {
    user.roles()
        .attach((
            &role,
            joined!(Membership {
                level,
                expires_at: laravel::now().plus(30.days()),
            }),
        ))
        .await?;

    Ok(Redirect::back())
}
```

#### 同步和更新中间表记录

将一个对的数组传递给`sync`，或者将相关模型和`joined!`值传递给`update_join_row`：

```rust
user.roles()
    .sync([
        (1, joined!(Membership { level: "owner", expires_at: None })),
        (
            2,
            joined!(Membership {
                level: "member",
                expires_at: laravel::now().plus(7.days()),
            }),
        ),
    ])
    .await?;

user.roles()
    .update_join_row(&role, joined!(Membership { expires_at: None }))
    .await?;
```

当将动态角色列表与中间表记录值同步时，将这些对收集到`Vec`中，然后再将它们传递给`sync`：

```rust
let memberships: Vec<_> = input
    .roles
    .into_iter()
    .map(|role| {
        (
            role.id,
            joined!(Membership {
                level: role.level,
                expires_at: role.expires_at,
            }),
        )
    })
    .collect();

user.roles().sync(memberships).await?;
```

#### 使用填充结构进行部分更新

对于部分更新，例如`PATCH`表单，定义一个针对具有[`Sometimes`](models.md#updating-only-the-fields-a-request-sends)字段的中间表记录的[填充结构](models.md#fill-structs)，并在`joined!`末尾展开`..input`，以便省略的字段保留其现有值：

```rust
use laravel::prelude::*;
use laravel::validation::Sometimes;

#[laravel::input(fills = Membership)]
#[validate(anyone)]
pub struct EditMembership {
    pub level: Sometimes<String>,
    pub expires_at: Sometimes<Option<Timestamp>>,
}

pub async fn update(
    user: User,
    role: Role,
    Valid(input): Valid<EditMembership>,
) -> laravel::Result<Redirect> {
    user.roles().update_join_row(&role, joined!(Membership { ..input })).await?;

    Ok(Redirect::back())
}
```

#### 动态构建中间表记录值

当要写入的连接列取决于运行时逻辑时，请调用`Membership::values()`以获取具有列设置器的流畅构建器和`.fill(input)`，它可以传递到任何接受`joined!`的地方：

```rust
let mut values = Membership::values().fill(input);

if role.name == "admin" {
    values = values.expires_at(laravel::now().plus(30.days()));
}

user.roles().update_join_row(&role, values).await?;
```

#### 在事务中创建并附加

要创建一个新角色并以原子方式将其附加到中间表记录列，请将两个写入包装在[事务](database.md#transactions)中：

```rust
use laravel::db;
use laravel::model::create;

let role = db::transaction(async |_| {
    let role = create!(Role { name: "Billing" }).await?;

    user.roles().attach((&role, joined!(Membership { level: "owner" }))).await?;

    Ok(role)
})
.await?;
```

<a name="polymorphic-relationships"></a>
## 多态关系

有时，一种模型可以附加到多个父类型，例如用户对博客文章和视频发表评论。多态关系不是创建单独的`comments`表，而是将每个评论存储在一个表中，记录每个父项的类型和键。

`comments`表包含父级的类型列和键列。模式构建器的`morphs`帮助器添加两列并为该对建立索引：

```rust
tx.schema()
    .create("comments", |table| {
        table.id();
        table.text("body");
        table.morphs("commentable");
        table.timestamps();
    })
    .await?;
```

`morphs("commentable")`添加一个字符串`commentable_type`列和一个大整数`commentable_id`列。当父项使用 UUID 或 ULID 密钥时使用`uuid_morphs`或`ulid_morphs`，当父项可选时使用`nullable_`变体。

<a name="declaring-polymorphic-relationships"></a>
### 声明多态关系

首先，在标记为`#[morph]`的枚举中列出注释可以附加的每个父模型，其中每个变体包含一个模型：

```rust
// src/models/comment.rs
use laravel::model::{MorphTo, MorphType, model, morph};
use laravel::time::Timestamp;

use crate::models::{Post, Video};

#[morph]
pub enum Commentable {
    Post(Post),
    Video(Video),
}

#[model]
pub struct Comment {
    pub id: i64,
    pub body: String,
    pub commentable_type: MorphType<Commentable>,
    pub commentable_id: i64,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,

    #[morph_to]
    pub commentable: MorphTo<Commentable>,
}
```

`#[morph_to]`字段读取以其命名的两列（`commentable_type`和`commentable_id`）。如果父项是可选的，则将两列和关系（`MorphTo<Option<Commentable>>`）包装在`Option`中。

type 列存储每个模型的变形名称，默认为结构的蛇形名称（`Post`为`post`，`BlogPost`为`blog_post`）。要自定义存储的名称（例如，保留数据库中的现有值），请用`#[model(morph = "..")]`注释模型：

```rust
#[model(morph = "clip")]
pub struct Video {
    // ...
}
```

`#[morph]`枚举定义了允许的父级的完整集合：`MorphType<Commentable>`仅解码和写入枚举中列出的名称（`post`和`clip`），并且枚举中的所有模型必须共享相同的主键类型和不同的变形名称。如果您稍后重命名模型结构，请保留其原始数据库标识符`#[model(morph = "..")]`。

接下来，通过将`#[morph_many]`或`#[morph_one]`指向子级的`#[morph_to]`描述符来声明每个父级模型上的逆关系（拼写错误或未列出的父级在编译时失败）：

```rust
// src/models/post.rs
use laravel::model::{MorphMany, MorphOne, model};

use crate::models::{Comment, Image};

#[model]
pub struct Post {
    pub id: i64,
    pub title: String,

    #[morph_many(Comment::commentable)]
    pub comments: MorphMany<Comment>,
    #[morph_one(Image::imageable)]
    pub image: MorphOne<Option<Image>>,
}
```

`#[morph_many]`和`#[morph_one]`镜像`#[has_many]`和`#[has_one]`，自动根据父级的变形类型进行过滤，因此视频的评论永远不会出现在共享相同ID的帖子下：

```rust
let post = Post::query()
    .with((Post::comments, Post::image))
    .find_or_fail(id)
    .await?;

let recent = post
    .comments()
    .order_by(Comment::created_at.desc())
    .limit(10)
    .get()
    .await?;
```

如果父键使用非默认列名，则传递`local_key`：

```rust
#[morph_many(Comment::commentable, local_key = "uuid")]
pub comments: MorphMany<Comment>,
```

在`#[morph_one]`上，您还可以使用[`latest_of_many`](#has-one-of-many)和其他`of_many`选项来选择单个杰出记录：

```rust
#[morph_one(Image::imageable, latest_of_many)]
pub latest_image: MorphOne<Option<Image>>,
```

<a name="loading-polymorphic-relationships"></a>
### 加载多态关系

加载`#[morph_to]`与`with`的关系，就像加载`#[belongs_to]`一样。加载的字段取消引用 morph 枚举，因此您可以在其上`match`来处理每个父类型：

```rust
use crate::models::{Comment, Commentable};

pub async fn index() -> laravel::Result<Page> {
    let comments = Comment::query()
        .with(Comment::commentable)
        .order_by(Comment::created_at.desc())
        .limit(50)
        .get()
        .await?;

    for comment in &comments {
        let title = match &*comment.commentable {
            Commentable::Post(post) => post.title.as_str(),
            Commentable::Video(video) => video.name.as_str(),
        };
    }

    Ok(inertia::render("Comments/Index", props! { comments }))
}
```

如果注释指向已删除的父级，则加载非可选的`MorphTo<Commentable>`将失败；如果可能存在孤立记录，请使用`MorphTo<Option<Commentable>>`。

要预加载特定于每个父变体的嵌套关系，请为每个目标模型链接`morph_with`（属于 morph 枚举之外的模型的关系无法编译）。下面的示例加载每个评论及其父评论，预加载帖子的`user`关系以及视频的`channel`和`tags`关系：

```rust
let comments = Comment::query()
    .with(
        Comment::commentable
            .morph_with(Post::user)
            .morph_with((Video::channel, Video::tags)),
    )
    .get()
    .await?;
```

您还可以使用`query::<T>`自定义特定父类型的查询：

```rust
let comments = Comment::query()
    .with(
        Comment::commentable.query::<Post>(|posts| {
            posts.with(Post::user).with_count(Post::comments)
        }),
    )
    .get()
    .await?;
```

`load`和`load_missing`在预加载到您已经检索到的模型时接受相同的描述符，并且`comment.commentable().first()`按需获取单个评论的父级：

```rust
// Eager-load missing parents (and each post's author) onto an existing collection...
comments
    .load_missing(Comment::commentable.morph_with(Post::user))
    .await?;

// Fetch a single comment's parent on demand...
match comment.commentable().first().await? {
    Some(Commentable::Post(post)) => {
        // ...
    }
    Some(Commentable::Video(video)) => {
        // ...
    }
    None => {
        // The parent was deleted or the morph columns are null...
    }
}
```

因为`#[morph_to]`指向一条记录，所以传递给`with_count`无法编译；用`has`代替。

<a name="filtering-polymorphic-relationships"></a>
### 按关系引用的模型进行过滤

`has(Comment::commentable)`匹配父级存在的评论，而`doesnt_have`匹配父级缺失的评论。要过滤特定父类型的列，请使用`of::<Post>()`缩小关系。 `has_where`和`doesnt_have_where`都将查询限制为属于该父类型的评论（不包括视频评论）：

```rust
// Comments on posts whose title mentions Rust...
let about_rust = Comment::query()
    .has_where(Comment::commentable.of::<Post>(), Post::title.contains("Rust"))
    .get()
    .await?;

// Comments on posts whose title does not mention Rust...
let other_posts = Comment::query()
    .doesnt_have_where(Comment::commentable.of::<Post>(), Post::title.contains("Rust"))
    .get()
    .await?;
```

要在一个查询中匹配多个父类型，请将`exists_where`条件与`|`组合起来。下面的示例检索属于标题包含`"Rust"`的帖子或名称包含`"Rust"`的视频的所有评论：

```rust
let about_rust = Comment::query()
    .filter(
        Comment::commentable.of::<Post>().exists_where(Post::title.contains("Rust"))
            | Comment::commentable.of::<Video>().exists_where(Video::name.contains("Rust")),
    )
    .get()
    .await?;
```

要过滤属于特定模型实例的注释，请使用`is(&post)`。它同时匹配`commentable_type`和`commentable_id`，防止与共享相同ID的视频发生冲突：

```rust
let comments = Comment::query().filter(Comment::commentable.is(&post)).get().await?;
```

调用`post.comments()`从父端查询相同的行。

要仅按父类型过滤而不使用模型实例，请将类型列与`MorphType::of`进行比较：

```rust
// Comments belonging to videos...
let video_comments = Comment::query()
    .filter(Comment::commentable_type.eq(MorphType::of::<Video>()))
    .get()
    .await?;

// Comments belonging to any parent type except posts...
let non_post_comments = Comment::query()
    .filter(Comment::commentable_type.ne(MorphType::of::<Post>()))
    .get()
    .await?;
```

<a name="writing-polymorphic-relationships"></a>
### 编写多态关系

通过其父级关系创建注释会自动填充类型和 ID 列：

```rust
use laravel::model::create;

let comment = create!(post.comments() { body: "Great post!" }).await?;
```

您还可以将变形枚举中的任何模型直接分配给`create!`或`update!`中的`#[morph_to]`字段：

```rust
use laravel::model::{create, update};

let mut comment = create!(Comment { body: "Great video!", commentable: &video }).await?;

update!(comment { commentable: &post }).await?;
```

Laravel 会立即使用指定的模型来填充`comment.commentable`，因此读取它不需要额外的查询。

嵌套创建的工作方式类似于`#[has_many]`：创建带有内联评论的帖子会填充`post.comments`以及每个评论的`commentable`字段：

```rust
let post = create!(Post {
    title: "Hello",
    user: &user,
    comments: [Comment { body: "First!" }, Comment { body: "Second!" }],
})
.await?;
```

每个评论的`commentable`字段中的`Post`不携带自己的加载关系，因此`post.comments`在那里被卸载。 [工厂`has`来电](factories.md#has-one-and-has-many)也会填充`commentable`，而`post.comments().create()`仅返回评论的列，直到您加载`Comment::commentable`。

您还可以将`create!`构建器或[工厂](factories.md#parents-in-a-definition)传递给`#[morph_to]`字段，在同一事务中首先插入父级：

```rust
// Insert a new video and comment together in one transaction...
let comment = create!(Comment {
    body: "First!",
    commentable: create!(Video { name: "Premiere" }),
})
.await?;

// Or default a comment factory's parent to a new post...
#[factory(Comment)]
pub struct CommentFactory;

impl CommentFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Comment> {
        create!(Comment {
            body: fake.sentence(),
            commentable: Post::factory(),
        })
    }
}
```

<a name="many-to-many-polymorphic-relationships"></a>
### 多对多的多态关系

标签是多态多对多关系的典型示例：帖子和视频可以共享标签，每个标签可以应用于许多帖子和视频。一个`taggables`连接表存储每个链接，使用`morphs("taggable")`在`tag_id`旁边创建两个多态列（`taggable_type`和`taggable_id`）：

```rust
tx.schema()
    .create("taggables", |table| {
        table.foreign_id("tag_id");
        table.morphs("taggable");
        table.timestamps();
    })
    .await?;
```

因为连接表没有`#[morph_to]`的独立模型，所以它的[中间表记录](#defining-join-row-models)包含一个`MorphKey<Taggable>`字段，该字段将`taggable_type`和`taggable_id`列捆绑成单个`(type, id)`对：

```rust
// src/models/tag.rs
use laravel::model::{MorphKey, MorphedByMany, join_row, model, morph};
use laravel::time::Timestamp;

use crate::models::{Post, Video};

#[morph]
pub enum Taggable {
    Post(Post),
    Video(Video),
}

#[join_row(table = "taggables")]
pub struct Tagging {
    pub taggable: MorphKey<Taggable>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

#[model]
pub struct Tag {
    pub id: i64,
    pub name: String,

    #[morphed_by_many(Tagging::taggable)]
    pub posts: MorphedByMany<Post>,
    #[morphed_by_many(Tagging::taggable)]
    pub videos: MorphedByMany<Video>,
}
```

在每个可标记模型上，声明`#[morph_to_many]`指向相同的`MorphKey`字段：

```rust
// src/models/post.rs
use laravel::model::{MorphToMany, model};

use crate::models::{Tag, Tagging};

#[model]
pub struct Post {
    pub id: i64,
    pub title: String,

    #[morph_to_many(Tagging::taggable)]
    pub tags: MorphToMany<Tag, Tagging>,
}
```

该关系从`Tagging`继承连接表名称，并期望相关键列为`tag_id`（用`#[morph_to_many]`上的`related_join_key`或`#[morphed_by_many]`上的`foreign_join_key`覆盖它）。在`Tag`上，为每个可标记模型类型声明一个`#[morphed_by_many]`字段。

多态多对多关联与[`#[belongs_to_many]`](#belongs-to-many)支持相同的查询和写入方法。每次读写都会自动按`taggable_type`限定范围，因此同步视频标签不会影响帖子标签：

```rust
use laravel::model::create;

post.tags().sync([rust.id, laravel.id]).await?;
video.tags().attach(&rust).await?;

let tag = create!(post.tags() { name: "Tutorial" }).await?;
```

因为`Post::tags`在其字段类型（`MorphToMany<Tag, Tagging>`）中包含`Tagging`，所以每个加载的标签在`.join`上公开其连接表行，您可以在其中读取时间戳、任何额外的连接列或通过`morph()`和`key()`的变形对：

```rust
let post = Post::query().with(Post::tags).find_or_fail(1).await?;

for tag in &post.tags {
    let name = &tag.name;
    let tagged_at = tag.join.created_at;
    let morph = tag.join.taggable.morph(); // MorphType<Taggable> ("post")
    let id = tag.join.taggable.key();      // &i64 (1)
}
```

如果迭代标签时不需要读取连接表列，则可以将字段类型中的`Tagging`省略，并写上`MorphToMany<Tag>`（或`Tag`上的`MorphedByMany<Post>`）：

```rust
#[model]
pub struct Video {
    pub id: i64,
    pub name: String,

    #[morph_to_many(Tagging::taggable)]
    pub tags: MorphToMany<Tag>,
}
```

对于`MorphToMany<Tag>`，迭代`&video.tags`会产生简单的`Tag`模型，而没有`.join`。由于`#[morph_to_many(Tagging::taggable)]`属性仍然指向`Tagging`，Laravel 继续自动填充连接表时间戳，并且在写入额外列时仍然接受[`joined!`](#writing-join-row-columns)值。

<a name="serializing-relationships"></a>
## 序列化关系

当模型序列化为 JSON 时（例如，在`Json`响应或Inertia属性中），加载的关系出现在其字段名称下，而卸载的关系会自动省略，因此响应仅包含您显式加载的数据：

```rust
use laravel::prelude::*;

use crate::models::User;

pub async fn show(mut user: User) -> laravel::Result<Json<User>> {
    user.load(User::posts).await?;

    Ok(Json(user))
}
```

该处理函数返回一个 JSON 响应，其中包含用户及其加载的`posts`数组：

```json
{
    "id": 1,
    "name": "Taylor",
    "posts": [
        {
            "id": 1,
            "user_id": 1,
            "title": "Hello"
        }
    ]
}
```

相关模型与顶级模型遵循相同的[序列化规则](models.md#serializing-models)，因此相关模型上标记为`#[serde(skip)]`或`#[serde(skip_serializing)]`的任何字段也会从响应中省略。如果模型指定`#[serde(rename_all = "camelCase")]`，则关系键和聚合键遵循相同的大小写规则（例如`blogPosts`、`blogPostsCount`和`blogPostsSumVotes`）。

#### 序列化聚合

加载的关系聚合出现在模型列旁边，带有后缀，例如`_count`、`_exists`、`_sum_<column>`和`_max_<column>`（例如`posts_count`、`posts_sum_votes`和`posts_max_published_at`）：

```rust
let user = User::query()
    .with_count(User::posts)
    .find_or_fail(1)
    .await?;
```

```json
{
    "id": 1,
    "name": "Taylor",
    "posts_count": 1
}
```

#### 省略加载的关系

要序列化没有任何加载关系或聚合的模型，请调用`without_relations()`，它返回仅包含模型列的副本：

```rust
Ok(Json(user.without_relations()))
```

```json
{
    "id": 1,
    "name": "Taylor"
}
```

#### 序列化中间表记录

当关系包含[中间表记录](#defining-join-row-models)时，每个相关模型都以其嵌套在`join`下的连接属性进行序列化：

```json
{
    "id": 1,
    "name": "Taylor",
    "roles": [
        {
            "id": 2,
            "name": "admin",
            "join": {
                "level": "owner",
                "expires_at": null,
                "created_at": "2026-11-10T09:00:00Z",
                "updated_at": "2026-11-10T09:00:00Z"
            }
        }
    ]
}
```

#### 序列化多态关系

加载的`#[morph_to]`关系直接序列化为其底层模型，无需枚举包装标签；类型列（`commentable_type`）表示嵌套对象代表哪种模型：

```rust
use laravel::prelude::*;

use crate::models::Comment;

pub async fn show(mut comment: Comment) -> laravel::Result<Json<Comment>> {
    comment.load(Comment::commentable).await?;

    Ok(Json(comment))
}
```

对于属于`Video`的评论，该处理函数返回：

```json
{
    "id": 4,
    "body": "Great video!",
    "commentable_type": "video",
    "commentable_id": 1,
    "commentable": {
        "id": 1,
        "name": "Intro"
    }
}
```

对于包含中间表记录（如`MorphToMany<Tag, Tagging>`）的多态多对多关系，中间表记录的`MorphKey`字段序列化为包含`type`和`id`的对象：

```rust
pub async fn show(mut post: Post) -> laravel::Result<Json<Post>> {
    post.load(Post::tags).await?;

    Ok(Json(post))
}
```

```json
{
    "id": 1,
    "title": "Hello",
    "tags": [
        {
            "id": 1,
            "name": "Rust",
            "join": {
                "taggable": {
                    "type": "post",
                    "id": 1
                },
                "created_at": "2026-11-10T09:00:00Z",
                "updated_at": "2026-11-10T09:00:00Z"
            }
        }
    ]
}
```
