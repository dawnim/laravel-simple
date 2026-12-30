# 功能开关

- [简介](#introduction)
- [配置](#configuration)
    - [功能表](#the-features-table)
- [定义特征](#defining-features)
    - [列出您的功能](#listing-your-features)
    - [存储的名称](#stored-names)
    - [查询、服务和配置](#services-and-config)
- [富类型值](#rich-values)
- [检查功能](#checking-features)
    - [用户](#users)
    - [团队和其他范围](#teams-and-other-scopes)
    - [访客](#guests)
    - [应用范围的功能](#application-wide-features)
    - [中间件](#middleware)
    - [与页面共享功能](#sharing-features-with-pages)
    - [预加载](#eager-loading)
- [前置钩子](#before-hooks)
- [更新值](#updating-values)
    - [同时针对所有作用域](#every-scope-at-once)
    - [清除功能开关记录](#purging-features)
- [按名称划分的功能](#features-by-name)
- [自定义功能开关存储](#feature-stores-of-your-own)
- [测试](#testing)

<a name="introduction"></a>
## 简介

功能标志可让您逐步推出新功能，而无需每一步都进行部署。您可以首先为您的员工启用新的 API，然后将其扩展到百分之一的客户，最后为所有人启用。您还可以运行 A/B 实验，例如向每个用户显示“立即购买”按钮的三种颜色中的一种，并保留最畅销的颜色。

在 Laravel 中，功能是一个 Go 函数，它决定该功能对于用户、团队或整个应用程序的第一个价值。 Laravel 存储该值，因此用户在以后的每个请求中都会得到相同的答案，直到您更改或忘记它。 `feature`包定义您的功能，并使用您传递给它的上下文（例如处理函数中的请求）检查它们。

<a name="configuration"></a>
## 配置

默认情况下，Laravel 将特征值存储在数据库中，因此每个服务器都同意每个用户的值，并且存储的值在部署后仍然存在。使用以下环境变量配置 Laravel 存储特征值的位置：

| 变量 | 默认 | 目的 |
| --- | --- | --- |
| `FEATURE_STORE` | `database` | `database`、`memory`或[包](packages.md#what-a-package-can-add)添加的店铺名称。 |
| `DB_FEATURE_CONNECTION` | 默认数据库 | `database`存储后端的连接，[`cfg.Database.Connections`](database.md#using-more-than-one-database)之一。 |
| `DB_FEATURE_TABLE` | `features` | `database`存储后端的数据表。 |

`memory`存储在每个进程的内存中保存值，并在进程停止时丢失它们。它适合本地开发和测试，当你的应用程序没有数据库时，即未设置`DATABASE_URL`时，Laravel 会自动使用它。

<a name="the-features-table"></a>
### 功能表

`database`存储将值保存在`features`表中。在检查第一个功能之前，创建一个调用`feature.CreateTable(ctx)`的[迁移](migrations.md)并将其列在[`migrations.All`](migrations.md#registering-migrations)中：

```go
// database/migrations/2026_01_01_000000_create_features_table.go
package migrations

import (
	"context"

	"go.laravel.com/feature"
)

func createFeaturesTable(ctx context.Context) error {
	return feature.CreateTable(ctx)
}
```

然后运行您的迁移：

```shell
laravel migrate
```

`feature.CreateTable`创建`features`表（或`DB_FEATURE_TABLE`配置的表），其唯一索引位于`name`和`scope`上，因此并发的首次检查会同意一个存储值。

<a name="defining-features"></a>
## 定义特征

要定义一个功能，请使用该功能的名称及其功能调用`feature.Define`，并将结果保存在`features`包中的包级变量中。该函数采用上下文及其决定的范围（通常是您的`*models.User`），并返回该功能是否处于活动状态。例如，如果您的`User`模型有一个`IsStaff`字段，则此功能将为员工和百分之一的其他用户启用新的 API：

```go
// features/features.go
package features

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/lottery"

	"app/models"
)

var NewAPI = feature.Define("new_api", func(ctx context.Context, user *models.User) (bool, error) {
	return user.IsStaff || lottery.Odds(1, 100).Draw(ctx), nil
})
```

该函数在第一次检查该用户的功能时为每个用户运行一次，并且 Laravel 存储它返回的内容。随后的检查会读取存储的值，而无需再次运行该函数，因此每个用户都会获得一次[概率抽选](lottery.md)抽奖并保留其结果。

<a name="listing-your-features"></a>
### 列出您的功能

Laravel 需要知道你的应用程序定义的每一项功能，因此将每一项都列在`Options.Features`中。 Laravel 使用该列表来检查没有两个功能共享名称，以[分享](#sharing-features-with-pages)页面中的每个功能，并在[清除](#purging-features)删除的功能时保留列出的功能的值。将列表保留在`features.All`中，靠近您的功能，然后将其传递到`bootstrap/app.go`中的`Options.Features`：

```go
// features/features.go
var All = []feature.Definition{NewAPI, PurchaseButton, BillingV2}
```

```go
// bootstrap/app.go
return laravel.Options{
	// ...
	Features: features.All,
}
```

检查列表中没有的功能会出现panic，并显示一条消息告诉您添加它。 [包](packages.md#feature-flags)在注册时会用`app.Features`添加自己的功能，因此您不必自己列出软件包的功能。

<a name="stored-names"></a>
### 存储的名称

Laravel 将每个值存储在您传递给`feature.Define`的名称下，而不是存储在 Go 变量的名称下。重命名功能会孤立已存储在旧名称下的每个值，因此在重命名变量时保留存储的名称：

```go
var NewServersAPI = feature.Define(
	"new_api",
	func(ctx context.Context, user *models.User) (bool, error) {
		return user.IsStaff, nil
	},
)
```

名称可以是任何文本，因此您还可以为功能指定一个在页面或管理屏幕中易于阅读的名称，例如`purchase-button`。

<a name="services-and-config"></a>
### 查询、服务和配置

功能的函数接收检查的上下文，因此它可以在做出决定之前查询数据库或调用另一个服务。例如，此功能为至少发表了十篇帖子的作者启用了新编辑器：

```go
// features/features.go
package features

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/models"
)

var NewEditor = feature.Define("new_editor", func(ctx context.Context, user *models.User) (bool, error) {
	published, err := model.Query[models.Post]().
		WhereEq("user_id", user.ID).
		WhereNotNull("published_at").
		Count(ctx)
	if err != nil {
		return false, err
	}

	return published >= 10, nil
})
```

如果函数返回错误，则检查会因该错误而失败，不会存储任何内容，并且下一次检查将再次运行该函数。

上下文还承载应用程序，因此该函数可能通过`services.From(ctx)`到达您的应用程序的[服务](services.md)，并通过`config.From(ctx)`到达其配置。该函数仅在范围的第一次检查时运行，因此稍后更改配置不会更改已存储的值。

<a name="rich-values"></a>
## 富类型值

并非所有功能都打开或关闭。对于多个变体的实验，例如测试“立即购买”按钮的三种颜色，请以`encoding/json`可以编码的任何类型从函数返回变体。类型的零值，例如`""`或 nil 指针，意味着该功能处于非活动状态：

```go
// features/features.go
type ButtonColor string

const (
	BlueSapphire ButtonColor = "blue-sapphire"
	SeafoamGreen ButtonColor = "seafoam-green"
	TartOrange   ButtonColor = "tart-orange"
)

var PurchaseButton = feature.Define(
	"purchase-button",
	func(ctx context.Context, user *models.User) (ButtonColor, error) {
		colors := []ButtonColor{BlueSapphire, SeafoamGreen, TartOrange}

		return colors[user.ID%3], nil
	},
)
```

Laravel 将丰富的值存储为 JSON，例如`"seafoam-green"`。如果存储的值不再解码为功能的类型，例如在将类型从字符串更改为结构之后，Laravel 会再次运行该函数并存储新结果。

<a name="checking-features"></a>
## 检查功能

每个检查都会命名一个功能和一个范围，即该功能决定的用户、团队或其他值。要检查功能，请将范围传递给`feature.For`，然后使用请求或其他上下文调用`Active`或`Value`。

<a name="users"></a>
### 用户

功能通过调用其`FeatureScope`方法来检查范围，该方法返回 Laravel 存储范围值的键。在`models/user.go`中给你的`User`模型一个`FeatureScope`方法，用`feature.KeyOf`构建：

```go
// models/user.go
func (u *User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}
```

在handler中，将`r.User`返回的登录用户传递给`feature.For`，调用`Active`：

```go
package servers

import (
	"go.laravel.com/feature"
	"go.laravel.com/web"

	"app/features"
	"app/handlers/servers/v1"
	"app/handlers/servers/v2"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	active, err := feature.For(user).Active(r, features.NewAPI)
	if err != nil {
		return web.Fail(err)
	}
	if active {
		return v2.Index(r)
	}

	return v1.Index(r)
}
```

使用`Value`获取函数返回的键入值，无论是`bool`还是[丰富的价值](#rich-values)：

```go
color, err := feature.For(user).Value(r, features.PurchaseButton)
if err != nil {
	return web.Fail(err)
}

if color == "" {
	// Don't show the button...
} else {
	// Show the button in this color...
}
```

Laravel 将请求的其余部分的每个值保留在内存中，因此一个用户多次检查同一功能时只读取存储一次。下一个请求再次从存储中读取。 [命令](console.md)或[队列任务](queues.md)用它接收到的`ctx`检查功能，并且每次运行命令和每次尝试任务都会再次读取存储。

<a name="teams-and-other-scopes"></a>
### 团队和其他范围

要将某个功能的范围扩展到整个团队，例如团队的每个成员都应该一起看到的新计费页面，请也为您的`Team`模型提供`FeatureScope`方法：

```go
// models/team.go
func (t *Team) FeatureScope() string {
	return feature.KeyOf("Team", t.ID)
}
```

传递`feature.KeyOf`一个永远不会改变的短类型，比如`"Team"`。改变已经为您的团队存储的每个值的善良孤儿。

团队功能的功能取`*models.Team`。例如，此功能为拥有 50 个或更多席位的团队以及一百个较小团队中的一个启用新的计费页面：

```go
var BillingV2 = feature.Define("billing_v2", func(ctx context.Context, team *models.Team) (bool, error) {
	return team.Seats >= 50 || lottery.Odds(1, 100).Draw(ctx), nil
})
```

然后检查您已加载的团队的功能：

```go
active, err := feature.For(team).Active(r, features.BillingV2)
if err != nil {
	return web.Fail(err)
}
if active {
	return web.Redirect("/billing/v2")
}
```

每个功能都按其范围键入，因此检查用户的团队功能不会编译。

<a name="guests"></a>
### 访客

无人登录时，`r.User`返回 nil，因此上面的处理函数也可以用于访客能访问的页面。用户为 nil 时，该功能默认关闭，Laravel 不会执行其判定函数。如果也需要为访客判断功能是否启用，请在定义功能时调用`ForGuests`。Laravel 会以 nil 用户调用函数，所有访客共用一个存储值：

```go
var HolidayBanner = feature.Define(
	"holiday_banner",
	func(ctx context.Context, user *models.User) (bool, error) {
		return user == nil || !user.IsStaff, nil
	},
).ForGuests()
```

<a name="application-wide-features"></a>
### 应用范围的功能

当一项功能对每个人都有一个值时，例如宣布定期维护的横幅，请使用用`feature.Global`代替范围的函数来定义它：

```go
var MaintenanceBanner = feature.Define(
	"maintenance_banner",
	func(ctx context.Context, _ feature.Global) (bool, error) {
		return false, nil
	},
)
```

使用`feature`包的顶级函数检查和更新应用程序范围的功能，这些功能不占用任何范围：

```go
active, err := feature.Active(r, features.MaintenanceBanner)
if err != nil {
	return web.Fail(err)
}

if active {
	// Show the banner...
}
```

<a name="middleware"></a>
### 中间件

要将路由限制为具有某项功能的用户，请在路由文件中附加`middleware.RequireFeature`。对于用户范围的功能，它会自动从请求中读取登录用户；对于`feature.Global`功能，它检查全局范围。当该功能处于非活动状态时，Laravel 会响应`400 Bad Request`：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/features"
	"app/handlers/servers"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.RequireFeature(features.NewAPI)).
		Get("/servers", servers.Index)
}
```

如需多个功能，请为每个功能附加一个`RequireFeature`。要在功能处于非活动状态时返回不同的响应，例如重定向到升级页面，请将处理函数传递给`Otherwise`，该处理函数将代替路由的处理函数运行：

```go
route.Middleware(
	middleware.RequireFeature(features.NewAPI).Otherwise(func(r *web.Request) *web.Response {
		return web.Redirect("/upgrade")
	}),
).Get("/servers", servers.Index)
```

若要按团队等自定义范围计数，请链式调用`For`，传入从请求中确定范围的函数：

```go
route.Middleware(
	middleware.RequireFeature(features.BillingV2).For(func(r *web.Request) (*models.Team, error) {
		team, err := model.FromRoute[models.Team](r)

		return &team, err
	}),
).Get("/teams/{team}/billing", billing.Show)
```

<a name="sharing-features-with-pages"></a>
### 与页面共享功能

您的页面通常需要功能值来显示或隐藏部分 UI，例如链接或按钮的颜色。 `All`返回范围类型的每个特征的值，以存储的名称为键。非活动功能是`false`，丰富的值是变体本身，例如`"seafoam-green"`，因此映射会编码为您的页面可以读取的 JSON：

```json
{ "new_api": true, "purchase-button": "seafoam-green", "holiday_banner": false }
```

如果你的应用程序使用[Inertia](inertia.md)，请将映射添加到`bootstrap/app.go`中的`share`函数返回的props中，这样每个页面都会收到它：

```go
// bootstrap/app.go
func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	flags, err := feature.For(user).All(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":      config.From(r).App.Name,
		"auth.user": user,
		"features":  flags,
	}, nil
}
```

`feature.For(user).All`中的映射遗漏了应用程序范围内的功能。如果您的页面也需要这些，请添加`feature.All(r)`返回的映射。

如果您的页面是[视图](views.md)，则每个视图都有一个内置的`feature`功能，该功能可以根据登录用户的存储名称检查功能，或者全局检查应用程序范围的功能。不活动的功能返回其类型的零值（例如`false`或`""`），丰富的值返回值本身，没有功能的名称将导致渲染失败：

```html
{{if feature "new_api"}}
	<a href="/api/docs">Try the new API</a>
{{end}}

{{if eq (feature "purchase-button") "tart-orange"}}
	<button class="bg-orange-500">Buy now</button>
{{end}}
```

对于范围为另一个模型（例如团队）或没有登录用户的邮件视图的功能，请将范围作为第二个参数传递：

```html
{{if feature "billing_v2" .Team}}
	<a href="/billing">Manage billing</a>
{{end}}
```

> [!WARNING]
> 隐藏链接或按钮并不能保护其背后的路由。也请务必检查路由处理函数中的功能，或用[`RequireFeature`](#middleware)保护路由。

<a name="eager-loading"></a>
### 预加载

当您渲染范围列表（例如团队表）并检查每个范围的功能时，Laravel 将为每个团队查询一次存储。要在一次查询中读取每个团队的值，请在循环之前调用`feature.Load`与团队：

```go
if err := feature.Load(r, features.BillingV2, teams...); err != nil {
	return web.Fail(err)
}

for _, team := range teams {
	billing, err := feature.For(team).Active(r, features.BillingV2)
	if err != nil {
		return web.Fail(err)
	}

	// ...
}
```

<a name="before-hooks"></a>
## 前置钩子

有时您需要暂时覆盖某个功能而不丢失其存储的值。例如，您可能在新的结账功能推出过程中发现了一个错误，并且希望在修复该问题时对除工作人员之外的所有人隐藏该结账功能。在 Laravel 读取存储的值之前，每个检查都会运行 before 钩子，因此它可以在不更改存储内容的情况下决定检查。带`Before`的特征加一。在此示例中，只有员工才能看到新结账，而`.env`文件中的`CHECKOUT_PAUSED`是`true`：

```go
// features/features.go
var NewCheckout = feature.Define(
	"new_checkout",
	func(ctx context.Context, user *models.User) (bool, error) {
		return lottery.Odds(1, 10).Draw(ctx), nil
	},
).Before(func(ctx context.Context, user *models.User) (bool, bool) {
	if os.Getenv("CHECKOUT_PAUSED") != "true" {
		return false, false
	}

	return user.IsStaff, true
})
```

钩子返回一个值，该值决定是否进行检查。当它报告`true`时，检查返回钩子的值，并且存储保留它所拥有的值。当它报告`false`时，储值决定，所以一旦取消设置`CHECKOUT_PAUSED`，每个用户都会收回他们的储值。当应用程序启动时，Laravel 将`.env`读入进程的环境，因此`os.Getenv`可以看到它的变量。

<a name="updating-values"></a>
## 更新值

您可以自己更新作用域的存储值，例如让客户从处理函数、命令或任务提前访问新 API：

```go
flags := feature.For(user)

err := flags.Activate(r, features.NewAPI)
err = flags.ActivateWith(r, features.PurchaseButton, features.TartOrange)
err = flags.Deactivate(r, features.NewAPI)
err = flags.Forget(r, features.PurchaseButton)
```

对于返回`bool`的特征使用`Activate`，对于具有丰富值的特征使用`ActivateWith`。 `Forget`删除存储的值，因此下次检查再次运行该功能。对于应用程序范围的功能，请调用`feature`包的同名函数，例如`feature.Deactivate(r, features.MaintenanceBanner)`。

<a name="every-scope-at-once"></a>
### 同时针对所有作用域

一旦某个功能准备好供所有人使用，或者实验产生了胜利者，请调用`feature.ForEveryone`立即更新该功能的每个存储值：

```go
err := feature.ForEveryone().Activate(r, features.NewAPI)

err = feature.ForEveryone().ActivateWith(r, features.PurchaseButton, features.SeafoamGreen)
```

`Activate`、`ActivateWith`、`Deactivate`仅更改已存储的值。尚未检查的用户仍会在第一次检查时获得该函数的结果，因此在完成推出后也请更新该函数。 `Forget`删除该功能的每个存储值，因此每个范围在下一次检查时再次运行该功能。

<a name="purging-features"></a>
### 清除功能开关记录

`feature:purge`命令删除您命名的特征的存储值。清除代码仍然定义的功能会使每个作用域在下一次检查时再次运行其功能，并且清除您删除的功能会清除它留下的值：

```shell
laravel feature:purge new_api purchase-button
```

在没有名称的情况下运行`feature:purge`会清除每个存储的特征，因此每个特征都会被重新决定。要保留某些功能，请为您保留的每个功能传递一次`--except`。您还可以通过`--except-defined`，例如在部署期间，仅清除`Options.Features`中不再存在的功能：

```shell
laravel feature:purge --except-defined
```

<a name="features-by-name"></a>
## 按名称划分的功能

管理仪表板或 API 以文本形式接收功能名称，而不是 Go 变量。调用`feature.Find`可以通过存储的名称查找功能。它以`feature.Definition`的形式返回该功能，并在您的应用程序未定义具有该名称的功能时报告`false`。 `ValueOf`和`Set`采用`Definition`并使用非类型化值，例如来自请求的 JSON。

例如，此处理函数为用户设置`PUT /admin/users/{user}/features`的功能。保护路由，以便只有管理员才能访问它，如[授权](authorization.md)指南所述：

```go
package admin

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func UpdateFeature(r *web.Request) *web.Response {
	type featureInput struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	}
	input, err := r.Bind[featureInput]()
	if err != nil {
		return web.Fail(err)
	}

	flag, ok := feature.Find(r, input.Name)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := feature.For(&user).Set(r, flag, input.Value); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
```

该值必须是功能类型编码的值，例如`"seafoam-green"`代表`features.SeafoamGreen`，`false`或`null`则停用该功能。当该值不适合特征的类型时，Laravel 会响应`422`来命名该特征并且不存储任何内容。要列出您的应用程序定义的每个功能，请致电`feature.Defined(r)`。

<a name="feature-stores-of-your-own"></a>
## 自定义功能开关存储

要将特征值保存在另一个后端，例如Redis或外部特征标记服务，请实现`feature.Store`接口。每个值都是一个范围内功能的 JSON，由功能名称和范围的键作为键，因此您的存储会保留字节并返回它们不变：

```go
type Store interface {
	Get(ctx context.Context, features, scopes []string) (map[feature.Pair][]byte, error)
	Add(ctx context.Context, feature, scope string, value []byte) ([]byte, error)
	Set(ctx context.Context, feature, scope string, value []byte) error
	UpdateAll(ctx context.Context, feature string, value []byte) error
	Forget(ctx context.Context, feature, scope string) error
	Purge(ctx context.Context, features ...string) error
	Names(ctx context.Context) ([]string, error)
}
```

每个方法的文档注释说明了该方法必须执行的操作。 `Add`必须在一个原子步骤中检查和存储，例如忽略唯一键冲突的插入，以便并发的首次检查在一个值上达成一致。

在`bootstrap/app.go`的`Register`选项中按名称注册存储后端。在此示例中，`stores`是您自己的包，用于保存 Redis 存储：

```go
return laravel.Options{
	// ...

	Features: features.All,
	Register: func(app *laravel.Registrar) error {
		app.FeatureStore("redis", stores.NewRedisFeatureStore(
			app.Env().String("REDIS_ADDR", "127.0.0.1:6379"),
		))

		return nil
	},
}
```

然后用`FEATURE_STORE=redis`选择`.env`中的存储后端。因为`FEATURE_STORE`选择了存储后端，所以您的测试将保留在他们为您选择的`memory`存储后端中。包以与`Register`方法中的`app.FeatureStore`相同的方式注册存储后端。要了解更多信息，请查看套件指南的[包可以添加什么](packages.md#what-a-package-can-add)部分。

<a name="testing"></a>
## 测试

测试使用`memory`存储，每个测试都构建自己的应用程序，因此每个测试都从一个空存储开始，不需要特征表。

要为测试的其余部分固定每个范围的特征值，请使用客户端上下文调用`feature.Fake`：

```go
package feature_test

import (
	"testing"

	"go.laravel.com/feature"

	"app/features"
	"app/tests"
)

func TestTheNewAPIListsServers(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.NewAPI, true)
	feature.Fake(client.Context(), features.PurchaseButton, features.TartOrange)

	client.Get("/api/servers").AssertOK()
}
```

要在测试中途更改值，请再次调用`feature.Fake`。要为每个范围返回不同的值，请使用采用功能范围的函数（例如`*models.User`）调用`feature.FakeUsing`，并返回范围的值：

```go
feature.FakeUsing(client.Context(), features.NewAPI, func(user *models.User) bool {
	return user.ID == 1
})
```

对于绘制[概率抽选](lottery.md#testing)的功能，您也可以用`laraveltest.Lottery(lottery.AlwaysWin)`或`laraveltest.Lottery(lottery.AlwaysLose)`构建客户端。在特定功能很重要的 HTTP 测试中，优先选择`feature.Fake`而不是`lottery.Fix`，因为会话中间件可能会在处理函数运行之前用完固定绘制。
