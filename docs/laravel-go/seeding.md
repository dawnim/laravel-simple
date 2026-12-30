# 数据填充

- [简介](#introduction)
- [编写数据填充器](#writing-seeders)
    - [数据填充器目录](#where-seeders-live)
    - [使用模型工厂](#using-model-factories)
    - [呼叫其他数据填充器](#calling-other-seeders)
    - [禁用模型事件](#muting-model-events)
    - [数据填充器可以再次运行](#seeders-you-can-run-again)
- [运行数据填充器](#running-seeders)
    - [迁移后数据填充](#seeding-after-migrating)
    - [选择连接](#choosing-a-connection)
    - [强制数据填充器在生产中运行](#forcing-seeders-to-run-in-production)
- [测试数据填充](#seeding-in-tests)

<a name="introduction"></a>
## 简介

Laravel 的数据填充器可向数据库写入测试数据。执行迁移后即可用它创建测试账号、示例记录及基础参考数据。

数据填充器是一个写入行的命名函数。新应用程序将其数据填充器列在`database/seeders/seeders.go`中，`db:seed`按顺序运行列表中的每个数据填充器。例如，此数据填充程序创建一个带有`User`[工厂](factories.md)的测试用户，新应用程序包括：

```go
// database/seeders/seeders.go
package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "users", Run: users},
}

func users(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}
```

要使用列表中的每个数据填充器填充数据库，请运行`db:seed`命令：

```shell
laravel db:seed
```

<a name="writing-seeders"></a>
## 编写数据填充器

数据填充器的`Run`函数接受上下文并返回错误。上下文承载数据填充运行的事务，因此您使用`ctx`编写的每一行都会与运行的其余部分一起提交或回滚。在数据填充器中，您可以使用[模型](models.md)、[查询构造器](queries.md)、原始 SQL 或[模型工厂](factories.md)写入行。数据填充器的`Name`是您传递给`db:seed`以单独运行它的名称。例如，此数据填充程序创建应用程序的默认角色：

```go
// database/seeders/roles.go
package seeders

import (
	"context"

	"go.laravel.com/db"
)

func roles(ctx context.Context) error {
	_, err := db.Table("roles").InsertOrIgnore(ctx,
		db.Values{"name": "admin"},
		db.Values{"name": "editor"},
		db.Values{"name": "viewer"},
	)

	return err
}
```

因为`InsertOrIgnore`会跳过已经存在的行（假设`name`上有唯一索引），所以再次运行此数据填充程序不会插入重复的角色。

数据填充器的`ctx`到达应用程序的其余部分，就像[控制台命令的](console.md)一样，因此您可以调用`config.From(ctx)`，`storage.From(ctx)`，并且您的模型在数据填充器中：

```go
disk := storage.From(ctx)
```

<a name="where-seeders-live"></a>
### 数据填充器目录

新的应用程序在`database/seeders`中为每个数据填充器提供了一个自己的文件，并将它们列在`All`中的`database/seeders/seeders.go`中。添加数据填充器需要两步：编写其函数，并将其添加到`All`中。 `db:seed`按照列表的顺序运行数据填充器，因此在需要的行的数据填充器之后放置一个数据填充器：

```go
// database/seeders/seeders.go
var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "roles", Run: roles},
	{Name: "posts", Run: posts},
}
```

新应用程序将列表传递给`bootstrap/app.go`中的Laravel：

```go
// bootstrap/app.go
return laravel.Options{
	// ...
	Migrations: migrations.All,
	Seeders:    seeders.All,
}
```

安装的[包](packages.md#seeders)可以添加自己的数据填充器，例如计费包的计划。 `db:seed`在你的之前运行包的数据填充器，这样你的数据填充器就可以使用他们的行。

<a name="using-model-factories"></a>
### 使用模型工厂

手动为数十条记录编写列很快就会变得乏味。您可以在数据填充器内使用[模型工厂](factories.md#using-factories-in-seeders)来生成真实的测试数据。例如，此数据填充器使用`User`工厂和`Post`工厂（如工厂指南中的工厂）来创建十个用户，每个用户发布五个帖子：

```go
// database/seeders/posts.go
package seeders

import (
	"context"

	"app/database/factories"
)

func posts(ctx context.Context) error {
	published := factories.Post.State(factories.Published)

	_, err := factories.User.Has(5, published).CreateMany(ctx, 10)

	return err
}
```

当数据填充数千个不需要作为模型返回的行时，请在工厂上调用[`InsertMany`](factories.md#inserting-many-rows)而不是`CreateMany`，这会在每个语句中写入许多行，而不是每个模型插入一个。

<a name="calling-other-seeders"></a>
### 呼叫其他数据填充器

当一个数据填充器需要另一个数据填充器写入的行时，您可以先运行另一个数据填充器。使用您收到的数据填充器收到的`ctx`和其他数据填充器的姓名拨打`laravel.CallSeeder`。其他数据填充器的行加入运行的事务。

每个数据填充器每次`db:seed`运行最多运行一次，即使`All`列出它并且其他数据填充器也调用它。这意味着数据填充器可以安全地调用它所依赖的数据填充器，而无需创建重复的记录。例如，`comments`调用`posts`数据填充器，因此单独运行`db:seed comments`仍然有帖子可供评论。然后它使用像[工厂指南中有关回收模式的部分](factories.md#recycling-models)中的工厂一样的`Comment`工厂在现有用户和帖子上传播三百条评论：

```go
// database/seeders/comments.go
package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func comments(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "posts"); err != nil {
		return err
	}

	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}

	posts, err := model.Query[models.Post]().Get(ctx)
	if err != nil {
		return err
	}

	return factories.Comment.Recycle(users, posts).InsertMany(ctx, 300)
}
```

如果您需要一个使用不同参数运行多次的可重用帮助程序，例如创建两个不同规模的团队，请编写一个采用`ctx`和这些值而不是数据填充器的简单函数，并从您的数据填充器中调用它。它的写入也加入运行的事务。

<a name="muting-model-events"></a>
### 禁用模型事件

在数据填充开发数据时，您通常不希望模型事件引发副作用，例如欢迎电子邮件。在`database/seeders/seeders.go`中的数据填充器上设置`WithoutEvents: true`以使整个数据填充器静音[模型事件](models.md#muting-events)，或用`event.Muted(ctx)`包裹单个写入：

```go
// database/seeders/users.go
package seeders

import (
	"context"

	"go.laravel.com/event"

	"app/database/factories"
)

func users(ctx context.Context) error {
	_, err := factories.User.CreateMany(event.Muted(ctx), 50)

	return err
}
```

模型[钩子](models.md#hooks)仍然运行，因此仍然设置`Creating`钩子中设置的字段（例如slugs）。要将数据填充器呼叫的数据填充器也静音，请传递`event.Muted(ctx)`至`laravel.CallSeeder`。

<a name="seeders-you-can-run-again"></a>
### 数据填充器可以再次运行

从简介中运行`users`数据填充器两次在`email`列的唯一索引上失败，因为测试用户已经存在。在本地开发过程中，`migrate:fresh --seed`通过从空数据库开始来避免这种情况。对于您打算在生产中运行的数据填充器，例如添加默认角色的数据填充器，请使用[`model.FirstOrCreate`](models.md#finding-or-creating-models)、`model.UpdateOrCreate`、`model.Upsert`或`InsertOrIgnore`再次安全运行（如上面的`roles`数据填充器）。

例如，此版本的`users`数据填充器通过电子邮件地址查找测试用户，并且仅当没有行匹配时才从两组值创建用户：

```go
password, err := hash.Make(ctx, "password")
if err != nil {
	return err
}

_, _, err = model.FirstOrCreate[models.User](ctx,
	db.Values{"email": "test@example.com"},
	db.Values{"name": "Test User", "password": password},
)
```

您的应用程序在处理请求之前所需的行属于[迁移](migrations.md)，因此它们在每个数据库上写入一次，作为每个部署的一部分。

<a name="running-seeders"></a>
## 运行数据填充器

运行`db:seed`以运行`All`中的每个数据填充器，或传递数据填充器的名称以仅运行该数据填充器：

```shell
laravel db:seed
laravel db:seed posts
```

`db:seed`打印每个数据填充器完成时的时间以及花费的时间。在[打电话给另一个人](#calling-other-seeders)调用的数据填充器之后完成的数据填充器：

```text
◆ roles  2.1ms
◆ posts  118.0ms
◆ comments  41.6ms
◆ Database seeded.
```

Laravel 将每个`db:seed`运行包装在一个事务中，因此如果任何数据填充器失败，Laravel 都会回滚该运行写入的所有内容。在 MySQL 和 MariaDB 上，更改表的语句（例如`TRUNCATE`或`CREATE TABLE`）会提前提交事务，因此会保留在它们之前写入的行。

如果外键约束使插入顺序变得困难，请将写入包裹在[`schema.WithoutForeignKeyConstraints`](schema.md#turning-foreign-key-checks-off)中。在 PostgreSQL 上，这仅适用于使用`.Deferrable()`创建的外键。

<a name="seeding-after-migrating"></a>
### 迁移后数据填充

要在一个命令中重建和数据填充开发数据库，请将`--seed`传递到`migrate:fresh`，或传递带有数据填充器名称的`--seeder`以仅运行该数据填充器。 `migrate`命令接受相同的选项：

```shell
laravel migrate:fresh --seed
laravel migrate:fresh --seeder posts
```

<a name="choosing-a-connection"></a>
### 选择连接

除非您用`--database`命名另一个[连接](database.md#using-more-than-one-database)，否则数据填充器会写入您的默认数据库。当命令运行时，数据填充器的`ctx`在该连接上携带事务，因此您的模型和查询会写入它：

```shell
laravel db:seed --database reporting
```

<a name="forcing-seeders-to-run-in-production"></a>
### 强制数据填充器在生产中运行

由于数据填充可以更改或替换数据，因此`db:seed`要求在生产中确认。传递`--force`即可在没有提示的情况下运行，例如在部署脚本中。在服务器上，运行编译好的二进制文件而不是`laravel`：

```shell
./app db:seed roles --force
```

<a name="seeding-in-tests"></a>
## 测试数据填充

要在测试套件中运行数据填充程序（对于单个测试，或对于测试数据库的每个副本一次），请选中[测试指南中有关数据库数据填充的部分](testing.md#seeding-the-database)。
