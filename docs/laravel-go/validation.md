# 数据验证

- [简介](#introduction)
- [验证快速入门](#validation-quickstart)
    - [定义输入](#defining-the-input)
    - [处理请求](#handling-the-request)
    - [可选字段](#optional-fields)
    - [请求可能省略的字段](#fields-a-request-may-leave-out)
    - [转换输入字段](#transforming-input-fields)
    - [在某个领域的第一次失败时停止](#bail)
    - [验证响应](#validation-responses)
- [显示错误和旧输入](#errors-and-old-input)
    - [具有多种表单的页面](#pages-with-several-forms)
- [请求中的授权和规则](#request-hooks)
    - [授权请求](#authorizing-the-request)
    - [从请求中添加规则](#adding-rules-from-the-request)
- [使用 Precognition 实时验证](#precognition)
- [在处理函数中验证](#validating-in-a-handler)
    - [在处理函数中添加规则](#adding-rules-in-the-handler)
    - [验证后添加错误](#adding-errors-after-validation)
- [可用规则](#rules)
    - [文本和选择](#text-and-choices)
    - [尺寸和数量](#sizes-and-numbers)
    - [日期和时间](#dates-and-times)
    - [格式](#formats)
    - [存在和接受](#presence-and-acceptance)
    - [数据库记录](#database-records)
    - [密码](#passwords)
    - [当前密码](#current-password)
    - [文件](#files)
- [条件规则](#conditional-rules)
- [嵌套对象](#nested-objects)
- [验证列表](#validating-lists)
    - [包含与去重校验](#contains-and-distinct)
- [自定义消息和标签](#custom-messages-and-labels)
- [自定义规则](#custom-rules)
    - [查询数据库](#querying-the-database)
- [无需请求即可验证数据](#validating-data-without-a-request)
- [测试](#testing)

<a name="introduction"></a>
## 简介

验证用于在使用请求数据前检查输入。例如，注册表单必须包含邮箱地址，API 客户端也不应能购买`-3`件商品。在 Laravel 中，用 Go 结构体描述输入并为字段指定规则。处理函数可通过一次调用从请求填充结构体，只有全部规则都通过才会继续执行。验证失败时，浏览器用户会返回表单并看到需要修正的字段；API 客户端则会收到列出错误的 JSON 响应。

Laravel 包含文本、数字、日期、电子邮件地址、文件和数据库记录等格式的规则，您可以编写自己的规则。要了解各个部分如何组合在一起，让我们看一下验证表单的完整示例。

<a name="validation-quickstart"></a>
## 验证快速入门

例如，假设您的应用程序允许用户撰写博客文章。在`routes/web.go`中，一条路由显示新帖子的表单，另一条路由在用户提交表单后存储该帖子：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/posts"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/posts/create", posts.Create).Name("posts.create")
	route.Post("/posts", posts.Store).Name("posts.store")
}
```

<a name="defining-the-input"></a>
### 定义输入

接下来，在保存帖子处理函数的包中，将表单的输入描述为带有`json`标记的结构，就像对[`r.Bind`](requests.md#retrieving-input)所做的那样。然后给结构体一个`Rules`方法，用`validation.For`和`rule.Field`将规则附加到其字段：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Body, rule.Required),
	)
}
```

Laravel 按照你编写的顺序检查每个字段的规则，并在读取输入和报告错误时将每个字段指针与其`json`标签名称匹配。由于每个字段都由其结构指针（`&f.Title`）引用，因此拼写错误的字段名称将无法编译。要了解有关您可能使用的规则的更多信息，请查看[可用规则](#rules)。

您不需要字段的 Go 类型规则，因为 Laravel 会为您检查类型。 `string`字段仅接受文本，`int`字段仅接受整数。例如，`age=abc`失败，并显示“年龄字段必须是整数。”，并且该字段的其他规则不会运行。

<a name="handling-the-request"></a>
### 处理请求

现在在`Store`处理函数中使用结构类型调用`r.Validate`。 `Validate`根据请求填充结构并根据规则检查输入。如果输入失败，`Validate`返回一个错误，您将其传递给`web.Fail`，如下所示：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
```

`Store`处理函数的其余部分仅在输入适合结构并通过每个规则时运行。如果没有，`web.Fail`将用户发送回带有错误的表单，并且您的处理函数永远不会创建该帖子。

将您允许的每个字段复制到模型中，就像此处理函数对`Title`和`Body`所做的那样。您编写的结构文字列出了请求可能设置的唯一列，因此用户无法将`is_admin=1`添加到表单中并更改您从未向他们显示的列。不要验证模型结构本身的输入，因为这样请求可能会设置模型的每个字段。要了解更多信息，请查看模型指南的[从表单中获取值](models.md#taking-values-from-a-form)部分。

<a name="optional-fields"></a>
### 可选字段

如果用户可以将字段留空，例如帖子的摘录，请省略`rule.Required`。 Laravel 默认的`TrimStrings`和`ConvertEmptyStrings`[中间件](middleware.md#laravels-default-middleware)在验证运行之前将空文本输入转换为`null`。如果用户确实填写了该字段，该字段的其他规则仍会检查该值：

```go
type StorePost struct {
	Title   string  `json:"title"`
	Excerpt *string `json:"excerpt"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Excerpt, rule.Max(500)),
	)
}
```

普通规则，例如`Max`和`Date`，会跳过缺失、空白或`null`的字段。当空值应该失败时添加`rule.Required`。如果您的处理函数需要告诉用户从空字符串中留空的字段，请将该字段声明为指针，如`Excerpt`所示。当用户将该字段留空时，指针为`nil`。

<a name="fields-a-request-may-leave-out"></a>
### 请求可能省略的字段

指针无法区分请求遗漏的字段和发送为空的字段。 HTML 表单会发送每个字段，因此通常没问题。 JSON `PATCH`请求或仅发送更改内容的 Inertia 表单会忽略用户未触及的字段。在那里，缺失字段通常意味着“保留当前值”，而`null`意味着“清除它”。

将这些字段声明为`validation.Sometimes[T]`。当请求遗漏某个字段时，其`Present`为`false`，并且验证会跳过其所有规则，包括`rule.Required`。当请求发送字段时，`Present`是`true`，`Value`保存的是发送的内容，其规则照常运行：

```go
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type EditProfile struct {
	Name validation.Sometimes[string]  `json:"name"`
	Bio  validation.Sometimes[*string] `json:"bio"`
}

func (f *EditProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Bio, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[EditProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{
		"name": form.Name,
		"bio":  form.Bio,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

| 请求 | `Name` | `Bio` |
| --- | --- | --- |
| 省略两个字段 | 不存在 | 不存在 |
| 将`name`发送为`"Taylor"` | 现在，`"Taylor"` | 不存在 |
| 将`bio`发送为`null`或空白 | 不存在 | 现在，`nil` |
| 将`name`发送为`null`或空白 | 失败：“名称字段是必需的。” | 不存在 |

因此，`Sometimes`字段上的`rule.Required`表示“如果已发送，则不为空”。当请求发送`null`时，无法容纳`null`的字段（例如`Sometimes[int]`数量）将按要求失败，因为否则规则将跳过`null`，并且您的处理函数将写入`Min`从未检查过的`0`。如果`null`应该清除该字段，请将其声明为指针，如`Bio`一样。您可以将`Sometimes`字段直接传递到[`db.Values`](models.md#updating-only-the-fields-a-request-sends)：Laravel 写入请求发送的字段并忽略未发送的字段。当你需要自己检查某个字段时，`Get`返回它的值以及请求是否发送了它。当`Sometimes`字段保存一个结构体时，缺失的字段也会跳过该结构体的规则，因此`Address`的规则仅在请求发送`address`时适用。

<a name="transforming-input-fields"></a>
### 转换输入字段

有时，您需要在验证或存储字段之前规范化字段的大小写，例如小写的电子邮件地址，以便无论用户如何键入它们，数据库唯一索引都会匹配，或者大写的国家/地区和优惠券代码。您可以将`transform:"lowercase"`或`transform:"uppercase"`标签添加到输入结构上的任何字符串字段：

```go
package auth

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type RegisterUser struct {
	Name    string `json:"name"`
	Email   string `json:"email" transform:"lowercase"`
	Country string `json:"country" transform:"uppercase"`
}

func (f *RegisterUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Country, rule.Required, rule.Size(2)),
	)
}
```

Laravel 在将请求绑定到结构体时运行`transform`标签，在`Rules`之前，验证规则，并且您的处理函数会看到该值。如果用户提交`Taylor@Example.com`，`model.Unique`查询数据库中的`taylor@example.com`，并且您的处理函数收到`taylor@example.com`。当浏览器表单验证失败时，旧输入会保留用户最初键入的内容。

`transform`标签支持`string`字段（和定义的字符串类型），以及指针、`validation.Sometimes`、切片、数组和字符串映射。它适用于`r.Validate`、`r.Bind`、`r.Query`及其`*Into`变体。要在每个请求中转换字段，无论哪个结构绑定它，请改用带有[`r.Transform`](requests.md#transforming-input)的中间件。

<a name="bail"></a>
### 在某个领域的第一次失败时停止

有时，您会希望在第一次失败后停止检查字段，例如跳过对已经太长的标题的数据库查询。为此，请将`rule.Bail`放在字段规则的第一位。在此示例中，如果标题长度超过 255 个字符，则`Unique`规则从不查询数据库：

```go
rule.Field(&f.Title,
	rule.Bail,
	rule.Required,
	rule.Max(255),
	model.Unique[models.Post](),
)
```

`Bail`只停止自己的场。其他字段不断验证，因此用户仍然可以看到每个需要修复的字段。当[存在规则](#presence-and-acceptance)（例如`rule.Required`）失败时，即使没有`Bail`，Laravel 也会跳过该字段的其余规则。

<a name="validation-responses"></a>
### 验证响应

当验证失败并且您将错误传递给`web.Fail`时，Laravel 根据请求类型进行响应：

- `web`组中的路由上的浏览器表单会重定向回上一页。错误和提交的输入会进入会话，因此表单可以[给他们看](#errors-and-old-input)。
- [Inertia](inertia.md#validation-errors)表单获得相同的重定向，并且页面在其`errors`属性中收到错误。
- 请求[需要 JSON](requests.md#content-negotiation)，或者`api`组中的路由，得到`422 Unprocessable Content`，错误为JSON。
- 浏览器请求没有会话的路由无法通过重定向携带错误，因此会得到`422`错误页面。

JSON 响应有一个包含第一个错误和其余错误计数的`message`，以及一个包含每个字段消息的`errors`对象。嵌套字段在其键中使用点：

```json
{
    "message": "The title field is required. (and 1 more error)",
    "errors": {
        "title": ["The title field is required."],
        "author.name": ["The author.name field is required."]
    }
}
```

<a name="errors-and-old-input"></a>
## 显示错误和旧输入

当 Web 路由上的验证失败时，Laravel 会将用户重定向回并显示验证错误，以便您的页面可以将它们显示在每个字段旁边或表单上方的摘要中。

#### Inertia

如果您的应用程序使用[Inertia](inertia.md#validation-errors)，Laravel 会自动填充页面的`errors`属性，同时保持用户输入完整。 Inertia 的`<Form>`组件通过其 render prop 公开`errors`，因此您可以显示单个字段的消息或循环遍历表单上的每个错误：

```tsx
import { Form } from "@inertiajs/react";

export default function CreatePost() {
    return (
        <Form action="/posts" method="post">
            {({ errors }) => (
                <>
                    {Object.keys(errors).length > 0 && (
                        <ul className="errors">
                            {Object.entries(errors).map(([field, message]) => (
                                <li key={field}>{message}</li>
                            ))}
                        </ul>
                    )}

                    <label htmlFor="title">Title</label>
                    <input id="title" name="title" />
                    {errors.title && <p className="error">{errors.title}</p>}
                </>
            )}
        </Form>
    );
}
```

#### 模板

当渲染服务器端[视图](views.md)时，Laravel 会将错误暂存到会话并将提交的输入发送到会话以进行下一个请求。使用`error`读取字段的第一个错误，使用`old`用用户输入的内容重新填充该字段：

```html
<!-- resources/views/posts/create.html -->

<form method="POST" action="{{route "posts.store"}}">
    {{csrfField}}

    <label for="title">Title</label>
    <input id="title" name="title" value="{{old "title"}}">

    {{with error "title"}}<p class="error">{{.}}</p>{{end}}

    <button>Publish</button>
</form>
```

视图从会话中读取错误和旧输入，因此显示表单的处理函数不会将它们传递给视图：

```go
func Create(r *web.Request) *web.Response {
	return web.View("posts.create", nil)
}
```

`old`采用默认值作为其第二个参数，编辑表单使用该默认值作为记录的当前值，如`{{old "title" .Post.Title}}`中所示。该字段会显示该值，直到用户提交表单，以及用户在提交失败后键入的内容。

您的视图还可以按照表单结构声明字段的顺序读取带有`errors`的每个错误。要列出表单上方的每条消息，请循环遍历字段及其消息：

```html
{{with errors}}
    <ul class="errors">
        {{range .}}{{range .Messages}}<li>{{.}}</li>{{end}}{{end}}
    </ul>
{{end}}
```

要查看显示错误的完整表单，包括选择菜单和复选框，请查看模板指南的[验证错误和旧输入](templates.md#validation-errors-and-old-input)部分。

如果您需要处理函数中的错误或旧输入，`r.Session().Errors("")`返回错误，`r.Session().OldInput("title")`返回字段的提交值以及请求是否发送它。

旧输入从不包含密码或上传的文件，因此用户再次输入这些内容。 Laravel 省略了任何名为`password`、`password_confirmation`或`current_password`的字段。要将其他字段排除在会话之外，例如卡号，请将它们列在[`DontFlash`](errors.md#keeping-input-out-of-old-input)中。

<a name="pages-with-several-forms"></a>
### 具有多种表单的页面

当一个页面有两个具有相同字段的表单时，例如登录表单和注册表单都具有`email`字段，请为每个表单的错误提供一个单独的包以将它们分开。使用`r.ValidateIn`和包名进行验证：

```go
form, err := r.ValidateIn[Login]("login")
if err != nil {
	return web.Fail(err)
}
```

#### Inertia

Inertia页面在其名称下接收命名包的错误，例如`errors.login.email`。将`errorBag`传递给`<Form>`，使其`errors`渲染属性自动限定为该形式：

```tsx
import { Form } from "@inertiajs/react";

export default function LoginForm() {
    return (
        <Form action="/login" method="post" errorBag="login">
            {({ errors }) => (
                <>
                    {Object.keys(errors).length > 0 && (
                        <ul className="errors">
                            {Object.entries(errors).map(([field, message]) => (
                                <li key={field}>{message}</li>
                            ))}
                        </ul>
                    )}

                    <label htmlFor="email">Email</label>
                    <input id="email" name="email" type="email" />
                    {errors.email && <p className="error">{errors.email}</p>}
                </>
            )}
        </Form>
    );
}
```

#### 模板

在模板中，将包的名称传递给`error`或`errors`以读取该表单的消息。没有名字，他们读取默认的包，其中`r.Validate`给出了错误：

```html
{{with error "email" "login"}}<p class="error">{{.}}</p>{{end}}
```

要列出命名表单的每条消息，请将包的名称传递给`errors`：

```html
{{with errors "login"}}
    <ul class="errors">
        {{range .}}{{range .Messages}}<li>{{.}}</li>{{end}}{{end}}
    </ul>
{{end}}
```

错误包分隔消息，而不是旧输入，因此当同一页面上的两个表单都将其值恢复为`old`时，请使用不同的字段名称。

#### 范围处理函数错误

处理函数在`r.ValidateIn`之后报告的其他错误放在同一个包中。例如，当`auth.Attempt`拒绝登录表单的密码，或者[速率限制](rate-limiting.md)的`On`方法将过多的尝试变成错误时，消息会出现在表单的其他错误旁边的`login`包中。

#### 动态表单名称

当页面每个项目重复一个表单（例如每个评论的内联编辑表单）时，请包含一个隐藏的`_form`输入，并具有唯一的名称（如`comment-42`）。 `r.Validate`自动使用`_form`作为错误包，并将其排除在旧输入之外。 JSON 响应并没有命名包。

<a name="request-hooks"></a>
## 请求中的授权和规则

有时，表单需要的不仅仅是固定的规则。例如，重命名团队的表单应检查用户是否可以重命名它，并且规则可能取决于谁在请求。为了将该逻辑保留在表单规则旁边，而不是在验证表单的每个处理函数中，请为表单类型指定一个`Authorize`方法、一个接受请求的`Rules`方法，或两者。

`Validate`在绑定输入之前先调用`Authorize`，一旦绑定输入就调用`Rules`。假设每个`User`都有一个`IsAdmin`旗帜和一个`IsPremium`计划。只有管理员可以重命名他们的团队，高级团队的名称更长：

```go
package teams

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateTeam struct {
	Name string `json:"name"`
}

func (UpdateTeam) Authorize(r *web.Request) error {
	user := r.User[models.User]()

	return auth.Allow(user != nil && user.IsAdmin)
}

func (f *UpdateTeam) Rules(r *web.Request) (validation.Rules, error) {
	limit := 50
	if user := r.User[models.User](); user != nil && user.IsPremium {
		limit = 255
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(limit)),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateTeam]()
	if err != nil {
		return web.Fail(err)
	}

	// Only admins get here, with a name that fits their plan...

	return web.Back()
}
```

两种方法都是可选的，一个表单有一个`Rules`方法，要么接受请求，要么什么也不接受。当`Rules`无法构建规则时，例如查询失败时，它会返回错误，`Validate`也会返回该错误。

<a name="authorizing-the-request"></a>
### 授权请求

`Authorize`在验证之前运行。如果它返回错误，`Validate`会返回该错误而不验证输入，因此提交表单的陌生人会看到`403`而不是验证错误。 `auth.Allow(false)`失败并显示`403`并显示消息“此操作未经授权”。

要告诉用户您拒绝请求的原因，请返回`auth.Deny`并附上您自己的消息。例如，此表单仅允许团队所有者重命名团队，从路由的`{team}`参数中查找团队：

```go
func (RenameTeam) Authorize(r *web.Request) error {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return err
	}

	user := r.User[models.User]()
	if user == nil || user.ID != team.OwnerID {
		return auth.Deny("Only the team's owner can rename it.")
	}

	return nil
}
```

如果任何登录用户都可以提交表单，例如评论表单，则返回`auth.Authenticated(r)`。访客获得与[`auth.Authenticate` 中间件](authentication.md#redirecting-guests)相同的响应：重定向到登录页面，或针对需要 JSON 的请求获得`401`：

```go
func (StoreComment) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}
```

<a name="authorizing-with-a-policy"></a>
#### 通过策略授权

当[策略](authorization.md)决定谁可以提交表单时，返回`auth.Authorize`以及`Authorize`中策略的能力。在`PUT /posts/{post}`这样的路由上，找到该帖子，然后检查当前用户是否可以更新：

```go
func (UpdatePost) Authorize(r *web.Request) error {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, policies.UpdatePost(&post))
}
```

拒绝会得到策略的响应，例如带有消息的`403`。要了解更多信息，请查看授权指南的[表单请求授权](authorization.md#authorizing-a-form)部分。

<a name="adding-rules-from-the-request"></a>
### 从请求中添加规则

有时，规则需要读取 URL 对应的记录。例如，用户通过 `POST /products/{product}/orders` 购买商品时，订购数量不能超过 `Product` 的 `Stock`。在 `Rules` 方法中调用 `model.FromRoute` 即可查找该商品。

```go
package orders

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreOrder struct {
	Quantity int `json:"quantity"`
}

func (f *StoreOrder) Rules(r *web.Request) (validation.Rules, error) {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(product.Stock)),
	), nil
}
```

如果 URL 中没有包含该 ID 的产品，则请求将获得`404`。

`Rules`也可以读取表单自己的字段，因为`Validate`在调用`Rules`之前绑定输入。例如，正常运行时间监视器将其目标检查为 HTTP 监视器的 URL 以及 ping 监视器的主机名：

```go
type StoreMonitor struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
}

func (f *StoreMonitor) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("http", "ping")),
		rule.Field(&f.Target,
			rule.Required,
			rule.When(f.Kind == "http", rule.URL),
			rule.When(f.Kind != "http", rule.Regex(`^[A-Za-z0-9.-]+$`)),
		),
	)
}
```

<a name="precognition"></a>
## 使用 Precognition 实时验证

使用 [Inertia](inertia.md) 的应用可以通过 Laravel Precognition 在填写表单时实时验证字段。例如，作者撰写文章时就能知道标题是否重复。服务端会检查 `StorePost` 声明的规则，不会保存文章。

<a name="enabling-precognition-on-a-route"></a>
#### 在路由上启用 Precognition

在 `routes/web.go` 中，对处理表单的路由调用 `Precognitive`。

```go
route.Post("/posts", posts.Store).Precognitive()
```

也可以在[路由组](routing.md#route-groups)上调用 `Precognitive`，为组内所有路由启用实时验证。

```go
route.Precognitive().Group(func(route *routing.Router) {
	route.Post("/posts", posts.Store)
	route.Patch("/posts/{post}", posts.Update)
})
```

前端发出实时验证请求时，会携带 `Precognition: true` 请求头。Laravel 像处理普通提交一样匹配路由、运行中间件并进入处理函数。处理函数中的 `r.Validate` 会执行授权检查，并验证本次指定的字段。

在实时验证期间，即便所有待查字段都通过验证，`r.Validate` 仍会返回一个非空的哨兵错误，使处理函数在写入数据库前停止。将该错误传给 `web.Fail(err)` 后，验证通过会返回空的 `204 No Content` 响应，验证失败则返回包含错误消息的 `422` JSON 响应，方便 Inertia 在相应输入框旁显示。

```go
form, err := r.Validate[StorePost]()
if err != nil {
	return web.Fail(err)
}

// Store the post using form.Title and form.Body...
```

> [!WARNING]
> `r.Validate` 或 `r.ValidateInto` 之前的代码在每次实时验证时都会执行。请将数据库写入等有副作用的操作放在错误检查之后。只有组内所有处理函数都遵循此模式时，才在[路由组](routing.md#route-groups)上调用 `Precognitive`。

<a name="validating-form-fields"></a>
#### 验证表单字段

Inertia 的 [`useForm`](https://laravel.com/inertia/docs/forms) 内置 Precognition 支持，无需额外安装 JavaScript 包。将 HTTP 方法和接口地址传给 `useForm`，需要验证字段时调用 `form.validate` 并传入字段名即可。例如，用户离开标题输入框时，立即验证文章标题。

```tsx
import { useForm } from "@inertiajs/react";

export default function PostTitle() {
	const form = useForm("post", "/posts", { title: "", body: "" });

	return (
		<label>
			Title
			<input
				value={form.data.title}
				onChange={event => form.setData("title", event.target.value)}
				onBlur={() => form.validate("title")}
			/>
			{form.errors.title && <span>{form.errors.title}</span>}
		</label>
	);
}
```

调用 `form.validate("title")` 时，Inertia 向 `/posts` 发送表单的当前值，并携带 `Precognition-Validate-Only: title` 请求头。发送其他字段的值能让密码确认、条件验证等跨字段规则正常工作，而请求头会让 Laravel 只返回指定字段的错误。还可以传入 `items.*.sku` 这样的嵌套路径。正式提交时，Laravel 仍会验证所有字段。请使用 `POST`、`PUT` 或 `PATCH` 路由，因为 `GET` 和 `DELETE` 请求会把数据放在查询字符串中。

即使用户只填了一个字段，Laravel 也会执行表单的 [`Rules` 方法](#adding-rules-from-the-request)。某些字段仍为空或尚未输入完整时，`Rules` 可能读到对应类型的零值，例如空整数输入框对应 `0`。

<a name="handling-file-uploads"></a>
#### 处理文件上传

Inertia 默认从实时验证请求中省略文件，避免用户每次切换字段时都上传大文件。如果正式提交表单时必须上传文件，例如文章封面，可以在 [`Rules` 方法](#adding-rules-from-the-request)内调用 `r.IsPrecognitive()`，只在正式提交时要求提供文件。

```go
package posts

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StorePost struct {
	Title string      `json:"title"`
	Cover *web.Upload `json:"cover"`
}

func (f *StorePost) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Cover,
			rule.When(!r.IsPrecognitive(), rule.Required),
			rule.Image,
			rule.Max(2048),
		),
	), nil
}
```

如需实时验证上传的文件，例如在提交前检查图片类型或大小，请在 Inertia 表单上调用 `validateFiles`。

```tsx
const form = useForm("post", "/posts", {
	title: "",
	cover: null as File | null,
});

form.validateFiles();
```

<a name="managing-middleware-side-effects"></a>
#### 避免中间件产生副作用

实时验证会运行路由中间件，因此要留意记录用户活动、增加统计计数等操作。可以在路由中间件内调用 `r.IsPrecognitive()`，在实时验证时跳过这些操作。

```go
package activity

import "go.laravel.com/web"

type RecordActivity struct{}

func (RecordActivity) Handle(r *web.Request, next web.Next) *web.Response {
	if !r.IsPrecognitive() {
		// Record the user's activity...
	}

	return next(r)
}
```

全局中间件在 Laravel 匹配路由前执行，尚不能确定 `r.IsPrecognitive()` 的值。此时可用 `r.IsAttemptingPrecognition()` 检查客户端是否发送了 `Precognition: true` 请求头。仅凭这个请求头，无法确定匹配的路由是否启用了 Precognition。

<a name="testing-precognition"></a>
#### 测试 Precognition

在 [HTTP 测试](testing.md)中，可以对测试客户端调用 `WithPrecognition`。这会附加 `Precognition: true` 和 `Accept: application/json` 请求头，与浏览器中的 Inertia 请求保持一致。

要在表单其余字段仍为空时验证单个字段，请加上 `Precognition-Validate-Only` 请求头并调用 `AssertSuccessfulPrecognition()`。该断言会检查响应状态是否为 `204 No Content`，以及是否包含 `Precognition: true` 和 `Precognition-Success: true` 响应头，确认字段已通过验证，处理函数的后续代码没有执行。

```go
client.WithPrecognition().
	WithHeader("Precognition-Validate-Only", "title").
	PostJSON("/posts", map[string]string{"title": "A day in Kyoto", "body": ""}).
	AssertSuccessfulPrecognition()
```

字段验证失败时，Laravel 会返回 `422` 响应，仅包含本次请求指定的字段错误，尚未编辑的字段不会出现在响应中。

```go
client.WithPrecognition().
	WithHeader("Precognition-Validate-Only", "title").
	PostJSON("/posts", map[string]string{"title": "", "body": ""}).
	AssertStatus(422).
	AssertInvalid("title").
	AssertValid("body")
```

<a name="validating-in-a-handler"></a>
## 在处理函数中验证

大多数处理函数都会将验证错误传递给`web.Fail`。如果您想确定验证失败时会发生什么，请查找带有`errors.AsType`的`*web.InputError`。例如，页面侧边栏中的优惠券表单可能会将购物者引导至购物车，而不是返回上一页。该处理函数将错误暂存到会话和输入，然后重定向到`/cart`：

```go
package coupons

import (
	"errors"

	"go.laravel.com/web"
)

func Apply(r *web.Request) *web.Response {
	form, err := r.Validate[ApplyCoupon]()

	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		return web.Redirect("/cart").WithErrors(invalid).WithInput()
	}
	if err != nil {
		return web.Fail(err)
	}

	// Apply the coupon using form...

	return web.Redirect("/cart")
}
```

`InputError`的`Fields`保存字段错误，其`Bag`命名表单的[包](#pages-with-several-forms)。将`WithErrors`链接到重定向会将这些错误闪现到会话中以进行下一个请求。任何其他错误都意味着验证无法完成，例如[`Unique`规则](#database-records)期间数据库中断。将该错误传递给`web.Fail`，以便 Laravel 报告该错误。

<a name="adding-rules-in-the-handler"></a>
### 在处理函数中添加规则

如果验证规则依赖处理函数已加载的数据，或小型接口不需要单独的表单类型，可以将 `rule.Field` 规则直接传给 `r.ValidateInto`，用这些规则验证内联结构体。例如，检查团队新名称的唯一性时，需要排除当前团队自己的记录。

```go
package teams

import (
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Rename(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	var form struct {
		Name string `json:"name"`
	}
	err = r.ValidateInto(&form,
		rule.Field(&form.Name,
			rule.Required,
			rule.Max(255),
			model.Unique[models.Team]().Ignore(team),
		),
	)
	if err != nil {
		return web.Fail(err)
	}

	// Rename the team...

	return web.Back()
}
```

如需使用带有 `Rules` 和 `Authorize` 方法的具名表单类型，可为已加载的数据添加未导出字段，先赋值，再调用 `r.ValidateInto(&form)`。绑定输入时不会修改未导出字段，因此这两个方法都能读到设置的值。[使用具名错误包](#pages-with-several-forms)时，可在 `ValidateIntoBag` 的指针参数前传入错误包名称。`r.QueryInto` 同样支持内联的 `rule.Field` 参数。

验证失败时，浏览器会被重定向回表单，保留错误信息和用户输入。API 客户端则会收到包含错误列表的 `422` JSON 响应。

<a name="adding-errors-after-validation"></a>
### 验证后添加错误

每条规则只检查一个字段，无法表达应用中的全部业务逻辑。例如，酒店客房是否有空房，既取决于住客选择的入住和退房日期，也取决于数据库中的已有预订。

对于此类检查，请验证规则的功能，然后在处理函数中执行其余操作。如果输入未通过检查，则返回`web.Invalid`以及该字段及其消息。用户获得与验证失败相同的响应：重定向回包含错误和用户输入的表单，或者 API 客户端的`422` JSON 响应：

```go
package bookings

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreBooking struct {
	RoomID   int64     `json:"room_id"`
	StartsOn date.Date `json:"starts_on"`
	EndsOn   date.Date `json:"ends_on"`
}

func (f *StoreBooking) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoomID, rule.Required, model.Exists[models.Room]()),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.EndsOn, rule.Required, rule.After(&f.StartsOn)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreBooking]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := model.Query[models.Booking]().
		WhereEq("room_id", form.RoomID).
		WhereLt("starts_on", form.EndsOn).
		WhereGt("ends_on", form.StartsOn).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if taken {
		return web.Invalid("starts_on", "The room is already booked for some of those dates.")
	}

	// Store the booking...

	return web.RedirectRoute("bookings.index")
}
```

要向嵌套字段添加错误，请按字段的路径命名该字段，并在其级别之间使用点，例如`items.0.quantity`。

如果您想随时收集错误，请声明`validation.Errors`并使用字段路径和针对您发现的每个问题的消息调用`Add`。一个字段可能会收到多条消息。将收集到的错误传递给`web.InvalidErrors`，Laravel 会将用户重定向回包含您添加的每个错误的表单，或者向 API 客户端提供列出错误的`422` JSON 响应。

例如，此处理函数根据其产品的库存检查订单的每个项目：

```go
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	for i, item := range form.Items {
		product, err := model.Find[models.Product](r, item.ProductID)
		if err != nil {
			return web.Fail(err)
		}

		if item.Quantity > product.Stock {
			invalid.Add(
				fmt.Sprintf("items.%d.quantity", i),
				fmt.Sprintf("Only %d are left in stock.", product.Stock),
			)
		}
	}

	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	// Store the order...

	return web.RedirectRoute("orders.index")
}
```

如果页面有[几种形式](#pages-with-several-forms)，则将错误的`Bag`设置到表单的包中，如`&web.InputError{Bag: "booking", Fields: invalid}`。

要验证查询字符串参数（例如删除错误值的搜索过滤器，或所需的 OAuth 回调参数），请使用[`r.Query`](requests.md#query-string-input)。

<a name="rules"></a>
## 可用规则

下面的部分列出了 Laravel 包含的每条规则，并按每条规则检查的值类型进行分组。规则在`go.laravel.com/validation/rule`包中。您调用将设置作为函数的规则，例如`rule.Max(100)`，并使用不带设置的规则作为值，例如`rule.Required`：

```go
func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "published")),
	)
}
```

大多数规则会跳过缺失、空白或`null`的字段，因此将`rule.Required`添加到必须有值的字段中。

<a name="text-and-choices"></a>
### 文本和选择

| 规则 | 当值为 |
| --- | --- |
| `Min(3)` | 对于`string`字段，至少包含 3 个字符的文本 |
| `Max(255)` | 对于`string`字段，最多 255 个字符的文本 |
| `In("draft", "published")` | 选择之一。当每个项目都是一个时，列表就通过了 |
| `NotIn("admin", "root")` | 没有一个选择 |
| `Confirmed` | 与`<name>_confirmation`字段相同，如`password_confirmation` |
| `Same(&f.Email)` | 与其他字段相同 |
| `Different(&f.Username)` | 与其他领域不同 |
| `Alpha` | 仅限字母，任何语言，例如`José` |
| `AlphaNum` | 任何语言的字母和数字 |
| `AlphaDash` | 任何语言的字母、数字、破折号和下划线 |
| `ASCII` | 仅限 ASCII 字符。添加到`AlphaDash`作为用户名，例如`jane_doe` |
| `Lowercase` | 已经是小写了 |
| `Uppercase` | 已经是大写了 |
| `StartsWith("+1", "+44")` | 以前缀之一开头 |
| `EndsWith(".jpg", ".png")` | 以后缀之一结尾 |
| `DoesntStartWith("_")` | 不以任何前缀开头 |
| `DoesntEndWith(".exe")` | 不以任何后缀结尾 |
| `Digits(4)` | 正好 4 位数字 |
| `DigitsBetween(4, 6)` | 4 到 6 位数字之间 |
| `MinDigits(4)` | 至少 4 位数字 |
| `MaxDigits(6)` | 最多 6 位数字 |
| `String` | 文本，用于类型`any`的字段。 `string`字段已有此规则 |

长度计算字符而不是字节，并且限制包括在内。

`In`和`NotIn`也取枚举类型的常量，如`rule.In(StatusDraft, StatusPublished)`。这些规则按照请求发送的方式比较每个常量，因此没有`MarshalText`方法的`int`枚举接受`0`和`1`。如果您选择的是`[]string`，则将切片展开到`In`，如`rule.In(kinds...)`。

<a name="sizes-and-numbers"></a>
### 尺寸和数量

| 规则 | 当值为 |
| --- | --- |
| `Min(1)` | 至少 1 |
| `Max(100)` | 最多 100 个 |
| `Between(1, 99)` | 从 1 到 99（含） |
| `Size(12)` | 正好 12 |
| `GT(&f.Minimum)` | 比其他领域更伟大 |
| `GTE(&f.Minimum)` | 大于或等于另一个字段 |
| `LT(&f.Price)` | 小于另一个字段 |
| `LTE(&f.Price)` | 小于或等于另一个字段 |
| `Decimal(2)` | 精确到小数点后 2 位的数字 |
| `DecimalBetween(2, 4)` | 小数点后 2 到 4 位的数字 |
| `MultipleOf(12)` | 12的倍数 |
| `Numeric`, `Integer`, `Boolean` | 数字、整数或布尔值，适用于类型为`any`或`string`的字段 |

大小规则`Min`、`Max`、`Between`、`Size`以及比较，通过其 Go 类型来衡量字段：`string`的字符、数字的值、切片或映射的项目以及上传的千字节。因此，标题上的`rule.Max(100)`允许 100 个字符，而`int`上最多允许 100 个字符。它们接受以文本形式发送的数字，例如表单的`"12"`。例如，此表单接受 1 到 100 件商品的订单，以及 0 到 5 的可选评级：

```go
type StoreOrder struct {
	Quantity int      `json:"quantity"`
	Rating   *float64 `json:"rating"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Rating, rule.Between(0, 5)),
	)
}
```

<a name="comparing-numeric-fields"></a>
`GT`、`GTE`、`LT`和`LTE`始终采用指向另一个字段的指针，而不是文字数字。使用`Min`、`Max`或`Between`作为固定限制。当缺少其他字段时比较会失败，因此如果客户端必须发送它，请在该字段中添加`rule.Required`：

```go
type PriceRange struct {
	Minimum int `json:"minimum"`
	Maximum int `json:"maximum"`
}

func (f *PriceRange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Minimum, rule.Required, rule.Min(0)),
		rule.Field(&f.Maximum, rule.Required, rule.GTE(&f.Minimum)),
	)
}
```

<a name="decimal-places-and-multiples"></a>
#### 小数位和倍数

`Decimal`统计用户写入的小数位数。 `rule.Decimal(2)`、`"12.50"`通过，`"12"`、`"12.5"`、`"12.500"`不通过。 `MultipleOf`精确除法，没有浮点数舍入，所以`rule.MultipleOf(0.01)`通过`"19.99"`。如果价格不能为负数，则添加`rule.Min(0)`：

```go
package products

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreProduct struct {
	Price    numeric.Decimal `json:"price"`
	Quantity int             `json:"quantity"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Price, rule.Required, rule.Decimal(2), rule.Min(0)),
		rule.Field(&f.Quantity, rule.Required, rule.MultipleOf(12)),
	)
}
```

对于金钱和其他精确金额，请将字段声明为`numeric.Decimal`而不是`float64`。 `Validate`将表单文本和 JSON 数字读取到`numeric.Decimal`中，不进行四舍五入，`float64`字段接收一个近似值。

<a name="dates-and-times"></a>
### 日期和时间

| 规则 | 当值为 |
| --- | --- |
| `Date` | 真实的日历日期，例如`2024-02-29` |
| `DateTime` | 带有秒数和 UTC 偏移量的时间戳，例如`2024-02-29T09:30:00Z` |
| `DateFormat("02/01/2006")` | 其中一种布局中的文本 |
| `Timezone` | 时区名称，如`America/Chicago` |
| `After(&f.StartsOn)` | 在另一个字段的日期或时间之后，或者在固定的`date.Date`或`time.Time`之后 |
| `AfterOrEqual(&f.StartsOn)` | 在另一个字段的日期或时间或固定的`date.Date`或`time.Time`之后 |
| `Before(&f.EndsOn)` | 在另一个字段的日期或时间之前，或在固定的`date.Date`或`time.Time`之前 |
| `BeforeOrEqual(&f.EndsOn)` | 在另一个字段的日期或时间或固定的`date.Date`或`time.Time`之前 |
| `DateEquals(&f.StartsOn)` | 与其他字段的日期或时间相同，或固定的`date.Date`或`time.Time` |
| `AfterToday` | 今天之后的约会 |
| `TodayOrAfter` | 今天或稍后的日期 |
| `BeforeToday` | 今天之前的约会 |
| `TodayOrBefore` | 今天或更早的日期 |

HTML`<input type="date">`提交一个日期，例如`2024-02-29`。将字段声明为`go.laravel.com/date`中的[`date.Date`](time.md#calendar-dates)，Laravel 将检查该值是否是真实的日历日期，如`Date`规则所做的那样。然后，您的处理函数会收到一个输入的日期：

```go
package bookings

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StoreBooking struct {
	StartsOn date.Date `json:"starts_on"`
	EndsOn   date.Date `json:"ends_on"`
}

func (f *StoreBooking) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsOn, rule.Required, rule.TodayOrAfter),
		rule.Field(&f.EndsOn, rule.Required, rule.AfterOrEqual(&f.StartsOn)),
	)
}
```

在此示例中，客人可以预订从今天或稍后开始并在开始当天或之后结束的住宿。 Laravel 将日期与应用程序时钟的 UTC 日期进行比较，因此对于世界另一个地方的用户来说，今天可能已经是明天了。今天测试可能会随着测试客户的[`TravelTo`](testing.md#time-travel)而移动。

`Timezone`接受来自 IANA 时区数据库的名称，例如`America/Chicago`或`UTC`。将字段声明为`string`，当您想显示用户所在时区的时间时，将其传递给`time.LoadLocation`。例如，`date.TodayIn(r, loc)`返回该区域的当前日期。要了解更多信息，请查看[时区](time.md#timezones)中的日期和时间指南部分。

<a name="date-times"></a>
#### 日期时间

`DateTime`需要带有秒数和 UTC 偏移量的 RFC 3339 时间戳，例如`2024-02-29T09:30:00Z`或`2024-02-29T09:30:00-05:00`。正如`DateTime`规则一样，`time.Time`字段会自行检查此格式，并且您的处理函数会及时接收该值所描述的时刻。当诸如`After`之类的规则比较两个时间戳时，它比较的是它们所描述的时刻，而不是所写的时钟时间。例如，`2024-02-29T09:30:00-05:00`在`2024-02-29T10:00:00Z`之后，因为纽约的 9:30 是 UTC 的 14:30：

```go
type StoreAppointment struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

func (f *StoreAppointment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required, rule.After(&f.StartsAt)),
	)
}
```

> [!NOTE]
> HTML`<input type="datetime-local">`提交的时间没有偏移量，例如`2024-02-29T09:30`，因此`time.Time`字段无法读取它。用`rule.DateFormat("2006-01-02T15:04")`将字段声明为`string`，并用`time.ParseInLocation`和您选择的时区在处理函数中解析它。

<a name="date-formats"></a>
#### 日期格式

`Date`和`DateTime`规则仅接受浏览器日期输入和大多数API发送的标准格式，例如`2024-02-29`。有时日期会以另一种格式出现，例如用户在纯文本输入中键入`29/02/2024`的生日。对于这些字段，请使用`DateFormat`，并按照您期望的布局，如[`time.Parse`](https://pkg.go.dev/time#pkg-constants)那样编写，例如`02/01/2006`。文本必须是完全符合该布局的真实日期，因此`02/01/2006`会拒绝`29/02/2023`和`1/02/2024`。

由于文本不是标准格式，因此将该字段声明为`string`，并在验证后将其解析为日期：

```go
package profile

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdateProfile struct {
	Birthday string `json:"birthday"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Birthday, rule.Required, rule.DateFormat("02/01/2006")),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	birthday, err := time.Parse("02/01/2006", form.Birthday)
	if err != nil {
		return web.Fail(err)
	}

	// Store the birthday...

	return web.Back()
}
```

`After`、`TodayOrAfter` 等日期比较规则会按每个字段各自的 `DateFormat` 读取日期，因此也能比较使用其他格式提交的日期。

```go
type StoreBooking struct {
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

func (f *StoreBooking) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsOn, rule.Required, rule.DateFormat("02/01/2006")),
		rule.Field(&f.EndsOn, rule.Required, rule.DateFormat("02/01/2006"), rule.After(&f.StartsOn)),
	)
}
```

<a name="formats"></a>
### 格式

| 规则 | 当值为 |
| --- | --- |
| `Email` | 电子邮件地址 |
| `URL` | `http`或`https`网址 |
| `URLSchemes("https", "wss")` | 具有其中一种方案的 URL |
| `UUID` | 连字符形式的 UUID |
| `UUIDVersion(7)` | 版本 7 的 UUID |
| `ULID` | ULID |
| `IP` | IPv4 或 IPv6 地址 |
| `IPv4` | IPv4 地址 |
| `IPv6` | IPv6 地址 |
| `MACAddress` | 一个MAC地址 |
| `HexColor` | 颜色如`#1e90ff` |
| `JSON` | JSON 文本 |
| `Base64` | 填充的 Base64 文本 |
| `Regex("^[A-Z]{3}$")` | 与模式匹配的文本 |
| `NotRegex("(?i)admin")` | 文本与模式不匹配 |

例如，此表单检查联系人的电子邮件地址、可选网站以及必须使用 HTTPS 的回调 URL：

```go
type UpdateContact struct {
	Email    string `json:"email"`
	Website  string `json:"website"`
	Callback string `json:"callback"`
}

func (f *UpdateContact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Website, rule.URL),
		rule.Field(&f.Callback, rule.URLSchemes("https")),
	)
}
```

对于IP地址，您可以将该字段声明为`netip.Addr`，而不是使用`IP`规则。 Laravel 按照规则检查值的格式，并在格式错误时显示规则的错误消息。然后，您的处理函数会收到解析后的地址。

<a name="regular-expressions"></a>
#### 正则表达式

模式使用 Go 的[`regexp`语法](https://pkg.go.dev/regexp/syntax)，没有`/`分隔符。模式匹配文本中的任何位置，因此用`^`和`$`锚定它以匹配整个值：

```go
rule.Field(&f.SKU, rule.Required, rule.Regex(`^[A-Z]{3}-[0-9]{4}$`))
```

Go 的`regexp`语法不支持环视或反向引用。

<a name="presence-and-acceptance"></a>
### 存在和接受

| 规则 | 当字段为时通过 |
| --- | --- |
| `Required` | 存在而不空。 `0`和`false`通过 |
| `Filled` | 不为空，如果存在的话 |
| `Present` | 存在，即使空着 |
| `Missing` | 缺席。即使是`null`也会失败 |
| `Prohibited` | 不存在或为空 |
| `Accepted` | `"yes"`、`"on"`、`"1"`、`1`、`true`或`"true"` |
| `Declined` | `"no"`、`"off"`、`"0"`、`0`、`false`或`"false"` |

空值是`null`、空白文本或空列表。与其他规则不同，这些规则检查缺失或为空的字段。当其中之一失败时，Laravel 会跳过该字段的后续规则。不这样做的一条规则是`Prohibited`。如果用户不应该发送的字段也格式错误，则用户会看到这两个错误。要了解有关仅在条件成立时适用的规则的更多信息，请查看[条件规则](#conditional-rules)。

使用`Accepted`作为用户必须勾选的复选框，例如接受您的服务条款。浏览器根本不会提交未选中的复选框，因此可选复选框不需要任何规则：当未选中该复选框时，其`bool`字段为`false`：

```go
package auth

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Register struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	Terms      bool   `json:"terms"`
	Newsletter bool   `json:"newsletter"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.Terms, rule.Accepted),
	)
}
```

<a name="database-records"></a>
### 数据库记录

`model.Unique`检查[模型的](models.md)表中的行是否已包含提交的值，例如已使用的 slug 或电子邮件地址。 `model.Exists`检查模型表的某些行是否具有提交的值，例如用户选择的类别的ID：

```go
type StorePost struct {
	Slug       string  `json:"slug"`
	CategoryID int64   `json:"category_id"`
	TagIDs     []int64 `json:"tag_ids"`
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.TagIDs, rule.Max(20), rule.Each(model.Exists[models.Tag]())),
	)
}
```

当省略列名称时，`model.Unique`检查与已验证字段名称匹配的列（`slug`代表`Slug`），`model.Exists`检查模型的`ID`列（`id`）。如果表单字段和列具有不同的名称，请显式传递列名称：

```go
rule.Field(&f.NewEmail, rule.Required, rule.Email, model.Unique[models.User]("email")),
rule.Field(&f.CategorySlug, rule.Required, model.Exists[models.Category]("slug")),
```

这两个规则都会根据模型的结构字段检查列名称，因此拼写错误的列会立即出现panic。

对于没有模型的表，将表名和列名传递给`rule.Unique`或`rule.Exists`：

```go
rule.Field(&f.Slug, rule.Required, rule.Max(255), rule.Unique("posts", "slug")),
rule.Field(&f.CategoryID, rule.Required, rule.Exists("categories", "id")),
```

当请求的事务中有一个时，两对规则都会在请求的事务内查询请求的[数据库](database.md)。当它们失败时，用户会看到诸如“The slug已被采取”之类的消息。和“所选类别 ID 无效。”

每条规则检查一个值。要检查列表中的每个 ID，请将`model.Exists`放在`rule.Each`内，如本例中的`TagIDs`所示。这对每个项目运行一个查询，因此用`rule.Max`限制列表可以容纳的项目数量。

比较遵循列的排序规则。当行具有`taylor@example.com`时，具有不区分大小写排序规则的 MySQL 列会找到`Taylor@example.com`，而 PostgreSQL 和 SQLite 会精确比较文本。对于在验证和存储之前需要标准化大小写的字段（例如电子邮件地址），请按照[转换输入字段](#transforming-input-fields)的描述添加`transform:"lowercase"`。如果您想保留用户的原始大小写（例如用户名或显示名称），同时仍拒绝每个数据库中不区分大小写的重复项，请在`model.Unique`或`rule.Unique`上调用`IgnoreCase()`：

```go
rule.Field(&f.Username, rule.Required, model.Unique[models.User]().IgnoreCase())
```

<a name="ignoring-a-row"></a>
#### 忽略一行

当用户更新他们的个人资料时，他们当前的电子邮件地址已经在`users`表中，因此简单的`Unique`规则将其报告为已占用。使用`Ignore`可以从检查中跳过给定的模型或 ID。在本例中，路由在[`auth.Authenticate` 中间件](authentication.md#protecting-routes)后面运行，因此`Rules`从请求中读取登录用户并忽略他们的行：

```go
package profile

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateEmail struct {
	Email string `json:"email"`
}

func (f *UpdateEmail) Rules(r *web.Request) (validation.Rules, error) {
	user := r.User[models.User]()

	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.User]().Ignore(user),
		),
	), nil
}
```

`model.Unique`的`Ignore`接受模型（值或指针）或其原始ID，并跳过与模型ID列匹配的行。在`rule.Unique`上，`Ignore`获取ID并跳过`id`列匹配的行。编辑另一条记录的页面也有同样的问题：在`PUT /teams/{team}`上，该团队自己的行已经保存了其当前名称，因此请传递该团队，就像[`RenameTeam` 表单](#adding-rules-in-the-handler)一样。

<a name="filtering-rows"></a>
#### 过滤行

有时，只有某些行应该被计算在内，例如尚未存档的类别。 `Where`将`Unique`或`Exists`规则限制为列有值的行，或者当值为`nil`时为空。例如，此规则仅接受未存档的类别：

```go
rule.Field(&f.CategoryID,
	rule.Required,
	model.Exists[models.Category]().Where("archived_at", nil),
)
```

对于`Where`无法表达的条件，`WhereGroup`采用将它们添加到[模型查询](models.md#filtering-models)（或`rule.Unique`和`rule.Exists`上的`*db.Query`）的函数。 Laravel 将条件放在括号中，因此`OrWhere`保留在其中。例如，在接受请求的`Rules`方法中，该规则接受公共类别或用户拥有的类别：

```go
user := r.User[models.User]()

categories := model.Exists[models.Category]().WhereGroup(
	func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
		return q.WhereEq("visibility", "public").OrWhereEq("owner_id", user.ID)
	},
)
```

当条件需要路由参数时，从请求构建规则。在这里，邀请的电子邮件在路由中的团队中必须是唯一的，而不是在所有团队中都是唯一的：

```go
package invitations

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreInvitation struct {
	Email string `json:"email"`
}

func (f *StoreInvitation) Rules(r *web.Request) (validation.Rules, error) {
	team, err := r.PathInt("team")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.Member]().Where("team_id", team),
		),
	), nil
}

// POST /teams/{team}/invitations
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	// Send the invitation to form.Email...

	return web.Back()
}
```

<a name="passwords"></a>
### 密码

在接受新密码的表单上使用`rule.Password`，例如注册或密码重置：

```go
package auth

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Register struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}
```

默认情况下，`rule.Password`至少需要 8 个字符。要在一处配置应用程序的密码要求，请在`bootstrap/app.go`中的`laravel.Options`上设置`Password`：

```go
return laravel.Options{
	// ...
	Password: rule.Password.Min(8).Letters().MixedCase().Numbers(),
}
```

| 方法 | 需要 |
| --- | --- |
| `Min(8)` | 至少 8 个字符 |
| `Max(64)` | 最多 64 个字符 |
| `Letters()` | 至少一个字母 |
| `MixedCase()` | 至少一个大写字母和一个小写字母 |
| `Numbers()` | 至少一个数字 |
| `Symbols()` | 至少一个符号、标点字符或空格 |

如果特定表单需要与应用程序默认值不同的要求，例如需要 12 个字符和一个符号的管理员密码，请将这些方法直接链接到该字段上的`rule.Password`：

```go
rule.Field(&f.Password, rule.Required, rule.Password.Min(12).Symbols(), hash.Password, rule.Confirmed)
```

未满足多项要求的密码会针对每一项报告一条消息。拨打`Message`将其替换为一条消息。

<a name="current-password"></a>
### 当前密码

`auth.CurrentPassword`检查该字段是否与登录用户的密码匹配。在更改用户密码或电子邮件地址的表单上使用它：

```go
package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}
```

该规则失败并显示“密码不正确”。对于密码错误和访客。它从会话中读取用户或[请求认证守卫](authentication.md#stateless-authentication)。

为每个新密码指定[`hash.Password`](hashing.md#password-length)规则，就像此表单一样。它将密码保留在 bcrypt 哈希值的 72 个字节内。

<a name="files"></a>
### 文件

要验证[上传的文件](requests.md#files)，请将其声明为`*web.Upload`字段并为该字段提供文件规则。然后，您的处理函数会在经过验证的结构中接收该文件，因此它可以存储该文件。例如，假设您的`User`模型有一个`avatar_path`列：

```go
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name   string      `json:"name"`
	Avatar *web.Upload `json:"avatar"`
	Resume *web.Upload `json:"resume"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)),
		rule.Field(&f.Resume, rule.Mimes("pdf"), rule.Max(10240)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Avatar.Store(r, storage.Use("public"), "avatars")
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{"avatar_path": path}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

当请求不发送文件时，`*web.Upload`字段为`nil`，所以可选的`Resume`字段不需要额外的规则。对于`<input type="file" name="photos[]" multiple>`，将该字段声明为`[]*web.Upload`。 `rule.Each`外的规则对文件进行计数，`rule.Each`内的规则对每个文件进行检查，如`rule.Field(&f.Photos, rule.Max(5), rule.Each(rule.Image, rule.Max(5120)))`。

| 规则 | 当字段为时通过 |
| --- | --- |
| `File` | 上传的文件 |
| `Image` | JPEG、PNG、GIF、BMP 或 WebP 图像 |
| `Mimes("pdf", "video/*")` | 这些类型之一的文件，按扩展名命名，例如`pdf`，或按 MIME 类型命名，例如任何视频的`video/*` |
| `Extensions("csv")` | 名称具有以下扩展名之一的文件 |
| `Min(10)` | 至少 10 KB 的文件 |
| `Max(2048)` | 最多 2,048 KB 的文件 |

`Image`和`Mimes`检查文件的内容，而不是用户指定的名称或浏览器声明的类型，因此重命名的可执行文件会失败`Image`。 SVG 失败了`Image`，因为 SVG 可以携带脚本。

`Extensions`只查看文件名的末尾，例如`.csv`，因此无法判断名为`contacts.csv`的文件是否真的是CSV。当格式很重要时，将`Extensions`与`Mimes`配对。

默认情况下，请求最多可达 16 MiB，最多上传 20 个文件，Laravel 在验证读取之前会拒绝较大的表单。要在路由上接受较大的文件，请查看路由指南的[请求限制](routing.md#request-limits)部分。

<a name="conditional-rules"></a>
## 条件规则

有些字段仅当另一个字段具有特定值时才重要。当客户想要送货时，需要提供送货地址，此时取货指令就没有意义。因为`Validate`在调用`Rules`之前将请求绑定到您的结构中，所以将任何 Go 条件传递给`rule.When`：

```go
type StoreShipment struct {
	Delivery    string `json:"delivery"`
	Address     string `json:"address"`
	PickupNotes string `json:"pickup_notes"`
}

func (f *StoreShipment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Delivery, rule.Required, rule.In("ship", "pickup")),
		rule.Field(&f.Address, rule.When(f.Delivery == "ship", rule.Required)),
		rule.Field(&f.PickupNotes, rule.When(f.Delivery == "ship", rule.Prohibited)),
	)
}
```

`rule.When`仅当条件为`true`时才应用其规则，当条件为`false`时跳过它们。您可以向`rule.When`传递多个规则，包括`rule.Bail`或`rule.Each`，并为条件编写任意 Go 表达式。

因为`r.Bind`将表单复选框（`"on"`、`"yes"`、`"1"`）和JSON布尔值解码为`bool`字段，所以您可以直接检查复选框字段，如`rule.When(f.Gift, rule.Required)`所示。要检查某个字段是否已发送，请将其声明为[`validation.Sometimes`](#fields-a-request-may-leave-out)并检查`f.Email.Present`。要检查可选嵌套结构指针内的字段，请首先防范`nil`：

```go
rule.Field(&f.Phone,
	rule.When(f.Billing != nil && f.Billing.Country == "US", rule.Required),
)
```

<a name="nested-objects"></a>
## 嵌套对象

有时，请求将相关字段嵌套在对象内，例如结帐的送货地址和帐单地址。 JSON 客户端将每个地址作为对象发送，如`{"shipping": {"city": "Chicago"}}`中，HTML 表单用括号命名地址的字段，如`<input name="shipping[city]">`中。 Laravel 将两者读入同一个结构中。

要验证嵌套对象，请将其声明为自己的结构，并为该结构提供自己的`Rules`方法。 Laravel 使用这些规则以及表单自己的`Rules`方法检查已验证表单中的每个`Address`：

```go
type Checkout struct {
	Email    string   `json:"email"`
	Shipping Address  `json:"shipping"`
	Billing  *Address `json:"billing"`
}

func (c *Checkout) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Email, rule.Required, rule.Email),
	)
}

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	Country string `json:"country"`
	State   string `json:"state"`
}

func (a *Address) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Street, rule.Required, rule.Max(255)),
		rule.Field(&a.City, rule.Required),
		rule.Field(&a.Country, rule.Required, rule.Size(2)),
		rule.Field(&a.State, rule.When(a.Country == "US", rule.Required)),
	)
}
```

如果送货地址缺少其城市，Laravel 会在`shipping.city`下报告错误，因此您的表单可以将其显示在正确的输入旁边。 Laravel 在每个绑定地址上运行`Address`的`Rules`方法，因此`a.Country == "US"`检查该地址所在的国家/地区。 `Billing`是一个指针，因此客户可以省略帐单地址，例如在送货地址处帐单。当请求确实包含帐单地址时，Laravel 使用相同的`Address`规则进行检查。

<a name="validating-lists"></a>
## 验证列表

许多表单都会发送列表，例如订单中的项目或帖子上的标签。具有自己的`Rules`方法的结构体切片，例如`[]OrderItem`，使用这些规则验证每个项目。对于文本、数字或其他单个值的列表，将每个项目的规则放在`rule.Each`内：

```go
type StoreOrder struct {
	Items []OrderItem `json:"items"`
	Tags  []string    `json:"tags"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required, rule.Max(50)),
		rule.Field(&f.Tags,
			rule.Max(10),
			rule.Each(rule.Required, rule.Max(50), rule.Distinct),
		),
	)
}

type OrderItem struct {
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	Cost      float64 `json:"cost"`
}

func (i *OrderItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProductID, rule.Required, model.Exists[models.Product]()),
		rule.Field(&i.Quantity, rule.Required, rule.Between(1, 99)),
		rule.Field(&i.Price, rule.GT(&i.Cost)),
	)
}
```

`rule.Each`之外的规则适用于列表本身，因此`rule.Max(10)`限制它拥有的标签数量，而`rule.Required`将拒绝空列表。 Laravel 以“点”表示法报告项目的错误，并附上该项目在列表中的位置，例如`items.2.quantity`表示第三个项目的数量，或`tags.3`表示第四个标签。表单提交带括号的列表，如`tags[]=go`或`items[0][quantity]=2`，JSON客户端发送数组。

`OrderItem`规则中的`GT(&i.Cost)`将每个商品的价格与该商品本身的成本进行比较。

| 规则 | 当列表通过时 |
| --- | --- |
| `Min(1)` | 至少有 1 件商品 |
| `Max(10)` | 最多有 10 件商品 |
| `Distinct` | 没有重复的物品，在`rule.Each`内使用时 |
| `Contains("editor")` | 包括列出的每一个值 |
| `DoesntContain("admin")` | 不包含任何列出的值 |
| `List` | 有按键`0`、`1`、`2`、依此类推 |
| `AllowedKeys("theme", "locale")` | 是一个map，其key都是这些 |
| `RequiredKeys("theme")` | 是一张包含所有这些键的映射 |

例如，用户的偏好可能以设置图的形式出现。您不想存储应用程序不知道的密钥，并且每个用户都需要一个主题。 `AllowedKeys`拒绝你不期望的键，`RequiredKeys`要求一些键存在：

```go
type UpdatePreferences struct {
	Preferences map[string]string `json:"preferences"`
}

func (f *UpdatePreferences) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Preferences,
			rule.Required,
			rule.AllowedKeys("theme", "locale"),
			rule.RequiredKeys("theme"),
		),
	)
}
```

`{"preferences": {"theme": "dark"}}`通过。按`admin`键失败`AllowedKeys`，仅发送`locale`失败`RequiredKeys`。要验证映射中的每个值，请在映射字段上使用`rule.Each`，就像处理切片一样。

<a name="contains-and-distinct"></a>
### 包含与去重校验

`Contains`、`DoesntContain`、`Distinct`精确比较项目。文本区分大小写，且`1`和`"1"`不同，因此`rule.Contains("1")`不传递JSON数字`1`。 `Distinct`报告每个重复的项目，因此`["member", "owner", "member"]`在`roles.0`和`roles.2`下出现错误：

```go
type UpdateRoles struct {
	Roles []string `json:"roles"`
}

func (f *UpdateRoles) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Roles,
			rule.Required,
			rule.Contains("member"),
			rule.DoesntContain("owner"),
			rule.Each(rule.Distinct),
		),
	)
}
```

<a name="custom-messages-and-labels"></a>
## 自定义消息和标签

每个内置规则都有一条英文消息，其中填写了字段名称，例如“电子邮件字段为必填项”。要在消息中显示不同的名称，例如“电子邮件地址”而不是“电子邮件”，请将`Label`链接到`rule.Field`。要替换规则的消息，请将`Message`链接到规则本身：

```go
type StoreUser struct {
	Email string `json:"email"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Please enter your :attribute."),
			rule.Email,
		).Label("email address"),
	)
}
```

现在，丢失的电子邮件显示为“请输入您的电子邮件地址。”，无效的电子邮件显示为“电子邮件地址字段必须是有效的电子邮件地址”。标签仅更改消息，而不更改`errors`中的字段键。

当规则的消息提到另一个字段时，它也会使用该字段的标签。例如，如果`StartsOn`有`Label("arrival date")`，`EndsOn`有`Label("departure date")`，则`EndsOn`的`After(&f.StartsOn)`规则失败，并显示“出发日期字段必须是到达日期之后的日期”。

对于使用`rule.Each`验证的列表，将`Label`链接到`rule.Each`并将`Message`链接到每个项目的规则：

```go
type StoreArticle struct {
	Tags []string `json:"tags"`
}

func (f *StoreArticle) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tags,
			rule.Max(10).Message("Choose at most :max tags."),
			rule.Each(
				rule.Required.Message("Tag #:position can't be blank."),
				rule.Distinct.Message("Tag #:position is listed twice."),
			).Label("tag"),
		),
	)
}
```

消息可以使用这些占位符：

| 占位符 | 价值 |
| --- | --- |
| `:attribute` | 字段的标签 |
| `:Attribute`, `:ATTRIBUTE` | 首字母大写或大写的标签 |
| `:min`, `:max`, `:size`, `:value`, `:digits`, `:decimal` | 规则的限制 |
| `:other`, `:date` | 规则所比较的字段的标签 |
| `:values` | 规则所比较的值 |
| `:format` | `DateFormat`的布局 |
| `:unexpected` | `AllowedKeys`拒绝的钥匙 |
| `:index`, `:position` | 列表项的索引（从 0 开始）或其位置（从 1 开始） |

即使没有规则，字段的类型也会检查其值。例如，`int`字段拒绝`"two"`，`date.Date`字段拒绝无效日期的文本。要替换该检查的消息，请将`Invalid`链接到`rule.Field`（或对于列表项为`rule.Each`）：

```go
type StoreTickets struct {
	Quantity int `json:"quantity"`
}

func (f *StoreTickets) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quantity).Invalid("Enter a whole number of tickets."),
	)
}
```

`Invalid`仅替换不适合字段类型的值的消息。您给字段的规则失败，例如`Required`或`Max`，保留自己的消息。

<a name="custom-rules"></a>
## 自定义规则

当内置规则不涵盖检查时，请编写您自己的规则。规则是具有`Validate(ctx context.Context, field validation.Field) error`方法的任何类型。返回`nil`接受该值，或返回`field.Fail`并显示消息拒绝该值。然后将该规则添加到表单的规则中，就像添加内置规则一样。您不在任何地方注册它：

```go
package rules

import (
	"context"
	"strings"

	"go.laravel.com/validation"
)

type Slug struct{}

func (Slug) Validate(ctx context.Context, field validation.Field) error {
	slug := field.String()
	if slug == "" || strings.Trim(slug, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
		return field.Fail("The :attribute field must be a slug.")
	}

	return nil
}
```

```go
rule.Field(&f.Slug, rule.Required, rule.Max(100), rules.Slug{})
```

对于仅需要一张表单的支票，您可以改为内嵌支票。 `rule.Func`将函数变成规则：

```go
rule.Field(&f.Username, rule.Func(func(ctx context.Context, field validation.Field) error {
	if field.String() == "admin" {
		return field.Fail("The :attribute is reserved.")
	}

	return nil
}))
```

`validation.Field`给出了规则需要检查的内容：

- `Value`是结构体上绑定的 Go 值，`validation.File`表示上传，或者`nil`（当字段缺失）或`null`。当编写处理多种字段类型的规则时，您也可以用`String`、`Number`或`File`来阅读。
- `Path`为字段路径，如`items.7.slug`。
- `Other("country")`返回同一结构的另一个字段。在[嵌套结构的规则](#nested-objects)、`Other("country")`中读取同一地址的国家。使用“点”表示法来访问嵌套对象，如`Other("shipping.country")`中所示。
- `Rules()` 返回为该字段声明的规则。
- `Input()`返回整个请求的输入，用于读取当前结构之外的字段，例如订单项规则内部的顶级`currency`。

`Fail`的消息可以使用`:attribute`作为字段标签，使用`:index`和`:position`作为列表中的项目。要替换特定字段上的自定义规则的消息，请用`rule.Message(rules.Slug{}, "Choose a valid :attribute.")`将规则括起来。要添加您自己的占位符，请返回一个`*validation.Failure`，由`Replace`填充它们：

```go
return &validation.Failure{
	Rule:    "slug",
	Message: "The :attribute may only hold :allowed.",
	Replace: map[string]string{"allowed": "lowercase letters, numbers, and dashes"},
}
```

与内置规则一样，自定义规则会跳过缺失、空白或`null`的字段。要也检查这些值，请为规则提供返回`true`的`Implicit() bool`方法。

<a name="querying-the-database"></a>
### 查询数据库

规则接收请求的上下文，因此它可以查询数据库或调用另一个服务。例如，此规则传递存在且未过期的优惠券代码：

```go
package rules

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
)

type ValidCoupon struct{}

func (ValidCoupon) Validate(ctx context.Context, field validation.Field) error {
	exists, err := db.Table("coupons").
		WhereEq("code", field.String()).
		WhereGt("expires_at", date.Now(ctx)).
		Exists(ctx)
	if err != nil {
		return err
	}

	if !exists {
		return field.Fail("The :attribute isn't a valid coupon.")
	}

	return nil
}
```

`db.Table`在请求的事务中有一个时，在请求的事务内查询请求的数据库。首先放置廉价规则并添加`rule.Bail`，这样已经无效的输入永远不会到达查询。按原样返回除`field.Fail`之外的任何错误，例如失败的查询。它会停止验证并到达错误处理函数，而不是显示为字段错误。

<a name="validating-data-without-a-request"></a>
## 无需请求即可验证数据

要验证不是来自 HTTP 请求的数据，例如通过控制台命令导入的 CSV 文件的每一行，请填充您的结构并将指向它的指针传递给`validation.Validate`。它直接读取结构体的字段并运行其`Rules`方法，就像`r.Validate`对表单所做的那样。 `Unique`和`Exists`查询`ctx`携带的数据库：

```go
package imports

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type ImportedUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *ImportedUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
	)
}

func checkRow(ctx context.Context, row []string) (ImportedUser, validation.Errors, error) {
	user := ImportedUser{
		Name:  row[0],
		Email: row[1],
	}

	failed, err := validation.Validate(ctx, &user)

	return user, failed, err
}
```

如果结构体没有定义`Rules`方法，或者您想使用一次性规则检查它，请将`rule.Field`参数直接传递给`validation.Validate`：

```go
failed, err := validation.Validate(ctx, &user,
	rule.Field(&user.Name, rule.Required, rule.Max(255)),
	rule.Field(&user.Email, rule.Required, rule.Email, model.Unique[models.User]()),
)
```

`Validate`按照结构声明的顺序返回失败的字段，并在行通过时返回一个空列表。非零`err`表示规则无法完成，例如数据库查询失败，而不是无效数据。如果没有请求数据，零值（例如空字符串、`nil`指针或切片）或零`time.Time`将被视为缺少`rule.Required`。

要检查命令或后台任务中的失败，请循环`failed.All`以按顺序访问每个字段及其消息，或调用`failed.Messages`以读取单个字段的消息：

```go
if err != nil {
	return err
}

for field, messages := range failed.All() {
	for _, message := range messages {
		fmt.Printf("%s: %s\n", field, message)
	}
}

emailErrors := failed.Messages("email")
```

如果您在 HTTP 处理函数内调用`validation.Validate`，则传递`r`作为上下文，并使用`web.InvalidErrors`返回任何失败。 Laravel 将浏览器重定向回有错误的表单，或者向 API 客户端提供列出错误的`422` JSON 响应：

```go
func Import(r *web.Request) *web.Response {
	user := ImportedUser{
		Name:  "Taylor",
		Email: "not-an-email",
	}

	failed, err := validation.Validate(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	if len(failed) > 0 {
		return web.InvalidErrors(failed)
	}

	// Store the user...

	return web.RedirectRoute("users.index")
}
```

<a name="testing"></a>
## 测试

测试客户端的响应包含验证错误的断言。他们从 JSON 响应或重定向后的会话中读取错误：

```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestAPostNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/posts", map[string]any{"title": "", "body": "Hello, world."}).
		AssertStatus(422).
		AssertInvalid("title").
		AssertInvalidMessage("title", "is required").
		AssertValid("body")
}
```

`AssertInvalidMessage`检查字段消息之一是否包含文本。 `AssertValid()`没有字段检查是否完全没有错误。对于[几种形式](#pages-with-several-forms)的页面，用`AssertInvalidIn("login", "email")`、`AssertInvalidMessageIn`、`AssertValidIn`检查指定包的错误。

验证失败的浏览器表单将返回到其来源页面。因此，要测试表单，请发送请求`From`该页面，然后检查重定向、错误以及 Laravel 闪现到会话的输入：

```go
import "net/url"

client.From("/posts/create").
	Post("/posts", url.Values{"title": {""}, "body": {"Hello, world."}}).
	AssertRedirectBackWithErrors("title").
	AssertSessionHasInput("body", "Hello, world.")
```

要了解更多信息，请查看测试指南的[重定向回来](testing.md#redirecting-back)部分。
