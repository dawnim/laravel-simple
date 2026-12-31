<script setup lang="ts">
  import { ref } from 'vue'
  import Taro from '@tarojs/taro'
  import type { SiteFooter } from '../../../resources/js/types'
  import { bbs, t } from '../forum'
  import Glyph from './Icon.vue'

  const footer = ref<SiteFooter>()
  bbs
    .footer()
    .then((info) => (footer.value = info))
    .catch(() => {})
</script>
<template>
  <view v-if="footer" class="site-footer row muted small">
    <scroll-view :scroll-x="true" class="footer-info">
      <text>{{ footer.copyright }}</text>
      <text
        v-for="item in footer.records"
        :key="item.url"
        @tap="Taro.setClipboardData({ data: item.url })"
      >
        {{ item.label }}
      </text>
    </scroll-view>
    <button
      v-for="item in footer.links"
      :key="item.label"
      :aria-label="t('复制链接') + ' · ' + t(item.label)"
      @tap="Taro.setClipboardData({ data: item.url })"
    >
      <Glyph :name="item.label === '项目源码' ? 'ri:github-fill' : 'ri:book-open-line'" />
    </button>
  </view>
</template>
<style>
  .site-footer {
    padding-top: 12px;
    justify-content: center;
    gap: 0;
  }
  .footer-info {
    width: auto;
    min-width: 0;
    white-space: nowrap;
  }
  .footer-info text + text {
    margin-left: 12px;
  }
  .site-footer button {
    flex: 0 0 40px;
    padding: 10px;
  }
</style>
