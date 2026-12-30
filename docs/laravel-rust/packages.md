# 扩展包开发

- [简介](#introduction)
- [创建包](#creating-a-package)
- [服务提供商](#service-providers)
    - [提供商可以添加什么](#what-a-provider-can-add)
- [安装包](#installing-a-package)
    - [添加crate](#adding-the-crate)
    - [启用包功能](#enabling-package-features)
    - [注册提供商](#registering-the-provider)
- [配置](#configuration)
- [服务](#services)
- [路由](#routes)
- [中间件](#middleware)
- [视图](#views)
- [资源](#assets)
    - [使用Vite构建资源](#building-assets-with-vite)
- [数据库迁移](#migrations)
- [命令和计划任务](#commands)
- [错误](#errors)
- [日志](#logging)
- [启动时检查](#checks-at-boot)
- [测试包](#testing-packages)

<a name="introduction"></a>
## 简介

包是扩展 Laravel 具有可重用功能的主要方式，从支付提供商客户端到具有自己的路由、视图和数据库表的完整管理面板。

通用Rustcrate（例如`reqwest`和`chrono`）通过将它们添加到`Cargo.toml`可以在任何应用程序中工作。 Laravel 包更进一步：它们是标准的Rust库包，依赖于`laravel-rust`并通过[服务提供商](#service-providers)与应用程序集成，添加配置、服务、路由、视图、资源和迁移。

为了说明每个部分，我们将构建`example-package`，一个包，它通过自己的配置、服务、路由、中间件、视图和样式表提供鼓舞人心的报价。

<a name="creating-a-package"></a>
## 创建包

创建一个带有`cargo new --lib`的库箱，然后添加`laravel-rust`并禁用默认功能：

```shell
cargo add laravel-rust --no-default-features
```

因为Cargo统一了依赖关系图中启用的功能，所以在包中保留启用的默认功能将强制Inertia和MiniJinja到安装它的每个应用程序上。仅当您的包使用`laravel::inertia`时才启用`inertia`，仅当它直接调用 MiniJinja 引擎时才启用`minijinja`，如果它附带[迁移](#migrations)则启用`database`：

```toml
# Cargo.toml
[dependencies]
laravel-rust = { version = "0.1", default-features = false, features = ["database"] }
```

<a name="service-providers"></a>
## 服务提供商

服务提供者是一个实现`ServiceProvider`的结构，它作为包注册的所有内容的入口点：

```rust
use laravel::config::{Config, Env};
use laravel::container::{Container, Registrar};
use laravel::foundation::ServiceProvider;

pub struct InspireServiceProvider;

impl ServiceProvider for InspireServiceProvider {
    fn config(&self, config: &mut Config, env: &Env) {
        // Register your package's default configuration...
    }

    fn register(&self, app: &mut Registrar) {
        // Register services, routes, views, commands, and more...
    }

    async fn boot(&self, app: &Container) -> laravel::Result<()> {
        // Validate configuration or run startup checks...

        Ok(())
    }
}
```

所有三种方法都是可选的。 Laravel 按顺序调用它们：

1. **`config`**在每个提供商上运行以注册默认[配置](#configuration)。应用程序配置随后运行，因此应用程序设置会覆盖包默认值。
2. **`register`** 在每个提供者上运行以绑定服务、路由、视图、命令和其他钩子。此阶段配置是最终的，因此您可以检查`app.config()`来决定注册什么。
3. **`boot`** 在应用程序启动期间运行一次，在服务请求或运行命令之前。用它来解决服务并执行[启动检查](#checks-at-boot)。

`register`无法直接解析服务，因为服务是在首次使用时延迟构建的。当一项服务依赖于另一项服务时，请解决该服务工厂内的依赖关系。

<a name="what-a-provider-can-add"></a>
### 提供商可以添加什么

在`register`内，`Registrar`公开了与应用程序的`src/app.rs`中的回调相对应的构建器：

| 建设者 | 寄存器 | 对应`src/app.rs` |
| --- | --- | --- |
| `routing()` | [路由](#routes)和嵌入[资源](#assets) | `with_routing` |
| `middleware()` | 全局、`web`、`api`[中间件](#middleware) | `with_middleware` |
| `views()` | [查看](#views)命名空间、引擎和共享数据 | `with_views` |
| `events()` | [事件监听器](events.md) | `with_events` |
| `commands()` | [控制台命令](#commands) | `with_commands` |
| `schedule()` | [计划任务](#commands) | `with_schedule` |
| `ticks()` | [周期性任务](tasks.md#ticks)在服务器和队列工作进程中重复 | `with_ticks` |
| `errors()` | 自定义[错误](#errors)状态和渲染器 | `with_errors` |
| `logging()` | 定制[`tracing`层](#logging) | `with_logging` |
| `head()` | 默认[`<head>` 标签](head.md) | `with_head` |
| `migrations()` | 套餐[迁移](#migrations) | `with_migrations` |
| `sessions()`, `cache()`, `mail()`, `queue()`, `features()` | 自定义驱动程序，例如[会话存储](session.md#session-stores-of-your-own)或[缓存存储](cache.md#custom-drivers) | `with_services` |

包裹无法注册[认证守卫](authentication.md#registering-a-guard)；只有应用程序通过`with_auth`注册守卫。

<a name="installing-a-package"></a>
## 安装包

将 Laravel 包安装到应用程序中需要两个明确的步骤：将 crate 添加到您的`Cargo.toml`并在`src/app.rs`中注册其服务提供者。显式注册提供程序可以使应用程序的启动顺序保持透明，并让您可以在一个位置查看应用程序加载的每个包。

<a name="adding-the-crate"></a>
### 添加crate

从应用程序的根目录中，使用`cargo add`添加包：

```shell
cargo add example-package
```

Cargo解析最新兼容版本，并在`Cargo.toml`中添加`[dependencies]`下的crate：

```toml
[dependencies]
example-package = "0.1.0"
```

当与应用程序一起在本地开发包时，您可以直接在本地结帐处指向Cargo，而不是使用`cargo add --path ../example-package`。

<a name="enabling-package-features"></a>
### 启用包功能

为了保持编译速度快和二进制文件小，软件包通常将可选功能（例如用于将报价导出为 PDF 的`pdf`功能）置于Cargo功能后面，以便应用程序仅编译它们实际使用的内容。您可以在添加包时启用可选功能：

```shell
cargo add example-package --features pdf
```

或者直接在`Cargo.toml`中启用：

```toml
[dependencies]
example-package = { version = "0.1.0", features = ["pdf"] }
```

您不需要手动启用某个包所依赖的任何`laravel-rust`个功能； Cargo在编译过程中自动将包所需的功能与您的应用程序合并。

<a name="registering-the-provider"></a>
### 注册提供商

将 crate 添加到`Cargo.toml`使其类型可供导入，但它尚未将任何内容连接到您的应用程序中。要激活包的默认配置、服务、路由、视图、中间件和迁移，请使用`with_providers`在`src/app.rs`中注册其服务提供者：

```rust
use laravel::Application;

Application::configure()
    .with_providers(|providers| {
        providers.add(example_package::InspireServiceProvider);
    })
```

提供程序按照添加顺序执行，因此如果两个提供程序绑定相同的服务或设置，则后一个提供程序将覆盖前一个提供程序。无论`with_providers`出现在`Application::configure()`链中的哪个位置，您的应用程序自己的回调（`with_config`、`with_services`、`with_routing`、`with_middleware`等）始终在所有提供者之后运行，确保您的应用程序始终可以自定义或替换任何包默认值。

<a name="configuration"></a>
## 配置

大多数包需要公开可配置的设置，例如 API 密钥、功能切换或默认行为。在你的包中，通过派生`Section`定义一个公共[配置部分](configuration.md#your-own-config-sections)结构，并用`#[env(..)]`属性注释其字段，以便应用程序可以通过环境变量配置它们：

```rust
use laravel::config::Section;

#[derive(Debug, Clone, Section)]
pub struct InspireConfig {
    #[env("INSPIRE_HEADER", default = true)]
    pub header: bool,
    #[env("INSPIRE_QUOTES", separator = "|")]
    pub quotes: Vec<String>,
}
```

虽然 Laravel 自动在应用程序自己的`app`箱中发现`#[derive(Section)]`结构，但包会从其服务提供商的`config`方法中选择加入。在包的`ServiceProvider::config`方法中调用`config.discover(env!("CARGO_CRATE_NAME"), env)`会从环境中加载包箱中的每个派生部分：

```rust
use laravel::config::{Config, Env};
use laravel::foundation::ServiceProvider;

impl ServiceProvider for InspireServiceProvider {
    fn config(&self, config: &mut Config, env: &Env) {
        config.discover(env!("CARGO_CRATE_NAME"), env);
    }
}
```

如果您需要在Rust中构建配置节而不是派生`Section`，您可以直接在包提供者的`config`方法中使用`config.set(..)`注册它。

由于每个包提供程序的`config`方法在应用程序自己的`with_config`回调之前运行，因此安装包的应用程序可以覆盖`src/app.rs`中的各个字段，同时保持包的其余默认值不变。在您的节结构上派生`Clone`，以便使用应用程序可以使用`section_mut`对其进行变异：

```rust
// src/app.rs (in the consuming application)
use example_package::InspireConfig;
use laravel::Application;

Application::configure()
    .with_config(|config, _| {
        config.section_mut::<InspireConfig>().header = false;
    })
```

<a name="services"></a>
## 服务

将包裹的[服务](container.md)登记在`register`内。例如，这注册了一个从`InspireConfig`初始化的`Quotes`单例：

```rust
use laravel::container::Registrar;

#[derive(Clone)]
pub struct Quotes {
    quotes: Vec<String>,
}

impl Quotes {
    pub fn new(quotes: Vec<String>) -> Self {
        Self { quotes }
    }

    pub fn all(&self) -> &[String] {
        &self.quotes
    }
}

fn register(&self, app: &mut Registrar) {
    app.singleton(async |app| {
        let config = app.config().section::<InspireConfig>();

        Ok(Quotes::new(config.quotes.clone()))
    });
}
```

由于单例工厂在第一个分辨率上延迟运行，因此它们始终会看到应用程序的最终配置。

也可以用[`#[singleton]`或`#[bind]`](container.md#service-functions)定义服务，再调用`app.discover`，一次注册当前 crate 中所有基于属性声明的服务、命令函数、监听器和计划任务：

```rust
use laravel::config::Section;
use laravel::container::singleton;

#[singleton]
async fn quotes(config: Section<InspireConfig>) -> laravel::Result<Quotes> {
    Ok(Quotes::new(config.quotes.clone()))
}

fn register(&self, app: &mut Registrar) {
    app.discover(env!("CARGO_CRATE_NAME"));
}
```

应用程序可以将您的服务注入`Inject<Quotes>`或将其替换为`with_services`。

<a name="routes"></a>
## 路由

通过`app.routing()`注册`web`组或`api`组路由：

```rust
use laravel::container::{Inject, Registrar};

fn register(&self, app: &mut Registrar) {
    app.routing().web(|route| {
        route.get("/inspire", inspire);
    });
}

/// `GET /inspire`: every quote, one per line.
pub async fn inspire(quotes: Inject<Quotes>) -> String {
    quotes.all().join("\n")
}
```

将您的路由处理函数设置为`pub`。因为[路由由其处理函数识别](routing.md#routes-are-identified-by-their-handlers)，应用程序通过处理函数路径链接到包路由，例如`route!(example_package::inspire)?`。

<a name="middleware"></a>
## 中间件

您的包可以在其服务提供商的`register`方法中添加全局、`web`或`api`[中间件](middleware.md)到`app.middleware()`。因为每个提供者的`config`方法和应用程序的`with_config`回调在`register`执行时已经运行，所以只有当`header`启用时，您才能检查最终的`InspireConfig`并附加`AddInspiration`：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

impl ServiceProvider for InspireServiceProvider {
    fn register(&self, app: &mut Registrar) {
        if app.config().section::<InspireConfig>().header {
            app.middleware().web(|web| {
                web.append(AddInspiration);
            });
        }
    }
}
```

消费应用程序在所有提供者之后运行自己的`with_middleware`回调，因此应用程序还可以使用`web.remove::<AddInspiration>()`删除`src/app.rs`中包的中间件。

<a name="views"></a>
## 视图

因为部署的 Laravel 应用程序是一个没有包源树的二进制文件，所以使用`laravel::embed!`嵌入包模板（相对于包的`Cargo.toml`解析）并将它们注册到命名空间下：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    app.views().namespace("inspire", laravel::embed!("resources/views"));
}
```

用`view("inspire::quote", data! { quote })`渲染命名空间视图。应用程序可以通过将文件放置在`resources/views/vendor/inspire/quote.html`来覆盖任何包视图。

您的包不需要在生产中为`.html`个视图启用`minijinja`功能，因为应用程序提供了引擎。在开发依赖项中启用它以进行包自己的测试：

```shell
cargo add --dev laravel-rust --no-default-features --features minijinja
```

在调试版本中，Laravel 直接从包目录中读取嵌入文件，因此模板编辑无需重新编译即可显示（添加新文件仍需要重建）。

<a name="assets"></a>
## 资源

通过`laravel::embed!`嵌入样式表、脚本和图像，并通过`app.routing().assets(..)`注册它们。 Laravel 在`/vendor/<namespace>/<path>`下为他们服务：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    app.routing().assets("inspire", laravel::embed!("public"));
}
```

使用Rust中的[`vendor_asset`](urls.md#package-assets)或模板引用包资源：

```html
<link rel="stylesheet" href="{{ vendor_asset("inspire", "inspire.css") }}">
```

Laravel 附加内容哈希查询字符串（`/vendor/inspire/inspire.css?id=34b6aba9…`）以进行缓存清除。应用程序可以通过在`public/vendor/inspire/`中放置替换文件来覆盖任何资源。

<a name="building-assets-with-vite"></a>
### 使用Vite构建资源

如果您的包使用 Vite 编译 JavaScript 或 CSS，请在发布前构建资源，将构建的目录包含在您发布的 crate 中，并使用`laravel::embed!`嵌入，这样消费应用程序就不需要 Node 或 Vite。

对于单个入口点，此 Vite 8 配置输出确定性文件名（`dist/app.js`和`dist/style.css`）：

```js
import { defineConfig } from 'vite';

export default defineConfig({
    base: '/vendor/dashboard/',
    publicDir: false,
    build: {
        outDir: 'dist',
        cssCodeSplit: false,
        rolldownOptions: {
            input: 'resources/js/app.js',
            output: {
                entryFileNames: 'app.js',
                assetFileNames: '[name][extname]',
                codeSplitting: false,
            },
        },
    },
});
```

从 JavaScript 入口点 (`import '../css/app.css'`) 导入 CSS，并将`base`设置为`/vendor/<namespace>/`，以便相关字体和图像 URL 正确解析。注册构建目录并从您的视图链接资源：

```rust
fn register(&self, app: &mut Registrar) {
    app.routing().assets("dashboard", laravel::embed!("dist"));
}
```

```html
<link rel="stylesheet" href="{{ vendor_asset("dashboard", "style.css") }}">
<script type="module" src="{{ vendor_asset("dashboard", "app.js") }}"></script>
```

<a name="including-the-build-in-the-published-crate"></a>
#### 将构建包含在已发布的 crate 中

因为`embed!`会在应用程序编译您的包时读取构建文件，所以即使`.gitignore`忽略它，也要在`Cargo.toml`中显式包含`dist/**`：

```toml
[package]
include = ["src/**", "resources/views/**", "dist/**", "Cargo.toml", "README.md", "LICENSE"]
```

在运行`cargo publish`之前，使用`npx vite build`构建前端包并运行`cargo package --list`以打印每个文件Cargo将包含在已发布的`.crate`存档中。确认`dist/app.js`、`dist/style.css`和您的视图出现在输出中（而`node_modules/`则没有）：

```shell
npx vite build
cargo package --list
```

<a name="migrations"></a>
## 数据库迁移

存储数据库表的包可以发送[迁移](migrations.md)并通过`app.migrations()`注册。在应用程序中运行`migrate`会按文件名顺序一起执行包和应用程序迁移：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    app.migrations().add(laravel::db::migrations!("database/migrations"));
}
```

因为`laravel::db::migrations!`在编译时会扫描你的`database/migrations`目录，所以Cargo不会自动检测新添加的迁移文件，除非你指示它监视该目录。在软件包的根目录添加`build.rs`文件，以便每当添加、编辑或重命名迁移文件时Cargo都会重新编译：

```rust
// build.rs
fn main() {
    println!("cargo::rerun-if-changed=database/migrations");
}
```

<a name="commands"></a>
## 命令和计划任务

软件包可以注册自己的[控制台命令](console.md#writing-commands)，以便应用程序在安装软件包的服务提供程序后立即获得新的 CLI 命令。用`#[command]`在你的包中定义一个命令函数，用`Inject<T>`注入它需要的任何服务：

```rust
use laravel::console::{Console, command};
use laravel::container::Inject;

/// List every inspiring quote.
#[command("inspire:list")]
pub async fn list_quotes(console: &mut Console, quotes: Inject<Quotes>) {
    for quote in quotes.all() {
        console.line(quote);
    }
}
```

要注册您的包的`#[command]`功能，请在您的服务提供商的`register`方法中调用`app.discover(env!("CARGO_CRATE_NAME"))`（或使用`app.commands().add::<ListQuotes>()`显式注册[命令结构](console.md#command-structs)）。如果使用应用程序定义了具有相同名称的命令，则应用程序的命令将覆盖包的命令。

如果您的包需要运行重复的后台工作，您还可以通过`app.schedule()`在您的服务提供商的`register`方法中注册[计划任务](scheduling.md)：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

impl ServiceProvider for BillingServiceProvider {
    fn register(&self, app: &mut Registrar) {
        app.schedule()
            .command("billing:sync-invoices")
            .daily_at("08:00");
    }
}
```

每当使用应用程序运行其调度程序时，计划的包任务就会自动运行。

<a name="errors"></a>
## 错误

使用 [`#[derive(Status)]`](errors.md#errors-with-their-own-status) 将 HTTP 状态代码附加到包的域错误，以便使用应用程序不必手动映射每个错误：

```rust
use laravel::errors::Status;

#[derive(Debug, thiserror::Error, Status)]
#[error("The card was declined.")]
#[status(402)]
pub struct CardDeclined;
```

对于其他错误处理，请在服务提供商的`register`方法中使用`app.errors()`（它公开与应用程序的`with_errors`相同的`Errors`构建器）。例如，计费包可能会抑制预期拒绝的日志记录，将敏感的支付字段保留在闪现的旧输入之外，并为 API 请求呈现结构化 JSON 响应：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;
use laravel::prelude::*;
use serde_json::json;

impl ServiceProvider for BillingServiceProvider {
    fn register(&self, app: &mut Registrar) {
        let errors = app.errors();

        errors.dont_report::<CardDeclined>();
        errors.dont_flash(["card.number", "card.cvc"]);

        errors.render(|error: &CardDeclined, request, status| {
            if !request.wants_json() {
                return None;
            }

            let body = json!({
                "error": "card_declined",
                "message": error.to_string(),
            });

            Some((status, Json(body)).into_response())
        });
    }
}
```

消费应用程序在所有提供者之后运行自己的`with_errors`回调，因此对于相同的错误类型，应用程序状态映射和渲染器始终优先于包的默认值。

<a name="logging"></a>
## 日志

包可以通过`app.logging()`附加自定义`tracing`层（例如错误跟踪器或遥测导出器）：

```rust
use laravel::container::Registrar;

fn register(&self, app: &mut Registrar) {
    if app.config().section::<TelemetryConfig>().enabled {
        app.logging().layer(telemetry_layer());
    }
}
```

要了解如何构建和过滤自定义`tracing`层，请查看日志记录指南中的[将日志发送到其他地方](logging.md#sending-logs-elsewhere)。

<a name="checks-at-boot"></a>
## 启动时检查

从`boot`返回错误会阻止应用程序启动，在部署时而不是在第一个请求时捕获错误配置：

```rust
use laravel::container::Container;
use laravel::http::HeaderValue;

async fn boot(&self, app: &Container) -> laravel::Result<()> {
    if !app.config().section::<InspireConfig>().header {
        return Ok(());
    }

    let quotes = app.resolve::<Quotes>().await?;

    if let Some(quote) = quotes
        .all()
        .iter()
        .find(|quote| HeaderValue::from_str(quote).is_err())
    {
        return Err(laravel::abort_with(
            500,
            format!("The quote `{quote}` can't be sent in a header."),
        ));
    }

    Ok(())
}
```

启动错误会为您的提供程序命名，以便开发人员可以立即识别失败的包。保留`boot`用于这样的启动检查；在`register`中进行注册，在服务工厂中进行服务初始化。

<a name="testing-packages"></a>
## 测试包

将包的集成测试放在包 crate 根目录的`tests/`目录中（例如`tests/package.rs`）。因为Cargo将`tests/`中的文件编译为单独的crate，所以您的测试通过其公共 API 来运行您的包，就像消费应用程序一样。

如果您的测试需要您的包在`[dependencies]`中未启用的 Laravel 功能（例如用于渲染`.html`视图的`minijinja`），请将其添加到`Cargo.toml`中的`[dev-dependencies]`下，这样它就永远不会被拉入安装您的包的应用程序中：

```toml
# Cargo.toml
[dev-dependencies]
laravel-rust = { version = "0.1", default-features = false, features = ["minijinja"] }
```

与应用程序不同，包没有`src/app.rs`或`src/testing.rs`。相反，在`tests/package.rs`中定义`configure`和`create`帮助程序，用`for_testing(env!("CARGO_MANIFEST_DIR"))`构建一个最小的测试应用程序并注册您的服务提供商，然后将`create`传递给`#[laravel::test(app = create)]`：

```rust
// tests/package.rs
use example_package::{InspireConfig, InspireServiceProvider};
use laravel::foundation::ApplicationBuilder;
use laravel::testing::prelude::*;

fn configure() -> ApplicationBuilder {
    Application::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_providers(|providers| {
            providers.add(InspireServiceProvider);
        })
}

fn create() -> Application {
    configure().create()
}

#[laravel::test(app = create)]
async fn the_package_route_and_assets_work(app: Application) {
    let response = app.get("/inspire").await;

    response.assert_ok();
    assert!(response.header("x-inspiration").is_some());

    app.get("/vendor/inspire/inspire.css")
        .await
        .assert_ok()
        .assert_header("content-type", "text/css");
}
```

`#[laravel::test(app = create)]`为每个测试调用`create()`，因此每个测试都会在`testing`环境中启动一个独立的应用程序，并使用新的加密密钥和未设置设置的内存回退。提取帮助程序，而不是跨测试共享单个启动的`Application`：为每个测试提供自己的应用程序，使会话、缓存、时钟、模拟品和配置覆盖保持隔离，以便测试安全地并行运行。

从`configure()`返回`ApplicationBuilder`为您提供了一个设置共享测试默认值的位置，例如`.with_envs(..)`用于测试环境变量，`.refresh_database()`用于发布[迁移](#migrations)的包，或通过`.with_routing(..)`托管应用程序路由以验证包中间件和注入服务：

```rust
use example_package::{InspireServiceProvider, Quotes};
use laravel::container::Inject;
use laravel::foundation::ApplicationBuilder;
use laravel::testing::prelude::*;

fn configure() -> ApplicationBuilder {
    Application::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_providers(|providers| {
            providers.add(InspireServiceProvider);
        })
        .with_routing(|routing, _| {
            routing.web(|route| {
                route.get("/host", async |quotes: Inject<Quotes>| {
                    quotes.all().join("\n")
                });
            });
        })
}
```

当您的测试套件跨越`tests/`下的多个文件时，Cargo将每个文件编译为自己的crate。将`configure()`和`create()`作为`pub`函数移入`tests/common/mod.rs`，在每个测试文件中声明`mod common;`，并将`common::create`传递给`#[laravel::test]`：

```rust
// tests/middleware.rs
mod common;

use laravel::testing::prelude::*;

#[laravel::test(app = common::create)]
async fn web_responses_include_the_inspiration_header(app: Application) {
    let response = app.get("/host").await;

    response.assert_ok();
    assert!(response.header("x-inspiration").is_some());
}
```

当单个测试需要自定义环境变量或配置覆盖时，请省略`#[laravel::test]`上的`Application`参数，并从测试内的`configure()`构建自定义应用程序：

```rust
#[laravel::test]
async fn disabling_the_header_skips_the_middleware() {
    let response = configure()
        .with_envs([("INSPIRE_HEADER", "false")])
        .create()
        .get("/inspire")
        .await;

    response.assert_ok();
    assert_eq!(response.header("x-inspiration"), None);
}
```

同样，要测试应拒绝无效配置的[启动检查](#checks-at-boot)，请直接调用`.create().boot().await`并断言启动失败：

```rust
#[laravel::test]
async fn invalid_quotes_stop_the_application_from_booting() {
    let error = configure()
        .with_config(|config, _| {
            config.set(InspireConfig {
                header: true,
                quotes: vec!["Line one\nLine two".to_owned()],
            });
        })
        .create()
        .boot()
        .await
        .expect_err("booting should fail")
        .to_string();

    assert!(error.contains("can't be sent in a header"));
}
```

用`cargo test`运行你的包的测试套件。要探索其他 HTTP 断言、身份验证帮助程序和子系统模拟，请查看[测试指南](testing.md)。
