<template>
  <div class="art-full-height">
    <SearchBar v-model="query" single-row @search="search(query)" @reset="search((query = {}))">
      <ElFormItem :label="t('关键词')">
        <ElInput
          v-model.trim="query.keyword"
          :placeholder="
            t(
              userPage
                ? emailAccess('filter')
                  ? '用户名、昵称、编号或邮箱'
                  : '请输入用户名、昵称或编号'
                : '请输入关键词'
            )
          "
          clearable
          @clear="search(query)"
        />
      </ElFormItem>
      <ElFormItem :label="t('状态')">
        <ElSelect
          v-model="query.status"
          clearable
          :placeholder="t('请选择')"
          @change="search(query)"
        >
          <ElOption :label="t(userPage ? '正常' : '显示')" :value="1" />
          <ElOption :label="t(userPage ? '停用' : '隐藏')" :value="2" />
        </ElSelect>
      </ElFormItem>
    </SearchBar>
    <ElCard class="art-table-card" shadow="never">
      <TableHeader v-model:columns="columnChecks" :loading="loading" @refresh="load()">
        <template #left>
          <ElSpace v-if="chat">
            <span>{{ t('聊天广场') }}</span>
            <ElSwitch
              :model-value="lobby"
              :disabled="!can('manage')"
              :aria-label="t('聊天广场')"
              @change="open('manage', lobby ? '关闭广场' : '开启广场', +!lobby)"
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
        @sort-change="sort"
        @pagination:size-change="resize"
        @pagination:current-change="load"
      >
        <template #author="{ row }">
          <div class="flex items-center gap-2">
            <Avatar :user="row.author || row" style="width: 31px; height: 31px" />
            <div class="truncate">
              {{ (row.author || row).name }}
              <ElTag
                v-if="userPage && row.muted_until > Date.now() / 1000"
                size="small"
                type="warning"
                :title="t('禁言截止') + ' ' + dateLabel(row.muted_until)"
                >{{ t('禁言中') }}</ElTag
              >
              <div class="handle truncate"> @{{ (row.author || row).username }} </div>
            </div>
          </div>
        </template>
        <template #content="{ row }">
          <div class="flex items-center gap-2">
            <ElTag v-if="row.pinned_at" size="small" type="danger">{{ t('置顶') }}</ElTag>
            <ElTag v-if="row.locked_at" size="small" type="warning">{{ t('锁定') }}</ElTag>
            <button class="summary truncate" type="button" @click="preview = row">
              {{ summary(row) }}
            </button>
          </div>
          <div v-if="row.region" class="handle truncate">{{ row.region }}</div>
        </template>
        <template #moderator="{ row }">
          <ElSwitch
            v-if="can('moderate')"
            :model-value="!!row.moderator"
            :aria-label="t('社区管理权限')"
            @change="
              open('moderate', $event ? '授予社区管理权限' : '撤销社区管理权限', +$event, row)
            "
          />
          <span v-else>{{ t(row.moderator ? '是' : '否') }}</span>
        </template>
        <template #status="{ row }">
          <StatusSwitch
            v-if="userPage && can('status')"
            :model-value="row.status"
            :save="
              (value: number) => open('status', value === 1 ? '恢复账号' : '停用账号', value, row)
            "
          />
          <StatusTag v-else-if="userPage" :status="row.status" />
          <ElSwitch
            v-else-if="can(chat ? 'hide' : 'status')"
            :model-value="chat ? !row.hidden_at : row.status === 1"
            inline-prompt
            :active-text="t('显示')"
            :inactive-text="t('隐藏')"
            :aria-label="t('状态')"
            @change="
              open(
                chat ? 'hide' : 'status',
                $event ? '恢复展示' : '隐藏内容',
                chat ? +!$event : $event ? 1 : 2,
                row
              )
            "
          />
          <ElTag v-else-if="chat ? row.hidden_at : row.status === 2" type="info">{{
            t('隐藏')
          }}</ElTag>
          <ElTag v-else type="success">{{ t('显示') }}</ElTag>
        </template>
        <template #operation="{ row }">
          <div class="flex gap-2">
            <template v-if="userPage">
              <ActionButton
                v-if="can('update')"
                type="secondary"
                :tool-tip="t('修改资料')"
                @click="open('update', '修改资料', 0, row)"
              />
              <ActionButton
                v-if="can('password')"
                type="info"
                icon="ri:key-line"
                :tool-tip="t('重置密码')"
                @click="resetPassword(row)"
              />
              <ActionButton
                v-if="can('adjust')"
                type="primary"
                icon="ri:coins-line"
                :tool-tip="t('调整积分')"
                @click="open('adjust', '调整积分', 0, row)"
              />
              <ActionButton
                v-if="can('bills') || can('balance')"
                type="success"
                icon="ri:bill-line"
                :tool-tip="t('账户明细')"
                @click="account = row"
              />
              <ActionButton
                v-if="canDevices"
                type="primary"
                icon="ri:device-line"
                :tool-tip="t('登录设备')"
                @click="
                  $router.push({
                    path: '/monitor/devices',
                    query: { unique_id: row.unique_id }
                  })
                "
              />
            </template>
            <ActionButton v-if="!userPage" type="success" @click="preview = row" />
            <ActionButton
              v-if="!userPage && can('update')"
              type="secondary"
              @click="editing = row"
            />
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
              v-if="!userPage && can('destroy')"
              type="error"
              @click="open('destroy', '删除', 1, row)"
            />
          </div>
        </template>
      </DataTable>
    </ElCard>

    <Bills v-if="account" :user="account" @close="account = undefined" />
    <EditDialog
      v-model="visible"
      :title="t(action.title)"
      :saving="saving"
      :submit-label="t('确认')"
      @submit="submit"
    >
      <ElForm label-width="90px">
        <ElFormItem v-if="action.item" :label="t('操作对象')"
          ><div class="truncate">
            {{
              action.name === 'mute' || userPage
                ? (action.item.author || action.item).name
                : summary(action.item)
            }}
          </div></ElFormItem
        >
        <template v-if="action.name === 'update'">
          <ElFormItem :label="t('昵称')" required>
            <ElInput v-model.trim="edit.name" maxlength="40" />
          </ElFormItem>
          <ElFormItem v-if="emailAccess('write') || emailAccess('read')" :label="t('邮箱')">
            <ElInput
              v-model.trim="edit.email"
              maxlength="255"
              :disabled="!emailAccess('write')"
              :placeholder="t('留空不修改')"
            />
          </ElFormItem>
        </template>
        <template v-if="action.name === 'adjust'">
          <ElFormItem :label="t('可用积分')">{{ action.item?.score }}</ElFormItem>
          <ElFormItem :label="t('调整方向')">
            <ElRadioGroup v-model="edit.direction">
              <ElRadio :value="1">{{ t('上分') }}</ElRadio>
              <ElRadio :value="-1">{{ t('下分') }}</ElRadio>
            </ElRadioGroup>
          </ElFormItem>
          <ElFormItem :label="t('调整积分')" required>
            <ElInputNumber
              v-model="action.value"
              :min="1"
              :precision="0"
              :max="edit.direction === -1 ? action.item?.score : undefined"
            />
          </ElFormItem>
        </template>
        <ElFormItem v-if="action.name === 'moderate' && action.value" :label="t('影响范围')">{{
          t('可编辑、删除主题、回复和聊天广场消息，并封禁普通用户。')
        }}</ElFormItem>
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
          <small class="handle">{{ t('禁言期间可登录和浏览，不能发帖、回复或发送消息。') }}</small>
        </ElFormItem>
        <ElFormItem v-if="action.name === 'manage'" :label="t('影响范围')">{{
          t(lobby ? '关闭后所有用户将退出广场，保留聊天记录。' : '所有登录用户均可进入广场。')
        }}</ElFormItem>
        <ElFormItem
          v-if="!['manage', 'update'].includes(action.name)"
          :required="action.name === 'adjust'"
          :label="t('操作原因')"
          ><ElInput
            v-model.trim="action.reason"
            type="textarea"
            :rows="2"
            maxlength="200"
            show-word-limit
            :placeholder="
              t(action.name === 'adjust' ? '请填写调整说明' : '选填，记录在操作日志中')
            "
        /></ElFormItem>
      </ElForm>
    </EditDialog>
    <ContentPreview
      v-if="preview"
      :item="preview"
      :resource="resource"
      @close="preview = undefined"
    />
    <ContentEdit
      v-if="editing && resource !== 'users'"
      :item="editing"
      :resource="resource"
      @close="editing = undefined"
      @saved="load()"
    />
  </div>
</template>

<script setup lang="ts">
  import { getCurrentInstance, ref, shallowRef, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import {
    ElCard,
    ElForm,
    ElFormItem,
    ElInput,
    ElInputNumber,
    ElMessage,
    ElMessageBox,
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
    validPassword,
    type PageData,
    type Query
  } from '@dawnim/laravel-admin'
  import Bills from './Bills.vue'
  import Avatar from '../../../../resources/js/components/Avatar.vue'
  import ContentPreview, { type ModerationItem } from './ContentPreview.vue'
  import ContentEdit from './ContentEdit.vue'
  const t: (label: string) => string = getCurrentInstance()!.appContext.config.globalProperties.$t
  const { resource } = defineProps<{
    resource: 'topics' | 'replies' | 'messages' | 'users'
  }>()
  const topic = resource === 'topics'
  const chat = resource === 'messages'
  const userPage = resource === 'users'
  const { hasAuth, allowField } = useAuth()
  const canDevices = ref(false)
  const emailAccess = (action: string) => allowField('bbs.users.email', action)
  const can = (action: string) => hasAuth(`bbs.${resource}.${action}`)
  const route = useRoute()
  const query = ref<Query>({})
  const lobby = ref(false)
  const account = shallowRef<ModerationItem>()
  const edit = ref({ name: '', email: '', direction: 1, requestId: '' })
  const preview = shallowRef<ModerationItem>()
  const editing = shallowRef<ModerationItem>()
  const { rows, filters, loading, load, pagination, resize, search, sort } =
    useList<ModerationItem>(async (params, signal) => {
      const data = await request<
        PageData<ModerationItem> & { lobby_enabled: boolean; can_view_devices: boolean }
      >('/bbs/' + resource, { params, signal })
      if (chat) lobby.value = data.lobby_enabled
      if (userPage) canDevices.value = data.can_view_devices
      return data
    })
  if (route.query.record) filters.value = query.value = { keyword: '#' + route.query.record }
  watch(
    () => route.fullPath,
    () => {
      if (route.path === '/bbs/' + resource && route.query.record)
        search((query.value = { keyword: '#' + route.query.record }))
    }
  )
  const hasActions =
    !userPage || ['update', 'password', 'adjust', 'bills', 'balance', 'mute'].some(can)
  const table = useTableColumns<ModerationItem>(() => [
    { prop: 'id', label: 'ID', width: userPage ? 58 : 74 },
    {
      prop: 'author',
      label: t(userPage ? '用户' : '作者'),
      minWidth: userPage ? 146 : 172,
      useSlot: true
    },
    ...(userPage
      ? [
          { prop: 'score', label: t('可用积分'), minWidth: 82 },
          { prop: 'balance', label: t('余额'), minWidth: 82, visible: can('balance') },
          {
            prop: 'moderator',
            label: t('社区管理权限'),
            minWidth: 110,
            useSlot: true
          },
          ...(emailAccess('read')
            ? [
                {
                  prop: 'email',
                  label: t('邮箱'),
                  minWidth: 165,
                  showOverflowTooltip: true,
                  sortable: emailAccess('sort') ? ('custom' as const) : false
                }
              ]
            : []),
          {
            prop: 'unique_id',
            label: t('用户编号'),
            minWidth: 94,
            showOverflowTooltip: true
          },
          {
            prop: 'muted_until',
            label: t('禁言截止'),
            minWidth: 164,
            visible: false,
            formatter: (row: ModerationItem) =>
              row.muted_until > Date.now() / 1000 ? dateLabel(row.muted_until) : '—'
          }
        ]
      : [
          {
            prop: 'content',
            label: t(topic ? '主题' : '内容'),
            minWidth: 235,
            useSlot: true
          }
        ]),
    ...(topic
      ? [
          {
            prop: 'board_name',
            label: t('版块'),
            minWidth: 112,
            showOverflowTooltip: true
          },
          { prop: 'view_count', label: t('阅读量'), width: 84 },
          { prop: 'reply_count', label: t('回复'), width: 76 }
        ]
      : []),
    ...(resource === 'replies' ? [{ prop: 'topic_id', label: t('主题 ID'), width: 108 }] : []),
    {
      prop: 'created_at',
      label: t(userPage ? '注册时间' : '发布时间'),
      width: userPage ? 164 : 175,
      formatter: (row) => dateLabel(row.created_at)
    },
    {
      prop: 'status',
      label: t('状态'),
      width: userPage ? 82 : 100,
      useSlot: true
    },
    {
      prop: 'operation',
      label: t('操作'),
      width: topic ? 266 : userPage ? 226 : chat ? 185 : 146,
      fixed: 'right',
      useSlot: true,
      visible: hasActions
    }
  ])
  const { columns, columnChecks } = table
  watch(canDevices, (allowed) => {
    table.updateColumn('operation', { width: allowed ? 266 : 226 })
    if (!hasActions) table.toggleColumn('operation', allowed)
  })

  function summary(row: ModerationItem) {
    return row.title || row.text || row.content || (row.attachments?.[0]?.name ?? t('[图片]'))
  }

  async function resetPassword(user: ModerationItem) {
    const input = await ElMessageBox.prompt(
      t('重置后该用户须在所有设备上重新登录。'),
      t('重置密码') + ' · ' + user.name,
      {
        type: 'warning',
        inputType: 'password',
        inputPlaceholder: t('请输入新密码'),
        inputValidator: (value) => validPassword(value || '') || t('密码至少 6 个字符，最多 72 字节')
      }
    ).catch(() => null)
    if (!input) return
    await request('/bbs/users/' + user.id + '/password', {
      method: 'PATCH',
      data: { password: input.value }
    })
    ElMessage.success(t('操作成功'))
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
  const action = ref<{
    name: string
    title: string
    value?: number
    item?: ModerationItem
    reason: string
  }>({
    name: '',
    title: '',
    reason: ''
  })
  async function open(name: string, title: string, value: number, item?: ModerationItem) {
    if (name === 'move') {
      const params = { status: 1, per_page: 0 }
      boards.value = (await request<PageData<Board>>('/bbs/boards', { params })).items
    }
    if (name === 'adjust' || name === 'update') {
      edit.value = {
        name: item!.name,
        email: item!.email || '',
        direction: 1,
        requestId: name === 'adjust' ? crypto.randomUUID() : ''
      }
      if (name === 'adjust') value = 1
    }
    action.value = {
      name,
      title,
      value: name === 'move' ? undefined : value,
      item,
      reason: ''
    }
    visible.value = true
  }
  async function submit() {
    const { name, value, item, reason } = action.value
    if (name === 'move' && !value) return ElMessage.warning(t('请选择目标版块'))
    if (name === 'adjust' && (!value || !reason))
      return ElMessage.warning(t('请填写积分数和调整说明'))
    if (name === 'update' && !edit.value.name) return ElMessage.warning(t('请输入昵称'))
    saving.value = true
    try {
      const user = '/bbs/users/' + (item?.author?.id || item?.id)
      if (name === 'update') {
        const { name, email } = edit.value
        await request(user, {
          method: 'PATCH',
          data: {
            name,
            ...(emailAccess('write') && email && email !== item?.email ? { email } : {})
          }
        })
      } else if (name === 'destroy' && chat) {
        await request('/bbs/messages/' + item!.id, { method: 'DELETE', data: { reason } })
      } else if (name === 'adjust') {
        await request(user + '/score-bills', {
          method: 'POST',
          data: {
            request_id: edit.value.requestId,
            value: value! * edit.value.direction,
            remark: reason
          }
        })
      } else {
        const path =
          name === 'manage'
            ? '/bbs/lobby'
            : name === 'mute'
              ? user + '/mute'
              : '/bbs/' + resource + '/' + item!.id + '/' + name
        await request(path, {
          method: 'PATCH',
          data: {
            value: name === 'mute' && value ? Math.floor(Date.now() / 1000) + value : value,
            reason
          }
        })
      }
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
