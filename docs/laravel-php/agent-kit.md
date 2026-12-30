# Agent Kit

- [简介](#introduction)
- [创建应用程序](#creating-an-application)
    - [配置您的 AI 提供商](#configuring-your-ai-provider)
    - [应用结构](#application-structure)
- [建立你的第一个代理](#building-your-first-agent)
    - [编写说明](#writing-the-instructions)
    - [给代理一个工具](#giving-the-agent-a-tool)
    - [注册机器人](#registering-the-bot)
    - [与代理聊天](#chatting-with-the-agent)
    - [评估代理](#evaluating-the-agent)
    - [部署代理](#deploying-the-agent)
    - [将代理连接到 Slack](#connecting-the-agent-to-slack)
- [下一步](#next-steps)

<a name="introduction"></a>
## 简介

[代理套件](https://github.com/laravel/agent-kit)是Laravel入门工具包，用于构建与您的团队在 Slack、Telegram 和 GitHub 中一起工作的 AI 代理。它汇集了用于编写代理和工具的[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)、用于将它们连接到聊天平台的[Laravel 匡威](/docs/{{version}}/converse)以及用于调用外部 MCP 服务器上的工具的[Laravel MCP](/docs/{{version}}/mcp)。对话内存、Webhook 路由和队列处理均已配置，因此您可以专注于代理的工作。

Agent Kit 不包含 Web 前端或用户身份验证。如果您希望用户在您的应用程序自己的页面上与您的代理聊天，请从Laravel的全栈[入门套件](/docs/{{version}}/starter-kits)之一开始，然后按照相反的[网络聊天指南](/docs/{{version}}/converse#web-chat)进行操作。

<a name="creating-an-application"></a>
## 创建应用程序

代理套件需要PHP8.4或更高版本。使用Composer的`create-project`命令创建一个新的应用程序：

```shell
composer create-project laravel/agent-kit my-agent
```

此命令安装应用程序的依赖项，创建其`.env`文件和 SQLite 数据库，生成应用程序密钥，并运行数据库迁移。然后，它运行[Laravel 提升](/docs/{{version}}/boost)安装程序，询问您使用哪种编码代理，例如 Claude Code 或 Cursor，并为 AI SDK、Converse 和 Agent Kit 设置指南。

<a name="configuring-your-ai-provider"></a>
### 配置您的 AI 提供商

新应用程序默认使用 OpenAI。将您的 OpenAI API 密钥添加到`.env`：

```ini
OPENAI_API_KEY=sk-your-key
```

您可以使用任何提供商[AI SDK支持](/docs/{{version}}/ai-sdk#provider-support)。例如，如果您想使用“人择”，请在`.env`中设置`ANTHROPIC_API_KEY`，并将`config/ai.php`中的`default`选项更改为`anthropic`。

<a name="application-structure"></a>
### 应用结构

特工套件遵循Laravel的[目录结构](/docs/{{version}}/structure)，针对特工进行了精简并添加了一些内容：

<div class="content-list" markdown="1">

- `app/Ai/Agents`持有你的代理人。新申请以`Assistant`代理人开始。
- `app/Ai/Tools`包含您的代理可以调用的工具。 Artisan在第一次运行`make:tool`时创建此目录。
- `routes/bot.php`注册将您的代理连接到聊天平台的机器人。
- `tests/Evals`保存您的评估，它向您的代理发送真实的提示并对他们的答案进行评分。

</div>

<a name="building-your-first-agent"></a>
## 建立你的第一个代理

为了了解各个部分如何组合在一起，我们将构建一个天气代理来回答 Slack 中的问题。您将编写它的指令，为其提供一个查找实时天气数据的工具，在终端中与它聊天，使用 eval 验证其答案，并将其连接到 Slack。

<a name="writing-the-instructions"></a>
### 编写说明

新申请以`app/Ai/Agents/Assistant.php`中的`Assistant`代理开始。该类定义了代理遵循的指令以及它可以调用的工具：

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Concerns\RemembersConversations;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\Conversational;
use Laravel\Ai\Contracts\HasTools;
use Laravel\Ai\Contracts\Tool;
use Laravel\Ai\Promptable;
use Laravel\Ai\Providers\Tools\ProviderTool;
use Stringable;

class Assistant implements Agent, Conversational, HasTools
{
    use Promptable, RemembersConversations;

    /**
     * Get the instructions that the agent should follow.
     */
    public function instructions(): Stringable|string
    {
        return <<<'MD'
        You are a helpful assistant.
        MD;
    }

    /**
     * Get the tools available to the agent.
     *
     * @return list<Agent|Tool|ProviderTool>
     */
    public function tools(): iterable
    {
        return [
            // ...Mcp::client('github')->tools(),
        ];
    }
}
```

[`RemembersConversations`](/docs/{{version}}/ai-sdk#remembering-conversations)trait将每个对话存储在数据库中，因此代理将来自 Slack 线程的早期消息保留在其对话历史记录中。

代理的`instructions`方法可能返回一个纯字符串或[Blade查看](/docs/{{version}}/blade)。返回视图使您可以直接在提示中包含实时应用程序数据，例如今天的日期。由于新建的应用程序不包含`resources`目录，因此创建`resources/views/instructions/assistant.blade.php`：

```blade
You are a weather assistant for a team spread across many cities.

Answer questions about the weather and nothing else. Keep replies to a
sentence or two. You are talking in a chat window, not writing a report.
Always name the city a reading is for.

Today is {{ now()->toFormattedDateString() }}.
```

接下来，更新`app/Ai/Agents/Assistant.php`，使其`instructions`方法返回该视图：

```php
/**
 * Get the instructions that the agent should follow.
 */
public function instructions(): Stringable|string
{
    return view('instructions.assistant');
}
```

<a name="giving-the-agent-a-tool"></a>
### 给代理一个工具

工具可以让代理查找实时数据并采取行动。如果没有工具，模型只能利用训练时学到的知识，因此无法检查今天的天气。使用`make:tool` Artisan命令生成天气工具：

```shell
php artisan make:tool CurrentWeatherTool
```

每个工具都定义三个方法：`description`解释该工具的作用，`schema`声明它接受的参数，`handle`在模型调用它时运行。该工具从[开放式气象](https://open-meteo.com)获取实时天气数据，这是免费的，不需要 API 密钥。将`app/Ai/Tools/CurrentWeatherTool.php`中的内容替换为：

```php
<?php

namespace App\Ai\Tools;

use Illuminate\Contracts\JsonSchema\JsonSchema;
use Illuminate\Support\Facades\Http;
use Laravel\Ai\Contracts\Tool;
use Laravel\Ai\Tools\Request;
use Stringable;

class CurrentWeatherTool implements Tool
{
    /**
     * Get the description of the tool's purpose.
     */
    public function description(): Stringable|string
    {
        return 'Get the current weather in a city.';
    }

    /**
     * Execute the tool.
     */
    public function handle(Request $request): Stringable|string
    {
        $city = $request->string('city')->trim()->toString();

        $place = Http::get('https://geocoding-api.open-meteo.com/v1/search', [
            'name' => $city,
            'count' => 1,
        ])->json('results.0');

        if ($place === null) {
            return "No city named [{$city}] could be found. Ask the user to confirm the spelling.";
        }

        $current = Http::get('https://api.open-meteo.com/v1/forecast', [
            'latitude' => $place['latitude'],
            'longitude' => $place['longitude'],
            'current' => 'temperature_2m,wind_speed_10m',
        ])->json('current');

        return "{$place['name']}, {$place['country']}: {$current['temperature_2m']}°C, wind {$current['wind_speed_10m']} km/h.";
    }

    /**
     * Get the tool's schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'city' => $schema->string()
                ->description('The city to look up, such as "Lisbon" or "Austin, Texas".')
                ->required(),
        ];
    }
}
```

第一个请求解析城市的坐标，第二个请求获取这些坐标处的当前温度和风速。如果 Open-Meteo 找不到城市，该工具会返回一条简单消息，以便模型可以要求用户检查拼写。模型读取`description`和`schema`中的参数描述来决定何时调用该工具以及传递哪些参数。

接下来，通过从`tools`方法返回工具，将工具注册到`app/Ai/Agents/Assistant.php`中：

```php
use App\Ai\Tools\CurrentWeatherTool;

/**
 * Get the tools available to the agent.
 *
 * @return list<Agent|Tool|ProviderTool>
 */
public function tools(): iterable
{
    return [
        new CurrentWeatherTool,
    ];
}
```

AI SDK 将每个工具以其类名传递给模型，因此您可以在提示中通过名称引用`CurrentWeatherTool`。更新`resources/views/instructions/assistant.blade.php`，要求每个天气问题都需要该工具：

```blade
You are a weather assistant for a team spread across many cities.

Use the `CurrentWeatherTool` tool before answering any question about the weather.
It is your only source, so never answer from memory.

Answer questions about the weather and nothing else. Keep replies to a
sentence or two. You are talking in a chat window, not writing a report.
Always name the city a reading is for.

Today is {{ now()->toFormattedDateString() }}.
```

<a name="registering-the-bot"></a>
### 注册机器人

[机器人](/docs/{{version}}/converse#defining-bots)将客服人员连接到一个或多个聊天平台。您在`routes/bot.php`中注册机器人，为每个机器人指定名称、代理类及其监听的连接。一个新的应用程序将`Assistant`注册为`assistant`，没有任何平台连接。替换`routes/bot.php`，将机器人命名为`weather`，并启用`slack`连接：

```php
<?php

use App\Ai\Agents\Assistant;
use Laravel\Converse\Facades\Converse;

Converse::agent('weather', Assistant::class)
    ->connection('slack');
```

机器人的名称成为其 webhook 路径的一部分，因此该机器人在`/converse/weather/slack`接收 Slack 事件。连接后，机器人会回复直接消息和频道提及。当有人在频道线程中提及机器人后，Converse 会将该机器人订阅到该线程，因此后续回复不需要再次提及。

要验证您的机器人注册，请运行`converse:list` Artisan命令：

```shell
php artisan converse:list
```

输出将`weather`列为`agent`机器人监听`slack`和`terminal`。 Converse 会自动将`terminal`连接附加到每个机器人，以便您可以从命令行与其聊天：

```text
+---------+-------+-------------------------+-----------------+----------+-----------+
| Bot     | Kind  | Handlers                | Connections     | Debounce | Schedules |
+---------+-------+-------------------------+-----------------+----------+-----------+
| weather | agent | App\Ai\Agents\Assistant | slack, terminal | 0s       | -         |
+---------+-------+-------------------------+-----------------+----------+-----------+
```

<a name="chatting-with-the-agent"></a>
### 与代理聊天

在将您的代理连接到 Slack 之前，请在终端中使用`converse:chat`进行本地尝试。终端聊天在您的 shell 中同步运行，因此不需要队列工作程序、部署或 Slack 应用程序：

```shell
php artisan converse:chat weather
```

问一个关于天气的问题。当代理响应时，终端会打印每个工具调用及其输出，然后是代理的回复、令牌计数和经过的时间：

```text
 ┌ You ─────────────────────────────────────────────────────────┐
 │ Do I need a jacket in Lisbon?                                │
 └──────────────────────────────────────────────────────────────┘

  ⋮ is thinking...
  ⋮ Running CurrentWeatherTool...
  ⏺ CurrentWeatherTool(city: "Lisbon") 812ms
    ⎿ Lisbon, Portugal: 18.4°C, wind 12.6 km/h.

  weather ───────────────────────────────────────────────────────
  It is 18°C and breezy in Lisbon, so a light jacket is enough.

  498 tokens · 2.4s
```

输入`exit`或按 Esc 键退出聊天。

<a name="evaluating-the-agent"></a>
### 评估代理

由于代理的措辞因运行而异，因此精确的字符串断言很脆弱。评估会向您的代理发送真实的提示，并要求模型对每个答案是否符合您描述的标准进行评分。 Agent Kit 包含[Pest的](https://pestphp.com)个 evals 插件，它提供`toSatisfy`个期望。将`tests/Evals/AssistantTest.php`中的示例 eval 替换为针对您的天气代理的测试：

```php
<?php

use App\Ai\Agents\Assistant;

it('reports the weather for a city', function () {
    expect(Assistant::class)
        ->prompt('Do I need a jacket in Lisbon?')
        ->toSatisfy('Gives the current temperature in Lisbon');
});
```

由于此 eval 直接提示`Assistant`，而不是通过 Converse 线程，因此客服人员在聊天期间不会收到[Converse 添加了内置工具](/docs/{{version}}/converse#agent-tools)，例如`ListMessages`。

Pest在正常测试运行期间跳过评估，因此您的单元测试保持快速且免费。通过将`--evals`传递给`test` Composer脚本来运行您的评估：

```shell
composer test -- --evals
```

> [!WARNING]
> 评估会向您的 AI 提供商发送实时请求，并默认使用 OpenAI 对每个答案进行评分，因此每次运行都会产生 API 成本。要使用不同的提供者对答案进行评分，请在`.env`中设置`PEST_EVALS_LARAVEL_SCORING_PROVIDER`和`PEST_EVALS_LARAVEL_SCORING_MODEL`。

<a name="deploying-the-agent"></a>
### 部署代理

在将机器人连接到 Slack 之前，必须可以通过公共 HTTPS URL 访问您的应用程序，以便 Slack 可以验证您的 Webhook 端点并传送事件。让代理上线的最快方法是将其部署到[Laravel Cloud](https://cloud.laravel.com)，这为每个环境提供一个带有 HTTPS 的免费`laravel.cloud`域，并允许您稍后附加自定义域。

将您的应用程序推送到 GitHub、GitLab 或 Bitbucket 上的 Git 存储库，然后从该存储库创建Laravel云应用程序。在您的环境设置中，附加数据库，启用队列工作程序，并在部署之前添加`OPENAI_API_KEY`环境变量。 Converse 会处理队列中的每个传入 Slack 事件，因此队列工作进程必须正在运行，机器人才能回复。

部署后，您的机器人的 Slack Webhook URL 是您环境的域，后跟机器人的 Webhook 路径：

```text
https://weather-agent.laravel.cloud/converse/weather/slack
```

> [!NOTE]
> 如果您想在部署之前在 Slack 中尝试代理，请运行`composer run dev`来启动本地开发服务器并一起排队工作。使用[暴露](https://expose.dev)、[恩格罗克](https://ngrok.com)或[Cloudflare 隧道](https://developers.cloudflare.com/tunnel/)等隧道公开该服务器，并在`converse:setup`询问您的应用程序的 URL 时输入隧道的 HTTPS URL。

<a name="connecting-the-agent-to-slack"></a>
### 将代理连接到 Slack

Converse 通过`converse:setup` Artisan命令将您的机器人连接到聊天平台。确保您的机器人已在`routes/bot.php`中的`slack`连接上注册，因为对于机器人未注册的任何连接，Converse 都会以`404`状态代码响应网络钩子。运行 Slack 的设置命令：

```shell
php artisan converse:setup slack
```

该命令将引导您创建 Slack 应用程序，将其凭据写入本地`.env`文件，并将 Slack 应用程序指向机器人的 Webhook URL。将`converse:setup`写入的变量复制到Laravel云环境的变量中并重新部署。然后再次运行`php artisan converse:setup slack`并输入您部署的URL。只要应用程序的 URL 更改，请重新运行此命令。

接下来，通过在频道中发送`/invite @weather`来邀请机器人进入它应该读取的每个频道。该机器人会在没有邀请的情况下接收直接消息。

现在在您邀请的频道中提及`@weather`。当`CurrentWeatherTool`运行时，Slack 显示状态“正在运行 CurrentWeatherTool...”，然后机器人在线程中进行回复。

如果您的机器人使用斜线命令，请将它们添加到 Slack 应用程序的 **斜线命令** 页面上，因为`converse:setup`不会为您创建它们。再次运行`converse:setup slack`会更新现有的斜杠命令，使其也指向新的 URL。

> [!NOTE]
> 如果机器人没有回复提及，请检查您的环境是否有正在运行的队列工作进程以及是否设置了`OPENAI_API_KEY`。

<a name="next-steps"></a>
## 下一步

现在，您的气象代理正在 Slack 中回答问题，您已准备好扩展它的功能。要返回结构化输出，需要[人力工具审批](/docs/{{version}}/ai-sdk#human-tool-approval)，配置提供程序故障转移，或在测试中使用假代理，请查看[人工智能SDK文档](/docs/{{version}}/ai-sdk)。

要发送互动卡、处理斜线命令或对聊天中的消息做出反应，请查看[匡威文档](/docs/{{version}}/converse)。其中[人工智能代理](/docs/{{version}}/converse#ai-agents)部分解释了[内置代理工具](/docs/{{version}}/converse#agent-tools)、[工具批准](/docs/{{version}}/converse#tool-approvals)和[预定轮次](/docs/{{version}}/converse#scheduled-turns)。

您也可以将您的机器人连接到[电报](/docs/{{version}}/converse#telegram)或[GitHub](/docs/{{version}}/converse#github)。添加`routes/bot.php`中的连接：

```php
use App\Ai\Agents\Assistant;
use Laravel\Converse\Facades\Converse;

Converse::agent('weather', Assistant::class)
    ->connection('slack', 'telegram', 'github');
```

然后对每个新连接运行`converse:setup`，如`php artisan converse:setup telegram`。

Agent Kit 还附带[Laravel MCP](/docs/{{version}}/mcp)，并且`config/mcp.php`已经为 GitHub、Linear 和 Playwright 定义了客户端。要为您的代理提供[来自 MCP 服务器的工具](/docs/{{version}}/ai-sdk#mcp-tools)，请从`app/Ai/Agents/Assistant.php`中的`tools`方法返回它们：

```php
use App\Ai\Tools\CurrentWeatherTool;
use Laravel\Mcp\Facades\Mcp;

/**
 * Get the tools available to the agent.
 *
 * @return list<Agent|Tool|ProviderTool>
 */
public function tools(): iterable
{
    return [
        new CurrentWeatherTool,
        ...Mcp::client('github')->tools(),
    ];
}
```

`github`客户端使用 GitHub 个人访问令牌进行身份验证，因此在返回其工具之前在`.env`中设置`MCP_GITHUB_TOKEN`。
