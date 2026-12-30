# 页面元数据

- [简介](#introduction)
- [渲染头部](#rendering-the-head)
    - [在视图中](#in-views)
    - [在Inertia页面中](#in-inertia-pages)
- [设置默认值](#setting-defaults)
    - [标题](#titles)
    - [错误页面](#error-pages)
- [路由元数据](#metadata-for-routes)
- [页面的元数据](#metadata-for-a-page)
    - [图层如何组合](#how-layers-combine)
- [Open Graph 与 Twitter](#open-graph-and-twitter)
- [图标、提示和其他标签](#icons-hints-and-other-tags)
- [结构化数据](#structured-data)
- [测试头部](#testing-the-head)

<a name="introduction"></a>
## 简介

当有人在搜索结果中发现您的一款产品或在聊天中分享链接时，标题、描述和预览图像来自文档的`<head>`。由于搜索爬虫和链接预览会在执行任何 JavaScript 之前读取初始 HTML 响应，因此需要在服务器上呈现这些标签。 `laravel::head`在服务器上为[视图](views.md)和[Inertia](inertia.md)页构建文档页面元数据。

您用`Head`值描述元数据。您的应用程序设置全局默认值，路由可以添加静态元数据，并且处理函数在返回响应之前合并特定于请求的元数据。例如，此处理函数从其模型字段设置产品的标题和描述：

```rust
use laravel::head::{self, Head};
use laravel::prelude::*;
use laravel::view::View;

use crate::models::Product;

pub async fn show(product: Product) -> laravel::Result<View> {
    head::merge(Head::new().title(&product.name).description(&product.summary));

    Ok(view("products.show", data! { product }))
}
```

<a name="rendering-the-head"></a>
## 渲染头部

新应用程序已经在Inertia的根视图中渲染头部元数据。如果您为服务器渲染视图创建布局，也请在其中包含头助手。

<a name="in-views"></a>
### 在视图中

在布局的`<head>`内调用`head()`，就在`charset`和`viewport`等静态标签之后：

```html
<!-- resources/views/layouts/app.html -->

<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    {{ head() }}
</head>
```

由于头部与视图并排渲染，因此在处理函数返回之前调用`head::merge`。在`{{ head() }}`和[`vite(..)`](templates.md#assets-with-vite)之后加载样式表和脚本。

<a name="in-inertia-pages"></a>
### 在Inertia页面中

Inertia的[根视图](inertia.md#the-root-view)将头部渲染为`{{ inertia_head }}`而不是`head()`。 Laravel 还在`head`属性中包含页面的标签，因此当用户在页面之间导航时，Inertia的客户端会更新文档头。新的应用程序通过`resources/js/app.tsx`中的`serverHead`选项启用此功能：

```ts
createInertiaApp({
    serverHead: true,
    // ...
});
```

省略Inertia的客户端`title`回调，因为Laravel已经在服务器上应用了你的[标题模板](#titles)。用`head::merge`设置标题、描述和社交标签，并为服务器不渲染的标签保留Inertia的`<Head>`组件（如果两者都设置`<title>`，则客户端在填充后覆盖标题，而爬虫仍然看到服务器的标题）。

[部分重新加载](inertia.md#lazy-deferred-and-other-props)，例如`router.reload({ only: ['reviews'] })`，省略`head`属性，因此页面保留其现有的头标签，同时刷新其他属性。

<a name="setting-defaults"></a>
## 设置默认值

Laravel 开箱即用地将您的应用程序名称附加到每个页面标题，例如`About · Laravel`。大多数应用程序还希望每个页面上都有默认描述、规范 URL 和社交标签。在`src/app.rs`中的`with_head`内配置默认值：

```rust
use laravel::head::{Head, OgType, TwitterCard};
use laravel::prelude::*;

Application::configure()
    .with_head(|head, config| {
        head.defaults(
            Head::new()
                .description("Build something great.")
                .canonical()
                .og_type(OgType::Website)
                .og_site_name(&config.app.name)
                .twitter_card(TwitterCard::SummaryLargeImage),
        );
    })
```

`canonical()`为当前URL输出一个`<link rel="canonical">`标签，不带查询字符串，因此`/products?utm_source=news`和`/products`共享一个规范URL。要保留特定的查询参数（例如分页），请使用`canonical_with_query(["page"])`。要完全指向不同的 URL，请使用`canonical_url("/products/1")`。

<a name="titles"></a>
### 标题

页面标题通过标题模板进行格式化，其中`%s`被页面标题替换。默认情况下，模板是`%s · {app name}`，所以`title("About")`渲染`About · Laravel`。没有标题的页面单独呈现您的应用程序名称，而全局默认设置中的`title(...)`设置将按照没有模板的情况进行呈现。

如需全局或路由组（如管理区域）自定义模板，请调用`title_template`。要在单个页面上绕过模板，请使用`exact_title`：

```rust
Head::new().title_template("%s | Laravel News")

Head::new().exact_title("Laravel | The Rust Web Framework")
```

<a name="error-pages"></a>
### 错误页面

默认情况下，每个错误页面都使用其 HTTP 状态原因作为标题，例如`Not Found · Laravel`。由于搜索引擎不应索引错误页面（并且`404`页面受益于更清晰的描述），因此在`with_head`内配置错误元数据，对所有错误页面使用`errors`，对特定状态代码使用`error`：

```rust
use laravel::head::{Head, Robots};
use laravel::prelude::*;

Application::configure()
    .with_head(|head, _| {
        head.errors(Head::new().robots([Robots::NoIndex, Robots::Follow]));

        head.error(
            404,
            Head::new().description("The page you are looking for could not be found."),
        );
    })
```

错误元数据会覆盖任何路由或处理函数元数据，并适用于[错误视图](errors.md#error-pages)、[Inertia 错误页面](inertia.md#error-pages)和自定义[渲染器](errors.md#rendering-errors)。错误页面会忽略规范链接，除非您的错误元数据明确设置了链接。

<a name="metadata-for-routes"></a>
## 路由元数据

当页面的元数据是静态的时，例如联系人页面的标题或整个管理区域的`robots`规则，请使用`with_head`将`Head`直接附加到路由，路由组或资源路由：

```rust
use laravel::head::{Head, Robots};
use laravel::prelude::*;

pub fn routes(route: &mut Router) {
    route
        .view("/contact", "contact")
        .with_head(Head::new().title("Contact Us").description("Get in touch."));

    route
        .with_head(Head::new().robots(Robots::None))
        .prefix("/admin")
        .group(|route| {
            route
                .get("/dashboard", admin::dashboard)
                .with_head(Head::new().title("Dashboard"));
        });
}
```

当嵌套组或路由设置相同标签时，Laravel 使用最具体的值：路由的元数据覆盖其组的元数据，内部组的元数据覆盖外部组的元数据。

<a name="metadata-for-a-page"></a>
## 页面的元数据

大多数元数据取决于当前请求，例如特定产品的名称和照片。在响应呈现之前，在处理函数或中间件中调用`head::merge`。您可以在请求期间多次调用`head::merge`，稍后的调用会覆盖之前的调用。

例如，此处理函数从其`image_url`和`image_alt`列设置产品的 Open Graph 图像，并对搜索引擎隐藏未发布的草稿：

```rust
use laravel::head::{self, Head, OgImage, OgType};
use laravel::prelude::*;
use laravel::view::View;

use crate::models::Product;

pub async fn show(product: Product) -> laravel::Result<View> {
    head::merge(
        Head::new()
            .title(&product.name)
            .og_type(OgType::Website)
            .og_image(
                OgImage::new(&product.image_url)
                    .alt(&product.image_alt)
                    .size(1200, 630),
            ),
    );

    if product.published_at.is_none() {
        head::merge(Head::new().hidden_from_robots());
    }

    Ok(view("products.show", data! { product }))
}
```

因为`head::merge`接受任何实现`Into<Head>`的东西，所以您可以在模型旁边实现`From<&Product> for Head`，并直接在处理函数中传递对模型的引用：

```rust
use laravel::head::Head;

impl From<&Product> for Head {
    fn from(product: &Product) -> Self {
        Head::new().title(&product.name).description(&product.summary)
    }
}
```

```rust
pub async fn show(product: Product) -> laravel::Result<View> {
    head::merge(&product);

    Ok(view("products.show", data! { product }))
}
```

<a name="how-layers-combine"></a>
### 图层如何组合

Laravel 合并来自五层的元数据，从最低优先级到最高优先级：

1. 您的应用程序的名称，用作后备标题。
2. 全局默认值在`src/app.rs`中注册为`head.defaults(...)`。
3. 附加到路由组的元数据，然后是直接附加到路由的元数据。
4. 在请求期间按呼叫顺序进行的每个`head::merge(...)`呼叫。
5. 错误响应时，以 HTTP 状态原因为标题，后跟`head.errors(...)`和`head.error(status, ...)`。

对于单值标签，例如`title`或`description`，最高层优先，而较低层保留其其他标签（因此，当处理函数仅设置标题时，路由的描述保持不变）。可重复的标签（例如替代语言）将被组合，除非更高层再次定义相同的条目。页面的Open Graph图像、视频或音频文件会替换全局默认值中的图像、视频或音频文件，因此产品的照片不会与网站的默认社交图像一起呈现。

<a name="open-graph-and-twitter"></a>
## Open Graph 与 Twitter

当有人在社交媒体或聊天应用程序中共享链接时，链接预览会读取页面的Open Graph和 Twitter 卡标签。用[之前配置的全局默认值](#setting-defaults)，在`/products/1`处理函数中调用`head::merge`：

```rust
use laravel::head::{self, Head, OgImage};

head::merge(
    Head::new()
        .title("Trail Running Shoes")
        .description("Lightweight waterproof shoes built for mountain trails.")
        .og_image(OgImage::new("/images/shoes.jpg").alt("Trail Running Shoes")),
);
```

在文档的`<head>`中产生以下标签：

```html
<title>Trail Running Shoes · Laravel</title>
<meta name="description" content="Lightweight waterproof shoes built for mountain trails.">
<link rel="canonical" href="https://example.com/products/1">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Laravel">
<meta property="og:title" content="Trail Running Shoes · Laravel">
<meta property="og:description" content="Lightweight waterproof shoes built for mountain trails.">
<meta property="og:image" content="https://example.com/images/shoes.jpg">
<meta property="og:image:alt" content="Trail Running Shoes">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="Trail Running Shoes · Laravel">
<meta name="twitter:description" content="Lightweight waterproof shoes built for mountain trails.">
<meta name="twitter:image" content="https://example.com/images/shoes.jpg">
<meta name="twitter:image:alt" content="Trail Running Shoes">
```

一旦页面具有任何Open Graph标签，`og:title`和`og:description`将自动回退到页面的标题和描述。同样，一旦页面具有 Twitter 标签（例如默认卡），Twitter 标签就会回退到Open Graph值。您使用`og_title`、`og_description`、`twitter_title`、`twitter_description`或`twitter_image`显式设置的任何值始终优先于这些备用值。

相对图像路径（例如`/images/shoes.jpg`）会自动扩展为绝对 URL，因为社交爬虫需要完整 URL。

<a name="icons-hints-and-other-tags"></a>
## 图标、提示和其他标签

浏览器还读取`<head>`来获取网站图标、主题颜色、资源预加载以及 RSS 或 Atom 提要。大多数应用程序在`with_head`内的`head.defaults(...)`中配置一次：

```rust
use laravel::head::{Feed, Head, Icon, ImageType, Link, Media, Preload};

head.defaults(
    Head::new()
        .theme_color("#ffffff")
        .theme_color_for(Media::Dark, "#111827")
        .icon(Icon::new("/favicon.svg").mime(ImageType::Svg))
        .apple_touch_icon(Icon::new("/apple-touch-icon.png").sizes("180x180"))
        .manifest("/site.webmanifest")
        .preconnect("https://fonts.bunny.net")
        .preload("/fonts/inter.woff2", Preload::Font)
        .alternate("fr", "https://example.com/fr/about")
        .feed(Feed::atom("/feed.atom").title("Laravel Atom"))
        .meta("format-detection", "telephone=no")
        .link(
            Link::new("search", "/opensearch.xml")
                .attr("type", "application/opensearchdescription+xml"),
        ),
);
```

对于任何没有专用辅助方法的标签，请使用`meta`或`link`，如最后两行所示。

在分页页面上，将分页器传递给`paginated`。它将分页器的页面参数（例如`page`或`cursor`）保留在规范URL中，并在存在相邻页面时发出`<link rel="prev">`和`<link rel="next">`标签：

```rust
use laravel::head::{self, Head};
use laravel::prelude::*;
use laravel::view::View;

use crate::models::Product;

pub async fn index() -> laravel::Result<View> {
    let products = Product::query().order_by(Product::id).paginate(15).await?;

    head::merge(Head::new().paginated(&products));

    Ok(view("products.index", data! { products }))
}
```

如果您不使用分页器而手动建立分页链接，则直接设置`canonical_with_query(["page"])`、`prev_page`、`next_page`。

<a name="structured-data"></a>
## 结构化数据

搜索引擎读取 JSON-LD 结构化数据以显示丰富的结果，例如搜索列表旁边的产品价格和库存状态。在`Head`上调用`schema`来发出 JSON-LD 脚本。 `laravel::head::schema`模块包括`Article`、`BlogPosting`、`Product`、`Offer`、`Brand`、`Breadcrumbs`、`Faq`、`Organization`、`Person`、`WebPage`和`WebSite`的构建器：

```rust
use laravel::head::schema::{Availability, Breadcrumbs, Offer, Product};
use laravel::head::{self, Head};

head::merge(
    Head::new()
        .schema(
            Product::new().name("Running shoes").offers(
                Offer::new()
                    .price(49.99)
                    .currency("USD")
                    .availability(Availability::InStock),
            ),
        )
        .schema(
            Breadcrumbs::new()
                .item("Home", "https://example.com")
                .item("Shop", "https://example.com/shop"),
        ),
);
```

对于任何其他 schema.org 类型，使用`Thing`动态构建它，例如`Thing::new("Recipe").set("name", "Pancakes")`。如果您在应用程序中重复使用自定义架构类型，请为`Serialize`结构实现`Schema`：

```rust
use laravel::head::schema::Schema;

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
struct JobPosting {
    title: String,
}

impl Schema for JobPosting {
    fn schema_type(&self) -> &str {
        "JobPosting"
    }
}
```

省略空字段而不是传递空字符串或`None`。在[调试模式](configuration.md#debug-mode)中，包含空值的模式无法渲染并报告有问题的字段路径；在生产中，Laravel 会记录警告并忽略模式。

<a name="testing-the-head"></a>
## 测试头部

在您的[HTTP 测试](testing.md#making-requests)中，在响应上调用`assert_head()`来检查 HTML 视图的`<head>`或具有相同断言的Inertia页面的`head`属性：

```rust
use laravel::testing::prelude::*;

#[laravel::test]
async fn product_pages_have_social_tags(app: Application) {
    app.get("/products/1")
        .await
        .assert_head()
        .title("Trail Running Shoes · Laravel")
        .meta("og:title", "Trail Running Shoes · Laravel")
        .link("canonical", "http://localhost/products/1")
        .schema("Product")
        .missing("robots");
}
```

| 断言 | 它检查什么 |
| --- | --- |
| `title(text)` | 头部包含一个带有给定文本的`<title>`。 |
| `meta(name, content)` | 具有给定`name`或`property`的`<meta>`标签具有预期内容。 |
| `link(rel, href)` | `<link>`标签具有给定的`rel`和URL。 |
| `schema(type)` | 一个 JSON-LD 模式具有给定的`@type`，例如`Product`。 |
| `has(key)`, `missing(key)` | 与该键匹配的标签存在或不存在（例如`robots`、`og:title`或`canonical`）。 |

要验证[部分重新加载](inertia.md#testing-partial-reloads)是否省略`head`属性，请重新加载页面并断言`missing("head")`：

```rust
#[laravel::test]
async fn reviews_reload_without_the_head(app: Application) {
    app.get("/products/1")
        .await
        .assert_inertia()
        .reload_only(&["reviews"])
        .await
        .missing("head");
}
```
