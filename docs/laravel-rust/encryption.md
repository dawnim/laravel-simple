# 加密

- [简介](#introduction)
- [配置](#configuration)
    - [轮换您的加密密钥](#gracefully-rotating-encryption-keys)
- [使用加密器](#using-the-encrypter)
    - [加密一个值](#encrypting-a-value)
    - [解密一个值](#decrypting-a-value)
    - [加密其他类型](#encrypting-other-types)
- [加密模型列](#encrypting-model-columns)
    - [列表和结构](#encrypted-lists-and-structs)
    - [查询加密列](#querying-encrypted-columns)
    - [使用新密钥重新加密列](#re-encrypting-columns)

<a name="introduction"></a>
## 简介

有时，您需要存储稍后读取的机密，例如另一个服务的用户 API 令牌。 [哈希](hashing.md)不行，因为你无法从中取回值。 `laravel::crypt`模块使用 AES-256 加密值，并使用消息验证码 (MAC) 对每个值进行签名，因此某人更改的值无法解密。

Laravel 还为您的[Cookie](cookies.md)使用加密器，包括会话 cookie，因此即使您自己从未调用该模块，您的应用程序也依赖于它。

<a name="configuration"></a>
## 配置

加密器使用`.env`文件的`APP_KEY`变量中的密钥。 Laravel CLI 在您[创建您的应用程序](installation.md#creating-your-application)时设置它。如果您还没有`.env`文件，例如将应用程序克隆到另一台计算机后，请运行`key:generate`命令。它从`.env.example`创建`.env`并写入安全随机密钥：

```shell
laravel key:generate
```

请妥善保管密钥。获得密钥的人可以读取加密数据、伪造 Cookie，还可以生成应用信任的[签名 URL](urls.md#signed-urls)。

默认情况下，Laravel 使用`AES-256-CBC`进行加密。您可以使用`APP_CIPHER`选择`AES-128-CBC`、`AES-128-GCM`或`AES-256-GCM`。在生成`APP_KEY`之前配置您的密码，因为 AES-128 密码需要更短的密钥。稍后更改密码会使现有密文变得不可读，即使使用`APP_PREVIOUS_KEYS`中列出的旧密钥也是如此。

<a name="gracefully-rotating-encryption-keys"></a>
### 轮换您的加密密钥

如果您更改应用程序的密钥，则每个加密的 cookie 都将变得不可读，包括会话 cookie，因此所有用户都将被注销。使用旧密钥加密的任何其他内容也无法解密。

为了避免这种情况，请在`APP_PREVIOUS_KEYS`中列出您的旧密钥，并用逗号分隔，与`APP_KEY`中设置的完全相同：

```ini
APP_KEY="base64:J63qRTDLub5NuZvP+kb8YIorGS6qFYHKVo6u7179stY="
APP_PREVIOUS_KEYS="base64:2nLsGFGzyoae2ax3EF2Lyq/hH6QghBGLIq5uL+Gp8/w="
```

Laravel 始终使用当前密钥进行加密。为了解密，它会首先尝试当前密钥，然后再尝试之前的每个密钥，以便您的用户保持登录状态，并且您已发送的签名 URL 和密码重置链接继续有效。

如需旋转密钥，请将当前的`APP_KEY`复制到`APP_PREVIOUS_KEYS`中，然后生成新的密钥。 `key:generate`拒绝替换已经设置的密钥，所以通过`--force`：

```shell
laravel key:generate --force
```

现有数据库值在旧密钥下保持加密状态，直到被重写，因此将旧密钥保留在`APP_PREVIOUS_KEYS`中，直到迁移这些行。要了解如何操作，请查看[使用新密钥重新加密列](#re-encrypting-columns)。

<a name="using-the-encrypter"></a>
## 使用加密器

`laravel::crypt`模块提供直接对字符串和可序列化值进行加密和解密的函数。如果您希望 Laravel 在模型字段上自动处理加密和解密，请查看[加密模型列](#encrypting-model-columns)。

<a name="encrypting-a-value"></a>
### 加密一个值

您可以用`encrypt_string`对字符串进行加密。假设您的`users`表有一个可以为空的`github_token`列存储在`String`字段中，并且您的设置页面允许用户粘贴 GitHub 令牌。此处理函数在存储 GitHub 令牌之前对其进行加密：

```rust
use laravel::crypt;
use laravel::model::update;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct GitHubToken {
    #[validate(required)]
    token: String,
}

pub async fn store(
    Authenticated(mut user): Authenticated<User>,
    Valid(form): Valid<GitHubToken>,
) -> laravel::Result<Redirect> {
    let github_token = crypt::encrypt_string(&form.token)?;

    update!(user { github_token: Some(github_token) }).await?;

    Ok(Redirect::to("/settings"))
}
```

<a name="decrypting-a-value"></a>
### 解密一个值

您可以用`decrypt_string`解密一个值。当该值无法解密时，例如当有人更改它时，或者当它使用您不再拥有的密钥加密时，它会返回错误。此处理函数解密上面处理函数存储的令牌，以同步用户的存储库：

```rust
use laravel::crypt;
use laravel::prelude::*;

pub async fn sync(user: Authenticated<User>) -> laravel::Result<Redirect> {
    let Some(encrypted) = &user.github_token else {
        return Ok(Redirect::to("/settings"));
    };

    let Ok(token) = crypt::decrypt_string(encrypted) else {
        return Ok(
            Redirect::to("/settings")
                .with("status", "Please connect your GitHub account again."),
        );
    };

    // Call GitHub with the token...

    Ok(Redirect::to("/repositories"))
}
```

当不需要处理失败时，返回`crypt::decrypt_string(encrypted)?`，请求就会得到服务器错误。

<a name="encrypting-other-types"></a>
### 加密其他类型

要加密非字符串的值（例如结构体），请使用`encrypt`。它将任何实现`Serialize`的值加密为 JSON，`decrypt`将其返回为您的类型。此[社交登录](social-login.md)回调将 GitHub 发行的代币存储在可为空的`github_token`列中：

```rust
use laravel::auth::social::{self, Provider};
use laravel::crypt;
use laravel::model::update;
use laravel::prelude::*;

pub async fn github_callback(
    Authenticated(mut user): Authenticated<User>,
) -> laravel::Result<Redirect> {
    let token = social::user(Provider::GITHUB).await?.token;

    let github_token = crypt::encrypt(token)?;

    update!(user { github_token: Some(github_token) }).await?;

    Ok(Redirect::to("/repositories"))
}
```

当您读回该列时，命名`decrypt`应该返回的类型：

```rust
if let Some(encrypted) = &user.github_token {
    let token: social::Token = crypt::decrypt(encrypted)?;

    // Call GitHub with token.access...
}
```

<a name="encrypting-model-columns"></a>
## 加密模型列

当模型上存储敏感值时，例如在设置页面输入的第三方API令牌，请将该字段声明为`Encrypted<String>`。 Laravel 在创建和更新时自动加密该值，并在加载模型时对其进行解密，以便您的应用程序代码可以使用明文，而数据库仅存储密文。

密文比它加密的值要长，而且长度各不相同，所以在迁移时给该列一个`text`类型，比如`table.text("github_token").nullable()`。然后在模型上声明该字段：

```rust
// src/models/user.rs
use laravel::crypt::Encrypted;
use laravel::model::model;

#[model]
pub struct User {
    pub id: i64,
    pub name: String,
    #[serde(skip)]
    pub github_token: Option<Encrypted<String>>,
}
```

与[密码哈希](hashing.md)一样，加密值默认远离序列化响应。 `Encrypted<T>`将其`Debug`输出编辑为`Encrypted([redacted])`并且不实现`Serialize`，因此除非该字段被标记为`#[serde(skip)]`，否则模型将不会编译。当响应明确需要明文值时，请手动传递它。

创建或更新接受纯值。例如，此处理函数存储从设置表单提交的 API 令牌：

```rust
use laravel::model::update;
use laravel::prelude::*;

#[laravel::input]
#[validate(authenticated)]
pub struct GitHubToken {
    #[validate(required)]
    token: String,
}

pub async fn store(
    Authenticated(mut user): Authenticated<User>,
    Valid(form): Valid<GitHubToken>,
) -> laravel::Result<Redirect> {
    update!(user { github_token: &form.token }).await?;

    Ok(Redirect::to("/settings"))
}
```

加载的模型保存解密的值。 `Encrypted<String>`取消引用`String`（和`&str`）并实现`AsRef<str>`，因此您可以将其直接传递给需要`&str`或`impl AsRef<str>`的函数：

```rust
use laravel::http::client;
use laravel::prelude::*;

pub async fn sync(user: Authenticated<User>) -> laravel::Result<Redirect> {
    let Some(token) = &user.github_token else {
        return Ok(Redirect::to("/settings"));
    };

    let response = client::get("https://api.github.com/user/repos")
        .token(token)
        .await?;

    // ...

    Ok(Redirect::to("/repositories"))
}
```

加载时使用您当前的密钥进行解密，然后使用`APP_PREVIOUS_KEYS`中的每个密钥进行解密。当没有密钥解密某个值时（例如使用不再拥有的密钥加密的值），查询将失败并出现命名该列的错误。

<a name="encrypted-lists-and-structs"></a>
### 列表和结构

要加密列表或映射，请将字段声明为`Encrypted<Vec<T>>`、`Encrypted<HashMap<K, V>>`或`Encrypted<serde_json::Value>`，Laravel 会加密其 JSON。该字段保存用户的双因素恢复代码：

```rust
use laravel::crypt::Encrypted;

#[serde(skip)]
pub recovery_codes: Option<Encrypted<Vec<String>>>,
```

创建或更新采用普通列表，如`update!(user { recovery_codes: codes })`中所示，并且加载的字段对其进行解引用，因此`user.recovery_codes.as_ref().map(|codes| codes.len())`对代码进行计数。

要加密您自己的结构，请在其上派生[`db::Json`](database.md#json-collections-and-identifiers)，就像对 JSON 列一样。此处，项目存储每次部署后调用的 Webhook 的 URL 和签名密钥：

```rust
use laravel::crypt::Encrypted;
use laravel::db;
use laravel::model::{model, update};
use serde::{Deserialize, Serialize};

#[derive(Clone, Debug, Serialize, Deserialize, db::Json)]
pub struct DeployHook {
    pub url: String,
    pub secret: String,
}

#[model]
pub struct Project {
    pub id: i64,
    #[serde(skip)]
    pub deploy_hook: Option<Encrypted<DeployHook>>,
}

let hook = DeployHook { url, secret };

update!(project { deploy_hook: hook }).await?;
```

[社交登录](social-login.md)`Token`类型也适用于`Encrypted<Token>`内部，用于存储 OAuth 令牌。 `Encrypted<String>`对原始字符串进行加密，其他类型先序列化为JSON。

<a name="querying-encrypted-columns"></a>
### 查询加密列

由于对同一值加密两次会产生不同的密文，因此数据库无法直接通过加密值进行过滤。因此，像`User::github_token`这样的类型列不会公开值比较方法（`User::github_token.eq(token)`将无法编译），尽管`is_null()`仍然适用于`Option`列。当您需要通过 API 密钥等秘密查找记录时，请将单向[哈希](hashing.md)与它一起存储在单独的索引列中，然后查询该列。

<a name="re-encrypting-columns"></a>
### 使用新密钥重新加密列

在[轮换您的加密密钥](#gracefully-rotating-encryption-keys)之后，现有数据库行将在旧密钥下保持加密状态，直到被重写。在更新中分配列会使用当前密钥重新加密它，而保持不变会跳过写入。在从`APP_PREVIOUS_KEYS`中删除旧密钥之前，检查`uses_previous_key()`以识别仍需要重新加密的行：

```rust
use laravel::console::{Console, command};
use laravel::model::update;
use laravel::stream::TryStreamExt;

use crate::models::User;

/// Encrypt every user's GitHub token with the current key.
#[command("users:reencrypt-tokens")]
pub async fn reencrypt_tokens(console: &mut Console) -> laravel::Result<()> {
    let mut users = User::query().filter(!User::github_token.is_null()).lazy_by_id(100);

    while let Some(mut user) = users.try_next().await? {
        let Some(token) = user.github_token.clone() else {
            continue;
        };

        if token.uses_previous_key() {
            update!(user { github_token: token.into_inner() }).await?;
        }
    }

    console.success("Tokens re-encrypted.");

    Ok(())
}
```
