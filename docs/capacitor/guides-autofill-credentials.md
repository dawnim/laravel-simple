# 自动填充账号

登录表单标注 `autocomplete="username"` 与 `autocomplete="current-password"`，注册表单用 `new-password`。保留清晰的表单结构与提交操作。

iOS 通过 `webcredentials` 关联应用和站点。用真实域名与系统密码管理器测试保存、再次填充和切换账号。

## 标识登录表单

```html
<form method="post">
  <input type="email" name="email" autocomplete="username">
  <input type="password" name="password" autocomplete="current-password">
  <button type="submit">登录</button>
</form>
```

---

[英文原文](../en/capacitor/guides-autofill-credentials.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/guides/autofill-credentials.mdx) · [Apache-2.0](/licenses/capacitor.txt)
