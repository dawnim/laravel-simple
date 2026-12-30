# 日期与时间

- [简介](#introduction)
- [当前时间](#the-current-time)
    - [时区](#timezones)
- [设置日期格式](#formatting-dates)
    - [视图中的日期](#dates-in-views)
- [日期算术](#date-arithmetic)
    - [比较日期](#comparing-dates)
    - [日期之间的时间](#the-time-between-dates)
- [日历日期](#calendar-dates)
- [时间长度](#lengths-of-time)
- [解析日期](#parsing-dates)
- [存储日期](#storing-dates)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Web 应用程序不断使用日期和时间戳，从显示帖子的发布时间到过期的邀请和试用。 Laravel 中的日期是标准库的`time`值，因此它们适用于您已经使用的每个 Go 库，并且您不需要单独的依赖项。

大多数应用程序代码适用于三种类型：

| 类型 | 用它来 |
| --- | --- |
| `time.Time` | 一个时间点及其关联的时区，用于格式化、比较和存储。`date.Now`返回此类型。 |
| `time.Duration` | 时间长度，例如缓存条目的生命周期或任务的延迟。 |
| `date.Date` | 不带时间的[日历日期](#calendar-dates)，例如发票的到期日。 |

`date`包添加了标准库遗漏的内容：测试可以移动的时钟上的当前时间、诸如`date.IsPast`和`date.IsToday`之类的检查、在短月结束时停止的月份算术以及诸如“3分钟前”之类的相对时间。

<a name="the-current-time"></a>
## 当前时间

`date.Now`将当前时间返回为`time.Time`。它从您传递的上下文中读取应用程序的时钟，在处理函数中是`r`，在命令或任务中是`ctx`：

```go
import "go.laravel.com/date"

now := date.Now(r)

now.Year()    // 2026
now.Month()   // October
now.Weekday() // Monday
```

总是用`date.Now`读取时间，而不是标准库的`time.Now`，这样你的[测试](#testing)就可以移动时钟。对于没有时间的今天日期，调用`date.Today`，它返回服务器位置的[`date.Date`](#calendar-dates)，通常是 UTC。对于用户所在位置今天的日期，请拨打`date.TodayIn(r, chicago)`。

<a name="timezones"></a>
### 时区

Laravel 没有应用程序范围的时区设置。 `date.Now`返回服务器所在位置的时间，通常为UTC。在计算和存储日期时将日期保留为 UTC，并在向用户显示本地时间时使用时间的`In`方法进行转换：

```go
chicago, err := time.LoadLocation("America/Chicago")
if err != nil {
	return web.Fail(err)
}

local := post.CreatedAt.In(chicago)
```

Laravel 在应用程序的二进制文件中包含 IANA 时区数据库，因此即使在未安装的服务器或容器上，诸如`America/Chicago`之类的名称也会加载。

<a name="formatting-dates"></a>
## 设置日期格式

要显示日期，请使用布局调用其`Format`方法。布局是 2006 年 1 月 2 日下午 3:04:05 的日期，按照您希望日期的方式编写：

```go
now := date.Now(r)

now.Format("January 2, 2006") // October 5, 2026
now.Format("Jan 2, 15:04")    // Oct 5, 14:30
now.Format("Monday, 3:04 PM") // Monday, 2:30 PM
now.Format(time.DateOnly)     // 2026-10-05
```

`time`包的文档列出了每个[布局元素](https://pkg.go.dev/time#pkg-constants)和预定义的布局，例如`time.DateOnly`和`time.RFC3339`。时间按照其所在位置进行格式化，因此请先使用`In`进行转换以显示用户的本地时间。

<a name="dates-in-views"></a>
### 视图中的日期

在[模板](templates.md)中，`date`函数以相同的布局格式化时间，`forHumans`函数相对于现在描述它，就像Go代码中的[`date.ForHumans`](#the-time-between-dates)一样。如果没有布局，`date`会像`October 5, 2026`一样渲染时间。除非您在布局后给出位置名称，否则时间会显示在自己的位置：

```html
{{/* October 5, 2026 */}}
<time datetime="{{date "2006-01-02T15:04:05Z07:00" .CreatedAt}}">{{date .CreatedAt}}</time>

{{date "Jan 2, 15:04" .CreatedAt}}                     {{/* Oct 5, 14:30 */}}
{{date "Jan 2, 15:04" "America/Chicago" .CreatedAt}}   {{/* Oct 5, 09:30 */}}
{{forHumans .CreatedAt}}                               {{/* 3 minutes ago */}}
```

<a name="date-arithmetic"></a>
## 日期算术

要查找从现在起两小时后的时间，请使用`time.Duration`调用时间的`Add`方法。对于几天，请改为拨打`AddDate`，这样在夏令时更改中添加一天就可以保持一天中的时间相同。每个都返回一个新时间并保持原始时间不变：

```go
now := date.Now(r)

now.Add(2*time.Hour + 30*time.Minute)
now.Add(-15 * time.Minute)
now.AddDate(0, 0, 7)  // A week from now
now.AddDate(0, 0, -3) // Three days ago
```

对于月份和年份，请使用`date.AddMonths`和`date.AddYears`。当新的月份对于这一天来说太短时，它们会在最后一天停止，因此从 1 月 31 日开始的每月订阅会在 2 月 28 日续订。`AddDate`将溢出到 3 月：

```go
renewsAt := date.AddMonths(subscription.StartedAt, 1)
anniversary := date.AddYears(user.CreatedAt, 1)
```

要将时间移动到一段时间的开始或结束位置，例如计算今天下的订单，请使用这些函数。每个都保留时间的位置，时间的`Truncate`方法将其向下舍入为一个单位：

```go
date.StartOfDay(now)      // October 5, 00:00:00
date.EndOfDay(now)        // October 5, 23:59:59.999999999
date.StartOfWeek(now)     // Monday, October 5, 00:00:00
date.FirstOfMonth(now)    // October 1, 00:00:00
date.LastOfMonth(now)     // October 31, 23:59:59.999999999
now.Truncate(time.Minute) // October 5, 14:30:00
```

<a name="comparing-dates"></a>
### 比较日期

要检查某一日期是否已过，请使用`date.IsPast`，或对于尚未到来的日期使用`date.IsFuture`。两者都与`date.Now`进行比较，因此它们采用了上下文。 30 天试用期结束后，此处理函数会将用户发送到计费页面：

```go
func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if date.IsPast(r, user.CreatedAt.AddDate(0, 0, 30)) {
		return web.Redirect("/billing")
	}

	return web.View("dashboard", user)
}
```

其他检查为`date.IsToday`、`date.IsTomorrow`、`date.IsYesterday`、`date.IsWeekend`、`date.IsWeekday`。他们使用时间自己的位置。 UTC 午夜刚过，芝加哥仍是昨天，因此在询问用户的日期之前先转换时间：

```go
date.IsToday(r, user.CreatedAt.In(chicago))
```

两次比较时，可使用其`Before`、`After`、`Equal`方法，或`date.IsSameDay`、`date.IsBetween`（`date.IsBetween`包括两端）。用`Equal`而不是`==`比较时间，这也比较了它们的位置：

```go
startsAt := date.Now(r)
endsAt := startsAt.AddDate(0, 0, 7)

if invoice.PaidAt.Before(invoice.DueAt) {
	// Paid before the due date...
}

if date.IsSameDay(event.StartsAt, event.EndsAt) {
	// Single-day event...
}

if date.IsBetween(date.Now(r), startsAt, endsAt) {
	// Promotion is currently active...
}
```

<a name="the-time-between-dates"></a>
### 日期之间的时间

要显示试用期还剩多久，可用`date.DiffInDays`计算结束前的完整天数，用`date.DiffInMonths`计算完整月数。如果第二个时间早于第一个，结果为负。两者都按日历计算；即使夏令时切换导致某天只有 23 小时，也仍算一天：

```go
trialEndsAt := user.CreatedAt.AddDate(0, 0, 30)

daysLeft := date.DiffInDays(date.Now(r), trialEndsAt)
```

对于小时、分钟和秒，用`Sub`减去时间，返回`time.Duration`：

```go
elapsed := finishedAt.Sub(startedAt)

elapsed.Hours()   // 2.5
elapsed.Minutes() // 150
```

`date.ForHumans`将时间格式化为人类可读的相对字符串，以其最大的整体单位：

```go
date.ForHumans(r, user.CreatedAt)                   // 3 minutes ago
date.ForHumans(r, user.CreatedAt.AddDate(0, 0, 30)) // in 4 weeks
```

在表或活动提要中，使用`date.CompactForHumans`缩短单位，同时保留`ago`或`in`：

```go
date.CompactForHumans(r, user.CreatedAt) // 3m ago
```

要描述时间长度，例如中断持续了多长时间，请将`time.Duration`传递给`date.DurationForHumans`：

```go
date.DurationForHumans(incident.ResolvedAt.Sub(incident.StartedAt)) // 4 minutes
```

<a name="calendar-dates"></a>
## 日历日期

有时只需表示日历上的某一天，例如发票到期日或用户生日。使用`time.Time`会同时记录时刻和时区，转换到用户所在时区时，11 月 20 日可能变成 11 月 19 日晚。请使用只保存年、月、日的`date.Date`：

```go
type Invoice struct {
	ID     int64      `json:"id"`
	DueOn  date.Date  `json:"due_on"`
	PaidOn *date.Date `json:"paid_on"`
}
```

要询问用户的发票是否过期，请将其日期与用户所在位置的当前日期进行比较。与`==`、`Before`、`After`比较日期，并用`DaysUntil`计算它们之间的天数，当另一个日期早时为负数：

```go
today := date.TodayIn(r, chicago)

overdue := invoice.DueOn.Before(today)
dueToday := invoice.DueOn == today
daysLeft := today.DaysUntil(invoice.DueOn)
```

要移动日期，请调用其`AddDays`、`AddMonths`或`AddYears`方法。 `AddMonths`在一个小月末停止，就像`date.AddMonths`暂时停止一样。要显示日期，请使用布局调用`Format`，针对`2026-11-20`调用`String`，或者针对字符串（例如`in 3 days`）调用`ForHumans`：

```go
invoice.DueOn.AddDays(-3)               // 2026-11-17
invoice.DueOn.Format("January 2, 2006") // November 20, 2026
invoice.DueOn.ForHumans(r)              // in 3 days
```

要获取时间的日期，请调用`date.Of(t.In(chicago))`，它会获取时间所在位置的日期。反之，例如查询某一天的订单，`invoice.DueOn.In(chicago)`返回芝加哥日期开始时的午夜。

<a name="lengths-of-time"></a>
## 时间长度

每当 Laravel 函数接受一段时间（例如缓存条目的生命周期或任务的延迟）时，请传递`time.Duration`（例如`10 * time.Minute`）。例如，此处理函数将用户计数缓存十分钟：

```go
import (
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

count, err := db.Table("users").Count(r)
if err != nil {
	return web.Fail(err)
}

err = cache.Put(r, "users:count", count, 10*time.Minute)
```

任务延迟和临时签名 URL 也通过其`Until`形式接受明确的目标时间，例如`queue.DelayUntil`和`urls.TemporarySignedRouteUntil`。

配置中的时间长度也使用`time.Duration`类型。例如，大部分应用通过`SESSION_LIFETIME`按分钟设置会话有效期。若要通过代码设置时长，请在`bootstrap/app.go`里选项的`Configure`函数中修改相应字段：

```go
func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Session.Lifetime = 2 * time.Hour
		},
		// ...
	}
}
```

如需了解更多信息，请查看配置指南的[改变 Laravel 的配置](configuration.md#changing-laravels-configuration)部分。

<a name="parsing-dates"></a>
## 解析日期

当日期以文本形式从表单、API 或文件到达时，使用`time.Parse`和布局来解析它们。对于没有 UTC 偏移量的写入时间，请使用`time.ParseInLocation`和写入文本的位置。对于日历日期，请使用`date.Parse`：

```go
publishedAt, err := time.Parse(time.RFC3339, "2026-10-05T19:30:00Z")
meetingAt, err := time.ParseInLocation("01/02/2006 3:04 PM", "10/05/2026 2:30 PM", chicago)
dueOn, err := date.Parse("2026-10-05")
```

要根据日历部分构建时间，例如安排在芝加哥下午 2:30 举行的会议，请使用`time.Date`：

```go
meeting := time.Date(2026, time.October, 5, 14, 30, 0, 0, chicago)
```

请求将[绑定](requests.md#retrieving-input)直接输入到这些类型中：`time.Time`字段读取带有 UTC 偏移量的时间戳，例如`2026-10-05T19:30:00Z`，`date.Date`字段读取日期，例如`2026-10-05`。在经过验证的表单中，[日期规则](validation.md#dates-and-times)检查字段的文本：`Date`表示日历日期，`DateTime`表示时间戳，`DateFormat`表示您自己的布局中的文本，然后使用`time.ParseInLocation`进行解析。

<a name="storing-dates"></a>
## 存储日期

将帖子的`created_at`等时刻存储为`time.Time`，并在显示时将其转换为用户的位置。 `time.Time`字段映射到由[`Timestamps()`](schema.md#column-types)和`SoftDeletes()`创建的列（UTC），`date.Date`字段映射到`date`列。可能为NULL的列，如`published_at`，是一个指针，读NULL为`nil`：

```go
type Post struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	PublishedOn *date.Date `json:"published_on"`
	CreatedAt   time.Time  `json:"created_at"`
}

recent, err := model.Query[models.Post]().
	Where("created_at", ">", date.Now(r).AddDate(0, 0, -7)).
	Get(r)
```

默认情况下，Laravel 以微秒精度存储时间，并在将传出时间写入数据库之前将其截断为该精度。您可以用`DB_TIME_PRECISION`更改此设置。要了解更多信息，请查看数据库指南的[时间精度](database.md#time-precision)部分。

`time.Time`编码为 JSON 作为 RFC 3339 文本，例如`"2026-10-05T19:30:00Z"`，因此它通过 JSON 和[Inertia](inertia.md)属性进行往返。要了解每个数据库如何存储日期和时间，请查看数据库指南的[日期、时间和小数](database.md#dates-times-and-decimals)部分。

<a name="testing"></a>
## 测试

要测试依赖于时间的代码，例如[比较日期](#comparing-dates)中的试用，请使用测试客户端的`Travel`方法将应用程序的时钟向前移动，而不是等待：

```go
package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardRedirectsToBillingAfterTheTrial(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Travel(31 * 24 * time.Hour)

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/billing")
}
```

对于其他时钟方法，例如`TravelTo`和`Freeze`，以及时间如何在走完后保持静止的详细信息，请查看测试指南的[时间旅行](testing.md#time-travel)部分。
