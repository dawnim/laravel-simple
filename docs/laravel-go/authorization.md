# 授权

- [简介](#introduction)
- [撰写策略](#writing-policies)
    - [授权策略响应](#denying-with-a-message)
    - [不依赖记录的授权规则](#abilities-without-a-record)
    - [访客](#guests)
    - [允许管理员执行所有操作](#allowing-administrators-everything)
    - [需要查询数据库的授权规则](#abilities-that-query-the-database)
- [检查权限](#checking-abilities)
    - [传递更多参数](#passing-more-arguments)
    - [表单请求授权](#authorizing-a-form)
    - [检查用户以外的类型](#checking-types-other-than-users)
- [与前端共享能力](#sharing-abilities-with-the-frontend)
    - [在视图中](#sharing-abilities-in-views)
    - [使用 Inertia](#sharing-abilities-with-inertia)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[身份认证](authentication.md)标识当前用户是谁，而授权则确定他们被允许执行哪些操作。例如，在博客应用程序中，任何用户都可以阅读已发布的帖子，而只有其作者可以编辑或删除它。

Laravel 将授权规则组织成策略。策略是一组函数，每个函数对应一种能力（例如更新或删除帖子），每个函数返回一个针对给定用户决定的`auth.Ability`。因为您在检查能力时调用策略函数本身，所以在编译应用程序时会捕获拼写错误的名称或错误类型的记录：

```go
if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
	return web.Fail(err)
}
```

<a name="writing-policies"></a>
## 撰写策略

把策略放在 `policies` 包中，每个模型对应一个文件。策略函数接收判断所需的记录，返回 `auth.Ability`。该函数接收上下文和已登录用户，允许操作时返回 `nil`，否则返回拒绝原因。

例如，假设每个`Post`模型存储其作者的`UserID`。 `policies/post.go`中的该策略仅允许作者更新或删除帖子：

```go
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}
```

当参数为真时，`auth.Allow`返回`nil`，否则返回否定。无需注册任何内容：无论您在何处检查能力，都导入`policies`包。

根据每个函数允许的操作及其相关模型来命名该函数。通常的名称是`ViewAnyPost`、`ViewPost`、`CreatePost`、`UpdatePost`、`DeletePost`、`RestorePost`和`ForceDeletePost`，但您可以添加您的应用程序需要的任何能力。

由于策略是一组普通函数，因此进行相同检查的功能可能会在同一文件中共享未导出的帮助程序：

```go
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(ownsPost(user, post))
	}
}

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(ownsPost(user, post))
	}
}

func ownsPost(user *models.User, post *models.Post) bool {
	return user.ID == post.UserID
}
```

<a name="denying-with-a-message"></a>
### 授权策略响应

当`auth.Allow`拒绝某项操作时，用户将获得`403`状态和默认消息“此操作未经授权”。要返回自定义拒绝消息，请随消息一起返回`auth.Deny`，或返回`nil`以允许该操作：

```go
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.ID != post.UserID {
			return auth.Deny("You do not own this post.")
		}

		return nil
	}
}
```

当您想对未经授权的用户隐藏是否存在记录时，例如另一个团队的私人项目，请返回`auth.DenyAsNotFound()`，它会返回`404`状态而不是`403`：

```go
func ViewProject(project *models.Project) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.TeamID != project.TeamID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
```

如果您需要完全不同的 HTTP 状态代码，请调用`auth.DenyWithStatus`，它会以该状态代码及其标准文本进行响应，例如`401`表示“未授权”：

```go
return auth.DenyWithStatus(401)
```

<a name="abilities-without-a-record"></a>
### 不依赖记录的授权规则

有些功能尚不涉及记录，例如创建帖子。它们的函数不带参数。用户可以在验证其电子邮件地址后创建帖子：

```go
func CreatePost() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.EmailVerifiedAt != nil)
	}
}
```

不涉及特定模型的功能（例如查看管理仪表板）位于其自己的文件中，例如`policies/admin.go`。例如，假设您的用户有一个`IsAdmin`字段：

```go
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ViewAdminDashboard() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.IsAdmin)
	}
}
```

<a name="guests"></a>
### 访客

默认情况下，Laravel 会拒绝访客`auth.Ability`而不运行它，因此该功能始终会接收用户。要自己决定来宾，请返回`auth.GuestAbility`，对于未登录的访问者，它会收到`nil`。例如，假设帖子有一个`Published`字段，因此任何人都可以查看已发布的帖子，而只有其作者可以查看草稿：

```go
func ViewPost(post *models.Post) auth.GuestAbility[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(post.Published || user != nil && user.ID == post.UserID)
	}
}
```

<a name="allowing-administrators-everything"></a>
### 允许管理员执行所有操作

有时，您可能拥有有权执行策略涵盖的每项操作的管理员。不要在每个能力中检查`IsAdmin`，而是在同一个文件中编写一个函数，用检查包装一个能力，并包装管理员可能始终执行的每个能力：

```go
func orAdmin(ability auth.Ability[models.User]) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.IsAdmin {
			return nil
		}

		return ability(ctx, user)
	}
}

func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return orAdmin(func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	})
}
```

包装器在其包装的功能之前运行，并以以下三种方式之一进行决定：

- 返回`nil`立即授予权限，而不运行包装的能力。
- 返回拒绝，例如暂停用户的`auth.Deny("Your account is suspended.")`，会立即拒绝权限。
- 调用包裹的异能让它自行决定。

因为 Laravel 在`auth.Ability`运行之前拒绝访客，所以`orAdmin`永远不会收到`nil`用户。 `auth.GuestAbility`需要一个自己的包装器来首先检查`nil`。

如果管理员可以执行除少数操作（例如永久删除帖子）之外的所有操作，请保留这些能力中的`orAdmin`：

```go
func ForceDeletePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}
```

<a name="abilities-that-query-the-database"></a>
### 需要查询数据库的授权规则

每项能力都会收到请求的 `context.Context`，因此策略可以直接查询数据库、读取时钟或调用应用服务，无需改动构造函数的签名。下面的策略只允许作者删除尚无评论的帖子。

```go
package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/models"
)

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user.ID != post.UserID {
			return auth.Deny("You do not own this post.")
		}

		commented, err := model.Query[models.Comment]().WhereEq("post_id", post.ID).Exists(ctx)
		if err != nil {
			return err
		}

		if commented {
			return auth.Deny("You can't delete a post with comments.")
		}

		return nil
	}
}
```

与其他策略一样，调用 `auth.Authorize(r, policies.DeletePost(&post))` 检查权限。若返回数据库查询失败等非授权错误，Laravel 会以 `500` 响应。

<a name="checking-abilities"></a>
## 检查权限

一旦你的策略被写入，在你的处理函数中用`auth.Authorize`或`auth.Can`检查它的能力，传递请求和你的策略函数返回的能力。

在本例中，处理函数找到带有[`model.FromRoute`](models.md#finding-a-model-from-a-route)的帖子。只有可以更新帖子的用户才能看到其编辑页面，并且帖子的页面告诉前端是否显示 **删除**  按钮：

```go
package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdatePost(&post)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	canDelete, err := auth.Can(r, policies.DeletePost(&post))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post, "canDelete": canDelete})
}
```

当用户可以采取行动时，`auth.Authorize`返回`nil`，否则返回拒绝，因此将其错误传递给`web.Fail`，以[拒绝的状态和消息](#denying-with-a-message)响应。 `auth.Can`返回`bool`，这样您就可以自己分支，并且仅在失败时返回错误，例如失败的查询，而不会在拒绝时返回错误。

对于不记录的能力，例如`CreatePost`，调用不带参数的策略函数：

```go
func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.CreatePost()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Create")
}
```

这两个函数都从上下文中读取用户，就像[`auth.User`](authentication.md#retrieving-the-logged-in-user)一样，因此它们在客人可能访问的路由上的工作方式相同。客人从`auth.Authorize`中获得`403`，从`auth.Can`中获得`false`，除非该能力是[`GuestAbility`](#guests)。您的处理函数调用的函数也可以使用它接收到的`ctx`来检查能力，如`auth.Authorize(ctx, policies.UpdatePost(&post))`中所示。

<a name="passing-more-arguments"></a>
### 传递更多参数

策略函数可以根据决策需要获取尽可能多的记录。例如，假设只有当该类别解锁时，作者才可以将帖子移至`Category`：

```go
func MovePost(post *models.Post, category *models.Category) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID && !category.Locked)
	}
}
```

检查能力时按函数顺序传递记录：

```go
if err := auth.Authorize(r, policies.MovePost(&post, &category)); err != nil {
	return web.Fail(err)
}
```

<a name="authorizing-a-form"></a>
### 表单请求授权

[表单类型](validation.md#authorizing-the-request)可以自行授权传入的请求，因此每个验证表单的处理函数都会检查相同的能力，并且不需要调用`auth.Authorize`。给表单类型一个`Authorize`方法。当能力需要模型时，例如`/posts/{post}`路由上的帖子，从该路由中查找模型并返回`auth.Authorize`的结果：

```go
package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UpdatePost struct {
	Title string `json:"title"`
}

func (UpdatePost) Authorize(r *web.Request) error {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return err
	}

	return auth.Authorize(r, policies.UpdatePost(&post))
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	// Only users who may update the post get here, with a valid form.Title...

	return web.Redirect("/posts/" + r.PathValue("post"))
}
```

`r.Validate`在验证输入之前为当前用户调用`Authorize`。可能不会更新帖子的用户会收到拒绝响应，而不是验证错误。

<a name="checking-types-other-than-users"></a>
### 检查用户以外的类型

能力可能会决定用户以外的类型，例如计划限制其项目数量的团队。用类型代替用户来编写能力：

```go
func CreateProject() auth.Ability[models.Team] {
	return func(_ context.Context, team *models.Team) error {
		return auth.Allow(team.ProjectsCount < team.ProjectLimit)
	}
}
```

`auth.Authorize` 和 `auth.Can` 只检查当前用户。要检查团队，将其传给 `auth.AuthorizeFor`。拒绝时返回 `403` 和原因，传入 `nil` 时按访客处理。以 `/teams/{team}/projects` 路由为例。

```go
func Store(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AuthorizeFor(r, &team, policies.CreateProject()); err != nil {
		return web.Fail(err)
	}

	// ...
}
```

只需要 `bool` 结果时，调用 `auth.Allows(r, &team, policies.CreateProject())`。这两个函数也可检查当前登录用户以外的用户，例如逐一检查团队成员。

在处理函数以外的代码中，`auth.AuthorizeFor` 也可检查作为参数传入的用户。队列任务、命令和处理函数可以共用同一套策略。

```go
func Publish(ctx context.Context, author *models.User, post *models.Post) error {
	if err := auth.AuthorizeFor(ctx, author, policies.UpdatePost(post)); err != nil {
		return err
	}

	return model.Update(ctx, post, db.Values{"published_at": date.Now(ctx)})
}
```

<a name="sharing-abilities-with-the-frontend"></a>
## 与前端共享能力

您的页面通常需要知道用户可能执行的操作，以便他们可以向无法编辑的人隐藏**编辑** 按钮。检查服务器上的能力并将结果传递到您的视图或Inertia页面。

<a name="sharing-abilities-in-views"></a>
### 在视图中

在服务器渲染的[视图](views.md)中，将能力传递给按钮所在的`can`函数。 `cannot`则相反。视图只能调用您为其提供的函数，因此请将您的策略函数添加到`bootstrap/app.go`中的`ViewFuncs`中，如模板指南中的[用户和能力](templates.md#users-and-abilities)部分所示。然后根据模板中的功能进行分支：

```html
{{if can (updatePost .Post)}}
    <a href="{{route "posts.edit" "post" .Post.ID}}">Edit</a>
{{end}}
```

<a name="sharing-abilities-with-inertia"></a>
### 使用 Inertia

将各项能力的 `Allowed` 方法作为 [Inertia 延迟属性](inertia.md#lazy-deferred-and-other-props)传入页面，用于控制按钮的显示。Inertia 仅在页面请求该属性时调用对应方法。若局部刷新只请求 `post`，下例中的两项检查都会跳过。

```go
func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{
		"post":       post,
		"can.update": policies.UpdatePost(&post).Allowed,
		"can.delete": policies.DeletePost(&post).Allowed,
	})
}
```

对于每个页面都需要的能力，比如用户是否可以发帖，从你的Inertia中间件的[`share`](inertia.md#shared-data)函数返回，在`bootstrap/app.go`中。带点的键添加到共享的`auth`属性，位于`auth.user`旁边：

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":                         config.From(r).App.Name,
		"auth.user":                    models.CurrentUser(r),
		"auth.permissions.post.create": policies.CreatePost().Allowed,
	}, nil
}
```

隐藏按钮不保护端点，因此该操作的处理函数仍必须调用`auth.Authorize`。

<a name="testing"></a>
## 测试

要测试处理函数的授权，请使用[`ActingAs`](authentication.md#testing)作为不同用户发送请求，并检查每个响应。该测试期望[授权策略响应](#denying-with-a-message)具备`UpdatePost`能力：

```go
package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnlyTheAuthorMayUpdateAPost(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	other := client.Create(factories.User)

	post := models.Post{UserID: author.ID, Title: "Hello", Published: true}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}

	path := "/posts/" + strconv.FormatInt(post.ID, 10)

	client.ActingAs(&other).PutJSON(path, map[string]string{"title": "Goodbye"}).
		AssertForbidden().
		AssertJSONPath("message", "You do not own this post.")

	client.ActingAs(&author).PutJSON(path, map[string]string{"title": "Goodbye"}).
		AssertRedirect(path)
}
```

能力是普通函数，单元测试可以直接传入构造好的记录，例如 `policies.UpdatePost(&post)(t.Context(), &user)`。直接调用时，`orAdmin` 等包装函数也会执行。
