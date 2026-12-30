# 响应

- [简介](#introduction)
- [创建响应](#creating-responses)
    - [字符串和 JSON](#strings-and-json)
    - [HTML](#html)
    - [Inertia](#inertia)
    - [已创建，无内容](#created-and-no-content)
    - [状态代码和标头](#status-codes-and-headers)
    - [Cookie](#cookies)
- [重定向](#redirects)
    - [重定向至路由](#redirecting-to-routes)
    - [使用一次性会话数据重定向](#redirecting-with-flashed-session-data)
    - [重定向到预期页面](#redirecting-to-the-intended-page)
    - [重定向状态码](#redirect-status-codes)
- [文件](#files)
    - [文件下载](#file-downloads)
    - [文件回复](#file-responses)
    - [生成内容的下载](#downloads-of-generated-content)
- [流式响应](#streamed-responses)
    - [流式 JSON 响应](#streamed-json-responses)
    - [事件流](#event-streams)
- [你自己的回应](#responses-of-your-own)
- [测试](#testing)

<a name="introduction"></a>
## 简介

应用程序中的每个路由和处理函数都会返回一个 HTTP 响应，以发送回用户的浏览器或 API 客户端。你很少需要手动构建 HTTP 响应，因为 Laravel 会将任何实现`IntoResponse`的值转换为完整响应。

无论处理函数返回纯文本、JSON、渲染视图、重定向、文件下载还是实时流，Laravel 都会为您处理状态代码、标头和正文。

<a name="creating-responses"></a>
## 创建响应

<a name="strings-and-json"></a>
### 字符串和 JSON

最基本的响应是一个字符串，Laravel 以纯文本形式发送：

```rust
use laravel::prelude::*;

pub fn routes(route: &mut Router) {
    route.get("/", async || "Hello World");
}
```

构建API或返回结构化数据时，将任意`Serialize`值包裹在`Json`中。 Laravel 序列化该值并将`Content-Type`头设置为`application/json`：

```rust
use laravel::prelude::*;

#[derive(Serialize)]
pub struct Health {
    pub status: &'static str,
    pub version: &'static str,
}

pub async fn health() -> Json<Health> {
    Json(Health {
        status: "ok",
        version: "1.0.0",
    })
}
```

对于快速、临时的 JSON 有效负载，定义结构感觉有点大材小用，您可以使用`serde_json::json!`来代替：

```rust
use laravel::prelude::*;
use serde_json::{Value, json};

pub async fn status() -> Json<Value> {
    Json(json!({
        "status": "ok",
        "version": "1.0.0",
    }))
}
```

由于[模型](models.md)实现了`Serialize`，您还可以返回一个模型或包装在`Json`中的模型列表：

```rust
use laravel::prelude::*;

use crate::models::User;

pub async fn index() -> laravel::Result<Json<Vec<User>>> {
    let users = User::all().await?;

    Ok(Json(users))
}
```

任何标记为`#[serde(skip)]`的字段都会被排除在 JSON 输出之外。您的应用程序的`User`模型会以这种方式跳过其`password`和`remember_token`字段，因此它们不会在 JSON 响应中公开。

<a name="html"></a>
### HTML

当你想在服务器上渲染一个HTML页面时，返回一个[视图](views.md)：

```rust
use laravel::prelude::*;
use laravel::view::View;

pub async fn about() -> View {
    view("about", data! { company => "Laravel" })
}
```

有时您已经拥有您信任的 HTML，例如您的构建步骤从 Markdown 生成的服务条款页面。将其包裹在`Html::raw`中以将其作为 HTML 发送而不转义：

```rust
use laravel::view::Html;

pub async fn terms() -> Html {
    Html::raw(include_str!("../../../resources/terms.html"))
}
```

<a name="inertia"></a>
### Inertia

如果您想在 React、Vue 或 Svelte 中构建前端而不构建和维护单独的 API，您可以返回[Inertia](inertia.md)响应而不是服务器渲染的视图。将前端页面组件的名称及其属性传递给`inertia::render`：

```rust
use laravel::inertia::{self, Page, props};

use crate::models::Post;

pub async fn show(post: Post) -> Page {
    inertia::render("Posts/Show", props! { post })
}
```

要了解更多关于渲染Inertia页面、共享数据和在前端处理表单的信息，请查看[Inertia 指南](inertia.md)。

<a name="created-and-no-content"></a>
### 已创建，无内容

在构建 JSON API 时，您通常会在创建资源后响应`201 Created`，在删除资源后响应`204 No Content`。 Laravel 提供`Created`将值序列化为具有`201`状态的 JSON，并提供`NoContent`发送空的`204`响应。

在这个`posts`处理模块中，`NewPost`是帖子的[填充结构](models.md#fill-structs)，`store`为登录用户创建帖子，`destroy`删除路由命名的帖子：

```rust
use laravel::http::{Created, NoContent};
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
) -> laravel::Result<Created<Post>> {
    let post = create!(Post { user: &user, ..input }).await?;

    Ok(Created(post))
}

pub async fn destroy(post: Post) -> laravel::Result<NoContent> {
    post.delete().await?;

    Ok(NoContent)
}
```

若要告知客户端新资源的位置，可在`Location`响应头中设置其 URL。在`Created`上调用`with_header`会得到`Response`，因此处理函数的返回类型为`laravel::Result<Response>`：

```rust
pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Response> {
    let post = create!(Post { user: &user, ..input }).await?;

    let location = route!(posts::show, &post)?;

    Ok(Created(post).with_header("location", location))
}
```

<a name="status-codes-and-headers"></a>
### 状态代码和标头

有时，处理函数需要以`200 OK`以外的状态代码进行响应，例如在排队后台导出后返回`202 Accepted`。要设置状态代码，请将其与响应正文一起以元组形式返回：

```rust
use laravel::prelude::*;

pub async fn export() -> (StatusCode, &'static str) {
    // Queue the export...

    (StatusCode::ACCEPTED, "Your export is being prepared.")
}
```

您还可以使用`with_status`更改任何响应的状态代码，传递`StatusCode`或数字状态代码。 `View`、`Page`、`with_status`保持具体类型：

```rust
pub async fn readiness() -> Response {
    "Database unavailable".with_status(StatusCode::SERVICE_UNAVAILABLE)
}
```

要为任何响应附加标头，请调用`with_header`，或调用`with_headers`一次附加多个标头。您附加的标头将替换任何同名的现有标头，包括视图的`Content-Type`等默认标头：

```rust
use laravel::prelude::*;
use laravel::view::View;

pub async fn feed() -> View {
    view("feed", data! {}).with_header("content-type", "application/rss+xml")
}

pub async fn show() -> View {
    view("reports.show", data! {}).with_headers([
        ("cache-control", "no-store"),
        ("x-frame-options", "DENY"),
    ])
}
```

当处理函数的不同分支返回不同类型的响应时，Rust要求处理函数返回单一类型。返回`Response`并在每个分支上调用`.into_response()`。如果处理函数也使用`?`，则返回`laravel::Result<Response>`并将每个分支包装在`Ok(..)`中：

```rust
use laravel::prelude::*;

pub async fn show(request: Request) -> Response {
    let report = json!({ "title": "Q3 Sales", "total": 1_200 });

    if request.wants_json() {
        return Json(report).into_response();
    }

    view("reports.show", data! { report }).into_response()
}
```

<a name="cookies"></a>
### Cookie

有时，处理函数需要在用户的浏览器中存储一个小值，例如他们喜欢的颜色主题。您可以使用`with_cookie`将 cookie 附加到任何传出响应，并使用`without_cookie`提前使 cookie 过期：

```rust
use laravel::prelude::*;

pub async fn update_theme() -> Redirect {
    Redirect::back().with_cookie(("theme", "dark"))
}

pub async fn forget_theme() -> Redirect {
    Redirect::back().without_cookie("theme")
}
```

要了解有关 cookie 生命周期、属性以及 Laravel 如何加密 cookie 的更多信息，请查看[Cookie指南](cookies.md)。

<a name="redirects"></a>
## 重定向

保存表单或完成操作后，您通常会将用户发送到另一个页面，而不是直接呈现页面。要重定向到路径或完整 URL，例如支付提供商的结账页面，请返回`Redirect::to`。要将用户返回到原来的页面，请返回`Redirect::back()`：

```rust
use laravel::prelude::*;

pub async fn dashboard() -> Redirect {
    Redirect::to("/home/dashboard")
}

pub async fn update() -> Redirect {
    // Save the user's settings...

    Redirect::back()
}
```

当提交的表单无效时，您不需要自己重定向回来。 [数据验证](validation.md#validation-responses)通过将用户重定向回包含验证错误及其之前输入的表单来为您处理该问题。

<a name="redirecting-to-routes"></a>
### 重定向至路由

要重定向到您的应用程序的路由之一，请将[它的处理函数](routing.md#routes-are-identified-by-their-handlers)传递到`redirect!`（在[预导入模块](prelude.md)中可用）。路由参数的工作方式与[`route!`](urls.md#route-parameters)中的一样：当路由没有参数时单独传递处理函数，传递模型等位置参数，或传递命名的`key = value`对。该处理函数从[`NewPost`](#created-and-no-content)表单创建一个帖子并重定向到新帖子的页面：

```rust
use laravel::model::create;
use laravel::prelude::*;

use crate::models::{Post, User};

pub async fn store(
    Authenticated(user): Authenticated<User>,
    Valid(input): Valid<NewPost>,
) -> laravel::Result<Redirect> {
    let post = create!(Post { user: &user, ..input }).await?;

    Ok(redirect!(posts::show, &post))
}
```

要将查询参数附加到重定向，例如活动选项卡或过滤器，请直接传递命名参数或将`with_query`与任何`Serialize`值（例如键值对或结构体）链接起来。将用户滚动到目标页面的特定部分，例如帖子的评论部分，链`with_fragment`。例如，重定向到`/posts/42?tab=comments#reply`：

```rust
redirect!(posts::show, &post)
    .with_query([("tab", "comments")])
    .with_fragment("reply")
```

当需要函数而不是宏时，直接调用`Redirect::route(handler, params)`即可。

<a name="redirecting-with-flashed-session-data"></a>
### 使用一次性会话数据重定向

重定向到新页面和[将数据刷新到会话](session.md#flash-data)经常一起出现，例如显示确认表单已保存的横幅。要为下一个请求闪烁一个值，请将`with`链接到重定向上：

```rust
use laravel::prelude::*;

pub async fn update() -> Redirect {
    // Update the user's profile...

    Redirect::back().with("status", "Profile updated!")
}
```

闪烁的值仅适用于下一个请求。视图可以用[`session("status")`](templates.md#session-data)来读取它。由于`with`将值存储在会话中，因此它仅适用于`web`中间件组中的路由。

从Inertia处理函数重定向时，请使用[`inertia::flash`](inertia.md#flash-data)，目标页面才能在`flash`字段收到消息。Inertia页面只有在相应值作为属性传入时才能读取`Redirect::with`写入的数据，例如通过[共享会话密钥](inertia.md#expired-pages)传入。

<a name="redirecting-to-the-intended-page"></a>
### 重定向到预期页面

当访客访问需要身份验证的页面时，[`Authenticate`](authentication.md#redirecting-guests)会将该 URL 存储在会话中并将其发送到您的登录页面。他们登录后，`Redirect::intended`将他们发送到他们最初请求的页面。如果会话中没有存储预期的 URL，它将回退到您传递给它的路由：

```rust
use laravel::prelude::*;

pub async fn store() -> Redirect {
    // Log the user in...

    Redirect::intended(dashboard::show, ())
}
```

<a name="redirect-status-codes"></a>
### 重定向状态码

默认情况下，重定向以`302 Found`状态代码响应。如果您需要不同的状态代码，请将数字或`StatusCode`传递给`status`，或调用`permanent`进行`301 Moved Permanently`重定向：

```rust
Redirect::to("/login").status(303);
Redirect::to("/new-home").permanent();
```

如果你的应用程序使用了 Inertia，Laravel 在`PUT`、`PATCH`、`DELETE`个请求之后会执行[自动将`302`重定向为`303`](inertia.md#redirects)，所以你不需要自己设置状态。

<a name="files"></a>
## 文件

有些文件不应公开访问，例如只有其所有者才能看到的发票和报告。检查用户是否具有访问权限后，您可以从处理函数中将磁盘上的文件返回为`File`。

<a name="file-downloads"></a>
### 文件下载

要提示用户的浏览器下载文件，请返回`File::download`和文件路径。除非您用`name`指定另一个名称，否则浏览器会以其名称将文件保存在磁盘上：

```rust
use laravel::http::File;

pub async fn report() -> File {
    File::download("storage/reports/q3.pdf").name("Q3 Report.pdf")
}
```

<a name="file-responses"></a>
### 文件回复

要直接在浏览器中显示文件而不是下载它，例如图像或PDF，请返回`File::new`：

```rust
use laravel::http::File;
use laravel::prelude::*;

pub async fn invoice(Params(id): Params<u64>) -> File {
    File::new(format!("storage/invoices/{id}.pdf"))
}
```

对于`File::download`和`File::new`，Laravel 从文件扩展名中设置`Content-Type`标头，并支持条件和范围请求，因此浏览器可以缓存文件并恢复中断的下载。如果磁盘上不存在该文件，Laravel 会响应`404`。相对路径根据应用程序的[基本路径](configuration.md#the-base-path)而不是进程的工作目录进行解析。

> [!WARNING]
> 切勿直接从不受信任的用户输入（例如请求中的原始文件名）构建`File`路径。包含`..`或前导`/`的路径可以允许用户读取磁盘上的任意文件。使用键入的 ID，从数据库查找路径，或通过[文件系统盘](filesystem.md)提供文件。

如果存储的文件没有扩展名，则用`content_type`显式指定其内容类型：

```rust
pub async fn avatar(Params(id): Params<u64>) -> File {
    File::new(format!("storage/avatars/{id}")).content_type("image/png")
}
```

如果您在磁盘上生成了一个临时文件专门用于此响应，例如一次性导出，请调用`delete_after_send`，以便 Laravel 在发送后删除该文件：

```rust
pub async fn export() -> File {
    File::download("storage/exports/tmp-users.csv")
        .name("users.csv")
        .delete_after_send()
}
```

> [!NOTE]
> Laravel 在您的`public`目录中提供静态文件，无需路由。对于您的路由决定是否提供服务的私有文件，请使用`File`。

<a name="downloads-of-generated-content"></a>
### 生成内容的下载

有时，您希望以下载方式提供生成的内容（例如 CSV 导出），而不是先将临时文件写入磁盘。返回带有文件名和内容的`Download`，Laravel 根据文件名设置内容类型：

```rust
use laravel::http::Download;

use crate::models::User;

pub async fn export() -> laravel::Result<Download> {
    let users = User::all().await?;

    let mut csv = String::from("name,email\n");

    for user in users {
        csv.push_str(&format!("{},{}\n", user.name, user.email));
    }

    Ok(Download::new("users.csv", csv))
}
```

对于大型导出，将整个文件保存在内存中是不切实际的。相反，当生成块可能失败时，将块的[流](#streamed-responses)传递给`Download::try_stream`，例如使用模型的`cursor`读取行。 Laravel 在生成每个块时发送它：

```rust
use laravel::http::Download;
use laravel::stream::StreamExt;

use crate::models::User;

pub async fn export() -> Download {
    let rows = User::query()
        .cursor()
        .map(|row| row.map(|user| format!("{},{}\n", user.name, user.email)));

    Download::try_stream("users.csv", rows)
}
```

如果你的块流不会失败，请改用`Download::stream`。

<a name="streamed-responses"></a>
## 流式响应

有些响应需要一段时间才能生成，例如 AI 模型逐个令牌到达的回复或部署的实时输出。流式响应不是等到整个响应准备好，而是在每个块可用时立即将其发送到客户端。

要从异步闭包流式传输块，请返回`Streamed::channel`。一旦你的处理函数返回，闭包就开始运行，并用`sender.send`发送块：

```rust
use laravel::http::Streamed;

pub async fn deploy() -> Streamed {
    Streamed::channel(async |sender| {
        for step in ["Building", "Migrating", "Done"] {
            // Run the step...

            sender.send(format!("{step}\n")).await?;
        }

        Ok(())
    })
}
```

一旦客户端断开连接，`sender.send`就会失败，因此`?`干净地停止关闭。如果闭包返回任何其他错误，Laravel [报告](errors.md#reporting-errors)它会突然关闭响应，这样客户端就可以知道流被切断了。

流式响应默认使用`text/plain`。要发送其他内容类型，请将`content_type`链接到响应上：

```rust
pub async fn answer() -> Streamed {
    Streamed::channel(async |sender| {
        sender.send("# Summary\n\n").await?;
        sender.send("Here is the streamed Markdown reply.").await?;

        Ok(())
    })
    .content_type("text/markdown")
}
```

> [!NOTE]
> Laravel 在处理函数返回之后和发送响应正文之前保存会话。在返回流响应之前，在处理函数中进行任何[会话](session.md)更改，而不是在生产者闭包内。

如果您已经有一个无误的字节或字符串`Stream`（或用`stream!`构建一个），请将其直接传递给`Streamed::new`。 `laravel::stream`模块重新导出您需要的流实用程序，包括`StreamExt`用于`map`和`filter`等方法，以及`stream!`和`try_stream!`宏用于使用`yield`构建异步流。

在前端，您可以使用`@laravel/stream-react`或`@laravel/stream-vue`中的`useStream`钩子来使用流式响应。为您的前端安装包：

```shell
npm install @laravel/stream-react
```

`useStream`发送`POST`请求，所以在`src/routes/web.rs`中注册`route.post`的路由，如`route.post("/deploy", deploys::deploy)`。该钩子从`web`组设置的`XSRF-TOKEN`cookie中读取CSRF标记。一旦调用`send`，钩子就会自动将每个传入的块附加到`data`：

```tsx
import { useStream } from "@laravel/stream-react";

export default function Deploy() {
    const { data, isFetching, isStreaming, send } = useStream("/deploy");

    return (
        <div>
            <pre>{data}</pre>
            {isFetching && <p>Connecting...</p>}
            <button onClick={() => send({})} disabled={isStreaming}>
                Deploy
            </button>
        </div>
    );
}
```

<a name="streamed-json-responses"></a>
### 流式 JSON 响应

当您需要以 JSON 形式返回大型列表（例如数据库中的每个用户）时，将整个列表一次加载到内存中可能会很慢且成本高昂。相反，返回一个`JsonStream`，它会在每个项目到达时序列化并发送该项目。

将`JsonStream::try_new`与可能失败的流一起使用，例如模型查询的`cursor`，它一次从数据库读取一行。默认情况下，`JsonStream`将项目作为 JSON 数组发送：

```rust
use laravel::http::JsonStream;

use crate::models::User;

pub async fn users() -> JsonStream {
    JsonStream::try_new(User::query().cursor()) // [{"id":1,...},...]
}
```

如果您希望将数组包装在顶级键下的 JSON 对象中，请将`key`链接到流上：

```rust
pub async fn users() -> JsonStream {
    JsonStream::try_new(User::query().cursor()).key("users") // {"users":[{"id":1,...},...]}
}
```

如果查询中途失败，Laravel [报告](errors.md#reporting-errors) 会出现错误并突然结束响应，因此客户端看到的是不完整的 JSON，而不是看起来已完成的列表。如果您的直播不会失败，请改用`JsonStream::new`。要自己构建易错流而不是使用查询游标，请使用`laravel::stream`中的`try_stream!`，这样您就可以在流主体内使用`?`，并在每个项目准备就绪时使用`yield`。

在前端，`@laravel/stream-react`或`@laravel/stream-vue`中的`useJsonStream`钩子读取流式响应并在流完成后解析 JSON：

```tsx
import { useJsonStream } from "@laravel/stream-react";

type User = {
    id: number;
    name: string;
    email: string;
};

export default function Users() {
    const { data, send } = useJsonStream<{ users: User[] }>("/users");

    return (
        <div>
            <ul>
                {data?.users.map((user) => (
                    <li key={user.id}>{user.name}</li>
                ))}
            </ul>
            <button onClick={() => send({})}>Load Users</button>
        </div>
    );
}
```

<a name="event-streams"></a>
### 事件流

当您想要在服务器上发生事情时将更新推送到页面时，例如实时任务进度或添加到列表中的新任务，请返回`EventStream`以发送服务器发送的事件（`text/event-stream`）。将异步闭包传递给`EventStream::channel`，为每个事件调用`sender.send(...)`，并使用`?`来处理错误。您发送的每个值可以是文本、`Json`、`Html`或视图，Laravel 默认将其作为`update`事件发送：

```rust
use laravel::http::sse::EventStream;
use laravel::prelude::*;
use laravel::task;
use serde_json::json;

use crate::models::Export;

pub async fn progress(mut export: Export) -> EventStream {
    EventStream::channel(async move |sender| {
        loop {
            sender.send(Json(json!({ "percent": export.percent }))).await?;

            if export.percent >= 100 {
                break;
            }

            task::sleep(1.seconds()).await;

            let Some(updated) = Export::find(export.id).await? else {
                break;
            };

            export = updated;
        }

        Ok(())
    })
}
```

一旦客户端断开连接，`sender.send`就会失败，因此`?`干净地停止关闭。如果闭包返回任何其他错误，Laravel [报告](errors.md#reporting-errors)它会结束流，而不发送最终的`</stream>`事件。

如果您想为事件指定一个浏览器可以单独监听的自定义名称，请将其数据包装在`Event`中：

```rust
use laravel::http::sse::Event;

sender.send(Event::new("export-progress", Json(json!({ "percent": export.percent })))).await?;
```

如果你已经有一个万无一失的`Stream`，比如用`StreamExt::map`改造的[Redis订阅](redis.md#pubsub)，直接传给`EventStream::new`。

在前端，来自`@laravel/stream-react`或`@laravel/stream-vue`的`useEventStream`钩子监听`update`事件并在每个事件到达时更新`message`：

```tsx
import { useEventStream } from "@laravel/stream-react";

export default function Progress() {
    const { message } = useEventStream("/progress");

    return <div>{message}</div>;
}
```

当流用完事件时，Laravel 会发送包含`</stream>`的最终`update`事件，因此`@laravel/stream`钩子知道流已完成。如果您使用浏览器的`EventSource`API手动消费流，请在`</stream>`到达时关闭连接，这样浏览器就不会自动重新连接：

```js
const source = new EventSource("/progress");

source.addEventListener("update", (event) => {
    if (event.data === "</stream>") {
        source.close();

        return;
    }

    console.log(event.data);
});
```

您可以用`end_with`自定义最终事件，或者用`without_end_event`省略它：

```rust
EventStream::new(events).end_with(Event::new("done", "complete"));

EventStream::new(events).without_end_event();
```

虽然没有事件到达，Laravel 每 15 秒发送一条评论，这样代理就不会关闭连接。

<a name="responses-of-your-own"></a>
## 你自己的回应

如果您的应用程序中的多个处理函数返回相同类型的响应，您可以将其包装在您自己的实现`IntoResponse`的类型中。例如，对后台工作进行排队的 API 可能会定义一个`Accepted`类型，该类型将有效负载序列化为具有`202 Accepted`状态的 JSON：

```rust
use laravel::prelude::*;

pub struct Accepted<T>(pub T);

impl<T: Serialize> IntoResponse for Accepted<T> {
    fn into_response(self) -> Response {
        (StatusCode::ACCEPTED, Json(self.0)).into_response()
    }
}
```

处理函数现在可以直接返回`Accepted(job)`，并且由于`Accepted`实现`IntoResponse`，因此它还获得`with_header`、`with_headers`、`with_cookie`和`without_cookie`。

<a name="testing"></a>
## 测试

要测试路由返回的响应，请通过测试`Application`发送请求并将断言链接到响应上。例如，这些测试验证`/feed`返回 RSS 内容类型并且`/dashboard`重定向到`/home/dashboard`：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_feed_is_rss(app: Application) {
    app.get("/feed")
        .await
        .assert_ok()
        .assert_header("content-type", "application/rss+xml");
}

#[laravel::test]
async fn the_old_dashboard_redirects(app: Application) {
    app.get("/dashboard").await.assert_redirect_to("/home/dashboard");
}
```

要了解有关断言状态代码、标头、cookie、重定向和 JSON 响应的更多信息，请查看测试指南的[可用的断言](testing.md#available-assertions)部分。如果您想检查重定向到的页面，请查看[以下重定向](testing.md#following-redirects)。
