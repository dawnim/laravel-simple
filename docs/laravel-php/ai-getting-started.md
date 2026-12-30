# AI 入门

- [简介](#ai-introduction)
- [将 AI 添加到现有应用程序](#adding-ai-to-an-existing-application)
- [建立一个新的代理](#building-a-new-agent)

<a name="ai-introduction"></a>
## 简介

Laravel 提供用于将 AI 构建到应用程序中的第一方软件包，无论您是向现有应用程序添加单个 AI 功能还是从头开始构建独立代理。每个包处理一部分工作，您可以单独使用它们或一起使用它们：

<div class="content-list" markdown="1">

- [Laravel 人工智能SDK](/docs/{{version}}/ai-sdk)为OpenAI、Anthropic、Gemini等AI提供商提供统一的API。使用它来构建代理及其工具、生成图像、转录音频、创建嵌入等等。
- [Laravel 匡威](/docs/{{version}}/converse)将您的代理连接到 Slack、Telegram、GitHub 以及您应用程序自己页面上的网络聊天。
- [Laravel MCP](/docs/{{version}}/mcp)让AI客户端（例如ChatGPT和Claude）与您的应用程序交互，并让您的代理调用外部MCP服务器上的工具。
- [Laravel 提升](/docs/{{version}}/boost)为编码代理提供 Claude Code 和 CursorLaravel等指南、文档和工具，以便他们编写准确的Laravel代码。

</div>

从哪里开始取决于您是将 AI 添加到现有应用程序还是构建新代理。

<a name="adding-ai-to-an-existing-application"></a>
## 将 AI 添加到现有应用程序

当您想要将 AI 添加到现有的Laravel应用程序时，请从[人工智能软件开发工具包](/docs/{{version}}/ai-sdk)开始。它为您提供了从您的PHP代码调用模型所需的一切，无论您是在总结文档、对支持票证进行分类，还是根据您自己的数据回答问题。

当您希望用户在 Slack、Telegram、GitHub 或您自己页面上的聊天小部件中与您的客服人员聊天时，请添加[Laravel 匡威](/docs/{{version}}/converse)。 Converse 是可选的，因此您可以在需要聊天集成时安装它。

为了让ChatGPT、Claude等人工智能客户端读取您的应用程序的数据或为您的用户执行操作，请添加[Laravel MCP](/docs/{{version}}/mcp)。它允许您将应用程序的某些部分公开为 MCP 客户端可以调用的工具、资源和提示。它也可以在另一个方向上发挥作用：您的代理可以[连接到外部 MCP 服务器](/docs/{{version}}/mcp#client)，例如 GitHub 或 Linear，并使用这些服务器提供的工具。

<a name="building-a-new-agent"></a>
## 建立一个新的代理

如果您正在构建新代理，请从[代理套件](/docs/{{version}}/agent-kit)开始。 Agent Kit 是一个Laravel入门套件，随 AI SDK、Converse、LaravelMCP 和LaravelBoost 安装并连接在一起。对话内存、Webhook 路由和队列处理均已配置，因此您可以使用一个命令创建应用程序并立即开始编写代理。

Agent Kit 不包含 Web 前端或用户身份验证。如果您希望用户在您的应用程序自己的页面上与您的代理聊天，请从Laravel的全栈[入门套件](/docs/{{version}}/starter-kits)之一开始，然后添加 AI SDK 和 Converse。
