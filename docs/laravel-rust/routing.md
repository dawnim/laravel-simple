# 路由

- [基本路由](#basic-routing)
    - [默认路由文件](#the-default-route-files)
    - [可用的路由方法](#available-router-methods)
    - [重定向路由](#redirect-routes)
    - [视图和Inertia路由](#view-and-inertia-routes)
    - [列出您的路由](#listing-your-routes)
- [路由参数](#route-parameters)
    - [可选参数](#optional-parameters)
    - [限制参数值](#restricting-parameter-values)
    - [路径参数中的模型](#records-in-route-parameters)
- [链接到路由](#routes-are-identified-by-their-handlers)
- [路由组](#route-groups)
    - [前缀](#prefixes)
    - [中间件](#middleware)
    - [域路由](#domain-routing)
    - [页面元数据](#head-metadata)
- [资源路由](#resource-routes)
    - [只注册一些动作](#partial-resources)
    - [将资源嵌套在其父模块中](#nested-resources)
    - [将资源标记为单一资源](#single-resources)
    - [将中间件添加到某些操作中](#resource-middleware)
- [后备路由](#fallback-routes)
- [模拟表单请求方法](#form-method-spoofing)
- [访问当前路由](#accessing-the-current-route)
- [跨域资源共享](#cors)
- [健康检查路由](#the-health-route)

<a name="basic-routing"></a>
## 基本路由

当有人访问你的应用程序中的页面或提交表单时，Laravel 会查看请求的方法和 URI，例如`GET /greeting`，并找到与其匹配的路由。该路由告诉 Laravel 哪些代码应该处理该请求。最简单的路由将 URI 与返回响应的闭包配对：

```rust
use laravel::prelude::*;

pub fn routes(route: &mut Router) {
    route.get("/greeting", async || "Hello World");
}
```

闭包还可以通过其参数询问它需要什么，Laravel 在请求到来时提供它们。例如，采用`User`的闭包接收 ID 在 URI 中的用户，因此对`/users/1`的请求返回用户 1 的名称。如果没有用户拥有该 ID，Laravel 会返回`404`页面：

```rust
use crate::models::User;

pub fn routes(route: &mut Router) {
    route.get("/users/{user}", async |user: User| user.name);
}
```

闭包对于快速页面来说很方便，但随着应用程序的增长，充满闭包的路由文件会变得难以阅读，因为每个页面的逻辑都位于一个位置。所以大多数路由都指向[处理函数](handlers.md)：`src/http/handlers`下其自己模块中的异步函数。路由文件保留一个简短的 URI 列表，每个处理函数保存一个页面的代码。处理函数的参数是提取器，例如[请求](requests.md)、[服务](container.md)或[路由参数](#route-parameters)，它返回[反应](responses.md)：

```rust
use crate::http::handlers::users;

pub fn routes(route: &mut Router) {
    route.get("/users", users::index);
    route.get("/users/{user}", users::show);
    route.post("/users", users::store);
}
```

<a name="the-default-route-files"></a>
### 默认路由文件

路由文件是一个接收`Router`的函数。您的应用程序将其路由文件保存在`src/routes`中，并将它们注册在`src/app.rs`中：

```rust
Application::configure()
    .with_routing(|routing, _| {
        routing
            .web(routes::web::routes)
            .api(routes::api::routes);
    })
```

对于大多数应用程序，您将首先在`src/routes/web.rs`中定义路由。用`web`注册的路由在`web`[中间件组](middleware.md#middleware-groups)内运行，提供会话、加密cookie和[CSRF保护](csrf.md)。

如果其他应用程序、脚本或服务将调用您应用程序的 API，请在`src/routes/api.rs`中定义这些路由。用`api`注册的路由是无状态的，并且在`api`中间件组内运行。 Laravel 将`/api`添加到`src/routes/api.rs`中每个 URI 的开头，因此该文件中定义的`/users`路由响应`/api/users`。您可以用`api_prefix`更改前缀：

```rust
routing.api(routes::api::routes).api_prefix("/api/v1");
```

要注册不运行任何组的路径文件，请使用`routes`。它的路由没有会话，没有CSRF检查，也没有前缀，所以你自己选择他们的中间件：

```rust
// src/app.rs
.with_routing(|routing, _| {
    routing
        .web(routes::web::routes)
        .api(routes::api::routes)
        .routes(routes::webhooks::routes);
})
```

```rust
// src/routes/webhooks.rs
use laravel::prelude::*;

use crate::http::handlers::webhooks;
use crate::http::middleware::verify_stripe_signature;

pub fn routes(route: &mut Router) {
    route.middleware(verify_stripe_signature).group(|route| {
        route.post("/webhooks/stripe", webhooks::stripe);
    });
}
```

您可以多次调用`web`、`api`和`routes`，将您的路由分割到多个文件中。

闭包的第二个参数是应用程序的配置，因此您可以仅在某些环境中注册某些路由：

```rust
.with_routing(|routing, config| {
    routing.web(routes::web::routes);

    if config.app.debug {
        routing.web(routes::debug::routes);
    }
})
```

<a name="available-router-methods"></a>
### 可用的路由方法

路由器对每个 HTTP 动词都有一个方法：

```rust
route.get(uri, handler);
route.post(uri, handler);
route.put(uri, handler);
route.patch(uri, handler);
route.delete(uri, handler);
route.options(uri, handler);
```

`GET`路由也响应`HEAD`。要响应多种方法，请使用`on`。要响应每种方法，请使用`any`：

```rust
use laravel::http::Method;

route.on(&[Method::GET, Method::POST], "/search", search::show);
route.any("/webhooks/stripe", webhooks::stripe);
```

<a name="redirect-routes"></a>
### 重定向路由

仅重定向到另一个 URI 的路由不需要处理函数。用`redirect`代替`302`，或者用`permanent_redirect`代替`301`：

```rust
route.redirect("/here", "/there");
route.permanent_redirect("/here", "/there");
```

当您重命名网站的一部分时，重定向尤其方便。假设您的博客帖子从`/posts`移至`/articles`。访问者和搜索引擎仍然保留旧链接，因此将它们重定向到新链接。目的地可以使用与旧 URI 相同的参数：

```rust
route.permanent_redirect("/posts/{post}", "/articles/{post}");
route.permanent_redirect("/blog/{*slug}", "https://blog.example.com/{*slug}");
```

第二个重定向使用通配符参数`{*slug}`，它捕获路径的其余部分、斜杠等。因此，`/blog/2026/hello-world`重定向到`https://blog.example.com/2026/hello-world`，当您将网站的整个部分移动到另一个域时，这很方便。

<a name="view-and-inertia-routes"></a>
### 视图和Inertia路由

有些页面背后没有逻辑，例如“关于”页面或“定价”页面，其内容完全位于其模板中。编写一个只渲染页面的处理函数会添加一个没有任何内容的函数，因此路由本身可能会渲染[视图](views.md)或[Inertia](inertia.md)页面。将`view`与视图名称一起使用，或将`inertia`与页面组件的名称一起使用：

```rust
route.view("/about", "about");
route.inertia("/pricing", "Pricing");
```

视图只接收数据[与每个视图共享](views.md#sharing-data-with-all-views)，页面只接收数据[共享属性](inertia.md#shared-data)。如需更多数据，请编写处理函数。这些路由和重定向路由没有到[链接到](#routes-are-identified-by-their-handlers)的处理函数，因此通过它们的 URI 链接到它们。

<a name="listing-your-routes"></a>
### 列出您的路由

`route:list`[控制台命令](console.md)为您提供应用程序定义的每条路由的概述：

```shell
laravel route:list
```

您还可以向命令添加一些选项。 `-v`显示每个路由的中间件，`--json`将列表打印为脚本和其他工具的 JSON。要仅查看部分路由，请使用`--path=admin`按 URI 过滤列表，或使用`--handler=users`按处理函数过滤列表。

<a name="route-parameters"></a>
## 路由参数

要捕获 URI 的一段（例如用户 ID），请在大括号中定义路由参数：

```rust
route.get("/users/{user}", users::show);
route.get("/posts/{post}/comments/{comment}", comments::show);
```

处理函数使用`Params`提取器接收参数，该提取器将每个参数解析为您指定的类型，例如`u64`或`String`。多个参数以元组形式到达，按照 URI 命名它们的顺序：

```rust
use laravel::prelude::*;

pub async fn show(Params(id): Params<u64>) -> String {
    format!("User {id}")
}

pub async fn show_comment(Params((post, comment)): Params<(u64, u64)>) -> String {
    format!("Comment {comment} on post {post}")
}
```

如果参数未解析为其类型，例如将`u64`解析为`/users/taylor`，则请求将获得`404`，并且您的处理函数永远不会运行。

通配符参数写为`{*path}`，捕获 URI 的其余部分，包括斜杠：

```rust
route.get("/files/{*path}", files::show);
```

当多个路由与一个 URI 匹配时，Laravel 一次对它们进行一段比较。固定段如`create`胜过参数如`{user}`，参数胜过通配符如`{*path}`。因此，即使您先注册了`/users/{user}`，`/users/create`也会到达`/users/create`路由。

<a name="optional-parameters"></a>
### 可选参数

在参数名称中添加`?`，使其成为可选段。可选参数必须位于 URI 的末尾：

```rust
route.get("/archive/{year?}/{month?}", archive::show);
```

该路由匹配`/archive`、`/archive/2026`、`/archive/2026/10`。为每个可选参数指定`Option`类型，并在处理函数中选择默认值。该处理函数接收结构中的参数，这使它们保持命名和组织，因此`params.year`不能与`params.month`混淆：

```rust
use laravel::prelude::*;

#[derive(Deserialize)]
pub struct ArchiveParams {
    year: Option<u16>,
    month: Option<u8>,
}

pub async fn show(Params(params): Params<ArchiveParams>) -> String {
    match params.year {
        Some(year) => format!("Archive for {year}, month {:?}", params.month),
        None => "All archives".to_owned(),
    }
}
```

元组也可以工作，并且当您有一个或两个参数时会更短。例如，`Params<(u16, Option<u8>)>`适合`/archive/{year}/{month?}`。

<a name="restricting-parameter-values"></a>
### 限制参数值

不解析为类型的参数是`404`，所以你选择的类型也是参数的约束。要仅接受一组固定值（例如存储后端的类别），请接收枚举形式的参数：

```rust
use laravel::prelude::*;

#[derive(Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Category {
    Movies,
    Songs,
    Paintings,
}

pub async fn show(Params(category): Params<Category>) -> &'static str {
    match category {
        Category::Movies => "Movies",
        Category::Songs => "Songs",
        Category::Paintings => "Paintings",
    }
}
```

当此处理函数位于`/categories/{category}`时，`/categories/songs`到达处理函数，而`/categories/podcasts`是`404`。

<a name="records-in-route-parameters"></a>
### 路径参数中的模型

当参数保存模型的键时，例如`/posts/{post}`中的帖子ID，将[模型](models.md#route-model-binding)作为处理函数参数。在你的处理函数运行之前，Laravel 会自动从数据库中检索具有该 ID 的帖子并将其传入。如果没有帖子具有该 ID，Laravel 会以`404`响应，并且你的处理函数永远不会运行：

```rust
use crate::models::Post;

pub async fn show(post: Post) -> String {
    post.title
}
```

要通过其他字段（例如其 slug）查找帖子，请在冒号后命名该字段，如`/blog/{post:slug}`。要了解有关通过 ID 以外的方式查找模型的更多信息，请查看模型指南的[自定义密钥](models.md#customizing-the-key)部分。

要查找处理函数参数之外的模型（例如在中间件中），请使用参数名称调用`request.model`：

```rust
let post: Post = request.model("post").await?;
```

处理函数可以将模型和其他路由参数一起使用。以模型为自身参数，其他参数带`Params`。结构在这里效果最好，因为它只命名您想要的参数而忽略模型的参数。例如，对于`/posts/{post}/comments/{sort}`上的路由：

```rust
use laravel::prelude::*;

use crate::models::Post;

#[derive(Deserialize)]
pub struct CommentParams {
    sort: String,
}

pub async fn index(post: Post, Params(params): Params<CommentParams>) -> String {
    format!("Comments on {}, sorted by {}", post.title, params.sort)
}
```

<a name="routes-are-identified-by-their-handlers"></a>
## 链接到路由

您可以通过其处理函数（您注册它的函数）链接到路由。在处理函数或中间件中，将处理函数和任何参数传递给`route!`或`redirect!`（两者都在[预导入模块](prelude.md)中）：

```rust
let url = route!(users::show, 1)?; // http://localhost/users/1

let response = redirect!(users::show, 1);
```

您可以传递模型来代替其 ID。 Laravel 用模型的路由键填充参数，这是它的 ID，除非你有[定制钥匙](models.md#customizing-the-key)：

```rust
let url = route!(posts::show, &post)?; // http://localhost/posts/42

let response = redirect!(posts::show, &post);
```

对于具有多个参数的路由，请按照 URI 命名的顺序传递它们，或者按名称传递`key = value`：

```rust
// http://localhost/posts/42/comments/7
let url = route!(comments::show, &post, &comment)?;
```

由于您的链接指向处理函数而不是 URI，因此您可以更改路由的 URI，而无需触及链接到它的任何代码。如果您重命名或删除处理函数，编译器会显示仍然使用它的每个`route!`和`redirect!`调用。

如果需要在[模板](templates.md#urls)中生成URL，请传递`route`处理函数的路径，按照`route:list`打印的方式编写，然后是路由的参数：

```html
<a href="{{ route("posts::show", post) }}">{{ post.title }}</a>
```

要了解有关生成 URL 的更多信息，包括添加查询字符串和创建签名 URL，请查看[URL生成文档](urls.md)。

<a name="route-groups"></a>
## 路由组

路由组允许许多路由共享属性，例如前缀或中间件，而无需在每个路由上重复它们。您也可以将一个组放置在另一个组内。内部组的前缀添加在外部组的前缀之后，并且内部组的路由运行两个组中的中间件。

<a name="prefixes"></a>
### 前缀

`prefix`方法为组中的每条路由添加URI前缀。例如，您可能希望每个管理路由都以`/admin`开头：

```rust
route.prefix("/admin").group(|route| {
    route.get("/users", admin::users::index); // Matches "/admin/users"...
});
```

<a name="middleware"></a>
### 中间件

要将[中间件](middleware.md)分配给组中的每条路由，请在`group`之前调用`middleware`。您可以将其与其他属性结合使用：

```rust
use laravel::auth::Authenticate;

route.prefix("/admin").middleware(Authenticate).group(|route| {
    route.get("/", admin::dashboard);
    route.get("/reports", admin::reports);
});
```

您还可以将中间件分配给单个路由。在组内，路由在组的中间件之后运行自己的中间件。在这里，每个管理页面都需要登录用户，计费页面还需要经过验证的电子邮件地址：

```rust
use laravel::auth::{Authenticate, RequireVerifiedEmail};

route.prefix("/admin").middleware(Authenticate).group(|route| {
    route.get("/", admin::dashboard);
    route.get("/billing", admin::billing).middleware(RequireVerifiedEmail);
});
```

有时，组中的一条路由不应运行该组的中间件之一。调用该路由上的`without_middleware`。此状态页面位于`/admin`下，但任何人都可以看到它：

```rust
route.prefix("/admin").middleware(Authenticate).group(|route| {
    route.get("/", admin::dashboard);
    route.get("/status", admin::status).without_middleware::<Authenticate>();
});
```

`without_middleware`也适用于`web`和`api`组的中间件，例如CSRF保护，以及在`group`之前调用它时对整个组有效。要了解更多信息，请查看中间件指南的[不包括中间件](middleware.md#excluding-middleware)部分。

<a name="domain-routing"></a>
### 域路由

使用`domain`将群组限制为主机。域可以捕获主机的一部分作为参数，例如多租户应用程序中的每个客户的帐户：

```rust
route.domain("admin.example.com").group(|route| {
    route.get("/dashboard", admin::dashboard);
});

route.domain("{account}.example.com").group(|route| {
    route.get("/users/{user}", users::show);
});
```

第二组匹配`acme.example.com/users/42`。它的处理函数从域接收帐户以及从路径接收用户。域参数优先：

```rust
use laravel::prelude::*;

pub async fn show(Params((account, user)): Params<(String, u64)>) -> String {
    format!("User {user} on the {account} account")
}
```

带域的路由优先于不带域的路由。在带有域名的路由中，第一个注册的路由获胜，因此在`{account}.example.com`等模式之前注册特定主机。

> [!WARNING]
> 在生产环境中，Laravel 只响应发往`APP_URL`中的主机及其子域的请求。如果域名路由使用其他域（例如`APP_URL`为`https://example.com`时使用`example.org`），请将该域加入[可信主机](middleware.md#trusting-hosts)，否则 Laravel 会返回`400`。

当您链接到这些域之一上的路由时，请首先传递域的参数，然后传递路径的参数：

```rust
let url = route!(users::show, "acme", 42)?; // http://acme.example.com/users/42
```

要了解更多信息，请查看 URL 生成指南的[域参数](urls.md#domain-parameters)部分。

<a name="head-metadata"></a>
### 页面元数据

`with_head`给出一条路由或一个组的[页面元数据](head.md)，例如它的标题：

```rust
use laravel::head::{Head, Robots};

route.get("/", welcome::show).with_head(Head::new().title("Welcome"));

route.with_head(Head::new().robots(Robots::None)).prefix("/admin").group(|route| {
    route.get("/dashboard", admin::dashboard).with_head(Head::new().title("Dashboard"));
});
```

当路由及其组都设置相同的标签（例如标题）时，Laravel 将使用路由的值。处理函数仍然可以通过调用[`head::merge`](head.md)来更改其自己页面的任何标签。

<a name="resource-routes"></a>
## 资源路由

大多数应用程序的模型需要相同的创建、读取、更新和删除 (CRUD) 路由集。例如，照片库需要一个列出照片的页面、一个用于上传新照片的表单、一个显示单张照片的页面以及用于编辑和删除照片的路由。为每个模型注册这七个路由会重复，因此 Laravel 可以一次注册所有路由。编写一个以动作命名的[处理函数](handlers.md)模块，并将该模块注册为`resource!`：

```rust
use laravel::routing::resource;

use crate::http::handlers::photos;

pub fn routes(route: &mut Router) {
    resource!(photos);
}
```

`photos`中每个具有操作名称的公共函数都会获取该操作的路由：

| 方法 | URI | 处理函数 |
| --- | --- | --- |
| `GET` | `/photos` | `photos::index` |
| `GET` | `/photos/create` | `photos::create` |
| `POST` | `/photos` | `photos::store` |
| `GET` | `/photos/{photo}` | `photos::show` |
| `GET` | `/photos/{photo}/edit` | `photos::edit` |
| `PUT`, `PATCH` | `/photos/{photo}` | `photos::update` |
| `DELETE` | `/photos/{photo}` | `photos::destroy` |

没有`create`或`edit`的模块，例如API模块，只能获取其他路由。

由于路由为普通路由，因此其管理人员可能会将照片拍为[模型](#records-in-route-parameters)。 Laravel 通过`{photo}`参数查找照片，或者响应`404`，您可以通过模型本身链接到路由：

```rust
// src/http/handlers/photos.rs
use crate::models::Photo;

pub async fn show(photo: Photo) -> String {
    photo.title
}
```

```rust
let url = route!(photos::show, &photo)?; // http://localhost/photos/42
```

资源的名称来自模块的名称，下划线写成破折号，所以`blog_posts`路由`/blog-posts/{blog_post}`。参数是名称的单数，因此`photos`有`{photo}`，`categories`有`{category}`。

<a name="partial-resources"></a>
### 只注册一些动作

有时您只需要某些资源的路由。例如，发票可以列出和查看，但从未编辑，因此您可以列出所需的操作，就像编写`use`声明一样。当您需要大部分操作时，用`except`来命名要省略的操作会更短。这里，照片获取除`create`和`edit`形式之外的所有路由：

```rust
use laravel::routing::{Action, resource};

resource!(invoices::{index, show});
resource!(photos).except([Action::Create, Action::Edit]);
```

<a name="nested-resources"></a>
### 将资源嵌套在其父模块中

有些资源只有在另一个资源内部才有意义。例如，照片库中的每条评论都会发布在照片上。您可以在`/photos/42/comments`处列出对照片 42 的评论，并在`/photos/42/comments/7`处显示一条评论。要嵌套这样的资源，请将其处理函数放入父模块内的模块中。评论处理函数位于`src/http/handlers/photos/comments.rs`中，从照片模块声明：

```rust
// src/http/handlers/photos.rs
pub mod comments;
```

然后注册嵌套模块。 Laravel 从两个模块构建每个 URI：

```rust
resource!(photos::comments);
```

| 方法 | URI | 处理函数 |
| --- | --- | --- |
| `GET` | `/photos/{photo}/comments` | `photos::comments::index` |
| `GET` | `/photos/{photo}/comments/create` | `photos::comments::create` |
| `POST` | `/photos/{photo}/comments` | `photos::comments::store` |
| `GET` | `/photos/{photo}/comments/{comment}` | `photos::comments::show` |
| `GET` | `/photos/{photo}/comments/{comment}/edit` | `photos::comments::edit` |
| `PUT`, `PATCH` | `/photos/{photo}/comments/{comment}` | `photos::comments::update` |
| `DELETE` | `/photos/{photo}/comments/{comment}` | `photos::comments::destroy` |

您的处理人员可能会将照片和评论作为模型。 Laravel 查找`{photo}`的照片和`{comment}`的评论：

```rust
// src/http/handlers/photos/comments.rs
use crate::models::{Comment, Photo};

pub async fn show(photo: Photo, comment: Comment) -> String {
    format!("{} on {}", comment.body, photo.title)
}
```

一旦评论存在，它自己的 ID 通常就足以找到它，而不需要前面的照片 ID。在这种情况下，如果您想要较短的 URI，请调用`shallow`。然后，单个评论的路由会保留照片，而列出和创建评论的路由则保留它，因为它们需要知道评论属于哪张照片：

```rust
resource!(photos::comments).shallow();
```

| 方法 | URI | 处理函数 |
| --- | --- | --- |
| `GET` | `/photos/{photo}/comments` | `photos::comments::index` |
| `GET` | `/photos/{photo}/comments/create` | `photos::comments::create` |
| `POST` | `/photos/{photo}/comments` | `photos::comments::store` |
| `GET` | `/comments/{comment}` | `photos::comments::show` |
| `GET` | `/comments/{comment}/edit` | `photos::comments::edit` |
| `PUT`, `PATCH` | `/comments/{comment}` | `photos::comments::update` |
| `DELETE` | `/comments/{comment}` | `photos::comments::destroy` |

并非处理函数的每个文件夹都是父资源。例如，如果您将管理页面保留在`src/http/handlers/admin/`中，则`resource!(admin::users)`会将`admin`视为父级并路由`/admin/{admin}/users`。在这种情况下，由于`admin`不是实际资源，因此导入模块并添加`/admin`前缀和[组](#prefixes)：

```rust
use crate::http::handlers::admin::users;

route.prefix("/admin").group(|route| {
    resource!(users); // /admin/users, /admin/users/{user}, ...
});
```

<a name="single-resources"></a>
### 将资源标记为单一资源

有些资源并不是事物的列表。每个用户只有一个个人资料，因此其 URI 中不需要 ID：`/profile`显示登录用户的个人资料，`/profile/edit`显示更改它的表单。要注册这样一个 URI 中没有 ID 的资源，请调用`single`：

```rust
resource!(profile).single();
```

通过`profile`模块中的`show`、`edit`、`update`处理函数，将注册这些路由：

| 方法 | URI | 处理函数 |
| --- | --- | --- |
| `GET` | `/profile` | `profile::show` |
| `GET` | `/profile/edit` | `profile::edit` |
| `PUT`, `PATCH` | `/profile` | `profile::update` |

单个资源可以具有除`index`之外的任何操作，因为只列出其中之一。

<a name="resource-middleware"></a>
### 将中间件添加到某些操作中

`resource!`返回资源的路由，因此您可以使用`middleware`将[中间件](middleware.md)添加到所有资源，或者使用`middleware_for`仅添加到其中的部分操作。要阻止某些操作运行组的中间件之一，请调用`without_middleware_for`。在此示例中，任何人都可以浏览照片，但只有具有经过验证的电子邮件地址的登录用户才能上传、更改或删除照片：

```rust
use laravel::auth::{Authenticate, RequireVerifiedEmail};
use laravel::routing::{Action, resource};

route.middleware(Authenticate).group(|route| {
    resource!(photos)
        .middleware_for(
            [Action::Store, Action::Update, Action::Destroy],
            RequireVerifiedEmail,
        )
        .without_middleware_for::<Authenticate>([Action::Index, Action::Show]);
});
```

<a name="fallback-routes"></a>
## 后备路由

如果没有后备，没有匹配路由的请求将获得`404`页面。 `fallback`方法定义了一个处理这些请求的路由：

```rust
route.fallback(pages::not_found);
```

您的应用程序的后备`async || laravel::abort(404)`，用其Inertia[错误页面](errors.md#error-pages)呈现未知页面。 Web 路由文件中的后备运行`web`中间件组，就像文件的其他路由一样。后备仅处理其组前缀下的 URI，因此，例如，API 的后备处理`/api/..`，而您的 Web 后备处理其他所有内容。

<a name="static-files"></a>
在请求到达你的后备之前，Laravel 会从你的`public`目录中提供一个匹配的文件（如果有的话）。

<a name="form-method-spoofing"></a>
## 模拟表单请求方法

HTML 表单只能发送`GET`和`POST`个请求。要从表单调用`PUT`、`PATCH`或`DELETE`路由，请添加隐藏的`_method`字段。 Laravel 使用它的值作为请求方法：

```html
<form action="/posts/1" method="POST">
    <input type="hidden" name="_method" value="DELETE">
    {{ csrf_field() }}
</form>
```

在上传文件的表单中，在文件输入前加上`_method`。 [Inertia](inertia.md)和其他JavaScript客户端发送真实的`PUT`、`PATCH`和`DELETE`请求，因此它们不需要`_method`。

<a name="accessing-the-current-route"></a>
## 访问当前路由

有时处理函数以外的代码需要知道匹配的是哪个路由，例如[中间件](middleware.md)只适用于某些页面。要从请求中读取域或路径参数，请调用`request.route`。它为您提供字符串形式的参数，或者当路由没有此类参数时为`None`：

```rust
if let Some(account) = request.route("account") {
    tracing::info!(account, "Serving an account page");
}
```

如果您需要其他类型的参数，例如数字，请使用`route_as`代替该类型。就像处理函数的`Params`一样，当值不适合类型时，它会响应`404`：

```rust
let user_id: u64 = request.route_as("user")?;
```

`current_route`方法返回与请求匹配的路由，`route_is`告诉您给定的处理函数是否处理它：

```rust
if let Some(route) = request.current_route() {
    route.uri();     // "/users/{user}"
    route.handler(); // "app::http::handlers::users::show"
}

if request.route_is(users::show) {
    // ...
}
```

全局中间件在路由之前运行，所以`current_route()`在那里返回`None`。路由中间件和处理函数会看到匹配的路由。

<a name="cors"></a>
## CORS

当另一个域上的 JavaScript 调用您的应用程序（例如调用您的 API 的单页应用程序）时，浏览器首先会询问您是否允许。 Laravel 使用[配置](configuration.md)的`cors`部分为您回答这些跨源资源共享（CORS）请求。默认情况下，任何始发地都可以调用`api/*`下的路由。

要更改谁可以呼叫您的申请，请编辑您的申请的`src/config/cors.rs`[配置文件](configuration.md#config-files)。本例添加`webhooks/*`条路径，只允许`https://app.example.com`条，并让请求携带cookie：

```rust
// src/config/cors.rs
use laravel::config;
use laravel::config::cors::{Allowed, Cors};
use laravel::time::ToSpan;

#[config::section]
fn cors() -> Cors {
    Cors {
        paths: vec!["api/*".to_owned(), "webhooks/*".to_owned()],
        methods: Allowed::Any,
        origins: Allowed::only(["https://app.example.com"]),
        origin_patterns: Vec::new(),
        headers: Allowed::Any,
        exposed_headers: Vec::new(),
        max_age: Some(0.seconds().into()),
        credentials: true,
    }
}
```

| 领域 | 它允许什么 | 默认 |
| --- | --- | --- |
| `paths` | 响应跨域请求的路径，其中`*`为通配符 | `api/*` |
| `origins` | 可能调用您的应用程序的来源，其中`*`是通配符：`https://*.example.com` | 任何 |
| `origin_patterns` | 其他来源的正则表达式：`OriginPattern::new(r"https://pr-\d+\.preview\.dev")` | 无 |
| `methods` | 他们可能使用的方法 | 任何 |
| `headers` | 他们可能发送的请求标头 | 任何 |
| `exposed_headers` | 他们的 JavaScript 可能读取的响应标头 | 无 |
| `max_age` | 浏览器可以缓存预检答案多长时间 | 无 |
| `credentials` | 请求是否可以携带cookie | `false` |

<a name="the-health-route"></a>
## 健康检查路由

您的应用程序在`src/app.rs`中设置的`/up`处应答来自负载均衡器和正常运行时间监视器的运行状况检查：

```rust
.with_routing(|routing, _| {
    routing
        .web(routes::web::routes)
        .api(routes::api::routes)
        .health("/up");
})
```

一旦您的应用程序启动，它会响应`200`，如果无法启动，例如当程序包的启动检查失败时，它会响应`503`。它在任何中间件之前运行，因此可以通过 IP 地址进行探测。

健康路由不会检查您的数据库。如果您的应用程序在数据库关闭时不应处理请求，请在`src/app.rs`中的`booted`回调中查询数据库。如果查询失败，应用程序不会启动：

```rust
use laravel::db;

Application::configure()
    .booted(async |_| {
        db::query!("SELECT 1").statement().await?;

        Ok(())
    })
```
