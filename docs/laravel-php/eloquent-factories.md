# 模型工厂

- [简介](#introduction)
- [定义模型工厂](#defining-model-factories)
    - [发电工厂](#generating-factories)
    - [工厂状态](#factory-states)
    - [工厂回调](#factory-callbacks)
- [使用工厂创建模型](#creating-models-using-factories)
    - [实例化模型](#instantiating-models)
    - [持久模型](#persisting-models)
    - [序列](#sequences)
- [工厂关系](#factory-relationships)
    - [有很多关系](#has-many-relationships)
    - [属于关系](#belongs-to-relationships)
    - [多对多关系](#many-to-many-relationships)
    - [多态关系](#polymorphic-relationships)
    - [定义工厂内的关系](#defining-relationships-within-factories)
    - [回收现有的关系模型](#recycling-an-existing-model-for-relationships)

<a name="introduction"></a>
## 简介

在测试应用程序或为数据库数据填充时，您可能需要在数据库中插入一些记录。 Laravel允许您使用模型工厂为每个[Eloquent款](/docs/{{version}}/eloquent)定义一组默认属性，而不是手动指定每列的值。

要查看如何编写工厂的示例，请查看应用程序中的`database/factories/UserFactory.php`文件。该工厂包含在所有新的Laravel应用程序中，并包含以下工厂定义：

```php
namespace Database\Factories;

use Illuminate\Database\Eloquent\Factories\Factory;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Str;

/**
 * @extends \Illuminate\Database\Eloquent\Factories\Factory<\App\Models\User>
 */
class UserFactory extends Factory
{
    /**
     * The current password being used by the factory.
     */
    protected static ?string $password;

    /**
     * Define the model's default state.
     *
     * @return array<string, mixed>
     */
    public function definition(): array
    {
        return [
            'name' => fake()->name(),
            'email' => fake()->unique()->safeEmail(),
            'email_verified_at' => now(),
            'password' => static::$password ??= Hash::make('password'),
            'remember_token' => Str::random(10),
        ];
    }

    /**
     * Indicate that the model's email address should be unverified.
     */
    public function unverified(): static
    {
        return $this->state(fn (array $attributes) => [
            'email_verified_at' => null,
        ]);
    }
}
```

正如您所看到的，在最基本的形式中，工厂是扩展Laravel的工厂基类并定义`definition`方法的类。 `definition`方法返回使用工厂创建模型时应应用的默认属性值集。

通过`fake`助手，工厂可以访问[Faker](https://github.com/FakerPHP/Faker) PHP库，可以方便地生成各种随机数据进行测试和数据填充。

> [!NOTE]
> 您可以通过更新`config/app.php`配置文件中的`faker_locale`选项来更改应用程序的Faker区域设置。

<a name="defining-model-factories"></a>
## 定义模型工厂

<a name="generating-factories"></a>
### 发电工厂

创建工厂，执行`make:factory` [Artisan命令](/docs/{{version}}/artisan)：

```shell
php artisan make:factory PostFactory
```

新的工厂类将被放置在你的`database/factories`目录下。

<a name="factory-and-model-discovery-conventions"></a>
#### 模型和工厂发现约定

定义工厂后，您可以使用`Illuminate\Database\Eloquent\Factories\HasFactory`trait为模型提供的静态`factory`方法来实例化该模型的工厂实例。

`HasFactory`trait的`factory`方法将使用约定来确定该trait分配到的模型的正确工厂。具体来说，该方法将在`Database\Factories`命名空间中查找类名与模型名称匹配且后缀为`Factory`的工厂。如果这些约定不适用于您的特定应用程序或工厂，您可以向模型添加`UseFactory`属性来手动指定模型的工厂：

```php
use Illuminate\Database\Eloquent\Attributes\UseFactory;
use Database\Factories\Administration\FlightFactory;

#[UseFactory(FlightFactory::class)]
class Flight extends Model
{
    // ...
}
```

或者，你可以覆盖模型上的`newFactory`方法，直接返回模型对应工厂的实例：

```php
use Database\Factories\Administration\FlightFactory;

/**
 * Create a new factory instance for the model.
 */
protected static function newFactory()
{
    return FlightFactory::new();
}
```

然后，使用对应工厂上的`UseModel`属性来指定模型：

```php
use App\Administration\Flight;
use Illuminate\Database\Eloquent\Factories\Attributes\UseModel;
use Illuminate\Database\Eloquent\Factories\Factory;

#[UseModel(Flight::class)]
class FlightFactory extends Factory
{
    // ...
}
```

<a name="factory-states"></a>
### 工厂状态

状态操作方法允许您定义可以以任意组合应用于模型工厂的离散修改。例如，您的`Database\Factories\UserFactory`工厂可能包含`suspended`状态方法，该方法修改其默认属性值之一。

状态转换方法通常调用Laravel的工厂基类提供的`state`方法。 `state`方法接受一个闭包，该闭包将接收为工厂定义的原始属性数组，并应返回要修改的属性数组：

```php
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * Indicate that the user is suspended.
 */
public function suspended(): Factory
{
    return $this->state(function (array $attributes) {
        return [
            'account_status' => 'suspended',
        ];
    });
}
```

<a name="trashed-state"></a>
#### “废弃”状态

如果你的Eloquent模型可以是[软删除](/docs/{{version}}/eloquent#soft-deleting)，你可以调用内置的`trashed`状态方法来表明创建的模型应该已经被“软删除”了。您不需要手动定义`trashed`状态，因为它自动可供所有工厂使用：

```php
use App\Models\User;

$user = User::factory()->trashed()->create();
```

<a name="factory-callbacks"></a>
### 工厂回调

工厂回调使用`afterMaking`和`afterCreating`方法注册，并允许您在制作或创建模型后执行其他任务。您应该通过在工厂类上定义`configure`方法来注册这些回调。该方法在工厂实例化时会被Laravel自动调用：

```php
namespace Database\Factories;

use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

class UserFactory extends Factory
{
    /**
     * Configure the model factory.
     */
    public function configure(): static
    {
        return $this->afterMaking(function (User $user) {
            // ...
        })->afterCreating(function (User $user) {
            // ...
        });
    }

    // ...
}
```

您还可以在状态方法中注册工厂回调来执行特定于给定状态的其他任务：

```php
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * Indicate that the user is suspended.
 */
public function suspended(): Factory
{
    return $this->state(function (array $attributes) {
        return [
            'account_status' => 'suspended',
        ];
    })->afterMaking(function (User $user) {
        // ...
    })->afterCreating(function (User $user) {
        // ...
    });
}
```

<a name="creating-models-using-factories"></a>
## 使用工厂创建模型

<a name="instantiating-models"></a>
### 实例化模型

定义工厂后，您可以使用`Illuminate\Database\Eloquent\Factories\HasFactory`trait为模型提供的静态`factory`方法来实例化该模型的工厂实例。让我们看一些创建模型的示例。首先，我们将使用`make`方法来创建模型，而不将它们持久化到数据库：

```php
use App\Models\User;

$user = User::factory()->make();
```

您可以使用`count`方法创建多个模型的集合：

```php
$users = User::factory()->count(3)->make();
```

<a name="applying-states"></a>
#### 申请国家

您也可以将您的[州](#factory-states)中的任何一个应用到模型上。如果你想对模型应用多个状态转换，你可以直接调用状态转换方法：

```php
$users = User::factory()->count(5)->suspended()->make();
```

<a name="overriding-attributes"></a>
#### 覆盖属性

如果你想覆盖模型的一些默认值，你可以将一个值数组传递给`make`方法。仅指定的属性将被替换，而其余属性仍保留为工厂指定的默认值：

```php
$user = User::factory()->make([
    'name' => 'Abigail Otwell',
]);
```

或者，可以直接在工厂实例上调用`state`方法来执行内联状态转换：

```php
$user = User::factory()->state([
    'name' => 'Abigail Otwell',
])->make();
```

> [!NOTE]
> 使用工厂创建模型时，[批量分配保护](/docs/{{version}}/eloquent#mass-assignment)自动禁用。

<a name="persisting-models"></a>
### 持久模型

`create`方法实例化模型实例，并使用Eloquent的`save`方法将其持久化到数据库中：

```php
use App\Models\User;

// Create a single App\Models\User instance...
$user = User::factory()->create();

// Create three App\Models\User instances...
$users = User::factory()->count(3)->create();
```

您可以通过将属性数组传递给`create`方法来覆盖工厂的默认模型属性：

```php
$user = User::factory()->create([
    'name' => 'Abigail',
]);
```

<a name="sequences"></a>
### 序列

有时您可能希望为每个创建的模型替换给定模型属性的值。您可以通过将状态转换定义为序列来实现此目的。例如，您可能希望为每个创建的用户在`Y`和`N`之间交替显示`admin`列的值：

```php
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Sequence;

$users = User::factory()
    ->count(10)
    ->state(new Sequence(
        ['admin' => 'Y'],
        ['admin' => 'N'],
    ))
    ->create();
```

在此示例中，将创建五个用户，其`admin`值为`Y`，并且将创建五个用户，其`admin`值为`N`。

如有必要，您可以包含一个闭包作为序列值。每次序列需要新值时都会调用闭包：

```php
use Illuminate\Database\Eloquent\Factories\Sequence;

$users = User::factory()
    ->count(10)
    ->state(new Sequence(
        fn (Sequence $sequence) => ['role' => UserRoles::all()->random()],
    ))
    ->create();
```

在序列闭包中，您可以访问注入到闭包中的序列实例的`$index`属性。 `$index`属性包含迄今为止已发生的序列的迭代次数：

```php
$users = User::factory()
    ->count(10)
    ->state(new Sequence(
        fn (Sequence $sequence) => ['name' => 'Name '.$sequence->index],
    ))
    ->create();
```

为了方便起见，序列也可以使用`sequence`方法来应用，它只是在内部调用`state`方法。 `sequence`方法接受闭包或有序属性数组：

```php
$users = User::factory()
    ->count(2)
    ->sequence(
        ['name' => 'First User'],
        ['name' => 'Second User'],
    )
    ->create();
```

<a name="factory-relationships"></a>
## 工厂关系

<a name="has-many-relationships"></a>
### 有很多关系

接下来，让我们探索使用Laravel的流畅工厂方法构建Eloquent模型关系。首先，我们假设我们的应用程序有一个`App\Models\User`模型和一个`App\Models\Post`模型。另外，我们假设`User`模型定义了`hasMany`与`Post`的关系。我们可以使用Laravel工厂提供的`has`方法创建一个拥有三个帖子的用户。 `has`方法接受一个工厂实例：

```php
use App\Models\Post;
use App\Models\User;

$user = User::factory()
    ->has(Post::factory()->count(3))
    ->create();
```

按照惯例，当将`Post`模型传递给`has`方法时，Laravel将假定`User`模型必须有一个定义关系的`posts`方法。如有必要，您可以明确指定要操作的关系的名称：

```php
$user = User::factory()
    ->has(Post::factory()->count(3), 'posts')
    ->create();
```

当然，您可以对相关模型进行状态操作。此外，如果您的状态更改需要访问父模型，您可以传递基于闭包的状态转换：

```php
$user = User::factory()
    ->has(
        Post::factory()
            ->count(3)
            ->state(function (array $attributes, User $user) {
                return ['user_type' => $user->type];
            })
    )
    ->create();
```

<a name="has-many-relationships-using-magic-methods"></a>
#### 使用魔法方法

为了方便起见，您可以使用Laravel的神奇工厂关系方法来建立关系。例如，下面的示例将使用约定来确定应通过`posts`关系方法在`User`模型上创建相关模型：

```php
$user = User::factory()
    ->hasPosts(3)
    ->create();
```

当使用魔术方法创建工厂关系时，您可以传递一组属性来覆盖相关模型：

```php
$user = User::factory()
    ->hasPosts(3, [
        'published' => false,
    ])
    ->create();
```

您还可以传递多个属性数组来创建具有每个模型状态的相关模型。 Laravel将依次应用每个数组：

```php
$user = User::factory()
    ->hasPosts(
        ['title' => 'First Post'],
        ['title' => 'Second Post'],
        ['title' => 'Third Post'],
    )
    ->create();
```

如果您的状态更改需要访问父模型，您可以提供基于闭包的状态转换：

```php
$user = User::factory()
    ->hasPosts(3, function (array $attributes, User $user) {
        return ['user_type' => $user->type];
    })
    ->create();
```

<a name="belongs-to-relationships"></a>
### 属于关系

现在我们已经探索了如何使用工厂构建“有很多”关系，让我们探索该关系的逆关系。 `for`方法可以用来定义工厂创建的模型所属的父模型。例如，我们可以创建属于单个用户的三个`App\Models\Post`模型实例：

```php
use App\Models\Post;
use App\Models\User;

$posts = Post::factory()
    ->count(3)
    ->for(User::factory()->state([
        'name' => 'Jessica Archer',
    ]))
    ->create();
```

如果您已经有一个与您正在创建的模型关联的父模型实例，您可以将模型实例传递给`for`方法：

```php
$user = User::factory()->create();

$posts = Post::factory()
    ->count(3)
    ->for($user)
    ->create();
```

<a name="belongs-to-relationships-using-magic-methods"></a>
#### 使用魔法方法

为了方便起见，您可以使用Laravel的神奇工厂关系方法来定义“属于”关系。例如，下面的示例将使用约定来确定这三个帖子应属于`Post`模型上的`user`关系：

```php
$posts = Post::factory()
    ->count(3)
    ->forUser([
        'name' => 'Jessica Archer',
    ])
    ->create();
```

<a name="many-to-many-relationships"></a>
### 多对多关系

与[有很多关系](#has-many-relationships)一样，可以使用`has`方法创建“多对多”关系：

```php
use App\Models\Role;
use App\Models\User;

$user = User::factory()
    ->has(Role::factory()->count(3))
    ->create();
```

<a name="pivot-table-attributes"></a>
#### 数据中间表属性

如果您需要定义在连接模型的数据透视/中间表上设置的属性，您可以使用`hasAttached`方法。此方法接受数据中间表属性名称和值的数组作为其第二个参数：

```php
use App\Models\Role;
use App\Models\User;

$user = User::factory()
    ->hasAttached(
        Role::factory()->count(3),
        ['active' => true]
    )
    ->create();
```

如果您的状态更改需要访问相关模型，您可以提供基于闭包的状态转换：

```php
$user = User::factory()
    ->hasAttached(
        Role::factory()
            ->count(3)
            ->state(function (array $attributes, User $user) {
                return ['name' => $user->name.' Role'];
            }),
        ['active' => true]
    )
    ->create();
```

您还可以传递一个数据透视数组数组，为每个相关模型提供唯一的数据透视数据：

```php
$user = User::factory()
    ->hasAttached(
        Role::factory(),
        [
            ['active' => true],
            ['active' => false],
        ]
    )
    ->create();
```

如果您已经拥有想要附加到正在创建的模型中的模型实例，您可以将模型实例传递给`hasAttached`方法。在此示例中，相同的三个角色将附加到所有三个用户：

```php
$roles = Role::factory()->count(3)->create();

$users = User::factory()
    ->count(3)
    ->hasAttached($roles, ['active' => true])
    ->create();
```

<a name="many-to-many-relationships-using-magic-methods"></a>
#### 使用魔法方法

为了方便起见，您可以使用Laravel的神奇工厂关系方法来定义多对多关系。例如，下面的示例将使用约定来确定应通过`roles`关系方法在`User`模型上创建相关模型：

```php
$user = User::factory()
    ->hasRoles(1, [
        'name' => 'Editor'
    ])
    ->create();
```

<a name="polymorphic-relationships"></a>
### 多态关系

[多态关系](/docs/{{version}}/eloquent-relationships#polymorphic-relationships)也可以使用工厂来创建。多态“变形多”关系的创建方式与典型的“具有多”关系相同。例如，如果`App\Models\Post`模型与`App\Models\Comment`模型有`morphMany`关系：

```php
use App\Models\Post;

$post = Post::factory()->hasComments(3)->create();
```

<a name="morph-to-relationships"></a>
#### 转变为关系

魔法方法不得用于建立`morphTo`种关系。相反，必须直接使用`for`方法，并且必须显式提供关系的名称。例如，假设`Comment`模型有一个定义`morphTo`关系的`commentable`方法。这种情况下，我们可以直接使用`for`方法创建属于同一个帖子的三个评论：

```php
$comments = Comment::factory()->count(3)->for(
    Post::factory(), 'commentable'
)->create();
```

<a name="polymorphic-many-to-many-relationships"></a>
#### 多态多对多关系

多态“多对多”（`morphToMany`/`morphedByMany`）关系可以像非多态“多对多”关系一样创建：

```php
use App\Models\Tag;
use App\Models\Video;

$video = Video::factory()
    ->hasAttached(
        Tag::factory()->count(3),
        ['public' => true]
    )
    ->create();
```

当然，神奇的`has`方法也可以用来创建多态的“多对多”关系：

```php
$video = Video::factory()
    ->hasTags(3, ['public' => true])
    ->create();
```

<a name="defining-relationships-within-factories"></a>
### 定义工厂内的关系

要在模型工厂中定义关系，通常会将新的工厂实例分配给关系的外键。这通常是针对“逆”关系（例如`belongsTo`和`morphTo`关系）进行的。例如，如果您想在创建帖子时创建一个新用户，您可以执行以下操作：

```php
use App\Models\User;

/**
 * Define the model's default state.
 *
 * @return array<string, mixed>
 */
public function definition(): array
{
    return [
        'user_id' => User::factory(),
        'title' => fake()->title(),
        'content' => fake()->paragraph(),
    ];
}
```

如果关系的列取决于定义它的工厂，您可以将闭包分配给属性。闭包将接收工厂的评估属性数组：

```php
/**
 * Define the model's default state.
 *
 * @return array<string, mixed>
 */
public function definition(): array
{
    return [
        'user_id' => User::factory(),
        'user_type' => function (array $attributes) {
            return User::find($attributes['user_id'])->type;
        },
        'title' => fake()->title(),
        'content' => fake()->paragraph(),
    ];
}
```

<a name="recycling-an-existing-model-for-relationships"></a>
### 回收现有的关系模型

如果您的模型与另一个模型共享公共关系，则可以使用`recycle`方法来确保为工厂创建的所有关系回收相关模型的单个实例。

例如，假设您有`Airline`、`Flight`和`Ticket`模型，其中机票属于航空公司和航班，航班也属于航空公司。创建机票时，您可能希望机票和航班使用同一家航空公司，因此您可以将航空公司实例传递给`recycle`方法：

```php
Ticket::factory()
    ->recycle(Airline::factory()->create())
    ->create();
```

如果您的模型属于公共用户或团队，您可能会发现`recycle`方法特别有用。

`recycle`方法还接受现有模型的集合。当向`recycle`方法提供一个集合时，当工厂需要该类型的模型时，将从该集合中随机选择一个模型：

```php
Ticket::factory()
    ->recycle($airlines)
    ->create();
```
