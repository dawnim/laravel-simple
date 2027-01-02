<template>
  <ElDialog
    v-model="visible"
    :title="t('内容预览')"
    align-center
    width="min(740px,94vw)"
    @closed="$emit('close')"
  >
    <div class="preview" v-loading="loading">
      <div class="byline">
        <Avatar v-if="item.author" :user="item.author" style="width: 32px; height: 32px" />
        <b>{{ item.author?.name }}</b>
        <span v-if="item.region">{{ item.region }}</span>
        <span v-if="item.place">{{ t('标记地点') }} · {{ item.place }}</span>
        <span>{{ dateLabel(item.created_at) }}</span>
        <ElLink
          v-if="item.visible"
          :href="
            resource === 'announcements'
              ? '/announcements/' + item.id
              : resource === 'topics'
                ? '/t/' + item.id
                : '/t/' + item.topic_id + '#r-' + item.id
          "
          type="primary"
          target="_blank"
          rel="noopener"
        >
          {{ t('查看原文') }}
        </ElLink>
      </div>
      <h2 v-if="item.title">{{ item.title }}</h2>
      <div v-if="!loading" ref="body" @click="previewImage">
        <div v-if="html" class="markdown-body" v-html="html" />
        <p v-else>{{ item.text || item.content }}</p>
        <div v-if="photos.length" class="photos">
          <img v-for="id in photos" :key="id" :data-ref="id" :alt="t('[图片]')" />
        </div>
      </div>
      <div v-for="file in files" :key="file.id">
        <ElLink type="primary" @click="requestFile(base + '/attachments/' + file.id, file.name)">{{
          file.name
        }}</ElLink>
      </div>
      <ElImageViewer
        v-if="active !== undefined"
        teleported
        :url-list="gallery"
        :initial-index="active"
        @switch="showFull"
        @close="active = undefined"
      />
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
  import { getCurrentInstance, ref, onMounted, watch } from 'vue'
  import { ElLink, ElDialog, ElImageViewer, vLoading } from 'element-plus'
  import { dateLabel, request, requestFile, type Attachment } from '@dawnim/laravel-admin'
  import { useImages } from './images'
  import '@dawnim/laravel-admin/editor.css'
  import Avatar from '../../../../resources/js/components/Avatar.vue'
  import type { Profile } from '../../../../resources/js/types'

  export interface ModerationItem {
    id: number
    created_at: number
    updated_at: number
    name: string
    visible?: boolean
    region?: string
    place?: string
    muted_until: number
    email?: string
    moderator?: number
    score?: number
    balance?: number
    author?: Profile & { id: number }
    board_id?: number
    topic_id?: number
    title?: string
    text?: string
    content?: string
    image_ids?: number[]
    attachments?: Attachment[]
  }
  const { $t: t, $i18n } = getCurrentInstance()!.appContext.config.globalProperties
  const { item, resource } = defineProps<{ item: ModerationItem; resource: string }>()
  defineEmits<{ close: [] }>()
  const visible = ref(true)
  const loading = ref(true)
  const base = `/bbs/${resource}/${item.id}`
  const { options, loadImage } = useImages(base)
  const photos = ref<number[]>([])
  const gallery = ref<string[]>([])
  const active = ref<number>()
  const html = ref('')
  const body = ref<HTMLElement>()
  const attachments = item.attachments || []
  const files = attachments.filter((a) => !a.mime.startsWith('image/'))
  onMounted(async () => {
    try {
      const post = item.title && !item.content ? await request<ModerationItem>(base) : item
      if (!visible.value) return
      if ((item.title || resource === 'replies') && post.content)
        html.value = options.render(post.content)
      if (!item.title) {
        const inline = new Set(Array.from(html.value.matchAll(/data-ref="(\d+)"/g), (m) => +m[1]))
        const ids =
          post.image_ids || attachments.filter((a) => a.mime.startsWith('image/')).map((a) => a.id)
        photos.value = ids.filter((id) => !inline.has(id))
      }
    } finally {
      loading.value = false
    }
  })
  watch(
    body,
    (el) => {
      if (el) options.enhance(el, $i18n.locale)
    },
    { flush: 'post' }
  )
  let images: HTMLImageElement[] = []
  function previewImage(event: MouseEvent) {
    if (!(event.target instanceof HTMLImageElement)) return
    images = Array.from(body.value!.querySelectorAll('img'))
    gallery.value = images.map((image) => image.src)
    active.value = images.indexOf(event.target)
    showFull(active.value)
  }
  async function showFull(index: number) {
    const image = images[index]
    const id = image.dataset.ref
    if (id) gallery.value[index] = await loadImage(+id, true).catch(() => image.src)
  }
</script>
<style scoped>
  .preview {
    max-height: 68vh;
    overflow: auto;
    min-height: 96px;
    overflow-wrap: anywhere;
    scrollbar-width: none;
  }
  .byline,
  .photos {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }
  .byline {
    margin-bottom: 18px;
  }
  .byline > span:not(.avatar) {
    color: var(--el-text-color-secondary);
    font-size: 13px;
  }
  .byline .el-link {
    margin-left: auto;
  }
  h2 {
    margin: 0 0 16px;
    color: var(--el-text-color-primary);
    font-size: 19px;
  }
  p {
    white-space: pre-wrap;
    line-height: 1.8;
  }
  .photos {
    margin-top: 12px;
  }
  .photos img {
    width: 110px;
    height: 110px;
    object-fit: cover;
    cursor: zoom-in;
    border-radius: 8px;
  }
  .photos img:not([src]),
  .markdown-body :deep(img[data-ref]:not([src])) {
    display: block;
    min-height: 110px;
    background-color: var(--el-fill-color-light);
  }
  .markdown-body :deep(img) {
    cursor: zoom-in;
    max-width: 100%;
  }
</style>
