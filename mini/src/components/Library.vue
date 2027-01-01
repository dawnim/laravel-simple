<script setup lang="ts">
  import { computed, ref, watch } from 'vue'
  import Taro from '@tarojs/taro'
  import type { Attachment, Page } from '../../../resources/js/types'
  import { api, bbs, download, photos, site, t, token, upload } from '../forum'
  import Glyph from './Icon.vue'

  const props = defineProps<{
    instant?: boolean
    panel?: '' | 'images' | 'files'
    available?: number
    disabled?: boolean
    selection?: number[]
  }>()
  const emit = defineEmits<{
    select: [files: Attachment[]]
    uploading: [busy: boolean]
    removed: [id: number]
  }>()
  const limit = ref(0)
  const compact = computed(() => (limit.value ? '' : props.panel))
  const count = computed(() => limit.value || props.available || 0)
  const attachments = ref(false)
  const query = ref('')
  const editing = ref(false)
  const link = computed(
    () => !editing.value && !attachments.value && /^(https?:\/\/|\/media\/)/i.test(query.value)
  )
  const files = ref<(Attachment & { src: string })[]>([])
  const selected = ref<Attachment[]>([])
  const order = computed(() => props.selection ?? selected.value.map((file) => file.id))
  const busy = ref(false)
  const uploading = ref(false)
  const more = ref(false)
  let page = 0
  let current = 0
  let keyword = ''

  async function load(next = 1) {
    const task = ++current
    if (next === 1) keyword = query.value
    busy.value = true
    try {
      const result = await api<Page<Attachment>>(
        '/api/attachments?per_page=12&page=' +
          next +
          (attachments.value ? '' : '&images=true') +
          '&keyword=' +
          encodeURIComponent(keyword)
      )
      if (task !== current) return
      const thumbs = new Map(files.value.map((f) => [f.id, f.src]))
      const list = await Promise.all(
        result.items.map(async (f) => ({
          ...f,
          src: f.mime.startsWith('image/')
            ? thumbs.get(f.id) || (await download('/api/attachments/' + f.id + '/download?thumb=1'))
            : ''
        }))
      )
      if (task !== current) return
      files.value = next === 1 ? list : files.value.concat(list)
      more.value = files.value.length < result.total
      page = next
    } finally {
      if (task === current) busy.value = false
    }
  }
  function open(size: number) {
    const all = props.panel === 'files'
    const reuse = all === attachments.value && !keyword && files.value.length > 0
    attachments.value = all
    editing.value = false
    selected.value = []
    query.value = ''
    limit.value = size
    if (reuse) return
    files.value = []
    if (!uploading.value) load()
  }
  watch(compact, (visible) => {
    if (visible) open(0)
  })
  defineExpose({ open })
  function accept(items: Attachment[]) {
    if (!count.value || props.disabled) return
    emit('select', Array.from(new Map(items.map((item) => [item.id, item])).values()))
    limit.value = 0
  }
  function toggle(file: Attachment) {
    if (uploading.value || props.disabled) return
    if (editing.value) return remove(file)
    if (compact.value || props.instant || limit.value === 1) return accept([file])
    const index = order.value.indexOf(file.id)
    if (props.selection) {
      if (index >= 0) emit('removed', file.id)
      else if (order.value.length < limit.value) emit('select', [file])
      return
    }
    if (index >= 0) selected.value.splice(index, 1)
    else if (selected.value.length < limit.value) selected.value.push(file)
  }
  async function remove({ id, name }: Attachment) {
    const { confirm } = await Taro.showModal({
      title: t(attachments.value ? '删除' : '删除这张图片？'),
      content: name
    })
    if (!confirm) return
    await api('/api/attachments/' + id, 'DELETE')
    emit('removed', id)
    selected.value = selected.value.filter((f) => f.id !== id)
    await load()
  }
  async function add(local = false) {
    if (busy.value || uploading.value || props.disabled) return
    if (!local && !link.value) return load()
    if (order.value.length >= count.value) return
    const task = ++current
    uploading.value = true
    emit('uploading', true)
    try {
      const chosen: Attachment[] = []
      if (!local) chosen.push(await bbs.importImage(query.value, site))
      else if (attachments.value) {
        const session = token.value
        const result = await Taro.chooseMessageFile({ count: count.value, type: 'all' })
        for (const file of result.tempFiles)
          chosen.push(await upload(file.path, file.name, session))
      } else chosen.push(...(await photos(count.value - order.value.length)))
      if (task !== current) return
      if (!props.selection) {
        files.value = []
        return accept(selected.value.concat(chosen))
      }
      query.value = ''
      await load()
      emit(
        'select',
        chosen.map((f) => files.value.find((item) => item.id === f.id) ?? f)
      )
    } finally {
      uploading.value = false
      emit('uploading', false)
      if (compact.value && !files.value.length) load()
    }
  }
</script>
<template>
  <view
    v-if="compact || limit"
    :class="compact ? 'photo-panel' : 'overlay'"
    @tap.self="!uploading && (limit = 0)"
  >
    <view class="library-sheet" :class="{ sheet: !compact }">
      <view v-if="compact" class="row between small muted photo-caption">
        <text>
          {{ t(!count ? '仅支持图片，最多 9 张' : instant ? '选择后立即发送' : '添加图片') }}
        </text>
        <button id="library" class="row brand" :disabled="!count || uploading" @tap="open(count)">
          <Glyph :name="attachments ? 'paperclip' : 'folder'" color="brand" :size="16" />
          {{ t(attachments ? '我的附件' : '个人图库') }}
          <Glyph name="right" color="brand" :size="14" />
        </button>
      </view>
      <view v-else class="row between">
        <view class="grow">
          <view class="title">{{ t(attachments ? '我的附件' : '个人图库') }}</view>
          <view v-if="instant && !editing" class="small muted">{{ t('选择后立即发送') }}</view>
        </view>
        <template v-if="selection">
          <text class="small muted">{{ t('已选 {n}/9', { n: order.length }) }}</text>
          <button class="primary" :disabled="uploading" @tap="limit = 0">{{ t('完成') }}</button>
        </template>
        <button
          v-else-if="files.length || editing"
          class="manage"
          :class="editing ? 'brand' : 'muted'"
          @tap="editing = !editing"
        >
          {{ t(editing ? '完成' : '管理') }}
        </button>
        <button
          v-if="!selection"
          class="round"
          :disabled="uploading"
          :aria-label="t('关闭')"
          @tap="limit = 0"
        >
          <Glyph name="close" :size="18" />
        </button>
      </view>
      <view v-if="!compact" class="row field search-bar">
        <Glyph :name="link ? 'link' : 'search'" :size="17" />
        <input
          v-model.trim="query"
          id="library-search"
          class="grow"
          :maxlength="-1"
          :placeholder="t(attachments || editing ? '搜索文件名' : '搜索图片或粘贴图片地址')"
          confirm-type="search"
          @confirm="add()"
        />
        <text v-if="query" class="brand small" @tap="add()">
          {{ t(link ? '添加图片' : '搜索') }}
        </text>
      </view>
      <scroll-view
        :key="attachments ? 'files' : 'images'"
        :scroll-y="true"
        :style="{ height: compact ? 'calc(100% - 36px)' : '48vh' }"
        @scrolltolower="more && !busy && !uploading && load(page + 1)"
      >
        <view v-if="attachments" class="library-files">
          <button
            v-if="!editing"
            id="library-local"
            class="row asset brand"
            :disabled="busy || uploading || disabled"
            @tap="add(true)"
          >
            <view class="file-icon tint"><Glyph name="plus" color="brand" :size="23" /></view>
            <text class="grow">{{ t('本机文件') }}</text>
            <Glyph name="right" :size="18" />
          </button>
          <view v-for="file in files" :key="file.id" class="row asset" @tap="toggle(file)">
            <image v-if="file.src" class="file-icon" mode="aspectFill" :src="file.src" />
            <view v-else class="file-icon"><Glyph name="paperclip" :size="19" /></view>
            <view class="grow">
              <view class="ellipsis">{{ file.name }}</view>
              <view class="small muted">
                {{
                  file.size < 1024
                    ? file.size + ' B'
                    : file.size < 1048576
                      ? (file.size / 1024).toFixed(1) + ' KB'
                      : (file.size / 1048576).toFixed(1) + ' MB'
                }}
              </view>
            </view>
            <Glyph v-if="editing" name="remove" color="#d45a56" :size="18" />
            <Glyph v-else name="right" :size="18" />
          </view>
        </view>
        <view v-else class="library">
          <button
            v-if="!editing"
            id="library-local"
            class="local tint brand"
            :disabled="busy || uploading || disabled || order.length >= count"
            @tap="add(true)"
          >
            <Glyph name="plus" color="brand" :size="26" />
            <text class="small">{{ t('本机图片') }}</text>
          </button>
          <view
            v-for="file in files"
            :key="file.id"
            class="asset photo"
            :class="{ dim: selection && order.length >= count && !order.includes(file.id) }"
            @tap="toggle(file)"
          >
            <image class="thumb" mode="aspectFill" :src="file.src" />
            <view v-if="editing" class="erase">
              <Glyph name="remove" color="white" :size="14" />
            </view>
            <view
              v-else-if="!instant && limit > 1"
              class="pick"
              :class="{ picked: order.includes(file.id) }"
            >
              <text v-if="selection && order.includes(file.id)">{{
                order.indexOf(file.id) + 1
              }}</text>
              <Glyph v-else-if="order.includes(file.id)" name="check" color="white" :size="13" />
            </view>
          </view>
        </view>
        <view v-if="busy || uploading" class="more">{{
          t(uploading ? '上传中…' : '正在加载…')
        }}</view>
        <view v-else-if="!files.length && (editing || query)" class="empty">
          {{ t('这里还没有内容') }}
        </view>
      </scroll-view>
      <view
        v-if="!selection && !instant && !editing && limit > 1"
        class="row"
        style="margin-top: 12px"
      >
        <button
          class="primary grow"
          :disabled="!selected.length || uploading"
          @tap="accept(selected)"
        >
          {{ t('添加图片') }} · {{ selected.length }}/{{ limit }}
        </button>
      </view>
    </view>
  </view>
</template>
<style>
  .photo-panel,
  .photo-panel .library-sheet {
    height: 100%;
  }
  .photo-caption {
    height: 36px;
    border-top: 1px solid var(--line);
  }
  .photo-panel .library {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 5px;
  }
  .photo-panel .library,
  .photo-panel .library-files {
    padding-bottom: calc(8px + var(--bottom));
  }
  .library-sheet .manage {
    padding: 8px;
    font-size: 14px;
  }
  .library-sheet .round {
    width: 32px;
    height: 32px;
  }
  .library-sheet .search-bar {
    margin: 14px 0;
    border-radius: 14px;
  }
  .library-sheet .search-bar input {
    font-size: 14px;
  }
  .library-sheet .tint {
    background: var(--wash);
    background: color-mix(in srgb, var(--brand) 10%, var(--surface));
  }
  .library {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }
  .library .photo,
  .library .local {
    position: relative;
    aspect-ratio: 1;
    border-radius: 13px;
    overflow: hidden;
  }
  .library .local {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 5px;
    width: 100%;
  }
  .library .dim {
    opacity: 0.5;
  }
  .library .thumb {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .library .photo .icon {
    position: static;
  }
  .library-files .asset {
    width: 100%;
    padding: 10px 0;
    gap: 12px;
    text-align: left;
    font-size: 14px;
  }
  .library-files .asset + .asset {
    border-top: 1px solid var(--line);
  }
  .library-files .file-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 42px;
    height: 42px;
    border-radius: 11px;
    flex-shrink: 0;
  }
  .library-files .file-icon:not(.tint) {
    background: var(--wash);
  }
  .pick,
  .erase {
    display: flex;
    align-items: center;
    justify-content: center;
    position: absolute;
    right: 6px;
    top: 6px;
    background: rgba(0, 0, 0, 0.32);
    border: 1px solid #fff;
    width: 20px;
    height: 20px;
    border-radius: 50%;
  }
  .pick.picked {
    background: var(--brand);
    color: white;
    font-size: 12px;
    font-weight: 600;
  }
  .erase {
    left: 6px;
    right: auto;
    border: 0;
  }
</style>
