<template>
  <CrudPage resource="bbs/boards" permission="bbs.boards" title="版块" :fields="fields">
    <template #icon="{ form }"><IconPicker v-model="form.icon" /></template>
  </CrudPage>
</template>
<script setup lang="ts">
  import { CrudPage, IconPicker, type Field } from '@dawnim/laravel-admin'

  const fields: Field[] = [
    { prop: 'id', label: 'ID', readonly: true, minWidth: 80 },
    { prop: 'name', label: '版块名称', required: true, minWidth: 160 },
    { prop: 'icon', label: '图标', list: false },
    { prop: 'description', label: '简介', type: 'textarea', minWidth: 240 },
    { prop: 'sort', label: '排序', type: 'number', minWidth: 90 },
    {
      prop: 'status',
      label: '状态',
      minWidth: 100,
      options: [
        { label: '正常', value: 1 },
        { label: '停用', value: 2 }
      ]
    },
    { prop: 'created_at', label: '创建时间', readonly: true, minWidth: 170 }
  ]
</script>
