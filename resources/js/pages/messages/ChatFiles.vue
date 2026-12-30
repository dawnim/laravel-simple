<script setup lang="ts">
  import { device } from '../../platform'
  import { ref, onMounted, onBeforeUnmount } from 'vue'
  import { File, Download } from 'lucide-vue-next'
  import { fileSize, isImage, ImageGallery, type Attachment } from '@dawnim/laravel-admin/media'
  import { api } from '../../api/request'
  import { openImages } from '../../forum'
  import { type Message } from '../../types'
  import { editorLocale as locale, t } from '../../i18n'

  const props = defineProps<{ message: Message }>()
  const emit = defineEmits<{ resize: [element: HTMLElement, delta: number] }>()
  const gallery = ref<HTMLElement>()
  const images = ref<string[]>([])
  const loading = ref(true)
  const source = '/messages/' + props.message.id + '/attachments/'
  const photos = props.message.attachments.filter((file) => isImage(file.mime))
  const files = ref(props.message.attachments.filter((file) => !isImage(file.mime)))
  let observer: ResizeObserver | undefined
  onMounted(async () => {
    if (!gallery.value) return
    let height = gallery.value.getBoundingClientRect().height
    observer = new ResizeObserver(([entry]) => {
      const next = entry.contentRect.height
      emit('resize', gallery.value!, next - height)
      height = next
    })
    observer.observe(gallery.value)
    const results = await Promise.allSettled(photos.map((file) => api<string>(source + file.id)))
    loading.value = false
    results.forEach((result, index) => {
      if (result.status === 'rejected') files.value.push(photos[index])
      else if (gallery.value) images.value.push(result.value)
      else URL.revokeObjectURL(result.value)
    })
  })
  onBeforeUnmount(() => {
    observer?.disconnect()
    images.value.forEach((url) => URL.revokeObjectURL(url))
  })
  async function download(file: Attachment) {
    const url = await api<string>(source + file.id)
    if (device.app) {
      try {
        return await device.app.save(url, file.name)
      } finally {
        URL.revokeObjectURL(url)
      }
    }
    const a = document.createElement('a')
    a.href = url
    a.download = file.name
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1500)
  }
</script>
<template>
  <div v-if="photos.length" ref="gallery" class="chat-photos">
    <div v-if="loading" class="image-gallery" :class="'tiles-' + photos.length" inert>
      <button v-for="photo in photos" :key="photo.id" />
    </div>
    <ImageGallery
      v-else
      :images="images"
      :locale="locale"
      mode="compact"
      @select="openImages(images, $event)"
    />
  </div>
  <button
    v-for="f in files"
    :key="f.id"
    class="file-card"
    :aria-label="t('下载 {name}', { name: f.name })"
    @click="download(f)"
  >
    <File />
    <span>
      {{ f.name }}
      <small>{{ fileSize(f.size) }}</small>
    </span>
    <Download />
  </button>
</template>
<style scoped>
  .chat-photos .image-gallery button {
    aspect-ratio: 1;
    background: var(--line);
  }
  .chat-photos :deep(.tiles-1 img) {
    aspect-ratio: auto 1;
  }
</style>
