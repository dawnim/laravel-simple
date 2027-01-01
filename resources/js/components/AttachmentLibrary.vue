<script setup lang="ts">
  import { computed, onBeforeUnmount, ref, watch } from 'vue'
  import { ChevronRight, FileText, Plus, Search, Trash2, X } from 'lucide-vue-next'
  import { fileSize } from '@dawnim/laravel-admin/media'
  import { createPickerPanel } from '@dawnim/laravel-admin/editor'
  import type { FileChip, useAttachments } from '../composables/attachments'
  import { confirmAction } from '../forum'
  import { editorLocale, t } from '../i18n'

  const props = defineProps<{
    attachments: ReturnType<typeof useAttachments>
    chat?: boolean
    selection?: number[]
    uploading?: boolean
  }>()
  const ranks = computed(() => new Map(props.selection?.map((id, i) => [id, i + 1])))
  const emit = defineEmits<{
    select: [file: FileChip]
    upload: [files: boolean]
    removed: [id: number]
  }>()
  const files = ref(false)
  const managing = ref(false)
  const title = computed(() => t(files.value ? '我的附件' : '个人图库'))
  const dialog = ref<HTMLDialogElement>()
  const quick = ref<HTMLElement>()
  const picker = ref<HTMLElement>()
  const expanded = ref(false)
  let panel: ReturnType<typeof createPickerPanel> | undefined
  const search = ref<HTMLInputElement>()
  const gallery = ref<FileChip[]>([])
  const more = ref(false)
  const loading = ref(false)
  let keyword = ''
  let page = 1
  let request = 0
  let timer = 0
  onBeforeUnmount(() => {
    clearTimeout(timer)
    panel?.close()
  })

  function scheduleSearch() {
    clearTimeout(timer)
    timer = window.setTimeout(load, 220)
  }

  async function load(next = 1) {
    clearTimeout(timer)
    const current = ++request
    if (next === 1) {
      if (keyword !== search.value!.value) gallery.value = []
      keyword = search.value!.value
      more.value = false
    }
    loading.value = true
    try {
      const result = await props.attachments.list(keyword, next, !files.value)
      if (current !== request) return
      page = next
      if (page === 1) gallery.value = result.items
      else gallery.value.push(...result.items)
      more.value = gallery.value.length < result.total
    } finally {
      if (current === request) loading.value = false
    }
  }
  function choose(file?: FileChip) {
    if (props.selection) {
      if (file && ranks.value.has(file.id)) return emit('removed', file.id)
    } else if (expanded.value) dialog.value?.close()
    else if (!file) panel?.close()
    if (file) emit('select', file)
    else emit('upload', files.value)
  }
  async function remove(id: number) {
    if (!(await confirmAction(t(files.value ? '删除这个附件？' : '删除这张图片？')))) return
    await props.attachments.remove(id)
    gallery.value = gallery.value.filter((file) => file.id !== id)
    emit('removed', id)
    await load()
    if (!gallery.value.length) managing.value = false
  }
  function open() {
    panel?.close()
    expanded.value = true
    managing.value = false
    search.value!.value = ''
    dialog.value!.showModal()
    return load()
  }
  watch(
    () => props.uploading,
    (busy) => {
      if (!busy && dialog.value?.open) {
        search.value!.value = ''
        load()
      }
    }
  )
  function toggle(trigger: HTMLElement, allFiles: boolean, keyboard?: () => void) {
    const el = quick.value!
    if (!panel || files.value !== allFiles) {
      // 图片和附件共用一个面板，切换按钮时保留键盘占位，避免聊天记录跳动。
      if (!el.hidden) el.classList.add('returning')
      panel?.close()
      if (files.value !== allFiles) gallery.value = []
      files.value = allFiles
      panel = createPickerPanel(
        trigger,
        el,
        () => editorLocale.value,
        keyboard ? { keyboard } : props.chat ? 'top' : 'auto'
      )
    }
    panel.toggle()
    if (el.hidden) return
    el.classList.remove('returning')
    expanded.value = managing.value = false
    search.value!.value = ''
    return load()
  }
  defineExpose({ open, toggle, close: () => panel?.close() })
</script>
<template>
  <div ref="quick" class="library-panel" hidden @mousedown.prevent @click.stop>
    <div class="row">
      <small>{{ t(chat ? '选择后立即发送' : '最近图片') }}</small>
      <button class="push" @click="open()">{{ title }} <ChevronRight :size="15" /></button>
      <button data-emoji-close :aria-label="t('关闭')" @click="panel?.close()">
        <X :size="18" />
      </button>
    </div>
  </div>
  <dialog ref="dialog" class="library" :aria-label="title" @click.self="dialog?.close()">
    <div ref="picker" class="picker">
      <div class="row heading">
        <div>
          <h3>{{ title }}</h3>
          <small v-if="chat && !managing">{{ t('选择后立即发送') }}</small>
        </div>
        <template v-if="selection">
          <span class="count" role="status">{{
            uploading ? t('上传中…') : t('已选 {n}/9', { n: selection.length })
          }}</span>
          <button class="primary done" autofocus @click="dialog?.close()">{{ t('完成') }}</button>
        </template>
        <button
          v-else-if="gallery.length || managing"
          class="manage"
          :aria-pressed="managing"
          @click="managing = !managing"
        >
          {{ t(managing ? '完成' : '管理') }}
        </button>
        <button
          v-if="!selection"
          class="round"
          autofocus
          :aria-label="t('关闭')"
          @click="dialog?.close()"
        >
          <X />
        </button>
      </div>
      <div class="find">
        <Search :size="17" />
        <input
          ref="search"
          type="search"
          :placeholder="t('搜索文件名')"
          @keyup.enter="load()"
          @input="scheduleSearch"
        />
      </div>
    </div>
  </dialog>
  <Teleport v-if="quick && picker" :to="expanded ? picker : quick">
    <div
      :key="files ? 'files' : 'images'"
      class="library-grid"
      :class="{ files }"
      :aria-busy="loading"
    >
      <button
        v-if="!managing"
        class="local"
        :disabled="uploading || ranks.size >= 9"
        @click="choose()"
      >
        <Plus :size="24" />
        {{ t(files ? '本机文件' : '本机图片') }}
      </button>
      <template v-if="loading && !gallery.length">
        <i v-for="n in 3" :key="n" />
      </template>
      <div v-for="file in gallery" :key="file.id" class="library-item">
        <button
          :title="file.name"
          :aria-label="managing ? t('删除') + ' ' + file.name : file.name"
          :aria-pressed="selection ? ranks.has(file.id) : undefined"
          :disabled="uploading || (ranks.size >= 9 && !ranks.has(file.id))"
          @click="managing ? remove(file.id) : choose(file)"
        >
          <img v-if="file.url" :src="file.url" :alt="file.name" />
          <FileText v-else class="document" />
          <span v-if="files">
            {{ file.name }}
            <small v-if="file.size != null">{{ fileSize(file.size) }}</small>
          </span>
          <Trash2 v-if="managing" class="trash" :size="17" />
          <ChevronRight v-else-if="files" class="arrow" :size="16" />
          <span v-else-if="selection" class="rank">{{ ranks.get(file.id) }}</span>
        </button>
      </div>
      <button v-if="expanded && more" class="more" :disabled="loading" @click="load(page + 1)">
        {{ loading ? t('正在加载…') : t('加载更多') }}
      </button>
      <small v-else-if="!loading && !gallery.length && keyword" class="more">{{
        t('没有找到匹配的文件')
      }}</small>
    </div>
  </Teleport>
</template>
<style scoped>
  .library-panel.editor-picker {
    height: 301px;
  }
  .library-panel > .row {
    padding: 0 4px 6px;
    gap: 18px;
  }
  .library-panel .row button {
    display: flex;
    align-items: center;
    min-height: 30px;
    color: var(--muted);
  }
  .library-panel .row .push {
    font-size: 13px;
    color: var(--accent);
  }
  .library-panel .library-grid {
    grid-auto-rows: max-content;
    align-content: start;
    max-height: none;
  }
  .library-panel .library-grid:not(.files) {
    grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
    gap: 5px;
  }
  .library-panel .files button {
    min-height: 50px;
    padding-block: 7px;
    font-size: 14px;
  }
  .library {
    position: fixed;
    inset: 0;
    margin: auto;
    padding: 0;
    width: min(540px, 92vw);
    border: 0;
    border-radius: 20px;
    color: var(--ink);
    background: var(--panel);
    box-shadow: 0 20px 70px #081f2a24;
  }
  .picker {
    padding: 22px;
  }
  .heading {
    gap: 10px;
    margin-bottom: 16px;
  }
  .heading div {
    order: -1;
  }
  .heading::before {
    content: '';
    flex: 0 1 92px;
    margin-left: auto;
    height: 42px;
    background: var(--bay) right center / contain no-repeat;
    mask-image: linear-gradient(90deg, transparent, black 40% 88%, transparent);
  }
  .heading .count {
    color: var(--secondary);
    white-space: nowrap;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
  }
  .heading .done {
    min-height: 34px;
    padding: 5px 14px;
    border-radius: 18px;
  }
  h3 {
    font-size: 19px;
    line-height: 1.4;
    white-space: nowrap;
  }
  small {
    display: block;
    margin-top: 3px;
    color: var(--muted);
    font-size: 12px;
  }
  .manage,
  .local,
  .more {
    color: var(--accent);
    font-weight: 550;
  }
  .manage {
    min-height: 36px;
  }
  .round {
    background: var(--bg);
    width: 32px;
    height: 32px;
  }
  .find {
    position: relative;
    margin-bottom: 16px;
  }
  .find svg {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    left: 13px;
    color: var(--muted);
  }
  .find input[type='search'] {
    background: var(--bg);
    border-color: transparent;
    height: 42px;
    padding-left: 38px;
  }
  .find input:focus {
    border-color: var(--accent);
  }
  .library-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
    max-height: min(52dvh, 470px);
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-width: thin;
  }
  .library-item {
    position: relative;
    min-width: 0;
  }
  .rank {
    position: absolute;
    top: 6px;
    right: 6px;
    width: 22px;
    height: 22px;
    border: 1.5px solid white;
    border-radius: 50%;
    background: #10222840;
    color: white;
    font-size: 13px;
    line-height: 19px;
    font-weight: 600;
  }
  [aria-pressed='true'] .rank {
    background: var(--fill);
  }
  .library-item [aria-pressed='true']::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: 12px;
    box-shadow: inset 0 0 0 3px var(--accent);
  }
  .local,
  .library-item button,
  i {
    display: flex;
    width: 100%;
    min-width: 0;
    aspect-ratio: 1;
    border-radius: 12px;
    background: var(--bg);
    overflow: hidden;
  }
  .local {
    flex-direction: column;
    background: var(--wash);
    font-size: 13px;
  }
  .local:hover,
  .library-item button:hover {
    background: var(--tint);
  }
  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .trash {
    color: var(--danger);
  }
  .library-grid:not(.files) .trash {
    position: absolute;
    right: 6px;
    top: 6px;
    padding: 6px;
    border-radius: 50%;
    width: 29px;
    height: 29px;
    background: var(--panel);
  }
  .files {
    grid-template-columns: minmax(0, 1fr);
    gap: 0;
  }
  .files .local,
  .files .library-item button,
  .files i {
    aspect-ratio: auto;
    flex-direction: row;
    gap: 12px;
    padding: 11px 10px;
    justify-content: flex-start;
    text-align: left;
    min-height: 58px;
  }
  .files .local {
    padding-left: 18px;
    gap: 20px;
    margin-bottom: 5px;
    font-size: 14px;
  }
  .files .library-item button:not(:hover) {
    background: transparent;
  }
  .files img,
  .document {
    width: 40px;
    height: 40px;
    flex: none;
    border-radius: 9px;
  }
  .document {
    padding: 9px;
    color: var(--accent);
    background: var(--wash);
  }
  .files span {
    flex: 1;
    white-space: nowrap;
    text-overflow: ellipsis;
    overflow: hidden;
  }
  .files .arrow {
    color: var(--muted);
  }
  .more {
    grid-column: 1 / -1;
    padding: 12px 0;
    text-align: center;
  }
  @media (max-width: 600px) {
    .library {
      width: 100%;
      max-width: 100%;
      max-height: 94dvh;
      margin-bottom: 0;
      border-radius: 22px 22px 0 0;
    }
    .picker {
      padding: 10px 16px max(16px, env(safe-area-inset-bottom));
    }
    .picker::before {
      content: '';
      display: block;
      margin: 0 auto 12px;
      width: 34px;
      height: 4px;
      border-radius: 4px;
      background: var(--line);
    }
    .library-grid:not(.files) {
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 6px;
    }
  }
</style>
