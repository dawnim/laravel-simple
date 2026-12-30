<script setup lang="ts">
  import Taro from '@tarojs/taro'
  import { auth, t, theme, unread } from '../forum'
  import Glyph from './Icon.vue'

  const props = defineProps<{ current: string; board?: number }>()
  const links = [
    ['home', 'home', '广场'],
    ['boards', 'grid', '版块'],
    ['publish', 'plus', '发布'],
    ['messages', 'chat', '消息'],
    ['profile', 'user', '我的']
  ]
  function go(page: string) {
    if (page === props.current) {
      Taro.pageScrollTo({ scrollTop: 0 })
    } else if (page === 'publish') {
      if (auth()) Taro.navigateTo({ url: '/pages/publish?board=' + (props.board || 0) })
    } else {
      Taro.redirectTo({ url: '/pages/' + page })
    }
  }
</script>
<template>
  <view class="dock row navigation">
    <view
      v-for="[page, icon, label] in links"
      :key="page"
      :id="'nav-' + page"
      class="nav-item grow"
      :class="current === page ? 'active' : 'muted'"
      @tap="go(page)"
    >
      <view v-if="page === 'publish'" class="new-topic primary" :aria-label="t(label)">
        <Glyph name="plus" :color="theme === 'dark' ? '#122a27' : '#fff'" :size="24" />
      </view>
      <template v-else>
        <Glyph :name="icon" :color="current === page ? 'brand' : ''" :size="22" />
        <text>{{ t(label) }}</text>
        <text v-if="page === 'messages' && unread.messages + unread.notifications" class="count">
          {{ unread.messages + unread.notifications }}
        </text>
      </template>
    </view>
  </view>
</template>
<style>
  .navigation .nav-item {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    font-size: 11px;
  }
  .navigation .new-topic {
    width: 44px;
    border-radius: 14px;
    background: var(--brand);
  }
  .navigation .count {
    position: absolute;
    top: -3px;
    left: 56%;
  }
</style>
