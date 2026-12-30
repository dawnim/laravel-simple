# 模板

- [简介](#introduction)
- [显示数据](#displaying-data)
    - [转义](#escaping)
    - [缺失数据](#missing-data)
    - [将数据传递给脚本](#passing-data-to-scripts)
    - [原始块](#raw-blocks)
    - [注释](#comments)
- [表达式](#expressions)
    - [值、字段和项目](#values-fields-and-items)
    - [运算符](#operators)
- [控制结构](#control-structures)
    - [if 条件语句](#if-statements)
    - [检查值](#checking-values)
    - [循环](#loops)
    - [循环变量](#the-loop-variable)
    - [设置变量](#setting-variables)
- [布局](#layouts)
    - [包括视图](#including-views)
- [使用宏定义组件](#components-with-macros)
    - [组件属性](#component-attributes)
- [Laravel 的帮手](#laravels-helpers)
    - [Vite资源](#assets-with-vite)
    - [网址](#urls)
    - [页面元数据](#head-metadata)
    - [表单与 CSRF](#forms-and-csrf)
    - [验证错误和旧输入](#validation-errors-and-old-input)
    - [会话数据](#session-data)
- [过滤器](#filters)
    - [可用过滤器](#available-filters)
    - [自定义过滤器和函数](#custom-filters-and-functions)
- [函数](#functions)
- [空白控制](#whitespace-control)
- [调试模板](#debugging-templates)

<a name="introduction"></a>
## 简介

Laravel 的[视图](views.md)使用[Jinja](https://jinja.palletsprojects.com)模板语法，由[MiniJinja](https://docs.rs/minijinja)渲染。模板支持表达式、条件、循环、可复用布局、过滤器和宏组件，方便组织 HTML。

> [!NOTE]
> 要了解视图文件的存在位置以及处理函数如何将数据传递给它们，请查看[视图指南](views.md)。如需完整的模板语言参考，请查看[MiniJinja 的语法文档](https://docs.rs/minijinja/latest/minijinja/syntax/index.html)。

<a name="displaying-data"></a>
## 显示数据

要输出传递到视图的数据，请将变量名称括在双花括号中。例如，如果处理函数返回`view("welcome", data! { name => "Samantha" })`，您的模板可能会显示`name`，如下所示：

```html
<h1>Hello, {{ name }}</h1>
```

任何[表达](#expressions)都可以在大括号内工作，包括由[过滤器](#filters)转换的值：

```html
Hello, {{ name|upper }}. You have {{ orders|length }} orders.
```

每个视图还可以访问`app_name`和`app_url`，由`APP_NAME`和`APP_URL`填充。如果您的处理函数传递其自己的`app_name`或`app_url`值，则该值将覆盖默认值。

<a name="escaping"></a>
### 转义

每个带有`{{ ... }}`的值输出都会自动进行 HTML 转义，因此包含`<script>`标签的用户输入将呈现为纯文本而不是执行。 `None`不输出任何内容，布尔值输出为`true`或`false`（例如`aria-expanded="{{ open }}"`）。

要输出可信 HTML 而不转义，请应用`safe`过滤器：

```html
<article>{{ post.body_html|safe }}</article>
```

> [!WARNING]
> 仅在您信任的 HTML 上使用`safe`，因为未转义的用户输入可以将脚本注入您的页面。当您的处理函数构建可信 HTML 时，最好使用[`with_html`](views.md#passing-markup)传递它。

以调试表示形式列出并映射输出，例如`["a", "b"]`。要将列表格式化为可读文本，请将其与`join`过滤器连接：`{{ tags|join(", ") }}`。

<a name="missing-data"></a>
### 缺失数据

引用或循环未传递到视图的变量会失败并出现错误，而不是呈现空字符串。要检查是否提供了变量，请使用`is defined`：

```html
{% if user is defined %}
    Hello, {{ user.name }}
{% else %}
    Hello, guest
{% endif %}
```

因为`is defined`按照定义对待`None`，所以当值可能缺失或`None`时写`{% if user is defined and user is not none %}`。普通的`{% if user %}`也可以，但对于空字符串、零和空列表，它的计算结果也为`false`。

要为缺失变量提供后备值，请使用`default`过滤器：

```html
<title>{{ title|default(app_name) }}</title>
```

<a name="passing-data-to-scripts"></a>
### 将数据传递给脚本

有时，客户端 JavaScript 需要来自处理函数的数据，例如图表的数据点。使用`js`过滤器在`<script>`标签和引用的HTML属性（例如Alpine的`x-data`）内安全地序列化值。始终引用属性：

```html
<div x-data="{ points: {{ points|js }} }"></div>

<script>
    const points = {{ points|js }};
</script>
```

> [!WARNING]
> 切勿在双引号 HTML 属性内使用`tojson`。由于`tojson`不会转义双引号，因此用户数据可能会超出该属性。使用`js`，或将`tojson`用单引号括起来，例如`data-points='{{ points|tojson }}'`。

<a name="raw-blocks"></a>
### 原始块

一些前端库也使用`{{ ... }}`语法。为了防止 MiniJinja 解析该标记，请将其包装在`raw`块中，以便不受影响地输出：

```html
{% raw %}
    <div>Hello, {{ name }}.</div>
{% endraw %}
```

<a name="comments"></a>
### 注释

模板注释被删除并且永远不会出现在渲染的 HTML 中：

```html
{# This comment won't be in the page. #}
```

<a name="expressions"></a>
## 表达式

<a name="values-fields-and-items"></a>
### 值、字段和项目

字符串接受单引号或双引号，列表和映射使用类似 JSON 的语法：

```html
{{ "Hello" }} {{ 'world' }} {{ 42 }} {{ 3.14 }} {{ true }} {{ none }}

{% set colors = ["red", "green"] %}
{% set sizes = {"small": 12, "large": 18} %}
```

当键不是有效标识符时，使用点表示法或方括号表示法访问字段。按索引访问列表项（负索引从末尾计数）和具有范围的切片列表：

```html
{{ user.name }}
{{ user["first-name"] }}
{{ orders[0].number }}
{{ orders[-1].number }}
{{ items[1:3]|join(", ") }}
```

<a name="operators"></a>
### 运算符

| 运算符 | 含义 |
| --- | --- |
| `+` `-` `*` `/` `%` | 算术：`10 / 4`等于`2.5`。 |
| `//` `**` | 楼层除法与取幂：`7 // 2`等于`3`，`2 ** 3`等于`8`。 |
| `==` `!=` `<` `<=` `>` `>=` | 比较。 |
| `and` `or` `not` | 布尔逻辑。 |
| `in` | 列表、字符串或映射中的成员资格：`"admin" in roles`。 |
| `~` | 字符串连接：`"Order #" ~ order.id`。 |
| `x if condition else y` | 内联条件：`{{ "Active" if user.active else "Inactive" }}`。 |
| `x is test` | 一个[价值测试](#checking-values)，比如`count is odd`。 |
| `x\|filter` | 一个[过滤器](#filters)，比如`name\|upper`。 |

<a name="control-structures"></a>
## 控制结构

<a name="if-statements"></a>
### if 条件语句

使用`if`、`elif`和`else`块有条件地渲染标记：

```html
{% if orders|length == 1 %}
    You have one order.
{% elif orders %}
    You have {{ orders|length }} orders.
{% else %}
    You haven't ordered anything yet.
{% endif %}
```

用`not`来否定条件，如`{% if not user.verified %}`。

<a name="checking-values"></a>
### 检查值

要测试条件中的值，例如检查数字是否为奇数，请在测试名称后写入`is`（或`is not`）：

```html
{% if user is defined %} ... {% endif %}
{% if loop.index is divisibleby(3) %}<hr>{% endif %}
{% if name is not none %} ... {% endif %}
```

完整列表请查看[MiniJinja的测试参考](https://docs.rs/minijinja/latest/minijinja/tests/index.html)。这些是最常见的测试：

| 测试 | 当值通过时 |
| --- | --- |
| `defined`, `undefined` | 是否传递给视图。 |
| `none` | 是`None`。 |
| `true`, `false`, `boolean` | 是`true`、`false`或者布尔值。 |
| `odd`, `even`, `divisibleby(n)` | 是奇数、偶数或`n`的倍数。 |
| `number`, `integer`, `float`, `string` | 有那种类型。 |
| `sequence`, `mapping`, `iterable` | 是列表、映射或任何可迭代的集合。 |
| `startingwith(text)`, `endingwith(text)` | 是以给定文本开头或结尾的字符串。 |
| `in(list)` | 出现在列表中（相当于`in`运算符）。 |
| `eq`, `ne`, `lt`, `le`, `gt`, `ge` | 比较`==`、`!=`、`<`、`<=`、`>`、`>=`，在`selectattr`里面有用。 |
| `safe` | 已标记为受信任的 HTML。 |

<a name="loops"></a>
### 循环

使用`for`迭代列表。当列表为空时，呈现可选的`else`分支：

```html
<ul>
    {% for user in users %}
        <li>{{ user.name }}</li>
    {% else %}
        <li>No users.</li>
    {% endfor %}
</ul>
```

要一起迭代映射的键和值，请应用`items`过滤器：

```html
{% for name, score in scores|items %}
    {{ name }}: {{ score }}
{% endfor %}
```

您可以使用`if`过滤内联循环，使用`{% continue %}`跳过迭代，或者使用`{% break %}`提前停止：

```html
{% for user in users if user.active %}
    {% if loop.index > 10 %}{% break %}{% endif %}

    <li>{{ user.name }}</li>
{% endfor %}
```

<a name="the-loop-variable"></a>
### 循环变量

在任何`for`循环内，`loop`变量公开有关当前迭代的信息：

| 财产 | 描述 |
| --- | --- |
| `loop.index` | 当前迭代，从 1 开始。 |
| `loop.index0` | 当前索引，从 0 开始。 |
| `loop.revindex`, `loop.revindex0` | 剩余迭代，倒数到 1 或 0。 |
| `loop.first`, `loop.last` | 这是第一次还是最后一次迭代。 |
| `loop.length` | 循环中的项目总数。 |
| `loop.previtem`, `loop.nextitem` | 上一个和下一个项目（边界处未定义）。 |
| `loop.cycle(..)` | 循环遍历其参数，例如`loop.cycle("odd", "even")`。 |
| `loop.changed(..)` | 自上次迭代以来其参数是否发生变化，对于组标题有用。 |

<a name="setting-variables"></a>
### 设置变量

使用`set`给模板内的局部变量赋值：

```html
{% set total = orders|map(attribute="total")|sum %}
```

块形式将渲染的标记捕获到变量中：

```html
{% set greeting %}Welcome back, {{ user.name }}!{% endset %}
```

使用`with`将变量范围限制为单个块：

```html
{% with heading = "Users", count = users|length %}
    <h2>{{ heading }} ({{ count }})</h2>
{% endwith %}
```

循环内分配的变量不会在迭代中持续存在。要在循环迭代中累积一个值，请将其存储在`namespace`上：

```html
{% set totals = namespace(paid=0) %}

{% for order in orders if order.paid %}
    {% set totals.paid = totals.paid + order.total %}
{% endfor %}

Paid: {{ totals.paid }}
```

<a name="layouts"></a>
## 布局

应用程序中的大多数页面共享相同的外部结构，例如页眉、导航栏和页脚。在布局模板中定义一次共享结构，并用`block`标签标记可替换部分：

```html
<!-- resources/views/layouts/app.html -->

<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        <title>{% block title %}{% endblock %} - {{ app_name }}</title>
        {{ vite("resources/css/app.css") }}
    </head>
    <body>
        {% block sidebar %}
            <nav><a href="/users">Users</a></nav>
        {% endblock %}

        {% block content %}{% endblock %}
    </body>
</html>
```

子视图用`extends`扩展布局并覆盖它们需要的块：

```html
<!-- resources/views/users/index.html -->

{% extends "layouts.app" %}

{% block title %}Users{% endblock %}

{% block content %}
    <ul>
        {% for user in users %}
            <li>{{ user.name }}</li>
        {% endfor %}
    </ul>
{% endblock %}
```

子视图不覆盖的任何块都会保留布局的默认内容（例如上面的`sidebar`）。要保留布局的内容并附加到其上，请在子块内调用`{{ super() }}`：

```html
{% block sidebar %}
    {{ super() }}

    <p>Filter users by role.</p>
{% endblock %}
```

布局可以扩展其他布局，并且任何命名块都可以单独呈现为[片段](views.md#rendering-fragments)。

<a name="including-views"></a>
### 引入视图

要将一个模板嵌入到另一个模板中，请使用`include`。包含的模板继承当前模板的所有变量：

```html
{% include "partials.nav" %}
```

要将附加作用域变量传递给包含的视图，请将其包装在`with`中：

```html
{% with heading = "Users" %}
    {% include "partials.header" %}
{% endwith %}
```

如果文件不存在，要静默跳过包含，请添加`ignore missing`，如`{% include "partials.promo" ignore missing %}`。

<a name="components-with-macros"></a>
## 使用宏定义组件

当您在多个页面中重复使用小型 UI 元素（例如按钮或卡片）时，请将它们定义为宏。宏的工作方式类似于返回标记的函数，接受带有可选默认值的位置或关键字参数，并且可以存在于共享模板中：

```html
<!-- resources/views/components.html -->

{% macro button(label, type="button", variant="primary") %}
    <button type="{{ type }}" class="button button-{{ variant }}">{{ label }}</button>
{% endmacro %}

{% macro card(title) %}
    <section class="card">
        <h2>{{ title }}</h2>
        {{ caller() }}
    </section>
{% endmacro %}
```

将宏导入到任何需要它们的模板中：

```html
{% import "components" as ui %}

{{ ui.button("Save", type="submit") }}

{% call ui.card("Orders") %}
    <p>{{ orders|length }} this week</p>
{% endcall %}
```

`call`块将内部标记传递给宏，宏将其呈现在`{{ caller() }}`出现的位置。要按名称导入特定宏而无需命名空间，请使用`{% from "components" import button, card %}`。

<a name="component-attributes"></a>
### 组件属性

可重用组件通常需要接受任意 HTML 属性，例如额外的类或`data-*`属性。接受它们作为`attrs={}`贴图并用`attributes(..)`渲染它们。

调用`merge`设置组件的默认属性：`class`和`style`值与调用者的值合并，而任何其他调用者提供的属性将覆盖其默认值：

```html
<!-- resources/views/components/button.html -->

{% macro button(variant="primary", attrs={}) -%}
    <button {{ attributes(attrs).merge(
        type="button",
        class=[
            "btn",
            {"btn-primary": variant == "primary", "btn-ghost": variant == "ghost"}
        ]
    ) }}>
        {{ caller() }}
    </button>
{%- endmacro %}
```

```html
{% from "components.button" import button %}

{% call button(variant="ghost", attrs={
    "class": "mr-2",
    "type": "submit",
    "data-order": order.id,
    "disabled": not order.can_ship,
}) %}
    Ship order
{% endcall %}
```

```html
<button type="submit" class="btn btn-ghost mr-2" data-order="42" disabled>
    Ship order
</button>
```

`attributes`自动转义字符串和数字。布尔值`true`呈现一个裸属性，例如`disabled`，而`false`、`none`或缺失值则省略该属性。 `class`接受列表和条件映射，例如`["btn", {"active": is_active}]`。

对于名称不是有效标识符的默认属性（例如`aria-label`），将映射作为第一个参数传递给`merge`：`.merge({"aria-label": label}, class="icon")`。属性还提供了这些方法：

| 方法 | 描述 |
| --- | --- |
| `only(..)`, `except(..)` | 仅保留指定属性，或排除它们：`attributes(attrs).except("id")`。 |
| `has(name)` | 返回该属性是否存在。 |
| `get(name)` | 返回属性的值，即`none`。 |

包装另一个组件的组件可以合并其自己的默认值并转发属性：

```html
{% macro icon_button(icon, attrs={}) -%}
    {% call button(attrs=attributes(attrs).merge({"aria-label": icon}, class="icon-button")) %}
        <i class="icon-{{ icon }}"></i>
    {% endcall %}
{%- endmacro %}
```

<a name="laravels-helpers"></a>
## Laravel 辅助函数

每个模板都包含内置的 Laravel 辅助函数，用于加载资源、生成 URL、渲染页面元数据、保护表单和读取会话数据。

<a name="assets-with-vite"></a>
### Vite资源

`vite`函数为[Vite](https://vite.dev)入口点呈现脚本和样式表标签。 `npm run dev`运行时，标签指向Vite的开发服务器进行热重载；否则，它们会指向您的生产版本`npm run build`：

```html
<head>
    {{ vite("resources/css/app.css") }}
</head>
```

每个入口点必须列在`vite.config.ts`内的`input`中。新应用程序列表`resources/js/app.tsx`（为Inertia页导入`resources/css/app.css`），因此如果直接在服务器渲染布局中加载它，请将`resources/css/app.css`添加到`input`。对于 React 入口点，请在`{{ vite(...) }}`之前包含`{{ vite_react_refresh() }}`。

当 Vite 的开发服务器在调试模式下运行时，当您的Rust应用程序使用新代码重新启动时，浏览器也会自动重新加载。

<a name="content-security-policy-nonces"></a>
#### 内容安全策略随机数

严格的`Content-Security-Policy`标头会阻止内联脚本和不携带每个请求随机数的外部脚本。要为每个请求生成一个随机数，请编写一个创建随机令牌的[中间件](middleware.md)，将其注册到`view::use_csp_nonce`，并允许在响应的`Content-Security-Policy`标头中使用相同的随机数：

```rust
use laravel::http::{Next, Request, Response, middleware};
use laravel::view;

#[middleware]
pub async fn csp_headers(request: Request, next: Next) -> Response {
    let nonce = laravel::str::random(32);

    view::use_csp_nonce(&nonce);

    let response = next.run(request).await;

    response.with_header(
        "content-security-policy",
        format!("script-src 'nonce-{nonce}' 'strict-dynamic'; style-src 'nonce-{nonce}'"),
    )
}
```

设置后，`vite(...)`和`vite_react_refresh()`发出的每个`<script>`和`<link>`标签都包含`nonce="..."`。对于模板中的内联脚本，例如在页面绘制之前应用访问者主题，请调用`csp_nonce()`：

```html
<script nonce="{{ csp_nonce() }}">
    // Runs only when the nonce matches the response header...
</script>
```

在处理函数或中间件中，`view::csp_nonce()`返回与`Option<String>`相同的随机数。

<a name="subresource-integrity"></a>
#### 子资源完整性

[子资源完整性](https://developer.mozilla.org/en-US/docs/Web/Security/Subresource_Integrity)让浏览器验证每个脚本和样式表是否与您的构建生成的文件完全匹配。 Vite 的默认清单省略了完整性哈希，因此安装`vite-plugin-manifest-sri`以包含它们：

```shell
npm install --save-dev vite-plugin-manifest-sri
```

将插件添加到你的`vite.config.ts`：

```ts
import manifestSRI from 'vite-plugin-manifest-sri';

export default defineConfig({
    plugins: [
        // ...
        manifestSRI(),
    ],
});
```

在下一个`npm run build`之后，`vite(...)`发出的每个标签都带有其文件的`integrity`属性，例如`<script type="module" src="/build/assets/app-4f2a.js" integrity="sha384-..."></script>`。当 Vite 的开发服务器运行时，Laravel 省略了`integrity`，因为文件会随着保存而改变。

<a name="urls"></a>
### 网址

`url`函数为应用程序中的路径生成绝对 URL：

```html
<a href="{{ url("/about") }}">About us</a>
```

`route`函数通过命名`route:list`打印的处理函数路径来为您的路由之一生成 URL。后面的段就足够了，例如`posts::show`对应`app::http::handlers::posts::show`：

```html
<a href="{{ route("posts::show", post) }}">{{ post.title }}</a>
```

位置参数按顺序填充路由`{placeholders}`，匹配[`laravel::url::route`](urls.md#route-parameters)。传递映射或模型会用其`id`或占位符中命名的列（例如`{post:slug}`中的`slug`）填充占位符。关键字参数按名称填充占位符或附加到查询字符串：

```html
{{ route("posts::index") }}                  {# http://localhost/posts #}
{{ route("posts::show", post) }}             {# http://localhost/posts/1 #}
{{ route("comments::show", post, comment) }} {# http://localhost/posts/1/comments/2 #}
{{ route("posts::index", page=2) }}          {# http://localhost/posts?page=2 #}
```

如果多个处理函数以您提供的路径结尾，则渲染将失败并显示错误，列出匹配项，以便您可以包含更多模块路径。

要链接到[包](packages.md#assets)发送的资源，请调用`vendor_asset`，例如`{{ vendor_asset("inspire", "inspire.css") }}`。

> [!WARNING]
> 由于Rust编译器不会检查模板字符串，因此重命名处理函数或模块会破坏任何为其命名的模板。编写 HTTP 测试来呈现视图以尽早捕获损坏的路由名称。

<a name="head-metadata"></a>
### 页面元数据

`head`函数渲染页面的标题、描述、规范链接和其他[页面元数据](head.md)：

```html
<head>
    <meta charset="utf-8">
    {{ head() }}
</head>
```

处理函数在返回视图之前使用`head::merge`自定义页面的元数据。

<a name="forms-and-csrf"></a>
### 表单与 CSRF

发布到`web`组中的路由的表单必须包含会话的[CSRF 令牌](csrf.md)。在表单内调用`csrf_field()`来渲染隐藏的`_token`输入：

```html
<form method="POST" action="/profile">
    {{ csrf_field() }}

    <!-- ... -->
</form>
```

调用`csrf_token()`输出原始CSRF令牌字符串，供 JavaScript 客户端发送`X-CSRF-TOKEN`标头。要了解有关从 JavaScript 发送CSRF令牌的更多信息，请查看CSRF保护指南中的[JavaScript 和Inertia](csrf.md#javascript-and-inertia)部分。

由于 HTML 表单仅支持`GET`和`POST`，因此使用[模拟表单请求方法](routing.md#form-method-spoofing)为`PUT`、`PATCH`和`DELETE`路由包含隐藏的`_method`字段：

```html
<form method="POST" action="{{ route("posts::destroy", post) }}">
    {{ csrf_field() }}
    <input type="hidden" name="_method" value="DELETE">

    <button type="submit">Delete post</button>
</form>
```

<a name="validation-errors-and-old-input"></a>
### 验证错误和旧输入

当表单失败[验证](validation.md#validating-in-a-handler)时，Laravel 会重定向回来，并使验证错误和旧输入可供视图使用。调用`error(..)`显示字段的第一条错误消息（当字段没有错误时它不返回任何内容，因此它也适用于`if`检查），并调用`old(..)`重新填充用户输入的内容（回退到第二个参数）：

```html
<input
    name="email"
    value="{{ old("email", user.email) }}"
    class="{{ "invalid" if error("email") }}"
>

{% if error("email") %}
    <p class="error">{{ error("email") }}</p>
{% endif %}
```

嵌套字段使用“点”表示法，例如`error("address.city")`和`old("address.city")`。 `old`从不返回密码字段。

每个视图还会收到一个`errors`映射，其中包含每个字段的所有消息。将其用于错误摘要 (`{% if errors %}`) 或列出字段中的每个错误 (`{% for message in errors.email %}`)。在[包含多种表单的页面](validation.md#pages-with-several-forms)上，通过表单名称读取其错误：`error("email", form="login")`。

<a name="session-data"></a>
### 会话数据

`session`函数从[会话](session.md)读取一个按键，例如闪烁的状态横幅，如果该按键不存在则返回`none`：

```html
{% if session("status") %}
    <div class="alert">{{ session("status") }}</div>
{% endif %}
```

`csrf_token()`、`csrf_field()`和`session(..)`需要会话，并且仅在为`web`组中的路由渲染的视图中工作。

<a name="filters"></a>
## 过滤器

使用`|`运算符过滤变换值。它们接受可选参数并从左到右链接：

```html
{{ name|title }}
{{ tags|join(", ") }}
{{ users|selectattr("active")|map(attribute="email")|join(", ") }}
```

<a name="available-filters"></a>
### 可用过滤器

这些是您最常使用的过滤器。完整列表请查看[MiniJinja 的过滤器参考](https://docs.rs/minijinja/latest/minijinja/filters/index.html)。

| 字符串 | 描述 |
| --- | --- |
| `upper`, `lower` | 将文本转换为大写或小写。 |
| `title`, `capitalize` | 将每个单词大写，或仅将第一个单词大写。 |
| `trim` | 去除两端的空白。 |
| `replace(from, to)` | 替换出现的文本。 |
| `split(separator)`, `lines` | 按分隔符或按行将字符串拆分为列表。 |
| `format(..)` | 填充`%s`占位符：`"%s of %s"\|format(page, pages)`。 |
| `urlencode` | 对 URL 查询字符串的文本进行百分比编码。 |

| 列表 | 描述 |
| --- | --- |
| `length`, `count` | 返回项目数（也适用于字符串和映射）。 |
| `join(separator)` | 将项目连接成单个字符串。 |
| `first`, `last` | 返回第一个或最后一个项目。 |
| `min`, `max`, `sum` | 返回最小值、最大值或总值。 |
| `sort`, `reverse`, `unique` | 对项目进行排序、反转或删除重复项（`sort(attribute="name")`按字段排序）。 |
| `map(attribute=..)` | 从每个项目中提取字段（`users\|map(attribute="email")`），或应用过滤器（`map("upper")`）。 |
| `select(test)`, `reject(test)` | 保留或删除与测试匹配的项目：`numbers\|select("odd")`。 |
| `selectattr(field)`, `rejectattr(field)` | 保留或丢弃字段为真或通过测试的项目：`users\|selectattr("role", "eq", "admin")`。 |
| `groupby(field)` | 按字段将项目分组为具有`grouper`和`list`的对象。 |
| `batch(size)`, `slice(count)` | 将列表拆分为固定大小的行或给定数量的列。 |

| 数字 | 描述 |
| --- | --- |
| `round(precision)` | 四舍五入到小数点后位数：`price\|round(2)`。 |
| `abs` | 返回绝对值。 |
| `int`, `float` | 转换为整数或浮点数。 |

| 日期 | 描述 |
| --- | --- |
| `date(format)` | 使用[strftime 语法](https://docs.rs/jiff/latest/jiff/fmt/strtime/)格式化 UTC 日期：`created_at\|date`呈现`October 5, 2026`，`created_at\|date("%b %-d, %H:%M")`呈现`Oct 5, 14:30`。通过`tz="America/Chicago"`进入另一个时区。 |
| `for_humans` | 格式化相对时间，如`3 minutes ago`或`in 2 hours`，从[`laravel::now()`](time.md#the-current-time)开始测量。 |
| `compact_for_humans` | 缩写相对时间的单位：`{{ post.created_at\|compact_for_humans }}`表示`3m ago`而不是`3 minutes ago`。 |

这些过滤器接受模型序列化的 ISO 日期和时间戳字符串，例如`2026-10-05T14:30:00Z`和`2026-10-05`。

| 映射 | 描述 |
| --- | --- |
| `items` | 返回用于循环迭代的键值对。 |
| `dictsort` | 返回按键排序的键值对。 |

| 其他 | 描述 |
| --- | --- |
| `default(value)`, `d(value)` | 当变量未定义时返回后备。 |
| `safe` | 将值标记为受信任的 HTML，这样它就不会被转义。 |
| `escape`, `e` | 立即转义值。 |
| `js` | 将值安全地编码为[脚本和引用的属性](#passing-data-to-scripts)。 |
| `tojson` | 将值序列化为 JSON。 |
| `pprint` | 漂亮地打印一个值以进行调试。 |

<a name="custom-filters-and-functions"></a>
### 自定义过滤器和函数

当内置过滤器不能满足您的需要时，请使用`views.minijinja(...)`在`src/app.rs`中的`with_views`内注册您自己的过滤器。每个过滤器或函数都是一个常规的Rust函数或闭包：

```rust
use laravel::prelude::*;

Application::configure()
    .with_views(|views, _| {
        views.minijinja(|environment| {
            environment.add_filter("money", |cents: i64| {
                format!("${}.{:02}", cents / 100, cents % 100)
            });

            environment.add_function("year", || laravel::now().year());
        });
    })
```

```html
{{ order.total|money }} &copy; {{ year() }}
```

包可以通过在其[服务提供商的](packages.md#service-providers)`register`方法中调用`app.views().minijinja(...)`来注册自定义过滤器和函数。 Laravel 在`laravel::view::minijinja`处重新导出`Value`等类型的 MiniJinja，[`minijinja-contrib`](https://docs.rs/minijinja-contrib)箱提供了`truncate`和`wordcount`等附加过滤器。

<a name="functions"></a>
## 函数

除了[功能开关](feature-flags.md#sharing-features-with-pages)的[Laravel 辅助函数](#laravels-helpers)和`feature(..)`之外，MiniJinja 还提供以下内置函数：

| 功能 | 描述 |
| --- | --- |
| `range(stop)`, `range(start, stop, step)` | 生成一个数字序列：`{% for i in range(1, 6) %}`。 |
| `dict(..)` | 从关键字参数构建映射：`dict(size="large", color="red")`。 |
| `namespace(..)` | 为[更新循环内的值](#setting-variables)创建一个可变对象。 |
| `debug()` | 输出[调试模板](#debugging-templates)范围内的所有变量。 |

<a name="whitespace-control"></a>
## 空白控制

在标签的分隔符内添加`-`会去除该侧周围的空白（包括换行符）：

```html
<ul>
    {%- for item in items %}
    <li>{{ item }}</li>
    {%- endfor %}
</ul>
```

<a name="debugging-templates"></a>
## 调试模板

无法呈现的模板（例如引用拼写错误的变量的模板）会产生服务器错误。在[调试模式](errors.md#debug-mode)中，错误页面突出显示模板的文件、行和周围源。

要检查模板中当前可用的每个变量，请输出`debug()`：

```html
<pre>{{ debug() }}</pre>
```
