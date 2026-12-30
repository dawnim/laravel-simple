# 加密

- [简介](#introduction)
- [配置](#configuration)
    - [轮换您的加密密钥](#rotating-your-encryption-key)
- [使用加密器](#using-the-encrypter)
    - [加密一个值](#encrypting-a-value)
    - [解密一个值](#decrypting-a-value)
    - [加密其他类型](#encrypting-other-types)
- [加密模型列](#encrypting-model-columns)
    - [列表和结构](#encrypted-lists-and-structs)
    - [查询加密列](#querying-encrypted-columns)
    - [使用新密钥重新加密列](#re-encrypting-columns)

<a name="introduction"></a>
## 简介

有些机密信息保存后还需要取回原值，例如用户访问第三方服务的 API 令牌。这时无法使用[哈希](hashing.md)，因为哈希不可逆。`crypt`包使用 AES-256 加密数据，并为每个值生成消息认证码（MAC）；如果密文被篡改，解密就会失败。

Laravel 还为您的[Cookie](cookies.md#cookies-and-encryption)使用加密器，包括会话 cookie，因此即使您自己从未调用过该包，您的应用程序也依赖于它。

<a name="configuration"></a>
## 配置

加密器使用`.env`文件的`APP_KEY`变量中的密钥。 Laravel CLI 在您[创建您的应用程序](installation.md#creating-your-application)时设置它。如果您还没有`.env`文件，例如将应用程序克隆到另一台计算机后，请运行`key:generate`命令。它从`.env.example`创建`.env`并写入安全随机密钥：

```shell
laravel key:generate
```

请妥善保管密钥。获得密钥的人可以读取加密数据、伪造 Cookie，还可以生成应用信任的[签名 URL](urls.md#signed-urls)。

Laravel 默认使用`AES-256-CBC`。可以通过`APP_CIPHER`选择`AES-128-CBC`、`AES-128-GCM`或`AES-256-GCM`。请先选定加密算法，再生成`APP_KEY`，因为 AES-128 算法需要较短的密钥。事后更改算法会导致原有密文无法读取，即使在`APP_PREVIOUS_KEYS`中列出旧密钥也无济于事。

<a name="rotating-your-encryption-key"></a>
### 轮换您的加密密钥

如果您更改应用程序的密钥，则每个加密的 cookie 都将变得不可读，包括会话 cookie，因此所有用户都将被注销。使用旧密钥加密的任何其他内容也无法解密。

为了避免这种情况，请在`APP_PREVIOUS_KEYS`中列出您的旧密钥，并用逗号分隔，与`APP_KEY`中设置的完全相同：

```ini
APP_KEY=base64:J63qRTDLub5NuZvP+kb8YIorGS6qFYHKVo6u7179stY=
APP_PREVIOUS_KEYS=base64:2nLsGFGzyoae2ax3EF2Lyq/hH6QghBGLIq5uL+Gp8/w=
```

Laravel 始终使用当前密钥进行加密。为了解密，它会首先尝试当前密钥，然后再尝试之前的每个密钥，以便您的用户保持登录状态，并且您已发送的签名 URL 和密码重置链接继续有效。

如需旋转密钥，请将当前的`APP_KEY`复制到`APP_PREVIOUS_KEYS`中，然后生成新的密钥。 `key:generate`拒绝替换已经设置的密钥，所以通过`--force`：

```shell
laravel key:generate --force
```

数据库中的值将使用旧密钥保持加密状态，直到有人再次写入它们，因此将旧密钥保留在`APP_PREVIOUS_KEYS`中，直到您将这些行移至新密钥。要了解如何操作，请查看[使用新密钥重新加密列](#re-encrypting-columns)。

<a name="using-the-encrypter"></a>
## 使用加密器

`crypt`包提供了自己加密和解密字符串和其他值的函数。每个函数都会在您传递它的上下文中找到您的密钥，因此处理函数会传递`r`，而任务或命令会传递它收到的`ctx`。如果您希望 Laravel 为您加密和解密模型字段，请查看[加密模型列](#encrypting-model-columns)。

<a name="encrypting-a-value"></a>
### 加密一个值

您可以用`crypt.EncryptString`对字符串进行加密。假设您的`users`表有一个可为空的`github_token`列，保存在`User`模型上的`*string`字段中，并且您的设置页面允许用户粘贴 GitHub 令牌。此处理函数在登录用户的路由上，在存储 GitHub 令牌之前对其进行加密：

```go
package settings

import (
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type GitHubToken struct {
	Token string `json:"token"`
}

func (f *GitHubToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required))
}

func StoreGitHubToken(r *web.Request) *web.Response {
	form, err := r.Validate[GitHubToken]()
	if err != nil {
		return web.Fail(err)
	}

	githubToken, err := crypt.EncryptString(r, form.Token)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{"github_token": githubToken}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/settings")
}
```

<a name="decrypting-a-value"></a>
### 解密一个值

您可以用`crypt.DecryptString`解密一个值。当该值无法解密时，例如当有人更改它时，或者当它使用您不再拥有的密钥加密时，它会返回错误。该处理函数解密上面处理函数存储的令牌，并通过[HTTP客户端](http-client.md)调用GitHub的API来同步用户的存储库：

```go
import "go.laravel.com/httpclient"

func SyncRepositories(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.GitHubToken == nil {
		return web.Redirect("/settings")
	}

	token, err := crypt.DecryptString(r, *user.GitHubToken)
	if err != nil {
		return web.Redirect("/settings").With("status", "Please connect your GitHub account again.")
	}

	if _, err := httpclient.Token(token).Get(r, "https://api.github.com/user/repos"); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/repositories")
}
```

当不需要处理失败时，将错误传递给`web.Fail`，请求会收到服务器错误。

<a name="encrypting-other-types"></a>
### 加密其他类型

要加密结构体等非字符串值，请使用`crypt.Encrypt`。它能够加密任何可以编码为 JSON 的值，`crypt.Decrypt`则负责将其还原为原来的类型。下面的[第三方登录](social-login.md)回调运行在需要登录的路由上，将 GitHub 签发的令牌写入同一个允许为空的`github_token`列：

```go
package github

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.GitHub)
	if err != nil {
		return web.Fail(err)
	}

	githubToken, err := crypt.Encrypt(r, profile.Token)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{"github_token": githubToken}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/repositories")
}
```

当您读回该列时，请在括号中给出您加密的类型`crypt.Decrypt`：

```go
token, err := crypt.Decrypt[social.Token](r, *user.GitHubToken)
if err != nil {
	return web.Fail(err)
}

// Call GitHub with token.Access...
```

<a name="encrypting-model-columns"></a>
## 加密模型列

当您在[模型](models.md)上存储敏感值时，例如在设置页面上输入的第三方API令牌，请将该字段声明为`crypt.Encrypted[string]`。 Laravel 会在创建或更新写入值时对其进行加密，并在查询加载模型时对其进行解密，因此您的代码可以使用纯值，而数据库仅保存密文。

密文比它加密的值要长，而且长度各不相同，所以在迁移时给该列一个`text`类型，比如`table.Text("github_token").Nullable()`。然后在模型上声明该字段。指针保存一个可为空的列，因此没有令牌的用户有一个`nil`字段：

```go
// models/user.go
package models

import "go.laravel.com/crypt"

type User struct {
	ID          int64                    `json:"id"`
	Name        string                   `json:"name"`
	GitHubToken *crypt.Encrypted[string] `json:"-" db:"github_token"`
}
```

`db`标签命名该列，因为下划线命名法的字段名称将是`git_hub_token`。

与[密码哈希](hashing.md#storing-hashes)一样，加密值不会出现在您的响应中。 `Encrypted`值打印为`Encrypted([redacted])`并拒绝编码为 JSON，因此包含模型的页面或 JSON 响应会失败并出现错误，直到您标记字段`json:"-"`。当响应需要简单值时，请自行传递。

创建或更新采用纯值。例如，此处理函数存储从设置表单提交的 API 令牌：

```go
package settings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type GitHubToken struct {
	Token string `json:"token"`
}

func (f *GitHubToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required))
}

func StoreGitHubToken(r *web.Request) *web.Response {
	form, err := r.Validate[GitHubToken]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if err := model.Update(r, user, db.Values{"github_token": form.Token}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/settings")
}
```

要自己设置字段，例如在调用`model.Create`之前，请将普通值用`crypt.NewEncrypted`包裹起来，如`user.GitHubToken = new(crypt.NewEncrypted(token))`所示。

加载的模型将解密后的值保存在字段的`Value`中，因此您可以将其传递给任何采用`string`的函数：

```go
import "go.laravel.com/httpclient"

func SyncRepositories(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.GitHubToken == nil {
		return web.Redirect("/settings")
	}

	_, err := httpclient.Token(user.GitHubToken.Value).
		Get(r, "https://api.github.com/user/repos")
	if err != nil {
		return web.Fail(err)
	}

	// ...

	return web.Redirect("/repositories")
}
```

加载时使用您当前的密钥进行解密，然后使用`APP_PREVIOUS_KEYS`中的每个密钥进行解密。当没有密钥解密某个值时（例如使用不再拥有的密钥加密的值），查询将失败并出现命名该列的错误。

<a name="encrypted-lists-and-structs"></a>
### 列表和结构

要加密列表或映射，请将字段声明为切片或映射类型的 `Encrypted`，如 `crypt.Encrypted[[]string]` 或 `crypt.Encrypted[map[string]string]`。Laravel 会加密对应的 JSON。例如，`User` 模型可以存储一组紧急联系电话。

```go
EmergencyNumbers *crypt.Encrypted[[]string] `json:"-"`
```

创建或更新时直接传入普通切片，如 `db.Values{"emergency_numbers": numbers}`。加载后，切片保存在字段的 `Value` 中，可用 `len(user.EmergencyNumbers.Value)` 获取号码数量。

要加密您自己的结构，请为其字段添加`json`标签，就像对 JSON 列一样。此处，项目存储每次部署后调用的 Webhook 的 URL 和签名密钥：

```go
package models

import "go.laravel.com/crypt"

type DeployHook struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
}

type Project struct {
	ID         int64                        `json:"id"`
	DeployHook *crypt.Encrypted[DeployHook] `json:"-"`
}
```

更新采用简单的结构：

```go
hook := models.DeployHook{URL: url, Secret: secret}

if err := model.Update(r, &project, db.Values{"deploy_hook": hook}); err != nil {
	return web.Fail(err)
}
```

[第三方登录](social-login.md)`social.Token`类型也可以在`crypt.Encrypted[social.Token]`内部使用，用于存储 OAuth 令牌。 A`crypt.Encrypted[string]`对原始字符串进行加密，其他类型则先编码为JSON。

<a name="querying-encrypted-columns"></a>
### 查询加密列

由于对同一值加密两次会产生两个不同的密文，因此数据库无法通过加密值找到行。虽然`WhereNull`和`WhereNotNull`仍然有效，但诸如`Where("github_token", "=", token)`之类的条件不匹配任何行。当您需要通过秘密（例如客户端发送的 API 密钥）查找行时，请将其[哈希](authentication.md#stateless-authentication)存储在单独的索引列中，然后查询该列。

<a name="re-encrypting-columns"></a>
### 使用新密钥重新加密列

在您[轮换您的加密密钥](#rotating-your-encryption-key)之后，数据库中的值将保持使用旧密钥的加密状态，直到有人再次写入它们。 `UsesPreviousKey`报告先前的密钥是否解密了字段的值。更新会跳过值未更改的列，但它总是写入先前密钥解密的字段，因此分配相同的值会使用当前密钥再次对其进行加密。在从`APP_PREVIOUS_KEYS`中删除旧密钥之前，请重新加密仍然需要它的行。例如，这个[命令](console.md#writing-commands)将每个用户的 GitHub 令牌移动到当前密钥：

```go
package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ReencryptTokens encrypts every user's GitHub token with the current key.
type ReencryptTokens struct{}

func (*ReencryptTokens) Name() string { return "users:reencrypt-tokens" }

func (*ReencryptTokens) Description() string {
	return "Encrypt every user's GitHub token with the current key"
}

func (*ReencryptTokens) Run(ctx context.Context, c *console.Console) error {
	users := model.Query[models.User]().WhereNotNull("github_token")

	for user, err := range users.LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		if !user.GitHubToken.UsesPreviousKey() {
			continue
		}

		if err := model.Update(ctx, &user, db.Values{
			"github_token": user.GitHubToken.Value,
		}); err != nil {
			return err
		}
	}

	c.Success("Tokens re-encrypted.")

	return nil
}
```

将命令添加到`commands/commands.go`中的`All`列表中，如控制台指南中[注册命令](console.md#registering-commands)部分所述，然后在部署新密钥后运行它：

```shell
laravel users:reencrypt-tokens
```
