# 开发环境

- [简介](#introduction)
- [在本地运行您的应用程序](#running-your-application-locally)
    - [验证命令](#verification-commands)
- [管理Cargo构建工件和磁盘空间](#managing-cargo-build-artifacts-and-disk-space)
    - [共享构建缓存](#the-shared-build-cache)
    - [更快、更小的开发构建](#faster-smaller-development-builds)
    - [清理构建工件](#cleaning-up-build-artifacts)
    - [保持Cargo缓存精简](#keeping-cargo-caches-lean)
- [使用 AI 代理进行开发](#developing-with-ai-agents)
    - [项目指导和技能](#project-instructions-and-skills)
    - [版本匹配的框架文档](#version-matched-framework-documentation)
    - [使用云代理进行开发](#developing-with-cloud-agents)

<a name="introduction"></a>
## 简介

开发 Laravel Rust应用主要会用到几种工具：`laravel dev`同时运行服务器、队列工作进程和 Vite，Cargo构建并测试后端，AI 编程助手可协助实现和验证功能。由于Cargo从源码编译依赖，掌握几项默认设置和开发习惯，可以缩短迭代时间并减少磁盘占用。

本指南涵盖了您的本地开发工作流程、新的 Laravel 应用程序如何控制Cargo构建工件，以及如何利用内置代理指令、技能和云代理工作流程。

<a name="running-your-application-locally"></a>
## 在本地运行您的应用程序

当您在本地开发应用程序时，您通常希望 Web 服务器、队列工作器和 Vite 的资源服务器同时运行。三项都以`laravel dev`开始：

```shell
laravel dev
```

当`laravel dev`运行时，在`src/`、`Cargo.toml`、`Cargo.lock`或`.env`中保存文件会重建并重新启动服务器和队列工作器，并在服务器准备就绪后刷新浏览器。 `resources/`前端编辑通过Vite热加载，`resources/views/`模板编辑自动刷新页面。

如果您想单独运行单个进程，例如手动重启服务器时保持 Vite 运行，请使用`package.json`中的单独脚本：

```shell
npm run dev:server
npm run dev:queue
npm run dev:vite
```

从项目内的任何目录（例如`laravel migrate`或`laravel route:list`）通过`laravel`CLI 运行应用程序的[控制台命令](console.md)。在未安装`laravel`CLI的环境中，可以通过Cargo来运行命令：

```shell
cargo run -- route:list
```

<a name="websockets"></a>
#### WebSockets

如果您的应用程序通过 WebSocket 广播事件，请在启用 Laravel 的`reverb`功能后，在另一个终端中与`laravel dev`一起运行本地Reverb服务器：

```shell
laravel reverb:start
```

要了解更多有关配置本地服务器的信息，请查看[WebSocket 指南](websockets.md)。

<a name="verification-commands"></a>
### 验证命令

在打开拉取请求或提交更改之前，请运行测试套件、linter 和前端检查以尽早捕获错误：

```shell
cargo test
cargo fmt
cargo clippy --all-targets
npm run types:check
npm run check
```

要在迭代时专注于一个测试或模块，请将名称过滤器传递给Cargo，例如`cargo test posts`。要自动修复前端 lint 和格式问题，请运行`npm run check:fix`。要了解有关编写功能测试和配置测试数据库的更多信息，请查看[测试指南](testing.md)。

<a name="managing-cargo-build-artifacts-and-disk-space"></a>
## 管理Cargo构建工件和磁盘空间

Cargo从源代码编译依赖图中的每个包，包括框架、数据库驱动程序和异步运行时。如果您处理多个 Laravel 应用程序、在 Git 工作树之间切换或在调试和发布版本之间切换，则编译后的工件可能会在磁盘上增长到数十 GB。新的 Laravel 应用程序附带两个默认值，可以立即减少占用空间，并且一些Cargo习惯可以随着时间的推移保持磁盘使用情况的可预测性。

<a name="the-shared-build-cache"></a>
### 共享构建缓存

默认情况下，Cargo编译每个项目的`target/`目录中每个依赖项的单独副本。如果你在同一台机器上构建三个 Laravel 应用程序，Cargo通常会分别编译和存储整个依赖树三次。

为了避免重复，每个新的 Laravel 应用程序都包含一个`.cargo/config.toml`文件，该文件将Cargo的中间构建目录指向单个共享位置：

```toml
[build]
build-dir = "{cargo-cache-home}/build/laravel-rust"
```

完成此设置后，Cargo将编译的依赖项和中间工件存储在Cargo缓存主目录下的一个共享目录中（默认情况下在 macOS 和 Linux 上为`~/.cargo/build/laravel-rust`）。每个应用程序自己的`target/`目录都很小，因为它只保存项目的最终二进制文件。

当您创建第二个 Laravel 应用程序，或为功能分支签出新的 Git 工作树时，Cargo重用它已经编译的依赖项。全新构建可在几秒钟内编译应用程序自己的代码，而不是重建整个依赖关系图并将另一个千兆字节或更多字节写入磁盘。

如果您希望将应用程序的构建工件隔离在其自己的`target/`目录中，请从`.cargo/config.toml`中删除`build-dir`行。

<a name="faster-smaller-development-builds"></a>
### 更快、更小的开发构建

每个第三方包的完整调试符号使开发构建的链接速度慢得多，磁盘上的容量也大得多。每个新应用程序都会修剪`Cargo.toml`中的调试信息，同时为您自己的代码保留可读的堆栈跟踪：

```toml
[profile.dev]
debug = "line-tables-only"

[profile.dev.package."*"]
debug = false
```

`debug = "line-tables-only"`将文件名和行号保留在应用程序的panic和回溯中，而无需编写完整的变量调试表。将`[profile.dev.package."*"]`设置为`debug = false`会完全忽略第三方 crate 的调试符号。

如果您附加了本机调试器（例如`lldb`或`gdb`）并想要检查应用程序内的局部变量，请在调试时将`debug = "line-tables-only"`更改为`debug = true`，然后在完成后将其切换回来。

<a name="cleaning-up-build-artifacts"></a>
### 清理构建工件

随着时间的推移，更新Rust工具链、升级依赖项或切换功能标志会将旧的编译工件留在构建缓存中。在删除任何内容之前，预览一下`cargo clean`将删除的内容以及它将回收多少空间：

```shell
cargo clean --dry-run
```

要仅清除当前应用程序的已编译工件，同时在共享缓存中保留已编译的依赖项完整，请传递`--workspace`：

```shell
cargo clean --workspace
```

如果您使用`cargo build --release`运行本地生产构建并希望回收该空间而不影响开发构建，请单独清理发布配置文件：

```shell
cargo clean --release
```

当您想要擦除项目的`target/`目录和`~/.cargo/build/laravel-rust`处的整个共享构建缓存时，请在不带任何标志的情况下运行`cargo clean`：

```shell
cargo clean
```

> [!WARNING]
> 因为`.cargo/config.toml`将`build-dir`指向`~/.cargo/build/laravel-rust`，所以在不带标志的情况下运行`cargo clean`会删除计算机上每个 Laravel 应用程序的共享构建缓存。任何应用程序的下一个构建都将从头开始重新编译其依赖项。当您只想清理当前项目时，请使用`cargo clean --workspace`。

<a name="keeping-cargo-caches-lean"></a>
### 保持Cargo缓存精简

有几个习惯会阻止Cargo在数月的工作中充满你的动力：

- **在Rust升级后清除共享缓存。**每个`rustup update`都会与旧工具链的工件一起生成一组新的已编译工件。更新Rust后运行`cargo clean`一次会立即删除过时的文件。
- **删除旧的Rust工具链。**如果您在稳定版旁边安装夜间或固定的工具链，请使用`rustup toolchain list`列出安装的内容，并使用`rustup toolchain remove <name>`删除不再需要的工具链。
- **仅启用您使用的Cargo功能。**`Cargo.toml`中的可选驱动程序，例如`database-mysql`、`redis`、`s3`或`sqs`，每个驱动程序都会拉入额外的crate。删除应用程序不使用的功能会缩短编译时间和缓存大小。
- **除非需要，否则避免本地发布版本。**发布版本编译整个依赖关系图的单独优化副本。依赖本地开发构建，并在部署时让您的 CI 管道或[Laravel Cloud](deployment.md#deploying-to-laravel-cloud)处理发布构建。
- **留意Cargo的缓存目录。** 除了`~/.cargo/build/laravel-rust`之外，Cargo还将下载的crate档案和解压后的源代码存储在`~/.cargo/registry`中。如果磁盘空间紧张，请检查两个目录以查看空间累积的位置。

<a name="developing-with-ai-agents"></a>
## 使用 AI 代理进行开发

Laravel 的可预测目录布局、强大的静态类型和内置测试辅助工具为 AI 编码代理提供了编写惯用代码所需的上下文。每个新的 Laravel 应用程序都包含项目说明和重点代理技能，这些技能告诉代理文件所属的位置、应用程序的测试方式以及在哪里阅读已安装框架版本的确切文档。

<a name="project-instructions-and-skills"></a>
### 项目指导和技能

在每个新应用程序的根目录下，你会发现两个指令文件和一个`.agents/skills/`目录：

- `AGENTS.md`为编码代理提供应用程序布局、验证命令和约定的简明概述，包括面向资源的处理函数、测试实践以及新代码所属的位置。
- `CLAUDE.md`导入`@AGENTS.md`，因此查找任一文件的工具都会读取相同的指令。
- `.agents/skills/` 拥有七个[代理技巧](https://agentskills.io)，代理在处理应用程序的特定区域时按需加载：
    - `writing-laravel-rust-apps`帮助代理找到已安装的框架文档，按域组织代码，编写精益的 CRUD 处理函数和子资源，在`src/actions/`下提取可重用的操作函数，并遵循 Laravel 的Rust习惯用法。
    - `database-and-models`涵盖`#[model]`结构、类型化列查询、预加载关系、只进迁移、框架表宏以及将每个模型的策略和工厂保存在同一文件中。
    - `validation-and-input`涵盖类型化正文验证（`Valid<T>`和`#[laravel::input]`）、宽松的查询结构（`Query<T>`和`#[laravel::query]`）、所需的授权属性和自定义验证规则。
    - `auth-and-authorization`涵盖`Authenticatable`个用户、`#[laravel::auth::page(...)]`个路由、`Authenticated<User>`、`#[policy]`个结构体以及编译时检查的`user.authorize(...)`个检查。
    - `queues-and-workflows`涵盖任务、队列任务、持久工作流程和事件/监听器之间的选择、声明模块以便发现属性、确定性工作流程步骤和精简计划回调。
    - `testing-laravel-rust-apps`指导代理在`tests/`下编写HTTP功能测试，使用`refresh_database`和模型工厂，伪造子系统，以及直接测试任务、监听器和调度逻辑。
    - `inertia-frontend`指导代理构建 Inertia v3、React、TypeScript 和 Tailwind CSS v4 页面、表单、共享 props 和 Vite Plus 资源。

随着您的应用程序的增长，更新`AGENTS.md`和`.agents/skills/`。添加有关您的领域术语、自定义服务和内部约定的注释，以便每个代理会话都遵循您团队的模式。

<a name="version-matched-framework-documentation"></a>
### 版本匹配的框架文档

由于Rust的 Laravel 发展很快，依赖于记忆的训练数据或网络搜索的 AI 代理可能会猜测过时的签名或混淆其他框架的 API。为了防止这种情况，`laravel-rust`箱捆绑了您的应用程序所依赖的确切版本的完整 Markdown 指南。

`writing-laravel-rust-apps`技能包括一个小帮助程序脚本，用于打印当前`Cargo.lock`的已安装文档目录的路径：

```shell
.agents/skills/writing-laravel-rust-apps/scripts/docs-path.sh
```

代理运行此脚本来读取`<docs>/documentation.md`并在编写代码之前打开他们正在开发的功能的确切指南。您可以随时运行该脚本来搜索或浏览与您的应用程序安装版本相匹配的离线指南。

<a name="developing-with-cloud-agents"></a>
### 使用云代理进行开发

您可以在笔记本电脑上本地为Rust个应用程序构建 Laravel，共享的构建缓存使本地迭代更加顺畅。即便如此，Rust的 Laravel 最佳日常体验来自于云编码代理，例如[放大器](https://ampcode.com)、[游标](https://cursor.com)和[德文](https://devin.ai)，并并行运行其中的几个。

Rust的编译器会在代码运行之前捕获各种错误，但编译大型依赖图并在本地运行完整的测试套件会占用磁盘空间、CPU 和时间。在并行云代理中运行该工作可以让您保持编译器的保证，而无需争夺磁盘空间或等待本地构建：

- **没有本地磁盘空间或硬件压力。** 云沙箱可以在远程计算机上处理编译、构建缓存和测试数据库，因此您在工作时无需不断管理千兆字节的Cargo工件或聆听笔记本电脑风扇的旋转声。
- **并行进度，而不是等待构建。**您可以一次将三到四个独立任务分配给单独的云代理，例如添加资源端点、编写后台任务、更新Inertia页面，并在拉取请求到达时对其进行审查，而不是在单个分支上一次完成一个编译和测试周期。
- **审阅前快速验证。** Rust的类型检查器、`cargo clippy`、TypeScript 的类型检查器和 Laravel 的隔离数据库功能测试为远程代理提供快速、客观的反馈。与`AGENTS.md`、`.agents/skills/`以及捆绑的版本匹配文档配合使用，云代理可以实现一项功能，运行`cargo test`和`npm run check`，自行解决编译器或测试失败，并打开准备审查的拉取请求。
- **实时审查每个拉取请求。**  当您在[Laravel Cloud](deployment.md#deploying-to-laravel-cloud)上托管应用程序时，预览环境会自动构建和部署每个拉取请求。您可以在合并之前在真实浏览器中通过实时预览 URL 测试代理的工作，甚至无需在本地签出分支。

为了充分利用并行云代理，请使用[`refresh_database`](testing.md#refreshing-the-database)和子系统模拟来保持测试快速且独立，随着架构的增长保持`AGENTS.md`最新，并将功能分解为代理可以端到端验证的清晰、独立的任务。
