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
      <div v-if="html" ref="body" class="markdown-body" v-html="html" @click="previewImage" />
      <p v-else>{{ item.text || item.content }}</p>
      <div v-if="!item.title && photos.length" class="photos">
        <ElImage
          v-for="(src, index) in photos"
          :key="src"
          :src="src"
          fit="cover"
          preview-teleported
          :initial-index="index"
          :preview-src-list="photos"
        />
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
        @close="active = undefined"
      />
    </div>
  </ElDialog>
</template>

<script setup lang="ts">
  import { getCurrentInstance, ref, onBeforeUnmount, onMounted, nextTick } from 'vue'
  import { ElLink, ElImage, ElDialog, ElImageViewer, vLoading } from 'element-plus'
  import {
    dateLabel,
    request,
    requestBlob,
    requestFile,
    type Attachment
  } from '@dawnim/laravel-admin'
  import { enhanceMarkdown, renderMarkdown } from '@dawnim/laravel-admin/editor'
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
    muted_until: number
    email?: string
    moderator?: number
    balance?: number
    author?: Profile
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
  const images = ref<string[]>([])
  const photos = ref<string[]>([])
  const gallery = ref<string[]>([])
  const active = ref<number>()
  const html = ref('')
  const body = ref<HTMLElement>()
  const attachments = item.attachments || []
  const files = attachments.filter((a) => !a.mime.startsWith('image/'))
  onMounted(async () => {
    try {
      const post = item.title ? await request<ModerationItem>(base) : item
      const imageIDs =
        post.image_ids || attachments.filter((a) => a.mime.startsWith('image/')).map((a) => a.id)
      const blobs = await Promise.all(
        imageIDs.map((id) => requestBlob(`${base}/attachments/${id}`))
      )
      if (!visible.value) return
      images.value = blobs.map((b) => URL.createObjectURL(b))
      if ((item.title || resource === 'replies') && post.content) {
        html.value = renderMarkdown(post.content, {
          attachmentURL: (id) => images.value[imageIDs.indexOf(id)] || ''
        })
        await nextTick()
        if (body.value) enhanceMarkdown(body.value, $i18n.locale)
      }
      const inline = new Set(Array.from(body.value?.querySelectorAll('img') || [], (el) => el.src))
      photos.value = images.value.filter((url) => !inline.has(url))
    } finally {
      loading.value = false
    }
  })
  onBeforeUnmount(() => {
    visible.value = false
    images.value.forEach((url) => URL.revokeObjectURL(url))
  })
  function previewImage(event: MouseEvent) {
    if (!(event.target instanceof HTMLImageElement)) return
    gallery.value = Array.from(
      new Set(Array.from(body.value!.querySelectorAll('img'), (img) => img.src))
    )
    active.value = gallery.value.indexOf(event.target.src)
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
  .photos .el-image {
    width: 110px;
    height: 110px;
    border-radius: 8px;
  }
  .markdown-body :deep(img) {
    cursor: zoom-in;
    max-width: 100%;
  }
</style>
