<script setup lang="ts">
  import { ref } from 'vue'
  import Taro from '@tarojs/taro'
  import type { SiteFooter } from '../../../resources/js/types'
  import { bbs, t } from '../forum'

  const footer = ref<SiteFooter>()
  bbs
    .footer()
    .then((info) => (footer.value = info))
    .catch(() => {})
</script>
<template>
  <view v-if="footer" class="site-footer muted small">
    <view>{{ footer.copyright }}</view>
    <view
      v-for="item in footer.records"
      :key="item.url"
      @tap="Taro.setClipboardData({ data: item.url })"
    >
      {{ item.label }}
    </view>
    <button
      v-for="item in footer.links"
      :key="item.label"
      :aria-label="t('复制链接') + ' · ' + t(item.label)"
      @tap="Taro.setClipboardData({ data: item.url })"
      >{{ t(item.label) }}</button
    >
  </view>
</template>
<style>
  .site-footer {
    padding: 18px 12px 4px;
    text-align: center;
    line-height: 2;
  }
  .site-footer button {
    display: inline-block;
    padding: 7px 12px;
  }
</style>
