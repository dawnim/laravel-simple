# Envoy

- [简介](#introduction)
- [安装](#installation)
- [写作任务](#writing-tasks)
    - [定义任务](#defining-tasks)
    - [多台服务器](#multiple-servers)
    - [设置](#setup)
    - [变量](#variables)
    - [故事](#stories)
    - [钩子](#completion-hooks)
- [运行任务](#running-tasks)
    - [确认任务执行](#confirming-task-execution)
- [通知](#notifications)
    - [Slack](#slack)
    - [不和谐](#discord)
    - [电报](#telegram)
    - [微软团队](#microsoft-teams)

<a name="introduction"></a>
## 简介

[Laravel 特使](https://github.com/laravel/envoy)是一个用于执行在远程服务器上运行的常见任务的工具。使用[Blade](/docs/{{version}}/blade)样式语法，您可以轻松设置部署任务、Artisan命令等。目前，Envoy 仅支持 Mac 和 Linux 操作系统。然而，使用[WSL2](https://docs.microsoft.com/en-us/windows/wsl/install-win10)可以实现Windows支持。

<a name="installation"></a>
## 安装

首先，使用Composer包管理器将 Envoy 安装到您的项目中：

```shell
composer require laravel/envoy --dev
```

安装 Envoy 后，Envoy 二进制文件将在您应用程序的`vendor/bin`目录中可用：

```shell
php vendor/bin/envoy
```

<a name="writing-tasks"></a>
## 写作任务

<a name="defining-tasks"></a>
### 定义任务

任务是 Envoy 的基本构建块。任务定义调用任务时应在远程服务器上执行的 shell 命令。例如，您可以定义一个在应用程序的所有队列工作服务器上执行`php artisan queue:restart`命令的任务。

您的所有 Envoy 任务都应在应用程序根目录下的`Envoy.blade.php`文件中定义。下面是一个帮助您入门的示例：

```blade
@servers(['web' => ['user@192.168.1.1'], 'workers' => ['user@192.168.1.2']])

@task('restart-queues', ['on' => 'workers'])
    cd /home/user/example.com
    php artisan queue:restart
@endtask
```

如您所见，文件顶部定义了一个`@servers`数组，允许您通过任务声明的`on`选项引用这些服务器。 `@servers`声明应始终放在一行上。在您的`@task`声明中，您应该放置调用任务时应在服务器上执行的 shell 命令。

<a name="local-tasks"></a>
#### 本地任务

您可以通过将服务器的IP地址指定为`127.0.0.1`来强制脚本在本地计算机上运行：

```blade
@servers(['localhost' => '127.0.0.1'])
```

<a name="importing-envoy-tasks"></a>
#### 导入 Envoy 任务

使用`@import`指令，您可以导入其他 Envoy 文件，以便将他们的故事和任务添加到您的故事和任务中。导入文件后，您可以执行它们包含的任务，就好像它们是在您自己的 Envoy 文件中定义的一样：

```blade
@import('vendor/package/Envoy.blade.php')
```

<a name="multiple-servers"></a>
### 多台服务器

Envoy 允许您轻松地跨多个服务器运行任务。首先，将其他服务器添加到您的`@servers`声明中。每个服务器都应该分配一个唯一的名称。定义附加服务器后，您可以在任务的`on`数组中列出每个服务器：

```blade
@servers(['web-1' => '192.168.1.1', 'web-2' => '192.168.1.2'])

@task('deploy', ['on' => ['web-1', 'web-2']])
    cd /home/user/example.com
    git pull origin {{ $branch }}
    php artisan migrate --force
@endtask
```

<a name="parallel-execution"></a>
#### 并行执行

默认情况下，任务将在每台服务器上串行执行。换句话说，任务将在第一台服务器上完成运行，然后再继续在第二台服务器上执行。如果您想跨多个服务器并行运行任务，请在任务声明中添加`parallel`选项：

```blade
@servers(['web-1' => '192.168.1.1', 'web-2' => '192.168.1.2'])

@task('deploy', ['on' => ['web-1', 'web-2'], 'parallel' => true])
    cd /home/user/example.com
    git pull origin {{ $branch }}
    php artisan migrate --force
@endtask
```

<a name="setup"></a>
### 设置

有时，您可能需要在运行 Envoy 任务之前执行任意PHP代码。您可以使用`@setup`指令来定义应在任务之前执行的PHP代码块：

```blade
@setup
    $now = new DateTime;
@endsetup
```

如果您需要在执行任务之前需要其他PHP个文件，您可以在`Envoy.blade.php`文件顶部使用`@include`指令：

```blade
@include('vendor/autoload.php')

@task('restart-queues')
    # ...
@endtask
```

<a name="variables"></a>
### 变量

如果需要，您可以在调用 Envoy 时通过在命令行上指定参数来将参数传递给 Envoy 任务：

```shell
php vendor/bin/envoy run deploy --branch=master
```

您可以使用Blade的“echo”语法访问任务中的选项。您还可以在任务中定义Blade `if`语句和循环。例如，我们在执行`git pull`命令之前验证`$branch`变量是否存在：

```blade
@servers(['web' => ['user@192.168.1.1']])

@task('deploy', ['on' => 'web'])
    cd /home/user/example.com

    @if ($branch)
        git pull origin {{ $branch }}
    @endif

    php artisan migrate --force
@endtask
```

<a name="stories"></a>
### 故事

故事将一组任务分组到一个方便的名称下。例如，`deploy`故事可以通过在其定义中列出任务名称来运行`update-code`和`install-dependencies`任务：

```blade
@servers(['web' => ['user@192.168.1.1']])

@story('deploy')
    update-code
    install-dependencies
@endstory

@task('update-code')
    cd /home/user/example.com
    git pull origin master
@endtask

@task('install-dependencies')
    cd /home/user/example.com
    composer install
@endtask
```

故事编写完成后，您可以像调用任务一样调用它：

```shell
php vendor/bin/envoy run deploy
```

<a name="completion-hooks"></a>
### 钩子

当任务和故事运行时，会执行许多钩子。 Envoy 支持的 hook 类型有`@before`、`@after`、`@error`、`@success`、`@finished`。这些钩子中的所有代码都被解释为PHP并在本地执行，而不是在您的任务与之交互的远程服务器上执行。

您可以根据需要定义任意数量的这些钩子。它们将按照它们在 Envoy 脚本中出现的顺序执行。

<a name="hook-before"></a>
#### `@before`

在每个任务执行之前，Envoy 脚本中注册的所有`@before`钩子都会执行。 `@before`钩子接收将要执行的任务的名称：

```blade
@before
    if ($task === 'deploy') {
        // ...
    }
@endbefore
```

<a name="completion-after"></a>
#### `@after`

每次任务执行后，Envoy 脚本中注册的所有`@after`钩子都将执行。 `@after`钩子接收已执行任务的名称：

```blade
@after
    if ($task === 'deploy') {
        // ...
    }
@endafter
```

<a name="completion-error"></a>
#### `@error`

每次任务失败后（状态码大于`0`退出），Envoy 脚本中注册的所有`@error`钩子都将执行。 `@error`钩子接收已执行任务的名称：

```blade
@error
    if ($task === 'deploy') {
        // ...
    }
@enderror
```

<a name="completion-success"></a>
#### `@success`

如果所有任务均已正确执行，则 Envoy 脚本中注册的所有`@success`钩子都将执行：

```blade
@success
    // ...
@endsuccess
```

<a name="completion-finished"></a>
#### `@finished`

所有任务执行完毕后（无论退出状态如何），所有`@finished`钩子都会被执行。 `@finished`钩子接收已完成任务的状态码，可能是`null`或者大于等于`0`的`integer`：

```blade
@finished
    if ($exitCode > 0) {
        // There were errors in one of the tasks...
    }
@endfinished
```

<a name="running-tasks"></a>
## 运行任务

要运行应用程序的`Envoy.blade.php`文件中定义的任务或故事，请执行 Envoy 的`run`命令，并传递您要执行的任务或故事的名称。 Envoy 将执行任务并在任务运行时显示远程服务器的输出：

```shell
php vendor/bin/envoy run deploy
```

<a name="confirming-task-execution"></a>
### 确认任务执行

如果您希望在服务器上运行给定任务之前提示您进行确认，您应该在任务声明中添加`confirm`指令。此选项对于破坏性操作特别有用：

```blade
@task('deploy', ['on' => 'web', 'confirm' => true])
    cd /home/user/example.com
    git pull origin {{ $branch }}
    php artisan migrate
@endtask
```

<a name="notifications"></a>
## 通知

<a name="slack"></a>
### Slack

Envoy 支持在每个任务执行后向[Slack](https://slack.com)发送通知。 `@slack`指令接受 Slack hook URL 和频道/用户名。您可以通过在 Slack 控制面板中创建“传入 WebHooks”集成来检索您的 Webhook URL。

您应该将整个 webhook URL 作为第一个参数传递给`@slack`指令。赋予`@slack`指令的第二个参数应该是频道名称（`#channel`）或用户名（`@user`）：

```blade
@finished
    @slack('webhook-url', '#bots')
@endfinished
```

默认情况下，Envoy 通知将向通知通道发送一条消息，描述已执行的任务。但是，您可以通过将第三个参数传递给`@slack`指令，用您自己的自定义消息覆盖此消息：

```blade
@finished
    @slack('webhook-url', '#bots', 'Hello, Slack.')
@endfinished
```

<a name="discord"></a>
### 不和谐

Envoy 还支持在每个任务执行后向[不和谐](https://discord.com)发送通知。 `@discord`指令接受一个 Discord hook URL 和一条消息。您可以通过在服务器设置中创建“Webhook”并选择 Webhook 应发布到的通道来检索您的 Webhook URL。您应该将整个 Webhook URL 传递到`@discord`指令中：

```blade
@finished
    @discord('discord-webhook-url')
@endfinished
```

<a name="telegram"></a>
### 电报

Envoy 还支持在每个任务执行后向[电报](https://telegram.org)发送通知。 `@telegram`指令接受 Telegram Bot ID 和 Chat ID。您可以使用[机器人之父](https://t.me/botfather)创建一个新的机器人来检索您的机器人ID。您可以使用[@用户名_to_id_bot](https://t.me/username_to_id_bot)检索有效的聊天ID。您应该将整个 Bot ID 和 Chat ID 传递到`@telegram`指令中：

```blade
@finished
    @telegram('bot-id','chat-id')
@endfinished
```

<a name="microsoft-teams"></a>
### 微软团队

Envoy 还支持在每个任务执行后向[微软团队](https://www.microsoft.com/en-us/microsoft-teams)发送通知。 `@microsoftTeams`指令接受 Teams Webhook（必需）、消息、主题颜色（成功、信息、警告、错误）和选项数组。您可以通过创建新的[传入网络钩子](https://docs.microsoft.com/en-us/microsoftteams/platform/webhooks-and-connectors/how-to/add-incoming-webhook)来检索您的 Teams Webhook。 Teams API 具有许多其他属性来自定义消息框，例如标题、摘要和部分。您可以在[微软团队文档](https://docs.microsoft.com/en-us/microsoftteams/platform/webhooks-and-connectors/how-to/connectors-using?tabs=cURL#example-of-connector-message)上找到更多信息。您应该将整个 Webhook URL 传递到`@microsoftTeams`指令中：

```blade
@finished
    @microsoftTeams('webhook-url')
@endfinished
```
