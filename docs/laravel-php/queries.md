# 查询构造器

- [简介](#introduction)
- [运行数据库查询](#running-database-queries)
    - [分块结果](#chunking-results)
    - [延迟流式传输结果](#streaming-results-lazily)
    - [聚合值](#aggregates)
- [选择语句](#select-statements)
- [原始表达式](#raw-expressions)
- [加入](#joins)
- [UNION 联合查询](#unions)
- [基本Where子句](#basic-where-clauses)
    - [Where 子句](#where-clauses)
    - [或者Where子句](#or-where-clauses)
    - [凡非子句](#where-not-clauses)
    - [其中 Any / All / None 子句](#where-any-all-none-clauses)
    - [JSONWhere 子句](#json-where-clauses)
    - [附加Where子句](#additional-where-clauses)
    - [逻辑分组](#logical-grouping)
- [高级Where 子句](#advanced-where-clauses)
    - [哪里存在子句](#where-exists-clauses)
    - [子查询Where子句](#subquery-where-clauses)
    - [全文Where 子句](#full-text-where-clauses)
    - [向量相似性子句](#vector-similarity-clauses)
- [排序、分组、限制和偏移](#ordering-grouping-limit-and-offset)
    - [排序](#ordering)
    - [分组](#grouping)
    - [限制和偏移](#limit-and-offset)
- [条件条款](#conditional-clauses)
- [插入语句](#insert-statements)
    - [更新插入](#upserts)
- [更新声明](#update-statements)
    - [更新 JSON 列](#updating-json-columns)
    - [递增和递减](#increment-and-decrement)
- [删除语句](#delete-statements)
- [悲观锁定](#pessimistic-locking)
- [可重用的查询组件](#reusable-query-components)
- [调试](#debugging)

<a name="introduction"></a>
## 简介

Laravel的数据库查询构建器提供了一个方便、链式界面来创建和运行数据库查询。它可用于在您的应用程序中执行大多数数据库操作，并且与Laravel支持的所有数据库系统完美配合。

Laravel查询生成器使用 PDO 参数绑定来保护您的应用程序免受 SQL 注入攻击。无需清理或清理作为查询绑定传递给查询构建器的字符串。

> [!WARNING]
> PDO 不支持绑定列名。因此，您绝不应该允许用户输入来指定查询引用的列名称，包括“排序依据”列。

<a name="running-database-queries"></a>
## 运行数据库查询

<a name="retrieving-all-rows-from-a-table"></a>
#### 从表中检索所有行

您可以使用`DB`门面提供的`table`方法来开始查询。 `table`方法返回给定表的流畅查询构建器实例，允许您将更多约束链接到查询上，然后最终使用`get`方法检索查询结果：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\DB;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show a list of all of the application's users.
     */
    public function index(): View
    {
        $users = DB::table('users')->get();

        return view('user.index', ['users' => $users]);
    }
}
```

`get`方法返回一个包含查询结果的`Illuminate\Support\Collection`实例，其中每个结果都是PHP `stdClass`对象的实例。您可以通过将列作为对象的属性访问来访问每个列的值：

```php
use Illuminate\Support\Facades\DB;

$users = DB::table('users')->get();

foreach ($users as $user) {
    echo $user->name;
}
```

> [!NOTE]
> Laravel集合提供了多种极其强大的方法来映射和减少数据。有关Laravel系列的更多信息，请查看[收集文档](/docs/{{version}}/collections)。

<a name="retrieving-a-single-row-column-from-a-table"></a>
#### 从表中检索单行/列

如果您只需要从数据库表中检索一行，您可以使用`DB`门面的`first`方法。该方法将返回单个`stdClass`对象：

```php
$user = DB::table('users')->where('name', 'John')->first();

return $user->email;
```

如果您想从数据库表中检索单行，但如果没有找到匹配的行则抛出`Illuminate\Database\RecordNotFoundException`，您可以使用`firstOrFail`方法。如果`RecordNotFoundException`没有被捕获，则会自动向客户端发送404 HTTP响应：

```php
$user = DB::table('users')->where('name', 'John')->firstOrFail();
```

如果不需要整行，可以使用`value`方法从记录中提取单个值。该方法将直接返回列的值：

```php
$email = DB::table('users')->where('name', 'John')->value('email');
```

仅当恰好有一行与查询匹配时，`soleValue`方法才会检索列的值。如果没有找到匹配的行，则会抛出`Illuminate\Database\RecordsNotFoundException`。如果超过一行匹配，则会抛出`Illuminate\Database\MultipleRecordsFoundException`：

```php
$email = DB::table('users')->where('name', 'John')->soleValue('email');
```

要通过`id`列值检索单行，请使用`find`方法：

```php
$user = DB::table('users')->find(3);
```

<a name="retrieving-a-list-of-column-values"></a>
#### 检索列值列表

如果您想检索包含单列值的`Illuminate\Support\Collection`实例，您可以使用`pluck`方法。在此示例中，我们将检索用户标题的集合：

```php
use Illuminate\Support\Facades\DB;

$titles = DB::table('users')->pluck('title');

foreach ($titles as $title) {
    echo $title;
}
```

您可以通过向`pluck`方法提供第二个参数来指定结果集合应用作其键的列：

```php
$titles = DB::table('users')->pluck('title', 'name');

foreach ($titles as $name => $title) {
    echo $title;
}
```

<a name="chunking-results"></a>
### 分块结果

如果需要处理数千条数据库记录，请考虑使用`DB`门面提供的`chunk`方法。该方法一次检索一小块结果，并将每个结果块送入闭包进行处理。例如，让我们一次以 100 条记录为一组检索整个`users`表：

```php
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\DB;

DB::table('users')->orderBy('id')->chunk(100, function (Collection $users) {
    foreach ($users as $user) {
        // ...
    }
});
```

您可以通过从闭包中返回`false`来停止处理更多块：

```php
DB::table('users')->orderBy('id')->chunk(100, function (Collection $users) {
    // Process the records...

    return false;
});
```

如果您在对结果进行分块时更新数据库记录，则分块结果可能会以意想不到的方式发生变化。如果您打算在分块时更新检索到的记录，最好使用`chunkById`方法。此方法将根据记录的主键自动对结果进行分页：

```php
DB::table('users')->where('active', false)
    ->chunkById(100, function (Collection $users) {
        foreach ($users as $user) {
            DB::table('users')
                ->where('id', $user->id)
                ->update(['active' => true]);
        }
    });
```

由于`chunkById`和`lazyById`方法将它们自己的“where”条件添加到正在执行的查询中，因此您通常应该在闭包中[逻辑分组](#logical-grouping)您自己的条件：

```php
DB::table('users')->where(function ($query) {
    $query->where('credits', 1)->orWhere('credits', 2);
})->chunkById(100, function (Collection $users) {
    foreach ($users as $user) {
        DB::table('users')
            ->where('id', $user->id)
            ->update(['credits' => 3]);
    }
});
```

> [!WARNING]
> 当更新或删除块回调内的记录时，对主键或外键的任何更改都可能影响块查询。这可能会导致记录不包含在分块结果中。

<a name="streaming-results-lazily"></a>
### 延迟流式传输结果

`lazy`方法的工作原理与[块法](#chunking-results)类似，它以块的形式执行查询。然而，`lazy()`方法不是将每个块传递给回调，而是返回一个[惰性收集](/docs/{{version}}/collections#lazy-collections)，它允许您将结果作为单个流进行交互：

```php
use Illuminate\Support\Facades\DB;

DB::table('users')->orderBy('id')->lazy()->each(function (object $user) {
    // ...
});
```

再次强调，如果您计划在迭代时更新检索到的记录，最好使用`lazyById`或`lazyByIdDesc`方法。这些方法将根据记录的主键自动对结果进行分页：

```php
DB::table('users')->where('active', false)
    ->lazyById()->each(function (object $user) {
        DB::table('users')
            ->where('id', $user->id)
            ->update(['active' => true]);
    });
```

> [!WARNING]
> 在迭代记录的同时更新或删除记录时，对主键或外键的任何更改都可能影响块查询。这可能会导致记录不包含在结果中。

<a name="aggregates"></a>
### 聚合值

查询生成器还提供了多种检索聚合值的方法，例如`count`、`max`、`min`、`avg`和`sum`。您可以在构建查询后调用以下任何方法：

```php
use Illuminate\Support\Facades\DB;

$users = DB::table('users')->count();

$price = DB::table('orders')->max('price');
```

当然，您可以将这些方法与其他子句结合起来，以微调合计值的计算方式：

```php
$price = DB::table('orders')
    ->where('finalized', 1)
    ->avg('price');
```

<a name="determining-if-records-exist"></a>
#### 确定记录是否存在

您可以使用`exists`和`doesntExist`方法，而不是使用`count`方法来确定是否存在与查询约束匹配的记录：

```php
if (DB::table('orders')->where('finalized', 1)->exists()) {
    // ...
}

if (DB::table('orders')->where('finalized', 1)->doesntExist()) {
    // ...
}
```

<a name="select-statements"></a>
## 选择语句

<a name="specifying-a-select-clause"></a>
#### 指定 Select 子句

您可能并不总是想从数据库表中选择所有列。使用`select`方法，可以为查询指定自定义的“select”子句：

```php
use Illuminate\Support\Facades\DB;

$users = DB::table('users')
    ->select('name', 'email as user_email')
    ->get();
```

`distinct`方法允许您强制查询返回不同的结果：

```php
$users = DB::table('users')->distinct()->get();
```

如果您已经有一个查询构建器实例，并且希望在其现有的 select 子句中添加一列，您可以使用`addSelect`方法：

```php
$query = DB::table('users')->select('name');

$users = $query->addSelect('age')->get();
```

<a name="raw-expressions"></a>
## 原始表达式

有时您可能需要在查询中插入任意字符串。要创建原始字符串表达式，可以使用`DB`门面提供的`raw`方法：

```php
$users = DB::table('users')
    ->select(DB::raw('count(*) as user_count, status'))
    ->where('status', '<>', 1)
    ->groupBy('status')
    ->get();
```

> [!WARNING]
> 原始语句将作为字符串注入到查询中，因此您应该非常小心，避免创建 SQL 注入漏洞。

<a name="raw-methods"></a>
### 原始方法

除了使用`DB::raw`方法之外，您还可以使用以下方法将原始表达式插入查询的各个部分。 **请记住，Laravel不能保证任何使用原始表达式的查询都不会受到 SQL 注入漏洞的影响。**

<a name="selectraw"></a>
#### `selectRaw`

可用`selectRaw`方法代替`addSelect(DB::raw(/* ... */))`。此方法接受可选的绑定数组作为其第二个参数：

```php
$orders = DB::table('orders')
    ->selectRaw('price * ? as price_with_tax', [1.0825])
    ->get();
```

<a name="whereraw-orwhereraw"></a>
#### `whereRaw / orWhereRaw`

`whereRaw`和`orWhereRaw`方法可用于将原始“where”子句注入查询中。这些方法接受可选的绑定数组作为第二个参数：

```php
$orders = DB::table('orders')
    ->whereRaw('price > IF(state = "TX", ?, 100)', [200])
    ->get();
```

<a name="havingraw-orhavingraw"></a>
#### `havingRaw / orHavingRaw`

`havingRaw`和`orHavingRaw`方法可用于提供原始字符串作为“having”子句的值。这些方法接受可选的绑定数组作为第二个参数：

```php
$orders = DB::table('orders')
    ->select('department', DB::raw('SUM(price) as total_sales'))
    ->groupBy('department')
    ->havingRaw('SUM(price) > ?', [2500])
    ->get();
```

<a name="orderbyraw"></a>
#### `orderByRaw`

`orderByRaw`方法可用于提供原始字符串作为“order by”子句的值：

```php
$orders = DB::table('orders')
    ->orderByRaw('updated_at - created_at DESC')
    ->get();
```

<a name="groupbyraw"></a>
#### `groupByRaw`

`groupByRaw`方法可用于提供原始字符串作为`group by`子句的值：

```php
$orders = DB::table('orders')
    ->select('city', 'state')
    ->groupByRaw('city, state')
    ->get();
```

<a name="joins"></a>
## 加入

<a name="inner-join-clause"></a>
#### 内连接子句

查询生成器还可以用于向查询添加连接子句。要执行基本的“内连接”，您可以在查询构建器实例上使用`join`方法。传递给`join`方法的第一个参数是需要连接的表的名称，其余参数指定连接的列约束。您甚至可以在单个查询中连接多个表：

```php
use Illuminate\Support\Facades\DB;

$users = DB::table('users')
    ->join('contacts', 'users.id', '=', 'contacts.user_id')
    ->join('orders', 'users.id', '=', 'orders.user_id')
    ->select('users.*', 'contacts.phone', 'orders.price')
    ->get();
```

<a name="left-join-right-join-clause"></a>
#### 左连接/右连接子句

如果您想执行“左连接”或“右连接”而不是“内连接”，请使用`leftJoin`或`rightJoin`方法。这些方法与`join`方法具有相同的签名：

```php
$users = DB::table('users')
    ->leftJoin('posts', 'users.id', '=', 'posts.user_id')
    ->get();

$users = DB::table('users')
    ->rightJoin('posts', 'users.id', '=', 'posts.user_id')
    ->get();
```

<a name="cross-join-clause"></a>
#### 交叉连接子句

您可以使用`crossJoin`方法进行“交叉连接”。交叉联接在第一个表和联接表之间生成笛卡尔积：

```php
$sizes = DB::table('sizes')
    ->crossJoin('colors')
    ->get();
```

<a name="advanced-join-clauses"></a>
#### 高级连接条款

您还可以指定更高级的连接子句。首先，将一个闭包作为第二个参数传递给`join`方法。闭包将接收一个`Illuminate\Database\Query\JoinClause`实例，它允许您指定“join”子句的约束：

```php
DB::table('users')
    ->join('contacts', function (JoinClause $join) {
        $join->on('users.id', '=', 'contacts.user_id')->orOn(/* ... */);
    })
    ->get();
```

如果您想在连接中使用“where”子句，您可以使用`JoinClause`实例提供的`where`和`orWhere`方法。这些方法不是比较两列，而是将列与值进行比较：

```php
DB::table('users')
    ->join('contacts', function (JoinClause $join) {
        $join->on('users.id', '=', 'contacts.user_id')
            ->where('contacts.user_id', '>', 5);
    })
    ->get();
```

<a name="subquery-joins"></a>
#### 子查询连接

您可以使用`joinSub`、`leftJoinSub`和`rightJoinSub`方法将查询连接到子查询。这些方法中的每一个都接收三个参数：子查询、其表别名以及定义相关列的闭包。在此示例中，我们将检索用户集合，其中每个用户记录还包含该用户最近发布的博客文章的`created_at`时间戳：

```php
$latestPosts = DB::table('posts')
    ->select('user_id', DB::raw('MAX(created_at) as last_post_created_at'))
    ->where('is_published', true)
    ->groupBy('user_id');

$users = DB::table('users')
    ->joinSub($latestPosts, 'latest_posts', function (JoinClause $join) {
        $join->on('users.id', '=', 'latest_posts.user_id');
    })->get();
```

<a name="lateral-joins"></a>
#### 横向连接

> [!WARNING]
> 目前，PostgreSQL、MySQL >= 8.0.14 和 SQL Server 支持横向联接。

您可以使用`joinLateral`和`leftJoinLateral`方法与子查询执行“横向连接”。这些方法中的每一个都接收两个参数：子查询及其表别名。连接条件应在给定子查询的`where`子句中指定。横向联接针对每一行进行评估，并且可以引用子查询外部的列。

在此示例中，我们将检索用户集合以及用户最近的三篇博客文章。每个用户最多可以在结果集中生成三行：一行代表他们最近的博客文章。连接条件由子查询中的`whereColumn`子句指定，引用当前用户行：

```php
$latestPosts = DB::table('posts')
    ->select('id as post_id', 'title as post_title', 'created_at as post_created_at')
    ->whereColumn('user_id', 'users.id')
    ->orderBy('created_at', 'desc')
    ->limit(3);

$users = DB::table('users')
    ->joinLateral($latestPosts, 'latest_posts')
    ->get();
```

<a name="unions"></a>
## UNION 联合查询

查询生成器还提供了一种将两个或多个查询“联合”在一起的便捷方法。例如，您可以创建一个初始查询并使用`union`方法将其与更多查询联合起来：

```php
use Illuminate\Support\Facades\DB;

$usersWithoutFirstName = DB::table('users')
    ->whereNull('first_name');

$users = DB::table('users')
    ->whereNull('last_name')
    ->union($usersWithoutFirstName)
    ->get();
```

除了`union`方法之外，查询生成器还提供`unionAll`方法。使用`unionAll`方法组合的查询不会删除其重复结果。 `unionAll`方法与`union`方法具有相同的方法签名。

<a name="basic-where-clauses"></a>
## 基本Where子句

<a name="where-clauses"></a>
### Where 子句

您可以使用查询构建器的`where`方法将“where”子句添加到查询中。对`where`方法最基本的调用需要三个参数。第一个参数是列的名称。第二个参数是一个运算符，它可以是数据库支持的任何运算符。第三个参数是要与列值进行比较的值。

例如，以下查询检索`votes`列的值等于`100`且`age`列的值大于`35`的用户：

```php
$users = DB::table('users')
    ->where('votes', '=', 100)
    ->where('age', '>', 35)
    ->get();
```

为了方便起见，如果您想验证某列对于给定值是否为`=`，您可以将该值作为第二个参数传递给`where`方法。 Laravel假设您想使用`=`运算符：

```php
$users = DB::table('users')->where('votes', 100)->get();
```

您还可以为`where`方法提供一个关联数组来快速查询多列：

```php
$users = DB::table('users')->where([
    'first_name' => 'Jane',
    'last_name' => 'Doe',
])->get();
```

如前所述，您可以使用数据库系统支持的任何运算符：

```php
$users = DB::table('users')
    ->where('votes', '>=', 100)
    ->get();

$users = DB::table('users')
    ->where('votes', '<>', 100)
    ->get();

$users = DB::table('users')
    ->where('name', 'like', 'T%')
    ->get();
```

您还可以将一组条件传递给`where`函数。数组的每个元素应该是一个包含通常传递给`where`方法的三个参数的数组：

```php
$users = DB::table('users')->where([
    ['status', '=', '1'],
    ['subscribed', '<>', '1'],
])->get();
```

> [!WARNING]
> PDO 不支持绑定列名。因此，您绝不应该允许用户输入来指定查询引用的列名称，包括“排序依据”列。

> [!WARNING]
> MySQL 和 MariaDB 在字符串-数字比较中自动将字符串类型转换为整数。在此过程中，非数字字符串被转换为`0`，这可能会导致意外的结果。例如，如果您的表有一个值为`aaa`的`secret`列，并且您运行`User::where('secret', 0)`，则将返回该行。为了避免这种情况，请确保在查询中使用所有值之前将其类型转换为适当的类型。

<a name="or-where-clauses"></a>
### 或者Where子句

当对查询构建器的`where`方法的调用链接在一起时，“where”子句将使用`and`运算符连接在一起。但是，您可以使用`orWhere`方法通过`or`运算符将子句连接到查询。 `orWhere`方法接受与`where`方法相同的参数：

```php
$users = DB::table('users')
    ->where('votes', '>', 100)
    ->orWhere('name', 'John')
    ->get();
```

如果需要将“或”条件分组在括号内，可以将闭包作为第一个参数传递给`orWhere`方法：

```php
use Illuminate\Database\Query\Builder;

$users = DB::table('users')
    ->where('votes', '>', 100)
    ->orWhere(function (Builder $query) {
        $query->where('name', 'Abigail')
            ->where('votes', '>', 50);
        })
    ->get();
```

上面的示例将生成以下 SQL：

```sql
select * from users where votes > 100 or (name = 'Abigail' and votes > 50)
```

> [!WARNING]
> 您应该始终对`orWhere`个调用进行分组，以避免应用全局作用域时出现意外行为。

<a name="where-not-clauses"></a>
### 凡非子句

`whereNot`和`orWhereNot`方法可用于否定给定的一组查询约束。例如，以下查询排除正在清仓或价格低于 10 的产品：

```php
$products = DB::table('products')
    ->whereNot(function (Builder $query) {
        $query->where('clearance', true)
            ->orWhere('price', '<', 10);
        })
    ->get();
```

<a name="where-any-all-none-clauses"></a>
### 其中 Any / All / None 子句

有时您可能需要对多个列应用相同的查询约束。例如，您可能想要检索给定列表中任何列为给定值`LIKE`的所有记录。您可以使用`whereAny`方法来完成此操作：

```php
$users = DB::table('users')
    ->where('active', true)
    ->whereAny([
        'name',
        'email',
        'phone',
    ], 'like', 'Example%')
    ->get();
```

上面的查询将产生以下 SQL：

```sql
SELECT *
FROM users
WHERE active = true AND (
    name LIKE 'Example%' OR
    email LIKE 'Example%' OR
    phone LIKE 'Example%'
)
```

类似地，`whereAll`方法可用于检索所有给定列都匹配给定约束的记录：

```php
$posts = DB::table('posts')
    ->where('published', true)
    ->whereAll([
        'title',
        'content',
    ], 'like', '%Laravel%')
    ->get();
```

上面的查询将产生以下 SQL：

```sql
SELECT *
FROM posts
WHERE published = true AND (
    title LIKE '%Laravel%' AND
    content LIKE '%Laravel%'
)
```

`whereNone`方法可用于检索没有给定列与给定约束匹配的记录：

```php
$albums = DB::table('albums')
    ->where('published', true)
    ->whereNone([
        'title',
        'lyrics',
        'tags',
    ], 'like', '%explicit%')
    ->get();
```

上面的查询将产生以下 SQL：

```sql
SELECT *
FROM albums
WHERE published = true AND NOT (
    title LIKE '%explicit%' OR
    lyrics LIKE '%explicit%' OR
    tags LIKE '%explicit%'
)
```

<a name="json-where-clauses"></a>
### JSONWhere 子句

Laravel还支持在支持JSON列类型的数据库上查询JSON列类型。目前，这包括 MariaDB 10.3+、MySQL 8.0+、PostgreSQL 12.0+、SQL Server 2017+ 和 SQLite 3.39.0+。要查询 JSON 列，请使用`->`运算符：

```php
$users = DB::table('users')
    ->where('preferences->dining->meal', 'salad')
    ->get();

$users = DB::table('users')
    ->whereIn('preferences->dining->meal', ['pasta', 'salad', 'sandwiches'])
    ->get();
```

您可以使用`whereJsonContains`和`whereJsonDoesntContain`方法来查询JSON数组：

```php
$users = DB::table('users')
    ->whereJsonContains('options->languages', 'en')
    ->get();

$users = DB::table('users')
    ->whereJsonDoesntContain('options->languages', 'en')
    ->get();
```

如果您的应用程序使用 MariaDB、MySQL 或 PostgreSQL 数据库，您可以将值数组传递给`whereJsonContains`和`whereJsonDoesntContain`方法：

```php
$users = DB::table('users')
    ->whereJsonContains('options->languages', ['en', 'de'])
    ->get();

$users = DB::table('users')
    ->whereJsonDoesntContain('options->languages', ['en', 'de'])
    ->get();
```

另外，您还可以使用`whereJsonContainsKey`或`whereJsonDoesntContainKey`方法来检索包含或不包含JSON key的结果：

```php
$users = DB::table('users')
    ->whereJsonContainsKey('preferences->dietary_requirements')
    ->get();

$users = DB::table('users')
    ->whereJsonDoesntContainKey('preferences->dietary_requirements')
    ->get();
```

最后，你可以使用`whereJsonLength`方法按长度查询JSON数组：

```php
$users = DB::table('users')
    ->whereJsonLength('options->languages', 0)
    ->get();

$users = DB::table('users')
    ->whereJsonLength('options->languages', '>', 1)
    ->get();
```

<a name="additional-where-clauses"></a>
### 附加Where子句

**whereLike / orWhereLike / whereNotLike / orWhereNotLike**

`whereLike`方法允许您将“LIKE”子句添加到查询中以进行模式匹配。这些方法提供了一种与数据库无关的执行字符串匹配查询的方法，并且能够切换区分大小写。默认情况下，字符串匹配不区分大小写：

```php
$users = DB::table('users')
    ->whereLike('name', '%John%')
    ->get();
```

您可以通过`caseSensitive`参数启用区分大小写的搜索：

```php
$users = DB::table('users')
    ->whereLike('name', '%John%', caseSensitive: true)
    ->get();
```

`orWhereLike`方法允许您添加带有 LIKE 条件的“or”子句：

```php
$users = DB::table('users')
    ->where('votes', '>', 100)
    ->orWhereLike('name', '%John%')
    ->get();
```

`whereNotLike`方法允许您在查询中添加“NOT LIKE”子句：

```php
$users = DB::table('users')
    ->whereNotLike('name', '%John%')
    ->get();
```

同样，您可以使用`orWhereNotLike`添加带有 NOT LIKE 条件的“or”子句：

```php
$users = DB::table('users')
    ->where('votes', '>', 100)
    ->orWhereNotLike('name', '%John%')
    ->get();
```

> [!WARNING]
> SQL Server 目前不支持`whereLike`区分大小写的搜索选项。

**whereIn / whereNotIn / orWhereIn / orWhereNotIn**

`whereIn`方法验证给定列的值是否包含在给定数组中：

```php
$users = DB::table('users')
    ->whereIn('id', [1, 2, 3])
    ->get();
```

`whereNotIn`方法验证给定列的值是否不包含在给定数组中：

```php
$users = DB::table('users')
    ->whereNotIn('id', [1, 2, 3])
    ->get();
```

您还可以提供一个查询对象作为`whereIn`方法的第二个参数：

```php
$activeUsers = DB::table('users')->select('id')->where('is_active', 1);

$comments = DB::table('comments')
    ->whereIn('user_id', $activeUsers)
    ->get();
```

上面的示例将生成以下 SQL：

```sql
select * from comments where user_id in (
    select id
    from users
    where is_active = 1
)
```

> [!NOTE]
> 如果您要向查询中添加大量整数绑定，可以使用`whereIntegerInRaw`或`whereIntegerNotInRaw`方法来大大减少内存使用量。

**whereBetween / orWhereBetween**

`whereBetween`方法验证列的值是否在两个值之间：

```php
$users = DB::table('users')
    ->whereBetween('votes', [1, 100])
    ->get();
```

**whereNotBetween / orWhereNotBetween**

`whereNotBetween`方法验证列的值是否位于两个值之外：

```php
$users = DB::table('users')
    ->whereNotBetween('votes', [1, 100])
    ->get();
```

**whereBetweenColumns / whereNotBetweenColumns / orWhereBetweenColumns / orWhereNotBetweenColumns**

`whereBetweenColumns`方法验证某列的值是否在同一表行中两列的两个值之间：

```php
$patients = DB::table('patients')
    ->whereBetweenColumns('weight', ['minimum_allowed_weight', 'maximum_allowed_weight'])
    ->get();
```

`whereNotBetweenColumns`方法验证某列的值是否位于同一表行中两列的两个值之外：

```php
$patients = DB::table('patients')
    ->whereNotBetweenColumns('weight', ['minimum_allowed_weight', 'maximum_allowed_weight'])
    ->get();
```

**whereValueBetween / whereValueNotBetween / orWhereValueBetween / orWhereValueNotBetween**

`whereValueBetween`方法验证给定值是否位于同一表行中相同类型的两列的值之间：

```php
$products = DB::table('products')
    ->whereValueBetween(100, ['min_price', 'max_price'])
    ->get();
```

`whereValueNotBetween`方法验证某个值是否位于同一表行中两列的值之外：

```php
$products = DB::table('products')
    ->whereValueNotBetween(100, ['min_price', 'max_price'])
    ->get();
```

**whereNull / whereNotNull / orWhereNull / orWhereNotNull **

`whereNull`方法验证给定列的值为`NULL`：

```php
$users = DB::table('users')
    ->whereNull('updated_at')
    ->get();
```

`whereNotNull`方法验证该列的值不是`NULL`：

```php
$users = DB::table('users')
    ->whereNotNull('updated_at')
    ->get();
```

**whereNullSafeEquals / orWhereNullSafeEquals**

`whereNullSafeEquals`和`orWhereNullSafeEquals`方法可用于将列的值与给定值进行比较，同时将两个`NULL`值视为相等：

```php
$lastLoginIp = $request->input('last_login_ip');

$users = DB::table('users')
    ->whereNullSafeEquals('last_login_ip', $lastLoginIp)
    ->get();
```

**哪里日期/哪里月/哪里日/哪里年/哪里时间**

`whereDate`方法可用于将列的值与日期进行比较：

```php
$users = DB::table('users')
    ->whereDate('created_at', '2016-12-31')
    ->get();
```

`whereMonth`方法可用于将列的值与特定月份进行比较：

```php
$users = DB::table('users')
    ->whereMonth('created_at', '12')
    ->get();
```

`whereDay`方法可用于将列的值与该月的特定日期进行比较：

```php
$users = DB::table('users')
    ->whereDay('created_at', '31')
    ->get();
```

`whereYear`方法可用于将列的值与特定年份进行比较：

```php
$users = DB::table('users')
    ->whereYear('created_at', '2016')
    ->get();
```

`whereTime`方法可用于将列的值与特定时间进行比较：

```php
$users = DB::table('users')
    ->whereTime('created_at', '=', '11:20:45')
    ->get();
```

**过去的地方/未来的地方/今天的地方/今天之前的地方/今天之后的地方**

`wherePast`和`whereFuture`方法可用于确定列的值是过去还是将来：

```php
$invoices = DB::table('invoices')
    ->wherePast('due_at')
    ->get();

$invoices = DB::table('invoices')
    ->whereFuture('due_at')
    ->get();
```

`whereNowOrPast`和`whereNowOrFuture`方法可用于确定列的值是过去还是将来，包括当前日期和时间：

```php
$invoices = DB::table('invoices')
    ->whereNowOrPast('due_at')
    ->get();

$invoices = DB::table('invoices')
    ->whereNowOrFuture('due_at')
    ->get();
```

`whereToday`、`whereBeforeToday`和`whereAfterToday`方法可分别用于确定列的值是今天、今天之前还是今天之后：

```php
$invoices = DB::table('invoices')
    ->whereToday('due_at')
    ->get();

$invoices = DB::table('invoices')
    ->whereBeforeToday('due_at')
    ->get();

$invoices = DB::table('invoices')
    ->whereAfterToday('due_at')
    ->get();
```

同样，`whereTodayOrBefore`和`whereTodayOrAfter`方法可用于确定列的值是在今天之前还是在今天之后，包括今天的日期：

```php
$invoices = DB::table('invoices')
    ->whereTodayOrBefore('due_at')
    ->get();

$invoices = DB::table('invoices')
    ->whereTodayOrAfter('due_at')
    ->get();
```

**whereColumn / 或WhereColumn**

`whereColumn`方法可以用来验证两列是否相等：

```php
$users = DB::table('users')
    ->whereColumn('first_name', 'last_name')
    ->get();
```

您还可以将比较运算符传递给`whereColumn`方法：

```php
$users = DB::table('users')
    ->whereColumn('updated_at', '>', 'created_at')
    ->get();
```

您还可以将列比较数组传递给`whereColumn`方法。这些条件将使用`and`运算符连接起来：

```php
$users = DB::table('users')
    ->whereColumn([
        ['first_name', '=', 'last_name'],
        ['updated_at', '>', 'created_at'],
    ])->get();
```

<a name="logical-grouping"></a>
### 逻辑分组

有时，您可能需要将多个“where”子句分组在括号内，以实现查询所需的逻辑分组。事实上，您通常应该始终将对`orWhere`方法的调用分组在括号中，以避免意外的查询行为。为此，您可以将闭包传递给`where`方法：

```php
$users = DB::table('users')
    ->where('name', '=', 'John')
    ->where(function (Builder $query) {
        $query->where('votes', '>', 100)
            ->orWhere('title', '=', 'Admin');
    })
    ->get();
```

正如您所看到的，将闭包传递给`where`方法会指示查询构建器开始约束组。闭包将接收一个查询构建器实例，您可以使用该实例来设置应包含在括号组中的约束。上面的示例将生成以下 SQL：

```sql
select * from users where name = 'John' and (votes > 100 or title = 'Admin')
```

> [!WARNING]
> 您应该始终对`orWhere`个调用进行分组，以避免应用全局作用域时出现意外行为。

<a name="advanced-where-clauses"></a>
## 高级Where 子句

<a name="where-exists-clauses"></a>
### 哪里存在子句

`whereExists`方法允许您编写“whereexists”SQL 子句。 `whereExists`方法接受一个闭包，该闭包将接收一个查询构建器实例，允许您定义应放置在“exists”子句内的查询：

```php
$users = DB::table('users')
    ->whereExists(function (Builder $query) {
        $query->select(DB::raw(1))
            ->from('orders')
            ->whereColumn('orders.user_id', 'users.id');
    })
    ->get();
```

或者，您可以向`whereExists`方法提供查询对象而不是闭包：

```php
$orders = DB::table('orders')
    ->select(DB::raw(1))
    ->whereColumn('orders.user_id', 'users.id');

$users = DB::table('users')
    ->whereExists($orders)
    ->get();
```

上面的两个示例都会生成以下 SQL：

```sql
select * from users
where exists (
    select 1
    from orders
    where orders.user_id = users.id
)
```

<a name="subquery-where-clauses"></a>
### 子查询Where子句

有时您可能需要构造一个“where”子句来将子查询的结果与给定值进行比较。您可以通过向`where`方法传递一个闭包和一个值来完成此操作。例如，以下查询将检索最近拥有给定类型“成员资格”的所有用户；

```php
use App\Models\User;
use Illuminate\Database\Query\Builder;

$users = User::where(function (Builder $query) {
    $query->select('type')
        ->from('membership')
        ->whereColumn('membership.user_id', 'users.id')
        ->orderByDesc('membership.start_date')
        ->limit(1);
}, 'Pro')->get();
```

或者，您可能需要构造一个“where”子句来将列与子查询的结果进行比较。您可以通过将列、运算符和闭包传递给`where`方法来实现此目的。例如，以下查询将检索金额低于平均水平的所有收入记录；

```php
use App\Models\Income;
use Illuminate\Database\Query\Builder;

$incomes = Income::where('amount', '<', function (Builder $query) {
    $query->selectRaw('avg(i.amount)')->from('incomes as i');
})->get();
```

<a name="full-text-where-clauses"></a>
### 全文Where 子句

> [!WARNING]
> MariaDB、MySQL 和 PostgreSQL 目前支持全文 where 子句。

`whereFullText`和`orWhereFullText`方法可用于将全文“where”子句添加到具有[全文索引](/docs/{{version}}/migrations#available-index-types)的列的查询中。这些方法将通过Laravel转化为适合底层数据库系统的SQL。例如，对于使用 MariaDB 或 MySQL 的应用程序，将会生成`MATCH AGAINST`子句：

```php
$users = DB::table('users')
    ->whereFullText('bio', 'web developer')
    ->get();
```

<a name="vector-similarity-clauses"></a>
### 向量相似性子句

> [!NOTE]
> 目前，使用`pgvector`扩展的 PostgreSQL 连接和 MariaDB 11.7 或更高版本支持向量相似性子句。有关定义向量列和索引的信息，请参阅[迁移文档](/docs/{{version}}/migrations#available-column-types)。

`whereVectorSimilarTo`方法通过与给定向量的余弦相似度来过滤结果，并根据相关性对结果进行排序。 `minSimilarity`阈值应为`0.0`和`1.0`之间的值，其中`1.0`相同：

```php
$documents = DB::table('documents')
    ->whereVectorSimilarTo('embedding', $queryEmbedding, minSimilarity: 0.4)
    ->limit(10)
    ->get();
```

当给定一个普通字符串作为向量参数时，Laravel将使用[Laravel 人工智能SDK](/docs/{{version}}/ai-sdk#embeddings)自动为其生成嵌入：

```php
$documents = DB::table('documents')
    ->whereVectorSimilarTo('embedding', 'Best wineries in Napa Valley')
    ->limit(10)
    ->get();
```

默认情况下，`whereVectorSimilarTo`也按距离对结果进行排序（最相似的在前）。您可以通过传递`false`作为`order`参数来禁用此排序：

```php
$documents = DB::table('documents')
    ->whereVectorSimilarTo('embedding', $queryEmbedding, minSimilarity: 0.4, order: false)
    ->orderBy('created_at', 'desc')
    ->limit(10)
    ->get();
```

如果需要更多的控制，可以单独使用`selectVectorDistance`、`whereVectorDistanceLessThan`、`orderByVectorDistance`方法：

```php
$documents = DB::table('documents')
    ->select('*')
    ->selectVectorDistance('embedding', $queryEmbedding, as: 'distance')
    ->whereVectorDistanceLessThan('embedding', $queryEmbedding, maxDistance: 0.3)
    ->orderByVectorDistance('embedding', $queryEmbedding)
    ->limit(10)
    ->get();
```

使用 PostgreSQL 时，必须先加载`pgvector`扩展，然后才能创建`vector`列：

```php
Schema::ensureVectorExtensionExists();
```

<a name="ordering-grouping-limit-and-offset"></a>
## 排序、分组、限制和偏移

<a name="ordering"></a>
### 排序

<a name="orderby"></a>
#### `orderBy`方法

`orderBy`方法允许您按给定列对查询结果进行排序。 `orderBy`方法接受的第一个参数应该是您希望排序的列，而第二个参数决定排序的方向，可以是`asc`或`desc`：

```php
$users = DB::table('users')
    ->orderBy('name', 'desc')
    ->get();
```

要按多列排序，您可以根据需要多次调用`orderBy`：

```php
$users = DB::table('users')
    ->orderBy('name', 'desc')
    ->orderBy('email', 'asc')
    ->get();
```

排序方向是可选的，默认为升序。如果要降序排序，可以为`orderBy`方法指定第二个参数，或者直接使用`orderByDesc`：

```php
$users = DB::table('users')
    ->orderByDesc('verified_at')
    ->get();
```

最后，使用`->`运算符，可以按 JSON 列中的值对结果进行排序：

```php
$corporations = DB::table('corporations')
    ->where('country', 'US')
    ->orderBy('location->state')
    ->get();
```

<a name="latest-oldest"></a>
#### `latest`和`oldest`方法

`latest`和`oldest`方法可以让您轻松地按日期对结果进行排序。默认情况下，结果将按表的`created_at`列排序。或者，您可以传递您希望排序的列名称：

```php
$user = DB::table('users')
    ->latest()
    ->first();
```

<a name="sequence-ordering"></a>
#### 顺序排序

`inOrderOf`方法允许您使用一系列值（例如字符串或枚举）对查询结果进行排序：

```php
$orders = DB::table('orders')
    ->inOrderOf('status', [OrderStatus::Shipped, OrderStatus::Delivered, OrderStatus::Cancelled])
    ->get();
```

<a name="random-ordering"></a>
#### 随机排序

可以使用`inRandomOrder`方法对查询结果进行随机排序。例如，您可以使用此方法来获取随机用户：

```php
$randomUser = DB::table('users')
    ->inRandomOrder()
    ->first();
```

<a name="removing-existing-orderings"></a>
#### 删除现有订单

`reorder`方法删除之前应用于查询的所有“order by”子句：

```php
$query = DB::table('users')->orderBy('name');

$unorderedUsers = $query->reorder()->get();
```

您可以在调用`reorder`方法时传递列和方向，以删除所有现有的“order by”子句并对查询应用全新的顺序：

```php
$query = DB::table('users')->orderBy('name');

$usersOrderedByEmail = $query->reorder('email', 'desc')->get();
```

为了方便起见，您可以使用`reorderDesc`方法将查询结果按照降序重新排序：

```php
$query = DB::table('users')->orderBy('name');

$usersOrderedByEmail = $query->reorderDesc('email')->get();
```

<a name="grouping"></a>
### 分组

<a name="groupby-having"></a>
#### `groupBy`和`having`方法

正如您所料，`groupBy`和`having`方法可以用于对查询结果进行分组。 `having`方法的签名与`where`方法的签名类似：

```php
$users = DB::table('users')
    ->groupBy('account_id')
    ->having('account_id', '>', 100)
    ->get();
```

可以使用`havingBetween`方法过滤给定范围内的结果：

```php
$report = DB::table('orders')
    ->selectRaw('count(id) as number_of_orders, customer_id')
    ->groupBy('customer_id')
    ->havingBetween('number_of_orders', [5, 15])
    ->get();
```

您可以将多个参数传递给`groupBy`方法以按多列进行分组：

```php
$users = DB::table('users')
    ->groupBy('first_name', 'status')
    ->having('account_id', '>', 100)
    ->get();
```

要构建更高级的`having`语句，请参见[有生的](#raw-methods)方法。

<a name="limit-and-offset"></a>
### 限制和偏移

您可以使用`limit`和`offset`方法来限制查询返回的结果数量或跳过查询中给定数量的结果：

```php
$users = DB::table('users')
    ->offset(10)
    ->limit(5)
    ->get();
```

<a name="conditional-clauses"></a>
## 条件条款

有时您可能希望将某些查询子句应用于基于另一个条件的查询。例如，如果传入的 HTTP 请求中存在给定的输入值，您可能只想应用`where`语句。您可以使用`when`方法来完成此操作：

```php
$role = $request->input('role');

$users = DB::table('users')
    ->when($role, function (Builder $query, string $role) {
        $query->where('role_id', $role);
    })
    ->get();
```

`when`方法仅在第一个参数为`true`时执行给定的闭包。如果第一个参数是`false`，则闭包不会被执行。因此，在上面的示例中，只有当传入请求中存在`role`字段并且计算结果为`true`时，才会调用`when`方法的闭包。

您可以将另一个闭包作为第三个参数传递给`when`方法。仅当第一个参数的计算结果为`false`时，此闭包才会执行。为了说明如何使用此功能，我们将使用它来配置查询的默认排序：

```php
$sortByVotes = $request->boolean('sort_by_votes');

$users = DB::table('users')
    ->when($sortByVotes, function (Builder $query, bool $sortByVotes) {
        $query->orderBy('votes');
    }, function (Builder $query) {
        $query->orderBy('name');
    })
    ->get();
```

<a name="insert-statements"></a>
## 插入语句

查询构建器还提供了`insert`方法，可用于将记录插入数据库表中。 `insert`方法接受列名和值的数组：

```php
DB::table('users')->insert([
    'email' => 'kayla@example.com',
    'votes' => 0
]);
```

您可以通过传递数组的数组来一次插入多条记录。每个数组代表一条应插入表中的记录：

```php
DB::table('users')->insert([
    ['email' => 'picard@example.com', 'votes' => 0],
    ['email' => 'janeway@example.com', 'votes' => 0],
]);
```

`insertOrIgnore`方法将忽略向数据库插入记录时的错误。使用此方法时，您应该注意重复记录错误将被忽略，并且根据数据库引擎的不同，其他类型的错误也可能被忽略。例如`insertOrIgnore`将[绕过MySQL的严格模式](https://dev.mysql.com/doc/refman/en/sql-mode.html#ignore-effect-on-execution)：

```php
DB::table('users')->insertOrIgnore([
    ['id' => 1, 'email' => 'sisko@example.com'],
    ['id' => 2, 'email' => 'archer@example.com'],
]);
```

`insertUsing`方法将向表中插入新记录，同时使用子查询来确定应插入的数据：

```php
DB::table('pruned_users')->insertUsing([
    'id', 'name', 'email', 'email_verified_at'
], DB::table('users')->select(
    'id', 'name', 'email', 'email_verified_at'
)->where('updated_at', '<=', now()->minus(months: 1)));
```

<a name="auto-incrementing-ids"></a>
#### 自动递增 ID

如果表有自增id，则使用`insertGetId`方法插入一条记录，然后检索id：

```php
$id = DB::table('users')->insertGetId(
    ['email' => 'john@example.com', 'votes' => 0]
);
```

> [!WARNING]
> 当使用 PostgreSQL 时，`insertGetId`方法期望自动递增列被命名为`id`。如果你想从不同的“序列”中检索ID，你可以将列名作为第二个参数传递给`insertGetId`方法。

<a name="upserts"></a>
### 更新插入

`upsert`方法将插入不存在的记录，并用您指定的新值更新已存在的记录。该方法的第一个参数包含要插入或更新的值，而第二个参数列出唯一标识关联表中记录的列。该方法的第三个也是最后一个参数是一个列数组，如果数据库中已存在匹配的记录，则应更新该列：

```php
DB::table('flights')->upsert(
    [
        ['departure' => 'Oakland', 'destination' => 'San Diego', 'price' => 99],
        ['departure' => 'Chicago', 'destination' => 'New York', 'price' => 150]
    ],
    ['departure', 'destination'],
    ['price']
);
```

在上面的例子中，Laravel将尝试插入两条记录。如果已存在具有相同`departure`和`destination`列值的记录，Laravel将更新该记录的`price`列。

> [!WARNING]
> 除SQL Server 之外的所有数据库都要求`upsert`方法的第二个参数中的列具有“主”或“唯一”索引。此外，MariaDB和MySQL数据库驱动程序忽略`upsert`方法的第二个参数，并始终使用表的“主”和“唯一”索引来检测现有记录。

<a name="update-statements"></a>
## 更新声明

除了将记录插入数据库之外，查询构建器还可以使用`update`方法更新现有记录。 `update`方法与`insert`方法一样，接受列和值对的数组，指示要更新的列。 `update`方法返回受影响的行数。您可以使用`where`子句约束`update`查询：

```php
$affected = DB::table('users')
    ->where('id', 1)
    ->update(['votes' => 1]);
```

<a name="update-or-insert"></a>
#### 更新或插入

有时您可能想要更新数据库中的现有记录，或者在不存在匹配记录的情况下创建它。在这种情况下，可以使用`updateOrInsert`方法。 `updateOrInsert`方法接受两个参数：用于查找记录的条件数组，以及指示要更新的列的列和值对数组。

`updateOrInsert`方法将尝试使用第一个参数的列和值对来查找匹配的数据库记录。如果记录存在，它将使用第二个参数中的值进行更新。如果找不到记录，将插入一条新记录，其中包含两个参数的合并属性：

```php
DB::table('users')
    ->updateOrInsert(
        ['email' => 'john@example.com', 'name' => 'John'],
        ['votes' => '2']
    );
```

您可以为`updateOrInsert`方法提供一个闭包，以根据匹配记录的存在来自定义更新或插入数据库的属性：

```php
DB::table('users')->updateOrInsert(
    ['user_id' => $user_id],
    fn ($exists) => $exists ? [
        'name' => $data['name'],
        'email' => $data['email'],
    ] : [
        'name' => $data['name'],
        'email' => $data['email'],
        'marketable' => true,
    ],
);
```

<a name="updating-json-columns"></a>
### 更新 JSON 列

更新 JSON 列时，应使用`->`语法来更新 JSON 对象中的相应键。 MariaDB 10.3+、MySQL 5.7+ 和 PostgreSQL 9.5+ 支持此操作：

```php
$affected = DB::table('users')
    ->where('id', 1)
    ->update(['options->enabled' => true]);
```

<a name="increment-and-decrement"></a>
### 递增和递减

查询生成器还提供了方便的方法来增加或减少给定列的值。这两种方法都至少接受一个参数：要修改的列。可以提供第二个参数来指定列应增加或减少的量：

```php
DB::table('users')->increment('votes');

DB::table('users')->increment('votes', 5);

DB::table('users')->decrement('votes');

DB::table('users')->decrement('votes', 5);
```

如果需要，您还可以指定在递增或递减操作期间要更新的其他列：

```php
DB::table('users')->increment('votes', 1, ['name' => 'John']);
```

另外，您可以使用`incrementEach`和`decrementEach`方法一次递增或递减多列：

```php
DB::table('users')->incrementEach([
    'votes' => 5,
    'balance' => 100,
]);
```

<a name="delete-statements"></a>
## 删除语句

查询构建器的`delete`方法可用于从表中删除记录。 `delete`方法返回受影响的行数。您可以在调用`delete`方法之前添加“where”子句来约束`delete`语句：

```php
$deleted = DB::table('users')->delete();

$deleted = DB::table('users')->where('votes', '>', 100)->delete();
```

<a name="pessimistic-locking"></a>
## 悲观锁定

查询生成器还包括一些函数，可帮助您在执行`select`语句时实现“悲观锁定”。要执行带有“共享锁”的语句，可以调用`sharedLock`方法。共享锁可防止所选行在提交事务之前被修改：

```php
DB::table('users')
    ->where('votes', '>', 100)
    ->sharedLock()
    ->get();
```

或者，您也可以使用`lockForUpdate`方法。 “更新”锁可防止所选记录被修改或被另一个共享锁选择：

```php
DB::table('users')
    ->where('votes', '>', 100)
    ->lockForUpdate()
    ->get();
```

虽然不是强制性的，但建议将悲观锁包裹在[事务](/docs/{{version}}/database#database-transactions)内。这可确保检索到的数据在数据库中保持不变，直到整个操作完成。如果发生故障，事务将回滚所有更改并自动释放锁：

```php
DB::transaction(function () {
    $sender = DB::table('users')
        ->lockForUpdate()
        ->find(1);

    $receiver = DB::table('users')
        ->lockForUpdate()
        ->find(2);

    if ($sender->balance < 100) {
        throw new RuntimeException('Balance too low.');
    }

    DB::table('users')
        ->where('id', $sender->id)
        ->update([
            'balance' => $sender->balance - 100
        ]);

    DB::table('users')
        ->where('id', $receiver->id)
        ->update([
            'balance' => $receiver->balance + 100
        ]);
});
```

<a name="reusable-query-components"></a>
## 可重用的查询组件

如果您的应用程序中有重复的查询逻辑，您可以使用查询构建器的`tap`和`pipe`方法将逻辑提取到可重用的对象中。想象一下您的应用程序中有这两个不同的查询：

```php
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Facades\DB;

$destination = $request->query('destination');

DB::table('flights')
    ->when($destination, function (Builder $query, string $destination) {
        $query->where('destination', $destination);
    })
    ->orderByDesc('price')
    ->get();

// ...

$destination = $request->query('destination');

DB::table('flights')
    ->when($destination, function (Builder $query, string $destination) {
        $query->where('destination', $destination);
    })
    ->where('user', $request->user()->id)
    ->orderBy('destination')
    ->get();
```

您可能希望将查询之间常见的目标过滤提取到可重用的对象中：

```php
<?php

namespace App\Scopes;

use Illuminate\Database\Query\Builder;

class DestinationFilter
{
    public function __construct(
        private ?string $destination,
    ) {
        //
    }

    public function __invoke(Builder $query): void
    {
        $query->when($this->destination, function (Builder $query) {
            $query->where('destination', $this->destination);
        });
    }
}
```

然后，您可以使用查询构建器的`tap`方法将对象的逻辑应用到查询中：

```php
use App\Scopes\DestinationFilter;
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Facades\DB;

DB::table('flights')
    ->when($destination, function (Builder $query, string $destination) { // [tl! remove]
        $query->where('destination', $destination); // [tl! remove]
    }) // [tl! remove]
    ->tap(new DestinationFilter($destination)) // [tl! add]
    ->orderByDesc('price')
    ->get();

// ...

DB::table('flights')
    ->when($destination, function (Builder $query, string $destination) { // [tl! remove]
        $query->where('destination', $destination); // [tl! remove]
    }) // [tl! remove]
    ->tap(new DestinationFilter($destination)) // [tl! add]
    ->where('user', $request->user()->id)
    ->orderBy('destination')
    ->get();
```

<a name="query-pipes"></a>
#### 查询管道

`tap`方法将始终返回查询构建器。如果你想提取一个执行查询并返回另一个值的对象，你可以使用`pipe`方法。

考虑以下查询对象，其中包含整个应用程序中使用的共享[分页](/docs/{{version}}/pagination)逻辑。与`DestinationFilter`将查询条件应用于查询不同，`Paginate`对象执行查询并返回一个分页器实例：

```php
<?php

namespace App\Scopes;

use Illuminate\Contracts\Pagination\LengthAwarePaginator;
use Illuminate\Database\Query\Builder;

class Paginate
{
    public function __construct(
        private string $sortBy = 'timestamp',
        private string $sortDirection = 'desc',
        private int $perPage = 25,
    ) {
        //
    }

    public function __invoke(Builder $query): LengthAwarePaginator
    {
        return $query->orderBy($this->sortBy, $this->sortDirection)
            ->paginate($this->perPage, pageName: 'p');
    }
}
```

使用查询构建器的`pipe`方法，我们可以利用该对象来应用我们的共享分页逻辑：

```php
$flights = DB::table('flights')
    ->tap(new DestinationFilter($destination))
    ->pipe(new Paginate);
```

<a name="debugging"></a>
## 调试

您可以在构建查询时使用`dd`和`dump`方法来转储当前查询绑定和 SQL。 `dd`方法会显示调试信息，然后停止执行请求。 `dump`方法将显示调试信息但允许请求继续执行：

```php
DB::table('users')->where('votes', '>', 100)->dd();

DB::table('users')->where('votes', '>', 100)->dump();
```

可以在查询上调用`dumpRawSql`和`ddRawSql`方法来转储查询的 SQL，并正确替换所有参数绑定：

```php
DB::table('users')->where('votes', '>', 100)->dumpRawSql();

DB::table('users')->where('votes', '>', 100)->ddRawSql();
```
