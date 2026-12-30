# Precognition

- [简介](#introduction)
- [实时验证](#live-validation)
    - [使用Vue](#using-vue)
    - [使用反应](#using-react)
    - [使用Alpine和Blade](#using-alpine)
    - [配置axios](#configuring-axios)
- [验证数组](#validating-arrays)
- [自定义验证规则](#customizing-validation-rules)
- [处理文件上传](#handling-file-uploads)
- [管理副作用](#managing-side-effects)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Laravel 预知可以让你预测未来 HTTP 请求的结果。 Precognition 的主要用例之一是能够为前端 JavaScript 应用程序提供“实时”验证，而无需复制应用程序的后端验证规则。

当Laravel收到“预知请求”时，它会执行所有路由的中间件并解析路由的控制器依赖关系，包括验证[表单请求](/docs/{{version}}/validation#form-request-validation)——但它不会实际执行路由的控制器方法。

> [!NOTE]
> 从Inertia2.3 开始，内置了预识别支持。更多信息请查阅[Inertia 表单文档](https://inertiajs.com/forms)。早期的Inertia版本需要 Precognition 0.x。

<a name="live-validation"></a>
## 实时验证

<a name="using-vue"></a>
### 使用Vue

使用Laravel预识别，您可以为用户提供实时验证体验，而无需在前端 Vue 应用程序中复制验证规则。为了说明它是如何工作的，让我们构建一个表单来在我们的应用程序中创建新用户。

首先，要启用路由预识别，需要将`HandlePrecognitiveRequests`中间件添加到路由定义中。您还应该创建一个[表单请求](/docs/{{version}}/validation#form-request-validation)来容纳路由的验证规则：

```php
use App\Http\Requests\StoreUserRequest;
use Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests;

Route::post('/users', function (StoreUserRequest $request) {
    // ...
})->middleware([HandlePrecognitiveRequests::class]);
```

接下来，您应该通过 NPM 安装 Vue 的Laravel预识别前端助手：

```shell
npm install laravel-precognition-vue
```

安装Laravel预识别包后，您现在可以使用预识别的`useForm`功能创建表单对象，提供HTTP方法（`post`）、目标URL（`/users`）和初始表单数据。

然后，要启用实时验证，请在每个输入的`change`事件上调用表单的`validate`方法，并提供输入的名称：

```vue
<script setup>
import { useForm } from 'laravel-precognition-vue';

const form = useForm('post', '/users', {
    name: '',
    email: '',
});

const submit = () => form.submit();
</script>

<template>
    <form @submit.prevent="submit">
        <label for="name">Name</label>
        <input
            id="name"
            v-model="form.name"
            @change="form.validate('name')"
        />
        <div v-if="form.invalid('name')">
            {{ form.errors.name }}
        </div>

        <label for="email">Email</label>
        <input
            id="email"
            type="email"
            v-model="form.email"
            @change="form.validate('email')"
        />
        <div v-if="form.invalid('email')">
            {{ form.errors.email }}
        </div>

        <button :disabled="form.processing">
            Create User
        </button>
    </form>
</template>
```

现在，当用户填写表单时，Precognition 将提供由路由表单请求中的验证规则支持的实时验证输出。当表单的输入发生更改时，去抖的“预知”验证请求将发送到您的Laravel应用程序。您可以通过调用表单的`setValidationTimeout`函数来配置去抖超时：

```js
form.setValidationTimeout(3000);
```

当验证请求正在进行时，表单的`validating`属性将为`true`：

```html
<div v-if="form.validating">
    Validating...
</div>
```

验证请求或表单提交期间返回的任何验证错误都会自动填充表单的`errors`对象：

```html
<div v-if="form.invalid('email')">
    {{ form.errors.email }}
</div>
```

您可以使用表单的`hasErrors`属性来确定表单是否有错误：

```html
<div v-if="form.hasErrors">
    <!-- ... -->
</div>
```

您还可以通过将输入的名称分别传递给表单的`valid`和`invalid`函数来确定输入是否通过验证：

```html
<span v-if="form.valid('email')">
    ✅
</span>

<span v-else-if="form.invalid('email')">
    ❌
</span>
```

> [!WARNING]
> 表单输入只有在发生更改并且收到验证响应后才会显示为有效或无效。

如果您使用 Precognition 验证表单输入的子集，则手动清除错误可能会很有用。您可以使用表单的`forgetError`函数来实现：

```html
<input
    id="avatar"
    type="file"
    @change="(e) => {
        form.avatar = e.target.files[0]

        form.forgetError('avatar')
    }"
>
```

正如我们所看到的，您可以钩子输入的`change`事件并在用户与其交互时验证各个输入；但是，您可能需要验证用户尚未交互的输入。这在构建“向导”时很常见，您希望在进入下一步之前验证所有可见输入，无论用户是否与其交互。

要使用预识别来执行此操作，您应该调用`validate`方法，将要验证的字段名称传递给`only`配置键。您可以通过`onSuccess`或`onValidationError`回调来处理验证结果：

```html
<button
    type="button"
    @click="form.validate({
        only: ['name', 'email', 'phone'],
        onSuccess: (response) => nextStep(),
        onValidationError: (response) => /* ... */,
    })"
>Next Step</button>
```

当然，您也可以执行代码来响应表单提交的响应。表单的`submit`函数返回一个 Axios 请求承诺。这提供了一种访问响应有效负载、在成功提交时重置表单输入或处理失败请求的便捷方法：

```js
const submit = () => form.submit()
    .then(response => {
        form.reset();

        alert('User created.');
    })
    .catch(error => {
        alert('An error occurred.');
    });
```

您可以通过检查表单的`processing`属性来确定表单提交请求是否正在处理中：

```html
<button :disabled="form.processing">
    Submit
</button>
```

<a name="using-react"></a>
### 使用反应

使用Laravel预识别，您可以为用户提供实时验证体验，而无需在前端 React 应用程序中复制验证规则。为了说明它是如何工作的，让我们构建一个表单来在我们的应用程序中创建新用户。

首先，要启用路由预识别，需要将`HandlePrecognitiveRequests`中间件添加到路由定义中。您还应该创建一个[表单请求](/docs/{{version}}/validation#form-request-validation)来容纳路由的验证规则：

```php
use App\Http\Requests\StoreUserRequest;
use Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests;

Route::post('/users', function (StoreUserRequest $request) {
    // ...
})->middleware([HandlePrecognitiveRequests::class]);
```

接下来，您应该通过 NPM 安装 React 的Laravel预识别前端助手：

```shell
npm install laravel-precognition-react
```

安装Laravel预识别包后，您现在可以使用预识别的`useForm`功能创建表单对象，提供HTTP方法（`post`）、目标URL（`/users`）和初始表单数据。

要启用实时验证，您应该监听每个输入的`change`和`blur`事件。在`change`事件处理函数中，您应该使用`setData`函数设置表单的数据，传递输入的名称和新值。然后，在`blur`事件处理函数中调用表单的`validate`方法，提供输入的名称：

```jsx
import { useForm } from 'laravel-precognition-react';

export default function Form() {
    const form = useForm('post', '/users', {
        name: '',
        email: '',
    });

    const submit = (e) => {
        e.preventDefault();

        form.submit();
    };

    return (
        <form onSubmit={submit}>
            <label htmlFor="name">Name</label>
            <input
                id="name"
                value={form.data.name}
                onChange={(e) => form.setData('name', e.target.value)}
                onBlur={() => form.validate('name')}
            />
            {form.invalid('name') && <div>{form.errors.name}</div>}

            <label htmlFor="email">Email</label>
            <input
                id="email"
                value={form.data.email}
                onChange={(e) => form.setData('email', e.target.value)}
                onBlur={() => form.validate('email')}
            />
            {form.invalid('email') && <div>{form.errors.email}</div>}

            <button disabled={form.processing}>
                Create User
            </button>
        </form>
    );
};
```

现在，当用户填写表单时，Precognition 将提供由路由表单请求中的验证规则支持的实时验证输出。当表单的输入发生更改时，去抖的“预知”验证请求将发送到您的Laravel应用程序。您可以通过调用表单的`setValidationTimeout`函数来配置去抖超时：

```js
form.setValidationTimeout(3000);
```

当验证请求正在进行时，表单的`validating`属性将为`true`：

```jsx
{form.validating && <div>Validating...</div>}
```

验证请求或表单提交期间返回的任何验证错误都会自动填充表单的`errors`对象：

```jsx
{form.invalid('email') && <div>{form.errors.email}</div>}
```

您可以使用表单的`hasErrors`属性来确定表单是否有错误：

```jsx
{form.hasErrors && <div><!-- ... --></div>}
```

您还可以通过将输入的名称分别传递给表单的`valid`和`invalid`函数来确定输入是否通过验证：

```jsx
{form.valid('email') && <span>✅</span>}

{form.invalid('email') && <span>❌</span>}
```

> [!WARNING]
> 表单输入只有在发生更改并且收到验证响应后才会显示为有效或无效。

如果您使用 Precognition 验证表单输入的子集，则手动清除错误可能会很有用。您可以使用表单的`forgetError`函数来实现：

```jsx
<input
    id="avatar"
    type="file"
    onChange={(e) => {
        form.setData('avatar', e.target.files[0]);

        form.forgetError('avatar');
    }}
>
```

正如我们所看到的，您可以钩子输入的`blur`事件并在用户与其交互时验证各个输入；但是，您可能需要验证用户尚未交互的输入。这在构建“向导”时很常见，您希望在进入下一步之前验证所有可见输入，无论用户是否与其交互。

要使用预识别来执行此操作，您应该调用`validate`方法，将要验证的字段名称传递给`only`配置键。您可以通过`onSuccess`或`onValidationError`回调来处理验证结果：

```jsx
<button
    type="button"
    onClick={() => form.validate({
        only: ['name', 'email', 'phone'],
        onSuccess: (response) => nextStep(),
        onValidationError: (response) => /* ... */,
    })}
>Next Step</button>
```

当然，您也可以执行代码来响应表单提交的响应。表单的`submit`函数返回一个 Axios 请求承诺。这提供了一种访问响应负载、在成功提交表单时重置表单输入或处理失败请求的便捷方法：

```js
const submit = (e) => {
    e.preventDefault();

    form.submit()
        .then(response => {
            form.reset();

            alert('User created.');
        })
        .catch(error => {
            alert('An error occurred.');
        });
};
```

您可以通过检查表单的`processing`属性来确定表单提交请求是否正在处理中：

```html
<button disabled={form.processing}>
    Submit
</button>
```

<a name="using-alpine"></a>
### 使用Alpine和Blade

使用Laravel预识别，您可以为用户提供实时验证体验，而无需在前端 Alpine 应用程序中复制验证规则。为了说明它是如何工作的，让我们构建一个表单来在我们的应用程序中创建新用户。

首先，要启用路由预识别，需要将`HandlePrecognitiveRequests`中间件添加到路由定义中。您还应该创建一个[表单请求](/docs/{{version}}/validation#form-request-validation)来容纳路由的验证规则：

```php
use App\Http\Requests\CreateUserRequest;
use Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests;

Route::post('/users', function (CreateUserRequest $request) {
    // ...
})->middleware([HandlePrecognitiveRequests::class]);
```

接下来，您应该通过 NPM 安装 Alpine 的Laravel预识别前端助手：

```shell
npm install laravel-precognition-alpine
```

然后，在`resources/js/app.js`文件中向 Alpine 注册 Precognition 插件：

```js
import Alpine from 'alpinejs';
import Precognition from 'laravel-precognition-alpine';

window.Alpine = Alpine;

Alpine.plugin(Precognition);
Alpine.start();
```

安装并注册LaravelPrecognition包后，您现在可以使用Precognition的`$form`“魔法”创建表单对象，提供HTTP方法（`post`）、目标URL（`/users`）和初始表单数据。

要启用实时验证，您应该将表单的数据绑定到其相关输入，然后监听每个输入的`change`事件。在`change`事件处理函数中，您应该调用表单的`validate`方法，并提供输入的名称：

```html
<form x-data="{
    form: $form('post', '/register', {
        name: '',
        email: '',
    }),
}">
    @csrf
    <label for="name">Name</label>
    <input
        id="name"
        name="name"
        x-model="form.name"
        @change="form.validate('name')"
    />
    <template x-if="form.invalid('name')">
        <div x-text="form.errors.name"></div>
    </template>

    <label for="email">Email</label>
    <input
        id="email"
        name="email"
        x-model="form.email"
        @change="form.validate('email')"
    />
    <template x-if="form.invalid('email')">
        <div x-text="form.errors.email"></div>
    </template>

    <button :disabled="form.processing">
        Create User
    </button>
</form>
```

现在，当用户填写表单时，Precognition 将提供由路由表单请求中的验证规则支持的实时验证输出。当表单的输入发生更改时，去抖的“预知”验证请求将发送到您的Laravel应用程序。您可以通过调用表单的`setValidationTimeout`函数来配置去抖超时：

```js
form.setValidationTimeout(3000);
```

当验证请求正在进行时，表单的`validating`属性将为`true`：

```html
<template x-if="form.validating">
    <div>Validating...</div>
</template>
```

验证请求或表单提交期间返回的任何验证错误都会自动填充表单的`errors`对象：

```html
<template x-if="form.invalid('email')">
    <div x-text="form.errors.email"></div>
</template>
```

您可以使用表单的`hasErrors`属性来确定表单是否有错误：

```html
<template x-if="form.hasErrors">
    <div><!-- ... --></div>
</template>
```

您还可以通过将输入的名称分别传递给表单的`valid`和`invalid`函数来确定输入是否通过验证：

```html
<template x-if="form.valid('email')">
    <span>✅</span>
</template>

<template x-if="form.invalid('email')">
    <span>❌</span>
</template>
```

> [!WARNING]
> 表单输入只有在发生更改并且收到验证响应后才会显示为有效或无效。

正如我们所看到的，您可以钩子输入的`change`事件并在用户与其交互时验证各个输入；但是，您可能需要验证用户尚未交互的输入。这在构建“向导”时很常见，您希望在进入下一步之前验证所有可见输入，无论用户是否与其交互。

要使用预识别来执行此操作，您应该调用`validate`方法，将要验证的字段名称传递给`only`配置键。您可以通过`onSuccess`或`onValidationError`回调来处理验证结果：

```html
<button
    type="button"
    @click="form.validate({
        only: ['name', 'email', 'phone'],
        onSuccess: (response) => nextStep(),
        onValidationError: (response) => /* ... */,
    })"
>Next Step</button>
```

您可以通过检查表单的`processing`属性来确定表单提交请求是否正在处理中：

```html
<button :disabled="form.processing">
    Submit
</button>
```

<a name="repopulating-old-form-data"></a>
#### 重新填充旧表单数据

在上面讨论的用户创建示例中，我们使用预识别来执行实时验证；但是，我们正在执行传统的服务器端表单提交来提交表单。因此，表单应该填充从服务器端表单提交返回的任何“旧”输入和验证错误：

```html
<form x-data="{
    form: $form('post', '/register', {
        name: '{{ old('name') }}',
        email: '{{ old('email') }}',
    }).setErrors({{ Js::from($errors->messages()) }}),
}">
```

或者，如果您想通过 XHR 提交表单，您可以使用表单的`submit`函数，该函数返回 Axios 请求承诺：

```html
<form
    x-data="{
        form: $form('post', '/register', {
            name: '',
            email: '',
        }),
        submit() {
            this.form.submit()
                .then(response => {
                    this.form.reset();

                    alert('User created.')
                })
                .catch(error => {
                    alert('An error occurred.');
                });
        },
    }"
    @submit.prevent="submit"
>
```

<a name="configuring-axios"></a>
### 配置axios

预识别验证库使用[阿克西奥斯](https://github.com/axios/axios)HTTP 客户端将请求发送到应用程序的后端。为了方便起见，如果您的应用程序需要，可以自定义 Axios 实例。例如，当使用`laravel-precognition-vue`库时，您可以向应用程序的`resources/js/app.js`文件中的每个传出请求添加额外的请求标头：

```js
import { client } from 'laravel-precognition-vue';

client.axios().defaults.headers.common['Authorization'] = authToken;
```

或者，如果您已经为应用程序配置了 Axios 实例，您可以告诉 Precognition 使用该实例：

```js
import Axios from 'axios';
import { client } from 'laravel-precognition-vue';

window.axios = Axios.create()
window.axios.defaults.headers.common['Authorization'] = authToken;

client.use(window.axios)
```

<a name="validating-arrays"></a>
## 验证数组

您可以使用通配符来验证数组或嵌套对象中的字段。每个`*`匹配一个路径段：

```js
// Validate email for all users in an array...
form.validate('users.*.email');

// Validate all fields in a profile object...
form.validate('profile.*');

// Validate all fields for all users...
form.validate('users.*.*');
```

<a name="customizing-validation-rules"></a>
## 自定义验证规则

通过使用请求的`isPrecognitive`方法，可以自定义在预认知请求期间执行的验证规则。

例如，在用户创建表单上，我们可能希望仅在最终表单提交时验证密码是否“未泄露”。对于预认知验证请求，我们将简单地验证密码是否为必需且至少包含 8 个字符。使用`isPrecognitive`方法，我们可以自定义表单请求定义的规则：

```php
<?php

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rules\Password;

class StoreUserRequest extends FormRequest
{
    /**
     * Get the validation rules that apply to the request.
     *
     * @return array
     */
    public function rules()
    {
        return [
            'password' => [
                'required',
                $this->isPrecognitive()
                    ? Password::min(8)
                    : Password::min(8)->uncompromised(),
            ],
            // ...
        ];
    }
}
```

<a name="handling-file-uploads"></a>
## 处理文件上传

默认情况下，Laravel预识别在预识别验证请求期间不会上传或验证文件。这可确保不会不必要地多次上传大文件。

由于这种行为，您应该确保您的应用程序[自定义对应表单请求的验证规则](#customizing-validation-rules)来指定该字段仅在完整表单提交时需要：

```php
/**
 * Get the validation rules that apply to the request.
 *
 * @return array
 */
public function rules()
{
    return [
        'avatar' => [
            ...$this->isPrecognitive() ? [] : ['required'],
            'image',
            'mimes:jpg,png',
            'dimensions:ratio=3/2',
        ],
        // ...
    ];
}
```

如果您想在每个验证请求中包含文件，您可以在客户端表单实例上调用`validateFiles`函数：

```js
form.validateFiles();
```

<a name="managing-side-effects"></a>
## 管理副作用

将`HandlePrecognitiveRequests`中间件添加到路由时，您应该考虑_other_中间件中是否存在任何应在预知请求期间跳过的副作用。

例如，您可能有一个中间件，可以增加每个用户与您的应用程序的“交互”总数，但您可能不希望将预认知请求计为交互。为此，我们可以在增加交互计数之前检查请求的`isPrecognitive`方法：

```php
<?php

namespace App\Http\Middleware;

use App\Facades\Interaction;
use Closure;
use Illuminate\Http\Request;

class InteractionMiddleware
{
    /**
     * Handle an incoming request.
     */
    public function handle(Request $request, Closure $next): mixed
    {
        if (! $request->isPrecognitive()) {
            Interaction::incrementFor($request->user());
        }

        return $next($request);
    }
}
```

<a name="testing"></a>
## 测试

如果您想在测试中提出预知请求，Laravel的`TestCase`包含一个`withPrecognition`助手，它将添加`Precognition`请求标头。

另外，如果你想断言预知请求成功，例如没有返回任何验证错误，你可以在响应中使用`assertSuccessfulPrecognition`方法：

```php tab=Pest
it('validates registration form with precognition', function () {
    $response = $this->withPrecognition()
        ->post('/register', [
            'name' => 'Taylor Otwell',
        ]);

    $response->assertSuccessfulPrecognition();

    expect(User::count())->toBe(0);
});
```

```php tab=PHPUnit
public function test_it_validates_registration_form_with_precognition()
{
    $response = $this->withPrecognition()
        ->post('/register', [
            'name' => 'Taylor Otwell',
        ]);

    $response->assertSuccessfulPrecognition();
    $this->assertSame(0, User::count());
}
```
