# 数据库

- [简介](#introduction)
- [配置](#configuration)
    - [驱动](#drivers)
    - [SQLite](#sqlite)
    - [定义更多连接](#defining-more-connections)
    - [时间精度](#time-precision)
    - [驱动程序选项](#driver-options)
    - [短期密码](#short-lived-passwords)
- [运行查询](#running-queries)
    - [执行 SELECT 查询](#running-a-select-query)
    - [运行插入、更新和删除语句](#running-insert-update-and-delete-statements)
    - [绑定值](#binding-values)
    - [将行映射到结构](#mapping-rows-to-structs)
    - [返回插入的ID](#returning-inserted-ids)
    - [JSON 列和您自己的类型](#json-columns-and-types-of-your-own)
    - [枚举、UUID 和 IP 地址](#enums-uuids-and-ip-addresses)
    - [日期、时间和小数](#dates-times-and-decimals)
    - [流式传输结果](#streaming-results)
    - [处理错误](#handling-errors)
- [事务](#transactions)
    - [处理死锁](#handling-deadlocks)
    - [提交后工作](#after-commit-work)
    - [观察事务结果](#observing-a-transaction)
    - [自己管理事务](#managing-a-transaction-yourself)
    - [事务中的并发工作](#concurrent-work-in-a-transaction)
- [使用多个数据库](#using-more-than-one-database)
    - [在运行时打开数据库](#opening-databases-at-runtime)
- [读写连接](#read-and-write-connections)
    - [防止跨请求的过时读取](#preventing-stale-reads-across-requests)
- [记录查询](#logging-queries)
- [监听查询](#listening-for-queries)
- [直接使用数据库/sql](#using-databasesql-directly)
- [测试](#testing)

<a name="introduction"></a>
## 简介

大多数 Web 应用都需要访问数据库。Laravel 基于 Go 的`database/sql`构建，原生支持 PostgreSQL、MySQL、MariaDB 和 SQLite。可以直接编写 SQL，也可以使用链式[查询构造器](queries.md)或[模型](models.md)。三种方式都通过传入的上下文找到数据库，并自动加入该上下文中的事务。

大多数应用程序的查询将通过模型和查询生成器。本指南将逐步介绍配置数据库连接、使用事务和只读副本，以及在 SQL 本身最清晰的查询时编写原始 SQL。创建和修改表参见[数据库迁移](migrations.md)。

<a name="configuration"></a>
## 配置

Laravel 从`.env`文件中读取数据库设置。在`DATABASE_URL`中设置数据库的连接字符串。新的应用程序将其指向 PostgreSQL：

```ini
DATABASE_URL=postgres://postgres@127.0.0.1/laravel
```

Laravel 从 URL 方案中选择驱动程序：`postgres://`、`mysql://`、`mariadb://`或`sqlite:`。虽然 MySQL 和 MariaDB 共享一个驱动程序，但它们的 SQL 在某些地方有所不同，因此对 MariaDB 服务器使用`mariadb://`，以便查询构建器编写 MariaDB 接受的 SQL。

<a name="drivers"></a>
### 驱动

每个数据库驱动程序都是一个自己的包，因此您的程序仅编译它使用的驱动程序。将它们列在`bootstrap/app.go`中应用程序选项的`Drivers`字段中。新应用程序列出了 PostgreSQL 驱动程序：

```go
// bootstrap/app.go
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Drivers: []db.Driver{postgres.Driver},
	}
}
```

| 套餐 | 驱动 | 数据库 |
| --- | --- | --- |
| `db/postgres` | `postgres.Driver` | PostgreSQL |
| `db/mysql` | `mysql.Driver` | MySQL 和 MariaDB |
| `db/sqlite` | `sqlite.Driver` | SQLite |

如果`DATABASE_URL`使用列表中没有驱动程序处理的方案，您的应用程序在启动时会停止，并且错误会指定要添加的驱动程序。

<a name="sqlite"></a>
### SQLite

SQLite将整个数据库保存在一个文件中，无需单独的服务器来运行，从而方便本地开发和小型应用程序。它的驱动程序是用Go编写的，因此不需要C编译器。要使用它代替 PostgreSQL，请在`bootstrap/app.go`中列出`sqlite.Driver`代替`postgres.Driver`，然后将`DATABASE_URL`指向该文件：

```ini
DATABASE_URL=sqlite:storage/database.sqlite
```

该路径是相对于您的应用程序的[基本路径](configuration.md#the-base-path)，而诸如`sqlite:///var/data/app.sqlite`之类的 URL 保存的是绝对路径。 Laravel 在第一次使用时创建该文件，前提是其目录已经存在，并打开外键约束，以便 SQLite 像其他数据库一样强制执行它们。

<a name="defining-more-connections"></a>
### 定义更多连接

当您的应用程序与多个数据库（例如单独的报告数据库）通信时，请将命名连接添加到选项的[`configure`功能](configuration.md#changing-laravels-configuration)中的`cfg.Database.Connections`，Laravel 会为您的应用程序及其测试运行该连接。从您选择的变量中读取每个连接的 URL：

```go
// bootstrap/app.go
package bootstrap

import "go.laravel.com/config"

func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Connections = map[string]config.Connection{
		"reporting": {
			URL:            env.String("REPORTING_DATABASE_URL"),
			MaxConnections: 20,
		},
	}
}
```

命名连接使用`Options.Drivers`中的驱动程序，因此请列出每个 URL 方案的驱动程序。如果连接的 URL 为空，例如当您的计算机上未设置变量时，连接上的每个查询都会失败，并出现这样的错误。

一旦你的应用程序定义了命名连接，`DB_CONNECTION`可能会将其中之一作为默认数据库来代替`DATABASE_URL`，例如在本地 SQLite 文件和 PostgreSQL 之间切换：

```ini
DB_CONNECTION=sqlite
```

默认情况下，每个连接保留最多 10 个打开连接的池。在高并发情况下，您可以将默认连接池大小提高为`DB_MAX_CONNECTIONS`，使应用程序的每个副本的总连接总数低于数据库服务器的连接限制：

```ini
DB_MAX_CONNECTIONS=25
```

对于命名连接，设置`config.Connection`的`MaxConnections`字段，如上面的`reporting`一样。 Laravel 在第一个查询时延迟打开连接，因此无法访问的数据库不会阻止您的应用程序启动。

如果每个新的池连接都需要会话设置，例如 PostgreSQL `search_path`或 SQLite `PRAGMA`，请在`cfg.Database.Init`上的`Init`中列出这些语句或命名的`config.Connection`：

```go
func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Init = []string{"set search_path to app, public"}
}
```

使用事务模式的连接池（如 PgBouncer、Neon 或 Laravel Cloud Serverless Postgres）时，不同事务会共用连接，因此请勿使用 `Init` 设置会话参数。可以在数据库角色上设置参数（如 `alter role app set search_path to app, public`），或使用直连 URL。

要在命名连接上运行查询，请参见[使用多个数据库](#using-more-than-one-database)。

> [!NOTE]
> 测试会忽略`DB_CONNECTION`，因为[`RefreshDatabase`](#testing)根据`DATABASE_URL`确定测试数据库。要在其他数据库上运行测试，请单独为本次运行设置`DATABASE_URL`，例如`DATABASE_URL=mysql://root@127.0.0.1/laravel go test ./...`。

<a name="time-precision"></a>
### 时间精度

默认情况下，每个数据库连接以微秒精度（秒的 6 位小数位）存储时间，与 PostgreSQL 和 MySQL 支持的最大精度相匹配。在查询写入`time.Time`之前，Laravel 会将其截断为连接的精度，而不是让数据库对其进行舍入，并且[模式构建器的](schema.md#column-types)时间列默认使用相同的精度。这样，在`date.Now(ctx)`处写入的行永远不会向前舍入到未来，因此查询到目前为止的记录总是能找到它。

要存储整秒，或从`0`到`6`位的任何精度，请在`.env`文件中设置`DB_TIME_PRECISION`：

```ini
DB_TIME_PRECISION=0
```

对于命名连接，在`configure`函数中设置`config.Connection`的`TimePrecision`字段，从`time.Microsecond`到`time.Second`：

```go
cfg.Database.Connections = map[string]config.Connection{
	"legacy": {
		URL:           env.String("LEGACY_DATABASE_URL"),
		TimePrecision: time.Second,
	},
}
```

在迁移中自定义具有`.Precision(n)`的列时，至少为其指定连接的精度。精度低于其连接的列会导致数据库对传入值进行舍入而不是截断它们，而精度较高的列仍然只接收截断为连接精度的值。

> [!NOTE]
> 如果您在已运行迁移的应用程序中更改`DB_TIME_PRECISION`，请编写新的迁移以使用`.Precision(n).Change()`更新现有时间列。

<a name="driver-options"></a>
### 驱动程序选项

您的数据库主机可能需要 TLS，或者您可能需要比默认值更短的连接超时。使用驱动程序读取的参数名称，将此类设置放入 URL 的查询字符串中：

```ini
# PostgreSQL
DATABASE_URL=postgres://app:secret@db.internal/app?sslmode=require

# MySQL and MariaDB
DATABASE_URL=mysql://app:secret@db.internal/app?tls=true
```

PostgreSQL采用与其`psql`工具相同的参数，例如`sslmode`和`connect_timeout`。 MySQL和MariaDB取[Go 的 MySQL 驱动程序的选项](https://github.com/go-sql-driver/mysql#parameters)，比如`tls`和`timeout`。如果您的密码包含`@`、`/`或`:`等字符，请在 URL 中对其进行百分比编码，使`p@ss`变为`p%40ss`。

<a name="short-lived-passwords"></a>
### 短期密码

有些数据库使用有时效的密码，例如 Amazon RDS 或 Aurora 的 [IAM 身份验证令牌](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/UsingWithRDS.IAMDBAuth.html)仅在 15 分钟内有效，也有密码由密钥管理服务定期轮换。此时请从 `DATABASE_URL` 中省略密码，在 `configure` 函数中为 `cfg.Database` 或具名的 `config.Connection` 设置 `Password` 回调。连接池每次建立物理连接时，都会向回调传入调用方上下文和该连接的主机、端口、用户名。

```go
// bootstrap/app.go
package bootstrap

import (
	"context"

	"go.laravel.com/config"
)

func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Password = func(
		ctx context.Context,
		req config.PasswordRequest,
	) (string, error) {
		// Retrieve the password from AWS RDS IAM auth, a secrets manager, etc...
		return fetchPassword(ctx, req.Host, req.Port, req.Username)
	}
}
```

回调只在建立连接时执行，密码过期不会影响已经登录的连接。回调接收调用方的上下文，可通过取消或超时结束等待。回调返回的错误会被包装为 `db.ErrPassword`，并使查询失败。主库和每个只读副本分别收到自己的 `config.PasswordRequest`，防止跨主机复用令牌。导出和载入数据库结构时，Laravel 也会把回调返回的密码传给 `pg_dump`、`psql`、`mysqldump` 和 `mysql`。SQLite 不使用密码登录，也不接受 `Password` 回调。

对 RDS 和 Aurora 使用 IAM 身份验证时，请在回调中签发令牌（例如调用 AWS SDK 的 `auth.BuildAuthToken`），在 `DATABASE_URL` 中省略密码，并强制启用 TLS。

```ini
DATABASE_URL=postgres://app@my-db.abc123.us-east-1.rds.amazonaws.com/app?sslmode=verify-full&sslrootcert=/etc/ssl/rds-global-bundle.pem
```

对 MySQL 或 Aurora MySQL 使用 IAM 身份验证时，除强制启用 TLS 外，还要设置 `allowCleartextPasswords=true`。可使用 `tls=true` 或已注册且包含 RDS CA 证书包的 TLS 配置。

```ini
DATABASE_URL=mysql://app@my-db.abc123.us-east-1.rds.amazonaws.com/app?tls=true&allowCleartextPasswords=true
```

<a name="running-queries"></a>
## 运行查询

连接配置完成后，您可以使用`db.Select`、`db.SelectOne`和`db.Exec`运行查询。像往常一样编写 SQL，并在值所在的位置添加`?`。 Laravel 将每个值绑定为查询参数，因此值永远无法注入 SQL。该处理函数通过 URL 中的 ID 查找用户，如果没有该用户，则返回`404`：

```go
// handlers/users/users.go
package users

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}

	type userSummary struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	user, err := db.SelectOne[userSummary](r, "select id, name from users where id = ?", id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}
```

`?`适用于每个数据库。在 PostgreSQL 上，Laravel 在发送查询之前对占位符`$1`、`$2`等进行编号，这就是您将在错误和日志中看到的内容。

第一个参数是`context.Context`，承载您的应用程序，`db`通过它找到您的数据库。在处理函数中，传递请求，因此查询也会在[请求结束](context.md#when-a-request-ends)时停止。处理函数下面的代码采用`context.Context`代替，并用它运行查询：

```go
// orders/orders.go
package orders

import (
	"context"

	"go.laravel.com/db"
)

func Ship(ctx context.Context, id int64) error {
	_, err := db.Exec(ctx, "update orders set status = 'shipped' where id = ?", id)

	return err
}
```

处理函数呼叫`orders.Ship(r, id)`。控制台命令、队列任务、监听器和测试也会收到承载您的应用程序的上下文，因此它们也可能会调用`orders.Ship`。当调用者位于[事务](#transactions)内时，该函数的查询将加入该事务。

<a name="running-a-select-query"></a>
### 执行 SELECT 查询

要读取行，请在括号中给出`db.Select`行类型，它会返回每行的切片。 `db.SelectOne`仅返回第一行。每行按列名扫描成一个结构体，如[将行映射到结构](#mapping-rows-to-structs)所述：

```go
// users/users.go
package users

import (
	"context"

	"go.laravel.com/db"

	"app/models"
)

func Verified(ctx context.Context) ([]models.User, error) {
	return db.Select[models.User](ctx, "select * from users where email_verified_at is not null")
}
```

当查询选择单个列（例如每个用户的电子邮件地址或计数）时，每行都会扫描为纯值：

```go
emails, err := db.Select[string](ctx, "select email from users where name like ?", "T%")

count, err := db.SelectOne[int64](ctx, "select count(*) from users")
```

没有匹配行时，`Select`返回空切片，`SelectOne`则返回`*db.NotFoundError`，最终响应为`404`，详见[处理错误](#handling-errors)。如需将结果扫描到已有指针所指向的值中（例如在反射辅助函数中），`db.SelectInto`和`db.SelectOneInto`均接受指针作为目标。

当调用 MySQL 或 MariaDB 上的存储过程返回多个结果集（例如客户的详细信息及其订单）时，请使用`db.SelectSets`。它将每个结果集扫描到其列表中相同位置的切片中：

```go
var users []models.User
var orders []models.Order

err := db.SelectSets(ctx, []any{&users, &orders}, "call customer_summary(?)", 42)
```

<a name="running-insert-update-and-delete-statements"></a>
### 运行插入、更新和删除语句

使用`Exec`运行更改行的语句。它返回一个`sql.Result`，其`RowsAffected`方法返回语句更改的行数：

```go
_, err := db.Exec(ctx, "insert into users (name, email) values (?, ?)", "Taylor", "taylor@example.com")
if err != nil {
	return err
}

result, err := db.Exec(ctx, "update users set votes = 100 where name = ?", "Taylor")
if err != nil {
	return err
}

updated, err := result.RowsAffected()
```

运行不返回任何内容的语句，例如`drop table`，也返回`Exec`。要获取新行的 ID，请参见[返回插入的ID](#returning-inserted-ids)。

要运行由分号分隔的多个语句而不准备它们或绑定值，请使用`db.Unprepared`：

```go
_, err := db.Unprepared(ctx, `
	create table audit_logs (id integer primary key, message text);
	create index audit_logs_message_index on audit_logs (message);
`)
```

> [!WARNING]
> 切勿将用户输入插入`db.Unprepared`。它直接发送 SQL，无需参数绑定。

<a name="binding-values"></a>
### 绑定值

每个`?`绑定一个值，按照您传递它们的顺序。值可以是字符串、数字、`bool`、`time.Time`、`[]byte`或指向其中之一的指针，`nil`指针绑定`NULL`：

```go
var nickname *string // nil, so the column becomes NULL

_, err := db.Exec(ctx, "update users set nickname = ? where id = ?", nickname, 42)
```

要匹配列表，例如具有多个角色中任意一个的用户，请将切片包裹在`db.In`中。它为每个项目绑定一个值来代替其`?`：

```go
roles := []string{"admin", "editor"}

users, err := db.Select[models.User](ctx, "select * from users where role in (?)", db.In(roles))
```

空切片会直接返回错误，不执行查询，因为`in ()`不是合法 SQL。如果列表来自外部输入，先检查它是否为空。不使用`db.In`就传入切片时，整个切片会被绑定为一个值，大多数驱动都不接受这种用法。

<a name="inserting-many-rows"></a>
#### 插入多行

要在一条语句中插入切片，例如要导入的用户列表，请在`values`后传递`db.Rows`。 `db.Rows`为每个项目写入一个带括号的行，并按该顺序保存您命名的列。每个项目要么是一个结构体，其字段映射到如[将行映射到结构](#mapping-rows-to-structs)描述的列，要么是`db.Values`：

```go
type NewUser struct {
	Name  string
	Email string
}

users := []NewUser{
	{Name: "Taylor", Email: "taylor@example.com"},
	{Name: "Jess", Email: "jess@example.com"},
}

result, err := db.Exec(ctx, "insert into users (name, email) values ?", db.Rows(users, "name", "email"))
```

将`db.Rows`的`?`直接放在`values`后面，不要用括号括起来。每行的每一列都是一个参数，PostgreSQL 和 MySQL 在一个查询中允许 65,535 个参数，而 SQLite 允许 32,766 个。成块插入更大的切片。

<a name="mapping-rows-to-structs"></a>
### 将行映射到结构

大多数查询将行读入您自己的结构中。 Laravel 将每个字段与字段名称以蛇形命名的列进行匹配，因此`CreatedAt`读取`created_at`，`UserID`读取`user_id`。 `db`标签命名另一列，`db:"-"`跳过该字段。给一个可能是`NULL`的列一个指针字段，对于`NULL`来说是`nil`：

```go
type Subscriber struct {
	ID          int64      `json:"id"`
	Email       string     `json:"email" db:"email_address"`
	Nickname    *string    `json:"nickname"`
	GitHubLogin string     `json:"github_login" db:"github_login"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	Unread      int        `json:"unread" db:"-"`
}

subscribers, err := db.Select[Subscriber](ctx, "select * from subscribers order by id")
```

注意 Go 在单词中大写的名称：`GitHubLogin`读作`git_hub_login`，除非标签说`github_login`。 `db`和`json`标签是分开的，因此作为 JSON 返回的结构需要这两个标签。

映射忽略额外的列。非指针字段中的`NULL`会返回错误。当[模型](models.md)或[查询构造器](queries.md)查询读取每一列时，没有列的字段也会出错，因此拼写错误的标签会失败并显示`db: subscribers has no column git_hub_login for Subscriber.GitHubLogin`。用`db:"-"`标记不是列的字段，如示例中对`Unread`所做的那样。

当多个表共享列时，例如`created_at`和`updated_at`，您可以将这些字段放在自己的结构体中并嵌入它。嵌入结构的字段映射到列，就像外部结构声明它们一样：

```go
type Timestamps struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Post struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Timestamps
}
```

<a name="returning-inserted-ids"></a>
### 返回插入的ID

插入后，您通常需要新行的 ID，例如重定向到显示它的页面。查询构建器的[`InsertGetID`](queries.md#inserts)在每个数据库上返回它。在 PostgreSQL、SQLite 和 MariaDB 上的原始 SQL 中，编写`returning`子句并使用`SelectOne`读取 ID：

```go
id, err := db.SelectOne[int64](ctx, "insert into users (name) values (?) returning id", "Taylor")
```

MySQL不支持`returning`。用`Exec`运行插入，用`sql.Result`的`LastInsertId`方法读取自增ID，适用于MySQL、MariaDB、SQLite：

```go
result, err := db.Exec(ctx, "insert into users (name) values (?)", "Taylor")
if err != nil {
	return err
}

id, err := result.LastInsertId()
```

要从插入、更新或删除中获取整行，包括数据库填写的默认值和键，请使用查询构建器的`InsertReturning`、`UpdateReturning`或`DeleteReturning`方法（在 PostgreSQL、SQLite 上支持，对于插入和删除，MariaDB 支持）。

<a name="json-columns-and-types-of-your-own"></a>
### JSON 列和您自己的类型

某些数据具有形状但没有自己的列，例如用户的通知首选项。将其存储在`json`列中，并将其字段声明为其所持有的 Go 类型的`db.JSON`：

```go
import "go.laravel.com/db"

type Preferences struct {
	Theme         string `json:"theme"`
	Notifications bool   `json:"notifications"`
}

type User struct {
	ID          int64                 `json:"id"`
	Roles       db.JSON[[]string]     `json:"roles"`
	Preferences *db.JSON[Preferences] `json:"preferences"`
}
```

`db.JSON`在字段`V`中保存其值，就像标准库的`sql.Null`一样。用`db.NewJSON`包裹值，将它们像字符串或数字一样绑定在查询中，并在扫描行后读取`V`：

```go
preferences := db.NewJSON(Preferences{Theme: "dark", Notifications: true})

_, err := db.Exec(ctx, "update users set preferences = ? where id = ?", preferences, 42)

user, err := db.SelectOne[User](ctx, "select id, roles, preferences from users where id = ?", 42)

theme := user.Preferences.V.Theme
```

将可为空列的字段声明为指针，如`*db.JSON[Preferences]`，为`NULL`为`nil`。当您以 JSON 形式返回用户时，`db.JSON`字段将编码为它所保存的值，例如`"roles": ["admin", "billing"]`，而不是编码为带有`V`键的对象。要按文档内的键进行过滤，例如主题为深色的每个用户，请查看[JSON 列](queries.md#json-columns)上的查询构建器部分。

对于自定义转换，例如将品牌颜色存储为`#ff2d20`等文本，请为您的类型提供`Value`方法，该方法返回要写入的内容，以及`Scan`方法，该方法读回该列。这些是标准库的`driver.Valuer`和`sql.Scanner`接口：

```go
import (
	"database/sql/driver"
	"fmt"
)

type Color struct {
	R, G, B uint8
}

func (c Color) Value() (driver.Value, error) {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), nil
}

func (c *Color) Scan(src any) error {
	var text string
	switch src := src.(type) {
	case string:
		text = src
	case []byte:
		text = string(src)
	default:
		return fmt.Errorf("color: can't scan a %T", src)
	}

	_, err := fmt.Sscanf(text, "#%02x%02x%02x", &c.R, &c.G, &c.B)

	return err
}
```

`Scan`接受字符串和字节，因为某些驱动程序以字符串形式返回文本列，而另一些驱动程序则以字节形式返回文本列。

<a name="enums-uuids-and-ip-addresses"></a>
### 枚举、UUID 和 IP 地址

要存储几个固定值之一（例如帖子的状态），请为每个值声明一个带有常量的字符串类型。字符串类型作为它所保存的字符串进行绑定和扫描，因此它不需要自己的方法：

```go
type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
)

_, err := db.Exec(ctx, "update posts set status = ? where id = ?", Published, 42)
```

对于 UUID，使用标准库的`uuid.UUID`，对于 IP 地址，使用`netip.Addr`。 Laravel 将每一项写入文本，例如`203.0.113.7`，然后在每个数据库上将文本读回到类型中。模式构建器的[`UUID`、`IPAddress`列](schema.md#column-types)包含该文本：

```go
import (
	"context"
	"net/netip"
	"uuid"

	"go.laravel.com/db"
)

func RecordLogin(ctx context.Context, userID int64, ip netip.Addr) error {
	_, err := db.Exec(ctx,
		"insert into logins (id, user_id, ip_address) values (?, ?, ?)",
		uuid.NewV7(), userID, ip,
	)

	return err
}
```

任何具有`MarshalText`和`UnmarshalText`方法的类型也可以作为文本写入和读取，除非它是字符串、数字或布尔值，或者它具有`Value`和`Scan`方法。读取`UnmarshalText`拒绝的值会返回错误。可为空的列需要一个指针字段，例如`*netip.Addr`。

<a name="dates-times-and-decimals"></a>
### 日期、时间和小数

将时刻（例如支付订单的时间）存储为`time.Time`，将没有时间的日历日期（例如订单发货的日期）存储为[`date.Date`](time.md#calendar-dates)。可为空的列需要一个指针字段，如`*time.Time`：

```go
import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type Order struct {
	ID      int64      `json:"id"`
	ShipsOn date.Date  `json:"ships_on"`
	PaidAt  *time.Time `json:"paid_at"`
}

func MarkPaid(ctx context.Context, id int64) (Order, error) {
	_, err := db.Exec(ctx, "update orders set paid_at = ? where id = ?", date.Now(ctx), id)
	if err != nil {
		return Order{}, err
	}

	return db.SelectOne[Order](ctx, "select id, ships_on, paid_at from orders where id = ?", id)
}
```

| 围棋型 | 它包含什么 | PostgreSQL | MySQL | SQLite |
| --- | --- | --- | --- | --- |
| `date.Date` | 日历日期 | `date` | `DATE` | 文字 |
| `time.Time` | 一会儿 | `timestamptz`或`timestamp` | `TIMESTAMP`或`DATETIME` | 文字 |

Laravel 在 UTC 中写入每个`time.Time`，无论其位置如何，并以 UTC 读取时间，因此`time.Time`字段读取每个数据库上模式构建器的`Timestamps()`列，即使其中一些列没有时区。

对于精确的小数，例如价格或帐户余额，请使用`numeric.Decimal`而不是`float64`，因为四舍五入：`0.1 + 0.2`是`0.30000000000000004`。例如，此函数将运费添加到订单总额中：

```go
import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func AddShipping(ctx context.Context, id int64) error {
	total, err := db.SelectOne[numeric.Decimal](ctx, "select total from orders where id = ?", id)
	if err != nil {
		return err
	}

	total = total.Add(numeric.MustParse("4.99"))
	_, err = db.Exec(ctx, "update orders set total = ? where id = ?", total, id)

	return err
}
```

`Add`、`Sub` 和 `Mul` 执行精确运算。`Div` 和 `Round` 按指定位数舍入，正好在中点时向远离零的方向取值。不能用 `==` 比较小数，请使用 `Equal` 或 `Cmp`，它们会将 `1.5` 和 `1.50` 视为相等。允许空值的列应使用 `*numeric.Decimal` 字段。`Decimal` 编码为 JSON 字符串（如 `"149.99"`），使 JavaScript 客户端可以保留所有数字。

`Decimal`映射到`decimal`列，模式构建器使用`table.Decimal`创建该列。使用`numeric.Parse`而不是浮点数从文本中解析小数，因此它们保留了每个数字。由于 SQLite 没有精确的小数类型，并将`decimal`列的小数存储为浮点数，该浮点数大约包含 15 位数字，因此在 SQLite 的文本列中存储更高精度的小数。

<a name="streaming-results"></a>
### 流式传输结果

`Select`立即将每个匹配行加载到内存中，这在处理大型表（例如完整订户列表）时可能会耗尽内存。要一次处理一行，范围超过`db.Cursor`，这会将每一行扫描为数据库发送时您命名的类型：

```go
for subscriber, err := range db.Cursor[Subscriber](ctx, "select * from subscribers order by id") {
	if err != nil {
		return err
	}

	// Send the newsletter...
}
```

游标会一直保持与池的连接，直到循环结束，因此请将缓慢的工作排除在循环之外。要随时更新行，请使用查询构建器的[`LazyByID`](queries.md#chunking-and-streaming)，它一次读取一页行。

<a name="handling-errors"></a>
### 处理错误

失败的查询返回`*db.QueryError`，因此将其从处理函数传递给`web.Fail`会产生`500`响应并报告错误。错误消息包括数据库错误和 SQL，但省略了绑定值，因此密码和令牌不会出现在日志中。

两种失败通常需要与`500`不同的答案：

- 当`SelectOne`找不到行时，它返回`*db.NotFoundError`，后者响应`404`，因此显示记录的处理函数不需要自己检查。要自行处理缺失行，请选中`db.IsNotFound(err)`，它同时匹配`*db.NotFoundError`和`sql.ErrNoRows`。
- 当写入破坏唯一索引时，例如具有相同电子邮件地址的第二个帐户，`db.IsUniqueViolation(err)`会报告它。

例如，此处理函数通过电子邮件地址订阅新闻通讯。当地址已经被订阅时，它会向用户显示验证错误而不是`500`：

```go
// handlers/subscribers/subscribers.go
package subscribers

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Subscribe struct {
	Email string `json:"email"`
}

func (f *Subscribe) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Subscribe]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Exec(r, "insert into subscribers (email_address) values (?)", form.Email)
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "That email address is already subscribed.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "You're subscribed!")
}
```

为了对 PostgreSQL、MySQL、MariaDB 和 SQLite 中的其他常见数据库错误进行分类，`db.FailureOf(err)`返回失败类型：

| 失败 | 火柴 |
| --- | --- |
| `db.UniqueViolation` | 违反唯一或主键约束 |
| `db.ForeignKeyViolation` | 违反外键约束 |
| `db.CheckViolation` | [检查约束](schema.md#check-constraints)违规 |
| `db.Deadlock`, `db.LockTimeout` | 数据库取消的事务，或放弃等待锁的语句 |
| `db.ConnectionFailure`, `db.MissingDatabase` | 无法打开的连接或不存在的数据库 |
| `db.LostConnection` | 连接断开、服务器重新启动或主节点故障转移现在拒绝写入 |
| `db.InvalidValue` | 列的类型无法容纳的值 |

<a name="transactions"></a>
## 事务

在两个账户间转账时，两次余额更新必须同时成功或同时失败。使用 `db.Transaction` 在数据库事务中运行函数。函数返回 `nil` 时，Laravel 会尝试提交事务。函数返回错误或发生 panic 时，Laravel 会回滚事务。函数接收的上下文携带当前事务，使用它执行的每条查询都会加入该事务。

```go
// accounts/accounts.go
package accounts

import (
	"context"

	"go.laravel.com/db"
)

func Transfer(ctx context.Context, from, to, amount int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update accounts set balance = balance - ? where id = ?", amount, from)
		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, "update accounts set balance = balance + ? where id = ?", amount, to)

		return err
	})
}
```

`Transaction`按原样返回函数的错误，所以里面的`*db.NotFoundError`仍然响应`404`，`errors.Is`仍然匹配你自己的错误。当事务产生值时，使用`db.TransactionValue`（或`db.TransactionValueWithAttempts`），这样就不需要在闭包之外声明变量：

```go
order, err := db.TransactionValue(r, func(ctx context.Context) (models.Order, error) {
	return createOrder(ctx, form)
})
```

要在命名连接上运行事务，请将`Transaction`或`TransactionValue`传递[`db.Connection`](#using-more-than-one-database)返回的上下文。

在函数内部，与其上下文一起运行的所有内容都会加入事务：原始查询、[查询构造器](queries.md)、[模型](models.md)写入及其钩子、[模型工厂](factories.md)、[`Unique`和`Exists`](validation.md#database-records)验证规则以及您将上下文传递给的任何函数。当缓存位于同一个数据库上时，也写入[数据库缓存存储](cache.md#the-database-store)连接它。

使用已处于事务中的上下文调用 `db.Transaction` 会创建保存点。内层函数返回错误时，Laravel 只回滚内层的写入。但在发生[死锁](#handling-deadlocks)时，MySQL 和 MariaDB 会回滚整个事务。此时即使函数返回 `nil`，后续查询和 `db.Transaction` 仍会返回死锁错误。

一些查询在事务中的行为有所不同：

- 您自己启动并在`Transaction`返回后查询的 Goroutine 将失败并返回`db.ErrTransactionEnded`，因为事务已消失。等待函数内部的工作，或者交给goroutine`db.Outside(ctx)`。
- 要编写必须在回滚后幸存的内容，例如支付尝试失败的记录，请使用`db.Outside(ctx)`运行它，这将返回其查询在事务之外运行的上下文的副本。在允许一次一个事务写入的 SQLite 上，请在事务开始之前或结束之后进行此类写入，因为它们会等待事务的锁。
- [`db.Cursor`](#streaming-results)循环内的查询失败并返回`db.ErrCursorOpen`，因为游标保留了事务的连接。先读带`Select`的行。
- MySQL 和 MariaDB 在运行更改表的语句（例如`create table`）时提交事务，因此请将架构更改排除在事务之外。

<a name="handling-deadlocks"></a>
### 处理死锁

高并发下，两个事务可能会发生死锁，数据库取消其中一个事务。 `TransactionWithAttempts`当发生死锁或锁等待超时时再次运行该函数，最多达到您尝试的总次数：

```go
err := db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
	_, err := db.Exec(ctx, "update accounts set balance = balance + 1 where id = ?", 42)

	return err
})
```

其他错误（例如独特的违规）不会重试。将不能运行两次的副作用（例如发送电子邮件）保留在函数之外，并保留它们直到用[`AfterCommit`](#after-commit-work)提交。

<a name="after-commit-work"></a>
### 提交后工作

有些工作只有在提交其描述的数据后才应进行，例如通过电子邮件发送订单收据。 `db.AfterCommit`可以在事务内的任何位置工作的寄存器，无需传递事务。此函数记录订单，并在订单提交后发送收据：

```go
import (
	"context"

	"go.laravel.com/db"

	"app/store"
)

func PlaceOrder(ctx context.Context, email string, total int64) error {
	_, err := db.Exec(ctx, "insert into orders (email, total) values (?, ?)", email, total)
	if err != nil {
		return err
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return store.SendReceipt(ctx, email, total)
	})
}

err := db.Transaction(ctx, func(ctx context.Context) error {
	return PlaceOrder(ctx, "taylor@example.com", 4999)
})
```

这里`app/store`代表你自己的一个包。当没有事务处于活动状态时，该函数立即运行。如果事务回滚，Laravel 会丢弃它。在保存点内，该函数等待直到最外面的事务提交。

如果保留的函数失败，则数据已提交，因此调用者无法撤消任何操作。 `Transaction`[报告](errors.md#reporting-and-carrying-on)错误为`*db.AfterCommitError`并返回`nil`，并且失败后保留的函数不运行。

保留的函数驻留在内存中，因此如果进程在运行之前停止，它们就会丢失。为了持久的后续工作，请改为[派发队列任务](queues.md#jobs-and-database-transactions)。使用事务中的上下文调度的任务和[事件](events.md#database-transactions)会自动等待提交。

<a name="observing-a-transaction"></a>
### 观察事务结果

记录指标或审计日志时，有时需要知道事务最终提交还是回滚。在事务内调用 `db.ObserveTransaction(ctx)` 即可获取 `*db.TransactionObserver`，供[后台任务](tasks.md#background-work)等待结果。将 `db.Outside(ctx)` 传给 `laravel.Background`，可以让后台 goroutine 立即启动，无需等待事务提交。

```go
// orders/metrics.go
package orders

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/db"
)

func TrackOrderOutcome(ctx context.Context, orderID int64) {
	observer, ok := db.ObserveTransaction(ctx)
	if !ok {
		return
	}

	laravel.Background(db.Outside(ctx), func(ctx context.Context) error {
		outcome, err := observer.Wait(ctx)
		if err != nil {
			return err
		}

		switch outcome {
		case db.TransactionCommitted:
			slog.InfoContext(ctx, "Order committed", "order_id", orderID)
		case db.TransactionRolledBack:
			slog.WarnContext(ctx, "Order rolled back", "order_id", orderID)
		case db.TransactionUnknown:
			slog.WarnContext(ctx, "Order outcome unknown", "order_id", orderID)
		}

		return nil
	})
}
```

在事务外调用 `db.ObserveTransaction(ctx)` 会返回 `(nil, false)`。如果[自行管理事务](#managing-a-transaction-yourself)，可以直接调用 `tx.Observe()`。

`observer.Wait(ctx)` 一直等待，直到事务结束且连接归还连接池，或者 `ctx` 被取消。最外层事务提交时返回 `db.TransactionCommitted`，回滚时返回 `db.TransactionRolledBack`，若数据库回复 `COMMIT` 前连接已断开，则返回 `db.TransactionUnknown`。请勿在被观察的事务内部调用 `observer.Wait`，否则回调无法返回，事务也无法结束。

若想直接检查事务是否结束而无需等待，请调用 `observer.Outcome()`。

```go
if outcome, ok := observer.Outcome(); ok {
	// The transaction has already finished...
}
```

也可以用 `select` 监听 `observer.Done()`。事务结束且连接归还连接池后，该通道会关闭。

<a name="managing-a-transaction-yourself"></a>
### 自己管理事务

`db.Transaction`为您提交和回滚，这对于大多数代码来说是正确的选择。当您需要自己决定何时提交或回滚时，请在`db.From`返回的`*db.DB`上调用`Begin`，然后在`Begin`返回的事务上调用`Commit`或`Rollback`。回滚已提交的事务不会执行任何操作，因此将`Rollback`推迟到`Begin`之后，任何提前返回都会回滚事务：

```go
tx, err := db.From(ctx).Begin(ctx)
if err != nil {
	return err
}
defer tx.Rollback(ctx)

if _, err := tx.Exec(ctx, "insert into notes (body) values ('Keep this note')"); err != nil {
	return err
}

savepoint, err := tx.Begin(ctx)
if err != nil {
	return err
}

if _, err := savepoint.Exec(ctx, "insert into notes (body) values ('Discard this note')"); err != nil {
	return err
}
if err := savepoint.Rollback(ctx); err != nil {
	return err
}

return tx.Commit(ctx)
```

在事务上调用`Begin`会创建一个保存点，如示例所示。仅当您给查询构建器和模型提供`tx.Context(ctx)`时，它们才会加入事务，这将返回其查询在`tx`上运行的上下文的副本。

<a name="concurrent-work-in-a-transaction"></a>
### 事务中的并发工作

有时，事务中的工作会分成彼此不依赖的部分，例如在调用仓库服务时保留订单中每个项目的库存。事务在一个连接上运行，该连接一次运行一个查询，因此各部分的查询会轮流进行，而其他工作会同时运行。嵌套的`db.Transaction`会保持连接直到结束，因此另一部分的写入无法到达其保存点内。要在您自己的 goroutine 中运行各个部分，请为每个 goroutine 指定`db.Concurrent(ctx)`，这会将其查询标记为等待其他 goroutine 的工作：

```go
// orders/orders.go
package orders

import (
	"context"
	"errors"
	"sync"

	"go.laravel.com/db"

	"app/inventory"
	"app/models"
)

func Reserve(ctx context.Context, items []models.OrderItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		var wg sync.WaitGroup
		errs := make([]error, len(items))
		for i, item := range items {
			wg.Go(func() {
				errs[i] = inventory.Reserve(db.Concurrent(ctx), item)
			})
		}
		wg.Wait()

		return errors.Join(errs...)
	})
}
```

这里`app/inventory`代表您自己的包，其`Reserve`运行自己的查询和嵌套事务。 [`task`](tasks.md#tasks-in-a-transaction)包的函数，例如`task.Run`，为每个函数提供了`db.Concurrent`上下文。

当另一个 Goroutine 的嵌套事务处于打开状态时，没有`db.Concurrent`的 Goroutine 将失败并返回`db.ErrSavepointOpen`。在嵌套的`db.Transaction`内，使用内部函数接收的`ctx`运行查询，因为使用外部函数的`ctx`的查询会失败并出现相同的错误。

<a name="using-more-than-one-database"></a>
## 使用多个数据库

`db.Select`、`db.Exec`，其余的在您的默认数据库上运行。要在[命名连接](#defining-more-connections)上运行查询，请将上下文和连接名称传递给`db.Connection`。它返回其查询在该连接上运行的上下文的副本，因此当您为它们提供该上下文时，原始 SQL、[查询构造器](queries.md)、[模型](models.md) 和事务都会在那里运行：

```go
func Totals(r *web.Request) *web.Response {
	type regionTotal struct {
		Region string `json:"region"`
		Total  int64  `json:"total"`
	}

	reporting := db.Connection(r, "reporting")

	totals, err := db.Select[regionTotal](
		reporting,
		"select region, sum(total) as total from sales group by region",
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(totals)
}
```

名称不在`cfg.Database.Connections`中时会触发 panic，并列出可用名称。拼错名称属于代码错误，与请求本身无关。要在指定连接上运行[数据库迁移](migrations.md#choosing-a-connection)，请把连接名传给`migrate --database`。

由于 Laravel 不会跨数据库引擎转换原始 SQL，因此在编写特定于数据库的 SQL 时，您可以检查连接的`Dialect`。例如，PostgreSQL 的`like`区分大小写，因此搜索名称时使用`ilike`：

```go
query := "select * from users where name like ?"
if db.From(ctx).Dialect() == db.Postgres {
	query = "select * from users where name ilike ?"
}

users, err := db.Select[models.User](ctx, query, "tay%")
```

方言为`db.Postgres`、`db.MySQL`、`db.MariaDB`、`db.SQLite`。

<a name="opening-databases-at-runtime"></a>
### 在运行时打开数据库

某些应用程序将每个客户保存在自己的数据库中，并将每个客户的数据库 URL 存储在表中而不是配置中。用`db.Open`打开这样一个数据库，它获取 URL 和可供选择的驱动程序。 `*db.DB`的`Context`方法返回一个上下文的副本，该上下文的查询在其上运行：

```go
conn, err := db.Open(db.Config{URL: customer.DatabaseURL, MaxConnections: 5}, postgres.Driver)
if err != nil {
	return err
}

ctx = conn.Context(ctx)

unpaid, err := db.Table("invoices").WhereEq("paid", false).Count(ctx)
```

`*db.DB`是一个连接池，`db.Open`直到第一次查询才连接。打开每个客户的数据库一次，例如在您的[服务](services.md)之一保留互斥锁的映射中，然后重复使用它，因为为每个请求打开一个数据库都会使其连接保持打开状态。在`*db.DB`上调用`Close`，您不再需要关闭其池。

<a name="read-and-write-connections"></a>
## 读写连接

随着流量的增长，您可能需要发送`select`条语句来读取副本以及每次写入主数据库。列出`DB_READ_HOSTS`中副本的主机：

```ini
DATABASE_URL=postgres://app:secret@primary.internal/app
DB_READ_HOSTS=replica-1.internal,replica-2.internal:5433
```

每个副本都与`DATABASE_URL`的凭据、数据库和选项连接，并且仅更改主机。没有端口的主机，例如`replica-1.internal`，使用`DATABASE_URL`的端口。 Laravel 为每个选择随机选择一个副本。

有时，副本需要自己的凭据，例如只读用户或不同的数据库名称。对于该副本，列出其完整 URL 而不是其主机，Laravel 将使用写入的 URL。您可以将这两种形式混合在一个列表中：

```ini
DATABASE_URL=postgres://app:secret@primary.internal/app
DB_READ_HOSTS=replica-1.internal,postgres://reader:secret@replica-2.internal/app
```

如果您的提供商为主节点提供了自己的 URL，例如故障转移到新主节点的写入器端点，请将其设置为`DB_WRITE_URL`。然后写入和事务使用`DB_WRITE_URL`，而仅主机副本仍然从`DATABASE_URL`获取其凭据、数据库和选项：

```ini
DATABASE_URL=postgres://app:secret@db.internal/app
DB_WRITE_URL=postgres://app:secret@writer.db.internal/app
DB_READ_HOSTS=reader-1.db.internal,reader-2.db.internal
```

连接上的每个 URL 必须使用相同的数据库驱动程序，因此您无法将 PostgreSQL 编写器与 MySQL 副本配对。对于命名连接，请设置其`config.Connection`的`WriteURL`、`ReadHosts`和`Sticky`字段。

事务外部的选择从副本中读取，除非它用`LockForUpdate`或`SharedLock`锁定行。每个其他语句以及事务中的每个查询都使用主项：`DB_WRITE_URL`（当设置时），否则使用`DATABASE_URL`。原始查询、查询生成器和模型都遵循这些规则。

只读副本可能会短暂落后于主库。请求、队列任务或控制台命令一旦在某个连接上写入，后续通过该连接读取时默认会走主库，以确保能读到刚才写入的数据。若想继续从副本读取，可以设置 `DB_STICKY=false`，或将具名连接 `config.Connection` 的 `Sticky` 字段设为 `config.NeverSticky`。如果只希望某次查询走主库，例如读取其他请求刚刚写入的记录，可传入 `db.Writer(r)` 作为上下文。

```go
post, err := db.Table("posts").Find[models.Post](db.Writer(r), id)
```

要将请求的其余部分的每个读取发送到主数据库，请使用请求调用`db.ReadFromWriter`：

```go
db.ReadFromWriter(r)
```

<a name="preventing-stale-reads-across-requests"></a>
### 防止跨请求的过时读取

当有人编辑帖子并且浏览器再次加载它时，副本可能仍然具有旧标题。为了让副本有时间赶上，请将`PreventStaleDatabaseReads`附加到`bootstrap/app.go`中的`web`中间件组：

```go
import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(middleware.PreventStaleDatabaseReads{})
},
```

请求向默认数据库连接写入并结束后的两秒内，同一会话的后续请求会从主库读取。其他连接或其他会话的读取方式不变。执行写入的请求本身已默认从主库读取，除非设置了 `DB_STICKY=false`。

如果副本通常需要更长的时间才能赶上，请使用`middleware.PreventStaleDatabaseReads{Window: 5 * time.Second}`设置更长的窗口。中间件必须在[会话开始](session.md#interacting-with-the-session)之后运行，无论是写入路径还是读取路径。

<a name="logging-queries"></a>
## 记录查询

要查看应用程序在开发时运行的每个查询，请将`LOG_LEVEL`设置为`debug`：

```ini
LOG_LEVEL=debug
```

Laravel 然后[日志](logging.md)每个查询及其 SQL 以及花费的时间，忽略绑定值。处理函数运行的查询带有请求的 ID，因此您可以找到一个请求发出的每个查询：

```text
time=2026-11-10T14:03:27.512Z level=DEBUG msg=query sql="select * from users where id = $1" duration_ms=0.42 dialect=postgres request_id=6f1c0a9d2b3e4f5a8c7d9e0f1a2b3c4d
```

<a name="listening-for-queries"></a>
## 监听查询

要对应用程序运行的每个查询进行操作，例如报告速度较慢的查询，请在`bootstrap/app.go`中为您的选项指定`QueryListener`：

```go
// bootstrap/app.go
package bootstrap

import (
	"context"
	"log/slog"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
)

func Options() laravel.Options {
	return laravel.Options{
		// ...
		QueryListener: func(ctx context.Context, q db.ExecutedQuery) {
			if q.Duration > 500*time.Millisecond {
				slog.WarnContext(
					ctx,
					"slow query",
					"connection", q.Connection,
					"sql", q.SQL,
					"duration", q.Duration,
				)
			}
		},
	}
}
```

Laravel 在所有连接上的每次成功查询后调用监听器，包括[事务](#transactions)的开始、提交、回滚和保存点。它接收运行查询的上下文和`db.ExecutedQuery`，公开`SQL`、`Duration`、`Dialect`和`Connection`，例如`default`或`reporting`。 SQL 保留其占位符，但不保留绑定值，因此密码和令牌不会出现在日志中。监听器在查询返回之前运行（或者在返回行的查询的行关闭后），因此请保持快速。对于您自己使用`db.Open`打开的连接，请设置其`db.Config`的`Listener`字段。

<a name="using-databasesql-directly"></a>
## 直接使用数据库/sql

当你需要 Laravel 不包装的东西时，使用`database/sql`自己的方法。 `*db.DB`有`ExecContext`、`QueryContext`、`QueryRowContext`、`PrepareContext`，所以你可以将它传递给调用这些方法的库，例如[sqlc](https://sqlc.dev)生成的代码。 `db.From`返回上下文的`*db.DB`。在`db.Transaction`内，`*db.DB`是事务，因此库的查询加入事务：

```go
// sqlc generated the queries package from your SQL.
post, err := queries.New(db.From(r)).FindPost(r, id)
```

这些方法会将 SQL 原样发送给驱动。MySQL 和 SQLite 使用 `?` 作为占位符，PostgreSQL 则使用 `$1`、`$2` 等带编号的占位符。没有匹配行时，驱动返回 `sql.ErrNoRows`。如需返回 404，请使用 `errors.Is` 判断该错误，再返回 `web.Abort(http.StatusNotFound)`。

如果库需要`*sql.DB`，则`Pool`方法返回底层库。对`*sql.DB`的查询会跳过 Laravel 的查询监听器，并且永远不会加入事务，即使您在事务上调用`Pool`也是如此。

<a name="testing"></a>
## 测试

涉及数据库的测试每次都需要查询表和干净的记录。新应用程序在`tests/tests.go`中通过[`laraveltest.RefreshDatabase`](testing.md#refreshing-the-database)，因此每个测试都会获得一个在您旁边的数据库，例如由您[数据库迁移](migrations.md)构建的`laravel_test_1`，并在测试结束时回滚的事务中运行。测试的请求和您使用`client.Context()`调用的代码在该事务中运行。有关测试中数据库断言、数据填充和刷新数据库的完整概述，请查看测试指南的[测试数据库](testing.md#testing-the-database)部分。
