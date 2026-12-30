# 开发环境

- [简介](#introduction)
- [在本地运行您的应用程序](#running-your-application-locally)
    - [WebSocket](#websockets)
    - [验证命令](#verification-commands)
- [使用 AI 代理进行开发](#developing-with-ai-agents)
    - [项目指导和技能](#project-instructions-and-skills)
    - [版本匹配的框架文档](#version-matched-framework-documentation)
    - [使用云代理进行开发](#developing-with-cloud-agents)

<a name="introduction"></a>
## 简介

Laravel Go 日常开发主要使用以下工具：`laravel dev`用于同时运行服务器、队列工作进程和 Vite；Go 工具链用于构建和测试后端；AI 编程助手可以协助实现、验证功能。

本指南涵盖您的本地开发工作流程以及如何充分利用每个新应用程序中包含的代理说明、技能和云代理工作流程。

<a name="running-your-application-locally"></a>
## 在本地运行您的应用程序

当您在本地开发应用程序时，您通常希望 Web 服务器、队列工作器和 Vite 的资源服务器同时运行。三项都以`laravel dev`开始：

```shell
laravel dev
```

当`laravel dev`运行时，保存`.go`文件，`go.mod`、`go.sum`或`.env`将重建并重新启动服务器和队列工作器，并在服务器准备就绪后刷新浏览器。 `resources/`前端编辑通过Vite热加载，`resources/views/`模板编辑自动刷新页面。

如果您想单独运行单个进程，例如手动重启服务器时保持 Vite 运行，请使用`package.json`中的单独脚本：

```shell
npm run dev:server
npm run dev:queue
npm run dev:vite
```

从项目内的任何目录（例如`laravel migrate`或`laravel route:list`）通过`laravel`CLI 运行应用程序的[控制台命令](console.md)。在未安装`laravel`CLI的环境中，请改为通过Go运行命令：

```shell
go run . route:list
```

<a name="websockets"></a>
### WebSocket

如果您的应用程序通过 WebSocket 广播事件，请在另一个终端中与`laravel dev`一起运行本地混响服务器：

```shell
laravel reverb:start
```

要了解更多有关配置本地服务器的信息，请查看[WebSocket 指南](websockets.md)。

<a name="verification-commands"></a>
### 验证命令

在打开拉取请求或提交更改之前，请运行测试套件、Go 检查和前端检查以尽早捕获错误：

```shell
go test ./...
gofmt -w .
go vet ./...
npm run types:check
npm run check
```

要在迭代时专注于单个包或测试，请将包路径和`-run`过滤器传递给 Go，例如`go test ./tests/feature -run TestPosts`。当你的 Go 文件没有改变时，Go 会缓存通过测试运行，所以当你想在改变`.env`、环境变量或外部状态后强制每个测试再次运行时，请传递`-count=1`：

```shell
go test -count=1 ./...
```

要自动修复前端 lint 和格式问题，请运行`npm run check:fix`。要了解有关编写功能测试和配置测试数据库的更多信息，请查看[测试指南](testing.md)。

<a name="developing-with-ai-agents"></a>
## 使用 AI 代理进行开发

Laravel 的可预测包布局、显式接线和快速测试反馈循环为 AI 编码代理提供了编写惯用代码所需的上下文。每个新的 Laravel 应用程序都包含项目说明和重点代理技能，这些技能告诉代理程序包所属的位置、应用程序的测试方式以及在哪里阅读已安装框架版本的确切文档。

<a name="project-instructions-and-skills"></a>
### 项目指导和技能

在每个新应用程序的根目录下，你会发现两个指令文件和一个`.agents/skills/`目录：

- `AGENTS.md`为编码代理提供应用程序布局、验证命令和约定的简明概述，包括面向资源的处理函数包、测试实践以及新包所属的位置。
- `CLAUDE.md`导入`@AGENTS.md`，因此查找任一文件的工具都会读取相同的指令。
- `.agents/skills/` 拥有七个[代理技巧](https://agentskills.io)，代理在处理应用程序的特定区域时按需加载：
    - `writing-laravel-go-apps`帮助代理找到已安装的框架文档，按域组织包，编写精益的 CRUD 处理函数包和子资源，提取`actions/`中可重用的操作函数，并遵循 Laravel for Go 习惯用法。
    - `database-and-models`涵盖模型结构、关系标签和预加载、`migrations.All`中注册的仅前向迁移、`database/factories/`中的框架表助手和工厂。
    - `validation-and-input`涵盖键入的正文验证（`r.Validate`和`r.Bind`）、查询结构（`r.Query`和`r.QueryInto`）、`validation.For`和`rule.Field`、`model.Unique`/`model.Exists`以及自定义规则。
    - `auth-and-authorization`涵盖`auth.Session[models.User]`、`models.CurrentUser`、命名认证路由、`auth.Ability`策略功能和`auth.Authorize`检查。
    - `queues-and-workflows`涵盖后台任务、队列任务、持久工作流程和事件/监听器之间的选择、`jobs.All`/`workflows.All`/`listeners.All`中的显式注册、确定性工作流程步骤和精简计划回调。
    - `testing-laravel-go-apps`指导代理在`tests/feature/`下编写HTTP功能测试，使用`laraveltest.RefreshDatabase`和工厂，伪造子系统，并直接用`client.Context()`测试任务，监听器和调度逻辑。
    - `inertia-frontend`指导代理构建 Inertia v3、React、TypeScript 和 Tailwind CSS v4 页面、表单、共享 props 和 Vite Plus 资源。

随着您的应用程序的增长，更新`AGENTS.md`和`.agents/skills/`。添加有关您的领域术语、`services/services.go`中的自定义服务以及内部约定的注释，以便每个代理会话都遵循您团队的模式。

<a name="version-matched-framework-documentation"></a>
### 版本匹配的框架文档

由于 Laravel for Go 发展迅速，依赖于记忆的训练数据或网络搜索的 AI 代理可能会猜测过时的签名或混淆其他框架的 API。为了防止这种情况，`go.laravel.com`模块捆绑了您的应用程序所依赖的确切版本的完整 Markdown 指南。

`writing-laravel-go-apps`技能包括一个小帮助程序脚本，用于打印当前`go.mod`的已安装文档目录的路径：

```shell
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh
```

代理运行此脚本来读取`<docs>/documentation.md`并在编写代码之前打开他们正在开发的功能的确切指南。您可以随时运行该脚本来搜索或浏览与您的应用程序安装版本相匹配的离线指南。

<a name="developing-with-cloud-agents"></a>
### 使用云代理进行开发

除了本地开发之外，Laravel for Go 还可以与云编码代理（如[放大器](https://ampcode.com)、[游标](https://cursor.com)和[德文](https://devin.ai)）很好地配合。并行运行多个云代理可以让您比一次在一个分支上串行工作更快地完成功能、重构和错误修复：

- **跨功能的并行进度。** 您可以一次将独立的任务分配给单独的云代理，例如添加资源端点、编写后台任务和更新 Inertia 页面，然后在拉取请求完成时查看它们。
- **审阅前快速验证。**  Go 的快速编译、`go vet`、TypeScript 的类型检查器以及 Laravel 的隔离数据库功能测试为远程代理提供了清晰、客观的反馈。与`AGENTS.md`、`.agents/skills/`以及捆绑的版本匹配文档配合使用，云代理可以实现一项功能，运行`go test ./...`和`npm run check`，自行修复任何问题，并打开准备审查的拉取请求。
- **实时审查每个拉取请求。**  当您在[Laravel Cloud](deployment.md#deploying-to-laravel-cloud)上托管应用程序时，预览环境会自动构建和部署每个拉取请求。您可以在合并之前在真实浏览器中通过实时预览 URL 测试代理的工作，甚至无需在本地签出分支。

为了充分利用并行云代理，请使用[`RefreshDatabase`](testing.md#refreshing-the-database)和子系统模拟来保持测试快速且独立，随着架构的增长保持`AGENTS.md`最新，并将功能分解为代理可以端到端验证的清晰、独立的任务。
