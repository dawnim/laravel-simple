<script setup lang="ts">
  import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    ChevronLeft,
    ArrowDown,
    ShieldBan,
    ShieldCheck,
    Reply,
    Quote,
    Copy,
    Undo2,
    X,
    Ellipsis,
    RefreshCw
  } from 'lucide-vue-next'
  import {
    api,
    time,
    mobile,
    muteNotice,
    notice,
    unread,
    refreshUnread,
    viewer,
    markNotice,
    type Profile,
    type Conversation,
    type Message
  } from './forum'
  import { inLobby, lobbyChange, privateChange, resync } from './live'
  import Avatar from './Avatar.vue'
  import Body from './Body.vue'
  import Composer, { type Draft } from './Composer.vue'
  import ChatFiles from './ChatFiles.vue'
  interface History {
    items: Message[]
    has_more_before: boolean
    has_more_after: boolean
    mentions?: Record<string, Profile>
  }
  const props = defineProps<{ conversation: Conversation }>()
  const emit = defineEmits<{ refresh: []; preview: [message: Message] }>()
  const route = useRoute(),
    router = useRouter()
  const id = props.conversation.id
  const lobby = id === 'lobby'
  const path = '/conversations/' + id
  const messages = ref<Message[]>([])
  const mentions = ref<Record<string, Profile>>({})
  const container = ref<HTMLElement>()
  const input = ref<InstanceType<typeof Composer>>()
  const reply = ref<Message>()
  const quote = ref(false)
  const active = ref<number>()
  const before = ref(false),
    after = ref(false),
    down = ref(false),
    received = ref(false)
  const pending = ref<Draft>()
  const error = ref('')
  const first = props.conversation.first_unread_id
  let cursor = props.conversation.last_read_id
  const queued = new Set<number>()
  let waiting = false,
    lobbyTimer = 0,
    newest = 0,
    timer = 0

  const draftKey = 'chat.' + (id || props.conversation.peer!.id)
  async function history(mode: 'open' | 'older' | 'newer' | 'sync', target = 0) {
    if (!id) return
    if (waiting) {
      queued.add(target)
      return
    }
    waiting = true
    const box = container.value!
    const anchor = messages.value[0]?.id
    const last = messages.value.at(-1)?.id
    const prior = box.scrollHeight
    const stick = !down.value && !after.value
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
      } else if (mode === 'sync' && !target && last && props.conversation.last_message?.id !== last && !after.value)
        param = '?after_id=' + last
      if (mode === 'sync' && !param && last) {
        const rect = box.getBoundingClientRect()
        const mid = Array.from(box.querySelectorAll<HTMLElement>('.msg')).find(
          (el) => el.getBoundingClientRect().bottom >= rect.top + box.clientHeight / 2
        )
        if (mid) param = '?around_id=' + mid.dataset.id
      }
      const data = await api<History>(path + '/messages' + param)
      if (!container.value) return
      Object.assign(mentions.value, data.mentions)
      const merged = new Map((mode === 'open' ? [] : messages.value).map((m) => [m.id, m]))
      data.items.forEach((m) => merged.set(m.id, m))
      if (reply.value) {
        const source = merged.get(reply.value.id)
        reply.value = source?.hidden_at || source?.recalled_at ? undefined : source
      }
      messages.value = Array.from(merged.values()).sort((a, b) => a.id - b.id)
      if (mode === 'open' || mode === 'older' || !anchor) before.value = data.has_more_before
      if (mode === 'open' || mode === 'newer' || (mode === 'sync' && (param.startsWith('?after') || !last)))
        after.value = data.has_more_after
      const latest = messages.value.at(-1)
      if (lobby && latest && !after.value && latest.id >= (props.conversation.last_message?.id || 0))
        emit('preview', latest)
      if (mode === 'sync' && last && latest?.id !== last && !stick) received.value = true
      await nextTick()
      if (mode === 'older') box.scrollTop += box.scrollHeight - prior
      else if (target && mode === 'open') {
        const node = document.getElementById('m-' + target)
        node?.scrollIntoView({ block: 'center' })
        node?.animate([{ background: 'var(--wash)' }, { background: 'transparent' }], { duration: 1800 })
      } else if (mode === 'open' || (mode === 'sync' && stick)) box.scrollTop = box.scrollHeight
      check()
    } catch (e) {
      error.value = (e as Error).message
      if (mode !== 'sync') throw e
    } finally {
      waiting = false
      const next = queued.values().next().value
      if (next !== undefined && container.value) {
        queued.delete(next)
        void history('sync', next)
      }
    }
  }
  function check() {
    const box = container.value
    if (!box) return
    down.value = box.scrollHeight - box.scrollTop - box.clientHeight > 65
    if (!down.value && !after.value) received.value = false
    if (lobby || !id || document.hidden || !props.conversation.unread_count || !box.querySelector('.msg'))
      return
    const next = props.conversation.first_unread_id
    const rect = box.getBoundingClientRect()
    const rows = Array.from(box.querySelectorAll<HTMLElement>('.msg'))
    const boundary = rows.find((el) => Number(el.dataset.id) === next)
    if (!boundary || boundary.getBoundingClientRect().top >= rect.bottom) return
    const visible = rows.reverse().find((el) => el.getBoundingClientRect().top < rect.bottom)
    if (!visible || Number(visible.dataset.id) <= cursor) return
    cursor = Number(visible.dataset.id)
    api(path + '/read', 'PUT', { last_read_id: cursor })
      .then(() => {
        emit('refresh')
        refreshUnread()
      })
      .catch(() => (cursor = props.conversation.last_read_id))
  }
  function scroll() {
    check()
    if (waiting || !container.value) return
    if (before.value && container.value.scrollTop < 25) history('older')
    else if (after.value && !down.value) history('newer')
  }
  async function latest() {
    if (after.value) await history('open')
    else container.value!.scrollTop = container.value!.scrollHeight
    received.value = false
  }
  watch(resync, () => {
    if (!lobby || unread.lobby_enabled) history('sync')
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
    lobbyTimer = window.setTimeout(() => {
      lobbyTimer = 0
      if (newest > (messages.value.at(-1)?.id || 0)) void history('sync', newest)
    }, 160 + Math.random() * 180)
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
  onMounted(async () => {
    inLobby.value = lobby
    try {
      await history('open', Number(route.hash.slice(3)) || first)
      if (route.query.notice) await markNotice(Number(route.query.notice))
    } catch (e) {
      error.value = (e as Error).message
    }
  })
  onBeforeUnmount(() => {
    inLobby.value = false
    window.clearTimeout(lobbyTimer)
    release()
  })
  async function send(draft: Draft) {
    pending.value = draft
    error.value = ''
    try {
      const result = await api<Message>(id ? path + '/messages' : '/conversations', 'POST', {
        request_id: draft.request_id,
        content: draft.content,
        attachment_ids: draft.ids,
        reply_to_id: reply.value?.id,
        is_quote: quote.value,
        user_id: id ? undefined : props.conversation.peer!.id
      })
      reply.value = undefined
      quote.value = false
      pending.value = undefined
      if (!id) {
        router.replace('/messages/' + result.conversation_id)
        return
      }
      if (lobby) {
        if (after.value) await history('open')
        else await history('sync', result.id)
        await latest()
        return
      }
      emit('refresh')
      if (after.value) await history('open')
      else {
        if (!messages.value.some((m) => m.id === result.id)) messages.value.push(result)
        await nextTick()
        await latest()
      }
    } catch (e) {
      error.value = (e as Error).message
      throw e
    }
  }
  async function recall(msg: Message) {
    active.value = undefined
    await api('/messages/' + msg.id, 'DELETE')
    msg.recalled_at = Date.now() / 1000
    if (!lobby) emit('refresh')
    await history('sync', msg.id)
  }
  async function block() {
    await api(path + '/block', props.conversation.blocked ? 'DELETE' : 'PUT')
    emit('refresh')
  }
  function release() {
    window.clearTimeout(timer)
  }
  function longPress(id: number) {
    timer = window.setTimeout(() => (active.value = id), 480)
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
    notice('内容已复制')
  }
</script>
<template>
  <section class="conversation">
    <header class="row">
      <RouterLink v-if="mobile" class="round" to="/messages/chat" aria-label="返回消息列表"><ChevronLeft /></RouterLink>
      <RouterLink v-if="conversation.peer" :to="'/u/' + conversation.peer.id" class="row author">
        <Avatar :user="conversation.peer" />
        {{ conversation.peer.name }}
      </RouterLink>
      <h3 v-else>全站聊天室</h3>
      <button v-if="!lobby && id" class="push" @click="block">
        <ShieldCheck v-if="conversation.blocked" />
        <ShieldBan v-else />
        {{ conversation.blocked ? '解除屏蔽' : '屏蔽' }}
      </button>
    </header>
    <section ref="container" class="history" @scroll.passive="scroll" @click="active = undefined">
      <button v-if="before" class="history-btn" @click="history('older')">加载更早消息</button>
      <div v-if="!messages.length && !pending" class="empty">{{ error || '发送第一条消息吧' }}</div>
      <template v-for="m in messages" :key="m.id">
        <div class="divider" v-if="m.id === first">以下是新消息</div>
        <div :id="'m-' + m.id" class="msg" :data-id="m.id" :class="{ mine: m.sender?.id === viewer?.id }">
          <small v-if="m.recalled_at || m.hidden_at" class="unavailable">
            {{ m.recalled_at ? '消息已撤回' : '消息已隐藏' }}
          </small>
          <template v-else>
            <RouterLink :to="'/u/' + m.sender.id"><Avatar :user="m.sender" /></RouterLink>
            <div class="bubble-wrap">
              <div class="row msg-info">
                {{ m.sender.name }}
                <time>{{ time(m.created_at) }}</time>
              </div>
              <div
                class="bubble"
                @click.stop
                @contextmenu.prevent="active = m.id"
                @touchstart="longPress(m.id)"
                @touchmove="release"
                @touchend="release"
              >
                <button v-if="m.quote" class="quoted" @click="history('open', m.reply_to_id)">
                  {{ m.quote.name }} {{ m.quote.content }}
                </button>
                <Body v-if="m.content" :text="m.content" :mentions="mentions" />
                <ChatFiles v-if="m.attachments?.length" :message="m" />
              </div>
              <div v-if="active === m.id" class="message-tools row" @click.stop>
                <button @click="respond(m, false)">
                  <Reply />
                  回复
                </button>
                <button @click="respond(m, true)">
                  <Quote />
                  引用
                </button>
                <button v-if="m.content" @click="copy(m)">
                  <Copy />
                  复制
                </button>
                <button
                  v-if="m.sender.id === viewer?.id && Date.now() / 1000 - m.created_at <= 120"
                  @click="recall(m)"
                >
                  <Undo2 />
                  撤回
                </button>
              </div>
            </div>
            <button
              class="round more-actions"
              aria-label="消息操作"
              @click.stop="active = active === m.id ? undefined : m.id"
            >
              <Ellipsis />
            </button>
          </template>
        </div>
      </template>
      <button v-if="after" class="history-btn" @click="history('newer')">加载更多消息</button>
      <div v-if="pending" class="row retry">
        <span>{{ pending.content || '[附件]' }}</span>
        <button v-if="error" @click="input?.send()">
          <RefreshCw />
          重试
        </button>
        <small v-else>发送中…</small>
      </div>
    </section>
    <div v-if="(down || after) && messages.length" class="jump">
      <button class="subtle" @click="latest">
        <ArrowDown />
        {{ received ? '有新消息' : '回到最新' }}
      </button>
    </div>
    <div v-if="reply" class="row quoted">
      {{ quote ? '引用' : '回复' }} {{ reply.sender.name }}　{{ reply.content || '[附件]' }}
      <button
        class="round push"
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
    <div v-if="conversation.blocked" class="blocked">已屏蔽对方，解除后可继续聊天</div>
    <div v-else-if="muteNotice" class="blocked">{{ muteNotice }}</div>
    <Composer
      v-else
      ref="input"
      :draft-key="draftKey"
      :kind="lobby ? 'lobby' : 'chat'"
      :save="send"
      placeholder="输入消息…"
    />
  </section>
</template>
