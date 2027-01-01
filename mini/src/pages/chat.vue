<script setup lang="ts">
  import { attachmentPath } from '../../../resources/js/api/community'
  import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
  import Taro, { useDidHide, useDidShow, useLoad } from '@tarojs/taro'
  import { createSubmission } from '../../../resources/js/api/submission'
  import {
    emojiOnly,
    mergeMessages,
    reactionChoices,
    voiceDuration
  } from '../../../resources/js/api/messages'
  import type { Attachment, ChatAttachment, History, Message } from '../../../resources/js/types'
  import {
    auth,
    ban,
    bbs,
    chats,
    colors,
    download,
    moderator,
    notice,
    recentChats,
    refreshUnread,
    t,
    theme,
    time,
    token,
    unavailable,
    usePage,
    viewer
  } from '../forum'
  import { inLobby, messageChange, readRevision, revision } from '../realtime'
  import Avatar from '../components/Avatar.vue'
  import EditorInput from '../components/EditorInput.vue'
  import Glyph from '../components/Icon.vue'

  const code = ref('')
  const lobby = computed(() => code.value === 'lobby')
  const peerName = ref('')
  usePage(() => (lobby.value ? t('聊天广场') : peerName.value || t('聊天')))
  const peer = ref('')
  const conversation = computed(() =>
    chats.value?.find((item) =>
      code.value ? item.id === code.value : item.peer?.unique_id === peer.value
    )
  )
  const blocked = ref(false)
  const rows = ref<Message[]>([])
  const ready = ref(false)
  const before = ref(false)
  const after = ref(false)
  const anchor = ref('')
  const text = ref('')
  const emojiSend = computed(() => emojiOnly(text.value))
  const pictures = ref<Record<number, string>>({})
  const voice = ref<{ message: number; file: ChatAttachment }>()
  const audible = ref(false)
  const durations = ref<Record<number, number>>({})
  const reply = ref<Message>()
  const quote = ref(false)
  const input = ref<InstanceType<typeof EditorInput>>()
  const sending = ref(false)
  const edit = ref<{ id: number; content: string }>()
  const saving = ref(false)
  const tools = ref<number>()
  const requestId = createSubmission()
  let active = false,
    loading = false
  const atEnd = ref(true)
  const queued = new Map<number, 'open' | 'sync'>()
  let visit = 0,
    cursor = 0,
    target = 0

  useLoad((params) => {
    code.value = params.id || ''
    peer.value = params.to || ''
    target = Number(params.message) || 0
    const chat = conversation.value
    if (chat) {
      code.value = chat.id
      peerName.value = chat.peer?.name || ''
      blocked.value = chat.blocked
    }
    const saved = chat && !target && recentChats.get(chat.id)
    if (saved) {
      rows.value = saved.items
      pictures.value = { ...saved.pictures }
      anchor.value = 'end'
    }
  })
  useDidShow(async () => {
    if (!auth()) return
    const id = ++visit
    inLobby.value = lobby.value
    // 用列表里的未读位置预取，只有最新会话确认位置没变才采用。
    const start = target || conversation.value?.first_unread_id || 0
    try {
      const [list, page] = await Promise.all([
        bbs.conversations(),
        code.value && !ready.value
          ? bbs.messages(code.value, start ? '?around_id=' + start : '')
          : undefined
      ])
      if (id !== visit) return
      chats.value = list
      const chat = conversation.value
      if (code.value && !chat) {
        forget()
        return notice('内容不存在或已被移除')
      }
      if (chat) {
        code.value = chat.id
        cursor = chat.last_read_id
        blocked.value = chat.blocked
        target ||= chat.first_unread_id
      }
      const user = chat?.peer || (peer.value && (await bbs.user(peer.value)))
      if (id !== visit) return
      active = true
      peerName.value = user ? user.name : ''
      if (!code.value) ready.value = true
      else if (ready.value && rows.value.length)
        await history('sync', after.value ? rows.value[rows.value.length - 1].id : 0)
      else await history('open', target, start === target ? page : undefined)
      target = 0
    } catch (e) {
      if (id !== visit) return
      if (unavailable(e)) forget()
      throw e
    }
  })
  function forget() {
    voice.value = undefined
    visit++
    active = inLobby.value = false
    queued.clear()
    recentChats.delete(code.value)
    chats.value = chats.value?.filter((item) => item.id !== code.value)
    rows.value = []
    pictures.value = {}
    peerName.value = text.value = ''
    reply.value = edit.value = undefined
    blocked.value = ready.value = before.value = after.value = false
  }
  watch(token, forget, { flush: 'sync' })
  function leave() {
    voice.value = undefined
    visit++
    if (active && ready.value && !after.value && rows.value.length) {
      const items = rows.value.slice(-30)
      const images: Record<number, string> = {}
      for (const msg of items)
        for (const { id } of msg.attachments || [])
          if (pictures.value[id]) images[id] = pictures.value[id]
      recentChats.delete(code.value)
      recentChats.set(code.value, { items, pictures: images })
      if (recentChats.size > 5) recentChats.delete(recentChats.keys().next().value!)
    }
    active = inLobby.value = false
    queued.clear()
  }
  useDidHide(leave)
  onUnmounted(leave)
  watch(revision, () => {
    if (active && code.value && !after.value) return history('sync')
  })
  watch(readRevision, async (version) => {
    if (!active || !code.value || lobby.value) return
    const id = visit
    const list = await bbs.conversations()
    if (id === visit && version === readRevision.value) chats.value = list
  })
  watch(messageChange, (change) => {
    if (!active || !change) return
    // 常规刷新只取最后一页，更早的消息或引用按 ID 更新。
    const index = rows.value.findIndex((m) => m.id === change.id || m.reply_to_id === change.id)
    if (index >= 0 && (after.value || index < rows.value.length - 30))
      return history('sync', rows.value[index].id)
  })

  async function read() {
    const last = rows.value[rows.value.length - 1]
    if (
      !active ||
      !ready.value ||
      !atEnd.value ||
      after.value ||
      lobby.value ||
      !last ||
      last.id <= cursor
    )
      return
    await bbs.read(code.value, last.id)
    cursor = Math.max(cursor, last.id)
    await refreshUnread()
  }

  async function resize() {
    if (!atEnd.value) return
    anchor.value = ''
    await nextTick()
    anchor.value = 'end'
  }

  async function history(
    mode: 'open' | 'older' | 'newer' | 'sync',
    around = 0,
    initial?: History
  ): Promise<void> {
    if (loading) {
      if (mode === 'open' || (mode === 'sync' && !queued.has(around))) queued.set(around, mode)
      return
    }
    loading = true
    const id = visit
    try {
      const first = rows.value[0]?.id
      const last = rows.value[rows.value.length - 1]?.id
      const query = around
        ? '?around_id=' + around
        : mode === 'older'
          ? '?before_id=' + first
          : mode === 'newer'
            ? '?after_id=' + last
            : ''
      let page = initial ?? (await bbs.messages(code.value, query))
      // 暂时断线超过一页，从已显示的最后一条接着加载。
      if (mode === 'sync' && !around && last && page.items[0]?.id > last && page.has_more_before)
        page = await bbs.messages(code.value, '?after_id=' + last)
      if (!active || id !== visit) return
      rows.value = mergeMessages(mode === 'open' ? [] : rows.value, page.items)
      ready.value = true
      if (mode === 'older' || mode === 'open' || !first) before.value = page.has_more_before
      // 撤回只更新目标消息附近的内容，不能改变整段会话的分页边界。
      if (mode === 'open' || (mode !== 'older' && !around)) after.value = page.has_more_after
      if (reply.value) {
        const source = rows.value.find((m) => m.id === reply.value?.id)
        reply.value = source?.hidden_at || source?.recalled_at ? undefined : source
      }
      for (const msg of page.items) {
        if (voice.value?.message === msg.id && (msg.recalled_at || msg.hidden_at))
          voice.value = undefined
        for (const file of msg.attachments || []) {
          if (file.mime.startsWith('image/') && !pictures.value[file.id]) {
            download(attachmentPath('/messages/' + msg.id, file.id))
              .then((path) => {
                pictures.value[file.id] = path
              })
              .catch(() => notice('图片加载失败'))
          }
        }
      }
      anchor.value = ''
      await nextTick()
      if (mode === 'older') anchor.value = 'msg' + first
      else if (around && mode === 'open') {
        atEnd.value = false
        anchor.value = 'msg' + around
        // 短会话全部可见时不会触发 scrolltolower。
        if (!lobby.value && !after.value)
          Taro.nextTick(() => {
            const query = Taro.createSelectorQuery()
            query.select('.stream').boundingClientRect()
            query.select('#end').boundingClientRect()
            query.exec(([box, end]) => {
              if (end && end.bottom <= box.bottom) {
                atEnd.value = true
                read()
              }
            })
          })
      } else if (mode === 'open' || atEnd.value) {
        anchor.value = 'end'
        atEnd.value = true
        await read()
      }
    } catch (e) {
      if (id === visit && unavailable(e)) {
        forget()
        return notice((e as Error).message)
      }
      throw e
    } finally {
      loading = false
      const next = queued.entries().next().value
      if (next && active) {
        queued.delete(next[0])
        await history(next[1], next[0])
      }
    }
  }

  watch(voice, async (clip, _, cleanup) => {
    if (!clip) return
    const player = Taro.createInnerAudioContext()
    cleanup(() => {
      audible.value = false
      player.destroy()
    })
    player.onPlay(() => {
      if (clip !== voice.value) return
      audible.value = true
      bbs.played(clip.message, clip.file)
    })
    if (!seconds(clip.file))
      player.onTimeUpdate(() => {
        if (player.duration) durations.value[clip.file.id] ||= Math.max(1, Math.round(player.duration))
      })
    player.onEnded(() => {
      if (clip === voice.value) voice.value = undefined
    })
    player.onError(failed)
    function failed() {
      if (clip !== voice.value) return
      voice.value = undefined
      notice('无法播放此音频')
    }
    try {
      const path = await download(attachmentPath('/messages/' + clip.message, clip.file.id))
      if (clip !== voice.value) return
      player.src = path
      player.play()
    } catch {
      failed()
    }
  })
  function playing(msg: Message, file: Attachment) {
    return voice.value?.message === msg.id && voice.value.file.id === file.id
  }
  function seconds(file: Attachment) {
    return durations.value[file.id] || voiceDuration(file.name)
  }
  async function openFile(msg: Message, file: ChatAttachment) {
    if (file.mime.startsWith('audio/')) {
      voice.value = playing(msg, file) ? undefined : { message: msg.id, file }
      return
    }
    const filePath =
      pictures.value[file.id] || (await download(attachmentPath('/messages/' + msg.id, file.id)))
    if (file.mime.startsWith('image/')) return Taro.previewImage({ urls: [filePath] })
    return Taro.openDocument({ filePath, showMenu: true })
  }
  async function send(files: Attachment[] = []) {
    const content = files.length ? '' : text.value.trim()
    if (sending.value || (!content && !files.length)) return
    sending.value = true
    try {
      const target = files.length && text.value.trim() ? undefined : reply.value
      const data = {
        content,
        attachment_ids: files.map((file) => file.id),
        reply_to_id: target?.id,
        is_quote: !!target && quote.value,
        user_id: code.value ? undefined : peer.value
      }
      const item = await bbs.send(code.value, { ...data, request_id: requestId(data) })
      requestId.reset()
      input.value?.close()
      if (content && text.value.trim() === content) text.value = ''
      if (reply.value?.id === data.reply_to_id) reply.value = undefined
      code.value = item.conversation_id
      atEnd.value = true
      await history(after.value ? 'open' : 'sync')
    } finally {
      sending.value = false
    }
  }
  function toggleTools(id: number) {
    input.value?.close()
    tools.value = tools.value === id ? undefined : id
    resize()
  }
  async function react(msg: Message, emoji: string) {
    tools.value = undefined
    await bbs.reactMessage(msg, emoji)
    await resize()
  }
  function actions(msg: Message) {
    const items = ['回复', '引用']
    if (msg.content) items.push('复制')
    if (
      msg.sender.unique_id === viewer.value?.unique_id &&
      Date.now() / 1000 - msg.created_at <= 120
    )
      items.push('撤回')
    if (lobby.value && moderator.value) {
      items.push('编辑', '删除')
      if (msg.sender.unique_id !== viewer.value?.unique_id && !msg.sender.moderator)
        items.push('封禁用户')
    }
    return items
  }
  async function menu(msg: Message, action: string) {
    tools.value = undefined
    if (action === '复制') return Taro.setClipboardData({ data: msg.content })
    if (action === '封禁用户') return ban(msg.sender)
    if (action === '编辑') {
      input.value?.close()
      edit.value = { id: msg.id, content: msg.content }
      return
    }
    if (action === '删除') {
      const { confirm } = await Taro.showModal({
        title: t('删除'),
        content: t('确定删除这条消息吗？')
      })
      if (!confirm) return
      await bbs.deleteMessage(msg.id)
    } else if (action === '撤回') await bbs.recall(msg.id)
    else {
      reply.value = msg
      quote.value = action === '引用'
      return
    }
    await history('sync', msg.id)
  }
  async function saveEdit() {
    const { id, content } = edit.value!
    saving.value = true
    try {
      await bbs.editMessage(id, content)
      edit.value = undefined
      await history('sync', id)
    } finally {
      saving.value = false
    }
  }
  async function block() {
    const { confirm } = await Taro.showModal({
      title: t(blocked.value ? '解除屏蔽' : '屏蔽用户'),
      content: t('确定继续吗？')
    })
    if (!confirm) return
    await bbs.block(code.value, !blocked.value)
    blocked.value = !blocked.value
  }
</script>

<template>
  <view class="screen room" :class="theme" :style="colors">
    <button
      v-if="lobby"
      id="lobby-settings"
      class="row push small muted"
      :aria-label="t('聊天广场设置')"
      @tap="Taro.navigateTo({ url: '/pages/lobby' })"
    >
      {{ t('聊天设置') }}
      <Glyph name="more-horizontal" />
    </button>
    <scroll-view
      :scroll-y="true"
      class="grow stream"
      :scroll-into-view="anchor"
      @scrolltoupper="atEnd = false"
      @scrolltolower="((atEnd = true), read())"
      @touchmove="atEnd = false"
      @tap="((tools = undefined), input?.close())"
    >
      <view class="pad">
        <view v-if="before" class="more" @tap="history('older')">{{ t('加载更早消息') }}</view>
        <view v-if="ready && !rows.length" class="empty">{{ t('发送第一条消息吧') }}</view>
        <view
          v-for="msg in rows"
          :key="msg.id"
          :id="'msg' + msg.id"
          class="row message"
          :class="{ mine: msg.sender.unique_id === viewer?.unique_id }"
        >
          <text v-if="msg.recalled_at || msg.hidden_at" class="muted small">{{
            t(msg.recalled_at ? '消息已撤回' : '消息已隐藏')
          }}</text>
          <template v-else>
            <Avatar
              :user="msg.sender"
              @tap="Taro.navigateTo({ url: '/pages/profile?user=' + msg.sender.unique_id })"
            />
            <view class="message-body" @longpress.stop="toggleTools(msg.id)">
              <view class="small muted msg-info">
                {{ msg.sender.name }} · {{ time(msg.created_at) }}
                <template v-if="!lobby && msg.sender.unique_id === viewer?.unique_id">
                  <Glyph
                    v-if="msg.id <= (conversation?.peer_last_read_id || 0)"
                    name="read"
                    color="brand"
                    :size="16"
                    :aria-label="t('已读')"
                  />
                  <Glyph v-else name="check" :size="16" :aria-label="t('未读')" />
                </template>
              </view>
              <view
                v-if="msg.quote"
                class="small muted ellipsis"
                @tap="history('open', msg.quote.id)"
                >{{ msg.quote.name }}
                {{
                  msg.quote.content || (msg.quote.name ? t('[附件]') : t('原消息已不可见'))
                }}</view
              >
              <view class="row bubble-line"
                ><view style="min-width: 0">
                  <view v-if="msg.content" class="bubble paragraph">{{ msg.content }}</view>
                  <view v-for="file in msg.attachments" :key="file.id" @tap="openFile(msg, file)">
                    <image
                      v-if="file.mime.startsWith('image/')"
                      :src="pictures[file.id]"
                      class="chat-img"
                      mode="aspectFill"
                    />
                    <view
                      v-else-if="file.mime.startsWith('audio/')"
                      class="bubble voice-note"
                      :class="{ playing: audible && playing(msg, file), unplayed: !file.played }"
                      :style="{ '--seconds': seconds(file) }"
                      :aria-label="t(file.played ? '播放' : '未听语音')"
                    >
                      <view class="voice-signal"></view>
                      <text v-if="seconds(file)">{{ seconds(file) }}″</text>
                    </view>
                    <view v-else class="bubble small">{{ file.name }}</view>
                  </view>
                </view>
                <button
                  class="more-actions"
                  :aria-label="t('消息操作')"
                  @tap.stop="toggleTools(msg.id)"
                >
                  <Glyph name="more-horizontal" :size="18" />
                </button>
              </view>
              <view v-if="msg.reactions?.length" class="row wrap reactions">
                <button
                  v-for="item in msg.reactions"
                  :key="item.emoji"
                  class="chip"
                  :class="{ active: item.mine }"
                  @tap.stop="react(msg, item.emoji)"
                >
                  {{ item.emoji }} {{ item.count }}
                </button>
              </view>
              <view v-if="tools === msg.id" class="message-tools row wrap muted small">
                <view class="reaction-picker row" :aria-label="t('表情回应')">
                  <button
                    v-for="emoji in reactionChoices"
                    :key="emoji"
                    class="grow"
                    :class="{
                      chosen: msg.reactions?.some((item) => item.mine && item.emoji === emoji)
                    }"
                    @tap.stop="react(msg, emoji)"
                  >
                    {{ emoji }}
                  </button>
                </view>
                <button v-for="action in actions(msg)" :key="action" @tap.stop="menu(msg, action)">
                  {{ t(action) }}
                </button>
              </view>
            </view>
          </template>
        </view>
        <view v-if="after" class="more" @tap="history('newer')">{{ t('加载更多消息') }}</view>
        <view id="end" style="height: 1px" />
      </view>
    </scroll-view>
    <view class="compose">
      <view v-if="reply" class="row small muted"
        ><text class="grow ellipsis"
          >{{ t(quote ? '引用' : '回复') }} {{ reply.sender.name }} {{ reply.content }}</text
        ><button @tap="reply = undefined">×</button></view
      >
      <EditorInput
        ref="input"
        v-model="text"
        :chat="true"
        :maxlength="lobby ? 1000 : 2000"
        :emoji-send="emojiSend"
        :placeholder="t('输入消息…')"
        :available="9"
        :sending="sending"
        @select="send"
        @confirm="send()"
        @resize="resize"
      >
        <button v-if="!lobby && code" class="push muted small" @tap="block">
          {{ t(blocked ? '解除屏蔽' : '屏蔽用户') }}
        </button>
        <template #send>
          <button
            v-if="emojiSend"
            class="primary round"
            :aria-label="t('发送')"
            :disabled="sending"
            @tap="send()"
          >
            <Glyph name="send" :color="theme === 'dark' ? '#102322' : 'white'" :size="18" />
          </button>
        </template>
      </EditorInput>
    </view>
    <view v-if="edit" class="overlay" @tap.self="edit = undefined">
      <view class="sheet">
        <view class="row between">
          <button class="muted" @tap="edit = undefined">{{ t('取消') }}</button>
          <text class="name">{{ t('编辑消息') }}</text>
          <button class="brand" :disabled="saving" @tap="saveEdit">{{ t('保存') }}</button>
        </view>
        <textarea v-model="edit.content" class="item" :focus="true" :maxlength="-1" />
      </view>
    </view>
  </view>
</template>
<style>
  .room {
    display: flex;
    flex-direction: column;
    height: 100vh;
    padding-bottom: 0;
  }
  .room .stream {
    height: 0;
  }
  #lobby-settings {
    margin: 4px 12px 2px auto;
    padding: 0 12px;
    border-radius: 18px;
    height: 34px;
    flex: none;
    background: var(--surface);
  }
  .message {
    align-items: flex-start;
    padding: 10px 0;
  }
  .mine,
  .mine .bubble-line {
    flex-direction: row-reverse;
  }
  .mine .message-body {
    text-align: right;
  }
  .msg-info {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  .message-body {
    max-width: calc(100% - 46px);
    min-width: 0;
  }
  .message .more-actions {
    flex: none;
    padding: 5px;
  }
  .reactions,
  .message-tools {
    margin-top: 6px;
    gap: 4px;
  }
  .reactions .chip {
    height: 26px;
    margin: 0;
    padding: 0 8px;
    border: 1px solid var(--line);
  }
  .message-tools {
    column-gap: 12px;
  }
  .message-tools button {
    min-height: 28px;
  }
  .mine .reactions,
  .mine .message-tools {
    justify-content: flex-end;
  }
  .reaction-picker {
    width: 292px;
    max-width: 100%;
    gap: 0;
    padding: 3px;
    border-radius: 22px;
    border: 1px solid var(--line);
    background: var(--surface);
    box-shadow: var(--elevate);
  }
  .reaction-picker button {
    font-size: 19px;
    line-height: 34px;
    border-radius: 18px;
  }
  .reaction-picker .chosen {
    background: var(--wash);
  }
  .bubble,
  .chat-img {
    background: var(--surface);
    border-radius: 3px 14px 14px 14px;
    padding: 8px 13px;
    margin-top: 5px;
    display: inline-block;
    text-align: left;
  }
  .mine .bubble {
    background: var(--brand);
    color: white;
    border-radius: 14px 3px 14px 14px;
  }
  .dark .mine .bubble {
    color: #102322;
  }
  .chat-img {
    width: 176px;
    height: 158px;
    padding: 0;
    border-radius: 10px;
  }
  .compose {
    background: var(--surface);
    border-top: 1px solid var(--line);
    flex-shrink: 0;
    padding: 0 14px;
  }
  .chat-entry .entry-text button {
    position: absolute;
    right: 4px;
    bottom: 2px;
  }
  .chat-entry textarea.emoji-only {
    padding-right: 48px;
  }
  .compose textarea {
    display: block;
    padding: 9px 12px;
    min-height: 40px;
    height: 40px;
    max-height: 116px;
    line-height: 22px;
    border-radius: 13px;
    width: 100%;
  }
</style>
