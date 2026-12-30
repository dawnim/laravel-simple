# 文件存储

- [简介](#introduction)
- [配置](#configuration)
    - [公共盘](#the-public-disk)
    - [Laravel Cloud对象存储](#laravel-cloud-object-storage)
    - [S3 兼容磁盘](#s3-compatible-disks)
    - [通读磁盘](#read-through-disks)
- [获取磁盘实例](#obtaining-disk-instances)
    - [按需磁盘](#on-demand-disks)
- [检索文件](#retrieving-files)
    - [下载文件](#downloading-files)
    - [文件网址](#file-urls)
    - [临时网址](#temporary-urls)
    - [文件元数据](#file-metadata)
- [存储文件](#storing-files)
    - [流式传输大文件](#streaming-large-files)
    - [复制和移动文件](#copying-and-moving-files)
    - [文件上传](#file-uploads)
- [删除文件](#deleting-files)
- [目录](#directories)
- [测试](#testing)

<a name="introduction"></a>
## 简介

应用程序存储多种文件：用户头像、生成的发票和夜间报告导出。 `laravel::storage`模块提供跨本地文件系统、[Laravel Cloud对象存储](#laravel-cloud-object-storage)和 S3 兼容对象存储的统一 API，因此您的代码无论文件位于本地还是在云端，都可以以相同的方式读取和写入文件。

<a name="configuration"></a>
## 配置

文件位于指定磁盘上，其中每个磁盘映射到本地目录或与 S3 兼容的存储桶。 `FILESYSTEM_DISK`环境变量选择`laravel::storage`中顶级函数使用的默认磁盘。 Laravel 开箱即用地配置了三个磁盘：

| 磁盘 | 地点 | 访问 |
| --- | --- | --- |
| `local` | `storage/app/private`（默认磁盘）。 | 你的处理者和[临时网址](#temporary-urls)。 |
| `public` | `storage/app/public`. | 可从`/storage`公开下载。 |
| `s3` | 通过`AWS_*`变量配置桶。 | 由您的存储桶策略控制。 |

大多数应用程序只需要这些内置磁盘。要添加另一个磁盘，请从`Filesystems::from_env`开始创建`src/config/filesystems.rs`[配置文件](configuration.md#config-files)并注册您的磁盘。本地磁盘根目录是相对于应用程序的基本路径解析的：

```rust
// src/config/filesystems.rs
use laravel::config::filesystems::{Filesystems, LocalDisk};
use laravel::config::{self, Env};

#[config::section]
fn filesystems(env: &Env) -> Filesystems {
    let mut filesystems = Filesystems::from_env(env);

    filesystems.add_disk("documents", LocalDisk::new("storage/app/documents"));

    filesystems
}
```

将模块注册到`src/config/mod.rs`：

```rust
mod filesystems;
```

<a name="the-public-disk"></a>
### 公共盘

`public`磁盘存储可供公开访问的文件，例如用户头像。 Laravel 直接在`/storage`处提供其文件，因此存储在`avatars/1.png`处的文件将在`https://example.com/storage/avatars/1.png`处提供。

在您分配装载路径之前，不会通过 HTTP 提供自定义本地磁盘。只有挂载路径，只能通过[临时网址](#temporary-urls)下载文件。链`.public()`也允许直接公开下载：

```rust
filesystems.add_disk(
    "images",
    LocalDisk::new("storage/app/images").mount("/images").public(),
);

filesystems.add_disk(
    "documents",
    LocalDisk::new("storage/app/documents").mount("/documents"),
);
```

通过此配置，存储在`images`磁盘上`banners/hero.png`处的文件在`https://example.com/images/banners/hero.png`处公开提供，而`documents`磁盘上的文件只能通过签名[临时网址](#temporary-urls)在`/documents`下访问。

如果您的应用程序路由之一与磁盘挂载路径匹配，则您的路由优先。

<a name="laravel-cloud-object-storage"></a>
### Laravel Cloud对象存储

部署到[Laravel Cloud](https://laravel.com/cloud)时，将上传和生成的文件存储在[Laravel Cloud对象存储](https://laravel.com/cloud/docs/resources/object-storage)存储桶中，而不是本地文件系统中，因为容器磁盘在每次部署时都会重置，并且不会在实例之间共享。 Laravel Cloud对象存储开箱即用，无需额外的Cargo功能或 AWS SDK 依赖性。

当您将存储桶附加到 Laravel Cloud 仪表板中的环境时，Laravel 会自动将其注册到您选择的磁盘名称下。这会替换任何具有相同名称（例如`local`或`public`）的内置磁盘，因此您的应用程序可以在开发中继续使用本地磁盘，并在生产中切换到云存储桶，而无需更改代码。如果您在仪表板中将某个存储桶标记为环境的默认磁盘，则顶级`laravel::storage`会自动调用目标该存储桶。

存储桶的可见性适用于其所有文件。公共存储桶中的文件由存储桶的公共域提供[公共网址](#file-urls)，而私有存储桶中的文件只能通过签名的[临时网址](#temporary-urls)访问（有效期最长为 7 天）。如果您的应用程序同时存储公共文件和私有文件，请附加一个私有存储桶作为默认磁盘，并附加一个名为`public`的公共存储桶。

要从 Laravel Cloud 外部连接到 Laravel Cloud 存储桶，例如在本地开发期间，请使用仪表板中的存储桶名称、端点和访问密钥在`src/config/filesystems.rs`中注册`LaravelCloudDisk`（对于私有存储桶，请省略`.public_url(..)`）：

```rust
// src/config/filesystems.rs
use laravel::config::filesystems::LaravelCloudDisk;

filesystems.add_disk(
    "avatars",
    LaravelCloudDisk::new(
        "avatars",
        env.get::<String>("CLOUD_BUCKET_ENDPOINT").unwrap_or_default(),
        env.get::<String>("CLOUD_BUCKET_KEY").unwrap_or_default(),
        env.get::<String>("CLOUD_BUCKET_SECRET").unwrap_or_default(),
    )
    .public_url("https://avatars.laravel.cloud"),
);
```

<a name="s3-compatible-disks"></a>
### S3 兼容磁盘

要将文件存储在 Amazon S3 或任何与 S3 兼容的对象存储中，请在`Cargo.toml`中启用 Laravel 的`s3`Cargo功能：

```toml
[dependencies]
laravel-rust = { version = "0.1", features = ["s3"] }
```

接下来，在`.env`文件中设置`AWS_*`变量。如果您省略访问密钥和密钥，磁盘将回退到 AWS 开发工具包的默认凭证链，例如 EC2 或 ECS IAM 角色：

```ini
FILESYSTEM_DISK=s3

AWS_ACCESS_KEY_ID=your-key
AWS_SECRET_ACCESS_KEY=your-secret
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=your-bucket
```

`s3`磁盘可与任何 S3 兼容的服务配合使用，包括 Cloudflare R2、DigitalOcean Spaces 和 MinIO。将`AWS_ENDPOINT`设置为您的提供商的端点，并为需要路径样式 URL 的提供商（例如 MinIO）启用`AWS_USE_PATH_STYLE_ENDPOINT`：

```ini
AWS_ENDPOINT=https://objects.example.com
AWS_USE_PATH_STYLE_ENDPOINT=true
AWS_URL=https://cdn.example.com
```

`AWS_URL`设置[公共文件 URL](#file-urls)的基础URL，例如CDN域名。您的存储桶的策略控制文件是否可公开读取； Laravel 从不更改对象 ACL，因此为私有存储桶生成公共 URL 不会公开该文件。

如需配置额外的S3存储桶，请在`src/config/filesystems.rs`中添加`S3Disk`。您可以连动`credentials`、`endpoint`、`path_style`、`public_url`来自定义磁盘：

```rust
use laravel::config::filesystems::S3Disk;

filesystems.add_disk(
    "documents",
    S3Disk::new("acme-documents", "eu-west-1")
        .credentials(
            env.get::<String>("DOCS_AWS_ACCESS_KEY_ID").unwrap_or_default(),
            env.get::<String>("DOCS_AWS_SECRET_ACCESS_KEY").unwrap_or_default(),
        )
        .endpoint("https://objects.example.com")
        .path_style()
        .public_url("https://documents.example.com"),
);
```

<a name="read-through-disks"></a>
### 通读磁盘

将文件从一个磁盘迁移到另一个磁盘时（例如从本地存储移动到 S3），直读磁盘可让您的应用程序在转换期间保持在线状态。读取首先检查主磁盘，如果未命中，则回退到辅助磁盘，而写入始终以主磁盘为目标：

```rust
use laravel::config::filesystems::ReadThroughDisk;

filesystems.add_disk("uploads", ReadThroughDisk::new("s3", "local"));
```

默认情况下，当读取命中后备磁盘时，Laravel 会将文件复制到主磁盘，以便将来的读取从那里进行。如果该升级副本失败，读取仍然会成功，除非您链接`.throw_on_promotion_failure()`。要完全禁用自动升级，请链接`.without_promotion()`。

删除文件会将其从两个磁盘中删除，因此过时的副本无法从回退中重新出现。

<a name="obtaining-disk-instances"></a>
## 获取磁盘实例

`laravel::storage`中的顶级函数在您的默认磁盘上运行。例如，此处理函数将 CSV 报告写入默认磁盘：

```rust
use laravel::prelude::*;
use laravel::storage;

pub async fn store() -> laravel::Result<Redirect> {
    storage::put("reports/monthly.csv", "name,total\nTaylor,42\n").await?;

    Ok(Redirect::back())
}
```

要定位特定磁盘，请将其名称传递给`storage::disk`，它会使用相同的方法返回磁盘句柄：

```rust
storage::disk("s3")?
    .put("reports/monthly.csv", "name,total\nTaylor,42\n")
    .await?;
```

存储功能可以在应用程序运行的任何地方工作，包括处理函数、控制台命令和队列任务。路径是相对于磁盘根目录的，因此`local`磁盘上的`reports/monthly.csv`映射到`storage/app/private/reports/monthly.csv`。以`/`开头或包含`..`段的路径将被拒绝并显示`storage::InvalidPath`。

<a name="on-demand-disks"></a>
### 按需磁盘

当您需要配置中未定义的磁盘时（例如传递给控制台命令的目录），请使用`storage::build`动态构建一个：

```rust
use laravel::config::filesystems::LocalDisk;
use laravel::storage;

let imports = storage::build(LocalDisk::new("/var/imports"))?;

let orders = imports.get("orders.csv").await?;
```

按需本地盘未注册为 HTTP 挂载，无法生成 URL，但仍可以提供服务[下载](#downloading-files)。按需 S3 磁盘可以像往常一样生成公共 URL 和临时 URL。

<a name="retrieving-files"></a>
## 检索文件

使用`storage::get`读取文件的字节，或使用`storage::json`将JSON文件反序列化为任何实现`Deserialize`的类型：

```rust
use laravel::storage;
use serde::Deserialize;

#[derive(Deserialize)]
struct Settings {
    theme: String,
    notifications: bool,
}

let contents = storage::get("reports/monthly.csv").await?;

let settings: Settings = storage::json("settings.json").await?;
```

因为`get`和`json`将整个文件缓冲在内存中，所以它们用`storage::TooLarge`拒绝大于8 MiB的文件。对于较大的文件，请使用`get_with_limit`提高限制或使用`read_stream`分块传输文件：

```rust
use laravel::storage;
use laravel::stream::TryStreamExt;

let contents = storage::get_with_limit("exports/orders.csv", 32 * 1024 * 1024)
    .await?;

let mut file = storage::read_stream("exports/orders.csv").await?;

while let Some(chunk) = file.stream.try_next().await? {
    // Process each chunk of bytes...
}
```

检查是否存在`storage::exists`或`storage::missing`的文件：

```rust
if storage::exists("reports/monthly.csv").await? {
    // ...
}
```

读取丢失的文件返回`storage::NotFound`。直接从处理函数返回该错误会产生`500`响应，因为缺少内部文件通常表明存在错误。当请求指定文件名时，将`NotFound`转换为`404`：

```rust
use laravel::prelude::*;
use laravel::storage::{self, Bytes, NotFound};

pub async fn show(Params(name): Params<String>) -> laravel::Result<Bytes> {
    match storage::get(&format!("reports/{name}")).await {
        Err(error) if error.is::<NotFound>() => Err(laravel::abort(404)),
        contents => contents,
    }
}
```

<a name="downloading-files"></a>
### 下载文件

从处理函数返回`storage::download`以提示浏览器保存文件。默认情况下，浏览器使用路径的文件名；链`.name(..)`来定制它。要在浏览器中显示内联文件（例如 PDF 或图像），请改用`storage::response`。如果文件不存在则返回`404`：

```rust
use laravel::prelude::*;
use laravel::storage::{self, FileResponse};

use crate::models::User;

pub async fn invoice(
    user: Authenticated<User>,
    Params(id): Params<u64>,
) -> laravel::Result<FileResponse> {
    // Verify that the user is authorized to view this invoice...

    Ok(storage::download(&format!("invoices/{id}.pdf"))?.name("Invoice.pdf"))
}
```

由于下载会通过您的处理函数，因此您可以授权每个请求。对发票等私人文件使用`download`，而不是公开公共 URL。

<a name="file-urls"></a>
### 文件网址

调用`url`获取`public`盘、标有`.public()`的自定义本地盘、公共Laravel Cloud存储桶或S3盘上文件的公共URL：

```rust
use laravel::storage;

let url = storage::disk("public")?.url("avatars/1.png").await?;
```

在`public`盘上，返回`https://example.com/storage/avatars/1.png`。在公共 Laravel Cloud 存储桶上，它返回存储桶公共域下的 URL。在 S3 磁盘上，如果已配置，则使用`AWS_URL`，否则使用存储桶的 URL。

<a name="temporary-urls"></a>
### 临时网址

要授予对私有文件的限时访问权限，请生成签名的临时 URL：

```rust
use laravel::prelude::*;
use laravel::storage;

let url = storage::temporary_url("invoices/1.pdf", 5.minutes()).await?;
```

在本地磁盘上，Laravel 用`APP_KEY`对 URL 进行签名，并从磁盘的[安装](#the-public-disk)提供服务。在 S3 和 Laravel Cloud 上，预签名 URL 将浏览器直接定向到您的存储桶。

您还可以使用`temporary_upload_url`让浏览器直接上传到磁盘（避免通过 S3 或 Laravel Cloud 上的应用程序服务器路由视频等大文件），它返回签名的 URL、HTTP 方法和所需的标头：

```rust
let upload = storage::temporary_upload_url("incoming/video.mp4", 5.minutes()).await?;

// Send upload.url, upload.method, and upload.headers to the browser...
```

<a name="file-metadata"></a>
### 文件元数据

使用`size`、`last_modified`和`mime_type`检查单个属性，或使用`metadata`一次性检索所有三个属性：

```rust
use laravel::storage;

let bytes = storage::size("reports/monthly.csv").await?;
let modified = storage::last_modified("reports/monthly.csv").await?;
let mime_type = storage::mime_type("reports/monthly.csv").await?;

let metadata = storage::metadata("reports/monthly.csv").await?;

let size = metadata.size;
let content_type = metadata.content_type;
let last_modified = metadata.last_modified;
```

由于 MIME 类型是从文件名推断或由存储后端报告的，而不是检查文件字节，因此不要依赖`mime_type`进行安全验证。

<a name="storing-files"></a>
## 存储文件

使用`storage::put`写入文件，替换该路径下的任何现有文件。它接受拥有或借用的字符串和字节片。例如，这存储了一个 CSV 字符串和通过[HTTP客户端](http-client.md)获取的头像：

```rust
use laravel::http::client;
use laravel::storage;

storage::put("reports/monthly.csv", "name,total\nTaylor,42\n").await?;

let avatar = client::get("https://example.com/avatars/taylor.png")
    .ensure_successful()
    .await?;

storage::put("avatars/1.png", avatar.bytes()).await?;
```

<a name="streaming-large-files"></a>
### 流式传输大文件

`put`将整个文件保存在内存中。对于视频或数据库导出等大文件，使用`write_stream`将块在到达时直接流式传输到存储：

```rust
use laravel::http::client;
use laravel::storage;

let export = client::get("https://partner.example.com/exports/orders.csv")
    .stream()
    .await?;

storage::disk("s3")?
    .write_stream("exports/orders.csv", export.chunks())
    .await?;
```

要以块的形式从存储中传输文件，请调用`read_stream`。它的`stream`字段产生文件的字节，您可以将其直接通过管道传输到另一个磁盘上的`write_stream`。

<a name="copying-and-moving-files"></a>
### 复制和移动文件

使用`copy`和`move_to`在单个磁盘内复制或移动文件，或者使用`copy_to_disk`和`move_to_disk`跨磁盘传输文件（`copy_to_disk_as`和`move_to_disk_as`将文件存储在目标磁盘的不同路径中）：

```rust
use laravel::storage;

storage::copy("reports/annual.pdf", "archive/annual.pdf").await?;

let local = storage::disk("local")?;
let s3 = storage::disk("s3")?;

local.copy_to_disk(&s3, "reports/annual.pdf").await?;

local.move_to_disk_as(&s3, "reports/annual.pdf", "archive/annual.pdf").await?;
```

跨磁盘移动文件时，首先会复制该文件，只有在复制成功时才会删除原始文件。

<a name="file-uploads"></a>
### 文件上传

用户上传的头像和文档等到达[验证表单](validation.md#files)上的`UploadedFile`字段。调用`.store(directory)`将文件保存为随机生成的文件名，扩展名源自其内容。 `store`返回存储的路径，以便您可以将其保存在数据库中：

```rust
use laravel::http::UploadedFile;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct UpdateAvatar {
    #[validate(required, image, max_kilobytes(2048))]
    avatar: UploadedFile,
}

pub async fn update(Valid(form): Valid<UpdateAvatar>) -> laravel::Result<Redirect> {
    let path = form.avatar.store("avatars").disk("public").await?;

    // Save the path on the user...

    Ok(Redirect::back())
}
```

省略`.disk(..)`将写入您的默认磁盘。要自行选择文件名，请使用`store_as`。例如，此处理函数以用户 ID 命名每个头像：

```rust
use laravel::prelude::*;

use crate::models::User;

pub async fn update(
    user: Authenticated<User>,
    Valid(form): Valid<UpdateAvatar>,
) -> laravel::Result<Redirect> {
    let extension = form.avatar.extension().unwrap_or("png");

    form.avatar
        .store_as("avatars", format!("{}.{extension}", user.id))
        .disk("public")
        .await?;

    Ok(Redirect::back())
}
```

`extension()`检查文件的内容而不是客户端提供的文件名，因此在`image`验证规则通过后，保证它是有效的图像扩展名，例如`png`或`jpg`。

切勿将`client_name`传递给`store_as`，因为用户控制该值并且可能覆盖其他用户的文件。要了解有关检查上传文件的更多信息，请查看请求指南的[文件上传](requests.md#files)部分。

<a name="deleting-files"></a>
## 删除文件

使用`storage::delete`删除文件。删除不存在的路径成功且没有错误：

```rust
use laravel::storage;

storage::delete("avatars/1.png").await?;
```

<a name="directories"></a>
## 目录

使用`files`列出目录中的文件，使用`all_files`包含嵌套子目录中的文件。同样，`directories`和`all_directories`列出子目录和嵌套子目录。每个都会返回一个路径流，您可以使用`try_collect`收集这些路径：

```rust
use laravel::storage;
use laravel::stream::TryStreamExt;

let reports: Vec<String> = storage::files("reports")?.try_collect().await?;
```

使用`make_directory`创建一个目录以及任何缺少的父目录；如果该目录已经存在，则成功且不会出现错误。使用`delete_directory`删除目录及其所有内容：

```rust
storage::make_directory("reports/2026").await?;

storage::delete_directory("reports/2025").await?;
```

<a name="testing"></a>
## 测试

在测试开始时调用`storage::fake`，在测试期间将任何磁盘（包括`s3`）替换为隔离的空临时目录：

```rust
use laravel::http::client::Attachment;
use laravel::model::create;
use laravel::storage;
use laravel::testing::prelude::*;

use app::models::User;

#[laravel::test]
async fn users_can_upload_an_avatar(app: Application) -> laravel::Result<()> {
    let disk = storage::fake("public")?;

    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    app.post("/avatar")
        .acting_as(&user)
        .attach("avatar", Attachment::from_path("tests/fixtures/avatar.png"))
        .await
        .assert_redirect();

    disk.assert_exists(&format!("avatars/{}.png", user.id)).await;

    Ok(())
}
```

返回的fake还提供`assert_missing`和`assert_contents`来验证文件是否存在或确切的字节。每个测试的假测试都与其自己的应用程序隔离，因此并发测试从不共享文件。您可以在[测试指南](testing.md#making-requests)中了解有关构建测试请求的更多信息。
