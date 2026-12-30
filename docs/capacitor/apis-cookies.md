# Cookie 管理 · Cookies

`CapacitorCookies` 内置于 `@capacitor/core`。通过 `getCookies`、`setCookie` 和 `deleteCookie` 管理指定网址的 Cookie。配置项可控制是否接管 `document.cookie`。

WebView、系统浏览器和原生 HTTP 客户端的 Cookie 规则可能不同。登录联调时核对来源、域、路径及 SameSite。

## 删除一个站点的语言设置

```ts
import { CapacitorCookies } from '@capacitor/core'

await CapacitorCookies.deleteCookie({
  url: 'https://tealisle.com',
  key: 'bbs_locale'
})
```

## 方法签名

```ts
getCookies(options?: GetCookieOptions) => Promise<HttpCookieMap>
setCookie(options: SetCookieOptions) => Promise<void>
deleteCookie(options: DeleteCookieOptions) => Promise<void>
clearCookies(options: ClearCookieOptions) => Promise<void>
clearAllCookies() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-cookies.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/cookies.md) · [Apache-2.0](/licenses/capacitor.txt)
