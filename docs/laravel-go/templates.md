# 模板

- [简介](#introduction)
- [显示数据](#displaying-data)
    - [转义](#escaping)
    - [缺失数据](#missing-data)
    - [将数据传递给脚本](#passing-data-to-scripts)
    - [文字大括号](#literal-braces)
    - [注释](#comments)
- [表达式](#expressions)
    - [值、字段和项目](#values-fields-and-items)
    - [运算符](#operators)
- [控制结构](#control-structures)
    - [if 条件语句](#if-statements)
    - [检查值](#checking-values)
    - [循环](#loops)
    - [循环索引](#the-loop-index)
    - [设置变量](#setting-variables)
- [布局](#layouts)
    - [包括视图](#including-views)
- [组件](#components)
    - [组件属性](#component-attributes)
- [Laravel 的帮手](#laravels-helpers)
    - [Vite资源](#assets-with-vite)
    - [网址](#urls)
    - [页面元数据](#head-metadata)
    - [表单与 CSRF](#forms-and-csrf)
    - [验证错误和旧输入](#validation-errors-and-old-input)
    - [用户和能力](#users-and-abilities)
    - [功能标志](#feature-flags)
    - [会话数据](#session-data)
- [设置值的格式](#formatting-values)
    - [使用列表](#working-with-lists)
    - [自定义函数](#functions-of-your-own)
- [空白控制](#whitespace-control)
- [调试模板](#debugging-templates)

<a name="introduction"></a>
## 简介

多数页面都需要动态 HTML。例如，订单页列出当前用户的订单，注册表单显示上次提交的错误，不同页面还共用页眉和页脚。Laravel 的[视图](views.md)基于 Go 的[`html/template`](https://pkg.go.dev/html/template)包编写，支持条件、循环、布局和组件，并会根据值出现的位置进行转义。Laravel 还为常见页面操作提供辅助函数，例如生成路由链接、保护表单和加载静态资源。

> [!NOTE]
> 要了解视图文件的存在位置以及处理函数如何将数据传递给它们，请查看[视图指南](views.md)。如需完整的模板语言参考，请查看[`text/template`](https://pkg.go.dev/text/template)包的文档，其语法与`html/template`相同。

<a name="displaying-data"></a>
## 显示数据

要显示传递到视图的数据，请将其括在双花括号中。视图从其处理函数接收一个值，视图调用`.`，而`.Title`读取该值的`Title`字段。例如，如果处理函数返回`web.View("posts.show", post)`，您的模板可能会显示如下帖子：

```html
<!-- resources/views/posts/show.html -->

<article>
    <h1>{{.Title}}</h1>
    <p>{{.Votes}} votes</p>
</article>
```

任何[表达](#expressions)都可以在大括号内工作，包括传递给[格式化功能](#formatting-values)的值：

```html
Hello, {{.User.Name | upper}}. You have {{len .Orders}} orders.
```

您还可以在 HTML 属性内显示值，例如图像的 URL 或其替代文本。像在纯 HTML 中一样引用属性的值：

```html
<img src="{{.User.AvatarURL}}" alt="{{.User.Name}}">
```

每个视图还可以用`config`读取您的应用程序的名称、URL 和其他设置，如`{{config.App.Name}}`。

<a name="escaping"></a>
### 转义

每个值都会在其出现的位置进行转义，因此包含`<script>`标签的用户输入将显示为文本并且永远不会运行。用户键入的`javascript:`链接呈现为`#ZgotmplZ`，无处可去，并且`style`属性中的值无法添加用户选择的背景图像。布尔值显示为`true`或`false`，如`aria-expanded="{{.Open}}"`。

切片以 Go 自己的格式显示，例如`[go web]`。要将列表显示为可读文本，请用`join`：`{{.Tags | join ", "}}`连接其项目。

要按原样显示您信任的 HTML，例如您自己的 Markdown 渲染器的输出，请将其作为`template.HTML`从您的处理函数传递。要了解更多信息，请查看[通过标记](views.md#passing-markup)中的视图指南部分。

<a name="missing-data"></a>
### 缺失数据

当视图读取其数据中没有的字段（例如拼写错误的`{{.Titel}}`）时，视图将无法渲染。当它通过 nil 指针读取字段时也会失败，例如访客页面上的`{{.User.Name}}`，而其`User`为 nil。要仅在存在值时显示某些内容，请使用`with`。当值为空或nil时，它会跳过其主体，并且在主体内部，`.`是该值：

```html
{{with .User}}
    Hello, {{.Name}}
{{else}}
    Hello, guest
{{end}}
```

映射更宽容，没有钥匙则不会呈现任何内容。单独显示的 nil 指针呈现为`<nil>`，因此为可为空的列提供后备`default`：

```html
<p>{{.Bio | default "No bio yet."}}</p>
```

<a name="passing-data-to-scripts"></a>
### 将数据传递给脚本

有时，页面上的脚本需要处理函数的数据，例如图表的点。在`<script>`元素内，一个值被写入为 JavaScript 值，因此切片变成了数组，并且字符串被引用：

```html
<script>
    const points = {{.Points}};
</script>
```

对于保存JavaScript的属性，例如Alpine的`x-data`，将值用`json`编码为JSON。始终引用属性：

```html
<div x-data="{{json .Chart}}"></div>
```

> [!WARNING]
> 不要在`<script>`元素内使用`json`。视图已经将值作为 JavaScript 写入其中，因此`json`的输出将以带引号的字符串而不是对象的形式到达。

<a name="literal-braces"></a>
### 文字大括号

一些前端库，例如Vue，也在标记中使用`{{ ... }}`。要将这些大括号写入页面而不是让视图读取它们，请将它们作为字符串输出。反引号中的字符串将保持其内部的所有内容不变，因此您可以在其中编写更长的标记而无需转义每个大括号：

```html
<div id="app">{{`{{ message }} from {{ sender }}`}}</div>
```

<a name="comments"></a>
### 注释

`html/template`从视图中删除所有 HTML 注释，因此`<!-- ... -->`永远不会到达浏览器。当您想为接下来编辑视图的人留下注释时，请改为编写模板注释：

```html
{{/* The public page of a published post. */}}
<h1>{{.Title}}</h1>
```

如果邮件视图需要Outlook的条件注释，则用[`mso`](mail.md#outlook)功能写入。

<a name="expressions"></a>
## 表达式

<a name="values-fields-and-items"></a>
### 值、字段和项目

字符串使用双引号或反引号作为原始字符串，以保持反斜杠不变。数字和布尔值`true`和`false`的写法与 Go 中的写法相同。模板没有列表和映射的语法，因此使用`list`和`dict`构建它们：

```html
{{"Hello"}} {{`C:\Reports`}} {{42}} {{3.14}} {{true}}

{{$zones := list "UTC" "America/Chicago"}}
{{$sizes := dict "small" 12 "large" 18}}
```

使用点号读取字段或映射键。键名不符合标识符规则（如 `first-name`）或需要按位置访问列表项时，请使用 `index`。下标从 0 开始。`last` 返回最后一项，`slice` 截取列表，`len` 返回元素数。

```html
{{.User.Name}}
{{.Settings.theme}}
{{index .Settings "first-name"}}
{{(index .Orders 0).Number}}
{{(last .Orders).Number}}
{{slice .Items 1 3 | join ", "}}
{{len .Orders}}
```

字段也可以是方法。不带参数的方法读起来就像一个字段，而带参数的方法将参数放在其名称后面，用空格分隔，如`{{.CreatedAt.Format "January 2, 2006"}}`。如果方法返回一个值和一个错误，则当错误不为零时渲染将失败。

<a name="operators"></a>
### 运算符

模板没有`==`、`+`等运算符。比较和逻辑都是函数，并且像每个函数一样，它们在名称后面加上参数：

| 功能 | 含义 |
| --- | --- |
| `eq` `ne` `lt` `le` `gt` `ge` | 比较：`eq .Status "paid"`。 `eq`也有几个值，当第一个与其他任何一个匹配时就通过：`eq .Status "paid" "refunded"`。 |
| `and` `or` `not` | 布尔逻辑。 `and`停在第一个空值处，因此`and .User .User.Verified`对于客人来说是安全的。 |
| `print`, `printf` | 将值连接到文本中：`print "Order #" .ID`，或将其格式化为`fmt.Sprintf`：`printf "%.2f" .Average`。 |
| `x \| function` | 一个管道，传递`x`作为函数的最后一个参数：`.Name \| upper`。 |
| `(...)` | 将一个呼叫分组到另一个呼叫中：`len (index .Orders 0).Items`。 |

比较不同类型的值，例如数字`1`与文本`"1"`，渲染失败，并显示“不兼容的比较类型”。模板没有算术运算，因此将[列出函数](#working-with-lists)中的值与`sum`相加，或者在您的处理函数中计算它们。对于两个值之间的内联选择，请写一个简短的`if`，如`{{if .Active}}Active{{else}}Inactive{{end}}`所示。

<a name="control-structures"></a>
## 控制结构

<a name="if-statements"></a>
### if 条件语句

大多数页面根据其数据显示不同的内容，例如针对尚未排序任何商品的客户的消息。使用`if`、`else if`、`else`选择渲染内容：

```html
{{if eq (len .Orders) 1}}
    <p>You have one order.</p>
{{else if .Orders}}
    <p>You have {{len .Orders}} orders.</p>
{{else}}
    <p>You haven't ordered anything yet.</p>
{{end}}
```

使用`not`来否定条件，如`{{if not .User.Verified}}`。

要仅在一种环境中渲染某些内容，例如生产中的分析脚本，请比较应用程序的[环境](configuration.md#determining-the-current-environment)与`config`：

```html
{{if eq config.App.Env "production"}}
    <script defer src="/js/analytics.js"></script>
{{end}}
```

<a name="checking-values"></a>
### 检查值

当条件不为空时，条件通过，所以`{{if .Orders}}`检查是否有订单，`{{if .Coupon}}`检查是否设置了`*Coupon`。这些值算作空：

| 价值 | 到的时候是空的 |
| --- | --- |
| 一个布尔值 | `false`. |
| 一个数字 | `0`. |
| 一个字符串 | `""`. |
| 切片或映射 | 没有物品，或者为零。 |
| 指针或接口 | 无。 |

结构体永远不会为空，甚至不会是零`time.Time`。要检查时间是否已设置，请调用其`IsZero`方法，如`{{if not .ShippedAt.IsZero}}`，或者将可为空的列存储为`*time.Time`，当列为`NULL`时，该列为nil。

<a name="loops"></a>
### 循环

用`range`遍历切片、映射或按给定次数循环，即可渲染列表。循环内`.`表示当前元素，`$`仍指向视图的数据。可以像`$user`那样给当前元素命名，也可以添加`else`，在没有元素时渲染备用内容：

```html
<ul>
    {{range $user := .Users}}
        <li>{{$user.Name}} of {{$.Team.Name}}</li>
    {{else}}
        <li>No users yet.</li>
    {{end}}
</ul>
```

要一起循环映射的键和值，请为两者命名。映射按照其键的顺序循环，因此每次渲染时列表的结果都是相同的：

```html
{{range $name, $score := .Scores}}
    {{$name}}: {{$score}}
{{end}}
```

您可以用`{{continue}}`跳过一项，或者用`{{break}}`提前停止循环：

```html
{{range .Users}}
    {{if not .Active}}{{continue}}{{end}}
    {{if gt .Rank 10}}{{break}}{{end}}

    <li>{{.Name}}</li>
{{end}}
```

<a name="the-loop-index"></a>
### 循环索引

当为一个切片命名两个变量时，第一个是该项目的索引，从 0 开始。仅第一个项目的索引为空，因此`{{if $i}}`在除第一个项目之外的每个项目之前写入分隔符：

```html
{{range $i, $tag := .Tags}}{{if $i}}, {{end}}{{$tag}}{{end}}
```

要标记第一项，请将其索引与`0`进行比较，如`<li class="{{if eq $i 0}}first{{end}}">`。

<a name="setting-variables"></a>
### 设置变量

当您多次使用某个值时，例如订单总计，请将其分配给带有`:=`的变量：

```html
{{$total := sum "Total" .Orders}}
<p>Total: {{$total}}</p>
```

稍后若要更改变量，请为其指定`=`。在循环内更改的变量会在下一项和循环之后保留其新值，因此循环可能会记住前一项。例如，此订单列表按状态排序，每次状态更改时都会显示一个标题：

```html
{{$status := ""}}
{{range .Orders}}
    {{if ne .Status $status}}
        <h2>{{title .Status}}</h2>
        {{$status = .Status}}
    {{end}}

    <p>#{{.Number}}</p>
{{end}}
```

`with`将`.`设置为其正文的一个值，并在该值为空时跳过正文：

```html
{{with .Coupon}}<p>Coupon {{.Code}} applied.</p>{{end}}
```

对于超过一点的逻辑，写一个[自己的功能](#functions-of-your-own)，或者在处理函数中计算出值并将其传入。

<a name="layouts"></a>
## 布局

应用程序中的大多数页面共享相同的外部结构，例如页眉、导航栏和页脚。在布局中定义一次共享结构，并用`block`标记页面填充的每个位置。块内的标记是其默认内容：

```html
<!-- resources/views/layout.html -->

<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        {{head}}
        {{vite "resources/css/app.css"}}
    </head>
    <body>
        {{block "sidebar" .}}
            <nav><a href="/users">Users</a></nav>
        {{end}}

        <main>
            {{block "content" .}}{{end}}
        </main>
    </body>
</html>
```

然后每个页面用`template`渲染布局，并用`define`填充它需要的块：

```html
<!-- resources/views/users/index.html -->

{{template "layout" .}}

{{define "content"}}
<ul>
    {{range .Users}}
        <li>{{.Name}}</li>
    {{end}}
</ul>
{{end}}
```

页面未定义的块会保留布局的默认内容，例如上面的侧栏。Laravel 会将每个视图及其引用的文件一起解析，因此 `users.index` 定义的 `content` 不会影响其他页面。如需单独替换某页的侧栏，在该页定义对应的块即可。

```html
{{define "sidebar"}}<p>Filter users by role.</p>{{end}}
```

页面的块完全替换布局的默认内容。要保留默认导航并向其添加内容，请将导航移至其自己的视图以及布局和页面中的[包括它](#including-views)。

`head`按应用的标题模板渲染页面的`<title>`（如`Users · Laravel`所示），并输出页面[页面元数据](head.md)中设置的描述和社交分享标签。也可以像`{{head "Users"}}`那样把自定义标题传给`head`。`head`会在调用位置输出标签，如果在页面的`content`块中调用，就会把标签写进`<body>`。要让页面能指定标题，请将布局中的`head`调用包在独立的块中：

```html
{{block "head" .}}{{head}}{{end}}
```

然后页面定义`head`块，并且可以根据其数据构建标题：

```html
{{define "head"}}{{head (print "Orders for " .Customer.Name)}}{{end}}
```

一个布局可以扩展另一个布局。例如，`resources/views/admin/layout.html`可能会渲染`layout`并将`content`定义为管理菜单，然后定义`{{block "admin" .}}{{end}}`。然后每个管理页面渲染`admin.layout`并填充`admin`块。任何块也可以单独呈现为[片段](views.md#rendering-fragments)，例如 htmx 交换到位的形式。

<a name="including-views"></a>
### 包括视图

某些标记在页面内重复，例如列表中每个帖子的卡片。要将一个视图包含在另一个视图中，请将视图命名为`template`，并向其传递所需的数据：

```html
{{range .Posts}}
    {{template "posts.card" .}}
{{end}}
```

`template`传递一个值。要传递多个值，请使用`dict`构建一个映射，它成对接受名称和值：

```html
{{template "posts.card" (dict "Post" . "Compact" true)}}
```

`template`采用视图中写入的视图名称，而不是数据中的值。要在运行时选择视图（例如某些计划的自己的页面），请在处理函数中选择名称。要了解如何操作，请查看视图指南的[确定视图是否存在](views.md#determining-if-a-view-exists)部分。

<a name="components"></a>
## 组件

按钮和卡片等标记会在许多页面中重复出现。可以在 `resources/views/components` 中为每个组件定义一次视图，按需引用。如果组件需要包裹其他标记，例如卡片中的正文，可将这些标记作为参数传入。

```html
<!-- resources/views/components/card.html -->

<section class="card">
    <h2>{{.Title}}</h2>
    {{.Content}}
</section>
```

视图无法在`template`调用中写入卡片的内容。相反，页面将每张卡片的内容编写为自己的一个块，并且`render`将该块转换为 HTML 以便卡片显示。该块读取您传递给`render`的数据，在本例中是页面自己的数据：

```html
{{template "components.card" (dict "Title" "Orders" "Content" (render "orders" .))}}
{{template "components.card" (dict "Title" "Invoices" "Content" (render "invoices" .))}}

{{define "orders"}}<p>{{len .Orders}} this week</p>{{end}}
{{define "invoices"}}<p>{{len .Invoices}} unpaid</p>{{end}}
```

`render`在渲染块时转义块的值，因此卡片显示`render`返回的 HTML，而无需再次转义。

<a name="component-attributes"></a>
### 组件属性

组件经常需要接收额外的 HTML 属性，例如类名或 `data-` 属性。将这些属性作为映射传入，通过 `merge` 合并组件默认值并写到元素上。页面传入的 `class` 和 `style` 会追加到默认值，其他属性则会覆盖默认值。

```html
<!-- resources/views/components/button.html -->

<button {{merge .Attrs (dict "type" "button" "class" "btn")}}>{{.Label}}</button>
```

```html
{{template "components.button" (dict
    "Label" "Ship order"
    "Attrs" (dict "type" "submit" "class" "mr-2" "data-order" .ID "disabled" (not .CanShip))
)}}
```

```html
<button class="btn mr-2" data-order="42" disabled type="submit">Ship order</button>
```

`disabled` 等布尔属性为 `true` 时只输出属性名，为 `false` 时省略。

`merge` 按照 Go 的 `html/template` 规则对各属性值转义。需要通过 `merge` 传递可信的 URL、脚本或样式时，可在处理函数中分别使用 `template.URL`、`template.JS` 或 `template.CSS` 包装。

```go
return web.View("orders.show", map[string]any{
	"PhoneURL": template.URL("tel:+15550100"),
})
```

```html
{{template "components.link" (dict "Label" "Call support" "Attrs" (dict "href" .PhoneURL))}}
```

<a name="laravels-helpers"></a>
## Laravel 的帮手

Laravel 为大多数页面共享的工作提供了每个视图功能，例如加载资源、生成 URL、渲染页面元数据、保护表单和读取会话数据。每个助手从渲染中读取它需要的内容，例如当前请求，因此您不必自己传递请求。

每个助手都在`web.View`渲染的视图中以及[`view.Render`](views.md#rendering-a-view-to-a-string)通过请求渲染的视图中工作。 [邮件查看](mail.md#mail-views)，或者任务或命令呈现的视图，没有请求。在那里，读取请求的助手渲染失败：`csrfField`、`csrfToken`、`old`、`selected`、`checked`、`error`、`errors`、`session`、`auth`、`guest`、`can`、`cannot`和`head`。其他助手仍然有效：`user`不返回任何内容，`feature`适用于应用程序范围的标志，或者当您传递范围时，`route`和`url`构建以`APP_URL`开头的 URL，而`vite`，`viteAsset`和`vendorAsset`只需要应用程序。

<a name="assets-with-vite"></a>
### Vite资源

您的布局通过[Vite](vite.md)加载其脚本和样式。 `vite`为您的入口点写入`<script>`和`<link>`标签，在运行时指向 Vite 的开发服务器，否则指向您的生产构建。对于React入口点，在`vite`之前调用`viteReactRefresh`。 `viteAsset`返回Vite版本化的图片或字体的URL：

```html
<head>
    {{viteReactRefresh}}
    {{vite "resources/css/app.css" "resources/js/app.tsx"}}
</head>
<img src="{{viteAsset "resources/images/logo.png"}}" alt="Acme">
```

要了解如何运行 Vite，列出您的入口点，并为请求的`cspNonce`提供您自己的脚本，请查看[资源捆绑指南](vite.md)。

<a name="urls"></a>
### 网址

手动编写 URL 意味着当路由路径发生变化时编辑每个视图。相反，将 URL 构建为带有`route`的[命名路由](routing.md#named-routes)，它使用请求到达的主机。将路由的参数作为名称和值成对给出。不在路由路径中的参数将出现在查询字符串中：

```html
<a href="{{route "posts.show" "post" .ID}}">{{.Title}}</a>
<a href="{{route "posts.index" "page" 2}}">Next page</a>
```

如果路由不存在或缺少参数，则渲染失败，因此损坏的链接在测试中显示为错误，而不是网站上的死链接。要了解如何编写这些测试，请查看视图指南的[测试视图](views.md#testing-views)部分。

对于没有路由名称的路径，例如`route.View`注册的页面，`url`构建完整的URL，如`{{url "/about"}}`。要链接到由[包](packages.md#assets)发送的资源，请调用`vendorAsset`，如`{{vendorAsset "inspire" "inspire.css"}}`中所示。要渲染分页器的页面链接，请包含 Laravel 的`pagination::links`视图，如`{{template "pagination::links" .Posts}}`所示。要了解更多信息，请查看分页指南的[在视图中渲染链接](pagination.md#rendering-links-in-views)部分。

<a name="head-metadata"></a>
### 页面元数据

`head`函数从[页面元数据](head.md)中呈现页面的标题、描述和社交标签。在布局的`<head>`元素中调用它：

```html
<head>
    <meta charset="utf-8">
    {{head}}
</head>
```

处理函数在返回视图之前使用`head.Merge`自定义页面的元数据，如`head.Merge(r, head.Head{Title: "Users"})`中所示。要让页面从布局内部设置标题，请查看[布局](#layouts)部分。

<a name="forms-and-csrf"></a>
### 表单与 CSRF

发布到您的申请的每个表单都必须包含[CSRF](csrf.md)标记，`csrfField`写入保存它的隐藏`_token`字段。 HTML 表单只能发送`GET`和`POST`，因此更新或删除记录的表单也会使用路由期望的方法添加`methodField`：

```html
<form method="POST" action="{{route "posts.update" "post" .ID}}">
    {{csrfField}}
    {{methodField "PUT"}}

    <!-- ... -->
</form>
```

对于在`X-CSRF-TOKEN`标头中发送的 JavaScript，`csrfToken`返回 CSRF 令牌本身。要了解有关从 JavaScript 发送 CSRF 令牌的更多信息，请查看 CSRF 保护指南的[JavaScript 和Inertia](csrf.md#javascript-and-inertia)部分。

<a name="validation-errors-and-old-input"></a>
### 验证错误和旧输入

表单失败后[数据验证](validation.md)，Laravel 将用户重定向回表单。 `error`返回字段的第一条消息，或者当字段没有时返回`""`，而`old`返回用户输入的内容，因此页面可以显示两者：

```html
<label for="title">Title</label>
<input id="title" name="title" value="{{old "title"}}">

{{with error "title"}}<p class="error">{{.}}</p>{{end}}
```

用点命名嵌套字段，如`{{old "address.city"}}`。 `old`从不返回密码字段。

编辑表单以记录的当前值开始。无论其类型如何，将当前值传递给`old`作为默认值，并且该字段将显示该值，直到用户提交表单。数字显示为文本，`nil`指针不显示任何内容。提交失败后，该字段会显示用户输入的内容，并且用户清空的字段将保持为空：

```html
<input name="title" value="{{old "title" .Book.Title}}">
<input name="pages" value="{{old "pages" .Book.Pages}}">
<textarea name="notes">{{old "notes" .Book.Notes}}</textarea>
```

选择菜单和复选框需要多一点，因为每个选项都自行决定是否被选择。对于选择菜单，`selected`报告选项是否是字段的选择，来自用户提交的内容还是来自当前值。对于复选框和单选按钮，`checked`报告该框是否被选中，来自相同的两个来源。当值显示为相同的文本时，它们就会匹配，因此数字`3`与提交的文本`"3"`匹配，并且列表（例如帖子的标签）与其中的任何项目匹配：

```html
<select name="rating">
    {{range $rating := seq 5}}
        <option
            value="{{$rating}}"{{if selected "rating" $rating $.Book.Rating}} selected{{end}}
        >{{$rating}}</option>
    {{end}}
</select>

{{range .AllTags}}
    <input type="checkbox" name="tags[]" value="{{.}}"{{if checked "tags" . $.Post.Tags}} checked{{end}}>
{{end}}
```

单个复选框可以将`bool`作为其当前值，或者在该框开始时未选中的新表单上将`false`作为其当前值。浏览器不会为未选中的框发送任何内容，因此在该框之前放置一个具有相同名称的隐藏字段。提交失败后，如果用户取消选中该框，则该框将保持未选中状态：

```html
<input type="hidden" name="published" value="0">
<input
    type="checkbox"
    name="published"
    value="1"{{if checked "published" 1 .Post.Published}} checked{{end}}
>
```

要列出表单上方的每条消息，请循环`errors`。它按照表单结构声明字段的顺序列出字段，因此列表从上到下读取，就像表单一样：

```html
{{with errors}}
    <ul class="errors">
        {{range .}}{{range .Messages}}<li>{{.}}</li>{{end}}{{end}}
    </ul>
{{end}}
```

如果页面有[几种形式](validation.md#pages-with-several-forms)，其错误出现在命名包中，则最后传递包的名称，如`{{error "email" "login"}}`和`{{errors "login"}}`。要了解如何在没有重定向的情况下显示表单的错误，例如 htmx 交换到位的表单，请查看视图指南的[渲染片段](views.md#rendering-fragments)部分。

<a name="users-and-abilities"></a>
### 用户和能力

大多数布局都会向登录用户显示不同的内容，例如用他们的名字代替**登录** 链接。 `auth`报告用户是否登录，`guest`报告访客是否为访客。 `user`返回已登录的用户，对于访客则不返回任何内容，因此`with`仅当有用户时才显示用户名：

```html
<nav>
    {{with user}}
        <span>{{.Name}}</span>
    {{else}}
        <a href="{{route "login"}}">Log in</a>
    {{end}}
</nav>
```

有些链接仅对可能关注它们的用户有意义，例如作者正在阅读的帖子上的**编辑** 。要仅向这些用户显示链接，请将[能力](authorization.md)传递给`can`，`cannot`则相反。视图只能调用您赋予它的函数，因此将您的策略添加到`bootstrap/app.go`中的`ViewFuncs`中，如[自定义函数](#functions-of-your-own)部分所示。视图的值不是指针，因此将帖子作为值并将其地址传递给策略：

```go
"updatePost": func(post models.Post) auth.Ability[models.User] { return policies.UpdatePost(&post) },
```

```html
{{range .Posts}}
    <article>
        <h2>{{.Title}}</h2>
        {{if can (updatePost .)}}<a href="{{route "posts.edit" "post" .ID}}">Edit</a>{{end}}
    </article>
{{end}}
```

`can`像`auth.Can`在处理函数中那样检查能力，因此您的处理函数不需要计算出用户可以编辑哪些帖子。

> [!WARNING]
> 隐藏链接并不能保护其背后的操作。该操作的处理函数仍必须调用[`auth.Authorize`](authorization.md#checking-abilities)。

<a name="feature-flags"></a>
### 功能标志

要显示或隐藏[特征标志](feature-flags.md)后面的部分页面，请使用标记的存储名称调用`feature`。它检查登录用户的标志（或全局检查应用程序范围的标志），在不活动时返回其类型的零值（例如`false`或`""`）或在活动时返回标志的值。对于作用于另一个模型（例如团队）的标志，请将作用域作为第二个参数传递：

```html
{{if feature "new_api"}}
	<a href="/api/docs">Try the new API</a>
{{end}}

{{if feature "billing_v2" .Team}}
	<a href="/billing">Manage billing</a>
{{end}}
```

<a name="session-data"></a>
### 会话数据

表单保存后，您通常会显示一条状态消息，指示重定向[闪烁](responses.md#redirecting-with-flashed-session-data)到会话。 `session`从会话中读取一个值，当会话没有该值时不返回任何内容，因此`with`跳过其正文：

```html
{{with session "status"}}<div class="alert">{{.}}</div>{{end}}
```

`shared`读取中间件与每个视图共享的值，例如用户所在的团队，如`{{with shared "team"}}{{.Name}}{{end}}`中所示。要了解如何分享，请查看[与所有视图共享数据](views.md#sharing-data-with-all-views)上的视图指南部分。

`csrfField`、`csrfToken`、`old`、`selected`、`checked`、`error`和`session`需要一个会话。在`web`中间件组之外的路由上，它们不渲染或返回任何内容。

<a name="formatting-values"></a>
## 设置值的格式

值在到达页面之前通常需要进行格式化，例如采用客户格式的日期或采用首字母大写的名称。 Laravel 为每个视图提供了大多数页面所需的格式化功能。带有选项的函数最后获取值，因此您也可以通过带`|`的管道传递值，并从左到右链接管道：

```html
<tr>
    <td>{{title .CustomerName}}</td>
    <td>{{.Status | upper}}</td>
    <td>{{date "Jan 2, 15:04" .PlacedAt}}</td>
    <td>{{forHumans .CreatedAt}}</td>
    <td>{{.Notes | default "No notes"}}</td>
    <td>{{pluck "Email" .Users | join ", "}}</td>
</tr>
```

| 功能 | 结果 |
| --- | --- |
| `upper`, `lower` | 该值的文本为大写或小写。 |
| `title` | 每个单词大写：`{{title "a nice title"}}`为`A Nice Title`。 |
| `date` | 一个[布局](https://pkg.go.dev/time#pkg-constants)、`January 2, 2006`中的一个`time.Time`，除非你给出另一个：`{{date "Jan 2, 15:04" .PlacedAt}}`。在布局后给出一个位置以将其显示在那里：`{{date "Jan 2, 15:04" "America/Chicago" .PlacedAt}}`。将位置保留在`date`列中，该列保存的是一天而不是某个时刻。 |
| `forHumans` | 多久之前或直到某个时间是：`3 minutes ago`或`in 2 hours`。 |
| `compactForHumans` | 多久之前或直到时间，使用缩写单位：`{{compactForHumans .CreatedAt}}`呈现`3m ago`而不是`3 minutes ago`。 |
| `now` | 应用程序时钟上的当前时间，[时间旅行](testing.md#time-travel)在测试中移动：`{{date "2006" now}}`。 |
| `default` | 空值的后备，例如`""`、`0`、`nil`或零`time.Time`：`{{.Bio \| default "No bio yet."}}`。 |
| `round` | 四舍五入到整数或您给出的小数的数字：`{{round 2 .Average}}`。 [`numeric.Decimal`](database.md#dates-times-and-decimals)精确舍入并保留这些小数，因此`19.5`的`{{round 2 .Price}}`是`19.50`。 |

`date`、`forHumans`、`compactForHumans`也取[`date.Date`](time.md#calendar-dates)。两种相对格式都显示今天的日期的`today`。对于 nil 或零`time.Time`或`date.Date`，所有这三个都不渲染任何内容，因此可为空的列或空的创建表单模型不需要在其周围添加`if`。

<a name="working-with-lists"></a>
### 使用列表

页面通常需要一个与处理函数加载的形状不同的列表，例如按状态分组的订单。 Laravel 将这些列表函数添加到每个视图中：

| 功能 | 结果 |
| --- | --- |
| `list` | 您给出的值的列表，例如固定选项：`{{range list "UTC" "America/Chicago"}}`。 |
| `join` | 文本形式的项目，由分隔符连接：`{{.Tags \| join ", "}}`。 |
| `first`, `last` | 第一项或最后一项，或者空列表中不包含任何内容。 |
| `sort` | 按顺序排列的项目，或按字段排序的项目：`{{range sort "Name" .Users}}`。 |
| `reverse`, `unique` | 项目的顺序相反，或者没有重复。 |
| `pluck` | 每一项的字段：`{{pluck "Email" .Users \| join ", "}}`。 |
| `groupBy` | 共享字段的组中的项目，每个项目都有其`Key`和`Items`。 |
| `batch` | 行中的项目大小，对于网格：`{{range batch 3 .Products}}`。 |
| `sum`, `min`, `max` | 数字或字段的总数、最小或最大：`{{sum "Total" .Orders}}`。 |
| `seq` | 从1到最后一个，或者从第一个到最后一个的数字：`{{range seq 1 5}}`。 |

字段可以命名嵌套字段，例如`Author.Name`，或者映射的键。保留为[`numeric.Decimal`](database.md#dates-times-and-decimals)的金钱适用于每个功能，因此`sum`精确地添加金额，`sort`、`min`和`max`将它们作为数字进行比较。空列表的`min`和`max`不返回任何内容，因此将它们与`default`或`with`配对。

例如，此订单页面按状态对订单进行分组并显示每个组的总计：

```html
{{range groupBy "Status" .Orders}}
    <h2>{{title .Key}} ({{len .Items}})</h2>
    <p>Total: {{sum "Total" .Items | round 2}}</p>
    <ul>
        {{range .Items}}<li>#{{.Number}}</li>{{end}}
    </ul>
{{end}}
```

<a name="functions-of-your-own"></a>
### 自定义函数

当内置功能不能满足您的需要时，例如为客户命名订单状态，请在`bootstrap/app.go`中的`ViewFuncs`选项中添加您自己的功能。每个函数都是一个普通的 Go 函数。 `ViewFuncs`接收`ctx`，即每个渲染的上下文，因此需要请求的函数或应用程序从`ctx`读取它，就像 Laravel 的助手所做的那样：

```go
// bootstrap/app.go
ViewFuncs: func(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"statusLabel": orders.StatusLabel,
		"daysLeft": func(end time.Time) int {
			return int(end.Sub(date.Now(ctx)).Hours() / 24)
		},
	}
},
```

```html
<p>{{statusLabel .Status}}</p>
<p>{{daysLeft .Trial.EndsAt}} days left in your trial.</p>
```

`daysLeft`用`date.Now(ctx)`从应用程序的时钟读取时间，因此测试中的[时间旅行](testing.md#time-travel)也会移动它。

`str`、`number`和`date`包的功能比每个视图都多，例如`str.Limit`用于缩短描述，`number.Cents`用于显示金额。您也可以将其中任何一个添加到`ViewFuncs`中。泛型函数需要将其类型放在括号中，如`number.Cents[int64]`：

```go
ViewFuncs: func(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"limit":  str.Limit,
		"plural": str.Plural,
		"cents":  number.Cents[int64],
	}
},
```

```html
<td>{{limit .Description 60}}</td>
<td>{{len .Items}} {{plural "item" (len .Items)}}</td>
<td>{{cents .TotalCents "USD"}}</td>
```

要查找您可以添加的其他功能，例如`str.Excerpt`、`number.FileSize`和`date.ForHumans`，请查看[字符串和数字指南](strings.md)和[日期和时间指南](time.md)。

视图将每个值按原样传递给函数，而不进行转换。因此，采用`string`的函数在命名字符串类型（例如`type Status string`）上失败，并且渲染停止并出现错误“值类型错误；预期字符串”。要接受此类值，请采用`any`并使用`fmt.Sprint`格式化该值，或采用您自己的类型：

```go
"headline": func(value any) string { return str.Headline(fmt.Sprint(value)) },
```

如果您的函数与 Laravel 的助手之一同名，则您的视图将使用您的函数。一个包可以为每个带`app.ViewFuncs`的视图添加功能。要了解更多信息，请查看包装指南的[包可以添加什么](packages.md#what-a-package-can-add)部分。

<a name="whitespace-control"></a>
## 空白控制

在标签的大括号内添加`-`会删除标签该侧的空格，包括换行符。在`-`和标签的其余部分之间放置一个空格，因为`{{-3}}`是数字-3：

```html
<ul>
    {{- range .Items}}
    <li>{{.}}</li>
    {{- end}}
</ul>
```

<a name="debugging-templates"></a>
## 调试模板

Laravel 在应用程序启动时解析每个视图。不解析的视图或调用无人定义的函数的视图会停止应用程序，并出现命名文件的错误。

拼写错误的字段或视图名称（例如`{{.Titel}}`）可以正常解析，并且仅在该行渲染时才会失败。然后请求会得到`500`响应，并且错误会命名视图和行。很少运行的分支中的错误，例如`{{if .Refunded}}`内部的错误，可能需要很长时间才能出现。为了尽早发现它，给每个视图一个[测试](views.md#testing-views)来渲染它的每个分支。

当视图没有显示您期望的内容时，请查看它所具有的数据。 `dump`在`<pre>`元素内以Go语法呈现一个值，并将每个字段放在自己的一行上。对于指针，`dump`显示它指向的值，因此可为空的列读取`&"Pays by ACH"`，而`{{dump user}}`显示登录用户的字段：

```html
{{dump .Invoice.LineItems}}
```

```text
[]models.LineItem{
  models.LineItem{
    ID: 8,
    Description: "Design sprint",
    Notes: &"Workshop with the founders",
    Quantity: numeric.MustParse("1.50"),
  },
}
```

`dump`仅在[调试模式](errors.md#debug-mode)中渲染，因此您在视图中忘记的`dump`调用永远不会在生产中显示。
