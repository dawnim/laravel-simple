# 辅助函数

- [简介](#introduction)
- [可用方法](#available-methods)
- [其他实用程序](#other-utilities)
    - [标杆管理](#benchmarking)
    - [日期与时间](#dates)
    - [延迟函数](#deferred-functions)
    - [概率抽选](#lottery)
    - [管道](#pipeline)
    - [睡眠](#sleep)
    - [时间盒](#timebox)
    - [URI](#uri)

<a name="introduction"></a>
## 简介

Laravel包含多种全局“助手”PHP功能。其中许多函数由框架本身使用；但是，如果您觉得它们方便的话，您可以在自己的应用程序中自由使用它们。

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

<a name="arrays-and-objects-method-list"></a>
### 数组和对象

<div class="collection-method-list" markdown="1">

[到达::可访问](#method-array-accessible)
[到达::添加](#method-array-add)
[数组::数组](#method-array-array)
[到达::布尔值](#method-array-boolean)
[到达::崩溃](#method-array-collapse)
[Arr::crossJoin](#method-array-crossjoin)
[到达::除法](#method-array-divide)
[到达::点](#method-array-dot)
[到达::每个](#method-array-every)
[到达::除了](#method-array-except)
[Arr::除了值](#method-array-except-values)
[到达::存在](#method-array-exists)
[到达::首先](#method-array-first)
[到达::压平](#method-array-flatten)
[到达::浮动](#method-array-float)
[到达::忘记了](#method-array-forget)
[到达::来自](#method-array-from)
[到达::得到](#method-array-get)
[到达::有](#method-array-has)
[Arr::有全部](#method-array-hasall)
[Arr::有任何](#method-array-hasany)
[arr::整数](#method-array-integer)
[Arr::isAssoc](#method-array-isassoc)
[Arr::isList](#method-array-islist)
[到达::加入](#method-array-join)
[到达::keyBy](#method-array-keyby)
[到达::最后](#method-array-last)
[到达::映射](#method-array-map)
[Arr::mapSpread](#method-array-map-spread)
[Arr::mapWithKeys](#method-array-map-with-keys)
[到达::仅](#method-array-only)
[Arr::only值](#method-array-only-values)
[Arr::分区](#method-array-partition)
[到达::采摘](#method-array-pluck)
[Arr::前置](#method-array-prepend)
[Arr::prependKeysWith](#method-array-prependkeyswith)
[到达::拉](#method-array-pull)
[到达::推](#method-array-push)
[到达::查询](#method-array-query)
[到达::随机](#method-array-random)
[到达::拒绝](#method-array-reject)
[到达::选择](#method-array-select)
[到达::设置](#method-array-set)
[到达::随机播放](#method-array-shuffle)
[到达::鞋底](#method-array-sole)
[到达::一些](#method-array-some)
[到达::排序](#method-array-sort)
[到达::排序描述](#method-array-sort-desc)
[Arr::排序递归](#method-array-sort-recursive)
[arr::字符串](#method-array-string)
[到达::采取](#method-array-take)
[Arr::toCssClasses](#method-array-to-css-classes)
[Arr::toCSSStyles](#method-array-to-css-styles)
[到达::撤消](#method-array-undot)
[到达::哪里](#method-array-where)
[Arr::whereNotNull](#method-array-where-not-null)
[到达::换行](#method-array-wrap)
[数据填充](#method-data-fill)
[数据获取](#method-data-get)
[数据集](#method-data-set)
[数据忘记](#method-data-forget)
[头](#method-head)
[最后](#method-last)
</div>

<a name="numbers-method-list"></a>
### 数字

<div class="collection-method-list" markdown="1">

[编号::缩写](#method-number-abbreviate)
[数量::夹子](#method-number-clamp)
[数字::货币](#method-number-currency)
[数字::默认货币](#method-default-currency)
[数字::默认区域设置](#method-default-locale)
[数字::文件大小](#method-number-file-size)
[编号::forHuman](#method-number-for-humans)
[数字::格式](#method-number-format)
[数字::序号](#method-number-ordinal)
[数量::对](#method-number-pairs)
[数字::解析](#method-number-parse)
[数字::parseInt](#method-number-parse-int)
[数字::parseFloat](#method-number-parse-float)
[数量::百分比](#method-number-percentage)
[数字::拼写](#method-number-spell)
[数字::拼写序数](#method-number-spell-ordinal)
[数量::修剪](#method-number-trim)
[数字::使用区域设置](#method-number-use-locale)
[数字::withLocale](#method-number-with-locale)
[数字::使用货币](#method-number-use-currency)
[数字::货币](#method-number-with-currency)

</div>

<a name="paths-method-list"></a>
### 路径

<div class="collection-method-list" markdown="1">

[应用程序路径](#method-app-path)
[基本路径](#method-base-path)
[配置路径](#method-config-path)
[数据库路径](#method-database-path)
[语言路径](#method-lang-path)
[公共路径](#method-public-path)
[资源路径](#method-resource-path)
[存储路径](#method-storage-path)

</div>

<a name="urls-method-list"></a>
### 网址

<div class="collection-method-list" markdown="1">

[行动](#method-action)
[资源](#method-asset)
[路由](#method-route)
[安全资源](#method-secure-asset)
[安全网址](#method-secure-url)
[目标行动](#method-to-action)
[至路由](#method-to-route)
[乌里](#method-uri)
[网址](#method-url)

</div>

<a name="miscellaneous-method-list"></a>
### 杂项

<div class="collection-method-list" markdown="1">

[中止](#method-abort)
[中止_如果](#method-abort-if)
[除非中止](#method-abort-unless)
[应用程序](#method-app)
[授权](#method-auth)
[回来](#method-back)
[bcrypt](#method-bcrypt)
[空白](#method-blank)
[广播](#method-broadcast)
[广播如果](#method-broadcast-if)
[广播_除非](#method-broadcast-unless)
[缓存](#method-cache)
[类使用递归](#method-class-uses-recursive)
[收集](#method-collect)
[配置](#method-config)
[上下文](#method-context)
[Cookie](#method-cookie)
[csrf_字段](#method-csrf-field)
[csrf_token](#method-csrf-token)
[解密](#method-decrypt)
[DD](#method-dd)
[派遣](#method-dispatch)
[调度同步](#method-dispatch-sync)
[转储](#method-dump)
[加密](#method-encrypt)
[环境](#method-env)
[事件](#method-event)
[假的](#method-fake)
[充满](#method-filled)
[信息](#method-info)
[字面意思](#method-literal)
[记录器](#method-logger)
[方法字段](#method-method-field)
[现在](#method-now)
[老](#method-old)
[一次](#method-once)
[可选的](#method-optional)
[策略](#method-policy)
[重定向](#method-redirect)
[报告](#method-report)
[报告如果](#method-report-if)
[报告_除非](#method-report-unless)
[要求](#method-request)
[救援](#method-rescue)
[解决](#method-resolve)
[反应](#method-response)
[重试](#method-retry)
[会话](#method-session)
[点击](#method-tap)
[如果抛出](#method-throw-if)
[除非抛出](#method-throw-unless)
[今天](#method-today)
[特征使用递归](#method-trait-uses-recursive)
[变换](#method-transform)
[验证者](#method-validator)
[值](#method-value)
[视图](#method-view)
[与](#method-with)
[当](#method-when)

</div>

<a name="arrays"></a>
## 数组和对象

<a name="method-array-accessible"></a>
#### `Arr::accessible()` {.collection-method .first-collection-method}

`Arr::accessible`方法确定给定值是否可以通过数组访问：

```php
use Illuminate\Support\Arr;
use Illuminate\Support\Collection;

$isAccessible = Arr::accessible(['a' => 1, 'b' => 2]);

// true

$isAccessible = Arr::accessible(new Collection);

// true

$isAccessible = Arr::accessible('abc');

// false

$isAccessible = Arr::accessible(new stdClass);

// false
```

<a name="method-array-add"></a>
#### `Arr::add()` {.collection-method}

如果给定的键不存在于数组中或设置为`null`，则`Arr::add`方法将给定的键/值对添加到数组中：

```php
use Illuminate\Support\Arr;

$array = Arr::add(['name' => 'Desk'], 'price', 100);

// ['name' => 'Desk', 'price' => 100]

$array = Arr::add(['name' => 'Desk', 'price' => null], 'price', 100);

// ['name' => 'Desk', 'price' => 100]
```

<a name="method-array-array"></a>
#### `Arr::array()` {.collection-method}

`Arr::array`方法使用“点”表示法从深度嵌套数组中检索值（就像[到达::获取()](#method-array-get)一样），但如果请求的值不是`array`，则抛出`InvalidArgumentException`：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'languages' => ['PHP', 'Ruby']];

$value = Arr::array($array, 'languages');

// ['PHP', 'Ruby']

$value = Arr::array($array, 'name');

// throws InvalidArgumentException
```

<a name="method-array-boolean"></a>
#### `Arr::boolean()` {.collection-method}

`Arr::boolean`方法使用“点”表示法从深度嵌套数组中检索值（就像[到达::获取()](#method-array-get)一样），但如果请求的值不是`boolean`，则抛出`InvalidArgumentException`：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'available' => true];

$value = Arr::boolean($array, 'available');

// true

$value = Arr::boolean($array, 'name');

// throws InvalidArgumentException
```


<a name="method-array-collapse"></a>
#### `Arr::collapse()` {.collection-method}

`Arr::collapse`方法将数组或集合的数组折叠成单个数组：

```php
use Illuminate\Support\Arr;

$array = Arr::collapse([[1, 2, 3], [4, 5, 6], [7, 8, 9]]);

// [1, 2, 3, 4, 5, 6, 7, 8, 9]
```

<a name="method-array-crossjoin"></a>
#### `Arr::crossJoin()` {.collection-method}

`Arr::crossJoin`方法交叉连接给定的数组，返回具有所有可能排列的笛卡尔积：

```php
use Illuminate\Support\Arr;

$matrix = Arr::crossJoin([1, 2], ['a', 'b']);

/*
    [
        [1, 'a'],
        [1, 'b'],
        [2, 'a'],
        [2, 'b'],
    ]
*/

$matrix = Arr::crossJoin([1, 2], ['a', 'b'], ['I', 'II']);

/*
    [
        [1, 'a', 'I'],
        [1, 'a', 'II'],
        [1, 'b', 'I'],
        [1, 'b', 'II'],
        [2, 'a', 'I'],
        [2, 'a', 'II'],
        [2, 'b', 'I'],
        [2, 'b', 'II'],
    ]
*/
```

<a name="method-array-divide"></a>
#### `Arr::divide()` {.collection-method}

`Arr::divide`方法返回两个数组：一个包含键，另一个包含给定数组的值：

```php
use Illuminate\Support\Arr;

[$keys, $values] = Arr::divide(['name' => 'Desk']);

// $keys: ['name']

// $values: ['Desk']
```

<a name="method-array-dot"></a>
#### `Arr::dot()` {.collection-method}

`Arr::dot`方法将多维数组展平为单层数组，使用“点”表示法表示深度：

```php
use Illuminate\Support\Arr;

$array = ['products' => ['desk' => ['price' => 100]]];

$flattened = Arr::dot($array);

// ['products.desk.price' => 100]
```

<a name="method-array-every"></a>
#### `Arr::every()` {.collection-method}

`Arr::every`方法确保数组中的所有值都通过给定的真值测试：

```php
use Illuminate\Support\Arr;

$array = [1, 2, 3];

Arr::every($array, fn ($i) => $i > 0);

// true

Arr::every($array, fn ($i) => $i > 2);

// false
```

<a name="method-array-except"></a>
#### `Arr::except()` {.collection-method}

`Arr::except`方法从数组中删除给定的键/值对：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Desk', 'price' => 100];

$filtered = Arr::except($array, ['price']);

// ['name' => 'Desk']
```

<a name="method-array-except-values"></a>
#### `Arr::exceptValues()` {.collection-method}

`Arr::exceptValues`方法从数组中删除指定的值：

```php
use Illuminate\Support\Arr;

$array = ['foo', 'bar', 'baz', 'qux'];

$filtered = Arr::exceptValues($array, ['foo', 'baz']);

// ['bar', 'qux']
```

您还可以将`true`传递给`strict`参数，以便在过滤时使用严格类型比较：

```php
use Illuminate\Support\Arr;

$array = [1, '1', 2, '2'];

$filtered = Arr::exceptValues($array, [1, 2], strict: true);

// ['1', '2']
```

<a name="method-array-exists"></a>
#### `Arr::exists()` {.collection-method}

`Arr::exists`方法检查给定的键是否存在于提供的数组中：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'John Doe', 'age' => 17];

$exists = Arr::exists($array, 'name');

// true

$exists = Arr::exists($array, 'salary');

// false
```

<a name="method-array-first"></a>
#### `Arr::first()` {.collection-method}

`Arr::first`方法返回通过给定真值测试的数组的第一个元素：

```php
use Illuminate\Support\Arr;

$array = [100, 200, 300];

$first = Arr::first($array, function (int $value, int $key) {
    return $value >= 150;
});

// 200
```

默认值也可以作为第三个参数传递给该方法。如果没有值通过真值测试，则返回该值：

```php
use Illuminate\Support\Arr;

$first = Arr::first($array, $callback, $default);
```

<a name="method-array-flatten"></a>
#### `Arr::flatten()` {.collection-method}

`Arr::flatten`方法将多维数组展平为单层数组：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'languages' => ['PHP', 'Ruby']];

$flattened = Arr::flatten($array);

// ['Joe', 'PHP', 'Ruby']
```

<a name="method-array-float"></a>
#### `Arr::float()` {.collection-method}

`Arr::float`方法使用“点”表示法从深度嵌套数组中检索值（就像[到达::获取()](#method-array-get)一样），但如果请求的值不是`float`，则抛出`InvalidArgumentException`：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'balance' => 123.45];

$value = Arr::float($array, 'balance');

// 123.45

$value = Arr::float($array, 'name');

// throws InvalidArgumentException
```

<a name="method-array-forget"></a>
#### `Arr::forget()` {.collection-method}

`Arr::forget`方法使用“点”表示法从深度嵌套数组中删除给定的键/值对：

```php
use Illuminate\Support\Arr;

$array = ['products' => ['desk' => ['price' => 100]]];

Arr::forget($array, 'products.desk');

// ['products' => []]
```

<a name="method-array-from"></a>
#### `Arr::from()` {.collection-method}

`Arr::from`方法将各种输入类型转换为普通的PHP数组。它支持多种输入类型，包括数组、对象以及几种常见的Laravel接口，如`Arrayable`、`Enumerable`、`Jsonable`、`JsonSerializable`。此外，它还处理`Traversable`和`WeakMap`实例：

```php
use Illuminate\Support\Arr;

Arr::from((object) ['foo' => 'bar']); // ['foo' => 'bar']

class TestJsonableObject implements Jsonable
{
    public function toJson($options = 0)
    {
        return json_encode(['foo' => 'bar']);
    }
}

Arr::from(new TestJsonableObject); // ['foo' => 'bar']
```

<a name="method-array-get"></a>
#### `Arr::get()` {.collection-method}

`Arr::get`方法使用“点”表示法从深度嵌套数组中检索值：

```php
use Illuminate\Support\Arr;

$array = ['products' => ['desk' => ['price' => 100]]];

$price = Arr::get($array, 'products.desk.price');

// 100
```

`Arr::get`方法还接受一个默认值，如果指定的键不存在于数组中，则返回该默认值：

```php
use Illuminate\Support\Arr;

$discount = Arr::get($array, 'products.desk.discount', 0);

// 0
```

<a name="method-array-has"></a>
#### `Arr::has()` {.collection-method}

`Arr::has`方法使用“点”表示法检查数组中是否存在给定的一个或多个项目：

```php
use Illuminate\Support\Arr;

$array = ['product' => ['name' => 'Desk', 'price' => 100]];

$contains = Arr::has($array, 'product.name');

// true

$contains = Arr::has($array, ['product.price', 'product.discount']);

// false
```

<a name="method-array-hasall"></a>
#### `Arr::hasAll()` {.collection-method}

`Arr::hasAll`方法使用“点”表示法确定给定数组中是否存在所有指定的键：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Taylor', 'language' => 'PHP'];

Arr::hasAll($array, ['name']); // true
Arr::hasAll($array, ['name', 'language']); // true
Arr::hasAll($array, ['name', 'IDE']); // false
```

<a name="method-array-hasany"></a>
#### `Arr::hasAny()` {.collection-method}

`Arr::hasAny`方法使用“点”表示法检查给定集合中的任何项目是否存在于数组中：

```php
use Illuminate\Support\Arr;

$array = ['product' => ['name' => 'Desk', 'price' => 100]];

$contains = Arr::hasAny($array, 'product.name');

// true

$contains = Arr::hasAny($array, ['product.name', 'product.discount']);

// true

$contains = Arr::hasAny($array, ['category', 'product.discount']);

// false
```

<a name="method-array-integer"></a>
#### `Arr::integer()` {.collection-method}

`Arr::integer`方法使用“点”表示法从深度嵌套数组中检索值（就像[到达::获取()](#method-array-get)一样），但如果请求的值不是`int`，则抛出`InvalidArgumentException`：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'age' => 42];

$value = Arr::integer($array, 'age');

// 42

$value = Arr::integer($array, 'name');

// throws InvalidArgumentException
```

<a name="method-array-isassoc"></a>
#### `Arr::isAssoc()` {.collection-method}

如果给定数组是关联数组，则`Arr::isAssoc`方法返回`true`。如果数组没有以零开头的连续数字键，则该数组被视为“关联”：

```php
use Illuminate\Support\Arr;

$isAssoc = Arr::isAssoc(['product' => ['name' => 'Desk', 'price' => 100]]);

// true

$isAssoc = Arr::isAssoc([1, 2, 3]);

// false
```

<a name="method-array-islist"></a>
#### `Arr::isList()` {.collection-method}

如果给定数组的键是从零开始的连续整数，则`Arr::isList`方法返回`true`：

```php
use Illuminate\Support\Arr;

$isList = Arr::isList(['foo', 'bar', 'baz']);

// true

$isList = Arr::isList(['product' => ['name' => 'Desk', 'price' => 100]]);

// false
```

<a name="method-array-join"></a>
#### `Arr::join()` {.collection-method}

`Arr::join`方法将数组元素与字符串连接起来。使用此方法的第三个参数，您还可以指定数组最后一个元素的连接字符串：

```php
use Illuminate\Support\Arr;

$array = ['Tailwind', 'Alpine', 'Laravel', 'Livewire'];

$joined = Arr::join($array, ', ');

// Tailwind, Alpine, Laravel, Livewire

$joined = Arr::join($array, ', ', ', and ');

// Tailwind, Alpine, Laravel, and Livewire
```

<a name="method-array-keyby"></a>
#### `Arr::keyBy()` {.collection-method}

`Arr::keyBy`方法通过给定的键对数组进行键控。如果多个项目具有相同的键，则只有最后一项会出现在新数组中：

```php
use Illuminate\Support\Arr;

$array = [
    ['product_id' => 'prod-100', 'name' => 'Desk'],
    ['product_id' => 'prod-200', 'name' => 'Chair'],
];

$keyed = Arr::keyBy($array, 'product_id');

/*
    [
        'prod-100' => ['product_id' => 'prod-100', 'name' => 'Desk'],
        'prod-200' => ['product_id' => 'prod-200', 'name' => 'Chair'],
    ]
*/
```

<a name="method-array-last"></a>
#### `Arr::last()` {.collection-method}

`Arr::last`方法返回数组中通过给定真值测试的最后一个元素：

```php
use Illuminate\Support\Arr;

$array = [100, 200, 300, 110];

$last = Arr::last($array, function (int $value, int $key) {
    return $value >= 150;
});

// 300
```

默认值可以作为第三个参数传递给该方法。如果没有值通过真值测试，则返回该值：

```php
use Illuminate\Support\Arr;

$last = Arr::last($array, $callback, $default);
```

<a name="method-array-map"></a>
#### `Arr::map()` {.collection-method}

`Arr::map`方法迭代数组并将每个值和键传递给给定的回调。数组值被回调返回的值替换：

```php
use Illuminate\Support\Arr;

$array = ['first' => 'james', 'last' => 'kirk'];

$mapped = Arr::map($array, function (string $value, string $key) {
    return ucfirst($value);
});

// ['first' => 'James', 'last' => 'Kirk']
```

<a name="method-array-map-spread"></a>
#### `Arr::mapSpread()` {.collection-method}

`Arr::mapSpread`方法迭代数组，将每个嵌套项值传递到给定的闭包中。闭包可以自由修改该项并返回它，从而形成一个新的修改项数组：

```php
use Illuminate\Support\Arr;

$array = [
    [0, 1],
    [2, 3],
    [4, 5],
    [6, 7],
    [8, 9],
];

$mapped = Arr::mapSpread($array, function (int $even, int $odd) {
    return $even + $odd;
});

/*
    [1, 5, 9, 13, 17]
*/
```

<a name="method-array-map-with-keys"></a>
#### `Arr::mapWithKeys()` {.collection-method}

`Arr::mapWithKeys`方法迭代数组并将每个值传递给给定的回调。回调应返回一个包含单个键/值对的关联数组：

```php
use Illuminate\Support\Arr;

$array = [
    [
        'name' => 'John',
        'department' => 'Sales',
        'email' => 'john@example.com',
    ],
    [
        'name' => 'Jane',
        'department' => 'Marketing',
        'email' => 'jane@example.com',
    ]
];

$mapped = Arr::mapWithKeys($array, function (array $item, int $key) {
    return [$item['email'] => $item['name']];
});

/*
    [
        'john@example.com' => 'John',
        'jane@example.com' => 'Jane',
    ]
*/
```

<a name="method-array-only"></a>
#### `Arr::only()` {.collection-method}

`Arr::only`方法仅返回给定数组中指定的键/值对：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Desk', 'price' => 100, 'orders' => 10];

$slice = Arr::only($array, ['name', 'price']);

// ['name' => 'Desk', 'price' => 100]
```

<a name="method-array-only-values"></a>
#### `Arr::onlyValues()` {.collection-method}

`Arr::onlyValues`方法仅返回数组中的指定值：

```php
use Illuminate\Support\Arr;

$array = ['foo', 'bar', 'baz', 'qux'];

$filtered = Arr::onlyValues($array, ['foo', 'baz']);

// ['foo', 'baz']
```

您还可以将`true`传递给`strict`参数，以便在过滤时使用严格类型比较：

```php
use Illuminate\Support\Arr;

$array = [1, '1', 2, '2'];

$filtered = Arr::onlyValues($array, [1, 2], strict: true);

// [1, 2]
```

<a name="method-array-partition"></a>
#### `Arr::partition()` {.collection-method}

`Arr::partition`方法可以与PHP数组解构结合使用，将通过给定真值测试的元素与未通过的元素分开：

```php
<?php

use Illuminate\Support\Arr;

$numbers = [1, 2, 3, 4, 5, 6];

[$underThree, $equalOrAboveThree] = Arr::partition($numbers, function (int $i) {
    return $i < 3;
});

dump($underThree);

// [1, 2]

dump($equalOrAboveThree);

// [3, 4, 5, 6]
```

<a name="method-array-pluck"></a>
#### `Arr::pluck()` {.collection-method}

`Arr::pluck`方法从数组中检索给定键的所有值：

```php
use Illuminate\Support\Arr;

$array = [
    ['developer' => ['id' => 1, 'name' => 'Taylor']],
    ['developer' => ['id' => 2, 'name' => 'Abigail']],
];

$names = Arr::pluck($array, 'developer.name');

// ['Taylor', 'Abigail']
```

您还可以指定如何对结果列表进行键入：

```php
use Illuminate\Support\Arr;

$names = Arr::pluck($array, 'developer.name', 'developer.id');

// [1 => 'Taylor', 2 => 'Abigail']
```

<a name="method-array-prepend"></a>
#### `Arr::prepend()` {.collection-method}

`Arr::prepend`方法会将一个项目推入数组的开头：

```php
use Illuminate\Support\Arr;

$array = ['one', 'two', 'three', 'four'];

$array = Arr::prepend($array, 'zero');

// ['zero', 'one', 'two', 'three', 'four']
```

如果需要，您可以指定用于该值的键：

```php
use Illuminate\Support\Arr;

$array = ['price' => 100];

$array = Arr::prepend($array, 'Desk', 'name');

// ['name' => 'Desk', 'price' => 100]
```

<a name="method-array-prependkeyswith"></a>
#### `Arr::prependKeysWith()` {.collection-method}

`Arr::prependKeysWith` 在关联数组的所有键名称前面加上给定的前缀：

```php
use Illuminate\Support\Arr;

$array = [
    'name' => 'Desk',
    'price' => 100,
];

$keyed = Arr::prependKeysWith($array, 'product.');

/*
    [
        'product.name' => 'Desk',
        'product.price' => 100,
    ]
*/
```

<a name="method-array-pull"></a>
#### `Arr::pull()` {.collection-method}

`Arr::pull`方法返回并从数组中删除一个键/值对：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Desk', 'price' => 100];

$name = Arr::pull($array, 'name');

// $name: Desk

// $array: ['price' => 100]
```

默认值可以作为第三个参数传递给该方法。如果键不存在，则返回该值：

```php
use Illuminate\Support\Arr;

$value = Arr::pull($array, $key, $default);
```

<a name="method-array-push"></a>
#### `Arr::push()` {.collection-method}

`Arr::push`方法使用“点”表示法将项目推送到数组中。如果给定键不存在数组，则会创建该数组：

```php
use Illuminate\Support\Arr;

$array = [];

Arr::push($array, 'office.furniture', 'Desk');

// $array: ['office' => ['furniture' => ['Desk']]]
```

<a name="method-array-query"></a>
#### `Arr::query()` {.collection-method}

`Arr::query`方法将数组转换为查询字符串：

```php
use Illuminate\Support\Arr;

$array = [
    'name' => 'Taylor',
    'order' => [
        'column' => 'created_at',
        'direction' => 'desc'
    ]
];

Arr::query($array);

// name=Taylor&order%5Bcolumn%5D=created_at&order%5Bdirection%5D=desc
```

<a name="method-array-random"></a>
#### `Arr::random()` {.collection-method}

`Arr::random`方法从数组中返回一个随机值：

```php
use Illuminate\Support\Arr;

$array = [1, 2, 3, 4, 5];

$random = Arr::random($array);

// 4 - (retrieved randomly)
```

您还可以指定要返回的项目数作为可选的第二个参数。请注意，即使只需要一项，提供此参数也会返回一个数组：

```php
use Illuminate\Support\Arr;

$items = Arr::random($array, 2);

// [2, 5] - (retrieved randomly)
```

<a name="method-array-reject"></a>
#### `Arr::reject()` {.collection-method}

`Arr::reject`方法使用给定的闭包从数组中删除项目：

```php
use Illuminate\Support\Arr;

$array = [100, '200', 300, '400', 500];

$filtered = Arr::reject($array, function (string|int $value, int $key) {
    return is_string($value);
});

// [0 => 100, 2 => 300, 4 => 500]
```

<a name="method-array-select"></a>
#### `Arr::select()` {.collection-method}

`Arr::select`方法从数组中选择一组值：

```php
use Illuminate\Support\Arr;

$array = [
    ['id' => 1, 'name' => 'Desk', 'price' => 200],
    ['id' => 2, 'name' => 'Table', 'price' => 150],
    ['id' => 3, 'name' => 'Chair', 'price' => 300],
];

Arr::select($array, ['name', 'price']);

// [['name' => 'Desk', 'price' => 200], ['name' => 'Table', 'price' => 150], ['name' => 'Chair', 'price' => 300]]
```

<a name="method-array-set"></a>
#### `Arr::set()` {.collection-method}

`Arr::set`方法使用“点”表示法在深度嵌套数组中设置一个值：

```php
use Illuminate\Support\Arr;

$array = ['products' => ['desk' => ['price' => 100]]];

Arr::set($array, 'products.desk.price', 200);

// ['products' => ['desk' => ['price' => 200]]]
```

<a name="method-array-shuffle"></a>
#### `Arr::shuffle()` {.collection-method}

`Arr::shuffle`方法随机打乱数组中的项目：

```php
use Illuminate\Support\Arr;

$array = Arr::shuffle([1, 2, 3, 4, 5]);

// [3, 2, 5, 1, 4] - (generated randomly)
```

<a name="method-array-sole"></a>
#### `Arr::sole()` {.collection-method}

`Arr::sole`方法使用给定的闭包从数组中检索单个值。如果数组中有多个值与给定的真值测试匹配，则会抛出`Illuminate\Support\MultipleItemsFoundException`异常。如果没有值与真值测试相匹配，则会抛出`Illuminate\Support\ItemNotFoundException`异常：

```php
use Illuminate\Support\Arr;

$array = ['Desk', 'Table', 'Chair'];

$value = Arr::sole($array, fn (string $value) => $value === 'Desk');

// 'Desk'
```

<a name="method-array-some"></a>
#### `Arr::some()` {.collection-method}

`Arr::some`方法确保数组中至少有一个值通过给定的真值测试：

```php
use Illuminate\Support\Arr;

$array = [1, 2, 3];

Arr::some($array, fn ($i) => $i > 2);

// true
```

<a name="method-array-sort"></a>
#### `Arr::sort()` {.collection-method}

`Arr::sort`方法按数组的值对数组进行排序：

```php
use Illuminate\Support\Arr;

$array = ['Desk', 'Table', 'Chair'];

$sorted = Arr::sort($array);

// ['Chair', 'Desk', 'Table']
```

您还可以按给定闭包的结果对数组进行排序：

```php
use Illuminate\Support\Arr;

$array = [
    ['name' => 'Desk'],
    ['name' => 'Table'],
    ['name' => 'Chair'],
];

$sorted = array_values(Arr::sort($array, function (array $value) {
    return $value['name'];
}));

/*
    [
        ['name' => 'Chair'],
        ['name' => 'Desk'],
        ['name' => 'Table'],
    ]
*/
```

<a name="method-array-sort-desc"></a>
#### `Arr::sortDesc()` {.collection-method}

`Arr::sortDesc`方法按数组的值降序排序：

```php
use Illuminate\Support\Arr;

$array = ['Desk', 'Table', 'Chair'];

$sorted = Arr::sortDesc($array);

// ['Table', 'Desk', 'Chair']
```

您还可以按给定闭包的结果对数组进行排序：

```php
use Illuminate\Support\Arr;

$array = [
    ['name' => 'Desk'],
    ['name' => 'Table'],
    ['name' => 'Chair'],
];

$sorted = array_values(Arr::sortDesc($array, function (array $value) {
    return $value['name'];
}));

/*
    [
        ['name' => 'Table'],
        ['name' => 'Desk'],
        ['name' => 'Chair'],
    ]
*/
```

<a name="method-array-sort-recursive"></a>
#### `Arr::sortRecursive()` {.collection-method}

`Arr::sortRecursive`方法对数组进行递归排序，对于数字索引子数组使用`sort`函数，对于关联子数组使用`ksort`函数：

```php
use Illuminate\Support\Arr;

$array = [
    ['Roman', 'Taylor', 'Li'],
    ['PHP', 'Ruby', 'JavaScript'],
    ['one' => 1, 'two' => 2, 'three' => 3],
];

$sorted = Arr::sortRecursive($array);

/*
    [
        ['JavaScript', 'PHP', 'Ruby'],
        ['one' => 1, 'three' => 3, 'two' => 2],
        ['Li', 'Roman', 'Taylor'],
    ]
*/
```

如果您希望结果按降序排列，可以使用`Arr::sortRecursiveDesc`方法。

```php
$sorted = Arr::sortRecursiveDesc($array);
```

<a name="method-array-string"></a>
#### `Arr::string()` {.collection-method}

`Arr::string`方法使用“点”表示法从深度嵌套数组中检索值（就像[到达::获取()](#method-array-get)一样），但如果请求的值不是`string`，则抛出`InvalidArgumentException`：

```php
use Illuminate\Support\Arr;

$array = ['name' => 'Joe', 'languages' => ['PHP', 'Ruby']];

$value = Arr::string($array, 'name');

// Joe

$value = Arr::string($array, 'languages');

// throws InvalidArgumentException
```

<a name="method-array-take"></a>
#### `Arr::take()` {.collection-method}

`Arr::take`方法返回一个具有指定项数的新数组：

```php
use Illuminate\Support\Arr;

$array = [0, 1, 2, 3, 4, 5];

$chunk = Arr::take($array, 3);

// [0, 1, 2]
```

您还可以传递一个负整数以从数组末尾获取指定数量的项目：

```php
$array = [0, 1, 2, 3, 4, 5];

$chunk = Arr::take($array, -2);

// [4, 5]
```

<a name="method-array-to-css-classes"></a>
#### `Arr::toCssClasses()` {.collection-method}

`Arr::toCssClasses`方法有条件地编译CSS类字符串。该方法接受一个类数组，其中数组键包含您要添加的一个或多个类，而值是一个布尔表达式。如果数组元素有数字键，它将始终包含在渲染的类列表中：

```php
use Illuminate\Support\Arr;

$isActive = false;
$hasError = true;

$array = ['p-4', 'font-bold' => $isActive, 'bg-red' => $hasError];

$classes = Arr::toCssClasses($array);

/*
    'p-4 bg-red'
*/
```

<a name="method-array-to-css-styles"></a>
#### `Arr::toCssStyles()` {.collection-method}

`Arr::toCssStyles`方法有条件地编译CSS样式字符串。该方法接受 CSS 声明数组，其中数组键包含您要添加的 CSS 声明，而值是布尔表达式。如果数组元素有数字键，它将始终包含在编译的 CSS 样式字符串中：

```php
use Illuminate\Support\Arr;

$hasColor = true;

$array = ['background-color: blue', 'color: blue' => $hasColor];

$classes = Arr::toCssStyles($array);

/*
    'background-color: blue; color: blue;'
*/
```

此方法为Laravel的功能提供支持，允许[将类与Blade组件的属性包合并](/docs/{{version}}/blade#conditionally-merge-classes)以及`@class` [Blade指令](/docs/{{version}}/blade#conditional-classes)。

<a name="method-array-undot"></a>
#### `Arr::undot()` {.collection-method}

`Arr::undot`方法将使用“点”表示法的单维数组展开为多维数组：

```php
use Illuminate\Support\Arr;

$array = [
    'user.name' => 'Kevin Malone',
    'user.occupation' => 'Accountant',
];

$array = Arr::undot($array);

// ['user' => ['name' => 'Kevin Malone', 'occupation' => 'Accountant']]
```

<a name="method-array-where"></a>
#### `Arr::where()` {.collection-method}

`Arr::where`方法使用给定的闭包过滤数组：

```php
use Illuminate\Support\Arr;

$array = [100, '200', 300, '400', 500];

$filtered = Arr::where($array, function (string|int $value, int $key) {
    return is_string($value);
});

// [1 => '200', 3 => '400']
```

<a name="method-array-where-not-null"></a>
#### `Arr::whereNotNull()` {.collection-method}

`Arr::whereNotNull`方法从给定数组中删除所有`null`值：

```php
use Illuminate\Support\Arr;

$array = [0, null];

$filtered = Arr::whereNotNull($array);

// [0 => 0]
```

<a name="method-array-wrap"></a>
#### `Arr::wrap()` {.collection-method}

`Arr::wrap`方法将给定值包装在数组中。如果给定值已经是一个数组，它将不加修改地返回：

```php
use Illuminate\Support\Arr;

$string = 'Laravel';

$array = Arr::wrap($string);

// ['Laravel']
```

如果给定值为`null`，则返回空数组：

```php
use Illuminate\Support\Arr;

$array = Arr::wrap(null);

// []
```

<a name="method-data-fill"></a>
#### `data_fill()` {.collection-method}

`data_fill`函数使用“点”表示法在嵌套数组或对象中设置缺失值：

```php
$data = ['products' => ['desk' => ['price' => 100]]];

data_fill($data, 'products.desk.price', 200);

// ['products' => ['desk' => ['price' => 100]]]

data_fill($data, 'products.desk.discount', 10);

// ['products' => ['desk' => ['price' => 100, 'discount' => 10]]]
```

此函数还接受星号作为通配符，并将相应地填充目标：

```php
$data = [
    'products' => [
        ['name' => 'Desk 1', 'price' => 100],
        ['name' => 'Desk 2'],
    ],
];

data_fill($data, 'products.*.price', 200);

/*
    [
        'products' => [
            ['name' => 'Desk 1', 'price' => 100],
            ['name' => 'Desk 2', 'price' => 200],
        ],
    ]
*/
```

<a name="method-data-get"></a>
#### `data_get()` {.collection-method}

`data_get`函数使用“点”表示法从嵌套数组或对象中检索值：

```php
$data = ['products' => ['desk' => ['price' => 100]]];

$price = data_get($data, 'products.desk.price');

// 100
```

`data_get`函数还接受一个默认值，如果没有找到指定的键，则返回该默认值：

```php
$discount = data_get($data, 'products.desk.discount', 0);

// 0
```

该函数还接受使用星号的通配符，它可以针对数组或对象的任何键：

```php
$data = [
    'product-one' => ['name' => 'Desk 1', 'price' => 100],
    'product-two' => ['name' => 'Desk 2', 'price' => 150],
];

data_get($data, '*.name');

// ['Desk 1', 'Desk 2'];
```

`{first}`和`{last}`占位符可用于检索数组中的第一项或最后一项：

```php
$flight = [
    'segments' => [
        ['from' => 'LHR', 'departure' => '9:00', 'to' => 'IST', 'arrival' => '15:00'],
        ['from' => 'IST', 'departure' => '16:00', 'to' => 'PKX', 'arrival' => '20:00'],
    ],
];

data_get($flight, 'segments.{first}.arrival');

// 15:00
```

<a name="method-data-set"></a>
#### `data_set()` {.collection-method}

`data_set`函数使用“点”表示法在嵌套数组或对象中设置一个值：

```php
$data = ['products' => ['desk' => ['price' => 100]]];

data_set($data, 'products.desk.price', 200);

// ['products' => ['desk' => ['price' => 200]]]
```

此函数还接受使用星号的通配符，并将相应地在目标上设置值：

```php
$data = [
    'products' => [
        ['name' => 'Desk 1', 'price' => 100],
        ['name' => 'Desk 2', 'price' => 150],
    ],
];

data_set($data, 'products.*.price', 200);

/*
    [
        'products' => [
            ['name' => 'Desk 1', 'price' => 200],
            ['name' => 'Desk 2', 'price' => 200],
        ],
    ]
*/
```

默认情况下，任何现有值都会被覆盖。如果您只想设置一个不存在的值，您可以将`false`作为第四个参数传递给函数：

```php
$data = ['products' => ['desk' => ['price' => 100]]];

data_set($data, 'products.desk.price', 200, overwrite: false);

// ['products' => ['desk' => ['price' => 100]]]
```

<a name="method-data-forget"></a>
#### `data_forget()` {.collection-method}

`data_forget`函数使用“点”表示法删除嵌套数组或对象中的值：

```php
$data = ['products' => ['desk' => ['price' => 100]]];

data_forget($data, 'products.desk.price');

// ['products' => ['desk' => []]]
```

此函数还接受使用星号的通配符，并将相应地删除目标上的值：

```php
$data = [
    'products' => [
        ['name' => 'Desk 1', 'price' => 100],
        ['name' => 'Desk 2', 'price' => 150],
    ],
];

data_forget($data, 'products.*.price');

/*
    [
        'products' => [
            ['name' => 'Desk 1'],
            ['name' => 'Desk 2'],
        ],
    ]
*/
```

<a name="method-head"></a>
#### `head()` {.collection-method}

`head`函数返回给定数组中的第一个元素。如果数组为空，则返回`false`：

```php
$array = [100, 200, 300];

$first = head($array);

// 100
```

<a name="method-last"></a>
#### `last()` {.collection-method}

`last`函数返回给定数组中的最后一个元素。如果数组为空，则返回`false`：

```php
$array = [100, 200, 300];

$last = last($array);

// 300
```

<a name="numbers"></a>
## 数字

<a name="method-number-abbreviate"></a>
#### `Number::abbreviate()` {.collection-method}

`Number::abbreviate`方法返回所提供数值的人类可读格式，以及单位缩写：

```php
use Illuminate\Support\Number;

$number = Number::abbreviate(1000);

// 1K

$number = Number::abbreviate(489939);

// 490K

$number = Number::abbreviate(1230000, precision: 2);

// 1.23M
```

<a name="method-number-clamp"></a>
#### `Number::clamp()` {.collection-method}

`Number::clamp`方法确保给定的数字保持在指定的范围内。如果数字小于最小值，则返回最小值。如果数字大于最大值，则返回最大值：

```php
use Illuminate\Support\Number;

$number = Number::clamp(105, min: 10, max: 100);

// 100

$number = Number::clamp(5, min: 10, max: 100);

// 10

$number = Number::clamp(10, min: 10, max: 100);

// 10

$number = Number::clamp(20, min: 10, max: 100);

// 20
```

<a name="method-number-currency"></a>
#### `Number::currency()` {.collection-method}

`Number::currency`方法以字符串形式返回给定值的货币表示形式：

```php
use Illuminate\Support\Number;

$currency = Number::currency(1000);

// $1,000.00

$currency = Number::currency(1000, in: 'EUR');

// €1,000.00

$currency = Number::currency(1000, in: 'EUR', locale: 'de');

// 1.000,00 €

$currency = Number::currency(1000, in: 'EUR', locale: 'de', precision: 0);

// 1.000 €
```

<a name="method-default-currency"></a>
#### `Number::defaultCurrency()` {.collection-method}

`Number::defaultCurrency`方法返回`Number`类使用的默认货币：

```php
use Illuminate\Support\Number;

$currency = Number::defaultCurrency();

// USD
```

<a name="method-default-locale"></a>
#### `Number::defaultLocale()` {.collection-method}

`Number::defaultLocale`方法返回`Number`类使用的默认语言环境：

```php
use Illuminate\Support\Number;

$locale = Number::defaultLocale();

// en
```

<a name="method-number-file-size"></a>
#### `Number::fileSize()` {.collection-method}

`Number::fileSize`方法将给定字节值的文件大小表示形式返回为字符串：

```php
use Illuminate\Support\Number;

$size = Number::fileSize(1024);

// 1 KB

$size = Number::fileSize(1024 * 1024);

// 1 MB

$size = Number::fileSize(1024, precision: 2);

// 1.00 KB
```

<a name="method-number-for-humans"></a>
#### `Number::forHumans()` {.collection-method}

`Number::forHumans`方法返回所提供数值的人类可读格式：

```php
use Illuminate\Support\Number;

$number = Number::forHumans(1000);

// 1 thousand

$number = Number::forHumans(489939);

// 490 thousand

$number = Number::forHumans(1230000, precision: 2);

// 1.23 million
```

<a name="method-number-format"></a>
#### `Number::format()` {.collection-method}

`Number::format`方法将给定的数字格式化为区域设置特定的字符串：

```php
use Illuminate\Support\Number;

$number = Number::format(100000);

// 100,000

$number = Number::format(100000, precision: 2);

// 100,000.00

$number = Number::format(100000.123, maxPrecision: 2);

// 100,000.12

$number = Number::format(100000, locale: 'de');

// 100.000
```

<a name="method-number-ordinal"></a>
#### `Number::ordinal()` {.collection-method}

`Number::ordinal`方法返回数字的序数表示：

```php
use Illuminate\Support\Number;

$number = Number::ordinal(1);

// 1st

$number = Number::ordinal(2);

// 2nd

$number = Number::ordinal(21);

// 21st
```

<a name="method-number-pairs"></a>
#### `Number::pairs()` {.collection-method}

`Number::pairs`方法根据指定的范围和步长值生成数字对（子范围）的数组。此方法可用于将较大范围的数字划分为较小的、可管理的子范围，例如分页或批处理任务。 `pairs`方法返回一个数组数组，其中每个内部数组代表一对数字（子范围）：

```php
use Illuminate\Support\Number;

$result = Number::pairs(25, 10);

// [[0, 9], [10, 19], [20, 25]]

$result = Number::pairs(25, 10, offset: 0);

// [[0, 10], [10, 20], [20, 25]]
```

<a name="method-number-parse"></a>
#### `Number::parse()` {.collection-method}

`Number::parse`方法使用PHP的`NumberFormatter`解析本地化的数字字符串：

```php
use Illuminate\Support\Number;

$result = Number::parse('10,123', locale: 'en');

// 10123.0

$result = Number::parse('10,123', locale: 'fr');

// 10.123
```

<a name="method-number-parse-int"></a>
#### `Number::parseInt()` {.collection-method}

`Number::parseInt`方法根据指定的语言环境将字符串解析为整数：

```php
use Illuminate\Support\Number;

$result = Number::parseInt('10.123');

// (int) 10

$result = Number::parseInt('10,123', locale: 'fr');

// (int) 10
```

<a name="method-number-parse-float"></a>
#### `Number::parseFloat()` {.collection-method}

`Number::parseFloat`方法根据指定的语言环境将字符串解析为浮点型：

```php
use Illuminate\Support\Number;

$result = Number::parseFloat('10');

// (float) 10.0

$result = Number::parseFloat('10', locale: 'fr');

// (float) 10.0
```

<a name="method-number-percentage"></a>
#### `Number::percentage()` {.collection-method}

`Number::percentage`方法以字符串形式返回给定值的百分比表示形式：

```php
use Illuminate\Support\Number;

$percentage = Number::percentage(10);

// 10%

$percentage = Number::percentage(10, precision: 2);

// 10.00%

$percentage = Number::percentage(10.123, maxPrecision: 2);

// 10.12%

$percentage = Number::percentage(10, precision: 2, locale: 'de');

// 10,00%
```

<a name="method-number-spell"></a>
#### `Number::spell()` {.collection-method}

`Number::spell`方法将给定的数字转换为一串单词：

```php
use Illuminate\Support\Number;

$number = Number::spell(102);

// one hundred and two

$number = Number::spell(88, locale: 'fr');

// quatre-vingt-huit
```

`after`参数允许您指定一个值，后面的所有数字都应该拼写出来：

```php
$number = Number::spell(10, after: 10);

// 10

$number = Number::spell(11, after: 10);

// eleven
```

`until`参数允许您指定一个值，在该值之前应拼写出所有数字：

```php
$number = Number::spell(5, until: 10);

// five

$number = Number::spell(10, until: 10);

// 10
```

<a name="method-number-spell-ordinal"></a>
#### `Number::spellOrdinal()` {.collection-method}

`Number::spellOrdinal`方法将数字的序数表示形式返回为字符串：

```php
use Illuminate\Support\Number;

$number = Number::spellOrdinal(1);

// first

$number = Number::spellOrdinal(2);

// second

$number = Number::spellOrdinal(21);

// twenty-first
```

<a name="method-number-trim"></a>
#### `Number::trim()` {.collection-method}

`Number::trim`方法删除给定数字小数点后的所有尾随零数字：

```php
use Illuminate\Support\Number;

$number = Number::trim(12.0);

// 12

$number = Number::trim(12.30);

// 12.3
```

<a name="method-number-use-locale"></a>
#### `Number::useLocale()` {.collection-method}

`Number::useLocale`方法全局设置默认数字区域设置，这会影响后续调用`Number`类方法时数字和货币的格式：

```php
use Illuminate\Support\Number;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Number::useLocale('de');
}
```

<a name="method-number-with-locale"></a>
#### `Number::withLocale()` {.collection-method}

`Number::withLocale`方法使用指定的语言环境执行给定的闭包，然后在回调执行后恢复原始语言环境：

```php
use Illuminate\Support\Number;

$number = Number::withLocale('de', function () {
    return Number::format(1500);
});
```

<a name="method-number-use-currency"></a>
#### `Number::useCurrency()` {.collection-method}

`Number::useCurrency`方法全局设置默认数字货币，这会影响后续调用`Number`类方法时货币的格式化方式：

```php
use Illuminate\Support\Number;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Number::useCurrency('GBP');
}
```

<a name="method-number-with-currency"></a>
#### `Number::withCurrency()` {.collection-method}

`Number::withCurrency`方法使用指定的货币执行给定的闭包，然后在回调执行后恢复原始货币：

```php
use Illuminate\Support\Number;

$number = Number::withCurrency('GBP', function () {
    // ...
});
```

<a name="paths"></a>
## 路径

<a name="method-app-path"></a>
#### `app_path()` {.collection-method}

`app_path`函数返回应用程序`app`目录的完全限定路径。您还可以使用`app_path`函数生成相对于应用程序目录的文件的完全限定路径：

```php
$path = app_path();

$path = app_path('Http/Controllers/Controller.php');
```

<a name="method-base-path"></a>
#### `base_path()` {.collection-method}

`base_path`函数返回应用程序根目录的完全限定路径。您还可以使用`base_path`函数生成给定文件相对于项目根目录的完全限定路径：

```php
$path = base_path();

$path = base_path('vendor/bin');
```

<a name="method-config-path"></a>
#### `config_path()` {.collection-method}

`config_path`函数返回应用程序`config`目录的完全限定路径。您还可以使用`config_path`函数在应用程序的配置目录中生成给定文件的完全限定路径：

```php
$path = config_path();

$path = config_path('app.php');
```

<a name="method-database-path"></a>
#### `database_path()` {.collection-method}

`database_path`函数返回应用程序`database`目录的完全限定路径。您还可以使用`database_path`函数生成数据库目录中给定文件的完全限定路径：

```php
$path = database_path();

$path = database_path('factories/UserFactory.php');
```

<a name="method-lang-path"></a>
#### `lang_path()` {.collection-method}

`lang_path`函数返回应用程序`lang`目录的完全限定路径。您还可以使用`lang_path`函数生成目录中给定文件的完全限定路径：

```php
$path = lang_path();

$path = lang_path('en/messages.php');
```

> [!NOTE]
> 默认情况下，Laravel应用程序骨架不包含`lang`目录。如果您想自定义Laravel的语言文件，可以通过`lang:publish` Artisan命令发布。

<a name="method-public-path"></a>
#### `public_path()` {.collection-method}

`public_path`函数返回应用程序`public`目录的完全限定路径。您还可以使用`public_path`函数生成公共目录中给定文件的完全限定路径：

```php
$path = public_path();

$path = public_path('css/app.css');
```

<a name="method-resource-path"></a>
#### `resource_path()` {.collection-method}

`resource_path`函数返回应用程序`resources`目录的完全限定路径。您还可以使用`resource_path`函数生成资源目录中给定文件的完全限定路径：

```php
$path = resource_path();

$path = resource_path('sass/app.scss');
```

<a name="method-storage-path"></a>
#### `storage_path()` {.collection-method}

`storage_path`函数返回应用程序`storage`目录的完全限定路径。您还可以使用`storage_path`函数生成存储目录中给定文件的完全限定路径：

```php
$path = storage_path();

$path = storage_path('app/file.txt');
```

<a name="urls"></a>
## 网址

<a name="method-action"></a>
#### `action()` {.collection-method}

`action`函数为给定的控制器操作生成一个 URL：

```php
use App\Http\Controllers\HomeController;

$url = action([HomeController::class, 'index']);
```

如果该方法接受路由参数，您可以将它们作为第二个参数传递给该方法：

```php
$url = action([UserController::class, 'profile'], ['id' => 1]);
```

<a name="method-asset"></a>
#### `asset()` {.collection-method}

`asset`函数使用当前请求方案（HTTP 或 HTTPS）生成资源的 URL：

```php
$url = asset('img/photo.jpg');
```

您可以通过在`.env`文件中设置`ASSET_URL`变量来配置资源URL主机。如果您将资源托管在 Amazon S3 或其他 CDN 等外部服务上，这会很有用：

```php
// ASSET_URL=http://example.com/assets

$url = asset('img/photo.jpg'); // http://example.com/assets/img/photo.jpg
```

<a name="method-route"></a>
#### `route()` {.collection-method}

`route`函数为给定的[命名路由](/docs/{{version}}/routing#named-routes)生成一个 URL：

```php
$url = route('route.name');
```

如果路由接受参数，您可以将它们作为第二个参数传递给函数：

```php
$url = route('route.name', ['id' => 1]);
```

默认情况下，`route`函数生成绝对URL。如果你想生成一个相对URL，你可以将`false`作为第三个参数传递给函数：

```php
$url = route('route.name', ['id' => 1], false);
```

<a name="method-secure-asset"></a>
#### `secure_asset()` {.collection-method}

`secure_asset`函数使用 HTTPS 生成资源的 URL：

```php
$url = secure_asset('img/photo.jpg');
```

<a name="method-secure-url"></a>
#### `secure_url()` {.collection-method}

`secure_url`函数生成给定路径的完全限定的 HTTPS URL。其他 URL 段可以在函数的第二个参数中传递：

```php
$url = secure_url('user/profile');

$url = secure_url('user/profile', [1]);
```

<a name="method-to-action"></a>
#### `to_action()` {.collection-method}

`to_action`函数为给定的控制器动作生成[重定向 HTTP 响应](/docs/{{version}}/responses#redirects)：

```php
use App\Http\Controllers\UserController;

return to_action([UserController::class, 'show'], ['user' => 1]);
```

如有必要，您可以将应分配给重定向的 HTTP 状态代码和任何其他响应标头作为第三个和第四个参数传递给`to_action`方法：

```php
return to_action(
    [UserController::class, 'show'],
    ['user' => 1],
    302,
    ['X-Framework' => 'Laravel']
);
```

<a name="method-to-route"></a>
#### `to_route()` {.collection-method}

`to_route`函数针对给定的[命名路由](/docs/{{version}}/routing#named-routes)生成[重定向 HTTP 响应](/docs/{{version}}/responses#redirects)：

```php
return to_route('users.show', ['user' => 1]);
```

如有必要，您可以将应分配给重定向的 HTTP 状态代码和任何其他响应标头作为第三个和第四个参数传递给`to_route`方法：

```php
return to_route('users.show', ['user' => 1], 302, ['X-Framework' => 'Laravel']);
```

<a name="method-uri"></a>
#### `uri()` {.collection-method}

`uri`函数为给定的 URI 生成一个[链式 URI 实例](#uri)：

```php
$uri = uri('https://example.com')
    ->withPath('/users')
    ->withQuery(['page' => 1]);
```

如果给`uri`函数一个包含可调用控制器和方法对的数组，该函数将为控制器方法的路由路径创建一个`Uri`实例：

```php
use App\Http\Controllers\UserController;

$uri = uri([UserController::class, 'show'], ['user' => $user]);
```

如果控制器是可调用的，您可以简单地提供控制器类名：

```php
use App\Http\Controllers\UserIndexController;

$uri = uri(UserIndexController::class);
```

如果赋予`uri`函数的值与[命名路由](/docs/{{version}}/routing#named-routes)的名称匹配，将为该路由的路径生成一个`Uri`实例：

```php
$uri = uri('users.show', ['user' => $user]);
```

<a name="method-url"></a>
#### `url()` {.collection-method}

`url`函数生成给定路径的完全限定 URL：

```php
$url = url('user/profile');

$url = url('user/profile', [1]);
```

如果没有提供路径，则返回`Illuminate\Routing\UrlGenerator`实例：

```php
$current = url()->current();

$full = url()->full();

$previous = url()->previous();
```

有关使用`url`功能的更多信息，请参阅[URL生成文档](/docs/{{version}}/urls#generating-urls)。

<a name="miscellaneous"></a>
## 杂项

<a name="method-abort"></a>
#### `abort()` {.collection-method}

`abort`函数抛出[HTTP 异常](/docs/{{version}}/errors#http-exceptions)，将由[异常处理函数](/docs/{{version}}/errors#handling-exceptions)渲染：

```php
abort(403);
```

您还可以提供应发送到浏览器的异常消息和自定义 HTTP 响应标头：

```php
abort(403, 'Unauthorized.', $headers);
```

<a name="method-abort-if"></a>
#### `abort_if()` {.collection-method}

如果给定的布尔表达式的计算结果为`true`，`abort_if`函数将引发 HTTP 异常：

```php
abort_if(! Auth::user()->isAdmin(), 403);
```

与`abort`方法一样，您还可以提供异常的响应文本作为函数的第三个参数，并提供自定义响应标头数组作为函数的第四个参数。

<a name="method-abort-unless"></a>
#### `abort_unless()` {.collection-method}

如果给定的布尔表达式的计算结果为`false`，`abort_unless`函数将引发 HTTP 异常：

```php
abort_unless(Auth::user()->isAdmin(), 403);
```

与`abort`方法一样，您还可以提供异常的响应文本作为函数的第三个参数，并提供自定义响应标头数组作为函数的第四个参数。

<a name="method-app"></a>
#### `app()` {.collection-method}

`app`函数返回[服务容器](/docs/{{version}}/container)实例：

```php
$container = app();
```

您可以传递类或接口名称以从容器中解析它：

```php
$api = app('HelpSpot\API');
```

<a name="method-auth"></a>
#### `auth()` {.collection-method}

`auth`函数返回[验证器](/docs/{{version}}/authentication)实例。您可以使用它作为`Auth`门面的替代方案：

```php
$user = auth()->user();
```

如果需要，您可以指定要访问哪个守卫实例：

```php
$user = auth('admin')->user();
```

<a name="method-back"></a>
#### `back()` {.collection-method}

`back`函数生成一个[重定向 HTTP 响应](/docs/{{version}}/responses#redirects)到用户之前的位置：

```php
return back($status = 302, $headers = [], $fallback = '/');

return back();
```

<a name="method-bcrypt"></a>
#### `bcrypt()` {.collection-method}

`bcrypt`函数[哈希值](/docs/{{version}}/hashing)使用Bcrypt给定值。您可以使用此函数作为`Hash`门面的替代：

```php
$password = bcrypt('my-secret-password');
```

<a name="method-blank"></a>
#### `blank()` {.collection-method}

`blank`函数判断给定值是否为“空”：

```php
blank('');
blank('   ');
blank(null);
blank(collect());

// true

blank(0);
blank(true);
blank(false);

// false
```

`blank`的反函数见[充满](#method-filled)函数。

<a name="method-broadcast"></a>
#### `broadcast()` {.collection-method}

`broadcast`函数[广播](/docs/{{version}}/broadcasting)给它的监听器提供[事件](/docs/{{version}}/events)：

```php
broadcast(new UserRegistered($user));

broadcast(new UserRegistered($user))->toOthers();
```

<a name="method-broadcast-if"></a>
#### `broadcast_if()` {.collection-method}

如果给定的布尔表达式计算结果为`true`，则`broadcast_if`函数[广播](/docs/{{version}}/broadcasting)向其监听器提供给定的[事件](/docs/{{version}}/events)：

```php
broadcast_if($user->isActive(), new UserRegistered($user));

broadcast_if($user->isActive(), new UserRegistered($user))->toOthers();
```

<a name="method-broadcast-unless"></a>
#### `broadcast_unless()` {.collection-method}

如果给定的布尔表达式计算结果为`false`，则`broadcast_unless`函数[广播](/docs/{{version}}/broadcasting)向其监听器提供给定的[事件](/docs/{{version}}/events)：

```php
broadcast_unless($user->isBanned(), new UserRegistered($user));

broadcast_unless($user->isBanned(), new UserRegistered($user))->toOthers();
```

<a name="method-cache"></a>
#### `cache()` {.collection-method}

`cache`函数可用于从[缓存](/docs/{{version}}/cache)中获取值。如果给定的键在缓存中不存在，则将返回一个可选的默认值：

```php
$value = cache('key');

$value = cache('key', 'default');
```

您可以通过将键/值对数组传递给函数来将项目添加到缓存中。您还应该传递缓存值被视为有效的秒数或持续时间：

```php
cache(['key' => 'value'], 300);

cache(['key' => 'value'], now()->plus(seconds: 10));
```

<a name="method-class-uses-recursive"></a>
#### `class_uses_recursive()` {.collection-method}

`class_uses_recursive`函数返回一个类使用的所有trait，包括其所有父类使用的trait：

```php
$traits = class_uses_recursive(App\Models\User::class);
```

<a name="method-collect"></a>
#### `collect()` {.collection-method}

`collect`函数根据给定值创建一个[收藏](/docs/{{version}}/collections)实例：

```php
$collection = collect(['Taylor', 'Abigail']);
```

<a name="method-config"></a>
#### `config()` {.collection-method}

`config`函数获取[配置](/docs/{{version}}/configuration)变量的值。可以使用“点”语法访问配置值，其中包括文件名和您希望访问的选项。您还可以提供一个默认值，如果配置选项不存在，则返回该默认值：

```php
$value = config('app.timezone');

$value = config('app.timezone', $default);
```

您可以在运行时通过传递键/值对数组来设置配置变量。但请注意，此函数仅影响当前请求的配置值，不会更新您的实际配置值：

```php
config(['app.debug' => true]);
```

<a name="method-context"></a>
#### `context()` {.collection-method}

`context`函数从当前[上下文](/docs/{{version}}/context)中获取值。您还可以提供一个默认值，如果上下文键不存在，则返回该默认值：

```php
$value = context('trace_id');

$value = context('trace_id', $default);
```

您可以通过传递键/值对数组来设置上下文值：

```php
use Illuminate\Support\Str;

context(['trace_id' => Str::uuid()->toString()]);
```

<a name="method-cookie"></a>
#### `cookie()` {.collection-method}

`cookie`函数创建一个新的[Cookie](/docs/{{version}}/requests#cookies)实例：

```php
$cookie = cookie('name', 'value', $minutes);
```

<a name="method-csrf-field"></a>
#### `csrf_field()` {.collection-method}

`csrf_field`函数生成一个 HTML `hidden`输入字段，其中包含CSRF标记的值。例如使用[Blade语法](/docs/{{version}}/blade)：

```blade
{{ csrf_field() }}
```

<a name="method-csrf-token"></a>
#### `csrf_token()` {.collection-method}

`csrf_token`函数检索当前CSRF标记的值：

```php
$token = csrf_token();
```

<a name="method-decrypt"></a>
#### `decrypt()` {.collection-method}

`decrypt`功能[解密](/docs/{{version}}/encryption)给定值。您可以使用此函数作为`Crypt`门面的替代：

```php
$password = decrypt($value);
```

`decrypt`的反函数见[加密](#method-encrypt)函数。

<a name="method-dd"></a>
#### `dd()` {.collection-method}

`dd`函数转储给定的变量并结束脚本的执行：

```php
dd($value);

dd($value1, $value2, $value3, ...);
```

如果您不想停止脚本的执行，请使用[转储](#method-dump)函数代替。

<a name="method-dispatch"></a>
#### `dispatch()` {.collection-method}

`dispatch`函数将给定的[任务](/docs/{{version}}/queues#creating-jobs)推到Laravel [任务队列](/docs/{{version}}/queues)上：

```php
dispatch(new App\Jobs\SendEmails);
```

<a name="method-dispatch-sync"></a>
#### `dispatch_sync()` {.collection-method}

`dispatch_sync`函数将给定的任务推送到[同步](/docs/{{version}}/queues#synchronous-dispatching)队列，以便立即处理：

```php
dispatch_sync(new App\Jobs\SendEmails);
```

<a name="method-dump"></a>
#### `dump()` {.collection-method}

`dump`函数转储给定的变量：

```php
dump($value);

dump($value1, $value2, $value3, ...);
```

如果想在转储变量后停止执行脚本，请使用[DD](#method-dd)函数。

<a name="method-encrypt"></a>
#### `encrypt()` {.collection-method}

`encrypt`功能[加密](/docs/{{version}}/encryption)给定值。您可以使用此函数作为`Crypt`门面的替代：

```php
$secret = encrypt('my-secret-value');
```

`encrypt`的反函数见[解密](#method-decrypt)函数。

<a name="method-env"></a>
#### `env()` {.collection-method}

`env`函数检索[环境变量](/docs/{{version}}/configuration#environment-configuration)的值或返回默认值：

```php
$env = env('APP_ENV');

$env = env('APP_ENV', 'production');
```

> [!WARNING]
> 如果您在部署过程中执行`config:cache`命令，您应该确保您只从配置文件中调用`env`函数。一旦配置被缓存，`.env`文件将不会被加载，并且所有对`env`函数的调用将返回外部环境变量，例如服务器级或系统级环境变量或`null`。

<a name="method-event"></a>
#### `event()` {.collection-method}

`event`函数将给定的[事件](/docs/{{version}}/events)分派给它的监听者：

```php
event(new UserRegistered($user));
```

<a name="method-fake"></a>
#### `fake()` {.collection-method}

`fake`函数从容器解析[Faker](https://github.com/FakerPHP/Faker)单例，这在模型工厂、数据库数据填充、测试和原型视图中创建假数据时非常有用：

```blade
@for ($i = 0; $i < 10; $i++)
    <dl>
        <dt>Name</dt>
        <dd>{{ fake()->name() }}</dd>

        <dt>Email</dt>
        <dd>{{ fake()->unique()->safeEmail() }}</dd>
    </dl>
@endfor
```

默认情况下，`fake`功能将使用`config/app.php`配置中的`app.faker_locale`配置选项。通常，该配置选项是通过`APP_FAKER_LOCALE`环境变量设置的。您还可以通过将其传递给`fake`函数来指定区域设置。每个语言环境都会解析一个单独的单例：

```php
fake('nl_NL')->name();
```

<a name="method-filled"></a>
#### `filled()` {.collection-method}

`filled`函数判断给定值是否不为“空”：

```php
filled(0);
filled(true);
filled(false);

// true

filled('');
filled('   ');
filled(null);
filled(collect());

// false
```

`filled`的反函数见[空白](#method-blank)函数。

<a name="method-info"></a>
#### `info()` {.collection-method}

`info`函数会将信息写入您应用程序的[日志](/docs/{{version}}/logging)：

```php
info('Some helpful information!');
```

上下文数据数组也可以传递给函数：

```php
info('User login attempt failed.', ['id' => $user->id]);
```

<a name="method-literal"></a>
#### `literal()` {.collection-method}

`literal`函数创建一个新的[标准类](https://www.php.net/manual/en/class.stdclass.php)实例，并将给定的命名参数作为属性：

```php
$obj = literal(
    name: 'Joe',
    languages: ['PHP', 'Ruby'],
);

$obj->name; // 'Joe'
$obj->languages; // ['PHP', 'Ruby']
```

<a name="method-logger"></a>
#### `logger()` {.collection-method}

`logger`函数可用于向[日志](/docs/{{version}}/logging)写入`debug`级消息：

```php
logger('Debug message');
```

上下文数据数组也可以传递给函数：

```php
logger('User has logged in.', ['id' => $user->id]);
```

如果没有向函数传递任何值，将返回[记录器](/docs/{{version}}/logging)实例：

```php
logger()->error('You are not allowed here.');
```

<a name="method-method-field"></a>
#### `method_field()` {.collection-method}

`method_field`函数生成一个 HTML `hidden`输入字段，其中包含表单的 HTTP 动词的欺骗值。例如使用[Blade语法](/docs/{{version}}/blade)：

```blade
<form method="POST">
    {{ method_field('DELETE') }}
</form>
```

<a name="method-now"></a>
#### `now()` {.collection-method}

`now`函数为当前时间创建一个新的`Illuminate\Support\Carbon`实例：

```php
$now = now();
```

<a name="method-old"></a>
#### `old()` {.collection-method}

`old`功能[检索](/docs/{{version}}/requests#retrieving-input)和[旧输入](/docs/{{version}}/requests#old-input)值闪入会话：

```php
$value = old('value');

$value = old('value', 'default');
```

由于作为`old`函数的第二个参数提供的“默认值”通常是Eloquent模型的属性，因此Laravel允许您简单地将整个Eloquent模型作为第二个参数传递给`old`函数。这样做时，Laravel将假设提供给`old`函数的第一个参数是Eloquent属性的名称，该属性应被视为“默认值”：

```blade
{{ old('name', $user->name) }}

// Is equivalent to...

{{ old('name', $user) }}
```

<a name="method-once"></a>
#### `once()` {.collection-method}

`once`函数执行给定的回调并将结果在请求期间缓存在内存中。任何后续使用相同回调调用`once`函数都将返回之前缓存的结果：

```php
function random(): int
{
    return once(function () {
        return random_int(1, 1000);
    });
}

random(); // 123
random(); // 123 (cached result)
random(); // 123 (cached result)
```

当从对象实例内执行`once`函数时，缓存的结果对于该对象实例将是唯一的：

```php
<?php

class NumberService
{
    public function all(): array
    {
        return once(fn () => [1, 2, 3]);
    }
}

$service = new NumberService;

$service->all();
$service->all(); // (cached result)

$secondService = new NumberService;

$secondService->all();
$secondService->all(); // (cached result)
```
<a name="method-optional"></a>
#### `optional()` {.collection-method}

`optional`函数接受任何参数，并允许您访问该对象的属性或调用该对象的方法。如果给定的对象是`null`，属性和方法将返回`null`而不是导致错误：

```php
return optional($user->address)->street;

{!! old('name', optional($user)->name) !!}
```

`optional`函数还接受闭包作为其第二个参数。如果作为第一个参数提供的值不为 null，则将调用闭包：

```php
return optional(User::find($id), function (User $user) {
    return $user->name;
});
```

<a name="method-policy"></a>
#### `policy()` {.collection-method}

`policy`方法检索给定类的[策略](/docs/{{version}}/authorization#creating-policies)实例：

```php
$policy = policy(App\Models\User::class);
```

<a name="method-redirect"></a>
#### `redirect()` {.collection-method}

`redirect`函数返回[重定向 HTTP 响应](/docs/{{version}}/responses#redirects)，或者如果不带参数调用则返回重定向器实例：

```php
return redirect($to = null, $status = 302, $headers = [], $secure = null);

return redirect('/home');

return redirect()->route('route.name');
```

<a name="method-report"></a>
#### `report()` {.collection-method}

`report`函数将使用你的[异常处理函数](/docs/{{version}}/errors#handling-exceptions)报告异常：

```php
report($e);
```

`report`函数也接受字符串作为参数。当向函数提供字符串时，该函数将创建一个异常，并将给定的字符串作为其消息：

```php
report('Something went wrong.');
```

<a name="method-report-if"></a>
#### `report_if()` {.collection-method}

如果给定的布尔表达式的计算结果为`true`，`report_if`函数将使用[异常处理函数](/docs/{{version}}/errors#handling-exceptions)报告异常：

```php
report_if($shouldReport, $e);

report_if($shouldReport, 'Something went wrong.');
```

<a name="method-report-unless"></a>
#### `report_unless()` {.collection-method}

如果给定的布尔表达式的计算结果为`false`，`report_unless`函数将使用[异常处理函数](/docs/{{version}}/errors#handling-exceptions)报告异常：

```php
report_unless($reportingDisabled, $e);

report_unless($reportingDisabled, 'Something went wrong.');
```

<a name="method-request"></a>
#### `request()` {.collection-method}

`request`函数返回当前[要求](/docs/{{version}}/requests)实例或从当前请求中获取输入字段的值：

```php
$request = request();

$value = request('key', $default);
```

<a name="method-rescue"></a>
#### `rescue()` {.collection-method}

`rescue`函数执行给定的闭包并捕获执行期间发生的任何异常。所有捕获到的异常都会发送到您的[异常处理函数](/docs/{{version}}/errors#handling-exceptions)；但是，请求将继续处理：

```php
return rescue(function () {
    return $this->method();
});
```

您还可以将第二个参数传递给`rescue`函数。如果执行闭包时发生异常，则该参数将是应返回的“默认”值：

```php
return rescue(function () {
    return $this->method();
}, false);

return rescue(function () {
    return $this->method();
}, function () {
    return $this->failure();
});
```

可以向`rescue`函数提供`report`参数来确定是否应通过`report`函数报告异常：

```php
return rescue(function () {
    return $this->method();
}, report: function (Throwable $throwable) {
    return $throwable instanceof InvalidArgumentException;
});
```

<a name="method-resolve"></a>
#### `resolve()` {.collection-method}

`resolve`函数使用[服务容器](/docs/{{version}}/container)将给定的类或接口名称解析为实例：

```php
$api = resolve('HelpSpot\API');
```

<a name="method-response"></a>
#### `response()` {.collection-method}

`response`函数创建[反应](/docs/{{version}}/responses)实例或获取响应工厂的实例：

```php
return response('Hello World', 200, $headers);

return response()->json(['foo' => 'bar'], 200, $headers);
```

<a name="method-retry"></a>
#### `retry()` {.collection-method}

`retry`函数尝试执行给定的回调，直到满足给定的最大尝试阈值。如果回调没有抛出异常，则返回其返回值。如果回调抛出异常，它将自动重试。如果超过最大尝试次数，则会抛出异常：

```php
return retry(5, function () {
    // Attempt 5 times while resting 100ms between attempts...
}, 100);
```

睡眠持续时间也接受`CarbonInterval`实例：

```php
use function Illuminate\Support\seconds;

return retry(5, function () {
    // Attempt 5 times while resting 5 seconds between attempts...
}, seconds(5));
```

如果你想手动计算两次尝试之间休眠的毫秒数，你可以将一个闭包作为第三个参数传递给`retry`函数：

```php
use Exception;

return retry(5, function () {
    // ...
}, function (int $attempt, Exception $exception) {
    return $attempt * 100;
});
```

为了方便起见，您可以提供一个数组作为`retry`函数的第一个参数。该数组将用于确定后续尝试之间休眠的毫秒数：

```php
return retry([100, 200], function () {
    // Sleep for 100ms on first retry, 200ms on second retry...
});
```

要仅在特定条件下重试，您可以将闭包作为第四个参数传递给`retry`函数：

```php
use App\Exceptions\TemporaryException;
use Exception;

return retry(5, function () {
    // ...
}, 100, function (Exception $exception) {
    return $exception instanceof TemporaryException;
});
```

<a name="method-session"></a>
#### `session()` {.collection-method}

`session`函数可用于获取或设置[会话](/docs/{{version}}/session)值：

```php
$value = session('key');
```

您可以通过将键/值对数组传递给函数来设置值：

```php
session(['chairs' => 7, 'instruments' => 3]);
```

如果没有值传递给函数，将返回会话存储：

```php
$value = session()->get('key');

session()->put('key', $value);
```

<a name="method-tap"></a>
#### `tap()` {.collection-method}

`tap`函数接受两个参数：任意的`$value`和一个闭包。 `$value`将被传递给闭包，然后由`tap`函数返回。闭包的返回值是无关紧要的：

```php
$user = tap(User::first(), function (User $user) {
    $user->name = 'Taylor';

    $user->save();
});
```

如果没有将闭包传递给`tap`函数，则可以调用给定`$value`上的任何方法。您调用的方法的返回值将始终为`$value`，无论该方法在其定义中实际返回什么。例如，Eloquent `update`方法通常返回一个整数。但是，我们可以通过将`update`方法调用链接到`tap`函数来强制该方法返回模型本身：

```php
$user = tap($user)->update([
    'name' => $name,
    'email' => $email,
]);
```

要向类添加`tap`方法，您可以向该类添加`Illuminate\Support\Traits\Tappable`trait。此trait的`tap`方法接受闭包作为其唯一参数。对象实例本身会被传递给Closure，然后由`tap`方法返回：

```php
return $user->tap(function (User $user) {
    // ...
});
```

<a name="method-throw-if"></a>
#### `throw_if()` {.collection-method}

如果给定的布尔表达式的计算结果为`true`，`throw_if`函数将抛出给定的异常：

```php
throw_if(! Auth::user()->isAdmin(), AuthorizationException::class);

throw_if(
    ! Auth::user()->isAdmin(),
    AuthorizationException::class,
    'You are not allowed to access this page.'
);
```

<a name="method-throw-unless"></a>
#### `throw_unless()` {.collection-method}

如果给定的布尔表达式的计算结果为`false`，`throw_unless`函数将抛出给定的异常：

```php
throw_unless(Auth::user()->isAdmin(), AuthorizationException::class);

throw_unless(
    Auth::user()->isAdmin(),
    AuthorizationException::class,
    'You are not allowed to access this page.'
);
```

<a name="method-today"></a>
#### `today()` {.collection-method}

`today`函数为当前日期创建一个新的`Illuminate\Support\Carbon`实例：

```php
$today = today();
```

<a name="method-trait-uses-recursive"></a>
#### `trait_uses_recursive()` {.collection-method}

`trait_uses_recursive`函数返回某个trait使用的所有trait：

```php
$traits = trait_uses_recursive(\Illuminate\Notifications\Notifiable::class);
```

<a name="method-transform"></a>
#### `transform()` {.collection-method}

如果给定值不为[空白](#method-blank)，`transform`函数将执行闭包，然后返回闭包的返回值：

```php
$callback = function (int $value) {
    return $value * 2;
};

$result = transform(5, $callback);

// 10
```

默认值或闭包可以作为第三个参数传递给函数。如果给定值为空，则返回该值：

```php
$result = transform(null, $callback, 'The value is blank');

// The value is blank
```

<a name="method-validator"></a>
#### `validator()` {.collection-method}

`validator`函数使用给定的参数创建一个新的[验证者](/docs/{{version}}/validation)实例。您可以使用它作为`Validator`门面的替代方案：

```php
$validator = validator($data, $rules, $messages);
```

<a name="method-value"></a>
#### `value()` {.collection-method}

`value`函数返回给定的值。但是，如果将闭包传递给函数，则将执行闭包并返回其返回值：

```php
$result = value(true);

// true

$result = value(function () {
    return false;
});

// false
```

附加参数可以传递给`value`函数。如果第一个参数是闭包，则附加参数将作为参数传递给闭包，否则它们将被忽略：

```php
$result = value(function (string $name) {
    return $name;
}, 'Taylor');

// 'Taylor'
```

<a name="method-view"></a>
#### `view()` {.collection-method}

`view`函数检索[视图](/docs/{{version}}/views)实例：

```php
return view('auth.login');
```

<a name="method-with"></a>
#### `with()` {.collection-method}

`with`函数返回给定的值。如果将闭包作为第二个参数传递给函数，则将执行闭包并返回其返回值：

```php
$callback = function (mixed $value) {
    return is_numeric($value) ? $value * 2 : 0;
};

$result = with(5, $callback);

// 10

$result = with(null, $callback);

// 0

$result = with(5, null);

// 5
```

<a name="method-when"></a>
#### `when()` {.collection-method}

如果给定条件的计算结果为`true`，`when`函数将返回给定的值。否则，返回`null`。如果将闭包作为第二个参数传递给函数，则将执行闭包并返回其返回值：

```php
$value = when(true, 'Hello World');

$value = when(true, fn () => 'Hello World');
```

`when`函数主要用于有条件地渲染 HTML 属性：

```blade
<div {!! when($condition, 'wire:poll="calculate"') !!}>
    ...
</div>
```

<a name="other-utilities"></a>
## 其他实用程序

<a name="benchmarking"></a>
### 标杆管理

有时您可能希望快速测试应用程序某些部分的性能。在这些情况下，您可以利用`Benchmark`支持类来测量完成给定回调所需的毫秒数：

```php
<?php

use App\Models\User;
use Illuminate\Support\Benchmark;

Benchmark::dd(fn () => User::find(1)); // 0.1 ms

Benchmark::dd([
    'Scenario 1' => fn () => User::count(), // 0.5 ms
    'Scenario 2' => fn () => User::all()->count(), // 20.0 ms
]);
```

默认情况下，给定的回调将执行一次（一次迭代），其持续时间将显示在浏览器/控制台中。

要多次调用回调，您可以指定应调用回调的迭代次数作为方法的第二个参数。当多次执行回调时，`Benchmark`类将返回在所有迭代中执行回调所花费的平均毫秒数：

```php
Benchmark::dd(fn () => User::count(), iterations: 10); // 0.5 ms
```

有时，您可能希望对回调的执行进行基准测试，同时仍获取回调返回的值。 `value`方法将返回一个元组，其中包含回调返回的值以及执行回调所花费的毫秒数：

```php
[$count, $duration] = Benchmark::value(fn () => User::count());
```

<a name="dates"></a>
### 日期与时间

Laravel包含[Carbon](https://carbon.nesbot.com/guide/getting-started/introduction.html)，一个强大的日期和时间操作库。要创建新的`Carbon`实例，您可以调用`now`函数。此功能在您的Laravel应用程序中全局可用：

```php
$now = now();
```

或者，您可以使用`Illuminate\Support\Carbon`类创建一个新的`Carbon`实例：

```php
use Illuminate\Support\Carbon;

$now = Carbon::now();
```

Laravel还用`plus`和`minus`方法增强了`Carbon`实例，允许轻松操作实例的日期和时间：

```php
return now()->plus(minutes: 5);
return now()->plus(hours: 8);
return now()->plus(weeks: 4);

return now()->minus(minutes: 5);
return now()->minus(hours: 8);
return now()->minus(weeks: 4);
```

要详细讨论Carbon及其特征，请参阅[官方Carbon文档](https://carbon.nesbot.com/guide/getting-started/introduction.html)。

<a name="interval-functions"></a>
#### 区间函数

Laravel还提供`milliseconds`、`seconds`、`minutes`、`hours`、`days`、`weeks`、`months`和`years`函数，返回`CarbonInterval`实例，扩展PHP的[日期间隔](https://www.php.net/manual/en/class.dateinterval.php)类。这些函数可以在Laravel接受`DateInterval`实例的任何地方使用：

```php
use Illuminate\Support\Facades\Cache;

use function Illuminate\Support\{minutes};

Cache::put('metrics', $metrics, minutes(10));
```

<a name="deferred-functions"></a>
### 延迟函数

虽然Laravel的[队列任务](/docs/{{version}}/queues)允许您将任务排队以进行后台处理，但有时您可能希望推迟一些简单的任务，而无需配置或维护长时间运行的队列工作程序。

延迟函数允许您将闭包的执行延迟到 HTTP 响应发送给用户之后，从而使您的应用程序感觉快速且响应迅速。要推迟闭包的执行，只需将闭包传递给`Illuminate\Support\defer`函数即可：

```php
use App\Services\Metrics;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;
use function Illuminate\Support\defer;

Route::post('/orders', function (Request $request) {
    // Create order...

    defer(fn () => Metrics::reportOrder($order));

    return $order;
});
```

默认情况下，只有当 HTTP 响应、Artisan命令或调用`Illuminate\Support\defer`的队列任务成功完成时，才会执行延迟函数。这意味着如果请求产生`4xx`或`5xx`HTTP 响应，则不会执行延迟函数。如果您希望延迟函数始终执行，您可以将`always`方法链接到您的延迟函数上：

```php
defer(fn () => Metrics::reportOrder($order))->always();
```

> [!WARNING]
> 如果安装了[SwoolePHP扩展](https://www.php.net/manual/en/book.swoole.php)，Laravel的`defer`功能可能会与Swoole自带的全局`defer`功能冲突，导致Web服务器错误。确保通过显式命名空间来调用Laravel的`defer`助手：`use function Illuminate\Support\defer;`

<a name="cancelling-deferred-functions"></a>
#### 取消延迟函数

如果需要在执行之前取消一个延迟函数，可以使用`forget`方法通过函数名称来取消该函数。要命名延迟函数，请为`Illuminate\Support\defer`函数提供第二个参数：

```php
defer(fn () => Metrics::report(), 'reportMetrics');

defer()->forget('reportMetrics');
```

<a name="disabling-deferred-functions-in-tests"></a>
#### 在测试中禁用延迟函数

编写测试时，禁用延迟函数可能很有用。您可以在测试中调用`withoutDefer`来指示Laravel立即调用所有延迟函数：

```php tab=Pest
test('without defer', function () {
    $this->withoutDefer();

    // ...
});
```

```php tab=PHPUnit
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_without_defer(): void
    {
        $this->withoutDefer();

        // ...
    }
}
```

如果您想禁用测试用例中所有测试的延迟函数，您可以从基`TestCase`类的`setUp`方法中调用`withoutDefer`方法：

```php
<?php

namespace Tests;

use Illuminate\Foundation\Testing\TestCase as BaseTestCase;

abstract class TestCase extends BaseTestCase
{
    protected function setUp(): void// [tl! add:start]
    {
        parent::setUp();

        $this->withoutDefer();
    }// [tl! add:end]
}
```

<a name="lottery"></a>
### 概率抽选

Laravel的彩票类可用于根据一组给定的赔率执行回调。当您只想为一部分传入请求执行代码时，这尤其有用：

```php
use Illuminate\Support\Lottery;

Lottery::odds(1, 20)
    ->winner(fn () => $user->won())
    ->loser(fn () => $user->lost())
    ->choose();
```

您可以将Laravel的彩票类别与其他Laravel的功能结合起来。例如，您可能希望只向异常处理函数报告一小部分缓慢查询。而且，由于彩票类是可调用的，我们可以将该类的实例传递给任何接受可调用对象的方法：

```php
use Carbon\CarbonInterval;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Lottery;

DB::whenQueryingForLongerThan(
    CarbonInterval::seconds(2),
    Lottery::odds(1, 100)->winner(fn () => report('Querying > 2 seconds.')),
);
```

<a name="testing-lotteries"></a>
#### 测试彩票

Laravel提供了一些简单的方法让您轻松测试应用程序的抽奖调用：

```php
// Lottery will always win...
Lottery::alwaysWin();

// Lottery will always lose...
Lottery::alwaysLose();

// Lottery will win then lose, and finally return to normal behavior...
Lottery::fix([true, false]);

// Lottery will return to normal behavior...
Lottery::determineResultsNormally();
```

<a name="pipeline"></a>
### 管道

Laravel的`Pipeline`门面提供了一种通过一系列可调用类、闭包或可调用对象“管道”给定输入的便捷方法，使每个类都有机会检查或修改输入并调用管道中的下一个可调用对象：

```php
use Closure;
use App\Models\User;
use Illuminate\Support\Facades\Pipeline;

$user = Pipeline::send($user)
    ->through([
        function (User $user, Closure $next) {
            // ...

            return $next($user);
        },
        function (User $user, Closure $next) {
            // ...

            return $next($user);
        },
    ])
    ->then(fn (User $user) => $user);
```

正如您所看到的，管道中的每个可调用类或闭包都提供了输入和`$next`闭包。调用`$next`闭包将调用管道中的下一个可调用对象。您可能已经注意到，这与[中间件](/docs/{{version}}/middleware)非常相似。

当管道中的最后一个可调用对象调用`$next`闭包时，将调用提供给`then`方法的可调用对象。通常，此可调用函数将仅返回给定的输入。为了方便起见，如果您只想在处理后返回输入，可以使用`thenReturn`方法。

当然，正如前面所讨论的，您不仅限于为管道提供封闭。您还可以提供可调用的类。如果提供了类名，该类将通过Laravel的[服务容器](/docs/{{version}}/container)实例化，允许将依赖项注入到可调用类中：

```php
$user = Pipeline::send($user)
    ->through([
        GenerateProfilePhoto::class,
        ActivateSubscription::class,
        SendWelcomeEmail::class,
    ])
    ->thenReturn();
```

可以在管道上调用`withinTransaction`方法来自动将管道的所有步骤包装在单个数据库事务中：

```php
$user = Pipeline::send($user)
    ->withinTransaction()
    ->through([
        ProcessOrder::class,
        TransferFunds::class,
        UpdateInventory::class,
    ])
    ->thenReturn();
```

<a name="sleep"></a>
### 睡眠

Laravel的`Sleep`类是对PHP的本机`sleep`和`usleep`函数的轻量级包装，提供了更好的可测试性，同时还公开了一个开发人员友好的API来处理时间：

```php
use Illuminate\Support\Sleep;

$waiting = true;

while ($waiting) {
    Sleep::for(1)->second();

    $waiting = /* ... */;
}
```

`Sleep`类提供了多种方法，允许您使用不同的时间单位：

```php
// Return a value after sleeping...
$result = Sleep::for(1)->second()->then(fn () => 1 + 1);

// Sleep while a given value is true...
Sleep::for(1)->second()->while(fn () => shouldKeepSleeping());

// Pause execution for 90 seconds...
Sleep::for(1.5)->minutes();

// Pause execution for 2 seconds...
Sleep::for(2)->seconds();

// Pause execution for 500 milliseconds...
Sleep::for(500)->milliseconds();

// Pause execution for 5,000 microseconds...
Sleep::for(5000)->microseconds();

// Pause execution until a given time...
Sleep::until(now()->plus(minutes: 1));

// Alias of PHP's native "sleep" function...
Sleep::sleep(2);

// Alias of PHP's native "usleep" function...
Sleep::usleep(5000);
```

为了方便地组合时间单位，可以使用`and`方法：

```php
Sleep::for(1)->second()->and(10)->milliseconds();
```

<a name="testing-sleep"></a>
#### 测试睡眠

当测试使用`Sleep`类或PHP的本机睡眠函数的代码时，您的测试将暂停执行。正如您所料，这会使您的测试套件显着变慢。例如，假设您正在测试以下代码：

```php
$waiting = /* ... */;

$seconds = 1;

while ($waiting) {
    Sleep::for($seconds++)->seconds();

    $waiting = /* ... */;
}
```

通常，测试此代码至少需要一秒钟。幸运的是，`Sleep`类允许我们“假装”睡觉，以便我们的测试套件保持快速：

```php tab=Pest
it('waits until ready', function () {
    Sleep::fake();

    // ...
});
```

```php tab=PHPUnit
public function test_it_waits_until_ready()
{
    Sleep::fake();

    // ...
}
```

当伪造`Sleep`类时，实际的执行暂停被绕过，从而导致测试速度大大加快。

一旦`Sleep`类被模拟，就可以针对本应发生的预期“睡眠”做出断言。为了说明这一点，假设我们正在测试暂停执行三次的代码，每次暂停增加一秒。使用`assertSequence`方法，我们可以断言我们的代码“休眠”了适当的时间，同时保持测试快速：

```php tab=Pest
it('checks if ready three times', function () {
    Sleep::fake();

    // ...

    Sleep::assertSequence([
        Sleep::for(1)->second(),
        Sleep::for(2)->seconds(),
        Sleep::for(3)->seconds(),
    ]);
});
```

```php tab=PHPUnit
public function test_it_checks_if_ready_three_times()
{
    Sleep::fake();

    // ...

    Sleep::assertSequence([
        Sleep::for(1)->second(),
        Sleep::for(2)->seconds(),
        Sleep::for(3)->seconds(),
    ]);
}
```

当然，`Sleep`类提供了您在测试时可以使用的各种其他断言：

```php
use Carbon\CarbonInterval as Duration;
use Illuminate\Support\Sleep;

// Assert that sleep was called 3 times...
Sleep::assertSleptTimes(3);

// Assert against the duration of sleep...
Sleep::assertSlept(function (Duration $duration): bool {
    return /* ... */;
}, times: 1);

// Assert that the Sleep class was never invoked...
Sleep::assertNeverSlept();

// Assert that, even if Sleep was called, no execution paused occurred...
Sleep::assertInsomniac();
```

有时，每当发生假睡眠时执行某个操作可能会很有用。为此，您可以提供对`whenFakingSleep`方法的回调。在下面的例子中，我们使用Laravel的[时间操纵助手](/docs/{{version}}/mocking#interacting-with-time)来按每次睡眠的持续时间即时推进时间：

```php
use Carbon\CarbonInterval as Duration;

$this->freezeTime();

Sleep::fake();

Sleep::whenFakingSleep(function (Duration $duration) {
    // Progress time when faking sleep...
    $this->travel($duration->totalMilliseconds)->milliseconds();
});
```

由于进度时间是一个常见的要求，`fake`方法接受`syncWithCarbon`参数，以便在测试中睡眠时保持Carbon同步：

```php
Sleep::fake(syncWithCarbon: true);

$start = now();

Sleep::for(1)->second();

$start->diffForHumans(); // 1 second ago
```

每当暂停执行时，Laravel都会在内部使用`Sleep`类。例如，[重试](#method-retry)助手在睡觉时使用`Sleep`类，从而可以提高使用该助手时的可测试性。

<a name="timebox"></a>
### 时间盒

Laravel的`Timebox`类确保给定的回调始终需要固定的时间来执行，即使其实际执行更快完成。这对于加密操作和用户身份验证检查特别有用，攻击者可能会利用执行时间的变化来推断敏感信息。

如果执行超过固定时间，`Timebox`无效。开发人员应选择足够长的时间作为固定持续时间，以应对最坏的情况。

call 方法接受一个闭包和一个以微秒为单位的时间限制，然后执行闭包并等待，直到达到时间限制：

```php
use Illuminate\Support\Timebox;

(new Timebox)->call(function ($timebox) {
    // ...
}, microseconds: 10000);
```

如果在闭包内抛出异常，此类将遵循定义的延迟并在延迟后重新抛出异常。

<a name="uri"></a>
### URI

Laravel的`Uri`类提供了一个方便、链式接口来创建和操作URI。该类包装了底层 League URI 包提供的功能，并与Laravel的路由系统无缝集成。

您可以使用静态方法轻松创建`Uri`实例：

```php
use App\Http\Controllers\UserController;
use App\Http\Controllers\InvokableController;
use Illuminate\Support\Uri;

// Generate a URI instance from the given string...
$uri = Uri::of('https://example.com/path');

// Generate URI instances to paths, named routes, or controller actions...
$uri = Uri::to('/dashboard');
$uri = Uri::route('users.show', ['user' => 1]);
$uri = Uri::signedRoute('users.show', ['user' => 1]);
$uri = Uri::temporarySignedRoute('user.index', now()->plus(minutes: 5));
$uri = Uri::action([UserController::class, 'index']);
$uri = Uri::action(InvokableController::class);

// Generate a URI instance from the current request URL...
$uri = $request->uri();
```

一旦你有了 URI 实例，你就可以流畅地修改它：

```php
$uri = Uri::of('https://example.com')
    ->withScheme('http')
    ->withHost('test.com')
    ->withPort(8000)
    ->withPath('/users')
    ->withQuery(['page' => 2])
    ->withFragment('section-1');
```

<a name="inspecting-uris"></a>
#### 检查 URI

`Uri`类还允许您轻松检查底层 URI 的各个组成部分：

```php
$origin = $uri->origin();
$scheme = $uri->scheme();
$authority = $uri->authority();
$host = $uri->host();
$port = $uri->port();
$path = $uri->path();
$segments = $uri->pathSegments();
$query = $uri->query();
$fragment = $uri->fragment();
```

<a name="manipulating-query-strings"></a>
#### 操作查询字符串

`Uri`类提供了几种可用于操作 URI 查询字符串的方法。 `withQuery`方法可用于将附加查询字符串参数合并到现有查询字符串中：

```php
$uri = $uri->withQuery(['sort' => 'name']);
```

如果查询字符串中尚不存在给定的键，则可以使用`withQueryIfMissing`方法将附加查询字符串参数合并到现有查询字符串中：

```php
$uri = $uri->withQueryIfMissing(['page' => 1]);
```

`replaceQuery`方法可以用来完成将现有的查询字符串替换为新的查询字符串：

```php
$uri = $uri->replaceQuery(['page' => 1]);
```

`pushOntoQuery`方法可用于将附加参数推送到具有数组值的查询字符串参数上：

```php
$uri = $uri->pushOntoQuery('filter', ['active', 'pending']);
```

`withoutQuery`方法可用于从查询字符串中删除参数：

```php
$uri = $uri->withoutQuery(['page']);
```

<a name="generating-responses-from-uris"></a>
#### 从 URI 生成响应

`redirect`方法可用于为给定的 URI 生成`RedirectResponse`实例：

```php
$uri = Uri::of('https://example.com');

return $uri->redirect();
```

或者，您可以简单地从路由或控制器操作返回`Uri`实例，这将自动生成对返回的 URI 的重定向响应：

```php
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Uri;

Route::get('/redirect', function () {
    return Uri::to('/index')
        ->withQuery(['sort' => 'name']);
});
```
