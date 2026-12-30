# 模型工厂

- [简介](#introduction)
- [定义工厂](#defining-factories)
    - [工厂文件的位置](#where-factories-live)
    - [父母的定义](#parents-in-a-definition)
    - [工厂状态](#factory-states)
- [使用工厂创建模型](#creating-models-with-factories)
    - [覆盖列](#overriding-columns)
    - [序列](#sequences)
- [工厂关系](#factory-relationships)
    - [一对一与一对多](#has-one-and-has-many)
    - [反向一对多关联](#belongs-to)
    - [多对多关联](#belongs-to-many)
    - [回收模型](#recycling-models)
- [创建后的回调](#after-creating-callbacks)
- [插入多行](#inserting-many-rows)
- [虚假数据](#fake-data)
    - [唯一值](#unique-values)
    - [密码](#passwords)
    - [可重复的值](#repeatable-values)
- [与工厂测试](#testing-with-factories)

<a name="introduction"></a>
## 简介

在测试应用程序或为数据库数据填充时，您通常需要使用真实的记录，例如用于授权测试的用户和帖子或用于本地演示的五十个用户。在每个测试中拼写出每个必需的列会添加样板，并导致添加新的必需列打破不相关的测试。

模型工厂为每个模型定义合理的默认值，因此您的测试和数据填充器仅指定他们关心的列：

```rust
let user = User::factory().create().await?;

let posts = Post::factory()
    .count(3)
    .for_(Post::user, &user)
    .create()
    .await?;
```

新应用程序包括模型定义正下方的`User`模型工厂：

```rust
// src/models/user.rs
use laravel::auth::{Authenticatable, RememberToken};
use laravel::hash::PasswordHash;
use laravel::model::{Faker, IntoCreate, create, factory, model};
use laravel::time::Timestamp;

#[model]
#[derive(Authenticatable)]
pub struct User {
    pub id: i64,
    pub name: String,
    pub email: String,
    pub email_verified_at: Option<Timestamp>,
    #[serde(skip)]
    pub password: PasswordHash,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

#[factory(User)]
pub struct UserFactory;

impl UserFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<User> {
        create!(User {
            name: fake.name(),
            email: fake.unique().email(),
            email_verified_at: laravel::now(),
            password: "password",
        })
    }

    pub fn unverified(self) -> Self {
        self.state(|user, _| user.email_verified_at(None::<Timestamp>))
    }
}
```

工厂是一个带有`#[factory(User)]`注释的单元结构体，它在模型上生成`User::factory()`。其`definition`方法接收`Faker`实例用于生成[模拟数据](#fake-data)，并以[`create!`](models.md#creating-models)表达式返回默认属性。工厂定义可重用的附加方法[州](#factory-states)。

因为`User::factory().create()`生成与`create!(User { .. })`相同的创建构建器，所以模型钩子、事件和[嵌套创建](models.md#creating-related-models-together)都会自动运行。每个`create()`调用在单个事务内执行，因此父记录和子记录一起提交或回滚。

<a name="defining-factories"></a>
## 定义工厂

<a name="where-factories-live"></a>
### 工厂文件的位置

直接在其模型结构下方定义每个模型的工厂（如`User`所做的那样）并从`src/models/mod.rs`重新导出它：

```rust
// src/models/mod.rs
mod post;
mod user;

pub use post::{Post, PostFactory};
pub use user::{User, UserFactory};
```

将工厂保留在模型旁边意味着当您添加新的必需列时，指向工厂的编译器错误就位于同一文件中。

使用`User::factory()`的调用者只需导入`User`即可；导出`UserFactory`允许辅助函数和数据填充器直接引用工厂类型。

<a name="parents-in-a-definition"></a>
### 父母的定义

与任何`create!`调用一样，工厂定义必须提供每个必需的列，而无需数据库默认值，以确保您的工厂在编译时与模式保持同步。对于`#[belongs_to]`关系，您可以分配另一个工厂，以便每个创建的帖子自动获得其自己的作者：

```rust
// src/models/post.rs
use laravel::model::{Faker, IntoCreate, create, factory};

use crate::models::User;

#[factory(Post)]
pub struct PostFactory;

impl PostFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<Post> {
        create!(Post {
            user: User::factory(),
            title: fake.sentence(),
            body: fake.paragraph(),
        })
    }
}
```

父用户将与同一事务中的帖子一起插入。每当调用者通过覆盖、[`for_`](#belongs-to)或[`has`](#has-one-and-has-many)向现有用户提供信息时，Laravel 就会完全跳过定义的`User::factory()`。

[`#[morph_to]`](model-relationships.md#polymorphic-relationships) 关系也接受工厂，因此评论的定义可能会设置`commentable: Post::factory()`，而像`create!(Comment::factory() { commentable: &video })`这样的覆盖会将评论附加到视频上。

<a name="factory-states"></a>
### 工厂状态

工厂状态允许您定义对模型默认属性的可重用修改，例如已发布的帖子或暂停的用户。将每个状态编写为返回`Self`的方法，该方法调用`self.state(...)`，传递接收创建构建器的闭包和`Faker`：

```rust
// src/models/post.rs
use laravel::time::ToSpan;

impl PostFactory {
    pub fn published(self) -> Self {
        self.state(|post, _| post.published_at(laravel::now()))
    }

    pub fn scheduled(self) -> Self {
        self.state(|post, fake| post.published_at(fake.future(1.week())))
    }
}
```

状态按照您链接它们的顺序在`definition`之后运行，后面的状态覆盖同一列的早期值。因为闭包对每个创建的行执行一次，所以按值捕获任何状态参数并通过引用将其传递给列设置器：

```rust
impl PostFactory {
    pub fn titled(self, title: impl Into<String>) -> Self {
        let title = title.into();
        self.state(move |post, _| post.title(&title))
    }
}
```

对于测试中的一次性调整，请内联调用`state`：

```rust
let post = Post::factory()
    .state(|post, _| post.title("Draft"))
    .create()
    .await?;
```

<a name="creating-models-with-factories"></a>
## 使用工厂创建模型

调用`create()`并等待它插入一个模型并返回它，或者在`create()`之前链接`count(n)`以插入多条记录并返回`Vec`：

```rust
use app::models::User;

let user = User::factory().create().await?;

let users = User::factory()
    .unverified()
    .count(3)
    .create()
    .await?;
```

始终在`count`之前调用自定义工厂状态方法。调用`count`会将构建器转换为`Many<User>`，它支持`state`、`sequence`和关系助手，但不支持`UserFactory`上定义的自定义方法（因此`User::factory().count(3).unverified()`将无法编译）。

每个创建的记录都会触发模型钩子和`Created`事件。要在创建模型时抑制事件，请链接`quietly()`：

```rust
let users = User::factory().count(50).create().quietly().await?;
```

> [!NOTE]
> 当在[数据库数据填充器](seeding.md#muting-model-events)内运行工厂时，您可以使用`#[seeder(without_events)]`将整个数据填充器的禁用模型事件，而不是在每次调用时链接`quietly()`。

<a name="overriding-columns"></a>
### 覆盖列

要在创建记录时覆盖特定属性，请将工厂传递给`create!`。列名和值类型仍在编译时进行检查：

```rust
use laravel::model::create;

let taylor = create!(User::factory() {
    name: "Taylor",
    email: "taylor@laravel.com",
})
.await?;
```

您还可以将列设置器直接链接在`create()`之后，它与工厂状态自然配对：

```rust
let abigail = User::factory()
    .unverified()
    .create()
    .name("Abigail")
    .await?;
```

您可以将属性覆盖与[`has`](#has-one-and-has-many)结合起来，同时创建相关模型：

```rust
let user = create!(User::factory() { name: "Taylor" })
    .has(User::posts, Post::factory().count(3))
    .await?;
```

要创建具有不同覆盖的多个记录，请将列表传递给`create!`：

```rust
let users = create!([
    User::factory() { name: "Taylor" },
    User::factory() { name: "Abigail" },
])
.await?;
```

<a name="sequences"></a>
### 序列

要让字段值随生成的记录变化，请使用`sequence`。闭包接收创建构建器、`Faker`和从零开始的行索引。下面创建十个用户，并将每隔一个用户标记为已验证：

```rust
let users = User::factory()
    .count(10)
    .sequence(|user, _, index| {
        user.email_verified_at((index % 2 == 0).then(laravel::now))
    })
    .create()
    .await?;
```

<a name="factory-relationships"></a>
## 工厂关系

<a name="has-one-and-has-many"></a>
### 一对一与一对多

使用`has`通过`#[has_one]`或`#[has_many]`关系为每个父记录创建相关的子模型：

```rust
let user = User::factory()
    .has(User::posts, Post::factory().published().count(3))
    .create()
    .await?;

assert_eq!(user.posts.len(), 3);
```

Laravel 将每个孩子的外键设置为新父母的 ID，并自动在返回的模型上填充关系，因此`user.posts`保存三个帖子，每个帖子的`user`保存新用户，无需额外查询。通过`#[morph_one]`或`#[morph_many]`创建的子项也会自动填充其`#[morph_to]`字段。您可以嵌套`has`个调用并将它们与`count`组合起来构建多层树：

```rust
let users = User::factory()
    .count(5)
    .has(
        User::posts,
        Post::factory()
            .count(3)
            .has(Post::comments, Comment::factory().count(2)),
    )
    .create()
    .await?;
```

这会在一笔事务中创建 5 个用户、15 个帖子和 30 条评论。传递错误模型类型的工厂，例如`has(User::posts, Comment::factory())`，将无法编译。

[`#[has_one]`](model-relationships.md#has-one-and-has-many)关联只包含一条记录（例如`profile: HasOne<Option<Profile>>`），因此传入单个工厂即可，无须调用`count`：

```rust
let user = User::factory()
    .has(User::profile, Profile::factory())
    .create()
    .await?;
```

<a name="belongs-to"></a>
### 反向一对多关联

使用`for_`通过`#[belongs_to]`关系将创建的模型与共享父模型关联起来。它接受现有模型或另一个工厂：

```rust
let user = User::factory().create().await?;

let posts = Post::factory()
    .count(3)
    .for_(Post::user, &user)
    .create()
    .await?;

let posts = Post::factory()
    .count(3)
    .for_(Post::user, User::factory().unverified())
    .create()
    .await?;
```

第一次调用将所有三个帖子与`user`相关联。第二个创建一个未经验证的用户并将所有三个帖子分配给该用户。在这两种情况下，都会跳过定义的默认`user: User::factory()`，因此不会创建额外的用户。

`for_`也支持[`#[morph_to]`](model-relationships.md#polymorphic-relationships)关联，可以使用多态枚举列出的任意目标模型或相应工厂：

```rust
let comments = Comment::factory()
    .count(3)
    .for_(Comment::commentable, &video)
    .create()
    .await?;

let comments = Comment::factory()
    .count(3)
    .for_(Comment::commentable, Post::factory())
    .create()
    .await?;
```

第一个参数必须是模型上的`#[belongs_to]`或`#[morph_to]`关系描述符（例如`Post::user`），并且传递`create!`表达式而不是模型或工厂将无法编译。如果模型与同一目标类型有多个关系，例如类别的`parent`和`children`，则传递错误的方向（`Category::children`）会出现panic，并显示一条指向修复的消息。

<a name="belongs-to-many"></a>
### 多对多关联

当调用`#[belongs_to_many]`关系时，`has`要么创建新的相关模型并通过连接表附加它们，要么附加现有模型：

```rust
let post = Post::factory()
    .has(Post::tags, Tag::factory().count(3))
    .create()
    .await?;

let tags = Tag::factory().count(3).create().await?;

let posts = Post::factory()
    .count(5)
    .has(Post::tags, &tags)
    .create()
    .await?;
```

第二次调用将相同的三个标签附加到五个帖子中的每一个，并在每个返回的帖子上填充`post.tags`。就像[`attach`](model-relationships.md#attaching-and-syncing-join-rows)一样，`has`接受单个模型、数组、`Vec`或按值或按引用的切片。要填充连接表上的额外列，请传递包含相关模型的元组和[`db::values!`](queries.md#inserts)：

```rust
use laravel::db;

let post = Post::factory()
    .has(Post::tags, (Tag::factory().count(2), db::values! { pinned: true }))
    .create()
    .await?;
```

如果连接列取决于每个附加模型的位置，请传递一个接收从零开始的索引的闭包：

```rust
let post = Post::factory()
    .has(
        Post::tags,
        (&tags, |index: usize| db::values! { pinned: index == 0 }),
    )
    .create()
    .await?;
```

对于用[键入中间表记录](model-relationships.md#defining-join-row-models)声明的关系，例如`BelongsToMany<Role, Membership>`，使用`joined!`传递连接属性：

```rust
use laravel::model::joined;

let user = User::factory()
    .has(
        User::roles,
        (Role::factory(), joined!(Membership { level: "owner" })),
    )
    .create()
    .await?;
```

由于工厂在插入类型中间表记录后不会重新查询它们，因此在读取中间表记录字段之前调用`load(User::roles)`。

`has`同样支持[`#[morph_to_many]`和`#[morphed_by_many]`](model-relationships.md#many-to-many-polymorphic-relationships)关联，并会填写每条中间记录的类型列。显式声明中间记录的关联（如`MorphToMany<Tag, Tagging>`）不会自动加载已创建的标签，请在读取前调用`load(Post::tags)`。

<a name="recycling-models"></a>
### 回收模型

当评论同时引用帖子和用户，并且帖子也引用用户时，`Comment::factory().create()`通常会创建两个单独的用户。 `recycle`在创建树中的每个工厂中重用现有模型，包括嵌套的父级和子级，无论该模型类型在何处创建：

```rust
let user = User::factory().create().await?;

let comments = Comment::factory()
    .count(3)
    .recycle(&user)
    .create()
    .await?;
```

现在每条评论和每条帖子都与`user`相关联。 `recycle`也到达传递给`for_`的工厂，因此`Comment::factory().for_(Comment::post, Post::factory()).recycle(&user)`为`user`创建一个帖子。你也可以传递一个切片，例如`&users`，为每个父母随机选择一个模型。

您也可以在`create!`覆盖上调用`recycle`：

```rust
let comment = create!(Comment::factory() { body: "Thanks!" })
    .recycle(&user)
    .await?;
```

<a name="after-creating-callbacks"></a>
## 创建后的回调

当创建行需要超出其列或直接关系之外的额外工作时，请使用`after_creating`对工厂事务内每个创建的模型运行异步闭包。例如，下面的`admin`状态查找或创建共享的`"admin"`角色，并将其附加到使用`User::factory().admin()`创建的每个用户：

```rust
// src/models/user.rs
use crate::models::Role;

impl UserFactory {
    pub fn admin(self) -> Self {
        self.after_creating(|user| async move {
            let role = Role::first_or_create(
                Role::name.eq("admin"),
                create!(Role { name: "admin" }),
            )
            .await?;

            user.roles().attach(&role).await?;

            Ok(())
        })
    }
}
```

闭包接收每个模型以及已加载的任何工厂创建的关系。如果回调返回错误，则整个事务回滚并将错误返回给调用者。

<a name="inserting-many-rows"></a>
## 插入多行

当数据填充数千行不需要作为填充模型返回时，请调用`insert()`而不是`create()`。它使用批量多行`INSERT`语句写入行并返回`()`：

```rust
let users = User::factory().count(10).create().await?;
let posts = Post::factory().count(50).recycle(&users).create().await?;

Comment::factory()
    .count(10_000)
    .recycle(&users)
    .recycle(&posts)
    .insert()
    .await?;
```

`insert`自动设置时间戳，但跳过模型钩子、事件和`after_creating`回调。因为它无法创建嵌套父行，所以通过`recycle`、`for_`或状态中的显式外键提供现有父行；否则调用在执行前会返回错误。

<a name="fake-data"></a>
## 虚假数据

工厂定义、状态和序列接收一个`Faker`实例，该实例在每次运行时生成真实的随机值：

| 方法 | 退货 |
| --- | --- |
| `name()`, `first_name()`, `last_name()`, `user_name()` | 一个人的名字，或一个人的名字的一部分 |
| `email()` | 地址为`example.com`、`example.org`或`example.net`，无法接收邮件 |
| `word()`, `words(5)`, `slug()`, `sentence()`, `paragraph()`, `paragraphs(3)` | Lorem ipsum 文本和连字符的 slugs |
| `number(1..=100)`, `decimal(1..=999, 2)`, `float(0.0..=5.0)` | 范围内的整数、`Decimal`或`f64` |
| `boolean(25)` | `true` 25%的时间 |
| `pick(&["draft", "review", "live"])` | 其中一项 |
| `past(30.days())`, `future(1.week())`, `between(start, end)` | A `Timestamp` 之前、之后或之间 |
| `past_date(30.days())`, `future_date(1.year())`, `date_between(start, end)` | A `Date` 日历日期之前、之后或之间 |
| `company()`, `street_address()`, `city()`, `state()`, `postal_code()`, `country()`, `country_code()`, `phone_number()` | 地址簿数据 |
| `url()`, `ipv4()`, `ipv6()` | 为示例和文档保留的 Web 和网络地址 |
| `uuid()`, `ulid()`, `alphanumeric(10)` | 标识符 |

<a name="unique-values"></a>
### 唯一值

对于具有唯一索引的列，例如`email`，将`unique()`链接到`Faker`上，以便生成的值不会在运行的应用程序中重复：

```rust
create!(User {
    name: fake.name(),
    email: fake.unique().email(),
    password: "password",
})
```

当生成的值连续多次重复时，`unique()`会附加一个数字，例如`ayla.hirthe.2@example.net`，因此永远不会用完。 `unique().number(..)`和`unique().alphanumeric(..)`无法添加后缀，一旦它们的范围接近耗尽，就会出现panic。请注意，`unique()`仅跟踪内存中生成的值，而不跟踪数据库表中已有的行。

<a name="passwords"></a>
### 密码

当工厂将纯文本字符串分配给`PasswordHash`列（例如`password: "password"`）时，Laravel 会缓存每个应用程序的 bcrypt 哈希值，因此创建 1,000 个测试用户仅计算一个哈希值，而不是 1,000 个。在工厂外部调用`create!`总是计算新的哈希值。

<a name="repeatable-values"></a>
### 可重复的值

当测试在假值上失败时，您希望下一次运行在该值上再次失败。标有`#[laravel::test]`的测试从测试名称中种子应用程序的模拟者，因此测试每次运行时都会获得相同的模拟值。

如果您希望在测试之外使用可重复的值，例如在构建演示数据库的数据填充器中，请使用您自己的种子调用`Faker::seed`：

```rust
use laravel::model::Faker;

Faker::seed(42);
```

<a name="testing-with-factories"></a>
## 与工厂测试

在测试中，使用工厂来设置数据库状态，发送请求，并用[`assert_model_exists`、`assert_model_missing`、以及其他数据库断言](testing.md#database-assertions)验证结果：

```rust
// tests/posts.rs
use laravel::testing::prelude::*;

use app::models::{Post, User};

#[laravel::test]
async fn users_can_delete_their_posts(app: Application) -> laravel::Result<()> {
    let user = User::factory().create().await?;
    let post = Post::factory().for_(Post::user, &user).create().await?;

    app.delete(&format!("/posts/{}", post.id))
        .acting_as(&user)
        .await
        .assert_redirect();

    app.assert_model_missing(&post).await;

    Ok(())
}
```

由于假值在每次测试运行时都会有所不同，因此请显式地对测试集的值进行断言或从返回的工厂模型中读取它们（例如`user.email`）。
