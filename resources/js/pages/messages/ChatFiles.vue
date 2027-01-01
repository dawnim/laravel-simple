<script setup lang="ts">
  import { attachmentPath } from '../../api/community'
  import { device } from '../../platform'
  import { computed, ref, onMounted, onBeforeUnmount } from 'vue'
  import { File, Download } from 'lucide-vue-next'
  import { fileSize, isImage, ImageGallery, type Attachment } from '@dawnim/laravel-admin/media'
  import { api } from '../../api/request'
  import { openImages } from '../../forum'
  import { type Message } from '../../types'
  import { editorLocale as locale, t } from '../../i18n'
  import VoicePlayer from './VoicePlayer.vue'

  const props = defineProps<{ message: Message }>()
  const emit = defineEmits<{ resize: [element: HTMLElement, delta: number] }>()
  const gallery = ref<HTMLElement>()
  const images = ref<string[]>([])
  const loading = ref(true)
  const base = '/messages/' + props.message.id
  const photos = props.message.attachments.filter((file) => isImage(file.mime))
  const failed = ref<number[]>([])
  const files = computed(() =>
    props.message.attachments.filter(
      (file) => !isImage(file.mime) || failed.value.includes(file.id)
    )
  )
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
    const results = await Promise.allSettled(
      photos.map((file) => api<string>(attachmentPath(base, file.id)))
    )
    loading.value = false
    results.forEach((result, index) => {
      if (result.status === 'rejected') failed.value.push(photos[index].id)
      else if (gallery.value) images.value.push(result.value)
      else URL.revokeObjectURL(result.value)
    })
  })
  onBeforeUnmount(() => {
    observer?.disconnect()
    images.value.forEach((url) => URL.revokeObjectURL(url))
  })
  async function download(file: Attachment) {
    if (device.app) return device.app.save({ message: props.message.id, file })
    const url = await api<string>(attachmentPath(base, file.id))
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
  <template v-for="f in files" :key="f.id">
    <VoicePlayer v-if="f.mime.startsWith('audio/')" :message="message.id" :file="f" />
    <button
      v-else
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
