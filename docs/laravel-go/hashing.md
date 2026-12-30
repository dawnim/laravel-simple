# 哈希

- [简介](#introduction)
- [配置](#configuration)
- [基本用法](#basic-usage)
    - [哈希密码](#hashing-passwords)
    - [存储哈希值](#storing-hashes)
    - [验证密码是否与哈希值匹配](#verifying-that-a-password-matches-a-hash)
    - [确定密码是否需要重新哈希](#determining-if-a-password-needs-to-be-rehashed)

<a name="introduction"></a>
## 简介

`hash`包使用 bcrypt 对用户的密码进行哈希处理。 Bcrypt 是密码的绝佳选择，因为您可以调整哈希所需的时间，并随着硬件变得更快而提高它。对密码进行哈希处理时，速度越慢越好：每次猜测花费的时间越长，攻击者破解被盗哈希值所需的时间就越长。

在大多数应用程序中，您不需要经常调用`hash`包。 [身份认证](authentication.md)在用户登录时检查密码哈希值，自动升级密码，并在用户更改密码时哈希新密码。当您创建用户时，例如在注册处理函数或数据填充程序中，请自行调用`hash.Make`。

<a name="configuration"></a>
## 配置

默认情况下，Laravel 使用 12 轮 bcrypt 对密码进行哈希处理，这对于大多数应用程序来说都很好。您可以用`BCRYPT_ROUNDS`更改工作系数。每额外一轮都会使哈希所需的时间加倍：

```ini
BCRYPT_ROUNDS=12
```

使用[`laraveltest.New`](testing.md#configuring-your-tests)的测试，就像新应用程序中的测试一样，会自动进行 4 轮哈希以保持快速。

<a name="basic-usage"></a>
## 基本用法

<a name="hashing-passwords"></a>
### 哈希密码

您可以通过使用上下文和密码调用`hash.Make`来哈希密码。它使用`BCRYPT_ROUNDS`设置的轮数进行哈希处理，并返回哈希值以存储在您的用户表中。此注册处理函数对表单中的密码进行哈希处理并创建用户：

```go
package registrations

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}
```

一名处理员经过`r`。 [数据填充器](seeding.md)、[命令](console.md)或[队列任务](queues.md)传递了它收到的`ctx`：`hash.Make(ctx, "password")`。

<a name="password-length"></a>
#### 密码长度

Bcrypt 仅使用密码的前 72 个字节，因此`Make`拒绝带有`hash.ErrTooLong`的较长密码，后者会响应`422`错误页面，而不是将用户发送回表单。为您的密码字段指定`hash.Password`规则，如上面的注册表单所示。长密码则会验证失败，并且用户会看到“密码字段不得大于 72 字节”。在密码字段上。

`rule.Max(72)`是不够的，因为它对字符进行计数，而 ASCII 之外的字符需要多个字节。例如，25 个日语字符的密码通过`rule.Max(72)`，但需要 75 个字节。

<a name="storing-hashes"></a>
### 存储哈希值

将哈希存储在用户模型的`string`字段中，并标记字段`json:"-"`。新应用中的`User`模型，在`models/user.go`中，已经做到了。这是省略了其他字段的情况：

```go
package models

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"-"`
}
```

`json:"-"`标签将哈希值排除在包含用户的每个 Inertia 页面和 JSON 响应之外。如果没有它，这些响应会将用户的密码哈希发送到浏览器，因此请将标签保留在任何包含哈希的字段上。

<a name="verifying-that-a-password-matches-a-hash"></a>
### 验证密码是否与哈希值匹配

`hash.Check`验证纯文本密码（例如表单中的密码）是否与用户存储的哈希值相匹配。对于错误的密码，它返回`false`，对于它无法读取的哈希值：

```go
import "go.laravel.com/hash"

if hash.Check(form.Password, user.Password) {
	// The passwords match...
}
```

要登录用户，请使用[`auth.Attempt`](authentication.md#attempting-a-login)代替。它会为您检查密码，并且无论该帐户是否存在，都需要很长时间才能失败。

<a name="determining-if-a-password-needs-to-be-rehashed"></a>
### 确定密码是否需要重新哈希

当您提出`BCRYPT_ROUNDS`时，数据库中已有的哈希值将保留其旧轮次。对于使用当前设置以外的轮次生成的哈希，`hash.NeedsRehash`返回`true`。在`Check`接受密码后，立即再次对密码进行哈希处理，同时您仍然拥有纯文本：

```go
import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

if hash.Check(form.Password, user.Password) {
	if hash.NeedsRehash(r, user.Password) {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}

		if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
			return web.Fail(err)
		}
	}

	// Log the user in...
}
```

`auth.Attempt`会为您执行此操作，因此在您提高`BCRYPT_ROUNDS`后，每个用户的哈希值都会在下次登录时升级。新的哈希还会使用户退出其[其他设备](authentication.md#changing-a-password)，因此提高轮数会使每个用户退出其其他设备一次。
