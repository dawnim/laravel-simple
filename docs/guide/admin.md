# 后台页面

新增后台页面时，需要将 Vue 组件、菜单路径和管理接口对应起来。以「社区管理 → 版块管理」为例，在后台修改版块名称或图标后，网站、PWA 和 App 都会显示更新后的内容。微信小程序需要在构建时[包含所选图标](./structure.md#board-icon)。

## 页面如何找到接口

Simple 在 [admin/src/main.ts](https://github.com/dawnim/laravel-simple/blob/main/admin/src/main.ts) 中通过 `import.meta.glob` 注册 `admin/src/views` 下的 Vue 文件。文件相对路径去掉扩展名后就是页面路径。服务端在 [routes/admin.go](https://github.com/dawnim/laravel-simple/blob/main/routes/admin.go) 中声明菜单和权限。

| 设置 | 版块管理的值 | 作用 |
| --- | --- | --- |
| 组件文件 | `admin/src/views/bbs/boards.vue` | 提供列表和编辑表单 |
| 菜单 `Path` | `/bbs/boards` | 选择菜单时加载对应的组件 |
| `resource` | `bbs/boards` | 与 `baseURL` 组合，请求 `/admin/bbs/boards` |
| `permission` | `bbs.boards` | 与具体操作组合，例如 `bbs.boards.update` 控制修改按钮 |

`CrudPage` 默认使用 `app.<resource>` 作为权限前缀。[生成器](./generator.md)创建的页面可以沿用默认值。社区使用 `bbs.*` 权限，需要显式设置 `permission`。服务端还会独立[校验每次请求](./server.md)。

## 用一份字段配置生成列表和表单

下面节选自[版块管理页](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/boards.vue)。`icon` 字段只在表单中出现，`#icon` 插槽把默认输入框替换为图标选择器。

```vue
<script setup lang="ts">
import { CrudPage, IconPicker, type Field } from '@dawnim/laravel-admin'

const fields: Field[] = [
  { prop: 'name', label: '版块名称', required: true },
  { prop: 'sort', label: '排序', type: 'number' },
  { prop: 'status', label: '状态', options: [
    { label: '正常', value: 1 }, { label: '停用', value: 2 }
  ] },
  { prop: 'icon', label: '图标', list: false }
]
</script>

<template>
  <CrudPage resource="bbs/boards" permission="bbs.boards" title="版块" :fields="fields">
    <template #icon="{ form }"><IconPicker v-model="form.icon" /></template>
  </CrudPage>
</template>
```

| 需求 | 字段设置 |
| --- | --- |
| 列表显示，表单不可修改 | `readonly: true`。`id`、`created_at` 和 `updated_at` 默认不可编辑 |
| 表单可编辑，列表不显示 | `list: false` |
| 启用或停用 | `status` 提供数字选项 `1` 和 `2`。编辑时显示开关，筛选时显示下拉框 |
| 选择其他枚举值 | `options` 不超过 6 项时显示单选按钮，更多选项使用可搜索的下拉框 |
| 上传图片或文件 | 设 `type: 'image'` 或 `type: 'file'`，用 `attachmentId` 指定保存附件编号的字段。详见[附件与编辑器](./media.md) |

在后台修改图标并保存，刷新社区首页，确认版块名称旁显示新图标。如果需要置顶、移版等自定义操作，可参考[社区管理页](https://github.com/dawnim/laravel-simple/blob/main/admin/src/views/bbs/Moderation.vue)，用 `SearchBar`、`TableHeader` 和 `DataTable` 组合页面。

## 接入已有 Vue 3 项目

Simple 已完成接入。在已有的 Vue 3 + Vite 项目根目录执行。需要 Node.js 22.12+、curl 和 jq。命令从 [GitHub Releases](https://github.com/dawnim/laravel-admin/releases/latest) 获取最新正式版，项目锁文件记录本次安装的版本。

```sh
pkg=$(curl -fsSL https://api.github.com/repos/dawnim/laravel-admin/releases/latest |
  jq -er '.assets[].browser_download_url | select(endswith(".tgz"))') &&
npm install 'vue@^3.5' "$pkg"
```

在入口文件中注册页面。下例假设已有 `views/bbs/boards.vue`，且服务端提供对应菜单和接口。

```ts
import { createAdmin } from '@dawnim/laravel-admin'
import '@dawnim/laravel-admin/style.css'

createAdmin({
  baseURL: '/admin',
  pages: { '/bbs/boards': () => import('./views/bbs/boards.vue') }
}).mount('#app')
```

仅使用内置页面时可以省略 `pages`。若路径重复，项目注册的组件优先。菜单未出现时，检查当前角色的查看权限和菜单状态。菜单可见但页面无法打开时，检查 `Path` 与 `pages` 中的路径是否一致，包括大小写。
