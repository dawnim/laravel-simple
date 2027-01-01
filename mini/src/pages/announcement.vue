<script setup lang="ts">
  import { ref } from 'vue'
  import { useDidShow, useRouter, useShareAppMessage } from '@tarojs/taro'
  import type { Announcement } from '../../../resources/js/types'
  import { api, colors, t, theme, time, unavailable, usePage, useRecent } from '../forum'
  import Markdown from '../components/Markdown.vue'

  usePage('社区公告')
  const id = Number(useRouter().params.id)
  const post = useRecent<Announcement>('announcement:' + id)
  const error = ref('')
  async function load() {
    error.value = ''
    try {
      post.value = await api('/announcements/' + id)
    } catch (e) {
      if (unavailable(e)) post.value = undefined
      error.value = (e as Error).message
    }
  }
  useDidShow(load)
  useShareAppMessage(() => ({
    title: post.value?.title || t('社区公告'),
    path: '/pages/announcement?id=' + id
  }))
</script>
<template>
  <view class="screen pad" :class="theme" :style="colors">
    <view v-if="post" class="card">
      <view class="title">{{ post.title }}</view>
      <view class="small muted item">
        {{ t('社区公告') }} · {{ time(post.starts_at || post.created_at) }}
      </view>
      <Markdown :content="post.content" :base="'/announcements/' + id" />
    </view>
    <view v-else-if="error" class="empty" @tap="load">{{ error }} · {{ t('重新加载') }}</view>
    <view v-else class="card">
      <view class="skeleton" style="width: 55%" />
      <view class="skeleton" />
      <view class="skeleton" style="width: 75%" />
    </view>
  </view>
</template>
