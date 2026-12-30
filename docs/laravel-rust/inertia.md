# Inertia

- [简介](#introduction)
- [Inertia中间件](#the-inertia-middleware)
- [根视图](#the-root-view)
    - [使用另一个根视图](#using-another-root-view)
- [渲染页面](#rendering-pages)
    - [属性](#props)
    - [延迟加载属性](#deferred-props)
    - [可见时加载](#load-when-visible)
    - [惰性属性及其他属性](#lazy-deferred-and-other-props)
- [共享数据](#shared-data)
- [链接和预取](#links-and-prefetching)
    - [预取](#prefetching)
- [表单](#forms)
    - [验证错误](#validation-errors)
    - [一次性会话数据](#flash-data)
    - [重定向](#redirects)
- [轮询](#polling)
- [实时属性](#live-props)
    - [设置客户端](#set-up-the-client)
    - [在一个频道上监听](#listen-on-one-channel)
    - [限制刷新频率](#throttle-refreshes)
    - [广播新值](#broadcast-new-values)
- [错误页面](#error-pages)
    - [将错误呈现为页面](#rendering-an-error-as-a-page)
    - [页面过期](#expired-pages)
- [历史加密](#history-encryption)
- [静态资源版本管理](#asset-versioning)
- [服务端渲染](#server-side-rendering)
- [测试页面](#testing-pages)
    - [范围断言](#scoping-assertions)
    - [测试部分重新加载](#testing-partial-reloads)

<a name="introduction"></a>
## 简介

构建单页应用程序通常意味着维护两个独立的应用程序：服务器上的 JSON API 和管理路由和数据获取的前端客户端。 [Inertia](https://inertiajs.com)让您跳过API。您可以像定义服务器渲染视图一样定义路由和处理函数，每个处理函数都会使用其所需的 props 渲染 React、Vue 或 Svelte 页面组件。

例如，`src/http/handlers/posts.rs`中的处理函数加载帖子并将其传递给`Posts/Show`组件：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::Post;

pub async fn show(post: Post) -> Page {
    inertia::render("Posts/Show", props! { post })
}
```

你的`resources/js/pages/Posts/Show.tsx`中的 React 组件直接接收`post`作为 prop：

```tsx
type Post = {
    id: number;
    title: string;
    body: string;
};

export default function Show({ post }: { post: Post }) {
    return (
        <article>
            <h1>{post.title}</h1>
            <p>{post.body}</p>
        </article>
    );
}
```

Inertia支持是通过`inertia`Cargo功能内置到 Laravel 中的，默认情况下启用。新的 Laravel 应用程序预配置了 React、TypeScript、Tailwind 和 Vite Plus，并为您注册了Inertia中间件，以便您可以立即启动[渲染页面](#rendering-pages)。

> [!NOTE]
> 本指南介绍了 Inertia 如何与 Laravel 集成及其最常见的功能。有关持久布局、手动访问、滚动管理和 Vue 或 Svelte 适配器等客户端功能的完整详细信息，请查看[Inertia文档](https://inertiajs.com/docs/v3)。

<a name="the-inertia-middleware"></a>
## Inertia中间件

您在应用程序的`HandleInertiaRequests`中间件中的`src/http/middleware`内配置Inertia。它实现了`inertia::Middleware`trait，其方法都有默认值，因此您只需覆盖您需要的内容。默认情况下，新应用程序与每个页面共享应用程序名称，并使用`Error`页面组件渲染错误：

```rust
use laravel::inertia::{self, Props, props};
use laravel::prelude::*;

pub struct HandleInertiaRequests;

impl inertia::Middleware for HandleInertiaRequests {
    async fn share(&self, _request: &Request) -> laravel::Result<Props> {
        Ok(props! {
            name => laravel::config().app.name.clone(),
        })
    }

    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }
}
```

该trait的其他方法自定义[根视图](#using-another-root-view)和[资源版本](#asset-versioning)，`configure`调整[历史加密](#history-encryption)等设置。

新申请登记`HandleInertiaRequests`于`web`[中间件组](middleware.md#middleware-groups)于`src/app.rs`：

```rust
.with_middleware(|middleware, _| {
    middleware.web(|web| {
        web.append(inertia::middleware(HandleInertiaRequests));
    });
})
```

Inertia仅适用于运行`HandleInertiaRequests`的路由。在`web`组之外的路由上调用`inertia::render`，例如`api`路由，将返回服务器错误。

<a name="the-root-view"></a>
## 根视图

用户第一次访问您的应用程序时会收到一个称为根视图的完整 HTML 文档，该文档会引导您的前端并安装页面。后续访问仅获取下一页的 JSON 数据。默认情况下，根视图为`resources/views/app.html`：

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        {{ vite_react_refresh() }}
        {{ vite("resources/js/app.tsx", "resources/js/pages/" ~ page.component ~ ".tsx") }}
        {{ inertia_head }}
    </head>
    <body>
        {{ inertia }}
    </body>
</html>
```

| 在根视图中 | 它呈现什么 |
| --- | --- |
| `{{ inertia }}` | Inertia装载页面的根元素。 |
| `{{ inertia_head }}` | 该页的[页面元数据](head.md#in-inertia-pages)。 |
| `{{ page }}` | 包含`component`、`props`、`url`、`version`的页面对象。 |
| `{{ vite(...) }}` | 您的 Vite 入口点的资源标签。 |
| `{{ vite_react_refresh() }}` | 在 Vite 开发服务器运行时响应快速刷新。 |

根视图是标准的[视图](views.md)。它可以访问数据[与每个视图共享](views.md#sharing-data-with-all-views)并且可以扩展布局。要仅将数据传递到根视图以获得单个响应而不将其作为Inertia属性发送，请将`with_view_data`链接到`render`：

```rust
inertia::render("Dashboard", ()).with_view_data("theme", "dark")
```

在[调试模式](configuration.md#debug-mode)之外，Laravel 会在启动时缓存根视图和 Vite 的清单，因此请在重建前端资源后重新启动应用程序。

<a name="using-another-root-view"></a>
### 使用另一个根视图

要将不同的模板渲染为根视图，请覆盖`HandleInertiaRequests`上的`root_view`并将视图的名称传递给`page.view`：

```rust
use laravel::inertia::{self, RootPage};
use laravel::view::Html;

impl inertia::Middleware for HandleInertiaRequests {
    fn root_view(&self, page: &RootPage<'_>) -> laravel::Result<Html> {
        page.view("layouts.inertia").render()
    }
}
```

<a name="rendering-pages"></a>
## 渲染页面

要从处理函数渲染Inertia页面，请使用页面组件的名称及其属性调用`inertia::render`：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::User;

pub async fn show(user: User) -> Page {
    inertia::render("Users/Show", props! { user })
}
```

页面组件位于`resources/js/pages`中，因此`"Users/Show"`渲染`resources/js/pages/Users/Show.tsx`。

如果页面不需要除[共享数据](#shared-data)之外的任何属性，请将`()`作为第二个参数传递给`inertia::render("Dashboard", ())`。如果页面根本不需要handler，直接用[`route.inertia("/about", "About")`](routing.md#view-and-inertia-routes)注册。

<a name="props"></a>
### 属性

使用`props!`宏构建属性，其作用类似于视图的`data!`。它按名称和`name => value`对接受局部变量。引用无效的Rust标识符键，例如嵌套 props 的点符号路径：

```rust
inertia::render(
    "Users/Show",
    props! { user, can_edit => true, "auth.permissions" => ["edit"] },
)
```

键会保留您所写的大小写，因此`can_edit`保留为`can_edit`。如果您的前端需要驼峰命名法，请写`canEdit => can_edit`。单独列出的变量是借用的，因此您可以在以后继续使用它，而`name => value`对则获得所有权，除非您通过`&value`。

您可以使用`props!`内的`if`、`else if`、`else`和`if let`块有条件地包含属性：

```rust
inertia::render("Users/Show", props! {
    user,
    if user.is_admin {
        can_edit => true,
    }
    if let Some(team) = &user.team {
        team,
    }
})
```

假`if`块内的属性将被完全省略，而不是作为`null`发送（与`Option::None`值不同）。如果条件表达式返回一个 prop helper，例如一个分支上返回`inertia::once`，另一个分支上返回`null`，则使用`inertia::null()`，以便两个分支具有相同的`Prop`类型：

```rust
inertia::render("Users/Show", props! {
    user => if let Some(user) = user {
        inertia::once(async move || user)
    } else {
        inertia::null()
    },
})
```

如果您更喜欢类型化结构，您可以将任何`Serialize`结构传递给`inertia::render`而不是`props!`：

```rust
#[derive(Serialize)]
struct ShowProps {
    user: User,
    can_edit: bool,
}

inertia::render("Users/Show", ShowProps { user, can_edit: true })
```

每个属性都会发送到浏览器，并且对检查页面的任何人都可见。只发送页面需要的内容，并用`#[serde(skip)]`标记私有模型字段。 `PasswordHash`和`RememberToken`没有实现`Serialize`，所以它们永远不会意外地暴露在属性中。

<a name="deferred-props"></a>
### 延迟加载属性

当页面包含不应延迟初始页面渲染的昂贵数据（例如用户的帖子或仪表板分析）时，请将其包装在`inertia::defer`中。 Inertia省略第一个响应中的 prop，并在页面安装后立即在后台请求中自动获取它：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::{Post, User};

pub async fn show(user: User) -> Page {
    let user_id = user.id;

    inertia::render("Users/Show", props! {
        user,
        posts => inertia::defer(async move || {
            Post::query().filter(Post::user_id.eq(user_id)).get().await
        }),
    })
}
```

由于 prop 回调在处理函数返回后运行，因此它们无法从处理函数借用局部变量。用`async move`捕获拥有的值，复制或克隆处理函数还需要的任何内容（例如上面的`user_id`）。

在前端，将延迟内容包装在 Inertia 的`<Deferred>`组件中，并传递一个`fallback`元素以在属性加载时显示：

```tsx
import { Deferred } from "@inertiajs/react";

type User = { id: number; name: string };
type Post = { id: number; title: string };

export default function Show({ user, posts }: { user: User; posts?: Post[] }) {
    return (
        <div>
            <h1>{user.name}</h1>

            <Deferred data="posts" fallback={<div>Loading posts...</div>}>
                <ul>
                    {posts?.map((post) => (
                        <li key={post.id}>{post.title}</li>
                    ))}
                </ul>
            </Deferred>
        </div>
    );
}
```

默认情况下，页面上的所有延迟属性都会在单个后续请求中一起获取。要在单独的并行请求中获取较慢的 props，请将它们分配给带有`.group(...)`的命名组。您还可以链接`.rescue()`，这样失败的 prop 就不会阻止请求中其他 prop 的加载：

```rust
posts => inertia::defer(async move || {
    Post::query().filter(Post::user_id.eq(user_id)).get().await
})
.group("posts")
.rescue(),
```

<a name="load-when-visible"></a>
### 可见时加载

有时，不需要加载页面下方的部分，例如评论或相关项目，除非用户实际滚动到它。将服务器上的`inertia::optional`与前端上的Inertia的`<WhenVisible>`组件配对：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::{Comment, Post};

pub async fn show(post: Post) -> Page {
    let post_id = post.id;

    inertia::render("Posts/Show", props! {
        post,
        comments => inertia::optional(async move || {
            Comment::query().filter(Comment::post_id.eq(post_id)).get().await
        }),
    })
}
```

在前端，`<WhenVisible>`用`IntersectionObserver`观察元素，并在进入视口后自动请求`comments`属性：

```tsx
import { WhenVisible } from "@inertiajs/react";

export default function Show({ post, comments }: { post: Post; comments?: Comment[] }) {
    return (
        <article>
            <h1>{post.title}</h1>
            <p>{post.body}</p>

            <WhenVisible data="comments" fallback={<div>Loading comments...</div>}>
                <ul>
                    {comments?.map((comment) => (
                        <li key={comment.id}>{comment.body}</li>
                    ))}
                </ul>
            </WhenVisible>
        </article>
    );
}
```

您可以传递一个像素`buffer`属性，例如`buffer={500}`，在用户一直滚动到元素之前开始加载数据。

<a name="lazy-deferred-and-other-props"></a>
### 惰性属性及其他属性

除了延迟的 props 之外，Inertia还提供 prop helpers 来控制每个 prop 的评估时间以及客户端在部分重新加载期间如何更新它（例如当用户更改过滤器时的`router.reload({ only: ['posts'] })`）：

| 属性 | 行为 |
| --- | --- |
| `inertia::lazy(async \|\| { .. })` | 仅当 prop 包含在响应中时才进行评估。 |
| `inertia::optional(..)` | 仅在部分重新加载明确请求时发送。 |
| `inertia::always(value)` | 包含在每个响应中，甚至是未要求的部分重新加载。 |
| `inertia::merge(value)` | 附加到客户端上现有的 prop 值，例如在“加载更多”列表中。 |
| `inertia::once(..)` | 解决一次并缓存在客户端。连锁`.until(7.days())`在一段时间后使其过期，或`.fresh_if(cond)`强制有条件刷新。 |
| `inertia::scroll_with(async \|\| { .. })` | 为Inertia的`<InfiniteScroll>`组件包裹一个[分页器](pagination.md#infinite-scroll)（`inertia::scroll(paginator)`包裹您已经获取的组件）。 |

您可以在任何属性上链接`.when(condition, |prop| ..)`以有条件地应用修饰符。任何 prop 回调都可以返回`laravel::Result`并使用`?`。 Laravel 像处理处理函数错误一样处理回调错误，因此`or_abort`也可以在回调内部工作。

<a name="shared-data"></a>
## 共享数据

有些数据属于每个页面，例如导航栏中显示的登录用户。不要从每个处理函数传递它，而是从`HandleInertiaRequests::share`返回它，这样每个页面都会收到它以及自己的属性。因为`share`是异步的，返回`laravel::Result`，所以可能会查询数据库并使用`?`。保持共享数据的精简，因为每个Inertia响应都带有它。

如需共享登录用户，请调用[`request.user()`](authentication.md#retrieving-the-logged-in-user)。访客页面收到`null`：

```rust
use laravel::inertia::{self, Props, props};
use laravel::prelude::*;
use serde_json::json;

use crate::models::User;

impl inertia::Middleware for HandleInertiaRequests {
    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let user: Option<User> = request.user().await?;

        Ok(props! {
            auth => json!({ "user": user }),
        })
    }
}
```

`share`在处理函数之前运行每个请求。如果共享属性的计算成本很高，或者可能会被处理函数修改（例如存储在会话中的购物车计数），请将其包装在[`inertia::lazy`](#lazy-deferred-and-other-props)中，以便Inertia在处理函数返回后渲染页面时对其进行评估。因为惰性回调无法借用`request`，所以克隆`Session`句柄（共享请求的会话数据）并将其移动到闭包中：

```rust
async fn share(&self, request: &Request) -> laravel::Result<Props> {
    let session = request.session()?.clone();

    Ok(props! {
        cartCount => inertia::lazy(async move || {
            session.get::<Vec<String>>("cart").unwrap_or_default().len()
        }),
    })
}
```

由于`share`在处理函数运行之前读取经过身份验证的用户，因此在用户登录或注销后始终重定向，以便下一页接收更新的用户。

<a name="links-and-prefetching"></a>
## 链接和预取

要在页面之间导航而不触发浏览器完全重新加载，请使用 Inertia 的`<Link>`组件代替标准的`<a>`标签：

```tsx
import { Link } from "@inertiajs/react";

export default function Navigation() {
    return (
        <nav>
            <Link href="/dashboard">Dashboard</Link>
            <Link href="/posts">Posts</Link>
            <Link href="/logout" method="post" as="button">
                Log out
            </Link>
        </nav>
    );
}
```

当链接使用`GET`以外的方法（如`POST`或`DELETE`）时，传递`as="button"`，以便Inertia渲染`<button>`元素而不是锚标记。

<a name="prefetching"></a>
### 预取

为了让导航感觉即时，请将`prefetch`属性添加到任何`<Link>`中。默认情况下，当用户将鼠标悬停在链接上超过 75 毫秒时，Inertia会预取目标页面的数据，并短暂缓存响应，以便单击链接立即呈现：

```tsx
import { Link } from "@inertiajs/react";

<Link href="/dashboard" prefetch>
    Dashboard
</Link>
```

要在链接安装后立即预取页面而不是等待悬停，请传递`prefetch="mount"`。您还可以使用`cacheFor`自定义预取响应的缓存时间：

```tsx
<Link href="/dashboard" prefetch="mount" cacheFor="1m">
    Dashboard
</Link>
```

由于用户可能将鼠标悬停在链接上而不单击它，因此您可以在Rust处理函数中选中[`request.prefetch()`](requests.md#content-negotiation)以跳过副作用，例如增加页面查看计数器。

<a name="forms"></a>
## 表单

Inertia的`<Form>`组件和`useForm`钩子向您的 Laravel 处理函数提交标准 HTTP 请求，而不会触发完整的浏览器重新加载。您的处理函数验证输入，保存数据，并返回重定向，并且Inertia自动更新页面（或显示验证错误）。

对于大多数表单，Inertia 的`<Form>`组件的工作方式类似于标准 HTML`<form>`，同时通过渲染属性公开`errors`、`processing`和其他状态：

```tsx
import { Form } from "@inertiajs/react";

export default function CreatePost() {
    return (
        <Form action="/posts" method="post">
            {({ errors, processing }) => (
                <>
                    <div>
                        <input type="text" name="title" placeholder="Title" />
                        {errors.title && <p>{errors.title}</p>}
                    </div>

                    <div>
                        <textarea name="body" placeholder="Write your post..." />
                        {errors.body && <p>{errors.body}</p>}
                    </div>

                    <button type="submit" disabled={processing}>
                        {processing ? "Publishing..." : "Publish"}
                    </button>
                </>
            )}
        </Form>
    );
}
```

当您需要对表单状态进行编程控制时，例如动态修改字段或提交后重置值，请改用`useForm`钩子：

```tsx
import { useForm } from "@inertiajs/react";

export default function CreatePost() {
    const { data, setData, post, processing, errors } = useForm({
        title: "",
        body: "",
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post("/posts");
    }

    return (
        <form onSubmit={submit}>
            <div>
                <input
                    type="text"
                    value={data.title}
                    onChange={(event) => setData("title", event.target.value)}
                />
                {errors.title && <p>{errors.title}</p>}
            </div>

            <div>
                <textarea
                    value={data.body}
                    onChange={(event) => setData("body", event.target.value)}
                />
                {errors.body && <p>{errors.body}</p>}
            </div>

            <button type="submit" disabled={processing}>
                Publish
            </button>
        </form>
    );
}
```

在服务器上，您的处理函数使用`Valid<T>`验证提交，保存记录，并返回重定向：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::{Post, User};

#[laravel::input(fills = Post)]
#[validate(authenticated)]
pub struct NewPost {
    #[validate(required, max_length(255))]
    pub title: String,
    #[validate(required)]
    pub body: String,
}

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Redirect> {
    let post = create!(Post { user: &user, ..input }).await?;

    Ok(redirect!(posts::show, &post))
}
```

如果验证失败，Laravel 会自动重定向回来并在页面上填充`errors`，以便`<Form>`和`useForm`立即显示每个字段的错误，同时保持用户输入完整。

> [!NOTE]
> 要了解有关文件上传、重置字段、脏状态和其他客户端表单选项的更多信息，请查看[Inertia 表单文档](https://inertiajs.com/docs/v3/the-basics/forms)。

<a name="validation-errors"></a>
### 验证错误

使用[类型验证](validation.md)和`Valid<T>`或`request.validate::<T>().await?`验证表单提交。当验证失败时，Laravel 自动重定向回来并填充页面的`errors`属性，以便Inertia的表单助手显示每个字段的错误。

如果您的处理函数检测到验证规则未捕获的错误（例如已使用的名称），请使用`invalid!`返回它，这会重定向回来并自动填充`errors`属性：

```rust
use laravel::validation::invalid;

invalid!(name => "This name is already in use.");
```

<a name="flash-data"></a>
### 一次性会话数据

保存表单后，您通常希望在下一页上显示 Toast 或确认横幅。调用`inertia::flash`，其作用类似于[会话一次性会话数据](session.md#flash-data)，但在页面的`flash`字段中传递值而不是其属性，因此当用户使用浏览器的后退按钮导航时，该消息不会重新出现：

```rust
use laravel::inertia;
use laravel::prelude::*;

pub async fn store() -> laravel::Result<Redirect> {
    // Create the user...

    inertia::flash("toast", "User created!")?;

    Ok(Redirect::back())
}
```

闪现的值可以是序列化为 JSON 的任何类型。要将数据闪现到直接渲染的页面上，请将`flash`链接到`inertia::render`：

```rust
inertia::render("Users/Index", props! { users }).flash("toast", "Welcome back!")
```

如果您想在单个链中闪烁消息并重定向，请将`Inertia`作为处理函数参数：

```rust
use laravel::inertia::{HttpResponse, Inertia};

pub async fn update(inertia: Inertia) -> HttpResponse {
    // Update the user...

    inertia.flash("toast", "User updated!").back()
}
```

在你的React布局中，从`usePage().flash`读取闪烁的值。 Inertia 默认将 flash 值输入为`unknown`，因此在渲染之前请检查`toast`是否为字符串：

```tsx
import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function Layout({ children }: { children: ReactNode }) {
    const { toast } = usePage().flash;

    return (
        <main>
            {typeof toast === 'string' && <div role="status">{toast}</div>}
            {children}
        </main>
    );
}
```

<a name="redirects"></a>
### 重定向

像往常一样使用[`Redirect`](responses.md#redirects)从Inertia处理函数重定向。在`PUT`、`PATCH`或`DELETE`请求之后，Laravel 会自动将`302`重定向转换为`303`，因此浏览器会遵循`GET`请求的重定向。

由于InertiaXHR 访问无法重定向到另一个域，因此在重定向到外部 URL（例如 Stripe 结帐页面）或想要强制整个页面重新加载时返回`inertia::location`：

```rust
use laravel::inertia::{self, HttpResponse};

pub async fn billing() -> laravel::Result<HttpResponse> {
    inertia::location("https://billing.stripe.com/p/session/test_123")
}
```

<a name="polling"></a>
## 轮询

当页面需要定期保持最新状态而不设置 WebSocket 时，请使用Inertia的`usePoll`钩子。传递以毫秒为单位的轮询间隔，Inertia会按照该计划自动重新加载页面，并在组件卸载时停止轮询：

```tsx
import { usePoll } from "@inertiajs/react";

export default function Dashboard({ stats }: { stats: Stats }) {
    usePoll(5000);

    return <div>Active users: {stats.activeUsers}</div>;
}
```

要在每次轮询中仅刷新特定属性，请将部分重新加载选项作为第二个参数传递。您也可以解构`start`和`stop`来手动控制轮询：

```tsx
import { usePoll } from "@inertiajs/react";

export default function Notifications({ notifications }: { notifications: Notification[] }) {
    const { start, stop } = usePoll(
        5000,
        { only: ["notifications"] },
        { autoStart: false },
    );

    return (
        <div>
            <button onClick={start}>Start polling</button>
            <button onClick={stop}>Stop polling</button>
        </div>
    );
}
```

<a name="live-props"></a>
## 实时属性

某些页面显示的值在用户查看时会发生变化，例如订单状态或未读通知计数。每当页面收到匹配的[广播事件](broadcasting.md)时，实时属性就会自动刷新。默认情况下，Inertia的客户端会触发该属性的部分重新加载，以便它从您的处理函数接收最新值。

要使属性生效，请将`inertia::on(&event)`传递给其`live`方法。该属性监听事件广播的每个频道：

```rust
use laravel::event::Event;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;

use crate::models::Order;

#[derive(Event)]
#[event(broadcast(private = "orders.{order_id}"))]
pub struct OrderUpdated {
    pub order_id: i64,
}

pub async fn show(Params(order_id): Params<i64>) -> laravel::Result<Page> {
    Ok(inertia::render("Orders/Show", props! {
        order => inertia::lazy(async move || Order::find(order_id).await)
            .live(inertia::on(&OrderUpdated { order_id })?),
    }))
}
```

`inertia::on`只检查事件的通道名称和事件名称；它不会调度该事件。要刷新属性以响应多个事件，请为每个事件调用一次`.live(...)`。实时属性也可以是`defer`、`optional`、`once`或`always`，但`merge`属性不能是实时的。

<a name="set-up-the-client"></a>
### 设置客户端

实时属性需要Inertia的前端客户端`3.11`或更高版本以及传递到`createInertiaApp`的`live`选项的传输。当Reverb与React一起使用时，[安装并配置 Echo](broadcasting.md#installing-echo)，然后在`resources/js/app.tsx`中传递`echo()`传输：

```js
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

createInertiaApp({
    live: echo(),
    // ...
});
```

Inertia当用户在页面之间导航时自动订阅和取消订阅。私有通道和存在通道需要通道授权；要了解更多信息，请查看广播指南的[授权订阅](broadcasting.md#authorizing-subscriptions)部分。

要在本地测试实时属性，请配置[事件广播](broadcasting.md#configuration)以使用混响并与应用程序和队列工作进程一起运行`laravel reverb:start`。要了解有关运行本地服务器的更多信息，请查看[WebSocket 指南](websockets.md)。

<a name="listen-on-one-channel"></a>
### 在一个频道上监听

默认情况下，实时属性会监听其事件广播的每个频道。如果`OrderUpdated`在`orders.42`和`orders`上同时广播，则只要顺序发生变化，属性就会刷新。要监听单个特定通道，或者在不构造事件值的情况下订阅，请使用`inertia::on_channel`：

```rust
use laravel::broadcast::Channel;

orders => inertia::defer(async || Order::all().await)
    .live(inertia::on_channel::<OrderUpdated>(Channel::private("orders")?)),
```

`on_channel`使用`#[derive(Event)]`生成的事件名称。如果您的事件手动覆盖`broadcast_as`，请将`inertia::on`与事件实例一起使用。

<a name="throttle-refreshes"></a>
### 限制刷新频率

默认情况下，Inertia的客户端每秒最多刷新每个实时属性一次。要更改特定属性的间隔，请链接`.throttle(...)`和持续时间。在此间隔期间收到的事件将合并为一次刷新：

```rust
orders => inertia::defer(async || Order::all().await)
    .live(inertia::on_channel::<OrderUpdated>(Channel::private("orders")?))
    .throttle(5.seconds()),
```

<a name="broadcast-new-values"></a>
### 广播新值

默认情况下，每个监听事件的打开选项卡都会向服务器发送部分重新加载请求，如果同时在数千个浏览器中打开仪表板，则可能会造成流量激增。要将更新后的属性值直接推送到广播有效负载内，请在[自定义`Broadcast`实施](broadcasting.md#custom-broadcasts)中实现`broadcast_props`，并按属性名称键入：

```rust
use laravel::broadcast::{Broadcast, Channel};
use laravel::event::Event;
use serde_json::{Value, json};

#[derive(Event)]
#[event(broadcast)]
pub struct OrderUpdated {
    pub order_id: u64,
    pub status: String,
}

impl Broadcast for OrderUpdated {
    fn broadcast_on(&self) -> laravel::Result<Vec<Channel>> {
        Ok(vec![Channel::private(format!("orders.{}", self.order_id))?])
    }

    fn broadcast_props(&self) -> laravel::Result<Value> {
        Ok(json!({ "order": { "id": self.order_id, "status": self.status } }))
    }
}
```

Inertia的客户端直接在浏览器中更新这些属性，而无需发出额外的 HTTP 请求。

Inertia的客户端在每次请求时都会发送页面的套接字 ID，因此使用`broadcast::event(event).to_others()`分派事件会跳过刷新触发更改的选项卡。要了解有关广播调度选项的更多信息，请查看广播指南的[调度选项](broadcasting.md#dispatch-options)部分。

> [!WARNING]
> 频道上的每个订阅者都会收到完全相同的广播有效负载。仅广播每个订阅者都可以看到的 prop 值，并通过正常的部分重新加载来刷新每个用户的数据。

<a name="error-pages"></a>
## 错误页面

当发生错误或访问者请求缺少的 URL 时，您通常希望错误页面与应用程序的布局相匹配。从`HandleInertiaRequests::error_page`返回一个组件名称以渲染该Inertia组件的错误：

```rust
use laravel::inertia;

impl inertia::Middleware for HandleInertiaRequests {
    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }
}
```

您的`Error`组件收到一个`error`属性，其中包含错误的`status`和`message`（与内置[错误页面](errors.md#error-pages)中显示的消息匹配）以及您的共享属性。在`Error`中将共享属性视为可选，因为任何无法解析的共享属性都会从错误页面中省略。需要JSON的API请求仍然收到JSON，并且[调试模式](errors.md#debug-mode)中的服务器故障仍然显示调试页面。

在运行`HandleInertiaRequests`的路由上，该组件替换 HTML[错误视图](errors.md#error-pages)。因为不匹配的 URL 不会运行路由中间件，所以新应用程序以`route.fallback(async || laravel::abort(404))`结尾`src/routes/web.rs`，因此`404`页面也通过您的Inertia`Error`组件呈现。

<a name="rendering-an-error-as-a-page"></a>
### 将错误呈现为页面

要使用专用的Inertia页面呈现特定的错误类型，例如带有更新账单详细信息链接的拒绝卡页面，请在`src/app.rs`中注册错误[渲染器](errors.md#rendering-errors)并通过`request.inertia()`呈现页面：

```rust
use laravel::inertia::props;
use laravel::prelude::*;
use serde_json::json;

#[derive(Debug, thiserror::Error)]
#[error("Your card was declined.")]
pub struct CardDeclined {
    pub code: String,
}

Application::configure()
    .with_errors(|errors, _| {
        errors
            .status::<CardDeclined>(402)
            .render(|error: &CardDeclined, request, status| {
                if request.wants_json() {
                    let body = json!({
                        "message": error.to_string(),
                        "code": error.code,
                    });

                    return Some((status, Json(body)).into_response());
                }

                let page = request
                    .inertia()?
                    .render("Billing/CardDeclined", props! { code => &error.code });

                Some((status, page).into_response())
            });
    })
```

`request.inertia()`在不运行`HandleInertiaRequests`的路由上返回`None`，因此`?`在这些路由上回退到 Laravel 的默认错误渲染。

<a name="expired-pages"></a>
### 页面过期

失败[CSRF保护](csrf.md#how-laravel-protects-your-application)的请求会收到`419 Page Expired`响应。 HTTPS 上的现代浏览器可以通过源验证，但在普通 HTTP 或更旧的浏览器上，如果用户的会话在表单打开时过期，则会收到`419`。因为CSRF保护在`HandleInertiaRequests`之前运行，Laravel 渲染内置的`419`页面，并且Inertia的客户端在表单上以模式显示它。

为了获得更流畅的体验，请通过在`src/app.rs`中注册[响应者](errors.md#adjusting-every-error-response)将用户重定向回其表单并发出通知：

```rust
use laravel::prelude::*;

Application::configure()
    .with_errors(|errors, _| {
        errors.respond(|response, _error, request| {
            if response.status() == 419 && request.header("X-Inertia").is_some() {
                return Redirect::back()
                    .status(303)
                    .with("status", "The page expired. Please try again.")
                    .into_response();
            }

            response
        });
    })
```

保留`X-Inertia`头检查和`303`状态码：

- 选中`X-Inertia`会将重定向限制为Inertia次访问，因此 JSON 客户端仍会收到`419`个 JSON 响应，并且跨站点表单提交仍会收到错误页面。
- 返回`303`指示浏览器遵循带有`GET`请求的重定向。由于`HandleInertiaRequests`还没有运行，Laravel 还没有将`PUT`、`PATCH`、`DELETE`请求的`302`转换为`303`，`302`会重复原来的请求方法。

由于`HandleInertiaRequests`尚未运行，所以使用`Redirect::with`将通知存储为[会话一次性会话数据](session.md#flash-data)。要显示通知，请阅读`HandleInertiaRequests::share`中会话中的`status`。目标页面收到的通知为`props.status`，而不是在其`flash`字段中：

```rust
async fn share(&self, request: &Request) -> laravel::Result<Props> {
    Ok(props! {
        status => request.session()?.get::<String>("status"),
    })
}
```

<a name="history-encryption"></a>
## 历史加密

Inertia将每个页面的属性缓存在浏览器的历史状态中，以便后退按钮可以立即恢复以前的页面，而无需服务器请求。然而，在用户注销后，按下后退按钮的人仍然可以看到其会话中的私人页面。为了防止这种情况，请在`HandleInertiaRequests::configure`中启用历史加密：

```rust
use laravel::inertia;

impl inertia::Middleware for HandleInertiaRequests {
    fn configure(&self, config: inertia::Config) -> inertia::Config {
        config.encrypt_history(true)
    }
}
```

然后当用户[注销](authentication.md#logging-out)时调用`inertia::clear_history()?`。 Inertia丢弃其加密密钥，因此浏览器的后退按钮无法再解密以前访问过的页面。

如果您只想加密特定页面，请保留`configure`不变并将`.encrypt_history(true)`链接到`inertia::render`：

```rust
inertia::render("Billing/Invoices", props! { invoices }).encrypt_history(true)
```

历史加密依赖于浏览器的 Web Crypto API，该 API 只能通过 HTTPS 和`localhost`使用。

<a name="asset-versioning"></a>
## 静态资源版本管理

当您部署新的前端资源时，已打开应用程序的用户仍在运行旧版 JavaScript。 Inertia在下次访问时检测到版本不匹配，并执行整页重新加载，以便他们自动获取新资源。

默认情况下，Laravel 通过哈希 Vite 构建清单来计算资源版本。如果您想提供自己的资源版本，请覆盖`HandleInertiaRequests`上的`version`：

```rust
use laravel::inertia;

impl inertia::Middleware for HandleInertiaRequests {
    fn version(&self) -> Option<String> {
        Some(env!("CARGO_PKG_VERSION").to_owned())
    }
}
```

<a name="server-side-rendering"></a>
## 服务端渲染

如果没有服务器端渲染，访问者的初始页面加载会收到一个空的根容器，直到浏览器下载并执行您的 JavaScript 包。服务器端渲染 (SSR) 在服务器上渲染初始 HTML，以便浏览器和搜索引擎立即收到完整的标记。

默认情况下禁用 SSR。在`.env`中启用：

```ini
INERTIA_SSR=true
```

在本地开发过程中，Vite 会按需渲染您的页面。在生产中，使用`npm run build:ssr`构建 SSR 捆绑包，并使用`node bootstrap/ssr/app.js`与 Laravel 二进制文件一起运行 SSR 服务器。在启动应用程序之前确保该包存在，因为在外部调试模式下 Laravel 仅在启动时检查一次。

如果 SSR 服务器无法访问或页面渲染失败，Laravel 会自动回退到正常的客户端渲染。

> [!NOTE]
> 如果您部署到[Laravel Cloud](https://laravel.com/cloud)，云端可以自动为您构建并运行您的InertiaSSR服务器，无需额外的服务器管理。

<a name="testing-pages"></a>
## 测试页面

在您的[HTTP 测试](testing.md)中，对测试响应调用`assert_inertia()`以针对渲染的页面组件和属性进行断言：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_user_page_shows_the_user(app: Application) {
    app.get("/users/1")
        .await
        .assert_inertia()
        .component("Users/Show")
        .has("user")
        .equals("user.name", "Taylor")
        .missing("user.password");
}
```

属性路径支持“点”表示法，例如`user.name`或`users.0.name`。调用`component(...)`还会验证`resources/js/pages`中是否存在匹配的页面文件，因此拼写错误的组件名称无法通过测试。

| 断言 | 断言 |
| --- | --- |
| `component(name)`, `url(url)`, `version(version)` | 页面的组件、URL 或资源版本。 |
| `has(path)`, `missing(path)` | 一个属性存在或不存在。 |
| `has_any(&[..])` | 至少存在一个列出的属性。 |
| `equals(path, value)` | prop 的值（无论键顺序如何，对象都会匹配）。 |
| `satisfies(path, \|value: T\| ..)` | 一个 prop 反序列化为`T`并满足闭包，例如`\|views: u64\| views > 10`。 |
| `contains(path, item)` | 列表项或对象值完全等于`item`。对于部分检查，请使用`satisfies`。 |
| `has_count(path, count)`, `has_count_in(path, 1..=3)` | 列表或对象 prop 包含多少个项目。 |
| `deferred(group, &[..])` | 这些属性在一组中被推迟。 |
| `flash(path, value)`, `has_flash(path)`, `missing_flash(path)` | 页面的一次性会话数据。 |
| `scope(path, ..)`, `first(path, ..)`, `each(path, ..)` | 嵌套对象或列表项内的属性，如下图[范围断言](#scoping-assertions)所示。 |

<a name="scoping-assertions"></a>
### 范围断言

要对嵌套对象进行断言，请使用`scope`对其进行作用域。闭包内的路径是相对于作用域 prop 的。使用`first`作用于列表的第一项，使用`each`对列表中的每一项进行断言：

```rust
app.get("/posts")
    .await
    .assert_inertia()
    .has_count("posts", 2)
    .first("posts", |post| {
        post.equals("title", "Hello")
            .satisfies("views", |views: u64| views > 10)
            .scope("author", |author| author.equals("name", "Taylor").etc())
    })
    .each("posts", |post| post.has("id").missing("author.email").etc());
```

如果作用域对象内的任何 prop 未断言，则作用域闭包会失败，从而捕获滑到页面上的意外 props。当您想要允许剩余的 props 而不对每个 props 进行断言时，请在范围末尾调用`etc()`。

<a name="testing-partial-reloads"></a>
### 测试部分重新加载

要测试页面在[部分重新加载](#lazy-deferred-and-other-props)期间的行为方式，请直接重新加载断言页面。 `reload_only`仅请求指定的属性（与`router.reload({ only: [..] })`匹配），`reload_except`请求除列出的属性之外的所有属性，`reload`重新加载整个页面。每次重新加载都会重用原始请求的标头、cookie 和经过身份验证的用户：

```rust
let page = app.get("/posts/1").await.assert_inertia();

page.missing("reviews");

page.reload_only(&["reviews"]).await.has_count("reviews", 3);

page.reload_except(&["reviews"]).await.has("post").missing("reviews");
```

要模拟浏览器在初始渲染后获取[延期属性](#deferred-props)，请调用`load_deferred_props`，或调用`load_deferred_groups`以仅加载特定的延迟组：

```rust
let page = app.get("/dashboard").await.assert_inertia();

page.missing("stats").deferred("default", &["stats"]);

page.load_deferred_props().await.has("stats.visits");

page.load_deferred_groups(&["sidebar"]).await.has("teams");
```
