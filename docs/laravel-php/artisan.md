# Artisan 控制台

- [简介](#introduction)
    - [修补匠 (REPL)](#tinker)
- [编写命令](#writing-commands)
    - [生成命令](#generating-commands)
    - [命令结构](#command-structure)
    - [关闭命令](#closure-commands)
    - [可隔离命令](#isolatable-commands)
- [定义输入期望](#defining-input-expectations)
    - [论点](#arguments)
    - [选项](#options)
    - [输入数组](#input-arrays)
    - [输入说明](#input-descriptions)
    - [提示缺少输入](#prompting-for-missing-input)
- [命令输入/输出](#command-io)
    - [检索输入](#retrieving-input)
    - [提示输入](#prompting-for-input)
    - [写入输出](#writing-output)
- [注册命令](#registering-commands)
- [以编程方式执行命令](#programmatically-executing-commands)
    - [从其他命令调用命令](#calling-commands-from-other-commands)
- [信号处理](#signal-handling)
- [开发命令](#the-dev-command)
    - [定制开发流程](#customizing-dev-processes)
    - [过滤开发流程](#filtering-dev-processes)
- [存根定制](#stub-customization)
- [事件](#events)

<a name="introduction"></a>
## 简介

Artisan是Laravel附带的命令行界面。 Artisan作为`artisan`脚本存在于应用程序的根目录中，并提供了许多在构建应用程序时可以使用的有用命令。要查看所有可用的Artisan命令列表，您可以使用`list`命令：

```shell
php artisan list
```

每个命令还包括一个“帮助”屏幕，显示并描述命令的可用参数和选项。要查看帮助屏幕，请在命令名称前加上`help`：

```shell
php artisan help migrate
```

<a name="laravel-sail"></a>
#### Laravel Sail

如果您使用[Laravel Sail](/docs/{{version}}/sail)作为本地开发环境，请记住使用`sail`命令行来调用Artisan命令。 Sail将在应用程序的 Docker 容器中执行Artisan命令：

```shell
./vendor/bin/sail artisan list
```

<a name="tinker"></a>
### 修补匠 (REPL)

[Laravel 修补匠](https://github.com/laravel/tinker)是针对Laravel框架的强大REPL，由[心理SH](https://github.com/bobthecow/psysh)包提供支持。

<a name="installation"></a>
#### 安装

所有Laravel个应用程序默认包含 Tinker。但是，如果您之前已将 Tinker 从应用程序中删除，则可以使用Composer安装它：

```shell
composer require laravel/tinker
```

> [!NOTE]
> 在与Laravel应用程序交互时寻找热重载、多行代码编辑和自动完成功能？看看[廷克韦尔](https://tinkerwell.app)！

<a name="usage"></a>
#### 用途

Tinker 允许您在命令行上与整个Laravel应用程序进行交互，包括您的Eloquent模型、任务、事件等。进入Tinker环境，运行`tinker` Artisan命令：

```shell
php artisan tinker
```

您可以使用`vendor:publish`命令发布Tinker的配置文件：

```shell
php artisan vendor:publish --provider="Laravel\Tinker\TinkerServiceProvider"
```

> [!WARNING]
> `Dispatchable`类中的`dispatch`辅助函数和`dispatch`方法依赖于垃圾回收将任务放入队列。因此，在使用Tinker时，应该使用`Bus::dispatch`或`Queue::push`来调度任务。

<a name="command-allow-list"></a>
#### 命令允许列表

Tinker 利用“允许”列表来确定允许在其 shell 中运行哪些Artisan命令。默认情况下，可以运行`clear-compiled`、`down`、`env`、`inspire`、`migrate`、`migrate:install`、`up`、`optimize`命令。如果您想允许更多命令，您可以将它们添加到`tinker.php`配置文件中的`commands`数组中：

```php
'commands' => [
    // App\Console\Commands\ExampleCommand::class,
],
```

<a name="classes-that-should-not-be-aliased"></a>
#### 不应使用别名的类

通常，当您在 Tinker 中与类交互时，Tinker 会自动为类添加别名。但是，您可能希望永远不要为某些类添加别名。您可以通过在`tinker.php`配置文件的`dont_alias`数组中列出类来完成此操作：

```php
'dont_alias' => [
    App\Models\User::class,
],
```

<a name="writing-commands"></a>
## 编写命令

除了Artisan提供的命令外，您还可以构建自己的自定义命令。命令一般存放在`app/Console/Commands`目录下；不过，您可以自由选择自己的存储位置，只要您指示Laravel至[扫描其他目录是否有Artisan条命令](#registering-commands)即可。

<a name="generating-commands"></a>
### 生成命令

要创建新命令，可以使用`make:command` Artisan命令。该命令会在`app/Console/Commands`目录下创建一个新的命令类。如果您的应用程序中不存在该目录，请不要担心 - 它将在您第一次运行`make:command` Artisan命令时创建：

```shell
php artisan make:command SendEmails
```

<a name="command-structure"></a>
### 命令结构

生成命令后，您应该使用`Signature`和`Description`属性定义命令的签名和描述。 `Signature`属性还允许您定义[你的命令的输入期望](#defining-input-expectations)。当你的命令执行时，`handle`方法将会被调用。您可以将命令逻辑放入此方法中。

让我们看一个示例命令。请注意，我们可以通过命令的`handle`方法请求我们需要的任何依赖项。 Laravel [服务容器](/docs/{{version}}/container)将自动注入该方法签名中类型提示的所有依赖项：

```php
<?php

namespace App\Console\Commands;

use App\Models\User;
use App\Support\DripEmailer;
use Illuminate\Console\Attributes\Description;
use Illuminate\Console\Attributes\Signature;
use Illuminate\Console\Command;

#[Signature('mail:send {user}')]
#[Description('Send a marketing email to a user')]
class SendEmails extends Command
{
    /**
     * Execute the console command.
     */
    public function handle(DripEmailer $drip): void
    {
        $drip->send(User::find($this->argument('user')));
    }
}
```

> [!NOTE]
> 为了更好地重用代码，最好保持控制台命令简洁并让它们遵循应用程序服务来完成其任务。在上面的示例中，请注意，我们注入了一个服务类来完成发送电子邮件的“繁重工作”。

<a name="exit-codes"></a>
#### 退出代码

如果`handle`方法没有返回任何内容并且命令执行成功，则命令将退出并返回`0`退出代码，表示成功。然而，`handle`方法可以选择返回一个整数来手动指定命令的退出代码：

```php
$this->error('Something went wrong.');

return 1;
```

如果您想通过命令中的任何方法使命令“失败”，您可以使用`fail`方法。 `fail`方法会立即终止命令的执行，并返回退出码`1`：

```php
$this->fail('Something went wrong.');
```

<a name="closure-commands"></a>
### 关闭命令

基于闭包的命令提供了将控制台命令定义为类的替代方法。就像路由闭包是控制器的替代品一样，将命令闭包视为命令类的替代品。

尽管`routes/console.php`文件没有定义 HTTP 路由，但它定义了应用程序中基于控制台的入口点（路由）。在此文件中，您可以使用`Artisan::command`方法定义所有基于闭包的控制台命令。 `command`方法接受两个参数：[命令签名](#defining-input-expectations)和一个接收命令参数和选项的闭包：

```php
Artisan::command('mail:send {user}', function (string $user) {
    $this->info("Sending email to: {$user}!");
});
```

该闭包绑定到底层命令实例，因此您可以完全访问通常能够在完整命令类上访问的所有帮助器方法。

<a name="type-hinting-dependencies"></a>
#### 类型提示依赖性

除了接收命令的参数和选项之外，命令闭包还可以键入提示您希望从[服务容器](/docs/{{version}}/container)中解决的其他依赖项：

```php
use App\Models\User;
use App\Support\DripEmailer;
use Illuminate\Support\Facades\Artisan;

Artisan::command('mail:send {user}', function (DripEmailer $drip, string $user) {
    $drip->send(User::find($user));
});
```

<a name="closure-command-descriptions"></a>
#### 关闭命令说明

在定义基于闭包的命令时，可以使用`purpose`方法为命令添加描述。当您运行`php artisan list`或`php artisan help`命令时，将显示此描述：

```php
Artisan::command('mail:send {user}', function (string $user) {
    // ...
})->purpose('Send a marketing email to a user');
```

<a name="isolatable-commands"></a>
### 可隔离命令

> [!WARNING]
> 要利用此功能，您的应用程序必须使用`memcached`、`redis`、`dynamodb`、`database`、`file`或`array`缓存驱动程序作为应用程序的默认缓存驱动程序。此外，所有服务器必须与同一中央缓存服务器通信。

有时您可能希望确保一次只能运行一个命令的一个实例。为此，您可以在命令类上实现`Illuminate\Contracts\Console\Isolatable`接口：

```php
<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Contracts\Console\Isolatable;

class SendEmails extends Command implements Isolatable
{
    // ...
}
```

当您将命令标记为`Isolatable`时，Laravel会自动使`--isolated`选项可供该命令使用，而无需在命令的选项中显式定义它。当使用该选项调用该命令时，Laravel将确保该命令的其他实例都没有在运行。 Laravel通过尝试使用应用程序的默认缓存驱动程序获取原子锁来实现此目的。如果该命令的其他实例正在运行，则该命令将不会执行；但是，该命令仍将退出并显示成功退出状态代码：

```shell
php artisan mail:send 1 --isolated
```

如果您想指定命令在无法执行时应返回的退出状态码，您可以通过`isolated`选项提供所需的状态码：

```shell
php artisan mail:send 1 --isolated=12
```

<a name="lock-id"></a>
#### 锁ID

默认情况下，Laravel将使用命令的名称来生成用于获取应用程序缓存中的原子锁的字符串密钥。但是，您可以通过在Artisan命令类上定义`isolatableId`方法来自定义此键，从而允许您将命令的参数或选项集成到键中：

```php
/**
 * Get the isolatable ID for the command.
 */
public function isolatableId(): string
{
    return $this->argument('user');
}
```

<a name="lock-expiration-time"></a>
#### 锁定到期时间

默认情况下，隔离锁在命令完成后过期。或者，如果命令被中断且无法完成，锁定将在一小时后过期。但是，您可以通过在命令上定义`isolationLockExpiresAt`方法来调整锁定到期时间：

```php
use DateTimeInterface;
use DateInterval;

/**
 * Determine when an isolation lock expires for the command.
 */
public function isolationLockExpiresAt(): DateTimeInterface|DateInterval
{
    return now()->plus(minutes: 5);
}
```

<a name="defining-input-expectations"></a>
## 定义输入期望

编写控制台命令时，通常通过参数或选项收集用户的输入。 Laravel可以非常方便地使用命令上的`signature`属性来定义用户期望的输入。 `signature`属性允许您以单一的、富有表现力的、类似路由的语法定义命令的名称、参数和选项。

<a name="arguments"></a>
### 论点

所有用户提供的参数和选项都包含在花括号中。在下面的示例中，该命令定义了一个必需参数：`user`：

```php
/**
 * The name and signature of the console command.
 *
 * @var string
 */
protected $signature = 'mail:send {user}';
```

您还可以将参数设为可选或定义参数的默认值：

```php
// Optional argument...
'mail:send {user?}'

// Optional argument with default value...
'mail:send {user=foo}'
```

<a name="options"></a>
### 选项

选项与参数一样，是用户输入的另一种形式。当通过命令行提供选项时，选项以两个连字符 (`--`) 为前缀。有两种类型的选项：接收值的选项和不接收值的选项。不接收值的选项充当布尔“开关”。让我们看一下此类选项的示例：

```php
/**
 * The name and signature of the console command.
 *
 * @var string
 */
protected $signature = 'mail:send {user} {--queue}';
```

本例中，调用Artisan命令时可以指定`--queue`开关。如果通过`--queue`开关，则该选项的值为`true`。否则，值为`false`：

```shell
php artisan mail:send 1 --queue
```

<a name="options-with-values"></a>
#### 具有价值的选项

接下来，让我们看一下需要值的选项。如果用户必须为选项指定值，则应在选项名称后添加`=`符号：

```php
/**
 * The name and signature of the console command.
 *
 * @var string
 */
protected $signature = 'mail:send {user} {--queue=}';
```

在此示例中，用户可以像这样传递选项的值。如果调用命令时不指定该选项，则其值为`null`：

```shell
php artisan mail:send 1 --queue=default
```

您可以通过在选项名称后指定默认值来为选项分配默认值。如果用户没有传递选项值，则将使用默认值：

```php
'mail:send {user} {--queue=default}'
```

<a name="option-shortcuts"></a>
#### 选项快捷键

要在定义选项时指定快捷方式，可以在选项名称之前指定它，并使用`|`字符作为分隔符将快捷方式与完整选项名称分开：

```php
'mail:send {user} {--Q|queue=}'
```

在终端上调用命令时，选项快捷方式应以单个连字符作为前缀，并且在指定选项值时不应包含`=`字符：

```shell
php artisan mail:send 1 -Qdefault
```

<a name="input-arrays"></a>
### 输入数组

如果您想定义参数或选项以期望多个输入值，您可以使用`*`字符。首先，让我们看一个指定此类参数的示例：

```php
'mail:send {user*}'
```

运行该命令时，可以将`user`参数依次传递到命令行。例如，以下命令将把`user`的值设置为一个数组，并将`1`和`2`作为其值：

```shell
php artisan mail:send 1 2
```

这个`*`字符可以与可选参数定义结合使用，以允许零个或多个参数实例：

```php
'mail:send {user?*}'
```

<a name="option-arrays"></a>
#### 选项数组

当定义需要多个输入值的选项时，传递给命令的每个选项值都应以选项名称作为前缀：

```php
'mail:send {--id=*}'
```

这样的命令可以通过传递多个`--id`参数来调用：

```shell
php artisan mail:send --id=1 --id=2
```

<a name="input-descriptions"></a>
### 输入说明

您可以通过使用冒号将参数名称与描述分开来为输入参数和选项分配描述。如果您需要一点额外的空间来定义命令，请随意将定义分布在多行中：

```php
/**
 * The name and signature of the console command.
 *
 * @var string
 */
protected $signature = 'mail:send
                        {user : The ID of the user}
                        {--queue : Whether the job should be queued}';
```

<a name="prompting-for-missing-input"></a>
### 提示缺少输入

如果您的命令包含必需的参数，则在未提供这些参数时用户将收到错误消息。或者，您可以通过实现`PromptsForMissingInput`接口将命令配置为在缺少所需参数时自动提示用户：

```php
<?php

namespace App\Console\Commands;

use Illuminate\Console\Command;
use Illuminate\Contracts\Console\PromptsForMissingInput;

class SendEmails extends Command implements PromptsForMissingInput
{
    /**
     * The name and signature of the console command.
     *
     * @var string
     */
    protected $signature = 'mail:send {user}';

    // ...
}
```

如果Laravel需要从用户那里收集所需的参数，它会通过使用参数名称或描述智能地表述问题，自动向用户询问参数。如果您希望自定义用于收集所需参数的问题，您可以实现`promptForMissingArgumentsUsing`方法，返回由参数名称键入的问题数组：

```php
/**
 * Prompt for missing input arguments using the returned questions.
 *
 * @return array<string, string>
 */
protected function promptForMissingArgumentsUsing(): array
{
    return [
        'user' => 'Which user ID should receive the mail?',
    ];
}
```

您还可以使用包含问题和占位符的元组来提供占位符文本：

```php
return [
    'user' => ['Which user ID should receive the mail?', 'E.g. 123'],
];
```

如果您想完全控制提示，您可以提供一个应提示用户并返回他们的答案的闭包：

```php
use App\Models\User;
use function Laravel\Prompts\search;

// ...

return [
    'user' => fn () => search(
        label: 'Search for a user:',
        placeholder: 'E.g. Taylor Otwell',
        options: fn ($value) => strlen($value) > 0
            ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
            : []
    ),
];
```

> [!NOTE]
全面的[Laravel 提示](/docs/{{version}}/prompts)文档包括有关可用提示及其用法的附加信息。

如果您希望提示用户选择或输入[选项](#options)，您可以在命令的`handle`方法中包含提示。但是，如果您只想在自动提示用户缺少参数时提示用户，那么您可以实现`afterPromptingForMissingArguments`方法：

```php
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Output\OutputInterface;
use function Laravel\Prompts\confirm;

// ...

/**
 * Perform actions after the user was prompted for missing arguments.
 */
protected function afterPromptingForMissingArguments(InputInterface $input, OutputInterface $output): void
{
    $input->setOption('queue', confirm(
        label: 'Would you like to queue the mail?',
        default: $this->option('queue')
    ));
}
```

<a name="command-io"></a>
## 命令输入/输出

<a name="retrieving-input"></a>
### 检索输入

在执行命令时，您可能需要访问命令接受的参数和选项的值。为此，您可以使用`argument`和`option`方法。如果参数或选项不存在，则返回`null`：

```php
/**
 * Execute the console command.
 */
public function handle(): void
{
    $userId = $this->argument('user');
}
```

如果需要检索所有参数为`array`，则调用`arguments`方法：

```php
$arguments = $this->arguments();
```

使用`option`方法可以像检索参数一样轻松地检索选项。要将所有选项作为数组检索，请调用`options`方法：

```php
// Retrieve a specific option...
$queueName = $this->option('queue');

// Retrieve all options as an array...
$options = $this->options();
```

您可以使用`input`方法将命令的参数和选项作为`Illuminate\Console\CommandInput`实例检索，该实例提供与 HTTP 请求和其他数据容器上可用的相同类型的访问器：

```php
use App\Enums\ReportType;

/**
 * Execute the console command.
 */
public function handle(): void
{
    $input = $this->input()->date('from');

    // ...
}
```

`input`方法也可用于从参数或选项中检索单个输入值：

```php
$queue = $this->input('queue', 'default');
```

<a name="prompting-for-input"></a>
### 提示输入

> [!NOTE]
> [Laravel 提示](/docs/{{version}}/prompts)是一个PHP包，用于向命令行应用程序添加美观且用户友好的表单，具有类似浏览器的功能，包括占位符文本和验证。

除了显示输出之外，您还可以要求用户在执行命令期间提供输入。 `ask`方法将提示用户给出的问题，接受他们的输入，然后将用户的输入返回到您的命令：

```php
/**
 * Execute the console command.
 */
public function handle(): void
{
    $name = $this->ask('What is your name?');

    // ...
}
```

`ask`方法还接受一个可选的第二个参数，该参数指定在未提供用户输入的情况下应返回的默认值：

```php
$name = $this->ask('What is your name?', 'Taylor');
```

`secret`方法与`ask`类似，但是用户在控制台中输入时看不到他们的输入。当询问密码等敏感信息时，此方法很有用：

```php
$password = $this->secret('What is the password?');
```

<a name="asking-for-confirmation"></a>
#### 要求确认

如果您需要询问用户简单的“是或否”确认，可以使用`confirm`方法。默认情况下，该方法将返回`false`。然而，如果用户根据提示输入`y`或`yes`，则该方法将返回`true`。

```php
if ($this->confirm('Do you wish to continue?')) {
    // ...
}
```

如果需要，您可以通过将`true`作为第二个参数传递给`confirm`方法来指定确认提示默认返回`true`：

```php
if ($this->confirm('Do you wish to continue?', true)) {
    // ...
}
```

<a name="auto-completion"></a>
#### 自动完成

`anticipate`方法可用于为可能的选择提供自动完成功能。无论自动完成提示如何，用户仍然可以提供任何答案：

```php
$name = $this->anticipate('What is your name?', ['Taylor', 'Dayle']);
```

或者，您可以将闭包作为第二个参数传递给`anticipate`方法。每次用户键入输入字符时都会调用该闭包。闭包应该接受一个包含用户到目前为止输入的字符串参数，并返回一个自动完成选项的数组：

```php
use App\Models\Address;

$name = $this->anticipate('What is your address?', function (string $input) {
    return Address::whereLike('name', "{$input}%")
        ->limit(5)
        ->pluck('name')
        ->all();
});
```

<a name="multiple-choice-questions"></a>
#### 多项选择题

如果您需要在提问时给用户一组预定义的选择，您可以使用`choice`方法。如果未选择任何选项，您可以通过将索引作为第三个参数传递给该方法来设置要返回的默认值的数组索引：

```php
$name = $this->choice(
    'What is your name?',
    ['Taylor', 'Dayle'],
    $defaultIndex
);
```

此外，`choice`方法接受可选的第四个和第五个参数，用于确定选择有效响应的最大尝试次数以及是否允许多重选择：

```php
$name = $this->choice(
    'What is your name?',
    ['Taylor', 'Dayle'],
    $defaultIndex,
    $maxAttempts = null,
    $allowMultipleSelections = false
);
```

<a name="writing-output"></a>
### 写入输出

要将输出发送到控制台，可以使用`line`、`newLine`、`info`、`comment`、`question`、`warn`、`alert`、`error`方法。这些方法中的每一种都将根据其目的使用适当的 ANSI 颜色。例如，让我们向用户显示一些常规信息。通常，`info`方法会在控制台中显示为绿色文本：

```php
/**
 * Execute the console command.
 */
public function handle(): void
{
    // ...

    $this->info('The command was successful!');
}
```

要显示错误信息，请使用`error`方法。错误消息文本通常显示为红色：

```php
$this->error('Something went wrong!');
```

您可以使用`line`方法来显示纯色、无色文本：

```php
$this->line('Display this on the screen');
```

您可以使用`newLine`方法来显示空行：

```php
// Write a single blank line...
$this->newLine();

// Write three blank lines...
$this->newLine(3);
```

<a name="tables"></a>
#### 数据表

`table`方法可以轻松正确地格式化多行/列数据。您只需提供表格的列名和数据，Laravel就会自动为您计算出合适的表格宽度和高度：

```php
use App\Models\User;

$this->table(
    ['Name', 'Email'],
    User::all(['name', 'email'])->toArray()
);
```

<a name="progress-bars"></a>
#### 进度条

对于长时间运行的任务，显示进度条以告知用户任务的完成程度会很有帮助。使用`withProgressBar`方法，Laravel将显示一个进度条，并将每次迭代的进度推进到给定的可迭代值：

```php
use App\Models\User;

$users = $this->withProgressBar(User::all(), function (User $user) {
    $this->performTask($user);
});
```

有时，您可能需要更多地手动控制进度条的前进方式。首先，定义流程将迭代的步骤总数。然后，在处理完每个项目后推进进度条：

```php
$users = App\Models\User::all();

$bar = $this->output->createProgressBar(count($users));

$bar->start();

foreach ($users as $user) {
    $this->performTask($user);

    $bar->advance();
}

$bar->finish();
```

> [!NOTE]
> 更多高级选项请查看[Symfony 进度条组件文档](https://symfony.com/doc/current/components/console/helpers/progressbar.html)。

<a name="registering-commands"></a>
## 注册命令

默认情况下，Laravel自动注册`app/Console/Commands`目录下的所有命令。但是，您可以使用应用程序的`bootstrap/app.php`文件中的`withCommands`方法指示Laravel扫描其他目录中的Artisan命令：

```php
->withCommands([
    __DIR__.'/../app/Domain/Orders/Commands',
])
```

如果需要，您还可以通过将命令的类名提供给`withCommands`方法来手动注册命令：

```php
use App\Domain\Orders\Commands\SendEmails;

->withCommands([
    SendEmails::class,
])
```

当Artisan启动时，您的应用程序中的所有命令将由[服务容器](/docs/{{version}}/container)解析并注册到Artisan。

<a name="programmatically-executing-commands"></a>
## 以编程方式执行命令

有时您可能希望在 CLI 之外执行Artisan命令。例如，您可能希望从路由或控制器执行Artisan命令。您可以使用`Artisan`门面上的`call`方法来完成此操作。 `call`方法接受命令的签名名称或类名称作为其第一个参数，以及命令参数数组作为第二个参数。将返回退出代码：

```php
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;

Route::post('/user/{user}/mail', function (string $user) {
    $exitCode = Artisan::call('mail:send', [
        'user' => $user, '--queue' => 'default'
    ]);

    // ...
});
```

或者，您可以将整个Artisan命令作为字符串传递给`call`方法：

```php
Artisan::call('mail:send 1 --queue=default');
```

<a name="passing-array-values"></a>
#### 传递数组值

如果您的命令定义了接受数组的选项，您可以将值数组传递给该选项：

```php
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;

Route::post('/mail', function () {
    $exitCode = Artisan::call('mail:send', [
        '--id' => [5, 13]
    ]);
});
```

<a name="passing-boolean-values"></a>
#### 传递布尔值

如果需要指定不接受字符串值的选项的值，例如`migrate:refresh`命令上的`--force`标志，则应传递`true`或`false`作为选项的值：

```php
$exitCode = Artisan::call('migrate:refresh', [
    '--force' => true,
]);
```

<a name="queueing-artisan-commands"></a>
#### 排队Artisan条命令

在`Artisan`门面上使用`queue`方法，您甚至可以对Artisan命令进行排队，以便它们由您的[队列工作进程](/docs/{{version}}/queues)在后台处理。在使用此方法之前，请确保您已配置队列并正在运行队列监听器：

```php
use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\Route;

Route::post('/user/{user}/mail', function (string $user) {
    Artisan::queue('mail:send', [
        'user' => $user, '--queue' => 'default'
    ]);

    // ...
});
```

使用`onConnection`和`onQueue`方法，您可以指定Artisan命令应该调度到的连接或队列：

```php
Artisan::queue('mail:send', [
    'user' => 1, '--queue' => 'default'
])->onConnection('redis')->onQueue('commands');
```

<a name="calling-commands-from-other-commands"></a>
### 从其他命令调用命令

有时您可能希望从现有的Artisan命令中调用其他命令。您可以使用`call`方法进行操作。这个`call`方法接受命令名称和命令参数/选项数组：

```php
/**
 * Execute the console command.
 */
public function handle(): void
{
    $this->call('mail:send', [
        'user' => 1, '--queue' => 'default'
    ]);

    // ...
}
```

如果您想调用另一个控制台命令并抑制其所有输出，您可以使用`callSilently`方法。 `callSilently`方法与`call`方法具有相同的签名：

```php
$this->callSilently('mail:send', [
    'user' => 1, '--queue' => 'default'
]);
```

<a name="signal-handling"></a>
## 信号处理

您可能知道，操作系统允许将信号发送到正在运行的进程。例如，`SIGTERM`信号是操作系统要求程序正常终止的方式。如果你想监听Artisan控制台命令中的信号并在信号发生时执行代码，可以使用`trap`方法：

```php
/**
 * Execute the console command.
 */
public function handle(): void
{
    $this->trap(SIGTERM, fn () => $this->shouldKeepRunning = false);

    while ($this->shouldKeepRunning) {
        // ...
    }
}
```

要同时监听多个信号，您可以向`trap`方法提供一组信号：

```php
$this->trap([SIGTERM, SIGQUIT], function (int $signal) {
    $this->shouldKeepRunning = false;

    dump($signal); // SIGTERM / SIGQUIT
});
```

<a name="the-dev-command"></a>
## 开发命令

`dev` Artisan命令在单个终端窗口中启动本地开发所需的所有进程。默认情况下，它同时运行PHP开发服务器、队列工作器、通过[桶](/docs/{{version}}/logging#tailing-log-messages-using-pail)进行日志跟踪以及Vite资源编译：

```shell
php artisan dev
```

在底层，`dev`命令使用`@laravel/multiplex`npm包来管理进程，为每个进程提供自己的选项卡，并提供可搜索、可滚动的输出。每个过程都带有标签和颜色编码，因此您可以轻松区分它们。如果进程崩溃，它将自动重新启动，当您退出时，所有输出都会写回到您的终端，因此不会丢失任何内容。

> [!NOTE]
> `dev`命令需要 Node 22.13 或更高版本。在 Windows 上，它回退到`concurrently` npm 包，并且选项卡式界面不可用。

默认进程是：

| 名称 | 命令 |
| --- | --- |
| `server` | `php artisan serve` |
| `queue` | `php artisan queue:listen --tries=1 --timeout=0` |
| `logs` | `php artisan pail --timeout=0` |
| `vite` | `npm run dev` |

> [!NOTE]
> `vite`进程会自动检测您的 Node 包管理器（npm、pnpm、Yarn 或 Bun）并使用适当的运行命令。

<a name="customizing-dev-processes"></a>
### 定制开发流程

您可以使用`DevCommands`类来自定义`dev`命令运行的进程，通常在应用程序的`AppServiceProvider`的`boot`方法中。 `register`方法接受一个命令字符串和一个可选名称：

```php
use Illuminate\Foundation\DevCommands;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    DevCommands::register('some-command --flag', 'my-process');
}
```

当注册Artisan命令时，可以使用`artisan`方法，该方法会自动在命令前加上`php artisan`：

```php
DevCommands::artisan('horizon', 'horizon');
```

同样，`node`方法在命令前添加检测到的包管理器的运行命令（例如`npm run`），`nodeExec`方法在命令前添加包管理器的 exec 命令（例如`npx`）：

```php
DevCommands::node('storybook', 'storybook');

DevCommands::nodeExec('tailwindcss -i resources/css/app.css -o public/css/app.css --watch', 'tailwind');
```

如果您注册一个与默认进程同名的进程，您的进程将替换默认进程。例如，您可以自定义服务器进程以使用不同的端口：

```php
DevCommands::artisan('serve --host=localhost --port=9000', 'server');
```

您还可以在终端中自定义流程标签的颜色。可用的颜色方法有`blue`、`purple`、`pink`、`orange`、`green`和`yellow`。您还可以将自定义的十六进制颜色传递给`color`方法：

```php
DevCommands::register('my-command', 'my-process')->green();

DevCommands::register('my-command', 'my-process')->color('#ff6347');
```

要查看所有已注册的开发进程而不启动它们，请使用`dev:list`命令：

```shell
php artisan dev:list
```

<a name="restarting-failed-processes"></a>
#### 重新启动失败的进程

如果进程崩溃，Laravel将在短暂延迟后重新启动它，最多五次，然后将其标记为失败。在启动后一秒内死亡的进程不会重新启动，因为它可能从一开始就没有成功启动。用`r`手动重新启动进程会重置计数器。

您可以使用`--no-restart`选项禁用单次运行的此行为：

```shell
php artisan dev --no-restart
```

或者，您可以使用`disableAutoRestart`方法为整个应用程序禁用它：

```php
DevCommands::disableAutoRestart();
```

<a name="filtering-dev-processes"></a>
### 过滤开发流程

您可以指示`dev`命令仅在使用`only`方法调用时运行特定进程。同样，您可以使用`except`方法排除特定进程：

```php
// Only run the server and vite processes...
DevCommands::only('server', 'vite');

// Run all processes except the queue worker...
DevCommands::except('queue');
```

您可以使用`withoutVendorCommands`和`withoutDefaultCommands`方法排除软件包注册的命令或Laravel的默认命令：

```php
DevCommands::withoutVendorCommands();

DevCommands::withoutDefaultCommands();
```

<a name="stub-customization"></a>
## 存根定制

Artisan控制台的`make`命令用于创建各种类，例如控制器、任务、迁移和测试。这些类是使用“存根”文件生成的，这些文件根据您的输入填充了值。然而，您可能想对Artisan生成的文件进行一些小的更改。为此，您可以使用`stub:publish`命令将最常见的存根发布到您的应用程序中，以便您可以自定义它们：

```shell
php artisan stub:publish
```

发布的存根将位于应用程序根目录的`stubs`目录中。当您使用Artisan的`make`命令生成相应的类时，您对这些存根所做的任何更改都会反映出来。

<a name="events"></a>
## 事件

Artisan运行命令时调度三个事件：`Illuminate\Console\Events\ArtisanStarting`、`Illuminate\Console\Events\CommandStarting`和`Illuminate\Console\Events\CommandFinished`。当Artisan开始运行时，`ArtisanStarting`事件立即调度。接下来，在命令运行之前立即调度`CommandStarting`事件。最后，一旦命令执行完毕，就会调度`CommandFinished`事件。
