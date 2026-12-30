# 多语言与本地化

Laravel Go v0.7.0 中文文档 · [英文原文](../en/laravel-go/localization.md)

- [简介](#introduction)
- [配置](#configuration)
- [编写翻译](#writing-translations)
- [翻译文本](#translating-text)
    - [替换占位符](#replacing-placeholders)
    - [复数形式](#plurals)
    - [在模板中翻译](#translating-in-templates)
- [选择请求语言](#choosing-the-language-of-a-request)
- [翻译框架内置消息](#translating-laravels-messages)
- [校验提示](#validation-messages)
    - [翻译字段名](#translating-field-labels)
- [队列任务与邮件](#queued-jobs-and-emails)
    - [按收件人的语言发送](#recipient-languages)
        - [用户偏好语言](#user-preferred-locales)
- [扩展包翻译](#package-translations)

<a name="introduction"></a>
## 简介

页面文字、校验提示、通知和邮件共用一套翻译。新建项目默认没有 `lang` 目录，可自行创建，或运行 `laravel lang:publish`。每种语言对应一个 JSON 文件。

```text
lang/
    es.json
    fr.json
```

例如在 `lang/es.json` 中，将界面上的英文原句映射为西班牙语。

```json
{
    "Dashboard": "Tablero",
    "Welcome back, :name!": "¡Bienvenido de nuevo, :name!"
}
```

使用 `lang.Get` 读取译文。英文原句本身就是键，缺少译文时仍能展示原文。

```go
import "go.laravel.com/lang"

title := lang.Get(r, "Dashboard")
```

<a name="configuration"></a>
## 配置

应用默认使用英语。可在 `.env` 中分别设置默认语言和缺少翻译时的回退语言。

```ini
APP_LOCALE=en
APP_FALLBACK_LOCALE=en
```

翻译文件与[视图](views.md)一样会编译进二进制文件。运行 `lang:publish` 会创建 `lang/lang.go` 并嵌入这些文件。

```go
// lang/lang.go
package lang

import "embed"

//go:embed *.json
var Files embed.FS
```

在 `bootstrap/app.go` 中通过 `Translations` 注册。

```go
import "app/lang"

func Options() laravel.Options {
	return laravel.Options{
		// ...

		Translations: lang.Files,
	}
}
```

<a name="writing-translations"></a>
## 编写翻译

按语言或地区命名文件，例如 `es.json`、`fr.json` 和巴西葡萄牙语 `pt_BR.json`。键必须保留英文原句的标点与占位符，值填写译文。

```json
{
    "Dashboard": "Tablero",
    "Your order has shipped.": "Tu pedido ha sido enviado."
}
```

当前语言下译文为空或不存在时，Laravel 先查不带地区的语言文件，例如从 `pt_BR` 回退至 `pt.json`，再查 `APP_FALLBACK_LOCALE`，最后返回英文原句。

启动时会加载所有翻译文件。若 JSON 无效，启动失败并指出文件名。开启[调试模式](configuration.md#debug-mode)后，修改翻译文件会自动重载。

<a name="translating-text"></a>
## 翻译文本

向 `lang.Get` 传入[上下文](context.md)和英文原句。处理器使用请求 `r`，任务、命令和邮件使用框架传入的 `ctx`。下面在保存个人资料后写入一条本地化提示。

```go
import (
	"go.laravel.com/lang"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	// Save the profile...

	r.Session().Flash("status", lang.Get(r, "Your profile has been saved."))

	return web.Redirect("/profile")
}
```

<a name="replacing-placeholders"></a>
### 替换占位符

在译文里用 `:name` 声明占位符，再向 `lang.Get` 依次传入名称和值。

```go
greeting := lang.Get(r, "Welcome back, :name!", "name", user.Name)
```

`:Name` 将值的首字母转为大写，`:NAME` 将整个值转为大写。

```go
// "Welcome, Taylor!"
greeting := lang.Get(r, "Welcome, :Name!", "name", "taylor")

// "Welcome, TAYLOR!"
shout := lang.Get(r, "Welcome, :NAME!", "name", "taylor")
```

译文中可以按目标语言的语序调整占位符位置。

```json
{
    ":count items in :folder": "En :folder hay :count elementos"
}
```

<a name="plurals"></a>
### 复数形式

调用 `lang.Choice`，传入数量、英文单数和复数形式。框架自动替换 `:count`。

```go
// "1 comment" or "5 comments"...
comments := lang.Choice(r, count, ":count comment", ":count comments")
```

其他占位符与 `lang.Get` 的用法一致。

```go
summary := lang.Choice(
	r,
	count,
	":name left :count comment",
	":name left :count comments",
	"name", user.Name,
)
```

用英文复数原句作键，值为按数量分类的对象。例如捷克语文件 `lang/cs.json` 可以分别处理零、一、二至四和其余数量。

```json
{
    ":count comments": {
        "=0": "Žádné komentáře",
        "one": ":count komentář",
        "few": ":count komentáře",
        "other": ":count komentářů"
    }
}
```

[Unicode 复数规则](https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html)定义了 `zero`、`one`、`two`、`few`、`many` 和 `other`。只需写目标语言使用的类别，始终保留 `other` 作为默认值。`=0` 等键可指定确切数量的文案，英语也能在 `lang/en.json` 中这样配置。

```json
{
    ":count comments": {
        "=0": "No comments yet",
        "one": ":count comment",
        "other": ":count comments"
    }
}
```

<a name="translating-in-templates"></a>
### 在模板中翻译

在[模板](templates.md)里调用 `__`，后面可传占位符名称和值。

```html
<h1>{{__ "Welcome back, :name!" "name" .User.Name}}</h1>
```

处理数量时使用 `transChoice`。

```html
<p>{{transChoice .Count ":count comment" ":count comments"}}</p>
```

模板会转义翻译结果，用户姓名等变量无法向页面插入 HTML。用 `htmlLang` 设置 `<html>` 的 `lang` 属性，它会将 `pt_BR` 转为符合 HTML 规范的 `pt-BR`。

```html
<html lang="{{htmlLang}}">
```

<a name="choosing-the-language-of-a-request"></a>
## 选择请求语言

每个请求从 `APP_LOCALE` 开始。处理器运行前调用 `lang.WithLocale` 并传递返回的新上下文，语言仅对当前请求生效。`r.PreferredLocale()` 将浏览器的 `Accept-Language` 与默认语言和现有翻译匹配，例如 `es-MX` 可匹配 `lang/es.json`。在 `locales/locales.go` 编写中间件。

```go
package locales

import (
	"go.laravel.com/lang"
	"go.laravel.com/web"
)

func Negotiate(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(lang.WithLocale(r, r.PreferredLocale())))
}
```

在 `bootstrap/app.go` 加入全局中间件。

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Global.Append(web.MiddlewareFunc(locales.Negotiate))
},
```

若语言保存在 `users.locale`，应将读取登录用户的中间件放在 `m.Web` 中，位于 `auth.Session` 之后、`inertia.Middleware` 之前。调用 `lang.Locale` 获取当前语言。

```go
locale := lang.Locale(r)
```

<a name="translating-laravels-messages"></a>
## 翻译框架内置消息

运行 `lang:publish` 将校验、登录失败、分页和重置密码邮件等内置文案写入指定语言文件。

```shell
laravel lang:publish es
```

命令会补齐 `lang/es.json` 中缺少的键，译文留空。首次运行也会创建 `lang/lang.go` 并提示[注册翻译](#configuration)。尚未翻译的文字使用回退语言或英语。升级框架后可再次运行，按字母排序并保留已有译文。

<a name="validation-messages"></a>
## 校验提示

用 `laravel lang:publish <locale>` 导出内置[校验](validation.md)模板，在同一份 JSON 文件中填写译文。

```json
{
    "The :attribute field is required.": "El campo :attribute es obligatorio.",
    "The :attribute field must be accepted.": "El campo :attribute debe ser aceptado."
}
```

通过 `.Message(...)` 或自定义规则中的 `field.Fail(...)` 设置的[自定义提示](validation.md#custom-messages-and-labels)，同样以英文原句为键。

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

将对应译文添加到语言文件。

```json
{
    "Please enter your :attribute.": "Por favor, ingresa tu :attribute.",
    "email address": "correo electrónico"
}
```

<a name="translating-field-labels"></a>
### 翻译字段名

`:attribute` 表示字段的显示名称。默认将 `last_name` 转为 `last name`，也可以用 `.Label("email address")` 指定名称。要让错误提示中的字段名也随语言变化，将英文名称单独写入 JSON。

```json
{
    "The :attribute field is required.": "El campo :attribute es obligatorio.",
    "email address": "correo electrónico",
    "last name": "apellido"
}
```

框架分别翻译提示模板和字段名，再替换 `:attribute`。例如缺少邮箱时，西班牙语提示为「El campo correo electrónico es obligatorio.」。

<a name="queued-jobs-and-emails"></a>
## 队列任务与邮件

邮件和通知默认使用发送请求的语言，队列任务保留分发时的语言。这也适用于框架发送的[密码重置](passwords.md)和[邮箱验证](verification.md)邮件。

<a name="recipient-languages"></a>
### 按收件人的语言发送

调用 `Locale` 指定邮件或[通知](notifications.md)的语言。框架在构建消息时临时切换，完成后恢复原语言。消息进入队列后也会保留该设置。

```go
err := mail.To(&user).
	Locale("es").
	Queue(r, mails.OrderShipped{OrderID: order.ID})

err = notification.Locale("es").
	Queue(r, notifications.InvoicePaid{Invoice: invoice}, &user)
```

在邮件模板、邮件的 `Build` 或通知的 `Messages` 中翻译文本，避免在入队的处理器中提前翻译。

```go
import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
)

type OrderShipped struct {
	OrderID int64
}

func (m OrderShipped) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: lang.Get(ctx, "Order #:id has shipped", "id", m.OrderID),
		Text:    lang.Get(ctx, "Your order is on the way."),
	}
}
```

<a name="user-preferred-locales"></a>
#### 用户偏好语言

若账号保存了语言偏好，在 `User` 模型上实现 `PreferredLocale`。

```go
// models/user.go
func (u User) PreferredLocale() string {
	return u.Locale
}
```

向该用户发送邮件或通知时，框架会自动选用相应语言。

```go
err := mail.To(&user).Queue(r, mails.OrderShipped{OrderID: order.ID})
```

返回空字符串时沿用请求或任务的语言。向多人发送通知会分别选择语言。一封邮件同时发给多人时，仅当所有收件人的偏好一致才采用该语言。

<a name="package-translations"></a>
## 扩展包翻译

[扩展包](packages.md)可以在自己的 `lang` 目录提供 JSON 文件，将它们嵌入二进制，并在 `Register` 中注册。

```go
//go:embed lang/*.json
var translations embed.FS

func (q *Quotes) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(translations, "lang")
	if err != nil {
		return err
	}
	app.Translations(files)

	return nil
}
```

应用与扩展包翻译同一条原文时，应用中的译文优先，无需修改扩展包。
