# 处理函数

- [简介](#introduction)
- [编写处理函数](#writing-handlers)
    - [基本处理函数](#basic-handlers)
    - [处理函数和路由](#handlers-and-routes)
- [处理函数参数](#handler-arguments)
    - [当函数无法处理请求时](#when-a-function-cant-handle-requests)

<a name="introduction"></a>
## 简介

您可以将其组织在处理函数中，而不是在路由文件中将所有请求处理编写为闭包。处理函数是处理请求的异步函数，相关处理函数一起存在于模块中。例如，`posts`模块可能包含列出、显示和创建博客文章的处理函数。您的应用程序将这些模块保存在`src/http/handlers`目录中。

<a name="writing-handlers"></a>
## 编写处理函数

<a name="basic-handlers"></a>
### 基本处理函数

处理函数通过其参数询问它需要什么，并返回[反应](responses.md)。例如，这里有`src/http/handlers/posts.rs`中的`posts`模块。它的`index`处理函数列出了每个帖子，`show`显示单个帖子，`store`从提交的表单创建一个帖子：

```rust
use laravel::inertia::{self, Page, props};
use laravel::model::create;
use laravel::prelude::*;

use crate::models::Post;

#[laravel::input(fills = Post)]
#[validate(authenticated)]
pub struct NewPost {
    #[validate(required, max_length(255))]
    pub title: String,
    #[validate(required)]
    pub body: String,
}

pub async fn index() -> laravel::Result<Page> {
    let posts = Post::all().await?;

    Ok(inertia::render("Posts/Index", props! { posts }))
}

pub async fn show(post: Post) -> Page {
    inertia::render("Posts/Show", props! { post })
}

pub async fn store(Valid(input): Valid<NewPost>) -> laravel::Result<Redirect> {
    let post = create!(Post { ..input }).await?;

    Ok(redirect!(show, &post))
}
```

每个处理函数只接受它需要的参数，Laravel 在请求到来时提供它们：

- `show`接[发布路由的 URI 名称](models.md#route-model-binding)，如42号接`/posts/42`。如果没有帖子具有该 ID，Laravel 将响应`404`页面，并且`show`永远不会运行。
- `store`在[已验证](validation.md)之后获取表单的输入。如果输入无效，Laravel 会将用户发送回带有错误的表单。否则，`store`创建帖子并重定向到新帖子的页面。

每个处理函数返回`laravel::Result`，因此它可以在任何错误上使用`?`。当处理函数返回错误时，Laravel [渲染](errors.md)将错误作为响应，例如错误页面。

一旦你编写了一个模块，在`src/http/handlers/mod.rs`中声明它，这样你的路由文件就可以使用它的处理函数：

```rust
pub mod posts;
```

<a name="handlers-and-routes"></a>
### 处理函数和路由

编写完处理函数后，在路由文件中为其指定一条路由，例如`src/routes/web.rs`。当请求与路由的 URI 匹配时，Laravel 会根据请求构建处理函数的参数并调用处理函数：

```rust
use laravel::prelude::*;

use crate::http::handlers::posts;

pub fn routes(route: &mut Router) {
    route.get("/posts", posts::index);
    route.get("/posts/{post}", posts::show);
    route.post("/posts", posts::store);
}
```

由于每个路由都由其处理函数标识，因此您可以通过命名其处理函数来链接到路由。例如，`route!(posts::show, &post)?`返回帖子的URL，例如`http://example.com/posts/42`。要了解更多信息，请查看路由指南的[链接到路由](routing.md#routes-are-identified-by-their-handlers)部分。

某些处理函数应仅针对某些用户运行，例如创建帖子的处理函数，只有登录用户才能访问。要在处理函数运行之前检查请求，请将[中间件](middleware.md)附加到处理函数的路由中。例如，`Authenticate`将访客重定向到您的登录页面：

```rust
use laravel::auth::Authenticate;

route.post("/posts", posts::store).middleware(Authenticate);
```

许多模块都拥有相同的一组处理函数：`index`、`create`、`store`、`show`、`edit`、`update`和`destroy`，它们列出、创建、显示、更改和删除模型。您可以使用`resource!(posts)`一次性注册所有路由，而不是为每个路由注册一条路由。要了解更多信息，请查看路由指南的[资源路由](routing.md#resource-routes)部分。

<a name="handler-arguments"></a>
## 处理函数参数

处理函数可以采用任意数量的参数。每个参数都是一个提取器：Laravel 在调用处理函数之前根据请求构建的类型。如果 Laravel 无法构建参数，它会响应而不调用处理函数。例如，当帖子不存在时，它会响应`404`；当输入无效时，它会重定向回表单。

这些是处理函数最常采用的参数：

| 论证 | 它是什么 |
| --- | --- |
| 一个模型，如`Post` | 以它发现的[路由参数](models.md#route-model-binding)命名的模型。 |
| `Authenticated<User>` | [登录用户](authentication.md#retrieving-the-logged-in-user)。它将访客重定向到您的登录页面。 |
| `Auth<User>` | [认证](authentication.md)状态，用于登录和注销用户，以及访客也可以看到的页面。 |
| `Valid<T>` | 请求的输入，[已验证](validation.md)变为`T`。 |
| `Query<T>` | [查询字符串](requests.md#query-string-input)，解析为`#[laravel::query]`结构体`T`。 |
| `Request` | [请求](requests.md)及其输入、[会话](session.md)至`request.session()`以及登录用户至`request.user()`。 |
| `Session` | 请求的[会话](session.md)，在`web`组中的路由上。 |
| `Params<T>` | [路由参数](routing.md#route-parameters)。 |
| `Inject<T>` | 容器中的一个[服务](container.md)。 |
| `Section<T>` | 你自己的[配置部分](configuration.md#your-own-config-sections)之一。 |
| `Inertia` | 请求的[Inertia](inertia.md)状态，对于`inertia::render`之外的页面选项。 |

`Valid<T>`和`Request`都读取请求的body，且一个body只能读取一次。因此处理函数只能采用其中一个，并且它必须是处理函数的最后一个参数。例如，此处理函数更新登录用户的个人资料。它首先考虑用户，最后考虑验证的表单：

```rust
use laravel::model::update;
use laravel::prelude::*;

use crate::models::User;

#[laravel::input(fills = User)]
#[validate(authenticated)]
pub struct EditProfile {
    #[validate(required, max_length(255))]
    pub name: String,
}

pub async fn update(
    Authenticated(mut user): Authenticated<User>,
    Valid(input): Valid<EditProfile>,
) -> laravel::Result<Redirect> {
    update!(user { ..input }).await?;

    Ok(Redirect::back())
}
```

处理者也可以拿取任何Axum提取器。然而，更喜欢 Laravel 的`Query<T>`和`Valid<T>`而不是Axum的`Query`和`Form`提取器。当输入无效时，Axum的`Query`和`Form`以纯文本响应并跳过您的应用程序的[错误处理](errors.md)，因此用户永远不会看到他们的错误。使用 Laravel 的`Query<T>`、`Valid<T>`和`Request::parse`，表单在重定向后返回错误，JSON 客户端获得结构化 JSON 错误，查询结构干净地删除错误的可选过滤器。

<a name="when-a-function-cant-handle-requests"></a>
### 当函数无法处理请求时

如果路由的处理函数接受 Laravel 无法构建的参数，或者以错误的顺序接受其参数，则该路由将无法编译，并出现错误“此函数无法处理请求”。通常的原因是读取正文的参数，例如`Request`，放置在另一个参数之前。该错误并没有说明哪个参数是错误的，因此将`#[debug_handler]`添加到处理函数中以找出：

```rust
use laravel::prelude::*;
use laravel::routing::debug_handler;

#[debug_handler]
pub async fn update(request: Request, session: Session) -> Redirect {
    // Save the form, then redirect...
    todo!()
}
```

对于`#[debug_handler]`，编译器指向`Request`并表示它不能出现在最后一个参数之前。要固定处理函数，请将`request`移到`session`之后。您可以保留`#[debug_handler]`，因为它只在编译时添加检查。
