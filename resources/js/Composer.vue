<script setup lang="ts">
  import { onMounted, onBeforeUnmount, ref, reactive, computed } from 'vue'
  import {
    ImagePlus,
    Images,
    X,
    AtSign,
    Paperclip,
    Smile,
    Send,
    Eye,
    Pencil,
    File,
    Plus
  } from 'lucide-vue-next'
  import {
    createMarkdownEditor,
    renderMarkdown,
    enhanceMarkdown,
    createEmojiPicker,
    type MarkdownEditor,
    type EditorImage
  } from '@dawnim/laravel-admin/editor'
  import { isImage, imageAccept, type Attachment } from '@dawnim/laravel-admin/media'
  import { api, muteNotice, notice, openImages, upload, viewer, type Page, type Profile } from './forum'
  import Body from './Body.vue'

  type FileChip = { id: number; name: string; url: string; mime: string }
  export interface Draft {
    content: string
    ids: number[]
    request_id: string
  }
  const props = defineProps<{
    kind: 'moment' | 'article' | 'reply' | 'chat' | 'lobby'
    draftKey: string
    initial?: string
    images?: { id: number; url: string }[]
    placeholder?: string
    save: (draft: Draft) => Promise<void>
    disabled?: boolean
  }>()
  const full = computed(() => props.kind === 'article')
  const chat = computed(() => ['chat', 'lobby'].includes(props.kind))
  const limit = computed(() => ({ article: 0, moment: 512, reply: 0, chat: 2000, lobby: 1000 })[props.kind])
  const input = ref<HTMLElement>(),
    picker = ref<HTMLInputElement>(),
    emoji = ref<HTMLElement>(),
    library = ref<HTMLDialogElement>()
  const draft = 'bbs.draft.' + viewer.value!.id + '.' + props.draftKey
  const stored = JSON.parse(localStorage.getItem(draft) || 'null')
  const value = ref<string>(stored?.value ?? props.initial ?? '')
  const files = ref<FileChip[]>([])
  const cache = reactive(new Map<number, FileChip>())
  const busy = ref(false),
    sending = ref(false),
    preview = ref(false),
    keyword = ref(''),
    gallery = ref<FileChip[]>([])
  const count = computed(() => Array.from(value.value.trim()).length)
  const overflow = computed(() => limit.value > 0 && count.value > limit.value)
  const canSend = computed(
    () =>
      !(busy.value || sending.value || props.disabled || overflow.value || muteNotice.value) &&
      !!(value.value.trim() || files.value.length)
  )
  let editor: MarkdownEditor
  let emojis: ReturnType<typeof createEmojiPicker>
  let last = '',
    id = ''
  function persist() {
    const ids = files.value.map(({ id, mime, name }) => ({ id, mime, name }))
    if (!value.value && !ids.length) localStorage.removeItem(draft)
    else localStorage.setItem(draft, JSON.stringify({ value: value.value, ids }))
  }
  function attachmentURL(id: number) {
    return cache.get(id)?.url || ''
  }
  function link(name: string) {
    return '/u/@' + name
  }
  async function chip(file: Pick<Attachment, 'id' | 'name' | 'mime'>) {
    if (!cache.has(file.id)) {
      const url = isImage(file.mime) ? await api<string>('/api/attachments/' + file.id + '/download') : ''
      cache.set(file.id, { ...file, url })
    }
    return cache.get(file.id)!
  }
  async function list(keyword = '', page = 1) {
    const data = await api<Page<Attachment>>(
      '/api/attachments?images=true&per_page=12&page=' + page + '&keyword=' + encodeURIComponent(keyword)
    )
    return { items: await Promise.all(data.items.map(chip)), total: data.total }
  }
  const markup = (img: EditorImage) => '![图片](attachment:' + img.id + ')'
  function add(items: FileChip[]) {
    const merged = new Map(files.value.map((f) => [f.id, f]))
    items.forEach((f) => merged.set(f.id, f))
    files.value = Array.from(merged.values()).slice(0, 9)
    if (merged.size > 9) notice('最多添加 9 个附件')
    persist()
  }
  async function pick(input: FileList) {
    if (!input.length || busy.value) return
    const chosen = Array.from(input)
      .filter((f) => chat.value || isImage(f.type))
      .slice(0, 9 - files.value.length)
    if (!chosen.length) return notice('仅支持图片，最多 9 张')
    busy.value = true
    try {
      add(await Promise.all((await upload(chosen)).map(chip)))
    } finally {
      busy.value = false
    }
  }
  function selectFiles(e: Event) {
    const target = e.target as HTMLInputElement
    pick(target.files!)
    target.value = ''
  }
  async function openLibrary(page = 1) {
    if (!library.value?.open) library.value?.showModal()
    const result = await list(keyword.value, page)
    gallery.value = page === 1 ? result.items : gallery.value.concat(result.items)
    more.value = gallery.value.length < result.total
  }
  const more = ref(false)
  onMounted(async () => {
    for (const image of props.images || []) cache.set(image.id, { ...image, name: '图片', mime: 'image/jpeg' })
    const ids: Pick<Attachment, 'id' | 'name' | 'mime'>[] = stored?.ids || Array.from(cache.values())
    const restore = full.value
      ? Array.from(value.value.matchAll(/\(attachment:(\d+)\)/g), (m) => ({
          id: Number(m[1]),
          name: '图片',
          mime: 'image/jpeg'
        }))
      : ids
    if (restore.length) {
      const loaded = await Promise.all(restore.map((file) => chip(file).catch(() => null)))
      if (!full.value) files.value = loaded.filter((f) => !!f)
    }
    if (!input.value) return
    editor = createMarkdownEditor(input.value, {
      compact: !full.value,
      value: value.value,
      maxLength: limit.value,
      countCodePoints: true,
      placeholder: props.placeholder || '写下此刻的想法…',
      render: (text) => renderMarkdown(text, { attachmentURL, mentionURL: link }),
      enhance: enhanceMarkdown,
      onChange: (text) => {
        value.value = text
        persist()
      },
      onSaveDraft: () => {
        persist()
        notice('草稿已保存')
      },
      previewImage: (src) => openImages([src]),
      mentions:
        props.kind === 'chat'
          ? undefined
          : async (keyword) => {
              const { items } = await api<{ items: Profile[] }>('/users?keyword=' + encodeURIComponent(keyword))
              return items.map((u) => ({
                id: u.id,
                label: u.name + '  @' + u.username,
                value: u.username,
                avatar: u.avatar
              }))
            },
      mentionURL: link,
      pasteImages: full.value,
      imageUploader: !full.value
        ? undefined
        : {
            upload: async (files) => {
              busy.value = true
              try {
                return await Promise.all(files.map(async (f) => chip((await upload([f]))[0])))
              } finally {
                busy.value = false
              }
            },
            toMarkdown: markup
          },
      imageLibrary: !full.value ? undefined : { list, toMarkdown: markup }
    })
    if (emoji.value)
      emojis = createEmojiPicker(
        emoji.value,
        (e) => editor.insertText(e),
        () => 'zh'
      )
  })
  onBeforeUnmount(() => {
    editor?.destroy()
    emojis?.destroy()
    for (const file of cache.values()) if (file.url.startsWith('blob:')) URL.revokeObjectURL(file.url)
  })
  async function send() {
    if (!canSend.value) return
    const content = value.value.trim()
    if (props.kind === 'reply' && new TextEncoder().encode(content).length > 65535)
      return notice('回复最多 65535 字节')
    const ids = files.value.map((f) => f.id)
    const signature = JSON.stringify([content, ids])
    if (signature !== last) {
      id = crypto.randomUUID()
      last = signature
    }
    sending.value = true
    try {
      await props.save({ content, ids, request_id: id })
      localStorage.removeItem(draft)
      if ((chat.value || props.kind === 'reply') && input.value) {
        id = last = ''
        files.value = []
        editor.setValue('')
        editor.focus()
      }
    } finally {
      sending.value = false
    }
  }
  function enter(e: KeyboardEvent) {
    if (
      chat.value &&
      !e.defaultPrevented &&
      !e.shiftKey &&
      !e.isComposing &&
      matchMedia('(pointer:fine)').matches
    ) {
      e.preventDefault()
      send()
    }
  }
  function convert() {
    return [value.value.trim(), ...files.value.map(markup)].filter(Boolean).join('\n\n')
  }
  defineExpose({ convert, openLibrary, send, focus: () => editor?.focus() })
</script>
<template>
  <div
    class="composer"
    :class="{ full, chat, compact: !full }"
    @dragover.prevent
    @drop.prevent="!full && $event.dataTransfer && pick($event.dataTransfer.files)"
  >
    <div
      ref="input"
      v-show="!preview"
      @keydown.enter="enter"
      @paste="
        (e) => {
          if (!full && e.clipboardData?.files.length) {
            e.preventDefault()
            pick(e.clipboardData.files)
          }
        }
      "
    />
    <Body v-if="preview" class="preview" :text="value" :markdown="kind === 'reply'" />
    <div class="row added" v-if="files.length">
      <div v-for="(file, i) in files" :key="file.id" :title="file.name">
        <img v-if="file.url" :src="file.url" alt="待上传图片" @click="openImages([file.url])" />
        <span v-else>
          <File />
          {{ file.name }}
        </span>
        <button
          class="round"
          aria-label="移除"
          @click="
            () => {
              files.splice(i, 1)
              persist()
            }
          "
        >
          <X />
        </button>
      </div>
    </div>
    <div v-if="muteNotice" class="blocked" role="status">{{ muteNotice }}</div>
    <footer class="row">
      <template v-if="!full">
        <button ref="emoji" class="round" title="表情" @click="emojis.toggle()"><Smile /></button>
        <button class="round" title="上传图片" @click="picker?.click()"><ImagePlus /></button>
        <button class="round" title="个人图库" @click="openLibrary()"><Images /></button>
        <button v-if="chat" class="round" title="上传文件" @click="($refs.any as HTMLInputElement).click()">
          <Paperclip />
        </button>
        <button v-if="kind !== 'chat'" class="round" title="提到某人" @click="editor.insertText('@')">
          <AtSign />
        </button>
        <button v-if="!chat" class="round" :title="preview ? '编辑' : '预览'" @click="preview = !preview">
          <Pencil v-if="preview" />
          <Eye v-else />
        </button>
        <input ref="picker" hidden multiple type="file" :accept="imageAccept" @change="selectFiles" />
        <input v-if="chat" ref="any" hidden multiple type="file" @change="selectFiles" />
      </template>
      <span class="push" :class="{ danger: overflow }">
        {{
          busy ? '上传中…' : overflow ? '已超出 ' + (count - limit) + ' 字' : limit ? count + ' / ' + limit : ''
        }}
      </span>
      <button class="primary" :disabled="!canSend" @click="send">
        <Send />
        {{ chat ? '发送' : kind === 'reply' ? '提交回复' : '发布' }}
      </button>
    </footer>
    <dialog class="panel library" ref="library">
      <div class="row">
        <h3>个人图库</h3>
        <button class="round push" aria-label="关闭" @click="library?.close()"><X /></button>
      </div>
      <input v-model="keyword" type="search" placeholder="搜索图片，回车查询" @keyup.enter="openLibrary()" />
      <div class="library-grid">
        <button
          @click="
            () => {
              library?.close()
              picker?.click()
            }
          "
        >
          <Plus />
          上传
        </button>
        <button
          v-for="file in gallery"
          :key="file.id"
          :title="file.name"
          @click="
            () => {
              add([file])
              library?.close()
            }
          "
        >
          <img :src="file.url" :alt="file.name" />
        </button>
      </div>
      <button v-if="more" @click="openLibrary(1 + gallery.length / 12)">加载更多</button>
    </dialog>
  </div>
</template>
