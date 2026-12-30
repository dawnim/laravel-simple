# PWA Elements

部分插件支持 PWA Elements 提供的 Web Components。可安装 `@ionic/pwa-elements` 后在浏览器入口注册，自定义元素由 Shadow DOM 隔离样式。

```ts
import { defineCustomElements } from '@ionic/pwa-elements/loader'

defineCustomElements(window)
```

对于普通图片选择，也可以直接使用浏览器的文件输入框。

---

[英文原文](../en/capacitor/web-pwa-elements.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/web/pwa-elements.mdx) · [Apache-2.0](/licenses/capacitor.txt)
