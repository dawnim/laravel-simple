# Eloquent 集合

- [简介](#introduction)
- [可用方法](#available-methods)
- [定制系列](#custom-collections)

<a name="introduction"></a>
## 简介

所有返回多个模型结果的Eloquent方法都将返回`Illuminate\Database\Eloquent\Collection`类的实例，包括通过`get`方法检索或通过关系访问的结果。 Eloquent集合对象扩展了Laravel的[基础集合](/docs/{{version}}/collections)，因此它自然地继承了数十种用于流畅地处理Eloquent模型底层数组的方法。请务必查看Laravel集合文档以了解所有这些有用的方法！

所有集合还充当迭代器，允许您像简单的PHP数组一样循环它们：

```php
use App\Models\User;

$users = User::where('active', 1)->get();

foreach ($users as $user) {
    echo $user->name;
}
```

然而，如前所述，集合比数组强大得多，并且公开了可以使用直观界面链接的各种映射/归约操作。例如，我们可以删除所有不活动的模型，然后收集每个剩余用户的名字：

```php
$names = User::all()->reject(function (User $user) {
    return $user->active === false;
})->map(function (User $user) {
    return $user->name;
});
```

<a name="eloquent-collection-conversion"></a>
#### Eloquent 收藏转换

虽然大多数Eloquent集合方法返回Eloquent集合的新实例，但`collapse`、`flatten`、`flip`、`keys`、`pluck`和`zip`方法返回[基础集合](/docs/{{version}}/collections)实例。同样，如果`map`操作返回一个不包含任何Eloquent模型的集合，它将被转换为基础集合实例。

<a name="available-methods"></a>
## 可用方法

所有Eloquent集合都扩展了基础[Laravel 收藏](/docs/{{version}}/collections#available-methods)对象；因此，它们继承了集合基类提供的所有强大方法。

此外，`Illuminate\Database\Eloquent\Collection`类提供了方法的超集来帮助管理模型集合。大多数方法返回`Illuminate\Database\Eloquent\Collection`个实例；然而，有些方法，如`pluck`，返回一个`Illuminate\Support\Collection`实例。

<style>
    .collection-method-list > p {
        columns: 14.4em 1; -moz-columns: 14.4em 1; -webkit-columns: 14.4em 1;
    }

    .collection-method-list a {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .collection-method code {
        font-size: 14px;
    }

    .collection-method:not(.first-collection-method) {
        margin-top: 50px;
    }
</style>

<div class="collection-method-list" markdown="1">

[追加](#method-append)
[包含](#method-contains)
[差异](#method-diff)
[除了](#method-except)
[找到](#method-find)
[查找或失败](#method-find-or-fail)
[新鲜的](#method-fresh)
[相交](#method-intersect)
[负载](#method-load)
[负载缺失](#method-loadMissing)
[模型键](#method-modelKeys)
[使可见](#method-makeVisible)
[隐藏](#method-makeHidden)
[合并可见](#method-mergeVisible)
[合并隐藏](#method-mergeHidden)
[仅](#method-only)
[分区](#method-partition)
[设置追加](#method-setAppends)
[设置可见](#method-setVisible)
[设置隐藏](#method-setHidden)
[查询](#method-toquery)
[独特的](#method-unique)
[没有附加](#method-withoutAppends)

</div>

<a name="method-append"></a>
#### `append($attributes)` {.collection-method .first-collection-method}

`append`方法可用于指示集合中每个模型的属性应为[附加的](/docs/{{version}}/eloquent-serialization#appending-values-to-json)。此方法接受属性数组或单个属性：

```php
$users->append('team');

$users->append(['team', 'is_admin']);
```

<a name="method-contains"></a>
#### `contains($key, $operator = null, $value = null)` {.collection-method}

`contains`方法可用于确定给定模型实例是否包含在集合中。此方法接受主键或模型实例：

```php
$users->contains(1);

$users->contains(User::find(1));
```

<a name="method-diff"></a>
#### `diff($items)` {.collection-method}

`diff`方法返回给定集合中不存在的所有模型：

```php
use App\Models\User;

$users = $users->diff(User::whereIn('id', [1, 2, 3])->get());
```

<a name="method-except"></a>
#### `except($keys)` {.collection-method}

`except`方法返回所有没有给定主键的模型：

```php
$users = $users->except([1, 2, 3]);
```

<a name="method-find"></a>
#### `find($key)` {.collection-method}

`find`方法返回具有与给定键匹配的主键的模型。如果`$key`是一个模型实例，`find`将尝试返回与主键匹配的模型。如果`$key`是一个键数组，`find`将返回给定数组中具有主键的所有模型：

```php
$users = User::all();

$user = $users->find(1);
```

<a name="method-find-or-fail"></a>
#### `findOrFail($key)` {.collection-method}

`findOrFail`方法返回主键与给定键匹配的模型，如果在集合中找不到匹配的模型，则抛出`Illuminate\Database\Eloquent\ModelNotFoundException`异常：

```php
$users = User::all();

$user = $users->findOrFail(1);
```

<a name="method-fresh"></a>
#### `fresh($with = [])` {.collection-method}

`fresh`方法从数据库中检索集合中每个模型的新实例。此外，任何指定的关系都将被预先加载：

```php
$users = $users->fresh();

$users = $users->fresh('comments');
```

<a name="method-intersect"></a>
#### `intersect($items)` {.collection-method}

`intersect`方法返回给定集合中也存在的所有模型：

```php
use App\Models\User;

$users = $users->intersect(User::whereIn('id', [1, 2, 3])->get());
```

<a name="method-load"></a>
#### `load($relations)` {.collection-method}

`load`方法急切地加载集合中所有模型的给定关系：

```php
$users->load(['comments', 'posts']);

$users->load('comments.author');

$users->load(['comments', 'posts' => fn ($query) => $query->where('active', 1)]);
```

<a name="method-loadMissing"></a>
#### `loadMissing($relations)` {.collection-method}

如果关系尚未加载，`loadMissing`方法会立即加载集合中所有模型的给定关系：

```php
$users->loadMissing(['comments', 'posts']);

$users->loadMissing('comments.author');

$users->loadMissing(['comments', 'posts' => fn ($query) => $query->where('active', 1)]);
```

<a name="method-modelKeys"></a>
#### `modelKeys()` {.collection-method}

`modelKeys`方法返回集合中所有模型的主键：

```php
$users->modelKeys();

// [1, 2, 3, 4, 5]
```

<a name="method-makeVisible"></a>
#### `makeVisible($attributes)` {.collection-method}

通常“隐藏”在集合中每个模型上的`makeVisible`方法[使属性可见](/docs/{{version}}/eloquent-serialization#hiding-attributes-from-json)：

```php
$users = $users->makeVisible(['address', 'phone_number']);
```

<a name="method-makeHidden"></a>
#### `makeHidden($attributes)` {.collection-method}

`makeHidden`方法[隐藏属性](/docs/{{version}}/eloquent-serialization#hiding-attributes-from-json)通常在集合中的每个模型上“可见”：

```php
$users = $users->makeHidden(['address', 'phone_number']);
```

<a name="method-mergeVisible"></a>
#### `mergeVisible($attributes)` {.collection-method}

`mergeVisible`方法[使附加属性可见](/docs/{{version}}/eloquent-serialization#hiding-attributes-from-json)同时保留现有可见属性：

```php
$users = $users->mergeVisible(['middle_name']);
```

<a name="method-mergeHidden"></a>
#### `mergeHidden($attributes)` {.collection-method}

`mergeHidden`方法[隐藏附加属性](/docs/{{version}}/eloquent-serialization#hiding-attributes-from-json)同时保留现有的隐藏属性：

```php
$users = $users->mergeHidden(['last_login_at']);
```

<a name="method-only"></a>
#### `only($keys)` {.collection-method}

`only`方法返回所有具有给定主键的模型：

```php
$users = $users->only([1, 2, 3]);
```

<a name="method-partition"></a>
#### `partition` {.collection-method}

`partition`方法返回`Illuminate\Support\Collection`的实例，其中包含`Illuminate\Database\Eloquent\Collection`个集合实例：

```php
$partition = $users->partition(fn ($user) => $user->age > 18);

dump($partition::class);    // Illuminate\Support\Collection
dump($partition[0]::class); // Illuminate\Database\Eloquent\Collection
dump($partition[1]::class); // Illuminate\Database\Eloquent\Collection
```

<a name="method-setAppends"></a>
#### `setAppends($attributes)` {.collection-method}

`setAppends`方法暂时覆盖集合中每个模型上的所有[附加属性](/docs/{{version}}/eloquent-serialization#appending-values-to-json)：

```php
$users = $users->setAppends(['is_admin']);
```

<a name="method-setVisible"></a>
#### `setVisible($attributes)` {.collection-method}

`setVisible`方法[暂时覆盖](/docs/{{version}}/eloquent-serialization#temporarily-modifying-attribute-visibility)集合中每个模型上的所有可见属性：

```php
$users = $users->setVisible(['id', 'name']);
```

<a name="method-setHidden"></a>
#### `setHidden($attributes)` {.collection-method}

`setHidden`方法[暂时覆盖](/docs/{{version}}/eloquent-serialization#temporarily-modifying-attribute-visibility)集合中每个模型上的所有隐藏属性：

```php
$users = $users->setHidden(['email', 'password', 'remember_token']);
```

<a name="method-toquery"></a>
#### `toQuery()` {.collection-method}

`toQuery`方法返回一个Eloquent查询构建器实例，其中包含对集合模型主键的`whereIn`约束：

```php
use App\Models\User;

$users = User::where('status', 'VIP')->get();

$users->toQuery()->update([
    'status' => 'Administrator',
]);
```

<a name="method-unique"></a>
#### `unique($key = null, $strict = false)` {.collection-method}

`unique`方法返回集合中所有唯一的模型。与集合中的另一个模型具有相同主键的任何模型都将被删除：

```php
$users = $users->unique();
```

<a name="method-withoutAppends"></a>
#### `withoutAppends()` {.collection-method}

`withoutAppends`方法暂时删除集合中每个模型上的所有[附加属性](/docs/{{version}}/eloquent-serialization#appending-values-to-json)：

```php
$users = $users->withoutAppends();
```

<a name="custom-collections"></a>
## 定制系列

如果您想在与给定模型交互时使用自定义`Collection`对象，您可以将`CollectedBy`属性添加到您的模型中：

```php
<?php

namespace App\Models;

use App\Support\UserCollection;
use Illuminate\Database\Eloquent\Attributes\CollectedBy;
use Illuminate\Database\Eloquent\Model;

#[CollectedBy(UserCollection::class)]
class User extends Model
{
    // ...
}
```

或者，您可以在模型上定义`newCollection`方法：

```php
<?php

namespace App\Models;

use App\Support\UserCollection;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Model;

class User extends Model
{
    /**
     * Create a new Eloquent Collection instance.
     *
     * @param  array<int, \Illuminate\Database\Eloquent\Model>  $models
     * @return \Illuminate\Database\Eloquent\Collection<int, \Illuminate\Database\Eloquent\Model>
     */
    public function newCollection(array $models = []): Collection
    {
        $collection = new UserCollection($models);

        if (Model::isAutomaticallyEagerLoadingRelationships()) {
            $collection->withRelationshipAutoloading();
        }

        return $collection;
    }
}
```

一旦您定义了`newCollection`方法或将`CollectedBy`属性添加到模型中，您将在Eloquent通常返回`Illuminate\Database\Eloquent\Collection`实例的任何时间收到自定义集合的实例。

如果您想为应用程序中的每个模型使用自定义集合，则应在由应用程序的所有模型扩展的基本模型类上定义`newCollection`方法。
