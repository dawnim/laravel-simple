# 请求

- [简介](#introduction)
- [访问请求](#accessing-the-request)
- [请求路径、主机和方法](#request-path-host-and-method)
- [请求标头](#request-headers)
- [内容协商](#content-negotiation)
- [Cookie](#cookies)
- [输入](#input)
    - [检索输入](#retrieving-input)
    - [查询字符串输入](#query-string-input)
    - [原始主体和 JSON](#the-raw-body-and-json)
    - [上次提交的输入](#old-input)
- [文件](#files)
    - [检索上传的文件](#retrieving-uploaded-files)
    - [文件名、类型和扩展名](#file-names-types-and-extensions)
    - [保留上传的文件](#keeping-uploaded-files)
- [带类型且已验证的输入](#typed-validated-input)
- [中间件输入](#input-in-middleware)
    - [转换输入](#transforming-input)

<a name="introduction"></a>
## 简介

Laravel 的`Request`类型允许您处理应用程序当前正在处理的 HTTP 请求。通过它，您可以读取请求的 URL、标头和 cookie，以及客户端提交的输入和文件。例如，注册表单的处理函数可能会读取用户键入的姓名和电子邮件地址，API 端点可能会读取其客户端发送的 JSON。

对于大多数表单和 API 端点，您不需要`Request`本身。相反，您可以将期望的输入描述为结构体，Laravel 会在处理函数运行之前验证输入。

<a name="accessing-the-request"></a>
## 访问请求

有时，处理函数需要的不仅仅是表单的字段，例如标头、cookie 或请求的 URL。要获取处理函数中的当前请求，请采用`Request`参数：

```rust
use laravel::prelude::*;

pub async fn store(request: Request) -> laravel::Result<Redirect> {
    let locale = request.header("accept-language").unwrap_or("en");

    // Store the user...

    Ok(redirect!(users::index))
}
```

Laravel 在处理函数运行之前读取请求的正文，因此 JSON 和表单输入可供使用。因为它读取主体，所以`Request`参数必须是处理函数的最后一个参数。如果您的处理函数还采用路由参数或其他参数，请将它们放在请求之前：

```rust
use laravel::prelude::*;

pub async fn update(Params(id): Params<u64>, request: Request) -> laravel::Result<Redirect> {
    // Update the user with the given ID...

    Ok(redirect!(users::index))
}
```

<a name="request-path-host-and-method"></a>
## 请求路径、主机和方法

您的处理函数通常需要知道请求发送到何处。例如，您可以根据请求的路径在导航中突出显示当前页面，或者从其完整 URL 构建链接。该请求提供了几种读取其路径、URL、主机和方法的方法：

```rust
use laravel::http::Method;

request.path();      // "/users/1"
request.url();       // "https://example.com/users/1", without the query string
request.full_url();  // "https://example.com/users/1?tab=posts"
request.origin();    // "https://example.com"
request.host();      // "example.com"
request.is_secure(); // Whether it was made over HTTPS
request.ip();        // The client's IP address, as an `IpAddr`, such as 203.0.113.5

if request.method() == Method::POST {
    // ...
}
```

要检查路径是否与模式匹配，请使用`resembles`。 `*`匹配路径的任何部分，因此`admin/*`匹配`/admin/users`和`/admin/users/1`：

```rust
if request.resembles("admin/*") {
    // ...
}
```

如果您的应用程序在负载均衡器后面运行，则`ip`、`host`和`is_secure`描述负载均衡器对您的应用程序的请求，而不是客户端的原始请求。一旦您[信任负载均衡器作为代理](middleware.md#trusting-proxies)，他们就会描述客户的要求。

有时您需要使用不同的查询字符串链接到当前页面，例如对列表进行排序或在页面之间移动。使用`full_url_with_query`添加或替换查询参数，使用`full_url_without_query`删除查询参数。例如`https://example.com/users?page=2`：

```rust
// "https://example.com/users?page=2&sort=name"
request.full_url_with_query([("sort", "name")]);
request.full_url_without_query(["page"]);        // "https://example.com/users"
```

要了解有关读取路由参数或检查哪个路由与请求匹配的更多信息（例如在中间件中），请查看路由指南的[访问当前路由](routing.md#accessing-the-current-route)部分。

<a name="request-headers"></a>
## 请求标头

要读取客户端发送的标头，例如发出请求的浏览器的`User-Agent`，请使用`header`。当客户端没有发送 header 时，返回`None`。如果您的 API 使用令牌对客户端进行身份验证，`bearer_token`将从`Authorization: Bearer`标头中读取令牌：

```rust
let agent = request.header("user-agent"); // Option<&str>
let token = request.bearer_token();       // Option<&str>
```

有时，您需要客户端发送的每个标头，例如在设置集成时记录 Webhook 提供商向您发送的内容。为此，请使用`headers`，它返回请求的`HeaderMap`。您可以循环遍历映射来读取每个标头的名称和值。标头的值可能包含非文本的字节，因此请使用`to_str`进行转换，这对于这些值会失败：

```rust
for (name, value) in request.headers() {
    tracing::info!(
        header = %name,
        value = value.to_str().unwrap_or("(not text)"),
        "Webhook header",
    );
}
```

该映射还可以为一个标头名称保存多个值，例如当客户端多次发送`Accept`标头时。要阅读所有内容，请使用`get_all`：

```rust
for value in request.headers().get_all("accept") {
    // ...
}
```

<a name="content-negotiation"></a>
## 内容协商

有时，一个 URL 可以服务多种客户端，例如需要 HTML 页面的浏览器和需要 JSON 的脚本。每个客户端在其`Accept`标头中列出了它可以处理的响应类型，并且请求提供了一些读取该列表的方法。

要检查客户端是否完全接受某种类型，请使用`accepts`。例如，在提供报告的 CSV 导出之前，您可以检查客户端是否可以接收 CSV：

```rust
if request.accepts(&["text/csv"]) {
    // Offer the CSV export...
}
```

要以客户喜欢的任何格式进行响应，请将您提供的类型传递给`prefers`。它遵循客户端`Accept`标头中的顺序和质量值，并在客户端不接受您的任何类型时返回`None`。例如，此处理函数将文档页面作为 Markdown 提供给需要 Markdown 的 AI 代理，并将文档页面作为 HTML 提供给浏览器：

```rust
use laravel::http::header;
use laravel::prelude::*;

pub async fn show(request: Request) -> Response {
    let markdown = "# Installation\n\nRun `cargo install laravel-rust-cli`.";

    match request.prefers(&["text/html", "text/markdown"]) {
        Some("text/markdown") => {
            ([(header::CONTENT_TYPE, "text/markdown")], markdown).into_response()
        }
        _ => view("docs.page", data! { markdown }).into_response(),
    }
}
```

如果只需要知道客户端是否需要JSON，则使用`wants_json`。当客户端最喜欢的类型是 JSON 时，例如发送`Accept: application/json`的 API 客户端，它会返回`true`。例如，此处理函数将帖子作为 JSON 返回给 API 客户端，并作为页面返回给其他所有人：

```rust
use laravel::prelude::*;

use crate::models::Post;

pub async fn index(request: Request) -> laravel::Result<Response> {
    let posts = Post::all().await?;

    if request.wants_json() {
        return Ok(Json(posts).into_response());
    }

    Ok(view("posts.index", data! { posts }).into_response())
}
```

浏览器和一些前端库（包括Inertia）可以在用户单击页面链接之前加载页面，因此页面会立即显示。这些请求带有`Sec-Purpose: prefetch`或`Purpose: prefetch`标头，`prefetch`为其返回`true`。用户可能永远不会看到预取的页面，因此请跳过计算页面浏览量等副作用：

```rust
if !request.prefetch() {
    // Count the page view...
}
```

<a name="cookies"></a>
## Cookie

要读取浏览器发送的cookie，例如用户选择的颜色主题，请使用`cookie`。在`web`组中的路由上，Laravel 会对您的 cookie 进行加密，因此`cookie`返回解密后的值。如果浏览器改变了cookie的值，`cookie`返回`None`：

```rust
let theme = request.cookie("theme"); // Option<String>
```

要了解有关设置和删除cookie的更多信息，请查看cookie指南的[发送cookies](cookies.md#sending-cookies)部分。

<a name="input"></a>
## 输入

<a name="retrieving-input"></a>
### 检索输入

要从提交的表单或 JSON 请求正文中读取输入，请为处理函数所需的字段定义一个结构。定义结构可以让处理函数专注于它要求的字段，并防止查询字符串参数渗透到表单或 JSON 有效负载中。当这些字段需要验证规则（例如最大长度）时，请使用[`Valid<T>`](#typed-validated-input)。当不需要验证规则时，将struct标记为`#[laravel::input]`，直接将body反序列化为`parse`：

```rust
use laravel::prelude::*;

#[laravel::input]
pub struct NewUser {
    name: String,
    email: String,
    #[serde(default)]
    subscribe: bool,
}

pub async fn store(request: Request) -> laravel::Result<Redirect> {
    let user: NewUser = request.parse()?;

    // Store the user...

    Ok(redirect!(users::index))
}
```

当读取 HTML 表单提交时，`parse`会自动将文本字段转换为结构体上的类型，例如将`age=42`转换为`u32`或将选中复选框的`"on"`值转换为`true`。由于浏览器会在提交表单时忽略未选中的复选框，因此将复选框`bool`字段标记为`#[serde(default)]`，因此它们默认为`false`。对于可以省略或`null`的可选字段，将字段类型包裹在`Option`中。

嵌套表单字段反序列化为嵌套结构和列表，就像 JSON 对象和数组一样。因此，`address[city]`填充`address`结构体的`city`字段，`items[0][sku]`填充`items`列表中第一项的`sku`。

如果输入不适合您的类型，`parse`会失败并出现[`InvalidInput`](errors.md#invalid-input)错误，该错误会用一条消息（例如“电子邮件字段为必填”）来命名每个错误字段。 Laravel 响应此错误的方式与验证失败的方式相同：它将浏览器重定向回表单，并为其他客户端提供`422`响应。这些是 Laravel 验证规则使用的相同英文消息。如果您想更改消息或为字段指定一个更友好的名称，请使用`Valid<T>`。要了解更多信息，请查看验证指南的[自定义消息和标签](validation.md#custom-messages-and-labels)部分。

Laravel 默认的中间件会去除除密码之外的每个输入值中的空格，并将空字符串转换为`null`。他们对查询字符串和正文执行此操作。要了解有关关闭某个字段或免除某个字段的更多信息，请查看中间件指南的[自定义默认值](middleware.md#customizing-the-defaults)部分。

<a name="query-string-input"></a>
### 查询字符串输入

搜索或列表页面通常从查询字符串中读取其过滤器，例如`/products?status=archived&max_price=50`。用`#[laravel::query]`标记一个结构，并在处理函数中采用`Query<T>`参数。它仅读取查询字符串，忽略请求的任何正文，并将文本解析为日期、枚举、数字和其他类型的字段：

```rust
use laravel::prelude::*;
use laravel::time::civil::Date;

#[derive(Serialize, Deserialize, Enum)]
#[serde(rename_all = "snake_case")]
pub enum Status {
    Active,
    Archived,
}

#[laravel::query]
pub struct ProductFilters {
    #[default]
    q: String,
    #[default = 1]
    #[validate(min_value(1))]
    page: u32,
    status: Option<Status>,
    max_price: Option<f64>,
    since: Option<Date>,
}

pub async fn index(Query(filters): Query<ProductFilters>) -> String {
    let max_price = filters.max_price.unwrap_or(100.0);

    // List the products...

    format!("Page {} for '{}' up to {max_price}", filters.page, filters.q)
}
```

`#[laravel::query]`对于每个有后备字段（`Option<T>`、`#[default]`或`#[default = value]`）都很宽松。当用户提交空白搜索表单（`?q=&page=`）或打开过时的书签（`?status=deleted&page=abc`）时，Laravel 会删除错误的参数并使用`None`或字段的默认值，而不是使页面失败。你也可以附加`#[validate(..)]`规则，如上面的`#[validate(min_value(1))]`，这样`?page=0`就回退到`1`。

不含`Option`或`#[default]`的字段为必填项，例如 OAuth 回调中的`code: String`。如果所需参数缺失、为空或无效，Laravel 将返回`400 Bad Request`并显示[`InvalidInput`](errors.md#invalid-input)错误。在`web`组中的路由上，浏览器收到 HTML 错误页面而不是重定向。需要 JSON 的请求以及所有路由到`api`组中的请求都会收到列出每个字段错误的 JSON 响应。

由于`Query<T>`不读取请求正文，因此它可能出现在处理函数参数中的任何位置，包括在`Valid<T>`或`Request`之前。当你的经纪人已经拿走`Request`时，你也可以直接调用`request.query::<ProductFilters>().await?`。

<a name="the-raw-body-and-json"></a>
### 原始主体和 JSON

`Valid<T>`和`request.parse()`仅读取命名字段，因此它们无法读取顶级为数组或单个值的JSON正文，例如`[{"sku": "A"}]`。要将 JSON 正文直接反序列化为列表或单个值，请改用`request.json()`：

```rust
use laravel::prelude::*;

#[laravel::input]
pub struct Item {
    sku: String,
    quantity: u32,
}

pub async fn import(request: Request) -> laravel::Result<String> {
    let items: Vec<Item> = request.json()?;

    // Import the items...

    Ok(format!("Imported {} items", items.len()))
}
```

如果正文不是 JSON，则`json`失败并出现`400`错误。如果 JSON 不适合您的类型，则会失败并显示命名字段的`422`错误，例如“需要 1.sku 字段”。对于没有`sku`的第二项。

有时您需要客户端发送的确切字节，例如验证 Stripe 的 Webhook 上的签名。为此，请使用`content`。在 Laravel 解析它或修剪任何空格之前，它会返回与客户端发送的正文完全相同的正文。对于 JSON 正文，即 JSON 文本，例如`{"name":"  Taylor  "}`。对于 URL 编码表单，它是编码文本，例如`name=++Taylor++`。没有正文的请求会给您一个空值。对于`multipart/form-data`主体，`content`返回`None`，因为Laravel将上传的文件保存到磁盘而不是将主体保存在内存中：

```rust
let payload = request.content().or_abort(400)?;
let signature = request.header("stripe-signature").or_abort(400)?;

// Verify the signature against the payload...
```

<a name="old-input"></a>
### 上次提交的输入

当表单验证失败时，Laravel 会将表单的输入闪烁到会话中，以便您可以使用用户输入的内容重新填写表单。您的模板通常会用`old`读取这个旧输入。要了解更多信息，请查看验证指南的[显示错误和旧输入](validation.md#errors-and-old-input)部分。

如果您想在处理函数中读取旧输入，请使用您期望的类型对请求调用`old`。当该字段不存在、其值不是您要求的类型或请求没有会话时，它返回`None`：

```rust
let name: Option<String> = request.old("name");
let tags = request.old::<Vec<String>>("tags").unwrap_or_default();
```

要自己刷新输入，例如在您自己的检查失败后，请使用请求的输入重定向回来：

```rust
return Ok(Redirect::back().with_input(&request));
```

> [!NOTE]
> 如果您的应用程序使用[Inertia](inertia.md)，则不需要旧的输入。Inertia表单将用户的输入保留在浏览器中。

<a name="files"></a>
## 文件

<a name="retrieving-uploaded-files"></a>
### 检索上传的文件

当用户上传头像或将照片附加到帖子中时，文件会到达`multipart/form-data`正文。将每个上传作为[经过验证的结构](validation.md#files)上的`UploadedFile`字段与表单的其他字段一起接收，并将文件的验证规则直接放置在该字段上：

```rust
use laravel::http::UploadedFile;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct UpdateProfile {
    #[validate(required, max_length(255))]
    name: String,
    #[validate(image, max_kilobytes(2048))]
    avatar: Option<UploadedFile>,
}

pub async fn update(Valid(form): Valid<UpdateProfile>) -> laravel::Result<Redirect> {
    if let Some(avatar) = form.avatar {
        // ...
    }

    Ok(Redirect::back())
}
```

对于用户可以省略的文件使用`Option<UploadedFile>`。如果用户在提交表单之前没有选择文件，则该字段为`None`。对于名为`photos[]`的`multiple`文件输入，请使用`Vec<UploadedFile>`，它按照用户选择的顺序保存文件。

默认情况下，上传的表单最大可以为 16 MB，并且最多可以上传 20 个文件。如果一个路由接受较大的文件，则给它一个自己的[`LimitUploads`](middleware.md#body-size)中间件，例如`.middleware(LimitUploads::megabytes(100))`。要允许更多文件，请设置`SERVER_MAX_FILE_UPLOADS`环境变量。超过任一限制的表单在处理函数运行之前都会收到`413`响应。

<a name="file-names-types-and-extensions"></a>
### 文件名、类型和扩展名

`UploadedFile`告诉您用户上传的文件，例如其大小和类型：

```rust
let name = avatar.client_name();          // "Taylor's photo.PNG"
let size = avatar.size();                 // In bytes
let content_type = avatar.content_type(); // Some("image/png")
let extension = avatar.extension();       // Some("png")
```

Laravel 通过读取文件的前几个字节来确定`content_type`和`extension`，而不是通过信任用户给它的名称。大多数格式（例如 PNG 图像和 PDF）都以可识别的签名开头。文本格式（例如 CSV 和纯文本文件）没有这种格式，因此两种方法都返回`None`。要接受 CSV 上传，请使用`extensions`规则检查其名称，如验证指南的[文件](validation.md#files)部分所示。

> [!WARNING]
> `client_name`、`client_extension`和`client_content_type`返回用户浏览器声明的内容。永远不要相信他们来决定文件是什么，也永远不要使用客户端名称作为路径。

有时您需要自己读取上传文件的内容，例如导入 CSV 文件中的联系人。对于小文件，`bytes`将整个文件读入内存。例如，此处理函数读取上传的 CSV 的每一行：

```rust
use laravel::http::UploadedFile;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct ImportContacts {
    #[validate(required, extensions("csv"), max_kilobytes(1024))]
    contacts: UploadedFile,
}

pub async fn import(Valid(form): Valid<ImportContacts>) -> laravel::Result<Redirect> {
    let bytes = form.contacts.bytes().await?;
    let contents = String::from_utf8_lossy(&bytes);

    for row in contents.lines() {
        // Import the contact...
    }

    Ok(Redirect::back())
}
```

对于大文件，您可能不希望一次将其全部加载到内存中。 Laravel 将每次上传保存到临时文件，并且`path`返回该文件所在的位置，因此您可以将其传递给读取文件本身的库，例如 CSV 解析器：

```rust
let path = form.contacts.path(); // &Path
```

<a name="keeping-uploaded-files"></a>
### 保留上传的文件

Laravel 将每次上传保存在临时目录中，并在请求完成后将其删除。要保留上传内容，请将其存储在您的[文件系统磁盘](filesystem.md)和`store`之一上。传递存储文件的目录，Laravel 为该文件指定一个唯一的、随机生成的名称：

```rust
let path = avatar.store("avatars").disk("public").await?;
```

`store`返回文件在磁盘上的路径，您可以将其保存在数据库中以便以后再次查找该文件。如果省略`.disk(..)`，Laravel 会将文件存储在默认磁盘上。

如果您想自己选择文件名，请使用`store_as`并在目录后面传递名称：

```rust
let path = avatar.store_as("avatars", "profile.png").disk("public").await?;
```

要了解有关存储上传的更多信息，例如首先验证上传，请查看文件存储指南的[文件上传](filesystem.md#file-uploads)部分。

<a name="typed-validated-input"></a>
## 带类型且已验证的输入

要接收表单的字段或 JSON 正文作为您自己的类型，请在标有`#[laravel::input]`的结构中描述它们，并在处理函数中采用`Valid<T>`参数。例如，此处理函数接收新用户的姓名和电子邮件地址：

```rust
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct NewUser {
    #[validate(required, max_length(100))]
    name: String,
    #[validate(required, email)]
    email: String,
}

pub async fn store(Valid(user): Valid<NewUser>) -> Redirect {
    // Store the user...

    redirect!(users::index)
}
```

您的处理函数仅在输入适合结构并通过其规则时运行。否则，Laravel 会将浏览器重定向回包含错误和用户键入的输入的表单，并且 API 客户端会收到列出错误的`422` JSON 响应。 `Valid<T>`读取请求的主体，因此它必须是处理函数的最后一个参数。要了解有关您可能使用的规则的更多信息，请查看[验证指南](validation.md)。

<a name="input-in-middleware"></a>
## 中间件输入

[中间件](middleware.md)也收到`Request`。在有请求之前，请求不会读取其正文，因此中间件首先不会看到表单或 JSON 正文的字段。要读取中间件中的正文输入，请先调用`load_input`，然后用`parse`反序列化您需要的字段。例如，此中间件记录每次登录尝试的电子邮件地址：

```rust
use laravel::http::{Next, Request, Response, middleware};

#[laravel::input]
struct LoginAttempt {
    email: Option<String>,
}

#[middleware]
pub async fn log_login_attempts(
    mut request: Request,
    next: Next,
) -> laravel::Result<Response> {
    request.load_input().await?;

    let attempt: LoginAttempt = request.parse()?;
    tracing::info!(email = attempt.email, "Login attempt");

    Ok(next.run(request).await)
}
```

<a name="transforming-input"></a>
### 转换输入

有时，中间件应该在每次读取每个路由时更改字段，而不强制加载正文。为此，请使用`transform_input`。一旦请求读取查询字符串和正文字段，Laravel 就会对它们运行转换。 Laravel 自己的`TrimStrings`和`ConvertEmptyStringsToNull`中间件就是这样工作的。例如，该中间件将`email`字段小写：

```rust
use laravel::http::{Next, Request, Response, middleware};
use serde_json::Value;

#[middleware]
pub async fn lowercase_emails(mut request: Request, next: Next) -> Response {
    request.transform_input(|input| {
        if let Some(Value::String(email)) = input.get_mut("email") {
            *email = email.to_lowercase();
        }
    });

    next.run(request).await
}
```

如果您只需要对输入或查询结构体上的特定字段进行小写或大写，您可以直接用`#[transform(lowercase)]`或`#[transform(uppercase)]`注释这些字段，而不用编写中间件。要了解更多信息，请查看验证指南的[转换输入字段](validation.md#transforming-input-fields)部分。
