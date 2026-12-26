<script setup lang="ts">
  import { ref, watch, computed } from 'vue'
  import { useRouter, useRoute } from 'vue-router'
  import { CheckCheck, ChevronLeft, MessagesSquare, Bell, UsersRound, MessageCircleMore } from 'lucide-vue-next'
  import {
    api,
    mobile,
    refreshUnread,
    requireLogin,
    time,
    unread,
    viewer,
    type Profile,
    type Page,
    type Conversation,
    type Message
  } from './forum'
  import { conversationVersion, noticeVersion, online, resync } from './live'
  import Avatar from './Avatar.vue'
  import Chat from './Chat.vue'
  import Pager from './Pager.vue'
  interface Notice {
    id: number
    actor: Profile
    reasons: string[]
    source_type: string
    source_id: number
    topic_id: number
    excerpt: string
    read_at?: number
    created_at: number
  }
  const route = useRoute(),
    router = useRouter()
  const notifications = ref<Page<Notice> & { through_id: number }>()
  const conversations = ref<Conversation[]>([])
  const pending = ref<Profile>()
  const reason = ref('')
  const page = ref(1)
  const chat = computed(() => String(route.params.chat || ''))
  const notices = computed(() => !chat.value)
  const selected = computed<Conversation | undefined>(() => {
    if (route.query.to)
      return (
        conversations.value.find((c) => c.peer?.id === Number(route.query.to)) ||
        (pending.value?.id === Number(route.query.to)
          ? {
              id: '',
              peer: pending.value,
              unread_count: 0,
              last_read_id: 0,
              first_unread_id: 0,
              blocked: false
            }
          : undefined)
      )
    if (chat.value === 'chat' && !mobile.value) return conversations.value[0]
    return conversations.value.find((c) => c.id === chat.value)
  })
  async function loadConversations() {
    if (!viewer.value) return
    conversations.value = (await api<{ items: Conversation[] }>('/conversations')).items || []
    if (route.query.to && !selected.value) pending.value = await api<Profile>('/users/' + route.query.to)
  }
  async function loadNotices() {
    if (!viewer.value || !notices.value) return
    notifications.value = await api('/notifications?reason=' + reason.value + '&page=' + page.value)
  }
  watch([viewer, resync, conversationVersion, () => route.query.to], loadConversations, { immediate: true })
  watch([viewer, resync, noticeVersion, notices, reason, page], loadNotices, { immediate: true })
  function excerpt(m?: Message) {
    if (!m) return '来聊聊吧'
    if (m.recalled_at || m.hidden_at) return '消息已不可见'
    return m.content || (m.attachments?.[0]?.mime.startsWith('image/') ? '[图片]' : '[文件]')
  }
  async function readAll() {
    await api('/notifications/read', 'PUT', { through_id: notifications.value!.through_id })
    await Promise.all([loadNotices(), refreshUnread()])
  }
  function open(item: Notice) {
    const message = item.source_type === 'message'
    const hash = item.source_type === 'topic' ? '' : (message ? '#m-' : '#r-') + item.source_id
    router.push({ path: message ? '/messages/lobby' : '/t/' + item.topic_id, hash, query: { notice: item.id } })
  }
</script>
<template>
  <div class="panel empty" v-if="!viewer">
    <MessagesSquare />
    <b>登录后查看你的消息</b>
    <button @click="requireLogin" class="primary">登录</button>
  </div>
  <section v-else class="panel inbox" :class="{ selected: notices || selected }">
    <div class="channels">
      <header class="row">
        <h3>消息</h3>
        <small class="push connection" :class="{ online }">{{ online ? '实时在线' : '正在重连' }}</small>
      </header>
      <div class="dialogs">
        <RouterLink to="/messages" class="row peer" :class="{ active: notices }">
          <i class="peer-icon activity"><Bell /></i>
          <div>
            <b>互动通知</b>
            <small>回复、引用和 @我</small>
          </div>
          <sup v-if="unread.notifications">{{ unread.notifications }}</sup>
        </RouterLink>
        <RouterLink
          v-for="c in conversations"
          :key="c.id"
          class="row peer"
          :to="'/messages/' + c.id"
          :class="{ active: selected?.id === c.id }"
        >
          <Avatar v-if="c.peer" :user="c.peer" />
          <i v-else class="peer-icon"><UsersRound /></i>
          <div>
            <b>{{ c.peer?.name || '全站聊天室' }}</b>
            <small>{{ excerpt(c.last_message) }}</small>
          </div>
          <sup v-if="c.unread_count">{{ c.unread_count }}</sup>
        </RouterLink>
        <p v-if="!conversations.length" class="empty">从用户主页开始私聊</p>
      </div>
    </div>
    <section v-if="notices" class="conversation notices">
      <header class="row">
        <RouterLink v-if="mobile" class="round" to="/messages/chat" aria-label="返回消息列表">
          <ChevronLeft />
        </RouterLink>
        <h3>互动通知</h3>
        <button
          class="push row"
          :disabled="!unread.notifications || !notifications?.through_id"
          @click="readAll"
        >
          <CheckCheck />
          全部已读
        </button>
      </header>
      <div class="row filters">
        <button
          v-for="(label, key) in { '': '全部', mention: '@我', reply: '回复', quote: '引用' }"
          :key="key"
          :class="{ active: reason === key }"
          @click="
            () => {
              reason = key
              page = 1
            }
          "
        >
          {{ label }}
        </button>
      </div>
      <div class="notice-list" :key="reason + page">
        <button class="row notice" v-for="n in notifications?.items" :key="n.id" @click="open(n)">
          <Avatar :user="n.actor" />
          <div>
            <b>{{ n.actor.name }}</b>
            {{ n.reasons.includes('quote') ? '引用了你的内容' : n.reasons.includes('reply') ? '回复了你' : ''
            }}{{ n.reasons.includes('mention') ? (n.reasons.length > 1 ? '并' : '') + '提到了你' : '' }}
            <small>{{ n.excerpt || '[图片]' }}</small>
          </div>
          <time>{{ time(n.created_at) }}</time>
          <i v-if="!n.read_at" />
        </button>
        <Pager v-if="notifications" v-bind="notifications" @go="page = $event" />
        <div v-if="notifications && !notifications.items.length" class="empty">
          <Bell />
          暂无互动消息
        </div>
      </div>
    </section>
    <Chat
      v-else-if="selected"
      :key="selected.id || selected.peer?.id"
      :conversation="selected"
      @refresh="loadConversations"
      @preview="selected.last_message = $event"
    />
    <div class="empty" v-else>
      <MessageCircleMore />
      选择一条会话开始聊天
    </div>
  </section>
</template>
