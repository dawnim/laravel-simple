# 哈希

- [简介](#introduction)
- [配置](#configuration)
- [基本用法](#basic-usage)
    - [哈希密码](#hashing-passwords)
    - [验证密码是否与哈希值匹配](#verifying-that-a-password-matches-a-hash)
    - [确定密码是否需要重新哈希](#determining-if-a-password-needs-to-be-rehashed)
- [哈希算法验证](#hash-algorithm-verification)

<a name="introduction"></a>
## 简介

Laravel `Hash` [门面](/docs/{{version}}/facades)提供安全的Bcrypt和Argon2哈希来存储用户密码。如果您使用的是[Laravel 应用入门套件](/docs/{{version}}/starter-kits)之一，则默认使用Bcrypt进行注册和认证。

Bcrypt 是哈希密码的绝佳选择，因为它的“工作因子”是可调的，这意味着生成哈希所需的时间可以随着硬件功率的增加而增加。对密码进行哈希处理时，慢一点就好。算法对密码进行哈希处理所需的时间越长，恶意用户生成所有可能的字符串哈希值的“彩虹表”所需的时间就越长，这些哈希值可用于对应用程序进行暴力攻击。

<a name="configuration"></a>
## 配置

默认情况下，Laravel在对数据进行哈希处理时使用`bcrypt`哈希驱动程序。然而，还支持其他几个哈希驱动程序，包括[氩气](https://en.wikipedia.org/wiki/Argon2)和[氩气2id](https://en.wikipedia.org/wiki/Argon2)。

您可以使用`HASH_DRIVER`环境变量指定应用程序的哈希驱动程序。但是，如果您想自定义Laravel的所有哈希驱动选项，则应该使用`config:publish` Artisan命令发布完整的`hashing`配置文件：

```shell
php artisan config:publish hashing
```

<a name="basic-usage"></a>
## 基本用法

<a name="hashing-passwords"></a>
### 哈希密码

您可以通过调用`Hash`门面上的`make`方法来哈希密码：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;

class PasswordController extends Controller
{
    /**
     * Update the password for the user.
     */
    public function update(Request $request): RedirectResponse
    {
        // Validate the new password length...

        $request->user()->fill([
            'password' => Hash::make($request->newPassword)
        ])->save();

        return redirect('/profile');
    }
}
```

<a name="adjusting-the-bcrypt-work-factor"></a>
#### 调整 Bcrypt 工作系数

如果您使用的是Bcrypt算法，`make`方法允许您使用`rounds`选项来管理算法的工作因子；然而，Laravel管理的默认工作系数对于大多数应用程序来说是可以接受的：

```php
$hashed = Hash::make('password', [
    'rounds' => 12,
]);
```

<a name="adjusting-the-argon2-work-factor"></a>
#### 调整 Argon2 功因数

如果您使用的是Argon2算法，`make`方法允许您使用`memory`、`time`和`threads`选项来管理算法的工作因子；然而，Laravel管理的默认值对于大多数应用程序来说是可以接受的：

```php
$hashed = Hash::make('password', [
    'memory' => 1024,
    'time' => 2,
    'threads' => 2,
]);
```

> [!NOTE]
> 有关这些选项的更多信息，请参阅[关于 Argon 哈希的官方PHP文档](https://secure.php.net/manual/en/function.password-hash.php)。

<a name="verifying-that-a-password-matches-a-hash"></a>
### 验证密码是否与哈希值匹配

`Hash`门面提供的`check`方法允许您验证给定的纯文本字符串是否对应于给定的哈希值：

```php
if (Hash::check('plain-text', $hashedPassword)) {
    // The passwords match...
}
```

<a name="determining-if-a-password-needs-to-be-rehashed"></a>
### 确定密码是否需要重新哈希

`Hash`门面提供的`needsRehash`方法允许您确定自密码哈希以来哈希器使用的工作因子是否已更改。某些应用程序选择在应用程序的身份验证过程中执行此检查：

```php
if (Hash::needsRehash($hashed)) {
    $hashed = Hash::make('plain-text');
}
```

<a name="hash-algorithm-verification"></a>
## 哈希算法验证

为了防止哈希算法操纵，Laravel的`Hash::check`方法将首先验证给定的哈希是使用应用程序选择的哈希算法生成的。如果算法不同，就会抛出`RuntimeException`异常。

这是大多数应用程序的预期行为，其中哈希算法预计不会改变，并且不同的算法可能表明存在恶意攻击。但是，如果您的应用程序需要支持多种哈希算法，例如从一种算法迁移到另一种算法时，您可以通过将`HASH_VERIFY`环境变量设置为`false`来禁用哈希算法验证：

```ini
HASH_VERIFY=false
```
