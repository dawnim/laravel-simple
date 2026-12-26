<script setup lang="ts">
  import { ref, onMounted, onBeforeUnmount } from 'vue'
  import { File, Download } from 'lucide-vue-next'
  import { fileSize, isImage, ImageGallery, type Attachment } from '@dawnim/laravel-admin/media'
  import { api, openImages, type Message } from './forum'
  const props = defineProps<{ message: Message }>()
  const images = ref<string[]>([])
  const source = '/messages/' + props.message.id + '/attachments/'
  const files = props.message.attachments.filter((file) => !isImage(file.mime))
  let disposed = false
  onMounted(async () => {
    const photos = props.message.attachments.filter((file) => isImage(file.mime))
    const urls = await Promise.all(photos.map((file) => api<string>(source + file.id)))
    if (disposed) urls.forEach((url) => URL.revokeObjectURL(url))
    else images.value = urls
  })
  onBeforeUnmount(() => {
    disposed = true
    images.value.forEach((url) => URL.revokeObjectURL(url))
  })
  async function download(file: Attachment) {
    const a = document.createElement('a')
    a.href = await api(source + file.id)
    a.download = file.name
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1500)
  }
</script>
<template>
  <ImageGallery :images="images" mode="compact" @select="openImages(images, $event)" />
  <button v-for="f in files" :key="f.id" class="file-card" @click="download(f)">
    <File />
    <span>
      {{ f.name }}
      <small>{{ fileSize(f.size) }}</small>
    </span>
    <Download />
  </button>
</template>
