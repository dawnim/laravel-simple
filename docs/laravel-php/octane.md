# Octane

- [简介](#introduction)
- [安装](#installation)
- [服务器先决条件](#server-prerequisites)
    - [弗兰肯PHP](#frankenphp)
    - [走鹃](#roadrunner)
    - [斯沃尔](#swoole)
- [为您的应用程序提供服务](#serving-your-application)
    - [通过 HTTPS 为您的应用程序提供服务](#serving-your-application-via-https)
    - [通过 Nginx 为您的应用程序提供服务](#serving-your-application-via-nginx)
    - [监视文件更改](#watching-for-file-changes)
    - [指定工作进程数量](#specifying-the-worker-count)
    - [指定最大请求计数](#specifying-the-max-request-count)
    - [指定最大执行时间](#specifying-the-max-execution-time)
    - [重新装载工作进程](#reloading-the-workers)
    - [停止服务器](#stopping-the-server)
- [依赖注入和 Octane](#dependency-injection-and-octane)
    - [容器注入](#container-injection)
    - [请求注入](#request-injection)
    - [配置存储库注入](#configuration-repository-injection)
- [管理内存泄漏](#managing-memory-leaks)
- [并发任务](#concurrent-tasks)
- [刻度和间隔](#ticks-and-intervals)
- [辛烷缓存](#the-octane-cache)
    - [缓存间隔](#cache-intervals)
- [数据表](#tables)

<a name="introduction"></a>
## 简介

[Laravel 辛烷值](https://github.com/laravel/octane)通过使用高性能应用程序服务器（包括[弗兰肯PHP](https://frankenphp.dev/)、[打开Swoole](https://openswoole.com/)、[斯沃尔](https://github.com/swoole/swoole-src)和[走鹃](https://roadrunner.dev)）为您的应用程序提供服务，从而增强您的应用程序的性能。 Octane 会启动您的应用程序一次，将其保存在内存中，然后以超音速的速度为其提供请求。

<a name="installation"></a>
## 安装

Octane 可以通过Composer包管理器安装：

```shell
composer require laravel/octane
```

安装Octane后，您可以执行`octane:install` Artisan命令，该命令会将Octane的配置文件安装到您的应用程序中：

```shell
php artisan octane:install
```

<a name="server-prerequisites"></a>
## 服务器先决条件

<a name="frankenphp"></a>
### 弗兰肯PHP

[弗兰肯PHP](https://frankenphp.dev)是一个PHP应用程序服务器，用 Go 编写，支持早期提示、Brotli 和 Zstandard 压缩等现代 Web 功能。当您安装 Octane 并选择 FrankenPHP 作为您的服务器时，Octane 将自动为您下载并安装 FrankenPHP 二进制文件。

> [!WARNING]
> FrankenPHP 静态二进制文件包含其自己的PHP副本，因此更新系统的PHP安装不会更新 Octane 使用的PHP版本。您可以使用`./frankenphp version`命令查看捆绑的PHP版本。要应用PHP个安全更新，请从项目根目录中删除`frankenphp`个二进制文件，然后运行`php artisan octane:install --server=frankenphp` Artisan命令下载最新版本，然后重新启动 Octane。如果 FrankenPHP 是在系统范围内安装的，请使用您安装时使用的方法进行更新。

<a name="frankenphp-via-laravel-sail"></a>
#### FrankenPHP 来自 Laravel Sail

如果您打算使用[Laravel Sail](/docs/{{version}}/sail)开发您的应用程序，您应该运行以下命令来安装 Octane 和 FrankenPHP：

```shell
./vendor/bin/sail up

./vendor/bin/sail composer require laravel/octane
```

接下来，您应该使用`octane:install` Artisan命令来安装FrankenPHP二进制文件：

```shell
./vendor/bin/sail artisan octane:install --server=frankenphp
```

最后，在应用程序的`docker-compose.yml`文件中的`laravel.test`服务定义中添加`SUPERVISOR_PHP_COMMAND`环境变量。此环境变量将包含Sail将用于使用 Octane 而不是PHP开发服务器为您的应用程序提供服务的命令：

```yaml
services:
  laravel.test:
    environment:
      SUPERVISOR_PHP_COMMAND: "/usr/bin/php -d variables_order=EGPCS /var/www/html/artisan octane:start --server=frankenphp --host=0.0.0.0 --admin-port=2019 --port='${APP_PORT:-80}'" # [tl! add]
      XDG_CONFIG_HOME:  /var/www/html/config # [tl! add]
      XDG_DATA_HOME:  /var/www/html/data # [tl! add]
```

要启用 HTTPS、HTTP/2 和 HTTP/3，请应用以下修改：

```yaml
services:
  laravel.test:
    ports:
        - '${APP_PORT:-80}:80'
        - '${VITE_PORT:-5173}:${VITE_PORT:-5173}'
        - '443:443' # [tl! add]
        - '443:443/udp' # [tl! add]
    environment:
      SUPERVISOR_PHP_COMMAND: "/usr/bin/php -d variables_order=EGPCS /var/www/html/artisan octane:start --host=localhost --port=443 --admin-port=2019 --https" # [tl! add]
      XDG_CONFIG_HOME:  /var/www/html/config # [tl! add]
      XDG_DATA_HOME:  /var/www/html/data # [tl! add]
```

通常，您应该通过`https://localhost`访问您的 FrankenPHP Sail应用程序，因为使用`https://127.0.0.1`需要额外的配置，并且是[气馁的](https://frankenphp.dev/docs/known-issues/#using-https127001-with-docker)。

<a name="frankenphp-via-docker"></a>
#### 通过 Docker 实现 FrankenPHP

使用 FrankenPHP 的官方 Docker 镜像可以提供改进的性能，并可以使用 FrankenPHP 静态安装中未包含的其他扩展。此外，官方 Docker 镜像还支持在其本身不支持的平台（例如 Windows）上运行 FrankenPHP。 FrankenPHP 的官方 Docker 镜像适用于本地开发和生产使用。

您可以使用以下 Dockerfile 作为容器化由 FrankenPHP 驱动的Laravel应用程序的起点：

```dockerfile
FROM dunglas/frankenphp

RUN install-php-extensions \
    pcntl
    # Add other PHP extensions here...

COPY . /app

ENTRYPOINT ["php", "artisan", "octane:frankenphp"]
```

然后，在开发过程中，您可以使用以下 Docker Compose 文件来运行您的应用程序：

```yaml
# compose.yaml
services:
  frankenphp:
    build:
      context: .
    entrypoint: php artisan octane:frankenphp --workers=1 --max-requests=1
    ports:
      - "8000:8000"
    volumes:
      - .:/app
```

如果将`--log-level`选项显式传递给`php artisan octane:start`命令，Octane 将使用 FrankenPHP 的本机记录器，并且除非进行不同配置，否则将生成结构化 JSON 日志。

关于使用 Docker 运行 FrankenPHP 的更多信息，您可以参考[FrankenPHP 官方文档](https://frankenphp.dev/docs/docker/)。

<a name="frankenphp-caddyfile"></a>
#### 自定义 Caddyfile 配置

使用 FrankenPHP 时，您可以在启动 Octane 时使用`--caddyfile`选项指定自定义 Caddyfile：

```shell
php artisan octane:start --server=frankenphp --caddyfile=/path/to/your/Caddyfile
```

这允许您在默认设置之外自定义 FrankenPHP 的配置，例如添加自定义中间件、配置高级路由或设置自定义指令。有关 Caddyfile 语法和配置选项的更多信息，您可以查阅[官方 Caddy 文档](https://caddyserver.com/docs/caddyfile)。

<a name="roadrunner"></a>
### 走鹃

[走鹃](https://roadrunner.dev)由使用 Go 构建的 RoadRunner 二进制文件提供支持。第一次启动基于 RoadRunner 的 Octane 服务器时，Octane 会为您下载并安装 RoadRunner 二进制文件。

<a name="roadrunner-via-laravel-sail"></a>
#### RoadRunner 经由 Laravel Sail

如果您打算使用[Laravel Sail](/docs/{{version}}/sail)来开发您的应用程序，您应该运行以下命令来安装 Octane 和 RoadRunner：

```shell
./vendor/bin/sail up

./vendor/bin/sail composer require laravel/octane spiral/roadrunner-cli spiral/roadrunner-http
```

接下来，您应该启动Sailshell并使用`rr`可执行文件来检索RoadRunner二进制文件的最新基于Linux的版本：

```shell
./vendor/bin/sail shell

# Within the Sail shell...
./vendor/bin/rr get-binary
```

然后，在应用程序的`docker-compose.yml`文件中的`laravel.test`服务定义中添加`SUPERVISOR_PHP_COMMAND`环境变量。此环境变量将包含Sail将用于使用 Octane 而不是PHP开发服务器为您的应用程序提供服务的命令：

```yaml
services:
  laravel.test:
    environment:
      SUPERVISOR_PHP_COMMAND: "/usr/bin/php -d variables_order=EGPCS /var/www/html/artisan octane:start --server=roadrunner --host=0.0.0.0 --rpc-port=6001 --port='${APP_PORT:-80}'" # [tl! add]
```

最后，确保`rr`二进制文件可执行并构建您的Sail图像：

```shell
chmod +x ./rr

./vendor/bin/sail build --no-cache
```

<a name="swoole"></a>
### 斯沃尔

如果您打算使用 Swoole 应用服务器来为您的LaravelOctane 应用程序提供服务，则必须安装 Swoole PHP扩展。通常，这可以通过 PECL 完成：

```shell
pecl install swoole
```

<a name="openswoole"></a>
#### 打开Swoole

如果您想使用 Open Swoole 应用服务器来服务您的LaravelOctane 应用程序，则必须安装 Open Swoole PHP扩展。通常，这可以通过 PECL 完成：

```shell
pecl install openswoole
```

将LaravelOctane 与 Open Swoole 结合使用，可以获得 Swoole 提供的相同功能，例如并发任务、刻度和间隔。

<a name="swoole-via-laravel-sail"></a>
#### Swoole 通过Laravel Sail

> [!WARNING]
> 在通过Sail提供 Octane 应用程序之前，请确保您拥有最新版本的Laravel Sail并在应用程序的根目录中执行`./vendor/bin/sail build --no-cache`。

或者，您可以使用[Laravel Sail](/docs/{{version}}/sail)（针对Laravel的官方基于 Docker 的开发环境）来开发基于 Swoole 的 Octane 应用程序。 Laravel Sail默认包含Swoole扩展。不过，您仍需要调整Sail使用的`docker-compose.yml`文件。

首先，将`SUPERVISOR_PHP_COMMAND`环境变量添加到应用程序的`docker-compose.yml`文件中的`laravel.test`服务定义中。此环境变量将包含Sail将用于使用 Octane 而不是PHP开发服务器为您的应用程序提供服务的命令：

```yaml
services:
  laravel.test:
    environment:
      SUPERVISOR_PHP_COMMAND: "/usr/bin/php -d variables_order=EGPCS /var/www/html/artisan octane:start --server=swoole --host=0.0.0.0 --port='${APP_PORT:-80}'" # [tl! add]
```

最后，构建你的Sail图像：

```shell
./vendor/bin/sail build --no-cache
```

<a name="swoole-configuration"></a>
#### Swoole配置

Swoole 支持一些额外的配置选项，如果需要，您可以将它们添加到您的`octane`配置文件中。因为它们很少需要修改，所以这些选项不包含在默认配置文件中：

```php
'swoole' => [
    'options' => [
        'log_file' => storage_path('logs/swoole_http.log'),
        'package_max_length' => 10 * 1024 * 1024,
    ],
],
```

<a name="serving-your-application"></a>
## 为您的应用程序提供服务

Octane服务器可以通过`octane:start` Artisan命令启动。默认情况下，该命令将使用应用程序的`octane`配置文件的`server`配置选项指定的服务器：

```shell
php artisan octane:start
```

默认情况下，Octane 会在端口 8000 上启动服务器，因此您可以通过`http://localhost:8000`在网络浏览器中访问您的应用程序。

<a name="keeping-octane-running-in-production"></a>
#### 保持 Octane 在生产中运行

如果您要将 Octane 应用程序部署到生产环境，则应使用进程监视器（例如 Supervisor）来确保 Octane 服务器保持运行。 Octane 的示例 Supervisor 配置文件可能如下所示：

```ini
[program:octane]
process_name=%(program_name)s_%(process_num)02d
command=php /home/forge/example.com/artisan octane:start --server=frankenphp --host=127.0.0.1 --port=8000
autostart=true
autorestart=true
user=forge
redirect_stderr=true
stdout_logfile=/home/forge/example.com/storage/logs/octane.log
stopwaitsecs=3600
```

<a name="serving-your-application-via-https"></a>
### 通过 HTTPS 为您的应用程序提供服务

默认情况下，通过 Octane 运行的应用程序会生成前缀为`http://`的链接。当通过 HTTPS 为您的应用程序提供服务时，您的应用程序的`config/octane.php`配置文件中使用的`OCTANE_HTTPS`环境变量可以设置为`true`。当该配置值设置为`true`时，Octane 将指示Laravel为所有生成的链接添加前缀`https://`：

```php
'https' => env('OCTANE_HTTPS', false),
```

<a name="serving-your-application-via-nginx"></a>
### 通过 Nginx 为您的应用程序提供服务

> [!NOTE]
> 如果您还没有准备好管理自己的服务器配置，或者不愿意配置运行强大的LaravelOctane 应用程序所需的所有各种服务，请查看[Laravel Cloud](https://cloud.laravel.com)，它提供完全托管的LaravelOctane 支持。

在生产环境中，您应该在传统 Web 服务器（例如 Nginx 或 Apache）后面提供 Octane 应用程序。这样做将允许 Web 服务器为您的静态资源（例如图像和样式表）提供服务，并管理您的 SSL 证书终止。

在下面的 Nginx 配置示例中，Nginx 将向在端口 8000 上运行的 Octane 服务器提供站点的静态资源和代理请求：

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 80;
    listen [::]:80;
    server_name domain.com;
    server_tokens off;
    root /home/forge/domain.com/public;

    index index.php;

    charset utf-8;

    location /index.php {
        try_files /not_exists @octane;
    }

    location / {
        try_files $uri $uri/ @octane;
    }

    location = /favicon.ico { access_log off; log_not_found off; }
    location = /robots.txt  { access_log off; log_not_found off; }

    access_log off;
    error_log  /var/log/nginx/domain.com-error.log error;

    error_page 404 /index.php;

    location @octane {
        set $suffix "";

        if ($uri = /index.php) {
            set $suffix ?$query_string;
        }

        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header Scheme $scheme;
        proxy_set_header SERVER_PORT $server_port;
        proxy_set_header REMOTE_ADDR $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;

        proxy_pass http://127.0.0.1:8000$suffix;
    }
}
```

<a name="watching-for-file-changes"></a>
### 监视文件更改

由于 Octane 服务器启动时您的应用程序会加载到内存中，因此当您刷新浏览器时，对应用程序文件的任何更改都不会反映出来。例如，添加到`routes/web.php`文件中的路由定义只有在服务器重新启动后才会反映出来。为了方便起见，您可以使用`--watch`标志来指示 Octane 在应用程序中发生任何文件更改时自动重新启动服务器：

```shell
php artisan octane:start --watch
```

在使用此功能之前，您应该确保您的本地开发环境中安装了[节点](https://nodejs.org)。另外，您应该在项目中安装[乔基达尔](https://github.com/paulmillr/chokidar)文件监视库：

```shell
npm install --save-dev chokidar
```

您可以使用应用程序的`config/octane.php`配置文件中的`watch`配置选项来配置要监视的目录和文件。

<a name="specifying-the-worker-count"></a>
### 指定工作进程数量

默认情况下，Octane 将为您的计算机提供的每个 CPU 核心启动一个应用程序请求工作线程。然后，这些工作进程将用于在传入的 HTTP 请求进入您的应用程序时为其提供服务。您可以在调用`octane:start`命令时使用`--workers`选项手动指定要启动多少个worker：

```shell
php artisan octane:start --workers=4
```

如果您使用的是Swoole应用服务器，您还可以指定要启动多少个[“任务工作进程”](#concurrent-tasks)：

```shell
php artisan octane:start --workers=4 --task-workers=6
```

<a name="specifying-the-max-request-count"></a>
### 指定最大请求计数

为了帮助防止杂散内存泄漏，Octane 在处理 500 个请求后会正常重新启动任何工作程序。要调整这个数字，可以使用`--max-requests`选项：

```shell
php artisan octane:start --max-requests=250
```

<a name="specifying-the-max-execution-time"></a>
### 指定最大执行时间

默认情况下，LaravelOctane 通过应用程序`config/octane.php`配置文件中的`max_execution_time`选项设置传入请求的最大执行时间为 30 秒：

```php
'max_execution_time' => 30,
```

此设置定义传入请求在终止之前允许执行的最大秒数。将此值设置为`0`将完全禁用执行时间限制。此配置选项对于处理长时间运行的请求（例如文件上传、数据处理或对外部服务的 API 调用）的应用程序特别有用。

> [!WARNING]
> 修改`max_execution_time`配置后，必须重新启动Octane服务器才能使更改生效。

<a name="reloading-the-workers"></a>
### 重新装载工作进程

您可以使用`octane:reload`命令正常重启 Octane 服务器的应用程序工作线程。通常，这应该在部署后完成，以便将新部署的代码加载到内存中并用于服务后续请求：

```shell
php artisan octane:reload
```

<a name="stopping-the-server"></a>
### 停止服务器

您可以使用`octane:stop` Artisan命令停止Octane服务器：

```shell
php artisan octane:stop
```

<a name="checking-the-server-status"></a>
#### 检查服务器状态

您可以使用`octane:status` Artisan命令查看Octane服务器的当前状态：

```shell
php artisan octane:status
```

<a name="dependency-injection-and-octane"></a>
## 依赖注入和 Octane

由于 Octane 会启动您的应用程序一次并在处理请求时将其保留在内存中，因此在构建应用程序时应考虑一些注意事项。例如，您的应用程序服务提供者的`register`和`boot`方法只会在请求工作线程首次启动时执行一次。在后续请求中，将重用相同的应用程序实例。

鉴于此，在将应用程序服务容器或请求注入任何对象的构造函数时应特别小心。通过这样做，该对象可能会在后续请求中具有容器或请求的陈旧版本。

Octane 将自动处理在请求之间重置任何第一方框架状态。但是，Octane 并不总是知道如何重置应用程序创建的全局状态。因此，您应该了解如何以 Octane 友好的方式构建应用程序。下面，我们将讨论使用 Octane 时可能导致问题的最常见情况。

<a name="container-injection"></a>
### 容器注入

一般来说，您应该避免将应用程序服务容器或 HTTP 请求实例注入到其他对象的构造函数中。例如，以下绑定将整个应用程序服务容器注入到绑定为单例的对象中：

```php
use App\Service;
use Illuminate\Contracts\Foundation\Application;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->app->singleton(Service::class, function (Application $app) {
        return new Service($app);
    });
}
```

在此示例中，如果`Service`实例在应用程序启动过程中得到解析，则容器将被注入到服务中，并且在后续请求中，同一容器将由`Service`实例持有。对于您的特定应用程序来说，这**可能**不是问题；但是，它可能会导致容器意外丢失在启动周期稍后或通过后续请求添加的绑定。

作为解决方法，您可以停止将绑定注册为单例，或者可以将容器解析器闭包注入到始终解析当前容器实例的服务中：

```php
use App\Service;
use Illuminate\Container\Container;
use Illuminate\Contracts\Foundation\Application;

$this->app->bind(Service::class, function (Application $app) {
    return new Service($app);
});

$this->app->singleton(Service::class, function () {
    return new Service(fn () => Container::getInstance());
});
```

全局`app`帮助器和`Container::getInstance()`方法将始终返回应用程序容器的最新版本。

<a name="request-injection"></a>
### 请求注入

一般来说，您应该避免将应用程序服务容器或 HTTP 请求实例注入到其他对象的构造函数中。例如，以下绑定将整个请求实例注入到绑定为单例的对象中：

```php
use App\Service;
use Illuminate\Contracts\Foundation\Application;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->app->singleton(Service::class, function (Application $app) {
        return new Service($app['request']);
    });
}
```

在此示例中，如果在应用程序启动过程中解析了`Service`实例，则 HTTP 请求将被注入到服务中，并且在后续请求中，相同的请求将由`Service`实例保留。因此，所有标头、输入和查询字符串数据以及所有其他请求数据都将不正确。

作为解决方法，您可以停止将绑定注册为单例，或者可以将请求解析器闭包注入到始终解析当前请求实例的服务中。或者，最推荐的方法就是在运行时将对象所需的特定请求信息传递给对象的方法之一：

```php
use App\Service;
use Illuminate\Contracts\Foundation\Application;

$this->app->bind(Service::class, function (Application $app) {
    return new Service($app['request']);
});

$this->app->singleton(Service::class, function (Application $app) {
    return new Service(fn () => $app['request']);
});

// Or...

$service->method($request->input('name'));
```

全局`request`助手将始终返回应用程序当前正在处理的请求，因此可以在您的应用程序中安全使用。

> [!NOTE]
> 在控制器方法和路由闭包上键入提示`Illuminate\Http\Request`实例是可以接受的。

<a name="configuration-repository-injection"></a>
### 配置存储库注入

一般来说，您应该避免将配置存储库实例注入到其他对象的构造函数中。例如，以下绑定将配置存储库注入到绑定为单例的对象中：

```php
use App\Service;
use Illuminate\Contracts\Foundation\Application;

/**
 * Register any application services.
 */
public function register(): void
{
    $this->app->singleton(Service::class, function (Application $app) {
        return new Service($app->make('config'));
    });
}
```

在此示例中，如果配置值在请求之间发生更改，则该服务将无法访问新值，因为它取决于原始存储库实例。

作为解决方法，您可以停止将绑定注册为单例，或者可以将配置存储库解析器闭包注入到类中：

```php
use App\Service;
use Illuminate\Container\Container;
use Illuminate\Contracts\Foundation\Application;

$this->app->bind(Service::class, function (Application $app) {
    return new Service($app->make('config'));
});

$this->app->singleton(Service::class, function () {
    return new Service(fn () => Container::getInstance()->make('config'));
});
```

全局`config`将始终返回配置存储库的最新版本，因此可以在您的应用程序中安全使用。

<a name="managing-memory-leaks"></a>
### 管理内存泄漏

请记住，Octane 在请求之间将您的应用程序保留在内存中；因此，向静态维护的数组添加数据将导致内存泄漏。例如，以下控制器存在内存泄漏，因为对应用程序的每个请求都会不断向静态`$data`数组添加数据：

```php
use App\Service;
use Illuminate\Http\Request;
use Illuminate\Support\Str;

/**
 * Handle an incoming request.
 */
public function index(Request $request): array
{
    Service::$data[] = Str::random(10);

    return [
        // ...
    ];
}
```

在构建应用程序时，您应该特别注意避免造成这些类型的内存泄漏。建议您在本地开发期间监视应用程序的内存使用情况，以确保不会在应用程序中引入新的内存泄漏。

<a name="concurrent-tasks"></a>
## 并发任务

> [!WARNING]
> 该功能需要[斯沃尔](#swoole)。

使用 Swoole 时，您可以通过轻量级后台任务并发执行操作。您可以使用 Octane 的`concurrently`方法来完成此操作。您可以将此方法与PHP数组解构结合起来以检索每个操作的结果：

```php
use App\Models\User;
use App\Models\Server;
use Laravel\Octane\Facades\Octane;

[$users, $servers] = Octane::concurrently([
    fn () => User::all(),
    fn () => Server::all(),
]);
```

Octane 处理的并发任务利用 Swoole 的“任务工作进程”，并在与传入请求完全不同的进程中执行。可用于处理并发任务的worker数量由`octane:start`命令上的`--task-workers`指令决定：

```shell
php artisan octane:start --workers=4 --task-workers=6
```

在调用`concurrently`方法时，由于 Swoole 任务系统的限制，您不应提供超过 1024 个任务。

<a name="ticks-and-intervals"></a>
## 刻度和间隔

> [!WARNING]
> 该功能需要[斯沃尔](#swoole)。

使用 Swoole 时，您可以注册“tick”操作，该操作将每隔指定的秒数执行一次。您可以通过`tick`方法注册“tick”回调。提供给`tick`方法的第一个参数应该是代表股票代码名称的字符串。第二个参数应该是一个将在指定时间间隔调用的可调用函数。

在此示例中，我们将注册一个闭包，每 10 秒调用一次。通常，`tick`方法应该在应用程序服务提供商之一的`boot`方法中调用：

```php
Octane::tick('simple-ticker', fn () => ray('Ticking...'))
    ->seconds(10);
```

使用`immediate`方法，您可以指示Octane在Octane服务器首次启动时立即调用tick回调，此后每隔N秒调用一次：

```php
Octane::tick('simple-ticker', fn () => ray('Ticking...'))
    ->seconds(10)
    ->immediate();
```

<a name="the-octane-cache"></a>
## 辛烷缓存

> [!WARNING]
> 该功能需要[斯沃尔](#swoole)。

使用 Swoole 时，您可以利用 Octane 缓存驱动程序，它提供高达每秒 200 万次操作的读写速度。因此，对于需要从缓存层获得极高读/写速度的应用程序来说，此缓存驱动程序是一个绝佳的选择。

该缓存驱动由[Swoole 表](https://www.swoole.co.uk/docs/modules/swoole-table)供电。存储在缓存中的所有数据可供服务器上的所有工作进程使用。但是，当服务器重新启动时，缓存的数据将被刷新：

```php
Cache::store('octane')->put('framework', 'Laravel', 30);
```

> [!NOTE]
> Octane 缓存中允许的最大条目数可以在应用程序的`octane`配置文件中定义。

<a name="cache-intervals"></a>
### 缓存间隔

除了Laravel的缓存系统提供的典型方法外，Octane 缓存驱动程序还具有基于间隔的缓存。这些缓存会按照指定的时间间隔自动刷新，并且应该在您的应用程序服务提供商之一的`boot`方法中注册。例如，以下缓存将每五秒刷新一次：

```php
use Illuminate\Support\Str;

Cache::store('octane')->interval('random', function () {
    return Str::random(10);
}, seconds: 5);
```

<a name="tables"></a>
## 数据表

> [!WARNING]
> 该功能需要[斯沃尔](#swoole)。

使用Swoole时，你可以任意定义并交互[Swoole 表](https://www.swoole.co.uk/docs/modules/swoole-table)。 Swoole 表提供了极高的性能吞吐量，并且这些表中的数据可以被服务器上的所有工作进程访问。但是，当服务器重新启动时，其中的数据将会丢失。

表应该在应用程序的`octane`配置文件的`tables`配置数组中定义。已为您配置了最多允许 1000 行的示例表。字符串列的最大大小可以通过在列类型后指定列大小来配置，如下所示：

```php
'tables' => [
    'example:1000' => [
        'name' => 'string:1000',
        'votes' => 'int',
    ],
],
```

要访问表，可以使用`Octane::table`方法：

```php
use Laravel\Octane\Facades\Octane;

Octane::table('example')->set('uuid', [
    'name' => 'Nuno Maduro',
    'votes' => 1000,
]);

return Octane::table('example')->get('uuid');
```

> [!WARNING]
> Swoole 表支持的列类型有：`string`、`int`、`float`。
