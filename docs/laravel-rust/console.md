# 控制台

- [简介](#introduction)
- [写入命令](#writing-commands)
    - [参数和选项](#arguments-and-options)
    - [退出状态](#exit-status)
    - [命令结构](#command-structs)
- [注册命令](#registering-commands)
- [写入输出](#writing-output)
    - [样式文本](#styled-text)
    - [安静且详细的输出](#quiet-and-verbose-output)
- [提示输入](#prompting-for-input)
    - [验证答案](#validating-answers)
    - [菜单](#menus)
    - [自动完成和多行答案](#autocomplete-and-multiline-answers)
    - [无人值守运行](#running-unattended)
- [显示进度](#showing-progress)
    - [处理集合](#processing-collections)
    - [使用旋转器运行工作](#running-work-with-a-spinner)
- [处理信号](#handling-signals)
    - [长时间运行的命令](#long-running-commands)
- [后台工作](#background-work)
- [测试命令](#testing-commands)

<a name="introduction"></a>
## 简介

并非应用程序中的每个任务都以 HTTP 请求开始。您可能需要每晚导入 CSV 文件、删除过时的草稿或修复生产中的数据。控制台命令直接从应用程序的二进制文件处理这些任务，并可以完全访问您的配置、服务和模型。

不使用命令运行应用程序二进制文件会启动 HTTP 服务器。传递命令名称会执行该命令。当您开发时，通过[Laravel CLI](installation.md#installing-the-laravel-cli)运行命令，它会编译您的应用程序，然后运行您命名的命令。它仅在构建失败时显示编译器的输出：

```shell
laravel serve                # serve the application
laravel route:list           # run a command
laravel list                 # list every command
laravel help route:list      # show a command's help
```

在生产中，您运行使用相同参数构建的二进制文件，例如`./app migrate --force`。

每个命令都会启动您的应用程序并在[应用上下文](context.md)内执行，因此`config`、`resolve`、URL 帮助程序和您的[日志通道](logging.md)就像在 HTTP 处理函数中一样工作。由于没有传入 HTTP 请求，因此会话和请求帮助程序不可用。

<a name="writing-commands"></a>
## 写入命令

除了内置命令之外，您还可以编写自己的命令。新的应用程序将每个命令放在`src/console/`下自己的文件中。通过用`#[command]`及其名称注释异步函数来定义命令。它的参数定义了命令的输入，通过[拍手](https://docs.rs/clap/latest/clap/_derive/)解析为键入的值。例如，此命令发布草稿帖子：

```rust
use laravel::console::{Console, command};
use laravel::model::update;

use crate::models::Post;

/// Publish a draft post.
#[command("posts:publish")]
pub async fn publish_post(
    /// The ID of the post to publish.
    id: i64,
    /// Publish the post again if it's already published.
    #[arg(long)]
    force: bool,
    console: &mut Console,
) -> laravel::Result<()> {
    let mut post = Post::find_or_fail(id).await?;

    if post.published_at.is_some() && !force {
        console.info(format!("Post `{id}` is already published."));

        return Ok(());
    }

    update!(post { published_at: laravel::now() }).await?;

    console.success(format!("Post `{id}` published."));

    Ok(())
}
```

函数的文档注释成为`list`和`--help`中显示的描述，每个参数的文档注释记录该参数。 Laravel[发现命令功能](#registering-commands)自动执行，因此您可以立即运行命令：

```shell
laravel posts:publish 42 --force
laravel posts:publish --help
```

除了 CLI 参数之外，命令还可以接受`&mut Console`用于输出和提示、[服务](container.md)到`Inject<T>`、[配置部分](configuration.md#your-own-config-sections)到`Section<T>`和`&Application`，顺序任意。这些注入的参数被排除在命令行解析之外。例如，包含的`inspire`命令需要`Inject<Inspiring>`来检索其引号。

<a name="arguments-and-options"></a>
### 参数和选项

像上面的`id`这样的普通参数定义了一个位置参数。 `#[arg(..)]`支持任何 clap 的[参数属性](https://docs.rs/clap/latest/clap/_derive/#arg-attributes)，包括`long`为命名选项，`short`为单字母标志，`default_value_t`为默认值。此版本的`posts:publish`接受多个ID和`--min-votes`选项：

```rust
use laravel::console::{Console, command};

/// Publish draft posts.
#[command("posts:publish")]
pub async fn publish_posts(
    /// The IDs of the posts to publish.
    #[arg(required = true)]
    ids: Vec<i64>,
    /// Publish posts that are already published again.
    #[arg(short, long)]
    force: bool,
    /// Publish only the posts with at least this many votes.
    #[arg(long, value_name = "VOTES", default_value_t = 0)]
    min_votes: i64,
    console: &mut Console,
) -> laravel::Result<()> {
    // ...

    Ok(())
}
```

Clap 将蛇形命名参数名称转换为短横线命名标志：

```shell
laravel posts:publish 3 7 12 -f --min-votes=10
```

每个参数的Rust类型决定了clap如何解析它：

| 类型 | 命令行行为 |
| --- | --- |
| `i64`、`String`、`PathBuf`等解析类型 | 所需值。 |
| `Option<T>` | 可选值。 |
| `bool`与`#[arg(long)]` | 布尔开关，如`--force`。 |
| `Vec<T>` | 重复值，如`--tag rust --tag laravel`。 |
| 用`#[arg(value_enum)]`导出`clap::ValueEnum`的枚举 | 枚举的变体之一，列于`--help`中。 |
| 用`#[command(flatten)]`派生`clap::Args`的结构体 | 跨命令重用的共享选项组。 |

命令级属性（例如别名）位于命令名称之后。支持任何 clap 的[命令属性](https://docs.rs/clap/latest/clap/_derive/#command-attributes)：

```rust
#[command("posts:publish", visible_alias = "publish")]
```

要派生 clap trait，请从`laravel::console`导入`clap`，而不是向`Cargo.toml`添加单独的`clap`依赖项。

<a name="exit-status"></a>
### 退出状态

返回`()`或`Ok(())`的命令以状态`0`退出。要返回特定的退出代码，请返回`u8`或`laravel::Result<u8>`。例如，如果帖子已发布，则此命令将以状态`1`退出：

```rust
use laravel::console::{Console, command};
use laravel::model::update;

use crate::models::Post;

/// Publish a draft post.
#[command("posts:publish")]
pub async fn publish_post(id: i64, console: &mut Console) -> laravel::Result<u8> {
    let mut post = Post::find_or_fail(id).await?;

    if post.published_at.is_some() {
        console.error(format!("Post `{id}` is already published."));

        return Ok(1);
    }

    update!(post { published_at: laravel::now() }).await?;

    Ok(0)
}
```

如果命令返回`Err`或发生panic，Laravel 会将错误打印到 stderr，通过[错误处理函数](errors.md#reporting-errors)报告它，并以状态`1`退出。在上面的示例中，当帖子不存在时，`find_or_fail`会返回错误，因此使用`?`传播它可以干净地处理丢失的记录。

<a name="command-structs"></a>
### 命令结构

如果您更喜欢在结构体中组织命令的输入，请在结构体上派生`clap::Parser`并将`#[laravel::console::command]`放置在包含其`handle`方法的`impl`块上。该结构体的字段定义了 CLI 参数，并且`handle`接受与命令函数相同的注入参数：

```rust
use laravel::console::{Console, clap};
use laravel::model::update;

use crate::models::Post;

/// Publish a draft post.
#[derive(clap::Parser)]
#[command(name = "posts:publish")]
pub struct PublishPost {
    /// The ID of the post to publish.
    id: i64,
}

#[laravel::console::command]
impl PublishPost {
    async fn handle(self, console: &mut Console) -> laravel::Result<()> {
        let mut post = Post::find_or_fail(self.id).await?;

        update!(post { published_at: laravel::now() }).await?;

        console.success(format!("Post `{}` published.", self.id));

        Ok(())
    }
}
```

与命令函数不同，命令结构体必须为[明确注册](#registering-commands)。

<a name="registering-commands"></a>
## 注册命令

Laravel 会自动发现并注册应用程序的`app`包中的每个`#[command]`函数，无论它位于哪个模块，只要该模块是用`mod`声明的。

使用`commands.add`将[命令结构](#command-structs)注册到`src/app.rs`中：

```rust
Application::configure()
    .with_commands(|commands, _config| {
        commands.add::<PublishPost>();
    })
```

注册具有相同名称的命令会替换以前的定义，从而允许您的应用程序覆盖包或框架命令。包通过它们的[服务提供商](packages.md#commands)注册它们的命令。

要定期运行控制台命令，请在[任务调度程序](scheduling.md)中配置它们。

<a name="writing-output"></a>
## 写入输出

命令将状态消息和主要输出写入单独的流，以便管道输出保持干净。状态消息通过彩色标记发送到 stderr：

```rust
console.info("Importing users...");
console.warn("Skipping a duplicate.");
console.error("Could not read users.csv.");
console.step("Installing dependencies...");
console.success("Imported.");
```

主要输出进入标准输出。使用`line`打印纯行，使用`new_line`打印空行：

```rust
console.line("Import complete.");
console.new_line();
console.line("Next steps...");
```

`table`还写入标准输出并换行单元格以适合终端宽度。传递标头数组和匹配长度的行：

```rust
let users = User::all().await?;

console.table(
    ["Name", "Email"],
    users.iter().map(|user| [&user.name, &user.email]),
);
```

要在 stderr 上显示标题消息块，例如安装后说明，请使用`note`：

```rust
console.note("Next steps", "Review your configuration, then run the import.");
```

<a name="styled-text"></a>
### 样式文本

要设置线条部分的样式，请使用`markup`。标签接受以分号分隔的`fg`、`bg`和`options`，`</>`关闭标签：

```rust
use laravel::console::escape_markup;

console.markup(
    "<fg=black;bg=cyan> Notice </> <fg=emerald-400;options=bold>Ready</>",
);

let name = console.ask("What is your name?").await?;

console.markup(format!(
    "<fg=sky-400>Hello, {}.</>",
    escape_markup(&name),
));
```

颜色接受 ANSI 名称，例如`red`、[Tailwind CSS 颜色](https://tailwindcss.com/docs/colors)（例如`emerald-400`）或十六进制代码（例如`#ff8800`）。始终用`escape_markup`包裹不受信任或用户提供的文本，这样`<`字符就不会被解析为标签。

<a name="quiet-and-verbose-output"></a>
### 安静且详细的输出

每个命令都支持全局标志`--quiet`（`-q`）和`--verbose`（`-v`）。`-v`最多可重复三次，次数越多，输出越详细：

```shell
laravel users:import -v
laravel users:import -vvv
laravel users:import --quiet
```

使用`verbose`、`very_verbose`和`debug`编写详细门控消息。仅当用户通过该详细级别或更高级别时才打印每行：

```rust
console.info("Importing users...");
console.verbose("Reading users.csv");
console.very_verbose("Checking each user record");
console.debug("Using the CSV importer");
```

| 旗帜 | 显示输出 |
| --- | --- |
| `-q`, `--quiet` | `console.error`仅限命令失败。 |
| 无 | 标准消息、输出和进度显示。 |
| `-v` | 添加`verbose`行。 |
| `-vv` | 添加`very_verbose`行。 |
| `-vvv` | 添加`debug`行。 |

当计算诊断输出的成本很高时，请在执行工作之前检查详细级别：

```rust
if console.is_verbose() {
    let count = User::query().count().await?;

    console.verbose(format!("{count} users before the import"));
}
```

使用`is_very_verbose`、`is_debug`、`is_quiet`查看其他级别。

<a name="prompting-for-input"></a>
## 提示输入

当命令需要运行它的人进行交互式输入时，例如新用户的姓名和电子邮件，请使用`ask`表示文本，使用`password`表示隐藏输入，使用`confirm`表示是或否问题：

```rust
use laravel::console::{Console, command};
use laravel::model::create;

use crate::models::User;

/// Create a user.
#[command("user:create")]
pub async fn create_user(console: &mut Console) -> laravel::Result<()> {
    let name = console.ask("What is the user's name?").required(true).await?;
    let email = console.ask("What is their email address?").required(true).await?;
    let password = console.password("Choose a password").required(true).await?;

    if !console.confirm("Create the user?").default(true).await? {
        return Ok(());
    }

    create!(User {
        name: &name,
        email: &email,
        password: &password,
    })
    .await?;

    console.success("User created.");

    Ok(())
}
```

`ask`和`password`返回`String`，`confirm`返回`bool`。你可以提供一个`default`，用户可以按回车接受：

```rust
let queue = console.ask("Which queue?").default("default").await?;
```

如果用户在提示期间按下 Ctrl+C，Laravel 将返回`PromptError::Cancelled`。用`?`传播它会退出状态为`130`的命令，而不报告错误。

<a name="validating-answers"></a>
### 验证答案

通过`.required(true)`拒绝空答案。对于自定义验证规则，附加一个`validate`闭包，当输入无效时返回错误消息：

```rust
let email = console
    .ask("What is their email address?")
    .placeholder("you@example.com")
    .required(true)
    .validate(|email: &String| {
        if email.contains('@') {
            Ok(())
        } else {
            Err("Enter an email address.")
        }
    })
    .await?;

let password = console
    .password("Choose a password")
    .required(true)
    .validate(|password: &String| {
        if password.len() >= 8 {
            Ok(())
        } else {
            Err("Use at least eight characters.")
        }
    })
    .await?;
```

在交互式终端中，验证错误会重新提示用户，直到他们提供有效的答案。因为`validate`是同步的，所以在显示提示之前加载它需要的任何数据（例如现有的电子邮件）。 `placeholder`在空输入中呈现暗淡的提示文本，而不设置默认值。

<a name="menus"></a>
### 菜单

使用`choice`显示使用箭头键导航的单选菜单，使用`multiselect`允许使用空格键切换多个选项。当给定字符串选项时，`choice`返回`String`，`multiselect`返回`Vec<String>`：

```rust
let queue = console
    .choice("Which queue?", ["default", "high"])
    .default("default")
    .await?;

let roles = console
    .multiselect("Which roles?", ["admin", "editor", "viewer"])
    .default(["editor"])
    .await?;
```

默认值匹配选项的值而不是其索引。在任一菜单上链接`.searchable()`，让用户通过键入来过滤选项，并在`multiselect`上链接`.required(true)`，要求至少选择一个。

当您希望选项的显示标签与其返回值不同时，请传递`Choice`项。每个`Choice`还可以包含提示并保留值的Rust类型，例如枚举：

```rust
use laravel::console::Choice;

#[derive(Clone, Debug, PartialEq, Eq)]
enum Environment {
    Production,
    Staging,
}

let environment = console
    .choice(
        "Which environment?",
        [
            Choice::new(Environment::Production, "Production")
                .hint("Live customer traffic"),
            Choice::new(Environment::Staging, "Staging")
                .hint("Testing environment"),
        ],
    )
    .default(Environment::Staging)
    .await?;
```

默认值、验证回调和脚本化测试答案都对基础选择值而不是其显示标签进行操作。

<a name="autocomplete-and-multiline-answers"></a>
### 自动完成和多行答案

`ask`可以在用户输入时建议补全，使用静态列表或接收当前输入的闭包：

```rust
let language = console
    .ask("Which language?")
    .autocomplete(["Rust", "Go", "TypeScript"])
    .await?;

let emails = User::query().pluck(User::email).await?;

let email = console
    .ask("Which user?")
    .autocomplete(move |input: &str| {
        emails
            .iter()
            .filter(|email| email.starts_with(input))
            .cloned()
            .collect()
    })
    .await?;
```

自动完成建议不会限制用户可以输入的内容，因此如果输入必须与已知选项匹配，请添加`.validate(..)`。保持自动完成闭包快速，因为它们会在每次击键时运行。

如需更长的响应，请链接`.multiline()`。按 Enter 键插入换行符；按 **Escape** 预览文本，然后 **Enter** 提交文本：

```rust
let description = console.ask("Describe your project").multiline().await?;
```

<a name="running-unattended"></a>
### 无人值守运行

当部署脚本或 cron 任务运行您的命令时，没有人在场回答交互式提示。通过`--no-interaction`（`-n`）可以自动回答每个提示并以其默认值。当 stdin 未连接到终端时，Laravel 也会自动进入非交互模式。在非交互模式下，每个提示（包括确认）都必须定义`.default(..)`，否则命令会失败并显示`PromptError::NonInteractive`。

因为`--quiet`本身不会禁用提示，所以传递两个标志以实现完全无人值守的运行：

```shell
laravel user:create --quiet --no-interaction
```

<a name="showing-progress"></a>
## 显示进度

当命令处理数千条记录时，会显示进度条以显示工作进度。当您知道项目总数时使用进度条，或者当总数未知时使用旋转器。例如，此命令在推进进度条的同时删除未发布的草稿：

```rust
use laravel::console::{Console, command};

use crate::models::Post;

/// Delete every unpublished draft.
#[command("posts:prune")]
pub async fn prune_drafts(console: &mut Console) -> laravel::Result<()> {
    let drafts = Post::query()
        .filter(Post::published_at.is_null())
        .get()
        .await?;

    let mut progress = console.progress(drafts.len() as u64, "Deleting drafts...")?;

    for draft in drafts {
        draft.delete().await?;
        progress.advance(1);
    }

    progress.finish("Drafts deleted.")?;

    Ok(())
}
```

旋转器遵循相同的生命周期，但没有总计数：

```rust
let spinner = console.spinner("Loading users...")?;

let users = User::all().await?;

spinner.finish("Users loaded.")?;
```

调用`message`更新显示器的标签，调用`hint`渲染其下方的暗淡文本。用`finish`、`cancel`或`fail`结束任何进度条或旋转器。这些方法仅更新视觉显示；从命令返回退出代码或错误以控制其退出状态。

由于进度显示在完成之前保留了可变的借用`Console`，因此请在开始交互提示之前完成所有交互提示。

<a name="processing-collections"></a>
### 处理集合

`progress_each`迭代集合，为每个项目运行异步闭包，并自动推进进度条，按顺序返回收集的输出。这是`posts:prune`和`progress_each`的写法：

```rust
let drafts = Post::query()
    .filter(Post::published_at.is_null())
    .get()
    .await?;

console
    .progress_each("Deleting drafts", drafts, async |draft, mut progress| {
        progress.message(format!("Deleting {}", draft.title));

        draft.delete().await
    })
    .await?;
```

该集合必须具有已知的长度（例如`Vec`、数组或范围）。如果任何迭代返回错误，`progress_each`立即停止并返回该错误。

<a name="running-work-with-a-spinner"></a>
### 使用旋转器运行工作

使用`spin`在异步闭包执行时显示旋转器并返回其输出：

```rust
let users = console
    .spin("Loading users...", async || User::all().await)
    .await?;
```

如果闭包返回错误，旋转器将自身标记为失败，并且`spin`传播错误。

要在共享标题下一起渲染多个进度条和微调器，请使用`progress_group`。

<a name="handling-signals"></a>
## 处理信号

当有人按下 Ctrl+C 或进程管理器发送`SIGTERM`时，操作系统会向您的命令发送信号。默认情况下，该命令立即终止。要在退出前完成当前工作单元，请调用`console.trap_shutdown`并在安全检查点检查`is_requested`。例如，此命令删除页面中的草稿并在完成当前页面后停止：

```rust
use laravel::console::{Console, command};
use laravel::stream::TryStreamExt;

use crate::models::Post;

/// Delete every unpublished draft.
#[command("posts:prune")]
pub async fn prune_drafts(console: &mut Console) -> laravel::Result<u8> {
    let shutdown = console.trap_shutdown()?;

    let mut pages = Post::query()
        .filter(Post::published_at.is_null())
        .chunk_by_id(100);

    while let Some(drafts) = pages.try_next().await? {
        for draft in drafts {
            draft.delete().await?;
        }

        if shutdown.is_requested() {
            console.info("Stopped. Run the command again to delete the rest.");

            return Ok(130);
        }
    }

    Ok(0)
}
```

`trap_shutdown`在所有平台上捕获 Ctrl+C（`Signal::Interrupt`），在 Unix 上捕获`SIGTERM`（`Signal::Terminate`）。捕获信号不会退出命令或更改其退出状态。中断时返回`Ok(130)`遵循 Ctrl+C 的标准 shell 约定，因此调用脚本知道工作尚未完成。

`trap_shutdown`返回的`Shutdown`句柄是`Clone`并提供`wait`，因此您可以使用`task::select!`与关闭竞争异步操作：

```rust
use laravel::task;

task::select! {
    result = sync_feeds() => result?,
    _ = shutdown.wait() => {
        console.info("Shutting down...");
    }
}
```

要处理其他信号，例如Unix上的`Signal::Hangup`重新加载配置，请使用`console.trap`注册回调。信号回调在命令的任务等待时执行，因此请保持简短并在主循环中处理清理：

```rust
use std::sync::Arc;
use std::sync::atomic::{AtomicBool, Ordering};

use laravel::console::Signal;

let reload = Arc::new(AtomicBool::new(false));
let flag = Arc::clone(&reload);

console.trap(Signal::Hangup, move |_| {
    flag.store(true, Ordering::Relaxed);
})?;
```

`Signal::Interrupt`处理所有平台上的Ctrl+C。在 Unix 上，您还可以捕获`Terminate`、`Hangup`、`Quit`、`User1`和`User2`。

<a name="long-running-commands"></a>
### 长时间运行的命令

`serve`、`queue:work`等命令或自定义提要轮询器无限期运行直至停止。默认情况下，Laravel 在其整个生命周期内将每个命令包装在`command`[跨度](logging.md#command-context)中。对于永不退出的命令，该跨度将永远保持打开状态，并将所有工作分组到一个未完成的[痕迹](tracing.md)中。将`long_running`添加到属性中，以便命令在没有封闭范围的情况下运行：

```rust
use laravel::console::command;
use laravel::prelude::*;
use laravel::task;

use crate::feeds;

/// Fetch new posts from every feed until stopped.
#[command("feeds:watch", long_running)]
pub async fn watch_feeds() -> laravel::Result<()> {
    loop {
        feeds::refresh().await?;

        task::sleep(5.minutes()).await;
    }
}
```

对于[命令结构](#command-structs)，在`impl`块上写`#[laravel::console::command(long_running)]`。

如果长时间运行的命令在内存中保存需要定期维护的状态，例如刷新到数据库的计数器，您可以通过添加`with_ticks`（例如`#[command("feeds:watch", long_running, with_ticks)]`）来为该命令启用应用程序的[周期性任务](tasks.md#ticks)。在这些刻度中，进程主机是`Host::Command("feeds:watch")`，任何标有`run_on_shutdown`的刻度都会在命令退出时运行最后一次。

<a name="background-work"></a>
## 后台工作

控制台命令和[预定回调](scheduling.md)可以以`task::background`或`event::dispatch_background`开始[背景工作](tasks.md#managed-background-work)，就像HTTP处理函数一样。当命令返回时，Laravel 会等待正在进行的后台工作完成，然后再退出。例如，此命令在后台宣布向 webhook 发布帖子：

```rust
use laravel::console::{Console, command};
use laravel::http::client;
use laravel::task;
use serde_json::json;

use crate::models::Post;

/// Announce a published post to the newsletter service.
#[command("posts:announce")]
pub async fn announce_post(id: i64, console: &mut Console) -> laravel::Result<()> {
    let post = Post::find_or_fail(id).await?;
    let title = post.title.clone();

    task::background(async move {
        client::post("https://example.com/webhooks/announcements")
            .json(json!({ "post_id": post.id, "title": post.title }))
            .ensure_successful()
            .await?;

        Ok(())
    })?;

    console.success(format!("Announcing `{title}`."));

    Ok(())
}
```

Laravel 等待`SERVER_SHUTDOWN_TIMEOUT`（默认 20 秒），Ctrl+C 或`SIGTERM`缩短等待时间。后台任务失败将发送到您的[错误处理函数](errors.md#reporting-errors)，而不更改命令的退出状态。

<a name="testing-commands"></a>
## 测试命令

要测试命令，请将命令字符串（`laravel`之后的部分）传递给`app.command`：

```rust
use laravel::model::create;
use laravel::testing::prelude::*;

use app::models::{Post, User};

#[laravel::test]
async fn it_publishes_a_post(app: Application) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    let post = create!(Post {
        title: "My first post",
        user: &user,
    })
    .await?;

    app.command(&format!("posts:publish {}", post.id))
        .await
        .assert_successful()
        .assert_error_output_contains("published.");

    Ok(())
}
```

该命令在测试进程中执行，返回的断言助手分别捕获 stdout 和 stderr。 `line`和`table`输出转到标准输出（`assert_output_contains`），而状态消息、注释和进度转到标准错误（`assert_error_output_contains`）。用`assert_output_missing`、`assert_error_output_missing`、`assert_no_output`检查是否有输出，用`assert_exit_code`或`assert_failed`检查退出代码。

`app.command`使用类似 shell 的引用来分割字符串，而不调用 shell。要直接传递精确的参数字符串，请使用`app.command_args(["posts:publish", "42", "--force"])`。

要测试交互式提示，请在等待之前按照命令询问的顺序编写答案：

```rust
#[laravel::test]
async fn it_creates_a_user(app: Application) {
    app.command("user:create")
        .expects_question("What is the user's name?", "Taylor")
        .expects_question("What is their email address?", "taylor@laravel.com")
        .expects_password("Choose a password", "secret-password")
        .expects_confirmation("Create the user?", true)
        .await
        .assert_successful();
}
```

使用`expects_choice`和`expects_multiselect`作为菜单，传递底层选择值，例如`Environment::Staging`。一旦您编写了任何答案，您必须编写该命令询问的每个提示；由于未使用的期望、意外的提示或验证拒绝的答案，测试失败。如果没有脚本化的答案，每个提示都会使用其默认值。

要测试信号陷阱，请发送带有`sends_signal`的模拟信号：

```rust
use laravel::console::Signal;

app.command("posts:prune")
    .sends_signal(Signal::Interrupt)
    .await
    .assert_successful();
```

测试不等待命令的[背景工作](#background-work)。

> [!WARNING]
> 命令在测试中执行其真正的副作用。例如，运行`key:generate`而不运行`--show`会修改工作目录中的`.env`。 `serve`无法在测试内运行；用[HTTP 测试](testing.md#making-requests)来测试你的路由。
