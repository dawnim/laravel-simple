<script setup lang="ts">
  import { ref } from 'vue'
  import Taro, { useDidShow } from '@tarojs/taro'
  import { bbs, colors, t, theme, usePage } from '../forum'
  import type { Board } from '../../../resources/js/types'
  import Navigation from '../components/Navigation.vue'
  import Glyph from '../components/Icon.vue'
  import coast from '../../../resources/js/images/coast.svg?raw'

  usePage('版块')
  const boards = ref<Board[]>()
  useDidShow(async () => {
    boards.value = await bbs.boards()
  })
</script>
<template>
  <view class="screen has-nav pad" :class="theme" :style="colors">
    <image
      style="width: 100%; height: 100px; border-radius: 16px"
      :src="'data:image/svg+xml,' + encodeURIComponent(coast)"
      mode="aspectFill"
    />
    <view class="muted small item">{{ t('浏览版块') }} · {{ boards?.length || 0 }}</view>
    <view
      v-for="b in boards"
      :key="b.id"
      class="card row gap board"
      @tap="Taro.redirectTo({ url: '/pages/home?board=' + b.id })"
    >
      <view class="round"><Glyph :name="b.icon" color="brand" /></view>
      <view class="grow">
        <view class="name">{{ t(b.name) }}</view>
        <view v-if="b.description" class="small muted">{{ t(b.description) }}</view>
      </view>
      <Glyph name="right" :size="17" />
    </view>
    <view v-if="boards && !boards.length" class="empty">{{ t('暂无可发布的版块') }}</view>
    <Navigation current="boards" />
  </view>
</template>
