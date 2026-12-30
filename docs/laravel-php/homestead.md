# Homestead

- [简介](#introduction)
- [安装和设置](#installation-and-setup)
    - [第一步](#first-steps)
    - [配置Homestead](#configuring-homestead)
    - [配置 Nginx 站点](#configuring-nginx-sites)
    - [配置服务](#configuring-services)
    - [启动 Vagrant Box](#launching-the-vagrant-box)
    - [按项目安装](#per-project-installation)
    - [安装可选功能](#installing-optional-features)
    - [别名](#aliases)
- [更新中Homestead](#updating-homestead)
- [日常使用](#daily-usage)
    - [通过 SSH 连接](#connecting-via-ssh)
    - [添加其他站点](#adding-additional-sites)
    - [环境变量](#environment-variables)
    - [港口](#ports)
    - [PHP 版本](#php-versions)
    - [连接到数据库](#connecting-to-databases)
    - [数据库备份](#database-backups)
    - [配置 Cron 计划](#configuring-cron-schedules)
    - [配置邮坑](#configuring-mailpit)
    - [配置Minio](#configuring-minio)
    - [Laravel Dusk](#laravel-dusk)
    - [共享您的环境](#sharing-your-environment)
- [调试和分析](#debugging-and-profiling)
    - [使用 Xdebug 调试 Web 请求](#debugging-web-requests)
    - [调试 CLI 应用程序](#debugging-cli-applications)
    - [使用 Blackfire 分析应用程序](#profiling-applications-with-blackfire)
- [网络接口](#network-interfaces)
- [延长Homestead](#extending-homestead)
- [提供商特定设置](#provider-specific-settings)
    - [虚拟盒子](#provider-specific-virtualbox)

<a name="introduction"></a>
## 简介

> [!WARNING]
> Laravel Homestead是一个不再主动维护的旧包。 [Laravel Sail](/docs/{{version}}/sail)可作为现代替代品。

Laravel努力让整个PHP开发体验变得愉快，包括您当地的开发环境。 [Laravel Homestead](https://github.com/laravel/homestead)是一个官方的、预打包的 Vagrant 盒子，它为您提供了一个美妙的开发环境，而无需您在本地计算机上安装PHP、Web 服务器或任何其他服务器软件。

[流浪者](https://www.vagrantup.com)提供了一种简单、优雅的方式来管理和配置虚拟机。 Vagrant 盒子是完全一次性的。如果出现问题，您可以在几分钟内销毁并重新创建盒子！

Homestead可以在任何 Windows、macOS 或 Linux 系统上运行，包括 Nginx、PHP、MySQL、PostgreSQL、Redis、Memcached、Node 以及开发令人惊叹的Laravel应用程序所需的所有其他软件。

> [!WARNING]
> 如果您使用的是 Windows，则可能需要启用硬件虚拟化 (VT-x)。通常可以通过 BIOS 启用它。如果您在 UEFI 系统上使用 Hyper-V，您可能还需要禁用 Hyper-V 才能访问 VT-x。

<a name="included-software"></a>
### 附带软件

<style>
    #software-list > ul {
        column-count: 2; -moz-column-count: 2; -webkit-column-count: 2;
        column-gap: 5em; -moz-column-gap: 5em; -webkit-column-gap: 5em;
        line-height: 1.9;
    }
</style>

<div id="software-list" markdown="1">

- 乌班图22.04
- Git
- PHP 8.3
- PHP 8.2
- PHP 8.1
- PHP 8.0
- PHP 7.4
- PHP 7.3
- PHP 7.2
- PHP 7.1
- PHP 7.0
- PHP 5.6
- nginx
- MySQL 8.0
- 毫米
- SQLite3
- PostgreSQL 15
- Composer
- 码头工作进程
- 节点（使用 Yarn、Bower、Grunt 和 Gulp）
- Redis
- 内存缓存
- 豆茎
- Mailpit
- 阿瓦希
- 恩格罗克
- 调试工具
- XHProf / Tideways / XHGui
- wp-cli

</div>

<a name="optional-software"></a>
### 可选软件

<style>
    #software-list > ul {
        column-count: 2; -moz-column-count: 2; -webkit-column-count: 2;
        column-gap: 5em; -moz-column-gap: 5em; -webkit-column-gap: 5em;
        line-height: 1.9;
    }
</style>

<div id="software-list" markdown="1">

- 阿帕奇
- 黑火
- 卡桑德拉
- 计时码表
- 沙发数据库
- 水晶&幸运框架
- 弹性搜索
- 事件存储数据库
- 飞道
- 吉尔曼
- Go
- 格拉法纳
- InfluxDB
- 日志存储
- MariaDB
- Meilisearch
- MinIO
- MongoDB
- 新4j
- 哦我的Zsh
- 打开雷斯蒂
- PM2
- 蟒蛇
- 右
- RabbitMQ
- Rust
- RVM（Ruby 版本管理器）
- 索尔
- 时标数据库
- 交易者<small>（PHP分机）</small>
- Webdriver & Laravel Dusk 实用程序

</div>

<a name="installation-and-setup"></a>
## 安装和设置

<a name="first-steps"></a>
### 第一步

在启动Homestead环境之前，您必须安装[流浪者](https://developer.hashicorp.com/vagrant/downloads)以及以下受支持的提供程序之一：

- [虚拟盒 6.1.x](https://www.virtualbox.org/wiki/Download_Old_Builds_6_1)
- [相似之处](https://www.parallels.com/products/desktop/)

所有这些软件包都为所有流行的操作系统提供易于使用的可视化安装程序。

要使用Parallels提供程序，您需要安装[Parallels Vagrant 插件](https://github.com/Parallels/vagrant-parallels)。它是免费的。

<a name="installing-homestead"></a>
#### 正在安装Homestead

您可以通过将Homestead存储库克隆到您的主机上来安装Homestead。考虑将存储库克隆到“主”目录中的`Homestead`文件夹中，因为Homestead虚拟机将充当所有Laravel应用程序的主机。在本文档中，我们将该目录称为“Homestead目录”：

```shell
git clone https://github.com/laravel/homestead.git ~/Homestead
```

克隆Laravel Homestead存储库后，您应该签出`release`分支。该分支始终包含Homestead的最新稳定版本：

```shell
cd ~/Homestead

git checkout release
```

接下来，在Homestead目录下执行`bash init.sh`命令，创建`Homestead.yaml`配置文件。 `Homestead.yaml`文件是您为Homestead安装配置所有设置的位置。该文件将被放置在Homestead目录下：

```shell
# macOS / Linux...
bash init.sh

# Windows...
init.bat
```

<a name="configuring-homestead"></a>
### 配置Homestead

<a name="setting-your-provider"></a>
#### 设置您的提供商

`Homestead.yaml`文件中的`provider`键表示应使用哪个 Vagrant 提供程序：`virtualbox`或`parallels`：

    provider: virtualbox

> [!WARNING]
> 如果您使用 Apple Silicon，则需要 Parallels 提供商。

<a name="configuring-shared-folders"></a>
#### 配置共享文件夹

`Homestead.yaml`文件的`folders`属性列出了您希望与Homestead环境共享的所有文件夹。当这些文件夹中的文件发生更改时，它们将在本地计算机和Homestead虚拟环境之间保持同步。您可以根据需要配置任意数量的共享文件夹：

```yaml
folders:
    - map: ~/code/project1
      to: /home/vagrant/project1
```

> [!WARNING]
> Windows 用户不应使用`~/`路径语法，而应使用其项目的完整路径，例如`C:\Users\user\Code\project1`。

您应该始终将各个应用程序映射到它们自己的文件夹映射，而不是映射包含所有应用程序的单个大目录。映射文件夹时，虚拟机必须跟踪文件夹中*每个*文件的所有磁盘 IO。如果文件夹中有大量文件，您可能会遇到性能下降的情况：

```yaml
folders:
    - map: ~/code/project1
      to: /home/vagrant/project1
    - map: ~/code/project2
      to: /home/vagrant/project2
```

> [!WARNING]
> 使用Homestead时切勿挂载`.`（当前目录）。这会导致 Vagrant 无法将当前文件夹映射到`/vagrant`，并且会破坏可选功能并在配置时导致意外结果。

要启用[NFS](https://developer.hashicorp.com/vagrant/docs/synced-folders/nfs)，您可以在文件夹映射中添加`type`选项：

```yaml
folders:
    - map: ~/code/project1
      to: /home/vagrant/project1
      type: "nfs"
```

> [!WARNING]
> 在Windows上使用NFS时，应考虑安装[vagrant-winnfsd](https://github.com/winnfsd/vagrant-winnfsd)插件。该插件将为Homestead虚拟机内的文件和目录维护正确的用户/组权限。

您还可以通过在`options`键下列出 Vagrant 的[同步文件夹](https://developer.hashicorp.com/vagrant/docs/synced-folders/basic_usage)支持的任何选项：

```yaml
folders:
    - map: ~/code/project1
      to: /home/vagrant/project1
      type: "rsync"
      options:
          rsync__args: ["--verbose", "--archive", "--delete", "-zz"]
          rsync__exclude: ["node_modules"]
```

<a name="configuring-nginx-sites"></a>
### 配置 Nginx 站点

不熟悉 Nginx？没问题。您的`Homestead.yaml`文件的`sites`属性允许您轻松地将“域”映射到Homestead环境中的文件夹。 `Homestead.yaml`文件中包含示例站点配置。同样，您可以根据需要向您的Homestead环境添加任意数量的站点。 Homestead可以为您正在开发的每个Laravel应用程序提供方便的虚拟化环境：

```yaml
sites:
    - map: homestead.test
      to: /home/vagrant/project1/public
```

如果在配置Homestead虚拟机后更改`sites`属性，则应在终端中执行`vagrant reload --provision`命令来更新虚拟机上的 Nginx 配置。

> [!WARNING]
> Homestead 脚本被构建为尽可能幂等。但是，如果您在配置时遇到问题，您应该通过执行`vagrant destroy && vagrant up`命令来销毁并重建机器。

<a name="hostname-resolution"></a>
#### 主机名解析

Homestead发布主机名，使用`mDNS`进行自动主机解析。如果您在`Homestead.yaml`文件中设置了`hostname: homestead`，则主机将在`homestead.local`处可用。 macOS、iOS 和 Linux 桌面发行版默认包含`mDNS`支持。如果您使用Windows，则必须安装[适用于 Windows 的 Bonjour 打印服务](https://support.apple.com/kb/DL999?viewlocale=en_US&locale=en_US)。

使用自动主机名最适合Homestead中的[每个项目安装](#per-project-installation)。如果您在单个Homestead实例上托管多个站点，您可以将您网站的“域”添加到计算机上的`hosts`文件中。 `hosts`文件会将您的Homestead站点的请求重定向到您的Homestead虚拟机。在 macOS 和 Linux 上，该文件位于`/etc/hosts`。在 Windows 上，它位于`C:\Windows\System32\drivers\etc\hosts`。添加到该文件的行将如下所示：

```text
192.168.56.56  homestead.test
```

确保列出的 IP 地址是您在`Homestead.yaml`文件中设置的 IP 地址。将域名添加到`hosts`文件并启动 Vagrant box 后，您将能够通过网络浏览器访问该网站：

```shell
http://homestead.test
```

<a name="configuring-services"></a>
### 配置服务

Homestead默认启动多个服务；但是，您可以自定义在配置期间启用或禁用哪些服务。例如，您可以通过修改`Homestead.yaml`文件中的`services`选项来启用 PostgreSQL 并禁用 MySQL：

```yaml
services:
    - enabled:
        - "postgresql"
    - disabled:
        - "mysql"
```

指定的服务将根据`enabled`和`disabled`指令中的顺序启动或停止。

<a name="launching-the-vagrant-box"></a>
### 启动 Vagrant Box

根据您的喜好编辑`Homestead.yaml`后，从Homestead目录运行`vagrant up`命令。 Vagrant 将启动虚拟机并自动配置您的共享文件夹和 Nginx 站点。

要破坏机器，可以使用`vagrant destroy`命令。

<a name="per-project-installation"></a>
### 按项目安装

您可以为您管理的每个项目配置一个Homestead实例，而不是全局安装Homestead并在所有项目中共享相同的Homestead虚拟机。如果您希望将`Vagrantfile`与您的项目一起发布，那么为每个项目安装Homestead可能会有所帮助，从而允许从事该项目的其他人在克隆项目存储库后立即安装`vagrant up`。

您可以使用Composer包管理器将Homestead安装到您的项目中：

```shell
composer require laravel/homestead --dev
```

安装Homestead后，调用Homestead的`make`命令为您的项目生成`Vagrantfile`和`Homestead.yaml`文件。这些文件将放置在项目的根目录中。 `make`命令会自动配置`Homestead.yaml`文件中的`sites`和`folders`指令：

```shell
# macOS / Linux...
php vendor/bin/homestead make

# Windows...
vendor\\bin\\homestead make
```

接下来，在终端中运行`vagrant up`命令并在浏览器中访问`http://homestead.test`处的项目。请记住，如果您不使用自动[主机名解析](#hostname-resolution)，您仍然需要为`homestead.test`或您选择的域添加`/etc/hosts`文件条目。

<a name="installing-optional-features"></a>
### 安装可选功能

使用`Homestead.yaml`文件中的`features`选项安装可选软件。大多数功能可以使用布尔值启用或禁用，而某些功能允许多个配置选项：

```yaml
features:
    - blackfire:
        server_id: "server_id"
        server_token: "server_value"
        client_id: "client_id"
        client_token: "client_value"
    - cassandra: true
    - chronograf: true
    - couchdb: true
    - crystal: true
    - dragonflydb: true
    - elasticsearch:
        version: 7.9.0
    - eventstore: true
        version: 21.2.0
    - flyway: true
    - gearman: true
    - golang: true
    - grafana: true
    - influxdb: true
    - logstash: true
    - mariadb: true
    - meilisearch: true
    - minio: true
    - mongodb: true
    - neo4j: true
    - ohmyzsh: true
    - openresty: true
    - pm2: true
    - python: true
    - r-base: true
    - rabbitmq: true
    - rustc: true
    - rvm: true
    - solr: true
    - timescaledb: true
    - trader: true
    - webdriver: true
```

<a name="elasticsearch"></a>
#### 弹性搜索

您可以指定受支持的 Elasticsearch 版本，该版本必须是准确的版本号 (major.minor.patch)。默认安装将创建一个名为“homestead”的集群。您永远不应该给 Elasticsearch 超过一半的操作系统内存，因此请确保您的Homestead虚拟机拥有至少两倍的 Elasticsearch 分配。

> [!NOTE]
> 查看[Elasticsearch 文档](https://www.elastic.co/guide/en/elasticsearch/reference/current)了解如何自定义您的配置。

<a name="mariadb"></a>
#### MariaDB

启用 MariaDB 将删除 MySQL 并安装 MariaDB。您的应用程序应该使用`mariadb`数据库驱动程序而不是`mysql`：两者都会连接，但只有`mariadb`驱动程序发出MariaDB特定的SQL，例如向量距离查询。

<a name="mongodb"></a>
#### MongoDB

MongoDB默认安装会将数据库用户名设置为`homestead`，对应密码设置为`secret`。

<a name="neo4j"></a>
#### 新4j

Neo4j默认安装会将数据库用户名设置为`homestead`，对应密码设置为`secret`。要访问 Neo4j 浏览器，请通过网络浏览器访问`http://homestead.test:7474`。端口`7687`（Bolt）、`7474`（HTTP）和`7473`（HTTPS）已准备好服务来自 Neo4j 客户端的请求。

<a name="aliases"></a>
### 别名

您可以通过修改Homestead目录中的`aliases`文件来将 Bash 别名添加到您的Homestead虚拟机：

```shell
alias c='clear'
alias ..='cd ..'
```

更新`aliases`文件后，您应该使用`vagrant reload --provision`命令重新配置Homestead虚拟机。这将确保您的新别名在计算机上可用。

<a name="updating-homestead"></a>
## 更新中Homestead

在开始更新Homestead之前，您应该确保已通过在Homestead目录中运行以下命令来删除当前的虚拟机：

```shell
vagrant destroy
```

接下来，您需要更新Homestead源代码。如果您克隆了存储库，则可以在最初克隆存储库的位置执行以下命令：

```shell
git fetch

git pull origin release
```

这些命令从 GitHub 存储库中提取最新的Homestead代码，获取最新的标签，然后查看最新的标记版本。您可以在Homestead的[GitHub 发布页面](https://github.com/laravel/homestead/releases)找到最新的稳定版本。

如果您通过项目的`composer.json`文件安装了Homestead，则应确保您的`composer.json`文件包含`"laravel/homestead": "^12"`并更新您的依赖项：

```shell
composer update
```

接下来，您应该使用`vagrant box update`命令更新 Vagrant 框：

```shell
vagrant box update
```

更新Vagrant box后，您应该在Homestead目录下运行`bash init.sh`命令来更新Homestead的附加配置文件。系统会询问您是否要覆盖现有的`Homestead.yaml`、`after.sh`和`aliases`文件：

```shell
# macOS / Linux...
bash init.sh

# Windows...
init.bat
```

最后，您需要重新生成Homestead虚拟机才能使用最新的 Vagrant 安装：

```shell
vagrant up
```

<a name="daily-usage"></a>
## 日常使用

<a name="connecting-via-ssh"></a>
### 通过 SSH 连接

您可以通过从Homestead目录执行`vagrant ssh`终端命令来通过 SSH 连接到虚拟机。

<a name="adding-additional-sites"></a>
### 添加其他站点

一旦您的Homestead环境配置并运行，您可能需要为其他Laravel项目添加额外的 Nginx 站点。您可以在单个Homestead环境中运行任意数量的Laravel个项目。要添加其他站点，请将该站点添加到您的`Homestead.yaml`文件中。

```yaml
sites:
    - map: homestead.test
      to: /home/vagrant/project1/public
    - map: another.test
      to: /home/vagrant/project2/public
```

> [!WARNING]
> 在添加站点之前，请确保您已经为项目目录配置了[文件夹映射](#configuring-shared-folders)。

如果 Vagrant 没有自动管理您的“hosts”文件，您可能还需要将新站点添加到该文件中。在 macOS 和 Linux 上，该文件位于`/etc/hosts`。在 Windows 上，它位于`C:\Windows\System32\drivers\etc\hosts`：

```text
192.168.56.56  homestead.test
192.168.56.56  another.test
```

添加站点后，从Homestead目录执行`vagrant reload --provision`终端命令。

<a name="site-types"></a>
#### 站点类型

Homestead支持多种“类型”的站点，使您可以轻松运行不基于Laravel的项目。例如，我们可以使用`statamic`站点类型轻松地将Statamic应用程序添加到Homestead：

```yaml
sites:
    - map: statamic.test
      to: /home/vagrant/my-symfony-project/web
      type: "statamic"
```

可用的站点类型有：`apache`、`apache-proxy`、`apigility`、`expressive`、`laravel`（默认）、`proxy`（对于 nginx）、`silverstripe`、`statamic`、`symfony2`、`symfony4`和`zf`。

<a name="site-parameters"></a>
#### 站点参数

您可以通过`params`站点指令向您的站点添加额外的 Nginx `fastcgi_param`值：

```yaml
sites:
    - map: homestead.test
      to: /home/vagrant/project1/public
      params:
          - key: FOO
            value: BAR
```

<a name="environment-variables"></a>
### 环境变量

您可以通过将全局环境变量添加到`Homestead.yaml`文件来定义它们：

```yaml
variables:
    - key: APP_ENV
      value: local
    - key: FOO
      value: bar
```

更新`Homestead.yaml`文件后，务必执行`vagrant reload --provision`命令重新配置机器。这将更新所有已安装的PHP版本的PHP-FPM 配置，并更新`vagrant`用户的环境。

<a name="ports"></a>
### 港口

默认情况下，以下端口会转发到您的Homestead环境：

<div class="content-list" markdown="1">

- **HTTP:** 8000 → 转发至 80
- **HTTPS：** 44300 → 转发至 443

</div>

<a name="forwarding-additional-ports"></a>
#### 转发附加端口

如果您愿意，您可以通过在`Homestead.yaml`文件中定义`ports`配置条目将其他端口转发到 Vagrant 框。更新`Homestead.yaml`文件后，请务必通过执行`vagrant reload --provision`命令重新配置机器：

```yaml
ports:
    - send: 50000
      to: 5000
    - send: 7777
      to: 777
      protocol: udp
```

下面是您可能希望从主机映射到 Vagrant 盒子的附加Homestead服务端口的列表：

<div class="content-list" markdown="1">

- **SSH：** 2222 → 至 22
- **ngrok 用户界面：** 4040 → 至 4040
- **MySQL：** 33060 → 至 3306
- **PostgreSQL：** 54320 → 至 5432
- **MongoDB：** 27017 → 至 27017
- **邮局：** 8025 → 至 8025
- **迷你：** 9600 → 至 9600

</div>

<a name="php-versions"></a>
### PHP 版本

Homestead支持在同一虚拟机上运行PHP的多个版本。您可以在`Homestead.yaml`文件中指定给定站点使用哪个版本的PHP。可用的PHP个版本为：“5.6”、“7.0”、“7.1”、“7.2”、“7.3”、“7.4”、“8.0”、“8.1”、“8.2”和“8.3”（默认）：

```yaml
sites:
    - map: homestead.test
      to: /home/vagrant/project1/public
      php: "7.1"
```

[在您的Homestead虚拟机中](#connecting-via-ssh)，您可以通过 CLI 使用任何支持的PHP版本：

```shell
php5.6 artisan list
php7.0 artisan list
php7.1 artisan list
php7.2 artisan list
php7.3 artisan list
php7.4 artisan list
php8.0 artisan list
php8.1 artisan list
php8.2 artisan list
php8.3 artisan list
```

您可以通过从Homestead虚拟机中发出以下命令来更改 CLI 使用的默认版本PHP：

```shell
php56
php70
php71
php72
php73
php74
php80
php81
php82
php83
```

<a name="connecting-to-databases"></a>
### 连接到数据库

MySQL 和 PostgreSQL 均配置了开箱即用的`homestead`数据库。要从主机的数据库客户端连接到 MySQL 或 PostgreSQL 数据库，您应该连接到端口`33060`（MySQL）或`54320`（PostgreSQL）上的`127.0.0.1`。两个数据库的用户名和密码都是`homestead`/`secret`。

> [!WARNING]
> 从主机连接到数据库时，您应该只使用这些非标准端口。由于Laravel在虚拟机内运行，因此您将在Laravel应用程序的`database`配置文件中使用默认的 3306 和 5432 端口。

<a name="database-backups"></a>
### 数据库备份

Homestead可以在你的Homestead虚拟机被破坏时自动备份你的数据库。要使用此功能，您必须使用 Vagrant 2.1.0 或更高版本。或者，如果您使用的是旧版本的 Vagrant，则必须安装`vagrant-triggers`插件。要启用自动数据库备份，请将以下行添加到您的`Homestead.yaml`文件中：

```yaml
backup: true
```

配置完成后，执行`vagrant destroy`命令时，Homestead会将您的数据库导出到`.backup/mysql_backup`和`.backup/postgres_backup`目录。这些目录可以在您安装Homestead的文件夹中找到，或者如果您使用[每个项目安装](#per-project-installation)方法，则可以在项目的根目录中找到。

<a name="configuring-cron-schedules"></a>
### 配置 Cron 计划

Laravel通过安排单个`schedule:run` Artisan命令每分钟运行，为[安排 cron 任务](/docs/{{version}}/scheduling)提供了一种便捷的方式。 `schedule:run`命令将检查`routes/console.php`文件中定义的任务计划，以确定要运行哪些计划任务。

如果您希望对Homestead站点运行`schedule:run`命令，则可以在定义站点时将`schedule`选项设置为`true`：

```yaml
sites:
    - map: homestead.test
      to: /home/vagrant/project1/public
      schedule: true
```

该站点的 cron 任务将定义在Homestead虚拟机的`/etc/cron.d`目录中。

<a name="configuring-mailpit"></a>
### 配置邮坑

[Mailpit](https://github.com/axllent/mailpit)允许您拦截外发电子邮件并进行检查，而无需实际将邮件发送给收件人。首先，更新应用程序的`.env`文件以使用以下邮件设置：

```ini
MAIL_MAILER=smtp
MAIL_HOST=localhost
MAIL_PORT=1025
MAIL_USERNAME=null
MAIL_PASSWORD=null
MAIL_ENCRYPTION=null
```

Mailpit 配置完成后，您可以通过`http://localhost:8025`访问 Mailpit 仪表板。

<a name="configuring-minio"></a>
### 配置Minio

[米尼奥](https://github.com/minio/minio)是一个开源对象存储服务器，具有与Amazon S3兼容的API。要安装 Minio，请在[特点](#installing-optional-features)部分中使用以下配置选项更新`Homestead.yaml`文件：

    minio: true

默认情况下，Minio 在端口 9600 上可用。您可以通过访问`http://localhost:9600`访问 Minio 控制面板。默认访问密钥为`homestead`，默认秘密密钥为`secretkey`。访问Minio时，应始终使用区域`us-east-1`。

为了使用Minio，请确保您的`.env`文件具有以下选项：

```ini
AWS_USE_PATH_STYLE_ENDPOINT=true
AWS_ENDPOINT=http://localhost:9600
AWS_ACCESS_KEY_ID=homestead
AWS_SECRET_ACCESS_KEY=secretkey
AWS_DEFAULT_REGION=us-east-1
```

要配置 Minio 支持的“S3”存储桶，请将`buckets`指令添加到您的`Homestead.yaml`文件中。定义好你的bucket后，你应该在终端中执行`vagrant reload --provision`命令：

```yaml
buckets:
    - name: your-bucket
      policy: public
    - name: your-private-bucket
      policy: none
```

支持的`policy`值包括：`none`、`download`、`upload`、`public`。

<a name="laravel-dusk"></a>
### Laravel Dusk

为了在Homestead内运行[Laravel Dusk](/docs/{{version}}/dusk)测试，您应该在Homestead配置中启用[网络驱动程序功能](#installing-optional-features)：

```yaml
features:
    - webdriver: true
```

启用`webdriver`功能后，您应该在终端中执行`vagrant reload --provision`命令。

<a name="sharing-your-environment"></a>
### 共享您的环境

有时您可能希望与同事或客户分享您当前正在做的工作。 Vagrant 通过`vagrant share`命令对此有内置支持；但是，如果您在`Homestead.yaml`文件中配置了多个站点，则这将不起作用。

为了解决这个问题，Homestead包含了自己的`share`命令。首先，通过`vagrant ssh` [通过 SSH 连接到您的Homestead虚拟机](#connecting-via-ssh)并执行`share homestead.test`命令。此命令将共享`Homestead.yaml`配置文件中的`homestead.test`站点。您可以用任何其他配置的站点替换`homestead.test`：

```shell
share homestead.test
```

运行该命令后，您将看到一个 Ngrok 屏幕，其中包含活动日志和共享站点的可公开访问的 URL。如果您想指定自定义区域、子域或其他 Ngrok 运行时选项，您可以将它们添加到您的`share`命令中：

```shell
share homestead.test -region=eu -subdomain=laravel
```

如果您需要通过 HTTPS 而不是 HTTP 共享内容，使用`sshare`命令而不是`share`即可实现。

> [!WARNING]
> 请记住，Vagrant 本质上是不安全的，当运行`share`命令时，您正在将虚拟机暴露在互联网上。

<a name="debugging-and-profiling"></a>
## 调试和分析

<a name="debugging-web-requests"></a>
### 使用 Xdebug 调试 Web 请求

Homestead包括对使用[调试工具](https://xdebug.org)进行单步调试的支持。例如，您可以在浏览器中访问一个页面，PHP将连接到您的IDE以允许检查和修改正在运行的代码。

默认情况下，Xdebug 已经运行并准备好接受连接。如果您需要在 CLI 上启用 Xdebug，请在Homestead虚拟机中执行`sudo phpenmod xdebug`命令。接下来，按照 IDE 的说明启用调试。最后，配置您的浏览器以使用扩展程序或[小书签](https://www.jetbrains.com/phpstorm/marklets/)触发 Xdebug。

> [!WARNING]
> Xdebug 导致PHP运行速度明显变慢。要禁用 Xdebug，请在Homestead虚拟机中运行`sudo phpdismod xdebug`并重新启动 FPM 服务。

<a name="autostarting-xdebug"></a>
#### 自动启动Xdebug

在调试向 Web 服务器发出请求的功能测试时，自动启动调试比修改测试以通过自定义标头或 cookie 来触发调试更容易。要强制Xdebug自动启动，请修改Homestead虚拟机内的`/etc/php/7.x/fpm/conf.d/20-xdebug.ini`文件并添加以下配置：

```ini
; If Homestead.yaml contains a different subnet for the IP address, this address may be different...
xdebug.client_host = 192.168.10.1
xdebug.mode = debug
xdebug.start_with_request = yes
```

<a name="debugging-cli-applications"></a>
### 调试 CLI 应用程序

要调试PHPCLI应用程序，请在Homestead虚拟机中使用`xphp`shell别名：

```shell
xphp /path/to/script
```

<a name="profiling-applications-with-blackfire"></a>
### 使用 Blackfire 分析应用程序

[黑火](https://blackfire.io/docs/introduction)是一项用于分析 Web 请求和 CLI 应用程序的服务。它提供了一个交互式用户界面，可以在调用图和时间线中显示配置文件数据。它专为开发、登台和生产而设计，最终用户无需承担任何费用。此外，Blackfire 还提供代码和`php.ini`配置设置的性能、质量和安全检查。

[黑火玩家](https://blackfire.io/docs/player/index)是一个开源的网络爬行、网络测试和网络抓取应用程序，可以与 Blackfire 联合使用来编写分析场景的脚本。

要启用 Blackfire，请使用Homestead配置文件中的“功能”设置：

```yaml
features:
    - blackfire:
        server_id: "server_id"
        server_token: "server_value"
        client_id: "client_id"
        client_token: "client_value"
```

Blackfire 服务器凭据和客户端凭据[需要 Blackfire 帐户](https://blackfire.io/signup)。 Blackfire 提供了各种分析应用程序的选项，包括 CLI 工具和浏览器扩展。请[查看 Blackfire 文档以获取更多详细信息](https://blackfire.io/docs/php/integrations/laravel/index)。

<a name="network-interfaces"></a>
## 网络接口

`Homestead.yaml`文件的`networks`属性为Homestead虚拟机配置网络接口。您可以根据需要配置任意多个接口：

```yaml
networks:
    - type: "private_network"
      ip: "192.168.10.20"
```

要启用[桥接的](https://developer.hashicorp.com/vagrant/docs/networking/public_network)接口，请为网络配置`bridge`设置并将网络类型更改为`public_network`：

```yaml
networks:
    - type: "public_network"
      ip: "192.168.10.20"
      bridge: "en1: Wi-Fi (AirPort)"
```

要启用[DHCP](https://developer.hashicorp.com/vagrant/docs/networking/public_network#dhcp)，只需从配置中删除`ip`选项即可：

```yaml
networks:
    - type: "public_network"
      bridge: "en1: Wi-Fi (AirPort)"
```

要更新网络使用的设备，您可以在网络配置中添加`dev`选项。默认`dev`值为`eth0`：

```yaml
networks:
    - type: "public_network"
      ip: "192.168.10.20"
      bridge: "en1: Wi-Fi (AirPort)"
      dev: "enp2s0"
```

<a name="extending-homestead"></a>
## 延长Homestead

您可以使用Homestead目录根目录中的`after.sh`脚本来扩展Homestead。在此文件中，您可以添加正确配置和自定义虚拟机所需的任何 shell 命令。

当自定义Homestead时，Ubuntu可能会询问您是否要保留软件包的原始配置或使用新的配置文件覆盖它。为了避免这种情况，您应该在安装软件包时使用以下命令，以避免覆盖Homestead之前编写的任何配置：

```shell
sudo apt-get -y \
    -o Dpkg::Options::="--force-confdef" \
    -o Dpkg::Options::="--force-confold" \
    install package-name
```

<a name="user-customizations"></a>
### 用户定制

当您的团队使用Homestead时，您可能需要调整Homestead以更好地适应您的个人发展风格。为此，您可以在Homestead目录（包含`Homestead.yaml`文件的同一目录）的根目录中创建`user-customizations.sh`文件。在此文件中，您可以进行任何您想要的自定义；然而，`user-customizations.sh`不应该受到版本控制。

<a name="provider-specific-settings"></a>
## 提供商特定设置

<a name="provider-specific-virtualbox"></a>
### 虚拟盒子

<a name="natdnshostresolver"></a>
#### `natdnshostresolver`

默认情况下，Homestead将`natdnshostresolver`设置配置为`on`。这允许Homestead使用您的主机操作系统的 DNS 设置。如果您想覆盖此行为，请将以下配置选项添加到您的`Homestead.yaml`文件中：

```yaml
provider: virtualbox
natdnshostresolver: 'off'
```
