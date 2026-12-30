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

Laravel 的`process`包可运行外部程序并获取输出和退出码，例如用`ffmpeg`生成视频缩略图，或在部署时运行`git`。程序超时或所属请求结束时，该包会停止程序。测试还可以模拟进程，因此测试套件无须依赖宿主机安装的可执行文件。

每个流程都需要一个上下文，其中包含您的应用程序。处理函数传递`r`，任务、监听器或命令传递它收到的`ctx`。因为每个进程都贯穿您的应用程序，所以您的测试[测试替身](#testing)可以回答其中的每一个进程。

<a name="running-processes"></a>
## 正在运行的进程

要运行程序并等待其完成，请使用上下文、程序及其参数调用`process.Run`。中间没有 shell 运行，因此程序完全按照您编写的方式接收每个参数。例如，此处理函数显示服务器正在运行的提交：

```go
package deploys

import (
	"go.laravel.com/process"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	res, err := process.Run(r, "git", "log", "-1", "--format=%h %s")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(res.Output)
}
```

`Run`返回一个`*process.Result`，它描述了进程如何结束以及它写了什么：

| 字段或方法 | 它包含什么 |
| --- | --- |
| `Command` | 命令行，如`git log -1 '--format=%h %s'` |
| `ExitCode` | 退出码，或者进程被杀死时的`-1` |
| `Output` | 标准输出 |
| `ErrorOutput` | 标准误 |
| `Successful()` | 退出码是否为`0` |
| `Failed()` | 进程是否以另一代码退出，或者被终止 |
| `EnsureSuccessful()` | A `*process.ExitError` 除非进程成功 |

`Output`和`ErrorOutput`是字符串，Go字符串可以保存二进制数据以及文本。对于写入图像的程序，用`[]byte(res.Output)`转换输出。

<a name="failed-processes"></a>
### 失败的进程

非零退出代码本身并不是错误，因为某些程序在正常操作期间使用一个退出代码，例如当没有行匹配时，`grep`以`1`退出。当非零退出代码应算作失败时，从`EnsureSuccessful`开始，`Run`返回`*process.ExitError`而不是`*process.Result`：

```go
_, err := process.EnsureSuccessful().Run(ctx, "git", "pull")
```

您也可以根据已有的结果拨打`res.EnsureSuccessful()`。错误消息指定命令及其退出代码，后跟命令输出的结尾，以便您的日志显示进程失败的原因。使用`web.Fail`从处理函数返回错误会给用户一个`500`响应。

`Run`返回这些错误：

| 错误 | 当 |
| --- | --- |
| `*process.StartError` | 该程序无法启动，例如未安装时。 `errors.Is(err, exec.ErrNotFound)`报告缺少程序 |
| `*process.ExitError` | 处理失败，显示`EnsureSuccessful`。它的`Result`字段保存`*process.Result` |
| `*process.TimeoutError` | 进程跑过其[超时](#timeouts)并被杀死 |
| 包装上下文错误的错误 | 上下文首先结束，例如当客户端断开连接时，进程被终止。 `errors.Is(err, context.Canceled)`举报 |

要处理特定的故障，例如程序丢失或程序无法读取图像，请将错误与`errors.Is`和`errors.As`匹配：

```go
res, err := process.EnsureSuccessful().Run(r, "convert", path, "thumbnail.png")

var failed *process.ExitError
switch {
case errors.Is(err, exec.ErrNotFound):
	return web.Text("ImageMagick isn't installed.").WithStatus(http.StatusServiceUnavailable)
case errors.As(err, &failed) && failed.Result.ExitCode == 1:
	return web.Text("That image can't be converted.").WithStatus(http.StatusUnprocessableEntity)
case err != nil:
	return web.Fail(err)
}
```

<a name="shell-commands"></a>
### Shell 命令

有时您需要只有 shell 才有的功能，例如管道、重定向或 glob。 `Shell`用系统的shell运行命令行，在Unix上是`sh -c`，在Windows上是`cmd /C`：

```go
res, err := process.Shell(r, "cat storage/logs/*.log | grep -c ERROR")
```

> [!WARNING]
> 切勿根据用户输入构建 shell 命令。 `Shell(ctx, "convert "+name+" thumbnail.png")`让精心设计的文件名运行自己的命令。将用户输入作为参数传递给`Run`，无论它包含什么，它都保留为一个参数。

<a name="process-options"></a>
## 进程选项

要更改进程的运行方式，例如其工作目录、时间限制、环境变量或标准输入，请在调用`Run`之前链接选项。每个选项都会返回一个新的运行程序，并使您调用它的运行程序保持不变，因此您可以将运行程序保留为模板并再次运行它。例如，此导入器为用户运行相同的脚本，然后为帖子运行相同的脚本：

```go
importer := process.Dir("scripts").
	Timeout(2*time.Minute).
	Env("IMPORT_PATH", "storage/imports")

users, err := importer.Run(ctx, "bash", "import.sh", "users")
posts, err := importer.Run(ctx, "bash", "import.sh", "posts")
```

<a name="working-directory"></a>
### 工作目录

进程从您的应用程序的[基本路径](configuration.md#the-base-path)开始。要在其他地方运行进程，例如保存构建脚本的`frontend`目录，请将目录传递给`Dir`。 `Dir`相对于基本路径解析出相对路径，也可以给出绝对路径：

```go
res, err := process.Dir("frontend").Run(ctx, "npm", "run", "build")

res, err = process.Dir("/tmp/builds").Run(ctx, "git", "status")
```

<a name="timeouts"></a>
### 超时

Laravel 杀死运行时间超过 60 秒的进程，`Run`返回`*process.TimeoutError`。您可以按`Timeout`更改限制，或按`Timeout(0)`删除限制。你也可以设置`IdleTimeout`，它会杀死一个运行时间太长而不写任何输出的进程。空闲超时会捕获陷入等待网络调用的脚本，即使您允许脚本运行很长时间：

```go
res, err := process.Timeout(10*time.Minute).
	IdleTimeout(30*time.Second).
	Run(ctx, "bash", "import.sh")
```

错误的`Result`保存进程在 Laravel 杀死进程之前写入的内容，当进程达到空闲超时时，错误的`Idle`字段为`true`。

<a name="environment-variables"></a>
### 环境变量

进程继承您的应用程序环境，包括`.env`文件中的值。脚本可能需要自己的变量，例如要从中导入的目录。 `Env`设置一个变量，替换同名的继承变量，`UnsetEnv`删除继承变量：

```go
res, err := process.Env("IMPORT_PATH", "storage/imports").
	Env("BATCH_SIZE", "500").
	UnsetEnv("AWS_SECRET_ACCESS_KEY").
	Run(ctx, "bash", "import.sh")
```

当您运行一个不完全信任的程序时，请远离该程序，例如`APP_KEY`。 `WithoutInheritingEnv`仅给出您设置的过程变量。大多数程序都需要`PATH`来查找它们调用的程序，所以也设置`PATH`：

```go
res, err := process.WithoutInheritingEnv().
	Env("NODE_ENV", "production").
	Env("PATH", "/usr/local/bin:/usr/bin:/bin").
	Run(ctx, "node", "render.js")
```

<a name="input"></a>
### 输入

有些程序从标准输入读取输入，例如`wc`计数行。 `Input`将文本写入进程的标准输入，然后关闭它。如果没有`Input`，标准输入是空的，因此读取它的程序不会得到输入，而是等待一些输入：

```go
res, err := process.Input("Taylor\nAbigail\n").Run(r, "wc", "-l")
```

<a name="process-output"></a>
## 进程运行时读取输出

长时间的构建或导入可能需要几分钟，您可能希望显示其进度，例如在[控制台命令](console.md)中。给`Stdout`和`Stderr`一个写入器，运行器在进程写入时将进程的输出复制到写入器。例如，此命令在终端中显示构建的输出：

```go
func (*Build) Run(ctx context.Context, c *console.Console) error {
	_, err := process.Stdout(c.Stdout()).
		Stderr(c.Stderr()).
		Timeout(10*time.Minute).
		EnsureSuccessful().
		Run(ctx, "npm", "run", "build")

	return err
}
```

writer可以是任意的`io.Writer`，比如一个文件。写入失败不会停止进程，一旦进程完成，`Run`就会返回写入错误。

当进程写入的输出多于您希望保留在内存中的输出时，例如写入文件的数据库转储，`Quietly`会将输出保留在`*process.Result`之外。作者仍然收到所有输出：

```go
dump, err := os.Create(config.From(ctx).App.StoragePath("backups", "database.sql"))
if err != nil {
	return err
}
defer dump.Close()

_, err = process.Stdout(dump).
	Quietly().
	Timeout(0).
	EnsureSuccessful().
	Run(ctx, "pg_dump", "forge")
```

<a name="starting-processes"></a>
## 启动进程

`Run`等待进程完成。当您的代码同时还有其他工作要做时，`Start`启动该过程并立即返回`*process.Running`。当需要进程的`*process.Result`时，调用`Wait`：

```go
importing, err := process.Timeout(0).Start(ctx, "bash", "import.sh")
if err != nil {
	return err
}

// Do other work while the import runs...

res, err := importing.Wait()
```

当您给出的`Start`上下文结束时，该进程就会停止，因此处理函数启动的进程会在请求结束时停止。 `PID`返回操作系统的进程ID。 `Done`返回一个Laravel在进程完成后关闭的通道，因此您可以在`select`中等待进程。要开始[Shell 命令](#shell-commands)，请使用`StartShell`。

<a name="reading-output-as-it-arrives"></a>
### 当输出到达时读取输出

有时，您希望在代码保持控制的同时对已启动进程的输出的每一部分进行操作，例如在每一行到达时在数据库中记录导入进度。 `Chunks`返回一个针对您范围内的输出的迭代器。当进程关闭其输出时，或者当您给出的上下文`Chunks`结束时，循环结束：

```go
importing, err := process.Timeout(0).Start(ctx, "bash", "import.sh")
if err != nil {
	return err
}

for chunk := range importing.Chunks(ctx) {
	// Record the progress in chunk...
}

res, err := importing.Wait()
```

`Chunks`产生进程自启动以来写入标准输出和标准错误的内容，第二个循环从第一个循环停止的地方开始。块是进程一次写入的任何内容，并且可能包含一行或多行的一部分，因此当您需要整行时，请自行在换行符上拆分文本。

<a name="waiting-for-output"></a>
### 等待输出

有些程序一旦准备好就会继续运行，例如服务器，您需要在使用服务器之前知道服务器何时准备好。 `WaitUntil`将每个输出块传递给函数，直到函数返回`true`，例如服务器表示正在监听的块。当块匹配时，`WaitUntil`返回`true`；当上下文首先结束或程序在准备好之前退出时，返回`false`：

```go
server, err := process.Timeout(0).Start(ctx, "node", "bootstrap/ssr/app.js")
if err != nil {
	return err
}

ready, cancel := context.WithTimeout(ctx, 10*time.Second)
defer cancel()

listening := func(chunk string) bool {
	return strings.Contains(chunk, "Listening")
}

if !server.WaitUntil(ready, listening) {
	_, err := server.Stop(time.Second)

	return errors.Join(errors.New("the SSR server didn't start"), err)
}
```

从进程开始的那一刻起，`WaitUntil`读取与[`Chunks`](#reading-output-as-it-arrives)相同的块，因此在您调用`WaitUntil`之前表示正在监听的服务器仍然匹配。保持匹配的文本简短，因为较长的文本可能会分成两个块。

<a name="signals-and-stopping"></a>
### 信号和停车

当您完成一个持续运行的进程（例如上面的服务器）时，请使用`Stop`和宽限期停止它。在 Unix 上，`Stop`发送进程`SIGTERM`，以便它可以清理，并杀死该进程（如果宽限期结束时该进程仍在运行）。在Windows上，`Stop`立即杀死进程。与`Wait`一样，`Stop`返回进程的`*process.Result`：

```go
res, err := server.Stop(10 * time.Second)
```

有些程序对其他信号做出反应，例如服务器在`SIGUSR2`上重新加载其配置。在 Unix 上，`Signal`向进程发送任何信号：

```go
err := server.Signal(syscall.SIGUSR2)
```

在 Unix 上，信号、`Stop`、超时和上下文结束也会到达进程启动的程序，例如 shell 命令运行的程序。

<a name="concurrent-processes"></a>
## 并发进程

有时您有多个相互不依赖的进程，例如两个导入脚本。依次运行它们所需的时间与两者一起运行的时间一样长。相反，将每个进程的函数传递给[`task.Run`](tasks.md#running-work-concurrently)，它会立即运行这些函数，并在它们全部返回时返回。每个函数使用它接收到的`ctx`来运行它的进程：

```go
var users, posts *process.Result
err := task.Run(ctx,
	func(ctx context.Context) (err error) {
		users, err = process.EnsureSuccessful().Run(ctx, "bash", "import-users.sh")
		return err
	},
	func(ctx context.Context) (err error) {
		posts, err = process.EnsureSuccessful().Run(ctx, "bash", "import-posts.sh")
		return err
	},
)
if err != nil {
	return err
}
```

当一个进程失败时，`task.Run`会结束另一个函数的上下文，因此 Laravel 会杀死另一个进程，而不是让它白白运行。 `task.Run`然后返回失败进程的错误。

<a name="testing"></a>
## 测试

测试不应依赖于已安装的`ffmpeg`或更改您的 Git 签出。 `processtest.New`在你的测试应用程序中安装一个假的，它记录应用程序的进程而不是运行它们。默认情况下，每个进程都会得到一个空的成功结果：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/processtest"

	"app/tests"
)

func TestImportingRunsTheScript(t *testing.T) {
	client := tests.New(t)
	processes := processtest.New(client)

	client.Post("/imports", nil).AssertOK()

	processes.AssertRan("bash import.sh")
}
```

每个测试应用都有自己的进程测试替身，并行测试不会共享。测试通过`client.Context()`触发的进程同样会被模拟，例如直接调用任务的`Handle`方法时。

> [!NOTE]
> [调度程序](scheduling.md)在没有`process`包的情况下运行其`Exec`和`Shell`任务，因此进程模拟不会覆盖它们。

<a name="faking-results"></a>
### 模拟结果

要模拟与模式匹配的命令，请将模式传递给`Respond`，其中`*`匹配任何内容。模式匹配整个命令行，例如`git status`匹配`Run(ctx, "git", "status")`，第一个匹配的模式会回答命令。每个模式采用以下三个答案之一：

- `processtest.Result`给出输出并退出代码的命令。
- `processtest.NewSequence`命令每次运行都会依次给出不同的结果。
- `processtest.AnswerFunc`用命令调用你的函数，函数返回答案。

这个测试替身使用了所有三个：

```go
processes := processtest.New(client).
	Respond("git rev-parse *", processtest.Result{Output: "a1b2c3\n"}).
	Respond("bash import.sh", processtest.Result{
		Output:      "Importing...\n",
		ErrorOutput: "No such file\n",
		ExitCode:    1,
	}).
	Respond("ls *", processtest.NewSequence(
		processtest.Result{Output: "first\n"},
		processtest.Result{Output: "second\n"},
	)).
	Respond("wc -l", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		lines := strings.Count(cmd.Input, "\n")

		return processtest.Result{Output: fmt.Sprintf("%d\n", lines)}
	}))
```

模拟的失败行为与真实的失败类似，因此`EnsureSuccessful`为上面的`bash import.sh`结果返回`*process.ExitError`。一旦序列用完，下一次运行就会失败并显示`process.ErrNotFaked`，除非您用`WhenEmpty`给序列提供最终答案。当您的代码使用`Stdout`和`Stderr`编写器、`Chunks`或`WaitUntil`读取输出时，Laravel 一次会传递一行模拟的输出。

<a name="faking-failures"></a>
### 模拟失败

您的代码还应该处理永远不会完成或永远不会启动的进程。 `processtest.TimedOut`使运行失败并带有`*process.TimeoutError`，其`Result`保存您给出的输出`TimedOut`。 `processtest.FailedToStart`使运行失败，并用`*process.StartError`包装您给出的错误，例如`exec.ErrNotFound`表示未安装的程序：

```go
processes := processtest.New(client).
	Respond("ffmpeg *", processtest.TimedOut(processtest.Result{Output: "frame=120\n"})).
	Respond("convert *", processtest.FailedToStart(exec.ErrNotFound)).
	Respond("rsync *", processtest.NewSequence(
		processtest.TimedOut(processtest.Result{}),
		processtest.Result{},
	))
```

将失败放在成功之前的序列中，如`rsync`模式所做的那样，可以让您测试重试的代码。

<a name="preventing-stray-processes"></a>
### 防止杂散进程

没有模式匹配的进程会得到空的成功结果。为了确保您的测试模拟它期望的每个过程，请致电`PreventStrayProcesses`。没有模式匹配的进程会失败并显示`process.ErrNotFaked`，错误将命令命名为：

```go
processes := processtest.New(client).
	Respond("git *", processtest.Result{}).
	PreventStrayProcesses()
```

<a name="available-assertions"></a>
### 可用的断言

测试运行代码后，检查它运行了哪些进程。这些断言与命令行完全匹配：

```go
processes.AssertRan("git pull")
processes.AssertRanTimes("git pull", 1)
processes.AssertNotRan("git push")
processes.AssertRanInOrder("git pull", "bash import.sh")
processes.AssertNothingRan()
```

要检查命令行以外的内容，例如进程运行的超时，请使用`AssertRanWhere`。它的函数接收每个`*process.Command`，并且当函数针对至少一个命令返回`true`时断言通过。 `*process.Command`保存进程的`Program`、`Args`、`Script`（对于shell命令）、`Dir`、`Timeout`、`IdleTimeout`、您设置的`Env`变量和`Input`。其`String`方法返回命令行：

```go
processes.AssertRanWhere(func(cmd *process.Command) bool {
	return cmd.String() == "bash import.sh" && cmd.Timeout == 5*time.Minute
})
```

命令行引用包含空格的参数，如`convert 'my photo.png' thumbnail.png`。要准确检查代码传递的参数，请比较`Program`和`Args`：

```go
processes.AssertRanWhere(func(cmd *process.Command) bool {
	return cmd.Program == "convert" &&
		slices.Equal(cmd.Args, []string{"my photo.png", "thumbnail.png"})
})
```

对于其他检查，`Ran()`按运行顺序返回运行的每个命令。
