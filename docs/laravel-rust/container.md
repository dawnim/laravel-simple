# 服务容器

- [简介](#introduction)
- [注册服务](#registering-services)
    - [在`src/app.rs`中注册服务](#registering-services-in-app)
    - [每次解析时创建新实例](#building-a-fresh-service-each-time)
    - [取决于其他服务](#depending-on-other-services)
    - [trait 契约](#trait-contracts)
    - [替换服务](#replacing-a-service)
    - [使用属性注册服务](#service-functions)
- [使用服务](#using-services)
    - [在处理函数中](#in-handlers)
    - [其他地方](#anywhere-else)
    - [当应用程序启动时](#when-the-application-boots)
- [单例与共享状态](#services-are-shared)

<a name="introduction"></a>
## 简介

应用中常有一些值适合只构建一次、供各处使用，例如支付服务客户端、税额计算器或从数据库读入的配置缓存。为每个处理函数重新构建这些值会浪费资源，逐层传参也很繁琐。服务容器可以管理这些值。服务只需注册一次，Laravel 会在首次请求时创建实例；之后，按类型请求该服务的处理函数都会得到同一实例。

许多Rust框架将共享数据放在一个应用状态结构体中，例如Axum的`State`，由每个处理函数接收整个状态。Laravel 则逐个注册服务，处理函数只请求自己用到的服务（如`Inject<Stripe>`）；从未被请求的服务不会被构建。

接受`Inject<Stripe>`的处理函数不需要知道API密钥来自哪里或客户端是如何构建的。在测试中，您可以在不更改处理函数的情况下[交换服务](testing.md#swapping-services)模拟。

Laravel 注册了自己的服务，例如数据库、缓存和邮件程序，您可以通过`laravel::mail::to(..)`等帮助程序来访问它们。您将使用该容器来存储应用程序添加的服务。

为保存配置、外部客户端、共享状态或要在测试中交换的[trait 契约](#trait-contracts)的类型保留容器。无状态域逻辑（例如下订单或构建导出）不需要注册为单例的空结构。相反，在模块中编写简单的`pub async fn`函数（例如`src/orders.rs`），并直接从它们调用您的模型、帮助程序（例如`laravel::mail::to(..)`或[`laravel::resolve`](#anywhere-else)）。

<a name="registering-services"></a>
## 注册服务

假设您的应用程序通过 Stripe 向卡收费。客户端需要您的 Stripe 密钥，该密钥是从环境中读取的[配置部分](configuration.md#your-own-config-sections)。该文件定义了客户端及其配置部分：

```rust
// src/services/stripe.rs
use laravel::config::Section;
use laravel::http::client;

#[derive(Clone, Section)]
pub struct StripeConfig {
    #[env("STRIPE_KEY", required)]
    pub key: String,
}

pub struct Stripe {
    key: String,
}

impl Stripe {
    pub fn new(key: &str) -> Self {
        Self { key: key.to_owned() }
    }

    pub async fn charge(&self, cents: u64) -> laravel::Result<()> {
        client::post("https://api.stripe.com/v1/payment_intents")
            .token(&self.key)
            .form([("amount", cents.to_string()), ("currency", "usd".to_owned())])
            .await?;

        Ok(())
    }
}
```

<a name="registering-services-in-app"></a>
### 在`src/app.rs`中注册服务

将`src/app.rs`中的服务注册到`with_services`中。 `singleton`注册一个异步工厂，该工厂在第一次请求服务时运行：

```rust
// src/app.rs
use laravel::Application;
use laravel::foundation::ApplicationBuilder;

use crate::services::stripe::{Stripe, StripeConfig};

pub fn configure() -> ApplicationBuilder {
    Application::configure().with_services(|app| {
        app.singleton(async |app| {
            let key = &app.config().section::<StripeConfig>().key;

            Ok(Stripe::new(key))
        });
    })
}
```

现在任何处理者都可以拿走`Inject<Stripe>`。工厂收到容器后，可能会用`app.config()`读取你的配置。它返回一个`laravel::Result`，所以你可以使用`?`。如果失败，发出请求的代码会收到错误，下一个请求会重试。

当某个服务不需要您的配置或其他服务时，您可以自己构建它并将完成的值注册为`instance`。这个`Pricing`计算器只需要您的税率：

```rust
// src/app.rs
use crate::services::pricing::Pricing;

app.instance(Pricing::new(0.07));
```

然后处理函数取`Inject<Pricing>`，与工厂构建的服务相同。要在每次需要时构建新服务，请使用`bind`，如[每次解析时创建新实例](#building-a-fresh-service-each-time)所述。

> [!NOTE]
> 注册服务类型本身（例如`Stripe`）。容器已经负责共享实例，无须注册成`Arc<Stripe>`：`Inject<Stripe>`会按`Stripe`类型查找服务。只在[依赖其他服务](#depending-on-other-services)的服务字段上保留`Arc<T>`。

<a name="building-a-fresh-service-each-time"></a>
### 每次解析时创建新实例

`singleton`构建一项服务并与每个请求共享它，这适合支付客户端或任何其他对每个请求都相同的服务。当服务需要当前请求中的某些内容时，例如租户或登录用户，请改为使用`bind`进行注册。每当有东西请求服务时，它的工厂都会在请求的请求内运行，因此它可以读取该请求的[上下文值](context.md#adding-to-the-context)。这个`TenantReports`服务是为当前请求所属的租户构建的：

```rust
// src/app.rs
use laravel::context;

use crate::services::reports::TenantReports;

app.bind(async |_app| {
    let tenant: Option<String> = context::get("tenant");

    Ok(TenantReports::new(tenant))
});
```

对于[trait 契约](#trait-contracts)，请使用`bind_as`。若要在服务定义处注册每次解析时新建实例的服务，可使用[`#[bind]`属性](#service-functions)，无须在`src/app.rs`中注册。

<a name="depending-on-other-services"></a>
### 依赖其他服务

服务常常需要其他服务。例如，结帐需要 Stripe 来付款。将其他服务保留在`Arc<T>`字段中：

```rust
// src/services/checkout.rs
use std::sync::Arc;

use crate::services::stripe::Stripe;

pub struct Checkout {
    stripe: Arc<Stripe>,
}

impl Checkout {
    pub fn new(stripe: Arc<Stripe>) -> Self {
        Self { stripe }
    }

    pub async fn pay(&self, cents: u64) -> laravel::Result<()> {
        self.stripe.charge(cents).await
    }
}
```

在工厂中，从容器中解析其他服务。 `resolve`将其返回为`Arc<T>`，准备保存在字段中：

```rust
// src/app.rs
app.singleton(async |app| {
    let stripe = app.resolve::<Stripe>().await?;

    Ok(Checkout::new(stripe))
});
```

`Checkout`与每个接受`Inject<Stripe>`的处理者共享相同的`Stripe`。

<a name="trait-contracts"></a>
### trait 契约

有时您希望代码使用服务而不命名其实现。假设您的应用程序通过地理编码器查找地址。它现在使用 Mapbox，但稍后您可能会转向 Google Maps。根据trait契约注册地理编码器，您的处理函数会要求`Inject<dyn Geocoder>`。切换到 Google Maps后，会更改一项注册，并且不会更改任何处理函数。

Rust无法通过`dyn Trait`调用`async fn`trait方法，因此将`async-trait`箱添加到`Cargo.toml`中，并将`#[async_trait]`放在trait和每个实现上：

```toml
[dependencies]
async-trait = "0.1"
```

定义合约：

```rust
// src/services/geocoder.rs
use async_trait::async_trait;

pub struct Coordinates {
    pub latitude: f64,
    pub longitude: f64,
}

#[async_trait]
pub trait Geocoder: Send + Sync {
    async fn locate(&self, address: &str) -> laravel::Result<Coordinates>;
}
```

然后为 Mapbox 实现它：

```rust
// src/services/mapbox.rs
use async_trait::async_trait;
use laravel::config::Section;

use crate::services::geocoder::{Coordinates, Geocoder};

#[derive(Clone, Section)]
pub struct MapboxConfig {
    #[env("MAPBOX_TOKEN", required)]
    pub token: String,
}

pub struct Mapbox {
    token: String,
}

impl Mapbox {
    pub fn new(token: &str) -> Self {
        Self { token: token.to_owned() }
    }
}

#[async_trait]
impl Geocoder for Mapbox {
    async fn locate(&self, address: &str) -> laravel::Result<Coordinates> {
        // Fetch the address's coordinates from Mapbox's API...
    }
}
```

注册为`singleton_as`，其工厂返回服务为`Arc<dyn Geocoder>`：

```rust
// src/app.rs
use std::sync::Arc;

use crate::services::geocoder::Geocoder;
use crate::services::mapbox::{Mapbox, MapboxConfig};

app.singleton_as(async |app| {
    let token = &app.config().section::<MapboxConfig>().token;

    Ok(Arc::new(Mapbox::new(token)) as Arc<dyn Geocoder>)
});
```

现在，您的处理函数可以请求契约而不是 Mapbox 本身。这个在不知道哪个服务回答的情况下查找地址：

```rust
use laravel::prelude::*;

use crate::services::geocoder::Geocoder;

pub async fn show(geocoder: Inject<dyn Geocoder>) -> laravel::Result<String> {
    let place = geocoder.locate("1600 Pennsylvania Ave NW, Washington, DC").await?;

    Ok(format!("{}, {}", place.latitude, place.longitude))
}
```

要转移到 Google Maps，请为`GoogleMaps`服务实施`Geocoder`并更改注册。处理函数保持原样。如果您还注册`Mapbox`本身，请单独注册合约：容器永远不会自行绑定结构体的trait。对于您已经建立的值，请使用`instance_as`。

契约也使您的测试变得更简单。在测试中，您可以换入返回固定坐标的假地理编码器，因此您的测试永远不会调用 Mapbox，并且 Mapbox 不需要自己的仅测试代码。测试指南的[交换服务](testing.md#swapping-services)部分显示了如何操作，`swap_as`部分则显示了如何进行。

<a name="replacing-a-service"></a>
### 替换服务

再次注册相同类型将替换先前的注册。您的应用程序的服务在每个包之后注册，因此您可以用您自己的服务替换包的服务，例如计费包中的`Stripe`客户端：

```rust
// src/app.rs
Application::configure().with_services(|app| {
    app.instance(Stripe::new("sk_test_..."));
})
```

<a name="service-functions"></a>
### 使用属性注册服务

您在`src/app.rs`中注册的每个服务都会向该文件添加另一个工厂，因此它可能会很长。 `#[singleton]`和`#[bind]`属性允许您在其代码旁边注册服务。用`#[singleton]`标记一个异步函数，它就成为它返回的服务的工厂。该函数将服务所需的内容作为参数，与处理函数的方式相同：配置部分为`Section<T>`，其他服务为`Inject<T>`。

该函数注册相同的`Stripe`服务，从`src/services/stripe.rs`开始：

```rust
// src/services/stripe.rs
use laravel::container::singleton;

#[singleton]
async fn stripe(config: Section<StripeConfig>) -> laravel::Result<Stripe> {
    Ok(Stripe::new(&config.key))
}
```

如果需要[每次都建立一个新的服务](#building-a-fresh-service-each-time)，请使用`#[bind]`来代替：

```rust
// src/services/reports.rs
use laravel::container::bind;

#[bind]
async fn tenant_reports() -> laravel::Result<TenantReports> {
    Ok(TenantReports::new(laravel::context::get("tenant")))
}
```

Laravel 自己找到这些服务，所以你不用在`src/app.rs`中注册它们。它们可以存在于任何模块中，只要该模块被声明即可，例如`src/lib.rs`中的`pub mod services;`。 Rust只编译已声明的模块，因此 Laravel 永远不会在您未声明的文件中看到服务。

要将服务也注册到[trait 契约](#trait-contracts)下，请将契约命名为`as`。该函数从该部分注册 Mapbox 地理编码器，代替`src/app.rs`中的`singleton_as`调用：

```rust
// src/services/mapbox.rs
use laravel::container::singleton;

#[singleton(as = dyn Geocoder)]
async fn mapbox(config: Section<MapboxConfig>) -> laravel::Result<Mapbox> {
    Ok(Mapbox::new(&config.token))
}
```

采用`Inject<dyn Geocoder>`的处理函数和采用`Inject<Mapbox>`的处理函数现在共享同一个实例。

<a name="using-services"></a>
## 使用服务

<a name="in-handlers"></a>
### 在处理函数中

处理函数采用`Inject<T>`参数，该参数取消对服务的引用：

```rust
use laravel::prelude::*;

use crate::services::stripe::Stripe;

pub async fn store(stripe: Inject<Stripe>) -> laravel::Result<Redirect> {
    stripe.charge(2_000).await?;

    Ok(Redirect::back())
}
```

[中间件功能](middleware.md#middleware-arguments)、[任务](queues.md)、[听众](events.md)、[控制台命令](console.md)同样将服务作为`Inject<T>`参数。

<a name="anywhere-else"></a>
### 其他地方

没有处理函数参数的代码，例如计划任务或给[`once`](context.md#memoizing-with-once)的闭包，可以调用`laravel::resolve`。解决可能会构建服务，所以`.await`它：

```rust
use crate::services::stripe::Stripe;

pub async fn charge_monthly_fee() -> laravel::Result<()> {
    let stripe = laravel::resolve::<Stripe>().await?;

    stripe.charge(1_000).await
}
```

`laravel::resolve`适用于应用程序运行的任何地方：请求、命令、任务、启动钩子和测试。

<a name="when-the-application-boots"></a>
### 当应用程序启动时

Laravel 在第一次使用每个服务时构建每个服务，而不是在应用程序启动时构建。如果工厂发生故障，例如当其服务器关闭时，需要该服务的第一个请求就会失败。要在启动时构建服务，请在`src/app.rs`中的`booted`回调中解析它。在每个包的提供程序启动后，回调运行一次，并且其中的错误会阻止应用程序启动：

```rust
// src/app.rs
use laravel::Application;

use crate::services::stripe::Stripe;

Application::configure().booted(async |app| {
    app.resolve::<Stripe>().await?;

    Ok(())
})
```

<a name="services-are-shared"></a>
## 单例与共享状态

只要您的应用程序运行，单例就会为每个请求提供服务，并且`Inject<T>`为每个请求提供对其的共享引用，就像`Arc`一样。因此，服务的字段保存每个请求共享的内容，而不是单个请求的任何内容。将当前用户和其他每个请求的值传递给其方法：

```rust
// src/services/checkout.rs
use std::sync::Arc;
use std::sync::atomic::{AtomicU64, Ordering};

use crate::models::User;
use crate::services::stripe::Stripe;

pub struct Checkout {
    stripe: Arc<Stripe>,
    orders: AtomicU64,
}

impl Checkout {
    pub fn new(stripe: Arc<Stripe>) -> Self {
        Self { stripe, orders: AtomicU64::new(0) }
    }

    pub async fn pay(&self, user: &User, cents: u64) -> laravel::Result<()> {
        self.stripe.charge(cents).await?;
        self.orders.fetch_add(1, Ordering::Relaxed);

        tracing::info!(user.id = user.id, cents, "Checkout complete");

        Ok(())
    }
}
```

处理函数传入登录用户，因此同时结帐的两个客户永远不会看到彼此的详细信息：

```rust
use laravel::prelude::*;

use crate::models::User;
use crate::services::checkout::Checkout;

pub async fn store(
    user: Authenticated<User>,
    checkout: Inject<Checkout>,
) -> laravel::Result<Redirect> {
    checkout.pay(&user, 2_000).await?;

    Ok(Redirect::back())
}
```

`orders` 计算服务在所有请求中接受的每个订单。 `pay`只有`&self`，所以计数是`AtomicU64`，它可以通过共享引用进行更新。对于服务在运行时更改的其他数据，请使用`Mutex`，就像处理线程之间共享的任何值一样。

> [!NOTE]
> 若处理函数持有标准库的`Mutex`锁跨越`.await`，代码无法编译，错误会指向路由并提示“此函数无法处理请求”。给处理函数加上[`#[laravel::routing::debug_handler]`](handlers.md#when-a-function-cant-handle-requests)，编译器便会指出具体是哪把锁。在`.await`之前释放锁；确实需要跨等待点持锁时，可使用`tokio::sync::Mutex`。
