<script setup lang="ts">
  import { attachmentPath } from '../../../resources/js/api/community'
  import { computed, ref, watch } from 'vue'
  import type { Attachment, Profile } from '../../../resources/js/types'
  import { api, download, site, t } from '../forum'
  import Glyph from './Icon.vue'
  import EditorInput from './EditorInput.vue'
  import Avatar from './Avatar.vue'

  const props = defineProps<{
    article?: boolean
    reply?: 'keyboard' | 'emoji'
    base?: string
    existing?: number[]
    moderating?: boolean
  }>()
  const content = defineModel<string>({ required: true })
  const ids = defineModel<number[]>('ids', { required: true })
  const busy = defineModel<boolean>('busy', { required: true })
  const input = ref<InstanceType<typeof EditorInput>>()
  const candidates = ref<Profile[]>([])
  const mention = ref(false)
  const names = ref('')
  const previews = ref<Record<number, string>>({})
  const available = computed(() => (props.article ? 9 : 9 - ids.value.length))
  const placeholder = computed(() =>
    t(
      props.reply
        ? '写下你的回复，支持 Markdown 和 @ 提及'
        : props.article
          ? '开始写作，支持 Markdown、插图和 @ 提及'
          : '分享当下的心情，也可以只发图片…'
    )
  )
  watch(
    ids,
    async (value) => {
      await Promise.all(
        value.map(async (id) => {
          if (previews.value[id]) return
          previews.value[id] = props.existing?.includes(id)
            ? site + attachmentPath(props.base!, id) + '?thumb=1'
            : await download('/api/attachments/' + id + '/download?thumb=1')
        })
      )
    },
    { immediate: true }
  )

  async function search() {
    candidates.value = (
      await api<{ items: Profile[] }>('/users?keyword=' + encodeURIComponent(names.value))
    ).items
  }
  function add(files: Attachment[]) {
    if (props.article) {
      input.value?.insert(
        files.map((f) => '\n![' + t('图片') + '](attachment:' + f.id + ')\n').join('')
      )
    } else {
      for (const file of files)
        if ('src' in file && typeof file.src === 'string') previews.value[file.id] = file.src
      ids.value = [...new Set([...ids.value, ...files.map((f) => f.id)])]
    }
  }
  function removeFile(id: number) {
    if (props.article)
      content.value = content.value.replace(
        new RegExp(`!\\[[^\\]]*\\]\\(attachment:${id}\\)`, 'g'),
        ''
      )
    else ids.value = ids.value.filter((item) => item !== id)
  }
</script>
<template>
  <view class="composer">
    <EditorInput
      ref="input"
      v-model="content"
      :reply="reply"
      :maxlength="!article && !reply ? 512 : -1"
      :placeholder="placeholder"
      :available="moderating ? undefined : available"
      @select="add"
      @removed="removeFile"
      @uploading="busy = $event"
    >
      <template #media>
        <scroll-view v-if="ids.length" :scroll-x="true" class="selected-photos">
          <view
            v-for="id in ids"
            :key="id"
            class="selected-photo"
            @tap="ids = ids.filter((item) => item !== id)"
          >
            <image :src="previews[id]" mode="aspectFill" />
            <view class="erase"><Glyph name="close" color="white" :size="13" /></view>
          </view>
        </scroll-view>
      </template>
      <button
        class="brand"
        style="font-size: 20px"
        @tap="(input?.close(), (mention = true), search())"
        >@</button
      >
      <text v-if="busy" class="small muted push">{{ t('上传中…') }}</text>
      <text v-else-if="!reply && !article" class="small muted push">
        {{ Array.from(content).length }} / 512
      </text>
    </EditorInput>
    <view v-if="mention" class="overlay" @tap.self="mention = false">
      <view class="sheet">
        <view class="row">
          <input
            class="field grow"
            v-model.trim="names"
            confirm-type="search"
            :placeholder="t('提到某人')"
            @confirm="search"
          />
          <button class="round" @tap="mention = false"><Glyph name="close" :size="16" /></button>
        </view>
        <scroll-view :scroll-y="true" style="max-height: 30vh">
          <view
            v-for="u in candidates"
            :key="u.unique_id"
            class="row item"
            @tap="(input?.insert('@' + u.username + ' '), (mention = false))"
          >
            <Avatar :user="u" :size="28" />
            {{ u.name }}
            <text class="muted small">@{{ u.username }}</text>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>
<style>
  .composer {
    min-height: 0;
    display: flex;
    flex-direction: column;
    flex: 1;
  }
  .selected-photos {
    white-space: nowrap;
    padding-top: 6px;
    flex: none;
  }
  .selected-photo {
    display: inline-block;
    margin-right: 10px;
    position: relative;
  }
  .selected-photo image {
    width: 54px;
    height: 54px;
    border-radius: 9px;
  }
</style>
