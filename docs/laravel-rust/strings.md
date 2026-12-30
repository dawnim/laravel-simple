# 字符串

- [简介](#introduction)
- [可用方法](#available-methods)
    - [大小写转换](#case)
    - [复数](#plurals)
    - [子串](#substrings)
    - [替换](#replacing)
    - [截短与换行](#shortening-and-wrapping)
    - [填充、掩码与清理](#padding-masking-and-cleaning)
    - [匹配](#matching)
- [随机字符串和标识符](#random-strings-and-identifiers)

<a name="introduction"></a>
## 简介

Laravel 通过扩展 trait `Str`提供字符串操作方法，可以直接在`&str`和`String`上调用，例如生成 URL slug、设置字段标签格式或截短预览文本。[预导入模块](prelude.md)会导入`Str`，因此可以在整个应用中使用这些方法：

```rust
use laravel::prelude::*;

let slug = "My First Post".slug();                                       // my-first-post
let label = "first_name".headline();                                     // First Name
let table = "BlogPost".snake().plural();                                 // blog_posts
let preview = "Thanks for the detailed write-up on queues".limit(20);    // Thanks for the detai...
```

在不导入预导入模块的文件中，用`use laravel::str::Str`将trait纳入范围。

所有长度、位置和宽度都对 Unicode 字符而不是原始字节进行操作，因此`"这是一段中文".take(2)`返回`"这是"`。对部分输入进行切片的方法（例如`after`和`take`）返回借用的`&str`，而转换文本的方法则返回新的`String`。

<a name="available-methods"></a>
## 可用方法

下表列出了`Str`trait提供的方法，按类别分组。

<a name="case"></a>
### 大小写转换

使用这些方法在命名约定之间转换标识符和标题：

| 方法 | 结果 |
| --- | --- |
| `"LaravelRustFramework".snake()` | `laravel_rust_framework` |
| `"LaravelRustFramework".kebab()` | `laravel-rust-framework` |
| `"laravel_rust_framework".studly()` | `LaravelRustFramework` |
| `"laravel_rust_framework".camel()` | `laravelRustFramework` |
| `"a nice title uses the correct case".title()` | `A Nice Title Uses The Correct Case` |
| `"EmailNotificationSent".headline()` | `Email Notification Sent` |
| `"taylor otwell".upper_first()` | `Taylor otwell` |
| `"Taylor".lower_first()` | `taylor` |
| `"laravelRust".split_upper()` | `["laravel", "Rust"]` |
| `"Hello World!".slug()` | `hello-world` |
| `"Hello World!".slug_with("_")` | `hello_world` |
| `"Ünïcödé".ascii()` | `Unicode` |

蛞蝓保留重音字母，所以`"Café".slug()`是`café`。要去掉重音，请先调用`ascii`。

<a name="plurals"></a>
### 复数

| 方法 | 结果 |
| --- | --- |
| `"photo".plural()` | `photos` |
| `"category".plural()` | `categories` |
| `"child".plural()` | `children` |
| `"BlogPost".plural()` | `BlogPosts` |
| `"blog_posts".singular()` | `blog_post` |
| `"people".singular()` | `person` |

`plural`和`singular`使用英文规则。在诸如`BlogPost`之类的名称中，他们更改了最后一个单词并保留其大小写。

<a name="substrings"></a>
### 子串

这些方法在搜索字符串、前缀、后缀或多个字符处剪切字符串：

| 方法 | 结果 |
| --- | --- |
| `"app/Http/Kernel".after("/")` | `Http/Kernel` |
| `"app/Http/Kernel".after_last("/")` | `Kernel` |
| `"app/Http/Kernel".before("/")` | `app` |
| `"app/Http/Kernel".before_last("/")` | `app/Http` |
| `"[a] and [b]".between("[", "]")` | `a] and [b` |
| `"[a] and [b]".between_first("[", "]")` | `a` |
| `"https://laravel.com".chop_start("https://")` | `laravel.com` |
| `"Photograph.rs".chop_end(".rs")` | `Photograph` |
| `"Build something amazing!".take(5)` | `Build` |

当字符串不包含搜索时，这些方法将返回整个字符串。

<a name="replacing"></a>
### 替换

| 方法 | 结果 |
| --- | --- |
| `"this/string".start("/")` | `/this/string` |
| `"this/string".finish("/")` | `this/string/` |
| `"the fox the dog".replace_last("the", "a")` | `the fox a dog` |
| `"Hello World".replace_start("Hello", "Laravel")` | `Laravel World` |
| `"Hello World".replace_end("World", "Laravel")` | `Hello Laravel` |
| `"Tacos are great!".swap(&[("Tacos", "Burritos"), ("great", "fantastic")])` | `Burritos are fantastic!` |

`start`和`finish`只有在字符串没有前缀或后缀时才添加前缀或后缀，所以`"/this/string".start("/")`仍然是`/this/string`。 `replace_start`和`replace_end`仅在字符串以搜索开始或结束时更改文本。

要替换每个匹配项，请使用标准库的`replace`。要仅替换第一个，请使用`replacen(search, replace, 1)`。

<a name="shortening-and-wrapping"></a>
### 截短与换行

当您在列表中显示长帖子或评论时，您会需要合适的预览。 `limit`剪切为多个字符，`words`剪切为多个单词：

| 方法 | 结果 |
| --- | --- |
| `"The quick brown fox".limit(9)` | `The quick...` |
| `"The quick brown fox".limit_with(9, " →")` | `The quick →` |
| `"Perfectly balanced, as all things should be.".words(3)` | `Perfectly balanced, as...` |
| `"Perfectly balanced, as all things should be.".words_with(3, " >>>")` | `Perfectly balanced, as >>>` |
| `"This is my name".excerpt("my", 3)` | `Some("...is my na...")` |
| `"The quick brown fox".word_wrap(10)` | `The quick\nbrown fox` |
| `"Hello   world".word_count()` | `2` |

`limit`和`words`只有在截断字符串时才追加结尾标记，标记不计入长度限制。`excerpt`返回匹配短语及其前后各最多`radius`个字符；未找到短语时返回`None`。

<a name="padding-masking-and-cleaning"></a>
### 填充、掩码与清理

| 方法 | 结果 |
| --- | --- |
| `"42".pad_start(5, '0')` | `00042` |
| `"James".pad_end(10, '-')` | `James-----` |
| `"James".pad_both(10, '_')` | `__James___` |
| `"taylor@example.com".mask('*', 3..)` | `tay***************` |
| `"4242424242424242".mask('*', ..12)` | `************4242` |
| `"  laravel    framework  ".squish()` | `laravel framework` |
| `"/docs//strings///methods".deduplicate('/')` | `/docs/strings/methods` |
| `"(555) 123-4567".digits()` | `5551234567` |

`mask`取字符位置范围，从头开始计算。要仅显示 16 位卡号的最后四位数字，请屏蔽`..12`。当字符串已经与您传递的宽度一样宽时，填充方法会按原样返回它。

<a name="matching"></a>
### 匹配

`resembles`根据`*`匹配任何字符（包括不匹配）的模式检查字符串。匹配区分大小写，并且必须覆盖整个字符串，这对于根据模式列表检查路径非常有用：

```rust
"posts/1/edit".resembles("posts/*");   // true
"posts/1/edit".resembles("*/edit");    // true
"posts".resembles("posts/*");          // false
```

对于纯子字符串、前缀或后缀，请使用标准库的`contains`、`starts_with`和`ends_with`。对于更复杂的图案，请使用[`regex`](https://docs.rs/regex)crate。

<a name="random-strings-and-identifiers"></a>
## 随机字符串和标识符

生成邀请链接、API 令牌或唯一标识符时，请使用`laravel::str`中的函数，这些函数取自操作系统的加密安全随机数生成器：

```rust
use laravel::str::{self, Ulid, Uuid};

let token: String = str::random(40);         // 40 letters and digits
let password: String = str::password(16);    // letters, digits, and symbols
let id: Uuid = str::uuid();                  // a version 4 UUID
let ordered: Uuid = str::uuid7();            // a version 7 UUID, which sorts by time
let ulid: Ulid = str::ulid();                // a ULID, such as 01K7XRWX0E4CMFRGZ8F5T0XFJN
```

由于`uuid7`和`ulid`在开始时嵌入了创建时间戳，因此它们按时间顺序排序并干净地附加到数据库 B 树索引，这使得它们成为比随机`uuid`值更好的主键选择。

`random`和`password`返回`String`，而`uuid`，`uuid7`和`ulid`返回键入的`Uuid`和`Ulid`值（当您需要字符串表示时调用`.to_string()`）。 `Uuid`和`Ulid`都直接在模型、查询和路径参数中工作。具有`Uuid`或`Ulid`[主键](models.md#primary-keys)的模型在创建时自动生成ID，因此仅在模型键之外生成标识符时直接调用`uuid7`或`ulid`。
