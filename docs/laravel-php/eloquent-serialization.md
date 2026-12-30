# 序列化

- [简介](#introduction)
- [序列化模型和集合](#serializing-models-and-collections)
    - [序列化为数组](#serializing-to-arrays)
    - [序列化为 JSON](#serializing-to-json)
- [从 JSON 中隐藏属性](#hiding-attributes-from-json)
- [将值附加到 JSON](#appending-values-to-json)
- [日期序列化](#date-serialization)

<a name="introduction"></a>
## 简介

使用Laravel构建 API 时，您经常需要将模型和关系转换为数组或 JSON。 Eloquent包括进行这些转换的便捷方法，以及控制哪些属性包含在模型的序列化表示中。

> [!NOTE]
> 要以更强大的方式处理Eloquent模型和集合 JSON 序列化，请查看[Eloquent API资源](/docs/{{version}}/eloquent-resources)上的文档。

<a name="serializing-models-and-collections"></a>
## 序列化模型和集合

<a name="serializing-to-arrays"></a>
### 序列化为数组

要将模型及其加载的[关系](/docs/{{version}}/eloquent-relationships)转换为数组，应该使用`toArray`方法。该方法是递归的，因此所有属性和所有关系（包括关系的关系）都会转换为数组：

```php
use App\Models\User;

$user = User::with('roles')->first();

return $user->toArray();
```

`attributesToArray`方法可用于将模型的属性转换为数组，但不能将其关系转换为数组：

```php
$user = User::first();

return $user->attributesToArray();
```

您还可以通过调用集合实例上的`toArray`方法将整个[收藏品](/docs/{{version}}/eloquent-collections)个模型转换为数组：

```php
$users = User::all();

return $users->toArray();
```

<a name="serializing-to-json"></a>
### 序列化为 JSON

要将模型转换为JSON，应该使用`toJson`方法。与`toArray`一样，`toJson`方法是递归的，因此所有属性和关系都会转换为 JSON。您还可以指定任何 JSON 编码选项[支持PHP](https://secure.php.net/manual/en/function.json-encode.php)：

```php
use App\Models\User;

$user = User::find(1);

return $user->toJson();

return $user->toJson(JSON_PRETTY_PRINT);
```

或者，您可以将模型或集合转换为字符串，这将自动调用模型或集合上的`toJson`方法：

```php
return (string) User::find(1);
```

由于模型和集合在转换为字符串时会转换为 JSON，因此您可以直接从应用程序的路由或控制器返回Eloquent个对象。当从路由或控制器返回时，Laravel将自动将Eloquent模型和集合序列化为 JSON：

```php
Route::get('/users', function () {
    return User::all();
});
```

<a name="relationships"></a>
#### 人际关系

当Eloquent模型转换为 JSON 时，其加载的关系将自动作为属性包含在 JSON 对象上。此外，虽然Eloquent关系方法是使用“驼峰式命名法”方法名称定义的，但关系的 JSON 属性将是“蛇形命名法”。

<a name="hiding-attributes-from-json"></a>
## 从 JSON 中隐藏属性

有时您可能希望限制模型数组或 JSON 表示中包含的属性，例如密码。为此，您可以在模型上使用`Hidden`属性。 `Hidden`属性中列出的属性将不会包含在模型的序列化表示中：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Model;

#[Hidden(['password'])]
class User extends Model
{
    // ...
}
```


> [!NOTE]
> 要隐藏关系，请将关系的方法名称添加到Eloquent模型的`Hidden`属性中。

或者，您可以使用`Visible`属性来定义应包含在模型的数组和 JSON 表示中的属性的“允许列表”。当模型转换为数组或 JSON 时，`Visible`属性中不存在的所有属性都将被隐藏：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Visible;
use Illuminate\Database\Eloquent\Model;

#[Visible(['first_name', 'last_name'])]
class User extends Model
{
    // ...
}
```

<a name="temporarily-modifying-attribute-visibility"></a>
#### 临时修改属性可见性

如果您想让一些通常隐藏的属性在给定的模型实例上可见，您可以使用`makeVisible`或`mergeVisible`方法。 `makeVisible`方法返回模型实例：

```php
return $user->makeVisible('attribute')->toArray();

return $user->mergeVisible(['name', 'email'])->toArray();
```

同样，如果你想隐藏一些通常可见的属性，你可以使用`makeHidden`或`mergeHidden`方法：

```php
return $user->makeHidden('attribute')->toArray();

return $user->mergeHidden(['name', 'email'])->toArray();
```

如果你想暂时覆盖所有可见或隐藏的属性，可以分别使用`setVisible`和`setHidden`方法：

```php
return $user->setVisible(['id', 'name'])->toArray();

return $user->setHidden(['email', 'password', 'remember_token'])->toArray();
```

<a name="appending-values-to-json"></a>
## 将值附加到 JSON

有时，在将模型转换为数组或 JSON 时，您可能希望添加数据库中没有相应列的属性。为此，首先为该值定义一个[存取器](/docs/{{version}}/eloquent-mutators)：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Determine if the user is an administrator.
     */
    protected function isAdmin(): Attribute
    {
        return new Attribute(
            get: fn () => 'yes',
        );
    }
}
```

如果您希望访问器始终附加到模型的数组和 JSON 表示形式中，您可以在模型上使用`Appends`属性。请注意，属性名称通常使用其“蛇形命名法”序列化表示来引用，即使访问器的PHP方法是使用“驼峰命名法”定义的：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Appends;
use Illuminate\Database\Eloquent\Model;

#[Appends(['is_admin'])]
class User extends Model
{
    // ...
}
```

将属性添加到`appends`列表后，它将包含在模型的数组和 JSON 表示中。 `appends`数组中的属性也将遵循模型上配置的`visible`和`hidden`设置。

<a name="appending-at-run-time"></a>
#### 在运行时追加

在运行时，您可以使用`append`或`mergeAppends`方法指示模型实例附加附加属性。或者，您可以使用`setAppends`方法覆盖给定模型实例的整个附加属性数组：

```php
return $user->append('is_admin')->toArray();

return $user->mergeAppends(['is_admin', 'status'])->toArray();

return $user->setAppends(['is_admin'])->toArray();
```

同样，如果您想从模型中删除所有附加属性，您可以使用`withoutAppends`方法：

```php
return $user->withoutAppends()->toArray();
```

<a name="date-serialization"></a>
## 日期序列化

<a name="customizing-the-default-date-format"></a>
#### 自定义默认日期格式

您可以通过覆盖`serializeDate`方法来自定义默认的序列化格式。此方法不会影响日期在数据库中存储的格式：

```php
/**
 * Prepare a date for array / JSON serialization.
 */
protected function serializeDate(DateTimeInterface $date): string
{
    return $date->format('Y-m-d');
}
```

<a name="customizing-the-date-format-per-attribute"></a>
#### 自定义每个属性的日期格式

您可以通过在模型的[强制转换声明](/docs/{{version}}/eloquent-mutators#attribute-casting)中指定日期格式来自定义各个Eloquent日期属性的序列化格式：

```php
protected function casts(): array
{
    return [
        'birthday' => 'date:Y-m-d',
        'joined_at' => 'datetime:Y-m-d H:00',
    ];
}
```
