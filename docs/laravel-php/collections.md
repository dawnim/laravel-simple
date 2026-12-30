# 集合

- [简介](#introduction)
    - [创建集合](#creating-collections)
    - [扩展集合](#extending-collections)
- [可用方法](#available-methods)
- [高阶消息](#higher-order-messages)
- [惰性集合](#lazy-collections)
    - [简介](#lazy-collection-introduction)
    - [创建惰性集合](#creating-lazy-collections)
    - [可枚举契约](#the-enumerable-contract)
    - [惰性收集方法](#lazy-collection-methods)

<a name="introduction"></a>
## 简介

`Illuminate\Support\Collection`类提供了一个流畅、方便的包装器来处理数据数组。例如，查看以下代码。我们将使用`collect`助手从数组中创建一个新的集合实例，对每个元素运行`strtoupper`函数，然后删除所有空元素：

```php
$collection = collect(['Taylor', 'Abigail', null])->map(function (?string $name) {
    return strtoupper($name);
})->reject(function (string $name) {
    return empty($name);
});
```

正如您所看到的，`Collection`类允许您链接其方法来执行底层数组的流畅映射和缩减。一般来说，集合是不可变的，这意味着每个`Collection`方法都会返回一个全新的`Collection`实例。

<a name="creating-collections"></a>
### 创建集合

如上所述，`collect`助手为给定数组返回一个新的`Illuminate\Support\Collection`实例。因此，创建集合非常简单：

```php
$collection = collect([1, 2, 3]);
```

您也可以使用[使](#method-make)和[来自Json](#method-fromjson)方法创建集合。

> [!NOTE]
> [Eloquent](/docs/{{version}}/eloquent)查询的结果始终作为`Collection`实例返回。

<a name="extending-collections"></a>
### 扩展集合

集合是“可宏的”，它允许您在运行时向`Collection`类添加额外的方法。 `Illuminate\Support\Collection`类的`macro`方法接受一个闭包，该闭包将在调用宏时执行。宏闭包可以通过`$this`访问集合的其他方法，就像它是集合类的真实方法一样。例如下面的代码在`Collection`类中添加了`toUpper`方法：

```php
use Illuminate\Support\Collection;
use Illuminate\Support\Str;

Collection::macro('toUpper', function () {
    return $this->map(function (string $value) {
        return Str::upper($value);
    });
});

$collection = collect(['first', 'second']);

$upper = $collection->toUpper();

// ['FIRST', 'SECOND']
```

通常，您应该在[服务提供商](/docs/{{version}}/providers)的`boot`方法中声明集合宏。

<a name="macro-arguments"></a>
#### 宏观参数

如有必要，您可以定义接受附加参数的宏：

```php
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Lang;

Collection::macro('toLocale', function (string $locale) {
    return $this->map(function (string $value) use ($locale) {
        return Lang::get($value, [], $locale);
    });
});

$collection = collect(['first', 'second']);

$translated = $collection->toLocale('es');

// ['primero', 'segundo'];
```

<a name="available-methods"></a>
## 可用方法

对于其余的大部分集合文档，我们将讨论`Collection`类上可用的每种方法。请记住，所有这些方法都可以链接起来以流畅地操作底层数组。此外，几乎每个方法都会返回一个新的`Collection`实例，允许您在必要时保留集合的原始副本：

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

<div class="collection-method-list" markdown="1">

[之后](#method-after)
[全部](#method-all)
[平均](#method-average)
[平均](#method-avg)
[之前](#method-before)
[块](#method-chunk)
[块依据](#method-chunkby)
[块同时](#method-chunkwhile)
[崩溃](#method-collapse)
[带键折叠](#method-collapsewithkeys)
[收集](#method-collect)
[联合起来](#method-combine)
[连接](#method-concat)
[包含](#method-contains)
[包含严格](#method-containsstrict)
[计数](#method-count)
[计数依据](#method-countBy)
[交叉连接](#method-crossjoin)
[DD](#method-dd)
[差异](#method-diff)
[差异关联](#method-diffassoc)
[差异关联使用](#method-diffassocusing)
[差异键](#method-diffkeys)
[不包含](#method-doesntcontain)
[不包含严格](#method-doesntcontainstrict)
[点](#method-dot)
[转储](#method-dump)
[重复项](#method-duplicates)
[重复严格](#method-duplicatesstrict)
[每个](#method-each)
[每个传播](#method-eachspread)
[确保](#method-ensure)
[每个](#method-every)
[除了](#method-except)
[过滤器](#method-filter)
[第一](#method-first)
[第一次或失败](#method-first-or-fail)
[首先在哪里](#method-first-where)
[平面映射](#method-flatmap)
[压扁](#method-flatten)
[翻转](#method-flip)
[忘记](#method-forget)
[页面](#method-forpage)
[来自Json](#method-fromjson)
[得到](#method-get)
[分组依据](#method-groupby)
[有](#method-has)
[有任何](#method-hasany)
[有很多](#method-hasmany)
[拥有唯一](#method-hassole)
[内爆](#method-implode)
[相交](#method-intersect)
[交叉使用](#method-intersectusing)
[相交关联](#method-intersectAssoc)
[相交关联](#method-intersectassocusing)
[按键相交](#method-intersectbykeys)
[为空](#method-isempty)
[不为空](#method-isnotempty)
[加入](#method-join)
[密钥依据](#method-keyby)
[键](#method-keys)
[最后](#method-last)
[懒惰](#method-lazy)
[宏](#method-macro)
[使](#method-make)
[映射](#method-map)
[映射到](#method-mapinto)
[映射传播](#method-mapspread)
[映射到组](#method-maptogroups)
[带键映射](#method-mapwithkeys)
[最大](#method-max)
[中位数](#method-median)
[合并](#method-merge)
[合并递归](#method-mergerecursive)
[分钟](#method-min)
[模式](#method-mode)
[乘以](#method-multiply)
[第n个](#method-nth)
[仅](#method-only)
[垫](#method-pad)
[分区](#method-partition)
[百分比](#method-percentage)
[管子](#method-pipe)
[管入](#method-pipeinto)
[管道通过](#method-pipethrough)
[采摘](#method-pluck)
[流行音乐](#method-pop)
[前置](#method-prepend)
[拉](#method-pull)
[推](#method-push)
[把](#method-put)
[随机的](#method-random)
[范围](#method-range)
[减少](#method-reduce)
[减少到](#method-reduce-into)
[减少价差](#method-reduce-spread)
[拒绝](#method-reject)
[替换](#method-replace)
[替换递归](#method-replacerecursive)
[反向](#method-reverse)
[搜索](#method-search)
[选择](#method-select)
[转变](#method-shift)
[随机播放](#method-shuffle)
[跳过](#method-skip)
[跳过直到](#method-skipuntil)
[跳过同时](#method-skipwhile)
[切片](#method-slice)
[滑动](#method-sliding)
[鞋底](#method-sole)
[一些](#method-some)
[排序](#method-sort)
[排序方式](#method-sortby)
[按描述排序](#method-sortbydesc)
[排序描述](#method-sortdesc)
[排序键](#method-sortkeys)
[排序键描述](#method-sortkeysdesc)
[排序键使用](#method-sortkeysusing)
[拼接](#method-splice)
[分裂](#method-split)
[分裂](#method-splitin)
[总和](#method-sum)
[采取](#method-take)
[直到](#method-takeuntil)
[采取同时](#method-takewhile)
[点击](#method-tap)
[次](#method-times)
[到数组](#method-toarray)
[托森](#method-tojson)
[致PrettyJson](#method-to-pretty-json)
[变换](#method-transform)
[撤消点](#method-undot)
[联盟](#method-union)
[独特的](#method-unique)
[独特严格](#method-uniquestrict)
[除非](#method-unless)
[除非为空](#method-unlessempty)
[除非不为空](#method-unlessnotempty)
[展开](#method-unwrap)
[值](#method-value)
[价值观](#method-values)
[当](#method-when)
[当为空时](#method-whenempty)
[当不为空时](#method-whennotempty)
[哪里](#method-where)
[其中严格](#method-wherestrict)
[之间](#method-wherebetween)
[其中在](#method-wherein)
[严格的地方](#method-whereinstrict)
[所在实例](#method-whereinstanceof)
[不在其中](#method-wherenotbetween)
[不在哪里](#method-wherenotin)
[不严格的地方](#method-wherenotinstrict)
[其中不为空](#method-wherenotnull)
[哪里为空](#method-wherenull)
[包裹](#method-wrap)
[邮编](#method-zip)

</div>

<a name="method-listing"></a>
## 方法列表

<style>
    .collection-method code {
        font-size: 14px;
    }

    .collection-method:not(.first-collection-method) {
        margin-top: 50px;
    }
</style>

<a name="method-after"></a>
#### `after()` {.collection-method .first-collection-method}

`after`方法返回给定项目之后的项目。如果给定的项目未找到或者是最后一项，则返回`null`：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->after(3);

// 4

$collection->after(5);

// null
```

此方法使用“松散”比较来搜索给定项目，这意味着包含整数值的字符串将被视为等于相同值的整数。要使用“严格”比较，您可以向方法提供`strict`参数：

```php
collect([2, 4, 6, 8])->after('4', strict: true);

// null
```

或者，您可以提供自己的闭包来搜索通过给定真值测试的第一个项目：

```php
collect([2, 4, 6, 8])->after(function (int $item, int $key) {
    return $item > 5;
});

// 8
```

<a name="method-all"></a>
#### `all()` {.collection-method}

`all`方法返回集合所表示的底层数组：

```php
collect([1, 2, 3])->all();

// [1, 2, 3]
```

<a name="method-average"></a>
#### `average()` {.collection-method}

别名为[平均](#method-avg)方法。

<a name="method-avg"></a>
#### `avg()` {.collection-method}

`avg`方法返回给定键的[平均值](https://en.wikipedia.org/wiki/Average)：

```php
$average = collect([
    ['foo' => 10],
    ['foo' => 10],
    ['foo' => 20],
    ['foo' => 40]
])->avg('foo');

// 20

$average = collect([1, 1, 2, 4])->avg();

// 2
```

<a name="method-before"></a>
#### `before()` {.collection-method}

`before`方法与[之后](#method-after)方法相反。它返回给定项目之前的项目。如果给定的项目未找到或者是第一项，则返回`null`：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->before(3);

// 2

$collection->before(1);

// null

collect([2, 4, 6, 8])->before('4', strict: true);

// null

collect([2, 4, 6, 8])->before(function (int $item, int $key) {
    return $item > 5;
});

// 4
```

<a name="method-chunk"></a>
#### `chunk()` {.collection-method}

`chunk`方法将集合分成多个给定大小的较小集合：

```php
$collection = collect([1, 2, 3, 4, 5, 6, 7]);

$chunks = $collection->chunk(4);

$chunks->all();

// [[1, 2, 3, 4], [5, 6, 7]]
```

当使用诸如[引导程序](https://getbootstrap.com/docs/5.3/layout/grid/)之类的网格系统时，此方法在[视图](/docs/{{version}}/views)中特别有用。例如，假设您有一组想要在网格中显示的[Eloquent](/docs/{{version}}/eloquent)个模型：

```blade
@foreach ($products->chunk(3) as $chunk)
    <div class="row">
        @foreach ($chunk as $product)
            <div class="col-xs-4">{{ $product->name }}</div>
        @endforeach
    </div>
@endforeach
```

<a name="method-chunkby"></a>
#### `chunkBy()` {.collection-method}

`chunkBy`方法通过将给定键或回调具有相同值的相邻项分组，将集合分成多个较小的集合。例如，您可以将共享同一父项的相邻产品分组：

```php
$chunks = $products->chunkBy('parent');
```

与`groupBy`方法不同的是，具有相同值但不相邻的项目被放置在单独的块中：

```php
$collection = collect([1, 1, 2, 2, 1]);

$chunks = $collection->chunkBy(fn (int $value) => $value);

$chunks->all();

// [[1, 1], [2, 2], [1]]
```

<a name="method-chunkwhile"></a>
#### `chunkWhile()` {.collection-method}

`chunkWhile`方法根据给定回调的评估将集合分成多个更小的集合。传递给闭包的`$chunk`变量可用于检查前一个元素：

```php
$collection = collect(str_split('AABBCCCD'));

$chunks = $collection->chunkWhile(function (string $value, int $key, Collection $chunk) {
    return $value === $chunk->last();
});

$chunks->all();

// [['A', 'A'], ['B', 'B'], ['C', 'C', 'C'], ['D']]
```

<a name="method-collapse"></a>
#### `collapse()` {.collection-method}

`collapse`方法将数组集合或集合折叠成一个单一的平面集合：

```php
$collection = collect([
    [1, 2, 3],
    [4, 5, 6],
    [7, 8, 9],
]);

$collapsed = $collection->collapse();

$collapsed->all();

// [1, 2, 3, 4, 5, 6, 7, 8, 9]
```

<a name="method-collapsewithkeys"></a>
#### `collapseWithKeys()` {.collection-method}

`collapseWithKeys`方法将数组集合或集合展平为单个集合，保持原始键不变。如果集合已经平坦，它将返回一个空集合：

```php
$collection = collect([
    ['first'  => collect([1, 2, 3])],
    ['second' => [4, 5, 6]],
    ['third'  => collect([7, 8, 9])]
]);

$collapsed = $collection->collapseWithKeys();

$collapsed->all();

// [
//     'first'  => [1, 2, 3],
//     'second' => [4, 5, 6],
//     'third'  => [7, 8, 9],
// ]
```

<a name="method-collect"></a>
#### `collect()` {.collection-method}

`collect`方法返回一个新的`Collection`实例，其中包含当前集合中的项目：

```php
$collectionA = collect([1, 2, 3]);

$collectionB = $collectionA->collect();

$collectionB->all();

// [1, 2, 3]
```

`collect`方法主要用于将[惰性集合](#lazy-collections)转换为标准`Collection`实例：

```php
$lazyCollection = LazyCollection::make(function () {
    yield 1;
    yield 2;
    yield 3;
});

$collection = $lazyCollection->collect();

$collection::class;

// 'Illuminate\Support\Collection'

$collection->all();

// [1, 2, 3]
```

> [!NOTE]
> 当你有一个`Enumerable`的实例并且需要一个非惰性集合实例时，`collect`方法特别有用。由于`collect()`是`Enumerable`契约的一部分，您可以安全地使用它来获取`Collection`实例。

<a name="method-combine"></a>
#### `combine()` {.collection-method}

`combine`方法将集合的值作为键与另一个数组或集合的值组合起来：

```php
$collection = collect(['name', 'age']);

$combined = $collection->combine(['George', 29]);

$combined->all();

// ['name' => 'George', 'age' => 29]
```

<a name="method-concat"></a>
#### `concat()` {.collection-method}

`concat`方法将给定数组或集合的值附加到另一个集合的末尾：

```php
$collection = collect(['John Doe']);

$concatenated = $collection->concat(['Jane Doe'])->concat(['name' => 'Johnny Doe']);

$concatenated->all();

// ['John Doe', 'Jane Doe', 'Johnny Doe']
```

`concat`方法以数字方式重新索引连接到原始集合的项目的键。要维护关联集合中的键，请参见[合并](#method-merge)方法。

<a name="method-contains"></a>
#### `contains()` {.collection-method}

`contains`方法判断集合中是否包含给定的项目。您可以将闭包传递给`contains`方法来确定集合中是否存在与给定真值测试匹配的元素：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->contains(function (int $value, int $key) {
    return $value > 5;
});

// false
```

或者，您可以将字符串传递给`contains`方法来确定集合是否包含给定的项目值：

```php
$collection = collect(['name' => 'Desk', 'price' => 100]);

$collection->contains('Desk');

// true

$collection->contains('New York');

// false
```

您还可以将键/值对传递给`contains`方法，该方法将确定给定的对是否存在于集合中：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
]);

$collection->contains('product', 'Bookcase');

// false
```

`contains`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。使用[包含严格](#method-containsstrict)方法，使用“严格”比较进行过滤。

`contains`的倒数见[不包含](#method-doesntcontain)方法。

<a name="method-containsstrict"></a>
#### `containsStrict()` {.collection-method}

该方法与[包含](#method-contains)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-contains)时，该方法的行为会被修改。

<a name="method-count"></a>
#### `count()` {.collection-method}

`count`方法返回集合中的项目总数：

```php
$collection = collect([1, 2, 3, 4]);

$collection->count();

// 4
```

<a name="method-countBy"></a>
#### `countBy()` {.collection-method}

`countBy`方法计算集合中值的出现次数。默认情况下，该方法计算每个元素的出现次数，允许您计算集合中某些“类型”的元素：

```php
$collection = collect([1, 2, 2, 2, 3]);

$counted = $collection->countBy();

$counted->all();

// [1 => 1, 2 => 3, 3 => 1]
```

您可以将闭包传递给`countBy`方法，以按自定义值对所有项目进行计数：

```php
$collection = collect(['alice@gmail.com', 'bob@yahoo.com', 'carlos@gmail.com']);

$counted = $collection->countBy(function (string $email) {
    return substr(strrchr($email, '@'), 1);
});

$counted->all();

// ['gmail.com' => 2, 'yahoo.com' => 1]
```

<a name="method-crossjoin"></a>
#### `crossJoin()` {.collection-method}

`crossJoin`方法交叉连接给定数组或集合之间的集合值，返回具有所有可能组合的笛卡尔积：

```php
$collection = collect([1, 2]);

$matrix = $collection->crossJoin(['a', 'b']);

$matrix->all();

/*
    [
        [1, 'a'],
        [1, 'b'],
        [2, 'a'],
        [2, 'b'],
    ]
*/

$collection = collect([1, 2]);

$matrix = $collection->crossJoin(['a', 'b'], ['I', 'II']);

$matrix->all();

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

<a name="method-dd"></a>
#### `dd()` {.collection-method}

`dd`方法转储集合的项目并结束脚本的执行：

```php
$collection = collect(['John Doe', 'Jane Doe']);

$collection->dd();

/*
    array:2 [
        0 => "John Doe"
        1 => "Jane Doe"
    ]
*/
```

如果不想停止执行脚本，可以使用[转储](#method-dump)方法。

<a name="method-diff"></a>
#### `diff()` {.collection-method}

`diff`方法根据其值将集合与另一个集合或普通的PHP `array`进行比较。此方法将返回原始集合中不存在于给定集合中的值：

```php
$collection = collect([1, 2, 3, 4, 5]);

$diff = $collection->diff([2, 4, 6, 8]);

$diff->all();

// [1, 3, 5]
```

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-diff)时，该方法的行为会被修改。

<a name="method-diffassoc"></a>
#### `diffAssoc()` {.collection-method}

`diffAssoc`方法根据集合的键和值将集合与另一个集合或普通的PHP `array`进行比较。此方法将返回原始集合中不存在于给定集合中的键/值对：

```php
$collection = collect([
    'color' => 'orange',
    'type' => 'fruit',
    'remain' => 6,
]);

$diff = $collection->diffAssoc([
    'color' => 'yellow',
    'type' => 'fruit',
    'remain' => 3,
    'used' => 6,
]);

$diff->all();

// ['color' => 'orange', 'remain' => 6]
```

<a name="method-diffassocusing"></a>
#### `diffAssocUsing()` {.collection-method}

与`diffAssoc`不同，`diffAssocUsing`接受用户提供的回调函数来进行索引比较：

```php
$collection = collect([
    'color' => 'orange',
    'type' => 'fruit',
    'remain' => 6,
]);

$diff = $collection->diffAssocUsing([
    'Color' => 'yellow',
    'Type' => 'fruit',
    'Remain' => 3,
], 'strnatcasecmp');

$diff->all();

// ['color' => 'orange', 'remain' => 6]
```

回调必须是返回小于、等于或大于零的整数的比较函数。欲了解更多信息，请参阅[array_diff_uassoc](https://www.php.net/array_diff_uassoc#refsect1-function.array-diff-uassoc-parameters)上的PHP文档，这是`diffAssocUsing`方法内部使用的PHP函数。

<a name="method-diffkeys"></a>
#### `diffKeys()` {.collection-method}

`diffKeys`方法根据其键将集合与另一个集合或普通的PHP `array`进行比较。此方法将返回原始集合中不存在于给定集合中的键/值对：

```php
$collection = collect([
    'one' => 10,
    'two' => 20,
    'three' => 30,
    'four' => 40,
    'five' => 50,
]);

$diff = $collection->diffKeys([
    'two' => 2,
    'four' => 4,
    'six' => 6,
    'eight' => 8,
]);

$diff->all();

// ['one' => 10, 'three' => 30, 'five' => 50]
```

<a name="method-doesntcontain"></a>
#### `doesntContain()` {.collection-method}

`doesntContain`方法判断集合中是否不包含给定的项目。您可以将闭包传递给`doesntContain`方法来确定集合中是否不存在与给定真值测试匹配的元素：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->doesntContain(function (int $value, int $key) {
    return $value < 5;
});

// false
```

或者，您可以将字符串传递给`doesntContain`方法来确定集合是否不包含给定的项目值：

```php
$collection = collect(['name' => 'Desk', 'price' => 100]);

$collection->doesntContain('Table');

// true

$collection->doesntContain('Desk');

// false
```

您还可以将键/值对传递给`doesntContain`方法，该方法将确定给定的对是否在集合中不存在：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
]);

$collection->doesntContain('product', 'Bookcase');

// true
```

`doesntContain`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。

<a name="method-doesntcontainstrict"></a>
#### `doesntContainStrict()` {.collection-method}

该方法与[不包含](#method-doesntcontain)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-dot"></a>
#### `dot()` {.collection-method}

`dot`方法将多维集合展平为单层集合，使用“点”表示法来表示深度：

```php
$collection = collect(['products' => ['desk' => ['price' => 100]]]);

$flattened = $collection->dot();

$flattened->all();

// ['products.desk.price' => 100]
```

<a name="method-dump"></a>
#### `dump()` {.collection-method}

`dump`方法转储集合的项目：

```php
$collection = collect(['John Doe', 'Jane Doe']);

$collection->dump();

/*
    array:2 [
        0 => "John Doe"
        1 => "Jane Doe"
    ]
*/
```

如果想在转储集合后停止执行脚本，请使用[DD](#method-dd)方法。

<a name="method-duplicates"></a>
#### `duplicates()` {.collection-method}

`duplicates`方法从集合中检索并返回重复值：

```php
$collection = collect(['a', 'b', 'a', 'c', 'b']);

$collection->duplicates();

// [2 => 'a', 4 => 'b']
```

如果集合包含数组或对象，您可以传递要检查重复值的属性的键：

```php
$employees = collect([
    ['email' => 'abigail@example.com', 'position' => 'Developer'],
    ['email' => 'james@example.com', 'position' => 'Designer'],
    ['email' => 'victoria@example.com', 'position' => 'Developer'],
]);

$employees->duplicates('position');

// [2 => 'Developer']
```

<a name="method-duplicatesstrict"></a>
#### `duplicatesStrict()` {.collection-method}

该方法与[重复项](#method-duplicates)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-each"></a>
#### `each()` {.collection-method}

`each`方法迭代集合中的项目并将每个项目传递给闭包：

```php
$collection = collect([1, 2, 3, 4]);

$collection->each(function (int $item, int $key) {
    // ...
});
```

如果您想停止迭代这些项目，您可以从关闭中返回`false`：

```php
$collection->each(function (int $item, int $key) {
    if (/* condition */) {
        return false;
    }
});
```

<a name="method-eachspread"></a>
#### `eachSpread()` {.collection-method}

`eachSpread`方法迭代集合的项目，将每个嵌套项目值传递到给定的回调中：

```php
$collection = collect([['John Doe', 35], ['Jane Doe', 33]]);

$collection->eachSpread(function (string $name, int $age) {
    // ...
});
```

您可以通过从回调中返回`false`来停止迭代项目：

```php
$collection->eachSpread(function (string $name, int $age) {
    return false;
});
```

<a name="method-ensure"></a>
#### `ensure()` {.collection-method}

`ensure`方法可用于验证集合的所有元素是否属于给定类型或类型列表。否则，会抛出`UnexpectedValueException`：

```php
return $collection->ensure(User::class);

return $collection->ensure([User::class, Customer::class]);
```

还可以指定基本类型，例如`string`、`int`、`float`、`bool`和`array`：

```php
return $collection->ensure('int');
```

> [!WARNING]
> `ensure`方法并不能保证以后不会将不同类型的元素添加到集合中。

<a name="method-every"></a>
#### `every()` {.collection-method}

`every`方法可用于验证集合的所有元素是否通过给定的真值测试：

```php
collect([1, 2, 3, 4])->every(function (int $value, int $key) {
    return $value > 2;
});

// false
```

如果集合为空，`every`方法将返回true：

```php
$collection = collect([]);

$collection->every(function (int $value, int $key) {
    return $value > 2;
});

// true
```

<a name="method-except"></a>
#### `except()` {.collection-method}

`except`方法返回集合中除具有指定键的项目之外的所有项目：

```php
$collection = collect(['product_id' => 1, 'price' => 100, 'discount' => false]);

$filtered = $collection->except(['price', 'discount']);

$filtered->all();

// ['product_id' => 1]
```

`except`的倒数见[仅](#method-only)方法。

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-except)时，该方法的行为会被修改。

<a name="method-filter"></a>
#### `filter()` {.collection-method}

`filter`方法使用给定的回调过滤集合，仅保留那些通过给定真值测试的项目：

```php
$collection = collect([1, 2, 3, 4]);

$filtered = $collection->filter(function (int $value, int $key) {
    return $value > 2;
});

$filtered->all();

// [3, 4]
```

如果没有提供回调，则集合中所有等于`false`的条目将被删除：

```php
$collection = collect([1, 2, 3, null, false, '', 0, []]);

$collection->filter()->all();

// [1, 2, 3]
```

`filter`的倒数见[拒绝](#method-reject)方法。

<a name="method-first"></a>
#### `first()` {.collection-method}

`first`方法返回集合中通过给定真值测试的第一个元素：

```php
collect([1, 2, 3, 4])->first(function (int $value, int $key) {
    return $value > 2;
});

// 3
```

您也可以调用不带参数的`first`方法来获取集合中的第一个元素。如果集合为空，则返回`null`：

```php
collect([1, 2, 3, 4])->first();

// 1
```

<a name="method-first-or-fail"></a>
#### `firstOrFail()` {.collection-method}

`firstOrFail`方法与`first`方法相同；但是，如果没有找到结果，则会抛出`Illuminate\Support\ItemNotFoundException`异常：

```php
collect([1, 2, 3, 4])->firstOrFail(function (int $value, int $key) {
    return $value > 5;
});

// Throws ItemNotFoundException...
```

您也可以调用不带参数的`firstOrFail`方法来获取集合中的第一个元素。如果集合为空，则会抛出`Illuminate\Support\ItemNotFoundException`异常：

```php
collect([])->firstOrFail();

// Throws ItemNotFoundException...
```

<a name="method-first-where"></a>
#### `firstWhere()` {.collection-method}

`firstWhere`方法返回集合中具有给定键/值对的第一个元素：

```php
$collection = collect([
    ['name' => 'Regena', 'age' => null],
    ['name' => 'Linda', 'age' => 14],
    ['name' => 'Diego', 'age' => 23],
    ['name' => 'Linda', 'age' => 84],
]);

$collection->firstWhere('name', 'Linda');

// ['name' => 'Linda', 'age' => 14]
```

您也可以使用比较运算符调用`firstWhere`方法：

```php
$collection->firstWhere('age', '>=', 18);

// ['name' => 'Diego', 'age' => 23]
```

与[哪里](#method-where)方法一样，您可以向`firstWhere`方法传递一个参数。在这种情况下，`firstWhere`方法将返回给定项键值为“truthy”的第一个项：

```php
$collection->firstWhere('age');

// ['name' => 'Linda', 'age' => 14]
```

<a name="method-flatmap"></a>
#### `flatMap()` {.collection-method}

`flatMap`方法迭代集合并将每个值传递给给定的闭包。闭包可以自由地修改项目并返回它，从而形成修改项目的新集合。然后，将数组展平一级：

```php
$collection = collect([
    ['name' => 'Sally'],
    ['school' => 'Arkansas'],
    ['age' => 28]
]);

$flattened = $collection->flatMap(function (array $values) {
    return array_map('strtoupper', $values);
});

$flattened->all();

// ['name' => 'SALLY', 'school' => 'ARKANSAS', 'age' => '28'];
```

<a name="method-flatten"></a>
#### `flatten()` {.collection-method}

`flatten`方法将多维集合扁平化为单维：

```php
$collection = collect([
    'name' => 'Taylor',
    'languages' => [
        'PHP', 'JavaScript'
    ]
]);

$flattened = $collection->flatten();

$flattened->all();

// ['Taylor', 'PHP', 'JavaScript'];
```

如果有必要，你可以向`flatten`方法传递一个“深度”参数：

```php
$collection = collect([
    'Apple' => [
        [
            'name' => 'iPhone 6S',
            'brand' => 'Apple'
        ],
    ],
    'Samsung' => [
        [
            'name' => 'Galaxy S7',
            'brand' => 'Samsung'
        ],
    ],
]);

$products = $collection->flatten(1);

$products->values()->all();

/*
    [
        ['name' => 'iPhone 6S', 'brand' => 'Apple'],
        ['name' => 'Galaxy S7', 'brand' => 'Samsung'],
    ]
*/
```

在此示例中，调用`flatten`而不提供深度也会使嵌套数组变平，导致`['iPhone 6S', 'Apple', 'Galaxy S7', 'Samsung']`。提供深度允许您指定嵌套数组将被展平的层数。

<a name="method-flip"></a>
#### `flip()` {.collection-method}

`flip`方法将集合的键与其对应的值交换：

```php
$collection = collect(['name' => 'Taylor', 'framework' => 'Laravel']);

$flipped = $collection->flip();

$flipped->all();

// ['Taylor' => 'name', 'Laravel' => 'framework']
```

<a name="method-forget"></a>
#### `forget()` {.collection-method}

`forget`方法通过其键从集合中删除项目：

```php
$collection = collect(['name' => 'Taylor', 'framework' => 'Laravel']);

// Forget a single key...
$collection->forget('name');

// ['framework' => 'Laravel']

// Forget multiple keys...
$collection->forget(['name', 'framework']);

// []
```

> [!WARNING]
> 与大多数其他集合方法不同，`forget`不会返回新的修改后的集合；它修改并返回它所调用的集合。

<a name="method-forpage"></a>
#### `forPage()` {.collection-method}

`forPage`方法返回一个新集合，其中包含将出现在给定页码上的项目。该方法接受页码作为其第一个参数，并接受每页显示的项目数作为其第二个参数：

```php
$collection = collect([1, 2, 3, 4, 5, 6, 7, 8, 9]);

$chunk = $collection->forPage(2, 3);

$chunk->all();

// [4, 5, 6]
```

<a name="method-fromjson"></a>
#### `fromJson()` {.collection-method}

静态`fromJson`方法通过使用`json_decode` PHP函数解码给定的JSON字符串来创建一个新的集合实例：

```php
use Illuminate\Support\Collection;

$json = json_encode([
    'name' => 'Taylor Otwell',
    'role' => 'Developer',
    'status' => 'Active',
]);

$collection = Collection::fromJson($json);
```

<a name="method-get"></a>
#### `get()` {.collection-method}

`get`方法返回给定键处的项目。如果key不存在，则返回`null`：

```php
$collection = collect(['name' => 'Taylor', 'framework' => 'Laravel']);

$value = $collection->get('name');

// Taylor
```

您可以选择传递默认值作为第二个参数：

```php
$collection = collect(['name' => 'Taylor', 'framework' => 'Laravel']);

$value = $collection->get('age', 34);

// 34
```

您甚至可以传递回调作为该方法的默认值。如果指定的key不存在，则返回回调结果：

```php
$collection->get('email', function () {
    return 'taylor@example.com';
});

// taylor@example.com
```

<a name="method-groupby"></a>
#### `groupBy()` {.collection-method}

`groupBy`方法通过给定的键对集合的项目进行分组：

```php
$collection = collect([
    ['account_id' => 'account-x10', 'product' => 'Chair'],
    ['account_id' => 'account-x10', 'product' => 'Bookcase'],
    ['account_id' => 'account-x11', 'product' => 'Desk'],
]);

$grouped = $collection->groupBy('account_id');

$grouped->all();

/*
    [
        'account-x10' => [
            ['account_id' => 'account-x10', 'product' => 'Chair'],
            ['account_id' => 'account-x10', 'product' => 'Bookcase'],
        ],
        'account-x11' => [
            ['account_id' => 'account-x11', 'product' => 'Desk'],
        ],
    ]
*/
```

您可以传递回调，而不是传递字符串`key`。回调应返回您希望作为组键的值：

```php
$grouped = $collection->groupBy(function (array $item, int $key) {
    return substr($item['account_id'], -3);
});

$grouped->all();

/*
    [
        'x10' => [
            ['account_id' => 'account-x10', 'product' => 'Chair'],
            ['account_id' => 'account-x10', 'product' => 'Bookcase'],
        ],
        'x11' => [
            ['account_id' => 'account-x11', 'product' => 'Desk'],
        ],
    ]
*/
```

多个分组标准可以作为数组传递。每个数组元素将应用于多维数组中的相应级别：

```php
$data = new Collection([
    10 => ['user' => 1, 'skill' => 1, 'roles' => ['Role_1', 'Role_3']],
    20 => ['user' => 2, 'skill' => 1, 'roles' => ['Role_1', 'Role_2']],
    30 => ['user' => 3, 'skill' => 2, 'roles' => ['Role_1']],
    40 => ['user' => 4, 'skill' => 2, 'roles' => ['Role_2']],
]);

$result = $data->groupBy(['skill', function (array $item) {
    return $item['roles'];
}], preserveKeys: true);

/*
[
    1 => [
        'Role_1' => [
            10 => ['user' => 1, 'skill' => 1, 'roles' => ['Role_1', 'Role_3']],
            20 => ['user' => 2, 'skill' => 1, 'roles' => ['Role_1', 'Role_2']],
        ],
        'Role_3' => [
            10 => ['user' => 1, 'skill' => 1, 'roles' => ['Role_1', 'Role_3']],
        ],
        'Role_2' => [
            20 => ['user' => 2, 'skill' => 1, 'roles' => ['Role_1', 'Role_2']],
        ],
    ],
    2 => [
        'Role_1' => [
            30 => ['user' => 3, 'skill' => 2, 'roles' => ['Role_1']],
        ],
        'Role_2' => [
            40 => ['user' => 4, 'skill' => 2, 'roles' => ['Role_2']],
        ],
    ],
];
*/
```

<a name="method-has"></a>
#### `has()` {.collection-method}

`has`方法判断集合中是否存在给定的键：

```php
$collection = collect(['account_id' => 1, 'product' => 'Desk', 'amount' => 5]);

$collection->has('product');

// true

$collection->has(['product', 'amount']);

// true

$collection->has(['amount', 'price']);

// false
```

<a name="method-hasany"></a>
#### `hasAny()` {.collection-method}

`hasAny`方法判断集合中是否存在任何给定的键：

```php
$collection = collect(['account_id' => 1, 'product' => 'Desk', 'amount' => 5]);

$collection->hasAny(['product', 'price']);

// true

$collection->hasAny(['name', 'price']);

// false
```

<a name="method-hasmany"></a>
#### `hasMany()` {.collection-method}

`hasMany`方法判断集合是否包含多个项目：

```php
collect([])->hasMany();

// false

collect(['1'])->hasMany();

// false

collect([1, 2, 3])->hasMany();

// true

collect([
    ['age' => 2],
    ['age' => 3],
])->hasMany(fn ($item) => $item['age'] === 2);

// false
```

<a name="method-hassole"></a>
#### `hasSole()` {.collection-method}

`hasSole`方法确定集合是否包含单个项目，可以选择匹配给定的条件：

```php
collect([])->hasSole();

// false

collect(['1'])->hasSole();

// true

collect([1, 2, 3])->hasSole(fn (int $item) => $item === 2);

// true
```

<a name="method-implode"></a>
#### `implode()` {.collection-method}

`implode`方法连接集合中的项目。它的参数取决于集合中项目的类型。如果集合包含数组或对象，则应传递要连接的属性的键以及要放置在值之间的“粘合”字符串：

```php
$collection = collect([
    ['account_id' => 1, 'product' => 'Desk'],
    ['account_id' => 2, 'product' => 'Chair'],
]);

$collection->implode('product', ', ');

// 'Desk, Chair'
```

如果集合包含简单的字符串或数值，您应该将“glue”作为唯一的参数传递给该方法：

```php
collect([1, 2, 3, 4, 5])->implode('-');

// '1-2-3-4-5'
```

如果您想格式化内爆的值，您可以将闭包传递给`implode`方法：

```php
$collection->implode(function (array $item, int $key) {
    return strtoupper($item['product']);
}, ', ');

// 'DESK, CHAIR'
```

<a name="method-intersect"></a>
#### `intersect()` {.collection-method}

`intersect`方法从原始集合中删除给定数组或集合中不存在的任何值。生成的集合将保留原始集合的键：

```php
$collection = collect(['Desk', 'Sofa', 'Chair']);

$intersect = $collection->intersect(['Desk', 'Chair', 'Bookcase']);

$intersect->all();

// [0 => 'Desk', 2 => 'Chair']
```

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-intersect)时，该方法的行为会被修改。

<a name="method-intersectusing"></a>
#### `intersectUsing()` {.collection-method}

`intersectUsing`方法使用自定义回调来比较这些值，从原始集合中删除给定数组或集合中不存在的任何值。生成的集合将保留原始集合的键：

```php
$collection = collect(['Desk', 'Sofa', 'Chair']);

$intersect = $collection->intersectUsing(['desk', 'chair', 'bookcase'], function (string $a, string $b) {
    return strcasecmp($a, $b);
});

$intersect->all();

// [0 => 'Desk', 2 => 'Chair']
```

<a name="method-intersectAssoc"></a>
#### `intersectAssoc()` {.collection-method}

`intersectAssoc`方法将原始集合与另一个集合或数组进行比较，返回所有给定集合中存在的键/值对：

```php
$collection = collect([
    'color' => 'red',
    'size' => 'M',
    'material' => 'cotton'
]);

$intersect = $collection->intersectAssoc([
    'color' => 'blue',
    'size' => 'M',
    'material' => 'polyester'
]);

$intersect->all();

// ['size' => 'M']
```

<a name="method-intersectassocusing"></a>
#### `intersectAssocUsing()` {.collection-method}

`intersectAssocUsing`方法将原始集合与另一个集合或数组进行比较，返回两者中都存在的键/值对，使用自定义比较回调来比较键：

```php
$collection = collect([
    'color' => 'red',
    'Size' => 'M',
    'material' => 'cotton',
]);

$intersect = $collection->intersectAssocUsing([
    'color' => 'blue',
    'size' => 'M',
    'material' => 'polyester',
], function (string $a, string $b) {
    return strcasecmp($a, $b);
});

$intersect->all();

// ['Size' => 'M']
```

<a name="method-intersectbykeys"></a>
#### `intersectByKeys()` {.collection-method}

`intersectByKeys`方法从原始集合中删除给定数组或集合中不存在的任何键及其对应的值：

```php
$collection = collect([
    'serial' => 'UX301', 'type' => 'screen', 'year' => 2009,
]);

$intersect = $collection->intersectByKeys([
    'reference' => 'UX404', 'type' => 'tab', 'year' => 2011,
]);

$intersect->all();

// ['type' => 'screen', 'year' => 2009]
```

<a name="method-isempty"></a>
#### `isEmpty()` {.collection-method}

`isEmpty`方法如果集合为空则返回`true`；否则返回`false`：

```php
collect([])->isEmpty();

// true
```

<a name="method-isnotempty"></a>
#### `isNotEmpty()` {.collection-method}

`isNotEmpty`方法如果集合不为空则返回`true`；否则返回`false`：

```php
collect([])->isNotEmpty();

// false
```

<a name="method-join"></a>
#### `join()` {.collection-method}

`join`方法将集合的值与字符串连接起来。使用此方法的第二个参数，您还可以指定最终元素应如何附加到字符串：

```php
collect(['a', 'b', 'c'])->join(', '); // 'a, b, c'
collect(['a', 'b', 'c'])->join(', ', ', and '); // 'a, b, and c'
collect(['a', 'b'])->join(', ', ' and '); // 'a and b'
collect(['a'])->join(', ', ' and '); // 'a'
collect([])->join(', ', ' and '); // ''
```

<a name="method-keyby"></a>
#### `keyBy()` {.collection-method}

`keyBy`方法通过给定的键来对集合进行键控。如果多个项目具有相同的键，则只有最后一个项目会出现在新集合中：

```php
$collection = collect([
    ['product_id' => 'prod-100', 'name' => 'Desk'],
    ['product_id' => 'prod-200', 'name' => 'Chair'],
]);

$keyed = $collection->keyBy('product_id');

$keyed->all();

/*
    [
        'prod-100' => ['product_id' => 'prod-100', 'name' => 'Desk'],
        'prod-200' => ['product_id' => 'prod-200', 'name' => 'Chair'],
    ]
*/
```

您还可以向该方法传递回调。回调应返回值以通过以下方式对集合进行键控：

```php
$keyed = $collection->keyBy(function (array $item, int $key) {
    return strtoupper($item['product_id']);
});

$keyed->all();

/*
    [
        'PROD-100' => ['product_id' => 'prod-100', 'name' => 'Desk'],
        'PROD-200' => ['product_id' => 'prod-200', 'name' => 'Chair'],
    ]
*/
```

<a name="method-keys"></a>
#### `keys()` {.collection-method}

`keys`方法返回集合的所有键：

```php
$collection = collect([
    'prod-100' => ['product_id' => 'prod-100', 'name' => 'Desk'],
    'prod-200' => ['product_id' => 'prod-200', 'name' => 'Chair'],
]);

$keys = $collection->keys();

$keys->all();

// ['prod-100', 'prod-200']
```

<a name="method-last"></a>
#### `last()` {.collection-method}

`last`方法返回集合中通过给定真值测试的最后一个元素：

```php
collect([1, 2, 3, 4])->last(function (int $value, int $key) {
    return $value < 3;
});

// 2
```

您也可以调用不带参数的`last`方法来获取集合中的最后一个元素。如果集合为空，则返回`null`：

```php
collect([1, 2, 3, 4])->last();

// 4
```

<a name="method-lazy"></a>
#### `lazy()` {.collection-method}

`lazy`方法从底层项目数组中返回一个新的[惰性收集](#lazy-collections)实例：

```php
$lazyCollection = collect([1, 2, 3, 4])->lazy();

$lazyCollection::class;

// Illuminate\Support\LazyCollection

$lazyCollection->all();

// [1, 2, 3, 4]
```

当您需要对包含许多项目的巨大`Collection`执行转换时，这特别有用：

```php
$count = $hugeCollection
    ->lazy()
    ->where('country', 'FR')
    ->where('balance', '>', '100')
    ->count();
```

通过将集合转换为`LazyCollection`，我们可以避免分配大量额外的内存。尽管原始集合仍将_its_值保留在内存中，但后续过滤器不会。因此，在过滤集合结果时实际上不会分配额外的内存。

<a name="method-macro"></a>
#### `macro()` {.collection-method}

静态`macro`方法允许您在运行时向`Collection`类添加方法。更多信息请参阅[扩展集合](#extending-collections)的文档。

<a name="method-make"></a>
#### `make()` {.collection-method}

静态`make`方法创建一个新的集合实例。参见[创建集合](#creating-collections)部分。

```php
use Illuminate\Support\Collection;

$collection = Collection::make([1, 2, 3]);
```

<a name="method-map"></a>
#### `map()` {.collection-method}

`map`方法迭代集合并将每个值传递给给定的回调。回调可以自由地修改项目并返回它，从而形成修改项目的新集合：

```php
$collection = collect([1, 2, 3, 4, 5]);

$multiplied = $collection->map(function (int $item, int $key) {
    return $item * 2;
});

$multiplied->all();

// [2, 4, 6, 8, 10]
```

> [!NOTE]
> 与大多数其他集合方法一样，`map`返回一个新的集合实例；它不会修改它所调用的集合。如果要对原有集合进行改造，请使用[变换](#method-transform)方法。

<a name="method-mapinto"></a>
#### `mapInto()` {.collection-method}

`mapInto()`方法迭代集合，通过将值传递到构造函数来创建给定类的新实例：

```php
class Currency
{
    /**
     * Create a new currency instance.
     */
    function __construct(
        public string $code,
    ) {}
}

$collection = collect(['USD', 'EUR', 'GBP']);

$currencies = $collection->mapInto(Currency::class);

$currencies->all();

// [Currency('USD'), Currency('EUR'), Currency('GBP')]
```

<a name="method-mapspread"></a>
#### `mapSpread()` {.collection-method}

`mapSpread`方法迭代集合的项目，将每个嵌套项目值传递到给定的闭包中。闭包可以自由地修改该项目并将其返回，从而形成一个新的修改项目集合：

```php
$collection = collect([0, 1, 2, 3, 4, 5, 6, 7, 8, 9]);

$chunks = $collection->chunk(2);

$sequence = $chunks->mapSpread(function (int $even, int $odd) {
    return $even + $odd;
});

$sequence->all();

// [1, 5, 9, 13, 17]
```

<a name="method-maptogroups"></a>
#### `mapToGroups()` {.collection-method}

`mapToGroups`方法通过给定的闭包对集合的项目进行分组。闭包应该返回一个包含单个键/值对的关联数组，从而形成一个新的分组值集合：

```php
$collection = collect([
    [
        'name' => 'John Doe',
        'department' => 'Sales',
    ],
    [
        'name' => 'Jane Doe',
        'department' => 'Sales',
    ],
    [
        'name' => 'Johnny Doe',
        'department' => 'Marketing',
    ]
]);

$grouped = $collection->mapToGroups(function (array $item, int $key) {
    return [$item['department'] => $item['name']];
});

$grouped->all();

/*
    [
        'Sales' => ['John Doe', 'Jane Doe'],
        'Marketing' => ['Johnny Doe'],
    ]
*/

$grouped->get('Sales')->all();

// ['John Doe', 'Jane Doe']
```

<a name="method-mapwithkeys"></a>
#### `mapWithKeys()` {.collection-method}

`mapWithKeys`方法迭代集合并将每个值传递给给定的回调。回调应返回一个包含单个键/值对的关联数组：

```php
$collection = collect([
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
]);

$keyed = $collection->mapWithKeys(function (array $item, int $key) {
    return [$item['email'] => $item['name']];
});

$keyed->all();

/*
    [
        'john@example.com' => 'John',
        'jane@example.com' => 'Jane',
    ]
*/
```

<a name="method-max"></a>
#### `max()` {.collection-method}

`max`方法返回给定键的最大值：

```php
$max = collect([
    ['foo' => 10],
    ['foo' => 20]
])->max('foo');

// 20

$max = collect([1, 2, 3, 4, 5])->max();

// 5
```

<a name="method-median"></a>
#### `median()` {.collection-method}

`median`方法返回给定键的[中值](https://en.wikipedia.org/wiki/Median)：

```php
$median = collect([
    ['foo' => 10],
    ['foo' => 10],
    ['foo' => 20],
    ['foo' => 40]
])->median('foo');

// 15

$median = collect([1, 1, 2, 4])->median();

// 1.5
```

<a name="method-merge"></a>
#### `merge()` {.collection-method}

`merge`方法将给定的数组或集合与原始集合合并。如果给定项目中的字符串键与原始集合中的字符串键匹配，则给定项目的值将覆盖原始集合中的值：

```php
$collection = collect(['product_id' => 1, 'price' => 100]);

$merged = $collection->merge(['price' => 200, 'discount' => false]);

$merged->all();

// ['product_id' => 1, 'price' => 200, 'discount' => false]
```

如果给定项目的键是数字，则这些值将附加到集合的末尾：

```php
$collection = collect(['Desk', 'Chair']);

$merged = $collection->merge(['Bookcase', 'Door']);

$merged->all();

// ['Desk', 'Chair', 'Bookcase', 'Door']
```

<a name="method-mergerecursive"></a>
#### `mergeRecursive()` {.collection-method}

`mergeRecursive`方法将给定的数组或集合递归地与原始集合合并。如果给定项中的字符串键与原始集合中的字符串键匹配，则这些键的值将合并到一个数组中，并且这是递归完成的：

```php
$collection = collect(['product_id' => 1, 'price' => 100]);

$merged = $collection->mergeRecursive([
    'product_id' => 2,
    'price' => 200,
    'discount' => false
]);

$merged->all();

// ['product_id' => [1, 2], 'price' => [100, 200], 'discount' => false]
```

<a name="method-min"></a>
#### `min()` {.collection-method}

`min`方法返回给定键的最小值：

```php
$min = collect([
    ['foo' => 10],
    ['foo' => 20]
])->min('foo');

// 10

$min = collect([1, 2, 3, 4, 5])->min();

// 1
```

<a name="method-mode"></a>
#### `mode()` {.collection-method}

`mode`方法返回给定键的[众数](https://en.wikipedia.org/wiki/Mode_(statistics))：

```php
$mode = collect([
    ['foo' => 10],
    ['foo' => 10],
    ['foo' => 20],
    ['foo' => 40]
])->mode('foo');

// [10]

$mode = collect([1, 1, 2, 4])->mode();

// [1]

$mode = collect([1, 1, 2, 2])->mode();

// [1, 2]
```

<a name="method-multiply"></a>
#### `multiply()` {.collection-method}

`multiply`方法创建集合中所有项目的指定数量的副本：

```php
$users = collect([
    ['name' => 'User #1', 'email' => 'user1@example.com'],
    ['name' => 'User #2', 'email' => 'user2@example.com'],
])->multiply(3);

/*
    [
        ['name' => 'User #1', 'email' => 'user1@example.com'],
        ['name' => 'User #2', 'email' => 'user2@example.com'],
        ['name' => 'User #1', 'email' => 'user1@example.com'],
        ['name' => 'User #2', 'email' => 'user2@example.com'],
        ['name' => 'User #1', 'email' => 'user1@example.com'],
        ['name' => 'User #2', 'email' => 'user2@example.com'],
    ]
*/
```

<a name="method-nth"></a>
#### `nth()` {.collection-method}

`nth`方法创建一个由每个第 n 个元素组成的新集合：

```php
$collection = collect(['a', 'b', 'c', 'd', 'e', 'f']);

$collection->nth(4);

// ['a', 'e']
```

您可以选择传递起始偏移量作为第二个参数：

```php
$collection->nth(4, 1);

// ['b', 'f']
```

<a name="method-only"></a>
#### `only()` {.collection-method}

`only`方法返回集合中具有指定键的项：

```php
$collection = collect([
    'product_id' => 1,
    'name' => 'Desk',
    'price' => 100,
    'discount' => false
]);

$filtered = $collection->only(['product_id', 'name']);

$filtered->all();

// ['product_id' => 1, 'name' => 'Desk']
```

`only`的倒数见[除了](#method-except)方法。

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-only)时，该方法的行为会被修改。

<a name="method-pad"></a>
#### `pad()` {.collection-method}

`pad`方法会用给定的值填充数组，直到数组达到指定的大小。此方法的行为类似于[数组垫](https://secure.php.net/manual/en/function.array-pad.php) PHP函数。

要向左填充，您应该指定负值。如果给定大小的绝对值小于或等于数组的长度，则不会进行填充：

```php
$collection = collect(['A', 'B', 'C']);

$filtered = $collection->pad(5, 0);

$filtered->all();

// ['A', 'B', 'C', 0, 0]

$filtered = $collection->pad(-5, 0);

$filtered->all();

// [0, 0, 'A', 'B', 'C']
```

<a name="method-partition"></a>
#### `partition()` {.collection-method}

`partition`方法可以与PHP数组解构结合使用，将通过给定真值测试的元素与未通过的元素分开：

```php
$collection = collect([1, 2, 3, 4, 5, 6]);

[$underThree, $equalOrAboveThree] = $collection->partition(function (int $i) {
    return $i < 3;
});

$underThree->all();

// [1, 2]

$equalOrAboveThree->all();

// [3, 4, 5, 6]
```

> [!NOTE]
> 当与[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-partition)交互时，该方法的行为会被修改。

<a name="method-percentage"></a>
#### `percentage()` {.collection-method}

`percentage`方法可用于快速确定集合中通过给定真值测试的项目的百分比：

```php
$collection = collect([1, 1, 2, 2, 2, 3]);

$percentage = $collection->percentage(fn (int $value) => $value === 1);

// 33.33
```

默认情况下，百分比将四舍五入到小数点后两位。但是，您可以通过向该方法提供第二个参数来自定义此行为：

```php
$percentage = $collection->percentage(fn (int $value) => $value === 1, precision: 3);

// 33.333
```

<a name="method-pipe"></a>
#### `pipe()` {.collection-method}

`pipe`方法将集合传递给给定的闭包并返回执行闭包的结果：

```php
$collection = collect([1, 2, 3]);

$piped = $collection->pipe(function (Collection $collection) {
    return $collection->sum();
});

// 6
```

<a name="method-pipeinto"></a>
#### `pipeInto()` {.collection-method}

`pipeInto`方法创建给定类的新实例并将集合传递给构造函数：

```php
class ResourceCollection
{
    /**
     * Create a new ResourceCollection instance.
     */
    public function __construct(
        public Collection $collection,
    ) {}
}

$collection = collect([1, 2, 3]);

$resource = $collection->pipeInto(ResourceCollection::class);

$resource->collection->all();

// [1, 2, 3]
```

<a name="method-pipethrough"></a>
#### `pipeThrough()` {.collection-method}

`pipeThrough`方法将集合传递给给定的闭包数组，并返回执行闭包的结果：

```php
use Illuminate\Support\Collection;

$collection = collect([1, 2, 3]);

$result = $collection->pipeThrough([
    function (Collection $collection) {
        return $collection->merge([4, 5]);
    },
    function (Collection $collection) {
        return $collection->sum();
    },
]);

// 15
```

<a name="method-pluck"></a>
#### `pluck()` {.collection-method}

`pluck`方法检索给定键的所有值：

```php
$collection = collect([
    ['product_id' => 'prod-100', 'name' => 'Desk'],
    ['product_id' => 'prod-200', 'name' => 'Chair'],
]);

$plucked = $collection->pluck('name');

$plucked->all();

// ['Desk', 'Chair']
```

您还可以指定如何对结果集合进行键控：

```php
$plucked = $collection->pluck('name', 'product_id');

$plucked->all();

// ['prod-100' => 'Desk', 'prod-200' => 'Chair']
```

`pluck`方法还支持使用“点”表示法检索嵌套值：

```php
$collection = collect([
    [
        'name' => 'Laracon',
        'speakers' => [
            'first_day' => ['Rosa', 'Judith'],
        ],
    ],
    [
        'name' => 'VueConf',
        'speakers' => [
            'first_day' => ['Abigail', 'Joey'],
        ],
    ],
]);

$plucked = $collection->pluck('speakers.first_day');

$plucked->all();

// [['Rosa', 'Judith'], ['Abigail', 'Joey']]
```

如果存在重复的键，最后一个匹配的元素将被插入到提取的集合中：

```php
$collection = collect([
    ['brand' => 'Tesla',  'color' => 'red'],
    ['brand' => 'Pagani', 'color' => 'white'],
    ['brand' => 'Tesla',  'color' => 'black'],
    ['brand' => 'Pagani', 'color' => 'orange'],
]);

$plucked = $collection->pluck('color', 'brand');

$plucked->all();

// ['Tesla' => 'black', 'Pagani' => 'orange']
```

<a name="method-pop"></a>
#### `pop()` {.collection-method}

`pop`方法删除并返回集合中的最后一项。如果集合为空，则返回`null`：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->pop();

// 5

$collection->all();

// [1, 2, 3, 4]
```

您可以将一个整数传递给`pop`方法来从集合末尾删除并返回多个项目：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->pop(3);

// collect([5, 4, 3])

$collection->all();

// [1, 2]
```

<a name="method-prepend"></a>
#### `prepend()` {.collection-method}

`prepend`方法将一个项目添加到集合的开头：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->prepend(0);

$collection->all();

// [0, 1, 2, 3, 4, 5]
```

您还可以传递第二个参数来指定前置项的键：

```php
$collection = collect(['one' => 1, 'two' => 2]);

$collection->prepend(0, 'zero');

$collection->all();

// ['zero' => 0, 'one' => 1, 'two' => 2]
```

<a name="method-pull"></a>
#### `pull()` {.collection-method}

`pull`方法通过其键从集合中删除并返回一个项目：

```php
$collection = collect(['product_id' => 'prod-100', 'name' => 'Desk']);

$collection->pull('name');

// 'Desk'

$collection->all();

// ['product_id' => 'prod-100']
```

<a name="method-push"></a>
#### `push()` {.collection-method}

`push`方法将一个项目追加到集合的末尾：

```php
$collection = collect([1, 2, 3, 4]);

$collection->push(5);

$collection->all();

// [1, 2, 3, 4, 5]
```

您还可以提供多个项目以附加到集合的末尾：

```php
$collection = collect([1, 2, 3, 4]);

$collection->push(5, 6, 7);

$collection->all();

// [1, 2, 3, 4, 5, 6, 7]
```

<a name="method-put"></a>
#### `put()` {.collection-method}

`put`方法设置集合中给定的键和值：

```php
$collection = collect(['product_id' => 1, 'name' => 'Desk']);

$collection->put('price', 100);

$collection->all();

// ['product_id' => 1, 'name' => 'Desk', 'price' => 100]
```

<a name="method-random"></a>
#### `random()` {.collection-method}

`random`方法从集合中返回一个随机项：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->random();

// 4 - (retrieved randomly)
```

您可以将一个整数传递给`random`来指定您要随机检索的项目数。当显式传递您希望接收的项目数量时，始终会返回项目集合：

```php
$random = $collection->random(3);

$random->all();

// [2, 4, 5] - (retrieved randomly)
```

如果集合实例的项目少于请求的数量，`random`方法将抛出`InvalidArgumentException`。

`random`方法还接受一个闭包，它将接收当前集合实例：

```php
use Illuminate\Support\Collection;

$random = $collection->random(fn (Collection $items) => min(10, count($items)));

$random->all();

// [1, 2, 3, 4, 5] - (retrieved randomly)
```

<a name="method-range"></a>
#### `range()` {.collection-method}

`range`方法返回一个包含指定范围内整数的集合：

```php
$collection = collect()->range(3, 6);

$collection->all();

// [3, 4, 5, 6]
```

<a name="method-reduce"></a>
#### `reduce()` {.collection-method}

`reduce`方法将集合减少为单个值，将每次迭代的结果传递到后续迭代中：

```php
$collection = collect([1, 2, 3]);

$total = $collection->reduce(function (?int $carry, int $item) {
    return $carry + $item;
});

// 6
```

第一次迭代时`$carry`的值为`null`；但是，您可以通过将第二个参数传递给`reduce`来指定其初始值：

```php
$collection->reduce(function (int $carry, int $item) {
    return $carry + $item;
}, 4);

// 10
```

`reduce`方法还将数组键传递给给定的回调：

```php
$collection = collect([
    'usd' => 1400,
    'gbp' => 1200,
    'eur' => 1000,
]);

$ratio = [
    'usd' => 1,
    'gbp' => 1.37,
    'eur' => 1.22,
];

$collection->reduce(function (int $carry, int $value, string $key) use ($ratio) {
    return $carry + ($value * $ratio[$key]);
}, 0);

// 4264
```

<a name="method-reduce-into"></a>
#### `reduceInto()` {.collection-method}

`reduceInto`方法通过改变给定的初始值将集合减少为单个值。与`reduce`方法不同的是，给定的回调不需要返回累加值：

```php
class OrderStats
{
    public int $total = 0;

    public int $count = 0;
}

$orders = collect([
    ['amount' => 100],
    ['amount' => 250],
    ['amount' => 50],
]);

$stats = $orders->reduceInto(new OrderStats, function (OrderStats $stats, array $order) {
    $stats->total += $order['amount'];
    $stats->count++;
});

$stats->total;

// 400
```

当减少为标量或数组时，您应该在回调中通过引用接受它，以便您的突变应用于原始值：

```php
$collection = collect([1, 2, 3, 4, 5]);

$even = $collection->reduceInto([], function (array &$result, int $value) {
    if ($value % 2 === 0) {
        $result[] = $value;
    }
});

// [2, 4]
```

<a name="method-reduce-spread"></a>
#### `reduceSpread()` {.collection-method}

`reduceSpread`方法将集合简化为值数组，将每次迭代的结果传递到后续迭代中。此方法与`reduce`方法类似；但是，它可以接受多个初始值：

```php
[$creditsRemaining, $batch] = Image::where('status', 'unprocessed')
    ->get()
    ->reduceSpread(function (int $creditsRemaining, Collection $batch, Image $image) {
        if ($creditsRemaining >= $image->creditsRequired()) {
            $batch->push($image);

            $creditsRemaining -= $image->creditsRequired();
        }

        return [$creditsRemaining, $batch];
    }, $creditsAvailable, collect());
```

<a name="method-reject"></a>
#### `reject()` {.collection-method}

`reject`方法使用给定的闭包过滤集合。如果该项目应从结果集合中删除，则闭包应返回`true`：

```php
$collection = collect([1, 2, 3, 4]);

$filtered = $collection->reject(function (int $value, int $key) {
    return $value > 2;
});

$filtered->all();

// [1, 2]
```

`reject`法的逆过程见[过滤器](#method-filter)法。

<a name="method-replace"></a>
#### `replace()` {.collection-method}

`replace`方法的行为与`merge`类似；然而，除了覆盖具有字符串键的匹配项之外，`replace`方法还将覆盖集合中具有匹配数字键的项：

```php
$collection = collect(['Taylor', 'Abigail', 'James']);

$replaced = $collection->replace([1 => 'Victoria', 3 => 'Finn']);

$replaced->all();

// ['Taylor', 'Victoria', 'James', 'Finn']
```

<a name="method-replacerecursive"></a>
#### `replaceRecursive()` {.collection-method}

`replaceRecursive`方法的行为与`replace`类似，但它会递归到数组中并对内部值应用相同的替换过程：

```php
$collection = collect([
    'Taylor',
    'Abigail',
    [
        'James',
        'Victoria',
        'Finn'
    ]
]);

$replaced = $collection->replaceRecursive([
    'Charlie',
    2 => [1 => 'King']
]);

$replaced->all();

// ['Charlie', 'Abigail', ['James', 'King', 'Finn']]
```

<a name="method-reverse"></a>
#### `reverse()` {.collection-method}

`reverse`方法反转集合项目的顺序，保留原始键：

```php
$collection = collect(['a', 'b', 'c', 'd', 'e']);

$reversed = $collection->reverse();

$reversed->all();

/*
    [
        4 => 'e',
        3 => 'd',
        2 => 'c',
        1 => 'b',
        0 => 'a',
    ]
*/
```

<a name="method-search"></a>
#### `search()` {.collection-method}

`search`方法在集合中搜索给定值，如果找到则返回其键。如果没有找到则返回`false`：

```php
$collection = collect([2, 4, 6, 8]);

$collection->search(4);

// 1
```

搜索是使用“松散”比较来完成的，这意味着具有整数值的字符串将被视为等于相同值的整数。要使用“严格”比较，请将`true`作为第二个参数传递给该方法：

```php
collect([2, 4, 6, 8])->search('4', strict: true);

// false
```

或者，您可以提供自己的闭包来搜索通过给定真值测试的第一个项目：

```php
collect([2, 4, 6, 8])->search(function (int $item, int $key) {
    return $item > 5;
});

// 2
```

<a name="method-select"></a>
#### `select()` {.collection-method}

`select`方法从集合中选择给定的键，类似于SQL`SELECT`语句：

```php
$users = collect([
    ['name' => 'Taylor Otwell', 'role' => 'Developer', 'status' => 'active'],
    ['name' => 'Victoria Faith', 'role' => 'Researcher', 'status' => 'active'],
]);

$users->select(['name', 'role']);

/*
    [
        ['name' => 'Taylor Otwell', 'role' => 'Developer'],
        ['name' => 'Victoria Faith', 'role' => 'Researcher'],
    ],
*/
```

<a name="method-shift"></a>
#### `shift()` {.collection-method}

`shift`方法删除并返回集合中的第一项：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->shift();

// 1

$collection->all();

// [2, 3, 4, 5]
```

您可以向`shift`方法传递一个整数，以从集合的开头删除并返回多个项目：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->shift(3);

// collect([1, 2, 3])

$collection->all();

// [4, 5]
```

<a name="method-shuffle"></a>
#### `shuffle()` {.collection-method}

`shuffle`方法随机打乱集合中的项目：

```php
$collection = collect([1, 2, 3, 4, 5]);

$shuffled = $collection->shuffle();

$shuffled->all();

// [3, 2, 5, 1, 4] - (generated randomly)
```

<a name="method-skip"></a>
#### `skip()` {.collection-method}

`skip`方法返回一个新集合，并从集合开头删除给定数量的元素：

```php
$collection = collect([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);

$collection = $collection->skip(4);

$collection->all();

// [5, 6, 7, 8, 9, 10]
```

<a name="method-skipuntil"></a>
#### `skipUntil()` {.collection-method}

`skipUntil`方法会跳过集合中的项目，而给定的回调返回`false`。一旦回调返回`true`，集合中所有剩余的项目将作为新集合返回：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->skipUntil(function (int $item) {
    return $item >= 3;
});

$subset->all();

// [3, 4]
```

你也可以向`skipUntil`方法传递一个简单的值来跳过所有项目，直到找到给定的值：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->skipUntil(3);

$subset->all();

// [3, 4]
```

> [!WARNING]
> 如果未找到给定值或回调从未返回`true`，则`skipUntil`方法将返回一个空集合。

<a name="method-skipwhile"></a>
#### `skipWhile()` {.collection-method}

`skipWhile`方法会跳过集合中的项目，而给定的回调返回`true`。一旦回调返回`false`，集合中所有剩余的项目将作为新集合返回：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->skipWhile(function (int $item) {
    return $item <= 3;
});

$subset->all();

// [4]
```

> [!WARNING]
> 如果回调从未返回`false`，则`skipWhile`方法将返回一个空集合。

<a name="method-slice"></a>
#### `slice()` {.collection-method}

`slice`方法返回从给定索引开始的集合的切片：

```php
$collection = collect([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);

$slice = $collection->slice(4);

$slice->all();

// [5, 6, 7, 8, 9, 10]
```

如果您想限制返回切片的大小，请将所需的大小作为第二个参数传递给该方法：

```php
$slice = $collection->slice(4, 2);

$slice->all();

// [5, 6]
```

返回的切片将默认保留键。如果您不想保留原来的键，可以使用[价值观](#method-values)方法重新索引它们。

<a name="method-sliding"></a>
#### `sliding()` {.collection-method}

`sliding`方法返回一个新的块集合，表示集合中项目的“滑动窗口”视图：

```php
$collection = collect([1, 2, 3, 4, 5]);

$chunks = $collection->sliding(2);

$chunks->toArray();

// [[1, 2], [2, 3], [3, 4], [4, 5]]
```

这与[每个传播](#method-eachspread)方法结合使用特别有用：

```php
$transactions->sliding(2)->eachSpread(function ($previous, $current) {
    $current->total = $previous->total + $current->amount;
});
```

您可以选择传递第二个“步长”值，该值确定每个块的第一项之间的距离：

```php
$collection = collect([1, 2, 3, 4, 5]);

$chunks = $collection->sliding(3, step: 2);

$chunks->toArray();

// [[1, 2, 3], [3, 4, 5]]
```

<a name="method-sole"></a>
#### `sole()` {.collection-method}

`sole`方法返回集合中通过给定真值测试的第一个元素，但前提是真值测试与一个元素完全匹配：

```php
collect([1, 2, 3, 4])->sole(function (int $value, int $key) {
    return $value === 2;
});

// 2
```

您还可以将键/值对传递给`sole`方法，该方法将返回集合中与给定对匹配的第一个元素，但前提是它恰好有一个元素匹配：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
]);

$collection->sole('product', 'Chair');

// ['product' => 'Chair', 'price' => 100]
```

或者，如果集合只有一个元素，也可以调用不带参数的`sole`方法来获取集合中的第一个元素：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
]);

$collection->sole();

// ['product' => 'Desk', 'price' => 200]
```

如果集合中没有`sole`方法应该返回的元素，则会抛出`\Illuminate\Support\ItemNotFoundException`异常。如果需要返回多个元素，则会抛出`\Illuminate\Support\MultipleItemsFoundException`。

<a name="method-some"></a>
#### `some()` {.collection-method}

别名为[包含](#method-contains)方法。

<a name="method-sort"></a>
#### `sort()` {.collection-method}

`sort`方法对集合进行排序。排序后的集合保留了原始数组键，因此在下面的示例中我们将使用[价值观](#method-values)方法将键重置为连续编号的索引：

```php
$collection = collect([5, 3, 1, 2, 4]);

$sorted = $collection->sort();

$sorted->values()->all();

// [1, 2, 3, 4, 5]
```

如果你的排序需求更高级，你可以用自己的算法传递回调给`sort`。请参阅[排序](https://secure.php.net/manual/en/function.uasort.php#refsect1-function.uasort-parameters)上的PHP文档，这是集合的`sort`方法调用内部使用的内容。

> [!NOTE]
> 如果需要对嵌套数组或对象的集合进行排序，请参阅[排序方式](#method-sortby)和[按描述排序](#method-sortbydesc)方法。

<a name="method-sortby"></a>
#### `sortBy()` {.collection-method}

`sortBy`方法按给定的键对集合进行排序。排序后的集合保留了原始数组键，因此在下面的示例中我们将使用[价值观](#method-values)方法将键重置为连续编号的索引：

```php
$collection = collect([
    ['name' => 'Desk', 'price' => 200],
    ['name' => 'Chair', 'price' => 100],
    ['name' => 'Bookcase', 'price' => 150],
]);

$sorted = $collection->sortBy('price');

$sorted->values()->all();

/*
    [
        ['name' => 'Chair', 'price' => 100],
        ['name' => 'Bookcase', 'price' => 150],
        ['name' => 'Desk', 'price' => 200],
    ]
*/
```

`sortBy`方法接受[排序标志](https://www.php.net/manual/en/function.sort.php)作为其第二个参数：

```php
$collection = collect([
    ['title' => 'Item 1'],
    ['title' => 'Item 12'],
    ['title' => 'Item 3'],
]);

$sorted = $collection->sortBy('title', SORT_NATURAL);

$sorted->values()->all();

/*
    [
        ['title' => 'Item 1'],
        ['title' => 'Item 3'],
        ['title' => 'Item 12'],
    ]
*/
```

或者，您可以传递自己的闭包来确定如何对集合的值进行排序：

```php
$collection = collect([
    ['name' => 'Desk', 'colors' => ['Black', 'Mahogany']],
    ['name' => 'Chair', 'colors' => ['Black']],
    ['name' => 'Bookcase', 'colors' => ['Red', 'Beige', 'Brown']],
]);

$sorted = $collection->sortBy(function (array $product, int $key) {
    return count($product['colors']);
});

$sorted->values()->all();

/*
    [
        ['name' => 'Chair', 'colors' => ['Black']],
        ['name' => 'Desk', 'colors' => ['Black', 'Mahogany']],
        ['name' => 'Bookcase', 'colors' => ['Red', 'Beige', 'Brown']],
    ]
*/
```

如果你想按多个属性对集合进行排序，你可以将排序操作数组传递给`sortBy`方法。每个排序操作都应该是一个数组，其中包含您希望排序的属性和所需排序的方向：

```php
$collection = collect([
    ['name' => 'Taylor Otwell', 'age' => 34],
    ['name' => 'Abigail Otwell', 'age' => 30],
    ['name' => 'Taylor Otwell', 'age' => 36],
    ['name' => 'Abigail Otwell', 'age' => 32],
]);

$sorted = $collection->sortBy([
    ['name', 'asc'],
    ['age', 'desc'],
]);

$sorted->values()->all();

/*
    [
        ['name' => 'Abigail Otwell', 'age' => 32],
        ['name' => 'Abigail Otwell', 'age' => 30],
        ['name' => 'Taylor Otwell', 'age' => 36],
        ['name' => 'Taylor Otwell', 'age' => 34],
    ]
*/
```

当按多个属性对集合进行排序时，您还可以提供定义每个排序操作的闭包：

```php
$collection = collect([
    ['name' => 'Taylor Otwell', 'age' => 34],
    ['name' => 'Abigail Otwell', 'age' => 30],
    ['name' => 'Taylor Otwell', 'age' => 36],
    ['name' => 'Abigail Otwell', 'age' => 32],
]);

$sorted = $collection->sortBy([
    fn (array $a, array $b) => $a['name'] <=> $b['name'],
    fn (array $a, array $b) => $b['age'] <=> $a['age'],
]);

$sorted->values()->all();

/*
    [
        ['name' => 'Abigail Otwell', 'age' => 32],
        ['name' => 'Abigail Otwell', 'age' => 30],
        ['name' => 'Taylor Otwell', 'age' => 36],
        ['name' => 'Taylor Otwell', 'age' => 34],
    ]
*/
```

<a name="method-sortbydesc"></a>
#### `sortByDesc()` {.collection-method}

该方法与[排序方式](#method-sortby)方法具有相同的签名，但将以相反的顺序对集合进行排序。

<a name="method-sortdesc"></a>
#### `sortDesc()` {.collection-method}

该方法将以与[排序](#method-sort)方法相反的顺序对集合进行排序：

```php
$collection = collect([5, 3, 1, 2, 4]);

$sorted = $collection->sortDesc();

$sorted->values()->all();

// [5, 4, 3, 2, 1]
```

与`sort`不同，您不能将闭包传递给`sortDesc`。相反，你应该使用[排序](#method-sort)方法并反转你的比较。

<a name="method-sortkeys"></a>
#### `sortKeys()` {.collection-method}

`sortKeys`方法根据底层关联数组的键对集合进行排序：

```php
$collection = collect([
    'id' => 22345,
    'first' => 'John',
    'last' => 'Doe',
]);

$sorted = $collection->sortKeys();

$sorted->all();

/*
    [
        'first' => 'John',
        'id' => 22345,
        'last' => 'Doe',
    ]
*/
```

<a name="method-sortkeysdesc"></a>
#### `sortKeysDesc()` {.collection-method}

该方法与[排序键](#method-sortkeys)方法具有相同的签名，但将以相反的顺序对集合进行排序。

<a name="method-sortkeysusing"></a>
#### `sortKeysUsing()` {.collection-method}

`sortKeysUsing`方法使用回调按底层关联数组的键对集合进行排序：

```php
$collection = collect([
    'ID' => 22345,
    'first' => 'John',
    'last' => 'Doe',
]);

$sorted = $collection->sortKeysUsing('strnatcasecmp');

$sorted->all();

/*
    [
        'first' => 'John',
        'ID' => 22345,
        'last' => 'Doe',
    ]
*/
```

回调必须是返回小于、等于或大于零的整数的比较函数。欲了解更多信息，请参阅[英国排序](https://www.php.net/manual/en/function.uksort.php#refsect1-function.uksort-parameters)上的PHP文档，这是`sortKeysUsing`方法内部使用的PHP函数。

<a name="method-splice"></a>
#### `splice()` {.collection-method}

`splice`方法删除并返回从指定索引开始的项目切片：

```php
$collection = collect([1, 2, 3, 4, 5]);

$chunk = $collection->splice(2);

$chunk->all();

// [3, 4, 5]

$collection->all();

// [1, 2]
```

您可以传递第二个参数来限制结果集合的大小：

```php
$collection = collect([1, 2, 3, 4, 5]);

$chunk = $collection->splice(2, 1);

$chunk->all();

// [3]

$collection->all();

// [1, 2, 4, 5]
```

此外，您可以传递包含新项目的第三个参数来替换从集合中删除的项目：

```php
$collection = collect([1, 2, 3, 4, 5]);

$chunk = $collection->splice(2, 1, [10, 11]);

$chunk->all();

// [3]

$collection->all();

// [1, 2, 10, 11, 4, 5]
```

<a name="method-split"></a>
#### `split()` {.collection-method}

`split`方法将集合分成给定数量的组：

```php
$collection = collect([1, 2, 3, 4, 5]);

$groups = $collection->split(3);

$groups->all();

// [[1, 2], [3, 4], [5]]
```

<a name="method-splitin"></a>
#### `splitIn()` {.collection-method}

`splitIn`方法将集合分成给定数量的组，在将剩余部分分配给最终组之前完全填充非终端组：

```php
$collection = collect([1, 2, 3, 4, 5, 6, 7, 8, 9, 10]);

$groups = $collection->splitIn(3);

$groups->all();

// [[1, 2, 3, 4], [5, 6, 7, 8], [9, 10]]
```

<a name="method-sum"></a>
#### `sum()` {.collection-method}

`sum`方法返回集合中所有项目的总和：

```php
collect([1, 2, 3, 4, 5])->sum();

// 15
```

如果集合包含嵌套数组或对象，则应传递一个用于确定要求和的值的键：

```php
$collection = collect([
    ['name' => 'JavaScript: The Good Parts', 'pages' => 176],
    ['name' => 'JavaScript: The Definitive Guide', 'pages' => 1096],
]);

$collection->sum('pages');

// 1272
```

此外，您可以传递自己的闭包来确定要对集合中的哪些值求和：

```php
$collection = collect([
    ['name' => 'Chair', 'colors' => ['Black']],
    ['name' => 'Desk', 'colors' => ['Black', 'Mahogany']],
    ['name' => 'Bookcase', 'colors' => ['Red', 'Beige', 'Brown']],
]);

$collection->sum(function (array $product) {
    return count($product['colors']);
});

// 6
```

<a name="method-take"></a>
#### `take()` {.collection-method}

`take`方法返回一个具有指定项数的新集合：

```php
$collection = collect([0, 1, 2, 3, 4, 5]);

$chunk = $collection->take(3);

$chunk->all();

// [0, 1, 2]
```

您还可以传递一个负整数以从集合末尾获取指定数量的项目：

```php
$collection = collect([0, 1, 2, 3, 4, 5]);

$chunk = $collection->take(-2);

$chunk->all();

// [4, 5]
```

<a name="method-takeuntil"></a>
#### `takeUntil()` {.collection-method}

`takeUntil`方法返回集合中的项目，直到给定的回调返回`true`：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->takeUntil(function (int $item) {
    return $item >= 3;
});

$subset->all();

// [1, 2]
```

你也可以向`takeUntil`方法传递一个简单的值来获取项目，直到找到给定的值：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->takeUntil(3);

$subset->all();

// [1, 2]
```

> [!WARNING]
> 如果未找到给定值或回调从未返回`true`，则`takeUntil`方法将返回集合中的所有项目。

<a name="method-takewhile"></a>
#### `takeWhile()` {.collection-method}

`takeWhile`方法返回集合中的项目，直到给定的回调返回`false`：

```php
$collection = collect([1, 2, 3, 4]);

$subset = $collection->takeWhile(function (int $item) {
    return $item < 3;
});

$subset->all();

// [1, 2]
```

> [!WARNING]
> 如果回调从未返回`false`，则`takeWhile`方法将返回集合中的所有项目。

<a name="method-tap"></a>
#### `tap()` {.collection-method}

`tap`方法将集合传递给给定的回调，允许您在特定点“点击”集合并对项目执行某些操作，同时不影响集合本身。然后通过`tap`方法返回集合：

```php
collect([2, 4, 3, 1, 5])
    ->sort()
    ->tap(function (Collection $collection) {
        Log::debug('Values after sorting', $collection->values()->all());
    })
    ->shift();

// 1
```

<a name="method-times"></a>
#### `times()` {.collection-method}

静态`times`方法通过调用给定的闭包指定次数来创建一个新集合：

```php
$collection = Collection::times(10, function (int $number) {
    return $number * 9;
});

$collection->all();

// [9, 18, 27, 36, 45, 54, 63, 72, 81, 90]
```

<a name="method-toarray"></a>
#### `toArray()` {.collection-method}

`toArray`方法将集合转换为普通的PHP `array`。如果集合的值为[Eloquent](/docs/{{version}}/eloquent)个模型，模型也会被转换为数组：

```php
$collection = collect(['name' => 'Desk', 'price' => 200]);

$collection->toArray();

// ['name' => 'Desk', 'price' => 200]
```

> [!WARNING]
> `toArray`还将作为`Arrayable`实例的集合的所有嵌套对象转换为数组。如果你想获取集合底层的原始数组，请使用[全部](#method-all)方法。

<a name="method-tojson"></a>
#### `toJson()` {.collection-method}

`toJson`方法将集合转换为JSON序列化字符串：

```php
$collection = collect(['name' => 'Desk', 'price' => 200]);

$collection->toJson();

// '{"name":"Desk","price":200}'
```

<a name="method-to-pretty-json"></a>
#### `toPrettyJson()` {.collection-method}

`toPrettyJson`方法使用`JSON_PRETTY_PRINT`选项将集合转换为格式化的JSON字符串：

```php
$collection = collect(['name' => 'Desk', 'price' => 200]);

$collection->toPrettyJson();
```

<a name="method-transform"></a>
#### `transform()` {.collection-method}

`transform`方法迭代集合并对集合中的每个项目调用给定的回调。集合中的项目将被回调返回的值替换：

```php
$collection = collect([1, 2, 3, 4, 5]);

$collection->transform(function (int $item, int $key) {
    return $item * 2;
});

$collection->all();

// [2, 4, 6, 8, 10]
```

> [!WARNING]
> 与大多数其他收集方法不同，`transform`修改收集本身。如果您想创建一个新的集合，请使用[映射](#method-map)方法。

<a name="method-undot"></a>
#### `undot()` {.collection-method}

`undot`方法将使用“点”表示法的单维集合扩展为多维集合：

```php
$person = collect([
    'name.first_name' => 'Marie',
    'name.last_name' => 'Valentine',
    'address.line_1' => '2992 Eagle Drive',
    'address.line_2' => '',
    'address.suburb' => 'Detroit',
    'address.state' => 'MI',
    'address.postcode' => '48219'
]);

$person = $person->undot();

$person->toArray();

/*
    [
        "name" => [
            "first_name" => "Marie",
            "last_name" => "Valentine",
        ],
        "address" => [
            "line_1" => "2992 Eagle Drive",
            "line_2" => "",
            "suburb" => "Detroit",
            "state" => "MI",
            "postcode" => "48219",
        ],
    ]
*/
```

<a name="method-union"></a>
#### `union()` {.collection-method}

`union`方法将给定的数组添加到集合中。如果给定的数组包含原始集合中已有的键，则优先使用原始集合的值：

```php
$collection = collect([1 => ['a'], 2 => ['b']]);

$union = $collection->union([3 => ['c'], 1 => ['d']]);

$union->all();

// [1 => ['a'], 2 => ['b'], 3 => ['c']]
```

<a name="method-unique"></a>
#### `unique()` {.collection-method}

`unique`方法返回集合中所有唯一的项目。返回的集合保留了原始数组键，因此在下面的示例中我们将使用[价值观](#method-values)方法将键重置为连续编号的索引：

```php
$collection = collect([1, 1, 2, 2, 3, 4, 2]);

$unique = $collection->unique();

$unique->values()->all();

// [1, 2, 3, 4]
```

当处理嵌套数组或对象时，您可以指定用于确定唯一性的键：

```php
$collection = collect([
    ['name' => 'iPhone 6', 'brand' => 'Apple', 'type' => 'phone'],
    ['name' => 'iPhone 5', 'brand' => 'Apple', 'type' => 'phone'],
    ['name' => 'Apple Watch', 'brand' => 'Apple', 'type' => 'watch'],
    ['name' => 'Galaxy S6', 'brand' => 'Samsung', 'type' => 'phone'],
    ['name' => 'Galaxy Gear', 'brand' => 'Samsung', 'type' => 'watch'],
]);

$unique = $collection->unique('brand');

$unique->values()->all();

/*
    [
        ['name' => 'iPhone 6', 'brand' => 'Apple', 'type' => 'phone'],
        ['name' => 'Galaxy S6', 'brand' => 'Samsung', 'type' => 'phone'],
    ]
*/
```

最后，您还可以将自己的闭包传递给`unique`方法来指定哪个值应确定项目的唯一性：

```php
$unique = $collection->unique(function (array $item) {
    return $item['brand'].$item['type'];
});

$unique->values()->all();

/*
    [
        ['name' => 'iPhone 6', 'brand' => 'Apple', 'type' => 'phone'],
        ['name' => 'Apple Watch', 'brand' => 'Apple', 'type' => 'watch'],
        ['name' => 'Galaxy S6', 'brand' => 'Samsung', 'type' => 'phone'],
        ['name' => 'Galaxy Gear', 'brand' => 'Samsung', 'type' => 'watch'],
    ]
*/
```

`unique`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。使用[独特严格](#method-uniquestrict)方法，使用“严格”比较进行过滤。

> [!NOTE]
> 当使用[Eloquent 收藏](/docs/{{version}}/eloquent-collections#method-unique)时，该方法的行为会被修改。

<a name="method-uniquestrict"></a>
#### `uniqueStrict()` {.collection-method}

该方法与[独特的](#method-unique)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-unless"></a>
#### `unless()` {.collection-method}

`unless`方法将执行给定的回调，除非给该方法的第一个参数的计算结果为`true`。集合实例和赋予`unless`方法的第一个参数将提供给闭包：

```php
$collection = collect([1, 2, 3]);

$collection->unless(true, function (Collection $collection, bool $value) {
    return $collection->push(4);
});

$collection->unless(false, function (Collection $collection, bool $value) {
    return $collection->push(5);
});

$collection->all();

// [1, 2, 3, 5]
```

第二个回调可能会传递给`unless`方法。当赋予`unless`方法的第一个参数计算结果为`true`时，将执行第二个回调：

```php
$collection = collect([1, 2, 3]);

$collection->unless(true, function (Collection $collection, bool $value) {
    return $collection->push(4);
}, function (Collection $collection, bool $value) {
    return $collection->push(5);
});

$collection->all();

// [1, 2, 3, 5]
```

`unless`的倒数见[当](#method-when)方法。

<a name="method-unlessempty"></a>
#### `unlessEmpty()` {.collection-method}

别名为[当不为空时](#method-whennotempty)方法。

<a name="method-unlessnotempty"></a>
#### `unlessNotEmpty()` {.collection-method}

别名为[当为空时](#method-whenempty)方法。

<a name="method-unwrap"></a>
#### `unwrap()` {.collection-method}

静态`unwrap`方法在适用时从给定值返回集合的基础项：

```php
Collection::unwrap(collect('John Doe'));

// ['John Doe']

Collection::unwrap(['John Doe']);

// ['John Doe']

Collection::unwrap('John Doe');

// 'John Doe'
```

<a name="method-value"></a>
#### `value()` {.collection-method}

`value`方法从集合的第一个元素中检索给定值：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Speaker', 'price' => 400],
]);

$value = $collection->value('price');

// 200
```

<a name="method-values"></a>
#### `values()` {.collection-method}

`values`方法返回一个新集合，其中键重置为连续整数：

```php
$collection = collect([
    10 => ['product' => 'Desk', 'price' => 200],
    11 => ['product' => 'Speaker', 'price' => 400],
]);

$values = $collection->values();

$values->all();

/*
    [
        0 => ['product' => 'Desk', 'price' => 200],
        1 => ['product' => 'Speaker', 'price' => 400],
    ]
*/
```

<a name="method-when"></a>
#### `when()` {.collection-method}

当给予该方法的第一个参数的计算结果为`true`时，`when`方法将执行给定的回调。集合实例和赋予`when`方法的第一个参数将提供给闭包：

```php
$collection = collect([1, 2, 3]);

$collection->when(true, function (Collection $collection, bool $value) {
    return $collection->push(4);
});

$collection->when(false, function (Collection $collection, bool $value) {
    return $collection->push(5);
});

$collection->all();

// [1, 2, 3, 4]
```

第二个回调可能会传递给`when`方法。当赋予`when`方法的第一个参数计算结果为`false`时，将执行第二个回调：

```php
$collection = collect([1, 2, 3]);

$collection->when(false, function (Collection $collection, bool $value) {
    return $collection->push(4);
}, function (Collection $collection, bool $value) {
    return $collection->push(5);
});

$collection->all();

// [1, 2, 3, 5]
```

`when`的倒数见[除非](#method-unless)方法。

<a name="method-whenempty"></a>
#### `whenEmpty()` {.collection-method}

当集合为空时，`whenEmpty`方法将执行给定的回调：

```php
$collection = collect(['Michael', 'Tom']);

$collection->whenEmpty(function (Collection $collection) {
    return $collection->push('Adam');
});

$collection->all();

// ['Michael', 'Tom']

$collection = collect();

$collection->whenEmpty(function (Collection $collection) {
    return $collection->push('Adam');
});

$collection->all();

// ['Adam']
```

第二个闭包可以传递给`whenEmpty`方法，该方法将在集合不为空时执行：

```php
$collection = collect(['Michael', 'Tom']);

$collection->whenEmpty(function (Collection $collection) {
    return $collection->push('Adam');
}, function (Collection $collection) {
    return $collection->push('Taylor');
});

$collection->all();

// ['Michael', 'Tom', 'Taylor']
```

`whenEmpty`的倒数见[当不为空时](#method-whennotempty)方法。

<a name="method-whennotempty"></a>
#### `whenNotEmpty()` {.collection-method}

当集合不为空时，`whenNotEmpty`方法将执行给定的回调：

```php
$collection = collect(['Michael', 'Tom']);

$collection->whenNotEmpty(function (Collection $collection) {
    return $collection->push('Adam');
});

$collection->all();

// ['Michael', 'Tom', 'Adam']

$collection = collect();

$collection->whenNotEmpty(function (Collection $collection) {
    return $collection->push('Adam');
});

$collection->all();

// []
```

第二个闭包可以传递给`whenNotEmpty`方法，该方法将在集合为空时执行：

```php
$collection = collect();

$collection->whenNotEmpty(function (Collection $collection) {
    return $collection->push('Adam');
}, function (Collection $collection) {
    return $collection->push('Taylor');
});

$collection->all();

// ['Taylor']
```

`whenNotEmpty`的倒数见[当为空时](#method-whenempty)方法。

<a name="method-where"></a>
#### `where()` {.collection-method}

`where`方法通过给定的键/值对过滤集合：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
    ['product' => 'Bookcase', 'price' => 150],
    ['product' => 'Door', 'price' => 100],
]);

$filtered = $collection->where('price', 100);

$filtered->all();

/*
    [
        ['product' => 'Chair', 'price' => 100],
        ['product' => 'Door', 'price' => 100],
    ]
*/
```

`where`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。使用[其中严格](#method-wherestrict)方法通过“严格”比较进行过滤，或使用[哪里为空](#method-wherenull)和[其中不为空](#method-wherenotnull)方法过滤`null`值。

或者，您可以传递比较运算符作为第二个参数。支持的运算符有：'==='、'!=='、'!='、'=='、'='、'<>'、'>'、'<'、'>=' 和 '<='：

```php
$collection = collect([
    ['name' => 'Jim', 'platform' => 'Mac'],
    ['name' => 'Sally', 'platform' => 'Mac'],
    ['name' => 'Sue', 'platform' => 'Linux'],
]);

$filtered = $collection->where('platform', '!=', 'Linux');

$filtered->all();

/*
    [
        ['name' => 'Jim', 'platform' => 'Mac'],
        ['name' => 'Sally', 'platform' => 'Mac'],
    ]
*/
```

<a name="method-wherestrict"></a>
#### `whereStrict()` {.collection-method}

该方法与[哪里](#method-where)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-wherebetween"></a>
#### `whereBetween()` {.collection-method}

`whereBetween`方法通过确定指定项值是否在给定范围内来过滤集合：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 80],
    ['product' => 'Bookcase', 'price' => 150],
    ['product' => 'Pencil', 'price' => 30],
    ['product' => 'Door', 'price' => 100],
]);

$filtered = $collection->whereBetween('price', [100, 200]);

$filtered->all();

/*
    [
        ['product' => 'Desk', 'price' => 200],
        ['product' => 'Bookcase', 'price' => 150],
        ['product' => 'Door', 'price' => 100],
    ]
*/
```

<a name="method-wherein"></a>
#### `whereIn()` {.collection-method}

`whereIn`方法从集合中删除不具有给定数组中包含的指定项目值的元素：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
    ['product' => 'Bookcase', 'price' => 150],
    ['product' => 'Door', 'price' => 100],
]);

$filtered = $collection->whereIn('price', [150, 200]);

$filtered->all();

/*
    [
        ['product' => 'Desk', 'price' => 200],
        ['product' => 'Bookcase', 'price' => 150],
    ]
*/
```

`whereIn`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。使用[严格的地方](#method-whereinstrict)方法，使用“严格”比较进行过滤。

<a name="method-whereinstrict"></a>
#### `whereInStrict()` {.collection-method}

该方法与[其中在](#method-wherein)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-whereinstanceof"></a>
#### `whereInstanceOf()` {.collection-method}

`whereInstanceOf`方法按给定的类类型过滤集合：

```php
use App\Models\User;
use App\Models\Post;

$collection = collect([
    new User,
    new User,
    new Post,
]);

$filtered = $collection->whereInstanceOf(User::class);

$filtered->all();

// [App\Models\User, App\Models\User]
```

<a name="method-wherenotbetween"></a>
#### `whereNotBetween()` {.collection-method}

`whereNotBetween`方法通过确定指定项值是否超出给定范围来过滤集合：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 80],
    ['product' => 'Bookcase', 'price' => 150],
    ['product' => 'Pencil', 'price' => 30],
    ['product' => 'Door', 'price' => 100],
]);

$filtered = $collection->whereNotBetween('price', [100, 200]);

$filtered->all();

/*
    [
        ['product' => 'Chair', 'price' => 80],
        ['product' => 'Pencil', 'price' => 30],
    ]
*/
```

<a name="method-wherenotin"></a>
#### `whereNotIn()` {.collection-method}

`whereNotIn`方法从集合中删除具有给定数组中包含的指定项值的元素：

```php
$collection = collect([
    ['product' => 'Desk', 'price' => 200],
    ['product' => 'Chair', 'price' => 100],
    ['product' => 'Bookcase', 'price' => 150],
    ['product' => 'Door', 'price' => 100],
]);

$filtered = $collection->whereNotIn('price', [150, 200]);

$filtered->all();

/*
    [
        ['product' => 'Chair', 'price' => 100],
        ['product' => 'Door', 'price' => 100],
    ]
*/
```

`whereNotIn`方法在检查项目值时使用“松散”比较，这意味着具有整数值的字符串将被视为等于相同值的整数。使用[不严格的地方](#method-wherenotinstrict)方法，使用“严格”比较进行过滤。

<a name="method-wherenotinstrict"></a>
#### `whereNotInStrict()` {.collection-method}

该方法与[不在哪里](#method-wherenotin)方法具有相同的签名；但是，所有值都是使用“严格”比较进行比较的。

<a name="method-wherenotnull"></a>
#### `whereNotNull()` {.collection-method}

`whereNotNull`方法返回集合中给定键不是`null`的项目：

```php
$collection = collect([
    ['name' => 'Desk'],
    ['name' => null],
    ['name' => 'Bookcase'],
    ['name' => 0],
    ['name' => ''],
]);

$filtered = $collection->whereNotNull('name');

$filtered->all();

/*
    [
        ['name' => 'Desk'],
        ['name' => 'Bookcase'],
        ['name' => 0],
        ['name' => ''],
    ]
*/
```

<a name="method-wherenull"></a>
#### `whereNull()` {.collection-method}

`whereNull`方法返回给定键为`null`的集合中的项目：

```php
$collection = collect([
    ['name' => 'Desk'],
    ['name' => null],
    ['name' => 'Bookcase'],
    ['name' => 0],
    ['name' => ''],
]);

$filtered = $collection->whereNull('name');

$filtered->all();

/*
    [
        ['name' => null],
    ]
*/
```

<a name="method-wrap"></a>
#### `wrap()` {.collection-method}

静态`wrap`方法在适用时将给定值包装在集合中：

```php
use Illuminate\Support\Collection;

$collection = Collection::wrap('John Doe');

$collection->all();

// ['John Doe']

$collection = Collection::wrap(['John Doe']);

$collection->all();

// ['John Doe']

$collection = Collection::wrap(collect('John Doe'));

$collection->all();

// ['John Doe']
```

<a name="method-zip"></a>
#### `zip()` {.collection-method}

`zip`方法将给定数组的值与原始集合的相应索引处的值合并在一起：

```php
$collection = collect(['Chair', 'Desk']);

$zipped = $collection->zip([100, 200]);

$zipped->all();

// [['Chair', 100], ['Desk', 200]]
```

<a name="higher-order-messages"></a>
## 高阶消息

集合还提供对“高阶消息”的支持，这是对集合执行常见操作的快捷方式。提供高阶消息的采集方式有：[平均](#method-average)、[平均](#method-avg)、[包含](#method-contains)、[每个](#method-each)、[每个](#method-every)、[过滤器](#method-filter)、[第一](#method-first)、[平面映射](#method-flatmap)、[分组依据](#method-groupby)、[密钥依据](#method-keyby)、[映射](#method-map)、[最大](#method-max)、[分钟](#method-min)、[分区](#method-partition)、[拒绝](#method-reject)、[跳过直到](#method-skipuntil)、[跳过同时](#method-skipwhile)、[一些](#method-some)、[排序方式](#method-sortby)、[按描述排序](#method-sortbydesc)、[总和](#method-sum)、[直到](#method-takeuntil)、[采取同时](#method-takewhile)、 [独特的](#method-unique)。

每个高阶消息都可以作为集合实例上的动态属性进行访问。例如，让我们使用`each`高阶消息来调用集合中每个对象的方法：

```php
use App\Models\User;

$users = User::where('votes', '>', 500)->get();

$users->each->markAsVip();
```

同样，我们可以使用`sum`高阶消息来收集一组用户的“投票”总数：

```php
$users = User::where('group', 'Development')->get();

return $users->sum->votes;
```

<a name="lazy-collections"></a>
## 惰性集合

<a name="lazy-collection-introduction"></a>
### 简介

> [!NOTE]
> 在详细了解Laravel的惰性集合之前，请花一些时间熟悉一下[PHP 发电机](https://www.php.net/manual/en/language.generators.overview.php)。

为了补充已经强大的`Collection`类，`LazyCollection`类利用PHP的[发电机](https://www.php.net/manual/en/language.generators.overview.php)来允许您处理非常大的数据集，同时保持较低的内存使用量。

例如，假设您的应用程序需要处理一个数 GB 的日志文件，同时利用Laravel的收集方法来解析日志。惰性集合可以用于在给定时间仅将文件的一小部分保留在内存中，而不是立即将整个文件读入内存：

```php
use App\Models\LogEntry;
use Illuminate\Support\LazyCollection;

LazyCollection::make(function () {
    $handle = fopen('log.txt', 'r');

    while (($line = fgets($handle)) !== false) {
        yield $line;
    }

    fclose($handle);
})->chunk(4)->map(function (LazyCollection $lines) {
    return LogEntry::fromLines($lines);
})->each(function (LogEntry $logEntry) {
    // Process the log entry...
});
```

或者，假设您需要迭代 10,000 个Eloquent模型。当使用传统的Laravel集合时，所有10,000个Eloquent模型必须同时加载到内存中：

```php
use App\Models\User;

$users = User::all()->filter(function (User $user) {
    return $user->id > 500;
});
```

然而，查询构建器的`cursor`方法返回`LazyCollection`实例。这允许您仍然只对数据库运行一个查询，而且一次只在内存中加载一个Eloquent模型。在此示例中，只有在我们实际单独迭代每个用户时才会执行`filter`回调，从而大幅减少内存使用量：

```php
use App\Models\User;

$users = User::cursor()->filter(function (User $user) {
    return $user->id > 500;
});

foreach ($users as $user) {
    echo $user->id;
}
```

<a name="creating-lazy-collections"></a>
### 创建惰性集合

要创建惰性集合实例，您应该将PHP生成器函数传递给集合的`make`方法：

```php
use Illuminate\Support\LazyCollection;

LazyCollection::make(function () {
    $handle = fopen('log.txt', 'r');

    while (($line = fgets($handle)) !== false) {
        yield $line;
    }

    fclose($handle);
});
```

<a name="the-enumerable-contract"></a>
### 可枚举契约

几乎所有在`Collection`类上可用的方法在`LazyCollection`类上也可用。这两个类都实现了`Illuminate\Support\Enumerable`契约，它定义了以下方法：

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

<div class="collection-method-list" markdown="1">

[之后](#method-after)
[全部](#method-all)
[平均](#method-average)
[平均](#method-avg)
[之前](#method-before)
[块](#method-chunk)
[块依据](#method-chunkby)
[块同时](#method-chunkwhile)
[崩溃](#method-collapse)
[收集](#method-collect)
[联合起来](#method-combine)
[连接](#method-concat)
[包含](#method-contains)
[包含严格](#method-containsstrict)
[计数](#method-count)
[计数依据](#method-countBy)
[交叉连接](#method-crossjoin)
[DD](#method-dd)
[差异](#method-diff)
[差异关联](#method-diffassoc)
[差异关联使用](#method-diffassocusing)
[差异键](#method-diffkeys)
[不包含](#method-doesntcontain)
[转储](#method-dump)
[重复项](#method-duplicates)
[重复严格](#method-duplicatesstrict)
[每个](#method-each)
[每个传播](#method-eachspread)
[每个](#method-every)
[除了](#method-except)
[过滤器](#method-filter)
[第一](#method-first)
[第一次或失败](#method-first-or-fail)
[首先在哪里](#method-first-where)
[平面映射](#method-flatmap)
[压扁](#method-flatten)
[翻转](#method-flip)
[页面](#method-forpage)
[得到](#method-get)
[分组依据](#method-groupby)
[有](#method-has)
[有任何](#method-hasany)
[有很多](#method-hasmany)
[拥有唯一](#method-hassole)
[内爆](#method-implode)
[相交](#method-intersect)
[交叉使用](#method-intersectusing)
[相交关联](#method-intersectAssoc)
[相交关联](#method-intersectassocusing)
[按键相交](#method-intersectbykeys)
[为空](#method-isempty)
[不为空](#method-isnotempty)
[加入](#method-join)
[密钥依据](#method-keyby)
[键](#method-keys)
[最后](#method-last)
[宏](#method-macro)
[使](#method-make)
[映射](#method-map)
[映射到](#method-mapinto)
[映射传播](#method-mapspread)
[映射到组](#method-maptogroups)
[带键映射](#method-mapwithkeys)
[最大](#method-max)
[中位数](#method-median)
[合并](#method-merge)
[合并递归](#method-mergerecursive)
[分钟](#method-min)
[模式](#method-mode)
[第n个](#method-nth)
[仅](#method-only)
[垫](#method-pad)
[分区](#method-partition)
[管子](#method-pipe)
[管入](#method-pipeinto)
[管道通过](#method-pipethrough)
[采摘](#method-pluck)
[随机的](#method-random)
[范围](#method-range)
[减少](#method-reduce)
[减少到](#method-reduce-into)
[减少价差](#method-reduce-spread)
[拒绝](#method-reject)
[替换](#method-replace)
[替换递归](#method-replacerecursive)
[反向](#method-reverse)
[搜索](#method-search)
[随机播放](#method-shuffle)
[跳过](#method-skip)
[跳过直到](#method-skipuntil)
[跳过同时](#method-skipwhile)
[切片](#method-slice)
[滑动](#method-sliding)
[鞋底](#method-sole)
[一些](#method-some)
[排序](#method-sort)
[排序方式](#method-sortby)
[按描述排序](#method-sortbydesc)
[排序描述](#method-sortdesc)
[排序键](#method-sortkeys)
[排序键描述](#method-sortkeysdesc)
[排序键使用](#method-sortkeysusing)
[分裂](#method-split)
[分裂](#method-splitin)
[总和](#method-sum)
[采取](#method-take)
[直到](#method-takeuntil)
[采取同时](#method-takewhile)
[点击](#method-tap)
[次](#method-times)
[到数组](#method-toarray)
[托森](#method-tojson)
[致PrettyJson](#method-to-pretty-json)
[撤消点](#method-undot)
[联盟](#method-union)
[独特的](#method-unique)
[独特严格](#method-uniquestrict)
[除非](#method-unless)
[除非为空](#method-unlessempty)
[除非不为空](#method-unlessnotempty)
[展开](#method-unwrap)
[价值观](#method-values)
[当](#method-when)
[当为空时](#method-whenempty)
[当不为空时](#method-whennotempty)
[哪里](#method-where)
[其中严格](#method-wherestrict)
[之间](#method-wherebetween)
[其中在](#method-wherein)
[严格的地方](#method-whereinstrict)
[所在实例](#method-whereinstanceof)
[不在其中](#method-wherenotbetween)
[不在哪里](#method-wherenotin)
[不严格的地方](#method-wherenotinstrict)
[其中不为空](#method-wherenotnull)
[哪里为空](#method-wherenull)
[包裹](#method-wrap)
[邮编](#method-zip)

</div>

> [!WARNING]
> 改变集合的方法（例如`shift`、`pop`、`prepend`等）在`LazyCollection`类上**不**可用。

<a name="lazy-collection-methods"></a>
### 惰性收集方法

除了`Enumerable`契约中定义的方法外，`LazyCollection`类还包含以下方法：

<a name="method-takeUntilTimeout"></a>
#### `takeUntilTimeout()` {.collection-method}

`takeUntilTimeout`方法返回一个新的惰性集合，它将枚举直到指定时间的值。之后，集合将停止枚举：

```php
$lazyCollection = LazyCollection::times(INF)
    ->takeUntilTimeout(now()->plus(minutes: 1));

$lazyCollection->each(function (int $number) {
    dump($number);

    sleep(1);
});

// 1
// 2
// ...
// 58
// 59
```

为了说明此方法的用法，请想象一个使用游标从数据库提交发票的应用程序。您可以定义每 15 分钟运行一次的[计划任务](/docs/{{version}}/scheduling)，并且最多只处理 14 分钟的发票：

```php
use App\Models\Invoice;
use Illuminate\Support\Carbon;

Invoice::pending()->cursor()
    ->takeUntilTimeout(
        Carbon::createFromTimestamp(LARAVEL_START)->add(14, 'minutes')
    )
    ->each(fn (Invoice $invoice) => $invoice->submit());
```

<a name="method-tapEach"></a>
#### `tapEach()` {.collection-method}

虽然`each`方法立即为集合中的每个项目调用给定的回调，但`tapEach`方法仅在项目被逐一从列表中拉出时调用给定的回调：

```php
// Nothing has been dumped so far...
$lazyCollection = LazyCollection::times(INF)->tapEach(function (int $value) {
    dump($value);
});

// Three items are dumped...
$array = $lazyCollection->take(3)->all();

// 1
// 2
// 3
```

<a name="method-throttle"></a>
#### `throttle()` {.collection-method}

`throttle`方法将限制惰性集合，以便每个值在指定的秒数后返回。此方法对于您可能与限制传入请求速率的外部 API 交互的情况特别有用：

```php
use App\Models\User;

User::where('vip', true)
    ->cursor()
    ->throttle(seconds: 1)
    ->each(function (User $user) {
        // Call external API...
    });
```

<a name="method-remember"></a>
#### `remember()` {.collection-method}

`remember`方法返回一个新的惰性集合，它将记住任何已枚举的值，并且不会在后续集合枚举中再次检索它们：

```php
// No query has been executed yet...
$users = User::cursor()->remember();

// The query is executed...
// The first 5 users are hydrated from the database...
$users->take(5)->all();

// First 5 users come from the collection's cache...
// The rest are hydrated from the database...
$users->take(20)->all();
```

<a name="method-with-heartbeat"></a>
#### `withHeartbeat()` {.collection-method}

`withHeartbeat`方法允许您在枚举惰性集合时定期执行回调。这对于需要定期维护任务的长时间运行的操作特别有用，例如扩展锁或发送进度更新：

```php
use Carbon\CarbonInterval;
use Illuminate\Support\Facades\Cache;

$lock = Cache::lock('generate-reports', seconds: 60 * 5);

if ($lock->get()) {
    try {
        Report::where('status', 'pending')
            ->lazy()
            ->withHeartbeat(
                CarbonInterval::minutes(4),
                fn () => $lock->refresh()
            )
            ->each(fn ($report) => $report->process());
    } finally {
        $lock->release();
    }
}
```
