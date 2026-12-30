<template>
  <div class="art-full-height">
    <SearchBar
      v-model="filters"
      single-row
      @search="search(filters)"
      @reset="search((filters = {}))"
    >
      <ElFormItem :label="t('标题')">
        <ElInput
          v-model.trim="filters.keyword"
          clearable
          :placeholder="t('请输入公告标题')"
          @clear="search(filters)"
        />
      </ElFormItem>
      <ElFormItem :label="t('发布状态')">
        <ElSelect
          v-model="filters.status"
          clearable
          :placeholder="t('请选择')"
          @change="search(filters)"
        >
          <ElOption :label="t('已发布')" :value="1" />
          <ElOption :label="t('草稿')" :value="2" />
        </ElSelect>
      </ElFormItem>
    </SearchBar>
    <ElCard class="art-table-card" shadow="never">
      <TableHeader v-model:columns="columnChecks" :loading="loading" @refresh="load()">
        <template #left>
          <ElButton v-if="can('store')" @click="edit()">
            <template #icon><SvgIcon icon="ri:add-fill" /></template>{{ t('新增') }}
          </ElButton>
        </template>
      </TableHeader>
      <DataTable
        row-key="id"
        :loading="loading"
        :data="rows"
        :columns="columns"
        :pagination="pagination"
        @pagination:size-change="resize"
        @pagination:current-change="load"
      >
        <template #title="{ row }">
          <ElLink type="primary" @click="preview = row">{{ row.title }}</ElLink>
        </template>
        <template #status="{ row }">
          <ElSwitch
            v-if="can('publish')"
            inline-prompt
            :active-text="t('已发布')"
            :inactive-text="t('草稿')"
            :aria-label="t('发布状态')"
            :model-value="row.status === 1"
            @change="publish(row.id, $event ? 1 : 2)"
          />
          <ElTag v-else :type="row.status === 1 ? 'success' : 'info'">{{
            t(row.status === 1 ? '已发布' : '草稿')
          }}</ElTag>
        </template>
        <template #operation="{ row }">
          <div class="flex gap-2">
            <ActionButton type="success" @click="preview = row" />
            <template v-if="row.status === 2 || can('publish')">
              <ActionButton v-if="can('update')" type="secondary" @click="open(row)" />
              <ActionButton v-if="can('destroy')" type="error" @click="remove(row.id)" />
            </template>
          </div>
        </template>
      </DataTable>
    </ElCard>
    <EditDialog
      v-model="visible"
      :title="t(id ? '编辑公告' : '新增公告')"
      width="min(1040px, 94vw)"
      :saving="saving"
      :reading="reading"
      @submit="submit()"
    >
      <ElForm ref="formRef" :model="form" label-width="auto" @submit.prevent>
        <ElFormItem
          :label="t('标题')"
          prop="title"
          :rules="{ required: true, message: t('请输入公告标题') }"
        >
          <ElInput v-model.trim="form.title" maxlength="128" show-word-limit />
        </ElFormItem>
        <ElFormItem
          :label="t('正文')"
          prop="content"
          :rules="{ required: true, message: t('请填写公告正文') }"
        >
          <MarkdownEditor
            v-if="!reading"
            v-model="form.content"
            height="min(420px, 46vh)"
            :options="{ render, mediaUploader: undefined }"
          />
        </ElFormItem>
        <div class="flex flex-wrap" style="column-gap: 24px">
          <ElFormItem v-if="can('publish')" :label="t('发布')">
            <ElSwitch v-model="form.status" :active-value="1" :inactive-value="2" />
          </ElFormItem>
          <ElFormItem
            v-for="key in dates"
            :key="key"
            :label="t(key === 'starts_at' ? '上线时间' : '下线时间')"
          >
            <ElDatePicker
              type="datetime"
              :model-value="form[key] ? new Date(form[key]! * 1000) : null"
              :placeholder="t(key === 'starts_at' ? '发布后立即展示' : '不限时间')"
              @update:model-value="
                (d: Date | null) => (form[key] = d ? Math.floor(d.getTime() / 1000) : null)
              "
            />
          </ElFormItem>
        </div>
      </ElForm>
    </EditDialog>
    <ContentPreview
      v-if="preview"
      resource="announcements"
      :item="preview"
      @close="preview = undefined"
    />
  </div>
</template>
<script setup lang="ts">
  import { ref, getCurrentInstance, watch, onBeforeUnmount } from 'vue'
  import { useRoute } from 'vue-router'
  import {
    ElCard,
    ElButton,
    ElForm,
    ElFormItem,
    ElSwitch,
    ElInput,
    ElLink,
    ElTag,
    ElDatePicker,
    ElSelect,
    ElOption,
    ElMessage
  } from 'element-plus'
  import {
    DataTable,
    SearchBar,
    TableHeader,
    EditDialog,
    ActionButton,
    MarkdownEditor,
    SvgIcon,
    dateLabel,
    request,
    requestBlob,
    useResource,
    useList,
    useTableColumns,
    type Query
  } from '@dawnim/laravel-admin'
  import { renderMarkdown } from '@dawnim/laravel-admin/editor'
  import ContentPreview, { type ModerationItem } from './ContentPreview.vue'

  const t: (label: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
  const dates = ['starts_at', 'ends_at'] as const
  type Announcement = ModerationItem & {
    status: number
    starts_at: number | null
    ends_at: number | null
  }
  const filters = ref<Query>({})
  const preview = ref<Announcement>()
  const base = '/bbs/announcements'
  const { rows, loading, load, pagination, resize, search } = useList<Announcement>(
    (params, signal) => request(base, { params, signal })
  )
  const { can, form, formRef, visible, reading, saving, id, edit, submit, remove } = useResource(
    'bbs/announcements',
    () => ({
      title: '',
      content: '',
      status: 2,
      starts_at: null as number | null,
      ends_at: null as number | null
    }),
    () => load(),
    'bbs.announcements'
  )
  const { columns, columnChecks } = useTableColumns<Announcement>(() => [
    { prop: 'id', label: 'ID', width: 80 },
    { prop: 'title', label: t('标题'), minWidth: 232, useSlot: true, showOverflowTooltip: true },
    { prop: 'status', label: t('发布状态'), minWidth: 110, useSlot: true },
    {
      prop: 'starts_at',
      label: t('上线时间'),
      minWidth: 168,
      formatter: (r) => (r.starts_at ? dateLabel(r.starts_at) : t('发布后立即展示'))
    },
    {
      prop: 'ends_at',
      label: t('下线时间'),
      minWidth: 168,
      formatter: (r) => (r.ends_at ? dateLabel(r.ends_at) : t('不限时间'))
    },
    {
      prop: 'updated_at',
      label: t('更新时间'),
      minWidth: 168,
      formatter: (r) => dateLabel(r.updated_at)
    },
    { prop: 'operation', label: t('操作'), width: 146, fixed: 'right', useSlot: true }
  ])
  const route = useRoute()
  watch(
    () => route.fullPath,
    async () => {
      if (route.path === base && route.query.record)
        preview.value = await request<Announcement>(base + '/' + Number(route.query.record))
    },
    { immediate: true }
  )
  const images = new Map<number, string>()
  function clearImages() {
    images.forEach((url) => URL.revokeObjectURL(url))
    images.clear()
  }
  onBeforeUnmount(clearImages)
  watch(visible, (open) => {
    if (!open) clearImages()
  })
  async function open(row: Announcement) {
    const ids = row.image_ids || []
    const blobs = await Promise.all(
      ids.map((id) => requestBlob(base + '/' + row.id + '/attachments/' + id))
    )
    ids.forEach((id, i) => images.set(id, URL.createObjectURL(blobs[i])))
    await edit(row.id)
  }
  function render(text: string) {
    return renderMarkdown(text, {
      privateAttachments: true,
      attachmentURL: (id) => images.get(id) || ''
    })
  }
  async function publish(id: number, value: number) {
    await request(base + '/' + id + '/publish', { method: 'PATCH', data: { value } })
    ElMessage.success(t('操作成功'))
    await load()
  }
</script>
