<template>
  <ElDialog
    v-model="visible"
    width="min(860px, 94vw)"
    align-center
    :title="user.name + ' · ' + t('账户明细')"
    @closed="$emit('close')"
  >
    <ElRadioGroup v-model="ledger" class="mb-4">
      <ElRadioButton v-if="hasAuth('bbs.users.bills')" value="score-bills">{{
        t('积分流水')
      }}</ElRadioButton>
      <ElRadioButton v-if="hasAuth('bbs.users.balance')" value="bills">{{
        t('余额流水')
      }}</ElRadioButton>
    </ElRadioGroup>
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
  import { ref, watch, getCurrentInstance } from 'vue'
  import { ElDialog, ElRadioButton, ElRadioGroup } from 'element-plus'
  import {
    DataTable,
    request,
    useAuth,
    useList,
    dateLabel,
    type ColumnOption
  } from '@dawnim/laravel-admin'
  import { billReasons, type Bill } from '../../../../resources/js/types'

  const { user } = defineProps<{ user: { id: number; name: string } }>()
  defineEmits<{ close: [] }>()
  const visible = ref(true)
  const { hasAuth } = useAuth()
  const ledger = ref(hasAuth('bbs.users.bills') ? 'score-bills' : 'bills')
  const t: (key: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
  const { rows, loading, load, pagination, resize } = useList<Bill>((params, signal) =>
    request('/bbs/users/' + user.id + '/' + ledger.value, { params, signal })
  )
  watch(ledger, () => {
    rows.value = []
    return load(1)
  })
  const columns: ColumnOption<Bill & { remark?: string }>[] = [
    {
      prop: 'created_at',
      label: t('时间'),
      width: 164,
      formatter: (row) => dateLabel(row.created_at)
    },
    { prop: 'kind', label: t('类型'), minWidth: 106, formatter: (row) => t(billReasons[row.kind]) },
    { prop: 'before', label: t('变动前'), width: 88 },
    { prop: 'value', label: t('变动值'), width: 88, useSlot: true },
    { prop: 'after', label: t('变动后'), width: 88 },
    { prop: 'remark', label: t('调整说明'), minWidth: 168, showOverflowTooltip: true }
  ]
</script>
