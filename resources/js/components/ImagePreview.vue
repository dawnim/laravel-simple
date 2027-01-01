<script setup lang="ts">
  import { onMounted, ref, shallowRef } from 'vue'
  import { ChevronLeft, ChevronRight, X } from 'lucide-vue-next'
  import type { ElImageViewer } from 'element-plus/es/components/image-viewer/index.mjs'
  import type { ImagePreview, ImagePreviewInstance } from 'vant/es/image-preview'

  const props = defineProps<{ images: string[]; index: number }>()
  const emit = defineEmits<{ close: []; change: [index: number] }>()
  const DesktopViewer = shallowRef<typeof ElImageViewer>()
  const TouchViewer = shallowRef<typeof ImagePreview>()
  const english = document.documentElement.lang.startsWith('en')
  const dialog = ref<HTMLDialogElement>()
  const swipe = ref<ImagePreviewInstance>()
  const show = ref(false)
  const active = ref(props.index)

  onMounted(async () => {
    dialog.value!.showModal()
    // 加载预览组件期间或旧版本分包失效时，仍可看图和关闭。
    try {
      if (matchMedia('(pointer: coarse)').matches) {
        TouchViewer.value = (await import('vant/es/image-preview')).default
      } else {
        DesktopViewer.value = (
          await import('element-plus/es/components/image-viewer/index.mjs')
        ).default
      }
    } catch (error) {
      console.warn(error)
    }
  })

  function change(index: number) {
    active.value = index
    emit('change', index)
  }
</script>

<template>
  <dialog ref="dialog" class="image-preview" @close="emit('close')">
    <TouchViewer
      v-if="TouchViewer"
      ref="swipe"
      v-model:show="show"
      :images="images"
      :start-position="index"
      :loop="false"
      :show-index="images.length > 1"
      @vue:mounted="show = true"
      @change="change"
      @closed="dialog?.close()"
    >
      <template #index>
        <button
          :disabled="!active"
          :aria-label="english ? 'Previous' : '上一张'"
          @click="swipe?.prev()"
          ><ChevronLeft
        /></button>
        {{ active + 1 }} / {{ images.length }}
        <button
          :disabled="active === images.length - 1"
          :aria-label="english ? 'Next' : '下一张'"
          @click="swipe?.next()"
          ><ChevronRight
        /></button>
      </template>
    </TouchViewer>
    <DesktopViewer
      v-else-if="DesktopViewer"
      :url-list="images"
      :initial-index="index"
      :show-progress="images.length > 1"
      :zoom-rate="1.4"
      hide-on-click-modal
      @switch="change"
      @close="dialog?.close()"
    />
    <img v-else class="preview-original" :src="images[index]" alt="" @click="dialog?.close()" />
    <button
      v-if="!DesktopViewer"
      class="close-image"
      :aria-label="english ? 'Close' : '关闭大图'"
      @click="dialog?.close()"
    >
      <X />
    </button>
    <slot :src="images[active]" />
  </dialog>
</template>

<style>
  @import 'element-plus/theme-chalk/el-icon.css';
  @import 'element-plus/theme-chalk/el-image-viewer.css';
  /* 只加载预览用到的样式，保留站点自己的全局排版。 */
  @import 'vant/es/style/css-variables.css';
  @import 'vant/es/style/animation.css';
  @import 'vant/es/image/index.css';
  @import 'vant/es/loading/index.css';
  @import 'vant/es/overlay/index.css';
  @import 'vant/es/popup/index.css';
  @import 'vant/es/swipe/index.css';
  @import 'vant/es/swipe-item/index.css';
  @import 'vant/es/image-preview/index.css';

  dialog.image-preview {
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    padding: 0;
    border: 0;
    color: white;
    background: transparent;
    touch-action: none;
  }
  dialog.image-preview::backdrop {
    background: #080f14;
    backdrop-filter: none;
  }
  .image-preview .preview-original {
    width: 100%;
    height: 100%;
    object-fit: contain;
  }
  .image-preview .van-image-preview__index {
    display: flex;
    align-items: center;
    top: calc(12px + env(safe-area-inset-top));
    gap: 8px;
    font-variant-numeric: tabular-nums;
  }
  .image-preview button {
    display: grid;
    place-items: center;
    color: white;
    width: 44px;
    height: 44px;
    padding: 0;
    border-radius: 50%;
  }
  .image-preview button:disabled {
    opacity: 0.35;
  }
  .image-preview .close-image,
  .image-preview .save-image {
    position: fixed;
    z-index: 9999;
    top: calc(12px + env(safe-area-inset-top));
    right: 16px;
    background: color-mix(in srgb, var(--fill) 30%, #17252d);
  }
  .image-preview .save-image {
    left: 16px;
  }
  .el-image-viewer__wrapper {
    --el-text-color-regular: color-mix(in srgb, var(--fill) 30%, #17252d);
    --el-transition-duration: 0.18s;
    --viewer-bottom: calc(18px + env(safe-area-inset-bottom));
    touch-action: none;
  }
  .el-image-viewer__wrapper .el-image-viewer__mask {
    background: #080f14;
    opacity: 1;
  }
  .el-image-viewer__wrapper .el-image-viewer__canvas {
    padding: 64px 76px 80px;
  }
  .el-image-viewer__img {
    cursor: grab;
    flex: none;
    max-width: none;
  }
  .el-image-viewer__wrapper .el-image-viewer__btn {
    opacity: 1;
  }
  .el-image-viewer__wrapper .el-image-viewer__close {
    top: calc(12px + env(safe-area-inset-top));
    right: 16px;
    font-size: 22px;
  }
  .el-image-viewer__wrapper .el-image-viewer__progress {
    top: calc(22px + env(safe-area-inset-top));
    bottom: auto;
    font-size: 14px;
    font-variant-numeric: tabular-nums;
  }
  .el-image-viewer__wrapper .el-image-viewer__prev {
    left: 16px;
  }
  .el-image-viewer__wrapper .el-image-viewer__next {
    right: 16px;
  }
  .el-image-viewer__wrapper .el-image-viewer__actions {
    bottom: var(--viewer-bottom);
    padding: 0 4px;
  }
  .el-image-viewer__wrapper .el-image-viewer__actions__inner {
    gap: 0;
    font-size: 20px;
    padding: 0;
  }
  .el-image-viewer__actions__inner .el-icon {
    width: min(44px, 12vw);
    height: 44px;
  }
  .el-image-viewer__actions__inner .el-icon:hover {
    color: #61dfc6;
  }
  .el-image-viewer__wrapper .el-image-viewer__actions__divider {
    margin: 0;
  }
  @media (max-width: 760px) {
    .el-image-viewer__wrapper .el-image-viewer__canvas {
      padding-inline: 0;
    }
    .el-image-viewer__wrapper :is(.el-image-viewer__prev, .el-image-viewer__next) {
      top: auto;
      bottom: var(--viewer-bottom);
      transform: none;
    }
  }
</style>
