# Horizon

- [简介](#introduction)
- [安装](#installation)
    - [配置](#configuration)
    - [仪表板授权](#dashboard-authorization)
    - [最大工作尝试次数](#max-job-attempts)
    - [任务超时](#job-timeout)
    - [任务退避](#job-backoff)
    - [其他工作进程选项](#other-worker-options)
    - [沉默的工作](#silenced-jobs)
- [平衡策略](#balancing-strategies)
    - [自动平衡](#auto-balancing)
    - [简单的平衡](#simple-balancing)
    - [无平衡](#no-balancing)
- [升级中Horizon](#upgrading-horizon)
- [跑步Horizon](#running-horizon)
    - [部署Horizon](#deploying-horizon)
- [标签](#tags)
- [通知](#notifications)
- [指标](#metrics)
- [删除失败的任务](#deleting-failed-jobs)
- [从队列中清除任务](#clearing-jobs-from-queues)

<a name="introduction"></a>
## 简介

> [!NOTE]
> 在深入研究Laravel Horizon之前，你应该熟悉Laravel的基础[排队服务](/docs/{{version}}/queues)。 Horizon通过附加功能增强了Laravel的队列，如果您还不熟悉Laravel提供的基本队列功能，这些功能可能会令人困惑。

[Laravel Horizon](https://github.com/laravel/horizon)为您的Laravel驱动的[Redis 队列](/docs/{{version}}/queues)提供了一个漂亮的仪表板和代码驱动的配置。 Horizon允许您轻松监控队列系统的关键指标，例如任务吞吐量、运行时间和任务故障。

当使用Horizon时，所有队列工作配置都存储在一个简单的配置文件中。通过在版本控制文件中定义应用程序的工作线程配置，您可以在部署应用程序时轻松扩展或修改应用程序的队列工作进程。

<img src="https://laravel.com/img/docs/horizon-example.png">

<a name="installation"></a>
## 安装

> [!WARNING]
> Laravel Horizon要求您使用[Redis](https://redis.io)为您的队列供电。因此，您应该确保您的应用程序的`config/queue.php`配置文件中的队列连接设置为`redis`。 Horizon目前与Redis Cluster不兼容。

您可以使用Composer包管理器将Horizon安装到您的项目中：

```shell
composer require laravel/horizon
```

安装Horizon后，使用`horizon:install` Artisan命令发布其资源：

```shell
php artisan horizon:install
```

<a name="configuration"></a>
### 配置

发布Horizon的资源后，其主配置文件将位于`config/horizon.php`。此配置文件允许您为应用程序配置队列工作器选项。每个配置选项都包含其用途的描述，因此请务必彻底探索该文件。

> [!WARNING]
> Horizon内部使用名为`horizon`的Redis连接。该Redis 连接名称是保留的，不应在`database.php`配置文件中指定给其他Redis 连接或作为`horizon.php`配置文件中`use`选项的值。

<a name="content-security-policy-csp-nonce"></a>
#### 内容安全策略 (CSP) 随机数

如果您想在Horizon视图中使用的脚本和样式标签上使用[随机数属性](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/nonce)作为[内容安全策略](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP)的一部分，您可以使用`Horizon::cspNonce`方法来指定要使用的随机数。通常应在中间件中调用此方法，以便为每个请求分配一个新的随机数：

```php
use Closure;
use Illuminate\Http\Request;
use Laravel\Horizon\Horizon;
use Symfony\Component\HttpFoundation\Response;

public function handle(Request $request, Closure $next): Response
{
    Horizon::cspNonce('csp-nonce');

    return $next($request);
}
```

您可以将此中间件添加到应用程序的`config/horizon.php`配置文件中的`middleware`选项中：

```php
'middleware' => [
    'web',
    App\Http\Middleware\AddHorizonCspNonce::class,
],
```

<a name="environments"></a>
#### 环境

安装后，您应该熟悉的主要Horizon配置选项是`environments`配置选项。此配置选项是应用程序运行的一组环境，并定义每个环境的工作进程选项。默认情况下，该条目包含`production`和`local`环境。但是，您可以根据需要自由添加更多环境：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            'maxProcesses' => 10,
            'balanceMaxShift' => 1,
            'balanceCooldown' => 3,
        ],
    ],

    'local' => [
        'supervisor-1' => [
            'maxProcesses' => 3,
        ],
    ],
],
```

您还可以定义一个通配符环境（`*`），当没有找到其他匹配的环境时将使用它：

```php
'environments' => [
    // ...

    '*' => [
        'supervisor-1' => [
            'maxProcesses' => 3,
        ],
    ],
],
```

当您启动Horizon时，它将使用您的应用程序运行环境的工作进程配置选项。通常，环境是由`APP_ENV` [环境变量](/docs/{{version}}/configuration#determining-the-current-environment)的值决定的。例如，默认的`local` Horizon环境配置为启动三个工作进程，并自动平衡分配给每个队列的工作进程数量。默认的`production`环境配置为最多启动 10 个工作进程，并自动平衡分配给每个队列的工作进程数量。

> [!WARNING]
> 您应该确保`horizon`配置文件的`environments`部分包含您计划运行Horizon的每个[环境](/docs/{{version}}/configuration#environment-configuration)的条目。

<a name="supervisors"></a>
#### 监事

从Horizon的默认配置文件中可以看到，每个环境可以包含一个或多个“supervisor”。默认情况下，配置文件定义该supervisor为`supervisor-1`；但是，您可以随意指定您的主管。每个主管本质上负责“监督”一组工作进程，并负责跨队列平衡工作进程。

如果您想定义一组应在该环境中运行的新工作进程，则可以向给定环境添加其他主管。如果您想为应用程序使用的给定队列定义不同的平衡策略或工作进程计数，您可以选择执行此操作。

<a name="maintenance-mode"></a>
#### 维护模式

当您的申请处于[维护方式](/docs/{{version}}/configuration#maintenance-mode)时，队列任务将不会被Horizon处理，除非主管的`force`选项在Horizon配置文件中定义为`true`：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'force' => true,
        ],
    ],
],
```

<a name="default-values"></a>
#### 默认值

在Horizon的默认配置文件中，您会注意到有一个`defaults`配置选项。此配置选项指定应用程序的[督导员](#supervisors)的默认值。主管的默认配置值将合并到每个环境的主管配置中，从而使您可以在定义主管时避免不必要的重复。

<a name="dashboard-authorization"></a>
### 仪表板授权

可以通过`/horizon`路径访问Horizon仪表板。默认情况下，您只能在`local`环境中访问此仪表板。然而，在你的`app/Providers/HorizonServiceProvider.php`文件中，有一个[授权门](/docs/{{version}}/authorization#gates)定义。该授权门控制**非本地**环境中对Horizon的访问。您可以根据需要自由修改此门以限制对您的Horizon安装的访问：

```php
/**
 * Register the Horizon gate.
 *
 * This gate determines who can access Horizon in non-local environments.
 */
protected function gate(): void
{
    Gate::define('viewHorizon', function (User $user) {
        return in_array($user->email, [
            'taylor@laravel.com',
        ]);
    });
}
```

<a name="alternative-authentication-strategies"></a>
#### 替代身份验证策略

请记住，Laravel会自动将经过身份验证的用户注入门关闭中。如果您的应用程序通过其他方法（例如 IP 限制）提供Horizon安全性，那么您的Horizon用户可能不需要“登录”。因此，您需要将上面的`function (User $user)`关闭签名更改为`function (User $user = null)`，以强制Laravel不需要验证。

<a name="max-job-attempts"></a>
### 最大工作尝试次数

> [!NOTE]
> 在细化这些选项之前，请确保您熟悉Laravel的默认[排队服务](/docs/{{version}}/queues#max-job-attempts-and-timeout)和“尝试”的概念。

您可以在主管的配置中定义任务可以消耗的最大尝试次数：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'tries' => 10,
        ],
    ],
],
```

> [!NOTE]
> 该选项与使用Artisan命令处理队列时的`--tries`选项类似。

使用`WithoutOverlapping`或`RateLimited`等中间件时，调整`tries`选项至关重要，因为它们会消耗尝试次数。要解决此问题，请在主管级别调整`tries`配置值或通过在任务类上定义`$tries`属性来调整。

如果不设置`tries`选项，Horizon默认为单次尝试，除非任务类别定义了`$tries`，其优先于Horizon配置。

将`tries`或`$tries`设置为0允许无限次尝试，这在尝试次数不确定时是理想的选择。为了防止无休止的失败，可以通过在任务类上设置`$maxExceptions`属性来限制允许的异常数量。

<a name="job-timeout"></a>
### 任务超时

同样，您可以在主管级别设置一个`timeout`值，该值指定工作进程在强行终止之前可以运行任务的秒数。终止后，任务将重试或标记为失败，具体取决于您的队列配置：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'timeout' => 60,
        ],
    ],
],
```

> [!WARNING]
> 当使用`auto`平衡策略时，Horizon会将正在进行的worker视为“挂起”，并在缩减过程中Horizon超时后强制杀死它们。始终确保Horizon超时大于任何任务级别超时，否则任务可能会在执行中终止。此外，`timeout`值应始终比`config/queue.php`配置文件中定义的`retry_after`值至少短几秒。否则，您的任务可能会被处理两次。

<a name="job-backoff"></a>
### 任务退避

您可以在主管级别定义`backoff`值，以指定在重试遇到未处理异常的任务之前应等待Horizon的时间：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'backoff' => 10,
        ],
    ],
],
```

您还可以通过使用数组作为`backoff`值来配置“指数”退避。在此示例中，第一次重试的重试延迟将为 1 秒，第二次重试的重试延迟为 5 秒，第三次重试的重试延迟为 10 秒，如果还有更多尝试，则后续每次重试的重试延迟为 10 秒：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'backoff' => [1, 5, 10],
        ],
    ],
],
```

<a name="other-worker-options"></a>
### 其他工作进程选项

除了`tries`、`timeout`和`backoff`之外，每个监督程序还接受其他几个选项来控制其工作进程的行为方式以及何时自动重新启动。对于长时间运行的进程来说，定期重新启动工作线程是一个很好的做法，因为它有助于防止内存泄漏：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'memory' => 128,
            'maxJobs' => 1000,
            'maxTime' => 3600,
            'sleep' => 3,
            'rest' => 0,
            'nice' => 0,
        ],
    ],
],
```

<div class="content-list" markdown="1">

- `memory`定义单个工作进程在重新启动之前可以消耗的最大内存量（以兆字节为单位）。默认情况下，该值为`128`。
- `maxJobs`定义了worker在重新启动之前应该处理的任务数量。值为`0`表示不应该根据处理的任务数量重新启动worker。默认情况下，该值为`0`。
- `maxTime`定义了worker在重新启动之前应该运行的秒数。值为`0`表示worker不应该根据时间重新启动。默认情况下，该值为`0`。
- `sleep`定义当没有可用任务时，工作进程在再次轮询队列中寻找新任务之前应等待的秒数。默认情况下，该值为`3`。
- `rest`定义处理每个任务之间暂停的秒数。默认情况下，该值为`0`。
- `nice`定义工作进程的“niceness”（调度优先级）。值越高，进程的优先级越低。默认情况下，该值为`0`。

</div>

<a name="silenced-jobs"></a>
### 沉默的工作

有时，您可能对查看应用程序或第三方包分派的某些任务不感兴趣。您可以将这些任务静音，而不是占用“已完成的任务”列表中的空间。首先，将任务的类名添加到应用程序的`horizon`配置文件中的`silenced`配置选项中：

```php
'silenced' => [
    App\Jobs\ProcessPodcast::class,
],
```

Horizon除了支持静默单个职业类别外，还支持静默基于[标签](#tags)的职业。如果您想隐藏共享公共标签的多个任务，这会很有用：

```php
'silenced_tags' => [
    'notifications'
],
```

或者，您想要静音的任务可以实现`Laravel\Horizon\Contracts\Silenced`接口。如果一个任务实现了这个接口，它将自动被静音，即使它不存在于`silenced`配置数组中：

```php
use Laravel\Horizon\Contracts\Silenced;

class ProcessPodcast implements ShouldQueue, Silenced
{
    use Queueable;

    // ...
}
```

<a name="balancing-strategies"></a>
## 平衡策略

每个主管可以处理一个或多个队列，但与Laravel的默认队列系统不同，Horizon允许您从三种工作进程平衡策略中进行选择：`auto`，`simple`和`false`。

<a name="auto-balancing"></a>
### 自动平衡

`auto`策略，即默认策略，根据队列当前的工作负载来调整每个队列的工作进程数量。例如，如果您的`notifications`队列有 1,000 个待处理任务，而您的`default`队列为空，则Horizon将向您的`notifications`队列分配更多工作进程，直到队列为空。

使用`auto`策略时，还可以配置`minProcesses`和`maxProcesses`配置选项：

<div class="content-list" markdown="1">

- `minProcesses`定义每个队列的最小工作进程数。该值必须大于或等于 1。
- `maxProcesses`定义工作进程的最大总数Horizon可以扩展到所有队列。该值通常应大于队列数乘以`minProcesses`值。为了防止主管产生任何进程，您可以将此值设置为 0。

</div>

例如，您可以配置Horizon来为每个队列维护至少一个进程，并扩展到总共 10 个工作进程：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            'connection' => 'redis',
            'queue' => ['default', 'notifications'],
            'balance' => 'auto',
            'autoScalingStrategy' => 'time',
            'minProcesses' => 1,
            'maxProcesses' => 10,
            'balanceMaxShift' => 1,
            'balanceCooldown' => 3,
        ],
    ],
],
```

`autoScalingStrategy`配置选项决定Horizon如何将更多工作进程分配到队列。您可以选择三种策略：

<div class="content-list" markdown="1">

- `time`策略将根据清理队列所需的总估计时间来分配工作进程。
- `size`策略将根据队列中的任务总数分配工作进程。
- `log`策略将根据队列上任务数量的对数来分配工作进程。这可以防止较大的队列接收不成比例的大量工作进程。

</div>

`balanceMaxShift`和`balanceCooldown`配置值决定Horizon扩展以满足工作进程需求的速度。在上面的示例中，每三秒最多创建或销毁一个新进程。您可以根据应用程序的需求随意调整这些值。

<a name="auto-queue-priorities"></a>
#### 队列优先级和自动平衡

当使用`auto`平衡策略时，Horizon不强制队列之间严格的优先级。 Supervisor 配置中的队列顺序不会影响工作进程的分配方式。相反，Horizon依赖于所选的`autoScalingStrategy`来根据队列负载动态分配工作进程。

例如，在以下配置中，尽管高队列出现在列表的第一位，但其优先级并不高于默认队列：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'queue' => ['high', 'default'],
            'minProcesses' => 1,
            'maxProcesses' => 10,
        ],
    ],
],
```

如果您需要在队列之间强制执行相对优先级，您可以定义多个监督者并显式分配处理资源：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'queue' => ['default'],
            'minProcesses' => 1,
            'maxProcesses' => 10,
        ],
        'supervisor-2' => [
            // ...
            'queue' => ['images'],
            'minProcesses' => 1,
            'maxProcesses' => 1,
        ],
    ],
],
```

在本例中，默认的`queue`最多可以扩展到10个进程，而`images`队列则仅限于1个进程。此配置可确保您的队列可以独立扩展。

> [!NOTE]
> 在分派资源密集型任务时，有时最好将它们分配到具有有限`maxProcesses`值的专用队列。否则，这些任务可能会消耗过多的 CPU 资源并使系统超载。

<a name="simple-balancing"></a>
### 简单的平衡

`simple`策略将工作进程均匀分布在指定的队列中。使用此策略，Horizon不会自动扩展工作进程的数量。相反，它使用固定数量的进程：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'queue' => ['default', 'notifications'],
            'balance' => 'simple',
            'processes' => 10,
        ],
    ],
],
```

在上面的例子中，Horizon将为每个队列分配5个进程，平均分配总共10个进程。

如果您想单独控制分配给每个队列的工作进程数量，您可以定义多个监督程序：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'queue' => ['default'],
            'balance' => 'simple',
            'processes' => 10,
        ],
        'supervisor-notifications' => [
            // ...
            'queue' => ['notifications'],
            'balance' => 'simple',
            'processes' => 2,
        ],
    ],
],
```

通过此配置，Horizon将分配 10 个进程到`default`队列，2 个进程到`notifications`队列。

<a name="no-balancing"></a>
### 无平衡

当`balance`选项设置为`false`时，Horizon严格按照队列列出的顺序处理队列，类似于Laravel的默认队列系统。但是，如果任务开始累积，它仍然会扩展工作进程的数量：

```php
'environments' => [
    'production' => [
        'supervisor-1' => [
            // ...
            'queue' => ['default', 'notifications'],
            'balance' => false,
            'minProcesses' => 1,
            'maxProcesses' => 10,
        ],
    ],
],
```

在上例中，`default`队列中的任务始终优先于`notifications`队列中的任务。例如，如果`default`中有 1,000 个任务，而`notifications`中只有 10 个任务，则Horizon将在处理`notifications`中的任何任务之前完全处理所有`default`个任务。

您可以使用`minProcesses`和`maxProcesses`选项控制Horizon扩展工作进程的能力：

<div class="content-list" markdown="1">

- `minProcesses`定义了工作进程总数的最小数量。该值必须大于或等于 1。
- `maxProcesses`定义了Horizon可以扩展的最大工作进程总数。

</div>

<a name="upgrading-horizon"></a>
## 升级中Horizon

当升级到Horizon的新主要版本时，请务必仔细检查[升级指南](https://github.com/laravel/horizon/blob/master/UPGRADE.md)。

<a name="running-horizon"></a>
## 跑步Horizon

一旦您在应用程序的`config/horizon.php`配置文件中配置了主管和工作进程，您就可以使用`horizon` Artisan命令启动Horizon。这个命令将启动当前环境的所有配置的工作进程：

```shell
php artisan horizon
```

您可以使用`horizon:pause`和`horizon:continue` Artisan命令暂停Horizon进程并指示其继续处理任务：

```shell
php artisan horizon:pause

php artisan horizon:continue
```

您也可以使用`horizon:pause-supervisor`和`horizon:continue-supervisor` Artisan命令暂停和继续特定的Horizon [督导员](#supervisors)：

```shell
php artisan horizon:pause-supervisor supervisor-1

php artisan horizon:continue-supervisor supervisor-1
```

您可以使用`horizon:status` Artisan命令查看Horizon进程的当前状态：

```shell
php artisan horizon:status
```

您可以使用`horizon:supervisor-status` Artisan命令查看特定Horizon [主管](#supervisors)的当前状态：

```shell
php artisan horizon:supervisor-status supervisor-1
```

您可以使用`horizon:terminate` Artisan命令优雅地终止Horizon进程。当前正在处理的所有任务都将完成，然后Horizon将停止执行：

```shell
php artisan horizon:terminate
```

<a name="automatically-restarting-horizon"></a>
#### 自动重启Horizon

本地开发时，可以运行`horizon:listen`命令。使用`horizon:listen`命令时，当您想要重新加载更新的代码时，无需手动重新启动Horizon。在使用此功能之前，您应该确保您的本地开发环境中安装了[节点](https://nodejs.org)。另外，你应该在你的项目中安装[乔基达尔](https://github.com/paulmillr/chokidar)文件监视库：

```shell
npm install --save-dev chokidar
```

Chokidar安装完成后，您可以使用`horizon:listen`命令启动Horizon：

```shell
php artisan horizon:listen
```

当在 Docker 或 Vagrant 中运行时，应该使用`--poll`选项：

```shell
php artisan horizon:listen --poll
```

您可以使用应用程序的`config/horizon.php`配置文件中的`watch`配置选项来配置要监视的目录和文件：

```php
'watch' => [
    'app',
    'bootstrap',
    'config',
    'database',
    'public/**/*.php',
    'resources/**/*.php',
    'routes',
    'composer.lock',
    '.env',
],
```

<a name="deploying-horizon"></a>
### 部署Horizon

当您准备将Horizon部署到应用程序的实际服务器时，您应该配置一个进程监视器来监视`php artisan horizon`命令，并在它意外退出时重新启动它。别担心，我们将在下面讨论如何安装进程监视器。

在应用程序的部署过程中，您应该指示Horizon进程终止，以便进程监视器重新启动它并接收您的代码更改：

```shell
php artisan horizon:terminate
```

<a name="installing-supervisor"></a>
#### 安装主管

Supervisor是Linux操作系统的进程监视器，如果`horizon`进程停止执行，它会自动重新启动它。要在 Ubuntu 上安装 Supervisor，您可以使用以下命令。如果您不使用 Ubuntu，您可以使用操作系统的包管理器安装 Supervisor：

```shell
sudo apt-get install supervisor
```

> [!NOTE]
> 如果您自己配置 Supervisor 听起来很困难，请考虑使用[Laravel Cloud](https://cloud.laravel.com)，它可以管理您的Laravel应用程序的后台进程。

<a name="supervisor-configuration"></a>
#### 主管配置

Supervisor 配置文件通常存储在服务器的`/etc/supervisor/conf.d`目录中。在此目录中，您可以创建任意数量的配置文件来指示主管如何监视您的进程。例如，让我们创建一个启动并监视`horizon`进程的`horizon.conf`文件：

```ini
[program:horizon]
process_name=%(program_name)s
command=php /home/forge/example.com/artisan horizon
autostart=true
autorestart=true
user=forge
redirect_stderr=true
stdout_logfile=/home/forge/example.com/horizon.log
stopwaitsecs=3600
```

在定义您的 Supervisor 配置时，您应该确保`stopwaitsecs`的值大于您运行时间最长的任务所消耗的秒数。否则，Supervisor 可能会在处理完成之前终止该任务。

> [!NOTE]
> 虽然上面的示例对于基于 Ubuntu 的服务器有效，但 Supervisor 配置文件的预期位置和文件扩展名可能因其他服务器操作系统而异。请参阅服务器的文档以获取更多信息。

<a name="starting-supervisor"></a>
#### 起始主管

创建配置文件后，您可以使用以下命令更新 Supervisor 配置并启动受监控的进程：

```shell
sudo supervisorctl reread

sudo supervisorctl update

sudo supervisorctl start horizon
```

> [!NOTE]
> 有关运行Supervisor的更多信息，请参阅[主管文档](http://supervisord.org/index.html)。

<a name="tags"></a>
## 标签

Horizon允许您为任务分配“标签”，包括邮件、广播事件、通知和排队事件监听器。事实上，Horizon将根据任务附加的Eloquent模型智能地自动标记大多数任务。例如，看一下以下工作：

```php
<?php

namespace App\Jobs;

use App\Models\Video;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;

class RenderVideo implements ShouldQueue
{
    use Queueable;

    /**
     * Create a new job instance.
     */
    public function __construct(
        public Video $video,
    ) {}

    /**
     * Execute the job.
     */
    public function handle(): void
    {
        // ...
    }
}
```

如果此任务与`id`属性为`1`的`App\Models\Video`实例一起排队，它将自动接收标签`App\Models\Video:1`。这是因为Horizon将在该任务的属性中搜索任何Eloquent个模型。如果找到Eloquent个模型，Horizon将使用模型的类名和主键智能标记任务：

```php
use App\Jobs\RenderVideo;
use App\Models\Video;

$video = Video::find(1);

RenderVideo::dispatch($video);
```

<a name="manually-tagging-jobs"></a>
#### 手动标记任务

如果你想为你的可排队对象之一手动定义标签，你可以在类上定义一个`tags`方法：

```php
class RenderVideo implements ShouldQueue
{
    /**
     * Get the tags that should be assigned to the job.
     *
     * @return array<int, string>
     */
    public function tags(): array
    {
        return ['render', 'video:'.$this->video->id];
    }
}
```

<a name="manually-tagging-event-listeners"></a>
#### 手动标记事件监听器

当检索排队事件监听器的标签时，Horizon会自动将事件实例传递给`tags`方法，允许您将事件数据添加到标签中：

```php
class SendRenderNotifications implements ShouldQueue
{
    /**
     * Get the tags that should be assigned to the listener.
     *
     * @return array<int, string>
     */
    public function tags(VideoRendered $event): array
    {
        return ['video:'.$event->video->id];
    }
}
```

<a name="notifications"></a>
## 通知

> [!NOTE]
> 当配置Horizon发送Slack或短信通知时，您应该查看[相关通知渠道的先决条件](/docs/{{version}}/notifications)。

如果您希望在某个队列等待时间较长时收到通知，您可以使用`Horizon::routeMailNotificationsTo`、`Horizon::routeSlackNotificationsTo`、`Horizon::routeSmsNotificationsTo`方法。您可以从应用程序的`App\Providers\HorizonServiceProvider`的`boot`方法中调用这些方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    parent::boot();

    Horizon::routeSmsNotificationsTo('15556667777');
    Horizon::routeMailNotificationsTo('example@example.com');
    Horizon::routeSlackNotificationsTo('slack-webhook-url', '#channel');
}
```

<a name="configuring-notification-wait-time-thresholds"></a>
#### 配置通知等待时间阈值

您可以在应用程序的`config/horizon.php`配置文件中配置多少秒被视为“长时间等待”。该文件中的`waits`配置选项允许您控制每个连接/队列组合的长时间等待阈值。任何未定义的连接/队列组合将默认为 60 秒的长时间等待阈值：

```php
'waits' => [
    'redis:critical' => 30,
    'redis:default' => 60,
    'redis:batch' => 120,
],
```

将队列的阈值设置为`0`将禁用该队列的长时间等待通知。

<a name="metrics"></a>
## 指标

Horizon包括一个指标仪表板，它提供有关您的任务和队列等待时间以及吞吐量的信息。为了填充此仪表板，您应该在应用程序的`routes/console.php`文件中将Horizon的`snapshot` Artisan命令配置为每五分钟运行一次：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('horizon:snapshot')->everyFiveMinutes();
```

您可以使用应用程序的`config/horizon.php`配置文件中的`metrics.trim_snapshots`选项来配置为其指标图表保留多少快照Horizon。由于此选项限制快照的数量而不是其寿命，因此保留期限取决于`horizon:snapshot`命令运行的频率：

```php
'metrics' => [
    'trim_snapshots' => [
        'job' => 24,
        'queue' => 24,
    ],
],
```

如果您想删除所有监控数据，可以调用`horizon:clear-metrics` Artisan命令：

```shell
php artisan horizon:clear-metrics
```

<a name="deleting-failed-jobs"></a>
## 删除失败的任务

如果您想删除失败的任务，可以使用`horizon:forget`命令。 `horizon:forget`命令接受失败任务的 ID 或 UUID 作为其唯一参数：

```shell
php artisan horizon:forget 5
```

如果您想删除所有失败的任务，可以为`horizon:forget`命令提供`--all`选项：

```shell
php artisan horizon:forget --all
```

<a name="clearing-jobs-from-queues"></a>
## 从队列中清除任务

如果您想删除应用程序默认队列中的所有任务，您可以使用`horizon:clear` Artisan命令来执行此操作：

```shell
php artisan horizon:clear
```

您可以提供`queue`选项来删除特定队列中的任务：

```shell
php artisan horizon:clear --queue=emails
```
