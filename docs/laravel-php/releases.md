# 发行说明

- [版本控制方案](#versioning-scheme)
- [支持策略](#support-policy)
- [Laravel 13](#laravel-13)

<a name="versioning-scheme"></a>
## 版本控制方案

Laravel及其其他第一方包遵循[语义版本控制](https://semver.org)。主要框架版本每年发布一次（~第一季度），而次要版本和补丁版本可能每周发布一次。次要版本和补丁版本**绝不**包含重大更改。

当从应用程序或包中引用Laravel框架或其组件时，您应该始终使用版本约束，例如`^13.0`，因为Laravel的主要版本确实包含重大更改。但是，我们始终努力确保您可以在一天或更短的时间内更新到新的主要版本。

<a name="named-arguments"></a>
#### 命名参数

Laravel的向后兼容性准则不涵盖[命名参数](https://www.php.net/manual/en/functions.arguments.php#functions.named-arguments)。必要时我们可以选择重命名函数参数，以改进Laravel代码库。因此，在调用Laravel方法时使用命名参数应谨慎进行，并了解参数名称将来可能会发生变化。

<a name="support-policy"></a>
## 支持策略

对于所有Laravel版本，错误修复提供 18 个月，安全修复提供 2 年。对于所有其他库，只有最新的主要版本才会收到错误修复。另外，请检查数据库版本[支持Laravel](/docs/{{version}}/database#introduction)。

<div class="overflow-auto">

| 版本 | PHP (*)   | 发布             | 错误修复直至     | 安全修复直至 |
| ------- |-----------| ------------------- | ------------------- | -------------------- |
| 10      | 8.1 - 8.3 | 2023 年 2 月 14 日 | 2024 年 8 月 6 日    | 2025 年 2 月 4 日   |
| 11      | 8.2 - 8.4 | 2024 年 3 月 12 日    | 2025 年 9 月 3 日 | 2026 年 3 月 12 日     |
| 12      | 8.2 - 8.5 | 2025 年 2 月 24 日 | 2026 年 8 月 13 日   | 2027 年 2 月 24 日  |
| 13      | 8.3 - 8.5 | 2026 年 3 月 17 日    | 2027 年第三季度             | 2028 年 3 月 17 日     |

</div>

<div class="version-colors">
    <div class="end-of-life">
        <div class="color-box"></div>
        <div>End of life</div>
    </div>
    <div class="security-fixes">
        <div class="color-box"></div>
        <div>Security fixes only</div>
    </div>
</div>

(*) 支持PHP个版本

<a name="laravel-13"></a>
## Laravel 13

Laravel13 延续Laravel的年度发布节奏，重点关注 AI 原生工作流程、更强大的默认设置和更具表现力的开发人员 API。此版本包括第一方 AI 原语、JSON:API 资源、语义/向量搜索功能以及跨队列、缓存和安全性的增量改进。

<a name="minimal-breaking-changes"></a>
### 最小的重大变化

在这个发布周期中，我们的主要关注点是尽量减少重大变更。相反，我们致力于在不破坏现有应用程序的情况下全年持续改进生活质量。

因此，Laravel13 版本在工作量方面是一个相对较小的升级，同时仍然提供了大量的新功能。有鉴于此，大多数Laravel应用程序可以升级到Laravel13，而无需更改太多应用程序代码。

<a name="php-8"></a>
### PHP 8.3

Laravel13.x 至少需要PHP8.3 版本。

<a name="ai-sdk"></a>
### Laravel 人工智能SDK

Laravel13 引入了第一方[Laravel 人工智能SDK](https://laravel.com/ai)，为文本生成、工具调用代理、嵌入、音频、图像和矢量存储集成提供统一的 API。

借助 AI SDK，您可以构建与提供商无关的 AI 功能，同时保持一致的Laravel原生开发人员体验。

例如，可以通过一次调用来提示基本代理：

```php
use App\Ai\Agents\SalesCoach;

$response = SalesCoach::make()->prompt('Analyze this sales transcript...');

return (string) $response;
```

LaravelAI SDK还可以生成图像、音频和嵌入：

对于视觉生成用例，SDK 提供了一个干净的 API，用于根据简单语言提示创建图像：

```php
use Laravel\Ai\Image;

$image = Image::of('A donut sitting on the kitchen counter')->generate();

$rawContent = (string) $image;
```

对于语音体验，您可以从文本中合成听起来自然的音频，以用于助理、旁白和辅助功能：

```php
use Laravel\Ai\Audio;

$audio = Audio::of('I love coding with Laravel.')->generate();

$rawContent = (string) $audio;
```

对于语义搜索和检索工作流程，您可以直接从字符串生成嵌入：

```php
use Illuminate\Support\Str;

$embeddings = Str::of('Napa Valley has great wine.')->toEmbeddings();
```

<a name="json-api"></a>
### JSON：API 资源

Laravel现在包含第一方[JSON：API资源](/docs/{{version}}/eloquent-resources#jsonapi-resources)，可以轻松返回符合 JSON:API 规范的响应。

JSON:API 资源处理资源对象序列化、关系包含、稀疏字段集、链接和符合 JSON:API 的响应标头。

<a name="request-forgery-protection"></a>
### 请求防伪保护

为了安全起见，Laravel的[请求防伪保护](/docs/{{version}}/csrf#preventing-csrf-requests)中间件已得到增强并形式化为`PreventRequestForgery`，添加了源感知请求验证，同时保留了与基于令牌的CSRF保护的兼容性。

<a name="queue-routing"></a>
### 队列路由

Laravel13通过`Queue::route(...)`添加[按类别进行队列路由](/docs/{{version}}/queues#queue-routing)，允许您在一个中心位置为特定任务定义默认队列/连接路由规则：

```php
Queue::route(ProcessPodcast::class, connection: 'redis', queue: 'podcasts');
```

<a name="php-attributes"></a>
### 扩展PHP属性

Laravel13 继续在整个框架中扩展第一方PHP属性支持，使常见配置和行为问题更具声明性，并与您的类和方法共置。

新增功能包括 [`#[Middleware]`](/docs/{{version}}/controllers#controller-middleware) 和 [`#[Authorize]`](/docs/{{version}}/controllers#authorization-attributes) 等控制器与授权特性，以及用于控制队列任务的 [`#[Tries]`](/docs/{{version}}/queues#max-job-attempts-and-timeout)、[`#[Backoff]`](/docs/{{version}}/queues#dealing-with-failed-jobs)、[`#[Timeout]`](/docs/{{version}}/queues#max-job-attempts-and-timeout) 和 [`#[FailOnTimeout]`](/docs/{{version}}/queues#failing-on-timeout)。

例如，控制器中间件和策略检查现在可以直接在类和方法上声明：

```php
<?php

namespace App\Http\Controllers;

use App\Models\Comment;
use App\Models\Post;
use Illuminate\Routing\Attributes\Controllers\Authorize;
use Illuminate\Routing\Attributes\Controllers\Middleware;

#[Middleware('auth')]
class CommentController
{
    #[Middleware('subscribed')]
    #[Authorize('create', [Comment::class, 'post'])]
    public function store(Post $post)
    {
        // ...
    }
}
```

还跨Eloquent、事件、通知、验证、测试和资源序列化 API 引入了其他属性，为您在框架的更多领域提供了一致的属性优先选项。

<a name="cache-touch"></a>
### 缓存 TTL 扩展

Laravel现在包括[`Cache::touch(...)`](/docs/{{version}}/cache)，它允许您扩展现有缓存项的 TTL，而无需检索和重新存储其值。

<a name="semantic-search"></a>
### 语义/矢量搜索

Laravel13 通过本机向量查询支持、嵌入工作流程以及[搜索](/docs/{{version}}/search#semantic-vector-search)、[查询](/docs/{{version}}/queries#vector-similarity-clauses)和[人工智能软件开发工具包](/docs/{{version}}/ai-sdk#embeddings)中记录的相关 API 深化了其语义搜索故事。

这些功能使得使用 PostgreSQL + `pgvector` 可以轻松构建人工智能驱动的搜索体验，包括针对直接从字符串生成的嵌入进行相似性搜索。

例如，您可以直接从查询生成器运行语义相似性搜索：

```php
$documents = DB::table('documents')
    ->whereVectorSimilarTo('embedding', 'Best wineries in Napa Valley')
    ->limit(10)
    ->get();
```
