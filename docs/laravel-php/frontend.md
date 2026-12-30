# 前端

- [简介](#introduction)
- [使用PHP](#using-php)
    - [PHP和Blade](#php-and-blade)
    - [Livewire](#livewire)
    - [入门套件](#php-starter-kits)
- [使用 React、Svelte 或 Vue](#using-react-svelte-or-vue)
    - [Inertia](#inertia)
    - [入门套件](#inertia-starter-kits)
- [捆绑资源](#bundling-assets)

<a name="introduction"></a>
## 简介

Laravel是一个后端框架，提供构建现代 Web 应用程序所需的所有功能，例如[路由](/docs/{{version}}/routing)、[验证](/docs/{{version}}/validation)、[缓存](/docs/{{version}}/cache)、[队列](/docs/{{version}}/queues)、[文件存储](/docs/{{version}}/filesystem) 等。然而，我们认为为开发人员提供良好的全栈体验非常重要，包括构建应用程序前端的强大方法。

使用Laravel构建应用程序时，有两种主要方法来处理前端开发，您选择哪种方法取决于您是想利用PHP还是使用 React、Svelte 和 Vue 等 JavaScript 框架来构建前端。我们将在下面讨论这两个选项，以便您可以就应用程序前端开发的最佳方法做出明智的决定。

<a name="using-php"></a>
## 使用PHP

<a name="php-and-blade"></a>
### PHP和Blade

过去，大多数PHP应用程序使用简单的 HTML 模板将 HTML 呈现给浏览器，模板中散布着PHP `echo`语句，这些语句呈现在请求期间从数据库检索的数据：

```blade
<div>
    <?php foreach ($users as $user): ?>
        Hello, <?php echo $user->name; ?> <br />
    <?php endforeach; ?>
</div>
```

在Laravel中，这种渲染HTML的方式仍然可以使用[视图](/docs/{{version}}/views)和[Blade](/docs/{{version}}/blade)来实现。 Blade是一种极其轻量级的模板语言，为显示数据、迭代数据等提供方便、简短的语法：

```blade
<div>
    @foreach ($users as $user)
        Hello, {{ $user->name }} <br />
    @endforeach
</div>
```

当以这种方式构建应用程序时，表单提交和其他页面交互通常会从服务器接收一个全新的 HTML 文档，并且整个页面由浏览器重新呈现。即使在今天，许多应用程序可能非常适合使用简单的Blade模板以这种方式构建其前端。

<a name="growing-expectations"></a>
#### 不断增长的期望

然而，随着用户对 Web 应用程序的期望已经成熟，许多开发人员发现需要构建更动态的前端以及更精致的交互。有鉴于此，一些开发人员选择开始使用 React、Svelte 和 Vue 等 JavaScript 框架构建应用程序的前端。

其他人更喜欢坚持使用他们熟悉的后端语言，他们开发了允许构建现代 Web 应用程序 UI 的解决方案，同时仍然主要使用他们选择的后端语言。例如，在[导轨](https://rubyonrails.org/)生态系统中，这就催生了[涡轮](https://turbo.hotwired.dev/)、[热线](https://hotwired.dev/)、[刺激](https://stimulus.hotwired.dev/)等库的创建。

在Laravel生态系统中，主要使用PHP创建现代动态前端的需求导致了[Laravel Livewire](https://livewire.laravel.com)和[Alpine.js](https://alpinejs.dev/)的创建。

<a name="livewire"></a>
### Livewire

[Laravel Livewire](https://livewire.laravel.com)是一个用于构建Laravel驱动的前端的框架，它感觉动态、现代、活跃，就像使用现代 JavaScript 框架（如 React、Svelte 和 Vue）构建的前端一样。

使用Livewire时，您将创建Livewire“组件”，用于呈现 UI 的离散部分，并公开可从应用程序前端调用和交互的方法和数据。例如，一个简单的“计数器”组件可能如下所示：

```php
<?php

use Livewire\Component;

new class extends Component
{
    public $count = 0;

    public function increment()
    {
        $this->count++;
    }
};
?>

<div>
    <button wire:click="increment">+</button>
    <h1>{{ $count }}</h1>
</div>

```

正如您所看到的，Livewire使您能够编写新的 HTML 属性，例如连接Laravel应用程序的前端和后端的`wire:click`。此外，您可以使用简单的Blade表达式来渲染组件的当前状态。

对于许多人来说，Livewire与Laravel一起彻底改变了前端开发，使他们能够在构建现代、动态 Web 应用程序的同时保持在Laravel的舒适感中。通常，使用Livewire的开发人员也会利用[Alpine.js](https://alpinejs.dev/)将 JavaScript 仅在需要的地方“撒”到他们的前端，例如为了渲染对话框窗口。

如果您刚接触Laravel，我们建议您熟悉一下[视图](/docs/{{version}}/views)和[Blade](/docs/{{version}}/blade)的基本用法。然后，咨询官方[Laravel Livewire 文档](https://livewire.laravel.com/docs)，了解如何通过交互式Livewire组件将您的应用程序提升到一个新的水平。

<a name="php-starter-kits"></a>
### 入门套件

如果您想使用PHP和Livewire构建您的前端，您可以利用我们的[Livewire 入门套件](/docs/{{version}}/starter-kits)来启动您的应用程序的开发。

<a name="using-react-svelte-or-vue"></a>
## 使用 React、Svelte 或 Vue

尽管可以使用Laravel和Livewire构建现代前端，但许多开发人员仍然更喜欢利用 React、Svelte 或 Vue 等 JavaScript 框架的强大功能。这使得开发人员能够利用通过 NPM 提供的丰富的 JavaScript 包和工具生态系统。

然而，如果没有额外的工具，将Laravel与 React、Svelte 或 Vue 配对将使我们需要解决各种复杂的问题，例如客户端路由、数据填充作用和身份验证。客户端路由通常通过使用固执己见的 React / Svelte / Vue 框架（例如[下一步](https://nextjs.org/)和[努克斯特](https://nuxt.com/)）来简化；然而，当将像Laravel这样的后端框架与这些前端框架配对时，数据水化和身份验证仍然是需要解决的复杂而繁琐的问题。

此外，开发人员需要维护两个独立的代码存储库，通常需要协调两个存储库之间的维护、发布和部署。虽然这些问题并非无法克服，但我们并不认为这是一种高效或令人愉快的应用程序开发方式。

<a name="inertia"></a>
### Inertia

值得庆幸的是，Laravel提供了两全其美的优点。 [Inertia](https://inertiajs.com)弥合了Laravel应用程序和现代 React、Svelte 或 Vue 前端之间的差距，允许您使用 React、Svelte 或 Vue 构建成熟的现代前端，同时利用Laravel路由和控制器进行路由、数据填充作用和身份验证 - 所有这些都在单个代码存储库中。通过这种方法，您可以享受Laravel和 React / Svelte / Vue 的全部功能，而不会削弱任一工具的功能。

将Inertia安装到Laravel应用程序后，您将像平常一样编写路由和控制器。但是，您将返回一个Inertia页面，而不是从控制器返回Blade模板：

```php
<?php

namespace App\Http\Controllers;

use App\Models\User;
use Inertia\Inertia;
use Inertia\Response;

class UserController extends Controller
{
    /**
     * Show the profile for a given user.
     */
    public function show(string $id): Response
    {
        return Inertia::render('users/show', [
            'user' => User::findOrFail($id)
        ]);
    }
}
```

Inertia页面对应于 React、Svelte 或 Vue 组件，通常存储在应用程序的`resources/js/pages`目录中。通过`Inertia::render`方法给予页面的数据将用于填充页面组件的“props”：

```jsx
import Layout from '@/layouts/authenticated';
import { Head } from '@inertiajs/react';

export default function Show({ user }) {
    return (
        <Layout>
            <Head title="Welcome" />
            <h1>Welcome</h1>
            <p>Hello {user.name}, welcome to Inertia.</p>
        </Layout>
    )
}
```

正如您所看到的，Inertia允许您在构建前端时充分利用 React、Svelte 或 Vue 的强大功能，同时在Laravel驱动的后端和 JavaScript 驱动的前端之间提供一个轻量级的桥梁。

#### 服务器端渲染

如果您因为应用程序需要服务器端渲染而担心深入Inertia，请不要担心。 Inertia优惠[服务器端渲染支持](https://inertiajs.com/server-side-rendering)。而且，当通过[Laravel Cloud](https://cloud.laravel.com)或[Laravel 锻造](https://forge.laravel.com)部署应用程序时，可以轻松确保Inertia的服务器端渲染进程始终运行。

<a name="inertia-starter-kits"></a>
### 入门套件

如果您想使用Inertia和 React / Svelte / Vue 构建前端，您可以利用我们的[React、Svelte 或 Vue 应用程序入门套件](/docs/{{version}}/starter-kits)来启动您的应用程序的开发。所有这些入门套件都使用Inertia、React / Svelte / Vue、[Tailwind](https://tailwindcss.com)和[Vite](https://vitejs.dev)构建您的应用程序的后端和前端身份验证流程，以便您可以开始构建您的下一个伟大想法。

<a name="bundling-assets"></a>
## 捆绑资源

无论您选择使用Blade和Livewire还是React / Svelte / Vue和Inertia来开发前端，您都可能需要将应用程序的CSS捆绑到生产就绪的资源中。当然，如果您选择使用 React、Svelte 或 Vue 构建应用程序的前端，您还需要将组件捆绑到浏览器就绪的 JavaScript 资源中。

默认情况下，Laravel使用[Vite](https://vitejs.dev)来捆绑您的资源。 Vite 在本地开发过程中提供闪电般的快速构建时间和近乎即时的热模块更换 (HMR)。在所有新的Laravel应用程序中，包括使用我们的[入门套件](/docs/{{version}}/starter-kits)的应用程序，您将找到一个`vite.config.js`文件，该文件加载我们的轻量级LaravelVite插件，使Vite与Laravel应用程序一起使用变得很愉快。

开始使用Laravel和Vite的最快方法是使用[我们的应用程序入门套件](/docs/{{version}}/starter-kits)开始应用程序的开发，它通过提供前端和后端身份验证脚手架来启动您的应用程序。

> [!NOTE]
> 关于Laravel使用Vite的更详细文档，请参见我们的[有关捆绑和编译资源的专用文档](/docs/{{version}}/vite)。
