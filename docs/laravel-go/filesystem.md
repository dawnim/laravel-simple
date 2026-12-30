# 文件存储

- [简介](#introduction)
- [配置](#configuration)
    - [公共磁盘](#the-public-disk)
    - [Laravel Cloud 对象存储](#laravel-cloud-object-storage)
    - [S3 兼容磁盘](#s3-compatible-disks)
        - [超时设置](#s3-timeouts)
        - [加密与存储类型](#s3-encryption-and-storage-class)
        - [AWS 凭证](#aws-credentials)
    - [通读磁盘](#read-through-disks)
- [获取磁盘实例](#obtaining-disk-instances)
    - [按需磁盘](#on-demand-disks)
- [检索文件](#retrieving-files)
    - [下载文件](#downloading-files)
    - [文件网址](#file-urls)
    - [临时网址](#temporary-urls)
    - [文件路径](#file-paths)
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

应用程序存储各种类型的文件，例如用户上传的头像、您生成的发票以及导出的夜间报告。 `storage`包为您提供了一个用于服务器磁盘上、[Laravel Cloud 对象存储](#laravel-cloud-object-storage)中以及与 S3 兼容的对象存储中的文件的 API，因此无论文件位于您的服务器上还是在云中，读取和写入文件的代码都保持不变。

<a name="configuration"></a>
## 配置

文件位于指定磁盘上，每个磁盘要么是服务器上的目录，要么是 S3 兼容存储中的存储桶。 `FILESYSTEM_DISK`环境变量命名默认磁盘，供`storage`包的函数使用。 Laravel 为您定义了三个磁盘：

| 磁盘 | 地点 | 访问 |
| --- | --- | --- |
| `local` | `storage/app/private`（默认磁盘）。 | 你的处理者和[临时网址](#temporary-urls)。 |
| `public` | `storage/app/public`. | 任何人，来自`/storage`。 |
| `s3` | 设置`AWS_BUCKET`后，`AWS_*`变量配置的桶。 | 无论您的存储桶策略允许谁。 |

这些磁盘足以满足大多数应用的需要。若要增加磁盘，例如为文档单独设置目录，请在应用选项的 [`configure` 函数](configuration.md#changing-laravels-configuration)中将它添加到 `cfg.Filesystems.Disks`。Laravel 在应用运行和测试时都会执行此函数。本地磁盘的根目录相对于应用的[基础路径](configuration.md#the-base-path)。

```go
// bootstrap/app.go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		// ...
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.Filesystems.Disks["documents"] = config.LocalDisk{Root: "storage/app/documents"}
}
```

<a name="the-public-disk"></a>
### 公共磁盘

`public` 磁盘用于存储任何人都能下载的文件，例如用户头像。Laravel 在 `/storage` 路径下提供这些文件。存储在 `avatars/1.png` 的头像可通过 `https://example.com/storage/avatars/1.png` 访问。

您添加的本地磁盘不会通过 HTTP 提供服务，除非您为其指定`Mount`（提供磁盘文件服务的 URL 路径）。仅挂载时，磁盘的文件只能通过[临时网址](#temporary-urls)下载。设置`Public`让任何人都可以直接下载：

```go
cfg.Filesystems.Disks["images"] = config.LocalDisk{
	Root:   "storage/app/images",
	Mount:  "/images",
	Public: true,
}

cfg.Filesystems.Disks["documents"] = config.LocalDisk{
	Root:  "storage/app/documents",
	Mount: "/documents",
}
```

通过此配置，任何人都可以从`https://example.com/images/banners/hero.png`下载`images`盘`banners/hero.png`处的文件，而只能通过临时 URL 从`/documents`下载`documents`盘上的文件。

如果应用程序的路由之一与磁盘的挂载路径匹配，则您的路由优先。

<a name="laravel-cloud-object-storage"></a>
### Laravel Cloud 对象存储

当您部署到[Laravel Cloud](https://laravel.com/cloud)时，请将上传和生成的文件保留在[Laravel Cloud 对象存储](https://laravel.com/cloud/docs/resources/object-storage)的存储桶中，而不是服务器的磁盘上，因为每次部署都从一个新磁盘开始，并且您的实例不共享一个磁盘。 Laravel Cloud 对象存储开箱即用，无需安装 AWS SDK。

在 Laravel Cloud 控制台将存储桶挂载到环境后，Laravel 会按你选择的磁盘名称添加对应的磁盘。如果名称与内置磁盘相同（如 `local` 或 `public`），新磁盘会替代同名磁盘。这样即可在开发时使用本地磁盘，生产时使用 Cloud 存储桶，无需更改代码。在控制台将存储桶设为环境的默认磁盘后，`storage` 包的函数就会使用该存储桶。

存储桶的可见性适用于其所有文件。公共存储桶中的文件在存储桶的公共域上有[公共网址](#file-urls)，而私有存储桶中的文件只能通过[临时网址](#temporary-urls)下载，最长持续7天。如果您的应用程序同时存储公共文件和私有文件，请附加一个私有存储桶作为默认磁盘，并附加一个名为`public`的公共存储桶。

若要从 Laravel Cloud 外部访问存储桶，例如在本地开发时，请在 `configure` 函数中添加 `config.CloudDisk`，并填入控制台提供的存储桶名称、端点和访问密钥。私有存储桶请省略 `URL`。

```go
cfg.Filesystems.Disks["avatars"] = config.CloudDisk{
	Bucket:   "avatars",
	Endpoint: env.String("CLOUD_BUCKET_ENDPOINT"),
	URL:      "https://avatars.laravel.cloud",
	Credentials: config.AWSCredentials{
		AccessKeyID:     env.String("CLOUD_BUCKET_KEY"),
		SecretAccessKey: env.String("CLOUD_BUCKET_SECRET"),
	},
}
```

<a name="s3-compatible-disks"></a>
### S3 兼容磁盘

要将文件存储到 Amazon S3 或其他兼容 S3 的对象存储，请在 `.env` 中设置 `AWS_*` 变量。设置 `AWS_BUCKET` 后会添加 `s3` 磁盘，Laravel 自行签署 S3 请求，无需安装 AWS SDK。如果省略访问密钥 ID 和密钥，Laravel 会采用与 AWS 命令行工具相同的方式查找[凭证](#aws-credentials)，包括通过 EC2 或 ECS 的 IAM 角色获取。

```ini
FILESYSTEM_DISK=s3

AWS_ACCESS_KEY_ID=your-key
AWS_SECRET_ACCESS_KEY=your-secret
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=your-bucket
```

`s3` 磁盘支持所有兼容 S3 的服务，包括 Cloudflare R2、DigitalOcean Spaces 和 MinIO。将 `AWS_ENDPOINT` 设为服务商提供的端点。使用 MinIO 等要求路径式 URL 的服务时，启用 `AWS_USE_PATH_STYLE_ENDPOINT`。使用 Cloudflare R2 时，还需将 `AWS_DEFAULT_REGION` 设为 `auto`。

```ini
AWS_ENDPOINT=https://objects.example.com
AWS_USE_PATH_STYLE_ENDPOINT=true
AWS_URL=https://cdn.example.com
```

`AWS_URL` 设置磁盘[公开文件地址](#file-urls)的前缀，例如 CDN 域名。存储桶策略决定文件能否公开读取。Laravel 不会修改文件权限，因此为私有存储桶内的文件生成公开地址不会使其对外开放。

要配置另一个S3存储桶，请在`configure`函数中添加`config.S3Disk`。您还可以设置`Credentials`、`Endpoint`、`PathStyle`、`URL`来自定义磁盘：

```go
cfg.Filesystems.Disks["documents"] = config.S3Disk{
	Bucket:    "acme-documents",
	Region:    "eu-west-1",
	Endpoint:  "https://objects.example.com",
	PathStyle: true,
	URL:       "https://documents.example.com",
	Credentials: config.AWSCredentials{
		AccessKeyID:     env.String("DOCS_AWS_ACCESS_KEY_ID"),
		SecretAccessKey: env.String("DOCS_AWS_SECRET_ACCESS_KEY"),
	},
}
```

<a name="s3-timeouts"></a>
#### 超时设置

默认情况下，S3 磁盘建立 TCP 连接最多等待 30 秒，请求本身不设超时。可在 `config.S3Disk` 中设置 `ConnectTimeout` 和 `Timeout` 修改这两项限制。

```go
cfg.Filesystems.Disks["documents"] = config.S3Disk{
	Bucket:         "acme-documents",
	Region:         "eu-west-1",
	ConnectTimeout: 5 * time.Second,
	Timeout:        30 * time.Second,
}
```

`Timeout` 适用于每次请求，包含发送文件的时间。分段上传时，每段单独计时。下载时计时截止到 S3 返回响应头，后续读取文件的时间不受限制。

<a name="s3-encryption-and-storage-class"></a>
#### 加密与存储类型

如果存储桶策略拒绝未请求服务端加密的上传，默认 S3 磁盘的每次写入都会返回 `AccessDenied`。在 `config.S3Disk` 上设置 `ServerSideEncryption` 即可为该磁盘写入的所有文件请求加密。还可以指定用于加密文件的 KMS 密钥，并为不常读取的文件选择成本较低的存储类型。

```go
cfg.Filesystems.Disks["uploads"] = config.S3Disk{
	Bucket:               "acme-uploads",
	Region:               "eu-west-1",
	ServerSideEncryption: "aws:kms",
	KMSKeyID:             "alias/uploads",
	BucketKeyEnabled:     true,
	StorageClass:         "STANDARD_IA",
}
```

如需使用 S3 管理的密钥，请将 `ServerSideEncryption` 设为 `AES256`，并省略 `KMSKeyID` 和 `BucketKeyEnabled`。`BucketKeyEnabled` 用于启用 S3 存储桶密钥，通过减少对 KMS 的请求来降低费用。

<a name="aws-credentials"></a>
#### AWS 凭证

在 AWS 上，您通常会给服务器一个 IAM 角色，而不是将长期密钥复制到`.env`中。当磁盘没有密钥时，Laravel 会在`AWS_*`环境变量中查找凭证，然后在`AWS_PROFILE`命名的配置文件中查找，然后在 EC2、ECS 或 EKS 为服务器提供的角色中查找，并在角色的临时凭证过期之前刷新它们。如果没有`AWS_DEFAULT_REGION`，Laravel 会在相同位置查找区域，并在没有设置 1 的情况下使用`us-east-1`。

在您自己的机器上，您可以设置`AWS_PROFILE`作为您已在AWS命令行工具中使用的配置文件，包括您使用`aws sso login`登录的配置文件：

```ini
AWS_PROFILE=acme-staging
AWS_BUCKET=acme-staging-uploads
```

<a name="read-through-disks"></a>
### 通读磁盘

当您将文件从一个磁盘移动到另一个磁盘（例如从本地存储移动到 S3）时，直读磁盘可让您的应用程序在移动过程中保持在线状态。读取首先检查主磁盘，当主磁盘没有文件时回退到辅助磁盘，而写入始终转到主磁盘：

```go
cfg.Filesystems.Disks["uploads"] = config.ReadThroughDisk{Primary: "s3", Fallback: "local"}
```

默认情况下，当读取在后备磁盘上找到文件时，Laravel 会将该文件复制到主磁盘，以便将来的读取在那里找到它。如果该复制失败，Laravel 会记录失败并且读取仍然成功，除非您将`Promotion`设置为`config.PromoteRequired`。要将文件保留在后备磁盘上，请将`Promotion`设置为`config.PromoteNever`。

删除文件会将其从两个磁盘中删除，因此过时的副本无法从回退中重新出现。

<a name="obtaining-disk-instances"></a>
## 获取磁盘实例

`storage`包的功能可以在您的默认磁盘上运行。每个都首先获取一个上下文，然后在处理函数中传递请求。例如，此处理函数将 CSV 报告写入默认磁盘：

```go
package reports

import (
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	err := storage.Put(r, "reports/monthly.csv", []byte("name,total\nTaylor,42\n"))
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

要定位特定磁盘，请将其名称传递给`storage.Use`，这将返回一个磁盘，其中包含每个包功能的方法。当您的配置没有具有该名称的磁盘时，调用会出现混乱：

```go
err := storage.Use("s3").Put(r, "reports/monthly.csv", []byte("name,total\nTaylor,42\n"))
```

存储函数可以在应用程序运行的任何地方工作，包括处理函数、[控制台命令](console.md)和[队列任务](queues.md)。在处理函数外，传递您收到的`ctx`。路径是相对于磁盘根目录的，所以`local`磁盘上的`reports/monthly.csv`映射到`storage/app/private/reports/monthly.csv`。以`/`开头或包含`..`段的路径失败，并出现与`fs.ErrInvalid`匹配的错误。

`web.DiskDownload` 等函数接收磁盘实例。默认磁盘传入 `storage.From(r)`，指定磁盘可传入 `storage.Use("public")`。

<a name="on-demand-disks"></a>
### 按需磁盘

需要使用配置中未定义的磁盘时，例如将目录作为参数传给控制台命令，可通过 `storage.Build` 创建磁盘。

```go
import (
	"go.laravel.com/config"
	"go.laravel.com/storage"
)

imports, err := storage.Build(ctx, config.LocalDisk{Root: "/var/imports"})
if err != nil {
	return err
}

orders, err := imports.Get(ctx, "orders.csv")
```

Laravel 不提供内置的本地磁盘，因此它没有挂载并且无法生成 URL，尽管它仍然可以发送[下载](#downloading-files)。内置的 S3 或 Laravel Cloud磁盘照常生成公共 URL 和临时 URL。

<a name="retrieving-files"></a>
## 检索文件

使用 `storage.Get` 读取文件字节，或使用 `storage.JSON` 将 JSON 文件解码为方括号中指定的类型，例如设置结构体。

```go
import "go.laravel.com/storage"

type Settings struct {
	Theme         string `json:"theme"`
	Notifications bool   `json:"notifications"`
}

contents, err := storage.Get(r, "reports/monthly.csv")

settings, err := storage.JSON[Settings](r, "settings.json")
```

`Get` 和 `JSON` 会将整个文件读入内存，文件超过 8 MiB 时返回匹配 `storage.ErrTooLarge` 的错误。处理大文件时，可通过 `GetWithLimit` 提高上限，或通过 `ReadStream` 打开文件并逐步读取。`ReadStream` 返回的 `*storage.File` 实现了 `io.ReadSeekCloser`，可传给任何接受 `io.Reader` 的函数，例如 `csv.NewReader`。使用完毕后记得关闭文件。

```go
contents, err := storage.GetWithLimit(ctx, "exports/orders.csv", 32<<20)

file, err := storage.ReadStream(ctx, "exports/orders.csv")
if err != nil {
	return err
}
defer file.Close()

orders := csv.NewReader(file)

// Read each order...
```

检查是否存在`storage.Exists`或`storage.Missing`的文件：

```go
exists, err := storage.Exists(r, "reports/monthly.csv")
```

读取丢失的文件失败，并出现与`fs.ErrNotExist`匹配的错误。使用`web.Fail`从处理函数返回该错误会产生`500`响应，因为丢失的内部文件通常意味着存在错误。当请求命名文件时，用`404`代替回答：

```go
package reports

import (
	"errors"
	"io/fs"
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	contents, err := storage.Get(r, "reports/"+r.PathValue("name"))
	if errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(contents))
}
```

<a name="downloading-files"></a>
### 下载文件

从处理器返回 `web.DiskDownload` 可让浏览器提示用户保存文件。浏览器使用传入的文件名，传入 `""` 时则使用路径中的文件名。要在浏览器内显示 PDF 或图片等文件，请返回 `web.DiskFile`。文件不存在时，两者都返回 `404`。

```go
package invoices

import (
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func Download(r *web.Request) *web.Response {
	// Verify that the user is authorized to view this invoice...

	path := "invoices/" + r.PathValue("invoice") + ".pdf"

	return web.DiskDownload(storage.From(r), path, "Invoice.pdf")
}
```

由于下载会通过您的处理函数，因此您可以授权每个请求。对发票等私人文件使用`web.DiskDownload`，而不是公开公共 URL。

<a name="file-urls"></a>
### 文件网址

调用`URL`获取`public`磁盘、设置`Public`的本地磁盘、公共 Laravel Cloud 存储桶或 S3 磁盘上文件的公共 URL：

```go
link, err := storage.Use("public").URL(r, "avatars/1.png")
```

在`public`盘上，返回`https://example.com/storage/avatars/1.png`。在公共 Laravel Cloud 存储桶上，它返回存储桶公共域上的 URL。在 S3 磁盘上，如果您设置了它，则使用`AWS_URL`，否则使用存储桶自己的 URL。

<a name="temporary-urls"></a>
### 临时网址

要授予对私有文件的限时访问权限，请生成签名的临时 URL：

```go
link, err := storage.TemporaryURL(r, "invoices/1.pdf", 5*time.Minute)
```

在本地磁盘上，Laravel 使用您的应用程序密钥对 URL 进行签名，并从磁盘的[安装](#the-public-disk)处提供文件。在 S3 和 Laravel Cloud 上，签名的 URL 会将浏览器直接发送到您的存储桶。

要让浏览器提示下载文件，可以将 `storage.DownloadAs` 传给 `TemporaryURL`。还可用 `storage.ContentType` 指定文件的 MIME 类型。

```go
link, err := storage.TemporaryURL(r, "invoices/1.pdf", 5*time.Minute,
	storage.DownloadAs("Invoice.pdf"),
	storage.ContentType("application/pdf"),
)
```

要在浏览器内预览文件，请将 `storage.DownloadAs("Invoice.pdf")` 换成 `storage.InlineAs("Invoice.pdf")`。

还可以允许浏览器直接将文件上传至磁盘。使用 S3 或 Laravel Cloud 时，视频等大文件无需经过应用服务器。`TemporaryUploadURL` 会返回签名 URL，以及浏览器必须使用的 HTTP 方法和请求头。

```go
upload, err := storage.TemporaryUploadURL(r, "incoming/video.mp4", 5*time.Minute)
if err != nil {
	return web.Fail(err)
}

return web.JSON(map[string]any{
	"url":     upload.URL,
	"method":  upload.Method,
	"headers": upload.Header,
})
```

要指定浏览器必须发送的 `Content-Type` 请求头，请使用 `TemporaryUploadURLWithType`。

```go
upload, err := storage.TemporaryUploadURLWithType(r, "incoming/video.mp4", 5*time.Minute, "video/mp4")
```

该 URL 要求设置 `Content-Type: video/mp4` 请求头，但客户端上传文本文件时也能发送这个请求头。若应用只允许 MP4 视频，请在处理前校验上传的文件。

<a name="file-paths"></a>
### 文件路径

某些工具只能处理磁盘上的实际文件，例如图像库或命令行程序。在本地磁盘上，`Path` 返回文件在文件系统中的路径，传入空路径则返回磁盘根目录。对于 S3 或 Laravel Cloud 存储桶等非本地磁盘，`Path` 返回匹配 `errors.ErrUnsupported` 的错误，此时请直接读取文件字节。

```go
path, err := storage.Use("local").Path(r, "imports/orders.csv")
if errors.Is(err, errors.ErrUnsupported) {
	// Read the file's bytes from the bucket instead...
} else if err != nil {
	return web.Fail(err)
}
```

[通读磁盘](#read-through-disks)返回主磁盘上的路径，即使文件目前只存在于备用磁盘。[模拟磁盘](#testing)返回临时目录中的路径。文件及其父目录都可以尚未创建，因此在将路径交给写入程序前，请先确保目录存在，例如调用 `MakeDirectory`。Laravel 自身读写时会拒绝指向磁盘根目录之外的符号链接，其他程序获得路径后则可能跟随链接。

<a name="file-metadata"></a>
### 文件元数据

要查询单项文件信息，可使用 `Size`、`LastModified` 或 `MimeType`。使用 `Stat` 可一次获取三项信息，返回的 `storage.Metadata` 包含 `Size`、`ContentType` 和 `LastModified` 字段。

```go
size, err := storage.Size(r, "reports/monthly.csv")
modified, err := storage.LastModified(r, "reports/monthly.csv")
mimeType, err := storage.MimeType(r, "reports/monthly.csv")

metadata, err := storage.Stat(r, "reports/monthly.csv")
```

由于 MIME 类型来自文件名或存储服务而不是文件字节，因此不要依赖`MimeType`进行安全检查。

<a name="storing-files"></a>
## 存储文件

使用`storage.Put`写入文件，替换该路径中已有的任何文件。例如，这存储了一个 CSV 报告和一个使用[HTTP客户端](http-client.md)获取的头像，其响应的`Body`保存字节：

```go
import (
	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
)

err := storage.Put(r, "reports/monthly.csv", []byte("name,total\nTaylor,42\n"))

avatar, err := httpclient.EnsureSuccessful().Get(r, "https://example.com/avatars/taylor.png")
if err != nil {
	return web.Fail(err)
}

err = storage.Put(r, "avatars/1.png", avatar.Body)
```

<a name="streaming-large-files"></a>
### 流式传输大文件

`Put` 会将整个文件保存在内存中。视频或数据库导出等大文件可用 `WriteStream`，它会边读取 `io.Reader` 边写入存储。例如，下面的导入命令函数将合作方导出的文件[流式传输](http-client.md#streaming-responses)到 S3。

```go
package commands

import (
	"context"
	"net/http"

	"go.laravel.com/httpclient"
	"go.laravel.com/storage"
)

func importOrders(ctx context.Context) error {
	export, err := httpclient.EnsureSuccessful().
		Stream(ctx, http.MethodGet, "https://partner.example.com/exports/orders.csv")
	if err != nil {
		return err
	}
	defer export.Body.Close()

	return storage.Use("s3").WriteStream(ctx, "exports/orders.csv", export.Body)
}
```

要从存储中流式传输文件，请按[`ReadStream`](#retrieving-files)打开它。它返回的文件是`io.Reader`，所以你可以直接将它传递给另一个磁盘上的`WriteStream`。

<a name="copying-and-moving-files"></a>
### 复制和移动文件

使用`Copy`和`Move`复制或移动一个磁盘内的文件，或者使用`CopyToDisk`和`MoveToDisk`将文件传输到另一磁盘。 `CopyToDisk`和`MoveToDisk`的最后一个参数是目标磁盘上的路径，或`""`保持相同的路径：

```go
err := storage.Copy(r, "reports/annual.pdf", "archive/annual.pdf")

local := storage.Use("local")
s3 := storage.Use("s3")

err = local.CopyToDisk(r, "reports/annual.pdf", s3, "")

err = local.MoveToDisk(r, "reports/annual.pdf", s3, "archive/annual.pdf")
```

将文件移动到另一个磁盘时会先复制该文件，只有在复制成功后才会删除原始文件。

<a name="file-uploads"></a>
### 文件上传

用户上传的头像和文档等到达[经过验证的结构](validation.md#files)上的`*web.Upload`字段。使用磁盘和目录调用`Store`，以随机生成的名称保存文件，扩展名与其内容相匹配。 `Store`返回存储的路径，以便您可以将其保存到数据库中：

```go
package avatars

import (
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdateAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *UpdateAvatar) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Avatar.Store(r, storage.Use("public"), "avatars")
	if err != nil {
		return web.Fail(err)
	}

	// Save the path on the user...

	return web.Back()
}
```

要将文件存储在默认磁盘上，请输入`storage.From(r)`。要自行选择文件名，请使用`StoreAs`。例如，此处理函数在需要登录用户的路由上，以用户 ID 命名每个头像：

```go
import (
	"fmt"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	name := fmt.Sprintf("%d.%s", user.ID, form.Avatar.Extension())

	if _, err := form.Avatar.StoreAs(r, storage.Use("public"), "avatars", name); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

`Extension` 通过文件字节识别类型。通过 `Image` 规则校验后，即使客户端提供的文件名有误，所得扩展名也会是 `png` 或 `jpg` 等图片格式。

切勿将上传的`Name`传递给`StoreAs`，因为用户控制该值并可能覆盖其他用户的文件。要了解有关检查上传文件的更多信息，请查看请求指南的[文件](requests.md#files)部分。

<a name="deleting-files"></a>
## 删除文件

使用`storage.Delete`删除文件。删除不存在的路径成功且没有错误：

```go
err := storage.Delete(r, "avatars/1.png")
```

一次删除多个文件时，请将路径传给 `storage.DeleteMany`。S3 和 Laravel Cloud 磁盘每次请求最多删除 1,000 个文件。

```go
err := storage.DeleteMany(r, []string{"reports/january.csv", "reports/february.csv"})
```

部分文件删除失败时，Laravel 会继续删除其余文件，并返回 `*storage.DeleteError`，列出未删除的路径和原因。

```go
err := storage.DeleteMany(r, paths)
if failed, ok := errors.AsType[*storage.DeleteError](err); ok {
	for _, failure := range failed.Failures {
		slog.WarnContext(r, "file not deleted", "path", failure.Path, "error", failure.Err)
	}
}
```

<a name="directories"></a>
## 目录

使用`Files`列出目录中的文件，使用`AllFiles`包含嵌套子目录中的文件。同样，`Directories`和`AllDirectories`列出子目录和嵌套子目录。每个都会返回一个包含您范围内的路径和错误的迭代器：

```go
for path, err := range storage.Files(r, "reports") {
	if err != nil {
		return web.Fail(err)
	}

	// Use the path...
}
```

使用`MakeDirectory`创建一个目录以及任何缺少的父目录，使用`DirectoryExists`检查目录是否存在。使用`DeleteDirectory`删除目录及其所有内容：

```go
err := storage.MakeDirectory(r, "reports/2026")

exists, err := storage.DirectoryExists(r, "reports/2026")

err = storage.DeleteDirectory(r, "reports/2025")
```

<a name="testing"></a>
## 测试

当您构建测试客户端时，将`laraveltest.FakeDisk`个磁盘传递给模拟的磁盘，Laravel 将在测试期间用一个隔离的空临时目录替换每个磁盘，包括`s3`。 `laraveltest.FakeDisk()`没有名字的测试替身默认盘。然后`client.Disk`返回磁盘及其文件的断言：

```go
package feature_test

import (
	"fmt"
	"os"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanUploadAnAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	avatar, err := os.ReadFile("testdata/avatar.png")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Upload("/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "avatar.png",
		Content: avatar,
	})

	client.Disk("public").AssertExists(fmt.Sprintf("avatars/%d.png", user.ID))
}
```

模拟的磁盘还提供`AssertMissing`和`AssertContents`来检查文件是否不存在或内容是否准确。模拟的磁盘保留其挂载，因此其 URL 仍然有效，并且模拟的 S3 磁盘在`/<name>`处提供其文件。每个测试的测试替身都是一个自己的目录，因此同时运行的测试永远不会共享文件。要了解有关在测试中发送文件的更多信息，请查看测试指南的[上传文件](testing.md#uploading-files)部分。
