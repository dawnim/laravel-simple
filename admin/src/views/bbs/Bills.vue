<template>
  <ElDialog
    v-model="visible"
    width="min(860px, 94vw)"
    align-center
    :title="user.name + ' · ' + t('积分流水')"
    @closed="$emit('close')"
  >
    <DataTable
      row-key="id"
      :loading="loading"
      :data="rows"
      :columns="columns"
      :pagination="pagination"
      @pagination:size-change="resize"
      @pagination:current-change="load"
    >
      <template #value="{ row }">
        <span :class="row.value > 0 ? 'text-success' : 'text-danger'"
          >{{ row.value > 0 ? '+' : '' }}{{ row.value }}</span
        >
      </template>
    </DataTable>
  </ElDialog>
</template>
<script setup lang="ts">
  import { ref, getCurrentInstance } from 'vue'
  import { ElDialog } from 'element-plus'
  import { DataTable, request, useList, dateLabel, type ColumnOption } from '@dawnim/laravel-admin'

  const { user } = defineProps<{ user: { id: number; name: string } }>()
  defineEmits<{ close: [] }>()
  const visible = ref(true)
  const t: (key: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
  const reasons = { topic: '发布长帖', moment: '发布动态', reply: '回复主题', adjust: '管理员调整' }
  type Bill = {
    id: number
    kind: keyof typeof reasons
    value: number
    before: number
    after: number
    remark: string
    admin_id: number
    created_at: number
  }
  const { rows, loading, load, pagination, resize } = useList<Bill>((params, signal) =>
    request('/bbs/users/' + user.id + '/bills', { params, signal })
  )
  const columns: ColumnOption<Bill>[] = [
    {
      prop: 'created_at',
      label: t('时间'),
      width: 164,
      formatter: (row) => dateLabel(row.created_at)
    },
    { prop: 'kind', label: t('类型'), minWidth: 106, formatter: (row) => t(reasons[row.kind]) },
    { prop: 'before', label: t('变动前'), width: 88 },
    { prop: 'value', label: t('变动值'), width: 88, useSlot: true },
    { prop: 'after', label: t('变动后'), width: 88 },
    { prop: 'remark', label: t('调整说明'), minWidth: 168, showOverflowTooltip: true }
  ]
</script>
