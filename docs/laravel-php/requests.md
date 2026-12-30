# 请求

- [简介](#introduction)
- [与请求交互](#interacting-with-the-request)
    - [访问请求](#accessing-the-request)
    - [请求路径、主机和方法](#request-path-and-method)
    - [请求标头](#request-headers)
    - [请求IP地址](#request-ip-address)
    - [内容协商](#content-negotiation)
    - [PSR-7 请求](#psr7-requests)
- [输入](#input)
    - [检索输入](#retrieving-input)
    - [输入存在](#input-presence)
    - [合并附加输入](#merging-additional-input)
    - [旧输入](#old-input)
    - [Cookie](#cookies)
    - [输入调整和标准化](#input-trimming-and-normalization)
- [文件](#files)
    - [检索上传的文件](#retrieving-uploaded-files)
    - [存储上传的文件](#storing-uploaded-files)
- [配置可信代理](#configuring-trusted-proxies)
- [配置可信主机](#configuring-trusted-hosts)

<a name="introduction"></a>
## 简介

Laravel的`Illuminate\Http\Request`类提供了一种面向对象的方式来与应用程序处理的当前 HTTP 请求进行交互，并检索随请求提交的输入、cookie 和文件。

<a name="interacting-with-the-request"></a>
## 与请求交互

<a name="accessing-the-request"></a>
### 访问请求

要通过依赖注入获取当前 HTTP 请求的实例，您应该在路由闭包或控制器方法上键入提示`Illuminate\Http\Request`类。传入的请求实例会自动被Laravel [服务容器](/docs/{{version}}/container)注入：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class UserController extends Controller
{
    /**
     * Store a new user.
     */
    public function store(Request $request): RedirectResponse
    {
        $name = $request->input('name');

        // Store the user...

        return redirect('/users');
    }
}
```

如前所述，您还可以在路由闭合上键入提示`Illuminate\Http\Request`类。服务容器在执行时会自动将传入的请求注入到闭包中：

```php
use Illuminate\Http\Request;

Route::get('/', function (Request $request) {
    // ...
});
```

<a name="dependency-injection-route-parameters"></a>
#### 依赖注入和路由参数

如果您的控制器方法也需要来自路由参数的输入，您应该在其他依赖项之后列出您的路由参数。例如，如果您的路由定义如下：

```php
use App\Http\Controllers\UserController;

Route::put('/user/{id}', [UserController::class, 'update']);
```

您仍然可以通过定义控制器方法来键入提示`Illuminate\Http\Request`并访问您的`id`路由参数，如下所示：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;

class UserController extends Controller
{
    /**
     * Update the specified user.
     */
    public function update(Request $request, string $id): RedirectResponse
    {
        // Update the user...

        return redirect('/users');
    }
}
```

<a name="request-path-and-method"></a>
### 请求路径、主机和方法

`Illuminate\Http\Request`实例提供了多种方法来检查传入的HTTP请求，并扩展了`Symfony\Component\HttpFoundation\Request`类。我们将在下面讨论一些最重要的方法。

<a name="retrieving-the-request-path"></a>
#### 检索请求路径

`path`方法返回请求的路径信息。因此，如果传入请求的目标是`http://example.com/foo/bar`，则`path`方法将返回`foo/bar`：

```php
$uri = $request->path();
```

<a name="inspecting-the-request-path"></a>
#### 检查请求路径/路由

`is`方法允许您验证传入请求路径是否与给定模式匹配。使用此方法时可以使用`*`字符作为通配符：

```php
if ($request->is('admin/*')) {
    // ...
}
```

使用`routeIs`方法，可以判断传入的请求是否匹配[命名路由](/docs/{{version}}/routing#named-routes)：

```php
if ($request->routeIs('admin.*')) {
    // ...
}
```

<a name="retrieving-the-request-url"></a>
#### 检索请求 URL

要检索传入请求的完整 URL，您可以使用`url`或`fullUrl`方法。 `url`方法将返回不带查询字符串的 URL，而`fullUrl`方法包含查询字符串：

```php
$url = $request->url();

$urlWithQueryString = $request->fullUrl();
```

如果您想将查询字符串数据附加到当前URL，您可以调用`fullUrlWithQuery`方法。此方法将给定的查询字符串变量数组与当前查询字符串合并：

```php
$request->fullUrlWithQuery(['type' => 'phone']);
```

如果你想在没有给定查询字符串参数的情况下获取当前 URL，你可以使用`fullUrlWithoutQuery`方法：

```php
$request->fullUrlWithoutQuery(['type']);
```

<a name="retrieving-the-request-host"></a>
#### 检索请求主机

您可以通过`host`、`httpHost`、`schemeAndHttpHost`方法获取传入请求的“host”：

```php
// http://localhost:8000
$request->host(); // localhost
$request->httpHost(); // localhost:8000
$request->schemeAndHttpHost(); // http://localhost:8000
```

<a name="retrieving-the-request-method"></a>
#### 检索请求方法

`method`方法将返回请求的HTTP动词。您可以使用`isMethod`方法来验证HTTP动词是否与给定的字符串匹配：

```php
$method = $request->method();

if ($request->isMethod('post')) {
    // ...
}
```

<a name="request-headers"></a>
### 请求标头

您可以使用`header`方法从`Illuminate\Http\Request`实例中检索请求头。如果请求中不存在标头，将返回`null`。然而，`header`方法接受一个可选的第二个参数，如果请求中不存在标头，则将返回该参数：

```php
$value = $request->header('X-Header-Name');

$value = $request->header('X-Header-Name', 'default');
```

`hasHeader`方法可用于确定请求是否包含给定的标头：

```php
if ($request->hasHeader('X-Header-Name')) {
    // ...
}
```

为了方便起见，可以使用`bearerToken`方法从`Authorization`标头中检索承载令牌。如果不存在token，则返回`null`：

```php
$token = $request->bearerToken();
```

<a name="request-ip-address"></a>
### 请求IP地址

`ip`方法可用于检索向您的应用程序发出请求的客户端的 IP 地址：

```php
$ipAddress = $request->ip();
```

如果您想检索一组IP地址，包括所有由代理转发的客户端IP地址，您可以使用`ips`方法。 “原始”客户端 IP 地址将位于数组的末尾：

```php
$ipAddresses = $request->ips();
```

一般来说，IP 地址应被视为不受信任、用户控制的输入，并且仅用于提供信息的目的。

<a name="content-negotiation"></a>
### 内容协商

Laravel提供了几种通过`Accept`标头检查传入请求的请求内容类型的方法。首先，`getAcceptableContentTypes`方法将返回一个包含请求接受的所有内容类型的数组：

```php
$contentTypes = $request->getAcceptableContentTypes();
```

`accepts`方法接受内容类型数组，如果请求接受任何内容类型，则返回`true`。否则，将返回`false`：

```php
if ($request->accepts(['text/html', 'application/json'])) {
    // ...
}
```

您可以使用`prefers`方法来确定请求最喜欢给定内容类型数组中的哪种内容类型。如果请求不接受所提供的内容类型，则返回`null`：

```php
$preferred = $request->prefers(['text/html', 'application/json']);
```

由于许多应用程序只提供 HTML 或 JSON，因此您可以使用`expectsJson`方法来快速确定传入请求是否需要 JSON 响应：

```php
if ($request->expectsJson()) {
    // ...
}
```

如果您需要确定请求是否特别喜欢 Markdown 还是会接受其他内容类型中的 Markdown，例如在为 AI 代理或其他使用 Markdown 响应的客户端提供服务时，您可以使用`wantsMarkdown`和`acceptsMarkdown`方法：

```php
if ($request->wantsMarkdown()) {
    // The client's most preferred content type is text/markdown...
}

if ($request->acceptsMarkdown()) {
    // The client accepts Markdown responses...
}
```

<a name="psr7-requests"></a>
### PSR-7 请求

[PSR-7标准](https://www.php-fig.org/psr/psr-7/)指定HTTP报文的接口，包括请求和响应。如果您想获取 PSR-7 请求的实例而不是Laravel请求，您首先需要安装一些库。 Laravel使用*SymfonyHTTP Message Bridge*组件将典型的Laravel请求和响应转换为PSR-7兼容的实现：

```shell
composer require symfony/psr-http-message-bridge
composer require nyholm/psr7
```

安装这些库后，您可以通过在路由关闭或控制器方法上对请求接口进行类型提示来获取 PSR-7 请求：

```php
use Psr\Http\Message\ServerRequestInterface;

Route::get('/', function (ServerRequestInterface $request) {
    // ...
});
```

> [!NOTE]
> 如果您从路由或控制器返回 PSR-7 响应实例，它将自动转换回Laravel响应实例并由框架显示。

<a name="input"></a>
## 输入

<a name="retrieving-input"></a>
### 检索输入

<a name="retrieving-all-input-data"></a>
#### 检索所有输入数据

您可以使用`all`方法将所有传入请求的输入数据检索为`array`。无论传入请求是来自 HTML 表单还是 XHR 请求，都可以使用此方法：

```php
$input = $request->all();
```

使用`collect`方法，您可以检索所有传入请求的输入数据作为[收藏](/docs/{{version}}/collections)：

```php
$input = $request->collect();
```

`collect`方法还允许您检索传入请求输入的子集作为集合：

```php
$request->collect('users')->each(function (string $user) {
    // ...
});
```

<a name="retrieving-an-input-value"></a>
#### 检索输入值

使用一些简单的方法，您可以从`Illuminate\Http\Request`实例访问所有用户输入，而不必担心请求使用了哪个 HTTP 动词。无论 HTTP 动词如何，`input`方法都可以用于检索用户输入：

```php
$name = $request->input('name');
```

您可以将默认值作为第二个参数传递给`input`方法。如果请求中不存在请求的输入值，则将返回该值：

```php
$name = $request->input('name', 'Sally');
```

使用包含数组输入的表单时，请使用“点”表示法来访问数组：

```php
$name = $request->input('products.0.name');

$names = $request->input('products.*.name');
```

您可以不带任何参数调用`input`方法，以便将所有输入值作为关联数组检索：

```php
$input = $request->input();
```

<a name="retrieving-input-from-the-query-string"></a>
#### 从查询字符串中检索输入

`input`方法从整个请求负载（包括查询字符串）中检索值，而`query`方法只会从查询字符串中检索值：

```php
$name = $request->query('name');
```

如果请求的查询字符串值数据不存在，则将返回此方法的第二个参数：

```php
$name = $request->query('name', 'Helen');
```

您可以调用不带任何参数的`query`方法，以便将所有查询字符串值作为关联数组检索：

```php
$query = $request->query();
```

<a name="retrieving-json-input-values"></a>
#### 检索 JSON 输入值

当向您的应用程序发送 JSON 请求时，只要将请求的`Content-Type`标头正确设置为`application/json`，您就可以通过`input`方法访问 JSON 数据。您甚至可以使用“点”语法来检索嵌套在 JSON 数组/对象中的值：

```php
$name = $request->input('user.name');
```

<a name="retrieving-stringable-input-values"></a>
#### 检索可字符串输入值

您可以使用`string`方法将请求数据作为[照明\支持\可串接](/docs/{{version}}/strings)的实例来检索，而不是作为原语`string`来检索请求的输入数据：

```php
$name = $request->string('name')->trim();
```

<a name="retrieving-integer-input-values"></a>
#### 检索整数输入值

要将输入值检索为整数，可以使用`integer`方法。此方法将尝试将输入值转换为整数。如果输入不存在，它将返回您指定的默认值。这对于分页或其他数字输入特别有用：

```php
$perPage = $request->integer('per_page');
```

<a name="retrieving-boolean-input-values"></a>
#### 检索布尔输入值

当处理像复选框这样的 HTML 元素时，您的应用程序可能会收到实际上是字符串的“真实”值。例如，“真”或“开”。为了方便起见，您可以使用`boolean`方法将这些值检索为布尔值。对于 1、“1”、true、“true”、“on”和“yes”，`boolean`方法返回`true`。所有其他值将返回`false`：

```php
$archived = $request->boolean('archived');
```

<a name="retrieving-input-values-strictly"></a>
#### 严格检索输入值

`string`、`integer`、`float`和`boolean`方法会投射它们收到的任何输入。例如，`integer`方法将`?count=abc`转换为`0`，而`?name[]=taylor`则导致`string`方法触发“数组到字符串转换”错误。如果您希望在输入不具有预期类型时接收默认值，您可以将`strict: true`传递给这些方法：

```php
$count = $request->integer('count', 5, strict: true);

$price = $request->float('price', strict: true);

$name = $request->string('name', 'Guest', strict: true);

$archived = $request->boolean('archived', strict: true);
```

当严格时，`integer`和`float`方法返回默认值，除非输入是有效的整数或数字，`string`方法返回默认值，除非输入是字符串或数字，`boolean`方法返回默认值，除非输入是`1`、`true`、`on`、`yes`、`0`、`false`、`off`或`no`之一。

<a name="retrieving-array-input-values"></a>
#### 检索数组输入值

可以使用`array`方法检索包含数组的输入值。此方法始终将输入值转换为数组。如果请求不包含具有给定名称的输入值，则将返回一个空数组：

```php
$versions = $request->array('versions');
```

<a name="retrieving-date-input-values"></a>
#### 检索日期输入值

为了方便起见，可以使用`date`方法将包含日期/时间的输入值检索为Carbon实例。如果请求不包含给定名称的输入值，将返回`null`：

```php
$birthday = $request->date('birthday');
```

`date`方法接受的第二个和第三个参数可分别用于指定日期的格式和时区：

```php
$elapsed = $request->date('elapsed', '!H:i', 'Europe/Madrid');
```

如果输入值存在但格式无效，则会抛出`InvalidArgumentException`；因此，建议您在调用`date`方法之前验证输入。

<a name="retrieving-interval-input-values"></a>
#### 检索间隔输入值

包含持续时间的输入值可以使用`interval`方法检索为`CarbonInterval`实例。如果请求不包含给定名称的输入值，将返回`null`：

```php
$duration = $request->interval('duration');
```

如果输入值是数字，您可以提供单位作为第二个参数。单位可以是`second`、`minute`、`day`等字符串，也可以是`Carbon\Unit`枚举实例：

```php
use Carbon\Unit;

$timeout = $request->interval('timeout', 'second');

$delay = $request->interval('delay', Unit::Minute);
```

如果输入值存在但格式无效，则会抛出`InvalidArgumentException`；因此，建议您在调用`interval`方法之前验证输入。

<a name="retrieving-uuid-input-values"></a>
#### 检索 UUID 和 ULID 输入值

可以使用`uuid`和`ulid`方法检索包含UUID或ULID的输入值，它们分别返回`Ramsey\Uuid\UuidInterface`和`Symfony\Component\Uid\Ulid`实例。如果请求不包含给定名称的输入值，将返回`null`：

```php
$orderId = $request->uuid('order_id');

$eventId = $request->ulid('event_id');
```

如果输入值存在但不是有效的UUID或ULID，则会抛出`InvalidArgumentException`；因此，建议您在调用这些方法之前验证输入。

<a name="retrieving-enum-input-values"></a>
#### 检索枚举输入值

也可以从请求中检索对应于[PHP 枚举](https://www.php.net/manual/en/language.types.enumerations.php)的输入值。如果请求不包含给定名称的输入值或者枚举没有与输入值匹配的支持值，则将返回`null`。 `enum`方法接受输入值的名称和枚举类作为其第一个和第二个参数：

```php
use App\Enums\Status;

$status = $request->enum('status', Status::class);
```

您还可以提供一个默认值，如果该值丢失或无效，则将返回该默认值：

```php
$status = $request->enum('status', Status::class, Status::Pending);
```

如果输入值是对应于PHP枚举的值数组，则可以使用`enums`方法将值数组检索为枚举实例：

```php
use App\Enums\Product;

$products = $request->enums('products', Product::class);
```

<a name="retrieving-model-input-values"></a>
#### 检索模型输入值

当使用[表单请求](/docs/{{version}}/validation#form-request-validation)时，您可以使用请求输入中存在的标识符检索Eloquent个模型。如果输入为空或者不存在匹配记录，`model`方法返回`null`，而`modelOrFail`方法抛出`Illuminate\Database\Eloquent\ModelNotFoundException`。如果输入值是标识符数组，则可以使用`models`方法检索匹配记录的Eloquent集合：

```php
use App\Models\User;

$user = $request->model('user_id', User::class);

$user = $request->modelOrFail('user_id', User::class);

$users = $request->models('user_ids', User::class);
```

如果省略模型类，Laravel将通过删除任何`_id`或`_ids`后缀并将剩余名称转换为其单数“studly”大小写形式，从输入键中猜测它。该模型是从应用程序的`Models`命名空间解析的，如果不存在这样的模型，则回退到应用程序的根命名空间：

```php
$user = $request->model('user_id'); // App\Models\User

$users = $request->models('user_ids'); // Collection<App\Models\User>
```

您还可以传递一个闭包来约束用于检索模型的查询。该闭包接收一个Eloquent查询构建器实例，并且在应用来自请求输入的标识符之前将其条件分组在一起。闭包可以作为第二个参数给出，或者作为显式模型类之后的第三个参数给出：

```php
use App\Models\User;
use Illuminate\Database\Eloquent\Builder;

$user = $request->model('user_id', function (Builder $query) use ($request) {
    $query->where('team_id', $request->user()->team_id);
});

$author = $request->modelOrFail('author_id', User::class, function (Builder $query) use ($request) {
    $query->where('team_id', $request->user()->team_id);
});
```

<a name="retrieving-input-via-dynamic-properties"></a>
#### 通过动态属性检索输入

您还可以使用`Illuminate\Http\Request`实例上的动态属性来访问用户输入。例如，如果您的应用程序表单之一包含`name`字段，您可以像这样访问该字段的值：

```php
$name = $request->name;
```

当使用动态属性时，Laravel将首先在请求负载中查找参数的值。如果不存在，Laravel会在匹配的路由参数中查找该字段。

<a name="retrieving-a-portion-of-the-input-data"></a>
#### 检索部分输入数据

如果需要检索输入数据的子集，可以使用`only`和`except`方法。这两种方法都接受单个`array`或动态参数列表：

```php
$input = $request->only(['username', 'password']);

$input = $request->only('username', 'password');

$input = $request->except(['credit_card']);

$input = $request->except('credit_card');
```

> [!WARNING]
> `only`方法返回您请求的所有键/值对；但是，它不会返回请求中不存在的键/值对。

<a name="input-presence"></a>
### 输入存在

您可以使用`has`方法来确定请求中是否存在某个值。如果请求中存在该值，则`has`方法返回`true`：

```php
if ($request->has('name')) {
    // ...
}
```

当给定一个数组时，`has`方法将确定是否所有指定的值都存在：

```php
if ($request->has(['name', 'email'])) {
    // ...
}
```

如果存在任何指定值，则`hasAny`方法返回`true`：

```php
if ($request->hasAny(['name', 'email'])) {
    // ...
}
```

如果请求中存在值，`whenHas`方法将执行给定的闭包：

```php
$request->whenHas('name', function (string $input) {
    // ...
});
```

第二个闭包可以传递给`whenHas`方法，如果请求中不存在指定的值，该方法将被执行：

```php
$request->whenHas('name', function (string $input) {
    // The "name" value is present...
}, function () {
    // The "name" value is not present...
});
```

如果你想判断请求中是否存在某个值并且不是空字符串，可以使用`filled`方法：

```php
if ($request->filled('name')) {
    // ...
}
```

如果你想判断请求中是否缺少某个值或者是否为空字符串，可以使用`isNotFilled`方法：

```php
if ($request->isNotFilled('name')) {
    // ...
}
```

当给定一个数组时，`isNotFilled`方法将判断所有指定值是否缺失或为空：

```php
if ($request->isNotFilled(['name', 'email'])) {
    // ...
}
```

如果任何指定值不为空字符串，`anyFilled`方法将返回`true`：

```php
if ($request->anyFilled(['name', 'email'])) {
    // ...
}
```

如果请求中存在值并且不是空字符串，则`whenFilled`方法将执行给定的闭包：

```php
$request->whenFilled('name', function (string $input) {
    // ...
});
```

第二个闭包可以传递给`whenFilled`方法，如果指定的值没有“填充”，该方法将被执行：

```php
$request->whenFilled('name', function (string $input) {
    // The "name" value is filled...
}, function () {
    // The "name" value is not filled...
});
```

要确定请求中是否缺少给定的密钥，可以使用`missing`和`whenMissing`方法：

```php
if ($request->missing('name')) {
    // ...
}

$request->whenMissing('name', function () {
    // The "name" value is missing...
}, function () {
    // The "name" value is present...
});
```

<a name="merging-additional-input"></a>
### 合并附加输入

有时您可能需要手动将其他输入合并到请求的现有输入数据中。为此，您可以使用`merge`方法。如果请求中已经存在给定的输入键，它将被提供给`merge`方法的数据覆盖：

```php
$request->merge(['votes' => 0]);
```

如果请求的输入数据中尚不存在相应的键，则可以使用`mergeIfMissing`方法将输入合并到请求中：

```php
$request->mergeIfMissing(['votes' => 0]);
```

<a name="old-input"></a>
### 旧输入

Laravel允许您在下一个请求期间保留一个请求的输入。此功能对于在检测到验证错误后重新填充表单特别有用。然而，如果您使用Laravel附带的[验证功能](/docs/{{version}}/validation)，您可能不需要直接手动使用这些会话输入刷新方法，因为Laravel的一些内置验证工具会自动调用它们。

<a name="flashing-input-to-the-session"></a>
#### 闪烁输入到会话

`Illuminate\Http\Request`类上的`flash`方法会将当前输入刷新到[会话](/docs/{{version}}/session)，以便在用户下一次向应用程序发出请求时可用：

```php
$request->flash();
```

您还可以使用`flashOnly`和`flashExcept`方法将请求数据的子集刷新到会话。这些方法对于将密码等敏感信息保留在会话之外非常有用：

```php
$request->flashOnly(['username', 'email']);

$request->flashExcept('password');
```

<a name="flashing-input-then-redirecting"></a>
#### 闪烁输入然后重定向

由于您经常希望将输入刷新到会话，然后重定向到上一页，因此您可以使用`withInput`方法轻松地将输入刷新链接到重定向：

```php
return redirect('/form')->withInput();

return redirect()->route('user.create')->withInput();

return redirect('/form')->withInput(
    $request->except('password')
);
```

<a name="retrieving-old-input"></a>
#### 检索旧输入

要检索先前请求中闪现的输入，请在`Illuminate\Http\Request`的实例上调用`old`方法。 `old`方法将从[会话](/docs/{{version}}/session)中拉取之前闪现的输入数据：

```php
$username = $request->old('username');
```

Laravel还提供了一个全局的`old`助手。如果您在[Blade 模板](/docs/{{version}}/blade)中显示旧的输入，则使用`old`帮助程序重新填充表单会更方便。如果给定字段不存在旧输入，则返回`null`：

```blade
<input type="text" name="username" value="{{ old('username') }}">
```

<a name="cookies"></a>
### Cookie

<a name="retrieving-cookies-from-requests"></a>
#### 从请求中检索 Cookie

所有由Laravel框架创建的cookie都经过加密并使用验证码进行签名，这意味着如果客户端更改了它们，它们将被视为无效。要从请求中检索 cookie 值，请在`Illuminate\Http\Request`实例上使用`cookie`方法：

```php
$value = $request->cookie('name');
```

<a name="input-trimming-and-normalization"></a>
## 输入调整和标准化

默认情况下，Laravel包含应用程序全局中间件堆栈中的`Illuminate\Foundation\Http\Middleware\TrimStrings`和`Illuminate\Foundation\Http\Middleware\ConvertEmptyStringsToNull`中间件。这些中间件会自动修剪请求中所有传入的字符串字段，并将任何空字符串字段转换为`null`。这使您不必担心路由和控制器中的这些标准化问题。

#### 禁用输入标准化

如果您想对所有请求禁用此行为，您可以通过调用应用程序的`bootstrap/app.php`文件中的`$middleware->remove`方法从应用程序的中间件堆栈中删除这两个中间件：

```php
use Illuminate\Foundation\Http\Middleware\ConvertEmptyStringsToNull;
use Illuminate\Foundation\Http\Middleware\TrimStrings;

->withMiddleware(function (Middleware $middleware): void {
    $middleware->remove([
        ConvertEmptyStringsToNull::class,
        TrimStrings::class,
    ]);
})
```

如果您想对应用程序的一部分请求禁用字符串修剪和空字符串转换，您可以在应用程序的`bootstrap/app.php`文件中使用`trimStrings`和`convertEmptyStringsToNull`中间件方法。两种方法都接受一个闭包数组，该数组应返回`true`或`false`以指示是否应跳过输入规范化：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->convertEmptyStringsToNull(except: [
        fn (Request $request) => $request->is('admin/*'),
    ]);

    $middleware->trimStrings(except: [
        fn (Request $request) => $request->is('admin/*'),
    ]);
})
```

<a name="files"></a>
## 文件

<a name="retrieving-uploaded-files"></a>
### 检索上传的文件

您可以使用`file`方法或使用动态属性从`Illuminate\Http\Request`实例检索上传的文件。 `file`方法返回`Illuminate\Http\UploadedFile`类的实例，该类扩展了PHP `SplFileInfo`类，并提供了多种与文件交互的方法：

```php
$file = $request->file('photo');

$file = $request->photo;
```

您可以使用`hasFile`方法确定请求中是否存在文件：

```php
if ($request->hasFile('photo')) {
    // ...
}
```

如果上传的文件是需要在存储之前进行操作的图像，则可以使用`image`方法检索`Illuminate\Image\Image`实例，如果文件不存在则使用`null`：

```php
$image = $request->image('photo');
```

有关操作图像的更多信息，请参阅完整的[图像处理文档](/docs/{{version}}/images)。

<a name="validating-successful-uploads"></a>
#### 验证上传成功

除了检查文件是否存在之外，您还可以通过`isValid`方法验证文件上传是否没有问题：

```php
if ($request->file('photo')->isValid()) {
    // ...
}
```

<a name="file-paths-extensions"></a>
#### 文件路径和扩展名

`UploadedFile`类还包含访问文件的完全限定路径及其扩展名的方法。 `extension`方法将尝试根据文件的内容猜测文件的扩展名。此扩展可能与客户端提供的扩展不同：

```php
$path = $request->photo->path();

$extension = $request->photo->extension();
```

<a name="other-file-methods"></a>
#### 其他文件方法

在`UploadedFile`个实例上还有多种其他方法可用。有关这些方法的更多信息，请查看[类的 API 文档](https://github.com/symfony/symfony/blob/6.0/src/Symfony/Component/HttpFoundation/File/UploadedFile.php)。

<a name="storing-uploaded-files"></a>
### 存储上传的文件

要存储上传的文件，您通常会使用您配置的[文件系统](/docs/{{version}}/filesystem)之一。 `UploadedFile`类有一个`store`方法，可以将上传的文件移动到您的一个磁盘，该磁盘可能是本地文件系统上的位置，也可能是 Amazon S3 等云存储位置。

`store`方法接受相对于文件系统配置的根目录的文件存储路径。该路径不应包含文件名，因为将自动生成唯一的 ID 来用作文件名。

`store`方法还接受可选的第二个参数，表示用于存储文件的磁盘名称。该方法将返回文件相对于磁盘根目录的路径：

```php
$path = $request->photo->store('images');

$path = $request->photo->store('images', 's3');
```

如果你不想自动生成文件名，可以使用`storeAs`方法，它接受路径、文件名和磁盘名作为参数：

```php
$path = $request->photo->storeAs('images', 'filename.jpg');

$path = $request->photo->storeAs('images', 'filename.jpg', 's3');
```

> [!NOTE]
> 关于Laravel中文件存储的更多信息，请查看完整的[文件存储文档](/docs/{{version}}/filesystem)。

<a name="configuring-trusted-proxies"></a>
## 配置可信代理

当在终止 TLS / SSL 证书的负载均衡器后面运行应用程序时，您可能会注意到，在使用`url`帮助程序时，您的应用程序有时不会生成 HTTPS 链接。通常，这是因为您的应用程序正在端口 80 上从负载均衡器转发流量，并且不知道它应该生成安全链接。

为了解决这个问题，您可以启用Laravel应用程序中包含的`Illuminate\Http\Middleware\TrustProxies`中间件，它允许您快速自定义应用程序应信任的负载均衡器或代理。应使用应用程序的`bootstrap/app.php`文件中的`trustProxies`中间件方法指定您的可信代理：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustProxies(at: [
        '192.168.1.1',
        '10.0.0.0/8',
    ]);
})
```

除了配置受信任的代理之外，您还可以配置应受信任的代理标头：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustProxies(headers: Request::HEADER_X_FORWARDED_FOR |
        Request::HEADER_X_FORWARDED_HOST |
        Request::HEADER_X_FORWARDED_PORT |
        Request::HEADER_X_FORWARDED_PROTO |
        Request::HEADER_X_FORWARDED_AWS_ELB
    );
})
```

> [!NOTE]
> 如果您使用AWS Elastic Load Balancing，`headers`值应为`Request::HEADER_X_FORWARDED_AWS_ELB`。如果您的负载均衡器使用[RFC 7239](https://www.rfc-editor.org/rfc/rfc7239#section-4)中的标准`Forwarded`标头，则`headers`值应为`Request::HEADER_FORWARDED`。有关`headers`值中可能使用的常量的更多信息，请查看Symfony的关于[信任代理](https://symfony.com/doc/current/deployment/proxies.html)的文档。

<a name="trusting-all-proxies"></a>
#### 信任所有代理

如果您使用 Amazon AWS 或其他“云”负载均衡器提供商，您可能不知道实际均衡器的 IP 地址。在这种情况下，您可以使用`*`来信任所有代理：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustProxies(at: '*');
})
```

<a name="configuring-trusted-hosts"></a>
## 配置可信主机

默认情况下，Laravel将响应它收到的所有请求，无论 HTTP 请求的`Host`标头的内容如何。此外，在 Web 请求期间生成应用程序的绝对 URL 时，将使用`Host`标头的值。

通常，您应该将 Web 服务器（例如 Nginx 或 Apache）配置为仅向与给定主机名匹配的应用程序发送请求。然而，如果您没有能力直接定制您的网络服务器，并且需要指示Laravel只响应某些主机名，您可以通过为您的应用程序启用`Illuminate\Http\Middleware\TrustHosts`中间件来实现。

要启用`TrustHosts`中间件，您应该在应用程序的`bootstrap/app.php`文件中调用`trustHosts`中间件方法。使用此方法的`at`参数，您可以指定应用程序应响应的主机名。主机名字符串被视为正则表达式。带有其他`Host`标头的传入请求将被拒绝：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustHosts(at: ['^laravel\.test$']);
})
```

默认情况下，来自应用程序 URL 子域的请求也会自动受到信任。如果你想禁用这个行为，你可以使用`subdomains`参数：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustHosts(at: ['^laravel\.test$'], subdomains: false);
})
```

如果您需要访问应用程序的配置文件或数据库来确定您的可信主机，您可以为`at`参数提供一个闭包：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustHosts(at: fn () => config('app.trusted_hosts'));
})
```

如果您只需要信任应用程序自己的主机，则可以省略`at`参数。然后Laravel将信任由应用程序的`app.url`配置值定义的主机及其所有子域：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustHosts(subdomains: true);
})
```

如果您只想信任应用程序的`app.url`配置值定义的主机，而不信任其任何子域，则可以将`false`传递给`subdomains`参数：

```php
->withMiddleware(function (Middleware $middleware): void {
    $middleware->trustHosts(subdomains: false);
})
```
