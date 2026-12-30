<script setup lang="ts">
  import { computed, ref, watch } from 'vue'
  import Taro, { useDidShow, useDidHide } from '@tarojs/taro'
  import type {
    Announcement,
    Conversation,
    Profile,
    Page,
    Message
  } from '../../../resources/js/types'
  import {
    api,
    auth,
    bbs,
    colors,
    refreshUnread,
    t,
    theme,
    time,
    unread,
    usePage,
    viewer
  } from '../forum'
  import { revision } from '../realtime'
  import Avatar from '../components/Avatar.vue'
  import Navigation from '../components/Navigation.vue'
  import Glyph from '../components/Icon.vue'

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
  usePage('消息')
  const tabs = { chat: '消息', notices: '互动通知', news: '社区公告' }
  const tab = ref('chat')
  const chats = ref<Conversation[]>([])
  const notices = ref<Page<Notice> & { through_id: number }>()
  const news = ref<Page<Announcement>>()
  const pageInfo = computed(() =>
    tab.value === 'news'
      ? news.value
      : tab.value === 'notices' && viewer.value
        ? notices.value
        : undefined
  )
  let active = false
  let latest = 0
  async function load(page = 1) {
    if (!active) return
    const task = ++latest
    if (tab.value === 'news') {
      const result = await bbs.announcements(page)
      if (task === latest) news.value = result
    } else if (viewer.value && tab.value === 'chat') {
      const result = await bbs.conversations()
      if (task === latest) chats.value = result
    } else if (viewer.value) {
      const result = await api<NonNullable<typeof notices.value>>('/notifications?page=' + page)
      if (task === latest) notices.value = result
    }
  }
  useDidShow(() => {
    active = true
    return load(pageInfo.value?.page)
  })
  useDidHide(() => {
    active = false
  })
  watch([tab, viewer], () => load())
  watch(revision, () => {
    if (tab.value !== 'news') return load(pageInfo.value?.page)
  })
  async function read(item?: Notice) {
    if (!item) {
      await api('/notifications/read', 'PUT', { through_id: notices.value!.through_id })
      await load(pageInfo.value?.page)
    } else {
      if (!item.read_at) await api('/notifications/' + item.id + '/read', 'PUT')
      Taro.navigateTo({
        url:
          item.source_type === 'message'
            ? '/pages/chat?id=lobby&message=' + item.source_id
            : '/pages/topic?id=' +
              item.topic_id +
              (item.source_type === 'reply' ? '&reply=' + item.source_id : '')
      })
    }
    await refreshUnread()
  }
  function excerpt(last?: Message) {
    if (!last) return t('来聊聊吧')
    if (last.recalled_at || last.hidden_at) return t('消息已不可见')
    return last.content || t(last.attachments?.[0]?.mime.startsWith('image/') ? '[图片]' : '[文件]')
  }
</script>
<template>
  <view class="screen pad has-nav" :class="theme" :style="colors">
    <view class="tabs row" style="margin-bottom: 14px">
      <view
        v-for="(label, id) in tabs"
        :key="id"
        class="option"
        :class="{ active: tab === id }"
        @tap="tab = id"
      >
        {{ t(label) }}
        <text v-if="id === 'notices' && unread.notifications" class="count">
          {{ unread.notifications }}
        </text>
      </view>
    </view>
    <view v-if="tab === 'news' && news" class="card">
      <view class="name brand row">
        <Glyph name="speaker" color="brand" />
        {{ t('社区公告') }}
      </view>
      <view
        v-for="item in news.items"
        :key="item.id"
        class="item"
        @tap="Taro.navigateTo({ url: '/pages/announcement?id=' + item.id })"
      >
        <view class="name">{{ item.title }}</view>
        <view class="muted small">{{ time(item.starts_at || item.created_at) }}</view>
      </view>
      <view v-if="!news.total" class="empty">{{ t('暂无公告') }}</view>
    </view>
    <view v-else-if="!viewer && tab !== 'news'" class="card">
      <view class="empty">{{ t('登录后查看你的消息') }}</view>
      <button class="primary" @tap="auth">{{ t('登录') }}</button>
    </view>
    <view v-else-if="tab === 'chat'" class="card">
      <view
        v-for="chat in chats"
        :key="chat.id"
        class="item row gap conversation"
        @tap="Taro.navigateTo({ url: '/pages/chat?id=' + chat.id })"
      >
        <Avatar v-if="chat.peer" :user="chat.peer" :size="43" />
        <view v-else class="round"><Glyph name="chat" color="brand" /></view>
        <view class="grow">
          <view class="row">
            <text class="name grow ellipsis">{{ chat.peer?.name || t('全站聊天室') }}</text>
            <text v-if="chat.last_message" class="muted small">
              {{ time(chat.last_message.created_at) }}
            </text>
          </view>
          <view class="row small">
            <text class="muted ellipsis grow">{{ excerpt(chat.last_message) }}</text>
            <text v-if="chat.unread_count" class="count">{{ chat.unread_count }}</text>
          </view>
        </view>
      </view>
      <view v-if="!chats.length" class="empty">{{ t('从用户主页开始私聊') }}</view>
    </view>
    <view v-else-if="tab === 'notices' && notices" class="card">
      <view class="row between small">
        <text class="muted">{{ t('回复、引用和 @我') }}</text>
        <text v-if="unread.notifications" class="brand" @tap="read()">{{ t('全部已读') }}</text>
      </view>
      <view v-for="n in notices.items" :key="n.id" class="item row" @tap="read(n)">
        <Avatar :user="n.actor" />
        <view class="grow">
          <view class="small">
            <text class="name">{{ n.actor.name }}</text>
            {{
              t(
                n.reasons.includes('quote')
                  ? '引用了你的内容'
                  : n.reasons.includes('reply')
                    ? '回复了你'
                    : '提到了你'
              )
            }}
          </view>
          <view class="ellipsis muted">{{ n.excerpt }}</view>
          <view class="small muted">{{ time(n.created_at) }}</view>
        </view>
        <view v-if="!n.read_at" class="dot" />
      </view>
      <view v-if="!notices.total" class="empty">{{ t('暂无互动消息') }}</view>
    </view>
    <view v-if="pageInfo" class="row between brand small item">
      <text v-if="pageInfo.page > 1" @tap="load(pageInfo.page - 1)">{{ t('上一页') }}</text>
      <text
        v-if="pageInfo.page * pageInfo.per_page < pageInfo.total"
        class="push"
        @tap="load(pageInfo.page + 1)"
      >
        {{ t('下一页') }}
      </text>
    </view>
    <Navigation current="messages" />
  </view>
</template>
<style>
  .dot {
    height: 7px;
    width: 7px;
    background: var(--brand);
    border-radius: 50%;
  }
  .conversation .round {
    width: 43px;
    height: 43px;
  }
</style>
