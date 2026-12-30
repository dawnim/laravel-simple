# HTTP 测试

- [简介](#introduction)
- [提出请求](#making-requests)
    - [自定义请求标头](#customizing-request-headers)
    - [Cookie](#cookies)
    - [会话/身份验证](#session-and-authentication)
    - [调试响应](#debugging-responses)
    - [异常处理](#exception-handling)
- [测试 JSON API](#testing-json-apis)
    - [链式 JSON 测试](#fluent-json-testing)
- [测试文件上传](#testing-file-uploads)
- [测试视图](#testing-views)
    - [渲染Blade及组件](#rendering-blade-and-components)
- [缓存路由](#caching-routes)
- [可用断言](#available-assertions)
    - [响应断言](#response-assertions)
    - [身份验证断言](#authentication-assertions)
    - [验证断言](#validation-assertions)

<a name="introduction"></a>
## 简介

Laravel提供了一个非常链式 API，用于向您的应用程序发出 HTTP 请求并检查响应。例如，看一下下面定义的功能测试：

```php tab=Pest
<?php

test('the application returns a successful response', function () {
    $response = $this->get('/');

    $response->assertStatus(200);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_the_application_returns_a_successful_response(): void
    {
        $response = $this->get('/');

        $response->assertStatus(200);
    }
}
```

`get`方法向应用程序发出`GET`请求，而`assertStatus`方法断言返回的响应应具有给定的 HTTP 状态代码。除了这个简单的断言之外，Laravel还包含各种断言，用于检查响应头、内容、JSON 结构等。

<a name="making-requests"></a>
## 提出请求

要向您的应用程序发出请求，您可以在测试中调用`get`、`post`、`put`、`patch`或`delete`方法。这些方法实际上并不向您的应用程序发出“真正的”HTTP 请求。相反，整个网络请求是在内部模拟的。

测试请求方法不返回`Illuminate\Http\Response`实例，而是返回`Illuminate\Testing\TestResponse`实例，它提供了[各种有用的断言](#available-assertions)，允许您检查应用程序的响应：

```php tab=Pest
<?php

test('basic request', function () {
    $response = $this->get('/');

    $response->assertStatus(200);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_a_basic_request(): void
    {
        $response = $this->get('/');

        $response->assertStatus(200);
    }
}
```

一般来说，您的每个测试应该只向您的应用程序发出一个请求。如果在单个测试方法中执行多个请求，可能会出现意外行为。

> [!NOTE]
> 为了方便起见，运行测试时会自动禁用CSRF中间件。

<a name="customizing-request-headers"></a>
### 自定义请求标头

在将请求发送到应用程序之前，您可以使用`withHeaders`方法来自定义请求的标头。此方法允许您向请求添加任何您想要的自定义标头：

```php tab=Pest
<?php

test('interacting with headers', function () {
    $response = $this->withHeaders([
        'X-Header' => 'Value',
    ])->post('/user', ['name' => 'Sally']);

    $response->assertStatus(201);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic functional test example.
     */
    public function test_interacting_with_headers(): void
    {
        $response = $this->withHeaders([
            'X-Header' => 'Value',
        ])->post('/user', ['name' => 'Sally']);

        $response->assertStatus(201);
    }
}
```

<a name="cookies"></a>
### Cookie

您可以在发出请求之前使用`withCookie`或`withCookies`方法设置cookie值。 `withCookie`方法接受 cookie 名称和值作为其两个参数，而`withCookies`方法接受名称/值对数组：

```php tab=Pest
<?php

test('interacting with cookies', function () {
    $response = $this->withCookie('color', 'blue')->get('/');

    $response = $this->withCookies([
        'color' => 'blue',
        'name' => 'Taylor',
    ])->get('/');

    //
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_interacting_with_cookies(): void
    {
        $response = $this->withCookie('color', 'blue')->get('/');

        $response = $this->withCookies([
            'color' => 'blue',
            'name' => 'Taylor',
        ])->get('/');

        //
    }
}
```

<a name="session-and-authentication"></a>
### 会话/身份验证

Laravel提供了几个在HTTP测试期间与会话交互的助手。首先，您可以使用`withSession`方法将会话数据设置到给定的数组中。这对于在向应用程序发出请求之前加载数据会话非常有用：

```php tab=Pest
<?php

test('interacting with the session', function () {
    $response = $this->withSession(['banned' => false])->get('/');

    //
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_interacting_with_the_session(): void
    {
        $response = $this->withSession(['banned' => false])->get('/');

        //
    }
}
```

Laravel的会话通常用于维护当前经过身份验证的用户的状态。因此，`actingAs`辅助方法提供了一种简单的方法来将给定用户验证为当前用户。例如，我们可以使用[模型工厂](/docs/{{version}}/eloquent-factories)来生成并验证用户：

```php tab=Pest
<?php

use App\Models\User;

test('an action that requires authentication', function () {
    $user = User::factory()->create();

    $response = $this->actingAs($user)
        ->withSession(['banned' => false])
        ->get('/');

    //
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Models\User;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_an_action_that_requires_authentication(): void
    {
        $user = User::factory()->create();

        $response = $this->actingAs($user)
            ->withSession(['banned' => false])
            ->get('/');

        //
    }
}
```

您还可以通过将防护名称作为第二个参数传递给`actingAs`方法来指定应使用哪个防护来验证给定用户。提供给`actingAs`方法的守卫也将成为测试期间的默认守卫：

```php
$this->actingAs($user, 'web');
```

如果您想确保请求未经验证，可以使用`actingAsGuest`方法：

```php
$this->actingAsGuest();
```

<a name="debugging-responses"></a>
### 调试响应

向您的应用程序发出测试请求后，可以使用`dump`、`dumpHeaders`和`dumpSession`方法来检查和调试响应内容：

```php tab=Pest
<?php

test('basic test', function () {
    $response = $this->get('/');

    $response->dump();
    $response->dumpHeaders();
    $response->dumpSession();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_basic_test(): void
    {
        $response = $this->get('/');

        $response->dump();
        $response->dumpHeaders();
        $response->dumpSession();
    }
}
```

或者，您可以使用`dd`、`ddHeaders`、`ddBody`、`ddJson`和`ddSession`方法转储有关响应的信息，然后停止执行：

```php tab=Pest
<?php

test('basic test', function () {
    $response = $this->get('/');

    $response->dd();
    $response->ddHeaders();
    $response->ddBody();
    $response->ddJson();
    $response->ddSession();
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_basic_test(): void
    {
        $response = $this->get('/');

        $response->dd();
        $response->ddHeaders();
        $response->ddBody();
        $response->ddJson();
        $response->ddSession();
    }
}
```

<a name="exception-handling"></a>
### 异常处理

有时您可能需要测试您的应用程序是否引发特定异常。为了实现这一点，您可以通过`Exceptions`门面“模拟”异常处理函数。一旦异常处理函数被模拟，您可以利用`assertReported`和`assertNotReported`方法对请求期间抛出的异常进行断言：

```php tab=Pest
<?php

use App\Exceptions\InvalidOrderException;
use Illuminate\Support\Facades\Exceptions;

test('exception is thrown', function () {
    Exceptions::fake();

    $response = $this->get('/order/1');

    // Assert an exception was thrown...
    Exceptions::assertReported(InvalidOrderException::class);

    // Assert against the exception...
    Exceptions::assertReported(function (InvalidOrderException $e) {
        return $e->getMessage() === 'The order was invalid.';
    });
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Exceptions\InvalidOrderException;
use Illuminate\Support\Facades\Exceptions;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic test example.
     */
    public function test_exception_is_thrown(): void
    {
        Exceptions::fake();

        $response = $this->get('/');

        // Assert an exception was thrown...
        Exceptions::assertReported(InvalidOrderException::class);

        // Assert against the exception...
        Exceptions::assertReported(function (InvalidOrderException $e) {
            return $e->getMessage() === 'The order was invalid.';
        });
    }
}
```

`assertNotReported`和`assertNothingReported`方法可以用来断言请求期间没有抛出给定的异常或者没有抛出异常：

```php
Exceptions::assertNotReported(InvalidOrderException::class);

Exceptions::assertNothingReported();
```

您可以在发出请求之前调用`withoutExceptionHandling`方法来完全禁用给定请求的异常处理：

```php
$response = $this->withoutExceptionHandling()->get('/');
```

此外，如果您想确保您的应用程序没有使用已被PHP语言或您的应用程序正在使用的库弃用的功能，您可以在提出请求之前调用`withoutDeprecationHandling`方法。当禁用弃用处理时，弃用警告将转换为异常，从而导致测试失败：

```php
$response = $this->withoutDeprecationHandling()->get('/');
```

`assertThrows`方法可用于断言给定闭包中的代码抛出指定类型的异常：

```php
$this->assertThrows(
    fn () => (new ProcessOrder)->execute(),
    OrderInvalid::class
);
```

如果你想检查抛出的异常并对其进行断言，你可以提供一个闭包作为`assertThrows`方法的第二个参数：

```php
$this->assertThrows(
    fn () => (new ProcessOrder)->execute(),
    fn (OrderInvalid $e) => $e->orderId() === 123
);
```

`assertDoesntThrow`方法可用于断言给定闭包内的代码不会抛出任何异常：

```php
$this->assertDoesntThrow(fn () => (new ProcessOrder)->execute());
```

<a name="testing-json-apis"></a>
## 测试 JSON API

Laravel还提供了几个用于测试 JSON API 及其响应的帮助程序。例如，`json`、`getJson`、`postJson`、`putJson`、`patchJson`、`deleteJson`和`optionsJson`方法可用于发出带有各种HTTP动词的JSON请求。您还可以轻松地将数据和标头传递给这些方法。首先，让我们编写一个测试，向`/api/user`发出`POST`请求，并断言返回了预期的 JSON 数据：

```php tab=Pest
<?php

test('making an api request', function () {
    $response = $this->postJson('/api/user', ['name' => 'Sally']);

    $response
        ->assertStatus(201)
        ->assertJson([
            'created' => true,
        ]);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic functional test example.
     */
    public function test_making_an_api_request(): void
    {
        $response = $this->postJson('/api/user', ['name' => 'Sally']);

        $response
            ->assertStatus(201)
            ->assertJson([
                'created' => true,
            ]);
    }
}
```

此外，JSON 响应数据可以作为响应上的数组变量进行访问，使您可以方便地检查 JSON 响应中返回的各个值：

```php tab=Pest
expect($response['created'])->toBeTrue();
```

```php tab=PHPUnit
$this->assertTrue($response['created']);
```

> [!NOTE]
> `assertJson`方法将响应转换为数组，以验证给定数组是否存在于应用程序返回的 JSON 响应中。因此，如果 JSON 响应中存在其他属性，只要给定片段存在，此测试仍然会通过。

<a name="verifying-exact-match"></a>
#### 断言 JSON 精确匹配

如前所述，`assertJson`方法可用于断言 JSON 响应中存在 JSON 片段。如果你想验证给定的数组**完全匹配**你的应用程序返回的JSON，你应该使用`assertExactJson`方法：

```php tab=Pest
<?php

test('asserting an exact json match', function () {
    $response = $this->postJson('/user', ['name' => 'Sally']);

    $response
        ->assertStatus(201)
        ->assertExactJson([
            'created' => true,
        ]);
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic functional test example.
     */
    public function test_asserting_an_exact_json_match(): void
    {
        $response = $this->postJson('/user', ['name' => 'Sally']);

        $response
            ->assertStatus(201)
            ->assertExactJson([
                'created' => true,
            ]);
    }
}
```

<a name="verifying-json-paths"></a>
#### 对 JSON 路径进行断言

如果您想验证 JSON 响应是否包含指定路径上的给定数据，您应该使用`assertJsonPath`方法：

```php tab=Pest
<?php

test('asserting a json path value', function () {
    $response = $this->postJson('/user', ['name' => 'Sally']);

    $response
        ->assertStatus(201)
        ->assertJsonPath('team.owner.name', 'Darian');
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    /**
     * A basic functional test example.
     */
    public function test_asserting_a_json_paths_value(): void
    {
        $response = $this->postJson('/user', ['name' => 'Sally']);

        $response
            ->assertStatus(201)
            ->assertJsonPath('team.owner.name', 'Darian');
    }
}
```

`assertJsonPath`方法还接受一个闭包，它可用于动态确定断言是否应该通过：

```php
$response->assertJsonPath('team.owner.name', fn (string $name) => strlen($name) >= 3);
```

如果需要一次断言多个JSON路径，可以使用`assertJsonPaths`方法。每条路径的期望值也可能是一个闭包：

```php
$response->assertJsonPaths([
    'team.owner.name' => 'Darian',
    'team.owner.email' => fn (string $email) => str($email)->is('*@laravel.com'),
    'team.members.0.name' => 'Sally',
]);
```

您可以使用`assertJsonMissingPaths`方法断言响应中缺少多个 JSON 路径：

```php
$response->assertJsonMissingPaths([
    'team.owner.password',
    'team.members.0.api_token',
]);
```

<a name="fluent-json-testing"></a>
### 链式 JSON 测试

Laravel还提供了一种流畅测试应用程序 JSON 响应的美妙方法。首先，将一个闭包传递给`assertJson`方法。该闭包将通过`Illuminate\Testing\Fluent\AssertableJson`的实例调用，该实例可用于针对应用程序返回的 JSON 进行断言。 `where`方法可用于对 JSON 的特定属性进行断言，而`missing`方法可用于断言 JSON 中缺少特定属性：

```php tab=Pest
use Illuminate\Testing\Fluent\AssertableJson;

test('fluent json', function () {
    $response = $this->getJson('/users/1');

    $response
        ->assertJson(fn (AssertableJson $json) =>
            $json->where('id', 1)
                ->where('name', 'Victoria Faith')
                ->where('email', fn (string $email) => str($email)->is('victoria@gmail.com'))
                ->whereNot('status', 'pending')
                ->missing('password')
                ->etc()
        );
});
```

```php tab=PHPUnit
use Illuminate\Testing\Fluent\AssertableJson;

/**
 * A basic functional test example.
 */
public function test_fluent_json(): void
{
    $response = $this->getJson('/users/1');

    $response
        ->assertJson(fn (AssertableJson $json) =>
            $json->where('id', 1)
                ->where('name', 'Victoria Faith')
                ->where('email', fn (string $email) => str($email)->is('victoria@gmail.com'))
                ->whereNot('status', 'pending')
                ->missing('password')
                ->etc()
        );
}
```

#### 了解`etc`方法

在上面的示例中，您可能已经注意到我们在断言链末尾调用了`etc`方法。该方法通知LaravelJSON 对象上可能存在其他属性。如果不使用`etc`方法，如果 JSON 对象上存在其他未断言的属性，则测试将失败。

此行为背后的目的是通过强制您显式针对属性做出断言或通过`etc`方法显式允许其他属性，从而防止您无意中暴露 JSON 响应中的敏感信息。

但是，您应该注意，在断言链中不包含`etc`方法并不能确保其他属性不会添加到嵌套在 JSON 对象中的数组中。 `etc`方法仅确保调用`etc`方法的嵌套级别不存在任何附加属性。

<a name="asserting-json-attribute-presence-and-absence"></a>
#### 断言属性存在/不存在

要断言某个属性存在或不存在，可以使用`has`和`missing`方法：

```php
$response->assertJson(fn (AssertableJson $json) =>
    $json->has('data')
        ->missing('message')
);
```

此外，`hasAll`和`missingAll`方法允许同时断言多个属性是否存在：

```php
$response->assertJson(fn (AssertableJson $json) =>
    $json->hasAll(['status', 'data'])
        ->missingAll(['message', 'code'])
);
```

您可以使用`hasAny`方法来确定是否至少存在给定属性列表之一：

```php
$response->assertJson(fn (AssertableJson $json) =>
    $json->has('status')
        ->hasAny('data', 'message', 'code')
);
```

<a name="asserting-against-json-collections"></a>
#### 针对 JSON 集合进行断言

通常，您的路由将返回包含多个项目（例如多个用户）的 JSON 响应：

```php
Route::get('/users', function () {
    return User::all();
});
```

在这些情况下，我们可以使用链式 JSON 对象的`has`方法来对响应中包含的用户进行断言。例如，我们断言 JSON 响应包含三个用户。接下来，我们将使用`first`方法对集合中的第一个用户进行一些断言。 `first`方法接受一个闭包，该闭包接收另一个可断言的 JSON 字符串，我们可以使用该字符串对 JSON 集合中的第一个对象进行断言：

```php
$response
    ->assertJson(fn (AssertableJson $json) =>
        $json->has(3)
            ->first(fn (AssertableJson $json) =>
                $json->where('id', 1)
                    ->where('name', 'Victoria Faith')
                    ->where('email', fn (string $email) => str($email)->is('victoria@gmail.com'))
                    ->missing('password')
                    ->etc()
            )
    );
```

如果你想对 JSON 集合中的每个项目进行相同的断言，你可以使用`each`方法：

```php
$response
  ->assertJson(fn (AssertableJson $json) =>
      $json->has(3)
          ->each(fn (AssertableJson $json) =>
              $json->whereType('id', 'integer')
                  ->whereType('name', 'string')
                  ->whereType('email', 'string')
                  ->missing('password')
                  ->etc()
          )
  );
```

<a name="scoping-json-collection-assertions"></a>
#### 确定 JSON 集合断言的范围

有时，应用程序的路由将返回分配有命名键的 JSON 集合：

```php
Route::get('/users', function () {
    return [
        'meta' => [...],
        'users' => User::all(),
    ];
});
```

在测试这些路由时，您可以使用`has`方法来断言集合中的项目数。此外，您可以使用`has`方法来确定断言链的范围：

```php
$response
    ->assertJson(fn (AssertableJson $json) =>
        $json->has('meta')
            ->has('users', 3)
            ->has('users.0', fn (AssertableJson $json) =>
                $json->where('id', 1)
                    ->where('name', 'Victoria Faith')
                    ->where('email', fn (string $email) => str($email)->is('victoria@gmail.com'))
                    ->missing('password')
                    ->etc()
            )
    );
```

然而，您可以进行一次调用，提供一个闭包作为其第三个参数，而不是对`has`方法进行两次单独的调用来对`users`集合进行断言。执行此操作时，将自动调用闭包并将其范围限定为集合中的第一项：

```php
$response
    ->assertJson(fn (AssertableJson $json) =>
        $json->has('meta')
            ->has('users', 3, fn (AssertableJson $json) =>
                $json->where('id', 1)
                    ->where('name', 'Victoria Faith')
                    ->where('email', fn (string $email) => str($email)->is('victoria@gmail.com'))
                    ->missing('password')
                    ->etc()
            )
    );
```

<a name="asserting-json-types"></a>
#### 断言 JSON 类型

您可能只想断言 JSON 响应中的属性属于某种类型。 `Illuminate\Testing\Fluent\AssertableJson`类提供了`whereType`和`whereAllType`方法来做到这一点：

```php
$response->assertJson(fn (AssertableJson $json) =>
    $json->whereType('id', 'integer')
        ->whereAllType([
            'users.0.name' => 'string',
            'meta' => 'array'
        ])
);
```

您可以使用`|`字符指定多种类型，或者将类型数组作为第二个参数传递给`whereType`方法。如果响应值是任何列出的类型，则断言将成功：

```php
$response->assertJson(fn (AssertableJson $json) =>
    $json->whereType('name', 'string|null')
        ->whereType('id', ['string', 'integer'])
);
```

`whereType`和`whereAllType`方法识别以下类型：`string`、`integer`、`double`、`boolean`、`array`和`null`。

<a name="testing-file-uploads"></a>
## 测试文件上传

`Illuminate\Http\UploadedFile`类提供`fake`方法，可用于生成用于测试的虚拟文件或图像。这与`Storage`门面的`fake`方法相结合，大大简化了文件上传的测试。例如，您可以结合这两个功能来轻松测试头像上传表单：

```php tab=Pest
<?php

use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;

test('avatars can be uploaded', function () {
    Storage::fake('avatars');

    $file = UploadedFile::fake()->image('avatar.jpg');

    $response = $this->post('/avatar', [
        'avatar' => $file,
    ]);

    Storage::disk('avatars')->assertExists($file->hashName());
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_avatars_can_be_uploaded(): void
    {
        Storage::fake('avatars');

        $file = UploadedFile::fake()->image('avatar.jpg');

        $response = $this->post('/avatar', [
            'avatar' => $file,
        ]);

        Storage::disk('avatars')->assertExists($file->hashName());
    }
}
```

如果你想断言给定的文件不存在，你可以使用`Storage`门面提供的`assertMissing`方法：

```php
Storage::fake('avatars');

// ...

Storage::disk('avatars')->assertMissing('missing.jpg');
```

<a name="fake-file-customization"></a>
#### 假文件定制

使用`UploadedFile`类提供的`fake`方法创建文件时，您可以指定图像的宽度、高度和大小（以千字节为单位），以便更好地测试应用程序的验证规则：

```php
UploadedFile::fake()->image('avatar.jpg', $width, $height)->size(100);
```

除了创建图像之外，您还可以使用`create`方法创建任何其他类型的文件：

```php
UploadedFile::fake()->create('document.pdf', $sizeInKilobytes);
```

如果需要，您可以向方法传递一个`$mimeType`参数来显式定义文件应返回的 MIME 类型：

```php
UploadedFile::fake()->create(
    'document.pdf', $sizeInKilobytes, 'application/pdf'
);
```

<a name="testing-views"></a>
## 测试视图

Laravel还允许您渲染视图，而无需向应用程序发出模拟 HTTP 请求。为此，您可以在测试中调用`view`方法。 `view`方法接受视图名称和可选的数据数组。该方法返回`Illuminate\Testing\TestView`的实例，它提供了几种方法来方便地对视图的内容进行断言：

```php tab=Pest
<?php

test('a welcome view can be rendered', function () {
    $view = $this->view('welcome', ['name' => 'Taylor']);

    $view->assertSee('Taylor');
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use Tests\TestCase;

class ExampleTest extends TestCase
{
    public function test_a_welcome_view_can_be_rendered(): void
    {
        $view = $this->view('welcome', ['name' => 'Taylor']);

        $view->assertSee('Taylor');
    }
}
```

`TestView`类提供以下断言方法：`assertSee`、`assertSeeHtml`、`assertSeeHtmlInOrder`、`assertSeeInOrder`、`assertSeeText`、`assertSeeTextInOrder`、`assertDontSee`、`assertDontSeeHtml`、`assertDontSeeText`。

如果需要，您可以通过将`TestView`实例转换为字符串来获取原始的渲染视图内容：

```php
$contents = (string) $this->view('welcome');
```

<a name="sharing-errors"></a>
#### 共享错误

某些观点可能取决于[全局错误包由Laravel提供](/docs/{{version}}/validation#quick-displaying-the-validation-errors)中分享的错误。要将错误信息填充到错误包中，可以使用`withViewErrors`方法：

```php
$view = $this->withViewErrors([
    'name' => ['Please provide a valid name.']
])->view('form');

$view->assertSee('Please provide a valid name.');
```

<a name="rendering-blade-and-components"></a>
### 渲染Blade及组件

如果需要，您可以使用`blade`方法来计算并渲染原始的[Blade](/docs/{{version}}/blade)字符串。与`view`方法一样，`blade`方法返回`Illuminate\Testing\TestView`的实例：

```php
$view = $this->blade(
    '<x-component :name="$name" />',
    ['name' => 'Taylor']
);

$view->assertSee('Taylor');
```

您可以使用`component`方法来评估并渲染[Blade组件](/docs/{{version}}/blade#components)。 `component`方法返回`Illuminate\Testing\TestComponent`的实例：

```php
$view = $this->component(Profile::class, ['name' => 'Taylor']);

$view->assertSee('Taylor');
```

<a name="caching-routes"></a>
## 缓存路由

在测试运行之前，Laravel启动应用程序的新实例，包括收集所有定义的路由。如果您的应用程序有许多路由文件，您可能希望将`Illuminate\Foundation\Testing\WithCachedRoutes`trait添加到您的测试用例中。在使用此trait的测试中，路由构建一次并存储在内存中，这意味着路由收集过程仅对套件中的所有测试运行一次：

```php tab=Pest
<?php

use App\Http\Controllers\UserController;
use Illuminate\Foundation\Testing\WithCachedRoutes;

pest()->use(WithCachedRoutes::class);

test('basic example', function () {
    $this->get(action([UserController::class, 'index']));

    // ...
});
```

```php tab=PHPUnit
<?php

namespace Tests\Feature;

use App\Http\Controllers\UserController;
use Illuminate\Foundation\Testing\WithCachedRoutes;
use Tests\TestCase;

class BasicTest extends TestCase
{
    use WithCachedRoutes;

    /**
     * A basic functional test example.
     */
    public function test_basic_example(): void
    {
        $response = $this->get(action([UserController::class, 'index']));

        // ...
    }
}
```

<a name="available-assertions"></a>
## 可用断言

<a name="response-assertions"></a>
### 响应断言

Laravel的`Illuminate\Testing\TestResponse`类提供了多种自定义断言方法，您可以在测试应用程序时使用它们。这些断言可以在`json`、`get`、`post`、`put`和`delete`测试方法返回的响应上访问：

<style>
    .collection-method-list > p {
        columns: 14.4em 2; -moz-columns: 14.4em 2; -webkit-columns: 14.4em 2;
    }

    .collection-method-list a {
        display: block;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
</style>

<div class="collection-method-list" markdown="1">

[断言已接受](#assert-accepted)
[断言错误请求](#assert-bad-request)
[断言客户端错误](#assert-client-error)
[断言冲突](#assert-conflict)
[断言Cookie](#assert-cookie)
[断言Cookie已过期](#assert-cookie-expired)
[断言CookieNotExpired](#assert-cookie-not-expired)
[断言Cookie丢失](#assert-cookie-missing)
[断言已创建](#assert-created)
[断言看不到](#assert-dont-see)
[断言DontSeeHtml](#assert-dont-see-html)
[断言看不到文本](#assert-dont-see-text)
[断言下载](#assert-download)
[断言ExactJson](#assert-exact-json)
[断言ExactJson结构](#assert-exact-json-structure)
[断言失败依赖](#assert-failed-dependency)
[断言禁止](#assert-forbidden)
[断言发现](#assert-found)
[断言消失](#assert-gone)
[断言头](#assert-header)
[断言标题包含](#assert-header-contains)
[断言标头缺失](#assert-header-missing)
[断言内部服务器错误](#assert-internal-server-error)
[断言Json](#assert-json)
[断言JsonCount](#assert-json-count)
[断言JsonFragment](#assert-json-fragment)
[断言JsonIsArray](#assert-json-is-array)
[断言JsonIsObject](#assert-json-is-object)
[断言Json缺失](#assert-json-missing)
[断言JsonMissingExact](#assert-json-missing-exact)
[断言Json缺失验证错误](#assert-json-missing-validation-errors)
[断言JsonPath](#assert-json-path)
[断言JsonPaths](#assert-json-paths)
[断言Json缺失路径](#assert-json-missing-path)
[断言Json缺失路径](#assert-json-missing-paths)
[断言Json结构](#assert-json-structure)
[断言Json验证错误](#assert-json-validation-errors)
[断言JsonValidationErrorFor](#assert-json-validation-error-for)
[断言位置](#assert-location)
[断言方法不允许](#assert-method-not-allowed)
[断言永久移动](#assert-moved-permanently)
[断言内容](#assert-content)
[断言无内容](#assert-no-content)
[断言流式](#assert-streamed)
[断言流内容](#assert-streamed-content)
[断言未找到](#assert-not-found)
[断言确定](#assert-ok)
[断言必须付款](#assert-payment-required)
[断言PlainCookie](#assert-plain-cookie)
[断言重定向](#assert-redirect)
[断言重定向返回](#assert-redirect-back)
[断言RedirectBackWithErrors](#assert-redirect-back-with-errors)
[断言RedirectBackWithoutErrors](#assert-redirect-back-without-errors)
[断言重定向包含](#assert-redirect-contains)
[断言重定向到路由](#assert-redirect-to-route)
[断言重定向到签名路由](#assert-redirect-to-signed-route)
[断言请求超时](#assert-request-timeout)
[断言参见](#assert-see)
[断言SeeHtml](#assert-see-html)
[断言SeeHtmlInOrder](#assert-see-html-in-order)
[断言查看顺序](#assert-see-in-order)
[断言查看文本](#assert-see-text)
[断言SeeTextInOrder](#assert-see-text-in-order)
[断言服务器错误](#assert-server-error)
[断言服务不可用](#assert-service-unavailable)
[断言会话有](#assert-session-has)
[断言会话有输入](#assert-session-has-input)
[断言SessionHasAll](#assert-session-has-all)
[断言会话有错误](#assert-session-has-errors)
[断言会话有错误](#assert-session-has-errors-in)
[断言会话没有错误](#assert-session-has-no-errors)
[断言会话没有错误](#assert-session-doesnt-have-errors)
[断言会话缺失](#assert-session-missing)
[断言会话缺失输入](#assert-session-missing-input)
[断言状态](#assert-status)
[断言成功](#assert-successful)
[断言请求过多](#assert-too-many-requests)
[断言未授权](#assert-unauthorized)
[断言不可处理](#assert-unprocessable)
[断言不支持的媒体类型](#assert-unsupported-media-type)
[断言有效](#assert-valid)
[断言无效](#assert-invalid)
[断言视图有](#assert-view-has)
[断言ViewHasAll](#assert-view-has-all)
[断言视图Is](#assert-view-is)
[断言视图缺失](#assert-view-missing)

</div>

<a name="assert-accepted"></a>
#### 断言已接受

断言响应具有已接受的 (202) HTTP 状态代码：

```php
$response->assertAccepted();
```

<a name="assert-bad-request"></a>
#### 断言错误请求

断言响应有错误请求 (400) HTTP 状态代码：

```php
$response->assertBadRequest();
```

<a name="assert-client-error"></a>
#### 断言客户端错误

断言响应有客户端错误 (>= 400, < 500) HTTP 状态代码：

```php
$response->assertClientError();
```

<a name="assert-conflict"></a>
#### 断言冲突

断言响应有冲突 (409) HTTP 状态代码：

```php
$response->assertConflict();
```

<a name="assert-cookie"></a>
#### 断言Cookie

断言响应包含给定的 cookie：

```php
$response->assertCookie($cookieName, $value = null);
```

<a name="assert-cookie-expired"></a>
#### 断言Cookie已过期

断言响应包含给定的 cookie 并且它已过期：

```php
$response->assertCookieExpired($cookieName);
```

<a name="assert-cookie-not-expired"></a>
#### 断言CookieNotExpired

断言响应包含给定的 cookie 并且未过期：

```php
$response->assertCookieNotExpired($cookieName);
```

<a name="assert-cookie-missing"></a>
#### 断言Cookie丢失

断言响应不包含给定的 cookie：

```php
$response->assertCookieMissing($cookieName);
```

<a name="assert-created"></a>
#### 断言已创建

断言响应具有 201 HTTP 状态代码：

```php
$response->assertCreated();
```

<a name="assert-dont-see"></a>
#### 断言看不到

断言给定字符串不包含在应用程序返回的响应中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`：

```php
$response->assertDontSee($value, $escape = true);
```

<a name="assert-dont-see-html"></a>
#### 断言DontSeeHtml

断言给定的 HTML 字符串不包含在应用程序返回的响应中。该断言是`assertDontSee`的别名，其转义参数设置为`false`：

```php
$response->assertDontSeeHtml($value);
```

<a name="assert-dont-see-text"></a>
#### 断言看不到文本

断言给定字符串不包含在响应文本中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`。该方法在进行断言之前会将响应内容传递给`strip_tags` PHP函数：

```php
$response->assertDontSeeText($value, $escape = true);
```

<a name="assert-download"></a>
#### 断言下载

断言响应是“下载”。通常，这意味着返回响应的调用路由返回`Response::download`响应、`BinaryFileResponse`或`Storage::download`响应：

```php
$response->assertDownload();
```

如果您愿意，您可以断言可下载文件已分配给定的文件名：

```php
$response->assertDownload('image.jpg');
```

<a name="assert-exact-json"></a>
#### 断言ExactJson

断言响应包含与给定 JSON 数据完全匹配的内容：

```php
$response->assertExactJson(array $data);
```

<a name="assert-exact-json-structure"></a>
#### 断言ExactJson结构

断言响应包含给定 JSON 结构的完全匹配：

```php
$response->assertExactJsonStructure(array $data);
```

该方法是[断言Json结构](#assert-json-structure)的更严格的变体。与`assertJsonStructure`相反，如果响应包含任何未明确包含在预期 JSON 结构中的键，则此方法将失败。

<a name="assert-failed-dependency"></a>
#### 断言失败依赖

断言响应具有失败的依赖项 (424) HTTP 状态代码：

```php
$response->assertFailedDependency();
```

<a name="assert-forbidden"></a>
#### 断言禁止

断言响应具有禁止的 (403) HTTP 状态代码：

```php
$response->assertForbidden();
```

<a name="assert-found"></a>
#### 断言发现

断言响应具有已找到 (302) HTTP 状态代码：

```php
$response->assertFound();
```

<a name="assert-gone"></a>
#### 断言消失

断言响应具有“消失”(410) HTTP 状态代码：

```php
$response->assertGone();
```

<a name="assert-header"></a>
#### 断言头

断言响应中存在给定的标头和值：

```php
$response->assertHeader($headerName, $value = null);
```

<a name="assert-header-contains"></a>
#### 断言标题包含

断言给定的标头包含给定的子字符串值：

```php
$response->assertHeaderContains($headerName, $value);
```

<a name="assert-header-missing"></a>
#### 断言标头缺失

断言响应中不存在给定的标头：

```php
$response->assertHeaderMissing($headerName);
```

<a name="assert-internal-server-error"></a>
#### 断言内部服务器错误

断言响应具有“内部服务器错误”(500) HTTP 状态代码：

```php
$response->assertInternalServerError();
```

<a name="assert-json"></a>
#### 断言Json

断言响应包含给定的 JSON 数据：

```php
$response->assertJson(array $data, $strict = false);
```

`assertJson`方法将响应转换为数组，以验证给定数组是否存在于应用程序返回的 JSON 响应中。因此，如果 JSON 响应中存在其他属性，只要给定片段存在，此测试仍然会通过。

<a name="assert-json-count"></a>
#### 断言JsonCount

断言响应 JSON 具有一个数组，其中给定键处包含预期的项目数：

```php
$response->assertJsonCount($count, $key = null);
```

<a name="assert-json-fragment"></a>
#### 断言JsonFragment

断言响应中的任何位置都包含给定的 JSON 数据：

```php
Route::get('/users', function () {
    return [
        'users' => [
            [
                'name' => 'Taylor Otwell',
            ],
        ],
    ];
});

$response->assertJsonFragment(['name' => 'Taylor Otwell']);
```

<a name="assert-json-is-array"></a>
#### 断言JsonIsArray

断言响应 JSON 是一个数组：

```php
$response->assertJsonIsArray();
```

<a name="assert-json-is-object"></a>
#### 断言JsonIsObject

断言响应 JSON 是一个对象：

```php
$response->assertJsonIsObject();
```

<a name="assert-json-missing"></a>
#### 断言Json缺失

断言响应不包含给定的 JSON 数据：

```php
$response->assertJsonMissing(array $data);
```

<a name="assert-json-missing-exact"></a>
#### 断言JsonMissingExact

断言响应不包含确切的 JSON 数据：

```php
$response->assertJsonMissingExact(array $data);
```

<a name="assert-json-missing-validation-errors"></a>
#### 断言Json缺失验证错误

断言对于给定的键，响应没有 JSON 验证错误：

```php
$response->assertJsonMissingValidationErrors($keys);
```

> [!NOTE]
> 更通用的[断言有效](#assert-valid)方法可用于断言响应不存在以 JSON 形式返回的验证错误**并且**没有错误闪现到会话存储中。

<a name="assert-json-path"></a>
#### 断言JsonPath

断言响应包含指定路径处的给定数据：

```php
$response->assertJsonPath($path, $expectedValue);
```

例如，如果您的应用程序返回以下 JSON 响应：

```json
{
    "user": {
        "name": "Steve Schoger"
    }
}
```

您可以断言`user`对象的`name`属性与给定值匹配，如下所示：

```php
$response->assertJsonPath('user.name', 'Steve Schoger');
```

<a name="assert-json-paths"></a>
#### 断言JsonPaths

断言响应包含指定路径处的给定数据：

```php
$response->assertJsonPaths(array $paths);
```

例如，您可以一次在响应中断言多个值：

```php
$response->assertJsonPaths([
    'user.name' => 'Steve Schoger',
    'user.email' => fn (string $email) => str($email)->endsWith('@laravel.com'),
]);
```

<a name="assert-json-missing-path"></a>
#### 断言Json缺失路径

断言响应不包含给定路径：

```php
$response->assertJsonMissingPath($path);
```

例如，如果您的应用程序返回以下 JSON 响应：

```json
{
    "user": {
        "name": "Steve Schoger"
    }
}
```

你可以断言它不包含`user`对象的`email`属性：

```php
$response->assertJsonMissingPath('user.email');
```

<a name="assert-json-missing-paths"></a>
#### 断言Json缺失路径

断言响应不包含给定路径：

```php
$response->assertJsonMissingPaths($paths);
```

例如，您可以断言响应中缺少多个路径：

```php
$response->assertJsonMissingPaths([
    'user.email',
    'user.password',
]);
```

<a name="assert-json-structure"></a>
#### 断言Json结构

断言响应具有给定的 JSON 结构：

```php
$response->assertJsonStructure(array $structure);
```

例如，如果您的应用程序返回的 JSON 响应包含以下数据：

```json
{
    "user": {
        "name": "Steve Schoger"
    }
}
```

您可以断言 JSON 结构符合您的期望，如下所示：

```php
$response->assertJsonStructure([
    'user' => [
        'name',
    ]
]);
```

有时，应用程序返回的 JSON 响应可能包含对象数组：

```json
{
    "user": [
        {
            "name": "Steve Schoger",
            "age": 55,
            "location": "Earth"
        },
        {
            "name": "Mary Schoger",
            "age": 60,
            "location": "Earth"
        }
    ]
}
```

在这种情况下，您可以使用`*`字符来断言数组中所有对象的结构：

```php
$response->assertJsonStructure([
    'user' => [
        '*' => [
             'name',
             'age',
             'location'
        ]
    ]
]);
```

<a name="assert-json-validation-errors"></a>
#### 断言Json验证错误

断言响应对于给定的键具有给定的 JSON 验证错误。当对响应进行断言时，应使用此方法，其中验证错误作为 JSON 结构返回，而不是闪现到会话中：

```php
$response->assertJsonValidationErrors(array $data, $responseKey = 'errors');
```

> [!NOTE]
> 更通用的[断言无效](#assert-invalid)方法可用于断言响应具有以 JSON 形式返回的验证错误**或**错误已闪现到会话存储中。

<a name="assert-json-validation-error-for"></a>
#### 断言JsonValidationErrorFor

断言响应对于给定的密钥有任何 JSON 验证错误：

```php
$response->assertJsonValidationErrorFor(string $key, $responseKey = 'errors');
```

<a name="assert-method-not-allowed"></a>
#### 断言方法不允许

断言响应具有不允许的方法 (405) HTTP 状态代码：

```php
$response->assertMethodNotAllowed();
```

<a name="assert-moved-permanently"></a>
#### 断言永久移动

断言响应具有永久移动 (301) HTTP 状态代码：

```php
$response->assertMovedPermanently();
```

<a name="assert-location"></a>
#### 断言位置

断言响应在`Location`标头中具有给定的 URI 值：

```php
$response->assertLocation($uri);
```

<a name="assert-content"></a>
#### 断言内容

断言给定的字符串与响应内容匹配：

```php
$response->assertContent($value);
```

<a name="assert-no-content"></a>
#### 断言无内容

断言响应具有给定的 HTTP 状态代码并且没有内容：

```php
$response->assertNoContent($status = 204);
```

<a name="assert-streamed"></a>
#### 断言流式

断言响应是流式响应：

    $response->assertStreamed();

<a name="assert-streamed-content"></a>
#### 断言流内容

断言给定的字符串与流式响应内容匹配：

```php
$response->assertStreamedContent($value);
```

<a name="assert-not-found"></a>
#### 断言未找到

断言响应具有未找到 (404) HTTP 状态代码：

```php
$response->assertNotFound();
```

<a name="assert-ok"></a>
#### 断言确定

断言响应具有 200 HTTP 状态代码：

```php
$response->assertOk();
```

<a name="assert-payment-required"></a>
#### 断言必须付款

断言响应包含需要付款 (402) HTTP 状态代码：

```php
$response->assertPaymentRequired();
```

<a name="assert-plain-cookie"></a>
#### 断言PlainCookie

断言响应包含给定的未加密 cookie：

```php
$response->assertPlainCookie($cookieName, $value = null);
```

<a name="assert-redirect"></a>
#### 断言重定向

断言响应是到给定 URI 的重定向：

```php
$response->assertRedirect($uri = null);
```

<a name="assert-redirect-back"></a>
#### 断言重定向返回

断言响应是否重定向回上一页：

```php
$response->assertRedirectBack();
```

<a name="assert-redirect-back-with-errors"></a>
#### 断言RedirectBackWithErrors

断言响应是否重定向回上一页和[会话有给定的错误](#assert-session-has-errors)：

```php
$response->assertRedirectBackWithErrors(
    array $keys = [], $format = null, $errorBag = 'default'
);
```

<a name="assert-redirect-back-without-errors"></a>
#### 断言RedirectBackWithoutErrors

断言响应是否重定向回上一页并且会话不包含任何错误消息：

```php
$response->assertRedirectBackWithoutErrors();
```

<a name="assert-redirect-contains"></a>
#### 断言重定向包含

断言响应是否重定向到包含给定字符串的 URI：

```php
$response->assertRedirectContains($string);
```

<a name="assert-redirect-to-route"></a>
#### 断言重定向到路由

断言响应是重定向到给定的[命名路由](/docs/{{version}}/routing#named-routes)：

```php
$response->assertRedirectToRoute($name, $parameters = []);
```

<a name="assert-redirect-to-signed-route"></a>
#### 断言重定向到签名路由

断言响应是重定向到给定的[签署路由](/docs/{{version}}/urls#signed-urls)：

```php
$response->assertRedirectToSignedRoute($name = null, $parameters = []);
```

<a name="assert-request-timeout"></a>
#### 断言请求超时

断言响应有请求超时 (408) HTTP 状态代码：

```php
$response->assertRequestTimeout();
```

<a name="assert-see"></a>
#### 断言参见

断言给定的字符串包含在响应中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`：

```php
$response->assertSee($value, $escape = true);
```

<a name="assert-see-html"></a>
#### 断言SeeHtml

断言给定的 HTML 字符串或 HTML 字符串数组包含在响应中。该断言是`assertSee`的别名，其转义参数设置为`false`：

```php
$response->assertSeeHtml($value);
```

<a name="assert-see-html-in-order"></a>
#### 断言SeeHtmlInOrder

断言给定的 HTML 字符串按顺序包含在响应中。该断言是`assertSeeInOrder`的别名，其转义参数设置为`false`：

```php
$response->assertSeeHtmlInOrder(array $values);
```

<a name="assert-see-in-order"></a>
#### 断言查看顺序

断言给定的字符串按顺序包含在响应中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`：

```php
$response->assertSeeInOrder(array $values, $escape = true);
```

<a name="assert-see-text"></a>
#### 断言查看文本

断言给定字符串包含在响应文本中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`。在进行断言之前，响应内容将被传递给`strip_tags` PHP函数：

```php
$response->assertSeeText($value, $escape = true);
```

<a name="assert-see-text-in-order"></a>
#### 断言SeeTextInOrder

断言给定的字符串按顺序包含在响应文本中。该断言将自动转义给定的字符串，除非您传递第二个参数`false`。在进行断言之前，响应内容将被传递给`strip_tags` PHP函数：

```php
$response->assertSeeTextInOrder(array $values, $escape = true);
```

<a name="assert-server-error"></a>
#### 断言服务器错误

断言响应有服务器错误 (>= 500 , < 600) HTTP 状态代码：

```php
$response->assertServerError();
```

<a name="assert-service-unavailable"></a>
#### 断言服务不可用

断言响应具有“服务不可用”(503) HTTP 状态代码：

```php
$response->assertServiceUnavailable();
```

<a name="assert-session-has"></a>
#### 断言会话有

断言会话包含给定的数据：

```php
$response->assertSessionHas($key, $value = null);
```

如果需要，可以提供一个闭包作为`assertSessionHas`方法的第二个参数。如果闭包返回`true`，则断言将通过：

```php
$response->assertSessionHas($key, function (User $value) {
    return $value->name === 'Taylor Otwell';
});
```

<a name="assert-session-has-input"></a>
#### 断言会话有输入

断言会话中有给定值[闪现输入数组](/docs/{{version}}/responses#redirecting-with-flashed-session-data)：

```php
$response->assertSessionHasInput($key, $value = null);
```

如果需要，可以提供一个闭包作为`assertSessionHasInput`方法的第二个参数。如果闭包返回`true`，则断言将通过：

```php
use Illuminate\Support\Facades\Crypt;

$response->assertSessionHasInput($key, function (string $value) {
    return Crypt::decryptString($value) === 'secret';
});
```

<a name="assert-session-has-all"></a>
#### 断言SessionHasAll

断言会话包含给定的键/值对数组：

```php
$response->assertSessionHasAll(array $data);
```

例如，如果您的应用程序会话包含`name`和`status`键，您可以断言两者都存在并且具有指定的值，如下所示：

```php
$response->assertSessionHasAll([
    'name' => 'Taylor Otwell',
    'status' => 'active',
]);
```

<a name="assert-session-has-errors"></a>
#### 断言会话有错误

断言会话包含给定`$keys`的错误。如果`$keys`是关联数组，则断言会话包含每个字段（键）的特定错误消息（值）。当测试将验证错误闪现到会话而不是将其作为 JSON 结构返回的路由时，应使用此方法：

```php
$response->assertSessionHasErrors(
    array $keys = [], $format = null, $errorBag = 'default'
);
```

例如，要断言`name`和`email`字段具有闪烁到会话的验证错误消息，您可以调用`assertSessionHasErrors`方法，如下所示：

```php
$response->assertSessionHasErrors(['name', 'email']);
```

或者，您可以断言给定字段具有特定的验证错误消息：

```php
$response->assertSessionHasErrors([
    'name' => 'The given name was invalid.'
]);
```

> [!NOTE]
> 更通用的[断言无效](#assert-invalid)方法可用于断言响应具有以 JSON 形式返回的验证错误**或**错误已闪现到会话存储中。

<a name="assert-session-has-errors-in"></a>
#### 断言会话有错误

断言会话包含特定[错误包](/docs/{{version}}/validation#named-error-bags)内给定`$keys`的错误。如果`$keys`是关联数组，则断言会话在错误包内包含每个字段（键）的特定错误消息（值）：

```php
$response->assertSessionHasErrorsIn($errorBag, $keys = [], $format = null);
```

<a name="assert-session-has-no-errors"></a>
#### 断言会话没有错误

断言会话没有验证错误：

```php
$response->assertSessionHasNoErrors();
```

<a name="assert-session-doesnt-have-errors"></a>
#### 断言会话没有错误

断言会话对于给定的密钥没有验证错误：

```php
$response->assertSessionDoesntHaveErrors($keys = [], $format = null, $errorBag = 'default');
```

> [!NOTE]
> 更通用的[断言有效](#assert-valid)方法可用于断言响应不存在以 JSON 形式返回的验证错误**并且**没有错误闪现到会话存储中。

<a name="assert-session-missing"></a>
#### 断言会话缺失

断言会话不包含给定的密钥：

```php
$response->assertSessionMissing($key);
```

<a name="assert-session-missing-input"></a>
#### 断言会话缺失输入

断言会话在刷新的输入数组中缺少给定的输入键：

```php
$response->assertSessionMissingInput($key);
```

<a name="assert-status"></a>
#### 断言状态

断言响应具有给定的 HTTP 状态代码：

```php
$response->assertStatus($code);
```

<a name="assert-successful"></a>
#### 断言成功

断言响应具有成功（>= 200 且 < 300）HTTP 状态代码：

```php
$response->assertSuccessful();
```

<a name="assert-too-many-requests"></a>
#### 断言请求过多

断言响应有太多请求 (429) HTTP 状态代码：

```php
$response->assertTooManyRequests();
```

<a name="assert-unauthorized"></a>
#### 断言未授权

断言响应具有未经授权的 (401) HTTP 状态代码：

```php
$response->assertUnauthorized();
```

<a name="assert-unprocessable"></a>
#### 断言不可处理

断言响应具有不可处理的实体 (422) HTTP 状态代码：

```php
$response->assertUnprocessable();
```

<a name="assert-unsupported-media-type"></a>
#### 断言不支持的媒体类型

断言响应具有不支持的媒体类型 (415) HTTP 状态代码：

```php
$response->assertUnsupportedMediaType();
```

<a name="assert-valid"></a>
#### 断言有效

断言响应对于给定的密钥没有验证错误。此方法可用于对响应进行断言，其中验证错误作为 JSON 结构返回，或者验证错误已闪现到会话中：

```php
// Assert that no validation errors are present...
$response->assertValid();

// Assert that the given keys do not have validation errors...
$response->assertValid(['name', 'email']);
```

<a name="assert-invalid"></a>
#### 断言无效

断言响应对于给定的密钥存在验证错误。此方法可用于对响应进行断言，其中验证错误作为 JSON 结构返回，或者验证错误已闪现到会话中：

```php
$response->assertInvalid(['name', 'email']);
```

您还可以断言给定的密钥具有特定的验证错误消息。这样做时，您可以提供整个消息或仅提供消息的一小部分：

```php
$response->assertInvalid([
    'name' => 'The name field is required.',
    'email' => 'valid email address',
]);
```

如果你想断言给定的字段是唯一有验证错误的字段，你可以使用`assertOnlyInvalid`方法：

```php
$response->assertOnlyInvalid(['name', 'email']);
```

<a name="assert-view-has"></a>
#### 断言视图有

断言响应视图包含给定的数据：

```php
$response->assertViewHas($key, $value = null);
```

将闭包作为第二个参数传递给`assertViewHas`方法将允许您检查特定的视图数据并对其进行断言：

```php
$response->assertViewHas('user', function (User $user) {
    return $user->name === 'Taylor';
});
```

此外，视图数据可以作为响应中的数组变量进行访问，以便您方便地检查它：

```php tab=Pest
expect($response['name'])->toBe('Taylor');
```

```php tab=PHPUnit
$this->assertEquals('Taylor', $response['name']);
```

<a name="assert-view-has-all"></a>
#### 断言ViewHasAll

断言响应视图具有给定的数据列表：

```php
$response->assertViewHasAll(array $data);
```

此方法可用于断言视图仅包含与给定键匹配的数据：

```php
$response->assertViewHasAll([
    'name',
    'email',
]);
```

或者，您可以断言视图数据存在并且具有特定值：

```php
$response->assertViewHasAll([
    'name' => 'Taylor Otwell',
    'email' => 'taylor@example.com,',
]);
```

<a name="assert-view-is"></a>
#### 断言视图Is

断言给定的视图是由路由返回的：

```php
$response->assertViewIs($value);
```

<a name="assert-view-missing"></a>
#### 断言视图缺失

断言给定的数据键不可用于应用程序响应中返回的视图：

```php
$response->assertViewMissing($key);
```

<a name="authentication-assertions"></a>
### 身份验证断言

Laravel还提供了各种与身份验证相关的断言，您可以在应用程序的功能测试中使用它们。请注意，这些方法是在测试类本身上调用的，而不是在`get`和`post`等方法返回的`Illuminate\Testing\TestResponse`实例上调用。

<a name="assert-authenticated"></a>
#### 断言已验证

断言用户已通过身份验证：

```php
$this->assertAuthenticated($guard = null);
```

<a name="assert-guest"></a>
#### 断言来宾

断言用户未经过身份验证：

```php
$this->assertGuest($guard = null);
```

<a name="assert-authenticated-as"></a>
#### 断言AuthenticatedAs

断言特定用户已通过身份验证：

```php
$this->assertAuthenticatedAs($user, $guard = null);
```

<a name="validation-assertions"></a>
## 验证断言

Laravel提供两个主要的验证相关断言，您可以使用它们来确保请求中提供的数据有效或无效。

<a name="validation-assert-valid"></a>
#### 断言有效

断言响应对于给定的密钥没有验证错误。此方法可用于对响应进行断言，其中验证错误作为 JSON 结构返回，或者验证错误已闪现到会话中：

```php
// Assert that no validation errors are present...
$response->assertValid();

// Assert that the given keys do not have validation errors...
$response->assertValid(['name', 'email']);
```

<a name="validation-assert-invalid"></a>
#### 断言无效

断言响应对于给定的密钥存在验证错误。此方法可用于对响应进行断言，其中验证错误作为 JSON 结构返回，或者验证错误已闪现到会话中：

```php
$response->assertInvalid(['name', 'email']);
```

您还可以断言给定的密钥具有特定的验证错误消息。这样做时，您可以提供整个消息或仅提供消息的一小部分：

```php
$response->assertInvalid([
    'name' => 'The name field is required.',
    'email' => 'valid email address',
]);
```
