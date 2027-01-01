<script lang="ts">
  let current: HTMLAudioElement | undefined
</script>
<script setup lang="ts">
  import { onBeforeUnmount, ref } from 'vue'
  import { api, bbs } from '../../api/request'
  import { attachmentPath } from '../../api/community'
  import { voiceDuration } from '../../api/messages'
  import type { ChatAttachment } from '../../types'
  import { notice } from '../../forum'
  import { t } from '../../i18n'
  import '../../styles/voice.css'

  const props = defineProps<{ message: number; file: ChatAttachment }>()
  const audio = ref<HTMLAudioElement>()
  const loading = ref(false)
  const playing = ref(false)
  const duration = ref(voiceDuration(props.file.name))

  function start() {
    playing.value = true
    duration.value ||= Math.max(1, Math.round(audio.value!.duration))
    bbs.played(props.message, props.file)
  }

  async function toggle() {
    const player = audio.value!
    if (!player.paused) return player.pause()
    current?.pause()
    current = player
    loading.value = true
    try {
      if (!player.src) {
        const url = await api<string>(attachmentPath('/messages/' + props.message, props.file.id))
        if (current !== player) return URL.revokeObjectURL(url)
        player.src = url
      }
      await player.play()
    } catch {
      if (current === player) notice(t('无法播放此音频'))
    } finally {
      loading.value = false
    }
  }

  onBeforeUnmount(() => {
    const player = audio.value!
    if (current === player) current = undefined
    player.pause()
    if (player.src) URL.revokeObjectURL(player.src)
  })
</script>
<template>
  <button
    class="voice-note"
    :class="{ playing, unplayed: !file.played }"
    :style="{ '--seconds': duration }"
    :aria-label="t(playing ? '暂停' : file.played ? '播放' : '未听语音')"
    :disabled="loading"
    @click="toggle"
  >
    <span class="voice-signal"></span>
    <span v-if="duration">{{ duration }}″</span>
  </button>
  <audio ref="audio" @playing="start" @pause="playing = false" @ended="playing = false" />
</template>
