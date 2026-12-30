# 任务调度

- [简介](#introduction)
- [定义时间表](#defining-schedules)
    - [调度Artisan命令](#scheduling-artisan-commands)
    - [调度队列任务](#scheduling-queued-jobs)
    - [调度 Shell 命令](#scheduling-shell-commands)
    - [计划频率选项](#schedule-frequency-options)
    - [时区](#timezones)
    - [防止任务重叠](#preventing-task-overlaps)
    - [在一台服务器上运行任务](#running-tasks-on-one-server)
    - [后台任务](#background-tasks)
    - [维护模式](#maintenance-mode)
    - [暂停计划任务](#pausing-scheduled-tasks)
    - [安排团体](#schedule-groups)
- [运行调度程序](#running-the-scheduler)
    - [亚分钟计划任务](#sub-minute-scheduled-tasks)
    - [在本地运行调度程序](#running-the-scheduler-locally)
- [任务输出](#task-output)
- [任务钩子](#task-hooks)
- [事件](#events)

<a name="introduction"></a>
## 简介

过去，您可能为需要在服务器上安排的每个任务编写了一个 cron 配置条目。但是，这很快就会变得很痛苦，因为您的任务计划不再受源代码控制，并且您必须通过 SSH 连接到服务器才能查看现有的 cron 条目或添加其他条目。

Laravel的命令调度程序提供了一种新的方法来管理服务器上的计划任务。调度程序允许您在Laravel应用程序本身中流畅且富有表现力地定义命令调度。使用调度程序时，服务器上只需要一个 cron 条目。您的任务计划通常在应用程序的`routes/console.php`文件中定义。

<a name="defining-schedules"></a>
## 定义时间表

您可以在应用程序的`routes/console.php`文件中定义所有计划任务。首先，让我们看一个示例。在此示例中，我们将安排每天午夜调用一次关闭。在闭包中，我们将执行数据库查询来清除表：

```php
<?php

use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schedule;

Schedule::call(function () {
    DB::table('recent_users')->delete();
})->daily();
```

除了使用闭包进行调度外，还可以调度[可调用对象](https://secure.php.net/manual/en/language.oop5.magic.php#object.invoke)。可调用对象是简单的PHP类，其中包含`__invoke`方法：

```php
Schedule::call(new DeleteRecentUsers)->daily();
```

如果您希望保留`routes/console.php`文件仅用于命令定义，您可以使用应用程序的`bootstrap/app.php`文件中的`withSchedule`方法来定义您的计划任务。此方法接受一个接收调度程序实例的闭包：

```php
use Illuminate\Console\Scheduling\Schedule;

->withSchedule(function (Schedule $schedule) {
    $schedule->call(new DeleteRecentUsers)->daily();
})
```

如果您想查看您的计划任务的概览以及计划下次运行的时间，您可以使用`schedule:list` Artisan命令：

```shell
php artisan schedule:list
```

<a name="scheduling-artisan-commands"></a>
### 调度Artisan命令

除了调度关闭之外，还可以调度[Artisan命令](/docs/{{version}}/artisan)和系统命令。例如，您可以使用`command`方法来使用命令名称或类来调度Artisan命令。

当使用命令的类名调度Artisan命令时，您可以传递一个附加命令行参数数组，这些参数在调用命令时应提供给该命令：

```php
use App\Console\Commands\SendEmailsCommand;
use Illuminate\Support\Facades\Schedule;

Schedule::command('emails:send Taylor --force')->daily();

Schedule::command(SendEmailsCommand::class, ['Taylor', '--force'])->daily();
```

<a name="scheduling-artisan-closure-commands"></a>
#### 调度Artisan关闭命令

如果你想调度一个由闭包定义的Artisan命令，你可以在命令定义之后链接调度相关的方法：

```php
Artisan::command('delete:recent-users', function () {
    DB::table('recent_users')->delete();
})->purpose('Delete recent users')->daily();
```

如果需要向闭包命令传递参数，可以将参数提供给`schedule`方法：

```php
Artisan::command('emails:send {user} {--force}', function ($user) {
    // ...
})->purpose('Send emails to the specified user')->schedule(['Taylor', '--force'])->daily();
```

<a name="scheduling-queued-jobs"></a>
### 调度队列任务

`job`方法可以用来安排[队列任务](/docs/{{version}}/queues)。该方法提供了一种方便的方法来调度队列任务，而无需使用`call`方法定义闭包来对任务进行排队：

```php
use App\Jobs\Heartbeat;
use Illuminate\Support\Facades\Schedule;

Schedule::job(new Heartbeat)->everyFiveMinutes();
```

可选的第二个和第三个参数可以提供给`job`方法，该方法指定用于对任务进行排队的队列名称和队列连接：

```php
use App\Jobs\Heartbeat;
use Illuminate\Support\Facades\Schedule;

// Dispatch the job to the "heartbeats" queue on the "sqs" connection...
Schedule::job(new Heartbeat, 'heartbeats', 'sqs')->everyFiveMinutes();
```

<a name="scheduling-shell-commands"></a>
### 调度 Shell 命令

`exec`方法可用于向操作系统发出命令：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::exec('node /home/forge/script.js')->daily();
```

<a name="schedule-frequency-options"></a>
### 计划频率选项

我们已经看到了一些如何将任务配置为按指定时间间隔运行的示例。但是，您可以为任务分配更多的任务计划频率：

<div class="overflow-auto">

| 方法                             | 描述                                              |
| ---------------------------------- | -------------------------------------------------------- |
| `->cron('* * * * *');`             | 按照自定义 cron 计划运行任务。                  |
| `->everySecond();`                 | 每秒运行一次任务。                               |
| `->everyTwoSeconds();`             | 每两秒运行一次任务。                          |
| `->everyFiveSeconds();`            | 每五秒运行一次任务。                         |
| `->everyTenSeconds();`             | 每十秒运行一次任务。                          |
| `->everyFifteenSeconds();`         | 每十五秒运行一次任务。                      |
| `->everyTwentySeconds();`          | 每二十秒运行一次任务。                       |
| `->everyThirtySeconds();`          | 每三十秒运行一次任务。                       |
| `->everyMinute();`                 | 每分钟运行一次任务。                               |
| `->everyTwoMinutes();`             | 每两分钟运行一次任务。                          |
| `->everyThreeMinutes();`           | 每三分钟运行一次任务。                        |
| `->everyFourMinutes();`            | 每四分钟运行一次任务。                         |
| `->everyFiveMinutes();`            | 每五分钟运行一次任务。                         |
| `->everyTenMinutes();`             | 每十分钟运行一次任务。                          |
| `->everyFifteenMinutes();`         | 每十五分钟运行一次任务。                      |
| `->everyThirtyMinutes();`          | 每三十分钟运行一次任务。                       |
| `->hourly();`                      | 每小时运行一次任务。                                 |
| `->hourlyAt(17);`                  | 每小时 17 分运行一次任务。     |
| `->everyOddHour($minutes = 0);`    | 每隔奇数小时运行一次任务。                             |
| `->everyTwoHours($minutes = 0);`   | 每两个小时运行一次任务。                            |
| `->everyThreeHours($minutes = 0);` | 每三个小时运行一次任务。                          |
| `->everyFourHours($minutes = 0);`  | 每四个小时运行一次任务。                           |
| `->everySixHours($minutes = 0);`   | 每六个小时运行一次任务。                            |
| `->daily();`                       | 每天午夜运行任务。                      |
| `->dailyAt('13:00');`              | 每天 13:00 运行任务。                         |
| `->twiceDaily(1, 13);`             | 每天 1:00 和 13:00 运行任务。                      |
| `->twiceDailyAt(1, 13, 15);`       | 每天 1:15 和 13:15 运行任务。                      |
| `->daysOfMonth([1, 10, 20]);`      | 在每月的特定日期运行任务。              |
| `->weekly();`                      | 每周日 00:00 运行任务。                      |
| `->weeklyOn(1, '8:00');`           | 每周一 8:00 运行任务。               |
| `->monthly();`                     | 每月第一天 00:00 运行任务。   |
| `->monthlyOn(4, '15:00');`         | 每月4日15:00运行任务。            |
| `->twiceMonthly(1, 16, '13:00');`  | 每月 1 日和 16 日 13:00 运行任务。       |
| `->lastDayOfMonth('15:00');`       | 在每月最后一天 15:00 运行任务。      |
| `->quarterly();`                   | 每季度第一天 00:00 运行任务。 |
| `->quarterlyOn(4, '14:00');`       | 每季度4号14:00运行任务。          |
| `->yearly();`                      | 在每年的第一天 00:00 运行任务。    |
| `->yearlyOn(6, 1, '17:00');`       | 每年6月1日17:00运行任务。            |
| `->timezone('America/New_York');`  | 设置任务的时区。                           |

</div>

这些方法可以与附加约束相结合，以创建仅在一周中的某些日子运行的更精细调整的时间表。例如，您可以安排一个命令在每周星期一运行：

```php
use Illuminate\Support\Facades\Schedule;

// Run once per week on Monday at 1 PM...
Schedule::call(function () {
    // ...
})->weekly()->mondays()->at('13:00');

// Run hourly from 8 AM to 5 PM on weekdays...
Schedule::command('foo')
    ->weekdays()
    ->hourly()
    ->timezone('America/Chicago')
    ->between('8:00', '17:00');
```

下面列出了其他时间表限制：

<div class="overflow-auto">

| 方法                                   | 描述                                            |
| ---------------------------------------- | ------------------------------------------------------ |
| `->weekdays();`                          | 将任务限制在工作日。                            |
| `->weekends();`                          | 将任务限制在周末。                            |
| `->sundays();`                           | 将任务限制在周日。                              |
| `->mondays();`                           | 将任务限制在周一。                              |
| `->tuesdays();`                          | 将任务限制在周二。                             |
| `->wednesdays();`                        | 将任务限制在周三。                           |
| `->thursdays();`                         | 将任务限制在周四。                            |
| `->fridays();`                           | 将任务限制在周五。                              |
| `->saturdays();`                         | 将任务限制在周六。                            |
| `->days(array\|mixed);`                  | 将任务限制在特定日期。                       |
| `->between($startTime, $endTime);`       | 限制任务在开始时间和结束时间之间运行。     |
| `->unlessBetween($startTime, $endTime);` | 限制任务不在开始时间和结束时间之间运行。 |
| `->when(Closure);`                       | 根据真实性测试来限制任务。                  |
| `->environments($env);`                  | 将任务限制在特定环境中。               |

</div>

<a name="day-constraints"></a>
#### 日间限制

`days`方法可用于将任务的执行限制在一周中的特定日期。例如，您可以安排命令在周日和周三每小时运行一次：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('emails:send')
    ->hourly()
    ->days([0, 3]);
```

或者，您可以在定义任务运行的日期时使用`Illuminate\Console\Scheduling\Schedule`类中可用的常量：

```php
use Illuminate\Support\Facades;
use Illuminate\Console\Scheduling\Schedule;

Facades\Schedule::command('emails:send')
    ->hourly()
    ->days([Schedule::SUNDAY, Schedule::WEDNESDAY]);
```

<a name="between-time-constraints"></a>
#### 时间限制之间

`between`方法可用于根据一天中的时间限制任务的执行：

```php
Schedule::command('emails:send')
    ->hourly()
    ->between('7:00', '22:00');
```

同样，`unlessBetween`方法可以用来排除一段时间内任务的执行：

```php
Schedule::command('emails:send')
    ->hourly()
    ->unlessBetween('23:00', '4:00');
```

<a name="truth-test-constraints"></a>
#### 真实性测试约束

`when`方法可用于根据给定真值测试的结果来限制任务的执行。换句话说，如果给定的闭包返回`true`，只要没有其他约束条件阻止任务运行，任务就会执行：

```php
Schedule::command('emails:send')->daily()->when(function () {
    return true;
});
```

`skip`方法可以看作是`when`的逆方法。如果`skip`方法返回`true`，则定时任务不会被执行：

```php
Schedule::command('emails:send')->daily()->skip(function () {
    return true;
});
```

当使用链式`when`方法时，只有当所有`when`条件返回`true`时，预定命令才会执行。

<a name="environment-constraints"></a>
#### 环境限制

`environments`方法可用于仅在给定环境（由`APP_ENV` [环境变量](/docs/{{version}}/configuration#environment-configuration)定义）上执行任务：

```php
Schedule::command('emails:send')
    ->daily()
    ->environments(['staging', 'production']);
```

<a name="timezones"></a>
### 时区

使用`timezone`方法，您可以指定计划任务的时间应该在给定的时区内解释：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('report:generate')
    ->timezone('America/New_York')
    ->at('2:00');
```

如果您重复为所有计划任务分配相同的时区，则可以通过在应用程序的`app`配置文件中定义`schedule_timezone`选项来指定应为所有计划分配哪个时区：

```php
'timezone' => 'UTC',

'schedule_timezone' => 'America/Chicago',
```

> [!WARNING]
> 请记住，某些时区使用夏令时。当夏令时发生变化时，您的计划任务可能会运行两次甚至根本不运行。因此，我们建议尽可能避免时区调度。

<a name="preventing-task-overlaps"></a>
### 防止任务重叠

默认情况下，即使任务的前一个实例仍在运行，计划任务也会运行。为了防止这种情况，可以使用`withoutOverlapping`方法：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('emails:send')->withoutOverlapping();
```

在本例中，如果`emails:send` [Artisan命令](/docs/{{version}}/artisan)尚未运行，则每分钟运行一次。如果您的任务执行时间差异很大，从而导致您无法准确预测给定任务将花费多长时间，则`withoutOverlapping`方法特别有用。

如果需要，您可以指定“无重叠”锁定到期之前必须经过多少分钟。默认情况下，锁定将在 24 小时后过期：

```php
Schedule::command('emails:send')->withoutOverlapping(10);
```

在幕后，`withoutOverlapping`方法利用应用程序的[缓存](/docs/{{version}}/cache)来获取锁。如果需要，可以使用`schedule:clear-cache` Artisan命令清除这些缓存锁。通常，仅当任务由于意外的服务器问题而卡住时才需要这样做。

<a name="running-tasks-on-one-server"></a>
### 在一台服务器上运行任务

> [!WARNING]
> 要利用此功能，您的应用程序必须使用`database`、`memcached`、`dynamodb`或`redis`缓存驱动程序作为应用程序的默认缓存驱动程序。此外，所有服务器必须与同一中央缓存服务器通信。

如果应用程序的调度程序在多个服务器上运行，您可以将计划任务限制为仅在单个服务器上执行。例如，假设您有一个计划任务，每周五晚上生成一份新报告。如果任务计划程序在三台工作服务器上运行，则计划任务将在所有三台服务器上运行并生成报告 3 次。不好！

要指示任务只能在一台服务器上运行，请在定义计划任务时使用`onOneServer`方法。第一个获取任务的服务器将对该任务设置原子锁，以防止其他服务器同时运行相同的任务：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('report:generate')
    ->fridays()
    ->at('17:00')
    ->onOneServer();
```

要将`onOneServer`应用于所有计划任务，您可以在应用程序的`AppServiceProvider`的`boot`方法中调用`alwaysOnOneServer`方法：

```php
use Illuminate\Support\Facades\Schedule;

public function boot(): void
{
    Schedule::alwaysOnOneServer();
}
```

不带[姓名](#naming-unique-jobs)的计划关闭将被排除，并将继续在每台服务器上运行。

您可以使用`useCache`方法自定义调度程序使用的缓存存储，以获取单服务器任务所需的原子锁：

```php
Schedule::useCache('database');
```

<a name="naming-unique-jobs"></a>
#### 命名单个服务器任务

有时，您可能需要安排使用不同参数分派相同的任务，同时仍然指示Laravel在单个服务器上运行任务的每个排列。为此，您可以通过`name`方法为每个计划定义分配一个唯一的名称：

```php
Schedule::job(new CheckUptime('https://laravel.com'))
    ->name('check_uptime:laravel.com')
    ->everyFiveMinutes()
    ->onOneServer();

Schedule::job(new CheckUptime('https://vapor.laravel.com'))
    ->name('check_uptime:vapor.laravel.com')
    ->everyFiveMinutes()
    ->onOneServer();
```

同样，如果计划关闭要在一台服务器上运行，则必须为其分配一个名称：

```php
Schedule::call(fn () => User::resetApiRequestCount())
    ->name('reset-api-request-count')
    ->daily()
    ->onOneServer();
```

<a name="background-tasks"></a>
### 后台任务

默认情况下，同时安排的多个任务将根据您在`schedule`方法中定义的顺序依次执行。如果您有长时间运行的任务，这可能会导致后续任务的启动时间比预期晚得多。如果你想让任务在后台运行，让它们同时运行，你可以使用`runInBackground`方法：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('analytics:report')
    ->daily()
    ->runInBackground();
```

> [!WARNING]
> 只有通过`command`和`exec`方法调度任务时，才可以使用`runInBackground`方法。

<a name="maintenance-mode"></a>
### 维护模式

当应用程序处于[维护方式](/docs/{{version}}/configuration#maintenance-mode)时，您的应用程序的计划任务将不会运行，因为我们不希望您的任务干扰您可能在服务器上执行的任何未完成的维护。但是，如果您想强制任务在维护模式下运行，您可以在定义任务时调用`evenInMaintenanceMode`方法：

```php
Schedule::command('emails:send')->evenInMaintenanceMode();
```

<a name="pausing-scheduled-tasks"></a>
### 暂停计划任务

您可以使用`schedule:pause` Artisan命令暂时暂停计划任务处理而不更改部署的代码：

```shell
php artisan schedule:pause
```

当调度程序暂停时，不会运行任何计划任务。您可以使用`schedule:continue`命令恢复计划任务处理：

```shell
php artisan schedule:continue
```

如果任务在调度程序暂停时仍要运行，可以用`evenWhenPaused`方法标记它：

```php
Schedule::command('emails:send')->evenWhenPaused();
```

<a name="schedule-groups"></a>
### 安排团体

当定义多个类似配置的计划任务时，可以使用Laravel的任务分组功能，避免每个任务重复相同的设置。对任务进行分组可以简化代码并确保相关任务之间的一致性。

要创建一组计划任务，请调用所需的任务配置方法，然后调用`group`方法。 `group`方法接受一个闭包，负责定义共享指定配置的任务：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::daily()
    ->onOneServer()
    ->timezone('America/New_York')
    ->group(function () {
        Schedule::command('emails:send --force');
        Schedule::command('emails:prune');
    });
```

<a name="running-the-scheduler"></a>
## 运行调度程序

现在我们已经学习了如何定义计划任务，让我们讨论如何在我们的服务器上实际运行它们。 `schedule:run` Artisan命令将评估您所有的计划任务，并根据服务器的当前时间确定是否需要运行它们。

因此，当使用Laravel的调度程序时，我们只需要向我们的服务器添加一个每分钟运行`schedule:run`命令的 cron 配置条目即可。如果您不知道如何向您的服务器添加 cron 条目，请考虑使用托管平台，例如[Laravel Cloud](https://cloud.laravel.com)，它可以为您管理计划任务的执行：

```shell
* * * * * cd /path-to-your-project && php artisan schedule:run >> /dev/null 2>&1
```

<a name="sub-minute-scheduled-tasks"></a>
### 亚分钟计划任务

在大多数操作系统上，cron 任务仅限于每分钟最多运行一次。然而，Laravel的调度程序允许您安排任务以更频繁的间隔运行，甚至每秒运行一次：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::call(function () {
    DB::table('recent_users')->delete();
})->everySecond();
```

当您的应用程序中定义了亚分钟任务时，`schedule:run`命令将继续运行直到当前分钟结束，而不是立即退出。这允许命令在一分钟内调用所有必需的亚分钟任务。

由于运行时间比预期时间长的亚分钟任务可能会延迟稍后亚分钟任务的执行，因此建议所有亚分钟任务分派队列任务或后台命令来处理实际的任务处理：

```php
use App\Jobs\DeleteRecentUsers;

Schedule::job(new DeleteRecentUsers)->everyTenSeconds();

Schedule::command('users:delete')->everyTenSeconds()->runInBackground();
```

<a name="interrupting-sub-minute-tasks"></a>
#### 中断亚分钟任务

由于在定义亚分钟任务时`schedule:run`命令会在调用的整个分钟内运行，因此您有时可能需要在部署应用程序时中断该命令。否则，已经运行的`schedule:run`命令的实例将继续使用应用程序之前部署的代码，直到当前分钟结束。

要中断正在进行的`schedule:run`调用，您可以将`schedule:interrupt`命令添加到应用程序的部署脚本中。应在应用程序完成部署后调用此命令：

```shell
php artisan schedule:interrupt
```

<a name="running-the-scheduler-locally"></a>
### 在本地运行调度程序

通常，您不会将调度程序 cron 条目添加到本地开发计算机。相反，您可以使用`schedule:work` Artisan命令。该命令将在前台运行并每分钟调用调度程序，直到您终止该命令。当定义了亚分钟任务时，调度程序将在每分钟内继续运行以处理这些任务：

```shell
php artisan schedule:work
```

<a name="task-output"></a>
## 任务输出

Laravel调度程序提供了几种方便的方法来处理调度任务生成的输出。首先，使用`sendOutputTo`方法，您可以将输出发送到文件以供以后检查：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('emails:send')
    ->daily()
    ->sendOutputTo($filePath);
```

如果你想将输出附加到给定的文件中，你可以使用`appendOutputTo`方法：

```php
Schedule::command('emails:send')
    ->daily()
    ->appendOutputTo($filePath);
```

使用`emailOutputTo`方法，您可以将输出通过电子邮件发送到您选择的电子邮件地址。在通过电子邮件发送任务输出之前，您应该配置Laravel的[电子邮件服务](/docs/{{version}}/mail)：

```php
Schedule::command('report:generate')
    ->daily()
    ->sendOutputTo($filePath)
    ->emailOutputTo('taylor@example.com');
```

如果您只想在计划的Artisan或系统命令以非零退出代码终止时通过电子邮件发送输出，请使用`emailOutputOnFailure`方法：

```php
Schedule::command('report:generate')
    ->daily()
    ->emailOutputOnFailure('taylor@example.com');
```

> [!WARNING]
> `emailOutputTo`、`emailOutputOnFailure`、`sendOutputTo`、`appendOutputTo`方法是`command`、`exec`方法所独有的。

<a name="task-hooks"></a>
## 任务钩子

使用`before`和`after`方法可以指定定时任务执行前后执行的代码：

```php
use Illuminate\Support\Facades\Schedule;

Schedule::command('emails:send')
    ->daily()
    ->before(function () {
        // The task is about to execute...
    })
    ->after(function () {
        // The task has executed...
    });
```

`onSuccess`和`onFailure`方法允许您指定计划任务成功或失败时执行的代码。失败表示预定的Artisan或系统命令以非零退出代码终止：

```php
Schedule::command('emails:send')
    ->daily()
    ->onSuccess(function () {
        // The task succeeded...
    })
    ->onFailure(function () {
        // The task failed...
    });
```

如果您的命令有可用的输出，您可以通过类型提示将`Illuminate\Support\Stringable`实例作为钩子闭包定义的`$output`参数，在`after`、`onSuccess`或`onFailure`钩子中访问它：

```php
use Illuminate\Support\Stringable;

Schedule::command('emails:send')
    ->daily()
    ->onSuccess(function (Stringable $output) {
        // The task succeeded...
    })
    ->onFailure(function (Stringable $output) {
        // The task failed...
    });
```

<a name="pinging-urls"></a>
#### Ping URL

使用`pingBefore`和`thenPing`方法，调度程序可以在任务执行之前或之后自动 ping 给定的 URL。此方法对于通知外部服务（例如[使者](https://envoyer.io)）您的计划任务正在开始或已完成执行非常有用：

```php
Schedule::command('emails:send')
    ->daily()
    ->pingBefore($url)
    ->thenPing($url);
```

仅当任务成功或失败时，才可以使用`pingOnSuccess`和`pingOnFailure`方法来 ping 给定的 URL。失败表示预定的Artisan或系统命令以非零退出代码终止：

```php
Schedule::command('emails:send')
    ->daily()
    ->pingOnSuccess($successUrl)
    ->pingOnFailure($failureUrl);
```

仅当给定条件为`true`时，才可以使用`pingBeforeIf`、`thenPingIf`、`pingOnSuccessIf`和`pingOnFailureIf`方法来 ping 给定 URL：

```php
Schedule::command('emails:send')
    ->daily()
    ->pingBeforeIf($condition, $url)
    ->thenPingIf($condition, $url);

Schedule::command('emails:send')
    ->daily()
    ->pingOnSuccessIf($condition, $successUrl)
    ->pingOnFailureIf($condition, $failureUrl);
```

<a name="events"></a>
## 事件

Laravel在调度过程中调度多种[事件](/docs/{{version}}/events)。您可以[定义监听者](/docs/{{version}}/events)参加以下任何事件：

<div class="overflow-auto">

| 事件名称                                                  |
| ----------------------------------------------------------- |
| `Illuminate\Console\Events\ScheduledTaskStarting`           |
| `Illuminate\Console\Events\ScheduledTaskFinished`           |
| `Illuminate\Console\Events\ScheduledBackgroundTaskFinished` |
| `Illuminate\Console\Events\ScheduledTaskSkipped`            |
| `Illuminate\Console\Events\ScheduledTaskFailed`             |

</div>
