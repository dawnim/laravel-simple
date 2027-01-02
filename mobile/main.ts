import { createApp, watch } from 'vue'
import katex from 'katex/dist/katex.min.css?url'
import { App } from '@capacitor/app'
import { Camera, CameraErrorCode, MediaTypeSelection } from '@capacitor/camera'
import { Capacitor, registerPlugin, SystemBars, SystemBarsStyle } from '@capacitor/core'
import { Geolocation } from '@capacitor/geolocation'
import { Device } from '@capacitor/device'
import { Browser } from '@capacitor/browser'
import {
  CapacitorBarcodeScanner,
  CapacitorBarcodeScannerTypeHint
} from '@capacitor/barcode-scanner'
import { KeepAwake } from '@capacitor-community/keep-awake'
import { PushNotifications } from '@capacitor/push-notifications'
import { Share, type ShareOptions } from '@capacitor/share'
import { SecureStoragePlugin } from 'capacitor-secure-storage-plugin'
import { api } from '../resources/js/api/request'
import { reportError, startActivity } from '../resources/js/activity'
import { viewer } from '../resources/js/session'
import { device, site, type MobileApp } from '../resources/js/platform'
import { router, start } from '../resources/js/router'
import '../resources/js/style.css'
import { systemLanguage, t } from '../resources/js/i18n'
import {
  place,
  impact,
  save,
  startRecording,
  getCurrentAmplitude,
  stopRecording,
  cancelRecording
} from './media'
import Privacy from './Privacy.vue'
import { pick } from './privacy'
import { updates } from './updates'
import { CapacitorUpdater } from '@capgo/capacitor-updater'

const platform = Capacitor.getPlatform()
const nearby = registerPlugin<{
  current(): ReturnType<MobileApp['position']>
  cancel(): Promise<void>
}>('NearbyLocation')

async function syncLanguage() {
  systemLanguage.value = (await Device.getLanguageTag()).value
}
if (Capacitor.isNativePlatform()) {
  // 让重载后的 Android WebView 先接管原生回调，再等待首个查询。
  App.addListener('resume', syncLanguage)
  await syncLanguage()
}
const splash = document.querySelector<HTMLDialogElement>('.forum-start')!
splash.setAttribute('aria-label', t('正在加载…'))
splash.querySelector('a')!.textContent = t('重新加载')
document.documentElement.dataset.theme = localStorage.getItem('bbs.theme') || 'auto'

document.head.append(
  Object.assign(document.createElement('link'), {
    id: 'md-katex-css',
    rel: 'stylesheet',
    href: katex
  })
)

function openLink(path: string) {
  const url = new URL(path, site)
  if (url.origin !== site || url.username || url.password) return false
  const route = url.pathname + url.search + url.hash
  if (!router.resolve(route).matched.length) return false
  router.push(route)
  return true
}

async function share(options: ShareOptions) {
  try {
    await Share.share(options)
  } catch (error) {
    if ((error as Error).message !== 'Share canceled') throw error
  }
}

const key = 'bbs.token.' + site
if (platform === 'ios' || platform === 'android') {
  App.addListener('backButton', () => {
    const dialog =
      document.querySelector<HTMLDialogElement>('#privacy[open]') ??
      document.querySelector<HTMLDialogElement>('.confirmation[open]') ??
      document.querySelector<HTMLDialogElement>(
        'dialog[data-force][open], #upgrade[open], #confirm-update[open]'
      ) ??
      document.querySelector<HTMLDialogElement>('dialog[open]:not(.forum-start)')
    const action =
      document.querySelector<HTMLButtonElement>('.keyboard:not([hidden]) [data-emoji-close]') ??
      document.querySelector<HTMLButtonElement>(
        '.fullscreen [data-editor-fullscreen], .respond.writing .reply-collapse'
      )
    const menu = document.querySelector<HTMLDetailsElement>('.page-menu[open], .top details[open]')
    const back = document.querySelector<HTMLButtonElement>('.page-back')
    if (dialog?.dataset.force) App.minimizeApp()
    else if (dialog) dialog.close()
    else if (action) action.click()
    else if (menu) menu.open = false
    else if (back) back.click()
    else if (history.state?.back) router.back()
    else if (router.currentRoute.value.fullPath !== '/') router.replace('/')
    else App.minimizeApp()
  })

  device.app = {
    platform,
    ...(await updates(platform)),
    setSystemBars: (dark) =>
      SystemBars.setStyle({ style: dark ? SystemBarsStyle.Dark : SystemBarsStyle.Light }),
    async saveToken(value) {
      if (value) await SecureStoragePlugin.set({ key, value })
      else await SecureStoragePlugin.remove({ key })
    },
    share: (url) => share({ url }),
    save,
    position(options, signal) {
      if (platform !== 'android') return Geolocation.getCurrentPosition(options)
      const cancel = () => nearby.cancel()
      signal.addEventListener('abort', cancel)
      return nearby.current().finally(() => signal.removeEventListener('abort', cancel))
    },
    place,
    impact,
    startRecording,
    getCurrentAmplitude,
    stopRecording,
    cancelRecording,
    privacy: createApp(Privacy).mount('#app-lock') as InstanceType<typeof Privacy>,
    keepAwake: (enabled) => (enabled ? KeepAwake.keepAwake() : KeepAwake.allowSleep()),
    async deviceId() {
      if (platform === 'android') return (await Device.getId()).identifier
      return (await CapacitorUpdater.getDeviceId()).deviceId
    },
    async scan() {
      let result
      try {
        result = await pick(
          CapacitorBarcodeScanner.scanBarcode({
            hint: CapacitorBarcodeScannerTypeHint.QR_CODE,
            scanInstructions: t('将二维码放入框内'),
            cancelButtonAccessibilityLabel: t('取消'),
            torchButtonOnAccessibilityLabel: t('打开手电筒'),
            torchButtonOffAccessibilityLabel: t('关闭手电筒'),
            vibrateOnScan: true
          }),
          'scan'
        )
      } catch (error) {
        if ((error as { code?: string }).code === 'OS-PLUG-BARC-0006') return ''
        reportError('native_plugin')
        throw new Error(t('扫码失败，请检查相机权限'))
      }
      // 扫码时离开过应用，避免结果弹窗或外链盖住解锁界面。
      if (document.body.dataset.private || document.querySelector('#privacy[open]')) return ''
      const text = result.ScanResult.trim()
      let url
      try {
        url = new URL(text)
      } catch {
        return text
      }
      if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password) return text
      if (!openLink(url.href)) await Browser.open({ url: url.href })
      return ''
    },
    async photos(limit, camera) {
      try {
        const items = camera
          ? [await pick(Camera.takePhoto({ quality: 90 }))]
          : (
              await pick(
                Camera.chooseFromGallery({
                  mediaType: MediaTypeSelection.Photo,
                  allowMultipleSelection: limit > 1,
                  limit,
                  quality: 90
                })
              )
            ).results
        return await Promise.all(
          items.map(async (item, i) => {
            const src = item.webPath || Capacitor.convertFileSrc(item.uri!)
            const blob = await (await fetch(src)).blob()
            return new File([blob], 'photo-' + (i + 1) + '.' + blob.type.split('/')[1], {
              type: blob.type
            })
          })
        )
      } catch (error) {
        const code = (error as { code: string }).code
        if (
          code === CameraErrorCode.TakePhotoCancelled ||
          code === CameraErrorCode.ChooseMediaCancelled
        )
          return []
        reportError('native_plugin')
        throw error
      }
    }
  }
}

const session = device.app ? await SecureStoragePlugin.get({ key }).catch(() => null) : null
router.addRoute({ path: '/download', redirect: '/' })
await start(device.app ? session?.value || '' : undefined)
if (device.app) await device.app.privacy.protect()
splash.close()

if (device.app) {
  const { version, resourceVersion } = device.app
  if (document.querySelector('#forum main > *')) await CapacitorUpdater.notifyAppReady()
  const resume = startActivity(async () => {
    const [{ deviceId }, info] = await Promise.all([
      CapacitorUpdater.getDeviceId(),
      Device.getInfo()
    ])
    return {
      device_key: deviceId,
      platform,
      manufacturer: info.manufacturer,
      model: info.model,
      os_version: info.osVersion,
      app_version: version,
      resource_version: resourceVersion,
      channel: import.meta.env.VITE_APP_CHANNEL || 'official'
    }
  })
  App.addListener('resume', resume)
  App.addListener('appUrlOpen', ({ url }) => openLink(url))
  const restore = sessionStorage.getItem('bbs.update.path')
  sessionStorage.removeItem('bbs.update.path')
  const path = restore || (await App.getLaunchUrl())?.url
  if (path) openLink(path)

  if (import.meta.env.VITE_PUSH_ENABLED === 'true') {
    PushNotifications.addListener('pushNotificationActionPerformed', ({ notification }) => {
      if (notification.data.path) openLink(notification.data.path)
    })
    PushNotifications.addListener('registration', ({ value }) => {
      if (viewer.value) api('/api/devices', 'POST', { platform, token: value }).catch(console.warn)
    })
    watch(
      () => viewer.value?.unique_id,
      async (id) => {
        if (!id) return
        let { receive } = await PushNotifications.checkPermissions()
        if (receive === 'prompt') receive = (await PushNotifications.requestPermissions()).receive
        if (receive === 'granted') await PushNotifications.register()
      },
      { immediate: true }
    )
  }
}
