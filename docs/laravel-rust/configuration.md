# 配置

- [简介](#introduction)
- [环境配置](#environment-configuration)
    - [确定当前环境](#determining-the-current-environment)
- [配置文件](#config-files)
    - [读取环境变量](#reading-environment-variables)
    - [访问配置值](#accessing-configuration-values)
- [您自己的配置部分](#your-own-config-sections)
- [调试模式](#debug-mode)
- [基本路径](#the-base-path)
- [测试中的配置](#configuration-in-tests)

<a name="introduction"></a>
## 简介

您的应用程序需要在您的计算机和服务器之间进行不同的设置，例如数据库凭据、邮件服务器以及您调用的服务的密钥。 Laravel 从环境变量中读取大部分设置，因此您很少需要编写任何配置代码。

当一项设置需要多个变量时，例如第二个数据库连接，您可以更新`src/config/`中的配置文件之一，或添加您自己的配置文件之一。每个设置都是一个键入字段，因此拼写错误的设置是一个编译错误，而不是一个无声错误。

<a name="environment-configuration"></a>
## 环境配置

根据应用程序的运行位置进行不同的设置通常很有帮助。例如，您可以在生产中使用计算机上的内存缓存和 Redis。

Laravel 从应用程序的`.env`文件中读取环境变量。新的应用程序包含一个包含最常用变量的`.env.example`文件，安装程序会将其复制到`.env`。如果您与团队合作，请保持`.env.example`最新的占位符值，以便每个人都可以看到应用程序需要哪些变量。

由服务器或流程管理器设置的变量优先于`.env`，因此在生产中您可以在那里设置它们。

> [!WARNING]
> 您的`.env`文件包含加密密钥和数据库密码等秘密，因此请勿将其提交给源代码管理。

将包含空格的值用双引号引起来。一个值可以将另一个变量引用为`${NAME}`。如果一个值包含`$`，例如密码，请将其放在单引号中以保持书写形式：

```ini
APP_NAME="My Application"
MAIL_FROM_NAME="${APP_NAME} Support"
DATABASE_URL='postgres://app:s3cr$t@127.0.0.1/app'
```

<a name="determining-the-current-environment"></a>
### 确定当前环境

`APP_ENV`变量命名您的应用程序运行的环境。在您的计算机上将其设置为`local`，在服务器上将其设置为`production`。当`APP_ENV`未设置时，您的应用程序将按`production`运行。

Laravel 在制作上更加细心。例如：

- 会破坏数据的命令，如[`migrate`](migrations.md#running-migrations-in-production)，运行前会要求您确认。
- Laravel [只回答请求](middleware.md#trusting-hosts) 代表您的 `APP_URL` 及其子域中的主机。

您也可以仅在某些环境下[运行计划任务](scheduling.md#additional-constraints)。您的测试始终在`testing`环境中运行。

您可以在应用程序中的任何位置检查环境，例如在处理函数中：

```rust
use laravel::config::app::Environment;

let environment = &laravel::config().app.env;

if environment.is_local() {
    // The environment is local...
}

if matches!(environment, Environment::Local | Environment::Staging) {
    // The environment is either local or staging...
}
```

<a name="config-files"></a>
## 配置文件

环境变量涵盖了大多数设置，但有些需要代码，例如额外的缓存存储或第二个数据库连接。为此，在`src/config/`中写入配置文件。您的应用程序已经包含数据库和CORS的配置文件，因此您也可以编辑它们。

配置文件是一个标记为`#[config::section]`的函数，它接收环境并返回框架的其中一个部分。例如，要为`src/config/database.rs`中的报告数据库添加第二个数据库连接，请从`Database::from_env(env)`开始并注册额外的连接：

```rust
// src/config/database.rs
use laravel::config::database::{ConnectionConfig, Database};
use laravel::config::{self, Env};

#[config::section]
fn database(env: &Env) -> Database {
    let mut database = Database::from_env(env);

    database.add_connection(
        "reporting",
        ConnectionConfig::new(env.get("REPORTING_DATABASE_URL").unwrap_or_default()),
    );

    database
}
```

`Database::from_env`从`DB_CONNECTION`、`DATABASE_URL`、`DB_MAX_CONNECTIONS`读取您的默认连接。 [数据库指南](database.md#configuration)详细介绍了连接。

当你新建一个配置文件时，比如`src/config/cache.rs`，在`src/config/mod.rs`处为其添加`mod`行：

```rust
// src/config/mod.rs
mod cache;
```

<a name="reading-environment-variables"></a>
### 读取环境变量

配置文件通过其`Env`参数读取变量。 `get`方法将变量转换为您要求的类型，例如数字、`bool`或`Driver`。当变量没有设置时，它返回`None`，所以你可以遵循默认值：

```rust
let lifetime: u64 = env.get("SESSION_LIFETIME").unwrap_or(120);
let domain: Option<String> = env.get("SESSION_DOMAIN");
```

<a name="required-variables"></a>
读取应用程序无法运行的变量，例如 API 密钥，用`require`代替：

```rust
let stripe_key: String = env.require("STRIPE_KEY");
```

当缺少必需的变量，或者变量具有无意义的值（例如`APP_DEBUG=maybe`）时，您的应用程序将拒绝启动并列出所有问题：

```text
the environment is invalid:
  - `APP_DEBUG` is set to `maybe`, which is invalid: provided string was not `true` or `false`
  - `STRIPE_KEY` is required, but isn't set
```

<a name="accessing-configuration-values"></a>
### 访问配置值

您可以通过调用`laravel::config()`来读取应用程序中任何位置的配置，例如处理函数、中间件或控制台命令中。框架的每个部分都有自己的部分，例如`app`、`session`或`mail`，每个设置都是其上的一个字段：

```rust
use laravel::prelude::*;

pub async fn show() -> String {
    let config = laravel::config();

    format!("Welcome to {}", config.app.name)
}
```

您为自己的应用程序添加的设置，例如您的 Stripe 键，位于[你自己的部分](#your-own-config-sections)中。您可以按类型读取它们，如处理函数中的`Section<Stripe>`或其他地方的`laravel::config().section::<Stripe>()`。框架的部分也以这种方式工作，因此`Section<App>`为处理函数提供了`app`部分。

[服务提供商](packages.md#service-providers)（用于插入应用程序的包）是例外。它们在您的应用程序启动时运行，在`laravel::config()`可用之前，因此它们从收到的`app`中读取配置。届时配置已完成，因此提供者可以使用它来决定注册什么，例如您只希望在您的计算机上注册的路由：

```rust
use laravel::container::Registrar;
use laravel::foundation::ServiceProvider;

pub struct MailPreviewServiceProvider;

impl ServiceProvider for MailPreviewServiceProvider {
    fn register(&self, app: &mut Registrar) {
        if app.config().app.env.is_local() {
            app.routing().web(|route| {
                route.get("/mail-preview", mail_preview::show);
            });
        }
    }
}
```

<a name="your-own-config-sections"></a>
## 您自己的配置部分

当您的应用程序调用第三方服务（例如 Stripe）时，它需要该服务的密钥，或许还需要其自己的设置，例如等待响应的时间。为这些设置提供您自己的部分：一个派生`Section`的结构，每个字段都命名它读取的环境变量。

您的应用程序的`src/config/services.rs`以 Sentry 部分开头，作为如何定义 Sentry 的示例。它是您的应用程序调用的服务的凭据的方便之家，但您不必使用它。要添加 Stripe，请在 Sentry 旁边添加一个部分：

```rust
// src/config/services.rs
use laravel::config::Section;
use laravel::time::ExactDuration;

#[derive(Clone, Section)]
pub struct Stripe {
    /// Stripe's secret key.
    #[env("STRIPE_KEY", required)]
    pub key: String,

    /// The account to send payouts to, if any.
    #[env("STRIPE_ACCOUNT")]
    pub account: Option<String>,

    /// How long to wait for Stripe before giving up.
    #[env("STRIPE_TIMEOUT", seconds, default = 10)]
    pub timeout: ExactDuration,
}
```

您不需要注册该部分。当你的应用程序启动时，Laravel 会从环境中读取它，并且由于`STRIPE_KEY`是[必填](#required-variables)，没有它你的应用程序将无法启动。

`timeout`字段显示一个节如何读取时间长度。环境变量保存纯文本，因此`seconds`表示`STRIPE_TIMEOUT=30`表示 30 秒。如果没有该变量，超时时间为 10 秒，来自`default = 10`。无论哪种方式，该字段都会包含一个[`ExactDuration`](time.md#lengths-of-time)，您可以直接将其传递到[HTTP客户端](http-client.md)，就像下面的处理函数一样。

每个字段的`#[env(..)]`采用变量名称，后跟以下任意选项：

| 选项 | 手段 | 示例 |
| --- | --- | --- |
| `required` | 如果没有变量，应用程序将无法启动 | `#[env("STRIPE_KEY", required)]` |
| `default = ..` | 未设置变量时使用的值 | `#[env("STRIPE_REGION", default = "us")]`给出`"us"` |
| `seconds`, `minutes` | 该变量是整数秒或分钟 | `#[env("STRIPE_TIMEOUT", seconds)]`读作`STRIPE_TIMEOUT=30`为30秒 |
| `separator = ","` | 该变量是一个列表，在分隔符上拆分，用于`Vec<String>`字段 | `#[env("ADMIN_ROLES", separator = ",")]`读`ADMIN_ROLES=admin,editor`为`["admin", "editor"]` |

要在处理函数中使用您的部分，请将其接受为`Section`参数：

```rust
use laravel::config::Section;
use laravel::http::client;
use laravel::prelude::*;

use crate::config::services::Stripe;

pub async fn store(stripe: Section<Stripe>) -> laravel::Result<Redirect> {
    client::post("https://api.stripe.com/v1/payment_intents")
        .token(&stripe.key)
        .timeout(stripe.timeout)
        .form([("amount", "2000"), ("currency", "usd")])
        .await?;

    Ok(Redirect::back())
}
```

在其他地方，例如在任务或控制台命令中，用`section`从配置中读取它：

```rust
let key = &laravel::config().section::<Stripe>().key;
```

<a name="debug-mode"></a>
## 调试模式

`APP_DEBUG`控制出现问题时用户看到的程度。打开调试模式后，服务器错误会呈现一个详细页面，其中包含错误、错误原因、路由和请求。调试模式还可以在不重新启动的情况下获取对视图的更改。您的应用程序的`.env.example`打开调试模式以进行本地开发。

> [!WARNING]
> 生产时请务必将`APP_DEBUG`设为`false`。调试页面可以向用户显示有关应用程序的敏感详细信息。

<a name="the-base-path"></a>
## 基本路径

您的应用程序将其文件保存在`public`、`storage`和`resources`目录中。要构建其中之一的路径，请使用`app`部分的帮助程序：

```rust
let app = &laravel::config().app;

let invoice = app.storage_path("app/invoices/1234.pdf");
let logo = app.public_path("images/logo.svg");
```

Laravel 在应用程序启动的目录中查找这些目录。如果流程管理器从其他地方启动您的应用程序，请在流程管理器的环境中设置`APP_BASE_PATH`：

```ini
APP_BASE_PATH=/srv/my-app
```

在`.env`中设置`APP_BASE_PATH`不起作用，因为Laravel从应用程序启动的目录中读取`.env`。您可以从应用程序自己的目录启动应用程序，例如使用 systemd 的`WorkingDirectory=`或容器的`WORKDIR`。

<a name="configuration-in-tests"></a>
## 测试中的配置

每个测试都有自己的配置，因此更改一个测试中的设置不会影响另一个测试。测试读取您的`.env`文件（或`.env.testing`，如果存在）并应用`src/testing.rs`中的覆盖。 [测试指南](testing.md#configuring-your-tests)列出了新应用程序开始时的覆盖。

要更改一个测试的变量，请在测试文件中编写一个函数，用`with_env`构建应用程序，然后在测试的属性中命名它：

```rust
use laravel::testing::prelude::*;

fn short_sessions() -> Application {
    app::testing::configure().with_env("SESSION_LIFETIME", "5").create()
}

#[laravel::test(app = short_sessions)]
async fn sessions_expire_after_five_minutes(app: Application) {
    assert_eq!(app.config().session.lifetime, 5.minutes());
}
```

`with_env`仅更改您命名的变量。其他所有设置均保留`.env`和`src/testing.rs`中的值。
