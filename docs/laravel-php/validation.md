# 数据验证

- [简介](#introduction)
- [验证快速入门](#validation-quickstart)
    - [定义路由](#quick-defining-the-routes)
    - [创建控制器](#quick-creating-the-controller)
    - [编写验证逻辑](#quick-writing-the-validation-logic)
    - [显示验证错误](#quick-displaying-the-validation-errors)
    - [重新填充表单](#repopulating-forms)
    - [关于可选字段的注释](#a-note-on-optional-fields)
    - [验证错误响应格式](#validation-error-response-format)
- [表单请求验证](#form-request-validation)
    - [创建表单请求](#creating-form-requests)
    - [授权表单请求](#authorizing-form-requests)
    - [自定义错误消息](#customizing-the-error-messages)
    - [准备验证输入](#preparing-input-for-validation)
- [手动创建验证器](#manually-creating-validators)
    - [自动重定向](#automatic-redirection)
    - [命名错误包](#named-error-bags)
    - [自定义错误消息](#manual-customizing-the-error-messages)
    - [执行附加验证](#performing-additional-validation)
- [使用经过验证的输入](#working-with-validated-input)
- [处理错误消息](#working-with-error-messages)
    - [在语言文件中指定自定义消息](#specifying-custom-messages-in-language-files)
    - [指定语言文件中的属性](#specifying-attribute-in-language-files)
    - [指定语言文件中的值](#specifying-values-in-language-files)
- [可用的验证规则](#available-validation-rules)
    - [规则制定者](#rule-builders)
- [有条件添加规则](#conditionally-adding-rules)
- [验证数组](#validating-arrays)
    - [验证嵌套数组输入](#validating-nested-array-input)
    - [错误消息索引和位置](#error-message-indexes-and-positions)
- [验证文件](#validating-files)
- [验证密码](#validating-passwords)
- [从 JSON 模式派生规则](#deriving-rules-from-json-schemas)
- [自定义验证规则](#custom-validation-rules)
    - [使用规则对象](#using-rule-objects)
    - [使用闭包](#using-closures)
    - [隐含规则](#implicit-rules)

<a name="introduction"></a>
## 简介

Laravel提供了几种不同的方法来验证应用程序的传入数据。最常见的是对所有传入 HTTP 请求使用可用的`validate`方法。但是，我们还将讨论其他验证方法。

Laravel包括各种方便的验证规则，您可以将其应用于数据，甚至提供验证给定数据库表中的值是否唯一的能力。我们将详细介绍每条验证规则，以便您熟悉Laravel的所有验证功能。

<a name="validation-quickstart"></a>
## 验证快速入门

要了解Laravel强大的验证功能，让我们看一个验证表单并向用户显示错误消息的完整示例。通过阅读此高级概述，您将能够对如何使用Laravel验证传入请求数据有一个很好的总体了解：

<a name="quick-defining-the-routes"></a>
### 定义路由

首先，假设我们在`routes/web.php`文件中定义了以下路由：

```php
use App\Http\Controllers\PostController;

Route::get('/post/create', [PostController::class, 'create']);
Route::post('/post', [PostController::class, 'store']);
```

`GET`路由将显示一个表单，供用户创建新博客文章，而`POST`路由将把新博客文章存储在数据库中。

<a name="quick-creating-the-controller"></a>
### 创建控制器

接下来，让我们看一下处理这些路由的传入请求的简单控制器。我们暂时将`store`方法留空：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\View\View;

class PostController extends Controller
{
    /**
     * Show the form to create a new blog post.
     */
    public function create(): View
    {
        return view('post.create');
    }

    /**
     * Store a new blog post.
     */
    public function store(Request $request): RedirectResponse
    {
        // Validate and store the blog post...

        $post = /** ... */

        return to_route('post.show', ['post' => $post->id]);
    }
}
```

<a name="quick-writing-the-validation-logic"></a>
### 编写验证逻辑

现在我们准备好用验证新博客文章的逻辑填充我们的`store`方法。为此，我们将使用`Illuminate\Http\Request`对象提供的`validate`方法。如果验证规则通过，您的代码将继续正常执行；然而，如果验证失败，将抛出`Illuminate\Validation\ValidationException`异常，并且正确的错误响应将自动发送回用户。

如果在传统 HTTP 请求期间验证失败，将生成对先前 URL 的重定向响应。如果传入的请求是XHR请求，则会返回[包含验证错误消息的 JSON 响应](#validation-error-response-format)。

为了更好地理解`validate`方法，让我们回到`store`方法：

```php
/**
 * Store a new blog post.
 */
public function store(Request $request): RedirectResponse
{
    $validated = $request->validate([
        'title' => ['required', 'unique:posts', 'max:255'],
        'body' => ['required'],
    ]);

    // The blog post is valid...

    return redirect('/posts');
}
```

可以看到，验证规则被传入`validate`方法中。不用担心 - 所有可用的验证规则都是[有记录的](#available-validation-rules)。同样，如果验证失败，将自动生成正确的响应。如果验证通过，我们的控制器将继续正常执行。

此外，您可以使用`validateWithBag`方法来验证请求并将任何错误消息存储在[命名错误包](#named-error-bags)中：

```php
$validated = $request->validateWithBag('post', [
    'title' => ['required', 'unique:posts', 'max:255'],
    'body' => ['required'],
]);
```

<a name="stopping-on-first-validation-failure"></a>
#### 第一次验证失败时停止

有时，您可能希望在第一次验证失败后停止对属性运行验证规则。为此，请将`bail`规则分配给该属性：

```php
$request->validate([
    'title' => ['bail', 'required', 'unique:posts', 'max:255'],
    'body' => ['required'],
]);
```

在此示例中，如果`title`属性上的`unique`规则失败，则不会检查`max`规则。规则将按照分配的顺序进行验证。

<a name="a-note-on-nested-attributes"></a>
#### 关于嵌套属性的注释

如果传入的 HTTP 请求包含“嵌套”字段数据，您可以使用“点”语法在验证规则中指定这些字段：

```php
$request->validate([
    'title' => ['required', 'unique:posts', 'max:255'],
    'author.name' => ['required'],
    'author.description' => ['required'],
]);
```

另一方面，如果您的字段名称包含文字句点，则可以通过使用反斜杠转义句点来显式防止将其解释为“点”语法：

```php
$request->validate([
    'title' => ['required', 'unique:posts', 'max:255'],
    'v1\.0' => ['required'],
]);
```

<a name="quick-displaying-the-validation-errors"></a>
### 显示验证错误

那么，如果传入的请求字段未通过给定的验证规则怎么办？如前所述，Laravel会自动将用户重定向回之前的位置。此外，所有验证错误和[请求输入](/docs/{{version}}/requests#retrieving-old-input)将自动变为[闪现到会话](/docs/{{version}}/session#flash-data)。

`$errors`变量由`Illuminate\View\Middleware\ShareErrorsFromSession`中间件与应用程序的所有视图共享，该中间件由`web`中间件组提供。当应用此中间件时，`$errors`变量将始终在您的视图中可用，使您可以方便地假设`$errors`变量始终已定义并且可以安全使用。 `$errors`变量将是`Illuminate\Support\MessageBag`的实例。有关使用此对象的更多信息，[查看它的文档](#working-with-error-messages)。

因此，在我们的示例中，当验证失败时，用户将被重定向到我们控制器的`create`方法，从而允许我们在视图中显示错误消息：

```blade
<!-- /resources/views/post/create.blade.php -->

<h1>Create Post</h1>

@if ($errors->any())
    <div class="alert alert-danger">
        <ul>
            @foreach ($errors->all() as $error)
                <li>{{ $error }}</li>
            @endforeach
        </ul>
    </div>
@endif

<!-- Create Post Form -->
```

<a name="quick-customizing-the-error-messages"></a>
#### 自定义错误消息

Laravel的内置验证规则每个都有一条错误消息，该消息位于应用程序的`lang/en/validation.php`文件中。如果您的应用程序没有`lang`目录，您可以使用`lang:publish` Artisan命令指示Laravel创建它。

在`lang/en/validation.php`文件中，您将找到每个验证规则的翻译条目。您可以根据应用程序的需要自由更改或修改这些消息。

此外，您可以将此文件复制到其他语言目录，以将消息翻译为您的应用程序语言。要了解有关Laravel本地化的更多信息，请查看完整的[本地化文档](/docs/{{version}}/localization)。

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

<a name="quick-xhr-requests-and-validation"></a>
#### XHR 请求和验证

在此示例中，我们使用传统形式将数据发送到应用程序。然而，许多应用程序从 JavaScript 支持的前端接收 XHR 请求。在 XHR 请求期间使用`validate`方法时，Laravel将不会生成重定向响应。相反，Laravel生成[包含所有验证错误的 JSON 响应](#validation-error-response-format)。此 JSON 响应将与 422 HTTP 状态代码一起发送。

<a name="the-at-error-directive"></a>
#### `@error`指令

您可以使用`@error` [Blade](/docs/{{version}}/blade)指令来快速确定给定属性是否存在验证错误消息。在`@error`指令中，您可以回显`$message`变量来显示错误消息：

```blade
<!-- /resources/views/post/create.blade.php -->

<label for="title">Post Title</label>

<input
    id="title"
    type="text"
    name="title"
    class="@error('title') is-invalid @enderror"
/>

@error('title')
    <div class="alert alert-danger">{{ $message }}</div>
@enderror
```

如果您使用[命名错误包](#named-error-bags)，您可以将错误包的名称作为第二个参数传递给`@error`指令：

```blade
<input ... class="@error('title', 'post') is-invalid @enderror">
```

<a name="repopulating-forms"></a>
### 重新填充表单

当Laravel由于验证错误而生成重定向响应时，框架将自动[将请求的所有输入刷新到会话中](/docs/{{version}}/session#flash-data)。这样做是为了您可以在下一个请求期间方便地访问输入并重新填充用户尝试提交的表单。

要检索先前请求中闪现的输入，请在`Illuminate\Http\Request`的实例上调用`old`方法。 `old`方法将从[会话](/docs/{{version}}/session)中拉取之前闪现的输入数据：

```php
$title = $request->old('title');
```

Laravel还提供了一个全局的`old`助手。如果您在[Blade 模板](/docs/{{version}}/blade)中显示旧的输入，则使用`old`帮助程序重新填充表单会更方便。如果给定字段不存在旧输入，则返回`null`：

```blade
<input type="text" name="title" value="{{ old('title') }}">
```

<a name="a-note-on-optional-fields"></a>
### 关于可选字段的注释

默认情况下，Laravel包含应用程序全局中间件堆栈中的`TrimStrings`和`ConvertEmptyStringsToNull`中间件。因此，如果您不希望验证器将`null`值视为无效，您通常需要将“可选”请求字段标记为`nullable`。例如：

```php
$request->validate([
    'title' => ['required', 'unique:posts', 'max:255'],
    'body' => ['required'],
    'publish_at' => ['nullable', 'date'],
]);
```

在此示例中，我们指定`publish_at`字段可以是`null`或有效的日期表示形式。如果规则定义中没有添加`nullable`修饰符，验证器将认为`null`是无效日期。

<a name="validation-error-response-format"></a>
### 验证错误响应格式

当您的应用程序抛出`Illuminate\Validation\ValidationException`异常并且传入的 HTTP 请求需要 JSON 响应时，Laravel将自动为您格式化错误消息并返回`422 Unprocessable Entity`HTTP 响应。

您可以在下面查看验证错误的 JSON 响应格式的示例。请注意，嵌套错误键被展平为“点”表示法格式：

```json
{
    "message": "The team name field must be a string. (and 4 more errors)",
    "errors": {
        "team_name": [
            "The team name field must be a string.",
            "The team name field must be at least 1 characters."
        ],
        "authorization.role": [
            "The selected authorization.role is invalid."
        ],
        "users.0.email": [
            "The users.0.email field is required."
        ],
        "users.2.email": [
            "The users.2.email field must be a valid email address."
        ]
    }
}
```

<a name="form-request-validation"></a>
## 表单请求验证

<a name="creating-form-requests"></a>
### 创建表单请求

对于更复杂的验证场景，您可能希望创建一个“表单请求”。表单请求是自定义请求类，封装了自己的验证和授权逻辑。要创建表单请求类，您可以使用`make:request` ArtisanCLI命令：

```shell
php artisan make:request StorePostRequest
```

生成的表单请求类会放在`app/Http/Requests`目录下。如果该目录不存在，则运行`make:request`命令时会创建该目录。 Laravel生成的每个表单请求有两种方法：`authorize`和`rules`。

正如您可能已经猜到的，`authorize`方法负责确定当前经过身份验证的用户是否可以执行请求所表示的操作，而`rules`方法返回应应用于请求数据的验证规则：

```php
/**
 * Get the validation rules that apply to the request.
 *
 * @return array<string, \Illuminate\Contracts\Validation\ValidationRule|array<mixed>|string>
 */
public function rules(): array
{
    return [
        'title' => ['required', 'unique:posts', 'max:255'],
        'body' => ['required'],
    ];
}
```

> [!NOTE]
> 您可以在`rules`方法的签名中键入提示您需要的任何依赖项。它们将通过Laravel [服务容器](/docs/{{version}}/container)自动解决。

那么，验证规则是如何评估的呢？您所需要做的就是在控制器方法上键入提示请求。传入的表单请求在调用控制器方法之前进行验证，这意味着您不需要使用任何验证逻辑来扰乱控制器：

```php
/**
 * Store a new blog post.
 */
public function store(StorePostRequest $request): RedirectResponse
{
    // The incoming request is valid...

    // Retrieve the validated input data...
    $validated = $request->validated();

    // Retrieve a portion of the validated input data...
    $validated = $request->safe()->only(['name', 'email']);
    $validated = $request->safe()->except(['name', 'email']);

    // Store the blog post...

    return redirect('/posts');
}
```

如果验证失败，将生成重定向响应以将用户发送回之前的位置。错误也会闪现到会话中，以便可以显示。如果请求是XHR请求，则会向用户返回一个状态码为422的HTTP响应，其中包含[验证错误的 JSON 表示](#validation-error-response-format)。

> [!NOTE]
> 需要将实时表单请求验证添加到您的Inertia供电的Laravel前端？参见[Laravel 预知](/docs/{{version}}/precognition)。

<a name="performing-additional-validation-on-form-requests"></a>
#### 执行附加验证

有时，您需要在初始验证完成后执行额外的验证。您可以使用表单请求的`after`方法来完成此操作。

`after`方法应该返回一个可调用或闭包的数组，这些数组将在验证完成后被调用。给定的可调用对象将收到一个`Illuminate\Validation\Validator`实例，允许您在必要时引发其他错误消息：

```php
use Illuminate\Validation\Validator;

/**
 * Get the "after" validation callables for the request.
 */
public function after(): array
{
    return [
        function (Validator $validator) {
            if ($this->somethingElseIsInvalid()) {
                $validator->errors()->add(
                    'field',
                    'Something is wrong with this field!'
                );
            }
        }
    ];
}
```

如前所述，`after`方法返回的数组也可能包含可调用的类。这些类的`__invoke`方法将接收一个`Illuminate\Validation\Validator`实例：

```php
use App\Validation\ValidateShippingTime;
use App\Validation\ValidateUserStatus;
use Illuminate\Validation\Validator;

/**
 * Get the "after" validation callables for the request.
 */
public function after(): array
{
    return [
        new ValidateUserStatus,
        new ValidateShippingTime,
        function (Validator $validator) {
            //
        }
    ];
}
```

<a name="request-stopping-on-first-validation-rule-failure"></a>
#### 第一次验证失败时停止

通过将`StopOnFirstFailure`属性添加到您的请求类中，您可以通知验证器一旦发生单个验证失败，它应该停止验证所有属性：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\StopOnFirstFailure;
use Illuminate\Foundation\Http\FormRequest;

#[StopOnFirstFailure]
class StorePostRequest extends FormRequest
{
    // ...
}
```

<a name="request-failing-on-unknown-fields"></a>
#### 在未知领域失败

通过将`FailOnUnknownFields`属性添加到您的请求类中，您可以指示Laravel拒绝任何未由您的请求验证规则定义的传入字段：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\FailOnUnknownFields;
use Illuminate\Foundation\Http\FormRequest;

#[FailOnUnknownFields]
class StorePostRequest extends FormRequest
{
    public function rules(): array
    {
        return [
            'title' => ['required', 'string'],
            'body' => ['required', 'string'],
        ];
    }
}
```

您还可以为来自`AppServiceProvider`的所有表单请求全局启用此行为：

```php
use Illuminate\Foundation\Http\FormRequest;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    FormRequest::failOnUnknownFields();
}
```

如果需要，您可以通过将`false`传递给属性来禁用特定请求的此行为：

```php
#[FailOnUnknownFields(false)]
class PublicWebhookRequest extends FormRequest
{
    // ...
}
```

拒绝未知字段可以防止意外的输入键更深入地流入应用程序，从而针对批量分配样式问题提供额外的保护。但是，您仍然应该配置模型的`$fillable`/`$guarded`属性，并且仅保留可信的、经过验证的输入。

<a name="customizing-the-redirect-location"></a>
#### 自定义重定向位置

当表单请求验证失败时，将生成重定向响应以将用户发送回之前的位置。但是，您可以自由自定义此行为。为此，您可以在表单请求中使用`RedirectTo`属性：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\RedirectTo;
use Illuminate\Foundation\Http\FormRequest;

#[RedirectTo('/dashboard')]
class StorePostRequest extends FormRequest
{
    // ...
}
```

或者，如果您想将用户重定向到命名路由，您可以使用`RedirectToRoute`属性来代替：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\RedirectToRoute;
use Illuminate\Foundation\Http\FormRequest;

#[RedirectToRoute('dashboard')]
class StorePostRequest extends FormRequest
{
    // ...
}
```

<a name="customizing-the-error-bag"></a>
#### 自定义错误包

当表单请求验证失败时，错误会闪现到`default`错误包中。如果您需要将错误存储在不同的[命名错误包](#named-error-bags)中，您可以在表单请求中使用`ErrorBag`属性：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\ErrorBag;
use Illuminate\Foundation\Http\FormRequest;

#[ErrorBag('login')]
class LoginRequest extends FormRequest
{
    // ...
}
```

<a name="authorizing-form-requests"></a>
### 授权表单请求

表单请求类还包含一个`authorize`方法。在此方法中，您可以确定经过身份验证的用户是否确实有权更新给定资源。例如，您可以确定用户是否真正拥有他们尝试更新的博客评论。最有可能的是，您将通过此方法与您的[授权门和策略](/docs/{{version}}/authorization)进行交互：

```php
use App\Models\Comment;

/**
 * Determine if the user is authorized to make this request.
 */
public function authorize(): bool
{
    $comment = Comment::find($this->route('comment'));

    return $comment && $this->user()->can('update', $comment);
}
```

由于所有表单请求都扩展了基本的Laravel请求类，因此我们可以使用`user`方法来访问当前经过身份验证的用户。另外，请注意上例中对`route`方法的调用。该方法允许您访问正在调用的路由上定义的 URI 参数，例如下面示例中的`{comment}`参数：

```php
Route::post('/comment/{comment}');
```

因此，如果您的应用程序利用[路由模型绑定](/docs/{{version}}/routing#route-model-binding)，则通过将解析的模型作为请求的属性访问，您的代码可能会变得更加简洁：

```php
return $this->user()->can('update', $this->comment);
```

如果`authorize`方法返回`false`，则将自动返回带有 403 状态码的 HTTP 响应，并且您的控制器方法将不会执行。

如果您打算在应用程序的其他部分处理该请求的授权逻辑，您可以完全删除`authorize`方法，或者直接返回`true`：

```php
/**
 * Determine if the user is authorized to make this request.
 */
public function authorize(): bool
{
    return true;
}
```

> [!NOTE]
> 您可以在`authorize`方法的签名中键入提示所需的任何依赖项。它们将通过Laravel [服务容器](/docs/{{version}}/container)自动解决。

<a name="customizing-the-error-messages"></a>
### 自定义错误消息

您可以通过覆盖`messages`方法来自定义表单请求使用的错误消息。此方法应返回属性/规则对及其相应错误消息的数组：

```php
/**
 * Get the error messages for the defined validation rules.
 *
 * @return array<string, string>
 */
public function messages(): array
{
    return [
        'title.required' => 'A title is required',
        'body.required' => 'A message is required',
    ];
}
```

<a name="customizing-the-validation-attributes"></a>
#### 自定义验证属性

许多Laravel的内置验证规则错误消息都包含`:attribute`占位符。如果您希望将验证消息中的`:attribute`占位符替换为自定义属性名称，您可以通过覆盖`attributes`方法来指定自定义名称。此方法应返回属性/名称对的数组：

```php
/**
 * Get custom attributes for validator errors.
 *
 * @return array<string, string>
 */
public function attributes(): array
{
    return [
        'email' => 'email address',
    ];
}
```

<a name="preparing-input-for-validation"></a>
### 准备验证输入

如果您需要在应用验证规则之前准备或清理请求中的任何数据，您可以使用`prepareForValidation`方法：

```php
use Illuminate\Support\Str;

/**
 * Prepare the data for validation.
 */
protected function prepareForValidation(): void
{
    $this->merge([
        'slug' => Str::slug($this->slug),
    ]);
}
```

同样，如果验证完成后需要对任何请求数据进行归一化，可以使用`passedValidation`方法：

```php
/**
 * Handle a passed validation attempt.
 */
protected function passedValidation(): void
{
    $this->replace(['name' => 'Taylor']);
}
```

<a name="manually-creating-validators"></a>
## 手动创建验证器

如果您不想在请求上使用`validate`方法，您可以使用`Validator` [门面](/docs/{{version}}/facades)手动创建验证器实例。门面上的`make`方法生成一个新的验证器实例：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Validator;

class PostController extends Controller
{
    /**
     * Store a new blog post.
     */
    public function store(Request $request): RedirectResponse
    {
        $validator = Validator::make($request->all(), [
            'title' => ['required', 'unique:posts', 'max:255'],
            'body' => ['required'],
        ]);

        if ($validator->fails()) {
            return redirect('/post/create')
                ->withErrors($validator)
                ->withInput();
        }

        // Retrieve the validated input...
        $validated = $validator->validated();

        // Retrieve a portion of the validated input...
        $validated = $validator->safe()->only(['name', 'email']);
        $validated = $validator->safe()->except(['name', 'email']);

        // Store the blog post...

        return redirect('/posts');
    }
}
```

传递给`make`方法的第一个参数是正在验证的数据。第二个参数是应应用于数据的验证规则的数组。

判断请求验证是否失败后，可以使用`withErrors`方法将错误信息闪现到会话中。使用此方法时，重定向后，`$errors`变量将自动与您的视图共享，使您可以轻松地将它们显示给用户。 `withErrors`方法接受验证器、`MessageBag`或PHP `array`。

#### 第一次验证失败时停止

`stopOnFirstFailure`方法将通知验证器一旦发生单次验证失败就应该停止验证所有属性：

```php
if ($validator->stopOnFirstFailure()->fails()) {
    // ...
}
```

<a name="automatic-redirection"></a>
### 自动重定向

如果您想手动创建验证器实例，但仍然利用 HTTP 请求的`validate`方法提供的自动重定向，您可以在现有验证器实例上调用`validate`方法。如果验证失败，用户将自动被重定向，或者，如果是 XHR 请求，则[将返回 JSON 响应](#validation-error-response-format)：

```php
Validator::make($request->all(), [
    'title' => ['required', 'unique:posts', 'max:255'],
    'body' => ['required'],
])->validate();
```

如果验证失败，可以使用`validateWithBag`方法将错误信息存储在[命名错误包](#named-error-bags)中：

```php
Validator::make($request->all(), [
    'title' => ['required', 'unique:posts', 'max:255'],
    'body' => ['required'],
])->validateWithBag('post');
```

<a name="named-error-bags"></a>
### 命名错误包

如果您在一个页面上有多个表单，您可能希望将包含验证错误的`MessageBag`命名，以便您检索特定表单的错误消息。要实现此目的，请将名称作为第二个参数传递给`withErrors`：

```php
return redirect('/register')->withErrors($validator, 'login');
```

然后，您可以从`$errors`变量访问命名的`MessageBag`实例：

```blade
{{ $errors->login->first('email') }}
```

<a name="manual-customizing-the-error-messages"></a>
### 自定义错误消息

如果需要，您可以提供验证器实例应使用的自定义错误消息，而不是Laravel提供的默认错误消息。有多种方法可以指定自定义消息。首先，您可以将自定义消息作为第三个参数传递给`Validator::make`方法：

```php
$validator = Validator::make($input, $rules, $messages = [
    'required' => 'The :attribute field is required.',
]);
```

在本例中，`:attribute`占位符将被验证字段的实际名称替换。您还可以在验证消息中使用其他占位符。例如：

```php
$messages = [
    'same' => 'The :attribute and :other must match.',
    'size' => 'The :attribute must be exactly :size.',
    'between' => 'The :attribute value :input is not between :min - :max.',
    'in' => 'The :attribute must be one of the following types: :values',
];
```

<a name="specifying-a-custom-message-for-a-given-attribute"></a>
#### 为给定属性指定自定义消息

有时您可能希望仅为特定属性指定自定义错误消息。您可以使用“点”表示法来执行此操作。首先指定属性名称，然后指定规则：

```php
$messages = [
    'email.required' => 'We need to know your email address!',
];
```

<a name="specifying-custom-attribute-values"></a>
#### 指定自定义属性值

许多Laravel的内置错误消息都包含一个`:attribute`占位符，该占位符被替换为正在验证的字段或属性的名称。要自定义用于替换特定字段的这些占位符的值，您可以将自定义属性数组作为第四个参数传递给`Validator::make`方法：

```php
$validator = Validator::make($input, $rules, $messages, [
    'email' => 'email address',
]);
```

<a name="performing-additional-validation"></a>
### 执行附加验证

有时，您需要在初始验证完成后执行额外的验证。您可以使用验证器的`after`方法来完成此操作。 `after`方法接受一个闭包或一个可调用数组，它们将在验证完成后被调用。给定的可调用对象将收到一个`Illuminate\Validation\Validator`实例，允许您在必要时引发其他错误消息：

```php
use Illuminate\Support\Facades\Validator;

$validator = Validator::make(/* ... */);

$validator->after(function ($validator) {
    if ($this->somethingElseIsInvalid()) {
        $validator->errors()->add(
            'field', 'Something is wrong with this field!'
        );
    }
});

if ($validator->fails()) {
    // ...
}
```

如前所述，`after`方法还接受可调用数组，如果您的“验证后”逻辑封装在可调用类中，这将特别方便，该类将通过其`__invoke`方法接收`Illuminate\Validation\Validator`实例：

```php
use App\Validation\ValidateShippingTime;
use App\Validation\ValidateUserStatus;

$validator->after([
    new ValidateUserStatus,
    new ValidateShippingTime,
    function ($validator) {
        // ...
    },
]);
```

<a name="working-with-validated-input"></a>
## 使用经过验证的输入

使用表单请求或手动创建的验证器实例验证传入请求数据后，您可能希望检索实际经过验证的传入请求数据。这可以通过多种方式来完成。首先，您可以在表单请求或验证器实例上调用`validated`方法。此方法返回已验证数据的数组：

```php
$validated = $request->validated();

$validated = $validator->validated();
```

或者，您可以在表单请求或验证器实例上调用`safe`方法。该方法返回`Illuminate\Support\ValidatedInput`的实例。该对象公开`only`、`except`和`all`方法来检索已验证数据的子集或已验证数据的整个数组：

```php
$validated = $request->safe()->only(['name', 'email']);

$validated = $request->safe()->except(['name', 'email']);

$validated = $request->safe()->all();
```

另外，`Illuminate\Support\ValidatedInput`实例可以像数组一样被迭代和访问：

```php
// Validated data may be iterated...
foreach ($request->safe() as $key => $value) {
    // ...
}

// Validated data may be accessed as an array...
$validated = $request->safe();

$email = $validated['email'];
```

如果你想在验证数据中添加额外的字段，可以调用`merge`方法：

```php
$validated = $request->safe()->merge(['name' => 'Taylor Otwell']);
```

如果您想将验证后的数据作为[收藏](/docs/{{version}}/collections)实例检索，可以调用`collect`方法：

```php
$collection = $request->safe()->collect();
```

<a name="working-with-error-messages"></a>
## 处理错误消息

在`Validator`实例上调用`errors`方法后，您将收到一个`Illuminate\Support\MessageBag`实例，该实例具有多种处理错误消息的便捷方法。自动提供给所有视图的`$errors`变量也是`MessageBag`类的一个实例。

<a name="retrieving-the-first-error-message-for-a-field"></a>
#### 检索字段的第一条错误消息

要检索给定字段的第一条错误消息，请使用`first`方法：

```php
$errors = $validator->errors();

echo $errors->first('email');
```

<a name="retrieving-all-error-messages-for-a-field"></a>
#### 检索字段的所有错误消息

如果需要检索给定字段的所有消息的数组，请使用`get`方法：

```php
foreach ($errors->get('email') as $message) {
    // ...
}
```

如果您正在验证数组表单字段，您可以使用`*`字符检索每个数组元素的所有消息：

```php
foreach ($errors->get('attachments.*') as $message) {
    // ...
}
```

<a name="retrieving-all-error-messages-for-all-fields"></a>
#### 检索所有字段的所有错误消息

要检索所有字段的所有消息的数组，请使用`all`方法：

```php
foreach ($errors->all() as $message) {
    // ...
}
```

<a name="determining-if-messages-exist-for-a-field"></a>
#### 确定字段是否存在消息

`has`方法可用于确定给定字段是否存在错误消息：

```php
if ($errors->has('email')) {
    // ...
}
```

<a name="specifying-custom-messages-in-language-files"></a>
### 在语言文件中指定自定义消息

Laravel的内置验证规则每个都有一条错误消息，该消息位于应用程序的`lang/en/validation.php`文件中。如果您的应用程序没有`lang`目录，您可以使用`lang:publish` Artisan命令指示Laravel创建它。

在`lang/en/validation.php`文件中，您将找到每个验证规则的翻译条目。您可以根据应用程序的需要自由更改或修改这些消息。

此外，您可以将此文件复制到其他语言目录，以将消息翻译为您的应用程序语言。要了解有关Laravel本地化的更多信息，请查看完整的[本地化文档](/docs/{{version}}/localization)。

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

<a name="custom-messages-for-specific-attributes"></a>
#### 特定属性的自定义消息

您可以在应用程序的验证语言文件中自定义用于指定属性和规则组合的错误消息。为此，请将消息自定义添加到应用程序的`lang/xx/validation.php`语言文件的`custom`数组中：

```php
'custom' => [
    'email' => [
        'required' => 'We need to know your email address!',
        'max' => 'Your email address is too long!'
    ],
],
```

<a name="specifying-attribute-in-language-files"></a>
### 指定语言文件中的属性

许多Laravel的内置错误消息都包含一个`:attribute`占位符，该占位符被替换为正在验证的字段或属性的名称。如果您希望将验证消息的`:attribute`部分替换为自定义值，您可以在`lang/xx/validation.php`语言文件的`attributes`数组中指定自定义属性名称：

```php
'attributes' => [
    'email' => 'email address',
],
```

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

<a name="specifying-values-in-language-files"></a>
### 指定语言文件中的值

一些Laravel的内置验证规则错误消息包含`:value`占位符，该占位符将替换为请求属性的当前值。但是，您有时可能需要将验证消息的`:value`部分替换为值的自定义表示形式。例如，考虑以下规则，指定如果`payment_type`的值为`cc`，则需要信用卡号：

```php
Validator::make($request->all(), [
    'credit_card_number' => ['required_if:payment_type,cc']
]);
```

如果此验证规则失败，则会产生以下错误消息：

```text
The credit card number field is required when payment type is cc.
```

您可以通过定义`values`数组在`lang/xx/validation.php`语言文件中指定更用户友好的值表示，而不是将`cc`显示为支付类型值：

```php
'values' => [
    'payment_type' => [
        'cc' => 'credit card'
    ],
],
```

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

定义该值后，验证规则将产生以下错误消息：

```text
The credit card number field is required when payment type is credit card.
```

<a name="available-validation-rules"></a>
## 可用的验证规则

以下是所有可用验证规则及其功能的列表：

<style>
    .collection-method-list > p {
        columns: 10.8em 3; -moz-columns: 10.8em 3; -webkit-columns: 10.8em 3;
    }

    .collection-method-list a {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
</style>

#### 布尔值

<div class="collection-method-list" markdown="1">

[已接受](#rule-accepted)
[接受如果](#rule-accepted-if)
[布尔值](#rule-boolean)
[拒绝](#rule-declined)
[拒绝如果](#rule-declined-if)

</div>

#### 字符串

<div class="collection-method-list" markdown="1">

[活动网址](#rule-active-url)
[阿尔法](#rule-alpha)
[阿尔法冲刺](#rule-alpha-dash)
[字母数字](#rule-alpha-num)
[ASCII](#rule-ascii)
[已确认](#rule-confirmed)
[当前密码](#rule-current-password)
[不同](#rule-different)
[不开始于](#rule-doesnt-start-with)
[不结束于](#rule-doesnt-end-with)
[电子邮件](#rule-email)
[结束于](#rule-ends-with)
[枚举](#rule-enum)
[十六进制颜色](#rule-hex-color)
[在](#rule-in)
[IP地址](#rule-ip)
[JSON](#rule-json)
[小写](#rule-lowercase)
[MAC地址](#rule-mac)
[最大](#rule-max)
[最小](#rule-min)
[不在](#rule-not-in)
[正则表达式](#rule-regex)
[不是正则表达式](#rule-not-regex)
[一样](#rule-same)
[尺寸](#rule-size)
[开始于](#rule-starts-with)
[字符串](#rule-string)
[大写](#rule-uppercase)
[URL](#rule-url)
[ULID](#rule-ulid)
[UUID](#rule-uuid)

</div>

#### 数字

<div class="collection-method-list" markdown="1">

[之间](#rule-between)
[十进制](#rule-decimal)
[不同](#rule-different)
[数字](#rule-digits)
[数字之间](#rule-digits-between)
[大于](#rule-gt)
[大于或等于](#rule-gte)
[整数](#rule-integer)
[小于](#rule-lt)
[小于或等于](#rule-lte)
[最大](#rule-max)
[最大位数](#rule-max-digits)
[最小](#rule-min)
[最小位数](#rule-min-digits)
[倍数](#rule-multiple-of)
[数字](#rule-numeric)
[一样](#rule-same)
[尺寸](#rule-size)

</div>

#### 数组

<div class="collection-method-list" markdown="1">

[数组](#rule-array)
[数组键](#rule-array-keys)
[之间](#rule-between)
[包含](#rule-contains)
[不包含](#rule-doesnt-contain)
[独特的](#rule-distinct)
[阵列中](#rule-in-array)
[数组中的键](#rule-in-array-keys)
[列表](#rule-list)
[最大](#rule-max)
[最小](#rule-min)
[尺寸](#rule-size)

</div>

#### 日期

<div class="collection-method-list" markdown="1">

[之后](#rule-after)
[之后或等于](#rule-after-or-equal)
[之前](#rule-before)
[之前或等于](#rule-before-or-equal)
[日期](#rule-date)
[日期等于](#rule-date-equals)
[日期格式](#rule-date-format)
[不同](#rule-different)
[时区](#rule-timezone)

</div>

#### 文件

<div class="collection-method-list" markdown="1">

[之间](#rule-between)
[尺寸](#rule-dimensions)
[编码](#rule-encoding)
[扩展](#rule-extensions)
[文件](#rule-file)
[图片](#rule-image)
[最大](#rule-max)
[最小](#rule-min)
[MIME 类型](#rule-mimetypes)
[MIME 类型（按文件扩展名）](#rule-mimes)
[尺寸](#rule-size)

</div>

#### 数据库

<div class="collection-method-list" markdown="1">

[存在](#rule-exists)
[独特](#rule-unique)

</div>

#### 实用工具

<div class="collection-method-list" markdown="1">

[任何一个](#rule-anyof)
[保释](#rule-bail)
[排除](#rule-exclude)
[排除如果](#rule-exclude-if)
[排除除非](#rule-exclude-unless)
[排除为](#rule-exclude-with)
[排除无](#rule-exclude-without)
[充满](#rule-filled)
[失踪](#rule-missing)
[缺少如果](#rule-missing-if)
[失踪除非](#rule-missing-unless)
[失踪了](#rule-missing-with)
[与所有人一起失踪](#rule-missing-with-all)
[可空](#rule-nullable)
[现在](#rule-present)
[现在如果](#rule-present-if)
[目前除非](#rule-present-unless)
[出席](#rule-present-with)
[与大家一起出席](#rule-present-with-all)
[禁止](#rule-prohibited)
[禁止如果](#rule-prohibited-if)
[如果接受则禁止](#rule-prohibited-if-accepted)
[如果拒绝则禁止](#rule-prohibited-if-declined)
[禁止除非](#rule-prohibited-unless)
[禁止](#rule-prohibits)
[必填](#rule-required)
[必需如果](#rule-required-if)
[如果接受则需要](#rule-required-if-accepted)
[如果被拒绝则需要](#rule-required-if-declined)
[必填，除非](#rule-required-unless)
[需要有](#rule-required-with)
[全部都需要](#rule-required-with-all)
[需要 无](#rule-required-without)
[需要没有全部](#rule-required-without-all)
[所需的数组键](#rule-required-array-keys)
[有时](#validating-when-present)

</div>

<a name="rule-builders"></a>
### 规则制定者

除了字符串之外，还可以使用`Illuminate\Validation\Rule`类上的方法来定义许多验证规则。这些方法提供 IDE 自动完成功能，并且可以与字符串规则结合使用：

```php
use Illuminate\Validation\Rule;

'name' => [Rule::required(), Rule::string()->max(255)],
'terms' => [Rule::accepted()],
'enabled' => [Rule::boolean()],
'website' => [Rule::nullable(), Rule::activeUrl()],
```

方法名称使用驼峰式大小写，例如`Rule::hexColor()`、`Rule::macAddress()`、`Rule::requiredArrayKeys(['name', 'email'])`。依赖于其他字段的规则接受字段名称或比较值作为参数：

```php
'terms' => [Rule::acceptedIf('account_type', ['personal', 'business'])],
'nickname' => [Rule::excludeWith('name')],
'email' => [Rule::requiredWithout(['phone', 'mobile'])],
'settings' => [Rule::presentIf('account_type', 'business')],
```

`acceptedIf`、`declinedIf`、`missingIf`、`missingUnless`、`presentIf`和`presentUnless`方法接受比较值或比较值数组。 `requiredWith`、`requiredWithAll`、`requiredWithout`、`requiredWithoutAll`、`missingWith`、`missingWithAll`、`presentWith`、`presentWithAll`和`prohibits`等方法接受字段名称数组或多个字段名称参数。

正则表达式也可以使用`regex`和`notRegex`方法定义：

```php
'username' => [Rule::required(), Rule::regex('/^[a-z]+$/i')],
'code' => [Rule::notRegex('/^test-/i')],
```

<a name="rule-accepted"></a>
#### 已接受

验证字段必须为`"yes"`、`"on"`、`1`、`"1"`、`true`或`"true"`。这对于验证“服务条款”接受或类似字段非常有用。

<a name="rule-accepted-if"></a>
#### Accepted_if：另一个字段，值，...

如果另一个验证字段等于指定值，则验证字段必须为`"yes"`、`"on"`、`1`、`"1"`、`true`或`"true"`。这对于验证“服务条款”接受或类似字段非常有用。

<a name="rule-active-url"></a>
#### 活动网址

根据`dns_get_record` PHP功能，验证字段必须具有有效的A或AAAA记录。所提供的 URL 的主机名在传递给`dns_get_record`之前使用`parse_url` PHP函数提取。

当测试执行DNS查找的验证规则时，例如`active_url`和`email:dns`，可以使用`Validator::fakeDnsLookups`方法。这会模拟 DNS 查找，同时保留规则的其他验证行为：

```php
use Illuminate\Support\Facades\Validator;

Validator::fakeDnsLookups();
```

<a name="rule-after"></a>
#### 之后：_日期_

验证字段必须是给定日期之后的值。日期将被传递到`strtotime` PHP函数中，以便转换为有效的`DateTime`实例：

```php
'start_date' => ['required', 'date', 'after:tomorrow']
```

您可以指定另一个字段来与日期进行比较，而不是传递要由`strtotime`评估的日期字符串：

```php
'finish_date' => ['required', 'date', 'after:start_date']
```

为了方便起见，可以使用链式`date`规则构建器来构建基于日期的规则：

```php
use Illuminate\Validation\Rule;

'start_date' => [
    'required',
    Rule::date()->after(today()->addDays(7)),
],
```

`afterToday`和`todayOrAfter`方法可以用来流畅地表达日期，并且必须分别在今天之后，或者今天或之后：

```php
'start_date' => [
    'required',
    Rule::date()->afterToday(),
],
```

<a name="rule-after-or-equal"></a>
#### 在\_或\_等于：_日期_之后

验证的字段必须是给定日期之后或等于给定日期的值。欲了解更多信息，请参阅[之后](#rule-after)规则。

为了方便起见，可以使用链式`date`规则构建器来构建基于日期的规则：

```php
use Illuminate\Validation\Rule;

'start_date' => [
    'required',
    Rule::date()->afterOrEqual(today()->addDays(7)),
],
```

<a name="rule-anyof"></a>
#### 任何一个

`Rule::anyOf`验证规则允许您指定验证下的字段必须满足任何给定的验证规则集。例如，以下规则将验证`username`字段是电子邮件地址还是长度至少为 6 个字符的字母数字字符串（包括破折号）：

```php
use Illuminate\Validation\Rule;

'username' => [
    'required',
    Rule::anyOf([
        ['string', 'email'],
        ['string', 'alpha_dash', 'min:6'],
    ]),
],
```

<a name="rule-alpha"></a>
#### 阿尔法

验证的字段必须完全是[\p{L}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AL%3A%5D&g=&i=)和[\p{M}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AM%3A%5D&g=&i=)中包含的Unicode字母字符。

要将此验证规则限制为 ASCII 范围（`a-z`和`A-Z`）内的字符，您可以为验证规则提供`ascii`选项：

```php
'username' => ['alpha:ascii'],
```

<a name="rule-alpha-dash"></a>
#### 阿尔法_破折号

验证的字段必须完全是[\p{L}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AL%3A%5D&g=&i=)、[\p{M}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AM%3A%5D&g=&i=)、[\p{N}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AN%3A%5D&g=&i=)中包含的 Unicode 字母数字字符以及 ASCII 破折号（`-`）和 ASCII 下划线（`_`）。

要将此验证规则限制为 ASCII 范围内的字符（`a-z`、`A-Z`和`0-9`），您可以为验证规则提供`ascii`选项：

```php
'username' => ['alpha_dash:ascii'],
```

<a name="rule-alpha-num"></a>
#### 字母编号

验证的字段必须完全是[\p{L}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AL%3A%5D&g=&i=)、[\p{M}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AM%3A%5D&g=&i=)和[\p{N}](https://util.unicode.org/UnicodeJsps/list-unicodeset.jsp?a=%5B%3AN%3A%5D&g=&i=)中包含的 Unicode 字母数字字符。

要将此验证规则限制为 ASCII 范围内的字符（`a-z`、`A-Z`和`0-9`），您可以为验证规则提供`ascii`选项：

```php
'username' => ['alpha_num:ascii'],
```

<a name="rule-array"></a>
#### 数组

验证字段必须为PHP `array`。

当向`array`规则提供附加值时，输入数组中的每个键必须出现在提供给规则的值列表中。在以下示例中，输入数组中的`admin`键无效，因为它不包含在为`array`规则提供的值列表中：

```php
use Illuminate\Support\Facades\Validator;

$input = [
    'user' => [
        'name' => 'Taylor Otwell',
        'username' => 'taylorotwell',
        'admin' => true,
    ],
];

Validator::make($input, [
    'user' => ['array:name,username'],
]);
```

一般来说，您应该始终指定数组中允许出现的数组键。

<a name="rule-array-keys"></a>
#### array_keys:_foo_,_bar_,...

验证的字段必须是PHP `array`，其键全部包含在给定列表中。必须至少提供一把钥匙：

```php
'user' => ['array_keys:name,username'],
```

为了方便，您可以使用`Rule::arrayKeys`方法：

```php
'user' => [Rule::arrayKeys('name', 'username')],
```

<a name="rule-ascii"></a>
#### ASCII码

验证的字段必须完全是 7 位 ASCII 字符。

<a name="rule-bail"></a>
#### 保释

第一次验证失败后，停止运行该字段的验证规则。

`bail`规则只会在遇到验证失败时停止验证特定字段，而`stopOnFirstFailure`方法会通知验证器一旦发生单个验证失败就应该停止验证所有属性：

```php
if ($validator->stopOnFirstFailure()->fails()) {
    // ...
}
```

<a name="rule-before"></a>
#### 之前：_日期_

验证字段必须是给定日期之前的值。日期将被传递到PHP `strtotime`函数中，以便转换为有效的`DateTime`实例。另外，与[之后](#rule-after)规则一样，可以提供正在验证的另一个字段的名称作为`date`的值。

为了方便起见，基于日期的规则也可以使用链式`date`规则构建器来构建：

```php
use Illuminate\Validation\Rule;

'start_date' => [
    'required',
    Rule::date()->before(today()->subDays(7)),
],
```

`beforeToday`和`todayOrBefore`方法可以用来流畅地表达日期，并且必须分别在今天之前，或者今天或之前：

```php
'start_date' => [
    'required',
    Rule::date()->beforeToday(),
],
```

<a name="rule-before-or-equal"></a>
#### 早于\_或\_等于：_日期_

验证的字段必须是给定日期之前或等于给定日期的值。日期将被传递到PHP `strtotime`函数中，以便转换为有效的`DateTime`实例。另外，与[之后](#rule-after)规则一样，可以提供正在验证的另一个字段的名称作为`date`的值。

为了方便起见，基于日期的规则也可以使用链式`date`规则构建器来构建：

```php
use Illuminate\Validation\Rule;

'start_date' => [
    'required',
    Rule::date()->beforeOrEqual(today()->subDays(7)),
],
```

<a name="rule-between"></a>
#### 之间：_min_,_max_

验证字段的大小必须介于给定的 _min_ 和 _max_ （含）之间。字符串、数字、数组和文件的计算方式与[尺寸](#rule-size)规则相同。

<a name="rule-boolean"></a>
#### 布尔值

验证中的字段必须能够转换为布尔值。可接受的输入为`true`、`false`、`1`、`0`、`"1"`和`"0"`。

您可以使用`strict`参数仅当其值为`true`或`false`时才认为该字段有效：

```php
'foo' => ['boolean:strict']
```

或者，您可以使用`Rule::boolean`方法，传递`true`来启用严格验证：

```php
'foo' => [Rule::boolean(true)],
```

<a name="rule-confirmed"></a>
#### 已确认

正在验证的字段必须有一个匹配字段`{field}_confirmation`。例如，如果验证字段为`password`，则输入中必须存在匹配的`password_confirmation`字段。

您还可以传递自定义确认字段名称。例如，`confirmed:repeat_username`将期望字段`repeat_username`与正在验证的字段匹配。

您也可以使用`Rule::confirmed`方法，通过`customField`方法指定自定义确认字段：

```php
'username' => [Rule::confirmed()->customField('repeat_username')],
```

<a name="rule-contains"></a>
#### 包含：_foo_,_bar_,...

验证的字段必须是包含所有给定参数值的数组。由于该规则经常需要对数组进行`implode`，因此可以使用`Rule::contains`方法来流畅地构造该规则：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'roles' => [
        'required',
        'array',
        Rule::contains(['admin', 'editor']),
    ],
]);
```

<a name="rule-doesnt-contain"></a>
#### 不包含：_foo_，_bar_，...

验证的字段必须是不包含任何给定参数值的数组。由于该规则经常需要对数组进行`implode`，因此可以使用`Rule::doesntContain`方法来流畅地构造该规则：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'roles' => [
        'required',
        'array',
        Rule::doesntContain(['admin', 'editor']),
    ],
]);
```

<a name="rule-current-password"></a>
#### 当前密码

验证的字段必须与经过身份验证的用户的密码匹配。您可以使用规则的第一个参数指定[认证守卫](/docs/{{version}}/authentication)：

```php
'password' => ['current_password:api']
```

或者，您可以使用`Rule::currentPassword`方法并通过`guard`方法指定认证守卫：

```php
'password' => [Rule::currentPassword()->guard('api')],
```

<a name="rule-date"></a>
#### 日期

根据`strtotime` PHP功能，验证的字段必须是有效的非相对日期。

<a name="rule-date-equals"></a>
#### 日期等于：_日期_

验证字段必须等于给定日期。日期将被传递到PHP `strtotime`函数中，以便转换为有效的`DateTime`实例。

为了方便起见，可以使用链式`date`规则构建器来构建基于日期的规则：

```php
use Illuminate\Validation\Rule;

'start_date' => [Rule::date()->equals('2026-01-01')],
```

`equals`方法接受日期字符串、`DateTimeInterface`实例或要比较的另一个字段的名称。

<a name="rule-date-format"></a>
#### 日期格式：_格式_，...

验证中的字段必须与给定_格式_之一匹配。验证字段时，您应该使用**`date`或`date_format`之一，而不是同时使用两者。该验证规则支持PHP的[日期时间](https://www.php.net/manual/en/class.datetime.php)类支持的所有格式。

为了方便起见，可以使用链式`date`规则构建器来构建基于日期的规则：

```php
use Illuminate\Validation\Rule;

'start_date' => [
    'required',
    Rule::date()->format('Y-m-d'),
],
```

<a name="rule-decimal"></a>
#### 小数：_min_,_max_

验证的字段必须是数字，并且必须包含指定的小数位数：

```php
// Must have exactly two decimal places (9.99)...
'price' => ['decimal:2']

// Must have between 2 and 4 decimal places...
'price' => ['decimal:2,4']
```

<a name="rule-declined"></a>
#### 拒绝

验证字段必须为`"no"`、`"off"`、`0`、`"0"`、`false`或`"false"`。

<a name="rule-declined-if"></a>
#### returned_if:另一个字段，值，...

如果另一个验证字段等于指定值，则验证字段必须为`"no"`、`"off"`、`0`、`"0"`、`false`或`"false"`。

<a name="rule-different"></a>
#### 不同：_领域_

正在验证的字段必须具有与 _field_ 不同的值。

<a name="rule-digits"></a>
#### 数字：_值_

验证中的整数必须具有精确的_value_长度。

<a name="rule-digits-between"></a>
#### 数字之间：_min_,_max_

验证下的整数的长度必须介于给定的 _min_ 和 _max_ 之间。

<a name="rule-dimensions"></a>
#### 尺寸

正在验证的文件必须是满足规则参数指定的尺寸约束的图像：

```php
'avatar' => ['dimensions:min_width=100,min_height=200']
```

可用约束有：_min\_width_、_max\_width_、_min\_height_、_max\_height_、_width_、_height_、_ratio_、_min\_ratio_、_max\_ratio_。

比率约束应表示为宽度除以高度。这可以通过像`3/2`这样的分数或像`1.5`这样的浮点数来指定：

```php
'avatar' => ['dimensions:ratio=3/2']
```

_min\_ratio_ 和 _max\_ratio_ 约束可用于定义可接受的纵横比范围：

```php
'avatar' => ['dimensions:min_ratio=1/2,max_ratio=3/2']
```

由于该规则需要多个参数，因此使用`Rule::dimensions`方法来流畅地构建规则通常会更方便：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'avatar' => [
        'required',
        Rule::dimensions()
            ->maxWidth(1000)
            ->maxHeight(500)
            ->ratio(3 / 2),
    ],
]);
```

您还可以使用`minRatio`、`maxRatio`和`ratioBetween`方法来流畅地定义比率约束：

```php
Rule::dimensions()->ratioBetween(min: 1 / 2, max: 3 / 2);
```

<a name="rule-distinct"></a>
#### 独特的

验证数组时，验证的字段不得有任何重复值：

```php
'foo.*.id' => ['distinct']
```

默认情况下，Distinct 使用松散变量比较。要使用严格比较，您可以在验证规则定义中添加`strict`参数：

```php
'foo.*.id' => ['distinct:strict']
```

您可以在验证规则的参数中添加`ignore_case`，使规则忽略大小写差异：

```php
'foo.*.id' => ['distinct:ignore_case']
```

或者，您可以使用`Rule::distinct`方法，根据需要链接`strict`和`ignoreCase`方法：

```php
'foo.*.id' => [Rule::distinct()->strict()->ignoreCase()],
```

<a name="rule-doesnt-start-with"></a>
#### 不开始于：_foo_，_bar_，...

正在验证的字段不得以给定值之一开头。

<a name="rule-doesnt-end-with"></a>
#### 不结束：_foo_，_bar_，...

正在验证的字段不得以给定值之一结尾。

<a name="rule-email"></a>
#### 电子邮件

验证字段的格式必须为电子邮件地址。该验证规则使用[egulias/电子邮件验证器](https://github.com/egulias/EmailValidator)包来验证电子邮件地址。默认情况下，应用`RFCValidation`验证器，但您也可以应用其他验证样式：

```php
'email' => ['email:rfc,dns']
```

上面的例子将应用`RFCValidation`和`DNSCheckValidation`验证。以下是您可以应用的验证样式的完整列表：

<div class="content-list" markdown="1">

- `rfc`: `RFCValidation` - 根据[支持的 RFC](https://github.com/egulias/EmailValidator?tab=readme-ov-file#supported-rfcs)验证电子邮件地址。
- `strict`：`NoRFCWarningsValidation` - 根据[支持的 RFC](https://github.com/egulias/EmailValidator?tab=readme-ov-file#supported-rfcs)验证电子邮件，如果发现警告（例如尾随句点和多个连续句点），则失败。
- `dns`: `DNSCheckValidation` - 确保电子邮件地址的域名具有有效的 MX 记录。
- `spoof`: `SpoofCheckValidation` - 确保电子邮件地址不包含同形异义词或欺骗性 Unicode 字符。
- `filter`: `FilterEmailValidation` - 根据PHP的`filter_var`功能确保邮箱地址有效。
- `filter_unicode`: `FilterEmailValidation::unicode()` - 根据PHP的`filter_var`功能确保电子邮件地址有效，允许一些Unicode字符。

</div>

为了方便起见，可以使用链式规则生成器来构建电子邮件验证规则：

```php
use Illuminate\Validation\Rule;

$request->validate([
    'email' => [
        'required',
        Rule::email()
            ->rfcCompliant(strict: false)
            ->validateMxRecord()
            ->preventSpoofing()
    ],
]);
```

`dns`验证器执行真实的 DNS 查找以确认该地址的域具有有效的 MX 记录。它无法确定单个邮箱是否存在。

由于您的测试不应依赖于实时 DNS 查找，因此您可以使用`Validator::fakeDnsLookups`方法来[虚假 DNS 查找](#rule-active-url)，而任何其他请求的验证（例如`rfc`）继续运行：

```php
use Illuminate\Support\Facades\Validator;

Validator::fakeDnsLookups();
```

这允许您的应用程序在测试时继续使用其现有的验证规则：

```php
'email' => ['required', 'email:rfc,dns'],
```

> [!WARNING]
> `dns`和`spoof`验证器需要PHP `intl`扩展。

<a name="rule-encoding"></a>
#### 编码：*编码类型*

验证的字段必须与指定的字符编码匹配。该规则使用PHP的`mb_check_encoding`函数来验证给定文件或字符串值的编码。为了方便起见，可以使用Laravel的流畅文件规则构建器来构建`encoding`规则：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rules\File;

Validator::validate($input, [
    'attachment' => [
        'required',
        File::types(['csv'])
            ->encoding('utf-8'),
    ],
]);
```

<a name="rule-ends-with"></a>
#### 结尾为：_foo_,_bar_,...

验证中的字段必须以给定值之一结尾。

<a name="rule-enum"></a>
#### 枚举

`Enum`规则是基于类的规则，用于验证正在验证的字段是否包含有效的枚举值。 `Enum`规则接受枚举的名称作为其唯一的构造函数参数。当验证原始值时，应该为`Enum`规则提供一个支持的枚举：

```php
use App\Enums\ServerStatus;
use Illuminate\Validation\Rule;

$request->validate([
    'status' => [Rule::enum(ServerStatus::class)],
]);
```

`Enum`规则的`only`和`except`方法可用于限制哪些枚举情况应被视为有效：

```php
Rule::enum(ServerStatus::class)
    ->only([ServerStatus::Pending, ServerStatus::Active]);

Rule::enum(ServerStatus::class)
    ->except([ServerStatus::Pending, ServerStatus::Active]);
```

`when`方法可以用来有条件地修改`Enum`规则：

```php
use Illuminate\Support\Facades\Auth;
use Illuminate\Validation\Rule;

Rule::enum(ServerStatus::class)
    ->when(
        Auth::user()->isAdmin(),
        fn ($rule) => $rule->only(...),
        fn ($rule) => $rule->only(...),
    );
```

<a name="rule-exclude"></a>
#### 排除

`validate`和`validated`方法返回的请求数据中将排除正在验证的字段。

<a name="rule-exclude-if"></a>
#### 排除_如果：_另一个字段_，_值_

如果_anotherfield_字段等于_value_，则`validate`和`validated`方法返回的请求数据中将排除正在验证的字段。

如果需要复杂的条件排除逻辑，可以使用`Rule::excludeIf`方法。此方法接受布尔值或闭包。当给定一个闭包时，闭包应返回`true`或`false`以指示是否应排除正在验证的字段：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::excludeIf($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::excludeIf(fn () => $request->user()->is_admin)],
]);
```

<a name="rule-exclude-unless"></a>
#### 排除_除非：_另一个字段_，_值_

除非_anotherfield_的字段等于_value_，否则`validate`和`validated`方法返回的请求数据中将排除正在验证的字段。如果_value_为`null`（`exclude_unless:name,null`），则验证中的字段将被排除，除非比较字段为`null`或请求数据中缺少比较字段。

如果需要复杂的条件排除逻辑，可以使用`Rule::excludeUnless`方法。此方法接受布尔值或闭包。当给定一个闭包时，闭包应返回`true`或`false`以指示是否不应排除正在验证的字段：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::excludeUnless($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::excludeUnless(fn () => $request->user()->is_admin)],
]);
```

<a name="rule-exclude-with"></a>
#### 排除_与：_另一个字段_

如果_anotherfield_字段存在，则`validate`和`validated`方法返回的请求数据中将排除正在验证的字段。

<a name="rule-exclude-without"></a>
#### 排除_没有：_另一个字段_

如果_anotherfield_字段不存在，则`validate`和`validated`方法返回的请求数据中将排除正在验证的字段。

<a name="rule-exists"></a>
#### 存在：_表_，_列_

验证的字段必须存在于给定的数据库表中。

<a name="basic-usage-of-exists-rule"></a>
#### 存在规则的基本用法

```php
'state' => ['exists:states']
```

如果不指定`column`选项，则使用字段名称。因此，在这种情况下，规则将验证`states`数据库表包含的记录的`state`列值与请求的`state`属性值匹配。

<a name="specifying-a-custom-column-name"></a>
#### 指定自定义列名称

您可以通过将其放在数据库表名称后面来显式指定验证规则应使用的数据库列名称：

```php
'state' => ['exists:states,abbreviation']
```

有时，您可能需要指定用于`exists`查询的特定数据库连接。您可以通过将连接名称添加到表名称前面来完成此操作：

```php
'email' => ['exists:connection.staff,email']
```

您可以指定Eloquent模型来确定表名，而不是直接指定表名：

```php
'user_id' => ['exists:App\Models\User,id']
```

如果您想自定义验证规则执行的查询，您可以使用`Rule`类来流畅地定义规则。

```php
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'email' => [
        'required',
        Rule::exists('staff')->where(function (Builder $query) {
            $query->where('account_id', 1);
        }),
    ],
]);
```

您可以通过将列名作为第二个参数提供给`exists`方法来显式指定由`Rule::exists`方法生成的`exists`规则应使用的数据库列名称：

```php
'state' => [Rule::exists('states', 'abbreviation')],
```

有时，您可能希望验证数据库中是否存在值数组。您可以通过将`exists`和[数组](#rule-array)规则添加到正在验证的字段中来实现：

```php
'states' => ['array', Rule::exists('states', 'abbreviation')],
```

当这两个规则都分配给某个字段时，Laravel将自动构建单个查询来确定指定表中是否存在所有给定值。

<a name="rule-extensions"></a>
#### 扩展名：_foo_,_bar_,...

正在验证的文件必须具有与列出的扩展名之一相对应的用户分配的扩展名：

```php
'photo' => ['required', 'extensions:jpg,png'],
```

> [!WARNING]
> 您永远不应该依赖于仅通过用户分配的扩展名来验证文件。该规则通常应始终与[哑剧](#rule-mimes)或[模仿类型](#rule-mimetypes)规则结合使用。

<a name="rule-file"></a>
#### 文件

验证的字段必须是已成功上传的文件。

<a name="rule-filled"></a>
#### 充满

验证字段存在时不得为空。

<a name="rule-gt"></a>
#### gt:_字段_

正在验证的字段必须大于给定的_field_ 或_value_。这两个字段必须属于同一类型。使用与[尺寸](#rule-size)规则相同的约定来评估字符串、数字、数组和文件。

<a name="rule-gte"></a>
#### gte:_场_

正在验证的字段必须大于或等于给定的_field_ 或_value_。这两个字段必须属于同一类型。使用与[尺寸](#rule-size)规则相同的约定来评估字符串、数字、数组和文件。

<a name="rule-hex-color"></a>
#### 十六进制颜色

验证字段必须包含[十六进制](https://developer.mozilla.org/en-US/docs/Web/CSS/hex-color)格式的有效颜色值。

<a name="rule-image"></a>
#### 图像

验证的文件必须是图像（jpg、jpeg、png、bmp、gif、webp、avif、heic 或 heif）。

> [!WARNING]
> 默认情况下，由于可能存在 XSS 漏洞，图像规则不允许 SVG 文件。如果您需要允许 SVG 文件，您可以为`image`规则（`image:allow_svg`）提供`allow_svg`指令。

<a name="rule-in"></a>
#### 在：_foo_，_bar_，...

正在验证的字段必须包含在给定的值列表中。由于该规则经常需要对数组进行`implode`，因此可以使用`Rule::in`方法来流畅地构造该规则：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'zones' => [
        'required',
        Rule::in(['first-zone', 'second-zone']),
    ],
]);
```

当`in`规则与`array`规则组合时，输入数组中的每个值都必须出现在提供给`in`规则的值列表中。在以下示例中，输入数组中的`LAS`机场代码无效，因为它不包含在为`in`规则提供的机场列表中：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

$input = [
    'airports' => ['NYC', 'LAS'],
];

Validator::make($input, [
    'airports' => [
        'required',
        'array',
    ],
    'airports.*' => Rule::in(['NYC', 'LIT']),
]);
```

<a name="rule-in-array"></a>
#### in_array:_另一个字段_.*

正在验证的字段必须存在于 _anotherfield_ 的值中。

<a name="rule-in-array-keys"></a>
#### in_array_keys:_value_.*

验证的字段必须是一个数组，其中至少有一个给定的_值_作为数组中的键：

```php
'config' => ['array', 'in_array_keys:timezone']
```

<a name="rule-integer"></a>
#### 整数

验证的字段必须是整数。

您可以使用`strict`参数，仅当字段类型为`integer`时才认为该字段有效。具有整数值的字符串将被视为无效：

```php
'age' => ['integer:strict']
```

> [!WARNING]
> 该验证规则不验证输入是否为“整数”变量类型，仅验证输入是否为PHP的`FILTER_VALIDATE_INT`规则接受的类型。如果您需要验证输入是否为数字，请将此规则与[`numeric`验证规则](#rule-numeric)结合使用。

<a name="rule-ip"></a>
#### ip

验证字段必须是 IP 地址。

您也可以使用`Rule::ip`方法，可选择将IP版本限制为`4`或`6`：

```php
'ip_address' => [Rule::ip()],
'ipv4_address' => [Rule::ip()->version(4)],
'ipv6_address' => [Rule::ip()->version(6)],
```

<a name="ipv4"></a>
#### ipv4

验证字段必须是 IPv4 地址。

<a name="ipv6"></a>
#### ipv6

验证字段必须是 IPv6 地址。

<a name="rule-json"></a>
#### json

验证的字段必须是有效的 JSON 字符串。

<a name="rule-lt"></a>
#### lt:_字段_

验证中的字段必须小于给定的_field_。这两个字段必须属于同一类型。使用与[尺寸](#rule-size)规则相同的约定来评估字符串、数字、数组和文件。

<a name="rule-lte"></a>
#### LTE：_字段_

验证中的字段必须小于或等于给定的_field_。这两个字段必须属于同一类型。使用与[尺寸](#rule-size)规则相同的约定来评估字符串、数字、数组和文件。

<a name="rule-lowercase"></a>
#### 小写

验证字段必须为小写。

<a name="rule-list"></a>
#### 列表

验证的字段必须是一个列表数组。如果数组的键由 0 到`count($array) - 1`之间的连续数字组成，则该数组被视为列表。

<a name="rule-mac"></a>
#### mac地址

验证字段必须是 MAC 地址。

<a name="rule-max"></a>
#### 最大值：_值_

正在验证的字段必须小于或等于最大值_值_。字符串、数字、数组和文件的计算方式与[尺寸](#rule-size)规则相同。

<a name="rule-max-digits"></a>
#### 最大位数：_值_

验证中的整数的最大长度必须为_value_。

<a name="rule-mimetypes"></a>
#### mimetypes:_text/plain_,...

正在验证的文件必须与给定的 MIME 类型之一匹配：

```php
'video' => ['mimetypes:video/avi,video/mpeg,video/quicktime'],

'media' => ['mimetypes:image/*,video/*'],
```

为了确定上传文件的 MIME 类型，将读取文件的内容，框架将尝试猜测 MIME 类型，该类型可能与客户端提供的 MIME 类型不同。

<a name="rule-mimes"></a>
#### 哑剧：_foo_，_bar_，...

正在验证的文件必须具有与列出的扩展名之一相对应的 MIME 类型：

```php
'photo' => ['mimes:jpg,bmp,png']
```

尽管您只需要指定扩展名，但此规则实际上通过读取文件内容并猜测其 MIME 类型来验证文件的 MIME 类型。 MIME 类型及其相应扩展名的完整列表可以在以下位置找到：

[https://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types](https://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types)

<a name="mime-types-and-extensions"></a>
#### MIME 类型和扩展

此验证规则不会验证 MIME 类型与用户分配给文件的扩展名之间的一致性。例如，`mimes:png`验证规则会将包含有效 PNG 内容的文件视为有效的 PNG 图像，即使该文件名为`photo.txt`。如果您想验证用户指定的文件扩展名，您可以使用[扩展](#rule-extensions)规则。

> [!WARNING]
> 如果文件以`.php`扩展名存储，则通过图像验证不会阻止文件以PHP执行。以 GIF 或 JPEG 魔术字节开头的文件可以通过`mimes:gif`或`mimes:jpg`验证，同时还包含PHP有效负载。存储上传的文件时始终使用系统生成的文件名（例如`hashName()`），并将您的网络服务器配置为拒绝在存储目录内执行PHP。

<a name="rule-min"></a>
#### 最小值：_值_

正在验证的字段必须具有最小值_值_。字符串、数字、数组和文件的计算方式与[尺寸](#rule-size)规则相同。

<a name="rule-min-digits"></a>
#### 最小数字：_值_

验证中的整数的最小长度必须为_value_。

<a name="rule-multiple-of"></a>
#### 多个：_值_

验证的字段必须是_value_的倍数。

<a name="rule-missing"></a>
#### 失踪

输入数据中不得存在正在验证的字段。

<a name="rule-missing-if"></a>
#### 缺少如果：_另一个字段_，_值_，...

如果 _anotherfield_ 字段等于任何_value_，则验证中的字段不得存在。

<a name="rule-missing-unless"></a>
#### 缺失_除非：_另一个字段_，_值_

除非 _anotherfield_ 字段等于任何_value_，否则验证中的字段不得存在。

<a name="rule-missing-with"></a>
#### 缺少：_foo_，_bar_，...

仅当任何其他指定字段存在时，验证中的字段才可以存在。

<a name="rule-missing-with-all"></a>
#### 缺少所有：_foo_，_bar_，...

仅当所有其他指定字段都存在时，验证中的字段才可以存在。

<a name="rule-not-in"></a>
#### not_in:_foo_,_bar_,...

正在验证的字段不得包含在给定值列表中。可以使用`Rule::notIn`方法来流畅地构建规则：

```php
use Illuminate\Validation\Rule;

Validator::make($data, [
    'toppings' => [
        'required',
        Rule::notIn(['sprinkles', 'cherries']),
    ],
]);
```

<a name="rule-not-regex"></a>
#### not_regex:_pattern_

正在验证的字段不得与给定的正则表达式匹配。

在内部，该规则使用PHP `preg_match`函数。指定的模式应遵循`preg_match`所需的相同格式，因此也包含有效的分隔符。例如：`'email' => ['not_regex:/^.+$/i']`。

<a name="rule-nullable"></a>
#### 可为空的

正在验证的字段可能是`null`。

<a name="rule-numeric"></a>
#### 数字

验证字段必须为[数字](https://www.php.net/manual/en/function.is-numeric.php)。

您可以使用`strict`参数仅当其值为整数或浮点类型时才认为该字段有效。数字字符串将被视为无效：

```php
'amount' => ['numeric:strict']
```

<a name="rule-present"></a>
#### 现在

验证的字段必须存在于输入数据中。

<a name="rule-present-if"></a>
#### Present_if:_另一个字段_,_值_,...

如果 _anotherfield_ 字段等于任何_value_，则验证中的字段必须存在。

<a name="rule-present-unless"></a>
#### 除非：_另一个领域_，_值_

除非 _anotherfield_ 字段等于任何_value_，否则验证中的字段必须存在。

<a name="rule-present-with"></a>
#### 呈现_with：_foo_，_bar_，...

仅当任何其他指定字段存在时，验证字段才必须存在。

<a name="rule-present-with-all"></a>
#### Present_with_all:_foo_,_bar_,...

仅当所有其他指定字段都存在时，验证字段才必须存在。

<a name="rule-prohibited"></a>
#### 禁止

正在验证的字段必须缺失或为空。如果字段满足以下条件之一，则该字段为“空”：

<div class="content-list" markdown="1">

- 值为`null`。
- 该值为空字符串。
- 该值为空数组或空`Countable`对象。
- 该值为上传的文件，路径为空。

</div>

<a name="rule-prohibited-if"></a>
#### 禁止的条件：_另一个字段_，_值_，...

如果 _anotherfield_ 字段等于任何_value_，则验证中的字段必须缺失或为空。如果字段满足以下条件之一，则该字段为“空”：

<div class="content-list" markdown="1">

- 值为`null`。
- 该值为空字符串。
- 该值为空数组或空`Countable`对象。
- 该值为上传的文件，路径为空。

</div>

如果需要复杂的条件禁止逻辑，可以使用`Rule::prohibitedIf`方法。此方法接受布尔值或闭包。当给出一个闭包时，闭包应返回`true`或`false`以指示是否应禁止验证字段：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::prohibitedIf($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::prohibitedIf(fn () => $request->user()->is_admin)],
]);
```
<a name="rule-prohibited-if-accepted"></a>
#### 禁止如果接受：_另一个领域_，...

如果_anotherfield_字段等于`"yes"`、`"on"`、`1`、`"1"`、`true`或`"true"`，则验证字段必须缺失或为空。

<a name="rule-prohibited-if-declined"></a>
#### 禁止如果拒绝：_另一个领域_，...

如果_anotherfield_字段等于`"no"`、`"off"`、`0`、`"0"`、`false`或`"false"`，则验证字段必须缺失或为空。

<a name="rule-prohibited-unless"></a>
#### 禁止_除非：_另一个字段_，_值_，...

除非 _anotherfield_ 字段等于任何_value_，否则验证中的字段必须缺失或为空。如果字段满足以下条件之一，则该字段为“空”：

<div class="content-list" markdown="1">

- 值为`null`。
- 该值为空字符串。
- 该值为空数组或空`Countable`对象。
- 该值为上传的文件，路径为空。

</div>

如果需要复杂的条件禁止逻辑，可以使用`Rule::prohibitedUnless`方法。此方法接受布尔值或闭包。当给定一个闭包时，闭包应返回`true`或`false`以指示验证中的字段是否不应被禁止：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::prohibitedUnless($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::prohibitedUnless(fn () => $request->user()->is_admin)],
]);
```

<a name="rule-prohibits"></a>
#### 禁止：_另一个领域_，...

如果验证中的字段不缺失或为空，则 _anotherfield_ 中的所有字段都必须缺失或为空。如果字段满足以下条件之一，则该字段为“空”：

<div class="content-list" markdown="1">

- 值为`null`。
- 该值为空字符串。
- 该值为空数组或空`Countable`对象。
- 该值为上传的文件，路径为空。

</div>

<a name="rule-regex"></a>
#### 正则表达式：_pattern_

验证的字段必须与给定的正则表达式匹配。

在内部，该规则使用PHP `preg_match`函数。指定的模式应遵循`preg_match`所需的相同格式，因此也包含有效的分隔符。例如：`'email' => ['regex:/^.+@.+$/i']`。

<a name="rule-required"></a>
#### 必填

验证字段必须存在于输入数据中且不为空。如果字段满足以下条件之一，则该字段为“空”：

<div class="content-list" markdown="1">

- 值为`null`。
- 该值为空字符串。
- 该值为空数组或空`Countable`对象。
- 该值为上传的文件，没有路径。

</div>

<a name="rule-required-if"></a>
#### required_if:_另一个字段_,_值_,...

如果 _anotherfield_ 字段等于任何_value_，则验证中的字段必须存在且不为空。

如果您想为`required_if`规则构造更复杂的条件，可以使用`Rule::requiredIf`方法。此方法接受布尔值或闭包。当通过闭包时，闭包应返回`true`或`false`以指示验证中的字段是否是必需的：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::requiredIf($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::requiredIf(fn () => $request->user()->is_admin)],
]);
```

<a name="rule-required-if-accepted"></a>
#### required_if_accepted:_另一个字段_,...

如果_anotherfield_字段等于`"yes"`、`"on"`、`1`、`"1"`、`true`或`"true"`，则验证字段必须存在且不为空。

<a name="rule-required-if-declined"></a>
#### required_if_declined:_另一个字段_,...

如果_anotherfield_字段等于`"no"`、`"off"`、`0`、`"0"`、`false`或`"false"`，则验证字段必须存在且不为空。

<a name="rule-required-unless"></a>
#### 必需的，除非：_另一个字段_，_值_，...

验证中的字段必须存在且不为空，除非 _anotherfield_ 字段等于任何_value_。这也意味着_anotherfield_必须出现在请求数据中，除非_value_为`null`。若_value_为`null`（`required_unless:name,null`），则验证中的字段为必填字段，除非比较字段为`null`或请求数据中缺少比较字段。

如果您想为`required_unless`规则构造更复杂的条件，可以使用`Rule::requiredUnless`方法。此方法接受布尔值或闭包。当通过闭包时，闭包应返回`true`或`false`以指示验证中的字段是否不需要：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($request->all(), [
    'role_id' => [Rule::requiredUnless($request->user()->is_admin)],
]);

Validator::make($request->all(), [
    'role_id' => [Rule::requiredUnless(fn () => $request->user()->is_admin)],
]);
```

<a name="rule-required-with"></a>
#### 必需的：_foo_，_bar_，...

仅当任何其他指定字段存在且不为空时，验证字段才必须存在且不为空。

<a name="rule-required-with-all"></a>
#### required_with_all:_foo_,_bar_,...

仅当所有其他指定字段都存在且不为空时，验证下的字段才必须存在且不为空。

<a name="rule-required-without"></a>
#### 需要没有：_foo_，_bar_，...

仅当任何其他指定字段为空或不存在时，验证字段必须存在且不为空。

<a name="rule-required-without-all"></a>
#### required_without_all:_foo_,_bar_,...

仅当所有其他指定字段为空或不存在时，验证字段必须存在且不为空。

<a name="rule-required-array-keys"></a>
#### 必需的_array_keys：_foo_，_bar_，...

验证的字段必须是数组，并且必须至少包含指定的键。

<a name="rule-same"></a>
#### 相同：_字段_

给定的_field_必须与验证中的字段匹配。

<a name="rule-size"></a>
#### 尺寸：_值_

正在验证的字段的大小必须与给定的_值_匹配。对于字符串数据，_value_ 对应于字符数。对于数字数据，_value_对应于给定的整数值（该属性还必须具有`numeric`或`integer`规则）。对于数组来说，_size_对应数组的`count`。对于文件，_size_ 对应于文件大小（以千字节为单位）。让我们看一些例子：

```php
// Validate that a string is exactly 12 characters long...
'title' => ['size:12'];

// Validate that a provided integer equals 10...
'seats' => ['integer', 'size:10'];

// Validate that an array has exactly 5 elements...
'tags' => ['array', 'size:5'];

// Validate that an uploaded file is exactly 512 kilobytes...
'image' => ['file', 'size:512'];
```

<a name="rule-starts-with"></a>
#### 开头为：_foo_,_bar_,...

验证字段必须以给定值之一开头。

<a name="rule-string"></a>
#### 字符串

验证的字段必须是字符串。如果您希望允许该字段也为`null`，则应为该字段指定`nullable`规则。

为了方便起见，字符串验证规则也可以使用链式`Rule::string()`规则构建器来构建：

```php
use Illuminate\Validation\Rule;

'title' => [
    'required',
    Rule::string()
        ->min(3)
        ->max(255)
        ->alphaDash(ascii: true),
],
```

字符串规则构建器提供了常见字符串约束的方法，包括`alpha`、`alphaDash`、`alphaNumeric`、`ascii`、`between`、`doesntEndWith`、`doesntStartWith`、`endsWith`、`exactly`、`lowercase`、`max`、`min`、`startsWith`和`uppercase`。由于规则构建器是有条件的，因此您还可以使用`when`和`unless`方法来有条件地应用约束。

<a name="rule-timezone"></a>
#### 时区

根据`DateTimeZone::listIdentifiers`方法，验证的字段必须是有效的时区标识符。

参数[通过`DateTimeZone::listIdentifiers`方法接受](https://www.php.net/manual/en/datetimezone.listidentifiers.php)也可以提供给该验证规则：

```php
'timezone' => ['required', 'timezone:all'];

'timezone' => ['required', 'timezone:Africa'];

'timezone' => ['required', 'timezone:per_country,US'];
```

或者，您可以使用`Rule::timezone`方法，将任何`listIdentifiers`参数作为数组传递：

```php
'timezone' => [Rule::timezone(['per_country', 'US'])],
```

<a name="rule-unique"></a>
#### 唯一：_表_，_列_

正在验证的字段不得存在于给定的数据库表中。

**指定自定义表/列名称：**

您可以指定Eloquent模型来确定表名，而不是直接指定表名：

```php
'email' => ['unique:App\Models\User,email_address']
```

`column`选项可用于指定该字段对应的数据库列。如果不指定`column`选项，则使用正在验证的字段名称。

```php
'email' => ['unique:users,email_address']
```

**指定自定义数据库连接**

有时，您可能需要为验证器进行的数据库查询设置自定义连接。为此，您可以将连接名称添加到表名称前面：

```php
'email' => ['unique:connection.users,email_address']
```

**强制唯一规则忽略给定 ID：**

有时，您可能希望在唯一验证期间忽略给定的 ID。例如，考虑一个“更新个人资料”屏幕，其中包括用户的姓名、电子邮件地址和位置。您可能需要验证电子邮件地址是否唯一。但是，如果用户仅更改名称字段而不更改电子邮件字段，您不希望引发验证错误，因为该用户已经是相关电子邮件地址的所有者。

为了指示验证器忽略用户的 ID，我们将使用`Rule`类来流畅地定义规则。

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

Validator::make($data, [
    'email' => [
        'required',
        Rule::unique('users')->ignore($user->id),
    ],
]);
```

> [!WARNING]
> 您永远不应该将任何用户控制的请求输入传递到`ignore`方法中。相反，您应该只传递系统生成的唯一 ID，例如来自Eloquent模型实例的自动递增 ID 或 UUID。否则，您的应用程序将容易受到 SQL 注入攻击。

您也可以传递整个模型实例，而不是将模型键的值传递给`ignore`方法。 Laravel会自动从模型中提取密钥：

```php
Rule::unique('users')->ignore($user);
```

如果您的表使用`id`以外的主键列名，您可以在调用`ignore`方法时指定列名：

```php
Rule::unique('users')->ignore($user->id, 'user_id');
```

默认情况下，`unique`规则将检查与正在验证的属性名称匹配的列的唯一性。但是，您可以将不同的列名称作为第二个参数传递给`unique`方法：

```php
Rule::unique('users', 'email_address')->ignore($user->id);
```

**添加附加Where子句：**

您可以使用`where`方法自定义查询来指定额外的查询条件。例如，我们添加一个查询条件，将查询范围限制为仅搜索`account_id`列值为`1`的记录：

```php
'email' => Rule::unique('users')->where(fn (Builder $query) => $query->where('account_id', 1))
```

**忽略唯一检查中的软删除记录：**

默认情况下，唯一规则在确定唯一性时包括软删除记录。要将软删除记录排除在唯一性检查之外，可以调用`withoutTrashed`方法：

```php
Rule::unique('users')->withoutTrashed();
```

如果您的模型对软删除记录使用除`deleted_at`之外的列名，您可以在调用`withoutTrashed`方法时提供列名：

```php
Rule::unique('users')->withoutTrashed('was_deleted_at');
```

<a name="rule-uppercase"></a>
#### 大写

验证字段必须为大写。

<a name="rule-url"></a>
#### 网址

验证的字段必须是有效的 URL。

如果您想指定应被视为有效的 URL 协议，您可以将协议作为验证规则参数传递：

```php
'url' => ['url:http,https'],

'game' => ['url:minecraft,steam'],
```

或者，您可以使用`Rule::url`方法，通过`protocols`方法指定允许的协议：

```php
'url' => [Rule::url()->protocols(['http', 'https'])],
```

<a name="rule-ulid"></a>
#### 乌利德

验证字段必须是有效的[通用唯一的按字典顺序排序的标识符](https://github.com/ulid/spec)（ULID）。

<a name="rule-uuid"></a>
#### uuid

验证的字段必须是有效的 RFC 9562（版本 1、3、4、5、6、7 或 8）通用唯一标识符 (UUID)。

您还可以验证给定的 UUID 是否与版本的 UUID 规范匹配：

```php
'uuid' => ['uuid:4']
```

或者，您可以使用`Rule::uuid`方法并通过`version`方法指定UUID版本：

```php
'uuid' => [Rule::uuid()->version(4)],
```

<a name="conditionally-adding-rules"></a>
## 有条件添加规则

<a name="skipping-validation-when-fields-have-certain-values"></a>
#### 当字段具有特定值时跳过验证

如果另一个字段具有给定值，您有时可能不希望验证给定字段。您可以使用`exclude_if`验证规则来完成此操作。在此示例中，如果`has_appointment`字段的值为`false`，则`appointment_date`和`doctor_name`字段将不会被验证：

```php
use Illuminate\Support\Facades\Validator;

$validator = Validator::make($data, [
    'has_appointment' => ['required', 'boolean'],
    'appointment_date' => ['exclude_if:has_appointment,false', 'required', 'date'],
    'doctor_name' => ['exclude_if:has_appointment,false', 'required', 'string'],
]);
```

或者，您可以使用`exclude_unless`规则不验证给定字段，除非另一个字段具有给定值：

```php
$validator = Validator::make($data, [
    'has_appointment' => ['required', 'boolean'],
    'appointment_date' => ['exclude_unless:has_appointment,true', 'required', 'date'],
    'doctor_name' => ['exclude_unless:has_appointment,true', 'required', 'string'],
]);
```

<a name="validating-when-present"></a>
#### 存在时验证

在某些情况下，您可能希望**仅**当正在验证的数据中存在该字段时才对该字段运行验证检查。要快速完成此操作，请将`sometimes`规则添加到您的规则列表中：

```php
$validator = Validator::make($data, [
    'email' => ['sometimes', 'required', 'email'],
]);
```

在上面的示例中，只有`email`字段出现在`$data`数组中时才会有效。

> [!NOTE]
> 如果您尝试验证应始终存在但可能为空的字段，请选中[关于可选字段的注释](#a-note-on-optional-fields)。

<a name="complex-conditional-validation"></a>
#### 复杂条件验证

有时您可能希望添加基于更复杂的条件逻辑的验证规则。例如，您可能希望仅当另一个字段的值大于 100 时才需要给定字段。或者，仅当存在另一个字段时您可能需要两个字段具有给定值。添加这些验证规则并不一定很痛苦。首先，使用永远不会改变的_静态规则_创建一个`Validator`实例：

```php
use Illuminate\Support\Facades\Validator;

$validator = Validator::make($request->all(), [
    'email' => ['required', 'email'],
    'games' => ['required', 'integer', 'min:0'],
]);
```

假设我们的 Web 应用程序是为游戏收藏者设计的。如果游戏收藏家在我们的应用程序中注册并且他们拥有超过 100 款游戏，我们希望他们解释为什么他们拥有这么多游戏。例如，他们可能经营一家游戏转售店，或者他们只是喜欢收集游戏。要有条件地添加此要求，我们可以在`Validator`实例上使用`sometimes`方法。

```php
use Illuminate\Support\Fluent;

$validator->sometimes('reason', ['required', 'max:500'], function (Fluent $input) {
    return $input->games >= 100;
});
```

传递给`sometimes`方法的第一个参数是我们有条件验证的字段的名称。第二个参数是我们要添加的规则列表。如果作为第三个参数传递的闭包返回`true`，则将添加规则。这种方法使得构建复杂的条件验证变得轻而易举。您甚至可以一次为多个字段添加条件验证：

```php
$validator->sometimes(['reason', 'cost'], 'required', function (Fluent $input) {
    return $input->games >= 100;
});
```

> [!NOTE]
> 传递给闭包的`$input`参数将是`Illuminate\Support\Fluent`的实例，可用于访问您的输入和验证下的文件。

<a name="complex-conditional-array-validation"></a>
#### 复杂条件数组验证

有时，您可能希望根据同一嵌套数组中您不知道其索引的另一个字段来验证一个字段。在这些情况下，您可以允许闭包接收第二个参数，该参数将是正在验证的数组中的当前单个项目：

```php
$input = [
    'channels' => [
        [
            'type' => 'email',
            'address' => 'abigail@example.com',
        ],
        [
            'type' => 'url',
            'address' => 'https://example.com',
        ],
    ],
];

$validator->sometimes('channels.*.address', 'email', function (Fluent $input, Fluent $item) {
    return $item->type === 'email';
});

$validator->sometimes('channels.*.address', 'url', function (Fluent $input, Fluent $item) {
    return $item->type !== 'email';
});
```

与传递给闭包的`$input`参数一样，当属性数据是数组时，`$item`参数是`Illuminate\Support\Fluent`的实例；否则，它是一个字符串。

<a name="validating-arrays"></a>
## 验证数组

正如[数组验证规则文档](#rule-array)中所讨论的，`array`规则接受允许的数组键的列表。如果数组中存在任何其他键，验证将失败：

```php
use Illuminate\Support\Facades\Validator;

$input = [
    'user' => [
        'name' => 'Taylor Otwell',
        'username' => 'taylorotwell',
        'admin' => true,
    ],
];

Validator::make($input, [
    'user' => ['array:name,username'],
]);
```

一般来说，您应该始终指定数组中允许出现的数组键。否则，验证器的`validate`和`validated`方法将返回所有已验证的数据，包括数组及其所有键，即使这些键未被其他嵌套数组验证规则验证。

<a name="validating-nested-array-input"></a>
### 验证嵌套数组输入

验证基于嵌套数组的表单输入字段并不一定很痛苦。您可以使用“点表示法”来验证数组中的属性。例如，如果传入的 HTTP 请求包含`photos[profile]`字段，您可以像这样验证它：

```php
use Illuminate\Support\Facades\Validator;

$validator = Validator::make($request->all(), [
    'photos.profile' => ['required', 'image'],
]);
```

您还可以验证数组的每个元素。例如，要验证给定数组输入字段中的每封电子邮件都是唯一的，您可以执行以下操作：

```php
$validator = Validator::make($request->all(), [
    'users.*.email' => ['email', 'unique:users'],
    'users.*.first_name' => ['required_with:users.*.last_name'],
]);
```

同样，您可以在指定[语言文件中的自定义验证消息](#custom-messages-for-specific-attributes)时使用`*`字符，从而可以轻松地对基于数组的字段使用单个验证消息：

```php
'custom' => [
    'users.*.email' => [
        'unique' => 'Each user must have a unique email address',
    ]
],
```

<a name="accessing-nested-array-data"></a>
#### 访问嵌套数组数据

有时，在将验证规则分配给属性时，您可能需要访问给定嵌套数组元素的值。您可以使用`Rule::forEach`方法来完成此操作。 `forEach`方法接受一个闭包，该闭包将在验证下的数组属性的每次迭代中调用，并将接收属性的值和显式的、完全扩展的属性名称。闭包应返回一个规则数组以分配给数组元素：

```php
use App\Rules\HasPermission;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;

$validator = Validator::make($request->all(), [
    'companies.*.id' => Rule::forEach(function (string|null $value, string $attribute) {
        return [
            Rule::exists(Company::class, 'id'),
            new HasPermission('manage-company', $value),
        ];
    }),
]);
```

<a name="error-message-indexes-and-positions"></a>
### 错误消息索引和位置

验证数组时，您可能需要在应用程序显示的错误消息中引用验证失败的特定项目的索引或位置。为此，您可以在[自定义验证消息](#manual-customizing-the-error-messages)中包含`:index`（从`0`开始）、`:position`（从`1`开始）或`:ordinal-position`（从`1st`开始）占位符：

```php
use Illuminate\Support\Facades\Validator;

$input = [
    'photos' => [
        [
            'name' => 'BeachVacation.jpg',
            'description' => 'A photo of my beach vacation!',
        ],
        [
            'name' => 'GrandCanyon.jpg',
            'description' => '',
        ],
    ],
];

Validator::validate($input, [
    'photos.*.description' => ['required'],
], [
    'photos.*.description.required' => 'Please describe photo #:position.',
]);
```

根据上面的示例，验证将失败，并且用户将看到以下错误_“请描述照片 #2。”_

如果需要，您可以通过`second-index`、`second-position`、`third-index`、`third-position`等引用更深层嵌套的索引和位置。

```php
'photos.*.attributes.*.string' => 'Invalid attribute for photo #:second-position.',
```

<a name="validating-files"></a>
## 验证文件

Laravel提供`mimes`、`image`、`min`、`max`等多种验证规则，可用于验证上传的文件。虽然您在验证文件时可以自由地单独指定这些规则，但Laravel还提供了一个链式文件验证规则构建器，您可能会觉得很方便：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rules\File;

Validator::validate($input, [
    'attachment' => [
        'required',
        File::types(['mp3', 'wav'])
            ->min(1024)
            ->max(12 * 1024),
    ],
]);
```

<a name="validating-files-file-types"></a>
#### 验证文件类型

尽管在调用`types`方法时只需要指定扩展名，但该方法实际上是通过读取文件内容并猜测其 MIME 类型来验证文件的 MIME 类型。 MIME 类型及其相应扩展名的完整列表可以在以下位置找到：

[https://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types](https://svn.apache.org/repos/asf/httpd/httpd/trunk/docs/conf/mime.types)

<a name="validating-files-file-sizes"></a>
#### 验证文件大小

为了方便起见，最小和最大文件大小可以指定为带有指示文件大小单位的后缀的字符串。支持`kb`、`mb`、`gb`、`tb`后缀：

```php
File::types(['mp3', 'wav'])
    ->min('1kb')
    ->max('10mb');
```

<a name="validating-files-image-files"></a>
#### 验证图像文件

如果您的应用程序接受用户上传的图片，您可以使用`File`规则的`image`构造方法来确保验证的文件是图片（jpg、jpeg、png、bmp、gif、webp、avif、heic 或 heif）。

另外，可以使用`dimensions`规则来限制图像的尺寸：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\File;

Validator::validate($input, [
    'photo' => [
        'required',
        File::image()
            ->min(1024)
            ->max(12 * 1024)
            ->dimensions(Rule::dimensions()->maxWidth(1000)->maxHeight(500)),
    ],
]);
```

> [!NOTE]
> 有关验证图像尺寸的更多信息可以在[尺寸规则文档](#rule-dimensions)中找到。

> [!WARNING]
> 默认情况下，由于可能存在 XSS 漏洞，`image`规则不允许 SVG 文件。如果需要允许SVG文件，可以将`allowSvg: true`传递给`image`规则：`File::image(allowSvg: true)`。

<a name="validating-files-image-dimensions"></a>
#### 验证图像尺寸

您还可以验证图像的尺寸。例如，要验证上传的图像至少有 1000 像素宽和 500 像素高，您可以使用`dimensions`规则：

```php
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\File;

File::image()->dimensions(
    Rule::dimensions()
        ->maxWidth(1000)
        ->maxHeight(500)
);
```

> [!NOTE]
> 有关验证图像尺寸的更多信息可以在[尺寸规则文档](#rule-dimensions)中找到。

<a name="validating-passwords"></a>
## 验证密码

为了确保密码有足够的复杂度，您可以使用Laravel的`Password`规则对象：

```php
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rules\Password;

$validator = Validator::make($request->all(), [
    'password' => ['required', 'confirmed', Password::min(8)],
]);
```

`Password`规则对象允许您轻松自定义应用程序的密码复杂性要求，例如指定密码至少需要一个字母、数字、符号或混合大小写的字符：

```php
// Require at least 8 characters...
Password::min(8);

// Require at most 256 characters...
Password::min(16)->max(256);

// Require at least one letter...
Password::min(8)->letters();

// Require at least one uppercase and one lowercase letter...
Password::min(8)->mixedCase();

// Require at least one number...
Password::min(8)->numbers();

// Require at least one symbol...
Password::min(8)->symbols();
```

此外，您可以使用`uncompromised`方法确保密码在公共密码数据泄露泄露中未被泄露：

```php
Password::min(8)->uncompromised();
```

在内部，`Password`规则对象使用[k-匿名性](https://en.wikipedia.org/wiki/K-anonymity)模型来确定密码是否已通过[haveibeenpwned.com](https://haveibeenpwned.com)服务泄露，而不会牺牲用户的隐私或安全。

默认情况下，如果密码在数据泄露中至少出现一次，则将被视为已泄露。您可以使用`uncompromised`方法的第一个参数自定义此阈值：

```php
// Ensure the password appears no more than 3 times in the same data leak...
Password::min(8)->uncompromised(3);
```

当然，您可以链接上面示例中的所有方法：

```php
Password::min(8)
    ->max(256)
    ->letters()
    ->mixedCase()
    ->numbers()
    ->symbols()
    ->uncompromised();
```

您可以使用`toPasswordRulesString`方法将`Password`规则对象转换为适合HTML`passwordrules`属性的字符串：

```blade
<input
    type="password"
    name="password"
    autocomplete="new-password"
    passwordrules="{{ Password::defaults()->toPasswordRulesString() }}"
/>
```

<a name="defining-default-password-rules"></a>
#### 定义默认密码规则

您可能会发现在应用程序的单个位置指定密码的默认验证规则很方便。您可以使用接受闭包的`Password::defaults`方法轻松完成此操作。给`defaults`方法的闭包应该返回密码规则的默认配置。通常，应在应用程序服务提供商之一的`boot`方法中调用`defaults`规则：

```php
use Illuminate\Validation\Rules\Password;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Password::defaults(function () {
        $rule = Password::min(8);

        return $this->app->isProduction()
            ? $rule->mixedCase()->uncompromised()
            : $rule;
    });
}
```

然后，当您想对正在验证的特定密码应用默认规则时，您可以调用不带参数的`defaults`方法：

```php
'password' => ['required', Password::defaults()],
```

有时，您可能希望将其他验证规则附加到默认密码验证规则中。您可以使用`rules`方法来完成此操作：

```php
use App\Rules\ZxcvbnRule;

Password::defaults(function () {
    $rule = Password::min(8)->rules([new ZxcvbnRule]);

    // ...
});
```

<a name="deriving-rules-from-json-schemas"></a>
## 从 JSON 模式派生规则

如果您的应用程序使用Laravel的[JSON 架构](/docs/{{version}}/ai-sdk#tool-input-schemas)构建器或原始JSON Schema定义（例如[Laravel MCP](/docs/{{version}}/mcp#tool-input-schemas)中的工具输入）来描述数据模式，您可以使用`JsonSchema::rules`方法从对象模式自动派生Laravel验证规则：

```php
use Illuminate\JsonSchema\JsonSchema;
use Illuminate\Support\Facades\Validator;

$schema = JsonSchema::object(fn ($s) => [
    'name' => $s->string()->max(50)->required(),
    'age' => $s->integer()->min(18),
    'role' => $s->string()->enum(['admin', 'user'])->required(),
]);

$validator = Validator::make($request->all(), JsonSchema::rules($schema));
```

`JsonSchema::rules`方法还接受原始 JSON Schema 数组：

```php
use Illuminate\JsonSchema\JsonSchema;

$rules = JsonSchema::rules([
    'type' => 'object',
    'properties' => [
        'email' => ['type' => 'string', 'format' => 'email'],
    ],
    'required' => ['email'],
]);

// ['email' => ['required', 'string', 'email']]
```

您可以在Laravel接受验证规则的任何地方使用派生规则，包括在您的[表单请求的](#creating-form-requests) `rules`方法中：

```php
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\JsonSchema\JsonSchema;

class StoreUserRequest extends FormRequest
{
    /**
     * Get the validation rules that apply to the request.
     *
     * @return array<string, \Illuminate\Contracts\Validation\ValidationRule|array<mixed>|string>
     */
    public function rules(): array
    {
        return JsonSchema::rules(JsonSchema::object(fn ($s) => [
            'name' => $s->string()->max(50)->required(),
            'email' => $s->string()->email()->required(),
        ]));
    }
}
```

<a name="custom-validation-rules"></a>
## 自定义验证规则

<a name="using-rule-objects"></a>
### 使用规则对象

Laravel提供多种有用的验证规则；但是，您可能希望指定一些您自己的。注册自定义验证规则的一种方法是使用规则对象。要生成新的规则对象，可以使用`make:rule` Artisan命令。让我们使用此命令生成一个验证字符串是否为大写的规则。 Laravel会将新规则放置在`app/Rules`目录下。如果该目录不存在，当您执行Artisan命令创建规则时，Laravel将创建该目录：

```shell
php artisan make:rule Uppercase
```

创建规则后，我们就可以定义其行为。一个规则对象包含一个方法：`validate`。此方法接收属性名称、其值以及失败时应调用的回调，并显示验证错误消息：

```php
<?php

namespace App\Rules;

use Closure;
use Illuminate\Contracts\Validation\ValidationRule;

class Uppercase implements ValidationRule
{
    /**
     * Run the validation rule.
     */
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (strtoupper($value) !== $value) {
            $fail('The :attribute must be uppercase.');
        }
    }
}
```

定义规则后，您可以通过将规则对象的实例与其他验证规则一起传递来将其附加到验证器：

```php
use App\Rules\Uppercase;

$request->validate([
    'name' => ['required', 'string', new Uppercase],
]);
```

#### 翻译验证消息

您也可以提供[翻译字符串键](/docs/{{version}}/localization)并指示Laravel翻译错误消息，而不是向`$fail`闭包提供字面错误消息：

```php
if (strtoupper($value) !== $value) {
    $fail('validation.uppercase')->translate();
}
```

如有必要，您可以提供占位符替换和首选语言作为`translate`方法的第一个和第二个参数：

```php
$fail('validation.location')->translate([
    'value' => $this->value,
], 'fr');
```

#### 访问附加数据

如果您的自定义验证规则类需要访问所有其他正在验证的数据，您的规则类可以实现`Illuminate\Contracts\Validation\DataAwareRule`接口。这个接口要求你的类定义一个`setData`方法。该方法将被Laravel自动调用（在验证进行之前），所有数据都在验证中：

```php
<?php

namespace App\Rules;

use Illuminate\Contracts\Validation\DataAwareRule;
use Illuminate\Contracts\Validation\ValidationRule;

class Uppercase implements DataAwareRule, ValidationRule
{
    /**
     * All of the data under validation.
     *
     * @var array<string, mixed>
     */
    protected $data = [];

    // ...

    /**
     * Set the data under validation.
     *
     * @param  array<string, mixed>  $data
     */
    public function setData(array $data): static
    {
        $this->data = $data;

        return $this;
    }
}
```

或者，如果您的验证规则需要访问执行验证的验证器实例，您可以实现`ValidatorAwareRule`接口：

```php
<?php

namespace App\Rules;

use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Contracts\Validation\ValidatorAwareRule;
use Illuminate\Validation\Validator;

class Uppercase implements ValidationRule, ValidatorAwareRule
{
    /**
     * The validator instance.
     *
     * @var \Illuminate\Validation\Validator
     */
    protected $validator;

    // ...

    /**
     * Set the current validator.
     */
    public function setValidator(Validator $validator): static
    {
        $this->validator = $validator;

        return $this;
    }
}
```

<a name="using-closures"></a>
### 使用闭包

如果您在整个应用程序中只需要一次自定义规则的功能，则可以使用闭包而不是规则对象。闭包接收属性的名称、属性的值以及验证失败时应调用的`$fail`回调：

```php
use Illuminate\Support\Facades\Validator;
use Closure;

$validator = Validator::make($request->all(), [
    'title' => [
        'required',
        'max:255',
        function (string $attribute, mixed $value, Closure $fail) {
            if ($value === 'foo') {
                $fail("The {$attribute} is invalid.");
            }
        },
    ],
]);
```

<a name="implicit-rules"></a>
### 隐含规则

默认情况下，当正在验证的属性不存在或包含空字符串时，不会运行正常的验证规则（包括自定义规则）。例如，[独特的](#rule-unique)规则不会针对空字符串运行：

```php
use Illuminate\Support\Facades\Validator;

$rules = ['name' => ['unique:users,name']];

$input = ['name' => ''];

Validator::make($input, $rules)->passes(); // true
```

为了使自定义规则即使在属性为空时也能运行，该规则必须暗示该属性是必需的。要快速生成新的隐式规则对象，可以使用`make:rule` Artisan命令和`--implicit`选项：

```shell
php artisan make:rule Uppercase --implicit
```

> [!WARNING]
> “隐式”规则仅_暗示_该属性是必需的。它是否实际上使缺失或空的属性无效取决于您。
