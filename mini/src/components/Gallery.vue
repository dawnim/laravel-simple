<script setup lang="ts">
  import { attachmentPath } from '../../../resources/js/api/community'
  import Taro from '@tarojs/taro'
  import { computed } from 'vue'
  import { layout, site } from '../forum'

  const props = defineProps<{ base?: string; ids: number[] }>()
  const urls = computed(() => props.ids.map((id) => site + attachmentPath(props.base!, id)))
</script>
<template>
  <view
    v-if="ids.length"
    class="photos"
    :class="['photos-' + ids.length, layout === 'compact' ? 'compact' : 'square']"
  >
    <slot>
      <view
        v-for="url in urls"
        :key="url"
        class="photo"
        @tap.stop="Taro.previewImage({ urls, current: url })"
      >
        <image :src="url + '?thumb=1'" mode="aspectFill" :lazy-load="true" />
      </view>
    </slot>
  </view>
</template>
<style>
  .photos {
    display: grid;
    gap: 4px;
    grid-template-columns: repeat(3, 1fr);
    margin-top: 12px;
    border-radius: 12px;
    overflow: hidden;
  }
  .photos-1 {
    grid-template-columns: 1fr;
  }
  .photos-2,
  .photos-4,
  .square.photos-3 {
    grid-template-columns: repeat(2, 1fr);
  }
  .photo {
    position: relative;
    aspect-ratio: 1;
    background: var(--wash);
    min-width: 0;
    min-height: 0;
  }
  .photo image {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .photos.square {
    aspect-ratio: 1;
    grid-auto-rows: minmax(0, 1fr);
  }
  .square .photo {
    aspect-ratio: auto;
  }
  .square.photos-3 .photo:first-child,
  .square.photos-5 .photo:nth-child(2) {
    grid-row: span 2;
  }
  .square.photos-5 .photo:first-child,
  .square.photos-6 .photo:first-child {
    grid-area: 1 / 1 / 3 / 3;
  }
  .square.photos-7 .photo:first-child,
  .square.photos-7 .photo:last-child,
  .square.photos-8 .photo:first-child {
    grid-column: span 2;
  }
  .compact.photos-1 .photo {
    aspect-ratio: 1.85;
  }
  .compact.photos-5,
  .compact.photos-7,
  .compact.photos-8 {
    grid-template-columns: repeat(6, 1fr);
  }
  .compact.photos-5 .photo,
  .compact.photos-7 .photo,
  .compact.photos-8 .photo {
    grid-column: span 2;
  }
  .compact.photos-5 .photo:nth-child(-n + 2),
  .compact.photos-7 .photo:nth-child(-n + 4),
  .compact.photos-8 .photo:nth-child(-n + 2) {
    grid-column: span 3;
  }
</style>
