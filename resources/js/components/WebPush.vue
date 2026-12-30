<script setup lang="ts">
  import { onMounted, ref } from 'vue'
  import { api } from '../api/request'
  import { t } from '../i18n'

  const supported =
    'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
  const hint = ref(supported ? '' : '请使用支持通知的浏览器，iPhone 请先添加到主屏幕。')
  const enabled = ref(false)
  const busy = ref(true)
  let manager: PushManager
  let publicKey: string

  onMounted(async () => {
    if (!supported) return
    const config = await api<{ public_key: string; endpoint: string }>('/api/web-push')
    if (!config.public_key || !import.meta.env.PROD) {
      hint.value = '本站暂未开启系统通知'
      return
    }
    publicKey = config.public_key
    const registration = await navigator.serviceWorker.getRegistration()
    if (!registration) {
      hint.value = '系统通知设置失败，请检查网络和通知权限'
      return
    }
    manager = (await navigator.serviceWorker.ready).pushManager
    const subscription = await manager.getSubscription()
    enabled.value = !!subscription && subscription.endpoint === config.endpoint
    if (Notification.permission === 'denied') hint.value = '请在系统或浏览器设置中允许通知'
    busy.value = false
  })

  async function toggle() {
    busy.value = true
    try {
      if (enabled.value) {
        await api('/api/web-push', 'DELETE')
        enabled.value = false
        await (await manager.getSubscription())?.unsubscribe()
        return
      }
      if ((await Notification.requestPermission()) !== 'granted') {
        hint.value = '请在系统或浏览器设置中允许通知'
        return
      }
      const subscription = await manager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: publicKey
      })
      await api('/api/web-push', 'PUT', subscription)
      enabled.value = true
      hint.value = ''
    } catch (e) {
      hint.value =
        e instanceof DOMException ? '系统通知设置失败，请检查网络和通知权限' : (e as Error).message
    } finally {
      busy.value = false
    }
  }
</script>

<template>
  <div>
    <button
      class="row push-setting"
      role="switch"
      :aria-checked="enabled"
      :disabled="busy"
      @click="toggle"
    >
      {{ t('接收系统通知') }}
      <i class="push toggle" />
    </button>
    <small v-if="hint">{{ t(hint) }}</small>
  </div>
</template>

<style scoped>
  .push-setting {
    width: 100%;
    padding: 10px 0;
  }
  small {
    color: var(--muted);
  }
</style>
