# 控制台测试

- [简介](#introduction)
- [成功/失败期望](#success-failure-expectations)
- [输入/输出期望](#input-output-expectations)
- [控制台事件](#console-events)

<a name="introduction"></a>
## 简介

除了简化 HTTP 测试之外，Laravel还提供了一个简单的 API 来测试您的应用程序的[自定义控制台命令](/docs/{{version}}/artisan)。

<a name="success-failure-expectations"></a>
## 成功/失败期望

首先，让我们探讨如何对Artisan命令的退出代码进行断言。为了实现这一点，我们将使用`artisan`方法从我们的测试中调用Artisan命令。然后，我们将使用`assertExitCode`方法来断言命令已完成并带有给定的退出代码：

```php tab=Pest
test('console command', function () {
    $this->artisan('inspire')->assertExitCode(0);
});
```

```php tab=PHPUnit
/**
 * Test a console command.
 */
public function test_console_command(): void
{
    $this->artisan('inspire')->assertExitCode(0);
}
```

您可以使用`assertNotExitCode`方法来断言命令没有以给定的退出代码退出：

```php
$this->artisan('inspire')->assertNotExitCode(1);
```

当然，所有终端命令通常在成功时以状态代码`0`退出，在不成功时以非零退出代码退出。因此，为了方便起见，您可以使用`assertSuccessful`和`assertFailed`断言来断言给定命令是否以成功的退出代码退出：

```php
$this->artisan('inspire')->assertSuccessful();

$this->artisan('inspire')->assertFailed();
```

<a name="input-output-expectations"></a>
## 输入/输出期望

Laravel允许您使用`expectsQuestion`方法轻松“模拟”控制台命令的用户输入。另外，您可以使用`assertExitCode`和`expectsOutput`方法指定控制台命令希望输出的退出代码和文本。例如，考虑以下控制台命令：

```php
Artisan::command('question', function () {
    $name = $this->ask('What is your name?');

    $language = $this->choice('Which language do you prefer?', [
        'PHP',
        'Ruby',
        'Python',
    ]);

    $this->line('Your name is '.$name.' and you prefer '.$language.'.');
});
```

您可以通过以下测试来测试该命令：

```php tab=Pest
test('console command', function () {
    $this->artisan('question')
        ->expectsQuestion('What is your name?', 'Taylor Otwell')
        ->expectsQuestion('Which language do you prefer?', 'PHP')
        ->expectsOutput('Your name is Taylor Otwell and you prefer PHP.')
        ->doesntExpectOutput('Your name is Taylor Otwell and you prefer Ruby.')
        ->assertExitCode(0);
});
```

```php tab=PHPUnit
/**
 * Test a console command.
 */
public function test_console_command(): void
{
    $this->artisan('question')
        ->expectsQuestion('What is your name?', 'Taylor Otwell')
        ->expectsQuestion('Which language do you prefer?', 'PHP')
        ->expectsOutput('Your name is Taylor Otwell and you prefer PHP.')
        ->doesntExpectOutput('Your name is Taylor Otwell and you prefer Ruby.')
        ->assertExitCode(0);
}
```

如果您使用[Laravel 提示](/docs/{{version}}/prompts)提供的`search`或`multisearch`函数，则可以使用`expectsSearch`断言来模拟用户的输入、搜索结果和选择：

```php tab=Pest
test('console command', function () {
    $this->artisan('example')
        ->expectsSearch('What is your name?', search: 'Tay', answers: [
            'Taylor Otwell',
            'Taylor Swift',
            'Darian Taylor'
        ], answer: 'Taylor Otwell')
        ->assertExitCode(0);
});
```

```php tab=PHPUnit
/**
 * Test a console command.
 */
public function test_console_command(): void
{
    $this->artisan('example')
        ->expectsSearch('What is your name?', search: 'Tay', answers: [
            'Taylor Otwell',
            'Taylor Swift',
            'Darian Taylor'
        ], answer: 'Taylor Otwell')
        ->assertExitCode(0);
}
```

您还可以使用`doesntExpectOutput`方法断言控制台命令不会生成任何输出：

```php tab=Pest
test('console command', function () {
    $this->artisan('example')
        ->doesntExpectOutput()
        ->assertExitCode(0);
});
```

```php tab=PHPUnit
/**
 * Test a console command.
 */
public function test_console_command(): void
{
    $this->artisan('example')
        ->doesntExpectOutput()
        ->assertExitCode(0);
}
```

`expectsOutputToContain`和`doesntExpectOutputToContain`方法可用于对输出的一部分进行断言：

```php tab=Pest
test('console command', function () {
    $this->artisan('example')
        ->expectsOutputToContain('Taylor')
        ->assertExitCode(0);
});
```

```php tab=PHPUnit
/**
 * Test a console command.
 */
public function test_console_command(): void
{
    $this->artisan('example')
        ->expectsOutputToContain('Taylor')
        ->assertExitCode(0);
}
```

<a name="confirmation-expectations"></a>
#### 确认期望

当编写一个需要以“是”或“否”答案形式确认的命令时，可以使用`expectsConfirmation`方法：

```php
$this->artisan('module:import')
    ->expectsConfirmation('Do you really wish to run this command?', 'no')
    ->assertExitCode(1);
```

<a name="table-expectations"></a>
#### 表期望

如果您的命令使用Artisan的`table`方法显示信息表，则编写整个表的输出期望可能会很麻烦。相反，您可以使用`expectsTable`方法。此方法接受表的标题作为其第一个参数，表的数据作为其第二个参数：

```php
$this->artisan('users:all')
    ->expectsTable([
        'ID',
        'Email',
    ], [
        [1, 'taylor@example.com'],
        [2, 'abigail@example.com'],
    ]);
```

<a name="console-events"></a>
## 控制台事件

默认情况下，运行应用程序测试时不会调度`Illuminate\Console\Events\CommandStarting`和`Illuminate\Console\Events\CommandFinished`事件。但是，您可以通过将`Illuminate\Foundation\Testing\WithConsoleEvents`trait添加到类中来为给定的测试类启用这些事件：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\WithConsoleEvents;

pest()->use(WithConsoleEvents::class);

// ...
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\WithConsoleEvents;
use Tests\TestCase;

class ConsoleEventTest extends TestCase
{
    use WithConsoleEvents;

    // ...
}
```
