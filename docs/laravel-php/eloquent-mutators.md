# 修改器与类型转换

- [简介](#introduction)
- [访问器和修改器](#accessors-and-mutators)
    - [定义访问器](#defining-an-accessor)
    - [定义一个变异器](#defining-a-mutator)
- [属性类型转换](#attribute-casting)
    - [数组和 JSON 转换](#array-and-json-casting)
    - [向量类型转换](#vector-casting)
    - [二进制类型转换](#binary-casting)
    - [日期投射](#date-casting)
    - [枚举类型转换](#enum-casting)
    - [加密类型转换](#encrypted-casting)
    - [查询时间投射](#query-time-casting)
- [定制演员](#custom-casts)
    - [值对象转换](#value-object-casting)
    - [数组/JSON序列化](#array-json-serialization)
    - [入境选角](#inbound-casting)
    - [类型转换参数](#cast-parameters)
    - [比较演员值](#comparing-cast-values)
    - [浇注料](#castables)

<a name="introduction"></a>
## 简介

访问器、修改器和属性转换允许您在模型实例上检索或设置属性值时转换Eloquent属性值。例如，您可能希望使用[Laravel 加密器](/docs/{{version}}/encryption)对存储在数据库中的值进行加密，然后在Eloquent模型上访问该属性时自动解密该属性。或者，您可能希望在通过Eloquent模型访问存储在数据库中的 JSON 字符串时将其转换为数组。

<a name="accessors-and-mutators"></a>
## 访问器和修改器

<a name="defining-an-accessor"></a>
### 定义访问器

访问器在被访问时会转换Eloquent属性值。要定义访问器，请在模型上创建一个受保护的方法来表示可访问的属性。如果适用，此方法名称应对应于真实基础模型属性/数据库列的“驼峰式”表示形式。

在此示例中，我们将为`first_name`属性定义一个访问器。当试图检索`first_name`属性的值时，访问器将自动被Eloquent调用。所有属性访问器/修改器方法必须声明返回类型提示`Illuminate\Database\Eloquent\Casts\Attribute`：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Get the user's first name.
     */
    protected function firstName(): Attribute
    {
        return Attribute::make(
            get: fn (string $value) => ucfirst($value),
        );
    }
}
```

所有访问器方法都返回一个`Attribute`实例，该实例定义如何访问属性以及（可选）如何改变属性。在此示例中，我们仅定义如何访问属性。为此，我们将`get`参数提供给`Attribute`类构造函数。

正如您所看到的，列的原始值被传递给访问器，允许您操作并返回该值。要访问访问器的值，您可以简单地访问模型实例上的`first_name`属性：

```php
use App\Models\User;

$user = User::find(1);

$firstName = $user->first_name;
```

> [!NOTE]
> 如果您希望将这些计算值添加到模型的数组/JSON 表示中，[你需要附加它们](/docs/{{version}}/eloquent-serialization#appending-values-to-json)。

<a name="building-value-objects-from-multiple-attributes"></a>
#### 从多个属性构建值对象

有时，您的访问者可能需要将多个模型属性转换为单个“值对象”。为此，您的`get`闭包可以接受第二个参数`$attributes`，该参数将自动提供给闭包，并将包含模型所有当前属性的数组：

```php
use App\Support\Address;
use Illuminate\Database\Eloquent\Casts\Attribute;

/**
 * Interact with the user's address.
 */
protected function address(): Attribute
{
    return Attribute::make(
        get: fn (mixed $value, array $attributes) => new Address(
            $attributes['address_line_one'],
            $attributes['address_line_two'],
        ),
    );
}
```

<a name="accessor-caching"></a>
#### 访问器缓存

从访问器返回值对象时，对值对象所做的任何更改都将在保存模型之前自动同步回模型。这是可能的，因为Eloquent保留访问器返回的实例，因此每次调用访问器时它都可以返回相同的实例：

```php
use App\Models\User;

$user = User::find(1);

$user->address->lineOne = 'Updated Address Line 1 Value';
$user->address->lineTwo = 'Updated Address Line 2 Value';

$user->save();
```

但是，您有时可能希望为字符串和布尔值等原始值启用缓存，特别是如果它们是计算密集型的。为此，您可以在定义访问器时调用`shouldCache`方法：

```php
protected function hash(): Attribute
{
    return Attribute::make(
        get: fn (string $value) => bcrypt(gzuncompress($value)),
    )->shouldCache();
}
```

如果你想禁用属性的对象缓存行为，可以在定义属性时调用`withoutObjectCaching`方法：

```php
/**
 * Interact with the user's address.
 */
protected function address(): Attribute
{
    return Attribute::make(
        get: fn (mixed $value, array $attributes) => new Address(
            $attributes['address_line_one'],
            $attributes['address_line_two'],
        ),
    )->withoutObjectCaching();
}
```

<a name="defining-a-mutator"></a>
### 定义一个变异器

修改器在设置时会转换Eloquent属性值。要定义变异器，您可以在定义属性时提供`set`参数。让我们为`first_name`属性定义一个变异器。当我们尝试设置模型上的`first_name`属性的值时，这个变异器将被自动调用：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Interact with the user's first name.
     */
    protected function firstName(): Attribute
    {
        return Attribute::make(
            get: fn (string $value) => ucfirst($value),
            set: fn (string $value) => strtolower($value),
        );
    }
}
```

变异器闭包将接收在属性上设置的值，允许您操作该值并返回操作后的值。要使用我们的变异器，我们只需要在Eloquent模型上设置`first_name`属性：

```php
use App\Models\User;

$user = User::find(1);

$user->first_name = 'Sally';
```

在此示例中，将使用值`Sally`调用`set`回调。然后，变异器会将`strtolower`函数应用于该名称，并将其结果值设置在模型的内部`$attributes`数组中。

<a name="mutating-multiple-attributes"></a>
#### 改变多个属性

有时，您的变异器可能需要在底层模型上设置多个属性。为此，您可以从`set`闭包返回一个数组。数组中的每个键应对应于与模型关联的基础属性/数据库列：

```php
use App\Support\Address;
use Illuminate\Database\Eloquent\Casts\Attribute;

/**
 * Interact with the user's address.
 */
protected function address(): Attribute
{
    return Attribute::make(
        get: fn (mixed $value, array $attributes) => new Address(
            $attributes['address_line_one'],
            $attributes['address_line_two'],
        ),
        set: fn (Address $value) => [
            'address_line_one' => $value->lineOne,
            'address_line_two' => $value->lineTwo,
        ],
    );
}
```

<a name="attribute-casting"></a>
## 属性类型转换

属性转换提供类似于访问器和修改器的功能，而不需要您在模型上定义任何其他方法。相反，模型的`casts`方法提供了一种将属性转换为常见数据类型的便捷方法。

`casts`方法应该返回一个数组，其中键是要转换的属性的名称，值是您希望将列转换为的类型。支持的演员类型有：

<div class="content-list" markdown="1">

- `array`
- `AsFluent::class`
- `AsStringable::class`
- `AsUri::class`
- `AsVector::class`
- `boolean`
- `collection`
- `date`
- `datetime`
- `immutable_date`
- `immutable_datetime`
- <code>十进制：<精度></code>
- `double`
- `encrypted`
- `encrypted:array`
- `encrypted:collection`
- `encrypted:object`
- `float`
- `hashed`
- `integer`
- `object`
- `real`
- `string`
- `timestamp`

</div>

为了演示属性转换，我们将`is_admin`属性转换为布尔值，该属性以整数（`0`或`1`）形式存储在我们的数据库中：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'is_admin' => 'boolean',
        ];
    }
}
```

定义转换后，当您访问`is_admin`属性时，它总是会转换为布尔值，即使底层值作为整数存储在数据库中：

```php
$user = App\Models\User::find(1);

if ($user->is_admin) {
    // ...
}
```

如果需要在运行时添加新的临时转换，可以使用`mergeCasts`方法。这些强制转换定义将添加到模型上已定义的任何强制转换中：

```php
$user->mergeCasts([
    'is_admin' => 'integer',
    'options' => 'object',
]);
```

> [!WARNING]
> 属性为`null`的不会施放。此外，您永远不应该定义与关系同名的转换（或属性），也不应该将转换分配给模型的主键。

<a name="stringable-casting"></a>
#### 转换为 Stringable 对象

您可以使用`Illuminate\Database\Eloquent\Casts\AsStringable`转换类将模型属性转换为[链式 Illuminate\Support\Stringable 对象](/docs/{{version}}/strings#fluent-strings-method-list)：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\AsStringable;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'directory' => AsStringable::class,
        ];
    }
}
```

<a name="array-and-json-casting"></a>
### 数组和 JSON 转换

在处理存储为序列化 JSON 的列时，`array` 转换特别有用。例如，如果您的数据库具有包含序列化 JSON 的`JSON`或`TEXT`字段类型，则在该属性中添加`array`转换将在您在Eloquent模型上访问该属性时自动将该属性反序列化为PHP数组：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'options' => 'array',
        ];
    }
}
```

一旦定义了强制转换，您就可以访问`options`属性，它会自动从 JSON 反序列化为PHP数组。当你设置`options`属性的值时，给定的数组将自动序列化回 JSON 进行存储：

```php
use App\Models\User;

$user = User::find(1);

$options = $user->options;

$options['key'] = 'value';

$user->options = $options;

$user->save();
```

要使用更简洁的语法更新 JSON 属性的单个字段，您可以在调用`update`方法时使用[使属性可批量分配](/docs/{{version}}/eloquent#mass-assignment-json-columns)并使用`->`运算符：

```php
$user = User::find(1);

$user->update(['options->key' => 'value']);
```

<a name="json-and-unicode"></a>
#### JSON 和 Unicode

如果你想将数组属性存储为带有非转义 Unicode 字符的 JSON，你可以使用`json:unicode`强制转换：

```php
/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => 'json:unicode',
    ];
}
```

<a name="array-object-and-collection-casting"></a>
#### 数组对象和集合转换

虽然标准的`array`类型足以满足许多应用，但它确实有一些缺点。由于`array`强制转换返回原始类型，因此不可能直接改变数组的偏移量。例如下面的代码会触发PHP错误：

```php
$user = User::find(1);

$user->options['key'] = $value;
```

为了解决这个问题，Laravel提供了`AsArrayObject`转换，将您的 JSON 属性转换为[数组对象](https://www.php.net/manual/en/class.arrayobject.php)类。此功能是使用Laravel的[定制演员阵容](#custom-casts)实现来实现的，它允许Laravel智能地缓存和转换变异对象，以便可以修改单个偏移量而不会触发PHP错误。要使用`AsArrayObject`类型转换，只需将其分配给一个属性即可：

```php
use Illuminate\Database\Eloquent\Casts\AsArrayObject;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => AsArrayObject::class,
    ];
}
```

同样，Laravel提供`AsCollection`转换，将您的 JSON 属性转换为Laravel [收藏](/docs/{{version}}/collections)实例：

```php
use Illuminate\Database\Eloquent\Casts\AsCollection;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => AsCollection::class,
    ];
}
```

默认情况下，将`null`分配给使用`AsArrayObject`或`AsCollection`进行转换的属性会将JSON`null`值存储在数据库中。如果您希望将`null`值存储为本机SQL`NULL`值，则可以在定义强制转换时调用`nullable`方法：

```php
use Illuminate\Database\Eloquent\Casts\AsCollection;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => AsCollection::nullable(),
    ];
}
```

`nullable`方法也可以与自定义集合类结合使用：

```php
'options' => AsCollection::nullable(OptionCollection::class),
```

`AsArrayObject`强制转换还提供了具有相同行为的`nullable`方法。

如果您希望`AsCollection`强制转换实例化自定义集合类而不是Laravel的基集合类，您可以提供集合类名称作为强制转换参数：

```php
use App\Collections\OptionCollection;
use Illuminate\Database\Eloquent\Casts\AsCollection;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => AsCollection::using(OptionCollection::class),
    ];
}
```

`of`方法可用于指示集合项应通过集合的[映射方法](/docs/{{version}}/collections#method-mapinto)映射到给定类：

```php
use App\ValueObjects\Option;
use Illuminate\Database\Eloquent\Casts\AsCollection;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'options' => AsCollection::of(Option::class)
    ];
}
```

将集合映射到对象时，对象应实现`Illuminate\Contracts\Support\Arrayable`和`JsonSerializable`接口来定义其实例如何以 JSON 形式序列化到数据库中：

```php
<?php

namespace App\ValueObjects;

use Illuminate\Contracts\Support\Arrayable;
use JsonSerializable;

class Option implements Arrayable, JsonSerializable
{
    public string $name;
    public mixed $value;
    public bool $isLocked;

    /**
     * Create a new Option instance.
     */
    public function __construct(array $data)
    {
        $this->name = $data['name'];
        $this->value = $data['value'];
        $this->isLocked = $data['is_locked'];
    }

    /**
     * Get the instance as an array.
     *
     * @return array{name: string, data: string, is_locked: bool}
     */
    public function toArray(): array
    {
        return [
            'name' => $this->name,
            'value' => $this->value,
            'is_locked' => $this->isLocked,
        ];
    }

    /**
     * Specify the data which should be serialized to JSON.
     *
     * @return array{name: string, data: string, is_locked: bool}
     */
    public function jsonSerialize(): array
    {
        return $this->toArray();
    }
}
```

<a name="vector-casting"></a>
### 向量类型转换

可以使用`Illuminate\Database\Eloquent\Casts\AsVector`类型转换类，在数据库向量列与PHP数组之间双向转换：

```php
use Illuminate\Database\Eloquent\Casts\AsVector;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'embedding' => AsVector::class,
    ];
}
```

设置属性时，强制转换接受PHP数组或`Arrayable`实例，例如Laravel集合。检索属性时，转换返回浮点数数组。

<a name="binary-casting"></a>
### 二进制类型转换

如果您的Eloquent模型除了模型的自动递增 ID 列之外还有[二进制类型](/docs/{{version}}/migrations#column-method-binary) `uuid`或`ulid`列，您可以使用`AsBinary`强制转换来自动将值转换为二进制表示形式：

```php
use Illuminate\Database\Eloquent\Casts\AsBinary;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'uuid' => AsBinary::uuid(),
        'ulid' => AsBinary::ulid(),
    ];
}
```

在模型上定义强制转换后，您可以将 UUID / ULID 属性值设置为对象实例或字符串。 Eloquent会自动将值转换为其二进制表示形式。检索属性的值时，您将始终收到纯文本字符串值：

```php
use Illuminate\Support\Str;

$user->uuid = Str::uuid();

return $user->uuid;

// "6e8cdeed-2f32-40bd-b109-1e4405be2140"
```

<a name="date-casting"></a>
### 日期投射

默认情况下，Eloquent会将`created_at`和`updated_at`列转换为[Carbon](https://github.com/briannesbitt/Carbon)的实例，它扩展了PHP `DateTime`类并提供了各种有用的方法。您可以通过在模型的`casts`方法中定义其他日期转换来转换其他日期属性。通常，应使用`datetime`或`immutable_datetime`转换类型来转换日期。

定义`date`或`datetime`转换时，您还可以指定日期的格式。当[模型被序列化为数组或 JSON](/docs/{{version}}/eloquent-serialization)时会使用此格式：

```php
/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'created_at' => 'datetime:Y-m-d',
    ];
}
```

当列转换为日期时，您可以将相应的模型属性值设置为 UNIX 时间戳、日期字符串（`Y-m-d`）、日期时间字符串或`DateTime`/`Carbon`实例。日期值将被正确转换并存储在您的数据库中。

您可以通过在模型上定义`serializeDate`方法来自定义所有模型日期的默认序列化格式。此方法不会影响日期在数据库中存储的格式：

```php
/**
 * Prepare a date for array / JSON serialization.
 */
protected function serializeDate(DateTimeInterface $date): string
{
    return $date->format('Y-m-d');
}
```

要指定在数据库中实际存储模型日期时应使用的格式，您应该在模型的`Table`属性上使用`dateFormat`参数：

```php
use Illuminate\Database\Eloquent\Attributes\Table;

#[Table(dateFormat: 'U')]
class Flight extends Model
{
    // ...
}
```

<a name="date-casting-and-timezones"></a>
#### 日期转换、序列化和时区

默认情况下，无论应用程序的`timezone`配置选项中指定的时区如何，`date`和`datetime`转换都会将日期序列化为UTC ISO-8601日期字符串（`YYYY-MM-DDTHH:MM:SS.uuuuuuZ`）。强烈建议您始终使用此序列化格式，并通过不更改应用程序的默认`UTC`值的`timezone`配置选项来将应用程序的日期存储在 UTC 时区中。在整个应用程序中一致使用 UTC 时区将提供与用PHP和 JavaScript 编写的其他日期操作库的最大程度的互操作性。

如果将自定义格式应用于`date`或`datetime`类型，例如`datetime:Y-m-d H:i:s`，则在日期序列化期间将使用Carbon实例的内部时区。通常，这将是应用程序的`timezone`配置选项中指定的时区。但是，请务必注意，`timestamp`列（例如`created_at`和`updated_at`）不受此行为影响，并且始终采用 UTC 格式，无论应用程序的时区设置如何。

<a name="enum-casting"></a>
### 枚举类型转换

Eloquent还可以让你将属性值投射到PHP [枚举](https://www.php.net/manual/en/language.enumerations.backed.php)。为了实现这一点，您可以在模型的`casts`方法中指定您想要转换的属性和枚举：

```php
use App\Enums\ServerStatus;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'status' => ServerStatus::class,
    ];
}
```

一旦在模型上定义了转换，当您与属性交互时，指定的属性将自动转换为枚举或从枚举转换：

```php
if ($server->status == ServerStatus::Provisioned) {
    $server->status = ServerStatus::Ready;

    $server->save();
}
```

<a name="casting-arrays-of-enums"></a>
#### 枚举枚举数组

有时，您可能需要模型在单个列中存储枚举值数组。为此，您可以利用Laravel提供的`AsEnumArrayObject`或`AsEnumCollection`转换：

```php
use App\Enums\ServerStatus;
use Illuminate\Database\Eloquent\Casts\AsEnumCollection;

/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'statuses' => AsEnumCollection::of(ServerStatus::class),
    ];
}
```

<a name="encrypted-casting"></a>
### 加密类型转换

`encrypted`类型转换将使用Laravel的内置[加密](/docs/{{version}}/encryption)功能来加密模型的属性值。此外，`encrypted:array`、`encrypted:collection`、`encrypted:object`、`AsEncryptedArrayObject`和`AsEncryptedCollection`转换的工作方式与未加密的对应转换相同；但是，正如您所期望的，基础值在存储在数据库中时是加密的。

由于加密文本的最终长度不可预测，并且比其明文对应的长度长，因此请确保关联的数据库列为`TEXT`类型或更大。此外，由于这些值在数据库中是加密的，因此您将无法查询或搜索加密的属性值。

<a name="key-rotation"></a>
#### 按键轮换

您可能知道，Laravel使用应用程序的`app`配置文件中指定的`key`配置值来加密字符串。通常，该值对应于`APP_KEY`环境变量的值。如果您需要轮换应用程序的加密密钥，您可以[优雅地这样做](/docs/{{version}}/encryption#gracefully-rotating-encryption-keys)。

<a name="query-time-casting"></a>
### 查询时间投射

有时，您可能需要在执行查询时应用强制转换，例如从表中选择原始值时。例如，考虑以下查询：

```php
use App\Models\Post;
use App\Models\User;

$users = User::select([
    'users.*',
    'last_posted_at' => Post::selectRaw('MAX(created_at)')
        ->whereColumn('user_id', 'users.id')
])->get();
```

该查询结果中的`last_posted_at`属性将是一个简单的字符串。如果我们在执行查询时能够对这个属性应用`datetime`强制转换，那就太好了。值得庆幸的是，我们可以使用`withCasts`方法来实现这一点：

```php
$users = User::select([
    'users.*',
    'last_posted_at' => Post::selectRaw('MAX(created_at)')
        ->whereColumn('user_id', 'users.id')
])->withCasts([
    'last_posted_at' => 'datetime'
])->get();
```

<a name="custom-casts"></a>
## 定制演员

Laravel内置多种有用的施法类型；但是，您有时可能需要定义自己的强制类型转换类型。要创建演员阵容，请执行`make:cast` Artisan命令。新的演员类别将被放置在你的`app/Casts`目录中：

```shell
php artisan make:cast AsJson
```

所有自定义转换类都实现`CastsAttributes`接口。实现该接口的类必须定义`get`和`set`方法。 `get`方法负责将数据库中的原始值转换为转换值，而`set`方法应该将转换值转换为可以存储在数据库中的原始值。例如，我们将重新实现内置的`json`强制转换类型作为自定义强制转换类型：

```php
<?php

namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\CastsAttributes;
use Illuminate\Database\Eloquent\Model;

class AsJson implements CastsAttributes
{
    /**
     * Cast the given value.
     *
     * @param  array<string, mixed>  $attributes
     * @return array<string, mixed>
     */
    public function get(
        Model $model,
        string $key,
        mixed $value,
        array $attributes,
    ): array {
        return json_decode($value, true);
    }

    /**
     * Prepare the given value for storage.
     *
     * @param  array<string, mixed>  $attributes
     */
    public function set(
        Model $model,
        string $key,
        mixed $value,
        array $attributes,
    ): string {
        return json_encode($value);
    }
}
```

定义自定义转换类型后，您可以使用其类名称将其附加到模型属性：

```php
<?php

namespace App\Models;

use App\Casts\AsJson;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Get the attributes that should be cast.
     *
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'options' => AsJson::class,
        ];
    }
}
```

<a name="value-object-casting"></a>
### 值对象转换

您不限于将值转换为原始类型。您还可以将值转换为对象。定义将值强制转换为对象的自定义强制转换与强制转换为基本类型非常相似；但是，如果您的值对象包含多个数据库列，则`set`方法必须返回一组键/值对，用于在模型上设置原始的、可存储的值。如果您的值对象仅影响单个列，您应该简单地返回可存储的值。

例如，我们将定义一个自定义转换类，将多个模型值转换为单个`Address`值对象。我们假设`Address`值对象有两个公共属性：`lineOne`和`lineTwo`：

```php
<?php

namespace App\Casts;

use App\ValueObjects\Address;
use Illuminate\Contracts\Database\Eloquent\CastsAttributes;
use Illuminate\Database\Eloquent\Model;
use InvalidArgumentException;

class AsAddress implements CastsAttributes
{
    /**
     * Cast the given value.
     *
     * @param  array<string, mixed>  $attributes
     */
    public function get(
        Model $model,
        string $key,
        mixed $value,
        array $attributes,
    ): Address {
        return new Address(
            $attributes['address_line_one'],
            $attributes['address_line_two']
        );
    }

    /**
     * Prepare the given value for storage.
     *
     * @param  array<string, mixed>  $attributes
     * @return array<string, string>
     */
    public function set(
        Model $model,
        string $key,
        mixed $value,
        array $attributes,
    ): array {
        if (! $value instanceof Address) {
            throw new InvalidArgumentException('The given value is not an Address instance.');
        }

        return [
            'address_line_one' => $value->lineOne,
            'address_line_two' => $value->lineTwo,
        ];
    }
}
```

当转换为值对象时，对值对象所做的任何更改都会在保存模型之前自动同步回模型：

```php
use App\Models\User;

$user = User::find(1);

$user->address->lineOne = 'Updated Address Value';

$user->save();
```

> [!NOTE]
> 如果您打算将包含值对象的Eloquent模型序列化为JSON或数组，则应该在值对象上实现`Illuminate\Contracts\Support\Arrayable`和`JsonSerializable`接口。

<a name="value-object-caching"></a>
#### 值对象缓存

当解析为值对象的属性时，它们会被Eloquent缓存。因此，如果再次访问该属性，将返回相同的对象实例。

如果您想禁用自定义转换类的对象缓存行为，您可以在自定义转换类上声明一个公共`withoutObjectCaching`属性：

```php
class AsAddress implements CastsAttributes
{
    public bool $withoutObjectCaching = true;

    // ...
}
```

<a name="array-json-serialization"></a>
### 数组/JSON序列化

当使用`toArray`和`toJson`方法将Eloquent模型转换为数组或JSON时，您的自定义转换值对象通常会被序列化，并且只要它们实现`Illuminate\Contracts\Support\Arrayable`和`JsonSerializable`接口。但是，当使用第三方库提供的值对象时，您可能无法将这些接口添加到对象中。

因此，您可以指定您的自定义转换类将负责序列化值对象。为此，您的自定义转换类应该实现`Illuminate\Contracts\Database\Eloquent\SerializesCastableAttributes`接口。该接口声明您的类应包含一个`serialize`方法，该方法应返回值对象的序列化形式：

```php
/**
 * Get the serialized representation of the value.
 *
 * @param  array<string, mixed>  $attributes
 */
public function serialize(
    Model $model,
    string $key,
    mixed $value,
    array $attributes,
): string {
    return (string) $value;
}
```

<a name="inbound-casting"></a>
### 入境选角

有时，您可能需要编写一个自定义转换类，该类仅转换在模型上设置的值，并且在从模型检索属性时不执行任何操作。

仅入站自定义强制转换应实现`CastsInboundAttributes`接口，只需定义`set`方法即可。可以使用`--inbound`选项调用`make:cast` Artisan命令来生成仅入站的强制转换类：

```shell
php artisan make:cast AsHash --inbound
```

仅入站强制转换的一个典型示例是“哈希”强制转换。例如，我们可以定义一个强制转换，通过给定的算法对入站值进行哈希处理：

```php
<?php

namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\CastsInboundAttributes;
use Illuminate\Database\Eloquent\Model;

class AsHash implements CastsInboundAttributes
{
    /**
     * Create a new cast class instance.
     */
    public function __construct(
        protected string|null $algorithm = null,
    ) {}

    /**
     * Prepare the given value for storage.
     *
     * @param  array<string, mixed>  $attributes
     */
    public function set(
        Model $model,
        string $key,
        mixed $value,
        array $attributes,
    ): string {
        return is_null($this->algorithm)
            ? bcrypt($value)
            : hash($this->algorithm, $value);
    }
}
```

<a name="cast-parameters"></a>
### 类型转换参数

将自定义转换附加到模型时，可以通过使用`:`字符将转换参数与类名称分隔开来指定转换参数，并用逗号分隔多个参数。参数将传递给转换类的构造函数：

```php
/**
 * Get the attributes that should be cast.
 *
 * @return array<string, string>
 */
protected function casts(): array
{
    return [
        'secret' => AsHash::class.':sha256',
    ];
}
```

<a name="comparing-cast-values"></a>
### 比较演员值

如果您想定义如何比较两个给定的转换值以确定它们是否已更改，您的自定义转换类可以实现`Illuminate\Contracts\Database\Eloquent\ComparesCastableAttributes`接口。这使您可以细粒度控制哪些值Eloquent被认为已更改，从而在更新模型时将其保存到数据库中。

这个接口规定你的类应该包含一个`compare`方法，如果给定的值被认为相等，该方法应该返回`true`：

```php
/**
 * Determine if the given values are equal.
 *
 * @param  \Illuminate\Database\Eloquent\Model  $model
 * @param  string  $key
 * @param  mixed  $firstValue
 * @param  mixed  $secondValue
 * @return bool
 */
public function compare(
    Model $model,
    string $key,
    mixed $firstValue,
    mixed $secondValue
): bool {
    return $firstValue === $secondValue;
}
```

<a name="castables"></a>
### 浇注料

您可能希望允许应用程序的值对象定义它们自己的自定义转换类。您可以附加一个实现`Illuminate\Contracts\Database\Eloquent\Castable`接口的值对象类，而不是将自定义转换类附加到您的模型：

```php
use App\ValueObjects\Address;

protected function casts(): array
{
    return [
        'address' => Address::class,
    ];
}
```

实现`Castable`接口的对象必须定义`castUsing`方法，该方法返回负责在`Castable`类之间进行转换的自定义caster类的类名：

```php
<?php

namespace App\ValueObjects;

use Illuminate\Contracts\Database\Eloquent\Castable;
use App\Casts\AsAddress;

class Address implements Castable
{
    /**
     * Get the name of the caster class to use when casting from / to this cast target.
     *
     * @param  array<string, mixed>  $arguments
     */
    public static function castUsing(array $arguments): string
    {
        return AsAddress::class;
    }
}
```

当使用`Castable`类时，您仍然可以在`casts`方法定义中提供参数。参数将传递给`castUsing`方法：

```php
use App\ValueObjects\Address;

protected function casts(): array
{
    return [
        'address' => Address::class.':argument',
    ];
}
```

<a name="anonymous-cast-classes"></a>
#### Castables 和匿名 Cast 类

通过将“castables”与PHP的[匿名类](https://www.php.net/manual/en/language.oop5.anonymous.php)组合，您可以将一个值对象及其转换逻辑定义为单个castable对象。要实现此目的，请从值对象的`castUsing`方法返回一个匿名类。匿名类应该实现`CastsAttributes`接口：

```php
<?php

namespace App\ValueObjects;

use Illuminate\Contracts\Database\Eloquent\Castable;
use Illuminate\Contracts\Database\Eloquent\CastsAttributes;

class Address implements Castable
{
    // ...

    /**
     * Get the caster class to use when casting from / to this cast target.
     *
     * @param  array<string, mixed>  $arguments
     */
    public static function castUsing(array $arguments): CastsAttributes
    {
        return new class implements CastsAttributes
        {
            public function get(
                Model $model,
                string $key,
                mixed $value,
                array $attributes,
            ): Address {
                return new Address(
                    $attributes['address_line_one'],
                    $attributes['address_line_two']
                );
            }

            public function set(
                Model $model,
                string $key,
                mixed $value,
                array $attributes,
            ): array {
                return [
                    'address_line_one' => $value->lineOne,
                    'address_line_two' => $value->lineTwo,
                ];
            }
        };
    }
}
```
