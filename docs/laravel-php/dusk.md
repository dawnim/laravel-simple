# Dusk

- [简介](#introduction)
- [安装](#installation)
    - [管理 ChromeDriver 安装](#managing-chromedriver-installations)
    - [使用其他浏览器](#using-other-browsers)
- [入门](#getting-started)
    - [生成测试](#generating-tests)
    - [每次测试后重置数据库](#resetting-the-database-after-each-test)
    - [运行测试](#running-tests)
    - [环境处理](#environment-handling)
- [浏览器基础知识](#browser-basics)
    - [创建浏览器](#creating-browsers)
    - [导航](#navigation)
    - [调整浏览器窗口大小](#resizing-browser-windows)
    - [浏览器宏](#browser-macros)
    - [身份认证](#authentication)
    - [Cookie](#cookies)
    - [执行 JavaScript](#executing-javascript)
    - [截图](#taking-a-screenshot)
    - [将控制台输出存储到磁盘](#storing-console-output-to-disk)
    - [将页面源存储到磁盘](#storing-page-source-to-disk)
- [与元素交互](#interacting-with-elements)
    - [Dusk 选择器](#dusk-selectors)
    - [文本、值和属性](#text-values-and-attributes)
    - [与表单交互](#interacting-with-forms)
    - [附加文件](#attaching-files)
    - [按下按钮](#pressing-buttons)
    - [单击链接](#clicking-links)
    - [使用键盘](#using-the-keyboard)
    - [使用鼠标](#using-the-mouse)
    - [JavaScript 对话框](#javascript-dialogs)
    - [与内联框架交互](#interacting-with-iframes)
    - [范围选择器](#scoping-selectors)
    - [等待元素](#waiting-for-elements)
    - [将元素滚动到视图中](#scrolling-an-element-into-view)
- [可用断言](#available-assertions)
- [页数](#pages)
    - [生成页面](#generating-pages)
    - [配置页面](#configuring-pages)
    - [导航至页面](#navigating-to-pages)
    - [速记选择器](#shorthand-selectors)
    - [页面方法](#page-methods)
- [组件](#components)
    - [生成组件](#generating-components)
    - [使用组件](#using-components)
- [持续集成](#continuous-integration)
    - [Heroku CI](#running-tests-on-heroku-ci)
    - [特拉维斯·西尔](#running-tests-on-travis-ci)
    - [GitHub 操作](#running-tests-on-github-actions)
    - [奇珀 CI](#running-tests-on-chipper-ci)

<a name="introduction"></a>
## 简介

> [!WARNING]
> [Pest 4](https://pestphp.com/)现在包括自动浏览器测试，与Laravel Dusk相比，它提供了显着的性能和可用性改进。对于新项目，我们建议使用Pest进行浏览器测试。

[Laravel Dusk](https://github.com/laravel/dusk)提供富有表现力、易于使用的浏览器自动化和测试API。默认情况下，Dusk不需要您在本地计算机上安装 JDK 或 Selenium。相反，Dusk使用独立的[Chrome驱动程序](https://sites.google.com/chromium.org/driver)安装。但是，您可以随意使用任何其他您想要的 Selenium 兼容驱动程序。

<a name="installation"></a>
## 安装

首先，您应该安装[谷歌浏览器](https://www.google.com/chrome)并将`laravel/dusk` Composer依赖项添加到您的项目中：

```shell
composer require laravel/dusk --dev
```

> [!WARNING]
> 如果您手动注册Dusk的服务提供商，您绝对不应该在生产环境中注册它，因为这样做可能会导致任意用户能够通过您的应用程序进行身份验证。

安装Dusk包后，执行`dusk:install` Artisan命令。 `dusk:install`命令将创建一个`tests/Browser`目录，一个示例Dusk测试，并为您的操作系统安装 Chrome 驱动程序二进制文件：

```shell
php artisan dusk:install
```

接下来，在应用程序的`.env`文件中设置`APP_URL`环境变量。该值应与您用于在浏览器中访问应用程序的 URL 匹配。

> [!NOTE]
> 如果您使用[Laravel Sail](/docs/{{version}}/sail)来管理本地开发环境，还请参阅[配置并运行Dusk个测试](/docs/{{version}}/sail#laravel-dusk)中的Sail文档。

<a name="managing-chromedriver-installations"></a>
### 管理 ChromeDriver 安装

如果您想安装与Laravel Dusk通过`dusk:install`命令安装的ChromeDriver版本不同的版本，可以使用`dusk:chrome-driver`命令：

```shell
# Install the latest version of ChromeDriver for your OS...
php artisan dusk:chrome-driver

# Install a given version of ChromeDriver for your OS...
php artisan dusk:chrome-driver 86

# Install a given version of ChromeDriver for all supported OSs...
php artisan dusk:chrome-driver --all

# Install the version of ChromeDriver that matches the detected version of Chrome / Chromium for your OS...
php artisan dusk:chrome-driver --detect
```

> [!WARNING]
> Dusk要求`chromedriver`二进制文件可执行。如果您在运行Dusk时遇到问题，您应该使用以下命令确保二进制文件可执行：`chmod -R 0755 vendor/laravel/dusk/bin/`。

<a name="using-other-browsers"></a>
### 使用其他浏览器

默认情况下，Dusk使用 Google Chrome 和独立的[Chrome驱动程序](https://sites.google.com/chromium.org/driver)安装来运行浏览器测试。但是，您可以启动自己的 Selenium 服务器并针对您希望的任何浏览器运行测试。

首先，打开您的`tests/DuskTestCase.php`文件，它是您的应用程序的基本Dusk测试用例。在此文件中，您可以删除对`startChromeDriver`方法的调用。这将阻止Dusk自动启动 ChromeDriver：

```php
/**
 * Prepare for Dusk test execution.
 *
 * @beforeClass
 */
public static function prepare(): void
{
    // static::startChromeDriver();
}
```

接下来，您可以修改`driver`方法来连接到您选择的URL和端口。此外，您可以修改应传递给 WebDriver 的“所需功能”：

```php
use Facebook\WebDriver\Remote\RemoteWebDriver;

/**
 * Create the RemoteWebDriver instance.
 */
protected function driver(): RemoteWebDriver
{
    return RemoteWebDriver::create(
        'http://localhost:4444/wd/hub', DesiredCapabilities::phantomjs()
    );
}
```

<a name="getting-started"></a>
## 入门

<a name="generating-tests"></a>
### 生成测试

要生成Dusk测试，请使用`dusk:make` Artisan命令。生成的测试会放在`tests/Browser`目录下：

```shell
php artisan dusk:make LoginTest
```

<a name="resetting-the-database-after-each-test"></a>
### 每次测试后重置数据库

您编写的大多数测试将与从应用程序数据库检索数据的页面进行交互；然而，你的Dusk测试不应该使用`RefreshDatabase`trait。 `RefreshDatabase`trait利用了数据库事务，该事务在 HTTP 请求中不适用或不可用。相反，你有两个选择：`DatabaseMigrations`trait和`DatabaseTruncation`trait。

<a name="reset-migrations"></a>
#### 使用数据库迁移

`DatabaseMigrations`trait将在每次测试之前运行数据库迁移。但是，为每个测试删除并重新创建数据库表通常比截断表慢：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\DatabaseMigrations;

pest()->use(DatabaseMigrations::class);

//
```

```php tab=PHPUnit
<?php

namespace Tests\Browser;

use Illuminate\Foundation\Testing\DatabaseMigrations;
use Laravel\Dusk\Browser;
use Tests\DuskTestCase;

class ExampleTest extends DuskTestCase
{
    use DatabaseMigrations;

    //
}
```

> [!WARNING]
> 执行Dusk测试时可能无法使用SQLite内存数据库。由于浏览器在自己的进程内执行，因此它将无法访问其他进程的内存数据库。

<a name="reset-truncation"></a>
#### 使用数据库截断

`DatabaseTruncation`trait将在第一次测试时迁移您的数据库，以确保您的数据库表已正确创建。但是，在后续测试中，数据库的表将被简单地截断 - 与重新运行所有数据库迁移相比，速度会得到提升：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\DatabaseTruncation;

pest()->use(DatabaseTruncation::class);

//
```

```php tab=PHPUnit
<?php

namespace Tests\Browser;

use App\Models\User;
use Illuminate\Foundation\Testing\DatabaseTruncation;
use Laravel\Dusk\Browser;
use Tests\DuskTestCase;

class ExampleTest extends DuskTestCase
{
    use DatabaseTruncation;

    //
}
```

默认情况下，该trait将截断除`migrations`表之外的所有表。如果你想自定义应该被截断的表，你可以在你的测试类上定义一个`$tablesToTruncate`属性：

> [!NOTE]
> 如果您使用Pest，您应该在基`DuskTestCase`类或您的测试文件扩展的任何类上定义属性或方法。

```php
/**
 * Indicates which tables should be truncated.
 *
 * @var array
 */
protected $tablesToTruncate = ['users'];
```

或者，您可以在测试类上定义`$exceptTables`属性来指定应从截断中排除哪些表：

```php
/**
 * Indicates which tables should be excluded from truncation.
 *
 * @var array
 */
protected $exceptTables = ['users'];
```

要指定应截断表的数据库连接，您可以在测试类上定义`$connectionsToTruncate`属性：

```php
/**
 * Indicates which connections should have their tables truncated.
 *
 * @var array
 */
protected $connectionsToTruncate = ['mysql'];
```

如果你想在数据库截断之前或之后执行代码，你可以在你的测试类上定义`beforeTruncatingDatabase`或`afterTruncatingDatabase`方法：

```php
/**
 * Perform any work that should take place before the database has started truncating.
 */
protected function beforeTruncatingDatabase(): void
{
    //
}

/**
 * Perform any work that should take place after the database has finished truncating.
 */
protected function afterTruncatingDatabase(): void
{
    //
}
```

<a name="running-tests"></a>
### 运行测试

要运行浏览器测试，请执行`dusk` Artisan命令：

```shell
php artisan dusk
```

如果上次运行`dusk`命令时测试失败，可以先使用`dusk:fails`命令重新运行失败的测试来节省时间：

```shell
php artisan dusk:fails
```

`dusk`命令接受Pest/PHPUnit测试运行程序通常接受的任何参数，例如允许您仅运行给定[组](https://docs.phpunit.de/en/10.5/annotations.html#group)的测试：

```shell
php artisan dusk --group=foo
```

> [!NOTE]
> 如果您使用[Laravel Sail](/docs/{{version}}/sail)来管理本地开发环境，请查阅Sail文档中的[配置并运行Dusk个测试](/docs/{{version}}/sail#laravel-dusk)。

<a name="manually-starting-chromedriver"></a>
#### 手动启动 ChromeDriver

默认情况下，Dusk会自动尝试启动ChromeDriver。如果这不适用于您的特定系统，您可以在运行`dusk`命令之前手动启动 ChromeDriver。如果您选择手动启动ChromeDriver，则应注释掉`tests/DuskTestCase.php`文件中的以下行：

```php
/**
 * Prepare for Dusk test execution.
 *
 * @beforeClass
 */
public static function prepare(): void
{
    // static::startChromeDriver();
}
```

另外，如果你在9515以外的端口上启动ChromeDriver，你应该修改同一个类的`driver`方法来反映正确的端口：

```php
use Facebook\WebDriver\Remote\RemoteWebDriver;

/**
 * Create the RemoteWebDriver instance.
 */
protected function driver(): RemoteWebDriver
{
    return RemoteWebDriver::create(
        'http://localhost:9515', DesiredCapabilities::chrome()
    );
}
```

<a name="environment-handling"></a>
### 环境处理

要在运行测试时强制Dusk使用自己的环境文件，请在项目的根目录中创建一个`.env.dusk.{environment}`文件。例如，如果您要从`local`环境启动`dusk`命令，则应该创建一个`.env.dusk.local`文件。

运行测试时，Dusk会备份`.env`文件，并将Dusk环境重命名为`.env`。测试完成后，您的`.env`文件将被恢复。

<a name="browser-basics"></a>
## 浏览器基础知识

<a name="creating-browsers"></a>
### 创建浏览器

首先，让我们编写一个测试来验证我们是否可以登录我们的应用程序。生成测试后，我们可以对其进行修改以导航到登录页面，输入一些凭据，然后单击“登录”按钮。要创建浏览器实例，您可以在Dusk测试中调用`browse`方法：

```php tab=Pest
<?php

use App\Models\User;
use Illuminate\Foundation\Testing\DatabaseMigrations;

pest()->use(DatabaseMigrations::class);

test('basic example', function () {
    $user = User::factory()->create([
        'email' => 'taylor@laravel.com',
    ]);

    $this->browse(function (Browser $browser) use ($user) {
        $browser->visit('/login')
            ->type('email', $user->email)
            ->type('password', 'password')
            ->press('Login')
            ->assertPathIs('/home');
    });
});
```

```php tab=PHPUnit
<?php

namespace Tests\Browser;

use App\Models\User;
use Illuminate\Foundation\Testing\DatabaseMigrations;
use Laravel\Dusk\Browser;
use Tests\DuskTestCase;

class ExampleTest extends DuskTestCase
{
    use DatabaseMigrations;

    /**
     * A basic browser test example.
     */
    public function test_basic_example(): void
    {
        $user = User::factory()->create([
            'email' => 'taylor@laravel.com',
        ]);

        $this->browse(function (Browser $browser) use ($user) {
            $browser->visit('/login')
                ->type('email', $user->email)
                ->type('password', 'password')
                ->press('Login')
                ->assertPathIs('/home');
        });
    }
}
```

正如你在上面的例子中看到的，`browse`方法接受一个闭包。浏览器实例将自动由Dusk传递给此闭包，并且是用于与应用程序交互并对应用程序做出断言的主要对象。

<a name="creating-multiple-browsers"></a>
#### 创建多个浏览器

有时您可能需要多个浏览器才能正确进行测试。例如，可能需要多个浏览器来测试与 Websocket 交互的聊天屏幕。要创建多个浏览器，只需将更多浏览器参数添加到赋予`browse`方法的闭包签名中即可：

```php
$this->browse(function (Browser $first, Browser $second) {
    $first->loginAs(User::find(1))
        ->visit('/home')
        ->waitForText('Message');

    $second->loginAs(User::find(2))
        ->visit('/home')
        ->waitForText('Message')
        ->type('message', 'Hey Taylor')
        ->press('Send');

    $first->waitForText('Hey Taylor')
        ->assertSee('Jeffrey Way');
});
```

<a name="navigation"></a>
### 导航

`visit`方法可用于导航到应用程序中给定的 URI：

```php
$browser->visit('/login');
```

您可以使用`visitRoute`方法导航到[命名路由](/docs/{{version}}/routing#named-routes)：

```php
$browser->visitRoute($routeName, $parameters);
```

您可以使用`back`和`forward`方法进行“后退”和“前进”导航：

```php
$browser->back();

$browser->forward();
```

您可以使用`refresh`方法刷新页面：

```php
$browser->refresh();
```

<a name="resizing-browser-windows"></a>
### 调整浏览器窗口大小

您可以使用`resize`方法来调整浏览器窗口的大小：

```php
$browser->resize(1920, 1080);
```

`maximize`方法可用于最大化浏览器窗口：

```php
$browser->maximize();
```

`fitContent`方法将调整浏览器窗口的大小以匹配其内容的大小：

```php
$browser->fitContent();
```

当测试失败时，Dusk会在截图之前自动调整浏览器大小以适应内容。您可以通过在测试中调用`disableFitOnFailure`方法来禁用此功能：

```php
$browser->disableFitOnFailure();
```

您可以使用`move`方法将浏览器窗口移动到屏幕上的不同位置：

```php
$browser->move($x = 100, $y = 100);
```

<a name="browser-macros"></a>
### 浏览器宏

如果您想定义一个可以在各种测试中重复使用的自定义浏览器方法，您可以在`Browser`类上使用`macro`方法。通常，您应该从[服务提供商的](/docs/{{version}}/providers) `boot`方法中调用此方法：

```php
<?php

namespace App\Providers;

use Illuminate\Support\ServiceProvider;
use Laravel\Dusk\Browser;

class DuskServiceProvider extends ServiceProvider
{
    /**
     * Register Dusk's browser macros.
     */
    public function boot(): void
    {
        Browser::macro('scrollToElement', function (string $element = null) {
            $this->script("$('html, body').animate({ scrollTop: $('$element').offset().top }, 0);");

            return $this;
        });
    }
}
```

`macro`函数接受名称作为其第一个参数，接受闭包作为第二个参数。当将宏作为`Browser`实例上的方法调用时，宏的闭包将被执行：

```php
$this->browse(function (Browser $browser) use ($user) {
    $browser->visit('/pay')
        ->scrollToElement('#credit-card-details')
        ->assertSee('Enter Credit Card Details');
});
```

<a name="authentication"></a>
### 身份认证

通常，您将测试需要身份验证的页面。您可以使用Dusk的`loginAs`方法，以避免在每次测试期间与应用程序的登录屏幕进行交互。 `loginAs`方法接受与您的可验证模型或可验证模型实例关联的主键：

```php
use App\Models\User;
use Laravel\Dusk\Browser;

$this->browse(function (Browser $browser) {
    $browser->loginAs(User::find(1))
        ->visit('/home');
});
```

> [!WARNING]
> 使用`loginAs`方法后，文件内的所有测试都会保留用户会话。

<a name="cookies"></a>
### Cookie

您可以使用`cookie`方法来获取或设置加密cookie的值。默认情况下，Laravel创建的所有cookie都是加密的：

```php
$browser->cookie('name');

$browser->cookie('name', 'Taylor');
```

您可以使用`plainCookie`方法来获取或设置未加密的cookie的值：

```php
$browser->plainCookie('name');

$browser->plainCookie('name', 'Taylor');
```

您可以使用`deleteCookie`方法删除给定的cookie：

```php
$browser->deleteCookie('name');
```

<a name="executing-javascript"></a>
### 执行 JavaScript

您可以使用`script`方法在浏览器中执行任意JavaScript语句：

```php
$browser->script('document.documentElement.scrollTop = 0');

$browser->script([
    'document.body.scrollTop = 0',
    'document.documentElement.scrollTop = 0',
]);

$output = $browser->script('return window.location.pathname');
```

<a name="taking-a-screenshot"></a>
### 截图

您可以使用`screenshot`方法截屏并以给定的文件名存储。所有截图都会保存在`tests/Browser/screenshots`目录下：

```php
$browser->screenshot('filename');
```

`responsiveScreenshots`方法可用于在各个断点处进行一系列截图：

```php
$browser->responsiveScreenshots('filename');
```

`screenshotElement`方法可用于对页面上的特定元素进行截图：

```php
$browser->screenshotElement('#selector', 'filename');
```

<a name="storing-console-output-to-disk"></a>
### 将控制台输出存储到磁盘

您可以使用`storeConsoleLog`方法将当前浏览器的控制台输出以给定的文件名写入磁盘。控制台输出将保存在`tests/Browser/console`目录下：

```php
$browser->storeConsoleLog('filename');
```

<a name="storing-page-source-to-disk"></a>
### 将页面源存储到磁盘

您可以使用`storeSource`方法将当前页面的源代码以给定的文件名写入磁盘。页面源码将存放在`tests/Browser/source`目录下：

```php
$browser->storeSource('filename');
```

<a name="interacting-with-elements"></a>
## 与元素交互

<a name="dusk-selectors"></a>
### Dusk 选择器

选择好的 CSS 选择器来与元素交互是编写Dusk测试最困难的部分之一。随着时间的推移，前端的更改可能会导致如下所示的 CSS 选择器破坏您的测试：

```html
// HTML...

<button>Login</button>
```

```php
// Test...

$browser->click('.login-page .container div > button');
```

Dusk选择器让您可以专注于编写有效的测试，而不是记住 CSS 选择器。要定义选择器，请向 HTML 元素添加`dusk`属性。然后，当与Dusk浏览器交互时，在选择器前面加上`@`前缀来操作测试中附加的元素：

```html
// HTML...

<button dusk="login-button">Login</button>
```

```php
// Test...

$browser->click('@login-button');
```

如果需要，您可以通过`selectorHtmlAttribute`方法自定义Dusk选择器使用的 HTML 属性。通常，该方法应该从应用程序的`AppServiceProvider`的`boot`方法中调用：

```php
use Laravel\Dusk\Dusk;

Dusk::selectorHtmlAttribute('data-dusk');
```

<a name="text-values-and-attributes"></a>
### 文本、值和属性

<a name="retrieving-setting-values"></a>
#### 检索和设置值

Dusk提供了几种与页面上元素的当前值、显示文本和属性进行交互的方法。例如，要获取与给定 CSS 或Dusk选择器匹配的元素的“值”，请使用`value`方法：

```php
// Retrieve the value...
$value = $browser->value('selector');

// Set the value...
$browser->value('selector', 'value');
```

您可以使用`inputValue`方法来获取具有给定字段名称的输入元素的“值”：

```php
$value = $browser->inputValue('field');
```

<a name="retrieving-text"></a>
#### 检索文本

`text`方法可用于检索与给定选择器匹配的元素的显示文本：

```php
$text = $browser->text('selector');
```

<a name="retrieving-attributes"></a>
#### 检索属性

最后，`attribute`方法可用于检索与给定选择器匹配的元素的属性值：

```php
$attribute = $browser->attribute('selector', 'value');
```

<a name="interacting-with-forms"></a>
### 与表单交互

<a name="typing-values"></a>
#### 输入值

Dusk提供了多种与表单和输入元素交互的方法。首先，让我们看一个在输入字段中输入文本的示例：

```php
$browser->type('email', 'taylor@laravel.com');
```

请注意，虽然该方法在必要时接受一个，但我们不需要将 CSS 选择器传递到`type`方法中。如果未提供 CSS 选择器，Dusk将搜索具有给定`name`属性的`input`或`textarea`字段。

要将文本附加到字段而不清除其内容，可以使用`append`方法：

```php
$browser->type('tags', 'foo')
    ->append('tags', ', bar, baz');
```

您可以使用`clear`方法清除输入的值：

```php
$browser->clear('email');
```

您可以用`typeSlowly`的方法指示Dusk慢慢打字。默认情况下，Dusk将在按键之间暂停 100 毫秒。要自定义按键之间的时间量，您可以将适当的毫秒数作为该方法的第三个参数传递：

```php
$browser->typeSlowly('mobile', '+1 (202) 555-5555');

$browser->typeSlowly('mobile', '+1 (202) 555-5555', 300);
```

您可以使用`appendSlowly`方法缓慢追加文本：

```php
$browser->type('tags', 'foo')
    ->appendSlowly('tags', ', bar, baz');
```

<a name="dropdowns"></a>
#### 下拉菜单

要选择`select`元素上可用的值，可以使用`select`方法。与`type`方法一样，`select`方法不需要完整的 CSS 选择器。当向`select`方法传递值时，应该传递底层选项值而不是显示文本：

```php
$browser->select('size', 'Large');
```

您可以通过省略第二个参数来选择随机选项：

```php
$browser->select('size');
```

通过提供一个数组作为`select`方法的第二个参数，您可以指示该方法选择多个选项：

```php
$browser->select('categories', ['Art', 'Music']);
```

<a name="checkboxes"></a>
#### 复选框

要“勾选”复选框输入，可以使用`check`方法。与许多其他输入相关的方法一样，不需要完整的 CSS 选择器。如果找不到CSS选择器匹配，Dusk将搜索具有匹配`name`属性的复选框：

```php
$browser->check('terms');
```

`uncheck`方法可用于“取消选中”复选框输入：

```php
$browser->uncheck('terms');
```

<a name="radio-buttons"></a>
#### 单选按钮

要“选择”`radio`的输入选项，可以使用`radio`的方法。与许多其他输入相关的方法一样，不需要完整的 CSS 选择器。如果找不到 CSS 选择器匹配，Dusk将搜索具有匹配`name`和`value`属性的`radio`输入：

```php
$browser->radio('size', 'large');
```

<a name="attaching-files"></a>
### 附加文件

`attach`方法可用于将文件附加到`file`输入元素。与许多其他输入相关的方法一样，不需要完整的 CSS 选择器。如果找不到CSS选择器匹配，Dusk将搜索具有匹配`name`属性的`file`输入：

```php
$browser->attach('photo', __DIR__.'/photos/mountains.png');
```

> [!WARNING]
> 附加功能需要在您的服务器上安装并启用`Zip` PHP扩展。

<a name="pressing-buttons"></a>
### 按下按钮

`press`方法可用于点击页面上的按钮元素。赋予`press`方法的参数可以是按钮的显示文本，也可以是CSS/Dusk选择器：

```php
$browser->press('Login');
```

提交表单时，许多应用程序会在按下表单的提交按钮后禁用该按钮，然后在表单提交的 HTTP 请求完成后重新启用该按钮。要按下某个按钮并等待该按钮重新启用，可以使用`pressAndWaitFor`方法：

```php
// Press the button and wait a maximum of 5 seconds for it to be enabled...
$browser->pressAndWaitFor('Save');

// Press the button and wait a maximum of 1 second for it to be enabled...
$browser->pressAndWaitFor('Save', 1);
```

<a name="clicking-links"></a>
### 单击链接

要点击链接，您可以在浏览器实例上使用`clickLink`方法。 `clickLink`方法将点击具有给定显示文本的链接：

```php
$browser->clickLink($linkText);
```

您可以使用`seeLink`方法来确定带有给定显示文本的链接在页面上是否可见：

```php
if ($browser->seeLink($linkText)) {
    // ...
}
```

> [!WARNING]
> 这些方法与 jQuery 交互。如果页面上没有 jQuery，Dusk会自动将其注入页面，以便在测试期间可用。

<a name="using-the-keyboard"></a>
### 使用键盘

`keys`方法允许您为给定元素提供比`type`方法通常允许的更复杂的输入序列。例如，您可以指示Dusk在输入值时按住修饰键。在此示例中，将按住`shift`键，同时将`taylor`输入到与给定选择器匹配的元素中。输入`taylor`后，将在不使用任何修饰键的情况下输入`swift`：

```php
$browser->keys('selector', ['{shift}', 'taylor'], 'swift');
```

`keys`方法的另一个有价值的用例是将“键盘快捷键”组合发送到应用程序的主 CSS 选择器：

```php
$browser->keys('.app', ['{command}', 'j']);
```

> [!NOTE]
> 所有修饰键如`{command}`都包裹在`{}`字符中，并匹配`Facebook\WebDriver\WebDriverKeys`类中定义的常量，可以是[在 GitHub 上找到的](https://github.com/php-webdriver/php-webdriver/blob/master/lib/WebDriverKeys.php)。

<a name="fluent-keyboard-interactions"></a>
#### 链式键盘交互

Dusk还提供了`withKeyboard`方法，让你可以通过`Laravel\Dusk\Keyboard`类流畅地进行复杂的键盘交互。 `Keyboard`类提供`press`、`release`、`type`、`pause`方法：

```php
use Laravel\Dusk\Keyboard;

$browser->withKeyboard(function (Keyboard $keyboard) {
    $keyboard->press('c')
        ->pause(1000)
        ->release('c')
        ->type(['c', 'e', 'o']);
});
```

<a name="keyboard-macros"></a>
#### 键盘宏

如果您想定义可以在整个测试套件中轻松重复使用的自定义键盘交互，您可以使用`Keyboard`类提供的`macro`方法。通常，您应该从[服务提供商的](/docs/{{version}}/providers) `boot`方法中调用此方法：

```php
<?php

namespace App\Providers;

use Facebook\WebDriver\WebDriverKeys;
use Illuminate\Support\ServiceProvider;
use Laravel\Dusk\Keyboard;
use Laravel\Dusk\OperatingSystem;

class DuskServiceProvider extends ServiceProvider
{
    /**
     * Register Dusk's browser macros.
     */
    public function boot(): void
    {
        Keyboard::macro('copy', function (string $element = null) {
            $this->type([
                OperatingSystem::onMac() ? WebDriverKeys::META : WebDriverKeys::CONTROL, 'c',
            ]);

            return $this;
        });

        Keyboard::macro('paste', function (string $element = null) {
            $this->type([
                OperatingSystem::onMac() ? WebDriverKeys::META : WebDriverKeys::CONTROL, 'v',
            ]);

            return $this;
        });
    }
}
```

`macro`函数接受名称作为其第一个参数，接受闭包作为第二个参数。当将宏作为`Keyboard`实例上的方法调用时，宏的闭包将被执行：

```php
$browser->click('@textarea')
    ->withKeyboard(fn (Keyboard $keyboard) => $keyboard->copy())
    ->click('@another-textarea')
    ->withKeyboard(fn (Keyboard $keyboard) => $keyboard->paste());
```

<a name="using-the-mouse"></a>
### 使用鼠标

<a name="clicking-on-elements"></a>
#### 单击元素

`click`方法可用于点击与给定CSS或Dusk选择器匹配的元素：

```php
$browser->click('.selector');
```

`clickAtXPath`方法可用于单击与给定 XPath 表达式匹配的元素：

```php
$browser->clickAtXPath('//div[@class = "selector"]');
```

`clickAtPoint`方法可用于单击相对于浏览器可视区域的给定坐标对处的最顶层元素：

```php
$browser->clickAtPoint($x = 0, $y = 0);
```

`doubleClick`方法可以用来模拟鼠标双击：

```php
$browser->doubleClick();

$browser->doubleClick('.selector');
```

`rightClick`方法可以用来模拟鼠标右键：

```php
$browser->rightClick();

$browser->rightClick('.selector');
```

`clickAndHold`方法可用于模拟单击并按住鼠标按钮。随后调用`releaseMouse`方法将撤消此行为并释放鼠标按钮：

```php
$browser->clickAndHold('.selector');

$browser->clickAndHold()
    ->pause(1000)
    ->releaseMouse();
```

`controlClick`方法可以用来模拟浏览器中的`ctrl+click`事件：

```php
$browser->controlClick();

$browser->controlClick('.selector');
```

`clickWhenVisible`或`clickWhenEnabled`方法可用于等待元素准备好，然后单击它一次：

```php
$browser->clickWhenVisible('@save-button');
$browser->clickWhenEnabled('@submit-button');
```

<a name="mouseover"></a>
#### 鼠标悬停

当需要将鼠标移动到与给定 CSS 或Dusk选择器匹配的元素上时，可以使用`mouseover`方法：

```php
$browser->mouseover('.selector');
```

<a name="drag-drop"></a>
#### 拖放

`drag`方法可用于将与给定选择器匹配的元素拖动到另一个元素：

```php
$browser->drag('.from-selector', '.to-selector');
```

或者，您可以沿单个方向拖动元素：

```php
$browser->dragLeft('.selector', $pixels = 10);
$browser->dragRight('.selector', $pixels = 10);
$browser->dragUp('.selector', $pixels = 10);
$browser->dragDown('.selector', $pixels = 10);
```

最后，您可以将元素拖动给定的偏移量：

```php
$browser->dragOffset('.selector', $x = 10, $y = 10);
```

<a name="javascript-dialogs"></a>
### JavaScript 对话框

Dusk提供多种与JavaScript对话框交互的方法。例如，您可以使用`waitForDialog`方法等待JavaScript对话框出现。此方法接受一个可选参数，指示等待对话框出现的秒数：

```php
$browser->waitForDialog($seconds = null);
```

`assertDialogOpened`方法可用于断言对话框已显示并包含给定的消息：

```php
$browser->assertDialogOpened('Dialog message');
```

如果JavaScript对话框包含提示，您可以使用`typeInDialog`方法在提示中输入一个值：

```php
$browser->typeInDialog('Hello World');
```

要通过单击“确定”按钮关闭打开的 JavaScript 对话框，您可以调用`acceptDialog`方法：

```php
$browser->acceptDialog();
```

要通过单击“取消”按钮关闭打开的 JavaScript 对话框，可以调用`dismissDialog`方法：

```php
$browser->dismissDialog();
```

<a name="interacting-with-iframes"></a>
### 与内联框架交互

如果需要与iframe内的元素进行交互，可以使用`withinFrame`方法。在提供给`withinFrame`方法的闭包内发生的所有元素交互都将限定在指定 iframe 的上下文中：

```php
$browser->withinFrame('#credit-card-details', function ($browser) {
    $browser->type('input[name="cardnumber"]', '4242424242424242')
        ->type('input[name="exp-date"]', '1224')
        ->type('input[name="cvc"]', '123')
        ->press('Pay');
});
```

<a name="scoping-selectors"></a>
### 范围选择器

有时，您可能希望执行多个操作，同时将所有操作的范围限定在给定选择器内。例如，您可能希望断言某些文本仅存在于表中，然后单击该表中的按钮。您可以使用`with`方法来完成此操作。在给予`with`方法的闭包内执行的所有操作都将限定在原始选择器范围内：

```php
$browser->with('.table', function (Browser $table) {
    $table->assertSee('Hello World')
        ->clickLink('Delete');
});
```

您有时可能需要在当前范围之外执行断言。您可以使用`elsewhere`和`elsewhereWhenAvailable`方法来完成此操作：

```php
$browser->with('.table', function (Browser $table) {
    // Current scope is `body .table`...

    $browser->elsewhere('.page-title', function (Browser $title) {
        // Current scope is `body .page-title`...
        $title->assertSee('Hello World');
    });

    $browser->elsewhereWhenAvailable('.page-title', function (Browser $title) {
        // Current scope is `body .page-title`...
        $title->assertSee('Hello World');
    });
});
```

<a name="waiting-for-elements"></a>
### 等待元素

在测试广泛使用 JavaScript 的应用程序时，通常需要“等待”某些元素或数据可用，然后再继续测试。 Dusk让这变得轻而易举。使用多种方法，您可以等待元素在页面上变得可见，甚至等到给定的 JavaScript 表达式计算为`true`。

<a name="waiting"></a>
#### 等待

如果你只是需要暂停测试给定的毫秒数，请使用`pause`方法：

```php
$browser->pause(1000);
```

如果仅当给定条件为`true`时才需要暂停测试，请使用`pauseIf`方法：

```php
$browser->pauseIf(App::environment('production'), 1000);
```

同样，如果需要暂停测试，除非给定条件为`true`，则可以使用`pauseUnless`方法：

```php
$browser->pauseUnless(App::environment('testing'), 1000);
```

<a name="waiting-for-selectors"></a>
#### 等待选择器

`waitFor`方法可用于暂停测试的执行，直到页面上显示与给定 CSS 或Dusk选择器匹配的元素。默认情况下，这将在引发异常之前暂停测试最多五秒。如有必要，您可以将自定义超时阈值作为第二个参数传递给该方法：

```php
// Wait a maximum of five seconds for the selector...
$browser->waitFor('.selector');

// Wait a maximum of one second for the selector...
$browser->waitFor('.selector', 1);
```

您还可以等到与给定选择器匹配的元素包含给定文本：

```php
// Wait a maximum of five seconds for the selector to contain the given text...
$browser->waitForTextIn('.selector', 'Hello World');

// Wait a maximum of one second for the selector to contain the given text...
$browser->waitForTextIn('.selector', 'Hello World', 1);
```

您还可以等到页面中缺少与给定选择器匹配的元素：

```php
// Wait a maximum of five seconds until the selector is missing...
$browser->waitUntilMissing('.selector');

// Wait a maximum of one second until the selector is missing...
$browser->waitUntilMissing('.selector', 1);
```

或者，您可以等到与给定选择器匹配的元素被启用或禁用：

```php
// Wait a maximum of five seconds until the selector is enabled...
$browser->waitUntilEnabled('.selector');

// Wait a maximum of one second until the selector is enabled...
$browser->waitUntilEnabled('.selector', 1);

// Wait a maximum of five seconds until the selector is disabled...
$browser->waitUntilDisabled('.selector');

// Wait a maximum of one second until the selector is disabled...
$browser->waitUntilDisabled('.selector', 1);
```

<a name="scoping-selectors-when-available"></a>
#### 范围选择器（如果可用）

有时，您可能希望等待与给定选择器匹配的元素出现，然后与该元素进行交互。例如，您可能希望等到模态窗口可用，然后按模态中的“确定”按钮。可以使用`whenAvailable`方法来完成此操作。在给定闭包内执行的所有元素操作都将限定在原始选择器范围内：

```php
$browser->whenAvailable('.modal', function (Browser $modal) {
    $modal->assertSee('Hello World')
        ->press('OK');
});
```

<a name="waiting-for-text"></a>
#### 等待短信

`waitForText`方法可以用来等待给定的文本显示在页面上：

```php
// Wait a maximum of five seconds for the text...
$browser->waitForText('Hello World');

// Wait a maximum of one second for the text...
$browser->waitForText('Hello World', 1);
```

您可以使用`waitUntilMissingText`方法等待页面中显示的文字被删除：

```php
// Wait a maximum of five seconds for the text to be removed...
$browser->waitUntilMissingText('Hello World');

// Wait a maximum of one second for the text to be removed...
$browser->waitUntilMissingText('Hello World', 1);
```

<a name="waiting-for-links"></a>
#### 等待链接

`waitForLink`方法可用于等待给定的链接文本显示在页面上：

```php
// Wait a maximum of five seconds for the link...
$browser->waitForLink('Create');

// Wait a maximum of one second for the link...
$browser->waitForLink('Create', 1);
```

<a name="waiting-for-inputs"></a>
#### 等待输入

`waitForInput`方法可用于等待给定的输入字段在页面上可见：

```php
// Wait a maximum of five seconds for the input...
$browser->waitForInput($field);

// Wait a maximum of one second for the input...
$browser->waitForInput($field, 1);
```

<a name="waiting-on-the-page-location"></a>
#### 等待页面位置

当进行路径断言（例如`$browser->assertPathIs('/home')`）时，如果`window.location.pathname`异步更新，断言可能会失败。您可以使用`waitForLocation`方法来等待位置为给定值：

```php
$browser->waitForLocation('/secret');
```

`waitForLocation`方法还可以用于等待当前窗口位置是完全限定的 URL：

```php
$browser->waitForLocation('https://example.com/path');
```

您也可以等待[命名路由的](/docs/{{version}}/routing#named-routes)地点：

```php
$browser->waitForRoute($routeName, $parameters);
```

<a name="waiting-for-page-reloads"></a>
#### 等待页面重新加载

如果执行操作后需要等待页面重新加载，请使用`waitForReload`方法：

```php
use Laravel\Dusk\Browser;

$browser->waitForReload(function (Browser $browser) {
    $browser->press('Submit');
})
->assertSee('Success!');
```

由于点击按钮后通常需要等待页面重新加载，因此为了方便，您可以使用`clickAndWaitForReload`方法：

```php
$browser->clickAndWaitForReload('.selector')
    ->assertSee('something');
```

<a name="waiting-on-javascript-expressions"></a>
#### 等待 JavaScript 表达式

有时您可能希望暂停测试的执行，直到给定的 JavaScript 表达式的计算结果为`true`。您可以使用`waitUntil`方法轻松完成此操作。将表达式传递给此方法时，不需要包含`return`关键字或结束分号：

```php
// Wait a maximum of five seconds for the expression to be true...
$browser->waitUntil('App.data.servers.length > 0');

// Wait a maximum of one second for the expression to be true...
$browser->waitUntil('App.data.servers.length > 0', 1);
```

<a name="waiting-on-vue-expressions"></a>
#### 等待 Vue 表达式

`waitUntilVue`和`waitUntilVueIsNot`方法可用于等待[Vue组件](https://vuejs.org)属性具有给定值：

```php
// Wait until the component attribute contains the given value...
$browser->waitUntilVue('user.name', 'Taylor', '@user');

// Wait until the component attribute doesn't contain the given value...
$browser->waitUntilVueIsNot('user.name', null, '@user');
```

<a name="waiting-for-javascript-events"></a>
#### 等待 JavaScript 事件

`waitForEvent`方法可用于暂停测试的执行，直到 JavaScript 事件发生：

```php
$browser->waitForEvent('load');
```

事件监听器附加到当前作用域，默认为`body`元素。当使用作用域选择器时，事件监听器将附加到匹配的元素：

```php
$browser->with('iframe', function (Browser $iframe) {
    // Wait for the iframe's load event...
    $iframe->waitForEvent('load');
});
```

您还可以提供一个选择器作为`waitForEvent`方法的第二个参数，以将事件监听器附加到特定元素：

```php
$browser->waitForEvent('load', '.selector');
```

您也可以等待`document`和`window`对象上的事件：

```php
// Wait until the document is scrolled...
$browser->waitForEvent('scroll', 'document');

// Wait a maximum of five seconds until the window is resized...
$browser->waitForEvent('resize', 'window', 5);
```

<a name="waiting-with-a-callback"></a>
#### 等待回调

Dusk中的许多“等待”方法都依赖于底层的`waitUsing`方法。你可以直接使用这个方法来等待给定的闭包返回`true`。 `waitUsing`方法接受等待的最大秒数、评估闭包的时间间隔、闭包以及可选的失败消息：

```php
$browser->waitUsing(10, 1, function () use ($something) {
    return $something->isReady();
}, "Something wasn't ready in time.");
```

<a name="scrolling-an-element-into-view"></a>
### 将元素滚动到视图中

有时您可能无法单击某个元素，因为它超出了浏览器的可视区域。 `scrollIntoView`方法将滚动浏览器窗口，直到给定选择器处的元素位于视图内：

```php
$browser->scrollIntoView('.selector')
    ->click('.selector');
```

<a name="available-assertions"></a>
## 可用断言

Dusk提供了您可以针对您的申请提出的各种断言。所有可用的断言都记录在下面的列表中：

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

[断言标题](#assert-title)
[断言标题包含](#assert-title-contains)
[断言 URL](#assert-url-is)
[断言方案](#assert-scheme-is)
[断言方案不存在](#assert-scheme-is-not)
[断言主机Is](#assert-host-is)
[断言主机不存在](#assert-host-is-not)
[断言端口](#assert-port-is)
[断言端口不存在](#assert-port-is-not)
[断言路径开始于](#assert-path-begins-with)
[断言路径结束方式](#assert-path-ends-with)
[断言路径包含](#assert-path-contains)
[断言路径Is](#assert-path-is)
[断言路径不存在](#assert-path-is-not)
[断言路由Is](#assert-route-is)
[断言查询字符串有](#assert-query-string-has)
[断言查询字符串缺失](#assert-query-string-missing)
[断言片段Is](#assert-fragment-is)
[断言片段开始于](#assert-fragment-begins-with)
[断言片段不存在](#assert-fragment-is-not)
[断言HasCookie](#assert-has-cookie)
[断言HasPlainCookie](#assert-has-plain-cookie)
[断言Cookie丢失](#assert-cookie-missing)
[断言PlainCookieMissing](#assert-plain-cookie-missing)
[断言Cookie值](#assert-cookie-value)
[断言PlainCookieValue](#assert-plain-cookie-value)
[断言参见](#assert-see)
[断言看不到](#assert-dont-see)
[断言查看](#assert-see-in)
[断言看不到](#assert-dont-see-in)
[断言查看任何内容](#assert-see-anything-in)
[断言SeeNothingIn](#assert-see-nothing-in)
[断言计数](#assert-count)
[断言脚本](#assert-script)
[断言源有](#assert-source-has)
[断言源缺失](#assert-source-missing)
[断言查看链接](#assert-see-link)
[断言看不到链接](#assert-dont-see-link)
[断言输入值](#assert-input-value)
[断言输入值不是](#assert-input-value-is-not)
[断言检查](#assert-checked)
[断言未检查](#assert-not-checked)
[断言不确定](#assert-indeterminate)
[断言RadioSelected](#assert-radio-selected)
[断言RadioNotSelected](#assert-radio-not-selected)
[断言选定](#assert-selected)
[断言未选择](#assert-not-selected)
[断言选择有选项](#assert-select-has-options)
[断言选择缺失选项](#assert-select-missing-options)
[断言选择有选项](#assert-select-has-option)
[断言选择缺失选项](#assert-select-missing-option)
[断言值](#assert-value)
[断言值不是](#assert-value-is-not)
[断言属性](#assert-attribute)
[断言属性缺失](#assert-attribute-missing)
[断言属性包含](#assert-attribute-contains)
[断言属性不包含](#assert-attribute-doesnt-contain)
[断言Aria属性](#assert-aria-attribute)
[断言数据属性](#assert-data-attribute)
[断言可见](#assert-visible)
[断言当前](#assert-present)
[断言不存在](#assert-not-present)
[断言缺失](#assert-missing)
[断言输入存在](#assert-input-present)
[断言输入缺失](#assert-input-missing)
[断言对话框已打开](#assert-dialog-opened)
[断言启用](#assert-enabled)
[断言禁用](#assert-disabled)
[断言按钮已启用](#assert-button-enabled)
[断言按钮禁用](#assert-button-disabled)
[断言焦点](#assert-focused)
[断言未聚焦](#assert-not-focused)
[断言已验证](#assert-authenticated)
[断言来宾](#assert-guest)
[断言AuthenticatedAs](#assert-authenticated-as)
[断言Vue](#assert-vue)
[断言VueIsNot](#assert-vue-is-not)
[断言Vue包含](#assert-vue-contains)
[断言Vue不包含](#assert-vue-doesnt-contain)

</div>

<a name="assert-title"></a>
#### 断言标题

断言页面标题与给定文本匹配：

```php
$browser->assertTitle($title);
```

<a name="assert-title-contains"></a>
#### 断言标题包含

断言页面标题包含给定文本：

```php
$browser->assertTitleContains($title);
```

<a name="assert-url-is"></a>
#### 断言 URL

断言当前 URL（不带查询字符串）与给定字符串匹配：

```php
$browser->assertUrlIs($url);
```

<a name="assert-scheme-is"></a>
#### 断言方案

断言当前 URL 方案与给定方案匹配：

```php
$browser->assertSchemeIs($scheme);
```

<a name="assert-scheme-is-not"></a>
#### 断言方案不存在

断言当前 URL 方案与给定方案不匹配：

```php
$browser->assertSchemeIsNot($scheme);
```

<a name="assert-host-is"></a>
#### 断言主机Is

断言当前 URL 主机与给定主机匹配：

```php
$browser->assertHostIs($host);
```

<a name="assert-host-is-not"></a>
#### 断言主机不存在

断言当前 URL 主机与给定主机不匹配：

```php
$browser->assertHostIsNot($host);
```

<a name="assert-port-is"></a>
#### 断言端口

断言当前 URL 端口与给定端口匹配：

```php
$browser->assertPortIs($port);
```

<a name="assert-port-is-not"></a>
#### 断言端口不存在

断言当前 URL 端口与给定端口不匹配：

```php
$browser->assertPortIsNot($port);
```

<a name="assert-path-begins-with"></a>
#### 断言路径开始于

断言当前 URL 路径以给定路径开头：

```php
$browser->assertPathBeginsWith('/home');
```

<a name="assert-path-ends-with"></a>
#### 断言路径结束方式

断言当前 URL 路径以给定路径结尾：

```php
$browser->assertPathEndsWith('/home');
```

<a name="assert-path-contains"></a>
#### 断言路径包含

断言当前 URL 路径包含给定路径：

```php
$browser->assertPathContains('/home');
```

<a name="assert-path-is"></a>
#### 断言路径Is

断言当前路径与给定路径匹配：

```php
$browser->assertPathIs('/home');
```

<a name="assert-path-is-not"></a>
#### 断言路径不存在

断言当前路径与给定路径不匹配：

```php
$browser->assertPathIsNot('/home');
```

<a name="assert-route-is"></a>
#### 断言路由Is

断言当前 URL 与给定的[命名路由的](/docs/{{version}}/routing#named-routes) URL 匹配：

```php
$browser->assertRouteIs($name, $parameters);
```

<a name="assert-query-string-has"></a>
#### 断言查询字符串有

断言给定的查询字符串参数存在：

```php
$browser->assertQueryStringHas($name);
```

断言给定的查询字符串参数存在并且具有给定值：

```php
$browser->assertQueryStringHas($name, $value);
```

<a name="assert-query-string-missing"></a>
#### 断言查询字符串缺失

断言缺少给定的查询字符串参数：

```php
$browser->assertQueryStringMissing($name);
```

<a name="assert-fragment-is"></a>
#### 断言片段Is

断言 URL 的当前哈希片段与给定片段匹配：

```php
$browser->assertFragmentIs('anchor');
```

<a name="assert-fragment-begins-with"></a>
#### 断言片段开始于

断言 URL 的当前哈希片段以给定片段开头：

```php
$browser->assertFragmentBeginsWith('anchor');
```

<a name="assert-fragment-is-not"></a>
#### 断言片段不存在

断言 URL 的当前哈希片段与给定片段不匹配：

```php
$browser->assertFragmentIsNot('anchor');
```

<a name="assert-has-cookie"></a>
#### 断言HasCookie

断言给定的加密 cookie 存在：

```php
$browser->assertHasCookie($name);
```

<a name="assert-has-plain-cookie"></a>
#### 断言HasPlainCookie

断言给定的未加密 cookie 存在：

```php
$browser->assertHasPlainCookie($name);
```

<a name="assert-cookie-missing"></a>
#### 断言Cookie丢失

断言给定的加密 cookie 不存在：

```php
$browser->assertCookieMissing($name);
```

<a name="assert-plain-cookie-missing"></a>
#### 断言PlainCookieMissing

断言给定的未加密 cookie 不存在：

```php
$browser->assertPlainCookieMissing($name);
```

<a name="assert-cookie-value"></a>
#### 断言Cookie值

断言加密的 cookie 具有给定值：

```php
$browser->assertCookieValue($name, $value);
```

<a name="assert-plain-cookie-value"></a>
#### 断言PlainCookieValue

断言未加密的 cookie 具有给定值：

```php
$browser->assertPlainCookieValue($name, $value);
```

<a name="assert-see"></a>
#### 断言参见

断言页面上存在给定的文本：

```php
$browser->assertSee($text);
```

<a name="assert-dont-see"></a>
#### 断言看不到

断言页面上不存在给定文本：

```php
$browser->assertDontSee($text);
```

<a name="assert-see-in"></a>
#### 断言查看

断言给定的文本存在于选择器中：

```php
$browser->assertSeeIn($selector, $text);
```

<a name="assert-dont-see-in"></a>
#### 断言看不到

断言给定的文本不存在于选择器中：

```php
$browser->assertDontSeeIn($selector, $text);
```

<a name="assert-see-anything-in"></a>
#### 断言查看任何内容

断言选择器中存在任何文本：

```php
$browser->assertSeeAnythingIn($selector);
```

<a name="assert-see-nothing-in"></a>
#### 断言SeeNothingIn

断言选择器中不存在任何文本：

```php
$browser->assertSeeNothingIn($selector);
```

<a name="assert-count"></a>
#### 断言计数

断言与给定选择器匹配的元素出现指定的次数：

```php
$browser->assertCount($selector, $count);
```

<a name="assert-script"></a>
#### 断言脚本

断言给定的 JavaScript 表达式计算结果为给定值：

```php
$browser->assertScript('window.isLoaded')
    ->assertScript('document.readyState', 'complete');
```

<a name="assert-source-has"></a>
#### 断言源有

断言页面上存在给定的源代码：

```php
$browser->assertSourceHas($code);
```

<a name="assert-source-missing"></a>
#### 断言源缺失

断言页面上不存在给定的源代码：

```php
$browser->assertSourceMissing($code);
```

<a name="assert-see-link"></a>
#### 断言查看链接

断言页面上存在给定的链接：

```php
$browser->assertSeeLink($linkText);
```

<a name="assert-dont-see-link"></a>
#### 断言看不到链接

断言页面上不存在给定的链接：

```php
$browser->assertDontSeeLink($linkText);
```

<a name="assert-input-value"></a>
#### 断言输入值

断言给定的输入字段具有给定的值：

```php
$browser->assertInputValue($field, $value);
```

<a name="assert-input-value-is-not"></a>
#### 断言输入值不是

断言给定的输入字段没有给定的值：

```php
$browser->assertInputValueIsNot($field, $value);
```

<a name="assert-checked"></a>
#### 断言检查

断言给定的复选框被选中：

```php
$browser->assertChecked($field);
```

<a name="assert-not-checked"></a>
#### 断言未检查

断言给定的复选框未被选中：

```php
$browser->assertNotChecked($field);
```

<a name="assert-indeterminate"></a>
#### 断言不确定

断言给定的复选框处于不确定状态：

```php
$browser->assertIndeterminate($field);
```

<a name="assert-radio-selected"></a>
#### 断言RadioSelected

断言选择了给定的无线电字段：

```php
$browser->assertRadioSelected($field, $value);
```

<a name="assert-radio-not-selected"></a>
#### 断言RadioNotSelected

断言未选择给定的无线电字段：

```php
$browser->assertRadioNotSelected($field, $value);
```

<a name="assert-selected"></a>
#### 断言选定

断言给定的下拉列表已选择给定值：

```php
$browser->assertSelected($field, $value);
```

<a name="assert-not-selected"></a>
#### 断言未选择

断言给定的下拉列表没有选择给定的值：

```php
$browser->assertNotSelected($field, $value);
```

<a name="assert-select-has-options"></a>
#### 断言选择有选项

断言给定的值数组可供选择：

```php
$browser->assertSelectHasOptions($field, $values);
```

<a name="assert-select-missing-options"></a>
#### 断言选择缺失选项

断言给定的值数组不可选择：

```php
$browser->assertSelectMissingOptions($field, $values);
```

<a name="assert-select-has-option"></a>
#### 断言选择有选项

断言可以在给定字段上选择给定值：

```php
$browser->assertSelectHasOption($field, $value);
```

<a name="assert-select-missing-option"></a>
#### 断言选择缺失选项

断言给定值不可选择：

```php
$browser->assertSelectMissingOption($field, $value);
```

<a name="assert-value"></a>
#### 断言值

断言与给定选择器匹配的元素具有给定值：

```php
$browser->assertValue($selector, $value);
```

<a name="assert-value-is-not"></a>
#### 断言值不是

断言与给定选择器匹配的元素不具有给定值：

```php
$browser->assertValueIsNot($selector, $value);
```

<a name="assert-attribute"></a>
#### 断言属性

断言与给定选择器匹配的元素在提供的属性中具有给定值：

```php
$browser->assertAttribute($selector, $attribute, $value);
```

<a name="assert-attribute-missing"></a>
#### 断言属性缺失

断言与给定选择器匹配的元素缺少提供的属性：

```php
$browser->assertAttributeMissing($selector, $attribute);
```

<a name="assert-attribute-contains"></a>
#### 断言属性包含

断言与给定选择器匹配的元素包含提供的属性中的给定值：

```php
$browser->assertAttributeContains($selector, $attribute, $value);
```

<a name="assert-attribute-doesnt-contain"></a>
#### 断言属性不包含

断言与给定选择器匹配的元素不包含提供的属性中的给定值：

```php
$browser->assertAttributeDoesntContain($selector, $attribute, $value);
```

<a name="assert-aria-attribute"></a>
#### 断言Aria属性

断言与给定选择器匹配的元素在提供的 aria 属性中具有给定值：

```php
$browser->assertAriaAttribute($selector, $attribute, $value);
```

例如，给定标记`<button aria-label="Add"></button>`，您可以对`aria-label`属性进行断言，如下所示：

```php
$browser->assertAriaAttribute('button', 'label', 'Add');
```

<a name="assert-data-attribute"></a>
#### 断言数据属性

断言与给定选择器匹配的元素在提供的数据属性中具有给定值：

```php
$browser->assertDataAttribute($selector, $attribute, $value);
```

例如，给定标记`<tr id="row-1" data-content="attendees"></tr>`，您可以对`data-content`属性进行断言，如下所示：

```php
$browser->assertDataAttribute('#row-1', 'content', 'attendees');
```

<a name="assert-visible"></a>
#### 断言可见

断言与给定选择器匹配的元素可见：

```php
$browser->assertVisible($selector);
```

<a name="assert-present"></a>
#### 断言当前

断言源中存在与给定选择器匹配的元素：

```php
$browser->assertPresent($selector);
```

<a name="assert-not-present"></a>
#### 断言不存在

断言源中不存在与给定选择器匹配的元素：

```php
$browser->assertNotPresent($selector);
```

<a name="assert-missing"></a>
#### 断言缺失

断言与给定选择器匹配的元素不可见：

```php
$browser->assertMissing($selector);
```

<a name="assert-input-present"></a>
#### 断言输入存在

断言存在给定名称的输入：

```php
$browser->assertInputPresent($name);
```

<a name="assert-input-missing"></a>
#### 断言输入缺失

断言源中不存在具有给定名称的输入：

```php
$browser->assertInputMissing($name);
```

<a name="assert-dialog-opened"></a>
#### 断言对话框已打开

断言已打开包含给定消息的 JavaScript 对话框：

```php
$browser->assertDialogOpened($message);
```

<a name="assert-enabled"></a>
#### 断言启用

断言给定字段已启用：

```php
$browser->assertEnabled($field);
```

<a name="assert-disabled"></a>
#### 断言禁用

断言给定字段已禁用：

```php
$browser->assertDisabled($field);
```

<a name="assert-button-enabled"></a>
#### 断言按钮已启用

断言给定的按钮已启用：

```php
$browser->assertButtonEnabled($button);
```

<a name="assert-button-disabled"></a>
#### 断言按钮禁用

断言给定的按钮被禁用：

```php
$browser->assertButtonDisabled($button);
```

<a name="assert-focused"></a>
#### 断言焦点

断言给定的字段是焦点：

```php
$browser->assertFocused($field);
```

<a name="assert-not-focused"></a>
#### 断言未聚焦

断言给定字段没有聚焦：

```php
$browser->assertNotFocused($field);
```

<a name="assert-authenticated"></a>
#### 断言已验证

断言用户已通过身份验证：

```php
$browser->assertAuthenticated();
```

<a name="assert-guest"></a>
#### 断言来宾

断言用户未经过身份验证：

```php
$browser->assertGuest();
```

<a name="assert-authenticated-as"></a>
#### 断言AuthenticatedAs

断言用户已通过给定用户的身份验证：

```php
$browser->assertAuthenticatedAs($user);
```

<a name="assert-vue"></a>
#### 断言Vue

Dusk甚至允许您对[Vue组件](https://vuejs.org)数据的状态做出断言。例如，假设您的应用程序包含以下 Vue 组件：

    // HTML...

    <profile dusk="profile-component"></profile>

    // Component Definition...

    Vue.component('profile', {
        template: '<div>{{ user.name }}</div>',

        data: function () {
            return {
                user: {
                    name: 'Taylor'
                }
            };
        }
    });

您可以像这样断言 Vue 组件的状态：

```php tab=Pest
test('vue', function () {
    $this->browse(function (Browser $browser) {
        $browser->visit('/')
            ->assertVue('user.name', 'Taylor', '@profile-component');
    });
});
```

```php tab=PHPUnit
/**
 * A basic Vue test example.
 */
public function test_vue(): void
{
    $this->browse(function (Browser $browser) {
        $browser->visit('/')
            ->assertVue('user.name', 'Taylor', '@profile-component');
    });
}
```

<a name="assert-vue-is-not"></a>
#### 断言VueIsNot

断言给定的 Vue 组件数据属性与给定值不匹配：

```php
$browser->assertVueIsNot($property, $value, $componentSelector = null);
```

<a name="assert-vue-contains"></a>
#### 断言Vue包含

断言给定的 Vue 组件数据属性是一个数组并包含给定的值：

```php
$browser->assertVueContains($property, $value, $componentSelector = null);
```

<a name="assert-vue-doesnt-contain"></a>
#### 断言Vue不包含

断言给定的 Vue 组件数据属性是一个数组并且不包含给定的值：

```php
$browser->assertVueDoesntContain($property, $value, $componentSelector = null);
```

<a name="pages"></a>
## 页数

有时，测试需要按顺序执行多个复杂的操作。这会使您的测试更难阅读和理解。 Dusk 页面允许您定义表达动作，然后可以通过单一方法在给定页面上执行这些动作。页面还允许您为应用程序或单个页面定义通用选择器的快捷方式。

<a name="generating-pages"></a>
### 生成页面

要生成页面对象，执行`dusk:page` Artisan命令。所有的页面对象都会被放置在你的应用程序的`tests/Browser/Pages`目录中：

```shell
php artisan dusk:page Login
```

<a name="configuring-pages"></a>
### 配置页面

页面默认有`url`、`assert`、`elements`三种方式。我们现在讨论`url`和`assert`方法。 `elements`方法将是[下面更详细地讨论](#shorthand-selectors)。

<a name="the-url-method"></a>
#### `url`方法

`url`方法应该返回代表该页面的URL的路径。 Dusk在浏览器中导航到该页面时将使用此URL：

```php
/**
 * Get the URL for the page.
 */
public function url(): string
{
    return '/login';
}
```

<a name="the-assert-method"></a>
#### `assert`方法

`assert`方法可以做出任何必要的断言来验证浏览器是否确实位于给定页面上。实际上没有必要在这个方法中放置任何东西；但是，如果您愿意，您可以自由地做出这些断言。导航到该页面时，这些断言将自动运行：

```php
/**
 * Assert that the browser is on the page.
 */
public function assert(Browser $browser): void
{
    $browser->assertPathIs($this->url());
}
```

<a name="navigating-to-pages"></a>
### 导航至页面

一旦定义了页面，您可以使用`visit`方法导航到该页面：

```php
use Tests\Browser\Pages\Login;

$browser->visit(new Login);
```

有时您可能已经位于给定页面上，并且需要将该页面的选择器和方法“加载”到当前测试上下文中。当按下按钮并重定向到给定页面而没有明确导航到该页面时，这种情况很常见。这种情况，你可以使用`on`方法来加载页面：

```php
use Tests\Browser\Pages\CreatePlaylist;

$browser->visit('/dashboard')
    ->clickLink('Create Playlist')
    ->on(new CreatePlaylist)
    ->assertSee('@create');
```

<a name="shorthand-selectors"></a>
### 速记选择器

页面类中的`elements`方法允许您为页面上的任何 CSS 选择器定义快速、易于记住的快捷方式。例如，让我们为应用程序登录页面的“电子邮件”输入字段定义一个快捷方式：

```php
/**
 * Get the element shortcuts for the page.
 *
 * @return array<string, string>
 */
public function elements(): array
{
    return [
        '@email' => 'input[name=email]',
    ];
}
```

一旦定义了快捷方式，您就可以在通常使用完整 CSS 选择器的任何地方使用简写选择器：

```php
$browser->type('@email', 'taylor@laravel.com');
```

<a name="global-shorthand-selectors"></a>
#### 全局速记选择器

安装Dusk后，`tests/Browser/Pages`目录下会放置一个`Page`基类。该类包含一个`siteElements`方法，可用于定义全局速记选择器，该选择器应在整个应用程序的每个页面上可用：

```php
/**
 * Get the global element shortcuts for the site.
 *
 * @return array<string, string>
 */
public static function siteElements(): array
{
    return [
        '@element' => '#selector',
    ];
}
```

<a name="page-methods"></a>
### 页面方法

除了页面上定义的默认方法之外，您还可以定义在整个测试中使用的其他方法。例如，假设我们正在构建一个音乐管理应用程序。应用程序一页的常见操作可能是创建播放列表。您可以在页面类上定义一个`createPlaylist`方法，而不是在每个测试中重写创建播放列表的逻辑：

```php
<?php

namespace Tests\Browser\Pages;

use Laravel\Dusk\Browser;
use Laravel\Dusk\Page;

class Dashboard extends Page
{
    // Other page methods...

    /**
     * Create a new playlist.
     */
    public function createPlaylist(Browser $browser, string $name): void
    {
        $browser->type('name', $name)
            ->check('share')
            ->press('Create Playlist');
    }
}
```

定义该方法后，您可以在使用该页面的任何测试中使用它。浏览器实例将自动作为第一个参数传递给自定义页面方法：

```php
use Tests\Browser\Pages\Dashboard;

$browser->visit(new Dashboard)
    ->createPlaylist('My Playlist')
    ->assertSee('My Playlist');
```

<a name="components"></a>
## 组件

组件类似于Dusk的“页面对象”，但用于在整个应用程序中重复使用的 UI 和功能，例如导航栏或通知窗口。因此，组件不绑定到特定的 URL。

<a name="generating-components"></a>
### 生成组件

要生成元件，执行`dusk:component` Artisan命令。新组件放置在`tests/Browser/Components`目录下：

```shell
php artisan dusk:component DatePicker
```

如上所示，“日期选择器”是可能存在于整个应用程序的各个页面上的组件示例。手动编写浏览器自动化逻辑以在整个测试套件中的数十个测试中选择日期可能会变得很麻烦。相反，我们可以定义一个Dusk组件来表示日期选择器，从而允许我们将该逻辑封装在组件中：

```php
<?php

namespace Tests\Browser\Components;

use Laravel\Dusk\Browser;
use Laravel\Dusk\Component as BaseComponent;

class DatePicker extends BaseComponent
{
    /**
     * Get the root selector for the component.
     */
    public function selector(): string
    {
        return '.date-picker';
    }

    /**
     * Assert that the browser page contains the component.
     */
    public function assert(Browser $browser): void
    {
        $browser->assertVisible($this->selector());
    }

    /**
     * Get the element shortcuts for the component.
     *
     * @return array<string, string>
     */
    public function elements(): array
    {
        return [
            '@date-field' => 'input.datepicker-input',
            '@year-list' => 'div > div.datepicker-years',
            '@month-list' => 'div > div.datepicker-months',
            '@day-list' => 'div > div.datepicker-days',
        ];
    }

    /**
     * Select the given date.
     */
    public function selectDate(Browser $browser, int $year, int $month, int $day): void
    {
        $browser->click('@date-field')
            ->within('@year-list', function (Browser $browser) use ($year) {
                $browser->click($year);
            })
            ->within('@month-list', function (Browser $browser) use ($month) {
                $browser->click($month);
            })
            ->within('@day-list', function (Browser $browser) use ($day) {
                $browser->click($day);
            });
    }
}
```

<a name="using-components"></a>
### 使用组件

定义组件后，我们可以轻松地从任何测试的日期选择器中选择日期。而且，如果选择日期所需的逻辑发生变化，我们只需要更新组件：

```php tab=Pest
<?php

use Illuminate\Foundation\Testing\DatabaseMigrations;
use Tests\Browser\Components\DatePicker;

pest()->use(DatabaseMigrations::class);

test('basic example', function () {
    $this->browse(function (Browser $browser) {
        $browser->visit('/')
            ->within(new DatePicker, function (Browser $browser) {
                $browser->selectDate(2019, 1, 30);
            })
            ->assertSee('January');
    });
});
```

```php tab=PHPUnit
<?php

namespace Tests\Browser;

use Illuminate\Foundation\Testing\DatabaseMigrations;
use Laravel\Dusk\Browser;
use Tests\Browser\Components\DatePicker;
use Tests\DuskTestCase;

class ExampleTest extends DuskTestCase
{
    /**
     * A basic component test example.
     */
    public function test_basic_example(): void
    {
        $this->browse(function (Browser $browser) {
            $browser->visit('/')
                ->within(new DatePicker, function (Browser $browser) {
                    $browser->selectDate(2019, 1, 30);
                })
                ->assertSee('January');
        });
    }
}
```

`component`方法可用于检索给定组件范围内的浏览器实例：

```php
$datePicker = $browser->component(new DatePickerComponent);

$datePicker->selectDate(2019, 1, 30);

$datePicker->assertSee('January');
```

<a name="continuous-integration"></a>
## 持续集成

> [!WARNING]
> 大多数Dusk持续集成配置期望您的Laravel应用程序使用端口 8000 上的内置PHP开发服务器提供服务。因此，在继续之前，您应该确保您的持续集成环境的`APP_URL`环境变量值为`http://127.0.0.1:8000`。

<a name="running-tests-on-heroku-ci"></a>
### Heroku CI

要在[Heroku CI](https://www.heroku.com/continuous-integration)上运行Dusk测试，请将以下 Google Chrome 构建包和脚本添加到您的 Heroku `app.json`文件中：

```json
{
  "environments": {
    "test": {
      "buildpacks": [
        { "url": "heroku/php" },
        { "url": "https://github.com/heroku/heroku-buildpack-chrome-for-testing" }
      ],
      "scripts": {
        "test-setup": "cp .env.testing .env",
        "test": "nohup bash -c './vendor/laravel/dusk/bin/chromedriver-linux --port=9515 > /dev/null 2>&1 &' && nohup bash -c 'php artisan serve --no-reload > /dev/null 2>&1 &' && php artisan dusk"
      }
    }
  }
}
```

<a name="running-tests-on-travis-ci"></a>
### 特拉维斯·西尔

要在[特拉维斯·西尔](https://travis-ci.org)上运行Dusk测试，请使用以下`.travis.yml`配置。由于 Travis CI 不是图形环境，因此我们需要采取一些额外的步骤才能启动 Chrome 浏览器。另外，我们将使用`php artisan serve`来启动PHP的内置Web服务器：

```yaml
language: php

php:
  - 8.2

addons:
  chrome: stable

install:
  - cp .env.testing .env
  - travis_retry composer install --no-interaction --prefer-dist
  - php artisan key:generate
  - php artisan dusk:chrome-driver

before_script:
  - google-chrome-stable --headless --disable-gpu --remote-debugging-port=9222 http://localhost &
  - php artisan serve --no-reload &

script:
  - php artisan dusk
```

<a name="running-tests-on-github-actions"></a>
### GitHub 操作

如果您使用[GitHub 操作](https://github.com/features/actions)来运行Dusk测试，您可以使用以下配置文件作为起点。与 TravisCI 一样，我们将使用`php artisan serve`命令来启动PHP的内置 Web 服务器：

```yaml
name: CI
on: [push]
jobs:

  dusk-php:
    runs-on: ubuntu-latest
    env:
      APP_URL: "http://127.0.0.1:8000"
      DB_USERNAME: root
      DB_PASSWORD: root
      MAIL_MAILER: log
    steps:
      - uses: actions/checkout@v5
      - name: Prepare The Environment
        run: cp .env.example .env
      - name: Create Database
        run: |
          sudo systemctl start mysql
          mysql --user="root" --password="root" -e "CREATE DATABASE \`my-database\` character set UTF8mb4 collate utf8mb4_bin;"
      - name: Install Composer Dependencies
        run: composer install --no-progress --prefer-dist --optimize-autoloader
      - name: Generate Application Key
        run: php artisan key:generate
      - name: Upgrade Chrome Driver
        run: php artisan dusk:chrome-driver --detect
      - name: Start Chrome Driver
        run: ./vendor/laravel/dusk/bin/chromedriver-linux --port=9515 &
      - name: Run Laravel Server
        run: php artisan serve --no-reload &
      - name: Run Dusk Tests
        run: php artisan dusk
      - name: Upload Screenshots
        if: failure()
        uses: actions/upload-artifact@v4
        with:
          name: screenshots
          path: tests/Browser/screenshots
      - name: Upload Console Logs
        if: failure()
        uses: actions/upload-artifact@v4
        with:
          name: console
          path: tests/Browser/console
```

<a name="running-tests-on-chipper-ci"></a>
### 奇珀 CI

如果您使用[奇珀 CI](https://chipperci.com)来运行Dusk测试，您可以使用以下配置文件作为起点。我们将使用PHP的内置服务器来运行Laravel，以便我们可以监听请求：

```yaml
# file .chipperci.yml
version: 1

environment:
  php: 8.2
  node: 16

# Include Chrome in the build environment
services:
  - dusk

# Build all commits
on:
   push:
      branches: .*

pipeline:
  - name: Setup
    cmd: |
      cp -v .env.example .env
      composer install --no-interaction --prefer-dist --optimize-autoloader
      php artisan key:generate

      # Create a dusk env file, ensuring APP_URL uses BUILD_HOST
      cp -v .env .env.dusk.ci
      sed -i "s@APP_URL=.*@APP_URL=http://$BUILD_HOST:8000@g" .env.dusk.ci

  - name: Compile Assets
    cmd: |
      npm ci --no-audit
      npm run build

  - name: Browser Tests
    cmd: |
      php -S [::0]:8000 -t public 2>server.log &
      sleep 2
      php artisan dusk:chrome-driver $CHROME_DRIVER
      php artisan dusk --env=ci
```

要了解有关在 Chipper CI 上运行Dusk测试的更多信息，包括如何使用数据库，请参阅[Chipper CI 官方文档](https://chipperci.com/docs/testing/laravel-dusk-new/)。
