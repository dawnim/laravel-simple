<script setup lang="ts">
  import { computed, ref, shallowRef } from 'vue'
  import { App } from '@capacitor/app'
  import { AndroidBiometryStrength, BiometricAuth } from '@aparajita/capacitor-biometric-auth'
  import { RotateCcw, ShieldCheck } from 'lucide-vue-next'
  import { t } from '../resources/js/i18n'
  import { device } from '../resources/js/platform'
  import { island } from '../resources/js/theme'
  import bay from '../resources/js/images/bay.svg?raw'
  import { patternDigest, picking, readLock, saveLock, type PatternLock } from './privacy'
  import PatternGrid from './PatternGrid.vue'

  type Edit = 'create' | 'change' | 'remove' | 'biometric' | 'duration'
  const dialog = ref<HTMLDialogElement>()
  const lock = shallowRef<PatternLock>()
  const minutes = computed(() => lock.value?.minutes ?? 15)
  const action = ref<Edit | 'unlock' | 'legacy' | 'error'>('unlock')
  const unlocking = computed(() => action.value === 'unlock')
  // 个人主页可能同时显示同一幅插画，渐变 ID 需各自独立。
  const horizon = bay.replaceAll('bay-', 'lock-')
  const forced = ref(false)
  const busy = ref(false)
  const first = ref('')
  const error = ref('')
  const remaining = ref(0)
  let timer = 0
  let session = 0
  let unlockedAt = 0
  let duration = 0
  const title = computed(
    () =>
      ({
        unlock: '解锁青屿',
        legacy: '验证身份以解锁青屿',
        create: first.value ? '确认解锁图案' : '设置解锁图案',
        change: '修改解锁图案',
        remove: '关闭应用锁',
        duration: '修改解锁有效期',
        biometric: lock.value?.biometric ? '关闭指纹或面容解锁' : '开启指纹或面容解锁',
        error: '无法读取应用锁'
      })[action.value]
  )
  const hint = computed(() => {
    if (remaining.value) return t('请在 {n} 秒后再试', { n: remaining.value })
    if (error.value) return t(error.value)
    if (action.value === 'create')
      return t(first.value ? '请再次绘制相同的图案' : '请至少连接 4 个不同的点')
    if (action.value === 'legacy') return t('请先完成原有验证，再设置解锁图案。')
    if (action.value === 'error') return t('请解锁设备后重试。')
    if (action.value === 'remove' && lock.value?.biometric)
      return t('验证后将同时关闭图案和指纹或面容解锁。')
    return unlocking.value ? '' : t('请绘制当前图案以验证身份')
  })

  function countdown() {
    clearInterval(timer)
    const tick = () => {
      remaining.value = Math.max(0, Math.ceil(((lock.value?.until || 0) - Date.now()) / 1000))
      if (!remaining.value) clearInterval(timer)
    }
    tick()
    if (remaining.value) timer = window.setInterval(tick, 1000)
  }

  function reset() {
    session++
    first.value = ''
    clearInterval(timer)
  }

  function show(next: typeof action.value, required = false) {
    reset()
    action.value = next
    forced.value = required
    error.value = ''
    countdown()
    dialog.value!.showModal()
    if (next === 'legacy' || (lock.value?.biometric && next !== 'create' && next !== 'error'))
      void submit()
  }

  async function store(record?: PatternLock) {
    const current = session
    await saveLock(record)
    lock.value = record
    // 写入期间可能切到后台，此时锁屏仍按旧设置处理。
    if (current !== session || !dialog.value!.open) lockScreen()
  }

  async function verifySystem() {
    const current = session
    const legacy = action.value === 'legacy'
    const enabling = !legacy && !lock.value?.biometric
    try {
      if (!legacy && !(await BiometricAuth.checkBiometry()).strongBiometryIsAvailable) {
        if (current === session) error.value = '指纹或面容暂不可用，请检查系统设置。'
        return false
      }
      if (current !== session) return false
      await BiometricAuth.authenticate({
        reason: t('验证身份以解锁青屿'),
        androidTitle: t('应用锁'),
        androidBiometryStrength: AndroidBiometryStrength.strong,
        allowDeviceCredential: legacy,
        cancelTitle: t('取消'),
        iosFallbackTitle: legacy ? undefined : enabling ? '' : t('使用图案')
      })
      return current === session
    } catch (e) {
      if (current !== session) return false
      if (
        ['userCancel', 'userFallback', 'systemCancel', 'appCancel'].includes(
          (e as { code: string }).code
        )
      ) {
        if (enabling) dialog.value!.close()
      } else
        error.value = legacy || enabling ? '验证未完成，请重试' : '验证未完成，请使用图案或重试'
      return false
    }
  }

  async function submit(pattern?: string) {
    if (busy.value) return
    const current = session
    const record = lock.value
    const task = action.value
    error.value = ''
    if (pattern && pattern.length < 4) {
      error.value = '请至少连接 4 个不同的点'
      return
    }
    busy.value = true
    try {
      if (task === 'legacy') {
        if (await verifySystem()) show('create', true)
        return
      }
      if (task === 'create') {
        if (!pattern) return
        if (!first.value) {
          first.value = pattern
          return
        }
        if (pattern !== first.value) {
          error.value = '两次图案不一致，请再次确认'
          return
        }
        const salt = crypto.randomUUID()
        const digest = await patternDigest(pattern, salt)
        if (session !== current) return
        await store({
          salt,
          digest,
          biometric: !!record?.biometric,
          minutes: minutes.value,
          attempts: 0,
          until: 0
        })
      } else if (record) {
        if (pattern) {
          if (remaining.value) return
          const digest = await patternDigest(pattern, record.salt)
          if (digest !== record.digest) {
            const attempts = (record.attempts + 1) % 5
            await store({ ...record, attempts, until: attempts ? 0 : Date.now() + 30000 })
            countdown()
            error.value = '图案不正确，请重试'
            return
          }
        } else if (!record.biometric || !(await verifySystem())) return
        if (session !== current) return
        const verified = { ...record, attempts: 0, until: 0 }
        if (task === 'remove') await store()
        else if (task === 'duration') await store({ ...verified, minutes: duration })
        else if (task === 'biometric') {
          if (!record.biometric && !(await verifySystem())) return
          await store({ ...verified, biometric: !record.biometric })
        } else if (record.attempts || record.until) await store(verified)
        if (session === current && task === 'change') return show('create')
      }
      if (session === current) {
        unlockedAt = Date.now()
        dialog.value!.close()
      }
    } catch {
      show('error', true)
    } finally {
      busy.value = false
      // 回到前台可能早于上次系统验证结束。只为新一轮解锁补发验证，取消后仍可画图案。
      if (current !== session && dialog.value!.open && unlocking.value && lock.value?.biometric)
        void submit()
    }
  }

  function lockScreen() {
    unlockedAt = 0
    if (document.body.dataset.private) return
    if (lock.value) show('unlock', true)
    else if (localStorage.getItem('bbs.privacy') === '1') show('legacy', true)
    else dialog.value!.close()
  }

  async function load() {
    try {
      lock.value = await readLock()
      lockScreen()
    } catch {
      show('error', true)
    }
  }

  async function protect() {
    function background() {
      if (!lock.value && !dialog.value!.open) return
      document.body.dataset.private = '1'
      if (dialog.value!.open && action.value !== 'error') {
        reset()
        dialog.value!.close()
      }
    }
    // 系统验证框会触发 iOS 的失焦和 Android 的 pause。生物识别只在真正回到前台时弹出。
    const ios = device.app?.platform === 'ios'
    if (ios) await App.addListener('pause', background)
    else
      window.addEventListener('appUiHidden', () => {
        if (picking === 'scan') background()
      })
    await App.addListener('appStateChange', ({ isActive }) => {
      if (!isActive) {
        if (!ios && !picking) background()
      } else if (document.body.dataset.private) {
        delete document.body.dataset.private
        const elapsed = Date.now() - unlockedAt
        if (action.value !== 'error' && (elapsed < 0 || elapsed >= minutes.value * 60000))
          lockScreen()
      }
    })
    await load()
  }

  defineExpose({
    enabled: computed(() => !!lock.value),
    biometric: computed(() => !!lock.value?.biometric),
    minutes,
    edit(next: 'pattern' | 'change' | 'biometric' | 'duration', value = 0) {
      duration = value
      if (next === 'pattern') show(lock.value ? 'remove' : 'create')
      else if (lock.value) show(next)
    },
    protect
  })
</script>
<template>
  <dialog
    id="privacy"
    ref="dialog"
    :data-force="forced || busy ? '1' : undefined"
    :class="{ unlocking }"
    :aria-label="t(title)"
    aria-describedby="privacy-hint"
    @cancel.prevent="!forced && !busy && dialog?.close()"
    @close="!dialog!.open && reset()"
  >
    <div v-if="unlocking" class="profile-art" v-html="horizon"></div>
    <div class="lock-content">
      <template v-if="!unlocking">
        <img :src="island" width="58" height="58" alt="" />
        <h2>{{ t(title) }}</h2>
      </template>
      <p id="privacy-hint" class="quiet" :class="{ danger: error || remaining }" role="status">
        {{ hint }}
      </p>
      <button v-if="action === 'error'" class="primary" @click="load">{{ t('重试') }}</button>
      <button v-else-if="action === 'legacy'" class="primary" :disabled="busy" @click="submit()">
        <ShieldCheck />{{ t('验证身份') }}
      </button>
      <template v-else>
        <PatternGrid
          :key="action"
          :invalid="!!error"
          :disabled="busy || !!remaining"
          @draw="submit"
        />
        <div v-if="!unlocking" class="row controls">
          <button v-if="!forced" :disabled="busy" @click="dialog?.close()">{{ t('取消') }}</button>
          <button
            v-if="action === 'create' && first"
            class="accent"
            :disabled="busy"
            @click="first = error = ''"
          >
            <RotateCcw />{{ t('重新绘制') }}
          </button>
        </div>
      </template>
    </div>
  </dialog>
</template>
<style scoped>
  #privacy[open] {
    display: grid;
    justify-items: center;
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    outline: none;
    border: 0;
    padding: max(24px, env(safe-area-inset-top)) 16px max(22px, env(safe-area-inset-bottom));
    background: radial-gradient(ellipse at top, var(--wash), transparent 56%), var(--bg);
  }
  #privacy:not(.unlocking)::before {
    content: '';
    position: fixed;
    inset: auto 0 0;
    height: min(22vh, 195px);
    opacity: 0.65;
    background: var(--bay) center bottom / contain no-repeat;
    pointer-events: none;
  }
  .lock-content {
    position: relative;
    display: grid;
    align-content: center;
    justify-items: center;
    gap: 8px;
    text-align: center;
    width: min(100%, 370px);
    padding-bottom: 8vh;
  }
  img {
    margin-bottom: 10px;
  }
  .quiet {
    min-height: 2.8em;
    font-size: 14px;
  }
  .pattern-grid {
    width: min(100%, 43dvh, 310px);
  }
  .controls {
    gap: 22px;
    min-height: 48px;
  }
  .controls button {
    min-height: 44px;
    font-size: 15px;
  }
  #privacy.unlocking {
    --art: min(32dvh, 78vw);
    padding-top: var(--art);
    background: linear-gradient(var(--wash) var(--art), var(--bg) 82%);
  }
  #privacy .profile-art {
    --flight: translate(-156px, -8px);
    width: 100%;
    height: var(--art);
    inset: 0 0 auto;
    overflow: hidden;
    background: var(--sky);
  }
  .profile-art :deep(svg) {
    width: 118%;
    left: -14%;
    bottom: 0;
  }
  .profile-art::after {
    background: linear-gradient(transparent 83%, var(--wash));
  }
  .unlocking .lock-content {
    padding-bottom: 5dvh;
    gap: 0;
  }
  .unlocking .quiet {
    min-height: 1.6em;
  }
  @media (max-height: 550px), (orientation: landscape) {
    #privacy.unlocking {
      --art: max(16px, env(safe-area-inset-top));
      background:
        var(--bay) right bottom / 30% auto no-repeat,
        var(--bg);
    }
    .profile-art,
    #privacy::before,
    img {
      display: none;
    }
  }
  @media (max-height: 780px) {
    .lock-content,
    .unlocking .lock-content {
      padding-bottom: 0;
      gap: 2px;
    }
    .quiet {
      min-height: 1.5em;
    }
  }
</style>
