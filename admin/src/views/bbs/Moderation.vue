<template>
  <div class="art-full-height">
    <SearchBar v-model="query" single-row @search="search(query)" @reset="search(query = {})">
      <ElFormItem :label="t('关键词')">
        <ElInput
          v-model.trim="query.keyword"
          :placeholder="t(userPage ? '请输入用户名、昵称或编号' : '请输入关键词')"
          clearable
          @clear="search(query)"
        />
      </ElFormItem>
      <ElFormItem :label="t('状态')">
        <ElSelect v-model="query.status" clearable :placeholder="t('请选择')" @change="search(query)">
          <ElOption :label="t(userPage ? '正常' : '显示')" :value="1" />
          <ElOption :label="t(userPage ? '停用' : '隐藏')" :value="2" />
        </ElSelect>
      </ElFormItem>
    </SearchBar>
    <ElCard class="art-table-card" shadow="never">
      <TableHeader v-model:columns="columnChecks" :loading="loading" @refresh="load()">
        <template #left>
          <ElSpace v-if="chat">
            <span>{{ t('全站聊天室') }}</span>
            <ElSwitch
              :model-value="lobby"
              :disabled="!can('manage')"
              :aria-label="t('全站聊天室')"
              @change="open('manage', lobby ? '关闭聊天室' : '开启聊天室', +!lobby)"
            />
          </ElSpace>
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
        <template #author="{ row }">
          <div class="flex items-center gap-2">
            <Avatar :user="row.author || row" style="width: 31px; height: 31px" />
            <div class="truncate">
              {{ (row.author || row).name }}
              <div class="handle truncate">@{{ (row.author || row).username }}</div>
            </div>
          </div>
        </template>
        <template #content="{ row }">
          <div class="flex items-center gap-2">
            <ElTag v-if="row.pinned_at" size="small" type="danger">{{ t('置顶') }}</ElTag>
            <ElTag v-if="row.locked_at" size="small" type="warning">{{ t('锁定') }}</ElTag>
            <button class="summary truncate" type="button" @click="preview = row">{{ summary(row) }}</button>
          </div>
          <div v-if="row.region" class="handle truncate">{{ row.region }}</div>
        </template>
        <template #status="{ row }">
          <StatusSwitch
            v-if="userPage && can('status')"
            :model-value="row.status"
            :save="(value: number) => open('status', value === 1 ? '恢复账号' : '停用账号', value, row)"
          />
          <StatusTag v-else-if="userPage" :status="row.status" />
          <ElSwitch
            v-else-if="can(chat ? 'hide' : 'status')"
            :model-value="chat ? !row.hidden_at : row.status === 1"
            inline-prompt
            :active-text="t('显示')"
            :inactive-text="t('隐藏')"
            :aria-label="t('状态')"
            @change="open(chat ? 'hide' : 'status', $event ? '恢复展示' : '隐藏内容', chat ? +!$event : $event ? 1 : 2, row)"
          />
          <ElTag v-else-if="chat ? row.hidden_at : row.status === 2" type="info">{{ t('隐藏') }}</ElTag>
          <ElTag v-else type="success">{{ t('显示') }}</ElTag>
        </template>
        <template #operation="{ row }">
          <div class="flex gap-2">
            <ActionButton v-if="!userPage" type="success" @click="preview = row" />
            <ActionButton
              v-if="topic && can('pin')"
              type="primary"
              :icon="row.pinned_at ? 'ri:pushpin-fill' : 'ri:pushpin-line'"
              :tool-tip="t(row.pinned_at ? '取消置顶' : '置顶')"
              @click="open('pin', row.pinned_at ? '取消置顶' : '置顶', +!row.pinned_at, row)"
            />
            <ActionButton
              v-if="topic && can('lock')"
              type="secondary"
              :icon="row.locked_at ? 'ri:lock-unlock-line' : 'ri:lock-line'"
              :tool-tip="t(row.locked_at ? '解除锁定' : '锁定')"
              @click="open('lock', row.locked_at ? '解除锁定' : '锁定', +!row.locked_at, row)"
            />
            <ActionButton
              v-if="topic && can('move')"
              type="info"
              icon="ri:folder-transfer-line"
              :tool-tip="t('移动版块')"
              @click="open('move', '移动版块', 0, row)"
            />
            <ActionButton
              v-if="(userPage || chat) && hasAuth('bbs.users.mute')"
              type="secondary"
              icon="ri:volume-mute-line"
              :tool-tip="t('设置禁言')"
              @click="open('mute', '设置禁言', 86400, row)"
            />
            <ActionButton
              v-if="(topic || resource === 'replies') && can('destroy')"
              type="error"
              @click="open('destroy', '删除', 1, row)"
            />
          </div>
        </template>
      </DataTable>
    </ElCard>

    <EditDialog
      v-model="visible"
      :title="t(action.title)"
      :saving="saving"
      :submit-label="t('确认')"
      @submit="submit"
    >
      <ElForm label-width="90px">
        <ElFormItem v-if="action.item" :label="t('操作对象')"
          ><div class="truncate">{{
            action.name === 'mute' || userPage
              ? (action.item.author || action.item).name
              : summary(action.item)
          }}</div></ElFormItem
        >
        <ElFormItem v-if="action.name === 'move'" :label="t('目标版块')">
          <ElSelect v-model="action.value" filterable :placeholder="t('请选择')">
            <ElOption
              v-for="b in boards"
              :key="b.id"
              :label="b.name"
              :value="b.id"
              :disabled="b.id === action.item?.board_id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem v-if="action.name === 'mute'" :label="t('禁言时长')">
          <ElRadioGroup v-model="action.value">
            <ElRadio v-for="entry in durations" :key="entry.seconds" :value="entry.seconds">{{
              t(entry.label)
            }}</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem v-if="action.name === 'manage'" :label="t('影响范围')">{{
          t(lobby ? '关闭后所有用户将退出大厅，保留聊天记录。' : '所有登录用户均可进入大厅。')
        }}</ElFormItem>
        <ElFormItem v-if="action.name !== 'manage'" :label="t('操作原因')"
          ><ElInput
            v-model.trim="action.reason"
            type="textarea"
            :rows="2"
            maxlength="200"
            show-word-limit
            :placeholder="t('选填，记录在操作日志中')"
        /></ElFormItem>
      </ElForm>
    </EditDialog>
    <ContentPreview v-if="preview" :item="preview" :resource="resource" @close="preview = undefined" />
  </div>
</template>

<script setup lang="ts">
  import { getCurrentInstance, ref, shallowRef } from 'vue'
  import {
    ElCard,
    ElForm,
    ElFormItem,
    ElInput,
    ElMessage,
    ElOption,
    ElRadio,
    ElRadioGroup,
    ElSelect,
    ElSpace,
    ElSwitch,
    ElTag
  } from 'element-plus'
  import {
    ActionButton,
    DataTable,
    EditDialog,
    SearchBar,
    StatusSwitch,
    StatusTag,
    TableHeader,
    dateLabel,
    request,
    useAuth,
    useList,
    useTableColumns,
    type PageData,
    type Query
  } from '@dawnim/laravel-admin'
  import Avatar from '../../../../resources/js/Avatar.vue'
  import ContentPreview, { type ModerationItem } from './ContentPreview.vue'
  const t: (label: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
  const { resource } = defineProps<{ resource: 'topics' | 'replies' | 'messages' | 'users' }>()
  const topic = resource === 'topics'
  const chat = resource === 'messages'
  const userPage = resource === 'users'
  const { hasAuth } = useAuth()
  const can = (action: string) => hasAuth(`bbs.${resource}.${action}`)
  const query = ref<Query>({})
  const lobby = ref(false)
  const preview = shallowRef<ModerationItem>()
  const { rows, loading, load, pagination, resize, search } = useList<ModerationItem>(
    async (params, signal) => {
      const data = await request<PageData<ModerationItem> & { lobby_enabled: boolean }>('/bbs/' + resource, {
        params,
        signal
      })
      if (chat) lobby.value = data.lobby_enabled
      return data
    }
  )
  const { columns, columnChecks } = useTableColumns<ModerationItem>(() => [
    { prop: 'id', label: 'ID', width: 74 },
    { prop: 'author', label: t(userPage ? '用户' : '作者'), minWidth: 172, useSlot: true },
    ...(userPage
      ? [
          { prop: 'unique_id', label: t('用户编号'), minWidth: 142, showOverflowTooltip: true },
          {
            prop: 'muted_until',
            label: t('禁言截止'),
            minWidth: 175,
            formatter: (row: ModerationItem) =>
              row.muted_until > Date.now() / 1000 ? dateLabel(row.muted_until) : '—'
          }
        ]
      : [{ prop: 'content', label: t(topic ? '主题' : '内容'), minWidth: 235, useSlot: true }]),
    ...(topic
      ? [
          { prop: 'board_name', label: t('版块'), minWidth: 112, showOverflowTooltip: true },
          { prop: 'reply_count', label: t('回复'), width: 76 }
        ]
      : []),
    ...(resource === 'replies' ? [{ prop: 'topic_id', label: t('主题 ID'), width: 108 }] : []),
    {
      prop: 'created_at',
      label: t(userPage ? '注册时间' : '发布时间'),
      width: 175,
      formatter: (row) => dateLabel(row.created_at)
    },
    { prop: 'status', label: t('状态'), width: 100, useSlot: true },
    {
      prop: 'operation',
      label: t('操作'),
      width: topic ? 226 : userPage ? 86 : 108,
      fixed: 'right',
      useSlot: true,
      visible: !userPage || can('mute')
    }
  ])

  function summary(row: ModerationItem) {
    return row.title || row.text || row.content || (row.attachments?.[0]?.name ?? t('[图片]'))
  }

  const durations = [
    { seconds: 3600, label: '1 小时' },
    { seconds: 86400, label: '1 天' },
    { seconds: 604800, label: '7 天' },
    { seconds: 0, label: '解除禁言' }
  ]
  type Board = { id: number; name: string }
  const boards = ref<Board[]>([])
  const saving = ref(false)
  const visible = ref(false)
  const action = ref<{ name: string; title: string; value?: number; item?: ModerationItem; reason: string }>({
    name: '',
    title: '',
    reason: ''
  })
  async function open(name: string, title: string, value: number, item?: ModerationItem) {
    if (name === 'move') {
      const params = { status: 1, per_page: 0 }
      boards.value = (await request<PageData<Board>>('/bbs/boards', { params })).items
    }
    action.value = { name, title, value: name === 'move' ? undefined : value, item, reason: '' }
    visible.value = true
  }
  async function submit() {
    const { name, value, item, reason } = action.value
    if (value === undefined) return ElMessage.warning(t('请选择目标版块'))
    const path =
      name === 'manage'
        ? '/bbs/lobby'
        : name === 'mute'
          ? `/bbs/users/${item!.author?.id || item!.id}/mute`
          : `/bbs/${resource}/${item!.id}/${name}`
    saving.value = true
    try {
      await request(path, {
        method: 'PATCH',
        data: { value: name === 'mute' && value ? Math.floor(Date.now() / 1000) + value : value, reason }
      })
      visible.value = false
      ElMessage.success(t('操作成功'))
      await load()
    } finally {
      saving.value = false
    }
  }
</script>

<style scoped>
  .handle {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 18px;
  }
  .summary {
    text-align: left;
    cursor: pointer;
    color: inherit;
  }
  .summary:hover {
    color: var(--el-color-primary);
  }
</style>
