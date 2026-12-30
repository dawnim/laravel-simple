# 升级指南

- [从 12.x 升级到 13.0](#upgrade-13.0)
    - [利用AI进行升级](#upgrading-using-ai)

<a name="high-impact-changes"></a>
## 高影响力的变化

<div class="content-list" markdown="1">

- [更新依赖项](#updating-dependencies)
- [更新Laravel安装程序](#updating-the-laravel-installer)
- [请求防伪保护](#request-forgery-protection)

</div>

<a name="medium-impact-changes"></a>
## 中等影响的变化

<div class="content-list" markdown="1">

- [缓存`serializable_classes`配置](#cache-serializable_classes-configuration)
- [数据库`upsert`采用MySQL或MariaDB](#database-upsert-mariadb-mysql)

</div>

<a name="low-impact-changes"></a>
## 低影响的变化

<div class="content-list" markdown="1">

- [缓存前缀和会话 Cookie 名称](#cache-prefixes-and-session-cookie-names)
- [集合模型序列化恢复预加载的关系](#collection-model-serialization-restores-eager-loaded-relations)
- [`Container::call`和可空类默认值](#containercall-and-nullable-class-defaults)
- [域路由注册优先级](#domain-route-registration-precedence)
- [嵌套Where条件中的全局作用域移除](#global-scope-removal-in-nested-where-conditions)
- [`JobAttempted` 事件异常负载](#jobattempted-event-exception-payload)
- [管理器`extend`回调绑定](#manager-extend-callback-binding)
- [MySQL `DELETE` 使用`JOIN`、`ORDER BY`、`LIMIT`进行查询](#mysql-delete-queries-with-join-order-by-and-limit)
- [分页引导视图名称](#pagination-bootstrap-view-names)
- [多态数据中间表名称生成](#polymorphic-pivot-table-name-generation)
- [`QueueBusy` 事件属性重命名](#queuebusy-event-property-rename)
- [会话`serialization`配置](#session-serialization-configuration)
- [`Str` 测试之间重置工厂](#str-factories-reset-between-tests)

</div>

<a name="upgrade-13.0"></a>
## 从 12.x 升级到 13.0

#### 预计升级时间：10 分钟

> [!NOTE]
> 我们尝试记录每一个可能的重大变更。由于其中一些重大更改位于框架的模糊部分，因此只有其中一部分更改可能实际上会影响您的应用程序。为了节省时间，您可以使用[转变](https://laravelshift.com)。 Shift 是一项社区维护的服务，可自动执行Laravel升级。

<a name="upgrading-using-ai"></a>
### 利用AI进行升级

您可以使用[Laravel 提升](https://github.com/laravel/boost)自动升级。 Boost 是第一方 MCP 服务器，为您的 AI 助手提供引导式升级提示 — 一旦安装在任何Laravel12 应用程序中，请在 Claude Code、Cursor、OpenCode、Gemini 或 VS Code 中使用`/upgrade-laravel-v13`斜线命令开始升级到Laravel13。此命令需要LaravelBoost`^2.0`。

<a name="updating-dependencies"></a>
### 更新依赖项

**影响的可能性：高**

您应该更新应用程序的`composer.json`文件中的以下依赖项：

<div class="content-list" markdown="1">

- `laravel/framework`至`^13.0`
- `laravel/boost`至`^2.0`
- `laravel/tinker`至`^3.0`
- `phpunit/phpunit`至`^12.0`
- `pestphp/pest`至`^4.0`

</div>

<a name="updating-the-laravel-installer"></a>
### 更新Laravel安装程序

如果您使用Laravel安装程序 CLI 工具创建新的Laravel应用程序，则应更新您的安装程序安装以实现Laravel13.x 兼容性。

如果您通过`composer global require`安装了Laravel安装程序，则可以使用`composer global update`更新安装程序：

```shell
composer global update laravel/installer
```

或者，如果您使用Laravel安装程序的[Laravel 牧群](https://herd.laravel.com)捆绑副本，您应该将您的 Herd 安装更新到最新版本。

<a name="cache"></a>
### 缓存

<a name="cache-prefixes-and-session-cookie-names"></a>
#### 缓存前缀和会话 Cookie 名称

**影响的可能性：低**

Laravel的默认缓存和Redis键前缀现在使用连字符后缀。

在大多数应用程序中，此更改将不适用，因为应用程序级配置文件已经定义了这些值。当相应的应用程序配置值不存在时，这主要影响依赖框架级后备配置的应用程序。

如果您的应用程序依赖于这些生成的默认值，则缓存键和会话 cookie 名称可能会在升级后发生更改：

```php
// Laravel <= 12.x
Str::slug((string) env('APP_NAME', 'laravel'), '_').'_cache_';
Str::slug((string) env('APP_NAME', 'laravel'), '_').'_database_';
Str::slug((string) env('APP_NAME', 'laravel'), '_').'_session';

// Laravel >= 13.x
Str::slug((string) env('APP_NAME', 'laravel')).'-cache-';
Str::slug((string) env('APP_NAME', 'laravel')).'-database-';
Str::slug((string) env('APP_NAME', 'laravel')).'-session';
```

要保留以前的行为，请在您的环境中显式配置`CACHE_PREFIX`、`REDIS_PREFIX`和`SESSION_COOKIE`。

<a name="store-and-repository-contracts-touch"></a>
#### `Store`和`Repository`契约：`touch`

**影响的可能性：非常低**

缓存契约现在包含用于扩展项目 TTL 的`touch`方法。如果您维护自定义缓存存储实现，则应该添加此方法：

```php
// Illuminate\Contracts\Cache\Store
public function touch($key, $seconds);
```

<a name="cache-serializable_classes-configuration"></a>
#### 缓存`serializable_classes`配置

**影响的可能性：中**

默认应用程序`cache`配置现在包括设置为`false`的`serializable_classes`选项。如果您的应用程序的`APP_KEY`泄露，这会强化缓存反序列化行为，以帮助防止PHP反序列化小工具链攻击。如果您的应用程序有意在缓存中存储PHP个对象，您应该显式列出可能未序列化的类：

```php
'serializable_classes' => [
    App\Data\CachedDashboardStats::class,
    App\Support\CachedPricingSnapshot::class,
],
```

如果您的应用程序以前依赖于反序列化任意缓存对象，则需要将该用法迁移到显式类允许列表或非对象缓存有效负载（例如数组）。

<a name="container"></a>
### 集装箱

<a name="containercall-and-nullable-class-defaults"></a>
#### `Container::call`和可空类默认值

**影响的可能性：低**

`Container::call`现在在不存在绑定时遵循可为空的类参数默认值，匹配Laravel12中引入的构造函数注入行为：

```php
$container->call(function (?Carbon $date = null) {
    return $date;
});

// Laravel <= 12.x: Carbon instance
// Laravel >= 13.x: null
```

如果您的方法调用注入逻辑依赖于以前的行为，您可能需要更新它。

<a name="contracts"></a>
### 契约

<a name="dispatcher-contract-dispatchafterresponse"></a>
#### `Dispatcher`契约：`dispatchAfterResponse`

**影响的可能性：非常低**

`Illuminate\Contracts\Bus\Dispatcher`契约现在包含`dispatchAfterResponse($command, $handler = null)`方法。

如果您维护自定义调度程序实现，请将此方法添加到您的类中。

<a name="responsefactory-contract-eventstream"></a>
#### `ResponseFactory`契约：`eventStream`

**影响的可能性：非常低**

`Illuminate\Contracts\Routing\ResponseFactory`契约现在包含`eventStream`签名。

如果您维护此契约的自定义实现，则应添加此方法。

<a name="mustverifyemail-contract-markemailasunverified"></a>
#### `MustVerifyEmail`契约：`markEmailAsUnverified`

**影响的可能性：非常低**

`Illuminate\Contracts\Auth\MustVerifyEmail`契约现在包含`markEmailAsUnverified()`。

如果您提供此契约的自定义实现，请添加此方法以保持兼容性。

<a name="database"></a>
### 数据库

<a name="database-upsert-mariadb-mysql"></a>
#### 数据库`upsert`采用MySQL或MariaDB

**影响的可能性：中**

Laravel现在验证调用者为`uniqueBy`提供了一个非空值，并且将抛出`InvalidArgumentException`而不是生成无效的SQL。

尽管MariaDB和MySQL数据库驱动程序忽略`uniqueBy`值并始终使用表的主索引和唯一索引来检测现有记录，但验证仍然适用。如果`uniqueBy`为空，则会抛出`InvalidArgumentException`。

<a name="mysql-delete-queries-with-join-order-by-and-limit"></a>
#### MySQL `DELETE` 使用`JOIN`、`ORDER BY`、`LIMIT`进行查询

**影响的可能性：低**

Laravel现在编译完整的`DELETE ... JOIN`查询，包括MySQL语法的`ORDER BY`和`LIMIT`。

在以前的版本中，`ORDER BY`/`LIMIT`子句可以在连接删除时被静默忽略。在Laravel13中，这些子句包含在生成的SQL中。因此，不支持此语法的数据库引擎（MySQL 和 11.8.1 之前的 MariaDB）现在可能会抛出`QueryException`，而不是执行无限制删除。

<a name="eloquent"></a>
### Eloquent

<a name="model-booting-and-nested-instantiation"></a>
#### 模型启动和嵌套实例化

**影响的可能性：非常低**

现在不允许在模型仍在启动时创建新的模型实例，并抛出`LogicException`。

这会影响从内部模型`boot`方法或trait`boot*`方法实例化模型的代码：

```php
protected static function boot()
{
    parent::boot();

    // No longer allowed during booting...
    (new static())->getTable();
}
```

将此逻辑移出启动周期以避免嵌套启动。

<a name="polymorphic-pivot-table-name-generation"></a>
#### 多态数据中间表名称生成

**影响的可能性：低**

当使用自定义数据透视模型类为多态数据透视模型推断表名称时，Laravel现在会生成复数名称。

如果您的应用程序依赖于变形数据中间表的先前单数推断名称并使用自定义数据中间表类，则应在数据中间表模型上显式定义表名称。

<a name="collection-model-serialization-restores-eager-loaded-relations"></a>
#### 集合模型序列化恢复预加载的关系

**影响的可能性：低**

当Eloquent模型集合被序列化和恢复时（例如在队列任务中），现在会为集合的模型恢复预加载的关系。

如果您的代码依赖于反序列化后不存在的关系，您可能需要调整该逻辑。

<a name="http-client"></a>
### HTTP客户端

<a name="http-client-response-throw-and-throwif-signatures"></a>
#### HTTP 客户端`Response::throw`和`throwIf`签名

**影响的可能性：非常低**

HTTP 客户端响应方法现在在方法签名中声明其回调参数：

```php
public function throw($callback = null);
public function throwIf($condition, $callback = null);
```

如果您在自定义响应类中重写这些方法，请确保您的方法签名兼容。

<a name="notifications"></a>
### 通知

<a name="default-password-reset-subject"></a>
#### 默认密码重置主题

**影响的可能性：非常低**

Laravel的默认密码重置邮件主题已更改：

```text
// Laravel <= 12.x
Reset Password Notification

// Laravel >= 13.x
Reset your password
```

如果您的测试、断言或翻译覆盖依赖于以前的默认字符串，请相应地更新它们。

<a name="queued-notifications-and-missing-models"></a>
#### 排队通知和丢失模型

**影响的可能性：非常低**

排队通知现在遵循通知类中定义的`#[DeleteWhenMissingModels]`属性和`$deleteWhenMissingModels`属性。

在以前的版本中，如果您希望删除排队的通知任务，丢失的模型仍然可能导致它们失败。

<a name="queue"></a>
### 队列

<a name="jobattempted-event-exception-payload"></a>
#### `JobAttempted` 事件异常负载

**影响的可能性：低**

`Illuminate\Queue\Events\JobAttempted`事件现在通过`$exception`公开异常对象（或`null`），替换之前的布尔`$exceptionOccurred`属性：

```php
// Laravel <= 12.x
$event->exceptionOccurred;

// Laravel >= 13.x
$event->exception;
```

如果您监听此事件，请相应地更新您的监听器代码。

<a name="queuebusy-event-property-rename"></a>
#### `QueueBusy` 事件属性重命名

**影响的可能性：低**

为了与其他队列事件保持一致，`Illuminate\Queue\Events\QueueBusy`事件属性`$connection`已重命名为`$connectionName`。

如果您的监听器引用`$connection`，请将其更新为`$connectionName`。

<a name="queue-contract-method-additions"></a>
#### `Queue` 契约方式补充

**影响的可能性：非常低**

`Illuminate\Contracts\Queue\Queue`契约现在包括以前仅在文档块中声明的队列大小检查方法。

如果您维护此契约的自定义队列驱动程序实现，请添加以下实现：

<div class="content-list" markdown="1">

- `pendingSize`
- `delayedSize`
- `reservedSize`
- `creationTimeOfOldestPendingJob`

</div>

<a name="routing"></a>
### 路由

<a name="domain-route-registration-precedence"></a>
#### 域路由注册优先级

**影响的可能性：低**

现在，在路由匹配中，具有显式域的路由优先于非域路由。

这使得包罗万象的子域路由即使在较早注册非域路由的情况下也能保持一致的行为。如果您的应用程序依赖于域和非域路由之间先前的注册优先级，请检查路由匹配行为。

<a name="session"></a>
### 会话

<a name="session-serialization-configuration"></a>
#### 会话`serialization`配置

**影响的可能性：低**

为了帮助防止PHP反序列化小工具链攻击，默认应用程序框架现在将`config/session.php`文件中的会话`serialization`选项设置为`json`。

如果您正在升级现有应用程序并将配置文件与Laravel13骨架同步，则将此值从`php`更新为`json`将使所有活动用户会话无效。

如果您希望在升级过程中无缝维持活动会话，则应确保该值保持设置为`php`。但是，如果您的应用程序不在会话中存储PHP对象，并且您愿意要求用户重新进行身份验证，我们建议将此值更新为`json`以提高安全性。

<a name="scheduling"></a>
### 调度

<a name="withscheduling-registration-timing"></a>
#### `withScheduling` 报名时间

**影响的可能性：非常低**

通过`ApplicationBuilder::withScheduling()`注册的日程现已推迟到`Schedule`解决为止。

如果您的应用程序在引导期间依赖于即时计划注册计时，您可能需要调整该逻辑。

<a name="security"></a>
### 安全

<a name="request-forgery-protection"></a>
#### 请求防伪保护

**影响的可能性：高**

Laravel的CSRF中间件已从`VerifyCsrfToken`重命名为`PreventRequestForgery`，现在包含使用`Sec-Fetch-Site`标头的请求来源验证。

`VerifyCsrfToken`和`ValidateCsrfToken`仍然是已弃用的别名，但直接引用应更新为`PreventRequestForgery`，特别是在测试或路由定义中排除中间件时：

```php
use Illuminate\Foundation\Http\Middleware\PreventRequestForgery;
use Illuminate\Foundation\Http\Middleware\VerifyCsrfToken;

// Laravel <= 12.x
->withoutMiddleware([VerifyCsrfToken::class]);

// Laravel >= 13.x
->withoutMiddleware([PreventRequestForgery::class]);
```

中间件配置API现在也提供`preventRequestForgery(...)`。

<a name="support"></a>
### 支持

<a name="manager-extend-callback-binding"></a>
#### 管理器`extend`回调绑定

**影响的可能性：低**

通过管理器`extend`方法注册的自定义驱动程序闭包现在绑定到管理器实例。

如果您之前在这些回调中依赖另一个绑定对象（例如服务提供者实例）作为`$this`，那么您应该使用`use (...)`将这些值移动到闭包捕获中。

<a name="str-factories-reset-between-tests"></a>
#### `Str` 测试之间重置工厂

**影响的可能性：低**

Laravel现在在测试拆卸期间重置自定义`Str`工厂。

如果您的测试依赖于测试方法之间持续存在的自定义 UUID / ULID / 随机字符串工厂，则应在每个相关测试或设置钩子中设置它们。

<a name="jsfrom-uses-unescaped-unicode-by-default"></a>
#### `Js::from`默认使用非转义Unicode

**影响的可能性：非常低**

`Illuminate\Support\Js::from`现在默认使用`JSON_UNESCAPED_UNICODE`。

如果您的测试或前端输出比较依赖于转义的 Unicode 序列（例如`\u00e8`），请更新您的期望。

<a name="utilities"></a>
### 实用工具

<a name="symfony-polyfill"></a>
#### Symfony PHP 8.5 Polyfill 和全局函数冲突

**影响的可能性：低**

Laravel13 引入了对`symfony/polyfill-php85`的依赖。在 8.5 以下的PHP版本中，这个 polyfill 定义了诸如`array_first()`和`array_last()`之类的全局函数，除非它们已经在引导过程中之前定义过。

这些函数可能与旧版帮助程序包（如`laravel/helpers`）或使用相同名称的自定义全局帮助程序发生冲突。例如，历史上的`array_first()`助手接受回调以返回第一个匹配元素，而polyfilled版本仅返回数组的第一个元素。

为了避免冲突并确保PHP个版本之间的行为一致，您应该更喜欢`Illuminate\Support\Arr`个方法：

```php
use Illuminate\Support\Arr;

Arr::first($array, function ($value) {
  return /* condition */;
});
```

<a name="views"></a>
### 视图

<a name="pagination-bootstrap-view-names"></a>
#### 分页引导视图名称

**影响的可能性：低**

Bootstrap 3 默认值的内部分页视图名称现在是明确的：

```text
// Laravel <= 12.x
pagination::default
pagination::simple-default

// Laravel >= 13.x
pagination::bootstrap-3
pagination::simple-bootstrap-3
```

如果您的应用程序直接引用旧的分页视图名称，请更新这些引用。

<a name="eloquent-global-scopes"></a>
### Eloquent 全球范围

<a name="global-scope-removal-in-nested-where-conditions"></a>
#### 嵌套Where条件中的全局作用域移除

**影响的可能性：低**

在嵌套的`where`闭包中删除的全局范围现在适用于整个查询。在以前的版本中，Laravel默默地忽略它们，仍然将范围应用于外部查询。这会影响传递给`where`、`orWhere`、`whereNot`和`orWhereNot`的闭包，这些闭包调用`withoutGlobalScope`、`withoutGlobalScopes`，或者删除全局作用域的局部作用域，例如`onlyTrashed`：

```php
User::where(function ($query) {
    $query->withoutGlobalScope('active');
})->get();

// Laravel <= 12.x: the "active" scope is still applied
// Laravel >= 13.x: the "active" scope is removed from the entire query
```

由于范围不再应用于外部查询，因此这些查询现在可能会返回之前排除的记录。如果您的应用程序依赖于旧的行为，请从嵌套闭包中删除范围删除。如果您打算删除范围，请在外部构建器上调用它，例如`User::withoutGlobalScope('active')->where(...)`。

<a name="miscellaneous"></a>
### 杂项

我们也鼓励您查看`laravel/laravel` [GitHub 存储库](https://github.com/laravel/laravel)中的更改。虽然其中许多更改不是必需的，但您可能希望使这些文件与您的应用程序保持同步。本升级指南将涵盖其中一些更改，但其他更改（例如配置文件或注释的更改）将不会涵盖。您可以通过[GitHub 比较工具](https://github.com/laravel/laravel/compare/12.x...13.x)轻松查看更改并选择对您重要的更新。
