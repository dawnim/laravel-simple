<script setup lang="ts">
  import { ref } from 'vue'
  import { useDidShow, useRouter, useShareAppMessage } from '@tarojs/taro'
  import type { Announcement } from '../../../resources/js/types'
  import { api, colors, t, theme, time, usePage } from '../forum'
  import Markdown from '../components/Markdown.vue'

  usePage('社区公告')
  const id = Number(useRouter().params.id)
  const post = ref<Announcement>()
  useDidShow(async () => {
    post.value = await api('/announcements/' + id)
  })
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
  </view>
</template>
