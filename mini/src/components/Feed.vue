<script setup lang="ts">
  import { ref, watch } from 'vue'
  import Taro, { useDidShow, useReachBottom, usePullDownRefresh } from '@tarojs/taro'
  import type { Reply, Page, Topic } from '../../../resources/js/types'
  import { api, bbs, t, time } from '../forum'
  import Post from './Post.vue'

  const props = defineProps<{ query: string; tab?: string }>()
  const topics = ref<Topic[]>([])
  const replies = ref<Reply[]>([])
  const more = ref(false)
  const busy = ref(false)
  const error = ref('')
  let page = 0
  let task = 0
  async function load(next = 1) {
    if (!props.query) return
    const id = ++task
    busy.value = true
    error.value = ''
    const query = props.query + '&page=' + next
    try {
      if (props.tab === 'replies') {
        const result = await api<Page<Reply>>('/me/replies?' + query)
        if (id !== task) return
        replies.value = next === 1 ? result.items : replies.value.concat(result.items)
        more.value = replies.value.length < result.total
      } else {
        const result = await bbs.topics(query, props.tab === 'saved')
        if (id !== task) return
        topics.value = next === 1 ? result.items : topics.value.concat(result.items)
        more.value = topics.value.length < result.total
      }
      page = next
    } catch (e) {
      if (id === task) error.value = (e as Error).message
    } finally {
      if (id === task) busy.value = false
    }
  }
  watch(
    () => [props.query, props.tab],
    () => {
      topics.value = []
      replies.value = []
      load()
    }
  )
  useDidShow(() => load())
  usePullDownRefresh(() => load().finally(() => Taro.stopPullDownRefresh()))
  useReachBottom(() => {
    if (more.value && !busy.value) load(page + 1)
  })
</script>
<template>
  <template v-if="query">
    <view v-if="error" class="empty" @tap="load()">{{ error }} · {{ t('重新加载') }}</view>
    <template v-else-if="!topics.length && !replies.length">
      <template v-if="busy">
        <view v-for="i in 2" :key="i" class="card">
          <view class="skeleton" style="width: 45%" />
          <view class="skeleton" />
          <view class="skeleton" style="width: 75%" />
          <view class="skeleton" style="height: 150px" />
        </view>
      </template>
      <view v-else class="empty">{{ t('这里还没有内容') }}</view>
    </template>
    <template v-else-if="tab === 'replies'">
      <view
        v-for="r in replies"
        :key="r.id"
        class="card"
        @tap="Taro.navigateTo({ url: '/pages/topic?id=' + r.topic_id + '&reply=' + r.id })"
      >
        <view class="name ellipsis">{{ r.topic_title }}</view>
        <view class="paragraph clip">{{ r.content || t('[图片]') }}</view>
        <view class="muted small">{{ time(r.created_at) }}</view>
      </view>
    </template>
    <template v-else><Post v-for="topic in topics" :key="topic.id" :topic="topic" /></template>
    <view v-if="more && !error" class="more" @tap="!busy && load(page + 1)">
      {{ t(busy ? '正在加载…' : '加载更多') }}
    </view>
  </template>
</template>
