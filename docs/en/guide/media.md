# Attachments and editor

A member can use one photo as an avatar, illustrate an article with it, and share it in chat. TealIsle stores one copy of the file and keeps a separate reference for each library and each use. Removing a photo from the library leaves published content intact.

## Pick and reuse images {#library}

In a short post, tap the gallery icon or **Add photos** to open **My photos**. Use **+** in the first tile to upload photos from your device and select them automatically. Numbers show the selection order. Tap again to deselect. Tap **Done** to return to your post. The **×** on a photo removes it from the draft and keeps it in your library.

In replies and chats, select the gallery icon to see recent photos. In chat, the paperclip also lets you browse recent attachments. Both pickers open next to the icon on desktop and in place of the keyboard on phones.

Select **+** to pick a photo or file from your device. To find an older upload, open **My photos** or **My attachments** in the top right and search by filename. In WeChat, you can also paste a [public image URL](#sharing) into the search field in **My photos** and add the image to your library.

| Where | How to add an image |
| --- | --- |
| Forum avatar | In **Settings**, tap the camera on your avatar to upload a photo or pick one from **My photos**. Preview and save. The website, PWA and apps also accept image URLs. |
| Short posts and replies | Select photos from the toolbar below the text box. On the web, you can also paste images. Preview or remove them before submitting. |
| [Chat Plaza and direct messages](./forum.md#chat) | Choosing an item from **My photos** or **My attachments** sends it immediately. Your draft stays in the input. |
| Articles | Select a library image in the Markdown editor. On the web, you can also paste an image at the cursor. The article displays each image in place. |
| Admin avatars and site logos | Upload an image, select one from the shared library, or paste an image URL into the form. |

Files uploaded from your device in chat appear in **My attachments**. Images also appear in **My photos**. The apps also support the [device photo library and camera](./mobile.md#native). Only photos the member selects and uploads appear in the forum library.

The [WeChat Mini Program](./mobile.md#wechat) uses [Taro for file selection and uploads](https://github.com/dawnim/laravel-simple/blob/main/mini/src/forum.ts). It checks the same SHA-256 fingerprint and uses the same attachment endpoints as the website. [Gallery.vue](https://github.com/dawnim/laravel-simple/blob/main/mini/src/components/Gallery.vue) loads thumbnails and opens the originals in the WeChat image viewer.

Administrators share a library under **System → Attachments**. Those with site-wide **View** and **Download** permissions can also inspect member uploads and see who uploaded them. They cannot rename, move, or delete entries from a member’s library here.

## Image caching {#cache}

Browsers reuse public feed thumbnails and versioned avatars locally for up to five minutes. Replacing an avatar changes its URL. When a cached image expires, the server checks visibility and returns `304` if the image is unchanged. This policy excludes chat attachments, personal libraries and admin previews.

Uploads get a proportional preview with a 640-pixel long edge. Preview generation supports JPEGs up to 25 megapixels and PNG, GIF and WebP files up to 16 megapixels. Small images and images without previews use the original.

## Copy and revoke public links {#sharing}

Administrators with **Download** and **Public sharing** permissions can select the link icon on any attachment they can access. The first click creates a public link. Subsequent clicks copy the same link. **Anyone with the link can view the image or download the file.**

To use an image from the admin panel in a forum article, try the following steps.

1. Copy the public link. In the forum, select **Write article** and paste the URL into the body. Check that the image appears at the cursor and publish the article.
2. Return to **Attachments** and select **Public** beside the filename to revoke the link. Open the old URL in a signed-out browser. It should no longer show the image.
3. Reopen the article. The image still appears. Copying the link again creates a new URL.

When a member imports a shared image, the forum adds the file to their library. Publishing the article creates an independent reference. Removing a library entry revokes its public link. Avatars, posts, replies, and messages keep their own references. To restrict access to an image in a public article, review the visibility of the article itself.

If you use a reverse proxy, route `/media/` to the Go service before applying static image rules. Set `APP_URL` to the public site URL and use the same origin for `VITE_SITE_URL` in the apps.

## Review original files {#inventory}

**System → Original files** lists each original once. If two members save the same photo and use it in a post and a reply respectively, the list shows **one original, two library entries, and two references**. Select the count under **References** to see where the image appears. Private message text stays hidden.

```mermaid
flowchart TD
    A["Alice’s library"] --> F["One original · admin_files"]
    B["Ben’s library"] --> F
    C["Topic"] --> F
    D["Reply"] --> F
```

| Table | What it stores |
| --- | --- |
| `admin_files` | Storage locations for the original and thumbnail, and the SHA-256 hash of the file |
| `admin_attachments` | Library ownership or usage. `file_id` identifies the original. `resource_table` and `resource_id` identify the associated record. |
| `admin_attachment_shares` | Public links for library entries |

A scheduled scan identifies files for review. An administrator decides which files to delete.

1. Open **Pending review** or select **Scan now**. A file with zero references may still have library entries or active public links.
2. Select **Retain** to remove a file from the review list. Find it under **Retained** to release it or use it again.
3. The server checks usage again before deletion. You can delete files with the **Unreferenced** or **Pending review** status, including retained files that meet these conditions. Deletion removes the original, its thumbnail, and the corresponding `admin_files` row.

| Server variable | Default | Purpose |
| --- | --- | --- |
| `ADMIN_FILE_SCAN_AT` | `03:00` | Daily scan time in the scheduler’s time zone. Run the scheduler on one node. |
| `ADMIN_FILE_REVIEW_HOURS` | `24` | Hours to wait before listing unreferenced files and unused temporary member uploads for review. |

## Use attachments in admin forms {#forms}

Import `ImageInput` and `FileInput` from `@dawnim/laravel-admin`. Bind `v-model` to the preview URL and `v-model:attachment-id` to the attachment ID. Save the ID with your record so the preview URL can expire safely.

```vue
<ImageInput v-model="form.avatar" v-model:attachment-id="form.avatar_id" avatar />
<FileInput v-model="form.document" v-model:attachment-id="form.document_id" />
```

Set `avatar` for a round preview or `:show-url="false"` to hide the image address field. A public link from the same site resolves to an existing file. For an external HTTPS image, the server downloads and validates the image, then checks for duplicate content. A failed import leaves the current image unchanged.

## Upload from a separate frontend {#upload}

The examples below use paths relative to `resources/js/components/`. The [forum client](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/request.ts) passes its authenticated request function to `uploadFiles`. In your own frontend, replace `api` with a function that sends the current member’s credentials and preserves the request body.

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

The client computes a SHA-256 hash and calls `/api/attachments/preflight`. The server only reuses attachments available to the current member. Files up to 8 MiB upload in one request. Larger files upload in 4 MiB parts, skipping completed parts on retry.

When [publishing a post](./forum.md#publish), send the library attachment IDs (`admin_attachments.id`) in display order in `image_ids`. Once the server saves the topic, use the topic attachment IDs in the response to display images at `/api/bbs/topics/{id}/attachments/{attachment}`.

When the author edits their own short post, request `GET /api/bbs/topics/{id}?preview=1`. For photos still in the author's library, `gallery_ids` maps topic attachment IDs to library IDs so the picker can mark selected photos. Submit existing topic attachment IDs and new library IDs together in the new order. Authors can reorder existing photos even after removing the originals from their library.

The [API routes](https://github.com/dawnim/laravel-simple/blob/main/routes/api.go) bind `UserAttachments` to the current member. The [image handler](https://github.com/dawnim/laravel-simple/blob/main/handlers/media/media.go) checks that the topic is visible and includes the attachment. To import a pasted image URL, use `/api/attachments/resolve` for images from this site and `/api/attachments/remote` for external images. Ordinary web links remain text.

## Attach files to application records {#references}

To add a product cover, register the use and its preview permission with `admin.New` in `bootstrap/app.go`. Import `services` from `github.com/dawnim/laravel-go-server/services`. If you are extending Simple, add the new entries to the [existing registration](https://github.com/dawnim/laravel-simple/blob/main/handlers/community/files.go) so the forum retains its permissions and detail handlers.

```go
admin.New(func(a *admin.Admin) {
    a.FileResources = services.FileResources{
        Scopes:             map[string]string{"product_cover": "Product cover"},
        PreviewPermissions: map[string]string{"product_cover": "shop.products.index"},
    }
})
```

Check that the current user can edit the product, then read `oldIDs` from the product record. Use the `owner` for the signed-in account. Synchronize the references, save the product, and bind the references to the product ID in one transaction.

```go
refs, err := owner.SyncReferences(ctx, "product_cover", oldIDs, selectedIDs, true)
if err != nil {
    return err
}
// Save the product with refs to obtain product.ID.
return services.BindAttachments(ctx, "shop_products", product.ID, refs)
```

The final `true` argument restricts uploads to images. `SyncReferences` validates the selection and returns the IDs to save on the product. Pass an empty `selectedIDs` to remove the cover. Define the table name in application code. To display titles and management links under **Original files**, use `Describe` to load those details in batches and apply your own access rules.

## Lay out one to nine images {#gallery}

Under **Settings → Photo layout**, choose Auto, Compact, or Square. Auto uses Square on mobile and Compact on desktop. The [forum](https://github.com/dawnim/laravel-simple/blob/main/resources/js/forum.ts) switches to the mobile layout when the viewport is 720 pixels wide or narrower. On touch devices, a viewport height of 520 pixels or less also activates this layout for landscape browsing.

Each pair below shows Compact on the left and Square on the right.

<img src="../../images/forum-layouts.webp" alt="Compact and square layouts for one to nine images" width="2590" height="1836">

The [topic card](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Post.vue) passes the selected `galleryMode` to the component. When using `ImageGallery` independently, you can pass `mode="auto"` to switch to Square at a container width of 520 pixels or less. The feed loads thumbnails. Selecting a thumbnail opens the corresponding original.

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

## Insert images in Markdown {#editor}

Add `<div id="editor"></div>` to the page and initialize the editor after mounting. Read the text with `editor.getValue()` on submit and call `editor.destroy()` before unmounting.

```ts
import { createMarkdownEditor, renderMarkdown, enhanceMarkdown } from '@dawnim/laravel-admin/editor'
import '@dawnim/laravel-admin/editor.css'

const editor = createMarkdownEditor(document.getElementById('editor')!, {
  render: renderMarkdown,
  enhance: enhanceMarkdown
})
```

This example enables editing and preview. The [forum composer](https://github.com/dawnim/laravel-simple/blob/main/resources/js/components/Composer.vue) also uses `imageUploader` for uploads and `imageLibrary` to select existing images. It stores references such as `![Tide pool](attachment:88)` in the text and resolves them through `attachmentURL` when rendering.
