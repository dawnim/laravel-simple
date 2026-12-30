# 数据库入门

- [简介](#introduction)
    - [配置](#configuration)
    - [读写连接](#read-and-write-connections)
    - [池化 PostgreSQL 连接](#pooled-postgresql-connections)
- [运行 SQL 查询](#running-queries)
    - [使用多个数据库连接](#using-multiple-database-connections)
    - [在 Vitess 上运行分析查询](#running-analytical-queries-on-vitess)
    - [监听查询事件](#listening-for-query-events)
    - [监控累计查询时间](#monitoring-cumulative-query-time)
- [数据库事务](#database-transactions)
- [连接到数据库 CLI](#connecting-to-the-database-cli)
- [检查您的数据库](#inspecting-your-databases)
- [监控您的数据库](#monitoring-your-databases)

<a name="introduction"></a>
## 简介

几乎每个现代 Web 应用程序都与数据库交互。 Laravel使得使用原始 SQL、[链式查询构建器](/docs/{{version}}/queries)和[Eloquent ORM](/docs/{{version}}/eloquent)在各种支持的数据库中与数据库交互变得极其简单。目前，Laravel提供了五个数据库的第一方支持：

<div class="content-list" markdown="1">

- MariaDB 10.3+ ([版本策略](https://mariadb.org/about/#maintenance-policy))
- MySQL 5.7+ ([版本策略](https://en.wikipedia.org/wiki/MySQL#Release_history))
- PostgreSQL 10.0+ ([版本策略](https://www.postgresql.org/support/versioning/))
- SQLite 3.26.0+
- SQL Server 2017+ ([版本策略](https://docs.microsoft.com/en-us/lifecycle/products/?products=sql-server))

</div>

此外，MongoDB 通过`mongodb/laravel-mongodb`包进行支持，该包由 MongoDB 官方维护。查看[Laravel MongoDB](https://www.mongodb.com/docs/drivers/php/laravel-mongodb/)文档以获取更多信息。

<a name="configuration"></a>
### 配置

Laravel数据库服务的配置位于应用程序的`config/database.php`配置文件中。在此文件中，您可以定义所有数据库连接，以及指定默认情况下应使用哪个连接。该文件中的大多数配置选项均由应用程序环境变量的值驱动。此文件中提供了大多数Laravel支持的数据库系统的示例。

Laravel附带的示例[环境配置](/docs/{{version}}/configuration#environment-configuration)默认可配合[Laravel Sail](/docs/{{version}}/sail)使用。后者提供在本机开发Laravel应用所需的 Docker 配置。你也可以按本地数据库的实际设置修改数据库配置。

<a name="sqlite-configuration"></a>
#### SQLite配置

SQLite 数据库包含在文件系统上的单个文件中。您可以在终端中使用`touch`命令创建一个新的SQLite数据库：`touch database/database.sqlite`。创建数据库后，您可以通过将数据库的绝对路径放置在`DB_DATABASE`环境变量中来轻松配置环境变量以指向该数据库：

```ini
DB_CONNECTION=sqlite
DB_DATABASE=/absolute/path/to/database.sqlite
```

默认情况下，为 SQLite 连接启用外键约束。如果你想禁用它们，你应该将`DB_FOREIGN_KEYS`环境变量设置为`false`：

```ini
DB_FOREIGN_KEYS=false
```

> [!NOTE]
> 如果您使用[Laravel 安装程序](/docs/{{version}}/installation#creating-a-laravel-project)创建Laravel应用程序并选择SQLite作为数据库，Laravel将自动创建`database/database.sqlite`文件并为您运行默认的[数据库迁移](/docs/{{version}}/migrations)。

<a name="mssql-configuration"></a>
#### 微软SQL服务器配置

要使用 Microsoft SQL Server 数据库，您应该确保安装了`sqlsrv`和`pdo_sqlsrv` PHP扩展以及它们可能需要的任何依赖项，例如 Microsoft SQL ODBC 驱动程序。

<a name="configuration-using-urls"></a>
#### 使用 URL 进行配置

通常，数据库连接使用`host`、`database`、`username`、`password`等多个配置值进行配置。每个配置值都有其自己对应的环境变量。这意味着在生产服务器上配置数据库连接信息时，您需要管理多个环境变量。

一些托管数据库提供商（例如 AWS 和 Heroku）提供单个数据库“URL”，其中在单个字符串中包含数据库的所有连接信息。示例数据库 URL 可能如下所示：

```html
mysql://root:password@127.0.0.1/forge?charset=UTF-8
```

这些 URL 通常遵循标准架构约定：

```html
driver://username:password@host:port/database?options
```

为了方便起见，Laravel支持这些 URL，作为使用多个配置选项配置数据库的替代方案。如果存在`url`（或相应的`DB_URL`环境变量）配置选项，它将用于提取数据库连接和凭据信息。

<a name="read-and-write-connections"></a>
### 读写连接

有时您可能希望将一个数据库连接用于 SELECT 语句，而将另一个数据库连接用于 INSERT、UPDATE 和 DELETE 语句。 Laravel 使这变得轻而易举，并且无论您使用原始查询、查询构建器还是Eloquent ORM，都将始终使用正确的连接。

要了解如何配置读/写连接，让我们看一下这个示例：

```php
'mysql' => [
    'driver' => 'mysql',

    'read' => [
        'host' => [
            '192.168.1.1',
            '196.168.1.2',
        ],
    ],
    'write' => [
        'host' => [
            '192.168.1.3',
        ],
    ],
    'sticky' => true,

    'port' => env('DB_PORT', '3306'),
    'database' => env('DB_DATABASE', 'laravel'),
    'username' => env('DB_USERNAME', 'root'),
    'password' => env('DB_PASSWORD', ''),
    'unix_socket' => env('DB_SOCKET', ''),
    'charset' => env('DB_CHARSET', 'utf8mb4'),
    'collation' => env('DB_COLLATION', 'utf8mb4_unicode_ci'),
    'prefix' => '',
    'prefix_indexes' => true,
    'strict' => true,
    'engine' => null,
    'options' => extension_loaded('pdo_mysql') ? array_filter([
        (PHP_VERSION_ID >= 80500 ? \Pdo\Mysql::ATTR_SSL_CA : \PDO::MYSQL_ATTR_SSL_CA) => env('MYSQL_ATTR_SSL_CA'),
    ]) : [],
],
```

请注意，配置数组中添加了三个按键：`read`、`write`和`sticky`。 `read`和`write`键的数组值包含单个键：`host`。 `read`和`write`连接的其余数据库选项将从主`mysql`配置数组中合并。

如果您想覆盖主`mysql`数组中的值，则只需将项目放置在`read`和`write`数组中。因此，在这种情况下，`192.168.1.1`将用作“读”连接的主机，而`192.168.1.3`将用作“写”连接的主机。主`mysql`数组中的数据库凭据、前缀、字符集和所有其他选项将在两个连接之间共享。当`host`配置数组中存在多个值时，将为每个请求随机选择一个数据库主机。

<a name="the-sticky-option"></a>
#### `sticky`选项

`sticky`选项是一个*可选*值，可用于允许立即读取当前请求周期内已写入数据库的记录。如果启用`sticky`选项，并且在当前请求周期内对数据库执行了“写”操作，则任何进一步的“读”操作都将使用“写”连接。这确保了在请求周期期间写入的任何数据都可以在同一请求期间立即从数据库读回。由您决定这是否是您的应用程序所需的行为。

如果您需要执行写操作而不触发后续读的粘性（例如更新任务进度或记录审计时间戳），您可以执行`withoutAffectingStickiness`方法中的操作：

```php
use Illuminate\Support\Facades\DB;

DB::withoutAffectingStickiness(function () {
    DB::table('jobs')->where('id', $jobId)->update(['started_at' => now()]);
});

// Subsequent reads will continue using the read connection...
```

<a name="preventing-stale-database-reads"></a>
#### 防止读取过时的数据库

虽然`sticky`选项仅影响当前请求，但`Illuminate\Foundation\Http\Middleware\PreventStaleDatabaseReads`中间件允许同一会话中的后续请求从写连接读取最近写入的数据。这有助于防止用户在只读副本赶上写入数据库时看到过时的数据。

要启用此行为，请将中间件附加到应用程序的`bootstrap/app.php`文件中的`web`中间件组：

```php
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Foundation\Http\Middleware\PreventStaleDatabaseReads;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->web(append: [
        PreventStaleDatabaseReads::class,
    ]);
})
```

中间件跟踪用户会话中对默认数据库连接的写入。默认情况下，写入后两秒内的请求将使用写入连接在该连接上进行读取。您可以使用中间件的`for`方法自定义此持续时间：

```php
$middleware->web(append: [
    PreventStaleDatabaseReads::for(5),
]);
```

由于该中间件依赖于会话，因此它必须在`Illuminate\Session\Middleware\StartSession`中间件之后运行。它不会影响其他会话或其他数据库连接上的读取。

<a name="using-the-write-connection-for-reads"></a>
#### 使用写入连接进行读取

如果您需要确保在执行回调时连接上的所有读取都使用写入数据库，您可以使用连接的`usingWritePdo`方法：

```php
use Illuminate\Support\Facades\DB;

$users = DB::connection()->usingWritePdo(fn ($connection) => $connection->table('users')->get());
```

这也适用于使用同一连接在回调中执行的Eloquent查询和关系查询。该方法返回回调的结果，并在回调完成时恢复连接之前的读取首选项，即使抛出异常也是如此。

<a name="pooled-postgresql-connections"></a>
### 池化 PostgreSQL 连接

许多托管 PostgreSQL 提供商通过 PgBouncer 或连接代理等服务提供事务模式连接池。这些池程序非常适合应用程序查询，但某些架构操作、迁移和维护命令需要直接数据库连接。

要在 PostgreSQL 中使用事务池化器，请照常配置池化连接，并通过`direct`配置选项提供直接连接详细信息：

```php
'pgsql' => [
    'driver' => 'pgsql',
    // ...
    'pooled' => env('DB_POOLED', false),
    'direct' => array_filter([
        'host' => env('DB_DIRECT_HOST'),
        'port' => env('DB_DIRECT_PORT'),
        'username' => env('DB_DIRECT_USERNAME'),
        'password' => env('DB_DIRECT_PASSWORD'),
        'sslmode' => env('DB_DIRECT_SSLMODE'),
    ]),
],
```

当 PostgreSQL 连接配置为池化连接时，Laravel自动为池化连接启用模拟准备。直接连接继承`direct`配置中未明确定义的任何选项，并默认使用本机准备。

Laravel自动使用直接连接进行迁移、架构转储和恢复，`db:wipe`、`db:show`和`db:table`。 `db`命令在启用池化模式并且配置了直连时，也默认使用直连；您可以通过`--pooled`选项来连接到池连接：

```shell
php artisan db --pooled
```

如果您需要在应用程序中显式使用直接连接，请在连接名称后附加`::direct`后缀：

```php
DB::connection('pgsql::direct')->statement('create extension if not exists "uuid-ossp"');
```

<a name="running-queries"></a>
## 运行 SQL 查询

配置数据库连接后，您可以使用`DB`门面运行查询。 `DB`门面为每种类型的查询提供了方法：`select`、`update`、`insert`、`delete`和`statement`。

<a name="running-a-select-query"></a>
#### 执行 SELECT 查询

要运行基本的 SELECT 查询，您可以在`DB`门面上使用`select`方法：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\DB;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show a list of all of the application's users.
     */
    public function index(): View
    {
        $users = DB::select('select * from users where active = ?', [1]);

        return view('user.index', ['users' => $users]);
    }
}
```

传递给`select`方法的第一个参数是SQL查询，而第二个参数是需要绑定到查询的任何参数绑定。通常，这些是`where`子句约束的值。参数绑定提供针对 SQL 注入的保护。

`select`方法将始终返回`array`个结果。数组中的每个结果将是一个代表数据库中记录的PHP `stdClass`对象：

```php
use Illuminate\Support\Facades\DB;

$users = DB::select('select * from users');

foreach ($users as $user) {
    echo $user->name;
}
```

<a name="selecting-scalar-values"></a>
#### 选择标量值

有时，您的数据库查询可能会产生单个标量值。 Laravel允许您直接使用`scalar`方法检索该值，而不需要从记录对象中检索查询的标量结果：

```php
$burgers = DB::scalar(
    "select count(case when food = 'burger' then 1 end) as burgers from menu"
);
```

<a name="selecting-multiple-result-sets"></a>
#### 选择多个结果集

如果您的应用程序调用返回多个结果集的存储过程，您可以使用`selectResultSets`方法检索存储过程返回的所有结果集：

```php
[$options, $notifications] = DB::selectResultSets(
    "CALL get_user_options_and_notifications(?)", [$request->user()->id]
);
```

<a name="using-named-bindings"></a>
#### 使用命名绑定

您可以使用命名绑定执行查询，而不是使用`?`来表示参数绑定：

```php
$results = DB::select('select * from users where id = :id', ['id' => 1]);
```

<a name="running-an-insert-statement"></a>
#### 运行插入语句

要执行`insert`语句，您可以在`DB`门面上使用`insert`方法。与`select`一样，该方法接受 SQL 查询作为其第一个参数，并接受绑定作为其第二个参数：

```php
use Illuminate\Support\Facades\DB;

DB::insert('insert into users (id, name) values (?, ?)', [1, 'Marc']);
```

<a name="running-an-update-statement"></a>
#### 运行更新语句

应使用`update`方法来更新数据库中现有的记录。该方法返回受语句影响的行数：

```php
use Illuminate\Support\Facades\DB;

$affected = DB::update(
    'update users set votes = 100 where name = ?',
    ['Anita']
);
```

<a name="running-a-delete-statement"></a>
#### 运行删除语句

应使用`delete`方法从数据库中删除记录。与`update`一样，该方法将返回受影响的行数：

```php
use Illuminate\Support\Facades\DB;

$deleted = DB::delete('delete from users');
```

<a name="running-a-general-statement"></a>
#### 运行一般声明

某些数据库语句不返回任何值。对于这些类型的操作，您可以在`DB`门面上使用`statement`方法：

```php
DB::statement('drop table users');
```

<a name="running-an-unprepared-statement"></a>
#### 运行未准备的语句

有时您可能希望执行 SQL 语句而不绑定任何值。您可以使用`DB`门面的`unprepared`方法来完成此操作：

```php
DB::unprepared('update users set votes = 100 where name = "Dries"');
```

> [!WARNING]
> 由于未准备的语句不绑定参数，因此它们可能容易受到 SQL 注入的攻击。您绝对不应该在未准备好的语句中允许用户控制值。

<a name="implicit-commits-in-transactions"></a>
#### 隐式提交

在事务中使用`DB`门面的`statement`和`unprepared`方法时，必须小心避免导致[隐式提交](https://dev.mysql.com/doc/refman/8.0/en/implicit-commit.html)的语句。这些语句将导致数据库引擎间接提交整个事务，从而使Laravel不知道数据库的事务级别。此类语句的一个示例是创建数据库表：

```php
DB::unprepared('create table a (col varchar(1) null)');
```

触发隐式提交的[所有语句的列表](https://dev.mysql.com/doc/refman/8.0/en/implicit-commit.html)请参考MySQL手册。

<a name="using-multiple-database-connections"></a>
### 使用多个数据库连接

如果您的应用程序在`config/database.php`配置文件中定义了多个连接，您可以通过`DB`门面提供的`connection`方法访问每个连接。传递给`connection`方法的连接名称应与`config/database.php`配置文件中列出的连接之一相对应，或者使用`config`帮助程序在运行时配置：

```php
use Illuminate\Support\Facades\DB;

$users = DB::connection('sqlite')->select(/* ... */);
```

您可以使用连接实例上的`getPdo`方法来访问连接的原始底层 PDO 实例：

```php
$pdo = DB::connection()->getPdo();
```

<a name="running-analytical-queries-on-vitess"></a>
### 在 Vitess 上运行分析查询

当使用 Vitess 数据库时，例如 PlanetScale，您可以使用`olap`方法来使用 OLAP 工作负载执行分析查询：

```php
use Illuminate\Support\Facades\DB;

$totals = DB::connection('mysql')->olap(fn ($connection) => $connection->table('orders')
    ->selectRaw('customer_id, sum(total) as total')
    ->groupBy('customer_id')
    ->get()
);
```

Laravel设置读取和写入连接上的工作负载，然后在回调完成时将其重置为 OLTP，即使抛出异常也是如此。 `olap`方法返回回调结果。在不使用 Vitess 的 MySQL 连接上，回调将在不更改工作负载的情况下执行。

您可以通过`isVitess`方法判断MySQL连接是否使用Vitess：

```php
$isVitess = DB::connection('mysql')->isVitess();
```

<a name="listening-for-query-events"></a>
### 监听查询事件

如果您想为应用程序执行的每个 SQL 查询指定一个闭包，您可以使用`DB`门面的`listen`方法。此方法对于记录查询或调试非常有用。你可以在[服务提供商](/docs/{{version}}/providers)的`boot`方法中注册你的查询监听器闭包：

```php
<?php

namespace App\Providers;

use Illuminate\Database\Events\QueryExecuted;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\ServiceProvider;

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
        DB::listen(function (QueryExecuted $query) {
            // $query->sql;
            // $query->bindings;
            // $query->time;
            // $query->toRawSql();
        });
    }
}
```

<a name="monitoring-cumulative-query-time"></a>
### 监控累计查询时间

现代 Web 应用程序的一个常见性能瓶颈是它们花在查询数据库上的时间。值得庆幸的是，当Laravel在单个请求期间花费太多时间查询数据库时，它可以调用您选择的闭包或回调。首先，为`whenQueryingForLongerThan`方法提供一个查询时间阈值（以毫秒为单位）和闭包。您可以在[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用该方法：

```php
<?php

namespace App\Providers;

use Illuminate\Database\Connection;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\ServiceProvider;
use Illuminate\Database\Events\QueryExecuted;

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
        DB::whenQueryingForLongerThan(500, function (Connection $connection, QueryExecuted $event) {
            // Notify development team...
        });
    }
}
```

<a name="database-transactions"></a>
## 数据库事务

您可以使用`DB`门面提供的`transaction`方法在数据库事务中运行一组操作。如果在事务闭包内抛出异常，事务将自动回滚并重新抛出异常。如果闭包执行成功，事务将自动提交。使用`transaction`方法时无需担心手动回滚或提交：

```php
use Illuminate\Support\Facades\DB;

DB::transaction(function () {
    DB::update('update users set votes = 1');

    DB::delete('delete from posts');
});
```

<a name="handling-deadlocks"></a>
#### 处理死锁

`transaction`方法接受一个可选的第二个参数，该参数定义发生死锁时应重试事务的次数。一旦这些尝试都用尽，就会抛出异常：

```php
use Illuminate\Support\Facades\DB;

DB::transaction(function () {
    DB::update('update users set votes = 1');

    DB::delete('delete from posts');
}, attempts: 5);
```

<a name="manually-using-transactions"></a>
#### 手动使用事务

如果您想手动开始事务并完全控制回滚和提交，您可以使用`DB`门面提供的`beginTransaction`方法：

```php
use Illuminate\Support\Facades\DB;

DB::beginTransaction();
```

您可以通过`rollBack`方法回滚事务：

```php
DB::rollBack();
```

最后，您可以通过`commit`方法提交事务：

```php
DB::commit();
```

> [!NOTE]
> `DB`门面的事务方法控制[查询生成器](/docs/{{version}}/queries)和[Eloquent ORM](/docs/{{version}}/eloquent)的事务。

<a name="connecting-to-the-database-cli"></a>
## 连接到数据库 CLI

如果您想连接到数据库的CLI，您可以使用`db` Artisan命令：

```shell
php artisan db
```

如果需要，您可以指定数据库连接名称来连接到非默认连接的数据库连接：

```shell
php artisan db mysql
```

<a name="inspecting-your-databases"></a>
## 检查您的数据库

使用`db:show`和`db:table` Artisan命令，您可以深入了解数据库及其关联表。要查看数据库的概述，包括其大小、类型、打开的连接数以及表的摘要，您可以使用`db:show`命令：

```shell
php artisan db:show
```

您可以通过`--database`选项向命令提供数据库连接名称来指定应检查哪个数据库连接：

```shell
php artisan db:show --database=pgsql
```

如果您想在命令的输出中包含表行数和数据库视图详细信息，您可以分别提供`--counts`和`--views`选项。在大型数据库上，检索行计数和查看详细信息可能会很慢：

```shell
php artisan db:show --counts --views
```

另外，您还可以使用以下`Schema`方法来检查您的数据库：

```php
use Illuminate\Support\Facades\Schema;

$tables = Schema::getTables();
$views = Schema::getViews();
$columns = Schema::getColumns('users');
$indexes = Schema::getIndexes('users');
$foreignKeys = Schema::getForeignKeys('users');
```

如果你想检查一个不是你的应用程序默认连接的数据库连接，你可以使用`connection`方法：

```php
$columns = Schema::connection('sqlite')->getColumns('users');
```

<a name="table-overview"></a>
#### 表概览

如果您想了解数据库中单个表的概览，可以执行`db:table` Artisan命令。此命令提供数据库表的总体概述，包括其列、类型、属性、键和索引：

```shell
php artisan db:table users
```

<a name="monitoring-your-databases"></a>
## 监控您的数据库

如果数据库管理的打开连接数超过指定数量，则可以使用`db:monitor` Artisan命令指示Laravel调度`Illuminate\Database\Events\DatabaseBusy`事件。

首先，您应该将`db:monitor`命令安排到[每分钟跑一次](/docs/{{version}}/scheduling)。该命令接受您希望监视的数据库连接配置的名称以及分派事件之前应容忍的最大打开连接数：

```shell
php artisan db:monitor --databases=mysql,pgsql --max=100
```

单独安排此命令不足以触发通知，提醒您打开的连接数。当命令遇到打开连接数超过阈值的数据库时，将调度`DatabaseBusy`事件。您应该在应用程序的`AppServiceProvider`中监听此事件，以便向您或您的开发团队发送通知：

```php
use App\Notifications\DatabaseApproachingMaxConnections;
use Illuminate\Database\Events\DatabaseBusy;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Notification;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(function (DatabaseBusy $event) {
        Notification::route('mail', 'dev@example.com')
            ->notify(new DatabaseApproachingMaxConnections(
                $event->connectionName,
                $event->connections
            ));
    });
}
```
