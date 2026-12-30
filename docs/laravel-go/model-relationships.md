# 模型关联

- [简介](#introduction)
- [声明关系](#declaring-relationships)
    - [一对一与一对多](#has-one-and-has-many)
    - [反向一对多关联](#belongs-to)
    - [多对多关联](#belongs-to-many)
    - [一对多中取一条记录](#has-one-of-many)
    - [远程一对一与远程一对多](#has-many-through)
    - [过滤关系](#filtered-relationships)
- [查询相关模型](#querying-related-models)
- [按相关模型过滤](#filtering-by-related-models)
    - [按父模型筛选](#filtering-by-a-parent-model)
    - [按相关模型数量过滤](#filtering-by-the-number-of-related-models)
- [预加载](#eager-loading)
    - [嵌套预加载](#nested-eager-loading)
    - [限制预加载](#constraining-eager-loads)
    - [统计相关模型](#counting-related-models)
    - [总和、极值、平均值和存在性](#sums-extremes-averages-and-existence)
    - [加载到您已有的模型中](#loading-into-models-you-already-have)
    - [读取加载的关系](#reading-loaded-relationships)
- [创建和更新相关模型](#creating-related-models)
- [附加和同步中间表记录](#attaching-and-syncing-join-rows)
    - [编写中间表记录列](#writing-join-row-columns)
- [定义中间表记录模型](#defining-join-row-models)
    - [访问中间表记录属性](#accessing-join-row-attributes)
    - [直接查询中间表记录](#querying-join-rows-directly)
    - [按中间表记录列过滤和排序](#filtering-and-ordering-by-join-row-columns)
- [多态关系](#polymorphic-relationships)
    - [声明多态关系](#declaring-polymorphic-relationships)
    - [加载多态关系](#loading-polymorphic-relationships)
    - [按关系引用的模型进行过滤](#filtering-polymorphic-relationships)
    - [编写多态关系](#writing-polymorphic-relationships)
    - [多对多的多态关系](#many-to-many-polymorphic-relationships)
- [序列化关系](#serializing-relationships)

<a name="introduction"></a>
## 简介

数据库表之间常有关联。例如，博客文章属于撰写它的用户，也可以有多条评论。只需在[模型](models.md)上声明一次关联，就可以加载、筛选和创建关联模型，无须自行编写连接查询。

关系是模型的一个字段，带有命名关系类型的`model`标签。比如这个`Post`属于一个用户，有很多条评论：

```go
// models/post.go
package models

import (
	"time"

	"go.laravel.com/model"
)

type Post struct {
	model.Model

	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Votes       int64      `json:"votes" db:",default"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}
```

```go
// models/comment.go
package models

import "go.laravel.com/model"

type Comment struct {
	model.Model

	ID       int64  `json:"id"`
	PostID   int64  `json:"post_id"`
	UserID   int64  `json:"user_id"`
	Body     string `json:"body"`
	Approved bool   `json:"approved" db:",default"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
```

声明关系后，您可以在查询模型时将其[预加载](#eager-loading)。此处理函数加载帖子及其作者和评论，然后将作者和评论读取为帖子自己的字段：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().
		With("user", "comments").
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"title":    post.Title,
		"author":   post.User.Name,
		"comments": len(post.Comments),
	})
}
```

读取关系字段永远不会在幕后运行查询。你可以用`With`预先加载你需要的关系，或者直接用`model.Related`查询它们，每个查询都需要一个上下文，例如`r`。因此，您始终可以看到代码在何处与数据库对话，并且帖子循环无法悄悄地对每个帖子运行查询。

<a name="declaring-relationships"></a>
## 声明关系

每种关系都拥有一个或多个相关模型。例如，一篇文章只有一个作者，但有很多评论，那么它的`User`字段是一个指针，它的`Comments`字段是一个切片。要声明关系，请使用关系类型标记字段，并为该字段指定此表列出的类型：

| 标签 | 字段类型 | 持有 |
| --- | --- | --- |
| `model:"has_one"` | `*Profile` | 外键引用此模型的模型 |
| `model:"has_many"` | `[]Comment` | 外键引用该模型的模型 |
| `model:"belongs_to"` | `*User` | 这个外键所指的模型 |
| `model:"belongs_to_many"` | `[]Tag` | 连接表链接到该表的模型 |
| `model:"has_one_through,through=car.owner"` | `*Owner` | 该模型通过另一种关系达到，例如机械师汽车的车主 |
| `model:"has_many_through,through=environments.deployments"` | `[]Deployment` | 通过另一种关系达到的模型，例如项目环境的部署 |
| `model:"morph_to"` | `Commentable`、一个接口 | 该模型的类型和键列引用的模型，可能是多种类型之一 |
| `model:"morph_one,name=imageable"` | `*Image` | 其类型和键列引用此模型的模型 |
| `model:"morph_many,name=commentable"` | `[]Comment` | type 和 key 列引用此模型的模型 |
| `model:"morph_to_many,name=taggable"` | `[]Tag` | 多态连接表链接到该表的模型 |
| `model:"morphed_by_many,name=taggable"` | `[]Post` | 多态连接表链接到该类型的一种类型的模型 |

`morph`种是[多态关系](#polymorphic-relationships)，指的是不止一种模型，例如对帖子或视频的评论。

关系字段不是数据库列，因此查询会将字段留空，直到您请求与[预加载](#eager-loading)的关系。关系的名称是蛇形命名法中字段的名称，就像列的名称一样，因此`Comments`是`comments`，`BlogPosts`是`blog_posts`。您将该名称传递给`With`、`Has`以及本页上的其他方法。如果你拼错了关系的名称，Laravel 会出现panic并列出模型所具有的关系：

```text
model: Post has no relationship "coments": its relationships are user, comments
```

关系遵循 Laravel 的键和表命名约定。如果您的列有其他名称，您可以在标签中的类型和逗号之后命名它们，如`model:"belongs_to,foreign_key=author_id"`。

<a name="has-one-and-has-many"></a>
### 一对一与一对多

`has_many`关系将模型连接到任意数量的相关行。例如，某个用户有很多帖子，每个帖子的`user_id`列保存的是该用户的ID。默认情况下，Laravel 期望相关表上的外键是该模型的类型名称（蛇形命名法）后跟`_id`，例如`User`对应`user_id`，`BlogPost`对应`blog_post_id`。要为应用程序中的`User`模型提供帖子，请添加一个字段：

```go
// models/user.go
type User struct {
	model.Model

	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	// Other fields...

	Posts []Post `json:"posts,omitzero" model:"has_many"`
}
```

当每个用户至多有一个相关行时，`has_one`关系遵循相同的约定，例如`Profile`和`user_id`列。它的字段是一个指针，当用户没有个人资料时，该指针保持为零：

```go
Profile *Profile `json:"profile,omitzero" model:"has_one"`
```

如果相关模型的列有其他名称，或者包含除该模型 ID 之外的内容，请用`foreign_key`和`local_key`命名列。例如，此关系保存`author_email`列与用户的`email`相匹配的帖子：

```go
AuthoredPosts []Post `json:"authored_posts,omitzero" model:"has_many,foreign_key=author_email,local_key=email"`
```

<a name="belongs-to"></a>
### 反向一对多关联

`belongs_to`关系是`has_one`或`has_many`关系的另一方。它读取该模型上保存相关模型 ID 的外键列。默认情况下，外键是关系名称后跟`_id`，因此`User`读取为`user_id`。如果该列可以为空，例如帖子的`editor_id`，则将键字段设置为指针。没有编辑的帖子会加载 nil `Editor`：

```go
// models/post.go
type Post struct {
	model.Model

	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	EditorID *int64 `json:"editor_id"`

	User   *User `json:"user,omitzero" model:"belongs_to"`
	Editor *User `json:"editor,omitzero" model:"belongs_to"`
}
```

如果您的列不遵循约定，请在标签中命名它们。 `foreign_key`是该模型的列，`owner_key`是与其匹配的相关模型的列。例如，这个`Author`关系读取帖子的`author_email`列，该列保存用户的`email`而不是他们的 ID：

```go
Author *User `json:"author,omitzero" model:"belongs_to,foreign_key=author_email,owner_key=email"`
```

<a name="belongs-to-many"></a>
### 多对多关联

有些关系是双向的。例如，一个帖子可能有许多标签，每个标签可能位于许多帖子上。 `belongs_to_many`关系通过连接表链接这样的两个模型，其中每一行保存一个帖子的键和一个标签的键。声明两个模型上的关系：

```go
// models/post.go
type Post struct {
	model.Model

	ID int64 `json:"id"`
	// ...

	Tags []Tag `json:"tags,omitzero" model:"belongs_to_many"`
}
```

```go
// models/tag.go
type Tag struct {
	model.Model

	ID   int64  `json:"id"`
	Name string `json:"name"`

	Posts []Post `json:"posts,omitzero" model:"belongs_to_many"`
}
```

默认情况下，Laravel 需要连接表及其列的以下名称：

| 选项 | 默认 | 对于`Post`和`Tag` |
| --- | --- | --- |
| `table` | 两种模型的模型名称均为蛇形，按字母顺序排列，并以`_`连接 | `post_tag` |
| `parent_column` | 该模型的类型名称为蛇形，后面带有`_id` | `post_id` |
| `related_column` | 蛇形的相关模型的模型名称，后接`_id` | `tag_id` |

在[迁移](migrations.md)中创建连接表。给它的两个关键列一个唯一的索引，这样一个帖子就不能两次获得相同的标签：

```go
// database/migrations/2026_11_10_130000_create_post_tag_table.go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostTagTable(ctx context.Context) error {
	return schema.Create(ctx, "post_tag", func(table *schema.Blueprint) {
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("post_id", "tag_id")
	})
}
```

如果您的连接表或其列有其他名称，请传递标记中的选项。例如，此关系从用户列为`member_id`的`role_user`表中读取用户的角色：

```go
Roles []Role `json:"roles,omitzero" model:"belongs_to_many,table=role_user,parent_column=member_id,related_column=role_id"`
```

<a name="has-one-of-many"></a>
### 一对多中取一条记录

有时，一个模型有许多相关模型，但您通常只需要其中一个。例如，用户可能下了很多订单，而他们的帐户页面仅显示最新的订单。声明一个`has_one`字段，并在`has_many`字段旁边添加`of_many`选项：

```go
// models/user.go
type User struct {
	model.Model

	ID int64 `json:"id"`
	// ...

	Orders      []Order `json:"orders,omitzero" model:"has_many"`
	LatestOrder *Order  `json:"latest_order,omitzero" model:"has_one,of_many=latest"`
}
```

`LatestOrder`保留ID最大的订单，`of_many=oldest`选择ID最小的订单。对于尚未下订单的用户，该字段保持为零。

要按另一列进行选择，例如下订单的时间或费用是多少，请以`max:`或`min:`后命名该列。这些关系选择最近下的订单和最昂贵的订单：

```go
LatestOrder  *Order `json:"latest_order,omitzero" model:"has_one,of_many=max:placed_at"`
LargestOrder *Order `json:"largest_order,omitzero" model:"has_one,of_many=max:price"`
```

如果两个订单价格相同，Laravel 会选择 ID 较大的订单，`min:`选择 ID 较小的订单。列为 NULL 的订单永远不会被挑选。 `morph_one`和[`has_one_through`](#has-many-through)关系也接受`of_many`。

`has_one`与`of_many`的关系与任何其他`has_one`与`With`、`WithCount`和`HasWhere`的关系一样。条件适用于关系选择的顺序。例如，此查询查找最新订单仍处于待处理状态的用户，而不是有任何待处理订单的用户：

```go
waiting, err := model.Query[models.User]().
	HasWhere("latest_order", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
		return q.WhereEq("status", "pending")
	}).
	With("latest_order").
	Get(r)
```

[受约束的预加载](#constraining-eager-loads)在 Laravel 挑选订单后也适用，因此`WithWhere("latest_order", ...)`仅当每个用户的最新订单满足条款时才加载该订单。如果你想要符合条件的订单中最新的订单，比如最新支付的订单，则给关系打[`scope`](#filtered-relationships)。 Laravel 在选择顺序之前应用范围。

<a name="has-many-through"></a>
### 远程一对一与远程一对多

直通关系通过中间模型到达遥远的行。例如，一个项目可能有很多环境，每个环境可能有很多部署。 `deployments`表没有引用项目的列，但项目的部署是其环境的部署。声明一个贯穿项目环境的`has_many_through`关系：

```go
// models/project.go
type Project struct {
	model.Model

	ID   int64  `json:"id"`
	Name string `json:"name"`

	Environments []Environment `json:"environments,omitzero" model:"has_many"`
	Deployments  []Deployment  `json:"deployments,omitzero" model:"has_many_through,through=environments.deployments"`
}
```

```go
// models/environment.go
type Environment struct {
	model.Model

	ID        int64  `json:"id"`
	ProjectID int64  `json:"project_id"`
	Name      string `json:"name"`

	Deployments []Deployment `json:"deployments,omitzero" model:"has_many"`
}
```

`through`选项命名由点连接的两个关系。第一个是该模型与中间模型的关系，第二个是中间模型与相关模型的关系。每个关系都可能是`has_one`、`has_many`、`morph_one`或`morph_many`关系，但没有`of_many`。 Laravel 从这两个关系中获取键和列，因此直通关系没有键或列选项。

当最多有一个相关行时，`has_one_through`关系遵循相同的模式。例如，一名机械师拥有一辆车，一辆车有一个车主，因此机械师的`CarOwner`会经历机械师的`car`关系：

```go
// models/mechanic.go
Car      *Car   `json:"car,omitzero" model:"has_one"`
CarOwner *Owner `json:"car_owner,omitzero" model:"has_one_through,through=car.owner"`
```

要通过中间模型选择多行之一，例如项目在任何环境中的最新部署，请将[`of_many`](#has-one-of-many)放在贯穿关系本身而不是中间模型的关系上：

```go
LatestDeployment *Deployment `json:"latest_deployment,omitzero" model:"has_one_through,through=environments.deployments,of_many=latest"`
```

您可以使用`With`、`WithCount`、`Has`、`HasWhere`和`model.Related`的直通关系，就像使用`has_many`或`has_one`关系一样。它的查询连接中间表，因此您还可以按该表的列进行过滤。例如，此查询仅读取项目的生产部署：

```go
deployments, err := model.Related[models.Deployment](&project, "deployments").
	WhereEq("environments.name", "production").
	Get(r)
```

远程关联只支持读取，因为 Laravel 无法判断新部署应归属哪个环境。要创建部署，请通过所属环境调用 `model.CreateRelated(r, &environment, &deployment, "deployments")`。通过远程关联调用 `model.CreateRelated` 会触发 panic。

<a name="filtered-relationships"></a>
### 过滤关系

有时您需要一种仅包含某些相关行的关系。例如，用户的个人资料页面可能只列出他们发布的帖子，而管理页面可能只需要用户管理的角色。在相关模型上编写一个添加条件的方法，形状像[范围](models.md#scopes)，并在未过滤关系旁边的关系的`scope`选项中命名该方法：

```go
// models/post.go
func (Post) Published(q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereNotNull("published_at")
}
```

```go
// models/user.go
type User struct {
	model.Model

	ID int64 `json:"id"`
	// ...

	Posts          []Post `json:"posts,omitzero" model:"has_many"`
	PublishedPosts []Post `json:"published_posts,omitzero" model:"has_many,scope=Published"`
}
```

`PublishedPosts`与任何其他`has_many`关系一样工作，但它只读取已发布的帖子。 `model.Related`、`With`、`WithCount`、`Has`、`HasWhere`、`DoesntHave`、[聚合值](#sums-extremes-averages-and-existence)也同样。例如，此查询检索已发布帖子的每个用户以及那些已发布的帖子：

```go
authors, err := model.Query[models.User]().WithRequired("published_posts").Get(r)
```

除`morph_to`之外的每一种关系都接受`scope`。如果标签命名了一个不存在的方法，或者一个不接受并返回相关模型的构建器的方法，那么 Laravel 在您第一次使用该关系时会出现panic，并命名它期望的方法。

<a name="filtering-join-row-columns"></a>
#### 过滤中间表记录列

`belongs_to_many`范围还可以按连接表的列进行过滤。例如，此范围保留`role_user`行拥有级别`admin`的角色：

```go
// models/role.go
func (Role) Administered(q *model.Builder[Role]) *model.Builder[Role] {
	return q.WhereEq("role_user.level", "admin")
}
```

```go
// models/user.go
AdminRoles []Role `json:"admin_roles,omitzero" model:"belongs_to_many,table=role_user,scope=Administered"`
```

<a name="creating-and-updating-through-filtered-relationships"></a>
#### 通过过滤关系创建和更新

通过过滤关联写入数据时，作用域条件涉及的列需要手动赋值。例如，未设置 `PublishedAt` 时，`model.CreateRelated(r, &user, &post, "published_posts")` 创建的是草稿。类似地，`model.AttachTo(r, &user, "admin_roles", role.ID)` 插入中间表记录时会使用 `level` 的默认值。要授予管理员等级，请通过 [`model.AttachWith`](#writing-join-row-columns) 指定等级。

```go
err := model.AttachWith(r, &user, map[int64]db.Values{
	role.ID: {"level": "admin"},
}, "admin_roles")
```

当您通过过滤的`belongs_to_many`关系[同步中间表记录](#attaching-and-syncing-join-rows)时，`model.Detach`、`Sync`、`Toggle`和`UpdateJoinRow`仅更改范围保留的角色的中间表记录。因此，此调用替换了用户的管理员角色，并保留了他们的其他角色：

```go
_, err := model.Sync(r, &user, "admin_roles", form.RoleIDs)
```

由于用户的每个角色只有一个`role_user`行，因此附加用户已在另一级别拥有的角色在连接表的唯一索引上会失败。要提升现有成员资格，请通过未过滤的关系更新其中间表记录：

```go
err := model.UpdateJoinRow(r, &user, role.ID, db.Values{"level": "admin"}, "roles")
```

<a name="combining-filters-with-other-relationships"></a>
#### 将过滤器与其他关系相结合

无论您在何处使用该关系，该范围都适用，因此您可以将其与[`of_many`](#has-one-of-many)和[通过关系](#has-many-through)结合起来：

```go
// Picks the latest published post...
LatestPublishedPost *Post `json:"latest_published_post,omitzero" model:"has_one,of_many=latest,scope=Published"`

// Reads only the comments on the user's published posts...
PublishedComments []Comment `json:"published_comments,omitzero" model:"has_many_through,through=published_posts.comments"`
```

通过过滤关联查找模型的[嵌套路由](models.md#nested-models)也只会返回符合条件的行，例如 `model.Related[models.Post](&user, "published_posts").FromRoute(r)`。

<a name="querying-related-models"></a>
## 查询相关模型

`model.Related` 创建一个限定在关联范围内的[模型查询](models.md#retrieving-models)。例如，`model.Related[models.Post](user, "posts")` 只查询该用户的文章。如果 `User` 上只有一个返回 `Post` 的关联，可以省略关联名。下面的处理函数按时间倒序返回已登录用户的草稿。

```go
func Drafts(r *web.Request) *web.Response {
	user := r.User[models.User]()

	drafts, err := model.Related[models.Post](user).
		WhereNull("published_at").
		Latest().
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(drafts)
}
```

如果 `User` 同时定义了 `Posts` 和 `PublishedPosts`，就要指定关联名。例如，可以只统计已发布文章的数量，同时从全部文章中删除不受欢迎的文章。

```go
count, err := model.Related[models.Post](user, "published_posts").Count(r)

deleted, err := model.Related[models.Post](user, "posts").WhereLt("votes", -10).Delete(r)
```

Laravel 将您的条件与保留该用户帖子的条件连接为`and`。您用`OrWhere`添加的条件将改为用`or`连接，并且也会匹配其他用户的帖子。要将条件与`or`组合，请将其放入`WhereGroup`中。例如，此查询读取用户的热门帖子及其标题为“Hello”的帖子，而不是其他用户的帖子：

```go
posts, err := model.Related[models.Post](user, "posts").
	WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereGt("votes", 100).OrWhereEq("title", "Hello")
	}).
	Get(r)
```

`model.Related`适用于除`morph_to`之外的各种关系。通过`belongs_to_many`关系，查询通过连接表读取相关模型。例如，此查询按字母顺序读取帖子的标签：

```go
tags, err := model.Related[models.Tag](&post).OrderBy("name").Get(r)
```

<a name="filtering-by-related-models"></a>
## 按相关模型过滤

有时您只需要具有相关模型的模型。例如，作者页面可能仅列出撰写帖子的用户。将关系传递给`Has`。要查找未发帖的用户，请使用`DoesntHave`：

```go
authors, err := model.Query[models.User]().Has("posts").Get(r)

lurkers, err := model.Query[models.User]().DoesntHave("posts").Get(r)
```

要保留相关模型符合单个条件的模型而不编写回调，请使用`WhereRelation`或`WhereRelationEq`。这些查询查找撰写了超过 10 票的帖子或已发布帖子的用户：

```go
popular, err := model.Query[models.User]().
	WhereRelation("posts", "votes", ">", 10).
	Get(r)

publishers, err := model.Query[models.User]().
	WhereRelationEq("posts", "published", true).
	Get(r)
```

当过滤器需要多个条件、范围或`morph_to`关系时，请使用`HasWhere`。它采用一个函数来接收相关模型的构建器并向其查询添加子句：

```go
popular, err := model.Query[models.User]().
	HasWhere("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereGt("votes", 10).WhereNotNull("published_at")
	}).
	Get(r)
```

`DoesntHaveWhere`、`WhereDoesntHaveRelation` 和 `WhereDoesntHaveRelationEq` 用于筛选不存在符合条件的关联记录的模型。以下示例按文章筛选用户。

| 方法 | 保留具有的模型 |
| --- | --- |
| `Has("posts")` | 至少一篇帖子 |
| `WhereRelation("posts", "votes", ">", 10)` | 至少有一篇符合条件的帖子 |
| `HasWhere("posts", query)` | 至少有一篇帖子与`query`匹配 |
| `DoesntHave("posts")` | 没有帖子 |
| `WhereDoesntHaveRelation("posts", "status", "=", "flagged")` | 没有符合条件的帖子，包括没有帖子 |
| `DoesntHaveWhere("posts", query)` | 没有与 `query` 匹配的文章，包括没有文章的用户 |

一个带点的名字依次浏览每一个关系。例如，`Has("posts.comments")`保留帖子至少有一条评论的用户，`WhereRelationEq("posts.tags", "name", "go")`保留帖子标记为`go`的用户。

这些方法中的每一个都用`and`将其条件与其前面的条件连接起来。要与`or`连接，请使用`OrHas`、`OrDoesntHave`、`OrWhereRelation`、`OrWhereRelationEq`、`OrWhereDoesntHaveRelation`、`OrWhereDoesntHaveRelationEq`、`OrHasWhere`或`OrDoesntHaveWhere`。例如，此查询查找撰写了超过 10 票的帖子或拥有`laravel.com`地址的用户：

```go
users, err := model.Query[models.User]().
	WhereLike("email", "%@laravel.com", false).
	OrWhereRelation("posts", "votes", ">", 10).
	Get(r)
```

<a name="filtering-by-a-parent-model"></a>
### 按父模型筛选

要查询某位用户的文章，请将用户指针传给 `WhereBelongsTo`。Laravel 会读取 [`belongs_to` 关联](#belongs-to)上的键，查询中无需写出外键名。如果 `Post` 只有一个指向 `User` 的父关联，也可以省略关联名。

```go
posts, err := model.Query[models.Post]().WhereBelongsTo(&user).Get(r)
```

如果 `Post` 的 `User` 和 `Editor` 两个关联都指向 `User` 模型，请在用户指针之后传入关联名。例如，用 `"user"` 查询该用户撰写的文章。

```go
posts, err := model.Query[models.Post]().WhereBelongsTo(&user, "user").Get(r)
```

要查找用户撰写或编辑过的文章，可以继续调用 `OrWhereBelongsTo` 并传入 `"editor"` 关联。

```go
posts, err := model.Query[models.Post]().
	WhereBelongsTo(&user, "user").
	OrWhereBelongsTo(&user, "editor").
	Get(r)
```

<a name="filtering-by-the-number-of-related-models"></a>
### 按相关模型数量过滤

当检查一个相关模型还不够时，例如对于仅列出撰写了三个或更多帖子的用户的排行榜，请传递`HasCount`关系、运算符和计数。 Laravel 将每个用户的帖子数量与计数进行比较：

```go
prolific, err := model.Query[models.User]().HasCount("posts", ">=", 3).Get(r)
```

要仅计算某些相关模型，请使用`HasCountWhere`，它还采用一个向相关模型的查询添加子句的函数。此查询查找至少拥有 3 个帖子且每个帖子的投票数超过 10 票的用户：

```go
popular, err := model.Query[models.User]().
	HasCountWhere("posts", ">=", 3, func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereGt("votes", 10)
	}).
	Get(r)
```

你传递给`HasWhere`的函数也可能算在内。例如，此查询查找帖子中至少有 5 条评论的用户：

```go
discussed, err := model.Query[models.User]().
	HasWhere("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.HasCount("comments", ">=", 5)
	}).
	Get(r)
```

运算符可以是`=`、`<>`、`<`、`<=`、`>`或`>=`。如果零满足比较，如`HasCount("posts", "<", 3)`，查询还保留完全没有帖子的用户。

排行榜还会首先列出最多产的作者。 `OrderByCountDesc`按照每个模型有多少个相关模型对模型进行排序，`OrderByCount`从最少的模型开始排序。没有发帖的用户算作零。此查询检索帖子最多的 10 个用户，并按名称对具有相同计数的用户进行排序：

```go
busiest, err := model.Query[models.User]().
	OrderByCountDesc("posts").
	OrderBy("name").
	Limit(10).
	Get(r)
```

[过滤关系](#filtered-relationships)只统计满足作用域条件的行，因此 `OrderByCountDesc("published_posts")` 会按用户已发布的文章数降序排列。也可以按关联记录的[总和、平均值、最小值或最大值](#sums-extremes-averages-and-existence)排序。

<a name="eager-loading"></a>
## 预加载

假设一个页面列出了 25 个帖子，每个帖子都有作者的名字。如果您在循环中找到每个帖子的作者，则需要运行 26 个查询：一个针对帖子，一个针对每位作者。预加载只需要两次查询。将关系的名称传递给`With`，Laravel 将关系加载到查询返回的每个模型中：

```go
posts, err := model.Query[models.Post]().With("user").Latest().Get(r)
if err != nil {
	return web.Fail(err)
}

for _, post := range posts {
	fmt.Println(post.Title, "by", post.User.Name)
}
```

首先运行对帖子的查询。然后，另一个查询会加载所有这些帖子的作者，Laravel 将每个作者放入其帖子的`User`字段中。要加载多个关系，请为每个关系命名，如`With("user", "comments")`中所示。无论有多少帖子，每个关系都会运行一个查询。

`With`适用于所有读取模型的方法，包括`Get`、`First`、`Find`、`Sole`、`ChunkByID`、`LazyByID`和[分页器](pagination.md)。

<a name="nested-eager-loading"></a>
### 嵌套预加载

有时您还需要相关模型的关系，例如帖子中每个评论的作者。要加载它们，请用点连接关系名称。此查询加载每个帖子的作者、每个帖子的评论以及每个评论的作者：

```go
posts, err := model.Query[models.Post]().With("user", "comments.user").Get(r)
```

每个级别运行一个查询，因此本示例运行四个查询：帖子、作者、评论以及评论的作者。

<a name="constraining-eager-loads"></a>
### 限制预加载

预加载时可以只取部分关联记录。例如，作者列表只需显示每位作者最近发布的三篇文章。使用 `WithWhere` 可以筛选、排序或限制预加载的记录。第一个参数是关联名称，第二个参数是接收关联模型查询构造器并追加查询条件的函数。

```go
users, err := model.Query[models.User]().
	WithWhere("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereNotNull("published_at").Latest("published_at").Limit(3)
	}).
	Get(r)
```

`Limit` 和 `Offset` 分别应用于每位作者的文章，因此每人最多返回三篇。限制数量时还应指定排序方式，以确定每位作者显示哪些文章。

回调中的构造器本身也是模型查询，可以继续调用 `With` 加载更深一层的关联。例如，下面的查询加载每位作者最新发布的三篇文章，以及这些文章中审核通过的评论。

```go
users, err := model.Query[models.User]().
	WithWhere("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.
			WhereNotNull("published_at").
			Latest("published_at").
			Limit(3).
			WithWhere("comments", func(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
				return q.WhereEq("approved", true)
			})
	}).
	Get(r)
```

传给 `WithWhere` 的名称含点号时，条件只应用于最后一层关联，之前的每一层都会完整加载。例如，`WithWhere("posts.comments", ...)` 会加载每位用户的所有文章，但只加载符合条件的评论。

即使没有文章满足条件，`WithWhere` 也会保留所有用户。要预加载文章并排除没有文章的用户，请使用 `WithRequired("posts")`。要只保留至少发布了一篇文章的用户，并且只加载已发布的文章，请使用 `WithRequiredWhere`。

```go
authors, err := model.Query[models.User]().
	WithRequiredWhere("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereNotNull("published_at")
	}).
	Get(r)
```

<a name="counting-related-models"></a>
### 统计相关模型

有时您需要知道有多少个相关模型而不加载它们。例如，帖子列表可能会显示每个帖子有多少评论。给模型一个以关系命名的指针字段，后跟`Count`，并标记字段`model:"count"`：

```go
// models/post.go
type Post struct {
	// ...

	Comments      []Comment `json:"comments,omitzero" model:"has_many"`
	CommentsCount *int      `json:"comments_count,omitzero" model:"count"`
}
```

当查询不计算评论时，将`*int`与`omitzero`一起使用会将`comments_count`排除在JSON响应之外，而加载的计数为零仍然编码为`"comments_count": 0`。如果您不序列化模型或不需要区分卸载计数与零，则可以使用普通的`int`。

然后将关系传递给`WithCount`，Laravel 设置每个帖子的`CommentsCount`字段：

```go
posts, err := model.Query[models.Post]().WithCount("comments").Get(r)
if err != nil {
	return web.Fail(err)
}

for _, post := range posts {
	fmt.Println(post.Title, "has", *post.CommentsCount, "comments")
}
```

如果只统计部分相关模型，请使用`WithCountWhere`。与`WithWhere`一样，它采用一个向相关模型的查询添加子句的函数。例如，此查询计算每个帖子的已批准评论：

```go
posts, err := model.Query[models.Post]().
	WithCountWhere("comments", func(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
		return q.WhereEq("approved", true)
	}).
	Get(r)
```

<a name="sums-extremes-averages-and-existence"></a>
### 总和、极值、平均值和存在性

除了计算相关模型之外，Laravel 还可以在不加载相关模型的情况下对相关模型的列进行求和、求平均值或选取最大或最小值。例如，作者目录可能会显示每个作者在其帖子中的总投票以及他们上次发布的时间。为模型的每个值提供一个字段，并使用函数、关系和相关模型的列标记该字段：

```go
// models/user.go
type User struct {
	model.Model

	ID int64 `json:"id"`
	// ...

	Posts         []Post     `json:"posts,omitzero" model:"has_many"`
	PostsVotes    *int64     `json:"posts_votes,omitzero" model:"sum=posts.votes"`
	LastPublished *time.Time `json:"last_published,omitzero" model:"max=posts.published_at"`
	HasPosts      *bool      `json:"has_posts,omitzero" model:"exists=posts"`
}
```

然后将关系和列传递给`WithSum`、`WithAvg`、`WithMin`或`WithMax`。检查是否存在相关模型，将关系传递给`WithExists`：

```go
users, err := model.Query[models.User]().
	WithSum("posts", "votes").
	WithMax("posts", "published_at").
	WithExists("posts").
	Get(r)
if err != nil {
	return web.Fail(err)
}

for _, user := range users {
	if user.PostsVotes != nil {
		fmt.Println(user.Name, "has", *user.PostsVotes, "votes")
	}
}
```

每个函数都需要一个可以保存其结果的类型的字段。带有`omitzero`的指针字段保持为零，并且当查询未加载它们时，它们会被排除在 JSON 响应之外，并且纯值类型也可以工作。下表列出了每个标签的字段类型，以及当用户没有帖子时该字段保存的值：

| 标签 | 领域 | 无相关模型 |
| --- | --- | --- |
| `sum=posts.votes` | 指向整数或浮点（或值类型）的指针 | 值类型为`nil`或`0` |
| `avg=posts.votes` | 一个浮点数，通常是`*float64` | `nil` |
| `min=posts.votes`, `max=posts.votes` | 列的类型，通常是指向它的指针 | `nil`，即零值 |
| `exists=posts` | `*bool`（或`bool`） | `false`（`*bool`非零） |

无论有多少用户，每个聚合都会运行一个查询。如果模型没有聚合字段，Laravel 会出现panic并命名要添加的标签。要仅聚合一些相关行，例如对已发布帖子的投票，请聚合[过滤关系](#filtered-relationships)，如`sum=published_posts.votes`。

要按聚合值排序，可以将关系名和列名传入 `OrderBySum`、`OrderByAvg`、`OrderByMin` 或 `OrderByMax`。在方法名后加上 `Desc` 即可降序排列。没有关联记录的模型，其总和为 `0`，平均值、最小值和最大值为 `NULL`。若要排除这些模型，请添加 `Has`。

```go
topAuthors, err := model.Query[models.User]().
	WithSum("posts", "votes").
	OrderBySumDesc("posts", "votes").
	Limit(10).
	Get(r)
```

<a name="loading-into-models-you-already-have"></a>
### 加载到您已有的模型中

有时您已经有了一个模型，例如路由中的用户，然后需要它的关系。将模型与关系名称一起传递给`model.Load`，关系名称可能是点名称，就像您传递给`With`的名称一样：

```go
func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &user, "posts.comments", "profile"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
```

要将关系加载到模型切片中，请使用`model.LoadMany`。与`With`一样，它为每个关系运行一个查询，无论切片包含多少个模型：

```go
err := model.LoadMany(r, users, "posts", "profile")
```

对于[约束负载](#constraining-eager-loads)，传递`model.LoadWhere`或`model.LoadManyWhere`一个函数，该函数将子句添加到相关模型的查询中，就像传递`WithWhere`一样。例如，个人资料页面可能仅显示用户最近发布的五个帖子：

```go
err := model.LoadWhere(
	r,
	&user,
	"posts",
	func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereNotNull("published_at").Latest("published_at").Limit(5)
	},
)
```

与`WithWhere`一样，`LoadManyWhere`中的`Limit`适用于每个模型的相关模型，因此切片中的每个用户最多可以发布五个帖子。

`Load` 和 `LoadMany` 会替换关联字段中的值。要保留已经加载的关联，可使用 `model.LoadMissing` 或 `model.LoadManyMissing`。下面的函数为文章列表加载作者。如果某篇文章之前加载过作者，即便当时没有查到作者，也会跳过该篇。

```go
func withAuthors(ctx context.Context, posts []models.Post) error {
	return model.LoadManyMissing(ctx, posts, "user")
}
```

使用点号指定嵌套关联时，各层都会跳过已经加载的关联。例如，`model.LoadManyMissing(r, users, "posts.comments")` 先为尚未加载文章的用户加载文章，再为所有尚未加载评论的文章加载评论，包括之前已加载的文章。

<a name="loading-counts-and-aggregates"></a>
#### 加载计数和聚合

您还可以计算相关模型或为您已有的模型计算[聚合他们的列](#sums-extremes-averages-and-existence)。 `model.LoadCount`设置模型的计数字段，与查询中的`WithCount`相同，`model.LoadSum`、`LoadAvg`、`LoadMin`、`LoadMax`、`LoadExists`设置聚合字段。例如，此处理函数显示路由中的用户及其`PostsCount`及其帖子的总票数：

```go
func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.LoadCount(r, &user, "posts"); err != nil {
		return web.Fail(err)
	}

	if err := model.LoadSum(r, &user, "posts", "votes"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
```

这些函数一次加载到一个模型中。当你读取多个模型时，可以在查询中添加`WithCount`和其他聚合，这样一个查询就可以统计出每个模型的相关模型。

<a name="reading-loaded-relationships"></a>
### 读取加载的关系

加载关系后，其字段将保存相关模型，因此您可以像读取任何其他字段一样读取它们：`post.User`是`*User`，`post.Comments`是`[]Comment`，您可以在其中范围：

```go
post, err := model.Query[models.Post]().With("user", "comments").FromRoute(r)
if err != nil {
	return web.Fail(err)
}

fmt.Println(post.Title, "by", post.User.Name)

for _, comment := range post.Comments {
	fmt.Println(comment.Body)
}
```

<a name="checking-whether-a-relationship-is-loaded"></a>
#### 判断关联是否已加载

要在没有编辑者的文章旁显示「暂无编辑者」，只检查 `post.Editor` 是否为 `nil` 还不够。文章可能确实没有编辑者，也可能是查询没有加载这个关联。请将传给 `With` 的关联名传给 `RelationLoaded` 来区分这两种情况。

```go
if !post.RelationLoaded("editor") {
	return
}

if post.Editor == nil {
	fmt.Println("No editor")
} else {
	fmt.Println("Edited by", post.Editor.Name)
}
```

`RelationLoaded` 读取 `model.Model` 在每条记录上保存的状态，不会发起查询。对于 `comments.user` 这样的嵌套关联，请在评论上调用 `comment.RelationLoaded("user")`。如果文章没有评论，加载 `comments` 后会得到空切片，`post.RelationLoaded("comments")` 返回 `true`。

加载计数或聚合值不会加载关联本身。例如，`WithCount("comments")` 会设置 `CommentsCount`，并让 `Comments` 保持 `nil`，因此 `LoadMissing` 仍会加载评论。

使用 `model.Update` 或 `model.Save` 修改 `editor_id` 后，`LoadMissing` 会保留之前加载的结果，即使当时没有查到编辑者。要读取新的编辑者，请调用 `model.Load(r, &post, "editor")` 或[刷新文章](models.md#reloading-from-the-database)。如果已持有新的编辑者模型，可以通过[关联模型](#creating-related-models)同时更新两个字段。

> [!WARNING]
> 通过未加载的关联读取属性会解引用 nil 指针并触发 panic，例如查询时未指定 `With("user")`，之后却访问 `post.User.Name`。遍历未加载的 `has_many` 关联不会触发 panic，但也不会找到任何模型。如果页面漏写 `With("comments")`，就会显示零条评论。

<a name="creating-related-models"></a>
## 创建和更新相关模型

读者评论文章时，新评论的 `post_id` 应指向该文章。`model.CreateRelated` 会在创建评论之前设置 `post_id`。可以显式指定关联名，如 `model.CreateRelated(r, &post, &comment, "comments")`。如果 `Post` 只有一个可写入评论的关联，在请求参数之后传入文章和评论即可。

```go
type StoreComment struct {
	Body string `json:"body"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	comment := models.Comment{UserID: r.User[models.User]().ID, Body: form.Body}
	if err := model.CreateRelated(r, &post, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

创建后，`comment` 会持有新 ID 和 `post_id`。如果关联声明了自定义键（如 `foreign_key=author_email,local_key=email`），Laravel 会设置相应的列。`model.CreateRelated` 支持 `has_one`、`has_many`、`morph_one`、`morph_many` 和使用中间表的关联。

如需先设置外键、稍后再保存评论，请使用 `model.Relate(&post, &comment)`。也可以写明关联名，例如 `model.Relate(&post, &comment, "comments")`。`Relate` 不写入数据库，因此无法通过中间表建立关联。

通过 `belongs_to_many` 关联创建记录时，`model.CreateRelated` 会在同一事务中插入关联模型及中间表记录。例如，下面的代码创建标签并将其关联到文章。若插入中间表记录失败，新建标签也会回滚。

```go
tag := models.Tag{Name: "Go"}
if err := model.CreateRelated(r, &post, &tag); err != nil {
	return web.Fail(err)
}
```

一次创建多个关联模型时，请将切片传给 `model.CreateManyRelated`。可以在切片后指定关联名，如 `model.CreateManyRelated(r, &post, tags, "tags")`。与 [`model.CreateMany`](models.md#creating-many-models) 一样，全部模型在同一事务中创建，任一插入失败都会回滚。

```go
tags := []models.Tag{{Name: "Go"}, {Name: "Laravel"}}
if err := model.CreateManyRelated(r, &post, tags); err != nil {
	return web.Fail(err)
}
```

与 `model.Create` 一样，通过关联创建的每个模型都会执行 `Creating` [钩子](models.md#hooks)并派发 `model.Created` [事件](models.md#events)。

在 `belongs_to` 关联中，外键位于当前写入的模型上。设置文章作者时，将用户传给 `model.Associate`。它会将文章的 `user_id` 设为用户 ID，并在 `User` 字段中放入用户副本，读取 `post.User` 时无需再次查询。随后正常创建文章即可。

```go
post := models.Post{Title: "Release notes"}
model.Associate(&post, r.User[models.User](), "user")

if err := model.Create(r, &post); err != nil {
	return web.Fail(err)
}
```

如果 `Post` 只有一个指向 `User` 的父关联，调用 `model.Associate` 时可省略 `"user"`。

```go
model.Associate(&post, r.User[models.User]())
```

要修改已有文章的作者，请关联新作者，然后使用 [`model.Save`](models.md#saving-every-column) 保存文章。

```go
model.Associate(&post, &author)

if err := model.Save(r, &post); err != nil {
	return web.Fail(err)
}
```

<a name="attaching-and-syncing-join-rows"></a>
## 附加和同步中间表记录

`has_many` 将外键保存在关联表中，`belongs_to_many` 则通过中间表保存关联，例如 `posts` 和 `tags` 之间的 `post_tag`。`model` 包提供建立、解除、同步和切换关联的函数。

将标签传给 `model.Attach` 即可将它关联到文章。Laravel 会查找文章上唯一指向标签的中间表关联。例如，标签选择器可以在每次点击时通过 `/posts/{post}/tags/{tag}` 路由为文章添加一个标签。

```go
func AddTag(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	tag, err := model.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Attach(r, &post, tag); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

`Attach` 接收已保存的模型或其指针，例如 `model.Attach(r, &post, tag1, tag2)` 或 `model.Attach(r, &post, tags...)`。即使标签已关联，该方法也会尝试插入中间表记录，此时唯一索引会使插入失败。

如果文章可能已经关联了部分标签，请使用 `model.AttachMissing` 只添加缺少的标签。例如文章已有 `tutorial` 标签时，下列调用只添加 `release`，并保留所有已有标签。

```go
changes, err := model.AttachMissing(r, &post, tutorial, release)
```

`changes.Attached` 包含本次添加的模型。

若只需解除关联并保留关联模型，请将模型传给 `model.Detach`。返回值是删除的中间表记录数。

```go
removed, err := model.Detach(r, &post, tag)
```

当多个关联都指向标签时，需指定关联名，如 `model.AttachTo(r, &post, "tags", tag)`。手头只有 ID 或 UUID 时，同样使用带关联名的方法。传入 ID 时，`changes.Attached` 包含 ID。

```go
err := model.AttachTo(r, &post, "tags", tag.ID)
changes, err := model.AttachMissingTo(r, &post, "tags", ids...)
removed, err := model.DetachFrom(r, &post, "tags", tag.ID)
```

如果表单提交的是完整的关联列表，例如作者编辑文章时选择的全部标签，请使用 `model.Sync`。它会在事务中添加缺失的关联，并移除不在列表中的已有关系。同步空列表即可解除所有标签关联。

```go
type PostTags struct {
	TagIDs []int64 `json:"tag_ids"`
}

func (f *PostTags) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TagIDs, rule.Max(20), rule.Each(model.Exists[models.Tag]())),
	)
}

func UpdateTags(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostTags]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Sync(r, &post, "tags", form.TagIDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

要反转某些模型的关联状态，即移除已有的关联并建立缺少的关联，请使用 `model.Toggle`。

```go
_, err := model.Toggle(r, &post, "tags", []int64{tutorial.ID, release.ID})
```

`Sync` 和 `Toggle` 都返回 `model.Changes`，其中 `Attached` 和 `Detached` 分别列出新建和解除关联的 ID，`Updated` 列出已更新的[中间表记录](#writing-join-row-columns)对应的 ID。例如，可以通知每个新增标签的关注者。

```go
changes, err := model.Sync(r, &post, "tags", form.TagIDs)
if err != nil {
	return web.Fail(err)
}

if len(changes.Attached) > 0 {
	// Notify the followers of the new tags...
}
```

<a name="writing-join-row-columns"></a>
### 编写中间表记录列

中间表常常还需要保存两个键以外的数据。例如，用户在各角色中可能有不同等级，因此 `role_user` 除了 `user_id` 和 `role_id` 之外还有 `level` 列。管理员分配角色时也会设置等级。`model.AttachWith` 和 `model.SyncWith` 接收一个映射，其中键为关联模型的 ID，值为对应中间表记录的列值。

```go
type GrantRole struct {
	RoleID int64  `json:"role_id"`
	Level  string `json:"level"`
}

func (f *GrantRole) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleID, rule.Required, model.Exists[models.Role]()),
		rule.Field(&f.Level, rule.Required, rule.In("owner", "member")),
	)
}

func Grant(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[GrantRole]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.AttachWith(r, &user, map[int64]db.Values{
		form.RoleID: {"level": form.Level},
	}, "roles")
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

`SyncWith` 会将每个 ID 对应的列值写入新增和保留的中间表记录。表单提交角色与等级时，可同时关联角色并更新等级。与 `Sync` 一样，`SyncWith` 返回 `model.Changes`。其中 `Updated` 列出用户原本已拥有且本次写入了等级的角色。下例中的 `owner` 和 `editor` 为 `models.Role` 值。

```go
changes, err := model.SyncWith(r, &user, "roles", map[int64]db.Values{
	owner.ID:  {"level": "owner"},
	editor.ID: {"level": "member"},
})
if err != nil {
	return web.Fail(err)
}

for _, roleID := range changes.Updated {
	// Record each level that was set in the audit log...
}
```

要授予一个角色或更改其等级，并保留其他角色，请使用 `model.AttachMissingWith`。`AttachWith` 和 `AttachMissingWith` 都允许使用模型或指针作为映射的键。模型含有切片或映射时请使用指针。使用 ID 或有多个匹配关联时，请将关联名作为最后一个参数。返回值的 `Attached` 列出新增角色，`Updated` 列出中间表记录发生变化的已有角色。

```go
changes, err := model.AttachMissingWith(r, &user, map[*models.Role]db.Values{
	&editor: {"level": "member"},
})
```

只修改一条中间表记录且保留关联状态时，请将关联模型或其 ID 以及新列值传给 `model.UpdateJoinRow`。如果用户没有这个角色，调用不会产生任何修改。

```go
err := model.UpdateJoinRow(r, &user, owner, db.Values{"level": "member"})
```

要在一步中创建并授予新角色，请将两次写入放进同一个[事务](database.md#transactions)，并将事务的 `ctx` 传给每次写入，以便授予失败时回滚新角色。

```go
err := db.Transaction(r, func(ctx context.Context) error {
	role := models.Role{Name: "Billing"}
	if err := model.Create(ctx, &role); err != nil {
		return err
	}

	return model.AttachWith(ctx, &user, map[*models.Role]db.Values{
		&role: {"level": "owner"},
	})
})
```

`db.Values` 映射中可以指定中间表的任意列。要在加载关联模型时读取这些列，并让 Laravel 自动设置中间表的 `created_at` 和 `updated_at`，请声明[中间表记录模型](#defining-join-row-models)。

<a name="defining-join-row-models"></a>
## 定义中间表记录模型

一旦中间表记录保存了用户的级别，管理页面将希望显示具有该级别的每个用户的角色。要读取中间表记录列以及相关模型，请声明两个结构。第一个结构体为您使用的每个中间表记录列都有一个字段。第二个结构体是关系的元素类型，它嵌入相关模型并将中间表记录保存在标记为`model:"join"`的字段中：

```go
// models/role.go
package models

import (
	"time"

	"go.laravel.com/model"
)

type Role struct {
	model.Model

	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Membership is a row of role_user: a user's level in a role.
type Membership struct {
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserRole is one of a user's roles, with its row of role_user.
type UserRole struct {
	Role
	Join Membership `json:"join" model:"join"`
}
```

中间表记录的字段映射到列，就像模型的字段一样，因此`CreatedAt`读取`created_at`。仅列出您需要的列。您也可以将关键列`user_id`和`role_id`包含为字段。

与模型一样，定义`CreatedAt`和`UpdatedAt`字段即可启用时间戳。关联的写入方法在新增中间表记录时设置这两列，在更新记录时设置`updated_at`，除非你显式指定了该列的值。如果关联字段使用普通的`[]Role`类型，就没有声明中间表记录类型，写入时也不会改动这两列。

然后为关系字段指定元素类型。该关系仍然读取`roles`表，以`role_user`作为其连接表：

```go
// models/user.go
type User struct {
	model.Model

	ID int64 `json:"id"`
	// ...

	Roles []UserRole `json:"roles,omitzero" model:"belongs_to_many"`
}
```

<a name="accessing-join-row-attributes"></a>
### 访问中间表记录属性

当您加载关系时，Laravel 会读取每个角色的中间表记录以及角色。因为`UserRole`嵌入了`Role`，所以可以直接读取角色的字段，并从其`Join`字段读取中间表记录：

```go
func Show(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().With("roles").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, role := range user.Roles {
		fmt.Println(role.Name, "as", role.Join.Level)
	}

	return web.JSON(user)
}
```

要将角色传递给采用`models.Role`的函数，或传递给`model.Update`等写入，请传递`role.Role`。

<a name="querying-join-rows-directly"></a>
### 直接查询中间表记录

有时，您希望用户的角色及其中间表记录而不将角色加载到用户中，例如显示长列表的一页。将元素类型传递给`model.Related`。例如，此查询一次对用户的角色 15 个进行分页，按创建每个成员资格的时间排序，并返回每个角色及其`Membership`：

```go
roles, err := model.Related[models.UserRole](&user, "roles").
	Latest("role_user.created_at").
	Paginate(r, r.Page(15))
```

该查询读取`roles`表，但其读取方法，例如`Get`、`First`、`Find`、`ChunkByID`和分页器，返回`UserRole`值。 `Find`通过角色ID读取一个链接角色及其中间表记录，当用户不持有该角色时返回`*db.NotFoundError`：

```go
role, err := model.Related[models.UserRole](&user, "roles").Find(r, 2)
```

这适用于每一个`belongs_to_many`关系，包括其字段包含普通`[]Role`的关系。因此，如果只有少数页面需要中间表记录，则关系字段可以保留`[]Role`，而`model.Related[models.Role]`读取普通角色。

<a name="filtering-and-ordering-by-join-row-columns"></a>
### 按中间表记录列过滤和排序

有时，您只需要中间表记录与条件匹配的相关模型，例如用户拥有的角色。 `belongs_to_many`关系的查询会连接连接表，因此当您在子句中添加表名作为前缀时，可以在子句中使用连接表的列，如`role_user.level`中所示。这适用于`model.Related`查询以及传递给`WithWhere`、`WithCountWhere`、`HasWhere`和`DoesntHaveWhere`的函数。例如，此查询加载每个用户的所有者角色，最新的首先：

```go
users, err := model.Query[models.User]().
	WithWhere("roles", func(q *model.Builder[models.UserRole]) *model.Builder[models.UserRole] {
		return q.WhereEq("role_user.level", "owner").Latest("role_user.created_at")
	}).
	Get(r)
```

要查找拥有任何角色的用户，请按连接表的列过滤`HasWhere`：

```go
owners, err := model.Query[models.User]().
	HasWhere("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
		return q.WhereEq("role_user.level", "owner")
	}).
	Get(r)
```

要检查一个用户的级别而不加载其角色，例如在[查询数据库的能力](authorization.md#abilities-that-query-the-database)中，请过滤关系的查询并调用`Exists`。此查询检查用户是否拥有`billing`角色：

```go
isOwner, err := model.Related[models.Role](&user, "roles").
	WhereEq("name", "billing").
	WhereEq("role_user.level", "owner").
	Exists(r)
```

Laravel 读取没有表前缀的列名作为相关模型的列，并根据模型的字段检查该名称。 Laravel 不会检查连接表列的名称，因此当数据库运行查询时，拼写错误的连接表列会失败。

<a name="polymorphic-relationships"></a>
## 多态关系

有时一种模型属于不止一种父级。例如，您的应用程序可能允许用户对博客文章和视频发表评论。多态关系不是为每种父级保留单独的评论表，而是将每个评论保留在一个`comments`表中。每行记录该评论属于哪种模型，以及该模型的键。

`comments`表包含父级的类型列和键列。在表的迁移中，模式构建器的`Morphs`方法在该对上添加列和索引：

```go
// database/migrations/2026_11_13_090000_create_comments_table.go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.Text("body")
		table.Morphs("commentable")
		table.Timestamps()
	})
}
```

`Morphs("commentable")`加上`commentable_type`（一个字符串）和`commentable_id`（一个大整数）。当父级有 UUID 或 ULID 键时使用`UUIDMorphs`或`ULIDMorphs`，当一行可能不属于任何内容时使用`Nullable`。

<a name="declaring-polymorphic-relationships"></a>
### 声明多态关系

评论的父级可能是帖子或视频，因此评论的关系字段包含`*Post`和`*Video`都实现的接口。在`Comment`模型旁边声明接口，给接口一个未导出的方法，并标记字段`model:"morph_to"`：

```go
// models/comment.go
package models

import (
	"time"

	"go.laravel.com/model"
)

// Commentable is a model that users comment on: a *Post or a *Video.
type Commentable interface{ commentable() }

type Comment struct {
	model.Model

	ID              int64     `json:"id"`
	Body            string    `json:"body"`
	CommentableType string    `json:"commentable_type"`
	CommentableID   int64     `json:"commentable_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Commentable Commentable `json:"commentable,omitzero" model:"morph_to"`
}
```

然后为每个父模型提供接口的方法。使用该方法后，编译器将拒绝您尝试设置为注释父级的任何其他模型：

```go
// models/post.go
func (*Post) commentable() {}
```

```go
// models/video.go
func (*Video) commentable() {}
```

`morph_to`字段读取以该字段命名的两列，因此`Commentable`读取`commentable_type`和`commentable_id`。如果这些列可以为空，则将两个列字段设置为指针，`*string`和`*int64`。

类型列存储每个模型的变形名称。默认情况下，模型的变形名称是蛇形命名的类型名称，因此对`Post`的注释存储`post`，对`BlogPost`的注释存储`blog_post`。因此，重命名 Go 类型会更改其行所需的名称。要保留行已包含的名称，例如将`Clip`重命名为`Video`后，请为模型提供`MorphName`方法：

```go
// models/video.go
func (Video) MorphName() string { return "clip" }
```

Go 无法列出实现接口的类型，因此您在应用程序选项的`Morphs`字段中的`bootstrap/app.go`中列出了类型列可能命名的每个模型。每个`morph_to`关系读取`Morphs`中实现其接口的模型：

```go
// bootstrap/app.go
return laravel.Options{
	// ...
	Morphs: []any{models.Post{}, models.Video{}},
}
```

如果行的类型列包含`Morphs`中没有模型使用的名称，则读取该行将失败并出现错误。

接下来，声明双方父母关系的另一方。 `morph_many`字段的`name`选项命名了相关模型上的`morph_to`关系，因此`name=commentable`指的是`Comment`的`Commentable`字段：

```go
// models/post.go
type Post struct {
	model.Model

	ID    int64  `json:"id"`
	Title string `json:"title"`

	Comments []Comment `json:"comments,omitzero" model:"morph_many,name=commentable"`
	Image    *Image    `json:"image,omitzero" model:"morph_one,name=imageable"`
}
```

当父级最多有一个相关行（例如帖子的封面图片）时，`morph_one`关系遵循与`morph_many`相同的模式。在此示例中，`Image`有`ImageableType`和`ImageableID`字段以及名为`Imageable`的`morph_to`字段，因为`Comment`有`Commentable`。

您可以将`morph_many`和`morph_one`关系与`With`、`Has`、`HasWhere`、`WithCount`、`model.Related`和`model.CreateRelated`一起使用，就像使用`has_many`和`has_one`关系一样。它们只读取类型列包含父级变形名称的行，因此视频的评论永远不会显示在具有相同 ID 的帖子下：

```go
post, err := model.Query[models.Post]().With("comments", "image").FromRoute(r)
if err != nil {
	return web.Fail(err)
}

recent, err := model.Related[models.Comment](&post).Latest().Limit(10).Get(r)
```

在`morph_one`关系中，您还可以使用[`of_many`](#has-one-of-many)来选择单个突出记录，例如帖子的最新图片：

```go
LatestImage *Image `json:"latest_image,omitzero" model:"morph_one,name=imageable,of_many=latest"`
```

<a name="loading-polymorphic-relationships"></a>
### 加载多态关系

当您加载`belongs_to`关系时，您将`morph_to`与`With`关系加载。例如，最近评论的页面可能会在每条评论下显示帖子的标题或视频的名称。因为`Commentable`字段包含指向任一类型父级的指针，所以使用类型开关来访问模型：

```go
func Index(r *web.Request) *web.Response {
	comments, err := model.Query[models.Comment]().
		With("commentable").
		Latest().
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, comment := range comments {
		switch parent := comment.Commentable.(type) {
		case *models.Post:
			fmt.Println(comment.Body, "on", parent.Title)
		case *models.Video:
			fmt.Println(comment.Body, "on", parent.Name)
		}
	}

	return web.JSON(comments)
}
```

Laravel 为评论引用的每种类型运行一个查询，因此加载帖子和视频的 50 条评论需要三个查询。如果评论的父级已被删除，则该评论将加载 nil `Commentable`。

每种类型的父级都有自己的关系，例如帖子的作者或视频的频道。要加载这些关系，请为您需要其关系的每个父模型调用一次`WithWhere`。 Laravel 仅在查询该函数模型时运行每个函数。此查询加载每个评论及其父级，以及每个帖子的作者以及每个视频的频道和标签：

```go
comments, err := model.Query[models.Comment]().
	WithWhere("commentable", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.With("user")
	}).
	WithWhere("commentable", func(q *model.Builder[models.Video]) *model.Builder[models.Video] {
		return q.With("channel", "tags")
	}).
	Get(r)
```

带点的名字不能超过`morph_to`关系，因为每种父母都有不同的关系。因此`With("commentable.user")`会出现panic并指向`WithWhere`。

您还可以将`morph_to`关系加载到已有的`model.Load`、`model.LoadMany`和`model.LoadManyMissing`评论中。要查找一条评论的父级而不将其加载到评论中，请将评论的类型和关键列传递给[`model.FindMorph`](#writing-polymorphic-relationships)：

```go
parent, err := model.FindMorph[models.Commentable](r, comment.CommentableType, comment.CommentableID)
```

`morph_to`关系指的是一种模型，因此`WithCount("commentable")`会出现panic。要检查评论的父级是否存在，请使用`Has`进行过滤。

<a name="filtering-polymorphic-relationships"></a>
### 按关系引用的模型进行过滤

您可以像按其他关系过滤一样按`morph_to`关系进行过滤。 `Has("commentable")`保留父级仍然存在的评论，`DoesntHave("commentable")`保留父级不存在的评论。要按父级的列进行过滤，请传递`HasWhere`一个采用一个父模型构建器的函数。 `HasWhere`然后只保留对该种模型的评论。例如，此查询查找标题提及 Go 的帖子的评论，并跳过视频的每条评论：

```go
aboutGo, err := model.Query[models.Comment]().
	HasWhere("commentable", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereLike("title", "%Go%", false)
	}).
	Get(r)
```

要在一个查询中匹配多种亲本，请将第二个`HasWhere`与`OrHasWhere`连接起来。例如，此查询查找标题提及 Go 的帖子的评论以及名称提及 Go 的视频的评论：

```go
aboutGo, err := model.Query[models.Comment]().
	HasWhere("commentable", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereLike("title", "%Go%", false)
	}).
	OrHasWhere("commentable", func(q *model.Builder[models.Video]) *model.Builder[models.Video] {
		return q.WhereLike("name", "%Go%", false)
	}).
	Get(r)
```

要查找对您已有的某一模型的评论，请将父级传递给`WhereBelongsTo`。它会比较类型列和键列，因此视频与帖子 ID 不匹配：

```go
comments, err := model.Query[models.Comment]().WhereBelongsTo(&post).Get(r)
```

`model.Related[models.Comment](&post)` 可以从父模型这一侧读取相同的记录。

要按手头没有模型的父级类型进行过滤，请将类型列与`model.MorphName`返回的变形名称进行比较。此查询查找视频上的每条评论：

```go
onVideos, err := model.Query[models.Comment]().
	WhereEq("commentable_type", model.MorphName[models.Video]()).
	Get(r)
```

<a name="writing-polymorphic-relationships"></a>
### 编写多态关系

当你[通过其父级关系创建评论](#creating-related-models)时，Laravel 同时设置类型列和键列。例如，以下代码在帖子上创建评论：

```go
comment := models.Comment{Body: form.Body}
if err := model.CreateRelated(r, &post, &comment); err != nil {
	return web.Fail(err)
}
```

要直接设置父级，请将实现该接口的任何模型传递给`model.Associate`。它设置类型和键列，并将父列的副本放入`Commentable`字段中，因此之后读取`comment.Commentable`不会运行任何查询：

```go
comment := models.Comment{Body: "Great video!"}
model.Associate(&comment, &video)

if err := model.Create(r, &comment); err != nil {
	return web.Fail(err)
}
```

要将评论移动到另一个父级，请关联新的父级，然后用`model.Save(r, &comment)`保存评论。

有时，表单会命名父项。例如，图像的编辑表单可能允许用户从列表中选择拥有该图像的帖子或用户。将父级的类型和键作为表单字段，用`model.FindMorph`查找父级。它的类型参数是`morph_to`关系的接口，并且它只查找`Morphs`中实现该接口的模型：

```go
type ImageOwner struct {
	ImageableType string `json:"imageable_type"`
	ImageableID   int64  `json:"imageable_id"`
}

func (f *ImageOwner) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ImageableType, rule.Required, rule.In("post", "user")),
		rule.Field(&f.ImageableID, rule.Required),
	)
}

func UpdateOwner(r *web.Request) *web.Response {
	image, err := model.FromRoute[models.Image](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ImageOwner]()
	if err != nil {
		return web.Fail(err)
	}

	owner, err := model.FindMorph[models.Imageable](r, form.ImageableType, form.ImageableID)
	if err != nil {
		return web.Fail(err)
	}

	model.Associate(&image, owner)

	if err := model.Save(r, &image); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

如果该类型未命名接口的任何模型，或者该模型中没有行具有键，则`FindMorph`返回`*db.NotFoundError`。将该错误传递给`web.Fail`会返回 404 响应。

<a name="many-to-many-polymorphic-relationships"></a>
### 多对多的多态关系

标签是多态多对多关系的常见用法。例如，一个帖子可能有很多标签，一个视频可能有很多标签，而每个标签可能位于很多帖子和很多视频上。一个`taggables`连接表保存每个链接。每行保存标签的键，以及标签所在模型的类型和键：

```go
func createTaggablesTable(ctx context.Context) error {
	return schema.Create(ctx, "taggables", func(table *schema.Blueprint) {
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.Morphs("taggable")

		table.Unique("tag_id", "taggable_type", "taggable_id")
	})
}
```

每个可标记的模型都声明一个`morph_to_many`关系，`Tag`模型为其标记的每种类型声明一个`morphed_by_many`关系。 `name`选项是连接表类型和键列的前缀，所以`name=taggable`读作`taggable_type`和`taggable_id`：

```go
// models/post.go
Tags []Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
```

```go
// models/tag.go
type Tag struct {
	model.Model

	ID   int64  `json:"id"`
	Name string `json:"name"`

	Posts  []Post  `json:"posts,omitzero" model:"morphed_by_many,name=taggable"`
	Videos []Video `json:"videos,omitzero" model:"morphed_by_many,name=taggable"`
}
```

默认情况下，连接表的名称是`name`的复数，所以`taggable`变成`taggables`。标签的列是蛇形命名的标签模型名称，后跟`_id`，因此`Tag`读取为`tag_id`。如果您的表或列有其他名称，请设置`table`，并在`morph_to_many`上设置`related_column`或在`morphed_by_many`上设置`parent_column`。这些关系的每一方都在其字段中命名其模型类型，因此它们不需要接口，也不需要`Morphs`中的条目。

这些关系的工作方式与[`belongs_to_many`](#belongs-to-many)关系一样，包括[保存中间表记录](#defining-join-row-models)的元素类型。他们只读取保存模型变形名称的中间表记录。 `model.Attach`、`Detach`、`Sync`、`Toggle`、`UpdateJoinRow`和`CreateRelated`为您编写`taggable_type`列，因此同步帖子的标签永远不会触及视频的标签：

```go
if _, err := model.Sync(r, &post, "tags", form.TagIDs); err != nil {
	return web.Fail(err)
}

if err := model.Attach(r, &video, tag); err != nil {
	return web.Fail(err)
}
```

<a name="serializing-relationships"></a>
## 序列化关系

当您以 JSON 形式返回模型时，例如使用`web.JSON`或[Inertia](inertia.md)属性，每个加载的关系都会在其字段的`json`名称下进行编码。因此，页面无需自己的响应结构即可获取相关模型。因为卸载的关系为零，所以`json`标签中的`omitzero`将其省略，并且响应仅包含您加载的关系：

```go
func Show(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().With("posts").FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
```

该处理函数返回用户及其加载的`posts`数组。没有模型的加载关系编码为`[]`：

```json
{
	"id": 1,
	"name": "Taylor",
	"posts": [
		{
			"id": 1,
			"user_id": 1,
			"title": "Hello"
		}
	]
}
```

没有相关模型的加载的`belongs_to`或`has_one`关系也为零，因此`omitzero`也将其省略。如果没有`omitzero`，每个卸载的关系都编码为`null`。相关模型与您返回的模型遵循相同的[序列化规则](models.md#serializing-models)，因此标记为`json:"-"`的相关模型的字段保留在服务器上。

<a name="serializing-aggregates"></a>
#### 序列化聚合

计数或聚合在其字段的`json`名称下进行编码，例如`comments_count`或`posts_votes`，与模型的列一起：

```json
{
	"id": 1,
	"title": "Hello",
	"comments_count": 3
}
```

由于诸如`*int`和`*bool`之类的指针字段在查询加载它们之前保持为零，因此`omitzero`会在 JSON 响应中留下未加载的计数和聚合。加载计数为零仍编码为`"comments_count": 0`，加载的存在检查且没有相关模型仍编码为`"has_posts": false`。如果您将聚合声明为普通的`int`或`bool`，则不加载它的查询仍会向客户端发送`0`或`false`，并且添加`omitzero`也会省略加载的零和`false`值。

<a name="serializing-join-rows"></a>
#### 序列化中间表记录

当关系的元素类型为[保存中间表记录](#defining-join-row-models)时，每个相关模型都将其中间表记录嵌套在中间表记录字段的`json`名称下进行编码，例如`join`：

```json
{
	"id": 1,
	"name": "Taylor",
	"roles": [
		{
			"id": 2,
			"name": "admin",
			"join": {
				"level": "owner",
				"created_at": "2026-11-10T09:00:00Z",
				"updated_at": "2026-11-10T09:00:00Z"
			}
		}
	]
}
```

<a name="serializing-polymorphic-relationships"></a>
#### 序列化多态关系

加载的`morph_to`关系编码为它所保存的模型，没有命名模型类型的字段。要判断父模型是哪种模型，请阅读评论的类型列，例如视频的`"commentable_type": "clip"`：

```json
{
	"id": 4,
	"body": "Great video!",
	"commentable_type": "clip",
	"commentable_id": 1,
	"commentable": {
		"id": 1,
		"name": "Intro"
	}
}
```
