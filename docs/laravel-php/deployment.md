# 部署

- [简介](#introduction)
- [服务器要求](#server-requirements)
    - [Laravel PHP 要求](#laravel-php-requirements)
- [服务器配置](#server-configuration)
    - [nginx](#nginx)
    - [弗兰肯PHP](#frankenphp)
    - [目录权限](#directory-permissions)
- [优化](#optimization)
    - [缓存配置](#optimizing-configuration-loading)
    - [缓存事件](#caching-events)
    - [缓存路由](#optimizing-route-loading)
    - [缓存视图](#optimizing-view-loading)
- [重载服务](#reloading-services)
- [调试模式](#debug-mode)
- [健康之路](#the-health-route)
- [使用Laravel云或 Forge 进行部署](#deploying-with-cloud-or-forge)

<a name="introduction"></a>
## 简介

当您准备好将Laravel应用程序部署到生产环境时，您可以执行一些重要的操作来确保您的应用程序尽可能高效地运行。在本文档中，我们将介绍一些重要的起点，以确保正确部署您的Laravel应用程序。

<a name="server-requirements"></a>
## 服务器要求

<a name="laravel-php-requirements"></a>
### Laravel PHP 要求

Laravel13需要PHP8.3或更高。您的服务器必须运行受支持的PHP版本，并具有Laravel框架所需的PHP扩展。

对于Laravel13，最低的PHP要求是：

<div class="content-list" markdown="1">

- PHP >= 8.3

</div>

Laravel还需要以下PHP扩展：

<div class="content-list" markdown="1">

- Ctype PHP 分机
- cURL PHP 扩展名
- DOM PHP 扩展名
- 文件信息 PHP 扩展名
- 筛选PHP 分机
- 哈希PHP 扩展名
- mbstring PHP 分机号
- OpenSSL PHP 扩展
- PCRE PHP 扩展
- PDOPHP分机
- 场次PHP 延期
- 分词器PHP 扩展
- XMLPHP扩展

</div>

您可以通过以下方式检查服务器上安装的PHP版本：

```shell
php -v
```

您的PHP版本必须是8.3或更高版本才能运行Laravel13。

<a name="server-configuration"></a>
## 服务器配置

<a name="nginx"></a>
### nginx

如果您要将应用程序部署到运行 Nginx 的服务器，则可以使用以下配置文件作为配置 Web 服务器的起点。最有可能的是，该文件需要根据您的服务器配置进行自定义。 **如果您需要管理服务器方面的帮助，请考虑使用完全托管的Laravel平台，例如[Laravel Cloud](https://cloud.laravel.com)。**

请确保，像下面的配置一样，您的网络服务器将所有请求定向到您应用程序的`public/index.php`文件。您永远不应该尝试将`index.php`文件移动到项目的根目录，因为从项目根目录提供应用程序会将许多敏感配置文件暴露到公共互联网：

```nginx
server {
    listen 80;
    listen [::]:80;
    server_name example.com;
    root /srv/example.com/public;

    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;

    index index.php;

    charset utf-8;

    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }

    location = /favicon.ico { access_log off; log_not_found off; }
    location = /robots.txt  { access_log off; log_not_found off; }

    error_page 404 /index.php;

    location ~ ^/index\.php(/|$) {
        fastcgi_pass unix:/var/run/php/php8.3-fpm.sock;
        fastcgi_param SCRIPT_FILENAME $realpath_root$fastcgi_script_name;
        include fastcgi_params;
        fastcgi_buffer_size 32k;
        fastcgi_buffers 8 32k;
        fastcgi_busy_buffers_size 64k;
        fastcgi_hide_header X-Powered-By;
    }

    location ~ \.php$ {
        return 404;
    }

    location ~ /\.(?!well-known).* {
        deny all;
    }
}
```

<a name="frankenphp"></a>
### 弗兰肯PHP

[弗兰肯PHP](https://frankenphp.dev/)也可用于为您的Laravel申请提供服务。 FrankenPHP 是一个用 Go 编写的现代PHP应用服务器。要使用 FrankenPHP 服务Laravel PHP应用程序，您可以简单地调用其`php-server`命令：

```shell
frankenphp php-server -r public/
```

要利用 FrankenPHP 支持的更强大的功能，例如其[Laravel 辛烷值](/docs/{{version}}/octane)集成、HTTP/3、现代压缩或将Laravel应用程序打包为独立二进制文件的能力，请参阅 FrankenPHP 的[Laravel 文档](https://frankenphp.dev/docs/laravel/)。

<a name="directory-permissions"></a>
### 目录权限

Laravel需要写入`bootstrap/cache`和`storage`目录，因此您应该确保Web服务器进程所有者有权限写入这些目录。

<a name="optimization"></a>
## 优化

将应用程序部署到生产环境时，应缓存各种文件，包括配置、事件、路由和视图。 Laravel提供了一个方便的`optimize` Artisan命令来缓存所有这些文件。通常应在应用程序部署过程中调用此命令：

```shell
php artisan optimize
```

`optimize:clear`方法可用于删除`optimize`命令生成的所有缓存文件以及默认缓存驱动中的所有键：

```shell
php artisan optimize:clear
```

在下面的文档中，我们将讨论`optimize`命令执行的每个细粒度优化命令。

<a name="optimizing-configuration-loading"></a>
### 缓存配置

将应用程序部署到生产环境时，应确保在部署过程中运行`config:cache` Artisan命令：

```shell
php artisan config:cache
```

该命令会将Laravel的所有配置文件合并到一个缓存文件中，这大大减少了框架在加载配置值时必须访问文件系统的次数。

> [!WARNING]
> 如果您在部署过程中执行`config:cache`命令，您应该确保您只从配置文件中调用`env`函数。一旦配置被缓存，`.env`文件将不会被加载，并且对`.env`变量的`env`函数的所有调用都将返回`null`。

<a name="caching-events"></a>
### 缓存事件

您应该在部署过程中将应用程序自动发现的事件缓存到监听器映射。这可以通过在部署时调用`event:cache` Artisan命令来完成：

```shell
php artisan event:cache
```

<a name="optimizing-route-loading"></a>
### 缓存路由

如果您正在构建具有许多路由的大型应用程序，您应该确保在部署过程中运行`route:cache` Artisan命令：

```shell
php artisan route:cache
```

此命令将所有路由注册减少为缓存文件中的单个方法调用，从而在注册数百条路由时提高路由注册的性能。

<a name="optimizing-view-loading"></a>
### 缓存视图

将应用程序部署到生产环境时，应确保在部署过程中运行`view:cache` Artisan命令：

```shell
php artisan view:cache
```

此命令预编译所有Blade视图，这样它们就不会按需编译，从而提高返回视图的每个请求的性能。

<a name="reloading-services"></a>
## 重载服务

> [!NOTE]
> 当部署到[Laravel Cloud](https://cloud.laravel.com)时，不需要使用`reload`命令，因为所有服务的重新加载都是自动处理的。

部署新版本的应用程序后，任何长时间运行的服务（例如队列工作程序、Laravel Reverb或LaravelOctane）都应重新加载/重新启动以使用新代码。 Laravel提供了一个`reload` Artisan命令来终止这些服务：

```shell
php artisan reload
```

如果您不使用[Laravel Cloud](https://cloud.laravel.com)，您应该手动配置一个进程监视器，该监视器可以检测可重新加载进程何时退出并自动重新启动它们。

<a name="debug-mode"></a>
## 调试模式

`config/app.php`配置文件中的调试选项决定了实际向用户显示多少有关错误的信息。默认情况下，此选项设置为尊重`APP_DEBUG`环境变量的值，该变量存储在应用程序的`.env`文件中。

> [!WARNING]
> **在您的生产环境中，该值应始终为`false`。如果在生产中将`APP_DEBUG`变量设置为`true`，您将面临向应用程序的最终用户暴露敏感配置值的风险。**

<a name="the-health-route"></a>
## 健康之路

Laravel包含内置的健康检查路由，可用于监控您的应用程序的状态。在生产中，此路由可用于将应用程序的状态报告给正常运行时间监视器、负载均衡器或编排系统（例如 Kubernetes）。

默认情况下，健康检查路由在`/up`处提供服务，如果应用程序启动无异常，将返回 200 HTTP 响应。否则，将返回 500 HTTP 响应。您可以在应用程序的`bootstrap/app`文件中配置此路由的 URI：

```php
->withRouting(
    web: __DIR__.'/../routes/web.php',
    commands: __DIR__.'/../routes/console.php',
    health: '/up', // [tl! remove]
    health: '/status', // [tl! add]
)
```

当向此路由发出 HTTP 请求时，Laravel也会调度`Illuminate\Foundation\Events\DiagnosingHealth`事件，允许您执行与您的应用程序相关的额外健康检查。在该事件的[监听器](/docs/{{version}}/events)内，您可以检查应用程序的数据库或缓存状态。如果您检测到应用程序有问题，您可以简单地从监听器中抛出异常。

<a name="deploying-with-cloud-or-forge"></a>
## 使用Laravel云或 Forge 进行部署

<a name="laravel-cloud"></a>
#### Laravel Cloud

如果您想要一个针对Laravel进行调整的完全托管、自动扩展的部署平台，请查看[Laravel Cloud](https://cloud.laravel.com)。 Laravel云是Laravel的强大部署平台，提供托管计算、数据库、缓存和对象存储。

在云上启动您的Laravel应用程序，并爱上可扩展的简单性。 Laravel云经过Laravel的创建者的微调，可以与框架无缝协作，这样您就可以继续像以前一样编写Laravel应用程序。

<a name="laravel-forge"></a>
#### Laravel 锻造

如果您更喜欢管理自己的服务器，但不方便配置运行强大的Laravel应用程序所需的所有各种服务，[Laravel 锻造](https://forge.laravel.com)是用于Laravel应用程序的 VPS 服务器管理平台。

Laravel Forge 可以在各种基础设施提供商（例如 DigitalOcean、Linode、AWS 等）上创建服务器。此外，Forge 安装和管理构建强大的Laravel应用程序所需的所有工具，例如 Nginx、MySQL、Redis、Memcached、Beanstalk 等。
