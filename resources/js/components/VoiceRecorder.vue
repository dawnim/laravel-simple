<script setup lang="ts">
  import { onBeforeUnmount, ref } from 'vue'
  import { ChevronsUp, X } from 'lucide-vue-next'
  import { device } from '../platform'
  import { notice } from '../forum'
  import { t } from '../i18n'

  defineProps<{ disabled: boolean }>()
  const emit = defineEmits<{ send: [file: File] }>()
  const button = ref<HTMLButtonElement>()
  const holding = ref(false)
  const cancel = ref(false)
  const seconds = ref(0)
  const levels = ref<number[]>([])
  let pointer = 0
  let top = 0
  let release: ((send: boolean) => void) | undefined

  function abort() {
    release?.(false)
  }
  onBeforeUnmount(abort)

  async function record(e: PointerEvent) {
    if (release || !e.isPrimary || e.button !== 0) return
    pointer = e.pointerId
    top = e.clientY - 50
    button.value!.setPointerCapture(pointer)
    document.querySelectorAll<HTMLAudioElement>('.conversation audio').forEach((a) => a.pause())
    document.addEventListener('visibilitychange', abort)
    const end = new Promise<boolean>((resolve) => (release = resolve))
    const app = device.app!
    cancel.value = false
    try {
      if (!(await app.startRecording())) {
        if (button.value) notice(t('已授权，请重新按住说话'))
        return
      }
      const start = performance.now()
      holding.value = true
      seconds.value = 0
      levels.value = Array(25).fill(0)
      // 波形只使用原生录音器最近两秒的电平，无需再打开一次麦克风。
      let timer = 0
      const limit = new Promise<boolean>((resolve) => {
        timer = window.setInterval(async () => {
          seconds.value = Math.floor((performance.now() - start) / 1000)
          if (seconds.value >= 60) return resolve(true)
          const { value } = await app.getCurrentAmplitude()
          levels.value = [...levels.value.slice(1), Math.sqrt(value)]
        }, 80)
      })
      // 到时先关麦，松手才发送，仍可上滑取消。
      const send = await Promise.race([end, limit])
      window.clearInterval(timer)
      if (!send || performance.now() - start < 600) {
        if (send) notice(t('录音时间太短'))
        await app.cancelRecording()
        return
      }
      const file = await app.stopRecording()
      if ((await end) && button.value && !document.hidden) emit('send', file)
    } catch {
      if (button.value) notice(t('录音失败，请检查麦克风权限'))
    } finally {
      document.removeEventListener('visibilitychange', abort)
      holding.value = false
      release = undefined
    }
  }
</script>
<template>
  <button
    ref="button"
    class="voice-hold subtle"
    :disabled="disabled"
    @contextmenu.prevent
    @pointerdown.prevent="record"
    @pointermove="holding && $event.pointerId === pointer && (cancel = $event.clientY < top)"
    @pointerup="$event.pointerId === pointer && release?.($event.clientY >= top)"
    @pointercancel="abort"
    @lostpointercapture="abort"
  >
    <span v-if="holding" class="recording" :class="{ cancel }">
      <span class="voice-status" aria-hidden="true">
        <span class="voice-time">
          {{ seconds >= 60 ? '01:00' : '00:' + String(seconds).padStart(2, '0') }}
        </span>
        <span class="voice-wave">
          <i v-for="(level, i) in levels" :key="i" :style="{ height: 3 + level * 15 + 'px' }" />
        </span>
      </span>
      <span class="voice-action">
        <X v-if="cancel" />
        <ChevronsUp v-else />
        {{ t(cancel ? '松开取消' : '松开发送，上滑取消') }}
      </span>
    </span>
    <span v-else>{{ t('按住说话') }}</span>
  </button>
</template>
<style scoped>
  .voice-hold {
    min-height: 48px;
    touch-action: none;
    -webkit-touch-callout: none;
    user-select: none;
    -webkit-user-select: none;
    font-variant-numeric: tabular-nums;
  }
  .recording {
    --bubble: color-mix(in srgb, var(--fill) 84%, #091d2d);
    position: fixed;
    inset: 0;
    z-index: 50;
    display: grid;
    place-items: center;
    overflow: hidden;
    background: linear-gradient(#06182566, #031923aa 54%, #102732 calc(100% - 112px));
  }
  .voice-status {
    position: relative;
    display: grid;
    justify-items: center;
    gap: 6px;
    padding: 12px 24px 14px;
    border-radius: 18px;
    font-size: 13px;
    line-height: 16px;
    font-weight: 600;
    color: white;
    background: linear-gradient(color-mix(in srgb, var(--bubble) 78%, transparent), var(--bubble));
    box-shadow: 0 5px 16px #061e3029;
    -webkit-backdrop-filter: blur(14px);
    backdrop-filter: blur(14px);
  }
  .voice-status::after {
    content: '';
    position: absolute;
    bottom: -5px;
    width: 12px;
    height: 12px;
    background: var(--bubble);
    transform: rotate(45deg);
    border-radius: 0 0 3px;
  }
  .voice-time,
  .voice-wave {
    display: flex;
    align-items: center;
  }
  .voice-time::before {
    content: '';
    width: 6px;
    height: 6px;
    margin-right: 6px;
    border-radius: 50%;
    background: #ffd17b;
  }
  .voice-wave {
    gap: 2px;
    height: 18px;
  }
  .voice-wave i {
    width: 2px;
    background: currentColor;
    border-radius: 3px;
    transition: height 90ms linear;
  }
  .voice-action {
    position: absolute;
    bottom: 0;
    isolation: isolate;
    overflow: hidden;
    display: grid;
    justify-items: center;
    align-content: start;
    gap: 6px;
    width: 122%;
    height: clamp(92px, 16dvh, 148px);
    padding-top: 16px;
    border-radius: 50% 50% 0 0 / 52% 52% 0 0;
    background: var(--tint);
    box-shadow: 0 -6px #ffffff24;
    color: var(--accent);
    font-size: 15px;
    font-weight: 600;
  }
  .voice-action::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(--bay) center 46% / 82% auto no-repeat;
    opacity: 0.24;
  }
  .cancel {
    --bubble: #c52749;
  }
  .cancel .voice-action {
    color: var(--danger);
    background: color-mix(in srgb, var(--danger) 12%, var(--panel));
  }
  .cancel .voice-action::before {
    display: none;
  }
</style>
