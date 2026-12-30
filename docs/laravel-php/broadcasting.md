# 事件广播

- [简介](#introduction)
- [快速入门](#quickstart)
- [服务器端安装](#server-side-installation)
    - [Reverb](#reverb)
    - [推杆通道](#pusher-channels)
    - [阿布利](#ably)
    - [美居酒店](#mercure)
- [客户端安装](#client-side-installation)
    - [Reverb](#client-reverb)
    - [推杆通道](#client-pusher-channels)
    - [阿布利](#client-ably)
    - [美居酒店](#client-mercure)
- [概念概述](#concept-overview)
    - [使用示例应用程序](#using-example-application)
- [定义广播事件](#defining-broadcast-events)
    - [广播名称](#broadcast-name)
    - [广播数据](#broadcast-data)
    - [广播队列](#broadcast-queue)
    - [播出条件](#broadcast-conditions)
    - [广播和数据库事务](#broadcasting-and-database-transactions)
- [授权渠道](#authorizing-channels)
    - [定义授权回调](#defining-authorization-callbacks)
    - [定义通道类别](#defining-channel-classes)
- [广播事件](#broadcasting-events)
    - [仅限其他人](#only-to-others)
    - [自定义连接](#customizing-the-connection)
    - [匿名事件](#anonymous-events)
    - [拯救广播](#rescuing-broadcasts)
- [接收广播](#receiving-broadcasts)
    - [监听事件](#listening-for-events)
    - [离开频道](#leaving-a-channel)
    - [命名空间](#namespaces)
    - [使用 React、Vue 或 Svelte](#using-react-or-vue)
- [存在渠道](#presence-channels)
    - [授权存在通道](#authorizing-presence-channels)
    - [加入状态频道](#joining-presence-channels)
    - [广播到现场频道](#broadcasting-to-presence-channels)
- [加密私人频道](#encrypted-private-channels)
- [模范广播](#model-broadcasting)
    - [示范广播公约](#model-broadcasting-conventions)
    - [监听模型广播](#listening-for-model-broadcasts)
- [客户事件](#client-events)
- [通知](#notifications)

<a name="introduction"></a>
## 简介

在许多现代 Web 应用程序中，WebSocket 用于实现实时、实时更新的用户界面。当服务器上的某些数据更新时，通常会通过 WebSocket 连接发送一条消息以供客户端处理。 WebSocket 提供了一种更有效的替代方案，可以持续轮询应用程序服务器以获取应反映在 UI 中的数据更改。

例如，假设您的应用程序能够将用户的数据导出到 CSV 文件并通过电子邮件发送给他们。然而，创建此 CSV 文件需要几分钟的时间，因此您选择在[队列任务](/docs/{{version}}/queues)内创建并邮寄 CSV。创建 CSV 并将其邮寄给用户后，我们可以使用事件广播来调度由我们应用程序的 JavaScript 接收的`App\Events\UserDataExported`事件。收到事件后，我们可以向用户显示一条消息，表明他们的 CSV 已通过电子邮件发送给他们，而无需他们刷新页面。

为了帮助您构建这些类型的功能，Laravel可以轻松地通过 WebSocket 连接“广播”您的服务器端Laravel [事件](/docs/{{version}}/events)。广播您的Laravel事件允许您在服务器端Laravel应用程序和客户端 JavaScript 应用程序之间共享相同的事件名称和数据。

广播背后的核心概念很简单：客户端连接到前端的命名通道，而您的Laravel应用程序将事件广播到后端的这些通道。这些事件可以包含您希望提供给前端的任何附加数据。

<a name="supported-drivers"></a>
#### 支持的驱动程序

Laravel默认包含[Laravel Reverb](https://reverb.laravel.com)、[推杆通道](https://pusher.com/channels)、[阿布利](https://ably.com)、[美居酒店](https://mercure.rocks)四个服务器端广播驱动供您选择。

> [!NOTE]
> 在深入了解事件广播之前，请确保您已阅读Laravel关于[事件和监听器](/docs/{{version}}/events)的文档。

<a name="quickstart"></a>
## 快速入门

默认情况下，新的Laravel应用程序中不启用广播。您可以使用`install:broadcasting` Artisan命令启用广播：

```shell
php artisan install:broadcasting
```

`install:broadcasting`命令将提示您要使用哪种事件广播服务。此外，它将创建`config/broadcasting.php`配置文件和`routes/channels.php`文件，您可以在其中注册应用程序的广播授权路由和回调。

Laravel支持多种开箱即用的广播驱动程序：[Laravel Reverb](/docs/{{version}}/reverb)、[推杆通道](https://pusher.com/channels)、[阿布利](https://ably.com)、[美居酒店](https://mercure.rocks)和`log`驱动程序，用于本地开发和调试。此外，还包含一个`null`驱动程序，允许您在测试期间禁用广播。 `config/broadcasting.php`配置文件中包含每个驱动程序的配置示例。

您的应用程序的所有事件广播配置都存储在`config/broadcasting.php`配置文件中。如果您的应用程序中不存在该文件，请不要担心；当您运行`install:broadcasting` Artisan命令时就会创建它。

<a name="quickstart-next-steps"></a>
#### 下一步

启用事件广播后，您就可以了解有关[定义广播事件](#defining-broadcast-events)和[监听事件](#listening-for-events)的更多信息。如果你使用Laravel的React、Vue或Svelte[入门套件](/docs/{{version}}/starter-kits)，你可以使用Echo的[使用Echo钩子](#using-react-or-vue)监听事件。

> [!NOTE]
> 在广播任何事件之前，您应该首先配置并运行[队列工作进程](/docs/{{version}}/queues)。所有事件广播都是通过队列任务完成的，因此应用程序的响应时间不会受到广播事件的严重影响。 Mercure 驱动程序是一个例外，因为默认情况下它是[同步广播事件](#mercure-synchronous-broadcasting)。

<a name="server-side-installation"></a>
## 服务器端安装

要开始使用Laravel的事件广播，我们需要在Laravel应用程序中进行一些配置并安装一些软件包。

事件广播是由服务器端广播驱动程序完成的，该驱动程序广播您的Laravel事件，以便LaravelEcho（一个 JavaScript 库）可以在浏览器客户端中接收它们。不用担心 - 我们将逐步完成安装过程的每个部分。

<a name="reverb"></a>
### Reverb

要在使用Reverb作为事件广播者时快速启用对Laravel广播功能的支持，请使用`--reverb`选项调用`install:broadcasting` Artisan命令。这个Artisan命令将安装Reverb所需的Composer和NPM包，并使用适当的变量更新应用程序的`.env`文件：

```shell
php artisan install:broadcasting --reverb
```

<a name="reverb-manual-installation"></a>
#### 手动安装

运行`install:broadcasting`命令时，会提示安装[Laravel Reverb](/docs/{{version}}/reverb)。当然，你也可以使用Composer包管理器手动安装Reverb：

```shell
composer require laravel/reverb
```

软件包安装完成后，您可以运行Reverb的安装命令来发布配置，添加Reverb所需的环境变量，并在您的应用程序中启用事件广播：

```shell
php artisan reverb:install
```

您可以在[Reverb 文档](/docs/{{version}}/reverb)中找到详细的Reverb安装和使用说明。

<a name="pusher-channels"></a>
### 推杆通道

要在使用 Pusher 作为事件广播器时快速启用对Laravel广播功能的支持，请使用`--pusher`选项调用`install:broadcasting` Artisan命令。此Artisan命令将提示您输入 Pusher 凭据，安装 Pusher PHP和 JavaScript SDK，并使用适当的变量更新应用程序的`.env`文件：

```shell
php artisan install:broadcasting --pusher
```

<a name="pusher-manual-installation"></a>
#### 手动安装

要手动安装 Pusher 支持，您应该使用Composer包管理器安装 Pusher ChannelsPHPSDK：

```shell
composer require pusher/pusher-php-server
```

接下来，您应该在`config/broadcasting.php`配置文件中配置您的 Pusher Channels 凭据。此文件中已包含示例 Pusher Channels 配置，使您可以快速指定密钥、机密和应用程序 ID。通常，您应该在应用程序的`.env`文件中配置 Pusher Channels 凭据：

```ini
PUSHER_APP_ID="your-pusher-app-id"
PUSHER_APP_KEY="your-pusher-key"
PUSHER_APP_SECRET="your-pusher-secret"
PUSHER_HOST=
PUSHER_PORT=443
PUSHER_SCHEME="https"
PUSHER_APP_CLUSTER="mt1"
```

`config/broadcasting.php`文件的`pusher`配置还允许您指定Channel支持的附加`options`，例如集群。

然后，在应用程序的`.env`文件中将`BROADCAST_CONNECTION`环境变量设置为`pusher`：

```ini
BROADCAST_CONNECTION=pusher
```

最后，准备安装并配置[Laravel Echo](#client-side-installation)，它将在客户端接收广播事件。

<a name="pusher-manual-installation-encrypted-private-channels"></a>
#### 加密私人频道

如果您打算使用[端到端加密私人通道](#encrypted-private-channels)，则应将包含 Base64 编码的 32 字节密钥的`encryption_master_key_base64`选项添加到`pusher`连接的`options`数组中：

```php
'options' => [
    // ...
    'encryption_master_key_base64' => env('PUSHER_ENCRYPTION_MASTER_KEY'),
],
```

您可以使用`openssl`命令生成合适的密钥：

```shell
openssl rand -base64 32
```

<a name="ably"></a>
### 阿布利

> [!NOTE]
> 下面的文档讨论了如何在“Pusher 兼容性”模式下使用 Ably。然而，Ablly 团队推荐并维护一个能够利用 Ably 提供的独特功能的广播公司和 Echo 客户端。有关使用 Ably 维护的驱动程序的更多信息，请[查阅 Ably 的Laravel广播公司文档](https://github.com/ably/laravel-broadcaster)。

要在使用[阿布利](https://ably.com)作为事件广播者时快速启用对Laravel广播功能的支持，请使用`--ably`选项调用`install:broadcasting` Artisan命令。此Artisan命令将提示您输入 Ably 凭据，安装 Ably PHP和 JavaScript SDK，并使用适当的变量更新应用程序的`.env`文件：

```shell
php artisan install:broadcasting --ably
```

**继续之前，您应该在 Ably 应用程序设置中启用 Pusher 协议支持。您可以在 Ably 应用程序设置仪表板的“协议适配器设置”部分中启用此功能。**

<a name="ably-manual-installation"></a>
#### 手动安装

要手动安装 Ably 支持，您应该使用Composer包管理器安装 AblyPHPSDK：

```shell
composer require ably/pubsub-server
```

> [!NOTE]
> `ably/pubsub-server`包取代`ably/ably-php`包。如果您的应用程序当前正在使用`ably/ably-php`，则应将其替换为`ably/pubsub-server`。如果您的 Ably 配置包含`environment`或`restHost`选项，则应将其替换为`endpoint`选项，因为`ably/pubsub-server`会忽略这些选项。欲了解更多信息，请查阅Able的[升级指南](https://github.com/ably/ably-pubsub-php/blob/main/UPDATING.md)。

接下来，您应该在`config/broadcasting.php`配置文件中配置您的 Ably 凭据。此文件中已包含示例 Ably 配置，使您可以快速指定密钥。通常，该值应通过`ABLY_KEY` [环境变量](/docs/{{version}}/configuration#environment-configuration)设置：

```ini
ABLY_KEY=your-ably-key
```

然后，在应用程序的`.env`文件中将`BROADCAST_CONNECTION`环境变量设置为`ably`：

```ini
BROADCAST_CONNECTION=ably
```

最后，准备安装并配置[Laravel Echo](#client-side-installation)，它将在客户端接收广播事件。

<a name="mercure"></a>
### 美居酒店

要在使用 Mercure 作为事件广播者时快速启用对Laravel广播功能的支持，请使用`--mercure`选项调用`install:broadcasting` Artisan命令。此Artisan命令将提示您输入 Mercure 凭据，安装 Mercure PHP和 JavaScript SDK，并使用适当的变量更新应用程序的`.env`文件：

```shell
php artisan install:broadcasting --mercure
```

<a name="mercure-manual-installation"></a>
#### 手动安装

要手动安装Mercure支持，您应该安装SymfonyMercure组件和JWT库：

```shell
composer require symfony/mercure:^0.8 web-token/jwt-library:^4.1
```

接下来，您应该在应用程序的`.env`文件中配置 Mercure 连接：

```ini
BROADCAST_CONNECTION=mercure

MERCURE_URL=https://mercure.example.com/.well-known/mercure
MERCURE_PUBLIC_URL=https://mercure.example.com/.well-known/mercure
MERCURE_JWT_SECRET=<your-mercure-jwt-secret>
```

`MERCURE_URL`值是Laravel用于发布更新的URL，而`MERCURE_PUBLIC_URL`是浏览器客户端用于订阅的URL。您的 Mercure 中心必须配置相同的 JWT 密钥。

要使用[端到端加密私人通道](#encrypted-private-channels)，请配置一个32字节的`MERCURE_ENCRYPTION_KEY`环境变量：

```ini
MERCURE_ENCRYPTION_KEY=<your-32-byte-encryption-key>
```

最后，准备安装并配置[Laravel Echo](#client-side-installation)，它将在客户端接收广播事件。

<a name="mercure-frankenphp"></a>
#### FrankenPHP 的内置集线器

[弗兰肯PHP](https://frankenphp.dev) 包括内置 Mercure 中心。当您的应用程序由 FrankenPHP 提供服务时，您可以将`MERCURE_URL`和`MERCURE_PUBLIC_URL`环境变量留空。 Laravel然后直接将更新发布到中心，无需任何 HTTP 请求，并且浏览器在您的应用程序域上订阅`/.well-known/mercure`。使用[Laravel 辛烷值](/docs/{{version}}/octane)时，会自动配置内置集线器。

只能通过 FrankenPHP 提供的请求直接发布到内置集线器。要广播来自其他进程的事件，例如Artisan命令或队列工作进程，请配置集线器的 URL：

```ini
MERCURE_URL="${APP_URL}/.well-known/mercure"
```

<a name="mercure-synchronous-broadcasting"></a>
#### 同步广播

与其他驱动程序不同，Mercure 驱动程序立即广播事件而不是对它们进行排队，因此它不需要队列工作程序。发布更新速度很快，因为中心将其异步分派给订阅者。要使用[队列](#broadcast-queue)来广播事件，请将`MERCURE_ASYNC`环境变量设置为`true`：

```ini
MERCURE_ASYNC=true
```

由于队列工作进程通过 HTTP 发布更新，因此`MERCURE_ASYNC`需要`MERCURE_URL`环境变量。当使用FrankenPHP的内置集线器时，将其设置为集线器的URL，[如上所述](#mercure-frankenphp)。

<a name="client-side-installation"></a>
## 客户端安装

<a name="client-reverb"></a>
### Reverb

[Laravel Echo](https://github.com/laravel/echo)是一个 JavaScript 库，可以轻松订阅频道并监听服务器端广播驱动程序广播的事件。

当通过`install:broadcasting` Artisan命令安装Laravel Reverb时，Reverb和Echo的脚手架和配置将自动注入到您的应用程序中。然而，如果您想手动配置LaravelEcho，您可以按照以下说明进行操作。

<a name="reverb-client-manual-installation"></a>
#### 手动安装

要为应用程序的前端手动配置LaravelEcho，请首先安装`pusher-js`包，因为Reverb使用 Pusher 协议进行 WebSocket 订阅、通道和消息：

```shell
npm install --save-dev laravel-echo pusher-js
```

安装 Echo 后，您就可以在应用程序的 JavaScript 中创建一个新的 Echo 实例。执行此操作的一个好地方是在Laravel框架中包含的`resources/js/app.js`文件的底部：

```js tab=JavaScript
import Echo from 'laravel-echo';

import Pusher from 'pusher-js';
window.Pusher = Pusher;

window.Echo = new Echo({
    broadcaster: 'reverb',
    key: import.meta.env.VITE_REVERB_APP_KEY,
    wsHost: import.meta.env.VITE_REVERB_HOST,
    wsPort: import.meta.env.VITE_REVERB_PORT ?? 80,
    wssPort: import.meta.env.VITE_REVERB_PORT ?? 443,
    forceTLS: (import.meta.env.VITE_REVERB_SCHEME ?? 'https') === 'https',
    enabledTransports: ['ws', 'wss'],
});
```

```js tab=React
import { configureEcho } from "@laravel/echo-react";

configureEcho({
    broadcaster: "reverb",
    // key: import.meta.env.VITE_REVERB_APP_KEY,
    // wsHost: import.meta.env.VITE_REVERB_HOST,
    // wsPort: import.meta.env.VITE_REVERB_PORT,
    // wssPort: import.meta.env.VITE_REVERB_PORT,
    // forceTLS: (import.meta.env.VITE_REVERB_SCHEME ?? 'https') === 'https',
    // enabledTransports: ['ws', 'wss'],
});
```

```js tab=Vue
import { configureEcho } from "@laravel/echo-vue";

configureEcho({
    broadcaster: "reverb",
    // key: import.meta.env.VITE_REVERB_APP_KEY,
    // wsHost: import.meta.env.VITE_REVERB_HOST,
    // wsPort: import.meta.env.VITE_REVERB_PORT,
    // wssPort: import.meta.env.VITE_REVERB_PORT,
    // forceTLS: (import.meta.env.VITE_REVERB_SCHEME ?? 'https') === 'https',
    // enabledTransports: ['ws', 'wss'],
});
```

```js tab=Svelte
import { configureEcho } from "@laravel/echo-svelte";

configureEcho({
    broadcaster: "reverb",
    // key: import.meta.env.VITE_REVERB_APP_KEY,
    // wsHost: import.meta.env.VITE_REVERB_HOST,
    // wsPort: import.meta.env.VITE_REVERB_PORT,
    // wssPort: import.meta.env.VITE_REVERB_PORT,
    // forceTLS: (import.meta.env.VITE_REVERB_SCHEME ?? 'https') === 'https',
    // enabledTransports: ['ws', 'wss'],
});
```

接下来，您应该编译应用程序的资源：

```shell
npm run build
```

> [!WARNING]
> LaravelEcho `reverb`广播公司需要 laravel-echo v1.16.0+。

<a name="client-pusher-channels"></a>
### 推杆通道

[Laravel Echo](https://github.com/laravel/echo)是一个 JavaScript 库，可以轻松订阅频道并监听服务器端广播驱动程序广播的事件。

当通过`install:broadcasting --pusher` Artisan命令安装广播支持时，Pusher 和 Echo 的脚手架和配置将自动注入到您的应用程序中。然而，如果您希望手动配置LaravelEcho，您可以按照以下说明进行操作。

<a name="pusher-client-manual-installation"></a>
#### 手动安装

要为应用程序的前端手动配置LaravelEcho，请首先安装`laravel-echo`和`pusher-js`包，它们利用 Pusher 协议进行 WebSocket 订阅、通道和消息：

```shell
npm install --save-dev laravel-echo pusher-js
```

安装 Echo 后，您就可以在应用程序的`resources/js/app.js`文件中创建一个新的 Echo 实例：

```js tab=JavaScript
import Echo from 'laravel-echo';

import Pusher from 'pusher-js';
window.Pusher = Pusher;

window.Echo = new Echo({
    broadcaster: 'pusher',
    key: import.meta.env.VITE_PUSHER_APP_KEY,
    cluster: import.meta.env.VITE_PUSHER_APP_CLUSTER,
    forceTLS: true
});
```

```js tab=React
import { configureEcho } from "@laravel/echo-react";

configureEcho({
    broadcaster: "pusher",
    // key: import.meta.env.VITE_PUSHER_APP_KEY,
    // cluster: import.meta.env.VITE_PUSHER_APP_CLUSTER,
    // forceTLS: true,
    // wsHost: import.meta.env.VITE_PUSHER_HOST,
    // wsPort: import.meta.env.VITE_PUSHER_PORT,
    // wssPort: import.meta.env.VITE_PUSHER_PORT,
    // enabledTransports: ["ws", "wss"],
});
```

```js tab=Vue
import { configureEcho } from "@laravel/echo-vue";

configureEcho({
    broadcaster: "pusher",
    // key: import.meta.env.VITE_PUSHER_APP_KEY,
    // cluster: import.meta.env.VITE_PUSHER_APP_CLUSTER,
    // forceTLS: true,
    // wsHost: import.meta.env.VITE_PUSHER_HOST,
    // wsPort: import.meta.env.VITE_PUSHER_PORT,
    // wssPort: import.meta.env.VITE_PUSHER_PORT,
    // enabledTransports: ["ws", "wss"],
});
```

```js tab=Svelte
import { configureEcho } from "@laravel/echo-svelte";

configureEcho({
    broadcaster: "pusher",
    // key: import.meta.env.VITE_PUSHER_APP_KEY,
    // cluster: import.meta.env.VITE_PUSHER_APP_CLUSTER,
    // forceTLS: true,
    // wsHost: import.meta.env.VITE_PUSHER_HOST,
    // wsPort: import.meta.env.VITE_PUSHER_PORT,
    // wssPort: import.meta.env.VITE_PUSHER_PORT,
    // enabledTransports: ["ws", "wss"],
});
```

接下来，您应该在应用程序的`.env`文件中为 Pusher 环境变量定义适当的值。如果这些变量在您的`.env`文件中尚不存在，您应该添加它们：

```ini
PUSHER_APP_ID="your-pusher-app-id"
PUSHER_APP_KEY="your-pusher-key"
PUSHER_APP_SECRET="your-pusher-secret"
PUSHER_HOST=
PUSHER_PORT=443
PUSHER_SCHEME="https"
PUSHER_APP_CLUSTER="mt1"

VITE_APP_NAME="${APP_NAME}"
VITE_PUSHER_APP_KEY="${PUSHER_APP_KEY}"
VITE_PUSHER_HOST="${PUSHER_HOST}"
VITE_PUSHER_PORT="${PUSHER_PORT}"
VITE_PUSHER_SCHEME="${PUSHER_SCHEME}"
VITE_PUSHER_APP_CLUSTER="${PUSHER_APP_CLUSTER}"
```

根据应用程序的需要调整 Echo 配置后，您可以编译应用程序的资源：

```shell
npm run build
```

> [!NOTE]
> 要了解有关编译应用程序 JavaScript 资源的更多信息，请参阅[Vite](/docs/{{version}}/vite)上的文档。

<a name="using-an-existing-client-instance"></a>
#### 使用现有客户端实例

如果您已经有一个预配置的 Pusher Channels 客户端实例并希望 Echo 使用，您可以通过`client`配置选项将其传递给 Echo：

```js
import Echo from 'laravel-echo';
import Pusher from 'pusher-js';

const options = {
    broadcaster: 'pusher',
    key: import.meta.env.VITE_PUSHER_APP_KEY
}

window.Echo = new Echo({
    ...options,
    client: new Pusher(options.key, options)
});
```

<a name="client-ably"></a>
### 阿布利

> [!NOTE]
> 下面的文档讨论了如何在“Pusher 兼容性”模式下使用 Ably。然而，Ablly 团队推荐并维护一个能够利用 Ably 提供的独特功能的广播公司和 Echo 客户端。有关使用 Ably 维护的驱动程序的更多信息，请[查阅 Ably 的Laravel广播公司文档](https://github.com/ably/laravel-broadcaster)。

[Laravel Echo](https://github.com/laravel/echo)是一个 JavaScript 库，可以轻松订阅频道并监听服务器端广播驱动程序广播的事件。

当通过`install:broadcasting --ably` Artisan命令安装广播支持时，Ably和Echo的脚手架和配置将自动注入到您的应用程序中。然而，如果您希望手动配置LaravelEcho，您可以按照以下说明进行操作。

<a name="ably-client-manual-installation"></a>
#### 手动安装

要为应用程序的前端手动配置LaravelEcho，请首先安装`laravel-echo`和`pusher-js`包，它们利用 Pusher 协议进行 WebSocket 订阅、通道和消息：

```shell
npm install --save-dev laravel-echo pusher-js
```

**继续之前，您应该在 Ably 应用程序设置中启用 Pusher 协议支持。您可以在 Ably 应用程序设置仪表板的“协议适配器设置”部分中启用此功能。**

安装 Echo 后，您就可以在应用程序的`resources/js/app.js`文件中创建一个新的 Echo 实例：

```js tab=JavaScript
import Echo from 'laravel-echo';

import Pusher from 'pusher-js';
window.Pusher = Pusher;

window.Echo = new Echo({
    broadcaster: 'pusher',
    key: import.meta.env.VITE_ABLY_PUBLIC_KEY,
    wsHost: 'realtime-pusher.ably.io',
    wsPort: 443,
    disableStats: true,
    encrypted: true,
});
```

```js tab=React
import { configureEcho } from "@laravel/echo-react";

configureEcho({
    broadcaster: "ably",
    // key: import.meta.env.VITE_ABLY_PUBLIC_KEY,
    // wsHost: "realtime-pusher.ably.io",
    // wsPort: 443,
    // disableStats: true,
    // encrypted: true,
});
```

```js tab=Vue
import { configureEcho } from "@laravel/echo-vue";

configureEcho({
    broadcaster: "ably",
    // key: import.meta.env.VITE_ABLY_PUBLIC_KEY,
    // wsHost: "realtime-pusher.ably.io",
    // wsPort: 443,
    // disableStats: true,
    // encrypted: true,
});
```

```js tab=Svelte
import { configureEcho } from "@laravel/echo-svelte";

configureEcho({
    broadcaster: "ably",
    // key: import.meta.env.VITE_ABLY_PUBLIC_KEY,
    // wsHost: "realtime-pusher.ably.io",
    // wsPort: 443,
    // disableStats: true,
    // encrypted: true,
});
```

您可能已经注意到我们的 Ably Echo 配置引用了`VITE_ABLY_PUBLIC_KEY`环境变量。该变量的值应该是您的 Ably 公钥。您的公钥是 Ably 密钥中出现在`:`字符之前的部分。

根据您的需要调整 Echo 配置后，您可以编译应用程序的资源：

```shell
npm run dev
```

> [!NOTE]
> 要了解有关编译应用程序 JavaScript 资源的更多信息，请参阅[Vite](/docs/{{version}}/vite)上的文档。

<a name="client-mercure"></a>
### 美居酒店

要将 Mercure 与LaravelEcho 一起使用，请安装`laravel-echo`包：

```shell
npm install --save-dev laravel-echo
```

接下来，使用`mercure`广播者创建一个 Echo 实例。 `host`选项默认为当前原点上的`/.well-known/mercure`：

```js tab=JavaScript
import Echo from 'laravel-echo';

window.Echo = new Echo({
    broadcaster: 'mercure',
    host: import.meta.env.VITE_MERCURE_HUB_URL,
});
```

```js tab=React
import { configureEcho } from "@laravel/echo-react";

configureEcho({
    broadcaster: "mercure",
});
```

```js tab=Vue
import { configureEcho } from "@laravel/echo-vue";

configureEcho({
    broadcaster: "mercure",
});
```

```js tab=Svelte
import { configureEcho } from "@laravel/echo-svelte";

configureEcho({
    broadcaster: "mercure",
});
```

在`.env`文件中定义中心 URL：

```ini
VITE_MERCURE_HUB_URL="${MERCURE_PUBLIC_URL}"
```

<a name="concept-overview"></a>
## 概念概述

Laravel的事件广播允许您使用基于驱动程序的方法将服务器端Laravel事件广播到客户端 JavaScript 应用程序。目前，Laravel附带[Laravel Reverb](https://reverb.laravel.com)、[推杆通道](https://pusher.com/channels)、[阿布利](https://ably.com)和[美居酒店](https://mercure.rocks)个驱动程序。使用[Laravel Echo](#client-side-installation)JavaScript 包可以在客户端轻松使用这些事件。

事件通过“频道”广播，可以指定为公共或私人。您的应用程序的任何访问者都可以订阅公共频道，无需任何身份验证或授权；但是，为了订阅私人频道，用户必须经过身份验证并有权监听该频道。

<a name="using-example-application"></a>
### 使用示例应用程序

在深入研究事件广播的每个组成部分之前，让我们以电子商务存储后端为例进行高级概述。

在我们的应用程序中，假设我们有一个页面，允许用户查看其订单的发货状态。我们还假设当应用程序处理运输状态更新时会触发`OrderShipmentStatusUpdated`事件：

```php
use App\Events\OrderShipmentStatusUpdated;

OrderShipmentStatusUpdated::dispatch($order);
```

<a name="the-shouldbroadcast-interface"></a>
#### `ShouldBroadcast`界面

当用户查看其订单之一时，我们不希望他们必须刷新页面才能查看状态更新。相反，我们希望在创建应用程序时将更新广播到应用程序。所以，我们需要用`ShouldBroadcast`接口来标记`OrderShipmentStatusUpdated`事件。这将指示Laravel在事件触发时广播该事件：

```php
<?php

namespace App\Events;

use App\Models\Order;
use Illuminate\Broadcasting\Channel;
use Illuminate\Broadcasting\InteractsWithSockets;
use Illuminate\Broadcasting\PresenceChannel;
use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Queue\SerializesModels;

class OrderShipmentStatusUpdated implements ShouldBroadcast
{
    /**
     * The order instance.
     *
     * @var \App\Models\Order
     */
    public $order;
}
```

`ShouldBroadcast`接口要求我们的事件定义一个`broadcastOn`方法。此方法负责返回事件应广播的频道。该方法的空存根已在生成的事件类上定义，因此我们只需要填写其详细信息。我们只希望订单的创建者能够查看状态更新，因此我们将在与订单绑定的私人频道上广播该事件：

```php
use Illuminate\Broadcasting\Channel;
use Illuminate\Broadcasting\PrivateChannel;

/**
 * Get the channel the event should broadcast on.
 */
public function broadcastOn(): Channel
{
    return new PrivateChannel('orders.'.$this->order->id);
}
```

如果您希望事件在多个频道播出，您可以返回`array`：

```php
use Illuminate\Broadcasting\PrivateChannel;

/**
 * Get the channels the event should broadcast on.
 *
 * @return array<int, \Illuminate\Broadcasting\Channel>
 */
public function broadcastOn(): array
{
    return [
        new PrivateChannel('orders.'.$this->order->id),
        // ...
    ];
}
```

<a name="example-application-authorizing-channels"></a>
#### 授权渠道

请记住，用户必须有权监听私人频道。我们可以在应用程序的`routes/channels.php`文件中定义我们的频道授权规则。在此示例中，我们需要验证任何尝试监听私人`orders.1`频道的用户实际上是订单的创建者：

```php
use App\Models\Order;
use App\Models\User;

Broadcast::channel('orders.{orderId}', function (User $user, int $orderId) {
    return $user->id === Order::findOrNew($orderId)->user_id;
});
```

`channel`方法接受两个参数：频道名称和返回`true`或`false`的回调，指示用户是否有权监听该频道。

所有授权回调都会接收当前经过身份验证的用户作为其第一个参数，并将任何其他通配符参数作为其后续参数。在本例中，我们使用`{orderId}`占位符来指示通道名称的“ID”部分是通配符。

<a name="listening-for-event-broadcasts"></a>
#### 监听事件广播

接下来，剩下的就是在 JavaScript 应用程序中监听该事件。我们可以使用[Laravel Echo](#client-side-installation)来做到这一点。 LaravelEcho 内置的 React、Vue 和 Svelte 钩子使上手变得简单，并且默认情况下，事件的所有公共属性都将包含在广播事件中：

```js tab=React
import { useEcho } from "@laravel/echo-react";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
```

```vue tab=Vue
<script setup lang="ts">
import { useEcho } from "@laravel/echo-vue";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
</script>
```

```svelte tab=Svelte
<script>
import { useEcho } from "@laravel/echo-svelte";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
</script>
```

<a name="defining-broadcast-events"></a>
## 定义广播事件

要通知Laravel应该广播给定的事件，您必须在事件类上实现`Illuminate\Contracts\Broadcasting\ShouldBroadcast`接口。该接口已导入到框架生成的所有事件类中，因此您可以轻松地将其添加到任何事件中。

`ShouldBroadcast`接口要求您实现一个方法：`broadcastOn`。 `broadcastOn`方法应该返回事件应该广播的通道或通道数组。通道应该是`Channel`、`PrivateChannel`或`PresenceChannel`的实例。 `Channel`的实例代表任何用户都可以订阅的公共频道，而`PrivateChannels`和`PresenceChannels`代表需要[渠道授权](#authorizing-channels)的私人频道：

```php
<?php

namespace App\Events;

use App\Models\User;
use Illuminate\Broadcasting\Channel;
use Illuminate\Broadcasting\InteractsWithSockets;
use Illuminate\Broadcasting\PresenceChannel;
use Illuminate\Broadcasting\PrivateChannel;
use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Queue\SerializesModels;

class ServerCreated implements ShouldBroadcast
{
    use SerializesModels;

    /**
     * Create a new event instance.
     */
    public function __construct(
        public User $user,
    ) {}

    /**
     * Get the channels the event should broadcast on.
     *
     * @return array<int, \Illuminate\Broadcasting\Channel>
     */
    public function broadcastOn(): array
    {
        return [
            new PrivateChannel('user.'.$this->user->id),
        ];
    }
}
```

实现`ShouldBroadcast`接口后，只需照常进行[触发事件](/docs/{{version}}/events)即可。一旦事件被触发，[队列任务](/docs/{{version}}/queues)将使用您指定的广播驱动程序自动广播该事件。

<a name="broadcast-name"></a>
### 广播名称

默认情况下，Laravel将使用事件的类名来广播该事件。但是，您可以通过在事件上定义`broadcastAs`方法来自定义广播名称：

```php
/**
 * The event's broadcast name.
 */
public function broadcastAs(): string
{
    return 'server.created';
}
```

如果您使用`broadcastAs`方法自定义广播名称，则应确保使用前导`.`字符注册您的监听器。这将指示 Echo 不要将应用程序的命名空间添加到事件之前：

```js
.listen('.server.created', function (e) {
    // ...
});
```

<a name="broadcast-data"></a>
### 广播数据

广播事件时，其所有`public`属性都会自动序列化并作为事件的有效负载进行广播，从而允许您从 JavaScript 应用程序访问其任何公共数据。因此，例如，如果您的事件有一个包含Eloquent模型的公共`$user`属性，则该事件的广播有效负载将为：

```json
{
    "user": {
        "id": 1,
        "name": "Patrick Stewart"
        ...
    }
}
```

但是，如果您希望对广播有效负载进行更细粒度的控制，您可以向您的事件添加`broadcastWith`方法。此方法应返回您希望作为事件负载广播的数据数组：

```php
/**
 * Get the data to broadcast.
 *
 * @return array<string, mixed>
 */
public function broadcastWith(): array
{
    return ['id' => $this->user->id];
}
```

<a name="broadcast-queue"></a>
### 广播队列

默认情况下，每个广播事件都放置在`queue.php`配置文件中指定的默认队列连接的默认队列中。您可以使用事件类上的`Connection`和`Queue`属性来自定义广播者使用的队列连接和名称：

```php
use Illuminate\Queue\Attributes\Connection;
use Illuminate\Queue\Attributes\Queue;

#[Connection('redis')]
#[Queue('default')]
class ServerCreated implements ShouldBroadcast
{
    // ...
}
```

或者，您可以通过在事件上定义`broadcastQueue`方法来自定义队列名称：

```php
/**
 * The name of the queue on which to place the broadcasting job.
 */
public function broadcastQueue(): string
{
    return 'default';
}
```

如果您希望所有广播事件都使用相同的队列而不自定义每个事件类，您可以选择[将`ShouldBroadcast`契约路由到队列](/docs/{{version}}/queues#queue-routing)。

如果你想使用`sync`队列而不是默认的队列驱动来广播你的事件，你可以实现`ShouldBroadcastNow`接口而不是`ShouldBroadcast`：

```php
<?php

namespace App\Events;

use Illuminate\Contracts\Broadcasting\ShouldBroadcastNow;

class OrderShipmentStatusUpdated implements ShouldBroadcastNow
{
    // ...
}
```

<a name="broadcast-conditions"></a>
### 播出条件

有时您只想在给定条件成立时广播您的事件。您可以通过向事件类添加`broadcastWhen`方法来定义这些条件：

```php
/**
 * Determine if this event should broadcast.
 */
public function broadcastWhen(): bool
{
    return $this->order->value > 100;
}
```

<a name="broadcasting-and-database-transactions"></a>
#### 广播和数据库事务

当在数据库事务内调度广播事件时，它们可能会在数据库事务提交之前由队列处理。发生这种情况时，您在数据库事务期间对模型或数据库记录所做的任何更新可能尚未反映在数据库中。此外，在事务中创建的任何模型或数据库记录可能不存在于数据库中。如果您的事件依赖于这些模型，则在处理广播事件的任务时可能会出现意外错误。

如果队列连接的`after_commit`配置选项设置为`false`，您仍然可以通过在事件类上实现`ShouldDispatchAfterCommit`接口来指示在所有打开的数据库事务提交后应调度特定的广播事件：

```php
<?php

namespace App\Events;

use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Contracts\Events\ShouldDispatchAfterCommit;
use Illuminate\Queue\SerializesModels;

class ServerCreated implements ShouldBroadcast, ShouldDispatchAfterCommit
{
    use SerializesModels;
}
```

> [!NOTE]
> 要了解有关解决这些问题的更多信息，请查看有关[队列任务和数据库事务](/docs/{{version}}/queues#jobs-and-database-transactions)的文档。

<a name="authorizing-channels"></a>
## 授权渠道

私人频道需要您授权当前经过身份验证的用户可以实际监听该频道。这是通过使用频道名称向您的Laravel应用程序发出 HTTP 请求并允许您的应用程序确定用户是否可以监听该频道来完成的。使用[Laravel Echo](#client-side-installation)时，将自动发出授权订阅私人频道的HTTP请求。

当安装广播时Laravel尝试自动注册`/broadcasting/auth`路由来处理授权请求。如果Laravel无法自动注册这些路由，您可以在应用程序的`/bootstrap/app.php`文件中手动注册它们：

```php
->withRouting(
    web: __DIR__.'/../routes/web.php',
    channels: __DIR__.'/../routes/channels.php',
    health: '/up',
)
```

<a name="defining-authorization-callbacks"></a>
### 定义授权回调

接下来，我们需要定义实际确定当前经过身份验证的用户是否可以监听给定频道的逻辑。这是在由`install:broadcasting` Artisan命令创建的`routes/channels.php`文件中完成的。在该文件中，您可以使用`Broadcast::channel`方法来注册通道授权回调：

```php
use App\Models\User;

Broadcast::channel('orders.{orderId}', function (User $user, int $orderId) {
    return $user->id === Order::findOrNew($orderId)->user_id;
});
```

`channel`方法接受两个参数：频道名称和返回`true`或`false`的回调，指示用户是否有权监听该频道。

所有授权回调都会接收当前经过身份验证的用户作为其第一个参数，并将任何其他通配符参数作为其后续参数。在本例中，我们使用`{orderId}`占位符来指示通道名称的“ID”部分是通配符。

您可以使用`channel:list` Artisan命令查看您的应用程序的广播授权回调列表：

```shell
php artisan channel:list
```

<a name="authorization-callback-model-binding"></a>
#### 授权回调模型绑定

就像HTTP路由一样，通道路由也可以利用隐式和显式的[路由模型绑定](/docs/{{version}}/routing#route-model-binding)。例如，您可以请求一个实际的`Order`模型实例，而不是接收字符串或数字订单 ID：

```php
use App\Models\Order;
use App\Models\User;

Broadcast::channel('orders.{order}', function (User $user, Order $order) {
    return $user->id === $order->user_id;
});
```

> [!WARNING]
> 与HTTP路由模型绑定不同，通道模型绑定不支持自动[隐式模型绑定范围](/docs/{{version}}/routing#implicit-model-binding-scoping)。然而，这很少是一个问题，因为大多数通道都可以根据单个模型的唯一主键来确定范围。

<a name="authorization-callback-authentication"></a>
#### 授权回调认证

私有和存在广播通道通过应用程序的默认身份验证防护对当前用户进行身份验证。如果用户未通过身份验证，通道授权将自动被拒绝，并且授权回调永远不会执行。但是，您可以分配多个自定义防护，以在必要时对传入请求进行身份验证：

```php
Broadcast::channel('channel', function () {
    // ...
}, ['guards' => ['web', 'admin']]);
```

<a name="defining-channel-classes"></a>
### 定义通道类别

如果您的应用程序消耗许多不同的通道，您的`routes/channels.php`文件可能会变得庞大。因此，您可以使用通道类，而不是使用闭包来授权通道。要生成通道类别，请使用`make:channel` Artisan命令。该命令将在`App/Broadcasting`目录中放置一个新的通道类。

```shell
php artisan make:channel OrderChannel
```

接下来，在`routes/channels.php`文件中注册您的频道：

```php
use App\Broadcasting\OrderChannel;

Broadcast::channel('orders.{order}', OrderChannel::class);
```

最后，您可以将频道的授权逻辑放在频道类的`join`方法中。这个`join`方法将包含您通常放置在通道授权关闭中的相同逻辑。您还可以利用通道模型绑定：

```php
<?php

namespace App\Broadcasting;

use App\Models\Order;
use App\Models\User;

class OrderChannel
{
    /**
     * Create a new channel instance.
     */
    public function __construct() {}

    /**
     * Authenticate the user's access to the channel.
     */
    public function join(User $user, Order $order): array|bool
    {
        return $user->id === $order->user_id;
    }
}
```

> [!NOTE]
> 与Laravel中的许多其他类一样，通道类将自动由[服务容器](/docs/{{version}}/container)解析。因此，您可以在通道的构造函数中键入提示所需的任何依赖项。

<a name="broadcasting-events"></a>
## 广播事件

一旦你定义了一个事件并用`ShouldBroadcast`接口标记它，你只需要使用事件的调度方法来触发该事件。事件调度程序会注意到该事件被标记为`ShouldBroadcast`接口，并将该事件排队等待广播：

```php
use App\Events\OrderShipmentStatusUpdated;

OrderShipmentStatusUpdated::dispatch($order);
```

<a name="only-to-others"></a>
### 仅限其他人

在构建使用事件广播的应用程序时，您有时可能需要向给定频道的所有订阅者广播事件（当前用户除外）。您可以使用`broadcast`辅助函数和`toOthers`方法来完成此操作：

```php
use App\Events\OrderShipmentStatusUpdated;

broadcast(new OrderShipmentStatusUpdated($update))->toOthers();
```

为了更好地理解何时可能需要使用`toOthers`方法，让我们想象一个任务列表应用程序，用户可以通过输入任务名称来创建新任务。要创建任务，您的应用程序可能会向`/task` URL 发出请求，该 URL 会广播任务的创建并返回新任务的 JSON 表示形式。当您的 JavaScript 应用程序收到来自端点的响应时，它可能会直接将新任务插入到其任务列表中，如下所示：

```js
axios.post('/task', task)
    .then((response) => {
        this.tasks.push(response.data);
    });
```

但是，请记住，我们还广播了任务的创建。如果您的 JavaScript 应用程序也在监听此事件以便将任务添加到任务列表中，则您的列表中将会有重复的任务：一项来自端点，一项来自广播。您可以通过使用`toOthers`方法指示广播者不向当前用户广播该事件来解决此问题。

> [!WARNING]
> 您的事件必须使用`Illuminate\Broadcasting\InteractsWithSockets`trait才能调用`toOthers`方法。

<a name="only-to-others-configuration"></a>
#### 配置

当你初始化一个LaravelEcho实例时，一个套接字ID被分配给该连接。如果您使用全局[阿克西奥斯](https://github.com/axios/axios)实例从 JavaScript 应用程序发出 HTTP 请求，则套接字 ID 将自动作为`X-Socket-ID`标头附加到每个传出请求。然后，当您调用`toOthers`方法时，Laravel将从标头中提取套接字ID，并指示广播者不要向任何具有该套接字ID的连接进行广播。

如果您没有使用全局 Axios 实例，则需要手动配置 JavaScript 应用程序以随所有传出请求发送`X-Socket-ID`标头。您可以使用`Echo.socketId`方法获取套接字ID：

```js
var socketId = Echo.socketId();
```

<a name="customizing-the-connection"></a>
### 自定义连接

如果您的应用程序与多个广播连接交互，并且您希望使用默认广播器之外的广播器来广播事件，则可以使用`via`方法指定将事件推送到哪个连接：

```php
use App\Events\OrderShipmentStatusUpdated;

broadcast(new OrderShipmentStatusUpdated($update))->via('pusher');
```

或者，您可以通过调用事件构造函数中的`broadcastVia`方法来指定事件的广播连接。然而，在这样做之前，您应该确保事件类使用`InteractsWithBroadcasting`trait：

```php
<?php

namespace App\Events;

use Illuminate\Broadcasting\Channel;
use Illuminate\Broadcasting\InteractsWithBroadcasting;
use Illuminate\Broadcasting\InteractsWithSockets;
use Illuminate\Broadcasting\PresenceChannel;
use Illuminate\Broadcasting\PrivateChannel;
use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Queue\SerializesModels;

class OrderShipmentStatusUpdated implements ShouldBroadcast
{
    use InteractsWithBroadcasting;

    /**
     * Create a new event instance.
     */
    public function __construct()
    {
        $this->broadcastVia('pusher');
    }
}
```

<a name="anonymous-events"></a>
### 匿名事件

有时，您可能希望将简单的事件广播到应用程序的前端，而不创建专用的事件类。为了适应这一点，`Broadcast`门面允许您广播“匿名事件”：

```php
Broadcast::on('orders.'.$order->id)->send();
```

上面的示例将广播以下事件：

```json
{
    "event": "AnonymousEvent",
    "data": "[]",
    "channel": "orders.1"
}
```

使用`as`和`with`方法，您可以自定义事件的名称和数据：

```php
Broadcast::on('orders.'.$order->id)
    ->as('OrderPlaced')
    ->with($order)
    ->send();
```

上面的示例将广播如下事件：

```json
{
    "event": "OrderPlaced",
    "data": "{ id: 1, total: 100 }",
    "channel": "orders.1"
}
```

如果您想在私人或在线频道上直播匿名事件，您可以使用`private`和`presence`方法：

```php
Broadcast::private('orders.'.$order->id)->send();
Broadcast::presence('channels.'.$channel->id)->send();
```

使用`send`方法广播匿名事件会将事件分派到应用程序的[队列](/docs/{{version}}/queues)进行处理。但如果您想立即直播事件，可以使用`sendNow`方法：

```php
Broadcast::on('orders.'.$order->id)->sendNow();
```

要将事件广播给除当前认证用户之外的所有频道订阅者，可以调用`toOthers`方法：

```php
Broadcast::on('orders.'.$order->id)
    ->toOthers()
    ->send();
```

<a name="rescuing-broadcasts"></a>
### 拯救广播

当应用程序的队列服务器不可用或Laravel在广播事件时遇到错误时，会引发异常，通常会导致最终用户看到应用程序错误。由于事件广播通常是对应用程序核心功能的补充，因此您可以通过在事件上实现`ShouldRescue`接口来防止这些异常破坏用户体验。

实现`ShouldRescue`接口的事件在广播尝试期间自动利用Laravel的[救援助手功能](/docs/{{version}}/helpers#method-rescue)。此帮助程序捕获任何异常，将它们报告给应用程序的异常处理函数进行记录，并允许应用程序继续正常执行而不中断用户的工作流程：

```php
<?php

namespace App\Events;

use Illuminate\Contracts\Broadcasting\ShouldBroadcast;
use Illuminate\Contracts\Broadcasting\ShouldRescue;

class ServerCreated implements ShouldBroadcast, ShouldRescue
{
    // ...
}
```

<a name="receiving-broadcasts"></a>
## 接收广播

<a name="listening-for-events"></a>
### 监听事件

一旦您拥有[安装并实例化LaravelEcho](#client-side-installation)，您就可以开始监听从Laravel应用程序广播的事件。首先使用`channel`方法获取通道实例，然后调用`listen`方法监听指定事件：

```js
Echo.channel(`orders.${this.order.id}`)
    .listen('OrderShipmentStatusUpdated', (e) => {
        console.log(e.order.name);
    });
```

如果您想监听私人频道上的事件，请使用`private`方法。您可以继续链式调用`listen`方法来监听单个通道上的多个事件：

```js
Echo.private(`orders.${this.order.id}`)
    .listen(/* ... */)
    .listen(/* ... */)
    .listen(/* ... */);
```

<a name="stop-listening-for-events"></a>
#### 停止监听事件

如果你想停止监听没有[离开频道](#leaving-a-channel)的给定事件，可以使用`stopListening`方法：

```js
Echo.private(`orders.${this.order.id}`)
    .stopListening('OrderShipmentStatusUpdated');
```

<a name="leaving-a-channel"></a>
### 离开频道

要离开频道，您可以在 Echo 实例上调用`leaveChannel`方法：

```js
Echo.leaveChannel(`orders.${this.order.id}`);
```

如果您想离开某个频道及其关联的私密频道和在线频道，可以调用`leave`方法：

```js
Echo.leave(`orders.${this.order.id}`);
```
<a name="namespaces"></a>
### 命名空间

您可能已经注意到，在上面的示例中，我们没有为事件类指定完整的`App\Events`命名空间。这是因为 Echo 会自动假设事件位于`App\Events`命名空间中。但是，您可以在实例化 Echo 时通过传递`namespace`配置选项来配置根命名空间：

```js
window.Echo = new Echo({
    broadcaster: 'pusher',
    // ...
    namespace: 'App.Other.Namespace'
});
```

或者，您可以在使用 Echo 订阅事件类时在事件类前面添加`.`。这将允许您始终指定完全限定的类名：

```js
Echo.channel('orders')
    .listen('.Namespace\\Event\\Class', (e) => {
        // ...
    });
```

<a name="using-react-or-vue"></a>
### 使用 React、Vue 或 Svelte

LaravelEcho 包含 React、Vue 和 Svelte 钩子，可以轻松监听事件。首先，调用`useEcho`钩子，该钩子用于监听私有事件。当消耗组件被卸载时，`useEcho`钩子会自动离开通道：

```js tab=React
import { useEcho } from "@laravel/echo-react";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
```

```vue tab=Vue
<script setup lang="ts">
import { useEcho } from "@laravel/echo-vue";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
</script>
```

```svelte tab=Svelte
<script>
import { useEcho } from "@laravel/echo-svelte";

useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);
</script>
```

您可以通过向`useEcho`提供事件数组来监听多个事件：

```js
useEcho(
    `orders.${orderId}`,
    ["OrderShipmentStatusUpdated", "OrderShipped"],
    (e) => {
        console.log(e.order);
    },
);
```

您还可以指定广播事件有效负载数据的形状，提供更好的类型安全性和编辑便利性：

```ts
type OrderData = {
    order: {
        id: number;
        user: {
            id: number;
            name: string;
        };
        created_at: string;
    };
};

useEcho<OrderData>(`orders.${orderId}`, "OrderShipmentStatusUpdated", (e) => {
    console.log(e.order.id);
    console.log(e.order.user.id);
});
```

`useEcho`钩子在消耗组件卸载时会自动离开通道；但是，您可以在必要时利用返回的函数以编程方式手动停止/开始监听频道：

```js tab=React
import { useEcho } from "@laravel/echo-react";

const { leaveChannel, leave, stopListening, listen } = useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);

// Stop listening without leaving channel...
stopListening();

// Start listening again...
listen();

// Leave channel...
leaveChannel();

// Leave a channel and also its associated private and presence channels...
leave();
```

```vue tab=Vue
<script setup lang="ts">
import { useEcho } from "@laravel/echo-vue";

const { leaveChannel, leave, stopListening, listen } = useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);

// Stop listening without leaving channel...
stopListening();

// Start listening again...
listen();

// Leave channel...
leaveChannel();

// Leave a channel and also its associated private and presence channels...
leave();
</script>
```

```svelte tab=Svelte
<script>
import { useEcho } from "@laravel/echo-svelte";

const { leaveChannel, leave, stopListening, listen } = useEcho(
    `orders.${orderId}`,
    "OrderShipmentStatusUpdated",
    (e) => {
        console.log(e.order);
    },
);

// Stop listening without leaving channel...
stopListening();

// Start listening again...
listen();

// Leave channel...
leaveChannel();

// Leave a channel and also its associated private and presence channels...
leave();
</script>
```

<a name="react-vue-connecting-to-public-channels"></a>
#### 连接到公共频道

要连接到公共频道，您可以使用`useEchoPublic`钩子：

```js tab=React
import { useEchoPublic } from "@laravel/echo-react";

useEchoPublic("posts", "PostPublished", (e) => {
    console.log(e.post);
});
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoPublic } from "@laravel/echo-vue";

useEchoPublic("posts", "PostPublished", (e) => {
    console.log(e.post);
});
</script>
```

```svelte tab=Svelte
<script>
import { useEchoPublic } from "@laravel/echo-svelte";

useEchoPublic("posts", "PostPublished", (e) => {
    console.log(e.post);
});
</script>
```

<a name="react-vue-connecting-to-presence-channels"></a>
#### 连接到状态通道

要连接到现场通道，您可以使用`useEchoPresence`钩子：

```js tab=React
import { useEchoPresence } from "@laravel/echo-react";

useEchoPresence("posts", "PostPublished", (e) => {
    console.log(e.post);
});
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoPresence } from "@laravel/echo-vue";

useEchoPresence("posts", "PostPublished", (e) => {
    console.log(e.post);
});
</script>
```

```svelte tab=Svelte
<script>
import { useEchoPresence } from "@laravel/echo-svelte";

useEchoPresence("posts", "PostPublished", (e) => {
    console.log(e.post);
});
</script>
```

<a name="react-vue-connection-status"></a>
#### 连接状态

您可以使用`useConnectionStatus`钩子检索当前的WebSocket连接状态，它提供了当连接状态发生变化时自动更新的响应状态：

```js tab=React
import { useConnectionStatus } from "@laravel/echo-react";

function ConnectionIndicator() {
    const status = useConnectionStatus();

    return <div>Connection: {status}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useConnectionStatus } from "@laravel/echo-vue";

const status = useConnectionStatus();
</script>

<template>
    <div>Connection: {{ status }}</div>
</template>
```

```svelte tab=Svelte
<script>
import { useConnectionStatus } from "@laravel/echo-svelte";

const status = useConnectionStatus();
</script>

<div>Connection: {status()}</div>
```

可能的状态值为：

<div class="content-list" markdown="1">

- `connected` - 成功连接到WebSocket服务器。
- `connecting` - 正在进行初始连接尝试。
- `reconnecting` - 断开连接后尝试重新连接。
- `disconnected` - 未连接且不尝试重新连接。
- `failed` - 连接失败，不会重试。

</div>

<a name="react-vue-socket-id"></a>
#### 插槽编号

您可以使用`useSocketId`钩子检索当前的WebSocket套接字ID，它提供一个反应值，当连接使用新的套接字ID重新连接时，该值会自动更新：

```js tab=React
import { useSocketId } from "@laravel/echo-react";

function SocketIndicator() {
    const socketId = useSocketId();

    return <div>Socket ID: {socketId}</div>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { useSocketId } from "@laravel/echo-vue";

const socketId = useSocketId();
</script>

<template>
    <div>Socket ID: {{ socketId }}</div>
</template>
```

```svelte tab=Svelte
<script>
import { useSocketId } from "@laravel/echo-svelte";

const socketId = useSocketId();
</script>

<div>Socket ID: {socketId()}</div>
```

<a name="presence-channels"></a>
## 存在渠道

存在频道建立在私人频道的安全性之上，同时还提供了了解频道订阅者的附加功能。这使得构建强大的协作应用程序功能变得很容易，例如当另一个用户正在查看同一页面时通知用户或列出聊天室的成员。

<a name="authorizing-presence-channels"></a>
### 授权存在通道

所有呈现频道也是私人频道；因此，用户必须是[有权访问它们](#authorizing-channels)。但是，在为状态频道定义授权回调时，如果用户被授权加入频道，则不会返回`true`。相反，您应该返回有关用户的数据数组。

授权回调返回的数据将可供 JavaScript 应用程序中的状态通道事件监听器使用。如果用户无权加入呈现频道，则应返回`false`或`null`：

```php
use App\Models\User;

Broadcast::channel('chat.{roomId}', function (User $user, int $roomId) {
    if ($user->canJoinRoom($roomId)) {
        return ['id' => $user->id, 'name' => $user->name];
    }
});
```

<a name="joining-presence-channels"></a>
### 加入状态频道

加入状态频道，可以使用Echo的`join`方法。 `join`方法将返回`PresenceChannel`实现，它与公开`listen`方法一起允许您订阅`here`、`joining`和`leaving`事件。

```js
Echo.join(`chat.${roomId}`)
    .here((users) => {
        // ...
    })
    .joining((user) => {
        console.log(user.name);
    })
    .leaving((user) => {
        console.log(user.name);
    })
    .error((error) => {
        console.error(error);
    });
```

频道加入成功后会立即执行`here`回调，并会收到一个数组，其中包含当前订阅该频道的所有其他用户的用户信息。当新用户加入频道时，将执行`joining`方法；当用户离开频道时，将执行`leaving`方法。当认证端点返回非200的HTTP状态码或者解析返回的JSON出现问题时，将执行`error`方法。

<a name="broadcasting-to-presence-channels"></a>
### 广播到现场频道

状态通道可以像公共或私人通道一样接收事件。以聊天室为例，我们可能希望将`NewMessage`事件广播到房间的在线通道。为此，我们将从事件的`broadcastOn`方法返回`PresenceChannel`的实例：

```php
/**
 * Get the channels the event should broadcast on.
 *
 * @return array<int, \Illuminate\Broadcasting\Channel>
 */
public function broadcastOn(): array
{
    return [
        new PresenceChannel('chat.'.$this->message->room_id),
    ];
}
```

与其他事件一样，您可以使用`broadcast`辅助函数和`toOthers`方法来排除当前用户接收广播：

```php
broadcast(new NewMessage($message));

broadcast(new NewMessage($message))->toOthers();
```

与其他类型的事件一样，您可以使用 Echo 的`listen`方法监听发送到状态通道的事件：

```js
Echo.join(`chat.${roomId}`)
    .here(/* ... */)
    .joining(/* ... */)
    .leaving(/* ... */)
    .listen('NewMessage', (e) => {
        // ...
    });
```

<a name="encrypted-private-channels"></a>
## 加密私人频道

私人频道确保只有授权用户才能监听频道。但是，事件数据本身仍然以纯文本形式通过您的广播服务。使用 Pusher Channels 或 Mercure 时，您可以使用端到端加密的专用通道，以便只有您的应用程序及其授权客户端才能读取事件的数据。

首先，配置加密密钥为[推杆通道](#pusher-manual-installation)或[美居酒店](#mercure-manual-installation)。然后，从事件的`broadcastOn`方法返回`EncryptedPrivateChannel`的实例：

```php
use Illuminate\Broadcasting\EncryptedPrivateChannel;

/**
 * Get the channels the event should broadcast on.
 *
 * @return array<int, \Illuminate\Broadcasting\Channel>
 */
public function broadcastOn(): array
{
    return [
        new EncryptedPrivateChannel('orders.'.$this->order->id),
    ];
}
```

加密私人通道的授权与私人通道完全相同，因此应用程序的`routes/channels.php`文件中的`orders.{orderId}`授权回调也将授权加密的`orders.1`通道。

在您的 JavaScript 应用程序中，您可以使用 Echo 的`encryptedPrivate`方法订阅频道：

```js
Echo.encryptedPrivate(`orders.${orderId}`)
    .listen('OrderShipmentStatusUpdated', (e) => {
        console.log(e.order);
    });
```

使用 Pusher Channels 时，默认的`pusher-js`版本不包含解密消息所需的代码。相反，您应该在[配置回声](#pusher-client-manual-installation)时导入`with-encryption`版本：

```js
import Pusher from 'pusher-js/with-encryption';
window.Pusher = Pusher;
```

<a name="model-broadcasting"></a>
## 模范广播

> [!NOTE]
> 在阅读以下有关模型广播的文档之前，我们建议您熟悉Laravel模型广播服务的一般概念以及如何手动创建和监听广播事件。

创建、更新或删除应用程序的[Eloquent款](/docs/{{version}}/eloquent)时广播事件是很常见的。当然，这可以通过手动[为Eloquent模型状态变化定义自定义事件](/docs/{{version}}/eloquent#events)并使用`ShouldBroadcast`界面标记这些事件来轻松完成。

但是，如果您在应用程序中不将这些事件用于任何其他目的，则仅为了广播它们而创建事件类可能会很麻烦。为了解决这个问题，Laravel允许您指示Eloquent模型应该自动广播其状态变化。

首先，您的Eloquent模型应该使用`Illuminate\Database\Eloquent\BroadcastsEvents`trait。此外，模型应该定义一个`broadcastOn`方法，它将返回模型事件应该广播的通道数组：

```php
<?php

namespace App\Models;

use Illuminate\Broadcasting\Channel;
use Illuminate\Broadcasting\PrivateChannel;
use Illuminate\Database\Eloquent\BroadcastsEvents;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Post extends Model
{
    use BroadcastsEvents, HasFactory;

    /**
     * Get the user that the post belongs to.
     */
    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    /**
     * Get the channels that model events should broadcast on.
     *
     * @return array<int, \Illuminate\Broadcasting\Channel|\Illuminate\Database\Eloquent\Model>
     */
    public function broadcastOn(string $event): array
    {
        return [$this, $this->user];
    }
}
```

一旦您的模型包含此trait并定义其广播通道，它将在创建、更新、删除、废弃或恢复模型实例时开始自动广播事件。

另外，您可能已经注意到`broadcastOn`方法接收一个字符串`$event`参数。该参数包含模型上发生的事件类型，其值为`created`、`updated`、`deleted`、`trashed`或`restored`。通过检查此变量的值，您可以确定模型应针对特定事件广播到哪些通道（如果有）：

```php
/**
 * Get the channels that model events should broadcast on.
 *
 * @return array<string, array<int, \Illuminate\Broadcasting\Channel|\Illuminate\Database\Eloquent\Model>>
 */
public function broadcastOn(string $event): array
{
    return match ($event) {
        'deleted' => [],
        default => [$this, $this->user],
    };
}
```

<a name="customizing-model-broadcasting-event-creation"></a>
#### 自定义模型广播事件创建

有时，您可能希望自定义Laravel如何创建底层模型广播事件。您可以通过在Eloquent模型上定义`newBroadcastableEvent`方法来实现此目的。这个方法应该返回一个`Illuminate\Database\Eloquent\BroadcastableModelEventOccurred`实例：

```php
use Illuminate\Database\Eloquent\BroadcastableModelEventOccurred;

/**
 * Create a new broadcastable model event for the model.
 */
protected function newBroadcastableEvent(string $event): BroadcastableModelEventOccurred
{
    return (new BroadcastableModelEventOccurred(
        $this, $event
    ))->dontBroadcastToCurrentUser();
}
```

<a name="model-broadcasting-conventions"></a>
### 示范广播公约

<a name="model-broadcasting-channel-conventions"></a>
#### 渠道惯例

您可能已经注意到，上面模型示例中的`broadcastOn`方法没有返回`Channel`实例。相反，Eloquent模型被直接返回。如果模型的`broadcastOn`方法返回Eloquent模型实例（或者包含在该方法返回的数组中），Laravel将使用模型的类名和主键标识符作为通道名称自动实例化模型的私有通道实例。

因此，`id`为`1`的`App\Models\User`模型将被转换为名称为`App.Models.User.1`的`Illuminate\Broadcasting\PrivateChannel`实例。当然，除了从模型的`broadcastOn`方法返回Eloquent个模型实例之外，您还可以返回完整的`Channel`个实例，以便完全控制模型的通道名称：

```php
use Illuminate\Broadcasting\PrivateChannel;

/**
 * Get the channels that model events should broadcast on.
 *
 * @return array<int, \Illuminate\Broadcasting\Channel>
 */
public function broadcastOn(string $event): array
{
    return [
        new PrivateChannel('user.'.$this->id)
    ];
}
```

如果您计划从模型的`broadcastOn`方法显式返回通道实例，则可以将Eloquent模型实例传递给通道的构造函数。这样做时，Laravel将使用上面讨论的模型通道约定将Eloquent模型转换为通道名称字符串：

```php
return [new Channel($this->user)];
```

如果需要确定模型的通道名称，可以在任意模型实例上调用`broadcastChannel`方法。例如，此方法返回`App\Models\User`模型的字符串`App.Models.User.1`，其中`id`为`1`：

```php
$user->broadcastChannel();
```

<a name="model-broadcasting-event-conventions"></a>
#### 事件惯例

由于模型广播事件与应用程序的`App\Events`目录中的“实际”事件无关，因此根据约定为它们分配名称和有效负载。 Laravel的约定是使用模型的类名（不包括命名空间）和触发广播的模型事件的名称来广播事件。

因此，例如，对`App\Models\Post`模型的更新将向您的客户端应用程序广播一个事件作为`PostUpdated`，并具有以下有效负载：

```json
{
    "model": {
        "id": 1,
        "title": "My first post"
        ...
    },
    ...
    "socket": "someSocketId"
}
```

删除`App\Models\User`模型将广播名为`UserDeleted`的事件。

如果您愿意，您可以通过向模型添加`broadcastAs`和`broadcastWith`方法来定义自定义广播名称和有效负载。这些方法接收正在发生的模型事件/操作的名称，允许您为每个模型操作自定义事件的名称和负载。如果从`broadcastAs`方法返回`null`，则Laravel在广播事件时将使用上面讨论的模型广播事件名称约定：

```php
/**
 * The model event's broadcast name.
 */
public function broadcastAs(string $event): string|null
{
    return match ($event) {
        'created' => 'post.created',
        default => null,
    };
}

/**
 * Get the data to broadcast for the model.
 *
 * @return array<string, mixed>
 */
public function broadcastWith(string $event): array
{
    return match ($event) {
        'created' => ['title' => $this->title],
        default => ['model' => $this],
    };
}
```

<a name="listening-for-model-broadcasts"></a>
### 监听模型广播

将`BroadcastsEvents`trait添加到模型并定义模型的`broadcastOn`方法后，您就可以开始在客户端应用程序中监听广播的模型事件。在开始之前，您不妨查阅[监听事件](#listening-for-events)的完整文档。

首先使用`private`方法获取通道实例，然后调用`listen`方法监听指定事件。通常，赋予`private`方法的通道名称应与Laravel的[示范广播公约](#model-broadcasting-conventions)相对应。

一旦获得了通道实例，就可以使用`listen`方法来监听特定事件。由于模型广播事件与应用程序的`App\Events`目录中的“实际”事件无关，因此[事件名称](#model-broadcasting-event-conventions)必须以`.`作为前缀，以表明它不属于特定的命名空间。每个模型广播事件都有一个`model`属性，其中包含模型的所有可广播属性：

```js
Echo.private(`App.Models.User.${this.user.id}`)
    .listen('.UserUpdated', (e) => {
        console.log(e.model);
    });
```

<a name="model-broadcasts-with-react-or-vue"></a>
#### 使用 React、Vue 或 Svelte

如果您使用的是 React、Vue 或 Svelte，您可以使用LaravelEcho 附带的`useEchoModel`钩子轻松监听模型广播：

```js tab=React
import { useEchoModel } from "@laravel/echo-react";

useEchoModel("App.Models.User", userId, ["UserUpdated"], (e) => {
    console.log(e.model);
});
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoModel } from "@laravel/echo-vue";

useEchoModel("App.Models.User", userId, ["UserUpdated"], (e) => {
    console.log(e.model);
});
</script>
```

```svelte tab=Svelte
<script>
import { useEchoModel } from "@laravel/echo-svelte";

useEchoModel("App.Models.User", userId, ["UserUpdated"], (e) => {
    console.log(e.model);
});
</script>
```

您还可以指定模型事件有效负载数据的形状，提供更好的类型安全性和编辑便利性：

```ts
type User = {
    id: number;
    name: string;
    email: string;
};

useEchoModel<User, "App.Models.User">("App.Models.User", userId, ["UserUpdated"], (e) => {
    console.log(e.model.id);
    console.log(e.model.name);
});
```

<a name="client-events"></a>
## 客户事件

> [!NOTE]
> 使用[推杆通道](https://pusher.com/channels)时，您必须在[应用仪表板](https://dashboard.pusher.com/)的“应用程序设置”部分启用“客户端事件”选项才能发送客户端事件。

有时您可能希望向其他连接的客户端广播事件，而根本不需要点击Laravel应用程序。这对于诸如“键入”通知之类的事情特别有用，在这种情况下，您想要提醒应用程序的用户另一个用户正在给定屏幕上键入消息。

要广播客户端事件，可以使用 Echo 的`whisper`方法：

```js tab=JavaScript
Echo.private(`chat.${roomId}`)
    .whisper('typing', {
        name: this.user.name
    });
```

```js tab=React
import { useEcho } from "@laravel/echo-react";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().whisper('typing', { name: user.name });
```

```vue tab=Vue
<script setup lang="ts">
import { useEcho } from "@laravel/echo-vue";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().whisper('typing', { name: user.name });
</script>
```

```svelte tab=Svelte
<script>
import { useEcho } from "@laravel/echo-svelte";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().whisper('typing', { name: user.name });
</script>
```

监听客户端事件，可以使用`listenForWhisper`方法：

```js tab=JavaScript
Echo.private(`chat.${roomId}`)
    .listenForWhisper('typing', (e) => {
        console.log(e.name);
    });
```

```js tab=React
import { useEcho } from "@laravel/echo-react";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().listenForWhisper('typing', (e) => {
    console.log(e.name);
});
```

```vue tab=Vue
<script setup lang="ts">
import { useEcho } from "@laravel/echo-vue";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().listenForWhisper('typing', (e) => {
    console.log(e.name);
});
</script>
```

```svelte tab=Svelte
<script>
import { useEcho } from "@laravel/echo-svelte";

const { channel } = useEcho(`chat.${roomId}`, ['update'], (e) => {
    console.log('Chat event received:', e);
});

channel().listenForWhisper('typing', (e) => {
    console.log(e.name);
});
</script>
```

<a name="notifications"></a>
## 通知

通过将事件广播与[通知](/docs/{{version}}/notifications)配对，您的 JavaScript 应用程序可以在新通知发生时接收它们，而无需刷新页面。在开始之前，请务必阅读有关使用[广播通知通道](/docs/{{version}}/notifications#broadcast-notifications)的文档。

一旦您配置了使用广播通道的通知，您就可以使用 Echo 的`notification`方法监听广播事件。请记住，通道名称应与接收通知的实体的类名称匹配：

```js tab=JavaScript
Echo.private(`App.Models.User.${userId}`)
    .notification((notification) => {
        console.log(notification.type);
    });
```

```js tab=React
import { useEchoModel } from "@laravel/echo-react";

const { channel } = useEchoModel('App.Models.User', userId);

channel().notification((notification) => {
    console.log(notification.type);
});
```

```vue tab=Vue
<script setup lang="ts">
import { useEchoModel } from "@laravel/echo-vue";

const { channel } = useEchoModel('App.Models.User', userId);

channel().notification((notification) => {
    console.log(notification.type);
});
</script>
```

```svelte tab=Svelte
<script>
import { useEchoModel } from "@laravel/echo-svelte";

const { channel } = useEchoModel('App.Models.User', userId);

channel().notification((notification) => {
    console.log(notification.type);
});
</script>
```

在本例中，所有通过`broadcast`通道发送到`App\Models\User`实例的通知都会被回调接收。 `App.Models.User.{id}`通道的通道授权回调包含在应用程序的`routes/channels.php`文件中。

<a name="stop-listening-for-notifications"></a>
#### 停止监听通知

如果您想在没有[离开频道](#leaving-a-channel)的情况下停止监听通知，可以使用`stopListeningForNotification`的方法：

```js
const callback = (notification) => {
    console.log(notification.type);
}

// Start listening...
Echo.private(`App.Models.User.${userId}`)
    .notification(callback);

// Stop listening (callback must be the same)...
Echo.private(`App.Models.User.${userId}`)
    .stopListeningForNotification(callback);
```
