# Boost

- [简介](#introduction)
- [安装](#installation)
    - [设置您的代理](#set-up-your-agents)
    - [保持 Boost 资源更新](#keeping-boost-resources-updated)
- [MCP服务器](#mcp-server)
    - [可用的 MCP 工具](#available-mcp-tools)
    - [手动注册 MCP 服务器](#manually-registering-the-mcp-server)
- [人工智能指南](#ai-guidelines)
    - [可用的人工智能指南](#available-ai-guidelines)
    - [添加自定义 AI 指南](#adding-custom-ai-guidelines)
    - [推翻 Boost AI 指南](#overriding-boost-ai-guidelines)
    - [第三方软件包 AI 指南](#third-party-package-ai-guidelines)
- [代理技巧](#agent-skills)
    - [可用技能](#available-skills)
    - [定制技能](#custom-skills)
    - [压倒一切的技能](#overriding-skills)
    - [第三方封装技巧](#third-party-package-skills)
- [指导方针与技能](#guidelines-vs-skills)
- [项目规则](#project-rules)
    - [录音规则](#recording-rules)
    - [推断您的应用程序的约定](#inferring-your-applications-conventions)
    - [禁用项目规则](#disabling-project-rules)
- [文档API](#documentation-api)
- [扩展提升](#extending-boost)
    - [添加对其他 IDE/AI 代理的支持](#adding-support-for-other-ides-ai-agents)

<a name="introduction"></a>
## 简介

LaravelBoost 通过提供基本指南和代理技能来加速人工智能辅助开发，帮助人工智能代理编写遵循Laravel最佳实践的高质量Laravel应用程序。

Boost 还提供了强大的Laravel生态系统文档 API，它将内置的 MCP 工具与包含超过 17,000 条Laravel特定信息的广泛知识库相结合，所有这些都通过使用嵌入的语义搜索功能来增强，以获得精确的上下文感知结果。 Boost 指示 Claude Code 和 Cursor 等 AI 代理使用此 API 来了解最新的Laravel功能和最佳实践。

<a name="installation"></a>
## 安装

LaravelBoost可以通过Composer安装：

```shell
composer require laravel/boost --dev
```

接下来，安装 MCP 服务器和编码指南：

```shell
php artisan boost:install
```

`boost:install`命令将为您在安装过程中选择的编码代理生成相关的代理指南和技能文件。如果`CLAUDE.md`或`AGENTS.md`等指导文件已经存在，Boost只会替换其`<laravel-boost-guidelines>`块内的内容，因此您在该块之外写入的任何内容都会被保留。

一旦安装了LaravelBoost，您就可以开始使用 Cursor、Claude Code 或您选择的 AI 代理进行编码。

> [!NOTE]
> 请随意将生成的MCP配置文件（`.mcp.json`）、指南文件（`CLAUDE.md`、`AGENTS.md`、`junie/`等）和`boost.json`配置文件添加到您的应用程序的`.gitignore`中，因为这些文件在运行`boost:install`和`boost:update`时会自动重新生成。

<a name="set-up-your-agents"></a>
### 设置您的代理

```text tab=Cursor
1. Open the command palette (`Cmd+Shift+P` or `Ctrl+Shift+P`)
2. Press `enter` on "/open MCP Settings"
3. Turn the toggle on for `laravel-boost`
```

```text tab=Claude Code
Claude Code support is typically enabled automatically. If you find it isn't, open a shell in the project's directory and run the following command:

claude mcp add -s local -t stdio laravel-boost php artisan boost:mcp
```

```text tab=Codex
Codex support is typically enabled automatically. If you find it isn't, open a shell in the project's directory and run the following command:

codex mcp add laravel-boost -- php "artisan" "boost:mcp"
```

```text tab=GitHub Copilot (VS Code)
1. Open the command palette (`Cmd+Shift+P` or `Ctrl+Shift+P`)
2. Press `enter` on "MCP: List Servers"
3. Arrow to `laravel-boost` and press `enter`
4. Choose "Start server"
```

```text tab=Junie
1. Press `shift` twice to open the command palette
2. Search "MCP Settings" and press `enter`
3. Check the box next to `laravel-boost`
4. Click "Apply" at the bottom right
```

<a name="keeping-boost-resources-updated"></a>
### 保持 Boost 资源更新

您可能需要定期更新本地 Boost 资源（AI 指南和技能），以确保它们反映您已安装的Laravel生态系统包的最新版本。为此，可以使用`boost:update` Artisan命令。

```shell
php artisan boost:update
```

您还可以通过将其添加到您的Composer“post-update-cmd”脚本中来自动执行此过程：

```json
{
  "scripts": {
    "post-update-cmd": [
      "@php artisan boost:update --ansi"
    ]
  }
}
```

默认情况下，`boost:update`命令还将扫描您的应用程序中是否有任何新安装的软件包，并提供发布其相应的指南和技能。当命令以非交互方式运行时（例如从Composer脚本运行），将跳过此提示。如果您希望 Boost 只更新应用程序中已经发布的现有 Boost 资源，您可以使用`--no-discover`选项：

```shell
php artisan boost:update --no-discover
```

<a name="mcp-server"></a>
## MCP服务器

LaravelBoost 提供了一个 MCP（模型上下文协议）服务器，它为 AI 代理提供了与您的Laravel应用程序交互的工具。这些工具使代理能够检查应用程序的结构、查询数据库、执行代码等等。

<a name="available-mcp-tools"></a>
### 可用的 MCP 工具

<div class="overflow-auto">

| 名称                 | 注释                                                                                                       |
| -------------------- | ----------------------------------------------------------------------------------------------------------- |
| 应用信息     | 读取PHP和Laravel版本、数据库引擎、包含版本的生态系统包列表以及Eloquent模型 |
| 浏览器日志         | 从浏览器读取日志和错误                                                                       |
| 数据库连接 | 检查可用的数据库连接，包括默认连接                                    |
| 数据库查询       | 对数据库执行查询                                                                        |
| 数据库架构      | 读取数据库架构                                                                                    |
| 获取绝对URL     | 将相对路径 URI 转换为绝对路径 URI，以便代理生成有效的 URL                                        |
| 上次错误           | 从应用程序的日志文件中读取最后一个错误                                                        |
| 读取日志条目     | 读取最后 N 个日志条目                                                                                 |
| 记录规则          | 将持久的[项目规则](#project-rules)记录到`.ai/rules`中，以便未来的代理继承它                |
| 搜索文档          | 查询Laravel托管文档API服务，根据已安装的包检索文档    |

</div>

<a name="manually-registering-the-mcp-server"></a>
### 手动注册 MCP 服务器

有时您可能需要使用您选择的编辑器手动注册LaravelBoost MCP 服务器。您应该使用以下详细信息注册 MCP 服务器：

<table>
<tr><td><strong>Command</strong></td><td><code>php</code></td></tr>
<tr><td><strong>Args</strong></td><td><code>artisan boost:mcp</code></td></tr>
</table>

JSON 示例：

```json
{
    "mcpServers": {
        "laravel-boost": {
            "command": "php",
            "args": ["artisan", "boost:mcp"]
        }
    }
}
```

<a name="ai-guidelines"></a>
## 人工智能指南

AI 指南是可组合的指令文件，预先加载，为 AI 代理提供有关Laravel生态系统包的基本上下文。这些指南包含核心约定、最佳实践和特定于框架的模式，可帮助代理生成一致的高质量代码。

<a name="available-ai-guidelines"></a>
### 可用的人工智能指南

Laravel Boost 包含以下软件包和框架的 AI 指南。 `core`指南为 AI 提供适用于所有版本的给定软件包的通用建议。

<div class="overflow-auto">

| 套餐           | 支持的版本     |
| ----------------- | ---------------------- |
| 核心与提升      | 核心                   |
| Laravel 框架 | 核心、10.x、11.x、12.x、13.x |
| Livewire          | 核心、2.x、3.x、4.x    |
| 通量用户界面           | 核心、免费、专业        |
| Folio             | 核心                   |
| Herd              | 核心                   |
| Inertia Laravel   | 核心、1.x、2.x、3.x    |
| Inertia 反应     | 核心、1.x、2.x、3.x    |
| Inertia 视觉       | 核心、1.x、2.x、3.x    |
| Inertia 苗条    | 核心、1.x、2.x、3.x    |
| MCP               | 核心                   |
| Pennant           | 核心                   |
| Pest              | 核心、3.x、4.x         |
| PHPUnit           | 核心                   |
| Pint              | 核心                   |
| Sail              | 核心                   |
| Tailwind CSS      | 核心、3.x、4.x         |
| Livewire 伏特     | 核心                   |
| 寻路者         | 核心                   |
| 强制测试     | 有条件的            |

</div>

> **注意：** 为了使您的 AI 指南保持最新，请参阅[保持 Boost 资源更新](#keeping-boost-resources-updated)部分。

<a name="adding-custom-ai-guidelines"></a>
### 添加自定义 AI 指南

要使用您自己的自定义 AI 指南来增强LaravelBoost，请将`.blade.php`或`.md`文件添加到应用程序的`.ai/guidelines/*`目录中。当您运行`boost:install`时，这些文件将自动包含在LaravelBoost 的指南中。

<a name="overriding-boost-ai-guidelines"></a>
### 推翻 Boost AI 指南

您可以通过使用匹配的文件路径创建自己的自定义指南来覆盖 Boost 的内置 AI 指南。当您创建与现有 Boost 指南路径匹配的自定义指南时，Boost 将使用您的自定义版本而不是内置版本。

例如，要覆盖 Boost 的“InertiaReact v2 Form Guidance”指南，请在`.ai/guidelines/inertia-react/2/forms.blade.php`处创建一个文件。当您运行`boost:install`时，Boost 将包含您的自定义指南而不是默认指南。

<a name="third-party-package-ai-guidelines"></a>
### 第三方软件包 AI 指南

如果您维护第三方软件包并希望 Boost 为其包含 AI 指南，您可以通过在软件包中添加`resources/boost/guidelines/core.blade.php`文件来实现。当你的包的用户运行`php artisan boost:install`时，Boost会自动加载你的指南。

AI 指南应简要概述您的包的功能，概述任何所需的文件结构或约定，并解释如何创建或使用其主要功能（使用示例命令或代码片段）。保持它们简洁、可操作并专注于最佳实践，以便人工智能可以为您的用户生成正确的代码。这是一个例子：

```markdown
## Package Name

This package provides [brief description of functionality].

### Features

- Feature 1: [clear & short description].
- Feature 2: [clear & short description]. Example usage:

@verbatim
<code-snippet name="How to use Feature 2" lang="php">
$result = PackageName::featureTwo($param1, $param2);
</code-snippet>
@endverbatim
```

<a name="agent-skills"></a>
## 代理技巧

[代理技巧](https://agentskills.io/home)是轻量级的、有针对性的知识模块，代理在处理特定领域时可以按需激活。与预先加载的指南不同，技能仅在相关时才加载详细模式和最佳实践，从而减少上下文膨胀并提高人工智能生成代码的相关性。

当您运行`boost:install`并选择技能作为功能时，会根据您在`composer.json`中检测到的软件包自动安装技能。例如，如果您的项目包含`livewire/livewire`，则`livewire-development`技能将自动安装。无论您拥有哪个软件包，都会安装 Boost 中包含的技能，例如`infer-conventions`。

<a name="available-skills"></a>
### 可用技能

<div class="overflow-auto">

| 技能                      | 套餐        |
| -------------------------- | -------------- |
| Fluxui开发         | 通量用户界面        |
| 对开路由              | Folio          |
| 推断约定          | 升压          |
| Inertia-反应-发展  | Inertia 反应  |
| Inertia轻发展 | Inertia 苗条 |
| Inertia-vue-开发    | Inertia 视觉    |
| Livewire-开发       | Livewire       |
| mcp-开发            | MCP            |
| 三角旗发展        | Pennant        |
| 害虫检测               | Pest           |
| TailwindCSS-开发    | Tailwind CSS   |
| 伏特发展           | 伏特           |
| 寻路者开发      | 寻路者      |

</div>

> **注意：** 为了让您的技能保持最新，请参阅[保持 Boost 资源更新](#keeping-boost-resources-updated)部分。

<a name="custom-skills"></a>
### 定制技能

要创建您自己的自定义技能，请将`SKILL.md`文件添加到应用程序的`.ai/skills/{skill-name}/`目录中。当您运行`boost:update`时，您的自定义技能将与Boost的内置技能一起安装。

例如，要为应用程序的域逻辑创建自定义技能：

```
.ai/skills/creating-invoices/SKILL.md
```

<a name="overriding-skills"></a>
### 压倒一切的技能

您可以通过创建具有匹配名称的自定义技能来覆盖 Boost 的内置技能。当您创建与现有 Boost 技能名称匹配的自定义技能时，Boost 将使用您的自定义版本而不是内置版本。

例如，要覆盖Boost的`livewire-development`技能，请在`.ai/skills/livewire-development/SKILL.md`处创建一个文件。当你运行`boost:update`时，Boost将包含你的自定义技能而不是默认技能。

<a name="third-party-package-skills"></a>
### 第三方封装技巧

如果您维护第三方软件包并希望 Boost 包含其技能，您可以通过在软件包中添加`resources/boost/skills/{skill-name}/SKILL.md`文件来实现。当您的软件包的用户运行`php artisan boost:install`时，Boost 将根据用户偏好自动安装您的技能。

Boost Skills 支持[代理技能格式](https://agentskills.io/what-are-skills)，并且应该构建为包含`SKILL.md`文件的文件夹，其中包含 YAML frontmatter 和 Markdown 指令。 `SKILL.md`文件必须包含所需的前言（`name`和`description`），并且可以选择包含脚本、模板和参考材料。

技能应概述任何所需的文件结构或约定，并解释如何创建或使用其主要功能（使用示例命令或代码片段）。保持它们简洁、可操作并专注于最佳实践，以便人工智能可以为您的用户生成正确的代码：

```markdown
---
name: package-name-development
description: Build and work with PackageName features, including components and workflows.
---

# Package Name Development

## When to use this skill
Use this skill when working with PackageName features...

## Features

- Feature 1: [clear & short description].
- Feature 2: [clear & short description]. Example usage:

$result = PackageName::featureTwo($param1, $param2);
```

<a name="guidelines-vs-skills"></a>
## 指导方针与技能

LaravelBoost 提供了两种不同的方式来为人工智能代理提供有关您的应用程序的背景信息：**指南**和**技能**。

**指南**在 AI 代理启动时预先加载，提供有关广泛应用于您的代码库的Laravel约定和最佳实践的基本背景。

**技能**在处理特定任务时按需激活，包含特定领域的详细模式（例如Livewire组件或Pest测试）。仅在相关时加载技能可以减少上下文膨胀并提高代码质量。

<div class="overflow-auto">

| 方面      | 指南                        | 技能                           |
| ----------- | --------------------------------- | -------------------------------- |
| **已加载**  | 提前、始终存在           | 相关时按需         |
| **范围**   | 广泛、基础               | 重点突出、任务具体           |
| **目的** | 核心约定和最佳实践 | 详细的实施模式 |

</div>

指南和技能都描述了Laravel生态系统。要捕获您自己的应用程序的约定，您应该使用[项目规则](#project-rules)。

<a name="project-rules"></a>
## 项目规则

虽然指南和技能教代理如何编写Laravel，但项目规则教他们如何编写您的申请。规则是您在每次新会话中需要再次解释的任何内容：

<div class="content-list" markdown="1">

- 您、您的代理人或您的队友在此过程中做出的决定。
- 很难让代理人遵循的风格指南和偏好。
- 无法从周围代码推断出的陷阱和约束。

</div>

规则作为 Markdown 文件存储在应用程序的`.ai/rules`目录中，并且应提交给源代码管理。与代理自己的记忆（这是个人的和会话范围的）不同，您的规则与您的团队以及处理您的应用程序的每个代理共享。

每个规则文件在其 frontmatter 中声明它所应用的文件 glob：

```markdown
---
paths:
  - app/Http/Controllers/**
---

# Http Controllers

## Extend BaseController for tenant scoping

All controllers must extend `App\Http\Controllers\BaseController`, which applies the
current tenant's query scope. Extending Laravel's base controller directly will leak
data across tenants.
```

此外，Boost 还维护一个`.ai/rules/index.md`文件，该文件将 glob 映射到其规则文件。指示代理在规划或编辑任何文件之前查阅此索引，因此仅在相关时加载规则：

```markdown
# Project Rules Index

Before planning or editing, find the row whose globs match the file's path and read that rule file.

| Applies to | Rule file |
| --- | --- |
| app/Http/Controllers/** | .ai/rules/controllers.md |
| app/Models/** | .ai/rules/models.md |
```

> [!NOTE]
> 与`.mcp.json`和生成的指南文件不同，`.ai/rules`目录应提交给源代码管理，以便与您的团队共享您的规则。

<a name="recording-rules"></a>
### 录音规则

要记录规则，您可以简单地要求您的代理记住它：

```text
Remember that all money values are stored as integer cents, never as floats.
```

代理将使用`glob`、短`title`和`note`调用Boost的`record-rule`MCP工具。然后Boost会将规则归档到匹配区域下，如果需要的话创建规则文件，并更新索引。

您应该始终使用`record-rule`工具记录规则，而不是手动创建规则文件。作为记录规则的一部分，Boost 会重新生成`.ai/rules/index.md`，代理依靠该索引来发现哪些规则适用于他们正在处理的文件。手动添加的规则文件在下次重新生成索引之前不会被发现。

<a name="inferring-your-applications-conventions"></a>
### 推断您的应用程序的约定

一次记录一项规则对以后很有用；然而，现有的应用程序已经包含了多年的约定。 `infer-conventions`技能将从您已经编写的代码中引导您的规则。首先，请让您的代理使用该技能：

```text
Use the infer-conventions skill
```

该技能将扫描您的应用程序的Laravel个约定维度清单，包括验证、控制器、授权、模型、架构、测试、前端、数据库和控制台，然后是基类、共享trait和模块布局等模式的开放式传递。

该技能记录了您的代码实际执行的操作，而不是它应该执行的操作。它只记录受良好支持的非默认约定，跳过框架默认值和任何Pint或 Rector 已经强制执行的内容，并报告真正的混合模式而不是记录它们。在编写任何规则之前，该技能将呈现它发现的每个约定及其支持证据，以供您批准。如果你想要记录所有发现的约定而无需确认的技能，你可以告诉它“yolo”。

<a name="disabling-project-rules"></a>
### 禁用项目规则

默认情况下启用项目规则。要完全禁用它们，请定义以下环境变量。这将删除`record-rule`MCP工具并停止Boost管理`.ai/rules`目录：

```ini
BOOST_RULES_ENABLED=false
```

<a name="documentation-api"></a>
## 文档API

LaravelBoost 包含一个文档 API，让 AI 代理能够访问包含超过 17,000 条Laravel特定信息的广泛知识库。该 API 使用带有嵌入的语义搜索来提供精确的、上下文感知的结果。

`Search Docs`MCP 工具允许代理查询Laravel托管文档 API 服务，以根据您安装的软件包检索文档。 Boost 的 AI 指南和技能将自动指示您的编码代理使用此 API。

<div class="overflow-auto">

| 套餐           | 支持的版本 |
| ----------------- | ------------------ |
| Laravel 框架 | 10.x、11.x、12.x、13.x |
| 长丝          | 2.x、3.x、4.x、5.x |
| 通量用户界面           | 2.x 免费，2.x 专业版  |
| Inertia           | 1.x、2.x           |
| Livewire          | 1.x、2.x、3.x、4.x |
| 诺瓦              | 4.x、5.x           |
| Pest              | 3.x、4.x           |
| Tailwind CSS      | 3.x、4.x           |

</div>

<a name="extending-boost"></a>
## 扩展提升

Boost 可以与许多流行的 IDE 和 AI 代理一起使用，开箱即用。如果您的编码工具尚不受支持，您可以创建自己的代理并将其与 Boost 集成。

<a name="adding-support-for-other-ides-ai-agents"></a>
### 添加对其他 IDE/AI 代理的支持

要添加对新 IDE 或 AI 代理的支持，请创建一个扩展`Laravel\Boost\Install\Agents\Agent`的类，并根据您的需要实现以下一个或多个契约：

- `Laravel\Boost\Contracts\SupportsGuidelines` - 增加对AI指南的支持。
- `Laravel\Boost\Contracts\SupportsMcp` - 增加对MCP的支持。
- `Laravel\Boost\Contracts\SupportsSkills` - 增加对特工技能的支持。

<a name="writing-the-agent"></a>
#### 编写代理

```php
<?php

declare(strict_types=1);

namespace App;

use Laravel\Boost\Contracts\SupportsGuidelines;
use Laravel\Boost\Contracts\SupportsMcp;
use Laravel\Boost\Contracts\SupportsSkills;
use Laravel\Boost\Install\Agents\Agent;

class CustomAgent extends Agent implements SupportsGuidelines, SupportsMcp, SupportsSkills
{
    // Your implementation...
}
```

实现示例参见[克劳德代码.php](https://github.com/laravel/boost/blob/main/src/Install/Agents/ClaudeCode.php)。

<a name="registering-the-agent"></a>
#### 注册代理

在您的应用程序的`App\Providers\AppServiceProvider`的`boot`方法中注册您的自定义代理：

```php
use Laravel\Boost\Boost;

public function boot(): void
{
    Boost::registerAgent('customagent', CustomAgent::class);
}
```

注册后，运行`php artisan boost:install`时即可选择您的代理。
