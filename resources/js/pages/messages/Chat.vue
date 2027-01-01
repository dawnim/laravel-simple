<script setup lang="ts">
  import { createSubmission } from '../../api/submission'
  import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    ArrowDown,
    Check,
    CheckCheck,
    ShieldBan,
    ShieldCheck,
    SquarePen,
    Trash2,
    Ban,
    Reply,
    Quote,
    Copy,
    Undo2,
    X,
    Ellipsis,
    RefreshCw
  } from 'lucide-vue-next'
  import {
    time,
    mobile,
    moderator,
    ban,
    confirmAction,
    muteNotice,
    notice,
    unread,
    refreshUnread,
    markNotice
  } from '../../forum'
  import { device } from '../../platform'
  import { viewer } from '../../session'
  import { type Profile, type Conversation, type Message } from '../../types'
  import { bbs } from '../../api/request'
  import { t } from '../../i18n'
  import { inLobby, lobbyChange, privateChange, resync } from '../../live'
  import Avatar from '../../components/Avatar.vue'
  import ContentSkeleton from '../../components/ContentSkeleton.vue'
  import Body from '../../components/Body.vue'
  import Composer, { type Draft } from '../../components/Composer.vue'
  import ChatFiles from './ChatFiles.vue'
  import PageBar from '../../components/PageBar.vue'
  import LobbySettings from './LobbySettings.vue'
  import { usePage } from '../../composables/pages'
  import { unavailable } from '../../composables/list'
  import { mergeMessages, reactionChoices } from '../../api/messages'
  const requestId = createSubmission()
  const props = defineProps<{ conversation: Conversation }>()
  const emit = defineEmits<{ refresh: []; preview: [message: Message] }>()
  const route = useRoute(),
    router = useRouter()
  const id = props.conversation.id
  const lobby = id === 'lobby'
  const settings = ref(false)
  const saved = usePage('chat:' + id, () => ({
    items: [] as Message[],
    mentions: {} as Record<string, Profile>,
    before: false,
    after: false,
    anchor: 0,
    offset: 0,
    loaded: false
  }))
  const messages = ref(saved.items)
  const opening = ref(!!id && !saved.loaded)
  const mentions = ref(saved.mentions)
  const container = ref<HTMLElement>()
  const input = ref<InstanceType<typeof Composer>>()
  const reply = ref<Message>()
  const quote = ref(false)
  const active = ref<number>()
  watch(
    active,
    (id) => {
      if (id) container.value?.querySelector('.message-tools')?.scrollIntoView({ block: 'nearest' })
    },
    { flush: 'post' }
  )
  const editor = ref<HTMLDialogElement>()
  const edit = ref({ id: 0, content: '' })
  const saving = ref(false)
  const before = ref(saved.before),
    after = ref(saved.after),
    down = ref(!!saved.anchor),
    received = ref(false)
  const pending = ref<Draft>()
  const error = ref('')
  const sendFailed = ref(false)
  const first = props.conversation.first_unread_id
  let cursor = props.conversation.last_read_id
  type HistoryMode = 'open' | 'older' | 'newer' | 'sync'
  const queued = new Map<number, HistoryMode>()
  let synced = false,
    waiting = false,
    lobbyTimer = 0,
    newest = 0,
    timer = 0

  const draftKey = 'chat.' + (props.conversation.peer?.unique_id || id)
  watch([() => reply.value?.id, quote], () => (pending.value = undefined))
  async function history(mode: HistoryMode, target = 0) {
    if (!id) return
    if (waiting) {
      if (mode !== 'sync' || !queued.has(target)) queued.set(target, mode)
      return
    }
    waiting = true
    const box = container.value!
    const anchor = messages.value[0]?.id
    const last = messages.value.at(-1)?.id
    try {
      let param = target ? '?around_id=' + target : ''
      if (mode === 'older') param = '?before_id=' + anchor
      if (mode === 'newer') param = '?after_id=' + last
      if (mode === 'sync' && target > (last || 0)) {
        if (after.value) {
          received.value = true
          return
        }
        param = '?after_id=' + (last || 0)
      } else if (
        mode === 'sync' &&
        !target &&
        last &&
        props.conversation.last_message?.id !== last &&
        !after.value
      )
        param = '?after_id=' + last
      if (mode === 'sync' && !param && last) {
        const rect = box.getBoundingClientRect()
        const mid = Array.from(box.querySelectorAll<HTMLElement>('.msg')).find(
          (el) => el.getBoundingClientRect().bottom >= rect.top + box.clientHeight / 2
        )
        if (mid) param = '?around_id=' + mid.dataset.id
      }
      const data = await bbs.messages(id, param)
      if (!container.value) return
      synced = saved.loaded = true
      error.value = ''
      const prior = box.scrollHeight
      const stick = !down.value && !after.value
      Object.assign(mentions.value, data.mentions)
      messages.value = mergeMessages(mode === 'open' ? [] : messages.value, data.items)
      if (reply.value) {
        const source = messages.value.find((m) => m.id === reply.value?.id)
        reply.value = source?.hidden_at || source?.recalled_at ? undefined : source
        if (!reply.value) quote.value = false
      }
      if (mode === 'open' || mode === 'older' || !anchor) before.value = data.has_more_before
      if (
        mode === 'open' ||
        mode === 'newer' ||
        (mode === 'sync' && (param.startsWith('?after') || !last))
      )
        after.value = data.has_more_after
      const latest = messages.value.at(-1)
      if (
        lobby &&
        latest &&
        !after.value &&
        latest.id >= (props.conversation.last_message?.id || 0)
      )
        emit('preview', latest)
      if (mode === 'sync' && last && latest?.id !== last && !stick) received.value = true
      await nextTick()
      if (mode === 'older') box.scrollTop += box.scrollHeight - prior
      else if (target && mode === 'open') {
        const node = document.getElementById('m-' + target)
        node?.scrollIntoView({ block: 'center' })
        node?.animate([{ background: 'var(--wash)' }, { background: 'transparent' }], {
          duration: 1800
        })
        if (node && route.hash === '#m-' + target && route.query.notice)
          markNotice(Number(route.query.notice)).catch((e) => notice(e.message))
      } else if (mode === 'open' || (mode === 'sync' && stick)) box.scrollTop = box.scrollHeight
      check()
    } catch (e) {
      if (!container.value) return
      if (unavailable(e) && (!target || (e as Error).name === 'NotAllowedError')) {
        messages.value = []
        synced = saved.loaded = before.value = after.value = false
        error.value = (e as Error).message
      }
      if (opening.value) throw e
      if (mode !== 'sync') notice((e as Error).message)
    } finally {
      waiting = false
      const next = queued.entries().next().value
      if (next && container.value) {
        const [target, mode] = next
        queued.delete(target)
        void history(mode, target)
      }
    }
  }
  function check() {
    const box = container.value
    if (!box || !box.isConnected) return
    down.value = box.scrollHeight - box.scrollTop - box.clientHeight > 65
    if (!down.value && !after.value) received.value = false
    if (!synced || lobby || document.hidden || !props.conversation.unread_count) return
    const boundary = document.getElementById('m-' + props.conversation.first_unread_id)
    if (!boundary) return
    const bottom = box.getBoundingClientRect().bottom
    if (boundary.getBoundingClientRect().top >= bottom) return
    const visible = Array.from(box.querySelectorAll<HTMLElement>('.msg'))
      .reverse()
      .find((el) => el.getBoundingClientRect().top < bottom)
    if (!visible || Number(visible.dataset.id) <= cursor) return
    cursor = Number(visible.dataset.id)
    bbs
      .read(id, cursor)
      .then(() => {
        emit('refresh')
        refreshUnread()
      })
      .catch(() => (cursor = props.conversation.last_read_id))
  }
  let pinnedAt = -1
  // 键盘、附件栏和图片都会改变可见范围。只在原本在底部时跟随最新消息。
  const historySize = new ResizeObserver(() => adjustHistory())
  function adjustHistory(element?: HTMLElement, delta = 0) {
    const box = container.value!
    // 连续加载图片时，上一帧的自动滚动可能晚于下一张图片的布局。
    if (!after.value && (!down.value || box.scrollTop === pinnedAt)) {
      box.scrollTop = box.scrollHeight
      pinnedAt = box.scrollTop
    } else if (element && element.getBoundingClientRect().top < box.getBoundingClientRect().top)
      box.scrollTop += delta
  }
  function scroll() {
    check()
    if (waiting || !container.value) return
    if (before.value && container.value.scrollTop < 25) history('older')
    else if (after.value && !down.value) history('newer')
  }
  async function latest() {
    if (!container.value) return
    if (after.value) await history('open')
    else container.value.scrollTop = container.value.scrollHeight
    received.value = false
  }
  watch(resync, () => {
    if (!lobby || unread.lobby_enabled) history('sync')
  })
  // 广场语音是否已听只同步给本人的其他设备。
  if (lobby)
    watch(privateChange, (change) => {
      if (change && messages.value.some((m) => m.id === change.id)) history('sync', change.id)
    })
  watch(lobby ? lobbyChange : privateChange, (change) => {
    if (!change || document.hidden) return
    if (change.id <= (messages.value.at(-1)?.id || 0)) {
      const row = messages.value.find((m) => m.id === change.id || m.reply_to_id === change.id)
      if (row) history('sync', row.id)
      return
    }
    if (!lobby) return
    // 同一批新消息只补拉一次，游标始终取已展示的最后一条。
    newest = Math.max(newest, change.id)
    if (lobbyTimer) return
    lobbyTimer = window.setTimeout(
      () => {
        lobbyTimer = 0
        if (newest > (messages.value.at(-1)?.id || 0)) void history('sync', newest)
      },
      160 + Math.random() * 180
    )
  })
  watch(
    () => props.conversation.last_message?.id,
    (latestID) => {
      if (!latestID || latestID === messages.value.at(-1)?.id) {
        check()
        return
      }
      if (after.value) received.value = true
      else history('sync')
    }
  )
  // iOS 键盘弹出后可见高度会缩小，100dvh 可能保持不变。
  function resize() {
    if (device.app?.platform === 'android') return
    document.documentElement.style.setProperty(
      '--chat-height',
      window.visualViewport!.height + 'px'
    )
  }
  async function openHistory() {
    opening.value = !saved.loaded
    error.value = ''
    try {
      await history('open', Number(route.hash.slice(3)) || first)
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      opening.value = false
    }
  }
  watch(
    [() => route.hash, () => route.query.notice],
    () => {
      if (id && route.hash.startsWith('#m-')) return openHistory()
    },
    { flush: 'post' }
  )
  onMounted(() => {
    resize()
    historySize.observe(container.value!)
    window.visualViewport!.addEventListener('resize', resize)
    inLobby.value = lobby
    if (!id) return
    if (saved.anchor) {
      const box = container.value!
      const row = document.getElementById('m-' + saved.anchor)
      if (row)
        box.scrollTop +=
          row.getBoundingClientRect().top - box.getBoundingClientRect().top - saved.offset
    } else adjustHistory()
    if (saved.loaded && !route.hash && !first) return history('sync')
    return openHistory()
  })
  onBeforeUnmount(() => {
    // 只留阅读位置附近的两页。记录消息和相对偏移，附件重新排版时仍能回到原处。
    if (id) {
      const box = container.value!
      const top = box.getBoundingClientRect().top
      const row =
        (down.value || after.value) &&
        Array.from(box.querySelectorAll<HTMLElement>('.msg')).find(
          (el) => el.getBoundingClientRect().bottom > top
        )
      saved.anchor = row ? Number(row.dataset.id) : 0
      saved.offset = row ? row.getBoundingClientRect().top - top : 0
      const start = Math.max(
        0,
        row
          ? messages.value.findIndex((m) => m.id === saved.anchor) - 15
          : messages.value.length - 60
      )
      saved.items = messages.value.slice(start, start + 60)
      saved.before = before.value || start > 0
      saved.after = after.value || start + 60 < messages.value.length
      saved.mentions = mentions.value
    }
    historySize.disconnect()
    window.visualViewport!.removeEventListener('resize', resize)
    document.documentElement.style.removeProperty('--chat-height')
    inLobby.value = false
    window.clearTimeout(lobbyTimer)
    release()
  })
  async function send(draft: Draft) {
    pending.value = draft
    const target = draft.separate ? undefined : reply.value
    if (!down.value && !after.value) nextTick(latest)
    sendFailed.value = false
    try {
      const data = {
        content: draft.content,
        attachment_ids: draft.ids,
        reply_to_id: target?.id,
        is_quote: !!target && quote.value,
        user_id: id ? undefined : props.conversation.peer!.unique_id
      }
      const result = await bbs.send(id, { ...data, request_id: requestId(data) })
      requestId.reset()
      if (!container.value) return
      if (reply.value?.id === data.reply_to_id && quote.value === data.is_quote) {
        reply.value = undefined
        quote.value = false
      }
      pending.value = undefined
      if (!id) {
        router.replace('/messages/' + result.conversation_id)
        return
      }
      if (lobby) {
        const sync = after.value ? history('open') : history('sync', result.id)
        sync.then(latest).catch((e) => notice(e.message))
        return
      }
      emit('refresh')
      if (after.value) history('open').catch((e) => notice(e.message))
      else {
        if (!messages.value.some((m) => m.id === result.id)) messages.value.push(result)
        nextTick(latest)
      }
    } catch (e) {
      sendFailed.value = true
      throw e
    }
  }
  function editMessage(msg: Message) {
    active.value = undefined
    edit.value = { id: msg.id, content: msg.content }
    editor.value!.showModal()
  }
  async function saveEdit() {
    const { id, content } = edit.value
    saving.value = true
    try {
      await bbs.editMessage(id, content)
      editor.value?.close()
      await history('sync', id)
    } finally {
      saving.value = false
    }
  }
  async function recall(msg: Message, remove = false) {
    active.value = undefined
    if (remove) {
      if (!(await confirmAction(t('确定删除这条消息吗？')))) return
      await bbs.deleteMessage(msg.id)
    } else await bbs.recall(msg.id)
    msg.recalled_at = Math.floor(Date.now() / 1000)
    if (!lobby) emit('refresh')
    await history('sync', msg.id)
  }
  async function block() {
    await bbs.block(id, !props.conversation.blocked)
    emit('refresh')
  }
  function release() {
    window.clearTimeout(timer)
  }
  function longPress(id: number) {
    timer = window.setTimeout(() => (active.value = id), 480)
  }
  async function react(msg: Message, emoji: string) {
    active.value = undefined
    await bbs.reactMessage(msg, emoji)
    if (!down.value && !after.value) await nextTick(latest)
  }
  function respond(msg: Message, withQuote: boolean) {
    reply.value = msg
    quote.value = withQuote
    active.value = undefined
    input.value?.focus()
  }
  async function copy(msg: Message) {
    await navigator.clipboard.writeText(msg.content)
    active.value = undefined
    notice(t('内容已复制'))
  }
</script>
<template>
  <section class="conversation">
    <PageBar fallback="/messages/chat">
      <RouterLink
        v-if="conversation.peer"
        :to="'/u/' + conversation.peer.unique_id"
        class="row author"
      >
        <Avatar v-if="!mobile" :user="conversation.peer" />
        <span class="author-name">{{ conversation.peer.name }}</span>
      </RouterLink>
      <template v-else>{{ t('聊天广场') }}</template>
      <template v-if="lobby" #actions>
        <button class="push round" :aria-label="t('聊天设置')" @click="settings = true">
          <Ellipsis />
        </button>
      </template>
      <template v-else-if="id" #menu>
        <button @click="block">
          <ShieldCheck v-if="conversation.blocked" />
          <ShieldBan v-else />
          {{ conversation.blocked ? t('解除屏蔽') : t('屏蔽') }}
        </button>
      </template>
    </PageBar>
    <LobbySettings v-if="settings" @close="settings = false" />
    <dialog v-if="lobby && moderator" ref="editor" class="auth panel" @click.self="editor?.close()">
      <form class="stack" @submit.prevent="saveEdit">
        <header class="row">
          <h3>{{ t('编辑消息') }}</h3>
          <button type="button" class="round" :aria-label="t('取消')" @click="editor?.close()"
            ><X
          /></button>
        </header>
        <textarea
          class="message-edit"
          v-model="edit.content"
          rows="5"
          autofocus
          :aria-label="t('编辑消息')"
        />
        <button class="primary" :disabled="saving">{{ t('保存') }}</button>
      </form>
    </dialog>
    <section ref="container" class="history" @scroll.passive="scroll" @click="active = undefined">
      <button v-if="before" class="history-btn" @click="history('older')">
        {{ t('加载更早消息') }}
      </button>
      <ContentSkeleton v-if="opening && !messages.length && !pending" :count="3" compact />
      <div v-else-if="!messages.length && !pending" class="empty">
        {{ t(error || '发送第一条消息吧') }}
        <button v-if="error" @click="openHistory">{{ t('重新加载') }}</button>
      </div>
      <template v-for="m in messages" :key="m.id">
        <div class="divider" v-if="m.id === first">{{ t('以下是新消息') }}</div>
        <div
          :id="'m-' + m.id"
          class="msg"
          :data-id="m.id"
          :class="{ mine: m.sender?.unique_id === viewer?.unique_id }"
        >
          <small v-if="m.recalled_at || m.hidden_at" class="unavailable">
            {{ m.recalled_at ? t('消息已撤回') : t('消息已隐藏') }}
          </small>
          <template v-else>
            <RouterLink :to="'/u/' + m.sender.unique_id"><Avatar :user="m.sender" /></RouterLink>
            <div class="bubble-wrap">
              <div class="row msg-info">
                {{ m.sender.name }}
                <time>{{ time(m.created_at) }}</time>
                <template v-if="!lobby && m.sender.unique_id === viewer?.unique_id">
                  <CheckCheck
                    v-if="m.id <= conversation.peer_last_read_id"
                    class="read"
                    :aria-label="t('已读')"
                  />
                  <Check v-else :aria-label="t('未读')" />
                </template>
              </div>
              <div class="row bubble-line">
                <div
                  class="bubble"
                  @click.stop
                  @contextmenu.prevent="active = m.id"
                  @touchstart="longPress(m.id)"
                  @touchmove="release"
                  @touchend="release"
                  @touchcancel="release"
                >
                  <button v-if="m.quote" class="quoted" @click="history('open', m.reply_to_id)">
                    {{ m.quote.name }}
                    {{ m.quote.content || (m.quote.name ? t('[附件]') : t('原消息已不可见')) }}
                  </button>
                  <Body v-if="m.content" :text="m.content" :mentions="mentions" />
                  <ChatFiles v-if="m.attachments?.length" :message="m" @resize="adjustHistory" />
                </div>
                <button
                  class="round more-actions"
                  :aria-expanded="active === m.id"
                  :aria-label="t('消息操作')"
                  @click.stop="active = active === m.id ? undefined : m.id"
                >
                  <Ellipsis />
                </button>
              </div>
              <div v-if="m.reactions?.length" class="message-reactions row">
                <button
                  v-for="item in m.reactions"
                  :key="item.emoji"
                  :aria-pressed="item.mine"
                  @click="react(m, item.emoji)"
                >
                  <span>{{ item.emoji }}</span
                  >{{ item.count }}
                </button>
              </div>
              <div v-if="active === m.id" class="message-tools row" @click.stop>
                <div class="reaction-picker" role="group" :aria-label="t('表情回应')">
                  <button
                    v-for="emoji in reactionChoices"
                    :key="emoji"
                    :aria-pressed="m.reactions?.some((item) => item.mine && item.emoji === emoji)"
                    @click="react(m, emoji)"
                  >
                    {{ emoji }}
                  </button>
                </div>
                <button @click="respond(m, false)">
                  <Reply />
                  {{ t('回复') }}
                </button>
                <button @click="respond(m, true)">
                  <Quote />
                  {{ t('引用') }}
                </button>
                <button v-if="m.content" @click="copy(m)">
                  <Copy />
                  {{ t('复制') }}
                </button>
                <button
                  v-if="
                    m.sender.unique_id === viewer?.unique_id &&
                    Date.now() / 1000 - m.created_at <= 120
                  "
                  @click="recall(m)"
                >
                  <Undo2 />
                  {{ t('撤回') }}
                </button>
                <template v-if="lobby && moderator">
                  <button @click="editMessage(m)"><SquarePen />{{ t('编辑') }}</button>
                  <button @click="recall(m, true)"><Trash2 />{{ t('删除') }}</button>
                  <button
                    v-if="m.sender.unique_id !== viewer?.unique_id && !m.sender.moderator"
                    @click="
                      () => {
                        active = undefined
                        return ban(m.sender)
                      }
                    "
                  >
                    <Ban />{{ t('封禁用户') }}
                  </button>
                </template>
              </div>
            </div>
          </template>
        </div>
      </template>
      <button v-if="after" class="history-btn" @click="history('newer')">
        {{ t('加载更多消息') }}
      </button>
      <div v-if="pending" class="row retry">
        <span>{{ pending.content || t('[附件]') }}</span>
        <button v-if="sendFailed" @click="input?.send(pending)">
          <RefreshCw />
          {{ t('重试') }}
        </button>
        <small v-else>{{ t('发送中…') }}</small>
      </div>
    </section>
    <div v-if="(down || after) && messages.length" class="jump">
      <button class="subtle" @click="latest">
        <ArrowDown />
        {{ received ? t('有新消息') : t('回到最新') }}
      </button>
    </div>
    <div v-if="reply" class="row quoted">
      {{
        quote
          ? t('引用 {name}', { name: reply.sender.name })
          : t('回复 {name}', { name: reply.sender.name })
      }}
      {{ reply.content || t('[附件]') }}
      <button
        class="round push"
        :aria-label="quote ? t('取消引用') : t('取消回复')"
        @click="
          () => {
            reply = undefined
            quote = false
          }
        "
      >
        <X />
      </button>
    </div>
    <div v-if="conversation.blocked" class="blocked">{{ t('已屏蔽对方，解除后可继续聊天') }}</div>
    <div v-else-if="muteNotice" class="blocked">{{ muteNotice }}</div>
    <Composer
      v-else
      ref="input"
      :draft-key="draftKey"
      :kind="lobby ? 'lobby' : 'chat'"
      :save="send"
      @change="pending = undefined"
      :placeholder="mobile ? t('输入消息…') : t('回车发送，Shift + 回车换行')"
    />
  </section>
</template>
