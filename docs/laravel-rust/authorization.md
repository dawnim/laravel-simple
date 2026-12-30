# 授权

- [简介](#introduction)
- [撰写策略](#writing-policies)
    - [授权策略响应](#denying-with-a-message)
    - [不依赖记录的授权规则](#abilities-without-a-record)
    - [访客](#guests)
    - [允许管理员执行所有操作](#before)
    - [异步检查](#asynchronous-checks)
- [检查权限](#checking-abilities)
    - [通过 Auth 或 Request 授权](#checking-the-current-user)
    - [传递更多参数](#passing-more-arguments)
    - [表单请求授权](#authorizing-a-form)
    - [检查用户以外的类型](#checking-types-other-than-users)
- [与前端共享能力](#sharing-abilities-with-the-frontend)
    - [在视图中](#sharing-abilities-in-views)
    - [使用 Inertia](#sharing-abilities-with-inertia)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[身份认证](authentication.md)标识当前用户是谁，而授权则确定他们被允许执行哪些操作。例如，在博客应用程序中，任何用户都可以阅读已发布的帖子，而只有其作者可以编辑或删除它。

Laravel 将授权规则组织成策略。每个策略都是一个结构体，其方法定义特定模型或资源的能力（例如`update`或`delete`）。因为您在检查能力时传递了策略方法本身，所以在编译时会捕获拼写错误的名称或不匹配的模型类型：

```rust
user.authorize(PostPolicy::update, &post).await?;
```

<a name="writing-policies"></a>
## 撰写策略

通过用`#[policy]`注释`impl`块来定义策略，通常在以模型命名的单元结构上。每个方法首先接受用户，然后接受模型（如果适用），并返回是否允许该操作。

例如，假设每个`Post`模型存储作者的`user_id`。此策略（位于`src/policies/post.rs`中，或直接与`src/models/post.rs`中的模型一起）仅允许作者更新或删除帖子：

```rust
use laravel::auth::policy;

use crate::models::{Post, User};

pub struct PostPolicy;

#[policy]
impl PostPolicy {
    pub fn update(user: &User, post: &Post) -> bool {
        user.id == post.user_id
    }

    pub fn delete(user: &User, post: &Post) -> bool {
        user.id == post.user_id
    }
}
```

如果您在`src/models/post.rs`中定义策略及其模型，则从`src/models/mod.rs`中重新导出它：

```rust
// src/models/mod.rs
mod post;
mod user;

pub use post::{Post, PostFactory, PostPolicy};
pub use user::{User, UserFactory};
```

如果您希望将策略保留在自己的`src/policies`目录中，请在`src/lib.rs`中声明`policies`模块（如[添加您自己的模块](structure.md#adding-your-own-modules)所述）并从`src/policies/mod.rs`中重新导出每个策略：

```rust
// src/lib.rs
pub mod policies;

// src/policies/mod.rs
mod post;

pub use post::PostPolicy;
```

根据每个方法允许的操作来命名。通常的名称是`view_any`、`view`、`create`、`update`、`delete`、`restore`和`force_delete`，但您可以添加您的应用程序需要的任何能力。

因为`#[policy]`将块中的每个函数都视为一种能力，所以将共享辅助函数放置在单独的`impl`块中，而不使用`#[policy]`：

```rust
#[policy]
impl PostPolicy {
    pub fn update(user: &User, post: &Post) -> bool {
        Self::owns(user, post)
    }

    pub fn delete(user: &User, post: &Post) -> bool {
        Self::owns(user, post)
    }
}

impl PostPolicy {
    fn owns(user: &User, post: &Post) -> bool {
        user.id == post.user_id
    }
}
```

<a name="denying-with-a-message"></a>
### 授权策略响应

返回`false`的策略方法拒绝状态为`403`的操作，并默认消息“此操作未经授权”。要返回自定义拒绝消息，请使用`Access::allow()`和`Access::deny(..)`返回`Access`响应：

```rust
use laravel::auth::{Access, policy};

#[policy]
impl PostPolicy {
    pub fn update(user: &User, post: &Post) -> Access {
        if user.id == post.user_id {
            Access::allow()
        } else {
            Access::deny("You do not own this post.")
        }
    }
}
```

当你想对未经授权的用户（例如另一个团队的私人项目）隐藏是否存在记录时，返回`Access::deny_as_not_found()`，它会返回`404`状态而不是`403`：

```rust
#[policy]
impl ProjectPolicy {
    pub fn view(user: &User, project: &Project) -> Access {
        if user.team_id == project.team_id {
            Access::allow()
        } else {
            Access::deny_as_not_found()
        }
    }
}
```

如果您需要完全不同的 HTTP 状态代码，请调用`Access::deny_with_status(..)`，它会以该状态代码及其标准原因短语进行响应：

```rust
Access::deny_with_status(401)
```

<a name="abilities-without-a-record"></a>
### 不依赖记录的授权规则

有些功能尚不涉及记录，例如创建帖子。他们的方法只需要用户。用户可以在验证电子邮件后创建帖子：

```rust
#[policy]
impl PostPolicy {
    pub fn create(user: &User) -> bool {
        user.email_verified_at.is_some()
    }

    // ...
}
```

不涉及特定模型的功能（例如查看管理仪表板）有自己的策略。例如，假设您的用户有一个`is_admin`列：

```rust
use laravel::auth::policy;

use crate::models::User;

pub struct AdminPolicy;

#[policy]
impl AdminPolicy {
    pub fn view_dashboard(user: &User) -> bool {
        user.is_admin
    }
}
```

<a name="guests"></a>
### 访客

默认情况下，接受`&User`的策略方法会自动拒绝访客而不运行。要明确评估访客，请接受`Option<&User>`，对于未经身份验证的访客，会收到`None`。例如，假设帖子有一个`published`列，因此任何人都可以查看已发布的帖子，而只有作者可以查看草稿：

```rust
#[policy]
impl PostPolicy {
    pub fn view(user: Option<&User>, post: &Post) -> bool {
        post.published || user.is_some_and(|user| user.id == post.user_id)
    }

    // ...
}
```

<a name="before"></a>
### 允许管理员执行所有操作

有时，您可能拥有有权执行策略涵盖的每项操作的管理员。不要在每个方法中都勾选`is_admin`，而是添加一个`before`方法。它接受用户并返回`Option<bool>`：

```rust
#[policy]
impl PostPolicy {
    fn before(user: &User) -> Option<bool> {
        user.is_admin.then_some(true)
    }

    // ...
}
```

`before`方法在策略中的所有其他方法之前自动执行：

- 返回`Some(true)`立即授予权限，而不运行请求的能力方法。
- 返回`Some(false)`立即拒绝许可。
- 返回`None`会跳转到所请求的能力方法（例如`update`或`delete`），因此它可以自行决定。

由于`before`接收`&User`，因此对于未经身份验证的来宾，它会被跳过，从而允许接受`Option<&User>`的来宾可访问方法直接评估来宾。

如果您的`before`检查需要知道正在评估哪种能力（例如，允许管理员执行除永久删除帖子之外的所有操作），请接受方法名称作为第二个`&str`参数：

```rust
#[policy]
impl PostPolicy {
    fn before(user: &User, ability: &str) -> Option<bool> {
        if ability == "force_delete" {
            return None;
        }

        user.is_admin.then_some(true)
    }

    // ...
}
```

<a name="asynchronous-checks"></a>
### 异步检查

当授权检查需要查询数据库时，将策略方法设置为`async`并返回`laravel::Result`。例如，此策略允许作者仅在没有评论的情况下删除帖子：

```rust
use laravel::auth::{Access, policy};

use crate::models::{Comment, Post, User};

#[policy]
impl PostPolicy {
    pub async fn delete(user: &User, post: &Post) -> laravel::Result<Access> {
        if user.id != post.user_id {
            return Ok(Access::deny("You do not own this post."));
        }

        if Comment::query().filter(Comment::post_id.eq(post.id)).exists().await? {
            return Ok(Access::deny("You can't delete a post with comments."));
        }

        Ok(Access::allow())
    }

    // ...
}
```

如果异步策略方法返回`Err`（例如来自失败的数据库查询），Laravel 会因`500`服务器错误而使请求失败，而不是将其视为授权拒绝。

<a name="checking-abilities"></a>
## 检查权限

定义策略后，请在用户类型上使用`authorize`或`can`检查处理函数中的能力，并传递策略方法和任何其他参数。

在处理函数中，通过`Authenticated<User>`提取登录用户并通过[路由模型绑定](models.md#route-model-binding)解析目标模型：

```rust
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::models::{Post, User};
use crate::policies::post::PostPolicy;

pub async fn edit(
    user: Authenticated<User>,
    post: Post,
) -> laravel::Result<Page> {
    user.authorize(PostPolicy::update, &post).await?;

    Ok(inertia::render("Posts/Edit", props! { "post" => &post }))
}

pub async fn show(
    user: Authenticated<User>,
    post: Post,
) -> laravel::Result<Page> {
    let can_delete = user.can(PostPolicy::delete, &post).await?;

    Ok(inertia::render("Posts/Show", props! { "post" => &post, "canDelete" => can_delete }))
}
```

`authorize`在被拒绝时返回错误，因此`?`使用[配置状态和消息](#denying-with-a-message)中止处理函数，而`can`返回`bool`，以便您可以自己分支。

两种方法都来自[预导入模块](prelude.md)导入的`Authorizable`trait，并为每个`Authenticatable`模型自动实现。

对于不采用模型或用户之外的任何附加参数（例如`PostPolicy::create`）的能力，传递`()`作为第二个参数：

```rust
pub async fn create(user: Authenticated<User>) -> laravel::Result<Page> {
    user.authorize(PostPolicy::create, ()).await?;

    Ok(inertia::render("Posts/Create", props! {}))
}
```

<a name="checking-the-current-user"></a>
### 通过 Auth 或 Request 授权

当访客和登录用户都可以访问某个路由时，请调用`Auth<User>`或`Request`上的`can`或`authorize`：

```rust
use laravel::auth::Auth;
use laravel::inertia::Page;
use laravel::prelude::*;

use crate::models::{Post, User};
use crate::policies::post::PostPolicy;

pub async fn show(auth: Auth<User>, post: Post) -> laravel::Result<Page> {
    auth.authorize(PostPolicy::view, &post).await?;

    // ...
}

pub async fn create(request: Request) -> laravel::Result<Page> {
    request.authorize(PostPolicy::create, ()).await?;

    // ...
}
```

除非策略方法接受[`Option<&User>`](#guests)，否则客人将收到`authorize`的`403`和`can`的`false`。

<a name="passing-more-arguments"></a>
### 传递更多参数

当决策依赖于多个模型时，策略方法可以在用户之后接受最多三个附加参数。例如，假设只有当该类别解锁时，作者才可以将帖子移至`Category`：

```rust
use laravel::auth::policy;

use crate::models::{Category, Post, User};

#[policy]
impl PostPolicy {
    pub fn move_to(user: &User, post: &Post, category: &Category) -> bool {
        user.id == post.user_id && !category.locked
    }

    // ...
}
```

按照方法的顺序将两个或三个参数作为元组传递：

```rust
user.authorize(PostPolicy::move_to, (&post, &category)).await?;
```

<a name="authorizing-a-form"></a>
### 表单请求授权

[表单类型](validation.md#authorizing-the-request)可以使用`#[validate(authorize(..))]`自动授权传入的请求，因此您的处理函数不需要调用`authorize`本身。当策略方法需要模型时（例如`/posts/{post}`路由上的`Post`），传递`route("post")`来解析该路由参数并将模型传递给策略：

```rust
use laravel::prelude::*;

use crate::models::Post;
use crate::policies::post::PostPolicy;

#[laravel::input]
#[validate(authorize(PostPolicy::update, route("post")))]
pub struct UpdatePost {
    #[validate(required, max_length(255))]
    title: String,
}

pub async fn update(post: Post, Valid(input): Valid<UpdatePost>) -> laravel::Result<Redirect> {
    // Only users who may update the post get here, with a valid title...

    Ok(Redirect::back())
}
```

`Valid<UpdatePost>`在验证输入之前检查当前用户的`PostPolicy::update`。可能不会更新帖子的用户会收到拒绝响应，而不是验证错误。

对于没有记录的能力，省略参数，如`#[validate(authorize(PostPolicy::create))]`。按照方法的顺序列出几条记录，如`authorize(PostPolicy::move_to, route("post"), route("category"))`。

<a name="checking-types-other-than-users"></a>
### 检查用户以外的类型

策略可能会决定用户以外的类型的能力，例如计划限制其拥有的项目数量的团队。对`impl`为空的类型实现`Authorizable`，先写该类型的策略：

```rust
use laravel::auth::{Authorizable, policy};

use crate::models::Team;

impl Authorizable for Team {}

pub struct ProjectPolicy;

#[policy]
impl ProjectPolicy {
    pub fn create(team: &Team) -> bool {
        team.projects_count < team.project_limit
    }
}
```

然后像检查用户一样检查团队，例如在路由`/teams/{team}/projects`的处理函数中：

```rust
pub async fn store(team: Team) -> laravel::Result<Redirect> {
    team.authorize(ProjectPolicy::create, ()).await?;

    // ...
}
```

策略的每个方法首先采用相同的类型。要检查用户和团队的能力，请为每个用户和团队编写策略。

<a name="sharing-abilities-with-the-frontend"></a>
## 与前端共享能力

您的页面通常需要知道用户可以做什么，以便他们可以对无法编辑的人隐藏**编辑**按钮。检查服务器上的能力并将结果传递到您的视图或Inertia页面。

<a name="sharing-abilities-in-views"></a>
### 在视图中

对于服务器渲染的[视图](views.md)，评估处理函数中的能力并将它们传递给`data!`：

```rust
use laravel::prelude::*;
use laravel::view::View;

use crate::models::{Post, User};
use crate::policies::post::PostPolicy;

pub async fn show(user: Authenticated<User>, post: Post) -> laravel::Result<View> {
    let can = data! {
        update => user.can(PostPolicy::update, &post).await?,
        delete => user.can(PostPolicy::delete, &post).await?,
    };

    Ok(view("posts.show", data! { post, can }))
}
```

然后在模板中的这些布尔值上进行分支：

```html
{% if can.update %}
    <a href="/posts/{{ post.id }}/edit">Edit</a>
{% endif %}
```

对于每个模板需要的能力，在中间件内与[`laravel::view::share`](views.md#sharing-data-with-all-views)共享当前请求。

<a name="sharing-abilities-with-inertia"></a>
### 使用 Inertia

用[Inertia](inertia.md)，将勾选的能力作为属性传递：

```rust
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde_json::json;

use crate::models::{Post, User};
use crate::policies::post::PostPolicy;

pub async fn show(
    user: Authenticated<User>,
    post: Post,
) -> laravel::Result<Page> {
    let can = json!({
        "update": user.can(PostPolicy::update, &post).await?,
        "delete": user.can(PostPolicy::delete, &post).await?,
    });

    Ok(inertia::render("Posts/Show", props! { "post" => &post, "can" => can }))
}
```

对于每个页面都需要的能力，比如用户是否可以发帖，从你的Inertia中间件的[`share`](inertia.md#shared-data)方法中返回，在`src/http/middleware`中：

```rust
use laravel::http::Request;
use laravel::inertia::{self, Props, props};
use serde_json::json;

use crate::models::User;
use crate::policies::post::PostPolicy;

impl inertia::Middleware for HandleInertiaRequests {
    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let user: Option<User> = request.user().await?;

        Ok(props! {
            auth => json!({
                "user": user,
                "permissions": {
                    "post": { "create": request.can(PostPolicy::create, ()).await? },
                },
            }),
        })
    }
}
```

隐藏按钮不保护端点，因此该操作的处理函数仍必须调用`authorize`。

<a name="testing"></a>
## 测试

要测试处理函数的授权，请使用[`acting_as`](authentication.md#testing)作为不同用户发送请求，并检查每个响应：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn only_the_author_may_update_a_post(app: Application) -> laravel::Result<()> {
    let author = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    let other = create!(User {
        name: "Abigail",
        email: "abigail@laravel.com",
        password: "password",
    })
    .await?;

    let post = create!(Post { user_id: author.id, title: "Hello", published: true }).await?;

    app.put(format!("/posts/{}", post.id))
        .acting_as(&other)
        .json(json!({ "title": "Goodbye" }))
        .await
        .assert_forbidden()
        .assert_json_path("message", "You do not own this post.");

    app.put(format!("/posts/{}", post.id))
        .acting_as(&author)
        .json(json!({ "title": "Goodbye" }))
        .await
        .assert_redirect();

    Ok(())
}
```

策略方法是一个普通的函数，因此单元测试也可以使用您在测试中构建的记录直接调用它，如`PostPolicy::update(&user, &post)`。 `before`也在直接调用中运行。
