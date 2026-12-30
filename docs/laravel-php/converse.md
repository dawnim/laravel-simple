# Converse

- [简介](#introduction)
- [安装](#installation)
- [配置](#configuration)
    - [网络钩子](#webhooks)
    - [队列](#queues)
    - [速率限制](#rate-limits)
    - [数据库、缓存和存储](#database-and-cache)
- [平台](#platforms)
    - [Slack](#slack)
    - [电报](#telegram)
    - [GitHub](#github)
- [定义机器人](#defining-bots)
    - [从终端聊天](#chatting-from-the-terminal)
    - [消息防抖](#debouncing-messages)
    - [中间件](#middleware)
- [人工智能代理](#ai-agents)
    - [代理机器人](#agent-bots)
    - [代理工具](#agent-tools)
    - [工具批准](#tool-approvals)
    - [预定轮次](#scheduled-turns)
    - [提示剂](#prompting-agents)
- [处理函数](#handlers)
    - [创建处理函数](#creating-handlers)
    - [机器人事件](#bot-events)
    - [关联平台账户](#linking-platform-accounts)
    - [订阅](#subscriptions)
    - [批量消息](#batched-messages)
    - [结合代理和处理函数](#combining-agents-and-handlers)
- [线程数](#threads)
    - [发送消息](#sending-messages)
    - [编辑、删除和反应](#editing-deleting-and-reacting)
    - [打字指示器](#typing-indicators)
    - [线程元数据](#thread-metadata)
    - [留言记录](#message-history)
    - [渠道和私信](#channels-and-direct-messages)
    - [能力](#capabilities)
- [卡片](#cards)
    - [处理按钮点击](#handling-button-clicks)
    - [菜单](#menus)
    - [链接按钮](#link-buttons)
    - [原始平台有效负载](#raw-platform-payloads)
- [附件](#attachments)
- [网络聊天](#web-chat)
    - [渲染聊天](#rendering-the-chat)
    - [运行网络转弯](#running-web-turns)
    - [消息分页](#paginating-messages)
    - [启动新线程](#starting-new-threads)
    - [从浏览器发送消息](#sending-messages-from-the-browser)
    - [从浏览器发送文件](#sending-files-from-the-browser)
    - [批准浏览器中的工具](#approving-tools-in-the-browser)
    - [对聊天做出反应](#reacting-to-the-chat)
    - [处理错误](#handling-errors)
    - [识别网络用户](#identifying-web-users)
    - [允许客人](#allowing-guests)
    - [建立您自己的聊天室](#building-your-own-chat)
- [定制驱动程序](#custom-drivers)
- [修剪线程](#pruning-threads)
- [测试](#testing)
    - [测试网络聊天](#testing-web-chats)

<a name="introduction"></a>
## 简介

[Laravel 匡威](https://github.com/laravel/converse)为您提供了一个统一的 API，用于构建跨 Slack、Telegram、GitHub 和您自己的应用程序网页进行通信的聊天机器人。您只需编写一次机器人，Converse 就会处理每个平台的 Webhook、线程和消息格式。

例如，您可以构建一个支持机器人，用于回答团队 Slack 频道中的问题、回复新的 GitHub 问题以及在应用程序的帮助页面上与客户聊天。 Converse 还与[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)集成，因此人工智能代理可以回答机器人的消息，同时 Converse 管理对话记忆、打字指示器、[工具](#agent-tools)和[工具批准](#tool-approvals)。

如果您要从头开始一个新的代理项目，请查看[代理套件](/docs/{{version}}/agent-kit)，它随 Converse 一起提供，并且已经配置了 AI SDK。

<a name="installation"></a>
## 安装

匡威要求PHP8.4或更高。使用Composer将其安装到您的应用程序中：

```shell
composer require laravel/converse
```

接下来，运行`converse:install` Artisan命令：

```shell
php artisan converse:install
```

此命令发布`config/converse.php`、`routes/bot.php`以及 Converse 和 AI SDK 迁移。它还在`app/Ai/Agents`中生成`Assistant`代理，将其注册为`assistant`机器人，并提供运行数据库迁移的服务。

在安装过程中，该命令会询问您是否计划构建网络聊天。回答 yes 会在`web`连接上注册`assistant`机器人，并在使用 Vue 或 React 的Inertia应用程序中，搭建[网络聊天指南](#web-chat)中描述的聊天页面。回答没有平台连接的叶子`assistant`，直到您将其添加到`routes/bot.php`中。您可以通过`--without-web`跳过此提示。

`Assistant`代理使用AI SDK的默认提供商，因此将您的提供商的凭据（例如`OPENAI_API_KEY`）添加到`.env`。要配置其他提供商，请查看[AI SDK配置指南](/docs/{{version}}/ai-sdk#configuration)。

安装 Converse 后，使用`php artisan converse:chat assistant`在终端中测试`assistant`机器人。要了解有关终端聊天选项的更多信息，请查看[从终端聊天](#chatting-from-the-terminal)。

> [!WARNING]
> Converse 处理来自聊天平台和队列中网络聊天的消息，因此您的机器人仅在[队列工作进程](/docs/{{version}}/queues#running-the-queue-worker)运行时回复。

<a name="configuration"></a>
## 配置

Converse 将其设置保留在`config/converse.php`。其`connections`数组将每个驱动程序与单个平台帐户的凭据配对，并以每个受支持平台的一个连接开始：

```php
'connections' => [
    'slack' => [
        'driver' => 'slack',
        'bot_token' => env('SLACK_BOT_TOKEN'),
        'webhook_secret' => env('SLACK_WEBHOOK_SECRET'),
    ],

    'telegram' => [
        'driver' => 'telegram',
        'bot_token' => env('TELEGRAM_BOT_TOKEN'),
        'bot_username' => env('TELEGRAM_BOT_USERNAME'),
        'webhook_secret' => env('TELEGRAM_WEBHOOK_SECRET'),
    ],

    'github' => [
        'driver' => 'github',
        'app_id' => env('GITHUB_APP_ID'),
        'private_key' => env('GITHUB_PRIVATE_KEY'),
        'webhook_secret' => env('GITHUB_WEBHOOK_SECRET'),
    ],

    'web' => [
        'driver' => 'web',
        // ...
    ],
],
```

由于每个连接代表一个帐户，因此您可以使用同一驱动程序定义多个连接，例如用于单独 Slack 工作区的两个 Slack 连接。要了解`web`连接的选项，请查看[运行网络转弯](#running-web-turns)。

<a name="webhooks"></a>
### 网络钩子

每个机器人都会通过以下 URL 接收其连接的 Webhook：

```text
{APP_URL}/converse/{bot}/{connection}
```

例如，名为`support`的机器人在`/converse/support/slack`处接收 Slack webhooks。 Converse 会立即验证并确认每个传入的 Webhook，然后处理队列中的事件。

机器人仅接受`routes/bot.php`中的[在该机器人上注册](#defining-bots)连接的 Webhook。 Converse 会为发送到任何未注册连接的 webhook 返回`404`状态代码，包括平台的验证请求。在配置平台之前，在其连接上注册机器人。

<a name="queues"></a>
### 队列

Converse 使用应用程序的默认队列连接和队列名称，除非您用`CONVERSE_QUEUE_CONNECTION`和`CONVERSE_QUEUE_NAME`覆盖它们：

```ini
CONVERSE_QUEUE_CONNECTION=redis
CONVERSE_QUEUE_NAME=converse
```

默认情况下，应答机器人消息的队列任务会在 60 秒后超时。如果您的代理调用了多个慢速工具，请使用`CONVERSE_TURN_TIMEOUT`提高限制，保持队列连接的[`retry_after`](/docs/{{version}}/queues#job-expiration)值高于超时：

```ini
CONVERSE_TURN_TIMEOUT=180
```

此超时也适用于网络聊天回合，如[运行网络转弯](#running-web-turns)中所述。

<a name="rate-limits"></a>
### 速率限制

当 Slack、Telegram 或 GitHub 对 API 请求进行速率限制时，Converse 会等待平台要求的持续时间，然后再重试。对于短暂等待（默认情况下最多 5 秒），Converse 会暂停任务并就地重试请求。您可以通过将`rate_limit_wait`添加到`config/converse.php`中的`turns`数组来调整该阈值：

```php
'turns' => [
    // ...
    'rate_limit_wait' => 10,
],
```

对于较长的等待时间，Converse 会将任务释放回您的[队列](#queues)，以便一旦等待到期，它会再次运行，并将速率受限的操作、反应和命令释放回队列中。默认情况下，每个任务最多可以尝试 3 次，您可以通过`turns`数组中的`max_attempts`进行更改。一旦尝试用完，Converse 就会放弃回合，并且不会发送失败消息。由于`sync`、`deferred`和`background`队列驱动程序无法延迟任务，因此这些驱动程序上的速率限制任务会立即失败，并且 Converse 会在下一条消息到达时重新处理其消息。

重试处理函数从头开始运行，因此它会重新发送在达到速率限制之前发送的所有消息。对于代理机器人，Converse 会缓存已完成的回复，并在下次尝试时发送它，而不会再次提示代理，除非同时收到新消息。

在轮次之外，例如在您自己的队列任务中，速率限制的请求会抛出`RateLimitedException`。调用其`retryAfter`方法获取等待秒数：

```php
use Laravel\Converse\Exceptions\RateLimitedException;

try {
    $thread->send('Your deployment finished.');
} catch (RateLimitedException $exception) {
    $this->release($exception->retryAfter());
}
```

<a name="database-and-cache"></a>
### 数据库、缓存和存储

Converse 将线程和消息存储在应用程序的默认数据库连接上，并使用默认缓存存储在机器人应答时锁定每个线程。缓存存储必须支持[原子锁](/docs/{{version}}/cache#atomic-locks)，并且如果跨多个服务器运行队列工作程序，则每个工作程序必须共享相同的缓存存储。设置`CONVERSE_DB_CONNECTION`和`CONVERSE_CACHE_STORE`选择不同的数据库连接或缓存存储：

```ini
CONVERSE_DB_CONNECTION=pgsql
CONVERSE_CACHE_STORE=redis
```

Converse 将[用户发送的文件](#attachments)保存到应用程序的默认文件系统磁盘。由于队列工作进程在处理消息时存储每个文件，并且您的 Web 服务器稍后可能会将其提供给浏览器，因此两个进程必须能够访问同一磁盘。当您的队列工作程序在与 Web 服务器不同的服务器上运行时（如[Laravel Cloud](https://cloud.laravel.com)），请将附件存储在对象存储（例如 S3 存储桶）中。

<a name="platforms"></a>
## 平台

Converse 附带 Slack、Telegram 和 GitHub 的驱动程序。每个平台都需要自己的凭据，并将 Webhook 发送到公共 HTTPS URL，例如您的[Laravel Cloud](https://cloud.laravel.com)域或来自[Laravel 畜群](https://herd.laravel.com)、[暴露](https://expose.dev)或[恩格罗克](https://ngrok.com/)的隧道。

运行`converse:setup` Artisan命令连接平台并将其凭据写入本地`.env`文件。如果 Webhook URL 指向已部署的环境，请将这些变量也复制到您的生产环境中。当您的 URL 发生变化时，您可以重新运行`converse:setup`，并且当多个机器人共享连接时，可以通过`--bot`。

<a name="slack"></a>
### Slack

连接 Slack 机器人的最快方式是`converse:setup`。确保你先有[在`slack`连接上注册您的机器人](#webhooks)，然后运行：

```shell
php artisan converse:setup slack
```

该命令使用应用程序配置令牌创建 Slack 应用程序，您可以在[api.slack.com/apps](https://api.slack.com/apps)处的**您的应用程序配置令牌**下生成该令牌。 Converse 不会保存该令牌。安装应用程序并粘贴其机器人令牌后，该命令会将`SLACK_BOT_TOKEN`和`SLACK_WEBHOOK_SECRET`写入`.env`，并将应用程序指向您的 webhook URL，Slack 会立即验证该 URL。

<a name="configuring-slack-manually"></a>
#### 手动配置 Slack

如果您想自己创建 Slack 应用程序，请确保您的应用程序可以通过公共 HTTPS URL 访问，并且您的机器人首先是[已在`slack`连接上注册](#webhooks)，因为一旦您创建应用程序，Slack 就会发送验证请求。在本地开发时，使用[Cloudflare 隧道](https://developers.cloudflare.com/tunnel/)、[暴露](https://expose.dev)或[恩格罗克](https://ngrok.com/)等隧道公开您的应用程序。

打开[api.slack.com/apps](https://api.slack.com/apps)，点击**创建新应用**，选择**从清单**，然后选择您的工作空间。粘贴下面的清单，将`support`替换为您的机器人名称，将每个 URL 替换为您的机器人的[网络钩子 URL](#webhooks)：

```json
{
    "display_information": {
        "name": "support"
    },
    "features": {
        "app_home": {
            "home_tab_enabled": false,
            "messages_tab_enabled": true,
            "messages_tab_read_only_enabled": false
        },
        "bot_user": {
            "display_name": "support",
            "always_online": true
        },
        "agent_view": {
            "agent_description": "Answers questions from the support team."
        },
        "slash_commands": [
            {
                "command": "/support",
                "url": "https://example.com/converse/support/slack",
                "description": "Talk to the support bot",
                "should_escape": false
            }
        ]
    },
    "oauth_config": {
        "scopes": {
            "bot": [
                "app_mentions:read",
                "assistant:write",
                "channels:history",
                "channels:read",
                "chat:write",
                "chat:write.public",
                "commands",
                "files:read",
                "files:write",
                "groups:history",
                "groups:read",
                "im:history",
                "im:read",
                "im:write",
                "mpim:history",
                "mpim:read",
                "reactions:read",
                "reactions:write",
                "users:read"
            ]
        },
        "pkce_enabled": false
    },
    "settings": {
        "event_subscriptions": {
            "request_url": "https://example.com/converse/support/slack",
            "bot_events": [
                "app_mention",
                "message.channels",
                "message.groups",
                "message.im",
                "message.mpim",
                "reaction_added",
                "reaction_removed"
            ]
        },
        "interactivity": {
            "is_enabled": true,
            "request_url": "https://example.com/converse/support/slack"
        },
        "org_deploy_enabled": false,
        "socket_mode_enabled": false,
        "token_rotation_enabled": false,
        "is_mcp_enabled": false
    }
}
```

创建 Slack 应用程序后，Slack 会警告请求 URL 尚未验证。这是预期的，因为在您配置签名密钥之前，Converse 会拒绝 Slack 的验证请求。

在工作区中安装 Slack 应用程序，然后将 **安装应用程序** 中的“Bot User OAuth Token” 和 **基本信息** 中的“签名密钥”复制到环境变量中：

```ini
SLACK_BOT_TOKEN=xoxb-your-bot-token
SLACK_WEBHOOK_SECRET=your-signing-secret
```

重新部署您的应用程序，然后在 **应用程序清单** 页面上的警告中单击 **单击此处进行验证**。 Slack 重新发送验证质询，Converse 确认端点。

接下来，通过在每个频道中发送`/invite @support`来邀请机器人进入它应该读取的每个频道。该机器人会在没有邀请的情况下接收直接消息。每当您更改其范围时，请在工作区中重新安装 Slack 应用程序。

仅当您的机器人的[处理函数](#creating-handlers)实现`HandlesCommands`时，您的机器人才会响应清单的`/support`斜杠命令，因为代理机器人不会自行响应斜杠命令。如果不需要斜杠命令，请从清单中删除`slash_commands`块。

<a name="telegram"></a>
### 电报

连接 Telegram 机器人最快的方式是`converse:setup`。确保你先有[在`telegram`连接上注册您的机器人](#webhooks)，然后运行：

```shell
php artisan converse:setup telegram
```

该命令将引导您使用[@BotFather](https://t.me/botfather)创建机器人，将`TELEGRAM_BOT_TOKEN`、`TELEGRAM_BOT_USERNAME`和`TELEGRAM_WEBHOOK_SECRET`写入`.env`，并使用 Telegram 注册机器人的 webhook URL。

<a name="configuring-telegram-manually"></a>
#### 手动配置 Telegram

如果您想自己配置机器人，请将`/newbot`发送至[@BotFather](https://t.me/botfather)。将机器人的令牌、不带`@`的用户名以及随机 webhook 密钥添加到`.env`。 Telegram 允许在秘密中使用字母、数字、下划线和连字符：

```ini
TELEGRAM_BOT_TOKEN=123456789:your-bot-token
TELEGRAM_BOT_USERNAME=support_bot
TELEGRAM_WEBHOOK_SECRET=your-random-secret
```

接下来，使用 Telegram 注册机器人的 Webhook URL 和密钥，替换您的机器人令牌、Webhook URL 和密钥：

```shell
curl -X POST "https://api.telegram.org/bot<your-bot-token>/setWebhook" \
    -d "url=https://example.com/converse/support/telegram" \
    -d "secret_token=<your-webhook-secret>" \
    -d "allowed_updates=[\"message\",\"edited_message\",\"channel_post\",\"edited_channel_post\",\"callback_query\",\"message_reaction\"]"
```

默认情况下，Telegram 的隐私模式限制机器人对直接针对它的消息进行分组，例如对机器人的命令和回复。要接收群组中的每条消息，请发送`/setprivacy`给BotFather，选择“禁用”，然后从每个群组中删除机器人并将其添加回来。 Telegram 还仅向作为群组管理员的机器人传递反应事件。

在 Telegram 上，每个聊天都是一个频道。在启用主题的组中，每个主题都是其自己的线程。否则，整个聊天就是一个线程。

<a name="github"></a>
### GitHub

在 GitHub 上，存储库是一个通道，每个问题或拉取请求是一个线程，每个评论是一条消息。您的机器人将评论作为 GitHub 应用程序发布。

连接 GitHub 机器人的最快方式是`converse:setup`。确保你先有[在`github`连接上注册您的机器人](#webhooks)，然后运行：

```shell
php artisan converse:setup github
```

该命令会打开一个 GitHub 页面，其中预先填充了机器人所需的权限、事件和 Webhook URL。在 GitHub 上确认后，该命令会将`GITHUB_APP_ID`、`GITHUB_PRIVATE_KEY`、`GITHUB_WEBHOOK_SECRET`、`GITHUB_CLIENT_ID`和`GITHUB_CLIENT_SECRET`写入`.env`，并打印安装应用程序的链接。

<a name="configuring-github-manually"></a>
#### 手动配置 GitHub

如果您想自己创建 GitHub 应用程序，请为您的用户或组织打开 **设置 > 开发人员设置 > GitHub 应用程序**，单击 **新建 GitHub 应用程序**，然后配置以下设置：

<div class="content-list" markdown="1">

- **Webhook URL**：您的机器人的[网络钩子 URL](#webhooks)，例如`https://example.com/converse/support/github`。
- **Webhook 秘密**：Converse 用于验证每个 Webhook 的随机字符串。
- **存储库权限**：**问题**和**拉取请求**的“读取和写入”，以及**元数据**的“只读”。
- **订阅事件**：**问题**、**问题评论**、**拉取请求**和**拉取请求审核评论**。
- **此 GitHub 应用程序可以安装在哪里？**：如果应用程序应为您自己以外的帐户提供服务，则“任何帐户”。

</div>

创建应用程序后，复制其“应用程序 ID”并单击 **生成私钥**。在您的机器人服务的存储库上安装应用程序，然后将应用程序 ID、私钥和 webhook 密钥添加到`.env`。将密钥用双引号括起来，以便它可以跨越多行，或传递指向密钥文件的`file://` URL：

```ini
GITHUB_APP_ID=123456
GITHUB_WEBHOOK_SECRET=your-random-secret
GITHUB_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA...
-----END RSA PRIVATE KEY-----"

# Or...
GITHUB_PRIVATE_KEY=file:///path/to/your-app.private-key.pem
```

对于托管在 GitHub Enterprise Server 上的存储库，将带有实例 API URL 的`base_url`选项添加到`config/converse.php`中的`github`连接：

```php
'github' => [
    'driver' => 'github',
    // ...
    'base_url' => 'https://github.example.com/api/v3',
],
```

<a name="github-platform-differences"></a>
#### GitHub 平台差异

问题或拉取请求的正文是其线程中的第一条消息。对拉取请求的 **文件已更改** 选项卡的评论形成单独的线程，因此您的机器人的回复显示在它回答的评论评论下方。 Converse 将`@{slug}`和`@{slug}[bot]`都视为提及，其中`{slug}`是您的 GitHub 应用程序的 slug。

GitHub 将评论呈现为 GitHub Flavored Markdown。 Converse 将纯字符串作为文字文本发布，因此 Markdown 字符会被转义，并且`@`句柄不会通知任何人。要格式化评论或提及用户，请发送[`Markdown`实例](#sending-messages)。 Converse 还将[卡片](#cards)渲染为 Markdown，将链接按钮变成链接，将其他控件变成粗体标签。

由于 GitHub 不支持交互按钮，[工具批准](#tool-approvals)请求要求用户回复`approve`或`reject`等单词。回复中可能会提到机器人，如`@support approve`。

在 GitHub 上，事件的[用户](#bot-events) `id`方法返回作者的 GitHub 登录信息，例如`taylorotwell`。

您的机器人可以添加和删除 GitHub 支持的八种反应，这些反应映射到这些`Emoji`枚举案例：`ThumbsUp`、`ThumbsDown`、`Laugh`、`Thinking`、`Heart`、`Party`、`Rocket`和`Eyes`。 GitHub 不会向您的机器人传递反应事件，虽然您的机器人可以编辑问题或拉取请求正文，但无法删除它。要查看 GitHub 支持哪些其他功能，请查看[能力](#capabilities)表。

<a name="github-installation-tokens"></a>
#### GitHub 安装令牌

有时，另一个 GitHub 客户端（例如 GitHub 的 MCP 服务器）应该充当您的机器人。您可以使用`installationToken`方法向 GitHub 驱动程序请求安装访问令牌，而不是自己签署 GitHub 应用令牌。由于`Converse::connection`可能返回任何驱动程序，因此在调用之前检查`GithubDriver`：

```php
use Laravel\Converse\Drivers\Github\GithubDriver;
use Laravel\Converse\Facades\Converse;

$github = Converse::connection('github');

if ($github instanceof GithubDriver) {
    $token = $github->installationToken('laravel/converse');
}
```

默认情况下，令牌只能到达您指定的存储库，这使得可以安全地将其交给代理工具。如果客户端需要您的 GitHub 应用程序安装所服务的每个存储库，请将`scoped`参数设置为`false`。然后 Converse 返回它用于自己的 GitHub 请求的相同令牌：

```php
$token = $github->installationToken('laravel/converse', scoped: false);
```

GitHub 安装令牌一小时后过期。 Converse 会缓存每个令牌并在过期前替换它，因此您应该在每次需要令牌时调用`installationToken`而不是自己存储该值。

<a name="defining-bots"></a>
## 定义机器人

您使用`Converse`门面在`routes/bot.php`中注册机器人。运行`converse:install`已经在那里注册了`assistant`机器人：

```php
use App\Ai\Agents\Assistant;
use Laravel\Converse\Facades\Converse;

Converse::agent('assistant', Assistant::class)
    ->connections([
        'web',
        // 'slack',
        // 'telegram',
    ]);
```

每个机器人都有一个名称、一个或多个[连接](#configuration)，以及一个人工智能代理或一个应答传入消息的处理函数：

<div class="content-list" markdown="1">

- **代理机器人**用[人工智能代理](#ai-agents)回复消息并用`Converse::agent`注册。选择一个代理机器人进行开放式对话，例如回答支持问题。
- **处理函数机器人**使用您编写的PHP [处理函数](#handlers)类回复消息，并注册为`Converse::bot`。为可预测的命令和工作流程选择一个处理函数机器人，例如当有人键入`/deploy`时运行部署。

</div>

代理机器人还可以与特定事件（例如斜线命令）的处理函数配对。要了解它们如何协同工作，请查看[结合代理和处理函数](#combining-agents-and-handlers)。

生成`php artisan make:bot SupportAgent --agent`的代理，或者`php artisan make:bot DeployBot`的处理函数。要了解如何自定义每个类别，请查看[代理机器人](#agent-bots)和[创建处理函数](#creating-handlers)。将它们注册到`routes/bot.php`中，使用`connection`表示一个或多个连接名称，或使用`connections`表示数组：

```php
use App\Ai\Agents\SupportAgent;
use App\Bots\DeployBot;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack', 'telegram');

Converse::bot('deploy', DeployBot::class)
    ->connection('slack');
```

每次机器人在线程中回答新消息时称为“轮次”。 Converse 每个线程一次最多运行一圈。

要检查每个已注册的机器人及其连接，请运行`converse:list` Artisan命令：

```shell
php artisan converse:list
```

<a name="chatting-from-the-terminal"></a>
### 从终端聊天

在构建机器人时，您可以使用`converse:chat`在终端中与它本地聊天：

```shell
php artisan converse:chat support
```

要以应用程序用户之一的身份聊天，请将用户 ID 传递给`--user`。 Converse 通过在机器人的`web`连接上配置的防护或您应用程序的默认防护来加载用户，并通过您的[用户解析器](#identifying-web-users)（如果您已定义）运行它。每个机器人事件的`user`方法返回该用户，代理机器人将它们作为其[`$participant`](#agent-bots)接收，如在`web`连接上一样：

```shell
php artisan converse:chat support --user=1
```

终端聊天在您的 shell 中同步运行，因此不需要聊天平台、部署或队列工作进程。对于代理机器人，它还会打印代理调用的每个工具。

您输入的每一行都会作为直接消息到达。如果处理函数实现了`HandlesMentions`而不实现`HandlesDirectMessages`或`HandlesMessages`，Converse 会将终端消息传递给`handleMention`，因此`make:bot`生成的处理函数会立即应答它们。

以`/`开头的行以斜线命令形式到达，但内置终端聊天命令除外，您可以通过输入`/help`列出这些命令。输入`exit`或按 Esc 键退出聊天。该命令打印线程的 ID，以便您稍后可以使用`--thread`恢复对话。恢复用户对话时，请传递您开始时使用的相同的`--user`ID。

当您的应用程序仅定义一个机器人时，您可以省略机器人名称。您还可以传递消息作为第二个参数来发送单个提示、打印回复并退出：

```shell
php artisan converse:chat support "Where is my order?"
```

<a name="debouncing-messages"></a>
### 消息防抖

人们经常连续发送几条短信而不是一段短信。消息到达后调用`debounce`等待几秒钟再开始回合，这样 Converse 将后续消息分组到同一个回合中：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->debounce(3);
```

要对每个机器人应用默认的去抖动延迟，请在`.env`中设置`CONVERSE_TURN_DEBOUNCE`。

<a name="middleware"></a>
### 中间件

中间件可让您在机器人处理传入的机器人事件之前检查、转换或删除这些事件。在`app/Bots/Middleware`和`make:bot-middleware`处生成中间件类：

```shell
php artisan make:bot-middleware EnsureUserIsEmployee
```

调用`$next($event)`将事件传递给您的机器人，或返回`null`将其删除：

```php
<?php

namespace App\Bots\Middleware;

use Closure;
use Laravel\Converse\Contracts\BotEvent;

class EnsureUserIsEmployee
{
    /**
     * Handle an incoming bot event.
     */
    public function handle(BotEvent $event, Closure $next): mixed
    {
        if (! in_array($event->user()->id(), config('services.slack.employees', []))) {
            return null;
        }

        return $next($event);
    }
}
```

使用`middleware`将中间件附加到`routes/bot.php`中的机器人，该机器人接受类名、闭包和中间件实例：

```php
use App\Ai\Agents\SupportAgent;
use App\Bots\Middleware\EnsureUserIsEmployee;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->middleware(EnsureUserIsEmployee::class);
```

例如，要限制机器人直接发送消息，请传递一个丢弃所有其他事件的闭包：

```php
use App\Ai\Agents\SupportAgent;
use Closure;
use Laravel\Converse\Contracts\BotEvent;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->middleware(function (BotEvent $event, Closure $next) {
        return $event->isDirectMessage() ? $next($event) : null;
    });
```

当将中轮到达的[批次](#batched-messages)条消息转换到下一轮时，您的中间件会为批次中的每条消息运行一次。中间件丢弃的消息将被排除在外，而传递的最新消息将驱动它。

中间件也运行[预定的](#scheduled-turns)和[提示](#prompting-agents)轮，其中用户是匿名的，所以上面的`EnsureUserIsEmployee`会丢弃它们。如果您想让这些转弯通过，请勾选`$event->isScheduled()`。

<a name="ai-agents"></a>
## 人工智能代理

任何使用[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)构建的代理都可以回复机器人的消息。 Converse 将 AI SDK 作为依赖项安装，并且`converse:install`发布存储对话历史记录所需的迁移代理。

<a name="agent-bots"></a>
### 代理机器人

回答机器人消息的代理应该使用 AI SDK 的[`RemembersConversations`](/docs/{{version}}/ai-sdk#remembering-conversations)trait，以便它在对话历史记录中保留来自每个线程的早期消息。运行`make:bot`和`--agent`会生成一个已应用该trait的代理，或者您可以使用AI SDK的`make:agent`命令生成一个代理并自己添加该trait：

```shell
php artisan make:bot SupportAgent --agent
```

一旦注册到`Converse::agent`，代理就会回答提及、直接消息和订阅线程中的消息，Converse 在工作时会显示打字指示器。与处理函数机器人不同，代理机器人不会等待正在进行的轮次完成：如果新消息在轮次中到达，Converse 会停止当前轮次，并针对每条等待消息开始新一轮轮次。停止转动不会撤消工具已经执行的工作。

在 Slack、Telegram 和`converse:chat`上，代理机器人不响应斜线命令。要处理斜线命令，[将代理与处理函数配对](#combining-agents-and-handlers)实现`HandlesCommands`。在`web`连接上，仅当机器人的处理函数实现`HandlesCommands`时，以`/`开头的消息才会被视为斜线命令。否则，它将作为常规消息到达代理。

默认情况下，代理机器人会订阅有人提及的每个线程，因此后续回复不需要再次提及。调用`routes/bot.php`中的`unsubscribeFromMentions`要求在每条消息中提及：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->unsubscribeFromMentions();
```

如果需要选择运行时由哪个代理处理回合，请将闭包传递给`Converse::agent`。 Converse 将当前的`Thread`传递给闭包：

```php
use App\Ai\Agents\ConciergeAgent;
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Thread;

Converse::agent('support', fn (Thread $thread) => $thread->isDirectMessage()
    ? new ConciergeAgent
    : new SupportAgent
)->connection('slack');
```

你的闭包还可以声明一个`$message`参数来接收最新的`BotEvent`，比如将发送者传递给你的代理。在预定的轮次和[提示](#prompting-agents)次轮次中，该用户是匿名的：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Contracts\BotEvent;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', fn (BotEvent $message) => new SupportAgent($message->user()))
    ->connection('slack');
```

在[`web`连接](#web-chat)上，或者当[从终端聊天](#chatting-from-the-terminal)加`--user`时，你的闭包还可以声明一个`$participant`参数来接收聊天的所有者。通常，这是您的应用程序的经过身份验证的用户，因此您可以将它们传递给您的代理及其工具，以将查询范围限制到他们自己的记录：

```php
use App\Ai\Agents\Assistant;
use App\Models\User;
use Laravel\Converse\Facades\Converse;

Converse::agent('assistant', fn (?User $participant) => new Assistant($participant))
    ->connection('web');
```

> [!WARNING]
> Web 轮流在您的队列上运行，其中没有用户经过身份验证，因此`auth()->user()`在您的代理及其工具内返回`null`。将`$participant`传递给您的代理人。对于[客人](#allowing-guests)和其他连接，`$participant`是`null`，除非您从终端与`--user`聊天。

<a name="agent-tools"></a>
### 代理工具

Converse 为每个代理机器人提供了用于与当前线程交互的内置工具。使用这些工具，代理可以读取线程历史记录、查找用户和频道、下载附件、添加和删除反应以及管理线程订阅。这些工具按功能分组：

<div class="overflow-auto">

| 集团 | 工具 | 默认启用 |
| --- | --- | --- |
| `threadContext` | `ListMessages`, `ListUsers`, `GetUser`, `GetChannel`, `DownloadAttachment` | 是的 |
| `reactions` | `AddReaction`, `RemoveReaction` | 是的 |
| `subscriptions` | `Subscribe`, `Unsubscribe` | 是的 |
| `messaging` | `SendMessage`, `EditMessage`, `DeleteMessage`, `UpdateStatus` | 否 |
| `cards` | `SendCard`, `EditCard` | 否 |

</div>

Converse 仅注册当前线程支持的工具。例如，只有平台支持[反应](#capabilities)时才注册反应工具，私信中不注册`ListUsers`、`GetChannel`、`Subscribe`、`Unsubscribe`。由于网络聊天只有一个用户且没有通道，因此`web`连接上的代理不会收到任何默认工具。

要禁用代理机器人的特定默认工具，请在`routes/bot.php`中调用`withoutTools`：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Ai\Tools\Subscribe;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->withoutTools([Subscribe::class]);
```

`messaging`、`cards`组默认关闭。要启用它们，请使用`Converse::tools()`从代理的`tools`方法返回它们：

```php
use Laravel\Converse\Facades\Converse;

/**
 * Get the tools available to the agent.
 *
 * @return Tool[]
 */
public function tools(): iterable
{
    return [
        ...Converse::tools()->messaging(),
        ...Converse::tools()->cards(),
    ];
}
```

`cards`工具让客服人员可以通过按钮发送交互式[卡片](#cards)。单击其中一个按钮将开始代理的新一轮。要使用您自己的PHP代码来处理按钮点击，请使用实现[`HandlesActions`](#handling-button-clicks)的[将代理与处理函数配对](#combining-agents-and-handlers)。 Converse 仍然自动处理工具批准按钮。

在 Slack 上，您还可以从代理的`tools`方法返回`SendEphemeralMessage`，以发送仅对开始回合的用户可见的回复。与分组工具不同，默认为`SendEphemeralMessage` [需要批准](#tool-approvals)。如果客服人员应在不询问的情况下发送临时消息，请调用`withoutApproval`：

```php
use Laravel\Converse\Ai\Tools\Slack\SendEphemeralMessage;

/**
 * Get the tools available to the agent.
 *
 * @return Tool[]
 */
public function tools(): iterable
{
    return [
        (new SendEphemeralMessage)->withoutApproval(),
    ];
}
```

您自己的[人工智能SDK工具](/docs/{{version}}/ai-sdk#tools)与匡威的工具一起运行。要根据线程有条件地注册自定义工具，请向该工具添加`shouldRegister`方法。 Converse 传递当前的`Thread`，从[服务容器](/docs/{{version}}/container)注入任何其他类型提示的依赖项，并仅在方法返回`true`时注册该工具：

```php
use Laravel\Converse\Enums\Capability;
use Laravel\Converse\Thread;

/**
 * Determine if the tool should be registered for the given thread.
 */
public function shouldRegister(Thread $thread): bool
{
    return $thread->supports(Capability::EditMessage);
}
```

仅当机器人正在回复话题时，Converse 才会调用`shouldRegister`。如果您直接提示代理，如`(new SupportAgent)->prompt('...')`中所示，您的自定义工具始终会注册，而`Converse::tools()`返回的组为空，因为它们需要活动线程。

<a name="using-the-current-thread-in-tools"></a>
#### 在工具中使用当前线程

您的自定义工具还可以作用于当前线程，例如发送卡片。从[服务容器](/docs/{{version}}/container)解析`Laravel\Converse\ThreadContext`并调用其`thread`方法，当您直接在机器人外部提示代理时，该方法返回`null`：

```php
use App\Models\Order;
use Laravel\Ai\Tools\Request;
use Laravel\Converse\Cards\Card;
use Laravel\Converse\Cards\Text;
use Laravel\Converse\ThreadContext;
use Stringable;

/**
 * Execute the tool.
 */
public function handle(Request $request): Stringable|string
{
    $thread = app(ThreadContext::class)->thread();

    if ($thread === null) {
        return 'This tool may only be used in a chat.';
    }

    $order = Order::findOrFail($request['order_id']);

    $thread->send(
        Card::make("Order #{$order->id}")
            ->withChildren(Text::make("**Total:** {$order->total}"))
            ->withFallback("Order #{$order->id}"),
    );

    return 'The order card was sent.';
}
```

<a name="tool-approvals"></a>
### 工具批准

每当代理机器人调用[需要批准](/docs/{{version}}/ai-sdk#human-tool-approval)的工具时，Converse 就会暂停回合并发送带有 **批准** 和 **拒绝** 按钮的卡片。一旦用户做出回应，Converse 就会继续进行。您自己的需要批准的工具会自动运行，无需额外配置。

> [!NOTE]
> 工具批准需要使用`RemembersConversations`trait的代理。

Converse 的内置工具组默认不需要批准。要要求特定工具获得批准，请将其类名称传递给工具组上的`requireApproval`：

```php
use Laravel\Converse\Ai\Tools\SendMessage;
use Laravel\Converse\Facades\Converse;

/**
 * Get the tools available to the agent.
 *
 * @return Tool[]
 */
public function tools(): iterable
{
    return [
        ...Converse::tools()->messaging()->requireApproval(SendMessage::class),
    ];
}
```

不带参数调用`requireApproval`需要该组中支持它的每个工具的批准。 `threadContext`工具和`UpdateStatus`从来不需要批准。

只有其消息开始轮流的用户才能回答批准请求。在[预定的](#scheduled-turns)和[提示](#prompting-agents)回合中，如果没有用户开始回合，则线程中的任何人都可以回答。

用户可以通过点击按钮或用`yes`、`approve`、`no`或`reject`等单个单词进行回复。在没有按钮的平台上，比如[GitHub](#github-platform-differences)，文字回复是唯一的选择。

批准卡完整显示了该工具的所有参数。如果参数太大而平台无法显示，Converse 会拒绝运行该工具，并通知线程中的用户请求太大而无法查看。

在聊天平台上，待审批默认在一小时后过期。要更改该持续时间，请将以秒为单位的`approval_ttl`添加到`config/converse.php`中的`turns`数组中：

```php
'turns' => [
    // ...
    'approval_ttl' => 7200,
],
```

当请求批准并做出决定时，Converse 在聊天平台上发送`ApprovalRequested`和`ApprovalResolved` [事件](/docs/{{version}}/events)。在`AppServiceProvider`的`boot`方法中注册监听器来审核或记录每个决策：

```php
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Log;
use Laravel\Converse\Events\ApprovalResolved;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Event::listen(function (ApprovalResolved $event) {
        Log::info('Tool approval resolved.', ['approved' => $event->isApproved()]);
    });
}
```

在`web`连接上，浏览器渲染并提交批准请求，Converse 调度`WebApprovalRequested`和`WebApprovalResolved`。要在前端处理审批，请查看[浏览器中的批准工具](#approving-tools-in-the-browser)。

<a name="scheduled-turns"></a>
### 预定轮次

代理机器人可以通过Laravel的[任务调度程序](/docs/{{version}}/scheduling)按计划运行。在`routes/bot.php`中，根据提示和可选的日程名称调用`schedule`，调用`in`选择目的地，然后链接任意[调度频率法](/docs/{{version}}/scheduling#schedule-frequency-options)：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->connection('slack')
    ->schedule('Summarize yesterday and flag anything unusual.', 'daily-summary')
    ->in('slack', '#general')
    ->weekdays()
    ->dailyAt('09:00');
```

可选的第二个参数命名时间表，以便您可以用`converse:schedule:run`触发它。由于该名称默认为机器人的名称，因此当机器人定义多个计划时，请为每个计划指定一个唯一的名称。

`in`方法接受频道 ID 或名称，例如`#general`，在 Slack 上它还接受用户名，例如`@taylor`来发送直接消息。呼叫`connection`后，您可以多次链接`in`以瞄准多个目的地。

如果代理决定没有任何内容可报告，例如当被要求发布失败的部署并且没有失败时，Converse 不会发送任何消息。当代理发帖时，用户可以在该线程中回复，而无需提及机器人。

默认情况下，时间表使用应用程序的时区。在`.env`中设置`CONVERSE_SCHEDULES_TIMEZONE`以更改每个计划的默认值，或将`timezone`链接到单个计划上：

```php
->weekdays()
->dailyAt('09:00')
->timezone('Europe/Lisbon');
```

要禁用所有计划轮次（例如在本地计算机上），请在`.env`中设置`CONVERSE_SCHEDULES_ENABLED=false`。

用`converse:schedule:list`列出每个已注册的时间表，或用`converse:schedule:run`立即将一个调度到您的队列中：

```shell
php artisan converse:schedule:list

php artisan converse:schedule:run support daily-summary
```

> [!NOTE]
> 预定的轮班需要一个正在运行的[调度程序](/docs/{{version}}/scheduling#running-the-scheduler)和一个队列工作进程。

<a name="prompting-agents"></a>
### 提示剂

当应用程序中的事件应触发代理轮流时，例如事件监听器或队列任务内的部署失败，请在从代理机器人检索的线程上调用`prompt`。与预定轮次一样，提示轮次在您的队列中运行：

```php
use Laravel\Converse\Facades\Converse;

Converse::bot('support')
    ->thread('slack', '#deployments')
    ->prompt("Deployment {$deployment->id} failed. Find out why and tell the team.");
```

传递`key`参数使提示幂等。 Converse 会忽略同一线程中具有相同键的任何后续提示，从而防止重试任务触发重复轮次：

```php
->prompt('Summarize the incident.', key: "incident-{$incident->id}");
```

与传入的用户消息不同，提示轮会等待线程中的任何活动轮完成，而不是中断它。与预定的轮班一样，如果特工认为没有什么可报告的，匡威就不会发布任何内容。

<a name="handlers"></a>
## 处理函数

处理函数机器人使用您自己的PHP代码而不是人工智能代理来回复消息。例如，处理函数机器人可能会在有人运行`/deploy`时触发部署，或者在订单需要审核时发布交互式卡。

<a name="creating-handlers"></a>
### 创建处理函数

使用`make:bot` Artisan命令在`app/Bots`中生成新的处理函数：

```shell
php artisan make:bot DeployBot
```

Converse 通过[服务容器](/docs/{{version}}/container)解析处理函数，因此您可以在构造函数中键入提示任何依赖项。为您的处理函数应接收的每种类型的事件实施契约：

```php
<?php

namespace App\Bots;

use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Contracts\HandlesMentions;

class DeployBot implements HandlesMentions
{
    /**
     * Handle a message that mentions the bot.
     */
    public function handleMention(Message $message): void
    {
        $message->thread()->send('Hello, '.($message->user()->name() ?? 'there').'!');
    }
}
```

Converse 在`Laravel\Converse\Contracts`中提供了这些处理函数契约，按照 Converse 检查它们的顺序列出：

<div class="overflow-auto">

| 契约 | 方法 | 收到 |
| --- | --- | --- |
| `HandlesDirectMessages` | `handleDirectMessage` | 消息直接发送到机器人。 |
| `HandlesSubscribedMessages` | `handleSubscribedMessage` | [订阅的线程](#subscriptions)中的留言。 |
| `HandlesMentions` | `handleMention` | 提及机器人的消息。 |
| `HandlesMessages` | `handleMessage` | 任何其他消息。 |
| `HandlesMessageUpdates` | `handleMessageUpdate` | 已编辑的消息。 |
| `HandlesMessageDeletions` | `handleMessageDeletion` | 已删除的消息。 |
| `HandlesCommands` | `handleCommand` | 斜线命令。 |
| `HandlesActions` | `handleAction` | 按钮点击和菜单选择。 |
| `HandlesReactions` | `handleReaction` | 表情符号反应。 |
| `HandlesFallback` | `handleFallback` | 没有其他方法处理的任何事件。 |

</div>

即使一条消息与多个契约匹配，Converse 也仅调用此表中的第一个匹配方法，并且始终忽略机器人本身触发的事件。

`make:bot`生成的处理函数仅实现`HandlesMentions`。在[终端聊天](#chatting-from-the-terminal)和[网络聊天](#web-chat)中，每条消息都是直接消息，Converse 将这些消息路由到`handleMention`，以便生成的处理函数开箱即用。

<a name="bot-events"></a>
### 机器人事件

每个处理方法接收来自`Laravel\Converse\BotEvents`的事件，例如将`Message`事件传递给`handleMention`。每个事件都提供`thread`方法返回事件的[`Thread`](#threads)：

<div class="overflow-auto">

| 事件 | 方法 |
| --- | --- |
| `Message` | `id`, `text`, `user`, `sentAt`, `isMention`, `isDirectMessage`, `isEdited`, `isScheduled`, `attachments`, `batch`, `others`, `addReaction`, `removeReaction` |
| `Command` | `name`, `text`, `user` |
| `Action` | `actionId`, `value`, `messageId`, `user` |
| `Reaction` | `emoji`, `is`, `isAdded`, `messageId`, `user` |
| `MessageUpdated` | `message` |
| `MessageDeleted` | `messageId`, `deletedAt` |

</div>

事件的`user`方法返回`Laravel\Converse\User`实例，具有`id`、`name`、`username`、`isBot`、`isAnonymous`方法。当平台不提供时，`name`和`username`返回`null`，对于客人和预定轮次，`isAnonymous`返回`true`。

对于`Command`事件，`name`返回不带前导斜杠的命令名称：

```php
use App\Jobs\DeployApplication;
use Laravel\Converse\BotEvents\Command;

/**
 * Handle a slash command.
 */
public function handleCommand(Command $command): void
{
    match ($command->name()) {
        'deploy' => DeployApplication::dispatch($command->thread()),
        default => $command->thread()->send("Unknown command [/{$command->name()}]."),
    };
}
```

由于每个平台对表情符号的命名不同，因此使用`is`将反应与`Emoji`枚举的情况进行比较：

```php
use Laravel\Converse\BotEvents\Reaction;
use Laravel\Converse\Enums\Emoji;

/**
 * Handle an emoji reaction.
 */
public function handleReaction(Reaction $reaction): void
{
    if ($reaction->is(Emoji::ThumbsUp) && $reaction->isAdded()) {
        // ...
    }
}
```

<a name="linking-platform-accounts"></a>
### 关联平台账户

每个平台都会分配自己的用户ID，例如Slack上的`U0123456789`，所以同一个人在每个平台上都有不同的ID。 Converse 可以将每个平台帐户链接到您的应用程序的用户之一。首先，发布并运行存储链接的迁移：

```shell
php artisan vendor:publish --tag=converse-account-migrations

php artisan migrate
```

迁移将应用程序用户存储在`morphs`列中。如果您的用户有UUID或ULID密钥，请在迁移前在已发布的迁移中将其更改为`uuidMorphs`或`ulidMorphs`。

一旦链接了平台帐户，[机器人事件](#bot-events)的`account`方法将返回拥有该帐户的应用程序用户，如果尚未链接该帐户，则返回`null`：

```php
public function handleMessage(Message $message): void
{
    $user = $message->account();

    // ...
}
```

由于代理机器人关闭可以接受网络聊天的[`$participant`](#agent-bots)和传入的`$message`，因此一个机器人定义可以跨每个连接解析应用程序用户：

```php
use App\Ai\Agents\SupportAgent;
use App\Models\User;
use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', fn (?User $participant, Message $message) => new SupportAgent(
    $participant ?? $message->account(),
))->connection('web', 'slack', 'telegram');
```

<a name="requiring-linked-accounts"></a>
#### 需要关联帐户

要仅回答已链接其帐户的人，请将`RequireLinkedAccount` [中间件](#middleware)添加到您的机器人：

```php
use Laravel\Converse\Accounts\RequireLinkedAccount;

Converse::agent('support', SupportAgent::class)
    ->connection('slack', 'telegram', 'github')
    ->middleware(RequireLinkedAccount::class);
```

中间件会删除没有链接帐户的人的事件，并向他们发送链接。任何打开链接的人都会成为平台帐户的所有者，因此中间件只会将其发送到只有发送者才能看到的地方：在用户所写的直接消息中、作为 Slack 上的临时消息或通过 Telegram 上的直接消息。当机器人无法首先向 Telegram 用户发送消息时，它会要求他们向其发送直接消息。在用户链接之前，机器人会一直提供相同的链接。来自其他机器人和 Telegram 频道的事件无法链接，因此中间件会在不发送链接的情况下丢弃它们。中间件不适用于网页聊天或终端，其中[连接的守卫和访客设置](#web-chat)决定谁可以聊天，`account`方法返回`null`。

该链接会在您的应用程序中打开一个确认页面，位于`web`和`auth`中间件后面。与[Laravel 强化](/docs/{{version}}/fortify)一样，Converse 不提供此页面，因此您应该告诉 Converse 如何使用`linkAccountView`方法来渲染它，通常在应用程序的`AppServiceProvider`的`boot`方法中。关闭会收到一个描述平台账户的`PendingLink`：

```php
use Laravel\Converse\Accounts\PendingLink;
use Laravel\Converse\Facades\Converse;

Converse::linkAccountView(fn (PendingLink $link) => view('accounts.link', [
    'platform' => $link->platform(),
    'handle' => $link->user()->username() ?? $link->user()->id(),
    'action' => $link->url(),
]));
```

页面应要求登录用户确认，并向链接的`url`提交`POST`请求。有人可能会向用户发送自己的链接并要求他们打开它，确认后会让该人的聊天帐户充当用户。因此，页面应该命名平台和帐户的句柄，并告诉用户仅在向机器人询问链接时才继续。显示名称可能是模拟的，因此显示句柄而不是名称：

```blade
<form method="POST" action="{{ $action }}">
    @csrf

    <p>Connect the {{ $platform }} account <strong>{{ $handle }}</strong> to your account?</p>

    <p>Only continue if you asked the bot for this link yourself.</p>

    <button type="submit">Connect</button>
</form>
```

用户确认后，Converse 链接该帐户，调度`Laravel\Converse\Events\AccountLinked`事件，并将浏览器重定向到`/`，将连接名称闪烁为会话`converse.linked`。然后，机器人告诉用户帐户已连接，并回复用户在链接之前发送的消息，因此他们不需要再次发送。您可以在`config/converse.php`配置文件的`accounts`部分更改重定向路径、保护这些路由的中间件以及链接保持有效的秒数。

在 GitHub 上，每条评论都是公开的，因此机器人会发布一个链接，让用户通过 GitHub 登录。登录证明了谁拥有 GitHub 帐户，因此打开链接的陌生人只能链接自己的帐户。为了支持这一点，请将 GitHub 应用程序的客户端 ID 和客户端密钥添加到您的`.env`文件中，并添加`https://example.com/converse/accounts/github/callback`作为应用程序的回调 URL。 `converse:setup`命令在创建应用程序时为您执行这两项操作。对于已经存在的应用程序，生成客户端密钥并在 GitHub 上的应用程序设置中添加回调 URL，如果您已经发布了`config/converse.php`配置文件，则将`client_id`和`client_secret`选项添加到其`github`连接中：

```ini
GITHUB_CLIENT_ID=Iv1.0123456789abcdef
GITHUB_CLIENT_SECRET=your-client-secret
```

GitHub 登录名可能会发生变化，新用户稍后可能会使用其他人放弃的登录名。因此，Converse 通过数字 ID 链接每个 GitHub 帐户，该 ID 是从每个评论的 Webhook 中读取的，因此新所有者登录后永远不会出现链接。

<a name="linking-accounts-from-your-application"></a>
#### 从您的应用程序链接帐户

用户还可以从您的应用程序开始链接，例如从设置页面。 `linkCode`方法为给定的用户和连接创建一个短暂的代码：

```php
use Laravel\Converse\Facades\Converse;

$code = Converse::linkCode($request->user(), 'telegram');

$code->code(); // link-...
$code->url();  // https://t.me/your_bot?start=link-...
```

当用户通过直接消息将代码发送到您的机器人时，Converse 会将其平台帐户链接到您的用户并回复该帐户已连接。首先发送代码的任何人都会获得链接，因此您应该仅向登录用户显示该代码。每个代码都会工作一次，而机器人可以读取的频道或组中发布的代码会立即停止工作。代码永远不会移动已链接到其他用户的平台帐户，因此用户必须首先取消链接。在 Telegram 上，`url`方法返回一个链接，打开与您的机器人的聊天并向用户发送代码。在 GitHub 上，它返回用户使用 GitHub 登录的 URL。在 Slack 上，`url`返回`null`，因此您应该显示代码并要求用户通过直接消息将其发送给您的机器人。

如需自行关联、查找或取消关联账户，请使用`linkAccount`、`linkedAccount`、`unlinkAccount`方法。每个链接都存储为`Laravel\Converse\Models\LinkedAccount`模型，因此您可以向`User`模型添加关系以列出或删除用户的链接：

```php
use Illuminate\Database\Eloquent\Relations\MorphMany;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Models\LinkedAccount;

Converse::linkAccount('slack', 'U0123456789', $user);

Converse::linkedAccount('slack', 'U0123456789'); // App\Models\User

Converse::unlinkAccount('slack', 'U0123456789');

/**
 * Get the user's linked chat accounts.
 */
public function linkedAccounts(): MorphMany
{
    return $this->morphMany(LinkedAccount::class, 'account');
}
```

<a name="subscriptions"></a>
### 订阅

当您的处理函数应该接收该线程中的每条后续消息而无需再次提及时，请在该线程上调用`subscribe`。 Converse 将订阅线程中的后续消息路由至`handleSubscribedMessage`：

```php
use Laravel\Converse\BotEvents\Message;

/**
 * Handle a message that mentions the bot.
 */
public function handleMention(Message $message): void
{
    $message->thread()->subscribe();
}
```

调用`unsubscribe`停止监听该线程，或调用`isSubscribed`检查机器人当前是否订阅。

<a name="batched-messages"></a>
### 批量消息

当处理函数机器人处于中途或[去抖](#debouncing-messages)时到达的消息会等到下一个回合，Converse 会将最新消息传递给您的处理函数。调用`batch`从最旧到最新依次遍历每条消息：

```php
foreach ($message->batch() as $turnMessage) {
    // ...
}
```

调用`others`即可获取除最新消息外的相同消息。

<a name="combining-agents-and-handlers"></a>
### 结合代理和处理函数

有时，您希望人工智能代理处理开放式对话，而您自己的PHP代码处理特定事件，例如斜杠命令或按钮单击。将处理函数类传递给`routes/bot.php`中代理机器人上的`handler`：

```php
use App\Ai\Agents\SupportAgent;
use App\Bots\SupportBot;
use Laravel\Converse\Facades\Converse;

Converse::agent('support', SupportAgent::class)
    ->handler(SupportBot::class)
    ->connection('slack');
```

您的处理函数接收其实现的契约涵盖的每种事件类型。代理继续接收所有剩余提及、直接消息、订阅线程和机器人启动线程中的消息、按钮点击以及[预定的](#scheduled-turns)或[提示](#prompting-agents)轮。如果您的处理函数实现`HandlesFallback`，则`handleFallback`仅接收处理函数和代理均未声明的事件。

请记住，`HandlesMessages`捕获其他处理函数契约未声明的每条消息，包括提及和直接消息。如果您的处理函数实施`HandlesMessages`，代理将仅应答按钮单击以及计划或提示的轮次。

<a name="threads"></a>
## 线程数

`Laravel\Converse\Thread`代表平台上的一个对话线程，例如 Slack 线程或 GitHub 问题。在AI工具内部，通过[线程上下文](#using-the-current-thread-in-tools)访问活动线程。

要在轮次之外发帖，例如从队列任务中发帖，请在任何机器人上获取带有`thread`的线程。传递连接名称、通道 ID 或名称以及可选的线程 ID。如果没有线程 ID，Converse 会直接发布到频道，而 GitHub 不支持：

```php
use Laravel\Converse\Facades\Converse;

$channel = Converse::bot('support')->thread('slack', '#support');

$thread = Converse::bot('support')->thread('slack', '#support', '1712345678.000100');

$issue = Converse::bot('support')->thread('github', 'laravel/converse', '42');
```

`Converse::bot`返回任何已注册的机器人，无论是代理机器人还是处理函数机器人。与[预定转弯](#scheduled-turns)上的`in`一样，`thread`将频道名称（例如`#support`）解析为其平台ID。

要稍后回复线程，例如当长时间运行的任务完成时，存储线程的`connection`、`channel()->id()`和`id`值并将它们传回`thread`：

```php
$order->update([
    'chat_connection' => $thread->connection(),
    'chat_channel' => $thread->channel()->id(),
    'chat_thread' => $thread->id(),
]);

Converse::bot('support')
    ->thread($order->chat_connection, $order->chat_channel, $order->chat_thread)
    ->send('Your order has shipped.');
```

<a name="sending-messages"></a>
### 发送消息

使用字符串、`Markdown`实例或[卡](#cards)调用`send`。它返回一个`SentMessage`实例：

```php
use Laravel\Converse\Markdown;

$thread->send('Deployment complete.');

$thread->send(Markdown::make('**Deployed**. See the [release notes](https://example.com).'));
```

要提及用户，请在`Markdown`消息中插入`$thread->mention($user)`：

```php
$thread->send(Markdown::make('Reviewed by '.$thread->mention($message->user())));
```

调用`sendEphemeral`发送一条只有触发事件的用户可见的消息。在没有临时消息的平台上，Converse 会向用户发送直接消息，并在直接消息内发送定期回复。在转弯之外，将接收者作为第二个参数传递：

```php
$message->thread()->sendEphemeral('Only you can see this message.');

$thread->sendEphemeral('Only you can see this message.', $userId);
```

由于 GitHub 既不支持临时消息也不支持直接消息，因此`sendEphemeral`在 GitHub 上抛出`UnsupportedCapabilityException`。

<a name="editing-deleting-and-reacting"></a>
### 编辑、删除和反应

您可以对`send`返回的`SentMessage`进行编辑、删除和反应：

```php
use Laravel\Converse\Enums\Emoji;

$sent = $thread->send('Working on it...');

$sent->edit('All done!');
$sent->addReaction(Emoji::ThumbsUp);
$sent->removeReaction(Emoji::ThumbsUp);
$sent->delete();
```

您还可以直接对处理函数中传入的`Message`做出反应，例如确认您的机器人收到了它：

```php
$message->addReaction(Emoji::Eyes);
```

当您只有一条消息的ID时，例如来自`Action`或`Reaction`事件的`$action->messageId()`，请在该线程中调用`edit`，`delete`，`addReaction`或`removeReaction`：

```php
$thread->edit($messageId, 'All done!');

$thread->addReaction($messageId, Emoji::ThumbsUp);
```

除了`Emoji`枚举情况外，反应方法还接受表情符号字符或短代码，例如`'👀'`或`'eyes'`。每个平台都会限制机器人可以使用的反应。 `ThumbsUp`、`ThumbsDown`、`Heart`、`Party`和`Eyes`跨 Slack、Telegram 和 GitHub 工作。

> [!NOTE]
> Telegram 允许您的机器人对每条消息做出一个反应，因此添加新反应会取代之前的反应。

<a name="typing-indicators"></a>
### 打字指示器

调用`updateStatus`显示平台的打字指示器，调用`clearStatus`隐藏它。 Slack和`converse:chat`也会显示你传递的状态文本，省略时默认为“正在思考...”。 Slack 仅在线程内显示状态文本，Telegram 会忽略该文本，并且在没有键入指示符（例如 GitHub）的平台上，这两种方法都不执行任何操作：

```php
$thread->updateStatus('Searching the docs...');

$thread->clearStatus();
```

<a name="thread-metadata"></a>
### 线程元数据

每个线程都可以将键值元数据保存在数据库中，以便您的机器人可以跨轮保持状态：

```php
$thread->putMeta('step', 'awaiting-order-number');

$step = $thread->meta('step', 'start');

$thread->forgetMeta('step');
```

当键可能尚不存在时，将默认值作为第二个参数传递给`meta`。

<a name="message-history"></a>
### 留言记录

调用`messages`可从线程中检索最多 500 条消息，最新的在前。将您读过的最旧的消息 ID 作为`cursor`传递到更后面的页面。在没有历史记录 API 的平台上（例如 Telegram），Converse 会返回该线程数据库中存储的消息：

```php
foreach ($thread->messages(limit: 20) as $message) {
    // ...
}

$older = $thread->messages(limit: 20, cursor: $message->id());
```

调用`users`列出线程中的人类参与者，不包括机器人，调用`attachments`列出 Converse 为该线程存储的每个附件。调用`getUser`查询用户详细信息，在不支持用户查找的平台上返回`null`：

```php
$user = $thread->getUser($userId);
```

<a name="channels-and-direct-messages"></a>
### 渠道和私信

要在父频道中发帖而不是在线程内回复，请调用`forChannel`，它会返回针对频道本身的`Thread`。由于每个 GitHub 评论都存在于一个问题或拉取请求上，因此通道线程在 GitHub 上不可用：

```php
$thread->forChannel()->send('Deployment v2.0 is live.');
```

调用`channel`，用`id`、`name`、`memberCount`、`isDirectMessage`方法得到`Channel`实例。平台不提供的字段为`null`。

要向用户发送私信，请在机器人上调用`directMessage`：

```php
use Laravel\Converse\Facades\Converse;

Converse::bot('support')
    ->directMessage('slack', $userId)
    ->send('Your export is ready.');
```

在 Telegram 上，您的机器人只能向已开始与其聊天的用户发送直接消息。

<a name="capabilities"></a>
### 能力

每个平台都支持不同的功能集。如果您在不支持的平台上编辑、删除、反应、发送附件、发送临时消息或打开直接消息，Converse 会抛出`UnsupportedCapabilityException`。使用`supports`和`Capability`枚举提前检查支持：

```php
use Laravel\Converse\Enums\Capability;

if ($thread->supports(Capability::EditMessage)) {
    $sent->edit('Updated.');
}
```

下表列出了各平台对常用`Capability`枚举值的支持情况：

<div class="overflow-auto">

| 能力 | Slack | 电报 | GitHub |
| --- | --- | --- | --- |
| `EditMessage` | 是的 | 是的 | 是的 |
| `DeleteMessage` | 是的 | 是的 | 是的 |
| `AddReaction` | 是的 | 是的 | 是的 |
| `RemoveReaction` | 是的 | 是的 | 是的 |
| `UpdateStatus` | 是的 | 是的 | 否 |
| `SendAttachment` | 是的 | 是的 | 否 |
| `DownloadAttachment` | 是的 | 是的 | 否 |
| `SendEphemeralMessage` | 是的 | 否 | 否 |
| `OpenDirectMessage` | 是的 | 是的 | 否 |
| `ListMessages` | 是的 | 否 | 是的 |
| `GetUser` | 是的 | 否 | 是的 |
| `GetChannel` | 是的 | 是的 | 是的 |

</div>

<a name="cards"></a>
## 卡片

卡片是每个驱动程序本地呈现的结构化消息。 Slack 接收 Block Kit 块，Telegram 接收带有内联键盘的格式化文本，GitHub 接收 GitHub Flavored Markdown。在`web`连接上，卡片仅呈现其后备文本，没有按钮或菜单：

```php
use Laravel\Converse\Cards\Actions;
use Laravel\Converse\Cards\Button;
use Laravel\Converse\Cards\Card;
use Laravel\Converse\Cards\Field;
use Laravel\Converse\Cards\Fields;
use Laravel\Converse\Cards\Text;

$thread->send(
    Card::make('Refund request')
        ->withChildren(
            Text::make('**Order #1042** on the _Pro_ plan'),
            Fields::make(Field::make('Amount', '$49.00')),
            Actions::make(
                Button::make('approve-refund')
                    ->withLabel('Approve')
                    ->withValue('1042')
                    ->primary(),
                Button::make('deny-refund')
                    ->withLabel('Deny')
                    ->withValue('1042')
                    ->danger(),
            ),
        )
        ->withFallback('Refund request for order #1042'),
);
```

Slack 在通知中显示后备文本，而其他平台在卡片没有可见内容时使用它。如果您省略回退文本，Converse 会回退到卡片的标题。 `Laravel\Converse\Cards`命名空间提供以下元素：

<div class="overflow-auto">

| 元素 | 描述 |
| --- | --- |
| `Text` | 一段 Markdown 文本。 |
| `Image` | 带有可选替代文本的图像。 |
| `Fields`和`Field` | 成对的标签和值。 |
| `Table` | 标题、行和可选标题。 |
| `Section` | 一组元素。 |
| `Divider` | 一个分隔符。 |
| `Link` | 一个链接。 |
| `Actions` | 一排控件。 |
| `Button` | 向您的机器人发送操作的按钮。 |
| `LinkButton` | 打开 URL 的按钮。 |
| `Select`和`RadioSelect` | 选项菜单。 |

</div>

卡片及其元素是不可变的。 `withLabel`和`primary`等方法返回一个新实例，因此将它们链接起来或将返回的实例分配给变量。

当卡片超出平台限制时，例如`Actions`行中超过 25 个控件或`Select`行中超过 100 个选项，Converse 会抛出`InvalidCardException`。

<a name="handling-button-clicks"></a>
### 处理按钮点击

当用户点击`Button`时，Converse 会将`Action`事件传递给处理函数的`handleAction`方法，前提是您的处理函数实现`HandlesActions`。调用`actionId`读取按钮的ID，调用`value`读取按钮的值。通常，您将在处理单击后编辑卡片，以便无法再次单击按钮：

```php
use App\Models\Order;
use Laravel\Converse\BotEvents\Action;

/**
 * Handle a button click or menu selection.
 */
public function handleAction(Action $action): void
{
    if ($action->actionId() !== 'approve-refund') {
        return;
    }

    Order::findOrFail($action->value())->refund();

    if ($action->messageId() !== null) {
        $action->thread()->edit($action->messageId(), "Refund for order #{$action->value()} approved.");
    }
}
```

要将点击转发到另一个应用程序而不是在机器人中处理它们，请使用公共 HTTPS URL 调用`withCallbackUrl`。 Converse 会发布队列任务中的每次点击，而链接`once`仅传递第一次点击：

```php
use Laravel\Converse\Cards\Button;

Button::make('approve-refund')
    ->withLabel('Approve')
    ->withCallbackUrl('https://example.com/webhooks/refunds')
    ->once();
```

每个回调请求都会发送一个 JSON 正文，其中包含`type`、`actionId`、`value`、`user`、`threadId`、`messageId`、`deliveryId`。 `deliveryId`值也出现在`Converse-Delivery`标题中，在重试中保持相同，因此您可以消除重复的交付。

Converse 会将回调按钮缓存 30 天。第一次点击`once`按钮后，或者按钮过期后，点击会像正常的`Action`事件一样回落到您的机器人，因此`handleAction`应该忽略它不期望的操作 ID。

Converse 使用`CONVERSE_CALLBACKS_SIGNING_SECRET`对每个回调请求进行签名，必须将其设置为专用的随机秘密。发送没有此秘密的回调按钮会抛出`InvalidActionCallbackException`。如果接收应用程序也使用 Converse，请将`converse.signed`中间件附加到端点。当签名无效、时间戳相差超过五分钟或重放随机数时，`converse.signed`响应`403`。在`routes/api.php`中定义路由，或者免除CSRF保护，因为Converse不会发送CSRF令牌：

```php
use Illuminate\Support\Facades\Route;

Route::post('/webhooks/refunds', function () {
    // ...
})->middleware('converse.signed');
```

传递秒数作为中间件参数来收紧或扩展时间戳窗口：

```php
->middleware('converse.signed:60');
```

如果接收应用程序不使用 Converse，请将共享密钥存储在配置值（例如`services.converse.signing_secret`）中，并自行验证`Converse-Signature`。标头包含`v1=`，后跟`Converse-Timestamp`、`Converse-Nonce`的 HMAC SHA-256 哈希值，以及由句点连接的原始请求正文。拒绝`Converse-Timestamp`太旧的请求：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

Route::post('/webhooks/refunds', function (Request $request) {
    $payload = $request->header('Converse-Timestamp').'.'.$request->header('Converse-Nonce').'.'.$request->getContent();

    $signature = 'v1='.hash_hmac('sha256', $payload, config('services.converse.signing_secret'));

    abort_unless(hash_equals($signature, (string) $request->header('Converse-Signature')), 403);
    abort_unless(abs(time() - (int) $request->header('Converse-Timestamp')) <= 300, 403);

    // ...
});
```

<a name="menus"></a>
### 菜单

当用户选择选项时，`Select`和`RadioSelect`元素也会发送`Action`事件。 `actionId`返回菜单的ID，`value`返回所选选项的值：

```php
use Laravel\Converse\Cards\Actions;
use Laravel\Converse\Cards\Select;

Actions::make(
    Select::make('priority')
        ->withPlaceholder('Choose a priority')
        ->option('High', 'high')
        ->option('Low', 'low'),
);
```

Slack 将`Select`渲染为下拉菜单，将`RadioSelect`渲染为单选按钮。 Telegram 将每个选项呈现为按钮，而 GitHub 将选项呈现为文本。

<a name="link-buttons"></a>
### 链接按钮

当按钮应直接在用户浏览器中打开 URL 而不是向您的机器人发送`Action`事件时，请使用`LinkButton`：

```php
use Laravel\Converse\Cards\LinkButton;

LinkButton::make('View the order', 'https://example.com/orders/1042');
```

<a name="raw-platform-payloads"></a>
### 原始平台有效负载

当您需要超出`Card`提供的特定于平台的格式时，请将驱动程序名称和原始负载传递给`withRaw`。其他平台仍然渲染标准卡：

```php
use Laravel\Converse\Cards\Card;
use Laravel\Converse\Cards\Text;

Card::make('Release notes')
    ->withChildren(Text::make('Version 2.0 has shipped.'))
    ->withRaw('slack', ['blocks' => [
        ['type' => 'section', 'text' => ['type' => 'mrkdwn', 'text' => '*Version 2.0* has shipped.']],
    ]]);
```

对于 GitHub，将评论的 Markdown 放入原始负载的`body`键中：

```php
->withRaw('github', ['body' => "> [!TIP]\n> **Version 2.0** has shipped."]);
```

<a name="attachments"></a>
## 附件

在将消息传递给机器人之前，Converse 会下载每个附件并将其存储在您配置的附件磁盘上。用`$message->attachments()`读取存储的文件：

```php
foreach ($message->attachments() as $attachment) {
    $name = $attachment->name();
    $mimeType = $attachment->mimeType();
    $contents = $attachment->contents();

    $attachment->store('exports/'.$name);
}
```

默认情况下，Converse 每条消息最多接受 5 个文件，每个文件最大 10 MB，仅限于图像、PDF、纯文本和 CSV 文件。 Converse 根据每个文件的内容而不是文件名来验证其 MIME 类型。在`config/converse.php`中的`attachments`下调整这些限制，其中`mime_types`接受通配符，例如`image/*`。同样的限制也适用于[`web`连接](#web-chat)上的上传，它会拒绝超过这些限制的消息并做出`422`响应。

未通过这些检查的文件不会被存储。使用`unavailableAttachments`检查跳过的文件，并使用`unavailable`阅读每个文件被拒绝的原因：

```php
foreach ($message->unavailableAttachments() as $attachment) {
    $message->thread()->send(
        "I skipped {$attachment->name()}: {$attachment->unavailable()}."
    );
}
```

GitHub 不会向机器人发送附件，因此`attachments`始终在 GitHub 上返回空集合。

> [!WARNING]
> 由于用户上传这些文件，Converse 拒绝将它们存储在公共磁盘上。当您的队列工作程序在与 Web 服务器不同的服务器上运行时，请使用[对象存储](#database-and-cache)（例如 S3），以便两个进程都可以访问文件。

要从您的机器人发送文件，请将`Attachment`实例和可选标题传递给`sendAttachment`：

```php
use Laravel\Converse\Attachment;

$thread->sendAttachment(Attachment::fromStorage('reports/summary.pdf'), "This month's summary.");

$thread->sendAttachment(Attachment::fromPath(storage_path('app/exports/orders.csv')));

$thread->sendAttachment(Attachment::fromContents($csv, 'export.csv', 'text/csv'));
```

<a name="web-chat"></a>
## 网络聊天

Converse 还可以直接在应用程序的网页内支持聊天。网络聊天将在`web`连接上注册的机器人与`@laravel/converse-react`或`@laravel/converse-vue`中的`Chat`组件配对。

在`converse:install`期间对网络聊天提示回答“是”，将为您搭建一切：它在`web`连接上注册`assistant`，发布网络聊天迁移，发布聊天页面及其组件，添加`/chat`路由，并提供安装和构建前端包。

安装程序将聊天页面发布到`resources/js/pages`，将其组件发布到`resources/js/components/converse`，您可以在其中自由定制它们。重新运行`converse:install`永远不会覆盖已发布的文件，除非您通过`--force`。

<a name="rendering-the-chat"></a>
### 渲染聊天

要手动连接网络聊天，首先要发布并运行网络聊天迁移，这将创建存储每个网络回合及其事件的表：

```shell
php artisan vendor:publish --tag=converse-web-migrations

php artisan migrate
```

接下来，在`routes/bot.php`中的`web`连接上注册您的机器人：

```php
use App\Ai\Agents\Assistant;
use Laravel\Converse\Facades\Converse;

Converse::agent('assistant', Assistant::class)
    ->connection('web');
```

`web`连接上的任何代理都必须使用 AI SDK 的`RemembersConversations`trait，因为 Converse 会从代理存储的对话中读取浏览器的消息记录。

处理函数机器人也在`web`连接上工作。每条网络消息都作为直接消息到达，并且既不实现`HandlesDirectMessages`也不实现`HandlesMessages`的处理函数在`handleMention`中接收它们。

`web`连接注册用于发送消息、流式传输事件、下载附件和取消轮次的路由。这些路由适用于`config/converse.php`中`middleware`下列出的每个中间件，默认为`['web']`。你的[机器人中间件](#middleware)也可以在网络转弯上运行。

接下来，用`Converse::chat`将聊天属性传递到你的Inertia页面。这些 props 包括经过身份验证的用户与机器人的最新线程以及机器人端点的 URL。使用`auth`中间件保护页面路由，以便登录用户拥有聊天权限。除非您[允许客人](#allowing-guests)，否则在没有经过身份验证的用户的情况下调用`Converse::chat`会抛出`AuthenticationException`，并且机器人的路由会响应`401`：

```php
use Illuminate\Support\Facades\Route;
use Inertia\Inertia;
use Laravel\Converse\Facades\Converse;

Route::get('/chat', function () {
    return Inertia::render('Chat', [
        'chat' => Converse::chat('assistant'),
    ]);
})->middleware('auth')->name('chat');
```

为您的框架安装前端包：

```shell tab=React
npm install @laravel/converse-react
```

```shell tab=Vue
npm install @laravel/converse-vue
```

最后，使用页面中的`chat`属性渲染`Chat`组件。它的渲染属性或槽暴露线程的`messages`、用户草稿的`composer`和`isAwaitingContent`。调用`composer.submit`发送并清除草稿，调用`composer.clear`清空草稿而不发送。当回复已经开始但还没有内容时，`isAwaitingContent`返回`true`，因此您可以显示“正在思考...”指示符：

```tsx tab=React
import { Chat } from "@laravel/converse-react";
import type { ChatPayload } from "@laravel/converse-react";

export default function ChatPage({ chat }: { chat: ChatPayload }) {
    return (
        <Chat chat={chat}>
            {({ messages, composer, isAwaitingContent }) => (
                <>
                    {messages.map((message) => (
                        <div key={message.key}>
                            <strong>{message.role}</strong>
                            <p>{isAwaitingContent(message) ? "Thinking..." : message.content}</p>
                        </div>
                    ))}

                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            composer.submit();
                        }}
                    >
                        <input
                            value={composer.draft}
                            onChange={(event) => composer.setDraft(event.target.value)}
                        />

                        <button type="submit">Send</button>
                    </form>
                </>
            )}
        </Chat>
    );
}
```

```vue tab=Vue
<script setup lang="ts">
import { Chat } from "@laravel/converse-vue";
import type { ChatPayload } from "@laravel/converse-vue";

defineProps<{ chat: ChatPayload }>();
</script>

<template>
    <Chat :chat v-slot="{ messages, composer, isAwaitingContent }">
        <div v-for="message in messages" :key="message.key">
            <strong>{{ message.role }}</strong>
            <p>{{ isAwaitingContent(message) ? "Thinking..." : message.content }}</p>
        </div>

        <form @submit.prevent="composer.submit()">
            <input v-model="composer.draft" />

            <button type="submit">Send</button>
        </form>
    </Chat>
</template>
```

每条消息的`content`属性保存其全文。当回合包含工具调用或推理时，渲染`message.parts`以按到达顺序显示每个棋子。与`isAwaitingContent`不同，`isAwaitingNextPart`也会在工具调用完成后返回`true`，同时模型准备下一部分，因此您可以在零件下方保持“正在思考...”指示器可见，直到回复恢复。

由人工智能提供商本身运行的工具，例如`WebSearch`或`WebFetch`，每次调用都显示为单个`provider-tool`部分。 `toolName`保存工具名称，`state`从`running`过渡到`complete`或`error`，`data`携带提供商的最新详细信息，例如搜索查询。

每条消息的`citations`数组列出每个引用的来源一次。每个条目提供`title`、`url`和`host`，例如`laravel.com`，因此您可以在回复下方显示引用。

要在回复流入时将每个新提示滚动到文字记录的顶部，请选中[滚动文字记录](#scrolling-the-transcript)。

聊天的`status`值跟踪当前状态：`ready`、`submitted`、`streaming`、`resuming`或`error`。例如，当`status`为`submitted`或`streaming`时显示状态消息：

```tsx tab=React
<Chat chat={chat}>
    {({ messages, composer, status }) => (
        <>
            {/* ... */}

            {(status === "submitted" || status === "streaming") && <p>Answering...</p>}
        </>
    )}
</Chat>
```

```vue tab=Vue
<Chat :chat v-slot="{ messages, composer, status }">
    <!-- ... -->

    <p v-if="status === 'submitted' || status === 'streaming'">Answering...</p>
</Chat>
```

因为中途发送的消息是[自动排队](#sending-messages-from-the-browser)，所以机器人回复时不需要禁用输入。

一旦回合结束，消息的`id`将更新为持久数据库ID，而`key`保持不变。始终按`message.key`键渲染消息，这样 React 或 Vue 就不会在回合结束时重新安装它们。

Converse 将 Markdown 传输到浏览器而不是 HTML。当回复正在流式传输时，其 Markdown 可能暂时不完整，例如未关闭的链接。将`message.content`传递给`renderStreamingMarkdown`，这会转义不安全的输入，并为React中的`dangerouslySetInnerHTML`或Vue中的`v-html`返回HTML安全的：

```tsx tab=React
import { renderStreamingMarkdown } from "@laravel/converse-react";

{messages.map((message) => (
    <div
        key={message.key}
        dangerouslySetInnerHTML={{ __html: renderStreamingMarkdown(message.content) }}
    />
))}
```

```vue tab=Vue
<script setup lang="ts">
import { renderStreamingMarkdown } from "@laravel/converse-vue";
</script>

<template>
    <div
        v-for="message in messages"
        :key="message.key"
        v-html="renderStreamingMarkdown(message.content)"
    />
</template>
```

<a name="scrolling-the-transcript"></a>
#### 滚动文字记录

与大多数人工智能聊天界面一样，`Chat`可以将每个新用户提示滚动到记录的顶部并将其锚定在那里，而回复则在其下方流动。用户从第一行开始阅读答案，而不是追逐屏幕底部。

要启用此行为，请将`composer.container`作为`ref`附加到可滚动记录元素上，将`promptAttribute`添加到每个用户消息元素，并在记录末尾放置一个带有`composer.spacerStyle`的空元素。间隔符在底部创建了足够的空间，以便最新的提示滚动到顶部。

由于脚本容器滚动而不是页面，因此全页聊天将可滚动容器放置在表单上方的填充视口的弹性列中。 `converse:install`搭建的聊天已经使用了这个布局：

```tsx tab=React
import { promptAttribute } from "@laravel/converse-react";

<div className="flex h-dvh flex-col">
    <div ref={composer.container} className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto">
        {messages.map((message) => (
            <div key={message.key} {...(message.role === "user" ? { [promptAttribute]: "" } : {})}>
                {message.content}
            </div>
        ))}

        <div style={composer.spacerStyle} />
    </div>

    <form>{/* ... */}</form>
</div>
```

```vue tab=Vue
<script setup lang="ts">
import { promptAttribute } from "@laravel/converse-vue";
</script>

<template>
    <div class="flex h-dvh flex-col">
        <div :ref="composer.container" class="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto">
            <div
                v-for="message in messages"
                :key="message.key"
                v-bind="message.role === 'user' ? { [promptAttribute]: '' } : {}"
            >
                {{ message.content }}
            </div>

            <div :style="composer.spacerStyle" />
        </div>

        <form><!-- ... --></form>
    </div>
</template>
```

在呈现标题的布局（例如入门工具包的应用程序布局）内，调整列的大小以填充标题下方的空间而不是整个视口。

默认情况下，`Chat`将每个新提示锚定在可滚动容器顶部下方 24 像素处。使用可滚动元素上的`scroll-padding-top`更改该偏移量。因为`Chat`会读取每个新提示的属性，所以偏移量可以响应断点：

```tsx tab=React
<div ref={composer.container} className="overflow-y-auto scroll-pt-6 md:scroll-pt-12">
```

```vue tab=Vue
<div :ref="composer.container" class="overflow-y-auto scroll-pt-6 md:scroll-pt-12">
```

您还可以将像素编号传递给`Chat`上的`anchorOffset`属性，这会覆盖 CSS 属性：

```tsx tab=React
<Chat chat={chat} anchorOffset={48}>
```

```vue tab=Vue
<Chat :chat :anchor-offset="48">
```

无论您使用`scroll-padding-top`还是`anchorOffset`，消息之间至少留出足够的间隙，以便看不到上一条消息。上面的`gap-6`实用程序与默认的 24 像素偏移匹配。

要完全禁用提示锚定，例如在紧凑的侧边栏聊天中，请将`false`传递给`Chat`上的`anchorPrompts`属性。

<a name="running-web-turns"></a>
### 运行网络转弯

`web`连接在`config/converse.php`中配置：

```php
'web' => [
    'driver' => 'web',
    'middleware' => ['web'],
    'guard' => env('CONVERSE_WEB_GUARD'),
    'guests' => env('CONVERSE_WEB_GUESTS', false),
    'transport' => env('CONVERSE_WEB_TRANSPORT', 'stream'),
],
```

默认情况下，Converse 将每个网络轮次分派到您的队列，因此[队列工作进程](/docs/{{version}}/queues#running-the-queue-worker)必须正在运行。每回合最多可运行`CONVERSE_TURN_TIMEOUT`秒，除非您用`run_timeout`覆盖每次连接。

> [!WARNING]
> 您的队列连接的[`retry_after`](/docs/{{version}}/queues#job-expiration)值必须大于此超时。否则，当用户发送消息时，Converse 会引发异常。

当您的应用程序使用`sync`队列驱动程序时，Converse 在发送 HTTP 响应后运行轮次，因此不需要队列工作程序。这在`php artisan serve`下不起作用，因为内置的PHP服务器无法提前完成响应。本地则用[Laravel 畜群](https://herd.laravel.com)代替。对于响应后运行的轮次，不强制执行轮次超时。

<a name="streaming-and-polling"></a>
#### 流媒体和轮询

默认情况下，浏览器通过服务器发送的事件流读取每个回合的事件，在回合运行时保持PHP工作线程打开。为了避免在长时间轮流中占用PHP工作进程，请切换到用`CONVERSE_WEB_TRANSPORT`进行轮询：

```ini
CONVERSE_WEB_TRANSPORT=poll
```

通过轮询，浏览器每 2 秒检查一次新事件，如果在连接上配置，则每`poll_interval`秒检查一次新事件，因此答案以短块形式到达，而不是逐个令牌到达。您还可以在`routes/bot.php`和`poll`或`stream`中为单个机器人设置传输，以秒为单位传递可选间隔：

```php
use App\Ai\Agents\Assistant;
use Laravel\Converse\Facades\Converse;

Converse::agent('assistant', Assistant::class)
    ->connection('web')
    ->poll(5);
```

Converse 限制每个用户每分钟关注线程流 10 次，因此访问者无法通过重复重新打开流来占用工作进程。轮询和追赶请求不受速率限制。要调整此限制，请在`AppServiceProvider`的`boot`方法中定义`converse-stream` [速率限制器](/docs/{{version}}/routing#rate-limiting)：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;

RateLimiter::for('converse-stream', function (Request $request) {
    return $request->boolean('follow', true)
        ? Limit::perMinute(5)->by(($request->user()?->id ?: $request->ip()).'|'.$request->route('thread'))
        : Limit::none();
});
```

您的限制器针对每个流请求运行，因此对于追赶请求返回`Limit::none()`，其中`follow`是`false`。

<a name="limiting-turns"></a>
#### 限制转弯

由于每个回合都可以调用您的 AI 提供商，因此 Converse 将每个用户的所有线程中的每个机器人每分钟限制 10 个回合。由于[客人](#allowing-guests)可以启动一个新会话来重置其每个会话计数器，因此 Converse 还将共享 IP 地址的所有访客限制为每个机器人每分钟 30 次。被拒绝的请求（例如在线程锁定时发送的重复请求或消息）不计入此限制。如需自定义限制，请在`AppServiceProvider`的`boot`方法中定义`converse-send` [速率限制器](/docs/{{version}}/routing#rate-limiting)：

```php
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\RateLimiter;

RateLimiter::for('converse-send', function (Request $request) {
    return Limit::perMinute(30)->by(($request->user()?->id ?: $request->ip()).'|'.$request->route('bot'));
});
```

通过用户和机器人输入限制可以为每个机器人提供单独的配额。如果您的`web`连接使用自定义[`guard`](#identifying-web-users)，请从该守卫中读取用户，例如`$request->user('admin')`。返回`Limit::none()`关闭转弯速率限制。由于 Converse 在回合产生响应之前检查限制，因此`converse-send`不支持`after`限制。

您还可以同时返回多个限制。例如，将阻止爆发的每分钟限制与限制每个用户 AI 支出的每日限制相结合：

```php
RateLimiter::for('converse-send', function (Request $request) {
    $key = ($request->user()?->id ?: $request->ip()).'|'.$request->route('bot');

    return [
        Limit::perMinute(10)->by($key),
        Limit::perDay(200)->by($key),
    ];
});
```

当用户超过限制时，Converse 会响应`429`。聊天将[`errorCode`](#handling-errors)设置为`rate_limited`，并在`error`中填写等待的秒数。 `Chat`自动将该消息与等待期间发送的任何消息一起重新排队，然后在冷却时间结束后发送它们。 `waitingUntil`以纪元毫秒为单位保存结束时间戳，`waitingSeconds`每秒倒计时，以便您可以显示实时倒计时：

```tsx tab=React
{waitingSeconds !== null && <p>Sending again in {waitingSeconds}s.</p>}
```

```vue tab=Vue
<p v-if="waitingSeconds !== null">Sending again in {{ waitingSeconds }}s.</p>
```

Converse 还限制每个用户在所有线程中每个机器人的并发运行次数不得超过 3 个，超出该上限时将响应`429`和`concurrent_turn_limit`错误代码。更改`config/converse.php`中`web`连接上的`concurrent_turns`帽：

```php
'web' => [
    'driver' => 'web',
    // ...
    'concurrent_turns' => 5,
],
```

设置`concurrent_turns`至`0`，允许无限并发回合。不要将Laravel的`throttle`中间件添加到`web`连接的`middleware`数组中，因为它也会限制流、取消和文件下载请求。

<a name="paginating-messages"></a>
### 消息分页

在[Inertia](https://inertiajs.com)应用程序中，`Converse::chat`加载最新的 50 条消息作为Inertia滚动属性。按`perPage`更改页面大小：

```php
'chat' => Converse::chat('assistant')->perPage(20),
```

要在用户向上滚动时加载较旧的消息，请将`infiniteScrollProps`展开到Inertia的`InfiniteScroll`组件上，仅将消息包装在其中：

```tsx tab=React
import { InfiniteScroll } from "@inertiajs/react";

<Chat chat={chat}>
    {({ messages, infiniteScrollProps }) => (
        <InfiniteScroll {...infiniteScrollProps!}>
            {messages.map((message) => (
                <article key={message.key}>{message.content}</article>
            ))}
        </InfiniteScroll>
    )}
</Chat>
```

```vue tab=Vue
<script setup lang="ts">
import { InfiniteScroll } from "@inertiajs/vue3";
</script>

<template>
    <Chat :chat v-slot="{ messages, infiniteScrollProps }">
        <InfiniteScroll v-bind="infiniteScrollProps!">
            <article v-for="message in messages" :key="message.key">
                {{ message.content }}
            </article>
        </InfiniteScroll>
    </Chat>
</template>
```

在Inertia之外，`infiniteScrollProps`是`null`，聊天属性只包含最新页的消息。由于`Converse::chat`返回的`ChatProps`对象实现了`Arrayable`和`Jsonable`，因此您还可以将其传递给Blade视图或从路由中以 JSON 形式返回。

<a name="starting-new-threads"></a>
### 启动新线程

将`new: true`传递给`Converse::chat`以开始新的线程，而不是恢复用户的最新线程。要构建“新对话”按钮，请添加一个 POST 路由，该路由会在会话中闪烁`new_conversation`并重定向回聊天，然后将该会话标志转发到`Converse::chat`：

```php
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
use Inertia\Inertia;
use Laravel\Converse\Facades\Converse;

Route::get('/chat', function (Request $request) {
    return Inertia::render('Chat', [
        'chat' => Converse::chat('assistant', new: $request->session()->has('new_conversation')),
    ]);
})->middleware('auth')->name('chat');

Route::post('/chat/new', function () {
    return to_route('chat')->with('new_conversation', true);
})->middleware('auth')->name('chat.new');
```

由于闪烁的值持续一个请求，因此重定向会打开一个新线程。一旦用户在其中发送消息，重新加载页面就会恢复该新线程。

在Inertia页上，将按钮包裹在Inertia的`Form`组件中，并在提交时重置`chat.messages`。否则，`InfiniteScroll`在同一页面访问中保留其滚动状态，并显示来自上一个线程的旧消息：

```tsx tab=React
import { Form } from "@inertiajs/react";

<Form action="/chat/new" method="post" options={{ reset: ["chat.messages"] }}>
    <button type="submit">New conversation</button>
</Form>
```

```vue tab=Vue
<script setup lang="ts">
import { Form } from "@inertiajs/vue3";
</script>

<template>
    <Form action="/chat/new" method="post" :options="{ reset: ['chat.messages'] }">
        <button type="submit">New conversation</button>
    </Form>
</template>
```

<a name="sending-messages-from-the-browser"></a>
### 从浏览器发送消息

除了使用`composer`之外，您还可以使用聊天的`send`功能以编程方式发送消息。默认情况下，轮次运行时发送的消息会在浏览器中等待，直到轮次结束。 `queued`暴露那些待处理的消息，重新加载页面会丢弃它们，因为它们只存在于浏览器内存中。

使用`Chat`上的`queue`属性控制中回合消息的行为方式：

<div class="content-list" markdown="1">

- `queue`：保持消息直到当前回合结束。这是默认设置。
- `drop`：放弃该消息。
- `interrupt`：停止当前回合，发送新消息。

</div>

例如，每当用户发送新消息时中断正在进行的回复：

```tsx tab=React
<Chat chat={chat} queue="interrupt">
```

```vue tab=Vue
<Chat :chat queue="interrupt">
```

当消息被丢弃时，`send`解析为`false`。尽管您的 AI 提供商仍然对已生成的令牌进行计费，但中断的回合会在下一个流式传输事件中停止。

要让用户手动停止回复，请调用`cancel`。任何已传输的部分答案都会在屏幕上可见。

网络聊天仅在回合运行时从服务器读取更新，因此从另一个浏览器选项卡或设备发送的消息通常会出现在下一次发送或重新加载时。要更快地获取更新，请通过`Chat`上的引用调用`sync`，例如当[广播事件](/docs/{{version}}/broadcasting)到达时：

```tsx tab=React
import { Chat, type ChatPayload, type ChatRef } from "@laravel/converse-react";
import { useRef } from "react";

export default function ChatPage({ chat }: { chat: ChatPayload }) {
    const conversation = useRef<ChatRef>(null);

    function onThreadChanged() {
        conversation.current?.sync();
    }

    return <Chat chat={chat} ref={conversation}>{/* ... */}</Chat>;
}
```

```vue tab=Vue
<script setup lang="ts">
import { Chat, type ChatPayload } from "@laravel/converse-vue";
import { useTemplateRef } from "vue";

defineProps<{ chat: ChatPayload }>();

const conversation = useTemplateRef("conversation");

function onThreadChanged() {
    conversation.value?.sync();
}
</script>

<template>
    <Chat ref="conversation" :chat>
        <!-- ... -->
    </Chat>
</template>
```

当回合开始和结束时，Converse 会调度`WebTurnAccepted`和`WebTurnFinished`。这两个事件都公开`thread`和`owner`，因此您可以在所有者的私有通道上广播轻量级 ping，而无需发送任何有效负载，因为`sync`直接从线程流中获取新事件：

```php
use App\Models\User;
use Illuminate\Support\Facades\Broadcast;
use Illuminate\Support\Facades\Event;
use Laravel\Converse\Events\WebTurnAccepted;
use Laravel\Converse\Events\WebTurnFinished;

Event::listen(function (WebTurnAccepted|WebTurnFinished $event) {
    $owner = $event->owner();

    if ($owner instanceof User) {
        Broadcast::private("App.Models.User.{$owner->id}")->as('ChatUpdated')->send();
    }
});
```

在您的页面上用Laravel回声监听`.ChatUpdated`并调用`onThreadChanged`。由于`$event->owner()`为访客返回`null`，因此此示例仅向登录用户广播。

在`WebTurnAccepted`上，`isFirstTurn()`为全新线程中的第一条消息返回`true`，这在您想要刷新侧边栏对话列表时非常有用。

<a name="sending-files-from-the-browser"></a>
### 从浏览器发送文件

作曲者可以在消息草稿旁边附加文件。当用户选择或粘贴文件时调用`composer.addFiles`，调用`composer.removeFile`分离文件，并调用`composer.files`渲染待处理的附件。提交作曲家会发送带有草稿的附件：

```tsx tab=React
<form
    onSubmit={(event) => {
        event.preventDefault();
        composer.submit();
    }}
>
    <input
        type="file"
        multiple
        accept={composer.accept}
        onChange={(event) => {
            composer.addFiles(event.target.files ?? []);
            event.target.value = "";
        }}
    />

    {composer.files.map((file, index) => (
        <button
            key={`${file.name}-${index}`}
            type="button"
            onClick={() => composer.removeFile(file)}
        >
            Remove {file.name}
        </button>
    ))}

    <input
        value={composer.draft}
        onChange={(event) => composer.setDraft(event.target.value)}
    />

    <button type="submit">Send</button>
</form>
```

```vue tab=Vue
<script setup lang="ts">
function pickedFiles(event: Event): File[] {
    const input = event.target as HTMLInputElement;
    const files = Array.from(input.files ?? []);

    input.value = "";

    return files;
}
</script>

<template>
    <form @submit.prevent="composer.submit()">
        <input
            type="file"
            multiple
            :accept="composer.accept"
            @change="composer.addFiles(pickedFiles($event))"
        />

        <button
            v-for="(file, index) in composer.files"
            :key="`${file.name}-${index}`"
            type="button"
            @click="composer.removeFile(file)"
        >
            Remove {{ file.name }}
        </button>

        <input v-model="composer.draft" />

        <button type="submit">Send</button>
    </form>
</template>
```

每次选择后清除文件输入可以让用户再次选择相同的文件。

`composer.accept`为文件输入的`accept`属性提供允许的MIME类型。作曲家还会在添加文件时根据您的[附件限制](#attachments)验证文件，以便在上传之前捕获无效文件，并在`composer.rejectedFiles`中列出被拒绝的文件及其原因：

```tsx tab=React
{composer.rejectedFiles.map(({ file, reason }, index) => (
    <p key={`${file.name}-${index}`}>
        {file.name}: {reason}
    </p>
))}
```

```vue tab=Vue
<p
    v-for="({ file, reason }, index) in composer.rejectedFiles"
    :key="`${file.name}-${index}`"
>
    {{ file.name }}: {{ reason }}
</p>
```

由于浏览器仅根据文件名推断 MIME 类型，因此编写器允许文本文件和没有报告 MIME 类型的文件传递到服务器，Converse 在服务器中检查文件内容。

您也可以直接将文件传递给`send`，消息中可能包含没有文字的文件：

```ts
send("Here is the receipt.", { files: [file] });
```

附件立即作为`file`部分出现在用户的消息中。它们的`url`属性包含新发送文件的浏览器对象 URL 和存储文件的签名下载 URL。签名 URL 只能由话题所有者访问，默认在一天后过期，或者在`config/converse.php`的`attachments`数组中的`url_ttl`秒后过期。浏览器内嵌显示图像、音频和视频并下载其他文件类型。

Converse 将浏览器上传的内容与[其他平台的附件](#attachments)一起保存到您的附件磁盘中。处理人员通过`$message->attachments()`阅读它们，[代理人](#ai-agents)将它们作为提示附件接收。因为您的队列工作程序会在 Web 服务器将其返回给浏览器时写入每个文件，所以当它们在单独的服务器上运行时，请配置[对象存储](#database-and-cache)，例如 S3。

服务器也会强制执行您的[附件限制](#attachments)，通过`422`响应拒绝无效上传。 `validationErrors`在`files.0`、`files.1`等下列出每个文件的错误，在`files`下列出整个上传的错误，例如超过文件数。由于只有常规消息可以携带文件，因此将文件附加到[批准回复](#approving-tools-in-the-browser)或斜线命令也会导致验证失败并返回`422`响应。

浏览器将带有文件的消息作为多部分请求提交。 PHP会丢弃大于`upload_max_filesize`的文件，而PHP的`post_max_size`以及您的Web服务器的主体限制，例如Nginx的`client_max_body_size`，会拒绝`413`过大的请求。确保这些服务器限制至少与`config/converse.php`中允许的最大文件和消息大小一样大。

<a name="approving-tools-in-the-browser"></a>
### 批准浏览器中的工具

当座席暂停[工具批准](#tool-approvals)时，其消息状态变为`awaiting_approval`，`message.approvals`列出每个等待工具呼叫。渲染该消息的待批准，并将**批准**和**拒绝**按钮连接到`approve`和`reject`：

```tsx tab=React
<Chat chat={chat}>
    {({ messages, can, approve, reject, streaming }) =>
        messages.map((message) => (
            <article key={message.key}>
                <p>{message.content}</p>

                {can.approve &&
                    message.approvals.map((approval) => (
                        <div key={approval.id}>
                            <p>{approval.tool}</p>
                            {approval.reason && <p>{approval.reason}</p>}

                            <button disabled={streaming} onClick={() => approve(approval.id)}>
                                Approve
                            </button>

                            <button disabled={streaming} onClick={() => reject(approval.id)}>
                                Reject
                            </button>
                        </div>
                    ))}
            </article>
        ))
    }
</Chat>
```

```vue tab=Vue
<Chat :chat v-slot="{ messages, can, approve, reject, streaming }">
    <article v-for="message in messages" :key="message.key">
        <p>{{ message.content }}</p>

        <template v-if="can.approve">
            <div v-for="approval in message.approvals" :key="approval.id">
                <p>{{ approval.tool }}</p>
                <p v-if="approval.reason">{{ approval.reason }}</p>

                <button :disabled="streaming" @click="approve(approval.id)">Approve</button>
                <button :disabled="streaming" @click="reject(approval.id)">Reject</button>
            </div>
        </template>
    </article>
</Chat>
```

由于处理函数机器人不会暂停工具审批，因此处理函数机器人的`can.approve`为`false`。

聊天的`pendingApprovals`值还公开了对最新等待消息的批准，因此您可以在记录之外呈现批准提示，例如消息表单上方。

当多个工具调用同时暂停时，`approve`和`reject`收集`decisions`中由批准 ID 键入的每个决策，并在每个工具调用都有答案后将所有决策一起发送。使用`decisions`显示用户已经回答了哪些项目：

```tsx tab=React
{decisions[approval.id] && <p>Waiting for the other approvals...</p>}
```

```vue tab=Vue
<p v-if="decisions[approval.id]">Waiting for the other approvals...</p>
```

要在一次调用中提交每个决策，请将批准 ID 映射传递给`respond`：

```ts
await respond({
    "call-1": { action: "approve" },
    "call-2": { action: "reject" },
});
```

当网络转向暂停等待批准时，Converse 调度`WebApprovalRequested`；当浏览器提交其决定时，Converse 调度`WebApprovalResolved`。两个事件都暴露了`thread`和`approvals`，`WebApprovalResolved`提供了`decisionFor`来检查该决定是否得到具体批准。

<a name="reacting-to-the-chat"></a>
### 对聊天做出反应

一旦工具调用返回其结果，就会触发`Chat`上的`onToolResult`回调。当代理工具修改应用数据时，使用`onToolResult`刷新受影响的Inertia属性：

```tsx tab=React
<Chat chat={chat} onToolResult={() => router.reload({ only: ["todos"] })}>
```

```vue tab=Vue
<Chat :chat :on-tool-result="() => router.reload({ only: ['todos'] })">
```

回调接收工具调用部分为`toolName`、`input`、`output`、`errorText`、`state`，即`complete`、`error`、`denied`。对于需要[批准](#approving-tools-in-the-browser)的工具，`onToolResult`在用户解决审批后运行。

`onFinish`回调在每轮结束时接收机器人的消息。因为暂停审批也会结束当前回合，所以`message.status`可能是`awaiting_approval`：

```tsx tab=React
<Chat chat={chat} onFinish={(message) => console.log(message.content)}>
```

```vue tab=Vue
<Chat :chat :on-finish="(message) => console.log(message.content)">
```

一旦聊天读取了从另一个选项卡或设备发送的轮次，这两个回调也会触发，例如在调用[`sync`](#sending-messages-from-the-browser)之后。如果选项卡在这些事件为[修剪过的](#pruning-threads)后重新连接，则聊天会从存储的记录中继续，而不调用任何回调。

对于较低级别的集成，`onEvent`接收每个流入的原始 AG-UI 事件。

<a name="handling-errors"></a>
### 处理错误

当请求失败时，用户的消息保留在屏幕上，并且`error`保存错误消息。调用`retry`重新发送失败的请求或调用`clearError`驳回请求。由于处理函数机器人不会重播失败的回合，因此在呈现重试按钮之前请检查`can.retry`：

```tsx tab=React
<Chat chat={chat}>
    {({ messages, composer, error, can, retry, clearError }) => (
        <>
            {/* ... */}

            {error && (
                <div>
                    <p>{error}</p>

                    {can.retry && <button onClick={() => retry()}>Retry</button>}

                    <button onClick={() => clearError()}>Dismiss</button>
                </div>
            )}
        </>
    )}
</Chat>
```

```vue tab=Vue
<Chat :chat v-slot="{ messages, composer, error, can, retry, clearError }">
    <!-- ... -->

    <div v-if="error">
        <p>{{ error }}</p>

        <button v-if="can.retry" @click="retry()">Retry</button>

        <button @click="clearError()">Dismiss</button>
    </div>
</Chat>
```

当用户回答不再待处理的批准时，除了`error`之外，`errorCode`还提供机器可读的代码，例如`approval_mismatch`。当服务器拒绝带有`422`的请求时，例如上传超过您的[附件限制](#attachments)，`validationErrors`将保存由字段名称键入的错误。调用`clearError`重置所有三个值。

要在请求失败时运行副作用，请将`onError`回调传递给`Chat`：

```tsx tab=React
<Chat chat={chat} onError={(error) => console.error(error)}>
```

```vue tab=Vue
<Chat :chat :on-error="(error) => console.error(error)">
```

<a name="identifying-web-users"></a>
### 识别网络用户

默认情况下，Converse 会将每个网络聊天与登录到应用程序的默认身份验证防护的用户相关联。如需使用其他防护，例如管理面板防护，请在`config/converse.php`中的`web`连接上设置`guard`，并使用匹配的中间件（例如`auth:admin`）保护您的聊天页面路由：

```php
'guard' => 'admin',
```

如果网络聊天的范围应限于`User`模型以外的范围，例如`TeamMember`，请在`AppServiceProvider`的`boot`方法中用`Converse::resolveUsersUsing`注册一个闭包。闭包接收传入的`Request`和网络连接的名称：

```php
use App\Models\TeamMember;
use Illuminate\Http\Request;
use Laravel\Converse\Facades\Converse;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Converse::resolveUsersUsing(function (Request $request, string $connection): ?TeamMember {
        return $request->user()?->currentTeamMember;
    });
}
```

您的解析器必须返回Eloquent模型或具有`id`属性的对象，并且它应该仅返回当前请求被授权聊天的参与者。注册解析器后，Converse 会忽略连接的`guard`选项，因此从闭包内所需的任何防护中读取用户，例如`$request->user('admin')`。

您的解析器也在[终端聊天](#chatting-from-the-terminal)和`--user`期间运行。在这种情况下，Converse 会传递终端连接名称和一个请求，其`user`方法返回从该防护加载的用户。

在`web`连接上，每个机器人事件的`user`方法返回根据解析模型的键和`name`属性构建的`Laravel\Converse\User`。要自定义这些字段，请在您的`User`模型或解析器返回的模型上定义`toConverseUser`：

```php
use Laravel\Converse\User as ConverseUser;

/**
 * Get the Converse representation of the user.
 */
public function toConverseUser(): ConverseUser
{
    return new ConverseUser(
        id: (string) $this->getKey(),
        name: $this->name,
        username: $this->email,
    );
}
```

<a name="allowing-guests"></a>
### 允许客人

默认情况下，Converse 会阻止未登录访客的网络聊天请求。要允许访客使用`web`连接，请在`config/converse.php`中将`guests`设置为`true`，或在`.env`中设置`CONVERSE_WEB_GUESTS=true`：

```php
'guests' => true,
```

由于访客聊天会为任何访客运行您的代理，因此 Converse 会自动以每个会话每分钟 10 转和每个 IP 地址每分钟 30 转的速度应用[`converse-send`速率限制器](#limiting-turns)。您可以在连接上将这些限制收紧`converse-send`或降低`concurrent_turns`。

从聊天页面路由中删除`auth`和`verified`中间件，以便访客可以加载页面。 Converse 将每个访客的线程范围限制在他们的会话范围内，每个机器人事件的`user`方法都会返回一个匿名用户。

要允许单个机器人的客人而不打开整个连接，请在`routes/bot.php`中调用`allowGuests`。这优先于连接的`guests`选项：

```php
use App\Ai\Agents\SalesAgent;
use Laravel\Converse\Facades\Converse;

Converse::agent('sales', SalesAgent::class)
    ->connection('web')
    ->allowGuests();
```

传递`false`以阻止特定机器人上的访客，即使连接允许他们：

```php
use App\Ai\Agents\BillingAgent;
use Laravel\Converse\Facades\Converse;

Converse::agent('billing', BillingAgent::class)
    ->connection('web')
    ->allowGuests(false);
```

由于每个网络连接注册单独的路由和选项，因此您还可以定义具有更严格限制的专用`guest`连接，例如更少的并发转弯，而登录用户仍保持在`web`上：

```php
'guest' => [
    'driver' => 'web',
    'middleware' => ['web'],
    'guests' => true,
    'concurrent_turns' => 1,
],
```

在`routes/bot.php`的两个连接上注册您的机器人，并在公共页面上将`connection: 'guest'`传递给`Converse::chat`：

```php
Converse::agent('sales', SalesAgent::class)
    ->connection('web', 'guest');
```

```php
'chat' => Converse::chat('sales', connection: 'guest'),
```

<a name="building-your-own-chat"></a>
### 建立您自己的聊天室

`Chat`组件是呈现网络聊天的推荐方式。在底层，它包装了 React 中的`useChat`钩子和 Vue 中的可组合性，它公开了相同的聊天状态和操作，而无需渲染标记。当您想要完全控制组件结构时，直接调用`useChat`，自己连接作曲家和[文字记录滚动](#scrolling-the-transcript)：

```tsx tab=React
import { useChat, type ChatPayload } from "@laravel/converse-react";

export default function ChatPage({ chat }: { chat: ChatPayload }) {
    const { messages, send, status } = useChat(chat);

    // ...
}
```

```vue tab=Vue
<script setup lang="ts">
import { useChat, type ChatPayload } from "@laravel/converse-vue";

const props = defineProps<{ chat: ChatPayload }>();

const { messages, send, status } = useChat(() => props.chat);
</script>
```

在 Vue 中，将聊天负载作为 getter 传递，以便部分Inertia重新加载，并且较旧的消息页面会反应性地更新记录。要探索`useChat`接受的每个选项，请查看[反应包自述文件](https://github.com/laravel/converse/tree/1.x/packages/react#readme)或[Vue 包自述文件](https://github.com/laravel/converse/tree/1.x/packages/vue#readme)。

<a name="custom-drivers"></a>
## 定制驱动程序

如需集成其他聊天平台，请在`AppServiceProvider`的`boot`方法中用`Converse::extend`注册自定义驱动：

```php
use App\Bots\Drivers\DiscordDriver;
use Laravel\Converse\Facades\Converse;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Converse::extend('discord', fn ($app, array $config) => new DiscordDriver($config));
}
```

然后在`config/converse.php`中使用该驱动程序配置连接：

```php
'connections' => [
    'discord' => [
        'driver' => 'discord',
        'bot_token' => env('DISCORD_BOT_TOKEN'),
    ],
],
```

扩展`Laravel\Converse\Drivers\Driver`并实现`events`，将传入的 webhook 有效负载转换为机器人事件，以及`sendMessage`。要接受webhooks，还需要执行`ReceivesWebhooks`并在`verify`中验证请求的真实性：

```php
<?php

namespace App\Bots\Drivers;

use Illuminate\Http\Request;
use Laravel\Converse\Cards\Card;
use Laravel\Converse\Contracts\Drivers\ReceivesWebhooks;
use Laravel\Converse\Drivers\Driver;
use Laravel\Converse\Markdown;
use Laravel\Converse\SentMessage;
use Laravel\Converse\Thread;

class DiscordDriver extends Driver implements ReceivesWebhooks
{
    /**
     * Determine if the incoming webhook is authentic.
     */
    public function verify(Request $request): bool
    {
        // ...
    }

    /**
     * Convert the webhook payload into bot events.
     */
    public function events(array $payload): iterable
    {
        // ...
    }

    /**
     * Send a message to the given thread.
     */
    public function sendMessage(Thread $thread, Card|Markdown|string $content): SentMessage
    {
        // ...
    }
}
```

驱动程序的连接配置可在`$this->config`处找到。

在`events`中，每条传入消息产生一个机器人事件。将平台的消息 ID 附加到`withId`，将事件 ID 附加到`withEventId`，以便 Converse 可以删除重复的 webhook，并在机器人本身发送的消息的`User`上传递`isSelf: true`，以便 Converse 忽略它们：

```php
use DateTimeImmutable;
use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Thread;
use Laravel\Converse\User;

/**
 * Convert the webhook payload into bot events.
 */
public function events(array $payload): iterable
{
    $author = $payload['author'];

    yield Message::make(
        new Thread($this->connection(), $payload['channel_id']),
        $payload['content'],
        new User($author['id'], name: $author['username'], isSelf: $author['id'] === $this->config['bot_id']),
        new DateTimeImmutable($payload['timestamp']),
    )->withId($payload['id'])->withEventId($payload['event_id']);
}
```

为您的平台支持的每个功能实现`Laravel\Converse\Contracts\Drivers`中相应的接口。每个接口使能其匹配的[能力](#capabilities)，如`SupportsEditMessages`使能`Capability::EditMessage`。两个附加接口可自定义 Webhook 和代理行为：

<div class="content-list" markdown="1">

- `SupportsCreateInlineResponses`：对于需要响应的 webhook，例如平台验证质询，从`createInlineResponse`返回立即 HTTP 响应。
- `SuppliesAgentHistory`：告诉 Converse，客服人员已经在其他地方收到了他们的消息历史记录，例如来自存储的对话，因此 Converse 不会注册`ListMessages`工具。

</div>

您还可以实现`ProvidesSetup`，以便`php artisan converse:setup`可以交互地配置您的平台。它的`setup`方法接收一个`Laravel\Converse\Setup`助手，并可以使用[Laravel 提示](/docs/{{version}}/prompts)来收集凭证：

```php
use Laravel\Converse\Setup;

use function Laravel\Prompts\password;

/**
 * Connect the platform to the bot.
 */
public function setup(Setup $setup): void
{
    $token = password('Bot token', required: true);

    $setup->writeEnvironment([
        'bot_token' => $token,
        'webhook_secret' => $setup->webhookSecret(),
    ]);

    // Register $setup->webhookUrl() with the platform using $token...
}
```

`$setup->webhookUrl()`提示输入应用程序的公共 URL 并返回机器人的 Webhook URL。 `$setup->webhookSecret()`返回配置的秘密或生成新的随机秘密。 `$setup->writeEnvironment()`使用连接和键名称将每个更改的值写入`.env`，例如`DISCORD_BOT_TOKEN`，并更新运行时配置数组，但当前驱动程序实例保留其原始`$this->config`。

<a name="pruning-threads"></a>
## 修剪线程

Converse 会将话题和网络聊天事件保留`CONVERSE_STORAGE_RETENTION`天，默认为 60 天。任何没有有效订阅且在这么多天内没有事件的话题及其消息和存储的附件都有资格被删除。 Converse 不会删除 AI SDK 存储的单独对话。

`Thread`和`ThreadEvent`都是[可修剪Eloquent个模型](/docs/{{version}}/eloquent#pruning-models)。由于`model:prune`仅在`app/Models`下发现模型，因此在`routes/console.php`中调度剪枝时显式传递Converse的模型。如果您的应用程序不使用[网络聊天](#web-chat)，则仅传递`Thread::class`：

```php
use Illuminate\Support\Facades\Schedule;
use Laravel\Converse\Models\Thread;
use Laravel\Converse\Models\ThreadEvent;

Schedule::command('model:prune', [
    '--model' => [ThreadEvent::class, Thread::class],
])->daily();
```

<a name="testing"></a>
## 测试

在您的测试套件中，您不希望机器人访问真正的 Slack 或 Telegram API。调用`Converse::fake()`捕获内存中的传出消息，使用`Converse::incoming()`分派传入事件，并针对模拟进行断言。

由于 Converse 将传入消息保存到数据库并在队列上运行，因此在测试中使用`RefreshDatabase`和`sync`队列驱动程序：

```php tab=Pest
use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Thread;
use Laravel\Converse\User;

test('the bot replies to a mention', function () {
    $fake = Converse::fake();

    Converse::incoming('deploy', Message::make(
        new Thread('slack', 'C0123456789'),
        'Hello @deploy',
        new User('U0000001', name: 'Jane'),
        now()->toDateTimeImmutable(),
    )->withMention());

    $fake->assertSent('Hello, Jane!');
});
```

```php tab=PHPUnit
use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Thread;
use Laravel\Converse\User;

public function test_the_bot_replies_to_a_mention(): void
{
    $fake = Converse::fake();

    Converse::incoming('deploy', Message::make(
        new Thread('slack', 'C0123456789'),
        'Hello @deploy',
        new User('U0000001', name: 'Jane'),
        now()->toDateTimeImmutable(),
    )->withMention());

    $fake->assertSent('Hello, Jane!');
}
```

该机器人必须已在事件连接上注册。字符串断言匹配任何包含给定文本的记录消息，卡片与其后备文本匹配，附件在没有标题时与其标题或文件名匹配，并且临时消息被记录为已发送消息。测试替身提供了以下断言：

```php
use Laravel\Converse\Enums\Emoji;

// Assert a message was sent...
$fake->assertSent('Hello, Jane!');
$fake->assertSentCount(1);
$fake->assertNothingSent();

// Assert a message was edited or deleted...
$fake->assertEdited('approved');
$fake->assertDeleted();

// Assert a reaction was added or removed...
$fake->assertReactionAdded(Emoji::Eyes);
$fake->assertReactionRemoved(Emoji::Eyes);

// Assert an attachment or a direct message was sent...
$fake->assertAttachmentSent();
$fake->assertDirectMessageSent('slack', 'U0000001');

// Assert a typing indicator status was shown...
$fake->assertStatus('Searching the docs...');

// Assert a tool approval was requested or resolved...
$fake->assertApprovalRequested();
$fake->assertApprovalRequested('SendMessage');
$fake->assertApprovalResolved(approved: true);
```

大多数断言也有否定的对应项，包括`assertNotSent`、`assertNotEdited`、`assertNotDeleted`、`assertReactionNotAdded`、`assertAttachmentNotSent`和`assertNoApprovalRequested`。

对于更精细的断言，将闭包传递给`assertSent`、`assertNotSent`、`assertEdited`、`assertNotEdited`、`assertAttachmentSent`、`assertAttachmentNotSent`或`assertDirectMessageSent`。闭包接收消息内容，可以是字符串、`Markdown`或`Card`，以及目标`Thread`：

```php
use Laravel\Converse\Cards\Card;
use Laravel\Converse\Thread;

$fake->assertSent(function (mixed $content, Thread $thread) {
    return $content instanceof Card && $thread->channel()->id() === 'C0123456789';
});
```

要在不调用您的 AI 提供商的情况下测试代理机器人，请在发送事件之前[假冒代理人](/docs/{{version}}/ai-sdk#testing-agents)：

```php
use App\Ai\Agents\SupportAgent;
use Laravel\Converse\BotEvents\Message;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Thread;
use Laravel\Converse\User;

SupportAgent::fake(['Hello, Jane!']);

$fake = Converse::fake();

Converse::incoming('support', Message::make(
    new Thread('slack', 'C0123456789'),
    'Hello @support',
    new User('U0000001', name: 'Jane'),
    now()->toDateTimeImmutable(),
)->withMention());

$fake->assertSent('Hello, Jane!');
```

要测试按钮点击，请将`Action`事件发送到其处理函数实现`HandlesActions`的机器人，例如[组合代理和处理函数示例](#combining-agents-and-handlers)中的`SupportBot`：

```php
use Laravel\Converse\BotEvents\Action;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\Thread;
use Laravel\Converse\User;

Converse::incoming('support', new Action(
    new Thread('slack', 'C0123456789'),
    'approve-refund',
    new User('U0000001', name: 'Jane'),
    value: '1042',
    messageId: '1712345678.000100',
));

$fake->assertEdited('approved');
```

当代理的工具查找用户或下载附件时，用`withUsers`和`withAttachmentContents`数据填充测试替身。 `withUsers`和`withChannels`还提供[预定轮次](#scheduled-turns)解析的`@user`和`#channel`目的地：

```php
use Laravel\Converse\Channel;
use Laravel\Converse\Facades\Converse;
use Laravel\Converse\User;

$fake = Converse::fake()
    ->withUsers(new User('U0000001', name: 'Jane', username: 'jane'))
    ->withChannels(new Channel('C0123456789', '#support'))
    ->withAttachmentContents('F0000001', 'Invoice contents');
```

<a name="testing-web-chats"></a>
### 测试网络聊天

因为[网络聊天](#web-chat)通过 HTTP 接收消息，所以通过以经过身份验证的用户身份发布到机器人的`web`路由并从`Converse::chat`读取结果消息来测试它：

```php tab=Pest
use App\Ai\Agents\Assistant;
use App\Models\User;
use Laravel\Converse\Facades\Converse;

test('the assistant answers in the web chat', function () {
    Assistant::fake(['Hello, Jane!']);

    $this->actingAs(User::factory()->create());

    $this->postJson('/converse/assistant/web', [
        'messages' => [['id' => 'message-1', 'role' => 'user', 'content' => 'Hello']],
    ])->assertAccepted();

    $messages = collect(Converse::chat('assistant')->toArray()['messages']);

    expect($messages->firstWhere('role', 'assistant')['content'])->toBe('Hello, Jane!');
});
```

```php tab=PHPUnit
use App\Ai\Agents\Assistant;
use App\Models\User;
use Laravel\Converse\Facades\Converse;

public function test_the_assistant_answers_in_the_web_chat(): void
{
    Assistant::fake(['Hello, Jane!']);

    $this->actingAs(User::factory()->create());

    $this->postJson('/converse/assistant/web', [
        'messages' => [['id' => 'message-1', 'role' => 'user', 'content' => 'Hello']],
    ])->assertAccepted();

    $messages = collect(Converse::chat('assistant')->toArray()['messages']);

    $this->assertSame('Hello, Jane!', $messages->firstWhere('role', 'assistant')['content']);
}
```

使用`sync`队列驱动程序，轮流在 HTTP 请求返回之前完成。
