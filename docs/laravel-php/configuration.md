# 配置

- [简介](#introduction)
- [环境配置](#environment-configuration)
    - [环境变量类型](#environment-variable-types)
    - [检索环境配置](#retrieving-environment-configuration)
    - [确定当前环境](#determining-the-current-environment)
    - [加密环境文件](#encrypting-environment-files)
- [访问配置值](#accessing-configuration-values)
- [配置缓存](#configuration-caching)
- [配置发布](#configuration-publishing)
- [调试模式](#debug-mode)
- [维护模式](#maintenance-mode)

<a name="introduction"></a>
## 简介

Laravel框架的所有配置文件都存放在`config`目录下。每个选项都有记录，因此请随意查看文件并熟悉可用的选项。

这些配置文件允许您配置数据库连接信息、邮件服务器信息以及各种其他核心配置值（例如应用程序 URL 和加密密钥）。

<a name="the-about-command"></a>
#### `about`命令

Laravel可以通过`about` Artisan命令显示您的应用程序配置、驱动程序和环境的概述。

```shell
php artisan about
```

如果您只对应用程序概述输出的特定部分感兴趣，您可以使用`--only`选项过滤该部分：

```shell
php artisan about --only=environment
```

或者，要详细探索特定配置文件的值，您可以使用`config:show` Artisan命令：

```shell
php artisan config:show database
```

<a name="environment-configuration"></a>
## 环境配置

根据应用程序运行的环境设置不同的配置值通常很有帮助。例如，您可能希望在本地使用与生产服务器上不同的缓存驱动程序。

为了使这变得轻而易举，Laravel利用了[点环境](https://github.com/vlucas/phpdotenv) PHP库。在全新的Laravel安装中，应用程序的根目录将包含一个`.env.example`文件，该文件定义了许多常见的环境变量。在Laravel安装过程中，该文件会自动复制到`.env`。

Laravel的默认`.env`文件包含一些常见的配置值，这些值可能会根据您的应用程序是在本地运行还是在生产网络服务器上运行而有所不同。然后使用Laravel的`env`功能由`config`目录中的配置文件读取这些值。

如果您正在与团队一起开发，您可能希望继续在您的应用程序中包含和更新`.env.example`文件。通过将占位符值放入示例配置文件中，团队中的其他开发人员可以清楚地看到运行应用程序所需的环境变量。

> [!NOTE]
> `.env`文件中的任何变量都可以被外部环境变量覆盖，例如服务器级或系统级环境变量。

<a name="environment-file-security"></a>
#### 环境文件安全

您的`.env`文件不应提交给应用程序的源代码管理，因为使用您的应用程序的每个开发人员/服务器可能需要不同的环境配置。此外，如果入侵者获得对源代码控制存储库的访问权限，这将构成安全风险，因为任何敏感凭据都会被暴露。

然而，可以使用Laravel的内置[环境加密](#encrypting-environment-files)来加密您的环境文件。加密的环境文件可以安全地放置在源代码管理中。

<a name="additional-environment-files"></a>
#### 附加环境文件

在加载应用程序的环境变量之前，Laravel确定是否已从外部提供`APP_ENV`环境变量或是否已指定`--env`CLI 参数。如果是这样，Laravel将尝试加载`.env.[APP_ENV]`文件（如果存在）。如果不存在，则加载默认的`.env`文件。

<a name="environment-variable-types"></a>
### 环境变量类型

`.env`文件中的所有变量通常被解析为字符串，因此创建了一些保留值，以允许您从`env()`函数返回更广泛的类型：

<div class="overflow-auto">

| `.env` 价值 | `env()` 价值 |
| ------------ | ------------- |
| 真实         | （布尔）真   |
| （正确）       | （布尔）真   |
| 假的        | （布尔）假  |
| （假）      | （布尔）假  |
| 空的        | （字符串）''   |
| （空）      | （字符串）''   |
| 空         | (空) 空   |
| （空）       | (空) 空   |

</div>

如果需要定义一个环境变量，其值包含空格，可以通过将该值括在双引号中来实现：

```ini
APP_NAME="My Application"
```

<a name="retrieving-environment-configuration"></a>
### 检索环境配置

当您的应用程序收到请求时，`.env`文件中列出的所有变量都将被加载到`$_ENV` PHP超全局中。但是，您可以使用`env`函数从配置文件中的这些变量中检索值。事实上，如果你查看Laravel配置文件，你会发现很多选项已经使用了这个功能：

```php
'debug' => (bool) env('APP_DEBUG', false),
```

传递给`env`函数的第二个值是“默认值”。如果给定键不存在环境变量，则将返回该值。

<a name="determining-the-current-environment"></a>
### 确定当前环境

当前的应用程序环境是通过`.env`文件中的`APP_ENV`变量确定的。您可以通过`App` [门面](/docs/{{version}}/facades)上的`environment`方法访问该值：

```php
use Illuminate\Support\Facades\App;

$environment = App::environment();
```

您还可以将参数传递给`environment`方法来确定环境是否与给定值匹配。如果环境与任何给定值匹配，该方法将返回`true`：

```php
if (App::environment('local')) {
    // The environment is local
}

if (App::environment(['local', 'staging'])) {
    // The environment is either local OR staging...
}
```

> [!NOTE]
> 可以通过定义服务器级`APP_ENV`环境变量来覆盖当前应用程序环境检测。

<a name="encrypting-environment-files"></a>
### 加密环境文件

未加密的环境文件不应存储在源代码管理中。但是，Laravel允许您加密环境文件，以便它们可以与应用程序的其余部分一起安全地添加到源代码管理中。

<a name="encryption"></a>
#### 加密

要加密环境文件，可以使用`env:encrypt`命令：

```shell
php artisan env:encrypt
```

运行`env:encrypt`命令将会对`.env`文件进行加密，并将加密后的内容放入`.env.encrypted`文件中。解密密钥出现在命令的输出中，并且应存储在安全密码管理器中。如果您想提供自己的加密密钥，可以在调用命令时使用`--key`选项：

```shell
php artisan env:encrypt --key=3UVsEgGVK36XN82KKeyLFMhvosbZN1aF
```

> [!NOTE]
> 提供的密钥长度应与所使用的加密密码所需的密钥长度相匹配。默认情况下，Laravel将使用`AES-256-CBC`密码，需要 32 个字符的密钥。在调用命令时，通过传递`--cipher`选项，您可以自由使用Laravel的[加密器](/docs/{{version}}/encryption)支持的任何密码。

如果您的应用程序有多个环境文件，例如`.env`和`.env.staging`，您可以通过`--env`选项提供环境名称来指定要加密的环境文件：

```shell
php artisan env:encrypt --env=staging
```

<a name="readable-variable-names"></a>
#### 可读的变量名称

当加密你的环境文件时，你可以使用`--readable`选项来保留可见的变量名称，同时加密它们的值：

```shell
php artisan env:encrypt --readable
```

这将生成具有以下格式的加密文件：

```ini
APP_NAME=eyJpdiI6...
APP_ENV=eyJpdiI6...
APP_KEY=eyJpdiI6...
APP_DEBUG=eyJpdiI6...
APP_URL=eyJpdiI6...
```

使用可读格式可以让您查看存在哪些环境变量，而不会暴露敏感数据。它还使审查拉取请求变得更加容易，因为您可以看到添加、删除或重命名了哪些变量，而无需解密文件。

解密环境文件时，Laravel会自动检测使用的格式，因此`env:decrypt`命令不需要额外的选项。

> [!NOTE]
> 使用`--readable`选项时，原始环境文件中的注释和空行不包含在加密输出中。

<a name="updating-readable-environment-files"></a>
#### 更新可读环境文件

当更新可读的加密环境文件时，Laravel保留不变的值并删除源环境文件中不再存在的变量：

```shell
php artisan env:encrypt --readable --key=3UVsEgGVK36XN82KKeyLFMhvosbZN1aF
```

如果加密文件不存在，则会创建该文件。更新现有文件时，请提供用于创建该文件的相同加密密钥和密码。如果文件无法解密，该命令将失败而不覆盖它。

要再次加密所有值，请使用`--force`选项。这允许您更改加密密钥或替换无效的加密文件：

```shell
php artisan env:encrypt --readable --force --key=3UVsEgGVK36XN82KKeyLFMhvosbZN1aF
```

<a name="decryption"></a>
#### 解密

要解密环境文件，可以使用`env:decrypt`命令。该命令需要一个解密密钥，Laravel将从`LARAVEL_ENV_ENCRYPTION_KEY`环境变量中检索：

```shell
php artisan env:decrypt
```

或者，可以通过`--key`选项直接将密钥提供给命令：

```shell
php artisan env:decrypt --key=3UVsEgGVK36XN82KKeyLFMhvosbZN1aF
```

当调用`env:decrypt`命令时，Laravel将解密`.env.encrypted`文件的内容，并将解密后的内容放入`.env`文件中。

可以为`env:decrypt`命令提供`--cipher`选项，以便使用自定义加密密码：

```shell
php artisan env:decrypt --key=qUWuNRdfuImXcKxZ --cipher=AES-128-CBC
```

如果您的应用程序有多个环境文件，例如`.env`和`.env.staging`，您可以通过`--env`选项提供环境名称来指定要解密的环境文件：

```shell
php artisan env:decrypt --env=staging
```

为了覆盖现有的环境文件，您可以为`env:decrypt`命令提供`--force`选项：

```shell
php artisan env:decrypt --force
```

<a name="accessing-configuration-values"></a>
## 访问配置值

您可以从应用程序中的任何位置使用`Config`门面或全局`config`功能轻松访问您的配置值。可以使用“点”语法访问配置值，其中包括文件名和您希望访问的选项。还可以指定默认值，如果配置选项不存在，则返回默认值：

```php
use Illuminate\Support\Facades\Config;

$value = Config::get('app.timezone');

$value = config('app.timezone');

// Retrieve a default value if the configuration value does not exist...
$value = config('app.timezone', 'Asia/Seoul');
```

要在运行时设置配置值，您可以调用`Config`门面的`set`方法或将数组传递给`config`函数：

```php
Config::set('app.timezone', 'America/Chicago');

config(['app.timezone' => 'America/Chicago']);
```

为了协助静态分析，`Config`门面还提供类型化配置检索方法。如果检索到的配置值与预期类型不匹配，则会抛出异常：

```php
Config::string('config-key');
Config::integer('config-key');
Config::float('config-key');
Config::boolean('config-key');
Config::array('config-key');
Config::collection('config-key');
```

<a name="configuration-caching"></a>
## 配置缓存

为了提高您的应用程序的速度，您应该使用`config:cache` Artisan命令将所有配置文件缓存到一个文件中。这会将应用程序的所有配置选项合并到一个文件中，框架可以快速加载该文件。

您通常应该在生产部署过程中运行`php artisan config:cache`命令。该命令不应在本地开发期间运行，因为在应用程序开发过程中需要经常更改配置选项。

一旦配置被缓存，您的应用程序的`.env`文件将不会在请求或Artisan命令期间被框架加载；因此，`env`函数只会返回外部的系统级环境变量。

因此，您应该确保仅从应用程序的配置（`config`）文件中调用`env`函数。通过检查Laravel的默认配置文件，你可以看到很多这样的例子。可以使用`config`功能[如上所述](#accessing-configuration-values)从应用程序中的任何位置访问配置值。

`config:clear`命令可用于清除缓存的配置：

```shell
php artisan config:clear
```

> [!WARNING]
> 如果您在部署过程中执行`config:cache`命令，您应该确保您只从配置文件中调用`env`函数。一旦配置被缓存，`.env`文件将不会被加载；因此，`env`函数只会返回外部的系统级环境变量。

<a name="configuration-publishing"></a>
## 配置发布

Laravel的大部分配置文件已经发布在您的应用程序的`config`目录中；但是，某些配置文件（例如`cors.php`和`view.php`）默认情况下不会发布，因为大多数应用程序永远不需要修改它们。

不过，您可以使用`config:publish` Artisan命令来发布任何默认不发布的配置文件：

```shell
php artisan config:publish

php artisan config:publish --all
```

<a name="debug-mode"></a>
## 调试模式

`config/app.php`配置文件中的`debug`选项决定了实际向用户显示多少有关错误的信息。默认情况下，此选项设置为尊重存储在`.env`文件中的`APP_DEBUG`环境变量的值。

> [!WARNING]
> 对于本地开发，应将`APP_DEBUG`环境变量设置为`true`。 **在您的生产环境中，该值应始终为`false`。如果在生产中将该变量设置为`true`，您将面临向应用程序的最终用户暴露敏感配置值的风险。**

<a name="maintenance-mode"></a>
## 维护模式

当您的应用程序处于维护模式时，将为应用程序中的所有请求显示自定义视图。这使得您可以在更新或执行维护时轻松“禁用”应用程序。维护模式检查包含在应用程序的默认中间件堆栈中。如果应用程序处于维护模式，则会抛出`Symfony\Component\HttpKernel\Exception\HttpException`实例，状态码为503。

要启用维护模式，请执行`down` Artisan命令：

```shell
php artisan down
```

如果您希望与所有维护模式响应一起发送`Refresh`HTTP 标头，则可以在调用`down`命令时提供`refresh`选项。 `Refresh`标头会指示浏览器在指定的秒数后自动刷新页面：

```shell
php artisan down --refresh=15
```

您还可以为`down`命令提供`retry`选项，该选项将被设置为`Retry-After`HTTP标头的值，尽管浏览器通常会忽略此标头：

```shell
php artisan down --retry=60
```

<a name="bypassing-maintenance-mode"></a>
#### 绕过维护模式

要允许使用秘密令牌绕过维护模式，您可以使用`secret`选项指定维护模式绕过令牌：

```shell
php artisan down --secret="1630542a-246b-4b66-afa1-dd72a4c43515"
```

将应用程序置于维护模式后，您可以导航到与此令牌匹配的应用程序 URL，并且Laravel将向您的浏览器发出维护模式绕过 cookie：

```shell
https://example.com/1630542a-246b-4b66-afa1-dd72a4c43515
```

如果您希望Laravel为您生成秘密令牌，您可以使用`with-secret`选项。一旦应用程序处于维护模式，该秘密就会显示给您：

```shell
php artisan down --with-secret
```

当访问该隐藏路由时，您将被重定向到应用程序的`/`路由。一旦 cookie 被发送到您的浏览器，您将能够正常浏览应用程序，就像它没有处于维护模式一样。

> [!NOTE]
> 您的维护模式密码通常应由字母数字字符和破折号（可选）组成。应避免在 URL 中使用`?`或`&`等具有特殊含义的字符。

<a name="maintenance-mode-on-multiple-servers"></a>
#### 多服务器维护模式

默认情况下，Laravel确定您的应用程序是否处于使用基于文件的系统的维护模式。这意味着要激活维护模式，必须在托管应用程序的每台服务器上执行`php artisan down`命令。

或者，Laravel提供基于缓存的方法来处理维护模式。该方法只需要在一台服务器上运行`php artisan down`命令。要使用此方法，请修改应用程序的`.env`文件中的维护模式变量。您应该选择所有服务器都可以访问的缓存`store`。这可确保在每台服务器上一致地维护维护模式状态：

```ini
APP_MAINTENANCE_DRIVER=cache
APP_MAINTENANCE_STORE=database
```

<a name="pre-rendering-the-maintenance-mode-view"></a>
#### 预渲染维护模式视图

如果您在部署期间使用`php artisan down`命令，当您的Composer依赖项或其他基础设施组件正在更新时，您的用户访问应用程序时仍可能偶尔遇到错误。发生这种情况是因为Laravel框架的重要部分必须启动才能确定您的应用程序处于维护模式并使用模板引擎呈现维护模式视图。

因此，Laravel允许您预渲染一个维护模式视图，该视图将在请求周期的一开始就返回。该视图在加载任何应用程序的依赖项之前呈现。您可以使用`down`命令的`render`选项预渲染您选择的模板：

```shell
php artisan down --render="errors::503"
```

<a name="redirecting-maintenance-mode-requests"></a>
#### 重定向维护模式请求

在维护模式下，Laravel将显示用户尝试访问的所有应用程序 URL 的维护模式视图。如果您愿意，您可以指示Laravel将所有请求重定向到特定的 URL。这可以使用`redirect`选项来完成。例如，您可能希望将所有请求重定向到`/`URI：

```shell
php artisan down --redirect=/
```

<a name="disabling-maintenance-mode"></a>
#### 禁用维护模式

要禁用维护模式，请使用`up`命令：

```shell
php artisan up
```

> [!NOTE]
> 您可以通过在`resources/views/errors/503.blade.php`处定义您自己的模板来自定义默认的维护模式模板。

<a name="maintenance-mode-queues"></a>
#### 维护模式和队列

当您的应用程序处于维护模式时，不会处理[队列任务](/docs/{{version}}/queues)。一旦应用程序退出维护模式，任务将继续正常处理。

<a name="alternatives-to-maintenance-mode"></a>
#### 维护模式的替代方案

由于维护模式要求您的应用程序有几秒钟的停机时间，因此请考虑在[Laravel Cloud](https://cloud.laravel.com)这样的完全托管平台上运行您的应用程序，以实现Laravel的零停机部署。
