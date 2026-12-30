# 模型关联

- [简介](#introduction)
- [定义关系](#defining-relationships)
    - [一对一/有一个](#one-to-one)
    - [一对多/有很多](#one-to-many)
    - [一对多（逆向）/属于](#one-to-many-inverse)
    - [一对多中取一条记录](#has-one-of-many)
    - [有一个通过](#has-one-through)
    - [有很多通过](#has-many-through)
- [范围关系](#scoped-relationships)
- [多对多关系](#many-to-many)
    - [检索中间表列](#retrieving-intermediate-table-columns)
    - [通过中间表列过滤查询](#filtering-queries-via-intermediate-table-columns)
    - [通过中间表列对查询进行排序](#ordering-queries-via-intermediate-table-columns)
    - [定义自定义中间表模型](#defining-custom-intermediate-table-models)
        - [自动水化枢轴关系](#automatically-hydrating-pivot-relationships)
- [多态关系](#polymorphic-relationships)
    - [一对一](#one-to-one-polymorphic-relations)
    - [一对多](#one-to-many-polymorphic-relations)
    - [许多之一](#one-of-many-polymorphic-relations)
    - [多对多](#many-to-many-polymorphic-relations)
    - [自定义多态类型](#custom-polymorphic-types)
- [动态关系](#dynamic-relationships)
- [查询关系](#querying-relations)
    - [关系方法与动态属性](#relationship-methods-vs-dynamic-properties)
    - [查询关系是否存在](#querying-relationship-existence)
    - [查询关系缺席](#querying-relationship-absence)
    - [查询变形关系](#querying-morph-to-relationships)
- [聚合相关模型](#aggregating-related-models)
    - [计算相关模型](#counting-related-models)
    - [其他聚合函数](#other-aggregate-functions)
    - [计算 Morph To 关系上的相关模型](#counting-related-models-on-morph-to-relationships)
- [预加载](#eager-loading)
    - [限制预加载](#constraining-eager-loads)
    - [延迟预加载](#lazy-eager-loading)
    - [自动预加载](#automatic-eager-loading)
    - [防止延迟加载](#preventing-lazy-loading)
- [插入和更新相关模型](#inserting-and-updating-related-models)
    - [`save`方法](#the-save-method)
    - [`create`方法](#the-create-method)
    - [属于关系](#updating-belongs-to-relationships)
    - [多对多关系](#updating-many-to-many-relationships)
- [触摸父时间戳](#touching-parent-timestamps)

<a name="introduction"></a>
## 简介

数据库表通常彼此相关。例如，一篇博客文章可能有很多评论，或者一个订单可能与下订单的用户相关。 Eloquent使管理和处理这些关系变得容易，并支持各种常见关系：

<div class="content-list" markdown="1">

- [一对一](#one-to-one)
- [一对多](#one-to-many)
- [多对多](#many-to-many)
- [有一个通过](#has-one-through)
- [有很多通过](#has-many-through)
- [一对一（多态）](#one-to-one-polymorphic-relations)
- [一对多（多态）](#one-to-many-polymorphic-relations)
- [多对多（多态）](#many-to-many-polymorphic-relations)

</div>

<a name="defining-relationships"></a>
## 定义关系

Eloquent关系被定义为Eloquent模型类上的方法。由于关系也具有强大的功能[查询构建器](/docs/{{version}}/queries)，因此将关系定义为方法可以提供强大的方法链接和查询功能。例如，我们可以在这个`posts`关系上链接额外的查询约束：

```php
$user->posts()->where('active', 1)->get();
```

但是，在深入使用关系之前，让我们先学习如何定义Eloquent支持的每种类型的关系。

<a name="one-to-one"></a>
### 一对一/有一个

一对一关系是一种非常基本的数据库关系类型。例如，一个`User`模型可能与一个`Phone`模型相关联。为了定义这种关系，我们将在`User`模型上放置`phone`方法。 `phone`方法应该调用`hasOne`方法并返回其结果。您的模型可以通过模型的`Illuminate\Database\Eloquent\Model`基类使用`hasOne`方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasOne;

class User extends Model
{
    /**
     * Get the phone associated with the user.
     */
    public function phone(): HasOne
    {
        return $this->hasOne(Phone::class);
    }
}
```

传递给`hasOne`方法的第一个参数是相关模型类的名称。一旦定义了关系，我们就可以使用Eloquent的动态属性来检索相关记录。动态属性允许您访问关系方法，就像它们是在模型上定义的属性一样：

```php
$phone = User::find(1)->phone;
```

Eloquent根据父模型名称确定关系的外键。在这种情况下，自动假定`Phone`模型具有`user_id`外键。如果你想覆盖这个约定，你可以将第二个参数传递给`hasOne`方法：

```php
return $this->hasOne(Phone::class, 'foreign_key');
```

另外，Eloquent假设外键的值应该与父键的主键列相匹配。也就是说，Eloquent会在`Phone`条记录的`user_id`列中查找用户的`id`列的值。如果您希望关系使用除`id`或模型主键之外的主键值，您可以将第三个参数传递给`hasOne`方法：

```php
return $this->hasOne(Phone::class, 'foreign_key', 'local_key');
```

<a name="one-to-one-defining-the-inverse-of-the-relationship"></a>
#### 定义倒数关系

因此，我们可以从`User`模型访问`Phone`模型。接下来，我们在`Phone`模型上定义一个关系，该关系将允许我们访问拥有手机的用户。我们可以使用`belongsTo`方法定义`hasOne`关系的逆关系：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Phone extends Model
{
    /**
     * Get the user that owns the phone.
     */
    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }
}
```

当调用`user`方法时，Eloquent将尝试查找`User`模型，该模型的`id`与`Phone`模型上的`user_id`列相匹配。

Eloquent通过检查关系方法的名称并在方法名称后加上`_id`来确定外键名称。因此，在这种情况下，Eloquent假设`Phone`模型有`user_id`列。但是，如果`Phone`模型上的外键不是`user_id`，则可以将自定义键名称作为第二个参数传递给`belongsTo`方法：

```php
/**
 * Get the user that owns the phone.
 */
public function user(): BelongsTo
{
    return $this->belongsTo(User::class, 'foreign_key');
}
```

如果父模型不使用`id`作为主键，或者您希望使用不同的列查找关联模型，则可以将第三个参数传递给`belongsTo`方法，指定父表的自定义键：

```php
/**
 * Get the user that owns the phone.
 */
public function user(): BelongsTo
{
    return $this->belongsTo(User::class, 'foreign_key', 'owner_key');
}
```

<a name="one-to-many"></a>
### 一对多/有很多

一对多关系用于定义单个模型是一个或多个子模型的父模型的关系。例如，一篇博客文章可能有无限数量的评论。与所有其他Eloquent关系一样，一对多关系是通过在Eloquent模型上定义方法来定义的：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Post extends Model
{
    /**
     * Get the comments for the blog post.
     */
    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class);
    }
}
```

请记住，Eloquent将自动为`Comment`模型确定正确的外键列。按照惯例，Eloquent将采用父模型的“蛇盒”名称，并在其后缀`_id`。因此，在此示例中，Eloquent将假设`Comment`模型上的外键列是`post_id`。

一旦定义了关系方法，我们就可以通过访问`comments`属性来访问相关注释的[收藏](/docs/{{version}}/eloquent-collections)。请记住，由于Eloquent提供了“动态关系属性”，我们可以访问关系方法，就像它们被定义为模型上的属性一样：

```php
use App\Models\Post;

$comments = Post::find(1)->comments;

foreach ($comments as $comment) {
    // ...
}
```

由于所有关系也充当查询构建器，因此您可以通过调用`comments`方法并继续将条件链接到查询来向关系查询添加进一步的约束：

```php
$comment = Post::find(1)->comments()
    ->where('title', 'foo')
    ->first();
```

与`hasOne`方法一样，您也可以通过向`hasMany`方法传递附加参数来覆盖外键和本地键：

```php
return $this->hasMany(Comment::class, 'foreign_key');

return $this->hasMany(Comment::class, 'foreign_key', 'local_key');
```

<a name="automatically-hydrating-parent-models-on-children"></a>
#### 自动为儿童补水父母模型

即使使用Eloquent预加载，如果您在循环子模型时尝试从子模型访问父模型，也可能会出现“N + 1”查询问题：

```php
$posts = Post::with('comments')->get();

foreach ($posts as $post) {
    foreach ($post->comments as $comment) {
        echo $comment->post->title;
    }
}
```

在上面的示例中，引入了“N + 1”查询问题，因为即使为每个`Post`模型预加载注释，Eloquent也不会自动在每个子`Comment`模型上填充父`Post`。

如果您希望Eloquent自动将父模型填充到子模型上，则可以在定义`hasMany`关系时调用`chaperone`方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class Post extends Model
{
    /**
     * Get the comments for the blog post.
     */
    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class)->chaperone();
    }
}
```

或者，如果您想在运行时选择自动父级填充作用，您可以在预加载关系时调用`chaperone`模型：

```php
use App\Models\Post;

$posts = Post::with([
    'comments' => fn ($comments) => $comments->chaperone(),
])->get();
```

<a name="one-to-many-inverse"></a>
### 一对多（逆向）/属于

现在我们可以访问帖子的所有评论，让我们定义一个关系以允许评论访问其父帖子。要定义`hasMany`关系的逆关系，请在子模型上定义一个调用`belongsTo`方法的关系方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Comment extends Model
{
    /**
     * Get the post that owns the comment.
     */
    public function post(): BelongsTo
    {
        return $this->belongsTo(Post::class);
    }
}
```

一旦定义了关系，我们就可以通过访问`post`“动态关系属性”来检索评论的父帖子：

```php
use App\Models\Comment;

$comment = Comment::find(1);

return $comment->post->title;
```

在上面的示例中，Eloquent将尝试查找`Post`模型，该模型的`id`与`Comment`模型上的`post_id`列相匹配。

Eloquent通过检查关系方法的名称并在方法名称后加上`_`后跟父模型的主键列的名称来确定默认的外键名称。因此，在此示例中，Eloquent将假设`comments`表中`Post`模型的外键为`post_id`。

但是，如果您的关系的外键不遵循这些约定，您可以将自定义外键名称作为第二个参数传递给`belongsTo`方法：

```php
/**
 * Get the post that owns the comment.
 */
public function post(): BelongsTo
{
    return $this->belongsTo(Post::class, 'foreign_key');
}
```

如果您的父模型不使用`id`作为主键，或者您希望使用不同的列查找关联模型，您可以将第三个参数传递给`belongsTo`方法来指定父表的自定义键：

```php
/**
 * Get the post that owns the comment.
 */
public function post(): BelongsTo
{
    return $this->belongsTo(Post::class, 'foreign_key', 'owner_key');
}
```

<a name="default-models"></a>
#### 默认模型

`belongsTo`、`hasOne`、`hasOneThrough`和`morphOne`关系允许您定义默认模型，如果给定关系是`null`，则将返回该默认模型。这种模式通常被称为[空对象模式](https://en.wikipedia.org/wiki/Null_Object_pattern)，可以帮助删除代码中的条件检查。在以下示例中，如果没有用户附加到`Post`模型，则`user`关系将返回空的`App\Models\User`模型：

```php
/**
 * Get the author of the post.
 */
public function user(): BelongsTo
{
    return $this->belongsTo(User::class)->withDefault();
}
```

要使用属性填充默认模型，您可以将数组或闭包传递给`withDefault`方法：

```php
/**
 * Get the author of the post.
 */
public function user(): BelongsTo
{
    return $this->belongsTo(User::class)->withDefault([
        'name' => 'Guest Author',
    ]);
}

/**
 * Get the author of the post.
 */
public function user(): BelongsTo
{
    return $this->belongsTo(User::class)->withDefault(function (User $user, Post $post) {
        $user->name = 'Guest Author';
    });
}
```

<a name="querying-belongs-to-relationships"></a>
#### 查询属于关系

查询“属于”关系的子级时，可以手动构建`where`子句来检索对应的Eloquent模型：

```php
use App\Models\Post;

$posts = Post::where('user_id', $user->id)->get();
```

但是，您可能会发现使用`whereBelongsTo`方法更方便，它将自动确定给定模型的正确关系和外键：

```php
$posts = Post::whereBelongsTo($user)->get();
```

您还可以为`whereBelongsTo`方法提供[收藏](/docs/{{version}}/eloquent-collections)实例。这样做时，Laravel将检索属于集合中任何父模型的模型：

```php
$users = User::where('vip', true)->get();

$posts = Post::whereBelongsTo($users)->get();
```

默认情况下，Laravel将根据模型的类名确定与给定模型关联的关系；但是，您可以通过将其作为第二个参数提供给`whereBelongsTo`方法来手动指定关系名称：

```php
$posts = Post::whereBelongsTo($user, 'author')->get();
```

<a name="has-one-of-many"></a>
### 一对多中取一条记录

有时，一个模型可能有许多相关模型，但您希望轻松检索关系的“最新”或“最旧”相关模型。例如，一个`User`模型可能与许多`Order`模型相关，但您想要定义一种便捷的方式来与用户最近下的订单进行交互。您可以使用`hasOne`关系类型结合`ofMany`方法来完成此操作：

```php
/**
 * Get the user's most recent order.
 */
public function latestOrder(): HasOne
{
    return $this->hasOne(Order::class)->latestOfMany();
}
```

同样，您可以定义一个方法来检索关系的“最旧”或第一个相关模型：

```php
/**
 * Get the user's oldest order.
 */
public function oldestOrder(): HasOne
{
    return $this->hasOne(Order::class)->oldestOfMany();
}
```

默认情况下，`latestOfMany`和`oldestOfMany`方法将根据模型的主键检索最新或最旧的相关模型，该主键必须可排序。但是，有时您可能希望使用不同的排序标准从较大的关系中检索单个模型。

例如，使用`ofMany`方法，您可以检索用户最贵的订单。 `ofMany`方法接受可排序列作为其第一个参数，以及在查询相关模型时应用哪个聚合函数（`min`或`max`）：

```php
/**
 * Get the user's largest order.
 */
public function largestOrder(): HasOne
{
    return $this->hasOne(Order::class)->ofMany('price', 'max');
}
```

> [!WARNING]
> 由于 PostgreSQL 不支持对 UUID 列执行`MAX`函数，因此目前无法将一对多关系与 PostgreSQL UUID 列结合使用。

<a name="converting-many-relationships-to-has-one-relationships"></a>
#### 将“多”关系转换为只有一个关系

通常，当使用`latestOfMany`、`oldestOfMany`或`ofMany`方法检索单个模型时，您已经为同一模型定义了“具有多个”关系。为了方便起见，Laravel允许您通过在关系上调用`one`方法来轻松地将这种关系转换为“有一个”关系：

```php
/**
 * Get the user's orders.
 */
public function orders(): HasMany
{
    return $this->hasMany(Order::class);
}

/**
 * Get the user's largest order.
 */
public function largestOrder(): HasOne
{
    return $this->orders()->one()->ofMany('price', 'max');
}
```

您也可以使用`one`方法将`HasManyThrough`关系转换为`HasOneThrough`关系：

```php
public function latestDeployment(): HasOneThrough
{
    return $this->deployments()->one()->latestOfMany();
}
```

<a name="advanced-has-one-of-many-relationships"></a>
#### 高级具有多种关系之一

可以构建更高级的“具有多个之一”关系。例如，`Product`模型可能有许多关联的`Price`模型，即使在新定价发布后，这些模型仍保留在系统中。此外，该产品的新定价数据或许可以通过`published_at`栏提前发布，并在未来某个日期生效。

因此，总而言之，我们需要检索最新发布的定价，其中发布日期不是将来的日期。此外，如果两个价格具有相同的发布日期，我们将优先选择 ID 最大的价格。为此，我们必须将一个数组传递给`ofMany`方法，其中包含确定最新价格的可排序列。此外，将提供一个闭包作为`ofMany`方法的第二个参数。此闭包将负责向关系查询添加额外的发布日期约束：

```php
/**
 * Get the current pricing for the product.
 */
public function currentPricing(): HasOne
{
    return $this->hasOne(Price::class)->ofMany([
        'published_at' => 'max',
        'id' => 'max',
    ], function (Builder $query) {
        $query->where('published_at', '<', now());
    });
}
```

<a name="has-one-through"></a>
### 有一个通过

“has-one-through”关系定义了与另一个模型的一对一关系。然而，这种关系表明声明模型可以通过第三个模型来与另一个模型的一个实例相匹配。

例如，在汽车维修店应用中，每个`Mechanic`模型可以与一个`Car`模型相关联，并且每个`Car`模型可以与一个`Owner`模型相关联。虽然机械师和所有者在数据库中没有直接关系，但机械师可以通过`Car`模型访问所有者。让我们看一下定义这种关系所需的表：

```text
mechanics
    id - integer
    name - string

cars
    id - integer
    model - string
    mechanic_id - integer

owners
    id - integer
    name - string
    car_id - integer
```

现在我们已经检查了关系的表结构，让我们在`Mechanic`模型上定义关系：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasOneThrough;

class Mechanic extends Model
{
    /**
     * Get the car's owner.
     */
    public function carOwner(): HasOneThrough
    {
        return $this->hasOneThrough(Owner::class, Car::class);
    }
}
```

传递给`hasOneThrough`方法的第一个参数是我们希望访问的最终模型的名称，而第二个参数是中间模型的名称。

或者，如果相关关系已经在关系中涉及的所有模型上定义，您可以通过调用`through`方法并提供这些关系的名称来流畅地定义“has-one-through”关系。例如，如果`Mechanic`模型具有`cars`关系，而`Car`模型具有`owner`关系，则您可以定义连接机械师和所有者的“has-one-through”关系，如下所示：

```php
// String based syntax...
return $this->through('cars')->has('owner');

// Dynamic syntax...
return $this->throughCars()->hasOwner();
```

<a name="has-one-through-key-conventions"></a>
#### 主要约定

执行关系查询时将使用典型的Eloquent外键约定。如果您想自定义关系的键，您可以将它们作为第三个和第四个参数传递给`hasOneThrough`方法。第三个参数是中间模型上的外键名称。第四个参数是最终模型上的外键名称。第五个参数是本地密钥，而第六个参数是中间模型的本地密钥：

```php
class Mechanic extends Model
{
    /**
     * Get the car's owner.
     */
    public function carOwner(): HasOneThrough
    {
        return $this->hasOneThrough(
            Owner::class,
            Car::class,
            'mechanic_id', // Foreign key on the cars table...
            'car_id', // Foreign key on the owners table...
            'id', // Local key on the mechanics table...
            'id' // Local key on the cars table...
        );
    }
}
```

或者，如前所述，如果相关关系已在关系中涉及的所有模型上定义，您可以通过调用`through`方法并提供这些关系的名称来流畅地定义“has-one-through”关系。这种方法的优点是可以重用现有关系上已定义的关键约定：

```php
// String based syntax...
return $this->through('cars')->has('owner');

// Dynamic syntax...
return $this->throughCars()->hasOwner();
```

<a name="has-many-through"></a>
### 有很多通过

“has-many-through”关系提供了一种通过中间关系访问远程关系的便捷方法。例如，假设我们正在构建一个像[Laravel Cloud](https://cloud.laravel.com)这样的部署平台。一个`Application`模型可以通过一个中间`Environment`模型访问许多`Deployment`模型。使用此示例，您可以轻松收集给定应用程序的所有部署。让我们看一下定义这种关系所需的表：

```text
applications
    id - integer
    name - string

environments
    id - integer
    application_id - integer
    name - string

deployments
    id - integer
    environment_id - integer
    commit_hash - string
```

现在我们已经检查了关系的表结构，让我们在`Application`模型上定义关系：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasManyThrough;

class Application extends Model
{
    /**
     * Get all of the deployments for the application.
     */
    public function deployments(): HasManyThrough
    {
        return $this->hasManyThrough(Deployment::class, Environment::class);
    }
}
```

传递给`hasManyThrough`方法的第一个参数是我们希望访问的最终模型的名称，而第二个参数是中间模型的名称。

或者，如果相关关系已经在关系中涉及的所有模型上定义，您可以通过调用`through`方法并提供这些关系的名称来流畅地定义“has-many-through”关系。例如，如果`Application`模型具有`environments`关系，而`Environment`模型具有`deployments`关系，则您可以定义连接应用程序和部署的“has-many-through”关系，如下所示：

```php
// String based syntax...
return $this->through('environments')->has('deployments');

// Dynamic syntax...
return $this->throughEnvironments()->hasDeployments();
```

尽管`Deployment`模型的表不包含`application_id`列，但`hasManyThrough`关系提供通过`$application->deployments`对应用程序部署的访问。为了检索这些模型，Eloquent检查中间`Environment`模型表上的`application_id`列。找到相关的环境ID后，用于查询`Deployment`模型的表。

<a name="has-many-through-key-conventions"></a>
#### 主要约定

执行关系查询时将使用典型的Eloquent外键约定。如果您想自定义关系的键，您可以将它们作为第三个和第四个参数传递给`hasManyThrough`方法。第三个参数是中间模型上的外键名称。第四个参数是最终模型上的外键名称。第五个参数是本地密钥，而第六个参数是中间模型的本地密钥：

```php
class Application extends Model
{
    public function deployments(): HasManyThrough
    {
        return $this->hasManyThrough(
            Deployment::class,
            Environment::class,
            'application_id', // Foreign key on the environments table...
            'environment_id', // Foreign key on the deployments table...
            'id', // Local key on the applications table...
            'id' // Local key on the environments table...
        );
    }
}
```

或者，如前所述，如果相关关系已在关系中涉及的所有模型上定义，您可以通过调用`through`方法并提供这些关系的名称来流畅地定义“has-many-through”关系。这种方法的优点是可以重用现有关系上已定义的关键约定：

```php
// String based syntax...
return $this->through('environments')->has('deployments');

// Dynamic syntax...
return $this->throughEnvironments()->hasDeployments();
```

<a name="scoped-relationships"></a>
### 范围关系

向模型添加额外的方法来约束关系是很常见的。例如，您可以将`featuredPosts`方法添加到`User`模型，该模型通过附加`where`约束来约束更广泛的`posts`关系：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class User extends Model
{
    /**
     * Get the user's posts.
     */
    public function posts(): HasMany
    {
        return $this->hasMany(Post::class)->latest();
    }

    /**
     * Get the user's featured posts.
     */
    public function featuredPosts(): HasMany
    {
        return $this->posts()->where('featured', true);
    }
}
```

然而，如果您尝试通过`featuredPosts`方法创建模型，其`featured`属性将不会被设置为`true`。如果您想通过关系方法创建模型，并指定应添加到通过该关系创建的所有模型中的属性，则在构建关系查询时可以使用`withAttributes`方法：

```php
/**
 * Get the user's featured posts.
 */
public function featuredPosts(): HasMany
{
    return $this->posts()->withAttributes(['featured' => true]);
}
```

`withAttributes`方法将使用给定属性将`where`条件添加到查询中，并且还将给定属性添加到通过关系方法创建的任何模型中：

```php
$post = $user->featuredPosts()->create(['title' => 'Featured Post']);

$post->featured; // true
```

要指示`withAttributes`方法不向查询添加`where`条件，可以将`asConditions`参数设置为`false`：

```php
return $this->posts()->withAttributes(['featured' => true], asConditions: false);
```

<a name="many-to-many"></a>
## 多对多关系

多对多关系比`hasOne`和`hasMany`关系稍微复杂一些。多对多关系的一个示例是具有多个角色的用户，并且这些角色也由应用程序中的其他用户共享。例如，用户可能被分配“作者”和“编辑”的角色；但是，这些角色也可以分配给其他用户。因此，一个用户有多个角色，一个角色有多个用户。

<a name="many-to-many-table-structure"></a>
#### 表结构

为了定义这种关系，需要三个数据库表：`users`、`roles`和`role_user`。 `role_user`表是根据相关模型名称的字母顺序排列的，包含`user_id`和`role_id`列。该表用作链接用户和角色的中间表。

请记住，由于一个角色可以属于多个用户，因此我们不能简单地在`roles`表上放置`user_id`列。这意味着一个角色只能属于一个用户。为了支持将角色分配给多个用户，需要`role_user`表。我们可以这样总结关系的表结构：

```text
users
    id - integer
    name - string

roles
    id - integer
    name - string

role_user
    user_id - integer
    role_id - integer
```

<a name="many-to-many-model-structure"></a>
#### 模型结构

多对多关系是通过编写一个返回`belongsToMany`方法结果的方法来定义的。 `belongsToMany`方法由`Illuminate\Database\Eloquent\Model`基类提供，您的应用程序的所有Eloquent模型都使用该基类。例如，让我们在`User`模型上定义一个`roles`方法。传递给此方法的第一个参数是相关模型类的名称：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;

class User extends Model
{
    /**
     * The roles that belong to the user.
     */
    public function roles(): BelongsToMany
    {
        return $this->belongsToMany(Role::class);
    }
}
```

定义关系后，您可以使用`roles`动态关系属性访问用户的角色：

```php
use App\Models\User;

$user = User::find(1);

foreach ($user->roles as $role) {
    // ...
}
```

由于所有关系也充当查询构建器，因此您可以通过调用`roles`方法并继续将条件链接到查询来向关系查询添加进一步的约束：

```php
$roles = User::find(1)->roles()->orderBy('name')->get();
```

为了确定关系的中间表的表名，Eloquent将按字母顺序连接两个相关模型名称。但是，您可以自由地覆盖此约定。您可以通过将第二个参数传递给`belongsToMany`方法来实现：

```php
return $this->belongsToMany(Role::class, 'role_user');
```

除了自定义中间表的名称之外，您还可以通过向`belongsToMany`方法传递附加参数来自定义表上键的列名称。第三个参数是您定义关系的模型的外键名称，而第四个参数是您要加入的模型的外键名称：

```php
return $this->belongsToMany(Role::class, 'role_user', 'user_id', 'role_id');
```

<a name="many-to-many-defining-the-inverse-of-the-relationship"></a>
#### 定义倒数关系

要定义多对多关系的“逆”关系，您应该在相关模型上定义一个方法，该方法也返回`belongsToMany`方法的结果。为了完成我们的用户/角色示例，让我们在`Role`模型上定义`users`方法：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;

class Role extends Model
{
    /**
     * The users that belong to the role.
     */
    public function users(): BelongsToMany
    {
        return $this->belongsToMany(User::class);
    }
}
```

正如您所看到的，除了引用`App\Models\User`模型之外，该关系的定义与其对应的`User`模型完全相同。由于我们重用`belongsToMany`方法，因此在定义多对多关系的“逆”关系时，所有常用的表和键自定义选项都可用。

<a name="retrieving-intermediate-table-columns"></a>
### 检索中间表列

正如您已经了解到的，处理多对多关系需要存在中间表。 Eloquent提供了一些非常有用的与此表交互的方式。例如，假设我们的`User`模型有许多与之相关的`Role`模型。访问该关系后，我们可以使用模型上的`pivot`属性来访问中间表：

```php
use App\Models\User;

$user = User::find(1);

foreach ($user->roles as $role) {
    echo $role->pivot->created_at;
}
```

请注意，我们检索的每个`Role`模型都会自动分配一个`pivot`属性。该属性包含表示中间表的模型。

默认情况下，`pivot`模型上仅显示模型键。如果您的中间表包含额外的属性，则必须在定义关系时指定它们：

```php
return $this->belongsToMany(Role::class)->withPivot('active', 'created_by');
```

如果您希望中间表具有由Eloquent自动维护的`created_at`和`updated_at`时间戳，请在定义关系时调用`withTimestamps`方法：

```php
return $this->belongsToMany(Role::class)->withTimestamps();
```

> [!WARNING]
> 使用Eloquent自动维护时间戳的中间表需要同时具有`created_at`和`updated_at`时间戳列。

<a name="customizing-the-pivot-attribute-name"></a>
#### 自定义`pivot`属性名称

如前所述，可以通过`pivot`属性在模型上访问中间表中的属性。但是，您可以自由自定义该属性的名称，以更好地反映其在应用程序中的用途。

例如，如果您的应用程序包含可能订阅播客的用户，则用户和播客之间可能存在多对多关系。如果是这种情况，您不妨将中间表属性重命名为`subscription`而不是`pivot`。这可以在定义关系时使用`as`方法来完成：

```php
return $this->belongsToMany(Podcast::class)
    ->as('subscription')
    ->withTimestamps();
```

指定自定义中间表属性后，您可以使用自定义名称访问中间表数据：

```php
$users = User::with('podcasts')->get();

foreach ($users->flatMap->podcasts as $podcast) {
    echo $podcast->subscription->created_at;
}
```

<a name="filtering-queries-via-intermediate-table-columns"></a>
### 通过中间表列过滤查询

您还可以在定义关系时使用`wherePivot`、`wherePivotIn`、`wherePivotNotIn`、`wherePivotBetween`、`wherePivotNotBetween`、`wherePivotNull`、`wherePivotNotNull`方法过滤`belongsToMany`关系查询返回的结果：

```php
return $this->belongsToMany(Role::class)
    ->wherePivot('approved', 1);

return $this->belongsToMany(Role::class)
    ->wherePivotIn('priority', [1, 2]);

return $this->belongsToMany(Role::class)
    ->wherePivotNotIn('priority', [1, 2]);

return $this->belongsToMany(Podcast::class)
    ->as('subscriptions')
    ->wherePivotBetween('created_at', ['2020-01-01 00:00:00', '2020-12-31 00:00:00']);

return $this->belongsToMany(Podcast::class)
    ->as('subscriptions')
    ->wherePivotNotBetween('created_at', ['2020-01-01 00:00:00', '2020-12-31 00:00:00']);

return $this->belongsToMany(Podcast::class)
    ->as('subscriptions')
    ->wherePivotNull('expired_at');

return $this->belongsToMany(Podcast::class)
    ->as('subscriptions')
    ->wherePivotNotNull('expired_at');
```

`wherePivot`为查询添加where子句约束，但通过定义的关系创建新模型时不添加指定值。如果您需要查询并创建与特定枢轴值的关系，您可以使用`withPivotValue`方法：

```php
return $this->belongsToMany(Role::class)
    ->withPivotValue('approved', 1);
```

<a name="ordering-queries-via-intermediate-table-columns"></a>
### 通过中间表列对查询进行排序

您可以使用`orderByPivot`和`orderByPivotDesc`方法对`belongsToMany`关系查询返回的结果进行排序。在以下示例中，我们将检索用户的所有最新徽章：

```php
return $this->belongsToMany(Badge::class)
    ->where('rank', 'gold')
    ->orderByPivotDesc('created_at');
```

<a name="defining-custom-intermediate-table-models"></a>
### 定义自定义中间表模型

如果您想定义一个自定义模型来表示多对多关系的中间表，您可以在定义关系时调用`using`方法。自定义数据透视模型使您有机会在数据透视模型上定义其他行为，例如方法和强制转换。

自定义多对多主元模型应扩展`Illuminate\Database\Eloquent\Relations\Pivot`类，而自定义多态多对多主元模型应扩展`Illuminate\Database\Eloquent\Relations\MorphPivot`类。例如，我们可以定义一个使用自定义`RoleUser`枢轴模型的`Role`模型：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;

class Role extends Model
{
    /**
     * The users that belong to the role.
     */
    public function users(): BelongsToMany
    {
        return $this->belongsToMany(User::class)->using(RoleUser::class);
    }
}
```

定义`RoleUser`模型时，应该扩展`Illuminate\Database\Eloquent\Relations\Pivot`类：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Relations\Pivot;

class RoleUser extends Pivot
{
    // ...
}
```

> [!WARNING]
> 枢轴模型不能使用`SoftDeletes`trait。如果您需要软删除数据中间表记录，请考虑将数据中间表模型转换为实际的Eloquent模型。

<a name="custom-pivot-models-and-incrementing-ids"></a>
#### 自定义枢轴模型和递增 ID

如果您定义了使用自定义数据透视模型的多对多关系，并且该数据透视模型具有自动递增主键，则应确保您的自定义数据透视模型类使用`Table`属性，并将`incrementing`设置为`true`：

```php
use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Relations\Pivot;

#[Table(incrementing: true)]
class RoleUser extends Pivot
{
    // ...
}
```

<a name="automatically-hydrating-pivot-relationships"></a>
#### 自动水化枢轴关系

当自定义枢轴模型为声明模型和相关模型定义`belongsTo`关系时，您可以调用`chaperone`来自动合并每个枢轴模型上的这些关系。这可以避免通过枢轴访问模型时的额外查询：

```php
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\Pivot;

class RoleUser extends Pivot
{
    public function role(): BelongsTo
    {
        return $this->belongsTo(Role::class);
    }

    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }
}

class Role extends Model
{
    public function users(): BelongsToMany
    {
        return $this->belongsToMany(User::class)
            ->using(RoleUser::class)
            ->chaperone();
    }
}
```

Eloquent将尝试推断主元关系名称。如果您的数据透视模型使用非标准名称，请将声明和相关关系名称传递给`chaperone`：

```php
return $this->belongsToMany(User::class)
    ->using(RoleUser::class)
    ->chaperone(declaring: 'role', related: 'user');
```

<a name="polymorphic-relationships"></a>
## 多态关系

多态关系允许子模型使用单个关联属于多种类型的模型。例如，假设您正在构建一个允许用户共享博客文章和视频的应用程序。在这样的应用中，`Comment`模型可能同时属于`Post`和`Video`模型。

<a name="one-to-one-polymorphic-relations"></a>
### 一对一（多态）

<a name="one-to-one-polymorphic-table-structure"></a>
#### 表结构

一对一多态关系类似于典型的一对一关系；但是，使用单个关联，子模型可以属于多种类型的模型。例如，博客`Post`和`User`可以共享与`Image`模型的多态关系。使用一对一的多态关系可以让您拥有一个可能与帖子和用户关联的唯一图像表。首先，让我们检查一下表结构：

```text
posts
    id - integer
    name - string

users
    id - integer
    name - string

images
    id - integer
    url - string
    imageable_type - string
    imageable_id - integer
```

注意`images`表中的`imageable_id`和`imageable_type`列。 `imageable_id`列将包含帖子或用户的ID值，而`imageable_type`列将包含父模型的类名。 Eloquent使用`imageable_type`列来确定在访问`imageable`关系时返回父模型的哪种“类型”。在这种情况下，该列将包含`App\Models\Post`或`App\Models\User`。

<a name="one-to-one-polymorphic-model-structure"></a>
#### 模型结构

接下来，让我们检查一下构建这种关系所需的模型定义：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphTo;

class Image extends Model
{
    /**
     * Get the parent imageable model (user or post).
     */
    public function imageable(): MorphTo
    {
        return $this->morphTo();
    }
}

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphOne;

class Post extends Model
{
    /**
     * Get the post's image.
     */
    public function image(): MorphOne
    {
        return $this->morphOne(Image::class, 'imageable');
    }
}

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphOne;

class User extends Model
{
    /**
     * Get the user's image.
     */
    public function image(): MorphOne
    {
        return $this->morphOne(Image::class, 'imageable');
    }
}
```

<a name="one-to-one-polymorphic-retrieving-the-relationship"></a>
#### 检索关系

定义数据库表和模型后，您可以通过模型访问关系。例如，要检索帖子的图像，我们可以访问`image`动态关系属性：

```php
use App\Models\Post;

$post = Post::find(1);

$image = $post->image;
```

您可以通过访问执行调用`morphTo`的方法名称来检索多态模型的父级。在这种情况下，这就是`Image`模型上的`imageable`方法。因此，我们将访问该方法作为动态关系属性：

```php
use App\Models\Image;

$image = Image::find(1);

$imageable = $image->imageable;
```

`Image`模型上的`imageable`关系将返回`Post`或`User`实例，具体取决于哪种类型的模型拥有图像。

<a name="morph-one-to-one-key-conventions"></a>
#### 主要约定

如有必要，您可以指定多态子模型使用的“id”和“type”列的名称。如果这样做，请确保始终将关系名称作为第一个参数传递给`morphTo`方法。通常，该值应与方法名称匹配，因此您可以使用PHP的`__FUNCTION__`常量：

```php
/**
 * Get the model that the image belongs to.
 */
public function imageable(): MorphTo
{
    return $this->morphTo(__FUNCTION__, 'imageable_type', 'imageable_id');
}
```

<a name="one-to-many-polymorphic-relations"></a>
### 一对多（多态）

<a name="one-to-many-polymorphic-table-structure"></a>
#### 表结构

一对多多态关系类似于典型的一对多关系；但是，使用单个关联，子模型可以属于多种类型的模型。例如，假设您的应用程序的用户可以对帖子和视频进行“评论”。使用多态关系，您可以使用单个`comments`表来包含帖子和视频的评论。首先，让我们检查一下建立这种关系所需的表结构：

```text
posts
    id - integer
    title - string
    body - text

videos
    id - integer
    title - string
    url - string

comments
    id - integer
    body - text
    commentable_type - string
    commentable_id - integer
```

<a name="one-to-many-polymorphic-model-structure"></a>
#### 模型结构

接下来，让我们检查一下构建这种关系所需的模型定义：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphTo;

class Comment extends Model
{
    /**
     * Get the parent commentable model (post or video).
     */
    public function commentable(): MorphTo
    {
        return $this->morphTo();
    }
}

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphMany;

class Post extends Model
{
    /**
     * Get all of the post's comments.
     */
    public function comments(): MorphMany
    {
        return $this->morphMany(Comment::class, 'commentable');
    }
}

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphMany;

class Video extends Model
{
    /**
     * Get all of the video's comments.
     */
    public function comments(): MorphMany
    {
        return $this->morphMany(Comment::class, 'commentable');
    }
}
```

<a name="one-to-many-polymorphic-retrieving-the-relationship"></a>
#### 检索关系

定义数据库表和模型后，您可以通过模型的动态关系属性访问关系。例如，要访问某个帖子的所有评论，我们可以使用`comments`动态属性：

```php
use App\Models\Post;

$post = Post::find(1);

foreach ($post->comments as $comment) {
    // ...
}
```

您还可以通过访问执行调用`morphTo`的方法的名称来检索多态子模型的父模型。在这种情况下，这就是`Comment`模型上的`commentable`方法。因此，我们将访问该方法作为动态关系属性，以便访问评论的父模型：

```php
use App\Models\Comment;

$comment = Comment::find(1);

$commentable = $comment->commentable;
```

`Comment`模型上的`commentable`关系将返回`Post`或`Video`实例，具体取决于注释的父模型的类型。

<a name="polymorphic-automatically-hydrating-parent-models-on-children"></a>
#### 自动为儿童补水父母模型

即使使用Eloquent预加载，如果您在循环子模型时尝试从子模型访问父模型，也可能会出现“N + 1”查询问题：

```php
$posts = Post::with('comments')->get();

foreach ($posts as $post) {
    foreach ($post->comments as $comment) {
        echo $comment->commentable->title;
    }
}
```

在上面的示例中，引入了“N + 1”查询问题，因为即使为每个`Post`模型预加载注释，Eloquent也不会自动在每个子`Comment`模型上填充父`Post`。

如果您希望Eloquent自动将父模型填充到子模型上，则可以在定义`morphMany`关系时调用`chaperone`方法：

```php
class Post extends Model
{
    /**
     * Get all of the post's comments.
     */
    public function comments(): MorphMany
    {
        return $this->morphMany(Comment::class, 'commentable')->chaperone();
    }
}
```

或者，如果您想在运行时选择自动父级填充作用，您可以在预加载关系时调用`chaperone`模型：

```php
use App\Models\Post;

$posts = Post::with([
    'comments' => fn ($comments) => $comments->chaperone(),
])->get();
```

<a name="one-of-many-polymorphic-relations"></a>
### 众多之一（多态）

有时，一个模型可能有许多相关模型，但您希望轻松检索关系的“最新”或“最旧”相关模型。例如，一个`User`模型可能与许多`Image`模型相关，但您想要定义一种便捷的方式来与用户上传的最新图像进行交互。您可以使用`morphOne`关系类型结合`ofMany`方法来完成此操作：

```php
/**
 * Get the user's most recent image.
 */
public function latestImage(): MorphOne
{
    return $this->morphOne(Image::class, 'imageable')->latestOfMany();
}
```

同样，您可以定义一个方法来检索关系的“最旧”或第一个相关模型：

```php
/**
 * Get the user's oldest image.
 */
public function oldestImage(): MorphOne
{
    return $this->morphOne(Image::class, 'imageable')->oldestOfMany();
}
```

默认情况下，`latestOfMany`和`oldestOfMany`方法将根据模型的主键检索最新或最旧的相关模型，该主键必须可排序。但是，有时您可能希望使用不同的排序标准从较大的关系中检索单个模型。

例如，使用`ofMany`方法，您可以检索用户最“喜欢”的图像。 `ofMany`方法接受可排序列作为其第一个参数，以及在查询相关模型时应用哪个聚合函数（`min`或`max`）：

```php
/**
 * Get the user's most popular image.
 */
public function bestImage(): MorphOne
{
    return $this->morphOne(Image::class, 'imageable')->ofMany('likes', 'max');
}
```

> [!NOTE]
> 可以构建更高级的“众多之一”关系。欲了解更多信息，请咨询[有许多文档之一](#advanced-has-one-of-many-relationships)。

<a name="many-to-many-polymorphic-relations"></a>
### 多对多（多态）

<a name="many-to-many-polymorphic-table-structure"></a>
#### 表结构

多对多多态关系比“变形一”和“变形多”关系稍微复杂一些。例如，`Post`模型和`Video`模型可以与`Tag`模型共享多态关系。在这种情况下使用多对多多态关系将允许您的应用程序拥有一个可能与帖子或视频关联的唯一标签表。首先，让我们检查一下建立这种关系所需的表结构：

```text
posts
    id - integer
    name - string

videos
    id - integer
    name - string

tags
    id - integer
    name - string

taggables
    tag_id - integer
    taggable_type - string
    taggable_id - integer
```

> [!NOTE]
> 在深入研究多态多对多关系之前，您可能会从阅读典型[多对多关系](#many-to-many)的文档中受益。

<a name="many-to-many-polymorphic-model-structure"></a>
#### 模型结构

接下来，我们准备定义模型上的关系。 `Post`和`Video`模型都将包含`tags`方法，该方法调用基础Eloquent模型类提供的`morphToMany`方法。

`morphToMany`方法接受相关模型的名称以及“关系名称”。根据我们分配给中间表名称及其包含的键的名称，我们将这种关系称为“可标记”：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

class Post extends Model
{
    /**
     * Get all of the tags for the post.
     */
    public function tags(): MorphToMany
    {
        return $this->morphToMany(Tag::class, 'taggable');
    }
}
```

<a name="many-to-many-polymorphic-defining-the-inverse-of-the-relationship"></a>
#### 定义倒数关系

接下来，在`Tag`模型上，您应该为其每个可能的父模型定义一个方法。所以，在这个例子中，我们将定义一个`posts`方法和一个`videos`方法。这两个方法都应该返回`morphedByMany`方法的结果。

`morphedByMany`方法接受相关模型的名称以及“关系名称”。根据我们分配给中间表名称及其包含的键的名称，我们将这种关系称为“可标记”：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

class Tag extends Model
{
    /**
     * Get all of the posts that are assigned this tag.
     */
    public function posts(): MorphToMany
    {
        return $this->morphedByMany(Post::class, 'taggable');
    }

    /**
     * Get all of the videos that are assigned this tag.
     */
    public function videos(): MorphToMany
    {
        return $this->morphedByMany(Video::class, 'taggable');
    }
}
```

<a name="many-to-many-polymorphic-retrieving-the-relationship"></a>
#### 检索关系

定义数据库表和模型后，您可以通过模型访问关系。例如，要访问帖子的所有标签，您可以使用`tags`动态关系属性：

```php
use App\Models\Post;

$post = Post::find(1);

foreach ($post->tags as $tag) {
    // ...
}
```

您可以通过访问执行调用`morphedByMany`的方法的名称，从多态子模型中检索多态关系的父级。本例中，即`Tag`模型上的`posts`或`videos`方法：

```php
use App\Models\Tag;

$tag = Tag::find(1);

foreach ($tag->posts as $post) {
    // ...
}

foreach ($tag->videos as $video) {
    // ...
}
```

<a name="custom-polymorphic-types"></a>
### 自定义多态类型

默认情况下，Laravel将使用完全限定的类名来存储相关模型的“类型”。例如，在上面的一对多关系示例中，`Comment`模型可能属于`Post`或`Video`模型，默认的`commentable_type`将分别是`App\Models\Post`或`App\Models\Video`。但是，您可能希望将这些值与应用程序的内部结构分离。

例如，我们可以使用`post`和`video`等简单的字符串，而不是使用模型名称作为“类型”。通过这样做，即使模型被重命名，我们数据库中的多态“类型”列值也将保持有效：

```php
use Illuminate\Database\Eloquent\Relations\Relation;

Relation::enforceMorphMap([
    'post' => 'App\Models\Post',
    'video' => 'App\Models\Video',
]);
```

如果您愿意，您可以在`App\Providers\AppServiceProvider`类的`boot`方法中调用`enforceMorphMap`方法，或者创建一个单独的服务提供者。

您可以使用模型的`getMorphClass`方法在运行时确定给定模型的变形别名。相反，您可以使用`Relation::getMorphedModel`方法确定与变形别名关联的完全限定类名：

```php
use Illuminate\Database\Eloquent\Relations\Relation;

$alias = $post->getMorphClass();

$class = Relation::getMorphedModel($alias);
```

> [!WARNING]
> 将“变形贴图”添加到现有应用程序时，数据库中仍包含完全限定类的每个可变形的`*_type`列值都需要转换为其“贴图”名称。

<a name="dynamic-relationships"></a>
### 动态关系

您可以使用`resolveRelationUsing`方法在运行时定义Eloquent模型之间的关系。虽然通常不推荐用于正常应用程序开发，但在开发Laravel包时这有时可能很有用。

`resolveRelationUsing`方法接受所需的关系名称作为其第一个参数。传递给该方法的第二个参数应该是一个接受模型实例并返回有效的Eloquent关系定义的闭包。通常，您应该在[服务提供商](/docs/{{version}}/providers)的引导方法中配置动态关系：

```php
use App\Models\Order;
use App\Models\Customer;

Order::resolveRelationUsing('customer', function (Order $orderModel) {
    return $orderModel->belongsTo(Customer::class, 'customer_id');
});
```

> [!WARNING]
> 定义动态关系时，始终为Eloquent关系方法提供显式键名参数。

<a name="querying-relations"></a>
## 查询关系

由于所有Eloquent关系都是通过方法定义的，因此您可以调用这些方法来获取关系的实例，而无需实际执行查询来加载相关模型。此外，所有类型的Eloquent关系也充当[查询构建器](/docs/{{version}}/queries)，允许您在最终对数据库执行 SQL 查询之前继续将约束链接到关系查询上。

例如，想象一个博客应用程序，其中`User`模型有许多关联的`Post`模型：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

class User extends Model
{
    /**
     * Get all of the posts for the user.
     */
    public function posts(): HasMany
    {
        return $this->hasMany(Post::class);
    }
}
```

您可以查询`posts`关系并向该关系添加额外的约束，如下所示：

```php
use App\Models\User;

$user = User::find(1);

$user->posts()->where('active', 1)->get();
```

您可以对关系使用任何Laravel [查询建造者的](/docs/{{version}}/queries)方法，因此请务必浏览查询构建器文档以了解所有可用的方法。

<a name="chaining-orwhere-clauses-after-relationships"></a>
#### 关系后链接`orWhere`子句

如上面的示例所示，您可以在查询关系时自由地向关系添加其他约束。但是，将`orWhere`子句链接到关系时要小心，因为`orWhere`子句将在与关系约束相同的级别进行逻辑分组：

```php
$user->posts()
    ->where('active', 1)
    ->orWhere('votes', '>=', 100)
    ->get();
```

上面的示例将生成以下 SQL。如您所见，`or`子句指示查询返回投票数超过 100 的_any_帖子。查询不再局限于特定用户：

```sql
select *
from posts
where user_id = ? and active = 1 or votes >= 100
```

大多数情况下，应该使用[逻辑组](/docs/{{version}}/queries#logical-grouping)将条件检查分组在括号之间：

```php
use Illuminate\Database\Eloquent\Builder;

$user->posts()
    ->where(function (Builder $query) {
        return $query->where('active', 1)
            ->orWhere('votes', '>=', 100);
    })
    ->get();
```

上面的示例将生成以下 SQL。请注意，逻辑分组已对约束进行了正确分组，并且查询仍然受限于特定用户：

```sql
select *
from posts
where user_id = ? and (active = 1 or votes >= 100)
```

<a name="relationship-methods-vs-dynamic-properties"></a>
### 关系方法与动态属性

如果您不需要向Eloquent关系查询添加额外的约束，您可以像访问属性一样访问该关系。例如，继续使用我们的`User`和`Post`示例模型，我们可以访问用户的所有帖子，如下所示：

```php
use App\Models\User;

$user = User::find(1);

foreach ($user->posts as $post) {
    // ...
}
```

动态关系属性执行“延迟加载”，这意味着它们只会在您实际访问它们时加载它们的关系数据。因此，开发人员经常使用[预加载](#eager-loading)来预加载他们知道在加载模型后将访问的关系。预加载显着减少了加载模型关系时必须执行的 SQL 查询。

<a name="querying-relationship-existence"></a>
### 查询关系是否存在

检索模型记录时，您可能希望根据关系的存在来限制结果。例如，假设您想要检索至少包含一条评论的所有博客文章。为此，您可以将关系的名称传递给`has`和`orHas`方法：

```php
use App\Models\Post;

// Retrieve all posts that have at least one comment...
$posts = Post::has('comments')->get();
```

您还可以指定运算符和计数值以进一步自定义查询：

```php
// Retrieve all posts that have three or more comments...
$posts = Post::has('comments', '>=', 3)->get();
```

嵌套的`has`语句可以使用“点”表示法构建。例如，您可以检索至少有一条评论且至少有一张图片的所有帖子：

```php
// Retrieve posts that have at least one comment with images...
$posts = Post::has('comments.images')->get();
```

如果您需要更强大的功能，您可以使用`whereHas`和`orWhereHas`方法为您的`has`查询定义额外的查询约束，例如检查评论的内容：

```php
use Illuminate\Database\Eloquent\Builder;

// Retrieve posts with at least one comment containing words like code%...
$posts = Post::whereHas('comments', function (Builder $query) {
    $query->where('content', 'like', 'code%');
})->get();

// Retrieve posts with at least ten comments containing words like code%...
$posts = Post::whereHas('comments', function (Builder $query) {
    $query->where('content', 'like', 'code%');
}, '>=', 10)->get();
```

> [!WARNING]
> Eloquent目前不支持跨数据库查询关系是否存在。这些关系必须存在于同一数据库中。

<a name="many-to-many-relationship-existence-queries"></a>
#### 多对多关系存在查询

`whereAttachedTo`方法可用于查询与模型或模型集合具有多对多附件的模型：

```php
$users = User::whereAttachedTo($role)->get();
```

您还可以为`whereAttachedTo`方法提供[收藏](/docs/{{version}}/eloquent-collections)实例。这样做时，Laravel将检索附加到集合中任何模型的模型：

```php
$tags = Tag::whereLike('name', '%laravel%')->get();

$posts = Post::whereAttachedTo($tags)->get();
```

<a name="inline-relationship-existence-queries"></a>
#### 内联关系存在查询

如果您想通过关系查询附加单个、简单的where条件来查询关系是否存在，您可能会发现使用`whereRelation`、`orWhereRelation`、`whereMorphRelation`和`orWhereMorphRelation`方法更方便。例如，我们可以查询所有有未批准评论的帖子：

```php
use App\Models\Post;

$posts = Post::whereRelation('comments', 'is_approved', false)->get();
```

当然，就像调用查询构建器的`where`方法一样，你也可以指定一个运算符：

```php
$posts = Post::whereRelation(
    'comments', 'created_at', '>=', now()->minus(hours: 1)
)->get();
```

<a name="querying-relationship-absence"></a>
### 查询关系缺席

检索模型记录时，您可能希望根据不存在关系来限制结果。例如，假设您想要检索所有**没有**有任何评论的博客文章。为此，您可以将关系的名称传递给`doesntHave`和`orDoesntHave`方法：

```php
use App\Models\Post;

$posts = Post::doesntHave('comments')->get();
```

如果您需要更强大的功能，您可以使用`whereDoesntHave`和`orWhereDoesntHave`方法为您的`doesntHave`查询添加额外的查询约束，例如检查评论的内容：

```php
use Illuminate\Database\Eloquent\Builder;

$posts = Post::whereDoesntHave('comments', function (Builder $query) {
    $query->where('content', 'like', 'code%');
})->get();
```

您可以使用“点”表示法对嵌套关系执行查询。例如，以下查询将检索所有没有评论的帖子以及有评论但没有评论来自被禁止用户的帖子：

```php
use Illuminate\Database\Eloquent\Builder;

$posts = Post::whereDoesntHave('comments.author', function (Builder $query) {
    $query->where('banned', 1);
})->get();
```

<a name="querying-morph-to-relationships"></a>
### 查询变形关系

要查询是否存在“变形为”关系，可以使用`whereHasMorph`和`whereDoesntHaveMorph`方法。这些方法接受关系的名称作为它们的第一个参数。接下来，这些方法接受您希望包含在查询中的相关模型的名称。最后，您可以提供一个自定义关系查询的闭包：

```php
use App\Models\Comment;
use App\Models\Post;
use App\Models\Video;
use Illuminate\Database\Eloquent\Builder;

// Retrieve comments associated to posts or videos with a title like code%...
$comments = Comment::whereHasMorph(
    'commentable',
    [Post::class, Video::class],
    function (Builder $query) {
        $query->where('title', 'like', 'code%');
    }
)->get();

// Retrieve comments associated to posts with a title not like code%...
$comments = Comment::whereDoesntHaveMorph(
    'commentable',
    Post::class,
    function (Builder $query) {
        $query->where('title', 'like', 'code%');
    }
)->get();
```

您有时可能需要根据相关多态模型的“类型”添加查询约束。传递给`whereHasMorph`方法的闭包可以接收`$type`值作为其第二个参数。此参数允许您检查正在构建的查询的“类型”：

```php
use Illuminate\Database\Eloquent\Builder;

$comments = Comment::whereHasMorph(
    'commentable',
    [Post::class, Video::class],
    function (Builder $query, string $type) {
        $column = $type === Post::class ? 'content' : 'title';

        $query->where($column, 'like', 'code%');
    }
)->get();
```

有时您可能想要查询“变形为”关系的父级的子级。您可以使用`whereMorphedTo`和`whereNotMorphedTo`方法来完成此操作，这将自动确定给定模型的正确变形类型映射。这些方法接受`morphTo`关系的名称作为其第一个参数，并将相关的父模型作为其第二个参数：

```php
$comments = Comment::whereMorphedTo('commentable', $post)
    ->orWhereMorphedTo('commentable', $video)
    ->get();
```

<a name="querying-all-morph-to-related-models"></a>
#### 查询所有相关模型

您可以提供`*`作为通配符值，而不是传递可能的多态模型的数组。这将指示Laravel从数据库中检索所有可能的多态类型。 Laravel为了执行此操作将执行附加查询：

```php
use Illuminate\Database\Eloquent\Builder;

$comments = Comment::whereHasMorph('commentable', '*', function (Builder $query) {
    $query->where('title', 'like', 'foo%');
})->get();
```

<a name="aggregating-related-models"></a>
## 聚合相关模型

<a name="counting-related-models"></a>
### 计算相关模型

有时，您可能想要计算给定关系的相关模型的数量，而不实际加载模型。为此，您可以使用`withCount`方法。 `withCount`方法将在生成的模型上放置`{relation}_count`属性：

```php
use App\Models\Post;

$posts = Post::withCount('comments')->get();

foreach ($posts as $post) {
    echo $post->comments_count;
}
```

通过将数组传递给`withCount`方法，您可以为多个关系添加“计数”，并为查询添加额外的约束：

```php
use Illuminate\Database\Eloquent\Builder;

$posts = Post::withCount(['votes', 'comments' => function (Builder $query) {
    $query->where('content', 'like', 'code%');
}])->get();

echo $posts[0]->votes_count;
echo $posts[0]->comments_count;
```

您还可以为关系计数结果设置别名，从而允许对同一关系进行多次计数：

```php
use Illuminate\Database\Eloquent\Builder;

$posts = Post::withCount([
    'comments',
    'comments as pending_comments_count' => function (Builder $query) {
        $query->where('approved', false);
    },
])->get();

echo $posts[0]->comments_count;
echo $posts[0]->pending_comments_count;
```

<a name="deferred-count-loading"></a>
#### 延迟计数加载

使用`loadCount`方法，您可以在检索到父模型后加载关系计数：

```php
$book = Book::first();

$book->loadCount('genres');
```

如果您需要对计数查询设置额外的查询约束，您可以传递一个由您希望计数的关系作为键控的数组。数组值应该是接收查询构建器实例的闭包：

```php
$book->loadCount(['reviews' => function (Builder $query) {
    $query->where('rating', 5);
}]);
```

<a name="relationship-counting-and-custom-select-statements"></a>
#### 关系计数和自定义选择语句

如果您将`withCount`与`select`语句组合，请确保在`select`方法之后调用`withCount`：

```php
$posts = Post::select(['title', 'body'])
    ->withCount('comments')
    ->get();
```

<a name="other-aggregate-functions"></a>
### 其他聚合函数

Eloquent除了`withCount`方法外，还提供`withMin`、`withMax`、`withAvg`、`withSum`、`withExists`方法。这些方法将在生成的模型上放置`{relation}_{function}_{column}`属性：

```php
use App\Models\Post;

$posts = Post::withSum('comments', 'votes')->get();

foreach ($posts as $post) {
    echo $post->comments_sum_votes;
}
```

如果您希望使用其他名称访问聚合函数的结果，您可以指定您自己的别名：

```php
$posts = Post::withSum('comments as total_comments', 'votes')->get();

foreach ($posts as $post) {
    echo $post->total_comments;
}
```

与`loadCount`方法一样，这些方法的延迟版本也可用。这些额外的聚合操作可以在已经检索到的Eloquent模型上执行：

```php
$post = Post::first();

$post->loadSum('comments', 'votes');
```

如果您将这些聚合方法与`select`语句组合在一起，请确保在`select`方法之后调用聚合方法：

```php
$posts = Post::select(['title', 'body'])
    ->withExists('comments')
    ->get();
```

<a name="counting-related-models-on-morph-to-relationships"></a>
### 计算 Morph To 关系上的相关模型

如果您想立即加载“变形为”关系，以及该关系可能返回的各种实体的相关模型计数，您可以结合使用`with`方法和`morphTo`关系的`morphWithCount`方法。

在这个例子中，我们假设`Photo`和`Post`个模型可以创建`ActivityFeed`个模型。我们假设`ActivityFeed`模型定义了一个名为`parentable`的“变形”关系，它允许我们检索给定`ActivityFeed`实例的父`Photo`或`Post`模型。另外，我们假设`Photo`个模型“有很多”`Tag`个模型，而`Post`个模型“有很多”`Comment`个模型。

现在，假设我们想要检索`ActivityFeed`个实例并为每个`ActivityFeed`个实例预加载`parentable`个父模型。此外，我们希望检索与每张父照片关联的标签数量以及与每张父帖子关联的评论数量：

```php
use Illuminate\Database\Eloquent\Relations\MorphTo;

$activities = ActivityFeed::with([
    'parentable' => function (MorphTo $morphTo) {
        $morphTo->morphWithCount([
            Photo::class => ['tags'],
            Post::class => ['comments'],
        ]);
    }])->get();
```

<a name="morph-to-deferred-count-loading"></a>
#### 延迟计数加载

假设我们已经检索了一组`ActivityFeed`模型，现在我们想要加载与活动源关联的各种`parentable`模型的嵌套关系计数。您可以使用`loadMorphCount`方法来实现：

```php
$activities = ActivityFeed::with('parentable')->get();

$activities->loadMorphCount('parentable', [
    Photo::class => ['tags'],
    Post::class => ['comments'],
]);
```

<a name="eager-loading"></a>
## 预加载

当访问Eloquent关系作为属性时，相关模型是“延迟加载”的。这意味着在您首次访问该属性之前，关系数据并未实际加载。然而，Eloquent可以在查询父模型时“预加载”关系。预加载缓解了“N+1”查询问题。为了说明 N + 1 查询问题，请考虑“属于”`Author`模型的`Book`模型：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Book extends Model
{
    /**
     * Get the author that wrote the book.
     */
    public function author(): BelongsTo
    {
        return $this->belongsTo(Author::class);
    }
}
```

现在，让我们检索所有书籍及其作者：

```php
use App\Models\Book;

$books = Book::all();

foreach ($books as $book) {
    echo $book->author->name;
}
```

该循环将执行一个查询来检索数据库表中的所有书籍，然后对每本书执行另一个查询以检索该书的作者。因此，如果我们有 25 本书，上面的代码将运行 26 个查询：一个针对原始书籍，另外 25 个查询用于检索每本书的作者。

值得庆幸的是，我们可以使用预先加载将这个操作减少到只有两个查询。在构建查询时，您可以使用`with`方法指定应该预先加载哪些关系：

```php
$books = Book::with('author')->get();

foreach ($books as $book) {
    echo $book->author->name;
}
```

对于此操作，仅执行两个查询 - 一个查询用于检索所有书籍，一个查询用于检索所有书籍的所有作者：

```sql
select * from books

select * from authors where id in (1, 2, 3, 4, 5, ...)
```

<a name="eager-loading-multiple-relationships"></a>
#### 渴望加载多个关系

有时您可能需要预加载几种不同的关系。为此，只需将一个关系数组传递给`with`方法即可：

```php
$books = Book::with(['author', 'publisher'])->get();
```

<a name="nested-eager-loading"></a>
#### 嵌套预加载

要预先加载关系的关系，您可以使用“点”语法。例如，让我们预加载该书的所有作者以及作者的所有个人联系人：

```php
$books = Book::with('author.contacts')->get();
```

或者，您可以通过向`with`方法提供嵌套数组来指定嵌套的预加载关系，这在预加载多个嵌套关系时会很方便：

```php
$books = Book::with([
    'author' => [
        'contacts',
        'publisher',
    ],
])->get();
```

<a name="nested-eager-loading-morphto-relationships"></a>
#### 嵌套预加载`morphTo`关系

如果您想立即加载`morphTo`关系，以及该关系可能返回的各个实体上的嵌套关系，您可以将`with`方法与`morphTo`关系的`morphWith`方法结合使用。为了帮助说明此方法，让我们考虑以下模型：

```php
<?php

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphTo;

class ActivityFeed extends Model
{
    /**
     * Get the parent of the activity feed record.
     */
    public function parentable(): MorphTo
    {
        return $this->morphTo();
    }
}
```

在这个例子中，我们假设`Event`、`Photo`和`Post`模型可以创建`ActivityFeed`个模型。另外，我们假设`Event`个模型属于`Calendar`个模型，`Photo`个模型与`Tag`个模型相关联，`Post`个模型属于`Author`个模型。

使用这些模型定义和关系，我们可以检索`ActivityFeed`个模型实例并立即加载所有`parentable`个模型及其各自的嵌套关系：

```php
use Illuminate\Database\Eloquent\Relations\MorphTo;

$activities = ActivityFeed::query()
    ->with(['parentable' => function (MorphTo $morphTo) {
        $morphTo->morphWith([
            Event::class => ['calendar'],
            Photo::class => ['tags'],
            Post::class => ['author'],
        ]);
    }])->get();
```

<a name="eager-loading-specific-columns"></a>
#### 预加载特定列

您可能并不总是需要所检索的关系中的每一列。因此，Eloquent允许您指定要检索关系的哪些列：

```php
$books = Book::with('author:id,name,book_id')->get();
```

> [!WARNING]
> 使用此功能时，您应始终在要检索的列列表中包含`id`列和任何相关的外键列。

<a name="eager-loading-by-default"></a>
#### 默认情况下预加载

有时您可能希望在检索模型时始终加载一些关系。为此，您可以在模型上定义一个`$with`属性：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class Book extends Model
{
    /**
     * The relationships that should always be loaded.
     *
     * @var array
     */
    protected $with = ['author'];

    /**
     * Get the author that wrote the book.
     */
    public function author(): BelongsTo
    {
        return $this->belongsTo(Author::class);
    }

    /**
     * Get the genre of the book.
     */
    public function genre(): BelongsTo
    {
        return $this->belongsTo(Genre::class);
    }
}
```

如果您想从单个查询的`$with`属性中删除一项，可以使用`without`方法：

```php
$books = Book::without('author')->get();
```

如果您想覆盖单个查询的`$with`属性中的所有项目，您可以使用`withOnly`方法：

```php
$books = Book::withOnly('genre')->get();
```

<a name="constraining-eager-loads"></a>
### 限制预加载

有时，您可能希望预先加载关系，但也为预先加载查询指定附加查询条件。您可以通过将关系数组传递给`with`方法来实现此目的，其中数组键是关系名称，数组值是一个闭包，它为预先加载查询添加了额外的约束：

```php
use App\Models\User;

$users = User::with(['posts' => function ($query) {
    $query->where('title', 'like', '%code%');
}])->get();
```

在此示例中，Eloquent只会预加载帖子的`title`列包含单词`code`的帖子。您可以调用其他[查询生成器](/docs/{{version}}/queries)个方法来进一步自定义预加载操作：

```php
$users = User::with(['posts' => function ($query) {
    $query->orderBy('created_at', 'desc');
}])->get();
```

<a name="constraining-eager-loading-of-morph-to-relationships"></a>
#### 限制`morphTo`关系的热切加载

如果您急于加载`morphTo`关系，Eloquent将运行多个查询来获取每种类型的相关模型。您可以使用`MorphTo`关系的`constrain`方法为每个查询添加额外的约束：

```php
use Illuminate\Database\Eloquent\Relations\MorphTo;

$comments = Comment::with(['commentable' => function (MorphTo $morphTo) {
    $morphTo->constrain([
        Post::class => function ($query) {
            $query->whereNull('hidden_at');
        },
        Video::class => function ($query) {
            $query->where('type', 'educational');
        },
    ]);
}])->get();
```

在此示例中，Eloquent只会预加载尚未隐藏的帖子和`type`值为“教育”的视频。

<a name="constraining-eager-loads-with-relationship-existence"></a>
#### 通过关系的存在来限制渴望的负载

有时您可能会发现自己需要检查关系是否存在，同时根据相同条件加载关系。例如，您可能希望仅检索具有与给定查询条件匹配的子`Post`个模型的`User`个模型，同时也急切地加载匹配的帖子。您可以使用`withWhereHas`方法来完成此操作：

```php
use App\Models\User;

$users = User::withWhereHas('posts', function ($query) {
    $query->where('featured', true);
})->get();
```

<a name="lazy-eager-loading"></a>
### 延迟预加载

有时，您可能需要在检索父模型后立即加载关系。例如，如果您需要动态决定是否加载相关模型，这可能很有用：

```php
use App\Models\Book;

$books = Book::all();

if ($condition) {
    $books->load('author', 'publisher');
}
```

如果您需要对预加载查询设置额外的查询约束，您可以传递一个由您希望加载的关系作为键控的数组。数组值应该是接收查询实例的闭包实例：

```php
$author->load(['books' => function ($query) {
    $query->orderBy('published_date', 'asc');
}]);
```

要仅在关系尚未加载时加载关系，请使用`loadMissing`方法：

```php
$book->loadMissing('author');
```

<a name="nested-lazy-eager-loading-morphto"></a>
#### 嵌套延迟预加载和`morphTo`

如果您想立即加载`morphTo`关系，以及该关系可能返回的各种实体上的嵌套关系，您可以使用`loadMorph`方法。

此方法接受`morphTo`关系的名称作为其第一个参数，并接受模型/关系对的数组作为其第二个参数。为了帮助说明此方法，让我们考虑以下模型：

```php
<?php

use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphTo;

class ActivityFeed extends Model
{
    /**
     * Get the parent of the activity feed record.
     */
    public function parentable(): MorphTo
    {
        return $this->morphTo();
    }
}
```

在这个例子中，我们假设`Event`、`Photo`和`Post`模型可以创建`ActivityFeed`个模型。另外，我们假设`Event`个模型属于`Calendar`个模型，`Photo`个模型与`Tag`个模型相关联，`Post`个模型属于`Author`个模型。

使用这些模型定义和关系，我们可以检索`ActivityFeed`个模型实例并立即加载所有`parentable`个模型及其各自的嵌套关系：

```php
$activities = ActivityFeed::with('parentable')
    ->get()
    ->loadMorph('parentable', [
        Event::class => ['calendar'],
        Photo::class => ['tags'],
        Post::class => ['author'],
    ]);
```

<a name="automatic-eager-loading"></a>
### 自动预加载

很多情况下，Laravel可以自动预加载您访问的关系。要启用自动预加载，您应该在应用程序的`AppServiceProvider`的`boot`方法中调用`Model::automaticallyEagerLoadRelationships`方法：

```php
use Illuminate\Database\Eloquent\Model;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Model::automaticallyEagerLoadRelationships();
}
```

启用此功能后，Laravel将尝试自动加载您访问的任何先前未加载的关系。例如，考虑以下场景：

```php
use App\Models\User;

$users = User::all();

foreach ($users as $user) {
    foreach ($user->posts as $post) {
        foreach ($post->comments as $comment) {
            echo $comment->content;
        }
    }
}
```

通常，上面的代码将为每个用户执行查询以检索他们的帖子，并为每个帖子执行查询以检索其评论。然而，当`automaticallyEagerLoadRelationships`功能已启用时，当您尝试访问任何检索到的用户的帖子时，Laravel将自动[惰性预加载](#lazy-eager-loading)用户集合中所有用户的帖子。同样，当您尝试访问任何检索到的帖子的评论时，最初检索到的所有帖子的所有评论都将被延迟加载。

如果您不想全局启用自动预加载，您仍然可以通过调用集合上的`withRelationshipAutoloading`方法来为单个Eloquent集合实例启用此功能：

```php
$users = User::where('vip', true)->get();

return $users->withRelationshipAutoloading();
```

<a name="preventing-lazy-loading"></a>
### 防止延迟加载

如前所述，预加载关联通常能显著提升应用性能。如需始终禁止延迟加载关联，可以让Laravel执行这一限制。通常在应用的`AppServiceProvider`类的`boot`方法中，调用Eloquent模型基类提供的`preventLazyLoading`方法。

`preventLazyLoading`方法接受一个可选的布尔参数，指示是否应阻止延迟加载。例如，您可能希望仅在非生产环境中禁用延迟加载，以便即使生产代码中意外存在延迟加载关系，您的生产环境也将继续正常运行：

```php
use Illuminate\Database\Eloquent\Model;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Model::preventLazyLoading(! $this->app->isProduction());
}
```

防止延迟加载后，当您的应用程序尝试延迟加载任何Eloquent关系时，Eloquent将抛出`Illuminate\Database\LazyLoadingViolationException`异常。

您可以使用`handleLazyLoadingViolationUsing`方法自定义延迟加载违规的行为。例如，使用此方法，您可以指示仅记录延迟加载违规，而不是通过异常中断应用程序的执行：

```php
Model::handleLazyLoadingViolationUsing(function (Model $model, string $relation) {
    $class = $model::class;

    info("Attempted to lazy load [{$relation}] on model [{$class}].");
});
```

<a name="inserting-and-updating-related-models"></a>
## 插入和更新相关模型

<a name="the-save-method"></a>
### `save`方法

Eloquent提供了向关系添加新模型的便捷方法。例如，也许您需要向帖子添加新评论。您可以使用关系的`save`方法插入注释，而不是在`Comment`模型上手动设置`post_id`属性：

```php
use App\Models\Comment;
use App\Models\Post;

$comment = new Comment(['message' => 'A new comment.']);

$post = Post::find(1);

$post->comments()->save($comment);
```

请注意，我们没有将`comments`关系作为动态属性来访问。相反，我们调用`comments`方法来获取关系的实例。 `save`方法会自动将适当的`post_id`值添加到新的`Comment`模型中。

如果需要保存多个相关模型，可以使用`saveMany`方法：

```php
$post = Post::find(1);

$post->comments()->saveMany([
    new Comment(['message' => 'A new comment.']),
    new Comment(['message' => 'Another new comment.']),
]);
```

`save`和`saveMany`方法将持久化给定的模型实例，但不会将新持久化的模型添加到已加载到父模型上的任何内存中关系中。如果您打算在使用`save`或`saveMany`方法后访问关系，您不妨使用`refresh`方法重新加载模型及其关系：

```php
$post->comments()->save($comment);

$post->refresh();

// All comments, including the newly saved comment...
$post->comments;
```

<a name="the-push-method"></a>
#### 递归保存模型和关系

如果您想`save`您的模型及其所有关联关系，您可以使用`push`方法。在此示例中，`Post`模型及其评论和评论的作者将被保存：

```php
$post = Post::find(1);

$post->comments[0]->message = 'Message';
$post->comments[0]->author->name = 'Author Name';

$post->push();
```

`pushQuietly`方法可用于保存模型及其关联关系，而不引发任何事件：

```php
$post->pushQuietly();
```

<a name="the-create-method"></a>
### `create`方法

除了`save`和`saveMany`方法之外，您还可以使用`create`方法，它接受属性数组，创建模型，并将其插入数据库。 `save`和`create`之间的区别在于，`save`接受完整的Eloquent模型实例，而`create`接受简单的PHP `array`。新创建的模型将由`create`方法返回：

```php
use App\Models\Post;

$post = Post::find(1);

$comment = $post->comments()->create([
    'message' => 'A new comment.',
]);
```

您可以使用`createMany`方法创建多个相关模型：

```php
$post = Post::find(1);

$post->comments()->createMany([
    ['message' => 'A new comment.'],
    ['message' => 'Another new comment.'],
]);
```

`createQuietly`和`createManyQuietly`方法可用于创建模型而不分派任何事件：

```php
$user = User::find(1);

$user->posts()->createQuietly([
    'title' => 'Post title.',
]);

$user->posts()->createManyQuietly([
    ['title' => 'First post.'],
    ['title' => 'Second post.'],
]);
```

您也可以使用`findOrNew`、`firstOrNew`、`firstOrCreate`、`updateOrCreate`方法至[创建和更新关系模型](/docs/{{version}}/eloquent#upserts)。

> [!NOTE]
> 在使用`create`方法之前，请务必查看[集体分配](/docs/{{version}}/eloquent#mass-assignment)文档。

<a name="updating-belongs-to-relationships"></a>
### 属于关系

如果您想将子模型分配给新的父模型，可以使用`associate`方法。在此示例中，`User`模型定义了与`Account`模型的`belongsTo`关系。这个`associate`方法将在子模型上设置外键：

```php
use App\Models\Account;

$account = Account::find(10);

$user->account()->associate($account);

$user->save();
```

要从子模型中删除父模型，可以使用`dissociate`方法。该方法会将关系的外键设置为`null`：

```php
$user->account()->dissociate();

$user->save();
```

<a name="updating-many-to-many-relationships"></a>
### 多对多关系

<a name="attaching-detaching"></a>
#### 连接/分离

Eloquent还提供了使处理多对多关系更加方便的方法。例如，假设一个用户可以拥有多个角色，一个角色可以拥有多个用户。您可以使用`attach`方法通过在关系的中间表中插入一条记录来为用户附加角色：

```php
use App\Models\User;

$user = User::find(1);

$user->roles()->attach($roleId);
```

将关系附加到模型时，您还可以传递要插入到中间表中的附加数据数组：

```php
$user->roles()->attach($roleId, ['expires' => $expires]);
```

有时可能需要删除用户的角色。要删除多对多关系记录，请使用`detach`方法。 `detach`方法将从中间表中删除相应的记录；但是，这两个模型都将保留在数据库中：

```php
// Detach a single role from the user...
$user->roles()->detach($roleId);

// Detach all roles from the user...
$user->roles()->detach();
```

为了方便起见，`attach`和`detach`也接受 ID 数组作为输入：

```php
$user = User::find(1);

$user->roles()->detach([1, 2, 3]);

$user->roles()->attach([
    1 => ['expires' => $expires],
    2 => ['expires' => $expires],
]);
```

<a name="syncing-associations"></a>
#### 同步关联

您也可以使用`sync`方法来构建多对多关联。 `sync`方法接受一个 ID 数组并放置在中间表上。任何不在给定数组中的 ID 都将从中间表中删除。因此，此操作完成后，中间表中将只存在给定数组中的 ID：

```php
$user->roles()->sync([1, 2, 3]);
```

您还可以使用 ID 传递其他中间表值：

```php
$user->roles()->sync([1 => ['expires' => true], 2, 3]);
```

如果您想为每个同步的模型ID插入相同的中间表值，您可以使用`syncWithPivotValues`方法：

```php
$user->roles()->syncWithPivotValues([1, 2, 3], ['active' => true]);
```

如果你不想分离给定数组中缺失的现有ID，你可以使用`syncWithoutDetaching`方法：

```php
$user->roles()->syncWithoutDetaching([1, 2, 3]);
```

<a name="toggling-associations"></a>
#### 切换关联

多对多关系还提供了`toggle`方法，用于“切换”给定相关模型 ID 的附件状态。如果给定的 ID 当前已附加，则它将被分离。同样，如果当前已分离，则会附加它：

```php
$user->roles()->toggle([1, 2, 3]);
```

您还可以使用 ID 传递其他中间表值：

```php
$user->roles()->toggle([
    1 => ['expires' => true],
    2 => ['expires' => true],
]);
```

<a name="transactional-pivot-operations"></a>
#### 在事务中操作中间表

上面讨论的每个透视操作还有一个`OrFail`变体（`attachOrFail`、`detachOrFail`、`syncOrFail`、`syncWithoutDetachingOrFail`和`toggleOrFail`），将操作包装在数据库事务中，以便在抛出异常时自动回滚所有更改：

```php
$user->roles()->attachOrFail([1, 2, 3]);

$user->roles()->syncOrFail([1, 2, 3]);
```

<a name="updating-a-record-on-the-intermediate-table"></a>
#### 更新中间表上的记录

如果您需要更新关系中间表中的现有行，您可以使用`updateExistingPivot`方法。此方法接受中间记录外键和要更新的属性数组：

```php
$user = User::find(1);

$user->roles()->updateExistingPivot($roleId, [
    'active' => false,
]);
```

<a name="touching-parent-timestamps"></a>
## 触摸父时间戳

当一个模型定义与另一个模型的`belongsTo`或`belongsToMany`关系时，例如`Comment`属于`Post`，当子模型更新时更新父模型的时间戳有时会很有帮助。

例如，当更新`Comment`模型时，您可能希望自动“触摸”所属模型`Post`的`updated_at`时间戳，以便将其设置为当前日期和时间。为了实现这一点，您可以在子模型上使用`Touches`属性，其中包含关系的名称，当子模型更新时，这些关系的`updated_at`时间戳应该更新：

```php
<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Touches;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

#[Touches(['post'])]
class Comment extends Model
{
    /**
     * Get the post that the comment belongs to.
     */
    public function post(): BelongsTo
    {
        return $this->belongsTo(Post::class);
    }
}
```

> [!WARNING]
> 只有使用Eloquent的`save`方法更新子模型时，父模型时间戳才会更新。
