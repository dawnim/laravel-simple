# 加密

- [简介](#introduction)
- [配置](#configuration)
    - [优雅地轮换加密密钥](#gracefully-rotating-encryption-keys)
- [使用加密器](#using-the-encrypter)

<a name="introduction"></a>
## 简介

Laravel的加密服务提供了一个简单、方便的界面，用于使用 AES-256 和 AES-128 加密通过 OpenSSL 加密和解密文本。 Laravel的所有加密值均使用消息认证码（MAC）进行签名，因此一旦加密，其底层值就无法被修改或篡改。

<a name="configuration"></a>
## 配置

在使用Laravel的加密器之前，必须在`config/app.php`配置文件中设置`key`配置选项。该配置值由`APP_KEY`环境变量驱动。您应该使用`php artisan key:generate`命令生成此变量的值，因为`key:generate`命令将使用PHP的安全随机字节生成器为您的应用程序构建加密安全密钥。通常，`APP_KEY`环境变量的值将在[Laravel的安装](/docs/{{version}}/installation)期间为您生成。

<a name="gracefully-rotating-encryption-keys"></a>
### 优雅地轮换加密密钥

如果您更改应用程序的加密密钥，所有经过身份验证的用户会话都将从您的应用程序中注销。这是因为每个cookie，包括会话cookie，都经过Laravel加密。此外，将无法再解密使用之前的加密密钥加密的任何数据。

为了缓解这个问题，Laravel允许您在应用程序的`APP_PREVIOUS_KEYS`环境变量中列出以前的加密密钥。此变量可能包含以前所有加密密钥的逗号分隔列表：

```ini
APP_KEY="base64:J63qRTDLub5NuZvP+kb8YIorGS6qFYHKVo6u7179stY="
APP_PREVIOUS_KEYS="base64:2nLsGFGzyoae2ax3EF2Lyq/hH6QghBGLIq5uL+Gp8/w="
```

当您设置此环境变量时，Laravel在加密值时将始终使用“当前”加密密钥。然而，在解密值时，Laravel会首先尝试当前密钥，如果使用当前密钥解密失败，Laravel将尝试所有先前的密钥，直到其中一个密钥能够解密该值。

即使您的加密密钥发生轮换，这种优雅解密的方法也允许用户不间断地继续使用您的应用程序。

<a name="using-the-encrypter"></a>
## 使用加密器

<a name="encrypting-a-value"></a>
#### 加密一个值

您可以使用`Crypt`门面提供的`encryptString`方法来加密一个值。所有加密值均使用 OpenSSL 和 AES-256-CBC 密码进行加密。此外，所有加密值均使用消息验证码 (MAC) 进行签名。集成的消息身份验证代码将防止解密任何已被恶意用户篡改的值：

```php
<?php

namespace App\Http\Controllers;

use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Crypt;

class DigitalOceanTokenController extends Controller
{
    /**
     * Store a DigitalOcean API token for the user.
     */
    public function store(Request $request): RedirectResponse
    {
        $request->user()->fill([
            'token' => Crypt::encryptString($request->token),
        ])->save();

        return redirect('/secrets');
    }
}
```

<a name="decrypting-a-value"></a>
#### 解密一个值

您可以使用`Crypt`门面提供的`decryptString`方法来解密值。如果该值无法正确解密，例如消息验证码无效，则会抛出`Illuminate\Contracts\Encryption\DecryptException`：

```php
use Illuminate\Contracts\Encryption\DecryptException;
use Illuminate\Support\Facades\Crypt;

try {
    $decrypted = Crypt::decryptString($encryptedValue);
} catch (DecryptException $e) {
    // ...
}
```
