<script setup lang="ts">
  import { attachmentPath } from '../../../resources/js/api/community'
  import Taro from '@tarojs/taro'
  import { computed, ref, watch } from 'vue'
  import type { Attachment, Profile } from '../../../resources/js/types'
  import { api, download, site, t } from '../forum'
  import Glyph from './Icon.vue'
  import EditorInput from './EditorInput.vue'
  import Avatar from './Avatar.vue'
  import Gallery from './Gallery.vue'

  const props = defineProps<{
    article?: boolean
    reply?: 'keyboard' | 'emoji'
    base?: string
    existing?: number[]
    galleryIds?: Record<number, number>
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
  const moment = computed(() => !props.article && !props.reply)
  const selection = computed(() =>
    moment.value ? ids.value.map((id) => props.galleryIds?.[id] ?? id) : undefined
  )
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
  // 编辑时保留已发布的引用，图库使用同一图片的个人附件 ID。
  function reference(id: number) {
    return props.existing?.find((old) => props.galleryIds?.[old] === id) ?? id
  }
  function add(files: (Attachment & { src?: string })[]) {
    if (props.article) {
      input.value?.insert(
        files.map((f) => '\n![' + t('图片') + '](attachment:' + f.id + ')\n').join('')
      )
    } else {
      for (const file of files) if (file.src) previews.value[reference(file.id)] = file.src
      ids.value = [...new Set([...ids.value, ...files.map((f) => reference(f.id))])]
    }
  }
  function removeFile(id: number) {
    if (props.article)
      content.value = content.value.replace(
        new RegExp(`!\\[[^\\]]*\\]\\(attachment:${id}\\)`, 'g'),
        ''
      )
    else ids.value = ids.value.filter((item) => item !== reference(id))
  }
  async function preview(id: number) {
    const current = props.existing?.includes(id)
      ? site + attachmentPath(props.base!, id)
      : await download('/api/attachments/' + id + '/download')
    const urls = ids.value
      .map((item) => (item === id ? current : previews.value[item]))
      .filter(Boolean)
    if (urls.includes(current)) Taro.previewImage({ current, urls })
  }

  const drag = ref<{ from: number; over: number; x: number; y: number }>()
  let cells: DOMRect[] = []
  const ordered = computed(() => {
    if (!drag.value) return ids.value
    const { from, over } = drag.value
    const result = [...ids.value]
    result.splice(over, 0, ...result.splice(from, 1))
    return result
  })
  function start(index: number, event: TouchEvent) {
    if (busy.value || ids.value.length < 2) return
    const { clientX, clientY } = event.touches[0]
    drag.value = { from: index, over: index, x: clientX, y: clientY }
    Taro.vibrateShort({ type: 'light' })
    Taro.createSelectorQuery()
      .selectAll('.draft-media .photo')
      .boundingClientRect()
      .exec(([boxes]) => {
        cells = boxes
      })
  }
  function move(event: TouchEvent) {
    if (!drag.value) return
    const { clientX: x, clientY: y } = event.touches[0]
    drag.value.x = x
    drag.value.y = y
    const index = cells.findIndex(
      (cell) => x >= cell.left && x <= cell.right && y >= cell.top && y <= cell.bottom
    )
    if (index !== -1) drag.value.over = index
  }
  function drop() {
    if (!drag.value) return
    ids.value = ordered.value
    drag.value = undefined
  }
</script>
<template>
  <view class="composer">
    <slot v-if="article" />
    <EditorInput
      ref="input"
      v-model="content"
      :reply="reply"
      :maxlength="!article && !reply ? 512 : -1"
      :placeholder="placeholder"
      :available="moderating ? undefined : available"
      :selection="selection"
      @select="add"
      @removed="removeFile"
      @uploading="busy = $event"
    >
      <template #media>
        <scroll-view v-if="!moment && ids.length" :scroll-x="true" class="selected-photos">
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
      <template v-if="moment" #photos>
        <scroll-view class="draft-media" :scroll-y="!drag">
          <Gallery :ids="ids">
            <view
              v-for="(id, index) in ordered"
              :key="index"
              class="photo"
              :class="{ holding: drag?.over === index }"
              @tap="preview(id)"
              @longpress="start(index, $event)"
              @touchmove="move"
              @touchend="drop"
              @touchcancel="drag = undefined"
            >
              <image :src="previews[id]" mode="aspectFill" />
              <view class="erase" :aria-label="t('移除')" @tap.stop="removeFile(id)">
                <Glyph name="close" color="white" :size="15" />
              </view>
            </view>
          </Gallery>
          <view v-if="!moderating" class="row between draft-controls">
            <button class="row brand" :disabled="busy" @tap="input?.toggle('images')">
              <Glyph v-if="ids.length < 9" name="plus" color="brand" :size="18" />
              {{ t(ids.length < 9 ? '添加图片' : '个人图库') }} {{ ids.length }}/9
            </button>
            <text v-if="ids.length > 1" class="small muted">{{ t('长按拖动调整顺序') }}</text>
          </view>
          <slot />
        </scroll-view>
        <image
          v-if="drag"
          :src="previews[ids[drag.from]]"
          class="drag-photo"
          mode="aspectFill"
          :style="{ left: drag.x + 'px', top: drag.y + 'px' }"
        />
      </template>
      <button
        class="brand"
        style="font-size: 20px"
        @tap="(input?.close(), (mention = true), search())"
      >
        @
      </button>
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
  .draft-media {
    flex: 1;
    height: 0;
    min-height: 0;
  }
  .draft-media .photos {
    margin: 6px 0;
  }
  .draft-media .erase {
    left: auto;
    right: 5px;
    width: 24px;
    height: 24px;
    background: rgba(7, 20, 23, 0.62);
  }
  .draft-media .erase .icon {
    position: static;
  }
  .draft-controls button {
    height: 42px;
    font-size: 14px;
  }
  .draft-media .holding {
    opacity: 0.3;
  }
  .drag-photo {
    pointer-events: none;
    position: fixed;
    z-index: 9;
    width: 96px;
    height: 96px;
    border-radius: 12px;
    transform: translate(-50%, -68%) rotate(-3deg);
    box-shadow: 0 5px 16px rgba(0, 0, 0, 0.25);
  }
</style>
