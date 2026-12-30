# 哈希

- [简介](#introduction)
- [配置](#configuration)
- [基本用法](#basic-usage)
    - [哈希密码](#hashing-passwords)
    - [存储哈希值](#storing-hashes)
    - [验证密码是否与哈希值匹配](#verifying-that-a-password-matches-a-hash)
    - [确定密码是否需要重新哈希](#determining-if-a-password-needs-to-be-rehashed)

<a name="introduction"></a>
## 简介

`laravel::hash`模块使用 bcrypt 对用户的密码进行哈希处理。 Bcrypt 是密码的绝佳选择，因为您可以调整哈希所需的时间，并随着硬件变得更快而提高它。对密码进行哈希处理时，速度越慢越好：每次猜测花费的时间越长，攻击者破解被盗哈希值所需的时间就越长。

在大多数应用程序中，您不需要直接调用此模块。 [身份认证](authentication.md)自动验证和更新密码哈希，[`create!`和`update!`](models.md#creating-models)哈希分配给`PasswordHash`列的纯密码。当需要模型写入之外的哈希时，直接调用`hash::make`。

<a name="configuration"></a>
## 配置

默认情况下，Laravel 使用 bcrypt 成本因子`12`对密码进行哈希处理。您可以使用`BCRYPT_ROUNDS`调整工作因子，其中每个增量使哈希时间加倍：

```ini
BCRYPT_ROUNDS=12
```

使用[`for_testing`](testing.md#configuring-your-tests)的测试会自动以更少的轮次进行哈希以保持快速。

<a name="basic-usage"></a>
## 基本用法

<a name="hashing-passwords"></a>
### 哈希密码

您可以通过调用`make`来哈希密码。它返回一个[`PasswordHash`](#storing-hashes)来存储在您的用户表中。此注册处理函数对表单中的密码进行哈希处理并创建用户：

```rust
use laravel::hash::{self, Password};
use laravel::model::create;
use laravel::prelude::*;

#[laravel::input]
#[validate(anyone)]
pub struct SignUp {
    #[validate(required, max_length(255))]
    name: String,
    #[validate(required, email)]
    email: String,
    #[validate(required, password, confirmed)]
    password: Password,
}

pub async fn sign_up(Valid(form): Valid<SignUp>) -> laravel::Result<Redirect> {
    let password = hash::make(&form.password).await?;

    create!(User { name: &form.name, email: &form.email, password }).await?;

    Ok(Redirect::to("/login"))
}
```

由于`create!`和`update!`在分配给`PasswordHash`列时会自动对明文密码进行哈希处理，因此上面的处理函数可以跳过`hash::make`并直接传递`password: &form.password`。当您需要模型操作之外的哈希时，请自行调用`hash::make`。

<a name="password-fields"></a>
#### 密码字段

将表单中的密码字段声明为`Password`而不是`String`。它的调试输出是`Password([redacted])`，因此纯文本密码不会出现在您的日志中。

`Password`还强制bcrypt的长度限制。 Bcrypt 仅使用密码的前 72 个字节，因此`make`拒绝更长的输入，并出现`422`错误。相反，`Password`字段验证失败，并将错误消息附加到该字段以显示给用户。

<a name="storing-hashes"></a>
### 存储哈希值

将哈希存储在`PasswordHash`字段中。 [数据库查询](database.md)绑定并以文本方式读取，其调试输出为`PasswordHash([redacted])`：

```rust
use laravel::hash::PasswordHash;
use laravel::model::model;

#[model]
pub struct User {
    pub id: i64,
    pub name: String,
    pub email: String,
    #[serde(skip)]
    pub password: PasswordHash,
}
```

`PasswordHash`未实现`Serialize`，因此 JSON 响应不会意外包含哈希值。派生`Serialize`的结构必须标记字段`#[serde(skip)]`，否则无法编译。

<a name="verifying-that-a-password-matches-a-hash"></a>
### 验证密码是否与哈希值匹配

`hash::check`函数验证给定的纯文本密码是否与存储的 bcrypt 哈希值匹配，如果密码不匹配或哈希值格式错误，则返回`false`：

```rust
use laravel::hash;

if hash::check(&form.password, &user.password).await {
    // The passwords match...
}
```

要登录用户，请使用[`Auth::attempt`](authentication.md#attempting-a-login)代替。它会为您检查密码，并且无论该帐户是否存在，都需要很长时间才能失败。

<a name="determining-if-a-password-needs-to-be-rehashed"></a>
### 确定密码是否需要重新哈希

当存储的哈希使用与当前配置不同的成本因子时，`needs_rehash`返回`true`。在`check`成功后立即重新哈希密码，同时您仍然拥有纯文本：

```rust
use laravel::hash;

if hash::check(&form.password, &user.password).await {
    if hash::needs_rehash(&user.password) {
        let password = hash::make(&form.password).await?;
        // Store the new hash...
    }

    // Log the user in...
}
```

`Auth::attempt`会为您执行此操作，因此在您提高`BCRYPT_ROUNDS`后，每个用户的哈希值都会在下次登录时升级。新的哈希还会使用户退出其[其他设备](authentication.md#changing-a-password)，因此提高轮数会使每个用户退出其其他设备一次。
