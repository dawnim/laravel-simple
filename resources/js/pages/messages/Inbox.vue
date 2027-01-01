<script setup lang="ts">
  import { ref, watch, computed, type ObjectDirective } from 'vue'
  import { useRouter, useRoute } from 'vue-router'
  import {
    CheckCheck,
    Megaphone,
    MessagesSquare,
    Bell,
    UsersRound,
    MessageCircleMore
  } from 'lucide-vue-next'
  import { excerpt } from '../../api/messages'
  import { bbs } from '../../api/request'
  import { mobile, refreshUnread, time, unread } from '../../forum'
  import { requireLogin, viewer } from '../../session'
  import type { Profile, Conversation, Notice } from '../../types'
  import { usePage } from '../../composables/pages'
  import { useList } from '../../composables/list'
  import { t } from '../../i18n'
  import { conversationVersion, noticeVersion, online, resync } from '../../live'
  import Avatar from '../../components/Avatar.vue'
  import ContentSkeleton from '../../components/ContentSkeleton.vue'
  import Chat from './Chat.vue'
  import Pager from '../../components/Pager.vue'
  import PageBar from '../../components/PageBar.vue'
  const route = useRoute(),
    router = useRouter()
  const pending = ref<Profile>()
  const state = usePage('inbox', () => {
    const reason = ref('')
    const page = ref(1)
    const bulletinPage = ref(1)
    return {
      page,
      reason,
      bulletinPage,
      selectedId: '',
      scroll: new Map<string, number>(),
      news: useList(() => bbs.announcements(bulletinPage.value)),
      activity: useList(() => bbs.notices(page.value, reason.value)),
      chats: useList(bbs.conversations)
    }
  })
  const { page, reason, bulletinPage } = state
  const vScroll: ObjectDirective<HTMLElement, string> = {
    mounted(el, { value }) {
      el.scrollTop = state.scroll.get(value) || 0
    },
    beforeUnmount(el, { value }) {
      state.scroll.set(value, el.scrollTop)
    }
  }
  const chat = computed(() => String(route.params.chat || ''))
  const detail = computed(() => chat.value !== 'chat' || !!route.query.to)
  const notices = computed(() => !chat.value)
  const bulletins = computed(() => chat.value === 'announcements')
  const { data: announcements, loading: loadingNews, load: loadAnnouncements } = state.news
  const { data: notifications, loading: loadingNotices, load: loadNotices } = state.activity
  const { data: conversations, loading: loadingChats, load: loadConversations } = state.chats
  const selected = computed<Conversation | undefined>(() => {
    if (route.query.to)
      return (
        conversations.value?.find((c) => c.peer?.unique_id === route.query.to) ||
        (pending.value?.unique_id === route.query.to
          ? {
              id: '',
              peer: pending.value,
              unread_count: 0,
              last_read_id: 0,
              peer_last_read_id: 0,
              first_unread_id: 0,
              blocked: false
            }
          : undefined)
      )
    if (chat.value === 'chat' && !mobile.value)
      return conversations.value?.find((c) => c.id === state.selectedId) ?? conversations.value?.[0]
    return conversations.value?.find((c) => c.id === chat.value)
  })
  watch(
    selected,
    (item) => {
      if (item?.id) state.selectedId = item.id
    },
    { immediate: true }
  )
  watch(
    [bulletins, bulletinPage, resync],
    () => {
      if (bulletins.value) return loadAnnouncements()
    },
    { immediate: true }
  )
  watch(
    [resync, noticeVersion, notices, reason, page],
    () => {
      if (viewer.value && notices.value) return loadNotices()
    },
    { immediate: true }
  )
  watch(
    [resync, conversationVersion, () => route.query.to],
    () => {
      if (viewer.value) return loadConversations()
    },
    { immediate: true }
  )
  watch([conversations, () => route.query.to], async ([list, to]) => {
    if (!list || !to || selected.value) return
    const user = await bbs.user(String(to))
    if (route.query.to === to) pending.value = user
  })
  async function readAll() {
    await bbs.readNotices(notifications.value!.through_id)
    await Promise.all([loadNotices(), refreshUnread()])
  }
  function open(item: Notice) {
    const message = item.source_type === 'message'
    const hash = item.source_type === 'topic' ? '' : (message ? '#m-' : '#r-') + item.source_id
    router.push({
      path: message ? '/messages/lobby' : '/t/' + item.topic_id,
      hash,
      query: { notice: item.id }
    })
  }
</script>
<template>
  <div class="panel empty" v-if="!viewer && !bulletins">
    <MessagesSquare />
    <b>{{ t('登录后查看你的消息') }}</b>
    <button @click="requireLogin" class="primary">{{ t('登录') }}</button>
  </div>
  <section v-else class="panel inbox" :class="{ selected: detail }">
    <div class="channels">
      <header class="row">
        <h3>{{ t('消息') }}</h3>
        <small class="push connection" :class="{ online }">{{
          online ? t('实时在线') : t('正在重连')
        }}</small>
      </header>
      <div v-scroll="'chats'" class="dialogs">
        <RouterLink to="/messages" class="row peer" :class="{ active: notices }">
          <i class="peer-icon activity"><Bell /></i>
          <div>
            <b>{{ t('互动通知') }}</b>
            <small>{{ t('回复、引用和 @我') }}</small>
          </div>
          <sup v-if="unread.notifications">{{ unread.notifications }}</sup>
        </RouterLink>
        <RouterLink to="/messages/announcements" class="row peer" :class="{ active: bulletins }">
          <i class="peer-icon announcements"><Megaphone /></i>
          <div>
            <b>{{ t('社区公告') }}</b>
            <small>{{ t('社区动态和重要通知') }}</small>
          </div>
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
            <b>{{ c.peer?.name || t('聊天广场') }}</b>
            <small>{{ excerpt(t, c.last_message) }}</small>
          </div>
          <sup v-if="c.unread_count">{{ c.unread_count }}</sup>
        </RouterLink>
        <ContentSkeleton v-if="loadingChats && !conversations" :count="3" compact />
        <div v-else-if="viewer && !conversations" class="empty">
          <button @click="loadConversations">{{ t('重新加载') }}</button>
        </div>
        <p v-else-if="!conversations?.length" class="empty">{{ t('从用户主页开始私聊') }}</p>
      </div>
    </div>
    <section v-if="bulletins" class="conversation notices">
      <PageBar fallback="/messages/chat">{{ t('社区公告') }}</PageBar>
      <div v-scroll="'news' + bulletinPage" class="notice-list" :key="bulletinPage">
        <ContentSkeleton v-if="loadingNews && !announcements" :count="4" compact />
        <div v-else-if="!announcements" class="empty">
          <button @click="loadAnnouncements">{{ t('重新加载') }}</button>
        </div>
        <RouterLink
          v-for="a in announcements?.items"
          :key="a.id"
          class="row notice"
          :to="'/announcements/' + a.id"
        >
          <Megaphone class="accent" />
          <strong>{{ a.title }}</strong>
          <time>{{ time(a.starts_at || a.created_at) }}</time>
        </RouterLink>
        <Pager v-if="announcements" v-bind="announcements" @go="bulletinPage = $event" />
        <div v-if="announcements && !announcements.items.length" class="empty">
          <Megaphone />{{ t('暂无公告') }}
        </div>
      </div>
    </section>
    <section v-else-if="notices" class="conversation notices">
      <PageBar fallback="/messages/chat">
        {{ t('互动通知') }}
        <template #actions>
          <button
            class="push row read-all"
            :disabled="!unread.notifications || !notifications?.through_id"
            @click="readAll"
          >
            <CheckCheck />
            {{ t('全部已读') }}
          </button>
        </template>
      </PageBar>
      <div class="row filters">
        <button
          v-for="(label, key) in {
            '': t('全部'),
            mention: t('@我'),
            reply: t('回复'),
            quote: t('引用')
          }"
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
      <div v-scroll="reason + page" class="notice-list" :key="reason + page">
        <ContentSkeleton v-if="loadingNotices && !notifications" :count="4" compact />
        <div v-else-if="!notifications" class="empty">
          <button @click="loadNotices">{{ t('重新加载') }}</button>
        </div>
        <button class="row notice" v-for="n in notifications?.items" :key="n.id" @click="open(n)">
          <Avatar :user="n.actor" />
          <div>
            <b>{{ n.actor.name }}</b>
            {{
              n.reasons.includes('quote')
                ? t('引用了你的内容')
                : n.reasons.includes('reply')
                  ? t('回复了你')
                  : ''
            }}{{
              n.reasons.includes('mention')
                ? n.reasons.length > 1
                  ? t('并提到了你')
                  : t('提到了你')
                : ''
            }}
            <small>{{ n.excerpt || t('[图片]') }}</small>
          </div>
          <time>{{ time(n.created_at) }}</time>
          <i v-if="!n.read_at" />
        </button>
        <Pager v-if="notifications" v-bind="notifications" @go="page = $event" />
        <div v-if="notifications && !notifications.items.length" class="empty">
          <Bell />
          {{ t('暂无互动消息') }}
        </div>
      </div>
    </section>
    <Chat
      v-else-if="selected"
      :key="selected.id || selected.peer?.unique_id"
      :conversation="selected"
      @refresh="loadConversations"
      @preview="selected.last_message = $event"
    />
    <template v-else>
      <PageBar v-if="mobile && detail" fallback="/messages/chat">
        {{ chat === 'lobby' ? t('聊天广场') : t('消息') }}
      </PageBar>
      <ContentSkeleton
        v-if="loadingChats && (detail || (!mobile && !conversations))"
        :count="4"
        compact
      />
      <div class="empty" v-else>
        <MessageCircleMore />
        <template v-if="detail && conversations && !route.query.to">
          {{ t('会话不存在') }}
          <RouterLink to="/messages/chat" replace>{{ t('返回消息列表') }}</RouterLink>
        </template>
        <button v-else-if="detail" @click="loadConversations">{{ t('重新加载') }}</button>
        <template v-else>{{ t('选择一条会话开始聊天') }}</template>
      </div>
    </template>
  </section>
</template>
