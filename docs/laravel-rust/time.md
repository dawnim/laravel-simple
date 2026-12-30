# 日期与时间

- [简介](#introduction)
- [当前时间](#the-current-time)
    - [时区](#timezones)
- [设置日期格式](#formatting-dates)
    - [视图中的日期](#dates-in-views)
- [日期算术](#date-arithmetic)
    - [比较日期](#comparing-dates)
    - [日期之间的时间](#the-time-between-dates)
- [时间长度](#lengths-of-time)
- [解析日期](#parsing-dates)
- [存储日期](#storing-and-serializing-dates)
- [测试](#testing)

<a name="introduction"></a>
## 简介

Web 应用经常处理日期和时间戳，例如显示帖子发布时间，或判断邀请和试用期是否到期。Laravel 以`laravel::time`重新导出日期时间库[Jiff](https://docs.rs/jiff)，无须另加依赖。Jiff 支持时区转换、夏令时切换和按日历计算日期（例如，1 月 31 日加一个月会得到 2 月最后一天）。

大多数应用程序代码适用于三种类型：

| 类型 | 用它来 |
| --- | --- |
| `ZonedDateTime` | 带时区的时间点，用于格式化和日历运算（`laravel::now()`返回该类型的值）。 |
| `Timestamp` | 与时区无关的即时，非常适合数据库存储和比较。 |
| `civil::Date` | 没有时间的日历日期，例如生日。 |

`laravel::time`中的`Dates`trait为所有三种类型添加了`is_past`、`plus`、`minus`、`diff_in_days`和`format`等便利助手，并包含在[预导入模块](prelude.md)中。

<a name="the-current-time"></a>
## 当前时间

`laravel::now()`将当前时间返回为 UTC 格式的`ZonedDateTime`。您可以在应用程序中的任何位置调用它，例如在处理函数或任务中：

```rust
let now = laravel::now();

now.year();          // 2026
now.date();          // 2026-10-05
now.weekday();       // Monday
```

总是用`laravel::now()`读取时间，而不是Jiff的`ZonedDateTime::now()`或标准库的`SystemTime::now()`，这样你的[测试](#testing)就可以移动时钟。对于没有时间的今天日期，调用`laravel::time::today()`，它返回 UTC 格式的`civil::Date`。

<a name="timezones"></a>
### 时区

Laravel 没有应用程序范围的时区设置。其时钟、测试中的时间旅行、[计划任务](scheduling.md#timezones)均使用UTC。在计算和存储日期时，将日期保留为 UTC 格式，并在向用户显示当地时间时使用`in_tz`进行转换：

```rust
let chicago = laravel::now().in_tz("America/Chicago")?;
```

Jiff 包含 IANA 时区数据库，因此即使在未安装时区数据库的服务器上，诸如`America/Chicago`之类的名称也可以使用。

<a name="formatting-dates"></a>
## 设置日期格式

要显示日期，请使用`strftime`的`%`指令调用`format`：

```rust
use laravel::time::Dates;

let now = laravel::now();

now.format("%B %-d, %Y");        // October 5, 2026
now.format("%b %-d, %H:%M");     // Oct 5, 14:30
now.format("%A, %-I:%M %p");     // Monday, 2:30 PM
now.format("%Y-%m-%d");          // 2026-10-05
```

Jiff 的文档列出了[每一项指令](https://docs.rs/jiff/latest/jiff/fmt/strtime/)。 `format`对无效格式感到panic，因此请通过测试覆盖您编写的格式。 `Timestamp`的格式为UTC，因此请先用`in_tz`转换以显示用户的当地时间。

<a name="dates-in-views"></a>
### 视图中的日期

在[模板](templates.md)中，`date`过滤器使用相同的指令格式化日期，`for_humans`过滤器格式化与Rust中的[`for_humans`](#the-time-between-dates)匹配的相对时间字符串。如果没有格式，`date`会像`October 5, 2026`一样呈现日期。除非您通过`tz`，否则日期显示为 UTC：

```html
<time datetime="{{ post.created_at }}">{{ post.created_at|date }}</time>   {# October 5, 2026 #}
{{ post.created_at|date("%b %-d, %H:%M") }}                               {# Oct 5, 14:30 #}
{{ post.created_at|date(tz="America/Chicago") }}                          {# October 5, 2026 #}
{{ post.created_at|for_humans }}                                           {# 3 minutes ago #}
```

<a name="date-arithmetic"></a>
## 日期算术

要查找一周后或三天前的日期，请使用跨度调用`plus`或`minus`。每个都返回一个新日期并保留原始日期。 `ToSpan`，预导入模块也导入了它，从任何单位的整数构建跨度：

```rust
use laravel::time::{Dates, ToSpan};

let now = laravel::now();

now.plus(1.week());
now.minus(3.days());
now.plus(2.hours().minutes(30));
now.plus(1.month());   // A month after January 31 is February 28
```

天、周和月遵循日期的时区，因此在夏令时更改中添加一天可以保留一天中的同一时间。对于用户输入的范围，请使用 Jiff 的`checked_add`和`checked_sub`，当计算的日期超出 -9999 到 9999 的范围时，它们会返回错误而不是panic。

要将日期移动到一段时间的开始或结束位置，例如计算今天下的订单，请使用这些 Jiff 方法。每个返回一个`Result`：

```rust
use laravel::time::Unit;

now.start_of_day()?;
now.end_of_day()?;
now.first_of_month()?;
now.last_of_month()?;
now.round(Unit::Minute)?;
```

<a name="comparing-dates"></a>
### 比较日期

要检查某一日期是否已过，请使用`is_past`，或对于尚未到来的日期使用`is_future`。两者均与`laravel::now()`进行比较。 30 天试用期结束后，此处理函数会将用户发送到计费页面：

```rust
use laravel::prelude::*;

pub async fn show(user: Authenticated<User>) -> laravel::Result<Response> {
    if user.created_at.plus(30.days()).is_past() {
        return Ok(Redirect::to("/billing").into_response());
    }

    Ok(view("dashboard", data! { name => &user.name }).into_response())
}
```

其他检查为`is_today`、`is_tomorrow`、`is_yesterday`、`is_weekend`、`is_weekday`。他们使用`ZonedDateTime`自己的时区，并为`Timestamp`使用UTC。 UTC 午夜刚过，芝加哥仍是昨天，因此在询问用户的日期之前先转换日期：

```rust
user.created_at.in_tz("America/Chicago")?.is_today();
```

要比较两个日期，请使用`<`和`==`或`is_same_day`和`is_between`等运算符（`is_between`包括两个端点）：

```rust
let starts_at = laravel::now();
let ends_at = starts_at.plus(7.days());

if invoice.paid_at < invoice.due_at {
    // Paid before the due date...
}

if event.starts_at.is_same_day(&event.ends_at) {
    // Single-day event...
}

if laravel::now().is_between(&starts_at, &ends_at) {
    // Promotion is currently active...
}
```

<a name="the-time-between-dates"></a>
### 日期之间的时间

要显示试用期还剩多少天，请计算直到以`diff_in_days`结束为止的总天数。 `diff_in_hours`、`diff_in_minutes`、`diff_in_seconds`计算其他单位。当另一个日期更早时，结果为负：

```rust
let trial_ends_at = user.created_at.plus(30.days());

let days_left = laravel::now().timestamp().diff_in_days(&trial_ends_at);
```

对于跨多个单位的跨度，例如 2 小时 30 分钟，请使用 Jiff 的`until`和`since`。当你想指定跨度中的最大单位时，传递`(Unit, &date)`元组：

```rust
use laravel::time::Unit;

let elapsed = finished_at.since(&started_at)?;

elapsed.get_hours();    // 2
elapsed.get_minutes();  // 30

let remaining = laravel::now().until((Unit::Day, &deadline))?;

remaining.get_days();   // 4
remaining.get_hours();  // 6
```

`for_humans`将日期格式化为人类可读的相对字符串：

```rust
user.created_at.for_humans();                   // 3 minutes ago
user.created_at.plus(30.days()).for_humans();   // in 4 weeks
laravel::time::today().for_humans();            // today
```

在表格或活动提要中，使用`compact_for_humans`缩短单位，同时保留`ago`或`in`：

```rust
user.created_at.compact_for_humans();   // 3m ago
```

<a name="lengths-of-time"></a>
## 时间长度

每当 Laravel API 接受持续时间（例如缓存 TTL 或任务延迟）时，请传递一个类似于`10.minutes()`的跨度。例如，这将用户计数缓存十分钟：

```rust
use laravel::cache;
use laravel::time::ToSpan;

let count = User::query().count().await?;

cache::put("users:count", count, 10.minutes()).await?;
```

任务延迟和临时 URL 过期也接受明确的目标日期，例如`laravel::now().end_of_day()?`。

当 Laravel 存储或公开配置的持续时间（例如您的会话生命周期）时，它使用`ExactDuration`。您可以将其直接与跨度（例如`lifetime > 1.hour()`）进行比较，并且对于标准库或第三方API，它会取消引用`std::time::Duration`。要在[配置](configuration.md)中分配一个，请在`src/app.rs`中的跨度上调用`.into()`：

```rust
Application::configure()
    .with_config(|config, _| {
        config.session.lifetime = 2.hours().into();
    })
```

<a name="parsing-dates"></a>
## 解析日期

当日期以字符串形式从表单、API 或文件到达时，使用目标类型调用`parse`：

```rust
use laravel::time::{Timestamp, ZonedDateTime, civil};

let timestamp: Timestamp = "2026-10-05T19:30:00Z".parse()?;
let zoned: ZonedDateTime = "2026-10-05T14:30:00-05:00[America/Chicago]".parse()?;
let date: civil::Date = "2026-10-05".parse()?;
```

要从各个日历组件构建日期，例如安排在芝加哥下午 2:30 举行的会议，请从`civil::date`开始：

```rust
let meeting = civil::date(2026, 10, 5).at(14, 30, 0, 0).in_tz("America/Chicago")?;
```

请求[输入](requests.md#retrieving-input)直接反序列化为这些类型。在[验证表单](validation.md#calendar-dates)中，`civil::Date`字段验证日历日期，`Timestamp`字段验证[带有 UTC 偏移量的时间戳](validation.md#date-times)。对于自定义格式，将[`date_format`](validation.md#date-formats)应用于`String`字段并用`civil::Date::strptime("%d/%m/%Y", &input)?`解析。

<a name="storing-and-serializing-dates"></a>
## 存储日期

将帖子的`created_at`等瞬间存储为`Timestamp`，并在针对用户本地时区进行格式化时将其转换为`ZonedDateTime`。 `Timestamp`映射到[`timestamps()`](schema.md#column-types)和`soft_deletes()`创建的列，而`civil::Date`映射到`date`列：

```rust
use laravel::db;
use laravel::time::{Timestamp, civil::Date};

#[derive(db::FromRow)]
pub struct Post {
    pub title: String,
    pub published_on: Option<Date>,
    pub created_at: Timestamp,
}

let recent: Vec<Post> = db::table("posts")
    .filter(db::col("created_at").gt(laravel::now().minus(7.days()).timestamp()))
    .get()
    .await?;
```

默认情况下，Laravel 以微秒精度（6 个小数位）存储时间戳，并在将输出值写入数据库之前将其截断为该精度。您可以通过`DB_TIME_PRECISION`自定义；详见数据库指南[时间精度](database.md#time-precision)。

Jiff 的类型支持Serde。 `Timestamp`序列化为 RFC 3339 文本，例如`"2026-10-05T19:30:00Z"`，因此它通过 JSON 和[Inertia](inertia.md)属性进行往返。要了解每个数据库引擎如何存储日期和时间戳，请查看数据库指南中的[日期和时间戳](database.md#dates-and-timestamps)。

<a name="testing"></a>
## 测试

要测试依赖于时间的代码，例如[比较日期](#comparing-dates)中的试验，请用`travel`将应用程序的时钟向前移动，而不是等待：

```rust
use app::models::User;
use laravel::model::create;
use laravel::testing::prelude::*;

#[laravel::test]
async fn the_dashboard_redirects_to_billing_after_the_trial(
    app: Application,
) -> laravel::Result<()> {
    let user = create!(User {
        name: "Taylor Otwell",
        email: "taylor@laravel.com",
        password: "password",
    })
    .await?;

    app.travel(31.days());

    app.get("/dashboard").acting_as(&user).await.assert_redirect_to("/billing");

    Ok(())
}
```

有关其他时钟助手以及有关呼叫之间冻结时间的详细信息，请查看测试指南中的[时间旅行](testing.md#time-travel)。
