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

随着应用程序的增长，在单个响应中返回整个数据库表很快就变得不切实际。 Laravel 的分页器直接与[查询生成器](queries.md)和[模型](models.md)集成，无需额外设置。它从请求的`page`查询参数中读取当前页面，仅获取该页面的行，并构建到周围页面的链接。您可以直接从 API 处理函数返回分页器，将其传递到Inertia页面，或在视图内呈现其链接。

<a name="basic-usage"></a>
## 基本用法

<a name="paginating-query-results"></a>
### 对查询结果进行分页

要对查询进行分页，请调用`paginate`并输入您想要每页的项目数。 Laravel 根据请求的`page`查询参数计算限制和偏移量。始终包含显式的`order_by`子句，以便行在跨请求时保持在一致的页面上。例如，此处理函数以 JSON 形式返回每页 15 个订阅者：

```rust
use laravel::db;
use laravel::pagination::Paginator;
use laravel::prelude::*;
use serde::Serialize;

#[derive(db::FromRow, Serialize)]
pub struct Subscriber {
    id: i64,
    email: String,
}

pub async fn index() -> laravel::Result<Json<Paginator<Subscriber>>> {
    let subscribers = db::table("subscribers")
        .order_by("email")
        .paginate::<Subscriber>(15)
        .await?;

    Ok(Json(subscribers))
}
```

除了以 JSON 形式返回`Paginator`或将其传递给视图之外，您还可以直接在Rust中检查分页器来访问当前页面的记录、总计和导航 URL（查看[分页器方法](#paginator-methods)查看完整列表）：

```rust
let subscribers = db::table("subscribers").order_by("email").paginate::<Subscriber>(15).await?;

for subscriber in subscribers.items() {
    println!("{}", subscriber.email);
}

let page = subscribers.current_page();
let total = subscribers.total();
let next_url = subscribers.next_page_url();
```

因为`paginate`计算总页数，所以它执行第二个查询来计算所有匹配的行。如果您的用户界面只需要“上一个”和“下一个”链接，请使用`simple_paginate`代替。它会跳过对大表的计数查询并返回`SimplePaginator`：

```rust
let subscribers = db::table("subscribers")
    .order_by("id")
    .simple_paginate::<Subscriber>(15)
    .await?;
```

<a name="paginating-models"></a>
### 分页模型

您还可以直接对模型查询进行分页而不指定行类型，因为查询已经输入到模型中：

```rust
use laravel::model::model;
use laravel::pagination::Paginator;
use laravel::prelude::*;
use laravel::time::Timestamp;

#[model]
pub struct Post {
    pub id: i64,
    pub title: String,
    pub published: bool,
    pub created_at: Timestamp,
}

pub async fn index() -> laravel::Result<Json<Paginator<Post>>> {
    let posts = Post::query()
        .filter(Post::published.eq(true))
        .order_by(Post::created_at.desc())
        .paginate(15)
        .await?;

    Ok(Json(posts))
}
```

分页模型查询会立即加载传递给[`with`](model-relationships.md)的任何关系，例如`get`。如果您想在返回分页器之前转换每个模型，例如转换为较小的响应结构，请调用`map`：

```rust
#[derive(Serialize)]
pub struct PostSummary {
    id: i64,
    title: String,
}

let posts = Post::query()
    .order_by(Post::id.desc())
    .paginate(15)
    .await?
    .map(|post| PostSummary { id: post.id, title: post.title });
```

<a name="cursor-pagination"></a>
### 游标分页

基于偏移量的分页（`paginate`和`simple_paginate`）会跳过带有 SQL `OFFSET`子句的行。在深层页面上，数据库仍然必须扫描并丢弃每个跳过的行，如果在用户分页结果时插入新记录，则行会向下移动，并且可能会在相邻页面中出现两次。

`cursor_paginate`通过将最后一行的有序列值编码为不透明的`cursor`查询参数来避免这两个问题，以便下一个请求直接在该行之后恢复。它返回一个`CursorPaginator`：

```rust
let posts = Post::query()
    .order_by(Post::created_at.desc())
    .order_by(Post::id.desc())
    .cursor_paginate(15)
    .await?;
```

例如，在第 500 页，`paginate`强制数据库扫描并丢弃 7,485 行：

```sql
SELECT * FROM posts ORDER BY created_at DESC, id DESC LIMIT 15 OFFSET 7485
```

相比之下，`cursor_paginate`利用有序列上的索引直接查询上一页游标之后的行。它获取额外的一行来确定另一页是否存在：

```sql
SELECT * FROM posts
WHERE created_at < ? OR (created_at = ? AND id < ?)
ORDER BY created_at DESC, id DESC
LIMIT 16
```

我们建议对提要、无限滚动和大型表格使用游标分页。由于游标分页仅提供上一个和下一个链接，因此当您的 UI 需要编号的页面链接时，请使用`paginate`。

按唯一标识每一行的列组合进行排序，例如时间戳后跟主键。没有`order_by`的模型查询默认按主键排序。有序列必须不可为空，并且`db::table`查询必须选择它们，以便分页器可以从最后一行构造游标。

<a name="paginator-methods"></a>
### 分页器方法

每个分页器（`Paginator`、`SimplePaginator`和`CursorPaginator`）都提供以下方法：

| 方法 | 描述 |
| --- | --- |
| `items()`, `into_items()` | 返回当前页面上项目的切片（`&[T]`）或拥有的`Vec<T>`个。 |
| `per_page()` | 返回每页的项目数。 |
| `has_more_pages()` | 返回当前页面之后是否有其他页面。 |
| `previous_page_url()`, `next_page_url()` | 返回上一页或下一页的 URL，或两端的`None`。 |
| `map(f)` | 使用闭包`f`转换当前页面上的每个项目。 |
| `with_query_string()`, `appends(query)`, `with_path(path)` | 自定义生成的分页 URL。 |

基于偏移量的分页器（`Paginator`和`SimplePaginator`）还提供：

| 方法 | 描述 |
| --- | --- |
| `current_page()` | 返回当前从 1 开始的页码。 |
| `url(page)` | 生成给定页码的 URL。 |

`Paginator`（由`paginate`返回）根据总行数添加方法：

| 方法 | 描述 |
| --- | --- |
| `total()` | 返回所有页面中匹配行的总数。 |
| `last_page()` | 返回最后一页的页码。 |
| `on_each_side(count)` | `links`设置当前页面每一侧出现多少个页面链接。 |

`CursorPaginator`（由`cursor_paginate`返回）添加游标助手：

| 方法 | 描述 |
| --- | --- |
| `previous_cursor()`, `next_cursor()` | 返回上一页或下一页的编码游标，或两端的`None`。 |
| `on_first_page()` | 返回当前页是否为第一页。 |

<a name="customizing-pagination-urls"></a>
### 自定义分页 URL

默认情况下，分页URL继承当前请求路径，只附加`page`参数，如`https://example.com/users?page=2`。其他查询参数被省略，因此导航到第 2 页会删除活动搜索或排序过滤器。调用`with_query_string`保存整个查询字符串：

```rust
let users = User::query().order_by(User::name).paginate(15).await?.with_query_string();
```

要仅保留特定参数，请将它们传递给`appends`。它接受键值对，例如`[("view", "grid")]`或可序列化的结构，例如查询过滤器，省略`None`字段。使用 [`#[laravel::query]`](requests.md#query-string-input) 可确保忽略无效的书签参数，例如`?sort=bogus`，而不是使页面失败：

```rust
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

#[laravel::query]
#[derive(Serialize)]
pub struct Filters {
    #[validate(max_length(100))]
    search: Option<String>,
    #[validate(one_of("name", "newest"))]
    sort: Option<String>,
}

pub async fn index(Query(filters): Query<Filters>) -> laravel::Result<Page> {
    let users = User::query()
        .filter(filters.search.as_ref().map(|term| User::name.contains(term)))
        .order_by(User::name)
        .paginate(15)
        .await?
        .appends(&filters);

    Ok(inertia::render("Users/Index", props! { users }))
}
```

要从其他路径构建页面 URL，例如`https://example.com/admin/users?page=2`，请调用`with_path`：

```rust
let users = User::query().order_by(User::name).paginate(15).await?.with_path("/admin/users");
```

<a name="multiple-paginators-per-page"></a>
### 每页多个分页器

在同一页面上呈现多个分页列表时，为每个列表分配一个不同的查询参数，使用`page_name`或`cursor_name`进行游标分页，并调用`with_query_string`，以便对一个列表进行分页保留另一个列表的位置：

```rust
let users = User::query()
    .order_by(User::name)
    .paginate(15)
    .page_name("users")
    .await?
    .with_query_string();

let posts = Post::query()
    .order_by(Post::id.desc())
    .paginate(15)
    .page_name("posts")
    .await?
    .with_query_string();
```

<a name="fetching-a-specific-page"></a>
### 获取特定页面

默认情况下，分页器从请求的查询字符串中读取页码或游标。当页面来自其他地方时，例如 JSON 请求正文，请使用`page`（或游标分页的`cursor`）显式传递它。两者都接受`Option`，当给定`None`时回退到请求查询字符串：

```rust
use laravel::pagination::Paginator;
use laravel::prelude::*;

#[laravel::input]
pub struct Search {
    page: Option<u64>,
}

pub async fn search(Json(search): Json<Search>) -> laravel::Result<Json<Paginator<User>>> {
    let users = User::query().order_by(User::id).paginate(15).page(search.page).await?;

    Ok(Json(users))
}
```

<a name="manually-creating-a-paginator"></a>
### 手动创建分页器

有时，项目来自查询生成器之外的源，例如原始 SQL 或外部 API。自己获取一页的项目，然后根据该页的项目、总计数、页面大小和当前页面构造一个`Paginator`。 `pagination::current_page`从请求查询字符串中读取当前页码：

```rust
use laravel::db;
use laravel::pagination::{self, Paginator};
use laravel::prelude::*;

pub async fn index() -> laravel::Result<Json<Paginator<Subscriber>>> {
    let page = pagination::current_page();

    let offset = (page - 1) * 15;

    let subscribers = db::query!(
        "SELECT id, email FROM subscribers ORDER BY id LIMIT 15 OFFSET {offset}"
    )
        .select_as::<Subscriber>()
        .await?;

    let total = db::query!("SELECT COUNT(*) FROM subscribers")
        .scalar::<i64>()
        .await?
        .unwrap_or(0);

    Ok(Json(Paginator::new(subscribers, total as u64, 15, page)))
}
```

<a name="displaying-pagination-results"></a>
## 显示分页结果

<a name="converting-results-to-json"></a>
### 将结果转换为 JSON

分页器实现`Serialize`，将`data`下的项目与分页元数据和 URL 一起编码。直接用`Json`返回一个分页器； `paginate(15)`第2页连载如下：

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
    "to": 30,
    "total": 45
}
```

页数较多时，`links`包括前两页、当前页每边三页、最后两页，省略的空白处插入`{ "url": null, "label": "...", "active": false }`项。在分页器上调用`on_each_side`来调整当前页面每一侧显示的页数：

```rust
let users = User::query()
    .order_by(User::name)
    .paginate(15)
    .await?
    .on_each_side(1);
```

例如，在包含`on_each_side(1)`的 20 页中的第 10 页，`links`数组生成`1`、`2`、`...`、`9`、`10`、`11`、`...`、`19`和`20`的条目：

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

`SimplePaginator`从其 JSON 输出中省略`last_page`、`last_page_url`、`links`和`total`。 `CursorPaginator`连载`data`、`path`、`per_page`、`next_cursor`、`next_page_url`、`prev_cursor`、`prev_page_url`。

<a name="rendering-links-in-views"></a>
### 在视图中渲染链接

在[视图](views.md)中，传递模板数据中的分页器，例如`data! { users }`，然后循环其`links`数组。使用`safe`过滤器标记每个标签，以便“上一个”和“下一个”中的 HTML 实体正确呈现：

```html
<nav>
    {% for link in users.links %}
        {% if link.url %}
            <a
                href="{{ link.url }}"
                {% if link.active %}aria-current="page"{% endif %}
            >{{ link.label | safe }}</a>
        {% else %}
            <span>{{ link.label | safe }}</span>
        {% endif %}
    {% endfor %}
</nav>
```

当多个视图渲染分页链接时，可以将此标记提取到[模板宏](templates.md#components-with-macros)中：

```html
<!-- resources/views/components/pagination.html -->

{% macro pagination(paginator) %}
    <nav>
        {% for link in paginator.links %}
            {% if link.url %}
                <a
                    href="{{ link.url }}"
                    {% if link.active %}aria-current="page"{% endif %}
                >{{ link.label | safe }}</a>
            {% else %}
                <span>{{ link.label | safe }}</span>
            {% endif %}
        {% endfor %}
    </nav>
{% endmacro %}
```

然后从任何视图导入并调用宏：

```html
{% from "components.pagination" import pagination %}

{{ pagination(users) }}
```

<a name="rendering-links-with-inertia"></a>
### 使用 Inertia 渲染链接

将分页器作为 prop 传递，如`props! { users }`，并用Inertia的`Link`组件渲染其`links`。 “上一个”和“下一个”标签包含 HTML 实体，因此将标签渲染为 HTML：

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

随着用户滚动而不断增长的长列表，提要通常比编号的页面读起来更好。当用户接近列表末尾时，Inertia的`<InfiniteScroll>`组件加载下一页。通过`inertia::scroll_with`传递分页器，它接受一个获取页面的回调：

```rust
use laravel::inertia::{self, Page, props};

pub async fn index() -> Page {
    inertia::render("Posts/Index", props! {
        posts => inertia::scroll_with(async || {
            Post::query().order_by(Post::id.desc()).cursor_paginate(15).await
        }),
        authors => inertia::lazy(async || User::query().order_by(User::name).get().await),
    })
}
```

要加载下一页，组件仅请求`posts`属性。因为Inertia仅评估请求的 props 的 prop 闭包，所以滚动请求执行 posts 查询，同时跳过authors 查询。

`inertia::scroll(posts)`包装一个已经获取的分页器。因为急切评估的 props 在Inertia检查请求的 props 之前运行，所以只要页面包含其他 props，就优先选择`scroll_with`。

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

对于反向滚动、滚动缓冲区和表布局等其他选项，请查看[Inertia 的无限滚动文档](https://inertiajs.com/docs/v3/data-props/infinite-scroll)。
