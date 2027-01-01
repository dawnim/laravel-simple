<script setup lang="ts">
  import { computed, onBeforeUnmount, ref, watch } from 'vue'
  import Taro from '@tarojs/taro'
  import type { Attachment } from '../../../resources/js/types'
  import { t } from '../forum'
  import Glyph from './Icon.vue'
  import Library from './Library.vue'

  const props = defineProps<{
    chat?: boolean
    reply?: 'keyboard' | 'emoji'
    placeholder: string
    maxlength: number
    emojiSend?: boolean
    available?: number
    sending?: boolean
    selection?: number[]
  }>()
  const value = defineModel<string>({ required: true })
  const emit = defineEmits<{
    confirm: []
    resize: []
    select: [files: Attachment[]]
    removed: [id: number]
    uploading: [busy: boolean]
  }>()
  const emojis = (
    '😀 😄 😂 🥹 😊 😍 🥳 😅 😉 😆 🤔 😭 🥰 😎 🤗 😘 😋 😴 🫡 😮 😌 🥺 😤 😱 ' +
    '🫠 🙈 🤝 🙏 👍 👏 👋 💪 ✌️ 👌 🤞 🫶 ❤️ 💛 💚 💙 ✨ 🎉 🌷 🌊 🏝️ 🌅 🌙 ☀️ ☕ 🍰 🎁 🎵 📷 💡 🔥 🚀'
  ).split(' ')
  type Panel = 'emoji' | 'images' | 'files'
  const panel = ref<Panel | ''>(props.reply === 'emoji' ? 'emoji' : '')
  const focused = ref(props.reply === 'keyboard')
  const height = ref(0)
  const library = ref<InstanceType<typeof Library>>()
  let cursor = -1
  let panelHeight = Math.min(280, Math.round(Taro.getWindowInfo().windowHeight * 0.38))
  const space = computed(() => (panel.value ? panelHeight : height.value))
  watch(space, () => emit('resize'))

  function resize({ detail }: { detail: unknown }) {
    const px = (detail as { height: number }).height
    if (px) panelHeight = px
    height.value = px
  }
  function remember({ detail }: { detail: unknown }) {
    const { selectionEnd, cursor: at } = detail as { selectionEnd?: number; cursor?: number }
    const index = selectionEnd ?? at
    if (index !== undefined && index >= 0) cursor = index
  }
  function toggle(name: Panel) {
    if (name === 'images' && props.selection) {
      close()
      library.value?.open(9)
      return
    }
    panel.value = panel.value === name ? '' : name
    focused.value = !panel.value
    if (panel.value && height.value) Taro.hideKeyboard()
  }
  function insert(part: string) {
    const at = cursor < 0 ? value.value.length : Math.min(cursor, value.value.length)
    const next = value.value.slice(0, at) + part + value.value.slice(at)
    if (props.maxlength > 0 && Array.from(next).length > props.maxlength) return
    value.value = next
    cursor = at + part.length
  }
  function close() {
    panel.value = ''
    focused.value = false
    if (height.value) Taro.hideKeyboard()
  }
  onBeforeUnmount(close)
  defineExpose({ insert, close, toggle })
</script>

<template>
  <view
    class="editor-input"
    :class="{ 'chat-entry': chat, 'reply-entry': reply, 'moment-entry': selection && !space }"
  >
    <view class="entry-text">
      <textarea
        :id="chat ? 'chat-input' : 'content'"
        v-model="value"
        :class="{ field: chat, 'emoji-only': emojiSend }"
        :show-confirm-bar="false"
        :adjust-position="false"
        :fixed="!!reply"
        :focus="focused"
        :cursor="focused ? cursor : -1"
        :placeholder="placeholder"
        :maxlength="maxlength"
        :auto-height="!!chat"
        :confirm-hold="!!chat"
        :confirm-type="chat ? 'send' : 'return'"
        @focus="panel = ''"
        @input="remember"
        @selectionchange="remember"
        @blur="((focused = false), remember($event))"
        @keyboardheightchange="resize"
        @confirm="chat && emit('confirm')"
      />
      <slot name="send" />
    </view>
    <slot name="media" />
    <view class="entry-tools row gap">
      <button
        id="toggle-emoji"
        :aria-label="t(panel === 'emoji' ? '键盘' : '表情')"
        @tap="toggle('emoji')"
      >
        <Glyph
          :name="panel === 'emoji' ? 'keyboard' : 'smile'"
          :color="panel === 'emoji' || !chat ? 'brand' : undefined"
        />
      </button>
      <button
        v-if="available !== undefined"
        :id="chat ? 'chat-photos' : 'add-image'"
        :aria-label="t(panel === 'images' ? '键盘' : '个人图库')"
        @tap="toggle('images')"
      >
        <Glyph
          :name="panel === 'images' ? 'keyboard' : 'image'"
          :color="panel === 'images' || !chat ? 'brand' : undefined"
        />
      </button>
      <button
        v-if="chat"
        id="chat-files"
        :aria-label="t(panel === 'files' ? '键盘' : '我的附件')"
        @tap="toggle('files')"
      >
        <Glyph
          :name="panel === 'files' ? 'keyboard' : 'paperclip'"
          :color="panel === 'files' ? 'brand' : undefined"
        />
      </button>
      <slot />
    </view>
    <slot v-if="!space" name="photos" />
    <view class="entry-panel" :style="{ height: space ? space + 'px' : 'var(--bottom)' }">
      <scroll-view v-if="panel === 'emoji'" :scroll-y="true" style="height: 100%">
        <view class="entry-emojis">
          <button v-for="face in emojis" :key="face" @tap="insert(face)">{{ face }}</button>
        </view>
      </scroll-view>
      <Library
        ref="library"
        :selection="selection"
        :panel="panel === 'emoji' ? '' : panel"
        :available="available"
        :instant="chat"
        :disabled="sending"
        @select="emit('select', $event)"
        @removed="emit('removed', $event)"
        @uploading="emit('uploading', $event)"
      />
    </view>
  </view>
</template>

<style>
  .editor-input {
    display: flex;
    flex-direction: column;
    min-height: 0;
    flex: 1;
  }
  .entry-text {
    flex: 1;
    min-height: 0;
    position: relative;
  }
  .composer .entry-text textarea {
    height: 100%;
    line-height: 1.75;
  }
  .moment-entry .entry-text {
    flex: 0 0 clamp(86px, 14vh, 140px);
  }
  .reply-entry {
    max-height: calc(100vh - 110px);
  }
  .reply-entry .entry-text {
    flex: 0 1 130px;
    min-height: 48px;
  }
  .entry-tools {
    flex: none;
    height: 50px;
    border-top: 1px solid var(--line);
  }
  .entry-tools button {
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 32px;
    height: 38px;
  }
  .chat-entry .entry-tools {
    order: -1;
    height: 42px;
    border: 0;
  }
  .chat-entry .entry-text {
    flex: none;
    margin-bottom: 10px;
  }
  .entry-panel {
    flex: none;
  }
  .entry-emojis {
    display: grid;
    grid-template-columns: repeat(8, 1fr);
    padding: 6px 0 calc(8px + var(--bottom));
    border-top: 1px solid var(--line);
    font-size: 24px;
    line-height: 42px;
  }
</style>
