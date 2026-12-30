# Head

- [简介](#introduction)
- [安装](#installation)
- [快速入门](#quickstart)
- [分辨率优先级](#resolution-precedence)
- [定义元数据](#defining-metadata)
    - [默认值](#defaults)
    - [路由元数据](#route-metadata)
    - [运行时元数据](#runtime-metadata)
    - [错误页面](#error-pages)
- [打开图](#open-graph)
    - [X / Twitter 卡](#twitter-cards)
- [主题颜色](#theme-colors)
- [应用程序元数据和图标](#app-metadata-and-icons)
- [渐进式网络应用程序](#progressive-web-apps)
- [性能与发现](#performance-and-discovery)
- [自定义标签](#custom-tags)
- [模式](#schemas)
    - [面包屑](#breadcrumbs)
    - [常见问题解答](#faqs)
    - [自定义模式](#custom-schemas)
- [渲染](#rendering)
    - [Blade](#blade)
    - [Livewire](#livewire)
    - [Inertia](#inertia)

<a name="introduction"></a>
## 简介

[Laravel 头](https://github.com/laravel/head)提供了一个链式 API，用于管理应用程序的文档`<head>`元素，包括标题和元标签、开放图元数据、规范 URL、机器人指令、性能提示和结构化数据。与Blade、Livewire、Inertia配合使用。

<a name="installation"></a>
## 安装

您可以使用Composer包管理器安装LaravelHead：

```shell
composer require laravel/head
```

<a name="quickstart"></a>
## 快速入门

在服务提供商中注册站点范围的默认值：

```php
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::defaults(fn (HeadBuilder $head) => $head
    ->title('Laravel', suffix: ' - Laravel')
    ->description('Build something great.'));
```

在运行时设置页面特定的元数据：

```php
Head::title($post->title)
    ->description($post->description);
```

在布局中渲染已解析的标签：

```blade
<head>
    @head
</head>
```

<a name="resolution-precedence"></a>
## 分辨率优先级

页面元数据从五层解析，从最低优先级到最高优先级列出：

1. 页面默认值
2. 路由组元数据
3. 路由元数据
4. 运行时元数据
5. 错误元数据

较高层逐个字段替换较低层。例如，运行时标题替换路由标题而不替换路由描述。以下部分描述如何在每一层设置元数据。有关渲染Blade、Livewire和Inertia中解析的元数据的信息，请参见[渲染](#rendering)。

<a name="defining-metadata"></a>
## 定义元数据

Laravel Head 允许您使用站点范围的默认值、路由元数据、运行时调用和错误页面定义来定义元数据。

<a name="defaults"></a>
### 默认值

服务提供商中的注册页面默认值：

```php
use Laravel\Head\Enums\OgType;
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::defaults(function (HeadBuilder $head) {
    $head
        ->title('Laravel', suffix: ' - Laravel')
        ->description('Build something great.')
        ->canonical()
        ->og(siteName: 'Laravel', type: OgType::Website)
        ->searchableByRobots()
        ->preconnect('https://fonts.example.com');
});
```

默认值是优先级最低的页面元数据层。如果没有路由、运行时或错误元数据设置标题，则`Laravel`按原样渲染。当更高层设置页面标题时，会应用继承的后缀，因此`Head::title('About')`呈现`About - Laravel`。对于应忽略继承的前缀或后缀的标题，请传递`exact: true`。

调用`Head::canonical()`会使用当前请求 URL 呈现规范 URL。要设置显式 URL，请传递一个字符串，例如`Head::canonical('/about')`。规范URL默认标准化为`https`；通过`forceHttps: false`保存请求方案。

机器人指令可以作为原始字符串、`RobotsRule`枚举案例或混合这两种形式的列表传递。列表呈现为逗号分隔的指令，因此`Head::robots([RobotsRule::NoIndex, RobotsRule::NoFollow])`呈现`noindex, nofollow`。

为了方便起见，`searchableByRobots`方法渲染`all`，而`hiddenFromRobots`方法渲染`none`。

<a name="route-metadata"></a>
### 路由元数据

您可以直接在路由上定义元数据，这对于提前知道元数据的半静态页面特别有用。

<a name="routes-and-groups"></a>
#### 路由和团体

```php
Route::view('/contact', 'contact')
    ->name('contact')
    ->withHead(
        title: 'Contact Us',
        description: 'Get in touch.',
    );
```

共享路由元数据可以应用于链中任何位置的组：

```php
Route::withHead(robots: 'noindex, nofollow')
    ->prefix('admin')
    ->name('admin.')
    ->group(function () {
        Route::get('/dashboard', DashboardController::class)
            ->name('dashboard')
            ->withHead(title: 'Dashboard');
    });
```

您还可以定义资源和单例路由的元数据：

```php
Route::resource('posts', PostController::class)->withHead(
    robots: 'index, follow',
);

Route::singleton('profile', ProfileController::class)->withHead(
    title: 'Your Profile',
);
```

`withHead`方法通过Laravel的原生路由元数据API存储普通数组。它相当于使用嵌套在`head`键下的属性调用`metadata`方法，因此元数据仍然与缓存的路由兼容。

命名参数有意限制为LaravelHead 的内置路由属性，以便编辑器和静态分析可以捕获拼写错误的名称。自定义标签构建器注册的路由属性可以通过`extensions`传递：

```php
Route::get('/article', ArticleController::class)->withHead(
    title: 'Article',
    extensions: ['readingTime' => 4],
);
```

<a name="supported-properties"></a>
#### 支持的属性

支持的路由属性映射到与连贯构建器方法相同的名称：

| 类别 | 属性 |
| --- | --- |
| 文件 | `title`, `description`, `canonical`, `robots` |
| 应用程序元数据 | `themeColor`, `applicationName`, `colorScheme`, `referrer`, `viewport`, `appleWebAppTitle`, `webAppCapable`, `appleWebAppStatusBarStyle` |
| 社交 | `og`, `ogImage`, `ogVideo`, `ogAudio`, `twitter`, `twitterImage` |
| 性能 | `preload`, `prefetch`, `preconnect`, `dnsPrefetch` |
| 发现 | `alternates`, `feed`, `icon`, `favicon`, `appleTouchIcon`, `appleTouchStartupImage`, `maskIcon`, `manifest` |
| 结构化数据 | `schema` |
| 自定义标签 | `meta`, `link` |

嵌套选项名称使用与 Fluent API 相同的`camelCase`命名，例如`forceHttps`、`siteName`和`secureUrl`。

可重复的属性，例如`ogImage`、`preload`、`feed`、`schema`、`icon`和`appleTouchStartupImage`，接受单个值或列表。

<a name="runtime-metadata"></a>
### 运行时元数据

当一个值在请求到达之前未知时，例如正在查看的帖子的标题，您可以在运行时设置它：

```php
use Laravel\Head\Facades\Head;

public function __invoke(Post $post): Response
{
    Head::title($post->title);

    // ...
}
```

通过`Head`门面进行的运行时调用会覆盖依赖于请求的数据的路由元数据。控制器和操作是进行这些调用的最常见位置：

```php
use App\Models\Post;
use Laravel\Head\Facades\Head;

public function show(Post $post)
{
    Head::title($post->title)
        ->description($post->description);

    return view('posts.show', ['post' => $post]);
}
```

多个运行时调用按其运行顺序合并。对于标题、描述、规范 URL 和机器人指令等单值字段，后面的调用优先。可重复字段保留多个条目，但再次添加相同的键会更新较早的条目。对于`ogImage`方法来说，URL是关键：

```php
Head::ogImage('/images/cover.jpg', alt: 'Draft cover')
    ->ogImage('/images/gallery.jpg', alt: 'Gallery image')
    ->ogImage('/images/cover.jpg', alt: 'Final cover', width: 1200, height: 630);
```

```html
<meta property="og:image" content="/images/cover.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="Final cover">
<meta property="og:image" content="/images/gallery.jpg">
<meta property="og:image:alt" content="Gallery image">
```

从默认值继承的 Open Graph 媒体可作为后备。当路由、运行时或错误元数据定义其自己的相同类型媒体时，默认媒体将被替换而不是合并，因此页面的`og:image`优先于站点范围的默认图像。

您可以使用`when`和`unless`方法流畅地定义条件元数据：

```php
Head::title($post->title)
    ->when($post->isDraft(), fn ($head) => $head->hiddenFromRobots());
```

<a name="error-pages"></a>
### 错误页面

通常，您应该在应用程序的`AppServiceProvider`类的`boot`方法中注册错误元数据：

```php
use Laravel\Head\ErrorPages;
use Laravel\Head\Facades\Head;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Head::errors(function (ErrorPages $errors) {
        $errors->defaults(robots: 'noindex, follow');

        $errors->status(
            404,
            title: 'Page Not Found',
            description: 'The page you are looking for could not be found.',
        );
    });
}
```

`defaults`和`status`方法也接受`Head::defaults()`使用的相同的流畅构建器回调：

```php
use Laravel\Head\ErrorPages;
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::errors(function (ErrorPages $errors) {
    $errors->status(404, fn (HeadBuilder $head) => $head
        ->title('Page Not Found')
        ->description('The page you are looking for could not be found.'));
});
```

当针对已注册的错误状态呈现响应时，该元数据优先于所有其他层。

Laravel在渲染错误视图或执行响应阶段钩子（例如Inertia的`handleExceptionsUsing()`方法）时自动检测响应状态。如果您在`$exceptions->render()`回调中渲染错误响应，请在渲染之前调用`Head::status(404)`，以便应用错误元数据。

<a name="open-graph"></a>
## 打开图

您可以使用`og`方法设置Open Graph属性。可以使用顶级方法添加可重复媒体，该方法直接接受命名参数：

```php
use Laravel\Head\Enums\ImageType;
use Laravel\Head\Enums\OgType;

Head::og(type: OgType::Article, title: $post->title)
    ->ogImage($post->hero_image_url)
    ->ogImage(
        $post->gallery_image_url,
        alt: $post->gallery_image_alt,
        width: 1200,
        height: 630,
        type: ImageType::Jpeg,
    );
```

`ogImage`、`ogVideo`和`ogAudio`方法接受 URL 作为其第一个参数，以及 Open Graph 规范支持的可选命名参数，例如`alt`、`width`、`height`、`type`和`secureUrl`。

您可以在 API 接受图像`type`的任何地方将图像 MIME 类型作为`ImageType`枚举情况传递，例如`ImageType::Svg`、`ImageType::Png`、`ImageType::Jpeg`和`ImageType::Webp`。

对于没有其他属性的单个 Open Graph 图像，您可以将`image`命名参数传递给`og`方法：

```php
Head::og(
    type: OgType::Website,
    title: $page->title,
    description: $page->description,
    image: $page->og_image_url,
);
```

`og(image: ...)`和`ogImage(...)`调用写入相同的底层图像列表，因此您可以在调用站点使用更具表现力的那个。您可以使用[`meta`](#custom-tags)方法来自定义 Open Graph 扩展，例如产品或文章属性。

> [!NOTE]
> 文档`title`和`description`自动填充缺失的`og:title`和`og:description`值。

当页面渲染没有`url`的Open Graph标签时，LaravelHead会使用页面的[规范网址](#defaults)作为`og:url`值。由于每个请求都会解析规范 URL，因此您可以在默认值中注册这两个 URL：

```php
use Laravel\Head\Enums\OgType;
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::defaults(fn (HeadBuilder $head) => $head
    ->canonical()
    ->og(siteName: 'Laravel', type: OgType::Website));
```

对于对`/pricing`的请求，将呈现：

```html
<link rel="canonical" href="https://example.com/pricing">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Laravel">
<meta property="og:url" content="https://example.com/pricing">
```

如果没有设置规范URL，则省略`og:url`。传递给`og`方法的显式`url`始终优先于规范 URL。

<a name="twitter-cards"></a>
### X / Twitter 卡

要从 Open Graph 使用的相同标题、描述和图像渲染 X / Twitter 卡，请在默认值中注册`twitter()`：

```php
use Laravel\Head\Enums\TwitterCard;
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::defaults(fn (HeadBuilder $head) => $head->twitter(
    card: TwitterCard::SummaryWithLargeImage,
));
```

然后设置页面级元数据：

```php
Head::title('Introducing Laravel Head')
    ->description('A fluent API for Laravel document head metadata.')
    ->ogImage('https://example.com/social.jpg', alt: 'Introducing Laravel Head');
```

这会呈现匹配的 Twitter 标签：

```html
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="Introducing Laravel Head">
<meta name="twitter:description" content="A fluent API for Laravel document head metadata.">
<meta name="twitter:image" content="https://example.com/social.jpg">
<meta name="twitter:image:alt" content="Introducing Laravel Head">
```

您可以使用明确的 Twitter 值自定义各个页面：

```php
Head::twitter(title: $post->social_title)
    ->twitterImage($post->social_image_url, alt: $post->title);
```

路由元数据接受`twitter`和`twitterImage`。

<a name="theme-colors"></a>
## 主题颜色

您可以在全局、每条路由或运行时设置主题颜色：

```php
Head::themeColor('#0f172a');
```

这会呈现一个`<meta name="theme-color">`标签。对于特定于媒体的主题颜色，您可以使用`Media`枚举：

```php
use Laravel\Head\Enums\Media;

Head::themeColor('#ffffff', media: Media::Light)
    ->themeColor('#111827', media: Media::Dark);
```

`Media`枚举还包括`Portrait`和`Landscape`。 `media`参数还接受自定义媒体查询字符串。

路由元数据通过相同的`camelCase`键支持单一主题颜色：

```php
Route::view('/dashboard', 'dashboard')->withHead(
    themeColor: '#0f172a',
);
```

<a name="app-metadata-and-icons"></a>
## 应用程序元数据和图标

Laravel Head包含常见浏览器和应用元数据的方法：

```php
use Laravel\Head\Enums\ImageType;
use Laravel\Head\Enums\Media;

Head::applicationName('Laravel')
    ->colorScheme('light dark')
    ->referrer('strict-origin-when-cross-origin')
    ->viewport('width=device-width, initial-scale=1')
    ->appleWebAppTitle('Laravel')
    ->webAppCapable()
    ->appleWebAppStatusBarStyle('black')
    ->favicon('/favicon.svg', type: ImageType::Svg)
    ->icon('/favicon-32x32.png', type: ImageType::Png, sizes: '32x32')
    ->appleTouchIcon('/apple-touch-icon.png', sizes: '180x180')
    ->appleTouchStartupImage('/launch.png', media: Media::Portrait)
    ->maskIcon('/safari-pinned-tab.svg', color: '#111827')
    ->manifest('/site.webmanifest');
```

`favicon`方法是`icon`方法的别名，接受相同的`type`、`sizes`和`media`参数。

路由元数据使用相同的名称：

```php
use Laravel\Head\Enums\ImageType;
use Laravel\Head\Enums\Media;

Route::view('/dashboard', 'dashboard')->withHead(
    applicationName: 'Laravel',
    colorScheme: 'light dark',
    appleWebAppTitle: 'Laravel',
    webAppCapable: true,
    appleWebAppStatusBarStyle: 'black',
    favicon: [
        ['href' => '/favicon.svg', 'type' => ImageType::Svg],
        ['href' => '/favicon-32x32.png', 'type' => ImageType::Png, 'sizes' => '32x32'],
    ],
    appleTouchIcon: ['href' => '/apple-touch-icon.png', 'sizes' => '180x180'],
    appleTouchStartupImage: ['href' => '/launch.png', 'media' => Media::Portrait],
    manifest: '/site.webmanifest',
);
```

<a name="progressive-web-apps"></a>
## 渐进式网络应用程序

`pwa`方法配置可安装网络应用程序所需的通用文档`<head>`标签：

```php
Head::pwa(
    name: 'Laravel',
    manifest: '/site.webmanifest',
    themeColor: '#0f172a',
    appleTouchIcon: '/apple-touch-icon.png',
    appleWebAppStatusBarStyle: 'black',
);
```

这将呈现应用程序名称、Web 应用程序清单链接和 iOS 独立元数据。如果提供，还会呈现主题颜色、Apple 状态栏样式和 Apple 触摸图标。创建 Web 应用程序清单和注册 Service Worker 仍然是您的应用程序的责任。

您可以在默认值或运行时元数据中使用`pwa`方法。路由元数据支持上面显示的各个属性。

<a name="performance-and-discovery"></a>
## 性能与发现

Laravel Head 呈现性能提示、分页链接、区域设置替代和提要发现：

```php
Head::preload(asset('fonts/inter.woff2'), as: 'font', crossorigin: true)
    ->prefetch(asset('images/next.webp'))
    ->preconnect('https://cdn.example.com')
    ->dnsPrefetch('https://analytics.example.com')
    ->paginate($posts)
    ->alternates([
        'en' => 'https://example.com/en/about',
        'fr' => 'https://example.com/fr/about',
        'x-default' => 'https://example.com/about',
    ])
    ->feed('/feed', title: 'Laravel RSS')
    ->feed('/feed.atom', type: 'atom', title: 'Laravel Atom');
```

对于本地资源，`preloadAsset()`和`prefetchAsset()`通过`asset()`帮助器解析URL，并从文件扩展名中检测`as`属性。字体预加载自动包括`crossorigin`，即使对于同源字体，预加载规范也要求：

```php
Head::preloadAsset('fonts/inter.woff2')
    ->prefetchAsset('images/next.webp');
```

```html
<link rel="preload" href="https://example.com/fonts/inter.woff2" as="font" crossorigin>
<link rel="prefetch" href="https://example.com/images/next.webp" as="image">
```

您可以显式传递`as`来覆盖检测。当无法从扩展程序中检测到`as`属性时，`preloadAsset`方法将抛出异常，因为浏览器会忽略没有此属性的预加载； `prefetchAsset`方法将简单地省略它。

<a name="custom-tags"></a>
## 自定义标签

对于没有专用方法的标签，使用`meta()`和`link()`：

```php
Head::meta('format-detection', 'telephone=no')
    ->meta('article:author', $post->author->name)
    ->link('search', '/opensearch.xml', [
        'type' => 'application/opensearchdescription+xml',
        'title' => 'Laravel Search',
    ])
    ->link('me', 'https://social.example.com/@laravel');
```

当浏览器仅在匹配条件下应用标签时，您可以在元标签上包含媒体查询：

```php
use Laravel\Head\Enums\Media;

Head::meta('theme-color', '#ffffff', media: Media::Light)
    ->meta('theme-color', '#111827', media: Media::Dark);
```

`meta`方法使用常规元标记的`name`属性。对于通常使用`property`属性的键，例如Open Graph（`og:`）或文章元数据（`article:`），该方法会自动切换：

```php
Head::meta('description', 'About Laravel')
    ->meta('og:title', 'About Laravel');
```

```html
<meta name="description" content="About Laravel">
<meta property="og:title" content="About Laravel">
```

您可以传递`property: true`或`property: false`来明确选择任一属性。

<a name="schemas"></a>
## 模式

内置模式构建器涵盖常见的 JSON-LD 类型：

```php
use Laravel\Head\Enums\OfferAvailability;
use Laravel\Head\Facades\Schema;

Head::schema(
    Schema::product()
        ->name($product->name)
        ->offers(
            Schema::offer()
                ->price($product->price)
                ->currency('USD')
                ->availability(OfferAvailability::InStock)
        )
);
```

内置工厂方法有`article`、`blogPosting`、`product`、`offer`、`brand`、`breadcrumbs`、`faq`、`organization`、`person`、`webPage`、`webSite`。未知的工厂方法创建通用模式对象，因此您仍然可以表达自定义 schema.org 类型。

当 JSON-LD schema 数据无效时，Laravel Head 在非生产环境中抛出异常，并在生产环境中记录警告。

<a name="breadcrumbs"></a>
### 面包屑

面包屑项目可以一次添加一个或批量添加。位置会按照添加项目的顺序自动分配：

```php
Head::schema(
    Schema::breadcrumbs()->items([
        'Home' => route('home'),
        'Shop' => route('shop.index'),
        'Shoes' => route('shop.category', 'shoes'),
    ])
);
```

您可以使用`item`方法追加单个面包屑项目：

```php
Schema::breadcrumbs()
    ->item('Home', route('home'))
    ->item('Shop', route('shop.index'));
```

<a name="faqs"></a>
### 常见问题解答

常见问题解答条目遵循相同的模式。您可以使用`question`方法一次添加一个，也可以使用`questions`方法批量添加：

```php
Head::schema(
    Schema::faq()->questions([
        'What is Laravel Head?' => 'A fluent API for managing the document head.',
        'Is it free?' => 'Yes, it is open source.',
    ])
);
```

<a name="custom-schemas"></a>
### 自定义模式

您可以显式注册自定义架构类型：

```php
use DateTimeInterface;
use Laravel\Head\Facades\Schema;
use Laravel\Head\Schema\SchemaObject;
use Laravel\Head\SchemaType;

#[SchemaType('JobPosting')]
class JobPosting extends SchemaObject
{
    public function title(string $title): static
    {
        return $this->set('title', $title);
    }

    public function datePosted(DateTimeInterface|string $date): static
    {
        return $this->date('datePosted', $date);
    }
}

Schema::register(JobPosting::class);

Head::schema(
    Schema::jobPosting()
        ->title('Senior Laravel Developer')
        ->datePosted(now())
);
```

<a name="rendering"></a>
## 渲染

Laravel Head 将页面元数据解析为当前响应的标签。这些标签的呈现方式取决于您的应用程序堆栈。

HTML 渲染器为`@head`指令以及LaravelHead 通过`head`属性与Inertia共享的渲染元素提供支持。数组渲染器为需要将元数据解析为结构化数据的应用程序提供支持`Head::toArray()`。

<a name="blade"></a>
### Blade

使用`@head`指令渲染布局的`<head>`中累积的标签：

```blade
<head>
    <meta charset="utf-8">
    @head
</head>
```

`@head`指令同步渲染，因此您应该在渲染布局之前定义页面元数据。

<a name="livewire"></a>
### Livewire

Livewire应用程序在其文档布局中使用相同的`@head`指令：

```blade
<head>
    @head
</head>

<body>
    {{ $slot }}

    @livewireScripts
</body>
```

不需要Livewire特定的配置。 Laravel页面元数据根据请求进行解析，解析器是请求范围内的。因此，每次`wire:navigate`访问都会获取一个新文档，其`@head`输出反映了目标路由的元数据。使用`wire:navigate`访问的页面会接收适当的路由、运行时和错误元数据，而无需组件级头代码。

<a name="inertia"></a>
### Inertia

在Inertia根模板中使用相同的`@head`指令，以及Inertia自己的组件：

```blade
<html>
<head>
    <meta charset="utf-8">
    @head

    @viteReactRefresh
    @vite(['resources/css/app.css', 'resources/js/app.tsx'])
    <x-inertia::head />
</head>
<body>
    <x-inertia::app />
</body>
</html>
```

当安装Inertia时，LaravelHead会自动将页面管理的头部共享为每个页面对象上`head`属性下的渲染元素字符串数组：

```json
{
    "props": {
        "head": [
            "<title data-inertia=\"title\">Dashboard - Laravel</title>",
            "<meta data-inertia=\"description\" name=\"description\" content=\"Your application overview.\">"
        ]
    }
}
```

无论您的应用程序调用`createInertiaApp()`，都启用Inertia的`serverHead`选项。该选项在Inertia3.5及更高版本中可用：

```js
createInertiaApp({
    // ...
    serverHead: true,
});
```

每个页面管理的元素都有一个稳定的`data-inertia`键。 `@head`指令渲染初始文档，之后Inertia采用这些元素并在标准访问、[即时访问](https://inertiajs.com/docs/v3/the-basics/instant-visits)以及前后导航期间保持它们同步。这些元素出现在初始 HTML 响应中，因此爬虫和链接预览机器人无需执行 JavaScript 即可读取它们。不需要客户端`<Head>`组件。

无论有或没有[服务器端渲染（SSR）](https://inertiajs.com/docs/v3/advanced/server-side-rendering)，这都有效。如果您的应用程序有单独的 SSR 入口点，也请在那里启用`serverHead`。 Laravel Head 会自动删除`@head`和`<x-inertia::head />`之间的页面管理元素的重复数据，无论它们的顺序如何，同时保留 JavaScript SSR 生成的其他 head 元素。

> [!NOTE]
> 将LaravelHead添加到现有的Inertia应用程序时，删除`resources/js/app.tsx`和`resources/js/ssr.tsx`中的任何标题回调，以便LaravelHead可以管理最终的文档标题，并将Inertia的[`<Head>`组件](https://inertiajs.com/docs/v3/the-basics/title-and-meta)管理的标签移动到LaravelHead中，这样两者就不会定义相同的元素。

部分重新加载响应中省略了`head`属性，因此Inertia保留了最后一个整页的头部。即时访问同样会保留当前的头部，直到后台响应到达。如果您的应用程序已经使用了`head`属性，请在服务提供商中更改其名称：

```php
use Laravel\Head\Facades\Head;

public function boot(): void
{
    Head::inertia(prop: '_head');
}
```

然后将Inertia指向与`serverHead: '_head'`相同的属性。

<a name="static-inertia-tags"></a>
#### 静态Inertia标签

大多数标签应该存在于默认值、路由元数据或运行时元数据中，以便LaravelHead 可以解析每个页面的正确值。仅对第一个 HTML 响应中呈现的文档标记使用Inertia全局变量，并在会话的其余部分保持Inertia不变。

在服务提供商处注册`Head::inertiaGlobals()`：

```php
use Laravel\Head\Facades\Head;
use Laravel\Head\HeadBuilder;

Head::inertiaGlobals(function (HeadBuilder $head) {
    $head
        ->viewport('width=device-width, initial-scale=1')
        ->colorScheme('light dark')
        ->icon('/favicon.svg', type: 'image/svg+xml')
        ->appleTouchIcon('/apple-touch-icon.png', sizes: '180x180')
        ->manifest('/site.webmanifest');
});
```

Inertia全局变量被排除在`head`属性之外，在没有`data-inertia`所有权属性的情况下渲染，并且在第一次响应后永远不会更新。这些全局变量适用于稳定的浏览器提示，例如视口、配色方案、图标、触摸图标和清单。如果标签是特定于页面的、与 SEO 相关的或稍后可能被覆盖，请将其放在`defaults`、路由元数据或运行时元数据中。

需要将解析的元数据作为结构化数据而不是呈现的标签的应用程序可以调用`Head::toArray()`。返回的数据包括标题、Open Graph 值、JSON-LD 架构和其他解析的元数据。
