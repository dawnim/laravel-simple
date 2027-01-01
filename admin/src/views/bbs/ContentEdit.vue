<template>
  <EditDialog
    :model-value="true"
    :title="t(chat ? '编辑广场消息' : reply ? '编辑回复' : '编辑主题')"
    :width="markdown ? 'min(1040px, 94vw)' : 'min(640px, 94vw)'"
    :reading="reading"
    :saving="saving"
    @update:model-value="emit('close')"
    @submit="save"
  >
    <ElForm label-width="auto" @submit.prevent>
      <ElFormItem v-if="article" :label="t('标题')" required>
        <ElInput v-model.trim="title" maxlength="200" show-word-limit />
      </ElFormItem>
      <ElFormItem v-else-if="resource === 'topics'" :label="t('标记地点')">
        <ElInput v-model.trim="place" maxlength="80" clearable />
      </ElFormItem>
      <ElFormItem :label="t('内容')">
        <MarkdownEditor
          v-if="markdown && !reading"
          v-model="content"
          height="min(420px, 46vh)"
          :options="options"
        />
        <ElInput
          v-else
          v-model="content"
          type="textarea"
          :rows="6"
          :disabled="reading"
          :maxlength="chat ? 1000 : 512"
          show-word-limit
        />
      </ElFormItem>
      <ElFormItem v-if="!article && !chat" :label="t('图片')">
        <div class="flex flex-wrap items-center gap-2">
          <div v-for="(id, index) in ids" :key="id" class="relative">
            <ElImage
              :src="urls[id]"
              :preview-src-list="[urls[id]]"
              preview-teleported
              fit="cover"
              style="width: 72px; height: 72px; border-radius: 6px"
            />
            <button
              type="button"
              class="absolute top-0 right-0 bg-black/60 text-white rounded-full size-5"
              :aria-label="t('移除')"
              @click="ids.splice(index, 1)"
            >
              <SvgIcon icon="ri:close-line" />
            </button>
          </div>
          <ElButton
            v-if="
              limit > 0 &&
              hasAuth('admin.attachments.download') &&
              hasAuth('admin.attachments.index')
            "
            @click="picking = true"
          >
            <template #icon><SvgIcon icon="ri:image-add-line" /></template>{{ t('图片库') }}
          </ElButton>
        </div>
      </ElFormItem>
      <ImagePicker v-if="picking" v-model="picking" :limit="limit" @confirm="add" />
    </ElForm>
  </EditDialog>
</template>

<script setup lang="ts">
  import { computed, getCurrentInstance, onMounted, reactive, ref } from 'vue'
  import { ElButton, ElForm, ElFormItem, ElImage, ElInput, ElMessage } from 'element-plus'
  import {
    EditDialog,
    ImagePicker,
    MarkdownEditor,
    SvgIcon,
    request,
    useAuth
  } from '@dawnim/laravel-admin'
  import type { ModerationItem } from './ContentPreview.vue'
  import { useImages } from './images'

  const { resource, item } = defineProps<{
    resource: 'topics' | 'replies' | 'messages'
    item: ModerationItem
  }>()
  const emit = defineEmits<{ close: []; saved: [] }>()
  const { $t: t } = getCurrentInstance()!.appContext.config.globalProperties
  const { hasAuth } = useAuth()
  const base = '/bbs/' + resource + '/' + item.id
  const { options, loadImage } = useImages(base)
  const chat = resource === 'messages'
  const reply = resource === 'replies'
  const article = resource === 'topics' && !!item.title
  const markdown = article || reply
  const reading = ref(article)
  const saving = ref(false)
  const title = ref(item.title || '')
  const place = ref(item.place || '')
  const content = ref(item.content || item.text || '')
  const inline = computed(
    () =>
      new Set(Array.from(options.render(content.value).matchAll(/data-ref="(\d+)"/g), (m) => +m[1]))
  )
  const ids = ref((item.image_ids || []).filter((id) => !reply || !inline.value.has(id)))
  const limit = computed(() => 9 - ids.value.length - (reply ? inline.value.size : 0))
  const picking = ref(false)
  const urls = reactive<Record<number, string>>({})
  onMounted(async () => {
    if (article) {
      try {
        const post = await request<ModerationItem>(base)
        title.value = post.title!
        content.value = post.content || ''
        reading.value = false
      } catch {
        emit('close')
      }
    } else {
      for (const id of ids.value) thumbnail(id)
    }
  })
  function thumbnail(id: number, upload = false) {
    loadImage(id, false, upload).then(
      (url) => (urls[id] = url),
      () => {}
    )
  }
  function add(images: { id: string | number }[]) {
    for (const image of images) {
      const id = Number(image.id)
      if (ids.value.includes(id)) continue
      ids.value.push(id)
      thumbnail(id, true)
    }
  }
  async function save() {
    const data = chat
      ? { content: content.value }
      : article
        ? { title: title.value, content: content.value }
        : reply
          ? { content: content.value, image_ids: ids.value }
          : { text: content.value, place: place.value, image_ids: ids.value }
    saving.value = true
    try {
      await request(base, { method: 'PATCH', data })
      ElMessage.success(t('操作成功'))
      emit('saved')
      emit('close')
    } finally {
      saving.value = false
    }
  }
</script>
