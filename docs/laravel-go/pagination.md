# 分页

- [简介](#introduction)
- [基本用法](#basic-usage)
    - [对查询结果进行分页](#paginating-query-results)
    - [分页模型](#paginating-models)
    - [游标分页](#cursor-pagination)
    - [分页器方法](#paginator-methods)
    - [自定义分页 URL](#customizing-pagination-urls)
    - [每页多个分页器](#multiple-paginators-per-page)
    - [获取特定页面](#fetching-a-specific-page)
    - [手动创建分页器](#manually-creating-a-paginator)
- [显示分页结果](#displaying-pagination-results)
    - [将结果转换为 JSON](#converting-results-to-json)
    - [在视图中渲染链接](#rendering-links-in-views)
    - [使用 Inertia 渲染链接](#rendering-links-with-inertia)
    - [无限滚动](#infinite-scroll)

<a name="introduction"></a>
## 简介

数据量增大时，不宜在一次响应中返回整张表。Laravel 的分页器可直接配合[查询构造器](queries.md)和[模型](models.md)使用。在处理函数中，`r.Page`从请求的`page`查询参数读取当前页码，查询的`Paginate`方法只获取该页记录，并生成相邻页的链接。API 处理函数可以将分页器作为 JSON 返回，也可以把它传给[Inertia](inertia.md)页面，或在[视图](views.md)中渲染分页链接。

<a name="basic-usage"></a>
## 基本用法

<a name="paginating-query-results"></a>
### 对查询结果进行分页

要对查询进行分页，请使用请求和所需的页面调用`Paginate`，并在括号中给出每行的类型。 `r.Page(15)`从请求的`page`查询参数中读取页码，每页放置15行。始终对查询进行排序，以便从一个请求到下一个请求的每一行都位于同一页面上。例如，此处理函数以 JSON 形式返回每页 15 个订阅者：

```go
package subscribers

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Subscriber struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func Index(r *web.Request) *web.Response {
	subscribers, err := db.Table("subscribers").OrderBy("email").Paginate[Subscriber](r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(subscribers)
}
```

`Paginate`返回`*pagination.Paginator[Subscriber]`。除了以 JSON 形式返回分页器或将其传递给视图之外，您还可以在处理函数中调用其方法来读取当前页面的行、总计和导航 URL（查看[分页器方法](#paginator-methods)以获取完整列表）：

```go
for _, subscriber := range subscribers.Items() {
	fmt.Println(subscriber.Email)
}

page := subscribers.CurrentPage()
total := subscribers.Total()
nextURL := subscribers.NextPageURL()
```

因为`Paginate`报告有多少页，所以它运行第二个查询来计算每个匹配的行。如果您的页面仅显示“上一页”和“下一页”链接，请改用`SimplePaginate`。它会跳过对大表的计数查询并返回`SimplePaginator`：

```go
subscribers, err := db.Table("subscribers").OrderBy("id").SimplePaginate[Subscriber](r, r.Page(15))
```

<a name="paginating-models"></a>
### 分页模型

您还可以对模型查询进行分页。模型查询的每一行都已经是一个模型，因此`Paginate`不需要括号。例如，此处理函数使用[模型指南](models.md)中的`Post`模型列出已发布的帖子，最新的在前：

```go
package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		WhereNotNull("published_at").
		Latest("published_at").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(posts)
}
```

分页模型查询会预加载传递给[`With`](model-relationships.md#eager-loading)的任何关系，就像`Get`一样。如果您想在返回分页器之前转换每个模型，例如转换为较小的响应结构，请调用`Map`。它返回一个新的分页器，其中每个项目都替换为函数返回的内容，并保留页码和链接：

```go
type PostSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

summaries := posts.Map(func(post models.Post) PostSummary {
	return PostSummary{ID: post.ID, Title: post.Title}
})
```

<a name="cursor-pagination"></a>
### 游标分页

`Paginate`和`SimplePaginate`跳过带有SQL`offset`子句的行。在深层页面上，数据库仍然必须读取并丢弃每个跳过的行，如果在用户分页结果时插入新记录，则行会向下移动，并且可能会在相邻页面中出现两次。

`CursorPaginate`通过将页面最后一行的有序列值编码为不透明的`cursor`查询参数来避免这两个问题，因此下一个请求会在该行之后直接恢复。在处理函数中，`r.Page`从请求中读取该游标。 `CursorPaginate`返回`CursorPaginator`：

```go
posts, err := model.Query[models.Post]().
	Latest().
	Latest("id").
	CursorPaginate(r, r.Page(15))
```

例如，在第 500 页，`Paginate`要求数据库读取并丢弃 7,485 行：

```sql
select * from posts order by created_at desc, id desc limit 15 offset 7485
```

相比之下，`CursorPaginate`请求上一页游标之后的行，有序列上的索引可以直接找到这些行。它会额外读取一行来了解另一页是否存在：

```sql
select * from posts
where (created_at < ? or (created_at = ? and (id < ?)))
order by created_at desc, id desc
limit 16
```

我们建议对提要、无限滚动和大型表使用游标分页。由于游标分页器仅链接到上一页和下一页，因此当您的页面显示编号的页面链接时，请使用`Paginate`。

按唯一标识每一行的列组合进行排序，例如时间戳后跟 ID。查询无订单页面`id`。有序列不能容纳`NULL`。

<a name="paginator-methods"></a>
### 分页器方法

每个分页器（`Paginator`、`SimplePaginator`和`CursorPaginator`）都提供以下方法：

| 方法 | 描述 |
| --- | --- |
| `Items()` | 返回当前页面上的项目。 |
| `PerPage()` | 返回每页的项目数。 |
| `HasMorePages()` | 返回当前页面之后是否有其他页面。 |
| `PreviousPageURL()`, `NextPageURL()` | 返回上一页或下一页的 URL，或两端的`""`。 |
| `Map(fn)` | 返回一个新的分页器，当前页面上的每个项目都被`fn`返回的内容替换。 |
| `WithQueryString()`, `Appends(values)`, `WithPath(path)` | 返回带有自定义分页 URL 的新分页器。 |

基于偏移量的分页器（`Paginator`和`SimplePaginator`）还提供：

| 方法 | 描述 |
| --- | --- |
| `CurrentPage()` | 返回当前页码，从 1 开始。 |
| `URL(page)` | 返回给定页码的 URL。 |

`Paginator`（由`Paginate`返回）根据总行数添加方法：

| 方法 | 描述 |
| --- | --- |
| `Total()` | 返回所有页面中匹配行的总数。 |
| `LastPage()` | 返回最后一页的页码。 |
| `Links()` | 返回要呈现的页面链接，因为 JSON `links` 数组保存它们。 |
| `OnEachSide(count)` | 返回一个新的分页器，在`Links`中当前页面的每一侧都有`count`个页面链接。 |

`CursorPaginator`（由`CursorPaginate`返回）添加游标助手：

| 方法 | 描述 |
| --- | --- |
| `PreviousCursor()`, `NextCursor()` | 返回上一页或下一页的游标，或两端的零游标。 |
| `OnFirstPage()` | 返回当前页是否为第一页。 |

<a name="customizing-pagination-urls"></a>
### 自定义分页 URL

默认情况下，分页URL从当前请求的URL开始，只添加`page`参数，例如`https://example.com/users?page=2`。该请求的其他查询参数被忽略，因此导航到第 2 页会删除活动搜索或排序顺序。调用`WithQueryString`保留整个查询字符串：

```go
users, err := model.Query[models.User]().OrderBy("name").Paginate(r, r.Page(15))
if err != nil {
	return web.Fail(err)
}

return web.JSON(users.WithQueryString())
```

`WithQueryString`保留请求中的每个参数，包括处理函数从未读取的参数。如果您只想保留处理函数使用的参数，请将它们从标准`net/url`包中作为`url.Values`传递给`Appends`。 `Appends`省略了空值，因此当请求没有搜索时，页面URL也没有`search=`参数。例如，此处理函数按名称搜索用户并将搜索保留在每个页面链接中：

```go
var filters struct {
	Search string `json:"search"`
}
if err := r.QueryInto(&filters); err != nil {
	return web.Fail(err)
}

users, err := model.Query[models.User]().
	When(filters.Search != "", func(q *model.Builder[models.User]) *model.Builder[models.User] {
		return q.Where("name", "like", "%"+filters.Search+"%")
	}).
	OrderBy("name").
	Paginate(r, r.Page(15))
if err != nil {
	return web.Fail(err)
}

return web.JSON(users.Appends(url.Values{"search": {filters.Search}}))
```

要从其他路径构建页面 URL，例如`https://example.com/admin/users?page=2`，请调用`WithPath`：

```go
return web.JSON(users.WithPath("/admin/users"))
```

`WithQueryString`、`Appends`和`WithPath`各自返回一个新的分页器，并保持您调用它们的分页器不变，因此返回或传递它们返回的分页器。

<a name="multiple-paginators-per-page"></a>
### 每页多个分页器

在同一页面上渲染多个分页列表时，例如在帖子旁边有用户的仪表板，请为每个列表指定自己的查询参数`r.PageNamed`。它从您指定的参数中读取页码或`CursorPaginate`的游标，并将该页面写入页面 URL 中的该参数。在两个分页器上调用`WithQueryString`，以便对一个列表进行分页保留另一个列表的位置：

```go
users, err := model.Query[models.User]().OrderBy("name").Paginate(r, r.PageNamed("users", 15))
if err != nil {
	return web.Fail(err)
}

posts, err := model.Query[models.Post]().Latest("id").Paginate(r, r.PageNamed("posts", 15))
if err != nil {
	return web.Fail(err)
}

return inertia.Render("Dashboard", inertia.Props{
	"users": users.WithQueryString(),
	"posts": posts.WithQueryString(),
})
```

<a name="fetching-a-specific-page"></a>
### 获取特定页面

默认情况下，`r.Page`从请求的查询字符串中读取页码或游标。当页面来自其他地方，例如JSON请求体时，设置`r.Page`返回的`pagination.Page`的`Number`字段。对于游标，用`pagination.ParseCursor`解析文本并设置`Cursor`字段：

```go
type UserSearch struct {
	Page int `json:"page"`
}

func Search(r *web.Request) *web.Response {
	search, err := r.Bind[UserSearch]()
	if err != nil {
		return web.Fail(err)
	}

	page := r.Page(15)
	page.Number = search.Page

	users, err := model.Query[models.User]().OrderBy("id").Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}
```

[控制台命令](console.md)或测试没有读取请求，因此您自己构建`pagination.Page`并传递命令的上下文。如果没有`URL`，则页面 URL 从`/`开始：

```go
posts, err := model.Query[models.Post]().
	OrderBy("id").
	Paginate(ctx, pagination.Page{Number: 2, Size: 15})
```

<a name="manually-creating-a-paginator"></a>
### 手动创建分页器

有时，项目来自查询生成器之外的源，例如原始 SQL 或外部 API。自己取一页的item，然后把该页的item、总条数、页数传给`pagination.New`。对于查询的`offset`，`page.Offset()`返回页面之前的行数：

```go
package subscribers

import (
	"go.laravel.com/db"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	page := r.Page(15)

	subscribers, err := db.Select[Subscriber](r,
		"select id, email from subscribers order by id limit ? offset ?", page.Size, page.Offset())
	if err != nil {
		return web.Fail(err)
	}

	total, err := db.SelectOne[int](r, "select count(*) from subscribers")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pagination.New(subscribers, total, page))
}
```

<a name="displaying-pagination-results"></a>
## 显示分页结果

<a name="converting-results-to-json"></a>
### 将结果转换为 JSON

分页器实现`json.Marshaler`，将其项目与分页元数据和 URL 一起编码在`data`下。直接用`web.JSON`返回一个分页器； `r.Page(15)`第2页编码如下：

```json
{
    "current_page": 2,
    "data": [{ "id": 16, "name": "Taylor" }],
    "first_page_url": "https://example.com/users?page=1",
    "from": 16,
    "last_page": 3,
    "last_page_url": "https://example.com/users?page=3",
    "links": [
        { "url": "https://example.com/users?page=1", "label": "&laquo; Previous", "page": 1, "active": false },
        { "url": "https://example.com/users?page=1", "label": "1", "page": 1, "active": false },
        { "url": "https://example.com/users?page=2", "label": "2", "page": 2, "active": true },
        { "url": "https://example.com/users?page=3", "label": "3", "page": 3, "active": false },
        { "url": "https://example.com/users?page=3", "label": "Next &raquo;", "page": 3, "active": false }
    ],
    "next_page_url": "https://example.com/users?page=3",
    "path": "https://example.com/users",
    "per_page": 15,
    "prev_page_url": "https://example.com/users?page=1",
    "to": 16,
    "total": 45
}
```

页数较多时，`links`包括前两页、当前页每边三页、最后两页，省略的空白处插入`{ "url": null, "label": "...", "active": false }`项。在分页器上调用`OnEachSide`来调整当前页面每一侧显示的页数：

```go
return web.JSON(users.OnEachSide(1))
```

例如，在第 10 页（共 20 页）的`OnEachSide(1)`中，`links`数组包含`1`、`2`、`...`、`9`、`10`、`11`、`...`、`19`和`20`的条目：

```json
[
    { "url": "https://example.com/users?page=9", "label": "&laquo; Previous", "page": 9, "active": false },
    { "url": "https://example.com/users?page=1", "label": "1", "page": 1, "active": false },
    { "url": "https://example.com/users?page=2", "label": "2", "page": 2, "active": false },
    { "url": null, "label": "...", "active": false },
    { "url": "https://example.com/users?page=9", "label": "9", "page": 9, "active": false },
    { "url": "https://example.com/users?page=10", "label": "10", "page": 10, "active": true },
    { "url": "https://example.com/users?page=11", "label": "11", "page": 11, "active": false },
    { "url": null, "label": "...", "active": false },
    { "url": "https://example.com/users?page=19", "label": "19", "page": 19, "active": false },
    { "url": "https://example.com/users?page=20", "label": "20", "page": 20, "active": false },
    { "url": "https://example.com/users?page=11", "label": "Next &raquo;", "page": 11, "active": false }
]
```

`SimplePaginator`从其 JSON 输出中省略`last_page`、`last_page_url`、`links`和`total`，并添加`current_page_url`。 `CursorPaginator`编码`data`、`path`、`per_page`、`next_cursor`、`next_page_url`、`prev_cursor`和`prev_page_url`。

<a name="rendering-links-in-views"></a>
### 在视图中渲染链接

在[视图](views.md)中，Laravel 包含一个`pagination::links`视图，为您呈现分页器的链接。将分页器作为视图的数据传递，然后包含链接所属的`pagination::links`。它呈现使用 Tailwind CSS 样式的编号链接，两端带有 **Previous**  和 **Next** ，并且当每个项目适合一页时不呈现任何内容：

```go
return web.View("posts.index", posts)
```

```html
<!-- resources/views/posts/index.html -->

{{range .Items}}
    <article>{{.Title}}</article>
{{end}}

{{template "pagination::links" .}}
```

来自[`SimplePaginate`](#paginating-query-results)或[`CursorPaginate`](#cursor-pagination)的分页器不会计算其页数，因此它无法呈现编号的链接。相反，包含`pagination::simple`，它仅呈现**上一个** 和**下一个** ，并适用于各种分页器：

```html
{{template "pagination::simple" .}}
```

Tailwind CSS 仅生成它在您自己的文件中找到的类，因此新应用程序中的`resources/css/app.css`命名这些链接使用的类。如果您的应用程序的样式表没有此行，请添加它，否则链接将呈现无样式：

```css
@source inline("flex items-center justify-between gap-1 rounded-md border border-gray-200 border-gray-300 border-gray-900 bg-gray-900 hover:bg-gray-50 px-3 py-1.5 text-sm text-white text-gray-400 text-gray-700");
```

如果您想自己编写标记，请循环分页器的`.Links`。每个链接都有一个`URL`、一个`Label`、一个`Page`数字和一个标记当前页面的`Active`标志。标签为纯文本，如`« Previous`、`2`、`Next »`，间隙标签为`...`：

```html
<nav>
    {{range .Links}}
        {{if .URL}}
            <a href="{{.URL}}" {{if .Active}}aria-current="page"{{end}}>{{.Label}}</a>
        {{else}}
            <span>{{.Label}}</span>
        {{end}}
    {{end}}
</nav>
```

要重新设置`pagination::links`和`pagination::simple`在应用程序中呈现的链接样式，请使用`vendor:publish`将 Laravel 的分页视图复制到您的应用程序中，然后编辑`resources/views/vendor/pagination/link.html`：

```shell
laravel vendor:publish pagination
```

<a name="rendering-links-with-inertia"></a>
### 使用 Inertia 渲染链接

将分页器作为 prop 传递，如`inertia.Props{"users": users}`，并用 Inertia 的`Link`组件渲染其`links`。 “上一个”和“下一个”标签包含 HTML 实体，因此将标签渲染为 HTML：

```tsx
import { Link } from '@inertiajs/react';

export default function Index({ users }) {
    return (
        <nav>
            {users.links.map((link, index) =>
                link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        className={link.active ? 'font-bold' : ''}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ) : (
                    <span key={index} dangerouslySetInnerHTML={{ __html: link.label }} />
                ),
            )}
        </nav>
    );
}
```

如果您在多个页面上呈现分页链接，请将其提取到可重用组件（例如`<Pagination links={users.links} />`）中，以便您的分页标记和样式保留在一个位置。

<a name="infinite-scroll"></a>
### 无限滚动

随着用户滚动而不断增长的长列表，提要通常比编号的页面读起来更好。当用户接近列表末尾时，Inertia 的`<InfiniteScroll>`组件会加载下一页。传递`inertia.Scroll`一个获取页面的函数：

```go
package posts

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Posts/Index", inertia.Props{
		"posts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Post]().Latest("id").CursorPaginate(ctx, r.Page(15))
		}),
		"authors": inertia.Lazy(model.Query[models.User]().OrderBy("name").Get),
	})
}
```

要加载下一页，组件仅请求`posts`属性。由于 Inertia 仅当响应包含该 prop 时才运行该 prop 的函数，因此滚动请求会运行 posts 查询，同时跳过authors 查询。

`inertia.Scroll(posts)`还需要您已经获取的分页器。因为处理函数会在 Inertia 看到请求所要求的 props 之前运行每个查询，所以每当页面包含其他 props 时更喜欢传递一个函数。

在页面上，将项目包装在`<InfiniteScroll>`中，并将`data`设置为属性名称，并可以选择传递`loading`属性以在获取下一页时呈现指示器：

```tsx
import { InfiniteScroll } from '@inertiajs/react';

export default function Index({ posts }) {
    return (
        <InfiniteScroll data="posts" loading={() => <div>Loading more posts...</div>}>
            {posts.data.map((post) => (
                <article key={post.id}>{post.title}</article>
            ))}
        </InfiniteScroll>
    );
}
```

如果您更喜欢“加载更多”按钮而不是自动滚动，请添加`manual`属性并传递`next`渲染属性接收`loading`，`fetch`和`hasMore`：

```tsx
import { InfiniteScroll } from '@inertiajs/react';

export default function Index({ posts }) {
    return (
        <InfiniteScroll
            data="posts"
            manual
            next={({ loading, fetch, hasMore }) =>
                hasMore ? (
                    <button onClick={fetch} disabled={loading}>
                        {loading ? 'Loading...' : 'Load more'}
                    </button>
                ) : null
            }
        >
            {posts.data.map((post) => (
                <article key={post.id}>{post.title}</article>
            ))}
        </InfiniteScroll>
    );
}
```

对于反向滚动、滚动缓冲区和表布局等其他选项，请查看[Inertia 的无限滚动文档](https://laravel.com/inertia/docs/infinite-scroll)。
