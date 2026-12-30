# 本地化

- [简介](#introduction)
    - [发布语言文件](#publishing-the-language-files)
    - [配置区域设置](#configuring-the-locale)
    - [复数语言](#pluralization-language)
- [定义翻译字符串](#defining-translation-strings)
    - [使用快捷键](#using-short-keys)
    - [使用翻译字符串作为键](#using-translation-strings-as-keys)
- [检索翻译字符串](#retrieving-translation-strings)
    - [替换翻译字符串中的参数](#replacing-parameters-in-translation-strings)
    - [复数化](#pluralization)
- [覆盖包语言文件](#overriding-package-language-files)

<a name="introduction"></a>
## 简介

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

Laravel的本地化功能提供了一种便捷的方式来检索各种语言的字符串，使您可以轻松地在应用程序中支持多种语言。

Laravel提供两种方式管理翻译字符串。首先，语言字符串可以存储在应用程序的`lang`目录中的文件中。在此目录中，可能存在应用程序支持的每种语言的子目录。这是Laravel用来管理内置Laravel功能（例如验证错误消息）的翻译字符串的方法：

```text
/lang
    /en
        messages.php
    /es
        messages.php
```

或者，可以在放置在`lang`目录中的 JSON 文件中定义翻译字符串。采用这种方法时，应用程序支持的每种语言都会在此目录中具有相应的 JSON 文件。对于具有大量可翻译字符串的应用程序，建议使用此方法：

```text
/lang
    en.json
    es.json
```

我们将讨论本文档中管理翻译字符串的每种方法。

<a name="publishing-the-language-files"></a>
### 发布语言文件

默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件或创建自己的语言文件，您应该通过`lang:publish` Artisan命令搭建`lang`目录。 `lang:publish`命令将在您的应用程序中创建`lang`目录并发布Laravel使用的默认语言文件集：

```shell
php artisan lang:publish
```

<a name="configuring-the-locale"></a>
### 配置区域设置

应用程序的默认语言存储在`config/app.php`配置文件的`locale`配置选项中，通常使用`APP_LOCALE`环境变量进行设置。您可以随意修改该值以满足您的应用程序的需要。

您还可以配置“后备语言”，当默认语言不包含给定的翻译字符串时将使用该语言。与默认语言一样，后备语言也在`config/app.php`配置文件中配置，其值通常使用`APP_FALLBACK_LOCALE`环境变量设置。

您可以使用`App`门面提供的`setLocale`方法在运行时修改单个HTTP请求的默认语言：

```php
use Illuminate\Support\Facades\App;

Route::get('/greeting/{locale}', function (string $locale) {
    if (! in_array($locale, ['en', 'es', 'fr'])) {
        abort(400);
    }

    App::setLocale($locale);

    // ...
});
```

<a name="determining-the-current-locale"></a>
#### 确定当前区域设置

您可以使用`App`门面上的`currentLocale`和`isLocale`方法来确定当前区域设置或检查区域设置是否为给定值：

```php
use Illuminate\Support\Facades\App;

$locale = App::currentLocale();

if (App::isLocale('en')) {
    // ...
}
```

<a name="pluralization-language"></a>
### 复数语言

<style>
.code-list-no-flex-break 代码 {
    display: contents !important;
}
</style>

<div class="code-list-no-flex-break">

您可以指示Laravel的“复数器”（由Eloquent和框架的其他部分使用，将单数字符串转换为复数字符串）使用英语以外的语言。这可以通过调用应用程序服务提供商之一的`boot`方法中的`useLanguage`方法来完成。复数目前支持的语言有：`french`、`norwegian-bokmal`、`portuguese`、`spanish`、`turkish`：

</div>

```php
use Illuminate\Support\Pluralizer;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Pluralizer::useLanguage('spanish');

    // ...
}
```

> [!WARNING]
> 如果您自定义复数的语言，您应该明确定义您的Eloquent模型的[表名](/docs/{{version}}/eloquent#table-names)。

<a name="defining-translation-strings"></a>
## 定义翻译字符串

<a name="using-short-keys"></a>
### 使用快捷键

通常，翻译字符串存储在`lang`目录下的文件中。在此目录中，应用程序支持的每种语言都应该有一个子目录。这是Laravel用来管理内置Laravel功能（例如验证错误消息）的翻译字符串的方法：

```text
/lang
    /en
        messages.php
    /es
        messages.php
```

所有语言文件都返回一个键控字符串数组。例如：

```php
<?php

// lang/en/messages.php

return [
    'welcome' => 'Welcome to our application!',
];
```

> [!WARNING]
> 对于因地区而异的语言，应根据 ISO 15897 命名语言目录。例如，英式英语应使用“en_GB”，而不是“en-gb”。

<a name="using-translation-strings-as-keys"></a>
### 使用翻译字符串作为键

对于具有大量可翻译字符串的应用程序，在引用视图中的键时使用“短键”定义每个字符串可能会变得混乱，并且为应用程序支持的每个翻译字符串不断创建键很麻烦。

为此，Laravel还支持使用字符串的“默认”翻译作为键来定义翻译字符串。使用翻译字符串作为键的语言文件以 JSON 文件形式存储在`lang`目录中。例如，如果您的应用程序有西班牙语翻译，您应该创建一个`lang/es.json`文件：

```json
{
    "I love programming.": "Me encanta programar."
}
```

#### 密钥/文件冲突

您不应定义与其他翻译文件名冲突的翻译字符串键。例如，如果存在`nl/action.php`文件但不存在`nl.json`文件，则将`__('Action')`翻译为“NL”语言环境，将导致翻译器返回`nl/action.php`的全部内容。

<a name="retrieving-translation-strings"></a>
## 检索翻译字符串

您可以使用`__`辅助函数从语言文件中检索翻译字符串。如果您使用“短键”来定义翻译字符串，则应使用“点”语法将包含键的文件和键本身传递给`__`函数。例如，我们从`lang/en/messages.php`语言文件中检索`welcome`翻译字符串：

```php
echo __('messages.welcome');
```

如果指定的翻译字符串不存在，`__`函数将返回翻译字符串键。因此，使用上面的示例，如果翻译字符串不存在，`__`函数将返回`messages.welcome`。

如果您使用[默认翻译字符串作为您的翻译键](#using-translation-strings-as-keys)，您应该将字符串的默认翻译传递给`__`函数；

```php
echo __('I love programming.');
```

同样，如果翻译字符串不存在，`__`函数将返回给定的翻译字符串键。

如果您使用[Blade 模板引擎](/docs/{{version}}/blade)，则可以使用`{{ }}`echo 语法来显示翻译字符串：

```blade
{{ __('messages.welcome') }}
```

<a name="replacing-parameters-in-translation-strings"></a>
### 替换翻译字符串中的参数

如果您愿意，您可以在翻译字符串中定义占位符。所有占位符都以`:`为前缀。例如，您可以使用占位符名称定义欢迎消息：

```php
'welcome' => 'Welcome, :name',
```

要在检索翻译字符串时替换占位符，您可以将替换数组作为第二个参数传递给`__`函数：

```php
echo __('messages.welcome', ['name' => 'dayle']);
```

如果您的占位符包含所有大写字母，或仅第一个字母大写，则翻译后的值将相应地大写：

```php
'welcome' => 'Welcome, :NAME', // Welcome, DAYLE
'goodbye' => 'Goodbye, :Name', // Goodbye, Dayle
```

<a name="object-replacement-formatting"></a>
#### 对象替换格式

如果您尝试提供一个对象作为翻译占位符，该对象的`__toString`方法将被调用。 [__toString](https://www.php.net/manual/en/language.oop5.magic.php#object.tostring)方法是PHP内置的“魔法方法”之一。然而，有时您可能无法控制给定类的`__toString`方法，例如当您正在交互的类属于第三方库时。

在这些情况下，Laravel允许您为该特定类型的对象注册自定义格式处理函数。为此，您应该调用翻译器的`stringable`方法。 `stringable`方法接受一个闭包，它应该类型提示它负责格式化的对象的类型。通常，应该在应用程序的`AppServiceProvider`类的`boot`方法中调用`stringable`方法：

```php
use Illuminate\Support\Facades\Lang;
use Money\Money;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Lang::stringable(function (Money $money) {
        return $money->formatTo('en_GB');
    });
}
```

<a name="pluralization"></a>
### 复数化

复数是一个复杂的问题，因为不同的语言有各种复杂的复数规则；然而，Laravel可以帮助您根据您定义的复数规则以不同的方式翻译字符串。使用`|`字符，您可以区分字符串的单数和复数形式：

```php
'apples' => 'There is one apple|There are many apples',
```

当然，使用[翻译字符串作为键](#using-translation-strings-as-keys)时也支持复数：

```json
{
    "There is one apple|There are many apples": "Hay una manzana|Hay muchas manzanas"
}
```

您甚至可以创建更复杂的复数规则，为多个值范围指定翻译字符串：

```php
'apples' => '{0} There are none|[1,19] There are some|[20,*] There are many',
```

定义具有复数选项的翻译字符串后，您可以使用`trans_choice`函数检索给定“计数”的行。在此示例中，由于计数大于 1，因此返回翻译字符串的复数形式：

```php
echo trans_choice('messages.apples', 10);
```

您还可以在复数字符串中定义占位符属性。这些占位符可以通过将数组作为第三个参数传递给`trans_choice`函数来替换：

```php
'minutes_ago' => '{1} :value minute ago|[2,*] :value minutes ago',

echo trans_choice('time.minutes_ago', 5, ['value' => 5]);
```

如果你想显示传递给`trans_choice`函数的整数值，你可以使用内置的`:count`占位符：

```php
'apples' => '{0} There are none|{1} There is one|[2,*] There are :count',
```

<a name="overriding-package-language-files"></a>
## 覆盖包语言文件

某些软件包可能附带自己的语言文件。您可以通过将文件放在`lang/vendor/{package}/{locale}`目录中来覆盖它们，而不是更改包的核心文件来调整这些行。

因此，例如，如果您需要为名为`skyrim/hearthfire`的包覆盖`messages.php`中的英文翻译字符串，则应将语言文件放置在：`lang/vendor/hearthfire/en/messages.php`处。在此文件中，您应该只定义您想要覆盖的翻译字符串。您未覆盖的任何翻译字符串仍将从包的原始语言文件中加载。
