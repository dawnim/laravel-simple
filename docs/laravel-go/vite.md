# 资源构建（Vite）

- [简介](#introduction)
- [运行 Vite](#running-vite)
- [加载脚本和样式](#loading-your-scripts-and-styles)
- [处理静态资源](#processing-static-assets)
    - [在 JavaScript 和 CSS 中](#in-javascript-and-css)
    - [在视图中](#in-views)
- [通过 CDN 提供资源](#serving-assets-from-a-cdn)
- [环境变量](#environment-variables)
- [内容安全策略](#content-security-policy)
    - [子资源完整性](#subresource-integrity)
- [在测试中使用 Vite](#vite-in-tests)

<a name="introduction"></a>
## 简介

[Vite](https://vite.dev)是一个前端构建工具。当您编写 TypeScript、JSX 或 Tailwind CSS 时，浏览器无法运行它们，因此必须将源文件转换为纯 JavaScript 和 CSS。当您开发时，Vite 会动态执行此操作，并在您保存时更新您打开的页面。对于生产，Vite 将您的资源捆绑到文件中，其名称会随着内容的变化而变化，因此访问者的浏览器永远不会保留陈旧的副本。

[新应用](installation.md)附带针对 React、TypeScript、Tailwind CSS 和[Inertia](inertia.md)设置的 Vite。你的脚本位于`resources/js`，你的样式位于`resources/css`，`vite.config.ts`配置 Laravel 的 Vite 插件。 Laravel 会读取 Vite 构建的内容，因此您的视图会在开发和生产中加载正确的文件，而无需进行任何更改。

<a name="running-vite"></a>
## 运行 Vite

当您处理应用程序时，运行`laravel dev`。它会与您的应用程序一起启动 Vite 的开发服务器，并且 Vite 会监视`resources`目录，因此您对脚本和样式的编辑会立即显示在浏览器中。当您保存视图或应用程序使用新代码重新启动时，Laravel 还会重新加载页面。要了解更多信息，请查看安装指南的[运行应用程序](installation.md#running-the-application)部分。如果您想单独运行 Vite，请运行`npm run dev:vite`。

在部署之前，构建用于生产的资源：

```shell
npm run build
```

Vite将构建写入`public/build`。该构建包含一个清单，它将每个源文件（例如`resources/js/app.tsx`）映射到其版本化副本，并且当您的视图加载资源时，Laravel 会读取该清单。在[调试模式](errors.md#debug-mode)之外，Laravel 仅读取一次清单，因此在重建后重新启动您的应用程序。

<a name="loading-your-scripts-and-styles"></a>
## 加载脚本和样式

Vite 从入口点构建您的资源，这些入口点是您的页面直接加载的文件。每个入口点都会导入其余的脚本和样式。新应用程序有两个入口点，在插件的`input`选项中的`vite.config.ts`中列出：

```ts
laravel({
    input: ['resources/css/app.css', 'resources/js/app.tsx'],
}),
```

要加载页面上的入口点，请在布局的`<head>`中调用`vite`。当开发服务器运行时，`vite`写入指向服务器的`<script>`和`<link>`标签。否则，标签会指向您的构建，并且它们包含每个脚本导入的 CSS：

```html
<!-- resources/views/layout.html -->

<!DOCTYPE html>
<html lang="en">
    <head>
        {{head}}
        {{viteReactRefresh}}
        {{vite "resources/css/app.css" "resources/js/app.tsx"}}
    </head>
    <body>
        {{block "content" .}}{{end}}
    </body>
</html>
```

`viteReactRefresh`开启React Fast Refresh，它可以在不丢失其状态的情况下更新组件。它只在开发服务器运行时编写脚本，并且必须位于`vite`之前。如果您不使用 React，请忽略它。如果您的应用程序使用 Inertia，它的[根视图](inertia.md#the-root-view)会使用这两个相同的帮助程序加载您的脚本。

> [!NOTE]
> 在您运行`npm run build`或启动开发服务器之前，`vite`会写入 HTML 注释来代替标签并记录警告。如果页面显示没有样式，请检查您是否已构建资源。

<a name="processing-static-assets"></a>
## 处理静态资源

您的图像和字体也会不时发生变化，版本化名称可以让浏览器永久缓存每个版本。 Vite 对您的脚本、样式或视图通过 Vite 引用的每个文件进行版本控制。您通过绝对路径链接的`public`中的文件（例如`/favicon.ico`）会跳过 Vite，Laravel 按原样提供该文件。

<a name="in-javascript-and-css"></a>
### 在 JavaScript 和 CSS 中

当您在脚本中导入图像，或通过 CSS 中的相对路径引用图像时，Vite 会在构建中放置一个版本控制副本。例如，页面组件可能会从`resources/images`导入 Laravel 徽标：

```tsx
import laravel from '../../images/laravel.svg';

export default function Welcome() {
    return <img src={laravel} alt="Laravel" />;
}
```

相对路径从包含它的文件开始，因此`resources/js/pages`中的文件中的`../../images`指向`resources/images`。

<a name="in-views"></a>
### 在视图中

您的视图可能也需要版本化文件，例如布局中的徽标。视图无法像脚本那样导入文件，因此请通过插件的`assets`选项告诉 Vite 您的视图使用哪些文件：

```ts
laravel({
    input: ['resources/css/app.css', 'resources/js/app.tsx'],
    assets: ['resources/images/**', 'resources/fonts/**'],
}),
```

下一个`npm run build`版本这些文件。在视图中，`viteAsset`返回文件的 URL（给定应用程序中的文件路径）：

```html
<img src="{{viteAsset "resources/images/logo.png"}}" alt="Acme">
```

当开发服务器运行时，`viteAsset`返回文件的服务器 URL。如果构建没有该文件，例如`assets`之外的文件或自上次构建以来添加的文件，渲染将失败并出现命名该文件的错误。 `viteAsset`不需要请求，因此它也适用于[邮件视图](mail.md#mail-views)和任务渲染的视图。

<a name="serving-assets-from-a-cdn"></a>
## 通过 CDN 提供资源

要通过 CDN 提供 Vite 构建的资源，请在执行 `npm run build` 的环境和运行应用的环境中都设置 `ASSET_URL`。

```ini
ASSET_URL=https://cdn.example.com
```

将 `public/build` 上传到 CDN 的 `/build` 目录，同时在服务器上保留清单文件。页面将从 CDN 加载各个文件。

```text
https://cdn.example.com/build/assets/app-4f2a.js
```

CDN 必须允许来自应用的跨域请求，否则浏览器不会运行脚本。

<a name="environment-variables"></a>
## 环境变量

您的脚本有时需要环境中的设置，例如错误跟踪器的公钥。 Vite 也会读取你的`.env`文件，并将名称以`VITE_`开头的变量传递给你的脚本：

```ini
VITE_SENTRY_DSN=https://4f2a9c1b@o1.ingest.sentry.io/7
```

您的脚本从`import.meta.env`读取每个变量：

```ts
const dsn = import.meta.env.VITE_SENTRY_DSN;
```

> [!WARNING]
> 所有`VITE_`变量都会被写入浏览器下载的 JavaScript，切勿在这些变量中保存密钥或其他机密。

<a name="content-security-policy"></a>
## 内容安全策略

[内容安全策略](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP)告诉浏览器页面可以运行哪些脚本。例如，如果攻击者将`<script>`标签放入评论或个人资料中，浏览器将拒绝运行它。严格的策略只允许带有响应随机数的标签，随机数是一个随每个请求而变化的随机值。

要为每个请求提供一个随机数，请编写一个中间件，将`crypto/rand`中的`rand.Text`取一，将其传递给`vite.WithCSPNonce`，并允许在响应的`Content-Security-Policy`标头中使用相同的随机数：

```go
package security

import (
	"crypto/rand"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// ContentSecurityPolicy lets each page run only the scripts that carry
// the request's nonce.
type ContentSecurityPolicy struct{}

func (ContentSecurityPolicy) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	return res.WithHeader(
		"Content-Security-Policy",
		"script-src 'nonce-"+nonce+"' 'strict-dynamic'; object-src 'none'; base-uri 'none'",
	)
}
```

然后将`security.ContentSecurityPolicy`添加到`bootstrap/app.go`的`Middleware`选项中的[全局中间件](middleware.md#global-middleware)中：

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Global.Append(security.ContentSecurityPolicy{})
},
```

`vite` 和 `viteReactRefresh` 生成的标签现在会携带 nonce，例如 `<script type="module" src="/build/assets/app-4f2a.js" nonce="...">`。页面和 Inertia 根视图可以继续加载脚本。Laravel 内置错误页的内联样式和脚本也会带上 nonce。启用 `'strict-dynamic'` 后，浏览器还会运行入口文件导入的脚本。

您在视图中编写的脚本也需要随机数，例如布局中的脚本在页面绘制之前应用访问者的深色主题。 `cspNonce`在任意视图下返回请求的nonce：

```html
<script nonce="{{cspNonce}}">
    document.documentElement.classList.toggle('dark', localStorage.theme === 'dark');
</script>
```

在处理函数或中间件中，`vite.CSPNonce(r)`返回相同的随机数。

<a name="subresource-integrity"></a>
### 子资源完整性

[子资源完整性](https://developer.mozilla.org/en-US/docs/Web/Security/Subresource_Integrity)使浏览器检查它加载的每个脚本和样式表是否是您构建的文件。如果有人在服务器上或在传输到浏览器的过程中更改了文件的副本，则浏览器将拒绝运行该文件。 Vite 的清单不包含浏览器检查的哈希值，但`vite-plugin-manifest-sri`插件添加了它们。安装插件：

```shell
npm install --save-dev vite-plugin-manifest-sri
```

然后将插件添加到`vite.config.ts`：

```ts
import manifestSRI from 'vite-plugin-manifest-sri';

export default defineConfig({
    plugins: [
        laravel({
            // ...
        }),
        manifestSRI(),
    ],
});
```

在下一个`npm run build`之后，`vite`写入的每个标签都带有其文件的`integrity`属性，如`<script type="module" src="/build/assets/app-4f2a.js" integrity="sha384-...">`所示。当开发服务器运行时，标签没有`integrity`属性，因为服务器的文件会在您保存时发生变化。

<a name="vite-in-tests"></a>
## 在测试中使用 Vite

您的测试不需要构建您的资源。如果没有构建，`vite`会写入 HTML 注释，而`viteAsset`会返回一个空 URL，因此您的页面仍然呈现，并且您的断言仍然可以看到其内容。发生这种情况时，两个助手都会记录警告。

如果您已经构建了资源，那么助手将像在生产中一样工作。因此，当页面的`viteAsset`路径不在构建中时，该页面也无法在您的测试中呈现，这会在访问者看到损坏的图像之前捕获路径中的拼写错误。
