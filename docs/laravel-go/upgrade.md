# 版本升级指南

Laravel Go v0.7.0 中文导读 · [英文原文](../en/laravel-go/upgrade.md) · [执行升级](./upgrading.md)

跨版本升级时按版本从旧到新处理。应用代码和本地技能都要核对。

<a name="v0-7-0"></a>
## v0.7.0

### 编译与任务链

- `numeric.Decimal` 不能使用 `==` 或作为 map 键。改用 `Equal` 或 `Cmp`。需要文本键时先统一精度。包含金额的结构体和包装在 `any` 中的值也要检查。
- 任务链的 `Catch` 回调必须实现 `Catch(ctx context.Context, err error) error`。签名不符时，分发失败，任务不会入队。

```go
func (j NotifyImportFailed) Catch(ctx context.Context, err error) error {
	// Notify the import's owner...
	return nil
}
```

<a name="v0-7-0-behavioral-changes"></a>
### 部署前检查

- `ASSET_URL` 会改变 Vite 产物的加载地址。部署时上传构建产物到对应地址，或移除该变量。布尔选择框只匹配相同布尔值。
- 非交互命令的默认输入也会执行必填和格式校验，使用 `--no-interaction` 试跑。
- 认证提供者可直接返回查询的未找到错误。拒绝已存在的账号时返回 `auth.ErrUserNotFound`。
- MySQL 和 MariaDB 的死锁会回滚整个事务。需要重试时使用 `db.TransactionWithAttempts`。
- AI 会话保留磁盘附件引用，工具审批失败后先核实外部操作结果。不同提供商对域名筛选的支持范围见[英文升级说明](../en/laravel-go/upgrade.md)。
- `workflow:recover` 在工作流逾期 15 分钟后重新排队。SQS 优先使用 `SQS_REGION`。Typesense 不接受空值过滤，Meilisearch 的空值匹配包括字段不存在的文档。
- 另外同步应用骨架的开发技能。双因素和令牌管理见[双因素认证](two-factor-authentication.md)与[API 认证](api-authentication.md)。

磁盘附件要保留到会话结束。向兼容 OpenAI 接口的服务发送 PDF 或音频前，检查文件内容以及服务商的处理范围。使用 Gemini 时撤掉域名过滤参数，或改用支持域名限制的服务。自定义选项也会传到 Gemini 和兼容 OpenAI 的服务。

<a name="v0-6-0"></a>
## v0.6.0

### 命名与中间件

- 检查模型表名和资源路由参数的单复数推导，尤其是不可数名词和不规则复数。需要固定表名时实现 `TableName()`。
- 代理配置字段从 `Middleware.Proxies` 更名为 `Middleware.TrustedProxies`。`TrustedHeaders` 用于约束可接受的转发头。
- 可选方法签名不符合框架要求时会报错。服务构建器返回指针时保持原值，检查依赖注入取值类型。

例如，模型 `Feedback` 会自动查询 `feedback`。若表名仍是 `feedbacks`，在模型上明确指定。

```go
func (Feedback) TableName() string {
	return "feedbacks"
}
```

资源路由 `caches`、`media`、`data`、`lenses` 的参数分别改为 `cache`、`medium`、`data`、`lens`。检查接收参数的处理器和 URL 生成处。定义 `WithTicks` 的命令还需定义 `LongRunning`。含有切片的 `ai.StreamChunk` 和 `mail.QueuedEmail` 无法用 `==` 比较。

<a name="v0-6-0-behavioral-changes"></a>
### 行为变化

- `auth.Attempt` 和 `auth.Validate` 默认每分钟允许五次尝试。唯一任务重复分发时检查分发结果，避免把跳过视为新任务。
- 检查 MySQL 和 MariaDB 的唯一索引冲突、关联查询里的分页限制，以及路由约束不匹配时的后续匹配。
- 检查编码斜线、直接读取的 multipart 请求体限制、零或负有效期的工作流地址，以及繁体中文翻译目录。

<a name="v0-5-0"></a>
## v0.5.0

<a name="mailables-and-notifications-receive-the-context"></a>
### 邮件、通知和校验传入上下文

在方法签名首位加 `context.Context`，让框架按[收件人语言](./localization.md#queued-jobs-and-emails)翻译内容。直接调用这些方法的测试传入 `client.Context()`。

| 原调用或签名 | 新调用或签名 |
| --- | --- |
| `Build() mail.Message` | `Build(ctx context.Context) mail.Message` |
| `Messages(user *models.User)` | `Messages(ctx context.Context, user *models.User)`，返回类型保持不变 |
| `input.Mismatches()` | `input.Mismatches(ctx)` |

<a name="v0-5-0-behavioral-changes"></a>
### 发布前检查

- **数据库断线重试**　事务外的查询遇到连接中断时会重连并重试一次，包括写入。若断线前已经提交，重试可能重复写入。例如创建订单时，给业务订单号加唯一索引。
- **IPv6 限流**　访客和登录限流按 IPv6 的 `/64` 网段计数，IPv4 仍按单个地址计数。自定义限流键可用 `r.IPNetwork()` 对齐。

<a name="v0-4-0"></a>
## v0.4.0

### 关联查询更名

只替换带查询回调的关联方法，参数保持不变。重定向响应上的 `WithQuery` 和模型查询上的 `WhereDoesntHaveRelation` 保持原样。

| 原名称 | 新名称 |
| --- | --- |
| `WithQuery` / `WithCountQuery` | `WithWhere` / `WithCountWhere` |
| `model.LoadQuery` / `model.LoadManyQuery` | `model.LoadWhere` / `model.LoadManyWhere` |
| `WhereHas` / `OrWhereHas` | `HasWhere` / `OrHasWhere` |
| `WhereDoesntHave` / `OrWhereDoesntHave` | `DoesntHaveWhere` / `OrDoesntHaveWhere` |
| `WhereHasCount` | `HasCountWhere` |

同一条件同时用于筛选和预加载时，可以将 `HasWhere("posts", published).WithWhere("posts", published)` 合并为 `WithRequiredWhere("posts", published)`，无条件时用 `WithRequired("posts")`。

### 把关联名移到末尾

```go
// 原调用
model.CreateRelated(r, &post, "comments", &comment)

// 新调用
model.CreateRelated(r, &post, &comment, "comments")
```

同样检查 `CreateManyRelated`、`Relate`、`Associate`、`WhereBelongsTo`、`OrWhereBelongsTo` 和工厂的 `For`、`Has`、`HasOne`、`HasWith`。查询构造器的 `Has("posts")` 保持不变。只有一条匹配的关联时可省略名称，多条匹配时必须明确指定。

<a name="attaching-and-detaching-models"></a>
### 绑定和解除关联

传入模型且关联唯一时，用 `model.Attach(r, &post, tag)` 和 `model.Detach(r, &post, tag)`。传入 ID 或有多个候选关联时，改用带名称的版本。

```go
model.AttachTo(r, &post, "tags", "abc")
model.DetachFrom(r, &post, "tags", "abc")
```

旧写法 `model.Attach(r, &post, "tags", "abc")` 仍可能编译通过，但会在写入前触发 panic。另查 `AttachMissingTo`。把 `AttachWith`、`AttachMissingWith`、`UpdateJoinRow` 的关联名移到末尾。`Sync`、`SyncWith`、`Toggle` 仍将名称放在前面。

### 检查接口、校验与响应清理

- 若接口或函数类型声明了上述可选关联名，改为末尾的 `...string`。一并检查 `Latest`、`Oldest`、`FromRoute`、`model.FromRoute`、`model.Related`。环境变量读取的默认值也改为可选，例如 `String(string, ...string) string`，`Int` 和 `Bool` 同理。
- 将 `r.ValidateInInto(bag, &form, rules...)` 改成 `r.ValidateIntoBag(bag, &form, rules...)`。
- 将 `r.OnFinish(fn)` 改成 `r.AfterResponse(fn)`，用于响应发出后的轻量清理。需要在发送前执行，或在命令和任务中使用时，选择 `laravel.OnFinish` 或 `laravel.OnFinishFor`。

<a name="v0-4-0-behavioral-changes"></a>
<a name="tracking-loaded-relationships"></a>
### 跟踪关联加载状态

可逐个给模型按值嵌入 `model.Model`，无需改表。先将 `Post{1, nil, nil}` 一类位置初始化改为 `Post{ID: 1}`。

- 用 `post.RelationLoaded("editor")` 判断是否查过关联。已查但未匹配的关联也会被 `LoadMissing` 和 `LoadManyMissing` 跳过。外键变化后需要重查时用 `Load` 或 `LoadMany`，`Refresh` 也会重新查询这些关联。
- 使用 `json:"editor,omitzero"` 时，`web.JSON` 和 Inertia 会省略未加载的关联，但将已加载且无匹配的关联返回为 `null`。Go 的 `json.Marshal` 仍省略两者。
- `model.Is` 同时比较连接和主键。只关心编号时直接比较 ID。

```go
package models

import "go.laravel.com/model"

type Post struct {
	model.Model

	ID       int64  `json:"id"`
	EditorID *int64 `json:"editor_id"`
	Editor   *User  `json:"editor,omitzero" model:"belongs_to"`
}
```

<a name="v0-3-0"></a>
## v0.3.0

### 更新认证和错误处理

处理 CSRF 失效时可以按错误类型返回提示。

```go
func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "The page expired. Please try again.")
	}

	return nil
}
```

1. 搜索 `419`、`Page Expired`。CSRF 令牌不匹配现在返回 403。服务端用 `errors.Is(err, middleware.ErrCSRFTokenMismatch)`，前端检查响应头 `X-CSRF-Error: token-mismatch`，避免把普通权限拒绝当作表单过期。
2. 从部署脚本移除 `down`、`up`，删除 `laravel.IsDownForMaintenance`、`middleware.PreventRequestsDuringMaintenance`。如需暂停访问，通过负载均衡或托管平台操作。
3. 让用户模型用值接收者实现 `auth.Authenticatable`，保持原有 ID 字符串格式，避免已有会话失效。以下例子适用于整数主键、字符串密码和可空的记住登录令牌。

```go
func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}
```

密码字段若为指针，空值返回空字符串。开启邮箱验证还需实现 `HasVerifiedEmail() bool` 和 `EmailForVerification() string`。使用 `auth.RequireVerifiedEmail` 时，缺少这两个方法可能到请求时才暴露。

```go
func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}
```

### 核对路由和主键

- 回退路由只处理 GET 和 HEAD，其他未匹配请求返回 404。可移除回退路由上的 CSRF 豁免。确实要接收所有方法时用 `route.Any("/{path...}", handler)`。
- 挂载的本地磁盘在路由列表中显示为 GET、HEAD 和 PUT，原有路由名不变。
- 新 ULID 默认小写，旧数据保持原样。在区分大小写的数据库中，按存储时的大小写查询。若统一格式，主键和全部引用列需一起迁移。

```go
// Before
route.Fallback(func(*web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
}).Without(middleware.ValidateCSRFToken{})

// After
route.Fallback(func(*web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
})
```

<a name="v0-2-0"></a>
## v0.2.0

### 审查授权和频道回调

`auth.Ability` 和 `auth.GuestAbility` 的回调首参改为 `ctx context.Context`。调用 `auth.Allows`、`auth.AuthorizeFor` 时同样先传入上下文，测试中可用 `t.Context()`。

```go
// Before
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

func DeletePost(ctx context.Context, post *models.Post) auth.Ability[models.User] {
	return func(user *models.User) error {
		commented, err := model.Query[models.Comment]().WhereEq("post_id", post.ID).Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(user.ID == post.UserID && !commented)
	}
}

// Handlers and callers
auth.Authorize(r, policies.DeletePost(r, &post))
auth.AuthorizeFor(&team, policies.CreateProject())
auth.Allows(&team, policies.CreateProject())
```

```go
// After
func UpdatePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		commented, err := model.Query[models.Comment]().WhereEq("post_id", post.ID).Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(user.ID == post.UserID && !commented)
	}
}

// Handlers and callers
auth.Authorize(r, policies.DeletePost(&post))
auth.AuthorizeFor(r, &team, policies.CreateProject())
auth.Allows(r, &team, policies.CreateProject())
```

`channel.Private` 和 `channel.Presence` 的回调增加已登录用户指针参数，访客在回调前收到 403。自行验证签名或身份时使用 `PrivateRequest`、`PresenceRequest`，并在回调中验证访问权限。

```go
// Before
func Channels(channel *routing.Channels) {
	channel.Private("orders.{order}", func(r *web.Request) (bool, error) {
		user := r.User[models.User]()
		if user == nil {
			return false, nil
		}
		order, err := model.FromRoute[models.Order](r, "order")
		if err != nil {
			return false, err
		}

		return order.UserID == user.ID, nil
	})

	channel.Presence("teams.{team}", func(r *web.Request) (*broadcast.Member, error) {
		user := r.User[models.User]()
		if user == nil || strconv.FormatInt(user.TeamID, 10) != r.PathValue("team") {
			return nil, nil
		}

		return &broadcast.Member{ID: strconv.FormatInt(user.ID, 10)}, nil
	})
}
```

```go
// After
func Channels(channel *routing.Channels) {
	channel.Private("orders.{order}", func(r *web.Request, user *models.User) (bool, error) {
		order, err := model.FromRoute[models.Order](r, "order")
		if err != nil {
			return false, err
		}

		return order.UserID == user.ID, nil
	})

	channel.Presence("teams.{team}", func(r *web.Request, user *models.User) (*broadcast.Member, error) {
		if strconv.FormatInt(user.TeamID, 10) != r.PathValue("team") {
			return nil, nil
		}

		return &broadcast.Member{ID: strconv.FormatInt(user.ID, 10)}, nil
	})
}
```

### 替换缓存、磁盘和数据库调用

| 原用法 | 新用法 |
| --- | --- |
| `cache.Named(ctx, name)` / `cache.Memo(ctx)` | `cache.Use(name)` / `cache.Memo()` |
| `cache.Lock(ctx, name, ttl)` | `cache.Lock(name, ttl)`，执行 `Run` 时传入上下文 |
| `cache.RestoreLock(ctx, name, owner)` | `cache.RestoreLock(name, owner)`，强制释放用 `cache.ForceReleaseLock(ctx, name)` |
| `Disk.Metadata` | `Disk.Stat`，默认磁盘可用 `storage.Stat(r, path)` |
| `storage.From(ctx).Build(cfg)` | `storage.Build(ctx, cfg)` |
| `db.Table("posts").On(db.Writer(r)).Find[models.Post](r, id)` | `db.Table("posts").Find[models.Post](db.Writer(r), id)` |
| `redis.Default(ctx)` | `redis.From(ctx)`，动态增删连接用 `redis.Manager(ctx)` |

`db.Writer(r)` 返回使用主库的上下文，需要数据库句柄时用 `db.From(r).Writer()`。读写分离默认在写入后将本次请求或任务的后续读取留在主库，可用 `DB_STICKY=false` 关闭。`TRUSTED_PROXIES="*"` 只信任直连代理，多层代理应明确配置地址或网段。

#### 缓存和锁

```go
// Before
reports := cache.Named(r, "database")
total, err := reports.Remember[int](r, "reports:total", time.Hour, countOrders)

theme, ok, err := cache.Memo(r).Get[string](r, "settings:theme")
acquired, err := cache.Lock(r, "reports", 10*time.Second).Run(r, generateReport)
_, err = cache.RestoreLock(ctx, "processing", j.Owner).Release(ctx)
err = cache.RestoreLock(r, "processing", "").ForceRelease(r)
s.UseCache(cache.Named(ctx, "database"))
```

```go
// After
reports := cache.Use("database")
total, err := reports.Remember(r, "reports:total", time.Hour, countOrders)

theme, ok, err := cache.Memo().Get[string](r, "settings:theme")
acquired, err := cache.Lock("reports", 10*time.Second).Run(r, generateReport)
_, err = cache.RestoreLock("processing", j.Owner).Release(ctx)
err = cache.ForceReleaseLock(r, "processing")
s.UseCache(cache.Use("database"))
```

#### 磁盘文件

```go
// Before
meta, err := storage.From(r).Metadata(r, "reports/monthly.csv")
diskMeta, err := storage.Use("s3").Metadata(r, "reports/monthly.csv")
imports, err := storage.From(ctx).Build(config.LocalDisk{Root: "/var/imports"})
```

```go
// After
meta, err := storage.Stat(r, "reports/monthly.csv")
diskMeta, err := storage.Use("s3").Stat(r, "reports/monthly.csv")
imports, err := storage.Build(ctx, config.LocalDisk{Root: "/var/imports"})
```

#### 强制走主库

```go
// Before
post, err := db.Table("posts").On(db.Writer(r)).Find[models.Post](r, id)
```

```go
// After
post, err := db.Table("posts").Find[models.Post](db.Writer(r), id)
// Also works with models and raw queries:
post, err := model.Find[models.Post](db.Writer(r), id)
```

#### Redis 客户端

```go
// Before
views, err := redis.Default(r).Incr(r, "post:42:views").Result()
redis.From(ctx).Add("team:"+team.Slug, config.RedisConnection{URL: team.RedisURL})
err = redis.From(ctx).Remove("team:" + team.Slug)
```

```go
// After
views, err := redis.From(r).Incr(r, "post:42:views").Result()
redis.Manager(ctx).Add("team:"+team.Slug, config.RedisConnection{URL: team.RedisURL})
err = redis.Manager(ctx).Remove("team:" + team.Slug)
```
