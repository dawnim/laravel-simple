<script setup lang="ts">
  import { ref, watch } from 'vue'
  import Taro, { useDidHide, useDidShow, useReachBottom, usePullDownRefresh } from '@tarojs/taro'
  import type { Reply, Page, Topic } from '../../../resources/js/types'
  import { api, bbs, t, time, token, unavailable } from '../forum'
  import Post from './Post.vue'

  const props = defineProps<{ query: string; tab?: string }>()
  const rows = ref<(Topic | Reply)[]>()
  const more = ref(false)
  const busy = ref(false)
  const error = ref('')
  let active = false
  let page = 1
  let task = 0
  async function load(next = 1, pages = 1) {
    if (!active || !props.query) return
    const id = ++task
    busy.value = true
    error.value = ''
    // 返回时按已读深度刷新，避免滚到第 2 页后列表又被截成 20 条。
    const limit = pages * 20
    const size = Math.min(limit, 100)
    const items: (Topic | Reply)[] = []
    let total = 0
    try {
      for (let p = next; items.length < limit; p++) {
        const query = props.query + '&page=' + p + '&per_page=' + size
        const result =
          props.tab === 'replies'
            ? await api<Page<Reply>>('/me/replies?' + query)
            : await bbs.topics(query, props.tab === 'saved')
        if (id !== task) return
        total = result.total
        items.push(...result.items)
        if (p * size >= total) break
      }
      rows.value = next === 1 ? items.slice(0, limit) : [...rows.value!, ...items]
      page = Math.ceil(rows.value.length / 20) || 1
      more.value = rows.value.length < total
    } catch (e) {
      if (id !== task) return
      if (unavailable(e)) rows.value = undefined
      error.value = (e as Error).message
    } finally {
      if (id === task) busy.value = false
    }
  }
  watch([() => props.query, () => props.tab, token], () => {
    task++
    rows.value = undefined
    page = 1
    more.value = busy.value = false
    load()
  })
  useDidShow(() => {
    active = true
    return load(1, page)
  })
  useDidHide(() => {
    active = false
    task++
    busy.value = false
  })
  usePullDownRefresh(() => load().finally(() => Taro.stopPullDownRefresh()))
  useReachBottom(() => {
    if (more.value && !busy.value && !error.value) load(page + 1)
  })
</script>
<template>
  <template v-if="query">
    <template v-if="!rows && busy">
      <view v-for="i in 2" :key="i" class="card">
        <view class="skeleton" style="width: 45%" />
        <view class="skeleton" />
        <view class="skeleton" style="width: 75%" />
        <view class="skeleton" style="height: 150px" />
      </view>
    </template>
    <view v-else-if="rows && !rows.length" class="empty">{{ t('这里还没有内容') }}</view>
    <template v-for="r in rows" :key="r.id">
      <Post v-if="'board_id' in r" :topic="r" />
      <view
        v-else
        class="card"
        @tap="Taro.navigateTo({ url: '/pages/topic?id=' + r.topic_id + '&reply=' + r.id })"
      >
        <view class="name ellipsis">{{ r.topic_title }}</view>
        <view class="paragraph clip">{{ r.content || t('[图片]') }}</view>
        <view class="muted small">{{ time(r.created_at) }}</view>
      </view>
    </template>
    <view v-if="error" class="empty" @tap="load(1, page)">{{ error }} · {{ t('重新加载') }}</view>
    <view v-else-if="more" class="more" @tap="!busy && load(page + 1)">
      {{ t(busy ? '正在加载…' : '加载更多') }}
    </view>
  </template>
</template>
