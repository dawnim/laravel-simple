# 数据填充

- [简介](#introduction)
- [编写数据填充器](#writing-seeders)
    - [使用模型工厂](#using-model-factories)
    - [呼叫额外的数据填充器](#calling-additional-seeders)
    - [静音模型事件](#muting-model-events)
- [运行数据填充器](#running-seeders)

<a name="introduction"></a>
## 简介

Laravel包括使用种子类为数据库添加数据的能力。所有种子类都存放在`database/seeders`目录下。默认情况下，为您定义了`DatabaseSeeder`类。从这个类中，您可以使用`call`方法来运行其他种子类，从而允许您控制种子顺序。

> [!NOTE]
> [批量分配保护](/docs/{{version}}/eloquent#mass-assignment)在数据库数据填充期间自动禁用。

<a name="writing-seeders"></a>
## 编写数据填充器

要生成数据填充器，请执行`make:seeder` [Artisan命令](/docs/{{version}}/artisan)。框架生成的所有数据填充器都会放在`database/seeders`目录下：

```shell
php artisan make:seeder UserSeeder
```

一个数据填充器类默认只包含一个方法：`run`。该方法在执行`db:seed` [Artisan命令](/docs/{{version}}/artisan)时被调用。在`run`方法中，您可以随意将数据插入数据库。您可以使用[查询生成器](/docs/{{version}}/queries)手动插入数据，也可以使用[Eloquent 模型工厂](/docs/{{version}}/eloquent-factories)。

作为例子，我们修改默认的`DatabaseSeeder`类，在`run`方法中添加一条数据库插入语句：

```php
<?php

namespace Database\Seeders;

use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Str;

class DatabaseSeeder extends Seeder
{
    /**
     * Run the database seeders.
     */
    public function run(): void
    {
        DB::table('users')->insert([
            'name' => Str::random(10),
            'email' => Str::random(10).'@example.com',
            'password' => Hash::make('password'),
        ]);
    }
}
```

> [!NOTE]
> 您可以在`run`方法的签名中键入提示所需的任何依赖项。它们将通过Laravel [服务容器](/docs/{{version}}/container)自动解决。

<a name="using-model-factories"></a>
### 使用模型工厂

当然，手动指定每个模型种子的属性很麻烦。相反，您可以使用[模型工厂](/docs/{{version}}/eloquent-factories)来方便地生成大量数据库记录。首先，回顾[模型工厂文档](/docs/{{version}}/eloquent-factories)来了解如何定义你的工厂。

例如，让我们创建 50 个用户，每个用户都有一个相关帖子：

```php
use App\Models\User;

/**
 * Run the database seeders.
 */
public function run(): void
{
    User::factory()
        ->count(50)
        ->hasPosts(1)
        ->create();
}
```

<a name="calling-additional-seeders"></a>
### 呼叫额外的数据填充器

在`DatabaseSeeder`类中，您可以使用`call`方法来执行其他种子类。使用`call`方法可以让您将数据库数据填充分解为多个文件，这样单个数据填充器类就不会变得太大。 `call`方法接受应执行的数据填充器类数组：

```php
/**
 * Run the database seeders.
 */
public function run(): void
{
    $this->call([
        UserSeeder::class,
        PostSeeder::class,
        CommentSeeder::class,
    ]);
}
```

<a name="muting-model-events"></a>
### 静音模型事件

运行种子时，您可能希望阻止模型分派事件。您可以使用`WithoutModelEvents`trait来实现这一点。使用时，`WithoutModelEvents`trait确保不会调度任何模型事件，即使通过`call`方法执行额外的种子类：

```php
<?php

namespace Database\Seeders;

use Illuminate\Database\Seeder;
use Illuminate\Database\Console\Seeds\WithoutModelEvents;

class DatabaseSeeder extends Seeder
{
    use WithoutModelEvents;

    /**
     * Run the database seeders.
     */
    public function run(): void
    {
        $this->call([
            UserSeeder::class,
        ]);
    }
}
```

<a name="running-seeders"></a>
## 运行数据填充器

您可以执行`db:seed` Artisan命令来为您的数据库做种。默认情况下，`db:seed`命令运行`Database\Seeders\DatabaseSeeder`类，该类又可能调用其他种子类。但是，您可以使用`--class`选项来指定要单独运行的特定数据填充器类：

```shell
php artisan db:seed

php artisan db:seed --class=UserSeeder
```

您还可以使用`migrate:fresh`命令与`--seed`选项组合来为数据库数据填充，这将删除所有表并重新运行所有迁移。此命令对于完全重建数据库很有用。 `--seeder`选项可用于指定要运行的特定数据填充器：

```shell
php artisan migrate:fresh --seed

php artisan migrate:fresh --seed --seeder=UserSeeder
```

<a name="forcing-seeding-production"></a>
#### 强制数据填充器在生产中运行

某些数据填充操作可能会导致您更改或丢失数据。为了防止您对生产数据库运行数据填充命令，在`production`环境中执行数据填充程序之前，系统会提示您进行确认。要强制数据填充器在没有提示的情况下运行，请使用`--force`标志：

```shell
php artisan db:seed --force
```
