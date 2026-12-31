<script setup lang="ts">
  import { computed, ref } from 'vue'
  import { useDidShow, useRouter, useShareAppMessage } from '@tarojs/taro'
  import type { Board } from '../../../resources/js/types'
  import { bbs, colors, t, theme, usePage } from '../forum'
  import Feed from '../components/Feed.vue'
  import Navigation from '../components/Navigation.vue'
  import SiteFooter from '../components/SiteFooter.vue'
  import Glyph from '../components/Icon.vue'
  import island from '../../../public/pwa/island.svg?raw'

  usePage('青屿社区')
  const boards = ref<Board[]>([])
  const board = ref(Number(useRouter().params.board || 0))
  const sorts = { active: '活跃', latest: '最新', hot: '热门' }
  const sort = ref('active')
  const search = ref('')
  const keyword = ref('')
  const query = computed(
    () =>
      'sort=' +
      sort.value +
      (board.value ? '&board_id=' + board.value : '') +
      (keyword.value ? '&keyword=' + encodeURIComponent(keyword.value) : '')
  )
  useDidShow(async () => {
    boards.value = await bbs.boards()
  })
  useShareAppMessage(() => ({ title: t('青屿社区'), path: '/pages/home?board=' + board.value }))
</script>
<template>
  <view class="screen pad has-nav" :class="theme" :style="colors">
    <view class="row gap heading">
      <image
        class="island"
        :src="
          'data:image/svg+xml,' + encodeURIComponent(island.replace('#0b8975', colors['--brand']))
        "
      />
      <view class="row field finder grow">
        <Glyph name="search" :size="17" />
        <input
          v-model="search"
          id="search"
          class="grow"
          :placeholder="t('搜索主题')"
          confirm-type="search"
          @confirm="keyword = search.trim()"
        />
        <view v-if="search || keyword" @tap="search = keyword = ''">
          <Glyph name="close" :size="16" />
        </view>
      </view>
    </view>
    <scroll-view :scroll-x="true" class="chips">
      <view class="chip" :class="{ active: board === 0 }" @tap="board = 0">{{ t('全部') }}</view>
      <view
        v-for="b in boards"
        :key="b.id"
        class="chip"
        :class="{ active: board === b.id }"
        @tap="board = b.id"
      >
        <Glyph :name="b.icon" :size="15" :color="board === b.id ? 'brand' : ''" />
        {{ t(b.name) }}
      </view>
    </scroll-view>
    <view class="row gap item order">
      <text
        v-for="(label, id) in sorts"
        :key="id"
        :class="sort === id ? 'active' : 'muted'"
        @tap="sort = id"
      >
        {{ t(label) }}
      </text>
    </view>
    <Feed :query="query" />
    <SiteFooter />
    <Navigation current="home" :board="board" />
  </view>
</template>
<style>
  .heading {
    padding: 3px 0 14px;
  }
  .island {
    flex-shrink: 0;
    width: 36px;
    height: 36px;
  }
  .finder {
    background: var(--surface);
    border-radius: 20px;
  }
  .order {
    font-size: 15px;
    padding: 13px 4px;
  }
  .order .active {
    font-weight: 650;
    position: relative;
  }
  .order .active::after {
    content: '';
    position: absolute;
    bottom: -5px;
    left: 20%;
    right: 20%;
    height: 3px;
    border-radius: 4px;
    background: var(--brand);
  }
</style>
