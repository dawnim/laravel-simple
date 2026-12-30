# 前端资源打包

- [简介](#introduction)
- [安装与设置](#installation)
  - [安装节点](#installing-node)
  - [安装Vite和Laravel插件](#installing-vite-and-laravel-plugin)
  - [配置Vite](#configuring-vite)
  - [加载您的脚本和样式](#loading-your-scripts-and-styles)
- [运行 Vite](#running-vite)
- [使用 JavaScript](#working-with-scripts)
  - [别名](#aliases)
  - [Vue](#vue)
  - [React](#react)
  - [Svelte](#svelte)
  - [Inertia](#inertia)
  - [网址处理](#url-processing)
- [使用样式表](#working-with-stylesheets)
- [使用字体](#working-with-fonts)
  - [字体提供商](#font-providers)
  - [本地字体](#local-fonts)
  - [字体选项](#font-options)
- [使用Blade和路由](#working-with-blade-and-routes)
  - [使用Vite处理静态资源](#blade-processing-static-assets)
  - [保存时刷新](#blade-refreshing-on-save)
  - [别名](#blade-aliases)
- [资源预取](#asset-prefetching)
- [自定义基础 URL](#custom-base-urls)
- [环境变量](#environment-variables)
- [测试中禁用Vite](#disabling-vite-in-tests)
- [服务器端渲染 (SSR)](#ssr)
- [脚本和样式标签属性](#script-and-style-attributes)
  - [内容安全策略 (CSP) 随机数](#content-security-policy-csp-nonce)
  - [子资源完整性 (SRI)](#subresource-integrity-sri)
  - [任意属性](#arbitrary-attributes)
- [高级定制](#advanced-customization)
  - [开发服务器跨源资源共享（CORS）](#cors)
  - [更正开发服务器 URL](#correcting-dev-server-urls)

<a name="introduction"></a>
## 简介

[Vite](https://vitejs.dev)是一种现代前端构建工具，可提供极快的开发环境并捆绑您的生产代码。当使用Laravel构建应用程序时，您通常会使用 Vite 将应用程序的 CSS 和 JavaScript 文件捆绑到生产就绪的资源中。

Laravel与Vite无缝集成，提供官方插件和Blade指令来加载您的资源以进行开发和生产。

<a name="installation"></a>
## 安装与设置

> [!NOTE]
> 以下文档讨论如何手动安装和配置LaravelVite插件。然而，Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含了所有这些脚手架，并且是上手Laravel和Vite的最快方式。

<a name="installing-node"></a>
### 安装节点

在运行 Vite 和Laravel插件之前，必须确保已安装 Node.js（16+）和 NPM：

```shell
node -v
npm -v
```

您可以使用[节点官方网站](https://nodejs.org/en/download/)中的简单图形安装程序轻松安装最新版本的 Node 和 NPM。或者，如果您使用[Laravel Sail](https://laravel.com/docs/{{version}}/sail)，您可以通过Sail调用 Node 和 NPM：

```shell
./vendor/bin/sail node -v
./vendor/bin/sail npm -v
```

<a name="installing-vite-and-laravel-plugin"></a>
### 安装Vite和Laravel插件

在全新安装的Laravel中，您将在应用程序目录结构的根目录中找到`package.json`文件。默认的`package.json`文件已经包含了开始使用 Vite 和Laravel插件所需的一切。您可以通过 NPM 安装应用程序的前端依赖项：

```shell
npm install
```

<a name="configuring-vite"></a>
### 配置Vite

Vite 是通过项目根目录下的`vite.config.js`文件进行配置的。您可以根据您的需要自由定制此文件，也可以安装您的应用程序所需的任何其他插件，例如`@vitejs/plugin-react`、`@sveltejs/vite-plugin-svelte`或`@vitejs/plugin-vue`。

LaravelVite 插件要求您指定应用程序的入口点。这些可能是 JavaScript 或 CSS 文件，包括预处理语言，例如 TypeScript、JSX、TSX 和 Sass。

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel([
            'resources/css/app.css',
            'resources/js/app.js',
        ]),
    ],
});
```

如果您正在构建 SPA，包括使用Inertia构建的应用程序，Vite 在没有 CSS 入口点的情况下效果最佳：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel([
            'resources/css/app.css', // [tl! remove]
            'resources/js/app.js',
        ]),
    ],
});
```

相反，您应该通过 JavaScript 导入 CSS。通常，这将在应用程序的`resources/js/app.js`文件中完成：

```js
import './bootstrap';
import '../css/app.css'; // [tl! add]
```

Laravel插件还支持多个入口点和[SSR 入口点](#ssr)等高级配置选项。

<a name="working-with-a-secure-development-server"></a>
#### 使用安全开发服务器

如果您的本地开发 Web 服务器通过 HTTPS 为您的应用程序提供服务，您可能会遇到连接 Vite 开发服务器的问题。

如果您使用[Laravel 畜群](https://herd.laravel.com)并已保护站点，或者您使用[Laravel 代客泊车](/docs/{{version}}/valet)并已针对您的应用程序运行[安全命令](/docs/{{version}}/valet#securing-sites)，LaravelVite 插件将自动检测并使用为您生成的 TLS 证书。

如果您使用与应用程序目录名称不匹配的主机来保护站点，您可以在应用程序的`vite.config.js`文件中手动指定主机：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            // ...
            detectTls: 'my-app.test', // [tl! add]
        }),
    ],
});
```

当使用其他Web服务器时，您应该生成可信证书并手动配置Vite以使用生成的证书：

```js
// ...
import fs from 'fs'; // [tl! add]

const host = 'my-app.test'; // [tl! add]

export default defineConfig({
    // ...
    server: { // [tl! add]
        host, // [tl! add]
        hmr: { host }, // [tl! add]
        https: { // [tl! add]
            key: fs.readFileSync(`/path/to/${host}.key`), // [tl! add]
            cert: fs.readFileSync(`/path/to/${host}.crt`), // [tl! add]
        }, // [tl! add]
    }, // [tl! add]
});
```

如果您无法为您的系统生成可信证书，您可以安装并配置[@vitejs/plugin-basic-ssl 插件](https://github.com/vitejs/vite-plugin-basic-ssl)。当使用不受信任的证书时，您需要在运行`npm run dev`命令时点击控制台中的“本地”链接，在浏览器中接受 Vite 开发服务器的证书警告。

<a name="configuring-hmr-in-sail-on-wsl2"></a>
#### 在 WSL2 上的Sail中运行开发服务器

在Windows Subsystem for Linux 2（WSL2）上运行[Laravel Sail](/docs/{{version}}/sail)内的Vite开发服务器时，您应该在`vite.config.js`文件中添加以下配置，以确保浏览器能够与开发服务器通信：

```js
// ...

export default defineConfig({
    // ...
    server: { // [tl! add:start]
        hmr: {
            host: 'localhost',
        },
    }, // [tl! add:end]
});
```

如果开发服务器运行时您的文件更改没有反映在浏览器中，您可能还需要配置Vite的[server.watch.usePolling 选项](https://vitejs.dev/config/server-options.html#server-watch)。

<a name="loading-your-scripts-and-styles"></a>
### 加载您的脚本和样式

配置好 Vite 入口点后，您现在可以在添加到应用程序根模板的`<head>`的`@vite()` Blade指令中引用它们：

```blade
<!DOCTYPE html>
<head>
    {{-- ... --}}

    @vite(['resources/css/app.css', 'resources/js/app.js'])
</head>
```

如果您通过 JavaScript 导入 CSS，则只需包含 JavaScript 入口点：

```blade
<!DOCTYPE html>
<head>
    {{-- ... --}}

    @vite('resources/js/app.js')
</head>
```

`@vite`指令会自动检测Vite开发服务器并注入Vite客户端以启用模块热替换。在构建模式下，该指令将加载已编译和版本化的资源，包括任何导入的 CSS。

如果需要，您还可以在调用`@vite`指令时指定编译资源的构建路径：

```blade
<!doctype html>
<head>
    {{-- Given build path is relative to public path. --}}

    @vite('resources/js/app.js', 'vendor/courier/build')
</head>
```

<a name="inline-assets"></a>
#### 内嵌资源

有时可能需要包含资源的原始内容，而不是链接到资源的版本化 URL。例如，在将 HTML 内容传递到 PDF 生成器时，您可能需要将资源内容直接包含到页面中。您可以使用`Vite`门面提供的`content`方法输出Vite资源内容：

```blade
@use('Illuminate\Support\Facades\Vite')

<!doctype html>
<head>
    {{-- ... --}}

    <style>
        {!! Vite::content('resources/css/app.css') !!}
    </style>
    <script>
        {!! Vite::content('resources/js/app.js') !!}
    </script>
</head>
```

<a name="running-vite"></a>
## 运行 Vite

您可以通过两种方式运行 Vite。您可以通过`dev`命令运行开发服务器，这在本地开发时很有用。开发服务器将自动检测文件的更改并立即将其反映在任何打开的浏览器窗口中。

或者，运行`build`命令将对应用程序的资源进行版本控制和捆绑，并准备好将它们部署到生产环境：

```shell
# Run the Vite development server...
npm run dev

# Build and version the assets for production...
npm run build
```

如果您在 WSL2 上的[Sail](/docs/{{version}}/sail)中运行开发服务器，则可能需要一些[附加配置](#configuring-hmr-in-sail-on-wsl2)选项。

<a name="working-with-scripts"></a>
## 使用 JavaScript

<a name="aliases"></a>
### 别名

默认情况下，Laravel插件提供了一个通用别名来帮助您开始运行并方便地导入应用程序的资源：

```js
{
    '@' => '/resources/js'
}
```

您可以通过将自己的别名添加到`vite.config.js`配置文件来覆盖`'@'`别名：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel(['resources/ts/app.tsx']),
    ],
    resolve: {
        alias: {
            '@': '/resources/ts',
        },
    },
});
```

<a name="vue"></a>
### Vue

如果您想使用[Vue](https://vuejs.org/)框架构建前端，那么您还需要安装`@vitejs/plugin-vue`插件：

```shell
npm install --save-dev @vitejs/plugin-vue
```

然后您可以将该插件包含在您的`vite.config.js`配置文件中。将 Vue 插件与Laravel一起使用时，您还需要一些额外的选项：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import vue from '@vitejs/plugin-vue';

export default defineConfig({
    plugins: [
        laravel(['resources/js/app.js']),
        vue({
            template: {
                transformAssetUrls: {
                    // The Vue plugin will re-write asset URLs, when referenced
                    // in Single File Components, to point to the Laravel web
                    // server. Setting this to `null` allows the Laravel plugin
                    // to instead re-write asset URLs to point to the Vite
                    // server instead.
                    base: null,

                    // The Vue plugin will parse absolute URLs and treat them
                    // as absolute paths to files on disk. Setting this to
                    // `false` will leave absolute URLs un-touched so they can
                    // reference assets in the public directory as expected.
                    includeAbsolute: false,
                },
            },
        }),
    ],
});
```

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含了正确的Laravel、Vue、Vite配置。这些入门套件提供了开始使用Laravel、Vue 和 Vite 的最快方式。

<a name="react"></a>
### React

如果您想使用[React](https://reactjs.org/)框架构建前端，那么您还需要安装`@vitejs/plugin-react`插件：

```shell
npm install --save-dev @vitejs/plugin-react
```

然后您可以将该插件包含在您的`vite.config.js`配置文件中：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import react from '@vitejs/plugin-react';

export default defineConfig({
    plugins: [
        laravel(['resources/js/app.jsx']),
        react(),
    ],
});
```

您需要确保任何包含 JSX 的文件都有`.jsx`或`.tsx`扩展名，记住更新您的入口点（如果需要），如[如上所示](#configuring-vite)。

您还需要在现有的`@vite`指令旁边添加额外的`@viteReactRefresh` Blade指令。

```blade
@viteReactRefresh
@vite('resources/js/app.jsx')
```

`@viteReactRefresh`指令必须在`@vite`指令之前调用。

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含了正确的Laravel、React、Vite配置。这些入门套件提供了开始使用Laravel、React 和 Vite 的最快方式。

<a name="svelte"></a>
### Svelte

如果您想使用[Svelte](https://svelte.dev/)框架构建前端，那么您还需要安装`@sveltejs/vite-plugin-svelte`插件：

```shell
npm install --save-dev @sveltejs/vite-plugin-svelte
```

然后您可以将该插件包含在您的`vite.config.js`配置文件中。

```js
import { svelte } from '@sveltejs/vite-plugin-svelte';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [
    laravel({
      input: ['resources/js/app.ts'],
      ssr: 'resources/js/ssr.ts',
      refresh: true,
    }),
    svelte(),
  ],
});
```

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含正确的Laravel、Svelte、Vite配置。这些入门套件提供了开始使用Laravel、Svelte 和 Vite 的最快方法。

<a name="inertia"></a>
### Inertia

LaravelVite插件提供了便捷的`resolvePageComponent`功能，帮助您解决Inertia页面组件。下面是与 Vue 3 一起使用的助手的示例；但是，您也可以在其他框架（例如 React 或 Svelte）中使用该功能：

```js
import { createApp, h } from 'vue';
import { createInertiaApp } from '@inertiajs/vue3';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';

createInertiaApp({
  resolve: (name) => resolvePageComponent(`./Pages/${name}.vue`, import.meta.glob('./Pages/**/*.vue')),
  setup({ el, App, props, plugin }) {
    createApp({ render: () => h(App, props) })
      .use(plugin)
      .mount(el)
  },
});
```

如果您使用Inertia的Vite分码功能，建议配置[资源预取](#asset-prefetching)。

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含正确的Laravel、Inertia和Vite配置。这些入门套件提供了开始使用Laravel、Inertia和 Vite 的最快方式。

<a name="url-processing"></a>
### 网址处理

当使用 Vite 并在应用程序的 HTML、CSS 或 JS 中引用资源时，需要考虑一些注意事项。首先，如果使用绝对路径引用资源，Vite 不会将该资源包含在构建中；因此，您应该确保该资源在您的公共目录中可用。使用[专用 CSS 入口点](#configuring-vite)时应避免使用绝对路径，因为在开发过程中，浏览器会尝试从托管 CSS 的 Vite 开发服务器加载这些路径，而不是从您的公共目录加载这些路径。

引用相对资源路径时，您应该记住这些路径是相对于引用它们的文件的。任何通过相对路径引用的资源都将被 Vite 重写、版本控制和捆绑。

考虑以下项目结构：

```text
public/
  taylor.png
resources/
  js/
    Pages/
      Welcome.vue
  images/
    abigail.png
```

以下示例演示了 Vite 如何处理相对 URL 和绝对 URL：

```html
<!-- This asset is not handled by Vite and will not be included in the build -->
<img src="/taylor.png">

<!-- This asset will be re-written, versioned, and bundled by Vite -->
<img src="../../images/abigail.png">
```

<a name="working-with-stylesheets"></a>
## 使用样式表

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含正确的Tailwind和Vite配置。或者，如果您想使用 Tailwind 和Laravel而不使用我们的入门套件之一，请查看[Tailwind的Laravel安装指南](https://tailwindcss.com/docs/guides/laravel)。

所有Laravel应用程序已包含 Tailwind 和正确配置的`vite.config.js`文件。因此，您只需要启动Vite开发服务器或运行`dev` Composer命令，即可同时启动Laravel和Vite开发服务器：

```shell
composer run dev
```

您的应用程序的 CSS 可能会放置在`resources/css/app.css`文件中。

<a name="working-with-fonts"></a>
## 使用字体

LaravelVite 插件可以为您的应用程序提供优化的自托管字体。配置字体后，插件会解析请求的字体文件，将其作为 Vite 资源发出，生成字体 CSS，并编写可由Blade的[`@fonts`指令](/docs/{{version}}/blade#fonts)使用的字体清单。

要配置字体，请从`laravel-vite-plugin/fonts`导入一个或多个提供程序帮助程序，并将它们添加到Laravel插件的`fonts`选项中：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import { google } from 'laravel-vite-plugin/fonts';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.js',
            fonts: [
                google('Inter', {
                    alias: 'sans',
                    weights: [400, 500, 600, 700],
                    styles: ['normal', 'italic'],
                    subsets: ['latin'],
                    display: 'swap',
                    preload: [
                        { weight: 400 },
                        { weight: 700 },
                    ],
                    fallbacks: ['system-ui', 'sans-serif'],
                }),
            ],
        }),
    ],
});
```

在此示例中，`Inter`字体将通过`sans`别名可用。该插件将生成一个`--font-sans`CSS 变量和一个`.font-sans`应用生成的字体堆栈的实用程序类。

<a name="font-providers"></a>
### 字体提供商

LaravelVite 插件包括 Google Fonts、Bunny Fonts、Fontsource 和本地字体的提供者帮助程序：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import { bunny, fontsource, google, local } from 'laravel-vite-plugin/fonts';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.js',
            fonts: [
                google('Inter', { alias: 'sans' }),
                bunny('Figtree', { alias: 'body' }),
                fontsource('JetBrains Mono', { alias: 'mono' }),
                local('Brand Sans', {
                    alias: 'brand',
                    src: 'resources/fonts/brand-sans',
                }),
            ],
        }),
    ],
});
```

`fontsource`提供程序从已安装的 Fontsource 包中读取字体。默认情况下，包名称源自字体系列，例如`@fontsource/jetbrains-mono`。如果您的应用程序使用不同的包名称，您可以使用`package`选项指定它。

<a name="local-fonts"></a>
### 本地字体

当使用本地字体时，`src`选项可能指向单个字体文件、目录或全局模式。该插件将发现支持的字体文件，并从文件名推断其粗细和样式：

```js
local('Brand Sans', {
    alias: 'brand',
    src: 'resources/fonts/brand-sans/*.woff2',
})
```

如果您需要完全控制可用的变体，您可以使用`variants`选项显式定义它们：

```js
local('Brand Sans', {
    alias: 'brand',
    variants: [
        { src: 'resources/fonts/BrandSans-Regular.woff2', weight: 400 },
        { src: 'resources/fonts/BrandSans-Italic.woff2', weight: 400, style: 'italic' },
        { src: ['resources/fonts/BrandSans-Bold.woff2', 'resources/fonts/BrandSans-Bold.ttf'], weight: 700 },
    ],
})
```

<a name="font-options"></a>
### 字体选项

根据提供商的不同，字体定义可能接受多个选项，允许您自定义生成的字体 CSS：

<div class="content-list" markdown="1">

- `alias`定义Blade的`@fonts`指令使用的名称，默认为字体系列的slug。
- `variable`定义生成的CSS变量，默认为`--font-{alias}`。
- `weights`定义应解析的远程或 Fontsource 字体粗细，默认为`[400]`。
- `styles`定义需要解析的远程或Fontsource字体样式，默认为`['normal']`。
- `subsets`定义需要解析的远程或Fontsource字体子集，默认为`['latin']`。
- `display`定义`font-display`值，默认为`swap`。
- `preload`控制应预加载哪些 WOFF2 字体变体。该选项可以是`true`、`false`或一组`{ weight, style }`选择器。
- `fallbacks`定义应附加到生成的字体堆栈的附加后备字体。
- `optimizedFallbacks`尝试使用可选的`fontaine`包生成公制调整后备字体，默认为`true`。

</div>

优化回退需要`fontaine`包，默认情况下不安装。如果你想Laravel生成公制调整后备字体，你应该安装`fontaine`作为开发依赖：

```shell
npm install --save-dev fontaine
```

如果`fontaine`未安装或无法读取字体文件，Laravel将跳过该字体的优化后备，并继续使用通过`fallbacks`选项配置的任何字体。

本地字体由上述`src`或`variants`选项解析，而不是使用`weights`、`styles`和`subsets`。

<a name="working-with-blade-and-routes"></a>
## 使用Blade和路由

<a name="blade-processing-static-assets"></a>
### 使用Vite处理静态资源

当在 JavaScript 或 CSS 中引用资源时，Vite 会自动对其进行处理和版本化。此外，在构建基于Blade的应用时，Vite 还可以对您仅在Blade模板中引用的静态资源进行处理和版本化。

不过，要实现这一点，您需要通过在插件的`assets`选项中指定您的资源，让 Vite 知道您的资源。此选项适用于您想用`Vite::asset`直接引用的静态文件。如果您希望Laravel生成字体CSS并预加载链接，请使用[`fonts`选项](#working-with-fonts)代替。

例如，如果您要对`resources/images`中存储的所有图片和`resources/fonts`中存储的所有字体进行处理和版本化，则应在 Vite 配置中添加以下内容：

```js
laravel({
    input: 'resources/js/app.js',
    assets: ['resources/images/**', 'resources/fonts/**'],
})
```

这些资源现在将在运行`npm run build`时由 Vite 处理。然后，您可以使用`Vite::asset`方法在Blade模板中引用这些资源，该方法将返回给定资源的版本化 URL：

```blade
<img src="{{ Vite::asset('resources/images/logo.png') }}">
```

> [!NOTE]
> 在LaravelVite插件版本3之前，必须使用`import.meta.glob`将静态资源导入到应用程序的入口点。 `assets`选项是由于Vite 8的变化而引入的。

<a name="blade-refreshing-on-save"></a>
### 保存时刷新

当您的应用程序是使用Blade的传统服务器端渲染构建时，Vite 可以在您对应用程序中的视图文件进行更改时自动刷新浏览器，从而改善您的开发工作流程。首先，您只需将`refresh`选项指定为`true`即可。

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            // ...
            refresh: true,
        }),
    ],
});
```

当`refresh`选项为`true`时，在以下目录中保存文件会在运行`npm run dev`时触发浏览器进行全页刷新：

- `app/Livewire/**`
- `app/View/Components/**`
- `lang/**`
- `resources/lang/**`
- `resources/views/**`
- `routes/**`

如果您使用[齐吉](https://github.com/tighten/ziggy)在应用程序前端生成路由链接，则查看`routes/**`目录非常有用。

如果这些默认路径不满足您的需要，您可以指定自己的要观看的路径列表：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            // ...
            refresh: ['resources/views/**'],
        }),
    ],
});
```

在底层，LaravelVite 插件使用[vite-插件-完全重新加载](https://github.com/ElMassimo/vite-plugin-full-reload)包，它提供了一些高级配置选项来微调此功能的行为。如果您需要这种级别的定制，您可以提供`config`定义：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            // ...
            refresh: [{
                paths: ['path/to/watch/**'],
                config: { delay: 300 }
            }],
        }),
    ],
});
```

<a name="blade-aliases"></a>
### 别名

在 JavaScript 应用程序中，常用[创建别名](#aliases)来表示经常引用的目录。但是，您也可以通过使用`Illuminate\Support\Facades\Vite`类上的`macro`方法来创建在Blade中使用的别名。通常，“宏”应该在[服务提供商](/docs/{{version}}/providers)的`boot`方法中定义：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Vite::macro('image', fn (string $asset) => $this->asset("resources/images/{$asset}"));
}
```

定义宏后，就可以在模板中调用它。例如，我们可以使用上面定义的`image`宏来引用位于`resources/images/logo.png`的资源：

```blade
<img src="{{ Vite::image('logo.png') }}" alt="Laravel Logo">
```

<a name="asset-prefetching"></a>
## 资源预取

使用Vite的代码拆分功能构建SPA时，会在每个页面导航上获取所需的资源。此行为可能会导致 UI 渲染延迟。如果这对您选择的前端框架来说是一个问题，Laravel提供了在初始页面加载时急切预取应用程序的 JavaScript 和 CSS 资源的功能。

您可以通过在[服务提供商](/docs/{{version}}/providers)的`boot`方法中调用`Vite::prefetch`方法来指示Laravel急切地预取您的资源：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Vite;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        // ...
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Vite::prefetch(concurrency: 3);
    }
}
```

在上面的示例中，每个页面加载时将预取最多`3`个并发下载的资源。您可以修改并发以满足应用程序的需求，或者如果应用程序应一次下载所有资源，则指定无并发限制：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Vite::prefetch();
}
```

默认情况下，当[页面_load_事件](https://developer.mozilla.org/en-US/docs/Web/API/Window/load_event)触发时开始预取。如果您想自定义预取开始的时间，您可以指定 Vite 将监听的事件：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Vite::prefetch(event: 'vite:prefetch');
}
```

根据上面的代码，当您在`window`对象上手动调度`vite:prefetch`事件时，预取就会开始。例如，您可以在页面加载后三秒开始预取：

```html
<script>
    addEventListener('load', () => setTimeout(() => {
        dispatchEvent(new Event('vite:prefetch'))
    }, 3000))
</script>
```

<a name="custom-base-urls"></a>
## 自定义基础 URL

如果您的 Vite 编译资源部署到与您的应用程序不同的域（例如通过 CDN），您必须在应用程序的`.env`文件中指定`ASSET_URL`环境变量：

```env
ASSET_URL=https://cdn.example.com
```

配置资源 URL 后，所有重写的资源 URL 都将以配置的值作为前缀：

```text
https://cdn.example.com/build/assets/app.9dce8d17.js
```

记住[绝对URL不会被Vite重写](#url-processing)，这样就不会加前缀了。

<a name="environment-variables"></a>
## 环境变量

您可以通过在应用程序的`.env`文件中添加`VITE_`前缀来将环境变量注入到 JavaScript 中：

```env
VITE_SENTRY_DSN_PUBLIC=http://example.com
```

您可以通过`import.meta.env`对象访问注入的环境变量：

```js
import.meta.env.VITE_SENTRY_DSN_PUBLIC
```

<a name="disabling-vite-in-tests"></a>
## 测试中禁用Vite

Laravel的 Vite 集成将在运行测试时尝试解析您的资源，这需要您运行 Vite 开发服务器或构建您的资源。

如果您希望在测试时模拟 Vite，可以调用`withoutVite`方法，该方法适用于任何扩展Laravel的`TestCase`类的测试：

```php tab=Pest
test('without vite example', function () {
    $this->withoutVite();

    // ...
});
```

```php tab=PHPUnit
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_without_vite_example(): void
    {
        $this->withoutVite();

        // ...
    }
}
```

如果您想禁用所有测试的 Vite，您可以在基`TestCase`类的`setUp`方法中调用`withoutVite`方法：

```php
<?php

namespace Tests;

use Illuminate\Foundation\Testing\TestCase as BaseTestCase;

abstract class TestCase extends BaseTestCase
{
    protected function setUp(): void// [tl! add:start]
    {
        parent::setUp();

        $this->withoutVite();
    }// [tl! add:end]
}
```

<a name="ssr"></a>
## 服务器端渲染 (SSR)

LaravelVite插件让您可以轻松地使用Vite设置服务端渲染。首先，在`resources/js/ssr.js`处创建一个 SSR 入口点，并通过将配置选项传递给Laravel插件来指定入口点：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.js',
            ssr: 'resources/js/ssr.js',
        }),
    ],
});
```

为了确保您不会忘记重建 SSR 入口点，我们建议在您的应用程序的`package.json`中增加“构建”脚本来创建您的 SSR 构建：

```json
"scripts": {
     "dev": "vite",
     "build": "vite build" // [tl! remove]
     "build": "vite build && vite build --ssr" // [tl! add]
}
```

然后，要构建并启动 SSR 服务器，您可以运行以下命令：

```shell
npm run build
node bootstrap/ssr/ssr.js
```

如果您使用[SSR有Inertia](https://inertiajs.com/server-side-rendering)，则可以使用`inertia:start-ssr` Artisan命令来启动SSR服务器：

```shell
php artisan inertia:start-ssr
```

> [!NOTE]
> Laravel的[入门套件](/docs/{{version}}/starter-kits)已经包含正确的Laravel、InertiaSSR和Vite配置。这些入门套件提供了开始使用Laravel、InertiaSSR 和 Vite 的最快方法。

<a name="script-and-style-attributes"></a>
## 脚本和样式标签属性

<a name="content-security-policy-csp-nonce"></a>
### 内容安全策略 (CSP) 随机数

如果您希望在脚本和样式标签上包含[随机数属性](https://developer.mozilla.org/en-US/docs/Web/HTML/Global_attributes/nonce)作为[内容安全策略](https://developer.mozilla.org/en-US/docs/Web/HTTP/CSP)的一部分，您可以在自定义[中间件](/docs/{{version}}/middleware)中使用`useCspNonce`方法生成或指定随机数：

```php
<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Vite;
use Symfony\Component\HttpFoundation\Response;

class AddContentSecurityPolicyHeaders
{
    /**
     * Handle an incoming request.
     *
     * @param  \Closure(\Illuminate\Http\Request): (\Symfony\Component\HttpFoundation\Response)  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        Vite::useCspNonce();

        return $next($request)->withHeaders([
            'Content-Security-Policy' => "script-src 'nonce-".Vite::cspNonce()."'",
        ]);
    }
}
```

调用`useCspNonce`方法后，Laravel将自动在所有生成的脚本和样式标签上包含`nonce`属性。

如果您需要在其他地方指定nonce，包括Laravel的[入门套件](/docs/{{version}}/starter-kits)中包含的[Ziggy `@route`指令](https://github.com/tighten/ziggy#using-routes-with-a-content-security-policy)，可以使用`cspNonce`方法获取：

```blade
@routes(nonce: Vite::cspNonce())
```

如果你已经有一个随机数想要指示Laravel使用，你可以将随机数传递给`useCspNonce`方法：

```php
Vite::useCspNonce($nonce);
```

<a name="subresource-integrity-sri"></a>
### 子资源完整性 (SRI)

如果您的 Vite 清单包含资源的`integrity`个哈希值，Laravel将自动在其生成的任何脚本和样式标签上添加`integrity`属性，以强制执行[子资源完整性](https://developer.mozilla.org/en-US/docs/Web/Security/Subresource_Integrity)。默认情况下，Vite 的清单中不包含`integrity`哈希值，但您可以通过安装[vite-插件清单-sri](https://www.npmjs.com/package/vite-plugin-manifest-sri)NPM 插件来启用它：

```shell
npm install --save-dev vite-plugin-manifest-sri
```

然后你可以在你的`vite.config.js`文件中启用这个插件：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import manifestSRI from 'vite-plugin-manifest-sri';// [tl! add]

export default defineConfig({
    plugins: [
        laravel({
            // ...
        }),
        manifestSRI(),// [tl! add]
    ],
});
```

如果需要，您还可以自定义可以在其中找到完整性哈希的清单密钥：

```php
use Illuminate\Support\Facades\Vite;

Vite::useIntegrityKey('custom-integrity-key');
```

如果您想完全禁用此自动检测功能，可以将`false`传递给`useIntegrityKey`方法：

```php
Vite::useIntegrityKey(false);
```

<a name="arbitrary-attributes"></a>
### 任意属性

如果您需要在脚本和样式标签上包含其他属性，例如[数据涡轮轨道](https://turbo.hotwired.dev/handbook/drive#reloading-when-assets-change)属性，您可以通过`useScriptTagAttributes`和`useStyleTagAttributes`方法指定它们。通常，该方法应该从[服务提供商](/docs/{{version}}/providers)调用：

```php
use Illuminate\Support\Facades\Vite;

Vite::useScriptTagAttributes([
    'data-turbo-track' => 'reload', // Specify a value for the attribute...
    'async' => true, // Specify an attribute without a value...
    'integrity' => false, // Exclude an attribute that would otherwise be included...
]);

Vite::useStyleTagAttributes([
    'data-turbo-track' => 'reload',
]);
```

如果您需要有条件地添加属性，您可以传递一个回调，该回调将接收资源源路径、其 URL、其清单块和整个清单：

```php
use Illuminate\Support\Facades\Vite;

Vite::useScriptTagAttributes(fn (string $src, string $url, array|null $chunk, array|null $manifest) => [
    'data-turbo-track' => $src === 'resources/js/app.js' ? 'reload' : false,
]);

Vite::useStyleTagAttributes(fn (string $src, string $url, array|null $chunk, array|null $manifest) => [
    'data-turbo-track' => $chunk && $chunk['isEntry'] ? 'reload' : false,
]);
```

> [!WARNING]
> Vite 开发服务器运行时，`$chunk`和`$manifest`参数将为`null`。

<a name="advanced-customization"></a>
## 高级定制

Laravel的 Vite 插件开箱即用，使用合理的约定，应该适用于大多数应用程序；但是，有时您可能需要自定义 Vite 的行为。为了启用其他自定义选项，我们提供以下方法和选项，可以用来代替`@vite` Blade指令：

```blade
<!doctype html>
<head>
    {{-- ... --}}

    {{
        Vite::useHotFile(storage_path('vite.hot')) // Customize the "hot" file...
            ->useBuildDirectory('bundle') // Customize the build directory...
            ->useManifestFilename('assets.json') // Customize the manifest filename...
            ->withEntryPoints(['resources/js/app.js']) // Specify the entry points...
            ->createAssetPathsUsing(function (string $path, ?bool $secure) { // Customize the backend path generation for built assets...
                return "https://cdn.example.com/{$path}";
            })
    }}
</head>
```

在`vite.config.js`文件中，您应该指定相同的配置：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            hotFile: 'storage/vite.hot', // Customize the "hot" file...
            buildDirectory: 'bundle', // Customize the build directory...
            input: ['resources/js/app.js'], // Specify the entry points...
        }),
    ],
    build: {
      manifest: 'assets.json', // Customize the manifest filename...
    },
});
```

<a name="cors"></a>
### 开发服务器跨源资源共享（CORS）

如果您在从 Vite 开发服务器获取资源时在浏览器中遇到跨源资源共享（CORS）问题，您可能需要授予对开发服务器的自定义源访问权限。 Vite 结合Laravel插件，无需任何额外配置即可实现以下来源：

- `::1`
- `127.0.0.1`
- `localhost`
- `*.test`
- `*.localhost`
- 项目中的`APP_URL` `.env`

允许项目自定义源的最简单方法是确保应用程序的`APP_URL`环境变量与您在浏览器中访问的源相匹配。例如，如果您访问`https://my-app.laravel`，您应该更新您的`.env`以匹配：

```env
APP_URL=https://my-app.laravel
```

如果您需要对源点进行更细粒度的控制，例如支持多个源点，则应该使用[Vite全面灵活的内置CORS服务器配置](https://vite.dev/config/server-options.html#server-cors)。例如，您可以在项目的`vite.config.js`文件中的`server.cors.origin`配置选项中指定多个源：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.js',
            refresh: true,
        }),
    ],
    server: {  // [tl! add]
        cors: {  // [tl! add]
            origin: [  // [tl! add]
                'https://backend.laravel',  // [tl! add]
                'http://admin.laravel:8566',  // [tl! add]
            ],  // [tl! add]
        },  // [tl! add]
    },  // [tl! add]
});
```

您还可以包含正则表达式模式，如果您希望允许给定顶级域的所有来源（例如`*.laravel`），这会很有帮助：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.js',
            refresh: true,
        }),
    ],
    server: {  // [tl! add]
        cors: {  // [tl! add]
            origin: [ // [tl! add]
                // Supports: SCHEME://DOMAIN.laravel[:PORT] [tl! add]
                /^https?:\/\/.*\.laravel(:\d+)?$/, //[tl! add]
            ], // [tl! add]
        }, // [tl! add]
    }, // [tl! add]
});
```

<a name="correcting-dev-server-urls"></a>
### 更正开发服务器 URL

Vite 生态系统中的一些插件假设以正斜杠开头的 URL 始终指向 Vite 开发服务器。然而，由于Laravel积分的性质，情况并非如此。

例如，`vite-imagetools`插件在 Vite 为您的资源提供服务时输出如下 URL：

```html
<img src="/@imagetools/f0b2f404b13f052c604e632f2fb60381bf61a520">
```

`vite-imagetools`插件期望输出的URL会被Vite拦截，然后插件可以处理所有以`/@imagetools`开头的URL。如果您使用的插件预计会出现此行为，则需要手动更正 URL。您可以使用`transformOnServe`选项在`vite.config.js`文件中执行此操作。

在这个特定的示例中，我们将在生成的代码中所有出现的`/@imagetools`前面添加开发服务器 URL：

```js
import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import { imagetools } from 'vite-imagetools';

export default defineConfig({
    plugins: [
        laravel({
            // ...
            transformOnServe: (code, devServerUrl) => code.replaceAll('/@imagetools', devServerUrl+'/@imagetools'),
        }),
        imagetools(),
    ],
});
```

现在，当 Vite 提供资源时，它将输出指向 Vite 开发服务器的 URL：

```html
- <img src="/@imagetools/f0b2f404b13f052c604e632f2fb60381bf61a520"><!-- [tl! remove] -->
+ <img src="http://[::1]:5173/@imagetools/f0b2f404b13f052c604e632f2fb60381bf61a520"><!-- [tl! add] -->
```
