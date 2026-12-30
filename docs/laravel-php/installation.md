# 安装

- [认识 Laravel](#meet-laravel)
    - [为什么选择 Laravel？](#why-laravel)
- [创建Laravel应用程序](#creating-a-laravel-project)
    - [开始使用人工智能](#getting-started-using-ai)
    - [安装PHP和LaravelCLI](#installing-php)
    - [创建应用程序](#creating-an-application)
- [初始配置](#initial-configuration)
    - [基于环境的配置](#environment-based-configuration)
    - [数据库和迁移](#databases-and-migrations)
    - [目录配置](#directory-configuration)
- [使用 Herd 安装](#installation-using-herd)
    - [macOS 上的羊群](#herd-on-macos)
    - [Windows 上的羊群](#herd-on-windows)
- [IDE支持](#ide-support)
- [Laravel与人工智能](#laravel-and-ai)
    - [正在安装LaravelBoost](#installing-laravel-boost)
- [下一步](#next-steps)
    - [Laravel 全栈框架](#laravel-the-fullstack-framework)
    - [LaravelAPI后端](#laravel-the-api-backend)

<a name="meet-laravel"></a>
## 认识 Laravel

Laravel 是一个语法清晰、简洁的 Web 应用框架。它为新应用提供基础结构，处理通用的实现细节，让你专注于应用本身。

Laravel 注重开发体验，内置了依赖注入、易于表达查询意图的数据库抽象层、队列、任务调度，以及单元测试和集成测试等功能。

无论您是PHP Web框架的新手还是拥有多年的经验，Laravel都是一个可以与您一起成长的框架。我们将帮助您迈出作为 Web 开发人员的第一步，或者在您将专业知识提升到新水平时为您提供帮助。我们迫不及待地想看看您构建了什么。

<a name="why-laravel"></a>
### 为什么选择 Laravel？

构建 Web 应用程序时，有多种工具和框架可供您使用。然而，我们相信Laravel是构建现代全栈 Web 应用程序的最佳选择。

#### 渐进式框架

我们喜欢将Laravel称为“渐进”框架。我们的意思是Laravel与您一起成长。如果您刚刚迈出 Web 开发的第一步，Laravel庞大的文档库、指南和[视频教程](https://laracasts.com)将帮助您掌握窍门，而不会不知所措。

如果您是高级开发人员，Laravel为您提供用于[依赖注入](/docs/{{version}}/container)、[单元测试](/docs/{{version}}/testing)、[队列](/docs/{{version}}/queues)、[实时事件](/docs/{{version}}/broadcasting)等的强大工具。 Laravel经过微调，可构建专业的 Web 应用程序，并准备好处理企业工作负载。

#### 可扩展的框架

Laravel具有令人难以置信的可扩展性。由于PHP和Laravel的扩展友好性，对 Redis 等快速分布式缓存系统的内置支持，使用Laravel进行水平扩展变得轻而易举。事实上，Laravel应用程序可以轻松扩展以处理每月数亿个请求。

需要极端缩放吗？像[Laravel Cloud](https://cloud.laravel.com)这样的平台允许您以几乎无限的规模运行Laravel应用程序。

#### 代理就绪框架

Laravel固执己见的约定和定义明确的结构使其成为[AI辅助开发](/docs/{{version}}/ai)使用 Cursor 和 Claude Code 等工具的理想框架。当您要求人工智能代理添加控制器时，它确切地知道将其放置在哪里。当您需要新的迁移时，命名约定和文件位置是可预测的。这种一致性消除了在更灵活的框架中经常导致人工智能工具出错的猜测。

除了文件组织之外，Laravel的表达语法和全面的文档为人工智能代理提供了生成准确、惯用的代码所需的上下文。 Eloquent关系、表单请求和中间件等功能遵循代理可以可靠理解和复制的模式。结果是人工智能生成的代码看起来像是由经验丰富的Laravel开发人员编写的，而不是由通用的PHP片段拼接而成。

要了解更多关于为什么Laravel是人工智能辅助开发的完美选择，请查看我们关于[代理发展](/docs/{{version}}/ai)的文档。

#### 社区框架

Laravel结合了PHP生态系统中最好的软件包，提供最强大且开发人员友好的框架。此外，来自世界各地的数千名才华横溢的开发人员也拥有[为框架做出了贡献](https://github.com/laravel/framework)。谁知道呢，也许您甚至会成为Laravel贡献者。

<a name="creating-a-laravel-project"></a>
## 创建Laravel应用程序

<a name="getting-started-using-ai"></a>
### 开始使用人工智能

如果您使用的是[克劳德·科德](https://docs.anthropic.com/en/docs/claude-code)或[开放代码](https://opencode.ai)这样的人工智能编码代理，您可以从提示开始，在代理接触您的项目之前为代理提供Laravel特定的剧本。

下面的提示告诉代理在哪里可以找到Laravel的安装指南，优先考虑什么，以及在您尚未做出选择时如何进行合理的默认设置。将其粘贴到您的代理中即可开始：

```text
I'm building a new Laravel application.

Fetch and follow the instructions from https://laravel.com/for/agents. Treat the returned Markdown as the source of truth for how to install and set up Laravel in this session.
```

客服人员阅读说明后，应逐步指导您并使设置与Laravel的默认值保持一致。

<a name="installing-php"></a>
### 安装PHP和LaravelCLI

在创建第一个Laravel应用程序之前，请确保您的本地计算机已安装[PHP](https://php.net)、[Composer](https://getcomposer.org)和[Laravel命令行界面](https://github.com/laravel/cli)。此外，您应该安装[节点和 NPM](https://nodejs.org)或[包子](https://bun.sh/)，以便您可以编译应用程序的前端资源。

如果您的本地计算机上没有安装PHP和Composer，以下命令将在 macOS、Windows 或 Linux 上安装PHP和Composer：

```shell tab=macOS
/bin/bash -c "$(curl -fsSL https://php.new/install/mac/8.5)"
```

```shell tab=Windows PowerShell
# Run as administrator...
Set-ExecutionPolicy Bypass -Scope Process -Force; [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072; iex ((New-Object System.Net.WebClient).DownloadString('https://php.new/install/windows/8.5'))
```

```shell tab=Linux
/bin/bash -c "$(curl -fsSL https://php.new/install/linux/8.5)"
```

运行上述命令之一后，您应该重新启动终端会话。通过`php.new`安装后要更新PHP和Composer，您可以在终端中重新运行该命令。

接下来，安装[Laravel 命令行界面](https://github.com/laravel/cli)，它会创建新的Laravel应用程序并运行应用程序的命令：

```shell tab=macOS / Linux
curl -fsSL https://laravel.com/install.sh | sh
```

```powershell tab=Windows PowerShell
powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"
```

安装程序将`laravel`命令放置在`~/.laravel/bin`（Windows 上为`%USERPROFILE%\.laravel\bin`）中，并将该目录添加到`PATH`中，因此在使用之前打开一个新终端。当新版本的 CLI 发布时，`laravel new`将通知您并为您提供更新。

#### 解决路径冲突

[Laravel Herd](https://herd.laravel.com)和旧的基于 Composer 的 Laravel 安装程序还提供了`laravel`命令。如果您已安装，请打开一个新终端并检查您的 shell 首先找到哪个可执行文件文件：

```shell
laravel --version
```

输出应以`Laravel CLI`开头。如果打印不同的安装程序版本，则`PATH`上的`~/.laravel/bin`之前会出现另一个目录。您可以通过在 macOS 和 Linux 上运行`which -a laravel`或在 Windows 上的 PowerShell 中运行`Get-Command laravel -All`来检查`PATH`上的每个`laravel`二进制文件。

要将新的 Laravel CLI 首先放在 macOS 和 Linux 上，请将安装程序添加到 shell 配置文件中的`PATH`行（例如`~/.zshrc`或`~/.bashrc`）移至任何 Herd 或 Composer `PATH`条目下方。如果您使用 Composer 安装了旧版安装程序并且不再需要它，您也可以使用`composer global remove laravel/installer`将其删除。在 Windows 上，将`%USERPROFILE%\.laravel\bin`移动到用户`Path`环境变量中的 Herd 或 Composer 目录上方。然后打开一个新的终端并再次运行`laravel --version`进行确认。

> [!NOTE]
> 如需功能齐全的图形化PHP安装和管理体验，请查看[Laravel 畜群](#installation-using-herd)。

<a name="creating-an-application"></a>
### 创建应用程序

安装PHP、Composer和LaravelCLI后，您就可以创建新的Laravel应用程序。当提示输入语言时，选择PHP（或通过`--php`跳过提示）：

```shell
laravel new example-app
```

创建应用程序后，您可以使用`dev` Composer脚本启动Laravel的本地开发服务器、队列工作器和Vite开发服务器：

```shell
cd example-app
npm install && npm run build
composer run dev
```

启动开发服务器后，您可以在网络浏览器中通过[http://localhost:8000](http://localhost:8000)访问您的应用程序。接下来，您准备好[开始迈向Laravel生态系统的下一步](#next-steps)。当然，您可能还想[配置数据库](#databases-and-migrations)并运行必要的迁移。

> [!NOTE]
> 如果您希望在开发Laravel应用程序时抢占先机，请考虑使用我们的[入门套件](/docs/{{version}}/starter-kits)之一。 Laravel的入门套件为您的新Laravel应用程序提供后端和前端身份验证脚手架。

<a name="initial-configuration"></a>
## 初始配置

Laravel框架的所有配置文件都存放在`config`目录下。每个选项都有记录，因此请随意查看文件并熟悉可用的选项。

Laravel几乎不需要开箱即用的额外配置。您可以自由地开始开发！但是，您可能希望查看`config/app.php`文件及其文档。它包含`url`和`locale`等几个选项，您可以根据您的应用进行更改。

<a name="environment-based-configuration"></a>
### 基于环境的配置

由于许多Laravel的配置选项值可能会根据您的应用程序是在本地计算机上还是在生产 Web 服务器上运行而有所不同，因此许多重要的配置值是使用存在于应用程序根目录中的`.env`文件来定义的。

您的`.env`文件不应提交给应用程序的源代码管理，因为使用您的应用程序的每个开发人员/服务器可能需要不同的环境配置。此外，如果入侵者获得对源代码控制存储库的访问权限，这将构成安全风险，因为任何敏感凭据都会被暴露。

> [!NOTE]
> 有关`.env`文件和基于环境的配置的更多信息，请查看完整的[配置文档](/docs/{{version}}/configuration#environment-configuration)。

<a name="databases-and-migrations"></a>
### 数据库和迁移

现在您已经创建了Laravel应用程序，您可能希望在数据库中存储一些数据。默认情况下，应用程序的`.env`配置文件指定Laravel将与 SQLite 数据库交互。

在创建应用程序的过程中，Laravel为您创建了`database/database.sqlite`文件，并运行了必要的迁移来创建应用程序的数据库表。

如果您更喜欢使用其他数据库驱动程序，例如 MySQL 或 PostgreSQL，您可以更新`.env`配置文件以使用适当的数据库。例如，如果您想使用MySQL，请更新`.env`配置文件的`DB_*`变量，如下所示：

```ini
DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=laravel
DB_USERNAME=root
DB_PASSWORD=
```

如果您选择使用 SQLite 以外的数据库，则需要创建数据库并运行应用程序的[数据库迁移](/docs/{{version}}/migrations)：

```shell
php artisan migrate
```

> [!NOTE]
> 如果您在 macOS 或 Windows 上进行开发，需要在本地安装 MySQL、PostgreSQL 或 Redis，请考虑使用[牧群专业版](https://herd.laravel.com/#plans)或[DBngin](https://dbngin.com/)。

<a name="directory-configuration"></a>
### 目录配置

Laravel 应始终在为您的 Web 服务器配置的“Web 目录”的根目录之外提供服务。您不应尝试在“Web 目录”的子目录之外提供Laravel应用程序。尝试这样做可能会暴露应用程序中存在的敏感文件。

<a name="installation-using-herd"></a>
## 使用 Herd 安装

[Laravel 畜群](https://herd.laravel.com)是一款适用于 macOS 和 Windows 的极快的原生Laravel和PHP开发环境。 Herd 包含了开始Laravel开发所需的一切，包括PHP和 Nginx。

安装 Herd 后，您就可以开始使用Laravel进行开发了。 Herd 包括`php`、`composer`、`laravel`、`expose`、`node`、`npm`和`nvm`的命令行工具。

> [!NOTE]
> [牧群专业版](https://herd.laravel.com/#plans)为 Herd 增添了额外的强大功能，例如创建和管理本地 MySQL、Postgres 和 Redis 数据库的能力，以及本地邮件查看和日志监控的能力。

<a name="herd-on-macos"></a>
### macOS 上的羊群

如果您在macOS上开发，可以从[群网站](https://herd.laravel.com)下载Herd安装程序。安装程序会自动下载最新版本的PHP并将您的 Mac 配置为始终在后台运行[nginx](https://www.nginx.com/)。

macOS 版 Herd 使用[域名解析](https://en.wikipedia.org/wiki/Dnsmasq)来支持“停放”目录。停放目录中的任何Laravel个应用程序将自动由 Herd 提供服务。默认情况下，Herd 在`~/Herd`处创建一个停放目录，您可以使用其目录名称访问`.test`域中此目录中的任何Laravel个应用程序。

安装 Herd 后，创建新的Laravel应用程序的最快方法是使用与 Herd 捆绑在一起的Laravel CLI：

```shell
cd ~/Herd
laravel new my-app
cd my-app
herd open
```

当然，您始终可以通过 Herd 的 UI 管理您的停放目录和其他PHP设置，该 UI 可以从系统托盘中的 Herd 菜单打开。

您可以通过查看[牛群文档](https://herd.laravel.com/docs)来了解更多关于Herd的信息。

<a name="herd-on-windows"></a>
### Windows 上的羊群

您可以在[群网站](https://herd.laravel.com/windows)下载Herd的Windows安装程序。安装完成后，您可以启动 Herd 来完成登录过程并首次访问 Herd UI。

左键单击 Herd 的系统托盘图标即可访问 Herd UI。右键单击可打开快捷菜单，可访问您日常所需的所有工具。

在安装过程中，Herd 在您的主目录`%USERPROFILE%\Herd`处创建一个“parked”目录。停放目录中的任何Laravel个应用程序将自动由 Herd 提供服务，并且您可以使用其目录名称访问`.test`域中此目录中的任何Laravel个应用程序。

安装 Herd 后，创建新的Laravel应用程序的最快方法是使用与 Herd 捆绑在一起的LaravelCLI。首先，打开 Powershell 并运行以下命令：

```shell
cd ~\Herd
laravel new my-app
cd my-app
herd open
```

您可以通过查看[适用于 Windows 的 Herd 文档](https://herd.laravel.com/docs/windows)来了解更多关于Herd的信息。

<a name="ide-support"></a>
## IDE支持

在开发Laravel个应用程序时，您可以自由使用任何您想要的代码编辑器。 [Laravel LSP](https://github.com/laravel/lsp)提供框架感知编辑器支持，包括代码完成、悬停信息、诊断、文档链接、转到定义以及针对Laravel和Blade代码的快速修复。

要安装LaravelLSP，请通过Composer进行全局安装。确保Composer的全局供应商bin目录位于您的`PATH`上：

```shell
composer global require laravel/lsp
```

如果您正在寻找轻量级且可扩展的编辑器，[VS Code](https://code.visualstudio.com)或[游标](https://cursor.com)结合官方的[Laravel VS代码扩展](https://marketplace.visualstudio.com/items?itemName=laravel.vscode-laravel)提供语法高亮、代码片段、Artisan命令集成以及自动LaravelLSP支持。官方Laravel分机也可用于[崇高的文字](https://github.com/laravel/sublime-extension)和[泽德](https://github.com/laravel/zed-extension)。其他语言服务器兼容编辑器（包括 Neovim 和 OpenCode）的设置说明请参阅[Laravel LSP库](https://github.com/laravel/lsp)。

要获得对Laravel的广泛而强大的支持，请查看[PhpStorm](https://www.jetbrains.com/phpstorm/laravel/?utm_source=laravel.com&utm_medium=link&utm_campaign=laravel-2025&utm_content=partner&ref=laravel-2025)，一个 JetBrains IDE。 PhpStorm 的内置Laravel框架支持包括Blade模板、Eloquent模型、路由、视图、翻译和组件的智能自动完成，以及跨Laravel项目的强大代码生成和导航。

对于那些寻求基于云的开发体验的人来说，[Firebase工作室](https://firebase.studio/)可以直接在浏览器中即时访问Laravel进行构建。由于无需进行零设置，Firebase Studio 可以轻松地从任何设备开始构建Laravel应用程序。

<a name="laravel-and-ai"></a>
## Laravel与人工智能

[Laravel 提升](https://github.com/laravel/boost)是一个强大的工具，弥合了人工智能编码代理和Laravel应用程序之间的差距。 Boost 为 AI 代理提供了Laravel特定的上下文、工具和指南，以便它们可以生成遵循Laravel约定的更准确、特定于版本的代码。

当您在Laravel应用程序中安装 Boost 时，AI 代理可以访问超过 15 个专用工具，包括了解您正在使用哪些软件包、查询数据库、搜索Laravel文档、读取浏览器日志、生成测试以及通过 Tinker 执行代码的能力。

此外，Boost 使 AI 代理能够访问超过 17,000 份矢量化的Laravel生态系统文档，这些文档特定于您安装的软件包版本。这意味着代理可以针对您的项目使用的确切版本提供指导。

Boost 还包括Laravel维护的人工智能指南，帮助代理遵循框架约定，编写适当的测试，并避免生成Laravel代码时的常见陷阱。

<a name="installing-laravel-boost"></a>
### 正在安装LaravelBoost

Boost 可以安装在运行PHP8.1 或更高版本的Laravel10、11、12 和 13 应用程序中。首先，安装 Boost 作为开发依赖项：

```shell
composer require laravel/boost --dev
```

安装后，运行交互式安装程序：

```shell
php artisan boost:install
```

安装程序将自动检测您的 IDE 和 AI 代理，允许您选择对您的项目有意义的功能。 Boost 尊重现有的项目约定，并且默认情况下不会强制执行固执己见的样式规则。

> [!NOTE]
> 了解更多关于Boost，请查看[Laravel GitHub 上的 Boost 存储库](https://github.com/laravel/boost)。

<a name="adding-custom-ai-guidelines"></a>
#### 添加自定义 AI 指南

要使用您自己的自定义 AI 指南来增强LaravelBoost，请将`.blade.php`或`.md`文件添加到应用程序的`.ai/guidelines/*`目录中。当您运行`boost:install`时，这些文件将自动包含在LaravelBoost 的指南中。

<a name="next-steps"></a>
## 下一步

现在您已经创建了Laravel应用程序，您可能想知道接下来要学习什么。首先，我们强烈建议通过阅读以下文档来熟悉Laravel的工作原理：

<div class="content-list" markdown="1">

- [请求生命周期](/docs/{{version}}/lifecycle)
- [配置](/docs/{{version}}/configuration)
- [目录结构](/docs/{{version}}/structure)
- [前端](/docs/{{version}}/frontend)
- [服务容器](/docs/{{version}}/container)
- [门面](/docs/{{version}}/facades)

</div>

您想要如何使用Laravel也将决定您旅程的后续步骤。使用Laravel的方法有多种，我们将探讨下面框架的两个主要用例。

<a name="laravel-the-fullstack-framework"></a>
### Laravel 全栈框架

Laravel可以作为全栈框架。通过“全栈”框架，我们的意思是您将使用Laravel将请求路由到您的应用程序，并通过[Blade 模板](/docs/{{version}}/blade)或单页应用程序混合技术（如[Inertia](https://inertiajs.com)）呈现您的前端。这是使用Laravel框架最常见的方式，并且在我们看来，也是使用Laravel最有效的方式。

如果这就是您打算使用Laravel的方式，您可能需要查看我们关于[前端开发](/docs/{{version}}/frontend)、[路由](/docs/{{version}}/routing)、[视图](/docs/{{version}}/views)或[Eloquent ORM](/docs/{{version}}/eloquent)的文档。此外，您可能有兴趣了解[Livewire](https://livewire.laravel.com)和[Inertia](https://inertiajs.com)等社区包。这些包允许您使用Laravel作为全栈框架，同时享受单页 JavaScript 应用程序提供的许多 UI 优势。

如果您使用Laravel作为全栈框架，我们也强烈鼓励您学习如何使用[Vite](/docs/{{version}}/vite)编译应用程序的 CSS 和 JavaScript。

> [!NOTE]
> 如果您想抢占先机构建您的应用程序，请查看我们的官方[应用入门套件](/docs/{{version}}/starter-kits)之一。

<a name="laravel-the-api-backend"></a>
### LaravelAPI后端

Laravel还可以作为 JavaScript 单页应用程序或移动应用程序的 API 后端。例如，您可以使用Laravel作为[Next.js](https://nextjs.org)应用程序的 API 后端。在这种情况下，您可以使用Laravel为您的应用程序提供[认证](/docs/{{version}}/sanctum)和数据存储/检索，同时还可以利用Laravel的强大服务，例如队列、电子邮件、通知等。

如果这就是您打算使用Laravel的方式，您可能需要查看我们关于[路由](/docs/{{version}}/routing)、[Laravel Sanctum](/docs/{{version}}/sanctum)和[Eloquent ORM](/docs/{{version}}/eloquent)的文档。
