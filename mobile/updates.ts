import { CapacitorUpdater as updater } from '@capgo/capacitor-updater'
import { SecureStoragePlugin as storage } from 'capacitor-secure-storage-plugin'
import { site, type MobileApp } from '../resources/js/platform'
import { t } from '../resources/js/i18n'

const versions = new Intl.Collator('en', { numeric: true })
const semver = /^\d+\.\d+\.\d+$/

export async function updates(platform: MobileApp['platform']) {
  const { native, bundle } = await updater.current()
  const resourceVersion = bundle.id === 'builtin' ? native : bundle.version
  const key = 'bbs.update.' + site + '.' + native
  const saved = await storage.get({ key }).catch(() => null)
  let update: { version: string; id?: string } | null = saved && JSON.parse(saved.value)
  // WebView 退出时 localStorage 可能还没落盘。更新标记与登录凭据一样交给原生存储。
  async function remember(version: string, id?: string) {
    await storage.set({ key, value: JSON.stringify({ version, id }) })
    update = { version, id }
  }

  const rollback = await updater.getFailedUpdate()
  if (rollback?.bundle) await remember(rollback.bundle.version)
  // next() 在切到后台时也可能换包。只在新 WebView 启动时切换。
  if (update?.id && !sessionStorage.getItem('bbs.started')) {
    await storage.remove({ key })
    try {
      await updater.set({ id: update.id })
    } catch {
      await remember(update.version)
    }
  }
  sessionStorage.setItem('bbs.started', '1')

  let checking: Promise<string> | undefined
  async function check() {
    const res = await fetch(site + '/api/bbs/app-update', { signal: AbortSignal.timeout(10000) })
    if (!res.ok) throw new Error(res.statusText)
    const policy = await res.json()
    const min = policy[platform + '_min']
    const url = policy[platform + '_url']
    if (url && semver.test(min) && versions.compare(native, min) < 0) {
      const dialog = document.querySelector<HTMLDialogElement>('#upgrade')!
      dialog.dataset.force = policy.force ? '1' : ''
      dialog.oncancel = (event) => {
        if (policy.force) event.preventDefault()
      }
      dialog.querySelector('h3')!.textContent = t('请更新 App')
      dialog.querySelector('p')!.textContent = t('当前版本过低，请下载安装新版本。')
      const link = dialog.querySelector('a')!
      link.href = new URL(url, site).href
      link.textContent = t('立即更新')
      const later = dialog.querySelector('button')!
      later.textContent = t('稍后再说')
      later.hidden = policy.force
      dialog.showModal()
      return t('请更新 App')
    }

    const pub = import.meta.env.HOT_PUBLIC_KEY
    if (!policy.enabled || !pub) return t('暂未开启热更新')
    if (update?.id) return t('更新已下载，下次启动时生效')
    const { version, sha256, notes, signature } = policy.bundle ?? {}
    if (
      policy.bundle?.site !== site ||
      policy.bundle.native !== native ||
      !semver.test(version) ||
      versions.compare(version, resourceVersion) <= 0
    )
      return t('已是最新版本')
    if (version === update?.version) return t('此版本启动失败，已回滚')

    // 签名绑定站点、兼容版本、资源版本、文件摘要和说明，下载时由原生插件核对 ZIP。
    const algorithm = { name: 'RSASSA-PKCS1-v1_5', hash: 'SHA-256' }
    const bytes = (value: string) => Uint8Array.from(atob(value), (c) => c.charCodeAt(0))
    const publicKey = await crypto.subtle.importKey('spki', bytes(pub), algorithm, false, [
      'verify'
    ])
    const message = new TextEncoder().encode(JSON.stringify([site, native, version, sha256, notes]))
    if (!(await crypto.subtle.verify(algorithm, publicKey, bytes(signature), message)))
      throw new Error('热更新签名无效')
    const next = await updater.download({
      version,
      checksum: sha256,
      url: site + '/updates/' + version + '.zip'
    })
    await remember(version, next.id)
    return t('更新已下载，下次启动时生效')
  }
  return {
    version: native,
    resourceVersion,
    releaseNotes: import.meta.env.HOT_NOTES,
    checkUpdate: () =>
      (checking ??= check().finally(() => {
        checking = undefined
      }))
  }
}
