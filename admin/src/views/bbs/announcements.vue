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
              <ActionButton v-if="can('update')" type="secondary" @click="edit(row.id)" />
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
            :options="options"
          />
        </ElFormItem>
        <div class="flex flex-wrap" style="column-gap: 24px">
          <ElFormItem v-if="can('publish')" :label="t('发布')">
            <ElSwitch v-model="form.status" :active-value="1" :inactive-value="2" />
          </ElFormItem>
          <ElFormItem :label="t('展示时间')">
            <div class="flex flex-wrap gap-2">
              <ElSelect v-model="period" style="width: 120px" @change="range = null">
                <ElOption value="range" :label="t('时间区间')" />
                <ElOption value="starts_at" :label="t('仅设上线')" />
                <ElOption value="ends_at" :label="t('仅设下线')" />
              </ElSelect>
              <div v-if="period === 'range'" style="width: min(420px, 72vw)">
                <DateRangePicker
                  v-model="range"
                  datetime
                  :start-placeholder="t('发布后立即展示')"
                  :end-placeholder="t('不限时间')"
                  :default-time="[new Date(2000, 0, 1), new Date(2000, 0, 1, 23, 59, 59)]"
                />
              </div>
              <ElDatePicker v-else v-model="single" type="datetime" />
            </div>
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
  import { computed, ref, getCurrentInstance, watch } from 'vue'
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
    DateRangePicker,
    SearchBar,
    TableHeader,
    EditDialog,
    ActionButton,
    MarkdownEditor,
    SvgIcon,
    dateLabel,
    request,
    useResource,
    useList,
    useTableColumns,
    type Query
  } from '@dawnim/laravel-admin'
  import { useImages } from './images'
  import ContentPreview, { type ModerationItem } from './ContentPreview.vue'

  const t: (label: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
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
  const period = ref<'range' | 'starts_at' | 'ends_at'>('range')
  watch(form, ({ starts_at, ends_at }) => {
    period.value = starts_at && !ends_at ? 'starts_at' : ends_at && !starts_at ? 'ends_at' : 'range'
  })
  const range = computed<[Date, Date] | null>({
    get() {
      const { starts_at, ends_at } = form.value
      return starts_at && ends_at ? [new Date(starts_at * 1000), new Date(ends_at * 1000)] : null
    },
    set(dates) {
      form.value.starts_at = dates ? Math.floor(+dates[0] / 1000) : null
      form.value.ends_at = dates ? Math.floor(+dates[1] / 1000) : null
    }
  })
  const single = computed<Date | null>({
    get() {
      const time = period.value === 'starts_at' ? form.value.starts_at : form.value.ends_at
      return time ? new Date(time * 1000) : null
    },
    set(value) {
      if (period.value !== 'range') form.value[period.value] = value ? Math.floor(+value / 1000) : null
    }
  })
  const { options, clearImages } = useImages(() => base + '/' + id.value)
  watch(visible, (open) => {
    if (!open) clearImages()
  })
  async function publish(id: number, value: number) {
    await request(base + '/' + id + '/publish', { method: 'PATCH', data: { value } })
    ElMessage.success(t('操作成功'))
    await load()
  }
</script>
