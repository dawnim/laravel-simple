# 测试入门

- [简介](#introduction)
- [环境](#environment)
- [创建测试](#creating-tests)
- [运行测试](#running-tests)
    - [并行运行测试](#running-tests-in-parallel)
    - [报告测试覆盖率](#reporting-test-coverage)
    - [分析测试](#profiling-tests)
- [配置缓存](#configuration-caching)

<a name="introduction"></a>
## 简介

Laravel是为了测试而构建的。事实上，对[Pest](https://pestphp.com)和[PHPUnit](https://phpunit.de)测试的支持是开箱即用的，并且已经为您的应用程序设置了`phpunit.xml`文件。该框架还附带了方便的辅助方法，使您能够明确地测试您的应用程序。

默认情况下，您的应用程序的`tests`目录包含两个目录：`Feature`和`Unit`。单元测试是专注于代码中非常小的、孤立的部分的测试。事实上，大多数单元测试可能都集中在单一方法上。 “Unit”测试目录中的测试不会启动您的Laravel应用程序，因此无法访问应用程序的数据库或其他框架服务。

功能测试可能会测试代码的较大部分，包括多个对象如何相互交互，甚至是对 JSON 端点的完整 HTTP 请求。 **通常，大多数测试应该是功能测试。这些类型的测试可以最大程度地确保您的系统整体按预期运行。**

`Feature`和`Unit`测试目录中都提供了`ExampleTest.php`文件。安装新的Laravel应用程序后，执行`vendor/bin/pest`、`vendor/bin/phpunit`或`php artisan test`命令来运行测试。

<a name="environment"></a>
## 环境

运行测试时，由于`phpunit.xml`文件中定义了环境变量，Laravel会自动将[配置环境](/docs/{{version}}/configuration#environment-configuration)设置为`testing`。 Laravel还会自动将会话和缓存配置到`array`驱动程序，以便在测试时不会保留会话或缓存数据。

您可以根据需要自由定义其他测试环境配置值。 `testing`环境变量可以在应用程序的`phpunit.xml`文件中配置，但请确保在运行测试之前使用`config:clear` Artisan命令清除配置缓存！

<a name="the-env-testing-environment-file"></a>
#### `.env.testing`环境文件

另外，您可以在项目的根目录中创建一个`.env.testing`文件。当运行Pest和PHPUnit测试或使用`--env=testing`选项执行Artisan命令时，将使用该文件代替`.env`文件。

<a name="creating-tests"></a>
## 创建测试

要创建新的测试用例，请使用`make:test` Artisan命令。默认情况下，测试会放在`tests/Feature`目录下：

```shell
php artisan make:test UserTest
```

如果你想在`tests/Unit`目录下创建测试，可以在执行`make:test`命令时使用`--unit`选项：

```shell
php artisan make:test UserTest --unit
```

如果您有一个主要依赖Laravel的测试功能的测试类，但特定的测试方法不需要启动框架，则可以将`#[UnitTest]`属性应用于该方法，以跳过仅为该测试启动应用程序。

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\Attributes\UnitTest;
use Tests\TestCase;

class LocationServiceTest extends TestCase
{
    public function test_get_coordinates_resolves_address(): void
    {
        // This test uses Laravel's testing features...
    }

    #[UnitTest]
    public function test_get_state_returns_state_from_abbreviation(): void
    {
        // This test runs without booting the application...
    }
}
```

> [!NOTE]
> 测试存根可以使用[存根出版](/docs/{{version}}/artisan#stub-customization)进行定制。

生成测试后，您可以像平常一样使用Pest或PHPUnit定义测试。要运行测试，请从终端执行`vendor/bin/pest`、`vendor/bin/phpunit`或`php artisan test`命令：

```php tab=Pest
<?php

test('basic', function () {
    expect(true)->toBeTrue();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Unit;

use PHPUnit\Framework\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_basic_test(): void
    {
        $this->assertTrue(true);
    }
}
```

> [!WARNING]
> 如果您在测试类中定义自己的`setUp`/`tearDown`方法，请务必在父类上调用相应的`parent::setUp()`/`parent::tearDown()`方法。通常，您应该在自己的`setUp`方法开始时调用`parent::setUp()`，在`tearDown`方法结束时调用`parent::tearDown()`。

<a name="running-tests"></a>
## 运行测试

正如前面提到的，一旦你编写了测试，你可以使用`pest`或`phpunit`来运行它们：

```shell tab=Pest
./vendor/bin/pest
```

```shell tab=PHPUnit
./vendor/bin/phpunit
```

除了`pest`或`phpunit`命令外，您还可以使用`test` Artisan命令来运行测试。 Artisan测试运行器提供详细的测试报告，以便于开发和调试：

```shell
php artisan test
```

任何可以传递给`pest`或`phpunit`命令的参数也可以传递给Artisan `test`命令：

```shell
php artisan test --testsuite=Feature --stop-on-failure
```

<a name="running-tests-in-parallel"></a>
### 并行运行测试

默认情况下，Laravel和Pest/PHPUnit在单个进程中顺序执行测试。但是，通过跨多个进程同时运行测试，您可以大大减少运行测试所需的时间。首先，您应该将`brianium/paratest` Composer包安装为“dev”依赖项。然后，在执行`test` Artisan命令时包含`--parallel`选项：

```shell
composer require brianium/paratest --dev

php artisan test --parallel
```

默认情况下，Laravel将创建与计算机上可用的 CPU 内核一样多的进程。不过，您可以使用`--processes`选项调整进程数：

```shell
php artisan test --parallel --processes=4
```

> [!WARNING]
> 并行运行测试时，某些Pest/PHPUnit选项（如`--do-not-cache-result`）可能不可用。

<a name="parallel-testing-and-databases"></a>
#### 并行测试和数据库

只要您配置了主数据库连接，Laravel就会自动为运行测试的每个并行进程创建和迁移测试数据库。测试数据库将以每个进程唯一的进程令牌作为后缀。例如，如果您有两个并行测试流程，Laravel将创建并使用`your_db_test_1`和`your_db_test_2`测试数据库。

默认情况下，测试数据库在对`test` Artisan命令的调用之间保持不变，以便后续的`test`调用可以再次使用它们。但是，您可以使用`--recreate-databases`选项重新创建它们：

```shell
php artisan test --parallel --recreate-databases
```

<a name="parallel-testing-hooks"></a>
#### 并行测试钩子

有时，您可能需要准备应用程序测试使用的某些资源，以便多个测试进程可以安全地使用它们。

使用`ParallelTesting`门面，您可以指定要在流程或测试用例的`setUp`和`tearDown`上执行的代码。给定的闭包分别接收包含进程令牌和当前测试用例的`$token`和`$testCase`变量：

```php
<?php

namespace App\Providers;

use Illuminate\Support\Facades\Artisan;
use Illuminate\Support\Facades\ParallelTesting;
use Illuminate\Support\ServiceProvider;
use PHPUnit\Framework\TestCase;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        ParallelTesting::setUpProcess(function (int $token) {
            // ...
        });

        ParallelTesting::setUpTestCase(function (int $token, TestCase $testCase) {
            // ...
        });

        // Executed when a test database is created...
        ParallelTesting::setUpTestDatabase(function (string $database, int $token) {
            Artisan::call('db:seed');
        });

        ParallelTesting::tearDownTestCase(function (int $token, TestCase $testCase) {
            // ...
        });

        ParallelTesting::tearDownProcess(function (int $token) {
            // ...
        });
    }
}
```

<a name="accessing-the-parallel-testing-token"></a>
#### 访问并行测试令牌

如果您想从应用程序测试代码中的任何其他位置访问当前并行进程“令牌”，您可以使用`token`方法。该令牌是单个测试过程的唯一字符串标识符，可用于跨并行测试过程分段资源。例如，Laravel自动将此标记附加到每个并行测试过程创建的测试数据库的末尾：

    $token = ParallelTesting::token();

<a name="reporting-test-coverage"></a>
### 报告测试覆盖率

> [!WARNING]
> 此功能需要[调试工具](https://xdebug.org)或[PCOV](https://pecl.php.net/package/pcov)。

运行应用程序测试时，您可能需要确定测试用例是否真正覆盖了应用程序代码以及运行测试时使用了多少应用程序代码。为此，您可以在调用`test`命令时提供`--coverage`选项：

```shell
php artisan test --coverage
```

<a name="enforcing-a-minimum-coverage-threshold"></a>
#### 强制执行最低覆盖阈值

您可以使用`--min`选项来定义您的应用程序的最小测试覆盖率阈值。如果不满足此阈值，测试套件将失败：

```shell
php artisan test --coverage --min=80.3
```

<a name="profiling-tests"></a>
### 分析测试

Artisan测试运行程序还包括一个方便的机制，用于列出应用程序最慢的测试。调用`test`命令和`--profile`选项将显示十个最慢测试的列表，使您可以轻松调查哪些测试可以改进以加快测试套件的速度：

```shell
php artisan test --profile
```

<a name="configuration-caching"></a>
## 配置缓存

运行测试时，Laravel为每个单独的测试方法启动应用程序。如果没有缓存的配置文件，则应用程序中的每个配置文件都必须在测试开始时加载。要构建一次配置并在一次运行中将其重新用于所有测试，您可以使用`Illuminate\Foundation\Testing\WithCachedConfig`trait：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\WithCachedConfig;

pest()->use(WithCachedConfig::class);

// ...
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Foundation\Testing\WithCachedConfig;
use Tests\TestCase;

class ConfigTest extends TestCase
{
    use WithCachedConfig;

    // ...
}
```
