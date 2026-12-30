# 文件存储

- [简介](#introduction)
- [配置](#configuration)
    - [当地驱动](#the-local-driver)
    - [公共磁盘](#the-public-disk)
    - [驱动程序先决条件](#driver-prerequisites)
    - [作用域、只读和通读文件系统](#scoped-and-read-only-filesystems)
    - [Amazon S3 兼容文件系统](#amazon-s3-compatible-filesystems)
- [获取磁盘实例](#obtaining-disk-instances)
    - [按需磁盘](#on-demand-disks)
- [检索文件](#retrieving-files)
    - [下载文件](#downloading-files)
    - [文件网址](#file-urls)
    - [临时网址](#temporary-urls)
    - [文件元数据](#file-metadata)
- [存储文件](#storing-files)
    - [前置和附加到文件](#prepending-appending-to-files)
    - [复制和移动文件](#copying-moving-files)
    - [自动串流](#automatic-streaming)
    - [文件上传](#file-uploads)
    - [文件可见性](#file-visibility)
    - [图像处理](#image-manipulation)
- [删除文件](#deleting-files)
- [目录](#directories)
- [测试](#testing)
- [自定义文件系统](#custom-filesystems)

<a name="introduction"></a>
## 简介

Laravel 得益于 Frank de Jonge 精彩的[Flysystem](https://github.com/thephpleague/flysystem) PHP 包，提供了强大的文件系统抽象。 Laravel Flysystem集成提供了用于使用本地文件系统、SFTP 和 Amazon S3 的简单驱动程序。更好的是，在本地开发计算机和生产服务器之间切换这些存储选项非常简单，因为每个系统的 API 保持相同。

<a name="configuration"></a>
## 配置

Laravel的文件系统配置文件位于`config/filesystems.php`。在此文件中，您可以配置所有文件系统“磁盘”。每个磁盘代表一个特定的存储驱动器和存储位置。配置文件中包含每个受支持的驱动程序的示例配置，因此您可以修改配置以反映您的存储首选项和凭据。

`local`驱动程序与运行Laravel应用程序的服务器上本地存储的文件进行交互，而`sftp`存储驱动程序用于基于 SSH 密钥的 FTP。 `s3`驱动程序用于写入亚马逊的S3云存储服务。

> [!NOTE]
> 您可以根据需要配置任意数量的磁盘，甚至可以有多个使用相同驱动程序的磁盘。

<a name="the-local-driver"></a>
### 当地驱动

当使用`local`驱动时，所有文件操作都是相对于`filesystems`配置文件中定义的`root`目录。默认情况下，该值设置为`storage/app/private`目录。因此，下面的方法将写入`storage/app/private/example.txt`：

```php
use Illuminate\Support\Facades\Storage;

Storage::disk('local')->put('example.txt', 'Contents');
```

<a name="the-public-disk"></a>
### 公共磁盘

应用程序的`filesystems`配置文件中包含的`public`磁盘用于存储可供公开访问的文件。默认情况下，`public`盘使用`local`驱动程序，并将其文件存储在`storage/app/public`中。

如果您的`public`磁盘使用`local`驱动程序，并且您希望从网络上访问这些文件，您应该创建一个从源目录`storage/app/public`到目标目录`public/storage`的符号链接：

要创建符号链接，可以使用`storage:link` Artisan命令：

```shell
php artisan storage:link
```

一旦文件被存储并创建了符号链接，您可以使用`asset`助手创建文件的 URL：

```php
echo asset('storage/file.txt');
```

您可以在`filesystems`配置文件中配置其他符号链接。当您运行`storage:link`命令时，将创建每个配置的链接：

```php
'links' => [
    public_path('storage') => storage_path('app/public'),
    public_path('images') => storage_path('app/images'),
],
```

`storage:unlink`命令可以用来破坏你配置的符号链接：

```shell
php artisan storage:unlink
```

<a name="driver-prerequisites"></a>
### 驱动程序先决条件

<a name="s3-driver-configuration"></a>
#### S3驱动配置

在使用S3驱动之前，您需要通过Composer包管理器安装FlysystemS3包：

```shell
composer require league/flysystem-aws-s3-v3 "^3.0" --with-all-dependencies
```

S3磁盘配置阵列位于您的`config/filesystems.php`配置文件中。通常，您应该使用`config/filesystems.php`配置文件引用的以下环境变量来配置 S3 信息和凭据：

```ini
AWS_ACCESS_KEY_ID=<your-key-id>
AWS_SECRET_ACCESS_KEY=<your-secret-access-key>
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=<your-bucket-name>
AWS_USE_PATH_STYLE_ENDPOINT=false
```

为方便起见，这些环境变量与 AWS CLI 使用的命名约定相匹配。

<a name="ftp-driver-configuration"></a>
#### FTP 驱动程序配置

在使用FTP驱动之前，您需要通过Composer包管理器安装FlysystemFTP包：

```shell
composer require league/flysystem-ftp "^3.0"
```

Laravel的Flysystem集成与FTP配合得很好；但是，框架的默认`config/filesystems.php`配置文件中不包含示例配置。如果需要配置FTP文件系统，可以使用下面的配置示例：

```php
'ftp' => [
    'driver' => 'ftp',
    'host' => env('FTP_HOST'),
    'username' => env('FTP_USERNAME'),
    'password' => env('FTP_PASSWORD'),

    // Optional FTP Settings...
    // 'port' => env('FTP_PORT', 21),
    // 'root' => env('FTP_ROOT'),
    // 'passive' => true,
    // 'ssl' => true,
    // 'timeout' => 30,
],
```

<a name="sftp-driver-configuration"></a>
#### SFTP 驱动程序配置

在使用SFTP驱动之前，您需要通过Composer包管理器安装FlysystemSFTP包：

```shell
composer require league/flysystem-sftp-v3 "^3.0"
```

Laravel的Flysystem集成与SFTP配合良好；但是，框架的默认`config/filesystems.php`配置文件中不包含示例配置。如果您需要配置SFTP文件系统，可以使用下面的配置示例：

```php
'sftp' => [
    'driver' => 'sftp',
    'host' => env('SFTP_HOST'),

    // Settings for basic authentication...
    'username' => env('SFTP_USERNAME'),
    'password' => env('SFTP_PASSWORD'),

    // Settings for SSH key-based authentication with encryption password...
    'privateKey' => env('SFTP_PRIVATE_KEY'),
    'passphrase' => env('SFTP_PASSPHRASE'),

    // Settings for file / directory permissions...
    'visibility' => 'private', // `private` = 0600, `public` = 0644
    'directory_visibility' => 'private', // `private` = 0700, `public` = 0755

    // Optional SFTP Settings...
    // 'hostFingerprint' => env('SFTP_HOST_FINGERPRINT'),
    // 'maxTries' => 4,
    // 'passphrase' => env('SFTP_PASSPHRASE'),
    // 'port' => (int) env('SFTP_PORT', 22),
    // 'root' => env('SFTP_ROOT', ''),
    // 'timeout' => 30,
    // 'useAgent' => true,
],
```

<a name="scoped-and-read-only-filesystems"></a>
### 作用域、只读和通读文件系统

作用域磁盘允许您定义一个文件系统，其中所有路径都会自动添加给定路径前缀。在创建作用域文件系统磁盘之前，您需要通过Composer包管理器安装额外的Flysystem包：

```shell
composer require league/flysystem-path-prefixing "^3.0"
```

您可以通过定义使用`scoped`驱动程序的磁盘来创建任何现有文件系统磁盘的路径范围实例。例如，您可以创建一个磁盘，将现有的`s3`磁盘范围限定为特定路径前缀，然后使用您的范围磁盘的每个文件操作都将使用指定的前缀：

```php
's3-videos' => [
    'driver' => 'scoped',
    'disk' => 's3',
    'prefix' => 'path/to/videos',
],
```

“只读”磁盘允许您创建不允许写入操作的文件系统磁盘。在使用`read-only`配置选项之前，您需要通过Composer包管理器安装额外的Flysystem包：

```shell
composer require league/flysystem-read-only "^3.0"
```

接下来，您可以在一个或多个磁盘的配置阵列中包含`read-only`配置选项：

```php
's3-videos' => [
    'driver' => 's3',
    // ...
    'read-only' => true,
],
```

通读磁盘允许您在磁盘之间迁移文件而无需停机。读取文件时，Laravel先检查主盘。如果文件只存在于后备磁盘上，Laravel从后备磁盘读取文件并将其复制到主磁盘以供将来请求：

```php
'assets' => [
    'driver' => 'read-through',
    'primary' => 's3',
    'fallback' => 'legacy-s3',
],
```

写入和目录列表以主磁盘为目标。文件存在和元数据检查使用任一磁盘，而不将文件复制到主磁盘。如果将回退文件复制到主磁盘失败，默认情况下读取仍会成功。要抛出异常，请将`throw_on_promotion_failure`配置选项设置为`true`。

<a name="amazon-s3-compatible-filesystems"></a>
### Amazon S3 兼容文件系统

默认情况下，应用程序的`filesystems`配置文件包含`s3`磁盘的磁盘配置。除了使用该磁盘与[亚马逊S3](https://aws.amazon.com/s3/)交互之外，您还可以使用它与任何兼容S3的文件存储服务交互，例如[RustFS](https://github.com/rustfs/rustfs)、[数字海洋空间](https://www.digitalocean.com/products/spaces/)、[Vultr对象存储](https://www.vultr.com/products/object-storage/)、[Cloudflare R2](https://www.cloudflare.com/developer-platform/products/r2/)或[海茨纳云存储](https://www.hetzner.com/storage/object-storage/)。

通常，在更新磁盘的凭据以匹配您计划使用的服务的凭据后，您只需更新`endpoint`配置选项的值即可。该选项的值通常通过`AWS_ENDPOINT`环境变量定义：

```php
'endpoint' => env('AWS_ENDPOINT', 'https://rustfs:9000'),
```

<a name="obtaining-disk-instances"></a>
## 获取磁盘实例

`Storage`门面可用于与您配置的任何磁盘进行交互。例如，您可以使用门面上的`put`方法将头像存储在默认磁盘上。如果在`Storage`门面上调用方法而没有先调用`disk`方法，该方法将自动传递到默认磁盘：

```php
use Illuminate\Support\Facades\Storage;

Storage::put('avatars/1', $content);
```

如果您的应用程序与多个磁盘交互，您可以使用`Storage`门面上的`disk`方法来处理特定磁盘上的文件：

```php
Storage::disk('s3')->put('avatars/1', $content);
```

<a name="on-demand-disks"></a>
### 按需磁盘

有时您可能希望在运行时使用给定的配置创建磁盘，但该配置实际上并不存在于应用程序的`filesystems`配置文件中。为此，您可以将配置数组传递给`Storage`门面的`build`方法：

```php
use Illuminate\Support\Facades\Storage;

$disk = Storage::build([
    'driver' => 'local',
    'root' => '/path/to/root',
]);

$disk->put('image.jpg', $content);
```

<a name="retrieving-files"></a>
## 检索文件

`get`方法可用于检索文件的内容。该方法将返回文件的原始字符串内容。请记住，所有文件路径都应相对于磁盘的“根”位置指定：

```php
$contents = Storage::get('file.jpg');
```

如果您要检索的文件包含JSON，您可以使用`json`方法来检索文件并解码其内容：

```php
$orders = Storage::json('orders.json');
```

`exists`方法可以用来判断磁盘上是否存在文件：

```php
if (Storage::disk('s3')->exists('file.jpg')) {
    // ...
}
```

`missing`方法可以用来判断磁盘上是否有文件丢失：

```php
if (Storage::disk('s3')->missing('file.jpg')) {
    // ...
}
```

<a name="downloading-files"></a>
### 下载文件

`download`方法可用于生成强制用户浏览器在给定路径下载文件的响应。 `download`方法接受文件名作为该方法的第二个参数，该参数将确定下载文件的用户看到的文件名。最后，您可以将 HTTP 标头数组作为第三个参数传递给该方法：

```php
return Storage::download('file.jpg');

return Storage::download('file.jpg', $name, $headers);
```

<a name="file-urls"></a>
### 文件网址

您可以使用`url`方法来获取给定文件的URL。如果您使用`local`驱动程序，通常只会将`/storage`添加到给定路径并返回文件的相对 URL。如果您使用`s3`驱动程序，将返回完全限定的远程 URL：

```php
use Illuminate\Support\Facades\Storage;

$url = Storage::url('file.jpg');
```

使用`local`驱动程序时，所有应公开访问的文件都应放置在`storage/app/public`目录中。此外，您应该将`public/storage`中的[创建符号链接](#the-public-disk)指向`storage/app/public`目录。

> [!WARNING]
> 当使用`local`驱动时，`url`的返回值不是URL编码的。因此，我们建议始终使用可创建有效 URL 的名称来存储文件。

<a name="url-host-customization"></a>
#### URL主机定制

如果您想修改使用`Storage`门面生成的URL的主机，您可以在磁盘的配置数组中添加或更改`url`选项：

```php
'public' => [
    'driver' => 'local',
    'root' => storage_path('app/public'),
    'url' => env('APP_URL').'/storage',
    'visibility' => 'public',
    'throw' => false,
],
```

<a name="temporary-urls"></a>
### 临时网址

使用`temporaryUrl`方法，您可以为使用`local`和`s3`驱动程序存储的文件创建临时URL。此方法接受一个路径和一个指定 URL 何时过期的`DateTime`实例：

```php
use Illuminate\Support\Facades\Storage;

$url = Storage::temporaryUrl(
    'file.jpg', now()->plus(minutes: 5)
);
```

<a name="enabling-local-temporary-urls"></a>
#### 启用本地临时 URL

如果您在`local`驱动程序引入对临时 URL 的支持之前开始开发应用程序，则可能需要启用本地临时 URL。为此，请将`serve`选项添加到`config/filesystems.php`配置文件中的`local`磁盘的配置阵列中：

```php
'local' => [
    'driver' => 'local',
    'root' => storage_path('app/private'),
    'serve' => true, // [tl! add]
    'throw' => false,
],
```

<a name="s3-request-parameters"></a>
#### S3请求参数

如果需要指定额外的[S3请求参数](https://docs.aws.amazon.com/AmazonS3/latest/API/RESTObjectGET.html#RESTObjectGET-requests)，可以将请求参数数组作为第三个参数传递给`temporaryUrl`方法：

```php
$url = Storage::temporaryUrl(
    'file.jpg',
    now()->plus(minutes: 5),
    [
        'ResponseContentType' => 'application/octet-stream',
        'ResponseContentDisposition' => 'attachment; filename=file2.jpg',
    ]
);
```

<a name="customizing-temporary-urls"></a>
#### 自定义临时 URL

如果您需要自定义如何为特定存储磁盘创建临时URL，可以使用`buildTemporaryUrlsUsing`方法。例如，如果您有一个控制器允许您下载通过通常不支持临时 URL 的磁盘存储的文件，这可能会很有用。通常，该方法应该从服务提供者的`boot`方法中调用：

```php
<?php

namespace App\Providers;

use DateTime;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Storage::disk('local')->buildTemporaryUrlsUsing(
            function (string $path, DateTime $expiration, array $options) {
                return URL::temporarySignedRoute(
                    'files.download',
                    $expiration,
                    array_merge($options, ['path' => $path])
                );
            }
        );
    }
}
```

<a name="temporary-upload-urls"></a>
#### 临时上传网址

> [!WARNING]
> 仅`s3`和`local`驱动程序支持生成临时上传 URL 的功能。

如果您需要生成一个可用于直接从客户端应用程序上传文件的临时 URL，您可以使用`temporaryUploadUrl`方法。此方法接受一个路径和一个指定 URL 何时到期的`DateTime`实例。 `temporaryUploadUrl`方法返回一个关联数组，该数组可以被解构为上传 URL 和上传请求中应包含的标头：

```php
use Illuminate\Support\Facades\Storage;

['url' => $url, 'headers' => $headers] = Storage::temporaryUploadUrl(
    'file.jpg', now()->plus(minutes: 5)
);
```

此方法主要适用于需要客户端应用程序将文件直接上传到云存储系统（例如 Amazon S3）的无服务器环境。

<a name="file-metadata"></a>
### 文件元数据

除了读写文件之外，Laravel还可以提供文件本身的信息。例如，`size`方法可用于获取文件的大小（以字节为单位）：

```php
use Illuminate\Support\Facades\Storage;

$size = Storage::size('file.jpg');
```

`lastModified`方法返回最后一次修改文件的UNIX时间戳：

```php
$time = Storage::lastModified('file.jpg');
```

给定文件的MIME类型可以通过`mimeType`方法获取：

```php
$mime = Storage::mimeType('file.jpg');
```

<a name="file-paths"></a>
#### 文件路径

您可以使用`path`方法来获取给定文件的路径。如果您使用`local`驱动程序，这将返回文件的绝对路径。如果您使用`s3`驱动程序，此方法将返回S3存储桶中文件的相对路径：

```php
use Illuminate\Support\Facades\Storage;

$path = Storage::path('file.jpg');
```

<a name="storing-files"></a>
## 存储文件

`put`方法可用于在磁盘上存储文件内容。您还可以将PHP `resource`传递给`put`方法，该方法将使用Flysystem的底层流支持。请记住，所有文件路径都应相对于为磁盘配置的“根”位置指定：

```php
use Illuminate\Support\Facades\Storage;

Storage::put('file.jpg', $contents);

Storage::put('file.jpg', $resource);
```

<a name="failed-writes"></a>
#### 写入失败

如果`put`方法（或其他“写”操作）无法将文件写入磁盘，则返回`false`：

```php
if (! Storage::put('file.jpg', $contents)) {
    // The file could not be written to disk...
}
```

如果您愿意，您可以在文件系统磁盘的配置数组中定义`throw`选项。当该选项定义为`true`时，“写”方法如`put`将在写操作失败时抛出`League\Flysystem\UnableToWriteFile`的实例：

```php
'public' => [
    'driver' => 'local',
    // ...
    'throw' => true,
],
```

或者，您可以在文件系统磁盘的配置数组中定义`report`选项。当此选项定义为`true`时，Laravel将在“写”操作失败时使用应用程序的异常处理函数记录底层异常，而不会抛出异常或中断写操作的返回值：

```php
'public' => [
    'driver' => 'local',
    // ...
    'report' => true,
],
```

如果`throw`和`report`选项均未定义，则磁盘将在失败时静默返回`false`，并且不会引发或记录底层异常。

<a name="prepending-appending-to-files"></a>
### 前置和附加到文件

`prepend`和`append`方法允许您写入文件的开头或结尾：

```php
Storage::prepend('file.log', 'Prepended Text');

Storage::append('file.log', 'Appended Text');
```

<a name="copying-moving-files"></a>
### 复制和移动文件

`copy`方法可用于将现有文件复制到磁盘上的新位置，而`move`方法可用于重命名或将现有文件移动到新位置：

```php
Storage::copy('old/file.jpg', 'new/file.jpg');

Storage::move('old/file.jpg', 'new/file.jpg');
```

您可以使用`copyToDisk`和`moveToDisk`方法将文件复制或移动到另一个磁盘。除非您提供第三个参数，否则源文件的路径将在目标磁盘上使用：

```php
Storage::disk('local')->copyToDisk('s3', 'reports/report.csv');

Storage::disk('local')->moveToDisk(
    's3', 'reports/report.csv', 'archive/report.csv'
);
```

如果您需要为目标磁盘上的文件指定[能见度](#file-visibility)或驱动程序特定的选项，例如S3的`CacheControl`头，您可以将它们作为第四个参数传递。您可以提供一个字符串来仅指定可见性，或提供一个选项数组：

```php
Storage::disk('local')->moveToDisk('s3', 'tmp/avatar.jpg', 'avatars/1.jpg', 'public');

Storage::disk('local')->copyToDisk('s3', 'tmp/report.pdf', 'reports/report.pdf', [
    'visibility' => 'private',
    'CacheControl' => 'max-age=31536000',
]);
```

<a name="automatic-streaming"></a>
### 自动串流

将文件流式传输到存储可显着减少内存使用量。如果您希望Laravel自动管理将给定文件流式传输到您的存储位置，您可以使用`putFile`或`putFileAs`方法。此方法接受`Illuminate\Http\File`或`Illuminate\Http\UploadedFile`实例，并将自动将文件流式传输到您想要的位置：

```php
use Illuminate\Http\File;
use Illuminate\Support\Facades\Storage;

// Automatically generate a unique ID for filename...
$path = Storage::putFile('photos', new File('/path/to/photo'));

// Manually specify a filename...
$path = Storage::putFileAs('photos', new File('/path/to/photo'), 'photo.jpg');
```

关于`putFile`方法有一些重要的事情需要注意。请注意，我们只指定了目录名而不是文件名。默认情况下，`putFile`方法会生成一个唯一的ID作为文件名。文件的扩展名将通过检查文件的 MIME 类型来确定。文件的路径将由`putFile`方法返回，以便您可以将路径（包括生成的文件名）存储在数据库中。

`putFile`和`putFileAs`方法还接受一个参数来指定存储文件的“可见性”。如果您将文件存储在 Amazon S3 等云磁盘上，并且希望通过生成的 URL 公开访问该文件，则此功能特别有用：

```php
Storage::putFile('photos', new File('/path/to/photo'), 'public');
```

<a name="file-uploads"></a>
### 文件上传

在 Web 应用程序中，存储文件最常见的用例之一是存储用户上传的文件，例如照片和文档。 Laravel使得使用`store`方法在上传的文件实例上存储上传的文件变得非常容易。使用您希望存储上传文件的路径调用`store`方法：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;

class UserAvatarController extends Controller
{
    /**
     * Update the avatar for the user.
     */
    public function update(Request $request): string
    {
        $path = $request->file('avatar')->store('avatars');

        return $path;
    }
}
```

关于此示例，有一些重要事项需要注意。请注意，我们只指定了目录名，而不是文件名。默认情况下，`store`方法会生成一个唯一的ID作为文件名。文件的扩展名将通过检查文件的 MIME 类型来确定。文件的路径将由`store`方法返回，以便您可以将路径（包括生成的文件名）存储在数据库中。

您也可以调用`Storage`门面的`putFile`方法来执行与上例相同的文件存储操作：

```php
$path = Storage::putFile('avatars', $request->file('avatar'));
```

<a name="specifying-a-file-name"></a>
#### 指定文件名

如果您不希望自动为您存储的文件分配文件名，您可以使用`storeAs`方法，该方法接收路径、文件名和（可选）磁盘作为参数：

```php
$path = $request->file('avatar')->storeAs(
    'avatars', $request->user()->id
);
```

您还可以在`Storage`门面上使用`putFileAs`方法，该方法将执行与上例相同的文件存储操作：

```php
$path = Storage::putFileAs(
    'avatars', $request->file('avatar'), $request->user()->id
);
```

> [!WARNING]
> 切勿从用户提供的输入中派生出文件名参数`storeAs`或`putFileAs`。攻击者可以提供诸如`shell.php`之类的名称，从而导致存储的文件在可通过网络访问的情况下以PHP的形式执行。使用`hashName()`或系统生成的标识符作为存储的文件名，如果需要显示则单独保留原始名称。

> [!WARNING]
> 无法打印和无效的 unicode 字符将自动从文件路径中删除。因此，您可能希望在将文件路径传递到Laravel的文件存储方法之前清理它们。文件路径使用`League\Flysystem\WhitespacePathNormalizer::normalizePath`方法进行规范化。

<a name="specifying-a-disk"></a>
#### 指定磁盘

默认情况下，此上传文件的`store`方法将使用您的默认磁盘。如果您想指定另一个磁盘，请将磁盘名称作为第二个参数传递给`store`方法：

```php
$path = $request->file('avatar')->store(
    'avatars/'.$request->user()->id, 's3'
);
```

如果您使用`storeAs`方法，您可以将磁盘名称作为第三个参数传递给该方法：

```php
$path = $request->file('avatar')->storeAs(
    'avatars',
    $request->user()->id,
    's3'
);
```

<a name="other-uploaded-file-information"></a>
#### 其他上传的文件信息

如果您想获取上传文件的原文件名和扩展名，可以使用`getClientOriginalName`和`getClientOriginalExtension`方法：

```php
$file = $request->file('avatar');

$name = $file->getClientOriginalName();
$extension = $file->getClientOriginalExtension();
```

但请记住，`getClientOriginalName`和`getClientOriginalExtension`方法被认为是不安全的，因为文件名和扩展名可能会被恶意用户篡改。因此，您通常应该更喜欢`hashName`和`extension`方法来获取给定文件上传的名称和扩展名：

```php
$file = $request->file('avatar');

$name = $file->hashName(); // Generate a unique, random name...
$extension = $file->extension(); // Determine the file's extension based on the file's MIME type...
```

<a name="file-visibility"></a>
### 文件可见性

在Laravel的Flysystem整合中，“可见性”是跨多个平台的文件权限的抽象。文件可以声明为`public`或`private`。当文件被声明为`public`时，您就表明该文件通常应该可供其他人访问。例如，当使用S3驱动程序时，您可以检索`public`个文件的URL。

可以通过`put`方法设置写入文件时的可见性：

```php
use Illuminate\Support\Facades\Storage;

Storage::put('file.jpg', $contents, 'public');
```

如果文件已经存储，可以通过`getVisibility`和`setVisibility`方法检索和设置其可见性：

```php
$visibility = Storage::getVisibility('file.jpg');

Storage::setVisibility('file.jpg', 'public');
```

与上传文件交互时，可以使用`storePublicly`和`storePubliclyAs`方法来存储具有`public`可见性的上传文件：

```php
$path = $request->file('avatar')->storePublicly('avatars', 's3');

$path = $request->file('avatar')->storePubliclyAs(
    'avatars',
    $request->user()->id,
    's3'
);
```

<a name="image-manipulation"></a>
### 图像处理

如果您需要在存储之前对上传的图片进行调整大小、裁剪或转换，可以使用Laravel的[图像处理功能](/docs/{{version}}/images)：

```php
$path = $request->image('avatar')
    ->cover(400, 400)
    ->toWebp()
    ->storePublicly('avatars', 'public');
```

您还可以从已存储在文件系统磁盘之一上的文件创建图像实例：

```php
$image = Storage::disk('public')->image('avatars/photo.jpg');
```

<a name="local-files-and-visibility"></a>
#### 本地文件和可见性

当使用`local`驱动时，`public` [能见度](#file-visibility)转化为`0755`目录权限和`0644`文件权限。您可以修改应用程序的`filesystems`配置文件中的权限映射：

```php
'local' => [
    'driver' => 'local',
    'root' => storage_path('app'),
    'permissions' => [
        'file' => [
            'public' => 0644,
            'private' => 0600,
        ],
        'dir' => [
            'public' => 0755,
            'private' => 0700,
        ],
    ],
    'throw' => false,
],
```

<a name="deleting-files"></a>
## 删除文件

`delete`方法接受单个文件名或要删除的文件数组：

```php
use Illuminate\Support\Facades\Storage;

Storage::delete('file.jpg');

Storage::delete(['file.jpg', 'file2.jpg']);
```

如有必要，您可以指定应从中删除文件的磁盘：

```php
use Illuminate\Support\Facades\Storage;

Storage::disk('s3')->delete('path/file.jpg');
```

<a name="directories"></a>
## 目录

<a name="get-all-files-within-a-directory"></a>
#### 获取目录中的所有文件

`files`方法返回给定目录中所有文件的数组。如果您想检索给定目录（包括子目录）内的所有文件列表，可以使用`allFiles`方法：

```php
use Illuminate\Support\Facades\Storage;

$files = Storage::files($directory);

$files = Storage::allFiles($directory);
```

<a name="get-all-directories-within-a-directory"></a>
#### 获取目录中的所有目录

`directories`方法返回给定目录内所有目录的数组。如果你想检索给定目录下的所有目录（包括子目录）的列表，可以使用`allDirectories`方法：

```php
$directories = Storage::directories($directory);

$directories = Storage::allDirectories($directory);
```

<a name="create-a-directory"></a>
#### 创建目录

`makeDirectory`方法将创建给定的目录，包括任何需要的子目录：

```php
Storage::makeDirectory($directory);
```

<a name="delete-a-directory"></a>
#### 删除目录

最后，`deleteDirectory`方法可以用来删除一个目录及其所有文件：

```php
Storage::deleteDirectory($directory);
```

<a name="testing"></a>
## 测试

`Storage`门面的`fake`方法可以让你轻松生成一个假磁盘，结合`Illuminate\Http\UploadedFile`类的文件生成实用程序，大大简化了文件上传的测试。例如：

```php tab=Pest
<?php

use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;

test('albums can be uploaded', function () {
    Storage::fake('photos');

    $response = $this->json('POST', '/photos', [
        UploadedFile::fake()->image('photo1.jpg'),
        UploadedFile::fake()->image('photo2.jpg')
    ]);

    // Assert one or more files were stored...
    Storage::disk('photos')->assertExists('photo1.jpg');
    Storage::disk('photos')->assertExists(['photo1.jpg', 'photo2.jpg']);

    // Assert one or more files were not stored...
    Storage::disk('photos')->assertMissing('missing.jpg');
    Storage::disk('photos')->assertMissing(['missing.jpg', 'non-existing.jpg']);

    // Assert that the number of files in a given directory matches the expected count...
    Storage::disk('photos')->assertCount('/wallpapers', 2);

    // Assert that a given directory is empty...
    Storage::disk('photos')->assertDirectoryEmpty('/wallpapers');

    // Assert that the disk contains no files...
    Storage::disk('photos')->assertEmpty();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_albums_can_be_uploaded(): void
    {
        Storage::fake('photos');

        $response = $this->json('POST', '/photos', [
            UploadedFile::fake()->image('photo1.jpg'),
            UploadedFile::fake()->image('photo2.jpg')
        ]);

        // Assert one or more files were stored...
        Storage::disk('photos')->assertExists('photo1.jpg');
        Storage::disk('photos')->assertExists(['photo1.jpg', 'photo2.jpg']);

        // Assert one or more files were not stored...
        Storage::disk('photos')->assertMissing('missing.jpg');
        Storage::disk('photos')->assertMissing(['missing.jpg', 'non-existing.jpg']);

        // Assert that the number of files in a given directory matches the expected count...
        Storage::disk('photos')->assertCount('/wallpapers', 2);

        // Assert that a given directory is empty...
        Storage::disk('photos')->assertDirectoryEmpty('/wallpapers');

        // Assert that the disk contains no files...
        Storage::disk('photos')->assertEmpty();
    }
}
```

默认情况下，`fake`方法会删除其临时目录下的所有文件。如果您想保留这些文件，您可以使用“persistentFake”方法。有关测试文件上传的更多信息，您可以参考[HTTP测试文档有关文件上传的信息](/docs/{{version}}/http-tests#testing-file-uploads)。

> [!WARNING]
> `image`方法需要[GD延伸](https://www.php.net/manual/en/book.image.php)。

<a name="custom-filesystems"></a>
## 自定义文件系统

Laravel的Flysystem集成提供了对多个开箱即用的“驱动程序”的支持；然而，Flysystem并不限于这些，并且具有适用于许多其他存储系统的适配器。如果您想在Laravel应用程序中使用这些附加适配器之一，您可以创建自定义驱动程序。

为了定义自定义文件系统，您将需要一个Flysystem适配器。让我们将社区维护的 Dropbox 适配器添加到我们的项目中：

```shell
composer require spatie/flysystem-dropbox
```

接下来，您可以在您的应用程序之一的[服务提供商](/docs/{{version}}/providers)的`boot`方法中注册驱动程序。为此，您应该使用`Storage`门面的`extend`方法：

```php
<?php

namespace App\Providers;

use Illuminate\Contracts\Foundation\Application;
use Illuminate\Filesystem\FilesystemAdapter;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\ServiceProvider;
use League\Flysystem\Filesystem;
use Spatie\Dropbox\Client as DropboxClient;
use Spatie\FlysystemDropbox\DropboxAdapter;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        // ...
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Storage::extend('dropbox', function (Application $app, array $config) {
            $adapter = new DropboxAdapter(new DropboxClient(
                $config['authorization_token']
            ));

            return new FilesystemAdapter(
                new Filesystem($adapter, $config),
                $adapter,
                $config
            );
        });
    }
}
```

`extend`方法的第一个参数是驱动程序的名称，第二个参数是接收`$app`和`$config`变量的闭包。闭包必须返回`Illuminate\Filesystem\FilesystemAdapter`的实例。 `$config`变量包含`config/filesystems.php`中为指定磁盘定义的值。

一旦您创建并注册了扩展的服务提供者，您就可以在`config/filesystems.php`配置文件中使用`dropbox`驱动程序。
