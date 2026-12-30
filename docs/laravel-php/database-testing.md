# 数据库测试

- [简介](#introduction)
    - [每次测试后重置数据库](#resetting-the-database-after-each-test)
- [模范工厂](#model-factories)
- [运行数据填充器](#running-seeders)
- [可用断言](#available-assertions)

<a name="introduction"></a>
## 简介

Laravel提供各种有用的工具和断言，使测试数据库驱动的应用程序变得更加容易。此外，Laravel模型工厂和数据填充器可以使用应用程序的Eloquent模型和关系轻松创建测试数据库记录。我们将在以下文档中讨论所有这些强大的功能。

<a name="resetting-the-database-after-each-test"></a>
### 每次测试后重置数据库

在进一步讨论之前，我们先讨论如何在每次测试后重置数据库，以便先前测试的数据不会干扰后续测试。 Laravel包含的`Illuminate\Foundation\Testing\RefreshDatabase`trait将为您解决这个问题。只需在您的测试类中使用该trait即可：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\RefreshDatabase;

pest()->use(RefreshDatabase::class);

test('basic example', function () {
    $response = $this->get('/');

    // ...
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    use RefreshDatabase;

    /**
     * A basic functional test example.
     */
    public function test_basic_example(): void
    {
        $response = $this->get('/');

        // ...
    }
}
```

如果您的架构是最新的，`Illuminate\Foundation\Testing\RefreshDatabase`trait不会迁移您的数据库。相反，它只会在数据库事务中执行测试。因此，不使用此trait的测试用例添加到数据库的任何记录可能仍存在于数据库中。

如果您想完全重置数据库，您可以使用`Illuminate\Foundation\Testing\DatabaseMigrations`或`Illuminate\Foundation\Testing\DatabaseTruncation`trait来代替。然而，这两个选项都明显慢于`RefreshDatabase`trait。

<a name="model-factories"></a>
## 模范工厂

测试时，您可能需要在执行测试之前向数据库中插入一些记录。 Laravel允许您使用[模型工厂](/docs/{{version}}/eloquent-factories)为每个[Eloquent款](/docs/{{version}}/eloquent)定义一组默认属性，而不是在创建此测试数据时手动指定每列的值。

要了解更多关于创建和利用模型工厂来创建模型的信息，请查阅完整的[模型工厂文档](/docs/{{version}}/eloquent-factories)。定义模型工厂后，您可以在测试中使用该工厂来创建模型：

```php tab=Pest
use App\Models\User;

test('models can be instantiated', function () {
    $user = User::factory()->create();

    // ...
});
```

```php tab=PHPUnit
use App\Models\User;

public function test_models_can_be_instantiated(): void
{
    $user = User::factory()->create();

    // ...
}
```

<a name="running-seeders"></a>
## 运行数据填充器

如果您想在功能测试期间使用[数据库数据填充器](/docs/{{version}}/seeding)填充数据库，您可以调用`seed`方法。默认情况下，`seed`方法将执行`DatabaseSeeder`，它应该执行所有其他数据填充程序。或者，您将特定的数据填充器类名传递给`seed`方法：

```php tab=Pest
<?php

use Database\Seeders\OrderStatusSeeder;
use Database\Seeders\TransactionStatusSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;

pest()->use(RefreshDatabase::class);

test('orders can be created', function () {
    // Run the DatabaseSeeder...
    $this->seed();

    // Run a specific seeder...
    $this->seed(OrderStatusSeeder::class);

    // ...

    // Run an array of specific seeders...
    $this->seed([
        OrderStatusSeeder::class,
        TransactionStatusSeeder::class,
        // ...
    ]);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Database\Seeders\OrderStatusSeeder;
use Database\Seeders\TransactionStatusSeeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    use RefreshDatabase;

    /**
     * Test creating a new order.
     */
    public function test_orders_can_be_created(): void
    {
        // Run the DatabaseSeeder...
        $this->seed();

        // Run a specific seeder...
        $this->seed(OrderStatusSeeder::class);

        // ...

        // Run an array of specific seeders...
        $this->seed([
            OrderStatusSeeder::class,
            TransactionStatusSeeder::class,
            // ...
        ]);
    }
}
```

或者，您可以指示Laravel在每次使用`RefreshDatabase`trait的测试之前自动为数据库数据填充。您可以通过将`Seed`属性添加到您的基测试类来实现此目的：

```php
<?php

namespace Tests;

use Illuminate\Foundation\Testing\Attributes\Seed;
use Illuminate\Foundation\Testing\TestCase as BaseTestCase;

#[Seed]
abstract class TestCase extends BaseTestCase
{
}
```

当存在`Seed`属性时，测试将在每个使用`RefreshDatabase`trait的测试之前运行`Database\Seeders\DatabaseSeeder`类。但是，您可以使用测试类上的`Seeder`属性指定应执行的特定数据填充器：

```php
<?php

namespace Tests\Feature;

use Database\Seeders\OrderStatusSeeder;
use Illuminate\Foundation\Testing\Attributes\Seeder;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Tests\TestCase;

#[Seeder(OrderStatusSeeder::class)]
class OrderTest extends TestCase
{
    use RefreshDatabase;

    // ...
}
```

<a name="available-assertions"></a>
## 可用断言

Laravel为您的[Pest](https://pestphp.com)或[PHPUnit](https://phpunit.de)功能测试提供多个数据库断言。我们将在下面讨论每一个断言。

<a name="assert-database-count"></a>
#### 断言数据库计数

断言数据库中的表包含给定数量的记录：

```php
$this->assertDatabaseCount('users', 5);
```

您还可以传递一个表数组及其预期记录计数来同时断言多个表的计数。模型类名称可以用来代替表名称：

```php
$this->assertDatabaseCount([
    'users' => 5,
    Post::class => 10,
]);
```

<a name="assert-database-empty"></a>
#### 断言数据库为空

断言数据库中的表不包含任何记录：

```php
$this->assertDatabaseEmpty('users');
```

<a name="assert-database-has"></a>
#### 断言数据库有

断言数据库中的表包含与给定键/值查询约束匹配的记录：

```php
$this->assertDatabaseHas('users', [
    'email' => 'sally@example.com',
]);
```

<a name="assert-database-missing"></a>
#### 断言数据库丢失

断言数据库中的表不包含与给定键/值查询约束匹配的记录：

```php
$this->assertDatabaseMissing('users', [
    'email' => 'sally@example.com',
]);
```

<a name="assert-deleted"></a>
#### 断言软删除

`assertSoftDeleted`方法可用于断言给定的Eloquent模型已被“软删除”：

```php
$this->assertSoftDeleted($user);
```

<a name="assert-not-deleted"></a>
#### 断言非软删除

`assertNotSoftDeleted`方法可用于断言给定的Eloquent模型尚未被“软删除”：

```php
$this->assertNotSoftDeleted($user);
```

<a name="assert-model-exists"></a>
#### 断言模型存在

断言数据库中存在给定的模型或模型集合：

```php
use App\Models\User;

$user = User::factory()->create();

$this->assertModelExists($user);
```

<a name="assert-model-missing"></a>
#### 断言模型缺失

断言数据库中不存在给定的模型或模型集合：

```php
use App\Models\User;

$user = User::factory()->create();

$user->delete();

$this->assertModelMissing($user);
```

<a name="expects-database-query-count"></a>
#### 期望数据库查询计数

可以在测试开始时调用`expectsDatabaseQueryCount`方法来指定您期望在测试期间运行的数据库查询总数。如果实际执行的查询数与此期望不完全匹配，则测试将失败：

```php
$this->expectsDatabaseQueryCount(5);

// Test...
```
