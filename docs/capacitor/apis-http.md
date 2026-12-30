# 原生 HTTP · Http

`CapacitorHttp` 随 `@capacitor/core` 提供。可直接调用 `request`、`get`、`post` 等，或通过配置接管 `fetch` 与 `XMLHttpRequest`。默认关闭全局接管。

需要核对原生请求的 Cookie、序列化和响应类型。大文件传输优先使用[文件传输插件](apis-file-transfer.md)，减少跨桥内存占用。

## 读取公开接口

```ts
import { CapacitorHttp } from '@capacitor/core'

const response = await CapacitorHttp.get({
  url: 'https://tealisle.com/api/bbs/topics',
  params: { page: '1' }
})
console.log(response.status)
```

## 方法签名

```ts
request(options: HttpOptions) => Promise<HttpResponse>
get(options: HttpOptions) => Promise<HttpResponse>
post(options: HttpOptions) => Promise<HttpResponse>
put(options: HttpOptions) => Promise<HttpResponse>
patch(options: HttpOptions) => Promise<HttpResponse>
delete(options: HttpOptions) => Promise<HttpResponse>
```

---

[英文原文](../en/capacitor/apis-http.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/http.md) · [Apache-2.0](/licenses/capacitor.txt)
