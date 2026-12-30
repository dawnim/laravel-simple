# Sail

- [简介](#introduction)
- [安装和设置](#installation)
    - [重建Sail张图片](#rebuilding-sail-images)
    - [配置 Shell 别名](#configuring-a-shell-alias)
- [启动和停止Sail](#starting-and-stopping-sail)
- [执行命令](#executing-sail-commands)
    - [执行PHP条命令](#executing-php-commands)
    - [执行Composer条命令](#executing-composer-commands)
    - [执行Artisan条命令](#executing-artisan-commands)
    - [执行节点/NPM命令](#executing-node-npm-commands)
- [与数据库交互](#interacting-with-sail-databases)
    - [MySQL](#mysql)
    - [MongoDB](#mongodb)
    - [Redis](#redis)
    - [Valkey](#valkey)
    - [Meilisearch](#meilisearch)
    - [Typesense](#typesense)
- [文件存储](#file-storage)
- [运行测试](#running-tests)
    - [Laravel Dusk](#laravel-dusk)
- [预览电子邮件](#previewing-emails)
- [容器命令行界面](#sail-container-cli)
- [PHP 版本](#sail-php-versions)
    - [附加PHP个分机](#sail-php-extensions)
- [节点版本](#sail-node-versions)
- [分享您的网站](#sharing-your-site)
- [使用 Xdebug 进行调试](#debugging-with-xdebug)
    - [Xdebug CLI 用法](#xdebug-cli-usage)
    - [Xdebug 浏览器使用](#xdebug-browser-usage)
- [定制化](#sail-customization)

<a name="introduction"></a>
## 简介

[Laravel Sail](https://github.com/laravel/sail)是一个轻量级的命令行界面，用于与Laravel的默认Docker开发环境交互。 Sail为使用PHP、MySQL 和 Redis 构建Laravel应用程序提供了一个很好的起点，而无需具备 Docker 经验。

从本质上讲，Sail是存储在项目根目录下的`compose.yaml`文件和`sail`脚本。 `sail`脚本提供了一个 CLI，提供了与`compose.yaml`文件定义的 Docker 容器交互的便捷方法。

Laravel macOS、Linux 和 Windows 支持Sail（通过[WSL2](https://docs.microsoft.com/en-us/windows/wsl/about)）。

<a name="installation"></a>
## 安装和设置

您可以使用Composer包管理器安装Sail：

```shell
composer require laravel/sail --dev
```

Sail安装完成后，可以运行`sail:install` Artisan命令。此命令会将Sail的`compose.yaml`文件发布到应用程序的根目录，并使用所需的环境变量修改`.env`文件，以便连接到 Docker 服务：

```shell
php artisan sail:install
```

最后，您可以开始Sail了。要继续学习如何使用Sail，请继续阅读本文档的其余部分：

```shell
./vendor/bin/sail up
```

> [!WARNING]
> 如果您使用的是 Docker Desktop for Linux，则应通过执行以下命令来使用`default`Docker 上下文：`docker context use default`。另外，如果您在容器内遇到文件权限错误，您可能需要将`SUPERVISOR_PHP_USER`环境变量设置为`root`。

<a name="adding-additional-services"></a>
#### 添加附加服务

如果您想在现有的Sail安装中添加额外的服务，您可以运行`sail:add` Artisan命令：

```shell
php artisan sail:add
```

<a name="using-devcontainers"></a>
#### 使用开发容器

如果你想在[开发容器](https://code.visualstudio.com/docs/remote/containers)内开发，可以为`sail:install`命令提供`--devcontainer`选项。 `--devcontainer`选项将指示`sail:install`命令将默认的`.devcontainer/devcontainer.json `文件发布到应用程序的根目录：

```shell
php artisan sail:install --devcontainer
```

<a name="rebuilding-sail-images"></a>
### 重建Sail张图片

有时您可能想要完全重建Sail映像以确保所有映像的软件包和软件都是最新的。您可以使用`build`命令来完成此操作：

```shell
docker compose down -v

sail build --no-cache

sail up
```

<a name="configuring-a-shell-alias"></a>
### 配置 Shell 别名

默认情况下，使用所有新Laravel应用程序中包含的`vendor/bin/sail`脚本调用Sail命令：

```shell
./vendor/bin/sail up
```

然而，您可能希望配置一个 shell 别名，以便更轻松地执行Sail的命令，而不是重复输入`vendor/bin/sail`来执行Sail命令：

```shell
alias sail='sh $([ -f sail ] && echo sail || echo vendor/bin/sail)'
```

为了确保它始终可用，您可以将其添加到主目录中的 shell 配置文件中，例如`~/.zshrc`或`~/.bashrc`，然后重新启动 shell。

一旦配置了 shell 别名，您只需输入`sail`即可执行Sail命令。本文档的其余示例将假设您已配置此别名：

```shell
sail up
```

<a name="starting-and-stopping-sail"></a>
## 启动和停止Sail

Laravel Sail的`compose.yaml`文件定义了各种Docker容器，它们协同工作以帮助您构建Laravel应用程序。每个容器都是`compose.yaml`文件的`services`配置中的一个条目。 `laravel.test`容器是为您的应用程序提供服务的主要应用程序容器。

在开始Sail之前，您应该确保您的本地计算机上没有运行其他网络服务器或数据库。要启动应用程序的`compose.yaml`文件中定义的所有 Docker 容器，您应该执行`up`命令：

```shell
sail up
```

要在后台启动所有 Docker 容器，您可以以“分离”模式启动Sail：

```shell
sail up -d
```

应用程序的容器启动后，您可以在网络浏览器中访问该项目：http://localhost.

要停止所有容器，您只需按 Control + C 即可停止容器的执行。或者，如果容器在后台运行，您可以使用`stop`命令：

```shell
sail stop
```

<a name="executing-sail-commands"></a>
## 执行命令

当使用Laravel Sail时，您的应用程序在 Docker 容器中执行，并且与您的本地计算机隔离。然而，Sail提供了一种便捷的方式来针对您的应用程序运行各种命令，例如任意PHP命令、Artisan命令、Composer命令和 Node / NPM 命令。

**阅读Laravel文档时，您经常会看到对Composer、Artisan的引用，以及未引用Sail的 Node / NPM 命令。**这些示例假设这些工具安装在您的本地计算机上。如果您在本地Laravel开发环境中使用Sail，则应该使用Sail执行这些命令：

```shell
# Running Artisan commands locally...
php artisan queue:work

# Running Artisan commands within Laravel Sail...
sail artisan queue:work
```

<a name="executing-php-commands"></a>
### 执行PHP条命令

PHP命令可以使用`php`命令来执行。当然，这些命令将使用为您的应用程序配置的PHP版本执行。要了解更多关于Laravel Sail可用的PHP版本，请查阅[PHP 版本文档](#sail-php-versions)：

```shell
sail php --version

sail php script.php
```

<a name="executing-composer-commands"></a>
### 执行Composer条命令

Composer命令可以使用`composer`命令来执行。 Laravel Sail的应用程序容器包含Composer安装：

```shell
sail composer require laravel/sanctum
```

<a name="executing-artisan-commands"></a>
### 执行Artisan条命令

Laravel Artisan命令可以使用`artisan`命令执行：

```shell
sail artisan queue:work
```

<a name="executing-node-npm-commands"></a>
### 执行节点/NPM命令

Node命令可以使用`node`命令执行，NPM命令可以使用`npm`命令执行：

```shell
sail node --version

sail npm run dev
```

如果您愿意，可以使用 Yarn 代替 NPM：

```shell
sail yarn
```

<a name="interacting-with-sail-databases"></a>
## 与数据库交互

<a name="mysql"></a>
### MySQL

您可能已经注意到，您的应用程序的`compose.yaml`文件包含 MySQL 容器的条目。该容器使用[Docker 卷](https://docs.docker.com/storage/volumes/)，以便即使停止和重新启动容器，存储在数据库中的数据也会保留。

另外，MySQL容器第一次启动时，它会为你创建两个数据库。第一个数据库使用您的`DB_DATABASE`环境变量的值命名，用于您的本地开发。第二个是名为`testing`的专用测试数据库，它将确保您的测试不会干扰您的开发数据。

启动容器后，您可以通过将应用程序的`.env`文件中的`DB_HOST`环境变量设置为`mysql`来连接到应用程序中的MySQL实例。

要从本地计算机连接到应用程序的 MySQL 数据库，您可以使用图形数据库管理应用程序，例如[表格加号](https://tableplus.com)。默认情况下，MySQL 数据库可通过`localhost`端口 3306 访问，访问凭据对应于您的`DB_USERNAME`和`DB_PASSWORD`环境变量的值。或者，您可以以`root`用户身份连接，该用户也使用`DB_PASSWORD`环境变量的值作为密码。

<a name="mongodb"></a>
### MongoDB

如果您在安装Sail时选择安装[MongoDB](https://www.mongodb.com/)服务，则应用程序的`compose.yaml`文件包含[MongoDB Atlas 本地](https://www.mongodb.com/docs/atlas/cli/current/atlas-cli-local-cloud/)容器的条目，该容器为MongoDB文档数据库提供[搜索索引](https://www.mongodb.com/docs/atlas/atlas-search/)等Atlas功能。该容器使用[Docker 卷](https://docs.docker.com/storage/volumes/)，以便即使停止和重新启动容器，存储在数据库中的数据也会保留。

启动容器后，您可以通过将应用程序的`.env`文件中的`MONGODB_URI`环境变量设置为`mongodb://mongodb:27017`来连接到应用程序中的 MongoDB 实例。默认情况下禁用身份验证，但您可以在启动`mongodb`容器之前设置`MONGODB_USERNAME`和`MONGODB_PASSWORD`环境变量以启用身份验证。然后，将凭据添加到连接字符串：

```ini
MONGODB_USERNAME=user
MONGODB_PASSWORD=laravel
MONGODB_URI=mongodb://${MONGODB_USERNAME}:${MONGODB_PASSWORD}@mongodb:27017
```

为了将 MongoDB 与您的应用程序无缝集成，您可以安装[MongoDB 维护的官方包](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/)。

要从本地计算机连接到应用程序的 MongoDB 数据库，您可以使用图形界面，例如[指南针](https://www.mongodb.com/products/tools/compass)。默认情况下，MongoDB 数据库可通过`localhost`端口`27017`访问。

<a name="redis"></a>
### Redis

您的应用程序的`compose.yaml`文件还包含[Redis](https://redis.io)容器的条目。该容器使用[Docker 卷](https://docs.docker.com/storage/volumes/)，以便即使停止和重新启动容器，存储在 Redis 实例中的数据也会保留。启动容器后，您可以通过将应用程序的`.env`文件中的`REDIS_HOST`环境变量设置为`redis`来连接到应用程序中的Redis实例。

要从本地计算机连接到应用程序的Redis数据库，您可以使用图形数据库管理应用程序，例如[表格加号](https://tableplus.com)。默认情况下，Redis 数据库可通过`localhost`端口 6379 访问。

<a name="valkey"></a>
### Valkey

如果您在安装Sail时选择安装Valkey服务，您的应用程序的`compose.yaml`文件将包含[Valkey](https://valkey.io/)的条目。该容器使用[Docker 卷](https://docs.docker.com/storage/volumes/)，以便即使在停止和重新启动容器时，存储在 Valkey 实例中的数据也会保留。您可以通过将应用程序的`.env`文件中的`REDIS_HOST`环境变量设置为`valkey`来连接到应用程序中的此容器。

要从本地计算机连接到应用程序的 Valkey 数据库，您可以使用图形数据库管理应用程序，例如[表格加号](https://tableplus.com)。默认情况下，可以通过`localhost`端口 6379 访问 Valkey 数据库。

<a name="meilisearch"></a>
### Meilisearch

如果您在安装Sail时选择安装[Meilisearch](https://www.meilisearch.com)服务，您的应用程序的`compose.yaml`文件将包含这个与[Laravel Scout](/docs/{{version}}/scout)集成的强大搜索引擎的条目。启动容器后，您可以通过将`MEILISEARCH_HOST`环境变量设置为`http://meilisearch:7700`来连接到应用程序中的Meilisearch实例。

在您的本地计算机上，您可以通过在网络浏览器中导航至`http://localhost:7700`来访问Meilisearch的基于网络的管理面板。

<a name="typesense"></a>
### Typesense

如果您在安装Sail时选择安装[Typesense](https://typesense.org)服务，您的应用程序的`compose.yaml`文件将包含这个与[Laravel Scout](/docs/{{version}}/scout#typesense)本机集成的闪电般快速的开源搜索引擎的条目。启动容器后，您可以通过设置以下环境变量连接到应用程序中的Typesense实例：

```ini
TYPESENSE_HOST=typesense
TYPESENSE_PORT=8108
TYPESENSE_PROTOCOL=http
TYPESENSE_API_KEY=xyz
```

在您的本地机器上，您可以通过`http://localhost:8108`访问Typesense的API。

<a name="file-storage"></a>
## 文件存储

如果您计划在生产环境中运行应用程序时使用 Amazon S3 存储文件，您可能希望在安装Sail时安装[RustFS](https://rustfs.com)服务。 RustFS 提供了一个与 S3 兼容的 API，您可以使用它来使用Laravel的`s3`文件存储驱动程序进行本地开发，而无需在生产 S3 环境中创建“测试”存储桶。如果您在安装Sail时选择安装RustFS，则RustFS配置部分将添加到您应用程序的`compose.yaml`文件中。

默认情况下，您的应用程序的`filesystems`配置文件已包含`s3`磁盘的磁盘配置。除了使用此磁盘与 Amazon S3 交互之外，您还可以使用它与任何 S3 兼容的文件存储服务（例如 RustFS）交互，只需修改控制其配置的关联环境变量即可。例如，当使用 RustFS 时，您的文件系统环境变量配置应定义如下：

```ini
FILESYSTEM_DISK=s3
AWS_ACCESS_KEY_ID=sail
AWS_SECRET_ACCESS_KEY=password
AWS_DEFAULT_REGION=us-east-1
AWS_BUCKET=local
AWS_ENDPOINT=http://rustfs:9000
AWS_USE_PATH_STYLE_ENDPOINT=true
```

<a name="running-tests"></a>
## 运行测试

Laravel提供了令人惊叹的开箱即用的测试支持，您可以使用Sail的`test`命令来运行您的应用程序[功能和单元测试](/docs/{{version}}/testing)。任何被Pest/PHPUnit接受的CLI选项也可以传递给`test`命令：

```shell
sail test

sail test --group orders
```

Sail `test`命令相当于运行`test` Artisan命令：

```shell
sail artisan test
```

默认情况下，Sail将创建一个专用的`testing`数据库，以便您的测试不会干扰数据库的当前状态。在默认的Laravel安装中，Sail还将配置您的`phpunit.xml`文件以在执行测试时使用此数据库：

```xml
<env name="DB_DATABASE" value="testing"/>
```

<a name="laravel-dusk"></a>
### Laravel Dusk

[Laravel Dusk](/docs/{{version}}/dusk)提供富有表现力、易于使用的浏览器自动化和测试API。感谢Sail，您无需在本地计算机上安装 Selenium 或其他工具即可运行这些测试。首先，在应用程序的`compose.yaml`文件中取消注释 Selenium 服务：

```yaml
selenium:
    image: 'selenium/standalone-chrome'
    extra_hosts:
      - 'host.docker.internal:host-gateway'
    volumes:
        - '/dev/shm:/dev/shm'
    networks:
        - sail
```

接下来，确保应用程序的`compose.yaml`文件中的`laravel.test`服务具有`selenium`的`depends_on`条目：

```yaml
depends_on:
    - mysql
    - redis
    - selenium
```

最后，您可以通过启动Sail并运行`dusk`命令来运行您的Dusk测试套件：

```shell
sail dusk
```

<a name="selenium-on-apple-silicon"></a>
#### 苹果芯片上的硒

如果您的本地机器包含 Apple Silicon 芯片，您的`selenium`服务必须使用`selenium/standalone-chromium`镜像：

```yaml
selenium:
    image: 'selenium/standalone-chromium'
    extra_hosts:
        - 'host.docker.internal:host-gateway'
    volumes:
        - '/dev/shm:/dev/shm'
    networks:
        - sail
```

<a name="previewing-emails"></a>
## 预览电子邮件

Laravel Sail的默认`compose.yaml`文件包含[Mailpit](https://github.com/axllent/mailpit)的服务条目。 Mailpit 会拦截您的应用程序在本地开发期间发送的电子邮件，并提供方便的 Web 界面，以便您可以在浏览器中预览电子邮件。当使用Sail时，Mailpit的默认主机是`mailpit`，可通过端口1025访问：

```ini
MAIL_HOST=mailpit
MAIL_PORT=1025
MAIL_ENCRYPTION=null
```

当Sail运行时，您可以访问Mailpit网页界面：http://localhost:8025

如果您在安装Sail时选择安装[本地邮件陷阱](https://github.com/mailtrap/mailtrap-local)服务，或者稍后使用`sail:add` Artisan命令添加它，则您的应用程序的`compose.yaml`文件将包含此电子邮件捕获器的条目。 Mailtrap Local 的默认主机是`mailtrap-local`，可通过端口 3535 访问：

```ini
MAIL_HOST=mailtrap-local
MAIL_PORT=3535
```

当Sail运行时，您可以访问Mailtrap Local Web界面：http://localhost:3550

<a name="sail-container-cli"></a>
## 容器命令行界面

有时您可能希望在应用程序的容器中启动 Bash 会话。您可以使用`shell`命令连接到应用程序的容器，允许您检查其文件和已安装的服务以及在容器内执行任意shell命令：

```shell
sail shell

sail root-shell
```

要开始一个新的[Laravel 修补匠](https://github.com/laravel/tinker)会话，您可以执行`tinker`命令：

```shell
sail tinker
```

<a name="sail-php-versions"></a>
## PHP 版本

Sail目前支持通过PHP8.5、8.4、8.3、8.2、8.1或PHP8.0为您提供申请。 Sail默认使用的PHP版本目前是PHP8.5。要更改用于为您的应用程序提供服务的PHP版本，您应该更新应用程序的`compose.yaml`文件中`laravel.test`容器的`build`定义：

```yaml
# PHP 8.5
context: ./vendor/laravel/sail/runtimes/8.5

# PHP 8.4
context: ./vendor/laravel/sail/runtimes/8.4

# PHP 8.3
context: ./vendor/laravel/sail/runtimes/8.3

# PHP 8.2
context: ./vendor/laravel/sail/runtimes/8.2

# PHP 8.1
context: ./vendor/laravel/sail/runtimes/8.1

# PHP 8.0
context: ./vendor/laravel/sail/runtimes/8.0
```

此外，您可能希望更新您的`image`名称以反映您的应用程序正在使用的PHP版本。该选项也在您的应用程序的`compose.yaml`文件中定义：

```yaml
image: sail-8.2/app
```

更新应用程序的`compose.yaml`文件后，您应该重建容器镜像：

```shell
sail build --no-cache

sail up
```

<a name="sail-php-extensions"></a>
### 附加PHP个分机

Sail的运行时映像包含一组通用的PHP扩展。如果您的应用程序需要其他扩展，您可以在构建映像时通过将空格分隔的`PHP_EXTENSIONS`构建参数添加到应用程序的`compose.yaml`文件中的`laravel.test`服务来安装它们：

```yaml
build:
    args:
        WWWGROUP: '${WWWGROUP}'
        PHP_EXTENSIONS: 'gmp imagick'
```

更新应用程序的`compose.yaml`文件后，您应该重建容器镜像。

<a name="sail-node-versions"></a>
## 节点版本

Sail默认安装Node 24。要更改构建镜像时安装的 Node 版本，您可以在应用程序的`compose.yaml`文件中更新`laravel.test`服务的`build.args`定义：

```yaml
build:
    args:
        WWWGROUP: '${WWWGROUP}'
        NODE_VERSION: '18'
```

更新应用程序的`compose.yaml`文件后，您应该重建容器镜像：

```shell
sail build --no-cache

sail up
```

<a name="sharing-your-site"></a>
## 分享您的网站

有时，您可能需要公开共享您的网站，以便为同事预览您的网站或测试 Webhook 与您的应用程序的集成。要分享您的网站，您可以使用`share`命令。执行此命令后，您将收到一个随机的`laravel-sail.site` URL，您可以使用它来访问您的应用程序：

```shell
sail share
```

通过`share`命令共享站点时，您应该在应用程序的`bootstrap/app.php`文件中使用`trustProxies`中间件方法配置应用程序的可信代理。否则，URL生成助手如`url`和`route`将无法确定在URL生成过程中应使用的正确HTTP主机：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustProxies(at: '*');
})
```

如果您想为您的共享站点选择子域名，您可以在执行`share`命令时提供`subdomain`选项：

```shell
sail share --subdomain=my-sail-site
```

> [!NOTE]
> `share`命令由[暴露](https://github.com/beyondcode/expose)提供支持，[超越代码](https://beyondco.de)是一项开源隧道服务。

<a name="debugging-with-xdebug"></a>
## 使用 Xdebug 进行调试

Laravel Sail 的 Docker 配置支持PHP调试器[调试工具](https://xdebug.org/)。要启用 Xdebug，请先确认已经[发布了您的Sail配置](#sail-customization)，再将以下变量添加到应用的`.env`文件中：

```ini
SAIL_XDEBUG_MODE=develop,debug,coverage
```

接下来，确保您发布的`php.ini`文件包含以下配置，以便 Xdebug 在指定模式下激活：

```ini
[xdebug]
xdebug.mode=${XDEBUG_MODE}
```

修改`php.ini`文件后，记得重建你的Docker镜像，以便对`php.ini`文件的修改生效：

```shell
sail build --no-cache
```

#### Linux主机IP配置

在内部，`XDEBUG_CONFIG`环境变量被定义为`client_host=host.docker.internal`，以便 Xdebug 能够针对 Mac 和 Windows（WSL2）正确配置。如果您的本地机器运行的是Linux并且您使用的是Docker 20.10+，则`host.docker.internal`可用，并且不需要手动配置。

对于20.10之前的Docker版本，Linux上不支持`host.docker.internal`，需要手动定义主机IP。为此，请通过在`compose.yaml`文件中定义自定义网络来为容器配置静态 IP：

```yaml
networks:
  custom_network:
    ipam:
      config:
        - subnet: 172.20.0.0/16

services:
  laravel.test:
    networks:
      custom_network:
        ipv4_address: 172.20.0.2
```

设置静态 IP 后，在应用程序的 .env 文件中定义 SAIL_XDEBUG_CONFIG 变量：

```ini
SAIL_XDEBUG_CONFIG="client_host=172.20.0.2"
```

<a name="xdebug-cli-usage"></a>
### Xdebug CLI 用法

当运行Artisan命令时，可以使用`sail debug`命令启动调试会话：

```shell
# Run an Artisan command without Xdebug...
sail artisan migrate

# Run an Artisan command with Xdebug...
sail debug migrate
```

<a name="xdebug-browser-usage"></a>
### Xdebug 浏览器使用

要在通过 Web 浏览器与应用程序交互时调试应用程序，请按照[Xdebug 提供的指令](https://xdebug.org/docs/step_debug#web-application)从 Web 浏览器启动 Xdebug 会话。

如果您使用 PhpStorm，请查看 JetBrains 关于[零配置调试](https://www.jetbrains.com/help/phpstorm/zero-configuration-debugging.html)的文档。

> [!WARNING]
> Laravel Sail依赖`artisan serve`来服务您的应用程序。自Laravel版本 8.53.0 起，`artisan serve`命令仅接受`XDEBUG_CONFIG`和`XDEBUG_MODE`变量。旧版本的Laravel（8.52.0及以下）不支持这些变量，并且不会接受调试连接。

<a name="sail-customization"></a>
## 定制化

由于Sail只是 Docker，因此您几乎可以自由定制它的所有内容。要发布Sail自己的Dockerfile，可以执行`sail:publish`命令：

```shell
sail artisan sail:publish
```

运行此命令后，Laravel Sail使用的Dockerfiles和其他配置文件将被放置在应用程序根目录的`docker`目录中。自定义Sail安装后，您可能希望更改应用程序的`compose.yaml`文件中应用程序容器的映像名称。完成此操作后，使用`build`命令重建应用程序的容器。如果您使用Sail在一台机器上开发多个Laravel应用程序，则为应用程序映像分配唯一的名称尤为重要：

```shell
sail build --no-cache
```
