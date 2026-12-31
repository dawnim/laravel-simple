<script setup lang="ts">
  import { shallowRef, watch } from 'vue'
  import { onContentUpdated, useRoute } from 'vitepress'
  import DefaultTheme from 'vitepress/theme'
  import ImagePreview from '../../../resources/js/components/ImagePreview.vue'

  const route = useRoute()
  const gallery = shallowRef<{
    urls: string[]
    index: number
    tabs: NodeListOf<HTMLInputElement>
  }>()
  watch(
    () => route.path,
    () => (gallery.value = undefined)
  )

  onContentUpdated(() => {
    // 首页各展示区独立切换，正文按篇浏览，保留带链接的插图原有行为。
    for (const group of document.querySelectorAll('.previews, .VPDoc .vp-doc')) {
      const home = group.matches('.previews')
      const images = [...group.querySelectorAll<HTMLImageElement>('img[src]:not(.emoji)')].filter(
        (img) => home || !img.closest('a, button, .docs-mermaid')
      )
      const tabs = group.querySelectorAll<HTMLInputElement>(':scope > input[type=radio]')
      images.forEach((img, index) => {
        const trigger = img.closest('a') || img
        if (!home) {
          img.tabIndex = 0
          img.role = 'button'
          img.onkeydown = (event) => {
            if (event.key === 'Enter' || event.key === ' ') {
              event.preventDefault()
              img.click()
            }
          }
        }
        trigger.onclick = (event) => {
          if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
          event.preventDefault()
          gallery.value = { urls: images.map((img) => img.currentSrc || img.src), index, tabs }
        }
      })
    }
  })
</script>

<template>
  <DefaultTheme.Layout>
    <template #layout-bottom>
      <ImagePreview
        v-if="gallery"
        :images="gallery.urls"
        :index="gallery.index"
        @change="gallery?.tabs[$event]?.click()"
        @close="gallery = undefined"
      />
    </template>
  </DefaultTheme.Layout>
</template>
