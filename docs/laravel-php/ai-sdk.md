# AI SDK

- [简介](#introduction)
- [安装](#installation)
    - [配置](#configuration)
    - [自定义基础 URL](#custom-base-urls)
    - [OpenAI 兼容提供商](#openai-compatible-providers)
    - [按需提供商](#on-demand-providers)
    - [提供商支持](#provider-support)
- [代理商](#agents)
    - [提示](#prompting)
    - [对话情境](#conversation-context)
    - [结构化输出](#structured-output)
    - [附件](#attachments)
    - [流媒体](#streaming)
    - [事件广播](#broadcasting)
    - [排队](#queueing)
    - [工具](#tools)
    - [延迟工具加载](#deferred-tool-loading)
    - [文件存储工具](#file-storage-tools)
    - [MCP 工具](#mcp-tools)
    - [技能](#skills)
    - [提供商工具](#provider-tools)
    - [子代理](#sub-agents)
    - [中间件](#middleware)
    - [匿名代理](#anonymous-agents)
    - [代理配置](#agent-configuration)
    - [提供商选项](#provider-options)
    - [提示缓存](#prompt-caching)
- [人力工具批准](#human-tool-approval)
    - [完整的审批流程](#complete-approval-flow)
- [图片](#images)
- [音频（TTS）](#audio)
- [转录（STT）](#transcription)
- [文本摘要](#text-summarization)
- [嵌入](#embeddings)
    - [多模态嵌入](#multimodal-embeddings)
    - [查询嵌入](#querying-embeddings)
    - [缓存嵌入](#caching-embeddings)
- [重新排名](#reranking)
    - [重新排列集合](#reranking-collections)
- [分类](#classification)
    - [图像分类](#classifying-images)
    - [是或否决定](#yes-or-no-decisions)
    - [从集合中选择](#choosing-from-collections)
- [文件](#files)
    - [在对话中使用存储的文件](#using-stored-files-in-conversations)
- [矢量存储后端](#vector-stores)
    - [将文件添加到存储后端](#adding-files-to-stores)
- [用途](#usage)
- [故障转移](#failover)
- [测试](#testing)
    - [代理商](#testing-agents)
    - [图片](#testing-images)
    - [音频](#testing-audio)
    - [转录](#testing-transcriptions)
    - [嵌入](#testing-embeddings)
    - [重新排名](#testing-reranking)
    - [分类](#testing-classification)
    - [文件](#testing-files)
    - [矢量存储后端](#testing-vector-stores)
- [事件](#events)

<a name="introduction"></a>
## 简介

[Laravel 人工智能SDK](https://github.com/laravel/ai)提供了统一的、富有表现力的 API，用于与 OpenAI、Anthropic、Gemini 等 AI 提供商进行交互。借助 AI SDK，您可以使用工具和结构化输出构建智能代理、生成图像、合成和转录音频、创建矢量嵌入等等 - 所有这些都使用一致的、Laravel友好的界面。

<a name="installation"></a>
## 安装

您可以通过Composer安装LaravelAI SDK：

```shell
composer require laravel/ai
```

接下来，您应该使用`vendor:publish` Artisan命令发布AI SDK配置和迁移文件：

```shell
php artisan vendor:publish --provider="Laravel\Ai\AiServiceProvider"
```

最后，您应该运行应用程序的数据库迁移。这将创建一个`agent_conversations`和`agent_conversation_messages`表，AI SDK 使用该表来支持其对话存储：

```shell
php artisan migrate
```

<a name="configuration"></a>
### 配置

您可以在应用程序的`config/ai.php`配置文件中定义您的AI提供商凭据，或者在应用程序的`.env`文件中定义为环境变量：

```ini
ANTHROPIC_API_KEY=
AZURE_OPENAI_API_KEY=
COHERE_API_KEY=
DEEPSEEK_API_KEY=
ELEVENLABS_API_KEY=
GEMINI_API_KEY=
GROQ_API_KEY=
MISTRAL_API_KEY=
OLLAMA_API_KEY=
OPENAI_API_KEY=
OPENAI_COMPATIBLE_API_KEY=
OPENAI_COMPATIBLE_URL=
OPENROUTER_API_KEY=
JINA_API_KEY=
TYPESAFE_API_KEY=
VOYAGEAI_API_KEY=
XAI_API_KEY=
```

用于文本、图像、音频、转录和嵌入的默认模型也可以在应用程序的`config/ai.php`配置文件中配置。

<a name="custom-base-urls"></a>
### 自定义基础 URL

默认情况下，LaravelAI SDK 直接连接到每个提供商的公共 API 端点。但是，您可能需要通过不同的端点路由请求 - 例如，当使用代理服务集中 API 密钥管理、实施速率限制或通过公司网关路由流量时。

您可以通过在提供商配置中添加`url`参数来配置自定义基础 URL：

```php
'providers' => [
    'openai' => [
        'driver' => 'openai',
        'key' => env('OPENAI_API_KEY'),
        'url' => env('OPENAI_URL'),
    ],

    'anthropic' => [
        'driver' => 'anthropic',
        'key' => env('ANTHROPIC_API_KEY'),
        'url' => env('ANTHROPIC_URL'),
    ],
],
```

当通过代理服务（例如 LiteLLM 或 Azure OpenAI 网关）路由请求或使用替代终结点时，这非常有用。

以下提供程序支持自定义基础 URL：OpenAI、Anthropic、Gemini、Groq、Cohere、DeepSeek、xAI、OpenRouter 和 TypeSafe。

<a name="openai-compatible-providers"></a>
### OpenAI 兼容提供商

如果您使用 OpenAI 兼容的 API，例如 LM Studio、vLLM、Together、Fireworks 或本地网关，您可以配置`openai-compatible`提供商。 `url`选项是必需的，而`key`选项是可选的，如果存在，将作为不记名令牌发送：

```php
'providers' => [
    'local' => [
        'driver' => 'openai-compatible',
        'url' => env('LOCAL_AI_URL'),
        'key' => env('LOCAL_AI_API_KEY'),
    ],
],
```

配置完成后，您可以像任何其他提供程序一样使用指定的提供程序：

```php
agent()->prompt('What is Laravel?', provider: 'local', model: 'local-model');
```

您还可以为提供程序配置默认文本模型，这样您就不需要显式传递模型：

```php
'local' => [
    'driver' => 'openai-compatible',
    'url' => env('LOCAL_AI_URL'),
    'key' => env('LOCAL_AI_API_KEY'),
    'models' => [
        'text' => [
            'default' => env('LOCAL_AI_MODEL'),
        ],
    ],
],
```

您可以通过在其配置中定义`headers`数组，将自定义 HTTP 标头添加到提供者的每个传出请求中。当端点需要除承载令牌之外的附加标识或身份验证标头时，这非常有用：

```php
'local' => [
    'driver' => 'openai-compatible',
    'url' => env('LOCAL_AI_URL'),
    'key' => env('LOCAL_AI_API_KEY'),
    'headers' => [
        'X-Tenant-Id' => env('LOCAL_AI_TENANT_ID'),
    ],
],
```

兼容 OpenAI 的提供程序支持文本生成、流式传输、工具、结构化输出、图像附件、嵌入、转录和分类。如果您的端点需要额外的请求正文字段，请使用[提供商选项](#provider-options)提供。

<a name="openai-compatible-embeddings"></a>
#### OpenAI 兼容嵌入

由于任意端点没有已知模型，因此您必须配置默认嵌入模型才能将`embeddings()`与 OpenAI 兼容的提供程序一起使用。您还可以配置固定尺寸值；如果省略，则发送请求时不带`dimensions`参数，并使用模型的原始尺寸。

```php
'local' => [
    'driver' => 'openai-compatible',
    'url' => env('LOCAL_AI_URL'),
    'key' => env('LOCAL_AI_API_KEY'),
    'models' => [
        'embeddings' => [
            'default' => 'text-embedding-qwen3-embedding-0.6b',
            'dimensions' => 1024, // optional
        ],
    ],
],
```

<a name="openai-compatible-transcriptions"></a>
#### OpenAI 兼容转录

同样，您必须配置默认转录模型才能将`Transcription`与 OpenAI 兼容的提供程序一起使用。音频将作为标准多部分请求上传到端点的`/audio/transcriptions`路由：

```php
'local' => [
    'driver' => 'openai-compatible',
    'url' => env('LOCAL_AI_URL'),
    'key' => env('LOCAL_AI_API_KEY'),
    'models' => [
        'transcription' => [
            'default' => 'whisper-1',
        ],
    ],
],
```

> [!NOTE]
> OpenAI 兼容和 Groq 提供商不支持二值化。使用这些提供者时调用`diarize`方法将会抛出异常。

<a name="openai-compatible-classification"></a>
#### OpenAI 兼容分类

如果您的端点实现了 OpenAI 的决策端点，您可以将[分类](#classification)与 OpenAI 兼容的提供商一起使用。 SDK向端点的`/decisions`路由发送问题并支持[图片附件](#classifying-images)。由于SDK不知道您的终端支持哪些模型，因此请配置默认的分类模型或将模型传递给`classify`方法：

```php
'local' => [
    'driver' => 'openai-compatible',
    'url' => env('LOCAL_AI_URL'),
    'key' => env('LOCAL_AI_API_KEY'),
    'models' => [
        'classification' => [
            'default' => env('LOCAL_AI_MODEL'),
        ],
    ],
],
```

<a name="on-demand-providers"></a>
### 按需提供商

有时，您可能需要使用应用程序配置文件中未定义的提供者凭据，例如为多租户应用程序的每个租户存储在数据库中的 API 密钥。您可以使用`Ai::build`方法从配置数组创建提供者。该数组应与应用程序的`config/ai.php`配置文件中的提供程序条目具有相同的结构：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Ai;

$response = (new SalesCoach)->prompt('Analyze this sales transcript...', provider: [
    Ai::build([
        'driver' => 'anthropic',
        'key' => $user->anthropic_key,
    ]),
]);
```

点播提供程序可以在任何接受提供程序的地方使用，包括[故障转移](#failover)列表以及生成图像、音频、转录和嵌入时。要为按需提供者指定模型，请在其配置中包含`models`数组：

```php
$response = (new SalesCoach)->prompt('Analyze this sales transcript...', provider: [
    Ai::build(['driver' => 'anthropic', 'key' => $user->anthropic_key]),
    Ai::build([
        'driver' => 'openai',
        'key' => $user->openai_key,
        'models' => ['text' => ['default' => 'gpt-6']],
    ]),
]);
```

当代理应始终使用按需提供程序时，您可以从代理的`provider`方法返回提供程序。由于使用代理时会重建提供程序，因此这种方法也适用于[排队](#queueing)代理：

```php
use Laravel\Ai\Ai;
use Laravel\Ai\Providers\Provider;

public function provider(): Provider
{
    return Ai::build($this->user->aiConfiguration());
}
```

> [!NOTE]
> 您应该在数组中传递按需提供程序，如上面的示例所示。如果您在其配置数组中为按需提供程序指定`name`，则该名称可能与内置提供程序或您的`config/ai.php`配置文件中定义的提供程序不匹配。

<a name="provider-support"></a>
### 提供商支持

AI SDK 支持各种提供商的功能。下表总结了每个功能可用的提供程序：

<div class="overflow-auto">

| 特点 | 供应商 |
|---|---|
| 文字 | OpenAI、OpenAI 兼容、Anthropic、Gemini、Azure、Bedrock、Groq、xAI、DeepSeek、Mistral、Ollama、OpenRouter、Cohere |
| 图片 | OpenAI、Gemini、xAI、Azure、Bedrock、OpenRouter |
| TTS | OpenAI、ElevenLabs、Gemini、Mistral、OpenRouter |
| STT | OpenAI、OpenAI 兼容、ElevenLabs、Groq、Mistral、Gemini、OpenRouter |
| 嵌入 | OpenAI、OpenAI 兼容、Gemini、Azure、Bedrock、Cohere、Mistral、Jina、VoyageAI、Ollama、OpenRouter |
| 重新排名 | Cohere、Jina、VoyageAI、Bedrock、OpenRouter |
| 分类 | OpenAI、OpenAI 兼容、Gemini、TypeSafe、OpenRouter |
| 文件 | OpenAI、Anthropic、Gemini、Azure、OpenRouter |

</div>

在代码中可以通过`Laravel\Ai\Enums\Lab`枚举指定提供商，省去直接填写字符串的步骤：

```php
use Laravel\Ai\Enums\Lab;

Lab::Anthropic;
Lab::OpenAI;
Lab::OpenAICompatible;
Lab::Gemini;
// ...
```

<a name="agents"></a>
## 代理商

代理是LaravelAI SDK 中与 AI 提供者交互的基本构建块。每个代理都是一个专用的PHP类，它封装了与大型语言模型交互所需的指令、对话上下文、工具和输出模式。将代理视为专业助理 - 销售教练、文档分析器、支持机器人 - 您只需配置一次即可在整个应用程序中根据需要进行提示。

您可以通过`make:agent` Artisan命令创建代理：

```shell
php artisan make:agent SalesCoach

php artisan make:agent SalesCoach --structured
```

在生成的代理类中，您可以定义系统提示/说明、消息上下文、可用工具和输出架构（如果适用）：

```php
<?php

namespace App\Ai\Agents;

use App\Ai\Tools\RetrievePreviousTranscripts;
use App\Models\History;
use App\Models\User;
use Illuminate\Contracts\JsonSchema\JsonSchema;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\Conversational;
use Laravel\Ai\Contracts\HasStructuredOutput;
use Laravel\Ai\Contracts\HasTools;
use Laravel\Ai\Messages\Message;
use Laravel\Ai\Promptable;
use Stringable;

class SalesCoach implements Agent, Conversational, HasTools, HasStructuredOutput
{
    use Promptable;

    public function __construct(public User $user) {}

    /**
     * Get the instructions that the agent should follow.
     */
    public function instructions(): Stringable|string
    {
        return 'You are a sales coach, analyzing transcripts and providing feedback and an overall sales strength score.';
    }

    /**
     * Get the list of messages comprising the conversation so far.
     */
    public function messages(): iterable
    {
        return History::where('user_id', $this->user->id)
            ->latest()
            ->limit(50)
            ->get()
            ->reverse()
            ->map(function ($message) {
                return new Message($message->role, $message->content);
            })->all();
    }

    /**
     * Get the tools available to the agent.
     *
     * @return Tool[]
     */
    public function tools(): iterable
    {
        return [
            new RetrievePreviousTranscripts,
        ];
    }

    /**
     * Get the agent's structured output schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'feedback' => $schema->string()->required(),
            'score' => $schema->integer()->min(1)->max(10)->required(),
        ];
    }
}
```

<a name="prompting"></a>
### 提示

要提示代理，首先使用`make`方法或标准实例化创建一个实例，然后调用`prompt`：

```php
$response = (new SalesCoach)
    ->prompt('Analyze this sales transcript...');

return (string) $response;
```

`make`方法从容器解析你的代理，允许自动依赖注入。您还可以将参数传递给代理的构造函数：

```php
$agent = SalesCoach::make(user: $user);
```

通过向`prompt`方法传递附加参数，您可以在提示时覆盖默认提供程序、模型或 HTTP 超时：

```php
$response = (new SalesCoach)->prompt(
    'Analyze this sales transcript...',
    provider: Lab::Anthropic,
    model: 'claude-sonnet-5',
    timeout: 120,
);
```

<a name="raw-http-responses"></a>
#### 原始 HTTP 响应

从文本生成代理返回的每个响应都会通过`raw`属性公开来自底层提供者 API 调用的原始 HTTP 响应。这使您可以访问不属于 AI SDK 通用响应一部分的特定于提供商的信息 - 速率限制标头、请求 ID 或其他确切的有效负载字段：

```php
$response = (new SalesCoach)->prompt('Analyze this sales transcript...');

$response->raw; // Illuminate\Http\Client\Response|null

$response->raw->header('X-RateLimit-Remaining-Requests');
$response->raw->json('id');
```

在工具调用循环中，每个步骤都会保留其自身请求的原始响应：

```php
foreach ($response->steps as $step) {
    $step->raw?->header('X-RateLimit-Remaining-Requests');
}
```

图像、转录、嵌入、重新排序、分类和文件响应暴露相同的`raw`属性。例如，您可以阅读 OpenRouter 报告的请求成本：

```php
use Laravel\Ai\Embeddings;

$response = Embeddings::for(['Hello world'])->generate(provider: 'openrouter');

$response->raw?->json('usage.cost');
```

> **注意：** 当流式传输响应时、使用 Bedrock 提供程序（通过 AWS SDK 而不是 HTTP 客户端执行其 API 调用）、完全由[缓存](#caching-embeddings)提供的嵌入、序列化响应以及模拟响应（除非通过`withRawResponse`明确提供）时，`raw`属性为`null`。

<a name="conversation-context"></a>
### 对话情境

如果您的代理实现了`Conversational`接口，您可以使用`messages`方法返回之前的对话上下文（如果适用）：

```php
/**
 * Get the list of messages comprising the conversation so far.
 */
public function messages(): iterable
{
    return $this->user->history()
        ->latest()
        ->limit(50)
        ->get()
        ->reverse()
        ->map(fn ($message) => new Message(
            $message->role, $message->content,
        ))->all();
}
```

如果您的代理没有实现`Conversational`接口，您可以使用`withMessages`方法来提供单次运行的会话历史记录，例如应用程序前端发布的历史记录：

```php
use Laravel\Ai\Messages\Message;

$response = (new SalesCoach)
    ->withMessages([
        new Message('user', 'Analyze this sales transcript...'),
        new Message('assistant', 'The rep never asked for the close.'),
    ])
    ->prompt('What should they say next time?');
```

实现`Conversational`接口的代理会加载自己的历史记录，因此结合这两种方法将抛出`LogicException`。

<a name="remembering-conversations"></a>
#### 记住对话

> **警告：** 在使用`RemembersConversations`trait之前，您应该使用`vendor:publish` Artisan命令发布并运行AI SDK迁移。这些迁移将创建必要的数据库表来存储对话。

如果您希望Laravel自动为您的座席存储和检索对话历史记录，您可以使用`RemembersConversations`trait。该特性提供了一种将会话消息持久保存到数据库的简单方法，无需手动实现`Conversational`接口：

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Concerns\RemembersConversations;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\Conversational;
use Laravel\Ai\Promptable;

class SalesCoach implements Agent, Conversational
{
    use Promptable, RemembersConversations;

    /**
     * Get the instructions that the agent should follow.
     */
    public function instructions(): string
    {
        return 'You are a sales coach...';
    }
}
```

使用`RemembersConversations`trait时，不要在代理类中手动定义`messages`方法。如果存在`messages`方法，它将优先于trait的实现，并且不会从数据库加载对话历史记录。

要为用户启动新对话，请在提示前调用`forUser`方法：

```php
$response = (new SalesCoach)->forUser($user)->prompt('Hello!');

$conversationId = $response->conversationId;
```

对话 ID 在响应中返回，并且可以存储以供将来参考。如果您想使用Eloquent检索用户的所有对话，您可以将`HasConversations`trait添加到您的用户模型中：

```php
<?php

namespace App\Models;

use Illuminate\Foundation\Auth\User as Authenticatable;
use Laravel\Ai\Concerns\HasConversations;

class User extends Authenticatable
{
    use HasConversations;
}
```

一旦trait被添加到你的模型中，你就可以通过`conversations`关系检索和查询用户的对话：

```php
$conversations = $user->conversations()
    ->latest('updated_at')
    ->paginate(20);
```

要继续现有的对话，请使用`continue`方法：

```php
$response = (new SalesCoach)
    ->continue($conversationId, as: $user)
    ->prompt('Tell me more about that.');
```

`continueOrStart`方法可以用来继续给定的对话，或者如果给定的ID是`null`则开始一个新的对话：

```php
$response = (new SalesCoach)
    ->continueOrStart($conversationId, as: $user)
    ->prompt('Hello!');
```

当使用`RemembersConversations`trait时，系统会在提示时自动加载之前的消息并将其包含在对话上下文中。每次交互后都会自动存储新消息（用户和助理）。每个响应还包含对话的 ID 和存储的消息：

```php
$response->conversationId;
$response->userMessageId;
$response->assistantMessageId;
```

<a name="conversation-participants"></a>
#### 对话参与者

尽管用户是最常见的对话参与者，但对话可能属于任何Eloquent模型。使用`forParticipant`方法开始另一种类型模型的对话：

```php
$response = (new SalesCoach)
    ->forParticipant($team)
    ->prompt('Review our latest sales results.');
```

参与者的变形类和主键与对话一起存储。因此，具有相同主键的不同类型的模型，例如`User`ID`1`和`Team`ID`1`，具有不同的对话历史。 `forUser`方法是`forParticipant`方法的别名。

您可以使用`continueLastConversation`方法继续参与者最近与座席的对话。对话的范围仅限于代理，因此只有代理参与的对话才会继续：

```php
$response = (new SalesCoach)
    ->continueLastConversation($team)
    ->prompt('Tell me more about that.');
```

当继续特定对话时，将参与者传递给`continue`方法：

```php
$response = (new SalesCoach)
    ->continue($conversationId, as: $team)
    ->prompt('Tell me more about that.');
```

`HasConversations`trait可以添加到参与对话的任何Eloquent模型中。由此产生的`conversations`关系是一种多态关系，其范围仅限于该模型的类型和主键。您还可以通过逆关系访问拥有对话的参与者：

```php
$conversations = $team->conversations;

$participant = $conversation->participant;
```

如果您的应用程序使用多个参与者模型类型，您应该考虑定义一个[Eloquent 变形贴图](/docs/{{version}}/eloquent-relationships#custom-polymorphic-types)，以便存储的参与者类型不会与您的模型类名称耦合。

> [!WARNING]
> `continue`和`continueOrStart`方法不验证给定参与者是否拥有对话。您的应用程序应在继续对话之前授予对对话的访问权限。

<a name="inspecting-stored-conversations"></a>
#### 检查存储的对话

向用户显示对话时，您通常需要消息 ID、时间戳和工具调用等详细信息。您可以从服务容器解析会话存储以读取存储的消息，而无需直接查询 AI SDK 的表：

```php
use Laravel\Ai\Contracts\ConversationStore;

$store = app(ConversationStore::class);
```

消息首先使用游标对最新的进行分页，并以`StoredMessage`实例返回，其中包含每条消息的 ID、时间戳、用法、元数据和附件：

```php
$messages = $store->paginateConversationMessages($conversationId, perPage: 25);

foreach ($messages as $message) {
    $message->id;
    $message->role;
    $message->content;
    $message->createdAt;
    $message->usage;
    $message->status;
}
```

每个回合由用户提示和助手的回复组成，并存储为步骤列表。步骤是对提供者的单个请求，因此模型调用工具的一轮将包含多个步骤。每个工具结果都记录在生成它的工具调用中。 `toolCalls`、`providerToolCalls`、`toolResults`方法将这些步骤按顺序展平，因此您不需要自己遍历它们：

```php
$message->steps;

$message->toolCalls();
$message->providerToolCalls();
$message->toolResults();
```

工具调用一旦执行就会包含`result`。包含`approval_reason`但不包含`result`的工具调用仍在等待[工具批准](#human-tool-approval)。

`status`属性包含一个`Laravel\Ai\Enums\MessageStatus`实例。中途失败的转弯连同其已完成的步骤一起存储为`Failed`，因此在失败之前运行的工具调用仍保留在历史记录中。当对话继续时，任何没有记录结果的工具调用都会被发送到标记为中断的模型，因为Laravel无法确定它是否运行。

在通过应用程序前端提供的 ID 继续对话之前，您应该验证是否为给定参与者存储了对话：

```php
abort_unless($store->conversationBelongsTo(
    $conversationId, $user->getMorphClass(), $user->getKey()
), 403);
```

如果最近的回合暂停等待[工具批准](#human-tool-approval)，您可以在页面重新加载后渲染其挂起的工具调用，而无需恢复运行：

```php
foreach ($store->pendingApprovalsFor($conversationId) as $approval) {
    // $approval->id, $approval->tool, $approval->arguments, $approval->reason...
}
```

这些方法由`PaginatesConversations`、`VerifiesConversationOwnership`和`ResolvesPendingApprovals`契约定义。包含的数据库存储实现了所有这三个功能，而自定义存储可以仅实现它需要的契约。

<a name="structured-output"></a>
### 结构化输出

如果您希望代理返回结构化输出，请实现`HasStructuredOutput`接口，这要求您的代理定义`schema`方法：

```php
<?php

namespace App\Ai\Agents;

use Illuminate\Contracts\JsonSchema\JsonSchema;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasStructuredOutput;
use Laravel\Ai\Promptable;

class SalesCoach implements Agent, HasStructuredOutput
{
    use Promptable;

    // ...

    /**
     * Get the agent's structured output schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'score' => $schema->integer()->required(),
        ];
    }
}
```

当提示代理返回结构化输出时，可以像数组一样访问返回的`StructuredAgentResponse`：

```php
$response = (new SalesCoach)->prompt('Analyze this sales transcript...');

return $response['score'];
```

<a name="structured-output-nested-objects"></a>
#### 嵌套对象

要定义嵌套结构化输出，请使用带有闭包的`object`方法：

```php
<?php

namespace App\Ai\Agents;

use Illuminate\Contracts\JsonSchema\JsonSchema;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasStructuredOutput;
use Laravel\Ai\Promptable;

class SalesCoach implements Agent, HasStructuredOutput
{
    use Promptable;

    // ...

    /**
     * Get the agent's structured output schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'score' => $schema->integer()->required(),
            'metadata' => $schema->object(fn ($schema) => [
                'confidence' => $schema->string()->enum(['low', 'medium', 'high'])->required(),
                'language' => $schema->string()->required(),
            ])->required(),
        ];
    }
}
```

<a name="structured-output-arrays-of-objects"></a>
#### 对象数组

如果您的代理应返回结构化项目列表，请结合`array`和`object`方法：

```php
public function schema(JsonSchema $schema): array
{
    return [
        'feedback' => $schema->array()
            ->items(
                $schema->object(fn ($schema) => [
                    'comment' => $schema->string()->required(),
                    'score' => $schema->integer()->required(),
                ])
            )
            ->required(),
    ];
}
```

如果一个值可能匹配多个模式之一，则使用`anyOf`方法：

```php
public function schema(JsonSchema $schema): array
{
    return [
        'content' => $schema->anyOf([
            $schema->object(fn ($schema) => [
                'type' => $schema->string()->enum(['article'])->required(),
                'title' => $schema->string()->required(),
            ]),
            $schema->object(fn ($schema) => [
                'type' => $schema->string()->enum(['image'])->required(),
                'url' => $schema->string()->required(),
            ]),
        ])->required(),
    ];
}
```

<a name="attachments"></a>
### 附件

提示时，您还可以传递带有提示的附件，以允许模型检查图像和文档：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Files;

$response = (new SalesCoach)->prompt(
    'Analyze the attached sales transcript...',
    attachments: [
        Files\Document::fromStorage('transcript.pdf'), // Attach a document from a filesystem disk...
        Files\Document::fromPath('/home/laravel/transcript.md'), // Attach a document from a local path...
        $request->file('transcript'), // Attach an uploaded file...
    ]
);
```

同样，`Laravel\Ai\Files\Image`类可用于将图像附加到提示中：

```php
use App\Ai\Agents\ImageAnalyzer;
use Laravel\Ai\Files;

$response = (new ImageAnalyzer)->prompt(
    'What is in this image?',
    attachments: [
        Files\Image::fromStorage('photo.jpg'), // Attach an image from a filesystem disk...
        Files\Image::fromPath('/home/laravel/photo.jpg'), // Attach an image from a local path...
        $request->file('photo'), // Attach an uploaded file...
    ]
);
```

<a name="streaming"></a>
### 流媒体

您可以通过调用`stream`方法来流式传输代理的响应。返回的`StreamableAgentResponse`可能是从自动发送流式响应（SSE）给客户端的路由返回的：

```php
use App\Ai\Agents\SalesCoach;

Route::get('/coach', function () {
    return (new SalesCoach)->stream('Analyze this sales transcript...');
});
```

`then`方法可用于提供一个闭包，当整个响应流式传输到客户端时将调用该闭包：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Responses\StreamedAgentResponse;

Route::get('/coach', function () {
    return (new SalesCoach)
        ->stream('Analyze this sales transcript...')
        ->then(function (StreamedAgentResponse $response) {
            // $response->text, $response->events, $response->usage...
        });
});
```

或者，您可以手动迭代流式事件：

```php
$stream = (new SalesCoach)->stream('Analyze this sales transcript...');

foreach ($stream as $event) {
    // ...
}
```

该响应还包含模型的推理及其引用的任何来源。当使用`RemembersConversations`trait时，两者都与辅助消息一起存储：

```php
use Laravel\Ai\Responses\StreamedAgentResponse;

(new SalesCoach)
    ->stream('Analyze this sales transcript...')
    ->then(function (StreamedAgentResponse $response) {
        $response->reasoning; // '' unless the model returned reasoning text...
        $response->meta->citations;
    });
```

推理也可用于`prompt`方法返回的响应。

<a name="streaming-using-the-vercel-ai-sdk-protocol"></a>
<a name="stream-protocols"></a>
#### 流协议

默认情况下，流式响应使用 AI SDK 自己的事件格式。但是，您可以使用前端流协议，该协议允许您将代理与现有的聊天界面配对，而不是构建自己的聊天界面。

您可以通过在可流响应上调用`usingVercelDataProtocol`方法来使用[Vercel AI SDK 流协议](https://ai-sdk.dev/docs/ai-sdk-ui/stream-protocol)来流式传输事件：

```php
use App\Ai\Agents\SalesCoach;

Route::get('/coach', function () {
    return (new SalesCoach)
        ->stream('Analyze this sales transcript...')
        ->usingVercelDataProtocol();
});
```

如果应用程序的前端分配了自己的消息 ID，则可以传递消息 ID：

```php
->usingVercelDataProtocol($request->string('messageId'));
```

或者，可以使用`usingAgentUserInteractionProtocol`方法来使用[代理用户交互 (AG-UI) 协议](https://docs.ag-ui.com)进行流式传输：

```php
Route::post('/coach', function (Request $request) {
    return (new SalesCoach)
        ->forUser($request->user())
        ->stream($request->string('prompt'))
        ->usingAgentUserInteractionProtocol();
});
```

`threadId`和`runId`参数是可选的，默认为会话 ID 和调用 ID：

```php
->usingAgentUserInteractionProtocol(
    threadId: $request->input('threadId'),
    runId: $request->input('runId'),
);
```

如果要使用AI SDK未实现的协议，可以将自己的`Laravel\Ai\Streaming\Protocols\StreamProtocol`实现传递给`usingProtocol`方法：

```php
use App\Ai\Protocols\CustomProtocol;

return (new SalesCoach)
    ->stream('Analyze this sales transcript...')
    ->usingProtocol(new CustomProtocol);
```

<a name="chat-requests"></a>
<a name="frontend-integration"></a>
#### 前端集成

使用 Vercel 的`useChat`或 CopilotKit 等库构建的聊天界面已经呈现消息、工具调用和批准提示，因此您的应用程序只需要处理它们发送的请求。每个请求都包含对话历史记录、最新的用户消息以及任何工具批准响应。

`Vercel::chat`和`AgentUserInteraction::chat`方法将此类请求转换为可以直接传递给代理的`stream`方法的对象：

```php
use Laravel\Ai\Vercel\Vercel;

Route::post('/chat', function (Request $request) {
    $chat = Vercel::chat($request);

    return (new SupportAgent)
        ->withMessages($chat->history())
        ->stream($chat)
        ->usingProtocol($chat->protocol());
});
```

如果请求包含[批准决定](#human-tool-approval)，代理将恢复使用这些决策。否则，系统会向代理提示请求的最新用户消息和附件。 `protocol`方法返回客户端使用的协议。

> [!NOTE]
> 实现`Conversational`接口的代理会加载自己的历史记录，因此`withMessages`方法可以省略。

除了请求的线程和运行 ID 之外，`AgentUserInteraction::chat`方法为 AG-UI 客户端提供相同的 API：

```php
use Laravel\Ai\AgentUserInteraction\AgentUserInteraction;

$chat = AgentUserInteraction::chat($request);

$chat->threadId();
$chat->runId();
```

您还可以将存储的消息转换回客户端期望的格式，从而允许客户端显示之前的对话，例如在页面重新加载后：

```php
$messages = $conversation->messages()->oldest()->get();

return ['messages' => Vercel::toUiMessages($messages)];
```

除了返回任何待批准中断之外，`AgentUserInteraction::toClientState`方法对 AG-UI 客户端执行相同的转换：

```php
return AgentUserInteraction::toClientState($messages);
```

<a name="broadcasting"></a>
### 事件广播

您可以通过几种不同的方式广播流式事件。首先，您可以简单地对流式事件调用`broadcast`或`broadcastNow`方法：

```php
use App\Ai\Agents\SalesCoach;
use Illuminate\Broadcasting\Channel;

$stream = (new SalesCoach)->stream('Analyze this sales transcript...');

foreach ($stream as $event) {
    $event->broadcast(new Channel('channel-name'));
}
```

或者，您可以调用代理的`broadcastOnQueue`方法将代理操作排队并广播可用的流事件：

```php
(new SalesCoach)->broadcastOnQueue(
    'Analyze this sales transcript...',
    new Channel('channel-name'),
);
```

每个事件按照其类型进行广播，例如`stream_start`、`text_delta`、`tool_call`、`tool_result`和`stream_end`。提供者返回的错误总是以`error`的形式广播，并且提供者自己的错误代码可以在有效负载的`type`键中找到。当排队广播失败时，会广播`stream_failed`事件，以便您的前端可以停止等待响应。由于这些是[自定义广播名称](/docs/{{version}}/broadcasting#broadcast-name)，所以当[使用LaravelEcho 聆听](/docs/{{version}}/broadcasting#listening-for-events)时你应该在它们前面加上`.`：

```js
Echo.channel('channel-name')
    .listen('.text_delta', (event) => {
        // event.delta...
    })
    .listen('.error', (event) => {
        // event.type, event.message...
    })
    .listen('.stream_failed', (event) => {
        // ...
    });
```

<a name="skipping-oversized-events"></a>
#### 跳过大型事件

一些广播平台将 WebSocket 消息限制为 10KB 左右。数据密集型流事件（例如大型工具结果）可能会超出此限制并导致广播失败。您可以使用`WithoutBroadcasting`属性从广播中排除特定事件类型：

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Attributes\WithoutBroadcasting;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasTools;
use Laravel\Ai\Promptable;
use Laravel\Ai\Streaming\Events\ToolCall;
use Laravel\Ai\Streaming\Events\ToolResult;

#[WithoutBroadcasting(ToolCall::class, ToolResult::class)]
class SearchAgent implements Agent, HasTools
{
    use Promptable;

    // ...
}
```

排除的事件永远不会广播，但它们仍然保留到`agent_conversation_messages`表，因此您的前端可以在流完成后加载完整的工具数据。这适用于排队（`broadcastOnQueue`）和同步（`broadcast`/`broadcastNow`）广播。

<a name="queueing"></a>
### 排队

使用代理的`queue`方法，您可以提示代理，但允许它在后台处理响应，使您的应用程序感觉快速且响应迅速。 `then`和`catch`方法可用于注册当响应可用或发生异常时将调用的闭包：

```php
use Illuminate\Http\Request;
use Laravel\Ai\Responses\AgentResponse;
use Throwable;

Route::post('/coach', function (Request $request) {
    (new SalesCoach)
        ->queue($request->input('transcript'))
        ->then(function (AgentResponse $response) {
            // ...
        })
        ->catch(function (Throwable $e) {
            // ...
        });

    return back();
});
```

<a name="tools"></a>
### 工具

工具可用于为代理提供额外的功能，让他们在响应提示时可以使用这些功能。可以使用`make:tool` Artisan命令创建工具：

```shell
php artisan make:tool RandomNumberGenerator
```

生成的工具将被放置在您的应用程序的`app/Ai/Tools`目录中。每个工具都包含一个`handle`方法，代理在需要使用该工具时将调用该方法：

```php
<?php

namespace App\Ai\Tools;

use Illuminate\Contracts\JsonSchema\JsonSchema;
use Laravel\Ai\Contracts\Tool;
use Laravel\Ai\Tools\Request;
use Stringable;

class RandomNumberGenerator implements Tool
{
    /**
     * Get the description of the tool's purpose.
     */
    public function description(): Stringable|string
    {
        return 'This tool may be used to generate cryptographically secure random numbers.';
    }

    /**
     * Execute the tool.
     */
    public function handle(Request $request): Stringable|string
    {
        return (string) random_int($request['min'], $request['max']);
    }

    /**
     * Get the tool's schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'min' => $schema->integer()->min(0)->required(),
            'max' => $schema->integer()->required(),
        ];
    }
}
```

一旦你定义了你的工具，你可以从任何代理的`tools`方法返回它：

```php
use App\Ai\Tools\RandomNumberGenerator;

/**
 * Get the tools available to the agent.
 *
 * @return Tool[]
 */
public function tools(): iterable
{
    return [
        new RandomNumberGenerator,
    ];
}
```

<a name="runtime-tool-overrides"></a>
#### 运行时工具覆盖

`withTools`方法可用于替换代理实例声明的工具。这对于每个租户或功能标记的工具集很有用：

```php
$response = (new SupportAgent)
    ->withTools([new LookupOrder])
    ->prompt('Where is order 12345?');
```

您还可以传递一个闭包，它接收代理声明的工具，允许您附加或过滤它们：

```php
$response = (new SupportAgent)
    ->withTools(fn (array $tools) => [...$tools, new LookupOrder])
    ->prompt('Where is order 12345?');
```

<a name="validating-tool-arguments"></a>
#### 验证工具参数

尽管您的工具的架构限制了模型可能提供的参数，但您可以使用请求的`validate`方法验证传入的参数：

```php
public function handle(Request $request): Stringable|string
{
    $validated = $request->validate([
        'city' => 'required|string',
        'days' => 'required|integer|max:7',
    ]);

    return $this->forecast($validated['city'], $validated['days']);
}
```

当验证失败时，验证消息将作为工具的结果返回到模型，从而允许模型更正参数并再次调用该工具。

<a name="repairing-tool-calls"></a>
#### 修复工具调用

使用`RepairToolCalls`属性可以让代理在模型调用未知的本地工具时恢复。 Laravel将失败的调用返回给模型，并提供可用本地工具的名称，使其能够纠正调用：

```php
use Laravel\Ai\Attributes\RepairToolCalls;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasTools;
use Laravel\Ai\Promptable;

#[RepairToolCalls]
class SupportAgent implements Agent, HasTools
{
    use Promptable;

    // ...
}
```

当Laravel自动得出最大步数时，该属性为修复后的呼叫增加一步。明确的`MaxSteps`限制不变。

<a name="handling-tool-failures"></a>
#### 处理工具故障

当工具引发异常时，代理的运行将继续。异常会报告给应用程序的异常处理函数，调度`ToolFailed` [事件](#events)，并且模型接收失败作为工具的结果，允许它解释出了什么问题或尝试其他方法。例如，如果工具抛出异常并显示消息“订单 1234 无法再退款。”，模型会收到：

```text
The tool call failed: Order 1234 can no longer be refunded.
```

失败的结果可通过响应的`toolResults`获得，流式响应将其作为失败的`tool_result`事件发出。 [分代理](#sub-agents)用作工具时的处理方式与投掷时相同。

<a name="similarity-search"></a>
#### 相似性搜索

`SimilaritySearch`工具允许代理使用数据库中存储的向量嵌入来搜索与给定查询类似的文档。当您想要授予代理访问应用程序数据的权限时，这对于检索增强生成 (RAG) 非常有用。

创建相似性搜索工具的最简单方法是使用`usingModel`方法和具有向量嵌入的Eloquent模型：

```php
use App\Models\Document;
use Laravel\Ai\Tools\SimilaritySearch;

public function tools(): iterable
{
    return [
        SimilaritySearch::usingModel(Document::class, 'embedding'),
    ];
}
```

第一个参数是Eloquent模型类，第二个参数是包含向量嵌入的列。

您还可以提供`0.0`和`1.0`之间的最小相似度阈值以及一个闭包来自定义查询：

```php
SimilaritySearch::usingModel(
    model: Document::class,
    column: 'embedding',
    minSimilarity: 0.7,
    limit: 10,
    query: fn ($query) => $query->where('published', true),
),
```

为了获得更多控制，您可以创建一个具有返回搜索结果的自定义闭包的相似性搜索工具：

```php
use App\Models\Document;
use Laravel\Ai\Tools\SimilaritySearch;

public function tools(): iterable
{
    return [
        new SimilaritySearch(using: function (string $query) {
            return Document::query()
                ->where('user_id', $this->user->id)
                ->whereVectorSimilarTo('embedding', $query)
                ->limit(10)
                ->get();
        }),
    ];
}
```

您可以使用`withDescription`方法自定义工具的描述：

```php
SimilaritySearch::usingModel(Document::class, 'embedding')
    ->withDescription('Search the knowledge base for relevant articles.'),
```

<a name="deferred-tool-loading"></a>
### 延迟工具加载

默认情况下，代理公开的每个工具都会随每个请求发送给提供者。当代理提供大量工具时，这会消耗代币，并可能降低模型工具选择的准确性。将`ToolSearch`提供程序工具与 OpenAI、Azure 或 Anthropic 结合使用，您可以推迟工具定义，以便提供程序仅在需要时加载它们：

```php
use App\Ai\Tools\RefundOrder;
use App\Ai\Tools\SearchInvoices;
use App\Ai\Tools\Weather;
use Laravel\Ai\Providers\Tools\ToolSearch;

public function tools(): iterable
{
    return [
        new Weather,
        new ToolSearch(tools: [
            new SearchInvoices,
            new RefundOrder,
        ]),
    ];
}
```

打包的工具不需要任何修改。当它们与提示相关时，提供程序将搜索并加载它们，之后代理可以像任何其他工具一样调用它们。

当使用 Anthropic 时，`strategy`参数可用于确定提供者应如何搜索延迟工具。支持的策略有`regex`（默认）和`bm25`：

```php
new ToolSearch(tools: [new SearchInvoices], strategy: 'bm25'),
```

使用 Anthropic 时，可以使用`withProviderOptions`方法将其他特定于提供商的选项传递给搜索工具：

```php
(new ToolSearch(tools: [new SearchInvoices]))
    ->withProviderOptions(['cache_control' => ['type' => 'ephemeral']]),
```

> [!WARNING]
> 不支持工具搜索的提供者将抛出异常，而不是默默地丢弃延迟的工具。另外，Anthropic 要求在`ToolSearch`包装器之外至少提供一种工具。

<a name="file-storage-tools"></a>
### 文件存储工具

`FileStorage`工具工厂允许您授予代理访问Laravel [文件系统盘](/docs/{{version}}/filesystem)的权限。 `all`方法返回允许代理在给定磁盘上列出、读取、检查、生成 URL、写入、删除、复制和移动文件的工具：

```php
use Laravel\Ai\Tools\FileStorage;

public function tools(): iterable
{
    return FileStorage::all('local');
}
```

如果您的代理只能检查文件，请使用`readOnly`方法：

```php
return FileStorage::readOnly('local');
```

这些方法返回`Illuminate\Support\Collection`，允许您进一步过滤提供给代理的工具：

```php
use Laravel\Ai\Tools\Filesystem\DeleteFile;

return FileStorage::all('s3')
    ->reject(fn ($tool) => $tool instanceof DeleteFile);
```

<a name="mcp-tools"></a>
### MCP 工具

如果您的应用程序使用[Laravel MCP](/docs/{{version}}/mcp)，您可以向您的代理提供由[模型上下文协议](https://modelcontextprotocol.io)服务器公开的工具。使用[Laravel MCP客户端](/docs/{{version}}/mcp#client)，您可以连接到远程或本地MCP服务器并将其工具直接传递给您的代理。

> [!NOTE]
> MCP 工具需要在您的应用程序中安装[Laravel MCP](/docs/{{version}}/mcp)包。

因为 MCP 客户端的`tools`方法返回一个集合，所以使用`...`运算符将其传播到代理的`tools`数组中：

```php
use App\Ai\Tools\RandomNumberGenerator;
use Laravel\Mcp\Client;

/**
 * Get the tools available to the agent.
 *
 * @return Tool[]
 */
public function tools(): iterable
{
    return [
        ...Client::web('https://mcp.example.com')
            ->withToken($token)
            ->tools(),

        new RandomNumberGenerator,
    ];
}
```

AI SDK 自动包装每个 MCP 工具，以便代理可以像调用任何其他工具一样调用它。您也可以使用[命名 MCP 客户端](/docs/{{version}}/mcp#named-clients)：

```php
use Laravel\Mcp\Facades\Mcp;

public function tools(): iterable
{
    return [
        ...Mcp::client('github')->tools(),
    ];
}
```

或者连接到[本地MCP服务器](/docs/{{version}}/mcp#client-connecting)：

```php
use Laravel\Mcp\Client;

public function tools(): iterable
{
    return [
        ...Client::local('php', ['artisan', 'mcp:start'])->tools(),
    ];
}
```

有关创建和验证 MCP 客户端（包括不记名令牌和 OAuth）的更多信息，请参阅[MCP 客户端文档](/docs/{{version}}/mcp#client)。

<a name="skills"></a>
### 技能

[代理技巧](https://agentskills.io)是指导代理和支持文件的文件夹，指导代理如何执行特定任务。由于技能遵循开放标准，因此应用程序的代理和用于构建应用程序的编码代理之间可以共享相同的技能。

每个技能都是应用程序的`resources/skills`目录中的一个目录，其中包含一个`SKILL.md`文件。该目录中的任何其他文件（例如参考文档）都与该技能捆绑在一起：

```text
resources/skills/
└── refund-policy/
    ├── SKILL.md
    └── references/EDGE-CASES.md
```

`SKILL.md`文件以 YAML frontmatter 开头，其中包含技能的`name`和何时应使用技能的`description`，后面是技能的说明：

```markdown
---
name: refund-policy
description: Use when a customer asks for a refund or disputes a charge.
---

# Refund Policy

Customers may request a full refund within 30 days of purchase...
```

如果省略`name`，则使用技能目录名。没有`description`的技能将被忽略。

要让代理访问您的技能，请实现`HasSkills`接口并从`skills`方法返回您的技能来源：

```php
use Laravel\Ai\Contracts\HasSkills;
use Laravel\Ai\Skills\Skill;

class SupportAgent implements Agent, HasSkills
{
    use Promptable;

    public function skills(): iterable
    {
        return [
            resource_path('skills'),
            base_path('.agents/skills'),
            new Skill('house-style', 'Use when you write copy for a customer.', view('skills.house-style')),
            fn () => $this->user->team->skills->map(
                fn ($skill) => new Skill($skill->name, $skill->description, $skill->instructions)
            ),
        ];
    }
}
```

源可以是目录、`Skill`实例或返回技能的闭包，只有在代理需要它们时才会调用它们。当两个技能共享名称时，首先列出的来源优先。

代理收到一个`LoadSkill`工具，其中列出了每个技能的名称和描述，仅在提示需要时加载技能的完整说明和捆绑的文本文件。不返回二进制文件和大于 256 KB 的文件。

<a name="provider-tools"></a>
### 提供商工具

提供商工具是人工智能提供商本地实现的特殊工具，提供网页搜索、URL 获取和文件搜索等功能。与常规工具不同，提供程序工具由提供程序本身而不是您的应用程序执行。

提供者工具可以通过您的代理的`tools`方法返回。

<a name="web-search"></a>
#### 网页搜索

`WebSearch`提供商工具允许代理在网络上搜索实时信息。这对于回答有关当前事件、最近数据或自模型训练截止以来可能发生变化的主题的问题非常有用。

**支持的提供商：** Anthropic、OpenAI、Azure、Gemini、xAI、Groq、OpenRouter

```php
use Laravel\Ai\Providers\Tools\WebSearch;

public function tools(): iterable
{
    return [
        new WebSearch,
    ];
}
```

您可以配置网络搜索工具来限制搜索数量或将结果限制为特定域：

```php
(new WebSearch)->max(5)->allow(['laravel.com', 'php.net']),
```

要根据用户位置细化搜索结果，请使用`location`方法：

```php
(new WebSearch)->location(
    city: 'New York',
    region: 'NY',
    country: 'US'
);
```

> [!NOTE]
> Groq 仅在其 GPT-OSS 模型上支持网页搜索，并忽略`max`、`allow`、`location`方法。

<a name="web-fetch"></a>
#### 网页抓取

`WebFetch`提供者工具允许代理获取和读取网页内容。当您需要代理分析特定 URL 或从已知网页检索详细信息时，这非常有用。

**支持的提供商：** Anthropic、Gemini、OpenRouter

```php
use Laravel\Ai\Providers\Tools\WebFetch;

public function tools(): iterable
{
    return [
        new WebFetch,
    ];
}
```

您可以配置网络获取工具来限制获取数量或限制到特定域：

```php
(new WebFetch)->max(3)->allow(['docs.laravel.com']),
```

<a name="file-search"></a>
#### 文件搜索

`FileSearch`提供商工具允许代理搜索[矢量存储后端](#vector-stores)中存储的[文件](#files)。这允许代理搜索您上传的文档以获取相关信息，从而实现检索增强生成 (RAG)。

**支持的提供商：** OpenAI、Azure、Gemini、xAI

```php
use Laravel\Ai\Providers\Tools\FileSearch;

public function tools(): iterable
{
    return [
        new FileSearch(stores: ['store_id']),
    ];
}
```

您可以提供多个向量存储后端 ID 来跨多个存储后端进行搜索：

```php
new FileSearch(stores: ['store_1', 'store_2']);
```

如果您的文件有[元数据](#adding-files-to-stores)，您可以通过提供`where`参数来过滤搜索结果。对于简单的相等过滤器，传递一个数组：

```php
new FileSearch(stores: ['store_id'], where: [
    'author' => 'Taylor Otwell',
    'year' => 2026,
]);
```

对于更复杂的过滤器，您可以传递一个接收`FileSearchQuery`实例的闭包：

```php
use Laravel\Ai\Providers\Tools\FileSearchQuery;

new FileSearch(stores: ['store_id'], where: fn (FileSearchQuery $query) =>
    $query->where('author', 'Taylor Otwell')
        ->whereNot('status', 'draft')
        ->whereIn('category', ['news', 'updates'])
);
```

<a name="code-execution"></a>
#### 代码执行

`CodeExecution`提供商工具允许代理在人工智能提供商托管的沙箱中运行代码。这对于执行计算和分析数据很有用。

**支持的提供商：** Anthropic、OpenAI、Azure、Gemini、xAI、Groq

```php
use Laravel\Ai\Providers\Tools\CodeExecution;

public function tools(): iterable
{
    return [new CodeExecution];
}
```

当使用 OpenAI 或 Azure 时，您可以通过提供者选项将[存储的文件](#files)设置为可供沙箱使用：

```php
(new CodeExecution)->withProviderOptions([
    'container' => ['type' => 'auto', 'file_ids' => ['file_123']],
]);
```

> [!NOTE]
> Groq 仅支持在其 GPT-OSS 模型上执行代码。

<a name="sub-agents"></a>
### 子代理

代理也可以从另一个代理的`tools`方法返回。当代理作为工具返回时，父代理可以将特定任务委托给子代理，并在回答原始提示时使用子代理的响应。当通用代理需要访问具有自己的指令、工具、模型配置或提供者首选项的专用代理时，这非常有用。

例如，客户支持代理可以将退款资格问题委托给专门的退款代理：

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasTools;
use Laravel\Ai\Promptable;

class CustomerSupportAgent implements Agent, HasTools
{
    use Promptable;

    /**
     * Get the instructions that the agent should follow.
     */
    public function instructions(): string
    {
        return 'You help customers with account, order, and billing questions. Delegate refund policy questions to the refunds specialist.';
    }

    /**
     * Get the tools available to the agent.
     *
     * @return Tool[]
     */
    public function tools(): iterable
    {
        return [
            new RefundsAgent,
        ];
    }
}
```

要自定义子代理如何向父代理公开，请在子代理上实现`CanActAsTool`接口并定义面向工具的名称和描述：

```php
use Laravel\Ai\Attributes\Provider;
use Laravel\Ai\Contracts\CanActAsTool;
use Laravel\Ai\Enums\Lab;

#[Provider(Lab::Anthropic)]
class RefundsAgent implements Agent, CanActAsTool, HasTools
{
    /**
     * Get the agent's tool name.
     */
    public function name(): string
    {
        return 'refunds_specialist';
    }

    /**
     * Get the agent's tool description.
     */
    public function description(): string
    {
        return 'Determine whether an order is eligible for a refund and explain the next step.';
    }

    // ...
}
```

如果子代理没有实现`CanActAsTool`，Laravel将使用代理的类基名作为工具名称和通用描述，要求父代理传递清晰的、独立的任务描述。每个子代理调用都是独立运行的，并且不会接收父代理的对话历史记录。

> [!WARNING]
> 子代理目前不支持需要[人类的认可](#human-tool-approval)的工具。如果子代理的工具需要批准，子代理就会暂停。但是，父代理会收到正常的工具结果并继续运行，而不通知您的应用程序待批准。注册需要顶级代理批准的工具。

当父代理为[流媒体](#streaming)时，其子代理也会进行流式传输，除非它们产生[结构化输出](#structured-output)。对于流式子代理，父代理会发出初步的`ToolResult`事件，其中包含子代理迄今为止生成的文本。工具调用的最终结果遵循这些事件，因此您在手动迭代事件时可以跳过初步事件：

```php
use Laravel\Ai\Streaming\Events\ToolResult;

foreach ($stream as $event) {
    if ($event instanceof ToolResult && $event->preliminary) {
        continue;
    }

    // ...
}
```

`text`、`usage`、`toolResults`等响应值忽略初步事件。 [Vercel协议](#stream-protocols)将它们渲染为原生流工具输出，因此`useChat`无需任何自定义代码即可显示进度，而 AG-UI 协议将它们报告为事件快照。子代理的最终文本成为工具调用的结果，可以通过完成的响应的`toolResults`获得。完成的响应的`text`、`reasoning`、`citations`和`usage`仅包含父代理自己的输出。要跟踪子代理的使用情况，您可以监听`AgentStreamed` [事件](#events)并将事件的`prompt->parentInvocationId`与父响应的`invocationId`进行比较。

<a name="middleware"></a>
### 中间件

代理支持中间件，允许您在将每个生成步骤发送到提供者之前拦截和修改每个生成步骤。中间件每个步骤调用一次，因此需要三个步骤的运行将调用它三次。可以使用`make:agent-middleware` Artisan命令创建中间件：

```shell
php artisan make:agent-middleware LogPrompts
```

生成的中间件将放置在您应用程序的`app/Ai/Middleware`目录下。要将中间件添加到代理，请实现`HasMiddleware`接口并定义`middleware`返回中间件类数组的方法：

```php
<?php

namespace App\Ai\Agents;

use App\Ai\Middleware\LogPrompts;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasMiddleware;
use Laravel\Ai\Promptable;

class SalesCoach implements Agent, HasMiddleware
{
    use Promptable;

    // ...

    /**
     * Get the agent's middleware.
     */
    public function middleware(): array
    {
        return [
            new LogPrompts,
        ];
    }
}
```

每个中间件类应该定义一个`handle`方法，该方法接收`PendingStep`和一个`Closure`，将步骤传递给下一个中间件：

```php
<?php

namespace App\Ai\Middleware;

use Closure;
use Illuminate\Support\Facades\Log;
use Laravel\Ai\PendingStep;

class LogPrompts
{
    /**
     * Handle the pending generation step.
     */
    public function handle(PendingStep $step, Closure $next)
    {
        Log::info('Prompting agent', ['model' => $step->model]);

        return $next($step);
    }
}
```

除了即将发送的`provider`、`model`、`instructions`、`messages`、`tools`之外，该步骤还公开了已经完成的步骤、它们的组合用途以及运行的进度：

```php
$step->steps;
$step->usage;

$step->number;
$step->isFirstStep();
$step->isFinalStep;
```

`withModel`、`withInstructions`、`withMessages`、`withTools`、`onlyTools`、`withoutTools`、`withToolChoice`、`withMaxTokens`和`withProviderOptions`方法各自返回步骤的副本。例如，一旦代理使用了一个昂贵的工具，您可以将其删除：

```php
public function handle(PendingStep $step, Closure $next)
{
    if (! $step->isFirstStep()) {
        $step = $step->withoutTools('SearchDocumentation');
    }

    return $next($step);
}
```

或者，您可以通过总结对话的中间部分来在上下文窗口中保留一个长工具调用循环：

```php
use App\Ai\Agents\Summarizer;
use Laravel\Ai\Messages\UserMessage;

public function handle(PendingStep $step, Closure $next)
{
    if (count($step->messages) > 40) {
        $summary = (new Summarizer)->prompt(
            collect(array_slice($step->messages, 1, -10))->map->content->implode("\n"),
        )->text;

        $step = $step->withMessages([
            $step->messages[0],
            new UserMessage("Summary of the conversation so far: {$summary}"),
            ...array_slice($step->messages, -10),
        ]);
    }

    return $next($step);
}
```

传递到`withMessages`方法的消息仅更改当前步骤发送的内容。后续步骤和存储的对话将继续使用完整的、未汇总的历史记录。

一旦模型回答了该步骤，在执行其工具调用之前，您可以使用`then`方法执行代码。这适用于同步响应和流响应：

```php
use Laravel\Ai\Gateway\StepResponse;

public function handle(PendingStep $step, Closure $next)
{
    return $next($step)->then(function (StepResponse $response) {
        Log::info('Agent responded', ['text' => $response->text]);
    });
}
```

中间件必须返回`$next`、`StepResponse`或`StepResult::stop()`的结果。返回`StepResponse`来回答该步骤而不调用模型，例如在提供缓存响应时。返回`StepResult::stop()`结束运行。任何其他返回值都会导致`LogicException`。

<a name="stopping-runs"></a>
#### 停止跑步

要在下一次模型调用之前结束代理的运行，请使用`Stop`中间件。例如，当用户按下“停止”按钮或运行达到输入令牌预算时，您可以停止运行。响应保留已完成的步骤及其组合用法：

```php
use Illuminate\Support\Facades\Cache;
use Laravel\Ai\Contracts\HasMiddleware;
use Laravel\Ai\Middleware\Stop;
use Laravel\Ai\PendingStep;

public function middleware(): array
{
    return [
        // Stop when the user has pressed the "stop" button...
        Stop::when(fn (PendingStep $step) => Cache::has("chat:{$this->user->id}:stopped")),

        // Stop when the run has used at least 50,000 input tokens...
        Stop::unless(fn (PendingStep $step) => $step->usage->inputTokens < 50_000),
    ];
}
```

每一步之前，如果条件为真，`when`停止运行，如果条件为假，`unless`停止运行。停止的流运行有`cancelled`结束原因。

自定义中间件也可以通过返回`StepResult::stop()`而不是`$next`的结果来结束运行：

```php
use Laravel\Ai\Gateway\StepResult;

public function handle(PendingStep $step, Closure $next)
{
    return $this->cancelled($step) ? StepResult::stop() : $next($step);
}
```

<a name="anonymous-agents"></a>
### 匿名代理

有时您可能希望快速与模型交互，而不创建专用的代理类。您可以使用`agent`函数创建一个临时的匿名代理：

```php
use function Laravel\Ai\{agent};

$response = agent(
    instructions: 'You are an expert at software development.',
    messages: [],
    tools: [],
)->prompt('Tell me about Laravel');
```

匿名代理也可能产生结构化输出：

```php
use Illuminate\Contracts\JsonSchema\JsonSchema;

use function Laravel\Ai\{agent};

$response = agent(
    schema: fn (JsonSchema $schema) => [
        'number' => $schema->integer()->required(),
    ],
)->prompt('Generate a random number less than 100');
```

<a name="agent-configuration"></a>
### 代理配置

您可以使用PHP属性为代理配置文本生成选项。以下属性可用：

- `MaxSteps`：代理使用工具时可以采取的最大步数。
- `MaxTokens`：模型可以生成的最大代币数量。
- `Model`：代理应使用的模型。
- `Provider`：用于代理的 AI 提供程序（或故障转移提供程序）。
- `Temperature`：生成时使用的采样温度（0.0 至 1.0）。
- `Timeout`：代理请求的 HTTP 超时时间（默认值：60），以秒为单位。
- `TopP`：用于生成的核采样概率（0.0 至 1.0）。
- `UseCheapestModel`：使用提供商最便宜的文本模型进行成本优化。
- `UseSmartestModel`：使用提供商最有能力的文本模型来完成复杂的任务。

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Attributes\MaxSteps;
use Laravel\Ai\Attributes\MaxTokens;
use Laravel\Ai\Attributes\Model;
use Laravel\Ai\Attributes\Provider;
use Laravel\Ai\Attributes\Temperature;
use Laravel\Ai\Attributes\Timeout;
use Laravel\Ai\Attributes\TopP;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Enums\Lab;
use Laravel\Ai\Promptable;

#[Provider(Lab::Anthropic)]
#[Model('claude-sonnet-5')]
#[MaxSteps(10)]
#[MaxTokens(4096)]
#[Temperature(0.7)]
#[Timeout(120)]
#[TopP(0.9)]
class SalesCoach implements Agent
{
    use Promptable;

    // ...
}
```

`UseCheapestModel`和`UseSmartestModel`属性允许您自动为给定提供商选择最具成本效益或最有能力的模型，而无需指定模型名称。当您想要优化不同提供商的成本或功能时，这非常有用：

```php
use Laravel\Ai\Attributes\UseCheapestModel;
use Laravel\Ai\Attributes\UseSmartestModel;
use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Promptable;

#[UseCheapestModel]
class SimpleSummarizer implements Agent
{
    use Promptable;

    // Will use the cheapest model (e.g., Haiku)...
}

#[UseSmartestModel]
class ComplexReasoner implements Agent
{
    use Promptable;

    // Will use the most capable model (e.g., Opus)...
}
```

> [!NOTE]
> 随着提供商发布新模型，`UseCheapestModel`和`UseSmartestModel`选择的底层模型可能会在LaravelAI SDK 版本之间发生变化。切换模型可能会带来行为变化、不推荐使用的参数和显着的成本差异。如果您需要稳定、可预测的模型和定价，请使用`Model`属性明确指定模型。

<a name="provider-options"></a>
### 提供商选项

如果您的代理需要传递特定于提供商的选项（例如 OpenAI 推理工作或惩罚设置），请实现`HasProviderOptions`契约并定义`providerOptions`方法：

```php
<?php

namespace App\Ai\Agents;

use Laravel\Ai\Contracts\Agent;
use Laravel\Ai\Contracts\HasProviderOptions;
use Laravel\Ai\Enums\Lab;
use Laravel\Ai\Promptable;

class SalesCoach implements Agent, HasProviderOptions
{
    use Promptable;

    // ...

    /**
     * Get provider-specific generation options.
     */
    public function providerOptions(Lab|string $provider): array
    {
        return match ($provider) {
            Lab::OpenAI => [
                'reasoning' => ['effort' => 'low'],
                'frequency_penalty' => 0.5,
                'presence_penalty' => 0.3,
            ],
            Lab::Anthropic => [
                'thinking' => ['budget_tokens' => 1024],
                'cache_control' => ['type' => 'ephemeral'],
            ],
            default => [],
        };
    }
}
```

`providerOptions`方法接收当前正在使用的提供程序（`Lab`枚举或字符串），允许您为每个提供程序返回不同的选项。这在使用[故障转移](#failover)时特别有用，因为每个后备提供程序都可以接收自己的配置。

上面的人择示例也通过`cache_control`启用[提示缓存](#prompt-caching)。

[图像](#images)、[音频](#audio)、[转录](#transcription)、[嵌入](#embeddings)和[重新排名](#reranking)构建器也接受提供者选项：

```php
use Laravel\Ai\Audio;

$audio = Audio::of('I love coding with Laravel.')
    ->withProviderOptions(['speed' => 1.25])
    ->generate();
```

您还可以传递一个闭包而不是一个数组，它将接收当前正在使用的提供程序。

<a name="custom-http-headers"></a>
#### 自定义 HTTP 标头

在应用程序的`config/ai.php`配置文件中为提供者配置的标头将随提供者发出的每个请求一起发送。要按每个请求发送标头，例如 AI 网关使用的元数据，您可以使用`withHeaders`方法，该方法可用于图像、音频、转录、嵌入和重新排名构建器，以及[文件上传](#files)：

```php
use Laravel\Ai\Embeddings;

$embeddings = Embeddings::for($chunks)
    ->withHeaders(['cf-aig-metadata' => json_encode(['team' => $team->id])])
    ->withProviderOptions(['dimensions' => 1024])
    ->generate();
```

标头也可以作为闭包给出，它接收当前正在使用的提供者。 headers不包含在请求体中，不影响[嵌入缓存键](#caching-embeddings)。

<a name="prompt-caching"></a>
### 提示缓存

大多数提供商会自动缓存重复的提示前缀，并以折扣价对缓存部分进行计费。 OpenAI、Gemini、Groq、DeepSeek 和 xAI 不需要配置，您可以通过响应的使用情况检查节省的情况：

```php
$response->usage->cacheReadInputTokens;
$response->usage->cacheWriteInputTokens;
```

这两个计数都是输入令牌总数的子集，这将在[使用文档](#usage)中进一步讨论。

`anthropic`和`bedrock`提供者仅在被请求时缓存。 `CacheInstructions`和`CacheToolDefinitions`属性在代理指令和工具定义的末尾放置一个缓存断点，因此每个对话都会从缓存中读取该前缀，而不是再次写入：

```php
use Laravel\Ai\Attributes\CacheInstructions;
use Laravel\Ai\Attributes\CacheToolDefinitions;

#[CacheInstructions]
#[CacheToolDefinitions]
class SalesCoach implements Agent
{
    use Promptable;

    // ...
}
```

如果您的说明根据每个请求而变化，例如当它们嵌入当前日期时，请单独使用`CacheToolDefinitions`。缓存每次请求时更改的前缀每次都会创建一个新的缓存条目，因此您需要付费将其写入缓存而无需重复使用它。

不支持这些属性的提供者会忽略它们，因此代理可以在使用[故障转移](#failover)时安全地声明它们。

缓存的前缀默认保留五分钟。如果您将 TTL 传递给属性，Anthropic 可能会将它们保留一个小时：

```php
#[CacheInstructions('1h')]
#[CacheToolDefinitions('1h')]
```

或者，可以通过顶级`cache_control` [提供者选项](#provider-options)启用Anthropic的自动缓存。这会在请求的最后一个块之后放置一个断点，因此断点会随着会话的增长而前进，并且每个回合都会从缓存中读取前一个回合。两种机制可以结合起来。

> [!WARNING]
> 由于提供程序按照工具、指令和消息的顺序构建提示，因此缓存指令一小时也需要缓存工具定义一小时。将两者混合会抛出`InvalidArgumentException`。

<a name="human-tool-approval"></a>
## 人力工具批准

> [!WARNING]
> 工具批准要求恢复运行时暂停的转弯历史记录可用。您应该使用`Conversational`代理，例如使用`RemembersConversations`trait的代理，或者使用[`withMessages`方法](#conversation-context)提供应用程序前端的历史记录。当工具暂停时，两者都不做的代理将抛出`ApprovalNotResumableException`。

执行敏感或不可逆操作的工具在执行之前可能需要人工批准。要使工具获得批准，请实施`Approvable`契约并使用`InteractsWithApprovals`trait。默认情况下，可批准的工具需要批准：

```php
<?php

namespace App\Ai\Tools;

use Illuminate\Contracts\JsonSchema\JsonSchema;
use Illuminate\Support\Facades\Storage;
use Laravel\Ai\Concerns\InteractsWithApprovals;
use Laravel\Ai\Contracts\Approvable;
use Laravel\Ai\Contracts\Tool;
use Laravel\Ai\Tools\Request;
use Stringable;

class DeleteFile implements Approvable, Tool
{
    use InteractsWithApprovals;

    /**
     * Get the description of the tool's purpose.
     */
    public function description(): Stringable|string
    {
        return 'Delete a file from storage.';
    }

    /**
     * Execute the tool.
     */
    public function handle(Request $request): Stringable|string
    {
        Storage::delete($request['path']);

        return "Deleted [{$request['path']}].";
    }

    /**
     * Get the tool's schema definition.
     */
    public function schema(JsonSchema $schema): array
    {
        return [
            'path' => $schema->string()->required(),
        ];
    }
}
```

要根据工具调用的参数确定是否需要批准，请在工具上定义一个`needsApproval`方法。此方法可能会返回一个布尔值或一个包含批准请求原因的`Approval`实例：

```php
use Laravel\Ai\Approvals\Approval;

/**
 * Determine whether the tool needs approval for the given request.
 */
protected function needsApproval(Request $request): Approval|bool
{
    return str_starts_with($request['path'], 'temporary/')
        ? false
        : Approval::required('This will permanently delete a file.');
}
```

当从代理的`tools`方法返回工具时，您可以覆盖工具的批准要求：

```php
public function tools(): iterable
{
    return [
        (new SendNotification)->withoutApproval(),
        (new DeleteFile)->requireApproval('Deletion review required.'),
    ];
}
```

当调用可批准的工具时，代理会在执行之前暂停。您可以检查响应的待批准，其中包含每个工具调用的 ID、工具名称、参数和批准原因：

```php
$response = (new FileAssistant)
    ->forUser($user)
    ->prompt('Delete the old invoice.');

if ($response->hasPendingApprovals()) {
    foreach ($response->pendingApprovals as $approval) {
        // $approval->id
        // $approval->tool
        // $approval->arguments
        // $approval->reason
    }
}
```

要恢复代理，请继续对话并提供一个包含每个待处理工具调用的决策的`Decisions`实例。决策可能会批准调用、拒绝调用或在执行前编辑其参数：

```php
use Laravel\Ai\Approvals\Decision;
use Laravel\Ai\Approvals\Decisions;

$response = (new FileAssistant)
    ->continue($conversationId, as: $user)
    ->prompt(Decisions::from([
        'call_abc' => Decision::approve(),
        'call_ghi' => Decision::reject('The invoice must be retained.'),
    ]));
```

> [!WARNING]
> 暂停的回合由他们的对话和待处理的工具调用匹配，而不是由暂停他们的参与者匹配。因此，您的应用程序应该在恢复会话之前授权对会话的访问，如[完整的审批流程](#complete-approval-flow)所示，或者使用会话存储的`conversationBelongsTo`方法来验证访问。

布尔值`true`和`false`可以用作批准和拒绝的简写。每个待处理的工具调用都必须收到一个决定。未知、缺失或之前解析的工具调用 ID 将导致抛出`ApprovalMismatchException`。您可以使用`approveRemaining`或`rejectRemaining`方法为调用提供默认值，而无需明确决定：

```php
$decisions = Decisions::from([
    'call_abc' => true,
])->rejectRemaining('Not approved.');

$response = (new FileAssistant)
    ->continue($conversationId, as: $user)
    ->prompt($decisions);
```

带有结果（例如`Decision::reject('Not approved.')`）的拒绝将返回到模型，以便模型可以继续响应。没有结果的拒绝在记录拒绝后停止生成循环。

刀具审批支持`prompt`、`stream`、`queue`、`broadcast`、`broadcastNow`、`broadcastOnQueue`方式。

在流媒体和广播期间，暂停由`tool_approval_request`事件表示。使用[Vercel AI SDK 流协议](#stream-protocols)时，使用协议的本机工具批准部分发出批准请求和结果，代理用户交互协议将它们报告为中断。

使用任一协议的客户端都会将他们的决定与对话的其余部分一起发布，因此[聊天请求](#frontend-integration)可以直接传递给代理：

```php
$chat = Vercel::chat($request);

return (new FileAssistant)
    ->continue($conversationId, as: $request->user())
    ->stream($chat)
    ->usingProtocol($chat->protocol());
```

当暂停的回合恢复时，恢复的步骤将合并到该回合中，因此每个回合都存储为单个助理消息。响应的`assistantMessageId`包含暂停消息的ID，该消息的用途包括暂停和恢复。

对于排队的座席，结果响应将传递给`then`回调，并且Laravel还调度`ToolApprovalRequested`事件。

Laravel在要求模型继续之前存储已批准工具的结果。如果生成失败，则审批已解决。使用普通文本提示继续对话，而不是再次提交相同的批准决定。

<a name="complete-approval-flow"></a>
### 完整的审批流程

以下路由演示了完整的批准流程，从聊天屏幕接受新的文本提示或批准决定。此示例假设应用程序的`User`模型使用`HasConversations`trait：

```php
use App\Ai\Agents\FileAssistant;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Route;
use Illuminate\Validation\Rule;
use Laravel\Ai\Approvals\Decision;
use Laravel\Ai\Approvals\Decisions;
use Laravel\Ai\Models\Conversation;

Route::post('/chat/{conversation}', function (Request $request, Conversation $conversation) {
    Gate::authorize('view', $conversation);

    $validated = $request->validate([
        'message' => ['nullable', 'string', 'required_without:decisions', 'prohibits:decisions'],
        'decisions' => ['nullable', 'array', 'required_without:message', 'prohibits:message'],
        'decisions.*.action' => ['required_with:decisions', Rule::in(['approve', 'reject'])],
        'decisions.*.result' => ['nullable', 'string'],
    ]);

    $prompt = isset($validated['decisions'])
        ? Decisions::from(collect($validated['decisions'])->map(
            fn (array $decision) => match ($decision['action']) {
                'approve' => Decision::approve(),
                'reject' => Decision::reject($decision['result'] ?? null),
            }
        )->all())
        : $validated['message'];

    $response = (new FileAssistant)
        ->continue($conversation->id, as: $request->user())
        ->prompt($prompt);

    return [
        'conversation_id' => $response->conversationId,
        'status' => $response->hasPendingApprovals() ? 'awaiting_approval' : 'complete',
        'message' => $response->text,
        'approvals' => $response->pendingApprovals,
    ];
})->middleware('auth');
```

当响应状态为`awaiting_approval`时，聊天屏幕应呈现待批准并将用户的选择提交到同一端点，使用工具调用 ID 作为每个决策的关键。否则，屏幕可能会提交一个简单的`message`值：

```json
{
    "decisions": {
        "call_abc": {
            "action": "approve"
        },
        "call_def": {
            "action": "reject",
            "result": "The invoice must be retained."
        }
    }
}
```

<a name="images"></a>
## 图片

`Laravel\Ai\Image`类可用于使用`openai`、`gemini`或`xai`提供者生成图像：

```php
use Laravel\Ai\Image;

$image = Image::of('A donut sitting on the kitchen counter')->generate();

$rawContent = (string) $image;
```

`square`、`portrait`、`landscape`方法可用于控制图像的长宽比，而`quality`方法可用于指导模型最终图像质量（`high`、`medium`、`low`）。 `timeout`方法可用于指定HTTP超时时间（以秒为单位）：

```php
use Laravel\Ai\Image;

$image = Image::of('A donut sitting on the kitchen counter')
    ->quality('high')
    ->landscape()
    ->timeout(120)
    ->generate();
```

您可以使用`attachments`方法附上参考图片：

```php
use Laravel\Ai\Files;
use Laravel\Ai\Image;

$image = Image::of('Update this photo of me to be in the style of an impressionist painting.')
    ->attachments([
        Files\Image::fromStorage('photo.jpg'),
        // Files\Image::fromPath('/home/laravel/photo.jpg'),
        // Files\Image::fromUrl('https://example.com/photo.jpg'),
        // $request->file('photo'),
    ])
    ->landscape()
    ->generate();
```

一些提供商可能会在单个请求中生成多个图像。 OpenAI、Azure 和 xAI 接受`n` [提供者选项](#provider-options)，响应将包含返回的每个图像：

```php
$response = Image::of('A donut sitting on the kitchen counter')
    ->withProviderOptions(['n' => 4])
    ->generate();

count($response);           // 4
$response->images;          // A collection of generated images...
$response->firstImage();    // The first generated image...
```

生成的图像可以轻松存储在应用程序的`config/filesystems.php`配置文件中配置的默认磁盘上：

```php
$image = Image::of('A donut sitting on the kitchen counter')->generate();

$path = $image->store();
$path = $image->storeAs('image.jpg');
$path = $image->storePublicly();
$path = $image->storePubliclyAs('image.jpg');
```

图像生成也可以排队：

```php
use Laravel\Ai\Image;
use Laravel\Ai\Responses\ImageResponse;

Image::of('A donut sitting on the kitchen counter')
    ->portrait()
    ->queue()
    ->then(function (ImageResponse $image) {
        $path = $image->store();

        // ...
    });
```

<a name="audio"></a>
## 音频

`Laravel\Ai\Audio`类可用于从给定文本生成音频：

```php
use Laravel\Ai\Audio;

$audio = Audio::of('I love coding with Laravel.')->generate();

$rawContent = (string) $audio;
```

您还可以使用Laravel的`Stringable`类中提供的`toAudio`方法从字符串生成音频：

```php
use Illuminate\Support\Str;

$audio = Str::of('I love coding with Laravel.')->toAudio();
```

可以使用`male`、`female`、`voice`方法来确定生成的音频的声音：

```php
$audio = Audio::of('I love coding with Laravel.')
    ->female()
    ->generate();

$audio = Audio::of('I love coding with Laravel.')
    ->voice('voice-id-or-name')
    ->generate();
```

同样，`instructions`方法可用于动态指导模型生成的音频听起来如何：

```php
$audio = Audio::of('I love coding with Laravel.')
    ->female()
    ->instructions('Said like a pirate')
    ->generate();
```

生成的音频可以轻松存储在应用程序的`config/filesystems.php`配置文件中配置的默认磁盘上：

```php
$audio = Audio::of('I love coding with Laravel.')->generate();

$path = $audio->store();
$path = $audio->storeAs('audio.mp3');
$path = $audio->storePublicly();
$path = $audio->storePubliclyAs('audio.mp3');
```

音频生成也可以排队：

```php
use Laravel\Ai\Audio;
use Laravel\Ai\Responses\AudioResponse;

Audio::of('I love coding with Laravel.')
    ->queue()
    ->then(function (AudioResponse $audio) {
        $path = $audio->store();

        // ...
    });
```

<a name="transcription"></a>
## 转录

`Laravel\Ai\Transcription`类可用于生成给定音频的转录：

```php
use Laravel\Ai\Transcription;

$transcript = Transcription::fromPath('/home/laravel/audio.mp3')->generate();
$transcript = Transcription::fromStorage('audio.mp3')->generate();
$transcript = Transcription::fromUpload($request->file('audio'))->generate();

return (string) $transcript;
```

`diarize`方法可用于指示您希望响应除了原始文本转录本之外还包含分类转录本，从而允许您访问按说话者分段的转录本：

```php
$transcript = Transcription::fromStorage('audio.mp3')
    ->diarize()
    ->generate();
```

转录生成也可以排队：

```php
use Laravel\Ai\Transcription;
use Laravel\Ai\Responses\TranscriptionResponse;

Transcription::fromStorage('audio.mp3')
    ->queue()
    ->then(function (TranscriptionResponse $transcript) {
        // ...
    });
```

<a name="text-summarization"></a>
## 文本摘要

您可以使用Laravel的`Stringable`类中提供的`summarize`方法来总结文本。默认情况下，摘要将包含不超过三个句子，并将使用配置的提供商最便宜的文本模型生成：

```php
use Illuminate\Support\Str;

$summary = Str::of($article)->summarize();
```

您可以指定用于生成摘要的最大句子数、提供程序、模型和超时。 `Str`类还提供了该方法的静态版本：

```php
use Laravel\Ai\Enums\Lab;

$summary = Str::of($article)->summarize(
    sentences: 4,
    provider: Lab::Anthropic,
    model: 'claude-sonnet-5',
    timeout: 30,
);

$summary = Str::summarize($article, sentences: 4);
```

<a name="embeddings"></a>
## 嵌入

您可以使用Laravel的`Stringable`类中提供的新`toEmbeddings`方法轻松地为任何给定字符串生成向量嵌入：

```php
use Illuminate\Support\Str;

$embeddings = Str::of('Napa Valley has great wine.')->toEmbeddings();
```

或者，您可以使用`Embeddings`类一次为多个输入生成嵌入：

```php
use Laravel\Ai\Embeddings;

$response = Embeddings::for([
    'Napa Valley has great wine.',
    'Laravel is a PHP framework.',
])->generate();

$response->embeddings; // [[0.123, 0.456, ...], [0.789, 0.012, ...]]
```

您可以指定嵌入的维度和提供者：

```php
$response = Embeddings::for(['Napa Valley has great wine.'])
    ->dimensions(1536)
    ->generate(Lab::OpenAI, 'text-embedding-3-small');
```

<a name="multimodal-embeddings"></a>
### 多模态嵌入

除了字符串之外，`Embeddings::for`方法还接受图像、音频、文档和视频输入，允许您生成非文本内容的嵌入。 Gemini 支持图像、音频、文档和视频嵌入，而 VoyageAI 支持图像和视频嵌入：

```php
use Laravel\Ai\Embeddings;
use Laravel\Ai\Enums\Lab;
use Laravel\Ai\Files\Image;
use Laravel\Ai\Files\Video;

$response = Embeddings::for([
    'A vineyard at sunset.',
    Image::fromStorage('vineyard.jpg'),
    Video::fromPath('/home/laravel/tour.mp4'),
])->generate(Lab::Gemini);
```

多模态输入使用相同的[用于附件的文件类](#attachments)。这些文件可以从本地路径、文件系统磁盘、远程 URL 或 Base64 编码内容创建。图像、文档和视频也可以从上传的文件创建，而文档可以从原始字符串内容创建：

```php
use Laravel\Ai\Files\Audio;
use Laravel\Ai\Files\Document;
use Laravel\Ai\Files\Image;
use Laravel\Ai\Files\Video;

Image::fromPath('/home/laravel/photo.jpg');
Image::fromStorage('photo.jpg');
Image::fromUpload($request->file('photo'));

Audio::fromPath('/home/laravel/clip.mp3');
Audio::fromStorage('clip.mp3');

Video::fromPath('/home/laravel/video.mp4');
Video::fromStorage('video.mp4');
Video::fromUpload($request->file('video'));

Document::fromUrl('https://example.com/report.pdf');
Document::fromString('Laravel is a PHP framework.', 'text/plain');
Document::fromUpload($request->file('report'));
```

> [!NOTE]
> VoyageAI 不允许在单个请求中混合远程 URL 媒体和 Base64 编码媒体。本地、存储和上传的文件作为 Base64 编码内容发送，文本输入可以与任一媒体源组合。请查阅提供商的文档以确定可用的多模式模型和输入。

<a name="querying-embeddings"></a>
### 查询嵌入

生成嵌入后，通常会将它们存储在数据库的`vector`列中以供以后查询。 Laravel通过`pgvector`扩展和 MariaDB 为 PostgreSQL 上的向量列提供本机支持。首先，在迁移中定义`vector`列，指定维度数：

```php
Schema::ensureVectorExtensionExists();

Schema::create('documents', function (Blueprint $table) {
    $table->id();
    $table->string('title');
    $table->text('content');
    $table->vector('embedding', dimensions: 1536);
    $table->timestamps();
});
```

您还可以添加向量索引来加速相似性搜索。当对向量列调用`index`时，Laravel会自动创建一个带有余弦距离的HNSW索引：

```php
$table->vector('embedding', dimensions: 1536)->index();
```

在你的Eloquent模型上，你应该使用`AsVector`转换来转换向量列：

```php
use Illuminate\Database\Eloquent\Casts\AsVector;

protected function casts(): array
{
    return [
        'embedding' => AsVector::class,
    ];
}
```

如需查询相似记录，可使用`whereVectorSimilarTo`方法。此方法按最小余弦相似度（在`0.0`和`1.0`之间，其中`1.0`相同）过滤结果，并按相似度对结果进行排序：

```php
use App\Models\Document;

$documents = Document::query()
    ->whereVectorSimilarTo('embedding', $queryEmbedding, minSimilarity: 0.4)
    ->limit(10)
    ->get();
```

`$queryEmbedding`可以是浮点数数组，也可以是普通字符串。当给定一个字符串时，Laravel会自动为其生成嵌入：

```php
$documents = Document::query()
    ->whereVectorSimilarTo('embedding', 'best wineries in Napa Valley')
    ->limit(10)
    ->get();
```

如果需要更多的控制，可以单独使用下层的`whereVectorDistanceLessThan`、`selectVectorDistance`、`orderByVectorDistance`方法：

```php
$documents = Document::query()
    ->select('*')
    ->selectVectorDistance('embedding', $queryEmbedding, as: 'distance')
    ->whereVectorDistanceLessThan('embedding', $queryEmbedding, maxDistance: 0.3)
    ->orderByVectorDistance('embedding', $queryEmbedding)
    ->limit(10)
    ->get();
```

如果您想让代理能够作为工具执行相似性搜索，请查看[相似性搜索](#similarity-search)工具文档。

> [!NOTE]
> 目前，使用`pgvector`扩展的 PostgreSQL 连接支持向量查询，或者使用其本机向量支持在 MariaDB 11.7 或更高版本上支持向量查询。

<a name="caching-embeddings"></a>
### 缓存嵌入

嵌入生成可以被缓存，以避免对相同输入进行冗余 API 调用。要启用缓存，请将`ai.caching.embeddings.cache`配置选项设置为`true`：

```php
'caching' => [
    'embeddings' => [
        'cache' => true,
        'store' => env('CACHE_STORE', 'database'),
        'individually' => true,
        // ...
    ],
],
```

启用缓存后，嵌入会缓存 30 天。缓存键基于提供者、模型、维度和输入内容，确保相同的请求返回缓存的结果，而不同的配置生成新的嵌入。

默认情况下，每个输入的嵌入都缓存在其自己的键下，因此即使输入集或其顺序已更改，后续请求也可能会命中缓存以获取之前见过的输入。要改为缓存单个键下的整个输入集，请将`ai.caching.embeddings.individually`配置选项设置为`false`。

即使全局缓存被禁用，您也可以使用`cache`方法为特定请求启用缓存：

```php
$response = Embeddings::for(['Napa Valley has great wine.'])
    ->cache()
    ->generate();
```

您可以指定自定义缓存持续时间（以秒为单位）：

```php
$response = Embeddings::for(['Napa Valley has great wine.'])
    ->cache(seconds: 3600) // Cache for 1 hour
    ->generate();
```

`toEmbeddings`Stringable 方法还接受`cache`参数：

```php
// Cache with default duration...
$embeddings = Str::of('Napa Valley has great wine.')->toEmbeddings(cache: true);

// Cache for a specific duration...
$embeddings = Str::of('Napa Valley has great wine.')->toEmbeddings(cache: 3600);
```

<a name="reranking"></a>
## 重新排名

重新排名允许您根据文档与给定查询的相关性对文档列表进行重新排序。这对于通过使用语义理解来改进搜索结果非常有用：

`Laravel\Ai\Reranking`类可用于对文档重新排序：

```php
use Laravel\Ai\Reranking;

$response = Reranking::of([
    'Django is a Python web framework.',
    'Laravel is a PHP web application framework.',
    'React is a JavaScript library for building user interfaces.',
])->rerank('PHP frameworks');

// Access the top result...
$response->first()->document; // "Laravel is a PHP web application framework."
$response->first()->score;    // 0.95
$response->first()->index;    // 1 (original position)
```

`limit`方法可用于限制返回结果的数量，而`timeout`方法可用于指定HTTP超时时间（以秒为单位），默认为30：

```php
$response = Reranking::of($documents)
    ->limit(5)
    ->timeout(60)
    ->rerank('search query');
```

<a name="reranking-collections"></a>
### 重新排列集合

为了方便起见，可以使用`rerank`宏对Laravel集合重新排序。第一个参数指定用于重新排名的字段，第二个参数是查询：

```php
// Rerank by a single field...
$posts = Post::all()
    ->rerank('body', 'Laravel tutorials');

// Rerank by multiple fields (sent as JSON)...
$reranked = $posts->rerank(['title', 'body'], 'Laravel tutorials');

// Rerank using a closure to build the document...
$reranked = $posts->rerank(
    fn ($post) => $post->title.': '.$post->body,
    'Laravel tutorials'
);
```

您还可以限制结果数量并指定提供商：

```php
$reranked = $posts->rerank(
    by: 'content',
    query: 'Laravel tutorials',
    limit: 10,
    provider: Lab::Cohere,
    timeout: 60,
);
```

<a name="classification"></a>
## 分类

> [!WARNING]
> 分类目前处于实验阶段，其 API 可能会在 AI SDK 的未来次要版本中发生变化。

分类允许您针对给定的字符串或数据数组提出一组固定的问题，并针对每个问题接收由概率支持的键入答案，而不是自由格式的文本。这对于路由、审核和评分非常有用，您需要将答案与阈值进行比较或在测试中对其进行断言。

`Laravel\Ai\Classification`类可用于对内容进行分类。每个问题都有一个键，可以使用该键从响应中检索相应的答案：

```php
use Laravel\Ai\Classification;
use Laravel\Ai\Classification\Boolean;
use Laravel\Ai\Classification\Choice;
use Laravel\Ai\Classification\Score;

$result = Classification::of($supportRequest)
    ->questions([
        'urgent' => new Boolean('Does this request need an immediate response?', [
            'true' => 'Explicitly time-sensitive',
            'false' => 'No urgency expressed',
        ]),
        'department' => new Choice('Which team should handle this request?', [
            'billing' => 'Payments, invoices, and refunds',
            'technical' => 'Bugs, outages, and integrations',
            'sales' => 'Pricing, plans, and upgrades',
        ]),
        'frustration' => new Score('How frustrated is the customer?', [
            'Calm',
            'Frustrated',
            'Very angry',
        ]),
    ])
    ->classify();
```

`Boolean`问题返回答案为“true”的概率。可以使用`isTrue`方法来判断该概率是否满足给定阈值，默认为`0.5`：

```php
$result['urgent']->probability;             // 0.94
$result['urgent']->isTrue(threshold: 0.8);  // true
```

`Choice`问题返回给定选项之一以及每个选项的概率。 `confidence`属性表示提供者在整个概率集中的确定性，并且当提供者无法测量它时将是`null`：

```php
$result['department']->choice;                      // 'technical'
$result['department']->probabilityOf('technical');  // 0.87
$result['department']->probabilities;               // ['billing' => 0.08, 'technical' => 0.87, 'sales' => 0.05]
$result['department']->confidence;                  // 0.82
```

`Score`个问题返回所提供的有序级别的位置。 `score`属性是概率加权的，可能落在两个级别之间，而`level`和`label`方法描述最可能的级别：

```php
$result['frustration']->score;          // 1.24, the probability-weighted level
$result['frustration']->level();        // 1, the most probable level
$result['frustration']->label();        // 'Frustrated'
$result['frustration']->normalized();   // 0.62, the score as a fraction of the highest level
$result['frustration']->probabilities;  // [0.12, 0.52, 0.36]
```

当单个句子不够时，给予`Boolean`问题的标准、给予`Choice`问题的选项描述以及给予`Score`问题的级别可以各自为数组。 `Choice`题至少需要两个选项，而`Score`题至少需要两个级别。

响应可以作为数组进行迭代、计数和访问。另外，`answer`方法可用于检索单个答案，而`collect`方法则将所有答案作为[收藏](/docs/{{version}}/collections)返回：

```php
$result->answer('urgent');
$result->collect();

$result->usage;
$result->meta->provider;
```

<a name="classifying-images"></a>
### 图像分类

当使用 OpenAI、OpenAI 兼容、Gemini、TypeSafe 或 OpenRouter 提供程序时，通过将图像作为第二个参数传递给`of`方法，可以将图像与给定内容一起分类。可以使用相同的[用于附件的文件类](#attachments)创建图像：

```php
use Laravel\Ai\Classification;
use Laravel\Ai\Classification\Boolean;
use Laravel\Ai\Files\Image;

$result = Classification::of('Inspect the product in this photo.', [
    Image::fromPath($photo),
])
    ->question('damaged', new Boolean('Does the product have visible damage?'))
    ->classify(provider: 'openai');
```

要引用问题中的特定图像，请使用字符串键附加图像。 SDK 将每个图像的密钥作为其名称发送给提供者：

```php
$result = Classification::of('Inspect the products in these photos.', [
    'front' => Image::fromPath($front),
    'back' => Image::fromPath($back),
])
    ->question('damaged', new Boolean('Is the product in `front` or `back` damaged?'))
    ->classify();
```

<a name="yes-or-no-decisions"></a>
### 是或否决定

对于单个是或否决定，您可以使用Laravel的`Stringable`类中提供的`decide`方法，该方法返回布尔值而不是完整响应。您可以描述“是”和“否”的含义，并指定答案必须达到的概率，默认为`0.5`：

```php
use Illuminate\Support\Str;

if (Str::of($message)->decide('Is this spam?')) {
    // ...
}

$spam = Str::of($message)->decide('Is this spam?', criteria: [
    'true' => 'Unsolicited bulk mail.',
    'false' => 'A genuine message from a customer.',
], threshold: 0.9);
```

<a name="choosing-from-collections"></a>
### 从集合中选择

要快速从选项列表中选择单个项目，您可以使用Laravel的`Collection`类中可用的`decide`方法。该方法接受问题和要分类的文本，并从集合中返回所选项目。

字符串和枚举的集合可以直接使用，而其他项目应使用`by`参数命名。您还可以通过`describe`参数提供字段、字段数组或闭包，为模型提供有关每个选项的更多详细信息：

```php
$department = collect(['billing', 'technical', 'sales'])
    ->decide('Which team should handle this request?', $ticket->body);

$priority = collect(Priority::cases())
    ->decide('How urgent is this request?', $ticket->body);

$department = Department::all()->decide(
    'Which department should handle this request?',
    $ticket->body,
    by: 'name',
    describe: 'description',
);
```

通过`describe`参数定义的描述作为模型用来确定文本是否与该选项匹配的标准，这在选项名称本身不明确时很有帮助。当为`describe`参数提供闭包时，它接收每个项目并应返回描述它的字符串或数组：

```php
$priority = collect(Priority::cases())->decide(
    'How urgent is this request?',
    $ticket->body,
    describe: fn (Priority $priority) => $priority->description(),
);
```

当字符串集合由字符串作为键时，其键将用作选项，其值将用作其描述，并返回所选键。如果给出`threshold`并且所选选项的概率低于它，则返回`null`：

```php
$department = collect([
    'billing' => 'Payments, invoices, and refunds',
    'technical' => 'Bugs, outages, and integrations',
])->decide('Which team should handle this request?', $ticket->body, threshold: 0.6) ?? 'triage';
```

<a name="files"></a>
## 文件

`Laravel\Ai\Files`类或单个文件类可用于与您的 AI 提供商一起存储文件，以供以后在对话中使用。这对于您想要多次引用而不重新上传的大型文档或文件非常有用：

```php
use Laravel\Ai\Files\Document;
use Laravel\Ai\Files\Image;

// Store a file from a local path...
$response = Document::fromPath('/home/laravel/document.pdf')->put();
$response = Image::fromPath('/home/laravel/photo.jpg')->put();

// Store a file that is stored on a filesystem disk...
$response = Document::fromStorage('document.pdf', disk: 'local')->put();
$response = Image::fromStorage('photo.jpg', disk: 'local')->put();

// Store a file that is stored on a remote URL...
$response = Document::fromUrl('https://example.com/document.pdf')->put();
$response = Image::fromUrl('https://example.com/photo.jpg')->put();

return $response->id;
```

您还可以存储原始内容或上传的文件：

```php
use Laravel\Ai\Files;
use Laravel\Ai\Files\Document;

// Store raw content...
$stored = Document::fromString('Hello, World!', 'text/plain')->put();

// Store an uploaded file...
$stored = Document::fromUpload($request->file('document'))->put();
```

存储文件后，您可以在通过代理生成文本时引用该文件，而不用重新上传文件：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Files;

$response = (new SalesCoach)->prompt(
    'Analyze the attached sales transcript...',
    attachments: [
        Files\Document::fromId('file-id') // Attach a stored document...
    ]
);
```

要检索以前存储的文件，请在文件实例上使用`get`方法：

```php
use Laravel\Ai\Files\Document;

$file = Document::fromId('file-id')->get();

$file->id;
$file->mimeType();
```

要从提供者中删除文件，请使用`delete`方法：

```php
Document::fromId('file-id')->delete();
```

默认情况下，`Files`类使用应用程序的`config/ai.php`配置文件中配置的默认AI提供程序。对于大多数操作，您可以使用`provider`参数指定不同的提供者：

```php
$response = Document::fromPath(
    '/home/laravel/document.pdf'
)->put(provider: Lab::Anthropic);
```

您可以使用`withProviderOptions`方法传递特定于提供商的上传选项。例如，您可以设置OpenAI的文件`purpose`：

```php
use Laravel\Ai\Files\Document;

$response = Document::fromPath('/home/laravel/knowledge.txt')
    ->withProviderOptions(['purpose' => 'assistants'])
    ->put();
```

要确定每个提供者的选项范围，请传递一个接收当前提供者的闭包：

```php
use Laravel\Ai\Enums\Lab;
use Laravel\Ai\Files\Document;

$response = Document::fromPath('/home/laravel/training.jsonl')
    ->withProviderOptions(fn (Lab|string $provider) => match ($provider) {
        Lab::OpenAI => ['purpose' => 'fine-tune'],
        default => [],
    })
    ->put();
```

<a name="using-stored-files-in-conversations"></a>
### 在对话中使用存储的文件

一旦文件被存储到提供者中，您就可以使用`Document`或`Image`类上的`fromId`方法在代理对话中引用它：

```php
use App\Ai\Agents\DocumentAnalyzer;
use Laravel\Ai\Files;
use Laravel\Ai\Files\Document;

$stored = Document::fromPath('/path/to/report.pdf')->put();

$response = (new DocumentAnalyzer)->prompt(
    'Summarize this document.',
    attachments: [
        Document::fromId($stored->id),
    ],
);
```

同样，存储的图像可以使用`Image`类来引用：

```php
use Laravel\Ai\Files;
use Laravel\Ai\Files\Image;

$stored = Image::fromPath('/path/to/photo.jpg')->put();

$response = (new ImageAnalyzer)->prompt(
    'What is in this image?',
    attachments: [
        Image::fromId($stored->id),
    ],
);
```

<a name="vector-stores"></a>
## 矢量存储后端

矢量存储允许您创建可搜索的文件集合，可用于检索增强生成 (RAG)。 `Laravel\Ai\Stores`类提供了创建、检索和删除向量存储的方法：

```php
use Laravel\Ai\Stores;

// Create a new vector store...
$store = Stores::create('Knowledge Base');

// Create a store with additional options...
$store = Stores::create(
    name: 'Knowledge Base',
    description: 'Documentation and reference materials.',
    expiresWhenIdleFor: days(30),
);

return $store->id;
```

要通过 ID 检索现有向量存储，请使用`get`方法：

```php
use Laravel\Ai\Stores;

$store = Stores::get('store_id');

$store->id;
$store->name;
$store->fileCounts;
$store->ready;
```

要删除向量存储，请在`Stores`类或存储实例上使用`delete`方法：

```php
use Laravel\Ai\Stores;

// Delete by ID...
Stores::delete('store_id');

// Or delete via a store instance...
$store = Stores::get('store_id');

$store->delete();
```

<a name="adding-files-to-stores"></a>
### 将文件添加到存储后端

一旦你有了一个矢量存储，你就可以使用`add`的方法向其中添加[文件](#files)。添加到存储的文件会使用[文件搜索提供工具](#file-search)自动索引以进行语义搜索：

```php
use Laravel\Ai\Files\Document;
use Laravel\Ai\Stores;

$store = Stores::get('store_id');

// Add a file that has already been stored with the provider...
$document = $store->add('file_id');
$document = $store->add(Document::fromId('file_id'));

// Or, store and add a file in one step...
$document = $store->add(Document::fromPath('/path/to/document.pdf'));
$document = $store->add(Document::fromStorage('manual.pdf'));
$document = $store->add($request->file('document'));

$document->id;
$document->fileId;
```

> **注意：** 通常，将之前存储的文件添加到矢量存储时，返回的文档 ID 将与该文件之前分配的 ID 相匹配；然而，一些矢量存储提供商可能会返回一个新的、不同的“文档ID”。因此，建议您始终将这两个 ID 存储在数据库中以供将来参考。

将文件添加到 Gemini 存储时，Laravel等待导入完成，以便在呼叫返回后可以搜索该文档。如果导入失败或者超过五分钟就会抛出`Laravel\Ai\Exceptions\AiException`，所以你不妨从[队列任务](/docs/{{version}}/queues)添加Gemini文件。

将文件添加到存储后端时，您可以将元数据附加到文件。此元数据稍后可用于在使用[文件搜索提供工具](#file-search)时过滤搜索结果：

```php
$store->add(Document::fromPath('/path/to/document.pdf'), metadata: [
    'author' => 'Taylor Otwell',
    'department' => 'Engineering',
    'year' => 2026,
]);
```

要从存储中删除文件，请使用`remove`方法：

```php
$store->remove('file_id');
```

从矢量存储中删除文件不会将其从提供者的[文件存储](#files)中删除。要从矢量存储中删除文件并将其从文件存储中永久删除，请使用`deleteFile`参数：

```php
$store->remove('file_abc123', deleteFile: true);
```

<a name="usage"></a>
## 用途

每个响应都包含一个`usage`属性，其中包含提供者报告的令牌计数。输入和输出计数是总计，因此计为缓存或推理令牌的令牌也包含在它们所属的总数中：

```php
$response = (new SalesCoach)->prompt('Analyze this sales transcript...');

$response->usage->inputTokens;
$response->usage->outputTokens;
$response->usage->totalTokens();
```

文本生成返回一个`Laravel\Ai\Responses\Data\TextUsage`实例，进一步细分这些总数。当提供商未报告时，这些值中的每一个都将为`null`，而不是`0`：

```php
$response->usage->cacheReadInputTokens; // Subset of the input tokens read from a prompt cache...
$response->usage->cacheWriteInputTokens; // Subset of the input tokens written to a prompt cache...
$response->usage->reasoningTokens; // Subset of the output tokens spent on reasoning...

$response->usage->uncachedInputTokens(); // Input tokens that were neither read from nor written to the cache...
```

缓存读取、缓存写入和未缓存输入按不同的费率计费，因此您应该分别对这三个计数进行定价，而不是单独使用输入总计。

其余功能返回一个使用对象，其中包含特定于它们的计数：

<div class="overflow-auto">

| 能力 | 使用对象 | 添加 |
|---|---|---|
| 文字、分类 | `TextUsage` | 缓存读取、缓存写入和推理令牌 |
| 图片 | `ImageUsage` | `imageInputTokens`和`imageOutputTokens` |
| 转录 | `TranscriptionUsage` | `audioSeconds`，转录音频的时长 |
| 重新排名 | `RerankingUsage` | `searchUnits`，一些提供商用它来代替代币计费 |
| 音频、嵌入 | `Usage` | |

</div>

并非每个提供者都会报告所有计数，并且提供者不报告的计数将是`null`：

```php
use Laravel\Ai\Image;
use Laravel\Ai\Transcription;

Image::of('A donut sitting on the kitchen counter')->generate()->usage->imageOutputTokens;

Transcription::fromPath('/home/laravel/meeting.mp3')->generate()->usage->audioSeconds;
```

<a name="failover"></a>
## 故障转移

当提示或生成其他媒体时，您可以提供一系列提供程序/模型，以便在主提供程序遇到服务中断或速率限制时自动故障转移到备份提供程序/模型：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Enums\Lab;
use Laravel\Ai\Image;

$response = (new SalesCoach)->prompt(
    'Analyze this sales transcript...',
    provider: [Lab::OpenAI, Lab::Anthropic],
);

$image = Image::of('A donut sitting on the kitchen counter')
    ->generate(provider: [Lab::Gemini, Lab::xAI]);
```

仅当抛出`FailoverableException`时才会发生故障转移 - 例如速率限制（`RateLimitedException`）、提供商超载或不可用（`ProviderOverloadedException`）或积分不足（`InsufficientCreditsException`）。普通错误（例如验证或错误请求错误）不会触发故障转移。

当您传递一个简单的提供者列表（例如`[Lab::OpenAI, Lab::Anthropic]`）时，每个提供者都使用其默认模型。要为故障转移链中的每个提供程序指定特定模型，请传递一个由提供程序作为键的关联数组，使用`Lab`枚举的`value`作为键（枚举情况不能直接用作PHP数组键）：

```php
use Laravel\Ai\Enums\Lab;

$response = (new SalesCoach)->prompt(
    'Analyze this sales transcript...',
    provider: [
        Lab::Gemini->value => 'gemini-3-flash-preview',
        Lab::DeepSeek->value => 'deepseek-v4-pro',
    ],
);
```

<a name="testing"></a>
## 测试

当模拟排队图像、音频、转录或嵌入生成时，在排队生成上注册的任何`then`回调都将使用模拟的响应进行调用，从而允许您测试回调中包含的逻辑。如果您希望不调用这些回调，您也可以使用`Queue::fake()`模拟队列。

<a name="testing-agents"></a>
### 代理商

要在测试期间模拟代理的响应，请调用代理类上的`fake`方法。您可以选择提供一系列响应或结束语：

```php
use App\Ai\Agents\SalesCoach;
use Laravel\Ai\Prompts\AgentPrompt;

// Automatically generate a fixed response for every prompt...
SalesCoach::fake();

// Provide a list of prompt responses...
SalesCoach::fake([
    'First response',
    'Second response',
]);

// Dynamically handle prompt responses based on the incoming prompt...
SalesCoach::fake(function (AgentPrompt $prompt) {
    return 'Response for: '.$prompt->prompt;
});
```

当伪造返回结构化输出的代理时，您可以提供数组作为响应。代理将返回包含给定数据的结构化响应：

```php
SalesCoach::fake([
    ['score' => 87],
]);
```

您还可以模拟正在等待工具批准的响应：

```php
use Laravel\Ai\Approvals\PendingApproval;
use Laravel\Ai\Responses\AgentResponse;

FileAssistant::fake([
    AgentResponse::fakeWithPendingApprovals([
        new PendingApproval(
            id: 'call_abc',
            tool: 'DeleteFile',
            arguments: ['path' => 'invoice.pdf'],
            reason: 'This will permanently delete a file.',
        ),
    ]),
]);

$response = (new FileAssistant)->prompt('Delete the invoice.');

$response->hasPendingApprovals(); // true
```

此外，您可以模拟包含推理的响应。假的会发出推理事件，因此推理也会在流式运行中报告：

```php
use Laravel\Ai\Responses\AgentResponse;

SalesCoach::fake([
    AgentResponse::fakeWithReasoning('They asked about pricing.', 'Plans start at $10.'),
]);

$response = (new SalesCoach)->stream('What does it cost?');

foreach ($response as $event) {
    // ...
}

$response->reasoning; // 'They asked about pricing.'
```

> **注意：** 当在返回结构化输出的代理上调用`Agent::fake()`并且未明确提供虚假输出时，Laravel将自动生成与代理定义的输出模式匹配的虚假数据。

提示代理后，您可以对收到的提示做出断言：

```php
use Laravel\Ai\Prompts\AgentPrompt;

SalesCoach::assertPrompted('Analyze this...');

SalesCoach::assertPrompted(function (AgentPrompt $prompt) {
    return $prompt->contains('Analyze');
});

SalesCoach::assertPromptedTimes(3);

SalesCoach::assertNotPrompted('Missing prompt');

SalesCoach::assertNeverPrompted();
```

当断言批准继续时，您可以检查提示的批准决定：

```php
use Laravel\Ai\Approvals\Decisions;
use Laravel\Ai\Prompts\AgentPrompt;

FileAssistant::fake();

(new FileAssistant)->prompt(Decisions::from([
    'call_abc' => true,
]));

FileAssistant::assertPrompted(function (AgentPrompt $prompt) {
    return $prompt->hasApprovalDecisions()
        && $prompt->approvalDecisions->get('call_abc')->isApproved();
});
```

对于排队代理调用，请使用排队断言方法：

```php
use Laravel\Ai\QueuedAgentPrompt;

SalesCoach::assertQueued('Analyze this...');

SalesCoach::assertQueued(function (QueuedAgentPrompt $prompt) {
    return $prompt->contains('Analyze');
});

SalesCoach::assertNotQueued('Missing prompt');

SalesCoach::assertNeverQueued();
```

为了确保所有代理调用都有相应的假响应，您可以使用`preventStrayPrompts`。如果在没有定义假响应的情况下调用代理，则会抛出异常：

```php
SalesCoach::fake()->preventStrayPrompts();
```

<a name="testing-images"></a>
### 图片

可以通过调用`Image`类上的`fake`方法来模拟图像生成。一旦图像被模拟，就可以根据记录的图像生成提示执行各种断言：

```php
use Laravel\Ai\Image;
use Laravel\Ai\Prompts\ImagePrompt;
use Laravel\Ai\Prompts\QueuedImagePrompt;

// Automatically generate a fixed response for every prompt...
Image::fake();

// Provide a list of prompt responses...
Image::fake([
    base64_encode($firstImage),
    base64_encode($secondImage),
]);

// Dynamically handle prompt responses based on the incoming prompt...
Image::fake(function (ImagePrompt $prompt) {
    return base64_encode('...');
});
```

生成图像后，您可以对收到的提示做出断言：

```php
Image::assertGenerated(function (ImagePrompt $prompt) {
    return $prompt->contains('sunset') && $prompt->isLandscape();
});

Image::assertNotGenerated(
    fn (ImagePrompt $prompt) => $prompt->contains('Missing prompt')
);

Image::assertNothingGenerated();
```

对于排队图像生成，请使用排队断言方法：

```php
Image::assertQueued(
    fn (QueuedImagePrompt $prompt) => $prompt->contains('sunset')
);

Image::assertNotQueued(
    fn (QueuedImagePrompt $prompt) => $prompt->contains('Missing prompt')
);

Image::assertNothingQueued();
```

为了确保所有图像生成都有相应的假响应，您可以使用`preventStrayImages`。如果在没有定义假响应的情况下生成图像，则会抛出异常：

```php
Image::fake()->preventStrayImages();
```

<a name="testing-audio"></a>
### 音频

可以通过调用`Audio`类上的`fake`方法来模拟音频生成。一旦音频被模拟，就可以针对录制的音频生成提示执行各种断言：

```php
use Laravel\Ai\Audio;
use Laravel\Ai\Prompts\AudioPrompt;
use Laravel\Ai\Prompts\QueuedAudioPrompt;

// Automatically generate a fixed response for every prompt...
Audio::fake();

// Provide a list of prompt responses...
Audio::fake([
    base64_encode($firstAudio),
    base64_encode($secondAudio),
]);

// Dynamically handle prompt responses based on the incoming prompt...
Audio::fake(function (AudioPrompt $prompt) {
    return base64_encode('...');
});
```

生成音频后，您可以对收到的提示做出断言：

```php
Audio::assertGenerated(function (AudioPrompt $prompt) {
    return $prompt->contains('Hello') && $prompt->isFemale();
});

Audio::assertNotGenerated(
    fn (AudioPrompt $prompt) => $prompt->contains('Missing prompt')
);

Audio::assertNothingGenerated();
```

对于排队音频生成，请使用排队断言方法：

```php
Audio::assertQueued(
    fn (QueuedAudioPrompt $prompt) => $prompt->contains('Hello')
);

Audio::assertNotQueued(
    fn (QueuedAudioPrompt $prompt) => $prompt->contains('Missing prompt')
);

Audio::assertNothingQueued();
```

为了确保所有音频生成都有相应的假响应，您可以使用`preventStrayAudio`。如果生成音频时没有定义假响应，则会抛出异常：

```php
Audio::fake()->preventStrayAudio();
```

<a name="testing-transcriptions"></a>
### 转录

可以通过调用`Transcription`类上的`fake`方法来模拟转录代。一旦转录被模拟，就可以针对记录的转录生成提示执行各种断言：

```php
use Laravel\Ai\Transcription;
use Laravel\Ai\Prompts\TranscriptionPrompt;
use Laravel\Ai\Prompts\QueuedTranscriptionPrompt;

// Automatically generate a fixed response for every prompt...
Transcription::fake();

// Provide a list of prompt responses...
Transcription::fake([
    'First transcription text.',
    'Second transcription text.',
]);

// Dynamically handle prompt responses based on the incoming prompt...
Transcription::fake(function (TranscriptionPrompt $prompt) {
    return 'Transcribed text...';
});
```

生成转录后，您可以对收到的提示做出断言：

```php
Transcription::assertGenerated(function (TranscriptionPrompt $prompt) {
    return $prompt->language === 'en' && $prompt->isDiarized();
});

Transcription::assertNotGenerated(
    fn (TranscriptionPrompt $prompt) => $prompt->language === 'fr'
);

Transcription::assertNothingGenerated();
```

对于排队转录生成，请使用排队断言方法：

```php
Transcription::assertQueued(
    fn (QueuedTranscriptionPrompt $prompt) => $prompt->isDiarized()
);

Transcription::assertNotQueued(
    fn (QueuedTranscriptionPrompt $prompt) => $prompt->language === 'fr'
);

Transcription::assertNothingQueued();
```

为了确保所有转录代都有相应的假响应，您可以使用`preventStrayTranscriptions`。如果在没有定义虚假响应的情况下生成转录，则会引发异常：

```php
Transcription::fake()->preventStrayTranscriptions();
```

<a name="testing-embeddings"></a>
### 嵌入

嵌入代可以通过调用`Embeddings`类上的`fake`方法来模拟。一旦嵌入被模拟，就可以针对记录的嵌入生成提示执行各种断言：

```php
use Laravel\Ai\Embeddings;
use Laravel\Ai\Prompts\EmbeddingsPrompt;
use Laravel\Ai\Prompts\QueuedEmbeddingsPrompt;

// Automatically generate fake embeddings of the proper dimensions for every prompt...
Embeddings::fake();

// Provide a list of prompt responses...
Embeddings::fake([
    [$firstEmbeddingVector],
    [$secondEmbeddingVector],
]);

// Dynamically handle prompt responses based on the incoming prompt...
Embeddings::fake(function (EmbeddingsPrompt $prompt) {
    return array_map(
        fn () => Embeddings::fakeEmbedding($prompt->dimensions),
        $prompt->inputs
    );
});
```

生成嵌入后，您可以对收到的提示做出断言：

```php
Embeddings::assertGenerated(function (EmbeddingsPrompt $prompt) {
    return $prompt->contains('Laravel') && $prompt->dimensions === 1536;
});

Embeddings::assertNotGenerated(
    fn (EmbeddingsPrompt $prompt) => $prompt->contains('Other')
);

Embeddings::assertNothingGenerated();
```

对于排队嵌入生成，请使用排队断言方法：

```php
Embeddings::assertQueued(
    fn (QueuedEmbeddingsPrompt $prompt) => $prompt->contains('Laravel')
);

Embeddings::assertNotQueued(
    fn (QueuedEmbeddingsPrompt $prompt) => $prompt->contains('Other')
);

Embeddings::assertNothingQueued();
```

为了确保所有嵌入代都有相应的假响应，您可以使用`preventStrayEmbeddings`。如果在没有定义假响应的情况下生成嵌入，则会引发异常：

```php
Embeddings::fake()->preventStrayEmbeddings();
```

<a name="testing-reranking"></a>
### 重新排名

可以通过调用`Reranking`类上的`fake`方法来模拟重新排序操作：

```php
use Laravel\Ai\Reranking;
use Laravel\Ai\Prompts\RerankingPrompt;
use Laravel\Ai\Responses\Data\RankedDocument;

// Automatically generate a fake reranked responses...
Reranking::fake();

// Provide custom responses...
Reranking::fake([
    [
        new RankedDocument(index: 0, document: 'First', score: 0.95),
        new RankedDocument(index: 1, document: 'Second', score: 0.80),
    ],
]);
```

重新排名后，您可以对所执行的操作做出断言：

```php
Reranking::assertReranked(function (RerankingPrompt $prompt) {
    return $prompt->contains('Laravel') && $prompt->limit === 5;
});

Reranking::assertNotReranked(
    fn (RerankingPrompt $prompt) => $prompt->contains('Django')
);

Reranking::assertNothingReranked();
```

<a name="testing-classification"></a>
### 分类

可以通过调用`Classification`类上的`fake`方法来模拟分类。如果没有提供自定义答案，Laravel将自动生成与每个问题的形状相匹配的答案：

```php
use Laravel\Ai\Classification;
use Laravel\Ai\Prompts\ClassificationPrompt;
use Laravel\Ai\Responses\Data\BooleanAnswer;
use Laravel\Ai\Responses\Data\ChoiceAnswer;

// Automatically generate fake answers...
Classification::fake();

// Provide answers for specific questions...
Classification::fake([
    [
        'urgent' => new BooleanAnswer(0.94),
        'department' => new ChoiceAnswer('technical', [
            'billing' => 0.08,
            'technical' => 0.87,
            'sales' => 0.05,
        ], confidence: 0.82),
    ],
]);

// Build answers from the prompt...
Classification::fake(fn (ClassificationPrompt $prompt) => [
    'urgent' => new BooleanAnswer($prompt->contains('ASAP') ? 1.0 : 0.0),
]);
```

从虚假响应中省略的问题仍然会收到生成的答案，因此您的测试只需要提供它们所断言所反对的答案。

分类后，您可以对所执行的操作做出断言：

```php
Classification::assertClassified(function (ClassificationPrompt $prompt) {
    return $prompt->contains('refund') && $prompt->asks('department');
});

Classification::assertNotClassified(
    fn (ClassificationPrompt $prompt) => $prompt->asks('sentiment')
);

Classification::assertNothingClassified();
```

<a name="testing-files"></a>
### 文件

文件操作可以通过调用`Files`类上的`fake`方法来模拟：

```php
use Laravel\Ai\Files;

Files::fake();
```

一旦文件操作被模拟，您就可以对发生的上传和删除做出断言：

```php
use Laravel\Ai\Contracts\Files\StorableFile;
use Laravel\Ai\Files\Document;

// Store files...
Document::fromString('Hello, Laravel!', mimeType: 'text/plain')
    ->as('hello.txt')
    ->put();

// Make assertions...
Files::assertStored(fn (StorableFile $file) =>
    (string) $file === 'Hello, Laravel!' &&
        $file->mimeType() === 'text/plain'
);

Files::assertNotStored(fn (StorableFile $file) =>
    (string) $file === 'Hello, World!'
);

Files::assertNothingStored();
```

为了断言不删除文件，您可以传递文件 ID：

```php
Files::assertDeleted('file-id');
Files::assertNotDeleted('file-id');
Files::assertNothingDeleted();
```

<a name="testing-vector-stores"></a>
### 矢量存储后端

向量存储操作可以通过调用`Stores`类上的`fake`方法来模拟。造假店铺也会自动造假[文件操作](#files)：

```php
use Laravel\Ai\Stores;

Stores::fake();
```

一旦存储后端操作被模拟，您可以对创建或删除的存储后端做出断言：

```php
use Laravel\Ai\Stores;

// Create store...
$store = Stores::create('Knowledge Base');

// Make assertions...
Stores::assertCreated('Knowledge Base');

Stores::assertCreated(fn (string $name, ?string $description) =>
    $name === 'Knowledge Base'
);

Stores::assertNotCreated('Other Store');

Stores::assertNothingCreated();
```

为了断言不删除存储后端，您可以提供存储后端 ID：

```php
Stores::assertDeleted('store_id');
Stores::assertNotDeleted('other_store_id');
Stores::assertNothingDeleted();
```

要断言文件已从存储中添加或删除，请在给定的`Store`实例上使用断言方法：

```php
Stores::fake();

$store = Stores::get('store_id');

// Add / remove files...
$store->add('added_id');
$store->remove('removed_id');

// Make assertions...
$store->assertAdded('added_id');
$store->assertRemoved('removed_id');

$store->assertNotAdded('other_file_id');
$store->assertNotRemoved('other_file_id');
```

如果文件存储在提供者的[文件存储](#files)中并在同一请求中添加到向量存储中，您可能不知道该文件的提供者 ID。在这种情况下，您可以将闭包传递给`assertAdded`方法来对添加的文件的内容进行断言：

```php
use Laravel\Ai\Contracts\Files\StorableFile;
use Laravel\Ai\Files\Document;

$store->add(Document::fromString('Hello, World!', 'text/plain')->as('hello.txt'));

$store->assertAdded(fn (StorableFile $file) => $file->name() === 'hello.txt');
$store->assertAdded(fn (StorableFile $file) => $file->content() === 'Hello, World!');
```

<a name="events"></a>
## 事件

LaravelAI SDK调度多种[事件](/docs/{{version}}/events)，包括：

- `AddingFileToStore`
- `AddingFileToStoreFailed`
- `AgentFailed`
- `AgentFailedOver`
- `AgentPrompted`
- `AgentStreamed`
- `AudioFailed`
- `AudioGenerated`
- `ClassificationFailed`
- `Classified`
- `Classifying`
- `CreatingStore`
- `CreatingStoreFailed`
- `EmbeddingsFailed`
- `EmbeddingsGenerated`
- `FileAddedToStore`
- `FileDeleted`
- `FileRemovedFromStore`
- `FileStored`
- `GeneratingAudio`
- `GeneratingEmbeddings`
- `GeneratingImage`
- `GeneratingTranscription`
- `ImageFailed`
- `ImageGenerated`
- `InvokingTool`
- `PromptingAgent`
- `ProviderFailedOver`
- `RemovingFileFromStore`
- `RemovingFileFromStoreFailed`
- `Reranked`
- `Reranking`
- `RerankingFailed`
- `StartingStep`
- `StepCompleted`
- `StepFailed`
- `StoreCreated`
- `StoreDeleted`
- `StoringFile`
- `StoringFileFailed`
- `StreamingAgent`
- `ToolApprovalRequested`
- `ToolApprovalResolved`
- `ToolFailed`
- `ToolInvoked`
- `TranscriptionFailed`
- `TranscriptionGenerated`

您可以监听这些事件中的任何一个来记录或存储 AI SDK 使用信息。
