# Inertia

- [简介](#introduction)
- [Inertia中间件](#the-inertia-middleware)
- [根视图](#the-root-view)
    - [使用另一个根视图](#using-another-root-view)
- [渲染页面](#rendering-pages)
    - [属性](#props)
    - [延迟加载属性](#deferred-props)
    - [可见时加载](#load-when-visible)
    - [惰性属性及其他属性](#lazy-deferred-and-other-props)
- [共享数据](#shared-data)
- [链接和预取](#links-and-prefetching)
    - [预取](#prefetching)
- [表单](#forms)
    - [验证错误](#validation-errors)
    - [一次性会话数据](#flash-data)
    - [重定向](#redirects)
- [轮询](#polling)
- [实时属性](#live-props)
    - [设置客户端](#set-up-the-client)
    - [在一个频道上监听](#listen-on-one-channel)
    - [限制刷新频率](#throttle-refreshes)
    - [广播新值](#broadcast-new-values)
- [错误页面](#error-pages)
    - [将错误呈现为页面](#rendering-an-error-as-a-page)
    - [页面过期](#expired-pages)
- [历史加密](#history-encryption)
- [静态资源版本管理](#asset-versioning)
- [服务端渲染](#server-side-rendering)
- [使用 DevTools 检查请求](#inspecting-requests-with-devtools)
- [测试页面](#testing-pages)
    - [范围断言](#scoping-assertions)
    - [测试部分重新加载](#testing-partial-reloads)

<a name="introduction"></a>
## 简介

构建单页应用通常需要维护两部分：服务端提供 JSON API，前端负责路由和数据获取。[Inertia](https://inertiajs.com)让你可以省去这层 API。像编写服务端渲染的[视图](views.md)一样定义路由和处理函数，再由每个处理函数渲染 React、Vue 或 Svelte 页面组件，并传入组件所需的属性。

例如，`handlers/posts/posts.go`中的处理函数加载帖子并将其传递给`Posts/Show`组件：

```go
package posts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{"post": post})
}
```

你的`resources/js/pages/Posts/Show.tsx`中的 React 组件直接接收`post`作为 prop：

```tsx
type Post = {
    id: number;
    title: string;
    body: string;
};

export default function Show({ post }: { post: Post }) {
    return (
        <article>
            <h1>{post.title}</h1>
            <p>{post.body}</p>
        </article>
    );
}
```

Laravel 中内置了Inertia支持，位于`inertia`包中。 [新应用](installation.md)设置好React、TypeScript、Tailwind和[Vite](vite.md)，并为您添加Inertia中间件，这样您就可以立即开始[渲染页面](#rendering-pages)了。

> [!NOTE]
> 本指南介绍了 Inertia 如何与 Laravel 集成及其最常见的功能。有关持久布局、手动访问、滚动管理和 Vue 或 Svelte 适配器等客户端功能的完整详细信息，请查看[Inertia文档](https://inertiajs.com/docs/v3)。

<a name="the-inertia-middleware"></a>
## Inertia中间件

您可以使用`inertia.Middleware`字段配置Inertia，新应用程序将其附加到`bootstrap/app.go`中的`web`[中间件组](middleware.md)，在[身份认证](authentication.md)中间件之后。每个字段都是可选的，因此您只需设置您需要的内容。默认情况下，新应用程序与每个页面共享应用程序的名称和会话的`status`值，并使用`Error`页面组件渲染错误：

```go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/resources"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Views: resources.Views,
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
```

`inertia.Middleware`其他字段自定义[根视图](#using-another-root-view)、[资源版本](#asset-versioning)，每页开启[历史加密](#history-encryption)。 `AllErrors`发送字段的[每条验证消息](#validation-errors)而不仅仅是第一个字段。如果您的`createInertiaApp`调用将页面装载到除`app`之外的元素中，请将`RootID`设置为相同的`id`。

Inertia仅适用于运行`inertia.Middleware`的路由。在`web`组之外的路由上调用`inertia.Render`，例如`routes/api.go`中的路由，将返回服务器错误。

<a name="the-root-view"></a>
## 根视图

用户第一次访问您的应用程序时会收到一个称为根视图的完整 HTML 文档，该文档会引导您的前端并安装页面。后续访问仅获取下一页的 JSON 数据。默认情况下，根视图为`resources/views/app.html`：

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8">
        {{viteReactRefresh}}
        {{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}
        {{.Head}}
    </head>
    <body>
        {{.Body}}
    </body>
</html>
```

根视图的数据是`inertia.Root`，它包含以下字段：

| 在根视图中 | 它呈现什么 |
| --- | --- |
| `{{.Body}}` | Inertia 安装页面的根元素。 |
| `{{.Head}}` | 页面的[页面元数据](head.md#in-inertia-pages)，后面是[服务器端渲染](#server-side-rendering)返回的任何其他头标签。 |
| `{{.Component}}` | 页面组件的名称，如`Users/Show`。 |
| `{{.Props}}`, `{{.URL}}`, `{{.Version}}` | 页面的 props、URL 和[资源版本](#asset-versioning)。 |
| `{{.Data}}` | 你的handler传递的数据是`inertia.ViewData`，如下图。 |

根视图是一个标准的[视图](views.md)，因此它可以调用[Laravel 的帮手](templates.md#laravels-helpers)中的任何一个，例如`vite`，并且它可以使用布局。有时，根视图需要一个页面组件不需要的值，例如用于深色主题的`<html>`元素上的类。要仅将数据传递到根视图以获得单个响应而不将其作为 Inertia 属性发送，请在渲染之前调用`inertia.ViewData`：

```go
func Dashboard(r *web.Request) *web.Response {
	inertia.ViewData(r, "theme", "dark")

	return inertia.Render("Dashboard")
}
```

根视图从`.Data`开始读取值，如`<html lang="en" class="{{.Data.theme}}">`。Inertia访问以 JSON 形式接收页面，而没有根视图，因此只有完整页面加载才使用`.Data`。

在[调试模式](errors.md#debug-mode)之外，Laravel 在启动时会读取您的 Vite 版本，因此请在重建前端资源后重新启动您的应用程序。

<a name="using-another-root-view"></a>
### 使用另一个根视图

要将不同的模板渲染为根视图，请将`inertia.Middleware`的`RootView`字段设置为视图的名称：

```go
m.Web.Append(inertia.Middleware{
	RootView:  "layouts.inertia",
	Share:     share,
	ErrorPage: "Error",
})
```

<a name="rendering-pages"></a>
## 渲染页面

要从处理函数渲染 Inertia 页面，请返回`inertia.Render`以及页面组件的名称及其属性：

```go
package users

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Show", inertia.Props{"user": user})
}
```

页面组件位于`resources/js/pages`中，因此`Users/Show`渲染`resources/js/pages/Users/Show.tsx`。

如果页面不需要除[共享数据](#shared-data)之外的任何 props，则可以省略 props 参数：

```go
return inertia.Render("Dashboard")
```

对于要在编译时对其 props 进行类型检查的页面，定义一个带有`json`标签和`Component() string`方法的结构体（满足`inertia.Page`），然后返回`inertia.RenderPage`。结构体字段可以保存普通值或`*inertia.Prop`包装器，例如[`inertia.Defer`](#deferred-props)、[`inertia.Lazy`](#lazy-deferred-and-other-props)或[`inertia.Optional`](#load-when-visible)：

```go
type ShowUserPage struct {
	User     models.User   `json:"user"`
	CanEdit  bool          `json:"canEdit"`
	Posts    *inertia.Prop `json:"posts"`
	Activity *inertia.Prop `json:"activity"`
}

func (ShowUserPage) Component() string { return "Users/Show" }

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	posts := model.Query[models.Post]().
		WhereEq("user_id", user.ID).
		Latest()

	activity := model.Query[models.Activity]().
		WhereEq("user_id", user.ID).
		Latest()

	return inertia.RenderPage(ShowUserPage{
		User:     user,
		CanEdit:  true,
		Posts:    inertia.Defer(posts.Get),
		Activity: inertia.Lazy(activity.Get),
	})
}
```

如果页面根本不需要处理函数逻辑，请直接在`routes/web.go`和[`route.Inertia`](routing.md#view-and-inertia-routes)中注册它，并为其提供 URI 和组件名称：

```go
route.Inertia("/about", "About")
```

<a name="props"></a>
### 属性

`inertia.Props`是从每个 prop 的名称到其值的映射，值可以是编码为 JSON 的任何内容，例如模型。要设置嵌套 prop，请用点写出它的键，这样`"auth.permissions"`就变成`auth`内的`permissions`：

```go
return inertia.Render("Users/Show", inertia.Props{
	"user":             user,
	"canEdit":          true,
	"auth.permissions": []string{"users.edit"},
})
```

键保留您编写的确切大小写，并且它们是您的组件读取的名称，因此 name props 按照您的前端期望的方式，通常是驼峰命名法。

要仅有时包含属性，请在渲染之前将其添加到映射中的`if`中：

```go
props := inertia.Props{"user": user}
if user.EmailVerifiedAt == nil {
	props["verificationNotice"] = "Please verify your email address."
}

return inertia.Render("Users/Show", props)
```

您未添加的 prop 会被完全省略，而不是作为`null`发送，这与页面接收为`null`的 nil 指针不同。

每个属性都会发送到浏览器，并且对检查页面的任何人都可见。仅发送页面需要的内容，并使用`json:"-"`将结构体的私有字段保留在其 JSON 之外，就像新应用程序中的`User`模型对其密码和记住令牌所做的那样。

JavaScript 只能精确表示不超过`9007199254740991`的整数。更大的整数（例如来自其他系统的 64 位 ID）到了浏览器中可能丢失精度，导致用它构造的链接指向错误记录。如果页面属性含有这类整数，请在`inertia.Middleware`上设置`PreserveBigIntegers: true`，或在单个页面的处理函数中调用`inertia.PreserveBigIntegers(r)`。如果已全局启用`PreserveBigIntegers`，可以用`inertia.PreserveBigIntegers(r, false)`为特定页面关闭它。启用时，Inertia 客户端将以[`BigInt`](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/BigInt)接收这些整数；相应的组件属性应声明为`bigint`。

<a name="deferred-props"></a>
### 延迟加载属性

当页面包含不应延迟初始页面渲染的昂贵数据（例如用户的帖子或仪表板分析）时，请将其包装在`inertia.Defer`中。 Inertia 忽略了第一个响应中的 prop，并在页面安装后立即在后台请求中自动获取它：

```go
package users

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	posts := model.Query[models.Post]().WhereEq("user_id", user.ID).Latest()

	return inertia.Render("Users/Show", inertia.Props{
		"user":  user,
		"posts": inertia.Defer(posts.Get),
	})
}
```

prop 函数接受`context.Context`并返回一个值和一个错误，因此您可以按原样传递查询的`Get`方法。对于其他工作，传递一个函数文字，如`inertia.Defer(func(ctx context.Context) (int, error) { ... })`中。 Laravel 在处理函数返回后、页面呈现时运行 prop 函数，并向它们传递请求的上下文。

在前端，将延迟内容包装在 Inertia 的`<Deferred>`组件中，并传递一个`fallback`元素以在属性加载时显示：

```tsx
import { Deferred } from '@inertiajs/react';

type User = { id: number; name: string };
type Post = { id: number; title: string };

export default function Show({ user, posts }: { user: User; posts?: Post[] }) {
    return (
        <div>
            <h1>{user.name}</h1>

            <Deferred data="posts" fallback={<div>Loading posts...</div>}>
                <ul>
                    {posts?.map((post) => (
                        <li key={post.id}>{post.title}</li>
                    ))}
                </ul>
            </Deferred>
        </div>
    );
}
```

默认情况下，页面上的所有延迟属性都会在单个后续请求中一起获取。要在单独的并行请求中获取较慢的 props，请将组名称作为第二个参数传递给`inertia.Defer`。如果 prop 函数返回错误，页面将失败，就像您的处理函数已将错误传递给`web.Fail`一样。您可以链接`.Rescue()`，以便报告并忽略失败的属性，并且请求中的其他属性仍然加载：

```go
"posts": inertia.Defer(posts.Get, "posts").Rescue(),
```

<a name="load-when-visible"></a>
### 可见时加载

有时，不需要加载页面下方的部分，例如评论或相关项目，除非用户实际滚动到它。将服务器上的`inertia.Optional`与前端的 Inertia 的`<WhenVisible>`组件配对：

```go
func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r)
	if err != nil {
		return web.Fail(err)
	}

	comments := model.Query[models.Comment]().WhereEq("post_id", post.ID)

	return inertia.Render("Posts/Show", inertia.Props{
		"post":     post,
		"comments": inertia.Optional(comments.Get),
	})
}
```

在前端，`<WhenVisible>`用`IntersectionObserver`监视元素，并在进入视口后部分重新加载请求`comments`属性：

```tsx
import { WhenVisible } from '@inertiajs/react';

export default function Show({ post, comments }: { post: Post; comments?: Comment[] }) {
    return (
        <article>
            <h1>{post.title}</h1>
            <p>{post.body}</p>

            <WhenVisible data="comments" fallback={<div>Loading comments...</div>}>
                <ul>
                    {comments?.map((comment) => (
                        <li key={comment.id}>{comment.body}</li>
                    ))}
                </ul>
            </WhenVisible>
        </article>
    );
}
```

您可以传递一个像素`buffer`属性，例如`buffer={500}`，在用户一直滚动到元素之前开始加载数据。

<a name="lazy-deferred-and-other-props"></a>
### 惰性属性及其他属性

除了延迟的 props 之外，Inertia 还提供了 prop 类型，用于控制每个 prop 的评估时间以及客户端在部分重新加载期间如何更新它，例如当用户更改过滤器时的`router.reload({ only: ['posts'] })`：

| 属性 | 行为 |
| --- | --- |
| `inertia.Lazy(fn)` | 仅当响应包含 prop 时才进行评估。 `inertia.Props`中的普通函数也是惰性函数。 |
| `inertia.Optional(fn)` | 仅在部分重新加载明确请求时发送。 |
| `inertia.Always(value)` | 包含在每个响应中，甚至是未要求的部分重新加载。 |
| `inertia.Merge(value)` | 追加到客户端已有的属性值，适用于「加载更多」列表。链式调用 `.Prepend()` 将新项放在开头，`.MatchOn("id")` 替换页面已有项，`.AppendAt("data")` 只合并[分页器](pagination.md)里的列表。`inertia.DeepMerge(value)` 逐层合并各级数据。 |
| `inertia.Once(value)` | 解决一次并缓存在客户端。链接`.For(24 * time.Hour)`使其在一段时间后过期，链接`.Until(t)`使其在`time.Time`处过期，或链接`.Fresh(condition)`以在条件为真时强制刷新。 |
| `inertia.Scroll(fn)` | 包裹Inertia的`<InfiniteScroll>`分量的[分页器](pagination.md#infinite-scroll)。 |

您可以将它们与方法调用结合起来，因此`inertia.Defer(fn).Merge()`是一个合并的延迟属性。

<a name="shared-data"></a>
## 共享数据

有些数据属于每个页面，例如导航栏中显示的登录用户。不要从每个处理函数传递它，而是从`inertia.Middleware`的`Share`函数返回它，这样每个页面都会收到它以及自己的属性。 `Share`返回一个错误以及属性，因此它可能会查询数据库，并且它返回的错误会导致请求失败，就像来自处理函数的错误一样。页面自己的 prop 会替换同名的共享 prop。保持共享数据精简，因为每个Inertia响应都携带它。

要让每个页面都能获取登录用户，请在[`bootstrap/app.go`](#the-inertia-middleware)的`share`函数中使用[`models.CurrentUser`](authentication.md#retrieving-the-logged-in-user)添加`"auth.user"`。如果是访客，页面收到的值为`null`：

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"auth.user": models.CurrentUser(r),
	}, nil
}
```

`Share`在处理函数之前运行每个请求。如果共享属性的计算成本很高或者可能会被处理函数修改，例如存储在会话中的购物车计数，请将其包装在[`inertia.Lazy`](#lazy-deferred-and-other-props)中，以便 Inertia 在处理函数返回后渲染页面时对其进行评估：

```go
package bootstrap

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"auth.user": models.CurrentUser(r),
		"cartCount": inertia.Lazy(func(context.Context) (int, error) {
			cart, _ := r.Session().Value[[]string]("cart")

			return len(cart), nil
		}),
	}, nil
}
```

由于`Share`在处理函数运行之前读取经过身份验证的用户，因此在用户登录或注销后始终重定向，以便下一页接收更新的用户。

有时一个属性只属于一组路由，例如`/teams/{team}`下路由上的活跃队伍。不要检查`bootstrap/app.go`内的路由，而是从该组的中间件或处理函数调用`inertia.Share`：

```go
func ShareTeam(r *web.Request, next web.Next) *web.Response {
	team, err := model.FromRoute[models.Team](r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Share(r, "team", team)

	return next(r)
}
```

与`inertia.Share`共享的属性遵循与`Middleware.Share`相同的规则：页面自己的属性替换同名的共享属性，并且点键（例如`"auth.can"`）合并到共享对象中。

<a name="links-and-prefetching"></a>
## 链接和预取

要在页面之间导航而不触发浏览器完全重新加载，请使用 Inertia 的`<Link>`组件代替标准的`<a>`标签：

```tsx
import { Link } from '@inertiajs/react';

export default function Navigation() {
    return (
        <nav>
            <Link href="/dashboard">Dashboard</Link>
            <Link href="/posts">Posts</Link>
            <Link href="/logout" method="post" as="button">
                Log out
            </Link>
        </nav>
    );
}
```

当链接使用`GET`以外的方法时，例如`POST`或`DELETE`，请传递`as="button"`，以便Inertia渲染`<button>`元素而不是锚标记。

<a name="prefetching"></a>
### 预取

给任意`<Link>`添加`prefetch`属性，即可加快页面切换。默认情况下，鼠标悬停在链接上超过 75 毫秒时，Inertia 会预取目标页面的数据，并短暂缓存响应，点击后即可立即渲染。

```tsx
import { Link } from '@inertiajs/react';

<Link href="/dashboard" prefetch>
    Dashboard
</Link>
```

要在链接安装后立即预取页面而不是等待悬停，请传递`prefetch="mount"`。您还可以使用`cacheFor`自定义预取响应的缓存时间：

```tsx
<Link href="/dashboard" prefetch="mount" cacheFor="1m">
    Dashboard
</Link>
```

由于用户可能将鼠标悬停在链接上而不单击它，因此您可以在处理函数中选中[`r.IsPrefetch()`](requests.md#content-negotiation)以跳过副作用，例如增加页面视图计数器：

```go
if !r.IsPrefetch() {
	// Count the view...
}
```

<a name="forms"></a>
## 表单

Inertia 的`<Form>`组件和`useForm`钩子向您的 Laravel 处理函数提交标准 HTTP 请求，而不会触发整个浏览器重新加载。您的处理函数验证输入、保存数据并返回重定向，然后 Inertia 更新页面或显示验证错误。

对于大多数表单，Inertia 的`<Form>`组件的工作方式类似于标准 HTML`<form>`，同时通过渲染属性公开`errors`、`processing`和其他状态：

```tsx
import { Form } from '@inertiajs/react';

export default function CreatePost() {
    return (
        <Form action="/posts" method="post">
            {({ errors, processing }) => (
                <>
                    <div>
                        <input type="text" name="title" placeholder="Title" />
                        {errors.title && <p>{errors.title}</p>}
                    </div>

                    <div>
                        <textarea name="body" placeholder="Write your post..." />
                        {errors.body && <p>{errors.body}</p>}
                    </div>

                    <button type="submit" disabled={processing}>
                        {processing ? "Publishing..." : "Publish"}
                    </button>
                </>
            )}
        </Form>
    );
}
```

当您需要对表单状态进行编程控制时，例如动态修改字段或提交后重置值，请改用`useForm`钩子：

```tsx
import { useForm } from '@inertiajs/react';

export default function CreatePost() {
    const { data, setData, post, processing, errors } = useForm({
        title: "",
        body: "",
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post("/posts");
    }

    return (
        <form onSubmit={submit}>
            <div>
                <input
                    type="text"
                    value={data.title}
                    onChange={(event) => setData("title", event.target.value)}
                />
                {errors.title && <p>{errors.title}</p>}
            </div>

            <div>
                <textarea
                    value={data.body}
                    onChange={(event) => setData("body", event.target.value)}
                />
                {errors.body && <p>{errors.body}</p>}
            </div>

            <button type="submit" disabled={processing}>
                Publish
            </button>
        </form>
    );
}
```

在服务器上，您的处理函数使用`r.Validate`验证提交，保存记录，并返回重定向：

```go
package posts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StorePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (StorePost) Authorize(r *web.Request) error {
	return auth.Authenticated(r)
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePost]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{UserID: models.CurrentUser(r).ID, Title: form.Title, Body: form.Body}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("posts.show", &post)
}
```

如果验证失败，Laravel 会重定向回来并在页面上填充`errors`，因此`<Form>`和`useForm`会立即显示每个字段的错误，同时保持用户输入完整。

> [!NOTE]
> 要了解有关文件上传、重置字段、脏状态和其他客户端表单选项的更多信息，请查看[Inertia 表单文档](https://inertiajs.com/docs/v3/the-basics/forms)。

<a name="validation-errors"></a>
### 验证错误

用[`r.Validate`](validation.md)验证表单提交，并将其错误传递给`web.Fail`。当验证失败时，Laravel 会重定向回来，并用每个字段的第一条消息填充页面的`errors`属性，例如`{"title": "The title field is required."}`，因此 Inertia 的表单助手会显示每个字段的错误。

如果您的表单同时显示某个字段的所有问题，例如新密码违反的每个规则，请在`inertia.Middleware`上设置`AllErrors: true`。然后，每个字段都保存其消息列表，因此请在页面上键入`errors`作为字符串列表。

如果您的处理函数检测到验证规则未捕获的错误（例如已使用的名称），请返回[`web.Invalid`](validation.md#adding-errors-after-validation)以及该字段及其消息。 Laravel 重定向回来并填充`errors`属性：

```go
return web.Invalid("name", "This name is already in use.")
```

<a name="flash-data"></a>
### 一次性会话数据

保存表单后，您通常希望在下一页上显示 Toast 或确认横幅。调用`inertia.Flash`，其作用类似于[会话一次性会话数据](session.md#flash-data)，但在页面的`flash`字段中传递值而不是其属性，因此当用户使用浏览器的后退按钮导航时，该消息不会重新出现：

```go
func Store(r *web.Request) *web.Response {
	// Create the user...

	inertia.Flash(r, "toast", "User created!")

	return web.Back()
}
```

闪现的值可以是任何编码为 JSON 的值。要将数据刷新到直接渲染的页面上，请在`inertia.Render`之前调用`inertia.Flash`：

```go
inertia.Flash(r, "toast", "Welcome back!")

return inertia.Render("Users/Index", inertia.Props{"users": users})
```

在你的React布局中，从`usePage().flash`读取闪烁的值。 Inertia 默认将 flash 值输入为`unknown`，因此在渲染之前请检查`toast`是否为字符串：

```tsx
import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function Layout({ children }: { children: ReactNode }) {
    const { toast } = usePage().flash;

    return (
        <main>
            {typeof toast === 'string' && <div role="status">{toast}</div>}
            {children}
        </main>
    );
}
```

<a name="redirects"></a>
### 重定向

像往常一样使用[`web.Redirect`](responses.md#redirects)从Inertia处理函数重定向。在`PUT`、`PATCH`或`DELETE`请求之后，`inertia.Middleware`将`302`重定向转换为`303`，因此浏览器会跟随`GET`请求重定向。

Inertia 访问无法直接跟随跨域重定向。跳转到外部 URL（如 Stripe 收银台）或强制整页刷新时，请返回 `inertia.Location`。

```go
func Billing(r *web.Request) *web.Response {
	return inertia.Location("https://billing.stripe.com/p/session/test_123")
}
```

<a name="polling"></a>
## 轮询

当页面需要定期保持最新状态而不设置 WebSocket 时，请使用 Inertia 的`usePoll`钩子。传递轮询间隔（以毫秒为单位），Inertia 将按照该计划重新加载页面，并在组件卸载时停止轮询：

```tsx
import { usePoll } from '@inertiajs/react';

export default function Dashboard({ stats }: { stats: Stats }) {
    usePoll(5000);

    return <div>Active users: {stats.activeUsers}</div>;
}
```

要在每次轮询中仅刷新特定属性，请将部分重新加载选项作为第二个参数传递。您也可以解构`start`和`stop`来手动控制轮询：

```tsx
import { usePoll } from '@inertiajs/react';

export default function Notifications({ notifications }: { notifications: Notification[] }) {
    const { start, stop } = usePoll(
        5000,
        { only: ["notifications"] },
        { autoStart: false },
    );

    return (
        <div>
            <button onClick={start}>Start polling</button>
            <button onClick={stop}>Stop polling</button>
        </div>
    );
}
```

<a name="live-props"></a>
## 实时属性

某些页面显示的值在用户查看时会发生变化，例如订单状态或未读通知计数。每当页面收到匹配的[广播事件](broadcasting.md)时，实时属性就会刷新。默认情况下，Inertia 的客户端会触发该 prop 的部分重新加载，以便它从处理函数接收最新值。

要使属性生效，请将事件传递给其`Live`方法。该 prop 监听事件`BroadcastOn`返回的每个通道：

```go
package orders

import (
	"context"
	"fmt"

	"go.laravel.com/broadcast"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type OrderUpdated struct {
	OrderID int64 `json:"order_id"`
}

func (e OrderUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("orders.%d", e.OrderID))}
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("order")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{
		"order": inertia.Lazy(func(ctx context.Context) (models.Order, error) {
			return model.Find[models.Order](ctx, id)
		}).Live(OrderUpdated{OrderID: id}),
	})
}
```

在您的应用程序中，`OrderUpdated`将与您的其他事件一起存在于您的`events`包中，如本页后面的示例所示。 `Live`只读取事件频道和名称，不播放事件。要刷新属性以响应多个事件，请将每个事件传递给`Live`。实时属性也可以是`Defer`、`Optional`、`Once`或`Always`，并且`inertia.Live(value, event)`使简单值实时，但合并属性不能实时。

<a name="set-up-the-client"></a>
### 设置客户端

实时属性需要Inertia的前端客户端`3.11`或更高版本以及传递到`createInertiaApp`的`live`选项的传输。如果您的应用程序使用较早的客户端，请先更新它：

```shell
npm install @inertiajs/react@^3.11.0 @inertiajs/vite@^3.11.0
```

当Reverb与React一起使用时，[安装并配置 Echo](broadcasting.md#installing-echo)，然后在`resources/js/app.tsx`中传递`echo()`传输：

```js
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

createInertiaApp({
    live: echo(),
    // ...
});
```

当用户在页面之间导航时，Inertia会订阅和取消订阅。私人和存在频道需要频道授权。如需了解更多信息，请查看[授权订阅](broadcasting.md#authorizing-subscriptions)上的广播指南部分。

要在本地测试实时属性，请配置[事件广播](broadcasting.md#configuration)以使用混响并与应用程序和队列工作程序一起运行`laravel reverb:start`。要了解有关运行本地服务器的更多信息，请查看[WebSocket 指南](websockets.md)。

<a name="listen-on-one-channel"></a>
### 在一个频道上监听

默认情况下，实时属性会监听其事件广播的每个频道。如果`OrderUpdated`在`orders.42`和`orders`上同时广播，则只要顺序发生变化，属性就会刷新。要监听单个特定通道，请将通道和事件传递给`LiveOn`。事件的零值就足够了，因为`LiveOn`只读取事件的名称：

```go
"orders": inertia.Defer(model.Query[models.Order]().Latest("id").Get).
	LiveOn(broadcast.Private("orders"), events.OrderUpdated{}),
```

<a name="throttle-refreshes"></a>
### 限制刷新频率

默认情况下，Inertia 的客户端每秒最多刷新每个实时属性一次。要更改特定属性的间隔，请将`.Throttle(...)`与持续时间链接起来。客户端将其在时间间隔内接收到的事件合并为一次刷新：

```go
"orders": inertia.Defer(model.Query[models.Order]().Latest("id").Get).
	LiveOn(broadcast.Private("orders"), events.OrderUpdated{}).
	Throttle(5 * time.Second),
```

<a name="broadcast-new-values"></a>
### 广播新值

默认情况下，每个监听事件的打开选项卡都会向服务器发送部分重新加载请求，如果同时在数千个浏览器中打开仪表板，则可能会造成流量激增。要将更新后的 prop 值直接推送到广播有效负载中，请为事件提供一个返回新值的`BroadcastProps`方法，并以 prop 名称为键：

```go
type OrderUpdated struct {
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

func (e OrderUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("orders.%d", e.OrderID))}
}

func (e OrderUpdated) BroadcastProps() any {
	return map[string]any{"order": map[string]any{"id": e.OrderID, "status": e.Status}}
}
```

Inertia 的客户端直接在浏览器中更新这些 props，无需发出额外的 HTTP 请求。一个监听属性，该事件对于像往常一样部分重新加载的刷新没有任何价值。要了解有关事件有效负载的更多信息，请查看广播指南的[自定义广播](broadcasting.md#custom-broadcasts)部分。

Inertia 的客户端在每次请求时都会发送页面的套接字 ID，因此使用来自[`broadcast.ToOthers`](broadcasting.md#dispatch-options)的上下文广播事件会跳过刷新触发更改的选项卡。

> [!WARNING]
> 频道上的每个订阅者都会收到完全相同的广播有效负载。仅广播允许每个订阅者查看的 prop 值，并让每个用户的数据通过正常的部分重新加载进行刷新。

<a name="error-pages"></a>
## 错误页面

当发生错误或访问者请求缺少的 URL 时，您通常希望错误页面与应用程序的布局相匹配。在`inertia.Middleware`的`ErrorPage`字段中命名一个页面组件，以使用该Inertia组件呈现错误，就像新应用程序在[`bootstrap/app.go`](#the-inertia-middleware)中使用`ErrorPage: "Error"`一样：

```go
m.Web.Append(inertia.Middleware{
	Share:     share,
	ErrorPage: "Error",
})
```

`resources/js/pages/Error.tsx`中的`Error`组件接收您的共享属性和一个`error`属性，其中包含要显示的错误的`status`和`message`，例如`{"status": 404, "message": "Not Found"}`。该消息是状态的原因短语，但在`403`上除外，它是错误的消息，例如策略的拒绝。期望 JSON 的请求仍然收到 JSON，并且[调试模式](errors.md#debug-mode)中的服务器错误仍然显示调试页面。

在运行`inertia.Middleware`的路由上，该组件会替换您的 HTML[错误视图](errors.md#error-pages)。因为不匹配的 URL 不会运行路由中间件，所以新应用程序以[后备路由](routing.md#fallback-routes)结尾`routes/web.go`，因此`404`页面也通过 Inertia`Error` 组件呈现：

```go
route.Fallback(func(*web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
})
```

<a name="rendering-an-error-as-a-page"></a>
### 将错误呈现为页面

要使用专用 Inertia 页面呈现特定错误类型，例如带有更新账单详细信息链接的拒绝卡页面，请为错误类型指定呈现页面的[`Respond`方法](errors.md#errors-that-build-their-own-response)。 Laravel 发送`Respond`构建的响应，而不是渲染`Error`组件：

```go
type CardDeclined struct {
	Code string
}

func (e *CardDeclined) Error() string {
	return "Your card was declined."
}

func (e *CardDeclined) Respond(r *web.Request) *web.Response {
	return inertia.Render("Billing/CardDeclined", inertia.Props{"code": e.Code}).
		WithStatus(http.StatusPaymentRequired)
}
```

<a name="expired-pages"></a>
### 页面过期

[CSRF 校验](csrf.md#how-laravel-protects-your-application)失败时，请求会收到 `403` 和 `middleware.ErrCSRFTokenMismatch` 错误。现代浏览器通过 HTTPS 访问时可以验证请求来源。使用 HTTP 或旧版浏览器时，如果用户打开表单后会话过期，提交时就会发生令牌不匹配。CSRF 校验早于 `inertia.Middleware` 执行，因此 Laravel 会渲染内置的 `403` 页面，Inertia 客户端则在表单上方的弹窗中显示该页。

可以让用户回到表单并看到一条提示。在 `bootstrap/app.go` 中将下面的 `renderError` 设为 `Errors` 选项的 [`Render` 函数](errors.md#rendering-errors)，即 `Errors: web.Errors{Render: renderError}`。

```go
import (
	"errors"
	"net/http"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "The page expired. Please try again.")
	}

	return nil
}
```

这个函数需要保留三处处理。

- 通过 `errors.Is` 匹配 `middleware.ErrCSRFTokenMismatch`，只处理 CSRF 令牌错误，其他 `403` 响应（例如授权被拒绝）仍按原样显示。
- 检查 `X-Inertia` 后，仅对 Inertia 请求重定向。JSON 客户端仍收到 `403` JSON 响应，跨站表单提交仍显示错误页面。
- 返回`303`指示浏览器遵循带有`GET`请求的重定向。由于`inertia.Middleware`还没有运行，Laravel 还没有将`PUT`、`PATCH`、`DELETE`请求的`302`转换为`303`，`302`会重复原来的请求方法。

重定向使用`With`将通知存储为[会话一次性会话数据](session.md#flash-data)。要显示通知，请从`share`功能中的会话中读取`status`。目标页面收到的通知为`props.status`，而不是在其`flash`字段中：

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		// The application's name and user...
		"status": r.Session().Get("status"),
	}, nil
}
```

如需在前端处理过期表单并保留尚未保存的输入，可以在 `resources/js/app.tsx` 中监听 Inertia 的 `httpException` 事件，并检查 Laravel 在令牌不匹配时发送的 `X-CSRF-Error` 响应头。

```tsx
import { router } from "@inertiajs/react";

router.on("httpException", (event) => {
	if (event.detail.response.headers["x-csrf-error"] === "token-mismatch") {
		event.preventDefault();
		// Show a notice or dialog prompting the user to refresh...
	}
});
```

<a name="history-encryption"></a>
## 历史加密

Inertia 将每个页面的 props 缓存在浏览器的历史状态中，因此后退按钮可以立即恢复以前的页面，而无需服务器请求。然而，在用户注销后，按下后退按钮的人仍然可以看到其会话中的私人页面。为了防止这种情况，请将`bootstrap/app.go`中的`inertia.Middleware`设置为`EncryptHistory`：

```go
m.Web.Append(inertia.Middleware{
	Share:          share,
	ErrorPage:      "Error",
	EncryptHistory: true,
})
```

然后在[将用户注销](authentication.md#logging-out)的处理函数中调用`inertia.ClearHistory(r)`。 Inertia 会丢弃其加密密钥，因此浏览器的后退按钮无法再解密之前访问过的页面。

如果您只想加密特定页面，例如账单页面，请关闭`EncryptHistory`并在这些页面的处理函数中调用`inertia.EncryptHistory(r)`：

```go
inertia.EncryptHistory(r)

return inertia.Render("Billing/Invoices", inertia.Props{"invoices": invoices})
```

如果您在`inertia.Middleware`上全局启用`EncryptHistory`，您可以通过传递`false`来选择退出单个页面：

```go
inertia.EncryptHistory(r, false)

return inertia.Render("Pricing")
```

历史加密依赖于浏览器的 Web Crypto API，该 API 只能通过 HTTPS 和`localhost`使用。

<a name="asset-versioning"></a>
## 静态资源版本管理

当您部署新的前端资源时，已打开应用程序的用户仍在运行旧版 JavaScript。 Inertia 在下次访问时检测到版本不匹配，并执行整页重新加载，以便他们获取新资源。

默认情况下，Laravel 通过哈希 Vite 构建清单来计算资源版本，因此大多数应用程序不需要更改它。如果您想提供自己的资源版本，例如您的版本的 Git 提交，请从`inertia.Middleware`的`Version`函数返回它：

```go
m.Web.Append(inertia.Middleware{
	Share:     share,
	ErrorPage: "Error",
	Version:   func(r *web.Request) string { return os.Getenv("RELEASE") },
})
```

<a name="server-side-rendering"></a>
## 服务端渲染

如果没有服务器端渲染，访问者的初始页面加载会收到一个空的根容器，直到浏览器下载并执行您的 JavaScript 包。服务器端渲染 (SSR) 在服务器上渲染初始 HTML，以便浏览器和搜索引擎立即收到完整的标记。

默认情况下禁用 SSR。在`.env`中启用：

```ini
INERTIA_SSR=true
```

在本地开发过程中，Vite 在`npm run dev`运行时按需渲染您的页面。在生产中，使用`npm run build:ssr`构建 SSR 捆绑包，并使用`node bootstrap/ssr/app.js`将 SSR 服务器与您的应用程序一起运行。 Laravel 将每个页面发送到`http://127.0.0.1:13714`处的 SSR 服务器。如果您的SSR服务器在其他地方运行，请将`INERTIA_SSR_URL`设置为其地址。

如果 SSR 服务器无法访问或页面渲染失败，Laravel 会记录失败并回退到正常的客户端渲染。

> [!NOTE]
> 如果您部署到[Laravel Cloud](https://laravel.com/cloud)，Cloud 可以为您构建并运行您的 Inertia SSR 服务器，无需额外的服务器管理。

<a name="inspecting-requests-with-devtools"></a>
## 使用 DevTools 检查请求

使用 [Inertia DevTools 扩展](https://laravel.com/inertia/docs/devtools)可以检查一次访问的属性、状态和匹配路由。在 `.env` 中设置 `INERTIA_DEVTOOLS_ENABLED=true` 并重启应用。通过 `localhost` 或 `127.0.0.1` 打开应用，在浏览器开发者工具中选择 **Inertia** 标签即可开始记录。

默认情况下，只有在 `APP_ENV=local` 且浏览器通过回环地址连接时，Laravel 才会记录请求。最近的记录保存在内存中，不包含请求体和凭证请求头。要查看访问分组等客户端信息，请运行 Vite 开发服务器。

通过隧道或远程开发环境等其他主机访问本地应用时，请将主机名填入 `INERTIA_DEVTOOLS_HOSTS`，多个主机用逗号分隔。`*.example.com` 匹配 `example.com` 的所有子域名。配置后，只要 `APP_ENV=local`，Laravel 就会记录任何地址对这些主机的请求。

```ini
INERTIA_DEVTOOLS_HOSTS=*.ngrok.app
```

<a name="testing-pages"></a>
## 测试页面

在 [HTTP 测试](testing.md)中，通过 `AssertInertia` 检查页面组件，通过 `AssertProp` 检查组件属性。例如，下面的测试访问 `users.show` [命名路由](testing.md#named-routes)，检查页面是否包含用户名，并确保密码未发给客户端。

```go
package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheUserPageShowsTheUser(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User, func(u *models.User) { u.Name = "Taylor" })

	client.GetRoute("users.show", &user).
		AssertOK().
		AssertInertia("Users/Show").
		AssertProp("user.name", "Taylor").
		AssertPropMissing("user.password")
}
```

属性路径支持“点”表示法，例如`user.name`或`users.0.name`。 `AssertProp`将 prop 与您期望值编码到的 JSON 进行比较，因此您可以传递结构体、映射或切片。 `AssertInertia`还验证`resources/js/pages`中是否存在匹配的页面文件，因此拼写错误的组件名称无法通过测试。

只需验证列表或对象的元素数量时，可以使用 `AssertPropCount`。例如，创建三篇文章后，检查列表页是否显示三篇。

```go
client.Get("/posts").
	AssertInertia("Posts/Index").
	AssertPropCount("posts", 3)
```

| 断言 | 断言 |
| --- | --- |
| `AssertInertia(component)` | 页面的组件。 |
| `AssertProp(path, want)`, `AssertPropMissing(path)` | prop 的值，或者页面没有该 prop。 |
| `AssertPropCount(path, n)` | 列表或对象中的元素数量。 |
| `AssertDeferred(props...)` | 页面在渲染后加载每个属性。 |
| `AssertFlash(path, want)` | 该页的[一次性会话数据](#flash-data)。 |
| `AssertInertiaMatches(check)` | 属性，带[链式 JSON 断言](testing.md#fluent-json-assertions)，如下图[范围断言](#scoping-assertions)。 |
| `AssertTitle(text)`, `AssertMeta(name, content)` | 该页的[页面元数据](head.md#testing-the-head)。 |

有时，测试需要为其下一步提供 prop 的值，例如要遵循的邀请链接。直接用`Prop[T]`解码prop，或者用`Flash[T]`解码页面的[一次性会话数据](#flash-data)，比如页面只显示一次的新API token：

```go
link := client.Get("/events/7").AssertOK().Prop[string]("inviteLink")

client.Get(link).AssertOK()
```

<a name="scoping-assertions"></a>
### 范围断言

要对嵌套 props 进行断言，请将函数传递给`AssertInertiaMatches`，并使用`Scope`将范围限制为嵌套对象。函数内部的路径是相对于作用域 prop 的。使用`First`作用于列表的第一项，并使用`Each`对列表中的每个项目进行断言：

```go
client.Get("/posts").AssertInertia("Posts/Index").AssertInertiaMatches(func(props *webtest.JSON) {
	props.Count("posts", 2).
		First("posts", func(post *webtest.JSON) {
			post.Equals("title", "Hello").
				Where("views", func(views int) bool { return views > 10 }).
				Scope("author", func(author *webtest.JSON) { author.Equals("name", "Taylor").Etc() })
		}).
		Each("posts", func(post *webtest.JSON) { post.Has("id").Missing("author.email").Etc() })
})
```

如果作用域对象内的任何 prop 未断言，则作用域函数会失败，从而捕获滑入页面的意外 prop，例如公共列表上的用户电子邮件地址。当您想要允许剩余的 props 而不对每个 props 进行断言时，请在范围末尾调用`Etc`。在顶层，您可以不选中属性，例如`errors`以及每个页面共享的属性。

<a name="testing-partial-reloads"></a>
### 测试部分重新加载

要测试页面在[部分重新加载](#lazy-deferred-and-other-props)期间的行为方式，请直接重新加载断言页面。 `ReloadOnly`仅请求指定的属性，匹配`router.reload({ only: [...] })`，`ReloadExcept`请求除列出的属性之外的所有属性，`Reload`重新加载整个页面。每次重新加载都会发送测试客户端的 cookie 和登录用户：

```go
page := client.Get("/posts/1").AssertPropMissing("reviews")

page.ReloadOnly("reviews").AssertProp("reviews.0.rating", 5)

page.ReloadExcept("reviews").AssertProp("post.id", 1).AssertPropMissing("reviews")
```

要模拟浏览器在初始渲染后获取[延迟加载属性](#deferred-props)，请调用`LoadDeferredProps`，或调用`LoadDeferredGroups`以仅加载特定的延迟组：

```go
page := client.Get("/dashboard").AssertDeferred("stats").AssertPropMissing("stats")

page.LoadDeferredProps().AssertProp("stats.visits", 120)

page.LoadDeferredGroups("sidebar").AssertProp("teams.0.name", "Laravel")
```
