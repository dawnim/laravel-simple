<template>
  <CrudPage resource="articles" title="文章" :fields="fields">
    <template #toolbar="{ reload, filters, can }">
      <TransferActions
        resource="articles"
        title="文章"
        :filters="filters"
        :allow-import="can('import')"
        :allow-export="can('export')"
        @changed="reload(1)"
      />
    </template>
  </CrudPage>
</template>

<script setup lang="ts">
import { CrudPage, TransferActions, type Field } from '@dawnim/laravel-admin'

const fields: Field[] = [
  { prop: 'id', label: 'ID', readonly: true, minWidth: 80 },
  { prop: 'title', label: '标题', required: true, minWidth: 240 },
  { prop: 'content', label: '正文', type: 'markdown', required: true, list: false },
  {
    prop: 'status', label: '状态', required: true,
    options: [
      { label: '启用', value: 1 },
      { label: '禁用', value: 2 }
    ]
  },
  { prop: 'created_at', label: '创建时间', readonly: true, minWidth: 180 },
  { prop: 'updated_at', label: '更新时间', readonly: true, minWidth: 180 }
]
</script>
