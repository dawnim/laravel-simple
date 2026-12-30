# 分页

- [简介](#introduction)
- [基本用法](#basic-usage)
    - [对查询生成器结果进行分页](#paginating-query-builder-results)
    - [分页Eloquent条结果](#paginating-eloquent-results)
    - [游标分页](#cursor-pagination)
    - [手动创建分页器](#manually-creating-a-paginator)
    - [自定义分页 URL](#customizing-pagination-urls)
- [显示分页结果](#displaying-pagination-results)
    - [调整分页链接窗口](#adjusting-the-pagination-link-window)
    - [将结果转换为 JSON](#converting-results-to-json)
- [自定义分页视图](#customizing-the-pagination-view)
    - [使用引导程序](#using-bootstrap)
- [Paginator 和 LengthAwarePaginator 实例方法](#paginator-instance-methods)
- [游标分页器实例方法](#cursor-paginator-instance-methods)

<a name="introduction"></a>
## 简介

在其他框架中，分页可能会非常痛苦。我们希望Laravel的分页方法能够带来一股新鲜空气。 Laravel的分页器与[查询生成器](/docs/{{version}}/queries)、[Eloquent ORM](/docs/{{version}}/eloquent)集成，提供方便、易用的零配置数据库记录分页。

默认情况下，分页器生成的HTML兼容[Tailwind CSS 框架](https://tailwindcss.com/)；但是，Bootstrap 分页支持也是可用的。

<a name="tailwind"></a>
#### Tailwind

如果您在 Tailwind 4.x 中使用Laravel的默认 Tailwind 分页视图，您的应用程序的`resources/css/app.css`文件将已经正确配置为`@source` Laravel的分页视图：

```css
@import 'tailwindcss';

@source '../../vendor/laravel/framework/src/Illuminate/Pagination/resources/views/*.blade.php';
```

<a name="basic-usage"></a>
## 基本用法

<a name="paginating-query-builder-results"></a>
### 对查询生成器结果进行分页

对项目进行分页的方法有多种。最简单的就是在[查询生成器](/docs/{{version}}/queries)或[Eloquent查询](/docs/{{version}}/eloquent)上使用`paginate`方法。 `paginate`方法会根据用户当前查看的页面自动设置查询的“限制”和“偏移量”。默认情况下，当前页面是通过 HTTP 请求上的`page`查询字符串参数的值来检测的。该值由Laravel自动检测，并且也会自动插入到分页器生成的链接中。

在此示例中，传递给`paginate`方法的唯一参数是您希望“每页”显示的项目数。在本例中，我们指定要每页显示`15`个项目：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Support\Facades\DB;
use Illuminate\View\View;

class UserController extends Controller
{
    /**
     * Show all application users.
     */
    public function index(): View
    {
        return view('user.index', [
            'users' => DB::table('users')->paginate(15)
        ]);
    }
}
```

<a name="simple-pagination"></a>
#### 简单分页

`paginate`方法在从数据库检索记录之前统计查询匹配的记录总数。这样做是为了让分页器知道总共有多少页记录。但是，如果您不打算在应用程序的 UI 中显示总页数，则不需要记录计数查询。

因此，如果您只需要在应用程序的 UI 中显示简单的“下一个”和“上一个”链接，则可以使用`simplePaginate`方法来执行单个高效的查询：

```php
$users = DB::table('users')->simplePaginate(15);
```

<a name="paginating-eloquent-results"></a>
### 分页Eloquent条结果

您还可以对[Eloquent](/docs/{{version}}/eloquent)个查询进行分页。在本例中，我们将对`App\Models\User`模型进行分页，并表明我们计划每页显示 15 条记录。正如您所看到的，语法与对查询生成器结果进行分页几乎相同：

```php
use App\Models\User;

$users = User::paginate(15);
```

当然，您可以在对查询设置其他约束后调用`paginate`方法，例如`where`子句：

```php
$users = User::where('votes', '>', 100)->paginate(15);
```

对Eloquent模型进行分页时也可以使用`simplePaginate`方法：

```php
$users = User::where('votes', '>', 100)->simplePaginate(15);
```

同样，可以使用`cursorPaginate`方法对Eloquent模型进行游标分页：

```php
$users = User::where('votes', '>', 100)->cursorPaginate(15);
```

<a name="multiple-paginator-instances-per-page"></a>
#### 每页多个分页器实例

有时，您可能需要在应用程序呈现的单个屏幕上呈现两个单独的分页器。但是，如果两个分页器实例都使用`page`查询字符串参数来存储当前页面，则两个分页器会发生冲突。要解决此冲突，您可以通过提供给`paginate`、`simplePaginate`和`cursorPaginate`方法的第三个参数传递您希望用于存储分页器当前页面的查询字符串参数的名称：

```php
use App\Models\User;

$users = User::where('votes', '>', 100)->paginate(
    $perPage = 15, $columns = ['*'], $pageName = 'users'
);
```

<a name="cursor-pagination"></a>
### 游标分页

虽然`paginate`和`simplePaginate`使用 SQL“offset”子句创建查询，但游标分页通过构造“where”子句来比较查询中包含的有序列的值来工作，从而在Laravel的所有分页方法中提供最高效的数据库性能。这种分页方法特别适合大型数据集和“无限”滚动用户界面。

与基于偏移量的分页（在分页器生成的 URL 的查询字符串中包含页码）不同，基于游标的分页在查询字符串中放置一个“游标”字符串。游标是一个编码字符串，包含下一个分页查询应开始分页的位置及其应分页的方向：

```text
http://localhost/users?cursor=eyJpZCI6MTUsIl9wb2ludHNUb05leHRJdGVtcyI6dHJ1ZX0
```

您可以通过查询生成器提供的`cursorPaginate`方法创建一个基于游标的分页器实例。该方法返回`Illuminate\Pagination\CursorPaginator`的实例：

```php
$users = DB::table('users')->orderBy('id')->cursorPaginate(15);
```

一旦您检索到游标分页器实例，您就可以像使用`paginate`和`simplePaginate`方法时通常所做的那样[显示分页结果](#displaying-pagination-results)。有关游标分页器提供的实例方法的更多信息，请参阅[游标分页器实例方法文档](#cursor-paginator-instance-methods)。

> [!WARNING]
> 您的查询必须包含“order by”子句才能利用游标分页。此外，查询排序所依据的列必须属于您要分页的表。

<a name="cursor-vs-offset-pagination"></a>
#### 游标与偏移分页

为了说明偏移分页和游标分页之间的差异，让我们看一些示例 SQL 查询。以下两个查询都将显示按`id`排序的`users`表的“第二页”结果：

```sql
# Offset Pagination...
select * from users order by id asc limit 15 offset 15;

# Cursor Pagination...
select * from users where id > 15 order by id asc limit 15;
```

与偏移分页相比，游标分页查询具有以下优点：

- 对于大型数据集，如果对“order by”列建立索引，则游标分页将提供更好的性能。这是因为“offset”子句会扫描所有先前匹配的数据。
- 对于频繁写入的数据集，如果最近在用户当前正在查看的页面中添加或删除了结果，则偏移分页可能会跳过记录或显示重复项。

然而，游标分页有以下限制：

- 与`simplePaginate`一样，游标分页只能用于显示“下一页”和“上一页”链接，不支持生成带页码的链接。
- 它要求排序至少基于一个唯一列或唯一列的组合。不支持具有`null`值的列。
- 仅当“order by”子句中的查询表达式具有别名并添加到“select”子句中时，才支持它们。
- 不支持带参数的查询表达式。

<a name="manually-creating-a-paginator"></a>
### 手动创建分页器

有时您可能希望手动创建分页实例，并向其传递内存中已有的项目数组。您可以根据需要创建`Illuminate\Pagination\Paginator`、`Illuminate\Pagination\LengthAwarePaginator`或`Illuminate\Pagination\CursorPaginator`实例来实现此目的。

`Paginator`和`CursorPaginator`类不需要知道结果集中的项目总数；但是，正因为如此，这些类没有用于检索最后一页索引的方法。 `LengthAwarePaginator`接受与`Paginator`几乎相同的论点；但是，它需要计算结果集中的项目总数。

换句话说，`Paginator`对应查询构建器上的`simplePaginate`方法，`CursorPaginator`对应`cursorPaginate`方法，`LengthAwarePaginator`对应`paginate`方法。

> [!WARNING]
> 手动创建分页器实例时，您应该手动“切片”传递给分页器的结果数组。如果您不确定如何操作，请查看[数组切片](https://secure.php.net/manual/en/function.array-slice.php) PHP功能。

<a name="customizing-pagination-urls"></a>
### 自定义分页 URL

默认情况下，分页器生成的链接将与当前请求的 URI 匹配。然而，分页器的`withPath`方法允许您自定义分页器在生成链接时使用的URI。例如，如果您希望分页器生成像`http://example.com/admin/users?page=N`这样的链接，则应该将`/admin/users`传递给`withPath`方法：

```php
use App\Models\User;

Route::get('/users', function () {
    $users = User::paginate(15);

    $users->withPath('/admin/users');

    // ...
});
```

<a name="appending-query-string-values"></a>
#### 追加查询字符串值

您可以使用`appends`方法附加到分页链接的查询字符串中。例如，要将`sort=votes`附加到每个分页链接，您应该对`appends`进行以下调用：

```php
use App\Models\User;

Route::get('/users', function () {
    $users = User::paginate(15);

    $users->appends(['sort' => 'votes']);

    // ...
});
```

如果您想将当前请求的所有查询字符串值附加到分页链接，可以使用`withQueryString`方法：

```php
$users = User::paginate(15)->withQueryString();
```

<a name="appending-hash-fragments"></a>
#### 附加哈希片段

如果您需要在分页器生成的URL中附加“哈希片段”，您可以使用`fragment`方法。例如，要将`#users`附加到每个分页链接的末尾，您应该像这样调用`fragment`方法：

```php
$users = User::paginate(15)->fragment('users');
```

<a name="displaying-pagination-results"></a>
## 显示分页结果

当调用`paginate`方法时，您将收到`Illuminate\Pagination\LengthAwarePaginator`的实例，而调用`simplePaginate`方法时返回`Illuminate\Pagination\Paginator`的实例。最后，调用`cursorPaginate`方法返回`Illuminate\Pagination\CursorPaginator`的实例。

这些对象提供了几种描述结果集的方法。除了这些辅助方法之外，分页器实例是迭代器，并且可以作为数组循环。因此，一旦检索到结果，您就可以使用[Blade](/docs/{{version}}/blade)来显示结果并渲染页面链接：

```blade
<div class="container">
    @foreach ($users as $user)
        {{ $user->name }}
    @endforeach
</div>

{{ $users->links() }}
```

`links`方法将呈现结果集中其余页面的链接。这些链接中的每一个都已经包含正确的`page`查询字符串变量。请记住，`links`方法生成的 HTML 与[Tailwind CSS 框架](https://tailwindcss.com)方法兼容。

<a name="adjusting-the-pagination-link-window"></a>
### 调整分页链接窗口

当分页器显示分页链接时，会显示当前页码以及当前页前后三页的链接。使用`onEachSide`方法，您可以控制在分页器生成的链接的中间滑动窗口内当前页面每一侧显示多少个附加链接：

```blade
{{ $users->onEachSide(5)->links() }}
```

<a name="converting-results-to-json"></a>
### 将结果转换为 JSON

Laravel分页器类实现`Illuminate\Contracts\Support\Jsonable`接口契约并公开`toJson`方法，因此很容易将分页结果转换为JSON。您还可以通过从路由或控制器操作返回分页器实例将其转换为 JSON：

```php
use App\Models\User;

Route::get('/users', function () {
    return User::paginate();
});
```

来自分页器的 JSON 将包含`total`、`current_page`、`last_page`等元信息。结果记录可通过 JSON 数组中的`data`键获取。以下是通过从路由返回分页器实例创建的 JSON 示例：

```json
{
   "total": 50,
   "per_page": 15,
   "current_page": 1,
   "last_page": 4,
   "first_page_url": "http://laravel.app?page=1",
   "last_page_url": "http://laravel.app?page=4",
   "next_page_url": "http://laravel.app?page=2",
   "prev_page_url": null,
   "path": "http://laravel.app",
   "from": 1,
   "to": 15,
   "data":[
        {
            // Record...
        },
        {
            // Record...
        }
   ]
}
```

<a name="customizing-the-pagination-view"></a>
## 自定义分页视图

默认情况下，呈现的显示分页链接的视图与[Tailwind CSS](https://tailwindcss.com)框架兼容。但是，如果您不使用 Tailwind，您可以自由定义自己的视图来呈现这些链接。当在分页器实例上调用`links`方法时，您可以将视图名称作为第一个参数传递给该方法：

```blade
{{ $paginator->links('view.name') }}

<!-- Passing additional data to the view... -->
{{ $paginator->links('view.name', ['foo' => 'bar']) }}
```

然而，自定义分页视图的最简单方法是使用`vendor:publish`命令将它们导出到`resources/views/vendor`目录：

```shell
php artisan vendor:publish --tag=laravel-pagination
```

该命令会将视图放置在应用程序的`resources/views/vendor/pagination`目录中。该目录下的`tailwind.blade.php`文件对应默认的分页视图。您可以编辑此文件来修改分页 HTML。

如果您想指定不同的文件作为默认分页视图，您可以在`App\Providers\AppServiceProvider`类的`boot`方法中调用分页器的`defaultView`和`defaultSimpleView`方法：

```php
<?php

namespace App\Providers;

use Illuminate\Pagination\Paginator;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    /**
     * Bootstrap any application services.
     */
    public function boot(): void
    {
        Paginator::defaultView('view-name');

        Paginator::defaultSimpleView('view-name');
    }
}
```

<a name="using-bootstrap"></a>
### 使用引导程序

Laravel包括使用[引导CSS](https://getbootstrap.com/)构建的分页视图。要使用这些视图而不是默认的 Tailwind 视图，您可以在`App\Providers\AppServiceProvider`类的`boot`方法中调用分页器的`useBootstrapFour`或`useBootstrapFive`方法：

```php
use Illuminate\Pagination\Paginator;

/**
 * Bootstrap any application services.
 */
public function boot(): void
{
    Paginator::useBootstrapFive();
    Paginator::useBootstrapFour();
}
```

<a name="paginator-instance-methods"></a>
## Paginator / LengthAwarePaginator 实例方法

每个分页器实例通过以下方法提供附加分页信息：

<div class="overflow-auto">

| 方法                                  | 描述                                                                                                  |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `$paginator->count()`                   | 获取当前页面的项目数。                                                                |
| `$paginator->currentPage()`             | 获取当前页码。                                                                                 |
| `$paginator->firstItem()`               | 获取结果中第一项的结果编号。                                                      |
| `$paginator->getOptions()`              | 获取分页器选项。                                                                                   |
| `$paginator->getUrlRange($start, $end)` | 创建一系列分页 URL。                                                                           |
| `$paginator->hasPages()`                | 确定是否有足够的项目可以拆分为多个页面。                                            |
| `$paginator->hasMorePages()`            | 确定数据存储中是否还有更多项目。                                                         |
| `$paginator->items()`                   | 获取当前页面的项目。                                                                          |
| `$paginator->lastItem()`                | 获取结果中最后一项的结果编号。                                                       |
| `$paginator->lastPage()`                | 获取最后一个可用页面的页码。 （使用`simplePaginate`时不可用）。                 |
| `$paginator->nextPageUrl()`             | 获取下一页的 URL。                                                                               |
| `$paginator->onFirstPage()`             | 确定分页器是否位于第一页。                                                             |
| `$paginator->onLastPage()`              | 确定分页器是否位于最后一页。                                                              |
| `$paginator->perPage()`                 | 每页显示的项目数。                                                                    |
| `$paginator->previousPageUrl()`         | 获取上一页的 URL。                                                                           |
| `$paginator->total()`                   | 确定数据存储中匹配项的总数。 （使用`simplePaginate`时不可用）。 |
| `$paginator->url($page)`                | 获取给定页码的 URL。                                                                         |
| `$paginator->getPageName()`             | 获取用于存储页面的查询字符串变量。                                                        |
| `$paginator->setPageName($name)`        | 设置用于存储页面的查询字符串变量。                                                        |
| `$paginator->through($callback)`        | 使用回调来转换每个项目。                                                                        |

</div>

<a name="cursor-paginator-instance-methods"></a>
## 游标分页器实例方法

每个游标分页器实例通过以下方法提供附加分页信息：

<div class="overflow-auto">

| 方法                          | 描述                                                       |
| ------------------------------- | ----------------------------------------------------------------- |
| `$paginator->count()`           | 获取当前页面的项目数。                     |
| `$paginator->cursor()`          | 获取当前游标实例。                                  |
| `$paginator->getOptions()`      | 获取分页器选项。                                        |
| `$paginator->hasPages()`        | 确定是否有足够的项目可以拆分为多个页面。 |
| `$paginator->hasMorePages()`    | 确定数据存储中是否还有更多项目。              |
| `$paginator->getCursorName()`   | 获取用于存储游标的查询字符串变量。           |
| `$paginator->items()`           | 获取当前页面的项目。                               |
| `$paginator->nextCursor()`      | 获取下一组项目的游标实例。                |
| `$paginator->nextPageUrl()`     | 获取下一页的 URL。                                    |
| `$paginator->onFirstPage()`     | 确定分页器是否位于第一页。                  |
| `$paginator->onLastPage()`      | 确定分页器是否位于最后一页。                   |
| `$paginator->perPage()`         | 每页显示的项目数。                         |
| `$paginator->previousCursor()`  | 获取前一组项目的游标实例。            |
| `$paginator->previousPageUrl()` | 获取上一页的 URL。                                |
| `$paginator->setCursorName()`   | 设置用于存储游标的查询字符串变量。           |
| `$paginator->url($cursor)`      | 获取给定游标实例的 URL。                          |

</div>
