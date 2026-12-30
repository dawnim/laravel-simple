# 模型工厂

- [简介](#introduction)
- [定义工厂](#defining-factories)
    - [工厂文件的位置](#where-factories-live)
    - [在工厂中创建父模型](#parents-in-a-factory)
    - [工厂状态](#factory-states)
- [使用工厂创建模型](#creating-models-with-factories)
    - [在数据填充器中使用工厂](#using-factories-in-seeders)
    - [覆盖列](#overriding-columns)
    - [制作模型而不保存它们](#making-models-without-saving-them)
    - [序列](#sequences)
- [工厂关系](#factory-relationships)
    - [一对一与一对多](#has-one-and-has-many)
    - [反向一对多关联](#belongs-to)
    - [多对多关联](#belongs-to-many)
    - [回收模型](#recycling-models)
- [创建后的回调](#after-creating-callbacks)
- [插入多行](#inserting-many-rows)
- [虚假数据](#fake-data)
    - [唯一值](#unique-values)
    - [密码](#passwords)
    - [可重复的值](#repeatable-values)
- [与工厂测试](#testing-with-factories)

<a name="introduction"></a>
## 简介

测试应用或填充数据库时，经常需要接近真实场景的数据，例如为授权测试准备一个用户和一篇帖子，或为本地演示准备五十个用户。如果每个测试都要写出所有列，就会产生大量重复代码；一旦新增必填列，这些测试都需要修改。

模型工厂为每个模型的每列提供合理的默认值，因此您的测试和数据填充器仅设置他们关心的列。在测试中，您通过测试客户端创建模型：

```go
user := client.Create(factories.User)
posts := client.CreateMany(3, factories.Post.For(user))
```

`For(user)` 让三个帖子归属于同一用户。如果帖子同时关联作者和编辑两个用户，可指定关系名称，例如 `factories.Post.For(user, "author")`。

新应用在 `database/factories/user.go` 中提供了 `User` 模型的工厂。

```go
// database/factories/user.go
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes a verified user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

// Unverified makes the user's email address unverified.
func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}
```

`factory.New`采用工厂的定义，该函数接收`*factory.Faker`以生成[模拟数据](#fake-data)并返回具有默认值的模型。它返回一个`*factory.Factory[models.User]`，您将其保存在包变量中。 `Unverified`是一个可重用的[状态](#factory-states)，一个简单的函数，可以改变工厂构建的模型。您无需在任何地方注册工厂或州。

工厂用[`model.Create`](models.md#creating-models)插入模型，因此[钩子](models.md#hooks)、[事件](models.md#events)、时间戳和数据库默认值的行为与处理函数中的行为相同。每个`Create`或`CreateMany`调用在单个事务中运行，因此模型、其父级和子级一起提交或回滚。

<a name="defining-factories"></a>
## 定义工厂

<a name="where-factories-live"></a>
### 工厂文件的位置

将每个模型的工厂及其状态保存在`database/factories`中，保存在以模型命名的文件中，例如`database/factories/post.go`。目录中的每个文件都属于`factories`包，因此测试和数据填充器导入`app/database/factories`一次并按名称到达每个工厂，例如`factories.Post`。

定义设置数据库中没有默认值的每一列。省略数据库和`model.Create`填写的 ID 和时间戳，以及您标记为`db:",default"`的任何列。当您将必需的列添加到模型中时，也将其添加到模型的工厂中，以便使用工厂的测试保持通过。

<a name="parents-in-a-factory"></a>
### 在工厂中创建父模型

帖子属于用户，因此帖子工厂创建的每个帖子都需要一个用户。例如，这里有一个用于`Post`模型的工厂，就像[模型关系指南](model-relationships.md#belongs-to)中的模型一样，它有一个`UserID`列，一个可能为NULL的`PublishedAt`列，以及一个标记为`model:"belongs_to"`的`User`字段。以`For(User)`结尾的工厂为每个帖子提供了自己的用户：

```go
// database/factories/post.go
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Post makes a draft post, with a user of its own.
var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{Title: fake.Sentence()}
}).For(User)
```

工厂在插入每个帖子之前，会在同一事务中创建一个具有`User`工厂的用户，设置帖子的`user_id`，并将该用户放入帖子的`User`字段中。每当调用者通过稍后的[`For`](#belongs-to)、[`Has`](#has-one-and-has-many)或设置`UserID`的状态提供用户本身时，Laravel 就会完全跳过`User`工厂。

[多态关系](model-relationships.md#polymorphic-relationships) `morph_to` 也支持工厂。例如，评论工厂可用 `For(Post)` 创建关联帖子，测试中调用 `For(video)` 则改为关联指定视频。

<a name="factory-states"></a>
### 工厂状态

工厂状态允许您定义对模型默认值的可重用更改，例如已发布的帖子或尚未验证其电子邮件地址的用户。将每个状态编写为一个函数，该函数接受模拟者和指向模型的指针并设置它更改的列：

```go
// database/factories/post.go
func Published(fake *factory.Faker, post *models.Post) {
	post.PublishedAt = new(fake.Now().AddDate(0, 0, -1))
}

func Scheduled(fake *factory.Faker, post *models.Post) {
	post.PublishedAt = new(fake.Future(7 * 24 * time.Hour))
}
```

要应用状态，请将它们传递给工厂的`State`方法。状态按照您传递它们的顺序在定义之后运行，因此当两个状态设置同一列时，后面的状态的值获胜：

```go
post := client.Create(factories.Post.State(factories.Published))
```

如果状态需要调用者提供一个值（例如帖子标题），请编写一个接受该值并返回状态的函数：

```go
// database/factories/post.go
func Titled(title string) func(*factory.Faker, *models.Post) {
	return func(_ *factory.Faker, post *models.Post) {
		post.Title = title
	}
}
```

然后将返回的状态传递给`State`，就像传递其他状态一样，例如`factories.Post.State(factories.Titled("Hello"))`。

工厂的方法返回一个新工厂，并使您调用它们的工厂保持不变。如果多个测试使用相同的变体，您可以调用`State`一次并将新工厂保留在变量中：

```go
// database/factories/post.go
var PublishedPost = Post.State(Published)
```

> [!NOTE]
> 工厂状态需要生成时间时，请使用`fake.Now()`、`fake.Past`或`fake.Future`，不要调用`time.Now()`。模拟数据生成器使用应用时钟，因此即使测试使用了[时间旅行](testing.md#time-travel)，`Published`生成的帖子日期仍是测试时间的前一天。

<a name="creating-models-with-factories"></a>
## 使用工厂创建模型

在测试中，使用测试客户端的`Create`和`CreateMany`方法创建模型。 `Create`插入单个模型并返回数据库存储的模型及其 ID、时间戳和默认值。 `CreateMany`插入你要求的模型数量并返回一个切片：

```go
user := client.Create(factories.User)

users := client.CreateMany(3, factories.User.State(factories.Unverified))
```

两种方法都是通过客户端的数据库插入，因此使用[`laraveltest.RefreshDatabase`](testing.md#refreshing-the-database)，测试结束时行会消失。当插入失败时，两者也会失败，因此您不会检查错误。 `CreateMany`在一笔事务中创建其所有模型，因此当一次插入失败时，所有模型都不会保留。

<a name="using-factories-in-seeders"></a>
### 在数据填充器中使用工厂

[数据填充器](seeding.md)没有测试客户端，所以它调用工厂自己的`Create`、`CreateMany`和`InsertMany`方法，这些方法接受`context.Context`并返回错误。这些方法通过该上下文进行写入，因此行会加入数据填充器的事务。例如，此数据填充器创建十个用户，每个用户三个帖子：

```go
// database/seeders/users.go
package seeders

import (
	"context"

	"app/database/factories"
)

func users(ctx context.Context) error {
	_, err := factories.User.Has(3, factories.Post).CreateMany(ctx, 10)

	return err
}
```

一次`db:seed`运行中的每个工厂共享该运行的模拟者，因此模拟者的[唯一值](#unique-values)不会在数据填充器之间重复，并且它仅对[密码](#passwords)进行哈希一次。

> [!NOTE]
> 工厂为他们创建的每个模型发送[模型事件](models.md#events)，因此监听器可能会向每个种子用户发送一封欢迎电子邮件。要在没有事件的情况下数据填充，请传递`event.Muted(ctx)`代替`ctx`。

<a name="overriding-columns"></a>
### 覆盖列

要为一次调用设置特定列（例如测试在其个人资料页面上检查的用户名），请在工厂后传递一个函数文字。该函数在工厂状态运行后接收模型，编译器检查每个字段的名称和类型：

```go
taylor := client.Create(factories.User, func(u *models.User) {
	u.Name = "Taylor"
	u.Email = "taylor@laravel.com"
})
```

您可以将覆盖与[`Has`](#has-one-and-has-many)结合起来，同时创建相关模型：

```go
user := client.Create(factories.User.Has(3, factories.Post), func(u *models.User) {
	u.Name = "Taylor"
})
```

传递给`CreateMany`的覆盖适用于它创建的每个模型。要为每个模型赋予不同的值，请改用[序列](#sequences)。

<a name="making-models-without-saving-them"></a>
### 制作模型而不保存它们

有些代码采用模型但从不读取数据库，例如[策略](authorization.md)或格式化用户名的函数。对于该代码，`Make`使用定义和状态构建模型，但不插入它，因此它的 ID 为零：

```go
post := client.Make(factories.Post.State(factories.Published))
```

`Make`没有创建父级，因此上面的帖子没有用户，除非您传递`For`一个已经存在的用户。

<a name="sequences"></a>
### 序列

当某一列因创建的模型而异时，请使用`Sequence`。该函数在调用中接收模拟者、每个模型以及模型的从零开始的索引。例如，这会创建 10 个用户，其中每隔一个用户未经验证：

```go
users := client.CreateMany(10, factories.User.Sequence(func(_ *factory.Faker, user *models.User, i int) {
	if i%2 == 1 {
		user.EmailVerifiedAt = nil
	}
}))
```

<a name="factory-relationships"></a>
## 工厂关系

`For`、`Has`、`HasOne` 和 `HasWith` 会根据传入的模型或工厂推断关系。如果有多个匹配项，Laravel 会触发 panic 并列出候选关系。此时可在最后一个参数中用蛇形命名法指定关系名。

<a name="has-one-and-has-many"></a>
### 一对一与一对多

用 `Has` 为每条记录创建子模型，依次传入数量和工厂。例如，`factories.User.Has(3, factories.Post, "posts")` 为每位用户创建三篇帖子。若只有一个可写的帖子关系，可省略关系名。

```go
user := client.Create(factories.User.Has(3, factories.Post.State(factories.Published)))

fmt.Println(len(user.Posts)) // 3
```

Laravel 将子模型的外键设为新建父模型的 ID，帖子工厂中的 `For(User)` 不会再创建用户。`user.Posts` 包含新建的三篇帖子，每篇帖子的 `User` 都指向该用户，无需额外查询。通过 `morph_one` 或 `morph_many` 创建子模型时，还会设置类型列和 `morph_to` 字段。嵌套调用 `Has` 即可构建多层关系树。

```go
users := client.CreateMany(5, factories.User.Has(
	3, factories.Post.Has(2, factories.Comment),
))
```

这会在一笔事务中创建 5 个用户、15 个帖子和 30 条评论。

使用 `HasOne` 通过 `has_one` 关系创建一份用户资料。可以写成 `factories.User.HasOne(factories.Profile, "profile")`，也可以让 Laravel 推断关系名。

```go
user := client.Create(factories.User.HasOne(factories.Profile))
```

<a name="belongs-to"></a>
### 反向一对多关联

使用`For`通过`belongs_to`关系为创建的模型赋予父级。 `For`接受现有的模型或其他工厂：

```go
user := client.Create(factories.User)

posts := client.CreateMany(3, factories.Post.For(user))

posts = client.CreateMany(3, factories.Post.For(factories.User.State(factories.Unverified)))
```

第一次调用将所有三个帖子都发送给`user`。第二个调用为每个帖子创建一个未经验证的用户。在这两个调用中，`Post`工厂中的`For(User)`不会运行，因为稍后对同一关系的`For`会替换它。要为多个模型提供一个新的父模型，请首先创建父模型并传递模型，就像第一次调用一样。

`For`还接受[`morph_to`](model-relationships.md#polymorphic-relationships)关系，以及实现该关系接口的模型或任何模型的工厂。 `For`设置type列和key：

```go
video := client.Create(factories.Video)

comments := client.CreateMany(3, factories.Comment.For(video))

comments = client.CreateMany(3, factories.Comment.For(factories.Post))
```

第一个调用将所有三个评论放在`video`上，第二个调用为每个评论创建一个帖子。 `For`当你传递一个 ID 为零的模型时会发生panic，因为尚不存在的模型不能成为父模型。首先创建模型，或者传递它的工厂。

<a name="belongs-to-many"></a>
### 多对多关联

对于 `belongs_to_many` 关系，`Has` 会创建关联模型并写入中间表。关联已有模型时，直接把模型传给 `Attach`。

```go
post := client.Create(factories.Post.Has(3, factories.Tag))

tags := client.CreateMany(3, factories.Tag)

posts := client.CreateMany(5, factories.Post.Attach(tags...))
```

第二次调用会把同一组三个标签关联到五篇帖子，每篇返回的帖子都包含对应标签。若只有 ID，或有多个标签关系，可用 `factories.Post.AttachTo("tags", ids...)` 或 `factories.Post.AttachTo("tags", tags...)` 指定关系。

若需额外填写中间表字段，使用 `HasWith`。回调接收从零开始的关联模型索引，返回对应行的字段值。下例只置顶第一个标签。

```go
pinned := func(i int) db.Values {
	return db.Values{"pinned": i == 0}
}

post := client.Create(factories.Post.HasWith(2, factories.Tag, pinned))
```

若帖子和标签之间存在多个中间表，在回调后指定关系名，例如 `factories.Post.HasWith(2, factories.Tag, pinned, "tags")`。

要为已有标签设置中间表字段，向 `AttachWith` 传入以标签为键、字段值为值的映射。与 [`model.AttachWith`](model-relationships.md#writing-join-row-columns) 一样，使用 ID 作为键时需在最后指定关系名。

```go
posts := client.CreateMany(5, factories.Post.AttachWith(map[*models.Tag]db.Values{
	&tags[0]: {"pinned": true},
	&tags[1]: {"pinned": false},
}))
```

`Has`和`Attach`也可以跨[`morph_to_many`和`morphed_by_many`](model-relationships.md#many-to-many-polymorphic-relationships)关系工作，并在每个中间表记录上设置类型列。

<a name="recycling-models"></a>
### 回收模型

当评论同时属于用户和帖子，并且帖子也属于用户时，使用其工厂创建评论通常会创建两个单独的用户。 `Recycle`将现有模型传递给创建中的每个`For`，包括父母自己的工厂，无论`For`否则会创建相同类型的模型：

```go
user := client.Create(factories.User)

comments := client.CreateMany(3, factories.Comment.Recycle(user))
```

现在每条评论和每条帖子都属于`user`。 `Recycle`也会到达您传递给`For`的工厂，因此`factories.Comment.For(factories.PublishedPost).Recycle(user)`会为每个评论创建`user`发布的帖子。你也可以传递`Recycle`一个切片，例如`users`，为每个父代随机选择一个模型。

<a name="after-creating-callbacks"></a>
## 创建后的回调

当创建模型需要超出其列和直接关系的工作时，请使用`AfterCreating`对创建事务内的每个创建的模型运行一个函数。例如，下面的`Admin`工厂查找或创建共享的`admin`角色并将其链接到它创建的每个用户：

```go
// database/factories/user.go
var Admin = User.AfterCreating(func(ctx context.Context, user *models.User) error {
	role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": "admin"}, nil)
	if err != nil {
		return err
	}

	return model.Attach(ctx, user, role)
})
```

该函数接收每个模型以及工厂用已加载的`Has`写入的关系。用函数的`ctx`来写，这样work就加入了create的事务。如果函数返回错误，则整个创建将回滚，并且调用者会收到错误。

<a name="inserting-many-rows"></a>
## 插入多行

当数据填充数千行不需要作为模型返回时，请调用`InsertMany`而不是`CreateMany`。它使用批量多行插入写入行并仅返回错误。例如，这个[数据填充器](#using-factories-in-seeders)在十个用户和五十个帖子中传播了一万条评论：

```go
func comments(ctx context.Context) error {
	users, err := factories.User.CreateMany(ctx, 10)
	if err != nil {
		return err
	}

	posts, err := factories.Post.Recycle(users).CreateMany(ctx, 50)
	if err != nil {
		return err
	}

	return factories.Comment.Recycle(users, posts).InsertMany(ctx, 10_000)
}
```

`InsertMany`设置时间戳，但跳过钩子、事件和`AfterCreating`回调。因为它无法创建相关模型，所以给存在的工厂父级，用`Recycle`，传递给`For`的模型，或者设置外键的状态。否则，`InsertMany`在写入任何行之前会返回错误。在测试中，`client.InsertMany`以相同的方式写入行，并因错误而导致测试失败。

<a name="fake-data"></a>
## 虚假数据

工厂定义、状态和序列接收`*factory.Faker`，它在每次运行时生成现实的随机值：

| 方法 | 退货 |
| --- | --- |
| `Name()`, `FirstName()`, `LastName()`, `UserName()` | 一个人的名字，或一个人的名字的一部分 |
| `Email()` | 地址为`example.com`、`example.org`或`example.net`，无法接收邮件 |
| `Word()`, `Words(5)`, `Slug()`, `Sentence()`, `Paragraph()`, `Paragraphs(3)` | Lorem ipsum 文本，以及由连字符连接的三个单词作为 slug |
| `Number(1, 100)`, `Decimal(1, 999, 2)`, `Float(0, 5)` | `int`、点后两位数字的`numeric.Decimal`或范围内的`float64` |
| `Boolean(25)` | `true` 25%的时间 |
| `Pick("draft", "review", "live")` | 价值观之一 |
| `Past(30 * 24 * time.Hour)`, `Future(7 * 24 * time.Hour)`, `Between(start, end)` | A `time.Time` 申请时间之前或之后，或两次之间 |
| `PastDate(30 * 24 * time.Hour)`, `FutureDate(365 * 24 * time.Hour)`, `DateBetween(start, end)` | A `date.Date` 今天之前或之后，或两个日历日期之间 |
| `Company()`, `StreetAddress()`, `City()`, `State()`, `PostalCode()`, `Country()`, `CountryCode()`, `PhoneNumber()` | 地址簿数据 |
| `URL()`, `IPv4()`, `IPv6()` | 为示例和文档保留的 Web 和网络地址 |
| `UUID()`, `ULID()`, `Alphanumeric(10)` | 标识符 |
| `Password()` | 哈希值为`"password"` |

<a name="unique-values"></a>
### 唯一值

对于具有唯一索引的列，例如`email`，请在方法之前调用`Unique()`，这样模拟者就不会两次给出相同的值：

```go
Email: fake.Unique().Email(),
```

当生成的值连续多次重复时，`Unique()`会附加一个数字，例如`ayla.hirthe.2@example.net`，因此永远不会用完。 `Unique().Number(..)`和`Unique().Alphanumeric(..)`无法在不改变值形状的情况下附加数字，因此一旦它们的范围接近耗尽，它们就会触发 panic。请注意，`Unique()`仅跟踪模拟者生成的值，而不是数据库表中已有的行。

<a name="passwords"></a>
### 密码

`Password()`返回`"password"`的 bcrypt 哈希值，因此测试可以使用该密码以工厂用户身份登录。模拟者使用您的应用程序的[哈希器](hashing.md)对密码进行一次哈希处理，然后重复使用该哈希值，因此创建 1,000 个测试用户会计算一个哈希值，而不是 1,000 个。

<a name="repeatable-values"></a>
### 可重复的值

如果某个模拟值导致测试失败，应能在下次运行时用相同值复现。测试客户端用测试名称作为随机种子初始化模拟数据生成器，因此每次运行同一个测试都会生成相同的数据。

如果您希望在测试之外使用相同的值，例如在构建演示数据库的数据填充器中，请为工厂提供一个带有您自己的`Seed`到`factory.WithFaker`的模拟者：

```go
ctx = factory.WithFaker(ctx, &factory.Faker{Hasher: hash.From(ctx), Seed: 42})
```

<a name="testing-with-factories"></a>
## 与工厂测试

测试时，使用工厂来建立数据库，发送请求，并用`AssertModelExists`、`AssertModelMissing`和其他[数据库断言](testing.md#database-assertions)验证结果：

```go
// tests/feature/posts_test.go
package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanDeleteTheirPosts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	post := client.Create(factories.Post.For(user))

	client.ActingAs(&user).Delete(fmt.Sprintf("/posts/%d", post.ID)).AssertRedirect("/posts")

	client.AssertModelMissing(&post)
}
```

由于假值因一次测试而异，因此请针对您的测试集的值进行断言，或从工厂返回的模型中读取它们，例如`user.Email`。
