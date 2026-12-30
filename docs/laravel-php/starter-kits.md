# 入门套件

- [简介](#introduction)
- [使用入门工具包创建应用程序](#creating-an-application)
- [可用的入门套件](#available-starter-kits)
    - [React](#react)
    - [Svelte](#svelte)
    - [Vue](#vue)
    - [Livewire](#livewire)
- [入门套件定制](#starter-kit-customization)
    - [React](#react-customization)
    - [Svelte](#svelte-customization)
    - [Vue](#vue-customization)
    - [Livewire](#livewire-customization)
- [身份认证](#authentication)
    - [启用和禁用功能](#enabling-and-disabling-features)
    - [自定义用户创建和密码重置](#customizing-actions)
    - [双因素身份验证](#two-factor-authentication)
    - [限流](#rate-limiting)
- [团队](#teams)
- [WorkOS AuthKit 身份验证](#workos)
    - [配置您的 WorkOS 入门套件](#configuring-your-workos-starter-kit)
- [Inertia SSR](#inertia-ssr)
- [社区维护的入门套件](#community-maintained-starter-kits)
- [常见问题解答](#faqs)

<a name="introduction"></a>
## 简介

为了让您抢占先机构建新的Laravel应用程序，我们很高兴提供[应用入门套件](https://laravel.com/starter-kits)。这些入门工具包让您在构建下一个Laravel应用程序时占据先机，并包括注册和验证应用程序用户所需的路由、控制器和视图。入门套件使用[Laravel 强化](/docs/{{version}}/fortify)来提供身份验证。

虽然欢迎您使用这些入门套件，但它们不是必需的。您只需安装Laravel的新副本即可从头开始构建自己的应用程序。不管怎样，我们知道您会创造出伟大的东西！

<a name="creating-an-application"></a>
## 使用入门工具包创建应用程序

要使用我们的入门套件之一创建新的Laravel应用程序，您应该首先[安装PHP和LaravelCLI](/docs/{{version}}/installation#installing-php)。如果您已经安装了PHP和Composer，您可以直接安装LaravelCLI：

```shell tab=macOS / Linux
curl -fsSL https://laravel.com/install.sh | sh
```

```powershell tab=Windows PowerShell
powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"
```

然后，使用LaravelCLI 创建一个新的Laravel应用程序。 CLI 将提示您选择语言和首选入门工具包：

```shell
laravel new my-app
```

创建Laravel应用程序后，您只需通过 NPM 安装其前端依赖项并启动Laravel开发服务器：

```shell
cd my-app
npm install && npm run build
composer run dev
```

一旦您启动了Laravel开发服务器，您的应用程序就可以在您的网络浏览器[http://localhost:8000](http://localhost:8000)中访问。

<a name="available-starter-kits"></a>
## 可用的入门套件

<a name="react"></a>
### React

我们的 React 入门套件为使用[Inertia](https://inertiajs.com)构建带有 React 前端的Laravel应用程序提供了一个强大的、现代的起点。

Inertia允许您使用经典的服务器端路由和控制器构建现代的单页 React 应用程序。这让您可以享受 React 的前端强大功能以及Laravel令人难以置信的后端生产力和闪电般快速的 Vite 编译。

React 入门套件利用 React 19、TypeScript、Tailwind 和[shadcn/ui](https://ui.shadcn.com)组件库。

<a name="svelte"></a>
### Svelte

我们的 Svelte 入门套件为使用[Inertia](https://inertiajs.com)构建带有 Svelte 前端的Laravel应用程序提供了一个强大、现代的起点。

Inertia允许您使用经典的服务器端路由和控制器构建现代的单页 Svelte 应用程序。这让您可以享受 Svelte 的前端强大功能以及Laravel令人难以置信的后端生产力和闪电般快速的 Vite 编译。

Svelte 入门套件利用 Svelte 5、TypeScript、Tailwind 和[shadcn-svelte](https://www.shadcn-svelte.com/)组件库。

<a name="vue"></a>
### Vue

我们的 Vue 入门套件为使用[Inertia](https://inertiajs.com)的 Vue 前端构建Laravel应用程序提供了一个很好的起点。

Inertia允许您使用经典的服务器端路由和控制器构建现代的单页 Vue 应用程序。这让您可以享受 Vue 的前端强大功能以及Laravel令人难以置信的后端生产力和闪电般快速的 Vite 编译。

Vue 入门套件利用 Vue Composition API、TypeScript、Tailwind 和[shadcn-vue](https://www.shadcn-vue.com/)组件库。

<a name="livewire"></a>
### Livewire

我们的Livewire入门套件为构建带有[Laravel Livewire](https://livewire.laravel.com)前端的Laravel应用程序提供了完美的起点。

Livewire是一种仅使用PHP构建动态、反应式前端 UI 的强大方法。它非常适合主要使用Blade模板并正在寻找 JavaScript 驱动的 SPA 框架（如 React、Svelte 和 Vue）的更简单替代方案的团队。

Livewire入门套件利用Livewire、Tailwind 和[通量用户界面](https://fluxui.dev)组件库。

<a name="starter-kit-customization"></a>
## 入门套件定制

<a name="react-customization"></a>
### React

我们的 React 入门套件由Inertia3、React 19、Tailwind 4 和[shadcn/ui](https://ui.shadcn.com)构建。与我们所有的入门套件一样，所有后端和前端代码都存在于您的应用程序中，以允许完全自定义。

大部分前端代码位于`resources/js`目录下。您可以自由修改任何代码来自定义应用程序的外观和行为：

```text
resources/js/
├── components/    # Reusable React components
├── hooks/         # React hooks
├── layouts/       # Application layouts
├── lib/           # Utility functions and configuration
├── pages/         # Page components
└── types/         # TypeScript definitions
```

要发布其他shadcn组件，请先[找到您要发布的组件](https://ui.shadcn.com)。然后，使用`npx`发布组件：

```shell
npx shadcn@latest add switch
```

本例中，该命令会将 Switch 组件发布到`resources/js/components/ui/switch.tsx`。组件发布后，您可以在任何页面中使用它：

```jsx
import { Switch } from "@/components/ui/switch"

const MyPage = () => {
  return (
    <div>
      <Switch />
    </div>
  );
};

export default MyPage;
```

<a name="react-available-layouts"></a>
#### 可用布局

React 入门套件包括两种不同的主要布局供您选择：“侧边栏”布局和“标题”布局。侧边栏布局是默认的，但您可以通过修改在应用程序的`resources/js/layouts/app-layout.tsx`文件顶部导入的布局来切换到标题布局：

```js
import AppLayoutTemplate from '@/layouts/app/app-sidebar-layout'; // [tl! remove]
import AppLayoutTemplate from '@/layouts/app/app-header-layout'; // [tl! add]
```

<a name="react-sidebar-variants"></a>
#### 侧边栏变体

侧边栏布局包括三种不同的变体：默认侧边栏变体、“插入”变体和“浮动”变体。您可以通过修改`resources/js/components/app-sidebar.tsx`组件来选择您最喜欢的变体：

```text
<Sidebar collapsible="icon" variant="sidebar"> [tl! remove]
<Sidebar collapsible="icon" variant="inset"> [tl! add]
```

<a name="react-authentication-page-layout-variants"></a>
#### 身份验证页面布局变体

React 入门套件中包含的身份验证页面（例如登录页面和注册页面）也提供了三种不同的布局变体：“simple”、“card”和“split”。

要更改您的身份验证布局，请修改在应用程序的`resources/js/layouts/auth-layout.tsx`文件顶部导入的布局：

```js
import AuthLayoutTemplate from '@/layouts/auth/auth-simple-layout'; // [tl! remove]
import AuthLayoutTemplate from '@/layouts/auth/auth-split-layout'; // [tl! add]
```

<a name="svelte-customization"></a>
### Svelte

我们的 Svelte 入门套件由Inertia3、Svelte 5、Tailwind 和[shadcn-svelte](https://www.shadcn-svelte.com/)组成。与我们所有的入门套件一样，所有后端和前端代码都存在于您的应用程序中，以允许完全自定义。

大部分前端代码位于`resources/js`目录下。您可以自由修改任何代码来自定义应用程序的外观和行为：

```text
resources/js/
├── components/    # Reusable Svelte components
├── layouts/       # Application layouts
├── lib/           # Utility functions and configuration and Svelte rune modules
├── pages/         # Page components
└── types/         # TypeScript definitions
```

要发布其他 shadcn-svelte 组件，请先[找到您要发布的组件](https://www.shadcn-svelte.com)。然后，使用`npx`发布组件：

```shell
npx shadcn-svelte@latest add switch
```

本例中，该命令会将 Switch 组件发布到`resources/js/components/ui/switch/switch.svelte`。组件发布后，您可以在任何页面中使用它：

```svelte
<script lang="ts">
    import { Switch } from '@/components/ui/switch'
</script>

<div>
    <Switch />
</div>
```

<a name="svelte-available-layouts"></a>
#### 可用布局

Svelte 入门套件包括两种不同的主要布局供您选择：“侧边栏”布局和“标题”布局。侧边栏布局是默认的，但您可以通过修改在应用程序的`resources/js/layouts/AppLayout.svelte`文件顶部导入的布局来切换到标题布局：

```js
import AppLayout from '@/layouts/app/AppSidebarLayout.svelte'; // [tl! remove]
import AppLayout from '@/layouts/app/AppHeaderLayout.svelte'; // [tl! add]
```

<a name="svelte-sidebar-variants"></a>
#### 侧边栏变体

侧边栏布局包括三种不同的变体：默认侧边栏变体、“插入”变体和“浮动”变体。您可以通过修改`resources/js/components/AppSidebar.svelte`组件来选择您最喜欢的变体：

```text
<Sidebar collapsible="icon" variant="sidebar"> [tl! remove]
<Sidebar collapsible="icon" variant="inset"> [tl! add]
```

<a name="svelte-authentication-page-layout-variants"></a>
#### 身份验证页面布局变体

Svelte 入门套件中包含的身份验证页面（例如登录页面和注册页面）还提供三种不同的布局变体：“简单”、“卡片”和“拆分”。

要更改您的身份验证布局，请修改在应用程序的`resources/js/layouts/AuthLayout.svelte`文件顶部导入的布局：

```js
import AuthLayout from '@/layouts/auth/AuthSimpleLayout.svelte'; // [tl! remove]
import AuthLayout from '@/layouts/auth/AuthSplitLayout.svelte'; // [tl! add]
```

<a name="vue-customization"></a>
### Vue

我们的 Vue 入门套件由Inertia3、Vue 3 Composition API、Tailwind 和[shadcn-vue](https://www.shadcn-vue.com/)构建。与我们所有的入门套件一样，所有后端和前端代码都存在于您的应用程序中，以允许完全自定义。

大部分前端代码位于`resources/js`目录下。您可以自由修改任何代码来自定义应用程序的外观和行为：

```text
resources/js/
├── components/    # Reusable Vue components
├── composables/   # Vue composables / hooks
├── layouts/       # Application layouts
├── lib/           # Utility functions and configuration
├── pages/         # Page components
└── types/         # TypeScript definitions
```

要发布其他 shadcn-vue 组件，请先[找到您要发布的组件](https://www.shadcn-vue.com)。然后，使用`npx`发布组件：

```shell
npx shadcn-vue@latest add switch
```

本例中，该命令会将 Switch 组件发布到`resources/js/components/ui/Switch.vue`。组件发布后，您可以在任何页面中使用它：

```vue
<script setup lang="ts">
import { Switch } from '@/components/ui/switch'
</script>

<template>
    <div>
        <Switch />
    </div>
</template>
```

<a name="vue-available-layouts"></a>
#### 可用布局

Vue 入门套件包括两种不同的主要布局供您选择：“侧边栏”布局和“标题”布局。侧边栏布局是默认的，但您可以通过修改在应用程序的`resources/js/layouts/AppLayout.vue`文件顶部导入的布局来切换到标题布局：

```js
import AppLayout from '@/layouts/app/AppSidebarLayout.vue'; // [tl! remove]
import AppLayout from '@/layouts/app/AppHeaderLayout.vue'; // [tl! add]
```

<a name="vue-sidebar-variants"></a>
#### 侧边栏变体

侧边栏布局包括三种不同的变体：默认侧边栏变体、“插入”变体和“浮动”变体。您可以通过修改`resources/js/components/AppSidebar.vue`组件来选择您最喜欢的变体：

```text
<Sidebar collapsible="icon" variant="sidebar"> [tl! remove]
<Sidebar collapsible="icon" variant="inset"> [tl! add]
```

<a name="vue-authentication-page-layout-variants"></a>
#### 身份验证页面布局变体

Vue 入门套件中包含的身份验证页面（例如登录页面和注册页面）还提供三种不同的布局变体：“简单”、“卡片”和“拆分”。

要更改您的身份验证布局，请修改在应用程序的`resources/js/layouts/AuthLayout.vue`文件顶部导入的布局：

```js
import AuthLayout from '@/layouts/auth/AuthSimpleLayout.vue'; // [tl! remove]
import AuthLayout from '@/layouts/auth/AuthSplitLayout.vue'; // [tl! add]
```

<a name="livewire-customization"></a>
### Livewire

我们的Livewire入门套件由Livewire4、Tailwind 和[通量用户界面](https://fluxui.dev/)组成。与我们所有的入门套件一样，所有后端和前端代码都存在于您的应用程序中，以允许完全自定义。

大部分前端代码位于`resources/views`目录下。您可以自由修改任何代码来自定义应用程序的外观和行为：

```text
resources/views
├── components            # Reusable components
├── flux                  # Customized Flux components
├── layouts               # Application layouts
├── pages                 # Livewire pages
├── partials              # Reusable Blade partials
├── dashboard.blade.php   # Authenticated user dashboard
├── welcome.blade.php     # Guest user welcome page
```

<a name="livewire-available-layouts"></a>
#### 可用布局

Livewire入门工具包包括两种不同的主要布局供您选择：“侧边栏”布局和“标题”布局。侧边栏布局是默认布局，但您可以通过修改应用程序的`resources/views/layouts/app.blade.php`文件使用的布局来切换到标题布局。另外，您应该在主 Flux 组件中添加`container`属性：

```blade
<x-layouts::app.header>
    <flux:main container>
        {{ $slot }}
    </flux:main>
</x-layouts::app.header>
```

<a name="livewire-authentication-page-layout-variants"></a>
#### 身份验证页面布局变体

Livewire入门套件中包含的身份验证页面，例如登录页面和注册页面，也提供三种不同的布局变体：“简单”、“卡片”和“拆分”。

要更改您的身份验证布局，请修改应用程序的`resources/views/layouts/auth.blade.php`文件使用的布局：

```blade
<x-layouts::auth.split>
    {{ $slot }}
</x-layouts::auth.split>
```

<a name="authentication"></a>
## 身份认证

所有入门套件都使用[Laravel 强化](/docs/{{version}}/fortify)来处理身份验证。 Fortify 提供用于登录、注册、密码重置、电子邮件验证等的路由、控制器和逻辑。

Fortify 根据应用程序的`config/fortify.php`配置文件中启用的功能自动注册以下身份验证路由：

<div class="overflow-auto">

| 路由                              | 方法 | 描述                         |
| ---------------------------------- | ------ | ----------------------------------- |
| `/login`                           | `GET`    | 显示登录表单                  |
| `/login`                           | `POST`   | 验证用户身份                   |
| `/logout`                          | `POST`   | 注销用户                        |
| `/register`                        | `GET`    | 显示登记表           |
| `/register`                        | `POST`   | 创建新用户                     |
| `/forgot-password`                 | `GET`    | 显示密码重置申请表 |
| `/forgot-password`                 | `POST`   | 发送密码重置链接            |
| `/reset-password/{token}`          | `GET`    | 显示密码重置表单         |
| `/reset-password`                  | `POST`   | 更新密码                     |
| `/email/verify`                    | `GET`    | 显示电子邮件验证通知   |
| `/email/verify/{id}/{hash}`        | `GET`    | 验证电子邮件地址                |
| `/email/verification-notification` | `POST`   | 重新发送验证邮件           |
| `/user/confirm-password`           | `GET`    | 显示密码确认表单  |
| `/user/confirm-password`           | `POST`   | 确认密码                    |
| `/two-factor-challenge`            | `GET`    | 显示 2FA 挑战表          |
| `/two-factor-challenge`            | `POST`   | 验证 2FA 代码                     |

</div>

`php artisan route:list` Artisan命令可用于显示应用程序中的所有路由。

<a name="enabling-and-disabling-features"></a>
### 启用和禁用功能

您可以控制在应用程序的`config/fortify.php`配置文件中启用哪些 Fortify 功能：

```php
use Laravel\Fortify\Features;

'features' => [
    Features::registration(),
    Features::resetPasswords(),
    Features::emailVerification(),
    Features::twoFactorAuthentication([
        'confirm' => true,
        'confirmPassword' => true,
    ]),
],
```

要禁用某个功能，请注释掉该功能条目或从`features`数组中删除该功能条目。例如，删除`Features::registration()`即可禁用公共注册。

当使用[React](#react)、[Svelte](#svelte)或[Vue](#vue)入门套件时，您还需要在前端代码中删除对禁用功能的路由的任何引用。例如，如果您禁用电子邮件验证，则应该删除 React、Svelte 或 Vue 组件中对`verification`路由的导入和引用。这是必要的，因为这些入门套件使用 Wayfinder 进行类型安全路由，该路由会在构建时生成路由定义。如果您引用不再存在的路由，您的应用程序将无法构建。

<a name="customizing-actions"></a>
### 自定义用户创建和密码重置

当用户注册或重置密码时，Fortify 会调用位于应用程序的`app/Actions/Fortify`目录中的操作类：

<div class="overflow-auto">

| 文件                          | 描述                           |
| ----------------------------- | ------------------------------------- |
| `CreateNewUser.php`           | 验证并创建新用户       |
| `ResetUserPassword.php`       | 验证和更新用户密码  |
| `PasswordValidationRules.php` | 定义密码验证规则     |

</div>

例如，要自定义应用程序的注册逻辑，您应该编辑`CreateNewUser`操作：

```php
public function create(array $input): User
{
    Validator::make($input, [
        'name' => ['required', 'string', 'max:255'],
        'email' => ['required', 'email', 'max:255', 'unique:users'],
        'phone' => ['required', 'string', 'max:20'], // [tl! add]
        'password' => $this->passwordRules(),
    ])->validate();

    return User::create([
        'name' => $input['name'],
        'email' => $input['email'],
        'phone' => $input['phone'], // [tl! add]
        'password' => Hash::make($input['password']),
    ]);
}
```

<a name="two-factor-authentication"></a>
### 双因素身份验证

入门套件包括内置的双因素身份验证 (2FA)，允许用户使用任何兼容 TOTP 的身份验证器应用程序来保护其帐户。默认情况下，通过应用程序的`config/fortify.php`配置文件中的`Features::twoFactorAuthentication()`启用 2FA。

`confirm`选项要求用户在完全启用 2FA 之前验证代码，而`confirmPassword`选项要求用户在启用或禁用 2FA 之前确认密码。详细内容请参见[Fortify 的双因素身份验证文档](/docs/{{version}}/fortify#two-factor-authentication)。

<a name="rate-limiting"></a>
### 限流

速率限制可防止暴力破解和重复登录尝试压垮您的身份验证端点。您可以在应用程序的`FortifyServiceProvider`中自定义Fortify的速率限制行为：

```php
use Illuminate\Support\Facades\RateLimiter;
use Illuminate\Cache\RateLimiting\Limit;

RateLimiter::for('login', function ($request) {
    return Limit::perMinute(5)->by($request->email.$request->ip());
});
```

<a name="teams"></a>
## 团队

React、Svelte、Vue 和Livewire入门套件也可以在团队支持下生成。启用团队功能后，每个用户都属于一个或多个团队，并且拥有一个当前团队。在注册过程中，新用户将自动获得一个个人团队。入门套件还包括用于创建团队、在团队之间切换、邀请成员和更新团队详细信息的团队管理屏幕。

当路由的范围限定为当前团队时，当前团队的 slug 将包含在 URL 中。例如仪表盘路由变为`/{current_team}/dashboard`，而团队管理页面则使用`settings/teams/{team}`等路由。当使用`{current_team}`和`{team}`路由参数时，入门套件会在允许访问路由之前自动确保经过身份验证的用户属于所请求的团队。

为了更方便地生成团队感知 URL，入门套件为经过身份验证的用户的当前团队注册 URL 默认值。这允许对诸如`route('dashboard')`之类的助手的调用自动包含当前团队的 slug。当用户登录、注册或切换团队时，入门工具包会更新当前团队并刷新这些 URL 默认值，以便生成的链接继续使用正确的团队上下文。

创建或重命名团队时，入门套件还可以防止用户选择可能产生不安全或冲突的路由段的保留名称。例如，可能不会使用与路由前缀冲突的名称，例如`settings`、`login`或`dashboard`。

<a name="workos"></a>
## WorkOS AuthKit 身份验证

默认情况下，React、Svelte、Vue 和Livewire入门套件都使用Laravel的内置身份验证系统来提供登录、注册、密码重置、电子邮件验证等功能。此外，我们还为每个入门套件提供[WorkOS AuthKit](https://authkit.com)动力变体，它提供：

<div class="content-list" markdown="1">

- 社交身份验证（Google、Microsoft、GitHub 和 Apple）
- 密钥认证
- 基于电子邮件的“Magic Auth”
- SSO

</div>

使用 WorkOS 作为您的身份验证提供商[需要 WorkOS 帐户](https://workos.com)。 WorkOS 为每月最多 100 万活跃用户的应用程序提供免费身份验证。

要使用 WorkOS AuthKit 作为应用程序的身份验证提供程序，请在通过`laravel new`创建新的入门套件支持的应用程序时选择 WorkOS 选项。

<a name="configuring-your-workos-starter-kit"></a>
### 配置您的 WorkOS 入门套件

使用 WorkOS 支持的入门套件创建新应用程序后，您应该在应用程序的`.env`文件中设置`WORKOS_CLIENT_ID`、`WORKOS_API_KEY`和`WORKOS_REDIRECT_URL`环境变量。这些变量应与 WorkOS 仪表板中为您的应用程序提供的值相匹配：

```ini
WORKOS_CLIENT_ID=your-client-id
WORKOS_API_KEY=your-api-key
WORKOS_REDIRECT_URL="${APP_URL}/authenticate"
```

此外，您应该在 WorkOS 仪表板中配置应用程序主页 URL。用户退出您的应用程序后将被重定向到此 URL。

<a name="configuring-authkit-authentication-methods"></a>
#### 配置AuthKit认证方法

使用 WorkOS 支持的入门套件时，我们建议您在应用程序的 WorkOS AuthKit 配置设置中禁用“电子邮件 + 密码”身份验证，从而允许用户仅通过社交身份验证提供商、密钥、“Magic Auth”和 SSO 进行身份验证。这允许您的应用程序完全避免处理用户密码。

<a name="configuring-authkit-session-timeouts"></a>
#### 配置 AuthKit 会话超时

此外，我们建议您配置 WorkOS AuthKit 会话不活动超时，以匹配Laravel应用程序配置的会话超时阈值（通常为两个小时）。

<a name="inertia-ssr"></a>
### Inertia SSR

React、Svelte 和 Vue 入门套件与Inertia的[服务器端渲染](https://inertiajs.com/server-side-rendering)功能兼容。要为您的应用程序构建InertiaSSR 兼容包，请运行`build:ssr`命令：

```shell
npm run build:ssr
```

为了方便起见，还可以使用`composer dev:ssr`命令。在为您的应用程序构建 SSR 兼容包后，此命令将启动Laravel开发服务器和InertiaSSR 服务器，允许您使用Inertia的服务器端渲染引擎在本地测试您的应用程序：

```shell
composer dev:ssr
```

<a name="community-maintained-starter-kits"></a>
### 社区维护的入门套件

使用Laravel安装程序创建新的Laravel应用程序时，您可以将 Packagist 上提供的任何社区维护的入门工具包提供给`--using`标志：

```shell
laravel new my-app --using=example/starter-kit
```

<a name="creating-starter-kits"></a>
#### 创建入门套件

为了确保您的入门工具包可供其他人使用，您需要将其发布到[包装学家](https://packagist.org)。您的入门工具包应在其`.env.example`文件中定义所需的环境变量，并且任何必要的安装后命令应在入门工具包的`composer.json`文件的`post-create-project-cmd`数组中列出。

<a name="faqs"></a>
### 常见问题解答

<a name="faq-upgrade"></a>
#### 我该如何升级？

每个入门套件都为您的下一个应用提供了坚实的起点。拥有代码的完全所有权，您可以完全按照您的设想调整、定制和构建您的应用程序。但是，无需更新入门套件本身。

<a name="faq-enable-email-verification"></a>
#### 如何启用电子邮件验证？

可以通过取消注释`App/Models/User.php`模型中的`MustVerifyEmail`导入并确保模型实现`MustVerifyEmail`接口来添加电子邮件验证：

```php
<?php

namespace App\Models;

use Illuminate\Contracts\Auth\MustVerifyEmail;
// ...

class User extends Authenticatable implements MustVerifyEmail
{
    // ...
}
```

注册后，用户将收到一封验证电子邮件。要在验证用户的电子邮件地址之前限制对某些路由的访问，请将`verified`中间件添加到路由中：

```php
Route::middleware(['auth', 'verified'])->group(function () {
    Route::get('dashboard', function () {
        return Inertia::render('dashboard');
    })->name('dashboard');
});
```

> [!NOTE]
> 使用入门套件的[工作操作系统](#workos)变体时不需要电子邮件验证。

<a name="faq-modify-email-template"></a>
#### 如何修改默认电子邮件模板？

您可能需要自定义默认电子邮件模板以更好地与您的应用程序的品牌保持一致。要修改此模板，您应该使用以下命令将电子邮件视图发布到您的应用程序：

```shell
php artisan vendor:publish --tag=laravel-mail
```

这样就会在`resources/views/vendor/mail`生成几个文件。您可以修改这些文件中的任何一个以及`resources/views/vendor/mail/themes/default.css`文件来更改默认电子邮件模板的外观和外观。
