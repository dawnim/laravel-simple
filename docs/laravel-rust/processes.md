# 进程

- [简介](#introduction)
- [正在运行的进程](#running-processes)
    - [失败的进程](#failed-processes)
    - [Shell 命令](#shell-commands)
- [进程选项](#process-options)
    - [工作目录](#working-directory)
    - [超时](#timeouts)
    - [环境变量](#environment-variables)
    - [输入](#input)
- [进程运行时读取输出](#process-output)
- [启动进程](#starting-processes)
    - [当输出到达时读取输出](#reading-output-as-it-arrives)
    - [等待输出](#waiting-for-output)
    - [信号和停车](#signals-and-stopping)
- [并发进程](#concurrent-processes)
- [测试](#testing)
    - [模拟结果](#faking-results)
    - [模拟失败](#faking-failures)
    - [防止杂散进程](#preventing-stray-processes)
    - [可用的断言](#available-assertions)

<a name="introduction"></a>
## 简介

Laravel 的`laravel::process`模块提供了一个富有表现力的 API，用于从您的应用程序调用外部进程（例如`ffmpeg`或`git`）。它捕获 stdout、stderr 和退出代码，强制超时，在调用请求被取消时终止子进程，并允许您在测试中模拟外部命令，以便您的套件永远不会依赖于已安装的二进制文件。

<a name="running-processes"></a>
## 正在运行的进程

使用`process::run`执行命令并等待命令完成。将参数作为数组传递，以便将每个项目直接传递给程序，而无需调用 shell：

```rust
use laravel::process;

pub async fn show() -> laravel::Result<String> {
    let result = process::run(["git", "log", "-1", "--format=%h %s"]).await?;

    Ok(result.output().into_owned())
}
```

用以下方法检查返回的`ProcessResult`：

```rust
result.command();       // "git log -1 '--format=%h %s'"
result.successful();    // exited with code 0
result.failed();        // exited with another code, or was killed
result.exit_code();     // Some(0), or None when killed
result.output();        // standard output, as text
result.error_output();  // standard error, as text
result.see_in_output("Merge");
result.see_in_error_output("warning");
```

对于输出图像等二进制数据的程序，用`output_bytes()`和`error_output_bytes()`读取原始字节。

<a name="failed-processes"></a>
### 失败的进程

非零退出代码返回`Ok(result)`而不是错误。有些命令在正常操作期间使用非零退出代码，例如当没有行匹配时`grep`返回`1`。当非零退出代码应被视为失败时，链`ensure_successful()`将其转换为`ProcessFailed`错误：

```rust
use laravel::process;

let result = process::run(["git", "pull"]).await?.ensure_successful()?;
```

`ProcessFailed`在其消息中包含命令、退出代码和尾随输出，以便在日志中清楚地显示故障。从处理函数返回它会产生`500`响应；直接用`error.is::<ProcessFailed>()`检查。

当二进制文件无法启动时（例如未安装程序时，`io::Error`和`ErrorKind::NotFound`）或进程[超时](#timeouts)（`ProcessTimedOut`）时，`run`本身会返回错误。可以检查返回的`laravel::Error`和`downcast_ref`来处理具体的故障：

```rust
use std::io;

use laravel::process::{self, ProcessTimedOut};

match process::run(["ffmpeg", "-i", "clip.mp4", "thumb.jpg"]).await {
    Ok(result) => {
        result.ensure_successful()?;
    }
    Err(error) => {
        if let Some(timed_out) = error.downcast_ref::<ProcessTimedOut>() {
            tracing::warn!(
                output = %timed_out.result().output(),
                "thumbnail generation timed out"
            );

            return Ok(());
        }

        if let Some(io) = error.downcast_ref::<io::Error>()
            && io.kind() == io::ErrorKind::NotFound
        {
            tracing::error!("ffmpeg is not installed");

            return Ok(());
        }

        return Err(error);
    }
}
```

<a name="shell-commands"></a>
### Shell 命令

当您需要管道、重定向或 glob 等 shell 功能时，请使用`Process::shell`（Unix 上为`sh -c`，Windows 上为`cmd /C`）：

```rust
use laravel::process::Process;

let result = Process::shell("cat storage/logs/*.log | grep -c ERROR")
    .run()
    .await?;
```

> [!WARNING]
> 切勿将不受信任的输入插入到 shell 命令中。 `Process::shell(format!("convert {name} thumbnail.png"))`允许命令注入。将用户输入作为单独的参数传递给`Process::new`，它永远不会被 shell 解释。

<a name="process-options"></a>
## 进程选项

在调用`run`之前构建`Process`构建器来自定义工作目录、超时、环境变量或标准输入：

```rust
use laravel::prelude::*;
use laravel::process::Process;

let result = Process::new(["bash", "import.sh"])
    .path("scripts")
    .timeout(2.minutes())
    .env("IMPORT_PATH", "storage/imports")
    .run()
    .await?;
```

<a name="working-directory"></a>
### 工作目录

默认情况下，进程在您的应用程序的[基本路径](configuration.md#the-base-path)中运行。调用`path`在不同的工作目录中运行该进程。例如，传递`"frontend"`将在应用程序基本路径的`frontend`目录中运行该进程。您还可以传递绝对路径来在应用程序外部的目录中运行该进程：

```rust
use laravel::process::Process;

let result = Process::new(["npm", "run", "build"])
    .path("frontend")
    .run()
    .await?;

let result = Process::new(["git", "status"])
    .path("/tmp/builds")
    .run()
    .await?;
```

<a name="timeouts"></a>
### 超时

默认情况下，Laravel 在 60 秒后终止进程并返回`ProcessTimedOut`。用`timeout`调整此限制，用`forever()`禁用它，或设置`idle_timeout`以停止在给定时间内不产生输出的进程：

```rust
use laravel::prelude::*;
use laravel::process::Process;

Process::new(["bash", "import.sh"])
    .timeout(10.minutes())
    .idle_timeout(30.seconds())
    .run()
    .await?;
```

在`ProcessTimedOut`上，`error.result()`显示终止前捕获的输出，`error.is_idle()`告诉您是否触发了空闲超时。

<a name="environment-variables"></a>
### 环境变量

进程继承您的应用程序的环境，包括从`.env`加载的变量。使用`env`或`envs`设置变量，使用`remove_env`从子进程中删除继承的变量。任何传递给`env`或`envs`的变量都会覆盖现有的或继承的同名变量：

```rust
use laravel::process::Process;

Process::new(["bash", "import.sh"])
    .env("IMPORT_PATH", "storage/imports")
    .envs([("BATCH_SIZE", "500"), ("DRY_RUN", "1")])
    .remove_env("AWS_SECRET_ACCESS_KEY")
    .run()
    .await?;
```

调用不受信任的程序时，通过调用`without_inheriting_env()`并仅传递程序需要的变量（通常包括`PATH`）来防止`APP_KEY`等秘密泄露：

```rust
Process::new(["node", "render.js"])
    .without_inheriting_env()
    .env("NODE_ENV", "production")
    .env("PATH", "/usr/local/bin:/usr/bin:/bin")
    .run()
    .await?;
```

<a name="input"></a>
### 输入

将标准输入传递给带有`input`的进程，该进程写入字节并关闭标准输入。如果没有`input`，stdin 会立即关闭，因此程序永远不会挂起等待输入：

```rust
use laravel::process::Process;

let result = Process::new(["wc", "-l"])
    .input("Taylor\nAbigail\n")
    .run()
    .await?;
```

<a name="process-output"></a>
## 进程运行时读取输出

对于长时间运行的构建或导入（例如在[控制台命令](console.md)内），将回调传递给`on_output`以在 stdout 和 stderr 块到达时接收它们：

```rust
use laravel::process::{OutputKind, Process};

Process::new(["npm", "run", "build"])
    .on_output(|output| match output.kind() {
        OutputKind::Stdout => print!("{}", output.text()),
        OutputKind::Stderr => eprint!("{}", output.text()),
    })
    .run()
    .await?;
```

每个块包含操作系统一次传递的任何字节，并且可能跨越部分或多行；如果您需要逐行处理，请自行缓冲和拆分换行符。

如果一个进程写入了您不希望在内存中缓冲的大量输出，则链`.quietly()`。 `on_output`仍然接收每个块，而最后的`ProcessResult`省略缓冲输出：

```rust
use laravel::process::Process;

Process::new(["pg_dump", "production"])
    .quietly()
    .on_output(|output| print!("{}", output.text()))
    .run()
    .await?
    .ensure_successful()?;
```

<a name="starting-processes"></a>
## 启动进程

要在执行其他工作时异步启动进程，请调用`start()`来获取`RunningProcess`句柄，然后在需要`ProcessResult`时等待`wait()`：

```rust
use laravel::process::Process;

let import = Process::new(["bash", "import.sh"]).forever().start()?;

// Perform other work while the import runs...

let result = import.wait().await?.ensure_successful()?;
```

调用`id()`检查操作系统进程ID，调用`running()`检查进程是否仍然处于活动状态。

<a name="reading-output-as-it-arrives"></a>
### 当输出到达时读取输出

在`RunningProcess`上调用`chunks()`将其输出作为异步流使用，这样您就可以在每个块到达时对其进行`await`操作：

```rust
use laravel::process::Process;
use laravel::stream::StreamExt;

let mut import = Process::new(["bash", "import.sh"]).forever().start()?;
let mut chunks = import.chunks();

while let Some(output) = chunks.next().await {
    // Handle output.text() or output.bytes()...
}

let result = import.wait().await?;
```

`chunks()`每个进程只能调用一次。要在流式传输时对取消或其他事件做出反应，请轮询[`task::select!`](tasks.md#concurrent-operations)内的流。

<a name="waiting-for-output"></a>
### 等待输出

对于启动后继续运行的后台守护进程或服务器，使用`wait_until`读取输出块，直到谓词匹配。匹配时返回`true`，如果进程先退出则返回`false`：

```rust
use laravel::process::Process;

let mut server = Process::new(["node", "bootstrap/ssr/app.js"])
    .forever()
    .start()?;

if !server
    .wait_until(|output| output.text().contains("Listening"))
    .await
{
    server.wait().await?.ensure_successful()?;
}
```

保持匹配模式简短，因为较长的字符串可能会分成两个输出块。

<a name="signals-and-stopping"></a>
### 信号和停车

使用`stop(grace_period)`优雅地停止正在运行的进程。在 Unix 上，如果宽限期过后进程还没有退出，Laravel 会发送`Signal::Terminate`并强制杀死进程；在 Windows 上，它会立即终止该进程。与`wait`一样，`stop`返回`ProcessResult`：

```rust
use laravel::prelude::*;
use laravel::process::Process;

let server = Process::new(["node", "bootstrap/ssr/app.js"])
    .forever()
    .start()?;

// ...

let result = server.stop(10.seconds()).await?;
```

在 Unix 上，发送任意[`Signal`](console.md#handling-signals)和`signal`：

```rust
use laravel::console::Signal;

server.signal(Signal::User2)?;
```

删除`RunningProcess`或取消正在进行的`run`、`wait`或`stop`未来（例如，当 HTTP 客户端断开连接时）会自动终止子进程以及在 Unix 上生成的进程组。

<a name="concurrent-processes"></a>
## 并发进程

与[`task::try_join!`](tasks.md#concurrent-operations)同时运行多个进程。如果任何进程无法启动或超时，`try_join!`返回该错误并终止其他进程：

```rust
use laravel::process;
use laravel::task;

let (users, posts) = task::try_join!(
    process::run(["bash", "import-users.sh"]),
    process::run(["bash", "import-posts.sh"]),
)?;

println!("{}", users.output());
```

<a name="testing"></a>
## 测试

在测试中调用`process::fake()`来记录外部命令而不执行它们。默认情况下，每个模拟的进程都会成功并输出空：

```rust
use laravel::process;
use laravel::testing::prelude::*;

#[laravel::test]
async fn importing_runs_the_script(app: Application) {
    let processes = process::fake();

    app.post("/imports").await.assert_ok();

    processes.assert_ran("bash import.sh");
}
```

在执行您的应用程序时，保持返回的假句柄处于活动状态；删除它会恢复真正的进程执行。

<a name="faking-results"></a>
### 模拟结果

使用`.with(pattern, result)`模拟与注册顺序中的通配符模式匹配的命令（`*`匹配任何文本）。传递一个字符串、一个`process::result()`、一个`process::sequence`或一个接收`&Invocation`的闭包：

```rust
use laravel::process::{self, Invocation};

let processes = process::fake()
    .with("git rev-parse *", "a1b2c3\n")
    .with(
        "bash import.sh",
        process::result()
            .output("Importing...\n")
            .error_output("No such file\n")
            .exit_code(1),
    )
    .with("ls *", process::sequence(["first\n", "second\n"]))
    .with("wc -l", |process: &Invocation| {
        let lines = process
            .input()
            .unwrap_or_default()
            .iter()
            .filter(|byte| **byte == b'\n')
            .count();

        process::result().output(format!("{lines}\n"))
    });
```

一旦`process::sequence`用完结果，任何附加的匹配命令都会返回错误。当你的代码流输出为`on_output`或`chunks`时，Laravel 一次一行地发送模拟的输出。

<a name="faking-failures"></a>
### 模拟失败

用`timed_out()`模拟超时，用`ProcessTimedOut`失败，或者用`failed_to_start(kind)`模拟启动失败，用`io::Error`失败：

```rust
use std::io;

use laravel::process;

let processes = process::fake()
    .with("ffmpeg *", process::result().output("frame=120\n").timed_out())
    .with(
        "convert *",
        process::result().failed_to_start(io::ErrorKind::NotFound),
    )
    .with(
        "rsync *",
        process::sequence([process::result().timed_out(), process::result()]),
    );
```

将`process::sequence`中的失败与成功配对可以让您测试重试逻辑。

<a name="preventing-stray-processes"></a>
### 防止杂散进程

调用`prevent_stray_processes`会使任何与显式`.with(..)`模式不匹配的命令失败：

```rust
use laravel::process;

let processes = process::fake()
    .with("git *", "")
    .prevent_stray_processes();
```

<a name="available-assertions"></a>
### 可用的断言

当进程模拟处于活动状态时，Laravel 会记录应用程序调用的每个命令，以便您可以验证运行了哪些进程、运行了多少次以及运行顺序。您可以直接在`process::fake()`返回的句柄上链接断言，传递命令模式或闭包以进行自定义检查：

```rust
use laravel::prelude::*;
use laravel::process;

let processes = process::fake();

// Exercise your application...

processes
    .assert_ran("git pull")
    .assert_ran_times("git pull", 1)
    .assert_not_ran("git push")
    .assert_ran_in_order(["git pull", "bash import.sh"])
    .assert_ran_where(|process| {
        process.command() == "bash import.sh"
            && process.timeout() == Some(5.minutes().into())
    });

processes.assert_nothing_ran();
```

`Invocation`暴露`command`、`program`、`arguments`、`path`、`timeout`、`env`和`input`。由于命令字符串引用包含空格的参数，例如`convert 'my photo.png' thumbnail.png`，因此在检查精确参数列表时直接比较`program()`和`arguments()`：

```rust
processes.assert_ran_where(|process| {
    process.program() == "convert"
        && process.arguments() == ["my photo.png", "thumbnail.png"]
});
```
