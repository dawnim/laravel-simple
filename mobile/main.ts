import { watch } from 'vue'
import katex from 'katex/dist/katex.min.css?url'
import { App } from '@capacitor/app'
import { Camera, CameraErrorCode, MediaTypeSelection } from '@capacitor/camera'
import { Capacitor } from '@capacitor/core'
import { Directory, Filesystem } from '@capacitor/filesystem'
import { PushNotifications } from '@capacitor/push-notifications'
import { Share, type ShareOptions } from '@capacitor/share'
import { SecureStoragePlugin } from 'capacitor-secure-storage-plugin'
import { api } from '../resources/js/api/request'
import { viewer } from '../resources/js/session'
import { device, site } from '../resources/js/platform'
import { router, start } from '../resources/js/router'
import '../resources/js/style.css'
import { t } from '../resources/js/i18n'
import { updates } from './updates'
import { CapacitorUpdater } from '@capgo/capacitor-updater'
import { loadProfile } from '../resources/js/forum'

const splash = document.querySelector<HTMLElement>('.forum-start')!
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
  if (url.origin !== site) return
  const route = url.pathname + url.search + url.hash
  if (router.resolve(route).matched.length) router.push(route)
}

async function share(options: ShareOptions) {
  try {
    await Share.share(options)
  } catch (error) {
    if ((error as Error).message !== 'Share canceled') throw error
  }
}

const platform = Capacitor.getPlatform()
const key = 'bbs.token.' + site
if (platform === 'ios' || platform === 'android') {
  device.app = {
    platform,
    ...(await updates(platform)),
    async saveToken(value) {
      if (value) await SecureStoragePlugin.set({ key, value })
      else await SecureStoragePlugin.remove({ key })
    },
    share: (url) => share({ url }),
    async save(url, name) {
      const response = await fetch(url)
      if (!response.ok) throw new Error('文件下载失败')
      const blob = await response.blob()
      const data = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve((reader.result as string).split(',')[1])
        reader.onerror = () => reject(reader.error)
        reader.readAsDataURL(blob)
      })
      const file = await Filesystem.writeFile({
        path: 'share/' + (name || 'TealIsle.' + blob.type.split('/')[1]).replace(/[/\\]/g, '_'),
        directory: Directory.Cache,
        data,
        recursive: true
      })
      await share({ files: [file.uri] })
    },
    async photos(limit, camera) {
      try {
        const items = camera
          ? [await Camera.takePhoto({ quality: 90 })]
          : (
              await Camera.chooseFromGallery({
                mediaType: MediaTypeSelection.Photo,
                allowMultipleSelection: limit > 1,
                limit,
                quality: 90
              })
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
        throw error
      }
    }
  }
}

const session = device.app ? await SecureStoragePlugin.get({ key }).catch(() => null) : null
router.addRoute({ path: '/download', redirect: '/' })
await start(device.app ? session?.value || '' : undefined)

if (device.app) {
  if (document.querySelector('#forum main > *')) {
    await CapacitorUpdater.notifyAppReady()
    device.app.checkUpdate().catch(console.warn)
  }
  if (session?.value && !viewer.value)
    window.addEventListener('online', () => loadProfile().catch(console.warn), { once: true })
  App.addListener('appUrlOpen', ({ url }) => openLink(url))
  const launch = await App.getLaunchUrl()
  if (launch?.url) openLink(launch.url)
  App.addListener('backButton', () => {
    const dialog = document.querySelector<HTMLDialogElement>('dialog[open]')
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

  if (import.meta.env.VITE_PUSH_ENABLED === 'true') {
    PushNotifications.addListener('pushNotificationActionPerformed', ({ notification }) => {
      if (notification.data.path) openLink(notification.data.path)
    })
    PushNotifications.addListener('registration', ({ value }) => {
      if (viewer.value) api('/api/devices', 'POST', { platform, token: value }).catch(console.warn)
    })
    watch(
      () => viewer.value?.id,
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
