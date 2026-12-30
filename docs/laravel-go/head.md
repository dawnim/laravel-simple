# 页面元数据

- [简介](#introduction)
- [渲染头部](#rendering-the-head)
    - [在视图中](#in-views)
    - [在Inertia页面中](#in-inertia-pages)
- [设置默认值](#setting-defaults)
    - [标题](#titles)
    - [错误页面](#error-pages)
- [路由元数据](#metadata-for-routes)
- [页面的元数据](#metadata-for-a-page)
    - [图层如何组合](#how-layers-combine)
- [Open Graph 与 Twitter](#open-graph-and-twitter)
- [图标、提示和其他标签](#icons-hints-and-other-tags)
- [结构化数据](#structured-data)
- [测试头部](#testing-the-head)

<a name="introduction"></a>
## 简介

当有人在搜索结果中找到您的一篇博客文章或在聊天中分享指向该文章的链接时，他们看到的标题、描述和预览图像来自页面的`<head>`。由于搜索爬网程序和链接预览会在任何 JavaScript 运行之前读取第一个 HTML 响应，因此需要在服务器上呈现这些标签。 `head`包在服务器上为[视图](views.md)和[Inertia](inertia.md)页面构建页面的头部元数据。

您用`head.Head`描述元数据。您的应用程序为每个页面设置默认值，路由可能会添加永不更改的元数据，并且处理函数在返回响应之前合并取决于请求的元数据。例如，此处理函数从其模型的字段设置帖子的标题和描述：

```go
package posts

import (
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: post.Title, Description: post.Summary})

	return web.View("posts.show", post)
}
```

<a name="rendering-the-head"></a>
## 渲染头部

新应用程序已经在 Inertia 的根视图中渲染头部元数据。如果您为自己的视图创建布局，也要在那里渲染头部。

<a name="in-views"></a>
### 在视图中

在布局的`<head>`元素中调用`head`，就在每个页面上相同的标签之后，例如`charset`和`viewport`：

```html
<!-- resources/views/layout.html -->

<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    {{head}}
    {{vite "resources/css/app.css"}}
</head>
```

因为头部与视图一起渲染，所以在处理函数返回之前调用`head.Merge`。在`{{head}}`和[`vite`](templates.md#assets-with-vite)之后加载样式表和脚本。

视图也可以自行指定标题，只需像`{{head "Users"}}`那样把标题传给`head`。Laravel 根据[标题模板](#titles)渲染标题，并覆盖处理函数先前合并的标题。有关如何在布局内设置页面标题，请参阅模板指南中的[布局](templates.md#layouts)。

<a name="in-inertia-pages"></a>
### 在Inertia页面中

Inertia的[根视图](inertia.md#the-root-view)将头部渲染为`{{.Head}}`而不是`head`。 Laravel 还在`head`属性中包含页面的标签，因此当用户在页面之间导航时，Inertia 的客户端会更新文档的头部。新的应用程序通过`resources/js/app.tsx`中的`serverHead`选项启用此功能：

```ts
createInertiaApp({
    serverHead: true,
    // ...
});
```

忽略 Inertia 的客户端`title`回调，因为 Laravel 已经在服务器上应用了您的[标题模板](#titles)。用`head.Merge`设置标题、描述和社交标签，并保留 Inertia 的`<Head>`组件用于服务器不渲染的标签。如果两者都设置了`<title>`，一旦页面填充，客户端就会替换服务器的标题，而爬虫仍然读取服务器的标题。

[部分重新加载](inertia.md#lazy-deferred-and-other-props)，例如`router.reload({ only: ['reviews'] })`，会省略`head`属性，因此页面会在其他属性刷新时保留其现有的头标签。

<a name="setting-defaults"></a>
## 设置默认值

Laravel 开箱即用地将应用程序的名称添加到每个页面标题中，例如`About · Laravel`。大多数应用程序还希望每个页面上都有默认描述、规范链接和社交标签。要设置这些默认值，请将`bootstrap/app.go`中的`Head`选项指定为`head.Config`：

```go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/head"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Head: head.Config{
			Defaults: head.Head{
				Description: "Build something great.",
				Canonical:   head.CurrentURL(),
				Type:        "website",
				SiteName:    "Laravel",
				TwitterCard: "summary_large_image",
			},
		},
	}
}
```

`head.CurrentURL()`为当前URL渲染一个`<link rel="canonical">`标签，不带查询字符串，因此`/posts?utm_source=news`和`/posts`共享一个规范URL。要保留特定的查询参数，例如列表的页码，请为其命名，如`head.CurrentURL("page")`。要完全指向不同的 URL，请使用`head.CanonicalURL("/posts/1")`。

<a name="titles"></a>
### 标题

页面标题通过标题模板呈现，其中`%s`被页面标题替换。默认情况下，模板是`%s · `后跟您的应用程序名称，因此标题为`About`的页面会呈现`About · Laravel`。没有标题的页面单独呈现应用程序的名称，默认设置中设置的`Title`会按书面形式呈现，而无需模板。

要为每个页面或[路由组](#metadata-for-routes)（例如管理区域）自定义模板，请设置`TitleTemplate`。要按书写方式呈现单个页面的标题，请将`"%s"`的模板与标题合并：

```go
Defaults: head.Head{
	TitleTemplate: "%s | Laravel News",
},
```

```go
head.Merge(r, head.Head{Title: "Laravel News: Every update in one place", TitleTemplate: "%s"})
```

<a name="error-pages"></a>
### 错误页面

默认情况下，每个错误页面都使用其状态原因短语作为其标题，例如`Not Found · Laravel`。由于搜索引擎不应索引错误页面，并且`404`页面受益于更清晰的描述，因此为`head.Config`提供`Errors`功能。 Laravel 使用响应的状态调用它，并返回错误页面的元数据：

```go
Head: head.Config{
	Errors: func(status int) head.Head {
		if status == http.StatusNotFound {
			return head.Head{
				Robots:      "noindex, follow",
				Description: "The page you are looking for could not be found.",
			}
		}

		return head.Head{Robots: "noindex, follow"}
	},
},
```

错误页元数据会覆盖路由或处理函数的元数据，适用于[错误视图](errors.md#error-pages)和[Inertia错误页面](inertia.md#error-pages)。如果[`Render`功能](errors.md#rendering-errors)自行构建错误页，请在返回响应前调用`head.ErrorPage(r, status)`，让它获得相同的元数据。除非在错误页元数据中显式设置规范链接（canonical），否则错误页不会输出此链接。

<a name="metadata-for-routes"></a>
## 路由元数据

当页面的元数据永远不会改变时，例如联系页面的标题或整个管理区域的机器人规则，请将`head.Head`直接附加到`routes/web.go`中带有`WithHead`的路由或路由组：

```go
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"

	"app/handlers/dashboard"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.View("/contact", "contact", nil).
		WithHead(head.Head{Title: "Contact Us", Description: "Get in touch."})

	admin := route.Prefix("/admin").WithHead(head.Head{Robots: "noindex, nofollow"})

	admin.Get("/dashboard", dashboard.Show).WithHead(head.Head{Title: "Dashboard"})
}
```

当嵌套组或路由设置相同标签时，Laravel 使用最具体的值：路由的元数据覆盖其组的元数据，内部组的元数据覆盖外部组的元数据。

<a name="metadata-for-a-page"></a>
## 页面的元数据

大多数元数据取决于当前请求，例如特定帖子的标题和图像。在响应呈现之前，在处理函数或中间件中调用`head.Merge`，传递`r`。您的处理函数调用的函数也可以通过传递从处理函数接收到的`ctx`来合并元数据。您可以在请求期间多次调用`head.Merge`，稍后的调用会覆盖之前的调用。

例如，此处理函数从其`image_url`和`image_alt`列设置帖子的Open Graph图像，并对搜索引擎隐藏未发布的草稿：

```go
package posts

import (
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{
		Title: post.Title,
		Type:  "article",
		Images: []head.Image{
			{URL: post.ImageURL, Alt: post.ImageAlt, Width: 1200, Height: 630},
		},
	})

	if post.PublishedAt == nil {
		head.Merge(r, head.Head{Robots: "noindex, nofollow"})
	}

	return web.View("posts.show", post)
}
```

如果多个处理函数描述同一个模型，您可以为模型提供一个方法，该方法返回模型字段旁边的`head.Head`，并将方法的结果传递给处理函数中的`head.Merge`：

```go
func (p Post) Head() head.Head {
	return head.Head{Title: p.Title, Description: p.Summary}
}
```

```go
head.Merge(r, post.Head())
```

<a name="how-layers-combine"></a>
### 图层如何组合

Laravel 合并来自六层的元数据，从最低优先级到最高优先级：

1. 您的应用程序的名称，用作后备标题。
2. `head.Config`默认，`bootstrap/app.go`设置。
3. 附加到路由组的元数据，然后是直接附加到路由的元数据。
4. 在请求期间按呼叫顺序进行的每个`head.Merge`呼叫。
5. 视图的标题传递给`head`，如`{{head "Users"}}`。
6. 在错误页面上，状态的原因短语作为标题，后面是来自`Errors`函数的元数据。

对于每个字段，例如`Title`或`Description`，设置该字段的最高层优先，而较低层保留其其他字段。因此，当处理函数仅设置标题时，路由的描述将保持不变。 `Meta`、`Links`、`ThemeColors`、`Icons`、`Preconnect`、`Preloads`和`Feeds`跨层组合，更高层替换匹配条目，例如相同的`Meta`名称、相同的`ThemeColor`媒体查询或具有相同`Rel`和`Hreflang`的链接。页面的`Images`会替换较低层的页面，因此帖子的照片不会与您网站的默认社交图像一起呈现。

<a name="open-graph-and-twitter"></a>
## Open Graph 与 Twitter

当有人在社交媒体或聊天应用程序中共享链接时，链接预览会读取页面的Open Graph和 Twitter 卡标签。用[之前设置的默认值](#setting-defaults)，在`/posts/1`处理函数中调用`head.Merge`：

```go
head.Merge(r, head.Head{
	Title:       "Introducing head metadata",
	Description: "Titles and social tags for every page.",
	Images:      []head.Image{{URL: "/images/social.jpg", Alt: "Introducing head metadata"}},
})
```

在文档的`<head>`中产生以下标签：

```html
<title>Introducing head metadata · Laravel</title>
<meta name="description" content="Titles and social tags for every page.">
<link rel="canonical" href="https://example.com/posts/1">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Laravel">
<meta property="og:title" content="Introducing head metadata · Laravel">
<meta property="og:description" content="Titles and social tags for every page.">
<meta property="og:image" content="https://example.com/images/social.jpg">
<meta property="og:image:alt" content="Introducing head metadata">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="Introducing head metadata · Laravel">
<meta name="twitter:description" content="Titles and social tags for every page.">
<meta name="twitter:image" content="https://example.com/images/social.jpg">
<meta name="twitter:image:alt" content="Introducing head metadata">
```

只要页面设置了 `Type` 等 Open Graph 字段，`og:title` 和 `og:description` 就会默认使用页面标题和描述。设置 `TwitterCard` 后，Twitter 标签默认沿用 Open Graph 的值。需要单独指定分享内容时，可在 `Meta` 中覆盖默认值。Twitter 标签也会沿用覆盖后的 `og:title`、`og:description` 或 `og:image`。

```go
head.Merge(r, head.Head{Meta: map[string]string{"og:title": "Read this first"}})
```

相对图像路径（例如`/images/social.jpg`）会扩展为绝对 URL，因为社交爬虫需要完整 URL。

<a name="icons-hints-and-other-tags"></a>
## 图标、提示和其他标签

浏览器还读取`<head>`来获取网站图标、主题颜色、资源预加载以及 RSS 或 Atom 提要。大多数应用程序在`bootstrap/app.go`内的`Head.Defaults`中设置一次：

```go
Head: head.Config{
	Defaults: head.Head{
		ThemeColors: []head.ThemeColor{
			{Color: "#ffffff"},
			{Color: "#111827", Media: head.Dark},
		},
		Icons: []head.Icon{
			{Href: "/favicon.svg", Type: "image/svg+xml"},
			head.AppleTouchIcon("/apple-touch-icon.png", "180x180"),
		},
		Manifest:   "/site.webmanifest",
		Preconnect: []string{"https://fonts.bunny.net"},
		Preloads: []head.Preload{
			{Href: "/fonts/inter.woff2", As: "font", Type: "font/woff2"},
		},
		Feeds: []head.Feed{
			head.Atom("/feed.atom", "Laravel Atom"),
		},
	},
},
```

对于`Preloads`和`As: "font"`，Laravel 会自动添加`crossorigin`属性，除非你明确设置`CrossOrigin`，因为浏览器总是在 CORS 模式下获取预加载的字体。对于 RSS 源，请使用`head.RSS`代替`head.Atom`。

对于任何没有专用字段的`<meta>`标签，例如文章作者，请按名称将标签添加到`Meta`。打开Graph名称，如`og:locale`、`article:author`，用`property`属性渲染，其他名称用`name`属性渲染：

```go
head.Merge(r, head.Head{Meta: map[string]string{
	"article:author": post.Author,
	"twitter:site":   "@laravelphp",
}})
```

对于任何其他`<link>`标签，例如指向其他语言页面的链接或 OpenSearch 描述，请将条目添加到`Links`：

```go
head.Merge(r, head.Head{Links: []head.Link{
	{Rel: "alternate", Href: "/fr/posts", Hreflang: "fr"},
	{Rel: "search", Href: "/opensearch.xml", Type: "application/opensearchdescription+xml", Title: "Search"},
}})
```

在分页页面上，将分页器传递给`head.Paginated`。它将分页器的页面参数（例如`page`或`cursor`）保留在规范URL中，并在存在相邻页面时添加`<link rel="prev">`和`<link rel="next">`标签：

```go
package posts

import (
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("published_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Paginated(posts))

	return web.View("posts.index", posts)
}
```

<a name="structured-data"></a>
## 结构化数据

搜索引擎读取 JSON-LD 结构化数据以显示丰富的结果，例如搜索列表旁边的产品价格和库存状态。将数据添加到页面的`Schemas`，每个模式呈现为`<script type="application/ld+json">`标签。 `head/jsonld`套餐包含`Article`、`BlogPosting`、`Product`、`Offer`、`Brand`、`Breadcrumbs`、`FAQ`、`Organization`、`Person`、`WebPage`、`WebSite`模型：

```go
package products

import (
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{
		Title: product.Name,
		Schemas: []head.Schema{
			jsonld.Product{
				Name: product.Name,
				Offers: &jsonld.Offer{
					Price:        product.Price,
					Currency:     "USD",
					Availability: jsonld.InStock,
				},
			},
			jsonld.Breadcrumbs{
				{Name: "Home", URL: "https://example.com"},
				{Name: "Shop", URL: "https://example.com/shop"},
			},
		},
	})

	return web.View("products.show", product)
}
```

与其他字段不同，图层的模式会添加到较低层的模式中，因此您可以在[默认值](#setting-defaults)中使用`jsonld.WebSite`来描述您的站点，而每个页面都会添加自己的页面。

对于任何其他 schema.org 类型，请使用`jsonld.Thing`和`@type`下的类型，例如`jsonld.Thing{"@type": "Recipe", "name": "Pancakes"}`。如果您在应用程序中重用自定义模式类型，请为您自己的结构提供`SchemaType`方法：

```go
type JobPosting struct {
	Title    string `json:"title"`
	Location string `json:"jobLocation,omitzero"`
}

func (JobPosting) SchemaType() string { return "JobPosting" }
```

与`Location`一样，用`omitzero`省略空字段，而不是发送空字符串或`nil`。包含空值的模式会导致页面失败并显示`500`，并且在[调试模式](errors.md#debug-mode)中错误页面会命名空值的路径。

<a name="testing-the-head"></a>
## 测试头部

在您的[HTTP 测试](testing.md)中，头部断言检查 HTML 响应的`<head>`或 Inertia 页面的`head`属性，因此相同的断言适用于视图和 Inertia 页面：

```go
package feature_test

import (
	"testing"

	"app/tests"
)

func TestPostPagesHaveSocialTags(t *testing.T) {
	client := tests.New(t)

	client.Get("/posts/1").AssertOK().
		AssertTitle("Hello World · Laravel").
		AssertMeta("og:title", "Hello World · Laravel").
		AssertLink("canonical", "http://example.com/posts/1").
		AssertMetaMissing("robots")
}
```

| 断言 | 它检查什么 |
| --- | --- |
| `AssertTitle(text)` | 头部包含一个带有给定文本的`<title>`。 |
| `AssertMeta(name, content)` | 具有给定`name`或`property`的`<meta>`标签具有预期内容。 |
| `AssertMetaMissing(name)` | 头部没有带有给定`name`或`property`的`<meta>`标签，例如`robots`。 |
| `AssertLink(rel, href)` | `<link>`标签具有给定的`rel`和URL。 |
| `AssertLinkMissing(rel)` | 头部没有给定`rel`的`<link>`标签，例如错误页面上的`canonical`。 |
| `AssertSchema(type)` | 一个 JSON-LD 模式具有给定的`@type`，例如`Product`。 |

要验证[部分重新加载](inertia.md#testing-partial-reloads)是否遗漏了`head`属性，请重新加载页面并断言`AssertPropMissing("head")`：

```go
func TestReviewsReloadWithoutTheHead(t *testing.T) {
	client := tests.New(t)

	client.Get("/products/1").ReloadOnly("reviews").AssertPropMissing("head")
}
```
