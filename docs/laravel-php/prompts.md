# Prompts

- [简介](#introduction)
- [安装](#installation)
- [可用提示](#available-prompts)
    - [文字](#text)
    - [文本区](#textarea)
    - [数量](#number)
    - [密码](#password)
    - [确认](#confirm)
    - [选择](#select)
    - [多选](#multiselect)
    - [建议](#suggest)
    - [搜索](#search)
    - [多重搜索](#multisearch)
    - [暂停](#pause)
    - [自动完成](#autocomplete)
- [验证前转换输入](#transforming-input-before-validation)
- [表单](#forms)
- [信息性消息](#informational-messages)
- [标注](#callouts)
- [数据表](#tables)
- [旋转](#spin)
- [进度条](#progress)
- [任务](#task)
- [串流](#stream)
- [终端标题](#terminal-title)
- [清除终端](#clear)
- [终端注意事项](#terminal-considerations)
- [不支持的环境和后备](#fallbacks)
- [测试](#testing)

<a name="introduction"></a>
## 简介

[Laravel 提示](https://github.com/laravel/prompts)是一个PHP包，用于向命令行应用程序添加美观且用户友好的表单，具有类似浏览器的功能，包括占位符文本和验证。

<img src="https://laravel.com/img/docs/prompts-example.png">

Laravel提示非常适合在[Artisan控制台命令](/docs/{{version}}/artisan#writing-commands)中接受用户输入，但它也可以在任何命令行PHP项目中使用。

> [!NOTE]
> Laravel 提示支持带有 WSL 的 macOS、Linux 和 Windows。欲了解更多信息，请参阅我们的文档[不受支持的环境和后备](#fallbacks)。

<a name="installation"></a>
## 安装

Laravel提示已包含在最新版本的Laravel中。

Laravel提示也可以通过使用Composer包管理器安装在您的其他PHP项目中：

```shell
composer require laravel/prompts
```

<a name="available-prompts"></a>
## 可用提示

<a name="text"></a>
### 文字

`text`函数将提示用户给出的问题，接受他们的输入，然后返回：

```php
use function Laravel\Prompts\text;

$name = text('What is your name?');
```

您还可以包含占位符文本、默认值和信息提示：

```php
$name = text(
    label: 'What is your name?',
    placeholder: 'E.g. Taylor Otwell',
    default: $user?->name,
    hint: 'This will be displayed on your profile.'
);
```

<a name="text-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$name = text(
    label: 'What is your name?',
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$name = text(
    label: 'What is your name?',
    required: 'Your name is required.'
);
```

<a name="text-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$name = text(
    label: 'What is your name?',
    validate: fn (string $value) => match (true) {
        strlen($value) < 3 => 'The name must be at least 3 characters.',
        strlen($value) > 255 => 'The name must not exceed 255 characters.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

或者，您也可以利用Laravel的[验证者](/docs/{{version}}/validation)的力量。为此，请向`validate`参数提供一个包含属性名称和所需验证规则的数组：

```php
$name = text(
    label: 'What is your name?',
    validate: ['name' => 'required|max:255|unique:users']
);
```

<a name="textarea"></a>
### 文本区

`textarea`函数将提示用户给出的问题，通过多行文本区域接受他们的输入，然后返回：

```php
use function Laravel\Prompts\textarea;

$story = textarea('Tell me a story.');
```

您还可以包含占位符文本、默认值和信息提示：

```php
$story = textarea(
    label: 'Tell me a story.',
    placeholder: 'This is a story about...',
    hint: 'This will be displayed on your profile.'
);
```

<a name="textarea-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$story = textarea(
    label: 'Tell me a story.',
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$story = textarea(
    label: 'Tell me a story.',
    required: 'A story is required.'
);
```

<a name="textarea-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$story = textarea(
    label: 'Tell me a story.',
    validate: fn (string $value) => match (true) {
        strlen($value) < 250 => 'The story must be at least 250 characters.',
        strlen($value) > 10000 => 'The story must not exceed 10,000 characters.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

或者，您也可以利用Laravel的[验证者](/docs/{{version}}/validation)的力量。为此，请向`validate`参数提供一个包含属性名称和所需验证规则的数组：

```php
$story = textarea(
    label: 'Tell me a story.',
    validate: ['story' => 'required|max:10000']
);
```

<a name="number"></a>
### 数量

`number`函数将提示用户给出的问题，接受他们的数字输入，然后返回。 `number`功能允许用户使用上下方向键来操作数字：

```php
use function Laravel\Prompts\number;

$number = number('How many copies would you like?');
```

您还可以包含占位符文本、默认值和信息提示：

```php
$name = number(
    label: 'How many copies would you like?',
    placeholder: '5',
    default: 1,
    hint: 'This will be determine how many copies to create.'
);
```

<a name="number-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$copies = number(
    label: 'How many copies would you like?',
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$copies = number(
    label: 'How many copies would you like?',
    required: 'A number of copies is required.'
);
```

<a name="number-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$copies = number(
    label: 'How many copies would you like?',
    validate: fn (?int $value) => match (true) {
        $value < 1 => 'At least one copy is required.',
        $value > 100 => 'You may not create more than 100 copies.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

或者，您也可以利用Laravel的[验证者](/docs/{{version}}/validation)的力量。为此，请向`validate`参数提供一个包含属性名称和所需验证规则的数组：

```php
$copies = number(
    label: 'How many copies would you like?',
    validate: ['copies' => 'required|integer|min:1|max:100']
);
```

<a name="password"></a>
### 密码

`password`功能与`text`功能类似，但用户在控制台中输入的内容将被屏蔽。当询问密码等敏感信息时，这很有用：

```php
use function Laravel\Prompts\password;

$password = password('What is your password?');
```

您还可以包含占位符文本和信息提示：

```php
$password = password(
    label: 'What is your password?',
    placeholder: 'password',
    hint: 'Minimum 8 characters.'
);
```

<a name="password-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$password = password(
    label: 'What is your password?',
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$password = password(
    label: 'What is your password?',
    required: 'The password is required.'
);
```

<a name="password-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$password = password(
    label: 'What is your password?',
    validate: fn (string $value) => match (true) {
        strlen($value) < 8 => 'The password must be at least 8 characters.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

或者，您也可以利用Laravel的[验证者](/docs/{{version}}/validation)的力量。为此，请向`validate`参数提供一个包含属性名称和所需验证规则的数组：

```php
$password = password(
    label: 'What is your password?',
    validate: ['password' => 'min:8']
);
```

<a name="confirm"></a>
### 确认

如果您需要询问用户“是或否”的确认，可以使用`confirm`功能。用户可以使用方向键或按`y`或`n`来选择响应。该函数将返回`true`或`false`。

```php
use function Laravel\Prompts\confirm;

$confirmed = confirm('Do you accept the terms?');
```

您还可以包含默认值、“是”和“否”标签的自定义措辞以及信息提示：

```php
$confirmed = confirm(
    label: 'Do you accept the terms?',
    default: false,
    yes: 'I accept',
    no: 'I decline',
    hint: 'The terms must be accepted to continue.'
);
```

<a name="confirm-required"></a>
#### 要求“是”

如果有必要，您可以要求您的用户通过传递`required`参数来选择“是”：

```php
$confirmed = confirm(
    label: 'Do you accept the terms?',
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$confirmed = confirm(
    label: 'Do you accept the terms?',
    required: 'You must accept the terms to continue.'
);
```

<a name="select"></a>
### 选择

如果需要用户从一组预定义的选项中进行选择，可以使用`select`功能：

```php
use function Laravel\Prompts\select;

$role = select(
    label: 'What role should the user have?',
    options: ['Member', 'Contributor', 'Owner']
);
```

您还可以指定默认选择和信息提示：

```php
$role = select(
    label: 'What role should the user have?',
    options: ['Member', 'Contributor', 'Owner'],
    default: 'Owner',
    hint: 'The role may be changed at any time.'
);
```

您还可以将关联数组传递给`options`参数，以返回所选键而不是其值：

```php
$role = select(
    label: 'What role should the user have?',
    options: [
        'member' => 'Member',
        'contributor' => 'Contributor',
        'owner' => 'Owner',
    ],
    default: 'owner'
);
```

在列表开始滚动之前，最多会显示五个选项。您可以通过传递`scroll`参数来自定义它：

```php
$role = select(
    label: 'Which category would you like to assign?',
    options: Category::pluck('name', 'id'),
    scroll: 10
);
```

<a name="select-info"></a>
#### 次要信息

`info`参数可用于显示有关当前突出显示选项的附加信息。当提供闭包时，它将接收当前突出显示的选项的值，并应返回一个字符串或`null`：

```php
$role = select(
    label: 'What role should the user have?',
    options: [
        'member' => 'Member',
        'contributor' => 'Contributor',
        'owner' => 'Owner',
    ],
    info: fn (string $value) => match ($value) {
        'member' => 'Can view and comment.',
        'contributor' => 'Can view, comment, and edit.',
        'owner' => 'Full access to all resources.',
        default => null,
    }
);
```

如果信息不依赖于突出显示的选项，您还可以将静态字符串传递给`info`参数：

```php
$role = select(
    label: 'What role should the user have?',
    options: ['Member', 'Contributor', 'Owner'],
    info: 'The role may be changed at any time.'
);
```

<a name="select-validation"></a>
#### 额外验证

与其他提示函数不同，`select`函数不接受`required`参数，因为它不可能什么都不选择。但是，如果您需要呈现一个选项但阻止它被选择，您可以将闭包传递给`validate`参数：

```php
$role = select(
    label: 'What role should the user have?',
    options: [
        'member' => 'Member',
        'contributor' => 'Contributor',
        'owner' => 'Owner',
    ],
    validate: fn (string $value) =>
        $value === 'owner' && User::where('role', 'owner')->exists()
            ? 'An owner already exists.'
            : null
);
```

如果`options`参数是关联数组，则闭包将接收选定的键，否则它将接收选定的值。闭包可能会返回错误消息，或者如果验证通过则返回`null`。

<a name="multiselect"></a>
### 多选

如果需要用户能够选择多个选项，可以使用`multiselect`功能：

```php
use function Laravel\Prompts\multiselect;

$permissions = multiselect(
    label: 'What permissions should be assigned?',
    options: ['Read', 'Create', 'Update', 'Delete']
);
```

您还可以指定默认选择和信息提示：

```php
use function Laravel\Prompts\multiselect;

$permissions = multiselect(
    label: 'What permissions should be assigned?',
    options: ['Read', 'Create', 'Update', 'Delete'],
    default: ['Read', 'Create'],
    hint: 'Permissions may be updated at any time.'
);
```

您还可以将关联数组传递给`options`参数以返回所选选项的键而不是它们的值：

```php
$permissions = multiselect(
    label: 'What permissions should be assigned?',
    options: [
        'read' => 'Read',
        'create' => 'Create',
        'update' => 'Update',
        'delete' => 'Delete',
    ],
    default: ['read', 'create']
);
```

在列表开始滚动之前，最多会显示五个选项。您可以通过传递`scroll`参数来自定义它：

```php
$categories = multiselect(
    label: 'What categories should be assigned?',
    options: Category::pluck('name', 'id'),
    scroll: 10
);
```

<a name="multiselect-info"></a>
#### 次要信息

`info`参数可用于显示有关当前突出显示选项的附加信息。当提供闭包时，它将接收当前突出显示的选项的值，并应返回一个字符串或`null`：

```php
$permissions = multiselect(
    label: 'What permissions should be assigned?',
    options: [
        'read' => 'Read',
        'create' => 'Create',
        'update' => 'Update',
        'delete' => 'Delete',
    ],
    info: fn (string $value) => match ($value) {
        'read' => 'View resources and their properties.',
        'create' => 'Create new resources.',
        'update' => 'Modify existing resources.',
        'delete' => 'Permanently remove resources.',
        default => null,
    }
);
```

<a name="multiselect-required"></a>
#### 需要一个值

默认情况下，用户可以选择零个或多个选项。您可以传递`required`参数来强制执行一个或多个选项：

```php
$categories = multiselect(
    label: 'What categories should be assigned?',
    options: Category::pluck('name', 'id'),
    required: true
);
```

如果您想自定义验证消息，您可以向`required`参数提供一个字符串：

```php
$categories = multiselect(
    label: 'What categories should be assigned?',
    options: Category::pluck('name', 'id'),
    required: 'You must select at least one category'
);
```

<a name="multiselect-validation"></a>
#### 额外验证

如果您需要呈现一个选项但阻止它被选择，您可以将闭包传递给`validate`参数：

```php
$permissions = multiselect(
    label: 'What permissions should the user have?',
    options: [
        'read' => 'Read',
        'create' => 'Create',
        'update' => 'Update',
        'delete' => 'Delete',
    ],
    validate: fn (array $values) => ! in_array('read', $values)
        ? 'All users require the read permission.'
        : null
);
```

如果`options`参数是关联数组，则闭包将接收选定的键，否则它将接收选定的值。闭包可能会返回错误消息，或者如果验证通过则返回`null`。

<a name="suggest"></a>
### 建议

`suggest`功能可用于为可能的选择提供自动完成功能。无论自动完成提示如何，用户仍然可以提供任何答案：

```php
use function Laravel\Prompts\suggest;

$name = suggest('What is your name?', ['Taylor', 'Dayle']);
```

或者，您可以将闭包作为第二个参数传递给`suggest`函数。每次用户键入输入字符时都会调用该闭包。闭包应该接受一个包含用户到目前为止输入的字符串参数，并返回一个用于自动完成的选项数组：

```php
$name = suggest(
    label: 'What is your name?',
    options: fn ($value) => collect(['Taylor', 'Dayle'])
        ->filter(fn ($name) => Str::contains($name, $value, ignoreCase: true))
);
```

您还可以包含占位符文本、默认值和信息提示：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    placeholder: 'E.g. Taylor',
    default: $user?->name,
    hint: 'This will be displayed on your profile.'
);
```

<a name="suggest-info"></a>
#### 次要信息

`info`参数可用于显示有关当前突出显示选项的附加信息。当提供闭包时，它将接收当前突出显示的选项的值，并应返回一个字符串或`null`：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    info: fn (string $value) => match ($value) {
        'Taylor' => 'Administrator',
        'Dayle' => 'Contributor',
        default => null,
    }
);
```

<a name="suggest-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    required: 'Your name is required.'
);
```

<a name="suggest-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    validate: fn (string $value) => match (true) {
        strlen($value) < 3 => 'The name must be at least 3 characters.',
        strlen($value) > 255 => 'The name must not exceed 255 characters.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

或者，您也可以利用Laravel的[验证者](/docs/{{version}}/validation)的力量。为此，请向`validate`参数提供一个包含属性名称和所需验证规则的数组：

```php
$name = suggest(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle'],
    validate: ['name' => 'required|min:3|max:255']
);
```

<a name="search"></a>
### 搜索

如果有很多选项供用户选择，`search`功能允许用户在使用箭头键选择选项之前键入搜索查询来过滤结果：

```php
use function Laravel\Prompts\search;

$id = search(
    label: 'Search for the user that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : []
);
```

闭包将接收用户迄今为止输入的文本，并且必须返回一个选项数组。如果返回关联数组，则将返回所选选项的键，否则将返回其值。

当过滤要返回值的数组时，应使用`array_values`函数或`values`Collection 方法来确保数组不会关联：

```php
$names = collect(['Taylor', 'Abigail']);

$selected = search(
    label: 'Search for the user that should receive the mail',
    options: fn (string $value) => $names
        ->filter(fn ($name) => Str::contains($name, $value, ignoreCase: true))
        ->values()
        ->all(),
);
```

您还可以包含占位符文本和信息提示：

```php
$id = search(
    label: 'Search for the user that should receive the mail',
    placeholder: 'E.g. Taylor Otwell',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    hint: 'The user will receive an email immediately.'
);
```

在列表开始滚动之前，最多会显示五个选项。您可以通过传递`scroll`参数来自定义它：

```php
$id = search(
    label: 'Search for the user that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    scroll: 10
);
```

<a name="search-info"></a>
#### 次要信息

`info`参数可用于显示有关当前突出显示选项的附加信息。当提供闭包时，它将接收当前突出显示的选项的值，并应返回一个字符串或`null`：

```php
$id = search(
    label: 'Search for the user that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    info: fn (int $userId) => User::find($userId)?->email
);
```

<a name="search-validation"></a>
#### 额外验证

如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$id = search(
    label: 'Search for the user that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    validate: function (int|string $value) {
        $user = User::findOrFail($value);

        if ($user->opted_out) {
            return 'This user has opted-out of receiving mail.';
        }
    }
);
```

如果`options`闭包返回一个关联数组，则闭包将接收所选的键，否则将接收所选的值。闭包可能会返回错误消息，或者如果验证通过则返回`null`。

<a name="multisearch"></a>
### 多重搜索

如果您有很多可搜索选项并且需要用户能够选择多个项目，则`multisearch`功能允许用户在使用箭头键和空格键选择选项之前键入搜索查询来过滤结果：

```php
use function Laravel\Prompts\multisearch;

$ids = multisearch(
    'Search for users who should receive the mail',
    fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : []
);
```

闭包将接收用户迄今为止输入的文本，并且必须返回一个选项数组。如果返回关联数组，则将返回所选选项的键；否则，将返回它们的值。

当过滤要返回值的数组时，应使用`array_values`函数或`values`Collection 方法来确保数组不会关联：

```php
$names = collect(['Taylor', 'Abigail']);

$selected = multisearch(
    label: 'Search for users who should receive the mail',
    options: fn (string $value) => $names
        ->filter(fn ($name) => Str::contains($name, $value, ignoreCase: true))
        ->values()
        ->all(),
);
```

您还可以包含占位符文本和信息提示：

```php
$ids = multisearch(
    label: 'Search for users who should receive the mail',
    placeholder: 'E.g. Taylor Otwell',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    hint: 'The user will receive an email immediately.'
);
```

在列表开始滚动之前，最多会显示五个选项。您可以通过提供`scroll`参数来自定义它：

```php
$ids = multisearch(
    label: 'Search for the users that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    scroll: 10
);
```

<a name="multisearch-info"></a>
#### 次要信息

`info`参数可用于显示有关当前突出显示选项的附加信息。当提供闭包时，它将接收当前突出显示的选项的值，并应返回一个字符串或`null`：

```php
$ids = multisearch(
    label: 'Search for the users that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    info: fn (int $userId) => User::find($userId)?->email
);
```

<a name="multisearch-required"></a>
#### 需要一个值

默认情况下，用户可以选择零个或多个选项。您可以传递`required`参数来强制执行一个或多个选项：

```php
$ids = multisearch(
    label: 'Search for the users that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    required: true
);
```

如果您想自定义验证消息，您还可以向`required`参数提供一个字符串：

```php
$ids = multisearch(
    label: 'Search for the users that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    required: 'You must select at least one user.'
);
```

<a name="multisearch-validation"></a>
#### 额外验证

如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$ids = multisearch(
    label: 'Search for the users that should receive the mail',
    options: fn (string $value) => strlen($value) > 0
        ? User::whereLike('name', "%{$value}%")->pluck('name', 'id')->all()
        : [],
    validate: function (array $values) {
        $optedOut = User::whereLike('name', '%a%')->findMany($values);

        if ($optedOut->isNotEmpty()) {
            return $optedOut->pluck('name')->join(', ', ', and ').' have opted out.';
        }
    }
);
```

如果`options`闭包返回一个关联数组，那么该闭包将接收选定的键；否则，它将收到选定的值。闭包可能会返回错误消息，或者如果验证通过则返回`null`。

<a name="pause"></a>
### 暂停

`pause`功能可用于向用户显示信息文本，并等待他们通过按 Enter / Return 键确认其希望继续：

```php
use function Laravel\Prompts\pause;

pause('Press ENTER to continue.');
```

<a name="autocomplete"></a>
### 自动完成

`autocomplete`函数可用于为可能的选择提供内联自动完成。当用户键入时，与其输入相匹配的建议将显示为幽灵文本，可以通过按`Tab`或向右箭头键接受：

```php
use function Laravel\Prompts\autocomplete;

$name = autocomplete(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle', 'Jess', 'Nuno', 'Tim']
);
```

您还可以包含占位符文本、默认值和信息提示：

```php
$name = autocomplete(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle', 'Jess', 'Nuno', 'Tim'],
    placeholder: 'E.g. Taylor',
    default: $user?->name,
    hint: 'Use tab to accept, up/down to cycle.'
);
```

<a name="autocomplete-closure"></a>
#### 动态选项

您还可以传递一个闭包来根据用户的输入动态生成选项。每次用户键入一个字符时都会调用该闭包，并且应该返回一个自动完成选项的数组：

```php
$file = autocomplete(
    label: 'Which file?',
    options: fn (string $value) => collect($files)
        ->filter(fn ($file) => str_starts_with(strtolower($file), strtolower($value)))
        ->values()
        ->all(),
);
```

<a name="autocomplete-required"></a>
#### 所需值

如果需要输入值，可以传递`required`参数：

```php
$name = autocomplete(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle', 'Jess', 'Nuno', 'Tim'],
    required: true
);
```

如果您想自定义验证消息，您还可以传递一个字符串：

```php
$name = autocomplete(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle', 'Jess', 'Nuno', 'Tim'],
    required: 'Your name is required.'
);
```

<a name="autocomplete-validation"></a>
#### 额外验证

最后，如果您想执行额外的验证逻辑，您可以将闭包传递给`validate`参数：

```php
$name = autocomplete(
    label: 'What is your name?',
    options: ['Taylor', 'Dayle', 'Jess', 'Nuno', 'Tim'],
    validate: fn (string $value) => match (true) {
        strlen($value) < 3 => 'The name must be at least 3 characters.',
        strlen($value) > 255 => 'The name must not exceed 255 characters.',
        default => null
    }
);
```

闭包将接收已输入的值，并可能返回错误消息，如果验证通过，则返回`null`。

<a name="transforming-input-before-validation"></a>
## 验证前转换输入

有时您可能希望在验证发生之前转换提示输入。例如，您可能希望从任何提供的字符串中删除空格。为了实现这一点，许多提示函数提供了一个`transform`参数，它接受一个闭包：

```php
$name = text(
    label: 'What is your name?',
    transform: fn (string $value) => trim($value),
    validate: fn (string $value) => match (true) {
        strlen($value) < 3 => 'The name must be at least 3 characters.',
        strlen($value) > 255 => 'The name must not exceed 255 characters.',
        default => null
    }
);
```

<a name="forms"></a>
## 表单

通常，您会看到多个按顺序显示的提示，以便在执行其他操作之前收集信息。您可以使用`form`功能创建一组提示以供用户完成：

```php
use function Laravel\Prompts\form;

$responses = form()
    ->text('What is your name?', required: true)
    ->password('What is your password?', validate: ['password' => 'min:8'])
    ->confirm('Do you accept the terms?')
    ->submit();
```

`submit`方法将返回一个数字索引数组，其中包含表单提示的所有响应。但是，您可以通过`name`参数为每个提示提供名称。当提供名称时，可以通过该名称访问命名提示的响应：

```php
use App\Models\User;
use function Laravel\Prompts\form;

$responses = form()
    ->text('What is your name?', required: true, name: 'name')
    ->password(
        label: 'What is your password?',
        validate: ['password' => 'min:8'],
        name: 'password'
    )
    ->confirm('Do you accept the terms?')
    ->submit();

User::create([
    'name' => $responses['name'],
    'password' => $responses['password'],
]);
```

使用`form`功能的主要好处是用户能够使用`CTRL + U`返回到表单中先前的提示。这允许用户修复错误或更改选择，而无需取消并重新启动整个表单。

如果您需要对表单中的提示进行更精细的控制，您可以调用`add`方法，而不是直接调用提示函数之一。 `add`方法传递用户之前提供的所有响应：

```php
use function Laravel\Prompts\form;
use function Laravel\Prompts\outro;
use function Laravel\Prompts\text;

$responses = form()
    ->text('What is your name?', required: true, name: 'name')
    ->add(function ($responses) {
        return text("How old are you, {$responses['name']}?");
    }, name: 'age')
    ->submit();

outro("Your name is {$responses['name']} and you are {$responses['age']} years old.");
```

<a name="informational-messages"></a>
## 信息性消息

`note`、`info`、`warning`、`error`和`alert`功能可用于显示信息消息：

```php
use function Laravel\Prompts\info;

info('Package installed successfully.');
```

<a name="callouts"></a>
## 标注

`callout`功能显示带有标签和内容的盒装消息。标注对于显示应该突出的重要信息非常有用，例如部署摘要、错误详细信息或状态更新：

```php
use function Laravel\Prompts\callout;

callout(
    label: 'Environment Configured',
    content: 'Your application is running in production mode with 4 workers.',
);
```

您可以传递`warning`或`error`作为`type`参数来更改标注的视觉样式：

```php
callout(
    label: 'Deprecation Notice',
    content: 'The `--prefer-stable` flag will be removed in v4.0. Use `--stability=stable` instead.',
    type: 'warning',
);

callout(
    label: 'Database Connection Failed',
    content: 'Could not connect to MySQL on 127.0.0.1:3306.',
    type: 'error',
);
```

`info`参数向标注添加页脚行，这对于显示 ID 或时间戳等元数据很有用：

```php
callout(
    label: 'Deployment Summary',
    content: 'Your application was deployed to production.',
    info: 'deploy-id: d4f8a2c',
);
```

<a name="callout-rich-content"></a>
#### 内容丰富

您可以传递字符串和元素数组来构建丰富的结构化标注，而不是传递字符串。 `Element`类提供了用于创建标题、项目符号列表、编号列表、键值列表和链接的工厂方法：

```php
use Laravel\Prompts\Elements\Element;

use function Laravel\Prompts\callout;

callout('Deployment Summary', [
    'Your application was deployed to production at 2024-03-15 14:32 UTC.',
    Element::heading('What Changed'),
    Element::bulletedList([
        'Migrated 3 pending database migrations',
        'Cleared and rebuilt route cache',
        'Restarted 4 queue workers',
    ]),
    Element::heading('Next Steps'),
    Element::numberedList([
        'Verify the health check endpoint at /up',
        'Monitor error rates for the next 15 minutes',
        'Confirm background jobs are processing',
    ]),
]);
```

您也可以使用`Element::keyValueList`来显示标记数据：

```php
callout('Database Connection Failed', [
    'Could not connect to the database server.',
    Element::keyValueList([
        'Host' => '127.0.0.1',
        'Port' => '3306',
        'Database' => 'forge',
        'Status' => 'Connection refused',
    ]),
], type: 'error');
```

`Element::link`方法在支持[OSC 8](https://gist.github.com/egmontkob/eb114294efbcd5adb1944c9f3cb5feda)的终端中创建可点击的超链接。您可以单独提供 URL，也可以提供带有自定义标签的 URL：

```php
callout('Server Health Check', [
    'Multiple services are reporting degraded performance.',
    Element::heading('Affected Services'),
    'Look here: '.Element::link('https://example.com/health', 'Health Dashboard'),
    Element::link('https://example.com/health'),
]);
```

如果未提供标签，则 URL 本身将显示为链接文本。

<a name="tables"></a>
## 数据表

`table`功能可以轻松显示多行多列数据。您所需要做的就是提供表的列名称和数据：

```php
use function Laravel\Prompts\table;

table(
    headers: ['Name', 'Email'],
    rows: User::all(['name', 'email'])->toArray()
);
```

<a name="spin"></a>
## 旋转

`spin`函数在执行指定的回调时显示一个微调器以及一条可选消息。它用于指示正在进行的进程并在完成时返回回调的结果：

```php
use function Laravel\Prompts\spin;

$response = spin(
    callback: fn () => Http::get('http://example.com'),
    message: 'Fetching response...'
);
```

> [!WARNING]
> `spin`功能需要[PCNTL](https://www.php.net/manual/en/book.pcntl.php) PHP扩展来为旋转器设置动画。当此扩展不可用时，将出现微调器的静态版本。

<a name="progress"></a>
## 进度条

对于长时间运行的任务，显示进度条以告知用户任务的完成程度会很有帮助。使用`progress`函数，Laravel将显示一个进度条，并将每次迭代的进度推进到给定的可迭代值：

```php
use function Laravel\Prompts\progress;

$users = progress(
    label: 'Updating users',
    steps: User::all(),
    callback: fn ($user) => $this->performTask($user)
);
```

`progress`函数的作用类似于映射函数，它将返回一个数组，其中包含回调每次迭代的返回值。

回调还可以接受`Laravel\Prompts\Progress`实例，允许您在每次迭代时修改标签和提示：

```php
$users = progress(
    label: 'Updating users',
    steps: User::all(),
    callback: function ($user, $progress) {
        $progress
            ->label("Updating {$user->name}")
            ->hint("Created on {$user->created_at}");

        return $this->performTask($user);
    },
    hint: 'This may take some time.'
);
```

有时，您可能需要更多地手动控制进度条的前进方式。首先，定义流程将迭代的步骤总数。然后，处理完每一项后，通过`advance`方法前进进度条：

```php
$progress = progress(label: 'Updating users', steps: 10);

$users = User::all();

$progress->start();

foreach ($users as $user) {
    $this->performTask($user);

    $progress->advance();
}

$progress->finish();
```

<a name="task"></a>
## 任务

`task`函数在执行给定回调时显示带有旋转器和滚动实时输出区域的标记任务。它非常适合包装长时间运行的流程（例如依赖项安装或部署脚本），提供对正在发生的情况的实时可见性：

```php
use function Laravel\Prompts\task;

task(
    label: 'Installing dependencies',
    callback: function ($logger) {
        // Long-running process...
    }
);
```

回调接收一个`Logger`实例，您可以使用该实例在任务的输出区域中显示日志行、状态消息和流文本。

> [!WARNING]
> `task`功能需要[PCNTL](https://www.php.net/manual/en/book.pcntl.php) PHP扩展来为旋转器设置动画。当此扩展不可用时，将显示任务的静态版本。

<a name="task-logging"></a>
#### 测井线

`line`方法将单个日志行写入任务的滚动输出区域：

```php
task(
    label: 'Installing dependencies',
    callback: function ($logger) {
        $logger->line('Resolving packages...');
        // ...
        $logger->line('Downloading laravel/framework');
        // ...
    }
);
```

<a name="task-status-messages"></a>
#### 状态消息

您可以使用`success`、`warning`、`error`方法来显示状态信息。这些在滚动日志区域上方显示为稳定的突出显示消息：

```php
task(
    label: 'Deploying application',
    callback: function ($logger) {
        $logger->line('Pulling latest changes...');
        // ...
        $logger->success('Changes pulled!');

        $logger->line('Running migrations...');
        // ...
        $logger->warning('No new migrations to run.');

        $logger->line('Clearing cache...');
        // ...
        $logger->success('Cache cleared!');
    }
);
```

<a name="task-label"></a>
#### 更新标签

`label`方法允许您在任务运行时更新任务的标签：

```php
task(
    label: 'Starting deployment...',
    callback: function ($logger) {
        $logger->label('Pulling latest changes...');
        // ...
        $logger->label('Running migrations...');
        // ...
        $logger->label('Clearing cache...');
        // ...
    }
);
```

<a name="task-sub-label"></a>
#### 显示子标签

`subLabel`方法在任务主标签下方显示一条暗线，这对于传达短暂状态（例如当前正在进行的步骤）非常有用。传递一个空字符串来清除子标签：

```php
task(
    label: 'Deploying',
    callback: function ($logger) {
        $logger->subLabel('Building assets...');
        // ...
        $logger->subLabel('Running migrations...');
        // ...
        $logger->subLabel('');
    }
);
```

您还可以通过`subLabel`参数提供初始子标签：

```php
task(
    label: 'Deploying',
    callback: function ($logger) {
        // ...
    },
    subLabel: 'Preparing...'
);
```

<a name="task-streaming"></a>
#### 流文本

对于增量产生输出的过程，例如人工智能生成的响应，`partial`方法允许您逐字或逐块地传输文本。流完成后，调用`commitPartial`完成输出：

```php
task(
    label: 'Generating response...',
    callback: function ($logger) {
        foreach ($words as $word) {
            $logger->partial($word . ' ');
        }

        $logger->commitPartial();
    }
);
```

<a name="task-limit"></a>
#### 自定义输出限制

默认情况下，任务最多显示 10 行滚动输出。您可以通过`limit`参数自定义它：

```php
task(
    label: 'Installing dependencies',
    callback: function ($logger) {
        // ...
    },
    limit: 20
);
```

<a name="task-keep-summary"></a>
#### 保留摘要

默认情况下，一旦回调完成，任务的输出就会被删除。如果您想在任务完成后在屏幕上保留状态消息，您可以传递`keepSummary`参数：

```php
task(
    label: 'Deploying',
    callback: function ($logger) {
        $logger->success('Assets built');
        // ...
        $logger->success('Migrations complete');
    },
    keepSummary: true,
);
```

<a name="stream"></a>
## 串流

`stream`函数显示流入终端的文本，非常适合显示人工智能生成的内容或增量到达的任何文本：

```php
use function Laravel\Prompts\stream;

$stream = stream();

foreach ($words as $word) {
    $stream->append($word . ' ');
    usleep(25_000); // Simulate delay between chunks...
}

$stream->close();
```

`append`方法将文本添加到流中，并呈现逐渐淡入的效果。当所有内容都流完后，调用`close`方法完成输出并恢复游标。

<a name="terminal-title"></a>
## 终端标题

`title`函数更新用户终端窗口或选项卡的标题：

```php
use function Laravel\Prompts\title;

title('Installing Dependencies');
```

要将终端标题重置回默认值，请传递一个空字符串：

```php
title('');
```

<a name="clear"></a>
## 清除终端

`clear`函数可用于清除用户终端：

```php
use function Laravel\Prompts\clear;

clear();
```

<a name="terminal-considerations"></a>
## 终端注意事项

<a name="terminal-width"></a>
#### 端子宽度

如果任何标签、选项或验证消息的长度超过用户终端中的“列”数，它将被自动截断以适应。如果您的用户可能使用较窄的终端，请考虑最小化这些字符串的长度。通常安全的最大长度是 74 个字符，以支持 80 个字符的终端。

<a name="terminal-height"></a>
#### 端子高度

对于任何接受`scroll`参数的提示，配置的值将自动减小以适应用户终端的高度，包括验证消息的空间。

<a name="fallbacks"></a>
## 不支持的环境和后备

Laravel 提示支持带有 WSL 的 macOS、Linux 和 Windows。由于PHP的 Windows 版本的限制，目前无法在 WSL 之外的 Windows 上使用Laravel提示。

因此，Laravel提示支持回退到[Symfony 控制台提问助手](https://symfony.com/doc/current/components/console/helpers/questionhelper.html)等替代实现。

> [!NOTE]
> 当将Laravel提示与Laravel框架一起使用时，已为您配置了每个提示的后备，并将在不受支持的环境中自动启用。

<a name="fallback-conditions"></a>
#### 回退条件

如果您不使用Laravel或者需要自定义使用回退行为时，您可以将布尔值传递给`Prompt`类上的`fallbackWhen`静态方法：

```php
use Laravel\Prompts\Prompt;

Prompt::fallbackWhen(
    ! $input->isInteractive() || windows_os() || app()->runningUnitTests()
);
```

<a name="fallback-behavior"></a>
#### 回退行为

如果您不使用Laravel或者需要自定义回退行为，您可以将闭包传递给每个提示类上的`fallbackUsing`静态方法：

```php
use Laravel\Prompts\TextPrompt;
use Symfony\Component\Console\Question\Question;
use Symfony\Component\Console\Style\SymfonyStyle;

TextPrompt::fallbackUsing(function (TextPrompt $prompt) use ($input, $output) {
    $question = (new Question($prompt->label, $prompt->default ?: null))
        ->setValidator(function ($answer) use ($prompt) {
            if ($prompt->required && $answer === null) {
                throw new \RuntimeException(
                    is_string($prompt->required) ? $prompt->required : 'Required.'
                );
            }

            if ($prompt->validate) {
                $error = ($prompt->validate)($answer ?? '');

                if ($error) {
                    throw new \RuntimeException($error);
                }
            }

            return $answer;
        });

    return (new SymfonyStyle($input, $output))
        ->askQuestion($question);
});
```

必须为每个提示类别单独配置后备。闭包将接收提示类的实例，并且必须返回提示的适当类型。

<a name="testing"></a>
## 测试

Laravel提供了多种方法来测试您的命令是否显示预期的提示信息：

```php tab=Pest
test('report generation', function () {
    $this->artisan('report:generate')
        ->expectsPromptsInfo('Welcome to the application!')
        ->expectsPromptsWarning('This action cannot be undone')
        ->expectsPromptsError('Something went wrong')
        ->expectsPromptsAlert('Important notice!')
        ->expectsPromptsIntro('Starting process...')
        ->expectsPromptsOutro('Process completed!')
        ->expectsPromptsTable(
            headers: ['Name', 'Email'],
            rows: [
                ['Taylor Otwell', 'taylor@example.com'],
                ['Jason Beggs', 'jason@example.com'],
            ]
        )
        ->assertExitCode(0);
});
```

```php tab=PHPUnit
public function test_report_generation(): void
{
    $this->artisan('report:generate')
        ->expectsPromptsInfo('Welcome to the application!')
        ->expectsPromptsWarning('This action cannot be undone')
        ->expectsPromptsError('Something went wrong')
        ->expectsPromptsAlert('Important notice!')
        ->expectsPromptsIntro('Starting process...')
        ->expectsPromptsOutro('Process completed!')
        ->expectsPromptsTable(
            headers: ['Name', 'Email'],
            rows: [
                ['Taylor Otwell', 'taylor@example.com'],
                ['Jason Beggs', 'jason@example.com'],
            ]
        )
        ->assertExitCode(0);
}
```
