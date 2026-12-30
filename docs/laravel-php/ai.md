# 使用 AI 智能体开发

 - [简介](#introduction)
     - [为什么选择Laravel进行人工智能开发？](#why-laravel-for-ai-development)
 - [Laravel 提升](#laravel-boost)
     - [安装](#installation)
     - [可用工具](#available-tools)
     - [人工智能指南](#ai-guidelines)
     - [代理技巧](#agent-skills)
     - [文献检索](#documentation-search)
     - [代理整合](#agents-integration)

<a name="introduction"></a>
## 简介

Laravel 具有独特的定位，是人工智能辅助和代理开发的最佳框架。 [克劳德·科德](https://docs.anthropic.com/en/docs/claude-code)、[开放代码](https://opencode.ai)、[游标](https://cursor.com)、[GitHub 副驾驶](https://github.com/features/copilot)等人工智能编码代理的兴起改变了开发人员编写代码的方式。这些工具可以生成完整的功能、调试复杂的问题并以前所未有的速度重构代码 - 但它们的有效性在很大程度上取决于它们对代码库的理解程度。

<a name="why-laravel-for-ai-development"></a>
### 为什么选择Laravel进行人工智能开发？

Laravel固执己见的惯例和明确定义的结构使其成为人工智能辅助开发的理想框架。当您要求人工智能代理添加控制器时，它确切地知道将其放置在哪里。当您需要新的迁移时，命名约定和文件位置是可预测的。这种一致性消除了在更灵活的框架中经常导致人工智能工具出错的猜测。

除了文件组织之外，Laravel的表达语法和全面的文档为人工智能代理提供了生成准确、惯用的代码所需的上下文。 Eloquent关系、表单请求和中间件等功能遵循代理可以可靠理解和复制的模式。结果是人工智能生成的代码看起来像是由经验丰富的Laravel开发人员编写的，而不是由通用的PHP片段拼接而成。

<a name="laravel-boost"></a>
## Laravel 提升

[Laravel 提升](https://github.com/laravel/boost)弥合了人工智能编码代理和您的Laravel应用程序之间的差距。 Boost 是一款 MCP（模型上下文协议）服务器，配备了超过 15 个专用工具，可让 AI 代理深入了解应用程序的结构、数据库、路由等。当您安装 Boost 时，您的 AI 代理就会从通用代码助手转变为了解您的特定应用程序的Laravel专家。

Boost 提供了三大功能：一套用于检查应用程序并与之交互的 MCP 工具、专为Laravel生态系统精心设计的可组合 AI 指南，以及包含超过 17,000 条Laravel特定知识的强大文档 API。

<a name="installation"></a>
### 安装

Boost 可以安装在运行PHP8.1 或更高版本的Laravel10、11、12 和 13 应用程序中。首先，安装 Boost 作为开发依赖项：

```shell
composer require laravel/boost --dev
```

安装后，运行交互式安装程序：

```shell
php artisan boost:install
```

安装程序将自动检测您的 IDE 和 AI 代理，允许您选择对您的项目有意义的集成。 Boost 将生成必要的配置文件，例如 MCP 兼容编辑器的`.mcp.json`和 AI 上下文的指南文件。

> [!NOTE]
> 如果您希望每个开发人员配置自己的环境，则可以将生成的配置文件（如`.mcp.json`、`CLAUDE.md`和`boost.json`）安全地添加到您的`.gitignore`中。

<a name="available-tools"></a>
### 可用工具

Boost 通过模型上下文协议向 AI 代理公开一套全面的工具。这些工具使代理能够深入了解您的Laravel应用程序并与之交互：

<div class="content-list" markdown="1">

- **应用程序自省** - 查询您的PHP和Laravel版本，列出已安装的软件包，并检查您的应用程序的配置和环境变量。
- **数据库工具** - 检查您的数据库架构、执行只读查询并了解您的数据结构，而无需离开对话。
- **路由检查** - 列出所有已注册的路由及其中间件、控制器和参数。
- **Artisan命令** - 发现可用的Artisan命令及其参数，使代理能够建议并执行适合您任务的正确命令。
- **日志分析** - 读取并分析应用程序的日志文件以帮助调试问题。
- **浏览器日志** - 使用Laravel的前端工具进行开发时访问浏览器控制台日志和错误。
- **Tinker 集成** - 通过LaravelTinker 在您的应用程序上下文中执行PHP代码，允许代理测试假设并验证行为。
- **文档搜索** - 搜索Laravel生态系统文档，并根据您安装的软件包版本定制结果。

</div>

<a name="ai-guidelines"></a>
### 人工智能指南

Boost 包括一套专为Laravel生态系统而设计的全面的人工智能指南。这些指南教导人工智能代理如何编写惯用的Laravel代码，遵循框架约定，并避免常见的陷阱。指南是可组合的且具有版本感知能力，这意味着代理会收到适合您的确切软件包版本的指令。

适用于Laravel本身以及Laravel生态系统中超过 16 个软件包的指南，包括：

<div class="content-list" markdown="1">

- Livewire（2.x、3.x、4.x）
- Inertia.js（React、Svelte 和 Vue 变体）
- Tailwind CSS（3.x 和 4.x）
- 灯丝（3.x 和 4.x）
- PHPUnit
- Pest PHP
- Laravel Pint
- 还有更多

</div>

当您运行`boost:install`时，Boost会自动检测您的应用程序使用哪些软件包，并将相关指南组装到您项目的AI上下文文件中。

<a name="agent-skills"></a>
### 代理技巧

[代理技巧](https://agentskills.io/home)是轻量级的、有针对性的知识模块，代理在处理特定领域时可以按需激活。与预先加载的指南不同，技能仅在相关时才加载详细模式和最佳实践，从而减少上下文膨胀并提高人工智能生成代码的相关性。

技能适用于流行的Laravel包，例如Livewire、Inertia、Tailwind CSS、Pest等。当您运行`boost:install`并选择技能作为功能时，会根据`composer.json`中检测到的软件包自动安装技能。

<a name="documentation-search"></a>
### 文献检索

Boost 包含一个强大的文档 API，使 AI 代理能够访问超过 17,000 份Laravel生态系统文档。与一般的 Web 搜索不同，此文档经过索引、矢量化和过滤，以匹配您的确切包版本。

当代理需要了解某个功能的工作原理时，它可以搜索 Boost 的文档 API 并接收准确的、特定于版本的信息。这消除了人工智能代理建议旧框架版本中已弃用的方法或语法的常见问题。

<a name="agents-integration"></a>
### 代理整合

Boost 与支持模型上下文协议的流行 IDE 和 AI 工具集成。有关 Cursor、Claude Code、Codex、Gemini CLI、GitHub Copilot 和 Junie 的详细设置说明，请参阅 Boost 文档的[设置您的代理](/docs/{{version}}/boost#set-up-your-agents)部分。
