# Blade 模板

- [简介](#introduction)
    - [增压Blade 有Livewire](#supercharging-blade-with-livewire)
- [显示数据](#displaying-data)
    - [HTML 实体编码](#html-entity-encoding)
    - [Blade和JavaScript框架](#blade-and-javascript-frameworks)
- [Blade 指令](#blade-directives)
    - [如果语句](#if-statements)
    - [Switch 语句](#switch-statements)
    - [循环](#loops)
    - [循环变量](#the-loop-variable)
    - [条件类](#conditional-classes)
    - [附加属性](#additional-attributes)
    - [包括子视图](#including-subviews)
    - [`@once`指令](#the-once-directive)
    - [原料PHP](#raw-php)
    - [字体](#fonts)
    - [注释](#comments)
- [组件](#components)
    - [渲染组件](#rendering-components)
    - [指数成分](#index-components)
    - [将数据传递给组件](#passing-data-to-components)
    - [组件属性](#component-attributes)
    - [保留关键字](#reserved-keywords)
    - [老虎机](#slots)
    - [内联组件视图](#inline-component-views)
    - [动态组件](#dynamic-components)
    - [手动注册组件](#manually-registering-components)
- [匿名组件](#anonymous-components)
    - [匿名指数成分](#anonymous-index-components)
    - [数据属性/属性](#data-properties-attributes)
    - [访问父数据](#accessing-parent-data)
    - [匿名组件路径](#anonymous-component-paths)
- [建筑布局](#building-layouts)
    - [使用组件进行布局](#layouts-using-components)
    - [使用模板继承的布局](#layouts-using-template-inheritance)
- [表单](#forms)
    - [CSRF 田野](#csrf-field)
    - [方法字段](#method-field)
    - [验证错误](#validation-errors)
- [堆栈](#stacks)
- [服务注入](#service-injection)
- [内联渲染Blade模板](#rendering-inline-blade-templates)
- [渲染Blade碎片](#rendering-blade-fragments)
- [延长Blade](#extending-blade)
    - [自定义回声处理函数](#custom-echo-handlers)
    - [自定义 If 语句](#custom-if-statements)

<a name="introduction"></a>
## 简介

Blade是Laravel中包含的简单但功能强大的模板引擎。与某些PHP模板引擎不同，Blade并不限制您在模板中使用纯PHP代码。事实上，所有Blade模板都被编译成简单的PHP代码并缓存，直到它们被修改，这意味着Blade为您的应用程序增加的开销基本上为零。 Blade模板文件使用`.blade.php`文件扩展名，通常存储在`resources/views`目录中。

Blade视图可以使用全局`view`助手从路由或控制器返回。当然，正如[视图](/docs/{{version}}/views)文档中提到的，可以使用`view`助手的第二个参数将数据传递到Blade视图：

```php
Route::get('/', function () {
    return view('greeting', ['name' => 'Finn']);
});
```

<a name="supercharging-blade-with-livewire"></a>
### 增压Blade 有Livewire

想要将您的Blade模板提升到一个新的水平并轻松构建动态界面吗？参见[Laravel Livewire](https://livewire.laravel.com)。 Livewire允许您编写Blade个具有动态功能的组件，这些功能通常只能通过 React、Svelte 或 Vue 等前端框架实现，从而提供了一种构建现代反应式前端的好方法，而无需复杂性、客户端渲染或许多 JavaScript 框架的构建步骤。

<a name="displaying-data"></a>
## 显示数据

您可以通过将变量括在花括号中来显示传递到Blade视图的数据。例如，给定以下路由：

```php
Route::get('/', function () {
    return view('welcome', ['name' => 'Samantha']);
});
```

您可以像这样显示`name`变量的内容：

```blade
Hello, {{ $name }}.
```

> [!NOTE]
> Blade的`{{ }}`的echo语句会通过PHP的`htmlspecialchars`函数自动发送，防止XSS攻击。

您不限于显示传递给视图的变量的内容。您还可以回显任何PHP函数的结果。事实上，您可以将任何您想要的PHP代码放入Bladeecho语句中：

```blade
The current UNIX timestamp is {{ time() }}.
```

<a name="html-entity-encoding"></a>
### HTML 实体编码

默认情况下，Blade（和Laravel `e`函数）将对 HTML 实体进行双重编码。如果您想禁用双重编码，请从`AppServiceProvider`的`boot`方法中调用`Blade::withoutDoubleEncoding`方法：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Blade;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Blade::withoutDoubleEncoding();
    }
}
```

<a name="displaying-unescaped-data"></a>
#### 显示未转义的数据

默认情况下，Blade `{{ }}`语句会通过PHP的`htmlspecialchars`函数自动发送，以防止XSS攻击。如果您不希望数据被转义，可以使用以下语法：

```blade
Hello, {!! $name !!}.
```

或者，您可以将字符串包装在`Illuminate\Support\HtmlString`的实例中。即使使用`{{ }}`语句显示，Blade也不会转义这些实例：

```php
use Illuminate\Support\HtmlString;

$name = new HtmlString('<strong>Taylor</strong>');
```

```blade
Hello, {{ $name }}.
```

> [!WARNING]
> 回显应用程序用户提供的内容时要非常小心。在显示用户提供的数据时，您通常应该使用转义的双大括号语法来防止 XSS 攻击。

<a name="blade-and-javascript-frameworks"></a>
### Blade和JavaScript框架

由于许多 JavaScript 框架也使用“大括号”来指示给定的表达式应该显示在浏览器中，因此您可以使用`@`符号来通知Blade渲染引擎表达式应该保持不变。例如：

```blade
<h1>Laravel</h1>

Hello, @{{ name }}.
```

本例中`@`符号将被Blade去掉；然而，`{{ name }}`表达式将不会受到Blade引擎的影响，从而允许它由您的 JavaScript 框架呈现。

`@`符号也可用于转义Blade指令：

```blade
{{-- Blade template --}}
@@if()

<!-- HTML output -->
@if()
```

<a name="rendering-json"></a>
#### 渲染 JSON

有时，您可能会将数组传递到视图，意图将其呈现为 JSON，以便初始化 JavaScript 变量。例如：

```blade
<script>
    var app = <?php echo json_encode($array); ?>;
</script>
```

不过，您也可以使用`Illuminate\Support\Js::from`方法来代替手动调用`json_encode`。 `from`方法接受与PHP的`json_encode`函数相同的参数；但是，它将确保生成的 JSON 已正确转义以包含在 HTML 引号中。 `from`方法将返回一个字符串`JSON.parse`JavaScript语句，该语句将给定的对象或数组转换为有效的JavaScript对象：

```blade
<script>
    var app = {{ Illuminate\Support\Js::from($array) }};
</script>
```

最新版本的Laravel应用程序框架包括一个`Js`门面，它可以在您的Blade模板中方便地访问此功能：

```blade
<script>
    var app = {{ Js::from($array) }};
</script>
```

> [!WARNING]
> 您应该只使用`Js::from`方法将现有变量呈现为 JSON。 Blade模板基于正则表达式，尝试将复杂表达式传递给指令可能会导致意外失败。

<a name="the-at-verbatim-directive"></a>
#### `@verbatim`指令

如果您在模板的大部分内容中显示 JavaScript 变量，您可以将 HTML 包装在`@verbatim`指令中，这样您就不必在每个Bladeecho 语句前添加`@`符号：

```blade
@verbatim
    <div class="container">
        Hello, {{ name }}.
    </div>
@endverbatim
```

<a name="blade-directives"></a>
## Blade 指令

除了模板继承和显示数据之外，Blade还为常见的PHP控制结构提供了方便的快捷方式，例如条件语句和循环。这些快捷方式提供了一种非常干净、简洁的方式来使用PHP控制结构，同时也保持对PHP对应结构的熟悉。

<a name="if-statements"></a>
### 如果语句

您可以使用`@if`、`@elseif`、`@else`和`@endif`指令构造`if`语句。这些指令的功能与其对应的PHP相同：

```blade
@if (count($records) === 1)
    I have one record!
@elseif (count($records) > 1)
    I have multiple records!
@else
    I don't have any records!
@endif
```

为了方便起见，Blade还提供了`@unless`指令：

```blade
@unless (Auth::check())
    You are not signed in.
@endunless
```

除了已经讨论过的条件指令之外，`@isset`和`@empty`指令可以用作它们各自PHP功能的便捷快捷方式：

```blade
@isset($records)
    // $records is defined and is not null...
@endisset

@empty($records)
    // $records is "empty"...
@endempty
```

<a name="authentication-directives"></a>
#### 认证指令

`@auth`和`@guest`指令可用于快速判断当前用户是[经过验证的](/docs/{{version}}/authentication)还是访客：

```blade
@auth
    // The user is authenticated...
@endauth

@guest
    // The user is not authenticated...
@endguest
```

如果需要，您可以指定使用`@auth`和`@guest`指令时应检查的身份验证防护：

```blade
@auth('admin')
    // The user is authenticated...
@endauth

@guest('admin')
    // The user is not authenticated...
@endguest
```

<a name="environment-directives"></a>
#### 环境指令

您可以使用`@production`指令检查应用程序是否在生产环境中运行：

```blade
@production
    // Production specific content...
@endproduction
```

或者，您可以使用`@env`指令确定应用程序是否在特定环境中运行：

```blade
@env('staging')
    // The application is running in "staging"...
@endenv

@env(['staging', 'production'])
    // The application is running in "staging" or "production"...
@endenv
```

<a name="section-directives"></a>
#### 章节指令

您可以使用`@hasSection`指令来确定模板继承部分是否有内容：

```blade
@hasSection('navigation')
    <div class="pull-right">
        @yield('navigation')
    </div>

    <div class="clearfix"></div>
@endif
```

您可以使用`sectionMissing`指令来判断某个节是否没有内容：

```blade
@sectionMissing('navigation')
    <div class="pull-right">
        @include('default-navigation')
    </div>
@endif
```

<a name="session-directives"></a>
#### 会话指令

`@session`指令可用于确定[会话](/docs/{{version}}/session)值是否存在。如果会话值存在，则将评估`@session`和`@endsession`指令中的模板内容。在`@session`指令的内容中，您可以回显`$value`变量来显示会话值：

```blade
@session('status')
    <div class="p-4 bg-green-100">
        {{ $value }}
    </div>
@endsession
```

<a name="context-directives"></a>
#### 上下文指令

`@context`指令可用于确定[上下文](/docs/{{version}}/context)值是否存在。如果上下文值存在，则将评估`@context`和`@endcontext`指令中的模板内容。在`@context`指令的内容中，您可以回显`$value`变量来显示上下文值：

```blade
@context('canonical')
    <link href="{{ $value }}" rel="canonical">
@endcontext
```

<a name="switch-statements"></a>
### Switch 语句

Switch 语句可以使用`@switch`、`@case`、`@break`、`@default`和`@endswitch`指令构建：

```blade
@switch($i)
    @case(1)
        First case...
        @break

    @case(2)
        Second case...
        @break

    @default
        Default case...
@endswitch
```

<a name="loops"></a>
### 循环

除了条件语句之外，Blade还提供了使用PHP的循环结构的简单指令。同样，这些指令中的每一个都与其对应的PHP指令具有相同的功能：

```blade
@for ($i = 0; $i < 10; $i++)
    The current value is {{ $i }}
@endfor

@foreach ($users as $user)
    <p>This is user {{ $user->id }}</p>
@endforeach

@forelse ($users as $user)
    <li>{{ $user->name }}</li>
@empty
    <p>No users</p>
@endforelse

@while (true)
    <p>I'm looping forever.</p>
@endwhile
```

> [!NOTE]
> 在迭代`foreach`循环时，您可以使用[循环变量](#the-loop-variable)来获取有关循环的有价值的信息，例如您是否处于循环的第一次或最后一次迭代。

使用循环时，您还可以使用`@continue`和`@break`指令跳过当前迭代或结束循环：

```blade
@foreach ($users as $user)
    @if ($user->type == 1)
        @continue
    @endif

    <li>{{ $user->name }}</li>

    @if ($user->number == 5)
        @break
    @endif
@endforeach
```

您还可以在指令声明中包含继续或中断条件：

```blade
@foreach ($users as $user)
    @continue($user->type == 1)

    <li>{{ $user->name }}</li>

    @break($user->number == 5)
@endforeach
```

<a name="the-loop-variable"></a>
### 循环变量

当迭代`foreach`循环时，循环内部将有一个可用的`$loop`变量。该变量提供对一些有用信息的访问，例如当前循环索引以及这是循环的第一次还是最后一次迭代：

```blade
@foreach ($users as $user)
    @if ($loop->first)
        This is the first iteration.
    @endif

    @if ($loop->last)
        This is the last iteration.
    @endif

    <p>This is user {{ $user->id }}</p>
@endforeach
```

如果处于嵌套循环中，可以通过`parent`属性访问父循环的`$loop`变量：

```blade
@foreach ($users as $user)
    @foreach ($user->posts as $post)
        @if ($loop->parent->first)
            This is the first iteration of the parent loop.
        @endif
    @endforeach
@endforeach
```

`$loop`变量还包含各种其他有用的属性：

<div class="overflow-auto">

| 财产           | 描述                                            |
| ------------------ | ------------------------------------------------------ |
| `$loop->index`     | 当前循环迭代的索引（从 0 开始）。 |
| `$loop->iteration` | 当前循环迭代（从 1 开始）。              |
| `$loop->remaining` | 循环中剩余的迭代。                  |
| `$loop->count`     | 正在迭代的数组中的项目总数。 |
| `$loop->first`     | 这是否是循环的第一次迭代。  |
| `$loop->last`      | 这是否是循环的最后一次迭代。   |
| `$loop->even`      | 这是否是循环的偶数迭代。    |
| `$loop->odd`       | 这是否是循环中的奇数迭代。     |
| `$loop->depth`     | 当前循环的嵌套级别。                 |
| `$loop->parent`    | 当处于嵌套循环中时，父循环变量。     |

</div>

<a name="conditional-classes"></a>
### 条件类和样式

`@class`指令有条件地编译CSS类字符串。该指令接受一个类数组，其中数组键包含您要添加的一个或多个类，而值是一个布尔表达式。如果数组元素有数字键，它将始终包含在渲染的类列表中：

```blade
@php
    $isActive = false;
    $hasError = true;
@endphp

<span @class([
    'p-4',
    'font-bold' => $isActive,
    'text-gray-500' => ! $isActive,
    'bg-red' => $hasError,
])></span>

<span class="p-4 text-gray-500 bg-red"></span>
```

同样，`@style`指令可用于有条件地将内联 CSS 样式添加到 HTML 元素：

```blade
@php
    $isActive = true;
@endphp

<span @style([
    'background-color: red',
    'font-weight: bold' => $isActive,
])></span>

<span style="background-color: red; font-weight: bold;"></span>
```

<a name="additional-attributes"></a>
### 附加属性

为了方便起见，您可以使用`@checked`指令轻松指示给定的 HTML 复选框输入是否被“选中”。如果提供的条件评估为`true`，则该指令将回显`checked`：

```blade
<input
    type="checkbox"
    name="active"
    value="active"
    @checked(old('active', $user->active))
/>
```

同样，`@selected`指令可用于指示是否应“选择”给定的选择选项：

```blade
<select name="version">
    @foreach ($product->versions as $version)
        <option value="{{ $version }}" @selected(old('version') == $version)>
            {{ $version }}
        </option>
    @endforeach
</select>
```

此外，`@disabled`指令可用于指示是否应“禁用”给定元素：

```blade
<button type="submit" @disabled($errors->isNotEmpty())>Submit</button>
```

此外，`@readonly`指令可用于指示给定元素是否应该是“只读”：

```blade
<input
    type="email"
    name="email"
    value="email@laravel.com"
    @readonly($user->isNotAdmin())
/>
```

此外，`@required`指令可用于指示给定元素是否应该是“必需的”：

```blade
<input
    type="text"
    name="title"
    value="title"
    @required($user->isAdmin())
/>
```

<a name="including-subviews"></a>
### 包括子视图

> [!NOTE]
> 虽然您可以自由使用`@include`指令，但Blade [组件](#components)提供了类似的功能，并且比`@include`指令提供了一些好处，例如数据和属性绑定。

Blade的`@include`指令允许您在另一个视图中包含Blade视图。父视图可用的所有变量都将可供包含的视图使用：

```blade
<div>
    @include('shared.errors')

    <form>
        <!-- Form Contents -->
    </form>
</div>
```

即使包含的视图将继承父视图中可用的所有数据，您也可以传递应可供包含的视图使用的附加数据数组：

```blade
@include('view.name', ['status' => 'complete'])
```

如果您尝试`@include`一个不存在的视图，Laravel将抛出错误。如果你想包含一个可能存在或不存在的视图，你应该使用`@includeIf`指令：

```blade
@includeIf('view.name', ['status' => 'complete'])
```

如果您想在给定布尔表达式的计算结果为`true`或`false`时查看`@include`视图，您可以使用`@includeWhen`和`@includeUnless`指令：

```blade
@includeWhen($boolean, 'view.name', ['status' => 'complete'])

@includeUnless($boolean, 'view.name', ['status' => 'complete'])
```

要包含给定视图数组中存在的第一个视图，您可以使用`includeFirst`指令：

```blade
@includeFirst(['custom.admin', 'admin'], ['status' => 'complete'])
```

如果你想包含一个视图而不继承父视图的任何变量，你可以使用`@includeIsolated`指令。包含的视图只能访问您显式传递的变量：

```blade
@includeIsolated('view.name', ['user' => $user])
```

> [!WARNING]
> 您应该避免在Blade视图中使用`__DIR__`和`__FILE__`常量，因为它们将引用缓存的编译视图的位置。

<a name="rendering-views-for-collections"></a>
#### 集合的渲染视图

您可以将循环和包含与Blade的`@each`指令组合成一行：

```blade
@each('view.name', $jobs, 'job')
```

`@each`指令的第一个参数是要为数组或集合中的每个元素呈现的视图。第二个参数是您希望迭代的数组或集合，而第三个参数是将分配给视图中当前迭代的变量名称。因此，例如，如果您要迭代`jobs`的数组，通常您会希望将每个任务作为视图中的`job`变量进行访问。当前迭代的数组键将作为视图中的`key`变量提供。

您还可以将第四个参数传递给`@each`指令。该参数确定给定数组为空时将呈现的视图。

```blade
@each('view.name', $jobs, 'job', 'view.empty')
```

> [!WARNING]
> 通过`@each`渲染的视图不会继承父视图的变量。如果子视图需要这些变量，则应使用`@foreach`和`@include`指令。

<a name="the-once-directive"></a>
### `@once`指令

`@once`指令允许您定义模板的一部分，每个渲染周期仅评估一次。这对于使用[堆栈](#stacks)将给定的 JavaScript 片段推送到页面标题中可能很有用。例如，如果您在循环中渲染给定的[组件](#components)，您可能希望仅在第一次渲染组件时将 JavaScript 推送到标题：

```blade
@once
    @push('scripts')
        <script>
            // Your custom JavaScript...
        </script>
    @endpush
@endonce
```

由于`@once`指令经常与`@push`或`@prepend`指令结合使用，为了方便起见，可以使用`@pushOnce`和`@prependOnce`指令：

```blade
@pushOnce('scripts')
    <script>
        // Your custom JavaScript...
    </script>
@endPushOnce
```

如果您从两个单独的Blade模板推送重复内容，则应提供一个唯一标识符作为`@pushOnce`指令的第二个参数，以确保内容仅呈现一次：

```blade
<!-- pie-chart.blade.php -->
@pushOnce('scripts', 'chart.js')
    <script src="/chart.js"></script>
@endPushOnce

<!-- line-chart.blade.php -->
@pushOnce('scripts', 'chart.js')
    <script src="/chart.js"></script>
@endPushOnce
```

<a name="raw-php"></a>
### 原料PHP

在某些情况下，将PHP代码嵌入到您的视图中很有用。您可以使用Blade `@php`指令在模板中执行一段简单的PHP：

```blade
@php
    $counter = 1;
@endphp
```

或者，如果您只需要使用PHP来导入类，则可以使用`@use`指令：

```blade
@use('App\Models\Flight')
```

可以向`@use`指令提供第二个参数来为导入的类指定别名：

```blade
@use('App\Models\Flight', 'FlightModel')
```

如果同一命名空间中有多个类，则可以对这些类的导入进行分组：

```blade
@use('App\Models\{Flight, Airport}')
```

`@use`指令还支持通过在导入路径前添加`function`或`const`修饰符来导入PHP函数和常量：

```blade
@use(function App\Helpers\format_currency)
@use(const App\Constants\MAX_ATTEMPTS)
```

就像类导入一样，函数和常量也支持别名：

```blade
@use(function App\Helpers\format_currency, 'formatMoney')
@use(const App\Constants\MAX_ATTEMPTS, 'MAX_TRIES')
```

function 和 const 修饰符也支持分组导入，允许您在单个指令中从同一命名空间导入多个符号：

```blade
@use(function App\Helpers\{format_currency, format_date})
@use(const App\Constants\{MAX_ATTEMPTS, DEFAULT_TIMEOUT})
```

<a name="fonts"></a>
### 字体

当使用[LaravelVite字体优化](/docs/{{version}}/vite#working-with-fonts)时，您可以使用`@fonts`指令在应用程序布局中渲染配置的字体预加载链接和内联字体CSS：

```blade
<!doctype html>
<head>
    {{-- ... --}}

    @fonts
    @vite('resources/js/app.js')
</head>
```

`@fonts`指令渲染`vite.config.js`文件中配置的所有字体系列。该指令通常应放置在应用程序根布局的`<head>`中，位于使用这些字体的任何内容之前。

如果页面只需要一些配置的字体，您可以将一个或多个字体别名传递给指令：

```blade
{{-- Load a single font alias... --}}
@fonts('sans')

{{-- Load multiple font aliases... --}}
@fonts(['sans', 'mono'])
```

在 Vite 配置中定义字体时，使用`alias`选项配置字体别名。 `@fonts`指令调用`Vite`门面提供的`fonts`方法，也可以直接调用：

```blade
{{ Vite::fonts(['sans', 'mono']) }}
```

<a name="comments"></a>
### 注释

Blade还允许您在视图中定义注释。然而，与 HTML 注释不同，Blade注释不包含在您的应用程序返回的 HTML 中：

```blade
{{-- This comment will not be present in the rendered HTML --}}
```

<a name="components"></a>
## 组件

组件和插槽提供与部分、布局和包含类似的好处；然而，有些人可能会发现组件和插槽的心理模型更容易理解。编写组件有两种方法：基于类的组件和匿名组件。

要创建基于类的组件，可以使用`make:component` Artisan命令。为了说明如何使用组件，我们将创建一个简单的`Alert`组件。 `make:component`命令会将元件放置在`app/View/Components`目录下：

```shell
php artisan make:component Alert
```

`make:component`命令还将为组件创建一个视图模板。该视图将被放置在`resources/views/components`目录中。当为自己的应用程序编写组件时，会自动在`app/View/Components`目录和`resources/views/components`目录中发现组件，因此通常不需要进一步注册组件。

您还可以在子目录中创建组件：

```shell
php artisan make:component Forms/Input
```

上面的命令会在`app/View/Components/Forms`目录下创建`Input`组件，视图会被放置在`resources/views/components/forms`目录下。

<a name="manually-registering-package-components"></a>
#### 手动注册包组件

当为自己的应用程序编写组件时，会自动在`app/View/Components`目录和`resources/views/components`目录中发现组件。

然而，如果您正在构建一个使用Blade组件的包，您将需要手动注册您的组件类及其 HTML 标签别名。您通常应该在软件包服务提供商的`boot`方法中注册您的组件：

```php
use Illuminate\Support\Facades\Blade;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::component('package-alert', Alert::class);
}
```

一旦你的组件被注册，它就可以使用它的标签别名来呈现：

```blade
<x-package-alert/>
```

或者，您也可以使用`componentNamespace`方法按照约定自动加载组件类。例如，`Nightshade`包可能有`Calendar`和`ColorPicker`组件，它们驻留在`Nightshade\Views\Components`命名空间中：

```php
use Illuminate\Support\Facades\Blade;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::componentNamespace('Nightshade\\Views\\Components', 'nightshade');
}
```

这将允许使用`package-name::`语法通过供应商名称空间使用包组件：

```blade
<x-nightshade::calendar />
<x-nightshade::color-picker />
```

Blade将通过组件名称的 pascal 大小写自动检测链接到该组件的类。还支持使用“点”表示法的子目录。

<a name="rendering-components"></a>
### 渲染组件

要显示组件，您可以在Blade模板之一中使用Blade组件标签。 Blade组件标签以字符串`x-`开头，后跟组件类的 kebab case 名称：

```blade
<x-alert/>

<x-user-profile/>
```

如果组件类嵌套在`app/View/Components`目录较深的地方，可以使用`.`字符来表示目录嵌套。例如，如果我们假设一个组件位于`app/View/Components/Inputs/Button.php`，我们可以像这样渲染它：

```blade
<x-inputs.button/>
```

如果你想有条件地渲染你的组件，你可以在你的组件类上定义一个`shouldRender`方法。如果`shouldRender`方法返回`false`该组件将不会被渲染：

```php
use Illuminate\Support\Str;

/**
 * Whether the component should be rendered
 */
public function shouldRender(): bool
{
    return Str::length($this->message) > 0;
}
```

<a name="index-components"></a>
### 指数成分

有时组件是组件组的一部分，您可能希望将相关组件分组在一个目录中。例如，想象一个具有以下类结构的“卡片”组件：

```text
App\View\Components\Card\Card
App\View\Components\Card\Header
App\View\Components\Card\Body
```

由于根`Card`组件嵌套在`Card`目录中，您可能认为需要通过`<x-card.card>`渲染该组件。然而，当组件的文件名与组件的目录名称匹配时，Laravel会自动假设该组件是“根”组件，并允许您渲染组件而无需重复目录名称：

```blade
<x-card>
    <x-card.header>...</x-card.header>
    <x-card.body>...</x-card.body>
</x-card>
```

<a name="passing-data-to-components"></a>
### 将数据传递给组件

您可以使用 HTML 属性将数据传递到Blade个组件。可以使用简单的 HTML 属性字符串将硬编码的原始值传递给组件。 PHP表达式和变量应该通过使用`:`字符作为前缀的属性传递给组件：

```blade
<x-alert type="error" :message="$message"/>
```

您应该在其类构造函数中定义组件的所有数据属性。组件上的所有公共属性将自动可供组件的视图使用。不需要从组件的`render`方法向视图传递数据：

```php
<?php

namespace App\View\Components;

use Illuminate\View\Component;
use Illuminate\View\View;

class Alert extends Component
{
    /**
     * Create the component instance.
     */
    public function __construct(
        public string $type,
        public string $message,
    ) {}

    /**
     * Get the view / contents that represent the component.
     */
    public function render(): View
    {
        return view('components.alert');
    }
}
```

渲染组件时，您可以通过按名称回显变量来显示组件公共变量的内容：

```blade
<div class="alert alert-{{ $type }}">
    {{ $message }}
</div>
```

<a name="casing"></a>
#### 套管

组件构造函数参数应使用`camelCase`指定，而在 HTML 属性中引用参数名称时应使用`kebab-case`。例如，给定以下组件构造函数：

```php
/**
 * Create the component instance.
 */
public function __construct(
    public string $alertType,
) {}
```

可以向组件提供`$alertType`参数，如下所示：

```blade
<x-alert alert-type="danger" />
```

<a name="short-attribute-syntax"></a>
#### 短属性语法

将属性传递给组件时，您还可以使用“短属性”语法。这通常很方便，因为属性名称经常与其对应的变量名称匹配：

```blade
{{-- Short attribute syntax... --}}
<x-profile :$userId :$name />

{{-- Is equivalent to... --}}
<x-profile :user-id="$userId" :name="$name" />
```

<a name="escaping-attribute-rendering"></a>
#### 转义属性渲染

由于一些 JavaScript 框架（例如 Alpine.js）也使用冒号前缀的属性，因此您可以使用双冒号（`::`）前缀来告知Blade该属性不是PHP表达式。例如，给定以下组件：

```blade
<x-button ::class="{ danger: isDeleting }">
    Submit
</x-button>
```

下面的HTML将由Blade渲染：

```blade
<button :class="{ danger: isDeleting }">
    Submit
</button>
```

<a name="component-methods"></a>
#### 组件方法

除了组件模板可用的公共变量之外，还可以调用组件上的任何公共方法。例如，想象一个具有`isSelected`方法的组件：

```php
/**
 * Determine if the given option is the currently selected option.
 */
public function isSelected(string $option): bool
{
    return $option === $this->selected;
}
```

您可以通过调用与方法名称匹配的变量来从组件模板执行此方法：

```blade
<option {{ $isSelected($value) ? 'selected' : '' }} value="{{ $value }}">
    {{ $label }}
</option>
```

<a name="additional-dependencies"></a>
#### 附加依赖项

如果你的组件需要Laravel的[服务容器](/docs/{{version}}/container)的依赖，你可以将它们列在组件的任何数据属性之前，它们将被容器自动注入：

```php
use App\Services\AlertCreator;

/**
 * Create the component instance.
 */
public function __construct(
    public AlertCreator $creator,
    public string $type,
    public string $message,
) {}
```

<a name="hiding-attributes-and-methods"></a>
#### 隐藏属性/方法

如果你想阻止某些公共方法或属性作为变量公开给你的组件模板，你可以将它们添加到组件上的`$except`数组属性中：

```php
<?php

namespace App\View\Components;

use Illuminate\View\Component;

class Alert extends Component
{
    /**
     * The properties / methods that should not be exposed to the component template.
     *
     * @var array
     */
    protected $except = ['type'];

    /**
     * Create the component instance.
     */
    public function __construct(
        public string $type,
    ) {}
}
```

<a name="component-attributes"></a>
### 组件属性

我们已经研究了如何将数据属性传递给组件；然而，有时您可能需要指定额外的 HTML 属性，例如`class`，这些属性不是组件运行所需数据的一部分。通常，您希望将这些附加属性向下传递到组件模板的根元素。例如，假设我们想要渲染一个`alert`组件，如下所示：

```blade
<x-alert type="error" :message="$message" class="mt-4"/>
```

所有不属于组件构造函数的属性都会自动添加到组件的“属性包”中。该属性包通过`$attributes`变量自动提供给组件。所有属性都可以通过回显此变量在组件内呈现：

```blade
<div {{ $attributes }}>
    <!-- Component content -->
</div>
```

> [!WARNING]
> 目前不支持在组件标签内使用诸如`@env`之类的指令。例如`<x-alert :live="@env('production')"/>`将不会被编译。

<a name="default-merged-attributes"></a>
#### 默认/合并属性

有时您可能需要指定属性的默认值或将附加值合并到组件的某些属性中。为此，您可以使用属性包的`merge`方法。此方法对于定义一组应始终应用于组件的默认 CSS 类特别有用：

```blade
<div {{ $attributes->merge(['class' => 'alert alert-'.$type]) }}>
    {{ $message }}
</div>
```

如果我们假设该组件的使用方式如下：

```blade
<x-alert type="error" :message="$message" class="mb-4"/>
```

组件的最终渲染 HTML 将如下所示：

```blade
<div class="alert alert-error mb-4">
    <!-- Contents of the $message variable -->
</div>
```

<a name="conditionally-merge-classes"></a>
#### 有条件地合并类

有时，如果给定条件为`true`，您可能希望合并类。您可以通过`class`方法来完成此操作，该方法接受一个类数组，其中数组键包含您想要添加的一个或多个类，而值是一个布尔表达式。如果数组元素有数字键，它将始终包含在渲染的类列表中：

```blade
<div {{ $attributes->class(['p-4', 'bg-red' => $hasError]) }}>
    {{ $message }}
</div>
```

如果需要将其他属性合并到组件上，可以将`merge`方法链接到`class`方法上：

```blade
<button {{ $attributes->class(['p-4'])->merge(['type' => 'button']) }}>
    {{ $slot }}
</button>
```

> [!NOTE]
> 如果您需要有条件地编译其他不应接收合并属性的 HTML 元素上的类，则可以使用[@class指令](#conditional-classes)。

<a name="non-class-attribute-merging"></a>
#### 非类属性合并

当合并非`class`属性的属性时，提供给`merge`方法的值将被视为该属性的“默认”值。然而，与`class`属性不同的是，这些属性不会与注入的属性值合并。相反，它们将被覆盖。例如，`button`组件的实现可能如下所示：

```blade
<button {{ $attributes->merge(['type' => 'button']) }}>
    {{ $slot }}
</button>
```

要渲染自定义的`type`按钮组件，可以在消费组件时指定。如果没有指定类型，则使用`button`类型：

```blade
<x-button type="submit">
    Submit
</x-button>
```

本例中`button`组件的渲染 HTML 为：

```blade
<button type="submit">
    Submit
</button>
```

如果您希望`class`以外的属性将其默认值和注入值连接在一起，可以使用`prepends`方法。在此示例中，`data-controller`属性将始终以`profile-controller`开头，任何附加注入的`data-controller`值将放置在此默认值之后：

```blade
<div {{ $attributes->merge(['data-controller' => $attributes->prepends('profile-controller')]) }}>
    {{ $slot }}
</div>
```

<a name="filtering-attributes"></a>
#### 检索和过滤属性

您可以使用`filter`方法过滤属性。此方法接受一个闭包，如果您希望保留属性包中的属性，则应返回`true`：

```blade
{{ $attributes->filter(fn (string $value, string $key) => $key == 'foo') }}
```

为了方便起见，您可以使用`whereStartsWith`方法来检索键以给定字符串开头的所有属性：

```blade
{{ $attributes->whereStartsWith('wire:model') }}
```

相反，`whereDoesntStartWith`方法可用于排除所有键以给定字符串开头的属性：

```blade
{{ $attributes->whereDoesntStartWith('wire:model') }}
```

使用`first`方法，可以渲染给定属性包中的第一个属性：

```blade
{{ $attributes->whereStartsWith('wire:model')->first() }}
```

如果你想检查组件上是否存在某个属性，可以使用`has`方法。此方法接受属性名称作为其唯一参数，并返回一个布尔值，指示该属性是否存在：

```blade
@if ($attributes->has('class'))
    <div>Class attribute is present</div>
@endif
```

如果将数组传递给`has`方法，该方法将确定组件上是否存在所有给定属性：

```blade
@if ($attributes->has(['name', 'class']))
    <div>All of the attributes are present</div>
@endif
```

`hasAny`方法可用于确定组件上是否存在任何给定属性：

```blade
@if ($attributes->hasAny(['href', ':href', 'v-bind:href']))
    <div>One of the attributes is present</div>
@endif
```

您可以使用`get`方法检索特定属性的值：

```blade
{{ $attributes->get('class') }}
```

`only`方法可用于仅检索具有给定键的属性：

```blade
{{ $attributes->only(['class']) }}
```

`except`方法可用于检索除具有给定键的属性之外的所有属性：

```blade
{{ $attributes->except(['class']) }}
```

<a name="reserved-keywords"></a>
### 保留关键字

默认情况下，一些关键字保留给Blade内部使用，以便渲染组件。以下关键字不能定义为组件内的公共属性或方法名称：

<div class="content-list" markdown="1">

- `data`
- `render`
- `resolve`
- `resolveView`
- `shouldRender`
- `view`
- `withAttributes`
- `withName`

</div>

<a name="slots"></a>
### 老虎机

您经常需要通过“槽”将附加内容传递给您的组件。组件槽通过回显`$slot`变量来渲染。为了探索这个概念，我们假设`alert`组件具有以下标记：

```blade
<!-- /resources/views/components/alert.blade.php -->

<div class="alert alert-danger">
    {{ $slot }}
</div>
```

我们可以通过向组件中注入内容来将内容传递给`slot`：

```blade
<x-alert>
    <strong>Whoops!</strong> Something went wrong!
</x-alert>
```

有时，组件可能需要在组件内的不同位置呈现多个不同的槽。让我们修改警报组件以允许注入“标题”槽：

```blade
<!-- /resources/views/components/alert.blade.php -->

<span class="alert-title">{{ $title }}</span>

<div class="alert alert-danger">
    {{ $slot }}
</div>
```

您可以使用`x-slot`标签定义命名槽的内容。任何不在显式`x-slot`标签内的内容都会被传递到`$slot`变量中的组件：

```xml
<x-alert>
    <x-slot:title>
        Server Error
    </x-slot>

    <strong>Whoops!</strong> Something went wrong!
</x-alert>
```

您可以调用槽位的`isEmpty`方法来判断该槽位是否包含内容：

```blade
<span class="alert-title">{{ $title }}</span>

<div class="alert alert-danger">
    @if ($slot->isEmpty())
        This is default content if the slot is empty.
    @else
        {{ $slot }}
    @endif
</div>
```

此外，`hasActualContent`方法可用于确定该槽是否包含任何非 HTML 注释的“实际”内容：

```blade
@if ($slot->hasActualContent())
    The scope has non-comment content.
@endif
```

<a name="scoped-slots"></a>
#### 范围插槽

如果您使用过 Vue 等 JavaScript 框架，您可能会熟悉“作用域插槽”，它允许您从插槽内的组件访问数据或方法。您可以通过在组件上定义公共方法或属性并通过`$component`变量访问插槽中的组件，在Laravel中实现类似的行为。在这个例子中，我们假设`x-alert`组件在其组件类上定义了一个公共`formatAlert`方法：

```blade
<x-alert>
    <x-slot:title>
        {{ $component->formatAlert('Server Error') }}
    </x-slot>

    <strong>Whoops!</strong> Something went wrong!
</x-alert>
```

<a name="slot-attributes"></a>
#### 插槽属性

与Blade组件一样，您可以将额外的[属性](#component-attributes)分配给插槽，例如CSS类名称：

```xml
<x-card class="shadow-sm">
    <x-slot:heading class="font-bold">
        Heading
    </x-slot>

    Content

    <x-slot:footer class="text-sm">
        Footer
    </x-slot>
</x-card>
```

要与槽属性交互，您可以访问槽变量的`attributes`属性。有关如何与属性交互的更多信息，请查阅[组件属性](#component-attributes)上的文档：

```blade
@props([
    'heading',
    'footer',
])

<div {{ $attributes->class(['border']) }}>
    <h1 {{ $heading->attributes->class(['text-lg']) }}>
        {{ $heading }}
    </h1>

    {{ $slot }}

    <footer {{ $footer->attributes->class(['text-gray-700']) }}>
        {{ $footer }}
    </footer>
</div>
```

<a name="inline-component-views"></a>
### 内联组件视图

对于非常小的组件，管理组件类和组件的视图模板可能会感觉很麻烦。因此，您可以通过将组件的标记包装在`Illuminate\View\RawTemplate`实例中，直接从`render`方法返回组件的标记：

```php
use Illuminate\View\RawTemplate;

/**
 * Get the view / contents that represent the component.
 */
public function render(): RawTemplate
{
    return new RawTemplate(<<<'blade'
        <div class="alert alert-danger">
            {{ $slot }}
        </div>
    blade);
}
```

> [!WARNING]
> `RawTemplate`被编译并执行为Blade，因此注入的内容可以允许远程代码执行。切勿从不受信任的数据构建模板。相反，将数据传递给组件并使用Blade的转义`{{ }}`语法显示它。

<a name="generating-inline-view-components"></a>
#### 生成内联视图组件

要创建渲染内联视图的组件，可以在执行`make:component`命令时使用`inline`选项：

```shell
php artisan make:component Alert --inline
```

<a name="using-attributes-slots-within-component-class"></a>
#### 访问内联视图中的属性和槽

如果您需要类的`render`方法中的组件名称、属性或插槽，您可以返回一个闭包。该闭包接收一个`$data`数组作为其唯一参数：

```php
use Closure;
use Illuminate\View\RawTemplate;

/**
 * Get the view / contents that represent the component.
 */
public function render(): Closure
{
    return function (array $data) {
        // $data['componentName'];
        // $data['attributes'];
        // $data['slot'];

        if ($data['slot']->isEmpty()) {
            return new RawTemplate('<div {{ $attributes }}>No content provided.</div>');
        }

        return new RawTemplate('<div {{ $attributes }}>{{ $slot }}</div>');
    };
}
```

`componentName`等于`x-`前缀后的 HTML 标记中使用的名称。所以`<x-alert />`的`componentName`将是`alert`。 `attributes`元素将包含 HTML 标记上存在的所有属性。 `slot`元素是一个`Illuminate\View\ComponentSlot`实例，包含组件槽的内容。

闭包应该返回视图的名称或`RawTemplate`实例。

> [!WARNING]
> `$data`数组中的元素应被视为不可信，因为它们包含传递给组件的属性和槽内容。切勿将它们嵌入到闭包返回的模板中，因为这样做可能会允许远程代码执行。

<a name="dynamic-components"></a>
### 动态组件

有时您可能需要渲染一个组件，但直到运行时才知道应该渲染哪个组件。在这种情况下，你可以使用Laravel内置的`dynamic-component`组件来根据运行时值或变量来渲染组件：

```blade
// $componentName = "secondary-button";

<x-dynamic-component :component="$componentName" class="mt-4" />
```

<a name="manually-registering-components"></a>
### 手动注册组件

> [!NOTE]
> 以下有关手动注册组件的文档主要适用于那些正在编写包含视图组件的Laravel个包的人。如果您不编写包，则组件文档的这一部分可能与您无关。

当为自己的应用程序编写组件时，会自动在`app/View/Components`目录和`resources/views/components`目录中发现组件。

然而，如果您正在构建一个使用Blade组件的包或将组件放置在非常规目录中，则需要手动注册您的组件类及其 HTML 标签别名，以便Laravel知道在哪里可以找到该组件。您通常应该在软件包服务提供商的`boot`方法中注册您的组件：

```php
use Illuminate\Support\Facades\Blade;
use VendorPackage\View\Components\AlertComponent;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::component('package-alert', AlertComponent::class);
}
```

一旦你的组件被注册，它就可以使用它的标签别名来呈现：

```blade
<x-package-alert/>
```

#### 自动加载包组件

或者，您也可以使用`componentNamespace`方法按照约定自动加载组件类。例如，`Nightshade`包可能有`Calendar`和`ColorPicker`组件，它们驻留在`Nightshade\Views\Components`命名空间中：

```php
use Illuminate\Support\Facades\Blade;

/**
 * Bootstrap your package's services.
 */
public function boot(): void
{
    Blade::componentNamespace('Nightshade\\Views\\Components', 'nightshade');
}
```

这将允许使用`package-name::`语法通过供应商名称空间使用包组件：

```blade
<x-nightshade::calendar />
<x-nightshade::color-picker />
```

Blade将通过组件名称的 pascal 大小写自动检测链接到该组件的类。还支持使用“点”表示法的子目录。

<a name="anonymous-components"></a>
## 匿名组件

与内联组件类似，匿名组件提供了一种通过单个文件管理组件的机制。然而，匿名组件使用单个视图文件并且没有关联的类。要定义匿名组件，只需在`resources/views/components`目录下放置Blade模板即可。例如，假设您在`resources/views/components/alert.blade.php`定义了一个组件，您可以简单地像这样渲染它：

```blade
<x-alert/>
```

您可以使用`.`字符来指示组件是否嵌套在`components`目录的较深处。例如，假设组件定义在`resources/views/components/inputs/button.blade.php`，你可以像这样渲染它：

```blade
<x-inputs.button/>
```

要通过Artisan创建匿名组件，可以在调用`make:component`命令时使用`--view`标志：

```shell
php artisan make:component forms.input --view
```

上面的命令会在`resources/views/components/forms/input.blade.php`处创建一个Blade文件，可以通过`<x-forms.input />`渲染为组件。

<a name="anonymous-index-components"></a>
### 匿名指数成分

有时，当一个组件由许多Blade个模板组成时，您可能希望将给定组件的模板分组到一个目录中。例如，想象一个具有以下目录结构的“accordion”组件：

```text
/resources/views/components/accordion.blade.php
/resources/views/components/accordion/item.blade.php
```

此目录结构允许您渲染折叠组件及其项目，如下所示：

```blade
<x-accordion>
    <x-accordion.item>
        ...
    </x-accordion.item>
</x-accordion>
```

然而，为了通过`x-accordion`渲染手风琴组件，我们被迫将“index”手风琴组件模板放置在`resources/views/components`目录中，而不是将其与其他手风琴相关模板嵌套在`accordion`目录中。

值得庆幸的是，Blade允许您在组件目录本身中放置与组件目录名称匹配的文件。当此模板存在时，即使它嵌套在目录中，也可以将其呈现为组件的“根”元素。所以，我们可以继续使用上例中给出的相同的Blade语法；但是，我们将像这样调整目录结构：

```text
/resources/views/components/accordion/accordion.blade.php
/resources/views/components/accordion/item.blade.php
```

<a name="data-properties-attributes"></a>
### 数据属性/属性

由于匿名组件没有任何关联的类，您可能想知道如何区分哪些数据应该作为变量传递给组件，哪些属性应该放在组件的[属性包](#component-attributes)中。

您可以使用组件Blade模板顶部的`@props`指令指定哪些属性应被视为数据变量。组件上的所有其他属性都可以通过组件的属性包获得。如果你想给数据变量一个默认值，你可以指定变量的名称作为数组键，默认值作为数组值：

```blade
<!-- /resources/views/components/alert.blade.php -->

@props(['type' => 'info', 'message'])

<div {{ $attributes->merge(['class' => 'alert alert-'.$type]) }}>
    {{ $message }}
</div>
```

给定上面的组件定义，我们可以像这样渲染组件：

```blade
<x-alert type="error" :message="$message" class="mb-4"/>
```

<a name="accessing-parent-data"></a>
### 访问父数据

有时您可能希望从子组件内的父组件访问数据。在这些情况下，您可以使用`@aware`指令。例如，假设我们正在构建一个复杂的菜单组件，由父项`<x-menu>`和子项`<x-menu.item>`组成：

```blade
<x-menu color="purple">
    <x-menu.item>...</x-menu.item>
    <x-menu.item>...</x-menu.item>
</x-menu>
```

`<x-menu>`组件可能有如下的实现：

```blade
<!-- /resources/views/components/menu/index.blade.php -->

@props(['color' => 'gray'])

<ul {{ $attributes->merge(['class' => 'bg-'.$color.'-200']) }}>
    {{ $slot }}
</ul>
```

由于`color`属性仅传递给父级（`<x-menu>`），因此它在`<x-menu.item>`内不可用。然而，如果我们使用`@aware`指令，我们也可以使其在`<x-menu.item>`内可用：

```blade
<!-- /resources/views/components/menu/item.blade.php -->

@aware(['color' => 'gray'])

<li {{ $attributes->merge(['class' => 'text-'.$color.'-800']) }}>
    {{ $slot }}
</li>
```

> [!WARNING]
> `@aware`指令无法访问未通过 HTML 属性显式传递给父组件的父数据。未显式传递给父组件的默认`@props`值无法被`@aware`指令访问。

<a name="anonymous-component-paths"></a>
### 匿名组件路径

如前所述，匿名组件通常是通过在`resources/views/components`目录中放置Blade模板来定义的。然而，除了默认路径之外，您有时可能还想向Laravel注册其他匿名组件路径。

`anonymousComponentPath`方法接受匿名组件位置的“路径”作为其第一个参数，并接受组件应放置在其下的可选“命名空间”作为其第二个参数。通常，应从应用程序之一的[服务提供商](/docs/{{version}}/providers)的`boot`方法调用此方法：

```php
/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Blade::anonymousComponentPath(__DIR__.'/../components');
}
```

当组件路径注册时没有指定前缀（如上例所示）时，它们也可能在您的Blade组件中渲染而没有相应的前缀。例如，如果上面注册的路径中存在`panel.blade.php`组件，那么它可能会被渲染成这样：

```blade
<x-panel />
```

前缀“命名空间”可以作为`anonymousComponentPath`方法的第二个参数提供：

```php
Blade::anonymousComponentPath(__DIR__.'/../components', 'dashboard');
```

当提供前缀时，在渲染组件时，可以通过将组件的名称空间作为组件名称的前缀来渲染该“名称空间”内的组件：

```blade
<x-dashboard::panel />
```

<a name="building-layouts"></a>
## 建筑布局

<a name="layouts-using-components"></a>
### 使用组件进行布局

大多数 Web 应用程序在各个页面上都保持相同的总体布局。如果我们必须在创建的每个视图中重复整个布局 HTML，那么维护我们的应用程序将非常麻烦且困难。值得庆幸的是，将此布局定义为单个[Blade组件](#components)然后在我们的应用程序中使用它很方便。

<a name="defining-the-layout-component"></a>
#### 定义布局组件

例如，假设我们正在构建一个“待办事项”列表应用程序。我们可以定义一个如下所示的`layout`组件：

```blade
<!-- resources/views/components/layout.blade.php -->

<html>
    <head>
        <title>{{ $title ?? 'Todo Manager' }}</title>
    </head>
    <body>
        <h1>Todos</h1>
        <hr/>
        {{ $slot }}
    </body>
</html>
```

<a name="applying-the-layout-component"></a>
#### 应用布局组件

一旦定义了`layout`组件，我们就可以创建一个使用该组件的Blade视图。在此示例中，我们将定义一个显示任务列表的简单视图：

```blade
<!-- resources/views/tasks.blade.php -->

<x-layout>
    @foreach ($tasks as $task)
        <div>{{ $task }}</div>
    @endforeach
</x-layout>
```

请记住，注入组件的内容将提供给`layout`组件中默认的`$slot`变量。您可能已经注意到，我们的`layout`也尊重`$title`槽（如果提供）；否则，将显示默认标题。我们可以使用[组件文档](#components)中讨论的标准槽语法从任务列表视图中注入自定义标题：

```blade
<!-- resources/views/tasks.blade.php -->

<x-layout>
    <x-slot:title>
        Custom Title
    </x-slot>

    @foreach ($tasks as $task)
        <div>{{ $task }}</div>
    @endforeach
</x-layout>
```

现在我们已经定义了布局和任务列表视图，我们只需要从路由返回`task`视图：

```php
use App\Models\Task;

Route::get('/tasks', function () {
    return view('tasks', ['tasks' => Task::all()]);
});
```

<a name="layouts-using-template-inheritance"></a>
### 使用模板继承的布局

<a name="defining-a-layout"></a>
#### 定义布局

布局也可以通过“模板继承”创建。这是在引入[组件](#components)之前构建应用程序的主要方式。

首先，让我们看一个简单的示例。首先，我们将检查页面布局。由于大多数 Web 应用程序在各个页面上都保持相同的总体布局，因此将此布局定义为单个Blade视图很方便：

```blade
<!-- resources/views/layouts/app.blade.php -->

<html>
    <head>
        <title>App Name - @yield('title')</title>
    </head>
    <body>
        @section('sidebar')
            This is the master sidebar.
        @show

        <div class="container">
            @yield('content')
        </div>
    </body>
</html>
```

正如您所看到的，该文件包含典型的 HTML 标记。但是，请注意`@section`和`@yield`指令。 `@section`指令，顾名思义，定义一段内容，而`@yield`指令用于显示给定部分的内容。

现在我们已经为应用程序定义了布局，让我们定义一个继承该布局的子页面。

<a name="extending-a-layout"></a>
#### 扩展布局

定义子视图时，使用`@extends` Blade指令来指定子视图应该“继承”哪种布局。扩展Blade布局的视图可以使用`@section`指令将内容注入到布局的部分中。请记住，如上例所示，这些部分的内容将使用`@yield`显示在布局中：

```blade
<!-- resources/views/child.blade.php -->

@extends('layouts.app')

@section('title', 'Page Title')

@section('sidebar')
    @@parent

    <p>This is appended to the master sidebar.</p>
@endsection

@section('content')
    <p>This is my body content.</p>
@endsection
```

在此示例中，`sidebar`部分利用`@@parent`指令将内容附加（而不是覆盖）到布局的侧边栏。当视图渲染时，`@@parent`指令将被布局的内容替换。

> [!NOTE]
> 与前面的示例相反，此`sidebar`部分以`@endsection`而不是`@show`结尾。 `@endsection`指令将仅定义一个部分，而`@show`将定义并**立即生成**该部分。

`@yield`指令还接受默认值作为其第二个参数。如果生成的部分未定义，则将呈现该值：

```blade
@yield('content', 'Default content')
```

<a name="forms"></a>
## 表单

<a name="csrf-field"></a>
### CSRF 田野

每当您在应用程序中定义 HTML 表单时，都应该在表单中包含一个隐藏的CSRF标记字段，以便[CSRF保护](/docs/{{version}}/csrf)中间件可以验证请求。您可以使用`@csrf` Blade指令来生成token字段：

```blade
<form method="POST" action="/profile">
    @csrf

    ...
</form>
```

<a name="method-field"></a>
### 方法字段

由于 HTML 表单无法发出`PUT`、`PATCH`或`DELETE`请求，因此您需要添加一个隐藏的`_method`字段来欺骗这些 HTTP 动词。 `@method` Blade指令可以为你创建这个字段：

```blade
<form action="/foo/bar" method="POST">
    @method('PUT')

    ...
</form>
```

<a name="validation-errors"></a>
### 验证错误

`@error`指令可用于快速检查给定属性是否存在[验证错误消息](/docs/{{version}}/validation#quick-displaying-the-validation-errors)。在`@error`指令中，您可以回显`$message`变量来显示错误消息：

```blade
<!-- /resources/views/post/create.blade.php -->

<label for="title">Post Title</label>

<input
    id="title"
    type="text"
    class="@error('title') is-invalid @enderror"
/>

@error('title')
    <div class="alert alert-danger">{{ $message }}</div>
@enderror
```

由于`@error`指令编译为“if”语句，因此当属性没有错误时，您可以使用`@else`指令来渲染内容：

```blade
<!-- /resources/views/auth.blade.php -->

<label for="email">Email address</label>

<input
    id="email"
    type="email"
    class="@error('email') is-invalid @else is-valid @enderror"
/>
```

您可以将[特定错误包的名称](/docs/{{version}}/validation#named-error-bags)作为第二个参数传递给`@error`指令，以检索包含多个表单的页面上的验证错误消息：

```blade
<!-- /resources/views/auth.blade.php -->

<label for="email">Email address</label>

<input
    id="email"
    type="email"
    class="@error('email', 'login') is-invalid @enderror"
/>

@error('email', 'login')
    <div class="alert alert-danger">{{ $message }}</div>
@enderror
```

<a name="stacks"></a>
## 堆栈

Blade允许您推送到命名堆栈，这些堆栈可以在另一个视图或布局中的其他位置渲染。这对于指定子视图所需的任何 JavaScript 库特别有用：

```blade
@push('scripts')
    <script src="/example.js"></script>
@endpush
```

如果您想在给定布尔表达式的计算结果为`true`时将内容设为`@push`，则可以使用`@pushIf`指令：

```blade
@pushIf($shouldPush, 'scripts')
    <script src="/example.js"></script>
@endPushIf
```

您可以根据需要多次压入堆栈。要渲染完整的堆栈内容，请将堆栈名称传递给`@stack`指令：

```blade
<head>
    <!-- Head Contents -->

    @stack('scripts')
</head>
```

`@stack`指令渲染到达那一刻已经推送的内容。之后推送的内容，例如来自同一布局组件中`@stack`指令下方渲染的组件，将不被包含。如果需要从此类组件推送，请将`@stack`指令放在它们后面，例如放在`<body>`标签的末尾。

如果你想将内容添加到堆栈的开头，你应该使用`@prepend`指令：

```blade
@push('scripts')
    This will be second...
@endpush

// Later...

@prepend('scripts')
    This will be first...
@endprepend
```

`@hasstack`指令可用于判断堆栈是否为空：

```blade
@hasstack('list')
    <ul>
        @stack('list')
    </ul>
@endif
```

<a name="service-injection"></a>
## 服务注入

`@inject`指令可用于从Laravel [服务容器](/docs/{{version}}/container)检索服务。传递给`@inject`的第一个参数是将服务放入的变量的名称，而第二个参数是您要解析的服务的类或接口名称：

```blade
@inject('metrics', 'App\Services\MetricsService')

<div>
    Monthly Revenue: {{ $metrics->monthlyRevenue() }}.
</div>
```

<a name="rendering-inline-blade-templates"></a>
## 内联渲染Blade模板

有时您可能需要将原始的Blade模板字符串转换为有效的 HTML。您可以使用`Blade`门面提供的`render`方法来完成此操作。 `render`方法接受Blade模板字符串和一个可选的数据数组以提供给模板：

```php
use Illuminate\Support\Facades\Blade;

return Blade::render('Hello, {{ $name }}', ['name' => 'Julian Bashir']);
```

Laravel通过将内联Blade模板写入`storage/framework/views`目录来渲染它们。如果您希望Laravel在渲染Blade模板后删除这些临时文件，您可以向该方法提供`deleteCachedView`参数：

```php
return Blade::render(
    'Hello, {{ $name }}',
    ['name' => 'Julian Bashir'],
    deleteCachedView: true
);
```

> [!WARNING]
> 传递给`render`方法的模板字符串被编译并执行为Blade，因此注入的内容可以允许远程代码执行。切勿从不受信任的数据构建模板。相反，使用方法的第二个参数传递数据，并使用Blade的转义`{{ }}`语法显示它。

<a name="rendering-blade-fragments"></a>
## 渲染Blade碎片

当使用[涡轮](https://turbo.hotwired.dev/)和[HTMX](https://htmx.org/)等前端框架时，您有时可能只需要在 HTTP 响应中返回Blade模板的一部分。 Blade“片段”可以让你做到这一点。首先，将Blade模板的一部分放在`@fragment`和`@endfragment`指令中：

```blade
@fragment('user-list')
    <ul>
        @foreach ($users as $user)
            <li>{{ $user->name }}</li>
        @endforeach
    </ul>
@endfragment
```

然后，在渲染使用该模板的视图时，您可以调用`fragment`方法来指定仅指定的片段应包含在传出的HTTP响应中：

```php
return view('dashboard', ['users' => $users])->fragment('user-list');
```

`fragmentIf`方法允许您根据给定条件有条件地返回视图的片段。否则，将返回整个视图：

```php
return view('dashboard', ['users' => $users])
    ->fragmentIf($request->hasHeader('HX-Request'), 'user-list');
```

`fragments`和`fragmentsIf`方法允许您在响应中返回多个视图片段。这些片段将连接在一起：

```php
view('dashboard', ['users' => $users])
    ->fragments(['user-list', 'comment-list']);

view('dashboard', ['users' => $users])
    ->fragmentsIf(
        $request->hasHeader('HX-Request'),
        ['user-list', 'comment-list']
    );
```

<a name="extending-blade"></a>
## 延长Blade

Blade允许您使用`directive`方法定义自己的自定义指令。当Blade编译器遇到自定义指令时，它将使用指令包含的表达式调用提供的回调。

以下示例创建一个`@datetime($var)`指令，用于格式化给定的`$var`，它应该是`DateTime`的实例：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Blade;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Register any application services.
     */
    public function register(): void
    {
        // ...
    }

    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Blade::directive('datetime', function (string $expression) {
            return "<?php echo ($expression)->format('m/d/Y H:i'); ?>";
        });
    }
}
```

正如您所看到的，我们将把`format`方法链接到传递到指令中的任何表达式上。所以，在这个例子中，该指令生成的最终PHP将是：

```php
<?php echo ($var)->format('m/d/Y H:i'); ?>
```

> [!WARNING]
> 更新Blade指令的逻辑后，您将需要删除所有缓存的Blade视图。可以使用`view:clear` Artisan命令删除缓存的Blade视图。

<a name="custom-echo-handlers"></a>
### 自定义回声处理函数

如果你尝试使用Blade来“回显”一个对象，该对象的`__toString`方法将被调用。 [__toString](https://www.php.net/manual/en/language.oop5.magic.php#object.tostring)方法是PHP内置的“魔法方法”之一。然而，有时您可能无法控制给定类的`__toString`方法，例如当您正在交互的类属于第三方库时。

在这些情况下，Blade允许您为该特定类型的对象注册自定义回显处理函数。为此，您应该调用Blade的`stringable`方法。 `stringable`方法接受闭包。这个闭包应该类型提示它负责渲染的对象的类型。通常，应该在应用程序的`AppServiceProvider`类的`boot`方法中调用`stringable`方法：

```php
use Illuminate\Support\Facades\Blade;
use Money\Money;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Blade::stringable(function (Money $money) {
        return $money->formatTo('en_GB');
    });
}
```

一旦定义了自定义回显处理函数，您可以简单地回显Blade模板中的对象：

```blade
Cost: {{ $money }}
```

<a name="custom-if-statements"></a>
### 自定义 If 语句

在定义简单的自定义条件语句时，对自定义指令进行编程有时比所需的更为复杂。因此，Blade提供了`Blade::if`方法，允许您使用闭包快速定义自定义条件指令。例如，让我们定义一个自定义条件来检查应用程序配置的默认“磁盘”。我们可以用`AppServiceProvider`的`boot`方法来做到这一点：

```php
use Illuminate\Support\Facades\Blade;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Blade::if('disk', function (string $value) {
        return config('filesystems.default') === $value;
    });
}
```

定义自定义条件后，您可以在模板中使用它：

```blade
@disk('local')
    <!-- The application is using the local disk... -->
@elsedisk('s3')
    <!-- The application is using the s3 disk... -->
@else
    <!-- The application is using some other disk... -->
@enddisk

@unlessdisk('local')
    <!-- The application is not using the local disk... -->
@enddisk
```
