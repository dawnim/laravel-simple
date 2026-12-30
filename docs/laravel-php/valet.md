# Valet

- [简介](#introduction)
- [安装](#installation)
    - [升级代客泊车](#upgrading-valet)
- [服务地点](#serving-sites)
    - [“停车”命令](#the-park-command)
    - [“链接”命令](#the-link-command)
    - [使用 TLS 保护站点](#securing-sites)
    - [为默认站点提供服务](#serving-a-default-site)
    - [每个站点PHP个版本](#per-site-php-versions)
- [共享站点](#sharing-sites)
    - [在本地网络上共享站点](#sharing-sites-on-your-local-network)
- [站点特定环境变量](#site-specific-environment-variables)
- [代理服务](#proxying-services)
- [定制代客驱动](#custom-valet-drivers)
    - [当地驱动](#local-drivers)
- [其他代客命令](#other-valet-commands)
- [代客目录和文件](#valet-directories-and-files)
    - [磁盘访问](#disk-access)

<a name="introduction"></a>
## 简介

> [!NOTE]
> 正在寻找一种更简单的方法来在 macOS 或 Windows 上开发Laravel应用程序？参见[Laravel 畜群](https://herd.laravel.com)。 Herd 包含开始Laravel开发所需的一切，包括 Valet、PHP和Composer。

[Laravel 代客泊车](https://github.com/laravel/valet)是macOS极简主义者的开发环境。 LaravelValet 将您的 Mac 配置为在机器启动时始终在后台运行[nginx](https://www.nginx.com/)。然后，使用[域名解析](https://en.wikipedia.org/wiki/Dnsmasq)，Valet 代理`*.test`域上的所有请求，以指向安装在本地计算机上的站点。

换句话说，Valet 是一个速度极快的Laravel开发环境，使用大约 7 MB 的 RAM。 Valet 并不能完全替代[Sail](/docs/{{version}}/sail)或[Homestead](/docs/{{version}}/homestead)，但如果您需要灵活的基础功能、喜欢极快的速度或在 RAM 有限的机器上工作，它提供了一个很好的替代方案。

开箱即用的代客支持包括但不限于：

<style>
    #valet-support > ul {
        column-count: 3; -moz-column-count: 3; -webkit-column-count: 3;
        line-height: 1.9;
    }
</style>

<div id="valet-support" markdown="1">

- [Laravel](https://laravel.com)
- [基岩](https://roots.io/bedrock/)
- [蛋糕PHP 3](https://cakephp.org)
- [具体CMS](https://www.concretecms.com/)
- [康陶](https://contao.org/en/)
- [工艺](https://craftcms.com)
- [德鲁帕尔](https://www.drupal.org/)
- [表达式引擎](https://www.expressionengine.com/)
- [拼图](https://jigsaw.tighten.co)
- [乔姆拉](https://www.joomla.org/)
- [武士刀](https://github.com/themsaid/katana)
- [卡比](https://getkirby.com/)
- [马根托](https://magento.com/)
- [十月CMS](https://octobercms.com/)
- [杜父鱼](https://sculpin.io/)
- [苗条](https://www.slimframework.com)
- [静态](https://statamic.com)
- 静态 HTML
- [Symfony](https://symfony.com)
- [WordPress](https://wordpress.org)
- [赞德](https://framework.zend.com)

</div>

不过，您可以用自己的[定制驱动程序](#custom-valet-drivers)来扩展Valet。

<a name="installation"></a>
## 安装

> [!WARNING]
> Valet 需要 macOS 和[自制](https://brew.sh/)。在安装之前，您应该确保没有其他程序（例如 Apache 或 Nginx）绑定到本地计算机的端口 80。

首先，您需要使用`update`命令确保 Homebrew 是最新的：

```shell
brew update
```

接下来，您应该使用Homebrew安装PHP：

```shell
brew install php
```

安装PHP后，就可以安装[Composer 包管理器](https://getcomposer.org)了。另外，您应该确保`$HOME/.composer/vendor/bin`目录位于您系统的“PATH”中。安装Composer后，您可以将LaravelValet安装为全局Composer包：

```shell
composer global require laravel/valet
```

最后，您可以执行Valet的`install`命令。这将配置并安装 Valet 和 DnsMasq。此外，Valet 所依赖的守护进程将配置为在系统启动时启动：

```shell
valet install
```

安装 Valet 后，尝试使用`ping foobar.test`等命令 ping 终端上的任何`*.test`域。如果 Valet 安装正确，您应该会看到该域在`127.0.0.1`上响应。

每次机器启动时，Valet 都会自动启动所需的服务。

<a name="php-versions"></a>
#### PHP 版本

> [!NOTE]
> 您可以通过`isolate` [命令](#per-site-php-versions)指示 Valet 使用每个站点PHP版本，而不是修改全局PHP版本。

Valet允许您使用`valet use php@version`命令切换PHP版本。如果尚未安装，Valet 将通过 Homebrew 安装指定的PHP版本：

```shell
valet use php@8.2

valet use php
```

您也可以在项目的根目录中创建一个`.valetrc`文件。 `.valetrc`文件应包含站点应使用的PHP版本：

```shell
php=php@8.2
```

创建该文件后，您只需执行`valet use`命令，该命令将通过读取该文件来确定站点首选的PHP版本。

> [!WARNING]
> 即使您安装了多个PHP版本，Valet 一次也仅提供一个PHP版本。

<a name="database"></a>
#### 数据库

如果您的应用程序需要数据库，请查看[DBngin](https://dbngin.com)，它提供了一个免费的一体化数据库管理工具，包括 MySQL、PostgreSQL 和 Redis。 DBngin 安装完成后，您可以使用`root`用户名和空字符串密码连接到`127.0.0.1`处的数据库。

<a name="resetting-your-installation"></a>
#### 重置您的安装

如果您在让 Valet 安装正常运行时遇到问题，执行`composer global require laravel/valet`命令，然后执行`valet install`将重置您的安装，并可以解决各种问题。在极少数情况下，可能需要通过执行`valet uninstall --force`然后执行`valet install`来“硬重置”Valet。

<a name="upgrading-valet"></a>
### 升级代客泊车

您可以通过在终端中执行`composer global require laravel/valet`命令来更新您的 Valet 安装。升级后，最好运行`valet install`命令，以便 Valet 可以在必要时对您的配置文件进行其他升级。

<a name="upgrading-to-valet-4"></a>
#### 升级至代客泊车 4

如果您要从 Valet 3 升级到 Valet 4，请执行以下步骤来正确升级 Valet 安装：

<div class="content-list" markdown="1">

- 如果您添加了`.valetphprc`个文件来自定义站点的PHP版本，请将每个`.valetphprc`个文件重命名为`.valetrc`。然后，将`php=`添加到`.valetrc`文件的现有内容中。
- 更新任何自定义驱动程序以匹配新驱动程序系统的命名空间、扩展、类型提示和返回类型提示。您可以参考代客的[示例代客驱动](https://github.com/laravel/valet/blob/d7787c025e60abc24a5195dc7d4c5c6f2d984339/cli/stubs/SampleValetDriver.php)为例。
- 如果您使用PHP7.1 - 7.4 为您的网站提供服务，请确保您仍然使用 Homebrew 安装 8.0 或更高版本的PHP版本，因为 Valet 将使用此版本（即使它不是您的主要链接版本）来运行其某些脚本。

</div>

<a name="serving-sites"></a>
## 服务地点

安装 Valet 后，您就可以开始为您的Laravel个应用程序提供服务。 Valet 提供了两个命令来帮助您服务您的应用程序：`park`和`link`。

<a name="the-park-command"></a>
### `park`命令

`park`命令在您的计算机上注册一个包含您的应用程序的目录。一旦目录被 Valet“停放”，该目录中的所有目录都可以在您的网络浏览器中访问`http://<directory-name>.test`：

```shell
cd ~/Sites

valet park
```

这就是全部内容了。现在，您在“parked”目录中创建的任何应用程序都将使用`http://<directory-name>.test`约定自动提供服务。因此，如果您的停放目录包含名为“laravel”的目录，则可以通过`http://laravel.test`访问该目录中的应用程序。此外，Valet 自动允许您使用通配符子域访问该站点（`http://foo.laravel.test`）。

<a name="the-link-command"></a>
### `link`命令

`link`命令也可用于服务您的Laravel应用程序。如果您想为目录中的单个站点而不是整个目录提供服务，则此命令非常有用：

```shell
cd ~/Sites/laravel

valet link
```

一旦使用`link`命令将应用程序链接到 Valet，您就可以使用其目录名称访问该应用程序。因此，可以通过`http://laravel.test`访问上例中链接的站点。此外，Valet 自动允许您使用通配符子域访问该网站（`http://foo.laravel.test`）。

如果您想以不同的主机名提供应用程序，您可以将主机名传递给`link`命令。例如，您可以运行以下命令来使应用程序在`http://application.test`处可用：

```shell
cd ~/Sites/laravel

valet link application
```

当然，您也可以使用`link`命令在子域上提供应用程序：

```shell
valet link api.application
```

您可以执行`links`命令来显示所有链接目录的列表：

```shell
valet links
```

`unlink`命令可用于破坏站点的符号链接：

```shell
cd ~/Sites/laravel

valet unlink
```

<a name="securing-sites"></a>
### 使用 TLS 保护站点

默认情况下，Valet 通过 HTTP 为站点提供服务。但是，如果您想使用 HTTP/2 通过加密 TLS 为站点提供服务，则可以使用`secure`命令。例如，如果您的网站由`laravel.test`域上的 Valet 提供服务，您应该运行以下命令来保护它：

```shell
valet secure laravel
```

要“取消”站点的安全并恢复通过纯 HTTP 为其流量提供服务，请使用`unsecure`命令。与`secure`命令一样，此命令接受您希望取消安全保护的主机名：

```shell
valet unsecure laravel
```

<a name="serving-a-default-site"></a>
### 为默认站点提供服务

有时，您可能希望将 Valet 配置为在访问未知的`test`域时提供“默认”站点而不是`404`。为此，您可以在`~/.config/valet/config.json`配置文件中添加`default`选项，其中包含应作为默认站点的站点的路径：

    "default": "/Users/Sally/Sites/example-site",

<a name="per-site-php-versions"></a>
### 每个站点PHP个版本

默认情况下，Valet 使用您的全局PHP安装来为您的站点提供服务。但是，如果您需要跨多个站点支持多个PHP版本，则可以使用`isolate`命令指定特定站点应使用哪个PHP版本。 `isolate`命令将 Valet 配置为对位于当前工作目录中的站点使用指定的PHP版本：

```shell
cd ~/Sites/example-site

valet isolate php@8.0
```

如果您的站点名称与包含它的目录名称不匹配，您可以使用`--site`选项指定站点名称：

```shell
valet isolate php@8.0 --site="site-name"
```

为了方便起见，您可以根据站点配置的PHP版本，使用`valet php`、`composer`和`which-php`命令将调用代理到相应的PHPCLI或工具：

```shell
valet php
valet composer
valet which-php
```

您可以执行`isolated`命令来显示您所有隔离站点及其PHP版本的列表：

```shell
valet isolated
```

要将站点恢复到 Valet 全局安装的PHP版本，您可以从站点的根目录调用`unisolate`命令：

```shell
valet unisolate
```

<a name="sharing-sites"></a>
## 共享站点

Valet 包含与全世界共享本地站点的命令，提供了一种在移动设备上测试站点或与团队成员和客户共享站点的简单方法。

Valet 开箱即用，支持通过 ngrok 或 Expose 共享您的网站。在共享站点之前，您应该使用`share-tool`命令更新您的 Valet 配置，指定`ngrok`、`expose`或`cloudflared`：

```shell
valet share-tool ngrok
```

如果您选择了一个工具，但没有通过 Homebrew（对于 ngrok 和 cloudflared）或Composer（对于 Expose）安装它，Valet 会自动提示您安装它。当然，这两种工具都要求您先验证您的 ngrok 或 Expose 帐户，然后才能开始共享站点。

要共享站点，请导航到终端中的站点目录并运行 Valet 的`share`命令。可公开访问的 URL 将被放置到您的剪贴板中，并准备好直接粘贴到您的浏览器中或与您的团队共享：

```shell
cd ~/Sites/laravel

valet share
```

如需停止分享您的网站，您可以按`Control + C`。

> [!WARNING]
> 如果您使用自定义 DNS 服务器（如`1.1.1.1`），ngrok 共享可能无法正常工作。如果您的计算机出现这种情况，请打开 Mac 的系统设置，进入网络设置，打开高级设置，然后进入 DNS 选项卡并添加`127.0.0.1`作为您的第一个 DNS 服务器。

<a name="sharing-sites-via-ngrok"></a>
#### 通过 Ngrok 共享站点

使用 ngrok 共享您的网站需要您[创建一个 ngrok 帐户](https://dashboard.ngrok.com/signup)和[设置身份验证令牌](https://dashboard.ngrok.com/get-started/your-authtoken)。获得身份验证令牌后，您可以使用该令牌更新 Valet 配置：

```shell
valet set-ngrok-token YOUR_TOKEN_HERE
```

> [!NOTE]
> 您可以向 share 命令传递额外的 ngrok 参数，例如`valet share --region=eu`。欲了解更多信息，请参阅[ngrok 文档](https://ngrok.com/docs)。

<a name="sharing-sites-via-expose"></a>
#### 通过 Expose 共享站点

使用 Expose 共享您的网站需要您[创建一个公开帐户](https://expose.dev/register)和[通过您的身份验证令牌使用 Expose 进行身份验证](https://expose.dev/docs/getting-started/authentication)。

您可以查阅[公开文档](https://expose.dev/docs)以获取其支持的附加命令行参数的信息。

<a name="sharing-sites-on-your-local-network"></a>
### 在本地网络上共享站点

默认情况下，Valet 限制传入内部`127.0.0.1`接口的流量，以便您的开发计算机不会面临来自 Internet 的安全风险。

如果您希望允许本地网络上的其他设备通过您机器的 IP 地址（例如：`192.168.1.10/application.test`）访问您机器上的 Valet 站点，您需要手动编辑该站点相应的 Nginx 配置文件，以取消对`listen`指令的限制。您应该删除端口 80 和 443 的`listen`指令上的`127.0.0.1:`前缀。

如果您还没有在项目上运行`valet secure`，您可以通过编辑`/usr/local/etc/nginx/valet/valet.conf`文件来开放所有非HTTPS站点的网络访问。但是，如果您通过 HTTPS 为项目站点提供服务（您已为该站点运行`valet secure`），那么您应该编辑`~/.config/valet/Nginx/app-name.test`文件。

更新 Nginx 配置后，运行`valet restart`命令应用配置更改。

<a name="site-specific-environment-variables"></a>
## 站点特定环境变量

某些使用其他框架的应用程序可能依赖于服务器环境变量，但不提供在项目中配置这些变量的方法。 Valet 允许您通过在项目根目录中添加`.valet-env.php`文件来配置站点特定的环境变量。该文件应返回一个站点/环境变量对数组，该数组将被添加到数组中指定的每个站点的全局`$_SERVER`数组中：

```php
<?php

return [
    // Set $_SERVER['key'] to "value" for the laravel.test site...
    'laravel' => [
        'key' => 'value',
    ],

    // Set $_SERVER['key'] to "value" for all sites...
    '*' => [
        'key' => 'value',
    ],
];
```

<a name="proxying-services"></a>
## 代理服务

有时您可能希望将代客域代理到本地计算机上的另一个服务。例如，您有时可能需要运行 Valet，同时还在 Docker 中运行单独的站点；但是，Valet 和 Docker 不能同时绑定到端口 80。

为了解决这个问题，您可以使用`proxy`命令来生成代理。例如，您可以代理`http://elasticsearch.test`到`http://127.0.0.1:9200`的所有流量：

```shell
# Proxy over HTTP...
valet proxy elasticsearch http://127.0.0.1:9200

# Proxy over TLS + HTTP/2...
valet proxy elasticsearch http://127.0.0.1:9200 --secure
```

您可以使用`unproxy`命令删除代理：

```shell
valet unproxy elasticsearch
```

您可以使用`proxies`命令列出所有被代理的站点配置：

```shell
valet proxies
```

<a name="custom-valet-drivers"></a>
## 定制代客驱动

您可以编写自己的 Valet“驱动程序”来为在 Valet 本身不支持的框架或 CMS 上运行的PHP应用程序提供服务。当您安装 Valet 时，会创建一个`~/.config/valet/Drivers`目录，其中包含一个`SampleValetDriver.php`文件。此文件包含示例驱动程序实现，以演示如何编写自定义驱动程序。编写驱动程序只需要实现`serves`、`isStaticFile`、`frontControllerPath`三个方法。

所有三种方法都接收`$sitePath`、`$siteName`和`$uri`值作为其参数。 `$sitePath`是您机器上所服务站点的完全限定路径，例如`/Users/Lisa/Sites/my-project`。 `$siteName`是域名（`my-project`）的“主机”/“站点名称”部分。 `$uri`是传入的请求URI（`/foo/bar`）。

完成自定义 Valet 驱动程序后，使用`FrameworkValetDriver.php`命名约定将其放置在`~/.config/valet/Drivers`目录中。例如，如果您正在为 WordPress 编写自定义代客驱动程序，则您的文件名应该是`WordPressValetDriver.php`。

让我们看一下自定义 Valet 驱动程序应实现的每个方法的示例实现。

<a name="the-serves-method"></a>
#### `serves`方法

如果你的驱动程序应该处理传入的请求，`serves`方法应该返回`true`。否则，该方法应返回`false`。因此，在此方法中，您应该尝试确定给定的`$sitePath`是否包含您尝试服务的类型的项目。

例如，假设我们正在写一个`WordPressValetDriver`。我们的`serves`方法可能看起来像这样：

```php
/**
 * Determine if the driver serves the request.
 */
public function serves(string $sitePath, string $siteName, string $uri): bool
{
    return is_dir($sitePath.'/wp-admin');
}
```

<a name="the-isstaticfile-method"></a>
#### `isStaticFile`方法

`isStaticFile`应该确定传入的请求是否是“静态”文件，例如图像或样式表。如果文件是静态的，该方法应返回磁盘上静态文件的完全限定路径。如果传入的请求不是静态文件，该方法应该返回`false`：

```php
/**
 * Determine if the incoming request is for a static file.
 *
 * @return string|false
 */
public function isStaticFile(string $sitePath, string $siteName, string $uri)
{
    if (file_exists($staticFilePath = $sitePath.'/public/'.$uri)) {
        return $staticFilePath;
    }

    return false;
}
```

> [!WARNING]
> 仅当`serves`方法为传入请求返回`true`并且请求URI不是`/`时，才会调用`isStaticFile`方法。

<a name="the-frontcontrollerpath-method"></a>
#### `frontControllerPath`方法

`frontControllerPath`方法应该返回应用程序“前端控制器”的完全限定路径，通常是“index.php”文件或等效文件：

```php
/**
 * Get the fully resolved path to the application's front controller.
 */
public function frontControllerPath(string $sitePath, string $siteName, string $uri): string
{
    return $sitePath.'/public/index.php';
}
```

<a name="local-drivers"></a>
### 当地驱动

如果您想为单个应用程序定义自定义 Valet 驱动程序，请在应用程序的根目录中创建`LocalValetDriver.php`文件。您的自定义驱动程序可以扩展基本`ValetDriver`类或扩展现有的应用程序特定驱动程序，例如`LaravelValetDriver`：

```php
use Valet\Drivers\LaravelValetDriver;

class LocalValetDriver extends LaravelValetDriver
{
    /**
     * Determine if the driver serves the request.
     */
    public function serves(string $sitePath, string $siteName, string $uri): bool
    {
        return true;
    }

    /**
     * Get the fully resolved path to the application's front controller.
     */
    public function frontControllerPath(string $sitePath, string $siteName, string $uri): string
    {
        return $sitePath.'/public_html/index.php';
    }
}
```

<a name="other-valet-commands"></a>
## 其他代客命令

<div class="overflow-auto">

| 命令 | 描述 |
| --- | --- |
| `valet list` | 显示所有代客命令的列表。 |
| `valet diagnose` | 输出诊断以帮助调试 Valet。 |
| `valet directory-listing` | 确定目录列出行为。默认值为“off”，这会呈现目录的 404 页面。 |
| `valet forget` | 从“parked”目录运行此命令，将其从parked 目录列表中删除。 |
| `valet log` | 查看 Valet 服务写入的日志列表。 |
| `valet paths` | 查看所有“停放”的路径。 |
| `valet restart` | 重新启动 Valet 守护进程。 |
| `valet start` | 启动代客守护进程。 |
| `valet stop` | 停止代客守护进程。 |
| `valet trust` | 为 Brew 和 Valet 添加 sudoers 文件，以允许运行 Valet 命令而无需提示输入密码。 |
| `valet uninstall` | 卸载代客：显示手动卸载的说明。通过`--force`选项可以主动删除Valet的所有资源。 |

</div>

<a name="valet-directories-and-files"></a>
## 代客目录和文件

在解决 Valet 环境问题时，您可能会发现以下目录和文件信息很有帮助：

#### `~/.config/valet`

包含 Valet 的所有配置。您可能希望维护此目录的备份。

#### `~/.config/valet/dnsmasq.d/`

该目录包含 DNSMasq 的配置。

#### `~/.config/valet/Drivers/`

该目录包含 Valet 的驱动程序。驱动程序决定如何服务特定框架/CMS。

#### `~/.config/valet/Nginx/`

该目录包含 Valet 的所有 Nginx 站点配置。当运行`install`和`secure`命令时，这些文件被重建。

#### `~/.config/valet/Sites/`

该目录包含您的[链接项目](#the-link-command)的所有符号链接。

#### `~/.config/valet/config.json`

该文件是Valet的主配置文件。

#### `~/.config/valet/valet.sock`

该文件是Valet的Nginx安装使用的PHP-FPM套接字。只有PHP正常运行时才会存在。

#### `~/.config/valet/Log/fpm-php.www.log`

该文件是PHP个错误的用户日志。

#### `~/.config/valet/Log/nginx-error.log`

该文件是 Nginx 错误的用户日志。

#### `/usr/local/var/log/php-fpm.log`

该文件是PHP-FPM 错误的系统日志。

#### `/usr/local/var/log/nginx`

该目录包含 Nginx 访问和错误日志。

#### `/usr/local/etc/php/X.X/conf.d`

该目录包含用于各种PHP配置设置的`*.ini`文件。

#### `/usr/local/etc/php/X.X/php-fpm.d/valet-fpm.conf`

该文件是PHP-FPM池配置文件。

#### `~/.composer/vendor/laravel/valet/cli/stubs/secure.valet.conf`

此文件是用于为站点构建 SSL 证书的默认 Nginx 配置。

<a name="disk-access"></a>
### 磁盘访问

自 macOS 10.14 起，[默认情况下，对某些文件和目录的访问受到限制](https://manuals.info.apple.com/MANUALS/1000/MA1902/en_US/apple-platform-security-guide.pdf)。这些限制包括桌面、文档和下载目录。此外，网络卷和可移动卷访问也受到限制。因此，Valet 建议您的站点文件夹位于这些受保护位置之外。

但是，如果您希望从这些位置之一内提供站点服务，则需要为 Nginx 提供“完整磁盘访问权限”。否则，您可能会遇到服务器错误或 Nginx 的其他不可预测的行为，尤其是在提供静态资源时。通常，macOS 会自动提示您授予 Nginx 对这些位置的完全访问权限。或者，您也可以通过`System Preferences`>`Security & Privacy`>`Privacy`并选择`Full Disk Access`手动执行此操作。接下来，启用主窗口窗格中的任意`nginx`个条目。
