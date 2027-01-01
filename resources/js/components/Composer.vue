<script setup lang="ts">
  import { device, site, mediaURL } from '../platform'
  import { onMounted, onBeforeUnmount, ref, computed, watch, nextTick } from 'vue'
  import {
    ImagePlus,
    Camera,
    Mic,
    Keyboard,
    Images,
    X,
    AtSign,
    Paperclip,
    Smile,
    Send,
    Eye,
    Pencil,
    File
  } from 'lucide-vue-next'
  import {
    createMarkdownEditor,
    renderMarkdown,
    enhanceMarkdown,
    createEmojiPicker,
    type MarkdownEditor,
    type EditorImage
  } from '@dawnim/laravel-admin/editor'
  import { isImage, imageAccept, imageAddress, type Attachment } from '@dawnim/laravel-admin/media'
  import { api, bbs, upload } from '../api/request'
  import { emojiOnly } from '../api/messages'
  import { keyboardHeights, mobile, muteNotice, notice, openImages } from '../forum'
  import { viewer } from '../session'
  import { avatarSeed, type Profile } from '../types'
  import { editorLocale as locale, t } from '../i18n'
  import Body from './Body.vue'
  import VoiceRecorder from './VoiceRecorder.vue'
  import AttachmentLibrary from './AttachmentLibrary.vue'
  import { useAttachments, type FileChip } from '../composables/attachments'

  export interface Draft {
    content: string
    ids: number[]
    separate?: boolean
  }
  const props = defineProps<{
    kind: 'moment' | 'article' | 'reply' | 'chat' | 'lobby'
    draftKey: string
    initial?: string
    images?: { id: number; url: string; inline?: boolean }[]
    placeholder?: string
    save: (draft: Draft) => Promise<void>
    disabled?: boolean
    moderating?: boolean
  }>()
  const emit = defineEmits<{ change: []; sent: [] }>()
  const full = computed(() => props.kind === 'article')
  const chat = computed(() => ['chat', 'lobby'].includes(props.kind))
  const touch = !!device.app || (mobile.value && matchMedia('(pointer: coarse)').matches)
  const reply = computed(() => props.kind === 'reply')
  const docked = computed(() => reply.value && mobile.value)
  const limit = computed(
    () => ({ article: 0, moment: 512, reply: 0, chat: 2000, lobby: 1000 })[props.kind]
  )
  const input = ref<HTMLElement>(),
    picker = ref<HTMLInputElement>(),
    filePicker = ref<HTMLInputElement>(),
    emoji = ref<HTMLElement>(),
    library = ref<InstanceType<typeof AttachmentLibrary>>()
  const draft = 'bbs.draft.u' + viewer.value!.unique_id + '.' + props.draftKey
  const stored = JSON.parse(localStorage.getItem(draft) || 'null')
  const value = ref<string>(stored?.value ?? props.initial ?? '')
  const files = ref<FileChip[]>([])
  const emojiSend = computed(
    () => chat.value && touch && !files.value.length && emojiOnly(value.value)
  )
  const attachments = useAttachments(full.value)
  const { cache, chip } = attachments
  const busy = ref(0),
    sending = ref(false),
    voice = ref(false),
    preview = ref(false)
  const count = computed(() => Array.from(value.value.trim()).length)
  const overflow = computed(() => limit.value > 0 && count.value > limit.value)
  const blocked = computed(() => !!(busy.value || sending.value || muteNotice.value))
  const canSend = computed(
    () =>
      !blocked.value &&
      !props.disabled &&
      !overflow.value &&
      !!(value.value.trim() || files.value.length)
  )
  let editor: MarkdownEditor
  let emojis: ReturnType<typeof createEmojiPicker>
  const viewport = window.visualViewport!
  let width = viewport.width
  const android = device.app?.platform === 'android'
  let height = android ? innerHeight : viewport.height
  // WebView 可能缩小整个窗口，也可能只缩小可视区。切换时只补键盘已让出的空间。
  function resizeKeyboard(event?: Event) {
    const root = input.value!.closest<HTMLElement>('.composer')!
    const visible = android ? innerHeight : viewport.height
    if (width !== viewport.width) {
      width = viewport.width
      height = visible
    }
    height = Math.max(height, visible)
    const covered = height - visible
    // 安卓返回键收起输入法时，文本框仍可能保留焦点。
    const open = covered > 100
    root.classList.toggle('ime-open', open)
    const active = open && root.querySelector('textarea:focus')
    if (active) keyboardHeights.set(width, covered)
    const keyboard = keyboardHeights.get(width)
    root.style.setProperty('--keyboard', keyboard ? keyboard + 'px' : '')
    root.style.setProperty('--screen', height + 'px')
    root.style.setProperty(
      '--overlay',
      open ? Math.max(0, innerHeight - visible - viewport.offsetTop) + 'px' : ''
    )
    if (active && !full.value && !chat.value && !docked.value && event?.type === 'resize') {
      const toolbar = root.querySelector('.compose-tools')!
      const overlap = active.getBoundingClientRect().bottom - toolbar.getBoundingClientRect().top
      if (overlap > 0) window.scrollBy(0, overlap + 8)
    }
  }
  function persist() {
    if (!input.value) return
    emit('change')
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
  async function previewFile(file: FileChip) {
    if (file.url.startsWith('blob:') && !file.original) {
      const url = await api<string>(`/api/attachments/${file.id}/download`)
      if (!input.value || !cache.has(file.id) || file.original) return URL.revokeObjectURL(url)
      file.original = url
    }
    openImages([file.original || file.url])
  }
  const markup = (img: EditorImage) => `![${t('图片')}](attachment:${img.id})`
  function add(items: FileChip[]) {
    if (full.value) {
      const pictures = items.filter((f) => !value.value.includes(`(attachment:${f.id})`))
      if (pictures.length)
        editor.insertText((text) => text + pictures.map(markup).join('\n'), false)
      return
    }
    const merged = new Map(files.value.map((f) => [f.id, f]))
    items.forEach((f) => merged.set(f.id, f))
    files.value = Array.from(merged.values()).slice(0, 9)
    if (merged.size > 9) notice(t('最多添加 9 个附件'))
    persist()
  }
  function togglePanel(trigger?: HTMLElement, allFiles = false) {
    voice.value = false
    const top = window.scrollY
    if (touch) preview.value = false
    const result = trigger
      ? library.value?.toggle(trigger, allFiles, touch ? editor.focus : undefined)
      : emojis?.toggle()
    // 编辑器会为行内工具栏滚动正文，吸底回复栏已在可视区内。
    if (docked.value) window.scrollTo({ top, behavior: 'instant' })
    return result
  }
  function dismiss() {
    input.value?.querySelector('textarea')?.blur()
    emojis?.close()
    library.value?.close()
    preview.value = false
  }
  async function choosePhoto(camera = false) {
    if (!device.app) return picker.value?.click()
    const limit = chat.value ? 9 : 9 - files.value.length
    if (!limit) return notice(t('最多添加 9 个附件'))
    await pick(await device.app.photos(limit, camera), chat.value)
  }
  async function pick(inputFiles: FileList | File[], immediate = false) {
    if (!inputFiles.length || blocked.value || props.moderating) return
    const chosen = [...inputFiles]
      .filter((f) => chat.value || isImage(f.type))
      .slice(0, immediate ? 9 : 9 - files.value.length)
    if (!chosen.length)
      return notice(chat.value ? t('最多添加 9 个附件') : t('仅支持图片，最多 9 张'))
    busy.value++
    try {
      const uploaded = await upload(chosen)
      if (!input.value) return
      if (immediate) return sendAttachments(uploaded)
      add(await Promise.all(uploaded.map(chip)))
    } finally {
      busy.value--
    }
  }
  function selectFiles(e: Event) {
    const target = e.target as HTMLInputElement
    const task = pick(target.files!, chat.value)
    target.value = ''
    return task
  }
  async function importPhoto(url: string) {
    busy.value++
    try {
      return await chip(await bbs.importImage(url, site))
    } finally {
      busy.value--
    }
  }
  async function paste(event: ClipboardEvent) {
    const data = event.clipboardData
    if (
      props.moderating ||
      !data ||
      event.defaultPrevented ||
      !(event.target instanceof HTMLTextAreaElement)
    )
      return
    const url = data.getData('text/plain').trim()
    if (!imageAddress(url, site)) return
    const target = event.target
    if (target.value.endsWith('](', target.selectionStart)) return
    event.preventDefault()
    if (sending.value) return notice(t('发送中…'))
    if (busy.value) return notice(t('正在添加图片，请稍后再粘贴'))
    if (!full.value && files.value.length >= 9) return notice(t('最多添加 9 个附件'))
    try {
      const image = await importPhoto(url)
      if (!input.value) return
      if (!full.value) add([image])
      else if (!value.value.includes(`(attachment:${image.id})`))
        editor.insertText((selected) => selected + markup(image))
    } catch {
      notice(t('无法添加图片，请检查链接'))
    }
  }
  function removeFile(id: number) {
    if (full.value) {
      if (value.value.includes(`(attachment:${id})`))
        editor.setValue(
          value.value.replace(new RegExp(`!\\[[^\\]]*\\]\\(attachment:${id}\\)`, 'g'), '')
        )
      return
    }
    files.value = files.value.filter((f) => f.id !== id)
    persist()
  }
  async function removeImage(image: EditorImage) {
    await attachments.remove(Number(image.id))
    removeFile(Number(image.id))
  }
  const language = computed(() => ({
    locale: locale.value,
    placeholder: props.placeholder || t('写下此刻的想法…')
  }))
  watch(language, (options) => editor?.setOptions(options))
  watch(locale, () => emojis?.localize())
  onMounted(async () => {
    for (const image of props.images || [])
      cache.set(image.id, { ...image, name: '', mime: 'image/jpeg' })
    const ids: Pick<Attachment, 'id' | 'name' | 'mime'>[] =
      stored?.ids || Array.from(cache.values()).filter((image) => !image.inline)
    const restore = full.value
      ? Array.from(
          new Set(Array.from(value.value.matchAll(/\(attachment:(\d+)\)/g), (m) => Number(m[1]))),
          (id) => ({ id, name: '', mime: 'image/jpeg' })
        )
      : ids
    if (restore.length) {
      busy.value++
      const loaded = await Promise.all(restore.map((file) => chip(file).catch(() => null)))
      if (!full.value) files.value = loaded.filter((f) => !!f)
      busy.value--
    }
    if (!input.value) return
    if (touch) {
      resizeKeyboard()
      viewport.addEventListener('resize', resizeKeyboard)
      viewport.addEventListener('scroll', resizeKeyboard)
    }
    editor = createMarkdownEditor(input.value, {
      compact: !full.value,
      emojiPlacement: touch ? 'keyboard' : 'top',
      value: value.value,
      maxLength: limit.value,
      countCodePoints: true,
      onSend: chat.value ? send : undefined,
      ...language.value,
      render: (text) => renderMarkdown(text, { attachmentURL, mentionURL: link }),
      enhance: enhanceMarkdown,
      onChange: (text) => {
        value.value = text
        persist()
      },
      onSaveDraft: () => {
        persist()
        notice(t('草稿已保存'))
      },
      previewImage: (src) => openImages([src]),
      mentions:
        props.kind === 'chat'
          ? undefined
          : async (keyword) => {
              const { items } = await api<{ items: Profile[] }>(
                '/users?keyword=' + encodeURIComponent(keyword)
              )
              return items.map((u) => ({
                id: avatarSeed(u),
                label: u.name + '  @' + u.username,
                value: u.username,
                avatar: u.avatar && mediaURL(u.avatar)
              }))
            },
      mentionURL: link,
      pasteImages: full.value && !props.moderating,
      onPasteFiles: !full.value && !props.moderating ? pick : undefined,
      imageUploader:
        !full.value || props.moderating
          ? undefined
          : {
              remote: importPhoto,
              upload: async (files) => {
                busy.value++
                try {
                  return await Promise.all(files.map(async (f) => chip((await upload([f]))[0])))
                } finally {
                  busy.value--
                }
              },
              toMarkdown: markup
            },
      imageLibrary:
        !full.value || props.moderating
          ? undefined
          : {
              open: touch ? togglePanel : undefined,
              list: attachments.list,
              remove: removeImage,
              toMarkdown: markup
            }
    })
    if (emoji.value)
      emojis = createEmojiPicker(
        emoji.value,
        (symbol) => {
          preview.value = false
          nextTick(() => editor.insertText(symbol, !touch))
        },
        () => locale.value,
        touch ? { keyboard: editor.focus } : chat.value ? 'top' : 'auto'
      )
  })
  onBeforeUnmount(() => {
    viewport.removeEventListener('resize', resizeKeyboard)
    viewport.removeEventListener('scroll', resizeKeyboard)
    editor?.destroy()
    emojis?.destroy()
  })
  function sendAttachments(items: { id: number }[]) {
    return send({
      content: '',
      ids: items.map((file) => file.id),
      separate: !!(value.value || files.value.length)
    })
  }
  async function send(message?: Draft) {
    if (message ? sending.value || props.disabled || muteNotice.value : !canSend.value) return
    const text = value.value
    const outgoing = message ?? { content: text.trim(), ids: files.value.map((f) => f.id) }
    const saved = localStorage.getItem(draft)
    if (reply.value && new TextEncoder().encode(outgoing.content).length > 65535)
      return notice(t('回复最多 65535 字节'))
    sending.value = true
    try {
      await props.save(outgoing)
      if (outgoing.separate) {
        if (touch && value.value === text) dismiss()
        return
      }
      if (localStorage.getItem(draft) === saved) localStorage.removeItem(draft)
      if ((chat.value || reply.value) && input.value) {
        // 等待响应时可能已经开始写下一条。
        files.value = files.value.filter((file) => !outgoing.ids.includes(file.id))
        if (value.value !== text) return persist()
        editor.setValue('')
        if (touch || docked.value) dismiss()
        else if (reply.value) {
          preview.value = false
          editor.focus()
        }
        emit('sent')
      }
    } catch (error) {
      notice((error as Error).message)
    } finally {
      sending.value = false
    }
  }
  function convert() {
    return [value.value.trim(), ...files.value.map(markup)].filter(Boolean).join('\n\n')
  }
  defineExpose({
    busy,
    canSend,
    sending,
    dismiss,
    summary: computed(() => value.value.trim() || (files.value.length ? t('[图片]') : '')),
    convert,
    openLibrary: () => library.value?.open(),
    send,
    focus: (withEmoji = false) => (withEmoji ? togglePanel() : editor?.focus())
  })
</script>
<template>
  <div
    class="composer"
    :class="{ full, chat, touch, docked, compact: !full }"
    :data-picker-anchor="!full && !chat ? '' : undefined"
    @dragover.prevent
    @drop.prevent="!full && $event.dataTransfer && pick($event.dataTransfer.files)"
  >
    <VoiceRecorder v-if="voice" :disabled="blocked" @send="pick([$event], true)" />
    <div v-show="!preview && !voice" class="composer-input" :class="{ 'emoji-only': emojiSend }">
      <div ref="input" @paste="paste" />
      <button
        v-if="emojiSend"
        class="primary emoji-send"
        :aria-label="t('发送')"
        :disabled="!canSend"
        @click="send()"
      >
        <Send :size="18" />
      </button>
    </div>
    <Body
      v-if="preview"
      class="preview"
      :text="value"
      :markdown="reply"
      :attachmentURL="attachmentURL"
    />
    <div class="row added" v-if="files.length">
      <div v-for="file in files" :key="file.id" :title="file.name || t('图片')">
        <img v-if="file.url" :src="file.url" :alt="t('待上传图片')" @click="previewFile(file)" />
        <span v-else>
          <File />
          {{ file.name }}
        </span>
        <button class="round" :aria-label="t('移除')" @click="removeFile(file.id)">
          <X />
        </button>
      </div>
    </div>
    <div v-if="muteNotice" class="blocked" role="status">{{ muteNotice }}</div>
    <div v-if="!full" class="row compose-tools" @mousedown.prevent>
      <button
        v-if="chat && device.app"
        class="round"
        :title="t(voice ? '切换到键盘' : '语音消息')"
        @click="
          () => {
            dismiss()
            voice = !voice
            if (!voice) nextTick(editor.focus)
          }
        "
      >
        <Keyboard v-if="voice" />
        <Mic v-else />
      </button>
      <button ref="emoji" class="round emoji-toggle" :title="t('表情')" @click="togglePanel()">
        <Smile />
      </button>
      <button
        v-if="!moderating && !chat && !touch"
        class="round"
        :title="t('上传图片')"
        @click="choosePhoto()"
      >
        <ImagePlus />
      </button>
      <button
        v-if="!moderating"
        class="round photo-toggle"
        :title="t('个人图库')"
        :disabled="blocked"
        @click="togglePanel($event.currentTarget as HTMLElement)"
      >
        <Images />
      </button>
      <button
        v-if="device.app && !moderating"
        class="round"
        :title="t('拍照')"
        :disabled="blocked"
        @click="choosePhoto(true)"
      >
        <Camera />
      </button>
      <button
        v-if="chat"
        class="round file-toggle"
        :title="t('我的附件')"
        :disabled="blocked"
        @click="togglePanel($event.currentTarget as HTMLElement, true)"
      >
        <Paperclip />
      </button>
      <button
        v-if="kind !== 'chat'"
        class="round"
        :title="t('提到某人')"
        @click="((voice = false), nextTick(() => editor?.insertText('@')))"
      >
        <AtSign />
      </button>
      <button
        v-if="!chat"
        class="round"
        :title="preview ? t('编辑') : t('预览')"
        @click="preview = !preview"
      >
        <Pencil v-if="preview" />
        <Eye v-else />
      </button>
      <input v-if="chat" ref="filePicker" hidden multiple type="file" @change="selectFiles" />
      <span v-if="limit && (!voice || busy)" class="push" :class="{ danger: overflow }">
        {{
          busy && chat
            ? t('上传中…')
            : overflow
              ? t('已超出 {n} 字', { n: count - limit })
              : count + ' / ' + limit
        }}
      </span>
      <button
        v-if="!chat && (!mobile || reply)"
        class="primary"
        :class="{ push: reply }"
        :disabled="!canSend"
        @click="send()"
      >
        <Send />
        {{ busy ? t('上传中…') : reply ? t('提交回复') : t('发布') }}
      </button>
    </div>
    <footer v-else-if="!mobile" class="row">
      <span v-if="busy">{{ t('上传中…') }}</span>
      <button class="primary push" :disabled="!canSend" @click="send()">
        <Send />
        {{ t('发布') }}
      </button>
    </footer>
    <input ref="picker" hidden multiple type="file" :accept="imageAccept" @change="selectFiles" />
    <AttachmentLibrary
      v-if="(!full || touch) && !moderating"
      ref="library"
      :chat="chat"
      :attachments="attachments"
      @select="chat ? sendAttachments([$event]) : add([$event])"
      @upload="$event ? filePicker?.click() : choosePhoto()"
      @removed="removeFile"
    />
  </div>
</template>
