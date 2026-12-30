# 贡献指南

- [错误报告](#bug-reports)
- [支持问题](#support-questions)
- [哪个分行？](#which-branch)
- [编译资源](#compiled-assets)
- [人工智能生成的贡献](#ai-generated-contributions)
- [安全漏洞](#security-vulnerabilities)
- [编码风格](#coding-style)
    - [PHP文档](#phpdoc)
    - [风格CI](#styleci)
- [行为准则](#code-of-conduct)

<a name="bug-reports"></a>
## 错误报告

为了鼓励积极协作，Laravel强烈鼓励解决问题的拉取请求，而不是解决 GitHub 问题。我们的大多数第一方软件包都禁用了 GitHub 问题。

如果您发现问题，请创建解决该问题的拉取请求。您的拉取请求应包含标题以及问题及其解决方案的清晰描述。您还应该包含尽可能多的相关信息以及演示该问题的代码示例。拉取请求的目标是让您自己和其他人轻松理解问题并验证修复。

如果您不知道如何解决问题，请向编码代理描述问题并使用它来尝试拉取请求。

仅当标记为“准备审查”（不是处于“草稿”状态）并且新功能的所有测试都通过时，才会审查拉取请求。处于“草稿”状态的挥之不去的非活动拉取请求将在几天后关闭。

Laravel源代码在 GitHub 上管理，每个Laravel项目都有存储库：

<div class="content-list" markdown="1">

- [Laravel 人工智能SDK](https://github.com/laravel/ai)
- [Laravel 申请](https://github.com/laravel/laravel)
- [Laravel 艺术](https://github.com/laravel/art)
- [Laravel 提升](https://github.com/laravel/boost)
- [Laravel 文档资料](https://github.com/laravel/docs)
- [Laravel Dusk](https://github.com/laravel/dusk)
- [Laravel Cashier 条纹](https://github.com/laravel/cashier)
- [Laravel Cashier 桨](https://github.com/laravel/cashier-paddle)
- [Laravel Echo](https://github.com/laravel/echo)
- [Laravel 特使](https://github.com/laravel/envoy)
- [Laravel 对开本](https://github.com/laravel/folio)
- [Laravel 框架](https://github.com/laravel/framework)
- [Laravel Horizon](https://github.com/laravel/horizon)
- [Laravel 护照](https://github.com/laravel/passport)
- [Laravel Pennant](https://github.com/laravel/pennant)
- [Laravel Pint](https://github.com/laravel/pint)
- [Laravel 提示](https://github.com/laravel/prompts)
- [Laravel Reverb](https://github.com/laravel/reverb)
- [Laravel Sail](https://github.com/laravel/sail)
- [Laravel Sanctum](https://github.com/laravel/sanctum)
- [Laravel Scout](https://github.com/laravel/scout)
- [Laravel Socialite](https://github.com/laravel/socialite)
- [Laravel 望远镜](https://github.com/laravel/telescope)
- [Laravel 入门套件（大师）](https://github.com/laravel/maestro)

</div>

<a name="support-questions"></a>
## 支持问题

Laravel的 GitHub 问题跟踪器无意提供Laravel帮助或支持。相反，请使用以下渠道之一：

<div class="content-list" markdown="1">

- [GitHub 讨论](https://github.com/laravel/framework/discussions)
- [Laracasts 论坛](https://laracasts.com/discuss)
- [Laravel.io论坛](https://laravel.io/forum)
- [堆栈溢出](https://stackoverflow.com/questions/tagged/laravel)
- [拉拉查特](https://larachat.co)
- [IRC](https://web.libera.chat/?nick=artisan&channels=#laravel)

</div>

<a name="which-branch"></a>
## 哪个分行？

**所有**错误修复都应发送到支持错误修复的最新版本（当前为`13.x`）。错误修复绝对不应该发送到`master`分支，除非它们修复了仅存在于即将发布的版本中的功能。

与当前版本**完全向后兼容**的**次要**功能可能会被发送到最新的稳定分支（当前为`13.x`）。

**主要**新功能或具有重大更改的功能应始终发送到包含即将发布的版本的`master`分支。

<a name="compiled-assets"></a>
## 编译资源

如果您提交的更改会影响已编译的文件，例如`laravel/laravel`存储库的`resources/css`或`resources/js`中的大部分文件，请不要提交已编译的文件。由于它们的体积太大，维护者实际上无法对其进行审查。这可以被利用作为将恶意代码注入Laravel的一种方式。为了防御性地防止这种情况，所有编译文件将由Laravel维护者生成并提交。

<a name="ai-generated-contributions"></a>
## 人工智能生成的贡献

我们感谢提交给Laravel的每一个拉取请求。然而，主要由人工智能生成且未经深思熟虑的人工审查和考虑的实质性贡献是不可接受的。

如果您选择使用人工智能工具来协助对框架进行大型或复杂的贡献，则最终的代码**必须**在提交之前经过彻底的审查、测试和理解。

拉取请求描述**必须**完全由贡献者编写。带有 AI 生成描述的拉取请求将被关闭。

**不会容忍完全由人工智能生成的大规模开放问题或拉取请求。**此类拉取请求将在未经审查的情况下关闭，并且贡献的用户可能会被阻止进入存储库。

我们鼓励贡献者熟悉现有的代码库，与社区互动，并提交反映他们自己对正在解决的问题的理解和仔细考虑的拉取请求。

<a name="security-vulnerabilities"></a>
## 安全漏洞

如果您发现Laravel内的安全漏洞，请发送电子邮件至我们的安全团队<a href="mailto:security@laravel.com">security@laravel.com</a>。所有安全漏洞都将得到及时解决。

<a name="coding-style"></a>
## 编码风格

Laravel遵循[PSR-2](https://github.com/php-fig/fig-standards/blob/master/accepted/PSR-2-coding-style-guide.md)编码标准和[PSR-4](https://github.com/php-fig/fig-standards/blob/master/accepted/PSR-4-autoloader.md)自动加载标准。

<a name="phpdoc"></a>
### PHP文档

下面是有效的Laravel文档块的示例。请注意，`@param`属性后面跟着两个空格、参数类型、另外两个空格，最后是变量名称：

```php
/**
 * Register a binding with the container.
 *
 * @param  string|array  $abstract
 * @param  \Closure|string|null  $concrete
 * @param  bool  $shared
 * @return void
 *
 * @throws \Exception
 */
public function bind($abstract, $concrete = null, $shared = false)
{
    // ...
}
```

当由于使用原生类型而导致`@param`或`@return`属性多余时，可以将其删除：

```php
/**
 * Execute the job.
 * [tl! remove]
 * @return void [tl! remove]
 */
public function handle(AudioProcessor $processor): void
{
    // ...
}
```

然而，当原生类型为泛型时，请通过使用`@param`或`@return`属性来指定泛型类型：

```php
/**
 * Get the attachments for the message.
 * [tl! add]
 * @return array<int, \Illuminate\Mail\Mailables\Attachment> [tl! add]
 */
public function attachments(): array
{
    return [
        Attachment::fromStorage('/path/to/file'),
    ];
}
```

<a name="styleci"></a>
### 风格CI

如果您的代码样式不完美，请不要担心！合并拉取请求后，[风格CI](https://styleci.io/)将自动将任何样式修复合并到Laravel存储库中。这使我们能够专注于贡献的内容而不是代码风格。

<a name="code-of-conduct"></a>
## 行为准则

Laravel行为准则源自Ruby行为准则。任何违反行为准则的行为都可以报告给 Taylor Otwell (taylor@laravel.com)：

<div class="content-list" markdown="1">

- 参与者将容忍反对意见。
- 参与者必须确保他们的语言和行为不含有人身攻击和贬低个人的言论。
- 在解释他人的言语和行为时，参与者应始终抱有良好的意图。
- 可以合理地视为骚扰的行为是不会容忍的。

</div>
