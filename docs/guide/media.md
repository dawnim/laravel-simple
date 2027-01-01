# 附件与编辑器

同一张照片可以同时用作头像、帖子配图和聊天附件。青屿按文件内容保存一份原件，每个图库和每条使用它的记录分别保存引用。删除个人图库中的照片，已经发布的内容仍能显示原图。

## 选图与复用 {#library}

发动态时，点图库图标或「添加图片」打开个人图库。点左上角的「＋」从本机上传，新图会自动选中。图片上的数字表示顺序，再点一次即可取消选择。点「完成」返回动态，点图片右上角的「×」只移除这次的配图，图库里的原图会保留。

回复或聊天时，点图库图标查看最近的图片。聊天时还可以点回形针查看最近的附件。电脑端在按钮旁弹出小窗，手机端在键盘位置展开。

点「＋」从本机选择图片或文件。要找更早的内容，点右上角的「个人图库」或「我的附件」，按文件名搜索。微信小程序还可以在「个人图库」的搜索框粘贴[图片公开地址](#sharing)，点「添加图片」完成导入。

| 使用位置 | 操作 |
| --- | --- |
| 论坛头像 | 进入「个人设置」，点头像上的相机图标，上传照片或从「个人图库」选择。网站、PWA 和 App 也可以直接粘贴图片地址。预览后保存 |
| 动态和回复 | 从输入框下方的工具栏选图，网页版也支持直接粘贴图片。提交前可预览或移除图片 |
| [聊天广场和私信](./forum.md#chat) | 从「个人图库」或「我的附件」选中图片或文件后立即发送。输入框中的草稿不会一起发送 |
| 长帖 | 在 Markdown 编辑器中从图库选图，网页也可以直接粘贴。详情页按正文位置展示插图 |
| 后台头像和系统图标 | 在表单中上传、从后台图库选择或粘贴图片地址 |

在聊天中从本机上传的文件会保存到「我的附件」，图片也能在「个人图库」中找到。App 还可调用[设备相册与相机](./mobile.md#native)，选中的图片沿用相同的上传流程。设备相册中的照片只有在选中并上传后才会进入论坛图库。

[微信小程序](./mobile.md#wechat)使用 [Taro 选图和上传](https://github.com/dawnim/laravel-simple/blob/main/mini/src/forum.ts)，与网站共用 SHA-256 预检和附件接口。[Gallery.vue](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/Gallery.vue) 加载缩略图，点击后用微信的图片预览器查看原图。

管理员在「系统管理 → 附件管理」共用后台附件库。对「查看」和「下载」均有全部数据权限时，还能查看用户上传的附件及上传者。管理员不能在该列表中改名、移动或删除用户的图库记录。

## 图片缓存 {#cache}

浏览器可在本机复用公开列表的缩略图和带版本号的用户头像，最长 5 分钟。换头像会生成新地址。缓存到期后，服务器先核对内容是否可见，图片未变时返回 `304`。聊天附件、个人图库和后台预览不使用这套缓存。

上传的照片按比例生成长边 640 像素的预览图。JPEG 上限为 2500 万像素，PNG、GIF 和 WebP 上限为 1600 万像素。小图或没有预览的图片直接显示原图。

## 复制与撤销公开地址 {#sharing}

在「附件管理」中，有「下载」和「公开分享」权限的管理员可点击链接图标，复制有权访问的附件地址。首次复制时创建地址，后续复制沿用原地址。**任何拿到链接的人都能查看图片或下载文件。**

以后台图片用于论坛长帖为例。

1. 复制图片公开地址，登录论坛并打开「写长帖」。将地址粘贴到正文，确认光标处出现插图后发布。
2. 回到附件管理，点击文件名旁的「已公开」撤销地址。用未登录的窗口访问旧链接，应无法读取原图。
3. 重新打开已发布的长帖，插图仍然可见。若再次复制，系统会生成新地址。

撤销只影响这个公开地址。论坛导入本站图片时会在当前用户的图库中复用原件，发帖时再为主题保存独立引用。删除图库记录也会撤销该记录的公开地址，已保存的头像、帖子、回复和消息继续使用自己的引用。若要限制某篇公开文章中的图片访问，还需处理文章本身。

反向代理应将 `/media/` 转发给 Go 服务，避免静态图片规则拦截带后缀的请求。`APP_URL` 应设为公开站点地址，App 的 `VITE_SITE_URL` 使用同一来源。

## 原始资源与清理 {#inventory}

「系统管理 → 原始资源」按文件统计使用情况。两位成员各自在图库中保存同一张照片，其中一位用它发帖，另一位用它回复，列表中会出现 **1 份原件、2 条图库记录、2 条业务引用**。点击「业务引用」的数量可查看用途和关联记录，私信正文不会出现在详情中。

```mermaid
flowchart TD
    A["甲的图库"] --> F["同一份原件 · admin_files"]
    B["乙的图库"] --> F
    C["主题配图"] --> F
    D["回复配图"] --> F
```

| 数据表 | 保存的内容 |
| --- | --- |
| `admin_files` | 原件、缩略图的存储位置和文件的 SHA-256 摘要 |
| `admin_attachments` | 所属图库或业务用途。通过 `file_id` 指向原件，通过 `resource_table`、`resource_id` 标识关联记录 |
| `admin_attachment_shares` | 对应图库附件的公开地址 |

定时扫描只列出待审核的文件，删除由管理员确认。

1. 进入「待审核」或点击「立即扫描」。没有业务引用的文件仍可能在图库中，或仍有有效的公开地址。
2. 需要留存的原件可选择「保留」。它会从待审核列表移出，可在「已保留」中检索、取消保留，也可再次使用。
3. 删除时系统重新检查引用。只有状态为「无引用」或「待审核」的文件可删除。符合条件的已保留文件可直接删除。删除成功后，原件、缩略图和对应的 `admin_files` 记录一并移除。

| 服务端变量 | 默认值 | 用途 |
| --- | --- | --- |
| `ADMIN_FILE_SCAN_AT` | `03:00` | 按调度时区每天扫描一次，多机部署仅运行一份调度 |
| `ADMIN_FILE_REVIEW_HOURS` | `24` | 无关联原件和未使用的个人临时上传进入待审核前的等待小时数 |

## 在后台表单使用附件 {#forms}

从 `@dawnim/laravel-admin` 导入 `ImageInput` 和 `FileInput`。用 `v-model` 绑定显示地址，`v-model:attachment-id` 接收附件编号。保存业务记录时使用编号，避免依赖临时预览地址。

```vue
<ImageInput v-model="form.avatar" v-model:attachment-id="form.avatar_id" avatar />
<FileInput v-model="form.document" v-model:attachment-id="form.document_id" />
```

`avatar` 使用圆形预览，`:show-url="false"` 隐藏图片地址栏。本站公开链接直接解析到已有文件。导入外部 HTTPS 图片时，服务端下载并校验图片，再按内容去重。导入失败时保留原图。

## 在前台接入上传 {#upload}

下文的相对路径以 `resources/js/components/` 为起点。[论坛客户端](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/request.ts)将已登录用户的请求函数传给 `uploadFiles`。在独立前端接入时，替换示例中的 `api`，保留当前用户的认证信息和文件请求体。

```ts
import { uploadFiles } from '@dawnim/laravel-admin/media'
import { api } from '../api/request'

export async function uploadImages(files: File[]) {
  const items = await uploadFiles(
    (path, config) => api('/api' + path, 'POST', config.data),
    files
  )
  return items.map(item => item.id)
}
```

客户端先计算 SHA-256，再请求 `/api/attachments/preflight`。预检只复用当前用户有权使用的附件。需要传输时，8 MiB 以内的文件直接上传，更大的文件按 4 MiB 分片，重试时跳过已完成的分片。

[提交动态](./forum.md#publish)时，将图库附件编号（`admin_attachments.id`）按最终展示顺序放入 `image_ids`。保存后，使用接口返回的主题附件编号访问 `/api/bbs/topics/{id}/attachments/{attachment}`。

作者编辑自己的动态时，请求 `GET /api/bbs/topics/{id}?preview=1`。若原图仍在个人图库，`gallery_ids` 会将主题附件编号映射到图库编号，供选图时标记已选项。调整顺序时，原有配图沿用主题附件编号，新增配图使用图库编号，一起按新顺序提交。即使作者已从图库移除原图，也可以调整原有配图的顺序。

[用户路由](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go)通过 `UserAttachments` 绑定当前账号。[图片读取接口](https://github.com/dawnim/laravel-simple/blob/main/handlers/media/media.go)会核对主题可见性与附件归属。粘贴本站图片时调用 `/api/attachments/resolve`，导入外部图片时调用 `/api/attachments/remote`。普通网页链接仍以文字显示。

## 为业务记录绑定附件 {#references}

以商品封面为例。在 `bootstrap/app.go` 中向 `admin.New` 注册用途和预览权限。`services` 来自 `github.com/dawnim/laravel-go-server/services`。在 Simple 中扩展时，将新用途追加到[已有配置](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/files.go)，保留社区的权限和详情处理逻辑。

```go
admin.New(func(a *admin.Admin) {
    a.FileResources = services.FileResources{
        Scopes:             map[string]string{"product_cover": "商品封面"},
        PreviewPermissions: map[string]string{"product_cover": "shop.products.index"},
    }
})
```

先校验商品的修改权限，再从商品记录读取旧引用 `oldIDs`。使用当前身份对应的 `owner` 执行以下操作。同步引用、保存商品和绑定主键都在同一事务中完成。

```go
refs, err := owner.SyncReferences(ctx, "product_cover", oldIDs, selectedIDs, true)
if err != nil {
    return err
}
// 将 refs 保存到商品记录，取得 product.ID。
return services.BindAttachments(ctx, "shop_products", product.ID, refs)
```

`true` 表示只接受图片。`SyncReferences` 校验所选附件，并返回供商品保存的引用编号。移除封面时传空的 `selectedIDs`。表名由业务代码指定。需要在原始资源中显示标题和管理链接时，通过 `Describe` 按业务权限批量填充详情。

## 一到九张图片的排版 {#gallery}

在「个人设置 → 图片排版」中选择自动、紧凑或方形。论坛的自动模式在手机布局使用方形，在桌面布局使用紧凑排版。当窗口宽度不超过 720 像素时，论坛切换到[手机布局](https://github.com/dawnim/laravel-simple/blob/main/resources/js/forum.ts)。以触摸为主要操作方式的设备横屏浏览时，窗口高度不超过 520 像素也会启用手机布局。

下图每组左侧为紧凑布局，右侧为方形布局。

<img src="../images/forum-layouts.webp" alt="一到九张图片的紧凑和方形布局" width="2590" height="1836">

[主题卡片](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue)将论坛选定的 `galleryMode` 传给组件。独立使用 `ImageGallery` 时也可传 `mode="auto"`，此时组件改按容器宽度判断，宽度不超过 520 像素使用方形。列表加载缩略图，点击后按所选位置打开原图。

```vue
<script setup lang="ts">
import { ImageGallery } from '@dawnim/laravel-admin/media'
import '@dawnim/laravel-admin/media.css'
import { galleryMode, openImages } from '../forum'

defineProps<{ photos: string[] }>()
</script>

<template>
  <ImageGallery
    :images="photos.map(url => url + '?thumb=1')"
    :mode="galleryMode"
    @select="openImages(photos, $event)"
  />
</template>
```

## 在 Markdown 正文插图 {#editor}

在页面放置 `<div id="editor"></div>`，挂载后初始化编辑器。提交时通过 `editor.getValue()` 获取正文，离开页面时调用 `editor.destroy()`。

```ts
import { createMarkdownEditor, renderMarkdown, enhanceMarkdown } from '@dawnim/laravel-admin/editor'
import '@dawnim/laravel-admin/editor.css'

const editor = createMarkdownEditor(document.getElementById('editor')!, {
  render: renderMarkdown,
  enhance: enhanceMarkdown
})
```

这段代码启用基础编辑和预览。[论坛编辑器](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Composer.vue)还通过 `imageUploader` 上传、`imageLibrary` 选图。正文中用 `![潮池](attachment:88)` 表示插图，渲染时通过 `attachmentURL` 解析显示地址。
