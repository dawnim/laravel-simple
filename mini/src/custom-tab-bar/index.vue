<script setup lang="ts">
  import Taro from '@tarojs/taro'
  import { auth, board, colors, current, t, theme, unread } from '../forum'
  import Glyph from '../components/Icon.vue'

  const links = [
    ['home', 'home', '广场'],
    ['boards', 'grid', '版块'],
    ['publish', 'plus', '发布'],
    ['messages', 'chat', '消息'],
    ['me', 'user', '我的']
  ]
  function go(page: string) {
    if (page === current.value) {
      Taro.pageScrollTo({ scrollTop: 0 })
    } else if (page === 'publish') {
      if (auth())
        Taro.navigateTo({
          url: '/pages/publish?board=' + (current.value === 'home' ? board.value : 0)
        })
    } else {
      Taro.switchTab({ url: '/pages/' + page })
    }
  }
</script>
<template>
  <view class="screen dock row navigation" :class="theme" :style="colors">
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
  .navigation.screen {
    min-height: 0;
  }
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
