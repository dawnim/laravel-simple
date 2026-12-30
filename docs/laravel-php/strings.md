# 字符串

- [简介](#introduction)
- [可用方法](#available-methods)

<a name="introduction"></a>
## 简介

Laravel包括多种用于操作字符串值的函数。其中许多函数由框架本身使用；但是，如果您觉得它们方便，您可以在自己的应用程序中自由使用它们。

<a name="available-methods"></a>
## 可用方法

<style>
    .collection-method-list > p {
        columns: 10.8em 3; -moz-columns: 10.8em 3; -webkit-columns: 10.8em 3;
    }

    .collection-method-list a {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
</style>

<a name="strings-method-list"></a>
### 字符串

<div class="collection-method-list" markdown="1">

[\__](#method-__)
[类基名](#method-class-basename)
[e](#method-e)
[预替换数组](#method-preg-replace-array)
[字符串::之后](#method-str-after)
[Str::最后之后](#method-str-after-last)
[字符串::apa](#method-str-apa)
[字符串::ascii](#method-str-ascii)
[字符串::之前](#method-str-before)
[Str::最后之前](#method-str-before-last)
[字符串::之间](#method-str-between)
[Str::BetweenFirst](#method-str-between-first)
[STR::骆驼](#method-camel-case)
[字符串::charAt](#method-char-at)
[字符串::chopStart](#method-str-chop-start)
[字符串::chopEnd](#method-str-chop-end)
[字符串::包含](#method-str-contains)
[Str::包含全部](#method-str-contains-all)
[Str::计数](#method-str-counted)
[Str::不包含](#method-str-doesnt-contain)
[Str::不结束](#method-str-doesnt-end-with)
[Str::不开始于](#method-str-doesnt-start-with)
[Str::去重](#method-deduplicate)
[Str::以结尾](#method-ends-with)
[str::摘录](#method-excerpt)
[字符串::完成](#method-str-finish)
[Str::fromBase64](#method-str-from-base64)
[字符串::标题](#method-str-headline)
[字符串::缩写](#method-str-initials)
[Str::inlineMarkdown](#method-str-inline-markdown)
[字符串::是](#method-str-is)
[Str::isAscii](#method-str-is-ascii)
[字符串::isJson](#method-str-is-json)
[Str::isUlid](#method-str-is-ulid)
[字符串::isUrl](#method-str-is-url)
[字符串::isUuid](#method-str-is-uuid)
[斯特::烤肉串](#method-kebab-case)
[字符串::lcfirst](#method-str-lcfirst)
[字符串::长度](#method-str-length)
[字符串::限制](#method-str-limit)
[字符串::下](#method-str-lower)
[字符串::降价](#method-str-markdown)
[字符串::掩码](#method-str-mask)
[字符串::匹配](#method-str-match)
[字符串::匹配所有](#method-str-match-all)
[字符串::isMatch](#method-str-is-match)
[Str::orderedUuid](#method-str-ordered-uuid)
[Str::pad两者](#method-str-padboth)
[Str::padLeft](#method-str-padleft)
[Str::padRight](#method-str-padright)
[字符串::密码](#method-str-password)
[字符串::复数](#method-str-plural)
[Str::复数Studly](#method-str-plural-studly)
[字符串::位置](#method-str-position)
[字符串::随机](#method-str-random)
[字符串::删除](#method-str-remove)
[字符串::重复](#method-str-repeat)
[字符串::替换](#method-str-replace)
[字符串::替换数组](#method-str-replace-array)
[Str::replaceFirst](#method-str-replace-first)
[字符串::替换最后一个](#method-str-replace-last)
[Str::replaceMatches](#method-str-replace-matches)
[字符串::替换开始](#method-str-replace-start)
[字符串::replaceEnd](#method-str-replace-end)
[字符串::反向](#method-str-reverse)
[字符串::单数](#method-str-singular)
[STR::蛞蝓](#method-str-slug)
[蛇::蛇](#method-snake-case)
[Str::挤压](#method-str-squish)
[字符串::开始](#method-str-start)
[Str::开始于](#method-starts-with)
[斯特::学习](#method-studly-case)
[字符串::子字符串](#method-str-substr)
[字符串::子字符串计数](#method-str-substrcount)
[Str::substr替换](#method-str-substrreplace)
[字符串::交换](#method-str-swap)
[斯特::采取](#method-take)
[字符串::标题](#method-title-case)
[字符串::toBase64](#method-str-to-base64)
[Str::音译](#method-str-transliterate)
[字符串::修剪](#method-str-trim)
[字符串::ltrim](#method-str-ltrim)
[字符串::rtrim](#method-str-rtrim)
[字符串::ucfirst](#method-str-ucfirst)
[字符串::ucsplit](#method-str-ucsplit)
[字符串::ucwords](#method-str-ucwords)
[Str::上部](#method-str-upper)
[字符串::ulid](#method-str-ulid)
[字符串::展开](#method-str-unwrap)
[字符串::uuid](#method-str-uuid)
[字符串::uuid7](#method-str-uuid7)
[字符串::字数](#method-str-word-count)
[字符串::wordWrap](#method-str-word-wrap)
[字符串::单词](#method-str-words)
[字符串::换行](#method-str-wrap)
[斯特](#method-str)
[反式](#method-trans)
[反式选择](#method-trans-choice)

</div>

<a name="fluent-strings-method-list"></a>
### 链式字符串操作

<div class="collection-method-list" markdown="1">

[之后](#method-fluent-str-after)
[最后之后](#method-fluent-str-after-last)
[阿帕](#method-fluent-str-apa)
[追加](#method-fluent-str-append)
[ASCII码](#method-fluent-str-ascii)
[基本名称](#method-fluent-str-basename)
[之前](#method-fluent-str-before)
[最后之前](#method-fluent-str-before-last)
[之间](#method-fluent-str-between)
[之间第一](#method-fluent-str-between-first)
[骆驼](#method-fluent-str-camel)
[字符](#method-fluent-str-char-at)
[类基名](#method-fluent-str-class-basename)
[斩首](#method-fluent-str-chop-start)
[斩尾](#method-fluent-str-chop-end)
[包含](#method-fluent-str-contains)
[包含全部](#method-fluent-str-contains-all)
[数过的](#method-fluent-str-counted)
[解密](#method-fluent-str-decrypt)
[去重](#method-fluent-str-deduplicate)
[目录名](#method-fluent-str-dirname)
[不包含](#method-fluent-str-doesnt-contain)
[不结束](#method-fluent-str-doesnt-end-with)
[不开始于](#method-fluent-str-doesnt-start-with)
[加密](#method-fluent-str-encrypt)
[结束于](#method-fluent-str-ends-with)
[正是](#method-fluent-str-exactly)
[摘录](#method-fluent-str-excerpt)
[爆炸](#method-fluent-str-explode)
[完成](#method-fluent-str-finish)
[来自Base64](#method-fluent-str-from-base64)
[哈希](#method-fluent-str-hash)
[标题](#method-fluent-str-headline)
[缩写](#method-fluent-str-initials)
[内联Markdown](#method-fluent-str-inline-markdown)
[是](#method-fluent-str-is)
[是Ascii](#method-fluent-str-is-ascii)
[为空白](#method-fluent-str-is-blank)
[不为空](#method-fluent-str-is-not-blank)
[为空](#method-fluent-str-is-empty)
[不为空](#method-fluent-str-is-not-empty)
[伊森](#method-fluent-str-is-json)
[是Ulid](#method-fluent-str-is-ulid)
[是网址](#method-fluent-str-is-url)
[是Uuid](#method-fluent-str-is-uuid)
[烤肉串](#method-fluent-str-kebab)
[LC第一](#method-fluent-str-lcfirst)
[长度](#method-fluent-str-length)
[限制](#method-fluent-str-limit)
[较低](#method-fluent-str-lower)
[降价](#method-fluent-str-markdown)
[面具](#method-fluent-str-mask)
[比赛](#method-fluent-str-match)
[全部匹配](#method-fluent-str-match-all)
[是否匹配](#method-fluent-str-is-match)
[新线](#method-fluent-str-new-line)
[垫两者](#method-fluent-str-padboth)
[垫左](#method-fluent-str-padleft)
[右键盘](#method-fluent-str-padright)
[管子](#method-fluent-str-pipe)
[复数](#method-fluent-str-plural)
[位置](#method-fluent-str-position)
[前置](#method-fluent-str-prepend)
[删除](#method-fluent-str-remove)
[重复](#method-fluent-str-repeat)
[替换](#method-fluent-str-replace)
[替换数组](#method-fluent-str-replace-array)
[替换第一个](#method-fluent-str-replace-first)
[替换最后一个](#method-fluent-str-replace-last)
[替换匹配项](#method-fluent-str-replace-matches)
[替换开始](#method-fluent-str-replace-start)
[替换结束](#method-fluent-str-replace-end)
[扫描](#method-fluent-str-scan)
[单数](#method-fluent-str-singular)
[蛞蝓](#method-fluent-str-slug)
[蛇](#method-fluent-str-snake)
[分裂](#method-fluent-str-split)
[压扁](#method-fluent-str-squish)
[开始](#method-fluent-str-start)
[开始于](#method-fluent-str-starts-with)
[剥离标签](#method-fluent-str-strip-tags)
[勤奋地](#method-fluent-str-studly)
[子字符串](#method-fluent-str-substr)
[子替换](#method-fluent-str-substrreplace)
[交换](#method-fluent-str-swap)
[采取](#method-fluent-str-take)
[点击](#method-fluent-str-tap)
[测试](#method-fluent-str-test)
[标题](#method-fluent-str-title)
[转Base64](#method-fluent-str-to-base64)
[到HtmlString](#method-fluent-str-to-html-string)
[托里](#method-fluent-str-to-uri)
[音译](#method-fluent-str-transliterate)
[修剪](#method-fluent-str-trim)
[利特里姆](#method-fluent-str-ltrim)
[修剪](#method-fluent-str-rtrim)
[UC第一](#method-fluent-str-ucfirst)
[乌克分裂](#method-fluent-str-ucsplit)
[乌克词](#method-fluent-str-ucwords)
[展开](#method-fluent-str-unwrap)
[上层](#method-fluent-str-upper)
[当](#method-fluent-str-when)
[当包含](#method-fluent-str-when-contains)
[当包含全部时](#method-fluent-str-when-contains-all)
[当不结束时](#method-fluent-str-when-doesnt-end-with)
[何时不开始](#method-fluent-str-when-doesnt-start-with)
[当为空时](#method-fluent-str-when-empty)
[当不为空时](#method-fluent-str-when-not-empty)
[何时开始](#method-fluent-str-when-starts-with)
[当结束时](#method-fluent-str-when-ends-with)
[当恰好](#method-fluent-str-when-exactly)
[当不完全时](#method-fluent-str-when-not-exactly)
[当是](#method-fluent-str-when-is)
[什么时候是Ascii](#method-fluent-str-when-is-ascii)
[当IsUlid时](#method-fluent-str-when-is-ulid)
[当有液体时](#method-fluent-str-when-is-uuid)
[当测试时](#method-fluent-str-when-test)
[字数统计](#method-fluent-str-word-count)
[话](#method-fluent-str-words)
[包裹](#method-fluent-str-wrap)

</div>

<a name="strings"></a>
## 字符串

<a name="method-__"></a>
#### `__()` {.collection-method}

`__`函数使用[语言文件](/docs/{{version}}/localization)翻译给定的翻译字符串或翻译键：

```php
echo __('Welcome to our application');

echo __('messages.welcome');
```

如果指定的翻译字符串或键不存在，`__`函数将返回给定值。因此，使用上面的示例，如果翻译键不存在，`__`函数将返回`messages.welcome`。

<a name="method-class-basename"></a>
#### `class_basename()` {.collection-method}

`class_basename`函数返回给定类的类名，并删除该类的命名空间：

```php
$class = class_basename('Foo\Bar\Baz');

// Baz
```

<a name="method-e"></a>
#### `e()` {.collection-method}

`e`功能运行PHP的`htmlspecialchars`功能，`double_encode`选项默认设置为`true`：

```php
echo e('<html>foo</html>');

// &lt;html&gt;foo&lt;/html&gt;
```

<a name="method-preg-replace-array"></a>
#### `preg_replace_array()` {.collection-method}

`preg_replace_array`函数使用数组顺序替换字符串中的给定模式：

```php
$string = 'The event will take place between :start and :end';

$replaced = preg_replace_array('/:[a-z_]+/', ['8:30', '9:00'], $string);

// The event will take place between 8:30 and 9:00
```

<a name="method-str-after"></a>
#### `Str::after()` {.collection-method}

`Str::after`方法返回字符串中给定值之后的所有内容。如果字符串中不存在该值，则将返回整个字符串：

```php
use Illuminate\Support\Str;

$slice = Str::after('This is my name', 'This is');

// ' my name'
```

<a name="method-str-after-last"></a>
#### `Str::afterLast()` {.collection-method}

`Str::afterLast`方法返回字符串中最后一次出现给定值之后的所有内容。如果字符串中不存在该值，则将返回整个字符串：

```php
use Illuminate\Support\Str;

$slice = Str::afterLast('App\Http\Controllers\Controller', '\\');

// 'Controller'
```

<a name="method-str-apa"></a>
#### `Str::apa()` {.collection-method}

`Str::apa`方法将给定的字符串转换为[预约定价安排指南](https://apastyle.apa.org/style-grammar-guidelines/capitalization/title-case)之后的标题大小写：

```php
use Illuminate\Support\Str;

$title = Str::apa('Creating A Project');

// 'Creating a Project'
```

<a name="method-str-ascii"></a>
#### `Str::ascii()` {.collection-method}

`Str::ascii`方法将尝试将字符串转写为 ASCII 值：

```php
use Illuminate\Support\Str;

$slice = Str::ascii('û');

// 'u'
```

<a name="method-str-before"></a>
#### `Str::before()` {.collection-method}

`Str::before`方法返回字符串中给定值之前的所有内容：

```php
use Illuminate\Support\Str;

$slice = Str::before('This is my name', 'my name');

// 'This is '
```

<a name="method-str-before-last"></a>
#### `Str::beforeLast()` {.collection-method}

`Str::beforeLast`方法返回字符串中给定值最后一次出现之前的所有内容：

```php
use Illuminate\Support\Str;

$slice = Str::beforeLast('This is my name', 'is');

// 'This '
```

<a name="method-str-between"></a>
#### `Str::between()` {.collection-method}

`Str::between`方法返回两个值之间的字符串部分：

```php
use Illuminate\Support\Str;

$slice = Str::between('This is my name', 'This', 'name');

// ' is my '
```

<a name="method-str-between-first"></a>
#### `Str::betweenFirst()` {.collection-method}

`Str::betweenFirst`方法返回两个值之间字符串的最小可能部分：

```php
use Illuminate\Support\Str;

$slice = Str::betweenFirst('[a] bc [d]', '[', ']');

// 'a'
```

<a name="method-camel-case"></a>
#### `Str::camel()` {.collection-method}

`Str::camel`方法将给定的字符串转换为`camelCase`：

```php
use Illuminate\Support\Str;

$converted = Str::camel('foo_bar');

// 'fooBar'
```

<a name="method-char-at"></a>
#### `Str::charAt()` {.collection-method}

`Str::charAt`方法返回指定索引处的字符。如果索引越界，则返回`false`：

```php
use Illuminate\Support\Str;

$character = Str::charAt('This is my name.', 6);

// 's'
```

<a name="method-str-chop-start"></a>
#### `Str::chopStart()` {.collection-method}

仅当给定值出现在字符串开头时，`Str::chopStart`方法才会删除该值的第一次出现：

```php
use Illuminate\Support\Str;

$url = Str::chopStart('https://laravel.com', 'https://');

// 'laravel.com'
```

您还可以传递一个数组作为第二个参数。如果字符串以数组中的任何值开头，则该值将从字符串中删除：

```php
use Illuminate\Support\Str;

$url = Str::chopStart('http://laravel.com', ['https://', 'http://']);

// 'laravel.com'
```

<a name="method-str-chop-end"></a>
#### `Str::chopEnd()` {.collection-method}

仅当给定值出现在字符串末尾时，`Str::chopEnd`方法才会删除最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$url = Str::chopEnd('app/Models/Photograph.php', '.php');

// 'app/Models/Photograph'
```

您还可以传递一个数组作为第二个参数。如果字符串以数组中的任何值结尾，则该值将从字符串中删除：

```php
use Illuminate\Support\Str;

$url = Str::chopEnd('laravel.com/index.php', ['/index.html', '/index.php']);

// 'laravel.com'
```

<a name="method-str-contains"></a>
#### `Str::contains()` {.collection-method}

`Str::contains`方法判断给定字符串是否包含给定值。默认情况下，此方法区分大小写：

```php
use Illuminate\Support\Str;

$contains = Str::contains('This is my name', 'my');

// true
```

您还可以传递一个值数组来确定给定字符串是否包含数组中的任何值：

```php
use Illuminate\Support\Str;

$contains = Str::contains('This is my name', ['my', 'foo']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$contains = Str::contains('This is my name', 'MY', ignoreCase: true);

// true
```

<a name="method-str-contains-all"></a>
#### `Str::containsAll()` {.collection-method}

`Str::containsAll`方法判断给定字符串是否包含给定数组中的所有值：

```php
use Illuminate\Support\Str;

$containsAll = Str::containsAll('This is my name', ['my', 'name']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$containsAll = Str::containsAll('This is my name', ['MY', 'NAME'], ignoreCase: true);

// true
```

<a name="method-str-doesnt-contain"></a>
#### `Str::doesntContain()` {.collection-method}

`Str::doesntContain`方法判断给定字符串是否不包含给定值。默认情况下，此方法区分大小写：

```php
use Illuminate\Support\Str;

$doesntContain = Str::doesntContain('This is name', 'my');

// true
```

您还可以传递一个值数组来确定给定字符串是否不包含数组中的任何值：

```php
use Illuminate\Support\Str;

$doesntContain = Str::doesntContain('This is name', ['my', 'framework']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$doesntContain = Str::doesntContain('This is name', 'MY', ignoreCase: true);

// true
```

<a name="method-deduplicate"></a>
#### `Str::deduplicate()` {.collection-method}

`Str::deduplicate`方法用给定字符串中该字符的单个实例替换该字符的连续实例。默认情况下，该方法会删除重复空格：

```php
use Illuminate\Support\Str;

$result = Str::deduplicate('The   Laravel   Framework');

// The Laravel Framework
```

您可以通过将其作为第二个参数传递给该方法来指定要消除重复的不同字符：

```php
use Illuminate\Support\Str;

$result = Str::deduplicate('The---Laravel---Framework', '-');

// The-Laravel-Framework
```

<a name="method-str-doesnt-end-with"></a>
#### `Str::doesntEndWith()` {.collection-method}

`Str::doesntEndWith`方法判断给定字符串是否不以给定值结尾：

```php
use Illuminate\Support\Str;

$result = Str::doesntEndWith('This is my name', 'dog');

// true
```

您还可以传递一个值数组来确定给定字符串是否不以数组中的任何值结尾：

```php
use Illuminate\Support\Str;

$result = Str::doesntEndWith('This is my name', ['this', 'foo']);

// true

$result = Str::doesntEndWith('This is my name', ['name', 'foo']);

// false
```

<a name="method-str-doesnt-start-with"></a>
#### `Str::doesntStartWith()` {.collection-method}

`Str::doesntStartWith`方法确定给定字符串是否不以给定值开头：

```php
use Illuminate\Support\Str;

$result = Str::doesntStartWith('This is my name', 'That');

// true
```

如果传递可能值的数组，并且字符串不以任何给定值开头，则`doesntStartWith`方法将返回`true`：

```php
$result = Str::doesntStartWith('This is my name', ['What', 'That', 'There']);

// true
```

<a name="method-ends-with"></a>
#### `Str::endsWith()` {.collection-method}

`Str::endsWith`方法判断给定字符串是否以给定值结尾：

```php
use Illuminate\Support\Str;

$result = Str::endsWith('This is my name', 'name');

// true
```

您还可以传递一个值数组来确定给定字符串是否以数组中的任何值结尾：

```php
use Illuminate\Support\Str;

$result = Str::endsWith('This is my name', ['name', 'foo']);

// true

$result = Str::endsWith('This is my name', ['this', 'foo']);

// false
```

<a name="method-excerpt"></a>
#### `Str::excerpt()` {.collection-method}

`Str::excerpt`方法从给定字符串中提取与该字符串中短语的第一个实例匹配的摘录：

```php
use Illuminate\Support\Str;

$excerpt = Str::excerpt('This is my name', 'my', [
    'radius' => 3
]);

// '...is my na...'
```

`radius`选项（默认为`100`）允许您定义截断字符串每一侧应出现的字符数。

此外，您可以使用`omission`选项来定义将在截断字符串前面和后面附加的字符串：

```php
use Illuminate\Support\Str;

$excerpt = Str::excerpt('This is my name', 'name', [
    'radius' => 3,
    'omission' => '(...) '
]);

// '(...) my name'
```

<a name="method-str-finish"></a>
#### `Str::finish()` {.collection-method}

如果给定值尚未以该值结尾，则`Str::finish`方法将给定值的单个实例添加到字符串中：

```php
use Illuminate\Support\Str;

$adjusted = Str::finish('this/string', '/');

// this/string/

$adjusted = Str::finish('this/string/', '/');

// this/string/
```

<a name="method-str-from-base64"></a>
#### `Str::fromBase64()` {.collection-method}

`Str::fromBase64`方法解码给定的Base64字符串：

```php
use Illuminate\Support\Str;

$decoded = Str::fromBase64('TGFyYXZlbA==');

// Laravel
```

<a name="method-str-headline"></a>
#### `Str::headline()` {.collection-method}

`Str::headline`方法会将由大小写、连字符或下划线分隔的字符串转换为空格分隔的字符串，每个单词的第一个字母大写：

```php
use Illuminate\Support\Str;

$headline = Str::headline('steve_jobs');

// Steve Jobs

$headline = Str::headline('EmailNotificationSent');

// Email Notification Sent
```

<a name="method-str-initials"></a>
#### `Str::initials()` {.collection-method}

`Str::initials`方法将返回给定字符串的首字母缩写，可以选择将它们大写：

```php
use Illuminate\Support\Str;

$initials = Str::initials('taylor otwell');

// to

$initials = Str::initials('taylor otwell', capitalize: true);

// TO
```

<a name="method-str-inline-markdown"></a>
#### `Str::inlineMarkdown()` {.collection-method}

`Str::inlineMarkdown`方法使用[通用标志](https://commonmark.thephpleague.com/)将 GitHub 风格的 Markdown 转换为内联 HTML。然而，与`markdown`方法不同的是，它不会将所有生成的 HTML 包装在块级元素中：

```php
use Illuminate\Support\Str;

$html = Str::inlineMarkdown('**Laravel**');

// <strong>Laravel</strong>
```

#### 降价安全

默认情况下，Markdown 支持原始 HTML，这在与原始用户输入一起使用时会暴露跨站点脚本 (XSS) 漏洞。根据[CommonMark 安全文档](https://commonmark.thephpleague.com/security/)，您可以使用`html_input`选项来转义或剥离原始 HTML，并使用`allow_unsafe_links`选项来指定是否允许不安全链接。如果您需要允许一些原始 HTML，您应该通过 HTML Purifier 传递编译后的 Markdown：

```php
use Illuminate\Support\Str;

Str::inlineMarkdown('Inject: <script>alert("Hello XSS!");</script>', [
    'html_input' => 'strip',
    'allow_unsafe_links' => false,
]);

// Inject: alert(&quot;Hello XSS!&quot;);
```

<a name="method-str-is"></a>
#### `Str::is()` {.collection-method}

`Str::is`方法确定给定字符串是否与给定模式匹配。星号可以用作通配符值：

```php
use Illuminate\Support\Str;

$matches = Str::is('foo*', 'foobar');

// true

$matches = Str::is('baz*', 'foobar');

// false
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$matches = Str::is('*.jpg', 'photo.JPG', ignoreCase: true);

// true
```

<a name="method-str-is-ascii"></a>
#### `Str::isAscii()` {.collection-method}

`Str::isAscii`方法判断给定的字符串是否是7位ASCII：

```php
use Illuminate\Support\Str;

$isAscii = Str::isAscii('Taylor');

// true

$isAscii = Str::isAscii('ü');

// false
```

<a name="method-str-is-json"></a>
#### `Str::isJson()` {.collection-method}

`Str::isJson`方法判断给定的字符串是否是有效的JSON：

```php
use Illuminate\Support\Str;

$result = Str::isJson('[1,2,3]');

// true

$result = Str::isJson('{"first": "John", "last": "Doe"}');

// true

$result = Str::isJson('{first: "John", last: "Doe"}');

// false
```

<a name="method-str-is-url"></a>
#### `Str::isUrl()` {.collection-method}

`Str::isUrl`方法判断给定的字符串是否是有效的URL：

```php
use Illuminate\Support\Str;

$isUrl = Str::isUrl('http://example.com');

// true

$isUrl = Str::isUrl('laravel');

// false
```

`isUrl`方法认为多种协议都是有效的。但是，您可以通过将协议提供给`isUrl`方法来指定应被视为有效的协议：

```php
$isUrl = Str::isUrl('http://example.com', ['http', 'https']);
```

<a name="method-str-is-ulid"></a>
#### `Str::isUlid()` {.collection-method}

`Str::isUlid`方法判断给定的字符串是否是有效的ULID：

```php
use Illuminate\Support\Str;

$isUlid = Str::isUlid('01gd6r360bp37zj17nxb55yv40');

// true

$isUlid = Str::isUlid('laravel');

// false
```

<a name="method-str-is-uuid"></a>
#### `Str::isUuid()` {.collection-method}

`Str::isUuid`方法判断给定的字符串是否是有效的UUID：

```php
use Illuminate\Support\Str;

$isUuid = Str::isUuid('a0a2a2d2-0b87-4a18-83f2-2529882be2de');

// true

$isUuid = Str::isUuid('laravel');

// false
```

您还可以验证给定的 UUID 是否与版本（1、3、4、5、6、7 或 8）的 UUID 规范匹配：

```php
use Illuminate\Support\Str;

$isUuid = Str::isUuid('a0a2a2d2-0b87-4a18-83f2-2529882be2de', version: 4);

// true

$isUuid = Str::isUuid('a0a2a2d2-0b87-4a18-83f2-2529882be2de', version: 1);

// false
```

<a name="method-kebab-case"></a>
#### `Str::kebab()` {.collection-method}

`Str::kebab`方法将给定的字符串转换为`kebab-case`：

```php
use Illuminate\Support\Str;

$converted = Str::kebab('fooBar');

// foo-bar
```

<a name="method-str-lcfirst"></a>
#### `Str::lcfirst()` {.collection-method}

`Str::lcfirst`方法返回给定字符串，其中第一个字符小写：

```php
use Illuminate\Support\Str;

$string = Str::lcfirst('Foo Bar');

// foo Bar
```

<a name="method-str-length"></a>
#### `Str::length()` {.collection-method}

`Str::length`方法返回给定字符串的长度：

```php
use Illuminate\Support\Str;

$length = Str::length('Laravel');

// 7
```

<a name="method-str-limit"></a>
#### `Str::limit()` {.collection-method}

`Str::limit`方法将给定的字符串截断为指定的长度：

```php
use Illuminate\Support\Str;

$truncated = Str::limit('The quick brown fox jumps over the lazy dog', 20);

// The quick brown fox...
```

您可以将第三个参数传递给该方法来更改将附加到截断字符串末尾的字符串：

```php
$truncated = Str::limit('The quick brown fox jumps over the lazy dog', 20, ' (...)');

// The quick brown fox (...)
```

如果你想在截断字符串时保留完整的单词，你可以使用`preserveWords`参数。当该参数为`true`时，字符串将被截断到最接近的完整单词边界：

```php
$truncated = Str::limit('The quick brown fox', 12, preserveWords: true);

// The quick...
```

<a name="method-str-lower"></a>
#### `Str::lower()` {.collection-method}

`Str::lower`方法将给定的字符串转换为小写：

```php
use Illuminate\Support\Str;

$converted = Str::lower('LARAVEL');

// laravel
```

<a name="method-str-markdown"></a>
#### `Str::markdown()` {.collection-method}

`Str::markdown`方法使用[通用标志](https://commonmark.thephpleague.com/)将 GitHub 风格的 Markdown 转换为 HTML：

```php
use Illuminate\Support\Str;

$html = Str::markdown('# Laravel');

// <h1>Laravel</h1>

$html = Str::markdown('# Taylor <b>Otwell</b>', [
    'html_input' => 'strip',
]);

// <h1>Taylor Otwell</h1>
```

#### 降价安全

默认情况下，Markdown 支持原始 HTML，这在与原始用户输入一起使用时会暴露跨站点脚本 (XSS) 漏洞。根据[CommonMark 安全文档](https://commonmark.thephpleague.com/security/)，您可以使用`html_input`选项来转义或剥离原始 HTML，并使用`allow_unsafe_links`选项来指定是否允许不安全链接。如果您需要允许一些原始 HTML，您应该通过 HTML Purifier 传递编译后的 Markdown：

```php
use Illuminate\Support\Str;

Str::markdown('Inject: <script>alert("Hello XSS!");</script>', [
    'html_input' => 'strip',
    'allow_unsafe_links' => false,
]);

// <p>Inject: alert(&quot;Hello XSS!&quot;);</p>
```

<a name="method-str-mask"></a>
#### `Str::mask()` {.collection-method}

`Str::mask`方法用重复字符掩盖字符串的一部分，可用于混淆字符串片段，例如电子邮件地址和电话号码：

```php
use Illuminate\Support\Str;

$string = Str::mask('taylor@example.com', '*', 3);

// tay***************
```

如果需要，您可以提供一个负数作为`mask`方法的第三个参数，这将指示该方法在距字符串末尾给定距离处开始屏蔽：

```php
$string = Str::mask('taylor@example.com', '*', -15, 3);

// tay***@example.com
```

<a name="method-str-match"></a>
#### `Str::match()` {.collection-method}

`Str::match`方法将返回字符串中与给定正则表达式模式匹配的部分：

```php
use Illuminate\Support\Str;

$result = Str::match('/bar/', 'foo bar');

// 'bar'

$result = Str::match('/foo (.*)/', 'foo bar');

// 'bar'
```

<a name="method-str-match-all"></a>
#### `Str::matchAll()` {.collection-method}

`Str::matchAll`方法将返回一个集合，其中包含与给定正则表达式模式匹配的字符串部分：

```php
use Illuminate\Support\Str;

$result = Str::matchAll('/bar/', 'bar foo bar');

// collect(['bar', 'bar'])
```

如果在表达式中指定匹配组，Laravel将返回第一个匹配组的匹配项的集合：

```php
use Illuminate\Support\Str;

$result = Str::matchAll('/f(\w*)/', 'bar fun bar fly');

// collect(['un', 'ly']);
```

如果没有找到匹配项，将返回一个空集合。

<a name="method-str-is-match"></a>
#### `Str::isMatch()` {.collection-method}

如果字符串与给定的正则表达式匹配，`Str::isMatch`方法将返回`true`：

```php
use Illuminate\Support\Str;

$result = Str::isMatch('/foo (.*)/', 'foo bar');

// true

$result = Str::isMatch('/foo (.*)/', 'laravel');

// false
```

<a name="method-str-ordered-uuid"></a>
#### `Str::orderedUuid()` {.collection-method}

`Str::orderedUuid`方法生成一个“时间戳优先”的 UUID，可以有效地存储在索引数据库列中。使用此方法生成的每个 UUID 将排序在之前使用该方法生成的 UUID 之后：

```php
use Illuminate\Support\Str;

return (string) Str::orderedUuid();
```

<a name="method-str-padboth"></a>
#### `Str::padBoth()` {.collection-method}

`Str::padBoth`方法包装PHP的`str_pad`函数，用另一个字符串填充字符串的两侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::padBoth('James', 10, '_');

// '__James___'

$padded = Str::padBoth('James', 10);

// '  James   '
```

<a name="method-str-padleft"></a>
#### `Str::padLeft()` {.collection-method}

`Str::padLeft`方法包装PHP的`str_pad`函数，用另一个字符串填充字符串的左侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::padLeft('James', 10, '-=');

// '-=-=-James'

$padded = Str::padLeft('James', 10);

// '     James'
```

<a name="method-str-padright"></a>
#### `Str::padRight()` {.collection-method}

`Str::padRight`方法包装PHP的`str_pad`函数，用另一个字符串填充字符串的右侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::padRight('James', 10, '-');

// 'James-----'

$padded = Str::padRight('James', 10);

// 'James     '
```

<a name="method-str-password"></a>
#### `Str::password()` {.collection-method}

`Str::password`方法可用于生成给定长度的安全、随机密码。密码将由字母、数字和符号的组合组成。默认情况下，密码长度为 32 个字符：

```php
use Illuminate\Support\Str;

$password = Str::password();

// 'EbJo2vE-AS:U,$%_gkrV4n,q~1xy/-_4'

$password = Str::password(12);

// 'qwuar>#V|i]N'
```

<a name="method-str-counted"></a>
#### `Str::counted()` {.collection-method}

`Str::counted`方法根据给定的计数将单数单词字符串转换为其单数或复数形式，并在结果前面加上格式化的计数：

```php
use Illuminate\Support\Str;

$label = Str::counted('order', 1);

// 1 order

$label = Str::counted('order', 1000);

// 1,000 orders
```

<a name="method-str-plural"></a>
#### `Str::plural()` {.collection-method}

`Str::plural`方法将单数字符串转换为其复数形式。该功能支持[Laravel的复数词支持的任何语言](/docs/{{version}}/localization#pluralization-language)：

```php
use Illuminate\Support\Str;

$plural = Str::plural('car');

// cars

$plural = Str::plural('child');

// children
```

您可以提供一个整数作为函数的第二个参数来检索字符串的单数或复数形式：

```php
use Illuminate\Support\Str;

$plural = Str::plural('child', 2);

// children

$singular = Str::plural('child', 1);

// child
```

可以提供`prependCount`参数来为复数字符串添加格式化的`$count`前缀：

```php
use Illuminate\Support\Str;

$label = Str::plural('car', 1000, prependCount: true);

// 1,000 cars
```

<a name="method-str-plural-studly"></a>
#### `Str::pluralStudly()` {.collection-method}

`Str::pluralStudly`方法将大写字母格式的单数字符串转换为其复数形式。该功能支持[Laravel的复数词支持的任何语言](/docs/{{version}}/localization#pluralization-language)：

```php
use Illuminate\Support\Str;

$plural = Str::pluralStudly('VerifiedHuman');

// VerifiedHumans

$plural = Str::pluralStudly('UserFeedback');

// UserFeedback
```

您可以提供一个整数作为函数的第二个参数来检索字符串的单数或复数形式：

```php
use Illuminate\Support\Str;

$plural = Str::pluralStudly('VerifiedHuman', 2);

// VerifiedHumans

$singular = Str::pluralStudly('VerifiedHuman', 1);

// VerifiedHuman
```

<a name="method-str-position"></a>
#### `Str::position()` {.collection-method}

`Str::position`方法返回字符串中子字符串第一次出现的位置。如果给定字符串中不存在子字符串，则返回`false`：

```php
use Illuminate\Support\Str;

$position = Str::position('Hello, World!', 'Hello');

// 0

$position = Str::position('Hello, World!', 'W');

// 7
```

<a name="method-str-random"></a>
#### `Str::random()` {.collection-method}

`Str::random`方法生成指定长度的随机字符串。该函数使用PHP的`random_bytes`函数：

```php
use Illuminate\Support\Str;

$random = Str::random(40);
```

在测试过程中，“模拟”`Str::random`方法返回的值可能很有用。为此，您可以使用`createRandomStringsUsing`方法：

```php
Str::createRandomStringsUsing(function () {
    return 'fake-random-string';
});
```

为了让`random`方法返回正常生成随机字符串，可以调用`createRandomStringsNormally`方法：

```php
Str::createRandomStringsNormally();
```

<a name="method-str-remove"></a>
#### `Str::remove()` {.collection-method}

`Str::remove`方法从字符串中删除给定的值或值数组：

```php
use Illuminate\Support\Str;

$string = 'Peter Piper picked a peck of pickled peppers.';

$removed = Str::remove('e', $string);

// Ptr Pipr pickd a pck of pickld ppprs.
```

您还可以将`false`作为第三个参数传递给`remove`方法，以在删除字符串时忽略大小写。

<a name="method-str-repeat"></a>
#### `Str::repeat()` {.collection-method}

`Str::repeat`方法重复给定的字符串：

```php
use Illuminate\Support\Str;

$string = 'a';

$repeat = Str::repeat($string, 5);

// aaaaa
```

<a name="method-str-replace"></a>
#### `Str::replace()` {.collection-method}

`Str::replace`方法替换字符串内给定的字符串：

```php
use Illuminate\Support\Str;

$string = 'Laravel 11.x';

$replaced = Str::replace('11.x', '12.x', $string);

// Laravel 12.x
```

`replace`方法还接受`caseSensitive`参数。默认情况下，`replace`方法区分大小写：

```php
$replaced = Str::replace(
    'php',
    'Laravel',
    'PHP Framework for Web Artisans',
    caseSensitive: false
);

// Laravel Framework for Web Artisans
```

<a name="method-str-replace-array"></a>
#### `Str::replaceArray()` {.collection-method}

`Str::replaceArray`方法使用数组依次替换字符串中的给定值：

```php
use Illuminate\Support\Str;

$string = 'The event will take place between ? and ?';

$replaced = Str::replaceArray('?', ['8:30', '9:00'], $string);

// The event will take place between 8:30 and 9:00
```

<a name="method-str-replace-first"></a>
#### `Str::replaceFirst()` {.collection-method}

`Str::replaceFirst`方法替换字符串中第一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceFirst('the', 'a', 'the quick brown fox jumps over the lazy dog');

// a quick brown fox jumps over the lazy dog
```

<a name="method-str-replace-last"></a>
#### `Str::replaceLast()` {.collection-method}

`Str::replaceLast`方法替换字符串中最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceLast('the', 'a', 'the quick brown fox jumps over the lazy dog');

// the quick brown fox jumps over a lazy dog
```

<a name="method-str-replace-matches"></a>
#### `Str::replaceMatches()` {.collection-method}

`Str::replaceMatches`方法用给定的替换字符串替换与模式匹配的字符串的所有部分：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceMatches(
    pattern: '/[^A-Za-z0-9]++/',
    replace: '',
    subject: '(+1) 501-555-1000'
);

// '15015551000'
```

`replaceMatches`方法还接受一个闭包，该闭包将被与给定模式匹配的字符串的每个部分调用，允许您在闭包内执行替换逻辑并返回替换的值：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceMatches('/\d/', function (array $matches) {
    return '['.$matches[0].']';
}, '123');

// '[1][2][3]'
```

<a name="method-str-replace-start"></a>
#### `Str::replaceStart()` {.collection-method}

仅当给定值出现在字符串开头时，`Str::replaceStart`方法才会替换第一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceStart('Hello', 'Laravel', 'Hello World');

// Laravel World

$replaced = Str::replaceStart('World', 'Laravel', 'Hello World');

// Hello World
```

<a name="method-str-replace-end"></a>
#### `Str::replaceEnd()` {.collection-method}

仅当给定值出现在字符串末尾时，`Str::replaceEnd`方法才会替换最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::replaceEnd('World', 'Laravel', 'Hello World');

// Hello Laravel

$replaced = Str::replaceEnd('Hello', 'Laravel', 'Hello World');

// Hello World
```

<a name="method-str-reverse"></a>
#### `Str::reverse()` {.collection-method}

`Str::reverse`方法反转给定的字符串：

```php
use Illuminate\Support\Str;

$reversed = Str::reverse('Hello World');

// dlroW olleH
```

<a name="method-str-singular"></a>
#### `Str::singular()` {.collection-method}

`Str::singular`方法将字符串转换为其单数形式。该功能支持[Laravel的复数词支持的任何语言](/docs/{{version}}/localization#pluralization-language)：

```php
use Illuminate\Support\Str;

$singular = Str::singular('cars');

// car

$singular = Str::singular('children');

// child
```

<a name="method-str-slug"></a>
#### `Str::slug()` {.collection-method}

`Str::slug`方法从给定的字符串生成一个 URL 友好的“slug”：

```php
use Illuminate\Support\Str;

$slug = Str::slug('Laravel 5 Framework', '-');

// laravel-5-framework
```

<a name="method-snake-case"></a>
#### `Str::snake()` {.collection-method}

`Str::snake`方法将给定的字符串转换为`snake_case`：

```php
use Illuminate\Support\Str;

$converted = Str::snake('fooBar');

// foo_bar

$converted = Str::snake('fooBar', '-');

// foo-bar
```

<a name="method-str-squish"></a>
#### `Str::squish()` {.collection-method}

`Str::squish`方法删除字符串中所有无关的空格，包括单词之间的无关空格：

```php
use Illuminate\Support\Str;

$string = Str::squish('    laravel    framework    ');

// laravel framework
```

<a name="method-str-start"></a>
#### `Str::start()` {.collection-method}

如果给定值尚未以该值开头，则`Str::start`方法将给定值的单个实例添加到字符串中：

```php
use Illuminate\Support\Str;

$adjusted = Str::start('this/string', '/');

// /this/string

$adjusted = Str::start('/this/string', '/');

// /this/string
```

<a name="method-starts-with"></a>
#### `Str::startsWith()` {.collection-method}

`Str::startsWith`方法判断给定字符串是否以给定值开头：

```php
use Illuminate\Support\Str;

$result = Str::startsWith('This is my name', 'This');

// true
```

如果传递可能值的数组，并且字符串以任何给定值开头，则`startsWith`方法将返回`true`：

```php
$result = Str::startsWith('This is my name', ['This', 'That', 'There']);

// true
```

<a name="method-studly-case"></a>
#### `Str::studly()` {.collection-method}

`Str::studly`方法将给定的字符串转换为`StudlyCase`：

```php
use Illuminate\Support\Str;

$converted = Str::studly('foo_bar');

// FooBar
```

<a name="method-str-substr"></a>
#### `Str::substr()` {.collection-method}

`Str::substr`方法返回由 start 和 length 参数指定的字符串部分：

```php
use Illuminate\Support\Str;

$converted = Str::substr('The Laravel Framework', 4, 7);

// Laravel
```

<a name="method-str-substrcount"></a>
#### `Str::substrCount()` {.collection-method}

`Str::substrCount`方法返回给定值在给定字符串中出现的次数：

```php
use Illuminate\Support\Str;

$count = Str::substrCount('If you like ice cream, you will like snow cones.', 'like');

// 2
```

<a name="method-str-substrreplace"></a>
#### `Str::substrReplace()` {.collection-method}

`Str::substrReplace`方法替换字符串的一部分中的文本，从第三个参数指定的位置开始，替换第四个参数指定的字符数。将`0`传递给该方法的第四个参数将在指定位置插入字符串，而不替换字符串中的任何现有字符：

```php
use Illuminate\Support\Str;

$result = Str::substrReplace('1300', ':', 2);
// 13:

$result = Str::substrReplace('1300', ':', 2, 0);
// 13:00
```

<a name="method-str-swap"></a>
#### `Str::swap()` {.collection-method}

`Str::swap`方法使用PHP的`strtr`函数替换给定字符串中的多个值：

```php
use Illuminate\Support\Str;

$string = Str::swap([
    'Tacos' => 'Burritos',
    'great' => 'fantastic',
], 'Tacos are great!');

// Burritos are fantastic!
```

<a name="method-take"></a>
#### `Str::take()` {.collection-method}

`Str::take`方法返回从字符串开头算起指定数量的字符：

```php
use Illuminate\Support\Str;

$taken = Str::take('Build something amazing!', 5);

// Build
```

<a name="method-title-case"></a>
#### `Str::title()` {.collection-method}

`Str::title`方法将给定的字符串转换为`Title Case`：

```php
use Illuminate\Support\Str;

$converted = Str::title('a nice title uses the correct case');

// A Nice Title Uses The Correct Case
```

<a name="method-str-to-base64"></a>
#### `Str::toBase64()` {.collection-method}

`Str::toBase64`方法将给定的字符串转换为Base64：

```php
use Illuminate\Support\Str;

$base64 = Str::toBase64('Laravel');

// TGFyYXZlbA==
```

<a name="method-str-transliterate"></a>
#### `Str::transliterate()` {.collection-method}

`Str::transliterate`方法将尝试将给定字符串转换为其最接近的 ASCII 表示形式：

```php
use Illuminate\Support\Str;

$email = Str::transliterate('ⓣⓔⓢⓣ@ⓛⓐⓡⓐⓥⓔⓛ.ⓒⓞⓜ');

// 'test@laravel.com'
```

<a name="method-str-trim"></a>
#### `Str::trim()` {.collection-method}

`Str::trim`方法从给定字符串的开头和结尾去除空格（或其他字符）。与PHP的原生`trim`函数不同，`Str::trim`方法还删除了unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::trim(' foo bar ');

// 'foo bar'
```

<a name="method-str-ltrim"></a>
#### `Str::ltrim()` {.collection-method}

`Str::ltrim`方法从给定字符串的开头去除空格（或其他字符）。与PHP的原生`ltrim`函数不同，`Str::ltrim`方法还删除了unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::ltrim('  foo bar  ');

// 'foo bar  '
```

<a name="method-str-rtrim"></a>
#### `Str::rtrim()` {.collection-method}

`Str::rtrim`方法从给定字符串的末尾去除空格（或其他字符）。与PHP的原生`rtrim`函数不同，`Str::rtrim`方法还删除了unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::rtrim('  foo bar  ');

// '  foo bar'
```

<a name="method-str-ucfirst"></a>
#### `Str::ucfirst()` {.collection-method}

`Str::ucfirst`方法返回给定字符串，第一个字符大写：

```php
use Illuminate\Support\Str;

$string = Str::ucfirst('foo bar');

// Foo bar
```

<a name="method-str-ucsplit"></a>
#### `Str::ucsplit()` {.collection-method}

`Str::ucsplit`方法将给定的字符串按大写字符拆分为数组：

```php
use Illuminate\Support\Str;

$segments = Str::ucsplit('FooBar');

// [0 => 'Foo', 1 => 'Bar']
```

<a name="method-str-ucwords"></a>
#### `Str::ucwords()` {.collection-method}

`Str::ucwords`方法将给定字符串中每个单词的第一个字符转换为大写：

```php
use Illuminate\Support\Str;

$string = Str::ucwords('laravel framework');

// Laravel Framework
```

<a name="method-str-upper"></a>
#### `Str::upper()` {.collection-method}

`Str::upper`方法将给定的字符串转换为大写：

```php
use Illuminate\Support\Str;

$string = Str::upper('laravel');

// LARAVEL
```

<a name="method-str-ulid"></a>
#### `Str::ulid()` {.collection-method}

`Str::ulid`方法生成一个ULID，它是一个紧凑的、按时间排序的唯一标识符：

```php
use Illuminate\Support\Str;

return (string) Str::ulid();

// 01gd6r360bp37zj17nxb55yv40
```

如果您想检索代表给定 ULID 创建日期和时间的`Illuminate\Support\Carbon`日期实例，您可以使用Laravel的Carbon集成提供的`createFromId`方法：

```php
use Illuminate\Support\Carbon;
use Illuminate\Support\Str;

$date = Carbon::createFromId((string) Str::ulid());
```

在测试过程中，“模拟”`Str::ulid`方法返回的值可能很有用。为此，您可以使用`createUlidsUsing`方法：

```php
use Symfony\Component\Uid\Ulid;

Str::createUlidsUsing(function () {
    return new Ulid('01HRDBNHHCKNW2AK4Z29SN82T9');
});
```

为了让`ulid`方法返回正常生成ULID，可以调用`createUlidsNormally`方法：

```php
Str::createUlidsNormally();
```

<a name="method-str-unwrap"></a>
#### `Str::unwrap()` {.collection-method}

`Str::unwrap`方法从给定字符串的开头和结尾删除指定的字符串：

```php
use Illuminate\Support\Str;

Str::unwrap('-Laravel-', '-');

// Laravel

Str::unwrap('{framework: "Laravel"}', '{', '}');

// framework: "Laravel"
```

<a name="method-str-uuid"></a>
#### `Str::uuid()` {.collection-method}

`Str::uuid`方法生成UUID（版本4）：

```php
use Illuminate\Support\Str;

return (string) Str::uuid();
```

在测试过程中，“模拟”`Str::uuid`方法返回的值可能很有用。为此，您可以使用`createUuidsUsing`方法：

```php
use Ramsey\Uuid\Uuid;

Str::createUuidsUsing(function () {
    return Uuid::fromString('eadbfeac-5258-45c2-bab7-ccb9b5ef74f9');
});
```

为了让`uuid`方法返回正常生成UUID，可以调用`createUuidsNormally`方法：

```php
Str::createUuidsNormally();
```

<a name="method-str-uuid7"></a>
#### `Str::uuid7()` {.collection-method}

`Str::uuid7`方法生成UUID（版本7）：

```php
use Illuminate\Support\Str;

return (string) Str::uuid7();
```

可以将`DateTimeInterface`作为可选参数传递，该参数将用于生成有序的 UUID：

```php
return (string) Str::uuid7(time: now());
```

<a name="method-str-word-count"></a>
#### `Str::wordCount()` {.collection-method}

`Str::wordCount`方法返回字符串包含的单词数：

```php
use Illuminate\Support\Str;

Str::wordCount('Hello, world!'); // 2
```

<a name="method-str-word-wrap"></a>
#### `Str::wordWrap()` {.collection-method}

`Str::wordWrap`方法将字符串换行为给定数量的字符：

```php
use Illuminate\Support\Str;

$text = "The quick brown fox jumped over the lazy dog.";

Str::wordWrap($text, characters: 20, break: "<br />\n");

/*
The quick brown fox<br />
jumped over the lazy<br />
dog.
*/
```

<a name="method-str-words"></a>
#### `Str::words()` {.collection-method}

`Str::words`方法限制字符串中的单词数。可以通过其第三个参数将附加字符串传递给此方法，以指定应将哪个字符串附加到截断字符串的末尾：

```php
use Illuminate\Support\Str;

return Str::words('Perfectly balanced, as all things should be.', 3, ' >>>');

// Perfectly balanced, as >>>
```

<a name="method-str-wrap"></a>
#### `Str::wrap()` {.collection-method}

`Str::wrap`方法用一个附加字符串或一对字符串包装给定的字符串：

```php
use Illuminate\Support\Str;

Str::wrap('Laravel', '"');

// "Laravel"

Str::wrap('is', before: 'This ', after: ' Laravel!');

// This is Laravel!
```

<a name="method-str"></a>
#### `str()` {.collection-method}

`str`函数返回给定字符串的新`Illuminate\Support\Stringable`实例。该功能相当于`Str::of`方法：

```php
$string = str('Taylor')->append(' Otwell');

// 'Taylor Otwell'
```

如果`str`函数没有提供任何参数，则该函数返回一个代理方法调用的对象`Illuminate\Support\Str`：

```php
$snake = str()->snake('FooBar');

// 'foo_bar'
```

<a name="method-trans"></a>
#### `trans()` {.collection-method}

`trans`功能使用您的[语言文件](/docs/{{version}}/localization)翻译给定的翻译键：

```php
echo trans('messages.welcome');
```

如果指定的翻译键不存在，`trans`函数将返回给定的键。因此，使用上面的示例，如果翻译键不存在，`trans`函数将返回`messages.welcome`。

<a name="method-trans-choice"></a>
#### `trans_choice()` {.collection-method}

`trans_choice`函数将给定的翻译键进行变形翻译：

```php
echo trans_choice('messages.notifications', $unreadCount);
```

如果指定的翻译键不存在，`trans_choice`函数将返回给定的键。因此，使用上面的示例，如果翻译键不存在，`trans_choice`函数将返回`messages.notifications`。

<a name="fluent-strings"></a>
## 链式字符串操作

Fluent 字符串提供了更流畅、面向对象的接口来处理字符串值，允许您使用比传统字符串操作更可读的语法将多个字符串操作链接在一起。

<a name="method-fluent-str-after"></a>
#### `after` {.collection-method}

`after`方法返回字符串中给定值之后的所有内容。如果字符串中不存在该值，则将返回整个字符串：

```php
use Illuminate\Support\Str;

$slice = Str::of('This is my name')->after('This is');

// ' my name'
```

<a name="method-fluent-str-after-last"></a>
#### `afterLast` {.collection-method}

`afterLast`方法返回字符串中最后一次出现给定值之后的所有内容。如果字符串中不存在该值，则将返回整个字符串：

```php
use Illuminate\Support\Str;

$slice = Str::of('App\Http\Controllers\Controller')->afterLast('\\');

// 'Controller'
```

<a name="method-fluent-str-apa"></a>
#### `apa` {.collection-method}

`apa`方法将给定的字符串转换为[预约定价安排指南](https://apastyle.apa.org/style-grammar-guidelines/capitalization/title-case)之后的标题大小写：

```php
use Illuminate\Support\Str;

$converted = Str::of('a nice title uses the correct case')->apa();

// A Nice Title Uses the Correct Case
```

<a name="method-fluent-str-append"></a>
#### `append` {.collection-method}

`append`方法将给定值附加到字符串中：

```php
use Illuminate\Support\Str;

$string = Str::of('Taylor')->append(' Otwell');

// 'Taylor Otwell'
```

<a name="method-fluent-str-ascii"></a>
#### `ascii` {.collection-method}

`ascii`方法将尝试将字符串转写为 ASCII 值：

```php
use Illuminate\Support\Str;

$string = Str::of('ü')->ascii();

// 'u'
```

<a name="method-fluent-str-basename"></a>
#### `basename` {.collection-method}

`basename`方法将返回给定字符串的尾随名称部分：

```php
use Illuminate\Support\Str;

$string = Str::of('/foo/bar/baz')->basename();

// 'baz'
```

如果需要，您可以提供一个将从尾随组件中删除的“扩展”：

```php
use Illuminate\Support\Str;

$string = Str::of('/foo/bar/baz.jpg')->basename('.jpg');

// 'baz'
```

<a name="method-fluent-str-before"></a>
#### `before` {.collection-method}

`before`方法返回字符串中给定值之前的所有内容：

```php
use Illuminate\Support\Str;

$slice = Str::of('This is my name')->before('my name');

// 'This is '
```

<a name="method-fluent-str-before-last"></a>
#### `beforeLast` {.collection-method}

`beforeLast`方法返回字符串中给定值最后一次出现之前的所有内容：

```php
use Illuminate\Support\Str;

$slice = Str::of('This is my name')->beforeLast('is');

// 'This '
```

<a name="method-fluent-str-between"></a>
#### `between` {.collection-method}

`between`方法返回两个值之间的字符串部分：

```php
use Illuminate\Support\Str;

$converted = Str::of('This is my name')->between('This', 'name');

// ' is my '
```

<a name="method-fluent-str-between-first"></a>
#### `betweenFirst` {.collection-method}

`betweenFirst`方法返回两个值之间字符串的最小可能部分：

```php
use Illuminate\Support\Str;

$converted = Str::of('[a] bc [d]')->betweenFirst('[', ']');

// 'a'
```

<a name="method-fluent-str-camel"></a>
#### `camel` {.collection-method}

`camel`方法将给定的字符串转换为`camelCase`：

```php
use Illuminate\Support\Str;

$converted = Str::of('foo_bar')->camel();

// 'fooBar'
```

<a name="method-fluent-str-char-at"></a>
#### `charAt` {.collection-method}

`charAt`方法返回指定索引处的字符。如果索引越界，则返回`false`：

```php
use Illuminate\Support\Str;

$character = Str::of('This is my name.')->charAt(6);

// 's'
```

<a name="method-fluent-str-class-basename"></a>
#### `classBasename` {.collection-method}

`classBasename`方法返回给定类的类名，并删除该类的命名空间：

```php
use Illuminate\Support\Str;

$class = Str::of('Foo\Bar\Baz')->classBasename();

// 'Baz'
```

<a name="method-fluent-str-chop-start"></a>
#### `chopStart` {.collection-method}

仅当给定值出现在字符串开头时，`chopStart`方法才会删除该值的第一次出现：

```php
use Illuminate\Support\Str;

$url = Str::of('https://laravel.com')->chopStart('https://');

// 'laravel.com'
```

您还可以传递一个数组。如果字符串以数组中的任何值开头，则该值将从字符串中删除：

```php
use Illuminate\Support\Str;

$url = Str::of('http://laravel.com')->chopStart(['https://', 'http://']);

// 'laravel.com'
```

<a name="method-fluent-str-chop-end"></a>
#### `chopEnd` {.collection-method}

仅当给定值出现在字符串末尾时，`chopEnd`方法才会删除最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$url = Str::of('https://laravel.com')->chopEnd('.com');

// 'https://laravel'
```

您还可以传递一个数组。如果字符串以数组中的任何值结尾，则该值将从字符串中删除：

```php
use Illuminate\Support\Str;

$url = Str::of('http://laravel.com')->chopEnd(['.com', '.io']);

// 'http://laravel'
```

<a name="method-fluent-str-contains"></a>
#### `contains` {.collection-method}

`contains`方法判断给定字符串是否包含给定值。默认情况下，此方法区分大小写：

```php
use Illuminate\Support\Str;

$contains = Str::of('This is my name')->contains('my');

// true
```

您还可以传递一个值数组来确定给定字符串是否包含数组中的任何值：

```php
use Illuminate\Support\Str;

$contains = Str::of('This is my name')->contains(['my', 'foo']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$contains = Str::of('This is my name')->contains('MY', ignoreCase: true);

// true
```

<a name="method-fluent-str-contains-all"></a>
#### `containsAll` {.collection-method}

`containsAll`方法判断给定字符串是否包含给定数组中的所有值：

```php
use Illuminate\Support\Str;

$containsAll = Str::of('This is my name')->containsAll(['my', 'name']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$containsAll = Str::of('This is my name')->containsAll(['MY', 'NAME'], ignoreCase: true);

// true
```

<a name="method-fluent-str-decrypt"></a>
#### `decrypt` {.collection-method}

`decrypt`方法[解密](/docs/{{version}}/encryption)加密字符串：

```php
use Illuminate\Support\Str;

$decrypted = $encrypted->decrypt();

// 'secret'
```

`decrypt`的倒数见[加密](#method-fluent-str-encrypt)方法。

<a name="method-fluent-str-deduplicate"></a>
#### `deduplicate` {.collection-method}

`deduplicate`方法用给定字符串中该字符的单个实例替换该字符的连续实例。默认情况下，该方法会删除重复空格：

```php
use Illuminate\Support\Str;

$result = Str::of('The   Laravel   Framework')->deduplicate();

// The Laravel Framework
```

您可以通过将其作为该方法的第一个参数传递来指定要消除重复的不同字符：

```php
use Illuminate\Support\Str;

$result = Str::of('The---Laravel---Framework')->deduplicate('-');

// The-Laravel-Framework
```

<a name="method-fluent-str-dirname"></a>
#### `dirname` {.collection-method}

`dirname`方法返回给定字符串的父目录部分：

```php
use Illuminate\Support\Str;

$string = Str::of('/foo/bar/baz')->dirname();

// '/foo/bar'
```

如有必要，您可以指定要从字符串中删除的目录级别：

```php
use Illuminate\Support\Str;

$string = Str::of('/foo/bar/baz')->dirname(2);

// '/foo'
```

<a name="method-fluent-str-doesnt-contain"></a>
#### `doesntContain()` {.collection-method}

`doesntContain`方法判断给定字符串是否不包含给定值。该方法是[包含](#method-fluent-str-contains)方法的逆过程。默认情况下，此方法区分大小写：

```php
use Illuminate\Support\Str;

$doesntContain = Str::of('This is name')->doesntContain('my');

// true
```

您还可以传递一个值数组来确定给定字符串是否不包含数组中的任何值：

```php
use Illuminate\Support\Str;

$doesntContain = Str::of('This is name')->doesntContain(['my', 'framework']);

// true
```

您可以通过将`ignoreCase`参数设置为`true`来禁用区分大小写：

```php
use Illuminate\Support\Str;

$doesntContain = Str::of('This is my name')->doesntContain('MY', ignoreCase: true);

// false
```

<a name="method-fluent-str-doesnt-end-with"></a>
#### `doesntEndWith` {.collection-method}

`doesntEndWith`方法判断给定字符串是否不以给定值结尾：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->doesntEndWith('dog');

// true
```

您还可以传递一个值数组来确定给定字符串是否不以数组中的任何值结尾：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->doesntEndWith(['this', 'foo']);

// true

$result = Str::of('This is my name')->doesntEndWith(['name', 'foo']);

// false
```

<a name="method-fluent-str-doesnt-start-with"></a>
#### `doesntStartWith` {.collection-method}

`doesntStartWith`方法确定给定字符串是否不以给定值开头：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->doesntStartWith('That');

// true
```

您还可以传递一个值数组来确定给定字符串是否不以数组中的任何值开头：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->doesntStartWith(['What', 'That', 'There']);

// true
```

<a name="method-fluent-str-encrypt"></a>
#### `encrypt` {.collection-method}

`encrypt`方法[加密](/docs/{{version}}/encryption)字符串：

```php
use Illuminate\Support\Str;

$encrypted = Str::of('secret')->encrypt();
```

`encrypt`的倒数见[解密](#method-fluent-str-decrypt)方法。

<a name="method-fluent-str-ends-with"></a>
#### `endsWith` {.collection-method}

`endsWith`方法判断给定字符串是否以给定值结尾：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->endsWith('name');

// true
```

您还可以传递一个值数组来确定给定字符串是否以数组中的任何值结尾：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->endsWith(['name', 'foo']);

// true

$result = Str::of('This is my name')->endsWith(['this', 'foo']);

// false
```

<a name="method-fluent-str-exactly"></a>
#### `exactly` {.collection-method}

`exactly`方法判断给定字符串是否与另一个字符串完全匹配：

```php
use Illuminate\Support\Str;

$result = Str::of('Laravel')->exactly('Laravel');

// true
```

<a name="method-fluent-str-excerpt"></a>
#### `excerpt` {.collection-method}

`excerpt`方法从字符串中提取与该字符串中短语的第一个实例匹配的摘录：

```php
use Illuminate\Support\Str;

$excerpt = Str::of('This is my name')->excerpt('my', [
    'radius' => 3
]);

// '...is my na...'
```

`radius`选项（默认为`100`）允许您定义截断字符串每一侧应出现的字符数。

此外，您可以使用`omission`选项来更改将被截断的字符串前置和附加的字符串：

```php
use Illuminate\Support\Str;

$excerpt = Str::of('This is my name')->excerpt('name', [
    'radius' => 3,
    'omission' => '(...) '
]);

// '(...) my name'
```

<a name="method-fluent-str-explode"></a>
#### `explode` {.collection-method}

`explode`方法按照给定的分隔符分割字符串，并返回包含分割字符串的每个部分的集合：

```php
use Illuminate\Support\Str;

$collection = Str::of('foo bar baz')->explode(' ');

// collect(['foo', 'bar', 'baz'])
```

<a name="method-fluent-str-finish"></a>
#### `finish` {.collection-method}

如果给定值尚未以该值结尾，则`finish`方法将给定值的单个实例添加到字符串中：

```php
use Illuminate\Support\Str;

$adjusted = Str::of('this/string')->finish('/');

// this/string/

$adjusted = Str::of('this/string/')->finish('/');

// this/string/
```

<a name="method-fluent-str-from-base64"></a>
#### `fromBase64` {.collection-method}

`fromBase64`方法解码给定的Base64字符串：

```php
use Illuminate\Support\Str;

$decoded = Str::of('TGFyYXZlbA==')->fromBase64();

// Laravel
```

<a name="method-fluent-str-hash"></a>
#### `hash` {.collection-method}

`hash`方法使用给定的[算法](https://www.php.net/manual/en/function.hash-algos.php)对字符串进行哈希处理：

```php
use Illuminate\Support\Str;

$hashed = Str::of('secret')->hash(algorithm: 'sha256');

// '2bb80d537b1da3e38bd30361aa855686bde0eacd7162fef6a25fe97bf527a25b'
```

<a name="method-fluent-str-headline"></a>
#### `headline` {.collection-method}

`headline`方法会将由大小写、连字符或下划线分隔的字符串转换为空格分隔的字符串，每个单词的第一个字母大写：

```php
use Illuminate\Support\Str;

$headline = Str::of('taylor_otwell')->headline();

// Taylor Otwell

$headline = Str::of('EmailNotificationSent')->headline();

// Email Notification Sent
```

<a name="method-fluent-str-initials"></a>
#### `initials` {.collection-method}

`initials`方法会将字符串转换为其首字母：

```php
use Illuminate\Support\Str;

$initials = Str::of('Taylor Otwell')->initials()->upper();

// TO
```

<a name="method-fluent-str-inline-markdown"></a>
#### `inlineMarkdown` {.collection-method}

`inlineMarkdown`方法使用[通用标志](https://commonmark.thephpleague.com/)将 GitHub 风格的 Markdown 转换为内联 HTML。然而，与`markdown`方法不同的是，它不会将所有生成的 HTML 包装在块级元素中：

```php
use Illuminate\Support\Str;

$html = Str::of('**Laravel**')->inlineMarkdown();

// <strong>Laravel</strong>
```

#### 降价安全

默认情况下，Markdown 支持原始 HTML，这在与原始用户输入一起使用时会暴露跨站点脚本 (XSS) 漏洞。根据[CommonMark 安全文档](https://commonmark.thephpleague.com/security/)，您可以使用`html_input`选项来转义或剥离原始 HTML，并使用`allow_unsafe_links`选项来指定是否允许不安全链接。如果您需要允许一些原始 HTML，您应该通过 HTML Purifier 传递编译后的 Markdown：

```php
use Illuminate\Support\Str;

Str::of('Inject: <script>alert("Hello XSS!");</script>')->inlineMarkdown([
    'html_input' => 'strip',
    'allow_unsafe_links' => false,
]);

// Inject: alert(&quot;Hello XSS!&quot;);
```

<a name="method-fluent-str-is"></a>
#### `is` {.collection-method}

`is`方法确定给定字符串是否与给定模式匹配。星号可以用作通配符值

```php
use Illuminate\Support\Str;

$matches = Str::of('foobar')->is('foo*');

// true

$matches = Str::of('foobar')->is('baz*');

// false
```

<a name="method-fluent-str-is-ascii"></a>
#### `isAscii` {.collection-method}

`isAscii`方法判断给定字符串是否为 ASCII 字符串：

```php
use Illuminate\Support\Str;

$result = Str::of('Taylor')->isAscii();

// true

$result = Str::of('ü')->isAscii();

// false
```

<a name="method-fluent-str-is-blank"></a>
#### `isBlank` {.collection-method}

`isBlank`方法判断给定的字符串是否为空。如果字符串为空或仅包含空格，则该字符串被视为空白：

```php
use Illuminate\Support\Str;

$result = Str::of('   ')->isBlank();

// true

$result = Str::of('<p> </p>')->stripTags()->isBlank();

// true

$result = Str::of('0')->isBlank();

// false
```

<a name="method-fluent-str-is-not-blank"></a>
#### `isNotBlank` {.collection-method}

`isNotBlank`方法判断给定的字符串是否不为空：

```php
use Illuminate\Support\Str;

$result = Str::of('   ')->isNotBlank();

// false

$result = Str::of('Laravel')->isNotBlank();

// true
```

<a name="method-fluent-str-is-empty"></a>
#### `isEmpty` {.collection-method}

`isEmpty`方法判断给定字符串是否为空：

```php
use Illuminate\Support\Str;

$result = Str::of('  ')->trim()->isEmpty();

// true

$result = Str::of('Laravel')->trim()->isEmpty();

// false
```

<a name="method-fluent-str-is-not-empty"></a>
#### `isNotEmpty` {.collection-method}

`isNotEmpty`方法判断给定的字符串是否不为空：

```php
use Illuminate\Support\Str;

$result = Str::of('  ')->trim()->isNotEmpty();

// false

$result = Str::of('Laravel')->trim()->isNotEmpty();

// true
```

<a name="method-fluent-str-is-json"></a>
#### `isJson` {.collection-method}

`isJson`方法判断给定的字符串是否是有效的JSON：

```php
use Illuminate\Support\Str;

$result = Str::of('[1,2,3]')->isJson();

// true

$result = Str::of('{"first": "John", "last": "Doe"}')->isJson();

// true

$result = Str::of('{first: "John", last: "Doe"}')->isJson();

// false
```

<a name="method-fluent-str-is-ulid"></a>
#### `isUlid` {.collection-method}

`isUlid`方法判断给定字符串是否为ULID：

```php
use Illuminate\Support\Str;

$result = Str::of('01gd6r360bp37zj17nxb55yv40')->isUlid();

// true

$result = Str::of('Taylor')->isUlid();

// false
```

<a name="method-fluent-str-is-url"></a>
#### `isUrl` {.collection-method}

`isUrl`方法判断给定的字符串是否为URL：

```php
use Illuminate\Support\Str;

$result = Str::of('http://example.com')->isUrl();

// true

$result = Str::of('Taylor')->isUrl();

// false
```

`isUrl`方法认为多种协议都是有效的。但是，您可以通过将协议提供给`isUrl`方法来指定应被视为有效的协议：

```php
$result = Str::of('http://example.com')->isUrl(['http', 'https']);
```

<a name="method-fluent-str-is-uuid"></a>
#### `isUuid` {.collection-method}

`isUuid`方法判断给定字符串是否为UUID：

```php
use Illuminate\Support\Str;

$result = Str::of('5ace9ab9-e9cf-4ec6-a19d-5881212a452c')->isUuid();

// true

$result = Str::of('Taylor')->isUuid();

// false
```

您还可以验证给定的 UUID 是否与版本（1、3、4、5、6、7 或 8）的 UUID 规范匹配：

```php
use Illuminate\Support\Str;

$isUuid = Str::of('a0a2a2d2-0b87-4a18-83f2-2529882be2de')->isUuid(version: 4);

// true

$isUuid = Str::of('a0a2a2d2-0b87-4a18-83f2-2529882be2de')->isUuid(version: 1);

// false
```

<a name="method-fluent-str-kebab"></a>
#### `kebab` {.collection-method}

`kebab`方法将给定的字符串转换为`kebab-case`：

```php
use Illuminate\Support\Str;

$converted = Str::of('fooBar')->kebab();

// foo-bar
```

<a name="method-fluent-str-lcfirst"></a>
#### `lcfirst` {.collection-method}

`lcfirst`方法返回给定字符串，其中第一个字符小写：

```php
use Illuminate\Support\Str;

$string = Str::of('Foo Bar')->lcfirst();

// foo Bar
```

<a name="method-fluent-str-length"></a>
#### `length` {.collection-method}

`length`方法返回给定字符串的长度：

```php
use Illuminate\Support\Str;

$length = Str::of('Laravel')->length();

// 7
```

<a name="method-fluent-str-limit"></a>
#### `limit` {.collection-method}

`limit`方法将给定的字符串截断为指定的长度：

```php
use Illuminate\Support\Str;

$truncated = Str::of('The quick brown fox jumps over the lazy dog')->limit(20);

// The quick brown fox...
```

您还可以传递第二个参数来更改将附加到截断字符串末尾的字符串：

```php
$truncated = Str::of('The quick brown fox jumps over the lazy dog')->limit(20, ' (...)');

// The quick brown fox (...)
```

如果你想在截断字符串时保留完整的单词，你可以使用`preserveWords`参数。当该参数为`true`时，字符串将被截断到最接近的完整单词边界：

```php
$truncated = Str::of('The quick brown fox')->limit(12, preserveWords: true);

// The quick...
```

<a name="method-fluent-str-lower"></a>
#### `lower` {.collection-method}

`lower`方法将给定的字符串转换为小写：

```php
use Illuminate\Support\Str;

$result = Str::of('LARAVEL')->lower();

// 'laravel'
```

<a name="method-fluent-str-markdown"></a>
#### `markdown` {.collection-method}

`markdown`方法将 GitHub 风味的 Markdown 转换为 HTML：

```php
use Illuminate\Support\Str;

$html = Str::of('# Laravel')->markdown();

// <h1>Laravel</h1>

$html = Str::of('# Taylor <b>Otwell</b>')->markdown([
    'html_input' => 'strip',
]);

// <h1>Taylor Otwell</h1>
```

#### 降价安全

默认情况下，Markdown 支持原始 HTML，这在与原始用户输入一起使用时会暴露跨站点脚本 (XSS) 漏洞。根据[CommonMark 安全文档](https://commonmark.thephpleague.com/security/)，您可以使用`html_input`选项来转义或剥离原始 HTML，并使用`allow_unsafe_links`选项来指定是否允许不安全链接。如果您需要允许一些原始 HTML，您应该通过 HTML Purifier 传递编译后的 Markdown：

```php
use Illuminate\Support\Str;

Str::of('Inject: <script>alert("Hello XSS!");</script>')->markdown([
    'html_input' => 'strip',
    'allow_unsafe_links' => false,
]);

// <p>Inject: alert(&quot;Hello XSS!&quot;);</p>
```

<a name="method-fluent-str-mask"></a>
#### `mask` {.collection-method}

`mask`方法用重复字符掩盖字符串的一部分，可用于混淆字符串片段，例如电子邮件地址和电话号码：

```php
use Illuminate\Support\Str;

$string = Str::of('taylor@example.com')->mask('*', 3);

// tay***************
```

如果需要，您可以提供负数作为`mask`方法的第二个或第三个参数，这将指示该方法在距字符串末尾的给定距离处开始屏蔽：

```php
$string = Str::of('taylor@example.com')->mask('*', -15, 3);

// tay***@example.com

$string = Str::of('taylor@example.com')->mask('*', 4, -4);

// tayl**********.com
```

<a name="method-fluent-str-match"></a>
#### `match` {.collection-method}

`match`方法将返回字符串中与给定正则表达式模式匹配的部分：

```php
use Illuminate\Support\Str;

$result = Str::of('foo bar')->match('/bar/');

// 'bar'

$result = Str::of('foo bar')->match('/foo (.*)/');

// 'bar'
```

<a name="method-fluent-str-match-all"></a>
#### `matchAll` {.collection-method}

`matchAll`方法将返回一个集合，其中包含与给定正则表达式模式匹配的字符串部分：

```php
use Illuminate\Support\Str;

$result = Str::of('bar foo bar')->matchAll('/bar/');

// collect(['bar', 'bar'])
```

如果在表达式中指定匹配组，Laravel将返回第一个匹配组的匹配项的集合：

```php
use Illuminate\Support\Str;

$result = Str::of('bar fun bar fly')->matchAll('/f(\w*)/');

// collect(['un', 'ly']);
```

如果没有找到匹配项，将返回一个空集合。

<a name="method-fluent-str-is-match"></a>
#### `isMatch` {.collection-method}

如果字符串与给定的正则表达式匹配，`isMatch`方法将返回`true`：

```php
use Illuminate\Support\Str;

$result = Str::of('foo bar')->isMatch('/foo (.*)/');

// true

$result = Str::of('laravel')->isMatch('/foo (.*)/');

// false
```

<a name="method-fluent-str-new-line"></a>
#### `newLine` {.collection-method}

`newLine`方法将“行尾”字符附加到字符串：

```php
use Illuminate\Support\Str;

$padded = Str::of('Laravel')->newLine()->append('Framework');

// 'Laravel
//  Framework'
```

<a name="method-fluent-str-padboth"></a>
#### `padBoth` {.collection-method}

`padBoth`方法包装PHP的`str_pad`函数，用另一个字符串填充一个字符串的两侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::of('James')->padBoth(10, '_');

// '__James___'

$padded = Str::of('James')->padBoth(10);

// '  James   '
```

<a name="method-fluent-str-padleft"></a>
#### `padLeft` {.collection-method}

`padLeft`方法包装PHP的`str_pad`函数，用另一个字符串填充字符串的左侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::of('James')->padLeft(10, '-=');

// '-=-=-James'

$padded = Str::of('James')->padLeft(10);

// '     James'
```

<a name="method-fluent-str-padright"></a>
#### `padRight` {.collection-method}

`padRight`方法包装PHP的`str_pad`函数，用另一个字符串填充字符串的右侧，直到最终字符串达到所需的长度：

```php
use Illuminate\Support\Str;

$padded = Str::of('James')->padRight(10, '-');

// 'James-----'

$padded = Str::of('James')->padRight(10);

// 'James     '
```

<a name="method-fluent-str-pipe"></a>
#### `pipe` {.collection-method}

`pipe`方法允许您通过将字符串的当前值传递给给定的可调用函数来转换字符串：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$hash = Str::of('Laravel')->pipe('md5')->prepend('Checksum: ');

// 'Checksum: a5c95b86291ea299fcbe64458ed12702'

$closure = Str::of('foo')->pipe(function (Stringable $str) {
    return 'bar';
});

// 'bar'
```

<a name="method-fluent-str-counted"></a>
#### `counted` {.collection-method}

`counted`方法根据给定的计数将单数单词字符串转换为其单数或复数形式，并在结果前面加上格式化的计数：

```php
use Illuminate\Support\Str;

$label = Str::of('order')->counted(1);

// 1 order

$label = Str::of('order')->counted(1000);

// 1,000 orders
```

<a name="method-fluent-str-plural"></a>
#### `plural` {.collection-method}

`plural`方法将单数字符串转换为其复数形式。该功能支持[Laravel的复数词支持的任何语言](/docs/{{version}}/localization#pluralization-language)：

```php
use Illuminate\Support\Str;

$plural = Str::of('car')->plural();

// cars

$plural = Str::of('child')->plural();

// children
```

您可以向函数提供一个整数参数来检索字符串的单数或复数形式：

```php
use Illuminate\Support\Str;

$plural = Str::of('child')->plural(2);

// children

$plural = Str::of('child')->plural(1);

// child
```

您可以提供`prependCount`参数来为复数字符串添加格式化的`$count`前缀：

```php
use Illuminate\Support\Str;

$label = Str::of('car')->plural(1000, prependCount: true);

// 1,000 cars
```

<a name="method-fluent-str-position"></a>
#### `position` {.collection-method}

`position`方法返回字符串中子字符串第一次出现的位置。如果字符串中不存在该子字符串，则返回`false`：

```php
use Illuminate\Support\Str;

$position = Str::of('Hello, World!')->position('Hello');

// 0

$position = Str::of('Hello, World!')->position('W');

// 7
```

<a name="method-fluent-str-prepend"></a>
#### `prepend` {.collection-method}

`prepend`方法将给定值添加到字符串前面：

```php
use Illuminate\Support\Str;

$string = Str::of('Framework')->prepend('Laravel ');

// Laravel Framework
```

<a name="method-fluent-str-remove"></a>
#### `remove` {.collection-method}

`remove`方法从字符串中删除给定的值或值数组：

```php
use Illuminate\Support\Str;

$string = Str::of('Arkansas is quite beautiful!')->remove('quite ');

// Arkansas is beautiful!
```

您还可以传递`false`作为第二个参数，以在删除字符串时忽略大小写。

<a name="method-fluent-str-repeat"></a>
#### `repeat` {.collection-method}

`repeat`方法重复给定的字符串：

```php
use Illuminate\Support\Str;

$repeated = Str::of('a')->repeat(5);

// aaaaa
```

<a name="method-fluent-str-replace"></a>
#### `replace` {.collection-method}

`replace`方法替换字符串内给定的字符串：

```php
use Illuminate\Support\Str;

$replaced = Str::of('Laravel 6.x')->replace('6.x', '7.x');

// Laravel 7.x
```

`replace`方法还接受`caseSensitive`参数。默认情况下，`replace`方法区分大小写：

```php
$replaced = Str::of('macOS 13.x')->replace(
    'macOS', 'iOS', caseSensitive: false
);
```

<a name="method-fluent-str-replace-array"></a>
#### `replaceArray` {.collection-method}

`replaceArray`方法使用数组依次替换字符串中的给定值：

```php
use Illuminate\Support\Str;

$string = 'The event will take place between ? and ?';

$replaced = Str::of($string)->replaceArray('?', ['8:30', '9:00']);

// The event will take place between 8:30 and 9:00
```

<a name="method-fluent-str-replace-first"></a>
#### `replaceFirst` {.collection-method}

`replaceFirst`方法替换字符串中第一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::of('the quick brown fox jumps over the lazy dog')->replaceFirst('the', 'a');

// a quick brown fox jumps over the lazy dog
```

<a name="method-fluent-str-replace-last"></a>
#### `replaceLast` {.collection-method}

`replaceLast`方法替换字符串中最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::of('the quick brown fox jumps over the lazy dog')->replaceLast('the', 'a');

// the quick brown fox jumps over a lazy dog
```

<a name="method-fluent-str-replace-matches"></a>
#### `replaceMatches` {.collection-method}

`replaceMatches`方法用给定的替换字符串替换与模式匹配的字符串的所有部分：

```php
use Illuminate\Support\Str;

$replaced = Str::of('(+1) 501-555-1000')->replaceMatches('/[^A-Za-z0-9]++/', '');

// '15015551000'
```

`replaceMatches`方法还接受一个闭包，该闭包将被与给定模式匹配的字符串的每个部分调用，允许您在闭包内执行替换逻辑并返回替换的值：

```php
use Illuminate\Support\Str;

$replaced = Str::of('123')->replaceMatches('/\d/', function (array $matches) {
    return '['.$matches[0].']';
});

// '[1][2][3]'
```

<a name="method-fluent-str-replace-start"></a>
#### `replaceStart` {.collection-method}

仅当给定值出现在字符串开头时，`replaceStart`方法才会替换第一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::of('Hello World')->replaceStart('Hello', 'Laravel');

// Laravel World

$replaced = Str::of('Hello World')->replaceStart('World', 'Laravel');

// Hello World
```

<a name="method-fluent-str-replace-end"></a>
#### `replaceEnd` {.collection-method}

仅当给定值出现在字符串末尾时，`replaceEnd`方法才会替换最后一次出现的给定值：

```php
use Illuminate\Support\Str;

$replaced = Str::of('Hello World')->replaceEnd('World', 'Laravel');

// Hello Laravel

$replaced = Str::of('Hello World')->replaceEnd('Hello', 'Laravel');

// Hello World
```

<a name="method-fluent-str-scan"></a>
#### `scan` {.collection-method}

`scan`方法根据[`sscanf` PHP功能](https://www.php.net/manual/en/function.sscanf.php)支持的格式将输入的字符串解析为集合：

```php
use Illuminate\Support\Str;

$collection = Str::of('filename.jpg')->scan('%[^.].%s');

// collect(['filename', 'jpg'])
```

<a name="method-fluent-str-singular"></a>
#### `singular` {.collection-method}

`singular`方法将字符串转换为其单数形式。该功能支持[Laravel的复数词支持的任何语言](/docs/{{version}}/localization#pluralization-language)：

```php
use Illuminate\Support\Str;

$singular = Str::of('cars')->singular();

// car

$singular = Str::of('children')->singular();

// child
```

<a name="method-fluent-str-slug"></a>
#### `slug` {.collection-method}

`slug`方法从给定的字符串生成一个 URL 友好的“slug”：

```php
use Illuminate\Support\Str;

$slug = Str::of('Laravel Framework')->slug('-');

// laravel-framework
```

<a name="method-fluent-str-snake"></a>
#### `snake` {.collection-method}

`snake`方法将给定的字符串转换为`snake_case`：

```php
use Illuminate\Support\Str;

$converted = Str::of('fooBar')->snake();

// foo_bar
```

<a name="method-fluent-str-split"></a>
#### `split` {.collection-method}

`split`方法使用正则表达式将字符串拆分为集合：

```php
use Illuminate\Support\Str;

$segments = Str::of('one, two, three')->split('/[\s,]+/');

// collect(["one", "two", "three"])
```

<a name="method-fluent-str-squish"></a>
#### `squish` {.collection-method}

`squish`方法删除字符串中所有无关的空格，包括单词之间的无关空格：

```php
use Illuminate\Support\Str;

$string = Str::of('    laravel    framework    ')->squish();

// laravel framework
```

<a name="method-fluent-str-start"></a>
#### `start` {.collection-method}

如果给定值尚未以该值开头，则`start`方法将给定值的单个实例添加到字符串中：

```php
use Illuminate\Support\Str;

$adjusted = Str::of('this/string')->start('/');

// /this/string

$adjusted = Str::of('/this/string')->start('/');

// /this/string
```

<a name="method-fluent-str-starts-with"></a>
#### `startsWith` {.collection-method}

`startsWith`方法判断给定字符串是否以给定值开头：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->startsWith('This');

// true
```

您还可以传递一个值数组来确定给定字符串是否以数组中的任何值开头：

```php
use Illuminate\Support\Str;

$result = Str::of('This is my name')->startsWith(['This', 'That']);

// true
```

<a name="method-fluent-str-strip-tags"></a>
#### `stripTags` {.collection-method}

`stripTags`方法从字符串中删除所有 HTML 和PHP标签：

```php
use Illuminate\Support\Str;

$result = Str::of('<a href="https://laravel.com">Taylor <b>Otwell</b></a>')->stripTags();

// Taylor Otwell

$result = Str::of('<a href="https://laravel.com">Taylor <b>Otwell</b></a>')->stripTags('<b>');

// Taylor <b>Otwell</b>
```

<a name="method-fluent-str-studly"></a>
#### `studly` {.collection-method}

`studly`方法将给定的字符串转换为`StudlyCase`：

```php
use Illuminate\Support\Str;

$converted = Str::of('foo_bar')->studly();

// FooBar
```

<a name="method-fluent-str-substr"></a>
#### `substr` {.collection-method}

`substr`方法返回由给定的起始和长度参数指定的字符串部分：

```php
use Illuminate\Support\Str;

$string = Str::of('Laravel Framework')->substr(8);

// Framework

$string = Str::of('Laravel Framework')->substr(8, 5);

// Frame
```

<a name="method-fluent-str-substrreplace"></a>
#### `substrReplace` {.collection-method}

`substrReplace`方法替换字符串一部分中的文本，从第二个参数指定的位置开始，替换第三个参数指定的字符数。将`0`传递给该方法的第三个参数将在指定位置插入字符串，而不替换字符串中的任何现有字符：

```php
use Illuminate\Support\Str;

$string = Str::of('1300')->substrReplace(':', 2);

// 13:

$string = Str::of('The Framework')->substrReplace(' Laravel', 3, 0);

// The Laravel Framework
```

<a name="method-fluent-str-swap"></a>
#### `swap` {.collection-method}

`swap`方法使用PHP的`strtr`函数替换字符串中的多个值：

```php
use Illuminate\Support\Str;

$string = Str::of('Tacos are great!')
    ->swap([
        'Tacos' => 'Burritos',
        'great' => 'fantastic',
    ]);

// Burritos are fantastic!
```

<a name="method-fluent-str-take"></a>
#### `take` {.collection-method}

`take`方法返回从字符串开头算起指定数量的字符：

```php
use Illuminate\Support\Str;

$taken = Str::of('Build something amazing!')->take(5);

// Build
```

<a name="method-fluent-str-tap"></a>
#### `tap` {.collection-method}

`tap`方法将字符串传递给给定的闭包，允许您检查字符串并与字符串交互，同时不影响字符串本身。无论闭包返回什么，`tap`方法都会返回原始字符串：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('Laravel')
    ->append(' Framework')
    ->tap(function (Stringable $string) {
        dump('String after append: '.$string);
    })
    ->upper();

// LARAVEL FRAMEWORK
```

<a name="method-fluent-str-test"></a>
#### `test` {.collection-method}

`test`方法判断一个字符串是否与给定的正则表达式模式匹配：

```php
use Illuminate\Support\Str;

$result = Str::of('Laravel Framework')->test('/Laravel/');

// true
```

<a name="method-fluent-str-title"></a>
#### `title` {.collection-method}

`title`方法将给定的字符串转换为`Title Case`：

```php
use Illuminate\Support\Str;

$converted = Str::of('a nice title uses the correct case')->title();

// A Nice Title Uses The Correct Case
```

<a name="method-fluent-str-to-base64"></a>
#### `toBase64` {.collection-method}

`toBase64`方法将给定的字符串转换为Base64：

```php
use Illuminate\Support\Str;

$base64 = Str::of('Laravel')->toBase64();

// TGFyYXZlbA==
```

<a name="method-fluent-str-to-html-string"></a>
#### `toHtmlString` {.collection-method}

`toHtmlString`方法将给定的字符串转换为`Illuminate\Support\HtmlString`的实例，在Blade模板中渲染时不会转义：

```php
use Illuminate\Support\Str;

$htmlString = Str::of('Nuno Maduro')->toHtmlString();
```

<a name="method-fluent-str-to-uri"></a>
#### `toUri` {.collection-method}

`toUri`方法将给定的字符串转换为[照亮\支持\Uri](/docs/{{version}}/helpers#uri)的实例：

```php
use Illuminate\Support\Str;

$uri = Str::of('https://example.com')->toUri();
```

<a name="method-fluent-str-transliterate"></a>
#### `transliterate` {.collection-method}

`transliterate`方法将尝试将给定字符串转换为其最接近的 ASCII 表示形式：

```php
use Illuminate\Support\Str;

$email = Str::of('ⓣⓔⓢⓣ@ⓛⓐⓡⓐⓥⓔⓛ.ⓒⓞⓜ')->transliterate();

// 'test@laravel.com'
```

<a name="method-fluent-str-trim"></a>
#### `trim` {.collection-method}

`trim`方法修剪给定的字符串。与PHP的原生`trim`函数不同，Laravel的`trim`方法也会删除unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::of('  Laravel  ')->trim();

// 'Laravel'

$string = Str::of('/Laravel/')->trim('/');

// 'Laravel'
```

<a name="method-fluent-str-ltrim"></a>
#### `ltrim` {.collection-method}

`ltrim`方法修剪字符串的左侧。与PHP的原生`ltrim`函数不同，Laravel的`ltrim`方法也会删除unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::of('  Laravel  ')->ltrim();

// 'Laravel  '

$string = Str::of('/Laravel/')->ltrim('/');

// 'Laravel/'
```

<a name="method-fluent-str-rtrim"></a>
#### `rtrim` {.collection-method}

`rtrim`方法修剪给定字符串的右侧。与PHP的原生`rtrim`函数不同，Laravel的`rtrim`方法也会删除unicode空白字符：

```php
use Illuminate\Support\Str;

$string = Str::of('  Laravel  ')->rtrim();

// '  Laravel'

$string = Str::of('/Laravel/')->rtrim('/');

// '/Laravel'
```

<a name="method-fluent-str-ucfirst"></a>
#### `ucfirst` {.collection-method}

`ucfirst`方法返回给定字符串，第一个字符大写：

```php
use Illuminate\Support\Str;

$string = Str::of('foo bar')->ucfirst();

// Foo bar
```

<a name="method-fluent-str-ucsplit"></a>
#### `ucsplit` {.collection-method}

`ucsplit`方法将给定的字符串按大写字符拆分为一个集合：

```php
use Illuminate\Support\Str;

$string = Str::of('Foo Bar')->ucsplit();

// collect(['Foo ', 'Bar'])
```

<a name="method-fluent-str-ucwords"></a>
#### `ucwords` {.collection-method}

`ucwords`方法将给定字符串中每个单词的第一个字符转换为大写：

```php
use Illuminate\Support\Str;

$string = Str::of('laravel framework')->ucwords();

// Laravel Framework
```

<a name="method-fluent-str-unwrap"></a>
#### `unwrap` {.collection-method}

`unwrap`方法从给定字符串的开头和结尾删除指定的字符串：

```php
use Illuminate\Support\Str;

Str::of('-Laravel-')->unwrap('-');

// Laravel

Str::of('{framework: "Laravel"}')->unwrap('{', '}');

// framework: "Laravel"
```

<a name="method-fluent-str-upper"></a>
#### `upper` {.collection-method}

`upper`方法将给定的字符串转换为大写：

```php
use Illuminate\Support\Str;

$adjusted = Str::of('laravel')->upper();

// LARAVEL
```

<a name="method-fluent-str-when"></a>
#### `when` {.collection-method}

如果给定条件为`true`，则`when`方法调用给定闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('Taylor')
    ->when(true, function (Stringable $string) {
        return $string->append(' Otwell');
    });

// 'Taylor Otwell'
```

如果有必要，你可以将另一个闭包作为第三个参数传递给`when`方法。如果条件参数的计算结果为`false`，则该闭包将执行。

<a name="method-fluent-str-when-contains"></a>
#### `whenContains` {.collection-method}

如果字符串包含给定值，`whenContains`方法将调用给定闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('tony stark')
    ->whenContains('tony', function (Stringable $string) {
        return $string->title();
    });

// 'Tony Stark'
```

如有必要，您可以传递另一个闭包作为第三个参数。如果字符串不包含给定值，则将调用闭包。

您还可以传递一个值数组来确定给定字符串是否包含数组中的任何值：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('tony stark')
    ->whenContains(['tony', 'hulk'], function (Stringable $string) {
        return $string->title();
    });

// Tony Stark
```

<a name="method-fluent-str-when-contains-all"></a>
#### `whenContainsAll` {.collection-method}

如果字符串包含所有给定的子字符串，则`whenContainsAll`方法调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('tony stark')
    ->whenContainsAll(['tony', 'stark'], function (Stringable $string) {
        return $string->title();
    });

// 'Tony Stark'
```

如有必要，您可以传递另一个闭包作为第三个参数。如果条件参数的计算结果为`false`，则将调用闭包。

<a name="method-fluent-str-when-doesnt-end-with"></a>
#### `whenDoesntEndWith` {.collection-method}

如果字符串不以给定的子字符串结尾，`whenDoesntEndWith`方法将调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('disney world')->whenDoesntEndWith('land', function (Stringable $string) {
    return $string->title();
});

// 'Disney World'
```

<a name="method-fluent-str-when-doesnt-start-with"></a>
#### `whenDoesntStartWith` {.collection-method}

如果字符串不以给定的子字符串开头，`whenDoesntStartWith`方法将调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('disney world')->whenDoesntStartWith('sea', function (Stringable $string) {
    return $string->title();
});

// 'Disney World'
```

<a name="method-fluent-str-when-empty"></a>
#### `whenEmpty` {.collection-method}

如果字符串为空，`whenEmpty`方法将调用给定的闭包。如果闭包返回一个值，那么`whenEmpty`方法也会返回该值。如果闭包不返回值，则将返回连贯的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('  ')->trim()->whenEmpty(function (Stringable $string) {
    return $string->prepend('Laravel');
});

// 'Laravel'
```

<a name="method-fluent-str-when-not-empty"></a>
#### `whenNotEmpty` {.collection-method}

如果字符串不为空，`whenNotEmpty`方法将调用给定的闭包。如果闭包返回一个值，那么`whenNotEmpty`方法也会返回该值。如果闭包不返回值，则将返回连贯的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('Framework')->whenNotEmpty(function (Stringable $string) {
    return $string->prepend('Laravel ');
});

// 'Laravel Framework'
```

<a name="method-fluent-str-when-starts-with"></a>
#### `whenStartsWith` {.collection-method}

如果字符串以给定的子字符串开头，则`whenStartsWith`方法调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('disney world')->whenStartsWith('disney', function (Stringable $string) {
    return $string->title();
});

// 'Disney World'
```

<a name="method-fluent-str-when-ends-with"></a>
#### `whenEndsWith` {.collection-method}

如果字符串以给定的子字符串结尾，则`whenEndsWith`方法调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('disney world')->whenEndsWith('world', function (Stringable $string) {
    return $string->title();
});

// 'Disney World'
```

<a name="method-fluent-str-when-exactly"></a>
#### `whenExactly` {.collection-method}

如果字符串与给定字符串完全匹配，`whenExactly`方法将调用给定闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('laravel')->whenExactly('laravel', function (Stringable $string) {
    return $string->title();
});

// 'Laravel'
```

<a name="method-fluent-str-when-not-exactly"></a>
#### `whenNotExactly` {.collection-method}

如果字符串与给定字符串不完全匹配，`whenNotExactly`方法将调用给定闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('framework')->whenNotExactly('laravel', function (Stringable $string) {
    return $string->title();
});

// 'Framework'
```

<a name="method-fluent-str-when-is"></a>
#### `whenIs` {.collection-method}

如果字符串与给定模式匹配，`whenIs`方法将调用给定闭包。星号可以用作通配符值。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('foo/bar')->whenIs('foo/*', function (Stringable $string) {
    return $string->append('/baz');
});

// 'foo/bar/baz'
```

<a name="method-fluent-str-when-is-ascii"></a>
#### `whenIsAscii` {.collection-method}

如果字符串是 7 位 ASCII，则`whenIsAscii`方法调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('laravel')->whenIsAscii(function (Stringable $string) {
    return $string->title();
});

// 'Laravel'
```

<a name="method-fluent-str-when-is-ulid"></a>
#### `whenIsUlid` {.collection-method}

如果字符串是有效的 ULID，`whenIsUlid`方法将调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;

$string = Str::of('01gd6r360bp37zj17nxb55yv40')->whenIsUlid(function (Stringable $string) {
    return $string->substr(0, 8);
});

// '01gd6r36'
```

<a name="method-fluent-str-when-is-uuid"></a>
#### `whenIsUuid` {.collection-method}

如果字符串是有效的 UUID，`whenIsUuid`方法将调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('a0a2a2d2-0b87-4a18-83f2-2529882be2de')->whenIsUuid(function (Stringable $string) {
    return $string->substr(0, 8);
});

// 'a0a2a2d2'
```

<a name="method-fluent-str-when-test"></a>
#### `whenTest` {.collection-method}

如果字符串与给定的正则表达式匹配，`whenTest`方法将调用给定的闭包。闭包将接收流利的字符串实例：

```php
use Illuminate\Support\Str;
use Illuminate\Support\Stringable;

$string = Str::of('laravel framework')->whenTest('/laravel/', function (Stringable $string) {
    return $string->title();
});

// 'Laravel Framework'
```

<a name="method-fluent-str-word-count"></a>
#### `wordCount` {.collection-method}

`wordCount`方法返回字符串包含的单词数：

```php
use Illuminate\Support\Str;

Str::of('Hello, world!')->wordCount(); // 2
```

<a name="method-fluent-str-words"></a>
#### `words` {.collection-method}

`words`方法限制字符串中的单词数。如有必要，您可以指定一个附加字符串，将其附加到截断的字符串中：

```php
use Illuminate\Support\Str;

$string = Str::of('Perfectly balanced, as all things should be.')->words(3, ' >>>');

// Perfectly balanced, as >>>
```

<a name="method-fluent-str-wrap"></a>
#### `wrap` {.collection-method}

`wrap`方法用一个附加字符串或一对字符串包装给定的字符串：

```php
use Illuminate\Support\Str;

Str::of('Laravel')->wrap('"');

// "Laravel"

Str::of('is')->wrap(before: 'This ', after: ' Laravel!');

// This is Laravel!
```
