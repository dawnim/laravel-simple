# 字符串与数值

- [简介](#introduction)
- [可用函数](#available-functions)
    - [案例](#case)
    - [复数](#plurals)
    - [子串](#substrings)
    - [更换](#replacing)
    - [缩短和包裹](#shortening-and-wrapping)
    - [填充、遮盖和清洁](#padding-masking-and-cleaning)
    - [匹配](#matching)
- [随机字符串和标识符](#random-strings-and-identifiers)
- [数字](#numbers)
    - [金额](#money)

<a name="introduction"></a>
## 简介

`str`包提供常用的字符串辅助函数，用于生成适合 URL 的短标识（slug）、格式化字段标签或截短预览文本。配套的`number`包可以把计数、文件大小和金额格式化为方便阅读的文本。这些都是普通函数，可在处理函数、邮件和命令等位置直接调用：

```go
import (
	"go.laravel.com/number"
	"go.laravel.com/str"
)

slug := str.Slug("My First Post")                                      // my-first-post
label := str.Headline("first_name")                                    // First Name
table := str.Plural(str.Snake("BlogPost"))                             // blog_posts
preview := str.Limit("Thanks for the detailed write-up on queues", 20) // Thanks for the detai...
views := number.Abbreviate(1_250_000)                                  // 1.3M
```

所有长度、位置和宽度都计算 Unicode 字符而不是字节，因此`str.Take("这是一段中文", 2)`返回`"这是"`。

每个视图已经可以调用一些格式化函数，例如`title`和`round`。要在您的视图中使用此页面的其他功能，例如`str.Limit`或`number.Cents`，请查看模板指南的[自定义函数](templates.md#functions-of-your-own)部分。

<a name="available-functions"></a>
## 可用函数

下表列出了`str`包中的函数，按类别分组。

<a name="case"></a>
### 案例

使用这些函数在命名约定之间转换标识符和标题：

| 功能 | 结果 |
| --- | --- |
| `str.Snake("BlogPost")` | `blog_post` |
| `str.Snake("UserID")` | `user_id` |
| `str.Kebab("BlogPost")` | `blog-post` |
| `str.Studly("blog_post")` | `BlogPost` |
| `str.Camel("blog_post")` | `blogPost` |
| `str.Title("a nice title uses the correct case")` | `A Nice Title Uses The Correct Case` |
| `str.Headline("EmailNotificationSent")` | `Email Notification Sent` |
| `str.UpperFirst("taylor otwell")` | `Taylor otwell` |
| `str.LowerFirst("Taylor")` | `taylor` |
| `str.SplitUpper("laravelFramework")` | `["laravel" "Framework"]` |
| `str.Slug("Hello World!")` | `hello-world` |
| `str.SlugWith("Hello World!", "_")` | `hello_world` |
| `str.ASCII("Ünïcödé")` | `Unicode` |

连续的大写字母一起作为一个单词，因此诸如`UserID`这样的 Go 字段会变成`user_id`。蛞蝓保留重音字母，所以`str.Slug("Café")`是`café`。要也删除重音符号，请先调用`str.ASCII`，如`str.Slug(str.ASCII("Café"))`所示。

对于大小写，使用标准库的`strings.ToUpper`和`strings.ToLower`。

<a name="plurals"></a>
### 复数

| 功能 | 结果 |
| --- | --- |
| `str.Plural("photo")` | `photos` |
| `str.Plural("category")` | `categories` |
| `str.Plural("child")` | `children` |
| `str.Plural("BlogPost")` | `BlogPosts` |
| `str.Singular("blog_posts")` | `blog_post` |
| `str.Singular("people")` | `person` |

`str.Plural`和`str.Singular`使用英文规则。在诸如`BlogPost`之类的名称中，他们更改了最后一个单词并保留其大小写。

当您显示有多少条内容时，例如帖子的评论，您可以将计数传递给`str.Plural`。对于计数为 1 的情况，它返回未更改的单词；对于任何其他计数，它返回复数形式，因此您不需要使用`if`作为单数：

```go
// 1 comment, or 3 comments
summary := fmt.Sprintf("%d %s", len(comments), str.Plural("comment", len(comments)))
```

<a name="substrings"></a>
### 子串

这些函数在搜索字符串或多个字符处剪切字符串：

| 功能 | 结果 |
| --- | --- |
| `str.After("app/Http/Kernel", "/")` | `Http/Kernel` |
| `str.AfterLast("app/Http/Kernel", "/")` | `Kernel` |
| `str.Before("app/Http/Kernel", "/")` | `app` |
| `str.BeforeLast("app/Http/Kernel", "/")` | `app/Http` |
| `str.Between("[a] and [b]", "[", "]")` | `a] and [b` |
| `str.BetweenFirst("[a] and [b]", "[", "]")` | `a` |
| `str.Take("Build something amazing!", 5)` | `Build` |

当字符串不包含搜索时，这些函数将返回整个字符串。如果您的代码需要知道搜索是否存在，例如当它从付款备忘录中读取发票编号时，请使用标准库的`strings.Cut`，它也会报告是否找到了搜索。

要删除一次前缀或后缀，例如 URL 的`https://`，请使用`strings.TrimPrefix`和`strings.TrimSuffix`。

<a name="replacing"></a>
### 更换

| 功能 | 结果 |
| --- | --- |
| `str.Start("this/string", "/")` | `/this/string` |
| `str.Finish("this/string", "/")` | `this/string/` |
| `str.ReplaceLast("the fox the dog", "the", "a")` | `the fox a dog` |
| `str.ReplaceStart("Hello World", "Hello", "Laravel")` | `Laravel World` |
| `str.ReplaceEnd("Hello World", "World", "Laravel")` | `Hello Laravel` |
| `str.Swap("Tacos are great!", map[string]string{"Tacos": "Burritos", "great": "fantastic"})` | `Burritos are fantastic!` |

`str.Start`和`str.Finish`确保字符串以前缀或后缀的副本开始或结束，因此`str.Start("//this/string", "/")`也是`/this/string`。 `str.ReplaceStart`和`str.ReplaceEnd`仅在字符串以搜索开始或结束时更改文本。 `str.Swap`一次性替换映射上的每个键，因此替换后不会再被替换。

要替换每个匹配项，请使用标准库的`strings.ReplaceAll`。要仅替换第一个，请使用`strings.Replace(s, search, replace, 1)`。

<a name="shortening-and-wrapping"></a>
### 缩短和包裹

当您在列表中显示长帖子或评论时，您会需要合适的预览。 `str.Limit`剪切为多个字符，`str.Words`剪切为多个单词：

| 功能 | 结果 |
| --- | --- |
| `str.Limit("The quick brown fox", 9)` | `The quick...` |
| `str.LimitWith("The quick brown fox", 9, " →")` | `The quick →` |
| `str.Words("Perfectly balanced, as all things should be.", 3)` | `Perfectly balanced, as...` |
| `str.WordsWith("Perfectly balanced, as all things should be.", 3, " >>>")` | `Perfectly balanced, as >>>` |
| `str.Excerpt("This is my name", "my", 3)` | `"...is my na..."`, `true` |
| `str.WordWrap("The quick brown fox", 10)` | `The quick\nbrown fox` |
| `str.WordCount("Hello   world")` | `2` |

`str.Limit`和`str.Words`只有在剪断字符串时才添加结尾，结尾不计入限制。 `str.Excerpt`返回短语的第一个匹配项，忽略大小写，每侧最多包含多个字符。当该短语不存在时，它会报告`false`，因此搜索结果页面可能会退回到预览：

```go
excerpt, ok := str.Excerpt(post.Body, query, 40)
if !ok {
	excerpt = str.Limit(post.Body, 80)
}
```

<a name="padding-masking-and-cleaning"></a>
### 填充、遮盖和清洁

| 功能 | 结果 |
| --- | --- |
| `str.PadStart("42", 5, '0')` | `00042` |
| `str.PadEnd("James", 10, '-')` | `James-----` |
| `str.PadBoth("James", 10, '_')` | `__James___` |
| `str.Mask("taylor@example.com", '*', 3)` | `tay***************` |
| `str.Mask("4242424242424242", '*', 0, -4)` | `************4242` |
| `str.Squish("  laravel    framework  ")` | `laravel framework` |
| `str.Deduplicate("/docs//strings///methods", '/')` | `/docs/strings/methods` |
| `str.Digits("(555) 123-4567")` | `5551234567` |

`str.Mask`从字符位置到字符串末尾的掩码。您还可以传递一个长度，负长度会使末尾的许多字符未被屏蔽，因此要仅显示卡号的最后四位数字，请从`0`开始屏蔽，长度为`-4`。负数位置从末尾倒数。当字符串已经与您传递的宽度一样宽时，填充函数将原样返回。

<a name="matching"></a>
### 匹配

`str.Resembles`根据`*`匹配任何字符（包括不匹配）的模式检查字符串。匹配区分大小写，并且必须覆盖整个字符串，这对于根据模式列表检查路径非常有用：

```go
str.Resembles("posts/1/edit", "posts/*") // true
str.Resembles("posts/1/edit", "*/edit")  // true
str.Resembles("posts", "posts/*")        // false
```

对于纯子字符串、前缀或后缀，请使用标准库的`strings.Contains`、`strings.HasPrefix`和`strings.HasSuffix`。对于更复杂的模式，请使用标准库的[`regexp`](https://pkg.go.dev/regexp)包。

<a name="random-strings-and-identifiers"></a>
## 随机字符串和标识符

生成邀请链接、API 令牌或唯一标识符时，请使用`str`包中的函数，该函数取自操作系统的加密安全随机数生成器`crypto/rand`：

```go
token := str.Random(40)      // 40 letters and digits
password := str.Password(16) // letters, digits, and symbols
id := str.UUID()             // a version 4 UUID
ordered := str.UUID7()       // a version 7 UUID, which sorts by time
ulid := str.ULID()           // a ULID, such as 01arz3ndektsv4rrffq69g5fav
```

由于`str.UUID7`和`str.ULID`在开始时嵌入了创建时间戳，因此它们按时间顺序排序并干净地附加到数据库索引，这使得它们成为比随机`str.UUID`值更好的主键选择。选择`str.UUID7`作为`uuid`列，选择`str.ULID`作为 26 个字符的较短密钥。

这些函数中的每一个都返回一个`string`。带有字符串[主键](models.md#primary-keys)的模型不会生成其 ID，因此在创建模型之前设置 ID：

```go
post := models.Post{ID: str.UUID7(), Title: "My first post"}
if err := model.Create(r, &post); err != nil {
	return web.Fail(err)
}
```

<a name="numbers"></a>
## 数字

当您显示计数、文件大小或排名时，您会希望其按照人们阅读的方式进行格式化，例如`1,234,567`而不是`1234567`。 `number`包处理这个问题，它的每个函数都接受任何整数或浮点类型，因此您可以传递模型的`int64`计数或`float64`平均值而不进行转换：

| 功能 | 结果 |
| --- | --- |
| `number.Format(1234567)` | `1,234,567` |
| `number.Format(1234.567, 2)` | `1,234.57` |
| `number.Abbreviate(1_250_000)` | `1.3M` |
| `number.FileSize(1536)` | `1.5 KB` |
| `number.Percentage(87.25, 1)` | `87.3%` |
| `number.Ordinal(22)` | `22nd` |

从零开始半舍入，所以`number.Format(1234.5)`是`1,235`。每个函数都使用英文格式，在千位之间放置一个逗号，在小数点之前放置一个句点。

<a name="money"></a>
### 金额

金钱需要精确的金额，因此总数永远不会出现浮点错误。应用程序将其存储为整数分，或存储为`decimal`列中的[`numeric.Decimal`](database.md#dates-times-and-decimals)。 `number.Cents`显示以分为单位存储的金额，`number.Currency`显示以整数单位存储的金额：

```go
number.Cents(199950, "USD")    // $1,999.50
number.Currency(19.5, "EUR")   // €19.50
number.Currency(1999.5, "CHF") // 1,999.50 CHF
```

`USD`、`EUR`、`GBP`、`JPY`、`CAD`、`AUD`在金额前显示其符号。其他货币在其后显示其代码。没有小单位的货币，例如日元和韩元，不显示小数，并且因为它们的金额以整数单位存储，所以`number.Cents`不会将它们整除：

```go
number.Currency(1999, "JPY") // ¥1,999
number.Cents(1999, "JPY")    // ¥1,999
```

要显示`numeric.Decimal`，请先将其四舍五入到货币的小数位（这是精确的），然后将其作为`float64`传递：

```go
number.Currency(invoice.Total.Round(2).Float64(), "USD") // $1,883.55
```

> [!WARNING]
> 转换`numeric.Decimal`之前先进行舍入。`float64`不能精确表示所有半分位金额，因此未舍入的`1.005`可能显示成`$1.00`，而非`$1.01`。
