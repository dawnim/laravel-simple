# AI SDK

Laravel Go v0.7.0 中文文档 · [英文原文](../en/laravel-go/ai.md)

- [简介](#introduction)
- [配置](#configuration)
    - [Laravel Cloud](#laravel-cloud)
    - [Anthropic](#anthropic)
    - [OpenAI](#openai)
    - [Gemini](#gemini)
    - [ElevenLabs](#elevenlabs)
    - [xAI](#xai)
    - [TypeSafe](#typesafe)
    - [Ollama](#ollama)
    - [默认模型](#default-models)
    - [服务商与故障切换](#providers-and-failover)
    - [运行时服务商与用户密钥](#runtime-providers-and-user-keys)
    - [自定义服务商](#custom-providers)
- [提示词](#prompts)
    - [请求选项](#prompt-options)
    - [附件](#attachments)
- [智能体](#agents)
    - [定义智能体](#defining-agents)
    - [调用智能体](#invoking-agents)
        - [读取响应](#inspecting-the-response)
        - [用量与执行步骤](#token-usage-and-steps)
        - [从处理器返回响应](#returning-responses-from-handlers)
    - [提示词缓存](#prompt-caching)
- [流式响应](#streaming)
    - [HTTP 流](#http-streams)
    - [在 Go 中读取流](#consuming-streams-in-go)
    - [广播流](#broadcasting-streams)
- [保存会话](#storing-conversations)
    - [管理会话](#managing-conversations)
    - [会话中的附件](#attachments-in-stored-conversations)
    - [限制加载消息数](#limiting-loaded-messages)
    - [清理旧会话](#pruning-old-conversations)
    - [添加元数据](#attaching-metadata)
    - [数据表](#database-tables)
- [结构化输出](#structured-output)
    - [临时结构化输出](#ad-hoc-structured-output)
    - [枚举与字段说明](#enums-and-field-descriptions)
    - [校验模型输出](#validating-model-output)
- [工具](#tools)
    - [定义工具](#defining-tools)
        - [访问服务与数据库](#accessing-services-and-the-database)
        - [工具上下文](#tool-context)
    - [并发与错误处理](#concurrency-and-errors)
    - [子智能体](#sub-agents)
    - [动态工具与服务商工具](#dynamic-and-provider-tools)
        - [动态工具](#dynamic-tools)
        - [服务商工具](#provider-tools)
    - [工具选择与修复](#tool-choice-and-repair)
- [控制执行循环](#controlling-the-step-loop)
    - [步骤准备与停止条件](#preparing-steps-and-stop-conditions)
    - [裁剪消息](#pruning-messages)
    - [步骤中间件](#step-middleware)
- [工具审批](#tool-approvals)
    - [要求审批](#requiring-approval)
    - [检查与恢复审批](#inspecting-and-resuming-approvals)
    - [完整审批流程](#complete-approval-flow)
    - [结合工作流审批](#combining-approvals-with-workflows)
- [图像](#images)
    - [生成与编辑图像](#generating-and-editing-images)
        - [编辑图像](#editing-images)
        - [返回多张图像](#returning-multiple-images)
        - [图像服务商与故障切换](#image-providers-and-failover)
    - [存储图像](#storing-images)
- [语音](#audio)
    - [合成语音](#generating-speech)
    - [存储音频](#storing-audio)
- [语音转写](#transcriptions)
    - [转写录音](#transcribing-audio)
    - [区分说话人](#speaker-diarization)
- [向量嵌入](#embeddings)
    - [生成向量](#generating-embeddings)
        - [批量生成向量](#embedding-multiple-inputs)
        - [区分文档与查询](#document-and-query-hints)
        - [单次请求的服务商与参数](#per-request-embedding-options)
        - [兼容 OpenAI 的接口](#openai-compatible-embedding-endpoints)
    - [多模态向量](#multimodal-embeddings)
    - [查询向量](#querying-embeddings)
    - [相似度检索工具](#similarity-search-tool)
    - [缓存向量](#caching-embeddings)
    - [分批与流式处理](#batching-and-streaming)
- [内容分类](#classification)
    - [是非判断](#yes-no-decisions)
    - [选择分类](#choosing-an-option)
    - [分级评分](#rating-on-a-scale)
    - [一次提出多个问题](#asking-multiple-questions)
    - [分类结果结构体](#typed-classification-structs)
    - [多模态与结构化输入](#multimodal-and-structured-inputs)
    - [分类服务商与故障切换](#classification-providers-and-failover)
- [事件与追踪](#events-and-tracing)
- [测试](#testing)
    - [测试智能体](#testing-agents)
        - [模拟多步工具调用](#scripting-multi-step-tool-runs)
        - [模拟指定智能体与服务商](#faking-specific-agents-and-providers)
    - [测试图像](#testing-images)
    - [测试语音](#testing-audio)
    - [测试转写](#testing-transcriptions)
    - [测试向量](#testing-embeddings)
    - [测试分类](#testing-classification)

<a name="introduction"></a>
## 简介

`go.laravel.com/ai` 统一处理文本、工具、结构化输出、流式响应、图像、语音、向量和内容分类。调用 `ai.Prompt` 即可发起一次请求，传入 HTTP 请求、任务或命令的上下文。

```go
res, err := ai
    Prompt("Summarize this changelog in two bullets.").
    Run(ctx)

if err != nil {
	return err
}

// res.Text                -> the model's reply
// res.Usage.TotalTokens() -> total tokens used
```

需要多轮会话时，可在 `agents/` 中用 `ai.Agent` 定义智能体。通过工具访问业务数据，使用 `Output[T]()` 约束输出，按需开启流式响应或保存会话。

<a name="configuration"></a>
## 配置

应用启动时从环境变量读取服务商配置。`AI_PROVIDER` 指定默认文本服务商。向量、分类、图像、语音和转写可以独立配置。

```env
AI_PROVIDER=laravel-cloud
AI_EMBEDDINGS_PROVIDER=laravel-cloud
AI_CLASSIFICATION_PROVIDER=laravel-cloud
AI_IMAGES_PROVIDER=gemini
AI_AUDIO_PROVIDER=openai
AI_TRANSCRIPTION_PROVIDER=openai
```

未配置时，文本、向量和分类默认使用 Laravel Cloud，图片使用 Gemini，语音和转写使用 OpenAI。Go 代码通过 `config.Config` 的 `AI` 字段访问这些配置。

<a name="laravel-cloud"></a>
### Laravel Cloud

[模型网关](https://laravel.com/cloud/docs/model-gateway)用同一把密钥访问多家服务商，共享余额，可按密钥设置月度限额。Laravel Cloud 绑定网关后自动注入密钥，控制台可查看用量。本地从控制台或 CLI 创建密钥并写入 `.env`。

```env
LARAVEL_CLOUD_MODEL_GATEWAY_API_KEY=your-gateway-key
```

模型标识采用 `服务商/模型`。Claude 使用 Anthropic Messages，其他文本模型使用无状态 Open Responses。网关默认地址为 `https://gateway.laravel.cloud`，可通过 `LARAVEL_CLOUD_MODEL_GATEWAY_URL` 修改。`LARAVEL_CLOUD_MODEL`、`LARAVEL_CLOUD_CHEAPEST_MODEL`、`LARAVEL_CLOUD_SMARTEST_MODEL` 控制文本型号，`LARAVEL_CLOUD_EMBEDDING_MODEL`、`LARAVEL_CLOUD_EMBEDDING_DIMENSIONS` 和 `LARAVEL_CLOUD_CLASSIFICATION_MODEL` 控制向量与分类。

> [!NOTE]
> 网关不会抓取远程 URL。附件请传入字节、文件路径、存储路径或上传对象。

<a name="anthropic"></a>
### Anthropic

使用 Messages API 时，将 `AI_PROVIDER` 设为 `anthropic` 并填写密钥。

```env
AI_PROVIDER=anthropic
ANTHROPIC_API_KEY=sk-ant-...
ANTHROPIC_MODEL=claude-sonnet-5-5
```

`ANTHROPIC_URL` 默认指向 `https://api.anthropic.com`，`ANTHROPIC_VERSION` 默认为 `2023-06-01`。可用 `ANTHROPIC_CHEAPEST_MODEL` 和 `ANTHROPIC_SMARTEST_MODEL` 覆盖模型。

<a name="openai"></a>
### OpenAI

配置密钥后即可调用 Responses、向量、图像、语音和转写接口。

```env
AI_PROVIDER=openai
OPENAI_API_KEY=sk-...
OPENAI_MODEL=gpt-6.2-sol
```

`OPENAI_URL` 默认为 `https://api.openai.com/v1`。可设置 `OPENAI_ORGANIZATION`、`OPENAI_PROJECT`、`OPENAI_CHEAPEST_MODEL`、`OPENAI_SMARTEST_MODEL`、`OPENAI_EMBEDDING_MODEL`、`OPENAI_EMBEDDING_DIMENSIONS`、`OPENAI_IMAGE_MODEL`、`OPENAI_AUDIO_MODEL` 和 `OPENAI_TRANSCRIPTION_MODEL`。

<a name="gemini"></a>
### Gemini

Gemini 支持文本、向量、分类、图像、语音和转写。

```env
AI_PROVIDER=gemini
GEMINI_API_KEY=...
GEMINI_MODEL=gemini-4-hydrogen
```

`GEMINI_URL` 默认指向 `https://generativelanguage.googleapis.com`。其他选项包括 `GEMINI_CHEAPEST_MODEL`、`GEMINI_SMARTEST_MODEL`、`GEMINI_EMBEDDING_MODEL`、`GEMINI_EMBEDDING_DIMENSIONS`、`GEMINI_CLASSIFICATION_MODEL`、`GEMINI_IMAGE_MODEL`、`GEMINI_AUDIO_MODEL` 和 `GEMINI_TRANSCRIPTION_MODEL`。

<a name="elevenlabs"></a>
### ElevenLabs

仅提供语音合成与转写。服务商名称为 `eleven`。

```env
AI_AUDIO_PROVIDER=eleven
AI_TRANSCRIPTION_PROVIDER=eleven
ELEVENLABS_API_KEY=your-api-key
```

`ELEVENLABS_AUDIO_MODEL` 和 `ELEVENLABS_TRANSCRIPTION_MODEL` 指定模型，`ELEVENLABS_URL` 指定接口地址。

<a name="xai"></a>
### xAI

将文本或图像服务商设为 `xai` 即可使用 Grok。

```env
AI_PROVIDER=xai
AI_IMAGES_PROVIDER=xai
XAI_API_KEY=xai-...
```

`XAI_URL` 默认为 `https://api.x.ai/v1`。可覆盖 `XAI_MODEL`、`XAI_CHEAPEST_MODEL`、`XAI_SMARTEST_MODEL` 和 `XAI_IMAGE_MODEL`。

<a name="typesafe"></a>
### TypeSafe

使用 Jev 分类模型时设置 `TYPESAFE_API_KEY`，可用 `TYPESAFE_URL` 自定义地址。该服务商仅支持分类。

```env
AI_CLASSIFICATION_PROVIDER=typesafe
TYPESAFE_API_KEY=your-api-key
TYPESAFE_CLASSIFICATION_MODEL=jev-1.14.0
```

<a name="ollama"></a>
### Ollama

在本地运行模型时可省略密钥。需要时可设置 `OLLAMA_API_KEY`、`OLLAMA_CHEAPEST_MODEL` 和 `OLLAMA_SMARTEST_MODEL`。

```env
AI_PROVIDER=ollama
OLLAMA_URL=http://localhost:11434/v1
OLLAMA_MODEL=llama3.2
OLLAMA_EMBEDDING_MODEL=nomic-embed-text
```

<a name="default-models"></a>
### 默认模型

`.Model(...)` 接受 `ai.Cheapest`、`ai.Balanced` 或 `ai.Smartest`，省略时使用均衡档。切换服务商时框架按档位选择对应模型。

**文本模型**

<div style="overflow-x: auto; white-space: nowrap;">

| 服务商 | 经济 | 均衡 | 高性能 |
| --- | --- | --- | --- |
| Laravel Cloud | `anthropic/claude-haiku-5-5` | `anthropic/claude-sonnet-5-5` | `anthropic/claude-fable-5-2` |
| Anthropic | `claude-haiku-5-5` | `claude-sonnet-5-5` | `claude-fable-5-2` |
| OpenAI | `gpt-6-luna` | `gpt-6.2-sol` | `gpt-6.3-astra` |
| Gemini | `gemini-3.5-flash-lite` | `gemini-4-hydrogen` | `gemini-4-carbon` |
| xAI | `grok-4.20-non-reasoning` | `grok-4.7` | `grok-4.7` |
| Ollama | `llama3.2` | `llama3.2` | `llama3.2` |

</div>

**图像、语音与转写模型**

<div style="overflow-x: auto; white-space: nowrap;">

| 服务商 | 图像 | 语音 | 转写 |
| --- | --- | --- | --- |
| OpenAI | `gpt-image-2.6-flare` | `gpt-4o-mini-tts` | `gpt-transcribe` |
| Gemini | `gemini-nano-banana-3` | `gemini-3.8-flash-lite-tts` | `gemini-3.5-transcribe` |
| ElevenLabs | - | `eleven_multilingual_v2` | `scribe_v2` |
| xAI | `grok-imagine-image-2.0` | - | - |

</div>

**嵌入模型**

<div style="overflow-x: auto; white-space: nowrap;">

| 服务商 | 模型 |
| --- | --- |
| Laravel Cloud | `amazon/nova-2-multimodal-embeddings` |
| OpenAI | `text-embedding-3-small` |
| Gemini | `gemini-embedding-2` |
| Ollama | `nomic-embed-text` |

</div>

**分类模型**

<div style="overflow-x: auto; white-space: nowrap;">

| 服务商 | 模型 |
| --- | --- |
| Laravel Cloud | `cloudflare/clef-2` |
| TypeSafe | `jev-1.14.0` |
| Gemini | `gemini-decision-2` |

</div>

指定具体型号时，使用 `ai.ModelID`。

```go
res, err := ai.Prompt("Draft a changelog entry.").
	Provider(ai.Provider("laravel-cloud")).
	Model(ai.ModelID("openai/gpt-6.2-sol")).
	Run(r)
```

<a name="providers-and-failover"></a>
### 服务商与故障切换

`ai.Provider(name)` 为本次请求指定服务商。使用 `.Failover(...)` 按顺序设置备用服务商。

```go
res, err := ai.Prompt("Summarize the incident timeline.").
	Failover(
		ai.Provider("anthropic").WithModel(ai.Balanced),
		ai.Provider("openai").WithModel(ai.Balanced),
		ai.Provider("gemini").WithModel(ai.Balanced),
	).
	Run(r)
```

限流、过载、额度不足、超时或 `5xx` 才会触发切换。参数错误或凭据无效会直接失败。执行过本地工具或已向客户端发送流式内容后，框架停止切换，避免重复执行和输出不一致。

<a name="runtime-providers-and-user-keys"></a>
### 运行时服务商与用户密钥

租户自带密钥或使用专属接口时，运行时创建服务商实例。

```go
res, err := ai.Prompt("Analyze these quarterly numbers.").
	Provider(ai.OpenAI(tenant.OpenAIKey).WithModel(ai.Smartest)).
	Run(r)
```

各内置服务商均提供构造函数。

```go
ai.Anthropic(apiKey)
ai.OpenAI(apiKey)
ai.Gemini(apiKey)
ai.LaravelCloud(apiKey)
ai.XAI(apiKey)
ai.ElevenLabs(apiKey)
ai.TypeSafe(apiKey)
ai.Ollama("http://gpu.internal:11434/v1")
ai.OpenAICompatible("https://api.groq.com/openai/v1", groqKey)
```

实例支持 `.WithModel`、`.BaseURL`、`.Header` 和 `.Option`，也可加入 `ai.Failover`。

<a name="custom-providers"></a>
### 自定义服务商

实现 `ai.TextProvider` 后，在 `laravel.Options.AIProviders` 或扩展包的 `Registrar.AIProvider` 中注册。

```go
// bootstrap/app.go
laravel.Options{
	AIProviders: map[string]ai.TextProvider{
		"bedrock": bedrock.New(cfg),
	},
}
```

可用 `AI_PROVIDER=bedrock` 或 `ai.Provider("bedrock")` 选择。动态配置通过 `Options.AIDrivers` 或 `Registrar.AIDriver` 注册工厂并由 `ai.Driver` 创建。临时文本服务商用 `ai.Custom` 包装，向量、分类和媒体服务商用 `ai.CustomService`。

<a name="prompts"></a>
## 提示词

单次任务用 `ai.Prompt` 创建请求，调用 `.Run(ctx)` 或 `.Stream(ctx)` 执行。`ai.Pending[T]` 的配置方法返回新副本，多个请求可共享同一份基础配置。

```go
res, err := ai.Prompt("Rewrite this paragraph in plain English: " + draft).
	Instructions("Preserve technical accuracy while cutting jargon.").
	Run(r)
```

<a name="prompt-options"></a>
### 请求选项

在提示词或智能体上调整采样、预算、推理强度、请求头、超时和专属参数。

```go
res, err := ai.Prompt("Design a partitioning strategy for this schema.").
	Instructions("Explain tradeoffs concisely.").
	Model(ai.Smartest).
	Reasoning(ai.ReasoningHigh).
	MaxOutputTokens(2048).
	StopSequences("---").
	Seed(42).
	Timeout(45 * time.Second).
	Header("X-Request-Source", "architecture-review").
	Run(r)
```

支持采样的模型还可设置 `.Temperature` 和 `.TopP`，不支持时自动忽略。Gemini 将思考用量计入 `MaxOutputTokens`，需为最终回答留足空间。自行维护多轮历史时，用 `.Messages` 依次提供系统、用户和助手消息。

```go
res, err := ai.Prompt("What else should I pack?").
	Messages(
		ai.UserMessage("I am flying to Tokyo in November."),
		ai.AssistantMessage("Pack layers and a compact umbrella."),
	).
	Run(r)
```

<a name="attachments"></a>
### 附件

用 `.Attach` 发送图片、PDF、音频或文档。内存数据使用 `ai.FromBytes`，远程文件使用 `ai.FromURL`。

```go
res, err := ai.Prompt("Extract the invoice total from this PDF.").
	Attach(ai.FromBytes(pdfBytes, "application/pdf")).
	Run(ctx)

description, err := ai.Prompt("Describe what is shown in this screenshot.").
	Attach(ai.FromURL("https://example.com/screen.png", "image/png")).
	Run(ctx)
```

从[存储磁盘](filesystem.md)或应用根目录加载文件时，框架按路径推断文件名和媒体类型，执行请求时才读取内容。

```go
res, err := ai.Prompt("Summarize the line items on this invoice.").
	Attach(ai.FromStorage("invoices/2026-04.pdf")).
	Run(ctx)

report := ai.FromDisk("s3", "reports/q1.pdf")
terms := ai.FromPath("resources/terms.pdf")
```

用 `ai.FromUpload` 处理表单上传的 `*web.Upload`。

```go
res, err := ai.Prompt("List every line item and the total.").
	Attach(ai.FromUpload(in.Receipt)).
	Run(r)
```

调用 `.Name` 和 `.ContentType` 可覆盖文件名和媒体类型。

```go
invoice := ai.FromStorage("exports/42.bin").
	Name("invoice-42.pdf").
	ContentType("application/pdf")
```

<a name="agents"></a>
## 智能体

用 `ai.Agent` 把指令、工具、模型、中间件与输出结构放在一起，在处理器、队列、命令和工作流中复用。

<a name="defining-agents"></a>
### 定义智能体

通常将 `agents/` 与 `handlers/`、`models/` 并列，专用工具放在智能体旁，共用工具可放进 `tools/`。`ai.Definition[T]` 不可变，可作为包级变量，也可由函数根据业务参数创建。

```go
// agents/support.go
package agents

import "go.laravel.com/ai"

var SupportCoach = ai.Agent("support-coach").
	Instructions("Help support engineers draft accurate, empathetic customer replies.").
	Model(ai.Balanced).
	MaxSteps(6)

func SupportCoachFor(plan string) ai.Definition[string] {
	return SupportCoach.Instructions(
		"Help support engineers reply to a customer on the " + plan + " plan.",
	)
}
```

<a name="invoking-agents"></a>
### 调用智能体

调用 `.Prompt` 创建本轮请求，按需修改参数或添加[附件](#attachments)，最后调用 `.Run(ctx)`。

```go
res, err := agents.SupportCoach.
	Prompt("Draft a reply explaining our refund window.").
	Run(r)

res, err = agents.SupportCoach.
	Prompt("Review the line items on this invoice.").
	Attach(ai.FromStorage("invoices/2026-04.pdf")).
	Run(r)
```

<a name="inspecting-the-response"></a>
#### 读取响应

`Run` 返回 `*ai.Response[T]`。文本请求的 `Output` 与 `Text` 都是最终文本。结构化请求的 `Output` 是校验通过的结构体，`Text` 是原始 JSON。

```go
res.Output           // T (string or your structured output struct)
res.Text             // Final assistant text
res.Reasoning        // Model reasoning summary, if any
res.Citations        // Web citations returned by hosted search tools
res.ToolCalls        // All tool calls requested across the run
res.ToolResults      // All tool results returned across the run
res.Messages         // Full message transcript for the turn
res.FinishReason     // ai.FinishStop, ai.FinishToolCalls, ai.FinishLength, ...
res.StoppedBy        // ai.StoppedNatural, ai.StoppedCondition, ai.StoppedAwaitingApproval, ...
res.Provider         // Provider that served the final step
res.Model            // Concrete model ID that answered
res.ConversationID   // Persisted conversation ID when Remember / ForUser is used
```

<a name="token-usage-and-steps"></a>
#### 用量与执行步骤

`res.Usage` 汇总所有步骤。输入包含缓存读写，输出包含推理用量，两者之和为 `TotalTokens()`。

```go
slog.InfoContext(r, "Agent run completed",
	"provider", res.Provider,
	"model", res.Model,
	"input_tokens", res.Usage.InputTokens,
	"output_tokens", res.Usage.OutputTokens,
	"total_tokens", res.Usage.TotalTokens(),
	"steps", len(res.Steps),
	"stopped_by", res.StoppedBy,
)
```

按服务商返回的数据查看缓存读写和推理用量，`UncachedInputTokens()` 排除缓存读写。

```go
cached := res.Usage.CacheReadTokens
uncached := res.Usage.UncachedInputTokens()
```

服务商特有的计费信息保存在每一步的 `RawUsage` 中，可按需解析原始 JSON。

```go
for _, step := range res.Steps {
	if step.RawUsage == nil {
		continue
	}

	var usage struct {
		Speed         string `json:"speed"`
		ServerToolUse struct {
			WebSearchRequests int `json:"web_search_requests"`
		} `json:"server_tool_use"`
	}
	if err := json.Unmarshal(step.RawUsage, &usage); err != nil {
		return web.Fail(err)
	}

	slog.InfoContext(r, "Step finished",
		"step", step.Number,
		"speed", usage.Speed,
		"searches", usage.ServerToolUse.WebSearchRequests,
	)
}
```

未报告用量时该字段为 `nil`。`res.Steps` 按顺序记录已完成步骤，`res.StoppedBy` 说明正常结束、达到上限或等待审批等原因。

<a name="returning-responses-from-handlers"></a>
#### 从处理器返回响应

可自行返回文本、JSON 或 Inertia 页面。`res.Response()` 直接生成 JSON 响应，暂停审批时包含 `awaiting_approval`、`pending_approvals` 和 `approval_token`。

```go
type AskInput struct {
	Question string `json:"question"`
}

func (f *AskInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Question, rule.Required),
	)
}

func Ask(r *web.Request) *web.Response {
	in, err := r.Validate[AskInput]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := agents.SupportCoach.Prompt(in.Question).Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return res.Response()
}
```

`Run(r)` 等待完整结果。要边生成边显示，请使用 [HTTP 流](#http-streams)。

<a name="prompt-caching"></a>
### 提示词缓存

反复发送长指令或大量工具定义时，可在智能体或单次调用中标记缓存。

```go
var DocsAgent = ai.Agent("docs").
	Model(ai.ModelID("anthropic/claude-sonnet-5-5")).
	Instructions(referenceMarkdown).
	Tools(SearchDocs).
	CacheInstructions(true).
	CacheToolDefinitions(true)
```

Anthropic 以及网关上的 Claude 会生成临时 `cache_control` 断点。通过 `res.Usage` 查看缓存读写用量。

<a name="streaming"></a>
## 流式响应

`.Stream(ctx)` 返回惰性加载的 `*ai.Stream[T]`。读取事件或从处理器返回流时才发起网络请求。

<a name="http-streams"></a>
### HTTP 流

在处理器中返回 `stream.Response()`，用 SSE 向浏览器推送事件。

```go
type ChatInput struct {
	Message string `json:"message"`
}

func (f *ChatInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required),
	)
}

func Chat(r *web.Request) *web.Response {
	in, err := r.Validate[ChatInput]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.SupportCoach.Prompt(in.Message).
		Stream(r).
		Response()
}
```

默认事件包括开始、文本增量、工具调用、进度、结果、步骤结束和流结束，数据采用 JSON。

```text
event: stream_start
data: {"type":"stream_start","invocation_id":"...","agent":"support-coach"}

event: text_delta
data: {"type":"text_delta","delta":"Hello"}

event: text_delta
data: {"type":"text_delta","delta":", world!"}

event: stream_end
data: {"type":"stream_end","provider":"anthropic","model":"claude-sonnet-5-5"}
```

现有前端可切换到 [Vercel AI SDK 协议](https://ai-sdk.dev/docs/ai-sdk-ui/stream-protocol)或 [AG-UI](https://docs.ag-ui.com)，分别兼容 `useChat`、`useCompletion` 及 CopilotKit 等客户端。

```go
// Vercel AI SDK stream protocol (sets x-vercel-ai-ui-message-stream: v1)
func ChatVercel(r *web.Request) *web.Response {
	in, err := r.Validate[ChatInput]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.SupportCoach.Prompt(in.Message).
		Stream(r).
		Vercel()
}

// Agent User Interaction (AG-UI) protocol
func ChatAGUI(r *web.Request) *web.Response {
	in, err := r.Validate[ChatInput]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.SupportCoach.Prompt(in.Message).
		Stream(r).
		AGUI()
}
```

默认用会话 ID 作为 `threadId`，每轮生成新的 `runId`。客户端自行传入标识时，在 `AGUI` 前设置这两个值。

```go
type AGUIInput struct {
	Message  string `json:"message"`
	ThreadID string `json:"threadId"`
	RunID    string `json:"runId"`
}

func (f *AGUIInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required),
	)
}

func ChatAGUI(r *web.Request) *web.Response {
	in, err := r.Validate[AGUIInput]()
	if err != nil {
		return web.Fail(err)
	}

	return agents.SupportCoach.Prompt(in.Message).
		Stream(r).
		ThreadID(in.ThreadID).
		RunID(in.RunID).
		AGUI()
}
```

浏览器断开会立即取消上游请求。用 `OnFinish` 结算，`OnError` 记录异常，`OnAbort` 处理断开。最后一个回调收到未取消的上下文，仍可写日志和数据库。

```go
return agents.SupportCoach.Prompt(in.Message).
	Stream(r).
	OnFinish(func(ctx context.Context, res *ai.Response[string]) error {
		return recordUsage(ctx, res.Usage)
	}).
	OnError(func(ctx context.Context, err error) {
		recordFailure(ctx, err)
	}).
	OnAbort(func(ctx context.Context) {
		slog.InfoContext(ctx, "client disconnected mid-stream")
	}).
	Response()
```

<a name="consuming-streams-in-go"></a>
### 在 Go 中读取流

遍历 `stream.Text()` 获取文本增量，提前退出会取消请求并停止后续工具调用。

```go
stream := agents.SupportCoach.Prompt("Explain Go context cancellation.").Stream(ctx)

for delta, err := range stream.Text() {
	if err != nil {
		return err
	}
	fmt.Print(delta)
}
```

遍历 `stream.Events()` 可读取工具调用、进度以及最终的类型化响应。

```go
for ev, err := range stream.Events() {
	if err != nil {
		return err
	}
	switch ev.Kind {
	case ai.StreamEventTextDelta:
		fmt.Print(ev.Delta)
	case ai.StreamEventToolProgress:
		fmt.Printf("\n[progress %s] %s\n", ev.ToolName, ev.Data)
	case ai.StreamEventFinish:
		fmt.Printf("\nTokens used: %d\n", ev.Response.Usage.TotalTokens())
	}
}
```

`ai.StreamEventKind` 覆盖生命周期、文本、推理、工具输入、调用、进度、结果、审批和引用。只需最终响应时调用 `stream.Finish()`。

<a name="broadcasting-streams"></a>
### 广播流

后台任务通过 `stream.Broadcast(ctx, channels...)` 把 `ai.text_delta`、`ai.tool_call` 和 `ai.stream_end` 等事件发往 WebSocket [广播频道](broadcasting.md)，完成后返回最终响应。

```go
ch := broadcast.Private("chats." + chatID)

res, err := agents.SupportCoach.Prompt(message).
	Stream(ctx).
	Broadcast(ctx, ch)
```

<a name="storing-conversations"></a>
## 保存会话

智能体默认无状态。要跨请求保留历史，注册 `ai.CreateTables` 迁移。

```go
// database/migrations/migrations.go
var All = []db.Migration{
	{Name: "2026_01_01_000000_create_ai_tables", Run: ai.CreateTables},
}
```

首轮用 `.ForUser` 指定所有者，后续将返回的 `ConversationID` 与所有者传给 `.Continue`。

```go
// Start a new conversation owned by the signed-in user...
first, err := agents.SupportCoach.Prompt("My invoice #1042 looks wrong.").
	ForUser(ai.OwnerFromContext(r)).
	ConversationTitle("Invoice #1042").
	Run(r)
if err != nil {
	return web.Fail(err)
}

// Continue the same conversation on a later request...
second, err := agents.SupportCoach.Prompt("Can you refund the duplicate charge?").
	Continue(first.ConversationID, ai.OwnerFromContext(r)).
	Run(r)
```

同一接口兼顾新建与续聊时，直接使用 `.Conversation(id, owner)`。

```go
res, err := agents.SupportCoach.Prompt(in.Message).
	Conversation(in.ConversationID, ai.OwnerFromContext(r)).
	Run(r)
```

传入 `ai.Owner` 后，读取、续聊、删除都校验归属，越权访问返回 `*ai.ConversationNotFoundError`，`web.Fail` 映射为 404。每步完成后立即保存消息，后续失败或断线也会保留用户输入与已完成的工具调用。

<a name="managing-conversations"></a>
### 管理会话

`ai.Conversations()` 支持列出会话、查看历史和删除。

```go
owner := ai.OwnerFromContext(r)

// List the user's 20 most recently updated conversations...
convs, err := ai.Conversations().ListFor(r, owner, 20)

// Load one conversation and its messages...
conv, err := ai.Conversations().Find(r, convID, owner)
msgs, err := ai.Conversations().Messages(r, convID, owner)

// Or load only the 50 most recent messages...
recent, err := ai.Conversations().RecentMessages(r, convID, 50, owner)

// Delete a conversation and all of its messages...
err = ai.Conversations().Delete(r, convID, owner)
```

`Find`、`Messages`、`RecentMessages` 与 `Delete` 的 `owner` 参数可选。用户接口应传入所有者，仅在有权跨用户操作的管理工具或任务中省略。

<a name="attachments-in-stored-conversations"></a>
### 会话中的附件

磁盘和本地文件只保存引用，续聊时重新读取。文件被删后，框架告知模型附件不可用并继续。上传对象会随消息存入数据库，大文件宜先[存储](filesystem.md)再用 `ai.FromStorage` 引用。

<a name="limiting-loaded-messages"></a>
### 限制加载消息数

默认读取最近 100 条消息。若截断处拆开了工具调用与结果，框架会移除开头孤立的结果。可在智能体或本轮请求中修改 `MaxConversationMessages`。

```go
var SupportCoach = ai.Agent("support-coach").
	MaxConversationMessages(50)

// Or override it for a single turn...
res, err := SupportCoach.Prompt("What did we decide?").
	Continue(conversationID, ai.OwnerFromContext(r)).
	MaxConversationMessages(25).
	Run(r)
```

<a name="pruning-old-conversations"></a>
### 清理旧会话

在定时任务中调用 `ai.PruneConversations`，删除指定时间前不再活跃的会话及其消息。

```go
// Delete conversations untouched for more than 30 days...
deleted, err := ai.PruneConversations(ctx, 30*24*time.Hour)
```

<a name="attaching-metadata"></a>
### 添加元数据

用 `.Meta(key, value)` 将租户 ID、请求来源等 JSON 元数据写入本轮消息。

```go
res, err := agents.SupportCoach.Prompt(question).
	ForUser(ai.OwnerFromContext(r)).
	Meta("tenant_id", tenant.ID).
	Run(r)
```

<a name="database-tables"></a>
### 数据表

`ai.CreateTables` 创建两张表，主键均为 UUIDv7 字符串。

| 表 | 索引 | 主要字段 |
| --- | --- | --- |
| `agent_conversations` | `(user_id, updated_at)`、`(updated_at)` | `user_id` 所有者、`agent` 智能体、`title` 标题、`pending_state` 待审批状态、`created_at` 和 `updated_at` |
| `agent_conversation_messages` | `(conversation_id, created_at)`、`(user_id)` | `conversation_id` 对应会话主键，`user_id`、`agent`、`role`、`status`、`created_at` 记录发送方与状态 |

标题取自首条提示词或 `.ConversationTitle`。消息角色包括 `system`、`user`、`assistant`、`tool`，状态包括 `completed`、`awaiting_approval`、`failed`。`content` 保存可检索文本，`parts` 保存回放数据。`attachments`、`tool_calls`、`tool_results`、`usage` 和 `meta` 分别保存附件、工具调用与结果、用量及元数据。

<a name="structured-output"></a>
## 结构化输出

`.Output[T]()` 根据结构体标签生成 JSON Schema，保留已配置的指令、工具、中间件与服务商。框架先校验模型响应，再解码到 `res.Output`。也可以直接用 `ai.AgentOf[T]` 定义智能体。

```go
type TicketTriage struct {
	Category string   `json:"category" ai:"enum=billing|bug|feature|other"`
	Priority int      `json:"priority" description:"Urgency from 1 (low) to 5 (critical)" ai:"min=1,max=5"`
	Summary  string   `json:"summary" ai:"min_len=10,max_len=200"`
	Tags     []string `json:"tags" ai:"max_len=5"`
}

var Triager = ai.Agent("ticket-triager").
	Instructions("Classify incoming customer support tickets.").
	Output[TicketTriage]()

res, err := Triager.Prompt(ticket.Body).Run(r)
if err != nil {
	return web.Fail(err)
}

// res.Output has type TicketTriage...
priority := res.Output.Priority
```

<a name="ad-hoc-structured-output"></a>
### 临时结构化输出

一次性提取数据时，使用 `ai.Prompt` 配合 `.Output[T]()`，或直接调用 `ai.Structured[T]`。

```go
res, err := ai.Structured[TicketTriage]("Classify: " + ticket.Body).
	Model(ai.Cheapest).
	Run(r)
```

<a name="enums-and-field-descriptions"></a>
### 枚举与字段说明

用 `json` 指定字段名，`description` 说明用途，`ai` 指定校验规则。

- `enum=a|b|c` 限定字符串取值，`pattern=REGEX` 使用 Go 正则表达式。
- `min`、`max` 约束数值或长度，`min_len`、`max_len` 按字符串码点数或切片元素数计算。
- 指针、`omitempty` 或 `omitzero` 字段默认可选。可用 `required`、`optional` 覆盖。

复杂结构可实现 `ai.SchemaProvider` 的 `Schema() ai.Schema`。

<a name="validating-model-output"></a>
### 校验模型输出

JSON 格式或字段约束不合要求时，框架将错误反馈给模型并重试一次。修复后仍不合格，`Run` 返回 `*ai.InvalidOutputError`。

<a name="tools"></a>
## 工具

模型可通过工具查询数据库或调用业务服务。框架先校验参数，执行 Go 处理函数，再把 JSON 结果交回模型，直到得到最终答复或触发停止条件。

<a name="defining-tools"></a>
### 定义工具

用 `ai.Function[In, Out]` 定义输入和输出。框架根据 `In` 校验参数，将 `Out` 编码为 JSON。

```go
type OrderLookup struct {
	OrderID string `json:"order_id" description:"The order identifier, such as ord_1042"`
}

type OrderSummary struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Total  int64  `json:"total_cents"`
}

var LookupOrder = ai.Function("lookup_order", "Look up an order's current status and total.",
	func(ctx context.Context, in OrderLookup) (OrderSummary, error) {
		order, err := db.Table("orders").
			WhereEq("id", in.OrderID).
			First[OrderSummary](ctx)
		if err != nil {
			return OrderSummary{}, err
		}
		return order, nil
	},
)

var OrderAgent = ai.Agent("order-assistant").
	Instructions("Answer customer questions about their orders.").
	Tools(LookupOrder)
```

<a name="accessing-services-and-the-database"></a>
#### 访问服务与数据库

工具沿用 `Run` 或 `Stream` 的上下文，可使用 `services.From`、当前数据库事务、缓存、存储和 `auth.ID`。在队列或工作流中读取登录用户时，先调用 `auth.WithUser`。

```go
ctx = auth.WithUser(ctx, &user)

res, err := OrderAgent.Prompt("Summarize my recent orders.").Run(ctx)
```

<a name="tool-context"></a>
#### 工具上下文

`ai.ToolContextFrom(ctx)` 提供调用 ID、工具名、执行 ID 与步骤序号。长任务可用 `ai.Progress` 实时报告进度，进度只发送给客户端。

```go
var RunReport = ai.Function("run_report", "Generate a quarterly sales report.",
	func(ctx context.Context, in ReportInput) (ReportResult, error) {
		tc := ai.ToolContextFrom(ctx)
		slog.InfoContext(ctx, "Building sales report",
			"invocation_id", tc.InvocationID,
			"call_id", tc.CallID,
			"step", tc.StepNumber,
		)

		_ = ai.Progress(ctx, map[string]any{"stage": "querying", "percent": 25})
		rows, err := loadSalesRows(ctx, in.Quarter)
		if err != nil {
			return ReportResult{}, err
		}

		_ = ai.Progress(ctx, map[string]any{"stage": "summarizing", "percent": 80})
		return summarizeSales(rows), nil
	},
)
```

<a name="concurrency-and-errors"></a>
### 并发与错误处理

工具默认串行执行。相互独立的只读工具可用 `.ToolConcurrency(n)` 并发执行。

```go
var ResearchAgent = ai.Agent("researcher").
	Tools(SearchDocs, FetchMetrics).
	ToolConcurrency(4)
```

`.Timeout` 设置单个工具的时限。工具返回错误或发生 panic 时，框架触发 `ai.ToolFailed`，并把错误作为 `ai.ToolResult` 交回模型。

<a name="sub-agents"></a>
### 子智能体

`ai.AgentTool` 将智能体暴露为工具。子智能体使用自己的模型、指令和工具，最终结果传回上级，结构化结果自动转为 JSON。

```go
var BillingSpecialist = ai.Agent("billing-specialist").
	Instructions("Investigate billing discrepancies, refunds, and invoice history.").
	Tools(LookupInvoice, LookupRefunds)

var FrontDesk = ai.Agent("front-desk").
	Instructions("Help customers with general questions and delegate billing issues.").
	Tools(
		LookupOrder,
		ai.AgentTool(
			"ask_billing",
			"Investigate billing discrepancies, refunds, and invoice history.",
			BillingSpecialist,
		),
	)
```

<a name="dynamic-and-provider-tools"></a>
### 动态工具与服务商工具

运行时获得的工具定义和由服务商执行的工具都可加入智能体。

<a name="dynamic-tools"></a>
#### 动态工具

MCP 服务或数据库配置的 Webhook 要到运行时才知道结构，可用 `ai.Dynamic` 注册。

```go
mcpTool := ai.Dynamic("query_crm", "Search CRM contacts.", runtimeSchema,
	func(ctx context.Context, args jsontext.Value) (any, error) {
		return callRemoteMCP(ctx, "query_crm", args)
	},
)

res, err := ai.Prompt("Find open deals for Acme Corp.").
	Tools(mcpTool).
	Run(r)
```

<a name="provider-tools"></a>
#### 服务商工具

可同时启用本地工具和服务商托管的工具。Laravel Cloud 网关不支持托管工具，框架会在发出请求前拒绝此配置。

```go
res, err := ai.Prompt("What changed in Go 1.27?").
	Tools(
		ai.WebSearch(ai.AllowedDomains("go.dev"), ai.MaxUses(3)),
		ai.WebFetch(),
		ai.CodeExecution(),
		ai.FileSearch("vs_docs_123"),
	).
	Run(r)
```

<a name="tool-choice-and-repair"></a>
### 工具选择与修复

`ToolChoiceRequired` 要求调用工具，`ToolChoiceNamed` 指定工具，`ToolChoiceNone` 禁用工具。

```go
// Require the model to call at least one tool...
res, err := OrderAgent.Prompt("Check order #42").
	ToolChoice(ai.ToolChoiceRequired).
	Run(r)

// Or require a specific tool by name...
res, err = OrderAgent.Prompt("Check order #42").
	ToolChoice(ai.ToolChoiceNamed("lookup_order")).
	Run(r)
```

`RepairToolCall` 可以修复名称或参数。未修复的未知工具默认返回 `*ai.NoSuchToolError`。开启 `RepairUnknownTools(true)` 会把可用工具列表交给模型重试，默认步骤上限增加一步。

```go
agent := ai.Agent("assistant").
	Tools(LookupOrder).
	RepairUnknownTools(true).
	RepairToolCall(func(ctx context.Context, rc ai.ToolRepairContext) (*ai.ToolCall, error) {
		if rc.Call.Name == "get_order" {
			fixed := rc.Call
			fixed.Name = "lookup_order"
			return &fixed, nil
		}
		return nil, nil
	})
```

<a name="controlling-the-step-loop"></a>
## 控制执行循环

每步依次准备请求、调用模型、校验输出或执行工具。可以用 `PrepareStep`、`OnStart`、`OnStepStart`、`OnStepFinish`、`OnToolStart`、`OnToolFinish`、`StopWhen` 或 `ai.Middleware` 介入执行。

<a name="preparing-steps-and-stop-conditions"></a>
### 步骤准备与停止条件

`PrepareStep` 可在调用模型前调整档位、指令、工具和消息。例如先用经济模型检索，再切换到高性能模型汇总。

```go
var Analyst = ai.Agent("analyst").
	Tools(LookupMetrics).
	MaxSteps(8).
	PrepareStep(func(ctx context.Context, step *ai.PendingStep) error {
		if step.StepNumber == 1 {
			step.Model = ai.Cheapest
			step.ToolChoice = ai.ToolChoiceRequired
		} else {
			step.Model = ai.Smartest
			step.ToolChoice = ai.ToolChoiceAuto
		}
		return nil
	}).
	StopWhen(ai.TokenBudgetExceeds(50_000))
```

`StopWhen` 可按步骤数、工具调用、用量或结束原因停止，用 `ai.AnyStop`、`ai.AllStop` 组合条件。通过 `res.StoppedBy` 查看原因。

```go
res, err := Analyst.Prompt("Summarize Q3 churn drivers.").
	PrepareStep(func(ctx context.Context, step *ai.PendingStep) error {
		step.MaxOutputTokens = 1024
		return nil
	}).
	StopWhen(ai.AnyStop(
		ai.StepCountIs(6),
		ai.HasToolCall("finish"),
		ai.TokenBudgetExceeds(25_000),
	)).
	Run(r)
if err != nil {
	return err
}

switch res.StoppedBy {
case ai.StoppedNatural:
	// The model finished normally...
case ai.StoppedMaxSteps, ai.StoppedCondition:
	// Hit a step limit or stop condition...
case ai.StoppedMiddleware:
	// Halted by step middleware...
case ai.StoppedAwaitingApproval:
	// Paused waiting for tool approval...
}
```

超过 `MaxSteps` 仍未完成时，`Run` 返回 `*ai.TooManyStepsError`。

<a name="pruning-messages"></a>
### 裁剪消息

在 `PrepareStep` 中用 `ai.PruneMessages` 裁剪发给模型的工具输出或推理内容。系统消息与工具调用的配对关系会保留，已存储的会话不受影响。

```go
PrepareStep(func(ctx context.Context, step *ai.PendingStep) error {
	step.Messages = ai.PruneMessages(step.Messages, ai.PruneOptions{
		KeepLastMessages:      20,
		DropToolResultsBefore: 6,
		DropReasoning:         true,
	})
	return nil
})
```

<a name="step-middleware"></a>
### 步骤中间件

用 `ai.Middleware` 的 `Step` 和 `Tool` 拦截器复用日志、限流与权限检查，再通过 `.Use` 挂载。

```go
var AuditMiddleware = ai.Middleware{
	Step: func(ctx context.Context, step *ai.PendingStep, next ai.NextStep) (ai.StepOutcome, error) {
		outcome, err := next(ctx, step)
		if err != nil {
			return outcome, err
		}
		if outcome.Step.Usage.TotalTokens() > 25_000 {
			outcome.Action = ai.StopStep()
		}
		return outcome, nil
	},
	Tool: func(ctx context.Context, call ai.ToolCall, next ai.NextTool) (ai.ToolResult, error) {
		return next(ctx, call)
	},
}

var SupportAgent = ai.Agent("support").Use(AuditMiddleware)
```

将 `outcome.Action` 设为 `ai.StopStep()` 会在当前步骤结束后停止，原因为 `ai.StoppedMiddleware`。

<a name="tool-approvals"></a>
## 工具审批

退款、删除记录或发布等操作可要求人工确认。框架在执行前暂停，收到各项决定后继续。

<a name="requiring-approval"></a>
### 要求审批

`.NeedsApproval()` 表示每次都需要确认。

```go
type DeleteFileInput struct {
	Path string `json:"path"`
}

var DeleteFile = ai.Function("delete_file", "Delete a file from storage.",
	func(ctx context.Context, in DeleteFileInput) (string, error) {
		if err := storage.Delete(ctx, in.Path); err != nil {
			return "", err
		}
		return "Deleted " + in.Path, nil
	},
).NeedsApproval()
```

`.NeedsApprovalWhen` 根据本次参数决定是否需要确认。

```go
type RefundInput struct {
	OrderID string  `json:"order_id"`
	Amount  float64 `json:"amount"`
}

var IssueRefund = ai.Function("issue_refund", "Issue a refund for an order.",
	func(ctx context.Context, in RefundInput) (map[string]any, error) {
		order, err := model.Find[models.Order](ctx, in.OrderID)
		if err != nil {
			return nil, err
		}
		if err := auth.Authorize(ctx, policies.RefundOrder(&order)); err != nil {
			return nil, err
		}

		return processRefund(ctx, in.OrderID, in.Amount)
	},
).NeedsApprovalWhen(func(ctx context.Context, in RefundInput) (bool, error) {
	return in.Amount >= 100, nil
})
```

修复参数后会重新判断审批条件。审批不能代替授权，仍须在工具内执行[权限策略](authorization.md#writing-policies)。

<a name="inspecting-and-resuming-approvals"></a>
### 检查与恢复审批

`res.AwaitingApproval()` 为真时，`StoppedBy` 为 `ai.StoppedAwaitingApproval`，`PendingApprovals` 列出待审批项。`ApprovalToken` 使用 `APP_KEY` 加密并校验。持久化会话将状态写入会话行，通过 `Resume` 恢复。

```go
res, err := BillingAgent.Prompt("Refund $120 on order #99.").
	ForUser(ai.OwnerFromContext(r)).
	Run(r)
if err != nil {
	return web.Fail(err)
}

if res.AwaitingApproval() {
	for _, approval := range res.PendingApprovals {
		// approval.CallID, approval.ToolName, approval.Arguments...
	}
}
```

按调用 ID 选择批准、修改后批准、拒绝或始终批准。

```go
decisions := ai.Approve(callID)
// Or edit arguments before execution:
decisions = ai.ApproveWith(callID, RefundInput{OrderID: "ord_1042", Amount: 50})
// Or deny with feedback the model sees:
decisions = ai.Deny(callID, "Order is past the 30-day refund window.")
// Or approve and skip future prompts for this tool in the resumed turn:
decisions = ai.AlwaysApprove(callID)
```

执行前会整体校验所有决定。调用 ID 缺失、未知或令牌被篡改时返回 `*ai.ApprovalMismatchError`（409），不会执行任何工具。SSE 发送 `tool_approval_request`，Vercel 和 AG-UI 分别使用原生审批消息与中断。

<a name="complete-approval-flow"></a>
### 完整审批流程

持久化会话使用两个处理器。首先启动会话，暂停时将会话 ID 与待审批调用交给前端。

```go
type StartRefundInput struct {
	Message string `json:"message"`
}

func (f *StartRefundInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required),
	)
}

func StartRefundChat(r *web.Request) *web.Response {
	in, err := r.Validate[StartRefundInput]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := BillingAgent.Prompt(in.Message).
		ForUser(ai.OwnerFromContext(r)).
		Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return res.Response()
}
```

第二个处理器接收选择，构造 `ai.Decisions` 并用所有者身份恢复会话。

```go
type DecideRefundInput struct {
	Decisions map[string]bool `json:"decisions"`
}

func (f *DecideRefundInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decisions, rule.Required),
	)
}

func DecideRefund(r *web.Request) *web.Response {
	in, err := r.Validate[DecideRefundInput]()
	if err != nil {
		return web.Fail(err)
	}

	decisions := ai.NewDecisions()
	for callID, approved := range in.Decisions {
		if approved {
			decisions = decisions.Approve(callID)
		} else {
			decisions = decisions.Deny(callID, "The user declined.")
		}
	}

	convID := ai.ConversationID(r.PathValue("conversation"))

	res, err := BillingAgent.Resume(
		convID,
		decisions,
		ai.OwnerFromContext(r),
	).Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return res.Response()
}
```

前端以调用 ID 为键提交每项决定。

```json
{
	"decisions": {
		"call_abc": true,
		"call_def": false
	}
}
```

无状态模式下，将 `approval_token` 绑定到 `ai.ApprovalToken`，或用 `ai.ParseApprovalToken` 解析后调用 `ContinueWith`。

```go
res, err := BillingAgent.ContinueWith(in.ApprovalToken, decisions).Run(r)
```

<a name="combining-approvals-with-workflows"></a>
### 结合工作流审批

在[工作流](workflows.md)里用 `run.WaitFor` 等待审批，下一步凭 `ApprovalToken` 恢复。`ai.Decisions` 可直接通过 `workflow.Token[ai.Decisions]` 传递。

```go
type ProposeResult struct {
	Text  string           `json:"text"`
	Token ai.ApprovalToken `json:"token"`
}

func RefundSignal(orderID string) workflow.Token[ai.Decisions] {
	return workflow.Token[ai.Decisions]("refund-approval:" + orderID)
}

type RefundWorkflow struct {
	OrderID string `json:"order_id"`
}

func (w RefundWorkflow) Handle(run *workflow.Run) (string, error) {
	proposed, err := run.Step("propose", func(ctx context.Context) (ProposeResult, error) {
		res, err := BillingAgent.Prompt("Review and refund order " + w.OrderID).Run(ctx)
		if err != nil {
			return ProposeResult{}, err
		}
		if res.AwaitingApproval() {
			if err := notifyManager(ctx, w.OrderID, res.PendingApprovals); err != nil {
				return ProposeResult{}, err
			}
		}
		return ProposeResult{Text: res.Text, Token: res.ApprovalToken}, nil
	})
	if err != nil || proposed.Token.IsZero() {
		return proposed.Text, err
	}

	decisions, err := run.WaitFor(RefundSignal(w.OrderID))
	if err != nil {
		return "", err
	}

	return run.Step("complete", func(ctx context.Context) (string, error) {
		res, err := BillingAgent.ContinueWith(proposed.Token, decisions).Run(ctx)
		if err != nil {
			return "", err
		}
		return res.Text, nil
	})
}
```

审批人作出决定后调用 `workflow.Resume`。

```go
func ApproveRefund(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	if user == nil || !user.IsManager {
		return web.Abort(http.StatusForbidden)
	}

	signal := RefundSignal(r.PathValue("order"))
	_, err := workflow.Resume(r, signal, ai.Approve(r.FormValue("call_id")))
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectBack(r)
}
```

等待令牌只是标识，审批路由应使用[授权](authorization.md)或[签名链接](urls.md#signed-urls)。恢复后重放已保存的提案结果，无需重复调用模型。将用户 ID 保存在工作流中，逐步用 `auth.WithUser` 恢复身份。

<a name="images"></a>
## 图像

`ai.Image` 支持 Gemini、OpenAI、xAI 和兼容接口。用 `Bytes()`、`MimeType()` 获取图像内容与格式，`Response()` 直接返回响应。`Usage` 提供总用量和图像输入、输出用量。

```go
// handlers/images.go
package handlers

import (
	"go.laravel.com/ai"
	"go.laravel.com/web"
)

func Cover(r *web.Request) *web.Response {
	img, err := ai.Image("A watercolor coffee shop at sunrise").Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return img.Response()
}
```

<a name="generating-and-editing-images"></a>
### 生成与编辑图像

设置方形、竖版、横版或具体比例，质量分低、中、高三档。默认超时 120 秒。

```go
img, err := ai.Image("A donut sitting on a sunlit kitchen counter").
	Landscape().
	Quality(ai.ImageQualityHigh).
	Timeout(90 * time.Second).
	Run(r)
```

`DataURL()` 可直接用于 `<img>` 或 JSON 响应。

```go
img, err := ai.Image("A minimal logo for a weather app").Run(r)
if err != nil {
	return web.Fail(err)
}

dataURL := img.DataURL()
// "data:image/png;base64,..."
```

<a name="editing-images"></a>
#### 编辑图像

`.Attach` 或 `.Upload` 可传入参考图，支持存储路径、本地文件、URL、字节和表单上传。

```go
styled, err := ai.Image("Make this photo look like an oil painting.").
	Upload(in.Photo).
	Landscape().
	Run(r)
```

使用 OpenAI 时可通过 `.Mask` 添加透明蒙版，限定修改区域。

```go
edited, err := ai.Image("Replace the background with a mountain lake.").
	Attach(ai.FromStorage("products/mug.png")).
	Mask(ai.FromStorage("products/mug-mask.png")).
	Provider(ai.Provider("openai")).
	Run(r)
```

<a name="returning-multiple-images"></a>
#### 返回多张图像

OpenAI 和 xAI 可通过 `.ProviderOption` 设置 `n`。使用 `Images`、`Len()` 和 `First()` 读取结果。

```go
res, err := ai.Image("A minimal logo for a weather app").
	Provider(ai.Provider("openai")).
	ProviderOption("openai", "n", 4).
	Run(r)
if err != nil {
	return web.Fail(err)
}

for _, generated := range res.Images {
	if _, err := generated.Store(r, "logos"); err != nil {
		return web.Fail(err)
	}
}
```

<a name="image-providers-and-failover"></a>
#### 图像服务商与故障切换

`.Provider`、`.Model` 指定本次使用的服务商和模型。`.Failover` 设置备用服务商，也可传入运行时实例。

```go
img, err := ai.Image("A minimalist mountain cabin at dusk").
	Failover(ai.Provider("gemini"), ai.Provider("openai")).
	Run(r)

custom, err := ai.Image("A minimalist mountain cabin at dusk").
	Provider(ai.OpenAI(user.OpenAIKey)).
	Model("gpt-image-2.6-flare").
	Run(r)
```

<a name="storing-images"></a>
### 存储图像

`ai.ImageResponse` 和 `ai.GeneratedImage` 均支持 `Store` 与 `StoreAs`。默认写入[默认磁盘](filesystem.md)，`ai.Disk` 可指定其他磁盘。省略后缀时按媒体类型补齐，`Extension()` 可查看后缀。

```go
img, err := ai.Image("A vintage travel poster of Lisbon").
	Portrait().
	Run(r)
if err != nil {
	return web.Fail(err)
}

path, err := img.Store(r, "posters")
if err != nil {
	return web.Fail(err)
}

publicPath, err := img.StoreAs(
	r,
	"posters",
	"lisbon.png",
	ai.Disk("public"),
)
```

<a name="audio"></a>
## 语音

`ai.Audio` 通过 OpenAI、Gemini、ElevenLabs 或兼容接口将文本合成为音频。`Bytes`、`MimeType` 保存数据与格式，`Response()` 和 `DataURL()` 用于返回或嵌入音频，`Usage` 提供用量。

```go
// handlers/audio.go
package handlers

import (
	"go.laravel.com/ai"
	"go.laravel.com/web"
)

func DigestAudio(r *web.Request) *web.Response {
	audio, err := ai.Audio("Welcome to your weekly digest.").Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return audio.Response()
}
```

<a name="generating-speech"></a>
### 合成语音

用 `Female`、`Male` 选择默认音色，或用 `Voice` 指定音色名或 ID。`Instructions` 控制语速、语气和口音。

```go
audio, err := ai.Audio("All hands on deck, the release is live!").
	Female().
	Instructions("Speak with warm enthusiasm.").
	Run(r)

custom, err := ai.Audio("Your shipment arrives tomorrow morning.").
	Voice("nova").
	Provider(ai.Provider("openai")).
	Run(r)
```

通过 `Provider`、`Failover` 和 `ProviderOption` 设置服务商、备用服务商与专属参数。

```go
audio, err := ai.Audio("Breaking news from the studio.").
	Female().
	Provider(ai.Provider("eleven")).
	ProviderOption("eleven", "output_format", "mp3_44100_128").
	ProviderOption("eleven", "voice_settings", map[string]any{"stability": 0.6}).
	Run(r)
```

OpenAI 与 ElevenLabs 默认返回 MP3，Gemini 的 PCM 音频会自动封装为 WAV。

<a name="storing-audio"></a>
### 存储音频

`Store`、`StoreAs` 将音频保存到[存储磁盘](filesystem.md)。用 `ai.Disk` 选择磁盘。省略后缀时按媒体类型补齐，`Extension()` 可读取后缀。

```go
audio, err := ai.Audio("Thanks for subscribing.").Female().Run(r)
if err != nil {
	return web.Fail(err)
}

path, err := audio.Store(r, "announcements")
if err != nil {
	return web.Fail(err)
}

publicPath, err := audio.StoreAs(
	r,
	"announcements",
	"welcome.mp3",
	ai.Disk("public"),
)
```

<a name="transcriptions"></a>
## 语音转写

`ai.Transcribe` 支持 OpenAI、Gemini、ElevenLabs 和兼容接口。`ai.TranscribeUpload` 可直接转写上传的录音。`Usage` 包含用量，部分服务商还提供音频时长 `AudioSeconds`。

```go
// handlers/voice_notes.go
package handlers

import (
	"go.laravel.com/ai"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type VoiceNoteInput struct {
	Recording *web.Upload `json:"recording"`
}

func (f *VoiceNoteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recording, rule.Required),
	)
}

func TranscribeVoiceNote(r *web.Request) *web.Response {
	in, err := r.Validate[VoiceNoteInput]()
	if err != nil {
		return web.Fail(err)
	}

	transcript, err := ai.TranscribeUpload(in.Recording).Run(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{
		"text": transcript.Text,
	})
}
```

<a name="transcribing-audio"></a>
### 转写录音

`ai.Transcribe` 接受任意附件。已知语种时，用 `Language` 传入 ISO 639-1 语言代码。`Provider`、`Model` 和 `Failover` 可覆盖默认配置。

```go
transcript, err := ai.Transcribe(ai.FromStorage("recordings/call.mp3")).
	Language("en").
	Timeout(60 * time.Second).
	Run(r)
```

<a name="speaker-diarization"></a>
### 区分说话人

`Diarize()` 返回按说话人分段并带时间戳的 `Segments`。

```go
transcript, err := ai.Transcribe(ai.FromStorage("meetings/standup.mp3")).
	Diarize().
	Provider(ai.Provider("gemini")).
	Run(r)
if err != nil {
	return web.Fail(err)
}

for _, segment := range transcript.Segments {
	fmt.Printf(
		"[%.1fs - %.1fs] %s: %s\n",
		segment.StartSeconds,
		segment.EndSeconds,
		segment.Speaker,
		segment.Text,
	)
}
```

Gemini 和 ElevenLabs 默认模型支持分段。OpenAI 未指定型号时自动改用 `gpt-4o-transcribe-diarize`。`Speaker` 的标识格式由服务商决定。

```go
transcript, err := ai.TranscribeUpload(recording).
	Diarize().
	Provider(ai.Provider("openai")).
	Model("gpt-4o-transcribe-diarize").
	Run(r)
```

<a name="embeddings"></a>
## 向量嵌入

向量将文本、图片、音频或文档编码为数值数组，可用于语义搜索、推荐和检索增强生成（RAG）。生成后可缓存、写入 PostgreSQL 或 MariaDB，再由查询构造器或智能体检索。

<a name="generating-embeddings"></a>
### 生成向量

`ai.Embed` 为单条输入生成向量。`Embedding` 是 `db.Vector` 的别名，可直接写入向量列。响应还包含用量、服务商、模型和缓存命中状态。

```go
// handlers/documents.go
package handlers

import (
	"go.laravel.com/ai"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func StoreDocument(r *web.Request) *web.Response {
	res, err := ai.Embed("Napa Valley has great wine.").
		Dimensions(1536).
		ForDocument().
		Cache().
		Run(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Table("documents").Insert(r, db.Values{
		"title":     "Napa Valley Guide",
		"content":   "Napa Valley has great wine.",
		"published": true,
		"embedding": res.Embedding,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(nil)
}
```

<a name="embedding-multiple-inputs"></a>
#### 批量生成向量

`ai.Embeddings` 接受多个字符串。响应中的 `Embeddings` 与输入顺序一致，`CacheHits` 表示命中缓存的数量。

```go
res, err := ai.Embeddings(
	"Napa Valley has great wine.",
	"Laravel is a Go web framework.",
).
	Dimensions(1536).
	Provider(ai.Provider("openai")).
	Model("text-embedding-3-small").
	Run(r)
if err != nil {
	return web.Fail(err)
}

for _, embedding := range res.Embeddings {
	// Store each vector alongside its document...
	_ = embedding
}
```

<a name="document-and-query-hints"></a>
#### 区分文档与查询

索引文章时用 `ForDocument()`，处理检索词时用 `ForQuery()`。Gemini 和 Amazon Nova 会依据用途编码。

```go
docEmbedding, err := ai.Embed("Napa Valley has great wine.").
	ForDocument().
	Run(r)

queryEmbedding, err := ai.Embed("best wineries in Napa").
	ForQuery().
	Run(r)
```

按主题聚类时可用 `Purpose` 告知 Gemini 向量用途。

```go
articles, err := ai.Embeddings("Growing wine grapes", "Choosing a vineyard").
	Provider(ai.Provider("gemini")).
	Purpose(ai.PurposeClustering).
	Run(r)
```

<a name="per-request-embedding-options"></a>
#### 单次请求的服务商与参数

租户自带密钥时可以单独指定服务商、超时、请求头和服务商参数。

```go
res, err := ai.Embed("Summarize quarterly revenue trends.").
	Provider(ai.OpenAI(tenant.OpenAIKey)).
	Timeout(30 * time.Second).
	Header("X-Tenant-Id", "acme").
	ProviderOption("openai", "user", "user-42").
	Run(r)
```

<a name="openai-compatible-embedding-endpoints"></a>
#### 兼容 OpenAI 的接口

LM Studio、vLLM、Mistral 和 OpenRouter 等可用 `ai.OpenAICompatible` 与 `.Model` 接入。未配置 `EmbeddingDimensions` 且未调用 `.Dimensions` 时，接口使用模型的原生维度。

```go
res, err := ai.Embed("Index this product description.").
	Provider(ai.OpenAICompatible("http://localhost:1234/v1", "")).
	Model("text-embedding-qwen3-embedding-0.6b").
	Dimensions(1024).
	Run(r)
```

Anthropic 没有向量接口，使用它生成文本时，向量服务仍默认使用 Laravel Cloud。可通过 `AI_EMBEDDINGS_PROVIDER` 单独指定。不同模型的向量空间不兼容，因此向量请求不接受 `ai.Failover`。

<a name="multimodal-embeddings"></a>
### 多模态向量

Laravel Cloud 和 Gemini 可用文本检索无说明的媒体文件。用 `ai.EmbedAttachment` 或 `ai.EmbedUpload` 处理照片并存入数据库。

```go
// Embed and store a photo...
res, err := ai.EmbedAttachment(ai.FromStorage("vineyard.jpg")).
	ForDocument().
	Run(r)
if err != nil {
	return web.Fail(err)
}

err = db.Table("photos").Insert(r, db.Values{
	"path":      "vineyard.jpg",
	"embedding": res.Embedding,
})
if err != nil {
	return web.Fail(err)
}

// Later, find matching photos using plain text...
photos, err := db.Table("photos").
	WhereVectorSimilarTo("embedding", "Grapevines at sunset", 0.5).
	Limit(10).
	Get[Photo](r)
```

连续调用 `.Input` 混合文本与附件，每项按输入顺序返回独立向量。

```go
batch, err := ai.Embeddings("A vineyard at sunset.").
	Input(ai.FromStorage("vineyard.jpg")).
	Input(ai.FromPath("resources/interview.wav")).
	Input(ai.FromPath("resources/tour.mp4")).
	Provider(ai.Provider("laravel-cloud")).
	Run(r)
if err != nil {
	return web.Fail(err)
}

for _, embedding := range batch.Embeddings {
	// Store each vector alongside its item...
	_ = embedding
}
```

Gemini 还支持 PDF。用 `ai.MultimodalEmbedding` 可将照片与说明合并为一个向量。

```go
joint, err := ai.EmbedInput(ai.MultimodalEmbedding(
	"A vineyard at sunset.",
	ai.FromStorage("vineyard.jpg"),
)).
	Provider(ai.Provider("gemini")).
	Run(r)
```

本地与存储文件在执行时读取，开启缓存后按内容计算缓存键。Laravel Cloud 要求传字节或文件路径，音视频不超过 30 秒，单批编码后超过 10 MiB 时应拆分。

<a name="querying-embeddings"></a>
### 查询向量

PostgreSQL 需安装 `pgvector` 并在[迁移](migrations.md)中启用，MariaDB 11.7 起内置[向量列](schema.md#vector-columns)。列维度必须匹配模型。OpenAI 的 `text-embedding-3-small` 默认输出 1536 维。

```go
// database/migrations/20260401_create_documents.go
package migrations

import (
	"context"

	"go.laravel.com/db/schema"
)

func createDocumentsTable(ctx context.Context) error {
	if err := schema.EnsureVectorExtension(ctx); err != nil {
		return err
	}

	return schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("content")
		table.Boolean("published").Default(false)
		table.Vector("embedding", 1536).Index()
		table.Timestamps()
	})
}
```

PostgreSQL 的 HNSW 索引最多支持 2000 维。Gemini 和 Laravel Cloud 默认 3072 维，建索引时可分别配置为 1536 或 1024 维。Cloud 支持 256、384、1024 和 3072 维，写入和查询必须一致。结构体字段声明为 `ai.Embedding` 或 `db.Vector`。

```go
type Document struct {
	ID        int64        `db:"id" json:"id"`
	Title     string       `db:"title" json:"title"`
	Content   string       `db:"content" json:"content"`
	Published bool         `db:"published" json:"published"`
	Embedding ai.Embedding `db:"embedding" json:"embedding"`
}
```

写入时用 `db.Embed` 包装文本，插入切片时会批量生成向量。

```go
err := db.Table("documents").Insert(r, db.Values{
	"title":     "Napa Valley Guide",
	"content":   "Napa Valley has great wine.",
	"published": true,
	"embedding": db.Embed("Napa Valley has great wine."),
})
```

[查询构造器](queries.md#vector-similarity)和 `model.Query` 的 `WhereVectorSimilarTo` 可直接接收搜索词，按查询用途生成并缓存向量，再按余弦相似度筛选。

```go
documents, err := db.Table("documents").
	WhereEq("published", true).
	WhereVectorSimilarTo("embedding", "best wineries in Napa Valley", 0.4).
	Limit(10).
	Get[Document](r)
```

仅按距离排序时调用 `OrderByVectorDistance`。

```go
documents, err := db.Table("documents").
	OrderByVectorDistance("embedding", "best wineries in Napa Valley").
	Limit(10).
	Get[Document](r)
```

已有向量时可直接传入 `ai.Embedding`、`db.Vector` 或 `[]float32`。

<a name="similarity-search-tool"></a>
### 相似度检索工具

`ai.SimilaritySearch[T]` 默认名为 `similarity_search`，返回匹配记录并从 JSON 中移除向量列。用 `.Query` 限制智能体可读范围，按需覆盖名称、服务商、模型或维度。

```go
// agents/docs.go
package agents

import (
	"go.laravel.com/ai"
	"go.laravel.com/db"
)

var DocsAgent = ai.Agent("docs").
	Model(ai.Balanced).
	Instructions("Answer questions using the documentation search tool.").
	Tools(
		ai.SimilaritySearch[Document]("documents", "embedding").
			MinSimilarity(0.5).
			Limit(10).
			Query(func(q *db.Query) *db.Query {
				return q.WhereEq("published", true)
			}).
			Description("Search published documentation articles."),
	)
```

通过 `ai.SimilaritySearchUsing` 回调控制返回字段与查询逻辑。

```go
search := ai.SimilaritySearchUsing(
	"search_docs",
	"Find published articles to recommend.",
	func(ctx context.Context, query string) ([]string, error) {
		return db.Table("documents").
			WhereEq("published", true).
			WhereVectorSimilarTo("embedding", query, 0.5).
			Limit(5).
			Pluck[string](ctx, "title")
	},
)

reply, err := ai.Prompt("Which articles cover Redis configuration?").
	Instructions("Answer questions about our docs.").
	Tools(search).
	Run(r)
```

<a name="caching-embeddings"></a>
### 缓存向量

在 `.env` 启用向量缓存，减少重复计算。

```env
AI_EMBEDDINGS_CACHE=true
AI_EMBEDDINGS_CACHE_STORE=redis
AI_EMBEDDINGS_CACHE_INDIVIDUALLY=true
```

默认缓存 30 天。键包含服务商、型号、维度、用途、专属参数及输入内容，不包含请求头。`AI_EMBEDDINGS_CACHE_INDIVIDUALLY` 默认开启，批量读取后仅请求缺失项，并恢复原顺序。单次请求可以指定有效期、存储或跳过缓存。

```go
// Cache with the default 30-day TTL...
cached, err := ai.Embeddings("Napa Valley has great wine.").
	Cache().
	Run(r)

// Cache for a custom duration on a specific cache store...
query, err := ai.Embed("best wineries in Napa Valley").
	CacheFor(time.Hour).
	CacheStore("redis").
	Run(r)

// Bypass caching when global caching is enabled...
fresh, err := ai.Embed("live breaking update").
	WithoutCache().
	Run(r)
```

<a name="batching-and-streaming"></a>
### 分批与流式处理

Laravel Cloud、Gemini、OpenAI 单次分别最多接收 96、100、2048 项，框架自动拆批。用 `Batch` 和 `Concurrency` 控制批量和并发数。

```go
res, err := ai.Embeddings(documentChunks...).
	Batch(256).
	Concurrency(4).
	Run(ctx)
```

同批重复输入默认只计算一次，`.Deduplicate(false)` 可关闭。大批量索引用 `Stream` 逐批写入，按 `Offset` 找到原记录，避免并发乱序。

```go
docs, err := db.Table("documents").Get[Document](ctx)
if err != nil {
	return err
}

contents := make([]string, len(docs))
for i, doc := range docs {
	contents[i] = doc.Content
}

for chunk, err := range ai.Embeddings(contents...).Batch(256).Concurrency(4).Stream(ctx) {
	if err != nil {
		return err
	}

	for i, embedding := range chunk.Embeddings {
		doc := docs[chunk.Offset+i]

		_, err := db.Table("documents").
			WhereEq("id", doc.ID).
			Update(ctx, db.Values{"embedding": embedding})
		if err != nil {
			return err
		}
	}
}
```

向量及其响应可序列化为 JSON，作为[工作流](workflows.md)步骤的返回值，重试时复用已完成的结果。

<a name="classification"></a>
## 内容分类

分类模型根据文本、结构化记录或图片直接返回概率，适合路由、反垃圾和内容审核。默认使用 Laravel Cloud 的 Clef 2，也支持 TypeSafe Jev 与 Gemini。

<a name="yes-no-decisions"></a>
### 是非判断

`ai.Classify` 配合 `.Decide` 返回 `ai.BooleanAnswer`，可读取概率、置信度，判断结果及是否超过阈值。

```go
spam, err := ai.Classify(comment.Body).
	Decide("Is this comment spam?").
	Run(r)
if err != nil {
	return web.Fail(err)
}

if spam.Result.IsTrueAbove(0.85) {
	// Hold the comment for moderation...
}
```

只需布尔值时用 `.Bool(ctx)`，可指定阈值及正反例标准。`ai.Decide` 的默认阈值为 0.5。

```go
isSpam, err := ai.Classify(comment.Body).
	Decide("Is this comment spam?").
	Threshold(0.85).
	Bool(r)

isUrgent, err := ai.Decide(r, "Is this message urgent?", ticket.Body)
```

<a name="choosing-an-option"></a>
### 选择分类

`.Choose` 从候选项中选择答案。`Choice` 为获选项，`ProbabilityOf(key)` 查询各项概率，`IsConfident` 检查置信度。

```go
team, err := ai.Classify(ticket.Body).
	Choose("Which team should handle this?", "billing", "shipping", "technical").
	Run(r)
if err != nil {
	return web.Fail(err)
}

// team.Result.Choice                  -> "shipping"
// team.Result.Probability             -> 0.94
// prob, ok := team.Result.ProbabilityOf("billing")
```

`ai.ChooseFrom` 直接返回匹配的业务对象。设置阈值后，最高概率仍低于阈值时 `matched` 为假。

```go
department, matched, err := ai.ChooseFrom(
	departments,
	"Which department should handle this?",
	ticket.Body,
	func(d Department) string { return d.Name },
).
	Describe(func(d Department) string { return d.Description }).
	Threshold(0.8).
	Run(r)
if err != nil {
	return web.Fail(err)
}

if matched {
	// Assign the ticket to department...
}
```

<a name="rating-on-a-scale"></a>
### 分级评分

`.Rate` 指定有序标签，`.RateScale` 创建数字等级。`Score` 为按概率加权的位置，`Normalized()` 归一化到 0 至 1，`TopLevel()` 和 `TopLabel()` 返回最高概率等级及其名称。

```go
clarity, err := ai.Classify(draft.Body).
	Rate("How clear are the instructions?", "Unclear", "Adequate", "Crystal clear").
	Run(r)
if err != nil {
	return web.Fail(err)
}

// clarity.Result.Score        -> 1.24 (probability-weighted position across levels 0..2)
// clarity.Result.TopLevel()   -> 1, true
// clarity.Result.TopLabel()   -> "Adequate", true
// clarity.Result.Normalized() -> 0.62

if !clarity.Result.MeetsNormalized(0.7) {
	// Flag the draft for editing...
}
```

<a name="asking-multiple-questions"></a>
### 一次提出多个问题

串联 `.Boolean`、`.Choice` 和 `.Score`，一次请求评估多个条件，按键获取各项答案。

```go
res, err := ai.Classify(ticket.Body).
	Boolean("is_urgent", "Does this message convey urgency?").
	Choice(
		"department",
		"Which team should handle this?",
		ai.Option("billing", "Payments, invoicing, and refunds"),
		ai.Option("shipping", "Damaged, missing, or delayed deliveries"),
		ai.Option("technical", "Bugs, outages, and API errors"),
	).
	Score(
		"frustration",
		"How frustrated is the customer?",
		"Calm, stating facts",
		"Frustrated but civil",
		"Very angry",
	).
	Run(r)
if err != nil {
	return web.Fail(err)
}

urgent, err := res.Boolean("is_urgent")
if err == nil && urgent.IsTrueAbove(0.8) {
	// Escalate immediately...
}

department, err := res.Choice("department")
frustration, err := res.Score("frustration")
```

无需选项说明时用 `.ChoiceKeys`，数字评分用 `.ScoreScale`。

```go
res, err := ai.Classify(draft.Body).
	ChoiceKeys("format", "What kind of article is this?", "tutorial", "announcement", "opinion").
	ScoreScale("actionability", "How actionable are the steps?", 5).
	Run(r)
```

从数据库或配置动态构建问题时，将 `ai.BooleanQuestion`、`ai.ChoiceQuestion` 和 `ai.ScoreQuestion` 产生的值传给 `.Questions`。

<a name="typed-classification-structs"></a>
### 分类结果结构体

用 `ask` 描述问题，用 `ai` 设置规则，再通过 `ai.ClassifyAs[T]` 获取类型明确的结果。

```go
type TicketTriage struct {
	IsUrgent    bool            `json:"is_urgent" ask:"Does this message convey urgency?" ai:"threshold=0.8"`
	Department  ai.ChoiceAnswer `json:"department" ask:"Which team should handle this ticket?" ai:"options=billing|shipping|technical_support"`
	Frustration ai.ScoreAnswer  `json:"frustration" ask:"How frustrated is the customer?" ai:"levels=Calm|Frustrated|Very angry"`
}

triage, err := ai.ClassifyAs[TicketTriage](ticket.Body).Run(r)
if err != nil {
	return web.Fail(err)
}

switch triage.Result.Department.Choice {
case "shipping":
	if triage.Result.IsUrgent {
		// Page the fulfillment team...
	}
case "billing":
	// Route to billing...
default:
	// Add to the standard queue...
}
```

布尔字段使用 `bool` 或 `ai.BooleanAnswer`，可设 `threshold`。选择字段使用 `string` 或 `ai.ChoiceAnswer`，指定 `options`。评分字段使用 `float64` 或 `ai.ScoreAnswer`，指定 `levels` 或 `scale`。

<a name="multimodal-and-structured-inputs"></a>
### 多模态与结构化输入

`ai.ClassifyJSON` 可直接处理结构化记录。`.Context`、`.Attach` 附加上下文和文件，`ai.ClassifyUpload` 接收上传对象。

```go
review, err := ai.Classify(listing.Description).
	Context(map[string]any{
		"price":           listing.Price,
		"seller_verified": seller.Verified,
	}).
	Attach(ai.FromStorage(listing.PhotoPath)).
	Boolean("matches_photo", "Does the photo match the item description?").
	Boolean("policy_violation", "Does the listing violate marketplace rules?").
	Run(r)
```

Clef 2 与 Jev 每次最多接收 32 张图片。Clef 2 支持 PNG、JPEG、WebP，需同时提供文本或结构化数据。Gemini 还支持音频、视频和 PDF。

<a name="classification-providers-and-failover"></a>
### 分类服务商与故障切换

`.Provider` 和 `.Model` 覆盖默认配置。限流或服务不可用时通过 `.Failover` 切换。

```go
res, err := ai.Classify(ticket.Body).
	Decide("Is this an active outage?").
	Failover(ai.Provider("laravel-cloud"), ai.Provider("gemini")).
	Timeout(5 * time.Second).
	Run(r)

direct, err := ai.Classify(ticket.Body).
	Decide("Is this an active outage?").
	Provider(ai.TypeSafe(user.TypeSafeKey)).
	Run(r)
```

<a name="events-and-tracing"></a>
## 事件与追踪

通过[事件](events.md)集中记录用量、计费和故障告警。

| 场景 | 事件 | 数据 |
| --- | --- | --- |
| 提示词 | `ai.Prompting`、`ai.Prompted`、`ai.PromptFailed` | 智能体、模型、用量、步骤、停止原因、错误和耗时 |
| 步骤 | `ai.StepStarting`、`ai.StepFinished` | 每次模型调用 |
| 本地工具 | `ai.ToolCalling`、`ai.ToolCalled`、`ai.ToolFailed` | 工具、调用 ID、耗时与错误 |
| 服务商 | `ai.ProviderFailed` | 包括故障切换前失败的尝试 |
| 审批 | `ai.ApprovalRequested` | 等待人工决定的调用 |
| 图像 | `ai.GeneratingImage`、`ai.ImageGenerated`、`ai.ImageFailed` | 图像数量与用量 |
| 语音 | `ai.GeneratingAudio`、`ai.AudioGenerated`、`ai.AudioFailed` | 媒体类型、字节数与用量 |
| 转写 | `ai.GeneratingTranscription`、`ai.TranscriptionGenerated`、`ai.TranscriptionFailed` | 分段数量与用量 |
| 向量 | `ai.GeneratingEmbeddings`、`ai.EmbeddingsGenerated`、`ai.EmbeddingsFailed` | 输入数量、维度、用量、缓存命中和未命中数 |
| 分类 | `ai.Classifying`、`ai.Classified`、`ai.ClassificationFailed` | 问题数量与用量 |

启用 OpenTelemetry [追踪](tracing.md)后，会生成 `ai.agent.run`、`ai.step`、`ai.tool.execute`、`laravel.ai.image`、`laravel.ai.audio`、`laravel.ai.transcribe`、`ai.embed` 和 `laravel.ai.classify` 跨度。`gen_ai.*` 属性不包含提示词正文或原始错误响应。

<a name="testing"></a>
## 测试

通过 `aitest` 在 `laraveltest.Client` 上模拟模型和媒体请求，无需实际访问服务商，即可覆盖工具、审批、流式响应、分类与故障切换。

<a name="testing-agents"></a>
### 测试智能体

`fake.Respond` 按顺序提供回答，`PreventStrayPrompts` 拒绝意外调用。`AssertPromptedCount` 按模型步骤计数，调用一次工具再回答共计两次。

```go
func TestTicketSummary(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.New(client).PreventStrayPrompts()

	fake.Respond(aitest.Text("Customer requested a billing receipt."))

	client.PostJSON("/tickets/42/summarize", map[string]any{
		"body": "Could you resend my invoice from March?",
	}).AssertOK().AssertJSON(map[string]any{
		"summary": "Customer requested a billing receipt.",
	})

	fake.AssertPromptedCount(1)
	fake.AssertPromptedText("resend my invoice")
}
```

`AssertPrompted` 和 `AssertNotPrompted` 的回调可检查智能体、服务商、请求及最后一条用户消息。`AssertNothingPrompted` 验证没有发起请求。用 `aitest.Structured` 提供结构化响应。

```go
fake.Respond(aitest.Structured(TicketTriage{
	Category: "billing",
	Priority: 2,
	Summary:  "Customer requested a duplicate invoice copy.",
	Tags:     []string{"invoice"},
}))
```

<a name="scripting-multi-step-tool-runs"></a>
#### 模拟多步工具调用

用 `aitest.Call` 安排工具调用，再提供最终回复。实际的 Go 工具、数据库查询和审批检查仍会执行。

```go
fake.Respond(
	aitest.Call("lookup_order", map[string]any{"order_id": "ord_1042"}),
	aitest.Text("Order ord_1042 shipped yesterday."),
)

res, err := agents.OrderAgent.Prompt("Where is ord_1042?").Run(client.Context())
fake.AssertToolCalled("lookup_order")
```

`AssertAgentToolCalled` 将断言限定到一个智能体，`CallWithID` 可固定审批测试的调用 ID。

<a name="faking-specific-agents-and-providers"></a>
#### 模拟指定智能体与服务商

`aitest.ForAgent` 或 `fake.For` 限定智能体。`fake.ForProvider` 可模拟限流、过载、额度耗尽及自定义错误，验证故障切换。

```go
fake.ForProvider("anthropic", aitest.RateLimited())
fake.ForProvider("openai", aitest.Text("Answered by fallback provider."))

res, err := ai.Prompt("Hello").
	Failover(ai.Provider("anthropic"), ai.Provider("openai")).
	Run(client.Context())
```

也可根据收到的请求动态生成回答。

```go
fake.RespondFunc(func(req aitest.RecordedRequest) (aitest.Reply, error) {
	if strings.Contains(req.LastUserText(), "refund") {
		return aitest.Text("Please contact billing for refunds."), nil
	}
	return aitest.Text("How can I help?"), nil
})
```

<a name="testing-images"></a>
### 测试图像

`aitest.FakeImages` 默认返回有效的 1×1 PNG，方便验证存储与返回逻辑。

```go
func TestPostCoverGeneration(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeImages(client)

	client.PostJSON("/posts/42/cover", map[string]any{
		"prompt": "A sunrise over coastal cliffs",
	}).AssertOK()

	fake.AssertGenerated(func(req aitest.RecordedImage) bool {
		return req.Contains("sunrise") && req.IsLandscape()
	})
	fake.AssertGeneratedTimes(1)
	fake.AssertNotGenerated(func(req aitest.RecordedImage) bool {
		return req.Contains("night")
	})
}
```

在 `AssertGenerated` 中检查提示词、尺寸、质量、附件、蒙版、服务商和模型。也可预设响应和失败。

```go
fake := aitest.FakeImages(client).
	Respond([]byte("fake-png-bytes")).
	PreventStray()
```

<a name="testing-audio"></a>
### 测试语音

`aitest.FakeAudio` 默认返回 `audio/mpeg` 占位数据。

```go
func TestArticleNarration(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeAudio(client)

	client.PostJSON("/articles/7/narrate", map[string]any{
		"voice": "female",
	}).AssertOK()

	fake.AssertGenerated(func(req aitest.RecordedAudio) bool {
		return req.Contains("Laravel") && req.IsFemale()
	})
	fake.AssertGeneratedTimes(1)
}
```

`AssertGenerated` 可检查文本、音色、指令、服务商和模型，也可为不同调用安排响应。

```go
fake := aitest.FakeAudio(client).
	Respond([]byte("fake-mp3-bytes")).
	PreventStray()
```

<a name="testing-transcriptions"></a>
### 测试转写

`aitest.FakeTranscriptions` 默认返回占位文本，无需访问真实转写服务。

```go
func TestVoiceNoteTranscription(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeTranscriptions(client)

	client.Upload("/voice-notes", nil, webtest.File{
		Field:   "recording",
		Name:    "note.wav",
		Content: []byte("RIFF....WAVE"),
	}).AssertCreated()

	fake.AssertGenerated(func(req aitest.RecordedTranscription) bool {
		return req.Language == "en" && req.IsDiarized()
	})
	fake.AssertGeneratedTimes(1)
}
```

在 `AssertGenerated` 里检查音频、语言、说话人分段设置、服务商和模型，按需要提供转写文本、分段或错误。

```go
fake := aitest.FakeTranscriptions(client).
	RespondSegments(
		"Ship the release tomorrow.",
		ai.TranscriptionSegment{
			Text:         "Ship the release tomorrow.",
			Speaker:      "Speaker 1",
			StartSeconds: 0.0,
			EndSeconds:   2.4,
		},
	).
	PreventStray()
```

<a name="testing-embeddings"></a>
### 测试向量

`aitest.FakeEmbeddings` 拦截单条、批量及相似度查询，按指定维度返回确定的向量并使用独立内存缓存。

```go
func TestPublishingArticleGeneratesEmbedding(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeEmbeddings(client)

	client.PostJSON("/articles", map[string]any{
		"title":   "Napa Valley Guide",
		"content": "Napa Valley has great wine.",
	}).AssertCreated()

	fake.AssertGenerated(func(req aitest.RecordedEmbedding) bool {
		return req.Contains("Napa Valley") && req.Dimensions == 1536
	})
	fake.AssertGeneratedTimes(1)
	fake.AssertNotGenerated(func(req aitest.RecordedEmbedding) bool {
		return req.Contains("Other")
	})
}
```

`AssertGenerated` 可检查输入、维度、用途、服务商和模型。

<a name="testing-classification"></a>
### 测试分类

`aitest.FakeClassification` 拦截分类调用。单个问题可通过 `Respond` 直接传入布尔值、概率或选项键。

```go
func TestSpamCommentsAreHeldForModeration(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeClassification(client).Respond(true)

	client.PostJSON("/comments", map[string]any{
		"body": "Free crypto giveaway, click now!",
	}).AssertCreated()

	fake.AssertClassified(func(req aitest.RecordedClassification) bool {
		return req.Contains("Free crypto")
	})
	fake.AssertClassifiedTimes(1)
}
```

用 `RespondFunc` 根据请求动态决定结果。

```go
fake := aitest.FakeClassification(client).RespondFunc(func(req aitest.RecordedClassification) (any, error) {
	return req.Contains("Free crypto"), nil
})
```

`AssertClassified` 可检查输入、问题、服务商和模型。单题键为 `decision`、`choice` 或 `score`。多题和结构体分类使用 `aitest.NewClassificationReply()` 配置各项回答，`PreventStray` 拒绝意外请求。

```go
func TestUrgentTicketsAreEscalated(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	fake := aitest.FakeClassification(client).
		Respond(
			aitest.NewClassificationReply().
				Boolean("is_urgent", 0.94).
				Choice("department", "shipping", 0.91).
				Score("frustration", 1.85, 0.05, 0.10, 0.85),
		).
		PreventStray()

	client.PostJSON("/tickets", map[string]any{
		"body": "My order arrived shattered and I need a replacement today.",
	}).AssertCreated()

	fake.AssertClassified(func(req aitest.RecordedClassification) bool {
		return req.Contains("shattered") && req.HasQuestion("is_urgent")
	})
	fake.AssertClassifiedTimes(1)
}
```

未预设回答时返回与问题类型匹配的中性结果，`AssertNothingClassified` 验证未执行分类。
