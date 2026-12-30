# 视图

- [简介](#introduction)
- [创建和渲染视图](#creating-and-rendering-views)
    - [嵌套视图目录](#nested-view-directories)
    - [判断视图是否存在](#determining-if-a-view-exists)
    - [将视图渲染为字符串](#rendering-a-view-to-a-string)
- [将数据传递给视图](#passing-data-to-views)
    - [与所有视图共享数据](#sharing-data-with-all-views)
    - [传递标记](#passing-markup)
- [渲染片段](#rendering-fragments)
- [重新加载和部署视图](#reloading-views)
- [来自包的视图](#views-from-packages)
- [其他模板引擎](#other-template-engines)
- [测试视图](#testing-views)

<a name="introduction"></a>
## 简介

从路由处理函数中将整个 HTML 文档作为字符串返回是不切实际的。视图将您的 HTML 分成`resources/views`下的专用文件，让您的处理函数专注于加载页面所需的数据。

Laravel 的视图是用[Jinja](https://jinja.palletsprojects.com)语法编写的[模板](templates.md)，它们渲染的每个值都会自动进行 HTML 转义。例如`resources/views/greeting.html`中的一个简单的问候语视图如下所示：

```html
<!-- resources/views/greeting.html -->

<html>
    <body>
        <h1>Hello, {{ name }}</h1>
    </body>
</html>
```

新的 Laravel 应用程序的大部分 UI 都是使用[Inertia](inertia.md)和 React 构建的，这最适合交互式 Web 应用程序。每当您需要服务器呈现的 HTML 页面（包括使用[HTMX](https://htmx.org)等工具）以及Inertia的[根视图](inertia.md#the-root-view)和 HTML [电子邮件](mail.md)时，视图仍然很有用。

> [!NOTE]
> 正在寻找有关模板语法的详细信息，例如循环、布局、过滤器和组件？查看[模板指南](templates.md)。

<a name="creating-and-rendering-views"></a>
## 创建和渲染视图

要创建视图，请将扩展名为`.html`的文件放入`resources/views`中，然后使用`view`函数从处理函数返回它：

```rust
use laravel::prelude::*;
use laravel::view::View;

pub async fn show() -> View {
    view("greeting", data! { name => "James" })
}
```

第一个参数是视图的名称（其在`resources/views`内的路径，不带`.html`扩展名），第二个参数是要传递给模板的数据。对于不需要数据的视图，如`view("about", ())`中那样传递`()`。

如果视图不存在或引用未传递给它的变量，Laravel 将返回`500`错误。 [调试模式](errors.md#debug-mode)中，错误页面直接指向模板的文件和行。

对于不需要自己的处理逻辑或数据的静态页面，直接用[`route.view("/about", "about")`](routing.md#view-and-inertia-routes)注册。

<a name="nested-view-directories"></a>
### 嵌套视图目录

视图可以组织到`resources/views`下的子目录中。使用“点”表示法来引用嵌套视图，因此`resources/views/admin/profile.html`渲染为`admin.profile`：

```rust
view("admin.profile", data! { name => "Taylor" })
```

模板使用相同的点符号引用其他嵌套视图，例如`{% extends "layouts.app" %}`。

<a name="determining-if-a-view-exists"></a>
### 判断视图是否存在

要在渲染视图之前检查视图是否存在，请调用`laravel::view::exists`。它会检查您的应用程序的视图和[包](#views-from-packages)注册的视图：

```rust
if laravel::view::exists("admin.profile") {
    // ...
}
```

<a name="rendering-a-view-to-a-string"></a>
### 将视图渲染为字符串

有时您需要将视图呈现的 HTML 作为字符串而不是 HTTP 响应，例如将生成的报告保存到[文件存储](filesystem.md)时。调用`render()`产生`Html`值，然后用`into_string()`将其转换为`String`：

```rust
use laravel::prelude::*;
use laravel::storage;

pub async fn store() -> laravel::Result<Redirect> {
    let html = view("reports.summary", data! { month => "October", orders => 42 }).render()?;

    storage::put("reports/october.html", html.into_string()).await?;

    Ok(Redirect::to("/reports"))
}
```

<a name="passing-data-to-views"></a>
## 将数据传递给视图

使用`data!`宏将变量传递给视图。列出一个局部变量以将其传递到其自己的名称下，或使用`name => value`为其提供自定义键。每个条目都成为一个模板变量，因此下面的视图可以循环`users`并渲染`{{ title }}`：

```rust
use laravel::prelude::*;
use laravel::view::View;

use crate::models::User;

pub async fn index() -> laravel::Result<View> {
    let users = User::all().await?;

    Ok(view("users.index", data! { users, title => "Users" }))
}
```

您还可以传递派生`Serialize`的任何结构体，每个结构体字段都成为模板中的变量。当多个处理函数呈现同一视图时，定义结构体特别有用，因为编译器会验证每个处理函数是否提供所有必需的字段：

```rust
#[derive(Serialize)]
struct UserList {
    title: &'static str,
    users: Vec<User>,
}

pub async fn index() -> laravel::Result<View> {
    let users = User::all().await?;

    Ok(view("users.index", UserList { title: "Users", users }))
}
```

<a name="sharing-data-with-all-views"></a>
### 与所有视图共享数据

当应用程序中的每个视图都需要相同的值时，例如您的支持电子邮件地址，请在`src/app.rs`中的`with_views`内全局共享：

```rust
use laravel::foundation::ApplicationBuilder;
use laravel::prelude::*;

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        // ...
        .with_views(|views, config| {
            views.share("support_email", config.mail.from.email());
        })
}
```

包可以通过调用其服务提供者的`register`方法内的`app.views().share(...)`来与所有视图共享数据。

对于每个请求都不同的数据，例如登录用户，请在[中间件](middleware.md)内调用`laravel::view::share`。只有在该请求期间呈现的视图才会收到共享值：

```rust
use laravel::http::{Next, Request, Response, middleware};

use crate::models::User;

#[middleware]
pub async fn share_user(request: Request, next: Next) -> laravel::Result<Response> {
    let user: Option<User> = request.user().await?;

    laravel::view::share("user", user);

    Ok(next.run(request).await)
}
```

当在多个地方定义相同的变量名时，Laravel 首先使用直接传递给`view(...)`的数据，然后是当前请求共享的数据，最后是与所有视图全局共享的数据。

<a name="passing-markup"></a>
### 传递标记

由于模板会转义其输出的每个值，因此处理函数中内置的原始 HTML 将显示为文字文本。当你想要渲染可信的 HTML 标记时，例如使用[`markdown`](https://docs.rs/markdown)箱从 Markdown 转换的帖子正文，将其包装在`Html::raw`中并用`with_html`传递：

```rust
use laravel::prelude::*;
use laravel::view::{Html, View};

use crate::models::Post;

pub async fn show(post: Post) -> View {
    let body = Html::raw(markdown::to_html(&post.body));

    view("posts.show", data! { post }).with_html("body", body)
}
```

`markdown::to_html`转义 Markdown 输入中的任何原始 HTML，因此即使对于用户创作的帖子，此示例也是安全的。

> [!WARNING]
> 切勿在未先转义或清理的情况下将不受信任的用户输入直接传递给`Html::raw`。未转义的 HTML 按书面形式呈现，并且可能允许跨站点脚本 (XSS) 攻击。

<a name="rendering-fragments"></a>
## 渲染片段

有时，请求仅需要页面的一部分，例如在用户键入时更新搜索结果列表。不要在第二个模板中复制标记，而是从现有视图中渲染单个命名块。例如，此视图将其列表包装在`results`块中：

```html
<!-- resources/views/users/index.html -->

{% extends "layouts.app" %}

{% block content %}
    <form method="GET" action="/users">
        <input type="search" name="q">
        <button type="submit">Search</button>
    </form>

    <ul id="results">
        {% block results %}
            {% for user in users %}
                <li>{{ user.name }}</li>
            {% endfor %}
        {% endblock %}
    </ul>
{% endblock %}
```

在`View`上调用`fragment`，只渲染`results`块：

```rust
use laravel::prelude::*;
use laravel::view::View;

use crate::models::User;

#[laravel::query]
pub struct Search {
    #[default]
    q: String,
    fragment: Option<String>,
}

pub async fn results(Query(search): Query<Search>) -> laravel::Result<View> {
    let users = User::query().filter(User::name.contains(&search.q)).get().await?;

    Ok(view("users.index", data! { users }).fragment("results"))
}
```

如果单个处理函数同时提供全页加载和部分更新，则调用`fragment_if`以在条件为真时仅渲染块：

```rust
pub async fn index(Query(search): Query<Search>) -> laravel::Result<View> {
    let users = User::query().filter(User::name.contains(&search.q)).get().await?;

    let partial = search.fragment.as_deref() == Some("results");

    Ok(view("users.index", data! { users }).fragment_if(partial, "results"))
}
```

现在`/users?q=Alice`渲染整个页面，而`/users?q=Alice&fragment=results`仅渲染`results`块，以便您的JavaScript交换到`#results`。

<a name="reloading-views"></a>
## 重新加载和部署视图

在[调试模式](configuration.md#debug-mode)中，Laravel 在每次渲染时都会从磁盘重新加载模板，因此当您刷新浏览器时，您的编辑会立即显示。在调试模式之外，Laravel 会在第一次渲染每个视图时对其进行编译并缓存，直到应用程序重新启动。

由于您的应用程序在运行时从`resources/views`读取视图，而不是将它们烘焙到二进制文件中，因此在部署到您自己的服务器时，请在应用程序的[基本路径](configuration.md#the-base-path)下将`resources/views`与编译后的二进制文件一起包含。如果您部署到[Laravel Cloud](https://laravel.com/cloud)，系统会自动为您处理。

<a name="views-from-packages"></a>
## 来自包的视图

提供页面或电子邮件的[包](packages.md)通过将其嵌入到带有`laravel::embed!`的二进制文件中来发布自己的模板，然后通过其服务提供商中的`app.views()`将它们注册到命名空间下：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

pub struct BillingServiceProvider;

impl ServiceProvider for BillingServiceProvider {
    fn register(&self, app: &mut Registrar) {
        app.views().namespace("billing", laravel::embed!("resources/views"));
    }
}
```

包视图以`namespace::`前缀引用，因此`billing::invoice`解析为包的`resources/views/invoice.html`。要覆盖应用程序中包的视图，请将自定义模板放置在`resources/views/vendor/billing/invoice.html`处，Laravel 在回退到包的嵌入副本之前会检查该模板。

如果您想将应用程序自己的一些视图保留在`resources/views`之外，例如将`views.namespace("mail", "resources/mail")`保留在`with_views`内，`namespace`也接受目录路径。

<a name="other-template-engines"></a>
## 其他模板引擎

Laravel 用[MiniJinja](https://docs.rs/minijinja)渲染`.html`个模板。要支持其他文件扩展名，例如`.md`，请实现`laravel::view::Engine`并将其注册到服务提供商中：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;
use laravel::view::{Engine, Html, Template};

pub struct Markdown;

impl Engine for Markdown {
    fn render(&self, template: &Template<'_>) -> laravel::Result<Html> {
        Ok(Html::raw(markdown::to_html(&template.source()?)))
    }
}

pub struct MarkdownServiceProvider;

impl ServiceProvider for MarkdownServiceProvider {
    fn register(&self, app: &mut Registrar) {
        app.views().engine("md", Markdown);
    }
}
```

然后，任何具有该扩展名的视图都会由您的引擎渲染，因此`view("about", ())`渲染`resources/views/about.md`。

<a name="testing-views"></a>
## 测试视图

在你的[HTTP 测试](testing.md)中，你可以断言渲染哪个视图的响应并检查传递给它的数据：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

use crate::models::User;

#[laravel::test]
async fn the_users_page_lists_users(app: Application) -> laravel::Result<()> {
    create!(User { name: "Taylor", email: "taylor@laravel.com", password: "password" }).await?;

    app.get("/users")
        .await
        .assert_view_is("users.index")
        .assert_view_has("users.0.name", "Taylor")
        .assert_view_where("users", |users: Vec<User>| users.len() == 1);

    Ok(())
}
```

`assert_view_has`、`assert_view_missing`、`assert_view_present`、`assert_view_where`支持“点”表示法，检查直接传递到`view(...)`的数据（全局不是数据[共享](#sharing-data-with-all-views)）。要对渲染的 HTML 输出本身进行断言，请使用`assert_see`。
