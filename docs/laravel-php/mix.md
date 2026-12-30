# Mix

- [简介](#introduction)

<a name="introduction"></a>
## 简介

> [!WARNING]
> Laravel Mix 是一个遗留包，不再主动维护。 [Vite](/docs/{{version}}/vite)可以作为现代替代品。

[Laravel 混合](https://github.com/laravel-mix/laravel-mix)是由[拉拉卡斯](https://laracasts.com)创建者 Jeffrey Way 开发的软件包，提供了一个链式 API，用于使用几种常见的 CSS 和 JavaScript 预处理器为您的Laravel应用程序定义[网络包](https://webpack.js.org)构建步骤。

换句话说，Mix 使编译和缩小应用程序的 CSS 和 JavaScript 文件变得轻而易举。通过简单的方法链接，您可以流畅地定义您的资源管道。例如：

```js
mix.js('resources/js/app.js', 'public/js')
    .postCss('resources/css/app.css', 'public/css');
```

如果您曾经对 webpack 和 asset 编译入门感到困惑和不知所措，那么您一定会喜欢LaravelMix。但是，您在开发应用程序时不需要使用它；您可以随意使用任何您想要的资源管道工具，甚至根本不用。

> [!NOTE]
> Vite 已取代Laravel混入新的Laravel装置。 Mix 文档请访问[官方Laravel 混合](https://laravel-mix.com/)网站。如果您想切换到Vite，请参阅我们的[Vite迁移指南](https://github.com/laravel/vite-plugin/blob/main/UPGRADE.md#migrating-from-laravel-mix-to-vite)。
