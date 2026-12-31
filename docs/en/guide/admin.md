# Admin pages

An admin page connects a Vue component to a menu entry and an API endpoint. In **Community → Boards**, for example, an administrator can change a board’s name or choose an icon that appears on the website, in the PWA and in the native apps. For WeChat, [include the icon](./structure.md#board-icon) when you build the Mini Program.

## Match the component to the route

Simple uses `import.meta.glob` in [admin/src/main.ts](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) to register Vue files under `admin/src/views`. The page path is the relative file path without the extension. The server defines menus and permissions in [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go).

| Setting | Boards example | Purpose |
| --- | --- | --- |
| Component | `admin/src/views/bbs/boards.vue` | Renders the list and edit form |
| Menu `Path` | `/bbs/boards` | Selects the component to load |
| `resource` | `bbs/boards` | Combines with `baseURL` to request `/admin/bbs/boards` |
| `permission` | `bbs.boards` | Combines with an action, such as `bbs.boards.update` for the edit button |

`CrudPage` defaults to the permission prefix `app.<resource>`. Pages created by the [generator](./generator.md) use this default. Forum pages use `bbs.*`, so they set `permission` explicitly. The [server](./server.md) checks access on each request.

## Define the table and form together

This excerpt from the [Boards page](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue) shows `icon` only in the form. The `#icon` slot replaces the default input with an icon picker.

```vue
<script setup lang="ts">
import { CrudPage, IconPicker, type Field } from '@dawnim/laravel-admin'

const fields: Field[] = [
  { prop: 'name', label: 'Board name', required: true },
  { prop: 'sort', label: 'Order', type: 'number' },
  { prop: 'status', label: 'Status', options: [
    { label: 'Active', value: 1 }, { label: 'Disabled', value: 2 }
  ] },
  { prop: 'icon', label: 'Icon', list: false }
]
</script>

<template>
  <CrudPage resource="bbs/boards" permission="bbs.boards" title="Board" :fields="fields">
    <template #icon="{ form }"><IconPicker v-model="form.icon" /></template>
  </CrudPage>
</template>
```

| Goal | Field settings |
| --- | --- |
| Show a value in the table only | Set `readonly: true`. The form already excludes `id`, `created_at` and `updated_at` |
| Edit a value without showing a column | Set `list: false` |
| Enable or disable a record | Give `status` the numeric options `1` and `2`. The editor uses a switch and the filter uses a dropdown |
| Choose from other values | `options` renders up to six choices as radio buttons. Longer lists use a searchable dropdown |
| Upload an image or file | Use `type: 'image'` or `type: 'file'`. Set `attachmentId` to the name of the field that stores the attachment ID. See [Attachments and editor](./media.md) |

Save a new icon and refresh the forum home page. The new icon should appear next to the board name. For custom actions such as pinning or moving a topic, see how the [moderation page](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/Moderation.vue) combines `SearchBar`, `TableHeader` and `DataTable`.

## Add the admin to an existing Vue 3 project

Simple already includes the package. In another Vue 3 + Vite project, run the following from the project root with Node.js 22.12+, curl and jq. This installs the latest stable [GitHub release](https://github.com/dawnim/laravel-admin/releases/latest) and records the resolved version in the lockfile.

```sh
pkg=$(curl -fsSL https://api.github.com/repos/dawnim/laravel-admin/releases/latest |
  jq -er '.assets[].browser_download_url | select(endswith(".tgz"))') &&
npm install 'vue@^3.5' "$pkg"
```

Register the page in your entry point. This example assumes you have a `views/bbs/boards.vue` component and the corresponding menu and API on the server.

```ts
import { createAdmin } from '@dawnim/laravel-admin'
import '@dawnim/laravel-admin/style.css'

createAdmin({
  baseURL: '/admin',
  pages: { '/bbs/boards': () => import('./views/bbs/boards.vue') }
}).mount('#app')
```

Omit `pages` if you only need built-in pages. Local components take precedence when paths match. If the menu is missing, check that it is enabled and the role can view it. If the menu appears but the page fails to load, check that `Path` matches the key in `pages`, including case.
