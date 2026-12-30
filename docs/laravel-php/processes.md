# 进程

- [简介](#introduction)
- [调用进程](#invoking-processes)
    - [进程选项](#process-options)
    - [过程输出](#process-output)
    - [管道](#process-pipelines)
- [异步进程](#asynchronous-processes)
    - [进程 ID 和信号](#process-ids-and-signals)
    - [异步进程输出](#asynchronous-process-output)
    - [异步进程超时](#asynchronous-process-timeouts)
- [并发进程](#concurrent-processes)
    - [命名池进程](#naming-pool-processes)
    - [池进程 ID 和信号](#pool-process-ids-and-signals)
- [测试](#testing)
    - [伪造流程](#faking-processes)
    - [伪造具体流程](#faking-specific-processes)
    - [伪造流程序列](#faking-process-sequences)
    - [伪造异步进程生命周期](#faking-asynchronous-process-lifecycles)
    - [可用断言](#available-assertions)
    - [防止杂散进程](#preventing-stray-processes)

<a name="introduction"></a>
## 简介

Laravel围绕[Symfony 流程组件](https://symfony.com/doc/current/components/process.html)提供了一个富有表现力的、最小的API，使您可以方便地从Laravel应用程序调用外部进程。 Laravel的流程功能专注于最常见的用例和美妙的开发者体验。

<a name="invoking-processes"></a>
## 调用进程

要调用流程，您可以使用`Process`门面提供的`run`和`start`方法。 `run`方法会调用进程并等待进程执行完毕，而`start`方法用于异步进程执行。我们将在本文档中研究这两种方法。首先，我们来看看如何调用基本的同步进程并检查其结果：

```php
use Illuminate\Support\Facades\Process;

$result = Process::run('ls -la');

return $result->output();
```

当然，`run`方法返回的`Illuminate\Contracts\Process\ProcessResult`实例提供了多种有用的方法，可用于检查处理结果：

```php
$result = Process::run('ls -la');

$result->command();
$result->successful();
$result->failed();
$result->output();
$result->errorOutput();
$result->exitCode();
```

<a name="throwing-exceptions"></a>
#### 抛出异常

如果你有一个处理结果，并且希望在退出代码大于零（从而表明失败）时抛出`Illuminate\Process\Exceptions\ProcessFailedException`的实例，则可以使用`throw`和`throwIf`方法。如果过程没有失败，则返回`ProcessResult`实例：

```php
$result = Process::run('ls -la')->throw();

$result = Process::run('ls -la')->throwIf($condition);
```

<a name="process-options"></a>
### 进程选项

当然，您可能需要在调用进程之前自定义进程的行为。值得庆幸的是，Laravel允许您调整各种进程功能，例如工作目录、超时和环境变量。

<a name="working-directory-path"></a>
#### 工作目录路径

您可以使用`path`方法来指定进程的工作目录。如果不调用该方法，进程将继承当前执行的PHP脚本的工作目录：

```php
$result = Process::path(__DIR__)->run('ls -la');
```

<a name="input"></a>
#### 输入

您可以使用`input`方法通过流程的“标准输入”提供输入：

```php
$result = Process::input('Hello World')->run('cat');
```

<a name="timeouts"></a>
#### 超时

默认情况下，进程执行超过60秒后会抛出`Illuminate\Process\Exceptions\ProcessTimedOutException`实例。但是，您可以通过`timeout`方法自定义此行为：

```php
$result = Process::timeout(120)->run('bash import.sh');
```

`timeout`和`idleTimeout`方法也接受`CarbonInterval`个实例：

```php
use function Illuminate\Support\minutes;

$result = Process::timeout(minutes(2))->run('bash import.sh');
```

或者，如果您想完全禁用进程超时，您可以调用`forever`方法：

```php
$result = Process::forever()->run('bash import.sh');
```

`idleTimeout`方法可用于指定进程可以运行而不返回任何输出的最大秒数：

```php
$result = Process::timeout(60)->idleTimeout(30)->run('bash import.sh');
```

<a name="environment-variables"></a>
#### 环境变量

环境变量可以通过`env`方法提供给进程。被调用的进程还将继承系统定义的所有环境变量：

```php
$result = Process::forever()
    ->env(['IMPORT_PATH' => __DIR__])
    ->run('bash import.sh');
```

如果您希望从调用的进程中删除继承的环境变量，您可以为该环境变量提供值`false`：

```php
$result = Process::forever()
    ->env(['LOAD_PATH' => false])
    ->run('bash import.sh');
```

<a name="tty-mode"></a>
#### 电传打字机模式

`tty`方法可用于为您的进程启用 TTY 模式。 TTY 模式将进程的输入和输出连接到程序的输入和输出，允许您的进程将 Vim 或 Nano 等编辑器作为进程打开：

```php
Process::forever()->tty()->run('vim');
```

> [!WARNING]
> Windows 不支持 TTY 模式。

<a name="process-output"></a>
### 过程输出

如前所述，可以使用进程结果上的`output`（stdout）和`errorOutput`（stderr）方法来访问进程输出：

```php
use Illuminate\Support\Facades\Process;

$result = Process::run('ls -la');

echo $result->output();
echo $result->errorOutput();
```

然而，也可以通过将闭包作为第二个参数传递给`run`方法来实时收集输出。闭包将接收两个参数：输出的“类型”（`stdout`或`stderr`）和输出字符串本身：

```php
$result = Process::run('ls -la', function (string $type, string $output) {
    echo $output;
});
```

Laravel还提供`seeInOutput`和`seeInErrorOutput`方法，它们提供了一种便捷的方法来确定给定字符串是否包含在进程的输出中：

```php
if (Process::run('ls -la')->seeInOutput('laravel')) {
    // ...
}
```

<a name="disabling-process-output"></a>
#### 禁用进程输出

如果您的进程正在写入大量您不感兴趣的输出，您可以通过完全禁用输出检索来节省内存。为此，请在构建流程时调用`quietly`方法：

```php
use Illuminate\Support\Facades\Process;

$result = Process::quietly()->run('bash import.sh');
```

<a name="process-pipelines"></a>
### 管道

有时您可能希望将一个进程的输出作为另一进程的输入。这通常称为将一个进程的输出“管道”到另一个进程中。 `Process`门面提供的`pipe`方法使这很容易实现。 `pipe`方法将同步执行管道进程，并返回管道中最后一个进程的进程结果：

```php
use Illuminate\Process\Pipe;
use Illuminate\Support\Facades\Process;

$result = Process::pipe(function (Pipe $pipe) {
    $pipe->command('cat example.txt');
    $pipe->command('grep -i "laravel"');
});

if ($result->successful()) {
    // ...
}
```

如果您不需要自定义组成管道的各个进程，您可以简单地将命令字符串数组传递给`pipe`方法：

```php
$result = Process::pipe([
    'cat example.txt',
    'grep -i "laravel"',
]);
```

通过将闭包作为第二个参数传递给`pipe`方法，可以实时收集过程输出。闭包将接收两个参数：输出的“类型”（`stdout`或`stderr`）和输出字符串本身：

```php
$result = Process::pipe(function (Pipe $pipe) {
    $pipe->command('cat example.txt');
    $pipe->command('grep -i "laravel"');
}, function (string $type, string $output) {
    echo $output;
});
```

Laravel还允许您通过`as`方法为管道内的每个进程分配字符串键。这个键也会被传递给`pipe`方法提供的输出闭包，让你确定输出属于哪个进程：

```php
$result = Process::pipe(function (Pipe $pipe) {
    $pipe->as('first')->command('cat example.txt');
    $pipe->as('second')->command('grep -i "laravel"');
}, function (string $type, string $output, string $key) {
    // ...
});
```

<a name="asynchronous-processes"></a>
## 异步进程

`run`方法同步调用流程，而`start`方法可以用于异步调用流程。这允许您的应用程序在进程在后台运行时继续执行其他任务。一旦进程被调用，您可以使用`running`方法来判断进程是否仍在运行：

```php
$process = Process::timeout(120)->start('bash import.sh');

while ($process->running()) {
    // ...
}

$result = $process->wait();
```

您可能已经注意到，您可以调用`wait`方法来等待进程执行完毕并检索`ProcessResult`实例：

```php
$process = Process::timeout(120)->start('bash import.sh');

// ...

$result = $process->wait();
```

<a name="process-ids-and-signals"></a>
### 进程 ID 和信号

`id`方法可用于检索操作系统分配的正在运行的进程的进程ID：

```php
$process = Process::start('bash import.sh');

return $process->id();
```

您可以使用`signal`方法向正在运行的进程发送“信号”。预定义的信号常数列表可以在[PHP 文档](https://www.php.net/manual/en/pcntl.constants.php)中找到：

```php
$process->signal(SIGUSR2);
```

<a name="asynchronous-process-output"></a>
### 异步进程输出

当异步进程运行时，您可以使用`output`和`errorOutput`方法访问其整个当前输出；但是，您可以使用`latestOutput`和`latestErrorOutput`来访问自上次检索输出以来发生的进程的输出：

```php
$process = Process::timeout(120)->start('bash import.sh');

while ($process->running()) {
    echo $process->latestOutput();
    echo $process->latestErrorOutput();

    sleep(1);
}
```

与`run`方法一样，也可以通过将闭包作为第二个参数传递给`start`方法来实时收集异步进程的输出。闭包将接收两个参数：输出的“类型”（`stdout`或`stderr`）和输出字符串本身：

```php
$process = Process::start('bash import.sh', function (string $type, string $output) {
    echo $output;
});

$result = $process->wait();
```

您可以根据进程的输出使用`waitUntil`方法来停止等待，而不是等到进程完成。当`waitUntil`方法的闭包返回`true`时，Laravel将停止等待进程完成：

```php
$process = Process::start('bash import.sh');

$process->waitUntil(function (string $type, string $output) {
    return $output === 'Ready...';
});
```

<a name="asynchronous-process-timeouts"></a>
### 异步进程超时

当异步进程运行时，您可以使用`ensureNotTimedOut`方法验证进程是否超时。如果进程超时，此方法将抛出[超时异常](#timeouts)：

```php
$process = Process::timeout(120)->start('bash import.sh');

while ($process->running()) {
    $process->ensureNotTimedOut();

    // ...

    sleep(1);
}
```

<a name="concurrent-processes"></a>
## 并发进程

Laravel还可以轻松管理并发、异步进程池，使您可以轻松地同时执行许多任务。首先，调用`pool`方法，该方法接受一个接收`Illuminate\Process\Pool`实例的闭包。

在此闭包中，您可以定义属于池的进程。一旦通过`start`方法启动进程池，就可以通过`running`方法访问正在运行的进程[收藏](/docs/{{version}}/collections)：

```php
use Illuminate\Process\Pool;
use Illuminate\Support\Facades\Process;

$pool = Process::pool(function (Pool $pool) {
    $pool->path(__DIR__)->command('bash import-1.sh');
    $pool->path(__DIR__)->command('bash import-2.sh');
    $pool->path(__DIR__)->command('bash import-3.sh');
})->start(function (string $type, string $output, int $key) {
    // ...
});

while ($pool->running()->isNotEmpty()) {
    // ...
}

$results = $pool->wait();
```

如您所见，您可以等待所有池进程执行完毕并通过`wait`方法解析其结果。 `wait`方法返回一个数组可访问对象，允许您通过其键访问池中每个进程的`ProcessResult`实例：

```php
$results = $pool->wait();

echo $results[0]->output();
```

或者，为了方便起见，可以使用`concurrently`方法来启动异步进程池并立即等待其结果。当与PHP的数组解构功能结合使用时，这可以提供特别富有表现力的语法：

```php
[$first, $second, $third] = Process::concurrently(function (Pool $pool) {
    $pool->path(__DIR__)->command('ls -la');
    $pool->path(app_path())->command('ls -la');
    $pool->path(storage_path())->command('ls -la');
});

echo $first->output();
```

<a name="naming-pool-processes"></a>
### 命名池进程

通过数字键访问进程池结果的表现力不太好；因此，Laravel允许您通过`as`方法为池中的每个进程分配字符串键。这个键也会被传递给提供给`start`方法的闭包，让你确定输出属于哪个进程：

```php
$pool = Process::pool(function (Pool $pool) {
    $pool->as('first')->command('bash import-1.sh');
    $pool->as('second')->command('bash import-2.sh');
    $pool->as('third')->command('bash import-3.sh');
})->start(function (string $type, string $output, string $key) {
    // ...
});

$results = $pool->wait();

return $results['first']->output();
```

<a name="pool-process-ids-and-signals"></a>
### 池进程 ID 和信号

由于进程池的`running`方法提供了池内所有调用进程的集合，因此您可以轻松访问底层池进程ID：

```php
$processIds = $pool->running()->map->id();
```

并且，为了方便起见，您可以调用进程池上的`signal`方法来向池中的每个进程发送信号：

```php
$pool->signal(SIGUSR2);
```

<a name="testing"></a>
## 测试

许多Laravel服务提供了帮助您轻松且富有表现力地编写测试的功能，Laravel的流程服务也不例外。 `Process`门面的`fake`方法允许您指示Laravel在调用流程时返回存根/虚拟结果。

<a name="faking-processes"></a>
### 伪造流程

为了探索Laravel模拟进程的能力，让我们想象一条调用进程的路由：

```php
use Illuminate\Support\Facades\Process;
use Illuminate\Support\Facades\Route;

Route::get('/import', function () {
    Process::run('bash import.sh');

    return 'Import complete!';
});
```

测试此路由时，我们可以通过不带任何参数调用`Process`门面上的`fake`方法来指示Laravel为每个调用的进程返回一个假的、成功的进程结果。此外，我们甚至可以[断言](#available-assertions)指定一个进程已“运行”：

```php tab=Pest
<?php

use Illuminate\Contracts\Process\ProcessResult;
use Illuminate\Process\PendingProcess;
use Illuminate\Support\Facades\Process;

test('process is invoked', function () {
    Process::fake();

    $response = $this->get('/import');

    // Simple process assertion...
    Process::assertRan('bash import.sh');

    // Or, inspecting the process configuration...
    Process::assertRan(function (PendingProcess $process, ProcessResult $result) {
        return $process->command === 'bash import.sh' &&
               $process->timeout === 60;
    });
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Contracts\Process\ProcessResult;
use Illuminate\Process\PendingProcess;
use Illuminate\Support\Facades\Process;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_process_is_invoked(): void
    {
        Process::fake();

        $response = $this->get('/import');

        // Simple process assertion...
        Process::assertRan('bash import.sh');

        // Or, inspecting the process configuration...
        Process::assertRan(function (PendingProcess $process, ProcessResult $result) {
            return $process->command === 'bash import.sh' &&
                   $process->timeout === 60;
        });
    }
}
```

正如所讨论的，在`Process`门面上调用`fake`方法将指示Laravel始终返回成功的处理结果，但没有输出。但是，您可以使用`Process`门面的`result`方法轻松指定模拟进程的输出和退出代码：

```php
Process::fake([
    '*' => Process::result(
        output: 'Test output',
        errorOutput: 'Test error output',
        exitCode: 1,
    ),
]);
```

<a name="faking-specific-processes"></a>
### 伪造具体流程

正如您在前面的示例中可能已经注意到的，`Process`门面允许您通过将数组传递给`fake`方法来为每个进程指定不同的假结果。

数组的键应该代表您希望模拟的命令模式及其相关结果。 `*`字符可以用作通配符。任何未被模拟的进程命令都将被实际调用。您可以使用`Process`facade的`result`方法来为这些命令构造存根/假结果：

```php
Process::fake([
    'cat *' => Process::result(
        output: 'Test "cat" output',
    ),
    'ls *' => Process::result(
        output: 'Test "ls" output',
    ),
]);
```

如果您不需要自定义模拟进程的退出代码或错误输出，您可能会发现将模拟进程结果指定为简单字符串更方便：

```php
Process::fake([
    'cat *' => 'Test "cat" output',
    'ls *' => 'Test "ls" output',
]);
```

<a name="faking-process-sequences"></a>
### 伪造流程序列

如果您正在测试的代码使用同一命令调用多个进程，您可能希望为每个进程调用分配不同的假进程结果。您可以通过`Process`门面的`sequence`方法来完成此操作：

```php
Process::fake([
    'ls *' => Process::sequence()
        ->push(Process::result('First invocation'))
        ->push(Process::result('Second invocation')),
]);
```

<a name="faking-asynchronous-process-lifecycles"></a>
### 伪造异步进程生命周期

到目前为止，我们主要讨论了使用`run`方法同步调用的模拟流程。然而，如果您尝试测试与通过`start`调用的异步进程交互的代码，您可能需要一种更复杂的方法来描述您的虚假进程。

例如，让我们想象以下与异步进程交互的路由：

```php
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Route;

Route::get('/import', function () {
    $process = Process::start('bash import.sh');

    while ($process->running()) {
        Log::info($process->latestOutput());
        Log::info($process->latestErrorOutput());
    }

    return 'Done';
});
```

为了正确地模拟这个过程，我们需要能够描述`running`方法应该返回`true`多少次。此外，我们可能想要指定应按顺序返回的多行输出。为了实现这一点，我们可以使用`Process`门面的`describe`方法：

```php
Process::fake([
    'bash import.sh' => Process::describe()
        ->output('First line of standard output')
        ->errorOutput('First line of error output')
        ->output('Second line of standard output')
        ->exitCode(0)
        ->iterations(3),
]);
```

让我们深入研究上面的例子。使用`output`和`errorOutput`方法，我们可以指定按顺序返回的多行输出。 `exitCode`方法可用于指定模拟进程的最终退出代码。最后，`iterations`方法可以用来指定`running`方法应该返回`true`的次数。

<a name="available-assertions"></a>
### 可用断言

如[之前讨论过](#faking-processes)、Laravel为您的功能测试提供了多个过程断言。我们将在下面讨论每一个断言。

<a name="assert-process-ran"></a>
#### 断言兰

断言指定的进程已被调用：

```php
use Illuminate\Support\Facades\Process;

Process::assertRan('ls -la');
```

当使用参数数组调用进程时，您可以将相同的数组传递给断言：

```php
Process::assertRan(['php', 'artisan', 'migrate']);
```

`assertRanTimes`和`assertDidntRun`方法也接受数组命令。

`assertRan`方法还接受一个闭包，它将接收一个流程实例和流程结果，允许您检查流程的配置选项。如果这个闭包返回`true`，则断言将“通过”：

```php
Process::assertRan(fn ($process, $result) =>
    $process->command === 'ls -la' &&
    $process->path === __DIR__ &&
    $process->timeout === 60
);
```

传递给`assertRan`闭包的`$process`是`Illuminate\Process\PendingProcess`的实例，而`$result`是`Illuminate\Contracts\Process\ProcessResult`的实例。

<a name="assert-process-didnt-run"></a>
#### 断言没有运行

断言给定进程未被调用：

```php
use Illuminate\Support\Facades\Process;

Process::assertDidntRun('ls -la');
```

与`assertRan`方法一样，`assertDidntRun`方法也接受一个闭包，它将接收一个流程实例和流程结果，允许您检查流程的配置选项。如果这个闭包返回`true`，则断言将“失败”：

```php
Process::assertDidntRun(fn (PendingProcess $process, ProcessResult $result) =>
    $process->command === 'ls -la'
);
```

<a name="assert-process-ran-times"></a>
#### 断言RanTimes

断言给定进程被调用给定次数：

```php
use Illuminate\Support\Facades\Process;

Process::assertRanTimes('ls -la', times: 3);
```

`assertRanTimes`方法还接受一个闭包，它将接收`PendingProcess`和`ProcessResult`的实例，允许您检查进程的配置选项。如果此闭包返回`true`并且该进程被调用指定次数，则断言将“通过”：

```php
Process::assertRanTimes(function (PendingProcess $process, ProcessResult $result) {
    return $process->command === 'ls -la';
}, times: 3);
```

<a name="assert-processes-ran-in-order"></a>
#### 断言RanInOrder

断言进程按给定顺序调用：

```php
Process::assertRanInOrder([
    'git fetch',
    'composer install',
]);
```

`assertRanInOrder`方法接受命令字符串、命令参数数组或像其他进程断言一样的闭包。

<a name="preventing-stray-processes"></a>
### 防止杂散进程

如果您想确保在您的单个测试或完整测试套件中所有调用的进程都是模拟的，您可以调用`preventStrayProcesses`方法。调用此方法后，任何没有相应假结果的进程都会抛出异常，而不是启动实际进程：

```php
use Illuminate\Support\Facades\Process;

Process::preventStrayProcesses();

Process::fake([
    'ls *' => 'Test output...',
]);

// Fake response is returned...
Process::run('ls -la');

// An exception is thrown...
Process::run('bash import.sh');
```
